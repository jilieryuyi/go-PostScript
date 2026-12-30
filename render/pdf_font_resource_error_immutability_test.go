package render

import (
	"errors"
	"reflect"
	"testing"
)

// TestBuildVectorPagesPDFFailedSerializationDoesNotMutateCallerFontResources
// verifies that a failure discovered after cross-page ToUnicode normalization
// cannot leak the merged font maps back into caller-owned page resources.
func TestBuildVectorPagesPDFFailedSerializationDoesNotMutateCallerFontResources(t *testing.T) {
	sharedCMap := []byte("caller-owned CMap bytes")
	firstSequence := []rune{'A'}
	secondSequence := []rune{'B'}
	pages := []pdfVectorPage{
		{
			content: []byte("BT /F1 12 Tf <41> Tj ET"),
			fonts: map[string]pdfFontResource{
				"F1": {
					BaseFont: "Helvetica",
					ToUnicode: sharedCMap,
					ToUnicodeMap: map[byte]rune{0x41: 'A'},
					ToUnicodeSequences: map[byte][]rune{0x41: firstSequence},
				},
			},
		},
		{
			// The valid F1 mapping is merged before this missing resource is
			// rejected by the later page-content font-reference validation.
			content: []byte("BT /Missing 12 Tf ET"),
			fonts: map[string]pdfFontResource{
				"F1": {
					BaseFont: "Helvetica",
					ToUnicode: sharedCMap,
					ToUnicodeMap: map[byte]rune{0x42: 'B'},
					ToUnicodeSequences: map[byte][]rune{0x42: secondSequence},
				},
			},
		},
	}

	clonePages := func(source []pdfVectorPage) []pdfVectorPage {
		cloned := make([]pdfVectorPage, len(source))
		for pageIndex, page := range source {
			cloned[pageIndex].content = append([]byte(nil), page.content...)
			if page.fonts == nil {
				continue
			}
			cloned[pageIndex].fonts = make(map[string]pdfFontResource, len(page.fonts))
			for name, font := range page.fonts {
				font.ToUnicode = append([]byte(nil), font.ToUnicode...)
				if font.ToUnicodeMap != nil {
					font.ToUnicodeMap = make(map[byte]rune, len(font.ToUnicodeMap))
					for code, value := range page.fonts[name].ToUnicodeMap {
						font.ToUnicodeMap[code] = value
					}
				}
				if font.ToUnicodeSequences != nil {
					font.ToUnicodeSequences = make(map[byte][]rune, len(font.ToUnicodeSequences))
					for code, sequence := range page.fonts[name].ToUnicodeSequences {
						font.ToUnicodeSequences[code] = append([]rune(nil), sequence...)
					}
				}
				cloned[pageIndex].fonts[name] = font
			}
		}
		return cloned
	}
	before := clonePages(pages)
	cmapData := &sharedCMap[0]
	firstSequenceData := &firstSequence[0]
	secondSequenceData := &secondSequence[0]

	output, err := buildVectorPagesPDF(pages, 10, 10)
	if !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("buildVectorPagesPDF error = %v; want ErrInvalidOptions for missing page font reference", err)
	}
	if output != nil {
		t.Fatalf("failed build returned %d bytes; want nil output", len(output))
	}
	if !reflect.DeepEqual(pages, before) {
		t.Fatalf("caller page/font resources changed after failed PDF serialization:\n got: %#v\nwant: %#v", pages, before)
	}
	if &pages[0].fonts["F1"].ToUnicode[0] != cmapData ||
		&pages[1].fonts["F1"].ToUnicode[0] != cmapData {
		t.Fatal("shared caller ToUnicode backing storage changed after failed serialization")
	}
	if &pages[0].fonts["F1"].ToUnicodeSequences[0x41][0] != firstSequenceData ||
		&pages[1].fonts["F1"].ToUnicodeSequences[0x42][0] != secondSequenceData {
		t.Fatal("caller ToUnicode sequence backing storage changed after failed serialization")
	}
}
