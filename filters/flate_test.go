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
