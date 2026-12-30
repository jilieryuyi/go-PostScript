package render

import (
	"bytes"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"testing"

	"github.com/jilieryuyi/go-PostScript/graphics"
)

// TestPDFVectorPagesShareToUnicodeAcrossDistinctFontsAndPreserveInputs
// verifies that independent font dictionaries can share one identical CMap
// stream without mutating caller-owned page resource maps.
func TestPDFVectorPagesShareToUnicodeAcrossDistinctFontsAndPreserveInputs(t *testing.T) {
	cmap := []byte("begincmap\n/CIDInit /ProcSet findresource begin\nendcmap\n")
	pages := []pdfVectorPage{
		{
			content: []byte("BT /F1 12 Tf ET"),
			fonts: map[string]pdfFontResource{
				"F1": {
					BaseFont: "Helvetica",
					ToUnicode: append([]byte(nil), cmap...),
					ToUnicodeMap: map[byte]rune{0x41: 'A'},
					ToUnicodeSequences: map[byte][]rune{0x41: {'A'}},
				},
			},
		},
		{
			content: []byte("BT /F2 12 Tf ET"),
			fonts: map[string]pdfFontResource{
				"F2": {
					BaseFont: "Courier",
					ToUnicode: append([]byte(nil), cmap...),
					ToUnicodeMap: map[byte]rune{0x41: 'A'},
					ToUnicodeSequences: map[byte][]rune{0x41: {'A'}},
				},
			},
		},
	}

	pdf, err := buildVectorPagesPDF(pages, 100, 100)
	if err != nil {
		t.Fatalf("build multi-page PDF: %v", err)
	}

	if count := bytes.Count(pdf, []byte("/Type /Font")); count != 2 {
		t.Fatalf("font object count = %d, want 2 distinct font dictionaries", count)
	}
	if count := bytes.Count(pdf, cmap); count != 1 {
		t.Fatalf("serialized ToUnicode CMap payload count = %d, want 1 shared stream", count)
	}

	references := regexp.MustCompile(`/ToUnicode ([0-9]+) 0 R`).FindAllSubmatch(pdf, -1)
	if len(references) != 2 {
		t.Fatalf("ToUnicode references = %d, want 2 font references", len(references))
	}
	if !bytes.Equal(references[0][1], references[1][1]) {
		t.Fatalf("distinct fonts reference different ToUnicode objects %s and %s",
			references[0][1], references[1][1])
	}

	for index, name := range []string{"F1", "F2"} {
		font, exists := pages[index].fonts[name]
		if !exists {
			t.Fatalf("caller page %d lost font resource %q", index+1, name)
		}
		if !bytes.Equal(font.ToUnicode, cmap) || font.ToUnicodeMap[0x41] != 'A' ||
			!bytes.Equal([]byte(string(font.ToUnicodeSequences[0x41])), []byte("A")) {
			t.Fatalf("caller page %d font resource %q was modified", index+1, name)
		}
	}
}

// TestPDFVectorPagesKeepDistinctToUnicodeMappingsForEquivalentFonts verifies
// that otherwise identical BaseFont and Encoding resources remain separate
// when their ToUnicode CMap payloads differ.
func TestPDFVectorPagesKeepDistinctToUnicodeMappingsForEquivalentFonts(t *testing.T) {
	firstCMap := pdfToUnicodeCMapSequences(map[byte][]rune{0x41: {'A'}})
	secondCMap := pdfToUnicodeCMapSequences(map[byte][]rune{0x41: {'B'}})
	pages := []pdfVectorPage{
		{
			content: []byte("BT /F1 12 Tf <41> Tj ET"),
			fonts: map[string]pdfFontResource{
				"F1": {
					BaseFont: "Helvetica",
					ToUnicode: firstCMap,
				},
			},
		},
		{
			content: []byte("BT /F2 12 Tf <41> Tj ET"),
			fonts: map[string]pdfFontResource{
				"F2": {
					BaseFont: "Helvetica",
					ToUnicode: secondCMap,
				},
			},
		},
	}

	pdf, err := buildVectorPagesPDF(pages, 100, 100)
	if err != nil {
		t.Fatalf("build PDF with equivalent font encodings and distinct ToUnicode maps: %v", err)
	}
	if count := bytes.Count(pdf, []byte("/BaseFont /Helvetica")); count != 2 {
		t.Fatalf("serialized Helvetica font dictionaries = %d; want 2 distinct ToUnicode maps", count)
	}
	fontReferences := regexp.MustCompile(`/(?:F1|F2) ([0-9]+) 0 R`).FindAllSubmatch(pdf, -1)
	if len(fontReferences) != len(pages) {
		t.Fatalf("page-local font references = %d; want %d", len(fontReferences), len(pages))
	}
	if bytes.Equal(fontReferences[0][1], fontReferences[1][1]) {
		t.Fatalf("fonts with distinct ToUnicode maps unexpectedly share font object %s", fontReferences[0][1])
	}
	toUnicodeReferences := regexp.MustCompile(`/ToUnicode ([0-9]+) 0 R`).FindAllSubmatch(pdf, -1)
	if len(toUnicodeReferences) != 2 {
		t.Fatalf("ToUnicode references = %d; want 2 distinct CMap references", len(toUnicodeReferences))
	}
	if bytes.Equal(toUnicodeReferences[0][1], toUnicodeReferences[1][1]) {
		t.Fatalf("different ToUnicode payloads unexpectedly share CMap object %s", toUnicodeReferences[0][1])
	}
	for index, cmap := range [][]byte{firstCMap, secondCMap} {
		if count := bytes.Count(pdf, cmap); count != 1 {
			t.Errorf("ToUnicode payload %d occurs %d times; want exactly one stream", index+1, count)
		}
	}
	for _, mapping := range [][]byte{[]byte("<41> <0041>"), []byte("<41> <0042>")} {
		if count := bytes.Count(pdf, mapping); count != 1 {
			t.Errorf("distinct ToUnicode mapping %q occurs %d times; want exactly once", mapping, count)
		}
	}
}

// TestPDFVectorPagesDoNotShareFontsWhenOnlyOneHasToUnicode verifies
// that an absent ToUnicode stream is not treated as equivalent to a present
// stream when the BaseFont and Encoding are otherwise identical.
func TestPDFVectorPagesDoNotShareFontsWhenOnlyOneHasToUnicode(t *testing.T) {
	cmap := pdfToUnicodeCMapSequences(map[byte][]rune{0x41: {'A'}})
	pages := []pdfVectorPage{
		{
			content: []byte("BT /F1 12 Tf <41> Tj ET"),
			fonts: map[string]pdfFontResource{
				"F1": {BaseFont: "Helvetica"},
			},
		},
		{
			content: []byte("BT /F2 12 Tf <41> Tj ET"),
			fonts: map[string]pdfFontResource{
				"F2": {
					BaseFont: "Helvetica",
					ToUnicode: cmap,
				},
			},
		},
	}

	pdf, err := buildVectorPagesPDF(pages, 100, 100)
	if err != nil {
		t.Fatalf("build PDF with and without ToUnicode: %v", err)
	}
	fontReferences := regexp.MustCompile(`/(?:F1|F2) ([0-9]+) 0 R`).FindAllSubmatch(pdf, -1)
	if len(fontReferences) != len(pages) {
		t.Fatalf("page-local font references = %d; want %d", len(fontReferences), len(pages))
	}
	if bytes.Equal(fontReferences[0][1], fontReferences[1][1]) {
		t.Fatalf("font without ToUnicode unexpectedly shares font object %s with mapped font", fontReferences[0][1])
	}
	toUnicodeReferences := regexp.MustCompile(`/ToUnicode ([0-9]+) 0 R`).FindAllSubmatch(pdf, -1)
	if len(toUnicodeReferences) != 1 {
		t.Fatalf("ToUnicode references = %d; want exactly one mapped-font reference", len(toUnicodeReferences))
	}
	if count := bytes.Count(pdf, cmap); count != 1 {
		t.Fatalf("serialized ToUnicode CMap payload count = %d; want 1", count)
	}
	if !bytes.Contains(pdf, []byte("<41> <0041>")) {
		t.Fatal("mapped font ToUnicode CMap is missing its A mapping")
	}
}

