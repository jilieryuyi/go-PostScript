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

 
// TestRenderEPSImageLocalDeviceNSplitPackedSamplesAcrossBackends verifies
// that one-byte procedure chunks may split multi-byte packed samples and
// cross scanline boundaries without resetting or shifting the bit stream.
func TestRenderEPSImageLocalDeviceNSplitPackedSamplesAcrossBackends(t *testing.T) {
	tests := []struct {
		name, packed string
		bits int
		wantGreen []byte
	}{
		{name: "1-bit", bits: 1, packed: "44", wantGreen: []byte{128, 0, 128, 0}},
		{name: "2-bit", bits: 2, packed: "3210", wantGreen: []byte{128, 85, 43, 0}},
		{name: "4-bit", bits: 4, packed: "0f080400", wantGreen: []byte{128, 68, 34, 0}},
		{name: "8-bit", bits: 8, packed: "00ff008000400000", wantGreen: []byte{128, 64, 32, 0}},
		{name: "12-bit", bits: 12, packed: "000fff000800000400000000", wantGreen: []byte{128, 64, 32, 0}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			const width, height = 4, 2
			row := strings.ToLower(test.packed)
			chunkList := make([]string, 0, len(row)/2*2)
			for i := 0; i < len(row); i += 2 {
				chunkList = append(chunkList, "<"+row[i:i+2]+">")
			}
			chunks := strings.Join(chunkList, " ")
			source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 4 2
/chunks [` + chunks + " " + chunks + `] def
/n 0 def
12 dict dup /ImageType 1 put dup /Width 4 put dup /Height 2 put
dup /BitsPerComponent ` + fmt.Sprint(test.bits) + ` put
dup /ImageMatrix [1 0 0 -1 0 2] put
dup /ColorSpace [/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] put
dup /Decode [0 1 0 0.5] put
dup /DataSource { n chunks length ge { <> } { chunks n get /n n 1 add def } ifelse } put image
%%EOF
`)
			want := make([]byte, 0, len(test.wantGreen)*2)
			want = append(want, test.wantGreen...)
			want = append(want, test.wantGreen...)
			wantPixels := make(map[color.RGBA]int, len(want))
			for _, green := range want {
				wantPixels[color.RGBA{G: green, A: 255}]++
			}
			assertPixels := func(t *testing.T, backend string, decoded image.Image) {
				t.Helper()
				if got := decoded.Bounds().Size(); got != (image.Point{X: width, Y: height}) {
					t.Fatalf("%s dimensions = %v; want %dx%d", backend, got, width, height)
				}
				gotPixels := make(map[color.RGBA]int)
				for y := 0; y < height; y++ {
					for x := 0; x < width; x++ {
						p := color.RGBAModel.Convert(decoded.At(x, y)).(color.RGBA)
						gotPixels[p]++
					}
				}
				if !reflect.DeepEqual(gotPixels, wantPixels) {
					t.Fatalf("%s pixels = %v; want %v", backend, gotPixels, wantPixels)
				}
			}
			var pngOut bytes.Buffer
			if _, err := RenderPNG(source, &pngOut, Options{}); err != nil { t.Fatalf("RenderPNG: %v", err) }
			pngImage, err := png.Decode(bytes.NewReader(pngOut.Bytes()))
			if err != nil { t.Fatalf("decode PNG: %v", err) }
			assertPixels(t, "PNG", pngImage)

			var svgOut bytes.Buffer
			if _, err := RenderSVG(source, &svgOut, Options{}); err != nil { t.Fatalf("RenderSVG: %v", err) }
			var svgDoc svgTestImageDocument
			if err := xml.Unmarshal(svgOut.Bytes(), &svgDoc); err != nil { t.Fatalf("decode SVG: %v", err) }
			const prefix = "data:image/png;base64,"
			if len(svgDoc.Images) != 1 || !strings.HasPrefix(svgDoc.Images[0].Href, prefix) { t.Fatalf("SVG image = %+v", svgDoc.Images) }
			embedded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDoc.Images[0].Href, prefix))
			if err != nil { t.Fatalf("decode SVG data URI: %v", err) }
			embeddedPNG, err := png.Decode(bytes.NewReader(embedded))
			if err != nil { t.Fatalf("decode embedded PNG: %v", err) }
			assertPixels(t, "SVG embedded PNG", embeddedPNG)

			var jpegOut bytes.Buffer
			if _, err := RenderJPEG(source, &jpegOut, 100, color.White, Options{}); err != nil { t.Fatalf("RenderJPEG: %v", err) }
			jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOut.Bytes()))
			if err != nil { t.Fatalf("decode JPEG: %v", err) }
			if got := jpegImage.Bounds().Size(); got != (image.Point{X: width, Y: height}) { t.Fatalf("JPEG dimensions = %v", got) }
			var red, green, blue int
			for y := 0; y < height; y++ { for x := 0; x < width; x++ {
				r, g, b, _ := jpegImage.At(x,y).RGBA()
				red += int(r>>8); green += int(g>>8); blue += int(b>>8)
			} }
			if green <= red+160 || green <= blue+160 { t.Fatalf("JPEG RGB totals = %d,%d,%d; want green-biased output", red,green,blue) }

			var pdfOut bytes.Buffer
			if _, err := RenderPDF(source, &pdfOut, Options{}); err != nil { t.Fatalf("RenderPDF: %v", err) }
			streams := decodePDFFlateImageStreams(t, pdfOut.Bytes(), "/DeviceRGB")
			wantPDF := make([]byte, 0, width*height*3)
			reversePDF := make([]byte, 0, width*height*3)
			for _, g := range want { wantPDF = append(wantPDF, 0,g,0) }
			for y := height-1; y >= 0; y-- { for x := 0; x < width; x++ { g:=want[y*width+x]; reversePDF=append(reversePDF,0,g,0) } }
			if len(streams)!=1 || (!bytes.Equal(streams[0],wantPDF) && !bytes.Equal(streams[0],reversePDF)) { t.Fatalf("PDF RGB streams = %v; want %v (or reversed rows)",streams,wantPDF) }
		})
	}
}

// TestRenderEPSCompleteDeviceNFiveColorant12BitChunkedRowsAcrossBackends
// verifies that byte-sized procedure chunks can split five-colorant 12-bit
// rows without losing their independent four-bit row padding.
func TestRenderEPSCompleteDeviceNFiveColorant12BitChunkedRowsAcrossBackends(t *testing.T) {
	const width, height = 1, 2
	// The 16-byte source is deliberately delivered one byte at a time. Each
	// row has 60 meaningful bits followed by four padding bits.
	const chunks = "[<00> <00> <00> <00> <00> <00> <ff> <f0> " +
		"<00> <00> <00> <00> <00> <00> <00> <00>]"
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 1 2
[/DeviceN [/Cyan /Magenta /Yellow /Black /Orange] /DeviceRGB
 { exch pop exch pop exch pop exch pop dup 1 exch sub 0 }] setcolorspace
/chunks ` + chunks + ` def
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
		{G: 255, A: 255}: 1,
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
		t.Fatalf("RenderPNG chunked five-colorant DeviceN: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	assertPixels(t, "PNG", pngImage)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG chunked five-colorant DeviceN: %v", err)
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
		t.Fatalf("RenderSVG chunked five-colorant DeviceN: %v", err)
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
		t.Fatalf("RenderPDF chunked five-colorant DeviceN: %v", err)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	forward := []byte{255, 0, 0, 0, 255, 0}
	reverse := []byte{0, 255, 0, 255, 0, 0}
	if len(rgbStreams) != 1 || (!bytes.Equal(rgbStreams[0], forward) && !bytes.Equal(rgbStreams[0], reverse)) {
		t.Fatalf("PDF DeviceN RGB stream = %v; want %v (or reversed %v)", rgbStreams, forward, reverse)
	}
}


// TestRenderEPSCompleteDeviceNFiveColorant12BitMultiPixelChunkedRowsAcrossBackends
// verifies that one-byte DataSource chunks can split packed samples and the
// four-bit padding at the end of each three-pixel scanline.
func TestRenderEPSCompleteDeviceNFiveColorant12BitMultiPixelChunkedRowsAcrossBackends(t *testing.T) {
	const width, height = 3, 2
	const chunks = "<00> <00> <00> <00> <00> <00> <ff> <f0> <00> <00> <00> <00> <00> <00> <00> <00> <00> <00> <00> <00> <00> <ff> <f0> <00> <00> <00> <00> <00> <00> <00> <00> <00> <00> <00> <00> <00> <0f> <ff> <00> <00> <00> <00> <00> <00> <00> <00>"
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 3 2
[/DeviceN [/Cyan /Magenta /Yellow /Black /Orange] /DeviceRGB
 { exch pop exch pop exch pop exch pop dup 1 exch sub 0 }] setcolorspace
/chunks [` + chunks + `] def
/n 0 def
8 dict dup /ImageType 1 put dup /Width 3 put dup /Height 2 put
dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 -1 0 2] put
dup /Decode [0 1 0 1 0 1 0 1 0 1] put
dup /DataSource {
  n chunks length ge { <> } { chunks n get /n n 1 add def } ifelse
} put image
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
			t.Fatalf("%s pixels = %v; want independently padded rows %v (or reversed)", backend, gotRows, wantRows)
		}
	}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG chunked multi-pixel five-colorant DeviceN: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	assertRows(t, "PNG", pngImage)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG chunked multi-pixel five-colorant DeviceN: %v", err)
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
		t.Fatalf("RenderSVG chunked multi-pixel five-colorant DeviceN: %v", err)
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
		t.Fatalf("RenderPDF chunked multi-pixel five-colorant DeviceN: %v", err)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	firstRow := []byte{255, 0, 0, 0, 255, 0, 255, 0, 0}
	secondRow := []byte{0, 255, 0, 255, 0, 0, 0, 255, 0}
	forward := append(append([]byte(nil), firstRow...), secondRow...)
	reverse := append(append([]byte(nil), secondRow...), firstRow...)
	if len(rgbStreams) != 1 || (!bytes.Equal(rgbStreams[0], forward) && !bytes.Equal(rgbStreams[0], reverse)) {
		t.Fatalf("PDF DeviceN RGB stream = %v; want %v (or reversed %v)", rgbStreams, forward, reverse)
	}
}


// TestRenderEPSCompleteDeviceNFiveColorant12BitMultiPixelChunkedTruncatedRowAcrossBackends
// verifies that a one-byte-chunked partial second scanline is discarded without
// corrupting the preceding complete three-pixel scanline.
func TestRenderEPSCompleteDeviceNFiveColorant12BitMultiPixelChunkedTruncatedRowAcrossBackends(t *testing.T) {
	const width, height = 3, 2
	const chunks = "<00> <00> <00> <00> <00> <00> <ff> <f0> <00> <00> <00> <00> <00> <00> <00> <00> <00> <00> <00> <00> <00> <ff> <f0> <00> <00> <00> <00> <00>"
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 3 2
[/DeviceN [/Cyan /Magenta /Yellow /Black /Orange] /DeviceRGB
 { exch pop exch pop exch pop exch pop dup 1 exch sub 0 }] setcolorspace
/chunks [` + chunks + `] def
/n 0 def
8 dict dup /ImageType 1 put dup /Width 3 put dup /Height 2 put
dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 -1 0 2] put
dup /Decode [0 1 0 1 0 1 0 1 0 1] put
dup /DataSource {
  n chunks length ge { <> } { chunks n get /n n 1 add def } ifelse
} put image
%%EOF
`)
	red := color.RGBA{R: 255, A: 255}
	green := color.RGBA{G: 255, A: 255}
	black := color.RGBA{}
	completeRow := []color.RGBA{red, green, red}
	blankRow := []color.RGBA{black, black, black}
	assertRows := func(t *testing.T, backend string, img image.Image) {
		t.Helper()
		if got := img.Bounds().Size(); got != (image.Point{X: width, Y: height}) {
			t.Fatalf("%s dimensions = %v; want %dx%d", backend, got, width, height)
		}
		matches := func(reverse bool) bool {
			for y := 0; y < height; y++ {
				want := completeRow
				if (y == 1) != reverse {
					want = blankRow
				}
				for x := 0; x < width; x++ {
					got := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA)
					if got != want[x] {
						return false
					}
				}
			}
			return true
		}
		if !matches(false) && !matches(true) {
			t.Fatalf("%s pixels do not preserve the complete row and discard the partial row", backend)
		}
	}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG chunked truncated multi-pixel DeviceN row: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	assertRows(t, "PNG", pngImage)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG chunked truncated multi-pixel DeviceN row: %v", err)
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
		t.Fatalf("RenderSVG chunked truncated multi-pixel DeviceN row: %v", err)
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
		t.Fatalf("RenderPDF chunked truncated multi-pixel DeviceN row: %v", err)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	completeRGBRow := []byte{255, 0, 0, 0, 255, 0, 255, 0, 0}
	blankRGBRow := make([]byte, 9)
	forward := append(append([]byte(nil), completeRGBRow...), blankRGBRow...)
	reverse := append(append([]byte(nil), blankRGBRow...), completeRGBRow...)
	if len(rgbStreams) != 1 || (!bytes.Equal(rgbStreams[0], forward) && !bytes.Equal(rgbStreams[0], reverse)) {
		t.Fatalf("PDF DeviceN RGB stream = %v; want complete row plus discarded partial row (%v or %v)", rgbStreams, forward, reverse)
	}
}


