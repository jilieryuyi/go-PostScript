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

// TestRenderEPSDeviceN12BitOddComponentRowEOFAcrossBackends verifies that
// 12-bit DeviceN rows with an odd number of colorant samples are byte-aligned
// independently, and that a truncated following row is discarded.
func TestRenderEPSDeviceN12BitOddComponentRowEOFAcrossBackends(t *testing.T) {
	const width, height = 1, 2
	// Three 12-bit colorants form a 36-bit row, padded to five bytes.
	// The first row is split after 24 bits; the final chunk is a partial row.
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 1 2
[/DeviceN [/Red /Green /Blue] /DeviceRGB {}] setcolorspace
/chunks [<000fff> <8000> <ffff>] def
/n 0 def
8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 2 put
dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 -1 0 2] put
dup /Decode [0 1 0 1 0 1] put
dup /DataSource {
  n chunks length ge { <> } { chunks n get /n n 1 add def } ifelse
} put image
%%EOF
`)
	wantPixels := map[color.RGBA]int{
		{G: 255, B: 128, A: 255}: 1,
		{}:                       1,
	}
	assertPixels := func(t *testing.T, backend string, img image.Image) {
		t.Helper()
		if got := img.Bounds().Size(); got != (image.Point{X: width, Y: height}) {
			t.Fatalf("%s dimensions = %v; want %dx%d", backend, got, width, height)
		}
		gotPixels := make(map[color.RGBA]int)
		for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
			for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
				pixel := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
				gotPixels[pixel]++
			}
		}
		if !reflect.DeepEqual(gotPixels, wantPixels) {
			t.Fatalf("%s pixels = %v; want %v", backend, gotPixels, wantPixels)
		}
	}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG 12-bit odd-component DeviceN EOF: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	assertPixels(t, "PNG", pngImage)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG 12-bit odd-component DeviceN EOF: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode JPEG: %v", err)
	}
	if got := jpegImage.Bounds().Size(); got != (image.Point{X: width, Y: height}) {
		t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG 12-bit odd-component DeviceN EOF: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode SVG: %v", err)
	}
	const dataPrefix = "data:image/png;base64,"
	if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, dataPrefix) {
		t.Fatalf("SVG images = %d; want one embedded PNG", len(svgDocument.Images))
	}
	embedded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, dataPrefix))
	if err != nil {
		t.Fatalf("decode SVG data URI: %v", err)
	}
	embeddedPNG, err := png.Decode(bytes.NewReader(embedded))
	if err != nil {
		t.Fatalf("decode embedded PNG: %v", err)
	}
	assertPixels(t, "SVG", embeddedPNG)

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF 12-bit odd-component DeviceN EOF: %v", err)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	firstRow := []byte{0, 255, 128}
	secondRow := []byte{0, 0, 0}
	forward := append(append([]byte(nil), firstRow...), secondRow...)
	reverse := append(append([]byte(nil), secondRow...), firstRow...)
	if len(rgbStreams) != 1 || (!bytes.Equal(rgbStreams[0], forward) && !bytes.Equal(rgbStreams[0], reverse)) {
		t.Fatalf("PDF DeviceN RGB streams = %v; want one complete odd-component row and one zero-filled row", rgbStreams)
	}
}


// TestRenderEPSCompleteDeviceNFiveColorant12BitRowsAcrossBackends verifies
// byte-aligned 12-bit rows for a complete string-backed DeviceN image. Five
// components occupy 60 bits per row, so the next row starts after four pad bits.
func TestRenderEPSCompleteDeviceNFiveColorant12BitRowsAcrossBackends(t *testing.T) {
	const width, height = 1, 2
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 1 2
[/DeviceN [/Cyan /Magenta /Yellow /Black /Orange] /DeviceRGB
 { exch pop exch pop exch pop exch pop dup 1 exch sub 0 }] setcolorspace
/samples <000000000000fff00000000000000000> def
8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 2 put
dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 -1 0 2] put
dup /Decode [0 1 0 1 0 1 0 1 0 1] put
dup /DataSource samples put image
%%EOF
`)
	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG complete five-colorant 12-bit DeviceN: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	if got := pngImage.Bounds().Size(); got != (image.Point{X: width, Y: height}) {
		t.Fatalf("PNG dimensions = %v; want %dx%d", got, width, height)
	}
	wantPixels := map[color.RGBA]int{
		{R: 255, A: 255}: 1,
		{G: 255, A: 255}: 1,
	}
	assertPixels := func(t *testing.T, backend string, img image.Image) {
		t.Helper()
		gotPixels := make(map[color.RGBA]int)
		for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
			pixel := color.RGBAModel.Convert(img.At(0, y)).(color.RGBA)
			gotPixels[pixel]++
		}
		if !reflect.DeepEqual(gotPixels, wantPixels) {
			t.Fatalf("%s pixels = %v; want %v", backend, gotPixels, wantPixels)
		}
	}
	assertPixels(t, "PNG", pngImage)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG complete five-colorant 12-bit DeviceN: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode JPEG: %v", err)
	}
	if got := jpegImage.Bounds().Size(); got != (image.Point{X: width, Y: height}) {
		t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG complete five-colorant 12-bit DeviceN: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode SVG: %v", err)
	}
	const dataPrefix = "data:image/png;base64,"
	if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, dataPrefix) {
		t.Fatalf("SVG images = %d; want one embedded PNG", len(svgDocument.Images))
	}
	embedded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, dataPrefix))
	if err != nil {
		t.Fatalf("decode SVG data URI: %v", err)
	}
	embeddedPNG, err := png.Decode(bytes.NewReader(embedded))
	if err != nil {
		t.Fatalf("decode embedded PNG: %v", err)
	}
	assertPixels(t, "SVG embedded PNG", embeddedPNG)

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF complete five-colorant 12-bit DeviceN: %v", err)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	forward := []byte{255, 0, 0, 0, 255, 0}
	reverse := []byte{0, 255, 0, 255, 0, 0}
	if len(rgbStreams) != 1 || (!bytes.Equal(rgbStreams[0], forward) && !bytes.Equal(rgbStreams[0], reverse)) {
		t.Fatalf("PDF DeviceN RGB stream = %v; want two converted rows %v (or reversed %v)", rgbStreams, forward, reverse)
	}
}