// TestPDFVectorPageAliasesShareEquivalentFontResource verifies that
// multiple resource names on one page can reference one equivalent font object.
func TestPDFVectorPageAliasesShareEquivalentFontResource(t *testing.T) {
	cmap := pdfToUnicodeCMapSequences(map[byte][]rune{0x41: {'A'}})
	pages := []pdfVectorPage{{
		content: []byte("BT /F1 12 Tf /F2 12 Tf <41> Tj ET"),
		fonts: map[string]pdfFontResource{
			"F1": {BaseFont: "Helvetica", ToUnicode: append([]byte(nil), cmap...)},
			"F2": {BaseFont: "Helvetica", ToUnicode: append([]byte(nil), cmap...)},
		},
	}}

	pdf, err := buildVectorPagesPDF(pages, 100, 100)
	if err != nil {
		t.Fatalf("build PDF with equivalent font aliases: %v", err)
	}
	fontReferences := regexp.MustCompile(`/(F[12]) ([0-9]+) 0 R`).FindAllSubmatch(pdf, -1)
	if len(fontReferences) != 2 {
		t.Fatalf("page font aliases = %d; want both F1 and F2", len(fontReferences))
	}
	if !bytes.Equal(fontReferences[0][1], []byte("F1")) || !bytes.Equal(fontReferences[1][1], []byte("F2")) {
		t.Fatalf("page font aliases = %q and %q; want F1 and F2", fontReferences[0][1], fontReferences[1][1])
	}
	if !bytes.Equal(fontReferences[0][2], fontReferences[1][2]) {
		t.Fatalf("equivalent aliases reference different font objects %s and %s", fontReferences[0][2], fontReferences[1][2])
	}
	if count := bytes.Count(pdf, []byte("/Type /Font")); count != 1 {
		t.Fatalf("serialized font dictionaries = %d; want one shared object", count)
	}
	if count := bytes.Count(pdf, cmap); count != 1 {
		t.Fatalf("serialized ToUnicode CMap payload count = %d; want one stream", count)
	}
}

// TestPDFVectorPageAliasesMergeDistinctUnicodeMappings verifies that
// equivalent same-page font aliases contribute to one complete ToUnicode map.
func TestPDFVectorPageAliasesMergeDistinctUnicodeMappings(t *testing.T) {
	pages := []pdfVectorPage{{
		content: []byte("BT /F1 12 Tf /F2 12 Tf <41> Tj ET"),
		fonts: map[string]pdfFontResource{
			"F1": {
				BaseFont: "Helvetica",
				ToUnicodeMap: map[byte]rune{0x41: 'A'},
			},
			"F2": {
				BaseFont: "Helvetica",
				ToUnicodeMap: map[byte]rune{0x42: 'B'},
			},
		},
	}}

	pdf, err := buildVectorPagesPDF(pages, 100, 100)
	if err != nil {
		t.Fatalf("build PDF with complementary font aliases: %v", err)
	}
	fontReferences := regexp.MustCompile(`/(F[12]) ([0-9]+) 0 R`).FindAllSubmatch(pdf, -1)
	if len(fontReferences) != 2 {
		t.Fatalf("page font aliases = %d; want both F1 and F2", len(fontReferences))
	}
	if !bytes.Equal(fontReferences[0][2], fontReferences[1][2]) {
		t.Fatalf("complementary aliases reference different font objects %s and %s", fontReferences[0][2], fontReferences[1][2])
	}
	if count := bytes.Count(pdf, []byte("/Type /Font")); count != 1 {
		t.Fatalf("serialized font dictionaries = %d; want one merged font object", count)
	}
	for _, mapping := range [][]byte{[]byte("<41> <0041>"), []byte("<42> <0042>")} {
		if count := bytes.Count(pdf, mapping); count != 1 {
			t.Errorf("merged ToUnicode mapping %q occurs %d times; want exactly once", mapping, count)
		}
	}
	if count := bytes.Count(pdf, []byte("begincmap")); count != 1 {
		t.Fatalf("serialized ToUnicode CMaps = %d; want one merged CMap", count)
	}
	if got := pages[0].fonts["F1"].ToUnicodeMap; len(got) != 1 || got[0x41] != 'A' {
		t.Errorf("caller F1 mappings changed: %#v; want only 41 => A", got)
	}
	if got := pages[0].fonts["F2"].ToUnicodeMap; len(got) != 1 || got[0x42] != 'B' {
		t.Errorf("caller F2 mappings changed: %#v; want only 42 => B", got)
	}
}

// TestPDFVectorPagesMergeScalarAndSequenceUnicodeMappings verifies that
// scalar mappings collected on one page are retained when another page adds
// multi-rune mappings to the same serialized font resource.
func TestPDFVectorPagesMergeScalarAndSequenceUnicodeMappings(t *testing.T) {
	pages := []pdfVectorPage{
		{
			content: []byte("BT /F1 12 Tf <41> Tj ET"),
			fonts: map[string]pdfFontResource{
				"F1": {
					BaseFont: "Helvetica",
					ToUnicodeMap: map[byte]rune{0x41: 'A'},
				},
			},
		},
		{
			content: []byte("BT /F1 12 Tf <42> Tj ET"),
			fonts: map[string]pdfFontResource{
				"F1": {
					BaseFont: "Helvetica",
					ToUnicodeMap: map[byte]rune{0x42: 'f'},
					ToUnicodeSequences: map[byte][]rune{0x42: {'f', 'i'}},
				},
			},
		},
	}

	pdf, err := buildVectorPagesPDF(pages, 100, 100)
	if err != nil {
		t.Fatalf("build multi-page PDF with mixed Unicode mappings: %v", err)
	}
	for _, mapping := range [][]byte{
		[]byte("<41> <0041>"),
		[]byte("<42> <00660069>"),
	} {
		if !bytes.Contains(pdf, mapping) {
			t.Errorf("merged ToUnicode CMap is missing mapping %q", mapping)
		}
	}
	first := pages[0].fonts["F1"]
	if len(first.ToUnicodeMap) != 1 || first.ToUnicodeMap[0x41] != 'A' || len(first.ToUnicodeSequences) != 0 {
		t.Errorf("first caller font mappings changed: scalars=%#v sequences=%#v", first.ToUnicodeMap, first.ToUnicodeSequences)
	}
	second := pages[1].fonts["F1"]
	if len(second.ToUnicodeMap) != 1 || second.ToUnicodeMap[0x42] != 'f' || len(second.ToUnicodeSequences) != 1 || string(second.ToUnicodeSequences[0x42]) != "fi" {
		t.Errorf("second caller font mappings changed: scalars=%#v sequences=%#v", second.ToUnicodeMap, second.ToUnicodeSequences)
	}
}


