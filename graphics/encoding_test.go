package graphics

import (
	"math"
	"testing"
)

func TestStandardEncodingPrintableASCII(t *testing.T) {
	for code := byte(32); code <= 126; code++ {
		name, ok := StandardEncodingGlyphName(code)
		if !ok || name == "" {
			t.Fatalf("glyph name for %d = %q, %v", code, name, ok)
		}
		got, found := StandardEncodingCode(name)
		if !found || got != code {
			t.Fatalf("reverse lookup %q = %d, %v; want %d", name, got, found, code)
		}
	}
}

func TestStandardEncodingDefinedSlotsRoundTrip(t *testing.T) {
	for code := 0; code < 256; code++ {
		name, ok := StandardEncodingGlyphName(byte(code))
		if !ok {
			continue
		}
		got, found := StandardEncodingCode(name)
		if !found || int(got) != code {
			t.Errorf("code %d (%q) reverse lookup = %d, %v", code, name, got, found)
		}
	}
}

func TestStandardEncodingExtendedGlyphs(t *testing.T) {
	tests := []struct {
		code byte
		name string
	}{
		{161, "exclamdown"}, {174, "fi"}, {175, "fl"}, {177, "endash"},
		{178, "dagger"}, {188, "ellipsis"}, {193, "grave"}, {208, "emdash"},
		{225, "AE"}, {234, "OE"}, {241, "ae"}, {245, "dotlessi"},
		{251, "germandbls"},
	}
	for _, tt := range tests {
		name, ok := StandardEncodingGlyphName(tt.code)
		if !ok || name != tt.name {
			t.Errorf("code %d = %q, %v; want %q", tt.code, name, ok, tt.name)
		}
		code, ok := StandardEncodingCode(tt.name)
		if !ok || code != tt.code {
			t.Errorf("name %q = %d, %v; want %d", tt.name, code, ok, tt.code)
		}
	}
}

func TestStandardEncodingNotdefAndUnknownGlyph(t *testing.T) {
	for _, code := range []byte{0, 31, 127, 160, 176, 181, 190, 192, 224, 252, 255} {
		if name, ok := StandardEncodingGlyphName(code); ok || name != "" {
			t.Errorf("undefined code %d = %q, %v", code, name, ok)
		}
	}
	upper, upperOK := StandardEncodingCode("A")
	lower, lowerOK := StandardEncodingCode("a")
	if !upperOK || !lowerOK || upper != 65 || lower != 97 {
		t.Fatalf("case-sensitive lookups: A=(%d,%v), a=(%d,%v)", upper, upperOK, lower, lowerOK)
	}
	if _, ok := StandardEncodingCode("Aacute"); ok {
		t.Fatal("unexpected Aacute mapping")
	}
}


func TestStandardEncodingGlyphsHaveUnicodeMappings(t *testing.T) {
	for code, name := range standardEncodingGlyphNames {
		if name == "" {
			continue
		}
		if _, ok := GlyphNameUnicode(name); !ok {
			t.Errorf("StandardEncoding code %d glyph %q has no Unicode mapping", code, name)
		}
	}
}

func TestGlyphNameUnicode(t *testing.T) {
	cases := map[string]rune{
		"A": 'A',
		"space": ' ',
		"quoteright": '\u2019',
		"quoteleft": '\u2018',
		"fi": '\ufb01',
		"AE": '\u00c6',
		"emdash": '\u2014',
	}
	for name, want := range cases {
		got, ok := GlyphNameUnicode(name)
		if !ok || got != want {
			t.Errorf("GlyphNameUnicode(%q) = %U, %v; want %U", name, got, ok, want)
		}
	}
	if _, ok := GlyphNameUnicode("unmappedGlyphName"); ok {
		t.Fatal("unknown glyph name unexpectedly received a Unicode mapping")
	}
}

