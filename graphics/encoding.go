package graphics

import (
	"strconv"
	"strings"
	"unicode/utf8"
)

// standardEncodingGlyphNames is the Adobe PostScript StandardEncoding vector.
// Empty entries represent .notdef. Glyph names are kept separate from Unicode.
var standardEncodingGlyphNames = [256]string{
	32: "space", 33: "exclam", 34: "quotedbl", 35: "numbersign",
	36: "dollar", 37: "percent", 38: "ampersand", 39: "quoteright",
	40: "parenleft", 41: "parenright", 42: "asterisk", 43: "plus",
	44: "comma", 45: "hyphen", 46: "period", 47: "slash",
	48: "zero", 49: "one", 50: "two", 51: "three", 52: "four",
	53: "five", 54: "six", 55: "seven", 56: "eight", 57: "nine",
	58: "colon", 59: "semicolon", 60: "less", 61: "equal",
	62: "greater", 63: "question", 64: "at",
	65: "A", 66: "B", 67: "C", 68: "D", 69: "E", 70: "F",
	71: "G", 72: "H", 73: "I", 74: "J", 75: "K", 76: "L",
	77: "M", 78: "N", 79: "O", 80: "P", 81: "Q", 82: "R",
	83: "S", 84: "T", 85: "U", 86: "V", 87: "W", 88: "X",
	89: "Y", 90: "Z",
	91: "bracketleft", 92: "backslash", 93: "bracketright",
	94: "asciicircum", 95: "underscore", 96: "quoteleft",
	97: "a", 98: "b", 99: "c", 100: "d", 101: "e", 102: "f",
	103: "g", 104: "h", 105: "i", 106: "j", 107: "k", 108: "l",
	109: "m", 110: "n", 111: "o", 112: "p", 113: "q", 114: "r",
	115: "s", 116: "t", 117: "u", 118: "v", 119: "w", 120: "x",
	121: "y", 122: "z",
	123: "braceleft", 124: "bar", 125: "braceright", 126: "asciitilde",
	161: "exclamdown", 162: "cent", 163: "sterling", 164: "fraction",
	165: "yen", 166: "florin", 167: "section", 168: "currency",
	169: "quotesingle", 170: "quotedblleft", 171: "guillemotleft",
	172: "guilsinglleft", 173: "guilsinglright", 174: "fi", 175: "fl",
	177: "endash", 178: "dagger", 179: "daggerdbl", 180: "periodcentered",
	182: "paragraph", 183: "bullet", 184: "quotesinglbase",
	185: "quotedblbase", 186: "quotedblright", 187: "guillemotright",
	188: "ellipsis", 189: "perthousand", 191: "questiondown",
	193: "grave", 194: "acute", 195: "circumflex", 196: "tilde",
	197: "macron", 198: "breve", 199: "dotaccent", 200: "dieresis",
	202: "ring", 203: "cedilla", 205: "hungarumlaut", 206: "ogonek",
	207: "caron", 208: "emdash",
	225: "AE", 227: "ordfeminine", 232: "Lslash", 233: "Oslash",
	234: "OE", 235: "ordmasculine", 241: "ae", 245: "dotlessi",
	248: "lslash", 249: "oslash", 250: "oe", 251: "germandbls",
}

var standardEncodingCodes = func() map[string]byte {
	codes := make(map[string]byte, 150)
	for code, name := range standardEncodingGlyphNames {
		if name != "" {
			codes[name] = byte(code)
		}
	}
	return codes
}()

// StandardEncodingGlyphName returns the glyph name at code. The boolean is
// false when code maps to .notdef in Adobe StandardEncoding.
func StandardEncodingGlyphName(code byte) (string, bool) {
	name := standardEncodingGlyphNames[int(code)]
	return name, name != ""
}

// StandardEncodingCode returns the byte assigned to a case-sensitive glyph
// name in Adobe StandardEncoding.
func StandardEncodingCode(glyphName string) (byte, bool) {
	code, ok := standardEncodingCodes[glyphName]
	return code, ok
}


