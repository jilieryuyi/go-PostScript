package vm

import (
	"bytes"
	"testing"

	"github.com/jilieryuyi/go-PostScript/object"
	"github.com/jilieryuyi/go-PostScript/parser"
)

func TestCurrentFileOperatorReadsFromActiveExecutionStream(t *testing.T) {
	input := bytes.NewBufferString("Z")
	file, err := object.NewFile(input, nil, nil, object.FileReadOnly)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(8, 8, 128)
	if err != nil {
		t.Fatal(err)
	}
	context.CurrentFile = file
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil {
		t.Fatal(err)
	}
	syntax, err := parser.ParseSource([]byte("currentfile read"))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(syntax)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute currentfile read: %v", err)
	}
	if got, err := context.OperandStack.At(0); err != nil || got.Kind != object.IntegerKind || got.Value != int64('Z') {
		t.Fatalf("read byte = %#v, %v; want integer %d", got, err, 'Z')
	}
	if got, err := context.OperandStack.At(1); err != nil || got.Kind != object.BooleanKind || got.Value != true {
		t.Fatalf("read status = %#v, %v; want true", got, err)
	}
}

func TestCurrentFileOperatorRequiresActiveReadableStream(t *testing.T) {
	context, err := NewExecutionContext(4, 4, 32)
	if err != nil {
		t.Fatal(err)
	}
	if err := operatorCurrentFile(context); err == nil {
		t.Fatal("currentfile without an active stream succeeded")
	}
}
