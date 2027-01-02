package filters

import (
	"bytes"
	"compress/zlib"
	"encoding/ascii85"
	"io"
	"testing"
)

func TestASCII85ThenFlateReadersPreservePostScriptTail(t *testing.T) {
	plain := []byte("a streaming image payload")
	var compressed bytes.Buffer
	zw := zlib.NewWriter(&compressed)
	if _, err := zw.Write(plain); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	encoded := make([]byte, ascii85.MaxEncodedLen(compressed.Len()))
	n := ascii85.Encode(encoded, compressed.Bytes())
	input := append(append([]byte(nil), encoded[:n]...), []byte("~>/afterImage")...)
	source := bytes.NewBuffer(input)

	asciiReader, err := NewASCII85Reader(source)
	if err != nil {
		t.Fatal(err)
	}
	flateReader, err := NewFlateReader(asciiReader)
	if err != nil {
		t.Fatalf("NewFlateReader: %v", err)
	}
	got, err := io.ReadAll(flateReader)
	if err != nil {
		t.Fatalf("ReadAll FlateDecode: %v", err)
	}
	if err := flateReader.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if !bytes.Equal(got, plain) {
		t.Fatalf("decoded = %q, want %q", got, plain)
	}
	if remaining := source.String(); remaining != "/afterImage" {
		t.Fatalf("source remainder = %q, want %q", remaining, "/afterImage")
	}
}

func TestFlateReaderRejectsNilSource(t *testing.T) {
	if _, err := NewFlateReader(nil); err == nil {
		t.Fatal("NewFlateReader(nil) succeeded")
	}
}


func TestFlateReaderDefersSourceReadUntilFirstRead(t *testing.T) {
	plain := []byte("payload after later PostScript operators")
	var compressed bytes.Buffer
	zw := zlib.NewWriter(&compressed)
	if _, err := zw.Write(plain); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	source := bytes.NewBufferString("cairo_image\n")
	reader, err := NewFlateReader(source)
	if err != nil {
		t.Fatalf("NewFlateReader: %v", err)
	}
	if got := source.String(); got != "cairo_image\n" {
		t.Fatalf("constructor consumed source bytes: %q", got)
	}
	// The interpreter executes cairo_image before the image DataSource reads.
	source.Reset()
	if _, err := source.Write(compressed.Bytes()); err != nil {
		t.Fatalf("write deferred payload: %v", err)
	}
	got, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if !bytes.Equal(got, plain) {
		t.Fatalf("decoded = %q, want %q", got, plain)
	}
	if err := reader.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
}
