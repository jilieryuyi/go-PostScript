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

// TestRenderEPSImageType1EightBitUnequalProcedureEOFRowCountsAcrossBackends
// verifies that independent ImageType 1 component procedures may provide
// different numbers of complete scanlines and that every backend retains
// only the rows available from all three planes.
func TestRenderEPSImageType1EightBitUnequalProcedureEOFRowCountsAcrossBackends(t *testing.T) {
	const width, height = 2, 3
	planes := [3]struct {
		name string
		data []byte
	}{
		{name: "red", data: []byte{0x10, 0x20, 0x30, 0x40}},
		{name: "green", data: []byte{0x31, 0x41}},
		{name: "blue", data: []byte{0x52, 0x62, 0x72, 0x82, 0x92, 0xa2}},
	}

	definitions := make([]string, 0, len(planes))
	sources := make([]string, 0, len(planes))
	for _, plane := range planes {
		definitions = append(definitions, fmt.Sprintf(
			"/%sSent false def { %sSent { <> } { /%sSent true def <%x> } ifelse }",
			plane.name, plane.name, plane.name, plane.data,
		))
		sources = append(sources, fmt.Sprintf("{ %sSent { <> } { /%sSent true def <%x> } ifelse }",
			plane.name, plane.name, plane.data))
	}

	eps := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 %d %d
%s
12 dict dup /ImageType 1 put dup /Width %d put dup /Height %d put
dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 -1 0 %d] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources true put
dup /DataSource [ %s ] put image
%%%%EOF
`, width, height, strings.Join(definitions, "\n"), width, height, height,
		strings.Join(sources, " ")))

	want := []color.RGBA{
		{R: 0x10, G: 0x31, B: 0x52, A: 255},
		{R: 0x20, G: 0x41, B: 0x62, A: 255},
		{}, {}, {}, {},
	}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(eps, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	decodedPNG, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	assertPlanarRenderPixels(t, "PNG", decodedPNG, width, height, want)

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(eps, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG: %v", err)
	}
	decodedJPEG, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode JPEG: %v", err)
	}
	if got := decodedJPEG.Bounds().Size(); got.X != width || got.Y != height {
		t.Fatalf("JPEG dimensions = %v; want %dx%d", got, width, height)
	}
	var actualRGB, expectedRGB [3]int
	for index, expected := range want {
		x, y := index%width, index/width
		actual := color.RGBAModel.Convert(decodedJPEG.At(x, y)).(color.RGBA)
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
	if !bytes.Equal(maskSamples, []byte{255, 255, 0, 0, 0, 0}) {
		t.Fatalf("PDF soft-mask samples = %v; want [255 255 0 0 0 0]", maskSamples)
	}
}
