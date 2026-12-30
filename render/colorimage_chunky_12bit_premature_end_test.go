package render

import (
	"bytes"
	"fmt"
	"encoding/base64"
	"encoding/xml"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"
)

// TestRenderEPSChunkyColorImage12BitProcedurePrematureEndAcrossBackends
// verifies that a complete first scanline survives when a procedure-backed
// chunky 12-bit RGB source ends before supplying the second scanline.
func TestRenderEPSChunkyColorImage12BitProcedurePrematureEndAcrossBackends(t *testing.T) {
	const width, height = 3, 2
	const firstRow = "fff000000000fff000000000fff0"
	eps := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 3 2
/sent false def
3 2 12 [1 0 0 -1 0 2] { sent { <> } { /sent true def <` + firstRow + `> } ifelse } false 3 colorimage
%%EOF
`)

	want := []color.RGBA{
		{R: 255, A: 255}, {G: 255, A: 255}, {B: 255, A: 255},
		{}, {}, {},
	}
	assertPixels := func(t *testing.T, label string, img image.Image) {
		t.Helper()
		assertPlanarRenderPixels(t, label, img, width, height, want)
	}

	var pngOut bytes.Buffer
	if _, err := RenderPNG(eps, &pngOut, Options{}); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOut.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	assertPixels(t, "PNG", pngImage)

	var jpegOut bytes.Buffer
	if _, err := RenderJPEG(eps, &jpegOut, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOut.Bytes()))
	if err != nil {
		t.Fatalf("decode JPEG: %v", err)
	}
	if got := jpegImage.Bounds().Size(); got.X != width || got.Y != height {
		t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height)
	}

	var svgOut bytes.Buffer
	if _, err := RenderSVG(eps, &svgOut, Options{}); err != nil {
		t.Fatalf("RenderSVG: %v", err)
	}
	var svgDoc svgTestImageDocument
	if err := xml.Unmarshal(svgOut.Bytes(), &svgDoc); err != nil {
		t.Fatalf("decode SVG: %v", err)
	}
	if len(svgDoc.Images) != 1 {
		t.Fatalf("SVG image count = %d; want 1", len(svgDoc.Images))
	}
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(svgDoc.Images[0].Href, prefix) {
		t.Fatalf("SVG image href = %q; want embedded PNG", svgDoc.Images[0].Href)
	}
	embedded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDoc.Images[0].Href, prefix))
	if err != nil {
		t.Fatalf("decode SVG data URI: %v", err)
	}
	svgPNG, err := png.Decode(bytes.NewReader(embedded))
	if err != nil {
		t.Fatalf("decode SVG embedded PNG: %v", err)
	}
	assertPixels(t, "SVG", svgPNG)

	var pdfOut bytes.Buffer
	if _, err := RenderPDF(eps, &pdfOut, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	streams := decodePDFFlateImageStreams(t, pdfOut.Bytes(), "/DeviceRGB")
	if len(streams) != 1 {
		t.Fatalf("PDF RGB image stream count = %d; want 1", len(streams))
	}
	expectedRGB := []byte{255, 0, 0, 0, 255, 0, 0, 0, 255, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	if !bytes.Equal(streams[0], expectedRGB) {
		t.Fatalf("PDF RGB samples = %v; want %v", streams[0], expectedRGB)
	}
}


// TestRenderEPSChunkyColorImage12BitByteChunkedMultiPixelRowEOFAcrossBackends
// verifies that byte-at-a-time procedure chunks preserve a complete chunky RGB
// scanline across render backends while discarding a partial following scanline.
func TestRenderEPSChunkyColorImage12BitByteChunkedMultiPixelRowEOFAcrossBackends(t *testing.T) {
	const width, height = 3, 2
	const firstRow = "fff000000000fff000000000fff0"

	var source strings.Builder
	source.WriteString("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 3 2\n/chunks [")
	for i := 0; i < len(firstRow); i += 2 {
		fmt.Fprintf(&source, " <%s>", firstRow[i:i+2])
	}
	source.WriteString(" <12> <34> <> ] def /chunkIndex 0 def\n")
	source.WriteString("3 2 12 [1 0 0 -1 0 2] { chunks chunkIndex get /chunkIndex chunkIndex 1 add def } false 3 colorimage\n%%EOF\n")
	eps := []byte(source.String())

	want := []color.RGBA{
		{R: 255, A: 255}, {G: 255, A: 255}, {B: 255, A: 255},
		{}, {}, {},
	}
	assertPixels := func(t *testing.T, label string, img image.Image) {
		t.Helper()
		assertPlanarRenderPixels(t, label, img, width, height, want)
	}

	var pngOut bytes.Buffer
	if _, err := RenderPNG(eps, &pngOut, Options{}); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOut.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	assertPixels(t, "PNG", pngImage)

	var jpegOut bytes.Buffer
	if _, err := RenderJPEG(eps, &jpegOut, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOut.Bytes()))
	if err != nil {
		t.Fatalf("decode JPEG: %v", err)
	}
	if got := jpegImage.Bounds().Size(); got.X != width || got.Y != height {
		t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height)
	}
	for x := 0; x < width; x++ {
		got := color.RGBAModel.Convert(jpegImage.At(x, 1)).(color.RGBA)
		// JPEG's 4:2:0 chroma subsampling can blend chroma from the
		// adjacent colored row into this white row. Check luminance rather
		// than demanding per-channel white from the lossy decoded pixels.
		luminance := (299*int(got.R) + 587*int(got.G) + 114*int(got.B)) / 1000
		if luminance < 235 {
			t.Errorf("JPEG incomplete-row pixel (%d,1) = %+v (luminance %d); want near-white composite", x, got, luminance)
		}
	}

	var svgOut bytes.Buffer
	if _, err := RenderSVG(eps, &svgOut, Options{}); err != nil {
		t.Fatalf("RenderSVG: %v", err)
	}
	var svgDoc svgTestImageDocument
	if err := xml.Unmarshal(svgOut.Bytes(), &svgDoc); err != nil {
		t.Fatalf("decode SVG: %v", err)
	}
	if len(svgDoc.Images) != 1 {
		t.Fatalf("SVG image count = %d; want 1", len(svgDoc.Images))
	}
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(svgDoc.Images[0].Href, prefix) {
		t.Fatalf("SVG image href = %q; want embedded PNG", svgDoc.Images[0].Href)
	}
	embedded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDoc.Images[0].Href, prefix))
	if err != nil {
		t.Fatalf("decode SVG data URI: %v", err)
	}
	svgPNG, err := png.Decode(bytes.NewReader(embedded))
	if err != nil {
		t.Fatalf("decode SVG embedded PNG: %v", err)
	}
	assertPixels(t, "SVG", svgPNG)

	var pdfOut bytes.Buffer
	if _, err := RenderPDF(eps, &pdfOut, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	streams := decodePDFFlateImageStreams(t, pdfOut.Bytes(), "/DeviceRGB")
	if len(streams) != 1 {
		t.Fatalf("PDF RGB image stream count = %d; want 1", len(streams))
	}
	expectedRGB := []byte{255, 0, 0, 0, 255, 0, 0, 0, 255, 0, 0, 0, 0, 0, 0, 0, 0, 0}
	if !bytes.Equal(streams[0], expectedRGB) {
		t.Fatalf("PDF RGB samples = %v; want %v", streams[0], expectedRGB)
	}
}
