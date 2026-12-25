package render

import (
    "bytes"
    "encoding/base64"
	"encoding/xml"
	"fmt"
	"image"
	"image/color"
	"io"
    "image/png"
	"math"
	"strings"

	"github.com/jilieryuyi/go-PostScript/document"
	"github.com/jilieryuyi/go-PostScript/graphics"
)

// RenderSVG writes supported path paints as SVG vector paths, including native
// cubic Bézier segments and nested nonzero-winding clipping regions.
func RenderSVG(data []byte, writer io.Writer, options Options) (document.Info, error) {
	if writer == nil { return document.Info{}, fmt.Errorf("render: nil SVG writer") }
	surface, info, state, err := renderWithState(data, options)
	if err != nil { return info, err }
	bounds := surface.Bounds()
	var output strings.Builder
	fmt.Fprintf(&output, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%d\" height=\"%d\" viewBox=\"0 0 %d %d\">\n", bounds.Dx(), bounds.Dy(), bounds.Dx(), bounds.Dy())
	for eventIndex, event := range orderedPaintEvents(state) {
        if event.image != nil {
            operation := *event.image
            if operation.Pixels == nil || operation.Pixels.Bounds().Empty() ||
                !finite(operation.Matrix.A, operation.Matrix.B, operation.Matrix.C, operation.Matrix.D, operation.Matrix.TX, operation.Matrix.TY) {
                return info, ErrInvalidOptions
            }
            // PostScript image samples are ordered from the image's top
            // scanline while the image matrix uses a y-up coordinate system.
            // SVG image pixels use y-down row order; flip the embedded resource
            // so its first row remains attached to the same device-space edge.
            var encoded bytes.Buffer
            if err := png.Encode(&encoded, flipImageRows(operation.Pixels)); err != nil {
                return info, fmt.Errorf("render: encode SVG image resource: %w", err)
            }
            clipID := ""
            for clipIndex, clip := range operation.ClipPaths {
                clipData, err := svgPathData(clip.Path)
                if err != nil { return info, err }
                rule := "nonzero"
                if clip.Rule == graphics.ClipEvenOdd { rule = "evenodd" }
                id := fmt.Sprintf("image-clip-%d-%d", eventIndex, clipIndex)
                output.WriteString("<defs>\n")
                if clipIndex == 0 {
                    fmt.Fprintf(&output, "<clipPath id=\"%s\" clipPathUnits=\"userSpaceOnUse\"><path d=\"%s\" clip-rule=\"%s\"/></clipPath>\n", id, clipData, rule)
                } else {
                    previous := fmt.Sprintf("image-clip-%d-%d", eventIndex, clipIndex-1)
                    fmt.Fprintf(&output, "<clipPath id=\"%s\" clipPathUnits=\"userSpaceOnUse\"><path d=\"%s\" clip-rule=\"%s\" clip-path=\"url(#%s)\"/></clipPath>\n", id, clipData, rule, previous)
                }
                output.WriteString("</defs>\n")
                clipID = id
            }
            clipAttribute := ""
            if clipID != "" { clipAttribute = fmt.Sprintf(" clip-path=\"url(#%s)\"", clipID) }
            matrix := operation.Matrix
            payload := base64.StdEncoding.EncodeToString(encoded.Bytes())
            fmt.Fprintf(&output, "<image x=\"0\" y=\"0\" width=\"%d\" height=\"%d\" preserveAspectRatio=\"none\" transform=\"matrix(%.9f %.9f %.9f %.9f %.9f %.9f)\" href=\"data:image/png;base64,%s\"%s/>\n",
                operation.Pixels.Bounds().Dx(), operation.Pixels.Bounds().Dy(),
                matrix.A, matrix.B, matrix.C, matrix.D, matrix.TX, matrix.TY, payload, clipAttribute)
            continue
        }
		if event.text != nil {
			operation := *event.text
			if operation.FontName == "" || !finite(operation.Origin.X, operation.Origin.Y, operation.Matrix.A, operation.Matrix.B, operation.Matrix.C, operation.Matrix.D) {
				return info, ErrInvalidOptions
			}
			clipID := ""
			for clipIndex, clip := range operation.ClipPaths {
				clipData, err := svgPathData(clip.Path)
				if err != nil {
					return info, err
				}
				rule := "nonzero"
				if clip.Rule == graphics.ClipEvenOdd {
					rule = "evenodd"
				}
				id := fmt.Sprintf("text-clip-%d-%d", eventIndex, clipIndex)
				output.WriteString("<defs>\n")
				if clipIndex == 0 {
					fmt.Fprintf(&output, "<clipPath id=\"%s\" clipPathUnits=\"userSpaceOnUse\"><path d=\"%s\" clip-rule=\"%s\"/></clipPath>\n", id, clipData, rule)
				} else {
					previous := fmt.Sprintf("text-clip-%d-%d", eventIndex, clipIndex-1)
					fmt.Fprintf(&output, "<clipPath id=\"%s\" clipPathUnits=\"userSpaceOnUse\"><path d=\"%s\" clip-rule=\"%s\" clip-path=\"url(#%s)\"/></clipPath>\n", id, clipData, rule, previous)
				}
				output.WriteString("</defs>\n")
				clipID = id
			}
			escapedText := new(strings.Builder)
			if err := xml.EscapeText(escapedText, []byte(operation.Text)); err != nil {
				return info, err
			}
			escapedFont := new(strings.Builder)
			if err := xml.EscapeText(escapedFont, []byte(operation.FontName)); err != nil {
				return info, err
			}
			clipAttribute := ""
			if clipID != "" {
				clipAttribute = fmt.Sprintf(" clip-path=\"url(#%s)\"", clipID)
			}
			// PostScript glyph space is y-up; SVG text glyph space is y-down.
			// Reflect the local glyph Y axis while retaining the device-space origin.
			fmt.Fprintf(&output, "<text x=\"0\" y=\"0\" font-family=\"%s\" font-size=\"1000\" fill=\"%s\" fill-opacity=\"%.6f\" transform=\"matrix(%.6f %.6f %.6f %.6f %.6f %.6f)\"%s>%s</text>\n",
				escapedFont.String(), svgColor(operation.Color), float64(operation.Color.A)/255,
				operation.Matrix.A, operation.Matrix.B, -operation.Matrix.C, -operation.Matrix.D,
				operation.Origin.X, operation.Origin.Y, clipAttribute, escapedText.String())
			continue
		}
		operation := *event.paint
		operationIndex := eventIndex
		strokePath := operation.Path
		if operation.Stroke && len(operation.DashArray) > 0 {
			strokePath = graphics.DashPath(operation.Path, operation.DashArray, operation.DashPhase, operation.StrokeCTM)
		}
		path, err := svgPathData(strokePath)
		if err != nil { return info, err }
		if path == "" { continue }
		clipID := ""
		for clipIndex, clip := range operation.ClipPaths {
			clipData, err := svgPathData(clip.Path)
			if err != nil { return info, err }
			rule := "nonzero"
			if clip.Rule == graphics.ClipEvenOdd { rule = "evenodd" }
			id := fmt.Sprintf("clip-%d-%d", operationIndex, clipIndex)
			output.WriteString("<defs>\n")
			if clipIndex == 0 {
				fmt.Fprintf(&output, "<clipPath id=\"%s\" clipPathUnits=\"userSpaceOnUse\"><path d=\"%s\" clip-rule=\"%s\"/></clipPath>\n", id, clipData, rule)
			} else {
				previous := fmt.Sprintf("clip-%d-%d", operationIndex, clipIndex-1)
				fmt.Fprintf(&output, "<clipPath id=\"%s\" clipPathUnits=\"userSpaceOnUse\"><path d=\"%s\" clip-rule=\"%s\" clip-path=\"url(#%s)\"/></clipPath>\n", id, clipData, rule, previous)
			}
			output.WriteString("</defs>\n")
			clipID = id
		}
		clipAttribute := ""
		if clipID != "" { clipAttribute = fmt.Sprintf(" clip-path=\"url(#%s)\"", clipID) }
		if operation.Fill {
			fillRule := "nonzero"
			if operation.FillRule == graphics.ClipEvenOdd {
				fillRule = "evenodd"
			}
			fmt.Fprintf(&output, "<path d=\"%s\"%s fill=\"%s\" fill-rule=\"%s\" stroke=\"none\"/>\n", path, clipAttribute, svgColor(operation.FillColor), fillRule)
		} else if operation.Stroke {
			width := operation.LineWidth
			if width == 0 { width = 1 }
			if math.IsNaN(width) || math.IsInf(width, 0) || width < 0 { return info, ErrInvalidOptions }
			lineCaps := [...]string{"butt", "round", "square"}
			lineJoins := [...]string{"miter", "round", "bevel"}
			if operation.LineJoin < 0 || operation.LineJoin >= len(lineJoins) { return info, ErrInvalidOptions }
			if operation.LineCap < 0 || operation.LineCap >= len(lineCaps) { return info, ErrInvalidOptions }
			if !finite(operation.DashPhase) { return info, ErrInvalidOptions }
			var dashTotal float64
			for _, dashLength := range operation.DashArray {
				if !finite(dashLength) || dashLength < 0 { return info, ErrInvalidOptions }
				dashTotal += dashLength
				if !finite(dashTotal) { return info, ErrInvalidOptions }
			}
			if len(operation.DashArray)>0 && dashTotal==0 { return info, ErrInvalidOptions }
			// Dashed runs are emitted explicitly so arbitrary CTMs retain
			// PostScript user-space dash distances in device-space geometry.
			fmt.Fprintf(&output, "<path d=\"%s\"%s fill=\"none\" stroke=\"%s\" stroke-width=\"%.6f\" stroke-linecap=\"%s\" stroke-linejoin=\"%s\"/>\n", path, clipAttribute, svgColor(operation.StrokeColor), width, lineCaps[operation.LineCap], lineJoins[operation.LineJoin])
		}
	}
	output.WriteString("</svg>\n")
	if err := writeSVG(writer, []byte(output.String())); err != nil { return info, fmt.Errorf("render: write SVG: %w", err) }
	return info, nil
}

