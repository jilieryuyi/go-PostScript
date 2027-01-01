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
	"strings"
	"testing"
)

// TestRenderEPSPackedDeviceNProcedureTruncationAcrossBackends checks packed
// DeviceN rows at every supported low bit depth through the public renderers.
// It also verifies that JPEG composites the transparent remainder onto white.
func TestRenderEPSPackedDeviceNProcedureTruncationAcrossBackends(t *testing.T) {
	tests := []struct {
		name       string
		bits       int
		width      int
		firstRow   string
	}{
		{name: "1-bit", bits: 1, width: 9, firstRow: "555540"},
		{name: "2-bit", bits: 2, width: 3, firstRow: "3330"},
		{name: "4-bit", bits: 4, width: 3, firstRow: "0f0f0f"},
		{name: "8-bit", bits: 8, width: 3, firstRow: "00ff00ff00ff"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			source := []byte(fmt.Sprintf(
				"%%!PS-Adobe-3.0 EPSF-3.0\n"+
					"%%%%BoundingBox: 0 0 %d 16\n"+
					"[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace\n"+
					"/n 0 def 8 dict dup /ImageType 1 put dup /Width %d put dup /Height 16 put "+
					"dup /BitsPerComponent %d put dup /ImageMatrix [%d 0 0 -16 0 16] put "+
					"dup /DataSource { n 0 eq { /n 1 def <%s> } "+
					"{ n 1 eq { /n 2 def <ff> } { <> } ifelse } ifelse } put image\n"+
					"%%%%EOF\n",
				test.width, test.width, test.bits, test.width, test.firstRow,
			))

			var pngOutput bytes.Buffer
			if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
				t.Fatalf("RenderPNG: %v", err)
			}
			decodedPNG, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode PNG: %v", err)
			}
			if got := decodedPNG.Bounds().Size(); got != (image.Point{X: test.width, Y: 16}) {
				t.Fatalf("PNG dimensions = %v; want %dx16", got, test.width)
			}
			opaque, transparent := 0, 0
			for y := decodedPNG.Bounds().Min.Y; y < decodedPNG.Bounds().Max.Y; y++ {
				for x := decodedPNG.Bounds().Min.X; x < decodedPNG.Bounds().Max.X; x++ {
					pixel := color.NRGBAModel.Convert(decodedPNG.At(x, y)).(color.NRGBA)
					if pixel.A == 0 {
						transparent++
						continue
					}
					opaque++
					if pixel != (color.NRGBA{G: 255, A: 255}) {
						t.Fatalf("PNG opaque pixel (%d,%d) = %+v; want opaque green", x, y, pixel)
					}
				}
			}
			if opaque != test.width || transparent != test.width*15 {
				t.Fatalf("PNG opaque/transparent counts = %d/%d; want %d/%d",
					opaque, transparent, test.width, test.width*15)
			}

			var jpegOutput bytes.Buffer
			if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
				t.Fatalf("RenderJPEG with white background: %v", err)
			}
			decodedJPEG, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode JPEG: %v", err)
			}
			if got := decodedJPEG.Bounds().Size(); got != (image.Point{X: test.width, Y: 16}) {
				t.Fatalf("JPEG dimensions = %v; want %dx16", got, test.width)
			}
			whitePixels, greenPixels := 0, 0
			for y := decodedJPEG.Bounds().Min.Y; y < decodedJPEG.Bounds().Max.Y; y++ {
				for x := decodedJPEG.Bounds().Min.X; x < decodedJPEG.Bounds().Max.X; x++ {
					r, g, b, _ := decodedJPEG.At(x, y).RGBA()
					if r >= 0xe000 && g >= 0xe000 && b >= 0xe000 {
						whitePixels++
					}
					if r <= 0x5000 && g >= 0x9000 && b <= 0x5000 {
						greenPixels++
					}
				}
			}
			if whitePixels < test.width*8 {
				t.Fatalf("JPEG near-white pixels = %d; want at least %d from transparent background", whitePixels, test.width*8)
			}
			if greenPixels == 0 {
				t.Fatal("JPEG contains no recognizable green DeviceN image pixels")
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
			svgPNG, err := png.Decode(bytes.NewReader(embedded))
			if err != nil {
				t.Fatalf("decode SVG embedded PNG: %v", err)
			}
			svgOpaque, svgTransparent := 0, 0
			for y := svgPNG.Bounds().Min.Y; y < svgPNG.Bounds().Max.Y; y++ {
				for x := svgPNG.Bounds().Min.X; x < svgPNG.Bounds().Max.X; x++ {
					pixel := color.NRGBAModel.Convert(svgPNG.At(x, y)).(color.NRGBA)
					if pixel.A == 0 {
						svgTransparent++
					} else {
						svgOpaque++
						if pixel != (color.NRGBA{G: 255, A: 255}) {
							t.Fatalf("SVG embedded PNG opaque pixel (%d,%d) = %+v; want green", x, y, pixel)
						}
					}
				}
			}
			if svgOpaque != test.width || svgTransparent != test.width*15 {
				t.Fatalf("SVG embedded PNG opaque/transparent counts = %d/%d; want %d/%d",
					svgOpaque, svgTransparent, test.width, test.width*15)
			}

			var pdfOutput bytes.Buffer
			if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
				t.Fatalf("RenderPDF: %v", err)
			}
			pdfBytes := pdfOutput.Bytes()
			if !bytes.HasPrefix(pdfBytes, []byte("%PDF-")) {
				t.Fatal("PDF has invalid header")
			}
			rgbStreams := decodePDFFlateImageStreams(t, pdfBytes, "/DeviceRGB")
			greenSamples := 0
			for _, samples := range rgbStreams {
				for offset := 0; offset+2 < len(samples); offset += 3 {
					if samples[offset] == 0 && samples[offset+1] == 255 && samples[offset+2] == 0 {
						greenSamples++
					}
				}
			}
			if greenSamples != test.width {
				t.Fatalf("PDF green RGB samples = %d; want %d", greenSamples, test.width)
			}
			maskSamples := decodePDFSoftMaskSamples(t, pdfBytes)
			if len(maskSamples) != test.width*16 {
				t.Fatalf("PDF soft-mask length = %d; want %d", len(maskSamples), test.width*16)
			}
			opaqueMask, transparentMask := 0, 0
			for _, alpha := range maskSamples {
				switch alpha {
				case 255:
					opaqueMask++
				case 0:
					transparentMask++
				default:
					t.Fatalf("PDF soft-mask alpha = %d; want 0 or 255", alpha)
				}
			}
			if opaqueMask != test.width || transparentMask != test.width*15 {
				t.Fatalf("PDF soft-mask opaque/transparent counts = %d/%d; want %d/%d",
					opaqueMask, transparentMask, test.width, test.width*15)
			}
		})
	}
}
