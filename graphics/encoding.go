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
		"dollar": '$', "percent": '%', "ampersand": '&', "quoteright": '’', "quotesingle": '\'',
		"parenleft": '(', "parenright": ')', "asterisk": '*', "plus": '+',
		"comma": ',', "hyphen": '-', "period": '.', "slash": '/',
		"zero": '0', "one": '1', "two": '2', "three": '3', "four": '4',
		"five": '5', "six": '6', "seven": '7', "eight": '8', "nine": '9',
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
	"asteriskmath": '\u2217',
	"minute": '\u2032',
	"club": '\u2663',
	"diamond": '\u2666',
	"heart": '\u2665',
	"spade": '\u2660',
	"second": '\u2033',
	"carriagereturn": '\u21b5',
	"aleph": '\u2135',
	"Ifraktur": '\u2111',
	"Rfraktur": '\u211c',
	"weierstrass": '\u2118',
	"registerserif": '\u00ae',
	"copyrightserif": '\u00a9',
	"trademarkserif": '\u2122',
	"dotmath": '\u22c5',
	"angleleft": '\u2329',
	"registersans": '\u00ae',
	"copyrightsans": '\u00a9',
	"trademarksans": '\u2122',
	"angleright": '\u232a',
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
		"approxequal": '\u2248', "angle": '\u2220', "because": '\u2235',
		"congruent": '\u2245', "emptyset": '\u2205', "element": '\u2208',
		"notelement": '\u2209', "intersection": '\u2229', "union": '\u222a',
		"lozenge": '\u25ca', "perpendicular": '\u22a5', "propersubset": '\u2282',
		"propersuperset": '\u2283', "reflexsubset": '\u2286', "reflexsuperset": '\u2287',
		"similar": '\u223c', "therefore": '\u2234', "proportional": '\u221d',
		"logicaland": '\u2227', "logicalor": '\u2228', "universal": '\u2200',
		"existential": '\u2203', "gradient": '\u2207', "nabla": '\u2207',
		"suchthat": '\u220b', "subset": '\u2282', "superset": '\u2283',
		"notsubset": '\u2284', "notsuperset": '\u2285',
		"subseteq": '\u2286', "superseteq": '\u2287',
		"equivalence": '\u2261', "identical": '\u2261',
		"notidentical": '\u2262', "minusplus": '\u2213',
		"circleplus": '\u2295', "circleminus": '\u2296',
		"circlemultiply": '\u2297', "circledot": '\u2299',
		"measuredangle": '\u2221', "parallel": '\u2225',
		"divides": '\u2223', "notdivides": '\u2224',
		"subsetneq": '\u228a', "supersetneq": '\u228b',
		"nsubseteq": '\u2288', "nsupseteq": '\u2289',
		"nless": '\u226e',
		"ngtr": '\u226f',
		"lessmuch": '\u226a',
		"greatermuch": '\u226b',
		"precedes": '\u227a',
		"succeeds": '\u227b',
		"preccurlyeq": '\u227c',
		"succcurlyeq": '\u227d',
		"precsim": '\u227e',
		"succsim": '\u227f',
		"nprec": '\u2280',
		"nsucc": '\u2281', "arrowleft": '\u2190', "arrowup": '\u2191',
		"arrowright": '\u2192', "arrowdown": '\u2193', "arrowboth": '\u2194',
		"arrowdblleft": '\u21d0', "arrowdblup": '\u21d1', "arrowdblright": '\u21d2',
		"arrowdbldown": '\u21d3', "arrowdblboth": '\u21d4',
		"Delta": '\u2206', "Omega": '\u2126',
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
		"Alpha": '\u0391', "Beta": '\u0392', "Gamma": '\u0393', "Epsilon": '\u0395',
		"Zeta": '\u0396', "Eta": '\u0397', "Theta": '\u0398', "Iota": '\u0399',
		"Kappa": '\u039a', "Lambda": '\u039b', "Mu": '\u039c', "Nu": '\u039d',
		"Xi": '\u039e', "Omicron": '\u039f', "Pi": '\u03a0', "Rho": '\u03a1',
		"Sigma": '\u03a3', "Tau": '\u03a4', "Upsilon": '\u03a5', "Phi": '\u03a6',
		"Chi": '\u03a7', "Psi": '\u03a8',
		"alpha": '\u03b1', "beta": '\u03b2', "gamma": '\u03b3', "delta": '\u03b4',
		"epsilon": '\u03b5', "zeta": '\u03b6', "eta": '\u03b7', "theta": '\u03b8',
		"iota": '\u03b9', "kappa": '\u03ba', "lambda": '\u03bb', "nu": '\u03bd',
		"xi": '\u03be', "omicron": '\u03bf', "pi": '\u03c0', "rho": '\u03c1',
		"sigma": '\u03c3', "sigma1": '\u03c2', "tau": '\u03c4', "upsilon": '\u03c5',
		"phi": '\u03c6', "chi": '\u03c7', "psi": '\u03c8', "omega": '\u03c9',
		"mugreek": '\u03bc', "theta1": '\u03d1', "Upsilon1": '\u03d2',
		"phi1": '\u03d5', "omega1": '\u03d6',
	}

