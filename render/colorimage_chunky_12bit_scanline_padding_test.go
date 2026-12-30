package render

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"
)

// TestRenderEPSChunkyColorImage12BitIgnoresScanlinePaddingBitsAcrossBackends
// verifies that unused low-order bits at the end of each odd-width chunky
// 12-bit RGB scanline do not affect decoded pixel samples.
func TestRenderEPSChunkyColorImage12BitIgnoresScanlinePaddingBitsAcrossBackends(t *testing.T) {
	const width, height, bits = 3, 2, 12
	const maxSample = (1 << bits) - 1
	const rowBits = width * 3 * bits
	const rowBytes = (rowBits + 7) / 8
	packed := make([]byte, rowBytes*height)
	want := make([]color.RGBA, width*height)

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			pixel := color.RGBA{A: 255}
			for channel := 0; channel < 3; channel++ {
				sample := (x*613 + y*947 + channel*1103 + 127) % (maxSample + 1)
				sampleIndex := x*3 + channel
				for bit := 0; bit < bits; bit++ {
					if sample&(1<<(bits-1-bit)) != 0 {
						bitOffset := sampleIndex*bits + bit
						packed[y*rowBytes+bitOffset/8] |= 1 << uint(7-bitOffset%8)
					}
				}
				value := uint8((sample*255 + maxSample/2) / maxSample)
				switch channel {
				case 0:
					pixel.R = value
				case 1:
					pixel.G = value
				case 2:
					pixel.B = value
				}
			}
			want[y*width+x] = pixel
		}
		packed[(y+1)*rowBytes-1] |= 0x0f
	}

	eps := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
%d %d %d [1 0 0 -1 0 %d] <%x> false 3 colorimage
%%%%EOF
`, width, height, width, height, bits, height, packed))

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(eps, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	assertPlanarRenderPixels(t, "PNG", pngImage, width, height, want)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(eps, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode JPEG: %v", err)
	}
	var actualRGB, expectedRGB [3]int
	for index, expected := range want {
		x, y := index%width, index/width
		actual := color.RGBAModel.Convert(jpegImage.At(x, y)).(color.RGBA)
		actualRGB[0] += int(actual.R)
		actualRGB[1] += int(actual.G)
		actualRGB[2] += int(actual.B)
		expectedRGB[0] += int(expected.R)
		expectedRGB[1] += int(expected.G)
		expectedRGB[2] += int(expected.B)
	}
	for channel := range actualRGB {
		if delta := absInt(actualRGB[channel]/len(want) - expectedRGB[channel]/len(want)); delta > 55 {
			t.Fatalf("JPEG channel %d average = %d; want approximately %d (delta %d)",
				channel, actualRGB[channel]/len(want), expectedRGB[channel]/len(want), delta)
		}
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(eps, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode SVG: %v", err)
	}
	const prefix = "data:image/png;base64,"
	if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, prefix) {
		t.Fatalf("SVG images = %d; want one embedded PNG", len(svgDocument.Images))
	}
	embedded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, prefix))
	if err != nil {
		t.Fatalf("decode SVG data URI: %v", err)
	}
	embeddedPNG, err := png.Decode(bytes.NewReader(embedded))
	if err != nil {
		t.Fatalf("decode embedded SVG PNG: %v", err)
	}
	assertPlanarRenderPixels(t, "SVG", embeddedPNG, width, height, want)

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(eps, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	wantRGB := make([]byte, 0, len(want)*3)
	for _, pixel := range want {
		wantRGB = append(wantRGB, pixel.R, pixel.G, pixel.B)
	}
	if len(rgbStreams) != 1 || !bytes.Equal(rgbStreams[0], wantRGB) {
		t.Fatalf("PDF RGB samples = %v; want %v", rgbStreams, wantRGB)
	}
}