// TestPDFVectorPagesRejectConflictingScalarAndSequenceUnicodeMappings
// verifies that a scalar mapping cannot silently disagree with the first
// rune of a multi-rune mapping for the same font code on another page.
func TestPDFVectorPagesRejectConflictingScalarAndSequenceUnicodeMappings(t *testing.T) {
	pages := []pdfVectorPage{
		{
			fonts: map[string]pdfFontResource{
				"F1": {
					BaseFont: "Helvetica",
					ToUnicodeMap: map[byte]rune{0x42: 'g'},
				},
			},
		},
		{
			fonts: map[string]pdfFontResource{
				"F1": {
					BaseFont: "Helvetica",
					ToUnicodeMap: map[byte]rune{0x42: 'f'},
					ToUnicodeSequences: map[byte][]rune{0x42: {'f', 'i'}},
				},
			},
		},
	}

	output, err := buildVectorPagesPDF(pages, 100, 100)
	if !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("build PDF with conflicting scalar and sequence mappings error = %v; want ErrInvalidOptions", err)
	}
	if output != nil {
		t.Fatalf("failed build returned %d bytes; want nil output", len(output))
	}
	if pages[0].fonts["F1"].ToUnicodeMap[0x42] != 'g' {
		t.Fatal("failed PDF build mutated the caller's scalar mapping")
	}
	if got := string(pages[1].fonts["F1"].ToUnicodeSequences[0x42]); got != "fi" {
		t.Fatalf("failed PDF build mutated the caller's sequence mapping to %q", got)
	}
}


// TestPDFVectorPagesRejectConflictingUnicodeMappings verifies that pages
// cannot assign different scalar values or different sequences to one font
// resource and source byte.
func TestPDFVectorPagesRejectConflictingUnicodeMappings(t *testing.T) {
	tests := []struct {
		name string
		first pdfFontResource
		second pdfFontResource
	}{
		{
			name: "scalar",
			first: pdfFontResource{
				BaseFont: "Helvetica",
				ToUnicodeMap: map[byte]rune{0x41: 'A'},
			},
			second: pdfFontResource{
				BaseFont: "Helvetica",
				ToUnicodeMap: map[byte]rune{0x41: 'B'},
			},
		},
		{
			name: "sequence",
			first: pdfFontResource{
				BaseFont: "Helvetica",
				ToUnicodeMap: map[byte]rune{0x42: 'f'},
				ToUnicodeSequences: map[byte][]rune{0x42: {'f', 'i'}},
			},
			second: pdfFontResource{
				BaseFont: "Helvetica",
				ToUnicodeMap: map[byte]rune{0x42: 'f'},
				ToUnicodeSequences: map[byte][]rune{0x42: {'f', 'l'}},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			pages := []pdfVectorPage{
				{fonts: map[string]pdfFontResource{"F1": test.first}},
				{fonts: map[string]pdfFontResource{"F1": test.second}},
			}
			output, err := buildVectorPagesPDF(pages, 100, 100)
			if !errors.Is(err, ErrInvalidOptions) {
				t.Fatalf("build PDF with conflicting %s mappings error = %v; want ErrInvalidOptions", test.name, err)
			}
			if output != nil {
				t.Fatalf("failed build returned %d bytes; want nil output", len(output))
			}
			if pages[0].fonts["F1"].ToUnicodeMap == nil {
				t.Fatal("failed PDF build changed the first caller-owned mapping")
			}
			for code, value := range test.first.ToUnicodeMap {
				if pages[0].fonts["F1"].ToUnicodeMap[code] != value {
					t.Fatalf("failed PDF build changed first scalar mapping for code %02X", code)
				}
			}
			for code, value := range test.second.ToUnicodeMap {
				if pages[1].fonts["F1"].ToUnicodeMap[code] != value {
					t.Fatalf("failed PDF build changed second scalar mapping for code %02X", code)
				}
			}
			for code, value := range test.first.ToUnicodeSequences {
				if got := string(pages[0].fonts["F1"].ToUnicodeSequences[code]); got != string(value) {
					t.Fatalf("failed PDF build changed first sequence for code %02X to %q", code, got)
				}
			}
			for code, value := range test.second.ToUnicodeSequences {
				if got := string(pages[1].fonts["F1"].ToUnicodeSequences[code]); got != string(value) {
					t.Fatalf("failed PDF build changed second sequence for code %02X to %q", code, got)
				}
			}
		})
	}
}


// TestPDFVectorPagesNormalizeSequenceOnlyUnicodeMappings verifies that a
// sequence-only page resource is completed with the scalar prefix mapping
// when it is merged with another page's scalar-only mappings.


// TestPDFVectorPagesNormalizeSinglePageSequenceOnlyUnicodeMappings verifies
// that a sequence-only font resource is normalized even when no other page
// contributes scalar mappings for the same font.
// TestPDFVectorPagesMergeIdenticalSequenceOnlyUnicodeMappings verifies
// that identical multi-rune mappings from multiple pages remain shareable.
func TestPDFVectorPagesMergeIdenticalSequenceOnlyUnicodeMappings(t *testing.T) {
	pages := []pdfVectorPage{
		{
			content: []byte("BT /F1 12 Tf <42> Tj ET"),
			fonts: map[string]pdfFontResource{
				"F1": {
					BaseFont: "Helvetica",
					ToUnicodeSequences: map[byte][]rune{0x42: {'f', 'i'}},
				},
			},
		},
		{
			content: []byte("BT /F1 12 Tf <42> Tj ET"),
			fonts: map[string]pdfFontResource{
				"F1": {
					BaseFont: "Helvetica",
					ToUnicodeSequences: map[byte][]rune{0x42: {'f', 'i'}},
				},
			},
		},
	}

	pdf, err := buildVectorPagesPDF(pages, 100, 100)
	if err != nil {
		t.Fatalf("build multi-page PDF with identical sequence-only mappings: %v", err)
	}
	mapping := []byte("<42> <00660069>")
	if count := bytes.Count(pdf, mapping); count != 1 {
		t.Fatalf("serialized fi ToUnicode mapping count = %d; want one shared CMap entry", count)
	}
	if count := bytes.Count(pdf, []byte("/Type /Font")); count != 1 {
		t.Fatalf("serialized font object count = %d; want one shared Helvetica font object", count)
	}
	fontReferences := regexp.MustCompile(`/F1 ([0-9]+) 0 R`).FindAllSubmatch(pdf, -1)
	if len(fontReferences) != len(pages) {
		t.Fatalf("page-local F1 font references = %d; want %d", len(fontReferences), len(pages))
	}
	for pageIndex := 1; pageIndex < len(fontReferences); pageIndex++ {
		if !bytes.Equal(fontReferences[0][1], fontReferences[pageIndex][1]) {
			t.Fatalf("page 1 and page %d reference different font objects %s and %s",
				pageIndex+1, fontReferences[0][1], fontReferences[pageIndex][1])
		}
	}
	for pageIndex, page := range pages {
		font := page.fonts["F1"]
		if len(font.ToUnicodeMap) != 0 {
			t.Errorf("page %d caller scalar ToUnicode map = %#v; want unchanged empty map", pageIndex+1, font.ToUnicodeMap)
		}
		if got := string(font.ToUnicodeSequences[0x42]); got != "fi" {
			t.Errorf("page %d caller sequence mapping = %q; want unchanged fi", pageIndex+1, got)
		}
	}
}