// GlyphNameUnicodeSequence resolves a glyph name to one or more Unicode scalars.
// Adobe ligature names may encode multiple characters separated by underscores,
// and uni-prefixed names may contain multiple four-hex-digit Unicode values.

func stripGlyphNameSuffix(name string) (string, bool) {
	suffix := strings.IndexByte(name, '.')
	if suffix < 0 {
		return name, name != ""
	}
	// A stylistic suffix belongs to the complete glyph name. A dot before
	// an underscore would otherwise truncate a composite name and silently
	// discard the remaining Unicode sequence.
	if suffix == 0 || suffix == len(name)-1 || strings.Contains(name[suffix:], "_") {
		return "", false
	}
	return name[:suffix], true
}

func GlyphNameUnicodeSequence(name string) ([]rune, bool) {
	return glyphNameUnicodeSequence(name, false)
}

// GlyphNameUnicodeSequenceForFont resolves a glyph name using the font-specific
// rules in the Adobe Glyph List Specification. The ITC Zapf Dingbats list is
// consulted only for the ZapfDingbats PostScript font; all other fonts use AGL
// and the standard uni/u glyph-name conventions.
func GlyphNameUnicodeSequenceForFont(fontName, name string) ([]rune, bool) {
	return glyphNameUnicodeSequence(name, fontName == "ZapfDingbats")
}

// GlyphNameUnicodeForFont resolves a single Unicode scalar using the
// font-specific Adobe glyph-name rules. Multi-scalar glyph names are rejected.
func GlyphNameUnicodeForFont(fontName, name string) (rune, bool) {
	values, ok := GlyphNameUnicodeSequenceForFont(fontName, name)
	if !ok || len(values) != 1 {
		return 0, false
	}
	return values[0], true
}

func glyphNameUnicodeSequence(name string, zapfDingbats bool) ([]rune, bool) {
	var ok bool
	name, ok = stripGlyphNameSuffix(name)
	if !ok {
		return nil, false
	}
	if strings.Contains(name, "_") {
		parts := strings.Split(name, "_")
		result := make([]rune, 0, len(parts))
		for _, part := range parts {
			if part == "" {
				return nil, false
			}
			values, ok := glyphNameUnicodeSequence(part, zapfDingbats)
			if !ok {
				return nil, false
			}
			result = append(result, values...)
		}
		return result, len(result) > 0
	}
	if strings.HasPrefix(name, "uni") && len(name) >= 7 && (len(name)-3)%4 == 0 {
		return decodeUniGlyphNameSequence(name)
	}
	if zapfDingbats {
		if value, ok := zapfDingbatsUnicodeByGlyphName[name]; ok {
			return []rune{value}, true
		}
	}
	value, ok := GlyphNameUnicode(name)
	if !ok {
		return nil, false
	}
	return []rune{value}, true
}

