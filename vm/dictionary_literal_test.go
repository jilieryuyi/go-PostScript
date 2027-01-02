package vm

import (
	"errors"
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


func TestInterpreterArrayLiteralPreservesStackPrefixAndProcedureValues(t *testing.T) {
	parsed, err := parser.ParseSource([]byte("41 [ { 99 } ] 1 2 add"))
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
		t.Fatalf("execute array literal with existing operands: %v", err)
	}
	if context.OperandStack.Len() != 3 {
		t.Fatalf("operand stack length = %d; want 3", context.OperandStack.Len())
	}
	top, err := context.OperandStack.Peek(0)
	if err != nil || top.Kind != object.IntegerKind || top.Value != int64(3) {
		t.Fatalf("top operand = %#v, %v; want integer 3", top, err)
	}
	arrayObject, err := context.OperandStack.Peek(1)
	if err != nil || arrayObject.Kind != object.ArrayKind {
		t.Fatalf("array operand = %#v, %v", arrayObject, err)
	}
	array, ok := arrayObject.Value.(*object.Array)
	if !ok || array == nil || array.Len() != 1 {
		t.Fatalf("array payload = %#v; want one-element runtime array", arrayObject.Value)
	}
	procedure, err := array.Get(0)
	if err != nil || procedure.Kind != object.ProcedureKind {
		t.Fatalf("array procedure element = %#v, %v; want procedure object", procedure, err)
	}
	if len(procedure.Children) != 1 || procedure.Children[0].Kind != object.IntegerKind || procedure.Children[0].Value != int64(99) {
		t.Fatalf("procedure contents = %#v; want unevaluated integer 99 body", procedure.Children)
	}
	prefix, err := context.OperandStack.Peek(2)
	if err != nil || prefix.Kind != object.IntegerKind || prefix.Value != int64(41) {
		t.Fatalf("pre-existing operand = %#v, %v; want integer 41", prefix, err)
	}
}


