package render

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"math"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"
)

func makeImageType1Chunky12BitPaddingFixture() ([]byte, []color.RGBA) {
	const width, height, bits = 3, 2, 12
	const maxSample = (1 << bits) - 1
	const rowBytes = (width * 3 * bits + 7) / 8
	packed := make([]byte, rowBytes*height)
	want := make([]color.RGBA, width*height)

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			pixel := color.RGBA{A: 255}
			for channel := 0; channel < 3; channel++ {
				sample := (x*719 + y*983 + channel*1237 + 173) % (maxSample + 1)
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

	return packed, want
}

// TestRenderEPSImageType1ChunkyColorImage12BitIgnoresScanlinePaddingBitsAcrossBackends
// verifies that odd-width chunky 12-bit DeviceRGB ImageType 1 data ignores
// the four unused low-order bits at the end of each independently aligned row.
func TestRenderEPSImageType1ChunkyColorImage12BitIgnoresScanlinePaddingBitsAcrossBackends(t *testing.T) {
	const width, height = 3, 2
	packed, want := makeImageType1Chunky12BitPaddingFixture()
	eps := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
12 dict dup /ImageType 1 put dup /Width %d put dup /Height %d put
dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 -1 0 %d] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources false put
dup /DataSource <%x> put image
%%%%EOF
`, width, height, width, height, height, packed))
	assertImageType1Chunky12BitPaddingAcrossBackends(t, eps, width, height, want)
}

// TestRenderEPSImageType1ChunkyColorImage12BitProcedureChunksPreserveScanlinePadding
// verifies that procedure results split packed samples and row boundaries at
// irregular byte offsets without making scanline padding bits sample data.
func TestRenderEPSImageType1ChunkyColorImage12BitProcedureChunksPreserveScanlinePadding(t *testing.T) {
	const width, height = 3, 2
	packed, want := makeImageType1Chunky12BitPaddingFixture()
	chunkSizes := []int{1, 4, 2, 5, 3, 1, 2}
	chunks := make([]string, 0, len(chunkSizes))
	for offset, index := 0, 0; offset < len(packed); index++ {
		size := chunkSizes[index%len(chunkSizes)]
		if size > len(packed)-offset {
			size = len(packed)-offset
		}
		chunks = append(chunks, fmt.Sprintf("<%x>", packed[offset:offset+size]))
		offset += size
	}
	eps := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
/chunks [ %s ] def /chunkIndex 0 def
/nextChunk { chunks chunkIndex get /chunkIndex chunkIndex 1 add def } def
12 dict dup /ImageType 1 put dup /Width %d put dup /Height %d put
dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 -1 0 %d] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources false put
dup /DataSource { nextChunk } put image
%%%%EOF
`, width, height, strings.Join(chunks, " "), width, height, height))
	if total := len(packed); total != 28 {
		t.Fatalf("packed data length = %d; want 28", total)
	}
	assertImageType1Chunky12BitPaddingAcrossBackends(t, eps, width, height, want)
}

