package vm

import (
	"errors"
	"testing"

	"github.com/jilieryuyi/go-PostScript/object"
)

func TestOperandStackBoundariesAndOrder(t *testing.T) {
	stack, err := NewOperandStack(2)
	if err != nil { t.Fatal(err) }
	first := object.Object{Kind: object.IntegerKind, Value: int64(1)}
	second := object.Object{Kind: object.IntegerKind, Value: int64(2)}
	if err := stack.Push(first); err != nil { t.Fatal(err) }
	if err := stack.Push(second); err != nil { t.Fatal(err) }
	if err := stack.Push(first); !errors.Is(err, ErrStackOverflow) { t.Fatalf("Push overflow = %v", err) }
	if got, err := stack.Peek(0); err != nil || got.Value != int64(2) { t.Fatalf("Peek top = %#v, %v", got, err) }
	if got, err := stack.Peek(1); err != nil || got.Value != int64(1) { t.Fatalf("Peek depth 1 = %#v, %v", got, err) }
	if got, err := stack.At(0); err != nil || got.Value != int64(1) { t.Fatalf("At bottom = %#v, %v", got, err) }
	if _, err := stack.Peek(2); !errors.Is(err, ErrStackUnderflow) { t.Fatalf("Peek out of range = %v", err) }
	if got, err := stack.Pop(); err != nil || got.Value != int64(2) { t.Fatalf("Pop = %#v, %v", got, err) }
	if got, err := stack.Pop(); err != nil || got.Value != int64(1) { t.Fatalf("Pop = %#v, %v", got, err) }
	if _, err := stack.Pop(); !errors.Is(err, ErrStackUnderflow) { t.Fatalf("Pop empty = %v", err) }
	stack.Clear()
	if stack.Len() != 0 { t.Fatalf("Clear Len = %d", stack.Len()) }
}

func TestOperandStackInvalidCapacityAndNilReceiver(t *testing.T) {
	if _, err := NewOperandStack(-1); err == nil { t.Fatal("negative limit accepted") }
	var stack *OperandStack
	if stack.Len() != 0 || stack.Limit() != 0 { t.Fatal("nil stack accessors unexpected") }
	if err := stack.Push(object.Object{}); err == nil { t.Fatal("nil Push succeeded") }
	if _, err := stack.Pop(); err == nil { t.Fatal("nil Pop succeeded") }
	if _, err := stack.Peek(0); err == nil { t.Fatal("nil Peek succeeded") }
	if _, err := stack.At(0); err == nil { t.Fatal("nil At succeeded") }
}

func TestDictionaryStackPushPopAndShadowLookup(t *testing.T) {
	stack, err := NewDictionaryStack(2)
	if err != nil { t.Fatal(err) }
	key := object.Object{Kind: object.LiteralNameKind, Value: "x"}
	outer, _ := object.NewDictionary(2)
	inner, _ := object.NewDictionary(2)
	if err := outer.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(1)}); err != nil { t.Fatal(err) }
	if err := inner.Put(key, object.Object{Kind: object.IntegerKind, Value: int64(2)}); err != nil { t.Fatal(err) }
	if _, err := stack.Current(); !errors.Is(err, ErrEmptyDictStack) { t.Fatalf("Current empty = %v", err) }
	if err := stack.Push(outer); err != nil { t.Fatal(err) }
	if err := stack.Push(inner); err != nil { t.Fatal(err) }
	if err := stack.Push(outer); !errors.Is(err, ErrStackOverflow) { t.Fatalf("Push overflow = %v", err) }
	if got, found, err := stack.Lookup(key); err != nil || !found || got.Value != int64(2) { t.Fatalf("Lookup shadowed = %#v, %v, %v", got, found, err) }
	if current, err := stack.Current(); err != nil || current != inner { t.Fatalf("Current = %p, %v", current, err) }
	if popped, err := stack.Pop(); err != nil || popped != inner { t.Fatalf("Pop = %p, %v", popped, err) }
	if got, found, err := stack.Lookup(key); err != nil || !found || got.Value != int64(1) { t.Fatalf("Lookup outer = %#v, %v, %v", got, found, err) }
	if _, err := stack.Pop(); err != nil { t.Fatal(err) }
	if _, err := stack.Pop(); !errors.Is(err, ErrEmptyDictStack) { t.Fatalf("Pop empty = %v", err) }
	if err := stack.Push(nil); err == nil { t.Fatal("nil dictionary accepted") }
}