func TestPDFVectorPagesNormalizeSinglePageSequenceOnlyUnicodeMappings(t *testing.T) {
	pages := []pdfVectorPage{
		{
			content: []byte("BT /F1 12 Tf <42> Tj ET"),
			fonts: map[string]pdfFontResource{
				"F1": {
					BaseFont: "Helvetica",
					ToUnicodeSequences: map[byte][]rune{0x42: {'f', 'i'}},
				},
			},
		},
	}

	pdf, err := buildVectorPagesPDF(pages, 100, 100)
	if err != nil {
		t.Fatalf("build single-page PDF with sequence-only Unicode mapping: %v", err)
	}
	if !bytes.Contains(pdf, []byte("<42> <00660069>")) {
		t.Fatal("single-page ToUnicode CMap is missing the fi sequence mapping")
	}
	font := pages[0].fonts["F1"]
	if len(font.ToUnicodeMap) != 0 {
		t.Fatalf("PDF construction mutated caller scalar ToUnicode map = %#v; want unchanged empty map", font.ToUnicodeMap)
	}
	if got := string(font.ToUnicodeSequences[0x42]); got != "fi" {
		t.Fatalf("PDF construction changed caller sequence mapping to %q; want fi", got)
	}
}
func TestPDFVectorPagesNormalizeSequenceOnlyUnicodeMappings(t *testing.T) {
	pages := []pdfVectorPage{
		{
			content: []byte("BT /F1 12 Tf <42> Tj ET"),
			fonts: map[string]pdfFontResource{
				"F1": {
					BaseFont: "Helvetica",
					ToUnicodeSequences: map[byte][]rune{0x42: {'f', 'i'}},
				},
			},
		},
		{
			content: []byte("BT /F1 12 Tf <41> Tj ET"),
			fonts: map[string]pdfFontResource{
				"F1": {
					BaseFont: "Helvetica",
					ToUnicodeMap: map[byte]rune{0x41: 'A'},
				},
			},
		},
	}

	pdf, err := buildVectorPagesPDF(pages, 100, 100)
	if err != nil {
		t.Fatalf("build multi-page PDF with sequence-only Unicode mapping: %v", err)
	}
	for _, mapping := range [][]byte{
		[]byte("<41> <0041>"),
		[]byte("<42> <00660069>"),
	} {
		if !bytes.Contains(pdf, mapping) {
			t.Errorf("merged ToUnicode CMap is missing mapping %q", mapping)
		}
	}
	if got := pages[0].fonts["F1"].ToUnicodeMap; len(got) != 0 {
		t.Errorf("sequence-only caller scalar map was mutated to %#v; want unchanged empty map", got)
	}
	if got := pages[0].fonts["F1"].ToUnicodeSequences; len(got) != 1 || string(got[0x42]) != "fi" {
		t.Errorf("sequence-only caller mappings were mutated: %#v; want only code 42 => fi", got)
	}
	if got := pages[1].fonts["F1"].ToUnicodeMap; len(got) != 1 || got[0x41] != 'A' {
		t.Errorf("scalar-only caller mappings were mutated: %#v; want only code 41 => A", got)
	}
	if got := pages[1].fonts["F1"].ToUnicodeSequences; len(got) != 0 {
		t.Errorf("scalar-only caller sequence map was mutated to %#v; want unchanged empty map", got)
	}
}


// TestPDFToUnicodeRejectsInvalidUnicodeMappings verifies that malformed
// Unicode scalars and sequences are rejected instead of being silently
// omitted from the generated PDF ToUnicode CMap.
func TestPDFToUnicodeRejectsInvalidUnicodeMappings(t *testing.T) {
	tests := []struct {
		name     string
		scalars  map[byte]rune
		sequences map[byte][]rune
	}{
		{
			name:    "negative scalar",
			scalars: map[byte]rune{0x41: rune(-1)},
		},
		{
			name:    "scalar above Unicode maximum",
			scalars: map[byte]rune{0x41: rune(0x110000)},
		},
		{
			name:    "surrogate scalar",
			scalars: map[byte]rune{0x41: rune(0xD800)},
		},
		{
			name:      "negative rune in sequence",
			sequences: map[byte][]rune{0x41: {'A', rune(-1)}},
		},
		{
			name:      "rune above Unicode maximum in sequence",
			sequences: map[byte][]rune{0x41: {'A', rune(0x110000)}},
		},
		{
			name:     "surrogate in sequence",
			scalars:  map[byte]rune{0x42: 'f'},
			sequences: map[byte][]rune{0x42: {'f', rune(0xD800)}},
		},
		{
			name:      "empty sequence",
			sequences: map[byte][]rune{0x43: {}},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			pages := []pdfVectorPage{{
				content: []byte("BT /F1 12 Tf <41> Tj ET"),
				fonts: map[string]pdfFontResource{
					"F1": {
						BaseFont: "Helvetica",
						ToUnicodeMap: clonePDFUnicodeMap(test.scalars),
						ToUnicodeSequences: clonePDFUnicodeSequences(test.sequences),
					},
				},
			}}

			output, err := buildVectorPagesPDF(pages, 100, 100)
			if !errors.Is(err, ErrInvalidOptions) {
				t.Fatalf("build PDF with invalid Unicode mapping error = %v; want ErrInvalidOptions", err)
			}
			if output != nil {
				t.Fatalf("failed build returned %d bytes; want nil output", len(output))
			}

			font := pages[0].fonts["F1"]
			if len(font.ToUnicodeMap) != len(test.scalars) {
				t.Fatalf("failed PDF build changed caller scalar map: got %#v, want %#v", font.ToUnicodeMap, test.scalars)
			}
			for code, value := range test.scalars {
				if font.ToUnicodeMap[code] != value {
					t.Fatalf("failed PDF build changed scalar mapping for code %02X", code)
				}
			}
			if len(font.ToUnicodeSequences) != len(test.sequences) {
				t.Fatalf("failed PDF build changed caller sequence map: got %#v, want %#v", font.ToUnicodeSequences, test.sequences)
			}
			for code, value := range test.sequences {
				if got := string(font.ToUnicodeSequences[code]); got != string(value) {
					t.Fatalf("failed PDF build changed sequence mapping for code %02X to %q", code, got)
				}
			}
		})
	}
}


// TestPDFToUnicodeCMapEncodesUnicodeScalarBoundaries verifies UTF-16BE
// output at the BMP/supplementary boundary and the maximum Unicode scalar.
func TestPDFToUnicodeCMapEncodesUnicodeScalarBoundaries(t *testing.T) {
	mapping := map[byte][]rune{
		0x00: {0x0000},
		0x01: {0xFFFF},
		0x02: {0x10000},
		0x03: {0x10FFFF},
	}

	cmap := pdfToUnicodeCMapSequences(mapping)
	for _, expected := range [][]byte{
		[]byte("<00> <0000>"),
		[]byte("<01> <FFFF>"),
		[]byte("<02> <D800DC00>"),
		[]byte("<03> <DBFFDFFF>"),
	} {
		if !bytes.Contains(cmap, expected) {
			t.Errorf("ToUnicode CMap is missing Unicode boundary mapping %q", expected)
		}
	}
	if count := bytes.Count(cmap, []byte("beginbfchar")); count != 1 {
		t.Errorf("ToUnicode CMap bfchar block count = %d; want 1", count)
	}
}

// TestPDFToUnicodeCMapPreservesMixedUnicodeSequenceOrder verifies that
// adjacent BMP and supplementary scalars are serialized as one ordered UTF-16BE
// destination string without splitting or reordering surrogate pairs.
func TestPDFToUnicodeCMapPreservesMixedUnicodeSequenceOrder(t *testing.T) {
	mapping := map[byte][]rune{
		0x7F: {'A', 0x1F600, 0x10FFFF, 0xFFFF, 'Z'},
	}

	cmap := pdfToUnicodeCMapSequences(mapping)
	expected := []byte("<7F> <0041D83DDE00DBFFDFFFFFFF005A>")
	if !bytes.Contains(cmap, expected) {
		t.Fatalf("ToUnicode CMap is missing ordered mixed-scalar destination %q", expected)
	}
	if got := bytes.Count(cmap, []byte("<7F> <")); got != 1 {
		t.Fatalf("ToUnicode CMap contains %d mappings for source code 7F; want 1", got)
	}
}