func TestInterpreterArrayLiteralUsesOperandMarkBoundary(t *testing.T) {
	parsed, err := parser.ParseSource([]byte("41 [ pop ]"))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(16, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}
	err = interpreter.Execute(program)
	if !errors.Is(err, ErrUnmatchedMark) {
		t.Fatalf("execute array literal after consuming its mark: %v; want ErrUnmatchedMark", err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("operand stack length = %d; want preserved prefix length 1", context.OperandStack.Len())
	}
	prefix, err := context.OperandStack.Peek(0)
	if err != nil || prefix.Kind != object.IntegerKind || prefix.Value != int64(41) {
		t.Fatalf("pre-existing operand = %#v, %v; want integer 41", prefix, err)
	}
}


func TestInterpreterArrayLiteralCountToMarkSeesBoundary(t *testing.T) {
	parsed, err := parser.ParseSource([]byte("41 [ 1 2 counttomark ]"))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(16, 8, 64)
	if err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil { t.Fatal(err) }
	if err := interpreter.Execute(program); err != nil { t.Fatalf("execute array literal with counttomark: %v", err) }
	if context.OperandStack.Len() != 2 { t.Fatalf("operand stack length = %d; want array and preserved prefix", context.OperandStack.Len()) }
	arrayObject, err := context.OperandStack.Peek(0)
	if err != nil || arrayObject.Kind != object.ArrayKind { t.Fatalf("array operand = %#v, %v", arrayObject, err) }
	array, ok := arrayObject.Value.(*object.Array)
	if !ok || array == nil || array.Len() != 3 { t.Fatalf("array payload = %#v; want three elements", arrayObject.Value) }
	for index, want := range []int64{1, 2, 2} {
		got, err := array.Get(index)
		if err != nil || got.Kind != object.IntegerKind || got.Value != want { t.Fatalf("array element %d = %#v, %v; want integer %d", index, got, err, want) }
	}
	prefix, err := context.OperandStack.Peek(1)
	if err != nil || prefix.Kind != object.IntegerKind || prefix.Value != int64(41) { t.Fatalf("pre-existing operand = %#v, %v; want integer 41", prefix, err) }
}

func TestInterpreterArrayLiteralClearToMarkInvalidatesBoundary(t *testing.T) {
	parsed, err := parser.ParseSource([]byte("41 [ 1 cleartomark ]"))
	if err != nil { t.Fatal(err) }
	program, err := object.Convert(parsed)
	if err != nil { t.Fatal(err) }
	context, err := NewExecutionContext(16, 8, 64)
	if err != nil { t.Fatal(err) }
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil { t.Fatal(err) }
	err = interpreter.Execute(program)
	if !errors.Is(err, ErrUnmatchedMark) { t.Fatalf("execute array literal after cleartomark: %v; want ErrUnmatchedMark", err) }
	if context.OperandStack.Len() != 1 { t.Fatalf("operand stack length = %d; want preserved prefix length 1", context.OperandStack.Len()) }
	prefix, err := context.OperandStack.Peek(0)
	if err != nil || prefix.Kind != object.IntegerKind || prefix.Value != int64(41) { t.Fatalf("pre-existing operand = %#v, %v; want integer 41", prefix, err) }
}

 
func TestInterpreterNestedArrayLiteralMarkBoundariesAreIsolated(t *testing.T) {
	parsed, err := parser.ParseSource([]byte("41 [ 1 [ 2 counttomark ] counttomark ]"))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(16, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute nested array literals with counttomark: %v", err)
	}
	if context.OperandStack.Len() != 2 {
		t.Fatalf("operand stack length = %d; want array and preserved prefix", context.OperandStack.Len())
	}
	outerObject, err := context.OperandStack.Peek(0)
	if err != nil || outerObject.Kind != object.ArrayKind {
		t.Fatalf("outer array = %#v, %v", outerObject, err)
	}
	outer, ok := outerObject.Value.(*object.Array)
	if !ok || outer == nil || outer.Len() != 3 {
		t.Fatalf("outer array payload = %#v; want three elements", outerObject.Value)
	}
	firstOuter, err := outer.Get(0)
	if err != nil || firstOuter.Kind != object.IntegerKind || firstOuter.Value != int64(1) {
		t.Fatalf("first outer array element = %#v, %v; want integer 1", firstOuter, err)
	}
	lastOuter, err := outer.Get(2)
	if err != nil || lastOuter.Kind != object.IntegerKind || lastOuter.Value != int64(2) {
		t.Fatalf("last outer array element = %#v, %v; want integer 2", lastOuter, err)
	}
	nestedObject, err := outer.Get(1)
	if err != nil || nestedObject.Kind != object.ArrayKind {
		t.Fatalf("nested array = %#v, %v", nestedObject, err)
	}
	nested, ok := nestedObject.Value.(*object.Array)
	if !ok || nested == nil || nested.Len() != 2 {
		t.Fatalf("nested array payload = %#v; want two elements", nestedObject.Value)
	}
	for index, want := range []int64{2, 1} {
		got, err := nested.Get(index)
		if err != nil || got.Kind != object.IntegerKind || got.Value != want {
			t.Fatalf("nested array element %d = %#v, %v; want integer %d", index, got, err, want)
		}
	}
	prefix, err := context.OperandStack.Peek(1)
	if err != nil || prefix.Kind != object.IntegerKind || prefix.Value != int64(41) {
		t.Fatalf("pre-existing operand = %#v, %v; want integer 41", prefix, err)
	}
}

func TestInterpreterArrayLiteralMarkPushOverflowPreservesOperands(t *testing.T) {
	parsed, err := parser.ParseSource([]byte("41 [ 1 ]"))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(1, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}
	err = interpreter.Execute(program)
	if !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("execute array literal without room for its mark: %v; want ErrStackOverflow", err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("operand stack length = %d; want preserved prefix length 1", context.OperandStack.Len())
	}
	prefix, err := context.OperandStack.Peek(0)
	if err != nil || prefix.Kind != object.IntegerKind || prefix.Value != int64(41) {
		t.Fatalf("pre-existing operand = %#v, %v; want integer 41", prefix, err)
	}
}

func TestInterpreterArrayLiteralReplacesMarkAtOperandStackLimit(t *testing.T) {
	parsed, err := parser.ParseSource([]byte("41 [ 1 ]"))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	// The prefix, array mark, and one evaluated element exactly fill the stack.
	// Closing the literal must replace the mark and element with one array.
	context, err := NewExecutionContext(3, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("close array literal at operand stack limit: %v", err)
	}
	if context.OperandStack.Len() != 2 {
		t.Fatalf("operand stack length = %d; want array and preserved prefix", context.OperandStack.Len())
	}
	arrayObject, err := context.OperandStack.Peek(0)
	if err != nil || arrayObject.Kind != object.ArrayKind {
		t.Fatalf("array operand = %#v, %v", arrayObject, err)
	}
	array, ok := arrayObject.Value.(*object.Array)
	if !ok || array == nil || array.Len() != 1 {
		t.Fatalf("array payload = %#v; want one-element runtime array", arrayObject.Value)
	}
	element, err := array.Get(0)
	if err != nil || element.Kind != object.IntegerKind || element.Value != int64(1) {
		t.Fatalf("array element = %#v, %v; want integer 1", element, err)
	}
	prefix, err := context.OperandStack.Peek(1)
	if err != nil || prefix.Kind != object.IntegerKind || prefix.Value != int64(41) {
		t.Fatalf("pre-existing operand = %#v, %v; want integer 41", prefix, err)
	}
}

func TestInterpreterArrayLiteralRetainsExplicitInnerMark(t *testing.T) {
	parsed, err := parser.ParseSource([]byte("41 [ 1 mark 2 counttomark ]"))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(8, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute array literal containing an explicit inner mark: %v", err)
	}
	if context.OperandStack.Len() != 2 {
		t.Fatalf("operand stack length = %d; want array and preserved prefix", context.OperandStack.Len())
	}
	arrayObject, err := context.OperandStack.Peek(0)
	if err != nil || arrayObject.Kind != object.ArrayKind {
		t.Fatalf("array operand = %#v, %v", arrayObject, err)
	}
	array, ok := arrayObject.Value.(*object.Array)
	if !ok || array == nil || array.Len() != 4 {
		t.Fatalf("array payload = %#v; want four elements", arrayObject.Value)
	}
	first, err := array.Get(0)
	if err != nil || first.Kind != object.IntegerKind || first.Value != int64(1) {
		t.Fatalf("first array element = %#v, %v; want integer 1", first, err)
	}
	innerMark, err := array.Get(1)
	if err != nil || innerMark.Kind != object.MarkKind {
		t.Fatalf("explicit inner mark = %#v, %v; want mark object", innerMark, err)
	}
	tail, err := array.Get(2)
	if err != nil || tail.Kind != object.IntegerKind || tail.Value != int64(2) {
		t.Fatalf("third array element = %#v, %v; want integer 2", tail, err)
	}
	count, err := array.Get(3)
	if err != nil || count.Kind != object.IntegerKind || count.Value != int64(1) {
		t.Fatalf("counttomark result = %#v, %v; want integer 1 from the explicit inner mark", count, err)
	}
	prefix, err := context.OperandStack.Peek(1)
	if err != nil || prefix.Kind != object.IntegerKind || prefix.Value != int64(41) {
		t.Fatalf("pre-existing operand = %#v, %v; want integer 41", prefix, err)
	}
}

func TestInterpreterArrayLiteralCleartomarkTargetsExplicitInnerMark(t *testing.T) {
	parsed, err := parser.ParseSource([]byte("41 [ 1 mark 2 cleartomark 7 ]"))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(8, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute array literal with cleartomark targeting an explicit inner mark: %v", err)
	}
	if context.OperandStack.Len() != 2 {
		t.Fatalf("operand stack length = %d; want array and preserved prefix", context.OperandStack.Len())
	}
	arrayObject, err := context.OperandStack.Peek(0)
	if err != nil || arrayObject.Kind != object.ArrayKind {
		t.Fatalf("array operand = %#v, %v", arrayObject, err)
	}
	array, ok := arrayObject.Value.(*object.Array)
	if !ok || array == nil || array.Len() != 2 {
		t.Fatalf("array payload = %#v; want two elements after clearing inner mark", arrayObject.Value)
	}
	for index, want := range []int64{1, 7} {
		got, err := array.Get(index)
		if err != nil || got.Kind != object.IntegerKind || got.Value != want {
			t.Fatalf("array element %d = %#v, %v; want integer %d", index, got, err, want)
		}
	}
	prefix, err := context.OperandStack.Peek(1)
	if err != nil || prefix.Kind != object.IntegerKind || prefix.Value != int64(41) {
		t.Fatalf("pre-existing operand = %#v, %v; want integer 41", prefix, err)
	}
}

func TestInterpreterNestedArrayCleartomarkPreservesOuterBoundary(t *testing.T) {
	parsed, err := parser.ParseSource([]byte("41 [ 1 [ 2 mark 3 cleartomark 4 ] 5 counttomark ]"))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(16, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute nested arrays with inner cleartomark and outer counttomark: %v", err)
	}
	if context.OperandStack.Len() != 2 {
		t.Fatalf("operand stack length = %d; want array and preserved prefix", context.OperandStack.Len())
	}
	outerObject, err := context.OperandStack.Peek(0)
	if err != nil || outerObject.Kind != object.ArrayKind {
		t.Fatalf("outer array = %#v, %v", outerObject, err)
	}
	outer, ok := outerObject.Value.(*object.Array)
	if !ok || outer == nil || outer.Len() != 4 {
		t.Fatalf("outer array payload = %#v; want four elements", outerObject.Value)
	}
	for index, want := range []int64{1, 5, 3} {
		arrayIndex := []int{0, 2, 3}[index]
		got, err := outer.Get(arrayIndex)
		if err != nil || got.Kind != object.IntegerKind || got.Value != want {
			t.Fatalf("outer array element %d = %#v, %v; want integer %d", arrayIndex, got, err, want)
		}
	}
	innerObject, err := outer.Get(1)
	if err != nil || innerObject.Kind != object.ArrayKind {
		t.Fatalf("inner array = %#v, %v", innerObject, err)
	}
	inner, ok := innerObject.Value.(*object.Array)
	if !ok || inner == nil || inner.Len() != 2 {
		t.Fatalf("inner array payload = %#v; want two elements", innerObject.Value)
	}
	for index, want := range []int64{2, 4} {
		got, err := inner.Get(index)
		if err != nil || got.Kind != object.IntegerKind || got.Value != want {
			t.Fatalf("inner array element %d = %#v, %v; want integer %d", index, got, err, want)
		}
	}
	prefix, err := context.OperandStack.Peek(1)
	if err != nil || prefix.Kind != object.IntegerKind || prefix.Value != int64(41) {
		t.Fatalf("pre-existing operand = %#v, %v; want integer 41", prefix, err)
	}
}

func TestInterpreterNestedArrayCleartomarkCannotConsumeOuterBoundary(t *testing.T) {
	parsed, err := parser.ParseSource([]byte("41 [ 1 [ 2 cleartomark ] 3 ]"))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(8, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}
	err = interpreter.Execute(program)
	if !errors.Is(err, ErrUnmatchedMark) {
		t.Fatalf("execute nested array after clearing its own delimiter: %v; want ErrUnmatchedMark", err)
	}
	if context.OperandStack.Len() != 3 {
		t.Fatalf("operand stack length = %d; want prefix, outer mark, and preceding value", context.OperandStack.Len())
	}
	last, err := context.OperandStack.Peek(0)
	if err != nil || last.Kind != object.IntegerKind || last.Value != int64(1) {
		t.Fatalf("operand above outer boundary = %#v, %v; want integer 1", last, err)
	}
	outerMark, err := context.OperandStack.Peek(1)
	if err != nil || outerMark.Kind != object.MarkKind {
		t.Fatalf("outer array boundary = %#v, %v; want preserved mark", outerMark, err)
	}
	prefix, err := context.OperandStack.Peek(2)
	if err != nil || prefix.Kind != object.IntegerKind || prefix.Value != int64(41) {
		t.Fatalf("pre-existing operand = %#v, %v; want integer 41", prefix, err)
	}
}

func TestInterpreterArrayLiteralPopCannotConsumeItsDelimiter(t *testing.T) {
	parsed, err := parser.ParseSource([]byte("41 [ pop ]"))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(8, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}
	err = interpreter.Execute(program)
	if !errors.Is(err, ErrUnmatchedMark) {
		t.Fatalf("execute array after pop consumes its delimiter: %v; want ErrUnmatchedMark", err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("operand stack length = %d; want only the pre-existing operand", context.OperandStack.Len())
	}
	prefix, err := context.OperandStack.Peek(0)
	if err != nil || prefix.Kind != object.IntegerKind || prefix.Value != int64(41) {
		t.Fatalf("pre-existing operand = %#v, %v; want integer 41", prefix, err)
	}
}

func TestInterpreterArrayLiteralPopRemovesElementNotDelimiter(t *testing.T) {
	parsed, err := parser.ParseSource([]byte("41 [ 1 pop ]"))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(8, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute array after pop removes its element: %v", err)
	}
	if context.OperandStack.Len() != 2 {
		t.Fatalf("operand stack length = %d; want empty array and prefix", context.OperandStack.Len())
	}
	arrayObject, err := context.OperandStack.Peek(0)
	if err != nil || arrayObject.Kind != object.ArrayKind {
		t.Fatalf("array result = %#v, %v", arrayObject, err)
	}
	array, ok := arrayObject.Value.(*object.Array)
	if !ok || array == nil || array.Len() != 0 {
		t.Fatalf("array payload = %#v; want empty runtime array", arrayObject.Value)
	}
	prefix, err := context.OperandStack.Peek(1)
	if err != nil || prefix.Kind != object.IntegerKind || prefix.Value != int64(41) {
		t.Fatalf("pre-existing operand = %#v, %v; want integer 41", prefix, err)
	}
}

func TestInterpreterArrayLiteralRollCannotMoveDelimiterSilently(t *testing.T) {
	parsed, err := parser.ParseSource([]byte("41 [ 1 2 3 4 5 1 roll ]"))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(12, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}
	err = interpreter.Execute(program)
	if !errors.Is(err, ErrUnmatchedMark) {
		t.Fatalf("execute array after roll moves its delimiter: %v; want ErrUnmatchedMark", err)
	}
	// Rolling five entries includes the array delimiter. Array completion
	// must detect that it no longer occupies its original boundary slot.
	if context.OperandStack.Len() != 6 {
		t.Fatalf("operand stack length = %d; want rolled delimiter and five values", context.OperandStack.Len())
	}
	for index, want := range []int64{3, 2, 1} {
		got, err := context.OperandStack.Peek(index)
		if err != nil || got.Kind != object.IntegerKind || got.Value != want {
			t.Fatalf("rolled operand at depth %d = %#v, %v; want integer %d", index, got, err, want)
		}
	}
	movedMark, err := context.OperandStack.Peek(3)
	if err != nil || movedMark.Kind != object.MarkKind {
		t.Fatalf("moved array delimiter = %#v, %v; want mark", movedMark, err)
	}
	for index, want := range []int64{4, 41} {
		got, err := context.OperandStack.Peek(4 + index)
		if err != nil || got.Kind != object.IntegerKind || got.Value != want {
			t.Fatalf("preserved operand at depth %d = %#v, %v; want integer %d", 4+index, got, err, want)
		}
	}
}

func TestInterpreterArrayLiteralIndexCanCopyDelimiterAsValue(t *testing.T) {
	parsed, err := parser.ParseSource([]byte("41 [ 1 2 2 index ]"))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(8, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute array literal after index copies its delimiter: %v", err)
	}
	if context.OperandStack.Len() != 2 {
		t.Fatalf("operand stack length = %d; want array and preserved prefix", context.OperandStack.Len())
	}
	arrayObject, err := context.OperandStack.Peek(0)
	if err != nil || arrayObject.Kind != object.ArrayKind {
		t.Fatalf("array result = %#v, %v", arrayObject, err)
	}
	array, ok := arrayObject.Value.(*object.Array)
	if !ok || array == nil || array.Len() != 3 {
		t.Fatalf("array payload = %#v; want three elements", arrayObject.Value)
	}
	for index, want := range []int64{1, 2} {
		got, err := array.Get(index)
		if err != nil || got.Kind != object.IntegerKind || got.Value != want {
			t.Fatalf("array element %d = %#v, %v; want integer %d", index, got, err, want)
		}
	}
	copiedMark, err := array.Get(2)
	if err != nil || copiedMark.Kind != object.MarkKind {
		t.Fatalf("copied delimiter value = %#v, %v; want mark object retained as array element", copiedMark, err)
	}
	prefix, err := context.OperandStack.Peek(1)
	if err != nil || prefix.Kind != object.IntegerKind || prefix.Value != int64(41) {
		t.Fatalf("pre-existing operand = %#v, %v; want integer 41", prefix, err)
	}
}


func TestInterpreterArrayLiteralDupCanCopyDelimiterAsValue(t *testing.T) {
	parsed, err := parser.ParseSource([]byte("41 [ dup 1 ]"))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(8, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute array literal after dup copies its delimiter: %v", err)
	}
	if context.OperandStack.Len() != 2 {
		t.Fatalf("operand stack length = %d; want array and preserved prefix", context.OperandStack.Len())
	}
	arrayObject, err := context.OperandStack.Peek(0)
	if err != nil || arrayObject.Kind != object.ArrayKind {
		t.Fatalf("array result = %#v, %v", arrayObject, err)
	}
	array, ok := arrayObject.Value.(*object.Array)
	if !ok || array == nil || array.Len() != 2 {
		t.Fatalf("array payload = %#v; want two elements", arrayObject.Value)
	}
	copiedMark, err := array.Get(0)
	if err != nil || copiedMark.Kind != object.MarkKind {
		t.Fatalf("copied delimiter value = %#v, %v; want mark object retained as first array element", copiedMark, err)
	}
	second, err := array.Get(1)
	if err != nil || second.Kind != object.IntegerKind || second.Value != int64(1) {
		t.Fatalf("second array element = %#v, %v; want integer 1", second, err)
	}
	prefix, err := context.OperandStack.Peek(1)
	if err != nil || prefix.Kind != object.IntegerKind || prefix.Value != int64(41) {
		t.Fatalf("pre-existing operand = %#v, %v; want integer 41", prefix, err)
	}
}


func TestInterpreterArrayLiteralExchCannotMoveDelimiterSilently(t *testing.T) {
	parsed, err := parser.ParseSource([]byte("41 [ 1 exch ]"))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(8, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}
	err = interpreter.Execute(program)
	if !errors.Is(err, ErrUnmatchedMark) {
		t.Fatalf("execute array literal after exch moves its delimiter: %v; want ErrUnmatchedMark", err)
	}
	if context.OperandStack.Len() != 3 {
		t.Fatalf("operand stack length = %d; want displaced mark, integer, and prefix", context.OperandStack.Len())
	}
	top, err := context.OperandStack.Peek(0)
	if err != nil || top.Kind != object.MarkKind {
		t.Fatalf("top operand = %#v, %v; want displaced delimiter mark", top, err)
	}
	middle, err := context.OperandStack.Peek(1)
	if err != nil || middle.Kind != object.IntegerKind || middle.Value != int64(1) {
		t.Fatalf("middle operand = %#v, %v; want integer 1", middle, err)
	}
	prefix, err := context.OperandStack.Peek(2)
	if err != nil || prefix.Kind != object.IntegerKind || prefix.Value != int64(41) {
		t.Fatalf("pre-existing operand = %#v, %v; want integer 41", prefix, err)
	}
}


func TestInterpreterArrayLiteralNegativeRollCannotMoveDelimiterSilently(t *testing.T) {
	parsed, err := parser.ParseSource([]byte("41 [ 1 2 3 4 5 6 7 -1 roll ]"))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(12, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}
	err = interpreter.Execute(program)
	if !errors.Is(err, ErrUnmatchedMark) {
		t.Fatalf("execute array literal after negative roll moves its delimiter: %v; want ErrUnmatchedMark", err)
	}
	// A negative seven-element roll includes the original delimiter in
	// its rotation, moving it above the six integer values.
	if context.OperandStack.Len() != 8 {
		t.Fatalf("operand stack length = %d; want delimiter, six values, and prefix", context.OperandStack.Len())
	}
	movedMark, err := context.OperandStack.Peek(0)
	if err != nil || movedMark.Kind != object.MarkKind {
		t.Fatalf("moved array delimiter = %#v, %v; want mark at top", movedMark, err)
	}
	for depth, want := range []int64{6, 5, 4, 3, 2, 1} {
		got, err := context.OperandStack.Peek(depth + 1)
		if err != nil || got.Kind != object.IntegerKind || got.Value != want {
			t.Fatalf("rolled operand at depth %d = %#v, %v; want integer %d", depth+1, got, err, want)
		}
	}
	prefix, err := context.OperandStack.Peek(7)
	if err != nil || prefix.Kind != object.IntegerKind || prefix.Value != int64(41) {
		t.Fatalf("pre-existing operand = %#v, %v; want integer 41", prefix, err)
	}
}

func TestInterpreterArrayLiteralCopyCanCopyDelimiterAsValue(t *testing.T) {
	parsed, err := parser.ParseSource([]byte("41 [ 1 2 copy ]"))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(8, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute array literal after copy duplicates its delimiter: %v", err)
	}
	if context.OperandStack.Len() != 2 {
		t.Fatalf("operand stack length = %d; want array and preserved prefix", context.OperandStack.Len())
	}
	arrayObject, err := context.OperandStack.Peek(0)
	if err != nil || arrayObject.Kind != object.ArrayKind {
		t.Fatalf("array result = %#v, %v", arrayObject, err)
	}
	array, ok := arrayObject.Value.(*object.Array)
	if !ok || array == nil || array.Len() != 3 {
		t.Fatalf("array payload = %#v; want three elements", arrayObject.Value)
	}
	for index, want := range []int64{1} {
		got, err := array.Get(index)
		if err != nil || got.Kind != object.IntegerKind || got.Value != want {
			t.Fatalf("array element %d = %#v, %v; want integer %d", index, got, err, want)
		}
	}
	copiedMark, err := array.Get(1)
	if err != nil || copiedMark.Kind != object.MarkKind {
		t.Fatalf("copied delimiter value = %#v, %v; want mark object retained as array element", copiedMark, err)
	}
	last, err := array.Get(2)
	if err != nil || last.Kind != object.IntegerKind || last.Value != int64(1) {
		t.Fatalf("last array element = %#v, %v; want integer 1", last, err)
	}
	prefix, err := context.OperandStack.Peek(1)
	if err != nil || prefix.Kind != object.IntegerKind || prefix.Value != int64(41) {
		t.Fatalf("pre-existing operand = %#v, %v; want integer 41", prefix, err)
	}
}


func TestInterpreterArrayLiteralCopyZeroCountPreservesDelimiter(t *testing.T) {
	parsed, err := parser.ParseSource([]byte("41 [ 1 0 copy ]"))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(8, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute array literal after zero-count copy: %v", err)
	}
	if context.OperandStack.Len() != 2 {
		t.Fatalf("operand stack length = %d; want array and preserved prefix", context.OperandStack.Len())
	}
	arrayObject, err := context.OperandStack.Peek(0)
	if err != nil || arrayObject.Kind != object.ArrayKind {
		t.Fatalf("array result = %#v, %v", arrayObject, err)
	}
	array, ok := arrayObject.Value.(*object.Array)
	if !ok || array == nil || array.Len() != 1 {
		t.Fatalf("array payload = %#v; want the original single element", arrayObject.Value)
	}
	first, err := array.Get(0)
	if err != nil || first.Kind != object.IntegerKind || first.Value != int64(1) {
		t.Fatalf("array element = %#v, %v; want integer 1", first, err)
	}
	prefix, err := context.OperandStack.Peek(1)
	if err != nil || prefix.Kind != object.IntegerKind || prefix.Value != int64(41) {
		t.Fatalf("pre-existing operand = %#v, %v; want integer 41", prefix, err)
	}
}

func TestInterpreterArrayLiteralCopyRejectsInvalidCounts(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "negative count", source: "41 [ -1 copy ]"},
		{name: "count exceeds available operands", source: "41 [ 1 2 4 copy ]"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			parsed, err := parser.ParseSource([]byte(test.source))
			if err != nil {
				t.Fatal(err)
			}
			program, err := object.Convert(parsed)
			if err != nil {
				t.Fatal(err)
			}
			context, err := NewExecutionContext(8, 8, 64)
			if err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
			if err != nil {
				t.Fatal(err)
			}
			err = interpreter.Execute(program)
			if err == nil {
				t.Fatal("execute invalid integer-count copy: want rangecheck")
			}
			if got, ok := PostScriptErrorName(err); !ok || got != "rangecheck" {
				t.Fatalf("PostScriptErrorName(%v) = %q, %v; want rangecheck, true", err, got, ok)
			}
		})
	}
}

