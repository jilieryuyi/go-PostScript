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

// TestRenderEPSPlanarColorImageProcedureAcrossBackends exercises the complete
// EPS -> VM -> graphics -> PNG/JPEG/SVG/PDF path for three procedure-backed
// planar component sources. VM-only tests cannot detect losses introduced by
// page geometry, image snapshots, or individual output serializers.
func TestRenderEPSPlanarColorImageProcedureAcrossBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 2 1
2 1 8 [1 0 0 1 0 0] { <ff00> } { <00ff> } { <0000> } true 3 colorimage
%%EOF
`)
	want := []color.RGBA{
		{R: 255, A: 255},
		{G: 255, A: 255},
	}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG planar colorimage: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode planar colorimage PNG: %v", err)
	}
	if got := pngImage.Bounds().Size(); got.X != 2 || got.Y != 1 {
		t.Fatalf("PNG dimensions = %v; want 2x1", got)
	}
	for x, expected := range want {
		if got := color.RGBAModel.Convert(pngImage.At(x, 0)).(color.RGBA); got != expected {
			t.Errorf("PNG pixel (%d,0) = %+v; want %+v", x, got, expected)
		}
	}

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG planar colorimage: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode planar colorimage JPEG: %v", err)
	}
	if got := jpegImage.Bounds().Size(); got.X != 2 || got.Y != 1 {
		t.Fatalf("JPEG dimensions = %v; want 2x1", got)
	}
	// A two-pixel JPEG is smaller than a typical chroma-subsampling block,
	// so per-pixel RGB dominance is not a valid fidelity assertion here.
	// Require visible, distinct encoded samples while PNG/SVG/PDF provide
	// exact component-level checks for the source pixels.
	jpegFirst := color.RGBAModel.Convert(jpegImage.At(0, 0)).(color.RGBA)
	jpegSecond := color.RGBAModel.Convert(jpegImage.At(1, 0)).(color.RGBA)
	if jpegFirst == (color.RGBA{R: 255, G: 255, B: 255, A: 255}) ||
		jpegSecond == (color.RGBA{R: 255, G: 255, B: 255, A: 255}) {
		t.Fatalf("JPEG pixels = %+v, %+v; want encoded image content over white background", jpegFirst, jpegSecond)
	}
	if jpegFirst == jpegSecond {
		t.Fatalf("JPEG pixels are identical (%+v); want distinct source samples", jpegFirst)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG planar colorimage: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode planar colorimage SVG: %v", err)
	}
	if len(svgDocument.Images) != 1 {
		t.Fatalf("SVG image count = %d; want 1", len(svgDocument.Images))
	}
	const dataPrefix = "data:image/png;base64,"
	if !bytes.HasPrefix([]byte(svgDocument.Images[0].Href), []byte(dataPrefix)) {
		t.Fatalf("SVG image href = %q; want embedded PNG data URI", svgDocument.Images[0].Href)
	}
	embeddedBytes, err := base64.StdEncoding.DecodeString(svgDocument.Images[0].Href[len(dataPrefix):])
	if err != nil {
		t.Fatalf("decode SVG image data URI: %v", err)
	}
	embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode embedded SVG PNG: %v", err)
	}
	if got := embeddedPNG.Bounds().Size(); got.X != 2 || got.Y != 1 {
		t.Fatalf("SVG embedded PNG dimensions = %v; want 2x1", got)
	}
	for x, expected := range want {
		if got := color.RGBAModel.Convert(embeddedPNG.At(x, 0)).(color.RGBA); got != expected {
			t.Errorf("SVG embedded pixel (%d,0) = %+v; want %+v", x, got, expected)
		}
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF planar colorimage: %v", err)
	}
	if !bytes.HasPrefix(pdfOutput.Bytes(), []byte("%PDF-")) {
		t.Fatal("PDF has invalid header")
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(rgbStreams) != 1 {
		t.Fatalf("PDF RGB image stream count = %d; want 1", len(rgbStreams))
	}
	if got, expected := rgbStreams[0], []byte{255, 0, 0, 0, 255, 0}; !bytes.Equal(got, expected) {
		t.Fatalf("PDF planar colorimage RGB samples = %v; want %v", got, expected)
	}
}


// TestRenderEPSPlanarColorImageSubByteRowsAcrossBackends verifies packed
// 1-, 2-, and 4-bit planar samples across independently byte-aligned rows.
// The chosen widths leave unused bits at the end of every scanline.
func TestRenderEPSPlanarColorImageSubByteRowsAcrossBackends(t *testing.T) {
	tests := []struct {
		bits, width, height int
	}{
		{bits: 1, width: 9, height: 2},
		{bits: 2, width: 5, height: 2},
		{bits: 4, width: 3, height: 2},
	}

	for _, test := range tests {
		t.Run(fmt.Sprintf("%d-bit", test.bits), func(t *testing.T) {
			maxSample := (1 << test.bits) - 1
			planes := make([][]byte, 3)
			want := make([]color.RGBA, test.width*test.height)
			for channel := 0; channel < 3; channel++ {
				samples := make([]int, test.width*test.height)
				for y := 0; y < test.height; y++ {
					for x := 0; x < test.width; x++ {
						sample := (x + 2*y + channel) % (maxSample + 1)
						samples[y*test.width+x] = sample
						value := uint8((sample*255 + maxSample/2) / maxSample)
						switch channel {
						case 0:
							want[y*test.width+x].R = value
						case 1:
							want[y*test.width+x].G = value
						case 2:
							want[y*test.width+x].B = value
						}
					}
				}
				planes[channel] = packPlanarColorImageSamples(samples, test.width, test.height, test.bits)
			}
			for i := range want {
				want[i].A = 255
			}

			source := fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
%d %d %d [1 0 0 -1 0 %d] { <%x> } { <%x> } { <%x> } true 3 colorimage
%%%%EOF
`, test.width, test.height, test.width, test.height, test.bits, test.height,
				planes[0], planes[1], planes[2])

			var pngOutput bytes.Buffer
			if _, err := RenderPNG([]byte(source), &pngOutput, Options{}); err != nil {
				t.Fatalf("RenderPNG: %v", err)
			}
			pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode PNG: %v", err)
			}
			assertPlanarRenderPixels(t, "PNG", pngImage, test.width, test.height, want)

			var jpegOutput bytes.Buffer
			if _, err := RenderJPEG([]byte(source), &jpegOutput, 100, color.White, Options{}); err != nil {
				t.Fatalf("RenderJPEG: %v", err)
			}
			jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode JPEG: %v", err)
			}
			if got := jpegImage.Bounds().Size(); got.X != test.width || got.Y != test.height {
				t.Fatalf("JPEG dimensions = %v; want %dx%d", got, test.width, test.height)
			}

			var svgOutput bytes.Buffer
			if _, err := RenderSVG([]byte(source), &svgOutput, Options{}); err != nil {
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
			href := svgDocument.Images[0].Href
			if !strings.HasPrefix(href, dataPrefix) {
				t.Fatalf("SVG image href = %q; want embedded PNG data URI", href)
			}
			embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(href, dataPrefix))
			if err != nil {
				t.Fatalf("decode SVG data URI: %v", err)
			}
			embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes))
			if err != nil {
				t.Fatalf("decode SVG embedded PNG: %v", err)
			}
			assertPlanarRenderPixels(t, "SVG", embeddedPNG, test.width, test.height, want)

			var pdfOutput bytes.Buffer
			if _, err := RenderPDF([]byte(source), &pdfOutput, Options{}); err != nil {
				t.Fatalf("RenderPDF: %v", err)
			}
			if !bytes.HasPrefix(pdfOutput.Bytes(), []byte("%PDF-")) {
				t.Fatal("PDF has invalid header")
			}
			rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
			if len(rgbStreams) != 1 {
				t.Fatalf("PDF RGB image stream count = %d; want 1", len(rgbStreams))
			}
			expectedRGB := make([]byte, 0, len(want)*3)
			for _, pixel := range want {
				expectedRGB = append(expectedRGB, pixel.R, pixel.G, pixel.B)
			}
			if !bytes.Equal(rgbStreams[0], expectedRGB) {
				t.Fatalf("PDF RGB samples = %v; want %v", rgbStreams[0], expectedRGB)
			}
		})
	}
}

// packPlanarColorImageSamples packs each component scanline independently,
// most-significant sample first, as required by PostScript image data.
func packPlanarColorImageSamples(samples []int, width, height, bits int) []byte {
	rowBytes := (width*bits + 7) / 8
	packed := make([]byte, rowBytes*height)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			sample := samples[y*width+x]
			for bit := 0; bit < bits; bit++ {
				if sample&(1<<(bits-1-bit)) == 0 {
					continue
				}
				bitOffset := x*bits + bit
				byteOffset := y*rowBytes + bitOffset/8
				packed[byteOffset] |= 1 << uint(7-bitOffset%8)
			}
		}
	}
	return packed
}

func assertPlanarRenderPixels(t *testing.T, backend string, got image.Image, width, height int, want []color.RGBA) {
	t.Helper()
	if bounds := got.Bounds(); bounds.Dx() != width || bounds.Dy() != height {
		t.Fatalf("%s dimensions = %v; want %dx%d", backend, bounds, width, height)
	}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			expected := want[y*width+x]
			if pixel := color.RGBAModel.Convert(got.At(x, y)).(color.RGBA); pixel != expected {
				t.Errorf("%s pixel (%d,%d) = %+v; want %+v", backend, x, y, pixel, expected)
			}
		}
	}
}


// TestRenderEPSPlanarColorImageMixedStringAndProcedureSourcesAcrossBackends
// covers every mixed direct-string/procedure combination for the three
// planar component sources. A source procedure returns one string per call;
// direct strings remain on the operand stack and must be consumed independently.
func TestRenderEPSPlanarColorImageMixedStringAndProcedureSourcesAcrossBackends(t *testing.T) {
	planes := []string{"<ff00>", "<00ff>", "<0000>"}
	want := []color.RGBA{{R: 255, A: 255}, {G: 255, A: 255}}

	for mask := 1; mask < 7; mask++ {
		t.Run(fmt.Sprintf("procedure-mask-%03b", mask), func(t *testing.T) {
			sources := make([]string, 3)
			for channel, plane := range planes {
				if mask&(1<<channel) != 0 {
					sources[channel] = "{ " + plane + " }"
				} else {
					sources[channel] = plane
				}
			}
			source := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 2 1
2 1 8 [1 0 0 1 0 0] %s %s %s true 3 colorimage
%%%%EOF
`, sources[0], sources[1], sources[2]))

			var pngOutput bytes.Buffer
			if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
				t.Fatalf("RenderPNG: %v", err)
			}
			pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode PNG: %v", err)
			}
			assertPlanarRenderPixels(t, "PNG", pngImage, 2, 1, want)

			var jpegOutput bytes.Buffer
			if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
				t.Fatalf("RenderJPEG: %v", err)
			}
			jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode JPEG: %v", err)
			}
			if got := jpegImage.Bounds().Size(); got.X != 2 || got.Y != 1 {
				t.Fatalf("JPEG dimensions = %v; want 2x1", got)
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
				t.Fatalf("decode SVG data URI: %v", err)
			}
			embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes))
			if err != nil {
				t.Fatalf("decode SVG embedded PNG: %v", err)
			}
			assertPlanarRenderPixels(t, "SVG", embeddedPNG, 2, 1, want)

			var pdfOutput bytes.Buffer
			if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
				t.Fatalf("RenderPDF: %v", err)
			}
			rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
			if len(rgbStreams) != 1 {
				t.Fatalf("PDF RGB image stream count = %d; want 1", len(rgbStreams))
			}
			if got, expected := rgbStreams[0], []byte{255, 0, 0, 0, 255, 0}; !bytes.Equal(got, expected) {
				t.Fatalf("PDF RGB samples = %v; want %v", got, expected)
			}
		})
	}
}


// TestRenderEPSPlanarColorImageChunkedMixedSourcesAcrossBackends verifies
// that a procedure-backed component can yield one-byte chunks while the other
// two planar components are supplied as direct strings. It covers procedure
// sources in the first, middle, and last component positions.
func TestRenderEPSPlanarColorImageChunkedMixedSourcesAcrossBackends(t *testing.T) {
	directPlanes := []string{"<ff00>", "<00ff>", "<2040>"}
	for procedureChannel := 0; procedureChannel < 3; procedureChannel++ {
		t.Run(fmt.Sprintf("procedure-channel-%d", procedureChannel), func(t *testing.T) {
			sources := append([]string(nil), directPlanes...)
			sources[procedureChannel] = "{ <ff> }"
			source := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 2 1
2 1 8 [1 0 0 1 0 0] %s %s %s true 3 colorimage
%%%%EOF
`, sources[0], sources[1], sources[2]))

			want := make([]color.RGBA, 2)
			for x := range want {
				values := [3]uint8{255, 255, 0}
				values[0] = []uint8{255, 0}[x]
				values[1] = []uint8{0, 255}[x]
				values[2] = []uint8{32, 64}[x]
				values[procedureChannel] = 255
				want[x] = color.RGBA{R: values[0], G: values[1], B: values[2], A: 255}
			}

			var pngOutput bytes.Buffer
			if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
				t.Fatalf("RenderPNG: %v", err)
			}
			pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode PNG: %v", err)
			}
			assertPlanarRenderPixels(t, "PNG", pngImage, 2, 1, want)

			var jpegOutput bytes.Buffer
			if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
				t.Fatalf("RenderJPEG: %v", err)
			}
			jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode JPEG: %v", err)
			}
			if got := jpegImage.Bounds().Size(); got.X != 2 || got.Y != 1 {
				t.Fatalf("JPEG dimensions = %v; want 2x1", got)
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
				t.Fatalf("decode SVG data URI: %v", err)
			}
			embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes))
			if err != nil {
				t.Fatalf("decode SVG embedded PNG: %v", err)
			}
			assertPlanarRenderPixels(t, "SVG", embeddedPNG, 2, 1, want)

			var pdfOutput bytes.Buffer
			if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
				t.Fatalf("RenderPDF: %v", err)
			}
			rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
			if len(rgbStreams) != 1 {
				t.Fatalf("PDF RGB image stream count = %d; want 1", len(rgbStreams))
			}
			expectedPDF := make([]byte, 0, 6)
			for _, pixel := range want {
				expectedPDF = append(expectedPDF, pixel.R, pixel.G, pixel.B)
			}
			if got := rgbStreams[0]; !bytes.Equal(got, expectedPDF) {
				t.Fatalf("PDF RGB samples = %v; want %v", got, expectedPDF)
			}
		})
	}
}


