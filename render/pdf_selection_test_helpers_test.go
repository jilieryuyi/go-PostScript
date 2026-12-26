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