func TestInterpreterArrayLiteralCopyReportsStackOverflow(t *testing.T) {
	parsed, err := parser.ParseSource([]byte("41 [ 1 2 3 4 5 5 copy ]"))
	if err != nil {
		t.Fatal(err)
	}
	program, err := object.Convert(parsed)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(8, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}
	err = interpreter.Execute(program)
	if !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("execute integer-count copy at operand limit = %v; want ErrStackOverflow", err)
	}
	if got, ok := PostScriptErrorName(err); !ok || got != "stackoverflow" {
		t.Fatalf("PostScriptErrorName(%v) = %q, %v; want stackoverflow, true", err, got, ok)
	}
}

func TestIntegerCopyStackOverflowLeavesOperandStackUnchanged(t *testing.T) {
	context, err := NewExecutionContext(8, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	want := []object.Object{
		{Kind: object.IntegerKind, Value: int64(41)},
		{Kind: object.MarkKind},
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.IntegerKind, Value: int64(2)},
		{Kind: object.IntegerKind, Value: int64(3)},
		{Kind: object.IntegerKind, Value: int64(4)},
		{Kind: object.IntegerKind, Value: int64(5)},
		{Kind: object.IntegerKind, Value: int64(5)},
	}
	for _, value := range want {
		if err := context.OperandStack.Push(value); err != nil {
			t.Fatalf("prepare operand stack: %v", err)
		}
	}

	err = operatorCopy(context)
	if !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("integer-count copy at operand limit = %v; want ErrStackOverflow", err)
	}
	if context.OperandStack.Len() != len(want) {
		t.Fatalf("operand stack length after failed copy = %d; want %d", context.OperandStack.Len(), len(want))
	}
	for depth := range want {
		got, err := context.OperandStack.Peek(len(want) - depth - 1)
		if err != nil {
			t.Fatalf("read operand %d after failed copy: %v", depth, err)
		}
		if got.Kind != want[depth].Kind || got.Value != want[depth].Value {
			t.Fatalf("operand %d after failed copy = %#v; want %#v", depth, got, want[depth])
		}
	}
}

