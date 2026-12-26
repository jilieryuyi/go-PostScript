// Package raster provides bounded raster surfaces and image encoders for
// PostScript rendering backends.
package raster

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
)

const DefaultMaxPixels int64 = 64 * 1024 * 1024

var (
	ErrInvalidDimensions = errors.New("raster: width and height must be positive")
	ErrImageTooLarge = errors.New("raster: image exceeds configured pixel limit")
	ErrInvalidJPEGQuality = errors.New("raster: JPEG quality must be between 1 and 100")
)

// Surface owns an 8-bit RGBA raster image with an arbitrary device-space origin.
type Surface struct {
	image *image.RGBA
}

// NewSurface allocates a transparent surface, rejecting dimensions that exceed
// DefaultMaxPixels before allocating memory.
func NewSurface(width, height int) (*Surface, error) {
	return NewSurfaceWithLimit(width, height, DefaultMaxPixels)
}

// NewSurfaceWithLimit allocates a transparent surface with an explicit pixel
// budget. A non-positive budget is rejected.
func NewSurfaceWithLimit(width, height int, maxPixels int64) (*Surface, error) {
	return NewSurfaceWithLimitAt(width, height, maxPixels, image.Point{})
}

// NewSurfaceWithLimitAt allocates a bounded transparent surface whose pixel
// coordinates begin at origin. A non-zero origin lets a compact raster retain
// the same global device-space coordinates and sampling phase as a larger
// reference surface without allocating its unselected pixels.
func NewSurfaceWithLimitAt(width, height int, maxPixels int64, origin image.Point) (*Surface, error) {
	if width <= 0 || height <= 0 || maxPixels <= 0 {
		return nil, ErrInvalidDimensions
	}
	maxInt := int64(^uint(0) >> 1)
	minInt := -maxInt - 1
	if int64(width) > maxInt/int64(height) {
		return nil, ErrImageTooLarge
	}
	pixels := int64(width) * int64(height)
	if pixels > maxPixels {
		return nil, ErrImageTooLarge
	}
	// image.NewRGBA stores four bytes per pixel and computes row offsets
	// using int. Bound both the backing allocation and the non-zero rectangle.
	if int64(width) > maxInt/4 {
		return nil, ErrImageTooLarge
	}
	rowBytes := int64(width) * 4
	if int64(height) > maxInt/rowBytes ||
		int64(origin.X) < minInt || int64(origin.Y) < minInt ||
		int64(origin.X) > maxInt-int64(width) || int64(origin.Y) > maxInt-int64(height) {
		return nil, ErrImageTooLarge
	}
	return &Surface{image: image.NewRGBA(image.Rect(origin.X, origin.Y, origin.X+width, origin.Y+height))}, nil
}

// Bounds returns the surface bounds. A nil receiver returns an empty rectangle.
func (s *Surface) Bounds() image.Rectangle {
	if s == nil || s.image == nil {
		return image.Rectangle{}
	}
	return s.image.Bounds()
}

// RGBA exposes the backing image for standard-library drawing operations.
// The returned image is owned by the surface and must not be used concurrently
// with mutation or encoding without external synchronization.
func (s *Surface) RGBA() *image.RGBA {
	if s == nil {
		return nil
	}
	return s.image
}

// Fill replaces every pixel with c.
func (s *Surface) Fill(c color.Color) {
	if s == nil || s.image == nil || c == nil || !validRGBAStorage(s.image) {
		return
	}
	draw.Draw(s.image, s.image.Bounds(), image.NewUniform(c), image.Point{}, draw.Src)
}

func validRGBAStorage(pixels *image.RGBA) bool {
	if pixels == nil || pixels.Bounds().Empty() {
		return false
	}
	bounds := pixels.Bounds()
	width, height := int64(bounds.Dx()), int64(bounds.Dy())
	stride := int64(pixels.Stride)
	maxInt := int64(^uint(0) >> 1)
	if width <= 0 || height <= 0 || stride <= 0 || width > maxInt/4 {
		return false
	}
	rowBytes := width * 4
	if stride < rowBytes || height-1 > (maxInt-rowBytes)/stride {
		return false
	}
	return (height-1)*stride+rowBytes <= int64(len(pixels.Pix))
}

// EncodePNG writes the surface as PNG, preserving its alpha channel.
func (s *Surface) EncodePNG(w io.Writer) error {
	if s == nil || s.image == nil {
		return errors.New("raster: nil surface")
	}
	if w == nil {
		return errors.New("raster: nil PNG writer")
	}
	if !validRGBAStorage(s.image) {
		return errors.New("raster: invalid PNG pixel buffer")
	}
	if err := png.Encode(w, s.image); err != nil {
		return fmt.Errorf("raster: encode PNG: %w", err)
	}
	return nil
}

// EncodeJPEG writes an opaque JPEG. Transparent pixels are composited over
// background; nil selects white. Quality must be in [1, 100].
func (s *Surface) EncodeJPEG(w io.Writer, quality int, background color.Color) error {
	if s == nil || s.image == nil {
		return errors.New("raster: nil surface")
	}
	if w == nil {
		return errors.New("raster: nil JPEG writer")
	}
	if quality < 1 || quality > 100 {
		return ErrInvalidJPEGQuality
	}
	if !validRGBAStorage(s.image) {
		return errors.New("raster: invalid JPEG pixel buffer")
	}
	if background == nil {
		background = color.White
	}
	bounds := s.image.Bounds()
	opaque := image.NewRGBA(bounds)
	draw.Draw(opaque, bounds, image.NewUniform(background), image.Point{}, draw.Src)
	draw.Draw(opaque, bounds, s.image, bounds.Min, draw.Over)
	if err := jpeg.Encode(w, opaque, &jpeg.Options{Quality: quality}); err != nil {
		return fmt.Errorf("raster: encode JPEG: %w", err)
	}
	return nil
}