// TestPDFToUnicodeCMapSplitsFullByteDomainIntoSpecSizedBlocks verifies that
// the one-byte source-code domain is serialized completely and that each
// beginbfchar section stays within PDF's 100-entry limit.
func TestPDFToUnicodeCMapSplitsFullByteDomainIntoSpecSizedBlocks(t *testing.T) {
	mapping := make(map[byte][]rune, 256)
	for code := 0; code < 256; code++ {
		mapping[byte(code)] = []rune{rune(code)}
	}
	mapping[0x41] = []rune{'f', 'i'}
	mapping[0x42] = []rune{0x1F600}

	cmap := pdfToUnicodeCMapSequences(mapping)
	if !bytes.Contains(cmap, []byte("1 begincodespacerange\n<00> <FF>\nendcodespacerange\n")) {
		t.Fatal("ToUnicode CMap is missing the complete one-byte codespace")
	}
	blocks := regexp.MustCompile(`(?m)^(\d+) beginbfchar$`).FindAllSubmatch(cmap, -1)
	if len(blocks) != 3 {
		t.Fatalf("ToUnicode bfchar block count = %d; want 3 (100, 100, 56)", len(blocks))
	}
	wantCounts := []string{"100", "100", "56"}
	total := 0
	for index, block := range blocks {
		if got := string(block[1]); got != wantCounts[index] {
			t.Errorf("bfchar block %d declares %s entries; want %s", index+1, got, wantCounts[index])
		}
		count, err := strconv.Atoi(string(block[1]))
		if err != nil {
			t.Fatalf("parse bfchar block count %q: %v", block[1], err)
		}
		total += count
	}
	if total != 256 {
		t.Fatalf("ToUnicode CMap declares %d mappings; want 256", total)
	}
	for _, expected := range [][]byte{
		[]byte("<00> <0000>"),
		[]byte("<41> <00660069>"),
		[]byte("<42> <D83DDE00>"),
		[]byte("<FF> <00FF>"),
	} {
		if !bytes.Contains(cmap, expected) {
			t.Errorf("ToUnicode CMap is missing mapping %q", expected)
		}
	}
	if count := bytes.Count(cmap, []byte("beginbfchar")); count != 3 {
		t.Errorf("ToUnicode CMap beginbfchar count = %d; want 3", count)
	}
	if count := bytes.Count(cmap, []byte("endbfchar")); count != 3 {
		t.Errorf("ToUnicode CMap endbfchar count = %d; want 3", count)
	}
	for _, boundary := range [][]byte{
		[]byte("<63> <0063>\nendbfchar\n100 beginbfchar\n<64> <0064>"),
		[]byte("<C7> <00C7>\nendbfchar\n56 beginbfchar\n<C8> <00C8>"),
	} {
		if !bytes.Contains(cmap, boundary) {
			t.Errorf("ToUnicode CMap is missing expected adjacent block boundary %q", boundary)
		}
	}
}


// TestPDFToUnicodeCMapSequencesSplitsFullByteDomainIntoSpecSizedBlocks verifies
// that all 256 source codes retain multi-scalar destinations when the CMap is
// divided into PDF-compliant 100-entry bfchar sections.
func TestPDFToUnicodeCMapSequencesSplitsFullByteDomainIntoSpecSizedBlocks(t *testing.T) {
	mapping := make(map[byte][]rune, 256)
	for code := 0; code < 256; code++ {
		mapping[byte(code)] = []rune{rune('A' + code%26), 0x1F600}
	}

	cmap := pdfToUnicodeCMapSequences(mapping)
	if !bytes.Contains(cmap, []byte("1 begincodespacerange\n<00> <FF>\nendcodespacerange\n")) {
		t.Fatal("ToUnicode CMap is missing the complete one-byte codespace")
	}
	blocks := regexp.MustCompile("(?m)^(\\d+) beginbfchar$").FindAllSubmatch(cmap, -1)
	if len(blocks) != 3 {
		t.Fatalf("ToUnicode bfchar block count = %d; want 3 (100, 100, 56)", len(blocks))
	}
	wantCounts := []string{"100", "100", "56"}
	total := 0
	for index, block := range blocks {
		if got := string(block[1]); got != wantCounts[index] {
			t.Errorf("bfchar block %d declares %s entries; want %s", index+1, got, wantCounts[index])
		}
		count, err := strconv.Atoi(string(block[1]))
		if err != nil {
			t.Fatalf("parse bfchar block count %q: %v", block[1], err)
		}
		if count > 100 {
			t.Errorf("bfchar block %d declares %d entries; PDF limit is 100", index+1, count)
		}
		total += count
	}
	if total != 256 {
		t.Fatalf("ToUnicode CMap declares %d mappings; want 256", total)
	}
	for code := 0; code < 256; code++ {
		first := rune('A' + code%26)
		expected := []byte(fmt.Sprintf("<%02X> <%04XD83DDE00>", code, first))
		if count := bytes.Count(cmap, expected); count != 1 {
			t.Errorf("ToUnicode CMap mapping for source code %02X occurs %d times; want exactly once (mapping %q)", code, count, expected)
		}
	}
	if count := bytes.Count(cmap, []byte("beginbfchar")); count != 3 {
		t.Errorf("ToUnicode CMap beginbfchar count = %d; want 3", count)
	}
	if count := bytes.Count(cmap, []byte("endbfchar")); count != 3 {
		t.Errorf("ToUnicode CMap endbfchar count = %d; want 3", count)
	}
}


// TestPDFVectorPagesMergeFullByteDomainToUnicodeAcrossPages verifies that
// disjoint page-local glyph subsets are merged before the shared CMap is
// divided into PDF-compliant 100-entry bfchar sections.
func TestPDFVectorPagesMergeFullByteDomainToUnicodeAcrossPages(t *testing.T) {
	pages := make([]pdfVectorPage, 2)
	for pageIndex := range pages {
		mappings := make(map[byte]rune, 128)
		for code := pageIndex * 128; code < (pageIndex+1)*128; code++ {
			mappings[byte(code)] = rune(code)
		}
		pages[pageIndex] = pdfVectorPage{
			content: []byte("BT /F1 12 Tf <00> Tj ET"),
			fonts: map[string]pdfFontResource{
				"F1": {
					BaseFont: "Helvetica",
					ToUnicodeMap: mappings,
				},
			},
		}
	}

	pdf, err := buildVectorPagesPDF(pages, 100, 100)
	if err != nil {
		t.Fatalf("build multi-page PDF with disjoint byte-domain mappings: %v", err)
	}
	blocks := regexp.MustCompile(`(?m)^(\d+) beginbfchar$`).FindAllSubmatch(pdf, -1)
	if len(blocks) != 3 {
		t.Fatalf("merged ToUnicode bfchar block count = %d; want 3", len(blocks))
	}
	wantCounts := []string{"100", "100", "56"}
	for index, block := range blocks {
		if got := string(block[1]); got != wantCounts[index] {
			t.Errorf("merged bfchar block %d declares %s entries; want %s", index+1, got, wantCounts[index])
		}
	}
	for _, expected := range [][]byte{
		[]byte("<00> <0000>"),
		[]byte("<7F> <007F>"),
		[]byte("<80> <0080>"),
		[]byte("<FF> <00FF>"),
	} {
		if count := bytes.Count(pdf, expected); count != 1 {
			t.Errorf("merged PDF mapping %q occurs %d times; want one shared entry", expected, count)
		}
	}
	for pageIndex, page := range pages {
		font := page.fonts["F1"]
		if len(font.ToUnicodeMap) != 128 {
			t.Errorf("page %d caller scalar mapping count = %d; want its original 128-entry subset", pageIndex+1, len(font.ToUnicodeMap))
		}
		for code := 0; code < 256; code++ {
			_, exists := font.ToUnicodeMap[byte(code)]
			want := code >= pageIndex*128 && code < (pageIndex+1)*128
			if exists != want {
				t.Errorf("page %d caller mapping for code %02X present = %t; want %t", pageIndex+1, code, exists, want)
			}
		}
	}
}


