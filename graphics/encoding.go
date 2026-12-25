package graphics

import (
	"strconv"
	"strings"
	"unicode/utf16"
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
// unicodeByGlyphName is the compact Adobe glyph-name mapping used for text extraction.
var unicodeByGlyphName = map[string]rune{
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
		"currency": '\u00a4', "yen": '\u00a5', "florin": '\u0192', "section": '\u00a7', "fraction": '\u2044',
		"dieresis": '\u00a8', "copyright": '\u00a9', "ordfeminine": '\u00aa',
		"guillemotleft": '\u00ab', "guilsinglleft": '\u2039', "guilsinglright": '\u203a', "logicalnot": '\u00ac', "registered": '\u00ae',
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
		"Euro": '\u20ac', "trademark": '\u2122', "servicemark": '\u2120',
		"minus": '\u2212', "multiply": '\u00d7', "divide": '\u00f7',
		"notequal": '\u2260', "lessequal": '\u2264', "greaterequal": '\u2265',
		"infinity": '\u221e', "partialdiff": '\u2202', "summation": '\u2211',
		"product": '\u220f', "radical": '\u221a', "integral": '\u222b',
		"approxequal": '\u2248', "Delta": '\u2206', "Omega": '\u2126',
		"Aacute": '\u00c1', "aacute": '\u00e1', "Abreve": '\u0102', "abreve": '\u0103',
		"Acircumflex": '\u00c2', "acircumflex": '\u00e2', "Adieresis": '\u00c4', "adieresis": '\u00e4',
		"Agrave": '\u00c0', "agrave": '\u00e0', "Aring": '\u00c5', "aring": '\u00e5',
		"Atilde": '\u00c3', "atilde": '\u00e3', "Cacute": '\u0106', "cacute": '\u0107',
		"Ccaron": '\u010c', "ccaron": '\u010d', "Ccedilla": '\u00c7', "ccedilla": '\u00e7',
		"Dcaron": '\u010e', "dcaron": '\u010f', "Eacute": '\u00c9', "eacute": '\u00e9',
		"Ecaron": '\u011a', "ecaron": '\u011b', "Ecircumflex": '\u00ca', "ecircumflex": '\u00ea',
		"Edieresis": '\u00cb', "edieresis": '\u00eb', "Egrave": '\u00c8', "egrave": '\u00e8',
		"Emacron": '\u0112', "emacron": '\u0113', "Gbreve": '\u011e', "gbreve": '\u011f',
		"Iacute": '\u00cd', "iacute": '\u00ed', "Icircumflex": '\u00ce', "icircumflex": '\u00ee',
		"Idieresis": '\u00cf', "idieresis": '\u00ef', "Igrave": '\u00cc', "igrave": '\u00ec',
		"Lacute": '\u0139', "lacute": '\u013a', "Lcaron": '\u013d', "lcaron": '\u013e',
		"Nacute": '\u0143', "nacute": '\u0144', "Ncaron": '\u0147', "ncaron": '\u0148',
		"Ntilde": '\u00d1', "ntilde": '\u00f1', "Oacute": '\u00d3', "oacute": '\u00f3',
		"Ocircumflex": '\u00d4', "ocircumflex": '\u00f4', "Odieresis": '\u00d6', "odieresis": '\u00f6',
		"Ograve": '\u00d2', "ograve": '\u00f2', "Otilde": '\u00d5', "otilde": '\u00f5',
		"Racute": '\u0154', "racute": '\u0155', "Rcaron": '\u0158', "rcaron": '\u0159',
		"Sacute": '\u015a', "sacute": '\u015b', "Scaron": '\u0160', "scaron": '\u0161',
		"Tcaron": '\u0164', "tcaron": '\u0165', "Uacute": '\u00da', "uacute": '\u00fa',
		"Ucircumflex": '\u00db', "ucircumflex": '\u00fb', "Udieresis": '\u00dc', "udieresis": '\u00fc',
		"Ugrave": '\u00d9', "ugrave": '\u00f9', "Uhungarumlaut": '\u0170', "uhungarumlaut": '\u0171',
		"Yacute": '\u00dd', "yacute": '\u00fd', "Ydieresis": '\u0178', "ydieresis": '\u00ff',
		"Zacute": '\u0179', "zacute": '\u017a', "Zcaron": '\u017d', "zcaron": '\u017e',
		"Alpha": '\u0391', "Beta": '\u0392', "Gamma": '\u0393', "Theta": '\u0398',
		"Lambda": '\u039b', "Xi": '\u039e', "Pi": '\u03a0', "Sigma": '\u03a3',
		"Upsilon": '\u03a5', "Phi": '\u03a6', "Psi": '\u03a8',
		"alpha": '\u03b1', "beta": '\u03b2', "gamma": '\u03b3', "delta": '\u03b4',
		"epsilon": '\u03b5', "zeta": '\u03b6', "eta": '\u03b7', "theta": '\u03b8',
		"iota": '\u03b9', "kappa": '\u03ba', "lambda": '\u03bb', "nu": '\u03bd',
		"xi": '\u03be', "pi": '\u03c0', "rho": '\u03c1', "sigma": '\u03c3',
		"tau": '\u03c4', "upsilon": '\u03c5', "phi": '\u03c6', "chi": '\u03c7',
		"psi": '\u03c8', "omega": '\u03c9',
	}

// GlyphNameUnicodeSequence resolves a glyph name to one or more Unicode scalars.
// Adobe ligature names may encode multiple characters separated by underscores,
// and uni-prefixed names may contain multiple four-hex-digit Unicode values.
func GlyphNameUnicodeSequence(name string) ([]rune, bool) {
	if suffix := strings.IndexByte(name, '.'); suffix >= 0 {
		name = name[:suffix]
	}
	if strings.Contains(name, "_") {
		parts := strings.Split(name, "_")
		result := make([]rune, 0, len(parts))
		for _, part := range parts {
			if part == "" {
				return nil, false
			}
			values, ok := GlyphNameUnicodeSequence(part)
			if !ok {
				return nil, false
			}
			result = append(result, values...)
		}
		return result, len(result) > 0
	}
	if strings.HasPrefix(name, "uni") && len(name) > 7 && (len(name)-3)%4 == 0 {
		units := make([]uint16, 0, (len(name)-3)/4)
		for offset := 3; offset < len(name); offset += 4 {
			value, err := strconv.ParseUint(name[offset:offset+4], 16, 16)
			if err != nil {
				return nil, false
			}
			units = append(units, uint16(value))
		}
		// Adobe uniXXXX names encode UTF-16 code units. Accept valid
		// surrogate pairs for supplementary-plane characters, but reject
		// isolated or incorrectly ordered surrogates instead of silently
		// turning them into U+FFFD.
		for index, unit := range units {
			switch {
			case unit >= 0xD800 && unit <= 0xDBFF:
				if index+1 >= len(units) || units[index+1] < 0xDC00 || units[index+1] > 0xDFFF {
					return nil, false
				}
			case unit >= 0xDC00 && unit <= 0xDFFF:
				if index == 0 || units[index-1] < 0xD800 || units[index-1] > 0xDBFF {
					return nil, false
				}
			}
		}
		result := utf16.Decode(units)
		if len(result) == 0 {
			return nil, false
		}
		for _, value := range result {
			if !utf8.ValidRune(value) {
				return nil, false
			}
		}
		return result, true
	}
	value, ok := GlyphNameUnicode(name)
	if !ok {
		return nil, false
	}
	return []rune{value}, true
}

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

	r, ok := unicodeByGlyphName[name]
	return r, ok
}

