package render

import (
	"fmt"
	"image/color"
	"io"
	"math"
	"strings"

	"github.com/jilieryuyi/go-PostScript/document"
	"github.com/jilieryuyi/go-PostScript/graphics"
)

// RenderSVG writes supported path paints as SVG vector paths, preserving native
// cubic Bézier commands alongside moveto, lineto, closepath, fill, and stroke.
// Text, images, clipping, and advanced paint features remain unsupported.
func RenderSVG(data []byte, writer io.Writer, options Options) (document.Info, error) {
	if writer == nil { return document.Info{}, fmt.Errorf("render: nil SVG writer") }
	surface, info, state, err := renderWithState(data, options)
	if err != nil { return info, err }
	bounds := surface.Bounds()
	var output strings.Builder
	fmt.Fprintf(&output, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%d\" height=\"%d\" viewBox=\"0 0 %d %d\">\n", bounds.Dx(), bounds.Dy(), bounds.Dx(), bounds.Dy())
	for _, operation := range state.Operations() {
		var path strings.Builder
		for _, subpath := range operation.Path {
			if len(subpath.Points) == 0 { continue }
			if !finite(subpath.Points[0].X, subpath.Points[0].Y) { return info, ErrInvalidOptions }
			fmt.Fprintf(&path, "M %.6f %.6f", subpath.Points[0].X, subpath.Points[0].Y)
			if len(subpath.Segments) > 0 {
				for _, segment := range subpath.Segments {
					switch segment.Command {
					case graphics.PathSegmentLine:
						if !finite(segment.End.X, segment.End.Y) { return info, ErrInvalidOptions }
						fmt.Fprintf(&path, " L %.6f %.6f", segment.End.X, segment.End.Y)
					case graphics.PathSegmentCubic:
						if !finite(segment.Control1.X, segment.Control1.Y, segment.Control2.X, segment.Control2.Y, segment.End.X, segment.End.Y) { return info, ErrInvalidOptions }
						fmt.Fprintf(&path, " C %.6f %.6f %.6f %.6f %.6f %.6f", segment.Control1.X, segment.Control1.Y, segment.Control2.X, segment.Control2.Y, segment.End.X, segment.End.Y)
					default:
						return info, ErrInvalidOptions
					}
				}
			} else {
				for _, point := range subpath.Points[1:] {
					if !finite(point.X, point.Y) { return info, ErrInvalidOptions }
					fmt.Fprintf(&path, " L %.6f %.6f", point.X, point.Y)
				}
			}
			if subpath.Closed { path.WriteString(" Z") }
		}
		if path.Len() == 0 { continue }
		if operation.Fill {
			fmt.Fprintf(&output, "<path d=\"%s\" fill=\"%s\" fill-rule=\"nonzero\" stroke=\"none\"/>\n", path.String(), svgColor(operation.FillColor))
		} else if operation.Stroke {
			width := operation.LineWidth
			if width == 0 { width = 1 }
			if math.IsNaN(width) || math.IsInf(width, 0) || width < 0 { return info, ErrInvalidOptions }
			fmt.Fprintf(&output, "<path d=\"%s\" fill=\"none\" stroke=\"%s\" stroke-width=\"%.6f\"/>\n", path.String(), svgColor(operation.StrokeColor), width)
		}
	}
	output.WriteString("</svg>\n")
	if err := writeSVG(writer, []byte(output.String())); err != nil { return info, fmt.Errorf("render: write SVG: %w", err) }
	return info, nil
}

func svgColor(value color.RGBA) string {
	return fmt.Sprintf("#%02x%02x%02x", value.R, value.G, value.B)
}

func writeSVG(writer io.Writer, data []byte) error {
	for len(data) > 0 {
		n, err := writer.Write(data)
		if n < 0 || n > len(data) {
			return io.ErrShortWrite
		}
		data = data[n:]
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
	}
	return nil
}
