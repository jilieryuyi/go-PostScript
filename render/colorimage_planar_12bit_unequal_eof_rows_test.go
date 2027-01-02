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

// TestRenderEPSPlanarColorImage12BitUnequalProcedureEOFRowCountsAcrossBackends
// verifies that each planar source may end after a different number of complete
// rows and that every backend retains only the rows shared by all components.
func TestRenderEPSPlanarColorImage12BitUnequalProcedureEOFRowCountsAcrossBackends(t *testing.T) {
	const width, height, bits = 2, 3, 12
	// A 12-bit row of two samples occupies three independently aligned bytes.
	// The red, green, and blue sources provide two, one, and three rows.
	planeHex := [3]string{
		"ffffffffffff",
		"ffffff",
		"ffffffffffffffffff",
	}
	names := [3]string{"r", "g", "b"}
	procedures := make([]string, 3)
	for i, data := range planeHex {
		procedures[i] = fmt.Sprintf("/%sSent false def { %sSent { <> } { /%sSent true def <%s> } ifelse }",
			names[i], names[i], names[i], data)
	}

	eps := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
%d %d %d [1 0 0 -1 0 %d] %s %s %s true 3 colorimage
%%%%EOF
`, width, height, width, height, bits, height,
		procedures[0], procedures[1], procedures[2]))

	want := []color.RGBA{
		{R: 255, G: 255, B: 255, A: 255},
		{R: 255, G: 255, B: 255, A: 255},
		{},
		{},
		{},
		{},
	}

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