// TestRenderEPSPlanarColorImageSubByteChunkedMixedSourcesAcrossBackends
// verifies that one-byte procedure chunks are accumulated for packed 1-, 2-,
// and 4-bit component planes while the other planes use direct strings.
func TestRenderEPSPlanarColorImageSubByteChunkedMixedSourcesAcrossBackends(t *testing.T) {
	tests := []struct {
		bits, width, height int
		chunkByte            byte
	}{
		{bits: 1, width: 9, height: 2, chunkByte: 0x80},
		{bits: 2, width: 5, height: 2, chunkByte: 0x40},
		{bits: 4, width: 3, height: 2, chunkByte: 0x10},
	}

	for _, test := range tests {
		for procedureChannel := 0; procedureChannel < 3; procedureChannel++ {
			t.Run(fmt.Sprintf("%d-bit/procedure-channel-%d", test.bits, procedureChannel), func(t *testing.T) {
				maxSample := (1 << test.bits) - 1
				planes := make([]string, 3)
				want := make([]color.RGBA, test.width*test.height)
				for channel := 0; channel < 3; channel++ {
					samples := make([]int, test.width*test.height)
					if channel == procedureChannel {
						for y := 0; y < test.height; y++ {
							for x := 0; x < test.width; x++ {
								bitOffset := x * test.bits
								shift := 8 - test.bits - bitOffset%8
								samples[y*test.width+x] = int((test.chunkByte >> uint(shift)) & byte(maxSample))
							}
						}
					} else {
						for y := 0; y < test.height; y++ {
							for x := 0; x < test.width; x++ {
								samples[y*test.width+x] = (x + 2*y + channel) % (maxSample + 1)
							}
						}
					}
					packed := packPlanarColorImageSamples(samples, test.width, test.height, test.bits)
					if channel == procedureChannel {
						for _, value := range packed {
							if value != test.chunkByte {
								t.Fatalf("procedure fixture packed byte = %#02x; want repeated chunk %#02x", value, test.chunkByte)
							}
						}
						planes[channel] = fmt.Sprintf("{ <%02x> }", test.chunkByte)
					} else {
						planes[channel] = fmt.Sprintf("<%x>", packed)
					}
					for i, sample := range samples {
						value := uint8(sample * 255 / maxSample)
						switch channel {
						case 0:
							want[i].R = value
						case 1:
							want[i].G = value
						case 2:
							want[i].B = value
						}
					}
				}
				for i := range want {
					want[i].A = 255
				}

				source := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
%d %d %d [1 0 0 -1 0 %d] %s %s %s true 3 colorimage
%%%%EOF
`, test.width, test.height, test.width, test.height, test.bits, test.height,
					planes[0], planes[1], planes[2]))

				var pngOutput bytes.Buffer
				if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
					t.Fatalf("RenderPNG: %v", err)
				}
				pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
				if err != nil {
					t.Fatalf("decode PNG: %v", err)
				}
				assertPlanarRenderPixels(t, "PNG", pngImage, test.width, test.height, want)

				var jpegOutput bytes.Buffer
				if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
					t.Fatalf("RenderJPEG: %v", err)
				}
				jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
				if err != nil {
					t.Fatalf("decode JPEG: %v", err)
				}
				if got := jpegImage.Bounds().Size(); got.X != test.width || got.Y != test.height {
					t.Fatalf("JPEG dimensions = %v; want %dx%d", got, test.width, test.height)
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
					t.Fatalf("decode SVG data URI: %v", err)
				}
				embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes))
				if err != nil {
					t.Fatalf("decode SVG embedded PNG: %v", err)
				}
				assertPlanarRenderPixels(t, "SVG", embeddedPNG, test.width, test.height, want)

				var pdfOutput bytes.Buffer
				if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
					t.Fatalf("RenderPDF: %v", err)
				}
				rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
				if len(rgbStreams) != 1 {
					t.Fatalf("PDF RGB image stream count = %d; want 1", len(rgbStreams))
				}
				expectedRGB := make([]byte, 0, len(want)*3)
				for _, pixel := range want {
					expectedRGB = append(expectedRGB, pixel.R, pixel.G, pixel.B)
				}
				if !bytes.Equal(rgbStreams[0], expectedRGB) {
					t.Fatalf("PDF RGB samples = %v; want %v", rgbStreams[0], expectedRGB)
				}
			})
		}
	}
}


// TestRenderEPSPlanarColorImageAllChunkedProcedureSourcesAcrossBackends
// verifies that all three planar component procedures can independently yield
// one-byte chunks before the VM advances to the next component source.
func TestRenderEPSPlanarColorImageAllChunkedProcedureSourcesAcrossBackends(t *testing.T) {
	const width, height = 3, 2
	planeValues := [3]byte{0x80, 0x40, 0x20}
	want := make([]color.RGBA, width*height)
	for i := range want {
		want[i] = color.RGBA{R: planeValues[0], G: planeValues[1], B: planeValues[2], A: 255}
	}

	source := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
%d %d 8 [1 0 0 -1 0 %d] { <%02x> } { <%02x> } { <%02x> } true 3 colorimage
%%%%EOF
`, width, height, width, height, height, planeValues[0], planeValues[1], planeValues[2]))

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	assertPlanarRenderPixels(t, "PNG", pngImage, width, height, want)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode JPEG: %v", err)
	}
	if got := jpegImage.Bounds().Size(); got.X != width || got.Y != height {
		t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height)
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
		t.Fatalf("decode SVG data URI: %v", err)
	}
	embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode SVG embedded PNG: %v", err)
	}
	assertPlanarRenderPixels(t, "SVG", embeddedPNG, width, height, want)

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(rgbStreams) != 1 {
		t.Fatalf("PDF RGB image stream count = %d; want 1", len(rgbStreams))
	}
	expectedRGB := make([]byte, 0, len(want)*3)
	for _, pixel := range want {
		expectedRGB = append(expectedRGB, pixel.R, pixel.G, pixel.B)
	}
	if !bytes.Equal(rgbStreams[0], expectedRGB) {
		t.Fatalf("PDF RGB samples = %v; want %v", rgbStreams[0], expectedRGB)
	}
}


// TestRenderEPSPlanarColorImageAllChunkedSubByteSourcesAcrossBackends verifies
// that all three planar component procedures can return one-byte chunks for
// packed 1-, 2-, and 4-bit samples, including independently byte-aligned rows.
func TestRenderEPSPlanarColorImageAllChunkedSubByteSourcesAcrossBackends(t *testing.T) {
	tests := []struct {
		bits, width, height int
		chunkBytes           [3]byte
	}{
		{bits: 1, width: 9, height: 2, chunkBytes: [3]byte{0x80, 0x40, 0x20}},
		{bits: 2, width: 5, height: 2, chunkBytes: [3]byte{0x40, 0x80, 0xc0}},
		{bits: 4, width: 3, height: 2, chunkBytes: [3]byte{0x10, 0x20, 0x30}},
	}

	for _, test := range tests {
		t.Run(fmt.Sprintf("%d-bit", test.bits), func(t *testing.T) {
			planes := make([]string, 3)
			want := make([]color.RGBA, test.width*test.height)
			maxSample := (1 << test.bits) - 1
			for channel, chunkByte := range test.chunkBytes {
				rowBytes := (test.width*test.bits + 7) / 8
				packed := bytes.Repeat([]byte{chunkByte}, rowBytes*test.height)
				planes[channel] = fmt.Sprintf("{ <%02x> }", chunkByte)
				for y := 0; y < test.height; y++ {
					for x := 0; x < test.width; x++ {
						bitOffset := x * test.bits
						shift := 8 - test.bits - bitOffset%8
						sample := int((packed[y*rowBytes+bitOffset/8] >> uint(shift)) & byte(maxSample))
						value := uint8(sample * 255 / maxSample)
						switch channel {
						case 0:
							want[y*test.width+x].R = value
						case 1:
							want[y*test.width+x].G = value
						case 2:
							want[y*test.width+x].B = value
						}
					}
				}
			}
			for i := range want {
				want[i].A = 255
			}

			source := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
%d %d %d [1 0 0 -1 0 %d] %s %s %s true 3 colorimage
%%%%EOF
`, test.width, test.height, test.width, test.height, test.bits, test.height,
				planes[0], planes[1], planes[2]))

			var pngOutput bytes.Buffer
			if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
				t.Fatalf("RenderPNG: %v", err)
			}
			pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode PNG: %v", err)
			}
			assertPlanarRenderPixels(t, "PNG", pngImage, test.width, test.height, want)

			var jpegOutput bytes.Buffer
			if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
				t.Fatalf("RenderJPEG: %v", err)
			}
			jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode JPEG: %v", err)
			}
			if got := jpegImage.Bounds().Size(); got.X != test.width || got.Y != test.height {
				t.Fatalf("JPEG dimensions = %v; want %dx%d", got, test.width, test.height)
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
				t.Fatalf("decode SVG data URI: %v", err)
			}
			embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes))
			if err != nil {
				t.Fatalf("decode SVG embedded PNG: %v", err)
			}
			assertPlanarRenderPixels(t, "SVG", embeddedPNG, test.width, test.height, want)

			var pdfOutput bytes.Buffer
			if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
				t.Fatalf("RenderPDF: %v", err)
			}
			rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
			if len(rgbStreams) != 1 {
				t.Fatalf("PDF RGB image stream count = %d; want 1", len(rgbStreams))
			}
			expectedRGB := make([]byte, 0, len(want)*3)
			for _, pixel := range want {
				expectedRGB = append(expectedRGB, pixel.R, pixel.G, pixel.B)
			}
			if !bytes.Equal(rgbStreams[0], expectedRGB) {
				t.Fatalf("PDF RGB samples = %v; want %v", rgbStreams[0], expectedRGB)
			}
		})
	}
}


// TestRenderEPSPlanarColorImageUnequalChunkSizesAcrossBackends verifies that
// each planar component can use a different sequence of chunk sizes, including
// boundaries that split pixels and cross scanlines, without changing output.
func TestRenderEPSPlanarColorImageUnequalChunkSizesAcrossBackends(t *testing.T) {
	chunks := [3][]string{
		{"<11>", "<22331122>", "<33>"},
		{"<4455>", "<664455>", "<66>"},
		{"<77889977>", "<88>", "<99>"},
	}
	channels := [3]string{"r", "g", "b"}
	procedures := make([]string, 3)
	for channel := range chunks {
		procedures[channel] = fmt.Sprintf("/%sChunks [ %s ] def /%sIndex 0 def { %sChunks %sIndex get /%sIndex %sIndex 1 add def }",
			channels[channel], strings.Join(chunks[channel], " "),
			channels[channel], channels[channel], channels[channel], channels[channel], channels[channel])
	}

	want := []color.RGBA{
		{R: 0x11, G: 0x44, B: 0x77, A: 255},
		{R: 0x22, G: 0x55, B: 0x88, A: 255},
		{R: 0x33, G: 0x66, B: 0x99, A: 255},
		{R: 0x11, G: 0x44, B: 0x77, A: 255},
		{R: 0x22, G: 0x55, B: 0x88, A: 255},
		{R: 0x33, G: 0x66, B: 0x99, A: 255},
	}
	source := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 3 2
%s
3 2 8 [1 0 0 -1 0 2] { rChunks rIndex get /rIndex rIndex 1 add def } { gChunks gIndex get /gIndex gIndex 1 add def } { bChunks bIndex get /bIndex bIndex 1 add def } true 3 colorimage
%%%%EOF
`, strings.Join(procedures, "\n")))

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	assertPlanarRenderPixels(t, "PNG", pngImage, 3, 2, want)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode JPEG: %v", err)
	}
	if got := jpegImage.Bounds().Size(); got.X != 3 || got.Y != 2 {
		t.Fatalf("JPEG dimensions = %v; want 3x2", got)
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
		t.Fatalf("decode SVG data URI: %v", err)
	}
	embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode SVG embedded PNG: %v", err)
	}
	assertPlanarRenderPixels(t, "SVG", embeddedPNG, 3, 2, want)

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(rgbStreams) != 1 {
		t.Fatalf("PDF RGB image stream count = %d; want 1", len(rgbStreams))
	}
	expectedRGB := make([]byte, 0, len(want)*3)
	for _, pixel := range want {
		expectedRGB = append(expectedRGB, pixel.R, pixel.G, pixel.B)
	}
	if !bytes.Equal(rgbStreams[0], expectedRGB) {
		t.Fatalf("PDF RGB samples = %v; want %v", rgbStreams[0], expectedRGB)
	}
}