func TestGlyphNameUnicodeStandardEncodingPreviouslyMissing(t *testing.T) {
	cases := map[string]rune{
		"fraction": '\u2044',
		"florin": '\u0192',
		"dollar": '$',
		"percent": '%',
		"ampersand": '&',
		"quoteright": '\u2019',
		"quotesingle": '\u0027',
		"guilsinglleft": '\u2039',
		"guilsinglright": '\u203a',
		"zero": '0',
		"one": '1',
		"two": '2',
		"three": '3',
		"four": '4',
		"five": '5',
		"six": '6',
		"seven": '7',
		"eight": '8',
		"nine": '9',
	}
	for name, want := range cases {
		got, ok := GlyphNameUnicode(name)
		if !ok || got != want {
			t.Errorf("GlyphNameUnicode(%q) = %U, %v; want %U", name, got, ok, want)
		}
	}
}
func TestGlyphNameUnicodeSupportsSuffixAndUnicodeConventions(t *testing.T) {
	cases := map[string]rune{
		"A.swash": 'A',
		"quoteright.alt": '\u2019',
		"uni03A9": '\u03A9',
		"u1F600": '\U0001F600',
	}
	for name, want := range cases {
		got, ok := GlyphNameUnicode(name)
		if !ok || got != want {
			t.Errorf("GlyphNameUnicode(%q) = %U, %v; want %U", name, got, ok, want)
		}
	}
	for _, name := range []string{"uniD800", "uD800", "uniZZZZ", "u110000", "u123"} {
		if _, ok := GlyphNameUnicode(name); ok {
			t.Errorf("GlyphNameUnicode(%q) unexpectedly accepted an invalid scalar", name)
		}
	}
}

func TestGlyphNameUnicodeSequenceSupportsLigaturesAndUniNames(t *testing.T) {
	cases := map[string]string{
		"f_f_i":           "ffi",
		"uni00660069":     "fi",
		"uni0001":         "\u0001",
		"uni000B":         "\u000b",
		"uniFFFE":         "\ufffe",
		"f_f_i.alt":       "ffi",
		"uni03A903B1":     "\u03a9\u03b1",
		"uniD83DDE00":     "\U0001f600",
		"uniD83DDE00.alt": "\U0001f600",
		"uniD83DDE000061": "\U0001f600a",
		"f_uniD83DDE00_i": "f\U0001f600i",
	}
	for name, want := range cases {
		got, ok := GlyphNameUnicodeSequence(name)
		if !ok || string(got) != want {
			t.Errorf("GlyphNameUnicodeSequence(%q) = %q, %v; want %q", name, string(got), ok, want)
		}
		if len([]rune(want)) == 1 {
			single, singleOK := GlyphNameUnicode(name)
			if !singleOK || single != []rune(want)[0] {
				t.Errorf("GlyphNameUnicode(%q) = %U, %v; want %U, true", name, single, singleOK, []rune(want)[0])
			}
		} else if single, singleOK := GlyphNameUnicode(name); singleOK {
			t.Errorf("GlyphNameUnicode(%q) = %U, unexpectedly accepted a multi-scalar sequence", name, single)
		}
	}
	for _, name := range []string{"f__i", "uni0066ZZZZ", "uniD8000061", "uniD83D", "uniDE00", "uniDE00D83D", "uniD83D0061", "unknown_part"} {
		if _, ok := GlyphNameUnicodeSequence(name); ok {
			t.Errorf("GlyphNameUnicodeSequence(%q) unexpectedly succeeded", name)
		}
		if _, ok := GlyphNameUnicode(name); ok {
			t.Errorf("GlyphNameUnicode(%q) unexpectedly succeeded", name)
		}
	}
}

func TestGlyphNameUnicodeExtendedAdobeGlyphNames(t *testing.T) {
	cases := map[string]rune{
		"Aacute": '\u00c1',
		"eacute": '\u00e9',
		"Odieresis": '\u00d6',
		"ograve": '\u00f2',
		"Scaron": '\u0160',
		"Euro": '\u20ac',
		"trademark": '\u2122',
		"alpha": '\u03b1',
		"Omicron": '\u039f',
		"omicron": '\u03bf',
		"Alpha": '\u0391',
		"Epsilon": '\u0395',
		"Zeta": '\u0396',
		"Eta": '\u0397',
		"Iota": '\u0399',
		"Kappa": '\u039a',
		"Mu": '\u039c',
		"Nu": '\u039d',
		"Rho": '\u03a1',
		"Tau": '\u03a4',
		"Chi": '\u03a7',
		"mugreek": '\u03bc',
		"sigma1": '\u03c2',
		"theta1": '\u03d1',
		"Upsilon1": '\u03d2',
		"phi1": '\u03d5',
		"omega1": '\u03d6',
		"Omega": '\u2126',
		"notequal": '\u2260',
		"lozenge": '\u25ca',
		"therefore": '\u2234',
		"perpendicular": '\u22a5',
		"element": '\u2208',
		"notelement": '\u2209',
		"intersection": '\u2229',
		"union": '\u222a',
		"propersubset": '\u2282',
		"reflexsubset": '\u2286',
		"similar": '\u223c',
		"congruent": '\u2245',
		"logicaland": '\u2227',
		"logicalor": '\u2228',
		"universal": '\u2200',
		"existential": '\u2203',
		"gradient": '\u2207',
		"nabla": '\u2207',
		"suchthat": '\u220b',
		"subset": '\u2282',
		"superset": '\u2283',
		"notsubset": '\u2284',
		"notsuperset": '\u2285',
		"subseteq": '\u2286',
		"superseteq": '\u2287',
		"equivalence": '\u2261',
		"identical": '\u2261',
		"notidentical": '\u2262',
		"minusplus": '\u2213',
		"circleplus": '\u2295',
		"circleminus": '\u2296',
		"circlemultiply": '\u2297',
		"circledot": '\u2299',
		"measuredangle": '\u2221',
		"parallel": '\u2225',
		"divides": '\u2223',
		"notdivides": '\u2224',
		"subsetneq": '\u228a',
		"supersetneq": '\u228b',
		"nsubseteq": '\u2288',
		"nsupseteq": '\u2289',
		"arrowleft": '\u2190',
		"arrowup": '\u2191',
		"arrowright": '\u2192',
		"arrowdown": '\u2193',
		"arrowboth": '\u2194',
		"arrowdblleft": '\u21d0',
		"arrowdblup": '\u21d1',
		"arrowdblright": '\u21d2',
		"arrowdbldown": '\u21d3',
		"arrowdblboth": '\u21d4',
		"Eacute.alt": '\u00c9',
	}
	for name, want := range cases {
		got, ok := GlyphNameUnicode(name)
		if !ok || got != want {
			t.Errorf("GlyphNameUnicode(%q) = %U, %v; want %U", name, got, ok, want)
		}
	}
}