func TestDictionaryStackLookupMissingAndNilReceiver(t *testing.T) {
	stack, _ := NewDictionaryStack(1)
	key := object.Object{Kind: object.LiteralNameKind, Value: "missing"}
	if _, found, err := stack.Lookup(key); err != nil || found { t.Fatalf("Lookup missing = %v, %v", found, err) }
	if _, err := NewDictionaryStack(-1); err == nil { t.Fatal("negative limit accepted") }
	var nilStack *DictionaryStack
	if nilStack.Len() != 0 { t.Fatal("nil Len unexpected") }
	if err := nilStack.Push(nil); err == nil { t.Fatal("nil receiver Push succeeded") }
	if _, err := nilStack.Pop(); err == nil { t.Fatal("nil receiver Pop succeeded") }
	if _, err := nilStack.Current(); !errors.Is(err, ErrEmptyDictStack) { t.Fatalf("nil Current = %v", err) }
	if _, _, err := nilStack.Lookup(key); err == nil { t.Fatal("nil Lookup succeeded") }
}

func TestExecutionContextBudget(t *testing.T) {
	context, err := NewExecutionContext(3, 2, 2)
	if err != nil { t.Fatal(err) }
	if context.RemainingBudget() != 2 || context.Steps() != 0 { t.Fatal("initial budget state unexpected") }
	if err := context.Tick(); err != nil { t.Fatal(err) }
	if context.RemainingBudget() != 1 || context.Steps() != 1 { t.Fatal("budget after first tick unexpected") }
	if err := context.Tick(); err != nil { t.Fatal(err) }
	if context.RemainingBudget() != 0 || context.Steps() != 2 { t.Fatal("budget after second tick unexpected") }
	if err := context.Tick(); !errors.Is(err, ErrExecutionLimit) { t.Fatalf("exhausted Tick = %v", err) }
	if _, err := NewExecutionContext(-1, 1, 1); err == nil { t.Fatal("invalid operand limit accepted") }
	if _, err := NewExecutionContext(1, -1, 1); err == nil { t.Fatal("invalid dictionary limit accepted") }
	if _, err := NewExecutionContext(1, 1, 0); err != nil { t.Fatalf("zero budget context: %v", err) }
	var nilContext *ExecutionContext
	if nilContext.Steps() != 0 || nilContext.RemainingBudget() != 0 { t.Fatal("nil context accessors unexpected") }
	if err := nilContext.Tick(); err == nil { t.Fatal("nil context Tick succeeded") }
}

func TestExecutionContextOwnsIndependentStacks(t *testing.T) {
	first, err := NewExecutionContext(1, 1, 5)
	if err != nil { t.Fatal(err) }
	second, err := NewExecutionContext(1, 1, 5)
	if err != nil { t.Fatal(err) }
	if err := first.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(9)}); err != nil { t.Fatal(err) }
	if first.OperandStack.Len() != 1 || second.OperandStack.Len() != 0 { t.Fatal("execution contexts share operand state") }
}

func TestDictionaryStackLookupPropagatesDictionaryKeyValidation(t *testing.T) {
	stack, err := NewDictionaryStack(1)
	if err != nil { t.Fatal(err) }
	dictionary, err := object.NewDictionary(1)
	if err != nil { t.Fatal(err) }
	if err := stack.Push(dictionary); err != nil { t.Fatal(err) }
	invalidKey := object.Object{Kind: object.LiteralNameKind, Value: 123}
	if _, _, err := stack.Lookup(invalidKey); err == nil {
		t.Fatal("Lookup accepted malformed dictionary key")
	}
}

func TestZeroCapacityStacksRejectPush(t *testing.T) {
	operands, err := NewOperandStack(0)
	if err != nil { t.Fatal(err) }
	if err := operands.Push(object.Object{Kind: object.NullKind}); !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("zero-capacity operand Push = %v", err)
	}
	dictionaries, err := NewDictionaryStack(0)
	if err != nil { t.Fatal(err) }
	dictionary, _ := object.NewDictionary(0)
	if err := dictionaries.Push(dictionary); !errors.Is(err, ErrStackOverflow) {
		t.Fatalf("zero-capacity dictionary Push = %v", err)
	}
}