// TestRenderEPSPlanarColorImageUnequalSubByteChunkSizesAcrossBackends verifies
// that packed planar component streams retain independent row alignment when
// each RGB procedure returns a different sequence of chunk sizes.
func TestRenderEPSPlanarColorImageUnequalSubByteChunkSizesAcrossBackends(t *testing.T) {
	tests := []struct {
		bits, width, height int
	}{
		{bits: 1, width: 9, height: 2},
		{bits: 2, width: 5, height: 2},
		{bits: 4, width: 3, height: 2},
	}

	chunkEnds := [3][]int{
		{1, 3, 4}, // red: 1+2+1 bytes
		{2, 3, 4}, // green: 2+1+1 bytes
		{3, 4},    // blue: 3+1 bytes
	}
	channels := [3]string{"r", "g", "b"}

	for _, test := range tests {
		t.Run(fmt.Sprintf("%d-bit", test.bits), func(t *testing.T) {
			planes := [3][]byte{}
			want := make([]color.RGBA, test.width*test.height)
			maxSample := (1 << test.bits) - 1

			for channel := 0; channel < 3; channel++ {
				samples := make([]int, test.width*test.height)
				for y := 0; y < test.height; y++ {
					for x := 0; x < test.width; x++ {
						samples[y*test.width+x] = (x*(channel+1) + y*(channel+2) + channel) % (maxSample + 1)
					}
				}
				planes[channel] = packPlanarColorImageSamples(samples, test.width, test.height, test.bits)
				for i, sample := range samples {
					value := uint8(sample * 255 / maxSample)
					switch channel {
					case 0:
						want[i].R = value
					case 1:
						want[i].G = value
					case 2:
						want[i].B = value
					}
				}
			}
			for i := range want {
				want[i].A = 255
			}

			procedures := make([]string, 3)
			for channel, plane := range planes {
				start := 0
				chunks := make([]string, 0, len(chunkEnds[channel]))
				for _, end := range chunkEnds[channel] {
					if end > len(plane) {
						t.Fatalf("fixture chunk boundary %d exceeds %d-byte plane", end, len(plane))
					}
					chunks = append(chunks, fmt.Sprintf("<%x>", plane[start:end]))
					start = end
				}
				if start != len(plane) {
					t.Fatalf("fixture chunks cover %d of %d plane bytes", start, len(plane))
				}
				procedures[channel] = fmt.Sprintf("/%sChunks [ %s ] def /%sIndex 0 def { %sChunks %sIndex get /%sIndex %sIndex 1 add def }",
					channels[channel], strings.Join(chunks, " "),
					channels[channel], channels[channel], channels[channel], channels[channel], channels[channel])
			}

			source := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
%s
%d %d %d [1 0 0 -1 0 %d] { rChunks rIndex get /rIndex rIndex 1 add def } { gChunks gIndex get /gIndex gIndex 1 add def } { bChunks bIndex get /bIndex bIndex 1 add def } true 3 colorimage
%%%%EOF
`, test.width, test.height, strings.Join(procedures, "\n"),
				test.width, test.height, test.bits, test.height))

			var pngOutput bytes.Buffer
			if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
				t.Fatalf("RenderPNG: %v", err)
			}
			pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode PNG: %v", err)
			}
			assertPlanarRenderPixels(t, "PNG", pngImage, test.width, test.height, want)

			var jpegOutput bytes.Buffer
			if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
				t.Fatalf("RenderJPEG: %v", err)
			}
			jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode JPEG: %v", err)
			}
			if got := jpegImage.Bounds().Size(); got.X != test.width || got.Y != test.height {
				t.Fatalf("JPEG dimensions = %v; want %dx%d", got, test.width, test.height)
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
				t.Fatalf("decode SVG data URI: %v", err)
			}
			embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes))
			if err != nil {
				t.Fatalf("decode SVG embedded PNG: %v", err)
			}
			assertPlanarRenderPixels(t, "SVG", embeddedPNG, test.width, test.height, want)

			var pdfOutput bytes.Buffer
			if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
				t.Fatalf("RenderPDF: %v", err)
			}
			rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
			if len(rgbStreams) != 1 {
				t.Fatalf("PDF RGB image stream count = %d; want 1", len(rgbStreams))
			}
			expectedRGB := make([]byte, 0, len(want)*3)
			for _, pixel := range want {
				expectedRGB = append(expectedRGB, pixel.R, pixel.G, pixel.B)
			}
			if !bytes.Equal(rgbStreams[0], expectedRGB) {
				t.Fatalf("PDF RGB samples = %v; want %v", rgbStreams[0], expectedRGB)
			}
		})
	}
}


// TestRenderEPSPlanarColorImageUnequal12BitChunkSizesAcrossBackends verifies
// that 12-bit samples remain intact when independent planar procedures split
// their packed streams at different byte boundaries, including inside samples.
func TestRenderEPSPlanarColorImageUnequal12BitChunkSizesAcrossBackends(t *testing.T) {
	const width, height, bits = 3, 2, 12
	const maxSample = (1 << bits) - 1
	chunkEnds := [3][]int{
		{1, 5, 10}, // red: 1+4+5 bytes
		{3, 7, 10}, // green: 3+4+3 bytes
		{4, 6, 10}, // blue: 4+2+4 bytes
	}
	channels := [3]string{"r", "g", "b"}
	planes := [3][]byte{}
	want := make([]color.RGBA, width*height)

	for channel := 0; channel < 3; channel++ {
		packedRowBytes := (width*bits + 7) / 8
		planes[channel] = make([]byte, packedRowBytes*height)
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				sample := (x*613 + y*947 + channel*1103 + 127) % (maxSample + 1)
				for bit := 0; bit < bits; bit++ {
					if sample&(1<<(bits-1-bit)) == 0 {
						continue
					}
					bitOffset := x*bits + bit
					planes[channel][y*packedRowBytes+bitOffset/8] |= 1 << uint(7-bitOffset%8)
				}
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
	}
	for i := range want {
		want[i].A = 255
	}

	procedures := make([]string, 3)
	for channel, plane := range planes {
		start := 0
		chunks := make([]string, 0, len(chunkEnds[channel]))
		for _, end := range chunkEnds[channel] {
			if end > len(plane) {
				t.Fatalf("fixture chunk boundary %d exceeds %d-byte plane", end, len(plane))
			}
			chunks = append(chunks, fmt.Sprintf("<%x>", plane[start:end]))
			start = end
		}
		if start != len(plane) {
			t.Fatalf("fixture chunks cover %d of %d plane bytes", start, len(plane))
		}
		procedures[channel] = fmt.Sprintf("/%sChunks [ %s ] def /%sIndex 0 def { %sChunks %sIndex get /%sIndex %sIndex 1 add def }",
			channels[channel], strings.Join(chunks, " "),
			channels[channel], channels[channel], channels[channel], channels[channel], channels[channel])
	}

	source := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
%s
%d %d %d [1 0 0 -1 0 %d] { rChunks rIndex get /rIndex rIndex 1 add def } { gChunks gIndex get /gIndex gIndex 1 add def } { bChunks bIndex get /bIndex bIndex 1 add def } true 3 colorimage
%%%%EOF
`, width, height, strings.Join(procedures, "\n"), width, height, bits, height))

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	assertPlanarRenderPixels(t, "PNG", pngImage, width, height, want)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode JPEG: %v", err)
	}
	if got := jpegImage.Bounds().Size(); got.X != width || got.Y != height {
		t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height)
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
		t.Fatalf("decode SVG data URI: %v", err)
	}
	embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode SVG embedded PNG: %v", err)
	}
	assertPlanarRenderPixels(t, "SVG", embeddedPNG, width, height, want)

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(rgbStreams) != 1 {
		t.Fatalf("PDF RGB image stream count = %d; want 1", len(rgbStreams))
	}
	expectedRGB := make([]byte, 0, len(want)*3)
	for _, pixel := range want {
		expectedRGB = append(expectedRGB, pixel.R, pixel.G, pixel.B)
	}
	if !bytes.Equal(rgbStreams[0], expectedRGB) {
		t.Fatalf("PDF RGB samples = %v; want %v", rgbStreams[0], expectedRGB)
	}
}


func TestRenderEPSChunkyColorImage12BitAcrossBackends(t *testing.T) {
	const width, height, bits = 3, 2, 12
	const maxSample = (1 << bits) - 1
	rowBytes := (width*3*bits + 7) / 8
	packed := make([]byte, rowBytes*height)
	want := make([]color.RGBA, width*height)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			pixel := color.RGBA{A: 255}
			for channel := 0; channel < 3; channel++ {
				sample := (x*613 + y*947 + channel*1103 + 127) % (maxSample + 1)
				sampleIndex := x*3 + channel
				for bit := 0; bit < bits; bit++ {
					if sample&(1<<(bits-1-bit)) == 0 {
						continue
					}
					bitOffset := sampleIndex*bits + bit
					packed[y*rowBytes+bitOffset/8] |= 1 << uint(7-bitOffset%8)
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
	}
	source := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
%d %d %d [1 0 0 -1 0 %d] { <%x> } false 3 colorimage
%%%%EOF
`, width, height, width, height, bits, height, packed))

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	assertPlanarRenderPixels(t, "PNG", pngImage, width, height, want)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode JPEG: %v", err)
	}
	if got := jpegImage.Bounds().Size(); got.X != width || got.Y != height {
		t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height)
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
		t.Fatalf("decode SVG data URI: %v", err)
	}
	embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode SVG embedded PNG: %v", err)
	}
	assertPlanarRenderPixels(t, "SVG", embeddedPNG, width, height, want)

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(rgbStreams) != 1 {
		t.Fatalf("PDF RGB image stream count = %d; want 1", len(rgbStreams))
	}
	expectedRGB := make([]byte, 0, len(want)*3)
	for _, pixel := range want {
		expectedRGB = append(expectedRGB, pixel.R, pixel.G, pixel.B)
	}
	if !bytes.Equal(rgbStreams[0], expectedRGB) {
		t.Fatalf("PDF RGB samples = %v; want %v", rgbStreams[0], expectedRGB)
	}
}

func TestRenderEPSChunkyColorImage12BitChunkedProcedureAcrossBackends(t *testing.T) {
	const width, height, bits = 3, 2, 12
	const maxSample = (1 << bits) - 1
	rowBytes := (width*3*bits + 7) / 8
	packed := make([]byte, rowBytes*height)
	want := make([]color.RGBA, width*height)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			pixel := color.RGBA{A: 255}
			for channel := 0; channel < 3; channel++ {
				sample := (x*613 + y*947 + channel*1103 + 127) % (maxSample + 1)
				sampleIndex := x*3 + channel
				for bit := 0; bit < bits; bit++ {
					if sample&(1<<(bits-1-bit)) == 0 {
						continue
					}
					bitOffset := sampleIndex*bits + bit
					packed[y*rowBytes+bitOffset/8] |= 1 << uint(7-bitOffset%8)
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
	}
	chunks := make([]string, len(packed))
	for i, value := range packed {
		chunks[i] = fmt.Sprintf("<%02x>", value)
	}
	source := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
/chunks [%s] def
/chunkIndex 0 def
%d %d %d [1 0 0 -1 0 %d] { chunks chunkIndex get /chunkIndex chunkIndex 1 add def } false 3 colorimage
%%%%EOF
`, width, height, strings.Join(chunks, " "), width, height, bits, height))

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	assertPlanarRenderPixels(t, "PNG", pngImage, width, height, want)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode JPEG: %v", err)
	}
	if got := jpegImage.Bounds().Size(); got.X != width || got.Y != height {
		t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height)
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
		t.Fatalf("decode SVG data URI: %v", err)
	}
	embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode SVG embedded PNG: %v", err)
	}
	assertPlanarRenderPixels(t, "SVG", embeddedPNG, width, height, want)

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(rgbStreams) != 1 {
		t.Fatalf("PDF RGB image stream count = %d; want 1", len(rgbStreams))
	}
	expectedRGB := make([]byte, 0, len(want)*3)
	for _, pixel := range want {
		expectedRGB = append(expectedRGB, pixel.R, pixel.G, pixel.B)
	}
	if !bytes.Equal(rgbStreams[0], expectedRGB) {
		t.Fatalf("PDF RGB samples = %v; want %v", rgbStreams[0], expectedRGB)
	}
}


