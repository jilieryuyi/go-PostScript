package raster

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"testing"
)

func TestNewSurfaceAndPNGAlphaRoundTrip(t *testing.T) {
	surface, err := NewSurface(2, 1)
	if err != nil { t.Fatal(err) }
	draw.Draw(surface.RGBA(), image.Rect(0, 0, 1, 1), image.NewUniform(color.NRGBA{R: 255, A: 128}), image.Point{}, draw.Src)
	var encoded bytes.Buffer
	if err := surface.EncodePNG(&encoded); err != nil { t.Fatal(err) }
	decoded, err := png.Decode(&encoded)
	if err != nil { t.Fatal(err) }
	if got := decoded.At(0, 0); color.NRGBAModel.Convert(got).(color.NRGBA).A != 128 {
		t.Fatalf("PNG alpha = %d, want 128", color.NRGBAModel.Convert(got).(color.NRGBA).A)
	}
	if got := decoded.Bounds(); got != image.Rect(0, 0, 2, 1) { t.Fatalf("PNG bounds = %v", got) }
}

func TestEncodeJPEGCompositesTransparentPixels(t *testing.T) {
	surface, err := NewSurface(2, 2)
	if err != nil { t.Fatal(err) }
	var encoded bytes.Buffer
	if err := surface.EncodeJPEG(&encoded, 100, nil); err != nil { t.Fatal(err) }
	decoded, err := jpeg.Decode(&encoded)
	if err != nil { t.Fatal(err) }
	got := color.NRGBAModel.Convert(decoded.At(0, 0)).(color.NRGBA)
	if got.R < 245 || got.G < 245 || got.B < 245 { t.Fatalf("transparent pixel did not composite to white: %+v", got) }
}

func TestSurfaceRejectsInvalidAndExcessiveDimensions(t *testing.T) {
	for _, tc := range []struct{name string; width,height int; limit int64; want error}{
		{"zero width", 0, 1, 10, ErrInvalidDimensions},
		{"negative height", 1, -1, 10, ErrInvalidDimensions},
		{"zero budget", 1, 1, 0, ErrInvalidDimensions},
		{"over budget", 4, 4, 15, ErrImageTooLarge},
		{"pixel multiplication overflow", int(^uint(0) >> 1), 2, 1<<63 - 1, ErrImageTooLarge},
		{"row byte size overflow", int(^uint(0)>>1)/4 + 1, 1, 1<<63 - 1, ErrImageTooLarge},
		{"total byte size overflow", 1, int(^uint(0)>>1)/4 + 1, 1<<63 - 1, ErrImageTooLarge},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewSurfaceWithLimit(tc.width, tc.height, tc.limit); !errors.Is(err, tc.want) { t.Fatalf("error = %v, want %v", err, tc.want) }
		})
	}
}

func TestSurfaceEncodingValidation(t *testing.T) {
	var nilSurface *Surface
	if err := nilSurface.EncodePNG(&bytes.Buffer{}); err == nil { t.Fatal("nil PNG surface accepted") }
	if err := nilSurface.EncodeJPEG(&bytes.Buffer{}, 80, nil); err == nil { t.Fatal("nil JPEG surface accepted") }
	surface, err := NewSurface(1, 1)
	if err != nil { t.Fatal(err) }
	if err := surface.EncodePNG(nil); err == nil { t.Fatal("nil PNG writer accepted") }
	if err := surface.EncodeJPEG(nil, 80, nil); err == nil { t.Fatal("nil JPEG writer accepted") }
	for _, quality := range []int{0, 101} {
		if err := surface.EncodeJPEG(&bytes.Buffer{}, quality, color.Black); !errors.Is(err, ErrInvalidJPEGQuality) { t.Fatalf("quality %d error = %v", quality, err) }
	}
}


