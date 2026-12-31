package vm

import (
	"testing"

	"github.com/jilieryuyi/go-PostScript/object"
	"github.com/jilieryuyi/go-PostScript/parser"
)

func TestInterpreterExecutesDictionaryLiteralValues(t *testing.T) {
	parsed, err := parser.ParseSource([]byte("<< /answer 40 2 add /label (ready) >> /answer get"))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(32, 16, 256)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 128)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute dictionary literal and lookup: %v", err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("operand stack length = %d; want 1", context.OperandStack.Len())
	}
	got, err := context.OperandStack.Peek(0)
	if err != nil || got.Kind != object.IntegerKind || got.Value != int64(42) {
		t.Fatalf("dictionary lookup = %#v, %v; want integer 42", got, err)
	}
}
