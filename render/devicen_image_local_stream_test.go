package render

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"reflect"
	"strings"
	"testing"
)

// TestRenderEPSImageLocalDeviceNChunked12BitDecodeAcrossBackends verifies
// that an image-local DeviceN descriptor remains self-contained while a
// procedure DataSource splits packed 12-bit samples across row boundaries.
func TestRenderEPSImageLocalDeviceNChunked12BitDecodeAcrossBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 2 2
/chunks [<000f> <ff0000000008> <00000000>] def
/n 0 def
12 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put
dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 -1 0 2] put
dup /ColorSpace [/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] put
dup /Decode [0 1 0 0.5] put
dup /DataSource {
  n chunks length ge { <> } { chunks n get /n n 1 add def } ifelse
} put image
%%EOF
`)

	wantPixels := map[color.RGBA]int{
		{G: 128, A: 255}: 1,
		{G: 64, A: 255}:  1,
		{A: 255}:         2,
	}
	assertPixels := func(t *testing.T, backend string, decoded image.Image) {
		t.Helper()
		if got := decoded.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) {
			t.Fatalf("%s dimensions = %v; want 2x2", backend, got)
		}
		gotPixels := make(map[color.RGBA]int)
		for y := decoded.Bounds().Min.Y; y < decoded.Bounds().Max.Y; y++ {
			for x := decoded.Bounds().Min.X; x < decoded.Bounds().Max.X; x++ {
				pixel := color.RGBAModel.Convert(decoded.At(x, y)).(color.RGBA)
				gotPixels[pixel]++
			}
		}
		if !reflect.DeepEqual(gotPixels, wantPixels) {
			t.Fatalf("%s DeviceN pixels = %v; want %v", backend, gotPixels, wantPixels)
		}
	}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG image-local chunked DeviceN: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode image-local DeviceN PNG: %v", err)
	}
	assertPixels(t, "PNG", pngImage)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG image-local chunked DeviceN: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode image-local DeviceN JPEG: %v", err)
	}
	if got := jpegImage.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) {
		t.Fatalf("JPEG dimensions = %v; want 2x2", got)
	}
	var redTotal, greenTotal, blueTotal int
	for y := jpegImage.Bounds().Min.Y; y < jpegImage.Bounds().Max.Y; y++ {
		for x := jpegImage.Bounds().Min.X; x < jpegImage.Bounds().Max.X; x++ {
			r, g, b, _ := jpegImage.At(x, y).RGBA()
			redTotal += int(r >> 8)
			greenTotal += int(g >> 8)
			blueTotal += int(b >> 8)
		}
	}
	if greenTotal <= redTotal+40 || greenTotal <= blueTotal+40 {
		t.Fatalf("JPEG channel totals = %d,%d,%d; want a recognizable green-biased DeviceN result", redTotal, greenTotal, blueTotal)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG image-local chunked DeviceN: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode image-local DeviceN SVG: %v", err)
	}
	const dataPrefix = "data:image/png;base64,"
	if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, dataPrefix) {
		t.Fatalf("SVG images = %d; want one embedded PNG", len(svgDocument.Images))
	}
	embedded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, dataPrefix))
	if err != nil {
		t.Fatalf("decode image-local DeviceN SVG data URI: %v", err)
	}
	embeddedPNG, err := png.Decode(bytes.NewReader(embedded))
	if err != nil {
		t.Fatalf("decode image-local DeviceN embedded PNG: %v", err)
	}
	assertPixels(t, "SVG embedded PNG", embeddedPNG)

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF image-local chunked DeviceN: %v", err)
	}
	if !bytes.HasPrefix(pdfOutput.Bytes(), []byte("%PDF-")) {
		t.Fatal("image-local chunked DeviceN PDF has invalid header")
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	forward := []byte{0, 128, 0, 0, 0, 0, 0, 64, 0, 0, 0, 0}
	reverse := []byte{0, 64, 0, 0, 0, 0, 0, 128, 0, 0, 0, 0}
	if len(rgbStreams) != 1 || (!bytes.Equal(rgbStreams[0], forward) && !bytes.Equal(rgbStreams[0], reverse)) {
		t.Fatalf("PDF image-local DeviceN RGB stream = %v; want row-aligned decoded samples %v (or reversed rows)", rgbStreams, forward)
	}
}