func TestEncodeJPEGCompositesPartialAlphaOverRequestedBackground(t *testing.T) {
	background := color.RGBA{R: 19, G: 207, B: 91, A: 255}
	foreground := color.NRGBA{R: 231, G: 43, B: 117}
	abs := func(value int) int {
		if value < 0 {
			return -value
		}
		return value
	}

	for _, alpha := range []uint8{0, 128, 255} {
		t.Run(fmt.Sprintf("alpha_%d", alpha), func(t *testing.T) {
			surface, err := NewSurface(16, 16)
			if err != nil {
				t.Fatalf("NewSurface: %v", err)
			}
			foreground.A = alpha
			surface.Fill(foreground)

			var encoded bytes.Buffer
			if err := surface.EncodeJPEG(&encoded, 100, background); err != nil {
				t.Fatalf("EncodeJPEG: %v", err)
			}
			decoded, err := jpeg.Decode(bytes.NewReader(encoded.Bytes()))
			if err != nil {
				t.Fatalf("decode JPEG: %v", err)
			}

			blend := func(source, backdrop uint8) uint8 {
				return uint8((int(source)*int(alpha) + int(backdrop)*(255-int(alpha)) + 127) / 255)
			}
			want := color.RGBA{
				R: blend(foreground.R, background.R),
				G: blend(foreground.G, background.G),
				B: blend(foreground.B, background.B),
				A: 255,
			}
			got := color.RGBAModel.Convert(decoded.At(8, 8)).(color.RGBA)
			if got.A != 255 || abs(int(got.R)-int(want.R)) > 4 ||
				abs(int(got.G)-int(want.G)) > 4 || abs(int(got.B)-int(want.B)) > 4 {
				t.Fatalf("JPEG pixel = %+v; want composite %+v (tolerance 4)", got, want)
			}
		})
	}
}


func TestEncodeJPEGTreatsTranslucentBackgroundAsOpaque(t *testing.T) {
	background := color.NRGBA{R: 20, G: 180, B: 70, A: 64}
	foreground := color.NRGBA{R: 220, G: 40, B: 100, A: 128}
	abs := func(value int) int {
		if value < 0 {
			return -value
		}
		return value
	}
	for _, alpha := range []uint8{0, 128, 255} {
		t.Run(fmt.Sprintf("foreground_alpha_%d", alpha), func(t *testing.T) {
			surface, err := NewSurface(16, 16)
			if err != nil {
				t.Fatalf("NewSurface: %v", err)
			}
			foreground.A = alpha
			surface.Fill(foreground)

			var encoded bytes.Buffer
			if err := surface.EncodeJPEG(&encoded, 100, background); err != nil {
				t.Fatalf("EncodeJPEG: %v", err)
			}
			decoded, err := jpeg.Decode(bytes.NewReader(encoded.Bytes()))
			if err != nil {
				t.Fatalf("decode JPEG: %v", err)
			}
			blend := func(source, backdrop uint8) uint8 {
				return uint8((int(source)*int(alpha) + int(backdrop)*(255-int(alpha)) + 127) / 255)
			}
			want := color.RGBA{
				R: blend(foreground.R, background.R),
				G: blend(foreground.G, background.G),
				B: blend(foreground.B, background.B),
				A: 255,
			}
			got := color.RGBAModel.Convert(decoded.At(8, 8)).(color.RGBA)
			if got.A != 255 || abs(int(got.R)-int(want.R)) > 4 ||
				abs(int(got.G)-int(want.G)) > 4 || abs(int(got.B)-int(want.B)) > 4 {
				t.Fatalf("JPEG pixel = %+v; want opaque composite %+v (tolerance 4)", got, want)
			}
		})
	}
}


func TestPNGPreservesAlphaWhileJPEGFlattensOverWhite(t *testing.T) {
	surface, err := NewSurface(24, 8)
	if err != nil {
		t.Fatalf("NewSurface: %v", err)
	}
	foreground := color.NRGBA{R: 40, G: 120, B: 220}
	alphas := []uint8{0, 128, 255}
	for block, alpha := range alphas {
		foreground.A = alpha
		for y := 0; y < 8; y++ {
			for x := block * 8; x < (block+1)*8; x++ {
				surface.RGBA().Set(x, y, foreground)
			}
		}
	}

	var pngOutput bytes.Buffer
	if err := surface.EncodePNG(&pngOutput); err != nil {
		t.Fatalf("EncodePNG: %v", err)
	}
	decodedPNG, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	for block, alpha := range alphas {
		got := color.NRGBAModel.Convert(decodedPNG.At(block*8+4, 4)).(color.NRGBA)
		source := color.NRGBA{R: foreground.R, G: foreground.G, B: foreground.B, A: alpha}
		want := color.NRGBAModel.Convert(color.RGBAModel.Convert(source)).(color.NRGBA)
		if got != want {
			t.Errorf("PNG alpha sample for alpha %d = %+v; want %+v", alpha, got, want)
		}
	}

	var jpegOutput bytes.Buffer
	if err := surface.EncodeJPEG(&jpegOutput, 100, nil); err != nil {
		t.Fatalf("EncodeJPEG: %v", err)
	}
	decodedJPEG, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
	if err != nil {
		t.Fatalf("decode JPEG: %v", err)
	}
	for block, alpha := range alphas {
		blend := func(source uint8) uint8 {
			return uint8((int(source)*int(alpha) + 255*(255-int(alpha)) + 127) / 255)
		}
		want := color.RGBA{R: blend(foreground.R), G: blend(foreground.G), B: blend(foreground.B), A: 255}
		got := color.RGBAModel.Convert(decodedJPEG.At(block*8+4, 4)).(color.RGBA)
		if got.A != 255 || absChannel(int(got.R)-int(want.R)) > 10 ||
			absChannel(int(got.G)-int(want.G)) > 10 ||
			absChannel(int(got.B)-int(want.B)) > 10 {
			t.Errorf("JPEG alpha sample for alpha %d = %+v; want white composite %+v (tolerance 10)",
				alpha, got, want)
		}
	}
}

