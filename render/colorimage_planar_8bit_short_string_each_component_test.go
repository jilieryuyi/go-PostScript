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

// TestRenderEPSImageType1EightBitRejectsEachShortStringComponentAcrossBackends
// verifies that a direct string plane must contain the complete packed image
// data, regardless of which DeviceRGB component supplies that string.
func TestRenderEPSImageType1EightBitRejectsEachShortStringComponentAcrossBackends(t *testing.T) {
	names := [3]string{"red", "green", "blue"}
	planes := [3]string{"102030405060", "314151617181", "5262728292a2"}

	for shortest, name := range names {
		t.Run(name+"-short-string", func(t *testing.T) {
			sources := make([]string, 3)
			for channel := range names {
				if channel == shortest {
					// A direct string with one row is invalid for a three-row image.
					sources[channel] = "<" + planes[channel][:4] + ">"
				} else {
					sources[channel] = "{" + "<" + planes[channel] + ">" + "}"
				}
			}
			eps := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 2 3
12 dict dup /ImageType 1 put dup /Width 2 put dup /Height 3 put
dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 -1 0 3] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources true put
dup /DataSource [ %s %s %s ] put image
%%%%EOF
`, sources[0], sources[1], sources[2]))

			assertShortStringError := func(backend string, err error) {
				t.Helper()
				if err == nil {
					t.Fatalf("%s accepted a component string shorter than its packed image data", backend)
				}
				if !strings.Contains(err.Error(), "image dictionary component string is shorter than its packed image data") {
					t.Fatalf("%s error = %v; want short component string rangecheck", backend, err)
				}
			}

			var pngOutput bytes.Buffer
			_, err := RenderPNG(eps, &pngOutput, Options{})
			assertShortStringError("PNG", err)

			var jpegOutput bytes.Buffer
			_, err = RenderJPEG(eps, &jpegOutput, 100, color.White, Options{})
			assertShortStringError("JPEG", err)

			var svgOutput bytes.Buffer
			_, err = RenderSVG(eps, &svgOutput, Options{})
			assertShortStringError("SVG", err)

			var pdfOutput bytes.Buffer
			_, err = RenderPDF(eps, &pdfOutput, Options{})
			assertShortStringError("PDF", err)

		})
	}
}


// TestRenderEPSImageType1EightBitIgnoresTrailingStringPlaneBytesAcrossBackends
// verifies that direct planar strings may contain padding after the packed
// image payload and that only the required bytes are consumed.
func TestRenderEPSImageType1EightBitIgnoresTrailingStringPlaneBytesAcrossBackends(t *testing.T) {
	const width, height = 2, 1
	names := [3]string{"red", "green", "blue"}
	planes := [3]string{"1020ff", "3040ee", "5060dd"}
	want := []color.RGBA{
		{R: 0x10, G: 0x30, B: 0x50, A: 255},
		{R: 0x20, G: 0x40, B: 0x60, A: 255},
	}

	for paddedChannel, name := range names {
		t.Run(name+"-trailing-padding", func(t *testing.T) {
			sources := []string{"<1020>", "<3040>", "<5060>"}
			sources[paddedChannel] = "<" + planes[paddedChannel] + ">"
			eps := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 2 1
12 dict dup /ImageType 1 put dup /Width 2 put dup /Height 1 put
dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 -1 0 1] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources true put
dup /DataSource [ %s %s %s ] put image
%%%%EOF
`, sources[0], sources[1], sources[2]))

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
			if got := jpegImage.Bounds().Size(); got != (image.Point{X: width, Y: height}) {
				t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height)
			}
			var actualRGB, expectedRGB [3]int
			for x, expected := range want {
				actual := color.RGBAModel.Convert(jpegImage.At(x, 0)).(color.RGBA)
				actualRGB[0] += int(actual.R)
				actualRGB[1] += int(actual.G)
				actualRGB[2] += int(actual.B)
				expectedRGB[0] += int(expected.R)
				expectedRGB[1] += int(expected.G)
				expectedRGB[2] += int(expected.B)
			}
			for channel := range actualRGB {
				if delta := absInt(actualRGB[channel]/width - expectedRGB[channel]/width); delta > 55 {
					t.Fatalf("JPEG channel %d average = %d; want approximately %d (delta %d)",
						channel, actualRGB[channel]/width, expectedRGB[channel]/width, delta)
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
			wantRGB := []byte{0x10, 0x30, 0x50, 0x20, 0x40, 0x60}
			if len(rgbStreams) != 1 || !bytes.Equal(rgbStreams[0], wantRGB) {
				t.Fatalf("PDF RGB samples = %v; want %v", rgbStreams, wantRGB)
			}
	})
	}
}
