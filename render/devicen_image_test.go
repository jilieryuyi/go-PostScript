package render

import (
	"bytes"
	"compress/zlib"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"reflect"
	"strings"
	"strconv"
	"testing"
)

// TestRenderEPSDeviceNNoneImageAcrossBackends checks that a mixed DeviceN
// colorant list retains the /None tint slot and produces the same alternate
// RGB sample in every public output backend.
func TestRenderEPSDeviceNNoneImageAcrossBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 1 1
[/DeviceN [/None /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace
8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put
dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put
dup /DataSource <40c0> put dup /Decode [0 1 0 1] put image
%%EOF
`)
	want := color.RGBA{G: 192, A: 255}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG DeviceN /None image: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode DeviceN PNG: %v", err)
	}
	if got := color.RGBAModel.Convert(pngImage.At(pngImage.Bounds().Min.X, pngImage.Bounds().Min.Y)).(color.RGBA); got != want {
		t.Fatalf("PNG DeviceN pixel = %+v; want %+v", got, want)
	}

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG DeviceN /None image: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode DeviceN JPEG: %v", err)
	}
	jpegPixel := color.RGBAModel.Convert(jpegImage.At(jpegImage.Bounds().Min.X, jpegImage.Bounds().Min.Y)).(color.RGBA)
	if jpegPixel.G < 150 || jpegPixel.G > 230 || jpegPixel.R > 45 || jpegPixel.B > 45 {
		t.Fatalf("JPEG DeviceN pixel = %+v; want lossy approximation of %+v", jpegPixel, want)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG DeviceN /None image: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode DeviceN SVG: %v", err)
	}
	if len(svgDocument.Images) != 1 {
		t.Fatalf("SVG image count = %d; want 1: %s", len(svgDocument.Images), svgOutput.String())
	}
	const dataPrefix = "data:image/png;base64,"
	if !strings.HasPrefix(svgDocument.Images[0].Href, dataPrefix) {
		t.Fatalf("SVG image href = %q; want embedded PNG data URI", svgDocument.Images[0].Href)
	}
	embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, dataPrefix))
	if err != nil {
		t.Fatalf("decode SVG image data URI: %v", err)
	}
	embeddedImage, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode embedded DeviceN PNG: %v", err)
	}
	if got := color.RGBAModel.Convert(embeddedImage.At(0, 0)).(color.RGBA); got != want {
		t.Fatalf("SVG embedded DeviceN pixel = %+v; want %+v", got, want)
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF DeviceN /None image: %v", err)
	}
	if !bytes.HasPrefix(pdfOutput.Bytes(), []byte("%PDF-")) {
		t.Fatalf("DeviceN PDF has invalid header: %q", pdfOutput.Bytes()[:min(8, pdfOutput.Len())])
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(rgbStreams) != 1 || !bytes.Equal(rgbStreams[0], []byte{0, 192, 0}) {
		t.Fatalf("PDF DeviceN RGB streams = %v; want one exact [0 192 0] stream", rgbStreams)
	}
}


// TestRenderEPSDeviceNAllNoneImageProducesNoVisibleOutput verifies that an
// all-/None DeviceN image is suppressed consistently by every public backend.
func TestRenderEPSDeviceNAllNoneImageProducesNoVisibleOutput(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 2 2
[/DeviceN [/None /None] /DeviceRGB { 1 0 0 }] setcolorspace
8 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put
dup /BitsPerComponent 8 put dup /ImageMatrix [2 0 0 2 0 0] put
dup /DataSource <ffffffffffffffff> put image
%%EOF
`)

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG all-/None DeviceN image: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode all-/None PNG: %v", err)
	}
	for y := pngImage.Bounds().Min.Y; y < pngImage.Bounds().Max.Y; y++ {
		for x := pngImage.Bounds().Min.X; x < pngImage.Bounds().Max.X; x++ {
			if got := color.RGBAModel.Convert(pngImage.At(x, y)).(color.RGBA); got.A != 0 {
				t.Fatalf("PNG pixel (%d,%d) = %+v; want transparent", x, y, got)
			}
		}
	}

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG all-/None DeviceN image: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode all-/None JPEG: %v", err)
	}
	for y := jpegImage.Bounds().Min.Y; y < jpegImage.Bounds().Max.Y; y++ {
		for x := jpegImage.Bounds().Min.X; x < jpegImage.Bounds().Max.X; x++ {
			got := color.RGBAModel.Convert(jpegImage.At(x, y)).(color.RGBA)
			if got.R < 245 || got.G < 245 || got.B < 245 {
				t.Fatalf("JPEG pixel (%d,%d) = %+v; want white background", x, y, got)
			}
		}
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG all-/None DeviceN image: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode all-/None SVG: %v", err)
	}
	if len(svgDocument.Images) != 0 {
		t.Fatalf("SVG contains %d image elements; want none: %s", len(svgDocument.Images), svgOutput.String())
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF all-/None DeviceN image: %v", err)
	}
	if !bytes.HasPrefix(pdfOutput.Bytes(), []byte("%PDF-")) {
		t.Fatalf("all-/None PDF has invalid header")
	}
	if bytes.Contains(pdfOutput.Bytes(), []byte("/Subtype /Image")) {
		t.Fatalf("PDF contains an image XObject for an all-/None image")
	}
}


