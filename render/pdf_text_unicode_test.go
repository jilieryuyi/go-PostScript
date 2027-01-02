package render

import (
	"bytes"
	"fmt"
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
		Text: "ABCD", FontName: "Helvetica",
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


// TestRenderPDFAccumulatesStandardEncodingAcrossPostScriptTextShows exercises
// the interpreter, graphics text snapshots, PDF page collection, and font
// serialization together. Distinct show operations must contribute to one
// font resource without dropping mappings used by earlier text paints.
func TestRenderPDFAccumulatesStandardEncodingAcrossPostScriptTextShows(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 100 50
/Helvetica findfont 12 scalefont setfont
5 30 moveto (ABCD) show
5 15 moveto (C) show
%%EOF
`)
	var output bytes.Buffer
	info, err := RenderPDF(source, &output, Options{})
	if err != nil {
		t.Fatalf("RenderPDF PostScript text: %v", err)
	}
	if info.Pages != 1 {
		t.Fatalf("PDF page count = %d; want 1", info.Pages)
	}
	pdf := output.Bytes()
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
		if !bytes.Contains(pdf, text) {
			t.Errorf("PDF output is missing PostScript text-show operation %q", text)
		}
	}
	if count := bytes.Count(pdf, []byte("/Type /Font")); count != 1 {
		t.Errorf("serialized font object count = %d; want 1", count)
	}
	if count := bytes.Count(pdf, []byte("begincmap")); count != 1 {
		t.Errorf("serialized ToUnicode CMap count = %d; want 1", count)
	}
}

// TestRenderPDFMapsLiberationAliasesToCore14BaseFonts exercises every
// supported Liberation family/style alias through the complete PostScript
// text-to-PDF path. Each alias must serialize as its metric-compatible Core 14
// face while retaining its source text and Unicode extraction mapping.
func TestRenderPDFMapsLiberationAliasesToCore14BaseFonts(t *testing.T) {
	aliases := []struct {
		name string
		base string
	}{
		{"LiberationSans", "Helvetica"},
		{"LiberationSans-Regular", "Helvetica"},
		{"LiberationSans-Bold", "Helvetica-Bold"},
		{"LiberationSans-Italic", "Helvetica-Oblique"},
		{"LiberationSans-BoldItalic", "Helvetica-BoldOblique"},
		{"LiberationSerif", "Times-Roman"},
		{"LiberationSerif-Regular", "Times-Roman"},
		{"LiberationSerif-Bold", "Times-Bold"},
		{"LiberationSerif-Italic", "Times-Italic"},
		{"LiberationSerif-BoldItalic", "Times-BoldItalic"},
		{"LiberationMono", "Courier"},
		{"LiberationMono-Regular", "Courier"},
		{"LiberationMono-Bold", "Courier-Bold"},
		{"LiberationMono-Italic", "Courier-Oblique"},
		{"LiberationMono-BoldItalic", "Courier-BoldOblique"},
	}

	source := "%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 100 500\n"
	for i, alias := range aliases {
		source += fmt.Sprintf("/%s findfont 12 scalefont setfont\n5 %d moveto (%c) show\n", alias.name, 480-i*30, 'A'+i)
	}
	source += "%%EOF\n"

	var output bytes.Buffer
	info, err := RenderPDF([]byte(source), &output, Options{})
	if err != nil {
		t.Fatalf("RenderPDF with Liberation font aliases: %v", err)
	}
	if info.Pages != 1 {
		t.Fatalf("PDF page count = %d; want 1", info.Pages)
	}
	pdf := output.Bytes()
	uniqueBaseFonts := make(map[string]struct{}, len(aliases))
	for i, alias := range aliases {
		uniqueBaseFonts[alias.base] = struct{}{}
		font := []byte("/BaseFont /" + alias.base)
		if !bytes.Contains(pdf, font) {
			t.Errorf("PDF is missing metric-compatible font resource %q for %q", font, alias.name)
		}
		// PDF content-stream text strings use encoding/hex's lowercase
		// alphabet, while ToUnicode CMap source codes use uppercase hex.
		textCode := fmt.Sprintf("<%02x>", 'A'+i)
		text := []byte(textCode + " Tj")
		if !bytes.Contains(pdf, text) {
			t.Errorf("PDF is missing PostScript text operation %q for %q", text, alias.name)
		}
		cmapCode := fmt.Sprintf("<%02X>", 'A'+i)
		mapping := []byte(fmt.Sprintf("%s <%04X>", cmapCode, 'A'+i))
		if !bytes.Contains(pdf, mapping) {
			t.Errorf("PDF ToUnicode CMap is missing mapping %q for %q", mapping, alias.name)
		}
	}
	if count := bytes.Count(pdf, []byte("/Type /Font")); count != len(uniqueBaseFonts) {
		t.Errorf("serialized font object count = %d; want %d unique Core 14 faces", count, len(uniqueBaseFonts))
	}
	if count := bytes.Count(pdf, []byte("begincmap")); count != len(uniqueBaseFonts) {
		t.Errorf("serialized ToUnicode CMap count = %d; want %d unique Core 14 faces", count, len(uniqueBaseFonts))
	}
}

// TestRenderPDFKeepsToUnicodeResourcesDistinctAcrossPostScriptFonts verifies
// that interpreter-driven font changes create independent PDF font resources
// and ToUnicode CMaps while preserving text painted with each font.
func TestRenderPDFKeepsToUnicodeResourcesDistinctAcrossPostScriptFonts(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 100 50
/Helvetica findfont 12 scalefont setfont
5 30 moveto (A) show
/Times-Roman findfont 12 scalefont setfont
5 15 moveto (B) show
%%EOF
`)
	var output bytes.Buffer
	info, err := RenderPDF(source, &output, Options{})
	if err != nil {
		t.Fatalf("RenderPDF PostScript with font switch: %v", err)
	}
	if info.Pages != 1 {
		t.Fatalf("PDF page count = %d; want 1", info.Pages)
	}
	pdf := output.Bytes()
	for _, font := range [][]byte{
		[]byte("/BaseFont /Helvetica"),
		[]byte("/BaseFont /Times-Roman"),
	} {
		if !bytes.Contains(pdf, font) {
			t.Errorf("PDF is missing font resource %q", font)
		}
	}
	for _, text := range [][]byte{
		[]byte("<41> Tj"),
		[]byte("<42> Tj"),
		[]byte("<43> Tj"),
		[]byte("<44> Tj"),
	} {
		if !bytes.Contains(pdf, text) {
			t.Errorf("PDF is missing PostScript text-show operation %q", text)
		}
	}
	if count := bytes.Count(pdf, []byte("/Type /Font")); count != 2 {
		t.Errorf("serialized font object count = %d; want 2", count)
	}
	if count := bytes.Count(pdf, []byte("begincmap")); count != 2 {
		t.Errorf("serialized ToUnicode CMap count = %d; want 2", count)
	}
}


