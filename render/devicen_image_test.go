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

// TestRenderEPSDeviceNNoneImageAcrossBackends checks that a mixed DeviceN
// colorant list retains the /None tint slot and produces the same alternate
// RGB sample in every public output backend.
func TestRenderEPSDeviceNNoneImageAcrossBackends(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 1 1
[/DeviceN [/None /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace
8 dict dup /ImageType 1 put dup /Width 1 put dup /Height 1 put
dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 1 0 0] put
dup /DataSource <40c0> put dup /Decode [0 1 0 1] put image
%%EOF
`)
	want := color.RGBA{G: 192, A: 255}

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG DeviceN /None image: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode DeviceN PNG: %v", err)
	}
	if got := color.RGBAModel.Convert(pngImage.At(pngImage.Bounds().Min.X, pngImage.Bounds().Min.Y)).(color.RGBA); got != want {
		t.Fatalf("PNG DeviceN pixel = %+v; want %+v", got, want)
	}

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG DeviceN /None image: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode DeviceN JPEG: %v", err)
	}
	jpegPixel := color.RGBAModel.Convert(jpegImage.At(jpegImage.Bounds().Min.X, jpegImage.Bounds().Min.Y)).(color.RGBA)
	if jpegPixel.G < 150 || jpegPixel.G > 230 || jpegPixel.R > 45 || jpegPixel.B > 45 {
		t.Fatalf("JPEG DeviceN pixel = %+v; want lossy approximation of %+v", jpegPixel, want)
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG DeviceN /None image: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode DeviceN SVG: %v", err)
	}
	if len(svgDocument.Images) != 1 {
		t.Fatalf("SVG image count = %d; want 1: %s", len(svgDocument.Images), svgOutput.String())
	}
	const dataPrefix = "data:image/png;base64,"
	if !strings.HasPrefix(svgDocument.Images[0].Href, dataPrefix) {
		t.Fatalf("SVG image href = %q; want embedded PNG data URI", svgDocument.Images[0].Href)
	}
	embeddedBytes, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, dataPrefix))
	if err != nil {
		t.Fatalf("decode SVG image data URI: %v", err)
	}
	embeddedImage, err := png.Decode(bytes.NewReader(embeddedBytes))
	if err != nil {
		t.Fatalf("decode embedded DeviceN PNG: %v", err)
	}
	if got := color.RGBAModel.Convert(embeddedImage.At(0, 0)).(color.RGBA); got != want {
		t.Fatalf("SVG embedded DeviceN pixel = %+v; want %+v", got, want)
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF DeviceN /None image: %v", err)
	}
	if !bytes.HasPrefix(pdfOutput.Bytes(), []byte("%PDF-")) {
		t.Fatalf("DeviceN PDF has invalid header: %q", pdfOutput.Bytes()[:min(8, pdfOutput.Len())])
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdfOutput.Bytes(), "/DeviceRGB")
	if len(rgbStreams) != 1 || !bytes.Equal(rgbStreams[0], []byte{0, 192, 0}) {
		t.Fatalf("PDF DeviceN RGB streams = %v; want one exact [0 192 0] stream", rgbStreams)
	}
}


// TestRenderEPSDeviceNAllNoneImageProducesNoVisibleOutput verifies that an
// all-/None DeviceN image is suppressed consistently by every public backend.
func TestRenderEPSDeviceNAllNoneImageProducesNoVisibleOutput(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 2 2
[/DeviceN [/None /None] /DeviceRGB { 1 0 0 }] setcolorspace
8 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put
dup /BitsPerComponent 8 put dup /ImageMatrix [2 0 0 2 0 0] put
dup /DataSource <ffffffffffffffff> put image
%%EOF
`)

	var pngOutput bytes.Buffer
	if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
		t.Fatalf("RenderPNG all-/None DeviceN image: %v", err)
	}
	pngImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode all-/None PNG: %v", err)
	}
	for y := pngImage.Bounds().Min.Y; y < pngImage.Bounds().Max.Y; y++ {
		for x := pngImage.Bounds().Min.X; x < pngImage.Bounds().Max.X; x++ {
			if got := color.RGBAModel.Convert(pngImage.At(x, y)).(color.RGBA); got.A != 0 {
				t.Fatalf("PNG pixel (%d,%d) = %+v; want transparent", x, y, got)
			}
		}
	}

	var jpegOutput bytes.Buffer
	if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG all-/None DeviceN image: %v", err)
	}
	jpegImage, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode all-/None JPEG: %v", err)
	}
	for y := jpegImage.Bounds().Min.Y; y < jpegImage.Bounds().Max.Y; y++ {
		for x := jpegImage.Bounds().Min.X; x < jpegImage.Bounds().Max.X; x++ {
			got := color.RGBAModel.Convert(jpegImage.At(x, y)).(color.RGBA)
			if got.R < 245 || got.G < 245 || got.B < 245 {
				t.Fatalf("JPEG pixel (%d,%d) = %+v; want white background", x, y, got)
			}
		}
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
		t.Fatalf("RenderSVG all-/None DeviceN image: %v", err)
	}
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
		t.Fatalf("decode all-/None SVG: %v", err)
	}
	if len(svgDocument.Images) != 0 {
		t.Fatalf("SVG contains %d image elements; want none: %s", len(svgDocument.Images), svgOutput.String())
	}

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
		t.Fatalf("RenderPDF all-/None DeviceN image: %v", err)
	}
	if !bytes.HasPrefix(pdfOutput.Bytes(), []byte("%PDF-")) {
		t.Fatalf("all-/None PDF has invalid header")
	}
	if bytes.Contains(pdfOutput.Bytes(), []byte("/Subtype /Image")) {
		t.Fatalf("PDF contains an image XObject for an all-/None image")
	}
}
