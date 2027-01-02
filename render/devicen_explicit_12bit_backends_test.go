package render

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"
)

// TestRenderEPSDeviceNExplicitColorSpace12BitStringAcrossBackends verifies
// that an ImageType 1 dictionary's explicit DeviceN color space is captured
// and decoded consistently for a direct packed 12-bit string DataSource.
func TestRenderEPSDeviceNExplicitColorSpace12BitStringAcrossBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 1 1
[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace
8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put
dup /BitsPerComponent 12 put dup /ImageMatrix [1 0 0 1 0 0] put
dup /ColorSpace [/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] put
dup /Decode [0 1 0 1] put dup /DataSource <400c00> put image
%%EOF
`)
	want := color.RGBA{G: 191, A: 255}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG explicit 12-bit DeviceN: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode explicit 12-bit DeviceN PNG: %v", err)
	}
	if got := color.RGBAModel.Convert(pngImage.At(0, 0)).(color.RGBA); got != want {
		t.Fatalf("PNG DeviceN pixel = %+v; want %+v", got, want)
	}

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG explicit 12-bit DeviceN: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode explicit 12-bit DeviceN JPEG: %v", err)
	}
	jpegPixel := color.RGBAModel.Convert(jpegImage.At(0, 0)).(color.RGBA)
	if jpegPixel.G < 165 || jpegPixel.G > 215 || jpegPixel.R > 45 || jpegPixel.B > 45 {
		t.Fatalf("JPEG DeviceN pixel = %+v; want lossy approximation of %+v", jpegPixel, want)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG explicit 12-bit DeviceN: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode explicit 12-bit DeviceN SVG: %v", err)
	}
	const dataPrefix = "data:image/png;base64,"
	if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, dataPrefix) {
		t.Fatalf("SVG images = %d; want one embedded PNG data URI", len(svgDocument.Images))
	}
	embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, dataPrefix))
	if err != nil {
		t.Fatalf("decode explicit 12-bit DeviceN SVG data URI: %v", err)
	}
	embeddedImage, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode explicit 12-bit DeviceN embedded PNG: %v", err)
	}
	if got := color.RGBAModel.Convert(embeddedImage.At(0, 0)).(color.RGBA); got != want {
		t.Fatalf("SVG embedded DeviceN pixel = %+v; want %+v", got, want)
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF explicit 12-bit DeviceN: %v", err)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(rgbStreams) != 1 || !bytes.Equal(rgbStreams[0], []byte{0, 191, 0}) {
		t.Fatalf("PDF DeviceN RGB streams = %v; want one exact [0 191 0] stream", rgbStreams)
	}
}