func TestSurfaceEncodingRejectsInvalidPixelStorage(t *testing.T) {
	tests := []struct {
		name   string
		pixels *image.RGBA
	}{
		{
			name: "stride shorter than row",
			pixels: &image.RGBA{
				Pix:    make([]byte, 8),
				Stride: 4,
				Rect:   image.Rect(0, 0, 2, 1),
			},
		},
		{
			name: "truncated pixel storage",
			pixels: &image.RGBA{
				Pix:    make([]byte, 12),
				Stride: 8,
				Rect:   image.Rect(0, 0, 2, 2),
			},
		},
		{
			name: "negative stride",
			pixels: &image.RGBA{
				Pix:    make([]byte, 8),
				Stride: -8,
				Rect:   image.Rect(0, 0, 2, 1),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			surface := &Surface{image: tt.pixels}
			if err := surface.EncodePNG(&bytes.Buffer{}); err == nil {
				t.Fatal("EncodePNG accepted invalid pixel storage")
			}
			if err := surface.EncodeJPEG(&bytes.Buffer{}, 80, nil); err == nil {
				t.Fatal("EncodeJPEG accepted invalid pixel storage")
			}
		})
	}
}

func TestSurfaceFillIgnoresInvalidPixelStorage(t *testing.T) {
	tests := []struct {
		name   string
		pixels *image.RGBA
	}{
		{
			name: "undersized stride",
			pixels: &image.RGBA{
				Pix:    []byte{1, 2, 3, 4},
				Stride: 3,
				Rect:   image.Rect(0, 0, 1, 1),
			},
		},
		{
			name: "truncated storage",
			pixels: &image.RGBA{
				Pix:    []byte{1, 2, 3, 4},
				Stride: 8,
				Rect:   image.Rect(0, 0, 2, 1),
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			before := append([]byte(nil), tt.pixels.Pix...)
			surface := &Surface{image: tt.pixels}
			surface.Fill(color.White)
			if !bytes.Equal(tt.pixels.Pix, before) {
				t.Fatalf("Fill modified invalid pixel storage: got %v, want %v", tt.pixels.Pix, before)
			}
		})
	}
}

func TestSurfaceZeroValueAndNilReceiverLifecycle(t *testing.T) {
	var nilSurface *Surface
	var zero Surface
	for _, tc := range []struct {
		name    string
		surface *Surface
	}{
		{name: "nil receiver", surface: nilSurface},
		{name: "zero value", surface: &zero},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.surface.Bounds(); !got.Empty() {
				t.Fatalf("Bounds() = %v, want empty bounds", got)
			}
			if got := tc.surface.RGBA(); got != nil {
				t.Fatalf("RGBA() = %v, want nil", got)
			}
			// Fill has no error return; invalid lifecycle states must remain a
			// harmless no-op rather than panic.
			tc.surface.Fill(color.Black)
			if err := tc.surface.EncodePNG(&bytes.Buffer{}); err == nil {
				t.Fatal("EncodePNG accepted an uninitialized surface")
			}
			if err := tc.surface.EncodeJPEG(&bytes.Buffer{}, 80, nil); err == nil {
				t.Fatal("EncodeJPEG accepted an uninitialized surface")
			}
		})
	}
}

