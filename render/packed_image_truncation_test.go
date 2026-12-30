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

// TestRenderEPSPackedProcedureImageTruncationAcrossBackends verifies that
// packed ImageType 1 procedure sources preserve complete scanlines and discard
// a non-empty incomplete final scanline in every public output backend.
func TestRenderEPSPackedProcedureImageTruncationAcrossBackends(t *testing.T) {
	tests := []struct {
		name, colorSpace string
		width, bits      int
		firstRow         string
		want             color.NRGBA
	}{
		{name: "DeviceGray 1-bit", colorSpace: "/DeviceGray", width: 9, bits: 1, firstRow: "0000", want: color.NRGBA{A: 255}},
		{name: "DeviceGray 2-bit", colorSpace: "/DeviceGray", width: 5, bits: 2, firstRow: "0000", want: color.NRGBA{A: 255}},
		{name: "DeviceGray 4-bit", colorSpace: "/DeviceGray", width: 3, bits: 4, firstRow: "0000", want: color.NRGBA{A: 255}},
		{name: "DeviceGray 8-bit", colorSpace: "/DeviceGray", width: 2, bits: 8, firstRow: "0000", want: color.NRGBA{A: 255}},
		{name: "DeviceRGB 1-bit", colorSpace: "/DeviceRGB", width: 3, bits: 1, firstRow: "9200", want: color.NRGBA{R: 255, A: 255}},
		{name: "DeviceRGB 2-bit", colorSpace: "/DeviceRGB", width: 2, bits: 2, firstRow: "c300", want: color.NRGBA{R: 255, A: 255}},
		{name: "DeviceRGB 4-bit", colorSpace: "/DeviceRGB", width: 1, bits: 4, firstRow: "f000", want: color.NRGBA{R: 255, A: 255}},
		{name: "DeviceRGB 8-bit", colorSpace: "/DeviceRGB", width: 1, bits: 8, firstRow: "ff0000", want: color.NRGBA{R: 255, A: 255}},
		{name: "DeviceRGB 12-bit", colorSpace: "/DeviceRGB", width: 1, bits: 12, firstRow: "fff0000000", want: color.NRGBA{R: 255, A: 255}},
		{name: "DeviceCMYK 1-bit", colorSpace: "/DeviceCMYK", width: 3, bits: 1, firstRow: "1110", want: color.NRGBA{A: 255}},
		{name: "DeviceCMYK 2-bit", colorSpace: "/DeviceCMYK", width: 2, bits: 2, firstRow: "0303", want: color.NRGBA{A: 255}},
		{name: "DeviceCMYK 4-bit", colorSpace: "/DeviceCMYK", width: 1, bits: 4, firstRow: "000f", want: color.NRGBA{A: 255}},
		{name: "DeviceCMYK 8-bit", colorSpace: "/DeviceCMYK", width: 1, bits: 8, firstRow: "000000ff", want: color.NRGBA{A: 255}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := []byte(fmt.Sprintf(
				"%%!PS-Adobe-3.0 EPSF-3.0\n"+
					"%%%%BoundingBox: 0 0 %d 2\n"+
					"/n 0 def 8 dict dup /ImageType 1 put dup /Width %d put dup /Height 2 put "+
					"dup /BitsPerComponent %d put dup /ImageMatrix [1 0 0 -1 0 2] put "+
					"dup /ColorSpace %s put dup /DataSource { "+
					"n 0 eq { /n 1 def <%s> } "+
					"{ n 1 eq { /n 2 def <ff> } { <> } ifelse } ifelse "+
					"} put image\n%%%%EOF\n",
				test.width, test.width, test.bits, test.colorSpace, test.firstRow,
			))

			wantOpaque := map[color.NRGBA]int{test.want: test.width}
			assertPixels := func(t *testing.T, decoded image.Image) {
				t.Helper()
				gotOpaque := make(map[color.NRGBA]int)
				transparent := 0
				for y := decoded.Bounds().Min.Y; y < decoded.Bounds().Max.Y; y++ {
					for x := decoded.Bounds().Min.X; x < decoded.Bounds().Max.X; x++ {
						pixel := color.NRGBAModel.Convert(decoded.At(x, y)).(color.NRGBA)
						if pixel.A == 0 {
							transparent++
							continue
						}
						gotOpaque[pixel]++
					}
				}
				if !reflect.DeepEqual(gotOpaque, wantOpaque) {
					t.Fatalf("opaque pixels = %#v; want %#v", gotOpaque, wantOpaque)
				}
				if transparent != test.width {
					t.Fatalf("transparent pixel count = %d; want %d", transparent, test.width)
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
			if got := decodedPNG.Bounds().Size(); got != (image.Point{X: test.width, Y: 2}) {
				t.Fatalf("PNG dimensions = %v; want %dx2", got, test.width)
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
			if got := decodedJPEG.Bounds().Size(); got != (image.Point{X: test.width, Y: 2}) {
				t.Fatalf("JPEG dimensions = %v; want %dx2", got, test.width)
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
			const dataPrefix = "data:image/png;base64,"
			if !strings.HasPrefix(svgDocument.Images[0].Href, dataPrefix) {
				t.Fatalf("SVG image href = %q; want embedded PNG data URI", svgDocument.Images[0].Href)
			}
			embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, dataPrefix))
			if err != nil {
				t.Fatalf("decode SVG PNG data URI: %v", err)
			}
			embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes))
			if err != nil {
				t.Fatalf("decode SVG embedded PNG: %v", err)
			}
			if got := embeddedPNG.Bounds().Size(); got != (image.Point{X: test.width, Y: 2}) {
				t.Fatalf("SVG embedded PNG dimensions = %v; want %dx2", got, test.width)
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
			pdfColorSpace := "/DeviceRGB"
			wantPDFSample := []byte{test.want.R, test.want.G, test.want.B}
			if test.colorSpace == "/DeviceGray" {
				pdfColorSpace = "/DeviceGray"
				wantPDFSample = []byte{test.want.R}
			}
			pdfImageStreams := decodePDFFlateImageStreams(t, pdfBytes, pdfColorSpace)
			foundCompleteRow := false
			for _, samples := range pdfImageStreams {
				matches := 0
				sampleWidth := len(wantPDFSample)
				for offset := 0; offset+sampleWidth <= len(samples); offset += sampleWidth {
					if bytes.Equal(samples[offset:offset+sampleWidth], wantPDFSample) {
						matches++
					}
				}
				if matches >= test.width {
					foundCompleteRow = true
					break
				}
			}
			if !foundCompleteRow {
				t.Fatalf("PDF %s image streams %v do not contain at least %d complete-row samples %v", pdfColorSpace, pdfImageStreams, test.width, wantPDFSample)
			}
			maskSamples := decodePDFSoftMaskSamples(t, pdfBytes)
			if len(maskSamples) != test.width*2 {
				t.Fatalf("PDF soft-mask length = %d; want %d", len(maskSamples), test.width*2)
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
			if opaque != test.width || transparent != test.width {
				t.Fatalf("PDF soft-mask opaque/transparent counts = %d/%d; want %d/%d", opaque, transparent, test.width, test.width)
			}
		})
	}
}


// TestRenderEPSLevelOneTwelveBitImageAcrossBackends verifies the Level 1
// operand-form image operator's 12-bit grayscale path through every public
// output backend, including procedure EOF after a complete row and a partial
// trailing row.
func TestRenderEPSLevelOneTwelveBitImageAcrossBackends(t *testing.T) {
	tests := []struct {
		name, dataSource string
		wantOpaqueGray   []byte
		wantTransparent  int
	}{
		{
			name:            "string source",
			dataSource:      "<abc01230>",
			wantOpaqueGray:  []byte{171, 18},
			wantTransparent: 0,
		},
		{
			name:            "procedure source discards partial final row",
			dataSource:      "{ n 0 eq { /n 1 def <abc0> } { n 1 eq { /n 2 def <12> } { <> } ifelse } ifelse }",
			wantOpaqueGray:  []byte{171},
			wantTransparent: 1,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			prefix := ""
			if strings.HasPrefix(test.dataSource, "{") {
				prefix = "/n 0 def "
			}
			source := []byte(fmt.Sprintf(
				"%%!PS-Adobe-3.0 EPSF-3.0\n"+
					"%%%%BoundingBox: 0 0 1 2\n"+
					"%s1 2 12 [1 0 0 1 0 0] %s image\n%%%%EOF\n",
				prefix, test.dataSource,
			))

			var pngOutput bytes.Buffer
			if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
				t.Fatalf("RenderPNG: %v", err)
			}
			decodedPNG, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode PNG: %v", err)
			}
			if got := decodedPNG.Bounds().Size(); got != (image.Point{X: 1, Y: 2}) {
				t.Fatalf("PNG dimensions = %v; want 1x2", got)
			}
			opaque, transparent := 0, 0
			for y := 0; y < 2; y++ {
				pixel := color.NRGBAModel.Convert(decodedPNG.At(0, y)).(color.NRGBA)
				sourceRow := 1 - y // PostScript image rows map bottom-to-top to raster rows.
				if sourceRow >= len(test.wantOpaqueGray) {
					if pixel.A != 0 {
						t.Errorf("PNG pixel (0,%d) alpha = %d; want transparent", y, pixel.A)
					}
					transparent++
					continue
				}
				if pixel.A != 255 {
					t.Errorf("PNG pixel (0,%d) alpha = %d; want opaque", y, pixel.A)
				}
				if pixel.R != pixel.G || pixel.G != pixel.B {
					t.Errorf("PNG pixel (0,%d) is not grayscale: %+v", y, pixel)
				}
				want := test.wantOpaqueGray[sourceRow]
				if pixel.R != want {
					t.Errorf("PNG opaque pixel (0,%d) gray = %d; want %d", y, pixel.R, want)
				}
				opaque++
			}
			if opaque != len(test.wantOpaqueGray) || transparent != test.wantTransparent {
				t.Fatalf("PNG opaque/transparent counts = %d/%d; want %d/%d",
					opaque, transparent, len(test.wantOpaqueGray), test.wantTransparent)
			}

			var jpegOutput bytes.Buffer
			if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
				t.Fatalf("RenderJPEG: %v", err)
			}
			decodedJPEG, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode JPEG: %v", err)
			}
			if got := decodedJPEG.Bounds().Size(); got != (image.Point{X: 1, Y: 2}) {
				t.Fatalf("JPEG dimensions = %v; want 1x2", got)
			}
			for y := 0; y < 2; y++ {
				got := color.GrayModel.Convert(decodedJPEG.At(0, y)).(color.Gray).Y
				sourceRow := 1 - y
				want := byte(255)
				if sourceRow < len(test.wantOpaqueGray) {
					want = test.wantOpaqueGray[sourceRow]
				}
				if difference := int(got) - int(want); difference < -35 || difference > 35 {
					t.Errorf("JPEG gray pixel (0,%d) = %d; want approximately %d", y, got, want)
				}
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
			const dataPrefix = "data:image/png;base64,"
			if !strings.HasPrefix(svgDocument.Images[0].Href, dataPrefix) {
				t.Fatalf("SVG image href = %q; want embedded PNG data URI", svgDocument.Images[0].Href)
			}
			embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, dataPrefix))
			if err != nil {
				t.Fatalf("decode SVG PNG data URI: %v", err)
			}
			embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes))
			if err != nil {
				t.Fatalf("decode SVG embedded PNG: %v", err)
			}
			if got := embeddedPNG.Bounds().Size(); got != (image.Point{X: 1, Y: 2}) {
				t.Fatalf("SVG embedded PNG dimensions = %v; want 1x2", got)
			}
			embeddedOpaque, embeddedTransparent := 0, 0
			for y := 0; y < 2; y++ {
				pixel := color.NRGBAModel.Convert(embeddedPNG.At(0, y)).(color.NRGBA)
				// SVG preserves the PostScript source row order in its embedded PNG;
				// the SVG image transform handles the vertical orientation.
				sourceRow := y
				if sourceRow >= len(test.wantOpaqueGray) {
					if pixel.A != 0 {
						t.Errorf("SVG embedded pixel (0,%d) alpha = %d; want transparent", y, pixel.A)
					}
					embeddedTransparent++
					continue
				}
				if pixel.A != 255 {
					t.Errorf("SVG embedded pixel (0,%d) alpha = %d; want opaque", y, pixel.A)
				}
				want := test.wantOpaqueGray[sourceRow]
				if pixel.R != want || pixel.G != want || pixel.B != want {
					t.Errorf("SVG embedded pixel (0,%d) = %+v; want gray %d", y, pixel, want)
				}
				embeddedOpaque++
			}
			if embeddedOpaque != len(test.wantOpaqueGray) || embeddedTransparent != test.wantTransparent {
				t.Fatalf("SVG embedded PNG opaque/transparent counts = %d/%d; want %d/%d",
					embeddedOpaque, embeddedTransparent, len(test.wantOpaqueGray), test.wantTransparent)
			}

			var pdfOutput bytes.Buffer
			if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
				t.Fatalf("RenderPDF: %v", err)
			}
			pdfBytes := pdfOutput.Bytes()
			if !bytes.HasPrefix(pdfBytes, []byte("%PDF-")) {
				t.Fatal("PDF has invalid header")
			}
			grayStreams := decodePDFFlateImageStreams(t, pdfBytes, "/DeviceGray")
			foundGray := make(map[byte]bool)
			for _, samples := range grayStreams {
				for _, sample := range samples {
					for _, want := range test.wantOpaqueGray {
						if sample == want {
							foundGray[want] = true
						}
					}
				}
			}
			for _, want := range test.wantOpaqueGray {
				if !foundGray[want] {
					t.Errorf("PDF DeviceGray image streams %v do not contain grayscale sample %d", grayStreams, want)
				}
			}
			if test.wantTransparent != 0 {
				maskSamples := decodePDFSoftMaskSamples(t, pdfBytes)
				if len(maskSamples) != 2 {
					t.Fatalf("PDF soft-mask length = %d; want 2", len(maskSamples))
				}
				opaque, transparent = 0, 0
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
				if opaque != len(test.wantOpaqueGray) || transparent != test.wantTransparent {
					t.Fatalf("PDF soft-mask opaque/transparent counts = %d/%d; want %d/%d",
						opaque, transparent, len(test.wantOpaqueGray), test.wantTransparent)
				}
			}
		})
	}
}
