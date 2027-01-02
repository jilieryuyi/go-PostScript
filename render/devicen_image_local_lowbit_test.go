package render

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"image"
	"image/color"
	"image/jpeg"
	"fmt"
	"image/png"
	"reflect"
	"strings"
	"testing"
)

// TestRenderEPSImageLocalDeviceNLowBitDepthStringAcrossBackends covers packed
// 1-, 2-, 4-, 8-, and 12-bit image-local DeviceN samples supplied by a string
// DataSource. Every row contains two tint components and uses a non-default
// Decode interval for the second component.
func TestRenderEPSImageLocalDeviceNLowBitDepthStringAcrossBackends(t *testing.T) {
	tests := []struct {
		name, packed string
		bits         int
		wantGreen    []byte
	}{
		{name: "1-bit", bits: 1, packed: "44", wantGreen: []byte{128, 0, 128, 0}},
		{name: "2-bit", bits: 2, packed: "3210", wantGreen: []byte{128, 85, 43, 0}},
		{name: "4-bit", bits: 4, packed: "0f080400", wantGreen: []byte{128, 68, 34, 0}},
		{name: "8-bit", bits: 8, packed: "00ff008000400000", wantGreen: []byte{128, 64, 32, 0}},
		{name: "12-bit", bits: 12, packed: "000fff000800000400000000", wantGreen: []byte{128, 64, 32, 0}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			const width, height = 4, 1
			source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 4 1
12 dict dup /ImageType 1 put dup /Width 4 put dup /Height 1 put
dup /BitsPerComponent ` + fmt.Sprint(test.bits) + ` put
dup /ImageMatrix [1 0 0 -1 0 1] put
dup /ColorSpace [/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] put
dup /Decode [0 1 0 0.5] put dup /DataSource <` + test.packed + `> put image
%%EOF
`)

			wantPixels := make(map[color.RGBA]int, len(test.wantGreen))
			for _, green := range test.wantGreen {
				wantPixels[color.RGBA{G: green, A: 255}]++
			}
			assertPixels := func(t *testing.T, backend string, decoded image.Image) {
				t.Helper()
				if got := decoded.Bounds().Size(); got != (image.Point{X: width, Y: height}) {
					t.Fatalf("%s dimensions = %v; want %dx%d", backend, got, width, height)
				}
				gotPixels := make(map[color.RGBA]int)
				for x := decoded.Bounds().Min.X; x < decoded.Bounds().Max.X; x++ {
					pixel := color.RGBAModel.Convert(decoded.At(x, decoded.Bounds().Min.Y)).(color.RGBA)
					gotPixels[pixel]++
				}
				if !reflect.DeepEqual(gotPixels, wantPixels) {
					t.Fatalf("%s DeviceN pixels = %v; want %v", backend, gotPixels, wantPixels)
				}
			}

			var pngOutput bytes.Buffer
			if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
				t.Fatalf("RenderPNG image-local %s DeviceN: %v", test.name, err)
			}
			pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode %s DeviceN PNG: %v", test.name, err)
			}
			assertPixels(t, "PNG", pngImage)

			var jpegOutput bytes.Buffer
			if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
				t.Fatalf("RenderJPEG image-local %s DeviceN: %v", test.name, err)
			}
			jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode %s DeviceN JPEG: %v", test.name, err)
			}
			if got := jpegImage.Bounds().Size(); got != (image.Point{X: width, Y: height}) {
				t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height)
			}
			var greenTotal, redTotal, blueTotal int
			for x := jpegImage.Bounds().Min.X; x < jpegImage.Bounds().Max.X; x++ {
				r, g, b, _ := jpegImage.At(x, jpegImage.Bounds().Min.Y).RGBA()
				redTotal += int(r >> 8)
				greenTotal += int(g >> 8)
				blueTotal += int(b >> 8)
			}
			if greenTotal <= redTotal+40 || greenTotal <= blueTotal+40 {
				t.Fatalf("JPEG RGB totals = %d,%d,%d; want green-biased DeviceN output", redTotal, greenTotal, blueTotal)
			}

			var svgOutput bytes.Buffer
			if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
				t.Fatalf("RenderSVG image-local %s DeviceN: %v", test.name, err)
			}
			var svgDocument svgTestImageDocument
			if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
				t.Fatalf("decode %s DeviceN SVG: %v", test.name, err)
			}
			const prefix = "data:image/png;base64,"
			if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, prefix) {
				t.Fatalf("SVG image count/data URI = %d/%q; want one embedded PNG", len(svgDocument.Images), svgDocument.Images[0].Href)
			}
			embedded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, prefix))
			if err != nil {
				t.Fatalf("decode %s DeviceN SVG data URI: %v", test.name, err)
			}
			embeddedPNG, err := png.Decode(bytes.NewReader(embedded))
			if err != nil {
				t.Fatalf("decode %s DeviceN SVG embedded PNG: %v", test.name, err)
			}
			assertPixels(t, "SVG embedded PNG", embeddedPNG)

			var pdfOutput bytes.Buffer
			if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
				t.Fatalf("RenderPDF image-local %s DeviceN: %v", test.name, err)
			}
			if !bytes.HasPrefix(pdfOutput.Bytes(), []byte("%PDF-")) {
				t.Fatalf("%s DeviceN PDF has invalid header", test.name)
			}
			rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
			wantPDF := make([]byte, 0, width*3)
			for _, green := range test.wantGreen {
				wantPDF = append(wantPDF, 0, green, 0)
			}
			if len(rgbStreams) != 1 || !bytes.Equal(rgbStreams[0], wantPDF) {
				t.Fatalf("PDF %s DeviceN RGB stream = %v; want %v", test.name, rgbStreams, wantPDF)
			}
		})
	}
}


// TestRenderEPSImageLocalDeviceNDecodeClipsTintRangeAcrossBackends verifies
// that ImageType 1 Decode values outside the DeviceN tint domain are clipped
// to [0,1], consistently with the other device color-space image paths.
func TestRenderEPSImageLocalDeviceNDecodeClipsTintRangeAcrossBackends(t *testing.T) {
	const width, height = 2, 1
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 2 1
12 dict dup /ImageType 1 put dup /Width 2 put dup /Height 1 put
dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 -1 0 1] put
dup /ColorSpace [/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] put
dup /Decode [0 1 -1 2] put dup /DataSource <000000ff> put image
%%EOF
`)
	want := []color.RGBA{{A: 255}, {G: 255, A: 255}}
	assertPixels := func(t *testing.T, backend string, decoded image.Image) {
		t.Helper()
		if got := decoded.Bounds().Size(); got != (image.Point{X: width, Y: height}) {
			t.Fatalf("%s dimensions = %v; want %dx%d", backend, got, width, height)
		}
		for x, expected := range want {
			got := color.RGBAModel.Convert(decoded.At(x, 0)).(color.RGBA)
			if got != expected {
				t.Fatalf("%s pixel %d = %+v; want %+v", backend, x, got, expected)
			}
		}
	}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG DeviceN out-of-range Decode: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode DeviceN PNG: %v", err)
	}
	assertPixels(t, "PNG", pngImage)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG DeviceN out-of-range Decode: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode DeviceN JPEG: %v", err)
	}
	if got := jpegImage.Bounds().Size(); got != (image.Point{X: width, Y: height}) {
		t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height)
	}
	var redTotal, greenTotal, blueTotal int
	for x := 0; x < width; x++ {
		r, g, b, _ := jpegImage.At(x, 0).RGBA()
		redTotal += int(r >> 8)
		greenTotal += int(g >> 8)
		blueTotal += int(b >> 8)
	}
	if greenTotal <= redTotal+100 || greenTotal <= blueTotal+100 {
		t.Fatalf("JPEG RGB totals = %d,%d,%d; want green-biased clipped DeviceN output", redTotal, greenTotal, blueTotal)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG DeviceN out-of-range Decode: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode DeviceN SVG: %v", err)
	}
	const prefix = "data:image/png;base64,"
	if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, prefix) {
		t.Fatalf("SVG image count/data URI = %d/%q; want one embedded PNG", len(svgDocument.Images), svgDocument.Images[0].Href)
	}
	embedded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, prefix))
	if err != nil {
		t.Fatalf("decode DeviceN SVG data URI: %v", err)
	}
	embeddedPNG, err := png.Decode(bytes.NewReader(embedded))
	if err != nil {
		t.Fatalf("decode DeviceN SVG embedded PNG: %v", err)
	}
	assertPixels(t, "SVG embedded PNG", embeddedPNG)

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF DeviceN out-of-range Decode: %v", err)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(rgbStreams) != 1 || !bytes.Equal(rgbStreams[0], []byte{0, 0, 0, 0, 255, 0}) {
		t.Fatalf("PDF DeviceN RGB streams = %v; want clipped black and green samples", rgbStreams)
	}
}