// TestPDFVectorPagesMergeToUnicodeWhenStandardEncodingIsExplicit verifies
// that explicit StandardEncoding and the implicit PDF default share the
// same canonical font key during both collection and mapping propagation.
func TestPDFVectorPagesMergeToUnicodeAcrossExplicitAndDefaultStandardEncoding(t *testing.T) {
	var standardEncoding [256]string
	for code := range standardEncoding {
		standardEncoding[code], _ = graphics.StandardEncodingGlyphName(byte(code))
	}
	pages := make([]pdfVectorPage, 2)
	for pageIndex := range pages {
		mappings := map[byte]rune{byte(0x41 + pageIndex): rune('A' + pageIndex)}
		font := pdfFontResource{BaseFont: "Helvetica", ToUnicodeMap: mappings, ToUnicodeSequences: map[byte][]rune{byte(0x41 + pageIndex): {rune('A' + pageIndex), 0x1F600}}}
		if pageIndex == 0 {
			font.Encoding = standardEncoding
			font.EncodingSet = true
		}
		pages[pageIndex] = pdfVectorPage{
			content: []byte(fmt.Sprintf("BT /F1 12 Tf <%02X> Tj ET", byte(0x41+pageIndex))),
			fonts: map[string]pdfFontResource{"F1": font},
		}
	}

	pdf, err := buildVectorPagesPDF(pages, 100, 100)
	if err != nil {
		t.Fatalf("build PDF with explicit and default StandardEncoding fonts: %v", err)
	}
	for pageIndex, page := range pages {
		font := page.fonts["F1"]
		code := byte(0x41 + pageIndex)
		scalar := rune('A' + pageIndex)
		if len(font.ToUnicodeMap) != 1 || font.ToUnicodeMap[code] != scalar {
			t.Errorf("page %d caller scalar mappings changed: %#v", pageIndex+1, font.ToUnicodeMap)
		}
		if len(font.ToUnicodeSequences) != 1 {
			t.Errorf("page %d caller sequence mapping count = %d; want 1", pageIndex+1, len(font.ToUnicodeSequences))
		} else if got := font.ToUnicodeSequences[code]; len(got) != 2 || got[0] != scalar || got[1] != 0x1F600 {
			t.Errorf("page %d caller sequence mapping = %v; want [%U %U]", pageIndex+1, got, scalar, rune(0x1F600))
		}
		wantEncodingSet := pageIndex == 0
		if font.EncodingSet != wantEncodingSet {
			t.Errorf("page %d caller EncodingSet = %t; want %t", pageIndex+1, font.EncodingSet, wantEncodingSet)
		}
	}
	for _, expected := range [][]byte{[]byte("<41> <0041D83DDE00>"), []byte("<42> <0042D83DDE00>")} {
		if count := bytes.Count(pdf, expected); count != 1 {
			t.Errorf("PDF ToUnicode mapping %q occurs %d times; want one shared CMap entry", expected, count)
		}
	}
	if count := bytes.Count(pdf, []byte("/BaseFont /Helvetica")); count != 1 {
		t.Errorf("serialized Helvetica font dictionaries = %d; want one shared font object", count)
	}
}


// TestPDFVectorPagesKeepDistinctEncodingsButShareToUnicode verifies that
// font dictionaries with distinct Encoding vectors remain separate while
// identical ToUnicode streams are deduplicated independently.
func TestPDFVectorPagesKeepDistinctEncodingsButShareToUnicode(t *testing.T) {
	var firstEncoding, secondEncoding [256]string
	for code := range firstEncoding {
		name, _ := graphics.StandardEncodingGlyphName(byte(code))
		firstEncoding[code] = name
		secondEncoding[code] = name
	}
	firstEncoding[0x42] = "X"
	secondEncoding[0x42] = "Y"

	pages := []pdfVectorPage{
		{
			content: []byte("BT /F1 12 Tf <41> Tj ET"),
			fonts: map[string]pdfFontResource{
				"F1": {
					BaseFont: "Helvetica",
					ToUnicodeMap: map[byte]rune{0x41: 'A'},
					ToUnicodeSequences: map[byte][]rune{0x41: {'A'}},
					Encoding: firstEncoding,
					EncodingSet: true,
				},
			},
		},
		{
			content: []byte("BT /F2 12 Tf <41> Tj ET"),
			fonts: map[string]pdfFontResource{
				"F2": {
					BaseFont: "Helvetica",
					ToUnicodeMap: map[byte]rune{0x41: 'A'},
					ToUnicodeSequences: map[byte][]rune{0x41: {'A'}},
					Encoding: secondEncoding,
					EncodingSet: true,
				},
			},
		},
	}

	pdf, err := buildVectorPagesPDF(pages, 100, 100)
	if err != nil {
		t.Fatalf("build PDF with distinct encodings and identical ToUnicode mappings: %v", err)
	}
	if count := bytes.Count(pdf, []byte("/BaseFont /Helvetica")); count != 2 {
		t.Fatalf("serialized Helvetica font dictionaries = %d; want 2 distinct encodings", count)
	}
	for _, differences := range [][]byte{
		[]byte("/Differences [ 66 /X ]"),
		[]byte("/Differences [ 66 /Y ]"),
	} {
		if !bytes.Contains(pdf, differences) {
			t.Errorf("PDF is missing distinct custom encoding entry %q", differences)
		}
	}
	fontReferences := regexp.MustCompile(`/(?:F1|F2) ([0-9]+) 0 R`).FindAllSubmatch(pdf, -1)
	if len(fontReferences) != len(pages) {
		t.Fatalf("page-local font references = %d; want %d", len(fontReferences), len(pages))
	}
	if bytes.Equal(fontReferences[0][1], fontReferences[1][1]) {
		t.Fatalf("distinct Encoding vectors unexpectedly share font object %s", fontReferences[0][1])
	}
	toUnicodeReferences := regexp.MustCompile(`/ToUnicode ([0-9]+) 0 R`).FindAllSubmatch(pdf, -1)
	if len(toUnicodeReferences) != 2 {
		t.Fatalf("ToUnicode references = %d; want one on each distinct font", len(toUnicodeReferences))
	}
	if !bytes.Equal(toUnicodeReferences[0][1], toUnicodeReferences[1][1]) {
		t.Fatalf("identical ToUnicode payloads do not share a CMap object: %s and %s",
			toUnicodeReferences[0][1], toUnicodeReferences[1][1])
	}
	if count := bytes.Count(pdf, []byte("<41> <0041>")); count != 1 {
		t.Fatalf("serialized shared A ToUnicode mapping count = %d; want one", count)
	}
}

