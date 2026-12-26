package vm

import (
	"context"
	"errors"
	"testing"

	"github.com/jilieryuyi/go-PostScript/object"
)

func TestExecuteWithOptionsHonorsContextCancellation(t *testing.T) {
	t.Run("already canceled", func(t *testing.T) {
		vmContext, err := NewExecutionContext(8, 8, 32)
		if err != nil {
			t.Fatal(err)
		}
		interpreter, err := NewInterpreter(vmContext, NewOperatorRegistry(), 8)
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		program := &object.Program{Objects: []object.Object{
			{Kind: object.IntegerKind, Value: int64(11)},
		}}
		err = interpreter.ExecuteWithOptions(program, ExecuteOptions{Context: ctx})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("ExecuteWithOptions error = %v; want context.Canceled", err)
		}
		if vmContext.OperandStack.Len() != 0 {
			t.Fatalf("canceled execution changed operand stack depth to %d", vmContext.OperandStack.Len())
		}
	})

	t.Run("canceled between objects", func(t *testing.T) {
		vmContext, err := NewExecutionContext(8, 8, 32)
		if err != nil {
			t.Fatal(err)
		}
		ctx, cancel := context.WithCancel(context.Background())
		registry := NewOperatorRegistry()
		if err := registry.Register("cancel-execution-context", func(*ExecutionContext) error {
			cancel()
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		interpreter, err := NewInterpreter(vmContext, registry, 8)
		if err != nil {
			t.Fatal(err)
		}
		program := &object.Program{Objects: []object.Object{
			{Kind: object.OperatorKind, Value: "cancel-execution-context"},
			{Kind: object.IntegerKind, Value: int64(12)},
		}}
		err = interpreter.ExecuteWithOptions(program, ExecuteOptions{Context: ctx})
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("ExecuteWithOptions error = %v; want context.Canceled", err)
		}
		if vmContext.OperandStack.Len() != 0 {
			t.Fatalf("object after cancellation executed; operand stack depth = %d", vmContext.OperandStack.Len())
		}
	})
}

func TestExecuteWithOptionsHonorsCancellationAfterFinalObject(t *testing.T) {
	vmContext, err := NewExecutionContext(8, 8, 32)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	registry := NewOperatorRegistry()
	if err := registry.Register("cancel-after-final-object", func(*ExecutionContext) error {
		cancel()
		return nil
	}); err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(vmContext, registry, 8)
	if err != nil {
		t.Fatal(err)
	}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.OperatorKind, Value: "cancel-after-final-object"},
	}}
	err = interpreter.ExecuteWithOptions(program, ExecuteOptions{Context: ctx})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("ExecuteWithOptions error = %v; want context.Canceled", err)
	}
	if vmContext.OperandStack.Len() != 0 {
		t.Fatalf("final cancellation changed operand stack depth to %d", vmContext.OperandStack.Len())
	}
}
