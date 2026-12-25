package graphics

import (
	"errors"
	"fmt"
)

// ErrUnsupportedFontMetrics indicates that a font's advance metrics are not
// available in the current built-in metrics catalog.
var ErrUnsupportedFontMetrics = errors.New("graphics: unsupported font metrics")
var ErrInvalidFontMatrix = errors.New("graphics: font matrix must be finite and invertible")

// Adobe StandardEncoding AFM widths (glyph space units) for printable ASCII,
// indexed by byte-32. Extended encodings are intentionally not guessed.
var helveticaASCIIWidths = [...]uint16{
	278, 278, 355, 556, 556, 889, 667, 191, 333, 333,
	389, 584, 278, 333, 278, 278, 556, 556, 556, 556,
	556, 556, 556, 556, 556, 556, 278, 278, 584, 584,
	584, 556, 1015, 667, 667, 722, 722, 667, 611, 778,
	722, 278, 500, 667, 556, 833, 722, 778, 667, 778,
	722, 667, 611, 722, 667, 944, 667, 667, 611, 278,
	278, 278, 469, 556, 333, 556, 556, 500, 556, 556,
	278, 556, 556, 222, 222, 500, 222, 833, 556, 556,
	556, 556, 333, 500, 278, 556, 500, 722, 500, 500,
	500, 334, 260, 334, 584,
}

var timesRomanASCIIWidths = [...]uint16{
	250, 333, 408, 500, 500, 833, 778, 180, 333, 333,
	500, 564, 250, 333, 250, 278, 500, 500, 500, 500,
	500, 500, 500, 500, 500, 500, 278, 278, 564, 564,
	564, 444, 921, 722, 667, 667, 722, 611, 556, 722,
	722, 333, 389, 722, 611, 889, 722, 722, 556, 722,
	667, 556, 611, 722, 722, 944, 722, 722, 611, 333,
	278, 333, 469, 500, 333, 444, 500, 444, 500, 444,
	333, 500, 500, 278, 278, 500, 278, 778, 500, 500,
	500, 500, 333, 389, 278, 500, 500, 722, 500, 500,
	444, 480, 200, 480, 541,
}

// Font describes the selected PostScript font program and its FontMatrix.
// Matrix maps glyph-space coordinates into the current user coordinate system.
// Font values are immutable snapshots; scalefont returns a new value.
type Font struct {
	Name   string
	Matrix Matrix
}

// NewFont constructs a font value after validating its name and FontMatrix.
func NewFont(name string, matrix Matrix) (Font, error) {
	if name == "" {
		return Font{}, fmt.Errorf("graphics: font name must not be empty")
	}
	if !finite(matrix.A, matrix.B, matrix.C, matrix.D, matrix.TX, matrix.TY) {
		return Font{}, ErrInvalidNumber
	}
	determinant := matrix.A*matrix.D - matrix.B*matrix.C
	if !finite(determinant) || determinant == 0 {
		return Font{}, ErrInvalidFontMatrix
	}
	return Font{Name: name, Matrix: matrix}, nil
}

// StringWidth returns the advance vector for data in the four standard
// Courier faces. Courier uses a fixed 600-unit advance for every 8-bit glyph;
// the FontMatrix maps that glyph-space vector into user space. Other standard
// fonts require their AFM metrics and are deliberately rejected rather than
// returning an inaccurate estimate.
func (f Font) StringWidth(data []byte) (Point, error) {
	if _, err := NewFont(f.Name, f.Matrix); err != nil {
		return Point{}, err
	}
	var advance float64
	switch f.Name {
	case "Courier", "Courier-Bold", "Courier-Oblique", "Courier-BoldOblique":
		advance = float64(len(data)) * 600
	case "Helvetica":
		for _, code := range data {
			if code < 32 || code > 126 {
				return Point{}, ErrUnsupportedFontMetrics
			}
			advance += float64(helveticaASCIIWidths[int(code)-32])
		}
	case "Times-Roman":
		for _, code := range data {
			if code < 32 || code > 126 {
				return Point{}, ErrUnsupportedFontMetrics
			}
			advance += float64(timesRomanASCIIWidths[int(code)-32])
		}
	default:
		return Point{}, ErrUnsupportedFontMetrics
	}
	width := Point{X: f.Matrix.A * advance, Y: f.Matrix.B * advance}
	if !finite(width.X, width.Y) {
		return Point{}, ErrInvalidNumber
	}
	return width, nil
}

// Scale returns a font with every FontMatrix component multiplied by scale,
// matching PostScript scalefont semantics without mutating the source font.
func (f Font) Scale(scale float64) (Font, error) {
	if f.Name == "" {
		return Font{}, fmt.Errorf("graphics: invalid zero font")
	}
	if !finite(scale) || scale == 0 {
		return Font{}, ErrInvalidNumber
	}
	matrix := Matrix{
		A: f.Matrix.A * scale, B: f.Matrix.B * scale,
		C: f.Matrix.C * scale, D: f.Matrix.D * scale,
		TX: f.Matrix.TX * scale, TY: f.Matrix.TY * scale,
	}
	return NewFont(f.Name, matrix)
}