// TestRenderPDFSharesCustomEncodingToUnicodeAcrossPostScriptPages verifies
// that a nonstandard Encoding vector remains part of font identity while its
// page-local glyph mappings are accumulated into one document-wide CMap.
func TestRenderPDFSharesCustomEncodingToUnicodeAcrossPostScriptPages(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 100 50
/MyEncoding StandardEncoding 256 array copy def
MyEncoding 65 /B put
MyEncoding 66 /C put
/MyFont /Helvetica findfont dup length dict begin
{1 index /FID ne {def} {pop pop} ifelse} forall
/Encoding MyEncoding def
currentdict end
/MyFont exch definefont pop
/MyFont findfont 12 scalefont setfont
5 30 moveto (A) show
showpage
5 30 moveto (B) show
showpage
%%EOF
`)
	var output bytes.Buffer
	info, err := RenderPDF(source, &output, Options{})
	if err != nil {
		t.Fatalf("RenderPDF custom-encoding PostScript text: %v", err)
	}
	if info.Pages != 2 {
		t.Fatalf("PDF page count = %d; want 2", info.Pages)
	}
	pdf := output.Bytes()
	for _, mapping := range [][]byte{
		[]byte("<41> <0042>"),
		[]byte("<42> <0043>"),
	} {
		if !bytes.Contains(pdf, mapping) {
			t.Errorf("PDF custom-encoding ToUnicode CMap is missing mapping %q", mapping)
		}
	}
	for _, text := range [][]byte{
		[]byte("<41> Tj"),
		[]byte("<42> Tj"),
	} {
		if !bytes.Contains(pdf, text) {
			t.Errorf("PDF output is missing custom-encoding text operation %q", text)
		}
	}
	if !bytes.Contains(pdf, []byte("/Differences")) {
		t.Error("PDF font dictionary is missing the custom Encoding Differences array")
	}
	if count := bytes.Count(pdf, []byte("/Type /Font")); count != 1 {
		t.Errorf("serialized font object count = %d; want one shared custom-encoding font", count)
	}
	if count := bytes.Count(pdf, []byte("begincmap")); count != 1 {
		t.Errorf("serialized ToUnicode CMap count = %d; want one shared custom-encoding CMap", count)
	}
}

// TestRenderPDFSharesToUnicodeFontAcrossPostScriptPages verifies that the
// same PostScript font used on separate pages is serialized as one reusable
// PDF font resource with one ToUnicode CMap and intact page text.
func TestRenderPDFSharesToUnicodeFontAcrossPostScriptPages(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 100 50
/Helvetica findfont 12 scalefont setfont
5 30 moveto (A) show
showpage
5 30 moveto (B) show
showpage
%%EOF
`)
	var output bytes.Buffer
	info, err := RenderPDF(source, &output, Options{})
	if err != nil {
		t.Fatalf("RenderPDF multi-page PostScript text: %v", err)
	}
	if info.Pages != 2 {
		t.Fatalf("PDF page count = %d; want 2", info.Pages)
	}
	pdf := output.Bytes()
	for _, text := range [][]byte{
		[]byte("<41> Tj"),
		[]byte("<42> Tj"),
	} {
		if !bytes.Contains(pdf, text) {
			t.Errorf("PDF output is missing page text operation %q", text)
		}
	}
	for _, mapping := range [][]byte{
		[]byte("<41> <0041>"),
		[]byte("<42> <0042>"),
	} {
		if !bytes.Contains(pdf, mapping) {
			t.Errorf("PDF ToUnicode CMap is missing mapping %q", mapping)
		}
	}
	if count := bytes.Count(pdf, []byte("/Type /Font")); count != 1 {
		t.Errorf("serialized font object count = %d; want one shared Helvetica font", count)
	}
	if count := bytes.Count(pdf, []byte("begincmap")); count != 1 {
		t.Errorf("serialized ToUnicode CMap count = %d; want one shared CMap", count)
	}
}


