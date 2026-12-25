package vm

import (
	"errors"
	"testing"

	"github.com/jilieryuyi/go-PostScript/object"
)

func TestVMStringCreationIntervalsAndSearchOperators(t *testing.T) {
	t.Run("string creation validation and success", func(t *testing.T) {
		for _, value := range []object.Object{
			{Kind: object.IntegerKind, Value: int64(-1)},
			{Kind: object.RealKind, Value: 1.5},
			{Kind: object.IntegerKind, Value: "bad"},
		} {
			context, _ := NewExecutionContext(4, 4, 20)
			_ = context.OperandStack.Push(value)
			if err := operatorString(context); err == nil {
				t.Errorf("string accepted size %#v", value)
			}
		}
		context, _ := NewExecutionContext(4, 4, 20)
		_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(3)})
		if err := operatorString(context); err != nil {
			t.Fatal(err)
		}
		if got, _ := context.OperandStack.Peek(0); got.Kind != object.StringKind || got.Value.(*object.String).Len() != 3 {
			t.Fatalf("string result = %#v; want three-byte string", got)
		}
	})

	t.Run("getinterval array string and invalid ranges", func(t *testing.T) {
		array, _ := object.NewArray(3)
		for i := 0; i < 3; i++ {
			_ = array.Put(i, object.Object{Kind: object.IntegerKind, Value: int64(i + 1)})
		}
		context, _ := NewExecutionContext(4, 4, 20)
		_ = context.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: array})
		_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
		_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(2)})
		if err := operatorGetInterval(context); err != nil {
			t.Fatal(err)
		}
		got, _ := context.OperandStack.Peek(0)
		view, ok := got.Value.(*object.Array)
		if !ok || view == nil || view.Len() != 2 {
			t.Fatalf("array getinterval = %#v", got)
		}

		stringContext, _ := NewExecutionContext(4, 4, 20)
		_ = stringContext.OperandStack.Push(object.Object{Kind: object.StringKind, Value: object.NewString([]byte("abcd"))})
		_ = stringContext.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
		_ = stringContext.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(2)})
		if err := operatorGetInterval(stringContext); err != nil {
			t.Fatal(err)
		}
		gotInterval, _ := stringContext.OperandStack.Peek(0)
		intervalText, intervalErr := gotInterval.Value.(*object.String).Text()
		if intervalErr != nil || intervalText != "bc" {
			t.Fatalf("string getinterval = %q, %v; want bc", intervalText, intervalErr)
		}

		for _, tc := range []struct {
			start, count int64
		}{
			{start: -1, count: 1},
			{start: 2, count: 2},
		} {
			bad, _ := NewExecutionContext(4, 4, 20)
			_ = bad.OperandStack.Push(object.Object{Kind: object.StringKind, Value: object.NewString([]byte("abc"))})
			_ = bad.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: tc.start})
			_ = bad.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: tc.count})
			if err := operatorGetInterval(bad); err == nil {
				t.Errorf("getinterval accepted range %d,%d", tc.start, tc.count)
			}
		}
	})

	t.Run("putinterval array string and invalid destination", func(t *testing.T) {
		destination, _ := object.NewArray(4)
		source, _ := object.NewArray(2)
		_ = source.Put(0, object.Object{Kind: object.IntegerKind, Value: int64(7)})
		_ = source.Put(1, object.Object{Kind: object.IntegerKind, Value: int64(8)})
		context, _ := NewExecutionContext(4, 4, 20)
		_ = context.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: destination})
		_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
		_ = context.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: source})
		if err := operatorPutInterval(context); err != nil {
			t.Fatal(err)
		}
		if got, _ := destination.Get(1); got.Value != int64(7) {
			t.Fatalf("putinterval array result = %#v; want 7", got)
		}

		stringDestination := object.NewString([]byte("...."))
		stringSource := object.NewString([]byte("xy"))
		stringContext, _ := NewExecutionContext(4, 4, 20)
		_ = stringContext.OperandStack.Push(object.Object{Kind: object.StringKind, Value: stringDestination})
		_ = stringContext.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
		_ = stringContext.OperandStack.Push(object.Object{Kind: object.StringKind, Value: stringSource})
		if err := operatorPutInterval(stringContext); err != nil {
			t.Fatal(err)
		}
		if got, _ := stringDestination.Text(); got != ".xy." {
			t.Fatalf("putinterval string result = %q; want .xy.", got)
		}

		readOnly := object.NewString([]byte(".."))
		_ = readOnly.SetAccess(object.ReadOnly)
		denied, _ := NewExecutionContext(4, 4, 20)
		_ = denied.OperandStack.Push(object.Object{Kind: object.StringKind, Value: readOnly})
		_ = denied.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(0)})
		_ = denied.OperandStack.Push(object.Object{Kind: object.StringKind, Value: stringSource})
		if err := operatorPutInterval(denied); err == nil {
			t.Fatal("putinterval modified read-only string")
		}
		invalid, _ := NewExecutionContext(4, 4, 20)
		_ = invalid.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
		_ = invalid.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(0)})
		_ = invalid.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
		if err := operatorPutInterval(invalid); err == nil {
			t.Fatal("putinterval accepted non-composite destination")
		}
	})

	t.Run("search and anchorsearch result layouts", func(t *testing.T) {
		context, _ := NewExecutionContext(8, 4, 20)
		_ = context.OperandStack.Push(object.Object{Kind: object.StringKind, Value: object.NewString([]byte("abcabc"))})
		_ = context.OperandStack.Push(object.Object{Kind: object.StringKind, Value: object.NewString([]byte("bc"))})
		if err := operatorSearch(context); err != nil {
			t.Fatal(err)
		}
		flag, _ := context.OperandStack.Peek(0)
		pre, _ := context.OperandStack.Peek(1)
		match, _ := context.OperandStack.Peek(2)
		post, _ := context.OperandStack.Peek(3)
		if flag.Value != true {
			t.Fatalf("search flag = %#v; want true", flag)
		}
		if text, _ := pre.Value.(*object.String).Text(); text != "a" {
			t.Fatalf("search pre = %q; want a", text)
		}
		if text, _ := match.Value.(*object.String).Text(); text != "bc" {
			t.Fatalf("search match = %q; want bc", text)
		}
		if text, _ := post.Value.(*object.String).Text(); text != "abc" {
			t.Fatalf("search post = %q; want abc", text)
		}

		anchored, _ := NewExecutionContext(8, 4, 20)
		_ = anchored.OperandStack.Push(object.Object{Kind: object.StringKind, Value: object.NewString([]byte("prefix"))})
		_ = anchored.OperandStack.Push(object.Object{Kind: object.StringKind, Value: object.NewString([]byte("pre"))})
		if err := operatorAnchorSearch(anchored); err != nil {
			t.Fatal(err)
		}
		if got, _ := anchored.OperandStack.Peek(0); got.Value != true {
			t.Fatalf("anchorsearch flag = %#v; want true", got)
		}

		missing, _ := NewExecutionContext(4, 4, 20)
		source := object.NewString([]byte("abc"))
		_ = missing.OperandStack.Push(object.Object{Kind: object.StringKind, Value: source})
		_ = missing.OperandStack.Push(object.Object{Kind: object.StringKind, Value: object.NewString([]byte("z"))})
		if err := operatorSearch(missing); err != nil {
			t.Fatal(err)
		}
		flag, _ = missing.OperandStack.Peek(0)
		remaining, _ := missing.OperandStack.Peek(1)
		if flag.Value != false || remaining.Value != source {
			t.Fatalf("search miss = %#v / %#v", remaining, flag)
		}
	})

	t.Run("search stack overflow is atomic", func(t *testing.T) {
		context, _ := NewExecutionContext(3, 4, 20)
		_ = context.OperandStack.Push(object.Object{Kind: object.StringKind, Value: object.NewString([]byte("abc"))})
		_ = context.OperandStack.Push(object.Object{Kind: object.StringKind, Value: object.NewString([]byte("b"))})
		if err := operatorSearch(context); !errors.Is(err, ErrStackOverflow) {
			t.Fatalf("search overflow = %v; want ErrStackOverflow", err)
		}
		if context.OperandStack.Len() != 2 {
			t.Fatalf("search overflow changed stack depth to %d", context.OperandStack.Len())
		}
	})
}

