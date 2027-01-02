package render

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"
)

// TestRenderEPSChunkyColorImage12BitProcedurePartialFinalRowAcrossBackends
// verifies that EOF discards a partially supplied second scanline while
// retaining the complete first scanline in every public output backend.
func TestRenderEPSChunkyColorImage12BitProcedurePartialFinalRowAcrossBackends(t *testing.T) {
	const width, height = 3, 2
	const firstRow = "fff000000000fff000000000fff0"
	const partialSecondRow = "123456789a"
	eps := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 3 2
/sent false def
3 2 12 [1 0 0 -1 0 2] { sent { <> } { /sent true def <` + firstRow + partialSecondRow + `> } ifelse } false 3 colorimage
%%EOF
`)

	want := []color.RGBA{
		{R: 255, A: 255}, {G: 255, A: 255}, {B: 255, A: 255},
		{}, {}, {},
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
	if got := decodedJPEG.Bounds().Size(); got != (image.Point{X: width, Y: height}) {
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
	wantRGB := []byte{255, 0, 0, 0, 255, 0, 0, 0, 255, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	if !bytes.Equal(rgbStreams[0], wantRGB) {
		t.Fatalf("PDF RGB samples = %v; want %v", rgbStreams[0], wantRGB)
	}
}
