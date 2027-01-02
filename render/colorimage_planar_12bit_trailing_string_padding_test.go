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

// TestRenderEPSImageType1TwelveBitIgnoresTrailingStringPlaneBytesAcrossBackends
// verifies that each 12-bit DeviceRGB ImageType 1 string plane independently
// ignores bytes beyond its byte-aligned packed image payload.
func TestRenderEPSImageType1TwelveBitIgnoresTrailingStringPlaneBytesAcrossBackends(t *testing.T) {
	const width, height, bits = 3, 2, 12
	const maxSample = (1 << bits) - 1
	names := [3]string{"red", "green", "blue"}
	planes := [3][]byte{}
	want := make([]color.RGBA, width*height)
	for channel := 0; channel < 3; channel++ {
		samples := make([]int, width*height)
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				sample := (x*431 + y*887 + channel*1297 + 211) % (maxSample + 1)
				samples[y*width+x] = sample
				value := uint8((sample*255 + maxSample/2) / maxSample)
				switch channel {
				case 0:
					want[y*width+x].R = value
				case 1:
					want[y*width+x].G = value
				case 2:
					want[y*width+x].B = value
				}
			}
		}
		planes[channel] = packPlanarColorImageSamples(samples, width, height, bits)
	}
	for i := range want {
		want[i].A = 255
	}

	for paddedChannel, name := range names {
		t.Run(name+"-trailing-padding", func(t *testing.T) {
			sources := make([]string, 3)
			for channel, plane := range planes {
				if channel == paddedChannel {
					sources[channel] = fmt.Sprintf("<%x ee>", plane)
				} else {
					sources[channel] = fmt.Sprintf("<%x>", plane)
				}
			}
			eps := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
12 dict dup /ImageType 1 put dup /Width %d put dup /Height %d put
dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 -1 0 %d] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources true put
dup /DataSource [ %s ] put image
%%%%EOF
`, width, height, width, height, height, strings.Join(sources, " ")))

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
			if got := jpegImage.Bounds().Size(); got.X != width || got.Y != height {
				t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height)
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
		})
	}
}


// TestRenderEPSImageType1TwelveBitIgnoresPlanarScanlinePaddingBitsAcrossBackends
// verifies that the four unused low-order bits in each odd-width 12-bit
// component scanline do not become image samples.
func TestRenderEPSImageType1TwelveBitIgnoresPlanarScanlinePaddingBitsAcrossBackends(t *testing.T) {
	const width, height, bits = 3, 2, 12
	const maxSample = (1 << bits) - 1
	planes := [3][]byte{}
	want := make([]color.RGBA, width*height)
	for channel := 0; channel < 3; channel++ {
		samples := make([]int, width*height)
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				sample := (x*431 + y*887 + channel*1297 + 211) % (maxSample + 1)
				samples[y*width+x] = sample
				value := uint8((sample*255 + maxSample/2) / maxSample)
				switch channel {
				case 0:
					want[y*width+x].R = value
				case 1:
					want[y*width+x].G = value
				case 2:
					want[y*width+x].B = value
				}
			}
		}
		planes[channel] = packPlanarColorImageSamples(samples, width, height, bits)
		rowBytes := (width*bits + 7) / 8
		for y := 0; y < height; y++ {
			planes[channel][(y+1)*rowBytes-1] |= 0x0f
		}
	}
	for i := range want {
		want[i].A = 255
	}
	sources := [3]string{
		fmt.Sprintf("<%x>", planes[0]),
		fmt.Sprintf("<%x>", planes[1]),
		fmt.Sprintf("<%x>", planes[2]),
	}
	eps := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
12 dict dup /ImageType 1 put dup /Width %d put dup /Height %d put
dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 -1 0 %d] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources true put
dup /DataSource [ %s ] put image
%%%%EOF
`, width, height, width, height, height, strings.Join(sources[:], " ")))

	assertRenderEPSImageType1TwelveBitPlanarPaddingAcrossBackends(t, eps, width, height, want)
}

func assertRenderEPSImageType1TwelveBitPlanarPaddingAcrossBackends(t *testing.T, eps []byte, width, height int, want []color.RGBA) {
	t.Helper()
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

// TestRenderEPSImageType1TwelveBitIgnoresEachPlanarScanlinePaddingBitsAcrossBackends
// verifies that each component's unused low-order scanline bits are ignored independently.
func TestRenderEPSImageType1TwelveBitIgnoresEachPlanarScanlinePaddingBitsAcrossBackends(t *testing.T) {
	const width, height, bits = 3, 2, 12
	const maxSample = (1 << bits) - 1
	const rowBytes = (width*bits + 7) / 8
	names := [3]string{"red", "green", "blue"}
	planes := [3][]byte{}
	want := make([]color.RGBA, width*height)
	for channel := 0; channel < 3; channel++ {
		samples := make([]int, width*height)
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				sample := (x*431 + y*887 + channel*1297 + 211) % (maxSample + 1)
				samples[y*width+x] = sample
				value := uint8((sample*255 + maxSample/2) / maxSample)
				switch channel {
				case 0: want[y*width+x].R = value
				case 1: want[y*width+x].G = value
				case 2: want[y*width+x].B = value
				}
			}
		}
		planes[channel] = packPlanarColorImageSamples(samples, width, height, bits)
	}
	for i := range want { want[i].A = 255 }
	for paddedChannel, name := range names {
		t.Run(name+"-padding-bits", func(t *testing.T) {
			paddedPlanes := planes
			paddedPlanes[paddedChannel] = append([]byte(nil), planes[paddedChannel]...)
			for y := 0; y < height; y++ { paddedPlanes[paddedChannel][(y+1)*rowBytes-1] |= 0x0f }
			sources := [3]string{fmt.Sprintf("<%x>", paddedPlanes[0]), fmt.Sprintf("<%x>", paddedPlanes[1]), fmt.Sprintf("<%x>", paddedPlanes[2])}
			eps := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
12 dict dup /ImageType 1 put dup /Width %d put dup /Height %d put
dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 -1 0 %d] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources true put
dup /DataSource [ %s ] put image
%%%%EOF
`, width, height, width, height, height, strings.Join(sources[:], " ")))
			assertRenderEPSImageType1TwelveBitPlanarPaddingAcrossBackends(t, eps, width, height, want)
		})
	}
}

func TestRenderEPSImageType1TwelveBitRejectsEachShortStringComponentAcrossBackends(t *testing.T) {
	const width, height = 3, 2
	names := [3]string{"red", "green", "blue"}
	planes := [3]string{
		"102030405060708090a0",
		"2131415161718191a1b1",
		"32425262728292a2b2c2",
	}
	for shortest, name := range names {
		t.Run(name+"-short-string", func(t *testing.T) {
			sources := make([]string, 3)
			for channel := range names {
				if channel == shortest {
					// Leave the source one byte short of the exact packed payload.
					sources[channel] = "<" + planes[channel][:len(planes[channel])-2] + ">"
				} else {
					sources[channel] = "{<" + planes[channel] + ">}"
				}
			}
			eps := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
12 dict dup /ImageType 1 put dup /Width %d put dup /Height %d put
dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 -1 0 %d] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources true put
dup /DataSource [ %s %s %s ] put image
%%%%EOF
`, width, height, width, height, height, sources[0], sources[1], sources[2]))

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