func TestIntegerCopySucceedsAtExactOperandStackCapacity(t *testing.T) {
	context, err := NewExecutionContext(4, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	want := []object.Object{
		{Kind: object.MarkKind},
		{Kind: object.IntegerKind, Value: int64(1)},
	}
	for _, value := range want {
		if err := context.OperandStack.Push(value); err != nil {
			t.Fatalf("prepare operand stack: %v", err)
		}
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(2)}); err != nil {
		t.Fatalf("push copy count: %v", err)
	}

	if err := operatorCopy(context); err != nil {
		t.Fatalf("integer-count copy with exactly one free slot: %v", err)
	}
	if context.OperandStack.Len() != 4 {
		t.Fatalf("operand stack length = %d; want full four-entry stack", context.OperandStack.Len())
	}
	for index, expected := range []object.Object{
		want[0], want[1], want[0], want[1],
	} {
		got, err := context.OperandStack.Peek(3 - index)
		if err != nil {
			t.Fatalf("read copied operand %d: %v", index, err)
		}
		if got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d = %#v; want %#v", index, got, expected)
		}
	}
}

func TestIntegerCopySucceedsAtFullOperandStackCapacity(t *testing.T) {
	context, err := NewExecutionContext(3, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	want := []object.Object{
		{Kind: object.MarkKind},
		{Kind: object.IntegerKind, Value: int64(1)},
	}
	for _, value := range want {
		if err := context.OperandStack.Push(value); err != nil {
			t.Fatalf("prepare operand stack: %v", err)
		}
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)}); err != nil {
		t.Fatalf("push copy count: %v", err)
	}

	if context.OperandStack.Len() != context.OperandStack.Limit() {
		t.Fatalf("prepared operand stack length = %d; want full limit %d", context.OperandStack.Len(), context.OperandStack.Limit())
	}
	if err := operatorCopy(context); err != nil {
		t.Fatalf("integer-count copy of one item with no free stack slots: %v", err)
	}
	if context.OperandStack.Len() != 3 {
		t.Fatalf("operand stack length = %d; want 3", context.OperandStack.Len())
	}
	for index, expected := range []object.Object{
		want[0], want[1], want[1],
	} {
		got, err := context.OperandStack.Peek(2 - index)
		if err != nil {
			t.Fatalf("read copied operand %d: %v", index, err)
		}
		if got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d = %#v; want %#v", index, got, expected)
		}
	}
}

func TestIntegerCopyZeroCountSucceedsAtFullOperandStackCapacity(t *testing.T) {
	context, err := NewExecutionContext(3, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	want := []object.Object{
		{Kind: object.MarkKind},
		{Kind: object.IntegerKind, Value: int64(1)},
	}
	for _, value := range want {
		if err := context.OperandStack.Push(value); err != nil {
			t.Fatalf("prepare operand stack: %v", err)
		}
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(0)}); err != nil {
		t.Fatalf("push zero copy count: %v", err)
	}
	if context.OperandStack.Len() != context.OperandStack.Limit() {
		t.Fatalf("prepared operand stack length = %d; want full limit %d", context.OperandStack.Len(), context.OperandStack.Limit())
	}

	if err := operatorCopy(context); err != nil {
		t.Fatalf("zero-count copy with no free stack slots: %v", err)
	}
	if context.OperandStack.Len() != len(want) {
		t.Fatalf("operand stack length = %d; want %d after consuming count", context.OperandStack.Len(), len(want))
	}
	for index, expected := range want {
		got, err := context.OperandStack.Peek(len(want) - index - 1)
		if err != nil {
			t.Fatalf("read operand %d: %v", index, err)
		}
		if got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d = %#v; want %#v", index, got, expected)
		}
	}
}


func TestIntegerCopyRangeCheckPrecedesOverflowAtFullStackCapacity(t *testing.T) {
	context, err := NewExecutionContext(3, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	want := []object.Object{
		{Kind: object.MarkKind},
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.IntegerKind, Value: int64(3)},
	}
	for _, value := range want {
		if err := context.OperandStack.Push(value); err != nil {
			t.Fatalf("prepare full operand stack: %v", err)
		}
	}
	if context.OperandStack.Len() != context.OperandStack.Limit() {
		t.Fatalf("prepared operand stack length = %d; want full limit %d", context.OperandStack.Len(), context.OperandStack.Limit())
	}

	err = operatorCopy(context)
	if err == nil {
		t.Fatal("integer-count copy beyond available operands succeeded; want rangecheck")
	}
	if got, ok := PostScriptErrorName(err); !ok || got != "rangecheck" {
		t.Fatalf("PostScriptErrorName(%v) = %q, %v; want rangecheck, true", err, got, ok)
	}
	if context.OperandStack.Len() != len(want) {
		t.Fatalf("operand stack length after rangecheck = %d; want %d", context.OperandStack.Len(), len(want))
	}
	for index, expected := range want {
		got, err := context.OperandStack.Peek(len(want) - index - 1)
		if err != nil {
			t.Fatalf("read operand %d after rangecheck: %v", index, err)
		}
		if got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after rangecheck = %#v; want %#v", index, got, expected)
		}
	}
}


func TestIntegerCopyRejectsNonIntegerCountWithoutChangingStack(t *testing.T) {
	context, err := NewExecutionContext(4, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	want := []object.Object{
		{Kind: object.MarkKind},
		{Kind: object.IntegerKind, Value: int64(7)},
		{Kind: object.RealKind, Value: float64(1)},
	}
	for _, value := range want {
		if err := context.OperandStack.Push(value); err != nil {
			t.Fatalf("prepare operand stack: %v", err)
		}
	}

	err = operatorCopy(context)
	if err == nil {
		t.Fatal("integer-count copy accepted a real count; want an integer type error")
	}
	if context.OperandStack.Len() != len(want) {
		t.Fatalf("operand stack length after invalid count = %d; want %d", context.OperandStack.Len(), len(want))
	}
	for index, expected := range want {
		got, err := context.OperandStack.Peek(len(want) - index - 1)
		if err != nil {
			t.Fatalf("read operand %d after invalid count: %v", index, err)
		}
		if got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after invalid count = %#v; want %#v", index, got, expected)
		}
	}
}

func TestIntegerCopyRejectsMalformedIntegerCountWithoutChangingStack(t *testing.T) {
	context, err := NewExecutionContext(4, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	want := []object.Object{
		{Kind: object.MarkKind},
		{Kind: object.IntegerKind, Value: int64(7)},
		{Kind: object.IntegerKind, Value: "not-an-int64"},
	}
	for _, value := range want {
		if err := context.OperandStack.Push(value); err != nil {
			t.Fatalf("prepare operand stack: %v", err)
		}
	}

	err = operatorCopy(context)
	if err == nil {
		t.Fatal("integer-count copy accepted a malformed integer payload; want an error")
	}
	if context.OperandStack.Len() != len(want) {
		t.Fatalf("operand stack length after malformed count = %d; want %d", context.OperandStack.Len(), len(want))
	}
	for index, expected := range want {
		got, err := context.OperandStack.Peek(len(want) - index - 1)
		if err != nil {
			t.Fatalf("read operand %d after malformed count: %v", index, err)
		}
		if got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after malformed count = %#v; want %#v", index, got, expected)
		}
	}
}

func TestIntegerCopyMaxInt64CountReturnsRangeCheckWithoutChangingStack(t *testing.T) {
	context, err := NewExecutionContext(4, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	want := []object.Object{
		{Kind: object.MarkKind},
		{Kind: object.IntegerKind, Value: int64(7)},
		{Kind: object.IntegerKind, Value: int64(1<<63 - 1)},
	}
	for _, value := range want {
		if err := context.OperandStack.Push(value); err != nil {
			t.Fatalf("prepare operand stack: %v", err)
		}
	}

	err = operatorCopy(context)
	if err == nil {
		t.Fatal("integer-count copy accepted MaxInt64 with only one available operand; want rangecheck")
	}
	if got, ok := PostScriptErrorName(err); !ok || got != "rangecheck" {
		t.Fatalf("PostScriptErrorName(%v) = %q, %v; want rangecheck, true", err, got, ok)
	}
	if context.OperandStack.Len() != len(want) {
		t.Fatalf("operand stack length after MaxInt64 rangecheck = %d; want %d", context.OperandStack.Len(), len(want))
	}
	for index, expected := range want {
		got, err := context.OperandStack.Peek(len(want) - index - 1)
		if err != nil {
			t.Fatalf("read operand %d after MaxInt64 rangecheck: %v", index, err)
		}
		if got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after MaxInt64 rangecheck = %#v; want %#v", index, got, expected)
		}
	}
}