func TestVMConvertToStringOperators(t *testing.T) {
	t.Run("cvs formatting and buffer failures", func(t *testing.T) {
		context, _ := NewExecutionContext(4, 4, 20)
		_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(42)})
		_ = context.OperandStack.Push(object.Object{Kind: object.StringKind, Value: object.NewString([]byte("...."))})
		if err := operatorCVS(context); err != nil {
			t.Fatal(err)
		}
		cvsResult, _ := context.OperandStack.Peek(0)
		cvsText, cvsErr := cvsResult.Value.(*object.String).Text()
		if cvsErr != nil || cvsText != "42" {
			t.Fatalf("cvs result = %q, %v; want 42", cvsText, cvsErr)
		}
		bad, _ := NewExecutionContext(4, 4, 20)
		_ = bad.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
		_ = bad.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(2)})
		if err := operatorCVS(bad); err == nil {
			t.Fatal("cvs accepted non-string buffer")
		}
	})

	t.Run("cvrs radix validation and success", func(t *testing.T) {
		for _, radix := range []int64{1, 37} {
			context, _ := NewExecutionContext(4, 4, 20)
			_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(255)})
			_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: radix})
			_ = context.OperandStack.Push(object.Object{Kind: object.StringKind, Value: object.NewString([]byte("...."))})
			if err := operatorCVRS(context); err == nil {
				t.Errorf("cvrs accepted radix %d", radix)
			}
		}
		context, _ := NewExecutionContext(4, 4, 20)
		_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(255)})
		_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(16)})
		_ = context.OperandStack.Push(object.Object{Kind: object.StringKind, Value: object.NewString([]byte("...."))})
		if err := operatorCVRS(context); err != nil {
			t.Fatal(err)
		}
		cvrsResult, _ := context.OperandStack.Peek(0)
		cvrsText, cvrsErr := cvrsResult.Value.(*object.String).Text()
		if cvrsErr != nil || cvrsText != "ff" {
			t.Fatalf("cvrs result = %q, %v; want ff", cvrsText, cvrsErr)
		}
	})
}