// TestRenderPDFKeepsDistinctCustomEncodingsOnSharedBaseFont verifies that
// two PostScript font dictionaries backed by Helvetica but using different
// Encoding vectors remain separate PDF font resources and ToUnicode CMaps.
func TestRenderPDFKeepsDistinctCustomEncodingsOnSharedBaseFont(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 100 50
/EncodingB StandardEncoding 256 array copy def
EncodingB 65 /B put
/FontB /Helvetica findfont dup length dict begin
{1 index /FID ne {def} {pop pop} ifelse} forall
/Encoding EncodingB def
currentdict end
/FontB exch def
/EncodingC StandardEncoding 256 array copy def
EncodingC 65 /C put
/FontC /Helvetica findfont dup length dict begin
{1 index /FID ne {def} {pop pop} ifelse} forall
/Encoding EncodingC def
currentdict end
/FontC exch def
FontB 12 scalefont setfont
5 30 moveto (A) show
FontC 12 scalefont setfont
5 15 moveto (A) show
%%EOF
`)
	var output bytes.Buffer
	info, err := RenderPDF(source, &output, Options{})
	if err != nil {
		t.Fatalf("RenderPDF PostScript fonts with distinct custom encodings: %v", err)
	}
	if info.Pages != 1 {
		t.Fatalf("PDF page count = %d; want 1", info.Pages)
	}
	pdf := output.Bytes()
	for _, mapping := range [][]byte{
		[]byte("<41> <0042>"),
		[]byte("<41> <0043>"),
	} {
		if !bytes.Contains(pdf, mapping) {
			t.Errorf("PDF ToUnicode CMaps are missing custom mapping %q", mapping)
		}
	}
	if count := bytes.Count(pdf, []byte("/Type /Font")); count != 2 {
		t.Errorf("serialized font object count = %d; want two distinct custom-encoding fonts", count)
	}
	if count := bytes.Count(pdf, []byte("begincmap")); count != 2 {
		t.Errorf("serialized ToUnicode CMap count = %d; want two distinct mappings", count)
	}
	if count := bytes.Count(pdf, []byte("/Differences")); count != 2 {
		t.Errorf("custom Encoding Differences count = %d; want 2", count)
	}
}


// TestRenderPDFKeepsDistinctCustomEncodingsAcrossPostScriptPages verifies
// page-level ToUnicode accumulation does not merge distinct encodings merely
// because their font dictionaries share the same base font.
func TestRenderPDFKeepsDistinctCustomEncodingsAcrossPostScriptPages(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 100 50
/EncodingB StandardEncoding 256 array copy def
EncodingB 65 /B put
/FontB /Helvetica findfont dup length dict begin
{1 index /FID ne {def} {pop pop} ifelse} forall
/Encoding EncodingB def
currentdict end
/FontB exch def
/EncodingC StandardEncoding 256 array copy def
EncodingC 65 /C put
/FontC /Helvetica findfont dup length dict begin
{1 index /FID ne {def} {pop pop} ifelse} forall
/Encoding EncodingC def
currentdict end
/FontC exch def
FontB 12 scalefont setfont
5 30 moveto (A) show
showpage
FontC 12 scalefont setfont
5 30 moveto (A) show
showpage
%%EOF
`)
	var output bytes.Buffer
	info, err := RenderPDF(source, &output, Options{})
	if err != nil {
		t.Fatalf("RenderPDF multi-page PostScript fonts with distinct custom encodings: %v", err)
	}
	if info.Pages != 2 {
		t.Fatalf("PDF page count = %d; want 2", info.Pages)
	}
	pdf := output.Bytes()
	for _, mapping := range [][]byte{
		[]byte("<41> <0042>"),
		[]byte("<41> <0043>"),
	} {
		if !bytes.Contains(pdf, mapping) {
			t.Errorf("PDF ToUnicode CMaps are missing page-specific custom mapping %q", mapping)
		}
	}
	// Vector page content streams are emitted as plain PDF streams (without
	// /Filter), so the original encoded text bytes are directly inspectable.
	if count := bytes.Count(pdf, []byte("<41> Tj")); count != 2 {
		t.Errorf("PDF text operation count for original encoded byte = %d; want 2", count)
	}
	if count := bytes.Count(pdf, []byte("/Type /Font")); count != 2 {
		t.Errorf("serialized font object count = %d; want two page-specific custom-encoding fonts", count)
	}
	if count := bytes.Count(pdf, []byte("begincmap")); count != 2 {
		t.Errorf("serialized ToUnicode CMap count = %d; want two page-specific mappings", count)
	}
	if count := bytes.Count(pdf, []byte("/Differences")); count != 2 {
		t.Errorf("custom Encoding Differences count = %d; want 2", count)
	}
}


