package render

import (
	"bytes"
	"regexp"
	"testing"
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
