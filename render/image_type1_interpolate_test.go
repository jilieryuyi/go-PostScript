package render

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"
)

// TestRenderEPSImageType1InterpolateAcrossBackends verifies that ImageType 1
// interpolation changes raster output and is retained as a rendering hint by
// SVG and PDF. SVG embeds the original image samples rather than a page-sized
// raster, so its resource pixels are checked against the source samples.
func TestRenderEPSImageType1InterpolateAcrossBackends(t *testing.T) {
	var rasterPixels [2][]color.RGBA
	var jpegPixels [2][]color.RGBA
	for mode, interpolate := range []bool{false, true} {
		name := "nearest"
		flag := "false"
		if interpolate {
			name = "interpolated"
			flag = "true"
		}
		t.Run(name, func(t *testing.T) {
			source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 4 4
12 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put
dup /BitsPerComponent 8 put dup /ImageMatrix [2 0 0 -2 0 4] put
dup /ColorSpace /DeviceRGB put dup /Interpolate ` + flag + ` put
dup /DataSource <ff000000ff00000000ffffff> put image
%%EOF
`)

			var pngOutput bytes.Buffer
			if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
				t.Fatalf("RenderPNG: %v", err)
			}
			decodedPNG, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode PNG: %v", err)
			}
			if got := decodedPNG.Bounds().Size(); got != (image.Point{X: 4, Y: 4}) {
				t.Fatalf("PNG dimensions = %v; want 4x4", got)
			}
			for y := 0; y < 4; y++ {
				for x := 0; x < 4; x++ {
					rasterPixels[mode] = append(rasterPixels[mode], color.RGBAModel.Convert(decodedPNG.At(x, y)).(color.RGBA))
				}
			}

			var jpegOutput bytes.Buffer
			if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
				t.Fatalf("RenderJPEG: %v", err)
			}
			decodedJPEG, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode JPEG: %v", err)
			}
			for y := 0; y < 4; y++ {
				for x := 0; x < 4; x++ {
					jpegPixels[mode] = append(jpegPixels[mode], color.RGBAModel.Convert(decodedJPEG.At(x, y)).(color.RGBA))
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
				t.Fatalf("SVG embedded images = %d; want one PNG data URI", len(svgDocument.Images))
			}
			embeddedPNG, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, "data:image/png;base64,"))
			if err != nil {
				t.Fatalf("decode SVG embedded PNG data URI: %v", err)
			}
			embeddedImage, err := png.Decode(bytes.NewReader(embeddedPNG))
			if err != nil {
				t.Fatalf("decode SVG embedded PNG: %v", err)
			}
			if got := embeddedImage.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) {
				t.Fatalf("SVG embedded image dimensions = %v; want source dimensions 2x2", got)
			}
			uniqueSourcePixels := make(map[color.RGBA]struct{})
			for y := 0; y < 2; y++ {
				for x := 0; x < 2; x++ {
					pixel := color.RGBAModel.Convert(embeddedImage.At(x, y)).(color.RGBA)
					uniqueSourcePixels[pixel] = struct{}{}
				}
			}
			if len(uniqueSourcePixels) < 2 {
				t.Fatalf("SVG embedded source image has %d unique pixels; want image sample variation", len(uniqueSourcePixels))
			}
			hasSVGInterpolation := strings.Contains(svgOutput.String(), `image-rendering="optimizeQuality"`)
			if hasSVGInterpolation != interpolate {
				t.Fatalf("SVG image-rendering interpolation hint present = %v; want %v", hasSVGInterpolation, interpolate)
			}

			var pdfOutput bytes.Buffer
			if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
				t.Fatalf("RenderPDF: %v", err)
			}
			if !bytes.HasPrefix(pdfOutput.Bytes(), []byte("%PDF-")) {
				t.Fatal("PDF has invalid header")
			}
			hasInterpolation := bytes.Contains(pdfOutput.Bytes(), []byte("/Interpolate true"))
			if hasInterpolation != interpolate {
				t.Fatalf("PDF /Interpolate true present = %v; want %v", hasInterpolation, interpolate)
			}
		})
	}

	differentPixels := 0
	for index := range rasterPixels[0] {
		if rasterPixels[0][index] != rasterPixels[1][index] {
			differentPixels++
		}
	}
	if differentPixels == 0 {
		t.Fatal("PNG raster output is identical with /Interpolate false and true; expected bilinear interpolation to affect scaled pixels")
	}
	jpegDifferentPixels := 0
	for index := range jpegPixels[0] {
		if jpegPixels[0][index] != jpegPixels[1][index] {
			jpegDifferentPixels++
		}
	}
	if jpegDifferentPixels == 0 {
		t.Fatal("JPEG raster output is identical with /Interpolate false and true; expected bilinear interpolation to affect scaled pixels")
	}
}


// TestRenderEPSImageType1GrayInterpolateAcrossBackends verifies that grayscale
// ImageType 1 interpolation affects raster samples and is preserved by SVG and
// PDF output just like DeviceRGB images.
func TestRenderEPSImageType1GrayInterpolateAcrossBackends(t *testing.T) {
	var pngPixels [2][]color.RGBA
	var jpegPixels [2][]color.RGBA
	for mode, interpolate := range []bool{false, true} {
		name, flag := "nearest", "false"
		if interpolate {
			name, flag = "interpolated", "true"
		}
		t.Run(name, func(t *testing.T) {
			source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 4 4
12 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put
dup /BitsPerComponent 8 put dup /ImageMatrix [2 0 0 -2 0 4] put
dup /ColorSpace /DeviceGray put dup /Interpolate ` + flag + ` put
dup /DataSource <0055aaff> put image
%%EOF
`)

			var pngOutput bytes.Buffer
			if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
				t.Fatalf("RenderPNG: %v", err)
			}
			decodedPNG, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode PNG: %v", err)
			}
			if got := decodedPNG.Bounds().Size(); got != (image.Point{X: 4, Y: 4}) {
				t.Fatalf("PNG dimensions = %v; want 4x4", got)
			}
			for y := 0; y < 4; y++ {
				for x := 0; x < 4; x++ {
					pngPixels[mode] = append(pngPixels[mode], color.RGBAModel.Convert(decodedPNG.At(x, y)).(color.RGBA))
				}
			}

			var jpegOutput bytes.Buffer
			if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
				t.Fatalf("RenderJPEG: %v", err)
			}
			decodedJPEG, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode JPEG: %v", err)
			}
			for y := 0; y < 4; y++ {
				for x := 0; x < 4; x++ {
					jpegPixels[mode] = append(jpegPixels[mode], color.RGBAModel.Convert(decodedJPEG.At(x, y)).(color.RGBA))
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
				t.Fatalf("SVG embedded images = %d; want one PNG data URI", len(svgDocument.Images))
			}
			embeddedPNG, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, "data:image/png;base64,"))
			if err != nil {
				t.Fatalf("decode SVG embedded PNG data URI: %v", err)
			}
			embeddedImage, err := png.Decode(bytes.NewReader(embeddedPNG))
			if err != nil {
				t.Fatalf("decode SVG embedded PNG: %v", err)
			}
			if got := embeddedImage.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) {
				t.Fatalf("SVG embedded image dimensions = %v; want source dimensions 2x2", got)
			}
			uniqueSourcePixels := make(map[color.RGBA]struct{})
			for y := 0; y < 2; y++ {
				for x := 0; x < 2; x++ {
					uniqueSourcePixels[color.RGBAModel.Convert(embeddedImage.At(x, y)).(color.RGBA)] = struct{}{}
				}
			}
			if len(uniqueSourcePixels) < 2 {
				t.Fatalf("SVG embedded grayscale source image has %d unique pixels; want sample variation", len(uniqueSourcePixels))
			}
			hasSVGInterpolation := strings.Contains(svgOutput.String(), `image-rendering="optimizeQuality"`)
			if hasSVGInterpolation != interpolate {
				t.Fatalf("SVG image-rendering interpolation hint present = %v; want %v", hasSVGInterpolation, interpolate)
			}

			var pdfOutput bytes.Buffer
			if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
				t.Fatalf("RenderPDF: %v", err)
			}
			if !bytes.HasPrefix(pdfOutput.Bytes(), []byte("%PDF-")) {
				t.Fatal("PDF has invalid header")
			}
			hasPDFInterpolation := bytes.Contains(pdfOutput.Bytes(), []byte("/Interpolate true"))
			if hasPDFInterpolation != interpolate {
				t.Fatalf("PDF /Interpolate true present = %v; want %v", hasPDFInterpolation, interpolate)
			}
		})
	}

	countDifferent := func(left, right []color.RGBA) int {
		different := 0
		for index := range left {
			if left[index] != right[index] {
				different++
			}
		}
		return different
	}
	if different := countDifferent(pngPixels[0], pngPixels[1]); different == 0 {
		t.Fatal("grayscale PNG raster output is identical with /Interpolate false and true")
	}
	if different := countDifferent(jpegPixels[0], jpegPixels[1]); different == 0 {
		t.Fatal("grayscale JPEG raster output is identical with /Interpolate false and true")
	}
}