// TestRenderEPSImageType1ChunkyColorImage12BitReverseDecodeAcrossBackends
// verifies that per-component reversed Decode intervals are applied to
// packed 12-bit chunky samples before all four output backends encode pixels.
func TestRenderEPSImageType1ChunkyColorImage12BitReverseDecodeAcrossBackends(t *testing.T) {
	const width, height = 3, 2
	packed, sourcePixels := makeImageType1Chunky12BitPaddingFixture()
	want := make([]color.RGBA, len(sourcePixels))
	for i, pixel := range sourcePixels {
		want[i] = color.RGBA{
			R: 255 - pixel.R,
			G: 255 - pixel.G,
			B: 255 - pixel.B,
			A: 255,
		}
	}
	eps := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
12 dict dup /ImageType 1 put dup /Width %d put dup /Height %d put
dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 -1 0 %d] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources false put
dup /Decode [1 0 1 0 1 0] put dup /DataSource <%x> put image
%%%%EOF
`, width, height, width, height, height, packed))
	assertImageType1Chunky12BitPaddingAcrossBackends(t, eps, width, height, want)
}

// TestRenderEPSImageType1ChunkyColorImage12BitFractionalDecodeAcrossBackends
// verifies fractional, non-symmetric Decode intervals on packed 12-bit samples.
func TestRenderEPSImageType1ChunkyColorImage12BitFractionalDecodeAcrossBackends(t *testing.T) {
	const width, height = 3, 2
	const maxSample = (1 << 12) - 1
	packed, _ := makeImageType1Chunky12BitPaddingFixture()
	decode := [6]float64{0.125, 0.875, 0.2, 0.7, 0.05, 0.95}
	want := make([]color.RGBA, width*height)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			var channels [3]uint8
			for channel := 0; channel < 3; channel++ {
				sampleIndex := x*3 + channel
				var sample int
				for bit := 0; bit < 12; bit++ {
					bitOffset := sampleIndex*12 + bit
					if packed[y*14+bitOffset/8]&(1<<uint(7-bitOffset%8)) != 0 {
						sample |= 1 << uint(11-bit)
					}
				}
				mapped := decode[channel*2] + float64(sample)/float64(maxSample)*(decode[channel*2+1]-decode[channel*2])
				channels[channel] = uint8(math.Round(math.Nextafter(mapped*255, math.Inf(1))))
			}
			want[y*width+x] = color.RGBA{R: channels[0], G: channels[1], B: channels[2], A: 255}
		}
	}
	eps := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
12 dict dup /ImageType 1 put dup /Width %d put dup /Height %d put
dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 -1 0 %d] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources false put
dup /Decode [0.125 0.875 0.2 0.7 0.05 0.95] put dup /DataSource <%x> put image
%%%%EOF
`, width, height, width, height, height, packed))
	assertImageType1Chunky12BitPaddingAcrossBackends(t, eps, width, height, want)
}

// TestRenderEPSImageType1ChunkyColorImage12BitProcedureChunksReverseDecodeAcrossBackends
// verifies that a reversed per-component Decode array survives asynchronous
// procedure-source continuation and irregular packed-data chunk boundaries.
func TestRenderEPSImageType1ChunkyColorImage12BitProcedureChunksReverseDecodeAcrossBackends(t *testing.T) {
	const width, height = 3, 2
	packed, sourcePixels := makeImageType1Chunky12BitPaddingFixture()
	want := make([]color.RGBA, len(sourcePixels))
	for i, pixel := range sourcePixels {
		want[i] = color.RGBA{R: 255 - pixel.R, G: 255 - pixel.G, B: 255 - pixel.B, A: 255}
	}
	chunkSizes := []int{1, 4, 2, 5, 3, 1, 2}
	chunks := make([]string, 0, len(chunkSizes)+2)
	for offset, index := 0, 0; offset < len(packed); index++ {
		size := chunkSizes[index%len(chunkSizes)]
		if size > len(packed)-offset {
			size = len(packed) - offset
		}
		chunks = append(chunks, fmt.Sprintf("<%x>", packed[offset:offset+size]))
		offset += size
	}
	eps := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
/chunks [ %s ] def /chunkIndex 0 def
/nextChunk { chunks chunkIndex get /chunkIndex chunkIndex 1 add def } def
12 dict dup /ImageType 1 put dup /Width %d put dup /Height %d put
dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 -1 0 %d] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources false put
dup /Decode [1 0 1 0 1 0] put dup /DataSource { nextChunk } put image
%%%%EOF
`, width, height, strings.Join(chunks, " "), width, height, height))
	assertImageType1Chunky12BitPaddingAcrossBackends(t, eps, width, height, want)
}

func assertImageType1Chunky12BitPaddingAcrossBackends(t *testing.T, eps []byte, width, height int, want []color.RGBA) {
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
		gotAverage := actualRGB[channel] / len(want)
		wantAverage := expectedRGB[channel] / len(want)
		if delta := absInt(gotAverage - wantAverage); delta > 55 {
			t.Fatalf("JPEG channel %d average = %d; want approximately %d (delta %d)",
				channel, gotAverage, wantAverage, delta)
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
