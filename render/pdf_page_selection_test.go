package render

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
)

func pdfPageContentForSelectionTest(t *testing.T, pdf []byte, pageObject int) []byte {
	t.Helper()
	objectBody := func(number int) []byte {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF object %d is unterminated", number)
		}
		return pdf[start : start+end]
	}
	page := objectBody(pageObject)
	const marker = "/Contents "
	at := bytes.Index(page, []byte(marker))
	if at < 0 {
		t.Fatalf("page object %d has no content reference: %s", pageObject, page)
	}
	var contentObject int
	if _, err := fmt.Sscanf(string(page[at:]), "/Contents %d 0 R", &contentObject); err != nil {
		t.Fatalf("parse page %d content reference: %v", pageObject, err)
	}
	body := objectBody(contentObject)
	const streamMarker = "\nstream\n"
	streamAt := bytes.Index(body, []byte(streamMarker))
	if streamAt < 0 {
		t.Fatalf("page %d content object %d has no stream", pageObject, contentObject)
	}
	stream := body[streamAt+len(streamMarker):]
	end := bytes.Index(stream, []byte("\nendstream"))
	if end < 0 {
		t.Fatalf("page %d content stream is unterminated", pageObject)
	}
	return append([]byte(nil), stream[:end]...)
}

func TestRenderPDFPageSelectionPreservesClippedShearedImageMasks(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0\n" +
		"%%Pages: 2\n%%BoundingBox: -10 -5 40 35\n%%EndComments\n" +
		"%%Page: 1 1\n%%PageBoundingBox: 5 7 25 27\n" +
		"gsave\nnewpath 6 8 moveto 18 8 lineto 18 19 lineto 6 19 lineto closepath clip\n" +
		"1 0 0 setrgbcolor 2 2 true [0.46153846153846156 0.07692307692307693 0.15384615384615385 -0.3076923076923077 -5.846153846153846 3.6923076923076925] <8040> imagemask\ngrestore\nshowpage\n" +
		"%%Page: 2 2\n%%PageBoundingBox: -5 -2 15 18\n" +
		"gsave\nnewpath -4 -1 moveto 8 -1 lineto 8 10 lineto -4 10 lineto closepath clip\n" +
		"0 0 1 setrgbcolor 2 2 false [0.46153846153846156 0.07692307692307693 0.15384615384615385 -0.3076923076923077 0.15384615384615385 2.6923076923076925] <8040> imagemask\ngrestore\nshowpage\n%%EOF\n")

	var full bytes.Buffer
	fullInfo, err := RenderPDF(source, &full, Options{})
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	if fullInfo.Pages != 2 {
		t.Fatalf("full PDF pages = %d; want 2", fullInfo.Pages)
	}
	fullRGB := decodePDFFlateImageStreams(t, full.Bytes(), "/DeviceRGB")
	fullAlpha := decodePDFFlateImageStreams(t, full.Bytes(), "/DeviceGray")
	if len(fullRGB) != 2 || len(fullAlpha) != 2 {
		t.Fatalf("full PDF RGB/soft-mask streams = %d/%d; want 2/2", len(fullRGB), len(fullAlpha))
	}
	if !bytes.Equal(fullRGB[0], []byte{255, 0, 0, 0, 0, 0, 0, 0, 0, 255, 0, 0}) ||
		!bytes.Equal(fullRGB[1], []byte{0, 0, 0, 0, 0, 255, 0, 0, 255, 0, 0, 0}) {
		t.Fatalf("full PDF RGB samples = %v / %v; want page-local red/blue samples", fullRGB[0], fullRGB[1])
	}
	if !bytes.Equal(fullAlpha[0], []byte{255, 0, 0, 255}) ||
		!bytes.Equal(fullAlpha[1], []byte{0, 255, 255, 0}) {
		t.Fatalf("full PDF soft-mask samples = %v / %v; want page-local mask polarity", fullAlpha[0], fullAlpha[1])
	}

	for index, selection := range []string{"1", "2"} {
		t.Run(selection, func(t *testing.T) {
			var selected bytes.Buffer
			info, err := RenderPDFPageSelection(source, &selected, Options{}, selection)
			if err != nil {
				t.Fatalf("RenderPDFPageSelection(%s): %v", selection, err)
			}
			if info.Pages != 1 {
				t.Fatalf("selected PDF pages = %d; want 1", info.Pages)
			}
			pdf := selected.Bytes()
			if got := strings.Count(string(pdf), "/Subtype /Image"); got != 2 {
				t.Fatalf("selected PDF image and soft-mask XObjects = %d; want 2", got)
			}
			if !bytes.Equal(pdfPageContentForSelectionTest(t, full.Bytes(), 3+2*index),
				pdfPageContentForSelectionTest(t, pdf, 3)) {
				t.Fatalf("selected page %s content stream differs from its full-document page", selection)
			}
			rgb := decodePDFFlateImageStreams(t, pdf, "/DeviceRGB")
			alpha := decodePDFFlateImageStreams(t, pdf, "/DeviceGray")
			if len(rgb) != 1 || len(alpha) != 1 {
				t.Fatalf("selected PDF RGB/soft-mask streams = %d/%d; want 1/1", len(rgb), len(alpha))
			}
			if !bytes.Equal(rgb[0], fullRGB[index]) {
				t.Fatalf("selected RGB samples = %v; full page %s samples = %v", rgb[0], selection, fullRGB[index])
			}
			if !bytes.Equal(alpha[0], fullAlpha[index]) {
				t.Fatalf("selected soft-mask samples = %v; full page %s samples = %v", alpha[0], selection, fullAlpha[index])
			}
		})
	}
	var reordered bytes.Buffer
	reorderedInfo, err := RenderPDFPageSelection(source, &reordered, Options{}, "2,1")
	if err != nil {
		t.Fatalf("RenderPDFPageSelection(2,1): %v", err)
	}
	if reorderedInfo.Pages != 2 {
		t.Fatalf("reordered PDF pages = %d; want 2", reorderedInfo.Pages)
	}
	reorderedPDF := reordered.Bytes()
	for outputIndex, sourceIndex := range []int{1, 0} {
		if !bytes.Equal(
			pdfPageContentForSelectionTest(t, full.Bytes(), 3+2*sourceIndex),
			pdfPageContentForSelectionTest(t, reorderedPDF, 3+2*outputIndex),
		) {
			t.Fatalf("reordered PDF output page %d does not match full-document page %d", outputIndex+1, sourceIndex+1)
		}
	}
	reorderedRGB := decodePDFFlateImageStreams(t, reorderedPDF, "/DeviceRGB")
	reorderedAlpha := decodePDFFlateImageStreams(t, reorderedPDF, "/DeviceGray")
	if len(reorderedRGB) != 2 || len(reorderedAlpha) != 2 {
		t.Fatalf("reordered PDF RGB/soft-mask streams = %d/%d; want 2/2", len(reorderedRGB), len(reorderedAlpha))
	}
	for outputIndex, sourceIndex := range []int{1, 0} {
		if !bytes.Equal(reorderedRGB[outputIndex], fullRGB[sourceIndex]) {
			t.Errorf("reordered RGB stream %d = %v; want source page %d samples %v", outputIndex+1, reorderedRGB[outputIndex], sourceIndex+1, fullRGB[sourceIndex])
		}
		if !bytes.Equal(reorderedAlpha[outputIndex], fullAlpha[sourceIndex]) {
			t.Errorf("reordered soft-mask stream %d = %v; want source page %d samples %v", outputIndex+1, reorderedAlpha[outputIndex], sourceIndex+1, fullAlpha[sourceIndex])
		}
	}

}


