package render

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"reflect"
	"strings"
	"testing"
)

// TestRenderEPSImageLocalDeviceNLowBitPartialRowEOFAcrossBackends verifies
// that incomplete final rows from image-local DeviceN procedure sources do
// not become partially painted pixels at packed component depths.
func TestRenderEPSImageLocalDeviceNLowBitPartialRowEOFAcrossBackends(t *testing.T) {
	tests := []struct {
		name string
		bits int
		rowBytes int
		completeRows int
		partialBytes int
	}{
		{name: "1-bit", bits: 1, rowBytes: 2, completeRows: 2, partialBytes: 1},
		{name: "2-bit", bits: 2, rowBytes: 3, completeRows: 2, partialBytes: 1},
		{name: "4-bit", bits: 4, rowBytes: 5, completeRows: 2, partialBytes: 1},
		{name: "8-bit", bits: 8, rowBytes: 10, completeRows: 2, partialBytes: 1},
		{name: "12-bit", bits: 12, rowBytes: 15, completeRows: 2, partialBytes: 1},
		{name: "2-bit-near-complete-row", bits: 2, rowBytes: 3, completeRows: 2, partialBytes: 2},
		{name: "4-bit-near-complete-row", bits: 4, rowBytes: 5, completeRows: 2, partialBytes: 4},
		{name: "8-bit-near-complete-row", bits: 8, rowBytes: 10, completeRows: 2, partialBytes: 9},
		{name: "12-bit-near-complete-row", bits: 12, rowBytes: 15, completeRows: 2, partialBytes: 14},
		{name: "empty-first-chunk", bits: 8, rowBytes: 10, completeRows: 0, partialBytes: 1},
		{name: "1-bit-row-boundary-eof", bits: 1, rowBytes: 2, completeRows: 2, partialBytes: 0},
		{name: "2-bit-row-boundary-eof", bits: 2, rowBytes: 3, completeRows: 2, partialBytes: 0},
		{name: "4-bit-row-boundary-eof", bits: 4, rowBytes: 5, completeRows: 2, partialBytes: 0},
		{name: "8-bit-row-boundary-eof", bits: 8, rowBytes: 10, completeRows: 2, partialBytes: 0},
		{name: "12-bit-row-boundary-eof", bits: 12, rowBytes: 15, completeRows: 2, partialBytes: 0},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			const width, height = 5, 3
			complete := strings.Repeat("00", test.rowBytes*test.completeRows)
			source := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
/chunks [ <%s> <%s> ] def
/n 0 def
12 dict dup /ImageType 1 put dup /Width %d put dup /Height %d put
dup /BitsPerComponent %d put dup /ImageMatrix [1 0 0 -1 0 %d] put
dup /ColorSpace [/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] put
dup /Decode [0 1 0 0.5] put
dup /DataSource {
  n chunks length ge { <> } { chunks n get /n n 1 add def } ifelse
} put image
%%%%EOF
`, width, height, complete, strings.Repeat("ff", test.partialBytes), width, height, test.bits, height))

			wantPixels := make(map[color.RGBA]int)
			if opaquePixels := width * test.completeRows; opaquePixels > 0 {
				wantPixels[color.RGBA{A: 255}] = opaquePixels
			}
			if transparentPixels := width * (height - test.completeRows); transparentPixels > 0 {
				wantPixels[color.RGBA{}] = transparentPixels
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
					t.Fatalf("%s pixels = %v; want %v", backend, gotPixels, wantPixels)
				}
			}

			var pngOutput bytes.Buffer
			if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
				t.Fatalf("RenderPNG %s DeviceN partial-row EOF: %v", test.name, err)
			}
			pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode %s DeviceN PNG: %v", test.name, err)
			}
			assertPixels(t, "PNG", pngImage)

			var jpegOutput bytes.Buffer
			if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
				t.Fatalf("RenderJPEG %s DeviceN partial-row EOF: %v", test.name, err)
			}
			jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode %s DeviceN JPEG: %v", test.name, err)
			}
			if got := jpegImage.Bounds().Size(); got != (image.Point{X: width, Y: height}) {
				t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height)
			}
			for y := 0; y < height; y++ {
				var rowChannelTotals [3]int
				for x := 0; x < width; x++ {
					r, g, b, _ := jpegImage.At(x, y).RGBA()
					rowChannelTotals[0] += int(r >> 8)
					rowChannelTotals[1] += int(g >> 8)
					rowChannelTotals[2] += int(b >> 8)
				}
				wantRowTotal := 0
				if y >= test.completeRows {
					wantRowTotal = width * 255
				}
				for channel, total := range rowChannelTotals {
					if total < wantRowTotal-80 || total > wantRowTotal+80 {
						t.Fatalf("JPEG row %d channel total[%d] = %d; want approximately %d after white compositing", y, channel, total, wantRowTotal)
					}
				}
			}

			var svgOutput bytes.Buffer
			if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
				t.Fatalf("RenderSVG %s DeviceN partial-row EOF: %v", test.name, err)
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
				t.Fatalf("RenderPDF %s DeviceN partial-row EOF: %v", test.name, err)
			}
			rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
			wantRGB := make([]byte, width*height*3)
			if len(rgbStreams) != 1 || !bytes.Equal(rgbStreams[0], wantRGB) {
				t.Fatalf("PDF %s DeviceN RGB stream = %v; want all-zero RGB samples", test.name, rgbStreams)
			}
			mask := decodePDFSoftMaskSamples(t, pdfOutput.Bytes())
			if len(mask) != width*height {
				t.Fatalf("PDF soft mask length = %d; want %d", len(mask), width*height)
			}
			opaque, transparent := 0, 0
			for _, alpha := range mask {
				switch alpha {
				case 255:
					opaque++
				case 0:
					transparent++
				default:
					t.Fatalf("PDF soft mask alpha = %d; want 0 or 255", alpha)
				}
			}
			if opaque != width*test.completeRows || transparent != width*(height-test.completeRows) {
				t.Fatalf("PDF opaque/transparent samples = %d/%d; want %d/%d", opaque, transparent, width*test.completeRows, width*(height-test.completeRows))
			}
		})
	}
}
