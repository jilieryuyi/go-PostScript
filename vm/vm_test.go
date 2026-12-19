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
	if got := stack.values[len(stack.values)-1]; got.Value != int64(2) {
		t.Fatalf("Peek top = %#v, %v", got, err)
	}
	if got, err := stack.At(1); err != nil || got.Value != int64(1) {
		t.Fatalf("At bottom index = %#v, %v", got, err)
	}
	if got := stack.values[len(stack.values)-1]; got.Value != int64(2) {
		t.Fatalf("At changed stack top: got %#v, want value 2", got)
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
	stack.Clear()
	if stack.Len() != 0 {
		t.Fatalf("Clear Len = %d", stack.Len())
	}
}