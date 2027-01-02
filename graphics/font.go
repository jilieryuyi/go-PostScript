package graphics

import (
	"errors"
	"fmt"
	"unicode"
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

// Adobe Core 14 AFM widths, glyph-space units, StandardEncoding printable ASCII.
var helveticaBoldASCIIWidths = [...]uint16{
	278, 333, 474, 556, 556, 889, 722, 278, 333, 333,
	389, 584, 278, 333, 278, 278, 556, 556, 556, 556,
	556, 556, 556, 556, 556, 556, 333, 333, 584, 584,
	584, 611, 975, 722, 722, 722, 722, 667, 611, 778,
	722, 278, 556, 722, 611, 833, 722, 778, 667, 778,
	722, 667, 611, 722, 667, 944, 667, 667, 611, 333,
	278, 333, 584, 556, 278, 556, 611, 556, 611, 556,
	333, 611, 611, 278, 278, 556, 278, 889, 611, 611,
	611, 611, 389, 556, 333, 611, 556, 778, 556, 556,
	500, 389, 280, 389, 584,
}

// Adobe Core 14 AFM widths, glyph-space units, StandardEncoding printable ASCII.
var helveticaObliqueASCIIWidths = [...]uint16{
	278, 278, 355, 556, 556, 889, 667, 222, 333, 333,
	389, 584, 278, 333, 278, 278, 556, 556, 556, 556,
	556, 556, 556, 556, 556, 556, 278, 278, 584, 584,
	584, 556, 1015, 667, 667, 722, 722, 667, 611, 778,
	722, 278, 500, 667, 556, 833, 722, 778, 667, 778,
	722, 667, 611, 722, 667, 944, 667, 667, 611, 278,
	278, 278, 469, 556, 222, 556, 556, 500, 556, 556,
	278, 556, 556, 222, 222, 500, 222, 833, 556, 556,
	556, 556, 333, 500, 278, 556, 500, 722, 500, 500,
	500, 334, 260, 334, 584,
}

// Adobe Core 14 AFM widths, glyph-space units, StandardEncoding printable ASCII.
var helveticaBoldObliqueASCIIWidths = [...]uint16{
	278, 333, 474, 556, 556, 889, 722, 278, 333, 333,
	389, 584, 278, 333, 278, 278, 556, 556, 556, 556,
	556, 556, 556, 556, 556, 556, 333, 333, 584, 584,
	584, 611, 975, 722, 722, 722, 722, 667, 611, 778,
	722, 278, 556, 722, 611, 833, 722, 778, 667, 778,
	722, 667, 611, 722, 667, 944, 667, 667, 611, 333,
	278, 333, 584, 556, 278, 556, 611, 556, 611, 556,
	333, 611, 611, 278, 278, 556, 278, 889, 611, 611,
	611, 611, 389, 556, 333, 611, 556, 778, 556, 556,
	500, 389, 280, 389, 584,
}

// Adobe Core 14 AFM widths, glyph-space units, StandardEncoding printable ASCII.
var timesBoldASCIIWidths = [...]uint16{
	250, 333, 555, 500, 500, 1000, 833, 333, 333, 333,
	500, 570, 250, 333, 250, 278, 500, 500, 500, 500,
	500, 500, 500, 500, 500, 500, 333, 333, 570, 570,
	570, 500, 930, 722, 667, 722, 722, 667, 611, 778,
	778, 389, 500, 778, 667, 944, 722, 778, 611, 778,
	722, 556, 667, 722, 722, 1000, 722, 722, 667, 333,
	278, 333, 581, 500, 333, 500, 556, 444, 556, 444,
	333, 500, 556, 278, 333, 556, 278, 833, 556, 500,
	556, 556, 444, 389, 333, 556, 500, 722, 500, 500,
	444, 394, 220, 394, 520,
}

// Adobe Core 14 AFM widths, glyph-space units, StandardEncoding printable ASCII.
var timesItalicASCIIWidths = [...]uint16{
	250, 333, 420, 500, 500, 833, 778, 333, 333, 333,
	500, 675, 250, 333, 250, 278, 500, 500, 500, 500,
	500, 500, 500, 500, 500, 500, 333, 333, 675, 675,
	675, 500, 920, 611, 611, 667, 722, 611, 611, 722,
	722, 333, 444, 667, 556, 833, 667, 722, 611, 722,
	611, 500, 556, 722, 611, 833, 611, 556, 556, 389,
	278, 389, 422, 500, 333, 500, 500, 444, 500, 444,
	278, 500, 500, 278, 278, 444, 278, 722, 500, 500,
	500, 500, 389, 389, 278, 500, 444, 667, 444, 444,
	389, 400, 275, 400, 541,
}

// Adobe Core 14 AFM widths, glyph-space units, StandardEncoding printable ASCII.
var timesBoldItalicASCIIWidths = [...]uint16{
	250, 389, 555, 500, 500, 833, 778, 333, 333, 333,
	500, 570, 250, 333, 250, 278, 500, 500, 500, 500,
	500, 500, 500, 500, 500, 500, 333, 333, 570, 570,
	570, 500, 832, 667, 667, 667, 722, 667, 667, 722,
	778, 389, 500, 667, 611, 889, 722, 722, 611, 722,
	667, 556, 611, 722, 667, 889, 667, 611, 611, 333,
	278, 333, 570, 500, 333, 500, 500, 444, 500, 444,
	333, 500, 556, 278, 278, 500, 278, 778, 556, 500,
	500, 500, 389, 389, 278, 556, 444, 667, 500, 444,
	389, 348, 220, 348, 570,
}

// Font describes the selected PostScript font program and its FontMatrix.
// Matrix maps glyph-space coordinates into the current user coordinate system.
// Font values are immutable snapshots; scalefont returns a new value.
type Font struct {
	Name   string
	Matrix Matrix
	// Encoding maps each input byte to a PostScript glyph name. Empty names are .notdef.
	Encoding [256]string
	// EncodingSet distinguishes an explicit all-.notdef encoding from a zero-value Font.
	EncodingSet bool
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
	encoding := standardEncodingGlyphNames
	switch name {
	case "Symbol":
		for code, glyphName := range symbolEncodingGlyphNames { encoding[int(code)] = glyphName }
	case "ZapfDingbats":
		for code, glyphName := range zapfDingbatsEncodingGlyphNames { encoding[int(code)] = glyphName }
	}
	return Font{Name: name, Matrix: matrix, Encoding: encoding, EncodingSet: true}, nil
}

// Core14BaseFont resolves common PostScript font aliases to the closest
// built-in PDF base font. The aliases are metric substitutions, not claims
// that the source font program or its exact metrics are embedded.
func Core14BaseFont(name string) (string, bool) {
	switch name {
	case "Symbol", "ZapfDingbats":
		return name, true
	case "Courier", "Courier-Bold", "Courier-Oblique", "Courier-BoldOblique",
		"Helvetica", "Helvetica-Bold", "Helvetica-Oblique", "Helvetica-BoldOblique",
		"Times-Roman", "Times-Bold", "Times-Italic", "Times-BoldItalic":
		return name, true
	case "NimbusSans-Regular":
		return "Helvetica", true
	case "NimbusSans-Bold":
		return "Helvetica-Bold", true
	case "NimbusSans-Italic":
		return "Helvetica-Oblique", true
	case "NimbusSans-BoldItalic":
		return "Helvetica-BoldOblique", true
	case "NimbusRoman-Regular":
		return "Times-Roman", true
	case "NimbusRoman-Bold":
		return "Times-Bold", true
	case "NimbusRoman-Italic":
		return "Times-Italic", true
	case "NimbusRoman-BoldItalic":
		return "Times-BoldItalic", true
	case "NimbusMonoPS-Regular":
		return "Courier", true
	case "NimbusMonoPS-Bold":
		return "Courier-Bold", true
	case "NimbusMonoPS-Italic":
		return "Courier-Oblique", true
	case "NimbusMonoPS-BoldItalic":
		return "Courier-BoldOblique", true
	case "Arial", "ArialMT":
		return "Helvetica", true
	case "Arial-Bold", "Arial-BoldMT":
		return "Helvetica-Bold", true
	case "Arial-Italic", "Arial-ItalicMT":
		return "Helvetica-Oblique", true
	case "Arial-BoldItalic", "Arial-BoldItalicMT":
		return "Helvetica-BoldOblique", true
	case "TimesNewRoman", "TimesNewRomanPSMT":
		return "Times-Roman", true
	case "TimesNewRomanPS-BoldMT":
		return "Times-Bold", true
	case "TimesNewRomanPS-ItalicMT":
		return "Times-Italic", true
	case "TimesNewRomanPS-BoldItalicMT":
		return "Times-BoldItalic", true
	case "CourierNew", "CourierNewPSMT":
		return "Courier", true
	case "CourierNewPS-BoldMT":
		return "Courier-Bold", true
	case "CourierNewPS-ItalicMT":
		return "Courier-Oblique", true
	case "CourierNewPS-BoldItalicMT":
		return "Courier-BoldOblique", true
	// Liberation fonts are metrically compatible substitutes for the
	// corresponding Arial, Times New Roman, and Courier families.
	case "LiberationSans", "LiberationSans-Regular":
		return "Helvetica", true
	case "LiberationSans-Bold":
		return "Helvetica-Bold", true
	case "LiberationSans-Italic":
		return "Helvetica-Oblique", true
	case "LiberationSans-BoldItalic":
		return "Helvetica-BoldOblique", true
	case "LiberationSerif", "LiberationSerif-Regular":
		return "Times-Roman", true
	case "LiberationSerif-Bold":
		return "Times-Bold", true
	case "LiberationSerif-Italic":
		return "Times-Italic", true
	case "LiberationSerif-BoldItalic":
		return "Times-BoldItalic", true
	case "LiberationMono", "LiberationMono-Regular":
		return "Courier", true
	case "LiberationMono-Bold":
		return "Courier-Bold", true
	case "LiberationMono-Italic":
		return "Courier-Oblique", true
	case "LiberationMono-BoldItalic":
		return "Courier-BoldOblique", true
	default:
		return "", false
	}
}

// rasterLigatureMask returns compact five-by-seven masks for common StandardEncoding ligatures.
// These masks preserve a recognizable fi/fl shape instead of painting the generic '?' fallback.
func rasterLigatureMask(glyphName string) [7]byte {
	switch glyphName {
	case "fi":
		return [7]byte{0b01110, 0b00100, 0b11110, 0b00100, 0b00101, 0b00101, 0b00111}
	case "fl":
		return [7]byte{0b01110, 0b00100, 0b11110, 0b00100, 0b00100, 0b00100, 0b00111}
	case "AE":
		return [7]byte{0b01110, 0b10001, 0b11111, 0b10001, 0b11111, 0b10001, 0b10001}
	case "OE":
		return [7]byte{0b01110, 0b10001, 0b10001, 0b11111, 0b10000, 0b10001, 0b01110}
	case "ae":
		return [7]byte{0, 0b01110, 0b00001, 0b01111, 0b10001, 0b11111, 0}
	case "oe":
		return [7]byte{0, 0b01110, 0b10001, 0b10001, 0b11111, 0b10000, 0b01111}
	case "germandbls":
		return [7]byte{0b01100, 0b01010, 0b01010, 0b01100, 0b01010, 0b01010, 0b01100}
	default:
		return [7]byte{}
	}
}

// rasterSpecialGlyphMask returns dedicated compact masks for symbols whose
// visual form is poorly represented by a single ASCII fallback character.
func rasterSpecialGlyphMask(glyphName string) [7]byte {
	switch glyphName {
	case "dotlessi":
		return [7]byte{0, 0, 0b01100, 0b00100, 0b00100, 0b00100, 0b01110}
	case "Euro":
		return [7]byte{0b01110, 0b10000, 0b11110, 0b11111, 0b11110, 0b10000, 0b01110}
	case "endash":
		return [7]byte{0, 0, 0, 0b01110, 0, 0, 0}
	case "emdash":
		return [7]byte{0, 0, 0b11111, 0b11111, 0b11111, 0, 0}
	case "minus":
		return [7]byte{0, 0, 0, 0b11111, 0, 0, 0}
	case "quoteleft":
		return [7]byte{0b00110, 0b00100, 0b01000, 0, 0, 0, 0}
	case "quoteright":
		return [7]byte{0b01100, 0b00100, 0b00010, 0, 0, 0, 0}
	case "quotedblleft":
		return [7]byte{0b01010, 0b01010, 0b10100, 0, 0, 0, 0}
	case "quotedblright":
		return [7]byte{0b10100, 0b01010, 0b01010, 0, 0, 0, 0}
	case "quotesinglbase":
		return [7]byte{0, 0, 0, 0, 0b00100, 0b01000, 0b01000}
	case "quotedblbase":
		return [7]byte{0, 0, 0, 0, 0b01010, 0b10100, 0b10100}

	case "copyright":
		return [7]byte{0b01110, 0b10001, 0b10111, 0b10100, 0b10111, 0b10001, 0b01110}
	case "registered":
		return [7]byte{0b01110, 0b10001, 0b10110, 0b10100, 0b10110, 0b10001, 0b01110}
	case "trademark":
		return [7]byte{0b11111, 0b01010, 0b01010, 0b01010, 0b01010, 0b01010, 0b01010}
	case "bullet":
		return [7]byte{0, 0, 0, 0b01110, 0b01110, 0, 0}
	case "ellipsis":
		return [7]byte{0, 0, 0, 0, 0, 0b10101, 0}
	case "degree":
		return [7]byte{0b00110, 0b01001, 0b01001, 0b00110}
	case "plusminus":
		return [7]byte{0, 0b00100, 0b00100, 0b11111, 0b00100, 0b11111, 0}
	case "multiply":
		return [7]byte{0b10001, 0b01010, 0b00100, 0b01010, 0b10001}
	case "divide":
		return [7]byte{0b00100, 0, 0b11111, 0, 0b00100}
	case "lessequal":
		return [7]byte{0b01000, 0b00100, 0b00010, 0b00100, 0b01000, 0b11111}
	case "greaterequal":
		return [7]byte{0b00010, 0b00100, 0b01000, 0b00100, 0b00010, 0b11111}
	case "logicalnot":
		return [7]byte{0b11111, 0b10000, 0b10000, 0b10000, 0, 0, 0}
	case "onesuperior":
		return [7]byte{0b00100, 0b01100, 0b00100, 0b00100, 0b00100, 0b01110, 0}
	case "twosuperior":
		return [7]byte{0b01110, 0b10001, 0b00010, 0b00100, 0b01000, 0b11111, 0}
	case "threesuperior":
		return [7]byte{0b11110, 0b00001, 0b00110, 0b00001, 0b00001, 0b11110, 0}
	case "onequarter":
		return [7]byte{0b10000, 0b10000, 0b10100, 0b01000, 0b00100, 0b00010, 0b00001}
	case "onehalf":
		return [7]byte{0b10000, 0b10000, 0b10110, 0b01100, 0b00110, 0b00001, 0b00001}
	case "threequarters":
		return [7]byte{0b11000, 0b00100, 0b00110, 0b01100, 0b00110, 0b00001, 0b00001}
	case "notequal":
		return [7]byte{0b00001, 0b11110, 0b00100, 0b01000, 0b11110, 0b10000, 0b00000}
	case "infinity":
		return [7]byte{0, 0b01010, 0b10101, 0b10001, 0b10101, 0b01010, 0}
	case "partialdiff":
		return [7]byte{0b00110, 0b01001, 0b01000, 0b11100, 0b01000, 0b01000, 0b00111}
	case "summation":
		return [7]byte{0b11111, 0b10000, 0b01000, 0b00100, 0b01000, 0b10000, 0b11111}
	case "product":
		return [7]byte{0b10001, 0b10001, 0b10001, 0b10001, 0b10001, 0b10001, 0b11111}
	case "radical":
		return [7]byte{0b00001, 0b00010, 0b00010, 0b10010, 0b10100, 0b11000, 0b10000}
	case "integral":
		return [7]byte{0b00011, 0b00100, 0b00100, 0b01100, 0b00100, 0b00100, 0b11000}
	case "approxequal":
		return [7]byte{0, 0b01001, 0b10110, 0, 0b01001, 0b10110, 0}
	case "Delta":
		return [7]byte{0b00100, 0b01010, 0b01010, 0b10001, 0b10001, 0b11111, 0}
	case "Omega":
		return [7]byte{0b01110, 0b10001, 0b10001, 0b10001, 0b01010, 0b11011, 0}
	case "Alpha":
		return [7]byte{0b01110, 0b10001, 0b10001, 0b11111, 0b10001, 0b10001, 0b10001}
	case "Beta":
		return [7]byte{0b11110, 0b10001, 0b10001, 0b11110, 0b10001, 0b10001, 0b11110}
	case "Gamma":
		return [7]byte{0b11111, 0b10000, 0b10000, 0b10000, 0b10000, 0b10000, 0b10000}
	case "Theta":
		return [7]byte{0b01110, 0b10001, 0b10001, 0b11111, 0b10001, 0b10001, 0b01110}
	case "Lambda":
		return [7]byte{0b00100, 0b01010, 0b01010, 0b10001, 0b10001, 0b10001, 0b10001}
	case "Xi":
		return [7]byte{0b11111, 0b00100, 0b00100, 0b01110, 0b00100, 0b00100, 0b11111}
	case "Pi":
		return [7]byte{0b11111, 0b10001, 0b10001, 0b10001, 0b10001, 0b10001, 0b10001}
	case "Sigma":
		return [7]byte{0b11111, 0b10000, 0b01000, 0b00100, 0b01000, 0b10000, 0b11111}
	case "Upsilon":
		return [7]byte{0b10001, 0b10001, 0b10001, 0b01010, 0b00100, 0b00100, 0b00100}
	case "Phi":
		return [7]byte{0b00100, 0b01110, 0b10101, 0b10101, 0b10101, 0b01110, 0b00100}
	case "Psi":
		return [7]byte{0b10101, 0b10101, 0b10101, 0b01110, 0b00100, 0b00100, 0b00100}
	case "mu":
		return [7]byte{0, 0, 0b10001, 0b10001, 0b10011, 0b11101, 0b10000}
	case "alpha":
		return [7]byte{0, 0, 0b01110, 0b10001, 0b11111, 0b10001, 0b01111}
	case "beta":
		return [7]byte{0b10000, 0b10000, 0b10110, 0b11001, 0b10001, 0b11001, 0b10110}
	case "pi":
		return [7]byte{0, 0, 0b11111, 0b01010, 0b01010, 0b01010, 0b01001}
	case "sigma":
		return [7]byte{0, 0, 0b11111, 0b10000, 0b01110, 0b00001, 0b11110}
	case "gamma":
		return [7]byte{0b00111, 0b01000, 0b01000, 0b01110, 0b01000, 0b01000, 0b00111}
	case "delta":
		return [7]byte{0b00001, 0b00010, 0b00100, 0b01010, 0b10001, 0b11111, 0b00000}
	case "epsilon":
		return [7]byte{0b01110, 0b10000, 0b11110, 0b10000, 0b10000, 0b01110, 0b00000}
	case "zeta":
		return [7]byte{0b11111, 0b00001, 0b00010, 0b00100, 0b01000, 0b10000, 0b11111}
	case "eta":
		return [7]byte{0b10001, 0b10001, 0b10001, 0b11111, 0b10001, 0b10001, 0b10001}
	case "theta":
		return [7]byte{0b01110, 0b10001, 0b10101, 0b11111, 0b10101, 0b10001, 0b01110}
	case "iota":
		return [7]byte{0b00100, 0b00000, 0b01100, 0b00100, 0b00100, 0b00100, 0b01110}
	case "kappa":
		return [7]byte{0b10001, 0b10010, 0b10100, 0b11000, 0b10100, 0b10010, 0b10001}
	case "lambda":
		return [7]byte{0b00010, 0b00100, 0b00100, 0b01010, 0b01010, 0b10001, 0b10001}
	case "nu":
		return [7]byte{0b10001, 0b10001, 0b10001, 0b01010, 0b01010, 0b00100, 0b00100}
	case "xi":
		return [7]byte{0b01110, 0b00001, 0b01110, 0b00001, 0b01110, 0b10000, 0b01111}
	case "rho":
		return [7]byte{0b11110, 0b10001, 0b10001, 0b11110, 0b10000, 0b10000, 0b10000}
	case "tau":
		return [7]byte{0b11111, 0b00100, 0b00100, 0b00100, 0b00100, 0b00100, 0b00100}
	case "upsilon":
		return [7]byte{0b10001, 0b10001, 0b10001, 0b01010, 0b00100, 0b00100, 0b00100}
	case "phi":
		return [7]byte{0b00100, 0b01110, 0b10101, 0b10101, 0b10101, 0b01110, 0b00100}
	case "chi":
		return [7]byte{0b10001, 0b01010, 0b00100, 0b00100, 0b00100, 0b01010, 0b10001}
	case "psi":
		return [7]byte{0b10101, 0b10101, 0b10101, 0b01110, 0b00100, 0b00100, 0b00100}
	case "omega":
		return [7]byte{0b10001, 0b10001, 0b10001, 0b10101, 0b10101, 0b11111, 0b00000}
	case "periodcentered":
		return [7]byte{0, 0, 0b00100, 0, 0, 0, 0}
	case "guilsinglleft":
		return [7]byte{0b01000, 0b00100, 0b00010}
	case "guilsinglright":
		return [7]byte{0b00010, 0b00100, 0b01000}
	case "guillemotleft":
		return [7]byte{0b10100, 0b01010, 0b00101}
	case "guillemotright":
		return [7]byte{0b00101, 0b01010, 0b10100}
	case "dagger":
		return [7]byte{0b00100, 0b00100, 0b11111, 0b00100, 0b00100, 0b00100, 0b00100}
	case "daggerdbl":
		return [7]byte{0b10101, 0b10101, 0b11111, 0b10101, 0b10101, 0b10101, 0b10101}
	case "cent":
		return [7]byte{0b00110, 0b01001, 0b01000, 0b11110, 0b01000, 0b01001, 0b00110}
	case "sterling":
		return [7]byte{0b00111, 0b01000, 0b01000, 0b11110, 0b01000, 0b01000, 0b11111}
	case "yen":
		return [7]byte{0b10001, 0b01010, 0b00100, 0b11111, 0b00100, 0b11111, 0b00100}
	case "currency":
		return [7]byte{0b01110, 0b10001, 0b10101, 0b10101, 0b10101, 0b10001, 0b01110}
	case "florin":
		return [7]byte{0b00111, 0b01000, 0b01110, 0b01000, 0b01000, 0b01000, 0b01000}
	case "fraction":
		return [7]byte{0b00001, 0b00010, 0b00010, 0b00100, 0b01000, 0b01000, 0b10000}
	case "perthousand":
		return [7]byte{0b11001, 0b11010, 0b00100, 0b01000, 0b10110, 0b00110, 0b00000}
	case "exclamdown":
		return [7]byte{0b00100, 0, 0b00100, 0b00100, 0b00100, 0b00100, 0b00100}
	case "questiondown":
		return [7]byte{0b00100, 0, 0b00100, 0b00010, 0b00100, 0b01000, 0b00111}
	case "section":
		return [7]byte{0b01110, 0b10000, 0b01100, 0b10010, 0b01100, 0b00010, 0b11100}
	case "paragraph":
		return [7]byte{0b11110, 0b10010, 0b11110, 0b10010, 0b11110, 0b00010, 0b00010}
	case "ordfeminine":
		return [7]byte{0, 0b01110, 0b00001, 0b01111, 0b10001, 0b01111, 0}
	case "ordmasculine":
		return [7]byte{0, 0b01110, 0b10001, 0b10001, 0b01111, 0, 0}
	case "grave":
		return [7]byte{0b01000, 0b00100}
	case "acute":
		return [7]byte{0b00100, 0b01000}
	case "circumflex":
		return [7]byte{0b00100, 0b01010}
	case "tilde":
		return [7]byte{0b01010, 0b10100}
	case "macron":
		return [7]byte{0b01110}
	case "breve":
		return [7]byte{0b01010, 0b00100, 0b01110}
	case "dotaccent":
		return [7]byte{0b00100}
	case "dieresis":
		return [7]byte{0b01010}
	case "ring":
		return [7]byte{0b00100, 0b01010, 0b01110}
	case "cedilla":
		return [7]byte{0, 0, 0, 0, 0, 0b00100, 0b01000}
	case "ogonek":
		return [7]byte{0, 0, 0, 0, 0, 0b01000, 0b00100}
	case "caron":
		return [7]byte{0b01010, 0b00100}
	case "hungarumlaut":
		return [7]byte{0b01010, 0b01010}
	default:
		return [7]byte{}
	}
}

// rasterGlyphCode resolves glyph names supported by the compact bitmap rasterizer.
// Selected punctuation and symbols use readable ASCII approximations; other
// Unicode-mappable glyphs use '?' while retaining their names for vector/text extraction.
func rasterGlyphCode(glyphName string) (byte, bool) {
	if len(glyphName) == 1 && glyphName[0] >= 32 && glyphName[0] <= 126 {
		return glyphName[0], true
	}
	// The compact raster backend cannot reproduce typographic punctuation
	// faithfully, but these common glyphs have useful ASCII approximations.
	// Their original names remain intact for SVG/PDF vector and text output.
	switch glyphName {
	case "dotlessi":
		return byte(105), true
	case "Euro":
		return byte(69), true
	case "endash", "emdash", "minus":
		return '-', true
	case "quoteleft", "quoteright", "quotesinglbase":
		return '\'', true
	case "quotedblleft", "quotedblright", "quotedblbase":
		return '"', true
	case "copyright":
		return 'C', true
	case "registered":
		return 'R', true
	case "trademark":
		return 'T', true
	case "bullet":
		return '*', true
	case "ellipsis":
		return '.', true
	case "degree":
		return 'o', true
	case "plusminus":
		return '+', true
	case "multiply":
		return 'x', true
	case "divide":
		return '/', true
	case "lessequal":
		return '<', true
	case "greaterequal":
		return '>', true
	case "periodcentered":
		return '.', true
	case "guilsinglleft", "guillemotleft":
		return '<', true
	case "guilsinglright", "guillemotright":
		return '>', true
	case "dagger", "daggerdbl":
		return '+', true
	case "cent":
		return 'c', true
	case "sterling":
		return 'S', true
	case "yen":
		return 'Y', true
	case "currency":
		return 'o', true
	case "florin":
		return 'f', true
	case "fraction":
		return '/', true
	case "perthousand":
		return '%', true
	case "exclamdown":
		return '!', true
	case "questiondown":
		return '?', true
	case "section":
		return 'S', true
	case "paragraph":
		return 'P', true
	case "ordfeminine":
		return 'a', true
	case "ordmasculine":
		return 'o', true
	case "grave":
		return '`', true
	case "acute":
		return '`', true
	case "circumflex":
		return '^', true
	case "tilde":
		return '~', true
	case "macron":
		return '-', true
	case "breve":
		return '^', true
	case "dotaccent":
		return '.', true
	case "dieresis":
		return '"', true
	case "ring":
		return 'o', true
	case "cedilla", "ogonek":
		return ',', true
	case "caron":
		return '^', true
	case "hungarumlaut":
		return '"', true
	case "AE", "OE":
		return 'A', true
	case "ae", "oe":
		return 'a', true
	case "germandbls":
		return 'B', true
	}
	// Accented Latin glyphs use their base-letter bitmap; drawTextRun adds a
	// compact accent mark so they do not collapse to the generic '?' glyph.
	if code, ok := latinAccentMetricCodes[glyphName]; ok && rasterAccentMask(glyphName) != ([7]byte{}) {
		return code, true
	}
	if code, ok := latinStrokeRasterCodes[glyphName]; ok && rasterAccentMask(glyphName) != ([7]byte{}) {
		return code, true
	}
	if code, ok := StandardEncodingCode(glyphName); ok && code >= 32 && code <= 126 {
		return code, true
	}
	if _, ok := GlyphNameUnicodeSequence(glyphName); ok {
		return '?', true
	}
	return 0, false
}

 
// rasterCombiningMarkMask maps common Unicode combining marks to the compact
// seven-row accent representation used by the raster backend. Unsupported
// marks are left to the documented fallback rather than painted as a guess.
func rasterCombiningMarkMask(mark rune) ([7]byte, bool) {
	switch mark {
	case '\u0300': return [7]byte{0b00010, 0b00100}, true // grave
	case '\u0301': return [7]byte{0b00100, 0b00010}, true // acute
	case '\u0302': return [7]byte{0b00100, 0b01010}, true // circumflex
	case '\u0303': return [7]byte{0b01010, 0b10100}, true // tilde
	case '\u0304': return [7]byte{0b01110}, true // macron
	case '\u0306': return [7]byte{0b01010, 0b00100, 0b01110}, true // breve
	case '\u0307': return [7]byte{0b00100}, true // dot above
	case '\u0308': return [7]byte{0b01010}, true // diaeresis
	case '\u030A': return [7]byte{0b00100, 0b01010, 0b01110}, true // ring
	case '\u030B': return [7]byte{0b01010, 0b01010}, true // double acute
	case '\u030C': return [7]byte{0b01010, 0b00100}, true // caron
	case '\u0327': return [7]byte{0, 0, 0, 0, 0, 0b00100, 0b01000}, true // cedilla
	case '\u0328': return [7]byte{0, 0, 0, 0, 0, 0b01000, 0b00100}, true // ogonek
	default: return [7]byte{}, false
	}
}

// rasterGlyphPresentation resolves decomposed Unicode glyph names to the
// base bitmap plus supported combining-mark ink. The source glyph name and
// AFM advance remain unchanged for vector serialization and text placement.
func rasterGlyphPresentation(fontName, glyphName string) (byte, [7]byte, bool) {
	code, supported := rasterGlyphCode(glyphName)
	accent := rasterAccentMask(glyphName)
	sequence, hasSequence := GlyphNameUnicodeSequenceForFont(fontName, glyphName)
	if !hasSequence || len(sequence) < 2 {
		return code, accent, supported
	}
	var markMask [7]byte
	for _, mark := range sequence[1:] {
		if !unicode.Is(unicode.Categories["M"], mark) {
			return code, accent, supported
		}
		mask, ok := rasterCombiningMarkMask(mark)
		if !ok {
			return code, accent, supported
		}
		for row := range markMask {
			markMask[row] |= mask[row]
		}
	}
	base := sequence[0]
	if base >= 32 && base <= 126 {
		return byte(base), markMask, true
	}
	// A precomposed Latin scalar may itself have a Core 14 base bitmap.
	for name, baseCode := range latinAccentMetricCodes {
		if scalar, ok := GlyphNameUnicodeForFont(fontName, name); ok && scalar == base {
			for row := range markMask {
				markMask[row] |= rasterAccentMask(name)[row]
			}
			return baseCode, markMask, true
		}
	}
	return code, accent, supported
}

// rasterAccentMask returns a seven-row bitmap for common Latin diacritics.
// The base glyph is compressed to six rows when a mask is present, leaving
// the top row (and, where needed, the next row) for the accent.
func rasterAccentMask(glyphName string) [7]byte {
	switch glyphName {
	case "Aacute", "aacute", "Cacute", "cacute", "Eacute", "eacute",
		"Iacute", "iacute", "Nacute", "nacute", "Oacute", "oacute",
		"Uacute", "uacute", "Yacute", "yacute":
		return [7]byte{0b00100, 0b00010}
	case "Agrave", "agrave", "Egrave", "egrave", "Igrave", "igrave",
		"Ograve", "ograve", "Ugrave", "ugrave":
		return [7]byte{0b00010, 0b00100}
	case "Acircumflex", "acircumflex", "Ecircumflex", "ecircumflex",
		"Icircumflex", "icircumflex", "Ocircumflex", "ocircumflex",
		"Ucircumflex", "ucircumflex":
		return [7]byte{0b00100, 0b01010}
	case "Adieresis", "adieresis", "Edieresis", "edieresis",
		"Idieresis", "idieresis", "Odieresis", "odieresis",
		"Udieresis", "udieresis", "Ydieresis", "ydieresis":
		return [7]byte{0b01010}
	case "Atilde", "atilde", "Ntilde", "ntilde", "Otilde", "otilde":
		return [7]byte{0b01010, 0b10100}
	case "Aring", "aring":
		return [7]byte{0b00100, 0b01010, 0b01110}
	case "Ccedilla", "ccedilla":
		// Reserve the last bitmap row for the cedilla and use the preceding
		// row for its short descending tail.
		return [7]byte{0, 0, 0, 0, 0, 0b00100, 0b01000}
	case "Ccaron", "ccaron", "Ecaron", "ecaron", "Ncaron", "ncaron":
		return [7]byte{0b01010, 0b00100}
	case "Emacron", "emacron":
		return [7]byte{0b01110}
	case "Abreve", "abreve", "Gbreve", "gbreve":
		return [7]byte{0b01010, 0b00100, 0b01110}
	case "Dcaron", "dcaron", "Lcaron", "lcaron", "Rcaron", "rcaron",
		"Scaron", "scaron", "Tcaron", "tcaron", "Zcaron", "zcaron":
		return [7]byte{0b01010, 0b00100}
	case "Lacute", "lacute", "Racute", "racute", "Sacute", "sacute",
		"Zacute", "zacute":
		return [7]byte{0b00100, 0b00010}
	case "Uhungarumlaut", "uhungarumlaut":
		return [7]byte{0b01010, 0b01010}
	case "Eth", "eth", "Thorn", "thorn":
		return [7]byte{0, 0, 0, 0b11111, 0, 0, 0}
	case "Oslash", "oslash":
		return [7]byte{0b00010, 0b00100, 0b00100, 0b01000, 0b01000, 0b10000, 0b10000}
	case "Lslash", "lslash":
		return [7]byte{0, 0, 0, 0b00010, 0b00100, 0b01000, 0b10000}
	default:
		return [7]byte{}
	}
}

// StringWidth returns the advance vector using Adobe Core 14 AFM metrics
// for printable ASCII. Unicode-mappable glyphs outside the bitmap repertoire
// use the '?' advance as a raster placeholder while preserving their encoding
// for vector/text extraction. .notdef entries are non-painting and contribute
// zero advance because their source-font metrics are unavailable. Common Arial,
// Times New Roman, and Courier New names use Core 14 metric substitutions.
func (f Font) StringWidth(data []byte) (Point, error) {
	if _, err := NewFont(f.Name, f.Matrix); err != nil {
		return Point{}, err
	}
	baseFont, supported := Core14BaseFont(f.Name)
	if !supported {
		return Point{}, ErrUnsupportedFontMetrics
	}
	var advance float64
	for _, code := range data {
		glyphName, ok := f.GlyphName(code)
		// .notdef is a valid, non-painting glyph. The built-in Core 14
		// metrics do not define its source-font advance, so use zero rather
		// than rejecting an otherwise valid show operation or guessing.
		if !ok || glyphName == ".notdef" {
			continue
		}
		advanceForGlyph := glyphNameAdvance(baseFont, glyphName)
		// Unknown glyph names have no metrics in the built-in Core 14
		// tables. Preserve the text byte at zero advance; vector backends
		// can retain the glyph name, while text backends decide if they can
		// decode it.
		if advanceForGlyph <= 0 {
			continue
		}
		advance += advanceForGlyph
	}
	width := Point{X: f.Matrix.A * advance, Y: f.Matrix.B * advance}
	if !finite(width.X, width.Y) {
		return Point{}, ErrInvalidNumber
	}
	return width, nil
}

 
// GlyphName resolves one character code through this font's Encoding vector.
// A false result means the code maps to .notdef.
func (f Font) GlyphName(code byte) (string, bool) {
	name := f.Encoding[int(code)]
	if !f.EncodingSet {
		name = standardEncodingGlyphNames[int(code)]
	}
	return name, name != ""
}

// WithEncoding returns a copy of the font using the supplied 256-entry
// PostScript Encoding vector. Empty entries represent .notdef.
func (f Font) WithEncoding(encoding [256]string) Font {
	f.Encoding = encoding
	f.EncodingSet = true
	return f
}

// standardASCIIWidths returns exact Adobe Core 14 AFM advances for the
// printable ASCII subset of a standard Type 1 font.
func standardASCIIWidths(name string) []uint16 {
	switch name {
	case "Helvetica":
		return helveticaASCIIWidths[:]
	case "Helvetica-Bold":
		return helveticaBoldASCIIWidths[:]
	case "Helvetica-Oblique":
		return helveticaObliqueASCIIWidths[:]
	case "Helvetica-BoldOblique":
		return helveticaBoldObliqueASCIIWidths[:]
	case "Times-Roman":
		return timesRomanASCIIWidths[:]
	case "Times-Bold":
		return timesBoldASCIIWidths[:]
	case "Times-Italic":
		return timesItalicASCIIWidths[:]
	case "Times-BoldItalic":
		return timesBoldItalicASCIIWidths[:]
	default:
		return nil
	}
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
	scaled, err := NewFont(f.Name, matrix)
	if err != nil {
		return Font{}, err
	}
	if f.EncodingSet {
		scaled.Encoding = f.Encoding
		scaled.EncodingSet = true
	}
	return scaled, nil
}


// rasterGlyph5x7 stores compact five-column, seven-row bitmap glyphs. The
// selected Core 14 AFM tables remain authoritative for horizontal advances.
var rasterGlyph5x7 = map[byte][7]byte{
' ': {0,0,0,0,0,0,0},
'A': {14,17,17,31,17,17,17}, 'B': {30,17,17,30,17,17,30}, 'C': {14,17,16,16,16,17,14},
'D': {30,17,17,17,17,17,30}, 'E': {31,16,16,30,16,16,31}, 'F': {31,16,16,30,16,16,16},
'G': {14,17,16,23,17,17,15}, 'H': {17,17,17,31,17,17,17}, 'I': {14,4,4,4,4,4,14},
'J': {7,2,2,2,18,18,12}, 'K': {17,18,20,24,20,18,17}, 'L': {16,16,16,16,16,16,31},
'M': {17,27,21,21,17,17,17}, 'N': {17,25,21,19,17,17,17}, 'O': {14,17,17,17,17,17,14},
'P': {30,17,17,30,16,16,16}, 'Q': {14,17,17,17,21,18,13}, 'R': {30,17,17,30,20,18,17},
'S': {15,16,16,14,1,1,30}, 'T': {31,4,4,4,4,4,4}, 'U': {17,17,17,17,17,17,14},
'V': {17,17,17,17,17,10,4}, 'W': {17,17,17,21,21,21,10}, 'X': {17,17,10,4,10,17,17},
'Y': {17,17,10,4,4,4,4}, 'Z': {31,1,2,4,8,16,31},
'a': {0,0,14,1,15,17,15}, 'b': {16,16,30,17,17,17,30}, 'c': {0,0,14,17,16,17,14},
'd': {1,1,15,17,17,17,15}, 'e': {0,0,14,17,31,16,14}, 'f': {6,9,8,28,8,8,8},
'g': {0,0,15,17,15,1,14}, 'h': {16,16,30,17,17,17,17}, 'i': {4,0,12,4,4,4,14},
'j': {2,0,6,2,2,18,12}, 'k': {16,16,18,20,24,20,18}, 'l': {12,4,4,4,4,4,14},
'm': {0,0,26,21,21,21,21}, 'n': {0,0,30,17,17,17,17}, 'o': {0,0,14,17,17,17,14},
'p': {0,0,30,17,30,16,16}, 'q': {0,0,15,17,15,1,1}, 'r': {0,0,22,25,16,16,16},
's': {0,0,15,16,14,1,30}, 't': {8,8,28,8,8,9,6}, 'u': {0,0,17,17,17,19,13},
'v': {0,0,17,17,17,10,4}, 'w': {0,0,17,17,21,21,10}, 'x': {0,0,17,10,4,10,17},
'y': {0,0,17,17,15,1,14}, 'z': {0,0,31,2,4,8,31},
'0': {14,17,19,21,25,17,14}, '1': {4,12,4,4,4,4,14}, '2': {14,17,1,2,4,8,31},
'3': {30,1,1,14,1,1,30}, '4': {2,6,10,18,31,2,2}, '5': {31,16,16,30,1,1,30},
'6': {14,16,16,30,17,17,14}, '7': {31,1,2,4,8,8,8}, '8': {14,17,17,14,17,17,14},
'9': {14,17,17,15,1,1,14},
'.': {0,0,0,0,0,12,12}, ',': {0,0,0,0,4,4,8}, ':': {0,12,12,0,12,12,0},
';': {0,12,12,0,4,4,8}, '!': {4,4,4,4,4,0,4}, '?': {14,17,1,2,4,0,4},
'-': {0,0,0,31,0,0,0}, '_': {0,0,0,0,0,0,31}, '+': {0,4,4,31,4,4,0},
'=': {0,0,31,0,31,0,0}, '/': {1,2,2,4,8,8,16}, '\\': {16,8,8,4,2,2,1},
'(': {2,4,8,8,8,4,2}, ')': {8,4,2,2,2,4,8}, '[': {14,8,8,8,8,8,14}, ']': {14,2,2,2,2,2,14},
'<': {2,4,8,16,8,4,2}, '>': {8,4,2,1,2,4,8}, '\'': {4,4,8,0,0,0,0}, '"': {10,10,20,0,0,0,0},
'#': {10,31,10,10,31,10,0}, '$': {4,15,20,14,5,30,4}, '%': {24,25,2,4,8,19,3},
'&': {12,18,20,8,21,18,13}, '*': {0,21,14,31,14,21,0}, '@': {14,17,23,21,23,16,14},
'{': {2,4,4,8,4,4,2}, '}': {8,4,4,2,4,4,8}, '|': {4,4,4,4,4,4,4},
'~': {0,0,9,22,0,0,0}, '^': {4,10,17,0,0,0,0}, '`': {8,4,0,0,0,0,0},
}

// core14LigatureMetricAdvances stores the Adobe Core 14 AFM widths for
// the standard fi and fl ligatures. These are not the sum of their component
// letters and vary by face, so they must not pass through ASCII fallback.
var core14LigatureMetricAdvances = map[string]map[string]uint16{
	"Courier": {"fi": 600, "fl": 600},
	"Courier-Bold": {"fi": 600, "fl": 600},
	"Courier-Oblique": {"fi": 600, "fl": 600},
	"Courier-BoldOblique": {"fi": 600, "fl": 600},
	"Helvetica": {"fi": 500, "fl": 500},
	"Helvetica-Bold": {"fi": 611, "fl": 611},
	"Helvetica-Oblique": {"fi": 500, "fl": 500},
	"Helvetica-BoldOblique": {"fi": 611, "fl": 611},
	"Times-Roman": {"fi": 556, "fl": 556},
	"Times-Bold": {"fi": 556, "fl": 556},
	"Times-Italic": {"fi": 500, "fl": 500},
	"Times-BoldItalic": {"fi": 556, "fl": 556},

}

// core14ExtendedRomanMetricAdvances stores exact AFM advances for extended
// Roman glyphs present in the Adobe StandardEncoding vector. The values are
// face-specific; raster rendering may still use the '?' bitmap placeholder.
var core14ExtendedRomanMetricAdvances = map[string]map[string]uint16{
	"Courier": {"AE":600,"OE":600,"ae":600,"oe":600,"Oslash":600,"Lslash":600,"germandbls":600,"oslash":600,"lslash":600},
	"Courier-Bold": {"AE":600,"OE":600,"ae":600,"oe":600,"Oslash":600,"Lslash":600,"germandbls":600,"oslash":600,"lslash":600},
	"Courier-Oblique": {"AE":600,"OE":600,"ae":600,"oe":600,"Oslash":600,"Lslash":600,"germandbls":600,"oslash":600,"lslash":600},
	"Courier-BoldOblique": {"AE":600,"OE":600,"ae":600,"oe":600,"Oslash":600,"Lslash":600,"germandbls":600,"oslash":600,"lslash":600},
	"Helvetica": {"AE":1000,"OE":1000,"ae":889,"oe":944,"Oslash":778,"Lslash":556,"germandbls":611,"oslash":611,"lslash":222},
	"Helvetica-Bold": {"AE":1000,"OE":1000,"ae":889,"oe":944,"Oslash":778,"Lslash":611,"germandbls":611,"oslash":611,"lslash":278},
	"Helvetica-Oblique": {"AE":1000,"OE":1000,"ae":889,"oe":944,"Oslash":778,"Lslash":556,"germandbls":611,"oslash":611,"lslash":222},
	"Helvetica-BoldOblique": {"AE":1000,"OE":1000,"ae":889,"oe":944,"Oslash":778,"Lslash":611,"germandbls":611,"oslash":611,"lslash":278},
	"Times-Roman": {"AE":889,"OE":889,"ae":667,"oe":722,"Oslash":722,"Lslash":611,"germandbls":500,"oslash":500,"lslash":278},
	"Times-Bold": {"AE":1000,"OE":1000,"ae":722,"oe":722,"Oslash":778,"Lslash":667,"germandbls":556,"oslash":500,"lslash":278},
	"Times-Italic": {"AE":889,"OE":944,"ae":667,"oe":667,"Oslash":722,"Lslash":556,"germandbls":500,"oslash":500,"lslash":278},
	"Times-BoldItalic": {"AE":944,"OE":944,"ae":722,"oe":722,"Oslash":722,"Lslash":611,"germandbls":500,"oslash":500,"lslash":278},
}

var core14StandardEncodingMetricAdvances = map[string]map[string]uint16{
	"Courier": {"exclamdown":600,"cent":600,"sterling":600,"yen":600,"section":600,"currency":600,"quotedblleft":600,"guillemotleft":600,"endash":600,"dagger":600,"daggerdbl":600,"periodcentered":600,"paragraph":600,"bullet":600,"quotesinglbase":600,"quotedblbase":600,"quotedblright":600,"guillemotright":600,"ellipsis":600,"perthousand":600,"questiondown":600,"grave":600,"acute":600,"circumflex":600,"tilde":600,"macron":600,"breve":600,"dotaccent":600,"dieresis":600,"ring":600,"cedilla":600,"hungarumlaut":600,"ogonek":600,"caron":600,"emdash":600,"ordfeminine":600,"ordmasculine":600,"fraction":600,"quotesingle":600,"guilsinglleft":600,"guilsinglright":600,"florin":600},
	"Courier-Bold": {"exclamdown":600,"cent":600,"sterling":600,"yen":600,"section":600,"currency":600,"quotedblleft":600,"guillemotleft":600,"endash":600,"dagger":600,"daggerdbl":600,"periodcentered":600,"paragraph":600,"bullet":600,"quotesinglbase":600,"quotedblbase":600,"quotedblright":600,"guillemotright":600,"ellipsis":600,"perthousand":600,"questiondown":600,"grave":600,"acute":600,"circumflex":600,"tilde":600,"macron":600,"breve":600,"dotaccent":600,"dieresis":600,"ring":600,"cedilla":600,"hungarumlaut":600,"ogonek":600,"caron":600,"emdash":600,"ordfeminine":600,"ordmasculine":600,"fraction":600,"quotesingle":600,"guilsinglleft":600,"guilsinglright":600,"florin":600},
	"Courier-Oblique": {"exclamdown":600,"cent":600,"sterling":600,"yen":600,"section":600,"currency":600,"quotedblleft":600,"guillemotleft":600,"endash":600,"dagger":600,"daggerdbl":600,"periodcentered":600,"paragraph":600,"bullet":600,"quotesinglbase":600,"quotedblbase":600,"quotedblright":600,"guillemotright":600,"ellipsis":600,"perthousand":600,"questiondown":600,"grave":600,"acute":600,"circumflex":600,"tilde":600,"macron":600,"breve":600,"dotaccent":600,"dieresis":600,"ring":600,"cedilla":600,"hungarumlaut":600,"ogonek":600,"caron":600,"emdash":600,"ordfeminine":600,"ordmasculine":600,"fraction":600,"quotesingle":600,"guilsinglleft":600,"guilsinglright":600,"florin":600},
	"Courier-BoldOblique": {"exclamdown":600,"cent":600,"sterling":600,"yen":600,"section":600,"currency":600,"quotedblleft":600,"guillemotleft":600,"endash":600,"dagger":600,"daggerdbl":600,"periodcentered":600,"paragraph":600,"bullet":600,"quotesinglbase":600,"quotedblbase":600,"quotedblright":600,"guillemotright":600,"ellipsis":600,"perthousand":600,"questiondown":600,"grave":600,"acute":600,"circumflex":600,"tilde":600,"macron":600,"breve":600,"dotaccent":600,"dieresis":600,"ring":600,"cedilla":600,"hungarumlaut":600,"ogonek":600,"caron":600,"emdash":600,"ordfeminine":600,"ordmasculine":600,"fraction":600,"quotesingle":600,"guilsinglleft":600,"guilsinglright":600,"florin":600},
	"Helvetica": {"exclamdown":333,"cent":556,"sterling":556,"yen":556,"section":556,"currency":556,"quotedblleft":333,"guillemotleft":556,"endash":556,"dagger":556,"daggerdbl":556,"periodcentered":278,"paragraph":537,"bullet":350,"quotesinglbase":222,"quotedblbase":333,"quotedblright":333,"guillemotright":556,"ellipsis":1000,"perthousand":1000,"questiondown":611,"grave":333,"acute":333,"circumflex":333,"tilde":333,"macron":333,"breve":333,"dotaccent":333,"dieresis":333,"ring":333,"cedilla":333,"hungarumlaut":333,"ogonek":333,"caron":333,"emdash":1000,"ordfeminine":370,"ordmasculine":365,"fraction":167,"quotesingle":191,"guilsinglleft":333,"guilsinglright":333,"florin":556},
	"Helvetica-Bold": {"exclamdown":333,"cent":556,"sterling":556,"yen":556,"section":556,"currency":556,"quotedblleft":500,"guillemotleft":556,"endash":556,"dagger":556,"daggerdbl":556,"periodcentered":278,"paragraph":556,"bullet":350,"quotesinglbase":278,"quotedblbase":500,"quotedblright":500,"guillemotright":556,"ellipsis":1000,"perthousand":1000,"questiondown":611,"grave":333,"acute":333,"circumflex":333,"tilde":333,"macron":333,"breve":333,"dotaccent":333,"dieresis":333,"ring":333,"cedilla":333,"hungarumlaut":333,"ogonek":333,"caron":333,"emdash":1000,"ordfeminine":370,"ordmasculine":365,"fraction":167,"quotesingle":238,"guilsinglleft":333,"guilsinglright":333,"florin":556},
	"Helvetica-Oblique": {"exclamdown":333,"cent":556,"sterling":556,"yen":556,"section":556,"currency":556,"quotedblleft":333,"guillemotleft":556,"endash":556,"dagger":556,"daggerdbl":556,"periodcentered":278,"paragraph":537,"bullet":350,"quotesinglbase":222,"quotedblbase":333,"quotedblright":333,"guillemotright":556,"ellipsis":1000,"perthousand":1000,"questiondown":611,"grave":333,"acute":333,"circumflex":333,"tilde":333,"macron":333,"breve":333,"dotaccent":333,"dieresis":333,"ring":333,"cedilla":333,"hungarumlaut":333,"ogonek":333,"caron":333,"emdash":1000,"ordfeminine":370,"ordmasculine":365,"fraction":167,"quotesingle":191,"guilsinglleft":333,"guilsinglright":333,"florin":556},
	"Helvetica-BoldOblique": {"exclamdown":333,"cent":556,"sterling":556,"yen":556,"section":556,"currency":556,"quotedblleft":500,"guillemotleft":556,"endash":556,"dagger":556,"daggerdbl":556,"periodcentered":278,"paragraph":556,"bullet":350,"quotesinglbase":278,"quotedblbase":500,"quotedblright":500,"guillemotright":556,"ellipsis":1000,"perthousand":1000,"questiondown":611,"grave":333,"acute":333,"circumflex":333,"tilde":333,"macron":333,"breve":333,"dotaccent":333,"dieresis":333,"ring":333,"cedilla":333,"hungarumlaut":333,"ogonek":333,"caron":333,"emdash":1000,"ordfeminine":370,"ordmasculine":365,"fraction":167,"quotesingle":238,"guilsinglleft":333,"guilsinglright":333,"florin":556},
	"Times-Roman": {"exclamdown":333,"cent":500,"sterling":500,"yen":500,"section":500,"currency":500,"quotedblleft":444,"guillemotleft":500,"endash":500,"dagger":500,"daggerdbl":500,"periodcentered":250,"paragraph":453,"bullet":350,"quotesinglbase":333,"quotedblbase":444,"quotedblright":444,"guillemotright":500,"ellipsis":1000,"perthousand":1000,"questiondown":444,"grave":333,"acute":333,"circumflex":333,"tilde":333,"macron":333,"breve":333,"dotaccent":333,"dieresis":333,"ring":333,"cedilla":333,"hungarumlaut":333,"ogonek":333,"caron":333,"emdash":1000,"ordfeminine":276,"ordmasculine":310,"fraction":167,"quotesingle":180,"guilsinglleft":333,"guilsinglright":333,"florin":500},
	"Times-Bold": {"exclamdown":333,"cent":500,"sterling":500,"yen":500,"section":500,"currency":500,"quotedblleft":500,"guillemotleft":500,"endash":500,"dagger":500,"daggerdbl":500,"periodcentered":250,"paragraph":540,"bullet":350,"quotesinglbase":333,"quotedblbase":500,"quotedblright":500,"guillemotright":500,"ellipsis":1000,"perthousand":1000,"questiondown":500,"grave":333,"acute":333,"circumflex":333,"tilde":333,"macron":333,"breve":333,"dotaccent":333,"dieresis":333,"ring":333,"cedilla":333,"hungarumlaut":333,"ogonek":333,"caron":333,"emdash":1000,"ordfeminine":300,"ordmasculine":330,"fraction":167,"quotesingle":278,"guilsinglleft":333,"guilsinglright":333,"florin":500},
	"Times-Italic": {"exclamdown":389,"cent":500,"sterling":500,"yen":500,"section":500,"currency":500,"quotedblleft":556,"guillemotleft":500,"endash":500,"dagger":500,"daggerdbl":500,"periodcentered":250,"paragraph":523,"bullet":350,"quotesinglbase":333,"quotedblbase":556,"quotedblright":556,"guillemotright":500,"ellipsis":889,"perthousand":1000,"questiondown":500,"grave":333,"acute":333,"circumflex":333,"tilde":333,"macron":333,"breve":333,"dotaccent":333,"dieresis":333,"ring":333,"cedilla":333,"hungarumlaut":333,"ogonek":333,"caron":333,"emdash":889,"ordfeminine":276,"ordmasculine":310,"fraction":167,"quotesingle":214,"guilsinglleft":333,"guilsinglright":333,"florin":500},
	"Times-BoldItalic": {"exclamdown":389,"cent":500,"sterling":500,"yen":500,"section":500,"currency":500,"quotedblleft":500,"guillemotleft":500,"endash":500,"dagger":500,"daggerdbl":500,"periodcentered":250,"paragraph":500,"bullet":350,"quotesinglbase":333,"quotedblbase":500,"quotedblright":500,"guillemotright":500,"ellipsis":1000,"perthousand":1000,"questiondown":500,"grave":333,"acute":333,"circumflex":333,"tilde":333,"macron":333,"breve":333,"dotaccent":333,"dieresis":333,"ring":333,"cedilla":333,"hungarumlaut":333,"ogonek":333,"caron":333,"emdash":1000,"ordfeminine":266,"ordmasculine":300,"fraction":167,"quotesingle":278,"guilsinglleft":333,"guilsinglright":333,"florin":500},
}

// glyphNameAdvance returns an exact Core 14 AFM advance for a glyph name
// when the metric is explicitly represented; other supported glyphs use the
// printable-ASCII metric lookup and its documented Unicode placeholder.
func glyphNameAdvance(fontName, glyphName string) float64 {
	// Standalone Unicode combining marks have no nominal advance. Do this
	// before the printable-ASCII fallback: otherwise an unmapped mark such
	// as uni0301 inherits the '?' width and shifts every following glyph.
	if sequence, ok := GlyphNameUnicodeSequenceForFont(fontName, glyphName); ok && len(sequence) > 0 {
		combiningOnly := true
		for _, scalar := range sequence {
			if !unicode.Is(unicode.Categories["M"], scalar) {
				combiningOnly = false
				break
			}
		}
		if combiningOnly {
			return 0
		}
	}
	if fontName == "Symbol" {
		return float64(symbolAFMWidths[glyphName])
	}
	if fontName == "ZapfDingbats" {
		return float64(zapfDingbatsAFMWidths[glyphName])
	}
	if widths, ok := core14LigatureMetricAdvances[fontName]; ok {
		if width, ok := widths[glyphName]; ok {
			return float64(width)
		}
	}
	if widths, ok := core14ExtendedRomanMetricAdvances[fontName]; ok {
		if width, ok := widths[glyphName]; ok {
			return float64(width)
		}
	}
	if widths, ok := core14StandardEncodingMetricAdvances[fontName]; ok {
		if width, ok := widths[glyphName]; ok {
			return float64(width)
		}
	}
	// A decomposed glyph name such as uni00410301 represents an ASCII
	// base followed only by combining marks. Its nominal width is the base
	// glyph's AFM width, not zero and not the generic '?' fallback width.
	if sequence, ok := GlyphNameUnicodeSequenceForFont(fontName, glyphName); ok && len(sequence) > 1 {
		base := sequence[0]
		combiningTail := true
		for _, scalar := range sequence[1:] {
			if !unicode.Is(unicode.Categories["M"], scalar) {
				combiningTail = false
				break
			}
		}
		if combiningTail {
			if base >= 32 && base <= 126 {
				return glyphAdvance(fontName, byte(base))
			}
			// Core 14 AFM data stores common precomposed Latin bases under
			// Adobe glyph names (for example Aacute), while a decomposed
			// uniXXXXYYYY name carries only Unicode scalars. Resolve that
			// scalar back through the existing accent-to-base metric table.
			for accentName, code := range latinAccentMetricCodes {
				if scalar, ok := GlyphNameUnicodeForFont(fontName, accentName); ok && scalar == base {
					return glyphAdvance(fontName, code)
				}
			}
		}
	}
	code := glyphMetricCode(glyphName)
	if code == 0 {
		return 0
	}
	return glyphAdvance(fontName, code)
}

// latinAccentMetricCodes maps common Adobe Latin accented glyph names to
// their unaccented base glyph. Core 14 AFM metrics assign these composites
// the base glyph's advance; rasterization may still use the '?' placeholder.
var latinAccentMetricCodes = map[string]byte{
	"Aacute": 'A', "Acircumflex": 'A', "Adieresis": 'A', "Agrave": 'A', "Aring": 'A', "Atilde": 'A',
	"aacute": 'a', "acircumflex": 'a', "adieresis": 'a', "agrave": 'a', "aring": 'a', "atilde": 'a',
	"Ccedilla": 'C', "ccedilla": 'c', "Cacute": 'C', "cacute": 'c', "Ccaron": 'C', "ccaron": 'c',
	"Eacute": 'E', "Ecircumflex": 'E', "Edieresis": 'E', "Egrave": 'E', "Ecaron": 'E', "Emacron": 'E',
	"eacute": 'e', "ecircumflex": 'e', "edieresis": 'e', "egrave": 'e', "ecaron": 'e', "emacron": 'e',
	"Iacute": 'I', "Icircumflex": 'I', "Idieresis": 'I', "Igrave": 'I',
	"iacute": 'i', "icircumflex": 'i', "idieresis": 'i', "igrave": 'i',
	"Nacute": 'N', "Ncaron": 'N', "Ntilde": 'N', "nacute": 'n', "ncaron": 'n', "ntilde": 'n',
	"Oacute": 'O', "Ocircumflex": 'O', "Odieresis": 'O', "Ograve": 'O', "Otilde": 'O',
	"oacute": 'o', "ocircumflex": 'o', "odieresis": 'o', "ograve": 'o', "otilde": 'o',
	"Uacute": 'U', "Ucircumflex": 'U', "Udieresis": 'U', "Ugrave": 'U',
	"uacute": 'u', "ucircumflex": 'u', "udieresis": 'u', "ugrave": 'u',
	"Yacute": 'Y', "Ydieresis": 'Y', "yacute": 'y', "ydieresis": 'y',
	"Abreve": 'A', "abreve": 'a', "Dcaron": 'D', "dcaron": 'd',
	"Gbreve": 'G', "gbreve": 'g', "Lacute": 'L', "lacute": 'l',
	"Lcaron": 'L', "lcaron": 'l', "Racute": 'R', "racute": 'r',
	"Rcaron": 'R', "rcaron": 'r', "Sacute": 'S', "sacute": 's',
	"Scaron": 'S', "scaron": 's', "Tcaron": 'T', "tcaron": 't',
	"Uhungarumlaut": 'U', "uhungarumlaut": 'u',
	"Zacute": 'Z', "zacute": 'z', "Zcaron": 'Z', "zcaron": 'z',
}

// latinStrokeRasterCodes maps stroked Latin glyphs to their compact bitmap base.
// Oslash/oslash and Lslash/lslash have their own face-specific AFM advances in
// core14ExtendedRomanMetricAdvances, so they must not be treated as base metrics.
var latinStrokeRasterCodes = map[string]byte{
	"Eth": 'D', "eth": 'd', "Thorn": 'P', "thorn": 'p',
	"Oslash": 'O', "oslash": 'o', "Lslash": 'L', "lslash": 'l',
}

// glyphMetricCode returns an ASCII AFM lookup code when a Core 14 metric is
// known for the glyph. Unknown Unicode glyphs retain the visible '?' fallback.
func glyphMetricCode(glyphName string) byte {
	if code, ok := latinAccentMetricCodes[glyphName]; ok {
		return code
	}
	if code, ok := latinStrokeRasterCodes[glyphName]; ok {
		return code
	}
	code, ok := rasterGlyphCode(glyphName)
	if !ok {
		return 0
	}
	return code
}

// glyphAdvance returns one glyph's printable-ASCII AFM advance in glyph units.
func glyphAdvance(fontName string, code byte) float64 {
	if code < 32 || code > 126 { return 0 }
	baseFont, ok := Core14BaseFont(fontName)
	if !ok { return 0 }
	switch baseFont {
	case "Courier", "Courier-Bold", "Courier-Oblique", "Courier-BoldOblique":
		return 600
	}
	widths := standardASCIIWidths(baseFont)
	if len(widths) == 95 { return float64(widths[int(code)-32]) }
	return 0
}


// Symbol and ZapfDingbats AFM character metrics are based on Adobe's published
// Core 14 font metric data (also distributed in Apache PDFBox's AFM resources).
// Symbol and ZapfDingbats are the two symbolic members of the PDF Core 14
// fonts. Their built-in encodings and AFM advances are kept separate from
// StandardEncoding because the same byte values name different glyphs.
// AFM character metrics are expressed in 1/1000 em units.
var symbolEncodingGlyphNames = map[byte]string{
	32: "space",
	33: "exclam",
	34: "universal",
	35: "numbersign",
	36: "existential",
	37: "percent",
	38: "ampersand",
	39: "suchthat",
	40: "parenleft",
	41: "parenright",
	42: "asteriskmath",
	43: "plus",
	44: "comma",
	45: "minus",
	46: "period",
	47: "slash",
	48: "zero",
	49: "one",
	50: "two",
	51: "three",
	52: "four",
	53: "five",
	54: "six",
	55: "seven",
	56: "eight",
	57: "nine",
	58: "colon",
	59: "semicolon",
	60: "less",
	61: "equal",
	62: "greater",
	63: "question",
	64: "congruent",
	65: "Alpha",
	66: "Beta",
	67: "Chi",
	68: "Delta",
	69: "Epsilon",
	70: "Phi",
	71: "Gamma",
	72: "Eta",
	73: "Iota",
	74: "theta1",
	75: "Kappa",
	76: "Lambda",
	77: "Mu",
	78: "Nu",
	79: "Omicron",
	80: "Pi",
	81: "Theta",
	82: "Rho",
	83: "Sigma",
	84: "Tau",
	85: "Upsilon",
	86: "sigma1",
	87: "Omega",
	88: "Xi",
	89: "Psi",
	90: "Zeta",
	91: "bracketleft",
	92: "therefore",
	93: "bracketright",
	94: "perpendicular",
	95: "underscore",
	96: "radicalex",
	97: "alpha",
	98: "beta",
	99: "chi",
	100: "delta",
	101: "epsilon",
	102: "phi",
	103: "gamma",
	104: "eta",
	105: "iota",
	106: "phi1",
	107: "kappa",
	108: "lambda",
	109: "mu",
	110: "nu",
	111: "omicron",
	112: "pi",
	113: "theta",
	114: "rho",
	115: "sigma",
	116: "tau",
	117: "upsilon",
	118: "omega1",
	119: "omega",
	120: "xi",
	121: "psi",
	122: "zeta",
	123: "braceleft",
	124: "bar",
	125: "braceright",
	126: "similar",
	160: "Euro",
	161: "Upsilon1",
	162: "minute",
	163: "lessequal",
	164: "fraction",
	165: "infinity",
	166: "florin",
	167: "club",
	168: "diamond",
	169: "heart",
	170: "spade",
	171: "arrowboth",
	172: "arrowleft",
	173: "arrowup",
	174: "arrowright",
	175: "arrowdown",
	176: "degree",
	177: "plusminus",
	178: "second",
	179: "greaterequal",
	180: "multiply",
	181: "proportional",
	182: "partialdiff",
	183: "bullet",
	184: "divide",
	185: "notequal",
	186: "equivalence",
	187: "approxequal",
	188: "ellipsis",
	189: "arrowvertex",
	190: "arrowhorizex",
	191: "carriagereturn",
	192: "aleph",
	193: "Ifraktur",
	194: "Rfraktur",
	195: "weierstrass",
	196: "circlemultiply",
	197: "circleplus",
	198: "emptyset",
	199: "intersection",
	200: "union",
	201: "propersuperset",
	202: "reflexsuperset",
	203: "notsubset",
	204: "propersubset",
	205: "reflexsubset",
	206: "element",
	207: "notelement",
	208: "angle",
	209: "gradient",
	210: "registerserif",
	211: "copyrightserif",
	212: "trademarkserif",
	213: "product",
	214: "radical",
	215: "dotmath",
	216: "logicalnot",
	217: "logicaland",
	218: "logicalor",
	219: "arrowdblboth",
	220: "arrowdblleft",
	221: "arrowdblup",
	222: "arrowdblright",
	223: "arrowdbldown",
	224: "lozenge",
	225: "angleleft",
	226: "registersans",
	227: "copyrightsans",
	228: "trademarksans",
	229: "summation",
	230: "parenlefttp",
	231: "parenleftex",
	232: "parenleftbt",
	233: "bracketlefttp",
	234: "bracketleftex",
	235: "bracketleftbt",
	236: "bracelefttp",
	237: "braceleftmid",
	238: "braceleftbt",
	239: "braceex",
	241: "angleright",
	242: "integral",
	243: "integraltp",
	244: "integralex",
	245: "integralbt",
	246: "parenrighttp",
	247: "parenrightex",
	248: "parenrightbt",
	249: "bracketrighttp",
	250: "bracketrightex",
	251: "bracketrightbt",
	252: "bracerighttp",
	253: "bracerightmid",
	254: "bracerightbt",
}
var symbolAFMWidths = map[string]uint16{
	"space": 250,
	"exclam": 333,
	"universal": 713,
	"numbersign": 500,
	"existential": 549,
	"percent": 833,
	"ampersand": 778,
	"suchthat": 439,
	"parenleft": 333,
	"parenright": 333,
	"asteriskmath": 500,
	"plus": 549,
	"comma": 250,
	"minus": 549,
	"period": 250,
	"slash": 278,
	"zero": 500,
	"one": 500,
	"two": 500,
	"three": 500,
	"four": 500,
	"five": 500,
	"six": 500,
	"seven": 500,
	"eight": 500,
	"nine": 500,
	"colon": 278,
	"semicolon": 278,
	"less": 549,
	"equal": 549,
	"greater": 549,
	"question": 444,
	"congruent": 549,
	"Alpha": 722,
	"Beta": 667,
	"Chi": 722,
	"Delta": 612,
	"Epsilon": 611,
	"Phi": 763,
	"Gamma": 603,
	"Eta": 722,
	"Iota": 333,
	"theta1": 631,
	"Kappa": 722,
	"Lambda": 686,
	"Mu": 889,
	"Nu": 722,
	"Omicron": 722,
	"Pi": 768,
	"Theta": 741,
	"Rho": 556,
	"Sigma": 592,
	"Tau": 611,
	"Upsilon": 690,
	"sigma1": 439,
	"Omega": 768,
	"Xi": 645,
	"Psi": 795,
	"Zeta": 611,
	"bracketleft": 333,
	"therefore": 863,
	"bracketright": 333,
	"perpendicular": 658,
	"underscore": 500,
	"radicalex": 500,
	"alpha": 631,
	"beta": 549,
	"chi": 549,
	"delta": 494,
	"epsilon": 439,
	"phi": 521,
	"gamma": 411,
	"eta": 603,
	"iota": 329,
	"phi1": 603,
	"kappa": 549,
	"lambda": 549,
	"mu": 576,
	"nu": 521,
	"omicron": 549,
	"pi": 549,
	"theta": 521,
	"rho": 549,
	"sigma": 603,
	"tau": 439,
	"upsilon": 576,
	"omega1": 713,
	"omega": 686,
	"xi": 493,
	"psi": 686,
	"zeta": 494,
	"braceleft": 480,
	"bar": 200,
	"braceright": 480,
	"similar": 549,
	"Euro": 750,
	"Upsilon1": 620,
	"minute": 247,
	"lessequal": 549,
	"fraction": 167,
	"infinity": 713,
	"florin": 500,
	"club": 753,
	"diamond": 753,
	"heart": 753,
	"spade": 753,
	"arrowboth": 1042,
	"arrowleft": 987,
	"arrowup": 603,
	"arrowright": 987,
	"arrowdown": 603,
	"degree": 400,
	"plusminus": 549,
	"second": 411,
	"greaterequal": 549,
	"multiply": 549,
	"proportional": 713,
	"partialdiff": 494,
	"bullet": 460,
	"divide": 549,
	"notequal": 549,
	"equivalence": 549,
	"approxequal": 549,
	"ellipsis": 1000,
	"arrowvertex": 603,
	"arrowhorizex": 1000,
	"carriagereturn": 658,
	"aleph": 823,
	"Ifraktur": 686,
	"Rfraktur": 795,
	"weierstrass": 987,
	"circlemultiply": 768,
	"circleplus": 768,
	"emptyset": 823,
	"intersection": 768,
	"union": 768,
	"propersuperset": 713,
	"reflexsuperset": 713,
	"notsubset": 713,
	"propersubset": 713,
	"reflexsubset": 713,
	"element": 713,
	"notelement": 713,
	"angle": 768,
	"gradient": 713,
	"registerserif": 790,
	"copyrightserif": 790,
	"trademarkserif": 890,
	"product": 823,
	"radical": 549,
	"dotmath": 250,
	"logicalnot": 713,
	"logicaland": 603,
	"logicalor": 603,
	"arrowdblboth": 1042,
	"arrowdblleft": 987,
	"arrowdblup": 603,
	"arrowdblright": 987,
	"arrowdbldown": 603,
	"lozenge": 494,
	"angleleft": 329,
	"registersans": 790,
	"copyrightsans": 790,
	"trademarksans": 786,
	"summation": 713,
	"parenlefttp": 384,
	"parenleftex": 384,
	"parenleftbt": 384,
	"bracketlefttp": 384,
	"bracketleftex": 384,
	"bracketleftbt": 384,
	"bracelefttp": 494,
	"braceleftmid": 494,
	"braceleftbt": 494,
	"braceex": 494,
	"angleright": 329,
	"integral": 274,
	"integraltp": 686,
	"integralex": 686,
	"integralbt": 686,
	"parenrighttp": 384,
	"parenrightex": 384,
	"parenrightbt": 384,
	"bracketrighttp": 384,
	"bracketrightex": 384,
	"bracketrightbt": 384,
	"bracerighttp": 494,
	"bracerightmid": 494,
	"bracerightbt": 494,
}
var zapfDingbatsEncodingGlyphNames = map[byte]string{
	32: "space",
	33: "a1",
	34: "a2",
	35: "a202",
	36: "a3",
	37: "a4",
	38: "a5",
	39: "a119",
	40: "a118",
	41: "a117",
	42: "a11",
	43: "a12",
	44: "a13",
	45: "a14",
	46: "a15",
	47: "a16",
	48: "a105",
	49: "a17",
	50: "a18",
	51: "a19",
	52: "a20",
	53: "a21",
	54: "a22",
	55: "a23",
	56: "a24",
	57: "a25",
	58: "a26",
	59: "a27",
	60: "a28",
	61: "a6",
	62: "a7",
	63: "a8",
	64: "a9",
	65: "a10",
	66: "a29",
	67: "a30",
	68: "a31",
	69: "a32",
	70: "a33",
	71: "a34",
	72: "a35",
	73: "a36",
	74: "a37",
	75: "a38",
	76: "a39",
	77: "a40",
	78: "a41",
	79: "a42",
	80: "a43",
	81: "a44",
	82: "a45",
	83: "a46",
	84: "a47",
	85: "a48",
	86: "a49",
	87: "a50",
	88: "a51",
	89: "a52",
	90: "a53",
	91: "a54",
	92: "a55",
	93: "a56",
	94: "a57",
	95: "a58",
	96: "a59",
	97: "a60",
	98: "a61",
	99: "a62",
	100: "a63",
	101: "a64",
	102: "a65",
	103: "a66",
	104: "a67",
	105: "a68",
	106: "a69",
	107: "a70",
	108: "a71",
	109: "a72",
	110: "a73",
	111: "a74",
	112: "a203",
	113: "a75",
	114: "a204",
	115: "a76",
	116: "a77",
	117: "a78",
	118: "a79",
	119: "a81",
	120: "a82",
	121: "a83",
	122: "a84",
	123: "a97",
	124: "a98",
	125: "a99",
	126: "a100",
	128: "a89",
	129: "a90",
	130: "a93",
	131: "a94",
	132: "a91",
	133: "a92",
	134: "a205",
	135: "a85",
	136: "a206",
	137: "a86",
	138: "a87",
	139: "a88",
	140: "a95",
	141: "a96",
	161: "a101",
	162: "a102",
	163: "a103",
	164: "a104",
	165: "a106",
	166: "a107",
	167: "a108",
	168: "a112",
	169: "a111",
	170: "a110",
	171: "a109",
	172: "a120",
	173: "a121",
	174: "a122",
	175: "a123",
	176: "a124",
	177: "a125",
	178: "a126",
	179: "a127",
	180: "a128",
	181: "a129",
	182: "a130",
	183: "a131",
	184: "a132",
	185: "a133",
	186: "a134",
	187: "a135",
	188: "a136",
	189: "a137",
	190: "a138",
	191: "a139",
	192: "a140",
	193: "a141",
	194: "a142",
	195: "a143",
	196: "a144",
	197: "a145",
	198: "a146",
	199: "a147",
	200: "a148",
	201: "a149",
	202: "a150",
	203: "a151",
	204: "a152",
	205: "a153",
	206: "a154",
	207: "a155",
	208: "a156",
	209: "a157",
	210: "a158",
	211: "a159",
	212: "a160",
	213: "a161",
	214: "a163",
	215: "a164",
	216: "a196",
	217: "a165",
	218: "a192",
	219: "a166",
	220: "a167",
	221: "a168",
	222: "a169",
	223: "a170",
	224: "a171",
	225: "a172",
	226: "a173",
	227: "a162",
	228: "a174",
	229: "a175",
	230: "a176",
	231: "a177",
	232: "a178",
	233: "a179",
	234: "a193",
	235: "a180",
	236: "a199",
	237: "a181",
	238: "a200",
	239: "a182",
	241: "a201",
	242: "a183",
	243: "a184",
	244: "a197",
	245: "a185",
	246: "a194",
	247: "a198",
	248: "a186",
	249: "a195",
	250: "a187",
	251: "a188",
	252: "a189",
	253: "a190",
	254: "a191",
}
var zapfDingbatsAFMWidths = map[string]uint16{
	"space": 278,
	"a1": 974,
	"a2": 961,
	"a202": 974,
	"a3": 980,
	"a4": 719,
	"a5": 789,
	"a119": 790,
	"a118": 791,
	"a117": 690,
	"a11": 960,
	"a12": 939,
	"a13": 549,
	"a14": 855,
	"a15": 911,
	"a16": 933,
	"a105": 911,
	"a17": 945,
	"a18": 974,
	"a19": 755,
	"a20": 846,
	"a21": 762,
	"a22": 761,
	"a23": 571,
	"a24": 677,
	"a25": 763,
	"a26": 760,
	"a27": 759,
	"a28": 754,
	"a6": 494,
	"a7": 552,
	"a8": 537,
	"a9": 577,
	"a10": 692,
	"a29": 786,
	"a30": 788,
	"a31": 788,
	"a32": 790,
	"a33": 793,
	"a34": 794,
	"a35": 816,
	"a36": 823,
	"a37": 789,
	"a38": 841,
	"a39": 823,
	"a40": 833,
	"a41": 816,
	"a42": 831,
	"a43": 923,
	"a44": 744,
	"a45": 723,
	"a46": 749,
	"a47": 790,
	"a48": 792,
	"a49": 695,
	"a50": 776,
	"a51": 768,
	"a52": 792,
	"a53": 759,
	"a54": 707,
	"a55": 708,
	"a56": 682,
	"a57": 701,
	"a58": 826,
	"a59": 815,
	"a60": 789,
	"a61": 789,
	"a62": 707,
	"a63": 687,
	"a64": 696,
	"a65": 689,
	"a66": 786,
	"a67": 787,
	"a68": 713,
	"a69": 791,
	"a70": 785,
	"a71": 791,
	"a72": 873,
	"a73": 761,
	"a74": 762,
	"a203": 762,
	"a75": 759,
	"a204": 759,
	"a76": 892,
	"a77": 892,
	"a78": 788,
	"a79": 784,
	"a81": 438,
	"a82": 138,
	"a83": 277,
	"a84": 415,
	"a97": 392,
	"a98": 392,
	"a99": 668,
	"a100": 668,
	"a89": 390,
	"a90": 390,
	"a93": 317,
	"a94": 317,
	"a91": 276,
	"a92": 276,
	"a205": 509,
	"a85": 509,
	"a206": 410,
	"a86": 410,
	"a87": 234,
	"a88": 234,
	"a95": 334,
	"a96": 334,
	"a101": 732,
	"a102": 544,
	"a103": 544,
	"a104": 910,
	"a106": 667,
	"a107": 760,
	"a108": 760,
	"a112": 776,
	"a111": 595,
	"a110": 694,
	"a109": 626,
	"a120": 788,
	"a121": 788,
	"a122": 788,
	"a123": 788,
	"a124": 788,
	"a125": 788,
	"a126": 788,
	"a127": 788,
	"a128": 788,
	"a129": 788,
	"a130": 788,
	"a131": 788,
	"a132": 788,
	"a133": 788,
	"a134": 788,
	"a135": 788,
	"a136": 788,
	"a137": 788,
	"a138": 788,
	"a139": 788,
	"a140": 788,
	"a141": 788,
	"a142": 788,
	"a143": 788,
	"a144": 788,
	"a145": 788,
	"a146": 788,
	"a147": 788,
	"a148": 788,
	"a149": 788,
	"a150": 788,
	"a151": 788,
	"a152": 788,
	"a153": 788,
	"a154": 788,
	"a155": 788,
	"a156": 788,
	"a157": 788,
	"a158": 788,
	"a159": 788,
	"a160": 894,
	"a161": 838,
	"a163": 1016,
	"a164": 458,
	"a196": 748,
	"a165": 924,
	"a192": 748,
	"a166": 918,
	"a167": 927,
	"a168": 928,
	"a169": 928,
	"a170": 834,
	"a171": 873,
	"a172": 828,
	"a173": 924,
	"a162": 924,
	"a174": 917,
	"a175": 930,
	"a176": 931,
	"a177": 463,
	"a178": 883,
	"a179": 836,
	"a193": 836,
	"a180": 867,
	"a199": 867,
	"a181": 696,
	"a200": 696,
	"a182": 874,
	"a201": 874,
	"a183": 760,
	"a184": 946,
	"a197": 771,
	"a185": 865,
	"a194": 771,
	"a198": 888,
	"a186": 967,
	"a195": 888,
	"a187": 831,
	"a188": 873,
	"a189": 927,
	"a190": 970,
	"a191": 918,
}