// IsStandardEncoding reports whether an explicit vector is identical to
// Adobe StandardEncoding.
func IsStandardEncoding(encoding [256]string) bool {
	return encoding == standardEncodingGlyphNames
}
, "percent": '%', "ampersand": '&', "quotesingle": '\u0027', "quoteright": '\u2019',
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
		"Euro": '\u20ac', "trademark": '\u2122', "servicemark": '\u2120',
		"minus": '\u2212', "multiply": '\u00d7', "divide": '\u00f7',
		"notequal": '\u2260', "lessequal": '\u2264', "greaterequal": '\u2265',
		"infinity": '\u221e', "partialdiff": '\u2202', "summation": '\u2211',
		"product": '\u220f', "radical": '\u221a', "integral": '\u222b',
		"approxequal": '\u2248', "Delta": '\u2206', "Omega": '\u2126',
		"Aacute": '\u00c1', "aacute": '\u00e1', "Abreve": '\u0102', "abreve": '\u0103',
		"Acircumflex": '\u00c2', "acircumflex": '\u00e2', "Adieresis": '\u00c4', "adieresis": '\u00e4',
		"Agrave": '\u00c0', "agrave": '\u00e0', "Aring": '\u00c5', "aring": '\u00e5',
		"Atilde": '\u00c3', "atilde": '\u00e3', "Cacute": '\u0106', "cacute": '\u0107',
		"Ccaron": '\u010c', "ccaron": '\u010d', "Ccedilla": '\u00c7', "ccedilla": '\u00e7',
		"Dcaron": '\u010e', "dcaron": '\u010f', "Eacute": '\u00c9', "eacute": '\u00e9',
		"Ecaron": '\u011a', "ecaron": '\u011b', "Ecircumflex": '\u00ca', "ecircumflex": '\u00ea',
		"Edieresis": '\u00cb', "edieresis": '\u00eb', "Egrave": '\u00c8', "egrave": '\u00e8',
		"Emacron": '\u0112', "emacron": '\u0113', "Gbreve": '\u011e', "gbreve": '\u011f',
		"Iacute": '\u00cd', "iacute": '\u00ed', "Icircumflex": '\u00ce', "icircumflex": '\u00ee',
		"Idieresis": '\u00cf', "idieresis": '\u00ef', "Igrave": '\u00cc', "igrave": '\u00ec',
		"Lacute": '\u0139', "lacute": '\u013a', "Lcaron": '\u013d', "lcaron": '\u013e',
		"Nacute": '\u0143', "nacute": '\u0144', "Ncaron": '\u0147', "ncaron": '\u0148',
		"Ntilde": '\u00d1', "ntilde": '\u00f1', "Oacute": '\u00d3', "oacute": '\u00f3',
		"Ocircumflex": '\u00d4', "ocircumflex": '\u00f4', "Odieresis": '\u00d6', "odieresis": '\u00f6',
		"Ograve": '\u00d2', "ograve": '\u00f2', "Otilde": '\u00d5', "otilde": '\u00f5',
		"Racute": '\u0154', "racute": '\u0155', "Rcaron": '\u0158', "rcaron": '\u0159',
		"Sacute": '\u015a', "sacute": '\u015b', "Scaron": '\u0160', "scaron": '\u0161',
		"Tcaron": '\u0164', "tcaron": '\u0165', "Uacute": '\u00da', "uacute": '\u00fa',
		"Ucircumflex": '\u00db', "ucircumflex": '\u00fb', "Udieresis": '\u00dc', "udieresis": '\u00fc',
		"Ugrave": '\u00d9', "ugrave": '\u00f9', "Uhungarumlaut": '\u0170', "uhungarumlaut": '\u0171',
		"Yacute": '\u00dd', "yacute": '\u00fd', "Ydieresis": '\u0178', "ydieresis": '\u00ff',
		"Zacute": '\u0179', "zacute": '\u017a', "Zcaron": '\u017d', "zcaron": '\u017e',
		"Alpha": '\u0391', "Beta": '\u0392', "Gamma": '\u0393', "Theta": '\u0398',
		"Lambda": '\u039b', "Xi": '\u039e', "Pi": '\u03a0', "Sigma": '\u03a3',
		"Upsilon": '\u03a5', "Phi": '\u03a6', "Psi": '\u03a8',
		"alpha": '\u03b1', "beta": '\u03b2', "gamma": '\u03b3', "delta": '\u03b4',
		"epsilon": '\u03b5', "zeta": '\u03b6', "eta": '\u03b7', "theta": '\u03b8',
		"iota": '\u03b9', "kappa": '\u03ba', "lambda": '\u03bb', "nu": '\u03bd',
		"xi": '\u03be', "pi": '\u03c0', "rho": '\u03c1', "sigma": '\u03c3',
		"tau": '\u03c4', "upsilon": '\u03c5', "phi": '\u03c6', "chi": '\u03c7',
		"psi": '\u03c8', "omega": '\u03c9',
	}