func TestIsStandardEncoding(t *testing.T) {
	if !IsStandardEncoding(standardEncodingGlyphNames) {
		t.Fatal("StandardEncoding vector was not recognized")
	}
	custom := standardEncodingGlyphNames
	custom['A'] = "quoteright"
	if IsStandardEncoding(custom) {
		t.Fatal("custom Encoding was incorrectly recognized as StandardEncoding")
	}
}


func TestGlyphNameUnicodeSequenceSupportsFullScalarNames(t *testing.T) {
	cases := map[string]string{
		"u0000":          "\u0000",
		"uD7FF":          "\uD7FF",
		"uE000":          "\uE000",
		"uFFFF":          "\uFFFF",
		"u10000":         "\U00010000",
		"u10FFFF":        "\U0010FFFF",
		"u1F600.alt":     "\U0001F600",
		"u1F600_u10FFFF": "\U0001F600\U0010FFFF",
		"u1234":          "\u1234",
		"u":              "u",
	}
	for name, want := range cases {
		got, ok := GlyphNameUnicodeSequence(name)
		if !ok || string(got) != want {
			t.Errorf("GlyphNameUnicodeSequence(%q) = %q, %v; want %q", name, string(got), ok, want)
		}
		if len([]rune(want)) == 1 {
			single, singleOK := GlyphNameUnicode(name)
			if !singleOK || single != []rune(want)[0] {
				t.Errorf("GlyphNameUnicode(%q) = %U, %v; want %U, true", name, single, singleOK, []rune(want)[0])
			}
		} else if single, singleOK := GlyphNameUnicode(name); singleOK {
			t.Errorf("GlyphNameUnicode(%q) = %U, unexpectedly accepted a multi-scalar sequence", name, single)
		}
	}
	for _, name := range []string{"uD800", "uDFFF", "u110000", "uXYZ1", "u123"} {
		if got, ok := GlyphNameUnicodeSequence(name); ok {
			t.Errorf("GlyphNameUnicodeSequence(%q) = %q, unexpectedly succeeded", name, string(got))
		}
	}
}


func TestGlyphNameUnicodeSequenceRejectsSuffixBeforeCompositeSeparator(t *testing.T) {
	for _, name := range []string{"f.alt_i", "A.swash_B", "f._i", "A."} {
		if got, ok := GlyphNameUnicodeSequence(name); ok {
			t.Errorf("GlyphNameUnicodeSequence(%q) = %q, unexpectedly accepted malformed suffix placement", name, string(got))
		}
		if got, ok := GlyphNameUnicode(name); ok {
			t.Errorf("GlyphNameUnicode(%q) = %U, unexpectedly accepted malformed suffix placement", name, got)
		}
	}
	for name, want := range map[string]string{
		"f_i.alt": "fi",
		"A_B.swash": "AB",
	} {
		got, ok := GlyphNameUnicodeSequence(name)
		if !ok || string(got) != want {
			t.Errorf("GlyphNameUnicodeSequence(%q) = %q, %v; want %q", name, string(got), ok, want)
		}
	}
}