// TestRenderEPSImageType1CMYKInterpolateAcrossBackends verifies that DeviceCMYK
// ImageType 1 interpolation changes raster samples and is retained by SVG and
// PDF output.
func TestRenderEPSImageType1CMYKInterpolateAcrossBackends(t *testing.T) {
	var pngPixels [2][]color.RGBA
	var jpegPixels [2][]color.RGBA
	for mode, interpolate := range []bool{false, true} {
		name, flag := "nearest", "false"
		if interpolate {
			name, flag = "interpolated", "true"
		}
		t.Run(name, func(t *testing.T) {
			source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 4 4
12 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put
dup /BitsPerComponent 8 put dup /ImageMatrix [2 0 0 -2 0 4] put
dup /ColorSpace /DeviceCMYK put dup /Interpolate ` + flag + ` put
dup /DataSource <ff00000000ff00000000ffff000000ff> put image
%%EOF
`)

			var pngOutput bytes.Buffer
			if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
				t.Fatalf("RenderPNG: %v", err)
			}
			decodedPNG, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode PNG: %v", err)
			}
			if got := decodedPNG.Bounds().Size(); got != (image.Point{X: 4, Y: 4}) {
				t.Fatalf("PNG dimensions = %v; want 4x4", got)
			}
			for y := 0; y < 4; y++ {
				for x := 0; x < 4; x++ {
					pngPixels[mode] = append(pngPixels[mode], color.RGBAModel.Convert(decodedPNG.At(x, y)).(color.RGBA))
				}
			}

			var jpegOutput bytes.Buffer
			if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
				t.Fatalf("RenderJPEG: %v", err)
			}
			decodedJPEG, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode JPEG: %v", err)
			}
			for y := 0; y < 4; y++ {
				for x := 0; x < 4; x++ {
					jpegPixels[mode] = append(jpegPixels[mode], color.RGBAModel.Convert(decodedJPEG.At(x, y)).(color.RGBA))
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
				t.Fatalf("SVG embedded images = %d; want one PNG data URI", len(svgDocument.Images))
			}
			embeddedPNG, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, "data:image/png;base64,"))
			if err != nil {
				t.Fatalf("decode SVG embedded PNG data URI: %v", err)
			}
			embeddedImage, err := png.Decode(bytes.NewReader(embeddedPNG))
			if err != nil {
				t.Fatalf("decode SVG embedded PNG: %v", err)
			}
			if got := embeddedImage.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) {
				t.Fatalf("SVG embedded image dimensions = %v; want source dimensions 2x2", got)
			}
			uniqueSourcePixels := make(map[color.RGBA]struct{})
			for y := 0; y < 2; y++ {
				for x := 0; x < 2; x++ {
					uniqueSourcePixels[color.RGBAModel.Convert(embeddedImage.At(x, y)).(color.RGBA)] = struct{}{}
				}
			}
			if len(uniqueSourcePixels) < 2 {
				t.Fatalf("SVG embedded CMYK source image has %d unique pixels; want sample variation", len(uniqueSourcePixels))
			}
			hasSVGInterpolation := strings.Contains(svgOutput.String(), `image-rendering="optimizeQuality"`)
			if hasSVGInterpolation != interpolate {
				t.Fatalf("SVG image-rendering interpolation hint present = %v; want %v", hasSVGInterpolation, interpolate)
			}

			var pdfOutput bytes.Buffer
			if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
				t.Fatalf("RenderPDF: %v", err)
			}
			if !bytes.HasPrefix(pdfOutput.Bytes(), []byte("%PDF-")) {
				t.Fatal("PDF has invalid header")
			}
			hasPDFInterpolation := bytes.Contains(pdfOutput.Bytes(), []byte("/Interpolate true"))
			if hasPDFInterpolation != interpolate {
				t.Fatalf("PDF /Interpolate true present = %v; want %v", hasPDFInterpolation, interpolate)
			}
		})
	}

	countDifferent := func(left, right []color.RGBA) int {
		different := 0
		for index := range left {
			if left[index] != right[index] {
				different++
			}
		}
		return different
	}
	if different := countDifferent(pngPixels[0], pngPixels[1]); different == 0 {
		t.Fatal("DeviceCMYK PNG raster output is identical with /Interpolate false and true")
	}
	if different := countDifferent(jpegPixels[0], jpegPixels[1]); different == 0 {
		t.Fatal("DeviceCMYK JPEG raster output is identical with /Interpolate false and true")
	}
}


// TestRenderEPSImageType1DeviceNInterpolateAcrossBackends verifies that a
// DeviceN ImageType 1 image honors /Interpolate in raster output while SVG and
// PDF retain the interpolation hint for the original image resource.
func TestRenderEPSImageType1DeviceNInterpolateAcrossBackends(t *testing.T) {
	var pngPixels [2][]color.RGBA
	var jpegPixels [2][]color.RGBA
	for mode, interpolate := range []bool{false, true} {
		name, flag := "nearest", "false"
		if interpolate {
			name, flag = "interpolated", "true"
		}
		t.Run(name, func(t *testing.T) {
			source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 4 4
[/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] setcolorspace
12 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put
dup /BitsPerComponent 8 put dup /ImageMatrix [2 0 0 -2 0 4] put
dup /ColorSpace [/DeviceN [/Orange /Blue] /DeviceRGB { exch pop 0 exch 0 }] put
dup /Decode [0 1 0 1] put dup /Interpolate ` + flag + ` put
dup /DataSource <0000ff00ff00ffff> put image
%%EOF
`)

			var pngOutput bytes.Buffer
			if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
				t.Fatalf("RenderPNG DeviceN: %v", err)
			}
			decodedPNG, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode PNG: %v", err)
			}
			if got := decodedPNG.Bounds().Size(); got != (image.Point{X: 4, Y: 4}) {
				t.Fatalf("PNG dimensions = %v; want 4x4", got)
			}
			for y := 0; y < 4; y++ {
				for x := 0; x < 4; x++ {
					pngPixels[mode] = append(pngPixels[mode], color.RGBAModel.Convert(decodedPNG.At(x, y)).(color.RGBA))
				}
			}

			var jpegOutput bytes.Buffer
			if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
				t.Fatalf("RenderJPEG DeviceN: %v", err)
			}
			decodedJPEG, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode JPEG: %v", err)
			}
			for y := 0; y < 4; y++ {
				for x := 0; x < 4; x++ {
					jpegPixels[mode] = append(jpegPixels[mode], color.RGBAModel.Convert(decodedJPEG.At(x, y)).(color.RGBA))
				}
			}

			var svgOutput bytes.Buffer
			if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
				t.Fatalf("RenderSVG DeviceN: %v", err)
			}
			var svgDocument svgTestImageDocument
			if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
				t.Fatalf("decode SVG: %v", err)
			}
			if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, "data:image/png;base64,") {
				t.Fatalf("SVG embedded images = %d; want one PNG data URI", len(svgDocument.Images))
			}
			embeddedPNG, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, "data:image/png;base64,"))
			if err != nil {
				t.Fatalf("decode SVG embedded PNG data URI: %v", err)
			}
			embeddedImage, err := png.Decode(bytes.NewReader(embeddedPNG))
			if err != nil {
				t.Fatalf("decode SVG embedded PNG: %v", err)
			}
			if got := embeddedImage.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) {
				t.Fatalf("SVG embedded image dimensions = %v; want source dimensions 2x2", got)
			}
			uniqueSourcePixels := make(map[color.RGBA]struct{})
			for y := 0; y < 2; y++ {
				for x := 0; x < 2; x++ {
					uniqueSourcePixels[color.RGBAModel.Convert(embeddedImage.At(x, y)).(color.RGBA)] = struct{}{}
				}
			}
			if len(uniqueSourcePixels) < 2 {
				t.Fatalf("SVG embedded DeviceN source image has %d unique pixels; want sample variation", len(uniqueSourcePixels))
			}
			hasSVGInterpolation := strings.Contains(svgOutput.String(), `image-rendering="optimizeQuality"`)
			if hasSVGInterpolation != interpolate {
				t.Fatalf("SVG image-rendering interpolation hint present = %v; want %v", hasSVGInterpolation, interpolate)
			}

			var pdfOutput bytes.Buffer
			if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
				t.Fatalf("RenderPDF DeviceN: %v", err)
			}
			if !bytes.HasPrefix(pdfOutput.Bytes(), []byte("%PDF-")) {
				t.Fatal("PDF has invalid header")
			}
			hasPDFInterpolation := bytes.Contains(pdfOutput.Bytes(), []byte("/Interpolate true"))
			if hasPDFInterpolation != interpolate {
				t.Fatalf("PDF /Interpolate true present = %v; want %v", hasPDFInterpolation, interpolate)
			}
		})
	}

	countDifferent := func(left, right []color.RGBA) int {
		different := 0
		for index := range left {
			if left[index] != right[index] {
				different++
			}
		}
		return different
	}
	if different := countDifferent(pngPixels[0], pngPixels[1]); different == 0 {
		t.Fatal("DeviceN PNG raster output is identical with /Interpolate false and true")
	}
	if different := countDifferent(jpegPixels[0], jpegPixels[1]); different == 0 {
		t.Fatal("DeviceN JPEG raster output is identical with /Interpolate false and true")
	}
}