// GlyphNameUnicodeSequence resolves a glyph name to one or more Unicode scalars.
// Adobe ligature names may encode multiple characters separated by underscores,
// and uni-prefixed names may contain multiple four-hex-digit Unicode values.
func GlyphNameUnicodeSequence(name string) ([]rune, bool) {
	if suffix := strings.IndexByte(name, '.'); suffix >= 0 {
		name = name[:suffix]
	}
	if strings.Contains(name, "_") {
		parts := strings.Split(name, "_")
		result := make([]rune, 0, len(parts))
		for _, part := range parts {
			if part == "" {
				return nil, false
			}
			values, ok := GlyphNameUnicodeSequence(part)
			if !ok {
				return nil, false
			}
			result = append(result, values...)
		}
		return result, len(result) > 0
	}
	if strings.HasPrefix(name, "uni") && len(name) > 7 && (len(name)-3)%4 == 0 {
		units := make([]uint16, 0, (len(name)-3)/4)
		for offset := 3; offset < len(name); offset += 4 {
			value, err := strconv.ParseUint(name[offset:offset+4], 16, 16)
			if err != nil {
				return nil, false
			}
			units = append(units, uint16(value))
		}
		// Adobe uniXXXX names encode UTF-16 code units. Accept valid
		// surrogate pairs for supplementary-plane characters, but reject
		// isolated or incorrectly ordered surrogates instead of silently
		// turning them into U+FFFD.
		for index, unit := range units {
			switch {
			case unit >= 0xD800 && unit <= 0xDBFF:
				if index+1 >= len(units) || units[index+1] < 0xDC00 || units[index+1] > 0xDFFF {
					return nil, false
				}
			case unit >= 0xDC00 && unit <= 0xDFFF:
				if index == 0 || units[index-1] < 0xD800 || units[index-1] > 0xDBFF {
					return nil, false
				}
			}
		}
		result := utf16.Decode(units)
		if len(result) == 0 {
			return nil, false
		}
		for _, value := range result {
			if !utf8.ValidRune(value) {
				return nil, false
			}
		}
		return result, true
	}
	value, ok := GlyphNameUnicode(name)
	if !ok {
		return nil, false
	}
	return []rune{value}, true
}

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

	r, ok := unicodeByGlyphName[name]
	return r, ok
}

