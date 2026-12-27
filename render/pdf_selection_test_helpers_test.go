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
