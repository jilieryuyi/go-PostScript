package render

import (
	"bytes"
	"errors"
	"fmt"
	"testing"

	"github.com/jilieryuyi/go-PostScript/graphics"
)

// pdfPageContentForSelectionTest extracts a generated page-content stream by object number.

func pdfPageContentForSelectionTest(t *testing.T, output []byte, objectNumber int) []byte {
	t.Helper()
	if objectNumber <= 0 {
		t.Fatalf("invalid PDF content object number %d", objectNumber)
	}
	objectHeader := []byte(fmt.Sprintf("%d 0 obj\n", objectNumber))
	objectStart := bytes.Index(output, objectHeader)
	if objectStart < 0 {
		t.Fatalf("PDF content object %d not found", objectNumber)
	}
	streamMarker := []byte("\nstream\n")
	streamStart := bytes.Index(output[objectStart+len(objectHeader):], streamMarker)
	if streamStart < 0 {
		t.Fatalf("PDF content object %d has no stream", objectNumber)
	}
	streamStart += objectStart + len(objectHeader) + len(streamMarker)
	streamEnd := bytes.Index(output[streamStart:], []byte("\nendstream"))
	if streamEnd < 0 {
		t.Fatalf("PDF content object %d has no endstream marker", objectNumber)
	}
	return append([]byte(nil), output[streamStart:streamStart+streamEnd]...)
}

func TestPDFObjectExtentsSortsPhysicalOffsetsAndRejectsInvalidTables(t *testing.T) {
	objects, err := pdfObjectExtents([]int{0, 90, 30, 60}, 100)
	if err != nil {
		t.Fatalf("pdfObjectExtents returned error: %v", err)
	}
	want := []pdfObjectExtent{
		{number: 2, offset: 30},
		{number: 3, offset: 60},
		{number: 1, offset: 90},
	}
	if len(objects) != len(want) {
		t.Fatalf("got %d extents, want %d", len(objects), len(want))
	}
	for index := range want {
		if objects[index] != want[index] {
			t.Fatalf("extent %d = %+v, want %+v", index, objects[index], want[index])
		}
	}

	tests := []struct {
		name string
		offsets []int
		limit int
	}{
		{name: "too few objects", offsets: []int{0, 10, 20}, limit: 100},
		{name: "zero offset", offsets: []int{0, 0, 20, 30}, limit: 100},
		{name: "negative offset", offsets: []int{0, -1, 20, 30}, limit: 100},
		{name: "offset at limit", offsets: []int{0, 10, 20, 100}, limit: 100},
		{name: "duplicate offsets", offsets: []int{0, 10, 10, 30}, limit: 100},
		{name: "nonpositive limit", offsets: []int{0, 10, 20, 30}, limit: 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := pdfObjectExtents(test.offsets, test.limit); err == nil {
				t.Fatalf("pdfObjectExtents(%v, %d) succeeded, want error", test.offsets, test.limit)
			}
		})
	}
}

func TestValidatePDFWrittenObjectsWithExtentsAcceptsOutOfOrderObjects(t *testing.T) {
	output := []byte("%PDF-1.7\n2 0 obj\n<<>>\nendobj\n1 0 obj\n<<>>\nendobj\n3 0 obj\n<<>>\nendobj\n")
	offsets := []int{
		0,
		bytes.Index(output, []byte("1 0 obj\n")),
		bytes.Index(output, []byte("2 0 obj\n")),
		bytes.Index(output, []byte("3 0 obj\n")),
	}
	objects, err := pdfObjectExtents(offsets, len(output))
	if err != nil {
		t.Fatalf("pdfObjectExtents returned error: %v", err)
	}
	if err := validatePDFWrittenObjectsWithExtents(output, offsets, objects); err != nil {
		t.Fatalf("validatePDFWrittenObjectsWithExtents rejected valid out-of-order objects: %v", err)
	}
	if err := validatePDFWrittenObjects(output, offsets); err != nil {
		t.Fatalf("validatePDFWrittenObjects wrapper rejected valid out-of-order objects: %v", err)
	}
}

func TestValidatePDFWrittenObjectsWithExtentsRejectsMalformedIndexes(t *testing.T) {
	output := []byte("%PDF-1.7\n2 0 obj\n<<>>\nendobj\n1 0 obj\n<<>>\nendobj\n3 0 obj\n<<>>\nendobj\n")
	offsets := []int{
		0,
		bytes.Index(output, []byte("1 0 obj\n")),
		bytes.Index(output, []byte("2 0 obj\n")),
		bytes.Index(output, []byte("3 0 obj\n")),
	}
	valid, err := pdfObjectExtents(offsets, len(output))
	if err != nil {
		t.Fatalf("pdfObjectExtents returned error: %v", err)
	}

	tests := []struct {
		name string
		edit func([]pdfObjectExtent) []pdfObjectExtent
	}{
		{name: "negative offset", edit: func(objects []pdfObjectExtent) []pdfObjectExtent {
			objects[0].offset = -1
			return objects
		}},
		{name: "zero offset", edit: func(objects []pdfObjectExtent) []pdfObjectExtent {
			objects[0].offset = 0
			return objects
		}},
		{name: "offset beyond output", edit: func(objects []pdfObjectExtent) []pdfObjectExtent {
			objects[0].offset = len(output)
			return objects
		}},
		{name: "unsorted extents", edit: func(objects []pdfObjectExtent) []pdfObjectExtent {
			objects[0], objects[1] = objects[1], objects[0]
			return objects
		}},
		{name: "offset does not match xref table", edit: func(objects []pdfObjectExtent) []pdfObjectExtent {
			objects[0].offset++
			return objects
		}},
		{name: "object number out of range", edit: func(objects []pdfObjectExtent) []pdfObjectExtent {
			objects[0].number = len(offsets)
			return objects
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			objects := append([]pdfObjectExtent(nil), valid...)
			objects = test.edit(objects)
			if err := validatePDFWrittenObjectsWithExtents(output, offsets, objects); err == nil {
				t.Fatal("validatePDFWrittenObjectsWithExtents succeeded with malformed extents, want error")
			}
		})
	}
}