// TestRenderPDFEncodesSupplementaryAndLigatureGlyphNamesInToUnicode exercises
// multi-scalar glyph-name decoding through a real PostScript custom Encoding,
// PDF text operation, and serialized ToUnicode CMap. Supplementary scalars
// must be emitted as UTF-16 surrogate pairs and underscore ligatures as the
// complete multi-rune destination.
func TestRenderPDFEncodesSupplementaryAndLigatureGlyphNamesInToUnicode(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0 EPSF-3.0
%%BoundingBox: 0 0 100 50
/CustomEncoding StandardEncoding 256 array copy def
CustomEncoding 65 /uniD83DDE00 put
CustomEncoding 66 /f_i put
CustomEncoding 67 /uni00410301 put
CustomEncoding 68 /uni2764FE0F put
/CustomFont /Helvetica findfont dup length dict begin
{1 index /FID ne {def} {pop pop} ifelse} forall
/Encoding CustomEncoding def
currentdict end def
CustomFont 12 scalefont setfont
5 30 moveto (ABCD) show
%%EOF
`)
	var output bytes.Buffer
	info, err := RenderPDF(source, &output, Options{})
	if err != nil {
		t.Fatalf("RenderPDF supplementary and ligature glyph names: %v", err)
	}
	if info.Pages != 1 {
		t.Fatalf("PDF page count = %d; want 1", info.Pages)
	}
	pdf := output.Bytes()
	for _, mapping := range [][]byte{
		[]byte("<41> <D83DDE00>"),
		[]byte("<42> <00660069>"),
		[]byte("<43> <00410301>"),
		[]byte("<44> <2764FE0F>"),
	} {
		if !bytes.Contains(pdf, mapping) {
			t.Errorf("PDF ToUnicode CMap is missing glyph-name mapping %q", mapping)
		}
	}
	// The interpreter may emit separate text operations for glyphs with
	// multi-scalar Unicode mappings. Verify each original Encoding byte in
	// the final uncompressed page stream rather than assuming one combined Tj.
	for _, operation := range [][]byte{
		[]byte("<41> Tj"),
		[]byte("<42> Tj"),
		[]byte("<43> Tj"),
		[]byte("<44> Tj"),
	} {
		if count := bytes.Count(pdf, operation); count != 1 {
			t.Errorf("PDF page content contains original Encoding byte operation %q %d times; want 1", operation, count)
		}
	}
	var encoding [256]string
	for code := 0; code < len(encoding); code++ {
		encoding[code], _ = graphics.StandardEncodingGlyphName(byte(code))
	}
	encoding[65], encoding[66], encoding[67], encoding[68] = "uniD83DDE00", "f_i", "uni00410301", "uni2764FE0F"
	textOperation := graphics.TextOperation{
		Text: "AB", FontName: "Helvetica", Encoding: encoding, EncodingSet: true,
		Origin: graphics.Point{X: 5, Y: 30},
		Matrix: graphics.Matrix{A: 1, D: 1},
		Color: color.RGBA{A: 255},
	}
	bounds := document.Box{LLX: 0, LLY: 0, URX: 100, URY: 50}
	content, _, _, contentErr := pdfContentOrderedWithImagesForPageAtScale(
		[]paintEvent{{sequence: 1, text: &textOperation}}, 1, 1, bounds, bounds,
	)
	if contentErr != nil {
		t.Fatalf("build PDF text content for original Encoding bytes: %v", contentErr)
	}
	if !bytes.Contains(content, []byte("<4142> Tj")) {
		t.Errorf("PDF page content = %q; want original Encoding bytes <4142> Tj", content)
	}
	if count := bytes.Count(pdf, []byte("/Type /Font")); count != 1 {
		t.Errorf("serialized font object count = %d; want 1", count)
	}
	if count := bytes.Count(pdf, []byte("begincmap")); count != 1 {
		t.Errorf("serialized ToUnicode CMap count = %d; want 1", count)
	}
}


// TestRenderPDFKeepsCustomAndDefaultEncodingSeparateAcrossPostScriptPages
// verifies that a page-local custom Encoding does not collide with the
// implicit StandardEncoding resource for the same base font on another page.
func TestRenderPDFKeepsCustomAndDefaultEncodingSeparateAcrossPostScriptPages(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 100 50
/CustomEncoding StandardEncoding 256 array copy def
CustomEncoding 65 /B put
/CustomFont /Helvetica findfont dup length dict begin
{1 index /FID ne {def} {pop pop} ifelse} forall
/Encoding CustomEncoding def
currentdict end def
CustomFont 12 scalefont setfont
5 30 moveto (A) show
showpage
/Helvetica findfont 12 scalefont setfont
5 30 moveto (A) show
showpage
%%EOF
`)
	var output bytes.Buffer
	info, err := RenderPDF(source, &output, Options{})
	if err != nil {
		t.Fatalf("RenderPDF custom and default Encoding pages: %v", err)
	}
	if info.Pages != 2 {
		t.Fatalf("PDF page count = %d; want 2", info.Pages)
	}

	pdf := output.Bytes()
	for _, mapping := range [][]byte{
		[]byte("<41> <0042>"),
		[]byte("<41> <0041>"),
	} {
		if count := bytes.Count(pdf, mapping); count != 1 {
			t.Errorf("page-specific ToUnicode mapping %q occurs %d times; want exactly one", mapping, count)
		}
	}
	if count := bytes.Count(pdf, []byte("/BaseFont /Helvetica")); count != 2 {
		t.Errorf("serialized Helvetica font dictionaries = %d; want separate custom/default resources", count)
	}
	if count := bytes.Count(pdf, []byte("/Type /Font")); count != 2 {
		t.Errorf("serialized font object count = %d; want 2", count)
	}
	if count := bytes.Count(pdf, []byte("begincmap")); count != 2 {
		t.Errorf("serialized ToUnicode CMap count = %d; want 2", count)
	}
	if count := bytes.Count(pdf, []byte("/Differences")); count != 1 {
		t.Errorf("custom Encoding Differences count = %d; want 1", count)
	}
}