func TestIntegerCopyNegativeCountReturnsRangeCheckWithoutChangingStack(t *testing.T) {
	context, err := NewExecutionContext(4, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	want := []object.Object{
		{Kind: object.MarkKind},
		{Kind: object.IntegerKind, Value: int64(7)},
		{Kind: object.IntegerKind, Value: int64(-1)},
	}
	for _, value := range want {
		if err := context.OperandStack.Push(value); err != nil {
			t.Fatalf("prepare operand stack: %v", err)
		}
	}

	err = operatorCopy(context)
	if err == nil {
		t.Fatal("integer-count copy accepted a negative count; want rangecheck")
	}
	if got, ok := PostScriptErrorName(err); !ok || got != "rangecheck" {
		t.Fatalf("PostScriptErrorName(%v) = %q, %v; want rangecheck, true", err, got, ok)
	}
	if context.OperandStack.Len() != len(want) {
		t.Fatalf("operand stack length after negative-count rangecheck = %d; want %d", context.OperandStack.Len(), len(want))
	}
	for index, expected := range want {
		got, err := context.OperandStack.Peek(len(want) - index - 1)
		if err != nil {
			t.Fatalf("read operand %d after negative-count rangecheck: %v", index, err)
		}
		if got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after negative-count rangecheck = %#v; want %#v", index, got, expected)
		}
	}
}


func TestIntegerCopyMinInt64CountReturnsRangeCheckWithoutChangingStack(t *testing.T) {
	context, err := NewExecutionContext(4, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	want := []object.Object{
		{Kind: object.MarkKind},
		{Kind: object.IntegerKind, Value: int64(7)},
		{Kind: object.IntegerKind, Value: int64(-1 << 63)},
	}
	for _, value := range want {
		if err := context.OperandStack.Push(value); err != nil {
			t.Fatalf("prepare operand stack: %v", err)
		}
	}

	err = operatorCopy(context)
	if err == nil {
		t.Fatal("integer-count copy accepted MinInt64; want rangecheck")
	}
	if got, ok := PostScriptErrorName(err); !ok || got != "rangecheck" {
		t.Fatalf("PostScriptErrorName(%v) = %q, %v; want rangecheck, true", err, got, ok)
	}
	if context.OperandStack.Len() != len(want) {
		t.Fatalf("operand stack length after MinInt64 rangecheck = %d; want %d", context.OperandStack.Len(), len(want))
	}
	for index, expected := range want {
		got, err := context.OperandStack.Peek(len(want) - index - 1)
		if err != nil {
			t.Fatalf("read operand %d after MinInt64 rangecheck: %v", index, err)
		}
		if got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d after MinInt64 rangecheck = %#v; want %#v", index, got, expected)
		}
	}
}


func TestIntegerCopyZeroCountSucceedsWithoutSourceOperands(t *testing.T) {
	context, err := NewExecutionContext(1, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(0)}); err != nil {
		t.Fatalf("push zero copy count: %v", err)
	}

	if err := operatorCopy(context); err != nil {
		t.Fatalf("zero-count copy without source operands: %v", err)
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("operand stack length after zero-count copy = %d; want 0", context.OperandStack.Len())
	}
}


func TestDictionaryCopyCapacityFailurePreservesStackAndDestination(t *testing.T) {
	source, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := source.Put(object.Object{Kind: object.IntegerKind, Value: int64(2)}, object.Object{Kind: object.IntegerKind, Value: int64(20)}); err != nil {
		t.Fatalf("populate source dictionary: %v", err)
	}
	if err := destination.Put(object.Object{Kind: object.IntegerKind, Value: int64(1)}, object.Object{Kind: object.IntegerKind, Value: int64(10)}); err != nil {
		t.Fatalf("populate destination dictionary: %v", err)
	}

	context, err := NewExecutionContext(2, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	sourceObject := object.Object{Kind: object.DictionaryKind, Value: source}
	destinationObject := object.Object{Kind: object.DictionaryKind, Value: destination}
	if err := context.OperandStack.Push(sourceObject); err != nil {
		t.Fatalf("push source dictionary: %v", err)
	}
	if err := context.OperandStack.Push(destinationObject); err != nil {
		t.Fatalf("push destination dictionary: %v", err)
	}

	if err := operatorCopy(context); err == nil {
		t.Fatal("dictionary copy beyond destination capacity succeeded; want an error")
	}
	if context.OperandStack.Len() != 2 {
		t.Fatalf("operand stack length after failed dictionary copy = %d; want 2", context.OperandStack.Len())
	}
	for depth, expected := range []object.Object{destinationObject, sourceObject} {
		got, err := context.OperandStack.Peek(depth)
		if err != nil {
			t.Fatalf("read operand at depth %d after failed dictionary copy: %v", depth, err)
		}
		if got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand at depth %d after failed dictionary copy = %#v; want %#v", depth, got, expected)
		}
	}
	if destination.Len() != 1 {
		t.Fatalf("destination dictionary length after failed copy = %d; want 1", destination.Len())
	}
	got, found, err := destination.Get(object.Object{Kind: object.IntegerKind, Value: int64(1)})
	if err != nil || !found || got.Kind != object.IntegerKind || got.Value != int64(10) {
		t.Fatalf("destination's original entry after failed copy = %#v, found %v, err %v; want integer 10", got, found, err)
	}
	if _, found, err := destination.Get(object.Object{Kind: object.IntegerKind, Value: int64(2)}); err != nil || found {
		t.Fatalf("destination contains source-only entry after failed copy: found %v, err %v", found, err)
	}
}


func TestDictionaryCopyReadOnlyDestinationPreservesStackAndEntries(t *testing.T) {
	source, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	key := object.Object{Kind: object.IntegerKind, Value: int64(1)}
	if err := source.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(20)}); err != nil {
		t.Fatalf("populate source dictionary: %v", err)
	}
	if err := destination.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(10)}); err != nil {
		t.Fatalf("populate destination dictionary: %v", err)
	}
	if err := destination.SetAccess(object.ReadOnly); err != nil {
		t.Fatalf("make destination dictionary read-only: %v", err)
	}

	context, err := NewExecutionContext(2, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	sourceObject := object.Object{Kind: object.DictionaryKind, Value: source}
	destinationObject := object.Object{Kind: object.DictionaryKind, Value: destination}
	if err := context.OperandStack.Push(sourceObject); err != nil {
		t.Fatalf("push source dictionary: %v", err)
	}
	if err := context.OperandStack.Push(destinationObject); err != nil {
		t.Fatalf("push destination dictionary: %v", err)
	}

	if err := operatorCopy(context); err == nil {
		t.Fatal("dictionary copy into read-only destination succeeded; want an error")
	}
	if context.OperandStack.Len() != 2 {
		t.Fatalf("operand stack length after failed dictionary copy = %d; want 2", context.OperandStack.Len())
	}
	for depth, expected := range []object.Object{destinationObject, sourceObject} {
		got, err := context.OperandStack.Peek(depth)
		if err != nil {
			t.Fatalf("read operand at depth %d after failed dictionary copy: %v", depth, err)
		}
		if got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand at depth %d after failed dictionary copy = %#v; want %#v", depth, got, expected)
		}
	}
	if destination.Len() != 1 {
		t.Fatalf("read-only destination dictionary length after failed copy = %d; want 1", destination.Len())
	}
	got, found, err := destination.Get(key)
	if err != nil || !found || got.Kind != object.IntegerKind || got.Value != int64(10) {
		t.Fatalf("read-only destination entry after failed copy = %#v, found %v, err %v; want integer 10", got, found, err)
	}
}


func TestDictionaryCopySelfCopyPreservesDictionaryAndReturnsDestination(t *testing.T) {
	dictionary, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	key := object.Object{Kind: object.IntegerKind, Value: int64(7)}
	value := object.Object{Kind: object.IntegerKind, Value: int64(70)}
	if err := dictionary.Put(key, value); err != nil {
		t.Fatalf("populate dictionary: %v", err)
	}

	context, err := NewExecutionContext(2, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	dictionaryObject := object.Object{Kind: object.DictionaryKind, Value: dictionary}
	if err := context.OperandStack.Push(dictionaryObject); err != nil {
		t.Fatalf("push source dictionary: %v", err)
	}
	if err := context.OperandStack.Push(dictionaryObject); err != nil {
		t.Fatalf("push destination dictionary: %v", err)
	}

	if err := operatorCopy(context); err != nil {
		t.Fatalf("copy dictionary onto itself: %v", err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("operand stack length after self-copy = %d; want 1", context.OperandStack.Len())
	}
	gotObject, err := context.OperandStack.Peek(0)
	if err != nil {
		t.Fatalf("read destination after self-copy: %v", err)
	}
	if gotObject.Kind != object.DictionaryKind || gotObject.Value != dictionary {
		t.Fatalf("operand after self-copy = %#v; want original dictionary object", gotObject)
	}
	if dictionary.Len() != 1 {
		t.Fatalf("dictionary length after self-copy = %d; want 1", dictionary.Len())
	}
	gotValue, found, err := dictionary.Get(key)
	if err != nil || !found || gotValue.Kind != object.IntegerKind || gotValue.Value != int64(70) {
		t.Fatalf("dictionary entry after self-copy = %#v, found %v, err %v; want integer 70", gotValue, found, err)
	}
}


func TestDictionaryCopyUnreadableSourcePreservesStackAndDestination(t *testing.T) {
	for _, access := range []object.Access{object.ExecuteOnly, object.NoAccess} {
		t.Run(map[object.Access]string{object.ExecuteOnly: "execute-only", object.NoAccess: "no-access"}[access], func(t *testing.T) {
			source, err := object.NewDictionary(2)
			if err != nil {
				t.Fatal(err)
			}
			destination, err := object.NewDictionary(2)
			if err != nil {
				t.Fatal(err)
			}
			key := object.Object{Kind: object.IntegerKind, Value: int64(3)}
			if err := source.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(30)}); err != nil {
				t.Fatalf("populate source dictionary: %v", err)
			}
			if err := destination.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(10)}); err != nil {
				t.Fatalf("populate destination dictionary: %v", err)
			}
			if err := source.SetAccess(access); err != nil {
				t.Fatalf("restrict source dictionary access: %v", err)
			}

			context, err := NewExecutionContext(2, 8, 64)
			if err != nil {
				t.Fatal(err)
			}
			sourceObject := object.Object{Kind: object.DictionaryKind, Value: source}
			destinationObject := object.Object{Kind: object.DictionaryKind, Value: destination}
			if err := context.OperandStack.Push(sourceObject); err != nil {
				t.Fatalf("push source dictionary: %v", err)
			}
			if err := context.OperandStack.Push(destinationObject); err != nil {
				t.Fatalf("push destination dictionary: %v", err)
			}

			if err := operatorCopy(context); err == nil {
				t.Fatalf("dictionary copy from %v source succeeded; want an error", access)
			}
			if context.OperandStack.Len() != 2 {
				t.Fatalf("operand stack length after failed copy = %d; want 2", context.OperandStack.Len())
			}
			for depth, expected := range []object.Object{destinationObject, sourceObject} {
				got, err := context.OperandStack.Peek(depth)
				if err != nil {
					t.Fatalf("read operand at depth %d: %v", depth, err)
				}
				if got.Kind != expected.Kind || got.Value != expected.Value {
					t.Fatalf("operand at depth %d = %#v; want %#v", depth, got, expected)
				}
			}
			if destination.Len() != 1 {
				t.Fatalf("destination dictionary length after failed copy = %d; want 1", destination.Len())
			}
			gotValue, found, err := destination.Get(key)
			if err != nil || !found || gotValue.Kind != object.IntegerKind || gotValue.Value != int64(10) {
				t.Fatalf("destination entry after failed copy = %#v, found %v, err %v; want integer 10", gotValue, found, err)
			}
		})
	}
}


