package render

import (
	"bytes"
	"compress/zlib"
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

// TestRenderEPSChunkyColorImage12BitProcedurePartitionMatrixAcrossBackends
// compares multiple procedure chunk partitions with a direct-string baseline.
func TestRenderEPSChunkyColorImage12BitProcedurePartitionMatrixAcrossBackends(t *testing.T) {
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
	}

	makeEPS := func(dataSource string) []byte {
		return []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
%d %d %d [1 0 0 -1 0 %d] %s false 3 colorimage
%%%%EOF
`, width, height, width, height, bits, height, dataSource))
	}
	directHex := fmt.Sprintf("<%x>", packed)
	directEPS := makeEPS(directHex)

	partitions := []struct {
		name string
		sizes []int
	}{
		{name: "one-byte", sizes: []int{1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1, 1}},
		{name: "mixed-small", sizes: []int{1, 2, 4, 1, 3, 1}},
		{name: "mixed-row-boundary", sizes: []int{1, 4, rowBytes - 1, 1, 2, len(packed) - rowBytes - 7}},
		{name: "uneven", sizes: []int{2, 3, 1, 5, len(packed) - 11}},
	}

	renderAndCheck := func(t *testing.T, source []byte) {
		t.Helper()
		var pngOut bytes.Buffer
		if _, err := RenderPNG(source, &pngOut, Options{}); err != nil {
			t.Fatalf("RenderPNG: %v", err)
		}
		pngImage, err := png.Decode(bytes.NewReader(pngOut.Bytes()))
		if err != nil {
			t.Fatalf("decode PNG: %v", err)
		}
		assertPlanarRenderPixels(t, "PNG", pngImage, width, height, want)

		var jpegOut bytes.Buffer
		if _, err := RenderJPEG(source, &jpegOut, 100, color.White, Options{}); err != nil {
			t.Fatalf("RenderJPEG: %v", err)
		}
		jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOut.Bytes()))
		if err != nil {
			t.Fatalf("decode JPEG: %v", err)
		}
		if got := jpegImage.Bounds().Size(); got.X != width || got.Y != height {
			t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height)
		}

		var svgOut bytes.Buffer
		if _, err := RenderSVG(source, &svgOut, Options{}); err != nil {
			t.Fatalf("RenderSVG: %v", err)
		}
		var svgDoc svgTestImageDocument
		if err := xml.Unmarshal(svgOut.Bytes(), &svgDoc); err != nil {
			t.Fatalf("decode SVG: %v", err)
		}
		if len(svgDoc.Images) != 1 {
			t.Fatalf("SVG image count = %d; want 1", len(svgDoc.Images))
		}
		const prefix = "data:image/png;base64,"
		if !strings.HasPrefix(svgDoc.Images[0].Href, prefix) {
			t.Fatalf("SVG image href = %q; want embedded PNG", svgDoc.Images[0].Href)
		}
		embedded, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDoc.Images[0].Href, prefix))
		if err != nil {
			t.Fatalf("decode SVG data URI: %v", err)
		}
		svgPNG, err := png.Decode(bytes.NewReader(embedded))
		if err != nil {
			t.Fatalf("decode SVG embedded PNG: %v", err)
		}
		assertPlanarRenderPixels(t, "SVG", svgPNG, width, height, want)

		var pdfOut bytes.Buffer
		if _, err := RenderPDF(source, &pdfOut, Options{}); err != nil {
			t.Fatalf("RenderPDF: %v", err)
		}
		streams := decodePDFFlateImageStreams(t, pdfOut.Bytes(), "/DeviceRGB")
		if len(streams) != 1 {
			t.Fatalf("PDF RGB image stream count = %d; want 1", len(streams))
		}
		expected := make([]byte, 0, len(want)*3)
		for _, pixel := range want {
			expected = append(expected, pixel.R, pixel.G, pixel.B)
		}
		if !bytes.Equal(streams[0], expected) {
			t.Fatalf("PDF RGB samples = %v; want %v", streams[0], expected)
		}
	}

	// Keep the direct-string path as the reference case.
	t.Run("direct-string-baseline", func(t *testing.T) {
		renderAndCheck(t, directEPS)
	})

	for _, partition := range partitions {
		t.Run(partition.name, func(t *testing.T) {
			var chunks []string
			offset := 0
			for _, size := range partition.sizes {
				if size <= 0 || offset+size > len(packed) {
					t.Fatalf("invalid chunk size %d at offset %d for %d-byte image", size, offset, len(packed))
				}
				chunks = append(chunks, fmt.Sprintf("<%x>", packed[offset:offset+size]))
				offset += size
			}
			if offset != len(packed) {
				t.Fatalf("chunks cover %d of %d bytes", offset, len(packed))
			}
			procedure := fmt.Sprintf("/chunks [ %s ] def /chunkIndex 0 def { chunks chunkIndex get /chunkIndex chunkIndex 1 add def }", strings.Join(chunks, " "))
			renderAndCheck(t, makeEPS(procedure))
		})
	}

	// Ensure the expected fixture remains a valid 12-bit packed image.
	if got := image.Pt(width, height); got.X*got.Y != len(want) {
		t.Fatalf("fixture dimensions %v do not match %d pixels", got, len(want))
	}
	_ = zlib.BestSpeed
}