// IsStandardEncoding reports whether an explicit vector is identical to
// Adobe StandardEncoding.
func IsStandardEncoding(encoding [256]string) bool {
	return encoding == standardEncodingGlyphNames
}
, "percent": '%', "ampersand": '&', "quoteright": '\u2019',
		"parenleft": '(', "parenright": ')', "asterisk": '*', "plus": '+',
		"comma": ',', "hyphen": '-', "period": '.', "slash": '/',
		"colon": ':', "semicolon": ';', "less": '<', "equal": '=',
		"greater": '>', "question": '?', "at": '@', "bracketleft": '[',
		"backslash": '\\', "bracketright": ']', "asciicircum": '^',
		"underscore": '_', "quoteleft": '\u2018', "braceleft": '{',
		"bar": '|', "braceright": '}', "asciitilde": '~',
		"exclamdown": '\u00a1', "cent": '\u00a2', "sterling": '\u00a3',
		"currency": '\u00a4', "yen": '\u00a5', "section": '\u00a7', "fraction": '\u2044',
		"dieresis": '\u00a8', "copyright": '\u00a9', "ordfeminine": '\u00aa',
		"guillemotleft": '\u00ab', "guilsinglleft": '\u2039', "guilsinglright": '\u203a', "logicalnot": '\u00ac', "registered": '\u00ae',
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
		"Euro": '\u20ac', "trademark": '\u2122', "servicemark": '\u2120',
		"minus": '\u2212', "multiply": '\u00d7', "divide": '\u00f7',
		"notequal": '\u2260', "lessequal": '\u2264', "greaterequal": '\u2265',
		"infinity": '\u221e', "partialdiff": '\u2202', "summation": '\u2211',
		"product": '\u220f', "radical": '\u221a', "integral": '\u222b',
		"approxequal": '\u2248', "Delta": '\u2206', "Omega": '\u2126',
		"Aacute": '\u00c1', "aacute": '\u00e1', "Abreve": '\u0102', "abreve": '\u0103',
		"Acircumflex": '\u00c2', "acircumflex": '\u00e2', "Adieresis": '\u00c4', "adieresis": '\u00e4',
		"Agrave": '\u00c0', "agrave": '\u00e0', "Aring": '\u00c5', "aring": '\u00e5',
		"Atilde": '\u00c3', "atilde": '\u00e3', "Cacute": '\u0106', "cacute": '\u0107',
		"Ccaron": '\u010c', "ccaron": '\u010d', "Ccedilla": '\u00c7', "ccedilla": '\u00e7',
		"Dcaron": '\u010e', "dcaron": '\u010f', "Eacute": '\u00c9', "eacute": '\u00e9',
		"Ecaron": '\u011a', "ecaron": '\u011b', "Ecircumflex": '\u00ca', "ecircumflex": '\u00ea',
		"Edieresis": '\u00cb', "edieresis": '\u00eb', "Egrave": '\u00c8', "egrave": '\u00e8',
		"Emacron": '\u0112', "emacron": '\u0113', "Gbreve": '\u011e', "gbreve": '\u011f',
		"Iacute": '\u00cd', "iacute": '\u00ed', "Icircumflex": '\u00ce', "icircumflex": '\u00ee',
		"Idieresis": '\u00cf', "idieresis": '\u00ef', "Igrave": '\u00cc', "igrave": '\u00ec',
		"Lacute": '\u0139', "lacute": '\u013a', "Lcaron": '\u013d', "lcaron": '\u013e',
		"Nacute": '\u0143', "nacute": '\u0144', "Ncaron": '\u0147', "ncaron": '\u0148',
		"Ntilde": '\u00d1', "ntilde": '\u00f1', "Oacute": '\u00d3', "oacute": '\u00f3',
		"Ocircumflex": '\u00d4', "ocircumflex": '\u00f4', "Odieresis": '\u00d6', "odieresis": '\u00f6',
		"Ograve": '\u00d2', "ograve": '\u00f2', "Otilde": '\u00d5', "otilde": '\u00f5',
		"Racute": '\u0154', "racute": '\u0155', "Rcaron": '\u0158', "rcaron": '\u0159',
		"Sacute": '\u015a', "sacute": '\u015b', "Scaron": '\u0160', "scaron": '\u0161',
		"Tcaron": '\u0164', "tcaron": '\u0165', "Uacute": '\u00da', "uacute": '\u00fa',
		"Ucircumflex": '\u00db', "ucircumflex": '\u00fb', "Udieresis": '\u00dc', "udieresis": '\u00fc',
		"Ugrave": '\u00d9', "ugrave": '\u00f9', "Uhungarumlaut": '\u0170', "uhungarumlaut": '\u0171',
		"Yacute": '\u00dd', "yacute": '\u00fd', "Ydieresis": '\u0178', "ydieresis": '\u00ff',
		"Zacute": '\u0179', "zacute": '\u017a', "Zcaron": '\u017d', "zcaron": '\u017e',
		"Alpha": '\u0391', "Beta": '\u0392', "Gamma": '\u0393', "Theta": '\u0398',
		"Lambda": '\u039b', "Xi": '\u039e', "Pi": '\u03a0', "Sigma": '\u03a3',
		"Upsilon": '\u03a5', "Phi": '\u03a6', "Psi": '\u03a8',
		"alpha": '\u03b1', "beta": '\u03b2', "gamma": '\u03b3', "delta": '\u03b4',
		"epsilon": '\u03b5', "zeta": '\u03b6', "eta": '\u03b7', "theta": '\u03b8',
		"iota": '\u03b9', "kappa": '\u03ba', "lambda": '\u03bb', "nu": '\u03bd',
		"xi": '\u03be', "pi": '\u03c0', "rho": '\u03c1', "sigma": '\u03c3',
		"tau": '\u03c4', "upsilon": '\u03c5', "phi": '\u03c6', "chi": '\u03c7',
		"psi": '\u03c8', "omega": '\u03c9',
	}