// TestRenderEPSDeviceN12BitDecodeAcrossRowsAndBackends verifies row-aligned
// 12-bit DeviceN samples and per-colorant Decode mapping through all public
// output backends. The second colorant is decoded from [0, 1] into [0, 0.5],
// so its full-scale first-row sample becomes half-intensity green.
func TestRenderEPSDeviceN12BitDecodeAcrossRowsAndBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 1 2
[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace
8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 2 put
dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 -1 0 2] put
dup /DataSource <800fff000000> put dup /Decode [0 1 0 0.5] put image
%%EOF
`)
	wantPixels := map[color.RGBA]int{{G: 128, A: 255}: 1, {A: 255}: 1}
	assertPixels := func(t *testing.T, img image.Image) {
		t.Helper()
		got := make(map[color.RGBA]int)
		for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
			for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
				pixel := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
				got[pixel]++
			}
		}
		if !reflect.DeepEqual(got, wantPixels) {
			t.Fatalf("DeviceN pixels = %v; want %v", got, wantPixels)
		}
	}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG 12-bit DeviceN: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode 12-bit DeviceN PNG: %v", err)
	}
	assertPixels(t, pngImage)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG 12-bit DeviceN: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode 12-bit DeviceN JPEG: %v", err)
	}
	if jpegImage.Bounds().Dx() != 1 || jpegImage.Bounds().Dy() != 2 {
		t.Fatalf("JPEG dimensions = %v; want 1x2", jpegImage.Bounds())
	}
	seenMidLuma, seenDark := false, false
	for y := jpegImage.Bounds().Min.Y; y < jpegImage.Bounds().Max.Y; y++ {
		pixel := color.RGBAModel.Convert(jpegImage.At(jpegImage.Bounds().Min.X, y)).(color.RGBA)
		luma := (299*int(pixel.R) + 587*int(pixel.G) + 114*int(pixel.B)) / 1000
		if luma >= 45 && luma <= 115 {
			seenMidLuma = true
		} else if luma < 35 {
			seenDark = true
		}
	}
	if !seenMidLuma || !seenDark {
		t.Fatalf("JPEG DeviceN rows do not contain half-green and black luminance samples: mid=%v dark=%v", seenMidLuma, seenDark)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG 12-bit DeviceN: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode 12-bit DeviceN SVG: %v", err)
	}
	if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, "data:image/png;base64,") {
		t.Fatalf("SVG images = %d; want one embedded PNG", len(svgDocument.Images))
	}
	embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, "data:image/png;base64,"))
	if err != nil {
		t.Fatalf("decode 12-bit SVG image data URI: %v", err)
	}
	embeddedImage, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode 12-bit SVG embedded PNG: %v", err)
	}
	assertPixels(t, embeddedImage)

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF 12-bit DeviceN: %v", err)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	wantPDFSamples := []byte{0, 128, 0, 0, 0, 0}
	if len(rgbStreams) != 1 || len(rgbStreams[0]) != len(wantPDFSamples) {
		t.Fatalf("PDF DeviceN RGB streams = %v; want one 6-byte two-pixel stream", rgbStreams)
	}
	if !bytes.Equal(rgbStreams[0], wantPDFSamples) && !bytes.Equal(rgbStreams[0], []byte{0, 0, 0, 0, 128, 0}) {
		t.Fatalf("PDF 12-bit DeviceN samples = %v; want one half-green and one black pixel", rgbStreams[0])
	}
}

// TestRenderEPSDeviceNNonePackedDecodeTruncationAcrossBackends verifies that
// mixed /None colorants retain their packed tint slots and per-component
// Decode mapping when a procedure-backed image source ends mid-scanline.
func TestRenderEPSDeviceNNonePackedDecodeTruncationAcrossBackends(t *testing.T) {
	const width, height, completeRows = 16, 16, 4
	firstRow := strings.Repeat("40c080ff", width/2)
	source := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
[/DeviceN [/None /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace
/n 0 def
8 dict dup /ImageType 1 put dup /Width %d put dup /Height %d put
dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 -1 0 %d] put
dup /Decode [0 1 0 0.5] put
dup /DataSource {
  n %d lt { /n n 1 add def <%s> }
  { n %d eq { /n n 1 add def <ff> } { <> } ifelse } ifelse
} put image
%%%%EOF
`, width, height, width, height, height, completeRows, firstRow, completeRows))

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG mixed /None truncated DeviceN: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode mixed /None PNG: %v", err)
	}
	if got := pngImage.Bounds().Size(); got != (image.Point{X: width, Y: height}) {
		t.Fatalf("PNG dimensions = %v; want %dx%d", got, width, height)
	}
	pngColors := map[color.NRGBA]int{}
	for y := pngImage.Bounds().Min.Y; y < pngImage.Bounds().Max.Y; y++ {
		for x := pngImage.Bounds().Min.X; x < pngImage.Bounds().Max.X; x++ {
			pixel := color.NRGBAModel.Convert(pngImage.At(x, y)).(color.NRGBA)
			pngColors[pixel]++
		}
	}
	wantPNGColors := map[color.NRGBA]int{
		{G: 96, A: 255}:  completeRows * width / 2,
		{G: 128, A: 255}: completeRows * width / 2,
		{}:               width * (height - completeRows),
	}
	if !reflect.DeepEqual(pngColors, wantPNGColors) {
		t.Fatalf("PNG pixels = %v; want %v", pngColors, wantPNGColors)
	}

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG mixed /None truncated DeviceN: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode mixed /None JPEG: %v", err)
	}
	if got := jpegImage.Bounds().Size(); got != (image.Point{X: width, Y: height}) {
		t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height)
	}
	nearWhite, green := 0, 0
	for y := jpegImage.Bounds().Min.Y; y < jpegImage.Bounds().Max.Y; y++ {
		for x := jpegImage.Bounds().Min.X; x < jpegImage.Bounds().Max.X; x++ {
			r, g, b, _ := jpegImage.At(x, y).RGBA()
			if r >= 0xe000 && g >= 0xe000 && b >= 0xe000 {
				nearWhite++
			}
			if r <= 0x5000 && g >= 0x7000 && b <= 0x5000 {
				green++
			}
		}
	}
	if nearWhite < width*(height-completeRows)/2 {
		t.Fatalf("JPEG near-white pixels = %d; want transparent remainder composited onto white", nearWhite)
	}
	if green == 0 {
		t.Fatal("JPEG contains no recognizable green samples from the decoded DeviceN rows")
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG mixed /None truncated DeviceN: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode mixed /None SVG: %v", err)
	}
	if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, "data:image/png;base64,") {
		t.Fatalf("SVG image count/data URI = %d/%q; want one embedded PNG", len(svgDocument.Images), svgDocument.Images[0].Href)
	}
	embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, "data:image/png;base64,"))
	if err != nil {
		t.Fatalf("decode SVG image data URI: %v", err)
	}
	embeddedImage, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode SVG embedded PNG: %v", err)
	}
	svgColors := map[color.NRGBA]int{}
	for y := embeddedImage.Bounds().Min.Y; y < embeddedImage.Bounds().Max.Y; y++ {
		for x := embeddedImage.Bounds().Min.X; x < embeddedImage.Bounds().Max.X; x++ {
			pixel := color.NRGBAModel.Convert(embeddedImage.At(x, y)).(color.NRGBA)
			svgColors[pixel]++
		}
	}
	if !reflect.DeepEqual(svgColors, wantPNGColors) {
		t.Fatalf("SVG embedded PNG pixels = %v; want %v", svgColors, wantPNGColors)
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF mixed /None truncated DeviceN: %v", err)
	}
	pdfBytes := pdfOutput.Bytes()
	if !bytes.HasPrefix(pdfBytes, []byte("%PDF-")) {
		t.Fatal("mixed /None truncated DeviceN PDF has invalid header")
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfBytes, "/DeviceRGB")
	green96, green128 := 0, 0
	for _, samples := range rgbStreams {
		for offset := 0; offset+2 < len(samples); offset += 3 {
			switch {
			case samples[offset] == 0 && samples[offset+1] == 96 && samples[offset+2] == 0:
				green96++
			case samples[offset] == 0 && samples[offset+1] == 128 && samples[offset+2] == 0:
				green128++
			}
		}
	}
	wantEach := completeRows * width / 2
	if green96 != wantEach || green128 != wantEach {
		t.Fatalf("PDF decoded RGB samples green-96/green-128 = %d/%d; want %d/%d", green96, green128, wantEach, wantEach)
	}
	maskSamples := decodePDFSoftMaskSamples(t, pdfBytes)
	if len(maskSamples) != width*height {
		t.Fatalf("PDF soft-mask length = %d; want %d", len(maskSamples), width*height)
	}
	opaque, transparent := 0, 0
	for _, alpha := range maskSamples {
		switch alpha {
		case 255:
			opaque++
		case 0:
			transparent++
		default:
			t.Fatalf("PDF soft-mask alpha = %d; want 0 or 255", alpha)
		}
	}
	if opaque != completeRows*width || transparent != width*(height-completeRows) {
		t.Fatalf("PDF soft-mask opaque/transparent counts = %d/%d; want %d/%d",
			opaque, transparent, completeRows*width, width*(height-completeRows))
	}
}

