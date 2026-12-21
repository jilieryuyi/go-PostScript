package vm

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/jilieryuyi/go-PostScript/lexer"
	"github.com/jilieryuyi/go-PostScript/object"
	"github.com/jilieryuyi/go-PostScript/parser"
)

func TestOperandStackBoundariesAndOrder(t *testing.T) {
	stack, err := NewOperandStack(2)
	if err != nil {
		t.Fatal(err)
	}
	first := object.Object{Kind: object.IntegerKind, Value: int64(1)}
	second := object.Object{Kind: object.IntegerKind, Value: int64(2)}
	if err := stack.Push(first); err != nil {
		t.Fatal(err)
	}
	if err := stack.Push(second); err != nil {
		t.Fatal(err)
	}
	if err := stack.Push(first); !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("Push overflow = %v", err)
	}
	if got, err := stack.Peek(0); err != nil || got.Value != int64(2) {
		t.Fatalf("Peek top = %#v, %v", got, err)
	}
	for _, depth := range []int{-1, stack.Len()} {
		if _, err := stack.Peek(depth); !errors.Is(err, ErrStackUnderflow) {
			t.Fatalf("Peek(%d) = %v, want ErrStackUnderflow", depth, err)
		}
		if stack.Len() != 2 {
			t.Fatalf("Peek(%d) changed stack length to %d", depth, stack.Len())
		}
		if got, err := stack.Peek(0); err != nil || got.Value != int64(2) {
			t.Fatalf("Peek(%d) changed stack top: got %#v, %v; want value 2", depth, got, err)
		}
	}
	if got, err := stack.At(0); err != nil || got.Value != int64(1) {
		t.Fatalf("At bottom index = %#v, %v", got, err)
	}
	if got := stack.values[len(stack.values)-1]; got.Value != int64(2) {
		t.Fatalf("At changed stack top: got %#v, want value 2", got)
	}
	if _, err := stack.At(-1); !errors.Is(err, ErrStackUnderflow) {
		t.Fatalf("At negative index = %v", err)
	}
	if got := stack.values[len(stack.values)-1]; got.Value != int64(2) {
		t.Fatalf("At negative index changed stack top: got %#v, want value 2", got)
	}
	if _, err := stack.At(2); !errors.Is(err, ErrStackUnderflow) {
		t.Fatalf("At out of range = %v", err)
	}
	if got, err := stack.Pop(); err != nil || got.Value != int64(2) {
		t.Fatalf("Pop = %#v, %v", got, err)
	}
	if got, err := stack.Pop(); err != nil || got.Value != int64(1) {
		t.Fatalf("Pop = %#v, %v", got, err)
	}
	if _, err := stack.Pop(); !errors.Is(err, ErrStackUnderflow) {
		t.Fatalf("Pop empty = %v", err)
	}
	for _, depth := range []int{0, -1} {
		if _, err := stack.Peek(depth); !errors.Is(err, ErrStackUnderflow) {
			t.Fatalf("Peek empty stack at depth %d = %v, want ErrStackUnderflow", depth, err)
		}
		if stack.Len() != 0 {
			t.Fatalf("Peek empty stack at depth %d changed length to %d", depth, stack.Len())
		}
	}
	if err := stack.Push(first); err != nil {
		t.Fatal(err)
	}
	if err := stack.Push(second); err != nil {
		t.Fatal(err)
	}
	backing := stack.values
	stack.Clear()
	if stack.Len() != 0 {
		t.Fatalf("Clear Len = %d", stack.Len())
	}
	for i, value := range backing {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Errorf("Clear retained backing slot %d: %#v", i, value)
		}
	}
}

func TestOperandStackInvalidCapacityAndNilReceiver(t *testing.T) {
	if _, err := NewOperandStack(-1); err == nil {
		t.Fatal("negative limit accepted")
	}
	var stack *OperandStack
	if stack.Len() != 0 || stack.Limit() != 0 {
		t.Fatal("nil stack accessors unexpected")
	}
	if err := stack.Push(object.Object{}); err == nil {
		t.Fatal("nil Push succeeded")
	}
	if _, err := stack.Pop(); err == nil {
		t.Fatal("nil Pop succeeded")
	}
	if _, err := stack.Peek(0); err == nil {
		t.Fatal("nil Peek succeeded")
	}
	if _, err := stack.At(0); err == nil {
		t.Fatal("nil At succeeded")
	}
}

func TestDictionaryStackPushPopAndShadowLookup(t *testing.T) {
	stack, err := NewDictionaryStack(2)
	if err != nil {
		t.Fatal(err)
	}
	key := object.Object{Kind: object.LiteralNameKind, Value: "x"}
	outer, _ := object.NewDictionary(2)
	inner, _ := object.NewDictionary(2)
	if err := outer.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}
	if err := inner.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(2)}); err != nil {
		t.Fatal(err)
	}
	if _, err := stack.Current(); !errors.Is(err, ErrEmptyDictStack) {
		t.Fatalf("Current empty = %v", err)
	}
	if err := stack.Push(outer); err != nil {
		t.Fatal(err)
	}
	if err := stack.Push(inner); err != nil {
		t.Fatal(err)
	}
	if err := stack.Push(outer); !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("Push overflow = %v", err)
	}
	if got, found, err := stack.Lookup(key); err != nil || !found || got.Value != int64(2) {
		t.Fatalf("Lookup shadowed = %#v, %v, %v", got, found, err)
	}
	if current, err := stack.Current(); err != nil || current != inner {
		t.Fatalf("Current = %p, %v", current, err)
	}
	backing := stack.values
	if popped, err := stack.Pop(); err != nil || popped != inner {
		t.Fatalf("Pop = %p, %v", popped, err)
	}
	if backing[1] != nil {
		t.Fatalf("Pop retained removed dictionary in backing slot: %p", backing[1])
	}
	if got, found, err := stack.Lookup(key); err != nil || !found || got.Value != int64(1) {
		t.Fatalf("Lookup outer = %#v, %v, %v", got, found, err)
	}
	if _, err := stack.Pop(); err != nil {
		t.Fatal(err)
	}
	if _, err := stack.Pop(); !errors.Is(err, ErrEmptyDictStack) {
		t.Fatalf("Pop empty = %v", err)
	}
	if err := stack.Push(nil); err == nil {
		t.Fatal("nil dictionary accepted")
	}
}

func TestDictionaryStackLookupMissingAndNilReceiver(t *testing.T) {
	stack, _ := NewDictionaryStack(1)
	key := object.Object{Kind: object.LiteralNameKind, Value: "missing"}
	if _, found, err := stack.Lookup(key); err != nil || found {
		t.Fatalf("Lookup missing = %v, %v", found, err)
	}
	if _, err := NewDictionaryStack(-1); err == nil {
		t.Fatal("negative limit accepted")
	}
	var nilStack *DictionaryStack
	if nilStack.Len() != 0 {
		t.Fatal("nil Len unexpected")
	}
	if err := nilStack.Push(nil); err == nil {
		t.Fatal("nil receiver Push succeeded")
	}
	if _, err := nilStack.Pop(); err == nil {
		t.Fatal("nil receiver Pop succeeded")
	}
	if _, err := nilStack.Current(); !errors.Is(err, ErrEmptyDictStack) {
		t.Fatalf("nil Current = %v", err)
	}
	if _, _, err := nilStack.Lookup(key); err == nil {
		t.Fatal("nil Lookup succeeded")
	}
	if _, found, err := nilStack.Find(key); err == nil || found {
		t.Fatalf("nil Find = found %v, err %v; want error and no match", found, err)
	}
}

func TestExecutionContextBudget(t *testing.T) {
	context, err := NewExecutionContext(3, 2, 2)
	if err != nil {
		t.Fatal(err)
	}
	if context.RemainingBudget() != 2 || context.Steps() != 0 {
		t.Fatal("initial budget state unexpected")
	}
	if err := context.Tick(); err != nil {
		t.Fatal(err)
	}
	if context.RemainingBudget() != 1 || context.Steps() != 1 {
		t.Fatal("budget after first tick unexpected")
	}
	if err := context.Tick(); err != nil {
		t.Fatal(err)
	}
	if context.RemainingBudget() != 0 || context.Steps() != 2 {
		t.Fatal("budget after second tick unexpected")
	}
	if err := context.Tick(); !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("exhausted Tick = %v", err)
	}
	if _, err := NewExecutionContext(-1, 1, 1); err == nil {
		t.Fatal("invalid operand limit accepted")
	}
	if _, err := NewExecutionContext(1, -1, 1); err == nil {
		t.Fatal("invalid dictionary limit accepted")
	}
	if _, err := NewExecutionContext(1, 1, 0); err != nil {
		t.Fatalf("zero budget context: %v", err)
	}
	var nilContext *ExecutionContext
	if nilContext.Steps() != 0 || nilContext.RemainingBudget() != 0 {
		t.Fatal("nil context accessors unexpected")
	}
	if err := nilContext.Tick(); err == nil {
		t.Fatal("nil context Tick succeeded")
	}
}

func TestExecutionContextOwnsIndependentStacks(t *testing.T) {
	first, err := NewExecutionContext(1, 1, 5)
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewExecutionContext(1, 1, 5)
	if err != nil {
		t.Fatal(err)
	}
	if err := first.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(9)}); err != nil {
		t.Fatal(err)
	}
	if first.OperandStack.Len() != 1 || second.OperandStack.Len() != 0 {
		t.Fatal("execution contexts share operand state")
	}
}

func TestDictionaryStackLookupPropagatesDictionaryKeyValidation(t *testing.T) {
	stack, err := NewDictionaryStack(1)
	if err != nil {
		t.Fatal(err)
	}
	dictionary, err := object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := stack.Push(dictionary); err != nil {
		t.Fatal(err)
	}
	invalidKey := object.Object{Kind: object.LiteralNameKind, Value: 123}
	if _, _, err := stack.Lookup(invalidKey); err == nil {
		t.Fatal("Lookup accepted malformed dictionary key")
	}
}

func TestZeroCapacityStacksRejectPush(t *testing.T) {
	operands, err := NewOperandStack(0)
	if err != nil {
		t.Fatal(err)
	}
	if err := operands.Push(object.Object{Kind: object.NullKind}); !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("zero-capacity operand Push = %v", err)
	}
	dictionaries, err := NewDictionaryStack(0)
	if err != nil {
		t.Fatal(err)
	}
	dictionary, _ := object.NewDictionary(0)
	if err := dictionaries.Push(dictionary); !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("zero-capacity dictionary Push = %v", err)
	}
}

func TestInterpreterDispatchesOperatorRegisteredDuringExecution(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(4, 4, 20)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}
	registered := false
	if err := registry.Register("register_late_operator", func(*ExecutionContext) error {
		if err := registry.Register("late_runtime_operator", func(c *ExecutionContext) error {
			return c.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(73)})
		}); err != nil {
			return err
		}
		registered = true
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	program := &object.Program{Objects: []object.Object{
		{Kind: object.NameKind, Value: "register_late_operator", Executable: true},
		{Kind: object.NameKind, Value: "late_runtime_operator", Executable: true},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute dynamic registration program: %v", err)
	}
	if !registered {
		t.Fatal("registration callback was not invoked")
	}
	got, err := context.OperandStack.Pop()
	if err != nil || got.Kind != object.IntegerKind || got.Value != int64(73) {
		t.Fatalf("late operator result = %#v, %v; want integer 73", got, err)
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("execution stack retained %d objects", interpreter.ExecutionStack.Len())
	}
	if context.ExecutionStack != nil {
		t.Fatal("context retained interpreter execution stack")
	}
}
func TestOperatorRegistryAndStackOperators(t *testing.T) {
	context, err := NewExecutionContext(8, 2, 20)
	if err != nil {
		t.Fatal(err)
	}
	registry := NewStandardOperatorRegistry()
	for _, name := range []string{"dup", "exch", "pop", "clear", "add", "sub", "mul", "div"} {
		if !registry.Has(name) {
			t.Fatalf("standard operator %q missing", name)
		}
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("dup", context); err != nil {
		t.Fatal(err)
	}
	if context.OperandStack.Len() != 2 {
		t.Fatalf("dup stack length = %d", context.OperandStack.Len())
	}
	if err := registry.Execute("exch", context); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("pop", context); err != nil {
		t.Fatal(err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("stack length after pop = %d", context.OperandStack.Len())
	}
	if err := registry.Execute("clear", context); err != nil {
		t.Fatal(err)
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("clear stack length = %d", context.OperandStack.Len())
	}
	if context.Steps() != 4 {
		t.Fatalf("operator steps = %d, want 4", context.Steps())
	}
}

func TestOperatorRegistryValidationAndExecutionBudget(t *testing.T) {
	if err := (*OperatorRegistry)(nil).Register("x", func(*ExecutionContext) error { return nil }); err == nil {
		t.Fatal("nil registry Register succeeded")
	}
	registry := NewOperatorRegistry()
	if err := registry.Register("", func(*ExecutionContext) error { return nil }); err == nil {
		t.Fatal("empty name accepted")
	}
	if err := registry.Register("x", nil); err == nil {
		t.Fatal("nil operator accepted")
	}
	if err := registry.Register("x", func(*ExecutionContext) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if err := registry.Register("x", func(*ExecutionContext) error { return nil }); err == nil {
		t.Fatal("duplicate operator accepted")
	}
	context, _ := NewExecutionContext(1, 1, 1)
	if err := registry.Execute("missing", context); err == nil {
		t.Fatal("unknown operator accepted")
	}
	if context.Steps() != 0 {
		t.Fatal("unknown operator consumed execution budget")
	}
	if err := registry.Execute("x", context); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("x", context); !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("budget exhausted Execute = %v", err)
	}
	if err := registry.Execute("x", nil); err == nil {
		t.Fatal("nil context accepted")
	}
	if err := (*OperatorRegistry)(nil).Execute("x", context); err == nil {
		t.Fatal("nil registry Execute succeeded")
	}
}

func TestNumericOperatorsPreserveIntegerAndPromoteOverflow(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, _ := NewExecutionContext(4, 1, 10)
	push := func(value object.Object) {
		t.Helper()
		if err := context.OperandStack.Push(value); err != nil {
			t.Fatal(err)
		}
	}
	push(object.Object{Kind: object.IntegerKind, Value: int64(7)})
	push(object.Object{Kind: object.IntegerKind, Value: int64(5)})
	if err := registry.Execute("add", context); err != nil {
		t.Fatal(err)
	}
	got, _ := context.OperandStack.Peek(0)
	if got.Kind != object.IntegerKind || got.Value != int64(12) {
		t.Fatalf("7 + 5 = %#v", got)
	}

	context.OperandStack.Clear()
	push(object.Object{Kind: object.IntegerKind, Value: int64(math.MaxInt64)})
	push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
	if err := registry.Execute("add", context); err != nil {
		t.Fatal(err)
	}
	got, _ = context.OperandStack.Peek(0)
	if got.Kind != object.RealKind {
		t.Fatalf("overflow result kind = %v", got.Kind)
	}

	context.OperandStack.Clear()
	push(object.Object{Kind: object.IntegerKind, Value: int64(9)})
	push(object.Object{Kind: object.IntegerKind, Value: int64(2)})
	if err := registry.Execute("div", context); err != nil {
		t.Fatal(err)
	}
	got, _ = context.OperandStack.Peek(0)
	if got.Kind != object.RealKind || got.Value != float64(4.5) {
		t.Fatalf("9 / 2 = %#v", got)
	}

	context.OperandStack.Clear()
	push(object.Object{Kind: object.IntegerKind, Value: int64(9)})
	push(object.Object{Kind: object.IntegerKind, Value: int64(0)})
	if err := registry.Execute("div", context); err == nil {
		t.Fatal("division by zero succeeded")
	}
	if context.OperandStack.Len() != 2 {
		t.Fatal("division error mutated operand stack")
	}
}

func TestNumericOperatorsRejectInvalidOperandsWithoutMutation(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, _ := NewExecutionContext(3, 1, 20)
	_ = context.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: true})
	_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
	if err := registry.Execute("add", context); err == nil {
		t.Fatal("add accepted boolean operand")
	}
	if context.OperandStack.Len() != 2 {
		t.Fatal("type error mutated operand stack")
	}
	if err := registry.Execute("sub", context); err == nil {
		t.Fatal("sub accepted boolean operand")
	}
	if err := registry.Execute("mul", context); err == nil {
		t.Fatal("mul accepted boolean operand")
	}
	if err := registry.Execute("div", context); err == nil {
		t.Fatal("div accepted boolean operand")
	}
	context.OperandStack.Clear()
	if err := registry.Execute("dup", context); !errors.Is(err, ErrStackUnderflow) {
		t.Fatalf("dup empty = %v", err)
	}
	if err := registry.Execute("exch", context); !errors.Is(err, ErrStackUnderflow) {
		t.Fatalf("exch empty = %v", err)
	}
	if err := registry.Execute("pop", context); !errors.Is(err, ErrStackUnderflow) {
		t.Fatalf("pop empty = %v", err)
	}
}

func TestBinaryArithmeticRejectsNonFiniteOperandsWithoutMutation(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, number := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		for _, operator := range []string{"add", "sub", "mul", "div"} {
			t.Run(fmt.Sprintf("%s/%v", operator, number), func(t *testing.T) {
				context, _ := NewExecutionContext(4, 2, 100)
				left := object.Object{Kind: object.IntegerKind, Value: int64(1)}
				right := object.Object{Kind: object.RealKind, Value: number}
				_ = context.OperandStack.Push(left)
				_ = context.OperandStack.Push(right)
				if err := registry.Execute(operator, context); err == nil {
					t.Fatalf("%s accepted non-finite real operand %v", operator, number)
				}
				if context.OperandStack.Len() != 2 {
					t.Fatalf("%s consumed operands after rejecting %v", operator, number)
				}
				gotLeft, _ := context.OperandStack.Peek(1)
				gotRight, _ := context.OperandStack.Peek(0)
				if gotLeft.Kind != left.Kind || gotLeft.Value != left.Value || gotRight.Kind != right.Kind {
					t.Fatalf("%s changed operands after failure: %#v %#v", operator, gotLeft, gotRight)
				}
			})
		}
	}
}

func TestBinaryArithmeticRejectsNonFiniteResultsWithoutMutation(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name, operator string
		left, right    float64
	}{
		{"addition overflow", "add", math.MaxFloat64, math.MaxFloat64},
		{"subtraction overflow", "sub", math.MaxFloat64, -math.MaxFloat64},
		{"multiplication overflow", "mul", math.MaxFloat64, 2},
		{"division overflow", "div", math.MaxFloat64, math.SmallestNonzeroFloat64},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, _ := NewExecutionContext(4, 2, 100)
			_ = context.OperandStack.Push(object.Object{Kind: object.RealKind, Value: test.left})
			_ = context.OperandStack.Push(object.Object{Kind: object.RealKind, Value: test.right})
			if err := registry.Execute(test.operator, context); err == nil {
				t.Fatalf("%s accepted non-finite result", test.operator)
			}
			if context.OperandStack.Len() != 2 {
				t.Fatalf("%s consumed operands after overflow", test.operator)
			}
		})
	}
}

func TestNumericSubtractionMultiplicationAndMixedOperands(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, test := range []struct {
		name     string
		operator string
		left     object.Object
		right    object.Object
		want     float64
		wantKind object.Kind
	}{
		{"sub", "sub", object.Object{Kind: object.IntegerKind, Value: int64(9)}, object.Object{Kind: object.IntegerKind, Value: int64(4)}, 5, object.IntegerKind},
		{"mul", "mul", object.Object{Kind: object.IntegerKind, Value: int64(6)}, object.Object{Kind: object.IntegerKind, Value: int64(7)}, 42, object.IntegerKind},
		{"mixed-add", "add", object.Object{Kind: object.IntegerKind, Value: int64(2)}, object.Object{Kind: object.RealKind, Value: float64(0.5)}, 2.5, object.RealKind},
	} {
		t.Run(test.name, func(t *testing.T) {
			context, err := NewExecutionContext(2, 1, 2)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(test.left); err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(test.right); err != nil {
				t.Fatal(err)
			}
			if err := registry.Execute(test.operator, context); err != nil {
				t.Fatal(err)
			}
			got, err := context.OperandStack.Peek(0)
			if err != nil {
				t.Fatal(err)
			}
			if got.Kind != test.wantKind {
				t.Fatalf("result kind = %v, want %v", got.Kind, test.wantKind)
			}
			if got.Kind == object.IntegerKind {
				if got.Value.(int64) != int64(test.want) {
					t.Fatalf("result = %v, want %v", got.Value, test.want)
				}
			} else if got.Value.(float64) != test.want {
				t.Fatalf("result = %v, want %v", got.Value, test.want)
			}
		})
	}
}

func TestInterpreterKeepsProcedureLiteralUntilExec(t *testing.T) {
	context, _ := NewExecutionContext(8, 2, 20)
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 8)
	if err != nil {
		t.Fatal(err)
	}
	procedure := object.Object{Kind: object.ProcedureKind, Executable: true, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(2)},
		{Kind: object.IntegerKind, Value: int64(3)},
		{Kind: object.NameKind, Value: "add", Executable: true},
	}}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{procedure}}); err != nil {
		t.Fatal(err)
	}
	got, err := context.OperandStack.Peek(0)
	if err != nil || got.Kind != object.ProcedureKind {
		t.Fatalf("procedure literal = %#v, %v", got, err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("operand depth before exec = %d", context.OperandStack.Len())
	}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{{Kind: object.NameKind, Value: "exec", Executable: true}}}); err != nil {
		t.Fatal(err)
	}
	result, err := context.OperandStack.Pop()
	if err != nil || result.Kind != object.IntegerKind || result.Value != int64(5) {
		t.Fatalf("exec result = %#v, %v", result, err)
	}
}

func TestInterpreterResolvesDictionaryNamesAndPreservesLiteralNames(t *testing.T) {
	context, _ := NewExecutionContext(8, 2, 20)
	dictionary, _ := object.NewDictionary(2)
	key := object.Object{Kind: object.LiteralNameKind, Value: "answer"}
	value := object.Object{Kind: object.IntegerKind, Value: int64(42)}
	if err := dictionary.Put(key, value); err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(dictionary); err != nil {
		t.Fatal(err)
	}
	interpreter, _ := NewInterpreter(context, NewStandardOperatorRegistry(), 8)
	program := &object.Program{Objects: []object.Object{
		{Kind: object.NameKind, Value: "answer", Executable: true},
		{Kind: object.LiteralNameKind, Value: "answer"},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatal(err)
	}
	if got, _ := context.OperandStack.Pop(); got.Kind != object.LiteralNameKind || got.Value != "answer" {
		t.Fatalf("literal name = %#v", got)
	}
	if got, _ := context.OperandStack.Pop(); got.Kind != object.IntegerKind || got.Value != int64(42) {
		t.Fatalf("resolved name = %#v", got)
	}
}

func TestInterpreterReportsUndefinedNamesAndBudgetExhaustion(t *testing.T) {
	context, _ := NewExecutionContext(4, 1, 4)
	interpreter, _ := NewInterpreter(context, NewStandardOperatorRegistry(), 4)
	err := interpreter.Execute(&object.Program{Objects: []object.Object{{Kind: object.NameKind, Value: "missing", Executable: true}}})
	if !errors.Is(err, ErrUndefinedName) {
		t.Fatalf("undefined name error = %v", err)
	}

	context, _ = NewExecutionContext(4, 1, 1)
	interpreter, _ = NewInterpreter(context, NewStandardOperatorRegistry(), 4)
	err = interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.IntegerKind, Value: int64(2)},
	}})
	if !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("budget error = %v", err)
	}
}

func TestExecutionStackCapacityAndClear(t *testing.T) {
	stack, err := NewExecutionStack(1)
	if err != nil {
		t.Fatal(err)
	}
	value := object.Object{Kind: object.IntegerKind, Value: int64(7)}
	if err := stack.Push(value); err != nil {
		t.Fatal(err)
	}
	if err := stack.Push(value); !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("Push overflow = %v", err)
	}
	if got, err := stack.Pop(); err != nil || got.Value != int64(7) {
		t.Fatalf("Pop = %#v, %v", got, err)
	}
	if _, err := stack.Pop(); !errors.Is(err, ErrStackUnderflow) {
		t.Fatalf("Pop empty = %v", err)
	}
	stack.Clear()
	if stack.Len() != 0 {
		t.Fatal("Clear did not empty stack")
	}
	if _, err := NewExecutionStack(-1); err == nil {
		t.Fatal("negative execution limit accepted")
	}
	var nilStack *ExecutionStack
	if nilStack.Len() != 0 {
		t.Fatal("nil Len unexpected")
	}
	if err := nilStack.Push(value); err == nil {
		t.Fatal("nil Push succeeded")
	}
	if _, err := nilStack.Pop(); err == nil {
		t.Fatal("nil Pop succeeded")
	}
}

func TestDictionaryOperatorsDefineAndLoadNames(t *testing.T) {
	context, _ := NewExecutionContext(8, 4, 30)
	dictionary, _ := object.NewDictionary(4)
	if err := context.DictionaryStack.Push(dictionary); err != nil {
		t.Fatal(err)
	}
	registry := NewStandardOperatorRegistry()
	if err := context.OperandStack.Push(object.Object{Kind: object.LiteralNameKind, Value: "answer"}); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(42)}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("def", context); err != nil {
		t.Fatal(err)
	}
	if context.OperandStack.Len() != 0 {
		t.Fatal("def did not consume key and value")
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.LiteralNameKind, Value: "answer"}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("load", context); err != nil {
		t.Fatal(err)
	}
	got, err := context.OperandStack.Pop()
	if err != nil || got.Kind != object.IntegerKind || got.Value != int64(42) {
		t.Fatalf("load result = %#v, %v", got, err)
	}
}

func TestDictionaryOperatorsCreateBeginCurrentAndEnd(t *testing.T) {
	context, _ := NewExecutionContext(8, 2, 30)
	registry := NewStandardOperatorRegistry()
	if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(3)}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("dict", context); err != nil {
		t.Fatal(err)
	}
	dictObject, _ := context.OperandStack.Peek(0)
	dictionary, ok := dictObject.Value.(*object.Dictionary)
	if dictObject.Kind != object.DictionaryKind || !ok || dictionary.Capacity() != 3 {
		t.Fatalf("dict result = %#v", dictObject)
	}
	if err := registry.Execute("begin", context); err != nil {
		t.Fatal(err)
	}
	if context.DictionaryStack.Len() != 1 {
		t.Fatalf("dictionary depth = %d", context.DictionaryStack.Len())
	}
	if err := registry.Execute("currentdict", context); err != nil {
		t.Fatal(err)
	}
	if got, _ := context.OperandStack.Pop(); got.Value != dictionary {
		t.Fatalf("currentdict = %#v", got)
	}
	if err := registry.Execute("end", context); err != nil {
		t.Fatal(err)
	}
	if context.DictionaryStack.Len() != 0 {
		t.Fatal("end did not pop dictionary")
	}
	if err := registry.Execute("end", context); !errors.Is(err, ErrEmptyDictStack) {
		t.Fatalf("end empty = %v", err)
	}
}

func TestDictionaryOperatorsRejectInvalidInputWithoutConsumingOperands(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, _ := NewExecutionContext(4, 1, 20)
	if err := context.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: true}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("dict", context); err == nil {
		t.Fatal("dict accepted boolean capacity")
	}
	if context.OperandStack.Len() != 1 {
		t.Fatal("invalid dict changed operand stack")
	}
	context.OperandStack.Clear()
	if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(7)}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("def", context); !errors.Is(err, ErrStackUnderflow) {
		t.Fatalf("def underflow = %v", err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatal("def underflow changed operand stack")
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(8)}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("def", context); err == nil {
		t.Fatal("def accepted non-name key")
	}
	if context.OperandStack.Len() != 2 {
		t.Fatal("invalid def changed operand stack")
	}
	context.OperandStack.Clear()
	if err := registry.Execute("begin", context); !errors.Is(err, ErrStackUnderflow) {
		t.Fatalf("begin underflow = %v", err)
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("begin", context); err == nil {
		t.Fatal("begin accepted integer")
	}
	if context.OperandStack.Len() != 1 {
		t.Fatal("invalid begin changed operand stack")
	}
}

func TestStoreUpdatesNearestDefinitionAndDefinesMissingKey(t *testing.T) {
	context, _ := NewExecutionContext(12, 4, 40)
	outer, _ := object.NewDictionary(4)
	inner, _ := object.NewDictionary(4)
	key := object.Object{Kind: object.LiteralNameKind, Value: "count"}
	if err := outer.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(outer); err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(inner); err != nil {
		t.Fatal(err)
	}
	registry := NewStandardOperatorRegistry()
	if err := context.OperandStack.Push(key); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(2)}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("store", context); err != nil {
		t.Fatal(err)
	}
	if got, found, _ := outer.Get(key); !found || got.Value != int64(2) {
		t.Fatalf("outer stored value = %#v, found %v", got, found)
	}
	if inner.Len() != 0 {
		t.Fatal("store shadowed an existing outer definition")
	}

	newKey := object.Object{Kind: object.StringKind, Value: "new"}
	if err := context.OperandStack.Push(newKey); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: true}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("store", context); err != nil {
		t.Fatal(err)
	}
	if got, found, _ := inner.Get(newKey); !found || got.Value != true {
		t.Fatalf("inner stored value = %#v, found %v", got, found)
	}
}

func TestWhereReturnsNearestDictionaryOrFalse(t *testing.T) {
	context, _ := NewExecutionContext(8, 3, 30)
	outer, _ := object.NewDictionary(2)
	inner, _ := object.NewDictionary(2)
	key := object.Object{Kind: object.LiteralNameKind, Value: "x"}
	if err := outer.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}
	if err := inner.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(2)}); err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(outer); err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(inner); err != nil {
		t.Fatal(err)
	}
	registry := NewStandardOperatorRegistry()
	if err := context.OperandStack.Push(key); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("where", context); err != nil {
		t.Fatal(err)
	}
	truth, _ := context.OperandStack.Pop()
	dictObject, _ := context.OperandStack.Pop()
	if truth.Kind != object.BooleanKind || truth.Value != true || dictObject.Value != inner {
		t.Fatalf("where result = %#v %#v", dictObject, truth)
	}
	missing := object.Object{Kind: object.LiteralNameKind, Value: "missing"}
	if err := context.OperandStack.Push(missing); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("where", context); err != nil {
		t.Fatal(err)
	}
	if got, _ := context.OperandStack.Pop(); got.Kind != object.BooleanKind || got.Value != false {
		t.Fatalf("missing where result = %#v", got)
	}
}

func TestInterpreterDictionaryDefinitionShadowsBuiltinOperator(t *testing.T) {
	context, _ := NewExecutionContext(8, 2, 30)
	dictionary, _ := object.NewDictionary(4)
	if err := context.DictionaryStack.Push(dictionary); err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 8)
	if err != nil {
		t.Fatal(err)
	}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.LiteralNameKind, Value: "add"},
		{Kind: object.IntegerKind, Value: int64(99)},
		{Kind: object.NameKind, Value: "def", Executable: true},
		{Kind: object.NameKind, Value: "add", Executable: true},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatal(err)
	}
	got, err := context.OperandStack.Pop()
	if err != nil || got.Kind != object.IntegerKind || got.Value != int64(99) {
		t.Fatalf("shadowed add = %#v, %v", got, err)
	}
}

func TestInterpreterBootstrapsSystemAndUserDictionaries(t *testing.T) {
	context, err := NewExecutionContext(12, 2, 40)
	if err != nil {
		t.Fatal(err)
	}
	registry := NewStandardOperatorRegistry()
	interpreter, err := NewInterpreter(context, registry, 16)
	if err != nil {
		t.Fatal(err)
	}
	if context.DictionaryStack.Len() != 2 {
		t.Fatalf("dictionary depth = %d, want 2", context.DictionaryStack.Len())
	}
	if context.SystemDictionary == nil || context.UserDictionary == nil {
		t.Fatal("standard dictionaries were not initialized")
	}
	if current, _ := context.DictionaryStack.Current(); current != context.UserDictionary {
		t.Fatal("userdict is not the top dictionary")
	}
	key := object.Object{Kind: object.LiteralNameKind, Value: "add"}
	if value, found, err := context.SystemDictionary.Get(key); err != nil || !found || value.Kind != object.OperatorKind || value.Value != "add" {
		t.Fatalf("systemdict add = %#v, found %v, err %v", value, found, err)
	}
	if context.UserDictionary.Len() != 0 {
		t.Fatalf("new userdict entries = %d", context.UserDictionary.Len())
	}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(4)},
		{Kind: object.IntegerKind, Value: int64(5)},
		{Kind: object.NameKind, Value: "add", Executable: true},
	}}); err != nil {
		t.Fatal(err)
	}
	if got, _ := context.OperandStack.Pop(); got.Kind != object.IntegerKind || got.Value != int64(9) {
		t.Fatalf("builtin add = %#v", got)
	}
}

func TestSystemdictAndUserdictOperatorsExposeInitializedDictionaries(t *testing.T) {
	context, _ := NewExecutionContext(8, 2, 30)
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 8)
	if err != nil {
		t.Fatal(err)
	}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.NameKind, Value: "systemdict", Executable: true},
		{Kind: object.NameKind, Value: "userdict", Executable: true},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatal(err)
	}
	user, _ := context.OperandStack.Pop()
	system, _ := context.OperandStack.Pop()
	if user.Kind != object.DictionaryKind || user.Value != context.UserDictionary {
		t.Fatalf("userdict result = %#v", user)
	}
	if system.Kind != object.DictionaryKind || system.Value != context.SystemDictionary {
		t.Fatalf("systemdict result = %#v", system)
	}
}

func TestInterpreterInitializesDictionariesOnlyForEmptyStackWithCapacity(t *testing.T) {
	context, _ := NewExecutionContext(4, 1, 10)
	if _, err := NewInterpreter(context, NewStandardOperatorRegistry(), 4); err != nil {
		t.Fatal(err)
	}
	if context.SystemDictionary != nil || context.UserDictionary != nil || context.DictionaryStack.Len() != 0 {
		t.Fatal("bootstrap should be skipped when dictionary stack cannot hold both standard dictionaries")
	}
	custom, _ := NewExecutionContext(4, 2, 10)
	dictionary, _ := object.NewDictionary(2)
	if err := custom.DictionaryStack.Push(dictionary); err != nil {
		t.Fatal(err)
	}
	if _, err := NewInterpreter(custom, NewStandardOperatorRegistry(), 4); err != nil {
		t.Fatal(err)
	}
	if custom.SystemDictionary != nil || custom.DictionaryStack.Len() != 1 {
		t.Fatal("custom dictionary stack was unexpectedly replaced")
	}
}

func TestInterpreterExecutesProcedureResolvedFromDictionary(t *testing.T) {
	context, _ := NewExecutionContext(8, 2, 30)
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 8)
	if err != nil {
		t.Fatal(err)
	}
	procedure := object.Object{Kind: object.ProcedureKind, Executable: true, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(6)},
		{Kind: object.IntegerKind, Value: int64(7)},
		{Kind: object.NameKind, Value: "mul", Executable: true},
	}}
	key := object.Object{Kind: object.LiteralNameKind, Value: "product"}
	if err := context.UserDictionary.Put(key, procedure); err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{{Kind: object.NameKind, Value: "product", Executable: true}}}); err != nil {
		t.Fatal(err)
	}
	if got, _ := context.OperandStack.Pop(); got.Kind != object.IntegerKind || got.Value != int64(42) {
		t.Fatalf("dictionary procedure result = %#v", got)
	}
}

func TestBindRecursivelyReplacesOperatorNamesOnly(t *testing.T) {
	context, _ := NewExecutionContext(8, 2, 40)
	registry := NewStandardOperatorRegistry()
	interpreter, err := NewInterpreter(context, registry, 12)
	if err != nil {
		t.Fatal(err)
	}
	procedure := object.Object{Kind: object.ProcedureKind, Executable: true, Children: []object.Object{
		{Kind: object.NameKind, Value: "add", Executable: true},
		{Kind: object.LiteralNameKind, Value: "add"},
		{Kind: object.NameKind, Value: "notDefined", Executable: true},
		{Kind: object.ProcedureKind, Executable: true, Children: []object.Object{
			{Kind: object.NameKind, Value: "mul", Executable: true},
		}},
	}}
	if err := context.OperandStack.Push(procedure); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("bind", context); err != nil {
		t.Fatal(err)
	}
	bound, _ := context.OperandStack.Pop()
	if bound.Children[0].Kind != object.OperatorKind || bound.Children[0].Value != "add" {
		t.Fatalf("add was not bound: %#v", bound.Children[0])
	}
	if bound.Children[1].Kind != object.LiteralNameKind {
		t.Fatalf("literal name changed: %#v", bound.Children[1])
	}
	if bound.Children[2].Kind != object.NameKind || bound.Children[2].Value != "notDefined" {
		t.Fatalf("unresolved name changed: %#v", bound.Children[2])
	}
	nested := bound.Children[3]
	if nested.Children[0].Kind != object.OperatorKind || nested.Children[0].Value != "mul" {
		t.Fatalf("nested mul was not bound: %#v", nested.Children[0])
	}

	// A later user definition must not replace the already-bound operator.
	if err := context.UserDictionary.Put(object.Object{Kind: object.LiteralNameKind, Value: "add"}, object.Object{Kind: object.IntegerKind, Value: int64(99)}); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(2)}); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(3)}); err != nil {
		t.Fatal(err)
	}
	boundOperator := object.Object{Kind: object.ProcedureKind, Children: []object.Object{bound.Children[0]}}
	if err := context.OperandStack.Push(boundOperator); err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{{Kind: object.NameKind, Value: "exec", Executable: true}}}); err != nil {
		t.Fatal(err)
	}
	if got, _ := context.OperandStack.Pop(); got.Kind != object.IntegerKind || got.Value != int64(5) {
		t.Fatalf("bound operator was shadowed: %#v", got)
	}
}

func TestExecPreservesProcedureWhenExecutionStackCapacityIsInsufficient(t *testing.T) {
	context, _ := NewExecutionContext(8, 2, 20)
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1)
	if err != nil {
		t.Fatal(err)
	}
	procedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.IntegerKind, Value: int64(2)},
	}}
	if err := context.OperandStack.Push(procedure); err != nil {
		t.Fatal(err)
	}
	err = interpreter.Execute(&object.Program{Objects: []object.Object{{Kind: object.NameKind, Value: "exec", Executable: true}}})
	if !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("exec overflow = %v", err)
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != object.ProcedureKind {
		t.Fatalf("procedure operand was consumed on failure: %#v, %v", got, peekErr)
	}
}

func TestInterpreterExecutesExecutableArrayAndLeavesLiteralArrayAsOperand(t *testing.T) {
	context, _ := NewExecutionContext(8, 2, 30)
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 8)
	if err != nil {
		t.Fatal(err)
	}
	executable := object.Object{Kind: object.ArrayKind, Executable: true, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(8)},
		{Kind: object.IntegerKind, Value: int64(9)},
		{Kind: object.NameKind, Value: "add", Executable: true},
	}}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{executable}}); err != nil {
		t.Fatal(err)
	}
	if got, _ := context.OperandStack.Pop(); got.Kind != object.IntegerKind || got.Value != int64(17) {
		t.Fatalf("executable array result = %#v", got)
	}
	literal := object.Object{Kind: object.ArrayKind, Children: []object.Object{{Kind: object.IntegerKind, Value: int64(1)}}}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{literal}}); err != nil {
		t.Fatal(err)
	}
	if got, _ := context.OperandStack.Pop(); got.Kind != object.ArrayKind || got.Executable {
		t.Fatalf("literal array result = %#v", got)
	}
}

func TestBindRejectsNonProcedureWithoutConsumingOperand(t *testing.T) {
	context, _ := NewExecutionContext(4, 2, 10)
	registry := NewStandardOperatorRegistry()
	value := object.Object{Kind: object.IntegerKind, Value: int64(12)}
	if err := context.OperandStack.Push(value); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("bind", context); err == nil {
		t.Fatal("bind accepted a non-procedure")
	}
	if got, err := context.OperandStack.Peek(0); err != nil || got.Kind != value.Kind || got.Value != value.Value {
		t.Fatalf("bind changed operand on failure: %#v, %v", got, err)
	}
}

func TestConditionalOperatorsSelectExpectedProcedure(t *testing.T) {
	for _, test := range []struct {
		name      string
		condition bool
		want      int64
	}{
		{name: "true branch", condition: true, want: 11},
		{name: "false branch", condition: false, want: 22},
	} {
		t.Run(test.name, func(t *testing.T) {
			context, _ := NewExecutionContext(8, 2, 40)
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 16)
			if err != nil {
				t.Fatal(err)
			}
			program := &object.Program{Objects: []object.Object{
				{Kind: object.BooleanKind, Value: test.condition},
				{Kind: object.ProcedureKind, Children: []object.Object{{Kind: object.IntegerKind, Value: int64(11)}}},
				{Kind: object.ProcedureKind, Children: []object.Object{{Kind: object.IntegerKind, Value: int64(22)}}},
				{Kind: object.NameKind, Value: "ifelse", Executable: true},
			}}
			if err := interpreter.Execute(program); err != nil {
				t.Fatal(err)
			}
			if got, _ := context.OperandStack.Pop(); got.Kind != object.IntegerKind || got.Value != test.want {
				t.Fatalf("branch result = %#v, want %d", got, test.want)
			}
		})
	}
}

func TestIfSkipsFalseProcedureAndExecutesTrueProcedure(t *testing.T) {
	for _, condition := range []bool{false, true} {
		context, _ := NewExecutionContext(8, 2, 30)
		interpreter, _ := NewInterpreter(context, NewStandardOperatorRegistry(), 8)
		procedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{{Kind: object.IntegerKind, Value: int64(7)}}}
		if err := interpreter.Execute(&object.Program{Objects: []object.Object{
			{Kind: object.BooleanKind, Value: condition}, procedure, {Kind: object.NameKind, Value: "if", Executable: true},
		}}); err != nil {
			t.Fatal(err)
		}
		if condition {
			if got, _ := context.OperandStack.Pop(); got.Kind != object.IntegerKind || got.Value != int64(7) {
				t.Fatalf("true if result = %#v", got)
			}
		} else if context.OperandStack.Len() != 0 {
			t.Fatalf("false if changed operand stack")
		}
	}
}

func TestRepeatRunsProcedureExactNumberOfTimesAndZeroTimes(t *testing.T) {
	for _, count := range []int64{0, 1, 4} {
		context, _ := NewExecutionContext(8, 2, 100)
		interpreter, _ := NewInterpreter(context, NewStandardOperatorRegistry(), 16)
		procedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.IntegerKind, Value: int64(1)},
			{Kind: object.NameKind, Value: "add", Executable: true},
		}}
		program := &object.Program{Objects: []object.Object{
			{Kind: object.IntegerKind, Value: int64(0)},
			{Kind: object.IntegerKind, Value: count},
			procedure,
			{Kind: object.NameKind, Value: "repeat", Executable: true},
		}}
		if err := interpreter.Execute(program); err != nil {
			t.Fatalf("count %d: %v", count, err)
		}
		if got, _ := context.OperandStack.Pop(); got.Kind != object.IntegerKind || got.Value != count {
			t.Fatalf("count %d result = %#v", count, got)
		}
	}
}

func TestLoopExitAndNestedLoopExitTargetInnermostLoop(t *testing.T) {
	context, _ := NewExecutionContext(8, 2, 100)
	interpreter, _ := NewInterpreter(context, NewStandardOperatorRegistry(), 24)
	inner := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.NameKind, Value: "add", Executable: true},
		{Kind: object.NameKind, Value: "exit", Executable: true},
	}}
	outer := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		inner, {Kind: object.NameKind, Value: "loop", Executable: true},
		{Kind: object.NameKind, Value: "exit", Executable: true},
	}}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(0)}, outer, {Kind: object.NameKind, Value: "loop", Executable: true},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatal(err)
	}
	if got, _ := context.OperandStack.Pop(); got.Kind != object.IntegerKind || got.Value != int64(1) {
		t.Fatalf("nested loop result = %#v", got)
	}
}

func TestStoppedCatchesStopAndReturnsFalseOnNormalCompletion(t *testing.T) {
	for _, stop := range []bool{false, true} {
		context, _ := NewExecutionContext(8, 2, 40)
		interpreter, _ := NewInterpreter(context, NewStandardOperatorRegistry(), 12)
		children := []object.Object{{Kind: object.IntegerKind, Value: int64(9)}}
		if stop {
			children = append(children, object.Object{Kind: object.NameKind, Value: "stop", Executable: true})
		}
		procedure := object.Object{Kind: object.ProcedureKind, Children: children}
		if err := interpreter.Execute(&object.Program{Objects: []object.Object{procedure, {Kind: object.NameKind, Value: "stopped", Executable: true}}}); err != nil {
			t.Fatal(err)
		}
		result, _ := context.OperandStack.Pop()
		want := stop
		if result.Kind != object.BooleanKind || result.Value != want {
			t.Fatalf("stopped result = %#v, want %v", result, want)
		}
		// stop unwinds pending execution work, but PostScript explicitly
		// preserves operand-stack values produced before the stop.
		if got, _ := context.OperandStack.Pop(); got.Kind != object.IntegerKind || got.Value != int64(9) {
			t.Fatalf("stopped body operand = %#v, want preserved integer 9", got)
		}
	}
}

func TestNestedStoppedScopesCatchStopAtInnermostBoundary(t *testing.T) {
	context, err := NewExecutionContext(12, 2, 100)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil {
		t.Fatal(err)
	}
	inner := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.NameKind, Value: "stop", Executable: true},
		{Kind: object.IntegerKind, Value: int64(2)},
	}}
	outer := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		inner,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
	}}
	program := &object.Program{Objects: []object.Object{
		outer,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatal(err)
	}
	want := []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.BooleanKind, Value: true},
		{Kind: object.BooleanKind, Value: false},
	}
	if context.OperandStack.Len() != len(want) {
		t.Fatalf("nested stopped operand depth = %d, want %d", context.OperandStack.Len(), len(want))
	}
	for depth := 0; depth < len(want); depth++ {
		got, peekErr := context.OperandStack.Peek(len(want) - 1 - depth)
		if peekErr != nil || got.Kind != want[depth].Kind || got.Value != want[depth].Value {
			t.Fatalf("nested stopped result %d = %#v, %v; want %#v", depth, got, peekErr, want[depth])
		}
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("nested stopped left execution entries: %d", interpreter.ExecutionStack.Len())
	}
}

func TestStopInsideStoppedPreservesEnclosingRepeatScope(t *testing.T) {
	context, err := NewExecutionContext(16, 2, 120)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 40)
	if err != nil {
		t.Fatal(err)
	}
	stoppedBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "stop", Executable: true},
	}}
	repeatBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		stoppedBody,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.NameKind, Value: "pop", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.NameKind, Value: "add", Executable: true},
	}}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(0)},
		{Kind: object.IntegerKind, Value: int64(2)},
		repeatBody,
		{Kind: object.NameKind, Value: "repeat", Executable: true},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatal(err)
	}
	want := []object.Object{
		{Kind: object.IntegerKind, Value: int64(2)},
	}
	if context.OperandStack.Len() != len(want) {
		t.Fatalf("operand depth after stopped repeat = %d, want %d", context.OperandStack.Len(), len(want))
	}
	for depth := 0; depth < len(want); depth++ {
		got, peekErr := context.OperandStack.Peek(len(want) - 1 - depth)
		if peekErr != nil || got.Kind != want[depth].Kind || got.Value != want[depth].Value {
			t.Fatalf("stopped repeat result %d = %#v, %v; want %#v", depth, got, peekErr, want[depth])
		}
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("stopped repeat left execution entries: %d", interpreter.ExecutionStack.Len())
	}
}

func TestStoppedExecutionErrorClearsScopeAndRestoresPreviousExecutionStack(t *testing.T) {
	context, _ := NewExecutionContext(8, 2, 30)
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 12)
	if err != nil {
		t.Fatal(err)
	}
	previousStack, err := NewExecutionStack(2)
	if err != nil {
		t.Fatal(err)
	}
	context.ExecutionStack = previousStack
	procedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(7)},
		{Kind: object.NameKind, Value: "undefined_inside_stopped", Executable: true},
	}}
	program := &object.Program{Objects: []object.Object{procedure, {Kind: object.NameKind, Value: "stopped", Executable: true}}}
	err = interpreter.Execute(program)
	if !errors.Is(err, ErrUndefinedName) {
		t.Fatalf("stopped body error = %v", err)
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("execution stack retained scope state after error: depth %d", interpreter.ExecutionStack.Len())
	}
	if context.ExecutionStack != previousStack {
		t.Fatal("execution context did not restore the previous execution stack")
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("operand stack depth after body error = %d, want 1", context.OperandStack.Len())
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != object.IntegerKind || got.Value != int64(7) {
		t.Fatalf("operand side effect before error = %#v, %v", got, peekErr)
	}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{{Kind: object.IntegerKind, Value: int64(11)}}}); err != nil {
		t.Fatalf("interpreter could not be reused after stopped body error: %v", err)
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Value != int64(11) {
		t.Fatalf("interpreter reuse result = %#v, %v", got, peekErr)
	}
}

func TestControlOperatorsRejectInvalidOperandsWithoutConsumingThem(t *testing.T) {
	cases := []struct {
		name     string
		operands []object.Object
	}{
		{name: "if condition", operands: []object.Object{{Kind: object.IntegerKind, Value: int64(1)}, {Kind: object.ProcedureKind}}},
		{name: "if procedure", operands: []object.Object{{Kind: object.BooleanKind, Value: true}, {Kind: object.IntegerKind, Value: int64(1)}}},
		{name: "repeat count", operands: []object.Object{{Kind: object.RealKind, Value: 2.0}, {Kind: object.ProcedureKind}}},
		{name: "loop procedure", operands: []object.Object{{Kind: object.IntegerKind, Value: int64(1)}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			context, _ := NewExecutionContext(8, 2, 30)
			registry := NewStandardOperatorRegistry()
			for _, v := range tc.operands {
				if err := context.OperandStack.Push(v); err != nil {
					t.Fatal(err)
				}
			}
			before := context.OperandStack.Len()
			if err := registry.Execute(map[string]string{"if condition": "if", "if procedure": "if", "repeat count": "repeat", "loop procedure": "loop"}[tc.name], context); err == nil {
				t.Fatal("invalid operands accepted")
			}
			if context.OperandStack.Len() != before {
				t.Fatalf("operand stack changed from %d to %d", before, context.OperandStack.Len())
			}
		})
	}
}

func TestLoopStopsAtExecutionBudgetAndExitOutsideLoopFails(t *testing.T) {
	context, _ := NewExecutionContext(8, 2, 12)
	interpreter, _ := NewInterpreter(context, NewStandardOperatorRegistry(), 8)
	emptyLoop := object.Object{Kind: object.ProcedureKind}
	err := interpreter.Execute(&object.Program{Objects: []object.Object{emptyLoop, {Kind: object.NameKind, Value: "loop", Executable: true}}})
	if !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("loop budget error = %v", err)
	}

	context2, _ := NewExecutionContext(4, 2, 10)
	registry := NewStandardOperatorRegistry()
	if err := registry.Execute("exit", context2); err == nil {
		t.Fatal("exit outside loop succeeded")
	}
}

func TestRepeatEmptyProcedureIsBoundedByExecutionBudget(t *testing.T) {
	context, _ := NewExecutionContext(4, 2, 9)
	interpreter, _ := NewInterpreter(context, NewStandardOperatorRegistry(), 8)
	program := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1000000)},
		{Kind: object.ProcedureKind},
		{Kind: object.NameKind, Value: "repeat", Executable: true},
	}}
	err := interpreter.Execute(program)
	if !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("empty repeat budget error = %v", err)
	}
}

func TestConditionalSchedulingOverflowPreservesOperands(t *testing.T) {
	context, _ := NewExecutionContext(4, 2, 10)
	stack, _ := NewExecutionStack(0)
	context.ExecutionStack = stack
	procedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{{Kind: object.IntegerKind, Value: int64(1)}}}
	_ = context.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: true})
	_ = context.OperandStack.Push(procedure)
	err := NewStandardOperatorRegistry().Execute("if", context)
	if !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("if scheduling error = %v", err)
	}
	if context.OperandStack.Len() != 2 {
		t.Fatalf("if consumed operands on overflow: depth %d", context.OperandStack.Len())
	}

	context2, _ := NewExecutionContext(4, 2, 10)
	stack2, _ := NewExecutionStack(0)
	context2.ExecutionStack = stack2
	falseProcedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{{Kind: object.IntegerKind, Value: int64(2)}}}
	trueProcedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{{Kind: object.IntegerKind, Value: int64(1)}}}
	_ = context2.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: true})
	_ = context2.OperandStack.Push(trueProcedure)
	_ = context2.OperandStack.Push(falseProcedure)
	err = NewStandardOperatorRegistry().Execute("ifelse", context2)
	if !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("ifelse scheduling error = %v", err)
	}
	if context2.OperandStack.Len() != 3 {
		t.Fatalf("ifelse consumed operands on overflow: depth %d", context2.OperandStack.Len())
	}
	for depth, want := range []object.Object{falseProcedure, trueProcedure, {Kind: object.BooleanKind, Value: true}} {
		got, peekErr := context2.OperandStack.Peek(depth)
		if peekErr != nil || got.Kind != want.Kind || got.Value != want.Value {
			t.Fatalf("ifelse operand at depth %d = %#v, %v; want %#v", depth, got, peekErr, want)
		}
	}
}

func TestStoppedSchedulingAndStopOverflowPreserveState(t *testing.T) {
	context, _ := NewExecutionContext(2, 2, 10)
	stack, _ := NewExecutionStack(0)
	context.ExecutionStack = stack
	procedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{{Kind: object.IntegerKind, Value: int64(9)}}}
	_ = context.OperandStack.Push(procedure)
	err := NewStandardOperatorRegistry().Execute("stopped", context)
	if !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("stopped scheduling error = %v", err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("stopped consumed procedure on overflow: depth %d", context.OperandStack.Len())
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != object.ProcedureKind {
		t.Fatalf("stopped procedure operand = %#v, %v", got, peekErr)
	}
	if stack.Len() != 0 {
		t.Fatalf("stopped mutated execution stack on overflow: depth %d", stack.Len())
	}

	context2, _ := NewExecutionContext(1, 2, 10)
	stack2, _ := NewExecutionStack(2)
	marker := &executionMarker{kind: markerStopped}
	if err := stack2.Push(markerObject(marker)); err != nil {
		t.Fatal(err)
	}
	context2.ExecutionStack = stack2
	operand := object.Object{Kind: object.IntegerKind, Value: int64(42)}
	_ = context2.OperandStack.Push(operand)
	err = NewStandardOperatorRegistry().Execute("stop", context2)
	if !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("stop result overflow = %v", err)
	}
	if stack2.Len() != 1 {
		t.Fatalf("stop removed stopped marker on overflow: depth %d", stack2.Len())
	}
	if got, peekErr := stack2.Pop(); peekErr != nil || got.Value != marker {
		t.Fatalf("stopped marker after overflow = %#v, %v", got, peekErr)
	}
	if got, peekErr := context2.OperandStack.Peek(0); peekErr != nil || got.Value != int64(42) {
		t.Fatalf("stop changed existing operand = %#v, %v", got, peekErr)
	}
}

func TestArrayLengthGetAndPut(t *testing.T) {
	context, _ := NewExecutionContext(16, 2, 100)
	registry := NewStandardOperatorRegistry()
	array := object.ArrayFrom([]object.Object{
		{Kind: object.IntegerKind, Value: int64(10)},
		{Kind: object.IntegerKind, Value: int64(20)},
	})
	arrayObject := object.Object{Kind: object.ArrayKind, Value: array}
	_ = context.OperandStack.Push(arrayObject)
	_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
	if err := registry.Execute("get", context); err != nil {
		t.Fatal(err)
	}
	if got, _ := context.OperandStack.Pop(); got.Kind != object.IntegerKind || got.Value != int64(20) {
		t.Fatalf("get result = %#v", got)
	}
	_ = context.OperandStack.Push(arrayObject)
	_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(0)})
	_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(99)})
	if err := registry.Execute("put", context); err != nil {
		t.Fatal(err)
	}
	if got, err := array.Get(0); err != nil || got.Value != int64(99) {
		t.Fatalf("put value = %#v, %v", got, err)
	}
	_ = context.OperandStack.Push(arrayObject)
	if err := registry.Execute("length", context); err != nil {
		t.Fatal(err)
	}
	if got, _ := context.OperandStack.Pop(); got.Value != int64(2) {
		t.Fatalf("array length = %#v", got)
	}
}

func TestArrayConstructorAndStringLengthGetPut(t *testing.T) {
	context, _ := NewExecutionContext(12, 2, 100)
	registry := NewStandardOperatorRegistry()
	_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(3)})
	if err := registry.Execute("array", context); err != nil {
		t.Fatal(err)
	}
	created, _ := context.OperandStack.Pop()
	array, ok := created.Value.(*object.Array)
	if created.Kind != object.ArrayKind || !ok || array.Len() != 3 {
		t.Fatalf("array result = %#v", created)
	}
	str := object.StringFromText("abc")
	stringObject := object.Object{Kind: object.StringKind, Value: str}
	_ = context.OperandStack.Push(stringObject)
	if err := registry.Execute("length", context); err != nil {
		t.Fatal(err)
	}
	if got, _ := context.OperandStack.Pop(); got.Value != int64(3) {
		t.Fatalf("string length = %#v", got)
	}
	_ = context.OperandStack.Push(stringObject)
	_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
	if err := registry.Execute("get", context); err != nil {
		t.Fatal(err)
	}
	if got, _ := context.OperandStack.Pop(); got.Kind != object.IntegerKind || got.Value != int64('b') {
		t.Fatalf("string get = %#v", got)
	}
	_ = context.OperandStack.Push(stringObject)
	_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
	_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64('Z')})
	if err := registry.Execute("put", context); err != nil {
		t.Fatal(err)
	}
	if got, _ := str.Text(); got != "aZc" {
		t.Fatalf("string put result = %q", got)
	}
}

func TestArrayLoadAndStorePreservePostScriptStackOrder(t *testing.T) {
	context, _ := NewExecutionContext(16, 2, 100)
	registry := NewStandardOperatorRegistry()
	array := object.ArrayFrom([]object.Object{{Kind: object.NullKind}, {Kind: object.NullKind}, {Kind: object.NullKind}})
	arrayObject := object.Object{Kind: object.ArrayKind, Value: array}
	for _, n := range []int64{1, 2, 3} {
		_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: n})
	}
	_ = context.OperandStack.Push(arrayObject)
	if err := registry.Execute("astore", context); err != nil {
		t.Fatal(err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("astore stack depth = %d", context.OperandStack.Len())
	}
	for i, want := range []int64{1, 2, 3} {
		got, err := array.Get(i)
		if err != nil || got.Value != want {
			t.Fatalf("astore element %d = %#v, %v", i, got, err)
		}
	}
	if err := registry.Execute("aload", context); err != nil {
		t.Fatal(err)
	}
	if context.OperandStack.Len() != 4 {
		t.Fatalf("aload stack depth = %d", context.OperandStack.Len())
	}
	if got, _ := context.OperandStack.Pop(); got.Kind != object.ArrayKind {
		t.Fatalf("aload top is not original array: %#v", got)
	}
	for want := int64(3); want >= 1; want-- {
		if got, _ := context.OperandStack.Pop(); got.Kind != object.IntegerKind || got.Value != want {
			t.Fatalf("aload element = %#v, want %d", got, want)
		}
	}
}

func TestCopySupportsOperandStackAndArrayDestinations(t *testing.T) {
	context, _ := NewExecutionContext(16, 2, 100)
	registry := NewStandardOperatorRegistry()
	for _, n := range []int64{4, 5, 2} {
		_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: n})
	}
	if err := registry.Execute("copy", context); err != nil {
		t.Fatal(err)
	}
	for _, want := range []int64{5, 4} {
		if got, _ := context.OperandStack.Pop(); got.Value != want {
			t.Fatalf("stack copy value = %#v, want %d", got, want)
		}
	}

	t.Run("operand stack copy exact capacity boundaries", func(t *testing.T) {
		t.Run("single item copy on full stack", func(t *testing.T) {
			ctx, _ := NewExecutionContext(2, 2, 20)
			value := object.Object{Kind: object.IntegerKind, Value: int64(41)}
			_ = ctx.OperandStack.Push(value)
			_ = ctx.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
			if err := registry.Execute("copy", ctx); err != nil {
				t.Fatalf("exact-capacity one-item copy failed: %v", err)
			}
			if ctx.OperandStack.Len() != 2 {
				t.Fatalf("stack depth=%d; want 2", ctx.OperandStack.Len())
			}
			for i := 0; i < 2; i++ {
				got, err := ctx.OperandStack.At(i)
				if err != nil || got.Value != int64(41) {
					t.Fatalf("stack[%d]=%#v, err=%v", i, got, err)
				}
			}
		})
		t.Run("multiple items with exactly one free slot", func(t *testing.T) {
			ctx, _ := NewExecutionContext(4, 2, 20)
			first := object.Object{Kind: object.IntegerKind, Value: int64(10)}
			second := object.Object{Kind: object.IntegerKind, Value: int64(20)}
			_ = ctx.OperandStack.Push(first)
			_ = ctx.OperandStack.Push(second)
			_ = ctx.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(2)})
			if err := registry.Execute("copy", ctx); err != nil {
				t.Fatalf("copy with exactly one free slot failed: %v", err)
			}
			want := []int64{10, 20, 10, 20}
			if ctx.OperandStack.Len() != len(want) {
				t.Fatalf("stack depth=%d; want %d", ctx.OperandStack.Len(), len(want))
			}
			for i, expected := range want {
				got, err := ctx.OperandStack.At(i)
				if err != nil || got.Value != expected {
					t.Fatalf("stack[%d]=%#v, err=%v; want %d", i, got, err, expected)
				}
			}
		})
		t.Run("genuine overflow preserves operands", func(t *testing.T) {
			ctx, _ := NewExecutionContext(3, 2, 20)
			first := object.Object{Kind: object.IntegerKind, Value: int64(10)}
			second := object.Object{Kind: object.IntegerKind, Value: int64(20)}
			_ = ctx.OperandStack.Push(first)
			_ = ctx.OperandStack.Push(second)
			_ = ctx.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(2)})
			before := append([]object.Object(nil), ctx.OperandStack.values...)
			if err := registry.Execute("copy", ctx); !errors.Is(err, ErrStackOverflow) {
				t.Fatalf("overflow error=%v; want %v", err, ErrStackOverflow)
			}
			if !reflect.DeepEqual(ctx.OperandStack.values, before) {
				t.Fatal("overflow changed operands")
			}
		})
	})

	t.Run("operand stack copy count domain boundaries", func(t *testing.T) {
		t.Run("zero count consumes only count on full stack", func(t *testing.T) {
			ctx, _ := NewExecutionContext(2, 2, 20)
			value := object.Object{Kind: object.IntegerKind, Value: int64(73)}
			_ = ctx.OperandStack.Push(value)
			_ = ctx.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(0)})
			if err := registry.Execute("copy", ctx); err != nil {
				t.Fatalf("zero-count copy failed: %v", err)
			}
			if ctx.OperandStack.Len() != 1 {
				t.Fatalf("stack depth=%d; want 1", ctx.OperandStack.Len())
			}
			got, err := ctx.OperandStack.Peek(0)
			if err != nil || got.Value != int64(73) {
				t.Fatalf("remaining operand=%#v, err=%v; want 73", got, err)
			}
		})
		for _, tc := range []struct {
			name   string
			values []object.Object
		}{
			{name: "negative count", values: []object.Object{{Kind: object.IntegerKind, Value: int64(-1)}}},
			{name: "count exceeds available operands", values: []object.Object{{Kind: object.IntegerKind, Value: int64(2)}}},
			{name: "malformed integer payload", values: []object.Object{{Kind: object.IntegerKind, Value: "1"}}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				ctx, _ := NewExecutionContext(4, 2, 20)
				_ = ctx.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(91)})
				for _, value := range tc.values {
					_ = ctx.OperandStack.Push(value)
				}
				before := append([]object.Object(nil), ctx.OperandStack.values...)
				if err := registry.Execute("copy", ctx); err == nil {
					t.Fatal("invalid copy count unexpectedly succeeded")
				}
				if !reflect.DeepEqual(ctx.OperandStack.values, before) {
					t.Fatalf("invalid count %q changed operand stack", tc.name)
				}
			})
		}
	})
	context.OperandStack.Clear()
	source := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(7)}, {Kind: object.IntegerKind, Value: int64(8)}})
	destination := object.ArrayFrom([]object.Object{{Kind: object.NullKind}, {Kind: object.NullKind}, {Kind: object.NullKind}})
	_ = context.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: source})
	_ = context.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: destination})
	if err := registry.Execute("copy", context); err != nil {
		t.Fatal(err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("array copy stack depth = %d", context.OperandStack.Len())
	}
	if got, err := destination.Get(1); err != nil || got.Value != int64(8) {
		t.Fatalf("array copy second item = %#v, %v", got, err)
	}

	t.Run("string copy and overlapping views", func(t *testing.T) {
		for _, tc := range []struct {
			name                          string
			sourceStart, destinationStart int
			want                          string
		}{
			{name: "forward overlap", sourceStart: 0, destinationStart: 1, want: "aabcd"},
			{name: "backward overlap", sourceStart: 1, destinationStart: 0, want: "bcdee"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				backing := object.StringFromText("abcde")
				source, err := backing.Slice(tc.sourceStart, tc.sourceStart+4)
				if err != nil {
					t.Fatal(err)
				}
				destination, err := backing.Slice(tc.destinationStart, tc.destinationStart+4)
				if err != nil {
					t.Fatal(err)
				}
				if err := source.SetAccess(object.ReadOnly); err != nil {
					t.Fatal(err)
				}
				ctx, err := NewExecutionContext(4, 2, 20)
				if err != nil {
					t.Fatal(err)
				}
				sourceObject := object.Object{Kind: object.StringKind, Value: source}
				destinationObject := object.Object{Kind: object.StringKind, Value: destination}
				_ = ctx.OperandStack.Push(sourceObject)
				_ = ctx.OperandStack.Push(destinationObject)
				if err := registry.Execute("copy", ctx); err != nil {
					t.Fatalf("string copy failed: %v", err)
				}
				if ctx.OperandStack.Len() != 1 {
					t.Fatalf("string copy stack depth=%d", ctx.OperandStack.Len())
				}
				result, err := ctx.OperandStack.Pop()
				if err != nil || result.Value != destination {
					t.Fatalf("copy result=%#v, err=%v; want destination", result, err)
				}
				if got, err := backing.Text(); err != nil || got != tc.want {
					t.Fatalf("overlapping string result=%q, err=%v; want %q", got, err, tc.want)
				}
			})
		}
	})

	t.Run("string copy ordinary and preserves destination tail", func(t *testing.T) {
		source := object.StringFromText("hey")
		destination := object.StringFromText("------")
		ctx, _ := NewExecutionContext(4, 2, 20)
		_ = ctx.OperandStack.Push(object.Object{Kind: object.StringKind, Value: source})
		destinationObject := object.Object{Kind: object.StringKind, Value: destination}
		_ = ctx.OperandStack.Push(destinationObject)
		if err := registry.Execute("copy", ctx); err != nil {
			t.Fatal(err)
		}
		result, err := ctx.OperandStack.Pop()
		if err != nil || result.Value != destination {
			t.Fatalf("copy result=%#v, err=%v", result, err)
		}
		if got, _ := destination.Text(); got != "hey---" {
			t.Fatalf("destination=%q; want hey---", got)
		}
	})

	t.Run("string and array mixed operands fail atomically", func(t *testing.T) {
		for _, tc := range []struct {
			name                string
			source, destination object.Object
		}{
			{name: "string to array", source: object.Object{Kind: object.StringKind, Value: object.StringFromText("xy")}, destination: object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{{Kind: object.NullKind}, {Kind: object.NullKind}})}},
			{name: "array to string", source: object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(1)}})}, destination: object.Object{Kind: object.StringKind, Value: object.StringFromText("zz")}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				ctx, _ := NewExecutionContext(4, 2, 20)
				_ = ctx.OperandStack.Push(tc.source)
				_ = ctx.OperandStack.Push(tc.destination)
				before := append([]object.Object(nil), ctx.OperandStack.values...)
				var beforeString string
				var beforeArray []object.Object
				if tc.destination.Kind == object.StringKind {
					beforeString, _ = tc.destination.Value.(*object.String).Text()
				} else {
					beforeArray, _ = tc.destination.Value.(*object.Array).Values()
				}
				if err := registry.Execute("copy", ctx); err == nil {
					t.Fatal("mixed array/string copy unexpectedly succeeded")
				}
				if !reflect.DeepEqual(ctx.OperandStack.values, before) {
					t.Fatal("mixed-type failure changed operands")
				}
				if tc.destination.Kind == object.StringKind {
					after, _ := tc.destination.Value.(*object.String).Text()
					if after != beforeString {
						t.Fatalf("mixed-type failure changed destination string: %q -> %q", beforeString, after)
					}
				} else {
					after, _ := tc.destination.Value.(*object.Array).Values()
					if !reflect.DeepEqual(after, beforeArray) {
						t.Fatal("mixed-type failure changed destination array")
					}
				}
			})
		}
	})

	t.Run("string access and capacity failures are atomic", func(t *testing.T) {
		tests := []struct {
			name                            string
			sourceAccess, destinationAccess object.Access
			destinationText                 string
		}{
			{name: "execute-only source", sourceAccess: object.ExecuteOnly, destinationAccess: object.ReadWrite, destinationText: "----"},
			{name: "no-access source", sourceAccess: object.NoAccess, destinationAccess: object.ReadWrite, destinationText: "----"},
			{name: "read-only destination", sourceAccess: object.ReadOnly, destinationAccess: object.ReadOnly, destinationText: "----"},
			{name: "undersized destination", sourceAccess: object.ReadOnly, destinationAccess: object.ReadWrite, destinationText: "--"},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				source := object.StringFromText("long")
				destination := object.StringFromText(tc.destinationText)
				observer, err := destination.Slice(0, destination.Len())
				if err != nil {
					t.Fatal(err)
				}
				if err := source.SetAccess(tc.sourceAccess); err != nil {
					t.Fatal(err)
				}
				if err := destination.SetAccess(tc.destinationAccess); err != nil {
					t.Fatal(err)
				}
				beforeDestination, err := observer.Text()
				if err != nil {
					t.Fatal(err)
				}
				ctx, _ := NewExecutionContext(4, 2, 20)
				sourceObject := object.Object{Kind: object.StringKind, Value: source}
				destinationObject := object.Object{Kind: object.StringKind, Value: destination}
				_ = ctx.OperandStack.Push(sourceObject)
				_ = ctx.OperandStack.Push(destinationObject)
				before := append([]object.Object(nil), ctx.OperandStack.values...)
				if err := registry.Execute("copy", ctx); err == nil {
					t.Fatal("invalid string copy unexpectedly succeeded")
				}
				if !reflect.DeepEqual(ctx.OperandStack.values, before) {
					t.Fatal("failed string copy changed operands")
				}
				afterDestination, err := observer.Text()
				if err != nil {
					t.Fatal(err)
				}
				if afterDestination != beforeDestination {
					t.Fatalf("failed copy changed destination: %q -> %q", beforeDestination, afterDestination)
				}
			})
		}
	})

	t.Run("string copy uses byte lengths for UTF-8", func(t *testing.T) {
		source := object.StringFromText("你好")
		destination := object.StringFromText("......")
		ctx, _ := NewExecutionContext(4, 2, 20)
		destinationObject := object.Object{Kind: object.StringKind, Value: destination}
		_ = ctx.OperandStack.Push(object.Object{Kind: object.StringKind, Value: source})
		_ = ctx.OperandStack.Push(destinationObject)
		if err := registry.Execute("copy", ctx); err != nil {
			t.Fatal(err)
		}
		result, err := ctx.OperandStack.Pop()
		if err != nil || result.Value != destination {
			t.Fatalf("UTF-8 copy result=%#v, err=%v", result, err)
		}
		got, err := destination.Bytes()
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(got, []byte("你好")) {
			t.Fatalf("UTF-8 bytes=%v; want %v", got, []byte("你好"))
		}
	})

	t.Run("string self-copy preserves bytes and returns same object", func(t *testing.T) {
		value := object.StringFromText("alias")
		before, err := value.Bytes()
		if err != nil {
			t.Fatal(err)
		}
		ctx, _ := NewExecutionContext(4, 2, 20)
		objectValue := object.Object{Kind: object.StringKind, Value: value}
		_ = ctx.OperandStack.Push(objectValue)
		_ = ctx.OperandStack.Push(objectValue)
		if err := registry.Execute("copy", ctx); err != nil {
			t.Fatal(err)
		}
		result, err := ctx.OperandStack.Pop()
		if err != nil || result.Value != value {
			t.Fatalf("self-copy result=%#v, err=%v", result, err)
		}
		after, err := value.Bytes()
		if err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(after, before) {
			t.Fatalf("self-copy changed bytes: %v -> %v", before, after)
		}
	})

	t.Run("empty string copy boundaries", func(t *testing.T) {
		for _, tc := range []struct {
			name            string
			destinationText string
		}{
			{name: "empty to empty", destinationText: ""},
			{name: "empty to nonempty", destinationText: "keep"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				source := object.StringFromText("")
				_ = source.SetAccess(object.ReadOnly)
				destination := object.StringFromText(tc.destinationText)
				before, _ := destination.Bytes()
				ctx, _ := NewExecutionContext(4, 2, 20)
				destinationObject := object.Object{Kind: object.StringKind, Value: destination}
				_ = ctx.OperandStack.Push(object.Object{Kind: object.StringKind, Value: source})
				_ = ctx.OperandStack.Push(destinationObject)
				if err := registry.Execute("copy", ctx); err != nil {
					t.Fatal(err)
				}
				result, err := ctx.OperandStack.Pop()
				if err != nil || result.Value != destination {
					t.Fatalf("empty copy result=%#v, err=%v", result, err)
				}
				after, _ := destination.Bytes()
				if !bytes.Equal(after, before) {
					t.Fatalf("empty copy changed destination: %q -> %q", before, after)
				}
			})
		}
	})

	t.Run("empty string copy still enforces access", func(t *testing.T) {
		for _, tc := range []struct {
			name                            string
			sourceAccess, destinationAccess object.Access
		}{
			{name: "unreadable empty source", sourceAccess: object.NoAccess, destinationAccess: object.ReadWrite},
			{name: "read-only empty destination", sourceAccess: object.ReadOnly, destinationAccess: object.ReadOnly},
		} {
			t.Run(tc.name, func(t *testing.T) {
				source := object.StringFromText("")
				destination := object.StringFromText("")
				if err := source.SetAccess(tc.sourceAccess); err != nil {
					t.Fatal(err)
				}
				if err := destination.SetAccess(tc.destinationAccess); err != nil {
					t.Fatal(err)
				}
				ctx, _ := NewExecutionContext(4, 2, 20)
				sourceObject := object.Object{Kind: object.StringKind, Value: source}
				destinationObject := object.Object{Kind: object.StringKind, Value: destination}
				_ = ctx.OperandStack.Push(sourceObject)
				_ = ctx.OperandStack.Push(destinationObject)
				before := append([]object.Object(nil), ctx.OperandStack.values...)
				if err := registry.Execute("copy", ctx); err == nil {
					t.Fatal("empty copy bypassed access validation")
				}
				if !reflect.DeepEqual(ctx.OperandStack.values, before) {
					t.Fatal("empty copy failure changed operands")
				}
			})
		}
	})

}

func TestIndexAndRollOperateOnOperandStack(t *testing.T) {
	context, _ := NewExecutionContext(16, 2, 100)
	registry := NewStandardOperatorRegistry()
	for _, n := range []int64{10, 20, 30, 2} {
		_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: n})
	}
	if err := registry.Execute("index", context); err != nil {
		t.Fatal(err)
	}
	if got, _ := context.OperandStack.Pop(); got.Value != int64(10) {
		t.Fatalf("index result = %#v", got)
	}
	context.OperandStack.Clear()
	for _, n := range []int64{1, 2, 3, 3, 1} {
		_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: n})
	}
	if err := registry.Execute("roll", context); err != nil {
		t.Fatal(err)
	}
	for _, want := range []int64{2, 1, 3} {
		if got, _ := context.OperandStack.Pop(); got.Value != want {
			t.Fatalf("roll pop = %#v, want %d", got, want)
		}
	}
}

func TestMarkClearToMarkAndCountToMark(t *testing.T) {
	context, _ := NewExecutionContext(12, 2, 100)
	registry := NewStandardOperatorRegistry()
	if err := registry.Execute("mark", context); err != nil {
		t.Fatal(err)
	}
	for _, n := range []int64{3, 4, 5} {
		_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: n})
	}
	if err := registry.Execute("counttomark", context); err != nil {
		t.Fatal(err)
	}
	if got, _ := context.OperandStack.Pop(); got.Kind != object.IntegerKind || got.Value != int64(3) {
		t.Fatalf("counttomark = %#v", got)
	}
	if err := registry.Execute("cleartomark", context); err != nil {
		t.Fatal(err)
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("cleartomark left %d operands", context.OperandStack.Len())
	}
	if err := registry.Execute("cleartomark", context); err == nil {
		t.Fatal("cleartomark without mark succeeded")
	}
	if err := registry.Execute("counttomark", context); err == nil {
		t.Fatal("counttomark without mark succeeded")
	}
}

func TestArrayOperatorsPreserveOperandsOnTypeRangeAndAccessErrors(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name     string
		operands []object.Object
	}{
		{name: "array length type", operands: []object.Object{{Kind: object.BooleanKind, Value: true}}},
		{name: "get index type", operands: []object.Object{{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{{Kind: object.NullKind}})}, {Kind: object.RealKind, Value: 0.0}}},
		{name: "get out of range", operands: []object.Object{{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{{Kind: object.NullKind}})}, {Kind: object.IntegerKind, Value: int64(2)}}},
		{name: "put readonly", operands: []object.Object{{Kind: object.ArrayKind, Value: func() *object.Array {
			a := object.ArrayFrom([]object.Object{{Kind: object.NullKind}})
			_ = a.SetAccess(object.ReadOnly)
			return a
		}()}, {Kind: object.IntegerKind, Value: int64(0)}, {Kind: object.NullKind}}},
		{name: "astore underflow", operands: []object.Object{{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{{Kind: object.NullKind}, {Kind: object.NullKind}})}}},
	}
	operators := map[string]string{"array length type": "length", "get index type": "get", "get out of range": "get", "put readonly": "put", "astore underflow": "astore"}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			context, _ := NewExecutionContext(12, 2, 100)
			for _, value := range tc.operands {
				_ = context.OperandStack.Push(value)
			}
			before := context.OperandStack.Len()
			if err := registry.Execute(operators[tc.name], context); err == nil {
				t.Fatal("invalid operands accepted")
			}
			if context.OperandStack.Len() != before {
				t.Fatalf("failure consumed operands: before=%d after=%d", before, context.OperandStack.Len())
			}
		})
	}
}

func TestArrayAndStackOperatorsRejectInvalidCountsWithoutMutation(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, test := range []struct {
		name   string
		op     string
		values []object.Object
	}{
		{name: "negative array", op: "array", values: []object.Object{{Kind: object.IntegerKind, Value: int64(-1)}}},
		{name: "negative index", op: "index", values: []object.Object{{Kind: object.IntegerKind, Value: int64(1)}, {Kind: object.IntegerKind, Value: int64(-1)}}},
		{name: "negative roll count", op: "roll", values: []object.Object{{Kind: object.IntegerKind, Value: int64(-1)}, {Kind: object.IntegerKind, Value: int64(0)}}},
		{name: "missing mark", op: "cleartomark", values: []object.Object{{Kind: object.IntegerKind, Value: int64(1)}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			context, _ := NewExecutionContext(12, 2, 100)
			for _, v := range test.values {
				_ = context.OperandStack.Push(v)
			}
			before := context.OperandStack.Len()
			if err := registry.Execute(test.op, context); err == nil {
				t.Fatal("invalid count accepted")
			}
			if context.OperandStack.Len() != before {
				t.Fatalf("stack changed on failure: %d -> %d", before, context.OperandStack.Len())
			}
		})
	}
}

func TestArrayConstructionInitializesNullAndLengthIgnoresReadAccess(t *testing.T) {
	array, err := object.NewArray(2)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < array.Len(); i++ {
		value, err := array.Get(i)
		if err != nil || value.Kind != object.NullKind {
			t.Fatalf("new array element %d = %#v, %v", i, value, err)
		}
	}
	if err := array.SetAccess(object.ExecuteOnly); err != nil {
		t.Fatal(err)
	}
	context, _ := NewExecutionContext(4, 2, 20)
	_ = context.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: array})
	if err := NewStandardOperatorRegistry().Execute("length", context); err != nil {
		t.Fatalf("length on execute-only array: %v", err)
	}
	if got, _ := context.OperandStack.Pop(); got.Value != int64(2) {
		t.Fatalf("restricted array length = %#v", got)
	}
}

func TestArrayOperatorsSupportConvertedChildArrays(t *testing.T) {
	context, _ := NewExecutionContext(8, 2, 30)
	registry := NewStandardOperatorRegistry()
	value := object.Object{Kind: object.ArrayKind, Children: []object.Object{{Kind: object.IntegerKind, Value: int64(1)}}}
	_ = context.OperandStack.Push(value)
	_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(0)})
	_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(6)})
	if err := registry.Execute("put", context); err != nil {
		t.Fatal(err)
	}
	if value.Children[0].Value != int64(6) {
		t.Fatalf("child-array put = %#v", value.Children[0])
	}
}

// TestArrayCopyOverlapAndAccessAtomicity verifies memmove-like semantics
// for shared interval views and atomic rejection at access boundaries.
func TestArrayCopyOverlapAndAccessAtomicity(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	makeValues := func(values ...int64) []object.Object {
		result := make([]object.Object, len(values))
		for i, value := range values {
			result[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return result
	}
	assertValues := func(t *testing.T, array *object.Array, want []int64) {
		t.Helper()
		if array.Len() != len(want) {
			t.Fatalf("array length = %d; want %d", array.Len(), len(want))
		}
		for i, expected := range want {
			got, err := array.Get(i)
			if err != nil || got.Kind != object.IntegerKind || got.Value != expected {
				t.Fatalf("array[%d] = %#v, err=%v; want %d", i, got, err, expected)
			}
		}
	}

	t.Run("inline Children overlapping views use source snapshot", func(t *testing.T) {
		for _, tc := range []struct {
			name                          string
			sourceStart, destinationStart int
			want                          []int64
		}{
			{name: "forward overlap", sourceStart: 0, destinationStart: 1, want: []int64{1, 1, 2, 3, 4}},
			{name: "backward overlap", sourceStart: 1, destinationStart: 0, want: []int64{2, 3, 4, 5, 5}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				backing := makeValues(1, 2, 3, 4, 5)
				source := object.Object{Kind: object.ArrayKind, Children: backing[tc.sourceStart : tc.sourceStart+4]}
				destination := object.Object{Kind: object.ArrayKind, Children: backing[tc.destinationStart : tc.destinationStart+4]}
				ctx, err := NewExecutionContext(4, 2, 20)
				if err != nil {
					t.Fatal(err)
				}
				if err := ctx.OperandStack.Push(source); err != nil {
					t.Fatal(err)
				}
				if err := ctx.OperandStack.Push(destination); err != nil {
					t.Fatal(err)
				}
				if err := registry.Execute("copy", ctx); err != nil {
					t.Fatalf("inline overlapping copy failed: %v", err)
				}
				if ctx.OperandStack.Len() != 1 {
					t.Fatalf("stack depth=%d; want 1", ctx.OperandStack.Len())
				}
				result, err := ctx.OperandStack.Pop()
				if err != nil || result.Kind != object.ArrayKind {
					t.Fatalf("result=%#v, err=%v", result, err)
				}
				for i, expected := range tc.want {
					if got := backing[i].Value; got != expected {
						t.Fatalf("backing[%d]=%v; want %d", i, got, expected)
					}
				}
				if len(result.Children) != 4 {
					t.Fatalf("returned destination length=%d; want 4", len(result.Children))
				}
			})
		}
	})

	t.Run("inline Children short destination failure is atomic", func(t *testing.T) {
		backing := makeValues(10, 20, 30, 40)
		source := object.Object{Kind: object.ArrayKind, Children: backing[:3]}
		destination := object.Object{Kind: object.ArrayKind, Children: backing[2:4]}
		ctx, err := NewExecutionContext(4, 2, 20)
		if err != nil {
			t.Fatal(err)
		}
		_ = ctx.OperandStack.Push(source)
		_ = ctx.OperandStack.Push(destination)
		beforeStack := append([]object.Object(nil), ctx.OperandStack.values...)
		beforeBacking := append([]object.Object(nil), backing...)
		if err := registry.Execute("copy", ctx); err == nil {
			t.Fatal("inline copy accepted undersized destination")
		}
		if !reflect.DeepEqual(ctx.OperandStack.values, beforeStack) {
			t.Fatal("failed inline copy changed operand stack")
		}
		if !reflect.DeepEqual(backing, beforeBacking) {
			t.Fatal("failed inline copy partially modified shared backing storage")
		}
	})

	t.Run("managed array shallow copy preserves nested identity and destination tail", func(t *testing.T) {
		nested := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(71)}})
		procedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{{Kind: object.IntegerKind, Value: int64(72)}}}
		source := object.ArrayFrom([]object.Object{
			{Kind: object.ArrayKind, Value: nested},
			procedure,
		})
		destination := object.ArrayFrom([]object.Object{
			{Kind: object.NullKind},
			{Kind: object.NullKind},
			{Kind: object.IntegerKind, Value: int64(99)},
		})
		ctx, err := NewExecutionContext(4, 2, 20)
		if err != nil {
			t.Fatal(err)
		}
		sourceObject := object.Object{Kind: object.ArrayKind, Value: source}
		destinationObject := object.Object{Kind: object.ArrayKind, Value: destination}
		_ = ctx.OperandStack.Push(sourceObject)
		_ = ctx.OperandStack.Push(destinationObject)
		if err := registry.Execute("copy", ctx); err != nil {
			t.Fatal(err)
		}
		result, err := ctx.OperandStack.Pop()
		if err != nil || result.Value != destination {
			t.Fatalf("copy result=%#v, err=%v; want original destination", result, err)
		}
		first, err := destination.Get(0)
		if err != nil || first.Value != nested {
			t.Fatalf("nested array identity not preserved: %#v, %v", first, err)
		}
		second, err := destination.Get(1)
		if err != nil || second.Kind != object.ProcedureKind || len(second.Children) != 1 {
			t.Fatalf("nested procedure=%#v, %v", second, err)
		}
		if &second.Children[0] != &procedure.Children[0] {
			t.Fatal("nested procedure Children were deep-copied")
		}
		tail, err := destination.Get(2)
		if err != nil || tail.Value != int64(99) {
			t.Fatalf("destination tail=%#v, %v; want original 99", tail, err)
		}
	})

	t.Run("inline Children shallow copy preserves nested identity and destination tail", func(t *testing.T) {
		nested := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(81)}})
		procedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{{Kind: object.IntegerKind, Value: int64(82)}}}
		source := object.Object{Kind: object.ArrayKind, Children: []object.Object{
			{Kind: object.ArrayKind, Value: nested},
			procedure,
		}}
		destination := object.Object{Kind: object.ArrayKind, Children: []object.Object{
			{Kind: object.NullKind},
			{Kind: object.NullKind},
			{Kind: object.IntegerKind, Value: int64(199)},
		}}
		ctx, err := NewExecutionContext(4, 2, 20)
		if err != nil {
			t.Fatal(err)
		}
		_ = ctx.OperandStack.Push(source)
		_ = ctx.OperandStack.Push(destination)
		if err := registry.Execute("copy", ctx); err != nil {
			t.Fatal(err)
		}
		result, err := ctx.OperandStack.Pop()
		if err != nil || result.Kind != object.ArrayKind {
			t.Fatalf("copy result=%#v, err=%v", result, err)
		}
		if result.Children[0].Value != nested {
			t.Fatal("inline copy did not preserve nested array identity")
		}
		if &result.Children[1].Children[0] != &procedure.Children[0] {
			t.Fatal("inline copy deep-copied nested procedure Children")
		}
		if got := result.Children[2].Value; got != int64(199) {
			t.Fatalf("inline destination tail=%v; want 199", got)
		}
	})

	t.Run("managed and inline array self-copy preserve destination identity", func(t *testing.T) {
		t.Run("managed", func(t *testing.T) {
			array := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(5)}, {Kind: object.IntegerKind, Value: int64(6)}})
			value := object.Object{Kind: object.ArrayKind, Value: array}
			ctx, _ := NewExecutionContext(4, 2, 20)
			_ = ctx.OperandStack.Push(value)
			_ = ctx.OperandStack.Push(value)
			if err := registry.Execute("copy", ctx); err != nil {
				t.Fatal(err)
			}
			result, err := ctx.OperandStack.Pop()
			if err != nil || result.Value != array {
				t.Fatalf("managed self-copy result=%#v, err=%v", result, err)
			}
			got, err := array.Values()
			if err != nil || got[0].Value != int64(5) || got[1].Value != int64(6) {
				t.Fatalf("managed self-copy values=%#v, err=%v", got, err)
			}
		})
		t.Run("inline", func(t *testing.T) {
			children := []object.Object{{Kind: object.IntegerKind, Value: int64(15)}, {Kind: object.IntegerKind, Value: int64(16)}}
			value := object.Object{Kind: object.ArrayKind, Children: children}
			ctx, _ := NewExecutionContext(4, 2, 20)
			_ = ctx.OperandStack.Push(value)
			_ = ctx.OperandStack.Push(value)
			if err := registry.Execute("copy", ctx); err != nil {
				t.Fatal(err)
			}
			result, err := ctx.OperandStack.Pop()
			if err != nil || result.Kind != object.ArrayKind {
				t.Fatalf("inline self-copy result=%#v, err=%v", result, err)
			}
			if result.Children[0].Value != int64(15) || result.Children[1].Value != int64(16) {
				t.Fatalf("inline self-copy values=%#v", result.Children)
			}
			if &result.Children[0] != &children[0] {
				t.Fatal("inline self-copy replaced the destination Children backing storage")
			}
		})
	})

	for _, test := range []struct {
		name       string
		sourceFrom int
		destFrom   int
		want       []int64
	}{
		{name: "forward overlap", sourceFrom: 0, destFrom: 1, want: []int64{1, 1, 2, 3, 4}},
		{name: "backward overlap", sourceFrom: 1, destFrom: 0, want: []int64{2, 3, 4, 5, 5}},
	} {
		t.Run(test.name, func(t *testing.T) {
			backing := object.ArrayFrom(makeValues(1, 2, 3, 4, 5))
			source, err := backing.Slice(test.sourceFrom, test.sourceFrom+4)
			if err != nil {
				t.Fatal(err)
			}
			destination, err := backing.Slice(test.destFrom, test.destFrom+4)
			if err != nil {
				t.Fatal(err)
			}
			if err := source.SetAccess(object.ReadOnly); err != nil {
				t.Fatal(err)
			}

			context, err := NewExecutionContext(4, 2, 20)
			if err != nil {
				t.Fatal(err)
			}
			sourceObject := object.Object{Kind: object.ArrayKind, Value: source}
			destinationObject := object.Object{Kind: object.ArrayKind, Value: destination}
			if err := context.OperandStack.Push(sourceObject); err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(destinationObject); err != nil {
				t.Fatal(err)
			}
			if err := registry.Execute("copy", context); err != nil {
				t.Fatalf("overlapping copy failed: %v", err)
			}
			if context.OperandStack.Len() != 1 {
				t.Fatalf("successful copy left %d operands; want destination", context.OperandStack.Len())
			}
			result, err := context.OperandStack.Pop()
			if err != nil || result.Value != destination {
				t.Fatalf("copy result = %#v, err=%v; want original destination view", result, err)
			}
			assertValues(t, backing, test.want)
		})
	}

	t.Run("execute-only source rejection", func(t *testing.T) {
		source := object.ArrayFrom(makeValues(8, 9))
		if err := source.SetAccess(object.ExecuteOnly); err != nil {
			t.Fatal(err)
		}
		destination := object.ArrayFrom(makeValues(3, 4, 5))
		context, err := NewExecutionContext(4, 2, 20)
		if err != nil {
			t.Fatal(err)
		}
		sourceObject := object.Object{Kind: object.ArrayKind, Value: source}
		destinationObject := object.Object{Kind: object.ArrayKind, Value: destination}
		_ = context.OperandStack.Push(sourceObject)
		_ = context.OperandStack.Push(destinationObject)
		beforeStack := append([]object.Object(nil), context.OperandStack.values...)
		beforeDestination, err := destination.Values()
		if err != nil {
			t.Fatal(err)
		}
		if err := registry.Execute("copy", context); err == nil {
			t.Fatal("copy accepted ExecuteOnly source")
		}
		if !reflect.DeepEqual(context.OperandStack.values, beforeStack) {
			t.Fatal("failed copy consumed or changed operands")
		}
		afterDestination, err := destination.Values()
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(afterDestination, beforeDestination) {
			t.Fatal("failed copy mutated destination")
		}
	})

	t.Run("read-only destination rejection", func(t *testing.T) {
		source := object.ArrayFrom(makeValues(8, 9))
		destination := object.ArrayFrom(makeValues(3, 4, 5))
		observer, err := destination.Slice(0, destination.Len())
		if err != nil {
			t.Fatal(err)
		}
		if err := destination.SetAccess(object.ReadOnly); err != nil {
			t.Fatal(err)
		}
		beforeDestination, err := observer.Values()
		if err != nil {
			t.Fatal(err)
		}
		context, err := NewExecutionContext(4, 2, 20)
		if err != nil {
			t.Fatal(err)
		}
		sourceObject := object.Object{Kind: object.ArrayKind, Value: source}
		destinationObject := object.Object{Kind: object.ArrayKind, Value: destination}
		_ = context.OperandStack.Push(sourceObject)
		_ = context.OperandStack.Push(destinationObject)
		beforeStack := append([]object.Object(nil), context.OperandStack.values...)
		if err := registry.Execute("copy", context); err == nil {
			t.Fatal("copy accepted ReadOnly destination")
		}
		if !reflect.DeepEqual(context.OperandStack.values, beforeStack) {
			t.Fatal("failed copy consumed or changed operands")
		}
		afterDestination, err := observer.Values()
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(afterDestination, beforeDestination) {
			t.Fatal("failed copy mutated ReadOnly destination backing storage")
		}
	})

	t.Run("empty source and destination", func(t *testing.T) {
		sourceBacking := object.ArrayFrom(nil)
		destinationBacking := object.ArrayFrom(nil)
		source, err := sourceBacking.Slice(0, 0)
		if err != nil {
			t.Fatal(err)
		}
		destination, err := destinationBacking.Slice(0, 0)
		if err != nil {
			t.Fatal(err)
		}
		context, err := NewExecutionContext(3, 2, 10)
		if err != nil {
			t.Fatal(err)
		}
		sourceObject := object.Object{Kind: object.ArrayKind, Value: source}
		destinationObject := object.Object{Kind: object.ArrayKind, Value: destination}
		_ = context.OperandStack.Push(sourceObject)
		_ = context.OperandStack.Push(destinationObject)
		if err := registry.Execute("copy", context); err != nil {
			t.Fatalf("empty-to-empty copy failed: %v", err)
		}
		if context.OperandStack.Len() != 1 {
			t.Fatalf("empty copy left %d operands; want destination", context.OperandStack.Len())
		}
		result, err := context.OperandStack.Pop()
		if err != nil || result.Value != destination {
			t.Fatalf("empty copy result = %#v, err=%v", result, err)
		}
		if sourceBacking.Len() != 0 || destinationBacking.Len() != 0 {
			t.Fatal("empty copy changed array lengths")
		}
	})

	t.Run("empty source to non-empty destination", func(t *testing.T) {
		sourceBacking := object.ArrayFrom(nil)
		destinationBacking := object.ArrayFrom(makeValues(6, 7, 8))
		source, err := sourceBacking.Slice(0, 0)
		if err != nil {
			t.Fatal(err)
		}
		destination, err := destinationBacking.Slice(1, 3)
		if err != nil {
			t.Fatal(err)
		}
		before, err := destinationBacking.Values()
		if err != nil {
			t.Fatal(err)
		}
		context, err := NewExecutionContext(3, 2, 10)
		if err != nil {
			t.Fatal(err)
		}
		_ = context.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: source})
		_ = context.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: destination})
		if err := registry.Execute("copy", context); err != nil {
			t.Fatalf("empty-to-nonempty copy failed: %v", err)
		}
		result, err := context.OperandStack.Pop()
		if err != nil || result.Value != destination {
			t.Fatalf("empty source result = %#v, err=%v", result, err)
		}
		after, err := destinationBacking.Values()
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(after, before) {
			t.Fatal("empty source copy mutated destination")
		}
	})

	t.Run("zero-length end-boundary views", func(t *testing.T) {
		backing := object.ArrayFrom(makeValues(1, 2, 3))
		source, err := backing.Slice(backing.Len(), backing.Len())
		if err != nil {
			t.Fatalf("source end-boundary empty view: %v", err)
		}
		destination, err := backing.Slice(backing.Len(), backing.Len())
		if err != nil {
			t.Fatalf("destination end-boundary empty view: %v", err)
		}
		context, err := NewExecutionContext(3, 2, 10)
		if err != nil {
			t.Fatal(err)
		}
		_ = context.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: source})
		_ = context.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: destination})
		if err := registry.Execute("copy", context); err != nil {
			t.Fatalf("end-boundary zero-length copy failed: %v", err)
		}
		result, err := context.OperandStack.Pop()
		if err != nil || result.Value != destination {
			t.Fatalf("end-boundary result = %#v, err=%v", result, err)
		}
		assertValues(t, backing, []int64{1, 2, 3})
	})

	t.Run("non-empty exact end boundary", func(t *testing.T) {
		sourceBacking := object.ArrayFrom(makeValues(0, 7, 8))
		destinationBacking := object.ArrayFrom(makeValues(3, 4, 5, 6))
		source, err := sourceBacking.Slice(1, sourceBacking.Len())
		if err != nil {
			t.Fatal(err)
		}
		destination, err := destinationBacking.Slice(2, destinationBacking.Len())
		if err != nil {
			t.Fatal(err)
		}
		context, err := NewExecutionContext(3, 2, 10)
		if err != nil {
			t.Fatal(err)
		}
		_ = context.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: source})
		_ = context.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: destination})
		if err := registry.Execute("copy", context); err != nil {
			t.Fatalf("exact end-boundary copy failed: %v", err)
		}
		result, err := context.OperandStack.Pop()
		if err != nil || result.Value != destination {
			t.Fatalf("exact-boundary result = %#v, err=%v", result, err)
		}
		assertValues(t, destinationBacking, []int64{3, 4, 7, 8})
	})

}

// TestArrayCopyPreservesStringAndDictionaryReferenceIdentity verifies that
// array copy preserves pointer-backed composite values without deep-copying them.
func TestArrayCopyPreservesStringAndDictionaryReferenceIdentity(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	key := object.Object{Kind: object.LiteralNameKind, Value: "nested-copy-value"}

	for _, representation := range []string{"managed", "inline Children"} {
		t.Run(representation, func(t *testing.T) {
			nestedString := object.StringFromText("old")
			nestedDictionary, err := object.NewDictionary(2)
			if err != nil {
				t.Fatal(err)
			}
			initialValue := object.Object{Kind: object.IntegerKind, Value: int64(1)}
			if err := nestedDictionary.Put(key, initialValue); err != nil {
				t.Fatal(err)
			}

			sourceValues := []object.Object{
				{Kind: object.StringKind, Value: nestedString},
				{Kind: object.DictionaryKind, Value: nestedDictionary},
			}
			destinationValues := []object.Object{
				{Kind: object.NullKind},
				{Kind: object.NullKind},
			}
			var source, destination object.Object
			if representation == "managed" {
				source = object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(sourceValues)}
				destination = object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(destinationValues)}
			} else {
				source = object.Object{Kind: object.ArrayKind, Children: sourceValues}
				destination = object.Object{Kind: object.ArrayKind, Children: destinationValues}
			}

			context, err := NewExecutionContext(4, 2, 20)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(source); err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(destination); err != nil {
				t.Fatal(err)
			}
			if err := registry.Execute("copy", context); err != nil {
				t.Fatalf("copy: %v", err)
			}
			result, err := context.OperandStack.Pop()
			if err != nil || result.Kind != object.ArrayKind {
				t.Fatalf("copy result = %#v, err=%v", result, err)
			}

			get := func(array object.Object, index int) object.Object {
				t.Helper()
				if array.Value != nil {
					managedArray, ok := array.Value.(*object.Array)
					if !ok || managedArray == nil {
						t.Fatalf("array payload = %T", array.Value)
					}
					value, getErr := managedArray.Get(index)
					if getErr != nil {
						t.Fatal(getErr)
					}
					return value
				}
				if index < 0 || index >= len(array.Children) {
					t.Fatalf("inline array index %d out of range", index)
				}
				return array.Children[index]
			}

			for label, array := range map[string]object.Object{"source": source, "destination": result} {
				stringValue := get(array, 0)
				dictionaryValue := get(array, 1)
				if stringValue.Kind != object.StringKind || stringValue.Value != nestedString {
					t.Fatalf("%s string reference = %#v; want original string", label, stringValue)
				}
				if dictionaryValue.Kind != object.DictionaryKind || dictionaryValue.Value != nestedDictionary {
					t.Fatalf("%s dictionary reference = %#v; want original dictionary", label, dictionaryValue)
				}
			}

			if err := nestedString.Put(0, 'N'); err != nil {
				t.Fatal(err)
			}
			updatedValue := object.Object{Kind: object.IntegerKind, Value: int64(2)}
			if err := nestedDictionary.Put(key, updatedValue); err != nil {
				t.Fatal(err)
			}
			for label, array := range map[string]object.Object{"source": source, "destination": result} {
				stringValue := get(array, 0)
				gotText, textErr := stringValue.Value.(*object.String).Text()
				if textErr != nil || gotText != "Nld" {
					t.Fatalf("%s did not observe shared string mutation: %q, err=%v", label, gotText, textErr)
				}
				dictionaryValue := get(array, 1)
				got, found, getErr := dictionaryValue.Value.(*object.Dictionary).Get(key)
				if getErr != nil || !found || got.Value != int64(2) {
					t.Fatalf("%s did not observe shared dictionary mutation: %#v found=%v err=%v", label, got, found, getErr)
				}
			}
		})
	}
}

// TestArrayCopyMalformedPayloadsPreserveOperandsAndDestination verifies that
// malformed source or destination array payloads fail before mutating VM state.

// TestArrayCopyPermissionMatrix verifies that array copy requires a readable
// source and a writable destination, while preserving operands and contents
// whenever either permission check rejects the operation.
func TestArrayCopyPermissionMatrix(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	modes := []object.Access{object.ReadWrite, object.ReadOnly, object.ExecuteOnly, object.NoAccess}

	for _, sourceMode := range modes {
		for _, destinationMode := range modes {
			name := fmt.Sprintf("source-%d/destination-%d", sourceMode, destinationMode)
			t.Run(name, func(t *testing.T) {
				context, err := NewExecutionContext(4, 2, 20)
				if err != nil {
					t.Fatal(err)
				}

				source := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(41)}})
				destination := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(7)}, {Kind: object.IntegerKind, Value: int64(8)}})
				// Keep a readable view of the same backing storage so even a
				// rejected write to a restricted destination can be inspected.
				destinationObserver, err := destination.Slice(0, destination.Len())
				if err != nil {
					t.Fatal(err)
				}
				if err := source.SetAccess(sourceMode); err != nil {
					t.Fatal(err)
				}
				if err := destination.SetAccess(destinationMode); err != nil {
					t.Fatal(err)
				}

				sourceObject := object.Object{Kind: object.ArrayKind, Value: source}
				destinationObject := object.Object{Kind: object.ArrayKind, Value: destination}
				if err := context.OperandStack.Push(sourceObject); err != nil {
					t.Fatal(err)
				}
				if err := context.OperandStack.Push(destinationObject); err != nil {
					t.Fatal(err)
				}
				beforeStack := append([]object.Object(nil), context.OperandStack.values...)
				beforeDestination, err := destinationObserver.Values()
				if err != nil {
					t.Fatal(err)
				}

				wantSuccess := (sourceMode == object.ReadWrite || sourceMode == object.ReadOnly) && destinationMode == object.ReadWrite
				err = registry.Execute("copy", context)
				if wantSuccess {
					if err != nil {
						t.Fatalf("copy rejected readable source/writable destination: %v", err)
					}
					if context.OperandStack.Len() != 1 {
						t.Fatalf("successful copy left %d operands; want destination result", context.OperandStack.Len())
					}
					result, popErr := context.OperandStack.Pop()
					if popErr != nil || result.Value != destination {
						t.Fatalf("copy result = %#v, err=%v; want destination", result, popErr)
					}
					got, getErr := destination.Get(0)
					if getErr != nil || got.Value != int64(41) {
						t.Fatalf("destination[0] = %#v, err=%v; want 41", got, getErr)
					}
					tail, getErr := destination.Get(1)
					if getErr != nil || tail.Value != int64(8) {
						t.Fatalf("destination tail = %#v, err=%v; want 8", tail, getErr)
					}
					return
				}

				if err == nil {
					t.Fatalf("copy unexpectedly succeeded for source=%d destination=%d", sourceMode, destinationMode)
				}
				if !reflect.DeepEqual(context.OperandStack.values, beforeStack) {
					t.Fatal("failed copy changed operands")
				}
				if destinationMode == object.ReadWrite {
					after, valuesErr := destination.Values()
					if valuesErr != nil {
						t.Fatal(valuesErr)
					}
					if !reflect.DeepEqual(after, beforeDestination) {
						t.Fatalf("failed copy changed destination: got %#v, want %#v", after, beforeDestination)
					}
				}
			})
		}
	}
}

// TestArrayCopyManagedAndInlineRepresentations verifies that managed arrays
// and inline Children arrays can be copied in either direction without
// changing destination identity or overwriting the unused destination tail.
func TestArrayCopyManagedAndInlineRepresentations(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	makeValues := func(values ...int64) []object.Object {
		items := make([]object.Object, len(values))
		for i, value := range values {
			items[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return items
	}
	tests := []struct {
		name               string
		managedSource      bool
		managedDestination bool
	}{
		{name: "managed to managed", managedSource: true, managedDestination: true},
		{name: "managed to inline", managedSource: true, managedDestination: false},
		{name: "inline to managed", managedSource: false, managedDestination: true},
		{name: "inline to inline", managedSource: false, managedDestination: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			sourceValues := makeValues(31, 32)
			destinationValues := makeValues(-1, -1, 99)
			var source, destination object.Object
			var managedDestination *object.Array

			if tc.managedSource {
				source = object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(sourceValues)}
			} else {
				source = object.Object{Kind: object.ArrayKind, Children: sourceValues}
			}
			if tc.managedDestination {
				managedDestination = object.ArrayFrom(destinationValues)
				destination = object.Object{Kind: object.ArrayKind, Value: managedDestination}
			} else {
				destination = object.Object{Kind: object.ArrayKind, Children: destinationValues}
			}

			context, err := NewExecutionContext(4, 2, 20)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(source); err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(destination); err != nil {
				t.Fatal(err)
			}

			if err := registry.Execute("copy", context); err != nil {
				t.Fatalf("cross-representation copy failed: %v", err)
			}
			if context.OperandStack.Len() != 1 {
				t.Fatalf("successful copy left %d operands; want one destination", context.OperandStack.Len())
			}
			result, err := context.OperandStack.Pop()
			if err != nil {
				t.Fatal(err)
			}
			if tc.managedDestination {
				if result.Value != managedDestination {
					t.Fatalf("copy returned %T; want original managed destination", result.Value)
				}
				got, err := managedDestination.Values()
				if err != nil {
					t.Fatal(err)
				}
				want := []object.Object{
					{Kind: object.IntegerKind, Value: int64(31)},
					{Kind: object.IntegerKind, Value: int64(32)},
					{Kind: object.IntegerKind, Value: int64(99)},
				}
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("managed destination = %#v; want %#v", got, want)
				}
			} else {
				if result.Kind != object.ArrayKind || len(result.Children) != 3 {
					t.Fatalf("copy result = %#v; want original inline destination shape", result)
				}
				want := []object.Object{
					{Kind: object.IntegerKind, Value: int64(31)},
					{Kind: object.IntegerKind, Value: int64(32)},
					{Kind: object.IntegerKind, Value: int64(99)},
				}
				if !reflect.DeepEqual(result.Children, want) {
					t.Fatalf("inline destination = %#v; want %#v", result.Children, want)
				}
				if &result.Children[0] != &destinationValues[0] {
					t.Fatal("copy replaced inline destination Children backing storage")
				}
			}
		})
	}
}

// TestCopyMixedCompositeTypeMatrix verifies that every cross-type combination
// of arrays, strings, and dictionaries is rejected without consuming operands
// or mutating the destination composite.
func TestCopyMixedCompositeTypeMatrix(t *testing.T) {
	type composite struct {
		name     string
		make     func() object.Object
		snapshot func(object.Object) (any, error)
	}
	key := object.Object{Kind: object.LiteralNameKind, Value: "copy-matrix"}
	value := object.Object{Kind: object.IntegerKind, Value: int64(17)}
	composites := []composite{
		{
			name: "array",
			make: func() object.Object {
				return object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
					{Kind: object.IntegerKind, Value: int64(71)},
					{Kind: object.IntegerKind, Value: int64(72)},
				})}
			},
			snapshot: func(value object.Object) (any, error) {
				array, ok := value.Value.(*object.Array)
				if !ok || array == nil {
					return nil, fmt.Errorf("invalid array fixture payload %T", value.Value)
				}
				return array.Values()
			},
		},
		{
			name: "string",
			make: func() object.Object {
				return object.Object{Kind: object.StringKind, Value: object.StringFromText("destination")}
			},
			snapshot: func(value object.Object) (any, error) {
				str, ok := value.Value.(*object.String)
				if !ok || str == nil {
					return nil, fmt.Errorf("invalid string fixture payload %T", value.Value)
				}
				return str.Bytes()
			},
		},
		{
			name: "dictionary",
			make: func() object.Object {
				dictionary, err := object.NewDictionary(2)
				if err != nil {
					t.Fatal(err)
				}
				if err := dictionary.Put(key, value); err != nil {
					t.Fatal(err)
				}
				return object.Object{Kind: object.DictionaryKind, Value: dictionary}
			},
			snapshot: func(value object.Object) (any, error) {
				dictionary, ok := value.Value.(*object.Dictionary)
				if !ok || dictionary == nil {
					return nil, fmt.Errorf("invalid dictionary fixture payload %T", value.Value)
				}
				return dictionary.Entries(), nil
			},
		},
	}

	registry := NewStandardOperatorRegistry()
	for _, sourceType := range composites {
		for _, destinationType := range composites {
			if sourceType.name == destinationType.name {
				continue
			}
			t.Run(sourceType.name+"-to-"+destinationType.name, func(t *testing.T) {
				source := sourceType.make()
				destination := destinationType.make()
				beforeDestination, err := destinationType.snapshot(destination)
				if err != nil {
					t.Fatal(err)
				}

				context, err := NewExecutionContext(4, 2, 20)
				if err != nil {
					t.Fatal(err)
				}
				if err := context.OperandStack.Push(source); err != nil {
					t.Fatal(err)
				}
				if err := context.OperandStack.Push(destination); err != nil {
					t.Fatal(err)
				}
				beforeOperands := append([]object.Object(nil), context.OperandStack.values...)

				if err := registry.Execute("copy", context); err == nil {
					t.Fatalf("copy unexpectedly accepted %s source and %s destination", sourceType.name, destinationType.name)
				}
				if !reflect.DeepEqual(context.OperandStack.values, beforeOperands) {
					t.Fatalf("failed mixed copy changed operands: got %#v, want %#v", context.OperandStack.values, beforeOperands)
				}
				afterDestination, err := destinationType.snapshot(destination)
				if err != nil {
					t.Fatal(err)
				}
				if !reflect.DeepEqual(afterDestination, beforeDestination) {
					t.Fatalf("failed mixed copy mutated %s destination: before %#v, after %#v", destinationType.name, beforeDestination, afterDestination)
				}
			})
		}
	}
}

// TestStringCopyMalformedPayloadsPreserveOperandsAndDestination verifies
// typed-nil and wrong-type String payload rejection on both operand sides.
func TestStringCopyMalformedPayloadsPreserveOperandsAndDestination(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name        string
		source      object.Object
		destination object.Object
	}{
		{
			name:        "nil source string payload",
			source:      object.Object{Kind: object.StringKind, Value: (*object.String)(nil)},
			destination: object.Object{Kind: object.StringKind, Value: object.StringFromText("keep")},
		},
		{
			name:        "wrong source string payload",
			source:      object.Object{Kind: object.StringKind, Value: "not a string"},
			destination: object.Object{Kind: object.StringKind, Value: object.StringFromText("safe")},
		},
		{
			name:        "nil destination string payload",
			source:      object.Object{Kind: object.StringKind, Value: object.StringFromText("source")},
			destination: object.Object{Kind: object.StringKind, Value: (*object.String)(nil)},
		},
		{
			name:        "wrong destination string payload",
			source:      object.Object{Kind: object.StringKind, Value: object.StringFromText("source")},
			destination: object.Object{Kind: object.StringKind, Value: 123},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			context, err := NewExecutionContext(4, 2, 20)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(tc.source); err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(tc.destination); err != nil {
				t.Fatal(err)
			}
			beforeStack := append([]object.Object(nil), context.OperandStack.values...)

			var destinationObserver *object.String
			var beforeDestination []byte
			if destination, ok := tc.destination.Value.(*object.String); ok && destination != nil {
				destinationObserver = destination
				beforeDestination, err = destination.Bytes()
				if err != nil {
					t.Fatal(err)
				}
			}

			if err := registry.Execute("copy", context); err == nil {
				t.Fatal("copy unexpectedly accepted malformed string payload")
			}
			if !reflect.DeepEqual(context.OperandStack.values, beforeStack) {
				t.Fatalf("failed copy changed operands: got %#v, want %#v", context.OperandStack.values, beforeStack)
			}
			if destinationObserver != nil {
				afterDestination, err := destinationObserver.Bytes()
				if err != nil {
					t.Fatal(err)
				}
				if !bytes.Equal(afterDestination, beforeDestination) {
					t.Fatalf("failed copy changed destination: got %q, want %q", afterDestination, beforeDestination)
				}
			}
		})
	}
}

func TestArrayCopyMalformedPayloadsPreserveOperandsAndDestination(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name        string
		source      object.Object
		destination object.Object
	}{
		{name: "nil source array payload", source: object.Object{Kind: object.ArrayKind, Value: (*object.Array)(nil)}, destination: object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(91)}})}},
		{name: "wrong source array payload type", source: object.Object{Kind: object.ArrayKind, Value: "not an array"}, destination: object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(92)}})}},
		{name: "nil destination array payload", source: object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(1)}})}, destination: object.Object{Kind: object.ArrayKind, Value: (*object.Array)(nil)}},
		{name: "wrong destination array payload type", source: object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(2)}})}, destination: object.Object{Kind: object.ArrayKind, Value: 123}},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			context, err := NewExecutionContext(4, 2, 20)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(tc.source); err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(tc.destination); err != nil {
				t.Fatal(err)
			}

			beforeStack := append([]object.Object(nil), context.OperandStack.values...)
			var destinationBacking []object.Object
			if destination, ok := tc.destination.Value.(*object.Array); ok && destination != nil {
				destinationBacking, err = destination.Values()
				if err != nil {
					t.Fatal(err)
				}
			}

			if err := registry.Execute("copy", context); err == nil {
				t.Fatal("copy unexpectedly accepted malformed array payload")
			}
			if !reflect.DeepEqual(context.OperandStack.values, beforeStack) {
				t.Fatalf("failed copy changed operands: got %#v, want %#v", context.OperandStack.values, beforeStack)
			}
			if destination, ok := tc.destination.Value.(*object.Array); ok && destination != nil {
				after, valuesErr := destination.Values()
				if valuesErr != nil {
					t.Fatal(valuesErr)
				}
				if !reflect.DeepEqual(after, destinationBacking) {
					t.Fatalf("failed copy changed destination: got %#v, want %#v", after, destinationBacking)
				}
			}
		})
	}
}

func TestArrayCopyRejectsShortDestinationWithoutConsumingOperands(t *testing.T) {
	context, _ := NewExecutionContext(8, 2, 30)
	source := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(1)}, {Kind: object.IntegerKind, Value: int64(2)}})
	destination := object.ArrayFrom([]object.Object{{Kind: object.NullKind}})
	_ = context.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: source})
	_ = context.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: destination})
	before := context.OperandStack.Len()
	if err := NewStandardOperatorRegistry().Execute("copy", context); err == nil {
		t.Fatal("copy accepted undersized destination")
	}
	if context.OperandStack.Len() != before {
		t.Fatalf("copy consumed operands on failure: %d -> %d", before, context.OperandStack.Len())
	}
}

func TestStringCreationAndSharedGetInterval(t *testing.T) {
	context, _ := NewExecutionContext(16, 2, 100)
	registry := NewStandardOperatorRegistry()
	_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(4)})
	if err := registry.Execute("string", context); err != nil {
		t.Fatal(err)
	}
	value, _ := context.OperandStack.Pop()
	str, ok := value.Value.(*object.String)
	if value.Kind != object.StringKind || !ok || str.Len() != 4 {
		t.Fatalf("string result = %#v", value)
	}
	for i := 0; i < str.Len(); i++ {
		b, err := str.Get(i)
		if err != nil || b != 0 {
			t.Fatalf("new string byte %d = %d, %v", i, b, err)
		}
	}
	source := object.StringFromText("abcdef")
	sourceValue := object.Object{Kind: object.StringKind, Value: source}
	_ = context.OperandStack.Push(sourceValue)
	_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(2)})
	_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(3)})
	if err := registry.Execute("getinterval", context); err != nil {
		t.Fatal(err)
	}
	viewValue, _ := context.OperandStack.Pop()
	view := viewValue.Value.(*object.String)
	if got, _ := view.Text(); got != "cde" {
		t.Fatalf("interval text = %q", got)
	}
	if err := view.Put(0, 'X'); err != nil {
		t.Fatal(err)
	}
	if got, _ := source.Text(); got != "abXdef" {
		t.Fatalf("interval did not share storage: %q", got)
	}
}

func TestArrayGetIntervalSharesStorageAndPutIntervalMutates(t *testing.T) {
	context, _ := NewExecutionContext(16, 2, 100)
	registry := NewStandardOperatorRegistry()
	source := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(1)}, {Kind: object.IntegerKind, Value: int64(2)}, {Kind: object.IntegerKind, Value: int64(3)}})
	sourceValue := object.Object{Kind: object.ArrayKind, Value: source}
	_ = context.OperandStack.Push(sourceValue)
	_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
	_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(2)})
	if err := registry.Execute("getinterval", context); err != nil {
		t.Fatal(err)
	}
	viewValue, _ := context.OperandStack.Pop()
	view := viewValue.Value.(*object.Array)
	if err := view.Put(0, object.Object{Kind: object.IntegerKind, Value: int64(8)}); err != nil {
		t.Fatal(err)
	}
	if got, _ := source.Get(1); got.Value != int64(8) {
		t.Fatalf("array interval did not share storage: %#v", got)
	}
	destination := object.ArrayFrom([]object.Object{{Kind: object.NullKind}, {Kind: object.NullKind}, {Kind: object.NullKind}, {Kind: object.NullKind}})
	replacement := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(7)}, {Kind: object.IntegerKind, Value: int64(9)}})
	_ = context.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: destination})
	_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
	_ = context.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: replacement})
	if err := registry.Execute("putinterval", context); err != nil {
		t.Fatal(err)
	}
	for i, want := range []int64{7, 9} {
		got, err := destination.Get(i + 1)
		if err != nil || got.Value != want {
			t.Fatalf("putinterval item %d = %#v, %v", i, got, err)
		}
	}
}

func TestSearchAndAnchorSearchReturnPostScriptStackOrder(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, test := range []struct {
		name, op, source, seek string
		found                  bool
	}{
		{name: "middle match", op: "search", source: "alphabet", seek: "pha", found: true},
		{name: "anchor match", op: "anchorsearch", source: "alphabet", seek: "alp", found: true},
		{name: "anchor mismatch", op: "anchorsearch", source: "alphabet", seek: "pha", found: false},
		{name: "no match", op: "search", source: "alphabet", seek: "xyz", found: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			context, _ := NewExecutionContext(12, 2, 100)
			source := object.StringFromText(test.source)
			seek := object.StringFromText(test.seek)
			sourceValue := object.Object{Kind: object.StringKind, Value: source}
			_ = context.OperandStack.Push(sourceValue)
			_ = context.OperandStack.Push(object.Object{Kind: object.StringKind, Value: seek})
			if err := registry.Execute(test.op, context); err != nil {
				t.Fatal(err)
			}
			flag, _ := context.OperandStack.Pop()
			got, ok := flag.Value.(bool)
			if flag.Kind != object.BooleanKind || !ok || got != test.found {
				t.Fatalf("search flag = %#v", flag)
			}
			if !test.found {
				original, _ := context.OperandStack.Pop()
				if original.Value != source {
					t.Fatal("failed search did not return original source string")
				}
				return
			}
			pre, _ := context.OperandStack.Pop()
			match, _ := context.OperandStack.Pop()
			post, _ := context.OperandStack.Pop()
			preText, _ := pre.Value.(*object.String).Text()
			matchText, _ := match.Value.(*object.String).Text()
			postText, _ := post.Value.(*object.String).Text()
			if test.op == "anchorsearch" {
				if preText != "" || matchText != "alp" || postText != "habet" {
					t.Fatalf("anchor result pre=%q match=%q post=%q", preText, matchText, postText)
				}
			} else if preText != "al" || matchText != "pha" || postText != "bet" {
				t.Fatalf("search result pre=%q match=%q post=%q", preText, matchText, postText)
			}
		})
	}
}

func TestStringSearchIntervalsAndEqualityRejectErrorsWithoutConsuming(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, test := range []struct {
		name, op string
		values   []object.Object
	}{
		{name: "negative interval", op: "getinterval", values: []object.Object{{Kind: object.StringKind, Value: object.StringFromText("abc")}, {Kind: object.IntegerKind, Value: int64(-1)}, {Kind: object.IntegerKind, Value: int64(1)}}},
		{name: "interval past end", op: "getinterval", values: []object.Object{{Kind: object.StringKind, Value: object.StringFromText("abc")}, {Kind: object.IntegerKind, Value: int64(2)}, {Kind: object.IntegerKind, Value: int64(2)}}},
		{name: "readonly putinterval", op: "putinterval", values: []object.Object{{Kind: object.StringKind, Value: func() *object.String { s := object.StringFromText("abc"); _ = s.SetAccess(object.ReadOnly); return s }()}, {Kind: object.IntegerKind, Value: int64(0)}, {Kind: object.StringKind, Value: object.StringFromText("z")}}},
		{name: "search wrong type", op: "search", values: []object.Object{{Kind: object.IntegerKind, Value: int64(1)}, {Kind: object.StringKind, Value: object.StringFromText("a")}}},
		{name: "eq underflow", op: "eq", values: []object.Object{{Kind: object.IntegerKind, Value: int64(1)}}},
	} {
		t.Run(test.name, func(t *testing.T) {
			context, _ := NewExecutionContext(8, 2, 100)
			for _, v := range test.values {
				_ = context.OperandStack.Push(v)
			}
			before := context.OperandStack.Len()
			if err := registry.Execute(test.op, context); err == nil {
				t.Fatal("invalid operands accepted")
			}
			if context.OperandStack.Len() != before {
				t.Fatalf("failure consumed operands: %d -> %d", before, context.OperandStack.Len())
			}
		})
	}
}

func TestEqualityComparesNumbersScalarsAndCompositeIdentity(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	sharedString := object.StringFromText("same")
	tests := []struct {
		name        string
		left, right object.Object
		want        bool
	}{
		{name: "integer-real", left: object.Object{Kind: object.IntegerKind, Value: int64(3)}, right: object.Object{Kind: object.RealKind, Value: 3.0}, want: true},
		{name: "different numeric", left: object.Object{Kind: object.IntegerKind, Value: int64(3)}, right: object.Object{Kind: object.RealKind, Value: 4.0}, want: false},
		{name: "same string reference", left: object.Object{Kind: object.StringKind, Value: sharedString}, right: object.Object{Kind: object.StringKind, Value: sharedString}, want: true},
		{name: "distinct strings with equal contents", left: object.Object{Kind: object.StringKind, Value: object.StringFromText("same")}, right: object.Object{Kind: object.StringKind, Value: object.StringFromText("same")}, want: false},
		{name: "same array reference", left: object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(nil)}, right: object.Object{Kind: object.ArrayKind, Value: nil}, want: false},
	}
	array := object.ArrayFrom(nil)
	tests = append(tests, struct {
		name        string
		left, right object.Object
		want        bool
	}{name: "array identity", left: object.Object{Kind: object.ArrayKind, Value: array}, right: object.Object{Kind: object.ArrayKind, Value: array}, want: true})
	procedureIdentity := &object.Identity{}
	tests = append(tests,
		struct {
			name        string
			left, right object.Object
			want        bool
		}{name: "same empty procedure identity", left: object.Object{Kind: object.ProcedureKind, Identity: procedureIdentity}, right: object.Object{Kind: object.ProcedureKind, Identity: procedureIdentity}, want: true},
		struct {
			name        string
			left, right object.Object
			want        bool
		}{name: "distinct empty procedure identities", left: object.Object{Kind: object.ProcedureKind, Identity: &object.Identity{}}, right: object.Object{Kind: object.ProcedureKind, Identity: &object.Identity{}}, want: false},
		struct {
			name        string
			left, right object.Object
			want        bool
		}{name: "empty procedures without identity", left: object.Object{Kind: object.ProcedureKind}, right: object.Object{Kind: object.ProcedureKind}, want: false},
	)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, _ := NewExecutionContext(4, 2, 100)
			_ = context.OperandStack.Push(test.left)
			_ = context.OperandStack.Push(test.right)
			if err := registry.Execute("eq", context); err != nil {
				t.Fatal(err)
			}
			got, _ := context.OperandStack.Pop()
			if got.Kind != object.BooleanKind || got.Value != test.want {
				t.Fatalf("eq = %#v, want %v", got, test.want)
			}
		})
	}
	context, _ := NewExecutionContext(4, 2, 100)
	_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
	_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(2)})
	if err := registry.Execute("ne", context); err != nil {
		t.Fatal(err)
	}
	if got, _ := context.OperandStack.Pop(); got.Kind != object.BooleanKind || got.Value != true {
		t.Fatalf("ne result = %#v", got)
	}
}

func TestInterpreterNormalizesSourceStringLiteralsForRuntimeMutation(t *testing.T) {
	context, _ := NewExecutionContext(16, 2, 100)
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 16)
	if err != nil {
		t.Fatal(err)
	}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.StringKind, Value: "abc"},
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.IntegerKind, Value: int64('Z')},
		{Kind: object.NameKind, Value: "put", Executable: true},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatal(err)
	}
	value, err := context.OperandStack.Pop()
	if err != nil {
		t.Fatal(err)
	}
	str, ok := value.Value.(*object.String)
	if value.Kind != object.StringKind || !ok {
		t.Fatalf("runtime string literal was not normalized: %#v", value)
	}
	if got, err := str.Text(); err != nil || got != "aZc" {
		t.Fatalf("mutated source literal = %q, %v", got, err)
	}
}

func TestSearchPreflightsResultStackCapacity(t *testing.T) {
	context, _ := NewExecutionContext(3, 2, 20)
	source := object.StringFromText("abc")
	_ = context.OperandStack.Push(object.Object{Kind: object.StringKind, Value: source})
	_ = context.OperandStack.Push(object.Object{Kind: object.StringKind, Value: object.StringFromText("b")})
	if err := NewStandardOperatorRegistry().Execute("search", context); !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("search overflow error = %v", err)
	}
	if context.OperandStack.Len() != 2 {
		t.Fatalf("search consumed operands on overflow: depth %d", context.OperandStack.Len())
	}
}

func TestStringPutIntervalAndEmptySearch(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, _ := NewExecutionContext(12, 2, 100)
	destination := object.StringFromText("abcdef")
	replacement := object.StringFromText("XY")
	_ = context.OperandStack.Push(object.Object{Kind: object.StringKind, Value: destination})
	_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(2)})
	_ = context.OperandStack.Push(object.Object{Kind: object.StringKind, Value: replacement})
	if err := registry.Execute("putinterval", context); err != nil {
		t.Fatal(err)
	}
	if got, err := destination.Text(); err != nil || got != "abXYef" {
		t.Fatalf("string putinterval = %q, %v", got, err)
	}
	context.OperandStack.Clear()
	source := object.StringFromText("abc")
	_ = context.OperandStack.Push(object.Object{Kind: object.StringKind, Value: source})
	_ = context.OperandStack.Push(object.Object{Kind: object.StringKind, Value: object.StringFromText("")})
	if err := registry.Execute("search", context); err != nil {
		t.Fatal(err)
	}
	if got, _ := context.OperandStack.Pop(); got.Kind != object.BooleanKind || got.Value != true {
		t.Fatalf("empty search flag = %#v", got)
	}
	pre, _ := context.OperandStack.Pop()
	match, _ := context.OperandStack.Pop()
	post, _ := context.OperandStack.Pop()
	preText, _ := pre.Value.(*object.String).Text()
	matchText, _ := match.Value.(*object.String).Text()
	postText, _ := post.Value.(*object.String).Text()
	if preText != "" || matchText != "" || postText != "abc" {
		t.Fatalf("empty search slices = %q / %q / %q", preText, matchText, postText)
	}
}

func TestTypeOperatorReturnsPostScriptTypeNames(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name  string
		value object.Object
		want  string
	}{
		{name: "integer", value: object.Object{Kind: object.IntegerKind, Value: int64(1)}, want: "integertype"},
		{name: "real", value: object.Object{Kind: object.RealKind, Value: 1.5}, want: "realtype"},
		{name: "boolean", value: object.Object{Kind: object.BooleanKind, Value: true}, want: "booleantype"},
		{name: "string", value: object.Object{Kind: object.StringKind, Value: "abc"}, want: "stringtype"},
		{name: "literal name", value: object.Object{Kind: object.LiteralNameKind, Value: "x"}, want: "nametype"},
		{name: "array", value: object.Object{Kind: object.ArrayKind, Children: []object.Object{}}, want: "arraytype"},
		{name: "procedure", value: object.Object{Kind: object.ProcedureKind}, want: "arraytype"},
		{name: "dictionary", value: object.Object{Kind: object.DictionaryKind, Value: func() *object.Dictionary { d, _ := object.NewDictionary(2); return d }()}, want: "dicttype"},
		{name: "operator", value: object.Object{Kind: object.OperatorKind, Value: "add"}, want: "operatortype"},
		{name: "null", value: object.Object{Kind: object.NullKind}, want: "nulltype"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, _ := NewExecutionContext(4, 2, 100)
			_ = context.OperandStack.Push(test.value)
			if err := registry.Execute("type", context); err != nil {
				t.Fatal(err)
			}
			got, err := context.OperandStack.Pop()
			if err != nil || got.Kind != object.LiteralNameKind || got.Value != test.want {
				t.Fatalf("type result = %#v, %v; want %q", got, err, test.want)
			}
		})
	}
}

func TestAccessOperatorsRestrictSharedRuntimeComposites(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	array := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(1)}})
	context, _ := NewExecutionContext(8, 2, 100)
	_ = context.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: array})
	_ = context.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: array})
	if err := registry.Execute("readonly", context); err != nil {
		t.Fatal(err)
	}
	if array.Access() != object.ReadOnly {
		t.Fatalf("array access = %v", array.Access())
	}
	if err := array.Put(0, object.Object{Kind: object.IntegerKind, Value: int64(2)}); err == nil {
		t.Fatal("readonly array accepted mutation")
	}
	alias, _ := context.OperandStack.Pop()
	if alias.Value != array {
		t.Fatal("readonly replaced shared array identity")
	}

	str := object.StringFromText("abc")
	_ = context.OperandStack.Push(object.Object{Kind: object.StringKind, Value: str})
	if err := registry.Execute("executeonly", context); err != nil {
		t.Fatal(err)
	}
	if str.Access() != object.ExecuteOnly || !str.CanExecute() {
		t.Fatalf("executeonly access = %v", str.Access())
	}
	if _, err := str.Get(0); err == nil {
		t.Fatal("executeonly string remained readable")
	}

	dict, _ := object.NewDictionary(2)
	_ = dict.Put(object.Object{Kind: object.LiteralNameKind, Value: "k"}, object.Object{Kind: object.IntegerKind, Value: int64(1)})
	_ = context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: dict})
	if err := registry.Execute("noaccess", context); err != nil {
		t.Fatal(err)
	}
	if dict.Access() != object.NoAccess {
		t.Fatalf("dictionary access = %v", dict.Access())
	}
	if _, _, err := dict.Get(object.Object{Kind: object.LiteralNameKind, Value: "k"}); err == nil {
		t.Fatal("noaccess dictionary remained readable")
	}
	if err := dict.Put(object.Object{Kind: object.LiteralNameKind, Value: "x"}, object.Object{Kind: object.NullKind}); err == nil {
		t.Fatal("noaccess dictionary remained writable")
	}
}

func TestInterpreterNormalizesLiteralArraysIntoSharedRuntimeReferences(t *testing.T) {
	context, _ := NewExecutionContext(12, 2, 100)
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 20)
	if err != nil {
		t.Fatal(err)
	}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.ArrayKind, Children: []object.Object{{Kind: object.IntegerKind, Value: int64(4)}}},
		{Kind: object.NameKind, Value: "dup", Executable: true},
		{Kind: object.NameKind, Value: "readonly", Executable: true},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatal(err)
	}
	first, _ := context.OperandStack.Pop()
	second, _ := context.OperandStack.Pop()
	a, ok := first.Value.(*object.Array)
	b, bok := second.Value.(*object.Array)
	if !ok || !bok || a != b {
		t.Fatalf("literal array aliases were not normalized to same reference: %#v / %#v", first, second)
	}
	if a.Access() != object.ReadOnly {
		t.Fatalf("aliased array access = %v", a.Access())
	}
}

func TestCvxAndCvlitConvertNamesAndCompositeAttributes(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, _ := NewExecutionContext(8, 2, 100)
	_ = context.OperandStack.Push(object.Object{Kind: object.LiteralNameKind, Value: "sample"})
	if err := registry.Execute("cvx", context); err != nil {
		t.Fatal(err)
	}
	name, _ := context.OperandStack.Peek(0)
	if name.Kind != object.NameKind || !name.Executable {
		t.Fatalf("cvx name = %#v", name)
	}
	if err := registry.Execute("cvlit", context); err != nil {
		t.Fatal(err)
	}
	name, _ = context.OperandStack.Pop()
	if name.Kind != object.LiteralNameKind || name.Executable {
		t.Fatalf("cvlit name = %#v", name)
	}
	array := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(nil)}
	_ = context.OperandStack.Push(array)
	if err := registry.Execute("cvx", context); err != nil {
		t.Fatal(err)
	}
	converted, _ := context.OperandStack.Pop()
	if !converted.Executable {
		t.Fatalf("cvx array executable = %#v", converted)
	}
	_ = context.OperandStack.Push(converted)
	if err := registry.Execute("cvlit", context); err != nil {
		t.Fatal(err)
	}
	converted, _ = context.OperandStack.Pop()
	if converted.Executable {
		t.Fatalf("cvlit array executable = %#v", converted)
	}
}

func TestNumericAndNameConversionOperators(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name, op string
		input    object.Object
		wantKind object.Kind
		want     any
	}{
		{name: "cvi integer", op: "cvi", input: object.Object{Kind: object.RealKind, Value: 3.9}, wantKind: object.IntegerKind, want: int64(3)},
		{name: "cvi negative", op: "cvi", input: object.Object{Kind: object.RealKind, Value: -3.9}, wantKind: object.IntegerKind, want: int64(-3)},
		{name: "cvi string", op: "cvi", input: object.Object{Kind: object.StringKind, Value: "42.8"}, wantKind: object.IntegerKind, want: int64(42)},
		{name: "cvi string int64 max exact", op: "cvi", input: object.Object{Kind: object.StringKind, Value: "9223372036854775807"}, wantKind: object.IntegerKind, want: int64(math.MaxInt64)},
		{name: "cvi string int64 min exact", op: "cvi", input: object.Object{Kind: object.StringKind, Value: "-9223372036854775808"}, wantKind: object.IntegerKind, want: int64(math.MinInt64)},
		{name: "cvi decimal max boundary", op: "cvi", input: object.Object{Kind: object.StringKind, Value: "9223372036854775807.0"}, wantKind: object.IntegerKind, want: int64(math.MaxInt64)},
		{name: "cvi decimal max fractional truncation", op: "cvi", input: object.Object{Kind: object.StringKind, Value: "9223372036854775807.9"}, wantKind: object.IntegerKind, want: int64(math.MaxInt64)},
		{name: "cvi decimal min fractional truncation", op: "cvi", input: object.Object{Kind: object.StringKind, Value: "-9223372036854775808.9"}, wantKind: object.IntegerKind, want: int64(math.MinInt64)},
		{name: "cvi positive exponent", op: "cvi", input: object.Object{Kind: object.StringKind, Value: "1e3"}, wantKind: object.IntegerKind, want: int64(1000)},
		{name: "cvi negative exponent truncates to zero", op: "cvi", input: object.Object{Kind: object.StringKind, Value: "1e-3"}, wantKind: object.IntegerKind, want: int64(0)},
		{name: "cvi fractional exponent", op: "cvi", input: object.Object{Kind: object.StringKind, Value: "12.34e2"}, wantKind: object.IntegerKind, want: int64(1234)},
		{name: "cvi negative fractional exponent", op: "cvi", input: object.Object{Kind: object.StringKind, Value: "-123.45e-1"}, wantKind: object.IntegerKind, want: int64(-12)},
		{name: "cvi zero with large exponent", op: "cvi", input: object.Object{Kind: object.StringKind, Value: "0e999999999999999999"}, wantKind: object.IntegerKind, want: int64(0)},
		{name: "cvr integer", op: "cvr", input: object.Object{Kind: object.IntegerKind, Value: int64(7)}, wantKind: object.RealKind, want: float64(7)},
		{name: "cvr string", op: "cvr", input: object.Object{Kind: object.StringKind, Value: "2.25"}, wantKind: object.RealKind, want: float64(2.25)},
		{name: "cvn string", op: "cvn", input: object.Object{Kind: object.StringKind, Value: "token"}, wantKind: object.NameKind, want: "token"},
		{name: "cvn literal name", op: "cvn", input: object.Object{Kind: object.LiteralNameKind, Value: "token"}, wantKind: object.NameKind, want: "token"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, _ := NewExecutionContext(4, 2, 100)
			_ = context.OperandStack.Push(test.input)
			if err := registry.Execute(test.op, context); err != nil {
				t.Fatal(err)
			}
			got, err := context.OperandStack.Pop()
			if err != nil || got.Kind != test.wantKind || got.Value != test.want {
				t.Fatalf("%s result = %#v, %v; want kind=%v value=%v", test.op, got, err, test.wantKind, test.want)
			}
		})
	}
}

func TestConversionsAndAccessFailuresPreserveOperands(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name, op string
		input    object.Object
	}{
		{name: "cvi invalid text", op: "cvi", input: object.Object{Kind: object.StringKind, Value: "not-a-number"}},
		{name: "cvi decimal above max", op: "cvi", input: object.Object{Kind: object.StringKind, Value: "9223372036854775808.0"}},
		{name: "cvi decimal below min", op: "cvi", input: object.Object{Kind: object.StringKind, Value: "-9223372036854775809.0"}},
		{name: "cvi exponent overflow", op: "cvi", input: object.Object{Kind: object.StringKind, Value: "1e30"}},
		{name: "cvi malformed exponent", op: "cvi", input: object.Object{Kind: object.StringKind, Value: "1e+"}},
		{name: "cvi overflow", op: "cvi", input: object.Object{Kind: object.RealKind, Value: math.Inf(1)}},
		{name: "cvr invalid type", op: "cvr", input: object.Object{Kind: object.BooleanKind, Value: true}},
		{name: "cvn invalid type", op: "cvn", input: object.Object{Kind: object.IntegerKind, Value: int64(1)}},
		{name: "type invalid", op: "type", input: object.Object{Kind: object.InvalidKind}},
		{name: "readonly scalar", op: "readonly", input: object.Object{Kind: object.IntegerKind, Value: int64(1)}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, _ := NewExecutionContext(4, 2, 100)
			_ = context.OperandStack.Push(test.input)
			if err := registry.Execute(test.op, context); err == nil {
				t.Fatal("invalid operand accepted")
			}
			if context.OperandStack.Len() != 1 {
				t.Fatalf("failure consumed operand: depth=%d", context.OperandStack.Len())
			}
		})
	}
}

func TestExecuteOnlyArrayRemainsExecutableButNotReadable(t *testing.T) {
	array := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(73)}})
	if err := array.SetAccess(object.ExecuteOnly); err != nil {
		t.Fatal(err)
	}
	if _, err := array.Values(); err == nil {
		t.Fatal("execute-only array exposed readable values")
	}
	if !array.CanExecute() {
		t.Fatal("execute-only array lost execute permission")
	}
	context, _ := NewExecutionContext(8, 2, 100)
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 16)
	if err != nil {
		t.Fatal(err)
	}
	program := &object.Program{Objects: []object.Object{{Kind: object.ArrayKind, Value: array, Executable: true}}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute-only array failed to execute: %v", err)
	}
	got, err := context.OperandStack.Pop()
	if err != nil || got.Kind != object.IntegerKind || got.Value != int64(73) {
		t.Fatalf("execute-only array result = %#v, %v", got, err)
	}
}

func TestCvlitConvertsProcedureIntoLiteralArray(t *testing.T) {
	context, _ := NewExecutionContext(4, 2, 100)
	procedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{{Kind: object.IntegerKind, Value: int64(5)}}}
	_ = context.OperandStack.Push(procedure)
	if err := NewStandardOperatorRegistry().Execute("cvlit", context); err != nil {
		t.Fatal(err)
	}
	got, err := context.OperandStack.Pop()
	if err != nil || got.Kind != object.ArrayKind || got.Executable {
		t.Fatalf("cvlit procedure = %#v, %v", got, err)
	}
	array, ok := got.Value.(*object.Array)
	if !ok || array.Len() != 1 {
		t.Fatalf("cvlit procedure backing array = %#v", got.Value)
	}
}

func TestCVSWritesBoundedBufferAndReturnsPrefixView(t *testing.T) {
	context, _ := NewExecutionContext(8, 2, 100)
	buffer := object.StringFromText("..............")
	_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(-12345)})
	_ = context.OperandStack.Push(object.Object{Kind: object.StringKind, Value: buffer})
	if err := NewStandardOperatorRegistry().Execute("cvs", context); err != nil {
		t.Fatal(err)
	}
	result, err := context.OperandStack.Pop()
	if err != nil || result.Kind != object.StringKind {
		t.Fatalf("cvs result = %#v, %v", result, err)
	}
	view := result.Value.(*object.String)
	if view.Len() != 6 {
		t.Fatalf("cvs result length = %d", view.Len())
	}
	if got, _ := view.Text(); got != "-12345" {
		t.Fatalf("cvs result text = %q", got)
	}
	if got, _ := buffer.Text(); got != "-12345........" {
		t.Fatalf("cvs buffer = %q", got)
	}
}

func TestCVRSFormatsRadicesAndSignedMinimum(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name   string
		number int64
		radix  int64
		want   string
	}{
		{name: "binary", number: 42, radix: 2, want: "101010"},
		{name: "hex", number: 255, radix: 16, want: "ff"},
		{name: "base36", number: 35, radix: 36, want: "z"},
		{name: "negative", number: -31, radix: 16, want: "-1f"},
		{name: "minimum int64", number: math.MinInt64, radix: 16, want: "-8000000000000000"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, _ := NewExecutionContext(8, 2, 100)
			buffer := object.StringFromText("................................")
			_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: test.number})
			_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: test.radix})
			_ = context.OperandStack.Push(object.Object{Kind: object.StringKind, Value: buffer})
			if err := registry.Execute("cvrs", context); err != nil {
				t.Fatal(err)
			}
			result, _ := context.OperandStack.Pop()
			got, err := result.Value.(*object.String).Text()
			if err != nil || got != test.want {
				t.Fatalf("cvrs = %q, %v; want %q", got, err, test.want)
			}
		})
	}
}

func TestCVSAndCVRSFailuresPreserveOperandsAndBuffer(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name, operator string
		values         []object.Object
	}{
		{name: "cvs too small", operator: "cvs", values: []object.Object{{Kind: object.IntegerKind, Value: int64(12345)}, {Kind: object.StringKind, Value: object.StringFromText("..")}}},
		{name: "cvs readonly", operator: "cvs", values: []object.Object{{Kind: object.IntegerKind, Value: int64(1)}, {Kind: object.StringKind, Value: func() *object.String { s := object.StringFromText("..."); _ = s.SetAccess(object.ReadOnly); return s }()}}},
		{name: "cvrs invalid radix", operator: "cvrs", values: []object.Object{{Kind: object.IntegerKind, Value: int64(10)}, {Kind: object.IntegerKind, Value: int64(1)}, {Kind: object.StringKind, Value: object.StringFromText("....")}}},
		{name: "cvrs wrong number", operator: "cvrs", values: []object.Object{{Kind: object.RealKind, Value: 1.5}, {Kind: object.IntegerKind, Value: int64(10)}, {Kind: object.StringKind, Value: object.StringFromText("....")}}},
		{name: "cvrs too small", operator: "cvrs", values: []object.Object{{Kind: object.IntegerKind, Value: int64(65535)}, {Kind: object.IntegerKind, Value: int64(16)}, {Kind: object.StringKind, Value: object.StringFromText("..")}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, _ := NewExecutionContext(8, 2, 100)
			for _, value := range test.values {
				_ = context.OperandStack.Push(value)
			}
			before := context.OperandStack.Len()
			buffer := test.values[len(test.values)-1].Value.(*object.String)
			beforeBytes, _ := buffer.Bytes()
			if err := registry.Execute(test.operator, context); err == nil {
				t.Fatal("invalid conversion succeeded")
			}
			if context.OperandStack.Len() != before {
				t.Fatalf("failure consumed operands: %d != %d", context.OperandStack.Len(), before)
			}
			afterBytes, _ := buffer.Bytes()
			if string(afterBytes) != string(beforeBytes) {
				t.Fatalf("failure mutated buffer: %q -> %q", beforeBytes, afterBytes)
			}
		})
	}
}

func TestExecRunsParsedStringAndExecuteOnlyString(t *testing.T) {
	context, _ := NewExecutionContext(16, 2, 100)
	source := object.StringFromText("2 3 add")
	if err := source.SetAccess(object.ExecuteOnly); err != nil {
		t.Fatal(err)
	}
	if _, err := source.Bytes(); err == nil {
		t.Fatal("execute-only source was readable")
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil {
		t.Fatal(err)
	}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.StringKind, Value: source},
		{Kind: object.NameKind, Value: "exec", Executable: true},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatal(err)
	}
	result, err := context.OperandStack.Pop()
	if err != nil || result.Kind != object.IntegerKind || result.Value != int64(5) {
		t.Fatalf("exec string result = %#v, %v", result, err)
	}
}

func TestExecStringParseFailurePreservesOperand(t *testing.T) {
	context, _ := NewExecutionContext(8, 2, 100)
	source := object.StringFromText("[1 2")
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 16)
	if err != nil {
		t.Fatal(err)
	}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.StringKind, Value: source},
		{Kind: object.NameKind, Value: "exec", Executable: true},
	}}
	if err := interpreter.Execute(program); err == nil {
		t.Fatal("malformed executable string parsed successfully")
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("exec parse failure consumed source: depth=%d", context.OperandStack.Len())
	}
	if context.ExecutionStack != nil && context.ExecutionStack.Len() != 0 {
		t.Fatalf("execution stack retained failed parse work: %d", context.ExecutionStack.Len())
	}
}

func TestRelationalOperatorsCompareIntegersAndRealsExactly(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name, operator string
		left, right    object.Object
		want           bool
	}{
		{"lt integers", "lt", object.Object{Kind: object.IntegerKind, Value: int64(2)}, object.Object{Kind: object.IntegerKind, Value: int64(3)}, true},
		{"le equal", "le", object.Object{Kind: object.RealKind, Value: 2.5}, object.Object{Kind: object.RealKind, Value: 2.5}, true},
		{"gt mixed", "gt", object.Object{Kind: object.IntegerKind, Value: int64(4)}, object.Object{Kind: object.RealKind, Value: 3.5}, true},
		{"ge mixed equal", "ge", object.Object{Kind: object.IntegerKind, Value: int64(4)}, object.Object{Kind: object.RealKind, Value: 4.0}, true},
		{"lt false", "lt", object.Object{Kind: object.IntegerKind, Value: int64(5)}, object.Object{Kind: object.IntegerKind, Value: int64(3)}, false},
		{"int64 precision", "gt", object.Object{Kind: object.IntegerKind, Value: int64(9007199254740993)}, object.Object{Kind: object.RealKind, Value: float64(9007199254740992)}, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, _ := NewExecutionContext(4, 2, 100)
			_ = context.OperandStack.Push(test.left)
			_ = context.OperandStack.Push(test.right)
			if err := registry.Execute(test.operator, context); err != nil {
				t.Fatal(err)
			}
			got, err := context.OperandStack.Pop()
			if err != nil || got.Kind != object.BooleanKind || got.Value != test.want {
				t.Fatalf("%s = %#v, %v; want %v", test.operator, got, err, test.want)
			}
			if context.OperandStack.Len() != 0 {
				t.Fatalf("stack length = %d, want 0", context.OperandStack.Len())
			}
		})
	}
}

func TestNumericEqualityAtFloatAndInt64Boundaries(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name        string
		left, right object.Object
		want        bool
	}{
		{"2^53 exact integer and real", object.Object{Kind: object.IntegerKind, Value: int64(1 << 53)}, object.Object{Kind: object.RealKind, Value: float64(1 << 53)}, true},
		{"2^53 plus one is not rounded equal", object.Object{Kind: object.IntegerKind, Value: int64(1<<53) + 1}, object.Object{Kind: object.RealKind, Value: float64(1 << 53)}, false},
		{"2^53 plus one differs from next float", object.Object{Kind: object.IntegerKind, Value: int64(1<<53) + 1}, object.Object{Kind: object.RealKind, Value: math.Nextafter(float64(1<<53), math.Inf(1))}, false},
		{"2^53 plus two exact next float", object.Object{Kind: object.IntegerKind, Value: int64(1<<53) + 2}, object.Object{Kind: object.RealKind, Value: math.Nextafter(float64(1<<53), math.Inf(1))}, true},
		{"minimum int64 exact real", object.Object{Kind: object.IntegerKind, Value: int64(math.MinInt64)}, object.Object{Kind: object.RealKind, Value: -0x1p63}, true},
		{"maximum int64 not rounded to 2^63", object.Object{Kind: object.IntegerKind, Value: int64(math.MaxInt64)}, object.Object{Kind: object.RealKind, Value: 0x1p63}, false},
		{"integer differs from fractional real", object.Object{Kind: object.IntegerKind, Value: int64(1)}, object.Object{Kind: object.RealKind, Value: math.Nextafter(1, 2)}, false},
		{"zero equals negative zero", object.Object{Kind: object.IntegerKind, Value: int64(0)}, object.Object{Kind: object.RealKind, Value: math.Copysign(0, -1)}, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			for _, operator := range []string{"eq", "ne"} {
				context, _ := NewExecutionContext(4, 2, 100)
				_ = context.OperandStack.Push(test.left)
				_ = context.OperandStack.Push(test.right)
				if err := registry.Execute(operator, context); err != nil {
					t.Fatal(err)
				}
				got, err := context.OperandStack.Pop()
				want := test.want
				if operator == "ne" {
					want = !want
				}
				if err != nil || got.Kind != object.BooleanKind || got.Value != want {
					t.Errorf("%s = %#v, %v; want %v", operator, got, err, want)
				}
			}
		})
	}
}

func TestRelationalOperatorsAtNumericBoundaries(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name, operator string
		left, right    object.Object
		want           bool
	}{
		{"lt adjacent above 2^53", "lt", object.Object{Kind: object.IntegerKind, Value: int64(1 << 53)}, object.Object{Kind: object.IntegerKind, Value: int64(1<<53) + 1}, true},
		{"gt adjacent above 2^53 mixed", "gt", object.Object{Kind: object.IntegerKind, Value: int64(1<<53) + 1}, object.Object{Kind: object.RealKind, Value: float64(1 << 53)}, true},
		{"lt maximum int64 and 2^63", "lt", object.Object{Kind: object.IntegerKind, Value: int64(math.MaxInt64)}, object.Object{Kind: object.RealKind, Value: 0x1p63}, true},
		{"gt minimum int64 and below", "gt", object.Object{Kind: object.RealKind, Value: math.Nextafter(-0x1p63, math.Inf(-1))}, object.Object{Kind: object.IntegerKind, Value: int64(math.MinInt64)}, false},
		{"lt zero and smallest subnormal", "lt", object.Object{Kind: object.IntegerKind, Value: int64(0)}, object.Object{Kind: object.RealKind, Value: math.SmallestNonzeroFloat64}, true},
		{"le signed zero", "le", object.Object{Kind: object.IntegerKind, Value: int64(0)}, object.Object{Kind: object.RealKind, Value: math.Copysign(0, -1)}, true},
		{"ge signed zero", "ge", object.Object{Kind: object.RealKind, Value: math.Copysign(0, -1)}, object.Object{Kind: object.IntegerKind, Value: int64(0)}, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, _ := NewExecutionContext(4, 2, 100)
			_ = context.OperandStack.Push(test.left)
			_ = context.OperandStack.Push(test.right)
			if err := registry.Execute(test.operator, context); err != nil {
				t.Fatal(err)
			}
			got, err := context.OperandStack.Pop()
			if err != nil || got.Kind != object.BooleanKind || got.Value != test.want {
				t.Fatalf("%s = %#v, %v; want %v", test.operator, got, err, test.want)
			}
			if context.OperandStack.Len() != 0 {
				t.Fatalf("stack length = %d, want 0", context.OperandStack.Len())
			}
		})
	}
}

func TestRelationalOperatorsRejectAllNonFiniteRealsWithoutMutation(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, number := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		for _, operator := range []string{"lt", "le", "gt", "ge"} {
			context, _ := NewExecutionContext(4, 2, 100)
			left := object.Object{Kind: object.IntegerKind, Value: int64(1)}
			right := object.Object{Kind: object.RealKind, Value: number}
			_ = context.OperandStack.Push(left)
			_ = context.OperandStack.Push(right)
			if err := registry.Execute(operator, context); err == nil {
				t.Errorf("%s accepted non-finite real %v", operator, number)
			}
			if context.OperandStack.Len() != 2 {
				t.Errorf("%s consumed operands for non-finite real %v", operator, number)
			}
		}
	}
}

func TestRelationalOperatorsRejectInvalidOperandsWithoutMutation(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		operator    string
		left, right object.Object
	}{
		{"lt", object.Object{Kind: object.BooleanKind, Value: true}, object.Object{Kind: object.IntegerKind, Value: int64(1)}},
		{"le", object.Object{Kind: object.IntegerKind, Value: "bad"}, object.Object{Kind: object.IntegerKind, Value: int64(1)}},
		{"gt", object.Object{Kind: object.RealKind, Value: math.NaN()}, object.Object{Kind: object.RealKind, Value: 1.0}},
		{"ge", object.Object{Kind: object.IntegerKind, Value: int64(1)}, object.Object{Kind: object.StringKind, Value: object.StringFromText("x")}},
	}
	for _, test := range tests {
		context, _ := NewExecutionContext(4, 2, 100)
		_ = context.OperandStack.Push(test.left)
		_ = context.OperandStack.Push(test.right)
		if err := registry.Execute(test.operator, context); err == nil {
			t.Errorf("%s accepted invalid operands", test.operator)
		}
		if context.OperandStack.Len() != 2 {
			t.Errorf("%s consumed operands on failure", test.operator)
		}
	}
}

func TestBooleanAndBitwiseOperators(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name, operator string
		left, right    object.Object
		want           object.Object
	}{
		{"boolean and", "and", object.Object{Kind: object.BooleanKind, Value: true}, object.Object{Kind: object.BooleanKind, Value: false}, object.Object{Kind: object.BooleanKind, Value: false}},
		{"boolean or", "or", object.Object{Kind: object.BooleanKind, Value: true}, object.Object{Kind: object.BooleanKind, Value: false}, object.Object{Kind: object.BooleanKind, Value: true}},
		{"boolean xor", "xor", object.Object{Kind: object.BooleanKind, Value: true}, object.Object{Kind: object.BooleanKind, Value: true}, object.Object{Kind: object.BooleanKind, Value: false}},
		{"integer and", "and", object.Object{Kind: object.IntegerKind, Value: int64(6)}, object.Object{Kind: object.IntegerKind, Value: int64(3)}, object.Object{Kind: object.IntegerKind, Value: int64(2)}},
		{"integer or", "or", object.Object{Kind: object.IntegerKind, Value: int64(6)}, object.Object{Kind: object.IntegerKind, Value: int64(3)}, object.Object{Kind: object.IntegerKind, Value: int64(7)}},
		{"integer xor", "xor", object.Object{Kind: object.IntegerKind, Value: int64(6)}, object.Object{Kind: object.IntegerKind, Value: int64(3)}, object.Object{Kind: object.IntegerKind, Value: int64(5)}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, _ := NewExecutionContext(4, 2, 100)
			_ = context.OperandStack.Push(test.left)
			_ = context.OperandStack.Push(test.right)
			if err := registry.Execute(test.operator, context); err != nil {
				t.Fatal(err)
			}
			got, err := context.OperandStack.Pop()
			if err != nil || got.Kind != test.want.Kind || got.Value != test.want.Value {
				t.Fatalf("%s = %#v, %v; want %#v", test.operator, got, err, test.want)
			}
		})
	}
}

func TestNotSupportsBooleanAndIntegerOperands(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct{ input, want object.Object }{
		{object.Object{Kind: object.BooleanKind, Value: true}, object.Object{Kind: object.BooleanKind, Value: false}},
		{object.Object{Kind: object.IntegerKind, Value: int64(0)}, object.Object{Kind: object.IntegerKind, Value: int64(-1)}},
		{object.Object{Kind: object.IntegerKind, Value: int64(0x0f)}, object.Object{Kind: object.IntegerKind, Value: int64(-16)}},
	}
	for _, test := range tests {
		context, _ := NewExecutionContext(2, 1, 100)
		_ = context.OperandStack.Push(test.input)
		if err := registry.Execute("not", context); err != nil {
			t.Fatal(err)
		}
		got, err := context.OperandStack.Pop()
		if err != nil || got.Kind != test.want.Kind || got.Value != test.want.Value {
			t.Fatalf("not = %#v, %v; want %#v", got, err, test.want)
		}
	}
}

func TestBooleanAndBitwiseOperatorsRejectMixedTypesWithoutMutation(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, operator := range []string{"and", "or", "xor"} {
		context, _ := NewExecutionContext(4, 2, 100)
		_ = context.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: true})
		_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
		if err := registry.Execute(operator, context); err == nil {
			t.Errorf("%s accepted mixed operand types", operator)
		}
		if context.OperandStack.Len() != 2 {
			t.Errorf("%s consumed operands on failure", operator)
		}
	}
	context, _ := NewExecutionContext(2, 1, 100)
	_ = context.OperandStack.Push(object.Object{Kind: object.StringKind, Value: "invalid"})
	if err := registry.Execute("not", context); err == nil {
		t.Fatal("not accepted string operand")
	}
	if context.OperandStack.Len() != 1 {
		t.Fatal("not consumed invalid operand")
	}
}

func TestBitshiftOperator(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name               string
		value, shift, want int64
	}{
		{name: "left", value: 3, shift: 2, want: 12},
		{name: "right", value: 12, shift: -2, want: 3},
		{name: "negative arithmetic right", value: -8, shift: -2, want: -2},
		{name: "left beyond word", value: 7, shift: 64, want: 0},
		{name: "positive right beyond word", value: 7, shift: -64, want: 0},
		{name: "negative right beyond word", value: -7, shift: -64, want: -1},
		{name: "minimum shift count", value: -7, shift: math.MinInt64, want: -1},
		{name: "zero", value: math.MinInt64, shift: 0, want: math.MinInt64},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, _ := NewExecutionContext(2, 1, 100)
			_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: test.value})
			_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: test.shift})
			if err := registry.Execute("bitshift", context); err != nil {
				t.Fatal(err)
			}
			got, err := context.OperandStack.Pop()
			if err != nil || got.Kind != object.IntegerKind || got.Value != test.want {
				t.Fatalf("bitshift = %#v, %v; want %d", got, err, test.want)
			}
		})
	}
}

func TestBitshiftRejectsInvalidOperandsWithoutMutation(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name         string
		value, shift object.Object
	}{
		{name: "real value", value: object.Object{Kind: object.RealKind, Value: 1.5}, shift: object.Object{Kind: object.IntegerKind, Value: int64(1)}},
		{name: "real shift", value: object.Object{Kind: object.IntegerKind, Value: int64(1)}, shift: object.Object{Kind: object.RealKind, Value: 1.0}},
		{name: "malformed value", value: object.Object{Kind: object.IntegerKind, Value: "1"}, shift: object.Object{Kind: object.IntegerKind, Value: int64(1)}},
		{name: "malformed shift", value: object.Object{Kind: object.IntegerKind, Value: int64(1)}, shift: object.Object{Kind: object.IntegerKind, Value: "1"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, _ := NewExecutionContext(2, 1, 100)
			_ = context.OperandStack.Push(test.value)
			_ = context.OperandStack.Push(test.shift)
			if err := registry.Execute("bitshift", context); err == nil {
				t.Fatal("bitshift accepted invalid operands")
			}
			if context.OperandStack.Len() != 2 {
				t.Fatal("bitshift consumed operands on failure")
			}
		})
	}
}

func TestBitshiftRejectsMissingExecutionStateAndPreservesShortStack(t *testing.T) {
	if err := operatorBitshift(nil); err == nil {
		t.Fatal("bitshift accepted a nil execution context")
	}
	if err := operatorBitshift(&ExecutionContext{}); err == nil {
		t.Fatal("bitshift accepted a missing operand stack")
	}

	context, err := NewExecutionContext(2, 1, 100)
	if err != nil {
		t.Fatal(err)
	}
	available := object.Object{Kind: object.IntegerKind, Value: int64(17)}
	if err := context.OperandStack.Push(available); err != nil {
		t.Fatal(err)
	}
	if err := operatorBitshift(context); err == nil {
		t.Fatal("bitshift accepted a single operand")
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("failed bitshift changed stack depth to %d, want 1", context.OperandStack.Len())
	}
	got, err := context.OperandStack.Peek(0)
	if err != nil || !reflect.DeepEqual(got, available) {
		t.Fatalf("available operand after failure = %#v, %v; want %#v", got, err, available)
	}
}

func TestUnaryNumericOperators(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name, operator string
		input          object.Object
		wantKind       object.Kind
		wantFloat      float64
		wantInteger    int64
	}{
		{"neg integer", "neg", object.Object{Kind: object.IntegerKind, Value: int64(7)}, object.IntegerKind, 0, -7},
		{"abs integer", "abs", object.Object{Kind: object.IntegerKind, Value: int64(-7)}, object.IntegerKind, 0, 7},
		{"ceiling", "ceiling", object.Object{Kind: object.RealKind, Value: 2.1}, object.RealKind, 3, 0},
		{"floor", "floor", object.Object{Kind: object.RealKind, Value: -2.1}, object.RealKind, -3, 0},
		{"round positive tie", "round", object.Object{Kind: object.RealKind, Value: 2.5}, object.RealKind, 3, 0},
		{"round negative tie", "round", object.Object{Kind: object.RealKind, Value: -2.5}, object.RealKind, -2, 0},
		{"truncate", "truncate", object.Object{Kind: object.RealKind, Value: -2.9}, object.RealKind, -2, 0},
		{"sqrt", "sqrt", object.Object{Kind: object.IntegerKind, Value: int64(9)}, object.RealKind, 3, 0},
		{"ln", "ln", object.Object{Kind: object.RealKind, Value: math.E}, object.RealKind, 1, 0},
		{"log", "log", object.Object{Kind: object.IntegerKind, Value: int64(100)}, object.RealKind, 2, 0},
		{"sin degrees", "sin", object.Object{Kind: object.IntegerKind, Value: int64(90)}, object.RealKind, 1, 0},
		{"cos degrees", "cos", object.Object{Kind: object.IntegerKind, Value: int64(180)}, object.RealKind, -1, 0},
		{"integer rounding identity", "floor", object.Object{Kind: object.IntegerKind, Value: int64(-9)}, object.IntegerKind, 0, -9},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, _ := NewExecutionContext(4, 2, 100)
			_ = context.OperandStack.Push(test.input)
			if err := registry.Execute(test.operator, context); err != nil {
				t.Fatal(err)
			}
			got, err := context.OperandStack.Pop()
			if err != nil || got.Kind != test.wantKind {
				t.Fatalf("%s result = %#v, %v", test.operator, got, err)
			}
			if got.Kind == object.IntegerKind {
				if got.Value != test.wantInteger {
					t.Fatalf("%s = %v, want %d", test.operator, got.Value, test.wantInteger)
				}
			} else if actual, ok := got.Value.(float64); !ok || math.Abs(actual-test.wantFloat) > 1e-12 {
				t.Fatalf("%s = %#v, want %v", test.operator, got.Value, test.wantFloat)
			}
			if context.OperandStack.Len() != 0 {
				t.Fatalf("stack depth = %d, want 0", context.OperandStack.Len())
			}
		})
	}
}

func TestUnaryRoundingPreservesNegativeZero(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		operator string
		input    float64
	}{
		{"ceiling", -0.25},
		{"round", -0.25},
		{"truncate", -0.25},
	}
	for _, test := range tests {
		t.Run(test.operator, func(t *testing.T) {
			context, err := NewExecutionContext(2, 1, 20)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(object.Object{Kind: object.RealKind, Value: test.input}); err != nil {
				t.Fatal(err)
			}
			if err := registry.Execute(test.operator, context); err != nil {
				t.Fatalf("%s: %v", test.operator, err)
			}
			got, err := context.OperandStack.Peek(0)
			if err != nil || got.Kind != object.RealKind {
				t.Fatalf("%s result = %#v, %v; want real", test.operator, got, err)
			}
			value, ok := got.Value.(float64)
			if !ok || value != 0 || !math.Signbit(value) {
				t.Fatalf("%s(-0.25) = %#v, want negative zero", test.operator, got.Value)
			}
			if context.OperandStack.Len() != 1 {
				t.Fatalf("%s stack depth = %d, want 1", test.operator, context.OperandStack.Len())
			}
		})
	}
}

func TestUnaryRoundingPreservesSignedZeroInputs(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		operator string
		input    float64
		negative bool
	}{
		{"ceiling", math.Copysign(0, -1), true},
		{"floor", math.Copysign(0, -1), true},
		{"round", math.Copysign(0, -1), true},
		{"truncate", math.Copysign(0, -1), true},
		{"ceiling", 0, false},
		{"floor", 0, false},
		{"round", 0, false},
		{"truncate", 0, false},
	}
	for _, test := range tests {
		t.Run(test.operator+map[bool]string{true: "/negative-zero", false: "/positive-zero"}[test.negative], func(t *testing.T) {
			context, err := NewExecutionContext(2, 1, 20)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(object.Object{Kind: object.RealKind, Value: test.input}); err != nil {
				t.Fatal(err)
			}
			if err := registry.Execute(test.operator, context); err != nil {
				t.Fatalf("%s: %v", test.operator, err)
			}
			got, err := context.OperandStack.Peek(0)
			if err != nil || got.Kind != object.RealKind {
				t.Fatalf("%s result = %#v, %v; want real", test.operator, got, err)
			}
			value, ok := got.Value.(float64)
			if !ok || value != 0 || math.Signbit(value) != test.negative {
				t.Fatalf("%s(%v) = %#v, want signed zero negative=%v", test.operator, test.input, got.Value, test.negative)
			}
			if context.OperandStack.Len() != 1 {
				t.Fatalf("%s stack depth = %d, want 1", test.operator, context.OperandStack.Len())
			}
		})
	}
}

func TestUnaryDirectedRoundingBoundaryMatrix(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		operator string
		input    float64
		want     float64
	}{
		{"ceiling", -2.9, -2}, {"ceiling", -2, -2}, {"ceiling", -0.1, math.Copysign(0, -1)},
		{"ceiling", 0.1, 1}, {"ceiling", 2, 2}, {"ceiling", 2.9, 3},
		{"floor", -2.9, -3}, {"floor", -2, -2}, {"floor", -0.1, -1},
		{"floor", 0.1, 0}, {"floor", 2, 2}, {"floor", 2.9, 2},
		{"truncate", -2.9, -2}, {"truncate", -2, -2}, {"truncate", -0.1, math.Copysign(0, -1)},
		{"truncate", 0.1, 0}, {"truncate", 2, 2}, {"truncate", 2.9, 2},
		{"round", -2.9, -3}, {"round", -2.1, -2}, {"round", -1.5, -1},
		{"round", -0.1, math.Copysign(0, -1)}, {"round", 0.1, 0}, {"round", 1.5, 2},
		{"round", 2.1, 2}, {"round", 2.9, 3},
	}
	for _, test := range tests {
		t.Run(fmt.Sprintf("%s/%0.2f", test.operator, test.input), func(t *testing.T) {
			context, err := NewExecutionContext(2, 1, 20)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(object.Object{Kind: object.RealKind, Value: test.input}); err != nil {
				t.Fatal(err)
			}
			if err := registry.Execute(test.operator, context); err != nil {
				t.Fatalf("%s(%g): %v", test.operator, test.input, err)
			}
			got, err := context.OperandStack.Peek(0)
			if err != nil || got.Kind != object.RealKind {
				t.Fatalf("%s(%g) = %#v, %v; want real", test.operator, test.input, got, err)
			}
			value, ok := got.Value.(float64)
			if !ok || value != test.want || (value == 0 && math.Signbit(value) != math.Signbit(test.want)) {
				t.Fatalf("%s(%g) = %#v, want %#v", test.operator, test.input, got.Value, test.want)
			}
			if context.OperandStack.Len() != 1 {
				t.Fatalf("%s stack depth = %d, want 1", test.operator, context.OperandStack.Len())
			}
		})
	}
}

func TestUnaryRealRoundHalfwayNeighborMatrix(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name  string
		input float64
		want  float64
	}{
		{"positive tie below", math.Nextafter(2.5, math.Inf(-1)), 2},
		{"positive exact tie", 2.5, 3},
		{"positive tie above", math.Nextafter(2.5, math.Inf(1)), 3},
		{"negative tie below", math.Nextafter(-2.5, math.Inf(-1)), -3},
		{"negative exact tie", -2.5, -2},
		{"negative tie above", math.Nextafter(-2.5, math.Inf(1)), -2},
		{"negative half below", math.Nextafter(-0.5, math.Inf(-1)), -1},
		{"negative half exact", -0.5, 0},
		{"negative half above", math.Nextafter(-0.5, math.Inf(1)), 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, err := NewExecutionContext(2, 1, 20)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(object.Object{Kind: object.RealKind, Value: test.input}); err != nil {
				t.Fatal(err)
			}
			if err := registry.Execute("round", context); err != nil {
				t.Fatalf("round(%0.17g): %v", test.input, err)
			}
			got, err := context.OperandStack.Peek(0)
			if err != nil || got.Kind != object.RealKind {
				t.Fatalf("round(%0.17g) = %#v, %v; want real", test.input, got, err)
			}
			value, ok := got.Value.(float64)
			if !ok || value != test.want {
				t.Fatalf("round(%0.17g) = %#v, want %v", test.input, got.Value, test.want)
			}
			if context.OperandStack.Len() != 1 {
				t.Fatalf("round changed stack depth to %d, want 1", context.OperandStack.Len())
			}
		})
	}
}

func TestRandomOperatorsAreDeterministicAndContextLocal(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	first, err := NewExecutionContext(8, 2, 100)
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewExecutionContext(8, 2, 100)
	if err != nil {
		t.Fatal(err)
	}
	if err := first.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(123456)}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("srand", first); err != nil {
		t.Fatalf("srand: %v", err)
	}
	if err := registry.Execute("rrand", first); err != nil {
		t.Fatalf("rrand: %v", err)
	}
	seed, err := first.OperandStack.Pop()
	if err != nil || seed.Kind != object.IntegerKind || seed.Value != int64(123456) {
		t.Fatalf("rrand after srand = %#v, %v; want seed 123456", seed, err)
	}
	if err := registry.Execute("rand", first); err != nil {
		t.Fatalf("first rand: %v", err)
	}
	firstValue, err := first.OperandStack.Pop()
	if err != nil {
		t.Fatal(err)
	}
	if firstValue.Kind != object.IntegerKind {
		t.Fatalf("rand kind = %s, want integer", firstValue.Kind)
	}
	firstNumber, ok := firstValue.Value.(int64)
	if !ok || firstNumber < 0 || firstNumber > int64(randomStateMask) {
		t.Fatalf("rand value = %#v, want integer in [0, %d]", firstValue.Value, randomStateMask)
	}
	if err := first.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(123456)}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("srand", first); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("rand", first); err != nil {
		t.Fatal(err)
	}
	repeated, err := first.OperandStack.Pop()
	if err != nil || repeated.Value != firstValue.Value {
		t.Fatalf("rand after reseeding = %#v, %v; want %#v", repeated, err, firstValue)
	}
	if err := registry.Execute("rrand", second); err != nil {
		t.Fatal(err)
	}
	otherSeed, err := second.OperandStack.Pop()
	if err != nil || otherSeed.Value != int64(1) {
		t.Fatalf("independent context rrand = %#v, %v; want initial seed 1", otherSeed, err)
	}
}

func TestRandomOperatorsRejectInvalidInputsAtomically(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(4, 2, 100)
	if err != nil {
		t.Fatal(err)
	}
	originalState := context.randomState
	if err := context.OperandStack.Push(object.Object{Kind: object.RealKind, Value: 2.5}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("srand", context); err == nil {
		t.Fatal("srand accepted a real operand")
	}
	if context.randomState != originalState || context.OperandStack.Len() != 1 {
		t.Fatalf("failed srand changed state/stack: state=%d depth=%d", context.randomState, context.OperandStack.Len())
	}
	got, err := context.OperandStack.Peek(0)
	if err != nil || got.Kind != object.RealKind || got.Value != 2.5 {
		t.Fatalf("failed srand changed operand: %#v, %v", got, err)
	}
	context.OperandStack.Clear()
	if err := registry.Execute("srand", context); err == nil {
		t.Fatal("srand accepted an empty stack")
	}
	if context.randomState != originalState {
		t.Fatalf("underflowing srand changed state to %d", context.randomState)
	}
}

func TestRandomOperatorsPreserveStateOnStackOverflow(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(1, 1, 100)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(7)}); err != nil {
		t.Fatal(err)
	}
	state := context.randomState
	if err := registry.Execute("rand", context); err == nil {
		t.Fatal("rand unexpectedly succeeded with a full operand stack")
	}
	if context.randomState != state || context.OperandStack.Len() != 1 {
		t.Fatalf("failed rand changed state/stack: state=%d depth=%d", context.randomState, context.OperandStack.Len())
	}
	if err := registry.Execute("rrand", context); err == nil {
		t.Fatal("rrand unexpectedly succeeded with a full operand stack")
	}
	if context.randomState != state || context.OperandStack.Len() != 1 {
		t.Fatalf("failed rrand changed state/stack: state=%d depth=%d", context.randomState, context.OperandStack.Len())
	}
}

func TestRandomOperatorsNormalizeNegativeSeeds(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(3, 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(-1)}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("srand", context); err != nil {
		t.Fatal(err)
	}
	if context.randomState != uint32(randomStateMask) {
		t.Fatalf("normalized negative seed = %d, want %d", context.randomState, randomStateMask)
	}
}

func TestBinaryNumericMathOperators(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name, operator string
		left, right    object.Object
		want           float64
	}{
		{"atan positive horizontal axis", "atan", object.Object{Kind: object.IntegerKind, Value: int64(0)}, object.Object{Kind: object.IntegerKind, Value: int64(1)}, 0},
		{"atan positive zero numerator", "atan", object.Object{Kind: object.RealKind, Value: math.Copysign(0, 1)}, object.Object{Kind: object.IntegerKind, Value: int64(1)}, 0},
		{"atan negative zero numerator", "atan", object.Object{Kind: object.RealKind, Value: math.Copysign(0, -1)}, object.Object{Kind: object.IntegerKind, Value: int64(1)}, 0},
		{"atan negative zero denominator positive numerator", "atan", object.Object{Kind: object.IntegerKind, Value: int64(1)}, object.Object{Kind: object.RealKind, Value: math.Copysign(0, -1)}, 90},
		{"atan negative zero denominator negative numerator", "atan", object.Object{Kind: object.IntegerKind, Value: int64(-1)}, object.Object{Kind: object.RealKind, Value: math.Copysign(0, -1)}, 270},
		{"atan first quadrant", "atan", object.Object{Kind: object.IntegerKind, Value: int64(1)}, object.Object{Kind: object.IntegerKind, Value: int64(1)}, 45},
		{"atan second quadrant", "atan", object.Object{Kind: object.IntegerKind, Value: int64(1)}, object.Object{Kind: object.IntegerKind, Value: int64(-1)}, 135},
		{"atan third quadrant", "atan", object.Object{Kind: object.IntegerKind, Value: int64(-1)}, object.Object{Kind: object.IntegerKind, Value: int64(-1)}, 225},
		{"atan fourth quadrant", "atan", object.Object{Kind: object.IntegerKind, Value: int64(-1)}, object.Object{Kind: object.IntegerKind, Value: int64(1)}, 315},
		{"atan positive vertical axis", "atan", object.Object{Kind: object.IntegerKind, Value: int64(1)}, object.Object{Kind: object.IntegerKind, Value: int64(0)}, 90},
		{"atan negative horizontal axis", "atan", object.Object{Kind: object.IntegerKind, Value: int64(0)}, object.Object{Kind: object.IntegerKind, Value: int64(-1)}, 180},
		{"atan negative vertical axis", "atan", object.Object{Kind: object.IntegerKind, Value: int64(-1)}, object.Object{Kind: object.IntegerKind, Value: int64(0)}, 270},
		{"atan mixed numeric operands", "atan", object.Object{Kind: object.RealKind, Value: 1.0}, object.Object{Kind: object.IntegerKind, Value: int64(0)}, 90},
		{"exp integer power", "exp", object.Object{Kind: object.IntegerKind, Value: int64(2)}, object.Object{Kind: object.IntegerKind, Value: int64(3)}, 8},
		{"exp fractional power", "exp", object.Object{Kind: object.IntegerKind, Value: int64(9)}, object.Object{Kind: object.RealKind, Value: 0.5}, 3},
		{"exp negative exponent", "exp", object.Object{Kind: object.IntegerKind, Value: int64(2)}, object.Object{Kind: object.IntegerKind, Value: int64(-1)}, 0.5},
		{"exp negative base odd power", "exp", object.Object{Kind: object.IntegerKind, Value: int64(-2)}, object.Object{Kind: object.IntegerKind, Value: int64(3)}, -8},
		{"exp zero to zero", "exp", object.Object{Kind: object.IntegerKind, Value: int64(0)}, object.Object{Kind: object.IntegerKind, Value: int64(0)}, 1},
		{"exp negative zero odd power", "exp", object.Object{Kind: object.RealKind, Value: math.Copysign(0, -1)}, object.Object{Kind: object.IntegerKind, Value: int64(3)}, math.Copysign(0, -1)},
		{"exp negative zero even power", "exp", object.Object{Kind: object.RealKind, Value: math.Copysign(0, -1)}, object.Object{Kind: object.IntegerKind, Value: int64(2)}, 0},
		{"exp positive zero negative power", "exp", object.Object{Kind: object.RealKind, Value: math.Copysign(0, 1)}, object.Object{Kind: object.IntegerKind, Value: int64(2)}, 0},
		{"exp negative base even integer power", "exp", object.Object{Kind: object.IntegerKind, Value: int64(-3)}, object.Object{Kind: object.RealKind, Value: 2.0}, 9},
		{"exp negative base odd integer-valued real power", "exp", object.Object{Kind: object.IntegerKind, Value: int64(-2)}, object.Object{Kind: object.RealKind, Value: 3.0}, -8},
		{"exp positive base underflow to zero", "exp", object.Object{Kind: object.IntegerKind, Value: int64(2)}, object.Object{Kind: object.IntegerKind, Value: int64(-2000)}, 0},

	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, err := NewExecutionContext(4, 2, 100)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(test.left); err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(test.right); err != nil {
				t.Fatal(err)
			}
			if err := registry.Execute(test.operator, context); err != nil {
				t.Fatalf("%s: %v", test.operator, err)
			}
			got, err := context.OperandStack.Pop()
			if err != nil || got.Kind != object.RealKind {
				t.Fatalf("%s result = %#v, %v; want real", test.operator, got, err)
			}
			actual, ok := got.Value.(float64)
			if test.operator == "exp" && test.name == "exp negative zero odd power" {
				if actual != 0 || !math.Signbit(actual) {
					t.Fatalf("%s result = %#v, want negative zero", test.operator, actual)
				}
			} else if !ok || math.Abs(actual-test.want) > 1e-12 {
				t.Fatalf("%s result = %#v, want %v", test.operator, got.Value, test.want)
			}
			if context.OperandStack.Len() != 0 {
				t.Fatalf("stack depth = %d, want 0", context.OperandStack.Len())
			}
		})
	}
}

func TestBinaryNumericMathOperatorsRejectInvalidInputsAtomically(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name, operator string
		left, right    object.Object
	}{
		{"atan nonnumeric operand", "atan", object.Object{Kind: object.StringKind, Value: "x"}, object.Object{Kind: object.IntegerKind, Value: int64(1)}},
		{"atan NaN numerator", "atan", object.Object{Kind: object.RealKind, Value: math.NaN()}, object.Object{Kind: object.IntegerKind, Value: int64(1)}},
		{"atan infinite denominator", "atan", object.Object{Kind: object.IntegerKind, Value: int64(1)}, object.Object{Kind: object.RealKind, Value: math.Inf(1)}},
		{"atan integer zero over integer zero", "atan", object.Object{Kind: object.IntegerKind, Value: int64(0)}, object.Object{Kind: object.IntegerKind, Value: int64(0)}},
		{"atan real negative zero over integer zero", "atan", object.Object{Kind: object.RealKind, Value: math.Copysign(0, -1)}, object.Object{Kind: object.IntegerKind, Value: int64(0)}},
		{"exp negative base fractional exponent", "exp", object.Object{Kind: object.IntegerKind, Value: int64(-2)}, object.Object{Kind: object.RealKind, Value: 0.5}},
		{"exp zero negative exponent", "exp", object.Object{Kind: object.IntegerKind, Value: int64(0)}, object.Object{Kind: object.IntegerKind, Value: int64(-1)}},
		{"exp negative zero negative exponent", "exp", object.Object{Kind: object.RealKind, Value: math.Copysign(0, -1)}, object.Object{Kind: object.IntegerKind, Value: int64(-1)}},
		{"exp negative zero negative odd exponent", "exp", object.Object{Kind: object.RealKind, Value: math.Copysign(0, -1)}, object.Object{Kind: object.IntegerKind, Value: int64(-3)}},
		{"exp overflow", "exp", object.Object{Kind: object.IntegerKind, Value: int64(10)}, object.Object{Kind: object.IntegerKind, Value: int64(10000)}},
		{"exp nonfinite input", "exp", object.Object{Kind: object.RealKind, Value: math.Inf(1)}, object.Object{Kind: object.IntegerKind, Value: int64(2)}},
		{"exp NaN base", "exp", object.Object{Kind: object.RealKind, Value: math.NaN()}, object.Object{Kind: object.IntegerKind, Value: int64(2)}},
		{"exp NaN exponent", "exp", object.Object{Kind: object.IntegerKind, Value: int64(2)}, object.Object{Kind: object.RealKind, Value: math.NaN()}},
		{"exp negative infinite exponent", "exp", object.Object{Kind: object.IntegerKind, Value: int64(2)}, object.Object{Kind: object.RealKind, Value: math.Inf(-1)}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, err := NewExecutionContext(4, 2, 100)
			if err != nil {
				t.Fatal(err)
			}
			_ = context.OperandStack.Push(test.left)
			_ = context.OperandStack.Push(test.right)
			if err := registry.Execute(test.operator, context); err == nil {
				t.Fatalf("%s unexpectedly accepted invalid operands", test.operator)
			}
			if context.OperandStack.Len() != 2 {
				t.Fatalf("%s consumed operands on failure: stack depth = %d", test.operator, context.OperandStack.Len())
			}
			gotRight, err := context.OperandStack.Peek(0)
			rightValueMatches := gotRight.Value == test.right.Value ||
				(gotRight.Kind == object.RealKind && test.right.Kind == object.RealKind &&
					math.IsNaN(gotRight.Value.(float64)) && math.IsNaN(test.right.Value.(float64)))
			if err != nil || gotRight.Kind != test.right.Kind || !rightValueMatches {
				t.Fatalf("%s changed right operand: %#v, %v", test.operator, gotRight, err)
			}
			gotLeft, err := context.OperandStack.Peek(1)
			leftValueMatches := gotLeft.Value == test.left.Value ||
				(gotLeft.Kind == object.RealKind && test.left.Kind == object.RealKind &&
					math.IsNaN(gotLeft.Value.(float64)) && math.IsNaN(test.left.Value.(float64)))
			if err != nil || gotLeft.Kind != test.left.Kind || !leftValueMatches {
				t.Fatalf("%s changed left operand: %#v, %v", test.operator, gotLeft, err)
			}
		})
	}
}

func TestBinaryNumericMathOperatorsRejectInsufficientOperands(t *testing.T) {
	for _, operator := range []string{"atan", "exp"} {
		t.Run(operator, func(t *testing.T) {
			context, err := NewExecutionContext(2, 1, 20)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)}); err != nil {
				t.Fatal(err)
			}
			if err := NewStandardOperatorRegistry().Execute(operator, context); err == nil {
				t.Fatalf("%s accepted a single operand", operator)
			}
			if context.OperandStack.Len() != 1 {
				t.Fatalf("%s changed stack after insufficient operands: %d", operator, context.OperandStack.Len())
			}
		})
	}
}

// TestOperatorRegistryRejectsMissingOperandStackBeforeDispatch verifies that
// every registered operator receives a structurally valid operand stack and
// invalid execution state does not consume the instruction budget.
func TestOperatorRegistryRejectsMissingOperandStackBeforeDispatch(t *testing.T) {
	context, err := NewExecutionContext(2, 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	context.OperandStack = nil

	registry := NewOperatorRegistry()
	called := false
	if err := registry.Register("probe", func(*ExecutionContext) error {
		called = true
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	if err := registry.Execute("probe", context); err == nil {
		t.Fatal("operator registry accepted a nil operand stack")
	}
	if called {
		t.Fatal("operator callback ran with a nil operand stack")
	}
	if got := context.Steps(); got != 0 {
		t.Fatalf("invalid dispatch consumed execution budget: steps=%d, want 0", got)
	}
}

// TestOperatorRegistryConvertsCallbackPanicToExecutionError ensures that
// a faulty registered operator cannot unwind through the VM boundary.
func TestOperatorRegistryConvertsCallbackPanicToExecutionError(t *testing.T) {
	context, err := NewExecutionContext(2, 1, 5)
	if err != nil {
		t.Fatal(err)
	}
	original := object.Object{Kind: object.IntegerKind, Value: int64(17)}
	if err := context.OperandStack.Push(original); err != nil {
		t.Fatal(err)
	}

	registry := NewOperatorRegistry()
	if err := registry.Register("panicprobe", func(*ExecutionContext) error {
		panic("callback failure")
	}); err != nil {
		t.Fatal(err)
	}

	err = registry.Execute("panicprobe", context)
	if err == nil || !strings.Contains(err.Error(), `operator "panicprobe" panicked: callback failure`) {
		t.Fatalf("panic was not converted to a contextual execution error: %v", err)
	}
	if context.Steps() != 1 {
		t.Fatalf("panicking operator steps = %d, want 1", context.Steps())
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("panicking operator changed stack length: %d", context.OperandStack.Len())
	}
	got, err := context.OperandStack.Peek(0)
	if err != nil || got.Kind != original.Kind || got.Value != original.Value {
		t.Fatalf("panicking operator changed stack value: %#v, %v", got, err)
	}
}

func TestCvnRejectsMissingExecutionState(t *testing.T) {
	if err := operatorCvn(nil); err == nil {
		t.Fatal("cvn accepted nil execution context")
	}
	context, err := NewExecutionContext(2, 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	context.OperandStack = nil
	if err := operatorCvn(context); err == nil {
		t.Fatal("cvn accepted nil operand stack")
	}
}

func TestCvnFailurePreservesOperand(t *testing.T) {
	context, _ := NewExecutionContext(2, 1, 20)
	input := object.Object{Kind: object.IntegerKind, Value: int64(42)}
	_ = context.OperandStack.Push(input)
	if err := operatorCvn(context); err == nil {
		t.Fatal("cvn accepted integer operand")
	}
	if context.OperandStack.Len() != 1 {
		t.Fatal("cvn consumed operand after conversion failure")
	}
	got, err := context.OperandStack.Peek(0)
	if err != nil || got.Kind != input.Kind || got.Value != input.Value {
		t.Fatalf("cvn changed operand after failure: %#v, %v", got, err)
	}
}

func TestUnaryIntegerBoundaryOperatorsPreserveExactValues(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, operator := range []string{"ceiling", "floor", "round", "truncate"} {
		for _, number := range []int64{math.MinInt64, math.MaxInt64} {
			t.Run(fmt.Sprintf("%s/%d", operator, number), func(t *testing.T) {
				context, _ := NewExecutionContext(2, 1, 20)
				_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: number})
				if err := registry.Execute(operator, context); err != nil {
					t.Fatalf("%s rejected integer %d: %v", operator, number, err)
				}
				got, err := context.OperandStack.Peek(0)
				if err != nil || got.Kind != object.IntegerKind || got.Value != number {
					t.Fatalf("%s(%d) = %#v, %v", operator, number, got, err)
				}
			})
		}
	}
}

func TestUnaryNegAbsIntegerOverflowPreservesOperand(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, operator := range []string{"neg", "abs"} {
		context, _ := NewExecutionContext(2, 1, 20)
		input := object.Object{Kind: object.IntegerKind, Value: int64(math.MinInt64)}
		_ = context.OperandStack.Push(input)
		if err := registry.Execute(operator, context); err == nil {
			t.Errorf("%s accepted MinInt64", operator)
		}
		if context.OperandStack.Len() != 1 {
			t.Errorf("%s consumed MinInt64 on overflow", operator)
		}
		got, _ := context.OperandStack.Peek(0)
		if got.Kind != input.Kind || got.Value != input.Value {
			t.Errorf("%s changed operand on overflow: %#v", operator, got)
		}
	}
}

func TestUnaryRealRoundingAtLargeFiniteBoundaries(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	values := []float64{math.MaxFloat64, -math.MaxFloat64, 0x1p63, -0x1p63, math.Nextafter(0x1p63, 0), math.Nextafter(-0x1p63, math.Inf(-1))}
	for _, operator := range []string{"ceiling", "floor", "round", "truncate", "neg", "abs"} {
		for _, number := range values {
			t.Run(fmt.Sprintf("%s/%g", operator, number), func(t *testing.T) {
				context, _ := NewExecutionContext(2, 1, 20)
				_ = context.OperandStack.Push(object.Object{Kind: object.RealKind, Value: number})
				if err := registry.Execute(operator, context); err != nil {
					t.Fatalf("%s(%g) failed: %v", operator, number, err)
				}
				got, err := context.OperandStack.Peek(0)
				if err != nil || got.Kind != object.RealKind {
					t.Fatalf("%s(%g) = %#v, %v", operator, number, got, err)
				}
				result, ok := got.Value.(float64)
				if !ok || math.IsNaN(result) || math.IsInf(result, 0) {
					t.Fatalf("%s(%g) produced non-finite result %#v", operator, number, got.Value)
				}
			})
		}
	}
}

func TestPostScriptRoundTiesTowardGreaterInteger(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name  string
		input float64
		want  float64
	}{
		{name: "positive half", input: 6.5, want: 7},
		{name: "negative half", input: -6.5, want: -6},
		{name: "negative one and half", input: -1.5, want: -1},
		{name: "negative two and half", input: -2.5, want: -2},
		{name: "below positive half", input: math.Nextafter(0.5, math.Inf(-1)), want: 0},
		{name: "above positive half", input: math.Nextafter(0.5, math.Inf(1)), want: 1},
		{name: "below negative half", input: math.Nextafter(-0.5, math.Inf(-1)), want: -1},
		{name: "above negative half", input: math.Nextafter(-0.5, math.Inf(1)), want: 0},
		{name: "negative zero half", input: -0.5, want: 0},
		{name: "large exact integer", input: 0x1p52, want: 0x1p52},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, err := NewExecutionContext(2, 1, 20)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(object.Object{Kind: object.RealKind, Value: test.input}); err != nil {
				t.Fatal(err)
			}
			if err := registry.Execute("round", context); err != nil {
				t.Fatalf("round(%g): %v", test.input, err)
			}
			got, err := context.OperandStack.Pop()
			if err != nil || got.Kind != object.RealKind {
				t.Fatalf("round(%g) = %#v, %v", test.input, got, err)
			}
			actual, ok := got.Value.(float64)
			if !ok || actual != test.want {
				t.Fatalf("round(%g) = %#v, want %g", test.input, got.Value, test.want)
			}
			if context.OperandStack.Len() != 0 {
				t.Fatalf("stack depth = %d, want 0", context.OperandStack.Len())
			}
		})
	}
}

func TestPostScriptRoundPreservesIntegerOperandType(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(2, 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(-7)}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("round", context); err != nil {
		t.Fatal(err)
	}
	got, err := context.OperandStack.Pop()
	if err != nil || got.Kind != object.IntegerKind || got.Value != int64(-7) {
		t.Fatalf("integer round result = %#v, %v; want integer -7", got, err)
	}
}

func TestUnaryNumericOperatorsRejectNonFiniteInputsWithoutMutation(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, operator := range []string{"neg", "abs", "ceiling", "floor", "round", "truncate"} {
		for _, number := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
			t.Run(fmt.Sprintf("%s/%v", operator, number), func(t *testing.T) {
				context, _ := NewExecutionContext(2, 1, 20)
				input := object.Object{Kind: object.RealKind, Value: number}
				_ = context.OperandStack.Push(input)
				if err := registry.Execute(operator, context); err == nil {
					t.Fatalf("%s accepted non-finite input %v", operator, number)
				}
				if context.OperandStack.Len() != 1 {
					t.Fatalf("%s consumed non-finite input", operator)
				}
				got, _ := context.OperandStack.Peek(0)
				if got.Kind != input.Kind {
					t.Fatalf("%s changed input kind: %#v", operator, got)
				}
			})
		}
	}
}

func TestUnaryTrigonometricOperatorsHandleLargeFiniteAngles(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	angles := []float64{math.MaxFloat64, -math.MaxFloat64, 1e300, -1e300}
	for _, operator := range []string{"sin", "cos"} {
		for _, angle := range angles {
			t.Run(fmt.Sprintf("%s/%g", operator, angle), func(t *testing.T) {
				context, err := NewExecutionContext(2, 1, 100)
				if err != nil {
					t.Fatal(err)
				}
				if err := context.OperandStack.Push(object.Object{Kind: object.RealKind, Value: angle}); err != nil {
					t.Fatal(err)
				}
				if err := registry.Execute(operator, context); err != nil {
					t.Fatalf("%s(%g): %v", operator, angle, err)
				}
				got, err := context.OperandStack.Pop()
				if err != nil || got.Kind != object.RealKind {
					t.Fatalf("%s(%g) result = %#v, %v", operator, angle, got, err)
				}
				actual, ok := got.Value.(float64)
				reduced := math.Remainder(angle, 360) * math.Pi / 180
				want := math.Sin(reduced)
				if operator == "cos" {
					want = math.Cos(reduced)
				}
				if !ok || math.IsNaN(actual) || math.IsInf(actual, 0) || math.Abs(actual-want) > 1e-12 {
					t.Fatalf("%s(%g) = %#v, want %g", operator, angle, got.Value, want)
				}
				if context.OperandStack.Len() != 0 {
					t.Fatalf("stack depth = %d, want 0", context.OperandStack.Len())
				}
			})
		}
	}
}

func TestUnaryNumericOperatorErrorsPreserveOperand(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name, operator string
		input          object.Object
	}{
		{"neg minimum overflow", "neg", object.Object{Kind: object.IntegerKind, Value: int64(math.MinInt64)}},
		{"abs minimum overflow", "abs", object.Object{Kind: object.IntegerKind, Value: int64(math.MinInt64)}},
		{"sqrt negative", "sqrt", object.Object{Kind: object.RealKind, Value: -1.0}},
		{"sqrt NaN", "sqrt", object.Object{Kind: object.RealKind, Value: math.NaN()}},
		{"sqrt positive infinity", "sqrt", object.Object{Kind: object.RealKind, Value: math.Inf(1)}},
		{"ln positive zero", "ln", object.Object{Kind: object.RealKind, Value: math.Copysign(0, 1)}},
		{"ln negative zero", "ln", object.Object{Kind: object.RealKind, Value: math.Copysign(0, -1)}},
		{"ln negative", "ln", object.Object{Kind: object.RealKind, Value: -1}},
		{"ln NaN", "ln", object.Object{Kind: object.RealKind, Value: math.NaN()}},
		{"ln negative infinity", "ln", object.Object{Kind: object.RealKind, Value: math.Inf(-1)}},
		{"log positive zero", "log", object.Object{Kind: object.RealKind, Value: math.Copysign(0, 1)}},
		{"log negative zero", "log", object.Object{Kind: object.RealKind, Value: math.Copysign(0, -1)}},
		{"log NaN", "log", object.Object{Kind: object.RealKind, Value: math.NaN()}},
		{"log positive infinity", "log", object.Object{Kind: object.RealKind, Value: math.Inf(1)}},
		{"ln zero", "ln", object.Object{Kind: object.IntegerKind, Value: int64(0)}},
		{"log negative", "log", object.Object{Kind: object.RealKind, Value: -10.0}},
		{"sin nan", "sin", object.Object{Kind: object.RealKind, Value: math.NaN()}},
		{"cos nan", "cos", object.Object{Kind: object.RealKind, Value: math.NaN()}},
		{"sin positive infinity", "sin", object.Object{Kind: object.RealKind, Value: math.Inf(1)}},
		{"cos negative infinity", "cos", object.Object{Kind: object.RealKind, Value: math.Inf(-1)}},
		{"malformed integer", "neg", object.Object{Kind: object.IntegerKind, Value: "bad"}},
		{"wrong type", "sqrt", object.Object{Kind: object.BooleanKind, Value: true}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, _ := NewExecutionContext(4, 2, 100)
			_ = context.OperandStack.Push(test.input)
			if err := registry.Execute(test.operator, context); err == nil {
				t.Fatal("invalid operand succeeded")
			}
			if context.OperandStack.Len() != 1 {
				t.Fatalf("failure consumed operand: depth=%d", context.OperandStack.Len())
			}
			got, err := context.OperandStack.Peek(0)
			if err != nil || got.Kind != test.input.Kind {
				t.Fatalf("operand changed on failure: %#v, %v", got, err)
			}
			if input, ok := test.input.Value.(float64); ok && math.IsNaN(input) {
				actual, valid := got.Value.(float64)
				if !valid || !math.IsNaN(actual) {
					t.Fatalf("NaN operand changed on failure: %#v", got)
				}
			} else if got.Value != test.input.Value {
				t.Fatalf("operand changed on failure: %#v, want %#v", got, test.input)
			}
		})
	}
}

func TestIntegerDivisionAndModuloOperators(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name, operator    string
		left, right, want int64
	}{
		{"idiv positive", "idiv", 7, 3, 2},
		{"idiv negative numerator", "idiv", -7, 3, -2},
		{"idiv negative denominator", "idiv", 7, -3, -2},
		{"idiv exact", "idiv", -21, 7, -3},
		{"mod positive", "mod", 7, 3, 1},
		{"mod negative numerator", "mod", -7, 3, -1},
		{"mod negative denominator", "mod", 7, -3, 1},
		{"idiv both operands negative", "idiv", -7, -3, 2},
		{"mod both operands negative", "mod", -7, -3, -1},
		{"idiv minimum divided by one", "idiv", math.MinInt64, 1, math.MinInt64},
		{"mod minimum divided by one", "mod", math.MinInt64, 1, 0},
		{"idiv maximum divided by negative one", "idiv", math.MaxInt64, -1, -math.MaxInt64},
		{"mod maximum divided by negative one", "mod", math.MaxInt64, -1, 0},
		{"mod signed minimum", "mod", math.MinInt64, -1, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, _ := NewExecutionContext(4, 2, 100)
			_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: test.left})
			_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: test.right})
			if err := registry.Execute(test.operator, context); err != nil {
				t.Fatal(err)
			}
			got, err := context.OperandStack.Pop()
			if err != nil || got.Kind != object.IntegerKind || got.Value != test.want {
				t.Fatalf("%s result = %#v, %v; want %d", test.operator, got, err, test.want)
			}
			if context.OperandStack.Len() != 0 {
				t.Fatalf("stack depth = %d, want 0", context.OperandStack.Len())
			}
		})
	}
}

func TestIntegerDivisionErrorsPreserveOperands(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name, operator string
		left, right    object.Object
	}{
		{"idiv zero", "idiv", object.Object{Kind: object.IntegerKind, Value: int64(4)}, object.Object{Kind: object.IntegerKind, Value: int64(0)}},
		{"mod zero", "mod", object.Object{Kind: object.IntegerKind, Value: int64(4)}, object.Object{Kind: object.IntegerKind, Value: int64(0)}},
		{"idiv overflow", "idiv", object.Object{Kind: object.IntegerKind, Value: int64(math.MinInt64)}, object.Object{Kind: object.IntegerKind, Value: int64(-1)}},
		{"idiv wrong type", "idiv", object.Object{Kind: object.RealKind, Value: 4.0}, object.Object{Kind: object.IntegerKind, Value: int64(2)}},
		{"mod malformed", "mod", object.Object{Kind: object.IntegerKind, Value: "bad"}, object.Object{Kind: object.IntegerKind, Value: int64(2)}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, _ := NewExecutionContext(4, 2, 100)
			_ = context.OperandStack.Push(test.left)
			_ = context.OperandStack.Push(test.right)
			if err := registry.Execute(test.operator, context); err == nil {
				t.Fatal("invalid operands succeeded")
			}
			if context.OperandStack.Len() != 2 {
				t.Fatalf("failure consumed operands: depth=%d", context.OperandStack.Len())
			}
			left, _ := context.OperandStack.Peek(1)
			right, _ := context.OperandStack.Peek(0)
			if left.Kind != test.left.Kind || right.Kind != test.right.Kind {
				t.Fatalf("operand kinds changed: %#v %#v", left, right)
			}
		})
	}
}

func TestInterpreterResolvesExecutableNameAliasesThroughDictionaries(t *testing.T) {
	context, err := NewExecutionContext(12, 3, 40)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 16)
	if err != nil {
		t.Fatal(err)
	}

	// Store the executable name "add" as a dictionary value. Looking up
	// "sum" must schedule that name for a second dictionary lookup, which
	// eventually resolves the systemdict operator.
	program := &object.Program{Objects: []object.Object{
		{Kind: object.LiteralNameKind, Value: "sum"},
		{Kind: object.LiteralNameKind, Value: "add"},
		{Kind: object.NameKind, Value: "cvx", Executable: true},
		{Kind: object.NameKind, Value: "def", Executable: true},
		{Kind: object.IntegerKind, Value: int64(19)},
		{Kind: object.IntegerKind, Value: int64(23)},
		{Kind: object.NameKind, Value: "sum", Executable: true},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	got, err := context.OperandStack.Pop()
	if err != nil {
		t.Fatalf("OperandStack.Pop() error = %v", err)
	}
	if got.Kind != object.IntegerKind || got.Value != int64(42) {
		t.Fatalf("aliased add result = %#v, want integer 42", got)
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("operand stack length = %d, want 0", context.OperandStack.Len())
	}
}

func TestInterpreterBoundsSelfReferentialExecutableNameAliases(t *testing.T) {
	context, err := NewExecutionContext(8, 2, 5)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 8)
	if err != nil {
		t.Fatal(err)
	}

	key := object.Object{Kind: object.LiteralNameKind, Value: "again"}
	value := object.Object{Kind: object.NameKind, Value: "again", Executable: true}
	if err := context.UserDictionary.Put(key, value); err != nil {
		t.Fatalf("UserDictionary.Put() error = %v", err)
	}

	err = interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.NameKind, Value: "again", Executable: true},
	}})
	if !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("Execute() error = %v, want ErrExecutionLimit", err)
	}
	if got := context.Steps(); got != 5 {
		t.Fatalf("execution steps = %d, want budget limit 5", got)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack length after failure = %d, want 0", got)
	}
	if context.ExecutionStack != nil {
		t.Fatal("context execution stack was not restored after failure")
	}
}

func TestInterpreterExecutesReferenceBackedExecuteOnlyArray(t *testing.T) {
	context, err := NewExecutionContext(8, 2, 20)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 8)
	if err != nil {
		t.Fatal(err)
	}

	backing := object.ArrayFrom([]object.Object{
		{Kind: object.IntegerKind, Value: int64(6)},
		{Kind: object.IntegerKind, Value: int64(7)},
		{Kind: object.NameKind, Value: "add", Executable: true},
	})
	if err := backing.SetAccess(object.ExecuteOnly); err != nil {
		t.Fatal(err)
	}
	executable := object.Object{Kind: object.ArrayKind, Executable: true, Value: backing}
	if err := context.OperandStack.Push(executable); err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.NameKind, Value: "exec", Executable: true},
	}}); err != nil {
		t.Fatalf("exec execute-only array error = %v", err)
	}
	got, err := context.OperandStack.Pop()
	if err != nil || got.Kind != object.IntegerKind || got.Value != int64(13) {
		t.Fatalf("execution result = %#v, %v; want integer 13", got, err)
	}

	inaccessible := object.ArrayFrom([]object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
	})
	if err := inaccessible.SetAccess(object.NoAccess); err != nil {
		t.Fatal(err)
	}
	inaccessibleObject := object.Object{Kind: object.ArrayKind, Executable: true, Value: inaccessible}
	if err := context.OperandStack.Push(inaccessibleObject); err != nil {
		t.Fatal(err)
	}
	err = interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.NameKind, Value: "exec", Executable: true},
	}})
	if err == nil {
		t.Fatal("exec with no-access executable array succeeded, want access error")
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Value != inaccessible {
		t.Fatalf("no-access array operand was consumed: %#v, %v", got, peekErr)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after access error = %d, want 0", got)
	}
}

// TestExitInsideStoppedLoopPreservesEnclosingStoppedScope verifies that exit
// removes the nearest loop marker and its pending body without discarding a
// stopped marker that encloses the loop.
func TestExitInsideStoppedLoopPreservesEnclosingStoppedScope(t *testing.T) {
	context, err := NewExecutionContext(8, 2, 60)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 24)
	if err != nil {
		t.Fatal(err)
	}

	loopBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "exit", Executable: true},
		{Kind: object.IntegerKind, Value: int64(99)}, // Must be discarded by exit.
	}}
	stoppedBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		loopBody,
		{Kind: object.NameKind, Value: "loop", Executable: true},
		{Kind: object.IntegerKind, Value: int64(42)}, // Runs after the loop exits.
	}}
	program := &object.Program{Objects: []object.Object{
		stoppedBody,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
	}}

	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}

	want := []object.Object{
		{Kind: object.IntegerKind, Value: int64(42)},
		{Kind: object.BooleanKind, Value: false},
	}
	if context.OperandStack.Len() != len(want) {
		t.Fatalf("operand depth after exit inside stopped loop = %d, want %d", context.OperandStack.Len(), len(want))
	}
	for depth := range want {
		got, peekErr := context.OperandStack.Peek(len(want) - 1 - depth)
		if peekErr != nil || got.Kind != want[depth].Kind || got.Value != want[depth].Value {
			t.Fatalf("exit/stopped result %d = %#v, %v; want %#v", depth, got, peekErr, want[depth])
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after exit inside stopped loop = %d, want 0", got)
	}
}

// TestExitTargetsNearestRepeatBeforeEnclosingLoop verifies that exit first
// removes a repeat nested inside a loop, then a later exit can still terminate
// the enclosing loop.
func TestExitTargetsNearestRepeatBeforeEnclosingLoop(t *testing.T) {
	context, err := NewExecutionContext(8, 2, 80)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil {
		t.Fatal(err)
	}

	repeatBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "exit", Executable: true},
		{Kind: object.IntegerKind, Value: int64(99)}, // Must be discarded by the repeat exit.
	}}
	loopBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.NameKind, Value: "add", Executable: true},
		{Kind: object.IntegerKind, Value: int64(3)},
		repeatBody,
		{Kind: object.NameKind, Value: "repeat", Executable: true},
		{Kind: object.NameKind, Value: "exit", Executable: true}, // Must still find the outer loop.
		{Kind: object.IntegerKind, Value: int64(88)},             // Must be discarded by the loop exit.
	}}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(0)},
		loopBody,
		{Kind: object.NameKind, Value: "loop", Executable: true},
	}}

	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("operand depth after nested repeat/loop exits = %d, want 1", context.OperandStack.Len())
	}
	got, err := context.OperandStack.Peek(0)
	if err != nil || got.Kind != object.IntegerKind || got.Value != int64(1) {
		t.Fatalf("nested repeat/loop exit result = %#v, %v; want integer 1", got, err)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after nested repeat/loop exits = %d, want 0", got)
	}
}

func TestControlOperatorsRequireExecutionStackWithoutConsumingOperands(t *testing.T) {
	procedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(7)},
	}}
	cases := []struct {
		name     string
		operator string
		operands []object.Object
	}{
		{
			name:     "if",
			operator: "if",
			operands: []object.Object{{Kind: object.BooleanKind, Value: true}, procedure},
		},
		{
			name:     "ifelse",
			operator: "ifelse",
			operands: []object.Object{
				{Kind: object.BooleanKind, Value: false},
				procedure,
				{Kind: object.ProcedureKind, Children: []object.Object{{Kind: object.IntegerKind, Value: int64(8)}}},
			},
		},
		{
			name:     "repeat",
			operator: "repeat",
			operands: []object.Object{{Kind: object.IntegerKind, Value: int64(2)}, procedure},
		},
		{
			name:     "loop",
			operator: "loop",
			operands: []object.Object{procedure},
		},
		{
			name:     "stopped",
			operator: "stopped",
			operands: []object.Object{procedure},
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			context, err := NewExecutionContext(8, 2, 40)
			if err != nil {
				t.Fatal(err)
			}
			for _, operand := range test.operands {
				if err := context.OperandStack.Push(operand); err != nil {
					t.Fatal(err)
				}
			}

			registry := NewStandardOperatorRegistry()
			if err := registry.Execute(test.operator, context); err == nil {
				t.Fatalf("%s succeeded without an active execution stack", test.operator)
			}
			if got, want := context.OperandStack.Len(), len(test.operands); got != want {
				t.Fatalf("%s changed operand depth to %d, want %d", test.operator, got, want)
			}
			for depth, want := range test.operands {
				got, peekErr := context.OperandStack.Peek(len(test.operands) - 1 - depth)
				if peekErr != nil {
					t.Fatalf("%s operand %d: %v", test.operator, depth, peekErr)
				}
				if got.Kind != want.Kind || got.Value != want.Value || got.Executable != want.Executable {
					t.Fatalf("%s changed operand %d: got %#v, want %#v", test.operator, depth, got, want)
				}
			}
		})
	}
}

func TestExitAndStopWithoutMatchingScopePreserveState(t *testing.T) {
	cases := []struct {
		name     string
		operator string
	}{
		{name: "exit_without_loop_or_repeat", operator: "exit"},
		{name: "stop_without_stopped", operator: "stop"},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			context, err := NewExecutionContext(8, 2, 40)
			if err != nil {
				t.Fatal(err)
			}
			executionStack, err := NewExecutionStack(16)
			if err != nil {
				t.Fatal(err)
			}
			context.ExecutionStack = executionStack

			original := []object.Object{
				{Kind: object.IntegerKind, Value: int64(17)},
				{Kind: object.BooleanKind, Value: true},
			}
			for _, operand := range original {
				if err := context.OperandStack.Push(operand); err != nil {
					t.Fatal(err)
				}
			}

			err = NewStandardOperatorRegistry().Execute(test.operator, context)
			if err == nil {
				t.Fatalf("%s succeeded without a matching control scope", test.operator)
			}
			if got := executionStack.Len(); got != 0 {
				t.Fatalf("%s changed execution stack depth to %d, want 0", test.operator, got)
			}
			if got, want := context.OperandStack.Len(), len(original); got != want {
				t.Fatalf("%s changed operand depth to %d, want %d", test.operator, got, want)
			}
			for depth, want := range original {
				got, peekErr := context.OperandStack.Peek(len(original) - 1 - depth)
				if peekErr != nil {
					t.Fatalf("%s operand %d: %v", test.operator, depth, peekErr)
				}
				if got.Kind != want.Kind || got.Value != want.Value {
					t.Fatalf("%s changed operand %d: got %#v, want %#v", test.operator, depth, got, want)
				}
			}
		})
	}
}

func TestConditionalOperatorsExecuteOnlySelectedProcedures(t *testing.T) {
	cases := []struct {
		name    string
		objects []object.Object
		want    []object.Object
	}{
		{
			name: "if_true",
			objects: []object.Object{
				{Kind: object.BooleanKind, Value: true},
				{Kind: object.ProcedureKind, Children: []object.Object{{Kind: object.IntegerKind, Value: int64(31)}}},
				{Kind: object.NameKind, Value: "if", Executable: true},
			},
			want: []object.Object{{Kind: object.IntegerKind, Value: int64(31)}},
		},
		{
			name: "if_false",
			objects: []object.Object{
				{Kind: object.BooleanKind, Value: false},
				{Kind: object.ProcedureKind, Children: []object.Object{{Kind: object.IntegerKind, Value: int64(31)}}},
				{Kind: object.NameKind, Value: "if", Executable: true},
			},
		},
		{
			name: "ifelse_true",
			objects: []object.Object{
				{Kind: object.BooleanKind, Value: true},
				{Kind: object.ProcedureKind, Children: []object.Object{{Kind: object.IntegerKind, Value: int64(41)}}},
				{Kind: object.ProcedureKind, Children: []object.Object{{Kind: object.IntegerKind, Value: int64(42)}}},
				{Kind: object.NameKind, Value: "ifelse", Executable: true},
			},
			want: []object.Object{{Kind: object.IntegerKind, Value: int64(41)}},
		},
		{
			name: "ifelse_false",
			objects: []object.Object{
				{Kind: object.BooleanKind, Value: false},
				{Kind: object.ProcedureKind, Children: []object.Object{{Kind: object.IntegerKind, Value: int64(41)}}},
				{Kind: object.ProcedureKind, Children: []object.Object{{Kind: object.IntegerKind, Value: int64(42)}}},
				{Kind: object.NameKind, Value: "ifelse", Executable: true},
			},
			want: []object.Object{{Kind: object.IntegerKind, Value: int64(42)}},
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			context, err := NewExecutionContext(8, 2, 40)
			if err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 16)
			if err != nil {
				t.Fatal(err)
			}
			if err := interpreter.Execute(&object.Program{Objects: test.objects}); err != nil {
				t.Fatalf("Execute() error = %v", err)
			}
			if got, want := context.OperandStack.Len(), len(test.want); got != want {
				t.Fatalf("operand depth = %d, want %d", got, want)
			}
			for depth, want := range test.want {
				got, peekErr := context.OperandStack.Peek(len(test.want) - 1 - depth)
				if peekErr != nil || got.Kind != want.Kind || got.Value != want.Value {
					t.Fatalf("result %d = %#v, %v; want %#v", depth, got, peekErr, want)
				}
			}
			if got := interpreter.ExecutionStack.Len(); got != 0 {
				t.Fatalf("execution stack after %s = %d, want 0", test.name, got)
			}
		})
	}
}

func TestRepeatExecutesProcedureExactNumberOfTimes(t *testing.T) {
	cases := []struct {
		count int64
		want  int64
	}{
		{count: 0, want: 0},
		{count: 1, want: 1},
		{count: 4, want: 4},
	}

	for _, test := range cases {
		t.Run(fmt.Sprintf("count_%d", test.count), func(t *testing.T) {
			context, err := NewExecutionContext(8, 2, 40)
			if err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 16)
			if err != nil {
				t.Fatal(err)
			}
			procedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
				{Kind: object.IntegerKind, Value: int64(1)},
				{Kind: object.NameKind, Value: "add", Executable: true},
			}}
			program := &object.Program{Objects: []object.Object{
				{Kind: object.IntegerKind, Value: int64(0)},
				{Kind: object.IntegerKind, Value: test.count},
				procedure,
				{Kind: object.NameKind, Value: "repeat", Executable: true},
			}}
			if err := interpreter.Execute(program); err != nil {
				t.Fatalf("Execute() error = %v", err)
			}
			if got := context.OperandStack.Len(); got != 1 {
				t.Fatalf("operand depth = %d, want 1", got)
			}
			got, err := context.OperandStack.Peek(0)
			if err != nil || got.Kind != object.IntegerKind || got.Value != test.want {
				t.Fatalf("repeat(%d) result = %#v, %v; want integer %d", test.count, got, err, test.want)
			}
			if got := interpreter.ExecutionStack.Len(); got != 0 {
				t.Fatalf("execution stack after repeat(%d) = %d, want 0", test.count, got)
			}
		})
	}
}

func TestControlOperatorSchedulingOverflowPreservesOperands(t *testing.T) {
	largeProcedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.IntegerKind, Value: int64(2)},
		{Kind: object.IntegerKind, Value: int64(3)},
		{Kind: object.IntegerKind, Value: int64(4)},
		{Kind: object.IntegerKind, Value: int64(5)},
	}}
	emptyProcedure := object.Object{Kind: object.ProcedureKind}
	cases := []struct {
		name         string
		objects      []object.Object
		wantOperands []object.Object
	}{
		{
			name: "if",
			objects: []object.Object{
				{Kind: object.BooleanKind, Value: true}, largeProcedure,
				{Kind: object.NameKind, Value: "if", Executable: true},
			},
			wantOperands: []object.Object{{Kind: object.BooleanKind, Value: true}, largeProcedure},
		},
		{
			name: "ifelse",
			objects: []object.Object{
				{Kind: object.BooleanKind, Value: true}, largeProcedure, emptyProcedure,
				{Kind: object.NameKind, Value: "ifelse", Executable: true},
			},
			wantOperands: []object.Object{{Kind: object.BooleanKind, Value: true}, largeProcedure, emptyProcedure},
		},
		{
			name: "repeat",
			objects: []object.Object{
				{Kind: object.IntegerKind, Value: int64(2)}, largeProcedure,
				{Kind: object.NameKind, Value: "repeat", Executable: true},
			},
			wantOperands: []object.Object{{Kind: object.IntegerKind, Value: int64(2)}, largeProcedure},
		},
	}

	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			context, err := NewExecutionContext(8, 2, 40)
			if err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 4)
			if err != nil {
				t.Fatal(err)
			}
			err = interpreter.Execute(&object.Program{Objects: test.objects})
			if !errors.Is(err, ErrStackOverflow) {
				t.Fatalf("Execute() error = %v, want ErrStackOverflow", err)
			}
			if got, want := context.OperandStack.Len(), len(test.wantOperands); got != want {
				t.Fatalf("operand depth after scheduling overflow = %d, want %d", got, want)
			}
			for depth, want := range test.wantOperands {
				got, peekErr := context.OperandStack.Peek(len(test.wantOperands) - 1 - depth)
				if peekErr != nil || got.Kind != want.Kind || got.Value != want.Value || got.Executable != want.Executable || len(got.Children) != len(want.Children) {
					t.Fatalf("operand %d after scheduling overflow = %#v, %v; want %#v", depth, got, peekErr, want)
				}
			}
			if got := interpreter.ExecutionStack.Len(); got != 0 {
				t.Fatalf("execution stack after scheduling overflow = %d, want 0", got)
			}
		})
	}
}

func TestExitInsideLoopNestedInRepeatPreservesOuterRepeat(t *testing.T) {
	context, err := NewExecutionContext(12, 2, 160)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 48)
	if err != nil {
		t.Fatal(err)
	}

	loopBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.NameKind, Value: "add", Executable: true},
		{Kind: object.NameKind, Value: "exit", Executable: true},
		{Kind: object.IntegerKind, Value: int64(100)}, // Discarded by the inner loop exit.
	}}
	repeatBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		loopBody,
		{Kind: object.NameKind, Value: "loop", Executable: true},
		{Kind: object.IntegerKind, Value: int64(10)},
		{Kind: object.NameKind, Value: "add", Executable: true},
	}}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(0)},
		{Kind: object.IntegerKind, Value: int64(3)},
		repeatBody,
		{Kind: object.NameKind, Value: "repeat", Executable: true},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("operand depth after nested loop/repeat = %d, want 1", context.OperandStack.Len())
	}
	got, err := context.OperandStack.Peek(0)
	if err != nil || got.Kind != object.IntegerKind || got.Value != int64(33) {
		t.Fatalf("nested loop/repeat result = %#v, %v; want integer 33", got, err)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after nested loop/repeat = %d, want 0", got)
	}
}

func TestStopInsideLoopNestedInStoppedDiscardsOnlyStoppedScope(t *testing.T) {
	context, err := NewExecutionContext(12, 2, 100)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 40)
	if err != nil {
		t.Fatal(err)
	}

	loopBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "stop", Executable: true},
		{Kind: object.IntegerKind, Value: int64(99)}, // Discarded with the stopped scope.
	}}
	stoppedBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		loopBody,
		{Kind: object.NameKind, Value: "loop", Executable: true},
		{Kind: object.IntegerKind, Value: int64(42)}, // Also discarded by stop.
	}}
	program := &object.Program{Objects: []object.Object{
		stoppedBody,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(7)}, // Runs after stopped catches stop.
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	want := []object.Object{
		{Kind: object.BooleanKind, Value: true},
		{Kind: object.IntegerKind, Value: int64(7)},
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after nested stop = %d, want %d", got, len(want))
	}
	for depth, expected := range want {
		got, peekErr := context.OperandStack.Peek(len(want) - 1 - depth)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("nested stop result %d = %#v, %v; want %#v", depth, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after nested stop = %d, want 0", got)
	}
}

func TestStoppedNormalCompletionInsideLoopCanExitLoop(t *testing.T) {
	context, err := NewExecutionContext(12, 2, 100)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 40)
	if err != nil {
		t.Fatal(err)
	}

	stoppedBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(5)},
	}}
	loopBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		stoppedBody,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.NameKind, Value: "exit", Executable: true},
		{Kind: object.IntegerKind, Value: int64(99)}, // Discarded by exit.
	}}
	program := &object.Program{Objects: []object.Object{
		loopBody,
		{Kind: object.NameKind, Value: "loop", Executable: true},
		{Kind: object.IntegerKind, Value: int64(8)},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	want := []object.Object{
		{Kind: object.IntegerKind, Value: int64(5)},
		{Kind: object.BooleanKind, Value: false},
		{Kind: object.IntegerKind, Value: int64(8)},
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after stopped inside loop = %d, want %d", got, len(want))
	}
	for depth, expected := range want {
		got, peekErr := context.OperandStack.Peek(len(want) - 1 - depth)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("stopped-in-loop result %d = %#v, %v; want %#v", depth, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after stopped inside loop = %d, want 0", got)
	}
}

func TestNestedLoopExecutionErrorRestoresContextAndAllowsReuse(t *testing.T) {
	context, err := NewExecutionContext(8, 2, 80)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 24)
	if err != nil {
		t.Fatal(err)
	}
	previousStack, err := NewExecutionStack(2)
	if err != nil {
		t.Fatal(err)
	}
	context.ExecutionStack = previousStack

	loopBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "missing_nested_loop_name", Executable: true},
	}}
	err = interpreter.Execute(&object.Program{Objects: []object.Object{
		loopBody,
		{Kind: object.NameKind, Value: "loop", Executable: true},
	}})
	if !errors.Is(err, ErrUndefinedName) {
		t.Fatalf("nested loop execution error = %v, want ErrUndefinedName", err)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after nested loop error = %d, want 0", got)
	}
	if context.ExecutionStack != previousStack {
		t.Fatal("execution context did not restore previous execution stack")
	}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(13)},
	}}); err != nil {
		t.Fatalf("interpreter reuse after nested loop error: %v", err)
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != object.IntegerKind || got.Value != int64(13) {
		t.Fatalf("interpreter reuse result = %#v, %v", got, peekErr)
	}
}

func TestLoopExecutionBudgetExhaustionClearsMarkersAndRestoresContext(t *testing.T) {
	context, err := NewExecutionContext(12, 2, 4)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil {
		t.Fatal(err)
	}
	previousStack, err := NewExecutionStack(2)
	if err != nil {
		t.Fatal(err)
	}
	context.ExecutionStack = previousStack

	body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
	}}
	program := &object.Program{Objects: []object.Object{
		body,
		{Kind: object.NameKind, Value: "loop", Executable: true},
	}}
	err = interpreter.Execute(program)
	if !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("Execute() error = %v, want ErrExecutionLimit", err)
	}
	if got := context.Steps(); got != 4 {
		t.Fatalf("execution steps = %d, want budget limit 4", got)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("completed loop body side effects = %d, want 1", got)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after budget exhaustion = %d, want 0", got)
	}
	if context.ExecutionStack != previousStack {
		t.Fatal("execution context did not restore previous execution stack")
	}
}

func TestRepeatExecutionBudgetExhaustionClearsIterationMarker(t *testing.T) {
	context, err := NewExecutionContext(12, 2, 4)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil {
		t.Fatal(err)
	}
	body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
	}}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(5)},
		body,
		{Kind: object.NameKind, Value: "repeat", Executable: true},
	}}
	err = interpreter.Execute(program)
	if !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("Execute() error = %v, want ErrExecutionLimit", err)
	}
	if got := context.Steps(); got != 4 {
		t.Fatalf("execution steps = %d, want budget limit 4", got)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("completed repeat body side effects = %d, want 1", got)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after repeat budget exhaustion = %d, want 0", got)
	}
}

func TestStoppedExecutionBudgetExhaustionDoesNotReportNormalCompletion(t *testing.T) {
	context, err := NewExecutionContext(12, 2, 3)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 24)
	if err != nil {
		t.Fatal(err)
	}
	body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(23)},
	}}
	program := &object.Program{Objects: []object.Object{
		body,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
	}}
	err = interpreter.Execute(program)
	if !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("Execute() error = %v, want ErrExecutionLimit", err)
	}
	if got := context.Steps(); got != 3 {
		t.Fatalf("execution steps = %d, want budget limit 3", got)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand depth after interrupted stopped = %d, want 1 (body result only)", got)
	}
	value, peekErr := context.OperandStack.Peek(0)
	if peekErr != nil || value.Kind != object.IntegerKind || value.Value != int64(23) {
		t.Fatalf("stopped body side effect = %#v, %v; want integer 23", value, peekErr)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after stopped budget exhaustion = %d, want 0", got)
	}
}

func TestLoopScopeSchedulingAtExactCapacityAndOneBelow(t *testing.T) {
	procedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "exit", Executable: true},
		{Kind: object.IntegerKind, Value: int64(99)},
	}}
	for _, test := range []struct {
		name    string
		limit   int
		wantErr error
	}{
		{name: "exact capacity", limit: 3},
		{name: "one below capacity", limit: 2, wantErr: ErrStackOverflow},
	} {
		t.Run(test.name, func(t *testing.T) {
			context, err := NewExecutionContext(8, 2, 30)
			if err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), test.limit)
			if err != nil {
				t.Fatal(err)
			}
			err = interpreter.Execute(&object.Program{Objects: []object.Object{
				procedure,
				{Kind: object.NameKind, Value: "loop", Executable: true},
			}})
			if test.wantErr != nil {
				if !errors.Is(err, test.wantErr) {
					t.Fatalf("Execute() error = %v, want %v", err, test.wantErr)
				}
				if got := context.OperandStack.Len(); got != 1 {
					t.Fatalf("operand depth after loop scheduling failure = %d, want 1", got)
				}
				if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != object.ProcedureKind {
					t.Fatalf("loop procedure after scheduling failure = %#v, %v", got, peekErr)
				}
			} else if err != nil {
				t.Fatalf("Execute() at exact capacity: %v", err)
			}
			if got := interpreter.ExecutionStack.Len(); got != 0 {
				t.Fatalf("execution stack after loop boundary case = %d, want 0", got)
			}
		})
	}
}

func TestRepeatAndStoppedScopesScheduleAtExactCapacity(t *testing.T) {
	cases := []struct {
		name    string
		objects []object.Object
		want    []object.Object
	}{
		{
			name: "repeat",
			objects: []object.Object{
				{Kind: object.IntegerKind, Value: int64(1)},
				{Kind: object.ProcedureKind, Children: []object.Object{
					{Kind: object.IntegerKind, Value: int64(7)},
					{Kind: object.IntegerKind, Value: int64(8)},
				}},
				{Kind: object.NameKind, Value: "repeat", Executable: true},
			},
			want: []object.Object{
				{Kind: object.IntegerKind, Value: int64(7)},
				{Kind: object.IntegerKind, Value: int64(8)},
			},
		},
		{
			name: "stopped",
			objects: []object.Object{
				{Kind: object.ProcedureKind, Children: []object.Object{
					{Kind: object.IntegerKind, Value: int64(7)},
					{Kind: object.IntegerKind, Value: int64(8)},
				}},
				{Kind: object.NameKind, Value: "stopped", Executable: true},
			},
			want: []object.Object{
				{Kind: object.IntegerKind, Value: int64(7)},
				{Kind: object.IntegerKind, Value: int64(8)},
				{Kind: object.BooleanKind, Value: false},
			},
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			context, err := NewExecutionContext(8, 2, 40)
			if err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 3)
			if err != nil {
				t.Fatal(err)
			}
			if err := interpreter.Execute(&object.Program{Objects: test.objects}); err != nil {
				t.Fatalf("Execute() at exact scope capacity: %v", err)
			}
			if got := context.OperandStack.Len(); got != len(test.want) {
				t.Fatalf("operand depth = %d, want %d", got, len(test.want))
			}
			for depth, want := range test.want {
				got, peekErr := context.OperandStack.Peek(len(test.want) - 1 - depth)
				if peekErr != nil || got.Kind != want.Kind || got.Value != want.Value {
					t.Fatalf("result %d = %#v, %v; want %#v", depth, got, peekErr, want)
				}
			}
			if got := interpreter.ExecutionStack.Len(); got != 0 {
				t.Fatalf("execution stack after exact-capacity scope = %d, want 0", got)
			}
		})
	}
}

func TestStoppedNormalCompletionOperandOverflowClearsMarker(t *testing.T) {
	context, err := NewExecutionContext(1, 2, 20)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 2)
	if err != nil {
		t.Fatal(err)
	}
	body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(31)},
	}}
	err = interpreter.Execute(&object.Program{Objects: []object.Object{
		body,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
	}})
	if !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("stopped completion error = %v, want ErrStackOverflow", err)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand depth after stopped completion overflow = %d, want 1", got)
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != object.IntegerKind || got.Value != int64(31) {
		t.Fatalf("completed stopped body side effect = %#v, %v", got, peekErr)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after stopped completion overflow = %d, want 0", got)
	}
}

func TestInterpreterOperatorDispatchConsumesOneBudgetUnitPerDispatch(t *testing.T) {
	tests := []struct {
		name      string
		budget    uint64
		wantErr   error
		wantCalls int
	}{
		{name: "exact budget", budget: 2, wantCalls: 2},
		{name: "one below", budget: 1, wantErr: ErrExecutionLimit, wantCalls: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			context, err := NewExecutionContext(4, 4, tt.budget)
			if err != nil {
				t.Fatal(err)
			}
			registry := NewStandardOperatorRegistry()
			calls := 0
			if err := registry.Register("budget_dispatch_probe", func(*ExecutionContext) error { calls++; return nil }); err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, registry, 4)
			if err != nil {
				t.Fatal(err)
			}
			program := &object.Program{Objects: []object.Object{
				{Kind: object.OperatorKind, Value: "budget_dispatch_probe"},
				{Kind: object.NameKind, Value: "budget_dispatch_probe", Executable: true},
			}}
			err = interpreter.Execute(program)
			if tt.wantErr == nil && err != nil {
				t.Fatalf("Execute() = %v, want success", err)
			}
			if tt.wantErr != nil && !errors.Is(err, tt.wantErr) {
				t.Fatalf("Execute() = %v, want %v", err, tt.wantErr)
			}
			if calls != tt.wantCalls {
				t.Fatalf("operator callback calls = %d, want %d", calls, tt.wantCalls)
			}
			if context.Steps() != tt.budget {
				t.Fatalf("steps = %d, want %d", context.Steps(), tt.budget)
			}
			if context.RemainingBudget() != 0 {
				t.Fatalf("remaining budget = %d, want 0", context.RemainingBudget())
			}
			if interpreter.ExecutionStack.Len() != 0 {
				t.Fatalf("execution stack retained %d objects", interpreter.ExecutionStack.Len())
			}
			if context.ExecutionStack != nil {
				t.Fatal("context retained interpreter execution stack")
			}
		})
	}
}
func TestExecutionBudgetAccumulatesAcrossInterpreterExecuteCalls(t *testing.T) {
	context, err := NewExecutionContext(8, 2, 1)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 8)
	if err != nil {
		t.Fatal(err)
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(41)},
	}}); err != nil {
		t.Fatalf("first Execute() = %v", err)
	}
	if got := context.Steps(); got != 1 {
		t.Fatalf("steps after first Execute() = %d, want 1", got)
	}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(42)},
	}}); !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("second Execute() error = %v, want ErrExecutionLimit", err)
	}
	if got := context.Steps(); got != 1 {
		t.Fatalf("steps after exhausted second Execute() = %d, want 1", got)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand depth after second Execute() = %d, want 1", got)
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != object.IntegerKind || got.Value != int64(41) {
		t.Fatalf("operand after second Execute() = %#v, %v; want first result 41", got, peekErr)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after exhausted reuse = %d, want 0", got)
	}
}

func TestExecutionBudgetExhaustionOnReuseRestoresPreviousExecutionStack(t *testing.T) {
	context, err := NewExecutionContext(8, 2, 1)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 8)
	if err != nil {
		t.Fatal(err)
	}
	previousStack, err := NewExecutionStack(2)
	if err != nil {
		t.Fatal(err)
	}
	sentinel := object.Object{Kind: object.IntegerKind, Value: int64(77)}
	if err := previousStack.Push(sentinel); err != nil {
		t.Fatal(err)
	}
	context.ExecutionStack = previousStack

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
	}}); err != nil {
		t.Fatalf("first Execute() = %v", err)
	}
	err = interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(2)},
		{Kind: object.IntegerKind, Value: int64(3)},
	}})
	if !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("second Execute() error = %v, want ErrExecutionLimit", err)
	}
	if context.ExecutionStack != previousStack {
		t.Fatal("previous execution stack was not restored after budget exhaustion")
	}
	if got := previousStack.Len(); got != 1 {
		t.Fatalf("previous execution stack depth = %d, want 1", got)
	}
	if got, popErr := previousStack.Pop(); popErr != nil || got.Value != int64(77) {
		t.Fatalf("previous execution stack sentinel = %#v, %v", got, popErr)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("interpreter execution stack after budget exhaustion = %d, want 0", got)
	}
}

func TestNestedRepeatLoopErrorRestoresContextAndAllowsInterpreterReuse(t *testing.T) {
	context, err := NewExecutionContext(12, 2, 100)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil {
		t.Fatal(err)
	}
	previousStack, err := NewExecutionStack(2)
	if err != nil {
		t.Fatal(err)
	}
	if err := previousStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(88)}); err != nil {
		t.Fatal(err)
	}
	context.ExecutionStack = previousStack

	innerLoop := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.NameKind, Value: "missing_inside_nested_repeat_loop", Executable: true},
	}}
	repeatBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		innerLoop,
		{Kind: object.NameKind, Value: "loop", Executable: true},
	}}
	err = interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(2)},
		repeatBody,
		{Kind: object.NameKind, Value: "repeat", Executable: true},
	}})
	if !errors.Is(err, ErrUndefinedName) {
		t.Fatalf("nested repeat/loop error = %v, want ErrUndefinedName", err)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after nested error = %d, want 0", got)
	}
	if context.ExecutionStack != previousStack {
		t.Fatal("previous execution stack was not restored after nested error")
	}
	if got := previousStack.Len(); got != 1 {
		t.Fatalf("previous execution stack depth = %d, want 1", got)
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(55)},
	}}); err != nil {
		t.Fatalf("interpreter reuse after nested error: %v", err)
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != object.IntegerKind || got.Value != int64(55) {
		t.Fatalf("interpreter reuse result = %#v, %v", got, peekErr)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after successful reuse = %d, want 0", got)
	}
}

func TestIfElseSchedulingOverflowPreservesAllOperandsAndExecutionStack(t *testing.T) {
	context, err := NewExecutionContext(8, 2, 20)
	if err != nil {
		t.Fatal(err)
	}
	stack, err := NewExecutionStack(2)
	if err != nil {
		t.Fatal(err)
	}
	sentinel := object.Object{Kind: object.IntegerKind, Value: int64(90)}
	if err := stack.Push(sentinel); err != nil {
		t.Fatal(err)
	}
	context.ExecutionStack = stack
	condition := object.Object{Kind: object.BooleanKind, Value: true}
	trueProcedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.IntegerKind, Value: int64(2)},
	}}
	falseProcedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(3)},
	}}
	for _, value := range []object.Object{condition, trueProcedure, falseProcedure} {
		if err := context.OperandStack.Push(value); err != nil {
			t.Fatal(err)
		}
	}

	err = NewStandardOperatorRegistry().Execute("ifelse", context)
	if !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("ifelse scheduling error = %v, want ErrStackOverflow", err)
	}
	want := []object.Object{condition, trueProcedure, falseProcedure}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after ifelse overflow = %d, want %d", got, len(want))
	}
	for depth, expected := range want {
		got, peekErr := context.OperandStack.Peek(len(want) - 1 - depth)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("ifelse operand %d = %#v, %v; want %#v", depth, got, peekErr, expected)
		}
	}
	if got := stack.Len(); got != 1 {
		t.Fatalf("execution stack depth after ifelse overflow = %d, want 1", got)
	}
	if got, popErr := stack.Pop(); popErr != nil || got.Value != int64(90) {
		t.Fatalf("execution stack sentinel after ifelse overflow = %#v, %v", got, popErr)
	}
}

func TestEndProtectsInitializedSystemDictionary(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 20)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 8)
	if err != nil {
		t.Fatal(err)
	}
	if context.DictionaryStack.Len() != 2 {
		t.Fatalf("initialized dictionary depth = %d, want systemdict and userdict", context.DictionaryStack.Len())
	}
	if err := interpreter.Operators.Execute("end", context); err != nil {
		t.Fatalf("end should remove userdict: %v", err)
	}
	if context.DictionaryStack.Len() != 1 {
		t.Fatalf("dictionary depth after first end = %d, want 1", context.DictionaryStack.Len())
	}
	current, err := context.DictionaryStack.Current()
	if err != nil || current != context.SystemDictionary {
		t.Fatalf("remaining dictionary = %p, %v; want base systemdict %p", current, err, context.SystemDictionary)
	}
	if err := interpreter.Operators.Execute("userdict", context); err != nil {
		t.Fatalf("userdict should remain addressable after end: %v", err)
	}
	if err := interpreter.Operators.Execute("begin", context); err != nil {
		t.Fatalf("begin should reintroduce userdict: %v", err)
	}
	if context.DictionaryStack.Len() != 2 {
		t.Fatalf("dictionary depth after userdict begin = %d, want 2", context.DictionaryStack.Len())
	}
	current, err = context.DictionaryStack.Current()
	if err != nil || current != context.UserDictionary {
		t.Fatalf("reintroduced dictionary = %p, %v; want userdict %p", current, err, context.UserDictionary)
	}
	if err := interpreter.Operators.Execute("end", context); err != nil {
		t.Fatalf("end should remove reintroduced userdict: %v", err)
	}
	if context.DictionaryStack.Len() != 1 {
		t.Fatalf("dictionary depth after removing reintroduced userdict = %d, want 1", context.DictionaryStack.Len())
	}
	if err := interpreter.Operators.Execute("end", context); !errors.Is(err, ErrDictStackUnderflow) {
		t.Fatalf("end with only systemdict = %v, want ErrDictStackUnderflow", err)
	}
	if context.DictionaryStack.Len() != 1 {
		t.Fatalf("failed end changed dictionary depth to %d, want 1", context.DictionaryStack.Len())
	}
	current, err = context.DictionaryStack.Current()
	if err != nil || current != context.SystemDictionary {
		t.Fatalf("failed end removed systemdict: current=%p err=%v", current, err)
	}
}

func TestInterpreterRestoresOuterDictionaryAfterNestedScope(t *testing.T) {
	context, err := NewExecutionContext(12, 4, 100)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 16)
	if err != nil {
		t.Fatal(err)
	}
	literalX := object.Object{Kind: object.LiteralNameKind, Value: "scope-value"}
	executableX := object.Object{Kind: object.NameKind, Value: "scope-value", Executable: true}
	operator := func(name string) object.Object {
		return object.Object{Kind: object.OperatorKind, Value: name}
	}
	program := &object.Program{Objects: []object.Object{
		literalX,
		{Kind: object.IntegerKind, Value: int64(11)},
		operator("def"),
		{Kind: object.IntegerKind, Value: int64(4)},
		operator("dict"),
		operator("begin"),
		literalX,
		{Kind: object.IntegerKind, Value: int64(22)},
		operator("def"),
		executableX,
		operator("end"),
		executableX,
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute nested dictionary scope: %v", err)
	}
	if got := context.DictionaryStack.Len(); got != 2 {
		t.Fatalf("dictionary depth after scope exit = %d, want systemdict and userdict", got)
	}
	if got := context.OperandStack.Len(); got != 2 {
		t.Fatalf("operand stack length = %d, want two resolved values", got)
	}
	outerValue, err := context.OperandStack.Pop()
	if err != nil || outerValue.Kind != object.IntegerKind || outerValue.Value != int64(11) {
		t.Fatalf("outer-scope lookup after end = %#v, %v; want 11", outerValue, err)
	}
	innerValue, err := context.OperandStack.Pop()
	if err != nil || innerValue.Kind != object.IntegerKind || innerValue.Value != int64(22) {
		t.Fatalf("inner-scope lookup = %#v, %v; want 22", innerValue, err)
	}
}

func TestDictionaryAccessFailuresPreserveOperatorOperands(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	key := object.Object{Kind: object.LiteralNameKind, Value: "protected"}

	t.Run("readonly def and store", func(t *testing.T) {
		dictionary, err := object.NewDictionary(4)
		if err != nil {
			t.Fatal(err)
		}
		if err := dictionary.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(1)}); err != nil {
			t.Fatal(err)
		}
		if err := dictionary.SetAccess(object.ReadOnly); err != nil {
			t.Fatal(err)
		}
		context, err := NewExecutionContext(8, 2, 30)
		if err != nil {
			t.Fatal(err)
		}
		if err := context.DictionaryStack.Push(dictionary); err != nil {
			t.Fatal(err)
		}

		for _, operation := range []string{"def", "store"} {
			t.Run(operation, func(t *testing.T) {
				context.OperandStack.Clear()
				if err := context.OperandStack.Push(key); err != nil {
					t.Fatal(err)
				}
				if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(2)}); err != nil {
					t.Fatal(err)
				}
				if err := registry.Execute(operation, context); err == nil {
					t.Fatalf("%s succeeded against readonly dictionary", operation)
				}
				if context.OperandStack.Len() != 2 {
					t.Fatalf("%s consumed operands after access failure; depth=%d", operation, context.OperandStack.Len())
				}
				value, found, err := dictionary.Get(key)
				if err != nil || !found || value.Value != int64(1) {
					t.Fatalf("dictionary value after rejected %s = %#v, found=%v, err=%v; want original 1", operation, value, found, err)
				}
			})
		}
	})

	for _, access := range []object.Access{object.ExecuteOnly, object.NoAccess} {
		access := access
		t.Run(fmt.Sprintf("lookup access %d", access), func(t *testing.T) {
			dictionary, err := object.NewDictionary(2)
			if err != nil {
				t.Fatal(err)
			}
			if err := dictionary.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(9)}); err != nil {
				t.Fatal(err)
			}
			if err := dictionary.SetAccess(access); err != nil {
				t.Fatal(err)
			}
			context, err := NewExecutionContext(4, 2, 20)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.DictionaryStack.Push(dictionary); err != nil {
				t.Fatal(err)
			}
			for _, operation := range []string{"load", "where"} {
				t.Run(operation, func(t *testing.T) {
					context.OperandStack.Clear()
					if err := context.OperandStack.Push(key); err != nil {
						t.Fatal(err)
					}
					if err := registry.Execute(operation, context); err == nil {
						t.Fatalf("%s succeeded against access mode %d", operation, access)
					}
					if context.OperandStack.Len() != 1 {
						t.Fatalf("%s consumed key after access failure; depth=%d", operation, context.OperandStack.Len())
					}
					got, err := context.OperandStack.Peek(0)
					if err != nil || got.Kind != object.LiteralNameKind || got.Value != key.Value {
						t.Fatalf("%s operand after access failure = %#v, %v; want original key", operation, got, err)
					}
				})
			}
		})
	}
}

func TestDictionaryCoreOperatorsAndFailureAtomicity(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	dictionary, err := object.NewDictionary(4)
	if err != nil {
		t.Fatal(err)
	}
	key := object.Object{Kind: object.LiteralNameKind, Value: "answer"}
	missing := object.Object{Kind: object.LiteralNameKind, Value: "missing"}
	initial := object.Object{Kind: object.IntegerKind, Value: int64(41)}
	replacement := object.Object{Kind: object.IntegerKind, Value: int64(42)}
	if err := dictionary.Put(key, initial); err != nil {
		t.Fatal(err)
	}
	dictObject := object.Object{Kind: object.DictionaryKind, Value: dictionary}
	context, err := NewExecutionContext(8, 2, 100)
	if err != nil {
		t.Fatal(err)
	}
	push := func(values ...object.Object) {
		t.Helper()
		context.OperandStack.Clear()
		for _, value := range values {
			if err := context.OperandStack.Push(value); err != nil {
				t.Fatal(err)
			}
		}
	}
	top := func() object.Object {
		t.Helper()
		value, err := context.OperandStack.Peek(0)
		if err != nil {
			t.Fatal(err)
		}
		return value
	}

	t.Run("length and maxlength", func(t *testing.T) {
		push(dictObject)
		if err := registry.Execute("length", context); err != nil {
			t.Fatal(err)
		}
		if got := top(); got.Kind != object.IntegerKind || got.Value != int64(1) {
			t.Fatalf("dictionary length = %#v, want 1", got)
		}
		push(dictObject)
		if err := registry.Execute("maxlength", context); err != nil {
			t.Fatal(err)
		}
		if got := top(); got.Kind != object.IntegerKind || got.Value != int64(4) {
			t.Fatalf("dictionary maxlength = %#v, want 4", got)
		}
	})

	t.Run("get put known undef", func(t *testing.T) {
		push(dictObject, key)
		if err := registry.Execute("get", context); err != nil {
			t.Fatal(err)
		}
		if got := top(); got.Kind != object.IntegerKind || got.Value != int64(41) {
			t.Fatalf("dictionary get = %#v, want 41", got)
		}

		push(dictObject, key, replacement)
		if err := registry.Execute("put", context); err != nil {
			t.Fatal(err)
		}
		if context.OperandStack.Len() != 0 {
			t.Fatalf("dictionary put left %d operands", context.OperandStack.Len())
		}

		push(dictObject, key)
		if err := registry.Execute("known", context); err != nil {
			t.Fatal(err)
		}
		if got := top(); got.Kind != object.BooleanKind || got.Value != true {
			t.Fatalf("known existing key = %#v, want true", got)
		}
		push(dictObject, missing)
		if err := registry.Execute("known", context); err != nil {
			t.Fatal(err)
		}
		if got := top(); got.Kind != object.BooleanKind || got.Value != false {
			t.Fatalf("known missing key = %#v, want false", got)
		}

		push(dictObject, key)
		if err := registry.Execute("undef", context); err != nil {
			t.Fatal(err)
		}
		if dictionary.Len() != 0 {
			t.Fatalf("dictionary length after undef = %d, want 0", dictionary.Len())
		}
	})

	t.Run("missing get preserves operands", func(t *testing.T) {
		push(dictObject, missing)
		if err := registry.Execute("get", context); err == nil {
			t.Fatal("get succeeded for missing key")
		}
		if context.OperandStack.Len() != 2 {
			t.Fatalf("missing get consumed operands; depth=%d", context.OperandStack.Len())
		}
	})

	t.Run("readonly mutation failures preserve operands", func(t *testing.T) {
		if err := dictionary.Put(key, initial); err != nil {
			t.Fatal(err)
		}
		if err := dictionary.SetAccess(object.ReadOnly); err != nil {
			t.Fatal(err)
		}
		for _, operation := range []string{"put", "undef"} {
			push(dictObject, key)
			if operation == "put" {
				if err := context.OperandStack.Push(replacement); err != nil {
					t.Fatal(err)
				}
			}
			if err := registry.Execute(operation, context); err == nil {
				t.Fatalf("%s succeeded on readonly dictionary", operation)
			}
			wantDepth := 2
			if operation == "put" {
				wantDepth = 3
			}
			if context.OperandStack.Len() != wantDepth {
				t.Fatalf("%s failure consumed operands; depth=%d want %d", operation, context.OperandStack.Len(), wantDepth)
			}
		}
	})
}

func TestCopySupportsDictionariesAndPreservesOperandsOnFailure(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	key := object.Object{Kind: object.LiteralNameKind, Value: "key"}
	source, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	if err := source.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(7)}); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(8, 2, 30)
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
	if err := registry.Execute("copy", context); err != nil {
		t.Fatal(err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("dictionary copy stack depth = %d, want 1", context.OperandStack.Len())
	}
	result, err := context.OperandStack.Peek(0)
	if err != nil || result.Value != destination {
		t.Fatalf("dictionary copy result = %#v, %v; want destination", result, err)
	}
	if got, found, err := destination.Get(key); err != nil || !found || got.Value != int64(7) {
		t.Fatalf("copied dictionary value = %#v, found=%v, err=%v", got, found, err)
	}

	tooSmall, err := object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := tooSmall.Put(object.Object{Kind: object.LiteralNameKind, Value: "existing"}, object.Object{Kind: object.IntegerKind, Value: int64(99)}); err != nil {
		t.Fatal(err)
	}
	multiSource, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	if err := multiSource.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(8)}); err != nil {
		t.Fatal(err)
	}
	if err := multiSource.Put(object.Object{Kind: object.LiteralNameKind, Value: "new"}, object.Object{Kind: object.IntegerKind, Value: int64(9)}); err != nil {
		t.Fatal(err)
	}
	context.OperandStack.Clear()
	_ = context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: multiSource})
	_ = context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: tooSmall})
	if err := registry.Execute("copy", context); err == nil {
		t.Fatal("dictionary copy succeeded with insufficient capacity")
	}
	if context.OperandStack.Len() != 2 {
		t.Fatalf("failed dictionary copy consumed operands; depth=%d", context.OperandStack.Len())
	}
	if got, found, err := tooSmall.Get(object.Object{Kind: object.LiteralNameKind, Value: "existing"}); err != nil || !found || got.Value != int64(99) {
		t.Fatalf("destination mutated on failed dictionary copy: %#v, %v, %v", got, found, err)
	}
	if tooSmall.Len() != 1 {
		t.Fatalf("destination length after failed copy = %d, want 1", tooSmall.Len())
	}
}

func TestDictionaryOperatorsShareScalarKeyContract(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	dictionary, err := object.NewDictionary(4)
	if err != nil {
		t.Fatal(err)
	}
	dictObject := object.Object{Kind: object.DictionaryKind, Value: dictionary}
	context, err := NewExecutionContext(8, 2, 50)
	if err != nil {
		t.Fatal(err)
	}
	keys := []object.Object{
		{Kind: object.StringKind, Value: "plain-string"},
		{Kind: object.IntegerKind, Value: int64(12)},
		{Kind: object.BooleanKind, Value: true},
		{Kind: object.RealKind, Value: 4.25},
	}
	for i, key := range keys {
		value := object.Object{Kind: object.IntegerKind, Value: int64(i + 1)}
		context.OperandStack.Clear()
		_ = context.OperandStack.Push(dictObject)
		_ = context.OperandStack.Push(key)
		_ = context.OperandStack.Push(value)
		if err := registry.Execute("put", context); err != nil {
			t.Fatalf("put key kind %s: %v", key.Kind, err)
		}

		_ = context.OperandStack.Push(dictObject)
		_ = context.OperandStack.Push(key)
		if err := registry.Execute("get", context); err != nil {
			t.Fatalf("get key kind %s: %v", key.Kind, err)
		}
		got, _ := context.OperandStack.Peek(0)
		if got.Value != int64(i+1) {
			t.Fatalf("get key kind %s = %#v", key.Kind, got)
		}

		context.OperandStack.Clear()
		_ = context.OperandStack.Push(dictObject)
		_ = context.OperandStack.Push(key)
		if err := registry.Execute("known", context); err != nil {
			t.Fatalf("known key kind %s: %v", key.Kind, err)
		}
		known, _ := context.OperandStack.Peek(0)
		if known.Kind != object.BooleanKind || known.Value != true {
			t.Fatalf("known key kind %s = %#v", key.Kind, known)
		}

		context.OperandStack.Clear()
		_ = context.OperandStack.Push(dictObject)
		_ = context.OperandStack.Push(key)
		if err := registry.Execute("undef", context); err != nil {
			t.Fatalf("undef key kind %s: %v", key.Kind, err)
		}
		if dictionary.Len() != 0 {
			t.Fatalf("dictionary length after undef %s = %d", key.Kind, dictionary.Len())
		}
	}

	compositeKey := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(1)}})}
	for _, operation := range []string{"get", "put", "known", "undef"} {
		context.OperandStack.Clear()
		_ = context.OperandStack.Push(dictObject)
		_ = context.OperandStack.Push(compositeKey)
		if operation == "put" {
			_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(99)})
		}
		before := context.OperandStack.Len()
		if err := registry.Execute(operation, context); err == nil {
			t.Fatalf("%s accepted composite dictionary key", operation)
		}
		if context.OperandStack.Len() != before {
			t.Fatalf("%s consumed operands on invalid key", operation)
		}
	}
}

func TestDictionaryCopyRejectsMixedOperandKindsAtomically(t *testing.T) {
	dictionary, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	source := object.Object{Kind: object.DictionaryKind, Value: dictionary}
	array := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(1)}})}
	for _, pair := range [][2]object.Object{{source, array}, {array, source}} {
		context, err := NewExecutionContext(4, 2, 20)
		if err != nil {
			t.Fatal(err)
		}
		_ = context.OperandStack.Push(pair[0])
		_ = context.OperandStack.Push(pair[1])
		if err := NewStandardOperatorRegistry().Execute("copy", context); err == nil {
			t.Fatal("copy accepted mixed dictionary and array operands")
		}
		if context.OperandStack.Len() != 2 {
			t.Fatalf("mixed copy consumed operands: depth=%d", context.OperandStack.Len())
		}
	}
}

func TestLoadUsesDictionaryScalarKeyContract(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	dictionary, err := object.NewDictionary(4)
	if err != nil {
		t.Fatal(err)
	}
	keys := []object.Object{
		{Kind: object.StringKind, Value: "text-key"},
		{Kind: object.IntegerKind, Value: int64(27)},
		{Kind: object.BooleanKind, Value: true},
	}
	for i, key := range keys {
		if err := dictionary.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(i + 10)}); err != nil {
			t.Fatal(err)
		}
	}
	context, err := NewExecutionContext(6, 2, 30)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(dictionary); err != nil {
		t.Fatal(err)
	}
	for i, key := range keys {
		context.OperandStack.Clear()
		if err := context.OperandStack.Push(key); err != nil {
			t.Fatal(err)
		}
		if err := registry.Execute("load", context); err != nil {
			t.Fatalf("load key kind %s: %v", key.Kind, err)
		}
		got, err := context.OperandStack.Peek(0)
		if err != nil || got.Kind != object.IntegerKind || got.Value != int64(i+10) {
			t.Fatalf("load key kind %s = %#v, %v", key.Kind, got, err)
		}
	}
	composite := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(1)}})}
	context.OperandStack.Clear()
	_ = context.OperandStack.Push(composite)
	if err := registry.Execute("load", context); err == nil {
		t.Fatal("load accepted composite key")
	}
	if context.OperandStack.Len() != 1 {
		t.Fatal("load consumed composite key on failure")
	}

	missing := object.Object{Kind: object.StringKind, Value: "missing"}
	context.OperandStack.Clear()
	_ = context.OperandStack.Push(missing)
	if err := registry.Execute("load", context); !errors.Is(err, ErrUndefinedName) {
		t.Fatalf("load missing scalar key = %v", err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatal("load consumed missing key on failure")
	}
}

func TestDictionaryStackAccessErrorsPropagateAcrossNestedScopes(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	key := object.Object{Kind: object.LiteralNameKind, Value: "visible-below"}
	for _, access := range []object.Access{object.ExecuteOnly, object.NoAccess} {
		t.Run(fmt.Sprintf("access-%d", access), func(t *testing.T) {
			outer, err := object.NewDictionary(2)
			if err != nil {
				t.Fatal(err)
			}
			inner, err := object.NewDictionary(2)
			if err != nil {
				t.Fatal(err)
			}
			if err := outer.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(1)}); err != nil {
				t.Fatal(err)
			}
			if err := inner.SetAccess(access); err != nil {
				t.Fatal(err)
			}
			context, err := NewExecutionContext(8, 3, 30)
			if err != nil {
				t.Fatal(err)
			}
			_ = context.DictionaryStack.Push(outer)
			_ = context.DictionaryStack.Push(inner)
			for _, operation := range []string{"load", "where", "store"} {
				t.Run(operation, func(t *testing.T) {
					context.OperandStack.Clear()
					_ = context.OperandStack.Push(key)
					if operation == "store" {
						_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(2)})
					}
					before := context.OperandStack.Len()
					if err := registry.Execute(operation, context); err == nil {
						t.Fatalf("%s skipped inaccessible top dictionary", operation)
					}
					if context.OperandStack.Len() != before {
						t.Fatalf("%s consumed operands on access failure", operation)
					}
					if got, found, err := outer.Get(key); err != nil || !found || got.Value != int64(1) {
						t.Fatalf("lower dictionary changed after %s: %#v, %v, %v", operation, got, found, err)
					}
				})
			}
		})
	}
}

func TestWhereStackOverflowPreservesKeyAndDictionaryStack(t *testing.T) {
	dictionary, err := object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	key := object.Object{Kind: object.LiteralNameKind, Value: "present"}
	if err := dictionary.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(1, 2, 20)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(dictionary); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(key); err != nil {
		t.Fatal(err)
	}
	if err := NewStandardOperatorRegistry().Execute("where", context); !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("where at operand limit = %v, want stack overflow", err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("where consumed key on stack overflow; depth=%d", context.OperandStack.Len())
	}
	if context.DictionaryStack.Len() != 1 {
		t.Fatal("where modified dictionary stack")
	}
}

func TestDictionaryCapacityBoundariesAndLiveLengths(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(8, 2, 30)
	if err != nil {
		t.Fatal(err)
	}
	_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(0)})
	if err := registry.Execute("dict", context); err != nil {
		t.Fatal(err)
	}
	dictObject, _ := context.OperandStack.Peek(0)
	dictionary, ok := dictObject.Value.(*object.Dictionary)
	if dictObject.Kind != object.DictionaryKind || !ok || dictionary.Capacity() != 0 {
		t.Fatalf("zero-capacity dict result = %#v", dictObject)
	}
	for _, operation := range []string{"length", "maxlength"} {
		context.OperandStack.Clear()
		_ = context.OperandStack.Push(dictObject)
		if err := registry.Execute(operation, context); err != nil {
			t.Fatalf("%s empty dictionary: %v", operation, err)
		}
		got, _ := context.OperandStack.Peek(0)
		if got.Kind != object.IntegerKind || got.Value != int64(0) {
			t.Fatalf("%s empty dictionary = %#v", operation, got)
		}
	}

	nonEmpty, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	key := object.Object{Kind: object.LiteralNameKind, Value: "x"}
	value := object.Object{Kind: object.IntegerKind, Value: int64(5)}
	if err := nonEmpty.Put(key, value); err != nil {
		t.Fatal(err)
	}
	dictObject = object.Object{Kind: object.DictionaryKind, Value: nonEmpty}
	context.OperandStack.Clear()
	_ = context.OperandStack.Push(dictObject)
	if err := registry.Execute("length", context); err != nil {
		t.Fatal(err)
	}
	if got, _ := context.OperandStack.Peek(0); got.Value != int64(1) {
		t.Fatalf("length after put = %#v", got)
	}
	context.OperandStack.Clear()
	_ = context.OperandStack.Push(dictObject)
	_ = context.OperandStack.Push(key)
	if err := registry.Execute("undef", context); err != nil {
		t.Fatal(err)
	}
	context.OperandStack.Clear()
	_ = context.OperandStack.Push(dictObject)
	if err := registry.Execute("length", context); err != nil {
		t.Fatal(err)
	}
	if got, _ := context.OperandStack.Peek(0); got.Value != int64(0) {
		t.Fatalf("length after undef = %#v", got)
	}
	context.OperandStack.Clear()
	_ = context.OperandStack.Push(dictObject)
	if err := registry.Execute("maxlength", context); err != nil {
		t.Fatal(err)
	}
	if got, _ := context.OperandStack.Peek(0); got.Value != int64(2) {
		t.Fatalf("maxlength changed after undef = %#v", got)
	}
}

func TestBeginPreservesDictionaryOperandWhenDictionaryStackIsFull(t *testing.T) {
	context, err := NewExecutionContext(4, 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	first, _ := object.NewDictionary(1)
	second, _ := object.NewDictionary(1)
	if err := context.DictionaryStack.Push(first); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: second}); err != nil {
		t.Fatal(err)
	}
	if err := NewStandardOperatorRegistry().Execute("begin", context); !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("begin with full dictionary stack = %v, want stack overflow", err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatal("begin consumed dictionary operand on stack overflow")
	}
	if context.DictionaryStack.Len() != 1 {
		t.Fatal("begin changed full dictionary stack")
	}
}

func TestBeginRequiresReadableDictionaryAndPreservesStacks(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, access := range []object.Access{object.ReadWrite, object.ReadOnly, object.ExecuteOnly, object.NoAccess} {
		access := access
		t.Run(fmt.Sprintf("access-%d", access), func(t *testing.T) {
			dictionary, err := object.NewDictionary(1)
			if err != nil {
				t.Fatal(err)
			}
			if err := dictionary.SetAccess(access); err != nil {
				t.Fatal(err)
			}
			context, err := NewExecutionContext(4, 2, 20)
			if err != nil {
				t.Fatal(err)
			}
			base, err := object.NewDictionary(1)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.DictionaryStack.Push(base); err != nil {
				t.Fatal(err)
			}
			dictObject := object.Object{Kind: object.DictionaryKind, Value: dictionary}
			if err := context.OperandStack.Push(dictObject); err != nil {
				t.Fatal(err)
			}
			err = registry.Execute("begin", context)
			if access == object.ReadWrite || access == object.ReadOnly {
				if err != nil {
					t.Fatalf("begin rejected readable access %d: %v", access, err)
				}
				if context.DictionaryStack.Len() != 2 {
					t.Fatalf("dictionary stack depth = %d, want 2", context.DictionaryStack.Len())
				}
				if context.OperandStack.Len() != 0 {
					t.Fatalf("begin left %d operands", context.OperandStack.Len())
				}
				current, currentErr := context.DictionaryStack.Current()
				if currentErr != nil || current != dictionary {
					t.Fatalf("current dictionary = %p, %v; want %p", current, currentErr, dictionary)
				}
				return
			}
			if err == nil {
				t.Fatalf("begin accepted unreadable access %d", access)
			}
			if context.OperandStack.Len() != 1 {
				t.Fatalf("begin consumed rejected dictionary operand; depth=%d", context.OperandStack.Len())
			}
			got, peekErr := context.OperandStack.Peek(0)
			if peekErr != nil || got.Value != dictionary {
				t.Fatalf("operand after rejected begin = %#v, %v", got, peekErr)
			}
			if context.DictionaryStack.Len() != 1 {
				t.Fatalf("begin changed dictionary stack depth to %d", context.DictionaryStack.Len())
			}
			current, currentErr := context.DictionaryStack.Current()
			if currentErr != nil || current != base {
				t.Fatalf("base dictionary after rejected begin = %p, %v", current, currentErr)
			}
		})
	}
}

func TestInterpreterRejectedBeginDoesNotLeakUnreadableScope(t *testing.T) {
	base, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	key := object.Object{Kind: object.LiteralNameKind, Value: "survives-begin"}
	expected := object.Object{Kind: object.IntegerKind, Value: int64(73)}
	if err := base.Put(key, expected); err != nil {
		t.Fatal(err)
	}
	unreadable, err := object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := unreadable.SetAccess(object.NoAccess); err != nil {
		t.Fatal(err)
	}

	context, err := NewExecutionContext(8, 3, 40)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(base); err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 12)
	if err != nil {
		t.Fatal(err)
	}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.DictionaryKind, Value: unreadable},
		{Kind: object.NameKind, Value: "begin", Executable: true},
	}}
	if err := interpreter.Execute(program); err == nil {
		t.Fatal("interpreter begin accepted noaccess dictionary")
	}
	if context.DictionaryStack.Len() != 1 {
		t.Fatalf("failed begin leaked a dictionary scope; depth=%d", context.DictionaryStack.Len())
	}
	if current, err := context.DictionaryStack.Current(); err != nil || current != base {
		t.Fatalf("current dictionary after failed begin = %p, %v; want base %p", current, err, base)
	}

	loadProgram := &object.Program{Objects: []object.Object{{Kind: object.NameKind, Value: "survives-begin", Executable: true}}}
	if err := interpreter.Execute(loadProgram); err != nil {
		t.Fatalf("outer-scope lookup after failed begin: %v", err)
	}
	got, err := context.OperandStack.Pop()
	if err != nil || got.Kind != object.IntegerKind || got.Value != int64(73) {
		t.Fatalf("outer-scope value after failed begin = %#v, %v", got, err)
	}
}

func TestStackDepthOperatorsAndFailureAtomicity(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(3, 3, 40)
	if err != nil {
		t.Fatal(err)
	}

	first, err := object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	second, err := object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(first); err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(second); err != nil {
		t.Fatal(err)
	}

	if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(10)}); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(20)}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("count", context); err != nil {
		t.Fatalf("count: %v", err)
	}
	if got, err := context.OperandStack.Peek(0); err != nil || got.Kind != object.IntegerKind || got.Value != int64(2) {
		t.Fatalf("count result = %#v, %v; want integer 2", got, err)
	}

	context.OperandStack.Clear()
	if err := registry.Execute("countdictstack", context); err != nil {
		t.Fatalf("countdictstack: %v", err)
	}
	if got, err := context.OperandStack.Peek(0); err != nil || got.Kind != object.IntegerKind || got.Value != int64(2) {
		t.Fatalf("countdictstack result = %#v, %v; want integer 2", got, err)
	}

	context.OperandStack.Clear()
	for _, value := range []int64{1, 2, 3} {
		if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: value}); err != nil {
			t.Fatal(err)
		}
	}
	for _, operator := range []string{"count", "countdictstack"} {
		if err := registry.Execute(operator, context); !errors.Is(err, ErrStackOverflow) {
			t.Fatalf("%s on full operand stack = %v, want stack overflow", operator, err)
		}
		if context.OperandStack.Len() != 3 {
			t.Fatalf("%s changed full operand stack depth to %d", operator, context.OperandStack.Len())
		}
		for index, want := range []int64{1, 2, 3} {
			got, err := context.OperandStack.At(index)
			if err != nil || got.Kind != object.IntegerKind || got.Value != want {
				t.Fatalf("%s changed operand at index %d: %#v, %v", operator, index, got, err)
			}
		}
	}
}

func TestCountExecStackAndFailureAtomicity(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(2, 2, 30)
	if err != nil {
		t.Fatal(err)
	}
	execution, err := NewExecutionStack(4)
	if err != nil {
		t.Fatal(err)
	}
	context.ExecutionStack = execution
	for _, value := range []int64{11, 22, 33} {
		if err := execution.Push(object.Object{Kind: object.IntegerKind, Value: value}); err != nil {
			t.Fatal(err)
		}
	}
	if err := execution.Push(markerObject(&executionMarker{kind: markerLoop})); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("countexecstack", context); err != nil {
		t.Fatalf("countexecstack: %v", err)
	}
	if got, err := context.OperandStack.Peek(0); err != nil || got.Kind != object.IntegerKind || got.Value != int64(3) {
		t.Fatalf("countexecstack result = %#v, %v; want integer 3", got, err)
	}

	fullContext, err := NewExecutionContext(1, 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	fullContext.ExecutionStack = execution
	if err := fullContext.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(99)}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("countexecstack", fullContext); !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("countexecstack on full operand stack = %v, want stack overflow", err)
	}
	if fullContext.OperandStack.Len() != 1 {
		t.Fatalf("countexecstack changed full operand stack depth to %d", fullContext.OperandStack.Len())
	}
	if got, err := fullContext.OperandStack.Peek(0); err != nil || got.Value != int64(99) {
		t.Fatalf("countexecstack changed existing operand = %#v, %v", got, err)
	}

	unavailableContext, err := NewExecutionContext(2, 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("countexecstack", unavailableContext); err == nil {
		t.Fatal("countexecstack succeeded without an execution stack")
	}
	if unavailableContext.OperandStack.Len() != 0 {
		t.Fatal("countexecstack without an execution stack changed operands")
	}
}

func TestExecStackAndCountExecStackShareVisibleDepth(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(4, 2, 30)
	if err != nil {
		t.Fatal(err)
	}
	execution, err := NewExecutionStack(6)
	if err != nil {
		t.Fatal(err)
	}
	context.ExecutionStack = execution
	for _, value := range []int64{1, 2, 3} {
		if err := execution.Push(object.Object{Kind: object.IntegerKind, Value: value}); err != nil {
			t.Fatal(err)
		}
	}
	for _, kind := range []executionMarkerKind{markerRepeat, markerLoop, markerStopped} {
		if err := execution.Push(markerObject(&executionMarker{kind: kind})); err != nil {
			t.Fatal(err)
		}
	}
	if err := registry.Execute("countexecstack", context); err != nil {
		t.Fatal(err)
	}
	count, err := context.OperandStack.Pop()
	if err != nil || count.Kind != object.IntegerKind || count.Value != int64(3) {
		t.Fatalf("countexecstack = %#v, %v; want visible depth 3", count, err)
	}
	array, err := object.NewArray(3)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: array}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("execstack", context); err != nil {
		t.Fatal(err)
	}
	result, err := context.OperandStack.Peek(0)
	if err != nil || result.Kind != object.ArrayKind {
		t.Fatalf("execstack result = %#v, %v", result, err)
	}
	subarray, ok := result.Value.(*object.Array)
	if !ok || subarray == nil {
		t.Fatalf("execstack payload = %T", result.Value)
	}
	if subarray.Len() != int(count.Value.(int64)) {
		t.Fatalf("execstack subarray length = %d, countexecstack = %v", subarray.Len(), count.Value)
	}
	values, err := subarray.Values()
	if err != nil {
		t.Fatal(err)
	}
	for index, expected := range []int64{1, 2, 3} {
		if values[index].Kind != object.IntegerKind || values[index].Value != expected {
			t.Fatalf("execstack value[%d] = %#v, want %d", index, values[index], expected)
		}
	}
	if execution.Len() != 6 {
		t.Fatalf("inspection changed raw execution stack depth to %d", execution.Len())
	}
}

func TestExecStackSnapshotAndFailureAtomicity(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(4, 2, 40)
	if err != nil {
		t.Fatal(err)
	}
	execution, err := NewExecutionStack(6)
	if err != nil {
		t.Fatal(err)
	}
	context.ExecutionStack = execution
	for _, value := range []int64{10, 20, 30} {
		if err := execution.Push(object.Object{Kind: object.IntegerKind, Value: value}); err != nil {
			t.Fatal(err)
		}
	}
	if err := execution.Push(markerObject(&executionMarker{kind: markerLoop})); err != nil {
		t.Fatal(err)
	}
	array, err := object.NewArray(5)
	if err != nil {
		t.Fatal(err)
	}
	arrayObject := object.Object{Kind: object.ArrayKind, Value: array}
	if err := context.OperandStack.Push(arrayObject); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("execstack", context); err != nil {
		t.Fatalf("execstack: %v", err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("execstack operand depth = %d, want 1", context.OperandStack.Len())
	}
	result, err := context.OperandStack.Peek(0)
	if err != nil {
		t.Fatal(err)
	}
	subarray, ok := result.Value.(*object.Array)
	if result.Kind != object.ArrayKind || !ok || subarray == nil {
		t.Fatalf("execstack result = %#v, want subarray", result)
	}
	if subarray == array {
		t.Fatal("execstack returned original array instead of a subarray view")
	}
	if subarray.Len() != 3 {
		t.Fatalf("execstack subarray length = %d, want 3", subarray.Len())
	}
	values, err := subarray.Values()
	if err != nil {
		t.Fatal(err)
	}
	for index, expected := range []int64{10, 20, 30} {
		if values[index].Kind != object.IntegerKind || values[index].Value != expected {
			t.Fatalf("subarray[%d] = %#v, want integer %d", index, values[index], expected)
		}
	}
	if err := array.Put(1, object.Object{Kind: object.IntegerKind, Value: int64(77)}); err != nil {
		t.Fatal(err)
	}
	if got, err := subarray.Get(1); err != nil || got.Kind != object.IntegerKind || got.Value != int64(77) {
		t.Fatalf("returned subarray does not share backing storage: %#v, %v", got, err)
	}
	if execution.Len() != 4 {
		t.Fatalf("execstack mutated execution stack depth to %d", execution.Len())
	}

	// An undersized array must not be partially modified or consumed.
	small, err := object.NewArray(2)
	if err != nil {
		t.Fatal(err)
	}
	smallContext, err := NewExecutionContext(2, 2, 20)
	if err != nil {
		t.Fatal(err)
	}
	smallContext.ExecutionStack = execution
	if err := smallContext.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: small}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("execstack", smallContext); err == nil {
		t.Fatal("execstack succeeded with an undersized array")
	}
	if got, _ := small.Get(0); got.Kind != object.NullKind {
		t.Fatalf("undersized execstack partially changed array: %#v", got)
	}
	if got, _ := smallContext.OperandStack.Peek(0); got.Value != small {
		t.Fatal("undersized execstack consumed its array operand")
	}

	readOnly, err := object.NewArray(4)
	if err != nil {
		t.Fatal(err)
	}
	if err := readOnly.SetAccess(object.ReadOnly); err != nil {
		t.Fatal(err)
	}
	readonlyContext, err := NewExecutionContext(2, 2, 20)
	if err != nil {
		t.Fatal(err)
	}
	readonlyContext.ExecutionStack = execution
	if err := readonlyContext.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: readOnly}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("execstack", readonlyContext); err == nil {
		t.Fatal("execstack succeeded with a readonly array")
	}
	if got, _ := readonlyContext.OperandStack.Peek(0); got.Value != readOnly {
		t.Fatal("readonly execstack consumed its array operand")
	}

	unavailable, err := NewExecutionContext(2, 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	if err := unavailable.OperandStack.Push(arrayObject); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("execstack", unavailable); err == nil {
		t.Fatal("execstack succeeded without an execution stack")
	}
	if got, _ := unavailable.OperandStack.Peek(0); got.Value != array {
		t.Fatal("execstack without execution stack consumed its array operand")
	}
}

func TestInterpreterExecStackCapturesRemainingProgram(t *testing.T) {
	context, err := NewExecutionContext(16, 4, 100)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 16)
	if err != nil {
		t.Fatal(err)
	}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(3)},
		{Kind: object.OperatorKind, Value: "array"},
		{Kind: object.OperatorKind, Value: "execstack"},
		{Kind: object.IntegerKind, Value: int64(42)},
		{Kind: object.IntegerKind, Value: int64(7)},
		{Kind: object.OperatorKind, Value: "add"},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if context.OperandStack.Len() != 2 {
		t.Fatalf("operand depth = %d, want 2", context.OperandStack.Len())
	}
	result, err := context.OperandStack.Peek(0)
	if err != nil || result.Kind != object.IntegerKind || result.Value != int64(49) {
		t.Fatalf("program result = %#v, %v; want 49", result, err)
	}
	snapshot, err := context.OperandStack.Peek(1)
	if err != nil || snapshot.Kind != object.ArrayKind {
		t.Fatalf("snapshot operand = %#v, %v", snapshot, err)
	}
	array, ok := snapshot.Value.(*object.Array)
	if !ok || array == nil {
		t.Fatalf("snapshot payload = %T", snapshot.Value)
	}
	values, err := array.Values()
	if err != nil {
		t.Fatal(err)
	}
	if len(values) != 3 {
		t.Fatalf("snapshot length = %d, want 3", len(values))
	}
	if values[0].Kind != object.OperatorKind || values[0].Value != "add" ||
		values[1].Kind != object.IntegerKind || values[1].Value != int64(7) ||
		values[2].Kind != object.IntegerKind || values[2].Value != int64(42) {
		t.Fatalf("snapshot values = %#v, want [add 7 42]", values)
	}
}

func TestInterpreterExecStackInsideControlScopes(t *testing.T) {
	cases := []struct {
		name         string
		program      []object.Object
		wantSnapshot []object.Object
		wantCount    int64
		wantBoolean  *bool
	}{
		{
			name: "repeat marker is hidden",
			program: []object.Object{
				{Kind: object.IntegerKind, Value: int64(1)},
				{Kind: object.ProcedureKind, Children: []object.Object{
					{Kind: object.IntegerKind, Value: int64(4)},
					{Kind: object.OperatorKind, Value: "array"},
					{Kind: object.OperatorKind, Value: "execstack"},
					{Kind: object.OperatorKind, Value: "countexecstack"},
				}},
				{Kind: object.NameKind, Value: "repeat", Executable: true},
			},
			wantSnapshot: []object.Object{{Kind: object.OperatorKind, Value: "countexecstack"}},
			wantCount:    0,
		},
		{
			name: "loop marker hidden but pending exit visible",
			program: []object.Object{
				{Kind: object.ProcedureKind, Children: []object.Object{
					{Kind: object.IntegerKind, Value: int64(4)},
					{Kind: object.OperatorKind, Value: "array"},
					{Kind: object.OperatorKind, Value: "execstack"},
					{Kind: object.OperatorKind, Value: "countexecstack"},
					{Kind: object.NameKind, Value: "exit", Executable: true},
				}},
				{Kind: object.NameKind, Value: "loop", Executable: true},
			},
			wantSnapshot: []object.Object{{Kind: object.NameKind, Value: "exit", Executable: true}, {Kind: object.OperatorKind, Value: "countexecstack"}},
			wantCount:    1,
		},
		{
			name: "stopped marker is hidden",
			program: []object.Object{
				{Kind: object.ProcedureKind, Children: []object.Object{
					{Kind: object.IntegerKind, Value: int64(4)},
					{Kind: object.OperatorKind, Value: "array"},
					{Kind: object.OperatorKind, Value: "execstack"},
					{Kind: object.OperatorKind, Value: "countexecstack"},
				}},
				{Kind: object.NameKind, Value: "stopped", Executable: true},
			},
			wantSnapshot: []object.Object{{Kind: object.OperatorKind, Value: "countexecstack"}},
			wantCount:    0,
			wantBoolean:  func() *bool { value := false; return &value }(),
		},
	}
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			context, err := NewExecutionContext(16, 4, 200)
			if err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
			if err != nil {
				t.Fatal(err)
			}
			if err := interpreter.Execute(&object.Program{Objects: test.program}); err != nil {
				t.Fatalf("Execute: %v", err)
			}
			wantDepth := 2
			if test.wantBoolean != nil {
				wantDepth = 3
			}
			if got := context.OperandStack.Len(); got != wantDepth {
				t.Fatalf("operand depth = %d, want %d", got, wantDepth)
			}
			var snapshot object.Object
			var count object.Object
			if test.wantBoolean != nil {
				boolean, err := context.OperandStack.Peek(0)
				if err != nil || boolean.Kind != object.BooleanKind || boolean.Value != *test.wantBoolean {
					t.Fatalf("stopped result = %#v, %v; want %v", boolean, err, *test.wantBoolean)
				}
				snapshot, err = context.OperandStack.Peek(2)
				if err != nil {
					t.Fatal(err)
				}
				count, err = context.OperandStack.Peek(1)
				if err != nil {
					t.Fatal(err)
				}
			} else {
				snapshot, err = context.OperandStack.Peek(1)
				if err != nil {
					t.Fatal(err)
				}
				count, err = context.OperandStack.Peek(0)
				if err != nil {
					t.Fatal(err)
				}
			}
			if count.Kind != object.IntegerKind || count.Value != test.wantCount {
				t.Fatalf("countexecstack = %#v; want %d", count, test.wantCount)
			}
			if snapshot.Kind != object.ArrayKind {
				t.Fatalf("execstack result = %#v, want array", snapshot)
			}
			array, ok := snapshot.Value.(*object.Array)
			if !ok || array == nil {
				t.Fatalf("execstack payload = %T", snapshot.Value)
			}
			values, err := array.Values()
			if err != nil {
				t.Fatal(err)
			}
			if len(values) != len(test.wantSnapshot) {
				t.Fatalf("snapshot length = %d, want %d", len(values), len(test.wantSnapshot))
			}
			for index, want := range test.wantSnapshot {
				if values[index].Kind != want.Kind || values[index].Value != want.Value {
					t.Fatalf("snapshot[%d] = %#v, want %#v", index, values[index], want)
				}
			}
			if got := interpreter.ExecutionStack.Len(); got != 0 {
				t.Fatalf("execution stack after scope completion = %d, want 0", got)
			}
		})
	}
}

func TestInterpreterExecStackInsideNestedProcedure(t *testing.T) {
	context, err := NewExecutionContext(16, 4, 200)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil {
		t.Fatal(err)
	}
	inner := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(3)},
		{Kind: object.OperatorKind, Value: "array"},
		{Kind: object.OperatorKind, Value: "execstack"},
		{Kind: object.OperatorKind, Value: "countexecstack"},
	}}
	outer := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		inner,
		{Kind: object.NameKind, Value: "exec", Executable: true},
		{Kind: object.IntegerKind, Value: int64(91)},
	}}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		outer,
		{Kind: object.NameKind, Value: "exec", Executable: true},
	}}); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if got := context.OperandStack.Len(); got != 3 {
		t.Fatalf("operand depth = %d, want 3 (snapshot, count, continuation)", got)
	}
	last, err := context.OperandStack.Peek(0)
	if err != nil || last.Kind != object.IntegerKind || last.Value != int64(91) {
		t.Fatalf("outer continuation = %#v, %v; want 91", last, err)
	}
	snapshot, err := context.OperandStack.Peek(2)
	if err != nil || snapshot.Kind != object.ArrayKind {
		t.Fatalf("snapshot = %#v, %v", snapshot, err)
	}
	array, ok := snapshot.Value.(*object.Array)
	if !ok || array == nil {
		t.Fatalf("snapshot payload = %T", snapshot.Value)
	}
	values, err := array.Values()
	if err != nil {
		t.Fatal(err)
	}
	if len(values) != 2 || values[0].Kind != object.IntegerKind || values[0].Value != int64(91) || values[1].Kind != object.OperatorKind || values[1].Value != "countexecstack" {
		t.Fatalf("nested procedure snapshot = %#v, want [91 countexecstack]", values)
	}
	count, err := context.OperandStack.Peek(1)
	if err != nil || count.Kind != object.IntegerKind || count.Value != int64(1) {
		t.Fatalf("nested countexecstack = %#v, %v; want 1", count, err)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after nested procedure = %d, want 0", got)
	}
}

func TestInterpreterNestedRepeatExitPreservesOuterLoop(t *testing.T) {
	context, err := NewExecutionContext(16, 4, 300)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil {
		t.Fatal(err)
	}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.IntegerKind, Value: int64(1)},
			{Kind: object.ProcedureKind, Children: []object.Object{
				{Kind: object.NameKind, Value: "exit", Executable: true},
			}},
			{Kind: object.NameKind, Value: "repeat", Executable: true},
			{Kind: object.IntegerKind, Value: int64(99)},
			{Kind: object.NameKind, Value: "exit", Executable: true},
		}},
		{Kind: object.NameKind, Value: "loop", Executable: true},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand depth = %d, want 1", got)
	}
	value, err := context.OperandStack.Peek(0)
	if err != nil || value.Kind != object.IntegerKind || value.Value != int64(99) {
		t.Fatalf("nested repeat/loop result = %#v, %v; want 99", value, err)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack = %d, want 0", got)
	}
}

func TestInterpreterStopTargetsNearestNestedStoppedScope(t *testing.T) {
	context, err := NewExecutionContext(16, 4, 300)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil {
		t.Fatal(err)
	}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ProcedureKind, Children: []object.Object{
				{Kind: object.NameKind, Value: "stop", Executable: true},
				{Kind: object.IntegerKind, Value: int64(500)}, // discarded by the inner stop
			}},
			{Kind: object.NameKind, Value: "stopped", Executable: true},
			{Kind: object.IntegerKind, Value: int64(17)},
		}},
		{Kind: object.NameKind, Value: "stopped", Executable: true},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if got := context.OperandStack.Len(); got != 3 {
		t.Fatalf("operand depth = %d, want 3", got)
	}
	top, err := context.OperandStack.Peek(0)
	if err != nil || top.Kind != object.BooleanKind || top.Value != false {
		t.Fatalf("outer stopped result = %#v, %v; want false", top, err)
	}
	middle, err := context.OperandStack.Peek(1)
	if err != nil || middle.Kind != object.IntegerKind || middle.Value != int64(17) {
		t.Fatalf("outer continuation = %#v, %v; want 17", middle, err)
	}
	inner, err := context.OperandStack.Peek(2)
	if err != nil || inner.Kind != object.BooleanKind || inner.Value != true {
		t.Fatalf("inner stopped result = %#v, %v; want true", inner, err)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack = %d, want 0", got)
	}
}

func TestInterpreterErrorClearsExecutionReferencesAndCanBeReused(t *testing.T) {
	context, err := NewExecutionContext(16, 4, 300)
	if err != nil {
		t.Fatal(err)
	}
	previous, err := NewExecutionStack(2)
	if err != nil {
		t.Fatal(err)
	}
	if err := previous.Push(object.Object{Kind: object.IntegerKind, Value: int64(700)}); err != nil {
		t.Fatal(err)
	}
	context.ExecutionStack = previous
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil {
		t.Fatal(err)
	}

	failing := &object.Program{Objects: []object.Object{
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.NameKind, Value: "missing_increment_268_name", Executable: true},
			{Kind: object.IntegerKind, Value: int64(808)},
		}},
		{Kind: object.NameKind, Value: "loop", Executable: true},
	}}
	if err := interpreter.Execute(failing); err == nil {
		t.Fatal("Execute succeeded, want undefined-name error")
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after error = %d, want 0", got)
	}
	if context.ExecutionStack != previous {
		t.Fatal("context execution stack was not restored after error")
	}
	if got := context.ExecutionStack.Len(); got != 1 {
		t.Fatalf("previous execution stack depth = %d, want 1", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if value.Kind != object.InvalidKind || value.Value != nil || value.Executable || value.Children != nil {
			t.Fatalf("execution backing slot %d retained reference: %#v", index, value)
		}
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(123)},
	}}); err != nil {
		t.Fatalf("reuse Execute: %v", err)
	}
	result, err := context.OperandStack.Peek(0)
	if err != nil || result.Kind != object.IntegerKind || result.Value != int64(123) {
		t.Fatalf("reused interpreter result = %#v, %v; want 123", result, err)
	}
	if context.ExecutionStack != previous {
		t.Fatal("context execution stack was not restored after reuse")
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after reuse = %d, want 0", got)
	}
}

func TestInterpreterExecutionBudgetExhaustionClearsNestedControlMarkers(t *testing.T) {
	context, err := NewExecutionContext(16, 4, 1)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 16)
	if err != nil {
		t.Fatal(err)
	}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ProcedureKind, Children: []object.Object{}},
			{Kind: object.NameKind, Value: "stopped", Executable: true},
		}},
		{Kind: object.NameKind, Value: "loop", Executable: true},
	}}
	if err := interpreter.Execute(program); !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("Execute error = %v, want ErrExecutionLimit", err)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after budget exhaustion = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if value.Kind != object.InvalidKind || value.Value != nil || value.Executable || value.Children != nil {
			t.Fatalf("execution backing slot %d retained marker/object: %#v", index, value)
		}
	}
	if got := context.DictionaryStack.Len(); got != 2 {
		t.Fatalf("dictionary stack depth = %d, want initial 2", got)
	}
}

func TestInterpreterLoopCapacityFailurePreservesProcedureOperand(t *testing.T) {
	context, err := NewExecutionContext(16, 4, 100)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 2)
	if err != nil {
		t.Fatal(err)
	}
	procedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.IntegerKind, Value: int64(2)},
	}}
	program := &object.Program{Objects: []object.Object{
		procedure,
		{Kind: object.NameKind, Value: "loop", Executable: true},
	}}
	if err := interpreter.Execute(program); !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("Execute error = %v, want ErrStackOverflow", err)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand depth = %d, want preserved procedure", got)
	}
	got, err := context.OperandStack.Peek(0)
	if err != nil || got.Kind != object.ProcedureKind || len(got.Children) != 2 {
		t.Fatalf("procedure operand after capacity failure = %#v, %v", got, err)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after capacity failure = %d, want 0", got)
	}
	if got := context.DictionaryStack.Len(); got != 2 {
		t.Fatalf("dictionary stack depth = %d, want initial 2", got)
	}
}

func TestInterpreterExitCrossesStoppedScopeAndTerminatesNearestLoop(t *testing.T) {
	context, err := NewExecutionContext(16, 4, 200)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil {
		t.Fatal(err)
	}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ProcedureKind, Children: []object.Object{
				{Kind: object.NameKind, Value: "exit", Executable: true},
				{Kind: object.IntegerKind, Value: int64(900)},
			}},
			{Kind: object.NameKind, Value: "stopped", Executable: true},
			{Kind: object.IntegerKind, Value: int64(901)},
		}},
		{Kind: object.NameKind, Value: "loop", Executable: true},
		{Kind: object.IntegerKind, Value: int64(77)},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand depth = %d, want 1", got)
	}
	value, err := context.OperandStack.Peek(0)
	if err != nil || value.Kind != object.IntegerKind || value.Value != int64(77) {
		t.Fatalf("operand after exit crossing stopped = %#v, %v; want 77 only", value, err)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack = %d, want 0", got)
	}
}

func TestInterpreterStopInsideLoopPreservesLoopContinuation(t *testing.T) {
	context, err := NewExecutionContext(16, 4, 300)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil {
		t.Fatal(err)
	}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ProcedureKind, Children: []object.Object{
				{Kind: object.NameKind, Value: "stop", Executable: true},
				{Kind: object.IntegerKind, Value: int64(902)},
			}},
			{Kind: object.NameKind, Value: "stopped", Executable: true},
			{Kind: object.IntegerKind, Value: int64(18)},
			{Kind: object.NameKind, Value: "exit", Executable: true},
		}},
		{Kind: object.NameKind, Value: "loop", Executable: true},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if got := context.OperandStack.Len(); got != 2 {
		t.Fatalf("operand depth = %d, want 2", got)
	}
	top, err := context.OperandStack.Peek(0)
	if err != nil || top.Kind != object.IntegerKind || top.Value != int64(18) {
		t.Fatalf("loop continuation = %#v, %v; want 18", top, err)
	}
	next, err := context.OperandStack.Peek(1)
	if err != nil || next.Kind != object.BooleanKind || next.Value != true {
		t.Fatalf("stopped result = %#v, %v; want true", next, err)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack = %d, want 0", got)
	}
}

func TestInterpreterRepeatedErrorsDoNotRetainExecutionMarkers(t *testing.T) {
	context, err := NewExecutionContext(16, 4, 300)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil {
		t.Fatal(err)
	}
	for attempt := 0; attempt < 2; attempt++ {
		program := &object.Program{Objects: []object.Object{
			{Kind: object.ProcedureKind, Children: []object.Object{
				{Kind: object.NameKind, Value: "missing_increment_270_name", Executable: true},
				{Kind: object.IntegerKind, Value: int64(903)},
			}},
			{Kind: object.NameKind, Value: "loop", Executable: true},
		}}
		if err := interpreter.Execute(program); !errors.Is(err, ErrUndefinedName) {
			t.Fatalf("attempt %d error = %v, want ErrUndefinedName", attempt+1, err)
		}
		if got := interpreter.ExecutionStack.Len(); got != 0 {
			t.Fatalf("attempt %d execution stack = %d, want 0", attempt+1, got)
		}
		for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
			if value.Kind != object.InvalidKind || value.Value != nil || value.Executable || value.Children != nil {
				t.Fatalf("attempt %d backing slot %d retained object: %#v", attempt+1, index, value)
			}
		}
	}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(904)},
	}}); err != nil {
		t.Fatalf("Execute after repeated errors: %v", err)
	}
	value, err := context.OperandStack.Peek(0)
	if err != nil || value.Kind != object.IntegerKind || value.Value != int64(904) {
		t.Fatalf("result after repeated errors = %#v, %v; want 904", value, err)
	}
}

func TestInterpreterExitInsideStoppedTargetsNearestRepeat(t *testing.T) {
	context, err := NewExecutionContext(24, 4, 300)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.IntegerKind, Value: int64(1)},
			{Kind: object.ProcedureKind, Children: []object.Object{
				{Kind: object.ProcedureKind, Children: []object.Object{
					{Kind: object.NameKind, Value: "exit", Executable: true},
					{Kind: object.IntegerKind, Value: int64(905)},
				}},
				{Kind: object.NameKind, Value: "stopped", Executable: true},
				{Kind: object.IntegerKind, Value: int64(906)},
			}},
			{Kind: object.NameKind, Value: "repeat", Executable: true},
			{Kind: object.IntegerKind, Value: int64(907)},
			{Kind: object.NameKind, Value: "exit", Executable: true},
		}},
		{Kind: object.NameKind, Value: "loop", Executable: true},
		{Kind: object.IntegerKind, Value: int64(908)},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if got := context.OperandStack.Len(); got != 2 {
		t.Fatalf("operand depth = %d, want 2", got)
	}
	top, err := context.OperandStack.Peek(0)
	if err != nil || top.Kind != object.IntegerKind || top.Value != int64(908) {
		t.Fatalf("post-loop value = %#v, %v; want 908", top, err)
	}
	next, err := context.OperandStack.Peek(1)
	if err != nil || next.Kind != object.IntegerKind || next.Value != int64(907) {
		t.Fatalf("post-repeat value = %#v, %v; want 907", next, err)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack = %d, want 0", got)
	}
}

func TestInterpreterStopInsideStoppedWithinRepeatPreservesRepeat(t *testing.T) {
	context, err := NewExecutionContext(24, 4, 300)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(2)},
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.ProcedureKind, Children: []object.Object{
				{Kind: object.NameKind, Value: "stop", Executable: true},
			}},
			{Kind: object.NameKind, Value: "stopped", Executable: true},
			{Kind: object.IntegerKind, Value: int64(42)},
		}},
		{Kind: object.NameKind, Value: "repeat", Executable: true},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if got := context.OperandStack.Len(); got != 4 {
		t.Fatalf("operand depth = %d, want 4", got)
	}
	want := []object.Object{
		{Kind: object.IntegerKind, Value: int64(42)},
		{Kind: object.BooleanKind, Value: true},
		{Kind: object.IntegerKind, Value: int64(42)},
		{Kind: object.BooleanKind, Value: true},
	}
	for index, expected := range want {
		actual, err := context.OperandStack.Peek(index)
		if err != nil || actual.Kind != expected.Kind || actual.Value != expected.Value {
			t.Fatalf("operand[%d] = %#v, %v; want %#v", index, actual, err, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack = %d, want 0", got)
	}
}

func TestInterpreterInitialSchedulingFailureClearsPartialExecutionStack(t *testing.T) {
	context, err := NewExecutionContext(16, 4, 100)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 1)
	if err != nil {
		t.Fatal(err)
	}
	previous, err := NewExecutionStack(2)
	if err != nil {
		t.Fatal(err)
	}
	context.ExecutionStack = previous
	program := &object.Program{Objects: []object.Object{
		{Kind: object.ProcedureKind, Children: []object.Object{{Kind: object.IntegerKind, Value: int64(909)}}},
		{Kind: object.ProcedureKind, Children: []object.Object{{Kind: object.IntegerKind, Value: int64(910)}}},
	}}
	if err := interpreter.Execute(program); !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("Execute error = %v, want ErrStackOverflow", err)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if value.Kind != object.InvalidKind || value.Value != nil || value.Executable || value.Children != nil {
			t.Fatalf("backing slot %d retained object: %#v", index, value)
		}
	}
	if context.ExecutionStack != previous {
		t.Fatal("context execution stack pointer was not restored after initial scheduling failure")
	}
	if got := context.OperandStack.Len(); got != 0 {
		t.Fatalf("operand depth = %d, want 0", got)
	}
}

func TestInterpreterExitAndStopOutsideControlScopePreserveOperands(t *testing.T) {
	tests := []struct {
		name    string
		program *object.Program
		want    []object.Object
	}{
		{
			name: "exit outside loop",
			program: &object.Program{Objects: []object.Object{
				{Kind: object.NameKind, Value: "exit", Executable: true},
				{Kind: object.IntegerKind, Value: int64(911)},
			}},
			want: nil,
		},
		{
			name: "stop outside stopped",
			program: &object.Program{Objects: []object.Object{
				{Kind: object.IntegerKind, Value: int64(912)},
				{Kind: object.NameKind, Value: "stop", Executable: true},
			}},
			want: []object.Object{{Kind: object.IntegerKind, Value: int64(912)}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			context, err := NewExecutionContext(8, 4, 100)
			if err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 8)
			if err != nil {
				t.Fatal(err)
			}
			if err := interpreter.Execute(tt.program); err == nil {
				t.Fatal("Execute succeeded outside the required control scope")
			}
			if got := context.OperandStack.Len(); got != len(tt.want) {
				t.Fatalf("operand depth = %d, want %d", got, len(tt.want))
			}
			for index, expected := range tt.want {
				actual, err := context.OperandStack.Peek(index)
				if err != nil || actual.Kind != expected.Kind || actual.Value != expected.Value {
					t.Fatalf("operand[%d] = %#v, %v; want %#v", index, actual, err, expected)
				}
			}
			if got := interpreter.ExecutionStack.Len(); got != 0 {
				t.Fatalf("execution stack after scope error = %d, want 0", got)
			}
			if context.ExecutionStack != nil {
				t.Fatal("context execution stack pointer was not restored after scope error")
			}
		})
	}
}

func TestStopOutsideStoppedScopeTakesPrecedenceOverOperandOverflow(t *testing.T) {
	context, err := NewExecutionContext(1, 2, 10)
	if err != nil {
		t.Fatal(err)
	}
	execution, err := NewExecutionStack(2)
	if err != nil {
		t.Fatal(err)
	}
	context.ExecutionStack = execution
	sentinel := object.Object{Kind: object.IntegerKind, Value: int64(913)}
	if err := context.OperandStack.Push(sentinel); err != nil {
		t.Fatal(err)
	}

	err = NewStandardOperatorRegistry().Execute("stop", context)
	if err == nil || err.Error() != "vm: stop is not inside stopped" {
		t.Fatalf("stop without stopped scope error = %v, want scope error", err)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand depth after invalid stop = %d, want 1", got)
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != sentinel.Kind || got.Value != sentinel.Value {
		t.Fatalf("operand after invalid stop = %#v, %v; want sentinel %#v", got, peekErr, sentinel)
	}
	if got := execution.Len(); got != 0 {
		t.Fatalf("execution stack after invalid stop = %d, want 0", got)
	}
}

func TestExecutionStackRemoveNearestMarkerClearsOnlyInnerScope(t *testing.T) {
	stack, err := NewExecutionStack(12)
	if err != nil {
		t.Fatal(err)
	}
	outerProcedure := object.Object{
		Kind:     object.ProcedureKind,
		Identity: &object.Identity{},
		Children: []object.Object{{Kind: object.StringKind, Value: "outer scope remains"}},
	}
	innerProcedure := object.Object{
		Kind:     object.ProcedureKind,
		Identity: &object.Identity{},
		Children: []object.Object{{Kind: object.StringKind, Value: "inner scope discarded"}},
	}
	discardedWork := object.Object{
		Kind:     object.ProcedureKind,
		Identity: &object.Identity{},
		Children: []object.Object{{Kind: object.StringKind, Value: "pending work discarded"}},
	}
	outer := &executionMarker{kind: markerLoop, procedure: outerProcedure}
	inner := &executionMarker{kind: markerStopped, procedure: innerProcedure}
	other := &executionMarker{kind: markerRepeat, procedure: innerProcedure, remaining: 1}
	values := []object.Object{
		markerObject(outer),
		{Kind: object.IntegerKind, Value: int64(1)},
		markerObject(inner),
		{Kind: object.IntegerKind, Value: int64(2)},
		markerObject(other),
		{Kind: object.IntegerKind, Value: int64(3)},
		discardedWork,
	}
	for _, value := range values {
		if err := stack.Push(value); err != nil {
			t.Fatal(err)
		}
	}

	kind, removed := stack.removeNearestMarker(markerLoop, markerStopped)
	if !removed || kind != markerStopped {
		t.Fatalf("removed marker = %d, %v; want stopped marker", kind, removed)
	}
	if got := stack.Len(); got != 2 {
		t.Fatalf("stack depth after inner-scope removal = %d, want 2", got)
	}
	if got := stack.values[0]; got.Kind != object.InvalidKind || got.Value != outer {
		t.Fatalf("remaining outer marker = %#v", got)
	} else if gotMarker, ok := got.Value.(*executionMarker); !ok || gotMarker.procedure.Identity != outerProcedure.Identity || len(gotMarker.procedure.Children) != 1 || gotMarker.procedure.Children[0].Value != "outer scope remains" {
		t.Fatalf("outer marker payload was not preserved: %#v", got)
	}
	if got := stack.values[1]; got.Kind != object.IntegerKind || got.Value != int64(1) {
		t.Fatalf("remaining outer-scope operand = %#v; want 1", got)
	}
	for index, value := range stack.values[len(stack.values):cap(stack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("backing slot %d retained discarded marker/work references: %#v", index+len(stack.values), value)
		}
	}

	// Removing the outer scope afterwards must clear that marker as well.
	if !stack.removeThroughMarker(markerLoop) {
		t.Fatal("removeThroughMarker did not remove the remaining outer loop scope")
	}
	if got := stack.Len(); got != 0 {
		t.Fatalf("stack depth after outer-scope removal = %d, want 0", got)
	}
	for index, value := range stack.values[:cap(stack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("backing slot %d retained outer marker after successive removal: %#v", index, value)
		}
	}
}

func TestExecutionStackRemoveThroughMarkerSelectsNearestSameKind(t *testing.T) {
	stack, err := NewExecutionStack(8)
	if err != nil {
		t.Fatal(err)
	}
	outerProcedure := object.Object{
		Kind:     object.ProcedureKind,
		Identity: &object.Identity{},
		Children: []object.Object{{Kind: object.StringKind, Value: "outer loop"}},
	}
	innerProcedure := object.Object{
		Kind:     object.ProcedureKind,
		Identity: &object.Identity{},
		Children: []object.Object{{Kind: object.StringKind, Value: "inner loop"}},
	}
	outer := &executionMarker{kind: markerLoop, procedure: outerProcedure}
	inner := &executionMarker{kind: markerLoop, procedure: innerProcedure}
	values := []object.Object{
		markerObject(outer),
		{Kind: object.IntegerKind, Value: int64(10)},
		markerObject(inner),
		{Kind: object.IntegerKind, Value: int64(20)},
		{Kind: object.ProcedureKind, Identity: &object.Identity{}, Children: []object.Object{{Kind: object.StringKind, Value: "discarded pending work"}}},
	}
	for _, value := range values {
		if err := stack.Push(value); err != nil {
			t.Fatal(err)
		}
	}

	if !stack.removeThroughMarker(markerLoop) {
		t.Fatal("removeThroughMarker did not remove a matching loop marker")
	}
	if got := stack.Len(); got != 2 {
		t.Fatalf("stack depth after nearest loop removal = %d, want 2", got)
	}
	if got := stack.values[0].Value; got != outer {
		t.Fatalf("remaining marker = %#v, want outer marker %#v", got, outer)
	}
	if got := stack.values[1]; got.Kind != object.IntegerKind || got.Value != int64(10) {
		t.Fatalf("remaining outer-scope operand = %#v, want integer 10", got)
	}
	if got := stack.values[0].Value.(*executionMarker).procedure; got.Identity != outerProcedure.Identity || len(got.Children) != 1 || got.Children[0].Value != "outer loop" {
		t.Fatalf("outer marker procedure was changed: %#v", got)
	}
	for index, value := range stack.values[2:cap(stack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("discarded backing slot %d retained a reference: %#v", index+2, value)
		}
	}
	if got, err := stack.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(10) {
		t.Fatalf("outer operand after cleanup = %#v, %v; want integer 10", got, err)
	}
	if got, err := stack.Pop(); err != nil || got.Value != outer {
		t.Fatalf("outer marker after cleanup = %#v, %v", got, err)
	}
	for index, value := range stack.values[:cap(stack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("backing slot %d retained a reference after draining outer scope: %#v", index, value)
		}
	}
}

func TestExecutionStackRemoveNearestMarkerPrefersNearestCandidateKind(t *testing.T) {
	stack, err := NewExecutionStack(10)
	if err != nil {
		t.Fatal(err)
	}
	outerProcedure := object.Object{
		Kind:     object.ProcedureKind,
		Identity: &object.Identity{},
		Children: []object.Object{{Kind: object.StringKind, Value: "outer loop"}},
	}
	outer := &executionMarker{kind: markerLoop, procedure: outerProcedure}
	unknown := &executionMarker{kind: executionMarkerKind(99), procedure: object.Object{Kind: object.ProcedureKind}}
	inner := &executionMarker{
		kind:      markerRepeat,
		procedure: object.Object{Kind: object.ProcedureKind, Identity: &object.Identity{}},
		remaining: 2,
	}
	values := []object.Object{
		markerObject(outer),
		{Kind: object.IntegerKind, Value: int64(30)},
		markerObject(unknown),
		markerObject(nil),
		markerObject(inner),
		{Kind: object.IntegerKind, Value: int64(40)},
		{Kind: object.ProcedureKind, Identity: &object.Identity{}, Children: []object.Object{{Kind: object.StringKind, Value: "discarded work"}}},
	}
	for _, value := range values {
		if err := stack.Push(value); err != nil {
			t.Fatal(err)
		}
	}

	kind, removed := stack.removeNearestMarker(markerLoop, markerRepeat)
	if !removed || kind != markerRepeat {
		t.Fatalf("removed marker = %d, %v; want nearest repeat marker", kind, removed)
	}
	if got := stack.Len(); got != 4 {
		t.Fatalf("stack depth after candidate selection = %d, want 4", got)
	}
	if got := stack.values[0].Value; got != outer {
		t.Fatalf("remaining marker = %#v, want outer loop marker %#v", got, outer)
	}
	if got := stack.values[1]; got.Kind != object.IntegerKind || got.Value != int64(30) {
		t.Fatalf("remaining outer-scope operand = %#v, want integer 30", got)
	}
	if got := stack.values[2].Value; got != unknown {
		t.Fatalf("intervening unknown marker = %#v, want preserved marker %#v", got, unknown)
	}
	if got, ok := stack.values[3].Value.(*executionMarker); !ok || got != nil {
		t.Fatalf("intervening typed-nil marker = %#v (type assertion %v), want preserved typed nil marker", stack.values[3].Value, ok)
	}
	if got := stack.values[0].Value.(*executionMarker).procedure; got.Identity != outerProcedure.Identity || len(got.Children) != 1 || got.Children[0].Value != "outer loop" {
		t.Fatalf("outer marker procedure was changed: %#v", got)
	}
	for index, value := range stack.values[4:cap(stack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("discarded backing slot %d retained marker/work reference: %#v", index+4, value)
		}
	}
	if !stack.removeThroughMarker(markerLoop) {
		t.Fatal("outer loop marker was not removable after inner repeat cleanup")
	}
	if got := stack.Len(); got != 0 {
		t.Fatalf("stack depth after outer cleanup = %d, want 0", got)
	}
	for index, value := range stack.values[:cap(stack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("backing slot %d retained a reference after cleanup: %#v", index, value)
		}
	}
}

func TestExecutionStackRemoveNearestMarkerMissingScopeIsNonMutating(t *testing.T) {
	stack, err := NewExecutionStack(4)
	if err != nil {
		t.Fatal(err)
	}
	value := object.Object{
		Kind:     object.ProcedureKind,
		Identity: &object.Identity{},
		Children: []object.Object{{Kind: object.StringKind, Value: "must remain untouched"}},
	}
	if err := stack.Push(value); err != nil {
		t.Fatal(err)
	}
	if err := stack.Push(object.Object{Kind: object.IntegerKind, Value: int64(4)}); err != nil {
		t.Fatal(err)
	}
	before := append([]object.Object(nil), stack.values[:cap(stack.values)]...)
	if _, removed := stack.removeNearestMarker(markerLoop, markerRepeat); removed {
		t.Fatal("removed a missing control marker")
	}
	if got := stack.Len(); got != 2 {
		t.Fatalf("stack depth after missing marker lookup = %d, want 2", got)
	}
	if !reflect.DeepEqual(stack.values[:cap(stack.values)], before) {
		t.Fatalf("stack backing storage changed after missing marker lookup: got %#v, want %#v", stack.values[:cap(stack.values)], before)
	}
}

func TestExecutionStackHasMarkerMatchesExactKindWithoutMutation(t *testing.T) {
	procedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
	}}
	repeat := &executionMarker{kind: markerRepeat, procedure: procedure, remaining: 2}
	loop := &executionMarker{kind: markerLoop, procedure: procedure}
	stopped := &executionMarker{kind: markerStopped, procedure: procedure}
	unknown := &executionMarker{kind: executionMarkerKind(99), procedure: procedure}
	misTagged := &executionMarker{kind: markerStopped, procedure: procedure}

	stack, err := NewExecutionStack(10)
	if err != nil {
		t.Fatal(err)
	}
	values := []object.Object{
		markerObject(repeat),
		{Kind: object.IntegerKind, Value: int64(10)},
		markerObject(loop),
		markerObject(nil),
		{Kind: object.IntegerKind, Value: int64(20)},
		markerObject(stopped),
		markerObject(unknown),
		{Kind: object.IntegerKind, Value: misTagged},
		{Kind: object.InvalidKind, Value: "not an execution marker"},
	}
	for _, value := range values {
		if err := stack.Push(value); err != nil {
			t.Fatal(err)
		}
	}
	before := append([]object.Object(nil), stack.values[:cap(stack.values)]...)

	for _, tc := range []struct {
		kind executionMarkerKind
		want bool
	}{
		{kind: markerRepeat, want: true},
		{kind: markerLoop, want: true},
		{kind: markerStopped, want: true},
		{kind: executionMarkerKind(99), want: true},
		{kind: executionMarkerKind(100), want: false},
	} {
		if got := stack.hasMarker(tc.kind); got != tc.want {
			t.Errorf("hasMarker(%d) = %v, want %v", tc.kind, got, tc.want)
		}
	}
	if got := stack.Len(); got != len(values) {
		t.Fatalf("stack depth after marker discovery = %d, want %d", got, len(values))
	}
	if !reflect.DeepEqual(stack.values[:cap(stack.values)], before) {
		t.Fatalf("marker discovery mutated execution backing storage: got %#v, want %#v", stack.values[:cap(stack.values)], before)
	}

	// Malformed marker-like values alone must not make any supported scope
	// appear active.
	malformedOnly, err := NewExecutionStack(4)
	if err != nil {
		t.Fatal(err)
	}
	for _, value := range []object.Object{
		markerObject(nil),
		markerObject(unknown),
		{Kind: object.IntegerKind, Value: misTagged},
		{Kind: object.InvalidKind, Value: "not an execution marker"},
	} {
		if err := malformedOnly.Push(value); err != nil {
			t.Fatal(err)
		}
	}
	for _, kind := range []executionMarkerKind{markerRepeat, markerLoop, markerStopped} {
		if malformedOnly.hasMarker(kind) {
			t.Errorf("malformed-only stack reported active marker kind %d", kind)
		}
	}
}

func TestExecutionStackNilMarkerPayloadIsIgnoredSafely(t *testing.T) {
	stack, err := NewExecutionStack(4)
	if err != nil {
		t.Fatal(err)
	}
	if err := stack.Push(markerObject(nil)); err != nil {
		t.Fatal(err)
	}
	if stack.hasMarker(markerStopped) {
		t.Fatal("nil marker payload was treated as an active stopped scope")
	}
	if _, removed := stack.removeNearestMarker(markerLoop, markerRepeat, markerStopped); removed {
		t.Fatal("nil marker payload was removed as a valid control marker")
	}
	if got := stack.Len(); got != 1 {
		t.Fatalf("stack depth after nil-marker lookup = %d, want 1", got)
	}
	if err := stack.pushProcedureScope(nil); err == nil || err.Error() != "vm: nil execution marker" {
		t.Fatalf("pushProcedureScope(nil) error = %v, want nil-marker error", err)
	}
}

func TestInterpreterRejectsNilExecutionMarkerAndRestoresContext(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 100)
	if err != nil {
		t.Fatal(err)
	}
	previous, err := NewExecutionStack(2)
	if err != nil {
		t.Fatal(err)
	}
	context.ExecutionStack = previous
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 4)
	if err != nil {
		t.Fatal(err)
	}
	backing := interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)]
	program := &object.Program{Objects: []object.Object{markerObject(nil)}}
	if err := interpreter.Execute(program); err == nil || err.Error() != "vm: nil execution marker" {
		t.Fatalf("Execute error = %v, want nil execution marker", err)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack depth after malformed marker = %d, want 0", got)
	}
	for index, value := range backing {
		if value.Kind != object.InvalidKind || value.Value != nil || value.Children != nil || value.Executable {
			t.Fatalf("execution backing slot %d retained malformed marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != previous {
		t.Fatal("context execution stack pointer was not restored after malformed marker")
	}
}

func TestExecutionMarkerValidationRejectsMalformedMetadata(t *testing.T) {
	tests := []struct {
		name   string
		marker *executionMarker
		want   string
	}{
		{
			name:   "unknown kind",
			marker: &executionMarker{kind: executionMarkerKind(99), procedure: object.Object{Kind: object.ProcedureKind}},
			want:   "vm: unknown execution marker 99",
		},
		{
			name:   "invalid procedure kind",
			marker: &executionMarker{kind: markerLoop, procedure: object.Object{Kind: object.IntegerKind}},
			want:   "vm: execution marker procedure has kind integer, want procedure",
		},
		{
			name:   "zero repeat count",
			marker: &executionMarker{kind: markerRepeat, procedure: object.Object{Kind: object.ProcedureKind}, remaining: 0},
			want:   "vm: repeat marker has invalid remaining count 0",
		},
		{
			name:   "negative repeat count",
			marker: &executionMarker{kind: markerRepeat, procedure: object.Object{Kind: object.ProcedureKind}, remaining: -1},
			want:   "vm: repeat marker has invalid remaining count -1",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := validateExecutionMarker(tt.marker); err == nil || err.Error() != tt.want {
				t.Fatalf("validateExecutionMarker error = %v, want %q", err, tt.want)
			}
			stack, err := NewExecutionStack(4)
			if err != nil {
				t.Fatal(err)
			}
			if err := stack.pushProcedureScope(tt.marker); err == nil || err.Error() != tt.want {
				t.Fatalf("pushProcedureScope error = %v, want %q", err, tt.want)
			}
			if got := stack.Len(); got != 0 {
				t.Fatalf("stack depth after rejected marker = %d, want 0", got)
			}
		})
	}
}

func TestInterpreterRejectsUnknownExecutionMarkerAndCleansUp(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 100)
	if err != nil {
		t.Fatal(err)
	}
	previous, err := NewExecutionStack(2)
	if err != nil {
		t.Fatal(err)
	}
	context.ExecutionStack = previous
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 4)
	if err != nil {
		t.Fatal(err)
	}
	backing := interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)]
	program := &object.Program{Objects: []object.Object{
		markerObject(&executionMarker{kind: executionMarkerKind(99), procedure: object.Object{Kind: object.ProcedureKind}}),
	}}
	if err := interpreter.Execute(program); err == nil || err.Error() != "vm: unknown execution marker 99" {
		t.Fatalf("Execute error = %v, want unknown-marker error", err)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack depth after malformed marker = %d, want 0", got)
	}
	for index, value := range backing {
		if value.Kind != object.InvalidKind || value.Value != nil || value.Children != nil || value.Executable {
			t.Fatalf("execution backing slot %d retained malformed marker: %#v", index, value)
		}
	}
	if context.ExecutionStack != previous {
		t.Fatal("context execution stack pointer was not restored after malformed marker")
	}
}

func TestRepeatAndStoppedSchedulingOverflowPreservesOperands(t *testing.T) {
	tests := []struct {
		name     string
		operator string
		operands []object.Object
	}{
		{
			name:     "repeat",
			operator: "repeat",
			operands: []object.Object{
				{Kind: object.IntegerKind, Value: int64(1)},
				{Kind: object.ProcedureKind, Children: []object.Object{
					{Kind: object.IntegerKind, Value: int64(21)},
					{Kind: object.IntegerKind, Value: int64(22)},
				}},
			},
		},
		{
			name:     "stopped",
			operator: "stopped",
			operands: []object.Object{
				{Kind: object.ProcedureKind, Children: []object.Object{
					{Kind: object.IntegerKind, Value: int64(23)},
					{Kind: object.IntegerKind, Value: int64(24)},
				}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			context, err := NewExecutionContext(8, 2, 20)
			if err != nil {
				t.Fatal(err)
			}
			// A two-object procedure needs three execution slots including
			// its marker; this stack is deliberately one slot too small.
			execution, err := NewExecutionStack(2)
			if err != nil {
				t.Fatal(err)
			}
			context.ExecutionStack = execution
			for _, operand := range tt.operands {
				if err := context.OperandStack.Push(operand); err != nil {
					t.Fatal(err)
				}
			}

			err = NewStandardOperatorRegistry().Execute(tt.operator, context)
			if !errors.Is(err, ErrStackOverflow) {
				t.Fatalf("%s error = %v, want ErrStackOverflow", tt.operator, err)
			}
			if got := context.OperandStack.Len(); got != len(tt.operands) {
				t.Fatalf("operand depth after %s scheduling failure = %d, want %d", tt.operator, got, len(tt.operands))
			}
			for index, want := range tt.operands {
				got, peekErr := context.OperandStack.Peek(len(tt.operands) - 1 - index)
				if peekErr != nil || got.Kind != want.Kind || got.Value != want.Value || len(got.Children) != len(want.Children) {
					t.Fatalf("operand %d after %s scheduling failure = %#v, %v; want %#v", index, tt.operator, got, peekErr, want)
				}
			}
			if got := execution.Len(); got != 0 {
				t.Fatalf("execution stack after %s scheduling failure = %d, want 0", tt.operator, got)
			}
		})
	}
}

func TestControlScopeExecutionBudgetExactBoundary(t *testing.T) {
	tests := []struct {
		name       string
		program    *object.Program
		exactSteps int64
	}{
		{
			name: "repeat two empty iterations",
			program: &object.Program{Objects: []object.Object{
				{Kind: object.IntegerKind, Value: int64(2)},
				{Kind: object.ProcedureKind},
				{Kind: object.NameKind, Value: "repeat", Executable: true},
			}},
			exactSteps: 5, // two literals, repeat operator dispatch, and two marker dispatches
		},
		{
			name: "repeat zero iterations",
			program: &object.Program{Objects: []object.Object{
				{Kind: object.IntegerKind, Value: int64(0)},
				{Kind: object.ProcedureKind},
				{Kind: object.NameKind, Value: "repeat", Executable: true},
			}},
			exactSteps: 3, // two literals and repeat operator dispatch; no iteration marker is scheduled
		},
		{
			name: "stopped empty procedure",
			program: &object.Program{Objects: []object.Object{
				{Kind: object.ProcedureKind},
				{Kind: object.NameKind, Value: "stopped", Executable: true},
			}},
			exactSteps: 3, // procedure literal, stopped operator dispatch, and normal-completion marker
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for _, test := range []struct {
				name    string
				budget  int64
				wantErr error
			}{
				{name: "exact budget", budget: tt.exactSteps},
				{name: "one below", budget: tt.exactSteps - 1, wantErr: ErrExecutionLimit},
			} {
				t.Run(test.name, func(t *testing.T) {
					context, err := NewExecutionContext(8, 2, uint64(test.budget))
					if err != nil {
						t.Fatal(err)
					}
					interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 8)
					if err != nil {
						t.Fatal(err)
					}

					err = interpreter.Execute(tt.program)
					if test.wantErr == nil && err != nil {
						t.Fatalf("Execute() with exact budget returned %v", err)
					}
					if test.wantErr != nil && !errors.Is(err, test.wantErr) {
						t.Fatalf("Execute() error = %v, want %v", err, test.wantErr)
					}
					if got := context.Steps(); got != uint64(test.budget) {
						t.Fatalf("execution steps = %d, want %d", got, test.budget)
					}
					if got := interpreter.ExecutionStack.Len(); got != 0 {
						t.Fatalf("execution stack after budget boundary = %d, want 0", got)
					}
					if test.wantErr != nil && tt.name == "stopped empty procedure" {
						if got := context.OperandStack.Len(); got != 0 {
							t.Fatalf("stopped result was emitted after budget exhaustion: operand depth %d", got)
						}
					}
				})
			}
		})
	}
}

func TestNestedRepeatExecutesDynamicExecutableArraysInOrder(t *testing.T) {
	context, err := NewExecutionContext(16, 4, 200)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil {
		t.Fatal(err)
	}

	dynamicArray := object.Object{
		Kind:       object.ArrayKind,
		Executable: true,
		Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(1)},
			{Kind: object.NameKind, Value: "add", Executable: true},
		}),
	}
	innerProcedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{dynamicArray}}
	outerProcedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(2)},
		innerProcedure,
		{Kind: object.NameKind, Value: "repeat", Executable: true},
	}}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(0)},
		{Kind: object.IntegerKind, Value: int64(2)},
		outerProcedure,
		{Kind: object.NameKind, Value: "repeat", Executable: true},
	}}

	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute nested repeat with dynamic executable array: %v", err)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand depth = %d, want 1", got)
	}
	result, err := context.OperandStack.Peek(0)
	if err != nil || result.Kind != object.IntegerKind || result.Value != int64(4) {
		t.Fatalf("nested repeat result = %#v, %v; want integer 4", result, err)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after nested repeat = %d, want 0", got)
	}
}

func TestControlScopeErrorsRestoreDictionaryStackForInterpreterReuse(t *testing.T) {
	tests := []struct {
		name    string
		program *object.Program
	}{
		{
			name: "repeat",
			program: &object.Program{Objects: []object.Object{
				{Kind: object.IntegerKind, Value: int64(1)},
				{Kind: object.ProcedureKind, Children: []object.Object{
					{Kind: object.IntegerKind, Value: int64(4)},
					{Kind: object.NameKind, Value: "dict", Executable: true},
					{Kind: object.NameKind, Value: "begin", Executable: true},
					{Kind: object.NameKind, Value: "missing_inside_repeat_dictionary_scope", Executable: true},
				}},
				{Kind: object.NameKind, Value: "repeat", Executable: true},
			}},
		},
		{
			name: "loop",
			program: &object.Program{Objects: []object.Object{
				{Kind: object.ProcedureKind, Children: []object.Object{
					{Kind: object.IntegerKind, Value: int64(4)},
					{Kind: object.NameKind, Value: "dict", Executable: true},
					{Kind: object.NameKind, Value: "begin", Executable: true},
					{Kind: object.NameKind, Value: "missing_inside_loop_dictionary_scope", Executable: true},
				}},
				{Kind: object.NameKind, Value: "loop", Executable: true},
			}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			context, err := NewExecutionContext(16, 8, 100)
			if err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
			if err != nil {
				t.Fatal(err)
			}
			if got := context.DictionaryStack.Len(); got != 2 {
				t.Fatalf("initial dictionary depth = %d, want systemdict and userdict", got)
			}
			entry := append([]*object.Dictionary(nil), context.DictionaryStack.values...)

			err = interpreter.Execute(tt.program)
			if !errors.Is(err, ErrUndefinedName) {
				t.Fatalf("Execute() error = %v, want ErrUndefinedName", err)
			}
			if got := context.DictionaryStack.Len(); got != len(entry) {
				t.Fatalf("dictionary depth after failed %s = %d, want %d", tt.name, got, len(entry))
			}
			for index, dictionary := range entry {
				if context.DictionaryStack.values[index] != dictionary {
					t.Fatalf("dictionary stack entry %d was not restored after failed %s", index, tt.name)
				}
			}
			if got := interpreter.ExecutionStack.Len(); got != 0 {
				t.Fatalf("execution stack after failed %s = %d, want 0", tt.name, got)
			}

			if err := interpreter.Execute(&object.Program{Objects: []object.Object{
				{Kind: object.IntegerKind, Value: int64(279)},
			}}); err != nil {
				t.Fatalf("interpreter reuse after failed %s: %v", tt.name, err)
			}
			if got := context.DictionaryStack.Len(); got != len(entry) {
				t.Fatalf("dictionary depth after reuse = %d, want %d", got, len(entry))
			}
			value, err := context.OperandStack.Peek(0)
			if err != nil || value.Kind != object.IntegerKind || value.Value != int64(279) {
				t.Fatalf("reuse result = %#v, %v; want 279", value, err)
			}
		})
	}
}

func TestInterpreterPreservesSuccessfulDictionaryScopesAndRestoresPoppedEntryOnError(t *testing.T) {
	context, err := NewExecutionContext(16, 8, 200)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil {
		t.Fatal(err)
	}

	// A successful begin/def intentionally changes the persistent dictionary
	// stack and must remain visible to the next Execute call.
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(4)},
		{Kind: object.NameKind, Value: "dict", Executable: true},
		{Kind: object.NameKind, Value: "begin", Executable: true},
		{Kind: object.LiteralNameKind, Value: "scope_value"},
		{Kind: object.IntegerKind, Value: int64(88)},
		{Kind: object.NameKind, Value: "def", Executable: true},
	}}); err != nil {
		t.Fatalf("Execute successful dictionary scope: %v", err)
	}
	if got := context.DictionaryStack.Len(); got != 3 {
		t.Fatalf("dictionary depth after successful begin = %d, want 3", got)
	}
	entry := append([]*object.Dictionary(nil), context.DictionaryStack.values...)
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.NameKind, Value: "scope_value", Executable: true},
	}}); err != nil {
		t.Fatalf("lookup in persisted dictionary scope: %v", err)
	}
	value, err := context.OperandStack.Pop()
	if err != nil || value.Kind != object.IntegerKind || value.Value != int64(88) {
		t.Fatalf("persisted scope lookup = %#v, %v; want integer 88", value, err)
	}

	// Pop a dictionary that existed at Execute entry, then fail. Rollback must
	// restore its identity, not merely truncate the current stack to a depth.
	err = interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.NameKind, Value: "end", Executable: true},
		{Kind: object.NameKind, Value: "missing_after_entry_end", Executable: true},
	}})
	if !errors.Is(err, ErrUndefinedName) {
		t.Fatalf("Execute after entry end error = %v, want ErrUndefinedName", err)
	}
	if got := context.DictionaryStack.Len(); got != len(entry) {
		t.Fatalf("dictionary depth after error = %d, want %d", got, len(entry))
	}
	for index, dictionary := range entry {
		if context.DictionaryStack.values[index] != dictionary {
			t.Fatalf("dictionary entry %d identity changed after rollback", index)
		}
	}
	if got := context.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after rollback = %d, want 0", got)
	}

	// The restored dictionary is still searchable after the failed call.
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.NameKind, Value: "scope_value", Executable: true},
	}}); err != nil {
		t.Fatalf("lookup after restoring popped entry dictionary: %v", err)
	}
	value, err = context.OperandStack.Pop()
	if err != nil || value.Kind != object.IntegerKind || value.Value != int64(88) {
		t.Fatalf("lookup after rollback = %#v, %v; want integer 88", value, err)
	}
}

func TestDictStackCopiesBottomToTopAndReturnsSharedPrefix(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	if !registry.Has("dictstack") {
		t.Fatal("standard dictstack operator is not registered")
	}
	context, err := NewExecutionContext(2, 4, 20)
	if err != nil {
		t.Fatal(err)
	}
	first, err := object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	second, err := object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(first); err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(second); err != nil {
		t.Fatal(err)
	}
	array, err := object.NewArray(3)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: array}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("dictstack", context); err != nil {
		t.Fatalf("dictstack: %v", err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("operand depth = %d, want 1", context.OperandStack.Len())
	}
	result, err := context.OperandStack.Peek(0)
	if err != nil || result.Kind != object.ArrayKind {
		t.Fatalf("dictstack result = %#v, %v", result, err)
	}
	prefix, ok := result.Value.(*object.Array)
	if !ok || prefix == nil {
		t.Fatalf("dictstack payload = %T, want array", result.Value)
	}
	if prefix == array || prefix.Len() != 2 {
		t.Fatalf("dictstack prefix = %p length %d; want shared prefix view length 2", prefix, prefix.Len())
	}
	values, err := prefix.Values()
	if err != nil {
		t.Fatal(err)
	}
	if values[0].Kind != object.DictionaryKind || values[0].Value != first {
		t.Fatalf("dictstack bottom entry = %#v, want first dictionary", values[0])
	}
	if values[1].Kind != object.DictionaryKind || values[1].Value != second {
		t.Fatalf("dictstack top entry = %#v, want second dictionary", values[1])
	}
	replacement, err := object.NewDictionary(0)
	if err != nil {
		t.Fatal(err)
	}
	if err := prefix.Put(0, object.Object{Kind: object.DictionaryKind, Value: replacement}); err != nil {
		t.Fatal(err)
	}
	if got, err := array.Get(0); err != nil || got.Value != replacement {
		t.Fatalf("prefix does not share destination backing storage: %#v, %v", got, err)
	}
	if context.DictionaryStack.Len() != 2 {
		t.Fatalf("dictstack changed dictionary depth to %d", context.DictionaryStack.Len())
	}
	if got, err := context.DictionaryStack.Current(); err != nil || got != second {
		t.Fatalf("dictstack changed current dictionary: %p, %v", got, err)
	}
}

func TestDictStackValidationFailuresPreserveOperandsAndArray(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, test := range []struct {
		name  string
		input object.Object
	}{
		{
			name:  "wrong operand type",
			input: object.Object{Kind: object.IntegerKind, Value: int64(7)},
		},
		{
			name:  "malformed array payload",
			input: object.Object{Kind: object.ArrayKind, Value: "not-an-array"},
		},
		{
			name: "insufficient array capacity",
			input: func() object.Object {
				array, _ := object.NewArray(0)
				return object.Object{Kind: object.ArrayKind, Value: array}
			}(),
		},
		{
			name: "read-only array",
			input: func() object.Object {
				array, _ := object.NewArray(1)
				_ = array.Put(0, object.Object{Kind: object.IntegerKind, Value: int64(42)})
				_ = array.SetAccess(object.ReadOnly)
				return object.Object{Kind: object.ArrayKind, Value: array}
			}(),
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			context, err := NewExecutionContext(1, 2, 10)
			if err != nil {
				t.Fatal(err)
			}
			dictionary, err := object.NewDictionary(0)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.DictionaryStack.Push(dictionary); err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(test.input); err != nil {
				t.Fatal(err)
			}
			var before []object.Object
			if array, ok := test.input.Value.(*object.Array); ok && array != nil && array.Access() != object.NoAccess {
				before, err = array.Values()
				if err != nil {
					t.Fatal(err)
				}
			}
			if err := registry.Execute("dictstack", context); err == nil {
				t.Fatal("dictstack unexpectedly succeeded")
			}
			if context.OperandStack.Len() != 1 {
				t.Fatalf("failed dictstack changed operand depth to %d", context.OperandStack.Len())
			}
			got, err := context.OperandStack.Peek(0)
			if err != nil || got.Kind != test.input.Kind || got.Value != test.input.Value {
				t.Fatalf("failed dictstack changed operand: %#v, %v", got, err)
			}
			if array, ok := test.input.Value.(*object.Array); ok && array != nil && before != nil {
				after, err := array.Values()
				if err != nil {
					t.Fatal(err)
				}
				if len(after) != len(before) {
					t.Fatalf("failed dictstack changed array length from %d to %d", len(before), len(after))
				}
				for index := range before {
					if after[index].Kind != before[index].Kind || after[index].Value != before[index].Value || after[index].Executable != before[index].Executable {
						t.Fatalf("failed dictstack changed array element %d: %#v, want %#v", index, after[index], before[index])
					}
				}
			}
			if context.DictionaryStack.Len() != 1 {
				t.Fatalf("failed dictstack changed dictionary depth to %d", context.DictionaryStack.Len())
			}
		})
	}
}

func TestClearDictStackPreservesPermanentDictionaries(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	if !registry.Has("cleardictstack") {
		t.Fatal("standard cleardictstack operator is not registered")
	}
	context, err := NewExecutionContext(4, 8, 50)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.InitializeDictionaries(registry); err != nil {
		t.Fatalf("InitializeDictionaries: %v", err)
	}
	system := context.SystemDictionary
	for i := 0; i < 3; i++ {
		dictionary, err := object.NewDictionary(1)
		if err != nil {
			t.Fatal(err)
		}
		if err := context.DictionaryStack.Push(dictionary); err != nil {
			t.Fatal(err)
		}
	}
	sentinel := object.Object{Kind: object.IntegerKind, Value: int64(123)}
	if err := context.OperandStack.Push(sentinel); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("cleardictstack", context); err != nil {
		t.Fatalf("cleardictstack: %v", err)
	}
	if got := context.DictionaryStack.Len(); got != 1 {
		t.Fatalf("dictionary depth = %d, want protected systemdict depth 1", got)
	}
	if context.DictionaryStack.values[0] != system {
		t.Fatal("cleardictstack changed permanent dictionary identity or order")
	}
	if current, err := context.DictionaryStack.Current(); err != nil || current != system {
		t.Fatalf("current dictionary = %p, %v; want systemdict %p", current, err, system)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("cleardictstack changed operand depth to %d", got)
	}
	if got, err := context.OperandStack.Peek(0); err != nil || got.Kind != sentinel.Kind || got.Value != sentinel.Value {
		t.Fatalf("cleardictstack changed operand = %#v, %v", got, err)
	}
	if err := registry.Execute("end", context); !errors.Is(err, ErrDictStackUnderflow) {
		t.Fatalf("end at permanent base = %v, want ErrDictStackUnderflow", err)
	}
	if got := context.DictionaryStack.Len(); got != 1 {
		t.Fatalf("end removed systemdict; depth = %d", got)
	}
}

func TestClearDictStackWithoutInitializedPermanentBase(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(2, 4, 20)
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		dictionary, err := object.NewDictionary(1)
		if err != nil {
			t.Fatal(err)
		}
		if err := context.DictionaryStack.Push(dictionary); err != nil {
			t.Fatal(err)
		}
	}
	if err := registry.Execute("cleardictstack", context); err != nil {
		t.Fatalf("cleardictstack on uninitialized context: %v", err)
	}
	if got := context.DictionaryStack.Len(); got != 0 {
		t.Fatalf("uninitialized dictionary stack depth = %d, want 0", got)
	}
}

func TestClearDictStackWithNoTemporaryScopesIsIdempotent(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(2, 2, 20)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.InitializeDictionaries(registry); err != nil {
		t.Fatal(err)
	}
	system := context.SystemDictionary
	for i := 0; i < 2; i++ {
		if err := registry.Execute("cleardictstack", context); err != nil {
			t.Fatalf("cleardictstack call %d: %v", i+1, err)
		}
		if context.DictionaryStack.Len() != 1 ||
			context.DictionaryStack.values[0] != system {
			t.Fatalf("cleardictstack call %d changed permanent dictionary stack", i+1)
		}
	}
}

func TestClearDictStackRejectsCorruptedPermanentBaseAtomically(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(2, 4, 20)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.InitializeDictionaries(registry); err != nil {
		t.Fatal(err)
	}
	temporary, err := object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(temporary); err != nil {
		t.Fatal(err)
	}
	original := append([]*object.Dictionary(nil), context.DictionaryStack.values...)
	context.UserDictionary, err = object.NewDictionary(0)
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("cleardictstack", context); err == nil {
		t.Fatal("cleardictstack succeeded with a mismatched permanent userdict")
	}
	if len(context.DictionaryStack.values) != len(original) {
		t.Fatalf("failed cleardictstack changed depth to %d, want %d", len(context.DictionaryStack.values), len(original))
	}
	for index := range original {
		if context.DictionaryStack.values[index] != original[index] {
			t.Fatalf("failed cleardictstack changed dictionary at index %d", index)
		}
	}
}

func TestEndRejectsCorruptedPermanentDictionaryBaseAtomically(t *testing.T) {
	for _, test := range []struct {
		name    string
		corrupt func(*ExecutionContext) error
	}{
		{
			name: "mismatched systemdict",
			corrupt: func(c *ExecutionContext) error {
				dictionary, err := object.NewDictionary(0)
				if err == nil {
					c.SystemDictionary = dictionary
				}
				return err
			},
		},
		{
			name: "mismatched userdict",
			corrupt: func(c *ExecutionContext) error {
				dictionary, err := object.NewDictionary(0)
				if err == nil {
					c.UserDictionary = dictionary
				}
				return err
			},
		},
		{
			name: "partial metadata",
			corrupt: func(c *ExecutionContext) error {
				c.UserDictionary = nil
				return nil
			},
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			registry := NewStandardOperatorRegistry()
			context, err := NewExecutionContext(2, 4, 20)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.InitializeDictionaries(registry); err != nil {
				t.Fatal(err)
			}
			temporary, err := object.NewDictionary(0)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.DictionaryStack.Push(temporary); err != nil {
				t.Fatal(err)
			}
			before := append([]*object.Dictionary(nil), context.DictionaryStack.values...)
			if err := test.corrupt(context); err != nil {
				t.Fatal(err)
			}
			if err := registry.Execute("end", context); err == nil {
				t.Fatal("end succeeded with corrupted permanent dictionary metadata")
			}
			if len(context.DictionaryStack.values) != len(before) {
				t.Fatalf("failed end changed dictionary depth to %d, want %d", len(context.DictionaryStack.values), len(before))
			}
			for index := range before {
				if context.DictionaryStack.values[index] != before[index] {
					t.Fatalf("failed end changed dictionary entry %d", index)
				}
			}
		})
	}
}

func TestClearDictStackRejectsPartialPermanentMetadataAtomically(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(2, 4, 20)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.InitializeDictionaries(registry); err != nil {
		t.Fatal(err)
	}
	temporary, err := object.NewDictionary(0)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(temporary); err != nil {
		t.Fatal(err)
	}
	before := append([]*object.Dictionary(nil), context.DictionaryStack.values...)
	context.SystemDictionary = nil
	if err := registry.Execute("cleardictstack", context); err == nil {
		t.Fatal("cleardictstack succeeded with partial permanent dictionary metadata")
	}
	if len(context.DictionaryStack.values) != len(before) {
		t.Fatalf("failed cleardictstack changed depth to %d, want %d", len(context.DictionaryStack.values), len(before))
	}
	for index := range before {
		if context.DictionaryStack.values[index] != before[index] {
			t.Fatalf("failed cleardictstack changed dictionary entry %d", index)
		}
	}
}

func TestDictionaryStackLookupAndFindRejectNilEntries(t *testing.T) {
	stack, err := NewDictionaryStack(2)
	if err != nil {
		t.Fatal(err)
	}
	dictionary, err := object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := stack.Push(dictionary); err != nil {
		t.Fatal(err)
	}
	stack.values[0] = nil
	key := object.Object{Kind: object.LiteralNameKind, Value: "missing"}
	if _, _, err := stack.Lookup(key); err == nil {
		t.Fatal("Lookup succeeded with a nil dictionary stack entry")
	}
	if _, _, err := stack.Find(key); err == nil {
		t.Fatal("Find succeeded with a nil dictionary stack entry")
	}
}

func TestCountDictStackRejectsIncompleteContextAndMalformedEntries(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	if err := registry.Execute("countdictstack", nil); err == nil {
		t.Fatal("countdictstack succeeded with a nil context")
	}
	context, err := NewExecutionContext(2, 2, 20)
	if err != nil {
		t.Fatal(err)
	}
	context.DictionaryStack = nil
	if err := registry.Execute("countdictstack", context); err == nil {
		t.Fatal("countdictstack succeeded without a dictionary stack")
	}
	context, err = NewExecutionContext(2, 2, 20)
	if err != nil {
		t.Fatal(err)
	}
	dictionary, err := object.NewDictionary(0)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(dictionary); err != nil {
		t.Fatal(err)
	}
	context.DictionaryStack.values[0] = nil
	sentinel := object.Object{Kind: object.IntegerKind, Value: int64(91)}
	if err := context.OperandStack.Push(sentinel); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("countdictstack", context); err == nil {
		t.Fatal("countdictstack succeeded with a nil dictionary entry")
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("failed countdictstack changed operand depth to %d", context.OperandStack.Len())
	}
	if got, err := context.OperandStack.Peek(0); err != nil || got.Value != sentinel.Value {
		t.Fatalf("failed countdictstack changed operand: %#v, %v", got, err)
	}
}

func TestDictStackRejectsIncompleteContextAndMalformedEntriesAtomically(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	if err := registry.Execute("dictstack", nil); err == nil {
		t.Fatal("dictstack succeeded with a nil context")
	}
	context, err := NewExecutionContext(2, 2, 20)
	if err != nil {
		t.Fatal(err)
	}
	context.DictionaryStack = nil
	if err := registry.Execute("dictstack", context); err == nil {
		t.Fatal("dictstack succeeded without a dictionary stack")
	}
	context, err = NewExecutionContext(2, 2, 20)
	if err != nil {
		t.Fatal(err)
	}
	dictionary, err := object.NewDictionary(0)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(dictionary); err != nil {
		t.Fatal(err)
	}
	context.DictionaryStack.values[0] = nil
	array, err := object.NewArray(1)
	if err != nil {
		t.Fatal(err)
	}
	original := object.Object{Kind: object.IntegerKind, Value: int64(77)}
	if err := array.Put(0, original); err != nil {
		t.Fatal(err)
	}
	input := object.Object{Kind: object.ArrayKind, Value: array}
	if err := context.OperandStack.Push(input); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("dictstack", context); err == nil {
		t.Fatal("dictstack succeeded with a nil dictionary entry")
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("failed dictstack changed operand depth to %d", context.OperandStack.Len())
	}
	if got, err := context.OperandStack.Peek(0); err != nil || got.Value != array {
		t.Fatalf("failed dictstack changed operand: %#v, %v", got, err)
	}
	if got, err := array.Get(0); err != nil || got.Kind != original.Kind || got.Value != original.Value {
		t.Fatalf("failed dictstack changed destination array: %#v, %v", got, err)
	}
}

func TestDictionaryStackPopAndCurrentRejectNilTopEntryAtomically(t *testing.T) {
	stack, err := NewDictionaryStack(1)
	if err != nil {
		t.Fatal(err)
	}
	dictionary, err := object.NewDictionary(0)
	if err != nil {
		t.Fatal(err)
	}
	if err := stack.Push(dictionary); err != nil {
		t.Fatal(err)
	}
	stack.values[0] = nil
	if _, err := stack.Current(); err == nil {
		t.Fatal("Current succeeded with a nil top entry")
	}
	if _, err := stack.Pop(); err == nil {
		t.Fatal("Pop succeeded with a nil top entry")
	}
	if stack.Len() != 1 || stack.values[0] != nil {
		t.Fatal("failed Pop mutated the malformed dictionary stack")
	}
}

func TestBeginEndNestedScopesPreserveShadowing(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(8, 8, 100)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.InitializeDictionaries(registry); err != nil {
		t.Fatal(err)
	}
	key := object.Object{Kind: object.LiteralNameKind, Value: "scope-value"}
	outer, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	inner, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	if err := outer.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(10)}); err != nil {
		t.Fatal(err)
	}
	if err := inner.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(20)}); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: outer}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("begin", context); err != nil {
		t.Fatal(err)
	}
	if got, err := context.DictionaryStack.Current(); err != nil || got != outer {
		t.Fatalf("outer current dictionary = %p, %v", got, err)
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: inner}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("begin", context); err != nil {
		t.Fatal(err)
	}
	if got, found, err := context.DictionaryStack.Lookup(key); err != nil || !found || got.Value != int64(20) {
		t.Fatalf("inner shadow lookup = %#v, %v, %v", got, found, err)
	}
	if err := registry.Execute("end", context); err != nil {
		t.Fatal(err)
	}
	if got, found, err := context.DictionaryStack.Lookup(key); err != nil || !found || got.Value != int64(10) {
		t.Fatalf("outer lookup after end = %#v, %v, %v", got, found, err)
	}
	if err := registry.Execute("end", context); err != nil {
		t.Fatal(err)
	}
	if got, err := context.DictionaryStack.Current(); err != nil || got != context.UserDictionary {
		t.Fatalf("base current dictionary after nested end = %p, %v", got, err)
	}
}

func TestBeginFailurePreservesOperandAndDictionaryStacks(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(4, 2, 30)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.InitializeDictionaries(registry); err != nil {
		t.Fatal(err)
	}
	dictionary, err := object.NewDictionary(0)
	if err != nil {
		t.Fatal(err)
	}
	input := object.Object{Kind: object.DictionaryKind, Value: dictionary}
	if err := context.OperandStack.Push(input); err != nil {
		t.Fatal(err)
	}
	beforeDepth := context.DictionaryStack.Len()
	if err := registry.Execute("begin", context); !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("begin overflow = %v", err)
	}
	if context.DictionaryStack.Len() != beforeDepth {
		t.Fatal("failed begin changed dictionary stack")
	}
	if got, err := context.OperandStack.Peek(0); err != nil || got.Value != dictionary {
		t.Fatalf("failed begin consumed operand: %#v, %v", got, err)
	}
}

func TestBeginRejectsMalformedExistingDictionaryStackAtomically(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(4, 3, 30)
	if err != nil {
		t.Fatal(err)
	}
	dictionary, err := object.NewDictionary(0)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(dictionary); err != nil {
		t.Fatal(err)
	}
	context.DictionaryStack.values[0] = nil
	inputDictionary, err := object.NewDictionary(0)
	if err != nil {
		t.Fatal(err)
	}
	input := object.Object{Kind: object.DictionaryKind, Value: inputDictionary}
	if err := context.OperandStack.Push(input); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("begin", context); err == nil {
		t.Fatal("begin succeeded with malformed existing dictionary stack")
	}
	if context.DictionaryStack.Len() != 1 || context.DictionaryStack.values[0] != nil {
		t.Fatal("failed begin mutated malformed dictionary stack")
	}
	if got, err := context.OperandStack.Peek(0); err != nil || got.Value != inputDictionary {
		t.Fatalf("failed begin consumed operand: %#v, %v", got, err)
	}
}

func TestEndAndClearDictStackRejectMalformedLowerEntryAtomically(t *testing.T) {
	for _, operator := range []string{"end", "cleardictstack"} {
		t.Run(operator, func(t *testing.T) {
			registry := NewStandardOperatorRegistry()
			context, err := NewExecutionContext(2, 5, 30)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.InitializeDictionaries(registry); err != nil {
				t.Fatal(err)
			}
			first, err := object.NewDictionary(0)
			if err != nil {
				t.Fatal(err)
			}
			second, err := object.NewDictionary(0)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.DictionaryStack.Push(first); err != nil {
				t.Fatal(err)
			}
			if err := context.DictionaryStack.Push(second); err != nil {
				t.Fatal(err)
			}
			context.DictionaryStack.values[2] = nil
			before := append([]*object.Dictionary(nil), context.DictionaryStack.values...)
			if err := registry.Execute(operator, context); err == nil {
				t.Fatalf("%s succeeded with malformed lower dictionary entry", operator)
			}
			if len(context.DictionaryStack.values) != len(before) {
				t.Fatalf("%s changed stack depth after failure", operator)
			}
			for index := range before {
				if context.DictionaryStack.values[index] != before[index] {
					t.Fatalf("%s changed dictionary stack entry %d after failure", operator, index)
				}
			}
		})
	}
}

func TestCurrentDictRejectsMissingAndMalformedStacks(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	if err := registry.Execute("currentdict", nil); err == nil {
		t.Fatal("currentdict succeeded with nil context")
	}
	context, err := NewExecutionContext(3, 3, 30)
	if err != nil {
		t.Fatal(err)
	}
	context.DictionaryStack = nil
	if err := registry.Execute("currentdict", context); err == nil {
		t.Fatal("currentdict succeeded without dictionary stack")
	}
	context, err = NewExecutionContext(3, 3, 30)
	if err != nil {
		t.Fatal(err)
	}
	dictionary, err := object.NewDictionary(0)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(dictionary); err != nil {
		t.Fatal(err)
	}
	context.DictionaryStack.values[0] = nil
	if err := registry.Execute("currentdict", context); err == nil {
		t.Fatal("currentdict succeeded with nil dictionary entry")
	}
	if context.OperandStack.Len() != 0 {
		t.Fatal("failed currentdict changed operand stack")
	}
}

func TestDictionaryOperatorsEnforceAccessAndPreserveOperands(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	key := object.Object{Kind: object.LiteralNameKind, Value: "guarded"}
	value := object.Object{Kind: object.IntegerKind, Value: int64(17)}
	tests := []struct {
		name        string
		op          string
		mode        object.Access
		stackLookup bool
		operands    []object.Object
	}{
		{"load-executeonly", "load", object.ExecuteOnly, true, []object.Object{key}},
		{"load-noaccess", "load", object.NoAccess, true, []object.Object{key}},
		{"store-readonly", "store", object.ReadOnly, true, []object.Object{key, value}},
		{"store-executeonly", "store", object.ExecuteOnly, true, []object.Object{key, value}},
		{"where-noaccess", "where", object.NoAccess, true, []object.Object{key}},
		{"known-executeonly", "known", object.ExecuteOnly, false, []object.Object{{Kind: object.DictionaryKind}, key}},
		{"get-noaccess", "get", object.NoAccess, false, []object.Object{{Kind: object.DictionaryKind}, key}},
		{"undef-readonly", "undef", object.ReadOnly, false, []object.Object{{Kind: object.DictionaryKind}, key}},
		{"undef-noaccess", "undef", object.NoAccess, false, []object.Object{{Kind: object.DictionaryKind}, key}},
		{"put-readonly", "put", object.ReadOnly, false, []object.Object{{Kind: object.DictionaryKind}, key, value}},
		{"put-noaccess", "put", object.NoAccess, false, []object.Object{{Kind: object.DictionaryKind}, key, value}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			context, err := NewExecutionContext(12, 8, 100)
			if err != nil {
				t.Fatal(err)
			}
			dictionary, err := object.NewDictionary(4)
			if err != nil {
				t.Fatal(err)
			}
			if err := dictionary.Put(key, value); err != nil {
				t.Fatal(err)
			}
			if err := dictionary.SetAccess(tc.mode); err != nil {
				t.Fatal(err)
			}
			if tc.stackLookup {
				if err := context.DictionaryStack.Push(dictionary); err != nil {
					t.Fatal(err)
				}
			} else {
				tc.operands[0].Value = dictionary
			}
			for _, operand := range tc.operands {
				if err := context.OperandStack.Push(operand); err != nil {
					t.Fatal(err)
				}
			}
			beforeOperands := append([]object.Object(nil), context.OperandStack.values...)
			beforeEntries := dictionary.Entries()
			if err := registry.Execute(tc.op, context); err == nil {
				t.Fatalf("%s unexpectedly succeeded with access mode %d", tc.op, tc.mode)
			}
			if len(context.OperandStack.values) != len(beforeOperands) {
				t.Fatalf("%s failure changed operand depth", tc.op)
			}
			for index, before := range beforeOperands {
				after := context.OperandStack.values[index]
				if before.Kind != after.Kind || before.Value != after.Value {
					t.Fatalf("%s failure changed operand %d: before=%#v after=%#v", tc.op, index, before, after)
				}
			}
			afterEntries := dictionary.Entries()
			if len(afterEntries) != len(beforeEntries) {
				t.Fatalf("%s failure changed dictionary entry count", tc.op)
			}
			for index := range beforeEntries {
				if beforeEntries[index].Key.Kind != afterEntries[index].Key.Kind ||
					beforeEntries[index].Key.Value != afterEntries[index].Key.Value ||
					beforeEntries[index].Value.Kind != afterEntries[index].Value.Kind ||
					beforeEntries[index].Value.Value != afterEntries[index].Value.Value {
					t.Fatalf("%s failure changed dictionary entry %d", tc.op, index)
				}
			}
		})
	}
}

func TestAccessOperatorsRejectNilExecutionContext(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, operator := range []string{"readonly", "executeonly", "noaccess"} {
		if err := registry.Execute(operator, nil); err == nil {
			t.Fatalf("%s succeeded with nil execution context", operator)
		}
	}
}

func TestDictOperatorCapacityBoundariesAndAtomicFailure(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, capacity := range []int64{0, 2} {
		context, err := NewExecutionContext(4, 4, 30)
		if err != nil {
			t.Fatal(err)
		}
		if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: capacity}); err != nil {
			t.Fatal(err)
		}
		if err := registry.Execute("dict", context); err != nil {
			t.Fatalf("dict %d: %v", capacity, err)
		}
		result, err := context.OperandStack.Peek(0)
		if err != nil {
			t.Fatal(err)
		}
		dictionary, ok := result.Value.(*object.Dictionary)
		if result.Kind != object.DictionaryKind || !ok || dictionary == nil || dictionary.Capacity() != int(capacity) {
			t.Fatalf("dict %d returned malformed dictionary: %#v", capacity, result)
		}
	}
	for _, capacity := range []int64{-1} {
		context, err := NewExecutionContext(4, 4, 30)
		if err != nil {
			t.Fatal(err)
		}
		input := object.Object{Kind: object.IntegerKind, Value: capacity}
		if err := context.OperandStack.Push(input); err != nil {
			t.Fatal(err)
		}
		if err := registry.Execute("dict", context); err == nil {
			t.Fatalf("dict accepted invalid capacity %d", capacity)
		}
		if got, err := context.OperandStack.Peek(0); err != nil || got.Value != capacity {
			t.Fatalf("dict failure consumed capacity operand %d: %#v, %v", capacity, got, err)
		}
	}

	largeContext, err := NewExecutionContext(4, 4, 30)
	if err != nil {
		t.Fatal(err)
	}
	largeCapacity := int64(^uint(0) >> 1)
	if err := largeContext.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: largeCapacity}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("dict", largeContext); err != nil {
		t.Fatalf("dict with large logical capacity: %v", err)
	}
	largeResult, err := largeContext.OperandStack.Peek(0)
	if err != nil {
		t.Fatal(err)
	}
	largeDictionary, ok := largeResult.Value.(*object.Dictionary)
	if !ok || largeDictionary.Capacity() != int(largeCapacity) {
		t.Fatalf("large dict capacity = %#v", largeResult)
	}
}

func TestDefAndStoreCapacityFailuresPreserveOperandsAndDictionary(t *testing.T) {
	for _, operator := range []string{"def", "store"} {
		t.Run(operator, func(t *testing.T) {
			registry := NewStandardOperatorRegistry()
			context, err := NewExecutionContext(6, 6, 40)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.InitializeDictionaries(registry); err != nil {
				t.Fatal(err)
			}
			dictionary, err := object.NewDictionary(1)
			if err != nil {
				t.Fatal(err)
			}
			existingKey := object.Object{Kind: object.LiteralNameKind, Value: "occupied"}
			if err := dictionary.Put(existingKey, object.Object{Kind: object.IntegerKind, Value: int64(1)}); err != nil {
				t.Fatal(err)
			}
			if err := context.DictionaryStack.Push(dictionary); err != nil {
				t.Fatal(err)
			}
			key := object.Object{Kind: object.LiteralNameKind, Value: "new-key"}
			if operator == "store" {
				if err := context.OperandStack.Push(key); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := context.OperandStack.Push(key); err != nil {
					t.Fatal(err)
				}
			}
			value := object.Object{Kind: object.IntegerKind, Value: int64(99)}
			if err := context.OperandStack.Push(value); err != nil {
				t.Fatal(err)
			}
			before := append([]object.Object(nil), context.OperandStack.values...)
			if err := registry.Execute(operator, context); err == nil {
				t.Fatalf("%s unexpectedly exceeded dictionary capacity", operator)
			}
			if len(context.OperandStack.values) != len(before) {
				t.Fatalf("%s failure changed operand depth", operator)
			}
			for i := range before {
				if before[i].Kind != context.OperandStack.values[i].Kind || before[i].Value != context.OperandStack.values[i].Value {
					t.Fatalf("%s failure changed operand %d", operator, i)
				}
			}
			if dictionary.Len() != 1 {
				t.Fatalf("%s failure changed dictionary length to %d", operator, dictionary.Len())
			}
			if _, found, err := dictionary.Get(existingKey); err != nil || !found {
				t.Fatalf("%s failure lost existing dictionary entry: found=%v err=%v", operator, found, err)
			}
			if _, found, err := dictionary.Get(key); err != nil || found {
				t.Fatalf("%s failure inserted new key: found=%v err=%v", operator, found, err)
			}
		})
	}
}

func TestDictionaryCopyOperatorCapacityFailureIsAtomic(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(4, 4, 40)
	if err != nil {
		t.Fatal(err)
	}
	source, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	shared := object.Object{Kind: object.LiteralNameKind, Value: "shared"}
	extra := object.Object{Kind: object.LiteralNameKind, Value: "extra"}
	if err := source.Put(shared, object.Object{Kind: object.IntegerKind, Value: int64(10)}); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(extra, object.Object{Kind: object.IntegerKind, Value: int64(20)}); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(shared, object.Object{Kind: object.IntegerKind, Value: int64(1)}); err != nil {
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
	if err := registry.Execute("copy", context); err == nil {
		t.Fatal("dictionary copy succeeded beyond destination capacity")
	}
	if context.OperandStack.Len() != 2 {
		t.Fatalf("failed copy operand depth = %d, want 2", context.OperandStack.Len())
	}
	if got, found, err := destination.Get(shared); err != nil || !found || got.Value != int64(1) {
		t.Fatalf("destination changed after failed copy: %#v found=%v err=%v", got, found, err)
	}
	if _, found, err := destination.Get(extra); err != nil || found {
		t.Fatalf("failed copy inserted extra key: found=%v err=%v", found, err)
	}
}

func TestDictionaryCopyOperatorReplacesAndReturnsDestination(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(4, 4, 40)
	if err != nil {
		t.Fatal(err)
	}
	source, _ := object.NewDictionary(1)
	destination, _ := object.NewDictionary(1)
	key := object.Object{Kind: object.LiteralNameKind, Value: "same"}
	if err := source.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(2)}); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: source}); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: destination}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("copy", context); err != nil {
		t.Fatal(err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("copy result stack depth = %d", context.OperandStack.Len())
	}
	result, err := context.OperandStack.Peek(0)
	if err != nil || result.Value != destination {
		t.Fatalf("copy result = %#v, err=%v", result, err)
	}
	if got, found, err := destination.Get(key); err != nil || !found || got.Value != int64(2) {
		t.Fatalf("destination replacement = %#v found=%v err=%v", got, found, err)
	}

	t.Run("empty source preserves destination", func(t *testing.T) {
		emptySource, err := object.NewDictionary(0)
		if err != nil {
			t.Fatal(err)
		}
		dst, err := object.NewDictionary(2)
		if err != nil {
			t.Fatal(err)
		}
		keepKey := object.Object{Kind: object.LiteralNameKind, Value: "keep"}
		if err := dst.Put(keepKey, object.Object{Kind: object.IntegerKind, Value: int64(71)}); err != nil {
			t.Fatal(err)
		}
		ctx, err := NewExecutionContext(4, 4, 40)
		if err != nil {
			t.Fatal(err)
		}
		if err := ctx.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: emptySource}); err != nil {
			t.Fatal(err)
		}
		dstObject := object.Object{Kind: object.DictionaryKind, Value: dst}
		if err := ctx.OperandStack.Push(dstObject); err != nil {
			t.Fatal(err)
		}
		if err := registry.Execute("copy", ctx); err != nil {
			t.Fatalf("empty source copy: %v", err)
		}
		if ctx.OperandStack.Len() != 1 {
			t.Fatalf("result stack depth=%d; want 1", ctx.OperandStack.Len())
		}
		result, err := ctx.OperandStack.Peek(0)
		if err != nil || result.Value != dst {
			t.Fatalf("result=%#v err=%v", result, err)
		}
		if dst.Len() != 1 {
			t.Fatalf("destination length=%d; want 1", dst.Len())
		}
		if got, found, err := dst.Get(keepKey); err != nil || !found || got.Value != int64(71) {
			t.Fatalf("preserved entry=%#v found=%v err=%v", got, found, err)
		}
	})

	t.Run("overlapping source keys preserve destination order", func(t *testing.T) {
		src, err := object.NewDictionary(3)
		if err != nil {
			t.Fatal(err)
		}
		dst, err := object.NewDictionary(4)
		if err != nil {
			t.Fatal(err)
		}
		keyA := object.Object{Kind: object.LiteralNameKind, Value: "a"}
		keyB := object.Object{Kind: object.LiteralNameKind, Value: "b"}
		keyC := object.Object{Kind: object.LiteralNameKind, Value: "c"}
		keyKeep := object.Object{Kind: object.LiteralNameKind, Value: "keep"}
		for _, entry := range []struct {
			key   object.Object
			value int64
		}{{keyA, 10}, {keyB, 20}, {keyC, 30}} {
			if err := src.Put(entry.key, object.Object{Kind: object.IntegerKind, Value: entry.value}); err != nil {
				t.Fatal(err)
			}
		}
		for _, entry := range []struct {
			key   object.Object
			value int64
		}{{keyC, 3}, {keyA, 1}, {keyKeep, 9}} {
			if err := dst.Put(entry.key, object.Object{Kind: object.IntegerKind, Value: entry.value}); err != nil {
				t.Fatal(err)
			}
		}
		ctx, err := NewExecutionContext(4, 4, 40)
		if err != nil {
			t.Fatal(err)
		}
		if err := ctx.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: src}); err != nil {
			t.Fatal(err)
		}
		dstObject := object.Object{Kind: object.DictionaryKind, Value: dst}
		if err := ctx.OperandStack.Push(dstObject); err != nil {
			t.Fatal(err)
		}
		if err := registry.Execute("copy", ctx); err != nil {
			t.Fatalf("overlapping copy: %v", err)
		}
		entries := dst.Entries()
		wantKeys := []object.Object{keyC, keyA, keyKeep, keyB}
		wantValues := []int64{30, 10, 9, 20}
		if len(entries) != len(wantKeys) {
			t.Fatalf("entry count=%d; want %d", len(entries), len(wantKeys))
		}
		for i, entry := range entries {
			if entry.Key.Value != wantKeys[i].Value || entry.Value.Value != wantValues[i] {
				t.Fatalf("entry[%d]=(%v,%v); want (%v,%d)", i, entry.Key.Value, entry.Value.Value, wantKeys[i].Value, wantValues[i])
			}
		}

		// Deleting an existing key frees exactly one slot; reinserting through
		// an equivalent key representation appends it at the end.
		if _, found, err := dst.Delete(keyA); err != nil || !found {
			t.Fatalf("delete copied key a: found=%v err=%v", found, err)
		}
		aliasA := object.Object{Kind: object.StringKind, Value: "a"}
		if err := dst.Put(aliasA, object.Object{Kind: object.IntegerKind, Value: int64(11)}); err != nil {
			t.Fatalf("reinsert deleted key through alias: %v", err)
		}
		entries = dst.Entries()
		wantReinsertedKeys := []object.Object{keyC, keyKeep, keyB, aliasA}
		wantReinsertedValues := []int64{30, 9, 20, 11}
		if len(entries) != len(wantReinsertedKeys) || dst.Len() != dst.Capacity() {
			t.Fatalf("after delete/reinsert len/capacity=%d/%d; entries=%d", dst.Len(), dst.Capacity(), len(entries))
		}
		for i, entry := range entries {
			if entry.Key.Value != wantReinsertedKeys[i].Value || entry.Value.Value != wantReinsertedValues[i] {
				t.Fatalf("reinserted entry[%d]=(%v,%v); want (%v,%d)", i, entry.Key.Value, entry.Value.Value, wantReinsertedKeys[i].Value, wantReinsertedValues[i])
			}
		}
	})

	t.Run("zero-capacity empty dictionaries", func(t *testing.T) {
		source, err := object.NewDictionary(0)
		if err != nil {
			t.Fatal(err)
		}
		destination, err := object.NewDictionary(0)
		if err != nil {
			t.Fatal(err)
		}
		context, err := NewExecutionContext(4, 2, 20)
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

		if err := registry.Execute("copy", context); err != nil {
			t.Fatalf("copy empty zero-capacity source: %v", err)
		}
		if context.OperandStack.Len() != 1 {
			t.Fatalf("result stack depth=%d; want 1", context.OperandStack.Len())
		}
		result, err := context.OperandStack.Peek(0)
		if err != nil || result.Kind != object.DictionaryKind || result.Value != destination {
			t.Fatalf("copy result=%#v err=%v; want original zero-capacity destination", result, err)
		}
		if source.Len() != 0 || source.Capacity() != 0 ||
			destination.Len() != 0 || destination.Capacity() != 0 {
			t.Fatalf("zero-capacity dictionaries changed: source=%d/%d destination=%d/%d",
				source.Len(), source.Capacity(), destination.Len(), destination.Capacity())
		}
	})

	t.Run("zero-capacity destination rejects non-empty source atomically", func(t *testing.T) {
		source, err := object.NewDictionary(1)
		if err != nil {
			t.Fatal(err)
		}
		destination, err := object.NewDictionary(0)
		if err != nil {
			t.Fatal(err)
		}
		key := object.Object{Kind: object.LiteralNameKind, Value: "first"}
		value := object.Object{Kind: object.IntegerKind, Value: int64(17)}
		if err := source.Put(key, value); err != nil {
			t.Fatal(err)
		}

		context, err := NewExecutionContext(4, 2, 20)
		if err != nil {
			t.Fatal(err)
		}
		if err := context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: source}); err != nil {
			t.Fatal(err)
		}
		if err := context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: destination}); err != nil {
			t.Fatal(err)
		}
		beforeOperands := append([]object.Object(nil), context.OperandStack.values...)
		beforeSource := source.Entries()
		beforeDestination := destination.Entries()

		if err := registry.Execute("copy", context); err == nil {
			t.Fatal("copy unexpectedly succeeded with zero-capacity destination")
		}
		if !reflect.DeepEqual(context.OperandStack.values, beforeOperands) {
			t.Fatal("zero-capacity overflow changed operand stack")
		}
		if !reflect.DeepEqual(source.Entries(), beforeSource) {
			t.Fatal("zero-capacity overflow changed source dictionary")
		}
		if !reflect.DeepEqual(destination.Entries(), beforeDestination) ||
			destination.Len() != 0 || destination.Capacity() != 0 {
			t.Fatal("zero-capacity overflow changed destination dictionary")
		}
	})
}

func TestDictionaryCreationAndDefinitionOperatorsRejectMissingDependencies(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, operator := range []string{"dict", "def", "store"} {
		if err := registry.Execute(operator, nil); err == nil {
			t.Fatalf("%s succeeded with nil execution context", operator)
		}
	}
	context, err := NewExecutionContext(3, 3, 30)
	if err != nil {
		t.Fatal(err)
	}
	context.DictionaryStack = nil
	if err := context.OperandStack.Push(object.Object{Kind: object.LiteralNameKind, Value: "x"}); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}
	for _, operator := range []string{"def", "store"} {
		if err := registry.Execute(operator, context); err == nil {
			t.Fatalf("%s succeeded without dictionary stack", operator)
		}
	}
	if context.OperandStack.Len() != 2 {
		t.Fatal("missing dictionary stack failure consumed operands")
	}
}

func TestDictionaryIntrospectionOperatorsAgreeOnLengthCapacityAndPresence(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(8, 8, 40)
	if err != nil {
		t.Fatal(err)
	}
	dictionary, err := object.NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	key := object.Object{Kind: object.LiteralNameKind, Value: "present"}
	missing := object.Object{Kind: object.LiteralNameKind, Value: "missing"}
	if err := dictionary.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(11)}); err != nil {
		t.Fatal(err)
	}
	dictionaryObject := object.Object{Kind: object.DictionaryKind, Value: dictionary}

	if err := context.OperandStack.Push(dictionaryObject); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("length", context); err != nil {
		t.Fatal(err)
	}
	length, err := context.OperandStack.Peek(0)
	if err != nil || length.Value != int64(1) {
		t.Fatalf("length = %#v, err=%v", length, err)
	}
	_, _ = context.OperandStack.Pop()

	if err := context.OperandStack.Push(dictionaryObject); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("maxlength", context); err != nil {
		t.Fatal(err)
	}
	maxLength, err := context.OperandStack.Peek(0)
	if err != nil || maxLength.Value != int64(3) {
		t.Fatalf("maxlength = %#v, err=%v", maxLength, err)
	}
	_, _ = context.OperandStack.Pop()

	for _, test := range []struct {
		name string
		key  object.Object
		want bool
	}{
		{"present", key, true},
		{"missing", missing, false},
	} {
		t.Run("known-"+test.name, func(t *testing.T) {
			if err := context.OperandStack.Push(dictionaryObject); err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(test.key); err != nil {
				t.Fatal(err)
			}
			if err := registry.Execute("known", context); err != nil {
				t.Fatal(err)
			}
			got, err := context.OperandStack.Peek(0)
			if err != nil || got.Value != test.want {
				t.Fatalf("known result = %#v, err=%v; want %v", got, err, test.want)
			}
			_, _ = context.OperandStack.Pop()
		})
	}

	if err := context.DictionaryStack.Push(dictionary); err != nil {
		t.Fatal(err)
	}
	for _, test := range []struct {
		name string
		key  object.Object
		want bool
	}{
		{"present", key, true},
		{"missing", missing, false},
	} {
		t.Run("where-"+test.name, func(t *testing.T) {
			if err := context.OperandStack.Push(test.key); err != nil {
				t.Fatal(err)
			}
			if err := registry.Execute("where", context); err != nil {
				t.Fatal(err)
			}
			found, err := context.OperandStack.Peek(0)
			if err != nil || found.Value != test.want {
				t.Fatalf("where found = %#v, err=%v", found, err)
			}
			_, _ = context.OperandStack.Pop()
			if test.want {
				dictResult, err := context.OperandStack.Peek(0)
				if err != nil || dictResult.Value != dictionary {
					t.Fatalf("where dictionary = %#v, err=%v", dictResult, err)
				}
				_, _ = context.OperandStack.Pop()
			}
		})
	}
}

func TestDictionaryIntrospectionPreservesOperandsOnAccessFailure(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(4, 4, 40)
	if err != nil {
		t.Fatal(err)
	}
	dictionary, _ := object.NewDictionary(1)
	key := object.Object{Kind: object.LiteralNameKind, Value: "key"}
	_ = dictionary.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(1)})
	if err := dictionary.SetAccess(object.ExecuteOnly); err != nil {
		t.Fatal(err)
	}
	dictionaryObject := object.Object{Kind: object.DictionaryKind, Value: dictionary}
	for _, operator := range []string{"known"} {
		if err := context.OperandStack.Push(dictionaryObject); err != nil {
			t.Fatal(err)
		}
		if err := context.OperandStack.Push(key); err != nil {
			t.Fatal(err)
		}
		if err := registry.Execute(operator, context); err == nil {
			t.Fatalf("%s accepted execute-only dictionary", operator)
		}
		if context.OperandStack.Len() != 2 {
			t.Fatalf("%s access failure consumed operands", operator)
		}
		_, _ = context.OperandStack.Pop()
		_, _ = context.OperandStack.Pop()
	}
	if err := context.DictionaryStack.Push(dictionary); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(key); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("where", context); err == nil {
		t.Fatal("where accepted execute-only dictionary")
	}
	if context.OperandStack.Len() != 1 {
		t.Fatal("where access failure consumed key")
	}
}

func TestDictionaryGetPutUndefFailuresPreserveOperandsAndEntries(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name     string
		operator string
		access   object.Access
		key      object.Object
		capacity int
	}{
		{"get execute-only", "get", object.ExecuteOnly, object.Object{Kind: object.LiteralNameKind, Value: "k"}, 1},
		{"put read-only", "put", object.ReadOnly, object.Object{Kind: object.LiteralNameKind, Value: "new"}, 1},
		{"put capacity", "put", object.ReadWrite, object.Object{Kind: object.LiteralNameKind, Value: "new"}, 1},
		{"undef read-only", "undef", object.ReadOnly, object.Object{Kind: object.LiteralNameKind, Value: "k"}, 1},
		{"undef unsupported key", "undef", object.ReadWrite, object.Object{Kind: object.ArrayKind, Value: nil}, 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, err := NewExecutionContext(6, 6, 40)
			if err != nil {
				t.Fatal(err)
			}
			dictionary, _ := object.NewDictionary(test.capacity)
			existing := object.Object{Kind: object.LiteralNameKind, Value: "k"}
			if err := dictionary.Put(existing, object.Object{Kind: object.IntegerKind, Value: int64(7)}); err != nil {
				t.Fatal(err)
			}
			if err := dictionary.SetAccess(test.access); err != nil {
				t.Fatal(err)
			}
			dictObject := object.Object{Kind: object.DictionaryKind, Value: dictionary}
			if test.operator == "get" || test.operator == "undef" {
				if err := context.OperandStack.Push(dictObject); err != nil {
					t.Fatal(err)
				}
				if err := context.OperandStack.Push(test.key); err != nil {
					t.Fatal(err)
				}
			} else {
				if err := context.OperandStack.Push(dictObject); err != nil {
					t.Fatal(err)
				}
				if err := context.OperandStack.Push(test.key); err != nil {
					t.Fatal(err)
				}
				if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(9)}); err != nil {
					t.Fatal(err)
				}
			}
			beforeStack := append([]object.Object(nil), context.OperandStack.values...)
			beforeEntries := dictionary.Entries()
			if err := registry.Execute(test.operator, context); err == nil {
				t.Fatalf("%s unexpectedly succeeded", test.operator)
			}
			if !reflect.DeepEqual(context.OperandStack.values, beforeStack) {
				t.Fatalf("%s changed operand stack on failure", test.operator)
			}
			if !reflect.DeepEqual(dictionary.Entries(), beforeEntries) {
				t.Fatalf("%s changed dictionary on failure", test.operator)
			}
		})
	}
}

func TestDictionaryUndefThenPutReusesCapacityThroughOperators(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(6, 6, 40)
	if err != nil {
		t.Fatal(err)
	}
	dictionary, _ := object.NewDictionary(1)
	oldKey := object.Object{Kind: object.LiteralNameKind, Value: "old"}
	newKey := object.Object{Kind: object.LiteralNameKind, Value: "new"}
	_ = dictionary.Put(oldKey, object.Object{Kind: object.IntegerKind, Value: int64(1)})
	dictObject := object.Object{Kind: object.DictionaryKind, Value: dictionary}
	_ = context.OperandStack.Push(dictObject)
	_ = context.OperandStack.Push(oldKey)
	if err := registry.Execute("undef", context); err != nil {
		t.Fatal(err)
	}
	if context.OperandStack.Len() != 0 || dictionary.Len() != 0 {
		t.Fatal("undef did not remove key and consume operands")
	}
	_ = context.OperandStack.Push(dictObject)
	_ = context.OperandStack.Push(newKey)
	_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(2)})
	if err := registry.Execute("put", context); err != nil {
		t.Fatalf("put after undef: %v", err)
	}
	if context.OperandStack.Len() != 0 {
		t.Fatal("put did not consume operands")
	}
	if got, found, err := dictionary.Get(newKey); err != nil || !found || got.Value != int64(2) {
		t.Fatalf("reinserted value=%#v found=%v err=%v", got, found, err)
	}
}

func TestDictionaryCopyOperatorAccessFailuresAreAtomic(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, test := range []struct {
		name              string
		sourceAccess      object.Access
		destinationAccess object.Access
	}{
		{"unreadable source", object.ExecuteOnly, object.ReadWrite},
		{"unwritable destination", object.ReadWrite, object.ReadOnly},
		{"inaccessible source", object.NoAccess, object.ReadWrite},
		{"inaccessible destination", object.ReadWrite, object.NoAccess},
	} {
		t.Run(test.name, func(t *testing.T) {
			context, err := NewExecutionContext(4, 4, 40)
			if err != nil {
				t.Fatal(err)
			}
			source, _ := object.NewDictionary(1)
			destination, _ := object.NewDictionary(2)
			sourceKey := object.Object{Kind: object.LiteralNameKind, Value: "source"}
			keepKey := object.Object{Kind: object.LiteralNameKind, Value: "keep"}
			_ = source.Put(sourceKey, object.Object{Kind: object.IntegerKind, Value: int64(10)})
			_ = destination.Put(keepKey, object.Object{Kind: object.IntegerKind, Value: int64(1)})
			_ = source.SetAccess(test.sourceAccess)
			_ = destination.SetAccess(test.destinationAccess)
			sourceObject := object.Object{Kind: object.DictionaryKind, Value: source}
			destinationObject := object.Object{Kind: object.DictionaryKind, Value: destination}
			_ = context.OperandStack.Push(sourceObject)
			_ = context.OperandStack.Push(destinationObject)
			before := append([]object.Object(nil), context.OperandStack.values...)
			beforeEntries := destination.Entries()
			if err := registry.Execute("copy", context); err == nil {
				t.Fatal("copy unexpectedly succeeded")
			}
			if !reflect.DeepEqual(context.OperandStack.values, before) {
				t.Fatal("copy failure changed operand stack")
			}
			if !reflect.DeepEqual(destination.Entries(), beforeEntries) {
				t.Fatal("copy failure changed destination")
			}
		})
	}
}

func TestInterpreterDictionaryLookupLoadWhereStoreShareNestedScope(t *testing.T) {
	context, err := NewExecutionContext(16, 6, 100)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}

	key := object.Object{Kind: object.LiteralNameKind, Value: "scope_value"}
	inner, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	innerObject := object.Object{Kind: object.DictionaryKind, Value: inner}
	executable := func(name string) object.Object {
		return object.Object{Kind: object.NameKind, Value: name, Executable: true}
	}
	program := &object.Program{Objects: []object.Object{
		key,
		{Kind: object.IntegerKind, Value: int64(10)},
		executable("def"),
		innerObject,
		executable("begin"),
		key,
		{Kind: object.IntegerKind, Value: int64(20)},
		executable("def"),
		{Kind: object.NameKind, Value: "scope_value", Executable: true},
		key,
		executable("load"),
		key,
		executable("where"),
		key,
		{Kind: object.IntegerKind, Value: int64(30)},
		executable("store"),
		executable("end"),
		{Kind: object.NameKind, Value: "scope_value", Executable: true},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute: %v", err)
	}

	if got := context.OperandStack.Len(); got != 5 {
		t.Fatalf("operand stack length = %d, want 5", got)
	}
	outerValue, _ := context.OperandStack.At(4)
	if outerValue.Kind != object.IntegerKind || outerValue.Value != int64(10) {
		t.Fatalf("outer executable lookup after end = %#v, want 10", outerValue)
	}
	whereResult, _ := context.OperandStack.At(3)
	whereDictionary, _ := context.OperandStack.At(2)
	if whereResult.Kind != object.BooleanKind || whereResult.Value != true || whereDictionary.Kind != object.DictionaryKind || whereDictionary.Value != inner {
		t.Fatalf("where result = %#v, dictionary = %#v; want inner dictionary and true", whereResult, whereDictionary)
	}
	loadValue, _ := context.OperandStack.At(1)
	innerExecutableValue, _ := context.OperandStack.At(0)
	for label, value := range map[string]object.Object{"load": loadValue, "executable name": innerExecutableValue} {
		if value.Kind != object.IntegerKind || value.Value != int64(20) {
			t.Fatalf("%s in nested scope = %#v, want 20", label, value)
		}
	}
	if got, found, err := inner.Get(key); err != nil || !found || got.Kind != object.IntegerKind || got.Value != int64(30) {
		t.Fatalf("store did not update nearest inner definition: %#v found=%v err=%v", got, found, err)
	}
	if got, found, err := context.UserDictionary.Get(key); err != nil || !found || got.Kind != object.IntegerKind || got.Value != int64(10) {
		t.Fatalf("store modified outer definition: %#v found=%v err=%v", got, found, err)
	}
	if context.DictionaryStack.Len() != 2 {
		t.Fatalf("dictionary stack depth after end = %d, want 2", context.DictionaryStack.Len())
	}
}

func TestDictionaryLookupOperatorsRejectIncompleteContextsAtomically(t *testing.T) {
	key := object.Object{Kind: object.LiteralNameKind, Value: "lookup_key"}
	operators := []struct {
		name string
		call func(*ExecutionContext) error
	}{
		{"load", operatorLoad},
		{"where", operatorWhere},
	}
	cases := []struct {
		name        string
		build       func(*testing.T) *ExecutionContext
		wantOperand bool
	}{
		{
			name:  "nil execution context",
			build: func(*testing.T) *ExecutionContext { return nil },
		},
		{
			name: "missing operand stack",
			build: func(t *testing.T) *ExecutionContext {
				dictionaries, err := NewDictionaryStack(2)
				if err != nil {
					t.Fatal(err)
				}
				return &ExecutionContext{DictionaryStack: dictionaries}
			},
		},
		{
			name:        "missing dictionary stack",
			wantOperand: true,
			build: func(t *testing.T) *ExecutionContext {
				operands, err := NewOperandStack(2)
				if err != nil {
					t.Fatal(err)
				}
				if err := operands.Push(key); err != nil {
					t.Fatal(err)
				}
				return &ExecutionContext{OperandStack: operands}
			},
		},
		{
			name:        "malformed dictionary stack",
			wantOperand: true,
			build: func(t *testing.T) *ExecutionContext {
				context, err := NewExecutionContext(2, 2, 10)
				if err != nil {
					t.Fatal(err)
				}
				if err := context.OperandStack.Push(key); err != nil {
					t.Fatal(err)
				}
				context.DictionaryStack.values = append(context.DictionaryStack.values, nil)
				return context
			},
		},
	}
	for _, operator := range operators {
		for _, test := range cases {
			t.Run(operator.name+"/"+test.name, func(t *testing.T) {
				context := test.build(t)
				if err := operator.call(context); err == nil {
					t.Fatal("lookup operator accepted an incomplete execution context")
				}
				if test.wantOperand {
					if got := context.OperandStack.Len(); got != 1 {
						t.Fatalf("operand stack length = %d, want 1 after failure", got)
					}
					got, err := context.OperandStack.Peek(0)
					if err != nil || !reflect.DeepEqual(got, key) {
						t.Fatalf("operand after failure = %#v, err=%v; want original key %#v", got, err, key)
					}
				}
			})
		}
	}
}

func TestSystemAndUserDictionaryOperatorsRejectIncompleteContextsAtomically(t *testing.T) {
	operators := []struct {
		name          string
		call          func(*ExecutionContext) error
		setDictionary func(*ExecutionContext, *object.Dictionary)
	}{
		{"systemdict", operatorSystemDict, func(c *ExecutionContext, d *object.Dictionary) { c.SystemDictionary = d }},
		{"userdict", operatorUserDict, func(c *ExecutionContext, d *object.Dictionary) { c.UserDictionary = d }},
	}
	for _, operator := range operators {
		t.Run(operator.name, func(t *testing.T) {
			t.Run("nil execution context", func(t *testing.T) {
				if err := operator.call(nil); err == nil {
					t.Fatal("operator accepted nil execution context")
				}
			})
			t.Run("missing operand stack", func(t *testing.T) {
				context := &ExecutionContext{}
				dictionary, err := object.NewDictionary(1)
				if err != nil {
					t.Fatal(err)
				}
				operator.setDictionary(context, dictionary)
				if err := operator.call(context); err == nil {
					t.Fatal("operator accepted missing operand stack")
				}
			})
			t.Run("uninitialized dictionary", func(t *testing.T) {
				context, err := NewExecutionContext(2, 2, 10)
				if err != nil {
					t.Fatal(err)
				}
				if err := operator.call(context); err == nil {
					t.Fatal("operator accepted uninitialized dictionary")
				}
				if got := context.OperandStack.Len(); got != 0 {
					t.Fatalf("operand stack length = %d after failure, want 0", got)
				}
			})
			t.Run("operand stack overflow preserves existing value", func(t *testing.T) {
				context, err := NewExecutionContext(1, 2, 10)
				if err != nil {
					t.Fatal(err)
				}
				dictionary, err := object.NewDictionary(1)
				if err != nil {
					t.Fatal(err)
				}
				operator.setDictionary(context, dictionary)
				sentinel := object.Object{Kind: object.IntegerKind, Value: int64(73)}
				if err := context.OperandStack.Push(sentinel); err != nil {
					t.Fatal(err)
				}
				if err := operator.call(context); !errors.Is(err, ErrStackOverflow) {
					t.Fatalf("operator error = %v, want ErrStackOverflow", err)
				}
				if got := context.OperandStack.Len(); got != 1 {
					t.Fatalf("operand stack length = %d after overflow, want 1", got)
				}
				got, err := context.OperandStack.Peek(0)
				if err != nil || !reflect.DeepEqual(got, sentinel) {
					t.Fatalf("operand after overflow = %#v, err=%v; want %#v", got, err, sentinel)
				}
			})
			t.Run("pushes original dictionary identity", func(t *testing.T) {
				context, err := NewExecutionContext(1, 2, 10)
				if err != nil {
					t.Fatal(err)
				}
				dictionary, err := object.NewDictionary(1)
				if err != nil {
					t.Fatal(err)
				}
				operator.setDictionary(context, dictionary)
				if err := operator.call(context); err != nil {
					t.Fatalf("operator: %v", err)
				}
				got, err := context.OperandStack.Peek(0)
				if err != nil || got.Kind != object.DictionaryKind || got.Value != dictionary {
					t.Fatalf("dictionary result = %#v, err=%v; want original dictionary %p", got, err, dictionary)
				}
			})
		})
	}
}

func TestOperatorRegistryZeroValueAndSystemDictionarySnapshotConsistency(t *testing.T) {
	t.Run("zero-value registry supports registration", func(t *testing.T) {
		var registry OperatorRegistry
		called := false
		if err := registry.Register("zero-value-probe", func(*ExecutionContext) error {
			called = true
			return nil
		}); err != nil {
			t.Fatalf("Register on zero-value registry: %v", err)
		}
		if !registry.Has("zero-value-probe") {
			t.Fatal("zero-value registry did not retain registered operator")
		}
		context, err := NewExecutionContext(1, 1, 5)
		if err != nil {
			t.Fatal(err)
		}
		if err := registry.Execute("zero-value-probe", context); err != nil {
			t.Fatalf("Execute registered operator: %v", err)
		}
		if !called {
			t.Fatal("registered operator was not invoked")
		}
		if err := registry.Register("zero-value-probe", func(*ExecutionContext) error { return nil }); err == nil {
			t.Fatal("duplicate registration succeeded")
		}
	})

	t.Run("systemdict is an exact registry snapshot", func(t *testing.T) {
		registry := NewStandardOperatorRegistry()
		if err := registry.Register("increment-294-probe", func(*ExecutionContext) error { return nil }); err != nil {
			t.Fatal(err)
		}
		context, err := NewExecutionContext(2, 4, 20)
		if err != nil {
			t.Fatal(err)
		}
		if err := context.InitializeDictionaries(registry); err != nil {
			t.Fatalf("InitializeDictionaries: %v", err)
		}

		names := registry.Names()
		if got := context.SystemDictionary.Len(); got != len(names) {
			t.Fatalf("systemdict length = %d, registry names = %d", got, len(names))
		}
		for _, name := range names {
			key := object.Object{Kind: object.LiteralNameKind, Value: name}
			value, found, err := context.SystemDictionary.Get(key)
			if err != nil || !found {
				t.Fatalf("systemdict missing registry operator %q: found=%v err=%v", name, found, err)
			}
			if value.Kind != object.OperatorKind || value.Value != name {
				t.Fatalf("systemdict[%q] = %#v, want operator object named %q", name, value, name)
			}
		}

		if err := registry.Register("late-increment-294-probe", func(*ExecutionContext) error { return nil }); err != nil {
			t.Fatal(err)
		}
		lateKey := object.Object{Kind: object.LiteralNameKind, Value: "late-increment-294-probe"}
		if _, found, err := context.SystemDictionary.Get(lateKey); err != nil || found {
			t.Fatalf("existing systemdict changed after registry mutation: found=%v err=%v", found, err)
		}

		fresh, err := NewExecutionContext(2, 4, 20)
		if err != nil {
			t.Fatal(err)
		}
		if err := fresh.InitializeDictionaries(registry); err != nil {
			t.Fatalf("initialize fresh context after registry mutation: %v", err)
		}
		if value, found, err := fresh.SystemDictionary.Get(lateKey); err != nil || !found || value.Kind != object.OperatorKind || value.Value != "late-increment-294-probe" {
			t.Fatalf("fresh systemdict late operator = %#v found=%v err=%v", value, found, err)
		}
	})
}

func TestStandardOperatorRegistryCheckedConstructionAndBootstrapRejections(t *testing.T) {
	registry, err := NewStandardOperatorRegistryWithError()
	if err != nil {
		t.Fatalf("NewStandardOperatorRegistryWithError: %v", err)
	}
	if got := len(registry.Names()); got != 93 {
		t.Fatalf("standard registry operator count = %d, want 93", got)
	}
	for _, name := range []string{
		"dup", "add", "dict", "def", "load", "store", "systemdict",
		"userdict", "exec", "if", "ifelse", "repeat", "loop",
		"array", "get", "put", "search", "eq", "bitshift", "sqrt", "atan", "exp", "rand", "srand", "rrand",
		"readonly", "noaccess", "cvi", "cvr", "cvn",
	} {
		if !registry.Has(name) {
			t.Errorf("standard registry is missing %q", name)
		}
	}

	t.Run("invalid bootstrap prerequisites preserve context", func(t *testing.T) {
		tests := []struct {
			name        string
			makeContext func(*testing.T) *ExecutionContext
		}{
			{
				name: "dictionary stack too small",
				makeContext: func(t *testing.T) *ExecutionContext {
					context, err := NewExecutionContext(2, 1, 10)
					if err != nil {
						t.Fatal(err)
					}
					return context
				},
			},
			{
				name: "non-empty dictionary stack",
				makeContext: func(t *testing.T) *ExecutionContext {
					context, err := NewExecutionContext(2, 3, 10)
					if err != nil {
						t.Fatal(err)
					}
					sentinel, err := object.NewDictionary(0)
					if err != nil {
						t.Fatal(err)
					}
					if err := context.DictionaryStack.Push(sentinel); err != nil {
						t.Fatal(err)
					}
					return context
				},
			},
		}
		for _, test := range tests {
			t.Run(test.name, func(t *testing.T) {
				context := test.makeContext(t)
				var before []*object.Dictionary
				if context.DictionaryStack.values != nil {
					before = append([]*object.Dictionary{}, context.DictionaryStack.values...)
				}
				if err := context.InitializeDictionaries(registry); err == nil {
					t.Fatal("InitializeDictionaries unexpectedly succeeded")
				}
				if !reflect.DeepEqual(context.DictionaryStack.values, before) {
					t.Fatalf("dictionary stack changed on rejected initialization: got %#v, want %#v", context.DictionaryStack.values, before)
				}
				if context.SystemDictionary != nil || context.UserDictionary != nil {
					t.Fatal("dictionary metadata changed on rejected initialization")
				}
			})
		}
	})
}

func TestInterpretersSharingRegistryKeepExecutionStateIsolated(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	firstContext, err := NewExecutionContext(16, 4, 100)
	if err != nil {
		t.Fatal(err)
	}
	secondContext, err := NewExecutionContext(16, 4, 100)
	if err != nil {
		t.Fatal(err)
	}

	first, err := NewInterpreter(firstContext, registry, 16)
	if err != nil {
		t.Fatalf("create first interpreter: %v", err)
	}
	second, err := NewInterpreter(secondContext, registry, 16)
	if err != nil {
		t.Fatalf("create second interpreter: %v", err)
	}

	if first.Operators != second.Operators || first.Operators != registry {
		t.Fatal("interpreters did not retain the shared operator registry")
	}
	if first.ExecutionStack == second.ExecutionStack {
		t.Fatal("interpreters unexpectedly share an execution stack")
	}
	if firstContext.SystemDictionary == secondContext.SystemDictionary ||
		firstContext.UserDictionary == secondContext.UserDictionary {
		t.Fatal("execution contexts unexpectedly share permanent dictionaries")
	}

	define := func(interpreter *Interpreter, value int64) {
		t.Helper()
		err := interpreter.Execute(&object.Program{Objects: []object.Object{
			{Kind: object.LiteralNameKind, Value: "interpreter_local_value"},
			{Kind: object.IntegerKind, Value: value},
			{Kind: object.NameKind, Value: "def", Executable: true},
		}})
		if err != nil {
			t.Fatalf("define interpreter-local value %d: %v", value, err)
		}
	}
	define(first, 11)

	if err := second.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.NameKind, Value: "interpreter_local_value", Executable: true},
	}}); !errors.Is(err, ErrUndefinedName) {
		t.Fatalf("second interpreter resolved first interpreter's definition: %v", err)
	}
	if secondContext.OperandStack.Len() != 0 {
		t.Fatalf("second operand stack changed after isolated lookup failure: %d", secondContext.OperandStack.Len())
	}

	define(second, 22)
	for _, test := range []struct {
		name        string
		interpreter *Interpreter
		context     *ExecutionContext
		want        int64
	}{
		{name: "first", interpreter: first, context: firstContext, want: 11},
		{name: "second", interpreter: second, context: secondContext, want: 22},
	} {
		t.Run(test.name, func(t *testing.T) {
			if err := test.interpreter.Execute(&object.Program{Objects: []object.Object{
				{Kind: object.NameKind, Value: "interpreter_local_value", Executable: true},
				{Kind: object.IntegerKind, Value: int64(1)},
				{Kind: object.NameKind, Value: "add", Executable: true},
			}}); err != nil {
				t.Fatalf("execute local lookup and arithmetic: %v", err)
			}
			got, err := test.context.OperandStack.Pop()
			if err != nil || got.Kind != object.IntegerKind || got.Value != test.want+1 {
				t.Fatalf("local result = %#v, %v; want %d", got, err, test.want+1)
			}
			if test.interpreter.ExecutionStack.Len() != 0 {
				t.Fatalf("execution stack not cleared: %d", test.interpreter.ExecutionStack.Len())
			}
			if test.context.ExecutionStack != nil {
				t.Fatal("context retained interpreter execution stack after Execute")
			}
		})
	}
}

func TestNewInterpreterRejectsMalformedExecutionContextAtomically(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name    string
		prepare func(*testing.T, *ExecutionContext)
	}{
		{
			name: "nil operand stack with custom dictionary",
			prepare: func(t *testing.T, context *ExecutionContext) {
				dictionary, err := object.NewDictionary(1)
				if err != nil {
					t.Fatal(err)
				}
				if err := context.DictionaryStack.Push(dictionary); err != nil {
					t.Fatal(err)
				}
				context.OperandStack = nil
			},
		},
		{
			name: "nil dictionary entry",
			prepare: func(t *testing.T, context *ExecutionContext) {
				dictionary, err := object.NewDictionary(1)
				if err != nil {
					t.Fatal(err)
				}
				if err := context.DictionaryStack.Push(dictionary); err != nil {
					t.Fatal(err)
				}
				context.DictionaryStack.values[0] = nil
			},
		},
		{
			name: "incomplete permanent dictionary metadata",
			prepare: func(t *testing.T, context *ExecutionContext) {
				if err := context.InitializeDictionaries(registry); err != nil {
					t.Fatal(err)
				}
				context.SystemDictionary = nil
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, err := NewExecutionContext(8, 4, 30)
			if err != nil {
				t.Fatal(err)
			}
			previous, err := NewExecutionStack(2)
			if err != nil {
				t.Fatal(err)
			}
			context.ExecutionStack = previous
			test.prepare(t, context)

			entriesBefore := append([]*object.Dictionary(nil), context.DictionaryStack.values...)
			systemBefore, userBefore := context.SystemDictionary, context.UserDictionary
			if interpreter, err := NewInterpreter(context, registry, 8); err == nil {
				t.Fatalf("NewInterpreter unexpectedly succeeded: %#v", interpreter)
			}
			if !reflect.DeepEqual(context.DictionaryStack.values, entriesBefore) {
				t.Fatalf("dictionary entries changed after rejected construction: got %#v, want %#v", context.DictionaryStack.values, entriesBefore)
			}
			if context.SystemDictionary != systemBefore || context.UserDictionary != userBefore {
				t.Fatal("permanent dictionary metadata changed after rejected construction")
			}
			if context.ExecutionStack != previous {
				t.Fatal("context execution-stack pointer changed after rejected construction")
			}
		})
	}
}

func TestExecutePreflightAndCoreStackPointerIntegrity(t *testing.T) {
	t.Run("reject malformed context before attaching execution stack", func(t *testing.T) {
		registry := NewStandardOperatorRegistry()
		context, err := NewExecutionContext(8, 4, 20)
		if err != nil {
			t.Fatal(err)
		}
		interpreter, err := NewInterpreter(context, registry, 8)
		if err != nil {
			t.Fatal(err)
		}
		previous, err := NewExecutionStack(2)
		if err != nil {
			t.Fatal(err)
		}
		context.ExecutionStack = previous
		operands := context.OperandStack
		context.OperandStack = nil

		err = interpreter.Execute(&object.Program{})
		if err == nil {
			t.Fatal("Execute unexpectedly accepted a nil operand stack")
		}
		if context.OperandStack != nil {
			t.Fatal("preflight unexpectedly replaced the nil operand stack")
		}
		if context.ExecutionStack != previous {
			t.Fatal("preflight changed the pre-existing execution-stack pointer")
		}
		if interpreter.ExecutionStack.Len() != 0 {
			t.Fatalf("execution stack changed during preflight: %d", interpreter.ExecutionStack.Len())
		}
		context.OperandStack = operands
	})

	t.Run("restore replaced stack pointers and allow subsequent execution", func(t *testing.T) {
		registry := NewOperatorRegistry()
		if err := registry.Register("replace-context-stacks", func(context *ExecutionContext) error {
			operands, err := NewOperandStack(8)
			if err != nil {
				return err
			}
			dictionaries, err := NewDictionaryStack(8)
			if err != nil {
				return err
			}
			execution, err := NewExecutionStack(8)
			if err != nil {
				return err
			}
			context.OperandStack = operands
			context.DictionaryStack = dictionaries
			context.ExecutionStack = execution
			return nil
		}); err != nil {
			t.Fatal(err)
		}

		context, err := NewExecutionContext(8, 4, 30)
		if err != nil {
			t.Fatal(err)
		}
		interpreter, err := NewInterpreter(context, registry, 8)
		if err != nil {
			t.Fatal(err)
		}
		originalOperands := context.OperandStack
		originalDictionaries := context.DictionaryStack
		originalSystem, originalUser := context.SystemDictionary, context.UserDictionary

		err = interpreter.Execute(&object.Program{Objects: []object.Object{
			{Kind: object.OperatorKind, Value: "replace-context-stacks"},
		}})
		if err == nil || err.Error() != "vm: operator replaced an execution context stack" {
			t.Fatalf("Execute error = %v, want context-stack integrity error", err)
		}
		if context.OperandStack != originalOperands {
			t.Fatal("operand-stack pointer was not restored")
		}
		if context.DictionaryStack != originalDictionaries {
			t.Fatal("dictionary-stack pointer was not restored")
		}
		if context.ExecutionStack != nil {
			t.Fatal("execution-stack pointer was not restored to its previous value")
		}
		if context.SystemDictionary != originalSystem || context.UserDictionary != originalUser {
			t.Fatal("permanent dictionary metadata changed during rejected pointer replacement")
		}
		if interpreter.ExecutionStack.Len() != 0 {
			t.Fatalf("execution stack was not cleared: %d", interpreter.ExecutionStack.Len())
		}

		if err := interpreter.Execute(&object.Program{Objects: []object.Object{
			{Kind: object.IntegerKind, Value: int64(42)},
		}}); err != nil {
			t.Fatalf("reuse interpreter after pointer-integrity failure: %v", err)
		}
		got, err := originalOperands.Pop()
		if err != nil || got.Kind != object.IntegerKind || got.Value != int64(42) {
			t.Fatalf("subsequent execution result = %#v, %v; want integer 42", got, err)
		}
	})
}

func TestExecuteBudgetExhaustionClearsControlScopesAndRestoresDictionaryStack(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(8, 5, 6)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, registry, 16)
	if err != nil {
		t.Fatal(err)
	}
	baseEntries := append([]*object.Dictionary(nil), context.DictionaryStack.values...)

	program := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.NameKind, Value: "dict", Executable: true},
		{Kind: object.NameKind, Value: "begin", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.ProcedureKind},
		{Kind: object.NameKind, Value: "loop", Executable: true},
	}}
	err = interpreter.Execute(program)
	if !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("loop execution error = %v, want ErrExecutionLimit", err)
	}
	if context.Steps() != 6 || context.RemainingBudget() != 0 {
		t.Fatalf("budget state = steps %d, remaining %d; want 6, 0", context.Steps(), context.RemainingBudget())
	}
	if context.DictionaryStack.Len() != len(baseEntries) {
		t.Fatalf("dictionary stack depth after budget exhaustion = %d, want %d", context.DictionaryStack.Len(), len(baseEntries))
	}
	for index, dictionary := range baseEntries {
		if context.DictionaryStack.values[index] != dictionary {
			t.Fatalf("dictionary stack entry %d was not restored", index)
		}
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("execution stack after budget exhaustion = %d, want 0", interpreter.ExecutionStack.Len())
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained an object after budget exhaustion: %#v", index, value)
		}
	}

	// The execution budget is cumulative, not reset by Execute. A later call
	// must fail deterministically before leaving any pending execution objects.
	err = interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(42)},
	}})
	if !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("Execute after exhausted budget = %v, want ErrExecutionLimit", err)
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("execution stack after exhausted-budget reuse = %d, want 0", interpreter.ExecutionStack.Len())
	}
	if context.DictionaryStack.Len() != len(baseEntries) {
		t.Fatalf("dictionary stack after exhausted-budget reuse = %d, want %d", context.DictionaryStack.Len(), len(baseEntries))
	}
}

func TestStoppedUnwindsActiveLoopAndResumesOutsideScope(t *testing.T) {
	context, err := NewExecutionContext(12, 4, 100)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil {
		t.Fatal(err)
	}

	loopBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.NameKind, Value: "stop", Executable: true},
		{Kind: object.IntegerKind, Value: int64(2)},
	}}
	stoppedBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		loopBody,
		{Kind: object.NameKind, Value: "loop", Executable: true},
		{Kind: object.IntegerKind, Value: int64(3)},
	}}
	program := &object.Program{Objects: []object.Object{
		stoppedBody,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(42)},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatal(err)
	}

	want := []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.BooleanKind, Value: true},
		{Kind: object.IntegerKind, Value: int64(42)},
	}
	if context.OperandStack.Len() != len(want) {
		t.Fatalf("operand depth after stop unwound loop = %d, want %d", context.OperandStack.Len(), len(want))
	}
	for index, expected := range want {
		got, err := context.OperandStack.At(index)
		if err != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d = %#v, %v; want %#v", index, got, err, expected)
		}
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("execution stack retained nested control markers: %d", interpreter.ExecutionStack.Len())
	}
}

func TestExecuteErrorAfterBeginRestoresDictionaryScopeButKeepsCompletedOperands(t *testing.T) {
	context, err := NewExecutionContext(12, 4, 100)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 24)
	if err != nil {
		t.Fatal(err)
	}
	baseEntries := append([]*object.Dictionary(nil), context.DictionaryStack.values...)
	temporary, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}

	program := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(77)},
		{Kind: object.DictionaryKind, Value: temporary},
		{Kind: object.NameKind, Value: "begin", Executable: true},
		{Kind: object.NameKind, Value: "increment-300-undefined-name", Executable: true},
	}}
	err = interpreter.Execute(program)
	if !errors.Is(err, ErrUndefinedName) {
		t.Fatalf("Execute error = %v, want ErrUndefinedName", err)
	}
	if context.DictionaryStack.Len() != len(baseEntries) {
		t.Fatalf("dictionary depth after error = %d, want %d", context.DictionaryStack.Len(), len(baseEntries))
	}
	for index, dictionary := range baseEntries {
		if context.DictionaryStack.values[index] != dictionary {
			t.Fatalf("dictionary entry %d not restored after error", index)
		}
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("operand depth after error = %d, want 1 (completed effects are not transactional)", context.OperandStack.Len())
	}
	got, err := context.OperandStack.Pop()
	if err != nil || got.Kind != object.IntegerKind || got.Value != int64(77) {
		t.Fatalf("preserved operand = %#v, %v; want integer 77", got, err)
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("execution stack after runtime error = %d, want 0", interpreter.ExecutionStack.Len())
	}
	if context.ExecutionStack != nil {
		t.Fatal("context retained interpreter execution stack after runtime error")
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(9)},
	}}); err != nil {
		t.Fatalf("reuse interpreter after dictionary rollback: %v", err)
	}
	if context.DictionaryStack.Len() != len(baseEntries) {
		t.Fatalf("dictionary depth after reuse = %d, want %d", context.DictionaryStack.Len(), len(baseEntries))
	}
	if got, err := context.OperandStack.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(9) {
		t.Fatalf("reused interpreter result = %#v, %v; want integer 9", got, err)
	}
}

func TestExecuteErrorAfterEndRestoresCallerDictionaryScope(t *testing.T) {
	context, err := NewExecutionContext(12, 5, 100)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 24)
	if err != nil {
		t.Fatal(err)
	}

	callerScope, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(callerScope); err != nil {
		t.Fatal(err)
	}
	entriesAtEntry := append([]*object.Dictionary(nil), context.DictionaryStack.values...)
	systemDictionary, userDictionary := context.SystemDictionary, context.UserDictionary

	program := &object.Program{Objects: []object.Object{
		{Kind: object.NameKind, Value: "end", Executable: true},
		{Kind: object.NameKind, Value: "increment-301-undefined-name", Executable: true},
	}}
	err = interpreter.Execute(program)
	if !errors.Is(err, ErrUndefinedName) {
		t.Fatalf("Execute error = %v, want ErrUndefinedName", err)
	}
	if context.DictionaryStack.Len() != len(entriesAtEntry) {
		t.Fatalf("dictionary depth after failed end = %d, want %d", context.DictionaryStack.Len(), len(entriesAtEntry))
	}
	for index, dictionary := range entriesAtEntry {
		if context.DictionaryStack.values[index] != dictionary {
			t.Fatalf("dictionary entry %d not restored after failed end", index)
		}
	}
	if context.DictionaryStack.values[len(entriesAtEntry)-1] != callerScope {
		t.Fatal("caller-owned temporary dictionary was not restored")
	}
	if context.SystemDictionary != systemDictionary || context.UserDictionary != userDictionary {
		t.Fatal("permanent dictionary metadata changed after failed end")
	}
	if interpreter.ExecutionStack.Len() != 0 || context.ExecutionStack != nil {
		t.Fatal("execution stack was not cleaned up after failed end")
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.NameKind, Value: "currentdict", Executable: true},
	}}); err != nil {
		t.Fatalf("reuse interpreter after failed end: %v", err)
	}
	got, err := context.OperandStack.Pop()
	if err != nil || got.Kind != object.DictionaryKind || got.Value != callerScope {
		t.Fatalf("currentdict after rollback = %#v, %v; want caller scope", got, err)
	}
	if context.DictionaryStack.Len() != len(entriesAtEntry) {
		t.Fatalf("dictionary depth after interpreter reuse = %d, want %d", context.DictionaryStack.Len(), len(entriesAtEntry))
	}
}

func TestExecutePreflightPreservesPendingExecutionWork(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 20)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 8)
	if err != nil {
		t.Fatal(err)
	}

	pending := object.Object{Kind: object.IntegerKind, Value: int64(73)}
	if err := interpreter.ExecutionStack.Push(pending); err != nil {
		t.Fatal(err)
	}
	previousExecutionStack := context.ExecutionStack

	err = interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(99)},
	}})
	if err == nil || err.Error() != "vm: execution stack is not empty" {
		t.Fatalf("Execute with pending work error = %v, want non-empty execution-stack rejection", err)
	}
	if interpreter.ExecutionStack.Len() != 1 {
		t.Fatalf("pending execution depth after preflight rejection = %d, want 1", interpreter.ExecutionStack.Len())
	}
	got, err := interpreter.ExecutionStack.Pop()
	if err != nil || got.Kind != pending.Kind || got.Value != pending.Value {
		t.Fatalf("pending execution object after rejection = %#v, %v; want %#v", got, err, pending)
	}
	if context.ExecutionStack != previousExecutionStack {
		t.Fatal("preflight rejection changed the context execution-stack pointer")
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("operand stack changed during preflight rejection: depth %d", context.OperandStack.Len())
	}

	// The caller owns pending work rejected before execution starts and clears
	// it explicitly; the interpreter can then execute a fresh program.
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(99)},
	}}); err != nil {
		t.Fatalf("Execute after caller cleanup: %v", err)
	}
	result, err := context.OperandStack.Pop()
	if err != nil || result.Kind != object.IntegerKind || result.Value != int64(99) {
		t.Fatalf("execution result after preflight rejection = %#v, %v; want integer 99", result, err)
	}
	if interpreter.ExecutionStack.Len() != 0 || context.ExecutionStack != previousExecutionStack {
		t.Fatal("interpreter execution state was not clean after reuse")
	}
}

func TestDictionaryScopeRemovalClearsBackingSlots(t *testing.T) {
	for _, operation := range []string{"end", "cleardictstack"} {
		t.Run(operation, func(t *testing.T) {
			registry := NewStandardOperatorRegistry()
			context, err := NewExecutionContext(4, 8, 30)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.InitializeDictionaries(registry); err != nil {
				t.Fatal(err)
			}
			system, user := context.SystemDictionary, context.UserDictionary

			temporary := make([]*object.Dictionary, 2)
			for index := range temporary {
				temporary[index], err = object.NewDictionary(1)
				if err != nil {
					t.Fatal(err)
				}
				if err := context.DictionaryStack.Push(temporary[index]); err != nil {
					t.Fatal(err)
				}
			}
			backing := context.DictionaryStack.values[:cap(context.DictionaryStack.values)]
			sentinel := object.Object{Kind: object.IntegerKind, Value: int64(303)}
			if err := context.OperandStack.Push(sentinel); err != nil {
				t.Fatal(err)
			}

			if err := registry.Execute(operation, context); err != nil {
				t.Fatalf("%s: %v", operation, err)
			}

			want := []*object.Dictionary{system}
			if operation == "end" {
				want = []*object.Dictionary{system, user, temporary[0]}
			}
			if context.DictionaryStack.Len() != len(want) {
				t.Fatalf("%s dictionary depth = %d, want %d", operation, context.DictionaryStack.Len(), len(want))
			}
			for index, dictionary := range want {
				if context.DictionaryStack.values[index] != dictionary {
					t.Fatalf("%s retained dictionary %d = %p, want %p", operation, index, context.DictionaryStack.values[index], dictionary)
				}
				if backing[index] != dictionary {
					t.Fatalf("%s backing slot %d = %p, want %p", operation, index, backing[index], dictionary)
				}
			}
			for index := len(want); index < len(backing); index++ {
				if backing[index] != nil {
					t.Fatalf("%s retained discarded dictionary reference in backing slot %d: %p", operation, index, backing[index])
				}
			}
			if context.SystemDictionary != system || context.UserDictionary != user {
				t.Fatalf("%s changed permanent dictionary metadata", operation)
			}
			if got, err := context.OperandStack.Peek(0); err != nil || got.Kind != sentinel.Kind || got.Value != sentinel.Value {
				t.Fatalf("%s changed unrelated operand: %#v, %v", operation, got, err)
			}
			if context.OperandStack.Len() != 1 {
				t.Fatalf("%s changed operand stack depth to %d", operation, context.OperandStack.Len())
			}
		})
	}
}

func TestInterpreterRejectsReentrantExecuteWithoutDisturbingOuterWork(t *testing.T) {
	var interpreter *Interpreter
	registry := NewOperatorRegistry()
	if err := registry.Register("increment-304-attempt-reentrant-execute", func(context *ExecutionContext) error {
		outerStack := interpreter.ExecutionStack
		if context.ExecutionStack != outerStack {
			t.Fatal("outer execution stack is not attached while custom operator runs")
		}
		if outerStack.Len() != 1 {
			t.Fatalf("outer pending execution depth before nested Execute = %d, want 1", outerStack.Len())
		}
		pending := outerStack.values[0]
		if pending.Kind != object.IntegerKind || pending.Value != int64(2) {
			t.Fatalf("outer pending object before nested Execute = %#v, want integer 2", pending)
		}

		err := interpreter.Execute(&object.Program{Objects: []object.Object{
			{Kind: object.IntegerKind, Value: int64(99)},
		}})
		if err == nil || err.Error() != "vm: execution already in progress" {
			return fmt.Errorf("nested Execute error = %v, want shared execution-guard rejection", err)
		}
		if context.ExecutionStack != outerStack {
			return fmt.Errorf("nested Execute changed the outer context execution-stack pointer")
		}
		if outerStack.Len() != 1 || outerStack.values[0].Kind != pending.Kind || outerStack.values[0].Value != pending.Value {
			return fmt.Errorf("nested Execute changed pending outer work: %#v", outerStack.values)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	context, err := NewExecutionContext(8, 4, 30)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err = NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}

	program := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.OperatorKind, Value: "increment-304-attempt-reentrant-execute"},
		{Kind: object.IntegerKind, Value: int64(2)},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("outer Execute after rejected nested call: %v", err)
	}

	if context.OperandStack.Len() != 2 {
		t.Fatalf("outer operand depth = %d, want 2", context.OperandStack.Len())
	}
	for index, want := range []int64{1, 2} {
		got, err := context.OperandStack.At(index)
		if err != nil || got.Kind != object.IntegerKind || got.Value != want {
			t.Fatalf("outer operand %d = %#v, %v; want integer %d", index, got, err, want)
		}
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("outer execution stack after completion = %d, want 0", interpreter.ExecutionStack.Len())
	}
	if context.ExecutionStack != nil {
		t.Fatal("context retained the outer execution stack after completion")
	}
	if context.Steps() != 3 {
		t.Fatalf("execution steps = %d, want 3 (the three outer objects; nested preflight rejection does not tick)", context.Steps())
	}
}

func TestExecuteOperatorFailureRestoresContextAfterStackMutation(t *testing.T) {
	operatorFailure := errors.New("increment 305 operator failure")
	var originalOperands *OperandStack
	var originalDictionaries *DictionaryStack
	var originalExecution *ExecutionStack
	var temporary *object.Dictionary

	registry := NewOperatorRegistry()
	if err := registry.Register("increment-305-mutate-then-fail", func(context *ExecutionContext) error {
		if err := originalOperands.Push(object.Object{Kind: object.IntegerKind, Value: int64(707)}); err != nil {
			return err
		}
		if err := originalDictionaries.Push(temporary); err != nil {
			return err
		}

		replacementOperands, err := NewOperandStack(8)
		if err != nil {
			return err
		}
		replacementDictionaries, err := NewDictionaryStack(8)
		if err != nil {
			return err
		}
		replacementExecution, err := NewExecutionStack(8)
		if err != nil {
			return err
		}
		context.OperandStack = replacementOperands
		context.DictionaryStack = replacementDictionaries
		context.ExecutionStack = replacementExecution
		return operatorFailure
	}); err != nil {
		t.Fatal(err)
	}

	context, err := NewExecutionContext(8, 5, 30)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}
	originalOperands = context.OperandStack
	originalDictionaries = context.DictionaryStack
	originalExecution = context.ExecutionStack
	originalEntries := append([]*object.Dictionary(nil), originalDictionaries.values...)
	systemDictionary, userDictionary := context.SystemDictionary, context.UserDictionary
	temporary, err = object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}

	err = interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.OperatorKind, Value: "increment-305-mutate-then-fail"},
	}})
	if !errors.Is(err, operatorFailure) {
		t.Fatalf("Execute error = %v, want wrapped operator failure", err)
	}
	if context.OperandStack != originalOperands {
		t.Fatal("original operand-stack pointer was not restored")
	}
	if context.DictionaryStack != originalDictionaries {
		t.Fatal("original dictionary-stack pointer was not restored")
	}
	if context.ExecutionStack != originalExecution {
		t.Fatal("previous execution-stack pointer was not restored")
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("interpreter execution stack after failure = %d, want 0", interpreter.ExecutionStack.Len())
	}

	if !reflect.DeepEqual(originalDictionaries.values, originalEntries) {
		t.Fatalf("dictionary entries after failure = %#v, want entry snapshot %#v", originalDictionaries.values, originalEntries)
	}
	if context.SystemDictionary != systemDictionary || context.UserDictionary != userDictionary {
		t.Fatal("permanent dictionary metadata changed after operator failure")
	}

	if originalOperands.Len() != 1 {
		t.Fatalf("original operand depth after failure = %d, want 1 (completed operator effects are preserved)", originalOperands.Len())
	}
	if got, err := originalOperands.Peek(0); err != nil || got.Kind != object.IntegerKind || got.Value != int64(707) {
		t.Fatalf("preserved completed operand = %#v, %v; want integer 707", got, err)
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(808)},
	}}); err != nil {
		t.Fatalf("reuse interpreter after failing operator: %v", err)
	}
	if originalOperands.Len() != 2 {
		t.Fatalf("original operand depth after reuse = %d, want 2", originalOperands.Len())
	}
	for index, want := range []int64{707, 808} {
		got, err := originalOperands.At(index)
		if err != nil || got.Kind != object.IntegerKind || got.Value != want {
			t.Fatalf("original operand %d = %#v, %v; want integer %d", index, got, err, want)
		}
	}
	if context.OperandStack != originalOperands || context.DictionaryStack != originalDictionaries || context.ExecutionStack != originalExecution {
		t.Fatal("context stack identities changed during interpreter reuse")
	}
}

func TestExecuteFailurePreservesCompletedPermanentDictionaryDefinition(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 40)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 16)
	if err != nil {
		t.Fatal(err)
	}

	baseEntries := append([]*object.Dictionary(nil), context.DictionaryStack.values...)
	systemDictionary, userDictionary := context.SystemDictionary, context.UserDictionary
	name := "increment_306_persisted_definition"
	key := object.Object{Kind: object.LiteralNameKind, Value: name}
	value := object.Object{Kind: object.IntegerKind, Value: int64(306)}

	err = interpreter.Execute(&object.Program{Objects: []object.Object{
		key,
		value,
		{Kind: object.NameKind, Value: "def", Executable: true},
		{Kind: object.NameKind, Value: "increment_306_missing_name", Executable: true},
	}})
	if !errors.Is(err, ErrUndefinedName) {
		t.Fatalf("Execute error = %v, want ErrUndefinedName", err)
	}
	if context.DictionaryStack.Len() != len(baseEntries) {
		t.Fatalf("dictionary depth after failure = %d, want %d", context.DictionaryStack.Len(), len(baseEntries))
	}
	for index, dictionary := range baseEntries {
		if context.DictionaryStack.values[index] != dictionary {
			t.Fatalf("dictionary entry %d changed after failure", index)
		}
	}
	if context.SystemDictionary != systemDictionary || context.UserDictionary != userDictionary {
		t.Fatal("permanent dictionary metadata changed after failure")
	}
	if got, found, err := userDictionary.Get(key); err != nil || !found || got.Kind != value.Kind || got.Value != value.Value {
		t.Fatalf("completed userdict definition = %#v, found %v, err %v; want %#v", got, found, err, value)
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("operand stack retained %d values after def and failed lookup, want 0", context.OperandStack.Len())
	}
	if interpreter.ExecutionStack.Len() != 0 || context.ExecutionStack != nil {
		t.Fatal("execution state was not cleaned up after failed lookup")
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.NameKind, Value: name, Executable: true},
	}}); err != nil {
		t.Fatalf("resolve completed definition after failed Execute: %v", err)
	}
	got, err := context.OperandStack.Pop()
	if err != nil || got.Kind != value.Kind || got.Value != value.Value {
		t.Fatalf("resolved value after failure = %#v, %v; want %#v", got, err, value)
	}
	if context.DictionaryStack.Len() != len(baseEntries) {
		t.Fatalf("dictionary depth after reuse = %d, want %d", context.DictionaryStack.Len(), len(baseEntries))
	}
}

func TestExecuteFailurePreservesCompletedStoreAndUndefEffects(t *testing.T) {
	for _, operation := range []string{"store", "undef"} {
		t.Run(operation, func(t *testing.T) {
			context, err := NewExecutionContext(8, 4, 40)
			if err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 16)
			if err != nil {
				t.Fatal(err)
			}

			key := object.Object{Kind: object.LiteralNameKind, Value: "increment_307_dictionary_value"}
			initial := object.Object{Kind: object.IntegerKind, Value: int64(1)}
			updated := object.Object{Kind: object.IntegerKind, Value: int64(307)}
			if err := context.UserDictionary.Put(key, initial); err != nil {
				t.Fatal(err)
			}
			baseEntries := append([]*object.Dictionary(nil), context.DictionaryStack.values...)
			systemDictionary, userDictionary := context.SystemDictionary, context.UserDictionary

			var program []object.Object
			if operation == "store" {
				program = []object.Object{
					key,
					updated,
					{Kind: object.NameKind, Value: "store", Executable: true},
				}
			} else {
				program = []object.Object{
					{Kind: object.NameKind, Value: "userdict", Executable: true},
					key,
					{Kind: object.NameKind, Value: "undef", Executable: true},
				}
			}
			program = append(program, object.Object{
				Kind: object.NameKind, Value: "increment_307_missing_name", Executable: true,
			})
			err = interpreter.Execute(&object.Program{Objects: program})
			if !errors.Is(err, ErrUndefinedName) {
				t.Fatalf("Execute error = %v, want ErrUndefinedName", err)
			}

			if context.DictionaryStack.Len() != len(baseEntries) {
				t.Fatalf("dictionary depth after %s failure = %d, want %d", operation, context.DictionaryStack.Len(), len(baseEntries))
			}
			for index, dictionary := range baseEntries {
				if context.DictionaryStack.values[index] != dictionary {
					t.Fatalf("%s changed dictionary-stack entry %d", operation, index)
				}
			}
			if context.SystemDictionary != systemDictionary || context.UserDictionary != userDictionary {
				t.Fatalf("%s changed permanent dictionary metadata", operation)
			}
			if context.OperandStack.Len() != 0 {
				t.Fatalf("%s left %d operand values after failure, want 0", operation, context.OperandStack.Len())
			}
			if interpreter.ExecutionStack.Len() != 0 || context.ExecutionStack != nil {
				t.Fatalf("%s did not clean up execution state", operation)
			}

			got, found, err := userDictionary.Get(key)
			if err != nil {
				t.Fatalf("read userdict after %s: %v", operation, err)
			}
			if operation == "store" {
				if !found || got.Kind != updated.Kind || got.Value != updated.Value {
					t.Fatalf("stored value after failure = %#v, found %v; want %#v", got, found, updated)
				}
				if err := interpreter.Execute(&object.Program{Objects: []object.Object{
					{Kind: object.NameKind, Value: "increment_307_dictionary_value", Executable: true},
				}}); err != nil {
					t.Fatalf("resolve stored value after failure: %v", err)
				}
				resolved, err := context.OperandStack.Pop()
				if err != nil || resolved.Kind != updated.Kind || resolved.Value != updated.Value {
					t.Fatalf("resolved stored value = %#v, %v; want %#v", resolved, err, updated)
				}
			} else {
				if found {
					t.Fatalf("undef deletion was rolled back: found %#v", got)
				}
				err := interpreter.Execute(&object.Program{Objects: []object.Object{
					{Kind: object.NameKind, Value: "increment_307_dictionary_value", Executable: true},
				}})
				if !errors.Is(err, ErrUndefinedName) {
					t.Fatalf("lookup after undef = %v, want ErrUndefinedName", err)
				}
			}
			if context.DictionaryStack.Len() != len(baseEntries) {
				t.Fatalf("dictionary depth after %s interpreter reuse = %d, want %d", operation, context.DictionaryStack.Len(), len(baseEntries))
			}
			if interpreter.ExecutionStack.Len() != 0 || context.ExecutionStack != nil {
				t.Fatalf("%s left execution state attached after reuse", operation)
			}
		})
	}
}

func TestInterpreterUndefRevealsOuterDefinitionAndStoreUpdatesIt(t *testing.T) {
	context, err := NewExecutionContext(16, 6, 100)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}

	key := object.Object{Kind: object.LiteralNameKind, Value: "increment_308_shadowed"}
	outerValue := object.Object{Kind: object.IntegerKind, Value: int64(10)}
	innerValue := object.Object{Kind: object.IntegerKind, Value: int64(20)}
	updatedValue := object.Object{Kind: object.IntegerKind, Value: int64(30)}
	if err := context.UserDictionary.Put(key, outerValue); err != nil {
		t.Fatal(err)
	}
	inner, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	if err := inner.Put(key, innerValue); err != nil {
		t.Fatal(err)
	}
	innerObject := object.Object{Kind: object.DictionaryKind, Value: inner}
	baseEntries := append([]*object.Dictionary(nil), context.DictionaryStack.values...)
	executable := func(name string) object.Object {
		return object.Object{Kind: object.NameKind, Value: name, Executable: true}
	}

	program := &object.Program{Objects: []object.Object{
		innerObject,
		executable("begin"),
		key,
		executable("where"),
		innerObject,
		key,
		executable("undef"),
		key,
		executable("where"),
		{Kind: object.NameKind, Value: "increment_308_shadowed", Executable: true},
		key,
		updatedValue,
		executable("store"),
		executable("end"),
		{Kind: object.NameKind, Value: "increment_308_shadowed", Executable: true},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute nested dictionary transition: %v", err)
	}

	if context.DictionaryStack.Len() != len(baseEntries) {
		t.Fatalf("dictionary depth after end = %d, want %d", context.DictionaryStack.Len(), len(baseEntries))
	}
	for index, dictionary := range baseEntries {
		if context.DictionaryStack.values[index] != dictionary {
			t.Fatalf("dictionary stack entry %d changed after nested scope", index)
		}
	}
	if got, found, err := inner.Get(key); err != nil || found {
		t.Fatalf("inner definition after undef = %#v, found %v, err %v; want absent", got, found, err)
	}
	if got, found, err := context.UserDictionary.Get(key); err != nil || !found || got.Kind != updatedValue.Kind || got.Value != updatedValue.Value {
		t.Fatalf("outer definition after store = %#v, found %v, err %v; want %#v", got, found, err, updatedValue)
	}

	if context.OperandStack.Len() != 6 {
		t.Fatalf("operand stack length = %d, want 6", context.OperandStack.Len())
	}
	firstWhereDictionary, _ := context.OperandStack.At(0)
	firstWhereFound, _ := context.OperandStack.At(1)
	secondWhereDictionary, _ := context.OperandStack.At(2)
	secondWhereFound, _ := context.OperandStack.At(3)
	outerLookup, _ := context.OperandStack.At(4)
	finalLookup, _ := context.OperandStack.At(5)
	if firstWhereDictionary.Kind != object.DictionaryKind || firstWhereDictionary.Value != inner ||
		firstWhereFound.Kind != object.BooleanKind || firstWhereFound.Value != true {
		t.Fatalf("where before undef = %#v, %#v; want inner dictionary and true", firstWhereDictionary, firstWhereFound)
	}
	if secondWhereDictionary.Kind != object.DictionaryKind || secondWhereDictionary.Value != context.UserDictionary ||
		secondWhereFound.Kind != object.BooleanKind || secondWhereFound.Value != true {
		t.Fatalf("where after undef = %#v, %#v; want userdict and true", secondWhereDictionary, secondWhereFound)
	}
	for label, got := range map[string]object.Object{"lookup after undef": outerLookup, "lookup after store and end": finalLookup} {
		want := outerValue
		if label == "lookup after store and end" {
			want = updatedValue
		}
		if got.Kind != want.Kind || got.Value != want.Value {
			t.Fatalf("%s = %#v, want %#v", label, got, want)
		}
	}
}

func TestInterpreterReadOnlyShadowedStoreFailsWithoutOuterFallback(t *testing.T) {
	context, err := NewExecutionContext(16, 6, 100)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}

	key := object.Object{Kind: object.LiteralNameKind, Value: "increment_315_readonly_shadow"}
	outerValue := object.Object{Kind: object.IntegerKind, Value: int64(10)}
	innerValue := object.Object{Kind: object.IntegerKind, Value: int64(20)}
	replacement := object.Object{Kind: object.IntegerKind, Value: int64(30)}
	if err := context.UserDictionary.Put(key, outerValue); err != nil {
		t.Fatal(err)
	}
	inner, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	if err := inner.Put(key, innerValue); err != nil {
		t.Fatal(err)
	}
	if err := inner.SetAccess(object.ReadOnly); err != nil {
		t.Fatal(err)
	}
	baseDictionaries := append([]*object.Dictionary(nil), context.DictionaryStack.values...)
	executable := func(name string) object.Object {
		return object.Object{Kind: object.NameKind, Value: name, Executable: true}
	}

	program := &object.Program{Objects: []object.Object{
		{Kind: object.DictionaryKind, Value: inner},
		executable("begin"),
		executable("increment_315_readonly_shadow"),
		key,
		replacement,
		executable("store"),
	}}
	if err := interpreter.Execute(program); err == nil {
		t.Fatal("store unexpectedly succeeded against ReadOnly shadowing dictionary")
	}

	if context.DictionaryStack.Len() != len(baseDictionaries) {
		t.Fatalf("dictionary stack depth after failed store = %d, want %d", context.DictionaryStack.Len(), len(baseDictionaries))
	}
	for index, dictionary := range baseDictionaries {
		if context.DictionaryStack.values[index] != dictionary {
			t.Fatalf("dictionary stack entry %d changed after failed store", index)
		}
	}
	if got, found, err := inner.Get(key); err != nil || !found || got.Value != innerValue.Value {
		t.Fatalf("inner shadow after failed store = %#v, found=%v err=%v; want %#v", got, found, err, innerValue)
	}
	if got, found, err := context.UserDictionary.Get(key); err != nil || !found || got.Value != outerValue.Value {
		t.Fatalf("outer definition after failed store = %#v, found=%v err=%v; want %#v", got, found, err, outerValue)
	}
	if context.OperandStack.Len() != 3 {
		t.Fatalf("operand depth after failed store = %d, want 3 (resolved value, key, replacement)", context.OperandStack.Len())
	}
	for index, want := range []object.Object{innerValue, key, replacement} {
		got, err := context.OperandStack.At(index)
		if err != nil || got.Kind != want.Kind || got.Value != want.Value {
			t.Fatalf("operand %d after failed store = %#v, err=%v; want %#v", index, got, err, want)
		}
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{executable("increment_315_readonly_shadow")}}); err != nil {
		t.Fatalf("interpreter reuse after failed store: %v", err)
	}
	if context.OperandStack.Len() != 4 {
		t.Fatalf("operand depth after interpreter reuse = %d, want 4", context.OperandStack.Len())
	}
	got, err := context.OperandStack.At(3)
	if err != nil || got.Kind != outerValue.Kind || got.Value != outerValue.Value {
		t.Fatalf("outer lookup after failed inner store = %#v, err=%v; want %#v", got, err, outerValue)
	}
}

func TestInterpreterRepeatedBeginSameDictionaryPopsOneLevelAtATime(t *testing.T) {
	context, err := NewExecutionContext(16, 8, 100)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}

	key := object.Object{Kind: object.LiteralNameKind, Value: "increment_316_repeated_scope"}
	outerValue := object.Object{Kind: object.IntegerKind, Value: int64(10)}
	innerValue := object.Object{Kind: object.IntegerKind, Value: int64(20)}
	updatedValue := object.Object{Kind: object.IntegerKind, Value: int64(30)}
	if err := context.UserDictionary.Put(key, outerValue); err != nil {
		t.Fatal(err)
	}
	shared, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	sharedObject := object.Object{Kind: object.DictionaryKind, Value: shared}
	executable := func(name string) object.Object {
		return object.Object{Kind: object.NameKind, Value: name, Executable: true}
	}
	baseDepth := context.DictionaryStack.Len()

	program := &object.Program{Objects: []object.Object{
		sharedObject,
		executable("begin"),
		sharedObject,
		executable("begin"),
		key,
		innerValue,
		executable("def"),
		executable("end"),
		executable("increment_316_repeated_scope"),
		key,
		updatedValue,
		executable("store"),
		executable("end"),
		executable("increment_316_repeated_scope"),
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute repeated dictionary scopes: %v", err)
	}

	if context.DictionaryStack.Len() != baseDepth {
		t.Fatalf("dictionary stack depth = %d, want %d", context.DictionaryStack.Len(), baseDepth)
	}
	if got, found, err := shared.Get(key); err != nil || !found || got.Value != updatedValue.Value {
		t.Fatalf("shared dictionary value = %#v, found=%v err=%v; want %#v", got, found, err, updatedValue)
	}
	if got, found, err := context.UserDictionary.Get(key); err != nil || !found || got.Value != outerValue.Value {
		t.Fatalf("outer userdict value = %#v, found=%v err=%v; want %#v", got, found, err, outerValue)
	}
	if context.OperandStack.Len() != 2 {
		t.Fatalf("operand stack depth = %d, want 2", context.OperandStack.Len())
	}
	for index, want := range []object.Object{innerValue, outerValue} {
		got, err := context.OperandStack.At(index)
		if err != nil || got.Kind != want.Kind || got.Value != want.Value {
			t.Fatalf("lookup result %d = %#v, err=%v; want %#v", index, got, err, want)
		}
	}
}

func TestInterpreterRepeatedDictionaryReferencesRestoreExactStackOnError(t *testing.T) {
	context, err := NewExecutionContext(16, 8, 100)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}
	shared, err := object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	sharedObject := object.Object{Kind: object.DictionaryKind, Value: shared}
	executable := func(name string) object.Object {
		return object.Object{Kind: object.NameKind, Value: name, Executable: true}
	}
	base := append([]*object.Dictionary(nil), context.DictionaryStack.values...)

	program := &object.Program{Objects: []object.Object{
		sharedObject,
		executable("begin"),
		sharedObject,
		executable("begin"),
		executable("end"),
		executable("increment_316_missing_name"),
	}}
	if err := interpreter.Execute(program); err == nil {
		t.Fatal("Execute unexpectedly succeeded with undefined name")
	}

	if context.DictionaryStack.Len() != len(base) {
		t.Fatalf("dictionary stack depth after error = %d, want %d", context.DictionaryStack.Len(), len(base))
	}
	for index, dictionary := range base {
		if context.DictionaryStack.values[index] != dictionary {
			t.Fatalf("dictionary stack entry %d identity changed after error", index)
		}
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("execution stack after error = %d, want 0", interpreter.ExecutionStack.Len())
	}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{sharedObject, executable("begin"), executable("end")}}); err != nil {
		t.Fatalf("interpreter reuse after repeated-reference rollback: %v", err)
	}
	if context.DictionaryStack.Len() != len(base) {
		t.Fatalf("dictionary stack depth after reuse = %d, want %d", context.DictionaryStack.Len(), len(base))
	}
}

func TestBeginCapacityBoundaryPreservesOperandAndReusesSlotAfterEnd(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(4, 2, 30)
	if err != nil {
		t.Fatal(err)
	}
	base, err := object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	first, err := object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	second, err := object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(base); err != nil {
		t.Fatal(err)
	}
	firstObject := object.Object{Kind: object.DictionaryKind, Value: first}
	secondObject := object.Object{Kind: object.DictionaryKind, Value: second}
	if err := context.OperandStack.Push(firstObject); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("begin", context); err != nil {
		t.Fatalf("begin at final available slot: %v", err)
	}
	if context.DictionaryStack.Len() != 2 || context.DictionaryStack.values[0] != base || context.DictionaryStack.values[1] != first {
		t.Fatal("begin did not fill final dictionary-stack slot with the original dictionary")
	}
	if err := context.OperandStack.Push(secondObject); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("begin", context); !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("begin at full capacity = %v, want ErrStackOverflow", err)
	}
	if context.DictionaryStack.Len() != 2 || context.DictionaryStack.values[0] != base || context.DictionaryStack.values[1] != first {
		t.Fatal("failed begin changed dictionary-stack depth or identities")
	}
	if got, err := context.OperandStack.Peek(0); err != nil || got.Kind != object.DictionaryKind || got.Value != second {
		t.Fatalf("failed begin operand = %#v, err=%v; want second dictionary", got, err)
	}
	if err := registry.Execute("end", context); err != nil {
		t.Fatalf("end should release one dictionary-stack slot: %v", err)
	}
	if context.DictionaryStack.Len() != 1 || context.DictionaryStack.values[0] != base {
		t.Fatal("end did not restore the base dictionary stack")
	}
	if err := registry.Execute("begin", context); err != nil {
		t.Fatalf("begin after end released capacity: %v", err)
	}
	if context.DictionaryStack.Len() != 2 || context.DictionaryStack.values[1] != second {
		t.Fatal("reused dictionary-stack slot does not contain the second dictionary")
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("operand stack after successful retry = %d, want 0", context.OperandStack.Len())
	}
	if err := registry.Execute("end", context); err != nil {
		t.Fatal(err)
	}
	if context.DictionaryStack.Len() != 1 || context.DictionaryStack.values[0] != base {
		t.Fatal("final end did not preserve the original base dictionary")
	}
}

func TestExecuteBeginCapacityOverflowRestoresDictionaryStackAndAllowsReuse(t *testing.T) {
	context, err := NewExecutionContext(8, 2, 100)
	if err != nil {
		t.Fatal(err)
	}
	base, err := object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	temporary, err := object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(base); err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil {
		t.Fatal(err)
	}
	before := append([]*object.Dictionary(nil), context.DictionaryStack.values...)
	temporaryObject := object.Object{Kind: object.DictionaryKind, Value: temporary}
	begin := object.Object{Kind: object.NameKind, Value: "begin", Executable: true}
	end := object.Object{Kind: object.NameKind, Value: "end", Executable: true}
	program := &object.Program{Objects: []object.Object{
		temporaryObject,
		begin,
		temporaryObject,
		begin,
	}}
	if err := interpreter.Execute(program); !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("Execute with begin capacity overflow = %v, want ErrStackOverflow", err)
	}
	if context.DictionaryStack.Len() != len(before) {
		t.Fatalf("dictionary stack depth after overflow = %d, want %d", context.DictionaryStack.Len(), len(before))
	}
	for index, dictionary := range before {
		if context.DictionaryStack.values[index] != dictionary {
			t.Fatalf("dictionary stack entry %d identity changed after overflow", index)
		}
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("operand stack after overflow = %d, want 1 (failed begin operand retained)", context.OperandStack.Len())
	}
	if got, err := context.OperandStack.Peek(0); err != nil || got.Kind != object.DictionaryKind || got.Value != temporary {
		t.Fatalf("retained begin operand = %#v, err=%v", got, err)
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("execution stack after overflow = %d, want 0", interpreter.ExecutionStack.Len())
	}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		temporaryObject,
		begin,
		end,
	}}); err != nil {
		t.Fatalf("interpreter reuse after begin overflow: %v", err)
	}
	if context.DictionaryStack.Len() != len(before) {
		t.Fatalf("dictionary stack depth after reuse = %d, want %d", context.DictionaryStack.Len(), len(before))
	}
}

func TestInitializeDictionariesCapacityFailureIsAtomic(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, capacity := range []int{0, 1} {
		t.Run(fmt.Sprintf("capacity_%d", capacity), func(t *testing.T) {
			context, err := NewExecutionContext(4, capacity, 20)
			if err != nil {
				t.Fatal(err)
			}
			before := append([]*object.Dictionary(nil), context.DictionaryStack.values...)
			if err := context.InitializeDictionaries(registry); err == nil {
				t.Fatal("InitializeDictionaries unexpectedly succeeded without room for both permanent dictionaries")
			}
			if len(context.DictionaryStack.values) != len(before) {
				t.Fatalf("failed initialization changed dictionary stack depth to %d, want %d", len(context.DictionaryStack.values), len(before))
			}
			for index, dictionary := range before {
				if context.DictionaryStack.values[index] != dictionary {
					t.Fatalf("failed initialization changed dictionary stack entry %d", index)
				}
			}
			if context.SystemDictionary != nil || context.UserDictionary != nil {
				t.Fatal("failed initialization partially assigned permanent dictionary metadata")
			}
		})
	}
}

func TestBeginEndRepeatedPermanentDictionaryReferencesPreserveBase(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(8, 4, 40)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.InitializeDictionaries(registry); err != nil {
		t.Fatal(err)
	}
	system, user := context.SystemDictionary, context.UserDictionary
	pushBegin := func(dictionary *object.Dictionary) {
		t.Helper()
		if err := context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: dictionary}); err != nil {
			t.Fatal(err)
		}
		if err := registry.Execute("begin", context); err != nil {
			t.Fatal(err)
		}
	}
	pushBegin(system)
	pushBegin(user)
	if context.DictionaryStack.Len() != 4 ||
		context.DictionaryStack.values[0] != system ||
		context.DictionaryStack.values[1] != user ||
		context.DictionaryStack.values[2] != system ||
		context.DictionaryStack.values[3] != user {
		t.Fatal("begin did not add repeated references above the initial dictionary stack")
	}
	if err := registry.Execute("end", context); err != nil {
		t.Fatalf("end repeated userdict reference: %v", err)
	}
	if current, err := context.DictionaryStack.Current(); err != nil || current != system {
		t.Fatalf("current after first end = %p, %v; want repeated systemdict %p", current, err, system)
	}
	if err := registry.Execute("end", context); err != nil {
		t.Fatalf("end repeated systemdict reference: %v", err)
	}
	if context.DictionaryStack.Len() != 2 ||
		context.DictionaryStack.values[0] != system ||
		context.DictionaryStack.values[1] != user {
		t.Fatal("ending repeated references changed the initial dictionary stack")
	}
	if err := registry.Execute("end", context); err != nil {
		t.Fatalf("end should remove userdict while preserving systemdict: %v", err)
	}
	if context.DictionaryStack.Len() != 1 || context.DictionaryStack.values[0] != system {
		t.Fatal("end did not preserve exactly the protected systemdict base")
	}
	if current, err := context.DictionaryStack.Current(); err != nil || current != system {
		t.Fatalf("current after removing userdict = %p, %v; want systemdict %p", current, err, system)
	}
	if err := registry.Execute("end", context); !errors.Is(err, ErrDictStackUnderflow) {
		t.Fatalf("end at protected systemdict base = %v, want ErrDictStackUnderflow", err)
	}
	if context.DictionaryStack.Len() != 1 || context.DictionaryStack.values[0] != system {
		t.Fatal("failed end at protected systemdict base changed the stack")
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("operand stack depth = %d, want 0", context.OperandStack.Len())
	}
}
func TestExecuteDictionaryStackRollbackKeepsCurrentFindLookupConsistent(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(8, 8, 80)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.InitializeDictionaries(registry); err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, registry, 32)
	if err != nil {
		t.Fatal(err)
	}
	system, user := context.SystemDictionary, context.UserDictionary
	key := object.Object{Kind: object.LiteralNameKind, Value: "increment_319_scope_value"}
	outerValue := object.Object{Kind: object.IntegerKind, Value: int64(319)}
	innerValue := object.Object{Kind: object.IntegerKind, Value: int64(320)}
	if err := user.Put(key, outerValue); err != nil {
		t.Fatal(err)
	}
	temporary, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	if err := temporary.Put(key, innerValue); err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(temporary); err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(temporary); err != nil {
		t.Fatal(err)
	}

	stack := context.DictionaryStack
	backing := stack.values[:cap(stack.values)]
	entry := append([]*object.Dictionary(nil), stack.values...)
	if len(entry) != 4 || entry[0] != system || entry[1] != user || entry[2] != temporary || entry[3] != temporary {
		t.Fatal("test setup did not create permanent base plus repeated temporary references")
	}
	end := object.Object{Kind: object.NameKind, Value: "end", Executable: true}
	clear := object.Object{Kind: object.NameKind, Value: "cleardictstack", Executable: true}
	missing := object.Object{Kind: object.NameKind, Value: "increment_319_missing_after_clear", Executable: true}
	err = interpreter.Execute(&object.Program{Objects: []object.Object{end, clear, missing}})
	if !errors.Is(err, ErrUndefinedName) {
		t.Fatalf("Execute error = %v, want ErrUndefinedName", err)
	}

	if stack.Len() != len(entry) {
		t.Fatalf("dictionary stack depth after rollback = %d, want %d", stack.Len(), len(entry))
	}
	for index, dictionary := range entry {
		if stack.values[index] != dictionary || backing[index] != dictionary {
			t.Fatalf("dictionary stack entry %d was not restored in place", index)
		}
	}
	for index := len(entry); index < len(backing); index++ {
		if backing[index] != nil {
			t.Fatalf("stale dictionary reference remains in backing slot %d: %p", index, backing[index])
		}
	}
	if current, err := stack.Current(); err != nil || current != temporary {
		t.Fatalf("Current after rollback = %p, %v; want temporary %p", current, err, temporary)
	}
	if found, ok, err := stack.Find(key); err != nil || !ok || found != temporary {
		t.Fatalf("Find after rollback = %p, found=%v err=%v; want temporary %p", found, ok, err, temporary)
	}
	if value, ok, err := stack.Lookup(key); err != nil || !ok || value.Kind != innerValue.Kind || value.Value != innerValue.Value {
		t.Fatalf("Lookup after rollback = %#v, found=%v err=%v; want %#v", value, ok, err, innerValue)
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("execution stack after rollback = %d, want 0", interpreter.ExecutionStack.Len())
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{end, clear}}); err != nil {
		t.Fatalf("successful end/cleardictstack after rollback: %v", err)
	}
	if stack.Len() != 1 || stack.values[0] != system {
		t.Fatal("successful cleardictstack did not preserve exactly the protected systemdict base")
	}
	for index := 2; index < len(backing); index++ {
		if backing[index] != nil {
			t.Fatalf("successful cleanup retained temporary reference in backing slot %d", index)
		}
	}
	if current, err := stack.Current(); err != nil || current != system {
		t.Fatalf("Current after successful cleanup = %p, %v; want systemdict %p", current, err, system)
	}
	if found, ok, err := stack.Find(key); err != nil || ok || found != nil {
		t.Fatalf("Find after successful cleanup = %p, found=%v err=%v; want no match after userdict removal", found, ok, err)
	}
	if value, ok, err := stack.Lookup(key); err != nil || ok {
		t.Fatalf("Lookup after successful cleanup = %#v, found=%v err=%v; want no match after userdict removal", value, ok, err)
	}
}

func TestDictionaryStackMixedScopesAtCapacityReuseAndClearCycles(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	if err := registry.Register("increment_320_shadow", func(*ExecutionContext) error { return nil }); err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(16, 6, 100)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.InitializeDictionaries(registry); err != nil {
		t.Fatal(err)
	}
	stack := context.DictionaryStack
	system, user := context.SystemDictionary, context.UserDictionary
	backing := stack.values[:cap(stack.values)]
	if cap(stack.values) != 6 {
		t.Fatalf("dictionary stack backing capacity = %d, want 6", cap(stack.values))
	}

	key := object.Object{Kind: object.LiteralNameKind, Value: "increment_320_shadow"}
	outerValue := object.Object{Kind: object.IntegerKind, Value: int64(320)}
	if err := system.Put(key, outerValue); err != nil {
		t.Fatal(err)
	}
	makeDictionary := func(value int64) *object.Dictionary {
		dictionary, err := object.NewDictionary(1)
		if err != nil {
			t.Fatal(err)
		}
		if err := dictionary.Put(key, object.Object{Kind: object.IntegerKind, Value: value}); err != nil {
			t.Fatal(err)
		}
		return dictionary
	}
	a, b, c, d, e := makeDictionary(321), makeDictionary(322), makeDictionary(323), makeDictionary(324), makeDictionary(325)
	begin := func(dictionary *object.Dictionary) error {
		if err := context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: dictionary}); err != nil {
			return err
		}
		return registry.Execute("begin", context)
	}
	checkTop := func(label string, wantCurrent, wantFound *object.Dictionary, wantValue object.Object) {
		t.Helper()
		if current, err := stack.Current(); err != nil || current != wantCurrent {
			t.Fatalf("%s Current = %p, %v; want %p", label, current, err, wantCurrent)
		}
		if found, ok, err := stack.Find(key); err != nil || !ok || found != wantFound {
			t.Fatalf("%s Find = %p, found=%v err=%v; want %p", label, found, ok, err, wantFound)
		}
		if value, ok, err := stack.Lookup(key); err != nil || !ok || value.Kind != wantValue.Kind || value.Value != wantValue.Value {
			t.Fatalf("%s Lookup = %#v, found=%v err=%v; want %#v", label, value, ok, err, wantValue)
		}
	}

	// Fill all six slots with a mixed sequence, including the same dictionary
	// pointer twice: systemdict, userdict, A, B, A, C.
	for _, dictionary := range []*object.Dictionary{a, b, a, c} {
		if err := begin(dictionary); err != nil {
			t.Fatalf("begin mixed scope at capacity: %v", err)
		}
	}
	want := []*object.Dictionary{system, user, a, b, a, c}
	if stack.Len() != len(want) {
		t.Fatalf("full dictionary depth = %d, want %d", stack.Len(), len(want))
	}
	for index, dictionary := range want {
		if stack.values[index] != dictionary {
			t.Fatalf("full stack entry %d = %p, want %p", index, stack.values[index], dictionary)
		}
	}
	checkTop("full mixed stack", c, c, object.Object{Kind: object.IntegerKind, Value: int64(323)})

	// Overflow must preserve the operand and all dictionary-stack entries.
	if err := context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: e}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("begin", context); !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("begin beyond capacity = %v, want ErrStackOverflow", err)
	}
	if stack.Len() != len(want) {
		t.Fatalf("overflow changed dictionary depth to %d", stack.Len())
	}
	for index, dictionary := range want {
		if stack.values[index] != dictionary {
			t.Fatalf("overflow changed stack entry %d", index)
		}
	}
	if value, err := context.OperandStack.Peek(0); err != nil || value.Kind != object.DictionaryKind || value.Value != e {
		t.Fatalf("overflow operand = %#v, %v; want dictionary E", value, err)
	}

	// Pop C, then reuse its slot with E without losing the retained operand.
	if err := registry.Execute("end", context); err != nil {
		t.Fatalf("end at full capacity: %v", err)
	}
	checkTop("after end", a, a, object.Object{Kind: object.IntegerKind, Value: int64(321)})
	if err := registry.Execute("begin", context); err != nil {
		t.Fatalf("begin after end released capacity: %v", err)
	}
	want = []*object.Dictionary{system, user, a, b, a, e}
	if stack.Len() != len(want) {
		t.Fatalf("reused dictionary depth = %d, want %d", stack.Len(), len(want))
	}
	for index, dictionary := range want {
		if stack.values[index] != dictionary {
			t.Fatalf("reused stack entry %d = %p, want %p", index, stack.values[index], dictionary)
		}
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("operand stack after successful retry = %d, want 0", context.OperandStack.Len())
	}
	checkTop("after slot reuse", e, e, object.Object{Kind: object.IntegerKind, Value: int64(325)})

	// Clear all temporary scopes and ensure both lookup and backing storage
	// return to the permanent dictionary base.
	if err := registry.Execute("cleardictstack", context); err != nil {
		t.Fatalf("cleardictstack first cycle: %v", err)
	}
	if stack.Len() != 1 || stack.values[0] != system {
		t.Fatal("first clear did not restore exactly systemdict")
	}
	for index := 1; index < len(backing); index++ {
		if backing[index] != nil {
			t.Fatalf("first clear retained dictionary in backing slot %d", index)
		}
	}
	checkTop("after first clear", system, system, outerValue)

	// Refill to exact capacity using a different mixed sequence and clear
	// again, proving the same backing storage can be safely reused.
	for _, dictionary := range []*object.Dictionary{b, c, d, b, a} {
		if err := begin(dictionary); err != nil {
			t.Fatalf("begin second scope cycle: %v", err)
		}
	}
	want = []*object.Dictionary{system, b, c, d, b, a}
	if stack.Len() != len(want) {
		t.Fatalf("second full dictionary depth = %d, want %d", stack.Len(), len(want))
	}
	for index, dictionary := range want {
		if stack.values[index] != dictionary {
			t.Fatalf("second cycle stack entry %d = %p, want %p", index, stack.values[index], dictionary)
		}
	}
	checkTop("second full cycle", a, a, object.Object{Kind: object.IntegerKind, Value: int64(321)})
	if err := registry.Execute("cleardictstack", context); err != nil {
		t.Fatalf("cleardictstack second cycle: %v", err)
	}
	if stack.Len() != 1 || stack.values[0] != system {
		t.Fatal("second clear did not restore exactly systemdict")
	}
	for index := 1; index < len(backing); index++ {
		if backing[index] != nil {
			t.Fatalf("second clear retained dictionary in backing slot %d", index)
		}
	}
	checkTop("after second clear", system, system, outerValue)
}

func TestInterpreterDeepMixedScopesUndefRedefineAndRollback(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(24, 8, 200)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.InitializeDictionaries(registry); err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, registry, 96)
	if err != nil {
		t.Fatal(err)
	}

	key := object.Object{Kind: object.LiteralNameKind, Value: "increment_321_nested_name"}
	value := func(n int64) object.Object { return object.Object{Kind: object.IntegerKind, Value: n} }
	name := func(s string) object.Object { return object.Object{Kind: object.NameKind, Value: s, Executable: true} }
	dictObject := func(d *object.Dictionary) object.Object { return object.Object{Kind: object.DictionaryKind, Value: d} }

	a, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	b, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	c, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	system, user := context.SystemDictionary, context.UserDictionary
	base := append([]*object.Dictionary(nil), context.DictionaryStack.values...)

	program := &object.Program{Objects: []object.Object{
		// Define the outermost value, then successively shadow it in A, B, C.
		key, value(1), name("def"),
		dictObject(a), name("begin"),
		key, value(2), name("def"),
		dictObject(b), name("begin"),
		key, value(3), name("def"),
		dictObject(c), name("begin"),
		key, value(4), name("def"),

		// Delete C's entry: name lookup must reveal B's definition.
		dictObject(c), key, name("undef"),
		name("increment_321_nested_name"),
		// Redefine in C and confirm the new topmost definition is visible.
		key, value(5), name("def"),
		name("increment_321_nested_name"),
		// Leaving C reveals B again; leaving B reveals A.
		name("end"),
		name("increment_321_nested_name"),
		name("end"),
		name("increment_321_nested_name"),
		// Delete A's entry and reveal the permanent user dictionary value.
		dictObject(a), key, name("undef"),
		name("increment_321_nested_name"),

		// Re-enter A, commit another definition, then force an execution error.
		dictObject(a), name("begin"),
		key, value(6), name("def"),
		name("end"),
		name("increment_321_intentionally_undefined"),
	}}
	err = interpreter.Execute(program)
	if !errors.Is(err, ErrUndefinedName) {
		t.Fatalf("Execute error = %v, want ErrUndefinedName", err)
	}

	// The dictionary stack rolls back to its entry identities, while completed
	// dictionary mutations remain committed by the VM's execution contract.
	if context.DictionaryStack.Len() != len(base) {
		t.Fatalf("dictionary stack depth after rollback = %d, want %d", context.DictionaryStack.Len(), len(base))
	}
	for index, dictionary := range base {
		if context.DictionaryStack.values[index] != dictionary {
			t.Fatalf("dictionary stack entry %d identity changed after rollback", index)
		}
	}
	if context.DictionaryStack.values[0] != system || context.DictionaryStack.values[1] != user {
		t.Fatal("permanent dictionary base changed after rollback")
	}
	if current, err := context.DictionaryStack.Current(); err != nil || current != user {
		t.Fatalf("Current after rollback = %p, %v; want userdict %p", current, err, user)
	}
	if found, ok, err := context.DictionaryStack.Find(key); err != nil || !ok || found != user {
		t.Fatalf("Find after rollback = %p, found=%v err=%v; want userdict %p", found, ok, err, user)
	}
	if got, found, err := context.DictionaryStack.Lookup(key); err != nil || !found || got.Kind != object.IntegerKind || got.Value != int64(1) {
		t.Fatalf("Lookup after rollback = %#v, found=%v err=%v; want outer value 1", got, found, err)
	}

	if got, found, err := a.Get(key); err != nil || !found || got.Value != int64(6) {
		t.Fatalf("A entry after redefinition = %#v, found=%v err=%v; want 6", got, found, err)
	}
	if got, found, err := b.Get(key); err != nil || !found || got.Value != int64(3) {
		t.Fatalf("B entry after nested operations = %#v, found=%v err=%v; want 3", got, found, err)
	}
	if got, found, err := c.Get(key); err != nil || !found || got.Value != int64(5) {
		t.Fatalf("C entry after undef/redefine = %#v, found=%v err=%v; want 5", got, found, err)
	}
	if got, found, err := user.Get(key); err != nil || !found || got.Value != int64(1) {
		t.Fatalf("userdict entry after nested undef = %#v, found=%v err=%v; want 1", got, found, err)
	}

	// The five executable lookups performed during the nested sequence must
	// remain available as completed operand effects, in execution order.
	if context.OperandStack.Len() != 5 {
		t.Fatalf("operand stack after rollback = %d, want 5 completed lookup results", context.OperandStack.Len())
	}
	for index, want := range []int64{3, 5, 3, 2, 1} {
		got, err := context.OperandStack.At(index)
		if err != nil || got.Kind != object.IntegerKind || got.Value != want {
			t.Fatalf("lookup result %d = %#v, err=%v; want %d", index, got, err, want)
		}
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("execution stack after rollback = %d, want 0", interpreter.ExecutionStack.Len())
	}
}

func TestDictionaryOperatorsShareCanonicalNameAndNumericKeyAliases(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	dictionary, err := object.NewDictionary(4)
	if err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(12, 4, 100)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(dictionary); err != nil {
		t.Fatal(err)
	}
	dictObject := object.Object{Kind: object.DictionaryKind, Value: dictionary}
	value := func(n int64) object.Object { return object.Object{Kind: object.IntegerKind, Value: n} }
	push := func(objects ...object.Object) {
		t.Helper()
		context.OperandStack.Clear()
		for _, item := range objects {
			if err := context.OperandStack.Push(item); err != nil {
				t.Fatalf("push %s: %v", item.Kind, err)
			}
		}
	}
	execute := func(operator string) {
		t.Helper()
		if err := registry.Execute(operator, context); err != nil {
			t.Fatalf("%s: %v", operator, err)
		}
	}

	// put with a string key must be visible through name forms in get,
	// known, load, and where.
	push(dictObject, object.Object{Kind: object.StringKind, Value: "vm_alias"}, value(1))
	execute("put")
	if dictionary.Len() != 1 {
		t.Fatalf("Len after put(string) = %d, want 1", dictionary.Len())
	}
	push(dictObject, object.Object{Kind: object.LiteralNameKind, Value: "vm_alias"})
	execute("get")
	if got, _ := context.OperandStack.Peek(0); got.Value != int64(1) {
		t.Fatalf("get(literal name) = %#v, want 1", got)
	}
	push(dictObject, object.Object{Kind: object.ImmediateNameKind, Value: "vm_alias"})
	execute("known")
	if got, _ := context.OperandStack.Peek(0); got.Kind != object.BooleanKind || got.Value != true {
		t.Fatalf("known(immediate name) = %#v, want true", got)
	}
	push(object.Object{Kind: object.NameKind, Value: "vm_alias", Executable: true})
	execute("load")
	if got, _ := context.OperandStack.Peek(0); got.Value != int64(1) {
		t.Fatalf("load(executable name) = %#v, want 1", got)
	}
	push(object.Object{Kind: object.StringKind, Value: "vm_alias"})
	execute("where")
	if got, _ := context.OperandStack.Peek(0); got.Kind != object.BooleanKind || got.Value != true {
		t.Fatalf("where(string alias) result = %#v, want true", got)
	}
	if got, _ := context.OperandStack.Peek(1); got.Kind != object.DictionaryKind || got.Value != dictionary {
		t.Fatalf("where(string alias) dictionary = %#v", got)
	}

	// store must update the same logical name key, not append a duplicate.
	push(object.Object{Kind: object.NameKind, Value: "vm_alias", Executable: true}, value(2))
	execute("store")
	if dictionary.Len() != 1 {
		t.Fatalf("Len after store(name alias) = %d, want 1", dictionary.Len())
	}
	if got, found, err := dictionary.Get(object.Object{Kind: object.StringKind, Value: "vm_alias"}); err != nil || !found || got.Value != int64(2) {
		t.Fatalf("Get after store alias = %#v found=%v err=%v", got, found, err)
	}

	// Numeric aliases also remain unified across VM get/store/undef.
	push(dictObject, value(7), value(3))
	execute("put")
	push(object.Object{Kind: object.RealKind, Value: float64(7)}, value(4))
	execute("store")
	if dictionary.Len() != 2 {
		t.Fatalf("Len after numeric alias store = %d, want 2", dictionary.Len())
	}
	push(dictObject, object.Object{Kind: object.RealKind, Value: float64(7)})
	execute("get")
	if got, _ := context.OperandStack.Peek(0); got.Value != int64(4) {
		t.Fatalf("get(real alias) = %#v, want 4", got)
	}

	push(dictObject, object.Object{Kind: object.ImmediateNameKind, Value: "vm_alias"})
	execute("undef")
	if dictionary.Len() != 1 {
		t.Fatalf("Len after undef(name alias) = %d, want 1", dictionary.Len())
	}
	if _, found, err := dictionary.Get(object.Object{Kind: object.StringKind, Value: "vm_alias"}); err != nil || found {
		t.Fatalf("string alias remained after undef: found=%v err=%v", found, err)
	}
	push(dictObject, object.Object{Kind: object.IntegerKind, Value: int64(7)})
	execute("undef")
	if dictionary.Len() != 0 {
		t.Fatalf("Len after undef(integer alias) = %d, want 0", dictionary.Len())
	}
}

func TestDictionaryOperatorsRejectNullKeysAtomicallyAcrossVMEntryPoints(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	dictionary, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	existingKey := object.Object{Kind: object.LiteralNameKind, Value: "preserved"}
	if err := dictionary.Put(existingKey, object.Object{Kind: object.IntegerKind, Value: int64(5)}); err != nil {
		t.Fatal(err)
	}
	dictObject := object.Object{Kind: object.DictionaryKind, Value: dictionary}
	nullKey := object.Object{Kind: object.NullKind}
	value := object.Object{Kind: object.IntegerKind, Value: int64(9)}
	context, err := NewExecutionContext(8, 2, 80)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(dictionary); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		operator string
		operands []object.Object
	}{
		{name: "put", operator: "put", operands: []object.Object{dictObject, nullKey, value}},
		{name: "get", operator: "get", operands: []object.Object{dictObject, nullKey}},
		{name: "known", operator: "known", operands: []object.Object{dictObject, nullKey}},
		{name: "undef", operator: "undef", operands: []object.Object{dictObject, nullKey}},
		{name: "load", operator: "load", operands: []object.Object{nullKey}},
		{name: "store", operator: "store", operands: []object.Object{nullKey, value}},
		{name: "where", operator: "where", operands: []object.Object{nullKey}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context.OperandStack.Clear()
			for _, operand := range test.operands {
				if err := context.OperandStack.Push(operand); err != nil {
					t.Fatal(err)
				}
			}
			beforeStack := append([]object.Object(nil), context.OperandStack.values...)
			beforeEntries := dictionary.Entries()
			if err := registry.Execute(test.operator, context); err == nil {
				t.Fatalf("%s accepted null dictionary key", test.operator)
			}
			if !reflect.DeepEqual(context.OperandStack.values, beforeStack) {
				t.Fatalf("%s changed operands on null-key failure", test.operator)
			}
			if !reflect.DeepEqual(dictionary.Entries(), beforeEntries) {
				t.Fatalf("%s mutated dictionary on null-key failure", test.operator)
			}
		})
	}
}

func TestInterpreterNestedScopesResolveCanonicalNameAliases(t *testing.T) {
	context, err := NewExecutionContext(20, 6, 120)
	if err != nil {
		t.Fatal(err)
	}
	registry := NewStandardOperatorRegistry()
	interpreter, err := NewInterpreter(context, registry, 80)
	if err != nil {
		t.Fatal(err)
	}
	keyString := object.Object{Kind: object.StringKind, Value: "increment_330_scope_alias"}
	keyName := object.Object{Kind: object.NameKind, Value: "increment_330_scope_alias", Executable: true}
	keyLiteral := object.Object{Kind: object.LiteralNameKind, Value: "increment_330_scope_alias"}
	value := func(n int64) object.Object { return object.Object{Kind: object.IntegerKind, Value: n} }
	executable := func(name string) object.Object {
		return object.Object{Kind: object.NameKind, Value: name, Executable: true}
	}
	inner, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	innerObject := object.Object{Kind: object.DictionaryKind, Value: inner}
	if err := context.UserDictionary.Put(keyString, value(10)); err != nil {
		t.Fatal(err)
	}
	// The inner key deliberately uses a different object kind from userdict.
	if err := inner.Put(keyName, value(20)); err != nil {
		t.Fatal(err)
	}

	program := &object.Program{Objects: []object.Object{
		innerObject, executable("begin"),
		keyName, // executable lookup resolves the nearest alias in inner
		keyString, executable("where"),
		innerObject, keyLiteral, executable("undef"),
		keyName, // deleting inner reveals outer StringKind definition
		keyString, value(30), executable("store"),
		executable("end"),
		keyName, // final lookup sees the updated outer definition
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute nested alias transitions: %v", err)
	}

	if inner.Len() != 0 {
		t.Fatalf("inner dictionary length after undef = %d, want 0", inner.Len())
	}
	if got, found, err := context.UserDictionary.Get(keyLiteral); err != nil || !found || got.Value != int64(30) {
		t.Fatalf("outer alias after store = %#v found=%v err=%v, want 30", got, found, err)
	}
	if context.DictionaryStack.Len() != 2 {
		t.Fatalf("dictionary stack depth = %d, want permanent depth 2", context.DictionaryStack.Len())
	}

	// Stack order (bottom to top): inner lookup, where dictionary, where bool,
	// outer lookup after undef, final lookup after store.
	if context.OperandStack.Len() != 5 {
		t.Fatalf("operand stack length = %d, want 5", context.OperandStack.Len())
	}
	for index, want := range []int64{20, 10, 30} {
		var got object.Object
		switch index {
		case 0:
			got, err = context.OperandStack.At(0)
		case 1:
			got, err = context.OperandStack.At(3)
		case 2:
			got, err = context.OperandStack.At(4)
		}
		if err != nil || got.Kind != object.IntegerKind || got.Value != want {
			t.Fatalf("lookup result %d = %#v err=%v, want %d", index, got, err, want)
		}
	}
	whereFound, _ := context.OperandStack.At(2)
	whereDictionary, _ := context.OperandStack.At(1)
	if whereFound.Kind != object.BooleanKind || whereFound.Value != true ||
		whereDictionary.Kind != object.DictionaryKind || whereDictionary.Value != inner {
		t.Fatalf("where for inner alias = %#v, %#v; want inner and true", whereDictionary, whereFound)
	}
}

func TestDefRequiresLiteralNameWhileStoreAcceptsStringAlias(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(8, 4, 40)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.InitializeDictionaries(registry); err != nil {
		t.Fatal(err)
	}
	keyString := object.Object{Kind: object.StringKind, Value: "increment_330_def_form"}
	keyLiteral := object.Object{Kind: object.LiteralNameKind, Value: "increment_330_def_form"}
	value := object.Object{Kind: object.IntegerKind, Value: int64(41)}

	if err := context.OperandStack.Push(keyString); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(value); err != nil {
		t.Fatal(err)
	}
	before := append([]object.Object(nil), context.OperandStack.values...)
	if err := registry.Execute("def", context); err == nil {
		t.Fatal("def accepted StringKind key; want literal-name syntax enforcement")
	}
	if !reflect.DeepEqual(context.OperandStack.values, before) {
		t.Fatal("def consumed operands after rejecting non-literal name")
	}
	if _, found, err := context.UserDictionary.Get(keyLiteral); err != nil || found {
		t.Fatalf("def rejection mutated userdict: found=%v err=%v", found, err)
	}

	// store is a general scalar-key operation and shares canonical name identity.
	if err := registry.Execute("store", context); err != nil {
		t.Fatalf("store rejected scalar string key: %v", err)
	}
	if got, found, err := context.UserDictionary.Get(keyLiteral); err != nil || !found || got.Value != int64(41) {
		t.Fatalf("store(string alias) = %#v found=%v err=%v, want 41", got, found, err)
	}
}

func TestDictionaryOperatorsEnforceAccessThroughCanonicalKeyAliases(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	stringKey := object.Object{Kind: object.StringKind, Value: "vm_access_alias"}
	nameKey := object.Object{Kind: object.ImmediateNameKind, Value: "vm_access_alias"}
	value := object.Object{Kind: object.IntegerKind, Value: int64(31)}

	for _, tc := range []struct {
		name     string
		op       string
		mode     object.Access
		operands []object.Object
	}{
		{"get-executeonly", "get", object.ExecuteOnly, []object.Object{{Kind: object.DictionaryKind}, nameKey}},
		{"known-noaccess", "known", object.NoAccess, []object.Object{{Kind: object.DictionaryKind}, nameKey}},
		{"put-readonly", "put", object.ReadOnly, []object.Object{{Kind: object.DictionaryKind}, nameKey, value}},
		{"undef-readonly", "undef", object.ReadOnly, []object.Object{{Kind: object.DictionaryKind}, nameKey}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			context, err := NewExecutionContext(8, 4, 40)
			if err != nil {
				t.Fatal(err)
			}
			dictionary, err := object.NewDictionary(2)
			if err != nil {
				t.Fatal(err)
			}
			if err := dictionary.Put(stringKey, value); err != nil {
				t.Fatal(err)
			}
			if err := dictionary.SetAccess(tc.mode); err != nil {
				t.Fatal(err)
			}
			tc.operands[0].Value = dictionary
			for _, operand := range tc.operands {
				if err := context.OperandStack.Push(operand); err != nil {
					t.Fatal(err)
				}
			}
			beforeOperands := append([]object.Object(nil), context.OperandStack.values...)
			beforeEntries := dictionary.Entries()
			if err := registry.Execute(tc.op, context); err == nil {
				t.Fatalf("%s succeeded despite dictionary access %d", tc.op, tc.mode)
			}
			if !reflect.DeepEqual(context.OperandStack.values, beforeOperands) {
				t.Fatalf("%s failure changed operands", tc.op)
			}
			if !reflect.DeepEqual(dictionary.Entries(), beforeEntries) {
				t.Fatalf("%s failure changed dictionary entries", tc.op)
			}
		})
	}

	// A denied read in the top scope must not silently expose an outer alias.
	context, err := NewExecutionContext(8, 4, 40)
	if err != nil {
		t.Fatal(err)
	}
	outer, _ := object.NewDictionary(1)
	inner, _ := object.NewDictionary(1)
	if err := outer.Put(stringKey, value); err != nil {
		t.Fatal(err)
	}
	if err := inner.Put(object.Object{Kind: object.LiteralNameKind, Value: "vm_access_alias"}, object.Object{Kind: object.IntegerKind, Value: int64(99)}); err != nil {
		t.Fatal(err)
	}
	if err := inner.SetAccess(object.ExecuteOnly); err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(outer); err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(inner); err != nil {
		t.Fatal(err)
	}

	for _, op := range []string{"load", "where"} {
		t.Run("blocked-inner-"+op, func(t *testing.T) {
			context.OperandStack.Clear()
			lookup := object.Object{Kind: object.NameKind, Value: "vm_access_alias", Executable: true}
			if op == "where" {
				lookup = object.Object{Kind: object.StringKind, Value: "vm_access_alias"}
			}
			if err := context.OperandStack.Push(lookup); err != nil {
				t.Fatal(err)
			}
			before := append([]object.Object(nil), context.OperandStack.values...)
			if err := registry.Execute(op, context); err == nil {
				t.Fatalf("%s fell through ExecuteOnly inner dictionary to outer alias", op)
			}
			if !reflect.DeepEqual(context.OperandStack.values, before) {
				t.Fatalf("%s failure changed operands", op)
			}
		})
	}
}

func TestDictionaryOperatorsRespectReadOnlyInnerScopeForLoadWhereAndStore(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(12, 6, 100)
	if err != nil {
		t.Fatal(err)
	}
	outer, err := object.NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	inner, err := object.NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	key := object.Object{Kind: object.StringKind, Value: "scope_permission"}
	alias := object.Object{Kind: object.LiteralNameKind, Value: "scope_permission"}
	outerValue := object.Object{Kind: object.IntegerKind, Value: int64(10)}
	innerValue := object.Object{Kind: object.IntegerKind, Value: int64(20)}
	if err := outer.Put(key, outerValue); err != nil {
		t.Fatal(err)
	}
	if err := inner.Put(alias, innerValue); err != nil {
		t.Fatal(err)
	}
	if err := inner.SetAccess(object.ReadOnly); err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(outer); err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(inner); err != nil {
		t.Fatal(err)
	}

	// A readable inner binding shadows the outer binding for load and where.
	if err := context.OperandStack.Push(object.Object{Kind: object.NameKind, Value: "scope_permission", Executable: true}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("load", context); err != nil {
		t.Fatalf("load from ReadOnly inner scope: %v", err)
	}
	loaded, err := context.OperandStack.Pop()
	if err != nil || loaded.Value != int64(20) {
		t.Fatalf("load result = %#v err=%v", loaded, err)
	}

	if err := context.OperandStack.Push(key); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("where", context); err != nil {
		t.Fatalf("where in ReadOnly inner scope: %v", err)
	}
	found, _ := context.OperandStack.Pop()
	foundDictionary, _ := context.OperandStack.Pop()
	if found.Kind != object.BooleanKind || found.Value != true || foundDictionary.Value != inner {
		t.Fatalf("where result = dictionary %#v, found %#v; want inner dictionary", foundDictionary, found)
	}

	// Store must fail on the nearest ReadOnly binding, not mutate the outer one.
	replacement := object.Object{Kind: object.IntegerKind, Value: int64(30)}
	if err := context.OperandStack.Push(alias); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(replacement); err != nil {
		t.Fatal(err)
	}
	beforeOperands := append([]object.Object(nil), context.OperandStack.values...)
	beforeInner, beforeOuter := inner.Entries(), outer.Entries()
	if err := registry.Execute("store", context); err == nil {
		t.Fatal("store unexpectedly modified a ReadOnly inner binding")
	}
	if !reflect.DeepEqual(context.OperandStack.values, beforeOperands) {
		t.Fatal("failed store changed operand stack")
	}
	if !reflect.DeepEqual(inner.Entries(), beforeInner) || !reflect.DeepEqual(outer.Entries(), beforeOuter) {
		t.Fatal("failed store changed inner or outer dictionary")
	}

	// A missing key is still defined in the current (inner) scope, where the
	// ReadOnly permission rejects the write without falling back to outer.
	missing := object.Object{Kind: object.LiteralNameKind, Value: "new_inner_key"}
	if err := context.OperandStack.Push(missing); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(replacement); err != nil {
		t.Fatal(err)
	}
	beforeOperands = append([]object.Object(nil), context.OperandStack.values...)
	if err := registry.Execute("store", context); err == nil {
		t.Fatal("store unexpectedly defined a missing key in ReadOnly inner scope")
	}
	if !reflect.DeepEqual(context.OperandStack.values, beforeOperands) {
		t.Fatal("failed missing-key store changed operand stack")
	}
	if _, found, err := outer.Get(missing); err != nil || found {
		t.Fatalf("missing key leaked into outer scope: found=%v err=%v", found, err)
	}
}

func TestDictionaryStoreCapacityAndInvalidKeyFailuresAreAtomic(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, tc := range []struct {
		name string
		key  object.Object
	}{
		{"capacity", object.Object{Kind: object.LiteralNameKind, Value: "not_present"}},
		{"invalid-null-key", object.Object{Kind: object.NullKind}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			context, err := NewExecutionContext(8, 4, 40)
			if err != nil {
				t.Fatal(err)
			}
			dictionary, err := object.NewDictionary(1)
			if err != nil {
				t.Fatal(err)
			}
			existing := object.Object{Kind: object.LiteralNameKind, Value: "already_full"}
			if err := dictionary.Put(existing, object.Object{Kind: object.IntegerKind, Value: int64(1)}); err != nil {
				t.Fatal(err)
			}
			if err := context.DictionaryStack.Push(dictionary); err != nil {
				t.Fatal(err)
			}
			value := object.Object{Kind: object.IntegerKind, Value: int64(2)}
			if err := context.OperandStack.Push(tc.key); err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(value); err != nil {
				t.Fatal(err)
			}
			beforeOperands := append([]object.Object(nil), context.OperandStack.values...)
			beforeEntries := dictionary.Entries()
			if err := registry.Execute("store", context); err == nil {
				t.Fatalf("store unexpectedly succeeded for %s", tc.name)
			}
			if !reflect.DeepEqual(context.OperandStack.values, beforeOperands) {
				t.Fatalf("%s failure changed operands", tc.name)
			}
			if !reflect.DeepEqual(dictionary.Entries(), beforeEntries) {
				t.Fatalf("%s failure changed dictionary", tc.name)
			}
			if dictionary.Len() != dictionary.Capacity() {
				t.Fatalf("%s failure changed dictionary length/capacity: %d/%d", tc.name, dictionary.Len(), dictionary.Capacity())
			}
		})
	}
}

func TestDictionaryCopyOperatorCanonicalAliasesAndReadOnlySource(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(6, 4, 60)
	if err != nil {
		t.Fatal(err)
	}
	source, _ := object.NewDictionary(2)
	destination, _ := object.NewDictionary(2)
	stringKey := object.Object{Kind: object.StringKind, Value: "copy_alias"}
	nameAlias := object.Object{Kind: object.ImmediateNameKind, Value: "copy_alias"}
	integerKey := object.Object{Kind: object.IntegerKind, Value: int64(9)}
	realAlias := object.Object{Kind: object.RealKind, Value: float64(9)}
	if err := source.Put(nameAlias, object.Object{Kind: object.IntegerKind, Value: int64(22)}); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(realAlias, object.Object{Kind: object.IntegerKind, Value: int64(33)}); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(stringKey, object.Object{Kind: object.IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(integerKey, object.Object{Kind: object.IntegerKind, Value: int64(2)}); err != nil {
		t.Fatal(err)
	}
	if err := source.SetAccess(object.ReadOnly); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: source}); err != nil {
		t.Fatal(err)
	}
	destinationOperand := object.Object{Kind: object.DictionaryKind, Value: destination}
	if err := context.OperandStack.Push(destinationOperand); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("copy", context); err != nil {
		t.Fatalf("copy from ReadOnly source: %v", err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("result stack depth = %d, want 1", context.OperandStack.Len())
	}
	result, err := context.OperandStack.Peek(0)
	if err != nil || result.Value != destination {
		t.Fatalf("copy result = %#v err=%v", result, err)
	}
	if destination.Len() != 2 {
		t.Fatalf("destination len = %d, want 2 (aliases replace)", destination.Len())
	}
	if got, found, err := destination.Get(object.Object{Kind: object.LiteralNameKind, Value: "copy_alias"}); err != nil || !found || got.Value != int64(22) {
		t.Fatalf("name alias replacement = %#v found=%v err=%v", got, found, err)
	}
	if got, found, err := destination.Get(object.Object{Kind: object.IntegerKind, Value: int64(9)}); err != nil || !found || got.Value != int64(33) {
		t.Fatalf("numeric alias replacement = %#v found=%v err=%v", got, found, err)
	}
	if source.Access() != object.ReadOnly {
		t.Fatalf("source access changed to %v", source.Access())
	}
}

func TestDictionaryCopyOperatorSelfCopyPermissionMatrix(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, mode := range []object.Access{object.ReadWrite, object.ReadOnly, object.ExecuteOnly, object.NoAccess} {
		t.Run(fmt.Sprintf("access-%d", mode), func(t *testing.T) {
			context, err := NewExecutionContext(4, 4, 40)
			if err != nil {
				t.Fatal(err)
			}
			dictionary, _ := object.NewDictionary(1)
			key := object.Object{Kind: object.LiteralNameKind, Value: "self"}
			if err := dictionary.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(44)}); err != nil {
				t.Fatal(err)
			}
			if err := dictionary.SetAccess(mode); err != nil {
				t.Fatal(err)
			}
			operand := object.Object{Kind: object.DictionaryKind, Value: dictionary}
			if err := context.OperandStack.Push(operand); err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(operand); err != nil {
				t.Fatal(err)
			}
			before := append([]object.Object(nil), context.OperandStack.values...)
			beforeEntries := dictionary.Entries()
			beforeLength, beforeCapacity := dictionary.Len(), dictionary.Capacity()
			err = registry.Execute("copy", context)
			if mode == object.ReadWrite {
				if err != nil {
					t.Fatalf("ReadWrite self-copy failed: %v", err)
				}
				if context.OperandStack.Len() != 1 {
					t.Fatalf("successful self-copy stack depth = %d", context.OperandStack.Len())
				}
				result, _ := context.OperandStack.Peek(0)
				if result.Value != dictionary {
					t.Fatal("self-copy did not return original dictionary")
				}
			} else {
				if err == nil {
					t.Fatalf("self-copy bypassed access mode %d", mode)
				}
				if !reflect.DeepEqual(context.OperandStack.values, before) {
					t.Fatal("failed self-copy changed operands")
				}
			}
			if !reflect.DeepEqual(dictionary.Entries(), beforeEntries) {
				t.Fatal("self-copy changed dictionary entries")
			}
			if dictionary.Len() != beforeLength || dictionary.Capacity() != beforeCapacity {
				t.Fatalf("self-copy changed len/capacity: got %d/%d want %d/%d",
					dictionary.Len(), dictionary.Capacity(), beforeLength, beforeCapacity)
			}
			if dictionary.Access() != mode {
				t.Fatal("self-copy changed dictionary access")
			}
		})
	}
}

func TestDictionaryCopyOperatorCapacityAliasMergeAndOverflowAreAtomic(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	t.Run("alias merge at exact capacity", func(t *testing.T) {
		context, _ := NewExecutionContext(4, 4, 40)
		source, _ := object.NewDictionary(2)
		destination, _ := object.NewDictionary(2)
		if err := source.Put(object.Object{Kind: object.StringKind, Value: "same"}, object.Object{Kind: object.IntegerKind, Value: int64(5)}); err != nil {
			t.Fatal(err)
		}
		if err := source.Put(object.Object{Kind: object.RealKind, Value: float64(3)}, object.Object{Kind: object.IntegerKind, Value: int64(6)}); err != nil {
			t.Fatal(err)
		}
		if err := destination.Put(object.Object{Kind: object.LiteralNameKind, Value: "same"}, object.Object{Kind: object.IntegerKind, Value: int64(1)}); err != nil {
			t.Fatal(err)
		}
		if err := destination.Put(object.Object{Kind: object.IntegerKind, Value: int64(3)}, object.Object{Kind: object.IntegerKind, Value: int64(2)}); err != nil {
			t.Fatal(err)
		}
		_ = context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: source})
		_ = context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: destination})
		if err := registry.Execute("copy", context); err != nil {
			t.Fatalf("alias merge at capacity: %v", err)
		}
		if destination.Len() != 2 || destination.Capacity() != 2 {
			t.Fatalf("destination len/capacity = %d/%d", destination.Len(), destination.Capacity())
		}
	})

	t.Run("genuine overflow", func(t *testing.T) {
		context, _ := NewExecutionContext(4, 4, 40)
		source, _ := object.NewDictionary(2)
		destination, _ := object.NewDictionary(1)
		if err := source.Put(object.Object{Kind: object.LiteralNameKind, Value: "new"}, object.Object{Kind: object.IntegerKind, Value: int64(8)}); err != nil {
			t.Fatal(err)
		}
		if err := destination.Put(object.Object{Kind: object.LiteralNameKind, Value: "kept"}, object.Object{Kind: object.IntegerKind, Value: int64(7)}); err != nil {
			t.Fatal(err)
		}
		_ = context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: source})
		_ = context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: destination})
		beforeOperands := append([]object.Object(nil), context.OperandStack.values...)
		beforeEntries := destination.Entries()
		if err := registry.Execute("copy", context); err == nil {
			t.Fatal("copy unexpectedly exceeded destination capacity")
		}
		if !reflect.DeepEqual(context.OperandStack.values, beforeOperands) {
			t.Fatal("overflow failure changed operands")
		}
		if !reflect.DeepEqual(destination.Entries(), beforeEntries) {
			t.Fatal("overflow failure changed destination")
		}

		// Repair the destination without rebuilding the operand stack, then
		// retry the same copy. A failed attempt must not poison later execution.
		if _, found, err := destination.Delete(object.Object{Kind: object.LiteralNameKind, Value: "kept"}); err != nil || !found {
			t.Fatalf("remove destination-only entry before retry: found=%v err=%v", found, err)
		}
		if err := registry.Execute("copy", context); err != nil {
			t.Fatalf("copy retry after freeing capacity failed: %v", err)
		}
		if context.OperandStack.Len() != 1 {
			t.Fatalf("successful retry operand depth=%d; want 1", context.OperandStack.Len())
		}
		result, err := context.OperandStack.Peek(0)
		if err != nil || result.Kind != object.DictionaryKind || result.Value != destination {
			t.Fatalf("successful retry result=%#v err=%v; want destination", result, err)
		}
		if got, found, err := destination.Get(object.Object{Kind: object.LiteralNameKind, Value: "new"}); err != nil || !found || got.Value != int64(8) {
			t.Fatalf("retried copy source entry=%#v found=%v err=%v; want 8", got, found, err)
		}
	})
}

func TestDictionaryCopyOperatorMalformedAndMixedOperandsAreAtomic(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	newWritableDictionary := func() *object.Dictionary {
		dictionary, err := object.NewDictionary(1)
		if err != nil {
			t.Fatal(err)
		}
		return dictionary
	}
	for _, tc := range []struct {
		name        string
		source      object.Object
		destination object.Object
	}{
		{"malformed source payload", object.Object{Kind: object.DictionaryKind, Value: "not a dictionary"}, object.Object{Kind: object.DictionaryKind, Value: newWritableDictionary()}},
		{"nil source dictionary payload", object.Object{Kind: object.DictionaryKind, Value: (*object.Dictionary)(nil)}, object.Object{Kind: object.DictionaryKind, Value: newWritableDictionary()}},
		{"nil destination dictionary payload", object.Object{Kind: object.DictionaryKind, Value: newWritableDictionary()}, object.Object{Kind: object.DictionaryKind, Value: (*object.Dictionary)(nil)}},
		{"malformed destination payload", object.Object{Kind: object.DictionaryKind, Value: newWritableDictionary()}, object.Object{Kind: object.DictionaryKind, Value: "not a dictionary"}},
		{"dictionary source with array destination", object.Object{Kind: object.DictionaryKind, Value: newWritableDictionary()}, object.Object{Kind: object.ArrayKind}},
		{"array source with dictionary destination", object.Object{Kind: object.ArrayKind}, object.Object{Kind: object.DictionaryKind, Value: newWritableDictionary()}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			context, err := NewExecutionContext(4, 4, 40)
			if err != nil {
				t.Fatal(err)
			}
			var destinationDictionary *object.Dictionary
			var beforeEntries []object.Entry
			if dictionary, ok := tc.destination.Value.(*object.Dictionary); ok && dictionary != nil {
				destinationDictionary = dictionary
				keepKey := object.Object{Kind: object.LiteralNameKind, Value: "keep"}
				if err := dictionary.Put(keepKey, object.Object{Kind: object.IntegerKind, Value: int64(77)}); err != nil {
					t.Fatal(err)
				}
				beforeEntries = dictionary.Entries()
			}
			if err := context.OperandStack.Push(tc.source); err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(tc.destination); err != nil {
				t.Fatal(err)
			}
			before := append([]object.Object(nil), context.OperandStack.values...)
			if err := registry.Execute("copy", context); err == nil {
				t.Fatal("copy unexpectedly accepted malformed/mixed operands")
			}
			if !reflect.DeepEqual(context.OperandStack.values, before) {
				t.Fatal("failed copy changed operands")
			}
			if destinationDictionary != nil && !reflect.DeepEqual(destinationDictionary.Entries(), beforeEntries) {
				t.Fatal("failed copy changed valid destination dictionary")
			}
		})
	}
}

// TestDictionaryCopyOperatorEncodedNameIdentityIntegration verifies that the
// VM copy operator preserves the object-layer identity of encoded system names.
func TestDictionaryCopyOperatorEncodedNameIdentityIntegration(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(4, 4, 40)
	if err != nil {
		t.Fatal(err)
	}

	source, err := object.NewDictionary(4)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}

	encodedCurrentLiteral := object.Object{Kind: object.EncodedNameKind, Value: lexer.EncodedSystemName{Index: 42, Literal: true}}
	encodedCurrentExecutable := object.Object{Kind: object.EncodedNameKind, Value: lexer.EncodedSystemName{Index: 42, Literal: false}}
	encodedGetLiteral := object.Object{Kind: object.EncodedNameKind, Value: lexer.EncodedSystemName{Index: 75, Literal: true}}
	encodedGetExecutable := object.Object{Kind: object.EncodedNameKind, Value: lexer.EncodedSystemName{Index: 75, Literal: false}}
	currentKey := object.Object{Kind: object.LiteralNameKind, Value: "currentshared"}
	getKey := object.Object{Kind: object.LiteralNameKind, Value: "get"}
	value := func(n int64) object.Object { return object.Object{Kind: object.IntegerKind, Value: n} }

	for _, item := range []struct{ key, val object.Object }{
		{encodedCurrentLiteral, value(10)},
		{encodedCurrentExecutable, value(11)},
		{encodedGetLiteral, value(20)},
		{encodedGetExecutable, value(21)},
	} {
		if err := source.Put(item.key, item.val); err != nil {
			t.Fatalf("source Put(%v): %v", item.key, err)
		}
	}
	if source.Len() != 2 {
		t.Fatalf("source Len = %d, want two resolved system-name identities", source.Len())
	}
	if err := destination.Put(currentKey, value(1)); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(getKey, value(2)); err != nil {
		t.Fatal(err)
	}

	if err := context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: source}); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: destination}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("copy", context); err != nil {
		t.Fatalf("dictionary copy: %v", err)
	}

	if context.OperandStack.Len() != 1 {
		t.Fatalf("operand stack Len = %d, want 1", context.OperandStack.Len())
	}
	result, err := context.OperandStack.Peek(0)
	if err != nil || result.Kind != object.DictionaryKind || result.Value != destination {
		t.Fatalf("copy result = %#v, err=%v; want original destination dictionary", result, err)
	}
	if destination.Len() != 2 {
		t.Fatalf("destination Len = %d, want 2", destination.Len())
	}
	for _, check := range []struct {
		keys []object.Object
		want int64
	}{
		{[]object.Object{currentKey, encodedCurrentLiteral, encodedCurrentExecutable}, 11},
		{[]object.Object{getKey, encodedGetLiteral, encodedGetExecutable}, 21},
	} {
		for _, key := range check.keys {
			got, found, err := destination.Get(key)
			if err != nil || !found || got.Value != check.want {
				t.Fatalf("destination.Get(%v) = %#v, found=%v, err=%v; want %d", key.Kind, got, found, err, check.want)
			}
		}
	}
}

// TestDictionaryKnownAndWhereResolveEncodedSystemNameAliases checks that
// dictionary membership and scope lookup share the resolved EncodedName identity.
func TestDictionaryKnownAndWhereResolveEncodedSystemNameAliases(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(12, 4, 60)
	if err != nil {
		t.Fatal(err)
	}
	outer, err := object.NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	inner, err := object.NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}

	encoded := func(index uint32, literal bool) object.Object {
		return object.Object{Kind: object.EncodedNameKind, Value: lexer.EncodedSystemName{Index: index, Literal: literal}}
	}
	literal := func(name string) object.Object { return object.Object{Kind: object.LiteralNameKind, Value: name} }
	value := func(n int64) object.Object { return object.Object{Kind: object.IntegerKind, Value: n} }
	currentLiteral, currentExecutable := encoded(42, true), encoded(42, false)
	getLiteral, getExecutable := encoded(75, true), encoded(75, false)

	if err := outer.Put(currentLiteral, value(10)); err != nil {
		t.Fatal(err)
	}
	if err := outer.Put(getLiteral, value(20)); err != nil {
		t.Fatal(err)
	}
	if err := inner.Put(currentExecutable, value(11)); err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(outer); err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(inner); err != nil {
		t.Fatal(err)
	}

	push := func(items ...object.Object) {
		t.Helper()
		context.OperandStack.Clear()
		for _, item := range items {
			if err := context.OperandStack.Push(item); err != nil {
				t.Fatalf("push %s: %v", item.Kind, err)
			}
		}
	}
	execute := func(name string) {
		t.Helper()
		if err := registry.Execute(name, context); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}

	// known must resolve both encoded forms and the ordinary canonical name.
	for _, key := range []object.Object{currentLiteral, currentExecutable, literal("currentshared"), getLiteral, getExecutable, literal("get")} {
		push(object.Object{Kind: object.DictionaryKind, Value: outer}, key)
		execute("known")
		got, err := context.OperandStack.Pop()
		if err != nil || got.Kind != object.BooleanKind || got.Value != true {
			t.Fatalf("known(%s) = %#v, err=%v; want true", key.Kind, got, err)
		}
	}
	push(object.Object{Kind: object.DictionaryKind, Value: inner}, getExecutable)
	execute("known")
	if got, _ := context.OperandStack.Pop(); got.Kind != object.BooleanKind || got.Value != false {
		t.Fatalf("known for absent encoded identity = %#v, want false", got)
	}

	// where must return the nearest dictionary for the shared index, regardless
	// of which encoded representation is used for lookup.
	for _, key := range []object.Object{currentLiteral, currentExecutable, literal("currentshared")} {
		push(key)
		execute("where")
		found, err := context.OperandStack.Pop()
		dict, dictErr := context.OperandStack.Pop()
		if err != nil || dictErr != nil || found.Kind != object.BooleanKind || found.Value != true ||
			dict.Kind != object.DictionaryKind || dict.Value != inner {
			t.Fatalf("where(%s) = dictionary %#v, found %#v, errors %v/%v; want inner,true", key.Kind, dict, found, dictErr, err)
		}
	}
	// The second identity remains independently resolvable in the outer scope.
	for _, key := range []object.Object{getLiteral, getExecutable, literal("get")} {
		push(key)
		execute("where")
		found, _ := context.OperandStack.Pop()
		dict, _ := context.OperandStack.Pop()
		if found.Kind != object.BooleanKind || found.Value != true || dict.Value != outer {
			t.Fatalf("where(%s) = %#v, %#v; want outer,true", key.Kind, dict, found)
		}
	}

	push(encoded(230, false))
	if err := registry.Execute("where", context); err == nil || !strings.Contains(err.Error(), "not defined by the PostScript system-name table") {
		t.Fatalf("where for unknown encoded index error = %v; want unknown-system-name error", err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("unknown encoded where changed operand depth to %d, want 1", context.OperandStack.Len())
	}
	context.OperandStack.Clear()
}

// TestDictionaryOperatorsShareEncodedNameIdentityAcrossLifecycle verifies
// get/put/known/undef all use one resolved identity for EncodedName aliases.
func TestDictionaryOperatorsShareEncodedNameIdentityAcrossLifecycle(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(8, 6, 80)
	if err != nil {
		t.Fatal(err)
	}
	dictionary, err := object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	dictObject := object.Object{Kind: object.DictionaryKind, Value: dictionary}
	encoded := func(literal bool) object.Object {
		return object.Object{Kind: object.EncodedNameKind, Value: lexer.EncodedSystemName{Index: 42, Literal: literal}}
	}
	literal := object.Object{Kind: object.LiteralNameKind, Value: "currentshared"}
	first := object.Object{Kind: object.IntegerKind, Value: int64(10)}
	second := object.Object{Kind: object.IntegerKind, Value: int64(20)}
	third := object.Object{Kind: object.IntegerKind, Value: int64(30)}
	push := func(items ...object.Object) {
		t.Helper()
		context.OperandStack.Clear()
		for _, item := range items {
			if err := context.OperandStack.Push(item); err != nil {
				t.Fatalf("push %s: %v", item.Kind, err)
			}
		}
	}
	execute := func(name string) {
		t.Helper()
		if err := registry.Execute(name, context); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
	}
	assertKnown := func(key object.Object, want bool) {
		t.Helper()
		push(dictObject, key)
		execute("known")
		got, err := context.OperandStack.Pop()
		if err != nil || got.Kind != object.BooleanKind || got.Value != want {
			t.Fatalf("known(%s) = %#v, err=%v; want %v", key.Kind, got, err, want)
		}
		if context.OperandStack.Len() != 0 {
			t.Fatal("known left unexpected operands")
		}
	}

	// Seed using encoded literal form; executable and canonical names must read it.
	if err := dictionary.Put(encoded(true), first); err != nil {
		t.Fatal(err)
	}
	for _, key := range []object.Object{encoded(true), encoded(false), literal} {
		push(dictObject, key)
		execute("get")
		got, err := context.OperandStack.Pop()
		if err != nil || got.Kind != object.IntegerKind || got.Value != int64(10) {
			t.Fatalf("get(%s) = %#v, err=%v; want 10", key.Kind, got, err)
		}
	}
	assertKnown(encoded(false), true)
	assertKnown(literal, true)

	// Update the same key through its canonical spelling without growing the dictionary.
	push(dictObject, literal, second)
	execute("put")
	if dictionary.Len() != 1 {
		t.Fatalf("put alias grew dictionary to %d entries", dictionary.Len())
	}
	push(dictObject, encoded(false))
	execute("get")
	if got, _ := context.OperandStack.Pop(); got.Value != int64(20) {
		t.Fatalf("get after aliased put = %#v; want 20", got)
	}

	// Delete through the other encoded representation; every alias must disappear.
	push(dictObject, encoded(true))
	execute("undef")
	if dictionary.Len() != 0 {
		t.Fatalf("undef left %d entries", dictionary.Len())
	}
	assertKnown(encoded(false), false)
	assertKnown(literal, false)

	// A deleted slot is reusable through put, and the new value remains visible to all aliases.
	push(dictObject, encoded(false), third)
	execute("put")
	if dictionary.Len() != 1 {
		t.Fatalf("put after undef left %d entries; want 1", dictionary.Len())
	}
	for _, key := range []object.Object{encoded(true), encoded(false), literal} {
		push(dictObject, key)
		execute("get")
		got, err := context.OperandStack.Pop()
		if err != nil || got.Kind != object.IntegerKind || got.Value != int64(30) {
			t.Fatalf("get after reinsertion (%s) = %#v, err=%v; want 30", key.Kind, got, err)
		}
	}
	assertKnown(literal, true)
}

// TestDictionaryCopyPreservesNestedDictionaryReferenceIdentity verifies that
// dictionary copy is shallow: nested dictionary objects remain shared references.
func TestDictionaryCopyPreservesNestedDictionaryReferenceIdentity(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(10, 6, 100)
	if err != nil {
		t.Fatal(err)
	}

	source, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := object.NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	nested, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	replacedNested, err := object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}

	nestedKey := object.Object{Kind: object.LiteralNameKind, Value: "nested"}
	sharedKey := object.Object{Kind: object.LiteralNameKind, Value: "shared"}
	destinationOnlyKey := object.Object{Kind: object.LiteralNameKind, Value: "destination-only"}
	childKey := object.Object{Kind: object.LiteralNameKind, Value: "child-value"}
	childValue := object.Object{Kind: object.IntegerKind, Value: int64(41)}
	replacedValue := object.Object{Kind: object.IntegerKind, Value: int64(99)}

	if err := nested.Put(childKey, childValue); err != nil {
		t.Fatal(err)
	}
	if err := replacedNested.Put(childKey, replacedValue); err != nil {
		t.Fatal(err)
	}
	nestedObject := object.Object{Kind: object.DictionaryKind, Value: nested}
	replacedObject := object.Object{Kind: object.DictionaryKind, Value: replacedNested}
	if err := source.Put(nestedKey, nestedObject); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(sharedKey, nestedObject); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(nestedKey, replacedObject); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(destinationOnlyKey, object.Object{Kind: object.IntegerKind, Value: int64(7)}); err != nil {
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
	if err := registry.Execute("copy", context); err != nil {
		t.Fatalf("copy: %v", err)
	}

	if context.OperandStack.Len() != 1 {
		t.Fatalf("copy operand stack length = %d, want 1", context.OperandStack.Len())
	}
	result, err := context.OperandStack.Peek(0)
	if err != nil || result.Kind != object.DictionaryKind || result.Value != destination {
		t.Fatalf("copy result = %#v, err=%v; want destination", result, err)
	}
	if destination.Len() != 3 {
		t.Fatalf("destination length = %d, want 3 including destination-only key", destination.Len())
	}
	for _, key := range []object.Object{nestedKey, sharedKey} {
		got, found, err := destination.Get(key)
		if err != nil || !found || got.Kind != object.DictionaryKind || got.Value != nested {
			t.Fatalf("destination.Get(%v) = %#v found=%v err=%v; want shared nested reference", key.Value, got, found, err)
		}
	}
	if got, found, err := destination.Get(destinationOnlyKey); err != nil || !found || got.Value != int64(7) {
		t.Fatalf("destination-only entry = %#v found=%v err=%v", got, found, err)
	}

	// Mutating the nested dictionary through the copied destination reference
	// must be observable through the original source reference as well.
	newKey := object.Object{Kind: object.LiteralNameKind, Value: "added-after-copy"}
	newValue := object.Object{Kind: object.IntegerKind, Value: int64(52)}
	if err := context.OperandStack.Push(destinationObject); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(nestedKey); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("get", context); err != nil {
		t.Fatalf("get nested destination: %v", err)
	}
	if err := context.OperandStack.Push(newKey); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(newValue); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("put", context); err != nil {
		t.Fatalf("put nested destination: %v", err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("nested put left %d operands, want the destination result retained by copy", context.OperandStack.Len())
	}
	if got, err := context.OperandStack.Peek(0); err != nil || got.Kind != object.DictionaryKind || got.Value != destination {
		t.Fatalf("copy result after nested put = %#v, %v; want destination", got, err)
	}

	for label, dictionary := range map[string]*object.Dictionary{"source": source, "destination": destination} {
		gotObject, found, err := dictionary.Get(nestedKey)
		if err != nil || !found || gotObject.Value != nested {
			t.Fatalf("%s lost nested reference: %#v found=%v err=%v", label, gotObject, found, err)
		}
		got, found, err := nested.Get(newKey)
		if err != nil || !found || got.Value != int64(52) {
			t.Fatalf("%s nested mutation = %#v found=%v err=%v; want 52", label, got, found, err)
		}
	}

	// Replacing the source's outer binding after copy must not rewrite the
	// destination's outer binding, even though both previously referenced
	// the same nested object.
	otherNested, err := object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := source.Put(nestedKey, object.Object{Kind: object.DictionaryKind, Value: otherNested}); err != nil {
		t.Fatal(err)
	}
	sourceBinding, _, _ := source.Get(nestedKey)
	destinationBinding, _, _ := destination.Get(nestedKey)
	if sourceBinding.Value != otherNested || destinationBinding.Value != nested {
		t.Fatalf("outer binding replacement leaked across dictionaries: source=%p destination=%p", sourceBinding.Value, destinationBinding.Value)
	}
}

// TestDictionaryCopyPreservesCompositeValueReferenceIdentity verifies that
// dictionary copy keeps references to nested arrays, strings, and procedures.
func TestDictionaryCopyPreservesCompositeValueReferenceIdentity(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(10, 6, 100)
	if err != nil {
		t.Fatal(err)
	}

	source, err := object.NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := object.NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}

	nestedArray := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(11)}})
	nestedString := object.StringFromText("before")
	procedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{{Kind: object.IntegerKind, Value: int64(33)}}}
	arrayKey := object.Object{Kind: object.LiteralNameKind, Value: "array"}
	stringKey := object.Object{Kind: object.LiteralNameKind, Value: "string"}
	procedureKey := object.Object{Kind: object.LiteralNameKind, Value: "procedure"}

	if err := source.Put(arrayKey, object.Object{Kind: object.ArrayKind, Value: nestedArray}); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(stringKey, object.Object{Kind: object.StringKind, Value: nestedString}); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(procedureKey, procedure); err != nil {
		t.Fatal(err)
	}

	sourceOperand := object.Object{Kind: object.DictionaryKind, Value: source}
	destinationOperand := object.Object{Kind: object.DictionaryKind, Value: destination}
	if err := context.OperandStack.Push(sourceOperand); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(destinationOperand); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("copy", context); err != nil {
		t.Fatalf("copy: %v", err)
	}

	for _, check := range []struct {
		key  object.Object
		want any
	}{
		{arrayKey, nestedArray},
		{stringKey, nestedString},
	} {
		sourceValue, sourceFound, sourceErr := source.Get(check.key)
		destinationValue, destinationFound, destinationErr := destination.Get(check.key)
		if sourceErr != nil || destinationErr != nil || !sourceFound || !destinationFound {
			t.Fatalf("lookup %v: source found=%v err=%v; destination found=%v err=%v",
				check.key.Value, sourceFound, sourceErr, destinationFound, destinationErr)
		}
		if sourceValue.Value != check.want || destinationValue.Value != check.want {
			t.Fatalf("lookup %v lost composite identity: source=%p destination=%p want=%p",
				check.key.Value, sourceValue.Value, destinationValue.Value, check.want)
		}
	}

	sourceProcedure, sourceFound, sourceErr := source.Get(procedureKey)
	destinationProcedure, destinationFound, destinationErr := destination.Get(procedureKey)
	if sourceErr != nil || destinationErr != nil || !sourceFound || !destinationFound {
		t.Fatalf("procedure lookup: source found=%v err=%v; destination found=%v err=%v",
			sourceFound, sourceErr, destinationFound, destinationErr)
	}
	if sourceProcedure.Kind != object.ProcedureKind || destinationProcedure.Kind != object.ProcedureKind ||
		len(sourceProcedure.Children) != 1 || len(destinationProcedure.Children) != 1 ||
		&sourceProcedure.Children[0] != &procedure.Children[0] ||
		&destinationProcedure.Children[0] != &procedure.Children[0] {
		t.Fatal("procedure Children backing storage was not preserved through dictionary copy")
	}

	if err := nestedArray.Put(0, object.Object{Kind: object.IntegerKind, Value: int64(22)}); err != nil {
		t.Fatal(err)
	}
	if err := nestedString.Put(0, 'a'); err != nil {
		t.Fatal(err)
	}
	for label, dictionary := range map[string]*object.Dictionary{"source": source, "destination": destination} {
		arrayValue, _, _ := dictionary.Get(arrayKey)
		arrayContents, err := arrayValue.Value.(*object.Array).Values()
		if err != nil || arrayContents[0].Value != int64(22) {
			t.Fatalf("%s did not observe shared nested array mutation: %#v err=%v", label, arrayContents, err)
		}
		stringValue, _, _ := dictionary.Get(stringKey)
		text, err := stringValue.Value.(*object.String).Text()
		if err != nil || text != "aefore" {
			t.Fatalf("%s did not observe shared nested string mutation: %q err=%v", label, text, err)
		}
	}
}

// TestDictionaryCopyCapacityFailurePreservesDestinationAndOperands verifies
// that a failed dictionary copy is atomic at the VM operator boundary.
func TestDictionaryCopyCapacityFailurePreservesDestinationAndOperands(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(6, 4, 60)
	if err != nil {
		t.Fatal(err)
	}

	source, err := object.NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	sharedKey := object.Object{Kind: object.LiteralNameKind, Value: "shared-copy-key"}
	sourceOnlyKey := object.Object{Kind: object.LiteralNameKind, Value: "source-only"}
	destinationOnlyKey := object.Object{Kind: object.LiteralNameKind, Value: "destination-only"}
	one := object.Object{Kind: object.IntegerKind, Value: int64(1)}
	two := object.Object{Kind: object.IntegerKind, Value: int64(2)}
	three := object.Object{Kind: object.IntegerKind, Value: int64(3)}
	if err := source.Put(sharedKey, two); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(sourceOnlyKey, three); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(sharedKey, one); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(destinationOnlyKey, one); err != nil {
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
	beforeStack := append([]object.Object(nil), context.OperandStack.values...)
	beforeEntries := destination.Entries()

	if err := registry.Execute("copy", context); err == nil {
		t.Fatal("copy unexpectedly succeeded although merged entries exceed destination capacity")
	}
	if !reflect.DeepEqual(context.OperandStack.values, beforeStack) {
		t.Fatalf("failed copy changed operand stack: before=%#v after=%#v", beforeStack, context.OperandStack.values)
	}
	if !reflect.DeepEqual(destination.Entries(), beforeEntries) {
		t.Fatalf("failed copy changed destination entries: before=%#v after=%#v", beforeEntries, destination.Entries())
	}
	if destination.Len() != destination.Capacity() {
		t.Fatalf("destination length/capacity = %d/%d; want unchanged full dictionary", destination.Len(), destination.Capacity())
	}
	if got, found, err := destination.Get(sharedKey); err != nil || !found || got.Value != int64(1) {
		t.Fatalf("overlapping destination value after failed copy = %#v found=%v err=%v; want original 1", got, found, err)
	}
	if _, found, err := destination.Get(sourceOnlyKey); err != nil || found {
		t.Fatalf("source-only key appeared after failed copy: found=%v err=%v", found, err)
	}
}

// TestDictionaryAliasPutOverwriteUndefReinsertSequence verifies repeated
// alias-based updates and delete/reinsert cycles against a capacity-one dictionary.
func TestDictionaryAliasPutOverwriteUndefReinsertSequence(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(8, 6, 80)
	if err != nil {
		t.Fatal(err)
	}
	dictionary, err := object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	dictObject := object.Object{Kind: object.DictionaryKind, Value: dictionary}
	encoded := func(literal bool) object.Object {
		return object.Object{Kind: object.EncodedNameKind, Value: lexer.EncodedSystemName{Index: 42, Literal: literal}}
	}
	canonical := object.Object{Kind: object.LiteralNameKind, Value: "currentshared"}
	value := func(n int64) object.Object { return object.Object{Kind: object.IntegerKind, Value: n} }
	run := func(operator string, operands ...object.Object) {
		t.Helper()
		context.OperandStack.Clear()
		for _, operand := range operands {
			if err := context.OperandStack.Push(operand); err != nil {
				t.Fatalf("push %s: %v", operand.Kind, err)
			}
		}
		if err := registry.Execute(operator, context); err != nil {
			t.Fatalf("%s: %v", operator, err)
		}
	}
	runConsumed := func(operator string, operands ...object.Object) {
		t.Helper()
		run(operator, operands...)
		if context.OperandStack.Len() != 0 {
			t.Fatalf("%s left %d operands", operator, context.OperandStack.Len())
		}
	}
	assertValue := func(want int64) {
		t.Helper()
		for _, key := range []object.Object{encoded(true), encoded(false), canonical} {
			run("get", dictObject, key)
			got, err := context.OperandStack.Pop()
			if err != nil || got.Kind != object.IntegerKind || got.Value != want {
				t.Fatalf("get(%s) = %#v, err=%v; want %d", key.Kind, got, err, want)
			}
		}
		if dictionary.Len() != 1 || dictionary.Capacity() != 1 {
			t.Fatalf("dictionary len/capacity = %d/%d; want 1/1", dictionary.Len(), dictionary.Capacity())
		}
	}

	// Alternate all equivalent key representations; every put must replace
	// the existing entry rather than consume another capacity slot.
	for _, step := range []struct {
		key  object.Object
		want int64
	}{
		{encoded(true), 10},
		{canonical, 20},
		{encoded(false), 30},
		{canonical, 40},
	} {
		runConsumed("put", dictObject, step.key, value(step.want))
		assertValue(step.want)
	}

	// Delete using the executable encoded representation, then prove that a
	// different alias can reinsert into the same single available slot.
	runConsumed("undef", dictObject, encoded(false))
	if dictionary.Len() != 0 {
		t.Fatalf("undef left %d entries; want 0", dictionary.Len())
	}
	for _, key := range []object.Object{encoded(true), canonical} {
		run("known", dictObject, key)
		got, err := context.OperandStack.Pop()
		if err != nil || got.Kind != object.BooleanKind || got.Value != false {
			t.Fatalf("known after undef (%s) = %#v, err=%v; want false", key.Kind, got, err)
		}
	}
	runConsumed("put", dictObject, encoded(true), value(50))
	assertValue(50)

	// A second deletion/reinsertion cycle must continue to preserve the
	// capacity invariant and the single logical key identity.
	runConsumed("undef", dictObject, canonical)
	if dictionary.Len() != 0 {
		t.Fatalf("second undef left %d entries; want 0", dictionary.Len())
	}
	runConsumed("put", dictObject, canonical, value(60))
	assertValue(60)
}

// TestDictionaryUndefMissingKeyIsIdempotent verifies that undef of an absent
// key is a successful no-op and remains safe across repeated calls.
func TestDictionaryUndefMissingKeyIsIdempotent(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(6, 4, 40)
	if err != nil {
		t.Fatal(err)
	}
	dictionary, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	existingKey := object.Object{Kind: object.LiteralNameKind, Value: "still-here"}
	missingKey := object.Object{Kind: object.LiteralNameKind, Value: "already-absent"}
	existingValue := object.Object{Kind: object.IntegerKind, Value: int64(17)}
	if err := dictionary.Put(existingKey, existingValue); err != nil {
		t.Fatal(err)
	}
	dictObject := object.Object{Kind: object.DictionaryKind, Value: dictionary}

	for attempt := 1; attempt <= 3; attempt++ {
		context.OperandStack.Clear()
		if err := context.OperandStack.Push(dictObject); err != nil {
			t.Fatal(err)
		}
		if err := context.OperandStack.Push(missingKey); err != nil {
			t.Fatal(err)
		}
		beforeEntries := dictionary.Entries()
		if err := registry.Execute("undef", context); err != nil {
			t.Fatalf("undef absent key attempt %d: %v", attempt, err)
		}
		if context.OperandStack.Len() != 0 {
			t.Fatalf("undef attempt %d left %d operands", attempt, context.OperandStack.Len())
		}
		if !reflect.DeepEqual(dictionary.Entries(), beforeEntries) {
			t.Fatalf("undef attempt %d changed entries: before=%#v after=%#v", attempt, beforeEntries, dictionary.Entries())
		}
		if dictionary.Len() != 1 || dictionary.Capacity() != 2 {
			t.Fatalf("undef attempt %d changed len/capacity to %d/%d", attempt, dictionary.Len(), dictionary.Capacity())
		}
	}

	context.OperandStack.Clear()
	if err := context.OperandStack.Push(dictObject); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(missingKey); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("known", context); err != nil {
		t.Fatalf("known absent key: %v", err)
	}
	known, err := context.OperandStack.Pop()
	if err != nil || known.Kind != object.BooleanKind || known.Value != false {
		t.Fatalf("known(absent) = %#v, err=%v; want false", known, err)
	}
	context.OperandStack.Clear()
	if err := context.OperandStack.Push(dictObject); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(existingKey); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("get", context); err != nil {
		t.Fatalf("get preserved key: %v", err)
	}
	got, err := context.OperandStack.Pop()
	if err != nil || got.Kind != object.IntegerKind || got.Value != int64(17) {
		t.Fatalf("get(preserved) = %#v, err=%v; want 17", got, err)
	}
}

// TestDictionaryInvalidKeyFailuresDoNotPoisonSubsequentOperations checks
// failure atomicity across known/get/undef and proves the same dictionary
// remains usable immediately after each rejected key.
func TestDictionaryInvalidKeyFailuresDoNotPoisonSubsequentOperations(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(8, 4, 40)
	if err != nil {
		t.Fatal(err)
	}
	dictionary, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	existingKey := object.Object{Kind: object.LiteralNameKind, Value: "stable"}
	existingValue := object.Object{Kind: object.IntegerKind, Value: int64(29)}
	if err := dictionary.Put(existingKey, existingValue); err != nil {
		t.Fatal(err)
	}
	dictObject := object.Object{Kind: object.DictionaryKind, Value: dictionary}
	invalidKey := object.Object{Kind: object.NullKind}

	for _, operator := range []string{"known", "get", "undef"} {
		t.Run(operator, func(t *testing.T) {
			context.OperandStack.Clear()
			if err := context.OperandStack.Push(dictObject); err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(invalidKey); err != nil {
				t.Fatal(err)
			}
			beforeStack := append([]object.Object(nil), context.OperandStack.values...)
			beforeEntries := dictionary.Entries()
			if err := registry.Execute(operator, context); err == nil {
				t.Fatalf("%s unexpectedly accepted a null dictionary key", operator)
			}
			if !reflect.DeepEqual(context.OperandStack.values, beforeStack) {
				t.Fatalf("%s failure changed operands", operator)
			}
			if !reflect.DeepEqual(dictionary.Entries(), beforeEntries) {
				t.Fatalf("%s failure changed dictionary entries", operator)
			}
			if dictionary.Len() != 1 || dictionary.Capacity() != 2 {
				t.Fatalf("%s failure changed dictionary len/capacity: %d/%d", operator, dictionary.Len(), dictionary.Capacity())
			}

			context.OperandStack.Clear()
			if err := context.OperandStack.Push(dictObject); err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(existingKey); err != nil {
				t.Fatal(err)
			}
			if err := registry.Execute("known", context); err != nil {
				t.Fatalf("known after %s failure: %v", operator, err)
			}
			known, err := context.OperandStack.Pop()
			if err != nil || known.Kind != object.BooleanKind || known.Value != true {
				t.Fatalf("known after %s failure = %#v, err=%v; want true", operator, known, err)
			}

			context.OperandStack.Clear()
			if err := context.OperandStack.Push(dictObject); err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(existingKey); err != nil {
				t.Fatal(err)
			}
			if err := registry.Execute("get", context); err != nil {
				t.Fatalf("get after %s failure: %v", operator, err)
			}
			got, err := context.OperandStack.Pop()
			if err != nil || got.Kind != object.IntegerKind || got.Value != int64(29) {
				t.Fatalf("get after %s failure = %#v, err=%v; want 29", operator, got, err)
			}
		})
	}

	context.OperandStack.Clear()
	if err := context.OperandStack.Push(dictObject); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(existingKey); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("undef", context); err != nil {
		t.Fatalf("valid undef after invalid-key failures: %v", err)
	}
	if context.OperandStack.Len() != 0 || dictionary.Len() != 0 {
		t.Fatalf("valid undef after failures left stack=%d dictionary length=%d", context.OperandStack.Len(), dictionary.Len())
	}
}

// TestDictionaryOperatorPermissionMatrix locks down the distinction between
// readable and writable dictionary access modes at the operator boundary.
func TestDictionaryOperatorPermissionMatrix(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	key := object.Object{Kind: object.LiteralNameKind, Value: "permission_matrix"}
	value := object.Object{Kind: object.IntegerKind, Value: int64(41)}
	replacement := object.Object{Kind: object.IntegerKind, Value: int64(42)}

	for _, mode := range []object.Access{object.ReadWrite, object.ReadOnly, object.ExecuteOnly, object.NoAccess} {
		for _, operator := range []string{"known", "get", "put", "undef"} {
			name := fmt.Sprintf("access-%d/%s", mode, operator)
			t.Run(name, func(t *testing.T) {
				context, err := NewExecutionContext(8, 4, 40)
				if err != nil {
					t.Fatal(err)
				}
				dictionary, err := object.NewDictionary(2)
				if err != nil {
					t.Fatal(err)
				}
				if err := dictionary.Put(key, value); err != nil {
					t.Fatal(err)
				}
				if err := dictionary.SetAccess(mode); err != nil {
					t.Fatal(err)
				}
				dictObject := object.Object{Kind: object.DictionaryKind, Value: dictionary}
				operands := []object.Object{dictObject, key}
				if operator == "put" {
					operands = append(operands, replacement)
				}
				for _, operand := range operands {
					if err := context.OperandStack.Push(operand); err != nil {
						t.Fatal(err)
					}
				}
				beforeOperands := append([]object.Object(nil), context.OperandStack.values...)
				beforeEntries := dictionary.Entries()
				wantSuccess := mode == object.ReadWrite ||
					(mode == object.ReadOnly && (operator == "known" || operator == "get"))
				err = registry.Execute(operator, context)
				if wantSuccess {
					if err != nil {
						t.Fatalf("%s rejected access mode %d: %v", operator, mode, err)
					}
					switch operator {
					case "known":
						got, popErr := context.OperandStack.Pop()
						if popErr != nil || got.Kind != object.BooleanKind || got.Value != true {
							t.Fatalf("known result = %#v, err=%v; want true", got, popErr)
						}
					case "get":
						got, popErr := context.OperandStack.Pop()
						if popErr != nil || got.Kind != object.IntegerKind || got.Value != int64(41) {
							t.Fatalf("get result = %#v, err=%v; want 41", got, popErr)
						}
					case "put":
						if context.OperandStack.Len() != 0 {
							t.Fatalf("put left %d operands", context.OperandStack.Len())
						}
						got, found, getErr := dictionary.Get(key)
						if getErr != nil || !found || got.Value != int64(42) {
							t.Fatalf("put result = %#v found=%v err=%v", got, found, getErr)
						}
					case "undef":
						if context.OperandStack.Len() != 0 || dictionary.Len() != 0 {
							t.Fatalf("undef left stack=%d dictionary length=%d", context.OperandStack.Len(), dictionary.Len())
						}
					}
					return
				}
				if err == nil {
					t.Fatalf("%s unexpectedly succeeded with access mode %d", operator, mode)
				}
				if !reflect.DeepEqual(context.OperandStack.values, beforeOperands) {
					t.Fatalf("%s failure changed operands for access mode %d", operator, mode)
				}
				if !reflect.DeepEqual(dictionary.Entries(), beforeEntries) {
					t.Fatalf("%s failure changed entries for access mode %d", operator, mode)
				}
			})
		}
	}
}

// TestDictionaryCopyPermissionMatrixAndIntrospection verifies source and
// destination permissions for dictionary copy, plus metadata reads at every
// access level.
func TestDictionaryCopyPermissionMatrixAndIntrospection(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	key := object.Object{Kind: object.LiteralNameKind, Value: "copy-permission"}
	value := object.Object{Kind: object.IntegerKind, Value: int64(51)}
	modes := []object.Access{object.ReadWrite, object.ReadOnly, object.ExecuteOnly, object.NoAccess}

	for _, sourceMode := range modes {
		for _, destinationMode := range modes {
			name := fmt.Sprintf("source-%d/destination-%d", sourceMode, destinationMode)
			t.Run(name, func(t *testing.T) {
				context, err := NewExecutionContext(6, 4, 40)
				if err != nil {
					t.Fatal(err)
				}
				source, err := object.NewDictionary(2)
				if err != nil {
					t.Fatal(err)
				}
				destination, err := object.NewDictionary(2)
				if err != nil {
					t.Fatal(err)
				}
				if err := source.Put(key, value); err != nil {
					t.Fatal(err)
				}
				if err := destination.Put(object.Object{Kind: object.LiteralNameKind, Value: "keep"}, object.Object{Kind: object.IntegerKind, Value: int64(7)}); err != nil {
					t.Fatal(err)
				}
				if err := source.SetAccess(sourceMode); err != nil {
					t.Fatal(err)
				}
				if err := destination.SetAccess(destinationMode); err != nil {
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
				beforeStack := append([]object.Object(nil), context.OperandStack.values...)
				beforeEntries := destination.Entries()
				wantSuccess := (sourceMode == object.ReadWrite || sourceMode == object.ReadOnly) && destinationMode == object.ReadWrite
				err = registry.Execute("copy", context)
				if wantSuccess {
					if err != nil {
						t.Fatalf("copy rejected readable source/writable destination: %v", err)
					}
					if context.OperandStack.Len() != 1 {
						t.Fatalf("successful copy left %d stack items; want destination result", context.OperandStack.Len())
					}
					result, popErr := context.OperandStack.Pop()
					if popErr != nil || result.Value != destination {
						t.Fatalf("copy result = %#v, err=%v; want destination", result, popErr)
					}
					got, found, getErr := destination.Get(key)
					if getErr != nil || !found || got.Value != int64(51) {
						t.Fatalf("copied entry = %#v found=%v err=%v; want 51", got, found, getErr)
					}
					if destination.Len() != 2 {
						t.Fatalf("successful copy destination length = %d; want 2", destination.Len())
					}
					return
				}
				if err == nil {
					t.Fatalf("copy unexpectedly succeeded for source=%d destination=%d", sourceMode, destinationMode)
				}
				if !reflect.DeepEqual(context.OperandStack.values, beforeStack) {
					t.Fatalf("failed copy changed operands for source=%d destination=%d", sourceMode, destinationMode)
				}
				if !reflect.DeepEqual(destination.Entries(), beforeEntries) {
					t.Fatalf("failed copy changed destination for source=%d destination=%d", sourceMode, destinationMode)
				}
			})
		}
	}

	for _, mode := range modes {
		t.Run(fmt.Sprintf("metadata-access-%d", mode), func(t *testing.T) {
			context, err := NewExecutionContext(4, 2, 20)
			if err != nil {
				t.Fatal(err)
			}
			dictionary, err := object.NewDictionary(5)
			if err != nil {
				t.Fatal(err)
			}
			if err := dictionary.Put(key, value); err != nil {
				t.Fatal(err)
			}
			if err := dictionary.SetAccess(mode); err != nil {
				t.Fatal(err)
			}
			dictObject := object.Object{Kind: object.DictionaryKind, Value: dictionary}

			for _, operator := range []struct {
				name string
				want int64
			}{{"length", 1}, {"maxlength", 5}} {
				context.OperandStack.Clear()
				if err := context.OperandStack.Push(dictObject); err != nil {
					t.Fatal(err)
				}
				if err := registry.Execute(operator.name, context); err != nil {
					t.Fatalf("%s rejected access mode %d: %v", operator.name, mode, err)
				}
				got, popErr := context.OperandStack.Pop()
				if popErr != nil || got.Kind != object.IntegerKind || got.Value != operator.want {
					t.Fatalf("%s result = %#v, err=%v; want %d", operator.name, got, popErr, operator.want)
				}
				if context.OperandStack.Len() != 0 {
					t.Fatalf("%s left operands", operator.name)
				}
			}
			if dictionary.Len() != 1 || dictionary.Capacity() != 5 {
				t.Fatalf("metadata reads mutated dictionary: len=%d capacity=%d", dictionary.Len(), dictionary.Capacity())
			}
		})
	}
}

func TestDictionaryKnownAndUndefOperators(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(8, 2, 20)
	if err != nil {
		t.Fatal(err)
	}
	dictionary, err := object.NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	key := object.Object{Kind: object.LiteralNameKind, Value: "entry"}
	value := object.Object{Kind: object.IntegerKind, Value: int64(42)}
	if err := dictionary.Put(key, value); err != nil {
		t.Fatal(err)
	}

	// known consumes dictionary/key and reports true for a present key.
	if err := context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: dictionary}); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(key); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("known", context); err != nil {
		t.Fatal(err)
	}
	got, err := context.OperandStack.Pop()
	if err != nil || got.Kind != object.BooleanKind || got.Value != true {
		t.Fatalf("known existing = %#v, %v; want true", got, err)
	}

	// A string key and its name form share PostScript dictionary identity.
	if err := context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: dictionary}); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.StringKind, Value: "entry"}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("known", context); err != nil {
		t.Fatal(err)
	}
	got, err = context.OperandStack.Pop()
	if err != nil || got.Kind != object.BooleanKind || got.Value != true {
		t.Fatalf("known string alias = %#v, %v; want true", got, err)
	}

	// undef removes the key and consumes both operands.
	if err := context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: dictionary}); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(key); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("undef", context); err != nil {
		t.Fatal(err)
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("undef left %d operands", context.OperandStack.Len())
	}
	if _, found, err := dictionary.Get(key); err != nil || found {
		t.Fatalf("key after undef: found=%v err=%v", found, err)
	}

	// Missing keys are valid for undef and known reports false.
	if err := context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: dictionary}); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(key); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("known", context); err != nil {
		t.Fatal(err)
	}
	got, err = context.OperandStack.Pop()
	if err != nil || got.Kind != object.BooleanKind || got.Value != false {
		t.Fatalf("known missing = %#v, %v; want false", got, err)
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: dictionary}); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(key); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("undef", context); err != nil {
		t.Fatalf("undef missing key: %v", err)
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("undef missing left %d operands", context.OperandStack.Len())
	}
}

func TestKnownAndUndefRejectInvalidInputsWithoutConsumingOperands(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, _ := NewExecutionContext(4, 1, 10)
	key := object.Object{Kind: object.LiteralNameKind, Value: "key"}

	if err := registry.Execute("known", context); !errors.Is(err, ErrStackUnderflow) {
		t.Fatalf("known underflow = %v", err)
	}
	if err := registry.Execute("undef", context); !errors.Is(err, ErrStackUnderflow) {
		t.Fatalf("undef underflow = %v", err)
	}

	for _, name := range []string{"known", "undef"} {
		context.OperandStack.Clear()
		_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
		_ = context.OperandStack.Push(key)
		if err := registry.Execute(name, context); err == nil {
			t.Fatalf("%s accepted non-dictionary operand", name)
		}
		if context.OperandStack.Len() != 2 {
			t.Fatalf("%s consumed operands on invalid input", name)
		}
	}
	if err := operatorKnown(nil); err == nil {
		t.Fatal("known accepted nil context")
	}
	if err := operatorUndef(nil); err == nil {
		t.Fatal("undef accepted nil context")
	}
	if err := operatorKnown(&ExecutionContext{}); err == nil {
		t.Fatal("known accepted context without operand stack")
	}
	if err := operatorUndef(&ExecutionContext{}); err == nil {
		t.Fatal("undef accepted context without operand stack")
	}
}

func TestKnownAndUndefRespectDictionaryAccess(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	dictionary, _ := object.NewDictionary(1)
	key := object.Object{Kind: object.LiteralNameKind, Value: "locked"}
	_ = dictionary.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(1)})
	if err := dictionary.SetAccess(object.ReadOnly); err != nil {
		t.Fatal(err)
	}

	context, _ := NewExecutionContext(4, 1, 10)
	_ = context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: dictionary})
	_ = context.OperandStack.Push(key)
	if err := registry.Execute("known", context); err != nil {
		t.Fatalf("known on read-only dictionary: %v", err)
	}
	if got, err := context.OperandStack.Pop(); err != nil || got.Kind != object.BooleanKind || got.Value != true {
		t.Fatalf("known result = %#v, %v; want true", got, err)
	}

	_ = context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: dictionary})
	_ = context.OperandStack.Push(key)
	if err := registry.Execute("undef", context); err == nil {
		t.Fatal("undef modified read-only dictionary")
	}
	if context.OperandStack.Len() != 2 {
		t.Fatal("undef consumed operands after read-only rejection")
	}
	if _, found, err := dictionary.Get(key); err != nil || !found {
		t.Fatalf("read-only dictionary key was removed: found=%v err=%v", found, err)
	}
}

func TestDefAndStorePreserveOperandsWhenDictionaryWriteFails(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	key := object.Object{Kind: object.LiteralNameKind, Value: "locked"}
	value := object.Object{Kind: object.IntegerKind, Value: int64(7)}

	tests := []struct {
		name     string
		operator string
		access   object.Access
	}{
		{name: "def on read-only current dictionary", operator: "def", access: object.ReadOnly},
		{name: "store on read-only current dictionary", operator: "store", access: object.ReadOnly},
		{name: "def on no-access current dictionary", operator: "def", access: object.NoAccess},
		{name: "store on no-access current dictionary", operator: "store", access: object.NoAccess},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			context, _ := NewExecutionContext(4, 1, 10)
			dictionary, _ := object.NewDictionary(1)
			if err := dictionary.SetAccess(tt.access); err != nil {
				t.Fatal(err)
			}
			if err := context.DictionaryStack.Push(dictionary); err != nil {
				t.Fatal(err)
			}
			_ = context.OperandStack.Push(key)
			_ = context.OperandStack.Push(value)
			if err := registry.Execute(tt.operator, context); err == nil {
				t.Fatalf("%s unexpectedly wrote to %v dictionary", tt.operator, tt.access)
			}
			if context.OperandStack.Len() != 2 {
				t.Fatalf("%s consumed operands after failed write", tt.operator)
			}
			gotValue, _ := context.OperandStack.Peek(0)
			gotKey, _ := context.OperandStack.Peek(1)
			if gotValue.Kind != value.Kind || gotValue.Value != value.Value || gotKey.Kind != key.Kind || gotKey.Value != key.Value {
				t.Fatalf("%s changed operands: key=%#v value=%#v", tt.operator, gotKey, gotValue)
			}
			if dictionary.Len() != 0 {
				t.Fatalf("%s partially mutated dictionary", tt.operator)
			}
		})
	}
}

func TestStoreCapacityFailurePreservesOperandsAndDefinitions(t *testing.T) {
	context, _ := NewExecutionContext(6, 2, 10)
	outer, _ := object.NewDictionary(1)
	inner, _ := object.NewDictionary(0)
	key := object.Object{Kind: object.LiteralNameKind, Value: "new"}
	_ = outer.Put(object.Object{Kind: object.LiteralNameKind, Value: "occupied"}, object.Object{Kind: object.IntegerKind, Value: int64(1)})
	_ = context.DictionaryStack.Push(outer)
	_ = context.DictionaryStack.Push(inner)
	_ = context.OperandStack.Push(key)
	_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(2)})

	if err := NewStandardOperatorRegistry().Execute("store", context); err == nil {
		t.Fatal("store succeeded in full current dictionary")
	}
	if context.OperandStack.Len() != 2 {
		t.Fatal("store consumed operands after capacity failure")
	}
	if inner.Len() != 0 || outer.Len() != 1 {
		t.Fatal("store partially changed dictionary stack")
	}
}

func TestWherePreservesKeyWhenResultWouldOverflowOperandStack(t *testing.T) {
	context, _ := NewExecutionContext(2, 1, 10)
	dictionary, _ := object.NewDictionary(1)
	key := object.Object{Kind: object.LiteralNameKind, Value: "present"}
	_ = dictionary.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(1)})
	_ = context.DictionaryStack.Push(dictionary)
	_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(99)})
	_ = context.OperandStack.Push(key)

	if err := NewStandardOperatorRegistry().Execute("where", context); !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("where overflow = %v, want ErrStackOverflow", err)
	}
	if context.OperandStack.Len() != 2 {
		t.Fatal("where consumed key on result overflow")
	}
	got, _ := context.OperandStack.Peek(0)
	if got.Kind != key.Kind || got.Value != key.Value {
		t.Fatalf("where top operand = %#v, want original key", got)
	}
}

func TestLoadPreservesKeyWhenLookupFails(t *testing.T) {
	context, _ := NewExecutionContext(4, 1, 10)
	dictionary, _ := object.NewDictionary(1)
	if err := dictionary.SetAccess(object.ExecuteOnly); err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(dictionary); err != nil {
		t.Fatal(err)
	}
	key := object.Object{Kind: object.LiteralNameKind, Value: "hidden"}
	_ = context.OperandStack.Push(key)

	if err := NewStandardOperatorRegistry().Execute("load", context); err == nil {
		t.Fatal("load read execute-only dictionary")
	}
	if context.OperandStack.Len() != 1 {
		t.Fatal("load consumed key after lookup failure")
	}
	got, _ := context.OperandStack.Peek(0)
	if got.Kind != key.Kind || got.Value != key.Value {
		t.Fatalf("load changed key: %#v", got)
	}
}

func TestDefRejectsMalformedNameWithoutConsumingOperands(t *testing.T) {
	context, _ := NewExecutionContext(4, 1, 10)
	dictionary, _ := object.NewDictionary(1)
	_ = context.DictionaryStack.Push(dictionary)
	malformed := object.Object{Kind: object.LiteralNameKind, Value: int64(1)}
	value := object.Object{Kind: object.IntegerKind, Value: int64(2)}
	_ = context.OperandStack.Push(malformed)
	_ = context.OperandStack.Push(value)

	if err := NewStandardOperatorRegistry().Execute("def", context); err == nil {
		t.Fatal("def accepted malformed literal name payload")
	}
	if context.OperandStack.Len() != 2 || dictionary.Len() != 0 {
		t.Fatal("def changed state after malformed key")
	}
}

func TestClearRejectsIncompleteContextWithoutPanicking(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	if err := registry.Execute("clear", nil); err == nil {
		t.Fatal("clear accepted nil execution context")
	}
	context := &ExecutionContext{}
	if err := registry.Execute("clear", context); err == nil {
		t.Fatal("clear accepted missing operand stack")
	}
}

func TestClearOnlyAffectsOperandStackAndPreservesDictionaryScopes(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 20)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 16)
	if err != nil {
		t.Fatal(err)
	}
	outer, _ := object.NewDictionary(2)
	inner, _ := object.NewDictionary(2)
	if err := context.DictionaryStack.Push(outer); err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(inner); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: true}); err != nil {
		t.Fatal(err)
	}

	program := &object.Program{Objects: []object.Object{
		{Kind: object.NameKind, Value: "clear", Executable: true},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatal(err)
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("operand stack depth after clear = %d", context.OperandStack.Len())
	}
	if context.DictionaryStack.Len() != 4 {
		t.Fatalf("dictionary stack depth after clear = %d, want permanent base plus two temporary scopes (4)", context.DictionaryStack.Len())
	}
	if current, err := context.DictionaryStack.Current(); err != nil || current != inner {
		t.Fatalf("current dictionary after clear = %p, err %v; want inner scope %p", current, err, inner)
	}
}

func TestNumericAndLogicalOperatorsRejectIncompleteContexts(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	operators := []string{"add", "sub", "mul", "div", "neg", "abs", "idiv", "mod", "lt", "le", "gt", "ge", "and", "or", "xor", "not"}
	for _, name := range operators {
		t.Run(name+"/nil-context", func(t *testing.T) {
			if err := registry.Execute(name, nil); err == nil {
				t.Fatalf("%s accepted nil execution context", name)
			}
		})
		t.Run(name+"/missing-stack", func(t *testing.T) {
			if err := registry.Execute(name, &ExecutionContext{}); err == nil {
				t.Fatalf("%s accepted missing operand stack", name)
			}
		})
	}
}

func TestNumericAndLogicalOperatorTypeFailuresPreserveOperands(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name     string
		operands []object.Object
	}{
		{name: "add", operands: []object.Object{{Kind: object.BooleanKind, Value: true}, {Kind: object.IntegerKind, Value: int64(1)}}},
		{name: "div", operands: []object.Object{{Kind: object.IntegerKind, Value: int64(1)}, {Kind: object.StringKind, Value: "zero"}}},
		{name: "idiv", operands: []object.Object{{Kind: object.IntegerKind, Value: int64(1)}, {Kind: object.RealKind, Value: float64(2)}}},
		{name: "lt", operands: []object.Object{{Kind: object.StringKind, Value: "a"}, {Kind: object.StringKind, Value: "b"}}},
		{name: "and", operands: []object.Object{{Kind: object.BooleanKind, Value: true}, {Kind: object.IntegerKind, Value: int64(1)}}},
		{name: "not", operands: []object.Object{{Kind: object.StringKind, Value: "bad"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			context, err := NewExecutionContext(4, 1, 10)
			if err != nil {
				t.Fatal(err)
			}
			for _, operand := range tt.operands {
				if err := context.OperandStack.Push(operand); err != nil {
					t.Fatal(err)
				}
			}
			if err := registry.Execute(tt.name, context); err == nil {
				t.Fatalf("%s accepted invalid operands", tt.name)
			}
			if context.OperandStack.Len() != len(tt.operands) {
				t.Fatalf("%s changed operand depth after type error", tt.name)
			}
			for i, want := range tt.operands {
				got, err := context.OperandStack.Peek(len(tt.operands) - 1 - i)
				if err != nil || got.Kind != want.Kind || got.Value != want.Value {
					t.Fatalf("%s operand %d = %#v, err %v; want %#v", tt.name, i, got, err, want)
				}
			}
		})
	}
}

func TestEqualityMixedIntegerRealUsesExactNumericComparison(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name    string
		integer int64
		real    float64
		equal   bool
	}{
		{name: "exact small integer", integer: 42, real: 42, equal: true},
		{name: "fractional real", integer: 42, real: 42.5, equal: false},
		{name: "int64 beyond float precision must not alias", integer: 9007199254740993, real: 9007199254740992, equal: false},
		{name: "negative int64 beyond float precision must not alias", integer: -9007199254740993, real: -9007199254740992, equal: false},
		{name: "exact large representable integer", integer: 9007199254740992, real: 9007199254740992, equal: true},
		{name: "positive int64 boundary is not representable", integer: math.MaxInt64, real: 9223372036854775808, equal: false},
		{name: "negative int64 boundary", integer: math.MinInt64, real: -9223372036854775808, equal: true},
		{name: "infinity", integer: 0, real: math.Inf(1), equal: false},
		{name: "nan", integer: 0, real: math.NaN(), equal: false},
	}
	for _, tt := range tests {
		for _, reverse := range []bool{false, true} {
			name := tt.name
			if reverse {
				name += "/reversed"
			}
			t.Run(name, func(t *testing.T) {
				context, err := NewExecutionContext(4, 1, 10)
				if err != nil {
					t.Fatal(err)
				}
				integer := object.Object{Kind: object.IntegerKind, Value: tt.integer}
				real := object.Object{Kind: object.RealKind, Value: tt.real}
				left, right := integer, real
				if reverse {
					left, right = real, integer
				}
				_ = context.OperandStack.Push(left)
				_ = context.OperandStack.Push(right)
				if err := registry.Execute("eq", context); err != nil {
					t.Fatal(err)
				}
				result, err := context.OperandStack.Peek(0)
				if err != nil {
					t.Fatal(err)
				}
				got, ok := result.Value.(bool)
				if !ok || got != tt.equal {
					t.Fatalf("eq result = %#v, want %v", result.Value, tt.equal)
				}
			})
		}
	}
}

func TestNotEqualUsesExactMixedNumericEquality(t *testing.T) {
	context, err := NewExecutionContext(4, 1, 10)
	if err != nil {
		t.Fatal(err)
	}
	_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(9007199254740993)})
	_ = context.OperandStack.Push(object.Object{Kind: object.RealKind, Value: float64(9007199254740992)})
	if err := NewStandardOperatorRegistry().Execute("ne", context); err != nil {
		t.Fatal(err)
	}
	result, err := context.OperandStack.Peek(0)
	if err != nil {
		t.Fatal(err)
	}
	if result.Kind != object.BooleanKind || result.Value != true {
		t.Fatalf("ne result = %#v, want true", result)
	}
}

func TestEqualityTypeAndNumericConversionRejectIncompleteContexts(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, name := range []string{"eq", "ne", "type", "cvi", "cvr"} {
		t.Run(name+"/nil-context", func(t *testing.T) {
			if err := registry.Execute(name, nil); err == nil {
				t.Fatalf("%s accepted nil context", name)
			}
		})
		t.Run(name+"/missing-stack", func(t *testing.T) {
			if err := registry.Execute(name, &ExecutionContext{}); err == nil {
				t.Fatalf("%s accepted missing operand stack", name)
			}
		})
	}
}

func TestStringEqualityRejectsMalformedAndNilReferences(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name        string
		left, right object.Object
	}{
		{name: "nil left", left: object.Object{Kind: object.StringKind, Value: (*object.String)(nil)}, right: object.Object{Kind: object.StringKind, Value: object.StringFromText("x")}},
		{name: "nil right", left: object.Object{Kind: object.StringKind, Value: object.StringFromText("x")}, right: object.Object{Kind: object.StringKind, Value: (*object.String)(nil)}},
		{name: "raw string payloads", left: object.Object{Kind: object.StringKind, Value: "x"}, right: object.Object{Kind: object.StringKind, Value: "x"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			context, err := NewExecutionContext(4, 1, 10)
			if err != nil {
				t.Fatal(err)
			}
			_ = context.OperandStack.Push(tt.left)
			_ = context.OperandStack.Push(tt.right)
			if err := registry.Execute("eq", context); err != nil {
				t.Fatal(err)
			}
			result, err := context.OperandStack.Pop()
			if err != nil {
				t.Fatal(err)
			}
			if result.Kind != object.BooleanKind || result.Value != false {
				t.Fatalf("eq = %#v, want false", result)
			}
		})
	}
}

func TestCVINumericStringOutsideInt64RangePreservesOperand(t *testing.T) {
	for _, value := range []string{"9223372036854775808", "-9223372036854775809"} {
		t.Run(value, func(t *testing.T) {
			context, err := NewExecutionContext(4, 1, 10)
			if err != nil {
				t.Fatal(err)
			}
			_ = context.OperandStack.Push(object.Object{Kind: object.StringKind, Value: value})
			if err := NewStandardOperatorRegistry().Execute("cvi", context); err == nil {
				t.Fatal("out-of-range integer string accepted")
			}
			if context.OperandStack.Len() != 1 {
				t.Fatalf("failed conversion changed stack depth: %d", context.OperandStack.Len())
			}
		})
	}
}

func TestExecutableConversionOperatorsRejectIncompleteContexts(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, name := range []string{"cvx", "cvlit"} {
		t.Run(name+"/nil-context", func(t *testing.T) {
			if err := registry.Execute(name, nil); err == nil {
				t.Fatalf("%s accepted nil context", name)
			}
		})
		t.Run(name+"/missing-stack", func(t *testing.T) {
			if err := registry.Execute(name, &ExecutionContext{}); err == nil {
				t.Fatalf("%s accepted missing operand stack", name)
			}
		})
	}
}

func TestCVRRejectsNonFiniteRealAndPreservesOperand(t *testing.T) {
	for _, value := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		t.Run(strconv.FormatFloat(value, 'g', -1, 64), func(t *testing.T) {
			context, err := NewExecutionContext(4, 1, 10)
			if err != nil {
				t.Fatal(err)
			}
			input := object.Object{Kind: object.RealKind, Value: value}
			_ = context.OperandStack.Push(input)
			if err := NewStandardOperatorRegistry().Execute("cvr", context); err == nil {
				t.Fatal("non-finite real accepted")
			}
			got, err := context.OperandStack.Peek(0)
			if err != nil {
				t.Fatal(err)
			}
			gotValue, ok := got.Value.(float64)
			if got.Kind != input.Kind || !ok || (!math.IsNaN(value) && gotValue != value) || (math.IsNaN(value) && !math.IsNaN(gotValue)) {
				t.Fatalf("operand changed: %#v", got)
			}
		})
	}
}

func TestExecutableConversionsPreserveProcedureIdentity(t *testing.T) {
	identity := &object.Identity{}
	procedure := object.Object{Kind: object.ProcedureKind, Identity: identity, Executable: true}
	for _, test := range []struct {
		name, operator string
		wantKind       object.Kind
		wantExecutable bool
	}{
		{name: "cvx procedure", operator: "cvx", wantKind: object.ProcedureKind, wantExecutable: true},
		{name: "cvlit procedure", operator: "cvlit", wantKind: object.ArrayKind, wantExecutable: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			context, err := NewExecutionContext(4, 1, 10)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(procedure); err != nil {
				t.Fatal(err)
			}
			if err := NewStandardOperatorRegistry().Execute(test.operator, context); err != nil {
				t.Fatal(err)
			}
			got, err := context.OperandStack.Peek(0)
			if err != nil {
				t.Fatal(err)
			}
			if got.Kind != test.wantKind || got.Executable != test.wantExecutable {
				t.Fatalf("converted procedure = %#v", got)
			}
			if got.Identity != identity {
				t.Fatal("procedure identity token was not preserved")
			}
		})
	}
}

// TestStringCopyOverlappingViewsUsesSourceSnapshot verifies PostScript copy
// reads a stable source snapshot when source and destination share bytes.
func TestStringCopyOverlappingViewsUsesSourceSnapshot(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name             string
		sourceStart      int
		destinationStart int
		wantRoot         string
		wantDestination  string
	}{
		{name: "forward overlap", sourceStart: 0, destinationStart: 1, wantRoot: "aabcdf", wantDestination: "abcd"},
		{name: "backward overlap", sourceStart: 1, destinationStart: 0, wantRoot: "bcdeef", wantDestination: "bcde"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			backing := object.StringFromText("abcdef")
			source, err := backing.Slice(tc.sourceStart, tc.sourceStart+4)
			if err != nil {
				t.Fatalf("source Slice: %v", err)
			}
			destination, err := backing.Slice(tc.destinationStart, tc.destinationStart+4)
			if err != nil {
				t.Fatalf("destination Slice: %v", err)
			}
			if err := source.SetAccess(object.ReadOnly); err != nil {
				t.Fatalf("set source ReadOnly: %v", err)
			}

			context, err := NewExecutionContext(4, 2, 20)
			if err != nil {
				t.Fatal(err)
			}
			sourceObject := object.Object{Kind: object.StringKind, Value: source}
			destinationObject := object.Object{Kind: object.StringKind, Value: destination}
			if err := context.OperandStack.Push(sourceObject); err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(destinationObject); err != nil {
				t.Fatal(err)
			}
			if err := registry.Execute("copy", context); err != nil {
				t.Fatalf("overlapping string copy: %v", err)
			}
			if context.OperandStack.Len() != 1 {
				t.Fatalf("successful copy left %d operands; want destination", context.OperandStack.Len())
			}
			result, err := context.OperandStack.Pop()
			if err != nil || result.Value != destination {
				t.Fatalf("copy result = %#v, err=%v; want original destination view", result, err)
			}
			if got, err := backing.Text(); err != nil || got != tc.wantRoot {
				t.Fatalf("backing string = %q, %v; want %q", got, err, tc.wantRoot)
			}
			if got, err := destination.Text(); err != nil || got != tc.wantDestination {
				t.Fatalf("destination view = %q, %v; want %q", got, err, tc.wantDestination)
			}
		})
	}
}

// TestStringPutIntervalOverlappingViewsUsesSourceSnapshot verifies that
// putinterval reads the complete source view before mutating an overlapping
// destination view backed by the same String storage.
func TestStringPutIntervalOverlappingViewsUsesSourceSnapshot(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name        string
		sourceStart int
		start       int64
		wantRoot    string
	}{
		{name: "forward overlap", sourceStart: 0, start: 1, wantRoot: "aabcdf"},
		{name: "backward overlap", sourceStart: 1, start: 0, wantRoot: "bcdeef"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			backing := object.StringFromText("abcdef")
			source, err := backing.Slice(tc.sourceStart, tc.sourceStart+4)
			if err != nil {
				t.Fatalf("source Slice: %v", err)
			}
			if err := source.SetAccess(object.ReadOnly); err != nil {
				t.Fatalf("set source ReadOnly: %v", err)
			}

			context, err := NewExecutionContext(4, 2, 20)
			if err != nil {
				t.Fatal(err)
			}
			operands := []object.Object{
				{Kind: object.StringKind, Value: backing},
				{Kind: object.IntegerKind, Value: tc.start},
				{Kind: object.StringKind, Value: source},
			}
			for _, operand := range operands {
				if err := context.OperandStack.Push(operand); err != nil {
					t.Fatal(err)
				}
			}
			if err := registry.Execute("putinterval", context); err != nil {
				t.Fatalf("overlapping string putinterval: %v", err)
			}
			if context.OperandStack.Len() != 0 {
				t.Fatalf("successful putinterval left %d operands; want empty stack", context.OperandStack.Len())
			}
			if got, err := backing.Text(); err != nil || got != tc.wantRoot {
				t.Fatalf("backing string = %q, %v; want %q", got, err, tc.wantRoot)
			}
		})
	}
}

// TestStringPutIntervalReadOnlyDestinationIsAtomic verifies that a failed
// putinterval does not consume operands or modify the destination.
func TestStringPutIntervalReadOnlyDestinationIsAtomic(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	destination := object.StringFromText("abcdef")
	if err := destination.SetAccess(object.ReadOnly); err != nil {
		t.Fatal(err)
	}
	source := object.StringFromText("XY")
	context, err := NewExecutionContext(4, 2, 20)
	if err != nil {
		t.Fatal(err)
	}
	operands := []object.Object{
		{Kind: object.StringKind, Value: destination},
		{Kind: object.IntegerKind, Value: int64(2)},
		{Kind: object.StringKind, Value: source},
	}
	for _, operand := range operands {
		if err := context.OperandStack.Push(operand); err != nil {
			t.Fatal(err)
		}
	}
	if err := registry.Execute("putinterval", context); err == nil {
		t.Fatal("putinterval unexpectedly succeeded with a ReadOnly destination")
	}
	if context.OperandStack.Len() != len(operands) {
		t.Fatalf("failed putinterval left %d operands; want %d", context.OperandStack.Len(), len(operands))
	}
	for i, want := range []object.Object{operands[2], operands[1], operands[0]} {
		got, err := context.OperandStack.Peek(i)
		if err != nil || got.Value != want.Value || got.Kind != want.Kind {
			t.Fatalf("operand %d = %#v, %v; want %#v", i, got, err, want)
		}
	}
	if got, err := destination.Text(); err != nil || got != "abcdef" {
		t.Fatalf("ReadOnly destination changed to %q, %v", got, err)
	}
}

// TestStringGetIntervalNestedViewsShareStorageAndKeepIndependentAccess verifies
// nested getinterval views retain the correct byte offset and their own access
// mode while still observing writes through the shared backing storage.
func TestStringGetIntervalNestedViewsShareStorageAndKeepIndependentAccess(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	backing := object.StringFromText("abcdefgh")
	context, err := NewExecutionContext(6, 2, 30)
	if err != nil {
		t.Fatal(err)
	}

	// First view: backing[2:7] == "cdefg".
	for _, operand := range []object.Object{
		{Kind: object.StringKind, Value: backing},
		{Kind: object.IntegerKind, Value: int64(2)},
		{Kind: object.IntegerKind, Value: int64(5)},
	} {
		if err := context.OperandStack.Push(operand); err != nil {
			t.Fatal(err)
		}
	}
	if err := registry.Execute("getinterval", context); err != nil {
		t.Fatalf("outer getinterval: %v", err)
	}
	outer, err := context.OperandStack.Pop()
	if err != nil {
		t.Fatal(err)
	}
	outerView, ok := outer.Value.(*object.String)
	if !ok {
		t.Fatalf("outer view payload = %T; want *object.String", outer.Value)
	}

	// Nested view: outer[1:4] == "def".
	for _, operand := range []object.Object{
		{Kind: object.StringKind, Value: outerView},
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.IntegerKind, Value: int64(3)},
	} {
		if err := context.OperandStack.Push(operand); err != nil {
			t.Fatal(err)
		}
	}
	if err := registry.Execute("getinterval", context); err != nil {
		t.Fatalf("nested getinterval: %v", err)
	}
	nested, err := context.OperandStack.Pop()
	if err != nil {
		t.Fatal(err)
	}
	nestedView, ok := nested.Value.(*object.String)
	if !ok {
		t.Fatalf("nested view payload = %T; want *object.String", nested.Value)
	}
	if got, err := nestedView.Text(); err != nil || got != "def" {
		t.Fatalf("nested view = %q, %v; want def", got, err)
	}

	// Restricting the outer view does not retroactively alter the nested
	// composite object's access mode; both views still share the same bytes.
	if err := outerView.SetAccess(object.ReadOnly); err != nil {
		t.Fatalf("restrict outer view: %v", err)
	}
	if nestedView.Access() != object.ReadWrite {
		t.Fatalf("nested access = %v; want ReadWrite snapshot", nestedView.Access())
	}
	if err := nestedView.Put(0, 'X'); err != nil {
		t.Fatalf("write through nested view: %v", err)
	}
	if got, err := backing.Text(); err != nil || got != "abcXefgh" {
		t.Fatalf("backing after nested write = %q, %v; want abcXefgh", got, err)
	}
	if got, err := outerView.Text(); err != nil || got != "cXefg" {
		t.Fatalf("outer view after nested write = %q, %v; want cXefg", got, err)
	}
}

// TestStringGetIntervalEmptyAndBoundaryRanges covers legal empty views at
// interior and terminal boundaries, plus invalid ranges that must preserve
// the complete operand stack.
func TestStringGetIntervalEmptyAndBoundaryRanges(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name      string
		start     int64
		count     int64
		wantError bool
	}{
		{name: "empty at beginning", start: 0, count: 0},
		{name: "empty in middle", start: 3, count: 0},
		{name: "empty at end", start: 6, count: 0},
		{name: "full interval", start: 0, count: 6},
		{name: "negative start", start: -1, count: 0, wantError: true},
		{name: "negative count", start: 2, count: -1, wantError: true},
		{name: "start beyond end", start: 7, count: 0, wantError: true},
		{name: "range crosses end", start: 5, count: 2, wantError: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := object.StringFromText("abcdef")
			context, err := NewExecutionContext(4, 2, 20)
			if err != nil {
				t.Fatal(err)
			}
			operands := []object.Object{
				{Kind: object.StringKind, Value: source},
				{Kind: object.IntegerKind, Value: tc.start},
				{Kind: object.IntegerKind, Value: tc.count},
			}
			for _, operand := range operands {
				if err := context.OperandStack.Push(operand); err != nil {
					t.Fatal(err)
				}
			}

			err = registry.Execute("getinterval", context)
			if tc.wantError {
				if err == nil {
					t.Fatal("getinterval unexpectedly succeeded")
				}
				if context.OperandStack.Len() != len(operands) {
					t.Fatalf("failed getinterval left %d operands; want %d", context.OperandStack.Len(), len(operands))
				}
				for i, want := range []object.Object{operands[2], operands[1], operands[0]} {
					got, peekErr := context.OperandStack.Peek(i)
					if peekErr != nil || got.Kind != want.Kind || got.Value != want.Value {
						t.Fatalf("operand %d = %#v, %v; want %#v", i, got, peekErr, want)
					}
				}
				if got, textErr := source.Text(); textErr != nil || got != "abcdef" {
					t.Fatalf("source changed after failed getinterval: %q, %v", got, textErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("getinterval: %v", err)
			}
			if context.OperandStack.Len() != 1 {
				t.Fatalf("successful getinterval left %d operands; want one", context.OperandStack.Len())
			}
			result, popErr := context.OperandStack.Pop()
			if popErr != nil {
				t.Fatal(popErr)
			}
			view, ok := result.Value.(*object.String)
			if result.Kind != object.StringKind || !ok {
				t.Fatalf("getinterval result = %#v; want String", result)
			}
			if view.Len() != int(tc.count) {
				t.Fatalf("view length = %d; want %d", view.Len(), tc.count)
			}
			if tc.count == 0 {
				if got, textErr := view.Text(); textErr != nil || got != "" {
					t.Fatalf("empty view text = %q, %v", got, textErr)
				}
			}
		})
	}
}

// TestStringPutIntervalAccessFailuresPreserveOperandsAndBackingBytes checks
// that inaccessible sources and non-writable destinations fail before any
// operand or shared backing storage is changed.
func TestStringPutIntervalAccessFailuresPreserveOperandsAndBackingBytes(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name              string
		sourceAccess      object.Access
		destinationAccess object.Access
	}{
		{name: "execute-only source", sourceAccess: object.ExecuteOnly, destinationAccess: object.ReadWrite},
		{name: "no-access source", sourceAccess: object.NoAccess, destinationAccess: object.ReadWrite},
		{name: "execute-only destination", sourceAccess: object.ReadWrite, destinationAccess: object.ExecuteOnly},
		{name: "no-access destination", sourceAccess: object.ReadWrite, destinationAccess: object.NoAccess},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			destination := object.StringFromText("abcdef")
			destinationObserver, err := destination.Slice(0, destination.Len())
			if err != nil {
				t.Fatal(err)
			}
			source := object.StringFromText("XY")
			if err := source.SetAccess(tc.sourceAccess); err != nil {
				t.Fatalf("set source access: %v", err)
			}
			if err := destination.SetAccess(tc.destinationAccess); err != nil {
				t.Fatalf("set destination access: %v", err)
			}

			context, err := NewExecutionContext(4, 2, 20)
			if err != nil {
				t.Fatal(err)
			}
			operands := []object.Object{
				{Kind: object.StringKind, Value: destination},
				{Kind: object.IntegerKind, Value: int64(2)},
				{Kind: object.StringKind, Value: source},
			}
			for _, operand := range operands {
				if err := context.OperandStack.Push(operand); err != nil {
					t.Fatal(err)
				}
			}

			if err := registry.Execute("putinterval", context); err == nil {
				t.Fatal("putinterval unexpectedly succeeded with inaccessible source or destination")
			}
			if context.OperandStack.Len() != len(operands) {
				t.Fatalf("failed putinterval left %d operands; want %d", context.OperandStack.Len(), len(operands))
			}
			for i, want := range []object.Object{operands[2], operands[1], operands[0]} {
				got, peekErr := context.OperandStack.Peek(i)
				if peekErr != nil || got.Kind != want.Kind || got.Value != want.Value {
					t.Fatalf("operand %d = %#v, %v; want %#v", i, got, peekErr, want)
				}
			}
			if got, textErr := destinationObserver.Text(); textErr != nil || got != "abcdef" {
				t.Fatalf("destination backing bytes = %q, %v; want abcdef", got, textErr)
			}
		})
	}
}

// TestArrayIntervalNestedViewsAndPutIntervalAccessAtomicity verifies nested
// managed-array views share storage while retaining independent access modes,
// and that putinterval rejects inaccessible operands without partial writes.
func TestArrayIntervalNestedViewsAndPutIntervalAccessAtomicity(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	makeValues := func(values ...int64) []object.Object {
		result := make([]object.Object, len(values))
		for i, value := range values {
			result[i] = object.Object{Kind: object.IntegerKind, Value: value}
		}
		return result
	}

	t.Run("nested views share storage with independent access snapshots", func(t *testing.T) {
		backing := object.ArrayFrom(makeValues(1, 2, 3, 4, 5, 6))
		outer, err := backing.Slice(1, 5)
		if err != nil {
			t.Fatal(err)
		}
		nested, err := outer.Slice(1, 3)
		if err != nil {
			t.Fatal(err)
		}
		if err := outer.SetAccess(object.ReadOnly); err != nil {
			t.Fatal(err)
		}
		if nested.Access() != object.ReadWrite {
			t.Fatalf("nested access = %v; want ReadWrite snapshot", nested.Access())
		}
		if err := nested.Put(0, object.Object{Kind: object.IntegerKind, Value: int64(30)}); err != nil {
			t.Fatalf("write through nested view: %v", err)
		}
		got, err := backing.Get(2)
		if err != nil || got.Value != int64(30) {
			t.Fatalf("backing[2] = %#v, %v; want 30", got, err)
		}
		got, err = outer.Get(1)
		if err != nil || got.Value != int64(30) {
			t.Fatalf("outer[1] = %#v, %v; want 30", got, err)
		}
	})

	t.Run("inaccessible source and destination preserve stack and backing", func(t *testing.T) {
		tests := []struct {
			name              string
			sourceAccess      object.Access
			destinationAccess object.Access
		}{
			{name: "execute-only source", sourceAccess: object.ExecuteOnly, destinationAccess: object.ReadWrite},
			{name: "no-access source", sourceAccess: object.NoAccess, destinationAccess: object.ReadWrite},
			{name: "execute-only destination", sourceAccess: object.ReadWrite, destinationAccess: object.ExecuteOnly},
			{name: "no-access destination", sourceAccess: object.ReadWrite, destinationAccess: object.NoAccess},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				destination := object.ArrayFrom(makeValues(10, 20, 30, 40))
				observer, err := destination.Slice(0, destination.Len())
				if err != nil {
					t.Fatal(err)
				}
				source := object.ArrayFrom(makeValues(7, 8))
				if err := source.SetAccess(tc.sourceAccess); err != nil {
					t.Fatal(err)
				}
				if err := destination.SetAccess(tc.destinationAccess); err != nil {
					t.Fatal(err)
				}

				context, err := NewExecutionContext(4, 2, 20)
				if err != nil {
					t.Fatal(err)
				}
				operands := []object.Object{
					{Kind: object.ArrayKind, Value: destination},
					{Kind: object.IntegerKind, Value: int64(1)},
					{Kind: object.ArrayKind, Value: source},
				}
				for _, operand := range operands {
					if err := context.OperandStack.Push(operand); err != nil {
						t.Fatal(err)
					}
				}
				if err := registry.Execute("putinterval", context); err == nil {
					t.Fatal("putinterval unexpectedly succeeded with inaccessible array")
				}
				if context.OperandStack.Len() != len(operands) {
					t.Fatalf("failed putinterval left %d operands; want %d", context.OperandStack.Len(), len(operands))
				}
				for i, want := range []object.Object{operands[2], operands[1], operands[0]} {
					got, peekErr := context.OperandStack.Peek(i)
					if peekErr != nil || got.Kind != want.Kind || got.Value != want.Value {
						t.Fatalf("operand %d = %#v, %v; want %#v", i, got, peekErr, want)
					}
				}
				for i, want := range []int64{10, 20, 30, 40} {
					got, getErr := observer.Get(i)
					if getErr != nil || got.Value != want {
						t.Fatalf("destination backing[%d] = %#v, %v; want %d", i, got, getErr, want)
					}
				}
			})
		}
	})
}

// TestArrayPutIntervalOverlappingViewsUsesSourceSnapshot checks that managed
// and inline array views use source values captured before destination writes.
func TestArrayPutIntervalOverlappingViewsUsesSourceSnapshot(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name                   string
		sourceStart, destStart int
		want                   []int64
	}{
		{name: "forward overlap", sourceStart: 0, destStart: 1, want: []int64{1, 1, 2, 3, 4}},
		{name: "backward overlap", sourceStart: 1, destStart: 0, want: []int64{2, 3, 4, 5, 5}},
	}

	for _, representation := range []string{"managed", "inline"} {
		for _, tc := range tests {
			t.Run(representation+"/"+tc.name, func(t *testing.T) {
				var source, destination object.Object
				var assertValues func() error
				if representation == "managed" {
					backing := object.ArrayFrom([]object.Object{
						{Kind: object.IntegerKind, Value: int64(1)},
						{Kind: object.IntegerKind, Value: int64(2)},
						{Kind: object.IntegerKind, Value: int64(3)},
						{Kind: object.IntegerKind, Value: int64(4)},
						{Kind: object.IntegerKind, Value: int64(5)},
					})
					sourceView, err := backing.Slice(tc.sourceStart, tc.sourceStart+4)
					if err != nil {
						t.Fatal(err)
					}
					destinationView, err := backing.Slice(tc.destStart, tc.destStart+4)
					if err != nil {
						t.Fatal(err)
					}
					source = object.Object{Kind: object.ArrayKind, Value: sourceView}
					destination = object.Object{Kind: object.ArrayKind, Value: destinationView}
					assertValues = func() error {
						for i, want := range tc.want {
							got, err := backing.Get(i)
							if err != nil || got.Kind != object.IntegerKind || got.Value != want {
								return fmt.Errorf("backing[%d] = %#v, %v; want %d", i, got, err, want)
							}
						}
						return nil
					}
				} else {
					backing := []object.Object{
						{Kind: object.IntegerKind, Value: int64(1)},
						{Kind: object.IntegerKind, Value: int64(2)},
						{Kind: object.IntegerKind, Value: int64(3)},
						{Kind: object.IntegerKind, Value: int64(4)},
						{Kind: object.IntegerKind, Value: int64(5)},
					}
					source = object.Object{Kind: object.ArrayKind, Children: backing[tc.sourceStart : tc.sourceStart+4]}
					destination = object.Object{Kind: object.ArrayKind, Children: backing[tc.destStart : tc.destStart+4]}
					assertValues = func() error {
						for i, want := range tc.want {
							if got := backing[i]; got.Kind != object.IntegerKind || got.Value != want {
								return fmt.Errorf("backing[%d] = %#v; want %d", i, got, want)
							}
						}
						return nil
					}
				}

				context, err := NewExecutionContext(4, 2, 20)
				if err != nil {
					t.Fatal(err)
				}
				if err := context.OperandStack.Push(destination); err != nil {
					t.Fatal(err)
				}
				if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(0)}); err != nil {
					t.Fatal(err)
				}
				if err := context.OperandStack.Push(source); err != nil {
					t.Fatal(err)
				}
				if err := registry.Execute("putinterval", context); err != nil {
					t.Fatalf("putinterval: %v", err)
				}
				if context.OperandStack.Len() != 0 {
					t.Fatalf("successful putinterval left %d operands; want 0", context.OperandStack.Len())
				}
				if err := assertValues(); err != nil {
					t.Fatal(err)
				}
			})
		}
	}
}

// TestArrayIntervalEmptyBoundaryAndZeroLengthPutInterval covers zero-length
// intervals at the end of managed and inline arrays, including nested views.
func TestArrayIntervalEmptyBoundaryAndZeroLengthPutInterval(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, representation := range []string{"managed", "inline"} {
		t.Run(representation, func(t *testing.T) {
			values := []object.Object{
				{Kind: object.IntegerKind, Value: int64(11)},
				{Kind: object.IntegerKind, Value: int64(22)},
				{Kind: object.IntegerKind, Value: int64(33)},
			}
			container := object.Object{Kind: object.ArrayKind, Children: values}
			var managed *object.Array
			if representation == "managed" {
				managed = object.ArrayFrom(values)
				container = object.Object{Kind: object.ArrayKind, Value: managed}
			}

			context, err := NewExecutionContext(8, 2, 32)
			if err != nil {
				t.Fatal(err)
			}
			for _, operand := range []object.Object{
				container,
				{Kind: object.IntegerKind, Value: int64(3)},
				{Kind: object.IntegerKind, Value: int64(0)},
			} {
				if err := context.OperandStack.Push(operand); err != nil {
					t.Fatal(err)
				}
			}
			if err := registry.Execute("getinterval", context); err != nil {
				t.Fatalf("zero-length getinterval at end: %v", err)
			}
			viewValue, err := context.OperandStack.Pop()
			if err != nil || viewValue.Kind != object.ArrayKind {
				t.Fatalf("getinterval result = %#v, %v", viewValue, err)
			}

			if managed != nil {
				view, ok := viewValue.Value.(*object.Array)
				if !ok || view.Len() != 0 {
					t.Fatalf("managed empty view = %#v; want zero-length Array", viewValue.Value)
				}
				nested, err := view.Slice(0, 0)
				if err != nil || nested.Len() != 0 {
					t.Fatalf("nested empty view = %#v, %v", nested, err)
				}
			} else if len(viewValue.Children) != 0 {
				t.Fatalf("inline empty view length = %d; want 0", len(viewValue.Children))
			}

			emptySource := object.Object{Kind: object.ArrayKind, Children: []object.Object{}}
			if managed != nil {
				emptySource = object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(nil)}
			}
			for _, operand := range []object.Object{
				container,
				{Kind: object.IntegerKind, Value: int64(3)},
				emptySource,
			} {
				if err := context.OperandStack.Push(operand); err != nil {
					t.Fatal(err)
				}
			}
			if err := registry.Execute("putinterval", context); err != nil {
				t.Fatalf("zero-length putinterval at end: %v", err)
			}
			if context.OperandStack.Len() != 0 {
				t.Fatalf("operand stack length = %d; want 0", context.OperandStack.Len())
			}
			for i, want := range []int64{11, 22, 33} {
				var got object.Object
				if managed != nil {
					got, err = managed.Get(i)
				} else {
					got = values[i]
				}
				if err != nil || got.Kind != object.IntegerKind || got.Value != want {
					t.Fatalf("array[%d] = %#v, %v; want %d", i, got, err, want)
				}
			}
		})
	}
}

// TestArrayPutIntervalInvalidIntegerBoundariesAreAtomic ensures extreme and
// out-of-range indices fail without consuming operands or changing storage.
func TestArrayPutIntervalInvalidIntegerBoundariesAreAtomic(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name  string
		start int64
	}{
		{name: "negative index", start: -1},
		{name: "maximum int64 index", start: int64(^uint64(0) >> 1)},
		{name: "source exceeds remaining destination", start: 2},
	}
	for _, representation := range []string{"managed", "inline"} {
		for _, tc := range tests {
			t.Run(representation+"/"+tc.name, func(t *testing.T) {
				values := []object.Object{
					{Kind: object.IntegerKind, Value: int64(10)},
					{Kind: object.IntegerKind, Value: int64(20)},
					{Kind: object.IntegerKind, Value: int64(30)},
				}
				destination := object.Object{Kind: object.ArrayKind, Children: values}
				var managed *object.Array
				if representation == "managed" {
					managed = object.ArrayFrom(values)
					destination = object.Object{Kind: object.ArrayKind, Value: managed}
				}
				source := object.Object{Kind: object.ArrayKind, Children: []object.Object{
					{Kind: object.IntegerKind, Value: int64(40)},
					{Kind: object.IntegerKind, Value: int64(50)},
				}}
				if representation == "managed" {
					source = object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
						{Kind: object.IntegerKind, Value: int64(40)},
						{Kind: object.IntegerKind, Value: int64(50)},
					})}
				}
				context, err := NewExecutionContext(8, 2, 32)
				if err != nil {
					t.Fatal(err)
				}
				operands := []object.Object{
					destination,
					{Kind: object.IntegerKind, Value: tc.start},
					source,
				}
				for _, operand := range operands {
					if err := context.OperandStack.Push(operand); err != nil {
						t.Fatal(err)
					}
				}
				if err := registry.Execute("putinterval", context); err == nil {
					t.Fatal("putinterval unexpectedly succeeded")
				}
				if context.OperandStack.Len() != len(operands) {
					t.Fatalf("operand stack length = %d; want %d", context.OperandStack.Len(), len(operands))
				}
				for i, want := range operands {
					got, peekErr := context.OperandStack.Peek(len(operands) - 1 - i)
					if peekErr != nil || got.Kind != want.Kind || got.Value != want.Value || (got.Kind == object.ArrayKind && representation == "inline" && len(got.Children) != len(want.Children)) {
						t.Fatalf("operand %d = %#v, %v; want %#v", i, got, peekErr, want)
					}
				}
				for i, want := range []int64{10, 20, 30} {
					var got object.Object
					if managed != nil {
						got, err = managed.Get(i)
					} else {
						got = values[i]
					}
					if err != nil || got.Kind != object.IntegerKind || got.Value != want {
						t.Fatalf("destination[%d] = %#v, %v; want %d", i, got, err, want)
					}
				}
			})
		}
	}
}

// TestArrayPutIntervalTypeErrorsPreserveOperandsAndStorage checks that invalid
// destination, index, and source types fail without partially changing state.
func TestArrayPutIntervalTypeErrorsPreserveOperandsAndStorage(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, representation := range []string{"managed", "inline"} {
		t.Run(representation, func(t *testing.T) {
			values := []object.Object{
				{Kind: object.IntegerKind, Value: int64(10)},
				{Kind: object.IntegerKind, Value: int64(20)},
				{Kind: object.IntegerKind, Value: int64(30)},
			}
			destination := object.Object{Kind: object.ArrayKind, Children: values}
			var managed *object.Array
			if representation == "managed" {
				managed = object.ArrayFrom(values)
				destination = object.Object{Kind: object.ArrayKind, Value: managed}
			}
			validSource := object.Object{Kind: object.ArrayKind, Children: []object.Object{
				{Kind: object.IntegerKind, Value: int64(40)},
			}}
			if representation == "managed" {
				validSource = object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
					{Kind: object.IntegerKind, Value: int64(40)},
				})}
			}
			tests := []struct {
				name   string
				dest   object.Object
				start  object.Object
				source object.Object
			}{
				{name: "invalid destination type", dest: object.Object{Kind: object.IntegerKind, Value: int64(9)}, start: object.Object{Kind: object.IntegerKind, Value: int64(0)}, source: validSource},
				{name: "invalid index type", dest: destination, start: object.Object{Kind: object.BooleanKind, Value: true}, source: validSource},
				{name: "invalid source type", dest: destination, start: object.Object{Kind: object.IntegerKind, Value: int64(0)}, source: object.Object{Kind: object.IntegerKind, Value: int64(7)}},
			}
			for _, tc := range tests {
				t.Run(tc.name, func(t *testing.T) {
					context, err := NewExecutionContext(8, 2, 32)
					if err != nil {
						t.Fatal(err)
					}
					operands := []object.Object{tc.dest, tc.start, tc.source}
					for _, operand := range operands {
						if err := context.OperandStack.Push(operand); err != nil {
							t.Fatal(err)
						}
					}
					if err := registry.Execute("putinterval", context); err == nil {
						t.Fatal("putinterval unexpectedly succeeded")
					}
					if context.OperandStack.Len() != len(operands) {
						t.Fatalf("operand stack length = %d; want %d", context.OperandStack.Len(), len(operands))
					}
					for i, want := range []object.Object{tc.source, tc.start, tc.dest} {
						got, peekErr := context.OperandStack.Peek(i)
						if peekErr != nil || got.Kind != want.Kind || got.Value != want.Value {
							t.Fatalf("operand %d = %#v, %v; want %#v", i, got, peekErr, want)
						}
					}
					if tc.dest.Kind == object.ArrayKind {
						for i, want := range []int64{10, 20, 30} {
							var got object.Object
							if managed != nil {
								got, err = managed.Get(i)
							} else {
								got = values[i]
							}
							if err != nil || got.Kind != object.IntegerKind || got.Value != want {
								t.Fatalf("destination[%d] = %#v, %v; want %d", i, got, err, want)
							}
						}
					}
				})
			}
		})
	}
}

// TestPutIntervalReadOnlyDestinationsAreAtomic verifies that access failures do
// not consume operands or mutate managed composite destinations.
func TestPutIntervalReadOnlyDestinationsAreAtomic(t *testing.T) {
	registry := NewStandardOperatorRegistry()

	array := object.ArrayFrom([]object.Object{
		{Kind: object.IntegerKind, Value: int64(10)},
		{Kind: object.IntegerKind, Value: int64(20)},
		{Kind: object.IntegerKind, Value: int64(30)},
	})
	if err := array.SetAccess(object.ReadOnly); err != nil {
		t.Fatal(err)
	}

	str := object.StringFromText("hello")
	if err := str.SetAccess(object.ReadOnly); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name        string
		destination object.Object
		source      object.Object
		check       func(t *testing.T)
	}{
		{
			name:        "read-only array",
			destination: object.Object{Kind: object.ArrayKind, Value: array},
			source: object.Object{Kind: object.ArrayKind, Children: []object.Object{
				{Kind: object.IntegerKind, Value: int64(99)},
			}},
			check: func(t *testing.T) {
				got, err := array.Values()
				if err != nil {
					t.Fatal(err)
				}
				want := []int64{10, 20, 30}
				if len(got) != len(want) {
					t.Fatalf("array length = %d; want %d", len(got), len(want))
				}
				for i, value := range got {
					if value.Kind != object.IntegerKind || value.Value != want[i] {
						t.Fatalf("array[%d] = %#v; want %d", i, value, want[i])
					}
				}
			},
		},
		{
			name:        "read-only string",
			destination: object.Object{Kind: object.StringKind, Value: str},
			source:      object.Object{Kind: object.StringKind, Value: object.StringFromText("XY")},
			check: func(t *testing.T) {
				if got, err := str.Text(); err != nil || got != "hello" {
					t.Fatalf("string = %q, %v; want hello", got, err)
				}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			context, err := NewExecutionContext(8, 2, 32)
			if err != nil {
				t.Fatal(err)
			}
			start := object.Object{Kind: object.IntegerKind, Value: int64(1)}
			for _, operand := range []object.Object{tc.destination, start, tc.source} {
				if err := context.OperandStack.Push(operand); err != nil {
					t.Fatal(err)
				}
			}

			if err := registry.Execute("putinterval", context); err == nil {
				t.Fatal("putinterval unexpectedly succeeded for read-only destination")
			}
			if context.OperandStack.Len() != 3 {
				t.Fatalf("operand stack length = %d; want 3", context.OperandStack.Len())
			}
			for i, want := range []object.Object{tc.source, start, tc.destination} {
				got, peekErr := context.OperandStack.Peek(i)
				if peekErr != nil || got.Kind != want.Kind || got.Value != want.Value {
					t.Fatalf("operand %d = %#v, %v; want %#v", i, got, peekErr, want)
				}
			}
			tc.check(t)
		})
	}
}

// TestPutIntervalRestrictedAccessModesPreserveOperands covers ExecuteOnly and
// NoAccess source and destination composites for both supported operand types.
func TestPutIntervalRestrictedAccessModesPreserveOperands(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	modes := []struct {
		name   string
		access object.Access
	}{
		{name: "execute-only", access: object.ExecuteOnly},
		{name: "no-access", access: object.NoAccess},
	}

	for _, mode := range modes {
		t.Run(mode.name, func(t *testing.T) {
			t.Run("array source", func(t *testing.T) {
				source := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(90)}})
				if err := source.SetAccess(mode.access); err != nil {
					t.Fatal(err)
				}
				destination := object.ArrayFrom([]object.Object{
					{Kind: object.IntegerKind, Value: int64(1)},
					{Kind: object.IntegerKind, Value: int64(2)},
				})
				assertPutIntervalAccessFailure(t, registry, object.Object{Kind: object.ArrayKind, Value: destination},
					object.Object{Kind: object.ArrayKind, Value: source})
				got, err := destination.Values()
				if err != nil {
					t.Fatal(err)
				}
				if got[0].Value != int64(1) || got[1].Value != int64(2) {
					t.Fatalf("destination after rejected source = %#v; want [1 2]", got)
				}
			})

			t.Run("string source", func(t *testing.T) {
				source := object.StringFromText("Z")
				if err := source.SetAccess(mode.access); err != nil {
					t.Fatal(err)
				}
				destination := object.StringFromText("ab")
				assertPutIntervalAccessFailure(t, registry, object.Object{Kind: object.StringKind, Value: destination},
					object.Object{Kind: object.StringKind, Value: source})
				if got, err := destination.Text(); err != nil || got != "ab" {
					t.Fatalf("destination after rejected source = %q, %v; want ab", got, err)
				}
			})

			t.Run("array destination", func(t *testing.T) {
				destination := object.ArrayFrom([]object.Object{
					{Kind: object.IntegerKind, Value: int64(1)},
					{Kind: object.IntegerKind, Value: int64(2)},
				})
				if err := destination.SetAccess(mode.access); err != nil {
					t.Fatal(err)
				}
				source := object.Object{Kind: object.ArrayKind, Children: []object.Object{
					{Kind: object.IntegerKind, Value: int64(90)},
				}}
				assertPutIntervalAccessFailure(t, registry, object.Object{Kind: object.ArrayKind, Value: destination}, source)
				if mode.access == object.ExecuteOnly {
					got, err := destination.ExecutableValues()
					if err != nil {
						t.Fatal(err)
					}
					if got[0].Value != int64(1) || got[1].Value != int64(2) {
						t.Fatalf("destination after rejected write = %#v; want [1 2]", got)
					}
				}
			})

			t.Run("string destination", func(t *testing.T) {
				destination := object.StringFromText("ab")
				if err := destination.SetAccess(mode.access); err != nil {
					t.Fatal(err)
				}
				source := object.Object{Kind: object.StringKind, Value: object.StringFromText("Z")}
				assertPutIntervalAccessFailure(t, registry, object.Object{Kind: object.StringKind, Value: destination}, source)
				if mode.access == object.ExecuteOnly {
					got, err := destination.ExecutableBytes()
					if err != nil {
						t.Fatal(err)
					}
					if string(got) != "ab" {
						t.Fatalf("destination after rejected write = %q; want ab", got)
					}
				}
			})
		})
	}
}

func assertPutIntervalAccessFailure(t *testing.T, registry *OperatorRegistry, destination, source object.Object) {
	t.Helper()
	context, err := NewExecutionContext(8, 2, 32)
	if err != nil {
		t.Fatal(err)
	}
	start := object.Object{Kind: object.IntegerKind, Value: int64(0)}
	for _, operand := range []object.Object{destination, start, source} {
		if err := context.OperandStack.Push(operand); err != nil {
			t.Fatal(err)
		}
	}
	if err := registry.Execute("putinterval", context); err == nil {
		t.Fatal("putinterval unexpectedly succeeded with restricted access")
	}
	if context.OperandStack.Len() != 3 {
		t.Fatalf("operand stack length = %d; want 3", context.OperandStack.Len())
	}
	for i, want := range []object.Object{source, start, destination} {
		got, peekErr := context.OperandStack.Peek(i)
		if peekErr != nil || got.Kind != want.Kind || got.Value != want.Value {
			t.Fatalf("operand %d = %#v, %v; want %#v", i, got, peekErr, want)
		}
	}
}

// TestPutIntervalOverlappingCompositeStorage verifies source snapshots when
// source and destination views overlap the same backing Array or String data.
func TestPutIntervalOverlappingCompositeStorage(t *testing.T) {
	registry := NewStandardOperatorRegistry()

	t.Run("managed array overlapping views", func(t *testing.T) {
		base := object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(1)},
			{Kind: object.IntegerKind, Value: int64(2)},
			{Kind: object.IntegerKind, Value: int64(3)},
			{Kind: object.IntegerKind, Value: int64(4)},
			{Kind: object.IntegerKind, Value: int64(5)},
			{Kind: object.IntegerKind, Value: int64(6)},
		})
		source, err := base.Slice(0, 3)
		if err != nil {
			t.Fatal(err)
		}
		destination, err := base.Slice(1, 5)
		if err != nil {
			t.Fatal(err)
		}
		context, err := NewExecutionContext(8, 2, 32)
		if err != nil {
			t.Fatal(err)
		}
		for _, operand := range []object.Object{
			{Kind: object.ArrayKind, Value: destination},
			{Kind: object.IntegerKind, Value: int64(1)},
			{Kind: object.ArrayKind, Value: source},
		} {
			if err := context.OperandStack.Push(operand); err != nil {
				t.Fatal(err)
			}
		}
		if err := registry.Execute("putinterval", context); err != nil {
			t.Fatalf("putinterval: %v", err)
		}
		if context.OperandStack.Len() != 0 {
			t.Fatalf("operand stack length = %d; want 0", context.OperandStack.Len())
		}
		assertArrayIntegerValues(t, base, []int64{1, 2, 1, 2, 3, 6})
	})

	t.Run("inline array overlapping children", func(t *testing.T) {
		backing := []object.Object{
			{Kind: object.IntegerKind, Value: int64(1)},
			{Kind: object.IntegerKind, Value: int64(2)},
			{Kind: object.IntegerKind, Value: int64(3)},
			{Kind: object.IntegerKind, Value: int64(4)},
			{Kind: object.IntegerKind, Value: int64(5)},
			{Kind: object.IntegerKind, Value: int64(6)},
		}
		destination := object.Object{Kind: object.ArrayKind, Children: backing[1:5]}
		source := object.Object{Kind: object.ArrayKind, Children: backing[0:3]}
		context, err := NewExecutionContext(8, 2, 32)
		if err != nil {
			t.Fatal(err)
		}
		for _, operand := range []object.Object{
			destination,
			{Kind: object.IntegerKind, Value: int64(1)},
			source,
		} {
			if err := context.OperandStack.Push(operand); err != nil {
				t.Fatal(err)
			}
		}
		if err := registry.Execute("putinterval", context); err != nil {
			t.Fatalf("putinterval: %v", err)
		}
		if context.OperandStack.Len() != 0 {
			t.Fatalf("operand stack length = %d; want 0", context.OperandStack.Len())
		}
		assertObjectIntegerValues(t, backing, []int64{1, 2, 1, 2, 3, 6})
	})

	t.Run("string overlapping views", func(t *testing.T) {
		base := object.StringFromText("abcdef")
		source, err := base.Slice(0, 3)
		if err != nil {
			t.Fatal(err)
		}
		destination, err := base.Slice(1, 5)
		if err != nil {
			t.Fatal(err)
		}
		context, err := NewExecutionContext(8, 2, 32)
		if err != nil {
			t.Fatal(err)
		}
		for _, operand := range []object.Object{
			{Kind: object.StringKind, Value: destination},
			{Kind: object.IntegerKind, Value: int64(1)},
			{Kind: object.StringKind, Value: source},
		} {
			if err := context.OperandStack.Push(operand); err != nil {
				t.Fatal(err)
			}
		}
		if err := registry.Execute("putinterval", context); err != nil {
			t.Fatalf("putinterval: %v", err)
		}
		if context.OperandStack.Len() != 0 {
			t.Fatalf("operand stack length = %d; want 0", context.OperandStack.Len())
		}
		if got, err := base.Text(); err != nil || got != "ababcf" {
			t.Fatalf("backing string = %q, %v; want ababcf", got, err)
		}
	})
}

func assertArrayIntegerValues(t *testing.T, array *object.Array, want []int64) {
	t.Helper()
	got, err := array.Values()
	if err != nil {
		t.Fatal(err)
	}
	assertObjectIntegerValues(t, got, want)
}

func assertObjectIntegerValues(t *testing.T, got []object.Object, want []int64) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("value count = %d; want %d", len(got), len(want))
	}
	for i, value := range got {
		if value.Kind != object.IntegerKind || value.Value != want[i] {
			t.Fatalf("value[%d] = %#v; want %d", i, value, want[i])
		}
	}
}

// TestPutIntervalEmptyAndIdentityBoundaries covers valid empty intervals,
// identical source/destination references, and constrained inline slice capacity.
func TestPutIntervalEmptyAndIdentityBoundaries(t *testing.T) {
	registry := NewStandardOperatorRegistry()

	t.Run("empty managed array source at destination end", func(t *testing.T) {
		destination := object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(4)},
			{Kind: object.IntegerKind, Value: int64(5)},
		})
		source := object.ArrayFrom(nil)
		context := executePutIntervalSuccessfully(t, registry,
			object.Object{Kind: object.ArrayKind, Value: destination}, 2,
			object.Object{Kind: object.ArrayKind, Value: source})
		if context.OperandStack.Len() != 0 {
			t.Fatalf("operand stack length = %d; want 0", context.OperandStack.Len())
		}
		assertArrayIntegerValues(t, destination, []int64{4, 5})
	})

	t.Run("empty inline array source", func(t *testing.T) {
		destination := object.Object{Kind: object.ArrayKind, Children: []object.Object{
			{Kind: object.IntegerKind, Value: int64(7)},
		}}
		source := object.Object{Kind: object.ArrayKind, Children: []object.Object{}}
		context := executePutIntervalSuccessfully(t, registry, destination, 1, source)
		if context.OperandStack.Len() != 0 {
			t.Fatalf("operand stack length = %d; want 0", context.OperandStack.Len())
		}
		assertObjectIntegerValues(t, destination.Children, []int64{7})
	})

	t.Run("empty managed array destination and source", func(t *testing.T) {
		destination := object.ArrayFrom(nil)
		source := object.ArrayFrom(nil)
		context := executePutIntervalSuccessfully(t, registry,
			object.Object{Kind: object.ArrayKind, Value: destination}, 0,
			object.Object{Kind: object.ArrayKind, Value: source})
		if context.OperandStack.Len() != 0 {
			t.Fatalf("operand stack length = %d; want 0", context.OperandStack.Len())
		}
		assertArrayIntegerValues(t, destination, []int64{})
	})

	t.Run("empty string source at destination end", func(t *testing.T) {
		destination := object.StringFromText("xy")
		source := object.StringFromText("")
		context := executePutIntervalSuccessfully(t, registry,
			object.Object{Kind: object.StringKind, Value: destination}, 2,
			object.Object{Kind: object.StringKind, Value: source})
		if context.OperandStack.Len() != 0 {
			t.Fatalf("operand stack length = %d; want 0", context.OperandStack.Len())
		}
		if got, err := destination.Text(); err != nil || got != "xy" {
			t.Fatalf("destination = %q, %v; want xy", got, err)
		}
	})

	t.Run("empty string destination and source", func(t *testing.T) {
		destination := object.StringFromText("")
		source := object.StringFromText("")
		context := executePutIntervalSuccessfully(t, registry,
			object.Object{Kind: object.StringKind, Value: destination}, 0,
			object.Object{Kind: object.StringKind, Value: source})
		if context.OperandStack.Len() != 0 {
			t.Fatalf("operand stack length = %d; want 0", context.OperandStack.Len())
		}
		if got, err := destination.Text(); err != nil || got != "" {
			t.Fatalf("destination = %q, %v; want empty", got, err)
		}
	})

	t.Run("same managed array reference", func(t *testing.T) {
		value := object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(8)},
			{Kind: object.IntegerKind, Value: int64(9)},
		})
		operand := object.Object{Kind: object.ArrayKind, Value: value}
		context := executePutIntervalSuccessfully(t, registry, operand, 0, operand)
		if context.OperandStack.Len() != 0 {
			t.Fatalf("operand stack length = %d; want 0", context.OperandStack.Len())
		}
		assertArrayIntegerValues(t, value, []int64{8, 9})
	})

	t.Run("same string reference", func(t *testing.T) {
		value := object.StringFromText("same")
		operand := object.Object{Kind: object.StringKind, Value: value}
		context := executePutIntervalSuccessfully(t, registry, operand, 0, operand)
		if context.OperandStack.Len() != 0 {
			t.Fatalf("operand stack length = %d; want 0", context.OperandStack.Len())
		}
		if got, err := value.Text(); err != nil || got != "same" {
			t.Fatalf("string = %q, %v; want same", got, err)
		}
	})

	t.Run("inline array overlap with constrained capacities", func(t *testing.T) {
		backing := []object.Object{
			{Kind: object.IntegerKind, Value: int64(1)},
			{Kind: object.IntegerKind, Value: int64(2)},
			{Kind: object.IntegerKind, Value: int64(3)},
			{Kind: object.IntegerKind, Value: int64(4)},
			{Kind: object.IntegerKind, Value: int64(5)},
			{Kind: object.IntegerKind, Value: int64(6)},
		}
		// The destination is capacity-limited to its visible length, while the
		// source retains the larger backing capacity. Both still overlap.
		destination := object.Object{Kind: object.ArrayKind, Children: backing[1:5:5]}
		source := object.Object{Kind: object.ArrayKind, Children: backing[0:3:6]}
		context := executePutIntervalSuccessfully(t, registry, destination, 1, source)
		if context.OperandStack.Len() != 0 {
			t.Fatalf("operand stack length = %d; want 0", context.OperandStack.Len())
		}
		assertObjectIntegerValues(t, backing, []int64{1, 2, 1, 2, 3, 6})
	})
}

func executePutIntervalSuccessfully(t *testing.T, registry *OperatorRegistry, destination object.Object, start int64, source object.Object) *ExecutionContext {
	t.Helper()
	context, err := NewExecutionContext(8, 2, 32)
	if err != nil {
		t.Fatal(err)
	}
	for _, operand := range []object.Object{
		destination,
		{Kind: object.IntegerKind, Value: start},
		source,
	} {
		if err := context.OperandStack.Push(operand); err != nil {
			t.Fatal(err)
		}
	}
	if err := registry.Execute("putinterval", context); err != nil {
		t.Fatalf("putinterval: %v", err)
	}
	return context
}

// TestPutIntervalInvalidRangesPreserveState verifies rejected intervals neither
// mutate their destination nor consume the operator's three operands.
func TestPutIntervalInvalidRangesPreserveState(t *testing.T) {
	registry := NewStandardOperatorRegistry()

	t.Run("array negative start", func(t *testing.T) {
		destination := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(1)}})
		source := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(9)}})
		executePutIntervalExpectFailure(t, registry,
			object.Object{Kind: object.ArrayKind, Value: destination}, -1,
			object.Object{Kind: object.ArrayKind, Value: source})
		assertArrayIntegerValues(t, destination, []int64{1})
	})

	t.Run("array empty source beyond end", func(t *testing.T) {
		destination := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(2)}})
		source := object.ArrayFrom(nil)
		executePutIntervalExpectFailure(t, registry,
			object.Object{Kind: object.ArrayKind, Value: destination}, 2,
			object.Object{Kind: object.ArrayKind, Value: source})
		assertArrayIntegerValues(t, destination, []int64{2})
	})

	t.Run("array nonempty source at exact end", func(t *testing.T) {
		destination := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(3)}})
		source := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(8)}})
		executePutIntervalExpectFailure(t, registry,
			object.Object{Kind: object.ArrayKind, Value: destination}, 1,
			object.Object{Kind: object.ArrayKind, Value: source})
		assertArrayIntegerValues(t, destination, []int64{3})
	})

	t.Run("array nonempty source beyond end", func(t *testing.T) {
		destination := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(4)}})
		source := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(8)}})
		executePutIntervalExpectFailure(t, registry,
			object.Object{Kind: object.ArrayKind, Value: destination}, 2,
			object.Object{Kind: object.ArrayKind, Value: source})
		assertArrayIntegerValues(t, destination, []int64{4})
	})

	t.Run("array max int64 start", func(t *testing.T) {
		destination := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(5)}})
		source := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(9)}})
		executePutIntervalExpectFailure(t, registry,
			object.Object{Kind: object.ArrayKind, Value: destination}, int64(^uint64(0)>>1),
			object.Object{Kind: object.ArrayKind, Value: source})
		assertArrayIntegerValues(t, destination, []int64{5})
	})

	t.Run("string negative start", func(t *testing.T) {
		destination := object.StringFromText("a")
		source := object.StringFromText("Z")
		executePutIntervalExpectFailure(t, registry,
			object.Object{Kind: object.StringKind, Value: destination}, -1,
			object.Object{Kind: object.StringKind, Value: source})
		if got, err := destination.Text(); err != nil || got != "a" {
			t.Fatalf("destination = %q, %v; want a", got, err)
		}
	})

	t.Run("string empty source beyond end", func(t *testing.T) {
		destination := object.StringFromText("b")
		source := object.StringFromText("")
		executePutIntervalExpectFailure(t, registry,
			object.Object{Kind: object.StringKind, Value: destination}, 2,
			object.Object{Kind: object.StringKind, Value: source})
		if got, err := destination.Text(); err != nil || got != "b" {
			t.Fatalf("destination = %q, %v; want b", got, err)
		}
	})

	t.Run("string nonempty source at exact end", func(t *testing.T) {
		destination := object.StringFromText("c")
		source := object.StringFromText("X")
		executePutIntervalExpectFailure(t, registry,
			object.Object{Kind: object.StringKind, Value: destination}, 1,
			object.Object{Kind: object.StringKind, Value: source})
		if got, err := destination.Text(); err != nil || got != "c" {
			t.Fatalf("destination = %q, %v; want c", got, err)
		}
	})

	t.Run("string nonempty source beyond end", func(t *testing.T) {
		destination := object.StringFromText("d")
		source := object.StringFromText("X")
		executePutIntervalExpectFailure(t, registry,
			object.Object{Kind: object.StringKind, Value: destination}, 2,
			object.Object{Kind: object.StringKind, Value: source})
		if got, err := destination.Text(); err != nil || got != "d" {
			t.Fatalf("destination = %q, %v; want d", got, err)
		}
	})

	t.Run("string max int64 start", func(t *testing.T) {
		destination := object.StringFromText("e")
		source := object.StringFromText("X")
		executePutIntervalExpectFailure(t, registry,
			object.Object{Kind: object.StringKind, Value: destination}, int64(^uint64(0)>>1),
			object.Object{Kind: object.StringKind, Value: source})
		if got, err := destination.Text(); err != nil || got != "e" {
			t.Fatalf("destination = %q, %v; want e", got, err)
		}
	})
}

func executePutIntervalExpectFailure(t *testing.T, registry *OperatorRegistry, destination object.Object, start int64, source object.Object) {
	t.Helper()
	context, err := NewExecutionContext(8, 2, 32)
	if err != nil {
		t.Fatal(err)
	}
	for _, operand := range []object.Object{
		destination,
		{Kind: object.IntegerKind, Value: start},
		source,
	} {
		if err := context.OperandStack.Push(operand); err != nil {
			t.Fatal(err)
		}
	}
	if err := registry.Execute("putinterval", context); err == nil {
		t.Fatal("putinterval unexpectedly succeeded for invalid interval")
	}
	if context.OperandStack.Len() != 3 {
		t.Fatalf("operand stack length = %d; want 3", context.OperandStack.Len())
	}
	for i, want := range []object.Object{source, {Kind: object.IntegerKind, Value: start}, destination} {
		got, peekErr := context.OperandStack.Peek(i)
		if peekErr != nil || got.Kind != want.Kind || got.Value != want.Value || len(got.Children) != len(want.Children) {
			t.Fatalf("operand %d = %#v, %v; want %#v", i, got, peekErr, want)
		}
	}
}

// TestPutIntervalTypeErrorsPreserveOperands verifies source/destination type
// mismatches and invalid index types are rejected without consuming operands.
func TestPutIntervalTypeErrorsPreserveOperands(t *testing.T) {
	registry := NewStandardOperatorRegistry()

	t.Run("array destination rejects non-array sources", func(t *testing.T) {
		for _, source := range []object.Object{
			{Kind: object.StringKind, Value: object.StringFromText("x")},
			{Kind: object.IntegerKind, Value: int64(1)},
			{Kind: object.BooleanKind, Value: true},
		} {
			destination := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(4)}})
			executePutIntervalOperandsExpectFailure(t, registry,
				object.Object{Kind: object.ArrayKind, Value: destination},
				object.Object{Kind: object.IntegerKind, Value: int64(0)}, source)
			assertArrayIntegerValues(t, destination, []int64{4})
		}
	})

	t.Run("string destination rejects non-string sources", func(t *testing.T) {
		for _, source := range []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(7)}})},
			{Kind: object.IntegerKind, Value: int64(1)},
			{Kind: object.BooleanKind, Value: true},
		} {
			destination := object.StringFromText("keep")
			executePutIntervalOperandsExpectFailure(t, registry,
				object.Object{Kind: object.StringKind, Value: destination},
				object.Object{Kind: object.IntegerKind, Value: int64(0)}, source)
			if got, err := destination.Text(); err != nil || got != "keep" {
				t.Fatalf("destination = %q, %v; want keep", got, err)
			}
		}
	})

	t.Run("unsupported destination kind", func(t *testing.T) {
		for _, source := range []object.Object{
			{Kind: object.ArrayKind, Value: object.ArrayFrom(nil)},
			{Kind: object.StringKind, Value: object.StringFromText("")},
		} {
			destination := object.Object{Kind: object.IntegerKind, Value: int64(12)}
			executePutIntervalOperandsExpectFailure(t, registry, destination,
				object.Object{Kind: object.IntegerKind, Value: int64(0)}, source)
		}
	})

	t.Run("array destination rejects non-integer start", func(t *testing.T) {
		destination := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(2)}})
		source := object.ArrayFrom(nil)
		executePutIntervalOperandsExpectFailure(t, registry,
			object.Object{Kind: object.ArrayKind, Value: destination},
			object.Object{Kind: object.RealKind, Value: float64(0)}, object.Object{Kind: object.ArrayKind, Value: source})
		assertArrayIntegerValues(t, destination, []int64{2})
	})

	t.Run("string destination rejects non-integer start", func(t *testing.T) {
		destination := object.StringFromText("safe")
		source := object.StringFromText("")
		executePutIntervalOperandsExpectFailure(t, registry,
			object.Object{Kind: object.StringKind, Value: destination},
			object.Object{Kind: object.BooleanKind, Value: true}, object.Object{Kind: object.StringKind, Value: source})
		if got, err := destination.Text(); err != nil || got != "safe" {
			t.Fatalf("destination = %q, %v; want safe", got, err)
		}
	})
}

func executePutIntervalOperandsExpectFailure(t *testing.T, registry *OperatorRegistry, destination, start, source object.Object) {
	t.Helper()
	context, err := NewExecutionContext(8, 2, 32)
	if err != nil {
		t.Fatal(err)
	}
	for _, operand := range []object.Object{destination, start, source} {
		if err := context.OperandStack.Push(operand); err != nil {
			t.Fatal(err)
		}
	}
	if err := registry.Execute("putinterval", context); err == nil {
		t.Fatal("putinterval unexpectedly succeeded for invalid operand types")
	}
	if context.OperandStack.Len() != 3 {
		t.Fatalf("operand stack length = %d; want 3", context.OperandStack.Len())
	}
	for i, want := range []object.Object{source, start, destination} {
		got, peekErr := context.OperandStack.Peek(i)
		if peekErr != nil || got.Kind != want.Kind || got.Value != want.Value ||
			got.Identity != want.Identity || len(got.Children) != len(want.Children) {
			t.Fatalf("operand %d = %#v, %v; want %#v", i, got, peekErr, want)
		}
	}
}

// TestPutIntervalAccessPermissions verifies independent read permissions on
// sources and write permissions on destinations for both composite types.
func TestPutIntervalAccessPermissions(t *testing.T) {
	registry := NewStandardOperatorRegistry()

	t.Run("array readonly source is readable", func(t *testing.T) {
		source := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(6)}})
		if err := source.SetAccess(object.ReadOnly); err != nil {
			t.Fatal(err)
		}
		destination := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(0)}})
		executePutIntervalSuccessfully(t, registry,
			object.Object{Kind: object.ArrayKind, Value: destination}, 0,
			object.Object{Kind: object.ArrayKind, Value: source})
		assertArrayIntegerValues(t, destination, []int64{6})
	})

	t.Run("array executeonly source rejected", func(t *testing.T) {
		source := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(6)}})
		if err := source.SetAccess(object.ExecuteOnly); err != nil {
			t.Fatal(err)
		}
		destination := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(0)}})
		executePutIntervalOperandsExpectFailure(t, registry,
			object.Object{Kind: object.ArrayKind, Value: destination},
			object.Object{Kind: object.IntegerKind, Value: int64(0)},
			object.Object{Kind: object.ArrayKind, Value: source})
		assertArrayIntegerValues(t, destination, []int64{0})
	})

	t.Run("array noaccess source rejected", func(t *testing.T) {
		source := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(6)}})
		if err := source.SetAccess(object.NoAccess); err != nil {
			t.Fatal(err)
		}
		destination := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(0)}})
		executePutIntervalOperandsExpectFailure(t, registry,
			object.Object{Kind: object.ArrayKind, Value: destination},
			object.Object{Kind: object.IntegerKind, Value: int64(0)},
			object.Object{Kind: object.ArrayKind, Value: source})
		assertArrayIntegerValues(t, destination, []int64{0})
	})

	for _, access := range []object.Access{object.ReadOnly, object.ExecuteOnly, object.NoAccess} {
		t.Run("array destination rejects access "+string(rune('0'+byte(access))), func(t *testing.T) {
			destination := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(3)}})
			alias, err := destination.Slice(0, destination.Len())
			if err != nil {
				t.Fatal(err)
			}
			if err := destination.SetAccess(access); err != nil {
				t.Fatal(err)
			}
			source := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(9)}})
			executePutIntervalOperandsExpectFailure(t, registry,
				object.Object{Kind: object.ArrayKind, Value: destination},
				object.Object{Kind: object.IntegerKind, Value: int64(0)},
				object.Object{Kind: object.ArrayKind, Value: source})
			assertArrayIntegerValues(t, alias, []int64{3})
		})
	}

	t.Run("string readonly source is readable", func(t *testing.T) {
		source := object.StringFromText("R")
		if err := source.SetAccess(object.ReadOnly); err != nil {
			t.Fatal(err)
		}
		destination := object.StringFromText("_")
		executePutIntervalSuccessfully(t, registry,
			object.Object{Kind: object.StringKind, Value: destination}, 0,
			object.Object{Kind: object.StringKind, Value: source})
		if got, err := destination.Text(); err != nil || got != "R" {
			t.Fatalf("destination = %q, %v; want R", got, err)
		}
	})

	t.Run("string executeonly source rejected", func(t *testing.T) {
		source := object.StringFromText("R")
		if err := source.SetAccess(object.ExecuteOnly); err != nil {
			t.Fatal(err)
		}
		destination := object.StringFromText("_")
		executePutIntervalOperandsExpectFailure(t, registry,
			object.Object{Kind: object.StringKind, Value: destination},
			object.Object{Kind: object.IntegerKind, Value: int64(0)},
			object.Object{Kind: object.StringKind, Value: source})
		if got, err := destination.Text(); err != nil || got != "_" {
			t.Fatalf("destination = %q, %v; want _", got, err)
		}
	})

	t.Run("string noaccess source rejected", func(t *testing.T) {
		source := object.StringFromText("R")
		if err := source.SetAccess(object.NoAccess); err != nil {
			t.Fatal(err)
		}
		destination := object.StringFromText("_")
		executePutIntervalOperandsExpectFailure(t, registry,
			object.Object{Kind: object.StringKind, Value: destination},
			object.Object{Kind: object.IntegerKind, Value: int64(0)},
			object.Object{Kind: object.StringKind, Value: source})
		if got, err := destination.Text(); err != nil || got != "_" {
			t.Fatalf("destination = %q, %v; want _", got, err)
		}
	})

	for _, access := range []object.Access{object.ReadOnly, object.ExecuteOnly, object.NoAccess} {
		t.Run("string destination rejects access "+string(rune('0'+byte(access))), func(t *testing.T) {
			destination := object.StringFromText("S")
			alias, err := destination.Slice(0, destination.Len())
			if err != nil {
				t.Fatal(err)
			}
			if err := destination.SetAccess(access); err != nil {
				t.Fatal(err)
			}
			source := object.StringFromText("X")
			executePutIntervalOperandsExpectFailure(t, registry,
				object.Object{Kind: object.StringKind, Value: destination},
				object.Object{Kind: object.IntegerKind, Value: int64(0)},
				object.Object{Kind: object.StringKind, Value: source})
			if got, err := alias.Text(); err != nil || got != "S" {
				t.Fatalf("destination backing = %q, %v; want S", got, err)
			}
		})
	}
}

// TestPutIntervalAccessErrorPrecedence keeps Array and String permission
// failures consistent when the interval or source is invalid as well.
func TestPutIntervalAccessErrorPrecedence(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name        string
		destination object.Object
		source      object.Object
		want        string
	}{
		{
			name: "array readonly destination precedes out of range",
			destination: func() object.Object {
				a := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(1)}})
				if err := a.SetAccess(object.ReadOnly); err != nil {
					t.Fatal(err)
				}
				return object.Object{Kind: object.ArrayKind, Value: a}
			}(),
			source: object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(2)}, {Kind: object.IntegerKind, Value: int64(3)}})},
			want:   "destination array is not writable",
		},
		{
			name: "string readonly destination precedes out of range",
			destination: func() object.Object {
				s := object.StringFromText("A")
				if err := s.SetAccess(object.ReadOnly); err != nil {
					t.Fatal(err)
				}
				return object.Object{Kind: object.StringKind, Value: s}
			}(),
			source: object.Object{Kind: object.StringKind, Value: object.StringFromText("BC")},
			want:   "destination string is not writable",
		},
		{
			name: "array readonly destination precedes unreadable source",
			destination: func() object.Object {
				a := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(1)}})
				if err := a.SetAccess(object.ReadOnly); err != nil {
					t.Fatal(err)
				}
				return object.Object{Kind: object.ArrayKind, Value: a}
			}(),
			source: func() object.Object {
				a := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(2)}})
				if err := a.SetAccess(object.NoAccess); err != nil {
					t.Fatal(err)
				}
				return object.Object{Kind: object.ArrayKind, Value: a}
			}(),
			want: "destination array is not writable",
		},
		{
			name: "string readonly destination precedes unreadable source",
			destination: func() object.Object {
				s := object.StringFromText("A")
				if err := s.SetAccess(object.ReadOnly); err != nil {
					t.Fatal(err)
				}
				return object.Object{Kind: object.StringKind, Value: s}
			}(),
			source: func() object.Object {
				s := object.StringFromText("B")
				if err := s.SetAccess(object.NoAccess); err != nil {
					t.Fatal(err)
				}
				return object.Object{Kind: object.StringKind, Value: s}
			}(),
			want: "destination string is not writable",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			context, err := NewExecutionContext(8, 2, 32)
			if err != nil {
				t.Fatal(err)
			}
			start := object.Object{Kind: object.IntegerKind, Value: int64(0)}
			for _, operand := range []object.Object{tc.destination, start, tc.source} {
				if err := context.OperandStack.Push(operand); err != nil {
					t.Fatal(err)
				}
			}
			err = registry.Execute("putinterval", context)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("error = %v; want containing %q", err, tc.want)
			}
			if context.OperandStack.Len() != 3 {
				t.Fatalf("operand stack length = %d; want 3", context.OperandStack.Len())
			}
		})
	}
}

// TestDictionaryOperatorsComposeAcrossAliasedKeyLifecycle exercises the
// dictionary operators as one workflow rather than as isolated primitives.
func TestDictionaryOperatorsComposeAcrossAliasedKeyLifecycle(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	context, err := NewExecutionContext(8, 2, 100)
	if err != nil {
		t.Fatal(err)
	}

	// dict consumes the requested capacity and returns a dictionary.
	if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("dict", context); err != nil {
		t.Fatalf("dict: %v", err)
	}
	dictionaryObject, err := context.OperandStack.Pop()
	if err != nil || dictionaryObject.Kind != object.DictionaryKind {
		t.Fatalf("dict result = %#v, err=%v", dictionaryObject, err)
	}
	dictionary, ok := dictionaryObject.Value.(*object.Dictionary)
	if !ok || dictionary == nil || dictionary.Capacity() != 1 {
		t.Fatalf("dict payload = %T, capacity mismatch", dictionaryObject.Value)
	}

	// maxlength reports the declared capacity without changing the dictionary.
	if err := context.OperandStack.Push(dictionaryObject); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("maxlength", context); err != nil {
		t.Fatalf("maxlength: %v", err)
	}
	maxLength, err := context.OperandStack.Pop()
	if err != nil || maxLength.Kind != object.IntegerKind || maxLength.Value != int64(1) {
		t.Fatalf("maxlength result = %#v, err=%v; want 1", maxLength, err)
	}
	if dictionary.Len() != 0 {
		t.Fatalf("maxlength changed dictionary length to %d", dictionary.Len())
	}

	stringKey := object.Object{Kind: object.StringKind, Value: "shared"}
	literalNameKey := object.Object{Kind: object.LiteralNameKind, Value: "shared"}
	dictOperand := func() {
		t.Helper()
		if err := context.OperandStack.Push(dictionaryObject); err != nil {
			t.Fatal(err)
		}
	}

	// Insert using a string key, then replace through its literal-name alias
	// while the dictionary is already at capacity.
	dictOperand()
	_ = context.OperandStack.Push(stringKey)
	_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(10)})
	if err := registry.Execute("put", context); err != nil {
		t.Fatalf("put string key: %v", err)
	}
	dictOperand()
	_ = context.OperandStack.Push(literalNameKey)
	_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(20)})
	if err := registry.Execute("put", context); err != nil {
		t.Fatalf("put literal-name alias at full capacity: %v", err)
	}
	if dictionary.Len() != 1 {
		t.Fatalf("dictionary length after alias replacement = %d, want 1", dictionary.Len())
	}

	// get and known must resolve the alternate key representation.
	dictOperand()
	_ = context.OperandStack.Push(stringKey)
	if err := registry.Execute("get", context); err != nil {
		t.Fatalf("get through string alias: %v", err)
	}
	got, err := context.OperandStack.Pop()
	if err != nil || got.Kind != object.IntegerKind || got.Value != int64(20) {
		t.Fatalf("get through string alias = %#v, err=%v; want 20", got, err)
	}
	dictOperand()
	_ = context.OperandStack.Push(literalNameKey)
	if err := registry.Execute("known", context); err != nil {
		t.Fatalf("known through literal-name alias: %v", err)
	}
	known, err := context.OperandStack.Pop()
	if err != nil || known.Kind != object.BooleanKind || known.Value != true {
		t.Fatalf("known existing alias = %#v, err=%v; want true", known, err)
	}

	// A missing get is an error and must leave both operands intact.
	missingKey := object.Object{Kind: object.LiteralNameKind, Value: "missing"}
	dictOperand()
	_ = context.OperandStack.Push(missingKey)
	beforeMissingGet := append([]object.Object(nil), context.OperandStack.values...)
	if err := registry.Execute("get", context); err == nil {
		t.Fatal("get of missing key succeeded")
	}
	if !reflect.DeepEqual(context.OperandStack.values, beforeMissingGet) {
		t.Fatal("failed get consumed or changed its operands")
	}
	if dictionary.Len() != 1 {
		t.Fatalf("failed get changed dictionary length to %d", dictionary.Len())
	}
	context.OperandStack.Clear()

	// undef through an alias removes the sole entry; repeated undef is harmless.
	dictOperand()
	_ = context.OperandStack.Push(stringKey)
	if err := registry.Execute("undef", context); err != nil {
		t.Fatalf("undef through string alias: %v", err)
	}
	if dictionary.Len() != 0 {
		t.Fatalf("dictionary length after undef = %d, want 0", dictionary.Len())
	}
	dictOperand()
	_ = context.OperandStack.Push(missingKey)
	if err := registry.Execute("known", context); err != nil {
		t.Fatalf("known missing key: %v", err)
	}
	known, err = context.OperandStack.Pop()
	if err != nil || known.Kind != object.BooleanKind || known.Value != false {
		t.Fatalf("known missing = %#v, err=%v; want false", known, err)
	}
	dictOperand()
	_ = context.OperandStack.Push(missingKey)
	if err := registry.Execute("undef", context); err != nil {
		t.Fatalf("undef missing key: %v", err)
	}

	// Deletion frees the one available slot for a different key.
	replacementKey := object.Object{Kind: object.LiteralNameKind, Value: "replacement"}
	dictOperand()
	_ = context.OperandStack.Push(replacementKey)
	_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(30)})
	if err := registry.Execute("put", context); err != nil {
		t.Fatalf("put after undef: %v", err)
	}
	if context.OperandStack.Len() != 0 || dictionary.Len() != 1 {
		t.Fatalf("final state: stack=%d dictionary length=%d, want 0/1", context.OperandStack.Len(), dictionary.Len())
	}
	if value, found, err := dictionary.Get(replacementKey); err != nil || !found || value.Value != int64(30) {
		t.Fatalf("final replacement lookup = %#v found=%v err=%v", value, found, err)
	}
}

// TestInterpreterNestedScopeStringKeyStoreUndefRestoresOuterBinding composes
// String/LiteralName key aliases with nearest-scope store and explicit undef.
func TestInterpreterNestedScopeStringKeyStoreUndefRestoresOuterBinding(t *testing.T) {
	context, err := NewExecutionContext(16, 6, 100)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}

	name := "increment_513_scope_alias"
	literalKey := object.Object{Kind: object.LiteralNameKind, Value: name}
	stringKey := object.Object{Kind: object.StringKind, Value: name}
	outerValue := object.Object{Kind: object.IntegerKind, Value: int64(11)}
	innerValue := object.Object{Kind: object.IntegerKind, Value: int64(22)}
	replacement := object.Object{Kind: object.IntegerKind, Value: int64(33)}
	if err := context.UserDictionary.Put(literalKey, outerValue); err != nil {
		t.Fatal(err)
	}

	inner, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	if err := inner.Put(stringKey, innerValue); err != nil {
		t.Fatal(err)
	}
	innerObject := object.Object{Kind: object.DictionaryKind, Value: inner}
	baseStack := append([]*object.Dictionary(nil), context.DictionaryStack.values...)
	executable := func(operator string) object.Object {
		return object.Object{Kind: object.NameKind, Value: operator, Executable: true}
	}

	program := &object.Program{Objects: []object.Object{
		innerObject,
		executable("begin"),
		stringKey,
		executable("load"), // resolves the inner String-key binding
		stringKey,
		replacement,
		executable("store"), // updates the nearest binding through its alias
		innerObject,
		literalKey,
		executable("undef"), // removes the inner entry through the other alias
		stringKey,
		executable("load"), // now resolves the outer LiteralName binding
		executable("end"),
		object.Object{Kind: object.NameKind, Value: name, Executable: true},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute nested String-key lifecycle: %v", err)
	}

	if inner.Len() != 0 {
		t.Fatalf("inner dictionary length after undef = %d, want 0", inner.Len())
	}
	if got, found, err := inner.Get(stringKey); err != nil || found {
		t.Fatalf("inner alias after undef = %#v found=%v err=%v; want absent", got, found, err)
	}
	if got, found, err := context.UserDictionary.Get(literalKey); err != nil || !found ||
		got.Kind != outerValue.Kind || got.Value != outerValue.Value {
		t.Fatalf("outer binding after inner undef/store = %#v found=%v err=%v; want %#v", got, found, err, outerValue)
	}

	if context.DictionaryStack.Len() != len(baseStack) {
		t.Fatalf("dictionary stack depth = %d, want %d", context.DictionaryStack.Len(), len(baseStack))
	}
	for index, dictionary := range baseStack {
		if context.DictionaryStack.values[index] != dictionary {
			t.Fatalf("dictionary stack entry %d changed after end", index)
		}
	}

	if context.OperandStack.Len() != 3 {
		t.Fatalf("operand stack length = %d, want 3", context.OperandStack.Len())
	}
	for index, want := range []object.Object{innerValue, outerValue, outerValue} {
		got, err := context.OperandStack.At(index)
		if err != nil || got.Kind != want.Kind || got.Value != want.Value {
			t.Fatalf("operand %d = %#v err=%v; want %#v", index, got, err, want)
		}
	}
}

// TestExecuteDeferredIntegrityFailureRollsBackDictionaryEntries covers the
// terminal-operator path where integrity failure is synthesized during defer.
func TestExecuteDeferredIntegrityFailureRollsBackDictionaryEntries(t *testing.T) {
	var originalDictionaries *DictionaryStack
	registry := NewOperatorRegistry()
	if err := registry.Register("increment-514-pop-and-replace-final", func(context *ExecutionContext) error {
		if _, err := originalDictionaries.Pop(); err != nil {
			return err
		}
		replacementOperands, err := NewOperandStack(8)
		if err != nil {
			return err
		}
		replacementDictionaries, err := NewDictionaryStack(8)
		if err != nil {
			return err
		}
		context.OperandStack = replacementOperands
		context.DictionaryStack = replacementDictionaries
		context.userDictionaryIdentity = nil
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	context, err := NewExecutionContext(8, 4, 30)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}
	originalOperands := context.OperandStack
	originalDictionaries = context.DictionaryStack
	originalExecution := context.ExecutionStack
	entrySnapshot := append([]*object.Dictionary(nil), originalDictionaries.values...)
	systemDictionary, userDictionary := context.SystemDictionary, context.UserDictionary
	userDictionaryIdentity := context.userDictionaryIdentity

	err = interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.OperatorKind, Value: "increment-514-pop-and-replace-final"},
	}})
	if err == nil || err.Error() != "vm: operator replaced an execution context stack" {
		t.Fatalf("Execute error = %v, want deferred stack-integrity error", err)
	}
	if context.OperandStack != originalOperands || context.DictionaryStack != originalDictionaries {
		t.Fatal("original core stack pointers were not restored")
	}
	if context.ExecutionStack != originalExecution {
		t.Fatal("previous execution stack pointer was not restored")
	}
	if !reflect.DeepEqual(originalDictionaries.values, entrySnapshot) {
		t.Fatalf("dictionary entries after deferred integrity failure = %#v, want %#v", originalDictionaries.values, entrySnapshot)
	}
	if context.SystemDictionary != systemDictionary || context.UserDictionary != userDictionary {
		t.Fatal("permanent dictionary metadata changed")
	}
	if context.userDictionaryIdentity != userDictionaryIdentity {
		t.Fatal("permanent user dictionary identity was not restored")
	}
	if current, err := originalDictionaries.Current(); err != nil || current != userDictionary {
		t.Fatalf("Current after rollback = %p, %v; want userdict %p", current, err, userDictionary)
	}
	if found, ok, err := originalDictionaries.Find(object.Object{Kind: object.LiteralNameKind, Value: "increment-514-pop-and-replace-final"}); err != nil || !ok || found != systemDictionary {
		t.Fatalf("Find system operator after rollback = %p, found=%v err=%v; want systemdict %p", found, ok, err, systemDictionary)
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("interpreter execution stack after failure = %d, want 0", interpreter.ExecutionStack.Len())
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(514)},
	}}); err != nil {
		t.Fatalf("reuse interpreter after deferred integrity failure: %v", err)
	}
	if got, err := originalOperands.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(514) {
		t.Fatalf("reused interpreter result = %#v, %v; want 514", got, err)
	}
	if context.OperandStack != originalOperands || context.DictionaryStack != originalDictionaries || context.ExecutionStack != originalExecution {
		t.Fatal("context stack identities changed during interpreter reuse")
	}
}

// TestExecuteDeferredExecutionStackIntegrityFailureRollsBackDictionaryEntries
// covers a deferred integrity error when only the execution-stack pointer is
// replaced after the original dictionary stack has been mutated.
func TestExecuteDeferredExecutionStackIntegrityFailureRollsBackDictionaryEntries(t *testing.T) {
	registry := NewOperatorRegistry()
	if err := registry.Register("increment-515-replace-execution-stack-final", func(context *ExecutionContext) error {
		if _, err := context.DictionaryStack.Pop(); err != nil {
			return err
		}
		replacement, err := NewExecutionStack(8)
		if err != nil {
			return err
		}
		context.ExecutionStack = replacement
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	context, err := NewExecutionContext(8, 4, 30)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}
	originalOperands := context.OperandStack
	originalDictionaries := context.DictionaryStack
	originalExecution := context.ExecutionStack
	interpreterExecution := interpreter.ExecutionStack
	entrySnapshot := append([]*object.Dictionary(nil), originalDictionaries.values...)
	systemDictionary, userDictionary := context.SystemDictionary, context.UserDictionary

	err = interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.OperatorKind, Value: "increment-515-replace-execution-stack-final"},
	}})
	if err == nil || err.Error() != "vm: operator replaced an execution context stack" {
		t.Fatalf("Execute error = %v, want deferred stack-integrity error", err)
	}
	if context.OperandStack != originalOperands || context.DictionaryStack != originalDictionaries {
		t.Fatal("unchanged operand/dictionary stack pointers were not preserved")
	}
	if context.ExecutionStack != originalExecution {
		t.Fatal("previous execution-stack pointer was not restored")
	}
	if interpreter.ExecutionStack != interpreterExecution || interpreterExecution.Len() != 0 {
		t.Fatal("interpreter execution stack identity or cleanup changed")
	}
	if !reflect.DeepEqual(originalDictionaries.values, entrySnapshot) {
		t.Fatalf("dictionary entries after deferred integrity failure = %#v, want %#v", originalDictionaries.values, entrySnapshot)
	}
	if context.SystemDictionary != systemDictionary || context.UserDictionary != userDictionary {
		t.Fatal("permanent dictionary metadata changed")
	}
	if current, err := originalDictionaries.Current(); err != nil || current != userDictionary {
		t.Fatalf("Current after rollback = %p, %v; want userdict %p", current, err, userDictionary)
	}
	if found, ok, err := originalDictionaries.Find(object.Object{Kind: object.LiteralNameKind, Value: "increment-515-replace-execution-stack-final"}); err != nil || !ok || found != systemDictionary {
		t.Fatalf("Find system operator after rollback = %p, found=%v err=%v; want systemdict %p", found, ok, err, systemDictionary)
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(515)},
	}}); err != nil {
		t.Fatalf("reuse interpreter after deferred execution-stack integrity failure: %v", err)
	}
	if got, err := originalOperands.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(515) {
		t.Fatalf("reused interpreter result = %#v, %v; want 515", got, err)
	}
	if context.OperandStack != originalOperands || context.DictionaryStack != originalDictionaries || context.ExecutionStack != originalExecution {
		t.Fatal("context stack identities changed during interpreter reuse")
	}
}

// TestExecuteOperatorErrorRollsBackDictionaryMutation verifies that an
// explicit operator error still triggers dictionary-stack rollback when the
// operator has already removed a caller-owned dictionary scope.
func TestExecuteOperatorErrorRollsBackDictionaryMutation(t *testing.T) {
	operatorErr := errors.New("increment 516 operator failure")
	registry := NewOperatorRegistry()
	if err := registry.Register("increment-516-pop-then-fail", func(context *ExecutionContext) error {
		if _, err := context.DictionaryStack.Pop(); err != nil {
			return err
		}
		return operatorErr
	}); err != nil {
		t.Fatal(err)
	}

	context, err := NewExecutionContext(8, 4, 30)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}
	operandStack := context.OperandStack
	dictionaryStack := context.DictionaryStack
	previousExecutionStack := context.ExecutionStack
	interpreterExecutionStack := interpreter.ExecutionStack
	dictionarySnapshot := append([]*object.Dictionary(nil), dictionaryStack.values...)
	systemDictionary, userDictionary := context.SystemDictionary, context.UserDictionary

	err = interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.OperatorKind, Value: "increment-516-pop-then-fail"},
	}})
	if !errors.Is(err, operatorErr) {
		t.Fatalf("Execute error = %v, want wrapped operator error %v", err, operatorErr)
	}
	if !strings.Contains(err.Error(), "operator increment-516-pop-then-fail") {
		t.Fatalf("Execute error = %v, want operator context", err)
	}
	if context.OperandStack != operandStack || context.DictionaryStack != dictionaryStack {
		t.Fatal("original operand/dictionary stack pointers were not preserved")
	}
	if context.ExecutionStack != previousExecutionStack {
		t.Fatal("previous context execution-stack pointer was not restored")
	}
	if interpreter.ExecutionStack != interpreterExecutionStack || interpreterExecutionStack.Len() != 0 {
		t.Fatal("interpreter execution stack was not preserved and cleared")
	}
	if !reflect.DeepEqual(dictionaryStack.values, dictionarySnapshot) {
		t.Fatalf("dictionary entries after explicit operator error = %#v, want %#v", dictionaryStack.values, dictionarySnapshot)
	}
	if context.SystemDictionary != systemDictionary || context.UserDictionary != userDictionary {
		t.Fatal("permanent dictionary metadata changed")
	}
	if current, err := dictionaryStack.Current(); err != nil || current != userDictionary {
		t.Fatalf("Current after rollback = %p, %v; want userdict %p", current, err, userDictionary)
	}
	if found, ok, err := dictionaryStack.Find(object.Object{Kind: object.LiteralNameKind, Value: "increment-516-pop-then-fail"}); err != nil || !ok || found != systemDictionary {
		t.Fatalf("Find system operator after rollback = %p, found=%v err=%v; want systemdict %p", found, ok, err, systemDictionary)
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(516)},
	}}); err != nil {
		t.Fatalf("reuse interpreter after explicit operator error: %v", err)
	}
	if got, err := operandStack.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(516) {
		t.Fatalf("reused interpreter result = %#v, %v; want 516", got, err)
	}
	if context.OperandStack != operandStack || context.DictionaryStack != dictionaryStack || context.ExecutionStack != previousExecutionStack {
		t.Fatal("context stack identities changed during interpreter reuse")
	}
}

// TestExecuteOperatorErrorRestoresReplacedOperandStackAndDictionaryEntries
// verifies explicit operator errors retain precedence while deferred cleanup
// restores replaced stack pointers and rolls back dictionary-stack mutations.
func TestExecuteOperatorErrorRestoresReplacedOperandStackAndDictionaryEntries(t *testing.T) {
	operatorErr := errors.New("increment 517 combined stack mutation")
	registry := NewOperatorRegistry()
	if err := registry.Register("increment-517-mutate-both-stacks-then-fail", func(context *ExecutionContext) error {
		if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(517)}); err != nil {
			return err
		}
		if _, err := context.DictionaryStack.Pop(); err != nil {
			return err
		}
		replacement, err := NewOperandStack(8)
		if err != nil {
			return err
		}
		context.OperandStack = replacement
		return operatorErr
	}); err != nil {
		t.Fatal(err)
	}

	context, err := NewExecutionContext(8, 4, 30)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}
	originalOperands := context.OperandStack
	originalDictionaries := context.DictionaryStack
	previousExecution := context.ExecutionStack
	interpreterExecution := interpreter.ExecutionStack
	entrySnapshot := append([]*object.Dictionary(nil), originalDictionaries.values...)
	systemDictionary, userDictionary := context.SystemDictionary, context.UserDictionary

	err = interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.OperatorKind, Value: "increment-517-mutate-both-stacks-then-fail"},
	}})
	if !errors.Is(err, operatorErr) {
		t.Fatalf("Execute error = %v, want original operator error %v", err, operatorErr)
	}
	if !strings.Contains(err.Error(), "operator increment-517-mutate-both-stacks-then-fail") {
		t.Fatalf("Execute error = %v, want operator context", err)
	}
	if context.OperandStack != originalOperands || context.DictionaryStack != originalDictionaries {
		t.Fatal("original operand/dictionary stack pointers were not restored")
	}
	if context.ExecutionStack != previousExecution {
		t.Fatal("previous context execution-stack pointer was not restored")
	}
	if interpreter.ExecutionStack != interpreterExecution || interpreterExecution.Len() != 0 {
		t.Fatal("interpreter execution stack identity or cleanup changed")
	}
	if !reflect.DeepEqual(originalDictionaries.values, entrySnapshot) {
		t.Fatalf("dictionary entries after operator error = %#v, want %#v", originalDictionaries.values, entrySnapshot)
	}
	if context.SystemDictionary != systemDictionary || context.UserDictionary != userDictionary {
		t.Fatal("permanent dictionary metadata changed")
	}
	if current, err := originalDictionaries.Current(); err != nil || current != userDictionary {
		t.Fatalf("Current after rollback = %p, %v; want userdict %p", current, err, userDictionary)
	}
	// Operand mutations made on the original stack are not transactional: only
	// stack identity is restored, so the pushed value must remain observable.
	if got, err := originalOperands.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(517) {
		t.Fatalf("original operand stack after failure = %#v, %v; want retained value 517", got, err)
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(518)},
	}}); err != nil {
		t.Fatalf("reuse interpreter after combined stack mutation error: %v", err)
	}
	if got, err := originalOperands.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(518) {
		t.Fatalf("reused interpreter result = %#v, %v; want 518", got, err)
	}
	if context.OperandStack != originalOperands || context.DictionaryStack != originalDictionaries || context.ExecutionStack != previousExecution {
		t.Fatal("context stack identities changed during interpreter reuse")
	}
}

// TestExecuteKeepsEarlierOperatorResultsWhenLaterOperatorFails documents that
// Execute rolls back dictionary-stack structure on failure, but does not
// transactionally rewind successful operand-stack operations from earlier
// operators in the same program.
func TestExecuteKeepsEarlierOperatorResultsWhenLaterOperatorFails(t *testing.T) {
	operatorErr := errors.New("increment 518 deliberate later failure")
	registry, err := NewStandardOperatorRegistryWithError()
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Register("increment-518-fail", func(*ExecutionContext) error {
		return operatorErr
	}); err != nil {
		t.Fatal(err)
	}

	context, err := NewExecutionContext(8, 4, 30)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}
	originalOperands := context.OperandStack
	originalDictionaries := context.DictionaryStack
	previousExecution := context.ExecutionStack
	entrySnapshot := append([]*object.Dictionary(nil), originalDictionaries.values...)

	err = interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(20)},
		{Kind: object.IntegerKind, Value: int64(22)},
		{Kind: object.OperatorKind, Value: "add"},
		{Kind: object.OperatorKind, Value: "increment-518-fail"},
	}})
	if !errors.Is(err, operatorErr) {
		t.Fatalf("Execute error = %v, want deliberate operator error %v", err, operatorErr)
	}
	if context.OperandStack != originalOperands || context.DictionaryStack != originalDictionaries || context.ExecutionStack != previousExecution {
		t.Fatal("context stack identities changed after later operator failure")
	}
	if !reflect.DeepEqual(originalDictionaries.values, entrySnapshot) {
		t.Fatalf("dictionary entries after failure = %#v, want %#v", originalDictionaries.values, entrySnapshot)
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("execution stack after failure = %d, want 0", interpreter.ExecutionStack.Len())
	}
	if originalOperands.Len() != 1 {
		t.Fatalf("operand stack length after failure = %d, want 1 (successful add result)", originalOperands.Len())
	}
	if got, err := originalOperands.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(42) {
		t.Fatalf("operand stack after later failure = %#v, %v; want integer 42", got, err)
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(518)},
	}}); err != nil {
		t.Fatalf("reuse interpreter after later operator failure: %v", err)
	}
	if got, err := originalOperands.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(518) {
		t.Fatalf("reused interpreter result = %#v, %v; want 518", got, err)
	}
}

// TestExecuteDoesNotRollbackDictionaryContentsAfterLaterOperatorFailure
// documents that Execute restores dictionary-stack structure, not mutations
// made to dictionary objects by earlier successful operators.
func TestExecuteDoesNotRollbackDictionaryContentsAfterLaterOperatorFailure(t *testing.T) {
	operatorErr := errors.New("increment 519 deliberate later failure")
	registry, err := NewStandardOperatorRegistryWithError()
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Register("increment-519-fail", func(*ExecutionContext) error {
		return operatorErr
	}); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		initial    *object.Object
		wantBefore *object.Object
		wantAfter  object.Object
	}{
		{
			name:      "new entry remains",
			wantAfter: object.Object{Kind: object.IntegerKind, Value: int64(519)},
		},
		{
			name:       "overwritten value remains",
			initial:    &object.Object{Kind: object.IntegerKind, Value: int64(1)},
			wantBefore: &object.Object{Kind: object.IntegerKind, Value: int64(1)},
			wantAfter:  object.Object{Kind: object.IntegerKind, Value: int64(519)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			context, err := NewExecutionContext(8, 4, 30)
			if err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, registry, 8)
			if err != nil {
				t.Fatal(err)
			}
			key := object.Object{Kind: object.LiteralNameKind, Value: "increment-519-key"}
			if tt.initial != nil {
				if err := context.UserDictionary.Put(key, *tt.initial); err != nil {
					t.Fatal(err)
				}
			}
			beforeEntries := context.UserDictionary.Entries()
			originalDictionaryStack := context.DictionaryStack
			originalStackEntries := append([]*object.Dictionary(nil), originalDictionaryStack.values...)

			err = interpreter.Execute(&object.Program{Objects: []object.Object{
				{Kind: object.LiteralNameKind, Value: "increment-519-key"},
				{Kind: object.IntegerKind, Value: int64(519)},
				{Kind: object.OperatorKind, Value: "def"},
				{Kind: object.OperatorKind, Value: "increment-519-fail"},
			}})
			if !errors.Is(err, operatorErr) {
				t.Fatalf("Execute error = %v, want deliberate operator error %v", err, operatorErr)
			}
			if context.DictionaryStack != originalDictionaryStack || !reflect.DeepEqual(originalDictionaryStack.values, originalStackEntries) {
				t.Fatal("dictionary-stack structure was not restored")
			}
			got, found, err := context.UserDictionary.Get(key)
			if err != nil || !found || !reflect.DeepEqual(got, tt.wantAfter) {
				t.Fatalf("userdict value after failure = %#v found=%v err=%v, want %#v", got, found, err, tt.wantAfter)
			}
			if tt.wantBefore != nil && (len(beforeEntries) != 1 || !reflect.DeepEqual(beforeEntries[0].Value, *tt.wantBefore)) {
				t.Fatalf("test setup before def = %#v, want prior value %#v", beforeEntries, *tt.wantBefore)
			}
			if tt.wantBefore == nil && len(beforeEntries) != 0 {
				t.Fatalf("test setup before def has %d entries, want none", len(beforeEntries))
			}
		})
	}
}

// TestExecuteStoreMutationSurvivesLaterOperatorFailure documents that store
// writes the nearest matching dictionary (or current dictionary when absent)
// and that the dictionary object's contents are not part of Execute rollback.
func TestExecuteStoreMutationSurvivesLaterOperatorFailure(t *testing.T) {
	operatorErr := errors.New("increment 520 deliberate later failure")
	registry, err := NewStandardOperatorRegistryWithError()
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Register("increment-520-fail", func(*ExecutionContext) error {
		return operatorErr
	}); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name          string
		initial       *object.Object
		wantAfter     object.Object
		wantEntrySize int
	}{
		{
			name:          "store creates absent key in current userdict",
			wantAfter:     object.Object{Kind: object.IntegerKind, Value: int64(520)},
			wantEntrySize: 1,
		},
		{
			name:          "store replaces existing key",
			initial:       &object.Object{Kind: object.IntegerKind, Value: int64(5)},
			wantAfter:     object.Object{Kind: object.IntegerKind, Value: int64(520)},
			wantEntrySize: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			context, err := NewExecutionContext(8, 4, 30)
			if err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, registry, 8)
			if err != nil {
				t.Fatal(err)
			}
			key := object.Object{Kind: object.LiteralNameKind, Value: "increment-520-key"}
			if tt.initial != nil {
				if err := context.UserDictionary.Put(key, *tt.initial); err != nil {
					t.Fatal(err)
				}
			}
			originalStack := context.DictionaryStack
			originalEntries := append([]*object.Dictionary(nil), originalStack.values...)

			err = interpreter.Execute(&object.Program{Objects: []object.Object{
				{Kind: object.LiteralNameKind, Value: "increment-520-key"},
				{Kind: object.IntegerKind, Value: int64(520)},
				{Kind: object.OperatorKind, Value: "store"},
				{Kind: object.OperatorKind, Value: "increment-520-fail"},
			}})
			if !errors.Is(err, operatorErr) {
				t.Fatalf("Execute error = %v, want deliberate operator error %v", err, operatorErr)
			}
			if context.DictionaryStack != originalStack || !reflect.DeepEqual(originalStack.values, originalEntries) {
				t.Fatal("dictionary-stack structure was not restored")
			}
			if len(context.UserDictionary.Entries()) != tt.wantEntrySize {
				t.Fatalf("userdict entry count = %d, want %d", len(context.UserDictionary.Entries()), tt.wantEntrySize)
			}
			got, found, err := context.UserDictionary.Get(key)
			if err != nil || !found || !reflect.DeepEqual(got, tt.wantAfter) {
				t.Fatalf("userdict value after failure = %#v found=%v err=%v, want %#v", got, found, err, tt.wantAfter)
			}
		})
	}
}

// TestExecutePutMutationsSurviveLaterOperatorFailure documents that put's
// successful mutation of composite objects is not rolled back by Execute.
func TestExecutePutMutationsSurviveLaterOperatorFailure(t *testing.T) {
	operatorErr := errors.New("increment 521 deliberate later failure")
	registry, err := NewStandardOperatorRegistryWithError()
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Register("increment-521-fail", func(*ExecutionContext) error {
		return operatorErr
	}); err != nil {
		t.Fatal(err)
	}

	t.Run("array element", func(t *testing.T) {
		array := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(1)}})
		context, _ := NewExecutionContext(8, 4, 30)
		interpreter, err := NewInterpreter(context, registry, 8)
		if err != nil {
			t.Fatal(err)
		}
		err = interpreter.Execute(&object.Program{Objects: []object.Object{
			{Kind: object.ArrayKind, Value: array},
			{Kind: object.IntegerKind, Value: int64(0)},
			{Kind: object.IntegerKind, Value: int64(521)},
			{Kind: object.OperatorKind, Value: "put"},
			{Kind: object.OperatorKind, Value: "increment-521-fail"},
		}})
		if !errors.Is(err, operatorErr) {
			t.Fatalf("Execute error = %v, want %v", err, operatorErr)
		}
		got, err := array.Get(0)
		want := object.Object{Kind: object.IntegerKind, Value: int64(521)}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("array[0] = %#v, err=%v; want %#v", got, err, want)
		}
	})

	t.Run("string byte", func(t *testing.T) {
		str := object.StringFromText("a")
		context, _ := NewExecutionContext(8, 4, 30)
		interpreter, err := NewInterpreter(context, registry, 8)
		if err != nil {
			t.Fatal(err)
		}
		err = interpreter.Execute(&object.Program{Objects: []object.Object{
			{Kind: object.StringKind, Value: str},
			{Kind: object.IntegerKind, Value: int64(0)},
			{Kind: object.IntegerKind, Value: int64('z')},
			{Kind: object.OperatorKind, Value: "put"},
			{Kind: object.OperatorKind, Value: "increment-521-fail"},
		}})
		if !errors.Is(err, operatorErr) {
			t.Fatalf("Execute error = %v, want %v", err, operatorErr)
		}
		got, err := str.Get(0)
		if err != nil || got != byte('z') {
			t.Fatalf("string[0] = %q, err=%v; want 'z'", got, err)
		}
	})

	t.Run("dictionary entry", func(t *testing.T) {
		dictionary, err := object.NewDictionary(4)
		if err != nil {
			t.Fatal(err)
		}
		key := object.Object{Kind: object.LiteralNameKind, Value: "increment-521-key"}
		if err := dictionary.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(1)}); err != nil {
			t.Fatal(err)
		}
		context, _ := NewExecutionContext(8, 4, 30)
		interpreter, err := NewInterpreter(context, registry, 8)
		if err != nil {
			t.Fatal(err)
		}
		err = interpreter.Execute(&object.Program{Objects: []object.Object{
			{Kind: object.DictionaryKind, Value: dictionary},
			key,
			{Kind: object.IntegerKind, Value: int64(521)},
			{Kind: object.OperatorKind, Value: "put"},
			{Kind: object.OperatorKind, Value: "increment-521-fail"},
		}})
		if !errors.Is(err, operatorErr) {
			t.Fatalf("Execute error = %v, want %v", err, operatorErr)
		}
		got, found, err := dictionary.Get(key)
		want := object.Object{Kind: object.IntegerKind, Value: int64(521)}
		if err != nil || !found || !reflect.DeepEqual(got, want) {
			t.Fatalf("dictionary value = %#v found=%v err=%v; want %#v", got, found, err, want)
		}
	})
}

// TestExecutePutIntervalOverlappingViewsSurviveLaterOperatorFailure verifies
// putinterval snapshots overlapping source data and that successful writes
// remain visible when a subsequent operator fails.
func TestExecutePutIntervalOverlappingViewsSurviveLaterOperatorFailure(t *testing.T) {
	operatorErr := errors.New("increment 522 deliberate later failure")
	registry, err := NewStandardOperatorRegistryWithError()
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Register("increment-522-fail", func(*ExecutionContext) error { return operatorErr }); err != nil {
		t.Fatal(err)
	}

	t.Run("overlapping array views", func(t *testing.T) {
		base := object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(1)},
			{Kind: object.IntegerKind, Value: int64(2)},
			{Kind: object.IntegerKind, Value: int64(3)},
			{Kind: object.IntegerKind, Value: int64(4)},
		})
		source, err := base.Slice(0, 3)
		if err != nil {
			t.Fatal(err)
		}
		destination, err := base.Slice(1, 4)
		if err != nil {
			t.Fatal(err)
		}
		context, err := NewExecutionContext(8, 4, 30)
		if err != nil {
			t.Fatal(err)
		}
		interpreter, err := NewInterpreter(context, registry, 8)
		if err != nil {
			t.Fatal(err)
		}
		err = interpreter.Execute(&object.Program{Objects: []object.Object{
			{Kind: object.ArrayKind, Value: destination},
			{Kind: object.IntegerKind, Value: int64(0)},
			{Kind: object.ArrayKind, Value: source},
			{Kind: object.OperatorKind, Value: "putinterval"},
			{Kind: object.OperatorKind, Value: "increment-522-fail"},
		}})
		if !errors.Is(err, operatorErr) {
			t.Fatalf("Execute error = %v, want %v", err, operatorErr)
		}
		got, err := base.Values()
		want := []object.Object{
			{Kind: object.IntegerKind, Value: int64(1)},
			{Kind: object.IntegerKind, Value: int64(1)},
			{Kind: object.IntegerKind, Value: int64(2)},
			{Kind: object.IntegerKind, Value: int64(3)},
		}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("base array = %#v, err=%v; want %#v", got, err, want)
		}
	})

	t.Run("overlapping string views", func(t *testing.T) {
		base := object.StringFromText("abcd")
		source, err := base.Slice(0, 3)
		if err != nil {
			t.Fatal(err)
		}
		destination, err := base.Slice(1, 4)
		if err != nil {
			t.Fatal(err)
		}
		context, err := NewExecutionContext(8, 4, 30)
		if err != nil {
			t.Fatal(err)
		}
		interpreter, err := NewInterpreter(context, registry, 8)
		if err != nil {
			t.Fatal(err)
		}
		err = interpreter.Execute(&object.Program{Objects: []object.Object{
			{Kind: object.StringKind, Value: destination},
			{Kind: object.IntegerKind, Value: int64(0)},
			{Kind: object.StringKind, Value: source},
			{Kind: object.OperatorKind, Value: "putinterval"},
			{Kind: object.OperatorKind, Value: "increment-522-fail"},
		}})
		if !errors.Is(err, operatorErr) {
			t.Fatalf("Execute error = %v, want %v", err, operatorErr)
		}
		got, err := base.Text()
		if err != nil || got != "aabc" {
			t.Fatalf("base string = %q, err=%v; want %q", got, err, "aabc")
		}
	})
}

// TestPutReadOnlyDestinationsPreserveOperandsAndContents verifies put rejects
// read-only dictionaries, arrays, and strings without consuming operands or
// mutating either the object or its shared backing storage.
func TestPutReadOnlyDestinationsPreserveOperandsAndContents(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name    string
		prepare func(t *testing.T) ([]object.Object, func(t *testing.T))
	}{
		{
			name: "array",
			prepare: func(t *testing.T) ([]object.Object, func(t *testing.T)) {
				backing := object.ArrayFrom([]object.Object{
					{Kind: object.IntegerKind, Value: int64(11)},
				})
				alias, err := backing.Slice(0, 1)
				if err != nil {
					t.Fatal(err)
				}
				if err := backing.SetAccess(object.ReadOnly); err != nil {
					t.Fatal(err)
				}
				return []object.Object{
						{Kind: object.ArrayKind, Value: backing},
						{Kind: object.IntegerKind, Value: int64(0)},
						{Kind: object.IntegerKind, Value: int64(99)},
					}, func(t *testing.T) {
						got, err := alias.Get(0)
						if err != nil || got.Value != int64(11) {
							t.Fatalf("array backing = %#v, %v; want 11", got, err)
						}
					}
			},
		},
		{
			name: "string",
			prepare: func(t *testing.T) ([]object.Object, func(t *testing.T)) {
				backing := object.StringFromText("a")
				alias, err := backing.Slice(0, 1)
				if err != nil {
					t.Fatal(err)
				}
				if err := backing.SetAccess(object.ReadOnly); err != nil {
					t.Fatal(err)
				}
				return []object.Object{
						{Kind: object.StringKind, Value: backing},
						{Kind: object.IntegerKind, Value: int64(0)},
						{Kind: object.IntegerKind, Value: int64('z')},
					}, func(t *testing.T) {
						got, err := alias.Text()
						if err != nil || got != "a" {
							t.Fatalf("string backing = %q, %v; want a", got, err)
						}
					}
			},
		},
		{
			name: "dictionary",
			prepare: func(t *testing.T) ([]object.Object, func(t *testing.T)) {
				dictionary, err := object.NewDictionary(4)
				if err != nil {
					t.Fatal(err)
				}
				key := object.Object{Kind: object.NameKind, Value: "key"}
				if err := dictionary.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(11)}); err != nil {
					t.Fatal(err)
				}
				if err := dictionary.SetAccess(object.ReadOnly); err != nil {
					t.Fatal(err)
				}
				return []object.Object{
						{Kind: object.DictionaryKind, Value: dictionary},
						key,
						{Kind: object.IntegerKind, Value: int64(99)},
					}, func(t *testing.T) {
						got, ok, err := dictionary.Get(key)
						if err != nil || !ok || got.Value != int64(11) {
							t.Fatalf("dictionary value = %#v, %v, %v; want 11", got, ok, err)
						}
					}
			},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			operands, verify := tc.prepare(t)
			context, err := NewExecutionContext(4, 2, 20)
			if err != nil {
				t.Fatal(err)
			}
			for _, operand := range operands {
				if err := context.OperandStack.Push(operand); err != nil {
					t.Fatal(err)
				}
			}
			if err := registry.Execute("put", context); err == nil {
				t.Fatal("put unexpectedly succeeded on read-only destination")
			}
			if context.OperandStack.Len() != len(operands) {
				t.Fatalf("failed put left %d operands; want %d", context.OperandStack.Len(), len(operands))
			}
			for i, want := range []object.Object{operands[2], operands[1], operands[0]} {
				got, peekErr := context.OperandStack.Peek(i)
				if peekErr != nil || got.Kind != want.Kind || got.Value != want.Value {
					t.Fatalf("operand %d = %#v, %v; want %#v", i, got, peekErr, want)
				}
			}
			verify(t)
		})
	}
}

// TestPutAndGetRestrictedAccessModesPreserveOperands verifies execute-only and
// no-access composites reject ordinary get/put without consuming operands.
func TestPutAndGetRestrictedAccessModesPreserveOperands(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, mode := range []struct {
		name   string
		access object.Access
	}{
		{name: "execute-only", access: object.ExecuteOnly},
		{name: "no-access", access: object.NoAccess},
	} {
		t.Run(mode.name, func(t *testing.T) {
			for _, kind := range []string{"array", "string", "dictionary"} {
				t.Run(kind+" put", func(t *testing.T) {
					var container object.Object
					switch kind {
					case "array":
						a := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(5)}})
						if err := a.SetAccess(mode.access); err != nil {
							t.Fatal(err)
						}
						container = object.Object{Kind: object.ArrayKind, Value: a}
					case "string":
						s := object.StringFromText("a")
						if err := s.SetAccess(mode.access); err != nil {
							t.Fatal(err)
						}
						container = object.Object{Kind: object.StringKind, Value: s}
					case "dictionary":
						d, err := object.NewDictionary(2)
						if err != nil {
							t.Fatal(err)
						}
						if err := d.Put(object.Object{Kind: object.NameKind, Value: "k"}, object.Object{Kind: object.IntegerKind, Value: int64(5)}); err != nil {
							t.Fatal(err)
						}
						if err := d.SetAccess(mode.access); err != nil {
							t.Fatal(err)
						}
						container = object.Object{Kind: object.DictionaryKind, Value: d}
					}
					key := object.Object{Kind: object.IntegerKind, Value: int64(0)}
					if kind == "dictionary" {
						key = object.Object{Kind: object.NameKind, Value: "k"}
					}
					operands := []object.Object{container, key, {Kind: object.IntegerKind, Value: int64(9)}}
					context, err := NewExecutionContext(4, 2, 20)
					if err != nil {
						t.Fatal(err)
					}
					for _, operand := range operands {
						if err := context.OperandStack.Push(operand); err != nil {
							t.Fatal(err)
						}
					}
					if err := registry.Execute("put", context); err == nil {
						t.Fatal("put unexpectedly succeeded")
					}
					assertOperandsPreserved := func() {
						t.Helper()
						if context.OperandStack.Len() != len(operands) {
							t.Fatalf("stack len = %d; want %d", context.OperandStack.Len(), len(operands))
						}
						for i, want := range []object.Object{operands[2], operands[1], operands[0]} {
							got, peekErr := context.OperandStack.Peek(i)
							if peekErr != nil || got.Kind != want.Kind || got.Value != want.Value {
								t.Fatalf("stack[%d] = %#v, %v; want %#v", i, got, peekErr, want)
							}
						}
					}
					assertOperandsPreserved()
				})
				t.Run(kind+" get", func(t *testing.T) {
					var container object.Object
					switch kind {
					case "array":
						a := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(5)}})
						if err := a.SetAccess(mode.access); err != nil {
							t.Fatal(err)
						}
						container = object.Object{Kind: object.ArrayKind, Value: a}
					case "string":
						s := object.StringFromText("a")
						if err := s.SetAccess(mode.access); err != nil {
							t.Fatal(err)
						}
						container = object.Object{Kind: object.StringKind, Value: s}
					case "dictionary":
						d, err := object.NewDictionary(2)
						if err != nil {
							t.Fatal(err)
						}
						if err := d.Put(object.Object{Kind: object.NameKind, Value: "k"}, object.Object{Kind: object.IntegerKind, Value: int64(5)}); err != nil {
							t.Fatal(err)
						}
						if err := d.SetAccess(mode.access); err != nil {
							t.Fatal(err)
						}
						container = object.Object{Kind: object.DictionaryKind, Value: d}
					}
					key := object.Object{Kind: object.IntegerKind, Value: int64(0)}
					if kind == "dictionary" {
						key = object.Object{Kind: object.NameKind, Value: "k"}
					}
					operands := []object.Object{container, key}
					context, err := NewExecutionContext(4, 2, 20)
					if err != nil {
						t.Fatal(err)
					}
					for _, operand := range operands {
						if err := context.OperandStack.Push(operand); err != nil {
							t.Fatal(err)
						}
					}
					if err := registry.Execute("get", context); err == nil {
						t.Fatal("get unexpectedly succeeded")
					}
					if context.OperandStack.Len() != len(operands) {
						t.Fatalf("failed get consumed operands: len=%d want=%d", context.OperandStack.Len(), len(operands))
					}
					for i, want := range []object.Object{operands[1], operands[0]} {
						got, peekErr := context.OperandStack.Peek(i)
						if peekErr != nil || got.Kind != want.Kind || got.Value != want.Value {
							t.Fatalf("stack[%d] = %#v, %v; want %#v", i, got, peekErr, want)
						}
					}
				})
			}
		})
	}
}

// TestReadOnlyCompositesRemainExecutable verifies readonly arrays and strings
// retain execute access while NoAccess composites cannot be executed.
func TestReadOnlyCompositesRemainExecutable(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name       string
		makeObject func(*testing.T, object.Access) object.Object
		want       int64
	}{
		{
			name: "array",
			makeObject: func(t *testing.T, access object.Access) object.Object {
				array := object.ArrayFrom([]object.Object{
					{Kind: object.IntegerKind, Value: int64(2)},
					{Kind: object.IntegerKind, Value: int64(3)},
					{Kind: object.NameKind, Value: "add", Executable: true},
				})
				if err := array.SetAccess(access); err != nil {
					t.Fatal(err)
				}
				return object.Object{Kind: object.ArrayKind, Value: array, Executable: true}
			},
			want: 5,
		},
		{
			name: "string",
			makeObject: func(t *testing.T, access object.Access) object.Object {
				str := object.StringFromText("2 3 add")
				if err := str.SetAccess(access); err != nil {
					t.Fatal(err)
				}
				return object.Object{Kind: object.StringKind, Value: str}
			},
			want: 5,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			context, err := NewExecutionContext(16, 2, 100)
			if err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, registry, 32)
			if err != nil {
				t.Fatal(err)
			}
			source := tc.makeObject(t, object.ReadOnly)
			program := &object.Program{Objects: []object.Object{
				source,
				{Kind: object.NameKind, Value: "exec", Executable: true},
			}}
			if err := interpreter.Execute(program); err != nil {
				t.Fatalf("execute ReadOnly %s: %v", tc.name, err)
			}
			got, err := context.OperandStack.Pop()
			if err != nil || got.Kind != object.IntegerKind || got.Value != tc.want {
				t.Fatalf("ReadOnly %s result = %#v, %v; want %d", tc.name, got, err, tc.want)
			}
		})
		t.Run(tc.name+"/noaccess rejected", func(t *testing.T) {
			context, err := NewExecutionContext(16, 2, 100)
			if err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, registry, 32)
			if err != nil {
				t.Fatal(err)
			}
			source := tc.makeObject(t, object.NoAccess)
			program := &object.Program{Objects: []object.Object{
				source,
				{Kind: object.NameKind, Value: "exec", Executable: true},
			}}
			if err := interpreter.Execute(program); err == nil {
				t.Fatal("NoAccess composite unexpectedly executed")
			}
		})
	}
}

// TestAccessOperatorsApplyMonotonicTransitionsToAliasedComposites verifies
// VM-level access operators across arrays, strings, and dictionaries. All
// aliases must observe the same backing permission state, and rejected
// permission escalation must leave the operand stack untouched.
func TestAccessOperatorsApplyMonotonicTransitionsToAliasedComposites(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	key := object.Object{Kind: object.LiteralNameKind, Value: "access-key"}
	value := object.Object{Kind: object.IntegerKind, Value: int64(17)}

	tests := []struct {
		name       string
		makeObject func(*testing.T) (object.Object, func() object.Access, func() error, func() error)
	}{
		{
			name: "array",
			makeObject: func(t *testing.T) (object.Object, func() object.Access, func() error, func() error) {
				array := object.ArrayFrom([]object.Object{value})
				return object.Object{Kind: object.ArrayKind, Value: array},
					array.Access,
					func() error { _, err := array.Get(0); return err },
					func() error { return array.Put(0, value) }
			},
		},
		{
			name: "string",
			makeObject: func(t *testing.T) (object.Object, func() object.Access, func() error, func() error) {
				str := object.StringFromText("x")
				return object.Object{Kind: object.StringKind, Value: str},
					str.Access,
					func() error { _, err := str.Get(0); return err },
					func() error { return str.Put(0, 'y') }
			},
		},
		{
			name: "dictionary",
			makeObject: func(t *testing.T) (object.Object, func() object.Access, func() error, func() error) {
				dictionary, err := object.NewDictionary(2)
				if err != nil {
					t.Fatal(err)
				}
				if err := dictionary.Put(key, value); err != nil {
					t.Fatal(err)
				}
				return object.Object{Kind: object.DictionaryKind, Value: dictionary},
					dictionary.Access,
					func() error { _, _, err := dictionary.Get(key); return err },
					func() error { return dictionary.Put(key, value) }
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			first, access, read, write := tc.makeObject(t)
			alias := first
			context, err := NewExecutionContext(8, 2, 40)
			if err != nil {
				t.Fatal(err)
			}

			if err := context.OperandStack.Push(first); err != nil {
				t.Fatal(err)
			}
			if err := registry.Execute("readonly", context); err != nil {
				t.Fatalf("readonly: %v", err)
			}
			if access() != object.ReadOnly {
				t.Fatalf("access after readonly = %v", access())
			}
			if err := read(); err != nil {
				t.Fatalf("readonly object is not readable: %v", err)
			}
			if err := write(); err == nil {
				t.Fatal("readonly object remained writable")
			}

			if err := context.OperandStack.Push(alias); err != nil {
				t.Fatal(err)
			}
			if err := registry.Execute("executeonly", context); err != nil {
				t.Fatalf("executeonly: %v", err)
			}
			if access() != object.ExecuteOnly {
				t.Fatalf("alias did not observe executeonly; access = %v", access())
			}
			if err := read(); err == nil {
				t.Fatal("executeonly object remained readable")
			}
			if err := write(); err == nil {
				t.Fatal("executeonly object remained writable")
			}

			before := append([]object.Object(nil), context.OperandStack.values...)
			if err := registry.Execute("readonly", context); err == nil {
				t.Fatal("executeonly -> readonly permission escalation succeeded")
			}
			if !reflect.DeepEqual(context.OperandStack.values, before) {
				t.Fatal("rejected readonly escalation changed operands")
			}
			if access() != object.ExecuteOnly {
				t.Fatalf("rejected escalation changed access to %v", access())
			}

			if err := registry.Execute("noaccess", context); err != nil {
				t.Fatalf("noaccess: %v", err)
			}
			if access() != object.NoAccess {
				t.Fatalf("access after noaccess = %v", access())
			}
			if err := read(); err == nil {
				t.Fatal("noaccess object remained readable")
			}
			if err := write(); err == nil {
				t.Fatal("noaccess object remained writable")
			}

			before = append([]object.Object(nil), context.OperandStack.values...)
			if err := registry.Execute("readonly", context); err == nil {
				t.Fatal("noaccess -> readonly permission escalation succeeded")
			}
			if !reflect.DeepEqual(context.OperandStack.values, before) {
				t.Fatal("rejected noaccess escalation changed operands")
			}
			if access() != object.NoAccess {
				t.Fatalf("noaccess escalation changed access to %v", access())
			}
		})
	}
}

// TestArrayAndStringBulkOperatorsRespectAccessModes covers access checks for
// aload, astore, and composite copy without splitting related tests into new
// files. Failed operations must preserve operand identity and stack order.
func TestArrayAndStringBulkOperatorsRespectAccessModes(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	value := func(n int64) object.Object {
		return object.Object{Kind: object.IntegerKind, Value: n}
	}

	t.Run("aload", func(t *testing.T) {
		for _, mode := range []object.Access{object.ReadOnly, object.ExecuteOnly, object.NoAccess} {
			t.Run(fmt.Sprintf("access-%d", mode), func(t *testing.T) {
				array := object.ArrayFrom([]object.Object{value(4), value(9)})
				if err := array.SetAccess(mode); err != nil {
					t.Fatal(err)
				}
				arrayObject := object.Object{Kind: object.ArrayKind, Value: array}
				ctx, err := NewExecutionContext(8, 2, 30)
				if err != nil {
					t.Fatal(err)
				}
				sentinel := value(71)
				if err := ctx.OperandStack.Push(sentinel); err != nil {
					t.Fatal(err)
				}
				if err := ctx.OperandStack.Push(arrayObject); err != nil {
					t.Fatal(err)
				}
				before := append([]object.Object(nil), ctx.OperandStack.values...)

				err = registry.Execute("aload", ctx)
				if mode == object.ReadOnly {
					if err != nil {
						t.Fatalf("aload on readonly array: %v", err)
					}
					want := []object.Object{sentinel, value(4), value(9), arrayObject}
					if !reflect.DeepEqual(ctx.OperandStack.values, want) {
						t.Fatalf("aload stack = %#v; want %#v", ctx.OperandStack.values, want)
					}
				} else {
					if err == nil {
						t.Fatalf("aload unexpectedly succeeded for access %d", mode)
					}
					if !reflect.DeepEqual(ctx.OperandStack.values, before) {
						t.Fatalf("failed aload changed operands: got %#v, want %#v", ctx.OperandStack.values, before)
					}
				}
			})
		}
	})

	t.Run("astore", func(t *testing.T) {
		for _, mode := range []object.Access{object.ReadOnly, object.ExecuteOnly, object.NoAccess} {
			t.Run(fmt.Sprintf("access-%d", mode), func(t *testing.T) {
				array := object.ArrayFrom([]object.Object{value(1), value(2)})
				beforeValues := []object.Object{value(1), value(2)}
				if err := array.SetAccess(mode); err != nil {
					t.Fatal(err)
				}
				arrayObject := object.Object{Kind: object.ArrayKind, Value: array}
				ctx, err := NewExecutionContext(8, 2, 30)
				if err != nil {
					t.Fatal(err)
				}
				operands := []object.Object{value(8), value(9), arrayObject}
				for _, operand := range operands {
					if err := ctx.OperandStack.Push(operand); err != nil {
						t.Fatal(err)
					}
				}
				beforeOperands := append([]object.Object(nil), ctx.OperandStack.values...)

				if err := registry.Execute("astore", ctx); err == nil {
					t.Fatalf("astore unexpectedly succeeded for access %d", mode)
				}
				if !reflect.DeepEqual(ctx.OperandStack.values, beforeOperands) {
					t.Fatalf("failed astore changed operands: got %#v, want %#v", ctx.OperandStack.values, beforeOperands)
				}
				if mode == object.ReadOnly {
					got, err := array.Values()
					if err != nil {
						t.Fatal(err)
					}
					if !reflect.DeepEqual(got, beforeValues) {
						t.Fatalf("failed astore mutated readonly array: got %#v, want %#v", got, beforeValues)
					}
				}
				if array.Access() != mode {
					t.Fatalf("astore changed access mode to %d; want %d", array.Access(), mode)
				}
			})
		}
	})

	for _, kind := range []string{"array", "string"} {
		kind := kind
		makeComposite := func(text string) (object.Object, func() (string, error), func(object.Access) error, func() object.Access) {
			if kind == "array" {
				initial := []object.Object{value(3), value(4), value(5)}
				array := object.ArrayFrom(initial)
				return object.Object{Kind: object.ArrayKind, Value: array},
					func() (string, error) {
						values, err := array.Values()
						if err != nil {
							return "", err
						}
						return fmt.Sprint(values), nil
					},
					array.SetAccess,
					array.Access
			}
			str := object.StringFromText(text)
			return object.Object{Kind: object.StringKind, Value: str},
				func() (string, error) { return str.Text() },
				str.SetAccess,
				str.Access
		}

		t.Run(kind+" copy source permissions", func(t *testing.T) {
			for _, mode := range []object.Access{object.ReadOnly, object.ExecuteOnly, object.NoAccess} {
				t.Run(fmt.Sprintf("access-%d", mode), func(t *testing.T) {
					source, sourceSnapshot, setSourceAccess, _ := makeComposite("src")
					destination, snapshot, _, _ := makeComposite("dst")
					wantSource, err := sourceSnapshot()
					if err != nil {
						t.Fatal(err)
					}
					if err := setSourceAccess(mode); err != nil {
						t.Fatal(err)
					}
					ctx, err := NewExecutionContext(8, 2, 30)
					if err != nil {
						t.Fatal(err)
					}
					if err := ctx.OperandStack.Push(source); err != nil {
						t.Fatal(err)
					}
					if err := ctx.OperandStack.Push(destination); err != nil {
						t.Fatal(err)
					}
					before := append([]object.Object(nil), ctx.OperandStack.values...)

					err = registry.Execute("copy", ctx)
					if mode == object.ReadOnly {
						if err != nil {
							t.Fatalf("copy from readonly %s: %v", kind, err)
						}
						if ctx.OperandStack.Len() != 1 {
							t.Fatalf("successful copy stack depth = %d", ctx.OperandStack.Len())
						}
						got, _ := ctx.OperandStack.Peek(0)
						if got.Value != destination.Value {
							t.Fatal("copy did not return original destination")
						}
						gotDestination, snapErr := snapshot()
						if snapErr != nil {
							t.Fatal(snapErr)
						}
						if gotDestination != wantSource {
							t.Fatalf("copy destination = %q; want source snapshot %q", gotDestination, wantSource)
						}
					} else {
						if err == nil {
							t.Fatalf("copy unexpectedly read %s source with access %d", kind, mode)
						}
						if !reflect.DeepEqual(ctx.OperandStack.values, before) {
							t.Fatalf("failed copy changed operands: got %#v, want %#v", ctx.OperandStack.values, before)
						}
						got, snapErr := snapshot()
						if snapErr != nil {
							t.Fatalf("destination snapshot: %v", snapErr)
						}
						if kind == "string" && got != "dst" {
							t.Fatalf("failed copy changed destination string: %q", got)
						}
					}
				})
			}
		})

		t.Run(kind+" copy destination permissions", func(t *testing.T) {
			for _, mode := range []object.Access{object.ReadOnly, object.ExecuteOnly, object.NoAccess} {
				t.Run(fmt.Sprintf("access-%d", mode), func(t *testing.T) {
					source, _, _, _ := makeComposite("src")
					destination, snapshot, setDestinationAccess, getDestinationAccess := makeComposite("dst")
					beforeDestination, err := snapshot()
					if err != nil {
						t.Fatal(err)
					}
					if err := setDestinationAccess(mode); err != nil {
						t.Fatal(err)
					}
					ctx, err := NewExecutionContext(8, 2, 30)
					if err != nil {
						t.Fatal(err)
					}
					if err := ctx.OperandStack.Push(source); err != nil {
						t.Fatal(err)
					}
					if err := ctx.OperandStack.Push(destination); err != nil {
						t.Fatal(err)
					}
					beforeOperands := append([]object.Object(nil), ctx.OperandStack.values...)

					if err := registry.Execute("copy", ctx); err == nil {
						t.Fatalf("copy unexpectedly wrote %s destination with access %d", kind, mode)
					}
					if !reflect.DeepEqual(ctx.OperandStack.values, beforeOperands) {
						t.Fatalf("failed copy changed operands: got %#v, want %#v", ctx.OperandStack.values, beforeOperands)
					}
					if getDestinationAccess() != mode {
						t.Fatalf("copy changed destination access to %d; want %d", getDestinationAccess(), mode)
					}
					if mode == object.ReadOnly {
						afterDestination, err := snapshot()
						if err != nil {
							t.Fatal(err)
						}
						if afterDestination != beforeDestination {
							t.Fatalf("failed copy mutated readonly destination: before %q, after %q", beforeDestination, afterDestination)
						}
					}
				})
			}
		})
	}
}

// TestDictionaryCopyAliasAndExactCapacityMergeBoundaries covers self-copy,
// full-capacity replacement-only merges, and capacity failure after an
// overlapping key has already been considered by the merge algorithm.
// TestCompositeCopyUsesSnapshotForOverlappingArrayAndStringViews verifies
// copy uses a detached source snapshot and applies it through one validated
// range write when source and destination share backing storage.
// TestInspectionStackOperatorsUseValidatedBulkWrites checks execstack and
// dictstack replace their destination range only after validating the complete
// source and leave the operand stack unchanged when validation fails.
// TestExecutePreflightsInitialProgramBatch verifies a program that exceeds
// the execution-stack limit is rejected before any object is scheduled.

// TestPushProcedureScopeCommitsBodyAndMarkerAtomically verifies scope
// scheduling performs one capacity-checked batch and preserves execution order.
// TestExecProcedureExpansionCapacityBoundary verifies exec preserves its
// procedure operand on overflow and schedules source order at exact capacity.
func TestExecProcedureExpansionCapacityBoundary(t *testing.T) {
	procedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(41)},
		{Kind: object.IntegerKind, Value: int64(42)},
	}}

	t.Run("overflow preserves procedure operand", func(t *testing.T) {
		context, err := NewExecutionContext(4, 2, 20)
		if err != nil {
			t.Fatal(err)
		}
		execution, err := NewExecutionStack(1)
		if err != nil {
			t.Fatal(err)
		}
		context.ExecutionStack = execution
		if err := context.OperandStack.Push(procedure); err != nil {
			t.Fatal(err)
		}
		if err := NewStandardOperatorRegistry().Execute("exec", context); !errors.Is(err, ErrStackOverflow) {
			t.Fatalf("exec error = %v, want ErrStackOverflow", err)
		}
		got, err := context.OperandStack.Peek(0)
		if err != nil || got.Kind != procedure.Kind || len(got.Children) != len(procedure.Children) {
			t.Fatalf("procedure operand after failed exec = %#v, %v; want original procedure", got, err)
		}
		if execution.Len() != 0 {
			t.Fatalf("execution stack after failed exec = %d, want 0", execution.Len())
		}
	})

	t.Run("exact capacity preserves source order", func(t *testing.T) {
		context, err := NewExecutionContext(4, 2, 20)
		if err != nil {
			t.Fatal(err)
		}
		execution, err := NewExecutionStack(2)
		if err != nil {
			t.Fatal(err)
		}
		context.ExecutionStack = execution
		if err := context.OperandStack.Push(procedure); err != nil {
			t.Fatal(err)
		}
		if err := NewStandardOperatorRegistry().Execute("exec", context); err != nil {
			t.Fatalf("exec at exact capacity: %v", err)
		}
		if context.OperandStack.Len() != 0 {
			t.Fatalf("successful exec left %d operands", context.OperandStack.Len())
		}
		for _, want := range []int64{41, 42} {
			got, err := execution.Pop()
			if err != nil || got.Kind != object.IntegerKind || got.Value != want {
				t.Fatalf("scheduled object = %#v, %v; want %d", got, err, want)
			}
		}
		if execution.Len() != 0 {
			t.Fatalf("execution stack has %d pending objects", execution.Len())
		}
	})
}
func TestPushProcedureScopeCommitsBodyAndMarkerAtomically(t *testing.T) {
	procedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(31)},
		{Kind: object.IntegerKind, Value: int64(32)},
	}}
	marker := &executionMarker{kind: markerRepeat, procedure: procedure, remaining: 2}

	t.Run("overflow leaves existing work unchanged", func(t *testing.T) {
		stack, err := NewExecutionStack(3)
		if err != nil {
			t.Fatal(err)
		}
		existing := object.Object{Kind: object.IntegerKind, Value: int64(99)}
		if err := stack.Push(existing); err != nil {
			t.Fatal(err)
		}
		before := append([]object.Object(nil), stack.values...)
		if err := stack.pushProcedureScope(marker); !errors.Is(err, ErrStackOverflow) {
			t.Fatalf("pushProcedureScope error = %v, want ErrStackOverflow", err)
		}
		if !reflect.DeepEqual(stack.values, before) {
			t.Fatalf("failed scope scheduling changed stack: before=%#v after=%#v", before, stack.values)
		}
	})

	t.Run("invalid marker is rejected without changing pending work", func(t *testing.T) {
		validProcedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.IntegerKind, Value: int64(51)},
		}}
		cases := []struct {
			name   string
			marker *executionMarker
		}{
			{name: "nil marker", marker: nil},
			{name: "unknown kind", marker: &executionMarker{kind: executionMarkerKind(255), procedure: validProcedure}},
			{name: "zero repeat count", marker: &executionMarker{kind: markerRepeat, procedure: validProcedure, remaining: 0}},
			{name: "negative repeat count", marker: &executionMarker{kind: markerRepeat, procedure: validProcedure, remaining: -1}},
			{name: "non-procedure payload", marker: &executionMarker{kind: markerLoop, procedure: object.Object{Kind: object.IntegerKind, Value: int64(7)}}},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				stack, err := NewExecutionStack(4)
				if err != nil {
					t.Fatal(err)
				}
				sentinel := object.Object{Kind: object.IntegerKind, Value: int64(77)}
				if err := stack.Push(sentinel); err != nil {
					t.Fatal(err)
				}
				before := append([]object.Object(nil), stack.values...)
				if err := stack.pushProcedureScope(tc.marker); err == nil {
					t.Fatal("pushProcedureScope unexpectedly accepted invalid marker")
				}
				if !reflect.DeepEqual(stack.values, before) {
					t.Fatalf("invalid marker changed pending work: before=%#v after=%#v", before, stack.values)
				}
			})
		}
	})

	t.Run("body executes before marker", func(t *testing.T) {
		stack, err := NewExecutionStack(4)
		if err != nil {
			t.Fatal(err)
		}
		if err := stack.pushProcedureScope(marker); err != nil {
			t.Fatal(err)
		}
		for _, want := range []int64{31, 32} {
			got, err := stack.Pop()
			if err != nil || got.Kind != object.IntegerKind || got.Value != want {
				t.Fatalf("scheduled body object = %#v, %v; want %d", got, err, want)
			}
		}

		// The stack owns a snapshot of marker metadata, but the procedure
		// object remains shared so later loop iterations observe its children.
		procedure.Children[0] = object.Object{Kind: object.IntegerKind, Value: int64(3131)}
		marker.kind = markerStopped
		marker.remaining = 99
		marker.procedure = object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.IntegerKind, Value: int64(9999)},
		}}

		got, err := stack.Pop()
		if err != nil || got.Kind != object.InvalidKind {
			t.Fatalf("scope marker = %#v, %v; want marker object", got, err)
		}
		actual, ok := got.Value.(*executionMarker)
		if !ok {
			t.Fatalf("scope marker payload = %#v, want *executionMarker", got.Value)
		}
		if actual == marker {
			t.Fatal("scheduled marker aliases caller-owned marker; want an independent metadata snapshot")
		}
		if actual.kind != markerRepeat || actual.remaining != 2 {
			t.Fatalf("scheduled marker metadata = {kind:%d remaining:%d}, want original repeat snapshot {kind:%d remaining:2}",
				actual.kind, actual.remaining, markerRepeat)
		}
		if actual.procedure.Kind != object.ProcedureKind || len(actual.procedure.Children) != 2 ||
			actual.procedure.Children[0].Value != int64(3131) ||
			actual.procedure.Children[1].Value != int64(32) {
			t.Fatalf("scheduled marker procedure payload = %#v; want shared original procedure children", actual.procedure)
		}
		if stack.Len() != 0 {
			t.Fatalf("stack length = %d, want 0", stack.Len())
		}
	})
}

func TestExecutePreflightsInitialProgramBatch(t *testing.T) {
	context, err := NewExecutionContext(4, 2, 20)
	if err != nil {
		t.Fatal(err)
	}
	registry := NewStandardOperatorRegistry()
	interpreter, err := NewInterpreter(context, registry, 1)
	if err != nil {
		t.Fatal(err)
	}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.IntegerKind, Value: int64(2)},
	}}
	err = interpreter.Execute(program)
	if !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("Execute error = %v, want ErrStackOverflow", err)
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("execution stack retained %d objects after rejected batch", interpreter.ExecutionStack.Len())
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("operand stack changed after rejected initial batch: %#v", context.OperandStack.values)
	}
}

func TestInspectionStackOperatorsUseValidatedBulkWrites(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	t.Run("execstack", func(t *testing.T) {
		context, err := NewExecutionContext(8, 2, 20)
		if err != nil {
			t.Fatal(err)
		}
		execution, err := NewExecutionStack(8)
		if err != nil {
			t.Fatal(err)
		}
		context.ExecutionStack = execution
		pending := object.Object{Kind: object.IntegerKind, Value: int64(41)}
		if err := execution.Push(pending); err != nil {
			t.Fatal(err)
		}
		array := object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(1)},
			{Kind: object.IntegerKind, Value: int64(2)},
		})
		if err := context.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: array}); err != nil {
			t.Fatal(err)
		}
		if err := registry.Execute("execstack", context); err != nil {
			t.Fatal(err)
		}
		got, err := array.Values()
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(got[0], pending) || got[1].Value != int64(2) {
			t.Fatalf("execstack destination = %#v; want pending object followed by untouched tail", got)
		}
		if context.OperandStack.Len() != 1 {
			t.Fatalf("execstack result depth = %d, want 1", context.OperandStack.Len())
		}
	})

	t.Run("dictstack", func(t *testing.T) {
		context, err := NewExecutionContext(8, 2, 20)
		if err != nil {
			t.Fatal(err)
		}
		dictionary, err := object.NewDictionary(1)
		if err != nil {
			t.Fatal(err)
		}
		if err := context.DictionaryStack.Push(dictionary); err != nil {
			t.Fatal(err)
		}
		array := object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(7)},
			{Kind: object.IntegerKind, Value: int64(8)},
		})
		if err := context.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: array}); err != nil {
			t.Fatal(err)
		}
		if err := registry.Execute("dictstack", context); err != nil {
			t.Fatal(err)
		}
		got, err := array.Values()
		if err != nil {
			t.Fatal(err)
		}
		if got[0].Kind != object.DictionaryKind || got[1].Value != int64(8) {
			t.Fatalf("dictstack destination = %#v; want dictionary followed by untouched tail", got)
		}
		if context.OperandStack.Len() != 1 {
			t.Fatalf("dictstack result depth = %d, want 1", context.OperandStack.Len())
		}
	})
}

func TestCompositeCopyUsesSnapshotForOverlappingArrayAndStringViews(t *testing.T) {
	registry := NewStandardOperatorRegistry()

	t.Run("array views", func(t *testing.T) {
		base := object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(1)},
			{Kind: object.IntegerKind, Value: int64(2)},
			{Kind: object.IntegerKind, Value: int64(3)},
			{Kind: object.IntegerKind, Value: int64(4)},
		})
		source, err := base.Slice(0, 3)
		if err != nil {
			t.Fatal(err)
		}
		destination, err := base.Slice(1, 4)
		if err != nil {
			t.Fatal(err)
		}
		context, err := NewExecutionContext(8, 2, 20)
		if err != nil {
			t.Fatal(err)
		}
		if err := context.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: source}); err != nil {
			t.Fatal(err)
		}
		if err := context.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: destination}); err != nil {
			t.Fatal(err)
		}
		if err := registry.Execute("copy", context); err != nil {
			t.Fatal(err)
		}
		got, err := base.Values()
		want := []object.Object{
			{Kind: object.IntegerKind, Value: int64(1)},
			{Kind: object.IntegerKind, Value: int64(1)},
			{Kind: object.IntegerKind, Value: int64(2)},
			{Kind: object.IntegerKind, Value: int64(3)},
		}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("overlapping array copy = %#v, err=%v; want %#v", got, err, want)
		}
		if context.OperandStack.Len() != 1 {
			t.Fatalf("array copy stack depth = %d, want 1", context.OperandStack.Len())
		}
	})

	t.Run("string views", func(t *testing.T) {
		base := object.StringFromText("abcd")
		source, err := base.Slice(0, 3)
		if err != nil {
			t.Fatal(err)
		}
		destination, err := base.Slice(1, 4)
		if err != nil {
			t.Fatal(err)
		}
		context, err := NewExecutionContext(8, 2, 20)
		if err != nil {
			t.Fatal(err)
		}
		if err := context.OperandStack.Push(object.Object{Kind: object.StringKind, Value: source}); err != nil {
			t.Fatal(err)
		}
		if err := context.OperandStack.Push(object.Object{Kind: object.StringKind, Value: destination}); err != nil {
			t.Fatal(err)
		}
		if err := registry.Execute("copy", context); err != nil {
			t.Fatal(err)
		}
		got, err := base.Text()
		if err != nil || got != "aabc" {
			t.Fatalf("overlapping string copy = %q, err=%v; want %q", got, err, "aabc")
		}
		if context.OperandStack.Len() != 1 {
			t.Fatalf("string copy stack depth = %d, want 1", context.OperandStack.Len())
		}
	})
}

func TestDictionaryCopyAliasAndExactCapacityMergeBoundaries(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	key := func(name string) object.Object {
		return object.Object{Kind: object.LiteralNameKind, Value: name}
	}
	value := func(n int64) object.Object {
		return object.Object{Kind: object.IntegerKind, Value: n}
	}
	assertEntry := func(t *testing.T, dictionary *object.Dictionary, k object.Object, want int64) {
		t.Helper()
		got, found, err := dictionary.Get(k)
		if err != nil || !found || got.Kind != object.IntegerKind || got.Value != want {
			t.Fatalf("dictionary[%v] = %#v found=%v err=%v; want %d", k.Value, got, found, err, want)
		}
	}

	t.Run("same dictionary through two aliases", func(t *testing.T) {
		dictionary, err := object.NewDictionary(3)
		if err != nil {
			t.Fatal(err)
		}
		firstKey, secondKey := key("first"), key("second")
		if err := dictionary.Put(firstKey, value(1)); err != nil {
			t.Fatal(err)
		}
		if err := dictionary.Put(secondKey, value(2)); err != nil {
			t.Fatal(err)
		}
		beforeEntries := dictionary.Entries()
		aliasA := object.Object{Kind: object.DictionaryKind, Value: dictionary}
		aliasB := object.Object{Kind: object.DictionaryKind, Value: dictionary}
		ctx, err := NewExecutionContext(4, 2, 30)
		if err != nil {
			t.Fatal(err)
		}
		if err := ctx.OperandStack.Push(aliasA); err != nil {
			t.Fatal(err)
		}
		if err := ctx.OperandStack.Push(aliasB); err != nil {
			t.Fatal(err)
		}

		if err := registry.Execute("copy", ctx); err != nil {
			t.Fatalf("self copy: %v", err)
		}
		if ctx.OperandStack.Len() != 1 {
			t.Fatalf("self copy left %d operands; want one result", ctx.OperandStack.Len())
		}
		result, err := ctx.OperandStack.Pop()
		if err != nil || result.Value != dictionary {
			t.Fatalf("self copy result = %#v err=%v; want same dictionary", result, err)
		}
		if !reflect.DeepEqual(dictionary.Entries(), beforeEntries) {
			t.Fatalf("self copy changed entries/order: before=%#v after=%#v", beforeEntries, dictionary.Entries())
		}
	})

	t.Run("full destination replacement-only merge", func(t *testing.T) {
		source, err := object.NewDictionary(2)
		if err != nil {
			t.Fatal(err)
		}
		destination, err := object.NewDictionary(2)
		if err != nil {
			t.Fatal(err)
		}
		sharedKey, keepKey := key("shared"), key("destination-only")
		if err := source.Put(sharedKey, value(20)); err != nil {
			t.Fatal(err)
		}
		if err := source.Put(keepKey, value(30)); err != nil {
			t.Fatal(err)
		}
		if err := destination.Put(sharedKey, value(10)); err != nil {
			t.Fatal(err)
		}
		if err := destination.Put(keepKey, value(7)); err != nil {
			t.Fatal(err)
		}
		beforeOrder := destination.Entries()
		ctx, err := NewExecutionContext(4, 2, 30)
		if err != nil {
			t.Fatal(err)
		}
		sourceOperand := object.Object{Kind: object.DictionaryKind, Value: source}
		destinationOperand := object.Object{Kind: object.DictionaryKind, Value: destination}
		if err := ctx.OperandStack.Push(sourceOperand); err != nil {
			t.Fatal(err)
		}
		if err := ctx.OperandStack.Push(destinationOperand); err != nil {
			t.Fatal(err)
		}

		if err := registry.Execute("copy", ctx); err != nil {
			t.Fatalf("replacement-only copy at capacity: %v", err)
		}
		if ctx.OperandStack.Len() != 1 {
			t.Fatalf("copy left %d operands; want one result", ctx.OperandStack.Len())
		}
		result, err := ctx.OperandStack.Pop()
		if err != nil || result.Value != destination {
			t.Fatalf("copy result = %#v err=%v; want destination", result, err)
		}
		entries := destination.Entries()
		if len(entries) != 2 || !reflect.DeepEqual([]object.Object{entries[0].Key, entries[1].Key}, []object.Object{beforeOrder[0].Key, beforeOrder[1].Key}) {
			t.Fatalf("replacement-only copy changed insertion order: before=%#v after=%#v", beforeOrder, entries)
		}
		assertEntry(t, destination, sharedKey, 20)
		assertEntry(t, destination, keepKey, 30)
		if destination.Len() != destination.Capacity() {
			t.Fatalf("destination len/capacity = %d/%d; want full capacity", destination.Len(), destination.Capacity())
		}
	})

	t.Run("new key over capacity is atomic", func(t *testing.T) {
		source, err := object.NewDictionary(2)
		if err != nil {
			t.Fatal(err)
		}
		destination, err := object.NewDictionary(2)
		if err != nil {
			t.Fatal(err)
		}
		sharedKey, destinationOnlyKey, sourceOnlyKey := key("shared"), key("destination-only"), key("source-only")
		if err := source.Put(sharedKey, value(99)); err != nil {
			t.Fatal(err)
		}
		if err := source.Put(sourceOnlyKey, value(3)); err != nil {
			t.Fatal(err)
		}
		if err := destination.Put(sharedKey, value(1)); err != nil {
			t.Fatal(err)
		}
		if err := destination.Put(destinationOnlyKey, value(2)); err != nil {
			t.Fatal(err)
		}
		beforeEntries := destination.Entries()
		sourceOperand := object.Object{Kind: object.DictionaryKind, Value: source}
		destinationOperand := object.Object{Kind: object.DictionaryKind, Value: destination}
		ctx, err := NewExecutionContext(4, 2, 30)
		if err != nil {
			t.Fatal(err)
		}
		if err := ctx.OperandStack.Push(sourceOperand); err != nil {
			t.Fatal(err)
		}
		if err := ctx.OperandStack.Push(destinationOperand); err != nil {
			t.Fatal(err)
		}
		beforeOperands := append([]object.Object(nil), ctx.OperandStack.values...)

		if err := registry.Execute("copy", ctx); err == nil {
			t.Fatal("copy unexpectedly succeeded with a new key beyond capacity")
		}
		if !reflect.DeepEqual(ctx.OperandStack.values, beforeOperands) {
			t.Fatalf("failed copy changed operand references/order: before=%#v after=%#v", beforeOperands, ctx.OperandStack.values)
		}
		if !reflect.DeepEqual(destination.Entries(), beforeEntries) {
			t.Fatalf("failed copy partially changed entries/order: before=%#v after=%#v", beforeEntries, destination.Entries())
		}
		assertEntry(t, destination, sharedKey, 1)
		assertEntry(t, destination, destinationOnlyKey, 2)
		if _, found, err := destination.Get(sourceOnlyKey); err != nil || found {
			t.Fatalf("source-only key appeared after failed copy: found=%v err=%v", found, err)
		}
	})
}

// TestDictionaryNestedCompositeValuesPreserveSharedAliases verifies that
// get returns the original mutable composite values, not detached copies.
func TestDictionaryNestedCompositeValuesPreserveSharedAliases(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	key := func(name string) object.Object {
		return object.Object{Kind: object.LiteralNameKind, Value: name}
	}
	integer := func(n int64) object.Object {
		return object.Object{Kind: object.IntegerKind, Value: n}
	}
	ownerA, err := object.NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	ownerB, err := object.NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	array, err := object.NewArray(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := array.Put(0, integer(1)); err != nil {
		t.Fatal(err)
	}
	str := object.StringFromText("abc")
	child, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	if err := child.Put(key("initial"), integer(5)); err != nil {
		t.Fatal(err)
	}

	arrayObject := object.Object{Kind: object.ArrayKind, Value: array}
	stringObject := object.Object{Kind: object.StringKind, Value: str}
	childObject := object.Object{Kind: object.DictionaryKind, Value: child}
	for _, entry := range []struct {
		name  string
		value object.Object
	}{
		{"array", arrayObject}, {"string", stringObject}, {"child", childObject},
	} {
		if err := ownerA.Put(key(entry.name), entry.value); err != nil {
			t.Fatal(err)
		}
		if err := ownerB.Put(key(entry.name), entry.value); err != nil {
			t.Fatal(err)
		}
	}

	ctx, err := NewExecutionContext(8, 2, 50)
	if err != nil {
		t.Fatal(err)
	}
	get := func(dictionary *object.Dictionary, name string) object.Object {
		t.Helper()
		if err := ctx.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: dictionary}); err != nil {
			t.Fatal(err)
		}
		if err := ctx.OperandStack.Push(key(name)); err != nil {
			t.Fatal(err)
		}
		if err := registry.Execute("get", ctx); err != nil {
			t.Fatalf("get %s: %v", name, err)
		}
		got, err := ctx.OperandStack.Pop()
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	put := func(container, index, value object.Object) {
		t.Helper()
		if err := ctx.OperandStack.Push(container); err != nil {
			t.Fatal(err)
		}
		if err := ctx.OperandStack.Push(index); err != nil {
			t.Fatal(err)
		}
		if err := ctx.OperandStack.Push(value); err != nil {
			t.Fatal(err)
		}
		if err := registry.Execute("put", ctx); err != nil {
			t.Fatalf("put nested value: %v", err)
		}
	}

	// Each dictionary returns the same array/string/dictionary payload.
	arrayA, arrayB := get(ownerA, "array"), get(ownerB, "array")
	if arrayA.Value != array || arrayB.Value != arrayA.Value {
		t.Fatalf("array aliases differ: A=%p B=%p want %p", arrayA.Value, arrayB.Value, array)
	}
	stringA, stringB := get(ownerA, "string"), get(ownerB, "string")
	if stringA.Value != str || stringB.Value != stringA.Value {
		t.Fatalf("string aliases differ: A=%p B=%p want %p", stringA.Value, stringB.Value, str)
	}
	childA, childB := get(ownerA, "child"), get(ownerB, "child")
	if childA.Value != child || childB.Value != childA.Value {
		t.Fatalf("nested dictionary aliases differ: A=%p B=%p want %p", childA.Value, childB.Value, child)
	}

	// Mutations through one retrieved alias are visible through the other owner.
	put(arrayA, integer(0), integer(42))
	if got, err := array.Get(0); err != nil || got.Value != int64(42) {
		t.Fatalf("array mutation not shared: %#v err=%v", got, err)
	}
	put(stringA, integer(1), integer(int64('Z')))
	if got, err := str.Text(); err != nil || got != "aZc" {
		t.Fatalf("string mutation not shared: %q err=%v", got, err)
	}
	put(childA, key("nested"), integer(77))
	if got, found, err := child.Get(key("nested")); err != nil || !found || got.Value != int64(77) {
		t.Fatalf("nested dictionary mutation not shared: %#v found=%v err=%v", got, found, err)
	}

	// Undef removes only ownerA's binding. ownerB and its nested object remain.
	if err := ctx.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: ownerA}); err != nil {
		t.Fatal(err)
	}
	if err := ctx.OperandStack.Push(key("array")); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("undef", ctx); err != nil {
		t.Fatalf("undef ownerA array binding: %v", err)
	}
	if _, found, err := ownerA.Get(key("array")); err != nil || found {
		t.Fatalf("ownerA array binding remains: found=%v err=%v", found, err)
	}
	if got := get(ownerB, "array"); got.Value != array {
		t.Fatalf("ownerB array binding lost identity: %#v", got)
	}
	if got, err := array.Get(0); err != nil || got.Value != int64(42) {
		t.Fatalf("array invalidated by undef: %#v err=%v", got, err)
	}
	if got := get(ownerB, "string"); got.Value != str {
		t.Fatalf("ownerB string binding lost identity: %#v", got)
	}
	if got, err := str.Text(); err != nil || got != "aZc" {
		t.Fatalf("string changed after unrelated undef: %q err=%v", got, err)
	}
	if got := get(ownerB, "child"); got.Value != child {
		t.Fatalf("ownerB child binding lost identity: %#v", got)
	}
	if got, found, err := child.Get(key("nested")); err != nil || !found || got.Value != int64(77) {
		t.Fatalf("child dictionary changed after unrelated undef: %#v found=%v err=%v", got, found, err)
	}

	// A failed nested write must preserve operands and the shared object state.
	if err := array.SetAccess(object.ReadOnly); err != nil {
		t.Fatal(err)
	}
	before := []object.Object{arrayB, integer(0), integer(99)}
	for _, operand := range before {
		if err := ctx.OperandStack.Push(operand); err != nil {
			t.Fatal(err)
		}
	}
	beforeStack := append([]object.Object(nil), ctx.OperandStack.values...)
	if err := registry.Execute("put", ctx); err == nil {
		t.Fatal("put unexpectedly modified readonly nested array")
	}
	if !reflect.DeepEqual(ctx.OperandStack.values, beforeStack) {
		t.Fatalf("failed nested put changed operands: before=%#v after=%#v", beforeStack, ctx.OperandStack.values)
	}
	if got, err := array.Get(0); err != nil || got.Value != int64(42) {
		t.Fatalf("failed nested put changed array: %#v err=%v", got, err)
	}

	// A NoAccess nested array rejects reads without consuming either operand.
	if err := array.SetAccess(object.NoAccess); err != nil {
		t.Fatal(err)
	}
	if err := ctx.OperandStack.Push(arrayB); err != nil {
		t.Fatal(err)
	}
	if err := ctx.OperandStack.Push(integer(0)); err != nil {
		t.Fatal(err)
	}
	beforeGet := append([]object.Object(nil), ctx.OperandStack.values...)
	if err := registry.Execute("get", ctx); err == nil {
		t.Fatal("get unexpectedly read a NoAccess nested array")
	}
	if !reflect.DeepEqual(ctx.OperandStack.values, beforeGet) {
		t.Fatalf("failed nested get changed operands: before=%#v after=%#v", beforeGet, ctx.OperandStack.values)
	}

	// A read-only owner rejects undef and retains the original binding.
	if err := ownerB.SetAccess(object.ReadOnly); err != nil {
		t.Fatal(err)
	}
	if err := ctx.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: ownerB}); err != nil {
		t.Fatal(err)
	}
	if err := ctx.OperandStack.Push(key("string")); err != nil {
		t.Fatal(err)
	}
	beforeUndef := append([]object.Object(nil), ctx.OperandStack.values...)
	if err := registry.Execute("undef", ctx); err == nil {
		t.Fatal("undef unexpectedly modified a ReadOnly owner dictionary")
	}
	if !reflect.DeepEqual(ctx.OperandStack.values, beforeUndef) {
		t.Fatalf("failed nested undef changed operands: before=%#v after=%#v", beforeUndef, ctx.OperandStack.values)
	}
	if got, found, err := ownerB.Get(key("string")); err != nil || !found || got.Value != str {
		t.Fatalf("failed undef changed shared binding: %#v found=%v err=%v", got, found, err)
	}
}

// TestNestedCompositeAccessIsIndependentFromOwnerAccess verifies that access
// restrictions are local to each composite object, but shared by all aliases
// to that same object.
func TestNestedCompositeAccessIsIndependentFromOwnerAccess(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	key := func(name string) object.Object { return object.Object{Kind: object.LiteralNameKind, Value: name} }
	integer := func(n int64) object.Object { return object.Object{Kind: object.IntegerKind, Value: n} }

	owner, err := object.NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	array, err := object.NewArray(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := array.Put(0, integer(1)); err != nil {
		t.Fatal(err)
	}
	str := object.StringFromText("abc")
	child, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	if err := child.Put(key("initial"), integer(5)); err != nil {
		t.Fatal(err)
	}
	for _, entry := range []struct {
		name  string
		value object.Object
	}{
		{"array", object.Object{Kind: object.ArrayKind, Value: array}},
		{"string", object.Object{Kind: object.StringKind, Value: str}},
		{"child", object.Object{Kind: object.DictionaryKind, Value: child}},
	} {
		if err := owner.Put(key(entry.name), entry.value); err != nil {
			t.Fatal(err)
		}
	}
	ctx, err := NewExecutionContext(16, 2, 50)
	if err != nil {
		t.Fatal(err)
	}
	get := func(dictionary *object.Dictionary, name string) object.Object {
		t.Helper()
		if err := ctx.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: dictionary}); err != nil {
			t.Fatal(err)
		}
		if err := ctx.OperandStack.Push(key(name)); err != nil {
			t.Fatal(err)
		}
		if err := registry.Execute("get", ctx); err != nil {
			t.Fatalf("get %s: %v", name, err)
		}
		got, err := ctx.OperandStack.Pop()
		if err != nil {
			t.Fatal(err)
		}
		return got
	}
	put := func(container, index, value object.Object) error {
		t.Helper()
		if err := ctx.OperandStack.Push(container); err != nil {
			t.Fatal(err)
		}
		if err := ctx.OperandStack.Push(index); err != nil {
			t.Fatal(err)
		}
		if err := ctx.OperandStack.Push(value); err != nil {
			t.Fatal(err)
		}
		return registry.Execute("put", ctx)
	}

	arrayA, stringA, childA := get(owner, "array"), get(owner, "string"), get(owner, "child")
	arrayB, stringB, childB := get(owner, "array"), get(owner, "string"), get(owner, "child")
	if arrayA.Value != arrayB.Value || stringA.Value != stringB.Value || childA.Value != childB.Value {
		t.Fatal("get did not preserve shared nested composite identities")
	}

	// readonly applies only to owner, not recursively to its values.
	if err := ctx.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: owner}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("readonly", ctx); err != nil {
		t.Fatalf("readonly owner: %v", err)
	}
	if owner.Access() != object.ReadOnly || array.Access() != object.ReadWrite || str.Access() != object.ReadWrite || child.Access() != object.ReadWrite {
		t.Fatalf("owner readonly cascaded unexpectedly: owner=%v array=%v string=%v child=%v", owner.Access(), array.Access(), str.Access(), child.Access())
	}
	if err := put(arrayA, integer(0), integer(11)); err != nil {
		t.Fatalf("nested array should remain writable: %v", err)
	}
	if err := put(stringA, integer(1), integer(int64('X'))); err != nil {
		t.Fatalf("nested string should remain writable: %v", err)
	}
	if err := ctx.OperandStack.Push(childA); err != nil {
		t.Fatal(err)
	}
	if err := ctx.OperandStack.Push(key("nested")); err != nil {
		t.Fatal(err)
	}
	if err := ctx.OperandStack.Push(integer(12)); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("put", ctx); err != nil {
		t.Fatalf("nested dictionary should remain writable: %v", err)
	}
	if got, err := array.Get(0); err != nil || got.Value != int64(11) {
		t.Fatalf("nested array value = %#v err=%v", got, err)
	}
	if got, err := str.Text(); err != nil || got != "aXc" {
		t.Fatalf("nested string value = %q err=%v", got, err)
	}
	if got, found, err := child.Get(key("nested")); err != nil || !found || got.Value != int64(12) {
		t.Fatalf("nested dictionary value = %#v found=%v err=%v", got, found, err)
	}

	// noaccess on owner blocks future lookup but does not revoke existing aliases.
	if err := ctx.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: owner}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("noaccess", ctx); err != nil {
		t.Fatalf("noaccess owner: %v", err)
	}
	if owner.Access() != object.NoAccess || array.Access() != object.ReadWrite || str.Access() != object.ReadWrite || child.Access() != object.ReadWrite {
		t.Fatalf("owner noaccess cascaded unexpectedly: owner=%v array=%v string=%v child=%v", owner.Access(), array.Access(), str.Access(), child.Access())
	}
	if err := ctx.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: owner}); err != nil {
		t.Fatal(err)
	}
	if err := ctx.OperandStack.Push(key("array")); err != nil {
		t.Fatal(err)
	}
	beforeGet := append([]object.Object(nil), ctx.OperandStack.values...)
	if err := registry.Execute("get", ctx); err == nil {
		t.Fatal("get unexpectedly read NoAccess owner")
	}
	if !reflect.DeepEqual(ctx.OperandStack.values, beforeGet) {
		t.Fatalf("failed owner get changed operands: before=%#v after=%#v", beforeGet, ctx.OperandStack.values)
	}
	if err := put(arrayB, integer(0), integer(21)); err != nil {
		t.Fatalf("held nested alias should remain writable after owner noaccess: %v", err)
	}
	if got, err := array.Get(0); err != nil || got.Value != int64(21) {
		t.Fatalf("held alias mutation not visible: %#v err=%v", got, err)
	}

	// Restricting the child itself through one alias affects all aliases.
	if err := ctx.OperandStack.Push(arrayA); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("readonly", ctx); err != nil {
		t.Fatalf("readonly nested array: %v", err)
	}
	if array.Access() != object.ReadOnly {
		t.Fatalf("nested array access = %v; want ReadOnly", array.Access())
	}
	beforePut := []object.Object{arrayB, integer(0), integer(99)}
	for _, operand := range beforePut {
		if err := ctx.OperandStack.Push(operand); err != nil {
			t.Fatal(err)
		}
	}
	beforeStack := append([]object.Object(nil), ctx.OperandStack.values...)
	if err := registry.Execute("put", ctx); err == nil {
		t.Fatal("put through second alias unexpectedly modified ReadOnly nested array")
	}
	if !reflect.DeepEqual(ctx.OperandStack.values, beforeStack) {
		t.Fatalf("failed alias put changed operands: before=%#v after=%#v", beforeStack, ctx.OperandStack.values)
	}
	ctx.OperandStack.Clear()
	if got, err := array.Get(0); err != nil || got.Value != int64(21) {
		t.Fatalf("failed alias put changed nested array: %#v err=%v", got, err)
	}

	// A separately restricted child dictionary also blocks writes through its other alias.
	if err := ctx.OperandStack.Push(childA); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("readonly", ctx); err != nil {
		t.Fatalf("readonly nested dictionary: %v", err)
	}
	if err := ctx.OperandStack.Push(childB); err != nil {
		t.Fatal(err)
	}
	if err := ctx.OperandStack.Push(key("nested")); err != nil {
		t.Fatal(err)
	}
	if err := ctx.OperandStack.Push(integer(100)); err != nil {
		t.Fatal(err)
	}
	beforeChildPut := append([]object.Object(nil), ctx.OperandStack.values...)
	if err := registry.Execute("put", ctx); err == nil {
		t.Fatal("put through second child alias unexpectedly succeeded")
	}
	if !reflect.DeepEqual(ctx.OperandStack.values, beforeChildPut) {
		t.Fatalf("failed child alias put changed operands: before=%#v after=%#v", beforeChildPut, ctx.OperandStack.values)
	}
	if got, found, err := child.Get(key("nested")); err != nil || !found || got.Value != int64(12) {
		t.Fatalf("failed child alias put changed nested dictionary: %#v found=%v err=%v", got, found, err)
	}

	if err := ctx.OperandStack.Push(stringA); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("readonly", ctx); err != nil {
		t.Fatalf("readonly nested string: %v", err)
	}
	if err := ctx.OperandStack.Push(stringB); err != nil {
		t.Fatal(err)
	}
	if err := ctx.OperandStack.Push(integer(0)); err != nil {
		t.Fatal(err)
	}
	if err := ctx.OperandStack.Push(integer(int64('Q'))); err != nil {
		t.Fatal(err)
	}
	beforeStringPut := append([]object.Object(nil), ctx.OperandStack.values...)
	if err := registry.Execute("put", ctx); err == nil {
		t.Fatal("put through second string alias unexpectedly succeeded")
	}
	if !reflect.DeepEqual(ctx.OperandStack.values, beforeStringPut) {
		t.Fatalf("failed string alias put changed operands: before=%#v after=%#v", beforeStringPut, ctx.OperandStack.values)
	}
	if got, err := str.Text(); err != nil || got != "aXc" {
		t.Fatalf("failed string alias put changed nested string: %q err=%v", got, err)
	}
}

// TestExecuteOnlyCompositesExecuteWithoutAllowingContentReads verifies the
// separate read and execute permissions for pointer-backed arrays and strings.
func TestExecuteOnlyCompositesExecuteWithoutAllowingContentReads(t *testing.T) {
	integer := func(n int64) object.Object { return object.Object{Kind: object.IntegerKind, Value: n} }
	newInterpreter := func(t *testing.T) *Interpreter {
		t.Helper()
		context, err := NewExecutionContext(16, 8, 100)
		if err != nil {
			t.Fatal(err)
		}
		interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 100)
		if err != nil {
			t.Fatal(err)
		}
		return interpreter
	}

	t.Run("execute-only array", func(t *testing.T) {
		array, err := object.NewArray(1)
		if err != nil {
			t.Fatal(err)
		}
		if err := array.Put(0, integer(42)); err != nil {
			t.Fatal(err)
		}
		if err := array.SetAccess(object.ExecuteOnly); err != nil {
			t.Fatal(err)
		}
		if _, err := array.Values(); err == nil {
			t.Fatal("Values unexpectedly read ExecuteOnly array")
		}
		values, err := array.ExecutableValues()
		if err != nil || len(values) != 1 || values[0].Value != int64(42) {
			t.Fatalf("ExecutableValues = %#v, err=%v", values, err)
		}
		interpreter := newInterpreter(t)
		program := &object.Program{Objects: []object.Object{{Kind: object.ArrayKind, Value: array, Executable: true}}}
		if err := interpreter.Execute(program); err != nil {
			t.Fatalf("execute ExecuteOnly array: %v", err)
		}
		got, err := interpreter.Context.OperandStack.Pop()
		if err != nil || got.Kind != object.IntegerKind || got.Value != int64(42) {
			t.Fatalf("executed array result = %#v, err=%v", got, err)
		}
	})

	t.Run("noaccess array", func(t *testing.T) {
		array, err := object.NewArray(1)
		if err != nil {
			t.Fatal(err)
		}
		if err := array.Put(0, integer(42)); err != nil {
			t.Fatal(err)
		}
		if err := array.SetAccess(object.NoAccess); err != nil {
			t.Fatal(err)
		}
		if _, err := array.ExecutableValues(); err == nil {
			t.Fatal("ExecutableValues unexpectedly read NoAccess array")
		}
		interpreter := newInterpreter(t)
		program := &object.Program{Objects: []object.Object{{Kind: object.ArrayKind, Value: array, Executable: true}}}
		if err := interpreter.Execute(program); err == nil {
			t.Fatal("interpreter unexpectedly executed NoAccess array")
		}
		if interpreter.Context.OperandStack.Len() != 1 {
			t.Fatalf("failed array execution left %d operands, want the rejected array retained", interpreter.Context.OperandStack.Len())
		}
		if got, err := interpreter.Context.OperandStack.Peek(0); err != nil || got.Kind != object.ArrayKind || got.Value != array {
			t.Fatalf("failed array execution retained %#v, %v; want original array", got, err)
		}
	})

	t.Run("execute-only string", func(t *testing.T) {
		str := object.StringFromText("42")
		if err := str.SetAccess(object.ExecuteOnly); err != nil {
			t.Fatal(err)
		}
		if _, err := str.Bytes(); err == nil {
			t.Fatal("Bytes unexpectedly read ExecuteOnly string")
		}
		if _, err := str.Text(); err == nil {
			t.Fatal("Text unexpectedly read ExecuteOnly string")
		}
		if data, err := str.ExecutableBytes(); err != nil || string(data) != "42" {
			t.Fatalf("ExecutableBytes = %q, err=%v", data, err)
		}
		interpreter := newInterpreter(t)
		program := &object.Program{Objects: []object.Object{
			{Kind: object.StringKind, Value: str},
			{Kind: object.OperatorKind, Value: "exec"},
		}}
		if err := interpreter.Execute(program); err != nil {
			t.Fatalf("exec ExecuteOnly string: %v", err)
		}
		got, err := interpreter.Context.OperandStack.Pop()
		if err != nil || got.Kind != object.IntegerKind || got.Value != int64(42) {
			t.Fatalf("executed string result = %#v, err=%v", got, err)
		}
	})

	t.Run("noaccess string", func(t *testing.T) {
		str := object.StringFromText("42")
		if err := str.SetAccess(object.NoAccess); err != nil {
			t.Fatal(err)
		}
		if _, err := str.ExecutableBytes(); err == nil {
			t.Fatal("ExecutableBytes unexpectedly read NoAccess string")
		}
		interpreter := newInterpreter(t)
		program := &object.Program{Objects: []object.Object{
			{Kind: object.StringKind, Value: str},
			{Kind: object.OperatorKind, Value: "exec"},
		}}
		if err := interpreter.Execute(program); err == nil {
			t.Fatal("exec unexpectedly executed NoAccess string")
		}
		if interpreter.Context.OperandStack.Len() != 1 {
			t.Fatalf("failed string exec consumed its operand: %#v", interpreter.Context.OperandStack.values)
		}
		got, err := interpreter.Context.OperandStack.Peek(0)
		if err != nil || got.Value != str {
			t.Fatalf("failed string exec changed operand: %#v err=%v", got, err)
		}
	})
}

// TestDictionaryAccessMetadataAndLiveDictionaryStackRestrictions verifies
// metadata queries remain available while dictionary content lookup follows
// the current access mode, including changes made after begin.
func TestDictionaryAccessMetadataAndLiveDictionaryStackRestrictions(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	key := object.Object{Kind: object.LiteralNameKind, Value: "live-key"}
	value := object.Object{Kind: object.IntegerKind, Value: int64(73)}
	dictionary, err := object.NewDictionary(4)
	if err != nil {
		t.Fatal(err)
	}
	if err := dictionary.Put(key, value); err != nil {
		t.Fatal(err)
	}
	dictObject := object.Object{Kind: object.DictionaryKind, Value: dictionary}
	context, err := NewExecutionContext(8, 4, 40)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.InitializeDictionaries(registry); err != nil {
		t.Fatal(err)
	}

	// maxlength reports capacity metadata, not dictionary contents, so it
	// remains available even when the dictionary is not readable.
	for _, access := range []object.Access{object.ReadOnly, object.ExecuteOnly, object.NoAccess} {
		if access == object.ReadOnly {
			if err := dictionary.SetAccess(access); err != nil {
				t.Fatal(err)
			}
		} else if err := dictionary.SetAccess(access); err != nil {
			t.Fatal(err)
		}
		if err := context.OperandStack.Push(dictObject); err != nil {
			t.Fatal(err)
		}
		if err := registry.Execute("maxlength", context); err != nil {
			t.Fatalf("maxlength at access %d: %v", access, err)
		}
		got, err := context.OperandStack.Pop()
		if err != nil || got.Kind != object.IntegerKind || got.Value != int64(4) {
			t.Fatalf("maxlength at access %d = %#v, err=%v", access, got, err)
		}
	}
	if _, found, err := dictionary.Get(key); err == nil || found {
		t.Fatalf("NoAccess dictionary unexpectedly exposed contents: found=%v err=%v", found, err)
	}

	// A dictionary may be entered while readable. Tightening it afterwards
	// must immediately affect lookups through the existing dictionary stack.
	readable, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	if err := readable.Put(key, value); err != nil {
		t.Fatal(err)
	}
	if err := readable.SetAccess(object.ReadOnly); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: readable}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("begin", context); err != nil {
		t.Fatalf("begin ReadOnly dictionary: %v", err)
	}
	if got, found, err := context.DictionaryStack.Lookup(key); err != nil || !found || got.Value != int64(73) {
		t.Fatalf("lookup in ReadOnly begun dictionary = %#v found=%v err=%v", got, found, err)
	}

	if err := readable.SetAccess(object.ExecuteOnly); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(key); err != nil {
		t.Fatal(err)
	}
	beforeLoad := append([]object.Object(nil), context.OperandStack.values...)
	if err := registry.Execute("load", context); err == nil {
		t.Fatal("load unexpectedly read ExecuteOnly dictionary already on dictionary stack")
	}
	if !reflect.DeepEqual(context.OperandStack.values, beforeLoad) {
		t.Fatalf("failed load changed operands: before=%#v after=%#v", beforeLoad, context.OperandStack.values)
	}

	// known must use the same readability gate for ExecuteOnly and NoAccess,
	// leaving both operands intact on either failure.
	knownDictionary, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	if err := knownDictionary.Put(key, value); err != nil {
		t.Fatal(err)
	}
	for _, access := range []object.Access{object.ExecuteOnly, object.NoAccess} {
		if err := knownDictionary.SetAccess(access); err != nil {
			t.Fatal(err)
		}
		if err := context.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: knownDictionary}); err != nil {
			t.Fatal(err)
		}
		if err := context.OperandStack.Push(key); err != nil {
			t.Fatal(err)
		}
		beforeKnown := append([]object.Object(nil), context.OperandStack.values...)
		if err := registry.Execute("known", context); err == nil {
			t.Fatalf("known unexpectedly inspected dictionary with access %d", access)
		}
		if !reflect.DeepEqual(context.OperandStack.values, beforeKnown) {
			t.Fatalf("failed known at access %d changed operands: before=%#v after=%#v", access, beforeKnown, context.OperandStack.values)
		}
		context.OperandStack.Clear()
	}

	if err := readable.SetAccess(object.NoAccess); err != nil {
		t.Fatal(err)
	}
	if err := context.OperandStack.Push(key); err != nil {
		t.Fatal(err)
	}
	beforeNoAccessLoad := append([]object.Object(nil), context.OperandStack.values...)
	if err := registry.Execute("load", context); err == nil {
		t.Fatal("load unexpectedly read NoAccess dictionary already on dictionary stack")
	}
	if !reflect.DeepEqual(context.OperandStack.values, beforeNoAccessLoad) {
		t.Fatalf("failed NoAccess load changed operands: before=%#v after=%#v", beforeNoAccessLoad, context.OperandStack.values)
	}
	if err := readable.SetAccess(object.ReadOnly); err == nil {
		t.Fatal("dictionary access restriction was unexpectedly reversible")
	}
	if got, err := context.DictionaryStack.Current(); err != nil || got != readable {
		t.Fatalf("current dictionary changed after failed lookups: %p err=%v", got, err)
	}
}

// TestDictionaryStackLookupBarriersAreConsistentAcrossLoadWhereAndStore
// verifies that readable upper scopes may be searched through, but unreadable
// upper scopes cannot be bypassed to reach a lower definition.
func TestDictionaryStackLookupBarriersAreConsistentAcrossLoadWhereAndStore(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	key := object.Object{Kind: object.LiteralNameKind, Value: "scope-barrier"}
	initial := object.Object{Kind: object.IntegerKind, Value: int64(11)}
	replacement := object.Object{Kind: object.IntegerKind, Value: int64(29)}

	newContext := func(t *testing.T, upperAccess object.Access) (*ExecutionContext, *object.Dictionary, *object.Dictionary) {
		t.Helper()
		lower, err := object.NewDictionary(4)
		if err != nil {
			t.Fatal(err)
		}
		if err := lower.Put(key, initial); err != nil {
			t.Fatal(err)
		}
		upper, err := object.NewDictionary(4)
		if err != nil {
			t.Fatal(err)
		}
		if err := upper.SetAccess(upperAccess); err != nil {
			t.Fatal(err)
		}
		context, err := NewExecutionContext(8, 4, 40)
		if err != nil {
			t.Fatal(err)
		}
		if err := context.DictionaryStack.Push(lower); err != nil {
			t.Fatal(err)
		}
		if err := context.DictionaryStack.Push(upper); err != nil {
			t.Fatal(err)
		}
		return context, lower, upper
	}

	t.Run("ReadOnly upper dictionary permits lower-scope lookup", func(t *testing.T) {
		for _, operator := range []string{"load", "where", "store"} {
			t.Run(operator, func(t *testing.T) {
				context, lower, upper := newContext(t, object.ReadOnly)
				if err := context.OperandStack.Push(key); err != nil {
					t.Fatal(err)
				}
				if operator == "store" {
					if err := context.OperandStack.Push(replacement); err != nil {
						t.Fatal(err)
					}
				}
				if err := registry.Execute(operator, context); err != nil {
					t.Fatalf("%s failed through ReadOnly upper dictionary: %v", operator, err)
				}
				switch operator {
				case "load":
					got, err := context.OperandStack.Pop()
					if err != nil || !reflect.DeepEqual(got, initial) {
						t.Fatalf("load result = %#v, %v; want %#v", got, err, initial)
					}
				case "where":
					found, err := context.OperandStack.Pop()
					if err != nil || found.Kind != object.BooleanKind || found.Value != true {
						t.Fatalf("where found = %#v, %v", found, err)
					}
					dict, err := context.OperandStack.Pop()
					if err != nil || dict.Kind != object.DictionaryKind || dict.Value != lower {
						t.Fatalf("where dictionary = %#v, %v; want lower dictionary", dict, err)
					}
				case "store":
					if context.OperandStack.Len() != 0 {
						t.Fatalf("store left %d operands", context.OperandStack.Len())
					}
					got, found, err := lower.Get(key)
					if err != nil || !found || !reflect.DeepEqual(got, replacement) {
						t.Fatalf("lower definition after store = %#v found=%v err=%v", got, found, err)
					}
					if _, found, err := upper.Get(key); err != nil || found {
						t.Fatalf("store created upper shadow definition: found=%v err=%v", found, err)
					}
				}
			})
		}
	})

	for _, access := range []object.Access{object.ExecuteOnly, object.NoAccess} {
		access := access
		t.Run(fmt.Sprintf("unreadable upper access-%d blocks all lookup operators", access), func(t *testing.T) {
			for _, operator := range []string{"load", "where", "store"} {
				t.Run(operator, func(t *testing.T) {
					context, lower, _ := newContext(t, access)
					_ = context.OperandStack.Push(key)
					if operator == "store" {
						_ = context.OperandStack.Push(replacement)
					}
					before := append([]object.Object(nil), context.OperandStack.values...)
					if err := registry.Execute(operator, context); err == nil {
						t.Fatalf("%s bypassed upper dictionary access %d", operator, access)
					}
					if !reflect.DeepEqual(context.OperandStack.values, before) {
						t.Fatalf("%s changed operands on access failure: before=%#v after=%#v", operator, before, context.OperandStack.values)
					}
					got, found, err := lower.Get(key)
					if err != nil || !found || !reflect.DeepEqual(got, initial) {
						t.Fatalf("%s modified lower definition despite upper access barrier: %#v found=%v err=%v", operator, got, found, err)
					}
					if depth := context.DictionaryStack.Len(); depth != 2 {
						t.Fatalf("%s changed dictionary stack depth to %d", operator, depth)
					}
				})
			}
		})
	}
}

// TestDictionaryPutCapacityReplacementAndFailureAreAtomic verifies that a full
// dictionary still accepts replacement of an existing key, but rejects a new
// key without consuming operands or changing insertion order/content.
func TestDictionaryPutCapacityReplacementAndFailureAreAtomic(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	dictionary, err := object.NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	firstKey := object.Object{Kind: object.LiteralNameKind, Value: "first"}
	secondKey := object.Object{Kind: object.LiteralNameKind, Value: "second"}
	newKey := object.Object{Kind: object.LiteralNameKind, Value: "third"}
	firstValue := object.Object{Kind: object.IntegerKind, Value: int64(1)}
	secondValue := object.Object{Kind: object.IntegerKind, Value: int64(2)}
	replacement := object.Object{Kind: object.IntegerKind, Value: int64(10)}
	newValue := object.Object{Kind: object.IntegerKind, Value: int64(3)}
	for _, entry := range []struct{ key, value object.Object }{{firstKey, firstValue}, {secondKey, secondValue}} {
		if err := dictionary.Put(entry.key, entry.value); err != nil {
			t.Fatal(err)
		}
	}
	dictObject := object.Object{Kind: object.DictionaryKind, Value: dictionary}
	context, err := NewExecutionContext(8, 1, 20)
	if err != nil {
		t.Fatal(err)
	}

	pushPut := func(key, value object.Object) {
		t.Helper()
		if err := context.OperandStack.Push(dictObject); err != nil {
			t.Fatal(err)
		}
		if err := context.OperandStack.Push(key); err != nil {
			t.Fatal(err)
		}
		if err := context.OperandStack.Push(value); err != nil {
			t.Fatal(err)
		}
	}

	beforeEntries := dictionary.Entries()
	pushPut(firstKey, replacement)
	if err := registry.Execute("put", context); err != nil {
		t.Fatalf("replacement put in full dictionary failed: %v", err)
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("successful put left %d operands", context.OperandStack.Len())
	}
	afterReplacement := dictionary.Entries()
	if len(afterReplacement) != 2 || !reflect.DeepEqual(afterReplacement[0].Key, firstKey) || !reflect.DeepEqual(afterReplacement[1].Key, secondKey) {
		t.Fatalf("replacement changed dictionary insertion order: %#v", afterReplacement)
	}
	if got, found, err := dictionary.Get(firstKey); err != nil || !found || !reflect.DeepEqual(got, replacement) {
		t.Fatalf("replacement value = %#v found=%v err=%v", got, found, err)
	}
	if !reflect.DeepEqual(beforeEntries[1], afterReplacement[1]) {
		t.Fatalf("replacement changed unrelated entry: before=%#v after=%#v", beforeEntries[1], afterReplacement[1])
	}

	pushPut(newKey, newValue)
	beforeOperands := append([]object.Object(nil), context.OperandStack.values...)
	beforeFailedPut := dictionary.Entries()
	if err := registry.Execute("put", context); err == nil {
		t.Fatal("put inserted a new key into a full dictionary")
	}
	if !reflect.DeepEqual(context.OperandStack.values, beforeOperands) {
		t.Fatalf("failed capacity put changed operands: before=%#v after=%#v", beforeOperands, context.OperandStack.values)
	}
	if !reflect.DeepEqual(dictionary.Entries(), beforeFailedPut) {
		t.Fatalf("failed capacity put changed entries/order: before=%#v after=%#v", beforeFailedPut, dictionary.Entries())
	}

	// A failed insertion must not poison later replacement of an existing key.
	context.OperandStack.Clear()
	finalValue := object.Object{Kind: object.IntegerKind, Value: int64(20)}
	pushPut(secondKey, finalValue)
	if err := registry.Execute("put", context); err != nil {
		t.Fatalf("existing-key replacement after failed insertion failed: %v", err)
	}
	if got, found, err := dictionary.Get(secondKey); err != nil || !found || !reflect.DeepEqual(got, finalValue) {
		t.Fatalf("post-failure replacement = %#v found=%v err=%v", got, found, err)
	}
	if dictionary.Len() != 2 {
		t.Fatalf("dictionary length = %d, want 2", dictionary.Len())
	}
}

// TestExecutePanicPathRestoresContextAndRollsBackDictionaryEntries verifies
// that a callback panic follows the same context-integrity cleanup path as an
// ordinary operator error, while preserving completed operand effects.
func TestExecutePanicPathRestoresContextAndRollsBackDictionaryEntries(t *testing.T) {
	var originalDictionaries *DictionaryStack
	var temporary *object.Dictionary
	registry := NewOperatorRegistry()
	if err := registry.Register("increment-553-mutate-and-panic", func(context *ExecutionContext) error {
		if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(553)}); err != nil {
			return err
		}
		if _, err := originalDictionaries.Pop(); err != nil {
			return err
		}
		if err := originalDictionaries.Push(temporary); err != nil {
			return err
		}
		replacementOperands, err := NewOperandStack(8)
		if err != nil {
			return err
		}
		replacementDictionaries, err := NewDictionaryStack(8)
		if err != nil {
			return err
		}
		replacementExecution, err := NewExecutionStack(8)
		if err != nil {
			return err
		}
		context.OperandStack = replacementOperands
		context.DictionaryStack = replacementDictionaries
		context.ExecutionStack = replacementExecution
		panic("increment 553 callback panic")
	}); err != nil {
		t.Fatal(err)
	}

	context, err := NewExecutionContext(8, 5, 30)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}
	originalOperands := context.OperandStack
	originalDictionaries = context.DictionaryStack
	originalExecution := context.ExecutionStack
	entrySnapshot := append([]*object.Dictionary(nil), originalDictionaries.values...)
	systemDictionary, userDictionary := context.SystemDictionary, context.UserDictionary
	temporary, err = object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}

	err = interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.OperatorKind, Value: "increment-553-mutate-and-panic"},
	}})
	if err == nil || !strings.Contains(err.Error(), `operator "increment-553-mutate-and-panic" panicked: increment 553 callback panic`) {
		t.Fatalf("Execute error = %v, want contextual callback-panic error", err)
	}
	if context.OperandStack != originalOperands || context.DictionaryStack != originalDictionaries {
		t.Fatal("original operand/dictionary stack pointers were not restored")
	}
	if context.ExecutionStack != originalExecution {
		t.Fatal("previous execution-stack pointer was not restored")
	}
	if !reflect.DeepEqual(originalDictionaries.values, entrySnapshot) {
		t.Fatalf("dictionary entries after panic = %#v, want snapshot %#v", originalDictionaries.values, entrySnapshot)
	}
	if context.SystemDictionary != systemDictionary || context.UserDictionary != userDictionary {
		t.Fatal("permanent dictionary metadata changed after callback panic")
	}
	if got, err := originalOperands.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(553) {
		t.Fatalf("completed operand effect after panic = %#v, %v; want integer 553", got, err)
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("interpreter execution stack retained %d objects after panic", interpreter.ExecutionStack.Len())
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(554)},
	}}); err != nil {
		t.Fatalf("reuse interpreter after callback panic: %v", err)
	}
	if got, err := originalOperands.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(554) {
		t.Fatalf("reused interpreter result = %#v, %v; want integer 554", got, err)
	}
	if context.OperandStack != originalOperands || context.DictionaryStack != originalDictionaries || context.ExecutionStack != originalExecution {
		t.Fatal("context stack identities changed during interpreter reuse")
	}
}

// TestExecuteRestoresPermanentDictionaryMetadataAfterOperatorMutation verifies
// that operator callbacks cannot replace the permanent dictionary identities.
func TestExecuteRestoresPermanentDictionaryMetadataAfterOperatorMutation(t *testing.T) {
	var originalDictionaries *DictionaryStack
	var temporary *object.Dictionary
	registry := NewOperatorRegistry()
	if err := registry.Register("increment-554-replace-permanent-dictionaries", func(context *ExecutionContext) error {
		context.SystemDictionary = temporary
		context.UserDictionary = temporary
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	context, err := NewExecutionContext(8, 5, 30)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}
	originalOperands := context.OperandStack
	originalDictionaries = context.DictionaryStack
	originalExecution := context.ExecutionStack
	systemDictionary, userDictionary := context.SystemDictionary, context.UserDictionary
	entrySnapshot := append([]*object.Dictionary(nil), originalDictionaries.values...)
	temporary, err = object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}

	err = interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.OperatorKind, Value: "increment-554-replace-permanent-dictionaries"},
		{Kind: object.IntegerKind, Value: int64(554)},
	}})
	if err == nil || !strings.Contains(err.Error(), "operator modified permanent dictionary stack") {
		t.Fatalf("Execute error = %v, want permanent-dictionary integrity error", err)
	}
	if context.SystemDictionary != systemDictionary || context.UserDictionary != userDictionary {
		t.Fatal("permanent dictionary metadata pointers were not restored")
	}
	if context.OperandStack != originalOperands || context.DictionaryStack != originalDictionaries || context.ExecutionStack != originalExecution {
		t.Fatal("execution context stack identities changed")
	}
	if !reflect.DeepEqual(originalDictionaries.values, entrySnapshot) {
		t.Fatalf("dictionary stack after metadata mutation = %#v, want snapshot %#v", originalDictionaries.values, entrySnapshot)
	}
	if originalOperands.Len() != 0 {
		t.Fatalf("operand stack depth after metadata integrity failure = %d, want 0", originalOperands.Len())
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("execution stack after metadata integrity failure = %d, want 0", interpreter.ExecutionStack.Len())
	}
	if current, err := originalDictionaries.Current(); err != nil || current != userDictionary {
		t.Fatalf("Current after metadata rollback = %p, %v; want userdict %p", current, err, userDictionary)
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(555)},
	}}); err != nil {
		t.Fatalf("reuse interpreter after permanent metadata mutation: %v", err)
	}
	if got, err := originalOperands.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(555) {
		t.Fatalf("reused interpreter result = %#v, %v; want 555", got, err)
	}
	if context.SystemDictionary != systemDictionary || context.UserDictionary != userDictionary {
		t.Fatal("permanent dictionary metadata changed during interpreter reuse")
	}
}

// TestExecuteRejectsOperatorMutationOfExecutionBudgetState verifies that an
// operator callback cannot increase the budget or erase already-accounted work.
func TestExecuteRejectsOperatorMutationOfExecutionBudgetState(t *testing.T) {
	const budget = uint64(12)
	context, err := NewExecutionContext(8, 4, budget)
	if err != nil {
		t.Fatal(err)
	}
	registry := NewOperatorRegistry()
	if err := registry.Register("increment-555-tamper-budget", func(context *ExecutionContext) error {
		context.budget = 1000
		context.steps = 0
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}

	err = interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.OperatorKind, Value: "increment-555-tamper-budget"},
		{Kind: object.IntegerKind, Value: int64(555)},
	}})
	if err == nil || err.Error() != "vm: operator modified execution budget state" {
		t.Fatalf("Execute error = %v, want execution-budget integrity error", err)
	}
	if context.budget != budget {
		t.Fatalf("execution budget after callback = %d, want %d", context.budget, budget)
	}
	if context.steps != 1 {
		t.Fatalf("execution steps after callback = %d, want accounted dispatch step 1", context.steps)
	}
	if context.RemainingBudget() != budget-1 {
		t.Fatalf("remaining budget = %d, want %d", context.RemainingBudget(), budget-1)
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("operand stack depth after budget mutation = %d, want 0", context.OperandStack.Len())
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("execution stack after budget mutation = %d, want 0", interpreter.ExecutionStack.Len())
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(556)},
	}}); err != nil {
		t.Fatalf("reuse interpreter after budget mutation: %v", err)
	}
	if got, err := context.OperandStack.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(556) {
		t.Fatalf("reused interpreter result = %#v, %v; want 556", got, err)
	}
	if context.budget != budget || context.steps != 2 {
		t.Fatalf("budget accounting after reuse = budget %d, steps %d; want %d, 2", context.budget, context.steps, budget)
	}
}

// TestExecuteRestoresInterpreterConfigurationAfterOperatorMutation verifies
// callbacks cannot replace the interpreter context, registry, or execution stack.
func TestExecuteRestoresInterpreterConfigurationAfterOperatorMutation(t *testing.T) {
	var interpreter *Interpreter
	originalRegistry := NewOperatorRegistry()
	replacementRegistry := NewOperatorRegistry()
	if err := originalRegistry.Register("increment-556-replace-interpreter-fields", func(context *ExecutionContext) error {
		replacementContext, err := NewExecutionContext(4, 4, 20)
		if err != nil {
			return err
		}
		replacementStack, err := NewExecutionStack(4)
		if err != nil {
			return err
		}
		interpreter.Context = replacementContext
		interpreter.Operators = replacementRegistry
		interpreter.ExecutionStack = replacementStack
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := replacementRegistry.Register("increment-556-unexpected", func(*ExecutionContext) error {
		t.Fatal("replacement operator registry was unexpectedly used")
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	context, err := NewExecutionContext(8, 4, 20)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err = NewInterpreter(context, originalRegistry, 8)
	if err != nil {
		t.Fatal(err)
	}
	originalExecutionStack := interpreter.ExecutionStack
	originalContextStack := context.ExecutionStack

	err = interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.OperatorKind, Value: "increment-556-replace-interpreter-fields"},
		{Kind: object.IntegerKind, Value: int64(556)},
	}})
	if err == nil || err.Error() != "vm: operator modified interpreter configuration" {
		t.Fatalf("Execute error = %v, want interpreter-configuration integrity error", err)
	}
	if interpreter.Context != context || interpreter.Operators != originalRegistry || interpreter.ExecutionStack != originalExecutionStack {
		t.Fatal("interpreter configuration pointers were not restored")
	}
	if context.ExecutionStack != originalContextStack {
		t.Fatal("execution context's previous execution-stack pointer was not restored")
	}
	if originalExecutionStack.Len() != 0 {
		t.Fatalf("original execution stack retained %d objects", originalExecutionStack.Len())
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("original operand stack depth = %d, want 0", context.OperandStack.Len())
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(557)},
	}}); err != nil {
		t.Fatalf("reuse interpreter after configuration mutation: %v", err)
	}
	if got, err := context.OperandStack.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(557) {
		t.Fatalf("reused interpreter result = %#v, %v; want 557", got, err)
	}
	if interpreter.Context != context || interpreter.Operators != originalRegistry || interpreter.ExecutionStack != originalExecutionStack {
		t.Fatal("interpreter configuration changed during reuse")
	}
}

// TestExecuteRejectsReentryAcrossInterpretersSharingContext verifies that the
// execution lock belongs to the context, not to one Interpreter instance.
func TestExecuteRejectsReentryAcrossInterpretersSharingContext(t *testing.T) {
	for _, reuseSameInterpreter := range []bool{true, false} {
		name := "different interpreter"
		if reuseSameInterpreter {
			name = "same interpreter"
		}
		t.Run(name, func(t *testing.T) {
			context, err := NewExecutionContext(8, 4, 32)
			if err != nil {
				t.Fatal(err)
			}
			registry := NewOperatorRegistry()
			var primary *Interpreter
			var secondary *Interpreter
			var nestedErr error
			if err := registry.Register("increment-557-attempt-reentry", func(*ExecutionContext) error {
				target := secondary
				if reuseSameInterpreter {
					target = primary
				}
				nestedErr = target.Execute(&object.Program{Objects: []object.Object{
					{Kind: object.IntegerKind, Value: int64(999)},
				}})
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			primary, err = NewInterpreter(context, registry, 8)
			if err != nil {
				t.Fatal(err)
			}
			if !reuseSameInterpreter {
				secondary, err = NewInterpreter(context, registry, 8)
				if err != nil {
					t.Fatal(err)
				}
			}

			err = primary.Execute(&object.Program{Objects: []object.Object{
				{Kind: object.OperatorKind, Value: "increment-557-attempt-reentry"},
				{Kind: object.IntegerKind, Value: int64(557)},
			}})
			if err != nil {
				t.Fatalf("outer Execute: %v", err)
			}
			if nestedErr == nil || nestedErr.Error() != "vm: execution already in progress" {
				t.Fatalf("nested Execute error = %v, want execution-in-progress error", nestedErr)
			}
			if context.executionGuard.isActive() {
				t.Fatal("execution-in-progress flag remained set after outer Execute")
			}
			if context.OperandStack.Len() != 1 {
				t.Fatalf("operand stack depth = %d, want 1", context.OperandStack.Len())
			}
			if got, err := context.OperandStack.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(557) {
				t.Fatalf("outer execution result = %#v, %v; want 557", got, err)
			}
			if primary.ExecutionStack.Len() != 0 {
				t.Fatalf("primary execution stack retained %d objects", primary.ExecutionStack.Len())
			}
			if !reuseSameInterpreter && secondary.ExecutionStack.Len() != 0 {
				t.Fatalf("secondary execution stack retained %d objects", secondary.ExecutionStack.Len())
			}

			if err := primary.Execute(&object.Program{Objects: []object.Object{
				{Kind: object.IntegerKind, Value: int64(558)},
			}}); err != nil {
				t.Fatalf("sequential Execute after reentry attempt: %v", err)
			}
			if got, err := context.OperandStack.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(558) {
				t.Fatalf("sequential execution result = %#v, %v; want 558", got, err)
			}
		})
	}
}

func TestExecuteReleasesReentrancyGuardAfterOperatorFailure(t *testing.T) {
	for _, panicCallback := range []bool{false, true} {
		name := "operator error"
		if panicCallback {
			name = "operator panic"
		}
		t.Run(name, func(t *testing.T) {
			registry := NewOperatorRegistry()
			operatorName := "increment-558-fail"
			if err := registry.Register(operatorName, func(*ExecutionContext) error {
				if panicCallback {
					panic("increment 558 panic")
				}
				return errors.New("increment 558 error")
			}); err != nil {
				t.Fatal(err)
			}
			context, err := NewExecutionContext(8, 4, 32)
			if err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, registry, 8)
			if err != nil {
				t.Fatal(err)
			}

			err = interpreter.Execute(&object.Program{Objects: []object.Object{
				{Kind: object.OperatorKind, Value: operatorName},
			}})
			if err == nil {
				t.Fatal("Execute unexpectedly succeeded")
			}
			if panicCallback && !strings.Contains(err.Error(), "increment 558 panic") {
				t.Fatalf("panic error = %v, want callback panic context", err)
			}
			if !panicCallback && !strings.Contains(err.Error(), "increment 558 error") {
				t.Fatalf("operator error = %v, want callback error context", err)
			}
			if context.executionGuard.isActive() {
				t.Fatal("execution-in-progress flag remained set after callback failure")
			}
			if interpreter.ExecutionStack.Len() != 0 {
				t.Fatalf("execution stack retained %d objects after callback failure", interpreter.ExecutionStack.Len())
			}

			if err := interpreter.Execute(&object.Program{Objects: []object.Object{
				{Kind: object.IntegerKind, Value: int64(558)},
			}}); err != nil {
				t.Fatalf("Execute after callback failure: %v", err)
			}
			if context.executionGuard.isActive() {
				t.Fatal("execution-in-progress flag remained set after successful reuse")
			}
			if got, err := context.OperandStack.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(558) {
				t.Fatalf("reused execution result = %#v, %v; want 558", got, err)
			}
		})
	}
}

func TestExecuteRejectsShallowCopiedContextSharingRuntimeStacks(t *testing.T) {
	for _, shareOperandStack := range []bool{true, false} {
		name := "shared dictionary stack"
		if shareOperandStack {
			name = "shared operand stack"
		}
		t.Run(name, func(t *testing.T) {
			context, err := NewExecutionContext(8, 4, 32)
			if err != nil {
				t.Fatal(err)
			}
			registry := NewOperatorRegistry()
			var nestedErr error
			var nested *Interpreter
			if err := registry.Register("increment-559-copy-context-reentry", func(*ExecutionContext) error {
				nestedErr = nested.Execute(&object.Program{Objects: []object.Object{
					{Kind: object.IntegerKind, Value: int64(999)},
				}})
				return nil
			}); err != nil {
				t.Fatal(err)
			}
			primary, err := NewInterpreter(context, registry, 8)
			if err != nil {
				t.Fatal(err)
			}

			copiedContext := *context
			if !shareOperandStack {
				copiedContext.OperandStack, err = NewOperandStack(8)
				if err != nil {
					t.Fatal(err)
				}
			}
			nested, err = NewInterpreter(&copiedContext, registry, 8)
			if err != nil {
				t.Fatal(err)
			}

			err = primary.Execute(&object.Program{Objects: []object.Object{
				{Kind: object.OperatorKind, Value: "increment-559-copy-context-reentry"},
				{Kind: object.IntegerKind, Value: int64(559)},
			}})
			if err != nil {
				t.Fatalf("outer Execute: %v", err)
			}
			if nestedErr == nil || nestedErr.Error() != "vm: execution already in progress" {
				t.Fatalf("nested Execute error = %v, want execution-in-progress error", nestedErr)
			}
			if context.executionGuard.isActive() {
				t.Fatal("shared runtime stack guard remained set")
			}
			if primary.ExecutionStack.Len() != 0 || nested.ExecutionStack.Len() != 0 {
				t.Fatal("execution stack was not cleared after copied-context reentry")
			}
			if context.OperandStack.Len() != 1 {
				t.Fatalf("outer operand stack depth = %d, want 1", context.OperandStack.Len())
			}
			if got, err := context.OperandStack.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(559) {
				t.Fatalf("outer execution result = %#v, %v; want 559", got, err)
			}
			if err := primary.Execute(&object.Program{Objects: []object.Object{
				{Kind: object.IntegerKind, Value: int64(560)},
			}}); err != nil {
				t.Fatalf("primary reuse after copied-context reentry: %v", err)
			}
		})
	}
}

func TestExecuteRejectsReentryAfterBothRuntimeStacksAreReplaced(t *testing.T) {
	registry := NewOperatorRegistry()
	context, err := NewExecutionContext(8, 4, 32)
	if err != nil {
		t.Fatal(err)
	}
	primary, err := NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}
	secondary, err := NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}
	originalOperandStack := context.OperandStack
	originalDictionaryStack := context.DictionaryStack
	var nestedErr error
	if err := registry.Register("increment-560-replace-stacks-and-reenter", func(active *ExecutionContext) error {
		replacementOperands, err := NewOperandStack(8)
		if err != nil {
			return err
		}
		replacementDictionaries, err := NewDictionaryStack(4)
		if err != nil {
			return err
		}
		active.OperandStack = replacementOperands
		active.DictionaryStack = replacementDictionaries
		nestedErr = secondary.Execute(&object.Program{Objects: []object.Object{
			{Kind: object.IntegerKind, Value: int64(999)},
		}})
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	err = primary.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.OperatorKind, Value: "increment-560-replace-stacks-and-reenter"},
	}})
	if err == nil || err.Error() != "vm: operator replaced an execution context stack" {
		t.Fatalf("outer Execute error = %v, want context-stack integrity error", err)
	}
	if nestedErr == nil || nestedErr.Error() != "vm: execution already in progress" {
		t.Fatalf("nested Execute error = %v, want execution-in-progress error", nestedErr)
	}
	if context.OperandStack != originalOperandStack || context.DictionaryStack != originalDictionaryStack {
		t.Fatal("original runtime stack identities were not restored")
	}
	if context.executionGuard.isActive() {
		t.Fatal("execution guard remained active after stack replacement failure")
	}
	if primary.ExecutionStack.Len() != 0 || secondary.ExecutionStack.Len() != 0 {
		t.Fatal("execution stack was not cleared after stack replacement failure")
	}
	if err := secondary.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(560)},
	}}); err != nil {
		t.Fatalf("secondary interpreter could not execute after guard release: %v", err)
	}
	if got, err := context.OperandStack.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(560) {
		t.Fatalf("secondary execution result = %#v, %v; want 560", got, err)
	}
}

func TestExecuteSerializesConcurrentInterpretersSharingContext(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 32)
	if err != nil {
		t.Fatal(err)
	}
	registry := NewOperatorRegistry()
	entered := make(chan struct{})
	release := make(chan struct{})
	var calls int
	var callsMu sync.Mutex
	if err := registry.Register("increment-561-block-first-execution", func(*ExecutionContext) error {
		callsMu.Lock()
		calls++
		callsMu.Unlock()
		close(entered)
		<-release
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	first, err := NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}
	firstDone := make(chan error, 1)
	go func() {
		firstDone <- first.Execute(&object.Program{Objects: []object.Object{
			{Kind: object.OperatorKind, Value: "increment-561-block-first-execution"},
		}})
	}()
	<-entered
	secondErr := second.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(561)},
	}})
	if secondErr == nil || secondErr.Error() != "vm: execution already in progress" {
		close(release)
		t.Fatalf("concurrent Execute error = %v, want execution-in-progress error", secondErr)
	}
	close(release)
	if err := <-firstDone; err != nil {
		t.Fatalf("first Execute: %v", err)
	}
	callsMu.Lock()
	gotCalls := calls
	callsMu.Unlock()
	if gotCalls != 1 {
		t.Fatalf("operator callback count = %d, want 1", gotCalls)
	}
	if context.executionGuard.isActive() {
		t.Fatal("execution guard remained active after concurrent execution")
	}
	if first.ExecutionStack.Len() != 0 || second.ExecutionStack.Len() != 0 {
		t.Fatal("an execution stack was not cleared")
	}
	if err := second.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(562)},
	}}); err != nil {
		t.Fatalf("second interpreter could not execute after release: %v", err)
	}
	if got, err := context.OperandStack.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(562) {
		t.Fatalf("second execution result = %#v, %v; want 562", got, err)
	}
}

// TestExecuteRestoresExecutionGuardIdentityAfterOperatorMutation verifies
// callbacks cannot detach the context from the guard that admitted execution.
func TestExecuteRestoresExecutionGuardIdentityAfterOperatorMutation(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 32)
	if err != nil {
		t.Fatal(err)
	}
	originalGuard := context.executionGuard
	registry := NewOperatorRegistry()
	if err := registry.Register("increment-562-replace-execution-guard", func(active *ExecutionContext) error {
		active.executionGuard = &executionGuard{}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}

	err = interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.OperatorKind, Value: "increment-562-replace-execution-guard"},
	}})
	if err == nil || err.Error() != "vm: operator modified execution context guard" {
		t.Fatalf("Execute error = %v, want execution-guard integrity error", err)
	}
	if context.executionGuard != originalGuard {
		t.Fatal("original shared execution guard was not restored")
	}
	if originalGuard.isActive() {
		t.Fatal("original execution guard remained active after Execute")
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("execution stack retained %d objects", interpreter.ExecutionStack.Len())
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(562)},
	}}); err != nil {
		t.Fatalf("interpreter reuse after guard mutation: %v", err)
	}
	if got, err := context.OperandStack.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(562) {
		t.Fatalf("reused execution result = %#v, %v; want 562", got, err)
	}
}

func TestExecuteGuardMutationCannotBypassAdmissionThroughAnotherInterpreter(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 32)
	if err != nil {
		t.Fatal(err)
	}
	registry := NewOperatorRegistry()
	primary, err := NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}
	secondary, err := NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}
	originalGuard := context.executionGuard
	var nestedErr error
	if err := registry.Register("increment-563-replace-guard-and-reenter", func(active *ExecutionContext) error {
		active.executionGuard = &executionGuard{}
		nestedErr = secondary.Execute(&object.Program{Objects: []object.Object{
			{Kind: object.IntegerKind, Value: int64(999)},
		}})
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	err = primary.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.OperatorKind, Value: "increment-563-replace-guard-and-reenter"},
	}})
	if err == nil || err.Error() != "vm: operator modified execution context guard" {
		t.Fatalf("outer Execute error = %v, want execution-guard integrity error", err)
	}
	if nestedErr == nil || nestedErr.Error() != "vm: execution already in progress" {
		t.Fatalf("nested Execute error = %v, want execution-in-progress error", nestedErr)
	}
	if context.executionGuard != originalGuard {
		t.Fatal("original context execution guard was not restored")
	}
	if primary.executionGuard != originalGuard || secondary.executionGuard != originalGuard {
		t.Fatal("an Interpreter lost the shared execution guard identity")
	}
	if originalGuard.isActive() {
		t.Fatal("original execution guard remained active after outer Execute")
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("nested execution modified operand stack: depth %d", context.OperandStack.Len())
	}
	if primary.ExecutionStack.Len() != 0 || secondary.ExecutionStack.Len() != 0 {
		t.Fatal("execution stack was not cleared after guard mutation")
	}
}

func TestExecuteChecksContextIdentityAfterGuardAdmission(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 32)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewOperatorRegistry(), 8)
	if err != nil {
		t.Fatal(err)
	}
	originalIdentity := context.identity
	context.identity = &executionContextIdentity{}

	err = interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(5639)},
	}})
	if err == nil || err.Error() != "vm: interpreter execution context identity mismatch" {
		t.Fatalf("Execute error = %v, want context-identity mismatch", err)
	}
	if context.executionGuard.isActive() {
		t.Fatal("execution guard remained active after identity mismatch")
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("identity-mismatch Execute changed operand stack: depth %d", context.OperandStack.Len())
	}

	context.identity = originalIdentity
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(5640)},
	}}); err != nil {
		t.Fatalf("Execute after restoring context identity: %v", err)
	}
	if got, err := context.OperandStack.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(5640) {
		t.Fatalf("reused execution result = %#v, %v; want 5640", got, err)
	}
}

func TestExecuteRejectsWholeExecutionContextReplacement(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 32)
	if err != nil {
		t.Fatal(err)
	}
	registry := NewOperatorRegistry()
	primary, err := NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}
	secondary, err := NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}
	replacement, err := NewExecutionContext(8, 4, 32)
	if err != nil {
		t.Fatal(err)
	}
	originalOperandStack := context.OperandStack
	originalDictionaryStack := context.DictionaryStack
	originalExecutionGuard := context.executionGuard
	originalIdentity := context.identity
	var nestedErr error
	if err := registry.Register("increment-564-replace-entire-context", func(active *ExecutionContext) error {
		*active = *replacement
		nestedErr = secondary.Execute(&object.Program{Objects: []object.Object{
			{Kind: object.IntegerKind, Value: int64(999)},
		}})
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	err = primary.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.OperatorKind, Value: "increment-564-replace-entire-context"},
	}})
	if err == nil || err.Error() != "vm: operator replaced execution context identity" {
		t.Fatalf("outer Execute error = %v, want context-identity integrity error", err)
	}
	if nestedErr == nil || nestedErr.Error() != "vm: execution already in progress" {
		t.Fatalf("nested Execute error = %v, want execution-in-progress error", nestedErr)
	}
	if context.OperandStack != originalOperandStack || context.DictionaryStack != originalDictionaryStack {
		t.Fatal("original runtime stack identities were not restored")
	}
	if context.executionGuard != originalExecutionGuard || context.identity != originalIdentity {
		t.Fatal("original context identity or execution guard was not restored")
	}
	if primary.contextIdentity != originalIdentity || secondary.contextIdentity != originalIdentity {
		t.Fatal("an Interpreter lost the pinned context identity")
	}
	if originalExecutionGuard.isActive() {
		t.Fatal("original execution guard remained active after context replacement")
	}
	if primary.ExecutionStack.Len() != 0 || secondary.ExecutionStack.Len() != 0 {
		t.Fatal("execution stack was not cleared after context replacement")
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("replacement context leaked operands: depth %d", context.OperandStack.Len())
	}
	if err := secondary.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(564)},
	}}); err != nil {
		t.Fatalf("secondary interpreter reuse after context restoration: %v", err)
	}
	if got, err := context.OperandStack.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(564) {
		t.Fatalf("reused execution result = %#v, %v; want 564", got, err)
	}
}

func TestExecuteRollsBackDictionaryScopesDuringOperatorPanic(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 32)
	if err != nil {
		t.Fatal(err)
	}
	registry := NewOperatorRegistry()
	interpreter, err := NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}
	originalDictionaries := append([]*object.Dictionary(nil), context.DictionaryStack.values...)
	originalContextExecutionStack := context.ExecutionStack
	temporary, err := object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	panicOnce := true
	if err := registry.Register("increment-565-panic-after-dictionary-push", func(active *ExecutionContext) error {
		if panicOnce {
			panicOnce = false
			if err := active.DictionaryStack.Push(temporary); err != nil {
				return err
			}
			panic("increment-565-operator-panic")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	executeErr := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.OperatorKind, Value: "increment-565-panic-after-dictionary-push"},
	}})
	if executeErr == nil || !strings.Contains(executeErr.Error(), "increment-565-operator-panic") {
		t.Fatalf("Execute error = %v, want recovered operator panic error", executeErr)
	}
	if context.DictionaryStack.Len() != len(originalDictionaries) {
		t.Fatalf("dictionary stack depth after panic = %d, want %d", context.DictionaryStack.Len(), len(originalDictionaries))
	}
	for index, dictionary := range originalDictionaries {
		if context.DictionaryStack.values[index] != dictionary {
			t.Fatalf("dictionary stack entry %d was not restored", index)
		}
	}
	if context.ExecutionStack != originalContextExecutionStack {
		t.Fatal("context execution stack pointer was not restored after panic")
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("execution stack retained %d objects after panic", interpreter.ExecutionStack.Len())
	}
	if context.executionGuard.isActive() {
		t.Fatal("execution guard remained active after panic")
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(565)},
	}}); err != nil {
		t.Fatalf("interpreter reuse after panic: %v", err)
	}
	if got, err := context.OperandStack.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(565) {
		t.Fatalf("reused execution result = %#v, %v; want 565", got, err)
	}
}

func TestExecuteOperatorCannotContinuePastExecutionBudget(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 2)
	if err != nil {
		t.Fatal(err)
	}
	registry := NewOperatorRegistry()
	firstCalls := 0
	secondCalls := 0
	var finalTickErr error
	var overflowTickErr error
	if err := registry.Register("increment-566-consume-remaining-budget", func(active *ExecutionContext) error {
		firstCalls++
		finalTickErr = active.Tick()
		// An extension may accidentally ignore a failed Tick. The VM must
		// still prevent subsequent program objects from executing.
		overflowTickErr = active.Tick()
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Register("increment-566-must-not-run-after-budget", func(*ExecutionContext) error {
		secondCalls++
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}

	err = interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.OperatorKind, Value: "increment-566-consume-remaining-budget"},
		{Kind: object.OperatorKind, Value: "increment-566-must-not-run-after-budget"},
	}})
	if !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("Execute error = %v, want ErrExecutionLimit", err)
	}
	if firstCalls != 1 || secondCalls != 0 {
		t.Fatalf("operator calls = first %d, second %d; want 1, 0", firstCalls, secondCalls)
	}
	if finalTickErr != nil {
		t.Fatalf("operator's final permitted Tick: %v", finalTickErr)
	}
	if !errors.Is(overflowTickErr, ErrExecutionLimit) {
		t.Fatalf("Tick beyond budget = %v, want ErrExecutionLimit", overflowTickErr)
	}
	if context.Steps() != 2 || context.RemainingBudget() != 0 {
		t.Fatalf("budget state = steps %d, remaining %d; want 2, 0", context.Steps(), context.RemainingBudget())
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("execution stack retained %d objects", interpreter.ExecutionStack.Len())
	}
	if context.executionGuard.isActive() {
		t.Fatal("execution guard remained active after budget exhaustion")
	}
}

func TestExecuteBudgetAccumulatesAcrossCalls(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 2)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewOperatorRegistry(), 8)
	if err != nil {
		t.Fatal(err)
	}
	for value := int64(1); value <= 2; value++ {
		if err := interpreter.Execute(&object.Program{Objects: []object.Object{
			{Kind: object.IntegerKind, Value: value},
		}}); err != nil {
			t.Fatalf("Execute %d: %v", value, err)
		}
		if context.Steps() != uint64(value) {
			t.Fatalf("steps after Execute %d = %d, want %d", value, context.Steps(), value)
		}
	}
	err = interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(3)},
	}})
	if !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("third Execute error = %v, want ErrExecutionLimit", err)
	}
	if context.Steps() != 2 || context.RemainingBudget() != 0 {
		t.Fatalf("budget after third Execute = steps %d, remaining %d; want 2, 0", context.Steps(), context.RemainingBudget())
	}
	if context.OperandStack.Len() != 2 {
		t.Fatalf("operand stack length after rejected Execute = %d, want 2", context.OperandStack.Len())
	}
	if interpreter.ExecutionStack.Len() != 0 || context.executionGuard.isActive() {
		t.Fatal("execution state was not cleaned after cumulative budget exhaustion")
	}
}

func TestExecuteRejectsFinalOperatorOperandStackReplacement(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 16)
	if err != nil {
		t.Fatal(err)
	}
	registry := NewOperatorRegistry()
	originalStack := context.OperandStack
	replacementStack, err := NewOperandStack(8)
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Register("increment-567-replace-operand-stack", func(active *ExecutionContext) error {
		active.OperandStack = replacementStack
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}

	err = interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.OperatorKind, Value: "increment-567-replace-operand-stack"},
	}})
	if err == nil || !strings.Contains(err.Error(), "operator replaced an execution context stack") {
		t.Fatalf("Execute error = %v, want execution-context stack integrity error", err)
	}
	if context.OperandStack != originalStack {
		t.Fatal("original operand stack pointer was not restored")
	}
	if interpreter.ExecutionStack.Len() != 0 || context.executionGuard.isActive() {
		t.Fatal("execution state was not cleaned after operand stack replacement")
	}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(567)},
	}}); err != nil {
		t.Fatalf("interpreter reuse after stack replacement: %v", err)
	}
}

func TestShallowExecutionContextCannotBypassSharedExecutionGuard(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 32)
	if err != nil {
		t.Fatal(err)
	}
	shallowCopy := *context
	primary, err := NewInterpreter(context, NewOperatorRegistry(), 8)
	if err != nil {
		t.Fatal(err)
	}
	secondary, err := NewInterpreter(&shallowCopy, NewOperatorRegistry(), 8)
	if err != nil {
		t.Fatal(err)
	}
	var nestedErr error
	if err := primary.Operators.Register("increment-568-attempt-shallow-reentry", func(*ExecutionContext) error {
		nestedErr = secondary.Execute(&object.Program{Objects: []object.Object{
			{Kind: object.IntegerKind, Value: int64(568)},
		}})
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	if err := primary.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.OperatorKind, Value: "increment-568-attempt-shallow-reentry"},
	}}); err != nil {
		t.Fatalf("primary Execute: %v", err)
	}
	if nestedErr == nil || !strings.Contains(nestedErr.Error(), "execution already in progress") {
		t.Fatalf("shallow-copy reentry error = %v, want shared execution guard rejection", nestedErr)
	}
	if context.executionGuard != shallowCopy.executionGuard || context.identity != shallowCopy.identity {
		t.Fatal("shallow context copy did not retain shared guard and identity")
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("nested execution modified shared operand stack: len=%d", context.OperandStack.Len())
	}
	if primary.ExecutionStack.Len() != 0 || secondary.ExecutionStack.Len() != 0 {
		t.Fatal("execution stack was not clean after shallow-copy reentry")
	}
}

func TestDictionaryStackCapacityAndPopBoundaries(t *testing.T) {
	stack, err := NewDictionaryStack(1)
	if err != nil {
		t.Fatal(err)
	}
	dictionary, err := object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := stack.Push(dictionary); err != nil {
		t.Fatalf("first Push: %v", err)
	}
	if err := stack.Push(dictionary); !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("Push beyond limit = %v, want ErrStackOverflow", err)
	}
	if stack.Len() != 1 {
		t.Fatalf("stack length after rejected Push = %d, want 1", stack.Len())
	}
	popped, err := stack.Pop()
	if err != nil || popped != dictionary {
		t.Fatalf("Pop = %p, %v; want %p, nil", popped, err, dictionary)
	}
	if stack.Len() != 0 {
		t.Fatalf("stack length after Pop = %d, want 0", stack.Len())
	}
	if _, err := stack.Pop(); !errors.Is(err, ErrEmptyDictStack) {
		t.Fatalf("Pop empty stack = %v, want ErrEmptyDictStack", err)
	}
	if stack.Len() != 0 {
		t.Fatalf("empty Pop changed stack length to %d", stack.Len())
	}
}

func TestExecuteDictionaryScopeRollbackPreservesDictionaryContents(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 32)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 8)
	if err != nil {
		t.Fatal(err)
	}
	originalDepth := context.DictionaryStack.Len()
	key := object.Object{Kind: object.LiteralNameKind, Value: "increment-568-persistent-definition"}
	value := object.Object{Kind: object.IntegerKind, Value: int64(568)}
	if err := interpreter.Operators.Register("increment-568-define-then-fail", func(active *ExecutionContext) error {
		if err := active.UserDictionary.Put(key, value); err != nil {
			return err
		}
		temporary, err := object.NewDictionary(1)
		if err != nil {
			return err
		}
		if err := active.DictionaryStack.Push(temporary); err != nil {
			return err
		}
		return errors.New("increment-568-intentional-execution-error")
	}); err != nil {
		t.Fatal(err)
	}
	err = interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.OperatorKind, Value: "increment-568-define-then-fail"},
	}})
	if err == nil || !strings.Contains(err.Error(), "increment-568-intentional-execution-error") {
		t.Fatalf("Execute error = %v, want intentional operator error", err)
	}
	if context.DictionaryStack.Len() != originalDepth {
		t.Fatalf("dictionary scope depth after rollback = %d, want %d", context.DictionaryStack.Len(), originalDepth)
	}
	got, found, lookupErr := context.UserDictionary.Get(key)
	if lookupErr != nil || !found || got.Kind != object.IntegerKind || got.Value != int64(568) {
		t.Fatalf("dictionary content after scope rollback = %#v, found %v, err %v", got, found, lookupErr)
	}
}

func TestInitializeDictionariesRejectsInsufficientCapacityAtomically(t *testing.T) {
	context, err := NewExecutionContext(4, 1, 20)
	if err != nil {
		t.Fatal(err)
	}
	registry := NewStandardOperatorRegistry()
	err = context.InitializeDictionaries(registry)
	if err == nil || !strings.Contains(err.Error(), "cannot hold systemdict and userdict") {
		t.Fatalf("InitializeDictionaries error = %v, want insufficient-capacity error", err)
	}
	if context.DictionaryStack.Len() != 0 || context.SystemDictionary != nil || context.UserDictionary != nil {
		t.Fatal("failed initialization left a partial permanent dictionary state")
	}
}

func TestInitializeDictionariesRejectsNonEmptyStackWithoutMutation(t *testing.T) {
	context, err := NewExecutionContext(4, 4, 20)
	if err != nil {
		t.Fatal(err)
	}
	existing, err := object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.DictionaryStack.Push(existing); err != nil {
		t.Fatal(err)
	}
	err = context.InitializeDictionaries(NewStandardOperatorRegistry())
	if err == nil || !strings.Contains(err.Error(), "non-empty dictionary stack") {
		t.Fatalf("InitializeDictionaries error = %v, want non-empty-stack error", err)
	}
	if context.DictionaryStack.Len() != 1 || context.DictionaryStack.values[0] != existing {
		t.Fatal("failed initialization changed caller-provided dictionary stack")
	}
	if context.SystemDictionary != nil || context.UserDictionary != nil {
		t.Fatal("failed initialization assigned permanent dictionary metadata")
	}
}

func TestInitializeDictionariesUsesRegistrySnapshot(t *testing.T) {
	registry := NewOperatorRegistry()
	if err := registry.Register("increment-569-before-init", func(*ExecutionContext) error { return nil }); err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(4, 4, 20)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.InitializeDictionaries(registry); err != nil {
		t.Fatal(err)
	}
	beforeKey := object.Object{Kind: object.LiteralNameKind, Value: "increment-569-before-init"}
	if value, found, err := context.SystemDictionary.Get(beforeKey); err != nil || !found || value.Kind != object.OperatorKind {
		t.Fatalf("pre-initialization operator entry = %#v, found %v, err %v", value, found, err)
	}
	if err := registry.Register("increment-569-after-init", func(*ExecutionContext) error { return nil }); err != nil {
		t.Fatal(err)
	}
	afterKey := object.Object{Kind: object.LiteralNameKind, Value: "increment-569-after-init"}
	if _, found, err := context.SystemDictionary.Get(afterKey); err != nil || found {
		t.Fatalf("post-initialization operator unexpectedly appeared in systemdict: found %v, err %v", found, err)
	}
	if !registry.Has("increment-569-after-init") {
		t.Fatal("registry did not retain operator registered after dictionary initialization")
	}
}

func TestOperatorRegistryConcurrentRegistrationAndLookup(t *testing.T) {
	registry := NewOperatorRegistry()
	const workers = 8
	const registrationsPerWorker = 40
	var wg sync.WaitGroup
	start := make(chan struct{})
	for worker := 0; worker < workers; worker++ {
		worker := worker
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for index := 0; index < registrationsPerWorker; index++ {
				name := fmt.Sprintf("increment-570-%d-%d", worker, index)
				if err := registry.Register(name, func(*ExecutionContext) error { return nil }); err != nil {
					t.Errorf("Register(%q): %v", name, err)
					return
				}
			}
		}()
	}
	for reader := 0; reader < 4; reader++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for index := 0; index < 250; index++ {
				_ = registry.Has(fmt.Sprintf("increment-570-%d", index))
				names := registry.Names()
				if !sort.StringsAreSorted(names) {
					t.Error("Names returned operators in non-deterministic order")
					return
				}
			}
		}()
	}
	close(start)
	wg.Wait()

	want := workers * registrationsPerWorker
	names := registry.Names()
	if len(names) != want {
		t.Fatalf("registered operator count = %d, want %d", len(names), want)
	}
	for worker := 0; worker < workers; worker++ {
		for index := 0; index < registrationsPerWorker; index++ {
			name := fmt.Sprintf("increment-570-%d-%d", worker, index)
			if !registry.Has(name) {
				t.Errorf("registered operator %q is missing", name)
			}
		}
	}
}

func TestOperatorRegistryCallbackCanRegisterOperator(t *testing.T) {
	registry := NewOperatorRegistry()
	if err := registry.Register("increment-570-register-from-callback", func(*ExecutionContext) error {
		return registry.Register("increment-570-registered-by-callback", func(*ExecutionContext) error { return nil })
	}); err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(4, 4, 20)
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("increment-570-register-from-callback", context); err != nil {
		t.Fatalf("Execute callback that registers another operator: %v", err)
	}
	if !registry.Has("increment-570-registered-by-callback") {
		t.Fatal("operator registered from callback is not visible")
	}
}

func TestInterpreterUsesLiveRegistryAfterDictionaryInitialization(t *testing.T) {
	registry := NewOperatorRegistry()
	context, err := NewExecutionContext(8, 4, 64)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, registry, 16)
	if err != nil {
		t.Fatal(err)
	}
	const name = "increment-571-live-registry-operator"
	if err := registry.Register(name, func(active *ExecutionContext) error {
		return active.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(571)})
	}); err != nil {
		t.Fatal(err)
	}
	key := object.Object{Kind: object.LiteralNameKind, Value: name}
	if _, found, err := context.SystemDictionary.Get(key); err != nil || found {
		t.Fatalf("late operator systemdict entry found = %v, err = %v; want absent snapshot entry", found, err)
	}
	program := &object.Program{Objects: []object.Object{{Kind: object.NameKind, Value: name, Executable: true}}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute late-registered operator through live registry fallback: %v", err)
	}
	got, err := context.OperandStack.Pop()
	if err != nil || got.Kind != object.IntegerKind || got.Value != int64(571) {
		t.Fatalf("late operator result = %#v, err = %v", got, err)
	}
}

func TestInterpreterSeesOperatorRegisteredDuringExecution(t *testing.T) {
	registry := NewOperatorRegistry()
	context, err := NewExecutionContext(8, 4, 64)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, registry, 16)
	if err != nil {
		t.Fatal(err)
	}
	entered := make(chan struct{})
	release := make(chan struct{})
	const first = "increment-571-registration-window"
	const second = "increment-571-registered-mid-execution"
	if err := registry.Register(first, func(*ExecutionContext) error {
		close(entered)
		<-release
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.NameKind, Value: first, Executable: true},
		{Kind: object.NameKind, Value: second, Executable: true},
	}}
	done := make(chan error, 1)
	go func() { done <- interpreter.Execute(program) }()
	<-entered
	registerDone := make(chan error, 1)
	go func() {
		registerDone <- registry.Register(second, func(active *ExecutionContext) error {
			return active.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(572)})
		})
	}()
	if err := <-registerDone; err != nil {
		t.Fatalf("register operator while interpreter is executing: %v", err)
	}
	close(release)
	if err := <-done; err != nil {
		t.Fatalf("interpreter did not observe operator registered during execution: %v", err)
	}
	got, err := context.OperandStack.Pop()
	if err != nil || got.Kind != object.IntegerKind || got.Value != int64(572) {
		t.Fatalf("mid-execution registration result = %#v, err = %v", got, err)
	}
}

func TestOperatorRegistryRejectedRegistrationsDoNotChangeExistingEntry(t *testing.T) {
	registry := NewOperatorRegistry()
	const name = "increment-571-stable-registration"
	if err := registry.Register(name, func(active *ExecutionContext) error {
		return active.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(571)})
	}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Register(name, func(active *ExecutionContext) error {
		return active.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(-1)})
	}); err == nil {
		t.Fatal("duplicate registration unexpectedly succeeded")
	}
	if err := registry.Register("", func(*ExecutionContext) error { return nil }); err == nil {
		t.Fatal("empty-name registration unexpectedly succeeded")
	}
	if err := registry.Register("increment-571-nil-implementation", nil); err == nil {
		t.Fatal("nil-implementation registration unexpectedly succeeded")
	}
	context, err := NewExecutionContext(4, 4, 16)
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute(name, context); err != nil {
		t.Fatal(err)
	}
	got, err := context.OperandStack.Pop()
	if err != nil || got.Kind != object.IntegerKind || got.Value != int64(571) {
		t.Fatalf("original operator after rejected registrations = %#v, err = %v", got, err)
	}
	names := registry.Names()
	if len(names) != 1 || names[0] != name {
		t.Fatalf("registry names after rejected registrations = %v", names)
	}
}

func TestOperatorRegistryConcurrentRegisterAndExecute(t *testing.T) {
	registry := NewOperatorRegistry()
	const workers = 8
	const operationsPerWorker = 32
	start := make(chan struct{})
	var wg sync.WaitGroup

	for worker := 0; worker < workers; worker++ {
		worker := worker
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for index := 0; index < operationsPerWorker; index++ {
				name := fmt.Sprintf("increment-572-%d-%d", worker, index)
				want := int64(worker*operationsPerWorker + index)
				if err := registry.Register(name, func(active *ExecutionContext) error {
					return active.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: want})
				}); err != nil {
					t.Errorf("Register(%q): %v", name, err)
					return
				}

				context, err := NewExecutionContext(2, 2, 4)
				if err != nil {
					t.Errorf("NewExecutionContext for %q: %v", name, err)
					return
				}
				if err := registry.Execute(name, context); err != nil {
					t.Errorf("Execute(%q): %v", name, err)
					return
				}
				got, err := context.OperandStack.Pop()
				if err != nil || got.Kind != object.IntegerKind || got.Value != want {
					t.Errorf("Execute(%q) result = %#v, %v; want integer %d", name, got, err, want)
					return
				}
			}
		}()
	}

	close(start)
	wg.Wait()

	want := workers * operationsPerWorker
	if got := len(registry.Names()); got != want {
		t.Fatalf("registered operator count = %d, want %d", got, want)
	}
}

func TestOperatorRegistryConcurrentObservationAndCallbackReentry(t *testing.T) {
	registry := NewOperatorRegistry()
	const writers = 6
	const registrationsPerWriter = 24
	const total = writers * registrationsPerWriter

	start := make(chan struct{})
	var workers sync.WaitGroup
	var reader sync.WaitGroup

	// Readers continuously exercise the read-locked APIs while writers add
	// unique operators. Names must always be a sorted, detached snapshot.
	reader.Add(1)
	go func() {
		defer reader.Done()
		<-start
		for {
			names := registry.Names()
			if !sort.StringsAreSorted(names) {
				t.Errorf("Names returned an unsorted snapshot: %v", names)
				return
			}
			if len(names) > 0 {
				names[0] = "mutated-snapshot"
			}
			registry.Has("registry-observation-never-registered")
			if len(names) >= total {
				return
			}
		}
	}()

	for writer := 0; writer < writers; writer++ {
		writer := writer
		workers.Add(1)
		go func() {
			defer workers.Done()
			<-start
			for index := 0; index < registrationsPerWriter; index++ {
				name := fmt.Sprintf("observe-573-%d-%d", writer, index)
				if err := registry.Register(name, func(*ExecutionContext) error { return nil }); err != nil {
					t.Errorf("Register(%q): %v", name, err)
					return
				}
				if !registry.Has(name) {
					t.Errorf("Has(%q) did not observe completed registration", name)
					return
				}
			}
		}()
	}

	close(start)
	workers.Wait()
	reader.Wait()

	names := registry.Names()
	if len(names) != total {
		t.Fatalf("registered operator count = %d, want %d", len(names), total)
	}
	if !sort.StringsAreSorted(names) {
		t.Fatalf("final Names result is not sorted: %v", names)
	}
	if names[0] == "mutated-snapshot" {
		t.Fatal("mutating a Names result changed registry-owned state")
	}

	// A callback may safely call all public registry inspection methods and
	// register another operator because Execute releases its read lock first.
	if err := registry.Register("callback-573", func(*ExecutionContext) error {
		if !registry.Has("callback-573") {
			return fmt.Errorf("callback operator is not visible")
		}
		if err := registry.Register("callback-child-573", func(*ExecutionContext) error { return nil }); err != nil {
			return err
		}
		if !sort.StringsAreSorted(registry.Names()) {
			return fmt.Errorf("callback observed unsorted registry names")
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	context, err := NewExecutionContext(1, 1, 4)
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("callback-573", context); err != nil {
		t.Fatalf("callback registry reentry: %v", err)
	}
	if !registry.Has("callback-child-573") {
		t.Fatal("callback-registered operator is not visible")
	}
}

func TestOperatorRegistryConcurrentDuplicateRegistrationAndZeroValue(t *testing.T) {
	var zeroValueRegistry OperatorRegistry
	const contenders = 64
	start := make(chan struct{})
	var workers sync.WaitGroup
	var resultMu sync.Mutex
	successes := 0
	winner := -1

	for contender := 0; contender < contenders; contender++ {
		contender := contender
		workers.Add(1)
		go func() {
			defer workers.Done()
			<-start
			err := zeroValueRegistry.Register("single-winner-574", func(context *ExecutionContext) error {
				return context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(contender)})
			})
			resultMu.Lock()
			defer resultMu.Unlock()
			if err == nil {
				successes++
				winner = contender
				return
			}
			if !strings.Contains(err.Error(), "already registered") {
				t.Errorf("Register contender %d returned unexpected error: %v", contender, err)
			}
		}()
	}

	close(start)
	workers.Wait()

	if successes != 1 {
		t.Fatalf("successful registrations = %d, want exactly one", successes)
	}
	if !zeroValueRegistry.Has("single-winner-574") {
		t.Fatal("zero-value registry did not retain the winning registration")
	}
	names := zeroValueRegistry.Names()
	if len(names) != 1 || names[0] != "single-winner-574" {
		t.Fatalf("zero-value registry names = %v", names)
	}

	context, err := NewExecutionContext(1, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if err := zeroValueRegistry.Execute("single-winner-574", context); err != nil {
		t.Fatal(err)
	}
	got, err := context.OperandStack.Pop()
	if err != nil || got.Kind != object.IntegerKind || got.Value != int64(winner) {
		t.Fatalf("winning callback result = %#v, err = %v; winning contender = %d", got, err, winner)
	}

	if (*OperatorRegistry)(nil).Has("anything") {
		t.Fatal("nil registry Has returned true")
	}
	if names := (*OperatorRegistry)(nil).Names(); names != nil {
		t.Fatalf("nil registry Names = %v, want nil", names)
	}
}

func TestOperatorRegistryConcurrentDistinctNamesAndExecutionFailures(t *testing.T) {
	registry := NewOperatorRegistry()
	const workers = 12
	const perWorker = 20
	start := make(chan struct{})
	var wg sync.WaitGroup

	for worker := 0; worker < workers; worker++ {
		worker := worker
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for index := 0; index < perWorker; index++ {
				name := fmt.Sprintf("distinct-575-%d-%d", worker, index)
				want := int64(worker*perWorker + index)
				if err := registry.Register(name, func(context *ExecutionContext) error {
					return context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: want})
				}); err != nil {
					t.Errorf("Register(%q): %v", name, err)
					return
				}
			}
		}()
	}
	close(start)
	wg.Wait()

	names := registry.Names()
	wantCount := workers * perWorker
	if len(names) != wantCount {
		t.Fatalf("registered distinct names = %d, want %d", len(names), wantCount)
	}
	if !sort.StringsAreSorted(names) {
		t.Fatalf("registered names are not sorted: %v", names)
	}

	for worker := 0; worker < workers; worker++ {
		for index := 0; index < perWorker; index++ {
			name := fmt.Sprintf("distinct-575-%d-%d", worker, index)
			if !registry.Has(name) {
				t.Fatalf("registered operator %q is missing", name)
			}
			context, err := NewExecutionContext(1, 1, 2)
			if err != nil {
				t.Fatal(err)
			}
			if err := registry.Execute(name, context); err != nil {
				t.Fatalf("Execute(%q): %v", name, err)
			}
			got, err := context.OperandStack.Pop()
			want := int64(worker*perWorker + index)
			if err != nil || got.Kind != object.IntegerKind || got.Value != want {
				t.Fatalf("Execute(%q) = %#v, %v; want %d", name, got, err, want)
			}
		}
	}

	// A rejected duplicate must not replace the original callback.
	if err := registry.Register("preserve-original-575", func(context *ExecutionContext) error {
		return context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(575)})
	}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Register("preserve-original-575", func(context *ExecutionContext) error {
		return context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(-575)})
	}); err == nil {
		t.Fatal("duplicate registration unexpectedly succeeded")
	}
	context, err := NewExecutionContext(1, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("preserve-original-575", context); err != nil {
		t.Fatal(err)
	}
	got, err := context.OperandStack.Pop()
	if err != nil || got.Value != int64(575) {
		t.Fatalf("original callback result = %#v, %v", got, err)
	}

	callbackErr := errors.New("operator callback failure")
	if err := registry.Register("returns-error-575", func(*ExecutionContext) error {
		return callbackErr
	}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Register("panics-575", func(*ExecutionContext) error {
		panic("operator panic marker")
	}); err != nil {
		t.Fatal(err)
	}
	if err := registry.Register("after-failure-575", func(context *ExecutionContext) error {
		return context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
	}); err != nil {
		t.Fatal(err)
	}

	failureContext, err := NewExecutionContext(2, 1, 5)
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("returns-error-575", failureContext); !errors.Is(err, callbackErr) {
		t.Fatalf("callback error = %v, want wrapped %v", err, callbackErr)
	}
	if err := registry.Execute("panics-575", failureContext); err == nil || !strings.Contains(err.Error(), "operator panic marker") {
		t.Fatalf("panic result = %v, want recovered panic error", err)
	}
	if !registry.Has("returns-error-575") || !registry.Has("panics-575") || !registry.Has("after-failure-575") {
		t.Fatal("callback failure or panic corrupted registry membership")
	}
	if err := registry.Execute("after-failure-575", failureContext); err != nil {
		t.Fatalf("execution after callback failure and panic: %v", err)
	}
	got, err = failureContext.OperandStack.Pop()
	if err != nil || got.Value != int64(1) {
		t.Fatalf("execution after failure result = %#v, %v", got, err)
	}
}

func TestOperatorRegistryExecuteBudgetAndValidationBoundaries(t *testing.T) {
	registry := NewOperatorRegistry()
	called := false
	if err := registry.Register("budget-probe-576", func(*ExecutionContext) error {
		called = true
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	zeroBudget, err := NewExecutionContext(1, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("missing-576", zeroBudget); err == nil || !strings.Contains(err.Error(), "unknown operator") {
		t.Fatalf("unknown operator error = %v", err)
	}
	if got := zeroBudget.Steps(); got != 0 {
		t.Fatalf("unknown operator consumed budget: steps = %d", got)
	}
	if called {
		t.Fatal("unknown operator invoked a callback")
	}

	if err := registry.Execute("budget-probe-576", zeroBudget); !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("zero-budget execution error = %v, want %v", err, ErrExecutionLimit)
	}
	if got := zeroBudget.Steps(); got != 0 {
		t.Fatalf("exhausted budget changed steps: got %d, want 0", got)
	}
	if called {
		t.Fatal("callback ran after budget exhaustion")
	}

	nilOperandContext, err := NewExecutionContext(1, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	nilOperandContext.OperandStack = nil
	if err := registry.Execute("budget-probe-576", nilOperandContext); err == nil || !strings.Contains(err.Error(), "nil operand stack") {
		t.Fatalf("nil operand stack error = %v", err)
	}
	if got := nilOperandContext.Steps(); got != 0 {
		t.Fatalf("nil operand stack consumed budget: steps = %d", got)
	}
	if called {
		t.Fatal("callback ran with a nil operand stack")
	}

	validContext, err := NewExecutionContext(1, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("budget-probe-576", validContext); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("valid execution did not invoke callback")
	}
	if got := validContext.Steps(); got != 1 {
		t.Fatalf("successful execution steps = %d, want 1", got)
	}
	if got := validContext.RemainingBudget(); got != 1 {
		t.Fatalf("remaining budget = %d, want 1", got)
	}

	callbackFailure := errors.New("budget callback failure")
	if err := registry.Register("budget-error-576", func(*ExecutionContext) error {
		return callbackFailure
	}); err != nil {
		t.Fatal(err)
	}
	errorContext, err := NewExecutionContext(1, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("budget-error-576", errorContext); !errors.Is(err, callbackFailure) {
		t.Fatalf("callback error = %v, want %v", err, callbackFailure)
	}
	if got := errorContext.Steps(); got != 1 {
		t.Fatalf("callback error steps = %d, want 1", got)
	}
	if got := errorContext.RemainingBudget(); got != 0 {
		t.Fatalf("callback error remaining budget = %d, want 0", got)
	}
	if err := registry.Execute("budget-probe-576", errorContext); !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("execution after exhausted callback budget = %v", err)
	}
	if got := errorContext.Steps(); got != 1 {
		t.Fatalf("execution after exhaustion changed steps: %d", got)
	}

	if err := registry.Execute("budget-probe-576", nil); err == nil || !strings.Contains(err.Error(), "nil execution context") {
		t.Fatalf("nil context error = %v", err)
	}
	if err := (*OperatorRegistry)(nil).Execute("budget-probe-576", validContext); err == nil || !strings.Contains(err.Error(), "nil operator registry") {
		t.Fatalf("nil registry error = %v", err)
	}
}
func TestExecutionStackBatchOperationsAreAtomicAndReleaseReferences(t *testing.T) {
	stack, err := NewExecutionStack(3)
	if err != nil {
		t.Fatal(err)
	}
	first := object.Object{Kind: object.IntegerKind, Value: int64(1)}
	second := object.Object{Kind: object.IntegerKind, Value: int64(2)}
	if err := stack.Push(first); err != nil {
		t.Fatal(err)
	}
	if err := pushExecutionObjects(stack, []object.Object{second, first, second}); !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("batch push error = %v, want %v", err, ErrStackOverflow)
	}
	if stack.Len() != 1 {
		t.Fatalf("stack length after failed batch = %d, want 1", stack.Len())
	}
	got, err := stack.Pop()
	if err != nil || got.Value != int64(1) {
		t.Fatalf("preserved item = %#v, %v", got, err)
	}
	if err := pushExecutionObjects(stack, []object.Object{first, second}); err != nil {
		t.Fatal(err)
	}
	if stack.Len() != 2 {
		t.Fatalf("successful batch length = %d, want 2", stack.Len())
	}
	got, err = stack.Pop()
	if err != nil || got.Value != int64(1) {
		t.Fatalf("first execution item = %#v, %v", got, err)
	}
	got, err = stack.Pop()
	if err != nil || got.Value != int64(2) {
		t.Fatalf("second execution item = %#v, %v", got, err)
	}
	for index, value := range stack.values[:cap(stack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("backing slot %d retained popped reference: %#v", index, value)
		}
	}

	composite := object.Object{
		Kind:     object.ProcedureKind,
		Identity: &object.Identity{},
		Children: []object.Object{{Kind: object.StringKind, Value: "retained by Pop result"}},
	}
	if err := stack.Push(composite); err != nil {
		t.Fatal(err)
	}
	popped, err := stack.Pop()
	if err != nil {
		t.Fatalf("pop composite object: %v", err)
	}
	if popped.Kind != object.ProcedureKind || popped.Identity != composite.Identity || len(popped.Children) != 1 || popped.Children[0].Value != "retained by Pop result" {
		t.Fatalf("Pop result lost composite payload: %#v", popped)
	}
	for index, value := range stack.values[:cap(stack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("backing slot %d retained popped composite references: %#v", index, value)
		}
	}

	procedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{first, second}}
	marker := &executionMarker{kind: markerLoop, procedure: procedure}
	if err := stack.Push(first); err != nil {
		t.Fatal(err)
	}
	if err := stack.pushProcedureScope(marker); !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("procedure scope overflow = %v, want %v", err, ErrStackOverflow)
	}
	if stack.Len() != 1 {
		t.Fatalf("stack length after failed scope = %d, want 1", stack.Len())
	}
	got, err = stack.Pop()
	if err != nil || got.Value != int64(1) {
		t.Fatalf("preserved scope item = %#v, %v", got, err)
	}
	if err := stack.pushProcedureScope(marker); err != nil {
		t.Fatal(err)
	}
	if stack.Len() != 3 {
		t.Fatalf("procedure scope length = %d, want 3", stack.Len())
	}
	if !stack.hasMarker(markerLoop) {
		t.Fatal("procedure scope marker not present")
	}
	if !stack.removeThroughMarker(markerLoop) {
		t.Fatal("procedure scope marker was not removed")
	}
	if stack.Len() != 0 {
		t.Fatalf("stack length after marker removal = %d, want 0", stack.Len())
	}
	for index, value := range stack.values[:cap(stack.values)] {
		if value.Kind != object.InvalidKind || value.Value != nil || value.Executable || value.Identity != nil || value.Children != nil {
			t.Fatalf("backing slot %d retained reference: %#v", index, value)
		}
	}

	compositeForClear := object.Object{
		Kind:     object.ProcedureKind,
		Identity: &object.Identity{},
		Children: []object.Object{{Kind: object.StringKind, Value: "released by Clear"}},
	}
	if err := stack.Push(first); err != nil {
		t.Fatal(err)
	}
	if err := stack.Push(compositeForClear); err != nil {
		t.Fatal(err)
	}
	stack.Clear()
	if stack.Len() != 0 {
		t.Fatalf("stack length after Clear = %d, want 0", stack.Len())
	}
	for index, value := range stack.values[:cap(stack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("backing slot %d retained reference after Clear: %#v", index, value)
		}
	}

	// Clearing an already empty stack must remain safe and preserve reusable capacity.
	stack.Clear()
	if stack.Len() != 0 {
		t.Fatalf("stack length after repeated Clear = %d, want 0", stack.Len())
	}
	if cap(stack.values) != 3 {
		t.Fatalf("capacity after Clear = %d, want 3", cap(stack.values))
	}
	if err := stack.Push(second); err != nil {
		t.Fatalf("Push after Clear: %v", err)
	}
	if got, err := stack.Pop(); err != nil || got.Value != int64(2) {
		t.Fatalf("Pop after Clear reuse = %#v, %v", got, err)
	}
	for index, value := range stack.values[:cap(stack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("backing slot %d retained reference after Clear reuse: %#v", index, value)
		}
	}

	// Reuse the same backing array for a composite procedure scope, remove it,
	// then schedule unrelated composite data in the released slots.
	reuseCapacity := cap(stack.values)
	scopeProcedure := object.Object{
		Kind:     object.ProcedureKind,
		Identity: &object.Identity{},
		Children: []object.Object{
			{Kind: object.StringKind, Value: "scope child one"},
			{Kind: object.StringKind, Value: "scope child two"},
		},
	}
	scopeMarker := &executionMarker{kind: markerLoop, procedure: scopeProcedure}
	if err := stack.pushProcedureScope(scopeMarker); err != nil {
		t.Fatalf("push procedure scope after Clear reuse: %v", err)
	}
	if cap(stack.values) != reuseCapacity {
		t.Fatalf("capacity after scheduling reused scope = %d, want %d", cap(stack.values), reuseCapacity)
	}
	if !stack.removeThroughMarker(markerLoop) {
		t.Fatal("remove reused procedure scope marker")
	}
	if stack.Len() != 0 {
		t.Fatalf("stack length after reused scope removal = %d, want 0", stack.Len())
	}
	for index, value := range stack.values[:cap(stack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("backing slot %d retained first reused scope references: %#v", index, value)
		}
	}

	nextIdentity := &object.Identity{}
	nextComposite := object.Object{
		Kind:     object.ProcedureKind,
		Identity: nextIdentity,
		Children: []object.Object{{Kind: object.StringKind, Value: "next generation"}},
	}
	if err := stack.Push(nextComposite); err != nil {
		t.Fatalf("push next-generation composite: %v", err)
	}
	if err := stack.Push(object.Object{Kind: object.IntegerKind, Value: int64(99)}); err != nil {
		t.Fatalf("push next-generation scalar: %v", err)
	}
	if cap(stack.values) != reuseCapacity {
		t.Fatalf("capacity after second reuse = %d, want %d", cap(stack.values), reuseCapacity)
	}
	if got, err := stack.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(99) {
		t.Fatalf("next-generation scalar pop = %#v, %v", got, err)
	}
	gotComposite, err := stack.Pop()
	if err != nil {
		t.Fatalf("next-generation composite pop: %v", err)
	}
	if gotComposite.Identity != nextIdentity || len(gotComposite.Children) != 1 || gotComposite.Children[0].Value != "next generation" {
		t.Fatalf("next-generation composite was corrupted by prior scope: %#v", gotComposite)
	}
	if cap(stack.values) != reuseCapacity {
		t.Fatalf("capacity after second reuse drain = %d, want %d", cap(stack.values), reuseCapacity)
	}
	for index, value := range stack.values[:cap(stack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("backing slot %d retained stale reference after repeated reuse: %#v", index, value)
		}
	}
}

func TestInterpreterZeroCapacityExecutionStackBoundary(t *testing.T) {
	context, err := NewExecutionContext(4, 4, 8)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 0)
	if err != nil {
		t.Fatal(err)
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("initial execution stack length = %d, want 0", interpreter.ExecutionStack.Len())
	}

	// An empty program needs no execution-stack slots and remains valid at capacity zero.
	if err := interpreter.Execute(&object.Program{}); err != nil {
		t.Fatalf("empty program at zero capacity: %v", err)
	}
	if context.Steps() != 0 || context.RemainingBudget() != 8 {
		t.Fatalf("empty program changed budget: steps=%d remaining=%d", context.Steps(), context.RemainingBudget())
	}

	program := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.IntegerKind, Value: int64(2)},
	}}
	if err := interpreter.Execute(program); !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("non-empty program error = %v, want ErrStackOverflow", err)
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("execution stack after rejected program = %d, want 0", interpreter.ExecutionStack.Len())
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("operand stack after rejected program = %d, want 0", context.OperandStack.Len())
	}
	if context.Steps() != 0 || context.RemainingBudget() != 8 {
		t.Fatalf("rejected program changed budget: steps=%d remaining=%d", context.Steps(), context.RemainingBudget())
	}
	if context.executionGuard.isActive() {
		t.Fatal("execution guard remained active after scheduling failure")
	}

	// Failure during initial scheduling must not poison subsequent calls.
	if err := interpreter.Execute(&object.Program{}); err != nil {
		t.Fatalf("empty program after scheduling failure: %v", err)
	}
	if context.executionGuard.isActive() {
		t.Fatal("execution guard remained active after interpreter reuse")
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("execution stack after reuse = %d, want 0", interpreter.ExecutionStack.Len())
	}
}

func TestInterpreterExecutionStackExactCapacityAndNestedExpansion(t *testing.T) {
	exec := object.Object{Kind: object.NameKind, Value: "exec", Executable: true}
	t.Run("procedure expansion exactly fills capacity", func(t *testing.T) {
		context, err := NewExecutionContext(8, 4, 16)
		if err != nil {
			t.Fatal(err)
		}
		interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 2)
		if err != nil {
			t.Fatal(err)
		}
		procedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.IntegerKind, Value: int64(5791)},
			{Kind: object.IntegerKind, Value: int64(5792)},
		}}
		if err := interpreter.Execute(&object.Program{Objects: []object.Object{procedure, exec}}); err != nil {
			t.Fatalf("Execute at exact procedure capacity: %v", err)
		}
		for index, want := range []int64{5791, 5792} {
			got, err := context.OperandStack.At(index)
			if err != nil || got.Kind != object.IntegerKind || got.Value != want {
				t.Fatalf("execution result at bottom index %d = %#v, %v; want %d", index, got, err, want)
			}
		}
		if interpreter.ExecutionStack.Len() != 0 {
			t.Fatalf("execution stack length = %d, want 0", interpreter.ExecutionStack.Len())
		}
	})

	t.Run("nested expansion exactly fills remaining capacity", func(t *testing.T) {
		context, err := NewExecutionContext(8, 4, 16)
		if err != nil {
			t.Fatal(err)
		}
		interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 3)
		if err != nil {
			t.Fatal(err)
		}
		nested := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.IntegerKind, Value: int64(5793)},
			{Kind: object.IntegerKind, Value: int64(5794)},
		}}
		outer := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			nested,
			exec,
			{Kind: object.IntegerKind, Value: int64(5795)},
		}}
		if err := interpreter.Execute(&object.Program{Objects: []object.Object{outer, exec}}); err != nil {
			t.Fatalf("Execute with nested exact-capacity expansion: %v", err)
		}
		for index, want := range []int64{5793, 5794, 5795} {
			got, err := context.OperandStack.At(index)
			if err != nil || got.Kind != object.IntegerKind || got.Value != want {
				t.Fatalf("execution result at bottom index %d = %#v, %v; want %d", index, got, err, want)
			}
		}
		if interpreter.ExecutionStack.Len() != 0 {
			t.Fatalf("execution stack length = %d, want 0", interpreter.ExecutionStack.Len())
		}
	})

	t.Run("nested expansion overflow clears pending siblings", func(t *testing.T) {
		context, err := NewExecutionContext(8, 4, 16)
		if err != nil {
			t.Fatal(err)
		}
		interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 3)
		if err != nil {
			t.Fatal(err)
		}
		nested := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.IntegerKind, Value: int64(5796)},
			{Kind: object.IntegerKind, Value: int64(5797)},
			{Kind: object.IntegerKind, Value: int64(5790)},
		}}
		outer := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
			nested,
			exec,
			{Kind: object.IntegerKind, Value: int64(5798)},
		}}
		err = interpreter.Execute(&object.Program{Objects: []object.Object{outer, exec}})
		if !errors.Is(err, ErrStackOverflow) {
			t.Fatalf("nested expansion error = %v, want ErrStackOverflow", err)
		}
		if interpreter.ExecutionStack.Len() != 0 {
			t.Fatalf("execution stack after nested overflow = %d, want 0", interpreter.ExecutionStack.Len())
		}
		if context.OperandStack.Len() != 1 {
			t.Fatalf("operand stack after nested overflow = %d, want 1 (nested procedure literal remains)", context.OperandStack.Len())
		}
		if context.executionGuard.isActive() {
			t.Fatal("execution guard remained active after nested overflow")
		}
		if context.Steps() != 4 {
			t.Fatalf("steps after nested expansion overflow = %d, want 4", context.Steps())
		}
		if err := interpreter.Execute(&object.Program{Objects: []object.Object{{Kind: object.IntegerKind, Value: int64(5799)}}}); err != nil {
			t.Fatalf("interpreter reuse after nested overflow: %v", err)
		}
		if got, err := context.OperandStack.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(5799) {
			t.Fatalf("reuse result = %#v, %v; want 5799", got, err)
		}
	})
}

func TestInterpreterExecutableArrayExpansionBoundaries(t *testing.T) {
	exec := object.Object{Kind: object.NameKind, Value: "exec", Executable: true}
	t.Run("exact capacity and source order", func(t *testing.T) {
		context, err := NewExecutionContext(8, 4, 16)
		if err != nil {
			t.Fatal(err)
		}
		interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 2)
		if err != nil {
			t.Fatal(err)
		}
		array := object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(5801)},
			{Kind: object.IntegerKind, Value: int64(5802)},
		})
		executable := object.Object{Kind: object.ArrayKind, Value: array}
		if err := interpreter.Execute(&object.Program{Objects: []object.Object{executable, exec}}); err != nil {
			t.Fatalf("execute exact-capacity array: %v", err)
		}
		for index, want := range []int64{5801, 5802} {
			got, err := context.OperandStack.At(index)
			if err != nil || got.Kind != object.IntegerKind || got.Value != want {
				t.Fatalf("array result at bottom index %d = %#v, %v; want %d", index, got, err, want)
			}
		}
		if interpreter.ExecutionStack.Len() != 0 {
			t.Fatalf("execution stack length = %d, want 0", interpreter.ExecutionStack.Len())
		}
	})

	t.Run("empty executable array", func(t *testing.T) {
		context, err := NewExecutionContext(4, 4, 8)
		if err != nil {
			t.Fatal(err)
		}
		interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 2)
		if err != nil {
			t.Fatal(err)
		}
		executable := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(nil)}
		if err := interpreter.Execute(&object.Program{Objects: []object.Object{executable, exec}}); err != nil {
			t.Fatalf("execute empty array: %v", err)
		}
		if context.OperandStack.Len() != 0 || interpreter.ExecutionStack.Len() != 0 {
			t.Fatalf("empty array left stack state: operands=%d execution=%d", context.OperandStack.Len(), interpreter.ExecutionStack.Len())
		}
	})

	t.Run("nested expansion overflow", func(t *testing.T) {
		context, err := NewExecutionContext(8, 4, 16)
		if err != nil {
			t.Fatal(err)
		}
		interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 4)
		if err != nil {
			t.Fatal(err)
		}
		nested := object.Object{Kind: object.ArrayKind, Executable: true, Value: object.ArrayFrom([]object.Object{
			{Kind: object.IntegerKind, Value: int64(5803)},
			{Kind: object.IntegerKind, Value: int64(5804)},
			{Kind: object.IntegerKind, Value: int64(5805)},
		})}
		outer := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{
			nested,
			exec,
			{Kind: object.IntegerKind, Value: int64(5806)},
		})}
		err = interpreter.Execute(&object.Program{Objects: []object.Object{outer, exec}})
		if !errors.Is(err, ErrStackOverflow) {
			t.Fatalf("nested executable-array overflow = %v, want ErrStackOverflow", err)
		}
		if interpreter.ExecutionStack.Len() != 0 {
			t.Fatalf("execution stack after array overflow = %d, want 0", interpreter.ExecutionStack.Len())
		}
		if context.OperandStack.Len() != 1 {
			t.Fatalf("operand stack after array overflow = %d, want 1 (nested array remains)", context.OperandStack.Len())
		}
		if context.executionGuard.isActive() {
			t.Fatal("execution guard remained active after array overflow")
		}
		if err := interpreter.Execute(&object.Program{Objects: []object.Object{{Kind: object.IntegerKind, Value: int64(5807)}}}); err != nil {
			t.Fatalf("interpreter reuse after array overflow: %v", err)
		}
	})

	t.Run("malformed and non-executable arrays", func(t *testing.T) {
		for _, value := range []object.Object{
			{Kind: object.ArrayKind, Value: "invalid"},
			{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(1)}})},
		} {
			context, err := NewExecutionContext(4, 4, 8)
			if err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 2)
			if err != nil {
				t.Fatal(err)
			}
			if value.Value != "invalid" {
				array := value.Value.(*object.Array)
				if err := array.SetAccess(object.NoAccess); err != nil {
					t.Fatal(err)
				}
			}
			if err := interpreter.Execute(&object.Program{Objects: []object.Object{value, exec}}); err == nil {
				t.Fatal("malformed or non-executable array unexpectedly succeeded")
			}
			if interpreter.ExecutionStack.Len() != 0 {
				t.Fatalf("execution stack after invalid array = %d, want 0", interpreter.ExecutionStack.Len())
			}
			if context.OperandStack.Len() != 1 {
				t.Fatalf("operand stack after invalid array = %d, want 1", context.OperandStack.Len())
			}
			if context.executionGuard.isActive() {
				t.Fatal("execution guard remained active after invalid array")
			}
		}
	})
}

func TestInterpreterMixedArrayProcedureExecutionSemantics(t *testing.T) {
	t.Run("execute-only array is executable", func(t *testing.T) {
		context, err := NewExecutionContext(8, 4, 16)
		if err != nil {
			t.Fatal(err)
		}
		interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 4)
		if err != nil {
			t.Fatal(err)
		}
		array := object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(5811)}})
		if err := array.SetAccess(object.ExecuteOnly); err != nil {
			t.Fatal(err)
		}
		value := object.Object{Kind: object.ArrayKind, Value: array}
		exec := object.Object{Kind: object.NameKind, Value: "exec", Executable: true}
		if err := interpreter.Execute(&object.Program{Objects: []object.Object{value, exec}}); err != nil {
			t.Fatalf("execute execute-only array: %v", err)
		}
		if got, err := context.OperandStack.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(5811) {
			t.Fatalf("execute-only array result = %#v, %v", got, err)
		}
	})

	t.Run("array and procedure nesting preserves source order", func(t *testing.T) {
		context, err := NewExecutionContext(8, 4, 16)
		if err != nil {
			t.Fatal(err)
		}
		interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 8)
		if err != nil {
			t.Fatal(err)
		}
		exec := object.Object{Kind: object.NameKind, Value: "exec", Executable: true}
		procedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{{Kind: object.IntegerKind, Value: int64(5812)}, {Kind: object.IntegerKind, Value: int64(5813)}}}
		nestedArray := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{{Kind: object.IntegerKind, Value: int64(5814)}}), Executable: true}
		outer := object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom([]object.Object{procedure, exec, nestedArray, exec, {Kind: object.IntegerKind, Value: int64(5815)}})}
		if err := interpreter.Execute(&object.Program{Objects: []object.Object{outer, exec}}); err != nil {
			t.Fatalf("execute mixed array/procedure nesting: %v", err)
		}
		for index, want := range []int64{5812, 5813, 5814, 5815} {
			got, err := context.OperandStack.At(index)
			if err != nil || got.Kind != object.IntegerKind || got.Value != want {
				t.Fatalf("mixed execution result at bottom index %d = %#v, %v; want %d", index, got, err, want)
			}
		}
	})

	t.Run("array expansion uses detached execution snapshot", func(t *testing.T) {
		context, err := NewExecutionContext(8, 4, 16)
		if err != nil {
			t.Fatal(err)
		}
		array := object.ArrayFrom([]object.Object{
			{Kind: object.OperatorKind, Value: "mutate-array"},
			{Kind: object.IntegerKind, Value: int64(5816)},
		})
		registry := NewStandardOperatorRegistry()
		if err := registry.Register("mutate-array", func(*ExecutionContext) error {
			return array.Put(1, object.Object{Kind: object.IntegerKind, Value: int64(5817)})
		}); err != nil {
			t.Fatal(err)
		}
		interpreter, err := NewInterpreter(context, registry, 4)
		if err != nil {
			t.Fatal(err)
		}
		value := object.Object{Kind: object.ArrayKind, Value: array}
		exec := object.Object{Kind: object.NameKind, Value: "exec", Executable: true}
		if err := interpreter.Execute(&object.Program{Objects: []object.Object{value, exec}}); err != nil {
			t.Fatalf("execute snapshotted array: %v", err)
		}
		got, err := context.OperandStack.Pop()
		if err != nil || got.Kind != object.IntegerKind || got.Value != int64(5816) {
			t.Fatalf("scheduled snapshot value = %#v, %v; want original 5816", got, err)
		}
		updated, err := array.Get(1)
		if err != nil || updated.Value != int64(5817) {
			t.Fatalf("mutated source array value = %#v, %v; want 5817", updated, err)
		}
	})
}

func TestInterpreterExecutableStringUsesDetachedExecutionSnapshot(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 16)
	if err != nil {
		t.Fatal(err)
	}
	source := object.StringFromText("mutate-string 5821")
	registry := NewStandardOperatorRegistry()
	if err := registry.Register("mutate-string", func(*ExecutionContext) error {
		return source.PutRange(len("mutate-string "), []byte("5822"))
	}); err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, registry, 4)
	if err != nil {
		t.Fatal(err)
	}

	value := object.Object{Kind: object.StringKind, Value: source}
	exec := object.Object{Kind: object.NameKind, Value: "exec", Executable: true}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{value, exec}}); err != nil {
		t.Fatalf("execute mutable source string: %v", err)
	}

	got, err := context.OperandStack.Pop()
	if err != nil || got.Kind != object.IntegerKind || got.Value != int64(5821) {
		t.Fatalf("scheduled string snapshot result = %#v, %v; want 5821", got, err)
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("operand stack length = %d, want 0", context.OperandStack.Len())
	}
	text, err := source.Text()
	if err != nil || text != "mutate-string 5822" {
		t.Fatalf("mutated source string = %q, %v; want %q", text, err, "mutate-string 5822")
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("execution stack length = %d, want 0", interpreter.ExecutionStack.Len())
	}
}

func TestExecStringExpansionCapacityFailureIsAtomic(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 16)
	if err != nil {
		t.Fatal(err)
	}
	source := object.StringFromText("5831 5832 5833")
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 2)
	if err != nil {
		t.Fatal(err)
	}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.StringKind, Value: source},
		{Kind: object.NameKind, Value: "exec", Executable: true},
	}}
	if err := interpreter.Execute(program); !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("exec string expansion error = %v, want ErrStackOverflow", err)
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("execution stack after rejected string expansion = %d, want 0", interpreter.ExecutionStack.Len())
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("operand stack after rejected string expansion = %d, want 1", context.OperandStack.Len())
	}
	got, err := context.OperandStack.Peek(0)
	if err != nil || got.Kind != object.StringKind || got.Value != source {
		t.Fatalf("source operand after rejected expansion = %#v, %v; want original string", got, err)
	}
	text, err := source.Text()
	if err != nil || text != "5831 5832 5833" {
		t.Fatalf("source string after rejected expansion = %q, %v; want unchanged source", text, err)
	}
	if context.executionGuard.isActive() {
		t.Fatal("execution guard remained active after rejected string expansion")
	}
}

func TestInterpreterProcedureUsesDetachedExecutionSnapshot(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 16)
	if err != nil {
		t.Fatal(err)
	}
	procedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.OperatorKind, Value: "mutate-procedure"},
		{Kind: object.IntegerKind, Value: int64(5841)},
	}}
	registry := NewStandardOperatorRegistry()
	if err := registry.Register("mutate-procedure", func(*ExecutionContext) error {
		procedure.Children[1] = object.Object{Kind: object.IntegerKind, Value: int64(5842)}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, registry, 4)
	if err != nil {
		t.Fatal(err)
	}
	exec := object.Object{Kind: object.NameKind, Value: "exec", Executable: true}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{procedure, exec}}); err != nil {
		t.Fatalf("execute mutable procedure: %v", err)
	}

	got, err := context.OperandStack.Pop()
	if err != nil || got.Kind != object.IntegerKind || got.Value != int64(5841) {
		t.Fatalf("scheduled procedure snapshot result = %#v, %v; want 5841", got, err)
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("operand stack length = %d, want 0", context.OperandStack.Len())
	}
	if got := procedure.Children[1]; got.Kind != object.IntegerKind || got.Value != int64(5842) {
		t.Fatalf("mutated procedure source child = %#v; want 5842", got)
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("execution stack length = %d, want 0", interpreter.ExecutionStack.Len())
	}
}

func TestRepeatResnapshotsMutableProcedureForEachIteration(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 32)
	if err != nil {
		t.Fatal(err)
	}
	procedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.OperatorKind, Value: "mutate-repeat-procedure"},
		{Kind: object.IntegerKind, Value: int64(5851)},
	}}
	calls := 0
	registry := NewStandardOperatorRegistry()
	if err := registry.Register("mutate-repeat-procedure", func(*ExecutionContext) error {
		calls++
		if calls == 1 {
			procedure.Children[1] = object.Object{Kind: object.IntegerKind, Value: int64(5852)}
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(2)},
		procedure,
		{Kind: object.NameKind, Value: "repeat", Executable: true},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute mutable procedure with repeat: %v", err)
	}
	if calls != 2 {
		t.Fatalf("procedure operator calls = %d, want 2", calls)
	}
	if context.OperandStack.Len() != 2 {
		t.Fatalf("operand stack length = %d, want 2", context.OperandStack.Len())
	}
	for depth, want := range []int64{5852, 5851} {
		got, err := context.OperandStack.Peek(depth)
		if err != nil || got.Kind != object.IntegerKind || got.Value != want {
			t.Fatalf("repeat result at depth %d = %#v, %v; want %d", depth, got, err, want)
		}
	}
	if got := procedure.Children[1]; got.Kind != object.IntegerKind || got.Value != int64(5852) {
		t.Fatalf("mutated procedure source child = %#v; want 5852", got)
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("execution stack length = %d, want 0", interpreter.ExecutionStack.Len())
	}
}

func TestRepeatExecutionErrorClearsControlScopeAndAllowsInterpreterReuse(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 40)
	if err != nil {
		t.Fatal(err)
	}
	previousStack, err := NewExecutionStack(2)
	if err != nil {
		t.Fatal(err)
	}
	context.ExecutionStack = previousStack
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 16)
	if err != nil {
		t.Fatal(err)
	}
	procedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(5861)},
		{Kind: object.NameKind, Value: "undefined_inside_repeat", Executable: true},
	}}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(3)},
		procedure,
		{Kind: object.NameKind, Value: "repeat", Executable: true},
	}}
	if err := interpreter.Execute(program); !errors.Is(err, ErrUndefinedName) {
		t.Fatalf("repeat body error = %v, want ErrUndefinedName", err)
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("execution stack retained pending repeat work: depth %d", interpreter.ExecutionStack.Len())
	}
	if context.ExecutionStack != previousStack {
		t.Fatal("context did not restore its previous execution stack")
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("operand stack depth after repeat error = %d, want 1", context.OperandStack.Len())
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != object.IntegerKind || got.Value != int64(5861) {
		t.Fatalf("operand side effect before repeat error = %#v, %v; want 5861", got, peekErr)
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(5862)},
	}}); err != nil {
		t.Fatalf("interpreter reuse after repeat error: %v", err)
	}
	if context.OperandStack.Len() != 2 {
		t.Fatalf("operand stack depth after interpreter reuse = %d, want 2", context.OperandStack.Len())
	}
	for depth, want := range []int64{5862, 5861} {
		got, peekErr := context.OperandStack.Peek(depth)
		if peekErr != nil || got.Kind != object.IntegerKind || got.Value != want {
			t.Fatalf("operand at depth %d after reuse = %#v, %v; want %d", depth, got, peekErr, want)
		}
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("execution stack after interpreter reuse = %d, want 0", interpreter.ExecutionStack.Len())
	}
	if context.ExecutionStack != previousStack {
		t.Fatal("interpreter reuse did not preserve the previous execution stack")
	}
}

func TestNestedRepeatExitTargetsInnermostRepeatAndPreservesOuterIteration(t *testing.T) {
	context, err := NewExecutionContext(12, 4, 160)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 40)
	if err != nil {
		t.Fatal(err)
	}
	inner := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(10)},
		{Kind: object.NameKind, Value: "add", Executable: true},
		{Kind: object.NameKind, Value: "exit", Executable: true},
		{Kind: object.IntegerKind, Value: int64(100)}, // Discarded by the inner repeat exit.
		{Kind: object.NameKind, Value: "add", Executable: true},
	}}
	outer := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.NameKind, Value: "add", Executable: true},
		{Kind: object.IntegerKind, Value: int64(2)},
		inner,
		{Kind: object.NameKind, Value: "repeat", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1000)},
		{Kind: object.NameKind, Value: "add", Executable: true},
	}}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(0)},
		{Kind: object.IntegerKind, Value: int64(2)},
		outer,
		{Kind: object.NameKind, Value: "repeat", Executable: true},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("nested repeat execution: %v", err)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("operand stack depth = %d, want 1", context.OperandStack.Len())
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != object.IntegerKind || got.Value != int64(2022) {
		t.Fatalf("nested repeat result = %#v, %v; want 2022", got, peekErr)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack retained %d entries after nested repeat exit", got)
	}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(5871)},
	}}); err != nil {
		t.Fatalf("interpreter reuse after nested repeat exit: %v", err)
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != object.IntegerKind || got.Value != int64(5871) {
		t.Fatalf("interpreter reuse result = %#v, %v; want 5871", got, peekErr)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after reuse = %d, want 0", got)
	}
}

func TestStopCrossesRepeatAndTargetsNearestEnclosingStoppedScope(t *testing.T) {
	context, err := NewExecutionContext(12, 4, 120)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 40)
	if err != nil {
		t.Fatal(err)
	}
	repeatBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.NameKind, Value: "add", Executable: true},
		{Kind: object.NameKind, Value: "stop", Executable: true},
		{Kind: object.IntegerKind, Value: int64(100)}, // Discarded by stop.
	}}
	stoppedBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(3)},
		repeatBody,
		{Kind: object.NameKind, Value: "repeat", Executable: true},
		{Kind: object.IntegerKind, Value: int64(200)}, // Discarded with the enclosing stopped scope.
	}}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(0)},
		stoppedBody,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(5871)}, // Runs after stopped catches stop.
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("stop inside repeat/stopped: %v", err)
	}
	want := []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.BooleanKind, Value: true},
		{Kind: object.IntegerKind, Value: int64(5871)},
	}
	if context.OperandStack.Len() != len(want) {
		t.Fatalf("operand depth = %d, want %d", context.OperandStack.Len(), len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.Peek(len(want) - 1 - index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack retained %d entries after stop crossed Repeat", got)
	}
}

func TestExitCrossesRepeatAndStoppedToNearestInnerLoop(t *testing.T) {
	context, err := NewExecutionContext(16, 4, 240)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}

	innerLoopBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.NameKind, Value: "add", Executable: true},
		{Kind: object.NameKind, Value: "exit", Executable: true},
		{Kind: object.IntegerKind, Value: int64(99)}, // Discarded by the inner loop exit.
		{Kind: object.NameKind, Value: "add", Executable: true},
	}}
	repeatBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		innerLoopBody,
		{Kind: object.NameKind, Value: "loop", Executable: true},
		{Kind: object.IntegerKind, Value: int64(10)},
		{Kind: object.NameKind, Value: "add", Executable: true},
	}}
	stoppedBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(2)},
		repeatBody,
		{Kind: object.NameKind, Value: "repeat", Executable: true},
		{Kind: object.IntegerKind, Value: int64(100)},
		{Kind: object.NameKind, Value: "add", Executable: true},
	}}
	outerLoopBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		stoppedBody,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(1000)},
		{Kind: object.IntegerKind, Value: int64(3)},
		{Kind: object.IntegerKind, Value: int64(-1)},
		{Kind: object.NameKind, Value: "roll", Executable: true},
		{Kind: object.NameKind, Value: "add", Executable: true},
		{Kind: object.NameKind, Value: "exch", Executable: true},
		{Kind: object.NameKind, Value: "exit", Executable: true},
		{Kind: object.IntegerKind, Value: int64(9999)}, // Discarded by the outer loop exit.
	}}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(0)},
		outerLoopBody,
		{Kind: object.NameKind, Value: "loop", Executable: true},
		{Kind: object.IntegerKind, Value: int64(7)}, // Runs after the outer loop exits.
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("mixed nested loop/repeat/stopped execution: %v", err)
	}

	want := []object.Object{
		{Kind: object.IntegerKind, Value: int64(1122)},
		{Kind: object.BooleanKind, Value: false},
		{Kind: object.IntegerKind, Value: int64(7)},
	}
	if context.OperandStack.Len() != len(want) {
		t.Fatalf("operand depth = %d, want %d", context.OperandStack.Len(), len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.Peek(len(want) - 1 - index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack retained %d entries after nested exits", got)
	}
}

func TestStopUnwindsRepeatAndInnerLoopButPreservesOuterLoop(t *testing.T) {
	context, err := NewExecutionContext(16, 4, 240)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 64)
	if err != nil {
		t.Fatal(err)
	}

	innerLoopBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(5)}, // Side effect survives stop.
		{Kind: object.NameKind, Value: "stop", Executable: true},
		{Kind: object.IntegerKind, Value: int64(902)}, // Discarded with the stopped scope.
	}}
	repeatBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		innerLoopBody,
		{Kind: object.NameKind, Value: "loop", Executable: true},
		{Kind: object.IntegerKind, Value: int64(903)}, // Repeat continuation is discarded.
	}}
	stoppedBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(2)},
		repeatBody,
		{Kind: object.NameKind, Value: "repeat", Executable: true},
		{Kind: object.IntegerKind, Value: int64(904)},
	}}
	outerLoopBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		stoppedBody,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(18)}, // Proves outer Loop continuation survived.
		{Kind: object.NameKind, Value: "exit", Executable: true},
		{Kind: object.IntegerKind, Value: int64(905)}, // Discarded by outer loop exit.
	}}
	program := &object.Program{Objects: []object.Object{
		outerLoopBody,
		{Kind: object.NameKind, Value: "loop", Executable: true},
		{Kind: object.IntegerKind, Value: int64(7)}, // Runs after outer Loop exits.
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("stop through nested Repeat/Loop: %v", err)
	}

	want := []object.Object{
		{Kind: object.IntegerKind, Value: int64(5)},
		{Kind: object.BooleanKind, Value: true},
		{Kind: object.IntegerKind, Value: int64(18)},
		{Kind: object.IntegerKind, Value: int64(7)},
	}
	if context.OperandStack.Len() != len(want) {
		t.Fatalf("operand depth = %d, want %d", context.OperandStack.Len(), len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.Peek(len(want) - 1 - index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack retained %d entries after nested stop", got)
	}
}

func TestNestedStoppedCleanupPreservesOnlyLiveOuterScope(t *testing.T) {
	context, err := NewExecutionContext(12, 4, 120)
	if err != nil {
		t.Fatal(err)
	}

	innerProcedure := object.Object{Kind: object.ProcedureKind, Identity: &object.Identity{}, Children: []object.Object{
		{Kind: object.NameKind, Value: "stop", Executable: true},
		{Kind: object.StringKind, Value: "discarded-inner-stopped-work"},
	}}
	outerProcedure := object.Object{Kind: object.ProcedureKind, Identity: &object.Identity{}, Children: []object.Object{
		innerProcedure,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.OperatorKind, Value: "assert-outer-stopped-scope-only"},
		{Kind: object.IntegerKind, Value: int64(8)},
	}}

	observed := false
	registry := NewStandardOperatorRegistry()
	if err := registry.Register("assert-outer-stopped-scope-only", func(c *ExecutionContext) error {
		if c == nil || c.ExecutionStack == nil {
			return fmt.Errorf("observer has no active execution stack")
		}
		markerCount := 0
		for index, pending := range c.ExecutionStack.values {
			if pending.Kind == object.InvalidKind {
				marker, ok := pending.Value.(*executionMarker)
				if ok && marker != nil {
					markerCount++
					if marker.kind != markerStopped || marker.procedure.Identity != outerProcedure.Identity {
						return fmt.Errorf("pending marker at %d = %#v; want the outer Stopped marker only", index, marker)
					}
				}
			}
			if pending.Kind == object.StringKind && pending.Value == "discarded-inner-stopped-work" {
				return fmt.Errorf("discarded inner Stopped work remains at execution slot %d", index)
			}
		}
		if markerCount != 1 {
			return fmt.Errorf("active execution marker count = %d, want exactly one outer Stopped marker", markerCount)
		}
		// The top-level integer 42 is already pending below the outer
		// Stopped scope. The observer therefore sees that continuation,
		// the outer marker, and the procedure's integer-8 continuation.
		if c.ExecutionStack.Len() != 3 {
			return fmt.Errorf("pending execution depth at observer = %d, want top-level continuation, outer marker, and one outer procedure continuation", c.ExecutionStack.Len())
		}
		if c.ExecutionStack.values[0].Kind != object.IntegerKind || c.ExecutionStack.values[0].Value != int64(42) {
			return fmt.Errorf("top-level continuation = %#v, want integer 42", c.ExecutionStack.values[0])
		}
		if c.ExecutionStack.values[2].Kind != object.IntegerKind || c.ExecutionStack.values[2].Value != int64(8) {
			return fmt.Errorf("outer procedure continuation = %#v, want integer 8", c.ExecutionStack.values[2])
		}
		observed = true
		return nil
	}); err != nil {
		t.Fatal(err)
	}

	interpreter, err := NewInterpreter(context, registry, 24)
	if err != nil {
		t.Fatal(err)
	}
	program := &object.Program{Objects: []object.Object{
		outerProcedure,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(42)},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("nested Stopped execution: %v", err)
	}
	if !observed {
		t.Fatal("outer-scope observer did not run after the inner stop was caught")
	}

	want := []object.Object{
		{Kind: object.BooleanKind, Value: true},
		{Kind: object.IntegerKind, Value: int64(8)},
		{Kind: object.BooleanKind, Value: false},
		{Kind: object.IntegerKind, Value: int64(42)},
	}
	if got := context.OperandStack.Len(); got != len(want) {
		t.Fatalf("operand depth after nested Stopped execution = %d, want %d", got, len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.Peek(len(want) - 1 - index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack retained %d entries after nested Stopped completion", got)
	}
	for index, pending := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(pending, object.Object{}) {
			t.Fatalf("execution backing slot %d retained a completed marker/work reference: %#v", index, pending)
		}
	}
}

func TestNestedStoppedScopesIndependentlyCatchSuccessiveStops(t *testing.T) {
	context, err := NewExecutionContext(16, 4, 180)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 48)
	if err != nil {
		t.Fatal(err)
	}

	innerStoppedBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(2)},
		{Kind: object.NameKind, Value: "stop", Executable: true},
		{Kind: object.IntegerKind, Value: int64(200)}, // Discarded by the inner stop.
	}}
	outerStoppedBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		innerStoppedBody,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(2)},
		{Kind: object.NameKind, Value: "index", Executable: true},
		{Kind: object.IntegerKind, Value: int64(10)},
		{Kind: object.NameKind, Value: "add", Executable: true},
		{Kind: object.NameKind, Value: "stop", Executable: true},
		{Kind: object.IntegerKind, Value: int64(300)}, // Discarded by the outer stop.
	}}
	program := &object.Program{Objects: []object.Object{
		outerStoppedBody,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(99)}, // Runs after the outer stop is caught.
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("successive nested stops: %v", err)
	}

	want := []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.IntegerKind, Value: int64(2)},
		{Kind: object.BooleanKind, Value: true},
		{Kind: object.IntegerKind, Value: int64(11)},
		{Kind: object.BooleanKind, Value: true},
		{Kind: object.IntegerKind, Value: int64(99)},
	}
	if context.OperandStack.Len() != len(want) {
		t.Fatalf("operand depth = %d, want %d", context.OperandStack.Len(), len(want))
	}
	for index, expected := range want {
		got, peekErr := context.OperandStack.Peek(len(want) - 1 - index)
		if peekErr != nil || got.Kind != expected.Kind || got.Value != expected.Value {
			t.Fatalf("operand %d = %#v, %v; want %#v", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack retained %d entries after nested stops", got)
	}
}

func TestNestedStoppedErrorPropagatesAndInterpreterCanBeReused(t *testing.T) {
	context, err := NewExecutionContext(16, 4, 240)
	if err != nil {
		t.Fatal(err)
	}
	previousStack, err := NewExecutionStack(3)
	if err != nil {
		t.Fatal(err)
	}
	if err := previousStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(700)}); err != nil {
		t.Fatal(err)
	}
	context.ExecutionStack = previousStack
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 48)
	if err != nil {
		t.Fatal(err)
	}

	innerStoppedBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(7)},
		{Kind: object.NameKind, Value: "missing_name_in_nested_stopped_increment_592", Executable: true},
		{Kind: object.IntegerKind, Value: int64(70)}, // Must not run after the error.
	}}
	outerStoppedBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(5)},
		innerStoppedBody,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
		{Kind: object.IntegerKind, Value: int64(50)}, // Must not run after the inner error.
	}}
	program := &object.Program{Objects: []object.Object{
		outerStoppedBody,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
	}}
	if err := interpreter.Execute(program); !errors.Is(err, ErrUndefinedName) {
		t.Fatalf("nested Stopped execution error = %v, want ErrUndefinedName", err)
	}

	wantSideEffects := []int64{5, 7}
	if got := context.OperandStack.Len(); got != len(wantSideEffects) {
		t.Fatalf("operand depth after nested error = %d, want %d (no Stopped booleans or later values)", got, len(wantSideEffects))
	}
	for index, expected := range wantSideEffects {
		got, peekErr := context.OperandStack.Peek(len(wantSideEffects) - 1 - index)
		if peekErr != nil || got.Kind != object.IntegerKind || got.Value != expected {
			t.Fatalf("operand side effect %d = %#v, %v; want integer %d", index, got, peekErr, expected)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after nested error = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if value.Kind != object.InvalidKind || value.Value != nil || value.Executable || value.Children != nil {
			t.Fatalf("execution backing slot %d retained reference after nested error: %#v", index, value)
		}
	}
	if context.ExecutionStack != previousStack {
		t.Fatal("context execution stack was not restored after nested Stopped error")
	}
	if got := previousStack.Len(); got != 1 {
		t.Fatalf("previous execution stack depth = %d, want 1", got)
	}
	if sentinel, peekErr := previousStack.Pop(); peekErr != nil || sentinel.Kind != object.IntegerKind || sentinel.Value != int64(700) {
		t.Fatalf("previous execution stack sentinel = %#v, %v", sentinel, peekErr)
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(11)},
	}}); err != nil {
		t.Fatalf("interpreter reuse after nested Stopped error: %v", err)
	}
	if got := context.OperandStack.Len(); got != 3 {
		t.Fatalf("operand depth after interpreter reuse = %d, want 3", got)
	}
	if result, peekErr := context.OperandStack.Peek(0); peekErr != nil || result.Kind != object.IntegerKind || result.Value != int64(11) {
		t.Fatalf("interpreter reuse result = %#v, %v; want 11", result, peekErr)
	}
	if context.ExecutionStack != previousStack {
		t.Fatal("context execution stack was not restored after interpreter reuse")
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after interpreter reuse = %d, want 0", got)
	}
}

func TestInterpreterSuccessfulExecutionRestoresCallerExecutionStack(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 32)
	if err != nil {
		t.Fatal(err)
	}
	callerStack, err := NewExecutionStack(2)
	if err != nil {
		t.Fatal(err)
	}
	sentinel := object.Object{Kind: object.IntegerKind, Value: int64(5930)}
	if err := callerStack.Push(sentinel); err != nil {
		t.Fatal(err)
	}
	context.ExecutionStack = callerStack

	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 8)
	if err != nil {
		t.Fatal(err)
	}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(5931)},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("successful execution: %v", err)
	}

	if context.ExecutionStack != callerStack {
		t.Fatal("context execution stack was not restored after successful execution")
	}
	if got := callerStack.Len(); got != 1 {
		t.Fatalf("caller execution stack depth = %d, want 1", got)
	}
	if got := callerStack.values[len(callerStack.values)-1]; got.Kind != sentinel.Kind || got.Value != sentinel.Value {
		t.Fatalf("caller execution stack sentinel = %#v; want %#v", got, sentinel)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("interpreter execution stack retained %d entries after success", got)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand stack depth = %d, want 1", got)
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != object.IntegerKind || got.Value != int64(5931) {
		t.Fatalf("successful execution result = %#v, %v; want 5931", got, peekErr)
	}
}

func TestInterpreterExecutionBudgetExhaustionCleansPendingWorkAndRestoresContext(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 2)
	if err != nil {
		t.Fatal(err)
	}
	callerStack, err := NewExecutionStack(2)
	if err != nil {
		t.Fatal(err)
	}
	sentinel := object.Object{Kind: object.IntegerKind, Value: int64(5940)}
	if err := callerStack.Push(sentinel); err != nil {
		t.Fatal(err)
	}
	context.ExecutionStack = callerStack

	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 8)
	if err != nil {
		t.Fatal(err)
	}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(5941)},
		{Kind: object.IntegerKind, Value: int64(5942)},
		{Kind: object.IntegerKind, Value: int64(5943)},
	}}
	if err := interpreter.Execute(program); !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("execution error = %v, want ErrExecutionLimit", err)
	}

	if got := context.Steps(); got != 2 {
		t.Fatalf("steps after exhaustion = %d, want 2", got)
	}
	if got := context.RemainingBudget(); got != 0 {
		t.Fatalf("remaining budget after exhaustion = %d, want 0", got)
	}
	if got := context.OperandStack.Len(); got != 2 {
		t.Fatalf("operand depth after exhaustion = %d, want 2", got)
	}
	for depth, want := range []int64{5942, 5941} {
		got, peekErr := context.OperandStack.Peek(depth)
		if peekErr != nil || got.Kind != object.IntegerKind || got.Value != want {
			t.Fatalf("operand at depth %d = %#v, %v; want %d", depth, got, peekErr, want)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack retained %d pending objects", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if value.Kind != object.InvalidKind || value.Value != nil || value.Children != nil || value.Executable {
			t.Fatalf("execution backing slot %d retained pending object: %#v", index, value)
		}
	}
	if context.ExecutionStack != callerStack {
		t.Fatal("caller execution stack was not restored after budget exhaustion")
	}
	if got := callerStack.Len(); got != 1 {
		t.Fatalf("caller execution stack depth = %d, want 1", got)
	}
	if got := callerStack.values[len(callerStack.values)-1]; got.Kind != sentinel.Kind || got.Value != sentinel.Value {
		t.Fatalf("caller execution stack sentinel = %#v; want %#v", got, sentinel)
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(5944)},
	}}); !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("execution after exhausted budget = %v, want ErrExecutionLimit", err)
	}
	if got := context.OperandStack.Len(); got != 2 {
		t.Fatalf("operand depth after repeated exhausted execution = %d, want 2", got)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after repeated exhausted execution = %d, want 0", got)
	}
	if context.ExecutionStack != callerStack {
		t.Fatal("caller execution stack was not restored after repeated exhausted execution")
	}
	if got := context.Steps(); got != 2 {
		t.Fatalf("steps after repeated exhausted execution = %d, want 2", got)
	}
}

func TestRepeatContinuationMarkerBudgetExhaustionDoesNotStartNextIteration(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 5)
	if err != nil {
		t.Fatal(err)
	}
	callerStack, err := NewExecutionStack(2)
	if err != nil {
		t.Fatal(err)
	}
	sentinel := object.Object{Kind: object.IntegerKind, Value: int64(5950)}
	if err := callerStack.Push(sentinel); err != nil {
		t.Fatal(err)
	}
	context.ExecutionStack = callerStack

	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 8)
	if err != nil {
		t.Fatal(err)
	}
	body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(5951)},
		{Kind: object.IntegerKind, Value: int64(5952)},
	}}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(3)},
		body,
		{Kind: object.NameKind, Value: "repeat", Executable: true},
	}}
	if err := interpreter.Execute(program); !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("Repeat execution error = %v, want ErrExecutionLimit", err)
	}

	// Two setup objects, the Repeat operator, and both body objects consume
	// the complete budget. The next Repeat marker cannot schedule iteration 2.
	if got := context.Steps(); got != 5 {
		t.Fatalf("steps after Repeat marker exhaustion = %d, want 5", got)
	}
	if got := context.RemainingBudget(); got != 0 {
		t.Fatalf("remaining budget = %d, want 0", got)
	}
	if got := context.OperandStack.Len(); got != 2 {
		t.Fatalf("operand depth = %d, want exactly one completed body iteration (2 values)", got)
	}
	for depth, want := range []int64{5952, 5951} {
		got, peekErr := context.OperandStack.Peek(depth)
		if peekErr != nil || got.Kind != object.IntegerKind || got.Value != want {
			t.Fatalf("operand at depth %d = %#v, %v; want %d", depth, got, peekErr, want)
		}
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack retained %d Repeat continuation entries", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained a Repeat marker or body object: %#v", index, value)
		}
	}
	if context.ExecutionStack != callerStack {
		t.Fatal("caller execution stack was not restored after Repeat marker exhaustion")
	}
	if got := callerStack.Len(); got != 1 {
		t.Fatalf("caller execution stack depth = %d, want 1", got)
	}
	if got := callerStack.values[len(callerStack.values)-1]; got.Kind != sentinel.Kind || got.Value != sentinel.Value {
		t.Fatalf("caller execution stack sentinel = %#v; want %#v", got, sentinel)
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(5953)},
	}}); !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("Execute after exhausted Repeat budget = %v, want ErrExecutionLimit", err)
	}
	if got := context.Steps(); got != 5 {
		t.Fatalf("steps after exhausted-budget reuse = %d, want 5", got)
	}
	if got := context.OperandStack.Len(); got != 2 {
		t.Fatalf("operand depth after exhausted-budget reuse = %d, want 2", got)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 || context.ExecutionStack != callerStack {
		t.Fatalf("execution cleanup after reuse: private depth %d, caller stack restored %t", got, context.ExecutionStack == callerStack)
	}
}

func TestLoopContinuationMarkerBudgetExhaustionDoesNotStartNextIteration(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 5)
	if err != nil {
		t.Fatal(err)
	}
	callerStack, err := NewExecutionStack(2)
	if err != nil {
		t.Fatal(err)
	}
	sentinel := object.Object{Kind: object.IntegerKind, Value: int64(5960)}
	if err := callerStack.Push(sentinel); err != nil {
		t.Fatal(err)
	}
	context.ExecutionStack = callerStack

	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 8)
	if err != nil {
		t.Fatal(err)
	}
	body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.NameKind, Value: "add", Executable: true},
	}}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(0)},
		body,
		{Kind: object.NameKind, Value: "loop", Executable: true},
	}}
	if err := interpreter.Execute(program); !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("Loop execution error = %v, want ErrExecutionLimit", err)
	}

	// The initial accumulator, procedure, Loop operator, and both body
	// objects consume all five steps. The Loop marker cannot schedule another
	// iteration, so the accumulator reflects exactly one completed iteration.
	if got := context.Steps(); got != 5 {
		t.Fatalf("steps after Loop marker exhaustion = %d, want 5", got)
	}
	if got := context.RemainingBudget(); got != 0 {
		t.Fatalf("remaining budget = %d, want 0", got)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand depth = %d, want one accumulator", got)
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != object.IntegerKind || got.Value != int64(1) {
		t.Fatalf("accumulator after one Loop iteration = %#v, %v; want 1", got, peekErr)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack retained %d Loop continuation entries", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained a Loop marker or body object: %#v", index, value)
		}
	}
	if context.ExecutionStack != callerStack {
		t.Fatal("caller execution stack was not restored after Loop marker exhaustion")
	}
	if got := callerStack.Len(); got != 1 {
		t.Fatalf("caller execution stack depth = %d, want 1", got)
	}
	if got := callerStack.values[len(callerStack.values)-1]; got.Kind != sentinel.Kind || got.Value != sentinel.Value {
		t.Fatalf("caller execution stack sentinel = %#v; want %#v", got, sentinel)
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(5961)},
	}}); !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("Execute after exhausted Loop budget = %v, want ErrExecutionLimit", err)
	}
	if got := context.Steps(); got != 5 {
		t.Fatalf("steps after exhausted-budget reuse = %d, want 5", got)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand depth after exhausted-budget reuse = %d, want 1", got)
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != object.IntegerKind || got.Value != int64(1) {
		t.Fatalf("accumulator after exhausted-budget reuse = %#v, %v; want 1", got, peekErr)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 || context.ExecutionStack != callerStack {
		t.Fatalf("execution cleanup after reuse: private depth %d, caller stack restored %t", got, context.ExecutionStack == callerStack)
	}
}

func TestNestedRepeatLoopBudgetExhaustionAbortsBothContinuations(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 8)
	if err != nil {
		t.Fatal(err)
	}
	callerStack, err := NewExecutionStack(2)
	if err != nil {
		t.Fatal(err)
	}
	sentinel := object.Object{Kind: object.IntegerKind, Value: int64(5970)}
	if err := callerStack.Push(sentinel); err != nil {
		t.Fatal(err)
	}
	context.ExecutionStack = callerStack

	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 8)
	if err != nil {
		t.Fatal(err)
	}
	innerLoopBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.NameKind, Value: "add", Executable: true},
	}}
	outerRepeatBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		innerLoopBody,
		{Kind: object.NameKind, Value: "loop", Executable: true},
	}}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(0)},
		{Kind: object.IntegerKind, Value: int64(2)},
		outerRepeatBody,
		{Kind: object.NameKind, Value: "repeat", Executable: true},
	}}
	if err := interpreter.Execute(program); !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("nested Repeat/Loop execution error = %v, want ErrExecutionLimit", err)
	}

	// Four outer setup objects and four inner Loop/body objects consume the
	// budget. The inner Loop continuation cannot schedule another iteration;
	// the enclosing Repeat continuation must not resume either.
	if got := context.Steps(); got != 8 {
		t.Fatalf("steps after nested Loop marker exhaustion = %d, want 8", got)
	}
	if got := context.RemainingBudget(); got != 0 {
		t.Fatalf("remaining budget = %d, want 0", got)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand depth = %d, want one accumulator", got)
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != object.IntegerKind || got.Value != int64(1) {
		t.Fatalf("accumulator after nested budget exhaustion = %#v, %v; want exactly one inner iteration (1)", got, peekErr)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack retained %d nested continuation entries", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained a nested marker or body object: %#v", index, value)
		}
	}
	if context.ExecutionStack != callerStack {
		t.Fatal("caller execution stack was not restored after nested budget exhaustion")
	}
	if got := callerStack.Len(); got != 1 {
		t.Fatalf("caller execution stack depth = %d, want 1", got)
	}
	if got := callerStack.values[len(callerStack.values)-1]; got.Kind != sentinel.Kind || got.Value != sentinel.Value {
		t.Fatalf("caller execution stack sentinel = %#v; want %#v", got, sentinel)
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(5971)},
	}}); !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("Execute after nested exhausted budget = %v, want ErrExecutionLimit", err)
	}
	if got := context.Steps(); got != 8 {
		t.Fatalf("steps after exhausted-budget reuse = %d, want 8", got)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand depth after exhausted-budget reuse = %d, want 1", got)
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != object.IntegerKind || got.Value != int64(1) {
		t.Fatalf("accumulator after exhausted-budget reuse = %#v, %v; want 1", got, peekErr)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 || context.ExecutionStack != callerStack {
		t.Fatalf("execution cleanup after reuse: private depth %d, caller stack restored %t", got, context.ExecutionStack == callerStack)
	}
}

func TestStoppedBudgetExhaustionBeforeStopDoesNotEmitResult(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 3)
	if err != nil {
		t.Fatal(err)
	}
	callerStack, err := NewExecutionStack(2)
	if err != nil {
		t.Fatal(err)
	}
	sentinel := object.Object{Kind: object.IntegerKind, Value: int64(5980)}
	if err := callerStack.Push(sentinel); err != nil {
		t.Fatal(err)
	}
	context.ExecutionStack = callerStack

	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 16)
	if err != nil {
		t.Fatal(err)
	}
	procedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(7)},
		{Kind: object.NameKind, Value: "stop", Executable: true},
		{Kind: object.IntegerKind, Value: int64(8)},
	}}
	program := &object.Program{Objects: []object.Object{
		procedure,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
	}}
	if err := interpreter.Execute(program); !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("Stopped execution error = %v, want ErrExecutionLimit", err)
	}

	// Procedure scheduling, the Stopped operator, and the first body literal
	// consume all three steps. The stop operator cannot run, so neither its
	// true result nor the Stopped marker's normal false result may be emitted.
	if got := context.Steps(); got != 3 {
		t.Fatalf("steps after Stopped budget exhaustion = %d, want 3", got)
	}
	if got := context.RemainingBudget(); got != 0 {
		t.Fatalf("remaining budget = %d, want 0", got)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand depth after Stopped budget exhaustion = %d, want only completed body value", got)
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != object.IntegerKind || got.Value != int64(7) {
		t.Fatalf("operand after Stopped budget exhaustion = %#v, %v; want integer 7 without a boolean result", got, peekErr)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack retained %d Stopped scope entries", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained a Stopped marker or body object: %#v", index, value)
		}
	}
	if context.ExecutionStack != callerStack {
		t.Fatal("caller execution stack was not restored after Stopped budget exhaustion")
	}
	if got := callerStack.Len(); got != 1 {
		t.Fatalf("caller execution stack depth = %d, want 1", got)
	}
	if got := callerStack.values[len(callerStack.values)-1]; got.Kind != sentinel.Kind || got.Value != sentinel.Value {
		t.Fatalf("caller execution stack sentinel = %#v; want %#v", got, sentinel)
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(5981)},
	}}); !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("Execute after exhausted Stopped budget = %v, want ErrExecutionLimit", err)
	}
	if got := context.Steps(); got != 3 {
		t.Fatalf("steps after exhausted-budget reuse = %d, want 3", got)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand depth after exhausted-budget reuse = %d, want 1", got)
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != object.IntegerKind || got.Value != int64(7) {
		t.Fatalf("operand after exhausted-budget reuse = %#v, %v; want 7", got, peekErr)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 || context.ExecutionStack != callerStack {
		t.Fatalf("execution cleanup after reuse: private depth %d, caller stack restored %t", got, context.ExecutionStack == callerStack)
	}
}

func TestMixedRepeatStoppedLoopBudgetExhaustionClearsAllScopes(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 10)
	if err != nil {
		t.Fatal(err)
	}
	callerStack, err := NewExecutionStack(2)
	if err != nil {
		t.Fatal(err)
	}
	sentinel := object.Object{Kind: object.IntegerKind, Value: int64(5990)}
	if err := callerStack.Push(sentinel); err != nil {
		t.Fatal(err)
	}
	context.ExecutionStack = callerStack

	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil {
		t.Fatal(err)
	}
	loopBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.NameKind, Value: "add", Executable: true},
	}}
	stoppedBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		loopBody,
		{Kind: object.NameKind, Value: "loop", Executable: true},
	}}
	repeatBody := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		stoppedBody,
		{Kind: object.NameKind, Value: "stopped", Executable: true},
	}}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(0)},
		{Kind: object.IntegerKind, Value: int64(2)},
		repeatBody,
		{Kind: object.NameKind, Value: "repeat", Executable: true},
	}}
	if err := interpreter.Execute(program); !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("mixed Repeat/Stopped/Loop execution error = %v, want ErrExecutionLimit", err)
	}

	// Ten steps complete Repeat/Stopped/Loop setup and one integer-add body.
	// The next iteration's integer literal cannot be dispatched, so the
	// accumulator remains at exactly one completed iteration.
	if got := context.Steps(); got != 10 {
		t.Fatalf("steps after mixed-scope exhaustion = %d, want 10", got)
	}
	if got := context.RemainingBudget(); got != 0 {
		t.Fatalf("remaining budget = %d, want 0", got)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand depth after mixed-scope exhaustion = %d, want one accumulator", got)
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != object.IntegerKind || got.Value != int64(1) {
		t.Fatalf("accumulator after mixed-scope exhaustion = %#v, %v; want exactly one completed iteration (1)", got, peekErr)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack retained %d mixed control-flow entries", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained a Repeat/Stopped/Loop marker or body object: %#v", index, value)
		}
	}
	if context.ExecutionStack != callerStack {
		t.Fatal("caller execution stack was not restored after mixed-scope exhaustion")
	}
	if got := callerStack.Len(); got != 1 {
		t.Fatalf("caller execution stack depth = %d, want 1", got)
	}
	if got := callerStack.values[len(callerStack.values)-1]; got.Kind != sentinel.Kind || got.Value != sentinel.Value {
		t.Fatalf("caller execution stack sentinel = %#v; want %#v", got, sentinel)
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(5991)},
	}}); !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("Execute after mixed-scope budget exhaustion = %v, want ErrExecutionLimit", err)
	}
	if got := context.Steps(); got != 10 {
		t.Fatalf("steps after exhausted-context reuse = %d, want 10 (the exhausted budget must not advance on reuse)", got)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand depth after exhausted-context reuse = %d, want 1", got)
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != object.IntegerKind || got.Value != int64(1) {
		t.Fatalf("accumulator after exhausted-context reuse = %#v, %v; want 1", got, peekErr)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 || context.ExecutionStack != callerStack {
		t.Fatalf("execution cleanup after reuse: private depth %d, caller stack restored %t", got, context.ExecutionStack == callerStack)
	}
}

func TestRepeatNormalCompletionAllowsInterpreterReuse(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 64)
	if err != nil {
		t.Fatal(err)
	}
	callerStack, err := NewExecutionStack(2)
	if err != nil {
		t.Fatal(err)
	}
	sentinel := object.Object{Kind: object.IntegerKind, Value: int64(6000)}
	if err := callerStack.Push(sentinel); err != nil {
		t.Fatal(err)
	}
	context.ExecutionStack = callerStack

	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 16)
	if err != nil {
		t.Fatal(err)
	}
	body := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.NameKind, Value: "add", Executable: true},
	}}
	firstProgram := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(0)},
		{Kind: object.IntegerKind, Value: int64(2)},
		body,
		{Kind: object.NameKind, Value: "repeat", Executable: true},
	}}
	if err := interpreter.Execute(firstProgram); err != nil {
		t.Fatalf("finite Repeat execution: %v", err)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand depth after Repeat = %d, want one accumulator and no control result", got)
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != object.IntegerKind || got.Value != int64(2) {
		t.Fatalf("accumulator after Repeat = %#v, %v; want 2", got, peekErr)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("execution stack after normal Repeat completion = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained completed Repeat state: %#v", index, value)
		}
	}
	if context.ExecutionStack != callerStack {
		t.Fatal("caller execution stack identity changed after normal Repeat completion")
	}
	if got := callerStack.values[len(callerStack.values)-1]; got.Kind != sentinel.Kind || got.Value != sentinel.Value {
		t.Fatalf("caller execution stack sentinel = %#v; want %#v", got, sentinel)
	}

	firstSteps := context.Steps()
	if firstSteps == 0 || firstSteps >= 64 {
		t.Fatalf("steps after first Execute = %d, budget = %d; want positive and below budget", firstSteps, 64)
	}
	secondProgram := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(99)},
	}}
	if err := interpreter.Execute(secondProgram); err != nil {
		t.Fatalf("second Execute on same interpreter/context: %v", err)
	}
	if got := context.OperandStack.Len(); got != 2 {
		t.Fatalf("operand depth after second Execute = %d, want 2", got)
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != object.IntegerKind || got.Value != int64(99) {
		t.Fatalf("new value after second Execute = %#v, %v; want 99 on top", got, peekErr)
	}
	if got, peekErr := context.OperandStack.Peek(1); peekErr != nil || got.Kind != object.IntegerKind || got.Value != int64(2) {
		t.Fatalf("prior accumulator after second Execute = %#v, %v; want 2 beneath new value", got, peekErr)
	}
	if context.Steps() <= firstSteps || context.RemainingBudget() <= 0 {
		t.Fatalf("budget accounting after reuse: steps %d (first %d), remaining %d", context.Steps(), firstSteps, context.RemainingBudget())
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 || context.ExecutionStack != callerStack {
		t.Fatalf("execution state after second Execute: private depth %d, caller stack restored %t", got, context.ExecutionStack == callerStack)
	}
	if got := callerStack.values[len(callerStack.values)-1]; got.Kind != sentinel.Kind || got.Value != sentinel.Value {
		t.Fatalf("caller sentinel after second Execute = %#v; want %#v", got, sentinel)
	}
}

func TestRecoverableOperatorErrorAllowsInterpreterReuse(t *testing.T) {
	operatorErr := errors.New("increment 601 deliberate recoverable operator failure")
	registry, err := NewStandardOperatorRegistryWithError()
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Register("increment-601-fail", func(*ExecutionContext) error {
		return operatorErr
	}); err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(8, 4, 40)
	if err != nil {
		t.Fatal(err)
	}
	callerStack, err := NewExecutionStack(2)
	if err != nil {
		t.Fatal(err)
	}
	sentinel := object.Object{Kind: object.IntegerKind, Value: int64(6010)}
	if err := callerStack.Push(sentinel); err != nil {
		t.Fatal(err)
	}
	context.ExecutionStack = callerStack
	interpreter, err := NewInterpreter(context, registry, 16)
	if err != nil {
		t.Fatal(err)
	}

	firstProgram := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(41)},
		{Kind: object.OperatorKind, Value: "increment-601-fail"},
	}}
	if err := interpreter.Execute(firstProgram); !errors.Is(err, operatorErr) {
		t.Fatalf("first Execute error = %v, want sentinel error %v", err, operatorErr)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand depth after operator error = %d, want preserved value 41", got)
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != object.IntegerKind || got.Value != int64(41) {
		t.Fatalf("operand after operator error = %#v, %v; want 41", got, peekErr)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("private execution stack after operator error = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained failed-program state: %#v", index, value)
		}
	}
	if context.ExecutionStack != callerStack {
		t.Fatal("caller execution stack identity was not restored after operator error")
	}
	if got := callerStack.values[len(callerStack.values)-1]; got.Kind != sentinel.Kind || got.Value != sentinel.Value {
		t.Fatalf("caller sentinel after operator error = %#v; want %#v", got, sentinel)
	}

	stepsAfterError := context.Steps()
	if stepsAfterError == 0 || stepsAfterError >= 40 {
		t.Fatalf("steps after operator error = %d; want positive and below budget 40", stepsAfterError)
	}
	secondProgram := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.OperatorKind, Value: "add"},
	}}
	if err := interpreter.Execute(secondProgram); err != nil {
		t.Fatalf("second Execute after recoverable operator error: %v", err)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand depth after recovery = %d, want 1", got)
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != object.IntegerKind || got.Value != int64(42) {
		t.Fatalf("operand after recovery = %#v, %v; want 42", got, peekErr)
	}
	if context.Steps() <= stepsAfterError || context.RemainingBudget() <= 0 {
		t.Fatalf("budget accounting after recovery: steps %d (before %d), remaining %d", context.Steps(), stepsAfterError, context.RemainingBudget())
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 || context.ExecutionStack != callerStack {
		t.Fatalf("execution state after recovery: private depth %d, caller stack restored %t", got, context.ExecutionStack == callerStack)
	}
	if got := callerStack.values[len(callerStack.values)-1]; got.Kind != sentinel.Kind || got.Value != sentinel.Value {
		t.Fatalf("caller sentinel after recovery = %#v; want %#v", got, sentinel)
	}
}

func TestStoppedExactBudgetCompletionRejectsSubsequentWork(t *testing.T) {
	const budget = uint64(3)
	context, err := NewExecutionContext(8, 4, budget)
	if err != nil {
		t.Fatal(err)
	}
	callerStack, err := NewExecutionStack(2)
	if err != nil {
		t.Fatal(err)
	}
	sentinel := object.Object{Kind: object.IntegerKind, Value: int64(6020)}
	if err := callerStack.Push(sentinel); err != nil {
		t.Fatal(err)
	}
	context.ExecutionStack = callerStack
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 8)
	if err != nil {
		t.Fatal(err)
	}

	stoppedProgram := &object.Program{Objects: []object.Object{
		{Kind: object.ProcedureKind},
		{Kind: object.NameKind, Value: "stopped", Executable: true},
	}}
	if err := interpreter.Execute(stoppedProgram); err != nil {
		t.Fatalf("Stopped completion at exact budget: %v", err)
	}
	if got := context.Steps(); got != budget {
		t.Fatalf("steps after exact-budget Stopped completion = %d, want %d", got, budget)
	}
	if got := context.RemainingBudget(); got != 0 {
		t.Fatalf("remaining budget after exact completion = %d, want 0", got)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand depth after Stopped completion = %d, want one false result", got)
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != object.BooleanKind || got.Value != false {
		t.Fatalf("Stopped completion result = %#v, %v; want false", got, peekErr)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("private execution stack after exact completion = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained completed scope: %#v", index, value)
		}
	}
	if context.ExecutionStack != callerStack {
		t.Fatal("caller execution stack identity was not restored after exact completion")
	}
	if got := callerStack.values[len(callerStack.values)-1]; got.Kind != sentinel.Kind || got.Value != sentinel.Value {
		t.Fatalf("caller sentinel after exact completion = %#v; want %#v", got, sentinel)
	}

	stepsAtBoundary := context.Steps()
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(6021)},
	}}); !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("Execute after exact-budget completion = %v, want ErrExecutionLimit", err)
	}
	if context.Steps() != stepsAtBoundary || context.RemainingBudget() != 0 {
		t.Fatalf("budget changed after rejected Execute: steps %d (before %d), remaining %d", context.Steps(), stepsAtBoundary, context.RemainingBudget())
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("rejected Execute changed operand depth to %d, want preserved false result only", got)
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != object.BooleanKind || got.Value != false {
		t.Fatalf("operand after rejected Execute = %#v, %v; want preserved false result", got, peekErr)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 || context.ExecutionStack != callerStack {
		t.Fatalf("execution state after rejected Execute: private depth %d, caller stack restored %t", got, context.ExecutionStack == callerStack)
	}
}

func TestStoppedCompletionStackOverflowPreservesOperandsAndCleansExecutionState(t *testing.T) {
	const budget = uint64(4)
	context, err := NewExecutionContext(1, 4, budget)
	if err != nil {
		t.Fatal(err)
	}
	callerStack, err := NewExecutionStack(2)
	if err != nil {
		t.Fatal(err)
	}
	sentinel := object.Object{Kind: object.IntegerKind, Value: int64(6031)}
	if err := callerStack.Push(sentinel); err != nil {
		t.Fatal(err)
	}
	context.ExecutionStack = callerStack

	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 8)
	if err != nil {
		t.Fatal(err)
	}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.ProcedureKind, Children: []object.Object{
			{Kind: object.IntegerKind, Value: int64(6030)},
		}},
		{Kind: object.NameKind, Value: "stopped", Executable: true},
	}}
	if err := interpreter.Execute(program); !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("Stopped completion with full operand stack = %v, want ErrStackOverflow", err)
	}
	if got := context.Steps(); got != budget {
		t.Fatalf("steps after failed Stopped completion = %d, want exact budget %d", got, budget)
	}
	if got := context.RemainingBudget(); got != 0 {
		t.Fatalf("remaining budget after failed completion = %d, want 0", got)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand depth after failed completion = %d, want body value preserved after completion overflow", got)
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != object.IntegerKind || got.Value != int64(6030) {
		t.Fatalf("operand after failed Stopped completion = %#v, %v; want body integer 6030", got, peekErr)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("private execution stack after failed completion = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained failed Stopped marker/body: %#v", index, value)
		}
	}
	if context.ExecutionStack != callerStack {
		t.Fatal("caller execution stack identity was not restored after failed completion")
	}
	if got := callerStack.Len(); got != 1 {
		t.Fatalf("caller execution stack depth = %d, want 1", got)
	}
	if got := callerStack.values[len(callerStack.values)-1]; got.Kind != sentinel.Kind || got.Value != sentinel.Value {
		t.Fatalf("caller execution stack sentinel = %#v; want %#v", got, sentinel)
	}
}

func TestControlScopeSchedulingOverflowPreservesPendingExecutionWork(t *testing.T) {
	tests := []struct {
		name     string
		operator string
		operands []object.Object
	}{
		{
			name:     "repeat",
			operator: "repeat",
			operands: []object.Object{
				{Kind: object.IntegerKind, Value: int64(1)},
				{Kind: object.ProcedureKind, Children: []object.Object{
					{Kind: object.IntegerKind, Value: int64(41)},
				}},
			},
		},
		{
			name:     "loop",
			operator: "loop",
			operands: []object.Object{
				{Kind: object.ProcedureKind, Children: []object.Object{
					{Kind: object.IntegerKind, Value: int64(42)},
				}},
			},
		},
		{
			name:     "stopped",
			operator: "stopped",
			operands: []object.Object{
				{Kind: object.ProcedureKind, Children: []object.Object{
					{Kind: object.IntegerKind, Value: int64(43)},
				}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			context, err := NewExecutionContext(8, 4, 32)
			if err != nil {
				t.Fatal(err)
			}
			execution, err := NewExecutionStack(2)
			if err != nil {
				t.Fatal(err)
			}
			sentinel := object.Object{Kind: object.IntegerKind, Value: int64(6040)}
			if err := execution.Push(sentinel); err != nil {
				t.Fatal(err)
			}
			context.ExecutionStack = execution

			for _, operand := range tt.operands {
				if err := context.OperandStack.Push(operand); err != nil {
					t.Fatal(err)
				}
			}
			beforeOperands := append([]object.Object(nil), context.OperandStack.values...)
			beforeExecution := append([]object.Object(nil), execution.values...)
			beforeBacking := execution.values[:cap(execution.values)]

			err = NewStandardOperatorRegistry().Execute(tt.operator, context)
			if !errors.Is(err, ErrStackOverflow) {
				t.Fatalf("%s error = %v, want ErrStackOverflow", tt.operator, err)
			}
			if !reflect.DeepEqual(context.OperandStack.values, beforeOperands) {
				t.Fatalf("%s changed operands on scheduling failure: got %#v, want %#v", tt.operator, context.OperandStack.values, beforeOperands)
			}
			if !reflect.DeepEqual(execution.values, beforeExecution) {
				t.Fatalf("%s changed pending execution work: got %#v, want %#v", tt.operator, execution.values, beforeExecution)
			}
			if got := execution.Len(); got != 1 {
				t.Fatalf("%s execution depth = %d, want existing sentinel only", tt.operator, got)
			}
			if got := beforeBacking[0]; got.Kind != sentinel.Kind || got.Value != sentinel.Value {
				t.Fatalf("%s changed pending sentinel: %#v", tt.operator, got)
			}
			if got := beforeBacking[1]; !reflect.DeepEqual(got, object.Object{}) {
				t.Fatalf("%s wrote into unused execution slot: %#v", tt.operator, got)
			}
		})
	}
}

func TestPushProcedureScopeSnapshotsMarkerMetadata(t *testing.T) {
	stack, err := NewExecutionStack(4)
	if err != nil {
		t.Fatal(err)
	}
	procedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{
		{Kind: object.IntegerKind, Value: int64(6051)},
	}}
	marker := &executionMarker{
		kind:      markerRepeat,
		procedure: procedure,
		remaining: 3,
	}
	if err := stack.pushProcedureScope(marker); err != nil {
		t.Fatalf("pushProcedureScope: %v", err)
	}

	// Mutating the caller-owned marker after scheduling must not rewrite the
	// control metadata already queued for execution.
	marker.kind = markerLoop
	marker.remaining = 99

	body, err := stack.Pop()
	if err != nil || body.Kind != object.IntegerKind || body.Value != int64(6051) {
		t.Fatalf("scheduled procedure body = %#v, %v; want integer 6051", body, err)
	}
	queued, err := stack.Pop()
	if err != nil {
		t.Fatalf("pop scheduled marker: %v", err)
	}
	queuedMarker, ok := queued.Value.(*executionMarker)
	if queued.Kind != object.InvalidKind || !ok || queuedMarker == nil {
		t.Fatalf("queued marker = %#v; want a valid execution marker", queued)
	}
	if queuedMarker == marker {
		t.Fatal("queued marker retained caller-owned marker pointer")
	}
	if queuedMarker.kind != markerRepeat || queuedMarker.remaining != 3 {
		t.Fatalf("queued marker metadata = kind %d, remaining %d; want Repeat/3", queuedMarker.kind, queuedMarker.remaining)
	}
	if len(queuedMarker.procedure.Children) != 1 || &queuedMarker.procedure.Children[0] != &procedure.Children[0] {
		t.Fatal("queued marker detached procedure children; procedure snapshot semantics changed")
	}
	if got := stack.Len(); got != 0 {
		t.Fatalf("execution stack depth after pop = %d, want 0", got)
	}
}

func TestPanickingOperatorClearsPendingWorkAndAllowsInterpreterReuse(t *testing.T) {
	registry, err := NewStandardOperatorRegistryWithError()
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Register("increment-606-panic", func(*ExecutionContext) error {
		panic("increment 606 deliberate callback panic")
	}); err != nil {
		t.Fatal(err)
	}
	context, err := NewExecutionContext(8, 4, 40)
	if err != nil {
		t.Fatal(err)
	}
	callerStack, err := NewExecutionStack(2)
	if err != nil {
		t.Fatal(err)
	}
	sentinel := object.Object{Kind: object.IntegerKind, Value: int64(6060)}
	if err := callerStack.Push(sentinel); err != nil {
		t.Fatal(err)
	}
	context.ExecutionStack = callerStack
	interpreter, err := NewInterpreter(context, registry, 16)
	if err != nil {
		t.Fatal(err)
	}

	firstProgram := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(41)},
		{Kind: object.OperatorKind, Value: "increment-606-panic"},
		{Kind: object.IntegerKind, Value: int64(99)},
	}}
	err = interpreter.Execute(firstProgram)
	if err == nil || !strings.Contains(err.Error(), `operator increment-606-panic: vm: operator "increment-606-panic" panicked: increment 606 deliberate callback panic`) {
		t.Fatalf("Execute error = %v; want contextualized callback panic", err)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand depth after callback panic = %d, want preserved value 41", got)
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != object.IntegerKind || got.Value != int64(41) {
		t.Fatalf("operand after callback panic = %#v, %v; want 41", got, peekErr)
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 {
		t.Fatalf("private execution stack after callback panic = %d, want 0", got)
	}
	for index, value := range interpreter.ExecutionStack.values[:cap(interpreter.ExecutionStack.values)] {
		if !reflect.DeepEqual(value, object.Object{}) {
			t.Fatalf("execution backing slot %d retained pending work after panic: %#v", index, value)
		}
	}
	if context.ExecutionStack != callerStack {
		t.Fatal("caller execution stack identity was not restored after callback panic")
	}
	if got := callerStack.values[len(callerStack.values)-1]; got.Kind != sentinel.Kind || got.Value != sentinel.Value {
		t.Fatalf("caller sentinel after callback panic = %#v; want %#v", got, sentinel)
	}

	stepsAfterPanic := context.Steps()
	secondProgram := &object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(1)},
		{Kind: object.OperatorKind, Value: "add"},
	}}
	if err := interpreter.Execute(secondProgram); err != nil {
		t.Fatalf("second Execute after callback panic: %v", err)
	}
	if got := context.OperandStack.Len(); got != 1 {
		t.Fatalf("operand depth after recovery = %d, want 1", got)
	}
	if got, peekErr := context.OperandStack.Peek(0); peekErr != nil || got.Kind != object.IntegerKind || got.Value != int64(42) {
		t.Fatalf("operand after recovery = %#v, %v; want 42", got, peekErr)
	}
	if context.Steps() <= stepsAfterPanic || context.RemainingBudget() <= 0 {
		t.Fatalf("budget accounting after recovery: steps %d (before %d), remaining %d", context.Steps(), stepsAfterPanic, context.RemainingBudget())
	}
	if got := interpreter.ExecutionStack.Len(); got != 0 || context.ExecutionStack != callerStack {
		t.Fatalf("execution state after recovery: private depth %d, caller stack restored %t", got, context.ExecutionStack == callerStack)
	}
	if got := callerStack.values[len(callerStack.values)-1]; got.Kind != sentinel.Kind || got.Value != sentinel.Value {
		t.Fatalf("caller sentinel after recovery = %#v; want %#v", got, sentinel)
	}
}

func TestExecuteRestoresOriginalDictionaryStackAfterCompoundPanicMutation(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 40)
	if err != nil {
		t.Fatal(err)
	}
	registry := NewStandardOperatorRegistry()
	interpreter, err := NewInterpreter(context, registry, 16)
	if err != nil {
		t.Fatal(err)
	}
	originalStack := context.DictionaryStack
	originalEntries := append([]*object.Dictionary(nil), originalStack.values...)
	originalExecutionStack := context.ExecutionStack
	temporary, err := object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	replacementStack, err := NewDictionaryStack(2)
	if err != nil {
		t.Fatal(err)
	}
	replacementDictionary, err := object.NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := replacementStack.Push(replacementDictionary); err != nil {
		t.Fatal(err)
	}

	if err := registry.Register("increment-607-compound-dictionary-panic", func(active *ExecutionContext) error {
		if active.DictionaryStack != originalStack {
			return fmt.Errorf("callback received unexpected dictionary stack")
		}
		if _, err := originalStack.Pop(); err != nil {
			return err
		}
		if err := originalStack.Push(temporary); err != nil {
			return err
		}
		active.DictionaryStack = replacementStack
		panic("increment-607-compound-mutation-panic")
	}); err != nil {
		t.Fatal(err)
	}

	executeErr := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.OperatorKind, Value: "increment-607-compound-dictionary-panic"},
	}})
	if executeErr == nil || !strings.Contains(executeErr.Error(), "panicked: increment-607-compound-mutation-panic") {
		t.Fatalf("Execute error = %v, want the callback panic to remain the primary error", executeErr)
	}
	if context.DictionaryStack != originalStack {
		t.Fatal("original dictionary stack pointer was not restored")
	}
	if context.ExecutionStack != originalExecutionStack {
		t.Fatal("original context execution stack pointer was not restored")
	}
	if !reflect.DeepEqual(originalStack.values, originalEntries) {
		t.Fatalf("original dictionary entries after rollback = %#v, want %#v", originalStack.values, originalEntries)
	}
	for index := len(originalStack.values); index < cap(originalStack.values); index++ {
		if originalStack.values[:cap(originalStack.values)][index] != nil {
			t.Fatalf("original dictionary backing slot %d retained a rolled-back reference: %p", index, originalStack.values[:cap(originalStack.values)][index])
		}
	}
	for index, dictionary := range originalEntries {
		if originalStack.values[index] != dictionary {
			t.Fatalf("original dictionary entry %d = %p, want %p", index, originalStack.values[index], dictionary)
		}
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("private execution stack retained %d objects after panic", interpreter.ExecutionStack.Len())
	}
	if context.executionGuard.isActive() {
		t.Fatal("execution guard remained active after panic")
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(607)},
	}}); err != nil {
		t.Fatalf("interpreter reuse after compound dictionary panic: %v", err)
	}
	if got, err := context.OperandStack.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(607) {
		t.Fatalf("reused execution result = %#v, %v; want 607", got, err)
	}
	if context.DictionaryStack != originalStack || !reflect.DeepEqual(originalStack.values, originalEntries) {
		t.Fatal("dictionary stack identity or contents changed during interpreter reuse")
	}
}

func TestExecuteRejectsConcurrentCallOnSameInterpreterWithoutClearingActiveWork(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 32)
	if err != nil {
		t.Fatal(err)
	}
	registry := NewOperatorRegistry()
	entered := make(chan struct{})
	release := make(chan struct{})
	if err := registry.Register("increment-608-block-same-interpreter", func(*ExecutionContext) error {
		close(entered)
		<-release
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}

	firstDone := make(chan error, 1)
	go func() {
		firstDone <- interpreter.Execute(&object.Program{Objects: []object.Object{
			{Kind: object.OperatorKind, Value: "increment-608-block-same-interpreter"},
			{Kind: object.IntegerKind, Value: int64(608)},
		}})
	}()
	<-entered

	if got := interpreter.ExecutionStack.Len(); got != 1 {
		close(release)
		t.Fatalf("active execution stack depth = %d, want one pending object", got)
	}
	pending := interpreter.ExecutionStack.values[0]
	if pending.Kind != object.IntegerKind || pending.Value != int64(608) {
		close(release)
		t.Fatalf("pending object before rejected call = %#v, want integer 608", pending)
	}

	secondErr := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(999)},
	}})
	if secondErr == nil || secondErr.Error() != "vm: execution already in progress" {
		close(release)
		t.Fatalf("concurrent same-interpreter Execute error = %v, want execution-in-progress error", secondErr)
	}
	if got := interpreter.ExecutionStack.Len(); got != 1 {
		close(release)
		t.Fatalf("active execution stack depth after rejected call = %d, want 1", got)
	}
	if got := interpreter.ExecutionStack.values[0]; got.Kind != pending.Kind || got.Value != pending.Value {
		close(release)
		t.Fatalf("pending object changed after rejected call: %#v, want %#v", got, pending)
	}
	if context.OperandStack.Len() != 0 {
		close(release)
		t.Fatalf("rejected concurrent call modified operand stack: depth %d", context.OperandStack.Len())
	}

	close(release)
	if err := <-firstDone; err != nil {
		t.Fatalf("first Execute: %v", err)
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("execution stack retained %d objects after completion", interpreter.ExecutionStack.Len())
	}
	if got, err := context.OperandStack.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(608) {
		t.Fatalf("first execution result = %#v, %v; want 608", got, err)
	}
	if context.executionGuard.isActive() {
		t.Fatal("execution guard remained active after first execution")
	}

	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.IntegerKind, Value: int64(609)},
	}}); err != nil {
		t.Fatalf("same interpreter reuse after rejected concurrent call: %v", err)
	}
	if got, err := context.OperandStack.Pop(); err != nil || got.Kind != object.IntegerKind || got.Value != int64(609) {
		t.Fatalf("reused execution result = %#v, %v; want 609", got, err)
	}
}

func TestOperatorRegistryConcurrentRegistrationAndReaders(t *testing.T) {
	registry := NewOperatorRegistry()
	if err := registry.Register("stable_reader_operator", func(*ExecutionContext) error { return nil }); err != nil {
		t.Fatal(err)
	}

	const writers = 24
	const readers = 8
	start := make(chan struct{})
	var wg sync.WaitGroup
	var winners int
	var winnerMu sync.Mutex
	for i := 0; i < writers; i++ {
		i := i
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			err := registry.Register("racing_operator", func(c *ExecutionContext) error {
				return c.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(i)})
			})
			if err == nil {
				winnerMu.Lock()
				winners++
				winnerMu.Unlock()
			} else if err.Error() != `vm: operator "racing_operator" already registered` {
				t.Errorf("concurrent Register returned unexpected error: %v", err)
			}
		}()
	}
	for i := 0; i < readers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for j := 0; j < 100; j++ {
				if !registry.Has("stable_reader_operator") {
					t.Error("stable operator disappeared during concurrent registration")
					return
				}
				names := registry.Names()
				if !sort.StringsAreSorted(names) {
					t.Errorf("Names returned unsorted values: %v", names)
					return
				}
				context, err := NewExecutionContext(2, 1, 4)
				if err != nil {
					t.Errorf("create reader context: %v", err)
					return
				}
				if err := registry.Execute("stable_reader_operator", context); err != nil {
					t.Errorf("execute stable operator during concurrent registration: %v", err)
					return
				}
			}
		}()
	}
	close(start)
	wg.Wait()

	winnerMu.Lock()
	gotWinners := winners
	winnerMu.Unlock()
	if gotWinners != 1 {
		t.Fatalf("successful registrations = %d, want exactly one", gotWinners)
	}
	if !registry.Has("racing_operator") {
		t.Fatal("winning operator is absent")
	}
	names := registry.Names()
	if !sort.StringsAreSorted(names) {
		t.Fatalf("final Names are not sorted: %v", names)
	}
	count := 0
	for _, name := range names {
		if name == "racing_operator" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("racing_operator appears %d times in Names, want one", count)
	}

	context, err := NewExecutionContext(2, 1, 4)
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("racing_operator", context); err != nil {
		t.Fatalf("execute winning operator: %v", err)
	}
	got, err := context.OperandStack.Pop()
	if err != nil || got.Kind != object.IntegerKind {
		t.Fatalf("winning operator result = %#v, %v; want integer", got, err)
	}
	if value, ok := got.Value.(int64); !ok || value < 0 || value >= writers {
		t.Fatalf("winning operator value = %#v, want writer index in [0,%d)", got.Value, writers)
	}
	if err := registry.Register("racing_operator", func(*ExecutionContext) error {
		return errors.New("duplicate replaced winner")
	}); err == nil {
		t.Fatal("duplicate registration unexpectedly succeeded")
	}
	context, err = NewExecutionContext(2, 1, 4)
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("racing_operator", context); err != nil {
		t.Fatalf("execute winner after rejected duplicate: %v", err)
	}
}

func TestOperatorRegistryReentrantCallbackAndPanicSideEffects(t *testing.T) {
	registry := NewOperatorRegistry()
	context, err := NewExecutionContext(4, 2, 8)
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Register("reentrant_outer", func(c *ExecutionContext) error {
		if !registry.Has("reentrant_outer") {
			return errors.New("outer operator missing during callback")
		}
		names := registry.Names()
		if !sort.StringsAreSorted(names) {
			return fmt.Errorf("registry Names is not sorted during callback: %v", names)
		}
		if err := registry.Register("reentrant_inner", func(inner *ExecutionContext) error {
			return inner.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(610)})
		}); err != nil {
			return err
		}
		if err := registry.Execute("reentrant_inner", c); err != nil {
			return fmt.Errorf("nested registry Execute: %w", err)
		}
		panic("outer callback panic after nested registration")
	}); err != nil {
		t.Fatal(err)
	}

	err = registry.Execute("reentrant_outer", context)
	if err == nil || err.Error() != `vm: operator "reentrant_outer" panicked: outer callback panic after nested registration` {
		t.Fatalf("outer Execute error = %v, want recovered callback panic", err)
	}
	if context.Steps() != 2 {
		t.Fatalf("steps after outer and nested execution = %d, want 2", context.Steps())
	}
	if !registry.Has("reentrant_inner") {
		t.Fatal("operator registered before callback panic was rolled back")
	}
	got, err := context.OperandStack.Pop()
	if err != nil || got.Kind != object.IntegerKind || got.Value != int64(610) {
		t.Fatalf("nested operator result after outer panic = %#v, %v; want integer 610", got, err)
	}

	// The registry remains usable after a callback panic, and the registration
	// performed before the panic remains available for later dispatch.
	if err := registry.Execute("reentrant_inner", context); err != nil {
		t.Fatalf("execute retained nested operator after panic: %v", err)
	}
	got, err = context.OperandStack.Pop()
	if err != nil || got.Kind != object.IntegerKind || got.Value != int64(610) {
		t.Fatalf("retained operator result = %#v, %v; want integer 610", got, err)
	}
	if context.Steps() != 3 {
		t.Fatalf("steps after retained operator execution = %d, want 3", context.Steps())
	}
}

func TestZeroValueOperatorRegistryConcurrentInitializationAndReuse(t *testing.T) {
	var registry OperatorRegistry

	const writers = 24
	const readers = 6
	start := make(chan struct{})
	var wg sync.WaitGroup
	var winners int
	var winnerMu sync.Mutex

	for i := 0; i < writers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			err := registry.Register("zero_value_first_operator", func(*ExecutionContext) error {
				return nil
			})
			if err == nil {
				winnerMu.Lock()
				winners++
				winnerMu.Unlock()
			} else if err.Error() != `vm: operator "zero_value_first_operator" already registered` {
				t.Errorf("zero-value concurrent Register returned unexpected error: %v", err)
			}
		}()
	}
	for i := 0; i < readers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			for j := 0; j < 100; j++ {
				// Before the first writer initializes the map, Has may return
				// false. Both states are valid; neither may panic or race.
				_ = registry.Has("zero_value_first_operator")
				names := registry.Names()
				if !sort.StringsAreSorted(names) {
					t.Errorf("zero-value Names returned unsorted values: %v", names)
					return
				}
			}
		}()
	}
	close(start)
	wg.Wait()

	winnerMu.Lock()
	gotWinners := winners
	winnerMu.Unlock()
	if gotWinners != 1 {
		t.Fatalf("successful first registrations = %d, want exactly one", gotWinners)
	}
	if !registry.Has("zero_value_first_operator") {
		t.Fatal("zero-value registry did not retain the winning registration")
	}
	names := registry.Names()
	if len(names) != 1 || names[0] != "zero_value_first_operator" {
		t.Fatalf("zero-value registry Names = %v, want exactly the registered name", names)
	}

	if err := registry.Register("zero_value_panicking_operator", func(*ExecutionContext) error {
		panic("zero-value registry panic")
	}); err != nil {
		t.Fatalf("register panic probe: %v", err)
	}
	context, err := NewExecutionContext(2, 1, 4)
	if err != nil {
		t.Fatal(err)
	}
	if err := registry.Execute("zero_value_panicking_operator", context); err == nil ||
		err.Error() != `vm: operator "zero_value_panicking_operator" panicked: zero-value registry panic` {
		t.Fatalf("zero-value registry panic error = %v", err)
	}

	if err := registry.Register("zero_value_after_panic", func(c *ExecutionContext) error {
		return c.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(611)})
	}); err != nil {
		t.Fatalf("register after panic: %v", err)
	}
	if err := registry.Execute("zero_value_after_panic", context); err != nil {
		t.Fatalf("execute after panic: %v", err)
	}
	got, err := context.OperandStack.Pop()
	if err != nil || got.Kind != object.IntegerKind || got.Value != int64(611) {
		t.Fatalf("zero-value registry result after panic = %#v, %v; want integer 611", got, err)
	}
}

func TestOperatorRegistryConcurrentStressAndCallbackErrorIsolation(t *testing.T) {
	registry := NewOperatorRegistry()
	const workers = 16
	const iterations = 24
	start := make(chan struct{})
	var wg sync.WaitGroup

	for worker := 0; worker < workers; worker++ {
		worker := worker
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start

			errorName := fmt.Sprintf("stress-error-612-%02d", worker)
			successName := fmt.Sprintf("stress-success-612-%02d", worker)
			callbackErr := fmt.Errorf("stress callback error %d", worker)
			if err := registry.Register(errorName, func(*ExecutionContext) error {
				return callbackErr
			}); err != nil {
				t.Errorf("Register(%q): %v", errorName, err)
				return
			}
			if err := registry.Register(successName, func(c *ExecutionContext) error {
				return c.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(worker)})
			}); err != nil {
				t.Errorf("Register(%q): %v", successName, err)
				return
			}

			context, err := NewExecutionContext(2, 1, iterations*2+1)
			if err != nil {
				t.Errorf("NewExecutionContext: %v", err)
				return
			}
			for iteration := 0; iteration < iterations; iteration++ {
				if !registry.Has(errorName) || !registry.Has(successName) {
					t.Errorf("worker %d lost its registered operators at iteration %d", worker, iteration)
					return
				}
				names := registry.Names()
				if !sort.StringsAreSorted(names) {
					t.Errorf("worker %d observed unsorted registry names", worker)
					return
				}

				if err := registry.Execute(errorName, context); !errors.Is(err, callbackErr) {
					t.Errorf("worker %d callback error = %v, want identity %v", worker, err, callbackErr)
					return
				}
				if got := context.Steps(); got != uint64((iteration+1)*2-1) {
					t.Errorf("worker %d steps after error = %d, want %d", worker, got, (iteration+1)*2-1)
					return
				}

				if err := registry.Execute(successName, context); err != nil {
					t.Errorf("worker %d successful dispatch after callback error: %v", worker, err)
					return
				}
				got, err := context.OperandStack.Pop()
				if err != nil || got.Kind != object.IntegerKind || got.Value != int64(worker) {
					t.Errorf("worker %d result = %#v, %v; want integer %d", worker, got, err, worker)
					return
				}
				if gotSteps := context.Steps(); gotSteps != uint64((iteration+1)*2) {
					t.Errorf("worker %d steps after recovery = %d, want %d", worker, gotSteps, (iteration+1)*2)
					return
				}
			}
		}()
	}
	close(start)
	wg.Wait()

	names := registry.Names()
	wantCount := workers * 2
	if len(names) != wantCount {
		t.Fatalf("registered stress operators = %d, want %d", len(names), wantCount)
	}
	if !sort.StringsAreSorted(names) {
		t.Fatalf("final registry names are not sorted: %v", names)
	}
	for worker := 0; worker < workers; worker++ {
		for _, suffix := range []string{"error", "success"} {
			name := fmt.Sprintf("stress-%s-612-%02d", suffix, worker)
			if !registry.Has(name) {
				t.Errorf("final registry is missing %q", name)
			}
		}
	}
}

func TestOperatorRegistryNamesReturnsDetachedSortedSnapshot(t *testing.T) {
	registry := NewOperatorRegistry()
	for _, name := range []string{"zeta", "alpha", "middle"} {
		if err := registry.Register(name, func(*ExecutionContext) error { return nil }); err != nil {
			t.Fatalf("register %q: %v", name, err)
		}
	}

	snapshot := registry.Names()
	want := []string{"alpha", "middle", "zeta"}
	if !reflect.DeepEqual(snapshot, want) {
		t.Fatalf("initial Names() = %v, want %v", snapshot, want)
	}

	// Names returns caller-owned storage. Mutating the snapshot must not
	// corrupt the registry or change subsequent enumerations.
	snapshot[0] = "corrupted"
	snapshot[1] = "also-corrupted"
	snapshot = snapshot[:1]

	for _, name := range want {
		if !registry.Has(name) {
			t.Errorf("registry lost %q after caller mutated Names snapshot", name)
		}
	}
	if registry.Has("corrupted") || registry.Has("also-corrupted") {
		t.Fatal("caller mutation of Names snapshot changed registry membership")
	}

	fresh := registry.Names()
	if !reflect.DeepEqual(fresh, want) {
		t.Fatalf("fresh Names() after snapshot mutation = %v, want %v", fresh, want)
	}
}

func TestExecutionContextRejectedTicksPreserveBudgetAccounting(t *testing.T) {
	tests := []struct {
		name   string
		budget uint64
		ticks  uint64
	}{
		{name: "zero budget", budget: 0},
		{name: "exhausted budget", budget: 1, ticks: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			context, err := NewExecutionContext(1, 1, tt.budget)
			if err != nil {
				t.Fatalf("NewExecutionContext: %v", err)
			}
			for i := uint64(0); i < tt.ticks; i++ {
				if err := context.Tick(); err != nil {
					t.Fatalf("Tick %d before exhaustion: %v", i+1, err)
				}
			}

			wantSteps := tt.ticks
			wantRemaining := tt.budget - tt.ticks
			for attempt := 0; attempt < 3; attempt++ {
				if err := context.Tick(); !errors.Is(err, ErrExecutionLimit) {
					t.Fatalf("rejected Tick %d error = %v, want ErrExecutionLimit", attempt+1, err)
				}
				if got := context.Steps(); got != wantSteps {
					t.Errorf("Steps after rejected Tick %d = %d, want unchanged %d", attempt+1, got, wantSteps)
				}
				if got := context.RemainingBudget(); got != wantRemaining {
					t.Errorf("RemainingBudget after rejected Tick %d = %d, want unchanged %d", attempt+1, got, wantRemaining)
				}
			}
		})
	}
}

func TestExecutionContextBudgetUint64MaximumBoundary(t *testing.T) {
	const maxUint64 = ^uint64(0)
	context, err := NewExecutionContext(1, 1, maxUint64)
	if err != nil {
		t.Fatalf("NewExecutionContext: %v", err)
	}

	// Place the context immediately before its final permitted step. This
	// exercises the integer boundary without iterating an impractical number
	// of times.
	context.steps = maxUint64 - 1
	if got := context.Steps(); got != maxUint64-1 {
		t.Fatalf("initial Steps = %d, want %d", got, maxUint64-1)
	}
	if got := context.RemainingBudget(); got != 1 {
		t.Fatalf("initial RemainingBudget = %d, want 1", got)
	}

	if err := context.Tick(); err != nil {
		t.Fatalf("final permitted Tick: %v", err)
	}
	if got := context.Steps(); got != maxUint64 {
		t.Fatalf("Steps after final permitted Tick = %d, want %d", got, maxUint64)
	}
	if got := context.RemainingBudget(); got != 0 {
		t.Fatalf("RemainingBudget after final permitted Tick = %d, want 0", got)
	}

	for attempt := 0; attempt < 2; attempt++ {
		if err := context.Tick(); !errors.Is(err, ErrExecutionLimit) {
			t.Fatalf("Tick after uint64 exhaustion %d = %v, want ErrExecutionLimit", attempt+1, err)
		}
		if got := context.Steps(); got != maxUint64 {
			t.Errorf("Steps after rejected Tick %d = %d, want saturated %d", attempt+1, got, maxUint64)
		}
		if got := context.RemainingBudget(); got != 0 {
			t.Errorf("RemainingBudget after rejected Tick %d = %d, want 0", attempt+1, got)
		}
	}
}

func TestInterpreterExecuteAtUint64BudgetBoundary(t *testing.T) {
	const maxUint64 = ^uint64(0)
	context, err := NewExecutionContext(4, 4, maxUint64)
	if err != nil {
		t.Fatalf("NewExecutionContext: %v", err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 4)
	if err != nil {
		t.Fatalf("NewInterpreter: %v", err)
	}

	// Seed the counter immediately before exhaustion so the public interpreter
	// path can be tested without iterating an impractical number of steps.
	context.steps = maxUint64 - 1
	finalObject := object.Object{Kind: object.IntegerKind, Value: int64(1059)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{finalObject}}); err != nil {
		t.Fatalf("Execute final permitted object: %v", err)
	}
	if got := context.Steps(); got != maxUint64 {
		t.Fatalf("Steps after final permitted object = %d, want %d", got, maxUint64)
	}
	if got := context.RemainingBudget(); got != 0 {
		t.Fatalf("RemainingBudget after final permitted object = %d, want 0", got)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("operand stack depth after final permitted object = %d, want 1", context.OperandStack.Len())
	}
	got, err := context.OperandStack.Peek(0)
	if err != nil || got.Kind != object.IntegerKind || got.Value != int64(1059) {
		t.Fatalf("final permitted operand = %#v, %v; want integer 1059", got, err)
	}
	if interpreter.ExecutionStack.Len() != 0 || context.ExecutionStack != nil {
		t.Fatalf("execution state after successful Execute: pending=%d contextStack=%p; want empty/nil", interpreter.ExecutionStack.Len(), context.ExecutionStack)
	}

	rejectedObject := object.Object{Kind: object.IntegerKind, Value: int64(1060)}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{rejectedObject}}); !errors.Is(err, ErrExecutionLimit) {
		t.Fatalf("Execute after budget exhaustion error = %v, want ErrExecutionLimit", err)
	}
	if got := context.Steps(); got != maxUint64 {
		t.Fatalf("Steps after rejected Execute = %d, want saturated %d", got, maxUint64)
	}
	if got := context.RemainingBudget(); got != 0 {
		t.Fatalf("RemainingBudget after rejected Execute = %d, want 0", got)
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("rejected Execute changed operand depth to %d, want 1", context.OperandStack.Len())
	}
	got, err = context.OperandStack.Peek(0)
	if err != nil || got.Kind != object.IntegerKind || got.Value != int64(1059) {
		t.Fatalf("operand after rejected Execute = %#v, %v; want original integer 1059", got, err)
	}
	if interpreter.ExecutionStack.Len() != 0 || context.ExecutionStack != nil {
		t.Fatalf("execution state after rejected Execute: pending=%d contextStack=%p; want empty/nil", interpreter.ExecutionStack.Len(), context.ExecutionStack)
	}
}

func TestExecuteRestoresReplacedContextStackIdentities(t *testing.T) {
	tests := []struct {
		name    string
		replace func(*ExecutionContext) error
	}{
		{
			name: "operand stack",
			replace: func(context *ExecutionContext) error {
				replacement, err := NewOperandStack(8)
				if err != nil {
					return err
				}
				context.OperandStack = replacement
				return nil
			},
		},
		{
			name: "dictionary stack",
			replace: func(context *ExecutionContext) error {
				replacement, err := NewDictionaryStack(8)
				if err != nil {
					return err
				}
				context.DictionaryStack = replacement
				return nil
			},
		},
		{
			name: "execution stack",
			replace: func(context *ExecutionContext) error {
				replacement, err := NewExecutionStack(8)
				if err != nil {
					return err
				}
				context.ExecutionStack = replacement
				return nil
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			context, err := NewExecutionContext(8, 8, 32)
			if err != nil {
				t.Fatal(err)
			}
			registry := NewOperatorRegistry()
			interpreter, err := NewInterpreter(context, registry, 8)
			if err != nil {
				t.Fatal(err)
			}
			originalOperandStack := context.OperandStack
			originalDictionaryStack := context.DictionaryStack
			originalExecutionStack := context.ExecutionStack
			if err := registry.Register("increment-1248-replace-context-stack", func(active *ExecutionContext) error {
				return tt.replace(active)
			}); err != nil {
				t.Fatal(err)
			}

			err = interpreter.Execute(&object.Program{Objects: []object.Object{
				{Kind: object.OperatorKind, Value: "increment-1248-replace-context-stack"},
			}})
			if err == nil || err.Error() != "vm: operator replaced an execution context stack" {
				t.Fatalf("Execute error = %v, want context-stack replacement integrity error", err)
			}
			if context.OperandStack != originalOperandStack {
				t.Fatal("operand stack identity was not restored")
			}
			if context.DictionaryStack != originalDictionaryStack {
				t.Fatal("dictionary stack identity was not restored")
			}
			if context.ExecutionStack != originalExecutionStack {
				t.Fatal("execution stack identity was not restored")
			}
			if interpreter.ExecutionStack.Len() != 0 {
				t.Fatalf("execution stack retained %d objects after rejection", interpreter.ExecutionStack.Len())
			}
			if context.executionGuard.isActive() {
				t.Fatal("execution guard remained active after stack replacement")
			}

			if err := interpreter.Execute(&object.Program{Objects: []object.Object{
				{Kind: object.IntegerKind, Value: int64(1248)},
			}}); err != nil {
				t.Fatalf("interpreter reuse after stack restoration: %v", err)
			}
			got, err := context.OperandStack.Pop()
			if err != nil || got.Kind != object.IntegerKind || got.Value != int64(1248) {
				t.Fatalf("reused execution result = %#v, %v; want integer 1248", got, err)
			}
		})
	}
}

func TestExecuteRejectsContextExecutionGuardReplacementBeforeDispatch(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 16)
	if err != nil {
		t.Fatal(err)
	}
	registry := NewOperatorRegistry()
	calls := 0
	if err := registry.Register("increment-1249-guard-ownership", func(active *ExecutionContext) error {
		calls++
		return active.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1249)})
	}); err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}
	originalGuard := context.executionGuard
	replacementGuard := &executionGuard{}
	context.executionGuard = replacementGuard

	program := &object.Program{Objects: []object.Object{
		{Kind: object.OperatorKind, Value: "increment-1249-guard-ownership"},
	}}
	err = interpreter.Execute(program)
	if err == nil || err.Error() != "vm: interpreter execution context guard mismatch" {
		t.Fatalf("Execute error = %v, want execution-context guard mismatch", err)
	}
	if calls != 0 {
		t.Fatalf("operator calls after guard mismatch = %d, want 0", calls)
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("operand stack depth after guard mismatch = %d, want 0", context.OperandStack.Len())
	}
	if originalGuard.isActive() {
		t.Fatal("interpreter's captured guard remained active after rejection")
	}
	if replacementGuard.isActive() {
		t.Fatal("replacement context guard was unexpectedly acquired")
	}

	context.executionGuard = originalGuard
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("Execute after restoring original guard: %v", err)
	}
	if calls != 1 {
		t.Fatalf("operator calls after valid reuse = %d, want 1", calls)
	}
	got, err := context.OperandStack.Pop()
	if err != nil || got.Kind != object.IntegerKind || got.Value != int64(1249) {
		t.Fatalf("operand after valid reuse = %#v, %v; want integer 1249", got, err)
	}
}

func TestExecuteRejectsOperatorRandomStateMutation(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 32)
	if err != nil {
		t.Fatal(err)
	}
	initialState := context.randomState
	registry := NewOperatorRegistry()
	mutate := true
	if err := registry.Register("increment-1250-tamper-random-state", func(active *ExecutionContext) error {
		if mutate {
			active.randomState = 987654321
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}

	program := &object.Program{Objects: []object.Object{
		{Kind: object.OperatorKind, Value: "increment-1250-tamper-random-state"},
	}}
	err = interpreter.Execute(program)
	if err == nil || err.Error() != "vm: operator modified random state" {
		t.Fatalf("Execute error = %v, want random-state integrity error", err)
	}
	if context.randomState != initialState {
		t.Fatalf("random state after rejected mutation = %d, want %d", context.randomState, initialState)
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("operand stack depth after rejected mutation = %d, want 0", context.OperandStack.Len())
	}
	if context.executionGuard.isActive() {
		t.Fatal("execution guard remained active after random-state integrity failure")
	}

	mutate = false
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("interpreter reuse after random-state integrity failure: %v", err)
	}
	if context.randomState != initialState {
		t.Fatalf("random state after valid reuse = %d, want %d", context.randomState, initialState)
	}
}

func TestExecuteRollsBackRandomStateOnFailureAndPreservesItOnSuccess(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 32)
	if err != nil {
		t.Fatal(err)
	}
	registry := NewStandardOperatorRegistry()
	interpreter, err := NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}
	initialState := context.randomState
	expectedNext := uint32((1103515245*uint64(initialState) + 12345) & randomStateMask)

	failedProgram := &object.Program{Objects: []object.Object{
		{Kind: object.OperatorKind, Value: "rand"},
		{Kind: object.NameKind, Value: "increment-1250-undefined-after-rand", Executable: true},
	}}
	err = interpreter.Execute(failedProgram)
	if !errors.Is(err, ErrUndefinedName) {
		t.Fatalf("Execute error = %v, want ErrUndefinedName", err)
	}
	if context.randomState != initialState {
		t.Fatalf("random state after failed Execute = %d, want rollback to %d", context.randomState, initialState)
	}

	// The failed execution may leave its already-produced operand available for
	// inspection; clear it before checking the next deterministic rand result.
	context.OperandStack.Clear()
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.OperatorKind, Value: "rand"},
	}}); err != nil {
		t.Fatalf("successful rand Execute: %v", err)
	}
	if context.randomState != expectedNext {
		t.Fatalf("random state after successful Execute = %d, want %d", context.randomState, expectedNext)
	}
	got, err := context.OperandStack.Pop()
	if err != nil || got.Kind != object.IntegerKind || got.Value != int64(expectedNext) {
		t.Fatalf("successful rand result = %#v, %v; want %d", got, err, expectedNext)
	}
}

// TestExecuteRejectsMalformedBeginEndScopeMutations verifies that custom
// registries cannot bypass dictionary-stack integrity checks by reusing the
// reserved begin/end operator names with invalid stack mutations.
func TestExecuteRejectsMalformedBeginEndScopeMutations(t *testing.T) {
	tests := []struct {
		name   string
		op     string
		mutate func(*ExecutionContext) error
	}{
		{
			name: "begin replaces an existing entry",
			op:   "begin",
			mutate: func(context *ExecutionContext) error {
				context.DictionaryStack.values[0] = context.UserDictionary
				return nil
			},
		},
		{
			name: "custom begin pushes one entry",
			op:   "begin",
			mutate: func(context *ExecutionContext) error {
				dictionary, err := object.NewDictionary(1)
				if err != nil {
					return err
				}
				return context.DictionaryStack.Push(dictionary)
			},
		},
		{
			name: "begin pushes multiple entries",
			op:   "begin",
			mutate: func(context *ExecutionContext) error {
				dictionary, err := object.NewDictionary(1)
				if err != nil {
					return err
				}
				if err := context.DictionaryStack.Push(dictionary); err != nil {
					return err
				}
				return context.DictionaryStack.Push(dictionary)
			},
		},
		{
			name: "custom end pops one entry",
			op:   "end",
			mutate: func(context *ExecutionContext) error {
				_, err := context.DictionaryStack.Pop()
				return err
			},
		},
		{
			name: "end pops multiple entries",
			op:   "end",
			mutate: func(context *ExecutionContext) error {
				if _, err := context.DictionaryStack.Pop(); err != nil {
					return err
				}
				_, err := context.DictionaryStack.Pop()
				return err
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, err := NewExecutionContext(8, 4, 32)
			if err != nil {
				t.Fatal(err)
			}
			registry := NewOperatorRegistry()
			if err := registry.Register(test.op, test.mutate); err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, registry, 8)
			if err != nil {
				t.Fatal(err)
			}
			permanent := append([]*object.Dictionary(nil), context.DictionaryStack.values...)
			err = interpreter.Execute(&object.Program{Objects: []object.Object{
				{Kind: object.OperatorKind, Value: test.op},
			}})
			if err == nil || !strings.Contains(err.Error(), "operator modified dictionary stack entries") {
				t.Fatalf("Execute error = %v, want malformed scope-transition error", err)
			}
			if !reflect.DeepEqual(context.DictionaryStack.values, permanent) {
				t.Fatalf("dictionary stack after rejected mutation = %#v, want %#v", context.DictionaryStack.values, permanent)
			}
			if context.executionGuard.isActive() {
				t.Fatal("execution guard remained active after rejected scope mutation")
			}
		})
	}
}

func TestExecuteRejectsExtensionCorruptionOfPermanentDictionaryBase(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(*ExecutionContext) error
	}{
		{
			name: "pop permanent userdict",
			mutate: func(context *ExecutionContext) error {
				_, err := context.DictionaryStack.Pop()
				return err
			},
		},
		{
			name: "replace permanent systemdict entry",
			mutate: func(context *ExecutionContext) error {
				context.DictionaryStack.values[0] = context.UserDictionary
				return nil
			},
		},
		{
			name: "insert nil dictionary entry",
			mutate: func(context *ExecutionContext) error {
				context.DictionaryStack.values[1] = nil
				return nil
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, err := NewExecutionContext(8, 4, 32)
			if err != nil {
				t.Fatal(err)
			}
			registry := NewOperatorRegistry()
			if err := registry.Register("increment-1251-corrupt-dictionary-base", func(active *ExecutionContext) error {
				return test.mutate(active)
			}); err != nil {
				t.Fatal(err)
			}
			interpreter, err := NewInterpreter(context, registry, 8)
			if err != nil {
				t.Fatal(err)
			}
			permanent := []*object.Dictionary{context.SystemDictionary, context.UserDictionary}

			err = interpreter.Execute(&object.Program{Objects: []object.Object{
				{Kind: object.OperatorKind, Value: "increment-1251-corrupt-dictionary-base"},
			}})
			if err == nil || !strings.Contains(err.Error(), "operator modified") {
				t.Fatalf("Execute error = %v, want dictionary-stack integrity error", err)
			}
			if context.DictionaryStack.Len() != 2 ||
				context.DictionaryStack.values[0] != permanent[0] ||
				context.DictionaryStack.values[1] != permanent[1] {
				t.Fatalf("permanent dictionary base was not restored: %#v", context.DictionaryStack.values)
			}
			if context.executionGuard.isActive() {
				t.Fatal("execution guard remained active after dictionary integrity failure")
			}
			if err := interpreter.Execute(&object.Program{Objects: []object.Object{
				{Kind: object.IntegerKind, Value: int64(1251)},
			}}); err != nil {
				t.Fatalf("interpreter reuse after dictionary integrity failure: %v", err)
			}
		})
	}
}

func TestExecuteAllowsValidTemporaryDictionaryScopesInExtensionCallbacks(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 32)
	if err != nil {
		t.Fatal(err)
	}
	registry := NewOperatorRegistry()
	if err := registry.Register("increment-1251-temporary-dictionary-scope", func(active *ExecutionContext) error {
		dictionary, err := object.NewDictionary(1)
		if err != nil {
			return err
		}
		if err := active.DictionaryStack.Push(dictionary); err != nil {
			return err
		}
		_, err = active.DictionaryStack.Pop()
		return err
	}); err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}
	if err := interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.OperatorKind, Value: "increment-1251-temporary-dictionary-scope"},
	}}); err != nil {
		t.Fatalf("valid temporary dictionary scope was rejected: %v", err)
	}
	if context.DictionaryStack.Len() != 2 ||
		context.DictionaryStack.values[0] != context.SystemDictionary ||
		context.DictionaryStack.values[1] != context.UserDictionary {
		t.Fatalf("permanent dictionary base changed: %#v", context.DictionaryStack.values)
	}
}

func TestVMOperatorsNormalizeRuntimeStringDictionaryKeys(t *testing.T) {
	context, err := NewExecutionContext(16, 4, 64)
	if err != nil {
		t.Fatal(err)
	}
	registry := NewStandardOperatorRegistry()
	if _, err := NewInterpreter(context, registry, 16); err != nil {
		t.Fatal(err)
	}
	dictionary := context.UserDictionary
	literalKey := object.Object{Kind: object.LiteralNameKind, Value: "runtime-string-key"}
	initialValue := object.Object{Kind: object.IntegerKind, Value: int64(11)}
	if err := dictionary.Put(literalKey, initialValue); err != nil {
		t.Fatal(err)
	}
	newRuntimeKey := func() object.Object {
		return object.Object{Kind: object.StringKind, Value: object.StringFromText("runtime-string-key")}
	}
	push := func(values ...object.Object) {
		t.Helper()
		for _, value := range values {
			if err := context.OperandStack.Push(value); err != nil {
				t.Fatal(err)
			}
		}
	}
	assertStored := func(want int64) {
		t.Helper()
		got, found, err := dictionary.Get(literalKey)
		if err != nil || !found || got.Kind != object.IntegerKind || got.Value != want {
			t.Fatalf("dictionary value = %#v, found=%v, err=%v; want integer %d", got, found, err, want)
		}
	}

	t.Run("load", func(t *testing.T) {
		context.OperandStack.Clear()
		push(newRuntimeKey())
		if err := operatorLoad(context); err != nil {
			t.Fatalf("load runtime string key: %v", err)
		}
		got, err := context.OperandStack.Pop()
		if err != nil || got.Kind != object.IntegerKind || got.Value != int64(11) {
			t.Fatalf("load result = %#v, %v; want integer 11", got, err)
		}
	})
	t.Run("where", func(t *testing.T) {
		context.OperandStack.Clear()
		push(newRuntimeKey())
		if err := operatorWhere(context); err != nil {
			t.Fatalf("where runtime string key: %v", err)
		}
		found, err := context.OperandStack.Peek(0)
		if err != nil || found.Kind != object.BooleanKind || found.Value != true {
			t.Fatalf("where result = %#v, %v; want true", found, err)
		}
		dictObject, err := context.OperandStack.Peek(1)
		if err != nil || dictObject.Kind != object.DictionaryKind || dictObject.Value != dictionary {
			t.Fatalf("where dictionary = %#v, %v; want user dictionary", dictObject, err)
		}
	})
	t.Run("store", func(t *testing.T) {
		context.OperandStack.Clear()
		push(newRuntimeKey(), object.Object{Kind: object.IntegerKind, Value: int64(22)})
		if err := operatorStore(context); err != nil {
			t.Fatalf("store runtime string key: %v", err)
		}
		assertStored(22)
	})
	t.Run("get", func(t *testing.T) {
		context.OperandStack.Clear()
		push(object.Object{Kind: object.DictionaryKind, Value: dictionary}, newRuntimeKey())
		if err := operatorGet(context); err != nil {
			t.Fatalf("get runtime string key: %v", err)
		}
		got, err := context.OperandStack.Pop()
		if err != nil || got.Kind != object.IntegerKind || got.Value != int64(22) {
			t.Fatalf("get result = %#v, %v; want integer 22", got, err)
		}
	})
	t.Run("known", func(t *testing.T) {
		context.OperandStack.Clear()
		push(object.Object{Kind: object.DictionaryKind, Value: dictionary}, newRuntimeKey())
		if err := operatorKnown(context); err != nil {
			t.Fatalf("known runtime string key: %v", err)
		}
		got, err := context.OperandStack.Pop()
		if err != nil || got.Kind != object.BooleanKind || got.Value != true {
			t.Fatalf("known result = %#v, %v; want true", got, err)
		}
	})
	t.Run("put", func(t *testing.T) {
		context.OperandStack.Clear()
		push(object.Object{Kind: object.DictionaryKind, Value: dictionary}, newRuntimeKey(),
			object.Object{Kind: object.IntegerKind, Value: int64(33)})
		if err := operatorPut(context); err != nil {
			t.Fatalf("put runtime string key: %v", err)
		}
		assertStored(33)
	})
	t.Run("undef", func(t *testing.T) {
		context.OperandStack.Clear()
		push(object.Object{Kind: object.DictionaryKind, Value: dictionary}, newRuntimeKey())
		if err := operatorUndef(context); err != nil {
			t.Fatalf("undef runtime string key: %v", err)
		}
		if _, found, err := dictionary.Get(literalKey); err != nil || found {
			t.Fatalf("key after undef: found=%v, err=%v; want absent", found, err)
		}
	})
}

func TestVMWhereRejectsUnreadableRuntimeStringKeyAtomically(t *testing.T) {
	context, err := NewExecutionContext(4, 4, 16)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewInterpreter(context, NewStandardOperatorRegistry(), 8); err != nil {
		t.Fatal(err)
	}
	keyString := object.StringFromText("blocked-key")
	if err := keyString.SetAccess(object.ExecuteOnly); err != nil {
		t.Fatal(err)
	}
	key := object.Object{Kind: object.StringKind, Value: keyString}
	if err := context.OperandStack.Push(key); err != nil {
		t.Fatal(err)
	}
	if err := operatorWhere(context); err == nil {
		t.Fatal("where accepted an execute-only string as a dictionary key")
	}
	if context.OperandStack.Len() != 1 {
		t.Fatalf("operand stack depth after rejected key = %d, want 1", context.OperandStack.Len())
	}
	got, err := context.OperandStack.Peek(0)
	if err != nil || got.Kind != key.Kind || got.Value != keyString {
		t.Fatalf("operand after rejected key = %#v, %v; want original string key", got, err)
	}
}

func TestExecutePreservesCallbackErrorWhenConfigurationIsMutated(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 32)
	if err != nil {
		t.Fatal(err)
	}
	originalOperandStack := context.OperandStack
	replacementOperandStack, err := NewOperandStack(8)
	if err != nil {
		t.Fatal(err)
	}
	callbackErr := errors.New("extension callback failed")
	registry := NewOperatorRegistry()
	if err := registry.Register("increment-1269-error-with-configuration-mutation", func(active *ExecutionContext) error {
		active.OperandStack = replacementOperandStack
		return callbackErr
	}); err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, registry, 8)
	if err != nil {
		t.Fatal(err)
	}
	err = interpreter.Execute(&object.Program{Objects: []object.Object{
		{Kind: object.OperatorKind, Value: "increment-1269-error-with-configuration-mutation"},
	}})
	if !errors.Is(err, callbackErr) {
		t.Fatalf("Execute error = %v, want wrapped callback error %v", err, callbackErr)
	}
	if context.OperandStack != originalOperandStack {
		t.Fatal("original operand stack pointer was not restored")
	}
	if context.executionGuard.isActive() {
		t.Fatal("execution guard remained active after callback error")
	}
}

// TestInterpreterExecutesBOSAtTopLevelAndDefersInsideProcedure exercises BOS
// framing, parser materialization, object conversion, and VM scheduling together.
// The 4-byte header declares three top-level records and a 31-byte total token:
// 24 bytes of records followed by the three-byte executable name "add".
func TestInterpreterExecutesBOSAtTopLevelAndDefersInsideProcedure(t *testing.T) {
	bosSource := []byte{
		128, 3, 0, 31,
		// Literal integer 1.
		0x01, 0, 0, 0, 0, 0, 0, 1,
		// Literal integer 2.
		0x01, 0, 0, 0, 0, 0, 0, 2,
		// Executable name "add", whose bytes begin at payload offset 24.
		0x83, 0, 0, 3, 0, 0, 0, 24,
		'a', 'd', 'd',
	}

	parseAndConvert := func(source []byte) *object.Program {
		t.Helper()
		parsed, err := parser.ParseSource(source)
		if err != nil {
			t.Fatalf("ParseSource() error = %v", err)
		}
		program, err := object.Convert(parsed)
		if err != nil {
			t.Fatalf("object.Convert() error = %v", err)
		}
		return program
	}
	newInterpreter := func() (*Interpreter, *ExecutionContext) {
		t.Helper()
		context, err := NewExecutionContext(16, 8, 100)
		if err != nil {
			t.Fatalf("NewExecutionContext() error = %v", err)
		}
		interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
		if err != nil {
			t.Fatalf("NewInterpreter() error = %v", err)
		}
		return interpreter, context
	}
	assertResult := func(context *ExecutionContext) {
		t.Helper()
		if context.OperandStack.Len() != 1 {
			t.Fatalf("operand stack depth = %d, want 1", context.OperandStack.Len())
		}
		got, err := context.OperandStack.Pop()
		if err != nil || got.Kind != object.IntegerKind || got.Value != int64(3) {
			t.Fatalf("BOS execution result = %#v, %v; want integer 3", got, err)
		}
	}

	t.Run("top-level sequence executes immediately", func(t *testing.T) {
		interpreter, context := newInterpreter()
		if err := interpreter.Execute(parseAndConvert(bosSource)); err != nil {
			t.Fatalf("Execute(top-level BOS) error = %v", err)
		}
		assertResult(context)
	})

	t.Run("sequence inside procedure waits for procedure invocation", func(t *testing.T) {
		source := make([]byte, 0, len(bosSource)+2)
		source = append(source, '{')
		source = append(source, bosSource...)
		source = append(source, '}')
		interpreter, context := newInterpreter()
		if err := interpreter.Execute(parseAndConvert(source)); err != nil {
			t.Fatalf("Execute(procedure literal) error = %v", err)
		}
		if context.OperandStack.Len() != 1 {
			t.Fatalf("operand stack depth before exec = %d, want procedure literal", context.OperandStack.Len())
		}
		procedure, err := context.OperandStack.Peek(0)
		if err != nil || procedure.Kind != object.ProcedureKind {
			t.Fatalf("operand before exec = %#v, %v; want procedure", procedure, err)
		}
		if err := interpreter.Execute(&object.Program{Objects: []object.Object{
			{Kind: object.NameKind, Value: "exec", Executable: true},
		}}); err != nil {
			t.Fatalf("Execute(exec) error = %v", err)
		}
		assertResult(context)
	})
}

func TestInterpreterPreservesBOSSharedArrayIdentity(t *testing.T) {
	makeRecord := func(kind byte, length uint16, value uint32) []byte {
		return []byte{
			kind, 0,
			byte(length >> 8), byte(length),
			byte(value >> 24), byte(value >> 16), byte(value >> 8), byte(value),
		}
	}
	makeSource := func(shared bool) []byte {
		firstTarget, secondTarget := uint32(16), uint32(16)
		records := makeRecord(9, 1, firstTarget)
		records = append(records, makeRecord(9, 1, secondTarget)...)
		records = append(records, makeRecord(1, 0, 42)...)
		if !shared {
			secondTarget = 24
			records = makeRecord(9, 1, firstTarget)
			records = append(records, makeRecord(9, 1, secondTarget)...)
			records = append(records, makeRecord(1, 0, 42)...)
			records = append(records, makeRecord(1, 0, 42)...)
		}
		totalSize := 4 + len(records)
		source := []byte{128, 2, byte(totalSize >> 8), byte(totalSize)}
		source = append(source, records...)
		return append(source, []byte(" eq")...)
	}

	for _, test := range []struct {
		name   string
		shared bool
		want   bool
	}{
		{name: "two references to one array object", shared: true, want: true},
		{name: "two distinct arrays with equal contents", shared: false, want: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			parsed, err := parser.ParseSource(makeSource(test.shared))
			if err != nil {
				t.Fatalf("ParseSource() error = %v", err)
			}
			program, err := object.Convert(parsed)
			if err != nil {
				t.Fatalf("object.Convert() error = %v", err)
			}
			context, err := NewExecutionContext(8, 4, 100)
			if err != nil {
				t.Fatalf("NewExecutionContext() error = %v", err)
			}
			interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 16)
			if err != nil {
				t.Fatalf("NewInterpreter() error = %v", err)
			}
			if err := interpreter.Execute(program); err != nil {
				t.Fatalf("Execute() error = %v", err)
			}
			if context.OperandStack.Len() != 1 {
				t.Fatalf("operand stack depth = %d, want 1", context.OperandStack.Len())
			}
			got, err := context.OperandStack.Pop()
			if err != nil || got.Kind != object.BooleanKind || got.Value != test.want {
				t.Fatalf("BOS array identity eq result = %#v, %v; want boolean %t", got, err, test.want)
			}
		})
	}
}

func TestInterpreterPreservesBOSRecursiveAndSharedArrayMutation(t *testing.T) {
	makeRecord := func(kind byte, length uint16, value uint32) []byte {
		return []byte{
			kind, 0,
			byte(length >> 8), byte(length),
			byte(value >> 24), byte(value >> 16), byte(value >> 8), byte(value),
		}
	}
	makeProgram := func(t *testing.T, source []byte) *object.Program {
		t.Helper()
		parsed, err := parser.ParseSource(source)
		if err != nil {
			t.Fatalf("ParseSource() error = %v", err)
		}
		program, err := object.Convert(parsed)
		if err != nil {
			t.Fatalf("object.Convert() error = %v", err)
		}
		return program
	}
	execute := func(t *testing.T, source []byte) object.Object {
		t.Helper()
		context, err := NewExecutionContext(12, 4, 100)
		if err != nil {
			t.Fatalf("NewExecutionContext() error = %v", err)
		}
		interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 24)
		if err != nil {
			t.Fatalf("NewInterpreter() error = %v", err)
		}
		if err := interpreter.Execute(makeProgram(t, source)); err != nil {
			t.Fatalf("Execute() error = %v", err)
		}
		if context.OperandStack.Len() != 1 {
			t.Fatalf("operand stack depth = %d, want 1", context.OperandStack.Len())
		}
		result, err := context.OperandStack.Pop()
		if err != nil {
			t.Fatalf("Pop() error = %v", err)
		}
		return result
	}

	t.Run("self-reference resolves to the same runtime array", func(t *testing.T) {
		// One array record references itself at object-table offset zero.
		source := []byte{128, 1, 0, 12}
		source = append(source, makeRecord(9, 1, 0)...)
		source = append(source, []byte(" dup 0 get eq")...)
		got := execute(t, source)
		if got.Kind != object.BooleanKind || got.Value != true {
			t.Fatalf("self-reference eq result = %#v, want true", got)
		}
	})

	t.Run("mutation through one shared alias is visible through the other", func(t *testing.T) {
		makeSource := func(shared bool) []byte {
			secondTarget := uint32(16)
			records := makeRecord(9, 1, 16)
			if !shared {
				secondTarget = 24
			}
			records = append(records, makeRecord(9, 1, secondTarget)...)
			records = append(records, makeRecord(1, 0, 42)...)
			if !shared {
				records = append(records, makeRecord(1, 0, 42)...)
			}
			totalSize := 4 + len(records)
			source := []byte{128, 2, byte(totalSize >> 8), byte(totalSize)}
			source = append(source, records...)
			return append(source, []byte(" exch 0 99 put 0 get")...)
		}
		for _, test := range []struct {
			name   string
			shared bool
			want   int64
		}{
			{name: "shared target", shared: true, want: 99},
			{name: "distinct targets", shared: false, want: 42},
		} {
			t.Run(test.name, func(t *testing.T) {
				got := execute(t, makeSource(test.shared))
				if got.Kind != object.IntegerKind || got.Value != test.want {
					t.Fatalf("value read through second array = %#v, want integer %d", got, test.want)
				}
			})
		}
	})
}

func TestInterpreterScopesBOSArrayIdentityBySequenceAndRange(t *testing.T) {
	makeRecord := func(kind byte, length uint16, value uint32) []byte {
		return []byte{
			kind, 0,
			byte(length >> 8), byte(length),
			byte(value >> 24), byte(value >> 16), byte(value >> 8), byte(value),
		}
	}
	execute := func(t *testing.T, source []byte) object.Object {
		t.Helper()
		parsed, err := parser.ParseSource(source)
		if err != nil {
			t.Fatalf("ParseSource() error = %v", err)
		}
		program, err := object.Convert(parsed)
		if err != nil {
			t.Fatalf("object.Convert() error = %v", err)
		}
		context, err := NewExecutionContext(8, 4, 100)
		if err != nil {
			t.Fatalf("NewExecutionContext() error = %v", err)
		}
		interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 16)
		if err != nil {
			t.Fatalf("NewInterpreter() error = %v", err)
		}
		if err := interpreter.Execute(program); err != nil {
			t.Fatalf("Execute() error = %v", err)
		}
		if context.OperandStack.Len() != 1 {
			t.Fatalf("operand stack depth = %d, want 1", context.OperandStack.Len())
		}
		result, err := context.OperandStack.Pop()
		if err != nil {
			t.Fatalf("Pop() error = %v", err)
		}
		return result
	}
	assertFalse := func(t *testing.T, got object.Object) {
		t.Helper()
		if got.Kind != object.BooleanKind || got.Value != false {
			t.Fatalf("BOS array eq result = %#v, want false", got)
		}
	}

	t.Run("same local coordinates in separate sequences do not alias", func(t *testing.T) {
		makeSequence := func() []byte {
			records := makeRecord(9, 1, 8)
			records = append(records, makeRecord(1, 0, 42)...)
			source := []byte{128, 1, 0, 20}
			return append(source, records...)
		}
		source := makeSequence()
		source = append(source, ' ')
		source = append(source, makeSequence()...)
		source = append(source, []byte(" eq")...)
		assertFalse(t, execute(t, source))
	})

	t.Run("same start with different array lengths remains distinct", func(t *testing.T) {
		records := makeRecord(9, 1, 16)
		records = append(records, makeRecord(9, 2, 16)...)
		records = append(records, makeRecord(1, 0, 42)...)
		records = append(records, makeRecord(1, 0, 43)...)
		source := []byte{128, 2, 0, byte(4 + len(records))}
		source = append(source, records...)
		source = append(source, []byte(" eq")...)
		assertFalse(t, execute(t, source))
	})
}

func TestUnaryIntegerRoundingIdentityBoundaries(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	values := []struct {
		name  string
		value int64
	}{
		{"minimum", math.MinInt64},
		{"minimum plus one", math.MinInt64 + 1},
		{"negative one", -1},
		{"zero", 0},
		{"positive one", 1},
		{"maximum minus one", math.MaxInt64 - 1},
		{"maximum", math.MaxInt64},
	}
	operators := []string{"ceiling", "floor", "round", "truncate"}
	for _, operator := range operators {
		for _, input := range values {
			t.Run(operator+"/"+input.name, func(t *testing.T) {
				context, err := NewExecutionContext(2, 1, 20)
				if err != nil {
					t.Fatal(err)
				}
				if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: input.value}); err != nil {
					t.Fatal(err)
				}
				if err := registry.Execute(operator, context); err != nil {
					t.Fatalf("%s(%d): %v", operator, input.value, err)
				}
				got, err := context.OperandStack.Peek(0)
				if err != nil || got.Kind != object.IntegerKind {
					t.Fatalf("%s(%d) = %#v, %v; want integer", operator, input.value, got, err)
				}
				value, ok := got.Value.(int64)
				if !ok || value != input.value {
					t.Fatalf("%s(%d) = %#v, want unchanged int64", operator, input.value, got.Value)
				}
				if context.OperandStack.Len() != 1 {
					t.Fatalf("%s changed stack depth to %d, want 1", operator, context.OperandStack.Len())
				}
			})
		}
	}
}

func TestUnaryRoundingFiniteFloatExtremesAndSubnormals(t *testing.T) {
	positiveTiny := math.SmallestNonzeroFloat64
	negativeTiny := math.Copysign(positiveTiny, -1)
	positiveMaxBelow := math.Nextafter(math.MaxFloat64, 0)
	negativeMaxBelow := math.Copysign(positiveMaxBelow, -1)
	cases := []struct {
		name     string
		operator string
		input    float64
		want     float64
	}{
		{name: "ceiling/positive max", operator: "ceiling", input: math.MaxFloat64, want: math.MaxFloat64},
		{name: "ceiling/negative max", operator: "ceiling", input: -math.MaxFloat64, want: -math.MaxFloat64},
		{name: "ceiling/positive adjacent max", operator: "ceiling", input: positiveMaxBelow, want: positiveMaxBelow},
		{name: "ceiling/negative adjacent max", operator: "ceiling", input: negativeMaxBelow, want: negativeMaxBelow},
		{name: "ceiling/positive subnormal", operator: "ceiling", input: positiveTiny, want: 1},
		{name: "ceiling/negative subnormal", operator: "ceiling", input: negativeTiny, want: math.Copysign(0, -1)},
		{name: "floor/positive max", operator: "floor", input: math.MaxFloat64, want: math.MaxFloat64},
		{name: "floor/negative max", operator: "floor", input: -math.MaxFloat64, want: -math.MaxFloat64},
		{name: "floor/positive adjacent max", operator: "floor", input: positiveMaxBelow, want: positiveMaxBelow},
		{name: "floor/negative adjacent max", operator: "floor", input: negativeMaxBelow, want: negativeMaxBelow},
		{name: "floor/positive subnormal", operator: "floor", input: positiveTiny, want: 0},
		{name: "floor/negative subnormal", operator: "floor", input: negativeTiny, want: -1},
		{name: "round/positive max", operator: "round", input: math.MaxFloat64, want: math.MaxFloat64},
		{name: "round/negative max", operator: "round", input: -math.MaxFloat64, want: -math.MaxFloat64},
		{name: "round/positive adjacent max", operator: "round", input: positiveMaxBelow, want: positiveMaxBelow},
		{name: "round/negative adjacent max", operator: "round", input: negativeMaxBelow, want: negativeMaxBelow},
		{name: "round/positive subnormal", operator: "round", input: positiveTiny, want: 0},
		{name: "round/negative subnormal", operator: "round", input: negativeTiny, want: math.Copysign(0, -1)},
		{name: "truncate/positive max", operator: "truncate", input: math.MaxFloat64, want: math.MaxFloat64},
		{name: "truncate/negative max", operator: "truncate", input: -math.MaxFloat64, want: -math.MaxFloat64},
		{name: "truncate/positive adjacent max", operator: "truncate", input: positiveMaxBelow, want: positiveMaxBelow},
		{name: "truncate/negative adjacent max", operator: "truncate", input: negativeMaxBelow, want: negativeMaxBelow},
		{name: "truncate/positive subnormal", operator: "truncate", input: positiveTiny, want: 0},
		{name: "truncate/negative subnormal", operator: "truncate", input: negativeTiny, want: math.Copysign(0, -1)},
	}
	registry := NewStandardOperatorRegistry()
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			context, err := NewExecutionContext(2, 1, 20)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(object.Object{Kind: object.RealKind, Value: test.input}); err != nil {
				t.Fatal(err)
			}
			if err := registry.Execute(test.operator, context); err != nil {
				t.Fatalf("%s(%g): %v", test.operator, test.input, err)
			}
			got, err := context.OperandStack.Peek(0)
			if err != nil || got.Kind != object.RealKind {
				t.Fatalf("%s(%g) = %#v, %v; want real", test.operator, test.input, got, err)
			}
			value, ok := got.Value.(float64)
			if !ok || value != test.want || (value == 0 && math.Signbit(value) != math.Signbit(test.want)) {
				t.Fatalf("%s(%g) = %#v, want %g (signbit=%t)", test.operator, test.input, got.Value, test.want, math.Signbit(test.want))
			}
			if context.OperandStack.Len() != 1 {
				t.Fatalf("%s changed stack depth to %d, want 1", test.operator, context.OperandStack.Len())
			}
		})
	}
}

func TestBinaryNumericMathOperatorsExtremeFiniteBoundaries(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name, operator string
		left, right    object.Object
		want           float64
		negativeZero   bool
	}{
		{name: "atan max over max", operator: "atan", left: object.Object{Kind: object.RealKind, Value: math.MaxFloat64}, right: object.Object{Kind: object.RealKind, Value: math.MaxFloat64}, want: 45},
		{name: "atan min subnormal over min subnormal", operator: "atan", left: object.Object{Kind: object.RealKind, Value: math.SmallestNonzeroFloat64}, right: object.Object{Kind: object.RealKind, Value: math.SmallestNonzeroFloat64}, want: 45},
		{name: "atan negative max over positive max", operator: "atan", left: object.Object{Kind: object.RealKind, Value: -math.MaxFloat64}, right: object.Object{Kind: object.RealKind, Value: math.MaxFloat64}, want: 315},
		{name: "atan positive max over negative max", operator: "atan", left: object.Object{Kind: object.RealKind, Value: math.MaxFloat64}, right: object.Object{Kind: object.RealKind, Value: -math.MaxFloat64}, want: 135},
		{name: "atan negative max over negative max", operator: "atan", left: object.Object{Kind: object.RealKind, Value: -math.MaxFloat64}, right: object.Object{Kind: object.RealKind, Value: -math.MaxFloat64}, want: 225},
		{name: "atan positive subnormal over negative subnormal", operator: "atan", left: object.Object{Kind: object.RealKind, Value: math.SmallestNonzeroFloat64}, right: object.Object{Kind: object.RealKind, Value: -math.SmallestNonzeroFloat64}, want: 135},
		{name: "exp near maximum finite", operator: "exp", left: object.Object{Kind: object.IntegerKind, Value: int64(10)}, right: object.Object{Kind: object.IntegerKind, Value: int64(308)}, want: 1e308},
		{name: "exp positive underflow", operator: "exp", left: object.Object{Kind: object.RealKind, Value: 0.5}, right: object.Object{Kind: object.IntegerKind, Value: int64(1075)}, want: 0},
		{name: "exp negative base finite odd power", operator: "exp", left: object.Object{Kind: object.IntegerKind, Value: int64(-2)}, right: object.Object{Kind: object.IntegerKind, Value: int64(1023)}, want: -math.Pow(2, 1023)},
		{name: "exp negative base underflow preserves sign", operator: "exp", left: object.Object{Kind: object.IntegerKind, Value: int64(-2)}, right: object.Object{Kind: object.IntegerKind, Value: int64(-2001)}, want: math.Copysign(0, -1), negativeZero: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, err := NewExecutionContext(4, 2, 100)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(test.left); err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(test.right); err != nil {
				t.Fatal(err)
			}
			if err := registry.Execute(test.operator, context); err != nil {
				t.Fatalf("%s: %v", test.operator, err)
			}
			got, err := context.OperandStack.Pop()
			if err != nil || got.Kind != object.RealKind {
				t.Fatalf("%s result = %#v, %v; want real", test.operator, got, err)
			}
			value, ok := got.Value.(float64)
			if !ok || math.IsNaN(value) || math.IsInf(value, 0) {
				t.Fatalf("%s result is not finite float64: %#v", test.operator, got.Value)
			}
			if test.negativeZero {
				if value != 0 || !math.Signbit(value) {
					t.Fatalf("%s result = %#v, want negative zero", test.operator, value)
				}
			} else if math.Abs(value-test.want) > math.Max(1e-12, math.Abs(test.want)*1e-14) {
				t.Fatalf("%s result = %#v, want approximately %g", test.operator, value, test.want)
			}
			if context.OperandStack.Len() != 0 {
				t.Fatalf("stack depth = %d, want 0", context.OperandStack.Len())
			}
		})
	}
}

func TestUnarySqrtLnLogExtremeFiniteAndSignedZeroBoundaries(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name, operator string
		input, want    float64
		negativeZero   bool
	}{
		{name: "sqrt smallest subnormal", operator: "sqrt", input: math.SmallestNonzeroFloat64, want: math.Sqrt(math.SmallestNonzeroFloat64)},
		{name: "sqrt maximum finite", operator: "sqrt", input: math.MaxFloat64, want: math.Sqrt(math.MaxFloat64)},
		{name: "sqrt positive zero", operator: "sqrt", input: 0, want: 0},
		{name: "sqrt negative zero", operator: "sqrt", input: math.Copysign(0, -1), want: math.Copysign(0, -1), negativeZero: true},
		{name: "ln smallest subnormal", operator: "ln", input: math.SmallestNonzeroFloat64, want: math.Log(math.SmallestNonzeroFloat64)},
		{name: "ln maximum finite", operator: "ln", input: math.MaxFloat64, want: math.Log(math.MaxFloat64)},
		{name: "log smallest subnormal", operator: "log", input: math.SmallestNonzeroFloat64, want: math.Log10(math.SmallestNonzeroFloat64)},
		{name: "log maximum finite", operator: "log", input: math.MaxFloat64, want: math.Log10(math.MaxFloat64)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, err := NewExecutionContext(2, 1, 30)
			if err != nil {
				t.Fatal(err)
			}
			input := object.Object{Kind: object.RealKind, Value: test.input}
			if err := context.OperandStack.Push(input); err != nil {
				t.Fatal(err)
			}
			if err := registry.Execute(test.operator, context); err != nil {
				t.Fatalf("%s(%g): %v", test.operator, test.input, err)
			}
			got, err := context.OperandStack.Peek(0)
			if err != nil || got.Kind != object.RealKind {
				t.Fatalf("%s result = %#v, %v; want real", test.operator, got, err)
			}
			value, ok := got.Value.(float64)
			if !ok || math.IsNaN(value) || math.IsInf(value, 0) {
				t.Fatalf("%s result is not finite float64: %#v", test.operator, got.Value)
			}
			if test.negativeZero {
				if value != 0 || !math.Signbit(value) {
					t.Fatalf("%s result = %#v, want negative zero", test.operator, value)
				}
			} else if math.Abs(value-test.want) > math.Max(1e-12, math.Abs(test.want)*1e-14) {
				t.Fatalf("%s result = %#v, want approximately %g", test.operator, value, test.want)
			}
			if context.OperandStack.Len() != 1 {
				t.Fatalf("stack depth = %d, want 1", context.OperandStack.Len())
			}
		})
	}
}

func TestUnaryTrigonometricOperatorsCardinalAnglesAndPeriodicity(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	tests := []struct {
		name, operator string
		angle, want    float64
	}{
		{"sin zero", "sin", 0, 0},
		{"sin positive quarter turn", "sin", 90, 1},
		{"sin half turn", "sin", 180, 0},
		{"sin three quarter turn", "sin", 270, -1},
		{"sin full turn", "sin", 360, 0},
		{"sin negative quarter turn", "sin", -90, -1},
		{"sin negative half turn", "sin", -180, 0},
		{"sin negative three quarter turn", "sin", -270, 1},
		{"sin beyond full turn", "sin", 810, 1},
		{"sin negative beyond full turn", "sin", -810, -1},
		{"cos zero", "cos", 0, 1},
		{"cos positive quarter turn", "cos", 90, 0},
		{"cos half turn", "cos", 180, -1},
		{"cos three quarter turn", "cos", 270, 0},
		{"cos full turn", "cos", 360, 1},
		{"cos negative quarter turn", "cos", -90, 0},
		{"cos negative half turn", "cos", -180, -1},
		{"cos negative three quarter turn", "cos", -270, 0},
		{"cos beyond full turn", "cos", 810, 0},
		{"cos negative beyond full turn", "cos", -810, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context, err := NewExecutionContext(2, 1, 30)
			if err != nil {
				t.Fatal(err)
			}
			if err := context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(test.angle)}); err != nil {
				t.Fatal(err)
			}
			if err := registry.Execute(test.operator, context); err != nil {
				t.Fatalf("%s(%g): %v", test.operator, test.angle, err)
			}
			got, err := context.OperandStack.Peek(0)
			if err != nil || got.Kind != object.RealKind {
				t.Fatalf("%s result = %#v, %v; want real", test.operator, got, err)
			}
			value, ok := got.Value.(float64)
			if !ok || math.IsNaN(value) || math.IsInf(value, 0) || math.Abs(value-test.want) > 1e-12 {
				t.Fatalf("%s(%g) = %#v, want %g", test.operator, test.angle, got.Value, test.want)
			}
			if context.OperandStack.Len() != 1 {
				t.Fatalf("%s stack depth = %d, want 1", test.operator, context.OperandStack.Len())
			}
		})
	}
}

func TestUnaryTrigonometricOperatorsPreserveSignedZero(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, operator := range []string{"sin", "cos"} {
		for _, negative := range []bool{false, true} {
			t.Run(operator+map[bool]string{true: "/negative-zero", false: "/positive-zero"}[negative], func(t *testing.T) {
				zero := math.Copysign(0, 1)
				if negative {
					zero = math.Copysign(0, -1)
				}
				context, err := NewExecutionContext(2, 1, 20)
				if err != nil {
					t.Fatal(err)
				}
				if err := context.OperandStack.Push(object.Object{Kind: object.RealKind, Value: zero}); err != nil {
					t.Fatal(err)
				}
				if err := registry.Execute(operator, context); err != nil {
					t.Fatalf("%s(%v): %v", operator, zero, err)
				}
				got, err := context.OperandStack.Peek(0)
				if err != nil || got.Kind != object.RealKind {
					t.Fatalf("%s result = %#v, %v; want real", operator, got, err)
				}
				value, ok := got.Value.(float64)
				if !ok {
					t.Fatalf("%s result is not float64: %#v", operator, got.Value)
				}
				if operator == "sin" {
					if value != 0 || math.Signbit(value) != negative {
						t.Fatalf("sin(%v) = %#v, want signed zero negative=%v", zero, value, negative)
					}
				} else if value != 1 {
					t.Fatalf("cos(%v) = %#v, want 1", zero, value)
				}
				if context.OperandStack.Len() != 1 {
					t.Fatalf("%s stack depth = %d, want 1", operator, context.OperandStack.Len())
				}
			})
		}
	}
}