// TestPDFVectorPagesKeepDistinctCustomEncodingsAcrossPages verifies that
// fonts with the same base font but different serialized Encoding vectors do
// not share a font object or ToUnicode map across pages.
func TestPDFVectorPagesKeepDistinctCustomEncodingsAcrossPages(t *testing.T) {
	var customEncoding [256]string
	for code := range customEncoding {
		customEncoding[code], _ = graphics.StandardEncodingGlyphName(byte(code))
	}
	customEncoding[0x41] = "B"

	pages := []pdfVectorPage{
		{
			content: []byte("BT /F1 12 Tf <41> Tj ET"),
			fonts: map[string]pdfFontResource{
				"F1": {
					BaseFont: "Helvetica",
					ToUnicodeMap: map[byte]rune{0x41: 'B'},
					ToUnicodeSequences: map[byte][]rune{0x41: {'B', 0x1F600}},
					Encoding: customEncoding,
					EncodingSet: true,
				},
			},
		},
		{
			content: []byte("BT /F1 12 Tf <41> Tj ET"),
			fonts: map[string]pdfFontResource{
				"F1": {
					BaseFont: "Helvetica",
					ToUnicodeMap: map[byte]rune{0x41: 'A'},
					ToUnicodeSequences: map[byte][]rune{0x41: {'A', 0x1F600}},
				},
			},
		},
	}

	pdf, err := buildVectorPagesPDF(pages, 100, 100)
	if err != nil {
		t.Fatalf("build PDF with distinct page-local font encodings: %v", err)
	}

	if count := bytes.Count(pdf, []byte("/BaseFont /Helvetica")); count != 2 {
		t.Fatalf("serialized Helvetica font dictionaries = %d; want 2 distinct encodings", count)
	}
	if !bytes.Contains(pdf, []byte("/Differences [ 65 /B ]")) {
		t.Fatal("custom Helvetica Encoding Differences are missing from the PDF")
	}

	references := regexp.MustCompile(`/ToUnicode ([0-9]+) 0 R`).FindAllSubmatch(pdf, -1)
	if len(references) != 2 {
		t.Fatalf("ToUnicode references = %d; want one for each distinct font", len(references))
	}
	if bytes.Equal(references[0][1], references[1][1]) {
		t.Fatalf("distinct font encodings unexpectedly share ToUnicode object %s", references[0][1])
	}
	for _, mapping := range [][]byte{[]byte("<41> <0042D83DDE00>"), []byte("<41> <0041D83DDE00>")} {
		if count := bytes.Count(pdf, mapping); count != 1 {
			t.Errorf("ToUnicode mapping %q occurs %d times; want exactly one", mapping, count)
		}
	}

	if got := pages[0].fonts["F1"].ToUnicodeMap[0x41]; got != 'B' {
		t.Errorf("custom-encoding page mapping = %U; want B", got)
	}
	if got := pages[1].fonts["F1"].ToUnicodeMap[0x41]; got != 'A' {
		t.Errorf("default-encoding page mapping = %U; want A", got)
	}
}


// TestPDFVectorPagesMergeFullDomainMultiScalarMappingsAndShareCMap verifies
// that page-local subsets of a one-byte multi-scalar ToUnicode map are
// unioned before serialization, and that the completed CMap is shared by
// otherwise distinct font dictionaries with identical Unicode payloads.
func TestPDFVectorPagesMergeFullDomainMultiScalarMappingsAndShareCMap(t *testing.T) {
	fullMapping := make(map[byte][]rune, 256)
	for code := 0; code < 256; code++ {
		fullMapping[byte(code)] = []rune{rune('A' + code%26), 0x1F600}
	}

	firstHalf := make(map[byte][]rune, 128)
	secondHalf := make(map[byte][]rune, 128)
	for code, sequence := range fullMapping {
		if code < 0x80 {
			firstHalf[code] = sequence
		} else {
			secondHalf[code] = sequence
		}
	}

	pages := []pdfVectorPage{
		{
			content: []byte("BT /F1 12 Tf <00> Tj ET"),
			fonts: map[string]pdfFontResource{
				"F1": {
					BaseFont: "Helvetica",
					ToUnicodeSequences: firstHalf,
				},
			},
		},
		{
			content: []byte("BT /F1 12 Tf <80> Tj ET BT /F2 12 Tf <00> Tj ET"),
			fonts: map[string]pdfFontResource{
				"F1": {
					BaseFont: "Helvetica",
					ToUnicodeSequences: secondHalf,
				},
				"F2": {
					BaseFont: "Courier",
					ToUnicodeSequences: clonePDFUnicodeSequences(fullMapping),
				},
			},
		},
	}

	pdf, err := buildVectorPagesPDF(pages, 100, 100)
	if err != nil {
		t.Fatalf("build PDF with split full-domain multi-scalar mappings: %v", err)
	}

	cmap := pdfToUnicodeCMapSequences(fullMapping)
	if count := bytes.Count(pdf, cmap); count != 1 {
		t.Fatalf("serialized full-domain ToUnicode CMap payload count = %d; want one shared stream", count)
	}
	if count := bytes.Count(pdf, []byte("/Type /Font")); count != 2 {
		t.Fatalf("serialized font dictionary count = %d; want two distinct fonts", count)
	}
	references := regexp.MustCompile(`/ToUnicode ([0-9]+) 0 R`).FindAllSubmatch(pdf, -1)
	if len(references) != 2 {
		t.Fatalf("ToUnicode references = %d; want one per font dictionary", len(references))
	}
	if !bytes.Equal(references[0][1], references[1][1]) {
		t.Fatalf("identical full-domain CMaps use different objects %s and %s", references[0][1], references[1][1])
	}

	for code, sequence := range fullMapping {
		first := sequence[0]
		expected := []byte(fmt.Sprintf("<%02X> <%04XD83DDE00>", code, first))
		if count := bytes.Count(pdf, expected); count != 1 {
			t.Errorf("merged mapping %q occurs %d times; want exactly once", expected, count)
		}
	}
	for pageIndex, page := range pages {
		font := page.fonts["F1"]
		if len(font.ToUnicodeMap) != 0 || len(font.ToUnicodeSequences) != 128 {
			t.Errorf("page %d caller F1 maps changed: %d scalars and %d sequences; want 0 scalars and its original 128-sequence subset",
				pageIndex+1, len(font.ToUnicodeMap), len(font.ToUnicodeSequences))
		}
		for code, want := range fullMapping {
			_, exists := font.ToUnicodeSequences[code]
			wantPresent := int(code) >= pageIndex*128 && int(code) < (pageIndex+1)*128
			if exists != wantPresent {
				t.Errorf("page %d caller sequence for %02X present = %t; want %t", pageIndex+1, code, exists, wantPresent)
				continue
			}
			if wantPresent {
				got := font.ToUnicodeSequences[code]
				if len(got) != len(want) || len(got) != 2 || got[0] != want[0] || got[1] != want[1] {
					t.Errorf("page %d caller sequence for %02X = %v; want %v", pageIndex+1, code, got, want)
				}
			}
		}
	}
}

