package render

import (
	"bytes"
	"fmt"
	"testing"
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

func TestParsePDFReferenceIntegerToken(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	overflow := fmt.Sprintf("%d0", maxInt)
	underflow := fmt.Sprintf("%d0", minInt)
	tests := []struct {
		name string
		token []byte
		want int
		ok bool
	}{
		{name: "zero", token: []byte("0"), want: 0, ok: true},
		{name: "positive", token: []byte("123"), want: 123, ok: true},
		{name: "explicit positive sign", token: []byte("+42"), want: 42, ok: true},
		{name: "negative", token: []byte("-7"), want: -7, ok: true},
		{name: "maximum integer", token: []byte(fmt.Sprint(maxInt)), want: maxInt, ok: true},
		{name: "minimum integer", token: []byte(fmt.Sprint(minInt)), want: minInt, ok: true},
		{name: "empty", token: nil, ok: false},
		{name: "sign only", token: []byte("+"), ok: false},
		{name: "non decimal", token: []byte("1x"), ok: false},
		{name: "whitespace", token: []byte(" 1"), ok: false},
		{name: "overflow", token: []byte(overflow), ok: false},
		{name: "underflow", token: []byte(underflow), ok: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := parsePDFReferenceIntegerToken(test.token)
			if got != test.want || ok != test.ok {
				t.Fatalf("parsePDFReferenceIntegerToken(%q) = (%d, %t), want (%d, %t)", test.token, got, ok, test.want, test.ok)
			}
		})
	}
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

func TestValidatePDFObjectReferencesWithExtentsRejectsMalformedIndexes(t *testing.T) {
	output := []byte("1 0 obj\\n<< /Next 2 0 R >>\\nendobj\\n2 0 obj\\n<< /Next 3 0 R >>\\nendobj\\n3 0 obj\\n<<>>\\nendobj\\n")
	offsets := []int{
		0,
		bytes.Index(output, []byte("1 0 obj\\n")),
		bytes.Index(output, []byte("2 0 obj\\n")),
		bytes.Index(output, []byte("3 0 obj\\n")),
	}
	valid, err := pdfObjectReferenceExtents(offsets, len(output))
	if err != nil {
		t.Fatalf("pdfObjectReferenceExtents returned error: %v", err)
	}
	if err := validatePDFObjectReferencesWithExtents(output, offsets, len(output), valid); err != nil {
		t.Fatalf("valid zero-based reference extents rejected: %v", err)
	}

	tests := []struct {
		name string
		edit func([]pdfObjectExtent) []pdfObjectExtent
	}{
		{name: "negative offset", edit: func(objects []pdfObjectExtent) []pdfObjectExtent {
			objects[0].offset = -1
			return objects
		}},
		{name: "offset at xref", edit: func(objects []pdfObjectExtent) []pdfObjectExtent {
			objects[0].offset = len(output)
			return objects
		}},
		{name: "unsorted extents", edit: func(objects []pdfObjectExtent) []pdfObjectExtent {
			objects[0], objects[1] = objects[1], objects[0]
			return objects
		}},
		{name: "offset does not match xref table", edit: func(objects []pdfObjectExtent) []pdfObjectExtent {
			objects[1].offset++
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
			if err := validatePDFObjectReferencesWithExtents(output, offsets, len(output), objects); err == nil {
				t.Fatal("validatePDFObjectReferencesWithExtents succeeded with malformed extents, want error")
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