// TestRenderEPSPartialDeviceNMultiPixelRowAcrossBackends verifies that a
// procedure-backed five-colorant image paints a complete multi-pixel row,
// discards a fragment of the following row, and preserves that distinction
// through all four output backends.
func TestRenderEPSPartialDeviceNMultiPixelRowAcrossBackends(t *testing.T) {
	const width, height = 2, 2
	const scale = 10
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 20 20
/chunks [<00000000ff0000000000ff>] def
/n 0 def
12 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put
dup /BitsPerComponent 8 put dup /ImageMatrix [0.1 0 0 -0.1 0 2] put
dup /ColorSpace [/DeviceN [/Cyan /Magenta /Yellow /Black /Orange] /DeviceRGB
 { exch pop exch pop exch pop exch pop dup 1 exch sub 0 }] put
dup /Decode [0 1 0 1 0 1 0 1 0 1] put
dup /DataSource {
  n chunks length ge { <> } { chunks n get /n n 1 add def } ifelse
} put image
%%EOF
`)

	assertRaster := func(t *testing.T, backend string, img image.Image) {
		t.Helper()
		if got := img.Bounds().Size(); got != (image.Point{X: width * scale, Y: height * scale}) {
			t.Fatalf("%s dimensions = %v; want %dx%d", backend, got, width*scale, height*scale)
		}
		checks := []struct {
			name string
			x, y int
			want color.RGBA
		}{
			{name: "complete first pixel", x: 5, y: 5, want: color.RGBA{R: 255, A: 255}},
			{name: "complete second pixel", x: 15, y: 5, want: color.RGBA{G: 255, A: 255}},
			{name: "missing second row", x: 5, y: 15, want: color.RGBA{}},
		}
		for _, check := range checks {
			if got := color.RGBAModel.Convert(img.At(check.x, check.y)).(color.RGBA); got != check.want {
				t.Errorf("%s %s = %+v; want %+v", backend, check.name, got, check.want)
			}
		}
		// Check every output pixel, not just representative samples: a
		// truncated second-row fragment must not paint anywhere in that row.
		for y := 0; y < height*scale; y++ {
			for x := 0; x < width*scale; x++ {
				want := color.RGBA{}
				if y < scale {
					if x < scale {
						want = color.RGBA{R: 255, A: 255}
					} else {
						want = color.RGBA{G: 255, A: 255}
					}
				}
				if got := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA); got != want {
					t.Fatalf("%s pixel (%d,%d) = %+v; want %+v", backend, x, y, got, want)
				}
			}
		}
	}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG partial DeviceN image: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	assertRaster(t, "PNG", pngImage)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG partial DeviceN image: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode JPEG: %v", err)
	}
	if got := jpegImage.Bounds().Size(); got != (image.Point{X: width * scale, Y: height * scale}) {
		t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width*scale, height*scale)
	}
	for _, check := range []struct {
		name string
		x, y int
		red, green, blue uint32
	}{
		{name: "red pixel", x: 5, y: 5, red: 160},
		{name: "green pixel", x: 15, y: 5, green: 160},
		{name: "white missing row", x: 5, y: 15, red: 220, green: 220, blue: 220},
	} {
		r, g, b, _ := jpegImage.At(check.x, check.y).RGBA()
		if r>>8 < check.red || g>>8 < check.green || b>>8 < check.blue {
			t.Errorf("JPEG %s pixel = %d,%d,%d; thresholds = %d,%d,%d", check.name, r>>8, g>>8, b>>8, check.red, check.green, check.blue)
		}
		if check.name == "red pixel" && g>>8 > 100 || check.name == "green pixel" && r>>8 > 100 {
			t.Errorf("JPEG %s has excessive opposite-channel value: %d,%d,%d", check.name, r>>8, g>>8, b>>8)
		}
	}
	// Validate every JPEG output pixel as well: compression may introduce
	// small channel errors, but it must not leak the incomplete source row.
	for y := 0; y < height*scale; y++ {
		for x := 0; x < width*scale; x++ {
			r, g, b, _ := jpegImage.At(x, y).RGBA()
			r, g, b = r>>8, g>>8, b>>8
			switch {
			case y >= scale:
				if r < 220 || g < 220 || b < 220 {
					t.Fatalf("JPEG missing-row pixel (%d,%d) = %d,%d,%d; want near-white background", x, y, r, g, b)
				}
			case x < scale:
				if r < 160 || g > 100 || b > 100 {
					t.Fatalf("JPEG red-region pixel (%d,%d) = %d,%d,%d; want red-dominant", x, y, r, g, b)
				}
			default:
				if g < 160 || r > 100 || b > 100 {
					t.Fatalf("JPEG green-region pixel (%d,%d) = %d,%d,%d; want green-dominant", x, y, r, g, b)
				}
			}
		}
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG partial DeviceN image: %v", err)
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
		t.Fatalf("decode SVG embedded PNG: %v", err)
	}
	if got := embeddedPNG.Bounds().Size(); got != (image.Point{X: width, Y: height}) {
		t.Fatalf("SVG embedded PNG dimensions = %v; want %dx%d source pixels", got, width, height)
	}
	for _, check := range []struct {
		x int
		want color.RGBA
	}{
		{x: 0, want: color.RGBA{R: 255, A: 255}},
		{x: 1, want: color.RGBA{G: 255, A: 255}},
	} {
		if got := color.RGBAModel.Convert(embeddedPNG.At(check.x, 0)).(color.RGBA); got != check.want {
			t.Errorf("SVG embedded pixel %d = %+v; want %+v", check.x, got, check.want)
		}
		if got := color.RGBAModel.Convert(embeddedPNG.At(check.x, 1)).(color.RGBA); got != (color.RGBA{}) {
			t.Errorf("SVG embedded missing-row pixel %d = %+v; want transparent", check.x, got)
		}
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF partial DeviceN image: %v", err)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	forwardRGB := []byte{255, 0, 0, 0, 255, 0, 0, 0, 0, 0, 0, 0}
	reverseRGB := []byte{0, 0, 0, 0, 0, 0, 255, 0, 0, 0, 255, 0}
	if len(rgbStreams) != 1 || (!bytes.Equal(rgbStreams[0], forwardRGB) && !bytes.Equal(rgbStreams[0], reverseRGB)) {
		t.Fatalf("PDF DeviceN RGB stream = %v; want %v (or reversed rows)", rgbStreams, forwardRGB)
	}
	alphaStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceGray")
	forwardAlpha := []byte{255, 255, 0, 0}
	reverseAlpha := []byte{0, 0, 255, 255}
	if len(alphaStreams) != 1 || (!bytes.Equal(alphaStreams[0], forwardAlpha) && !bytes.Equal(alphaStreams[0], reverseAlpha)) {
		t.Fatalf("PDF DeviceN soft-mask stream = %v; want %v (or reversed rows)", alphaStreams, forwardAlpha)
	}
}
