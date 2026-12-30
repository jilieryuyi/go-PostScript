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
	for pageIndex, page := range pages {
		font := page.fonts["F1"]
		if font.ToUnicodeMap[0x41] != 'A' || font.ToUnicodeMap[0x42] != 'f' {
			t.Errorf("page %d scalar ToUnicode map = %#v; want both scalar prefixes", pageIndex+1, font.ToUnicodeMap)
		}
		if !bytes.Equal([]byte(string(font.ToUnicodeSequences[0x41])), []byte("A")) ||
			!bytes.Equal([]byte(string(font.ToUnicodeSequences[0x42])), []byte("fi")) {
			t.Errorf("page %d sequence ToUnicode map = %#v; want A and fi", pageIndex+1, font.ToUnicodeSequences)
		}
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

	_, err := buildVectorPagesPDF(pages, 100, 100)
	if !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("build PDF with conflicting scalar and sequence mappings error = %v; want ErrInvalidOptions", err)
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
			_, err := buildVectorPagesPDF(pages, 100, 100)
			if !errors.Is(err, ErrInvalidOptions) {
				t.Fatalf("build PDF with conflicting %s mappings error = %v; want ErrInvalidOptions", test.name, err)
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
	for pageIndex, page := range pages {
		font := page.fonts["F1"]
		if font.ToUnicodeMap[0x42] != 'f' {
			t.Errorf("page %d scalar ToUnicode map = %#v; want code 42 mapped to f", pageIndex+1, font.ToUnicodeMap)
		}
		if got := string(font.ToUnicodeSequences[0x42]); got != "fi" {
			t.Errorf("page %d sequence ToUnicode mapping = %q; want fi", pageIndex+1, got)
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
	if font.ToUnicodeMap[0x42] != 'f' {
		t.Fatalf("normalized scalar ToUnicode mapping = %#v; want code 42 mapped to f", font.ToUnicodeMap)
	}
	if got := string(font.ToUnicodeSequences[0x42]); got != "fi" {
		t.Fatalf("sequence ToUnicode mapping = %q; want fi", got)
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
	for pageIndex, page := range pages {
		font := page.fonts["F1"]
		if font.ToUnicodeMap[0x41] != 'A' || font.ToUnicodeMap[0x42] != 'f' {
			t.Errorf("page %d scalar ToUnicode map = %#v; want A and f", pageIndex+1, font.ToUnicodeMap)
		}
		if got := string(font.ToUnicodeSequences[0x41]); got != "A" {
			t.Errorf("page %d scalar sequence mapping = %q; want A", pageIndex+1, got)
		}
		if got := string(font.ToUnicodeSequences[0x42]); got != "fi" {
			t.Errorf("page %d multi-rune sequence mapping = %q; want fi", pageIndex+1, got)
		}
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
			name:    "surrogate scalar",
			scalars: map[byte]rune{0x41: rune(0xD800)},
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

			_, err := buildVectorPagesPDF(pages, 100, 100)
			if !errors.Is(err, ErrInvalidOptions) {
				t.Fatalf("build PDF with invalid Unicode mapping error = %v; want ErrInvalidOptions", err)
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
	if !bytes.Contains(cmap, []byte("1 begincodespacerange\\n<00> <FF>\\nendcodespacerange\\n")) {
		t.Fatal("ToUnicode CMap is missing the complete one-byte codespace")
	}
	blocks := regexp.MustCompile(`(?m)^(\\d+) beginbfcharpackage render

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
	for pageIndex, page := range pages {
		font := page.fonts["F1"]
		if font.ToUnicodeMap[0x41] != 'A' || font.ToUnicodeMap[0x42] != 'f' {
			t.Errorf("page %d scalar ToUnicode map = %#v; want both scalar prefixes", pageIndex+1, font.ToUnicodeMap)
		}
		if !bytes.Equal([]byte(string(font.ToUnicodeSequences[0x41])), []byte("A")) ||
			!bytes.Equal([]byte(string(font.ToUnicodeSequences[0x42])), []byte("fi")) {
			t.Errorf("page %d sequence ToUnicode map = %#v; want A and fi", pageIndex+1, font.ToUnicodeSequences)
		}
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

	_, err := buildVectorPagesPDF(pages, 100, 100)
	if !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("build PDF with conflicting scalar and sequence mappings error = %v; want ErrInvalidOptions", err)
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
			_, err := buildVectorPagesPDF(pages, 100, 100)
			if !errors.Is(err, ErrInvalidOptions) {
				t.Fatalf("build PDF with conflicting %s mappings error = %v; want ErrInvalidOptions", test.name, err)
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
	for pageIndex, page := range pages {
		font := page.fonts["F1"]
		if font.ToUnicodeMap[0x42] != 'f' {
			t.Errorf("page %d scalar ToUnicode map = %#v; want code 42 mapped to f", pageIndex+1, font.ToUnicodeMap)
		}
		if got := string(font.ToUnicodeSequences[0x42]); got != "fi" {
			t.Errorf("page %d sequence ToUnicode mapping = %q; want fi", pageIndex+1, got)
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
	if font.ToUnicodeMap[0x42] != 'f' {
		t.Fatalf("normalized scalar ToUnicode mapping = %#v; want code 42 mapped to f", font.ToUnicodeMap)
	}
	if got := string(font.ToUnicodeSequences[0x42]); got != "fi" {
		t.Fatalf("sequence ToUnicode mapping = %q; want fi", got)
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
	for pageIndex, page := range pages {
		font := page.fonts["F1"]
		if font.ToUnicodeMap[0x41] != 'A' || font.ToUnicodeMap[0x42] != 'f' {
			t.Errorf("page %d scalar ToUnicode map = %#v; want A and f", pageIndex+1, font.ToUnicodeMap)
		}
		if got := string(font.ToUnicodeSequences[0x41]); got != "A" {
			t.Errorf("page %d scalar sequence mapping = %q; want A", pageIndex+1, got)
		}
		if got := string(font.ToUnicodeSequences[0x42]); got != "fi" {
			t.Errorf("page %d multi-rune sequence mapping = %q; want fi", pageIndex+1, got)
		}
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
			name:    "surrogate scalar",
			scalars: map[byte]rune{0x41: rune(0xD800)},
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

			_, err := buildVectorPagesPDF(pages, 100, 100)
			if !errors.Is(err, ErrInvalidOptions) {
				t.Fatalf("build PDF with invalid Unicode mapping error = %v; want ErrInvalidOptions", err)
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
}


).FindAllSubmatch(cmap, -1)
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
	for _, expected := range [][]byte{
		[]byte("<00> <0041D83DDE00>"),
		[]byte("<01> <0042D83DDE00>"),
		[]byte("<FE> <0055D83DDE00>"),
		[]byte("<FF> <0056D83DDE00>"),
	} {
		if count := bytes.Count(cmap, expected); count != 1 {
			t.Errorf("ToUnicode CMap mapping %q occurs %d times; want exactly once", expected, count)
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
		if len(font.ToUnicodeMap) != 256 {
			t.Errorf("page %d merged scalar mapping count = %d; want 256", pageIndex+1, len(font.ToUnicodeMap))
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
		font := pdfFontResource{BaseFont: "Helvetica", ToUnicodeMap: mappings}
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
		if len(font.ToUnicodeMap) != 2 {
			t.Errorf("page %d merged ToUnicode mappings = %d; want 2", pageIndex+1, len(font.ToUnicodeMap))
		}
		for code, want := range map[byte]rune{0x41: 'A', 0x42: 'B'} {
			if got, ok := font.ToUnicodeMap[code]; !ok || got != want {
				t.Errorf("page %d mapping %02X = %U (present %t); want %U", pageIndex+1, code, got, ok, want)
			}
		}
	}
	for _, expected := range [][]byte{[]byte("<41> <0041>"), []byte("<42> <0042>")} {
		if count := bytes.Count(pdf, expected); count != 1 {
			t.Errorf("PDF ToUnicode mapping %q occurs %d times; want one shared CMap entry", expected, count)
		}
	}
	if count := bytes.Count(pdf, []byte("/BaseFont /Helvetica")); count != 1 {
		t.Errorf("serialized Helvetica font dictionaries = %d; want one shared font object", count)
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
	for _, mapping := range [][]byte{[]byte("<41> <0042>"), []byte("<41> <0041>")} {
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