func TestDictionaryCopyReadOnlySourceSucceedsAndReturnsDestination(t *testing.T) {
	source, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := object.NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	sourceKey := object.Object{Kind: object.IntegerKind, Value: int64(1)}
	destinationOnlyKey := object.Object{Kind: object.IntegerKind, Value: int64(2)}
	if err := source.Put(sourceKey, object.Object{Kind: object.IntegerKind, Value: int64(10)}); err != nil {
		t.Fatalf("populate source dictionary: %v", err)
	}
	if err := destination.Put(destinationOnlyKey, object.Object{Kind: object.IntegerKind, Value: int64(20)}); err != nil {
		t.Fatalf("populate destination dictionary: %v", err)
	}
	if err := source.SetAccess(object.ReadOnly); err != nil {
		t.Fatalf("make source dictionary read-only: %v", err)
	}

	context, err := NewExecutionContext(2, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	sourceObject := object.Object{Kind: object.DictionaryKind, Value: source}
	destinationObject := object.Object{Kind: object.DictionaryKind, Value: destination}
	if err := context.OperandStack.Push(sourceObject); err != nil {
		t.Fatalf("push source dictionary: %v", err)
	}
	if err := context.OperandStack.Push(destinationObject); err != nil {
		t.Fatalf("push destination dictionary: %v", err)
	}

	if err := operatorCopy(context); err != nil {
		t.Fatalf("copy from read-only source dictionary: %v", err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("operand stack length after successful dictionary copy = %d; want 1", context.OperandStack.Len())
	}
	gotObject, err := context.OperandStack.Peek(0)
	if err != nil {
		t.Fatalf("read destination after successful dictionary copy: %v", err)
	}
	if gotObject.Kind != object.DictionaryKind || gotObject.Value != destination {
		t.Fatalf("operand after successful dictionary copy = %#v; want destination dictionary", gotObject)
	}
	if destination.Len() != 2 {
		t.Fatalf("destination dictionary length after copy = %d; want 2", destination.Len())
	}
	gotValue, found, err := destination.Get(sourceKey)
	if err != nil || !found || gotValue.Kind != object.IntegerKind || gotValue.Value != int64(10) {
		t.Fatalf("copied source entry = %#v, found %v, err %v; want integer 10", gotValue, found, err)
	}
	gotValue, found, err = destination.Get(destinationOnlyKey)
	if err != nil || !found || gotValue.Kind != object.IntegerKind || gotValue.Value != int64(20) {
		t.Fatalf("destination-only entry after copy = %#v, found %v, err %v; want retained integer 20", gotValue, found, err)
	}
	if source.Access() != object.ReadOnly {
		t.Fatalf("source access after copy = %v; want ReadOnly", source.Access())
	}
	if source.Len() != 1 {
		t.Fatalf("source dictionary length after copy = %d; want 1", source.Len())
	}
	sourceValue, found, err := source.Get(sourceKey)
	if err != nil || !found || sourceValue.Kind != object.IntegerKind || sourceValue.Value != int64(10) {
		t.Fatalf("source entry after copy = %#v, found %v, err %v; want integer 10", sourceValue, found, err)
	}
}

func TestDictionaryCopyUnreadableDestinationPreservesStackAndEntries(t *testing.T) {
	for _, access := range []object.Access{object.ExecuteOnly, object.NoAccess} {
		t.Run(map[object.Access]string{object.ExecuteOnly: "execute-only", object.NoAccess: "no-access"}[access], func(t *testing.T) {
			source, err := object.NewDictionary(2)
			if err != nil {
				t.Fatal(err)
			}
			destination, err := object.NewDictionary(2)
			if err != nil {
				t.Fatal(err)
			}
			key := object.Object{Kind: object.IntegerKind, Value: int64(4)}
			if err := source.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(40)}); err != nil {
				t.Fatalf("populate source dictionary: %v", err)
			}
			if err := destination.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(10)}); err != nil {
				t.Fatalf("populate destination dictionary: %v", err)
			}
			if err := destination.SetAccess(access); err != nil {
				t.Fatalf("restrict destination dictionary access: %v", err)
			}

			context, err := NewExecutionContext(2, 8, 64)
			if err != nil {
				t.Fatal(err)
			}
			sourceObject := object.Object{Kind: object.DictionaryKind, Value: source}
			destinationObject := object.Object{Kind: object.DictionaryKind, Value: destination}
			if err := context.OperandStack.Push(sourceObject); err != nil {
				t.Fatalf("push source dictionary: %v", err)
			}
			if err := context.OperandStack.Push(destinationObject); err != nil {
				t.Fatalf("push destination dictionary: %v", err)
			}

			if err := operatorCopy(context); err == nil {
				t.Fatalf("dictionary copy into %v destination succeeded; want an error", access)
			}
			if context.OperandStack.Len() != 2 {
				t.Fatalf("operand stack length after failed copy = %d; want 2", context.OperandStack.Len())
			}
			for depth, expected := range []object.Object{destinationObject, sourceObject} {
				got, err := context.OperandStack.Peek(depth)
				if err != nil {
					t.Fatalf("read operand at depth %d: %v", depth, err)
				}
				if got.Kind != expected.Kind || got.Value != expected.Value {
					t.Fatalf("operand at depth %d = %#v; want %#v", depth, got, expected)
				}
			}
			if destination.Len() != 1 {
				t.Fatalf("destination dictionary length after failed copy = %d; want 1", destination.Len())
			}
			if destination.Access() != access {
				t.Fatalf("destination access after failed copy = %v; want %v", destination.Access(), access)
			}
			if entries := destination.Entries(); entries != nil {
				t.Fatalf("entries of %v destination = %#v; want nil for unreadable dictionary", access, entries)
			}
		})
	}
}