// TestRenderEPSCompleteDeviceNFiveColorant12BitTruncatedRowAcrossBackends
// verifies that EOF in a later five-colorant 12-bit row discards that
// incomplete row without corrupting the preceding complete row.
func TestRenderEPSCompleteDeviceNFiveColorant12BitTruncatedRowAcrossBackends(t *testing.T) {
	const width, height = 1, 2
	// A complete 60-bit first row plus four padding bits, followed by only
	// four bytes of the next eight-byte row.
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 1 2
[/DeviceN [/Cyan /Magenta /Yellow /Black /Orange] /DeviceRGB
 { exch pop exch pop exch pop exch pop dup 1 exch sub 0 }] setcolorspace
/chunks [<00> <00> <00> <00> <00> <00> <ff> <f0>
         <00> <00> <00> <00>] def
/n 0 def
8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 2 put
dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 -1 0 2] put
dup /Decode [0 1 0 1 0 1 0 1 0 1] put
dup /DataSource {
  n chunks length ge { <> } { chunks n get /n n 1 add def } ifelse
} put image
%%EOF
`)
	wantPixels := map[color.RGBA]int{
		{R: 255, A: 255}: 1,
		{}:               1,
	}
	assertPixels := func(t *testing.T, backend string, img image.Image) {
		t.Helper()
		if got := img.Bounds().Size(); got != (image.Point{X: width, Y: height}) {
			t.Fatalf("%s dimensions = %v; want %dx%d", backend, got, width, height)
		}
		gotPixels := make(map[color.RGBA]int)
		for y := 0; y < height; y++ {
			pixel := color.RGBAModel.Convert(img.At(0, y)).(color.RGBA)
			gotPixels[pixel]++
		}
		if !reflect.DeepEqual(gotPixels, wantPixels) {
			t.Fatalf("%s pixels = %v; want %v", backend, gotPixels, wantPixels)
		}
	}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG truncated five-colorant DeviceN row: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	assertPixels(t, "PNG", pngImage)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG truncated five-colorant DeviceN row: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode JPEG: %v", err)
	}
	if got := jpegImage.Bounds().Size(); got != (image.Point{X: width, Y: height}) {
		t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG truncated five-colorant DeviceN row: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode SVG: %v", err)
	}
	const dataPrefix = "data:image/png;base64,"
	if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, dataPrefix) {
		t.Fatalf("SVG images = %d; want one embedded PNG", len(svgDocument.Images))
	}
	embedded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, dataPrefix))
	if err != nil {
		t.Fatalf("decode SVG data URI: %v", err)
	}
	embeddedPNG, err := png.Decode(bytes.NewReader(embedded))
	if err != nil {
		t.Fatalf("decode embedded PNG: %v", err)
	}
	assertPixels(t, "SVG embedded PNG", embeddedPNG)

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF truncated five-colorant DeviceN row: %v", err)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	forward := []byte{255, 0, 0, 0, 0, 0}
	reverse := []byte{0, 0, 0, 255, 0, 0}
	if len(rgbStreams) != 1 || (!bytes.Equal(rgbStreams[0], forward) && !bytes.Equal(rgbStreams[0], reverse)) {
		t.Fatalf("PDF DeviceN RGB stream = %v; want one complete row and one discarded row (%v or %v)", rgbStreams, forward, reverse)
	}
}


// TestRenderEPSCompleteDeviceNFiveColorant12BitMultiPixelRowsAcrossBackends
// verifies that four padding bits are applied at each three-pixel row boundary,
// rather than allowing packed samples to continue into the next row.
func TestRenderEPSCompleteDeviceNFiveColorant12BitMultiPixelRowsAcrossBackends(t *testing.T) {
	const width, height = 3, 2
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 3 2
[/DeviceN [/Cyan /Magenta /Yellow /Black /Orange] /DeviceRGB
 { exch pop exch pop exch pop exch pop dup 1 exch sub 0 }] setcolorspace
/samples <000000000000fff000000000000000000000000000fff0000000000000000000000000000fff0000000000000000> def
8 dict dup /ImageType 1 put dup /Width 3 put dup /Height 2 put
dup /BitsPerComponent 12 put dup /ImageMatrix [3 0 0 -2 0 2] put
dup /Decode [0 1 0 1 0 1 0 1 0 1] put
dup /DataSource samples put image
%%EOF
`)
	red := color.RGBA{R: 255, A: 255}
	green := color.RGBA{G: 255, A: 255}
	wantRows := [][]color.RGBA{{red, green, red}, {green, red, green}}
	assertRows := func(t *testing.T, backend string, img image.Image) {
		t.Helper()
		if got := img.Bounds().Size(); got != (image.Point{X: width, Y: height}) {
			t.Fatalf("%s dimensions = %v; want %dx%d", backend, got, width, height)
		}
		matches := func(reverse bool) bool {
			for y := 0; y < height; y++ {
				wantY := y
				if reverse {
					wantY = height - 1 - y
				}
				for x := 0; x < width; x++ {
					got := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
					if got != wantRows[wantY][x] {
						return false
					}
				}
			}
			return true
		}
		if !matches(false) && !matches(true) {
			gotRows := make([][]color.RGBA, height)
			for y := 0; y < height; y++ {
				gotRows[y] = make([]color.RGBA, width)
				for x := 0; x < width; x++ {
					gotRows[y][x] = color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
				}
			}
			t.Fatalf("%s pixels = %v; want rows %v (or vertically reversed)", backend, gotRows, wantRows)
		}
	}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG multi-pixel five-colorant DeviceN: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	assertRows(t, "PNG", pngImage)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG multi-pixel five-colorant DeviceN: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode JPEG: %v", err)
	}
	if got := jpegImage.Bounds().Size(); got != (image.Point{X: width, Y: height}) {
		t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG multi-pixel five-colorant DeviceN: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode SVG: %v", err)
	}
	const dataPrefix = "data:image/png;base64,"
	if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, dataPrefix) {
		t.Fatalf("SVG images = %d; want one embedded PNG", len(svgDocument.Images))
	}
	embedded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, dataPrefix))
	if err != nil {
		t.Fatalf("decode SVG data URI: %v", err)
	}
	embeddedPNG, err := png.Decode(bytes.NewReader(embedded))
	if err != nil {
		t.Fatalf("decode embedded PNG: %v", err)
	}
	assertRows(t, "SVG embedded PNG", embeddedPNG)

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF multi-pixel five-colorant DeviceN: %v", err)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	firstRow := []byte{255, 0, 0, 0, 255, 0, 255, 0, 0}
	secondRow := []byte{0, 255, 0, 255, 0, 0, 0, 255, 0}
	forward := append(append([]byte(nil), firstRow...), secondRow...)
	reverse := append(append([]byte(nil), secondRow...), firstRow...)
	if len(rgbStreams) != 1 || (!bytes.Equal(rgbStreams[0], forward) && !bytes.Equal(rgbStreams[0], reverse)) {
		t.Fatalf("PDF DeviceN RGB stream = %v; want independently padded rows %v (or reversed %v)", rgbStreams, forward, reverse)
	}
}