func TestPDFObjectReferenceExtentsAllowZeroBasedFragments(t *testing.T) {
	objects, err := pdfObjectReferenceExtents([]int{0, 0, 40, 80}, 120)
	if err != nil {
		t.Fatalf("pdfObjectReferenceExtents rejected a zero-based object fragment: %v", err)
	}
	if len(objects) != 3 || objects[0] != (pdfObjectExtent{number: 1, offset: 0}) ||
		objects[1] != (pdfObjectExtent{number: 2, offset: 40}) ||
		objects[2] != (pdfObjectExtent{number: 3, offset: 80}) {
		t.Fatalf("unexpected zero-based reference extents: %+v", objects)
	}
	if _, err := pdfObjectExtents([]int{0, 0, 40, 80}, 120); err == nil {
		t.Fatal("pdfObjectExtents accepted a zero offset for a complete serialized PDF")
	}
}


// TestOrderedPDFPagesForSelectionPreservesOrderAndCanonicalSampleLifetime
// exercises sparse selected-page capture, caller-defined output order, and
// sample ownership after temporary cross-page indexes are released.
func TestOrderedPDFPagesForSelectionPreservesOrderAndCanonicalSampleLifetime(t *testing.T) {
	selection, err := parsePageSelection("4,2")
	if err != nil {
		t.Fatalf("parse page selection: %v", err)
	}

	pageTwoSamples := []byte{0x10, 0x20, 0x30, 0x40}
	pageFourSamples := append([]byte(nil), pageTwoSamples...)
	captured := map[int]pdfVectorPage{
		1: {
			content: []byte("page-two"),
			images: []pdfImageResource{{
				Width: 4, Height: 1, ColorSpace: graphics.ImageColorSpaceRGB,
				RGB: pageTwoSamples,
			}},
		},
		3: {
			content: []byte("page-four"),
			images: []pdfImageResource{{
				Width: 4, Height: 1, ColorSpace: graphics.ImageColorSpaceRGB,
				RGB: pageFourSamples,
			}},
		},
	}

	// Only selected source pages are captured; the unselected pages 1 and 3
	// have no records and therefore cannot contribute image resources.
	if len(captured) != 2 {
		t.Fatalf("captured page records = %d; want only two selected pages", len(captured))
	}
	set := newPDFPageImageSampleSet()
	for _, pageIndex := range []int{1, 3} {
		if err := set.sharePageContext(nil, &captured[pageIndex]); err != nil {
			t.Fatalf("share selected page %d samples: %v", pageIndex+1, err)
		}
	}
	if &captured[1].images[0].RGB[0] != &captured[3].images[0].RGB[0] {
		t.Fatal("equal selected-page image samples were not canonicalized")
	}

	pages, err := orderedPDFPagesForSelection(captured, selection, 4)
	if err != nil {
		t.Fatalf("order selected PDF pages: %v", err)
	}
	if len(pages) != 2 {
		t.Fatalf("ordered PDF pages = %d; want 2", len(pages))
	}
	if !bytes.Equal(pages[0].content, []byte("page-four")) ||
		!bytes.Equal(pages[1].content, []byte("page-two")) {
		t.Fatalf("selected page order = %q, %q; want page-four, page-two", pages[0].content, pages[1].content)
	}
	canonical := pages[0].images[0].RGB
	if len(canonical) != len(pageTwoSamples) ||
		&canonical[0] != &pageTwoSamples[0] ||
		&pages[1].images[0].RGB[0] != &canonical[0] {
		t.Fatal("ordered pages do not retain the shared canonical sample buffer")
	}

	// The ordered page slice is the serialization owner after this point.
	set.release()
	set = nil
	captured = nil
	pageTwoSamples = nil
	pageFourSamples = nil
	if !bytes.Equal(pages[0].images[0].RGB, []byte{0x10, 0x20, 0x30, 0x40}) ||
		!bytes.Equal(pages[1].images[0].RGB, []byte{0x10, 0x20, 0x30, 0x40}) {
		t.Fatal("releasing collection indexes or capture records invalidated selected-page samples")
	}
	if &pages[0].images[0].RGB[0] != &pages[1].images[0].RGB[0] {
		t.Fatal("selected pages lost canonical sample sharing after index release")
	}
}

func TestOrderedPDFPagesForSelectionRejectsMissingSparseCapture(t *testing.T) {
	selection, err := parsePageSelection("2,4")
	if err != nil {
		t.Fatalf("parse page selection: %v", err)
	}
	captured := map[int]pdfVectorPage{
		1: {content: []byte("page-two")},
	}
	pages, err := orderedPDFPagesForSelection(captured, selection, 4)
	if !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("ordering sparse selected pages error = %v; want ErrInvalidOptions", err)
	}
	if pages != nil {
		t.Fatalf("ordering incomplete selection returned %d pages; want nil", len(pages))
	}
}
