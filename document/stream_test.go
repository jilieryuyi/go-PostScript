package document

import (
	"io"
	"testing"

	"github.com/jilieryuyi/go-PostScript/object"
	"github.com/jilieryuyi/go-PostScript/vm"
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


// TestProgramStreamExecuteAllPreservesInterpreterState verifies that each
// top-level object executes before parsing resumes and dictionary state is
// retained by the same interpreter.
func TestProgramStreamExecuteAllPreservesInterpreterState(t *testing.T) {
	stream := NewProgramStream([]byte("/persist 41 def persist 1 add"))
	context, err := vm.NewExecutionContext(32, 16, 256)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := vm.NewInterpreter(context, vm.NewStandardOperatorRegistry(), 256)
	if err != nil {
		t.Fatal(err)
	}
	if err := stream.ExecuteAll(interpreter); err != nil {
		t.Fatalf("ExecuteAll: %v", err)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand stack length = %d, want 1", got)
	}
	got, err := context.OperandStack.At(0)
	if err != nil || got.Kind != object.IntegerKind || got.Value != int64(42) {
		t.Fatalf("final operand = %#v, %v; want integer 42", got, err)
	}
	if context.CurrentFile != nil {
		t.Fatal("ExecuteAll did not restore the previous currentfile binding")
	}
}

// TestProgramStreamExecuteAllBindsCurrentFile verifies the VM sees the exact
// source-backed file object while executing a streamed currentfile operator.
func TestProgramStreamExecuteAllBindsCurrentFile(t *testing.T) {
	stream := NewProgramStream([]byte("currentfile"))
	context, err := vm.NewExecutionContext(8, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := vm.NewInterpreter(context, vm.NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}
	if err := stream.ExecuteAll(interpreter); err != nil {
		t.Fatalf("ExecuteAll: %v", err)
	}
	got, err := context.OperandStack.At(0)
	if err != nil || got.Kind != object.FileKind {
		t.Fatalf("currentfile operand = %#v, %v; want file", got, err)
	}
	if context.CurrentFile != nil {
		t.Fatal("ExecuteAll did not restore currentfile after stream execution")
	}
}

func TestNilProgramStreamExecuteAllReturnsError(t *testing.T) {
	var stream *ProgramStream
	if err := stream.ExecuteAll(nil); err == nil {
		t.Fatal("nil stream ExecuteAll succeeded")
	}
}
