package vm

import (
	"testing"

	"github.com/jilieryuyi/go-PostScript/object"
	"github.com/jilieryuyi/go-PostScript/parser"
)

func TestInterpreterEvaluatesArrayLiteralElements(t *testing.T) {
	parsed, err := parser.ParseSource([]byte("/w1 { 2 3 add } def [ w1 4 ] 0 get"))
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
		t.Fatalf("execute procedure-valued array literal: %v", err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("operand stack length = %d; want 1", context.OperandStack.Len())
	}
	got, err := context.OperandStack.Peek(0)
	if err != nil || got.Kind != object.IntegerKind || got.Value != int64(5) {
		t.Fatalf("array literal element = %#v, %v; want integer 5", got, err)
	}
}

func TestInterpreterBuildsNestedAndEmptyArrayLiterals(t *testing.T) {
	parsed, err := parser.ParseSource([]byte("[ 1 [ 2 3 add ] 4 ] [ ]"))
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
		t.Fatalf("execute nested and empty array literals: %v", err)
	}
	if context.OperandStack.Len() != 2 {
		t.Fatalf("operand stack length = %d; want 2", context.OperandStack.Len())
	}
	empty, err := context.OperandStack.Peek(0)
	if err != nil || empty.Kind != object.ArrayKind {
		t.Fatalf("empty array = %#v, %v", empty, err)
	}
	emptyArray, ok := empty.Value.(*object.Array)
	if !ok || emptyArray == nil || emptyArray.Len() != 0 {
		t.Fatalf("empty array payload = %#v; want zero-length runtime array", empty.Value)
	}
	outer, err := context.OperandStack.Peek(1)
	if err != nil || outer.Kind != object.ArrayKind {
		t.Fatalf("outer array = %#v, %v", outer, err)
	}
	outerArray, ok := outer.Value.(*object.Array)
	if !ok || outerArray == nil || outerArray.Len() != 3 {
		t.Fatalf("outer array payload = %#v; want length 3", outer.Value)
	}
	nested, err := outerArray.Get(1)
	if err != nil || nested.Kind != object.ArrayKind {
		t.Fatalf("nested array = %#v, %v", nested, err)
	}
	nestedArray, ok := nested.Value.(*object.Array)
	if !ok || nestedArray == nil || nestedArray.Len() != 1 {
		t.Fatalf("nested array payload = %#v; want length 1", nested.Value)
	}
	result, err := nestedArray.Get(0)
	if err != nil || result.Kind != object.IntegerKind || result.Value != int64(5) {
		t.Fatalf("nested evaluated result = %#v, %v; want integer 5", result, err)
	}
}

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
