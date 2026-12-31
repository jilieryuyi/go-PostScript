package filters

import (
	"bytes"
	"encoding/ascii85"
	"io"
	"testing"
)

func TestASCII85ReaderStopsAtTerminatorWithoutConsumingFollowingTokens(t *testing.T) {
	plain := []byte("compressed image bytes")
	encoded := make([]byte, ascii85.MaxEncodedLen(len(plain)))
	n := ascii85.Encode(encoded, plain)
	input := append(append([]byte(nil), encoded[:n]...), []byte("~>/NextPSObject")...)
	source := bytes.NewBuffer(input)

	reader, err := NewASCII85Reader(source)
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if !bytes.Equal(got, plain) {
		t.Fatalf("decoded = %q, want %q", got, plain)
	}
	if remaining := source.String(); remaining != "/NextPSObject" {
		t.Fatalf("source remainder = %q, want %q", remaining, "/NextPSObject")
	}
}

func TestASCII85ReaderRejectsMalformedTerminator(t *testing.T) {
	reader, err := NewASCII85Reader(bytes.NewBufferString("!!!!~x"))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.ReadAll(reader); err == nil {
		t.Fatal("ReadAll succeeded without a valid ASCII85 terminator")
	}
}

func TestASCII85ReaderRejectsNilSource(t *testing.T) {
	if _, err := NewASCII85Reader(nil); err == nil {
		t.Fatal("NewASCII85Reader(nil) succeeded")
	}
}