// TestRenderEPSImageType1SeparationInterpolateAcrossBackends verifies that a
// Separation ImageType 1 image honors /Interpolate in raster output while
// SVG and PDF preserve the interpolation setting.
func TestRenderEPSImageType1SeparationInterpolateAcrossBackends(t *testing.T) {
	var pngPixels [2][]color.RGBA
	var jpegPixels [2][]color.RGBA
	for mode, interpolate := range []bool{false, true} {
		name, flag := "nearest", "false"
		if interpolate {
			name, flag = "interpolated", "true"
		}
		t.Run(name, func(t *testing.T) {
			source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 4 4
12 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put
dup /BitsPerComponent 8 put dup /ImageMatrix [2 0 0 -2 0 4] put
dup /ColorSpace [/Separation /Orange /DeviceRGB { dup dup }] put
dup /Decode [0 1] put dup /Interpolate ` + flag + ` put
dup /DataSource <0055aaff> put image
%%EOF
`)

			var pngOutput bytes.Buffer
			if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
				t.Fatalf("RenderPNG Separation: %v", err)
			}
			decodedPNG, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode PNG: %v", err)
			}
			if got := decodedPNG.Bounds().Size(); got != (image.Point{X: 4, Y: 4}) {
				t.Fatalf("PNG dimensions = %v; want 4x4", got)
			}
			for y := 0; y < 4; y++ {
				for x := 0; x < 4; x++ {
					pngPixels[mode] = append(pngPixels[mode], color.RGBAModel.Convert(decodedPNG.At(x, y)).(color.RGBA))
				}
			}

			var jpegOutput bytes.Buffer
			if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
				t.Fatalf("RenderJPEG Separation: %v", err)
			}
			decodedJPEG, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode JPEG: %v", err)
			}
			for y := 0; y < 4; y++ {
				for x := 0; x < 4; x++ {
					jpegPixels[mode] = append(jpegPixels[mode], color.RGBAModel.Convert(decodedJPEG.At(x, y)).(color.RGBA))
				}
			}

			var svgOutput bytes.Buffer
			if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
				t.Fatalf("RenderSVG Separation: %v", err)
			}
			var svgDocument svgTestImageDocument
			if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil {
				t.Fatalf("decode SVG: %v", err)
			}
			if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, "data:image/png;base64,") {
				t.Fatalf("SVG embedded images = %d; want one PNG data URI", len(svgDocument.Images))
			}
			embeddedPNG, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, "data:image/png;base64,"))
			if err != nil {
				t.Fatalf("decode SVG embedded PNG data URI: %v", err)
			}
			embeddedImage, err := png.Decode(bytes.NewReader(embeddedPNG))
			if err != nil {
				t.Fatalf("decode SVG embedded PNG: %v", err)
			}
			if got := embeddedImage.Bounds().Size(); got != (image.Point{X: 2, Y: 2}) {
				t.Fatalf("SVG embedded image dimensions = %v; want source dimensions 2x2", got)
			}
			uniqueSourcePixels := make(map[color.RGBA]struct{})
			for y := 0; y < 2; y++ {
				for x := 0; x < 2; x++ {
					uniqueSourcePixels[color.RGBAModel.Convert(embeddedImage.At(x, y)).(color.RGBA)] = struct{}{}
				}
			}
			if len(uniqueSourcePixels) < 2 {
				t.Fatalf("SVG embedded Separation source image has %d unique pixels; want sample variation", len(uniqueSourcePixels))
			}
			hasSVGInterpolation := strings.Contains(svgOutput.String(), `image-rendering="optimizeQuality"`)
			if hasSVGInterpolation != interpolate {
				t.Fatalf("SVG image-rendering interpolation hint present = %v; want %v", hasSVGInterpolation, interpolate)
			}

			var pdfOutput bytes.Buffer
			if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
				t.Fatalf("RenderPDF Separation: %v", err)
			}
			if !bytes.HasPrefix(pdfOutput.Bytes(), []byte("%PDF-")) {
				t.Fatal("PDF has invalid header")
			}
			hasPDFInterpolation := bytes.Contains(pdfOutput.Bytes(), []byte("/Interpolate true"))
			if hasPDFInterpolation != interpolate {
				t.Fatalf("PDF /Interpolate true present = %v; want %v", hasPDFInterpolation, interpolate)
			}
		})
	}

	countDifferent := func(left, right []color.RGBA) int {
		different := 0
		for index := range left {
			if left[index] != right[index] {
				different++
			}
		}
		return different
	}
	if different := countDifferent(pngPixels[0], pngPixels[1]); different == 0 {
		t.Fatal("Separation PNG raster output is identical with /Interpolate false and true")
	}
	if different := countDifferent(jpegPixels[0], jpegPixels[1]); different == 0 {
		t.Fatal("Separation JPEG raster output is identical with /Interpolate false and true")
	}
}


// TestRenderEPSImageType1SeparationInterpolateProcedureSourceAcrossBackends
// verifies that interpolation is preserved when the image bytes are delivered
// by a PostScript data-source procedure rather than a direct string.
func TestRenderEPSImageType1SeparationInterpolateProcedureSourceAcrossBackends(t *testing.T) {
	var pngPixels [2][]color.RGBA
	var jpegPixels [2][]color.RGBA
	for mode, interpolate := range []bool{false, true} {
		name, flag := "nearest", "false"
		if interpolate {
			name, flag = "interpolated", "true"
		}
		t.Run(name, func(t *testing.T) {
			source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 4 4
12 dict dup /ImageType 1 put dup /Width 2 put dup /Height 2 put
dup /BitsPerComponent 8 put dup /ImageMatrix [2 0 0 -2 0 4] put
dup /ColorSpace [/Separation /Orange /DeviceRGB { dup dup }] put
dup /Decode [0 1] put dup /Interpolate ` + flag + ` put
dup /DataSource { <0055aaff> } put image
%%EOF
`)

			var pngOutput bytes.Buffer
			if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
				t.Fatalf("RenderPNG procedure-backed Separation: %v", err)
			}
			decodedPNG, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode PNG: %v", err)
			}
			if got := decodedPNG.Bounds().Size(); got != (image.Point{X: 4, Y: 4}) {
				t.Fatalf("PNG dimensions = %v; want 4x4", got)
			}
			for y := 0; y < 4; y++ {
				for x := 0; x < 4; x++ {
					pngPixels[mode] = append(pngPixels[mode], color.RGBAModel.Convert(decodedPNG.At(x, y)).(color.RGBA))
				}
			}

			var jpegOutput bytes.Buffer
			if _, err := RenderJPEG(source, &jpegOutput, 100, color.White, Options{}); err != nil {
				t.Fatalf("RenderJPEG procedure-backed Separation: %v", err)
			}
			decodedJPEG, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode JPEG: %v", err)
			}
			for y := 0; y < 4; y++ {
				for x := 0; x < 4; x++ {
					jpegPixels[mode] = append(jpegPixels[mode], color.RGBAModel.Convert(decodedJPEG.At(x, y)).(color.RGBA))
				}
			}

			var svgOutput bytes.Buffer
			if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
				t.Fatalf("RenderSVG procedure-backed Separation: %v", err)
			}
			if got := strings.Contains(svgOutput.String(), `image-rendering="optimizeQuality"`); got != interpolate {
				t.Fatalf("SVG interpolation hint present = %v; want %v", got, interpolate)
			}

			var pdfOutput bytes.Buffer
			if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil {
				t.Fatalf("RenderPDF procedure-backed Separation: %v", err)
			}
			if !bytes.HasPrefix(pdfOutput.Bytes(), []byte("%PDF-")) {
				t.Fatal("PDF has invalid header")
			}
			if got := bytes.Contains(pdfOutput.Bytes(), []byte("/Interpolate true")); got != interpolate {
				t.Fatalf("PDF /Interpolate true present = %v; want %v", got, interpolate)
			}
		})
	}

	countDifferent := func(left, right []color.RGBA) int {
		different := 0
		for index := range left {
			if left[index] != right[index] {
				different++
			}
		}
		return different
	}
	if different := countDifferent(pngPixels[0], pngPixels[1]); different == 0 {
		t.Fatal("procedure-backed Separation PNG output is identical with /Interpolate false and true")
	}
	if different := countDifferent(jpegPixels[0], jpegPixels[1]); different == 0 {
		t.Fatal("procedure-backed Separation JPEG output is identical with /Interpolate false and true")
	}
}