// TestRenderEPSChunkyColorImage12BitUnevenProcedureChunksAcrossBackends
// verifies that chunky 12-bit samples remain aligned when procedure results
// have uneven lengths that split packed samples and cross scanline boundaries.
func TestRenderEPSChunkyColorImage12BitUnevenProcedureChunksAcrossBackends(t *testing.T) {
	const width, height, bits = 3, 2, 12
	const maxSample = (1 << bits) - 1
	rowBytes := (width*3*bits + 7) / 8
	packed := make([]byte, rowBytes*height)
	want := make([]color.RGBA, width*height)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			pixel := color.RGBA{A: 255}
			for channel := 0; channel < 3; channel++ {
				sample := (x*613 + y*947 + channel*1103 + 127) % (maxSample + 1)
				sampleIndex := x*3 + channel
				for bit := 0; bit < bits; bit++ {
					if sample&(1<<(bits-1-bit)) == 0 {
						continue
					}
					bitOffset := sampleIndex*bits + bit
					packed[y*rowBytes+bitOffset/8] |= 1 << uint(7-bitOffset%8)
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
	}

	// Deliberately split inside 12-bit samples and immediately around the
	// byte-aligned scanline boundary (rowBytes bytes per row).
	chunkEnds := []int{1, 4, 5, rowBytes - 1, rowBytes, rowBytes + 2, len(packed)}
	chunks := make([]string, 0, len(chunkEnds))
	start := 0
	for _, end := range chunkEnds {
		if end <= start || end > len(packed) {
			t.Fatalf("invalid chunk boundary %d after %d for %d-byte image", end, start, len(packed))
		}
		chunks = append(chunks, fmt.Sprintf("<%x>", packed[start:end]))
		start = end
	}
	if start != len(packed) {
		t.Fatalf("procedure chunks cover %d of %d bytes", start, len(packed))
	}
	source := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
/chunks [ %s ] def
/chunkIndex 0 def
%d %d %d [1 0 0 -1 0 %d] { chunks chunkIndex get /chunkIndex chunkIndex 1 add def } false 3 colorimage
%%%%EOF
`, width, height, strings.Join(chunks, " "), width, height, bits, height))

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	assertPlanarRenderPixels(t, "PNG", pngImage, width, height, want)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode JPEG: %v", err)
	}
	if got := jpegImage.Bounds().Size(); got.X != width || got.Y != height {
		t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height)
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
		t.Fatalf("decode SVG data URI: %v", err)
	}
	embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode SVG embedded PNG: %v", err)
	}
	assertPlanarRenderPixels(t, "SVG", embeddedPNG, width, height, want)

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(rgbStreams) != 1 {
		t.Fatalf("PDF RGB image stream count = %d; want 1", len(rgbStreams))
	}
	expectedRGB := make([]byte, 0, len(want)*3)
	for _, pixel := range want {
		expectedRGB = append(expectedRGB, pixel.R, pixel.G, pixel.B)
	}
	if !bytes.Equal(rgbStreams[0], expectedRGB) {
		t.Fatalf("PDF RGB samples = %v; want %v", rgbStreams[0], expectedRGB)
	}
}

// TestRenderEPSPlanarColorImage12BitMixedStringAndProcedureSourcesAcrossBackends
// verifies that direct strings and one-byte procedure chunks can be mixed
// independently across all three 12-bit planar component sources.
func TestRenderEPSPlanarColorImage12BitMixedStringAndProcedureSourcesAcrossBackends(t *testing.T) {
	const width, height, bits = 3, 2, 12
	const maxSample = (1 << bits) - 1
	channels := [3]string{"r", "g", "b"}
	planes := [3][]byte{}
	want := make([]color.RGBA, width*height)

	for channel := 0; channel < 3; channel++ {
		samples := make([]int, width*height)
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				sample := (x*613 + y*947 + channel*1103 + 127) % (maxSample + 1)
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

	for mask := 1; mask < 7; mask++ {
		t.Run(fmt.Sprintf("procedure-mask-%03b", mask), func(t *testing.T) {
			sources := make([]string, 3)
			definitions := make([]string, 0, 3)
			for channel, plane := range planes {
				if mask&(1<<channel) == 0 {
					sources[channel] = fmt.Sprintf("<%x>", plane)
					continue
				}
				chunks := make([]string, len(plane))
				for i, value := range plane {
					chunks[i] = fmt.Sprintf("<%02x>", value)
				}
				definitions = append(definitions, fmt.Sprintf("/%sChunks [ %s ] def /%sIndex 0 def",
					channels[channel], strings.Join(chunks, " "), channels[channel]))
				sources[channel] = fmt.Sprintf("{ %sChunks %sIndex get /%sIndex %sIndex 1 add def }",
					channels[channel], channels[channel], channels[channel], channels[channel])
			}
			source := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
%s
%d %d %d [1 0 0 -1 0 %d] %s %s %s true 3 colorimage
%%%%EOF
`, width, height, strings.Join(definitions, "\n"), width, height, bits, height,
				sources[0], sources[1], sources[2]))

			var pngOutput bytes.Buffer
			if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
				t.Fatalf("RenderPNG: %v", err)
			}
			pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode PNG: %v", err)
			}
			assertPlanarRenderPixels(t, "PNG", pngImage, width, height, want)

			var jpegOutput bytes.Buffer
			if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
				t.Fatalf("RenderJPEG: %v", err)
			}
			jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode JPEG: %v", err)
			}
			if got := jpegImage.Bounds().Size(); got.X != width || got.Y != height {
				t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height)
			}
			var actualRGB [3]int
			var expectedRGB [3]int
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
				t.Fatalf("decode SVG data URI: %v", err)
			}
			embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes))
			if err != nil {
				t.Fatalf("decode SVG embedded PNG: %v", err)
			}
			assertPlanarRenderPixels(t, "SVG", embeddedPNG, width, height, want)

			var pdfOutput bytes.Buffer
			if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
				t.Fatalf("RenderPDF: %v", err)
			}
			rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
			if len(rgbStreams) != 1 {
				t.Fatalf("PDF RGB image stream count = %d; want 1", len(rgbStreams))
			}
			expectedRGBBytes := make([]byte, 0, len(want)*3)
			for _, pixel := range want {
				expectedRGBBytes = append(expectedRGBBytes, pixel.R, pixel.G, pixel.B)
			}
			if !bytes.Equal(rgbStreams[0], expectedRGBBytes) {
				t.Fatalf("PDF RGB samples = %v; want %v", rgbStreams[0], expectedRGBBytes)
			}
			if bytes.Contains(pdfOutput.Bytes(), []byte("/SMask")) {
				t.Fatal("PDF unexpectedly contains a soft mask for fully opaque mixed-source pixels")
			}
		})
	}
}

// TestRenderEPSPlanarColorImage12BitSingleByteProcedureSourcesAcrossBackends
// verifies that each independently byte-aligned 12-bit plane can be delivered
// one byte at a time without losing sample or scanline alignment.
func TestRenderEPSPlanarColorImage12BitSingleByteProcedureSourcesAcrossBackends(t *testing.T) {
	const width, height, bits = 3, 2, 12
	const maxSample = (1 << bits) - 1
	channels := [3]string{"r", "g", "b"}
	planes := [3][]byte{}
	want := make([]color.RGBA, width*height)

	for channel := 0; channel < 3; channel++ {
		samples := make([]int, width*height)
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				sample := (x*613 + y*947 + channel*1103 + 127) % (maxSample + 1)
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

	procedures := make([]string, 3)
	for channel, plane := range planes {
		chunks := make([]string, len(plane))
		for i, value := range plane {
			chunks[i] = fmt.Sprintf("<%02x>", value)
		}
		procedures[channel] = fmt.Sprintf("/%sChunks [ %s ] def /%sIndex 0 def { %sChunks %sIndex get /%sIndex %sIndex 1 add def }",
			channels[channel], strings.Join(chunks, " "),
			channels[channel], channels[channel], channels[channel], channels[channel], channels[channel])
	}

	source := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
%s
%d %d %d [1 0 0 -1 0 %d] { rChunks rIndex get /rIndex rIndex 1 add def } { gChunks gIndex get /gIndex gIndex 1 add def } { bChunks bIndex get /bIndex bIndex 1 add def } true 3 colorimage
%%%%EOF
`, width, height, strings.Join(procedures, "\n"), width, height, bits, height))

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	assertPlanarRenderPixels(t, "PNG", pngImage, width, height, want)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode JPEG: %v", err)
	}
	if got := jpegImage.Bounds().Size(); got.X != width || got.Y != height {
		t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height)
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
		t.Fatalf("decode SVG data URI: %v", err)
	}
	embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode SVG embedded PNG: %v", err)
	}
	assertPlanarRenderPixels(t, "SVG", embeddedPNG, width, height, want)

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(rgbStreams) != 1 {
		t.Fatalf("PDF RGB image stream count = %d; want 1", len(rgbStreams))
	}
	expectedRGB := make([]byte, 0, len(want)*3)
	for _, pixel := range want {
		expectedRGB = append(expectedRGB, pixel.R, pixel.G, pixel.B)
	}
	if !bytes.Equal(rgbStreams[0], expectedRGB) {
		t.Fatalf("PDF RGB samples = %v; want %v", rgbStreams[0], expectedRGB)
	}
}


// TestRenderEPSChunkyColorImage12BitProcedurePartialRowEOFAcrossBackends
// verifies chunky RGB colorimage preserves its complete first scanline when
// a procedure source ends after a fragment of the second scanline.
func TestRenderEPSChunkyColorImage12BitProcedurePartialRowEOFAcrossBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 1 2
/chunks [ <12> <3a> <bc> <ff> <f0> <45> <67> <> ] def
/chunkIndex 0 def
1 2 12 [1 0 0 -1 0 2]
{ chunks chunkIndex get /chunkIndex chunkIndex 1 add def } false 3 colorimage
%%EOF
`)
	want := []color.RGBA{{R: 18, G: 171, B: 255, A: 255}, {A: 0}}
	assertPixels := func(backend string, img image.Image) {
		t.Helper()
		if got := img.Bounds().Size(); got != (image.Point{X: 1, Y: 2}) {
			t.Fatalf("%s dimensions = %v; want 1x2", backend, got)
		}
		for y, expected := range want {
			if got := color.RGBAModel.Convert(img.At(0, y)).(color.RGBA); got != expected {
				t.Errorf("%s pixel (0,%d) = %+v; want %+v", backend, y, got, expected)
			}
		}
	}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG partial 12-bit chunky RGB: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode partial 12-bit chunky RGB PNG: %v", err)
	}
	assertPixels("PNG", pngImage)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG partial 12-bit chunky RGB: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode partial 12-bit chunky RGB JPEG: %v", err)
	}
	if got := jpegImage.Bounds().Size(); got != (image.Point{X: 1, Y: 2}) {
		t.Fatalf("JPEG dimensions = %v; want 1x2", got)
	}
	var redTotal, greenTotal, blueTotal int
	for y := jpegImage.Bounds().Min.Y; y < jpegImage.Bounds().Max.Y; y++ {
		pixel := color.RGBAModel.Convert(jpegImage.At(0, y)).(color.RGBA)
		redTotal += int(pixel.R)
		greenTotal += int(pixel.G)
		blueTotal += int(pixel.B)
	}
	// The 1x2 JPEG is smaller than a chroma-subsampling block; allow
	// bounded channel drift while still detecting missing or misaligned rows.
	if absInt(redTotal/2-137) > 35 || absInt(greenTotal/2-213) > 35 || absInt(blueTotal/2-255) > 35 {
		t.Fatalf("JPEG channel averages = %d,%d,%d; want approximately 137,213,255", redTotal/2, greenTotal/2, blueTotal/2)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG partial 12-bit chunky RGB: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode partial 12-bit chunky RGB SVG: %v", err)
	}
	if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, "data:image/png;base64,") {
		t.Fatalf("SVG images = %d; want one embedded PNG", len(svgDocument.Images))
	}
	embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, "data:image/png;base64,"))
	if err != nil {
		t.Fatalf("decode chunky RGB SVG data URI: %v", err)
	}
	embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode embedded chunky RGB PNG: %v", err)
	}
	assertPixels("SVG", embeddedPNG)

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF partial 12-bit chunky RGB: %v", err)
	}
	pdfBytes := pdfOutput.Bytes()
	if !bytes.HasPrefix(pdfBytes, []byte("%PDF-")) {
		t.Fatal("PDF has invalid header")
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfBytes, "/DeviceRGB")
	opaqueRGB := []byte{18, 171, 255}
	if len(rgbStreams) != 1 || (!bytes.Equal(rgbStreams[0], opaqueRGB) && !bytes.Equal(rgbStreams[0], []byte{18, 171, 255, 0, 0, 0})) {
		t.Fatalf("PDF RGB samples = %v; want the complete opaque RGB pixel and optional zeroed transparent pixel", rgbStreams)
	}
	maskSamples := decodePDFSoftMaskSamples(t, pdfBytes)
	if len(maskSamples) != 2 {
		t.Fatalf("PDF soft-mask length = %d; want 2", len(maskSamples))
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
	if opaque != 1 || transparent != 1 {
		t.Fatalf("PDF soft-mask opaque/transparent counts = %d/%d; want 1/1", opaque, transparent)
	}
}


