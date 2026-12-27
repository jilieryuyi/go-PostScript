package vm

import (
	"errors"
	"fmt"
	"testing"
)

func TestRuntimeErrorMatchesWrappedCause(t *testing.T) {
	sentinel := errors.New("sentinel execution cause")
	runtimeErr := &RuntimeError{
		Err: fmt.Errorf("vm: operator show: %w", sentinel),
	}
	if !errors.Is(runtimeErr, sentinel) {
		t.Fatalf("errors.Is(RuntimeError, cause) = false, want true")
	}
	var got *RuntimeError
	if !errors.As(runtimeErr, &got) || got != runtimeErr {
		t.Fatalf("errors.As(RuntimeError) = %p, want %p", got, runtimeErr)
	}
}

func TestRuntimeErrorMatchesCauseThroughNestedRuntimeErrors(t *testing.T) {
	sentinel := errors.New("nested execution cause")
	inner := &RuntimeError{Err: fmt.Errorf("vm: operator show: %w", sentinel)}
	outer := &RuntimeError{Err: fmt.Errorf("vm: nested procedure: %w", inner)}
	if !errors.Is(outer, sentinel) {
		t.Fatal("errors.Is did not find cause through nested RuntimeError wrappers")
	}
}