func TestGlyphNameUnicodeSequenceSupportsConsecutiveUTF16SurrogatePairs(t *testing.T) {
	cases := map[string]string{
		"uniD800DC00D800DC01": "\U00010000\U00010001",
		"uniD800DC00D83DDE00": "\U00010000\U0001F600",
		"uniD83DDE00D800DC00": "\U0001F600\U00010000",
	}
	for name, want := range cases {
		got, ok := GlyphNameUnicodeSequence(name)
		if !ok || string(got) != want {
			t.Errorf("GlyphNameUnicodeSequence(%q) = %q, %v; want %q", name, string(got), ok, want)
		}
		if scalar, scalarOK := GlyphNameUnicode(name); scalarOK {
			t.Errorf("GlyphNameUnicode(%q) = %U, unexpectedly accepted multiple Unicode scalars", name, scalar)
		}
	}
	for _, name := range []string{
		"uniD800DC00DC01",
		"uniD800D800DC00",
		"uniDC00D800DC00",
		"uniD800DC00D800",
	} {
		if got, ok := GlyphNameUnicodeSequence(name); ok {
			t.Errorf("GlyphNameUnicodeSequence(%q) = %q, unexpectedly accepted malformed UTF-16", name, string(got))
		}
		if scalar, ok := GlyphNameUnicode(name); ok {
			t.Errorf("GlyphNameUnicode(%q) = %U, unexpectedly accepted malformed UTF-16", name, scalar)
		}
	}
}


func TestGlyphNameUnicodeAdditionalOrderRelations(t *testing.T) {
	cases := map[string]rune{
		"nless": '\u226e', "ngtr": '\u226f',
		"lessmuch": '\u226a', "greatermuch": '\u226b',
		"precedes": '\u227a', "succeeds": '\u227b',
		"preccurlyeq": '\u227c', "succcurlyeq": '\u227d',
		"precsim": '\u227e', "succsim": '\u227f',
		"nprec": '\u2280', "nsucc": '\u2281',
	}
	for name, want := range cases {
		got, ok := GlyphNameUnicode(name)
		if !ok || got != want {
			t.Errorf("GlyphNameUnicode(%q) = %U, %v; want %U", name, got, ok, want)
		}
		sequence, sequenceOK := GlyphNameUnicodeSequence(name)
		if !sequenceOK || len(sequence) != 1 || sequence[0] != want {
			t.Errorf("GlyphNameUnicodeSequence(%q) = %q, %v; want [%U]", name, string(sequence), sequenceOK, want)
		}
	}
}


func TestZapfDingbatsGlyphNamesDecodeToUnicode(t *testing.T) {
	want := map[string]rune{
		"a1": 0x2701, "a2": 0x2702, "a202": 0x2703, "a3": 0x2704,
		"a4": 0x260E, "a5": 0x2706, "a119": 0x2707, "a118": 0x2708,
		"a117": 0x2709, "a11": 0x261B, "a12": 0x261E, "a13": 0x270C,
		"a14": 0x270D, "a15": 0x270E, "a16": 0x270F, "a105": 0x2710,
		"a17": 0x2711, "a18": 0x2712, "a19": 0x2713, "a20": 0x2714,
		"a21": 0x2715, "a22": 0x2716, "a23": 0x2717, "a24": 0x2718,
		"a25": 0x2719, "a26": 0x271A, "a27": 0x271B, "a28": 0x271C,
		"a6": 0x271D, "a7": 0x271E, "a8": 0x271F, "a9": 0x2720,
		"a10": 0x2721, "a29": 0x2722, "a30": 0x2723, "a31": 0x2724,
		"a32": 0x2725, "a33": 0x2726, "a34": 0x2727, "a35": 0x2605,
		"a36": 0x2729, "a37": 0x272A, "a109": 0x2660, "a110": 0x2665,
		"a111": 0x2666, "a112": 0x2663,
	}
	for name, expected := range want {
		got, ok := GlyphNameUnicodeForFont("ZapfDingbats", name)
		if !ok || got != expected {
			t.Errorf("GlyphNameUnicode(%q) = %U, %v; want %U", name, got, ok, expected)
		}
		sequence, sequenceOK := GlyphNameUnicodeSequenceForFont("ZapfDingbats", name)
		if !sequenceOK || len(sequence) != 1 || sequence[0] != expected {
			t.Errorf("GlyphNameUnicodeSequence(%q) = %q, %v; want [%U]", name, string(sequence), sequenceOK, expected)
		}
	}

	// Every glyph exposed by the built-in ZapfDingbats encoding must have a
	// Unicode extraction mapping, including glyphs outside the basic symbol row.
	font, err := NewFont("ZapfDingbats", Identity())
	if err != nil {
		t.Fatal(err)
	}
	for code := 0; code < 256; code++ {
		name, ok := font.GlyphName(byte(code))
		if !ok {
			continue
		}
		if _, mapped := GlyphNameUnicodeSequenceForFont("ZapfDingbats", name); !mapped {
			t.Errorf("ZapfDingbats code 0x%02X glyph %q has no Unicode mapping", code, name)
		}
	}
	if _, ok := GlyphNameUnicode("a1"); ok {
		t.Fatal("generic glyph-name resolver unexpectedly applied the ZapfDingbats-only a1 mapping")
	}
	if _, ok := GlyphNameUnicodeSequence("a1"); ok {
		t.Fatal("generic glyph-name sequence resolver unexpectedly applied the ZapfDingbats-only a1 mapping")
	}
	for _, fontName := range []string{"Helvetica", "Times-Roman", "CustomFont"} {
		if _, ok := GlyphNameUnicodeSequenceForFont(fontName, "a1"); ok {
			t.Errorf("%s unexpectedly resolved ZapfDingbats-only glyph a1", fontName)
		}
	}
	if got, ok := GlyphNameUnicodeSequenceForFont("ZapfDingbats", "a1"); !ok || string(got) != "✁" {
		t.Errorf("ZapfDingbats a1 = %q, %v; want U+2701", string(got), ok)
	}

}