// TestRenderEPSPlanarColorImage12BitUnequalProcedureEOFAcrossBackends verifies
// that planar RGB decoding retains only scanlines complete in every plane,
// even when each procedure reaches EOF at a different byte boundary.
func TestRenderEPSPlanarColorImage12BitUnequalProcedureEOFAcrossBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 2 2
/rChunks [ <12> <3456> <aa> <> ] def /rIndex 0 def
/gChunks [ <789a> <bc> <bb> <cc> <> ] def /gIndex 0 def
/bChunks [ <de> <f012> <dd> <> ] def /bIndex 0 def
2 2 12 [1 0 0 -1 0 2]
{ rChunks rIndex get /rIndex rIndex 1 add def }
{ gChunks gIndex get /gIndex gIndex 1 add def }
{ bChunks bIndex get /bIndex bIndex 1 add def }
true 3 colorimage
%%EOF
`)
	scale := func(sample int) uint8 { return uint8((sample*255 + 2047) / 4095) }
	want := []color.RGBA{
		{R: scale(0x123), G: scale(0x789), B: scale(0xdef), A: 255},
		{R: scale(0x456), G: scale(0xabc), B: scale(0x012), A: 255},
		{A: 0},
		{A: 0},
	}
	assertPixels := func(backend string, img image.Image) {
		t.Helper()
		if got := img.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) {
			t.Fatalf("%s dimensions = %v; want 2x2", backend, got)
		}
		for y := 0; y < 2; y++ {
			for x := 0; x < 2; x++ {
				expected := want[y*2+x]
				if got := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA); got != expected {
					t.Errorf("%s pixel (%d,%d) = %+v; want %+v", backend, x, y, got, expected)
				}
			}
		}
	}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG planar 12-bit EOF: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode planar 12-bit PNG: %v", err)
	}
	assertPixels("PNG", pngImage)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG planar 12-bit EOF: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode planar 12-bit JPEG: %v", err)
	}
	if got := jpegImage.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) {
		t.Fatalf("JPEG dimensions = %v; want 2x2", got)
	}
	var redTotal, greenTotal, blueTotal int
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			pixel := color.RGBAModel.Convert(jpegImage.At(x, y)).(color.RGBA)
			redTotal += int(pixel.R)
			greenTotal += int(pixel.G)
			blueTotal += int(pixel.B)
		}
	}
	var expectedRed, expectedGreen, expectedBlue int
	for _, pixel := range want {
		if pixel.A == 0 {
			expectedRed += 255
			expectedGreen += 255
			expectedBlue += 255
			continue
		}
		expectedRed += int(pixel.R)
		expectedGreen += int(pixel.G)
		expectedBlue += int(pixel.B)
	}
	if absInt(redTotal/4-expectedRed/4) > 55 || absInt(greenTotal/4-expectedGreen/4) > 55 || absInt(blueTotal/4-expectedBlue/4) > 55 {
		t.Fatalf("JPEG composite averages = %d,%d,%d; want approximately %d,%d,%d",
			redTotal/4, greenTotal/4, blueTotal/4, expectedRed/4, expectedGreen/4, expectedBlue/4)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG planar 12-bit EOF: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode planar 12-bit SVG: %v", err)
	}
	if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, "data:image/png;base64,") {
		t.Fatalf("SVG images = %d; want one embedded PNG", len(svgDocument.Images))
	}
	embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, "data:image/png;base64,"))
	if err != nil {
		t.Fatalf("decode planar RGB SVG data URI: %v", err)
	}
	embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode embedded planar RGB PNG: %v", err)
	}
	assertPixels("SVG", embeddedPNG)

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF planar 12-bit EOF: %v", err)
	}
	pdfBytes := pdfOutput.Bytes()
	rgbStreams := decodePDFFlateImageStreams(t, pdfBytes, "/DeviceRGB")
	expectedRGB := []byte{want[0].R, want[0].G, want[0].B, want[1].R, want[1].G, want[1].B}
	if len(rgbStreams) != 1 || (!bytes.Equal(rgbStreams[0], expectedRGB) && !bytes.Equal(rgbStreams[0], append(append([]byte{}, expectedRGB...), 0, 0, 0, 0, 0, 0))) {
		t.Fatalf("PDF RGB samples = %v; want complete first row (and optional transparent row)", rgbStreams)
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
	t.Run("no-common-complete-row", testRenderEPSPlanarColorImage12BitNoCommonCompleteRowAcrossBackends)
	t.Run("plane-ends-at-scanline-boundary", testRenderEPSPlanarColorImage12BitPlaneEndsAtScanlineBoundary)
	t.Run("one-plane-empty-from-start", testRenderEPSPlanarColorImage12BitOnePlaneEmptyFromStartAcrossBackends)
	t.Run("mixed-string-and-procedure-sources", testRenderEPSPlanarColorImage12BitMixedStringProcedureSourcesAcrossBackends)
	t.Run("middle-string-and-procedure-sources", testRenderEPSPlanarColorImage12BitMiddleStringProcedureSourcesAcrossBackends)
	t.Run("last-string-and-procedure-sources", testRenderEPSPlanarColorImage12BitLastStringProcedureSourcesAcrossBackends)
	t.Run("short-string-plane-rejected", testRenderEPSPlanarColorImage12BitShortStringPlaneAcrossBackends)

}

// TestRenderEPSPlanarColorImage12BitNoCommonCompleteRowAcrossBackends verifies
// that a plane ending before the first complete scanline prevents partial
// per-plane data from being exposed as a partially assembled RGB row.
func testRenderEPSPlanarColorImage12BitNoCommonCompleteRowAcrossBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 2 1
/rChunks [ <123456> <> ] def /rIndex 0 def
/gChunks [ <789a> <> ] def /gIndex 0 def
/bChunks [ <de> <> ] def /bIndex 0 def
2 1 12 [1 0 0 -1 0 1]
{ rChunks rIndex get /rIndex rIndex 1 add def }
{ gChunks gIndex get /gIndex gIndex 1 add def }
{ bChunks bIndex get /bIndex bIndex 1 add def }
true 3 colorimage
%%EOF
`)
	assertTransparent := func(backend string, img image.Image) {
		t.Helper()
		if got := img.Bounds().Size(); got != (image.Point{X: 2, Y: 1}) {
			t.Fatalf("%s dimensions = %v; want 2x1", backend, got)
		}
		for x := 0; x < 2; x++ {
			if got := color.RGBAModel.Convert(img.At(x, 0)).(color.RGBA); got.A != 0 {
				t.Errorf("%s pixel (%d,0) = %+v; want transparent", backend, x, got)
			}
		}
	}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG planar 12-bit without a common complete row: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode planar 12-bit no-complete-row PNG: %v", err)
	}
	assertTransparent("PNG", pngImage)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG planar 12-bit without a common complete row: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode planar 12-bit no-complete-row JPEG: %v", err)
	}
	if got := color.RGBAModel.Convert(jpegImage.At(0, 0)).(color.RGBA); got.R < 245 || got.G < 245 || got.B < 245 {
		t.Fatalf("JPEG composited pixel = %+v; want white background", got)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG planar 12-bit without a common complete row: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode planar 12-bit no-complete-row SVG: %v", err)
	}
	if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, "data:image/png;base64,") {
		t.Fatalf("SVG images = %d; want one embedded PNG", len(svgDocument.Images))
	}
	embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, "data:image/png;base64,"))
	if err != nil {
		t.Fatalf("decode planar no-complete-row SVG data URI: %v", err)
	}
	embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode embedded planar no-complete-row PNG: %v", err)
	}
	assertTransparent("SVG", embeddedPNG)

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF planar 12-bit without a common complete row: %v", err)
	}
	pdfBytes := pdfOutput.Bytes()
	rgbStreams := decodePDFFlateImageStreams(t, pdfBytes, "/DeviceRGB")
	if len(rgbStreams) != 1 || !bytes.Equal(rgbStreams[0], []byte{0, 0, 0, 0, 0, 0}) {
		t.Fatalf("PDF RGB samples = %v; want two zeroed RGB pixels", rgbStreams)
	}
	maskSamples := decodePDFSoftMaskSamples(t, pdfBytes)
	if len(maskSamples) != 2 {
		t.Fatalf("PDF soft-mask length = %d; want 2", len(maskSamples))
	}
	for _, alpha := range maskSamples {
		if alpha != 0 {
			t.Fatalf("PDF soft-mask alpha = %d; want transparent", alpha)
		}
	}
}

// testRenderEPSPlanarColorImage12BitPlaneEndsAtScanlineBoundary verifies that
// a plane ending exactly after one complete row limits all planes to that row,
// even when the other planes return partial bytes for the next row.
func testRenderEPSPlanarColorImage12BitPlaneEndsAtScanlineBoundary(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 2 2
/rChunks [ <123456> <> ] def /rIndex 0 def
/gChunks [ <789abc> <bb> <> ] def /gIndex 0 def
/bChunks [ <def012> <dd> <ee> <> ] def /bIndex 0 def
2 2 12 [1 0 0 -1 0 2]
{ rChunks rIndex get /rIndex rIndex 1 add def }
{ gChunks gIndex get /gIndex gIndex 1 add def }
{ bChunks bIndex get /bIndex bIndex 1 add def }
true 3 colorimage
%%EOF
`)
	scale := func(sample int) uint8 { return uint8((sample*255 + 2047) / 4095) }
	want := []color.RGBA{
		{R: scale(0x123), G: scale(0x789), B: scale(0xdef), A: 255},
		{R: scale(0x456), G: scale(0xabc), B: scale(0x012), A: 255},
		{A: 0},
		{A: 0},
	}
	assertPixels := func(backend string, img image.Image) {
		t.Helper()
		if got := img.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) {
			t.Fatalf("%s dimensions = %v; want 2x2", backend, got)
		}
		for y := 0; y < 2; y++ {
			for x := 0; x < 2; x++ {
				if got, expected := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA), want[y*2+x]; got != expected {
					t.Errorf("%s pixel (%d,%d) = %+v; want %+v", backend, x, y, got, expected)
				}
			}
		}
	}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG planar exact-row EOF: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode planar exact-row EOF PNG: %v", err)
	}
	assertPixels("PNG", pngImage)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG planar exact-row EOF: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode planar exact-row EOF JPEG: %v", err)
	}
	if got := jpegImage.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) {
		t.Fatalf("JPEG dimensions = %v; want 2x2", got)
	}
	var redTotal, greenTotal, blueTotal int
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			pixel := color.RGBAModel.Convert(jpegImage.At(x, y)).(color.RGBA)
			redTotal += int(pixel.R)
			greenTotal += int(pixel.G)
			blueTotal += int(pixel.B)
		}
	}
	var expectedRed, expectedGreen, expectedBlue int
	for _, pixel := range want {
		if pixel.A == 0 {
			expectedRed += 255
			expectedGreen += 255
			expectedBlue += 255
			continue
		}
		expectedRed += int(pixel.R)
		expectedGreen += int(pixel.G)
		expectedBlue += int(pixel.B)
	}
	if absInt(redTotal/4-expectedRed/4) > 55 || absInt(greenTotal/4-expectedGreen/4) > 55 || absInt(blueTotal/4-expectedBlue/4) > 55 {
		t.Fatalf("JPEG composite averages = %d,%d,%d; want approximately %d,%d,%d", redTotal/4, greenTotal/4, blueTotal/4, expectedRed/4, expectedGreen/4, expectedBlue/4)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG planar exact-row EOF: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode planar exact-row EOF SVG: %v", err)
	}
	if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, "data:image/png;base64,") {
		t.Fatalf("SVG images = %d; want one embedded PNG", len(svgDocument.Images))
	}
	embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, "data:image/png;base64,"))
	if err != nil {
		t.Fatalf("decode planar exact-row SVG data URI: %v", err)
	}
	embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode embedded planar exact-row PNG: %v", err)
	}
	assertPixels("SVG", embeddedPNG)

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF planar exact-row EOF: %v", err)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	expectedRGB := []byte{want[0].R, want[0].G, want[0].B, want[1].R, want[1].G, want[1].B}
	if len(rgbStreams) != 1 || (!bytes.Equal(rgbStreams[0], expectedRGB) && !bytes.Equal(rgbStreams[0], append(append([]byte{}, expectedRGB...), 0, 0, 0, 0, 0, 0))) {
		t.Fatalf("PDF RGB samples = %v; want complete first row and optional zeroed transparent row", rgbStreams)
	}
	maskSamples := decodePDFSoftMaskSamples(t, pdfOutput.Bytes())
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

// testRenderEPSPlanarColorImage12BitOnePlaneEmptyFromStartAcrossBackends verifies
// that an immediately empty component prevents otherwise complete planes from
// producing visible RGB pixels.
func testRenderEPSPlanarColorImage12BitOnePlaneEmptyFromStartAcrossBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 2 1
/rChunks [ <123456> <> ] def /rIndex 0 def
/gChunks [ <> ] def /gIndex 0 def
/bChunks [ <def012> <> ] def /bIndex 0 def
2 1 12 [1 0 0 -1 0 1]
{ rChunks rIndex get /rIndex rIndex 1 add def }
{ gChunks gIndex get /gIndex gIndex 1 add def }
{ bChunks bIndex get /bIndex bIndex 1 add def }
true 3 colorimage
%%EOF
`)
	assertTransparent := func(backend string, img image.Image) {
		t.Helper()
		if got := img.Bounds().Size(); got != (image.Point{X: 2, Y: 1}) {
			t.Fatalf("%s dimensions = %v; want 2x1", backend, got)
		}
		for x := 0; x < 2; x++ {
			if got := color.RGBAModel.Convert(img.At(x, 0)).(color.RGBA); got.A != 0 {
				t.Errorf("%s pixel (%d,0) = %+v; want transparent", backend, x, got)
			}
		}
	}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG planar empty component: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode planar empty-component PNG: %v", err)
	}
	assertTransparent("PNG", pngImage)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG planar empty component: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode planar empty-component JPEG: %v", err)
	}
	if got := color.RGBAModel.Convert(jpegImage.At(0, 0)).(color.RGBA); got.R < 245 || got.G < 245 || got.B < 245 {
		t.Fatalf("JPEG composited pixel = %+v; want white background", got)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG planar empty component: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode planar empty-component SVG: %v", err)
	}
	if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, "data:image/png;base64,") {
		t.Fatalf("SVG images = %d; want one embedded PNG", len(svgDocument.Images))
	}
	embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, "data:image/png;base64,"))
	if err != nil {
		t.Fatalf("decode planar empty-component SVG data URI: %v", err)
	}
	embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode embedded planar empty-component PNG: %v", err)
	}
	assertTransparent("SVG", embeddedPNG)

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF planar empty component: %v", err)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(rgbStreams) != 1 || !bytes.Equal(rgbStreams[0], []byte{0, 0, 0, 0, 0, 0}) {
		t.Fatalf("PDF RGB samples = %v; want two zeroed RGB pixels", rgbStreams)
	}
	maskSamples := decodePDFSoftMaskSamples(t, pdfOutput.Bytes())
	if len(maskSamples) != 2 {
		t.Fatalf("PDF soft-mask length = %d; want 2", len(maskSamples))
	}
	for _, alpha := range maskSamples {
		if alpha != 0 {
			t.Fatalf("PDF soft-mask alpha = %d; want transparent", alpha)
		}
	}
}

