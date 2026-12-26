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

// Surface owns an 8-bit RGBA raster image whose bounds may retain an absolute device-space origin.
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
	if width <= 0 || height <= 0 || maxPixels <= 0 {
		return nil, ErrInvalidDimensions
	}
	maxInt := int64(^uint(0) >> 1)
	if int64(width) > maxInt/int64(height) {
		return nil, ErrImageTooLarge
	}
	pixels := int64(width) * int64(height)
	if pixels > maxPixels {
		return nil, ErrImageTooLarge
	}
	// image.NewRGBA stores four bytes per pixel and computes row offsets
	// using int. Bound the complete backing allocation before constructing it.
	if int64(width) > maxInt/4 {
		return nil, ErrImageTooLarge
	}
	rowBytes := int64(width) * 4
	if int64(height) > maxInt/rowBytes {
		return nil, ErrImageTooLarge
	}
	return NewSurfaceWithBounds(image.Rect(0, 0, width, height), maxPixels)
}

// NewSurfaceWithBounds allocates a surface whose image bounds retain an absolute
// device-space origin. The backing allocation is still limited by width*height.
func NewSurfaceWithBounds(bounds image.Rectangle, maxPixels int64) (*Surface, error) {
	if bounds.Empty() || maxPixels <= 0 {
		return nil, ErrInvalidDimensions
	}
	maxInt := int64(^uint(0) >> 1)
	minX, maxX := int64(bounds.Min.X), int64(bounds.Max.X)
	minY, maxY := int64(bounds.Min.Y), int64(bounds.Max.Y)
	if maxX <= minX || maxY <= minY {
		return nil, ErrInvalidDimensions
	}
	if (minX < 0 && maxX > maxInt+minX) ||
		(minY < 0 && maxY > maxInt+minY) {
		return nil, ErrImageTooLarge
	}
	width64, height64 := maxX-minX, maxY-minY
	if width64 > maxInt/height64 || width64*height64 > maxPixels ||
		width64 > maxInt/4 || height64 > maxInt/(width64*4) {
		return nil, ErrImageTooLarge
	}
	return &Surface{image: image.NewRGBA(bounds)}, nil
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

// shortWriteDetectingWriter converts a short write without an error into
// io.ErrShortWrite, as required by the io.Writer contract.
type shortWriteDetectingWriter struct {
	io.Writer
	shortWrite bool
}

func (w *shortWriteDetectingWriter) Write(p []byte) (int, error) {
	n, err := w.Writer.Write(p)
	if n < len(p) && err == nil {
		w.shortWrite = true
		err = io.ErrShortWrite
	}
	return n, err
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
	// The PNG encoder may issue writes that a non-conforming destination
	// reports as short (n < len(p), err == nil). Enforce the io.Writer
	// contract here so callers never mistake a truncated PNG for success.
	destination := &shortWriteDetectingWriter{Writer: w}
	if err := png.Encode(destination, s.image); err != nil {
		return fmt.Errorf("raster: encode PNG: %w", err)
	}
	// Some encoder write paths may not propagate a destination's invalid
	// short count. Retain the observation independently of the returned
	// error so a truncated stream can never be reported as successful.
	if destination.shortWrite {
		return fmt.Errorf("raster: encode PNG: %w", io.ErrShortWrite)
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
	// Preserve chroma at pixel boundaries. The standard encoder converts
	// RGBA input to 4:2:0 YCbCr, averaging chroma over 2x2 blocks. That is
	// especially destructive for small PostScript graphics with adjacent
	// saturated colors (for example, tiny rotated or sheared colorimage
	// samples). Supplying 4:4:4 YCbCr avoids spatial chroma bleeding while
	// retaining ordinary lossy JPEG/DCT behavior.
	ycbcr := image.NewYCbCr(bounds, image.YCbCrSubsampleRatio444)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			pixel := opaque.RGBAAt(x, y)
			y, cb, cr := color.RGBToYCbCr(pixel.R, pixel.G, pixel.B)
			yIndex := ycbcr.YOffset(x, y)
			cIndex := ycbcr.COffset(x, y)
			ycbcr.Y[yIndex] = y
			ycbcr.Cb[cIndex] = cb
			ycbcr.Cr[cIndex] = cr
		}
	}
	if err := jpeg.Encode(w, ycbcr, &jpeg.Options{Quality: quality}); err != nil {
		return fmt.Errorf("raster: encode JPEG: %w", err)
	}
	return nil
}
