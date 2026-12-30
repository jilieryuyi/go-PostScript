package render

import (
	"bytes"
	"image/color"
	"testing"

	"github.com/jilieryuyi/go-PostScript/document"
	"github.com/jilieryuyi/go-PostScript/graphics"
)

// TestPDFTextOperationsAccumulateStandardEncodingToUnicodeMappings verifies
// that successive text paints using one font resource contribute their glyph
// mappings to the same PDF ToUnicode CMap and retain the original text bytes.
func TestPDFTextOperationsAccumulateStandardEncodingToUnicodeMappings(t *testing.T) {
	first := graphics.TextOperation{
		Text: "AB", FontName: "Helvetica",
		Origin: graphics.Point{X: 12, Y: 24},
		Matrix: graphics.Matrix{A: 1, D: 1},
		Color: color.RGBA{A: 255},
	}
	second := graphics.TextOperation{
		Text: "C", FontName: "Helvetica",
		Origin: graphics.Point{X: 12, Y: 40},
		Matrix: graphics.Matrix{A: 1, D: 1},
		Color: color.RGBA{A: 255},
	}
	events := []paintEvent{
		{sequence: 1, text: &first},
		{sequence: 2, text: &second},
	}
	bounds := document.Box{LLX: 0, LLY: 0, URX: 100, URY: 100}
	content, fonts, images, err := pdfContentOrderedWithImagesForPageAtScale(
		events, 1, 1, bounds, bounds,
	)
	if err != nil {
		t.Fatalf("build PDF text content: %v", err)
	}
	if len(fonts) != 1 {
		t.Fatalf("font resource count = %d, want one shared Helvetica resource", len(fonts))
	}
	if len(images) != 0 {
		t.Fatalf("image resource count = %d, want none", len(images))
	}

	pdf, err := buildVectorPagesPDF([]pdfVectorPage{{
		content: content,
		fonts:   fonts,
	}}, 100, 100)
	if err != nil {
		t.Fatalf("serialize PDF text page: %v", err)
	}
	for _, mapping := range [][]byte{
		[]byte("<41> <0041>"),
		[]byte("<42> <0042>"),
		[]byte("<43> <0043>"),
	} {
		if !bytes.Contains(pdf, mapping) {
			t.Errorf("PDF ToUnicode CMap is missing mapping %q", mapping)
		}
	}
	for _, text := range [][]byte{
		[]byte("<4142> Tj"),
		[]byte("<43> Tj"),
	} {
		if !bytes.Contains(content, text) {
			t.Errorf("PDF page content is missing text operation %q", text)
		}
	}
	if count := bytes.Count(pdf, []byte("/Type /Font")); count != 1 {
		t.Errorf("serialized font object count = %d, want 1", count)
	}
	if count := bytes.Count(pdf, []byte("begincmap")); count != 1 {
		t.Errorf("serialized ToUnicode CMap count = %d, want 1", count)
	}
}