// testRenderEPSPlanarColorImage12BitMixedStringProcedureSourcesAcrossBackends
// verifies common-row truncation when one plane is a complete string and the
// other planes are procedure sources with different chunk boundaries.
func testRenderEPSPlanarColorImage12BitMixedStringProcedureSourcesAcrossBackends(t *testing.T) {
 source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 2 2
/gChunks [ <789abc> <de> <> ] def /gIndex 0 def
/bChunks [ <def012> <> ] def /bIndex 0 def
2 2 12 [1 0 0 -1 0 2] <123456789abc>
{ gChunks gIndex get /gIndex gIndex 1 add def }
{ bChunks bIndex get /bIndex bIndex 1 add def }
true 3 colorimage
%%EOF
 `)
 scale := func(sample int) uint8 { return uint8((sample*255 + 2047) / 4095) }
 want := []color.RGBA{
  {R: scale(0x123), G: scale(0x789), B: scale(0xdef), A: 255},
  {R: scale(0x456), G: scale(0xabc), B: scale(0x012), A: 255},
  {A: 0}, {A: 0},
 }
 assertPixels := func(backend string, img image.Image) {
  t.Helper()
  if got := img.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) { t.Fatalf("%s dimensions = %v; want 2x2", backend, got) }
  for y := 0; y < 2; y++ { for x := 0; x < 2; x++ {
   if got, expected := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA), want[y*2+x]; got != expected { t.Errorf("%s pixel (%d,%d) = %+v; want %+v", backend, x, y, got, expected) }
  } }
 }
 var pngOutput bytes.Buffer
 if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil { t.Fatalf("RenderPNG mixed planar sources: %v", err) }
 pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes())); if err != nil { t.Fatalf("decode mixed planar PNG: %v", err) }; assertPixels("PNG", pngImage)
 var jpegOutput bytes.Buffer
 if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil { t.Fatalf("RenderJPEG mixed planar sources: %v", err) }
 jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes())); if err != nil { t.Fatalf("decode mixed planar JPEG: %v", err) }
 if got := jpegImage.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) { t.Fatalf("JPEG dimensions = %v; want 2x2", got) }
 var redTotal, greenTotal, blueTotal int
 for y := 0; y < 2; y++ { for x := 0; x < 2; x++ { pixel := color.RGBAModel.Convert(jpegImage.At(x, y)).(color.RGBA); redTotal += int(pixel.R); greenTotal += int(pixel.G); blueTotal += int(pixel.B) } }
 var expectedRed, expectedGreen, expectedBlue int
 for _, pixel := range want { if pixel.A == 0 { expectedRed += 255; expectedGreen += 255; expectedBlue += 255 } else { expectedRed += int(pixel.R); expectedGreen += int(pixel.G); expectedBlue += int(pixel.B) } }
 if absInt(redTotal/4-expectedRed/4) > 55 || absInt(greenTotal/4-expectedGreen/4) > 55 || absInt(blueTotal/4-expectedBlue/4) > 55 { t.Fatalf("JPEG averages = %d,%d,%d; want approximately %d,%d,%d", redTotal/4, greenTotal/4, blueTotal/4, expectedRed/4, expectedGreen/4, expectedBlue/4) }
 var svgOutput bytes.Buffer
 if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil { t.Fatalf("RenderSVG mixed planar sources: %v", err) }
 var svgDocument svgTestImageDocument
 if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil { t.Fatalf("decode mixed planar SVG: %v", err) }
 if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, "data:image/png;base64,") { t.Fatalf("SVG images = %d; want one embedded PNG", len(svgDocument.Images)) }
 embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, "data:image/png;base64,")); if err != nil { t.Fatalf("decode mixed planar SVG data URI: %v", err) }
 embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes)); if err != nil { t.Fatalf("decode embedded mixed planar PNG: %v", err) }; assertPixels("SVG", embeddedPNG)
 var pdfOutput bytes.Buffer
 if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil { t.Fatalf("RenderPDF mixed planar sources: %v", err) }
 rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
 expectedRGB := []byte{want[0].R, want[0].G, want[0].B, want[1].R, want[1].G, want[1].B}
 if len(rgbStreams) != 1 || (!bytes.Equal(rgbStreams[0], expectedRGB) && !bytes.Equal(rgbStreams[0], append(append([]byte{}, expectedRGB...), 0, 0, 0, 0, 0, 0))) { t.Fatalf("PDF RGB samples = %v; want first row plus optional transparent row", rgbStreams) }
 maskSamples := decodePDFSoftMaskSamples(t, pdfOutput.Bytes())
 if len(maskSamples) != 4 { t.Fatalf("PDF soft-mask length = %d; want 4", len(maskSamples)) }
 if maskSamples[0] != 255 || maskSamples[1] != 255 || maskSamples[2] != 0 || maskSamples[3] != 0 { t.Fatalf("PDF soft-mask samples = %v; want [255 255 0 0]", maskSamples) }
}

func testRenderEPSPlanarColorImage12BitShortStringPlaneAcrossBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 2 2
/gChunks [ <789a> <bcdef0> <12> <> ] def /gIndex 0 def
/bChunks [ <def012345678> <> ] def /bIndex 0 def
2 2 12 [1 0 0 -1 0 2] <123456aa>
{ gChunks gIndex get /gIndex gIndex 1 add def }
{ bChunks bIndex get /bIndex bIndex 1 add def }
true 3 colorimage
%%EOF
`)
	assertShortStringError := func(backend string, err error) {
		t.Helper()
		if err == nil {
			t.Errorf("%s accepted a string plane shorter than the packed image data", backend)
			return
		}
		if !strings.Contains(err.Error(), "colorimage component string is shorter than its packed image data") {
			t.Errorf("%s error = %v; want short component string error", backend, err)
		}
	}
	var pngOutput bytes.Buffer
	_, err := RenderPNG(source, &pngOutput, Options{})
	assertShortStringError("PNG", err)
	var jpegOutput bytes.Buffer
	_, err = RenderJPEG(source, &jpegOutput, 100, color.White, Options{})
	assertShortStringError("JPEG", err)
	var svgOutput bytes.Buffer
	_, err = RenderSVG(source, &svgOutput, Options{})
	assertShortStringError("SVG", err)
	var pdfOutput bytes.Buffer
	_, err = RenderPDF(source, &pdfOutput, Options{})
	assertShortStringError("PDF", err)
}

