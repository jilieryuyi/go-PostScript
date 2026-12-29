package render

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"
)

// TestRenderEPSPlanarColorImage12BitProcedurePartialFinalRowAcrossBackends
// verifies that independently supplied planar sources retain a complete first
// row and discard an incomplete second row when each procedure reaches EOF.
func TestRenderEPSPlanarColorImage12BitProcedurePartialFinalRowAcrossBackends(t *testing.T) {
	const width, height, bits = 3, 2, 12
	const maxSample = (1 << bits) - 1
	const rowBytes, partialBytes = 5, 2
	channels := [3]string{"r", "g", "b"}
	planes := [3][]byte{}
	want := make([]color.RGBA, width*height)

	for channel := 0; channel < 3; channel++ {
		samples := make([]int, width*height)
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				sample := (x*613 + y*947 + channel*1103 + 127) % (maxSample + 1)
				samples[y*width+x] = sample
				if y == 0 {
					value := uint8((sample*255 + maxSample/2) / maxSample)
					switch channel {
					case 0:
						want[x].R = value
					case 1:
						want[x].G = value
					case 2:
						want[x].B = value
					}
				}
			}
		}
		planes[channel] = packPlanarColorImageSamples(samples, width, height, bits)
	}
	for x := 0; x < width; x++ {
		want[x].A = 255
	}

	procedures := make([]string, 3)
	for channel, plane := range planes {
		chunk := append(append([]byte(nil), plane[:rowBytes]...), plane[rowBytes:rowBytes+partialBytes]...)
		name := channels[channel]
		procedures[channel] = fmt.Sprintf("/%sSent false def { %sSent { <> } { /%sSent true def <%x> } ifelse }",
			name, name, name, chunk)
	}

	eps := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
%s
%d %d %d [1 0 0 -1 0 %d] %s %s %s true 3 colorimage
%%%%EOF
`, width, height, strings.Join(procedures, "\n"), width, height, bits, height,
		procedureSource(channels[0]), procedureSource(channels[1]), procedureSource(channels[2])))

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(eps, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	decodedPNG, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	assertPlanarRenderPixels(t, "PNG", decodedPNG, width, height, want)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(eps, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG: %v", err)
	}
	decodedJPEG, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode JPEG: %v", err)
	}
	if got := decodedJPEG.Bounds().Size(); got.X != width || got.Y != height {
		t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(eps, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode SVG: %v", err)
	}
	if len(svgDocument.Images) != 1 {
		t.Fatalf("SVG image count = %d; want 1", len(svgDocument.Images))
	}
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(svgDocument.Images[0].Href, prefix) {
		t.Fatalf("SVG image href = %q; want embedded PNG", svgDocument.Images[0].Href)
	}
	embedded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, prefix))
	if err != nil {
		t.Fatalf("decode SVG image data URI: %v", err)
	}
	svgPNG, err := png.Decode(bytes.NewReader(embedded))
	if err != nil {
		t.Fatalf("decode SVG embedded PNG: %v", err)
	}
	assertPlanarRenderPixels(t, "SVG", svgPNG, width, height, want)

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(eps, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(rgbStreams) != 1 {
		t.Fatalf("PDF RGB image stream count = %d; want 1", len(rgbStreams))
	}
	wantRGB := make([]byte, 0, len(want)*3)
	for _, pixel := range want {
		wantRGB = append(wantRGB, pixel.R, pixel.G, pixel.B)
	}
	if !bytes.Equal(rgbStreams[0], wantRGB) {
		t.Fatalf("PDF RGB samples = %v; want %v", rgbStreams[0], wantRGB)
	}
}

func procedureSource(name string) string {
	return fmt.Sprintf("{ %sSent { <> } { /%sSent true def <%s> } ifelse }", name, name, "")
}