// GlyphNameUnicodeSequence resolves a glyph name to one or more Unicode scalars.
// Adobe ligature names may encode multiple characters separated by underscores,
// and uni-prefixed names may contain multiple four-hex-digit Unicode values.
func GlyphNameUnicodeSequence(name string) ([]rune, bool) {
	if suffix := strings.IndexByte(name, '.'); suffix >= 0 {
		name = name[:suffix]
	}
	if strings.Contains(name, "_") {
		parts := strings.Split(name, "_")
		result := make([]rune, 0, len(parts))
		for _, part := range parts {
			if part == "" {
				return nil, false
			}
			values, ok := GlyphNameUnicodeSequence(part)
			if !ok {
				return nil, false
			}
			result = append(result, values...)
		}
		return result, len(result) > 0
	}
	if strings.HasPrefix(name, "uni") && len(name) > 7 && (len(name)-3)%4 == 0 {
		units := make([]uint16, 0, (len(name)-3)/4)
		for offset := 3; offset < len(name); offset += 4 {
			value, err := strconv.ParseUint(name[offset:offset+4], 16, 16)
			if err != nil {
				return nil, false
			}
			units = append(units, uint16(value))
		}
		// Adobe uniXXXX names encode UTF-16 code units. Accept valid
		// surrogate pairs for supplementary-plane characters, but reject
		// isolated or incorrectly ordered surrogates instead of silently
		// turning them into U+FFFD.
		for index, unit := range units {
			switch {
			case unit >= 0xD800 && unit <= 0xDBFF:
				if index+1 >= len(units) || units[index+1] < 0xDC00 || units[index+1] > 0xDFFF {
					return nil, false
				}
			case unit >= 0xDC00 && unit <= 0xDFFF:
				if index == 0 || units[index-1] < 0xD800 || units[index-1] > 0xDBFF {
					return nil, false
				}
			}
		}
		result := utf16.Decode(units)
		if len(result) == 0 {
			return nil, false
		}
		for _, value := range result {
			if !utf8.ValidRune(value) {
				return nil, false
			}
		}
		return result, true
	}
	value, ok := GlyphNameUnicode(name)
	if !ok {
		return nil, false
	}
	return []rune{value}, true
}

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

	r, ok := unicodeByGlyphName[name]
	return r, ok
}

