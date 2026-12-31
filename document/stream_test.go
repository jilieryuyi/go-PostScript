package document

import (
	"io"
	"testing"
)

func TestProgramStreamAllowsRuntimeRawReadBetweenObjects(t *testing.T) {
	stream := NewProgramStream([]byte("/before RAW /after"))

	first, ok, err := stream.NextProgram()
	if err != nil {
		t.Fatalf("NextProgram first: %v", err)
	}
	if !ok || len(first.Objects) != 1 || first.Objects[0].Kind.String() != "literal-name" {
		t.Fatalf("first program = %#v, ok = %v", first, ok)
	}

	raw := make([]byte, len(" RAW "))
	n, err := stream.Source().Read(raw)
	if err != nil && err != io.EOF {
		t.Fatalf("Source.Read: %v", err)
	}
	if n != len(raw) || string(raw) != " RAW " {
		t.Fatalf("raw read = %q (%d bytes), want %q", raw[:n], n, " RAW ")
	}

	second, ok, err := stream.NextProgram()
	if err != nil {
		t.Fatalf("NextProgram second: %v", err)
	}
	if !ok || len(second.Objects) != 1 || second.Objects[0].Kind.String() != "literal-name" {
		t.Fatalf("second program = %#v, ok = %v", second, ok)
	}
	if got := second.Objects[0].Value; got != "after" {
		t.Fatalf("second object value = %#v, want after", got)
	}

	if _, ok, err := stream.NextProgram(); err != nil || ok {
		t.Fatalf("NextProgram at EOF = (%v, %v), want (false, nil)", ok, err)
	}
}

func TestProgramStreamStopsAfterParseError(t *testing.T) {
	stream := NewProgramStream([]byte("/before <GG> /after"))
	if _, ok, err := stream.NextProgram(); err != nil || !ok {
		t.Fatalf("first NextProgram = (%v, %v), want (true, nil)", ok, err)
	}
	if _, ok, err := stream.NextProgram(); err == nil || ok {
		t.Fatalf("malformed NextProgram = (%v, %v), want (false, error)", ok, err)
	}
	if _, ok, err := stream.NextProgram(); err != nil || ok {
		t.Fatalf("NextProgram after error = (%v, %v), want (false, nil)", ok, err)
	}
}

func TestNilProgramStreamNextProgramReturnsError(t *testing.T) {
	var stream *ProgramStream
	if program, ok, err := stream.NextProgram(); err == nil || ok || program != nil {
		t.Fatalf("nil stream result = (%#v, %v, %v), want (nil, false, error)", program, ok, err)
	}
}
