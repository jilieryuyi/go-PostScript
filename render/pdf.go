package render

import (
	"bytes"
	"fmt"
	"image/color"
	"io"

	"github.com/jilieryuyi/go-PostScript/document"
	"github.com/jilieryuyi/go-PostScript/graphics"
)

// RenderPDF writes a single-page PDF using native PDF path operators for the
// path fill/stroke subset currently represented by graphics.State. Page size
// is retained in PostScript points; paths are mapped from the renderer's
// device-space coordinates back into that page coordinate system.
//
// Text, image, transparency groups, and advanced paint
// operations are not yet represented by this backend.
func RenderPDF(data []byte, writer io.Writer, options Options) (document.Info, error) {
	if writer == nil {
		return document.Info{}, fmt.Errorf("render: nil PDF writer")
	}
	surface, info, state, err := renderWithState(data, options)
	if err != nil {
		return info, err
	}
	page, ok := info.PageBounds()
	if !ok || page.Width() <= 0 || page.Height() <= 0 {
		return info, ErrMissingPageBounds
	}
	pixelBounds := surface.Bounds()
	if pixelBounds.Empty() {
		return info, ErrInvalidOptions
	}
	content, err := pdfContent(state.Operations(), float64(pixelBounds.Dx()), float64(pixelBounds.Dy()), page.Width(), page.Height())
	if err != nil {
		return info, err
	}
	pdf := buildPDF(content, page.Width(), page.Height())
	if _, err := io.Copy(writer, bytes.NewReader(pdf)); err != nil {
		return info, fmt.Errorf("render: write PDF: %w", err)
	}
	return info, nil
}

func pdfContent(operations []graphics.PaintOperation, pixelWidth, pixelHeight, pageWidth, pageHeight float64) ([]byte, error) {
	if !finite(pixelWidth, pixelHeight, pageWidth, pageHeight) || pixelWidth <= 0 || pixelHeight <= 0 || pageWidth <= 0 || pageHeight <= 0 {
		return nil, ErrInvalidOptions
	}
	scaleX, scaleY := pageWidth/pixelWidth, pageHeight/pixelHeight
	var content bytes.Buffer
	for _, operation := range operations {
		if !operation.Fill && !operation.Stroke {
			continue
		}
		if operation.Fill && operation.Stroke {
			return nil, fmt.Errorf("render: combined fill and stroke operation is unsupported")
		}
		if operation.Stroke && (!finite(operation.LineWidth) || operation.LineWidth < 0) {
			return nil, ErrInvalidOptions
		}
		if operation.Stroke {
			if !finite(operation.DashPhase) { return nil, ErrInvalidOptions }
			var dashTotal float64
			for _, dashLength := range operation.DashArray { if !finite(dashLength) || dashLength < 0 { return nil, ErrInvalidOptions }; dashTotal += dashLength; if !finite(dashTotal) { return nil, ErrInvalidOptions } }
			if len(operation.DashArray) > 0 && dashTotal == 0 { return nil, ErrInvalidOptions }
		}
		strokePath := operation.Path
		if operation.Stroke && len(operation.DashArray) > 0 {
			strokePath = graphics.DashPath(operation.Path, operation.DashArray, operation.DashPhase, operation.StrokeCTM)
		}
		content.WriteString("q\n")
		// Keep geometry in device pixels and apply one page-space transform.
		// This also transforms stroke widths correctly when X/Y scales differ.
		fmt.Fprintf(&content, "%.6f 0 0 %.6f 0 %.6f cm\n", scaleX, -scaleY, pageHeight)
		if operation.Fill {
			writePDFColor(&content, operation.FillColor, "rg")
		} else {
			writePDFColor(&content, operation.StrokeColor, "RG")
			width := operation.LineWidth
			if width == 0 {
				width = 1
			}
			fmt.Fprintf(&content, "%.6f w\n", width)
			fmt.Fprintf(&content, "%d J\n", operation.LineCap)
			fmt.Fprintf(&content, "%d j\n", operation.LineJoin)
			// Dash runs are emitted as explicit path segments so anisotropic
			// CTMs preserve PostScript user-space dash distances.
			content.WriteString("[] 0 d\n")
		}
		for _, clipPath := range operation.ClipPaths {
			if err := pdfWritePath(&content, clipPath.Path); err != nil { return nil, err }
			if clipPath.Rule == graphics.ClipEvenOdd { content.WriteString("W*\nn\n") } else { content.WriteString("W\nn\n") }
		}
		if err := pdfWritePath(&content, strokePath); err != nil { return nil, err }
		if operation.Fill {
			if operation.FillRule == graphics.ClipEvenOdd {
				content.WriteString("f*\n")
			} else {
				content.WriteString("f\n")
			}
		} else {
			content.WriteString("S\n")
		}
		content.WriteString("Q\n")
	}
	return content.Bytes(), nil
}