func TestDictionaryCopyReplacementAtCapacityPreservesEntryPosition(t *testing.T) {
	key := object.Object{Kind: object.IntegerKind, Value: int64(9)}
	source, err := object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := source.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(90)}); err != nil {
		t.Fatalf("populate source dictionary: %v", err)
	}
	if err := destination.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(10)}); err != nil {
		t.Fatalf("populate destination dictionary: %v", err)
	}

	context, err := NewExecutionContext(2, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	sourceObject := object.Object{Kind: object.DictionaryKind, Value: source}
	destinationObject := object.Object{Kind: object.DictionaryKind, Value: destination}
	if err := context.OperandStack.Push(sourceObject); err != nil {
		t.Fatalf("push source dictionary: %v", err)
	}
	if err := context.OperandStack.Push(destinationObject); err != nil {
		t.Fatalf("push destination dictionary: %v", err)
	}

	if err := operatorCopy(context); err != nil {
		t.Fatalf("replace existing dictionary entry at full capacity: %v", err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("operand stack length after successful copy = %d; want 1", context.OperandStack.Len())
	}
	gotObject, err := context.OperandStack.Peek(0)
	if err != nil {
		t.Fatalf("read destination after successful copy: %v", err)
	}
	if gotObject.Kind != object.DictionaryKind || gotObject.Value != destination {
		t.Fatalf("operand after successful copy = %#v; want destination dictionary", gotObject)
	}
	if destination.Len() != 1 {
		t.Fatalf("destination dictionary length after replacement = %d; want 1", destination.Len())
	}
	entries := destination.Entries()
	if len(entries) != 1 || entries[0].Key.Kind != key.Kind || entries[0].Key.Value != key.Value {
		t.Fatalf("destination entries after replacement = %#v; want original key at original position", entries)
	}
	if entries[0].Value.Kind != object.IntegerKind || entries[0].Value.Value != int64(90) {
		t.Fatalf("destination replacement value = %#v; want integer 90", entries[0].Value)
	}
}

func TestDictionaryCopyPreservesReplacementAndAppendOrder(t *testing.T) {
	destination, err := object.NewDictionary(4)
	if err != nil {
		t.Fatal(err)
	}
	source, err := object.NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	key1 := object.Object{Kind: object.IntegerKind, Value: int64(1)}
	key2 := object.Object{Kind: object.IntegerKind, Value: int64(2)}
	key3 := object.Object{Kind: object.IntegerKind, Value: int64(3)}
	key4 := object.Object{Kind: object.IntegerKind, Value: int64(4)}
	for _, entry := range []struct {
		key   object.Object
		value int64
	}{{key1, 10}, {key2, 20}} {
		if err := destination.Put(entry.key, object.Object{Kind: object.IntegerKind, Value: entry.value}); err != nil {
			t.Fatalf("populate destination dictionary: %v", err)
		}
	}
	for _, entry := range []struct {
		key   object.Object
		value int64
	}{{key2, 200}, {key3, 30}, {key4, 40}} {
		if err := source.Put(entry.key, object.Object{Kind: object.IntegerKind, Value: entry.value}); err != nil {
			t.Fatalf("populate source dictionary: %v", err)
		}
	}

	context, err := NewExecutionContext(2, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	sourceObject := object.Object{Kind: object.DictionaryKind, Value: source}
	destinationObject := object.Object{Kind: object.DictionaryKind, Value: destination}
	if err := context.OperandStack.Push(sourceObject); err != nil {
		t.Fatalf("push source dictionary: %v", err)
	}
	if err := context.OperandStack.Push(destinationObject); err != nil {
		t.Fatalf("push destination dictionary: %v", err)
	}

	if err := operatorCopy(context); err != nil {
		t.Fatalf("copy dictionary with both replacement and new entries: %v", err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("operand stack length after successful copy = %d; want 1", context.OperandStack.Len())
	}
	gotObject, err := context.OperandStack.Peek(0)
	if err != nil {
		t.Fatalf("read destination after successful copy: %v", err)
	}
	if gotObject.Kind != object.DictionaryKind || gotObject.Value != destination {
		t.Fatalf("operand after successful copy = %#v; want destination dictionary", gotObject)
	}

	entries := destination.Entries()
	if len(entries) != 4 {
		t.Fatalf("destination entry count after copy = %d; want 4", len(entries))
	}
	want := []struct {
		key   int64
		value int64
	}{{1, 10}, {2, 200}, {3, 30}, {4, 40}}
	for index, expected := range want {
		entry := entries[index]
		if entry.Key.Kind != object.IntegerKind || entry.Key.Value != expected.key {
			t.Fatalf("destination entry %d key = %#v; want integer %d", index, entry.Key, expected.key)
		}
		if entry.Value.Kind != object.IntegerKind || entry.Value.Value != expected.value {
			t.Fatalf("destination entry %d value = %#v; want integer %d", index, entry.Value, expected.value)
		}
	}
}

func TestDictionaryCopyPreservesCompositeValueAliases(t *testing.T) {
	array := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(1)}})
	nested, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	nestedKey := object.Object{Kind: object.IntegerKind, Value: int64(7)}
	if err := nested.Put(nestedKey, object.Object{Kind: object.IntegerKind, Value: int64(70)}); err != nil {
		t.Fatalf("populate nested dictionary: %v", err)
	}

	source, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	arrayKey := object.Object{Kind: object.IntegerKind, Value: int64(1)}
	dictionaryKey := object.Object{Kind: object.IntegerKind, Value: int64(2)}
	if err := source.Put(arrayKey, object.Object{Kind: object.ArrayKind, Value: array}); err != nil {
		t.Fatalf("store array in source dictionary: %v", err)
	}
	if err := source.Put(dictionaryKey, object.Object{Kind: object.DictionaryKind, Value: nested}); err != nil {
		t.Fatalf("store nested dictionary in source dictionary: %v", err)
	}

	context, err := NewExecutionContext(2, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	sourceObject := object.Object{Kind: object.DictionaryKind, Value: source}
	destinationObject := object.Object{Kind: object.DictionaryKind, Value: destination}
	if err := context.OperandStack.Push(sourceObject); err != nil {
		t.Fatalf("push source dictionary: %v", err)
	}
	if err := context.OperandStack.Push(destinationObject); err != nil {
		t.Fatalf("push destination dictionary: %v", err)
	}
	if err := operatorCopy(context); err != nil {
		t.Fatalf("copy dictionary containing composite values: %v", err)
	}

	copiedArrayObject, found, err := destination.Get(arrayKey)
	if err != nil || !found {
		t.Fatalf("read copied array: found=%v err=%v", found, err)
	}
	copiedArray, ok := copiedArrayObject.Value.(*object.Array)
	if !ok || copiedArray != array {
		t.Fatalf("copied array payload = %T %p; want original array %p", copiedArrayObject.Value, copiedArray, array)
	}
	if err := copiedArray.Put(0, object.Object{Kind: object.IntegerKind, Value: int64(11)}); err != nil {
		t.Fatalf("mutate copied array alias: %v", err)
	}
	sourceArrayObject, found, err := source.Get(arrayKey)
	if err != nil || !found {
		t.Fatalf("read source array after alias mutation: found=%v err=%v", found, err)
	}
	sourceArray, ok := sourceArrayObject.Value.(*object.Array)
	if !ok || sourceArray != array {
		t.Fatalf("source array payload = %T %p; want original array %p", sourceArrayObject.Value, sourceArray, array)
	}
	arrayElement, err := sourceArray.Get(0)
	if err != nil || arrayElement.Kind != object.IntegerKind || arrayElement.Value != int64(11) {
		t.Fatalf("source array element after copied alias mutation = %#v, %v; want integer 11", arrayElement, err)
	}

	copiedDictionaryObject, found, err := destination.Get(dictionaryKey)
	if err != nil || !found {
		t.Fatalf("read copied nested dictionary: found=%v err=%v", found, err)
	}
	copiedDictionary, ok := copiedDictionaryObject.Value.(*object.Dictionary)
	if !ok || copiedDictionary != nested {
		t.Fatalf("copied dictionary payload = %T %p; want original nested dictionary %p", copiedDictionaryObject.Value, copiedDictionary, nested)
	}
	if err := copiedDictionary.Put(nestedKey, object.Object{Kind: object.IntegerKind, Value: int64(700)}); err != nil {
		t.Fatalf("mutate copied nested dictionary alias: %v", err)
	}
	sourceDictionaryObject, found, err := source.Get(dictionaryKey)
	if err != nil || !found {
		t.Fatalf("read source nested dictionary after alias mutation: found=%v err=%v", found, err)
	}
	sourceDictionary, ok := sourceDictionaryObject.Value.(*object.Dictionary)
	if !ok || sourceDictionary != nested {
		t.Fatalf("source nested dictionary payload = %T %p; want original %p", sourceDictionaryObject.Value, sourceDictionary, nested)
	}
	nestedValue, found, err := sourceDictionary.Get(nestedKey)
	if err != nil || !found || nestedValue.Kind != object.IntegerKind || nestedValue.Value != int64(700) {
		t.Fatalf("source nested dictionary value after copied alias mutation = %#v, found=%v, err=%v; want integer 700", nestedValue, found, err)
	}
}


func TestDictionaryCopyMalformedPayloadPreservesStackAndValidDictionary(t *testing.T) {
	key := object.Object{Kind: object.IntegerKind, Value: int64(1)}
	for _, tc := range []struct {
		name             string
		sourceMalformed  bool
		wantError        string
	}{
		{name: "malformed-source", sourceMalformed: true, wantError: "vm: copy has malformed source dictionary payload int64"},
		{name: "malformed-destination", sourceMalformed: false, wantError: "vm: copy has malformed destination dictionary payload int64"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			validDictionary, err := object.NewDictionary(2)
			if err != nil {
				t.Fatal(err)
			}
			if err := validDictionary.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(10)}); err != nil {
				t.Fatalf("populate valid dictionary: %v", err)
			}

			malformedObject := object.Object{Kind: object.DictionaryKind, Value: int64(99)}
			validObject := object.Object{Kind: object.DictionaryKind, Value: validDictionary}
			var sourceObject, destinationObject object.Object
			if tc.sourceMalformed {
				sourceObject, destinationObject = malformedObject, validObject
			} else {
				sourceObject, destinationObject = validObject, malformedObject
			}

			context, err := NewExecutionContext(2, 8, 64)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(sourceObject); err != nil {
				t.Fatalf("push source dictionary: %v", err)
			}
			if err := context.OperandStack.Push(destinationObject); err != nil {
				t.Fatalf("push destination dictionary: %v", err)
			}

			if err := operatorCopy(context); err == nil || err.Error() != tc.wantError {
				t.Fatalf("dictionary copy error = %v; want error containing %q", err, tc.wantError)
			}
			if context.OperandStack.Len() != 2 {
				t.Fatalf("operand stack length after failed copy = %d; want 2", context.OperandStack.Len())
			}
			for depth, expected := range []object.Object{destinationObject, sourceObject} {
				got, err := context.OperandStack.Peek(depth)
				if err != nil {
					t.Fatalf("read operand at depth %d: %v", depth, err)
				}
				if got.Kind != expected.Kind || got.Value != expected.Value {
					t.Fatalf("operand at depth %d = %#v; want %#v", depth, got, expected)
				}
			}

			got, found, err := validDictionary.Get(key)
			if err != nil || !found || got.Kind != object.IntegerKind || got.Value != int64(10) {
				t.Fatalf("valid dictionary entry after malformed copy = %#v, found=%v, err=%v; want integer 10", got, found, err)
			}
			if validDictionary.Len() != 1 {
				t.Fatalf("valid dictionary length after malformed copy = %d; want 1", validDictionary.Len())
			}
		})
	}
}