// GlyphNameUnicode maps a PostScript glyph name to its Unicode text equivalent.
// It deliberately returns false for names without a defined mapping; callers
// must not silently reinterpret an unknown glyph name as its source byte.
func GlyphNameUnicode(name string) (rune, bool) {
	// Adobe glyph names may carry a stylistic suffix (for example,
	// A.swash). The suffix identifies a glyph variant, not different text.
	if suffix := strings.IndexByte(name, '.'); suffix >= 0 {
		name = name[:suffix]
	}
	if len(name) == 1 {
		return rune(name[0]), true
	}
	// Support the Adobe uniXXXX and uXXXXX naming conventions for glyphs
	// whose Unicode scalar is not listed in the compact built-in AGL table.
	if strings.HasPrefix(name, "uni") && len(name) == 7 {
		value, err := strconv.ParseUint(name[3:], 16, 16)
		if err == nil {
			r := rune(value)
			if utf8.ValidRune(r) {
				return r, true
			}
		}
	}
	if strings.HasPrefix(name, "u") && len(name) >= 5 && len(name) <= 7 {
		value, err := strconv.ParseUint(name[1:], 16, 32)
		if err == nil && value <= utf8.MaxRune && utf8.ValidRune(rune(value)) {
			return rune(value), true
		}
	}
	unicodeByGlyphName := map[string]rune{
		"space": ' ', "exclam": '!', "quotedbl": '"', "numbersign": '#',
		"dollar": '$', "percent": '%', "ampersand": '&', "quoteright": '\u2019',
		"parenleft": '(', "parenright": ')', "asterisk": '*', "plus": '+',
		"comma": ',', "hyphen": '-', "period": '.', "slash": '/',
		"colon": ':', "semicolon": ';', "less": '<', "equal": '=',
		"greater": '>', "question": '?', "at": '@', "bracketleft": '[',
		"backslash": '\\', "bracketright": ']', "asciicircum": '^',
		"underscore": '_', "quoteleft": '\u2018', "braceleft": '{',
		"bar": '|', "braceright": '}', "asciitilde": '~',
		"exclamdown": '\u00a1', "cent": '\u00a2', "sterling": '\u00a3',
		"currency": '\u00a4', "yen": '\u00a5', "section": '\u00a7',
		"dieresis": '\u00a8', "copyright": '\u00a9', "ordfeminine": '\u00aa',
		"guillemotleft": '\u00ab', "logicalnot": '\u00ac', "registered": '\u00ae',
		"macron": '\u00af', "degree": '\u00b0', "plusminus": '\u00b1',
		"twosuperior": '\u00b2', "threesuperior": '\u00b3', "acute": '\u00b4',
		"mu": '\u00b5', "paragraph": '\u00b6', "periodcentered": '\u00b7',
		"cedilla": '\u00b8', "onesuperior": '\u00b9', "ordmasculine": '\u00ba',
		"guillemotright": '\u00bb', "onequarter": '\u00bc', "onehalf": '\u00bd',
		"threequarters": '\u00be', "questiondown": '\u00bf', "AE": '\u00c6',
		"Eth": '\u00d0', "Thorn": '\u00de', "Oslash": '\u00d8',
		"OE": '\u0152', "ae": '\u00e6', "eth": '\u00f0', "thorn": '\u00fe',
		"oslash": '\u00f8', "oe": '\u0153', "germandbls": '\u00df',
		"dotlessi": '\u0131', "Lslash": '\u0141', "lslash": '\u0142',
		"fi": '\ufb01', "fl": '\ufb02', "endash": '\u2013',
		"emdash": '\u2014',
		"quotedblleft": '\u201c', "quotedblright": '\u201d',
		"quotesinglbase": '\u201a', "quotedblbase": '\u201e',
		"dagger": '\u2020', "daggerdbl": '\u2021', "bullet": '\u2022',
		"ellipsis": '\u2026', "perthousand": '\u2030', "circumflex": '\u02c6',
		"tilde": '\u02dc', "grave": '\u0060', "ring": '\u02da',
		"ogonek": '\u02db', "caron": '\u02c7', "hungarumlaut": '\u02dd',
		"breve": '\u02d8', "dotaccent": '\u02d9',
	}
	r, ok := unicodeByGlyphName[name]
	return r, ok
}

// IsStandardEncoding reports whether an explicit vector is identical to
// Adobe StandardEncoding.
func IsStandardEncoding(encoding [256]string) bool {
	return encoding == standardEncodingGlyphNames
}