func pdfWritePath(content *bytes.Buffer, subpaths []graphics.Subpath) error {
	for _, subpath := range subpaths {
		if len(subpath.Points) == 0 { continue }
		for _, point := range subpath.Points {
			if !finite(point.X, point.Y) { return ErrInvalidOptions }
		}
		first := subpath.Points[0]
		fmt.Fprintf(content, "%.6f %.6f m\n", first.X, first.Y)
		if len(subpath.Segments) > 0 {
			for _, segment := range subpath.Segments {
				switch segment.Command {
				case graphics.PathSegmentLine:
					if !finite(segment.End.X, segment.End.Y) { return ErrInvalidOptions }
					fmt.Fprintf(content, "%.6f %.6f l\n", segment.End.X, segment.End.Y)
				case graphics.PathSegmentCubic:
					if !finite(segment.Control1.X, segment.Control1.Y, segment.Control2.X, segment.Control2.Y, segment.End.X, segment.End.Y) { return ErrInvalidOptions }
					fmt.Fprintf(content, "%.6f %.6f %.6f %.6f %.6f %.6f c\n", segment.Control1.X, segment.Control1.Y, segment.Control2.X, segment.Control2.Y, segment.End.X, segment.End.Y)
				default: return ErrInvalidOptions
				}
			}
		} else {
			for _, point := range subpath.Points[1:] {
				fmt.Fprintf(content, "%.6f %.6f l\n", point.X, point.Y)
			}
		}
		if subpath.Closed { content.WriteString("h\n") }
	}
	return nil
}

func writePDFColor(output *bytes.Buffer, value color.RGBA, operator string) {
	fmt.Fprintf(output, "%.6f %.6f %.6f %s\n", float64(value.R)/255, float64(value.G)/255, float64(value.B)/255, operator)
}

func buildPDF(content []byte, width, height float64) []byte {
	var output bytes.Buffer
	output.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	offsets := make([]int, 5)
	writeObject := func(number int, body []byte) {
		offsets[number] = output.Len()
		fmt.Fprintf(&output, "%d 0 obj\n", number)
		output.Write(body)
		output.WriteString("\nendobj\n")
	}
	writeObject(1, []byte("<< /Type /Catalog /Pages 2 0 R >>"))
	writeObject(2, []byte("<< /Type /Pages /Kids [3 0 R] /Count 1 >>"))
	writeObject(3, []byte(fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %.6f %.6f] /Resources << >> /Contents 4 0 R >>", width, height)))
	var stream bytes.Buffer
	fmt.Fprintf(&stream, "<< /Length %d >>\nstream\n", len(content))
	stream.Write(content)
	stream.WriteString("endstream")
	writeObject(4, stream.Bytes())
	xrefOffset := output.Len()
	output.WriteString("xref\n0 5\n0000000000 65535 f \n")
	for i := 1; i <= 4; i++ {
		fmt.Fprintf(&output, "%010d 00000 n \n", offsets[i])
	}
	fmt.Fprintf(&output, "trailer\n<< /Size 5 /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", xrefOffset)
	return output.Bytes()
}