// TestRenderEPSImageType1PartialInterpolationKeepsLastCompleteRowOpaque verifies
// that interpolation never samples transparent padding after procedure EOF.
func TestRenderEPSImageType1PartialInterpolationKeepsLastCompleteRowOpaque(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n"+
		"%%BoundingBox: 0 0 1 4\n"+
		"/n 0 def\n"+
		"12 dict dup /ImageType 1 put dup /Width 1 put dup /Height 2 put\n"+
		"dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 -0.5 0 2] put\n"+
		"dup /ColorSpace /DeviceRGB put dup /Interpolate true put\n"+
		"dup /DataSource { n 0 eq { /n 1 def <ff0000> } { <> } ifelse } put image\n"+
		"%%EOF\n")

	var output bytes.Buffer
	if _, err := RenderPNG(source, &output, Options{}); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	decoded, err := png.Decode(bytes.NewReader(output.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	if got := decoded.Bounds().Size(); got != (image.Point{X: 1, Y: 4}) {
		t.Fatalf("PNG dimensions = %v; want 1x4", got)
	}
	for y := 0; y < 4; y++ {
		pixel := color.NRGBAModel.Convert(decoded.At(0, y)).(color.NRGBA)
		if y < 2 {
			if pixel != (color.NRGBA{R: 255, A: 255}) {
				t.Fatalf("complete-row pixel at y=%d = %+v; want opaque red", y, pixel)
			}
			continue
		}
		if pixel.A != 0 {
			t.Fatalf("missing-row pixel at y=%d = %+v; want transparent", y, pixel)
		}
	}

	var svgOutput bytes.Buffer
	if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil { t.Fatalf("RenderSVG: %v", err) }
	var svgDocument svgTestImageDocument
	if err := xml.Unmarshal(svgOutput.Bytes(), &svgDocument); err != nil { t.Fatalf("decode SVG: %v", err) }
	if len(svgDocument.Images) != 1 || !strings.HasPrefix(svgDocument.Images[0].Href, "data:image/png;base64,") { t.Fatalf("SVG embedded images = %d; want one PNG data URI", len(svgDocument.Images)) }
	embeddedPNG, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(svgDocument.Images[0].Href, "data:image/png;base64,"))
	if err != nil { t.Fatalf("decode SVG embedded PNG: %v", err) }
	embeddedImage, err := png.Decode(bytes.NewReader(embeddedPNG))
	if err != nil { t.Fatalf("decode SVG embedded PNG image: %v", err) }
	if got := embeddedImage.Bounds().Size(); got != (image.Point{X: 1, Y: 2}) { t.Fatalf("SVG embedded partial image dimensions = %v; want full 1x2 image geometry", got) }
	if alpha := color.NRGBAModel.Convert(embeddedImage.At(0, 1)).(color.NRGBA).A; alpha != 0 { t.Fatalf("SVG embedded missing-row alpha = %d; want transparent", alpha) }
	if !strings.Contains(svgOutput.String(), `image-rendering="optimizeQuality"`) { t.Fatal("SVG partial image lost its interpolation hint") }

	var pdfOutput bytes.Buffer
	if _, err := RenderPDF(source, &pdfOutput, Options{}); err != nil { t.Fatalf("RenderPDF: %v", err) }
	if !bytes.HasPrefix(pdfOutput.Bytes(), []byte("%PDF-")) { t.Fatal("PDF has invalid header") }
	if !bytes.Contains(pdfOutput.Bytes(), []byte("/Height 2")) { t.Fatal("PDF partial image resource does not preserve full source geometry") }
	if !bytes.Contains(pdfOutput.Bytes(), []byte("/SMask ")) { t.Fatal("PDF partial image does not preserve transparent missing rows with a soft mask") }
	if !bytes.Contains(pdfOutput.Bytes(), []byte("/Interpolate true")) { t.Fatal("PDF partial image lost its interpolation flag") }
}