// IsStandardEncoding reports whether an explicit vector is identical to
// Adobe StandardEncoding.
func IsStandardEncoding(encoding [256]string) bool {
	return encoding == standardEncodingGlyphNames
}
, "percent": '%', "ampersand": '&', "quotesingle": '\u0027', "quoteright": '\u2019',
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
		"Euro": '\u20ac', "trademark": '\u2122', "servicemark": '\u2120',
		"minus": '\u2212', "multiply": '\u00d7', "divide": '\u00f7',
		"notequal": '\u2260', "lessequal": '\u2264', "greaterequal": '\u2265',
		"infinity": '\u221e', "partialdiff": '\u2202', "summation": '\u2211',
		"product": '\u220f', "radical": '\u221a', "integral": '\u222b',
		"approxequal": '\u2248', "Delta": '\u2206', "Omega": '\u2126',
		"Aacute": '\u00c1', "aacute": '\u00e1', "Abreve": '\u0102', "abreve": '\u0103',
		"Acircumflex": '\u00c2', "acircumflex": '\u00e2', "Adieresis": '\u00c4', "adieresis": '\u00e4',
		"Agrave": '\u00c0', "agrave": '\u00e0', "Aring": '\u00c5', "aring": '\u00e5',
		"Atilde": '\u00c3', "atilde": '\u00e3', "Cacute": '\u0106', "cacute": '\u0107',
		"Ccaron": '\u010c', "ccaron": '\u010d', "Ccedilla": '\u00c7', "ccedilla": '\u00e7',
		"Dcaron": '\u010e', "dcaron": '\u010f', "Eacute": '\u00c9', "eacute": '\u00e9',
		"Ecaron": '\u011a', "ecaron": '\u011b', "Ecircumflex": '\u00ca', "ecircumflex": '\u00ea',
		"Edieresis": '\u00cb', "edieresis": '\u00eb', "Egrave": '\u00c8', "egrave": '\u00e8',
		"Emacron": '\u0112', "emacron": '\u0113', "Gbreve": '\u011e', "gbreve": '\u011f',
		"Iacute": '\u00cd', "iacute": '\u00ed', "Icircumflex": '\u00ce', "icircumflex": '\u00ee',
		"Idieresis": '\u00cf', "idieresis": '\u00ef', "Igrave": '\u00cc', "igrave": '\u00ec',
		"Lacute": '\u0139', "lacute": '\u013a', "Lcaron": '\u013d', "lcaron": '\u013e',
		"Nacute": '\u0143', "nacute": '\u0144', "Ncaron": '\u0147', "ncaron": '\u0148',
		"Ntilde": '\u00d1', "ntilde": '\u00f1', "Oacute": '\u00d3', "oacute": '\u00f3',
		"Ocircumflex": '\u00d4', "ocircumflex": '\u00f4', "Odieresis": '\u00d6', "odieresis": '\u00f6',
		"Ograve": '\u00d2', "ograve": '\u00f2', "Otilde": '\u00d5', "otilde": '\u00f5',
		"Racute": '\u0154', "racute": '\u0155', "Rcaron": '\u0158', "rcaron": '\u0159',
		"Sacute": '\u015a', "sacute": '\u015b', "Scaron": '\u0160', "scaron": '\u0161',
		"Tcaron": '\u0164', "tcaron": '\u0165', "Uacute": '\u00da', "uacute": '\u00fa',
		"Ucircumflex": '\u00db', "ucircumflex": '\u00fb', "Udieresis": '\u00dc', "udieresis": '\u00fc',
		"Ugrave": '\u00d9', "ugrave": '\u00f9', "Uhungarumlaut": '\u0170', "uhungarumlaut": '\u0171',
		"Yacute": '\u00dd', "yacute": '\u00fd', "Ydieresis": '\u0178', "ydieresis": '\u00ff',
		"Zacute": '\u0179', "zacute": '\u017a', "Zcaron": '\u017d', "zcaron": '\u017e',
		"Alpha": '\u0391', "Beta": '\u0392', "Gamma": '\u0393', "Theta": '\u0398',
		"Lambda": '\u039b', "Xi": '\u039e', "Pi": '\u03a0', "Sigma": '\u03a3',
		"Upsilon": '\u03a5', "Phi": '\u03a6', "Psi": '\u03a8',
		"alpha": '\u03b1', "beta": '\u03b2', "gamma": '\u03b3', "delta": '\u03b4',
		"epsilon": '\u03b5', "zeta": '\u03b6', "eta": '\u03b7', "theta": '\u03b8',
		"iota": '\u03b9', "kappa": '\u03ba', "lambda": '\u03bb', "nu": '\u03bd',
		"xi": '\u03be', "pi": '\u03c0', "rho": '\u03c1', "sigma": '\u03c3',
		"tau": '\u03c4', "upsilon": '\u03c5', "phi": '\u03c6', "chi": '\u03c7',
		"psi": '\u03c8', "omega": '\u03c9',
	}