func TestSurfaceFillIgnoresNilColor(t *testing.T) {
	surface, err := NewSurface(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	surface.Fill(color.NRGBA{R: 30, G: 60, B: 90, A: 255})
	before := append([]byte(nil), surface.RGBA().Pix...)
	surface.Fill(nil)
	if !bytes.Equal(surface.RGBA().Pix, before) {
		t.Fatalf("Fill(nil) changed pixels: got %v, want %v", surface.RGBA().Pix, before)
	}
}


func TestNewSurfaceWithBoundsPreservesDeviceOrigin(t *testing.T) {
	bounds := image.Rect(17, 29, 21, 32)
	surface, err := NewSurfaceWithBounds(bounds, 12)
	if err != nil {
		t.Fatalf("NewSurfaceWithBounds: %v", err)
	}
	if got := surface.Bounds(); got != bounds {
		t.Fatalf("surface bounds = %v, want %v", got, bounds)
	}
	surface.RGBA().SetRGBA(17, 29, color.RGBA{R: 12, G: 34, B: 56, A: 255})
	var encoded bytes.Buffer
	if err := surface.EncodePNG(&encoded); err != nil {
		t.Fatalf("EncodePNG: %v", err)
	}
	decoded, err := png.Decode(bytes.NewReader(encoded.Bytes()))
	if err != nil {
		t.Fatalf("decode PNG: %v", err)
	}
	if got := decoded.Bounds(); got != image.Rect(0, 0, 4, 3) {
		t.Fatalf("encoded PNG bounds = %v, want %v", got, image.Rect(0, 0, 4, 3))
	}
	if got := color.RGBAModel.Convert(decoded.At(0, 0)).(color.RGBA); got != (color.RGBA{R: 12, G: 34, B: 56, A: 255}) {
		t.Fatalf("encoded first pixel = %+v", got)
	}
}

func TestNewSurfaceWithBoundsEnforcesPixelLimitAndRejectsEmptyBounds(t *testing.T) {
	if _, err := NewSurfaceWithBounds(image.Rect(10, 10, 14, 14), 15); !errors.Is(err, ErrImageTooLarge) {
		t.Fatalf("over-budget bounds error = %v, want %v", err, ErrImageTooLarge)
	}
	if _, err := NewSurfaceWithBounds(image.Rect(4, 4, 4, 8), 10); !errors.Is(err, ErrInvalidDimensions) {
		t.Fatalf("empty bounds error = %v, want %v", err, ErrInvalidDimensions)
	}
}

type silentShortWriter struct{}

func (silentShortWriter) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	return len(p) - 1, nil
}

func TestJPEGEncoderRejectsSilentShortWrites(t *testing.T) {
	surface, err := NewSurface(8, 8)
	if err != nil {
		t.Fatalf("NewSurface: %v", err)
	}
	surface.Fill(color.RGBA{R: 20, G: 80, B: 160, A: 255})
	err = surface.EncodeJPEG(silentShortWriter{}, 90, color.White)
	if !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("EncodeJPEG error = %v, want %v", err, io.ErrShortWrite)
	}
}

func TestEncodeJPEGPreservesLargeHighChromaRegions(t *testing.T) {
	// JPEG uses 8x8 DCT blocks and 4:2:0 chroma subsampling. Keep each
	// saturated color in an 8x8 region so the test measures color fidelity
	// away from block boundaries instead of requiring lossless 4x4 pixels.
	surface, err := NewSurface(16, 16)
	if err != nil {
		t.Fatalf("NewSurface: %v", err)
	}
	palette := []color.RGBA{
		{R: 255, A: 255},
		{G: 255, A: 255},
		{B: 255, A: 255},
		{R: 255, G: 255, A: 255},
	}
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			surface.RGBA().SetRGBA(x, y, palette[(y/8)*2+x/8])
		}
	}

	var encoded bytes.Buffer
	if err := surface.EncodeJPEG(&encoded, 100, color.White); err != nil {
		t.Fatalf("EncodeJPEG: %v", err)
	}
	decoded, err := jpeg.Decode(bytes.NewReader(encoded.Bytes()))
	if err != nil {
		t.Fatalf("decode JPEG: %v", err)
	}
	if decoded.Bounds().Size() != image.Pt(16, 16) {
		t.Fatalf("decoded JPEG bounds = %v, want 16x16", decoded.Bounds())
	}
	for _, sample := range []struct {
		point image.Point
		color color.RGBA
	}{
		{image.Pt(4, 4), palette[0]},
		{image.Pt(12, 4), palette[1]},
		{image.Pt(4, 12), palette[2]},
		{image.Pt(12, 12), palette[3]},
	} {
		got := color.RGBAModel.Convert(decoded.At(sample.point.X, sample.point.Y)).(color.RGBA)
		if absChannel(int(got.R)-int(sample.color.R)) > 45 ||
			absChannel(int(got.G)-int(sample.color.G)) > 45 ||
			absChannel(int(got.B)-int(sample.color.B)) > 45 {
			t.Errorf("JPEG sample at %v = %+v; want %+v within 45 levels", sample.point, got, sample.color)
		}
	}
}

func absChannel(value int) int {
	if value < 0 {
		return -value
	}
	return value
}