func TestCore14SymbolicEncodingsHaveAFMMetrics(t *testing.T) {
	tests := []struct {
		fontName string
		encoding map[byte]string
		widths   map[string]uint16
	}{
		{fontName: "Symbol", encoding: symbolEncodingGlyphNames, widths: symbolAFMWidths},
		{fontName: "ZapfDingbats", encoding: zapfDingbatsEncodingGlyphNames, widths: zapfDingbatsAFMWidths},
	}

	for _, tt := range tests {
		t.Run(tt.fontName, func(t *testing.T) {
			if len(tt.encoding) == 0 {
				t.Fatal("built-in encoding is empty")
			}
			font, err := NewFont(tt.fontName, Matrix{A: 0.001, D: 0.001})
			if err != nil {
				t.Fatalf("NewFont: %v", err)
			}
			for code, glyphName := range tt.encoding {
				if glyphName == "" {
					t.Errorf("encoding byte 0x%02X has an empty glyph name", code)
					continue
				}
				advance := tt.widths[glyphName]
				if advance == 0 {
					t.Errorf("encoding byte 0x%02X glyph %q has no positive AFM advance", code, glyphName)
					continue
				}
				width, err := font.StringWidth([]byte{code})
				if err != nil {
					t.Errorf("StringWidth for byte 0x%02X glyph %q: %v", code, glyphName, err)
					continue
				}
				want := float64(advance) / 1000
				if math.Abs(width.X-want) > 1e-9 || math.Abs(width.Y) > 1e-9 {
					t.Errorf("byte 0x%02X glyph %q StringWidth = %+v; want (%.3f,0) from AFM advance %d", code, glyphName, width, want, advance)
				}
			}
		})
	}
}

// TestSymbolEncodingGlyphNamesDecodeToUnicode verifies Unicode extraction for
// every semantic glyph in the built-in Symbol encoding. Composite construction
// pieces intentionally have no standalone Unicode character.
func TestSymbolEncodingGlyphNamesDecodeToUnicode(t *testing.T) {
	constructionGlyphs := map[string]bool{
		"radicalex": true, "arrowvertex": true, "arrowhorizex": true,
		"parenlefttp": true, "parenleftex": true, "parenleftbt": true,
		"bracketlefttp": true, "bracketleftex": true, "bracketleftbt": true,
		"bracelefttp": true, "braceleftmid": true, "braceleftbt": true, "braceex": true,
		"integraltp": true, "integralex": true, "integralbt": true,
		"parenrighttp": true, "parenrightex": true, "parenrightbt": true,
		"bracketrighttp": true, "bracketrightex": true, "bracketrightbt": true,
		"bracerighttp": true, "bracerightmid": true, "bracerightbt": true,
	}
	for code, name := range symbolEncodingGlyphNames {
		if _, ok := GlyphNameUnicodeSequenceForFont("Symbol", name); ok {
			continue
		}
		if !constructionGlyphs[name] {
			t.Errorf("Symbol code 0x%02X glyph %q has no Unicode mapping and is not a construction component", code, name)
		}
	}
	for name, want := range map[string]rune{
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
	} {
		got, ok := GlyphNameUnicodeForFont("Symbol", name)
		if !ok || got != want {
			t.Errorf("Symbol glyph %q = %U, %v; want %U", name, got, ok, want)
		}
	}
}