func testRenderEPSPlanarColorImage12BitMiddleStringProcedureSourcesAcrossBackends(t *testing.T) {
 source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 2 2
/rChunks [ <123456> <789abc> <> ] def /rIndex 0 def
/bChunks [ <de> <f012345678> <> ] def /bIndex 0 def
2 2 12 [1 0 0 -1 0 2] { rChunks rIndex get /rIndex rIndex 1 add def } <789abc012def> { bChunks bIndex get /bIndex bIndex 1 add def } true 3 colorimage
%%EOF
 `)
 scale := func(sample int) uint8 { return uint8((sample*255 + 2047) / 4095) }
 want := []color.RGBA{
  {R: scale(0x123), G: scale(0x789), B: scale(0xdef), A: 255},
  {R: scale(0x456), G: scale(0xabc), B: scale(0x012), A: 255},
  {R: scale(0x789), G: scale(0x012), B: scale(0x345), A: 255},
  {R: scale(0xabc), G: scale(0xdef), B: scale(0x678), A: 255},
 }
 assertPixels := func(backend string, img image.Image) {
  t.Helper()
  if got := img.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) { t.Fatalf("%s dimensions = %v; want 2x2", backend, got) }
  for y := 0; y < 2; y++ { for x := 0; x < 2; x++ {
   if got, expected := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA), want[y*2+x]; got != expected { t.Errorf("%s pixel (%d,%d) = %+v; want %+v", backend, x, y, got, expected) }
  } }
 }
 var pngOutput bytes.Buffer
 if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil { t.Fatalf("RenderPNG middle-string planar sources: %v", err) }
 pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes())); if err != nil { t.Fatalf("decode middle-string planar PNG: %v", err) }; assertPixels("PNG", pngImage)
 var jpegOutput bytes.Buffer
 if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil { t.Fatalf("RenderJPEG middle-string planar sources: %v", err) }
 jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes())); if err != nil { t.Fatalf("decode middle-string planar JPEG: %v", err) }
 if got := jpegImage.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) { t.Fatalf("JPEG dimensions = %v; want 2x2", got) }
 var redTotal, greenTotal, blueTotal int
 for y := 0; y < 2; y++ { for x := 0; x < 2; x++ { pixel := color.RGBAModel.Convert(jpegImage.At(x, y)).(color.RGBA); redTotal += int(pixel.R); greenTotal += int(pixel.G); blueTotal += int(pixel.B) } }
 var expectedRed, expectedGreen, expectedBlue int
 for _, pixel := range want { if pixel.A == 0 { expectedRed += 255; expectedGreen += 255; expectedBlue += 255 } else { expectedRed += int(pixel.R); expectedGreen += int(pixel.G); expectedBlue += int(pixel.B) } }
 if absInt(redTotal/4-expectedRed/4) > 55 || absInt(greenTotal/4-expectedGreen/4) > 55 || absInt(blueTotal/4-expectedBlue/4) > 55 { t.Fatalf("JPEG averages = %d,%d,%d; want approximately %d,%d,%d", redTotal/4, greenTotal/4, blueTotal/4, expectedRed/4, expectedGreen/4, expectedBlue/4) }
 var svgOutput bytes.Buffer
 if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil { t.Fatalf("RenderSVG middle-string planar sources: %v", err) }
 var svgDocument svgTestImageDocument
 if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil { t.Fatalf("decode middle-string planar SVG: %v", err) }
 if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, "data:image/png;base64,") { t.Fatalf("SVG images = %d; want one embedded PNG", len(svgDocument.Images)) }
 embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, "data:image/png;base64,")); if err != nil { t.Fatalf("decode middle-string planar SVG data URI: %v", err) }
 embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes)); if err != nil { t.Fatalf("decode embedded middle-string planar PNG: %v", err) }; assertPixels("SVG", embeddedPNG)
 var pdfOutput bytes.Buffer
 if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil { t.Fatalf("RenderPDF middle-string planar sources: %v", err) }
 rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
 expectedRGB := make([]byte, 0, len(want)*3)
 for _, pixel := range want { expectedRGB = append(expectedRGB, pixel.R, pixel.G, pixel.B) }
 if len(rgbStreams) != 1 || !bytes.Equal(rgbStreams[0], expectedRGB) { t.Fatalf("PDF RGB samples = %v; want %v", rgbStreams, expectedRGB) }
 if bytes.Contains(pdfOutput.Bytes(), []byte("/SMask")) { t.Fatal("PDF unexpectedly contains a soft mask for a fully opaque image") }
}

func testRenderEPSPlanarColorImage12BitLastStringProcedureSourcesAcrossBackends(t *testing.T) {
 source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 2 2
/rChunks [ <123456> <789abc> <> ] def /rIndex 0 def
/gChunks [ <789abc> <012def> <> ] def /gIndex 0 def
2 2 12 [1 0 0 -1 0 2] { rChunks rIndex get /rIndex rIndex 1 add def } { gChunks gIndex get /gIndex gIndex 1 add def } <def012345678> true 3 colorimage
%%EOF
 `)
 scale := func(sample int) uint8 { return uint8((sample*255 + 2047) / 4095) }
 want := []color.RGBA{
  {R: scale(0x123), G: scale(0x789), B: scale(0xdef), A: 255},
  {R: scale(0x456), G: scale(0xabc), B: scale(0x012), A: 255},
  {R: scale(0x789), G: scale(0x012), B: scale(0x345), A: 255},
  {R: scale(0xabc), G: scale(0xdef), B: scale(0x678), A: 255},
 }
 assertPixels := func(backend string, img image.Image) {
  t.Helper()
  if got := img.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) { t.Fatalf("%s dimensions = %v; want 2x2", backend, got) }
  for y := 0; y < 2; y++ { for x := 0; x < 2; x++ {
   if got, expected := color.RGBAModel.Convert(img.At(x, y)).(color.RGBA), want[y*2+x]; got != expected { t.Errorf("%s pixel (%d,%d) = %+v; want %+v", backend, x, y, got, expected) }
  } }
 }
 var pngOutput bytes.Buffer
 if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil { t.Fatalf("RenderPNG last-string planar sources: %v", err) }
 pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes())); if err != nil { t.Fatalf("decode last-string planar PNG: %v", err) }; assertPixels("PNG", pngImage)
 var jpegOutput bytes.Buffer
 if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil { t.Fatalf("RenderJPEG last-string planar sources: %v", err) }
 jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes())); if err != nil { t.Fatalf("decode last-string planar JPEG: %v", err) }
 if got := jpegImage.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) { t.Fatalf("JPEG dimensions = %v; want 2x2", got) }
 var redTotal, greenTotal, blueTotal int
 for y := 0; y < 2; y++ { for x := 0; x < 2; x++ { pixel := color.RGBAModel.Convert(jpegImage.At(x, y)).(color.RGBA); redTotal += int(pixel.R); greenTotal += int(pixel.G); blueTotal += int(pixel.B) } }
 var expectedRed, expectedGreen, expectedBlue int
 for _, pixel := range want { if pixel.A == 0 { expectedRed += 255; expectedGreen += 255; expectedBlue += 255 } else { expectedRed += int(pixel.R); expectedGreen += int(pixel.G); expectedBlue += int(pixel.B) } }
 if absInt(redTotal/4-expectedRed/4) > 55 || absInt(greenTotal/4-expectedGreen/4) > 55 || absInt(blueTotal/4-expectedBlue/4) > 55 { t.Fatalf("JPEG averages = %d,%d,%d; want approximately %d,%d,%d", redTotal/4, greenTotal/4, blueTotal/4, expectedRed/4, expectedGreen/4, expectedBlue/4) }
 var svgOutput bytes.Buffer
 if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil { t.Fatalf("RenderSVG last-string planar sources: %v", err) }
 var svgDocument svgTestImageDocument
 if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil { t.Fatalf("decode last-string planar SVG: %v", err) }
 if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, "data:image/png;base64,") { t.Fatalf("SVG images = %d; want one embedded PNG", len(svgDocument.Images)) }
 embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, "data:image/png;base64,")); if err != nil { t.Fatalf("decode last-string planar SVG data URI: %v", err) }
 embeddedPNG, err := png.Decode(bytes.NewReader(embeddedBytes)); if err != nil { t.Fatalf("decode embedded last-string planar PNG: %v", err) }; assertPixels("SVG", embeddedPNG)
 var pdfOutput bytes.Buffer
 if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil { t.Fatalf("RenderPDF last-string planar sources: %v", err) }
 rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
 expectedRGB := make([]byte, 0, len(want)*3)
 for _, pixel := range want { expectedRGB = append(expectedRGB, pixel.R, pixel.G, pixel.B) }
 if len(rgbStreams) != 1 || !bytes.Equal(rgbStreams[0], expectedRGB) { t.Fatalf("PDF RGB samples = %v; want %v", rgbStreams, expectedRGB) }
 if bytes.Contains(pdfOutput.Bytes(), []byte("/SMask")) { t.Fatal("PDF unexpectedly contains a soft mask for a fully opaque image") }
}


// TestRenderEPSImageType1MultipleDataSourcesAcrossBackends verifies the
// ImageType 1 /MultipleDataSources form with independently byte-aligned
// 12-bit DeviceRGB planes and a procedure-backed middle component.
func TestRenderEPSImageType1MultipleDataSourcesAcrossBackends(t *testing.T) {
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
	}
	for i := range want { want[i].A = 255 }

	chunks := make([]string, len(planes[1]))
	for i, value := range planes[1] { chunks[i] = fmt.Sprintf("<%02x>", value) }
	definitions := fmt.Sprintf("/greenChunks [ %s ] def /greenIndex 0 def", strings.Join(chunks, " "))
	procedure := "{ greenChunks greenIndex get /greenIndex greenIndex 1 add def }"
	source := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
%s
12 dict dup /ImageType 1 put dup /Width %d put dup /Height %d put
dup /BitsPerComponent %d put dup /ImageMatrix [1 0 0 -1 0 %d] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources true put
dup /DataSource [ <%x> %s <%x> ] put image
%%%%EOF
`, width, height, definitions, width, height, bits, height, planes[0], procedure, planes[2]))

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil { t.Fatalf("RenderPNG: %v", err) }
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil { t.Fatalf("decode PNG: %v", err) }
	assertPlanarRenderPixels(t, "PNG", pngImage, width, height, want)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil { t.Fatalf("RenderJPEG: %v", err) }
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil { t.Fatalf("decode JPEG: %v", err) }
	if got := jpegImage.Bounds().Size(); got.X != width || got.Y != height { t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height) }
	var actualRGB, expectedRGB [3]int
	for index, expected := range want {
		x, y := index%width, index/width
		actual := color.RGBAModel.Convert(jpegImage.At(x, y)).(color.RGBA)
		actualRGB[0] += int(actual.R); actualRGB[1] += int(actual.G); actualRGB[2] += int(actual.B)
		expectedRGB[0] += int(expected.R); expectedRGB[1] += int(expected.G); expectedRGB[2] += int(expected.B)
	}
	for channel := range actualRGB {
		if delta := absInt(actualRGB[channel]/len(want) - expectedRGB[channel]/len(want)); delta > 55 {
			t.Fatalf("JPEG channel %d average = %d; want approximately %d (delta %d)", channel, actualRGB[channel]/len(want), expectedRGB[channel]/len(want), delta)
		}
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil { t.Fatalf("RenderSVG: %v", err) }
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil { t.Fatalf("decode SVG: %v", err) }
	if len(svgDocument.Images) != 1 { t.Fatalf("SVG image count = %d; want 1", len(svgDocument.Images)) }
	const dataPrefix = "data:image/png;base64,"
	if !strings.HasPrefix(svgDocument.Images[0].Href, dataPrefix) { t.Fatalf("SVG image href = %q; want embedded PNG data URI", svgDocument.Images[0].Href) }
	embedded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, dataPrefix))
	if err != nil { t.Fatalf("decode SVG data URI: %v", err) }
	embeddedPNG, err := png.Decode(bytes.NewReader(embedded))
	if err != nil { t.Fatalf("decode SVG embedded PNG: %v", err) }
	assertPlanarRenderPixels(t, "SVG", embeddedPNG, width, height, want)

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil { t.Fatalf("RenderPDF: %v", err) }
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(rgbStreams) != 1 { t.Fatalf("PDF RGB image stream count = %d; want 1", len(rgbStreams)) }
	wantRGB := make([]byte, 0, len(want)*3)
	for _, pixel := range want { wantRGB = append(wantRGB, pixel.R, pixel.G, pixel.B) }
	if !bytes.Equal(rgbStreams[0], wantRGB) { t.Fatalf("PDF RGB samples = %v; want %v", rgbStreams[0], wantRGB) }
}


// TestRenderEPSImageType1MultipleDataSources12BitPartialRowEOFAcrossBackends
// verifies that an incomplete 12-bit planar row is discarded consistently
// when one component procedure reaches EOF after a complete first row.
func TestRenderEPSImageType1MultipleDataSources12BitPartialRowEOFAcrossBackends(t *testing.T) {
	const width, height = 1, 2
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 1 2
/greenChunks [ <800f> <80> <> ] def /greenIndex 0 def
12 dict dup /ImageType 1 put dup /Width 1 put dup /Height 2 put
dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 -1 0 2] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources true put
dup /DataSource [ <fff08000>
  { greenChunks greenIndex get /greenIndex greenIndex 1 add def }
  <000f0000>
] put image
%%EOF
`)
	want := []color.RGBA{
		{R: 255, G: 128, B: 0, A: 255},
		{A: 0},
	}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	assertPlanarRenderPixels(t, "PNG", pngImage, width, height, want)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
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
	for index, expected := range want {
		x, y := index%width, index/width
		actual := color.RGBAModel.Convert(jpegImage.At(x, y)).(color.RGBA)
		actualRGB[0] += int(actual.R)
		actualRGB[1] += int(actual.G)
		actualRGB[2] += int(actual.B)
		if expected.A == 0 {
			expected = color.RGBA{R: 255, G: 255, B: 255, A: 255}
		}
		expectedRGB[0] += int(expected.R)
		expectedRGB[1] += int(expected.G)
		expectedRGB[2] += int(expected.B)
	}
	for channel := range actualRGB {
		if delta := absInt(actualRGB[channel]/len(want) - expectedRGB[channel]/len(want)); delta > 55 {
			t.Fatalf("JPEG channel %d average = %d; want approximately %d (delta %d)", channel, actualRGB[channel]/len(want), expectedRGB[channel]/len(want), delta)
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
	if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, "data:image/png;base64,") {
		t.Fatalf("SVG images = %d; want one embedded PNG", len(svgDocument.Images))
	}
	embedded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, "data:image/png;base64,"))
	if err != nil {
		t.Fatalf("decode SVG data URI: %v", err)
	}
	embeddedPNG, err := png.Decode(bytes.NewReader(embedded))
	if err != nil {
		t.Fatalf("decode embedded SVG PNG: %v", err)
	}
	assertPlanarRenderPixels(t, "SVG", embeddedPNG, width, height, want)

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(rgbStreams) != 1 || !bytes.Equal(rgbStreams[0], []byte{255, 128, 0, 0, 0, 0}) {
		t.Fatalf("PDF RGB samples = %v; want complete first row and zeroed transparent row", rgbStreams)
	}
	maskSamples := decodePDFSoftMaskSamples(t, pdfOutput.Bytes())
	if len(maskSamples) != 2 || !bytes.Equal(maskSamples, []byte{255, 0}) {
		t.Fatalf("PDF soft-mask samples = %v; want [255 0]", maskSamples)
	}
}