// TestRenderEPSDeviceNNonePackedDecodeTruncationAtLowBitDepths verifies that
// mixed /None colorants preserve component alignment, Decode mapping, and
// incomplete-row transparency for packed 1-, 2-, and 4-bit image samples.
func TestRenderEPSDeviceNNonePackedDecodeTruncationAtLowBitDepths(t *testing.T) {
	tests := []struct {
		name, firstRow string
		bits           int
		wantGreen      []byte
	}{
		{name: "1-bit", bits: 1, firstRow: "4440", wantGreen: []byte{128, 0, 128, 0, 128}},
		{name: "2-bit", bits: 2, firstRow: "321030", wantGreen: []byte{128, 85, 43, 0, 128}},
		{name: "4-bit", bits: 4, firstRow: "0f0804000f", wantGreen: []byte{128, 68, 34, 0, 128}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			const width, height = 5, 16
			source := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
[/DeviceN [/None /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace
/n 0 def
8 dict dup /ImageType 1 put dup /Width %d put dup /Height %d put
dup /BitsPerComponent %d put dup /ImageMatrix [1 0 0 -1 0 %d] put
dup /Decode [0 1 0 0.5] put
dup /DataSource {
  n 0 eq { /n 1 def <%s> }
  { n 1 eq { /n 2 def <ff> } { <> } ifelse } ifelse
} put image
%%%%EOF
`, width, height, width, height, test.bits, height, test.firstRow))

			wantPixels := make(map[color.NRGBA]int, len(test.wantGreen))
			for _, green := range test.wantGreen {
				wantPixels[color.NRGBA{G: green, A: 255}]++
			}
			assertPixels := func(t *testing.T, decoded image.Image) {
				t.Helper()
				if got := decoded.Bounds().Size(); got != (image.Point{X: width, Y: height}) {
					t.Fatalf("image dimensions = %v; want %dx%d", got, width, height)
				}
				gotPixels := make(map[color.NRGBA]int)
				transparent := 0
				for y := decoded.Bounds().Min.Y; y < decoded.Bounds().Max.Y; y++ {
					for x := decoded.Bounds().Min.X; x < decoded.Bounds().Max.X; x++ {
						pixel := color.NRGBAModel.Convert(decoded.At(x, y)).(color.NRGBA)
						if pixel.A == 0 {
							transparent++
						} else {
							gotPixels[pixel]++
						}
					}
				}
				if !reflect.DeepEqual(gotPixels, wantPixels) {
					t.Fatalf("opaque pixels = %v; want %v", gotPixels, wantPixels)
				}
				if transparent != width*(height-1) {
					t.Fatalf("transparent pixels = %d; want %d", transparent, width*(height-1))
				}
			}

			var pngOutput bytes.Buffer
			if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
				t.Fatalf("RenderPNG: %v", err)
			}
			decodedPNG, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode PNG: %v", err)
			}
			assertPixels(t, decodedPNG)

			var jpegOutput bytes.Buffer
			if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
				t.Fatalf("RenderJPEG: %v", err)
			}
			decodedJPEG, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode JPEG: %v", err)
			}
			if got := decodedJPEG.Bounds().Size(); got != (image.Point{X: width, Y: height}) {
				t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height)
			}
			whitePixels := 0
			for y := decodedJPEG.Bounds().Min.Y; y < decodedJPEG.Bounds().Max.Y; y++ {
				for x := decodedJPEG.Bounds().Min.X; x < decodedJPEG.Bounds().Max.X; x++ {
					r, g, b, _ := decodedJPEG.At(x, y).RGBA()
					if r >= 0xe000 && g >= 0xe000 && b >= 0xe000 {
						whitePixels++
					}
				}
			}
			if whitePixels < width*(height-1)/2 {
				t.Fatalf("JPEG near-white pixels = %d; want transparent remainder composited onto white", whitePixels)
			}

			var svgOutput bytes.Buffer
			if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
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
				t.Fatalf("SVG image href = %q; want embedded PNG data URI", svgDocument.Images[0].Href)
			}
			embedded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, prefix))
			if err != nil {
				t.Fatalf("decode SVG image data URI: %v", err)
			}
			embeddedPNG, err := png.Decode(bytes.NewReader(embedded))
			if err != nil {
				t.Fatalf("decode SVG embedded PNG: %v", err)
			}
			assertPixels(t, embeddedPNG)

			var pdfOutput bytes.Buffer
			if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
				t.Fatalf("RenderPDF: %v", err)
			}
			pdfBytes := pdfOutput.Bytes()
			if !bytes.HasPrefix(pdfBytes, []byte("%PDF-")) {
				t.Fatal("PDF has invalid header")
			}
			rgbStreams := decodePDFFlateImageStreams(t, pdfBytes, "/DeviceRGB")
			mask := decodePDFSoftMaskSamples(t, pdfBytes)
			if len(mask) != width*height {
				t.Fatalf("PDF soft-mask length = %d; want %d", len(mask), width*height)
			}
			if len(rgbStreams) != 1 {
				t.Fatalf("PDF DeviceRGB stream count = %d; want 1", len(rgbStreams))
			}
			if got, want := len(rgbStreams[0]), width*height*3; got != want {
				t.Fatalf("PDF DeviceRGB sample length = %d; want %d", got, want)
			}
			gotGreen := make(map[byte]int)
			for pixel, alpha := range mask {
				if alpha != 255 {
					continue
				}
				offset := pixel * 3
				samples := rgbStreams[0]
				if samples[offset] == 0 && samples[offset+2] == 0 {
					gotGreen[samples[offset+1]]++
				}
			}
			wantGreenCounts := make(map[byte]int)
			for _, green := range test.wantGreen {
				wantGreenCounts[green]++
			}
			if !reflect.DeepEqual(gotGreen, wantGreenCounts) {
				t.Fatalf("PDF opaque green samples = %v; want %v", gotGreen, wantGreenCounts)
			}
			opaque, transparent := 0, 0
			for _, alpha := range mask {
				switch alpha {
				case 255:
					opaque++
				case 0:
					transparent++
				default:
					t.Fatalf("PDF soft-mask alpha = %d; want 0 or 255", alpha)
				}
			}
			if opaque != width || transparent != width*(height-1) {
				t.Fatalf("PDF soft-mask opaque/transparent counts = %d/%d; want %d/%d",
					opaque, transparent, width, width*(height-1))
			}
		})
	}
}



// TestRenderEPSDeviceNNonePDFImageSoftMaskObjectGraph verifies that a
// truncated mixed-/None DeviceN image is serialized as one RGB image XObject
// whose /SMask points to the distinct DeviceGray image XObject.

func parsePDFXRefEntry(line []byte, offset, generation *int, status *byte) error {
	fields := strings.Fields(string(line))
	if len(fields) != 3 || len(fields[2]) != 1 {
		return fmt.Errorf("invalid xref entry %q", line)
	}
	var err error
	if *offset, err = strconv.Atoi(fields[0]); err != nil {
		return err
	}
	if *generation, err = strconv.Atoi(fields[1]); err != nil {
		return err
	}
	*status = fields[2][0]
	return nil
}

func TestRenderEPSDeviceNNonePDFImageSoftMaskObjectGraph(t *testing.T) {
	const width, height, completeRows = 16, 16, 4
	firstRow := strings.Repeat("40c080ff", width/2)
	source := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
[/DeviceN [/None /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace
/n 0 def
8 dict dup /ImageType 1 put dup /Width %d put dup /Height %d put
dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 -1 0 %d] put
dup /Decode [0 1 0 0.5] put
dup /DataSource {
  n %d lt { /n n 1 add def <%s> }
  { n %d eq { /n n 1 add def <ff> } { <> } ifelse } ifelse
} put image
%%%%EOF
`, width, height, width, height, height, completeRows, firstRow, completeRows))

	var output bytes.Buffer
	if _, err := RenderPDF(source, &output, Options{}); err != nil {
		t.Fatalf("RenderPDF mixed-/None DeviceN: %v", err)
	}
	pdfBytes := output.Bytes()
	if !bytes.HasPrefix(pdfBytes, []byte("%PDF-")) {
		t.Fatal("mixed-/None DeviceN PDF has invalid header")
	}

	// Read the classic xref table so object classification is based on actual
	// indirect objects, not incidental dictionary-like bytes inside streams.
	xrefAt := bytes.Index(pdfBytes, []byte("\nxref\n"))
	if xrefAt < 0 {
		t.Fatal("PDF has no classic xref table")
	}
	xrefAt++
	var objectCount int
	if _, err := fmt.Sscanf(string(pdfBytes[xrefAt:]), "xref\n0 %d", &objectCount); err != nil {
		t.Fatalf("parse xref object count: %v", err)
	}
	subsectionStart := xrefAt + len("xref\n")
	headerEndRelative := bytes.IndexByte(pdfBytes[subsectionStart:], '\n')
	if headerEndRelative < 0 {
		t.Fatal("PDF xref subsection header is truncated")
	}
	entryAt := subsectionStart + headerEndRelative + 1
	// The first xref entry describes free object 0; object-number iteration
	// below starts at 1, so skip that entry before reading object offsets.
	entryAt += 20
	type imageObject struct {
		number int
		dict   []byte
	}
	var imageObjects []imageObject
	var streamObjectDictionaries []string
	for number := 1; number < objectCount; number++ {
		if entryAt+20 > len(pdfBytes) {
			t.Fatalf("xref entry %d is truncated", number)
		}
		var offset, generation int
		var status byte
		if err := parsePDFXRefEntry(pdfBytes[entryAt : entryAt+20], &offset, &generation, &status); err != nil {
			t.Fatalf("parse xref entry %d: %v", number, err)
		}
		entryAt += 20
		if status != 'n' {
			continue
		}
		if offset < 0 || offset >= len(pdfBytes) {
			t.Fatalf("object %d has invalid xref offset %d", number, offset)
		}
		objectEndRelative := bytes.Index(pdfBytes[offset:], []byte("\nendobj"))
		if objectEndRelative < 0 {
			t.Fatalf("object %d has no endobj marker", number)
		}
		objectBytes := pdfBytes[offset : offset+objectEndRelative]
		streamAt := bytes.Index(objectBytes, []byte("\nstream\n"))
		dictionary := objectBytes
		if streamAt >= 0 {
			dictionary = objectBytes[:streamAt]
			streamObjectDictionaries = append(streamObjectDictionaries, fmt.Sprintf("%d: %s", number, dictionary))
		}
		if bytes.Contains(dictionary, []byte("/Subtype /Image")) {
			imageObjects = append(imageObjects, imageObject{number: number, dict: dictionary})
		}
	}
	if len(imageObjects) != 2 {
		t.Fatalf("PDF image XObject count = %d; want one RGB image plus one soft mask (image objects=%v; stream dictionaries=%s)",
			len(imageObjects), imageObjects, strings.Join(streamObjectDictionaries, " | "))
	}

	rgbObjects, grayObjects := make(map[int][]byte), make(map[int][]byte)
	for _, object := range imageObjects {
		switch {
		case bytes.Contains(object.dict, []byte("/ColorSpace /DeviceRGB")):
			rgbObjects[object.number] = object.dict
		case bytes.Contains(object.dict, []byte("/ColorSpace /DeviceGray")):
			grayObjects[object.number] = object.dict
		default:
			t.Fatalf("image object %d has unexpected color space dictionary: %s", object.number, object.dict)
		}
	}
	if len(rgbObjects) != 1 || len(grayObjects) != 1 {
		t.Fatalf("PDF image color-space object counts: RGB=%d DeviceGray=%d; want 1 each", len(rgbObjects), len(grayObjects))
	}

	var rgbObjectNumber, maskObjectNumber int
	for number, dictionary := range rgbObjects {
		rgbObjectNumber = number
		if !bytes.Contains(dictionary, []byte("/Width 16 /Height 16")) {
			t.Fatalf("RGB image object %d has unexpected dimensions: %s", number, dictionary)
		}
		maskReferenceAt := bytes.Index(dictionary, []byte("/SMask "))
		if maskReferenceAt < 0 {
			t.Fatalf("RGB image object %d has no /SMask reference: %s", number, dictionary)
		}
		if _, err := fmt.Sscanf(string(dictionary[maskReferenceAt:]), "/SMask %d 0 R", &maskObjectNumber); err != nil {
			t.Fatalf("RGB image object %d has invalid /SMask reference: %v; dictionary=%s", number, err, dictionary)
		}
	}
	if maskObjectNumber == 0 || maskObjectNumber == rgbObjectNumber {
		t.Fatalf("RGB image object %d references invalid/self soft-mask object %d", rgbObjectNumber, maskObjectNumber)
	}
	maskDictionary, ok := grayObjects[maskObjectNumber]
	if !ok {
		t.Fatalf("RGB image /SMask references object %d, which is not the DeviceGray image XObject (objects=%v)", maskObjectNumber, grayObjects)
	}
	if bytes.Contains(maskDictionary, []byte("/SMask")) {
		t.Fatalf("DeviceGray soft-mask object %d unexpectedly has its own /SMask: %s", maskObjectNumber, maskDictionary)
	}
	if !bytes.Contains(maskDictionary, []byte("/Width 16 /Height 16")) {
		t.Fatalf("DeviceGray soft-mask object %d has unexpected dimensions: %s", maskObjectNumber, maskDictionary)
	}

	maskSamples := decodePDFSoftMaskSamples(t, pdfBytes)
	if len(maskSamples) != width*height {
		t.Fatalf("soft-mask decoded sample count = %d; want %d", len(maskSamples), width*height)
	}
	opaque, transparent := 0, 0
	for _, sample := range maskSamples {
		switch sample {
		case 255:
			opaque++
		case 0:
			transparent++
		default:
			t.Fatalf("soft-mask sample = %d; want binary alpha 0 or 255", sample)
		}
	}
	if opaque != completeRows*width || transparent != width*(height-completeRows) {
		t.Fatalf("soft-mask opaque/transparent counts = %d/%d; want %d/%d",
			opaque, transparent, completeRows*width, width*(height-completeRows))
	}
}


// TestRenderEPSDeviceNPDFImageSoftMaskSharingAcrossPages verifies that
// distinct DeviceN RGB images can share an identical soft mask, while a
// different alpha plane receives its own mask and page-local references
// continue to resolve to the canonical image objects across showpage.
func TestRenderEPSDeviceNPDFImageSoftMaskSharingAcrossPages(t *testing.T) {
	const width, height = 2, 3
	drawImage := func(x int, rows []string, partial string) string {
		var source strings.Builder
		fmt.Fprintf(&source, "gsave %d 0 translate\n", x)
		source.WriteString("/chunks [")
		for _, row := range rows {
			source.WriteString("<" + row + "> ")
		}
		source.WriteString("<" + partial + ">] def\n/n 0 def\n")
		fmt.Fprintf(&source, "8 dict dup /ImageType 1 put dup /Width %d put dup /Height %d put ", width, height)
		fmt.Fprintf(&source, "dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 -1 0 %d] put ", height)
		source.WriteString("dup /Decode [0 1 0 1] put ")
		source.WriteString("dup /DataSource { n chunks length ge { <> } { chunks n get /n n 1 add def } ifelse } put image\ngrestore\n")
		return source.String()
	}
	// The first two images have different RGB samples but identical alpha:
	// one complete row followed by a partial row and EOF. The third image has
	// two complete rows, so its mask must be distinct from the first pair.
	imageA := drawImage(0, []string{"00400080"}, "ff")
	imageB := drawImage(4, []string{"00c000e0"}, "ff")
	imageC := drawImage(8, []string{"00200040", "006000a0"}, "ff")
	var document strings.Builder
	document.WriteString("%!PS-Adobe-3.0\n%%BoundingBox: 0 0 12 3\n")
	document.WriteString("[/DeviceN [/None /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace\n")
	for page := 0; page < 2; page++ {
		document.WriteString(imageA)
		document.WriteString(imageB)
		document.WriteString(imageC)
		if page == 0 {
			document.WriteString("showpage\n")
		}
	}
	document.WriteString("%%EOF\n")

	var output bytes.Buffer
	info, err := RenderPDF([]byte(document.String()), &output, Options{})
	if err != nil {
		t.Fatalf("RenderPDF multi-page DeviceN images: %v", err)
	}
	if info.Pages != 2 {
		t.Fatalf("PDF page count = %d; want 2", info.Pages)
	}
	pdfBytes := output.Bytes()
	if !bytes.HasPrefix(pdfBytes, []byte("%PDF-")) {
		t.Fatal("multi-page DeviceN PDF has invalid header")
	}

	type parsedObject struct {
		dictionary []byte
		stream     []byte
	}
	xrefAt := bytes.Index(pdfBytes, []byte("\nxref\n"))
	if xrefAt < 0 {
		t.Fatal("PDF has no classic xref table")
	}
	xrefAt++
	var objectCount int
	if _, err := fmt.Sscanf(string(pdfBytes[xrefAt:]), "xref\n0 %d", &objectCount); err != nil {
		t.Fatalf("parse xref object count: %v", err)
	}
	subsectionStart := xrefAt + len("xref\n")
	headerEnd := bytes.IndexByte(pdfBytes[subsectionStart:], '\n')
	if headerEnd < 0 {
		t.Fatal("PDF xref subsection header is truncated")
	}
	entryAt := subsectionStart + headerEnd + 1
	// The first xref entry describes free object 0; object-number iteration
	// below starts at 1, so skip that entry before reading object offsets.
	entryAt += 20
	objects := make(map[int]parsedObject, objectCount)
	for number := 1; number < objectCount; number++ {
		if entryAt+20 > len(pdfBytes) {
			t.Fatalf("xref entry %d is truncated", number)
		}
		var offset, generation int
		var status byte
		if err := parsePDFXRefEntry(pdfBytes[entryAt : entryAt+20], &offset, &generation, &status); err != nil {
			t.Fatalf("parse xref entry %d: %v", number, err)
		}
		entryAt += 20
		if status != 'n' {
			continue
		}
		if offset < 0 || offset >= len(pdfBytes) {
			t.Fatalf("object %d has invalid xref offset %d", number, offset)
		}
		objectEnd := bytes.Index(pdfBytes[offset:], []byte("\nendobj"))
		if objectEnd < 0 {
			t.Fatalf("object %d has no endobj marker", number)
		}
		objectBytes := pdfBytes[offset : offset+objectEnd]
		parsed := parsedObject{dictionary: objectBytes}
		streamAt := bytes.Index(objectBytes, []byte("\nstream\n"))
		if streamAt >= 0 {
			streamStart := streamAt + len("\nstream\n")
			streamEnd := bytes.Index(objectBytes[streamStart:], []byte("\nendstream"))
			if streamEnd < 0 {
				t.Fatalf("object %d stream has no endstream marker", number)
			}
			parsed.dictionary = objectBytes[:streamAt]
			streamBytes := objectBytes[streamStart : streamStart+streamEnd]
			if bytes.Contains(parsed.dictionary, []byte("/Filter /FlateDecode")) {
				reader, err := zlib.NewReader(bytes.NewReader(streamBytes))
				if err != nil {
					t.Fatalf("open object %d Flate stream: %v", number, err)
				}
				parsed.stream, err = io.ReadAll(reader)
				closeErr := reader.Close()
				if err != nil {
					t.Fatalf("decode object %d Flate stream: %v", number, err)
				}
				if closeErr != nil {
					t.Fatalf("close object %d Flate stream: %v", number, closeErr)
				}
			} else {
				// Page content streams are intentionally uncompressed. Only
				// decode streams whose object dictionary declares FlateDecode.
				parsed.stream = append([]byte(nil), streamBytes...)
			}
		}
		objects[number] = parsed
	}

	rgbBySamples := make(map[string]int)
	grayObjects := make(map[int]parsedObject)
	rgbMaskReferences := make(map[int]int)
	for number, object := range objects {
		if !bytes.Contains(object.dictionary, []byte("/Subtype /Image")) {
			continue
		}
		switch {
		case bytes.Contains(object.dictionary, []byte("/ColorSpace /DeviceRGB")):
			key := string(object.stream)
			if _, exists := rgbBySamples[key]; exists {
				t.Fatalf("duplicate RGB image stream unexpectedly has separate objects %d and %d", rgbBySamples[key], number)
			}
			rgbBySamples[key] = number
			maskAt := bytes.Index(object.dictionary, []byte("/SMask "))
			if maskAt < 0 {
				t.Fatalf("RGB image object %d has no /SMask: %s", number, object.dictionary)
			}
			var maskNumber int
			if _, err := fmt.Sscanf(string(object.dictionary[maskAt:]), "/SMask %d 0 R", &maskNumber); err != nil {
				t.Fatalf("parse RGB image object %d /SMask: %v", number, err)
			}
			rgbMaskReferences[number] = maskNumber
		case bytes.Contains(object.dictionary, []byte("/ColorSpace /DeviceGray")):
			grayObjects[number] = object
		default:
			t.Fatalf("image object %d has unknown color space: %s", number, object.dictionary)
		}
	}
	if len(rgbBySamples) != 3 || len(grayObjects) != 2 {
		t.Fatalf("PDF Image XObject counts: RGB=%d DeviceGray=%d; want 3 RGB and 2 shared masks", len(rgbBySamples), len(grayObjects))
	}

	wantRGB := map[string]int{
		string([]byte{0, 64, 0, 0, 128, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}): 1,
		string([]byte{0, 192, 0, 0, 224, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}): 2,
		string([]byte{0, 32, 0, 0, 64, 0, 0, 96, 0, 0, 160, 0, 0, 0, 0, 0, 0, 0}): 3,
	}
	for samples, wantIndex := range wantRGB {
		objectNumber, ok := rgbBySamples[samples]
		if !ok {
			t.Fatalf("PDF RGB sample plane %d was not serialized exactly; got sample planes %v", wantIndex, len(rgbBySamples))
		}
		if objectNumber <= 0 {
			t.Fatalf("RGB sample plane %d has invalid object number %d", wantIndex, objectNumber)
		}
	}
	maskFor := func(samples []byte) int {
		return rgbMaskReferences[rgbBySamples[string(samples)]]
	}
	maskA := maskFor([]byte{0, 64, 0, 0, 128, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0})
	maskB := maskFor([]byte{0, 192, 0, 0, 224, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0})
	maskC := maskFor([]byte{0, 32, 0, 0, 64, 0, 0, 96, 0, 0, 160, 0, 0, 0, 0, 0, 0, 0})
	if maskA == 0 || maskA != maskB {
		t.Fatalf("equal alpha planes should share one soft-mask object: A=%d B=%d", maskA, maskB)
	}
	if maskC == 0 || maskC == maskA {
		t.Fatalf("different alpha planes must use distinct soft-mask objects: shared=%d distinct=%d", maskA, maskC)
	}
	for objectNumber, want := range map[int][]byte{
		maskA: {255, 255, 0, 0, 0, 0},
		maskC: {255, 255, 255, 255, 0, 0},
	} {
		mask, ok := grayObjects[objectNumber]
		if !ok {
			t.Fatalf("/SMask reference %d does not resolve to a DeviceGray image object", objectNumber)
		}
		if !bytes.Equal(mask.stream, want) {
			t.Fatalf("soft-mask object %d samples = %v; want %v", objectNumber, mask.stream, want)
		}
	}

	var pageObjects []int
	for number, object := range objects {
		if bytes.Contains(object.dictionary, []byte("/Type /Page /Parent")) {
			pageObjects = append(pageObjects, number)
		}
	}
	if len(pageObjects) != 2 {
		t.Fatalf("PDF page object count = %d; want 2", len(pageObjects))
	}
	for _, pageNumber := range pageObjects {
		page := objects[pageNumber].dictionary
		for name, samples := range map[string][]byte{
			"Im1": {0, 64, 0, 0, 128, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			"Im2": {0, 192, 0, 0, 224, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0},
			"Im3": {0, 32, 0, 0, 64, 0, 0, 96, 0, 0, 160, 0, 0, 0, 0, 0, 0, 0},
		} {
			imageNumber := rgbBySamples[string(samples)]
			reference := []byte(fmt.Sprintf("/%s %d 0 R", name, imageNumber))
			if !bytes.Contains(page, reference) {
				t.Fatalf("page object %d does not map %s to canonical image object %d", pageNumber, name, imageNumber)
			}
		}
	}
}

// TestRenderEPSDeviceN12BitProcedurePartialRowEOFAcrossBackends verifies that
// a DeviceN ImageType 1 procedure source retains complete rows but discards
// packed samples from a trailing incomplete row after the source reaches EOF.
func TestRenderEPSDeviceN12BitProcedurePartialRowEOFAcrossBackends(t *testing.T) {
	const width, height = 2, 2
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 2 2
[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace
/chunks [<000fff> <8000> <00ffff> <ff>] def
/n 0 def
8 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put
dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 -1 0 2] put
dup /Decode [0 1 0 0.5] put
dup /DataSource {
  n chunks length ge { <> } { chunks n get /n n 1 add def } ifelse
} put image
%%EOF
`)
	wantPixels := map[color.RGBA]int{
		{G: 128, A: 255}: 1,
		{A: 255}:          1,
		{}:                2,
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
		t.Fatalf("RenderPNG 12-bit DeviceN partial-row EOF: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode 12-bit DeviceN PNG: %v", err)
	}
	assertPixels(t, "PNG DeviceN partial-row EOF", pngImage)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG 12-bit DeviceN partial-row EOF: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode 12-bit DeviceN JPEG: %v", err)
	}
	if got := jpegImage.Bounds().Size(); got != (image.Point{X: width, Y: height}) {
		t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height)
	}

	var redTotal, greenTotal, blueTotal int
	for y := jpegImage.Bounds().Min.Y; y < jpegImage.Bounds().Max.Y; y++ {
		for x := jpegImage.Bounds().Min.X; x < jpegImage.Bounds().Max.X; x++ {
			pixel := color.RGBAModel.Convert(jpegImage.At(x, y)).(color.RGBA)
			redTotal += int(pixel.R)
			greenTotal += int(pixel.G)
			blueTotal += int(pixel.B)
		}
	}
	if absInt(redTotal/4-128) > 25 || absInt(greenTotal/4-160) > 25 || absInt(blueTotal/4-128) > 25 {
		t.Fatalf("JPEG channel averages = %d,%d,%d; want approximately 128,160,128", redTotal/4, greenTotal/4, blueTotal/4)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG 12-bit DeviceN partial-row EOF: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode 12-bit DeviceN SVG: %v", err)
	}
	if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, "data:image/png;base64,") {
		t.Fatalf("SVG images = %d; want one embedded PNG", len(svgDocument.Images))
	}
	embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, "data:image/png;base64,"))
	if err != nil {
		t.Fatalf("decode 12-bit DeviceN SVG data URI: %v", err)
	}
	embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode 12-bit DeviceN embedded PNG: %v", err)
	}
	assertPixels(t, "SVG DeviceN partial-row EOF", embeddedPNG)

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF 12-bit DeviceN partial-row EOF: %v", err)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	opaqueRow := []byte{0, 128, 0, 0, 0, 0}
	transparentRow := []byte{0, 0, 0, 0, 0, 0}
	forward := append(append([]byte(nil), opaqueRow...), transparentRow...)
	reverse := append(append([]byte(nil), transparentRow...), opaqueRow...)
	if len(rgbStreams) != 1 || (!bytes.Equal(rgbStreams[0], forward) && !bytes.Equal(rgbStreams[0], reverse)) {
		t.Fatalf("PDF DeviceN RGB streams = %v; want one complete RGB row and one zero-filled row", rgbStreams)
	}
	maskSamples := decodePDFSoftMaskSamples(t, pdfOutput.Bytes())
	if len(maskSamples) != width*height {
		t.Fatalf("PDF DeviceN soft-mask length = %d; want %d", len(maskSamples), width*height)
	}
	opaque, transparent := 0, 0
	for _, alpha := range maskSamples {
		switch alpha {
		case 255:
			opaque++
		case 0:
			transparent++
		default:
			t.Fatalf("PDF DeviceN soft-mask alpha = %d; want 0 or 255", alpha)
		}
	}
	if opaque != width || transparent != width {
		t.Fatalf("PDF DeviceN soft-mask opaque/transparent counts = %d/%d; want %d/%d", opaque, transparent, width, width)
	}
}


// TestRenderEPSDeviceN12BitProcedureUnevenChunksAcrossBackends verifies that
// arbitrary procedure chunk boundaries preserve identical DeviceN pixels
// through PNG, JPEG, SVG, and PDF conversion.
func TestRenderEPSDeviceN12BitProcedureUnevenChunksAcrossBackends(t *testing.T) {
	cases := []struct {
		name   string
		chunks string
	}{
		{name: "one-byte boundary", chunks: "<00> <0fff800000> <ffffff>"},
		{name: "split packed sample", chunks: "<000f> <ff8000> <00ffffff>"},
		{name: "complete-row boundary", chunks: "<000fff8000> <00ffffff>"},
		{name: "four uneven chunks", chunks: "<000f> <ff> <800000ff> <ffff>"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			source := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 2 2
[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace
/chunks [%s] def
/n 0 def
8 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put
dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 -1 0 2] put
dup /Decode [0 1 0 0.5] put
dup /DataSource {
  n chunks length ge { <> } { chunks n get /n n 1 add def } ifelse
} put image
%%%%EOF
`, tc.chunks))
			wantPixels := map[color.RGBA]int{
				{G: 128, A: 255}: 1,
				{A: 255}: 1,
				{}: 2,
			}
			assertPixels := func(backend string, img image.Image) {
				t.Helper()
				if got := img.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) {
					t.Fatalf("%s dimensions = %v; want 2x2", backend, got)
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
				t.Fatalf("RenderPNG DeviceN uneven chunks: %v", err)
			}
			pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode DeviceN PNG: %v", err)
			}
			assertPixels("PNG", pngImage)

			var jpegOutput bytes.Buffer
			if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
				t.Fatalf("RenderJPEG DeviceN uneven chunks: %v", err)
			}
			jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode DeviceN JPEG: %v", err)
			}
			if got := jpegImage.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) {
				t.Fatalf("JPEG dimensions = %v; want 2x2", got)
			}

			var svgOutput bytes.Buffer
			if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
				t.Fatalf("RenderSVG DeviceN uneven chunks: %v", err)
			}
			var svgDocument svgTestImageDocument
			if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
				t.Fatalf("decode DeviceN SVG: %v", err)
			}
			if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, "data:image/png;base64,") {
				t.Fatalf("SVG images = %d; want one embedded PNG", len(svgDocument.Images))
			}
			embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, "data:image/png;base64,"))
			if err != nil {
				t.Fatalf("decode DeviceN SVG data URI: %v", err)
			}
			embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes))
			if err != nil {
				t.Fatalf("decode DeviceN embedded PNG: %v", err)
			}
			assertPixels("SVG", embeddedPNG)

			var pdfOutput bytes.Buffer
			if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
				t.Fatalf("RenderPDF DeviceN uneven chunks: %v", err)
			}
			rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
			opaqueRow := []byte{0, 128, 0, 0, 0, 0}
			transparentRow := []byte{0, 0, 0, 0, 0, 0}
			forward := append(append([]byte(nil), opaqueRow...), transparentRow...)
			reverse := append(append([]byte(nil), transparentRow...), opaqueRow...)
			if len(rgbStreams) != 1 || (!bytes.Equal(rgbStreams[0], forward) && !bytes.Equal(rgbStreams[0], reverse)) {
				t.Fatalf("PDF DeviceN RGB streams = %v; want one complete RGB row and one zero-filled row", rgbStreams)
			}
		})
	}
}