// decodeUniGlyphNameSequence decodes an Adobe uniXXXX name as UTF-16 code
// units. It rejects unpaired surrogates rather than replacing them.
func decodeUniGlyphNameSequence(name string) ([]rune, bool) {
	units := make([]uint16, 0, (len(name)-3)/4)
	for offset := 3; offset < len(name); offset += 4 {
		value, err := strconv.ParseUint(name[offset:offset+4], 16, 16)
		if err != nil {
			return nil, false
		}
		units = append(units, uint16(value))
	}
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

// zapfDingbatsUnicodeByGlyphName follows Adobe's ITC Zapf Dingbats Glyph List v2.0.
// Copyright 2002-2019 Adobe (http://www.adobe.com/).
//
// Redistribution and use in source and binary forms, with or without
// modification, are permitted provided that the following conditions are met:
//
// 1. Redistributions of source code must retain the above copyright notice,
//    this list of conditions and the following disclaimer.
// 2. Redistributions in binary form must reproduce the above copyright notice,
//    this list of conditions and the following disclaimer in the documentation
//    and/or other materials provided with the distribution.
// 3. Neither the name of Adobe nor the names of its contributors may be used to
//    endorse or promote products derived from this software without specific
//    prior written permission.
//
// THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS"
// AND ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE
// IMPLIED WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE
// ARE DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS BE
// LIABLE FOR ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR
// CONSEQUENTIAL DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF
// SUBSTITUTE GOODS OR SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS
// INTERRUPTION) HOWEVER CAUSED AND ON ANY THEORY OF LIABILITY, WHETHER IN
// CONTRACT, STRICT LIABILITY, OR TORT (INCLUDING NEGLIGENCE OR OTHERWISE)
// ARISING IN ANY WAY OUT OF THE USE OF THIS SOFTWARE, EVEN IF ADVISED OF THE
// POSSIBILITY OF SUCH DAMAGE.
var zapfDingbatsUnicodeByGlyphName = map[string]rune{
	"a100": rune(0x275E),
	"a101": rune(0x2761),
	"a102": rune(0x2762),
	"a103": rune(0x2763),
	"a104": rune(0x2764),
	"a105": rune(0x2710),
	"a106": rune(0x2765),
	"a107": rune(0x2766),
	"a108": rune(0x2767),
	"a109": rune(0x2660),
	"a10": rune(0x2721),
	"a110": rune(0x2665),
	"a111": rune(0x2666),
	"a112": rune(0x2663),
	"a117": rune(0x2709),
	"a118": rune(0x2708),
	"a119": rune(0x2707),
	"a11": rune(0x261B),
	"a120": rune(0x2460),
	"a121": rune(0x2461),
	"a122": rune(0x2462),
	"a123": rune(0x2463),
	"a124": rune(0x2464),
	"a125": rune(0x2465),
	"a126": rune(0x2466),
	"a127": rune(0x2467),
	"a128": rune(0x2468),
	"a129": rune(0x2469),
	"a12": rune(0x261E),
	"a130": rune(0x2776),
	"a131": rune(0x2777),
	"a132": rune(0x2778),
	"a133": rune(0x2779),
	"a134": rune(0x277A),
	"a135": rune(0x277B),
	"a136": rune(0x277C),
	"a137": rune(0x277D),
	"a138": rune(0x277E),
	"a139": rune(0x277F),
	"a13": rune(0x270C),
	"a140": rune(0x2780),
	"a141": rune(0x2781),
	"a142": rune(0x2782),
	"a143": rune(0x2783),
	"a144": rune(0x2784),
	"a145": rune(0x2785),
	"a146": rune(0x2786),
	"a147": rune(0x2787),
	"a148": rune(0x2788),
	"a149": rune(0x2789),
	"a14": rune(0x270D),
	"a150": rune(0x278A),
	"a151": rune(0x278B),
	"a152": rune(0x278C),
	"a153": rune(0x278D),
	"a154": rune(0x278E),
	"a155": rune(0x278F),
	"a156": rune(0x2790),
	"a157": rune(0x2791),
	"a158": rune(0x2792),
	"a159": rune(0x2793),
	"a15": rune(0x270E),
	"a160": rune(0x2794),
	"a161": rune(0x2192),
	"a162": rune(0x27A3),
	"a163": rune(0x2194),
	"a164": rune(0x2195),
	"a165": rune(0x2799),
	"a166": rune(0x279B),
	"a167": rune(0x279C),
	"a168": rune(0x279D),
	"a169": rune(0x279E),
	"a16": rune(0x270F),
	"a170": rune(0x279F),
	"a171": rune(0x27A0),
	"a172": rune(0x27A1),
	"a173": rune(0x27A2),
	"a174": rune(0x27A4),
	"a175": rune(0x27A5),
	"a176": rune(0x27A6),
	"a177": rune(0x27A7),
	"a178": rune(0x27A8),
	"a179": rune(0x27A9),
	"a17": rune(0x2711),
	"a180": rune(0x27AB),
	"a181": rune(0x27AD),
	"a182": rune(0x27AF),
	"a183": rune(0x27B2),
	"a184": rune(0x27B3),
	"a185": rune(0x27B5),
	"a186": rune(0x27B8),
	"a187": rune(0x27BA),
	"a188": rune(0x27BB),
	"a189": rune(0x27BC),
	"a18": rune(0x2712),
	"a190": rune(0x27BD),
	"a191": rune(0x27BE),
	"a192": rune(0x279A),
	"a193": rune(0x27AA),
	"a194": rune(0x27B6),
	"a195": rune(0x27B9),
	"a196": rune(0x2798),
	"a197": rune(0x27B4),
	"a198": rune(0x27B7),
	"a199": rune(0x27AC),
	"a19": rune(0x2713),
	"a1": rune(0x2701),
	"a200": rune(0x27AE),
	"a201": rune(0x27B1),
	"a202": rune(0x2703),
	"a203": rune(0x2750),
	"a204": rune(0x2752),
	"a205": rune(0x276E),
	"a206": rune(0x2770),
	"a20": rune(0x2714),
	"a21": rune(0x2715),
	"a22": rune(0x2716),
	"a23": rune(0x2717),
	"a24": rune(0x2718),
	"a25": rune(0x2719),
	"a26": rune(0x271A),
	"a27": rune(0x271B),
	"a28": rune(0x271C),
	"a29": rune(0x2722),
	"a2": rune(0x2702),
	"a30": rune(0x2723),
	"a31": rune(0x2724),
	"a32": rune(0x2725),
	"a33": rune(0x2726),
	"a34": rune(0x2727),
	"a35": rune(0x2605),
	"a36": rune(0x2729),
	"a37": rune(0x272A),
	"a38": rune(0x272B),
	"a39": rune(0x272C),
	"a3": rune(0x2704),
	"a40": rune(0x272D),
	"a41": rune(0x272E),
	"a42": rune(0x272F),
	"a43": rune(0x2730),
	"a44": rune(0x2731),
	"a45": rune(0x2732),
	"a46": rune(0x2733),
	"a47": rune(0x2734),
	"a48": rune(0x2735),
	"a49": rune(0x2736),
	"a4": rune(0x260E),
	"a50": rune(0x2737),
	"a51": rune(0x2738),
	"a52": rune(0x2739),
	"a53": rune(0x273A),
	"a54": rune(0x273B),
	"a55": rune(0x273C),
	"a56": rune(0x273D),
	"a57": rune(0x273E),
	"a58": rune(0x273F),
	"a59": rune(0x2740),
	"a5": rune(0x2706),
	"a60": rune(0x2741),
	"a61": rune(0x2742),
	"a62": rune(0x2743),
	"a63": rune(0x2744),
	"a64": rune(0x2745),
	"a65": rune(0x2746),
	"a66": rune(0x2747),
	"a67": rune(0x2748),
	"a68": rune(0x2749),
	"a69": rune(0x274A),
	"a6": rune(0x271D),
	"a70": rune(0x274B),
	"a71": rune(0x25CF),
	"a72": rune(0x274D),
	"a73": rune(0x25A0),
	"a74": rune(0x274F),
	"a75": rune(0x2751),
	"a76": rune(0x25B2),
	"a77": rune(0x25BC),
	"a78": rune(0x25C6),
	"a79": rune(0x2756),
	"a7": rune(0x271E),
	"a81": rune(0x25D7),
	"a82": rune(0x2758),
	"a83": rune(0x2759),
	"a84": rune(0x275A),
	"a85": rune(0x276F),
	"a86": rune(0x2771),
	"a87": rune(0x2772),
	"a88": rune(0x2773),
	"a89": rune(0x2768),
	"a8": rune(0x271F),
	"a90": rune(0x2769),
	"a91": rune(0x276C),
	"a92": rune(0x276D),
	"a93": rune(0x276A),
	"a94": rune(0x276B),
	"a95": rune(0x2774),
	"a96": rune(0x2775),
	"a97": rune(0x275B),
	"a98": rune(0x275C),
	"a99": rune(0x275D),
	"a9": rune(0x2720),
}

func GlyphNameUnicode(name string) (rune, bool) {
	// Adobe glyph names may carry a stylistic suffix (for example,
	// A.swash). The suffix identifies a glyph variant, not different text.
	var ok bool
	name, ok = stripGlyphNameSuffix(name)
	if !ok {
		return 0, false
	}
	if len(name) == 1 {
		return rune(name[0]), true
	}
	// Adobe uni names encode UTF-16 code units. A multi-unit name may
	// still represent one scalar when it contains a valid surrogate pair.
	if strings.HasPrefix(name, "uni") && len(name) >= 7 && (len(name)-3)%4 == 0 {
		values, valid := decodeUniGlyphNameSequence(name)
		if !valid || len(values) != 1 {
			return 0, false
		}
		return values[0], true
	}
	// Support the Adobe uXXXXX convention for glyphs whose Unicode scalar
	// is not listed in the compact built-in AGL table.
	if strings.HasPrefix(name, "u") && len(name) >= 5 && len(name) <= 7 {
		value, err := strconv.ParseUint(name[1:], 16, 32)
		if err == nil && value <= utf8.MaxRune && utf8.ValidRune(rune(value)) {
			return rune(value), true
		}
	}

	if r, ok := unicodeByGlyphName[name]; ok {
		return r, true
	}
	return 0, false
}

// IsStandardEncoding reports whether an explicit vector is identical to
// Adobe StandardEncoding.
func IsStandardEncoding(encoding [256]string) bool {
	return encoding == standardEncodingGlyphNames
}