func svgPathData(subpaths []graphics.Subpath) (string, error) {
	var path strings.Builder
	for _, subpath := range subpaths {
		if len(subpath.Points) == 0 { continue }
		if !finite(subpath.Points[0].X, subpath.Points[0].Y) { return "", ErrInvalidOptions }
		// Keep explicit dash-run move boundaries distinct in generated path data.
		if path.Len() > 0 { path.WriteByte(' ') }
		fmt.Fprintf(&path, "M %.6f %.6f", subpath.Points[0].X, subpath.Points[0].Y)
		if len(subpath.Segments) > 0 {
			for _, segment := range subpath.Segments {
				switch segment.Command {
				case graphics.PathSegmentLine:
					if !finite(segment.End.X, segment.End.Y) { return "", ErrInvalidOptions }
					fmt.Fprintf(&path, " L %.6f %.6f", segment.End.X, segment.End.Y)
				case graphics.PathSegmentCubic:
					if !finite(segment.Control1.X, segment.Control1.Y, segment.Control2.X, segment.Control2.Y, segment.End.X, segment.End.Y) { return "", ErrInvalidOptions }
					fmt.Fprintf(&path, " C %.6f %.6f %.6f %.6f %.6f %.6f", segment.Control1.X, segment.Control1.Y, segment.Control2.X, segment.Control2.Y, segment.End.X, segment.End.Y)
				default: return "", ErrInvalidOptions
				}
			}
		} else {
			for _, point := range subpath.Points[1:] {
				if !finite(point.X, point.Y) { return "", ErrInvalidOptions }
				fmt.Fprintf(&path, " L %.6f %.6f", point.X, point.Y)
			}
		}
		if subpath.Closed { path.WriteString(" Z") }
	}
	return path.String(), nil
}

func svgColor(value color.RGBA) string {
	return fmt.Sprintf("#%02x%02x%02x", value.R, value.G, value.B)
}

func writeSVG(writer io.Writer, data []byte) error {
	for len(data) > 0 {
		n, err := writer.Write(data)
		if n < 0 || n > len(data) { return io.ErrShortWrite }
		data = data[n:]
		if err != nil { return err }
		if n == 0 { return io.ErrShortWrite }
	}
	return nil
}


// flipImageRows returns a detached image with its scanlines in reverse order.
// SVG's image element has a y-down pixel grid, whereas PostScript image space
// is y-up. The image transform is retained; only the embedded pixel rows are
// reordered to preserve the PostScript image's visual orientation.
func flipImageRows(source *image.RGBA) *image.RGBA {
	if source == nil {
		return nil
	}
	bounds := source.Bounds()
	flipped := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		sourceY := bounds.Min.Y + bounds.Max.Y - 1 - y
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			flipped.SetRGBA(x, y, source.RGBAAt(x, sourceY))
		}
	}
	return flipped
}