// TestRenderEPSImageLocalDeviceNColorSpaceAcrossBackends verifies that an
// ImageType 1 image can carry its own DeviceN descriptor without selecting
// that color space in the surrounding graphics state.
func TestRenderEPSImageLocalDeviceNColorSpaceAcrossBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 1 1
8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put
dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put
dup /ColorSpace [/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] put
dup /DataSource <40c0> put dup /Decode [0 1 0 1] put image
%%EOF
`)
	want := color.RGBA{G: 192, A: 255}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG image-local DeviceN: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode image-local DeviceN PNG: %v", err)
	}
	if got := color.RGBAModel.Convert(pngImage.At(0, 0)).(color.RGBA); got != want {
		t.Fatalf("PNG image-local DeviceN pixel = %+v; want %+v", got, want)
	}

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG image-local DeviceN: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode image-local DeviceN JPEG: %v", err)
	}
	jpegPixel := color.RGBAModel.Convert(jpegImage.At(0, 0)).(color.RGBA)
	if jpegPixel.G < 150 || jpegPixel.G > 230 || jpegPixel.R > 45 || jpegPixel.B > 45 {
		t.Fatalf("JPEG image-local DeviceN pixel = %+v; want lossy approximation of %+v", jpegPixel, want)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG image-local DeviceN: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode image-local DeviceN SVG: %v", err)
	}
	if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, "data:image/png;base64,") {
		t.Fatalf("SVG image-local DeviceN images = %d; want one embedded PNG", len(svgDocument.Images))
	}
	embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, "data:image/png;base64,"))
	if err != nil {
		t.Fatalf("decode image-local DeviceN SVG data URI: %v", err)
	}
	embeddedImage, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode image-local DeviceN embedded PNG: %v", err)
	}
	if got := color.RGBAModel.Convert(embeddedImage.At(0, 0)).(color.RGBA); got != want {
		t.Fatalf("SVG image-local DeviceN pixel = %+v; want %+v", got, want)
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF image-local DeviceN: %v", err)
	}
	if !bytes.HasPrefix(pdfOutput.Bytes(), []byte("%PDF-")) {
		t.Fatalf("image-local DeviceN PDF has invalid header")
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(rgbStreams) != 1 || !bytes.Equal(rgbStreams[0], []byte{0, 192, 0}) {
		t.Fatalf("PDF image-local DeviceN RGB streams = %v; want one exact [0 192 0] stream", rgbStreams)
	}
}

