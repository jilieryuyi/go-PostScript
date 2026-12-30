package render

import (
	"bytes"
	"encoding/xml"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"
)

// TestRenderEPSImageType1InterpolateAcrossBackends verifies that the ImageType 1
// /Interpolate flag survives the EPS image pipeline and is emitted by the PDF
// backend, while the raster and SVG backends continue to produce valid output.
func TestRenderEPSImageType1InterpolateAcrossBackends(t *testing.T) {
	var rasterPixels [2][]color.RGBA
	for mode, interpolate := range []bool{false, true} {
		name := "nearest"
		flag := "false"
		if interpolate {
			name = "interpolated"
			flag = "true"
		}
		t.Run(name, func(t *testing.T) {
			source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 4 4
12 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put
dup /BitsPerComponent 8 put dup /ImageMatrix [2 0 0 -2 0 4] put
dup /ColorSpace /DeviceRGB put dup /Interpolate ` + flag + ` put
dup /DataSource <ff000000ff00000000ffffffff> put image
%%EOF
`)

			var pngOutput bytes.Buffer
			if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
				t.Fatalf("RenderPNG: %v", err)
			}
			decodedPNG, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode PNG: %v", err)
			}
			if got := decodedPNG.Bounds().Size(); got != (image.Point{X: 4, Y: 4}) {
				t.Fatalf("PNG dimensions = %v; want 4x4", got)
			}
			for y := 0; y < 4; y++ {
				for x := 0; x < 4; x++ {
					rasterPixels[mode] = append(rasterPixels[mode], color.RGBAModel.Convert(decodedPNG.At(x, y)).(color.RGBA))
				}
			}

			var jpegOutput bytes.Buffer
			if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
				t.Fatalf("RenderJPEG: %v", err)
			}
			if _, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes())); err != nil {
				t.Fatalf("decode JPEG: %v", err)
			}

			var svgOutput bytes.Buffer
			if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
				t.Fatalf("RenderSVG: %v", err)
			}
			var svgDocument svgTestImageDocument
			if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
				t.Fatalf("decode SVG: %v", err)
			}
			if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, "data:image/png;base64,") {
				t.Fatalf("SVG embedded images = %d; want one PNG data URI", len(svgDocument.Images))
			}

			var pdfOutput bytes.Buffer
			if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
				t.Fatalf("RenderPDF: %v", err)
			}
			if !bytes.HasPrefix(pdfOutput.Bytes(), []byte("%PDF-")) {
				t.Fatal("PDF has invalid header")
			}
			hasInterpolation := bytes.Contains(pdfOutput.Bytes(), []byte("/Interpolate true"))
			if hasInterpolation != interpolate {
				t.Fatalf("PDF /Interpolate true present = %v; want %v", hasInterpolation, interpolate)
			}
		})
	}

	differentPixels := 0
	for index := range rasterPixels[0] {
		if rasterPixels[0][index] != rasterPixels[1][index] {
			differentPixels++
		}
	}
	if differentPixels == 0 {
		t.Fatal("PNG raster output is identical with /Interpolate false and true; expected bilinear interpolation to affect scaled pixels")
	}
}