// TestRenderEPSImageType1MultipleDataSourcesProcedureEOFAcrossBackends verifies
// that a procedure-backed component ending after one complete planar row keeps
// only the common complete row and makes the remaining image area transparent.
func TestRenderEPSImageType1MultipleDataSourcesProcedureEOFAcrossBackends(t *testing.T) {
	const width, height = 2, 2
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 2 2
/greenChunks [ <323c> <> ] def /greenIndex 0 def
/blueChunks [ <4650> <> ] def /blueIndex 0 def
12 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put
dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 -1 0 2] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources true put
dup /DataSource [ <0a141e28>
  { greenChunks greenIndex get /greenIndex greenIndex 1 add def }
  { blueChunks blueIndex get /blueIndex blueIndex 1 add def }
] put image
%%EOF
`)
	want := []color.RGBA{
		{R: 10, G: 50, B: 70, A: 255},
		{R: 20, G: 60, B: 80, A: 255},
		{A: 0},
		{A: 0},
	}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	assertPlanarRenderPixels(t, "PNG", pngImage, width, height, want)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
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
	for index, expected := range want {
		x, y := index%width, index/width
		actual := color.RGBAModel.Convert(jpegImage.At(x, y)).(color.RGBA)
		actualRGB[0] += int(actual.R)
		actualRGB[1] += int(actual.G)
		actualRGB[2] += int(actual.B)
		if expected.A == 0 {
			expected = color.RGBA{R: 255, G: 255, B: 255, A: 255}
		}
		expectedRGB[0] += int(expected.R)
		expectedRGB[1] += int(expected.G)
		expectedRGB[2] += int(expected.B)
	}
	for channel := range actualRGB {
		if delta := absInt(actualRGB[channel]/len(want) - expectedRGB[channel]/len(want)); delta > 35 {
			t.Fatalf("JPEG channel %d average = %d; want approximately %d (delta %d)", channel, actualRGB[channel]/len(want), expectedRGB[channel]/len(want), delta)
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
	if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, "data:image/png;base64,") {
		t.Fatalf("SVG images = %d; want one embedded PNG", len(svgDocument.Images))
	}
	embedded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, "data:image/png;base64,"))
	if err != nil {
		t.Fatalf("decode SVG data URI: %v", err)
	}
	embeddedPNG, err := png.Decode(bytes.NewReader(embedded))
	if err != nil {
		t.Fatalf("decode embedded SVG PNG: %v", err)
	}
	assertPlanarRenderPixels(t, "SVG", embeddedPNG, width, height, want)

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(rgbStreams) != 1 || !bytes.Equal(rgbStreams[0], []byte{10, 50, 70, 20, 60, 80, 0, 0, 0, 0, 0, 0}) {
		t.Fatalf("PDF RGB samples = %v; want complete first row followed by transparent padding", rgbStreams)
	}
	maskSamples := decodePDFSoftMaskSamples(t, pdfOutput.Bytes())
	if len(maskSamples) != 4 || !bytes.Equal(maskSamples, []byte{255, 255, 0, 0}) {
		t.Fatalf("PDF soft-mask samples = %v; want [255 255 0 0]", maskSamples)
	}
}


// TestRenderEPSImageType1MultipleDataSources12BitProcedurePlaneEOFAcrossBackends
// verifies premature EOF when any one of the independently byte-aligned
// 12-bit RGB planes is procedure-backed.
func TestRenderEPSImageType1MultipleDataSources12BitProcedurePlaneEOFAcrossBackends(t *testing.T) {
	const width, height = 1, 2
	channels := []struct { name, chunks, data string }{
		{name: "red", chunks: "<ff> <f0> <80> <>", data: "fff08000"},
		{name: "green", chunks: "<80> <0f> <80> <>", data: "800f0000"},
		{name: "blue", chunks: "<00> <0f> <00> <>", data: "000f0000"},
	}
	for procedurePlane, channel := range channels {
		t.Run(channel.name, func(t *testing.T) {
			definitions := fmt.Sprintf("/chunks [ %s ] def /chunkIndex 0 def", channel.chunks)
			dataSources := make([]string, len(channels))
			for plane, component := range channels {
				if plane == procedurePlane {
					dataSources[plane] = "{ chunks chunkIndex get /chunkIndex chunkIndex 1 add def }"
				} else {
					dataSources[plane] = fmt.Sprintf("<%s>", component.data)
				}
			}
			ps := fmt.Sprintf("%%!PS-Adobe-3.0 EPSF-3.0\n%%%%BoundingBox: 0 0 1 2\n%s\n"+
				"12 dict dup /ImageType 1 put dup /Width 1 put dup /Height 2 put\n"+
				"dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 -1 0 2] put\n"+
				"dup /ColorSpace /DeviceRGB put dup /MultipleDataSources true put\n"+
				"dup /DataSource [ %s %s %s ] put image\n%%%%EOF\n",
				definitions, dataSources[0], dataSources[1], dataSources[2])
			source := []byte(ps)
			want := []color.RGBA{{R: 255, G: 128, B: 0, A: 255}, {A: 0}}

			var pngOutput bytes.Buffer
			if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil { t.Fatalf("RenderPNG: %v", err) }
			pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
			if err != nil { t.Fatalf("decode PNG: %v", err) }
			assertPlanarRenderPixels(t, "PNG", pngImage, width, height, want)

			var jpegOutput bytes.Buffer
			if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil { t.Fatalf("RenderJPEG: %v", err) }
			jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
			if err != nil { t.Fatalf("decode JPEG: %v", err) }
			if got := jpegImage.Bounds().Size(); got != (image.Point{X: width, Y: height}) { t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height) }
			var actualRGB, expectedRGB [3]int
			for index, expected := range want {
				actual := color.RGBAModel.Convert(jpegImage.At(0, index)).(color.RGBA)
				actualRGB[0] += int(actual.R); actualRGB[1] += int(actual.G); actualRGB[2] += int(actual.B)
				if expected.A == 0 { expected = color.RGBA{R: 255, G: 255, B: 255, A: 255} }
				expectedRGB[0] += int(expected.R); expectedRGB[1] += int(expected.G); expectedRGB[2] += int(expected.B)
			}
			for component := range actualRGB {
				if delta := absInt(actualRGB[component]/len(want) - expectedRGB[component]/len(want)); delta > 55 {
					t.Fatalf("JPEG channel %d average = %d; want approximately %d (delta %d)", component, actualRGB[component]/len(want), expectedRGB[component]/len(want), delta)
				}
			}

			var svgOutput bytes.Buffer
			if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil { t.Fatalf("RenderSVG: %v", err) }
			var svgDocument svgTestImageDocument
			if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil { t.Fatalf("decode SVG: %v", err) }
			if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, "data:image/png;base64,") { t.Fatalf("SVG images = %d; want one embedded PNG", len(svgDocument.Images)) }
			embedded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, "data:image/png;base64,"))
			if err != nil { t.Fatalf("decode SVG data URI: %v", err) }
			embeddedPNG, err := png.Decode(bytes.NewReader(embedded))
			if err != nil { t.Fatalf("decode embedded SVG PNG: %v", err) }
			assertPlanarRenderPixels(t, "SVG", embeddedPNG, width, height, want)

			var pdfOutput bytes.Buffer
			if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil { t.Fatalf("RenderPDF: %v", err) }
			rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
			if len(rgbStreams) != 1 || !bytes.Equal(rgbStreams[0], []byte{255, 128, 0, 0, 0, 0}) { t.Fatalf("PDF RGB samples = %v; want complete first row and zeroed transparent row", rgbStreams) }
			maskSamples := decodePDFSoftMaskSamples(t, pdfOutput.Bytes())
			if len(maskSamples) != 2 || !bytes.Equal(maskSamples, []byte{255, 0}) { t.Fatalf("PDF soft-mask samples = %v; want [255 0]", maskSamples) }
		})
	}
}

// TestRenderEPSImageType1MultipleDataSourcesEightBitPartialRowEOFAcrossBackends
// verifies that a mixed string/procedure planar image keeps only complete rows
// when its procedure-backed component reaches EOF partway through the final row.
func TestRenderEPSImageType1MultipleDataSourcesEightBitPartialRowEOFAcrossBackends(t *testing.T) {
	const width, height = 2, 2
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 2 2
/greenChunks [ <10> <2030> <> ] def /greenIndex 0 def
12 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put
dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 -1 0 2] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources true put
dup /DataSource [ <10203040>
  { greenChunks greenIndex get /greenIndex greenIndex 1 add def }
  <50607080>
] put image
%%EOF
`)
	want := []color.RGBA{
		{R: 0x10, G: 0x10, B: 0x50, A: 255},
		{R: 0x20, G: 0x20, B: 0x60, A: 255},
		{A: 0},
		{A: 0},
	}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	assertPlanarRenderPixels(t, "PNG", pngImage, width, height, want)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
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
	for index, expected := range want {
		x, y := index%width, index/width
		actual := color.RGBAModel.Convert(jpegImage.At(x, y)).(color.RGBA)
		actualRGB[0] += int(actual.R)
		actualRGB[1] += int(actual.G)
		actualRGB[2] += int(actual.B)
		if expected.A == 0 {
			expected = color.RGBA{R: 255, G: 255, B: 255, A: 255}
		}
		expectedRGB[0] += int(expected.R)
		expectedRGB[1] += int(expected.G)
		expectedRGB[2] += int(expected.B)
	}
	for channel := range actualRGB {
		if delta := absInt(actualRGB[channel]/len(want) - expectedRGB[channel]/len(want)); delta > 55 {
			t.Fatalf("JPEG channel %d average = %d; want approximately %d (delta %d)", channel, actualRGB[channel]/len(want), expectedRGB[channel]/len(want), delta)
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
	if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, "data:image/png;base64,") {
		t.Fatalf("SVG images = %d; want one embedded PNG", len(svgDocument.Images))
	}
	embedded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, "data:image/png;base64,"))
	if err != nil {
		t.Fatalf("decode SVG data URI: %v", err)
	}
	embeddedPNG, err := png.Decode(bytes.NewReader(embedded))
	if err != nil {
		t.Fatalf("decode SVG embedded PNG: %v", err)
	}
	assertPlanarRenderPixels(t, "SVG", embeddedPNG, width, height, want)

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	wantRGB := []byte{0x10, 0x10, 0x50, 0x20, 0x20, 0x60, 0, 0, 0, 0, 0, 0}
	if len(rgbStreams) != 1 || !bytes.Equal(rgbStreams[0], wantRGB) {
		t.Fatalf("PDF RGB samples = %v; want %v", rgbStreams, wantRGB)
	}
	maskSamples := decodePDFSoftMaskSamples(t, pdfOutput.Bytes())
	if !bytes.Equal(maskSamples, []byte{255, 255, 0, 0}) {
		t.Fatalf("PDF soft-mask samples = %v; want [255 255 0 0]", maskSamples)
	}
}

// TestRenderEPSImageType1MultipleDataSourcesEightBitPartialRowEOFEachComponentAcrossBackends
// covers every non-empty mixture of string and procedure-backed 8-bit DeviceRGB
// ImageType 1 planes when procedure sources end partway through the second row.
func TestRenderEPSImageType1MultipleDataSourcesEightBitPartialRowEOFEachComponentAcrossBackends(t *testing.T) {
	const width, height, bits = 3, 2, 8
	const rowBytes = width
	names := [3]string{"red", "green", "blue"}
	planes := [3][]byte{
		{0x10, 0x20, 0x30, 0x40, 0x50, 0x60},
		{0x11, 0x21, 0x31, 0x41, 0x51, 0x61},
		{0x12, 0x22, 0x32, 0x42, 0x52, 0x62},
	}
	want := []color.RGBA{
		{R: 0x10, G: 0x11, B: 0x12, A: 255},
		{R: 0x20, G: 0x21, B: 0x22, A: 255},
		{R: 0x30, G: 0x31, B: 0x32, A: 255},
		{}, {}, {},
	}

	for mask := 1; mask < 8; mask++ {
		t.Run(fmt.Sprintf("procedure-mask-%03b", mask), func(t *testing.T) {
			definitions := make([]string, 0, 3)
			sources := make([]string, 3)
			for channel, plane := range planes {
				if mask&(1<<channel) == 0 {
					sources[channel] = fmt.Sprintf("<%x>", plane)
					continue
				}
				partial := plane[:rowBytes+1]
				name := names[channel]
				definitions = append(definitions, fmt.Sprintf("/%sChunks [ <%x> <> ] def /%sIndex 0 def", name, partial, name))
				sources[channel] = fmt.Sprintf("{ %sChunks %sIndex get /%sIndex %sIndex 1 add def }", name, name, name, name)
			}

			eps := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
%s
12 dict dup /ImageType 1 put dup /Width %d put dup /Height %d put
dup /BitsPerComponent %d put dup /ImageMatrix [1 0 0 -1 0 %d] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources true put
dup /DataSource [ %s %s %s ] put image
%%%%EOF
`, width, height, strings.Join(definitions, "\n"), width, height, bits, height,
				sources[0], sources[1], sources[2]))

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
			for index, expected := range want {
				x, y := index%width, index/width
				actual := color.RGBAModel.Convert(jpegImage.At(x, y)).(color.RGBA)
				actualRGB[0] += int(actual.R)
				actualRGB[1] += int(actual.G)
				actualRGB[2] += int(actual.B)
				if expected.A == 0 {
					expected = color.RGBA{R: 255, G: 255, B: 255, A: 255}
				}
				expectedRGB[0] += int(expected.R)
				expectedRGB[1] += int(expected.G)
				expectedRGB[2] += int(expected.B)
			}
			for channel := range actualRGB {
				if delta := absInt(actualRGB[channel]/len(want) - expectedRGB[channel]/len(want)); delta > 55 {
					t.Fatalf("JPEG channel %d average delta = %d", channel, delta)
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
				t.Fatalf("decode SVG embedded PNG: %v", err)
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
			maskSamples := decodePDFSoftMaskSamples(t, pdfOutput.Bytes())
			if !bytes.Equal(maskSamples, []byte{255, 255, 255, 0, 0, 0}) {
				t.Fatalf("PDF soft-mask samples = %v; want [255 255 255 0 0 0]", maskSamples)
			}
		})
	}
}