// GlyphNameUnicodeSequence resolves a glyph name to one or more Unicode scalars.
// Adobe ligature names may encode multiple characters separated by underscores,
// and uni-prefixed names may contain multiple four-hex-digit Unicode values.
func GlyphNameUnicodeSequence(name string) ([]rune, bool) {
	if suffix := strings.IndexByte(name, '.'); suffix >= 0 {
		name = name[:suffix]
	}
	if strings.Contains(name, "_") {
		parts := strings.Split(name, "_")
		result := make([]rune, 0, len(parts))
		for _, part := range parts {
			if part == "" {
				return nil, false
			}
			values, ok := GlyphNameUnicodeSequence(part)
			if !ok {
				return nil, false
			}
			result = append(result, values...)
		}
		return result, len(result) > 0
	}
	if strings.HasPrefix(name, "uni") && len(name) > 7 && (len(name)-3)%4 == 0 {
		units := make([]uint16, 0, (len(name)-3)/4)
		for offset := 3; offset < len(name); offset += 4 {
			value, err := strconv.ParseUint(name[offset:offset+4], 16, 16)
			if err != nil {
				return nil, false
			}
			units = append(units, uint16(value))
		}
		// Adobe uniXXXX names encode UTF-16 code units. Accept valid
		// surrogate pairs for supplementary-plane characters, but reject
		// isolated or incorrectly ordered surrogates instead of silently
		// turning them into U+FFFD.
		for index, unit := range units {
			switch {
			case unit >= 0xD800 && unit <= 0xDBFF:
				if index+1 >= len(units) || units[index+1] < 0xDC00 || units[index+1] > 0xDFFF {
					return nil, false
				}
			case unit >= 0xDC00 && unit <= 0xDFFF:
				if index == 0 || units[index-1] < 0xD800 || units[index-1] > 0xDBFF {
					return nil, false
				}
			}
		}
		result := utf16.Decode(units)
		if len(result) == 0 {
			return nil, false
		}
		for _, value := range result {
			if !utf8.ValidRune(value) {
				return nil, false
			}
		}
		return result, true
	}
	value, ok := GlyphNameUnicode(name)
	if !ok {
		return nil, false
	}
	return []rune{value}, true
}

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

	r, ok := unicodeByGlyphName[name]
	return r, ok
}

// IsStandardEncoding reports whether an explicit vector is identical to
// Adobe StandardEncoding.
func IsStandardEncoding(encoding [256]string) bool {
	return encoding == standardEncodingGlyphNames
}