func TestSelectedPDFPagesMatchFullRenderWithFinalUndeliveredPage(t *testing.T) {
	source := finalUndeliveredSelectionFixture()
	var full bytes.Buffer
	fullInfo, err := RenderPDF(source, &full, Options{})
	if err != nil {
		t.Fatalf("RenderPDF: %v", err)
	}
	if fullInfo.Pages != 2 || strings.Count(full.String(), "/Type /Page /Parent") != 2 {
		t.Fatalf("full PDF pages = %d; page objects = %d; want 2", fullInfo.Pages, strings.Count(full.String(), "/Type /Page /Parent"))
	}
	fullStreams := [][]byte{
		pdfPageContentForSelectionTest(t, full.Bytes(), 3),
		pdfPageContentForSelectionTest(t, full.Bytes(), 5),
	}
	if !bytes.Contains(fullStreams[0], []byte("1.000000 0.000000 0.000000 rg")) {
		t.Fatalf("first full PDF page has no red paint operator: %s", fullStreams[0])
	}
	if !bytes.Contains(fullStreams[1], []byte("0.000000 0.000000 1.000000 rg")) {
		t.Fatalf("final full PDF page has no blue paint operator: %s", fullStreams[1])
	}

	for _, selection := range []string{"1", "2", "2,1"} {
		t.Run(selection, func(t *testing.T) {
			var selected bytes.Buffer
			info, err := RenderPDFPageSelection(source, &selected, Options{}, selection)
			if err != nil {
				t.Fatalf("RenderPDFPageSelection(%s): %v", selection, err)
			}
			indices := []int{0}
			if selection == "2" {
				indices = []int{1}
			} else if selection == "2,1" {
				indices = []int{1, 0}
			}
			pdf := selected.Bytes()
			if info.Pages != len(indices) || strings.Count(selected.String(), "/Type /Page /Parent") != len(indices) {
				t.Fatalf("selected PDF pages = %d, page objects = %d; want %d", info.Pages, strings.Count(selected.String(), "/Type /Page /Parent"), len(indices))
			}
			for outputIndex, sourceIndex := range indices {
				pageObject := 3 + 2*outputIndex
				got := pdfPageContentForSelectionTest(t, pdf, pageObject)
				if !bytes.Equal(got, fullStreams[sourceIndex]) {
					t.Errorf("selected PDF output page %d does not match full-render page %d", outputIndex+1, sourceIndex+1)
				}
			}
		})
	}
}
