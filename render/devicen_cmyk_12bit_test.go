package render

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"reflect"
	"strings"
	"testing"
)

// TestRenderEPSDeviceN12BitCMYKAlternateDecodeAcrossBackends verifies that
// 12-bit DeviceN tint samples are independently decoded before a four-component
// DeviceCMYK alternate tint transform is evaluated by every output backend.
func TestRenderEPSDeviceN12BitCMYKAlternateDecodeAcrossBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 2 2
[/DeviceN [/Orange /Blue] /DeviceCMYK { exch pop 0 0 exch 0 }] setcolorspace
8 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put
dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 -1 0 2] put
dup /DataSource <000000ffffff400800c00400> put
dup /Decode [0 1 0 0.5] put image
%%EOF
`)

	// The transform selects the second tint as cyan and sets M/Y/K to zero.
	// Its Decode interval halves that tint before CMYK-to-RGB conversion.
	want := make(map[color.RGBA]int)
	for _, sample := range []int{0, 4095, 2048, 1024} {
		cyan := float64(sample) / 4095 * 0.5
		red := uint8(math.Round((1 - cyan) * 255))
		want[color.RGBA{R: red, G: 255, B: 255, A: 255}]++
	}
	assertPixels := func(t *testing.T, img image.Image) {
		t.Helper()
		got := make(map[color.RGBA]int)
		for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
			for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
				got[color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)]++
			}
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("DeviceN CMYK pixels = %v; want %v", got, want)
		}
	}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG 12-bit DeviceN CMYK alternate: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode DeviceN CMYK PNG: %v", err)
	}
	assertPixels(t, pngImage)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG 12-bit DeviceN CMYK alternate: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode DeviceN CMYK JPEG: %v", err)
	}
	if got := jpegImage.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) {
		t.Fatalf("JPEG dimensions = %v; want 2x2", got)
	}
	var wantRedTotal, gotRedTotal, gotGreenTotal, gotBlueTotal int
	for pixel, count := range want {
		wantRedTotal += int(pixel.R) * count
	}
	for y := jpegImage.Bounds().Min.Y; y < jpegImage.Bounds().Max.Y; y++ {
		for x := jpegImage.Bounds().Min.X; x < jpegImage.Bounds().Max.X; x++ {
			pixel := color.RGBAModel.Convert(jpegImage.At(x, y)).(color.RGBA)
			gotRedTotal += int(pixel.R)
			gotGreenTotal += int(pixel.G)
			gotBlueTotal += int(pixel.B)
		}
	}
	wantRedAverage := wantRedTotal / 4
	if absInt(gotRedTotal/4-wantRedAverage) > 20 ||
		absInt(gotGreenTotal/4-255) > 20 || absInt(gotBlueTotal/4-255) > 20 {
		t.Fatalf("JPEG channel averages = %d,%d,%d; want approximately %d,255,255",
			gotRedTotal/4, gotGreenTotal/4, gotBlueTotal/4, wantRedAverage)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG 12-bit DeviceN CMYK alternate: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode DeviceN CMYK SVG: %v", err)
	}
	if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, "data:image/png;base64,") {
		t.Fatalf("SVG images = %d; want one embedded PNG", len(svgDocument.Images))
	}
	embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, "data:image/png;base64,"))
	if err != nil {
		t.Fatalf("decode DeviceN CMYK SVG data URI: %v", err)
	}
	embeddedImage, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode embedded DeviceN CMYK PNG: %v", err)
	}
	assertPixels(t, embeddedImage)

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF 12-bit DeviceN CMYK alternate: %v", err)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	gotPDFPixels := make(map[color.RGBA]int)
	for _, samples := range rgbStreams {
		if len(samples)%3 != 0 {
			t.Fatalf("PDF RGB stream has incomplete pixel: %v", samples)
		}
		for offset := 0; offset < len(samples); offset += 3 {
			gotPDFPixels[color.RGBA{R: samples[offset], G: samples[offset+1], B: samples[offset+2], A: 255}]++
		}
	}
	if !reflect.DeepEqual(gotPDFPixels, want) {
		t.Fatalf("PDF DeviceN CMYK RGB samples = %v; want %v", gotPDFPixels, want)
	}
}


// TestRenderEPSDeviceCMYK12BitProcedurePartialRowEOFAcrossBackends verifies
// that a procedure-backed 12-bit CMYK image retains both pixels in a complete
// multi-pixel scanline and discards a truncated following scanline in PNG,
// JPEG, SVG, and PDF output.
func TestRenderEPSDeviceCMYK12BitProcedurePartialRowEOFAcrossBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 2 2
/chunks [ <000000000000fff000000000> <ffff> <> ] def
/index 0 def
8 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put
dup /BitsPerComponent 12 put dup /ColorSpace /DeviceCMYK put
dup /ImageMatrix [1 0 0 -1 0 2] put
dup /DataSource { chunks index get /index index 1 add def } put image
%%EOF
`)

	wantOpaque := map[color.RGBA]int{
		{R: 255, G: 255, B: 255, A: 255}: 1,
		{G: 255, B: 255, A: 255}:         1,
	}
	assertPixels := func(t *testing.T, img image.Image) {
		t.Helper()
		got := make(map[color.RGBA]int)
		transparent := 0
		for y := img.Bounds().Min.Y; y < img.Bounds().Max.Y; y++ {
			for x := img.Bounds().Min.X; x < img.Bounds().Max.X; x++ {
				pixel := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
				if pixel.A == 0 {
					transparent++
					continue
				}
				got[pixel]++
			}
		}
		if !reflect.DeepEqual(got, wantOpaque) {
			t.Fatalf("opaque CMYK pixels = %v; want %v", got, wantOpaque)
		}
		if transparent != 2 {
			t.Fatalf("transparent pixel count = %d; want 2", transparent)
		}
	}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG partial 12-bit CMYK: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode partial 12-bit CMYK PNG: %v", err)
	}
	if got := pngImage.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) {
		t.Fatalf("PNG dimensions = %v; want 2x2", got)
	}
	assertPixels(t, pngImage)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG partial 12-bit CMYK: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode partial 12-bit CMYK JPEG: %v", err)
	}
	if got := jpegImage.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) {
		t.Fatalf("JPEG dimensions = %v; want 2x2", got)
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
	if absInt(redTotal/4-191) > 20 || absInt(greenTotal/4-255) > 20 || absInt(blueTotal/4-255) > 20 {
		t.Fatalf("JPEG channel averages = %d,%d,%d; want approximately 191,255,255", redTotal/4, greenTotal/4, blueTotal/4)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG partial 12-bit CMYK: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode partial 12-bit CMYK SVG: %v", err)
	}
	if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, "data:image/png;base64,") {
		t.Fatalf("SVG images = %d; want one embedded PNG", len(svgDocument.Images))
	}
	embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, "data:image/png;base64,"))
	if err != nil {
		t.Fatalf("decode CMYK SVG data URI: %v", err)
	}
	embeddedImage, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode embedded CMYK PNG: %v", err)
	}
	assertPixels(t, embeddedImage)

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF partial 12-bit CMYK: %v", err)
	}
	pdfBytes := pdfOutput.Bytes()
	if !bytes.HasPrefix(pdfBytes, []byte("%PDF-")) {
		t.Fatal("PDF has invalid header")
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfBytes, "/DeviceRGB")
	gotPDFPixels := make(map[color.RGBA]int)
	for _, samples := range rgbStreams {
		if len(samples)%3 != 0 {
			t.Fatalf("PDF RGB stream has incomplete pixel: %v", samples)
		}
		for offset := 0; offset < len(samples); offset += 3 {
			gotPDFPixels[color.RGBA{R: samples[offset], G: samples[offset+1], B: samples[offset+2], A: 255}]++
		}
	}
	for pixel, count := range wantOpaque {
		if gotPDFPixels[pixel] < count {
			t.Errorf("PDF CMYK RGB samples = %v; want at least %d copies of %v", gotPDFPixels, count, pixel)
		}
	}
	maskSamples := decodePDFSoftMaskSamples(t, pdfBytes)
	if len(maskSamples) != 4 {
		t.Fatalf("PDF soft-mask length = %d; want 4", len(maskSamples))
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
	if opaque != 2 || transparent != 2 {
		t.Fatalf("PDF soft-mask opaque/transparent counts = %d/%d; want 2/2", opaque, transparent)
	}
}