func TestDictionaryCopyMixedDictionaryAndArrayPreservesStack(t *testing.T) {
	key := object.Object{Kind: object.IntegerKind, Value: int64(1)}
	for _, tc := range []struct {
		name            string
		dictionaryFirst bool
	}{
		{name: "dictionary-source-array-destination", dictionaryFirst: true},
		{name: "array-source-dictionary-destination", dictionaryFirst: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dictionary, err := object.NewDictionary(2)
			if err != nil {
				t.Fatal(err)
			}
			if err := dictionary.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(10)}); err != nil {
				t.Fatalf("populate dictionary: %v", err)
			}
			dictionaryObject := object.Object{Kind: object.DictionaryKind, Value: dictionary}
			arrayObject := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(20)}})}
			var sourceObject, destinationObject object.Object
			if tc.dictionaryFirst {
				sourceObject, destinationObject = dictionaryObject, arrayObject
			} else {
				sourceObject, destinationObject = arrayObject, dictionaryObject
			}

			context, err := NewExecutionContext(2, 8, 64)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(sourceObject); err != nil {
				t.Fatalf("push source: %v", err)
			}
			if err := context.OperandStack.Push(destinationObject); err != nil {
				t.Fatalf("push destination: %v", err)
			}

			if err := operatorCopy(context); err == nil || err.Error() != "vm: dictionary copy requires dictionary source and destination" {
				t.Fatalf("mixed dictionary/array copy error = %v; want dictionary type mismatch error", err)
			}
			if context.OperandStack.Len() != 2 {
				t.Fatalf("operand stack length after failed copy = %d; want 2", context.OperandStack.Len())
			}
			for depth, expected := range []object.Object{destinationObject, sourceObject} {
				got, err := context.OperandStack.Peek(depth)
				if err != nil {
					t.Fatalf("read operand at depth %d: %v", depth, err)
				}
				if got.Kind != expected.Kind || got.Value != expected.Value {
					t.Fatalf("operand at depth %d = %#v; want %#v", depth, got, expected)
				}
			}
			got, found, err := dictionary.Get(key)
			if err != nil || !found || got.Kind != object.IntegerKind || got.Value != int64(10) {
				t.Fatalf("dictionary entry after rejected mixed copy = %#v, found=%v, err=%v; want integer 10", got, found, err)
			}
			if dictionary.Len() != 1 {
				t.Fatalf("dictionary length after rejected mixed copy = %d; want 1", dictionary.Len())
			}
		})
	}
}


func TestDictionaryCopyNilPayloadPreservesStackAndValidDictionary(t *testing.T) {
	key := object.Object{Kind: object.IntegerKind, Value: int64(1)}
	for _, tc := range []struct {
		name           string
		sourceNil      bool
		wantError      string
	}{
		{name: "nil-source", sourceNil: true, wantError: "vm: copy has malformed source dictionary payload *object.Dictionary"},
		{name: "nil-destination", sourceNil: false, wantError: "vm: copy has malformed destination dictionary payload *object.Dictionary"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			validDictionary, err := object.NewDictionary(2)
			if err != nil {
				t.Fatal(err)
			}
			if err := validDictionary.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(10)}); err != nil {
				t.Fatalf("populate valid dictionary: %v", err)
			}

			nilObject := object.Object{Kind: object.DictionaryKind, Value: (*object.Dictionary)(nil)}
			validObject := object.Object{Kind: object.DictionaryKind, Value: validDictionary}
			var sourceObject, destinationObject object.Object
			if tc.sourceNil {
				sourceObject, destinationObject = nilObject, validObject
			} else {
				sourceObject, destinationObject = validObject, nilObject
			}

			context, err := NewExecutionContext(2, 8, 64)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(sourceObject); err != nil {
				t.Fatalf("push source: %v", err)
			}
			if err := context.OperandStack.Push(destinationObject); err != nil {
				t.Fatalf("push destination: %v", err)
			}

			if err := operatorCopy(context); err == nil || err.Error() != tc.wantError {
				t.Fatalf("nil-payload dictionary copy error = %v; want %q", err, tc.wantError)
			}
			if context.OperandStack.Len() != 2 {
				t.Fatalf("operand stack length after failed copy = %d; want 2", context.OperandStack.Len())
			}
			for depth, expected := range []object.Object{destinationObject, sourceObject} {
				got, err := context.OperandStack.Peek(depth)
				if err != nil {
					t.Fatalf("read operand at depth %d: %v", depth, err)
				}
				if got.Kind != expected.Kind || got.Value != expected.Value {
					t.Fatalf("operand at depth %d = %#v; want %#v", depth, got, expected)
				}
			}
			got, found, err := validDictionary.Get(key)
			if err != nil || !found || got.Kind != object.IntegerKind || got.Value != int64(10) {
				t.Fatalf("valid dictionary entry after nil-payload copy = %#v, found=%v, err=%v; want integer 10", got, found, err)
			}
			if validDictionary.Len() != 1 {
				t.Fatalf("valid dictionary length after nil-payload copy = %d; want 1", validDictionary.Len())
			}
		})
	}
}


func TestDictionaryCopyEmptySourcePreservesDestinationAndSupportsZeroCapacity(t *testing.T) {
	t.Run("empty source preserves destination entries", func(t *testing.T) {
		source, err := object.NewDictionary(0)
		if err != nil {
			t.Fatal(err)
		}
		destination, err := object.NewDictionary(2)
		if err != nil {
			t.Fatal(err)
		}
		key1 := object.Object{Kind: object.IntegerKind, Value: int64(1)}
		key2 := object.Object{Kind: object.IntegerKind, Value: int64(2)}
		for _, entry := range []struct {
			key   object.Object
			value int64
		}{{key1, 10}, {key2, 20}} {
			if err := destination.Put(entry.key, object.Object{Kind: object.IntegerKind, Value: entry.value}); err != nil {
				t.Fatalf("populate destination: %v", err)
			}
		}

		context, err := NewExecutionContext(2, 8, 64)
		if err != nil {
			t.Fatal(err)
		}
		sourceObject := object.Object{Kind: object.DictionaryKind, Value: source}
		destinationObject := object.Object{Kind: object.DictionaryKind, Value: destination}
		if err := context.OperandStack.Push(sourceObject); err != nil {
			t.Fatal(err)
		}
		if err := context.OperandStack.Push(destinationObject); err != nil {
			t.Fatal(err)
		}
		if err := operatorCopy(context); err != nil {
			t.Fatalf("copy empty source into populated destination: %v", err)
		}
		if context.OperandStack.Len() != 1 {
			t.Fatalf("operand stack length = %d; want 1", context.OperandStack.Len())
		}
		gotObject, err := context.OperandStack.Peek(0)
		if err != nil || gotObject.Kind != object.DictionaryKind || gotObject.Value != destination {
			t.Fatalf("copy result = %#v, err=%v; want destination dictionary", gotObject, err)
		}
		entries := destination.Entries()
		if len(entries) != 2 {
			t.Fatalf("destination entry count = %d; want 2", len(entries))
		}
		for index, expected := range []struct {
			key   object.Object
			value int64
		}{{key1, 10}, {key2, 20}} {
			if entries[index].Key.Kind != expected.key.Kind || entries[index].Key.Value != expected.key.Value ||
				entries[index].Value.Kind != object.IntegerKind || entries[index].Value.Value != expected.value {
				t.Fatalf("destination entry %d = %#v; want key %#v and value %d", index, entries[index], expected.key, expected.value)
			}
		}
	})

	t.Run("zero-capacity empty dictionaries copy successfully", func(t *testing.T) {
		source, err := object.NewDictionary(0)
		if err != nil {
			t.Fatal(err)
		}
		destination, err := object.NewDictionary(0)
		if err != nil {
			t.Fatal(err)
		}
		context, err := NewExecutionContext(2, 8, 64)
		if err != nil {
			t.Fatal(err)
		}
		if err := context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: source}); err != nil {
			t.Fatal(err)
		}
		destinationObject := object.Object{Kind: object.DictionaryKind, Value: destination}
		if err := context.OperandStack.Push(destinationObject); err != nil {
			t.Fatal(err)
		}
		if err := operatorCopy(context); err != nil {
			t.Fatalf("copy zero-capacity empty dictionaries: %v", err)
		}
		if context.OperandStack.Len() != 1 {
			t.Fatalf("operand stack length = %d; want 1", context.OperandStack.Len())
		}
		gotObject, err := context.OperandStack.Peek(0)
		if err != nil || gotObject.Kind != object.DictionaryKind || gotObject.Value != destination {
			t.Fatalf("copy result = %#v, err=%v; want destination dictionary", gotObject, err)
		}
		if source.Len() != 0 || destination.Len() != 0 {
			t.Fatalf("dictionary lengths after empty copy: source=%d destination=%d; want both zero", source.Len(), destination.Len())
		}
	})
}


func TestDictionaryCopyOperandUnderflowPreservesStack(t *testing.T) {
	t.Run("empty operand stack", func(t *testing.T) {
		context, err := NewExecutionContext(2, 8, 64)
		if err != nil {
			t.Fatal(err)
		}
		if err := operatorCopy(context); err == nil {
			t.Fatal("copy succeeded with an empty operand stack")
		}
		if context.OperandStack.Len() != 0 {
			t.Fatalf("operand stack length after underflow = %d; want 0", context.OperandStack.Len())
		}
	})

	t.Run("single non-integer operand", func(t *testing.T) {
		context, err := NewExecutionContext(2, 8, 64)
		if err != nil {
			t.Fatal(err)
		}
		operand := object.Object{Kind: object.BooleanKind, Value: true}
		if err := context.OperandStack.Push(operand); err != nil {
			t.Fatal(err)
		}
		if err := operatorCopy(context); err == nil {
			t.Fatal("copy succeeded with only one non-integer operand")
		}
		if context.OperandStack.Len() != 1 {
			t.Fatalf("operand stack length after underflow = %d; want 1", context.OperandStack.Len())
		}
		got, err := context.OperandStack.Peek(0)
		if err != nil || got.Kind != operand.Kind || got.Value != operand.Value {
			t.Fatalf("operand after underflow = %#v, err=%v; want original operand %#v", got, err, operand)
		}
	})
}
