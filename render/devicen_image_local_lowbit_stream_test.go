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

// TestRenderEPSImageLocalDeviceNLowBitChunkedRowsAcrossBackends verifies
// row-local bit padding and procedure DataSource chunk boundaries for packed
// low-bit DeviceN images whose scanlines are not byte-aligned.
func TestRenderEPSImageLocalDeviceNLowBitChunkedRowsAcrossBackends(t *testing.T) {
	tests := []struct {
		name, chunks string
		bits         int
		wantGreen    []byte
	}{
		{name: "1-bit-six-samples-per-row", bits: 1, chunks: "[<4c> <98>]", wantGreen: []byte{128, 0, 128, 0, 128, 0}},
		{name: "2-bit-six-samples-per-row", bits: 2, chunks: "[<32> <10> <03> <02>]", wantGreen: []byte{128, 85, 43, 0, 128, 0}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			const width, height = 3, 2
			source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 3 2
/chunks ` + test.chunks + ` def
/n 0 def
12 dict dup /ImageType 1 put dup /Width 3 put dup /Height 2 put
dup /BitsPerComponent ` + map[int]string{1: "1", 2: "2"}[test.bits] + ` put
dup /ImageMatrix [1 0 0 -1 0 2] put
dup /ColorSpace [/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] put
dup /Decode [0 1 0 0.5] put
dup /DataSource {
  n chunks length ge { <> } { chunks n get /n n 1 add def } ifelse
} put image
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
				t.Fatalf("RenderPNG %s: %v", test.name, err)
			}
			pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode %s PNG: %v", test.name, err)
			}
			assertPixels(t, "PNG", pngImage)

			var jpegOutput bytes.Buffer
			if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
				t.Fatalf("RenderJPEG %s: %v", test.name, err)
			}
			jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode %s JPEG: %v", test.name, err)
			}
			if got := jpegImage.Bounds().Size(); got != (image.Point{X: width, Y: height}) {
				t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height)
			}
			var greenTotal, redTotal, blueTotal int
			for y := jpegImage.Bounds().Min.Y; y < jpegImage.Bounds().Max.Y; y++ {
				for x := jpegImage.Bounds().Min.X; x < jpegImage.Bounds().Max.X; x++ {
					r, g, b, _ := jpegImage.At(x, y).RGBA()
					redTotal += int(r >> 8)
					greenTotal += int(g >> 8)
					blueTotal += int(b >> 8)
				}
			}
			if greenTotal <= redTotal+80 || greenTotal <= blueTotal+80 {
				t.Fatalf("JPEG RGB totals = %d,%d,%d; want green-biased DeviceN output", redTotal, greenTotal, blueTotal)
			}

			var svgOutput bytes.Buffer
			if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
				t.Fatalf("RenderSVG %s: %v", test.name, err)
			}
			var svgDocument svgTestImageDocument
			if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
				t.Fatalf("decode %s SVG: %v", test.name, err)
			}
			const prefix = "data:image/png;base64,"
			if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, prefix) {
				t.Fatalf("SVG image count/data URI = %d/%q; want one embedded PNG", len(svgDocument.Images), svgDocument.Images[0].Href)
			}
			embedded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, prefix))
			if err != nil {
				t.Fatalf("decode %s SVG data URI: %v", test.name, err)
			}
			embeddedPNG, err := png.Decode(bytes.NewReader(embedded))
			if err != nil {
				t.Fatalf("decode %s SVG embedded PNG: %v", test.name, err)
			}
			assertPixels(t, "SVG embedded PNG", embeddedPNG)

			var pdfOutput bytes.Buffer
			if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
				t.Fatalf("RenderPDF %s: %v", test.name, err)
			}
			rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
			wantPDF := make([]byte, 0, width*height*3)
			reversedPDF := make([]byte, 0, width*height*3)
			for _, green := range test.wantGreen {
				wantPDF = append(wantPDF, 0, green, 0)
			}
			for i := len(test.wantGreen) - width; i >= 0; i -= width {
				for _, green := range test.wantGreen[i : i+width] {
					reversedPDF = append(reversedPDF, 0, green, 0)
				}
			}
			if len(rgbStreams) != 1 || (!bytes.Equal(rgbStreams[0], wantPDF) && !bytes.Equal(rgbStreams[0], reversedPDF)) {
				t.Fatalf("PDF %s DeviceN RGB stream = %v; want %v (or reversed rows)", test.name, rgbStreams, wantPDF)
			}
		})
	}
}