// TestPDFVectorPageAliasesRejectConflictingUnicodeMappings verifies that
// equivalent same-page font aliases cannot silently assign different Unicode
// destinations to the same source byte.
func TestPDFVectorPageAliasesRejectConflictingUnicodeMappings(t *testing.T) {
	tests := []struct {
		name  string
		first pdfFontResource
		second pdfFontResource
	}{
		{
			name: "scalar",
			first: pdfFontResource{
				BaseFont: "Helvetica",
				ToUnicodeMap: map[byte]rune{0x41: 'A'},
			},
			second: pdfFontResource{
				BaseFont: "Helvetica",
				ToUnicodeMap: map[byte]rune{0x41: 'B'},
			},
		},
		{
			name: "sequence",
			first: pdfFontResource{
				BaseFont: "Helvetica",
				ToUnicodeMap: map[byte]rune{0x42: 'f'},
				ToUnicodeSequences: map[byte][]rune{0x42: {'f', 'i'}},
			},
			second: pdfFontResource{
				BaseFont: "Helvetica",
				ToUnicodeMap: map[byte]rune{0x42: 'f'},
				ToUnicodeSequences: map[byte][]rune{0x42: {'f', 'l'}},
			},
		},
		{
			name: "scalar and sequence",
			first: pdfFontResource{
				BaseFont: "Helvetica",
				ToUnicodeMap: map[byte]rune{0x43: 'g'},
			},
			second: pdfFontResource{
				BaseFont: "Helvetica",
				ToUnicodeSequences: map[byte][]rune{0x43: {'f', 'i'}},
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			pages := []pdfVectorPage{{
				fonts: map[string]pdfFontResource{
					"F1": test.first,
					"F2": test.second,
				},
			}}

			output, err := buildVectorPagesPDF(pages, 100, 100)
			if !errors.Is(err, ErrInvalidOptions) {
				t.Fatalf("build PDF with conflicting same-page aliases error = %v; want ErrInvalidOptions", err)
			}
			if output != nil {
				t.Fatalf("failed build returned %d bytes; want nil output", len(output))
			}
			for name, want := range map[string]pdfFontResource{"F1": test.first, "F2": test.second} {
				got := pages[0].fonts[name]
				for code, value := range want.ToUnicodeMap {
					if got.ToUnicodeMap[code] != value {
						t.Errorf("%s scalar mapping %02X = %U; want %U", name, code, got.ToUnicodeMap[code], value)
					}
				}
				for code, value := range want.ToUnicodeSequences {
					sequence := got.ToUnicodeSequences[code]
					if len(sequence) != len(value) {
						t.Errorf("%s sequence mapping %02X = %v; want %v", name, code, sequence, value)
						continue
					}
					for index := range value {
						if sequence[index] != value[index] {
							t.Errorf("%s sequence mapping %02X = %v; want %v", name, code, sequence, value)
							break
						}
					}
				}
			}
		})
	}
}

// TestPDFVectorPageAliasesKeepDistinctCustomEncodings verifies that same-page
// aliases with different Encoding vectors remain separate font resources and
// may legitimately map the same source byte to different Unicode values.
func TestPDFVectorPageAliasesKeepDistinctCustomEncodings(t *testing.T) {
	var customEncoding [256]string
	for code := range customEncoding {
		customEncoding[code], _ = graphics.StandardEncodingGlyphName(byte(code))
	}
	customEncoding[0x41] = "B"

	pages := []pdfVectorPage{{
		content: []byte("BT /F1 12 Tf <41> Tj ET BT /F2 12 Tf <41> Tj ET"),
		fonts: map[string]pdfFontResource{
			"F1": {
				BaseFont: "Helvetica",
				ToUnicodeMap: map[byte]rune{0x41: 'B'},
				Encoding: customEncoding,
				EncodingSet: true,
			},
			"F2": {
				BaseFont: "Helvetica",
				ToUnicodeMap: map[byte]rune{0x41: 'A'},
			},
		},
	}}

	pdf, err := buildVectorPagesPDF(pages, 100, 100)
	if err != nil {
		t.Fatalf("build PDF with distinct same-page font encodings: %v", err)
	}
	if count := bytes.Count(pdf, []byte("/BaseFont /Helvetica")); count != 2 {
		t.Fatalf("serialized Helvetica font dictionaries = %d; want 2 distinct encodings", count)
	}
	if !bytes.Contains(pdf, []byte("/Differences [ 65 /B ]")) {
		t.Fatal("custom Helvetica Encoding Differences are missing from the PDF")
	}
	for _, mapping := range [][]byte{[]byte("<41> <0042>"), []byte("<41> <0041>")} {
		if count := bytes.Count(pdf, mapping); count != 1 {
			t.Errorf("ToUnicode mapping %q occurs %d times; want exactly one", mapping, count)
		}
	}
	references := regexp.MustCompile(`/ToUnicode ([0-9]+) 0 R`).FindAllSubmatch(pdf, -1)
	if len(references) != 2 {
		t.Fatalf("ToUnicode references = %d; want one per distinct font", len(references))
	}
	if bytes.Equal(references[0][1], references[1][1]) {
		t.Fatalf("distinct font encodings unexpectedly share ToUnicode object %s", references[0][1])
	}
	if pages[0].fonts["F1"].ToUnicodeMap[0x41] != 'B' ||
		pages[0].fonts["F2"].ToUnicodeMap[0x41] != 'A' {
		t.Fatal("PDF build mutated caller-owned alias Unicode mappings")
	}
}



// TestPDFToUnicodeCMapSequencesHandlesEmptyMappings verifies that an empty mapping set
// still produces a complete CMap codespace without emitting empty bfchar blocks.
func TestPDFToUnicodeCMapSequencesHandlesEmptyMappings(t *testing.T) {
	empty := pdfToUnicodeCMapSequences(map[byte][]rune{})
	nilMapping := pdfToUnicodeCMapSequences(nil)

	if !bytes.Contains(empty, []byte("1 begincodespacerange\n<00> <FF>\nendcodespacerange\n")) {
		t.Fatal("empty ToUnicode CMap is missing the complete one-byte codespace")
	}
	if bytes.Contains(empty, []byte("beginbfchar")) || bytes.Contains(empty, []byte("endbfchar")) {
		t.Fatal("empty ToUnicode CMap contains a bfchar block")
	}
	if !bytes.HasSuffix(empty, []byte("endcmap\nCMapName currentdict /CMap defineresource pop\nend\nend")) {
		t.Fatal("empty ToUnicode CMap is missing its closing operators")
	}
	if !bytes.Equal(empty, nilMapping) {
		t.Fatal("nil and empty Unicode maps serialize differently")
	}
}


// TestPDFToUnicodeCMapSerializesTheFullByteDomain verifies deterministic
// ordering and 100-entry bfchar chunking across the complete one-byte source
// code domain, including NUL and a supplementary Unicode destination.
func TestPDFToUnicodeCMapSerializesTheFullByteDomain(t *testing.T) {
	mapping := make(map[byte][]rune, 256)
	for code := 0; code < 256; code++ {
		mapping[byte(code)] = []rune{rune('A' + code)}
	}
	mapping[0xFF] = []rune{0x1F642}

	cmap := pdfToUnicodeCMapSequences(mapping)
	if !bytes.Contains(cmap, []byte("1 begincodespacerange\n<00> <FF>\nendcodespacerange\n")) {
		t.Fatal("ToUnicode CMap is missing the complete one-byte code space")
	}
	if count := bytes.Count(cmap, []byte("beginbfchar")); count != 3 {
		t.Fatalf("bfchar block count = %d; want 3 blocks for 256 mappings", count)
	}
	if count := bytes.Count(cmap, []byte("100 beginbfchar\n")); count != 2 {
		t.Errorf("100-entry bfchar blocks = %d; want 2", count)
	}
	if count := bytes.Count(cmap, []byte("56 beginbfchar\n")); count != 1 {
		t.Errorf("final bfchar block count = %d; want one 56-entry block", count)
	}
	for _, entry := range [][]byte{
		[]byte("<00> <0041>"),
		[]byte("<FF> <D83DDE42>"),
	} {
		if !bytes.Contains(cmap, entry) {
			t.Errorf("ToUnicode CMap is missing boundary mapping %q", entry)
		}
	}
	if !bytes.Equal(cmap, pdfToUnicodeCMapSequences(mapping)) {
		t.Fatal("repeated ToUnicode CMap serialization is not deterministic")
	}

	reversed := make(map[byte][]rune, len(mapping))
	for code := 255; code >= 0; code-- {
		reversed[byte(code)] = append([]rune(nil), mapping[byte(code)]...)
	}
	if !bytes.Equal(cmap, pdfToUnicodeCMapSequences(reversed)) {
		t.Fatal("ToUnicode CMap output depends on mapping insertion order")
	}
}
