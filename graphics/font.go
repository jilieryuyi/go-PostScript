package graphics

import (
	"errors"
	"fmt"
)

// ErrUnsupportedFontMetrics indicates that a font's advance metrics are not
// available in the current built-in metrics catalog.
var ErrUnsupportedFontMetrics = errors.New("graphics: unsupported font metrics")
var ErrInvalidFontMatrix = errors.New("graphics: font matrix must be finite and invertible")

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
	// Font is an exported value and may be constructed without NewFont. Reuse
	// the constructor's invariants here so malformed or singular matrices
	// cannot silently produce plausible-looking text advances.
	if _, err := NewFont(f.Name, f.Matrix); err != nil {
		if errors.Is(err, ErrInvalidFontMatrix) || errors.Is(err, ErrInvalidNumber) {
			return Point{}, err
		}
		return Point{}, err
	}
	switch f.Name {
	case "Courier", "Courier-Bold", "Courier-Oblique", "Courier-BoldOblique":
	default:
		return Point{}, ErrUnsupportedFontMetrics
	}
	if f.Name == "" || !finite(f.Matrix.A, f.Matrix.B, f.Matrix.C, f.Matrix.D, f.Matrix.TX, f.Matrix.TY) {
		return Point{}, ErrInvalidNumber
	}
	advance := float64(len(data)) * 600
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
