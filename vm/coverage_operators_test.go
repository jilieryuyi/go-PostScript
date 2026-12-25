package vm

import (
	"bytes"
	"errors"
	"io"
	"math"
	"testing"

	"github.com/jilieryuyi/go-PostScript/object"
)

func TestVMNumericBooleanBitwiseAndRandomOperatorBranches(t *testing.T) {
	t.Run("boolean and integer logical operators", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			op    string
			left  object.Object
			right object.Object
			want  interface{}
		}{
			{name: "boolean and", op: "and", left: object.Object{Kind: object.BooleanKind, Value: true}, right: object.Object{Kind: object.BooleanKind, Value: false}, want: false},
			{name: "boolean or", op: "or", left: object.Object{Kind: object.BooleanKind, Value: true}, right: object.Object{Kind: object.BooleanKind, Value: false}, want: true},
			{name: "boolean xor", op: "xor", left: object.Object{Kind: object.BooleanKind, Value: true}, right: object.Object{Kind: object.BooleanKind, Value: true}, want: false},
			{name: "integer and", op: "and", left: object.Object{Kind: object.IntegerKind, Value: int64(6)}, right: object.Object{Kind: object.IntegerKind, Value: int64(3)}, want: int64(2)},
			{name: "integer or", op: "or", left: object.Object{Kind: object.IntegerKind, Value: int64(4)}, right: object.Object{Kind: object.IntegerKind, Value: int64(1)}, want: int64(5)},
			{name: "integer xor", op: "xor", left: object.Object{Kind: object.IntegerKind, Value: int64(7)}, right: object.Object{Kind: object.IntegerKind, Value: int64(3)}, want: int64(4)},
		} {
			t.Run(tc.name, func(t *testing.T) {
				context, _ := NewExecutionContext(4, 4, 20)
				_ = context.OperandStack.Push(tc.left)
				_ = context.OperandStack.Push(tc.right)
				if err := booleanOrIntegerBinary(context, tc.op); err != nil {
					t.Fatal(err)
				}
				got, _ := context.OperandStack.Peek(0)
				if got.Value != tc.want {
					t.Fatalf("%s result = %#v; want %#v", tc.op, got.Value, tc.want)
				}
			})
		}
		context, _ := NewExecutionContext(4, 4, 20)
		_ = context.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: true})
		_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
		if err := booleanOrIntegerBinary(context, "and"); err == nil {
			t.Fatal("logical operator accepted mixed operand kinds")
		}
	})

	t.Run("not and bitshift boundaries", func(t *testing.T) {
		for _, tc := range []struct {
			value object.Object
			want  interface{}
		}{
			{value: object.Object{Kind: object.BooleanKind, Value: true}, want: false},
			{value: object.Object{Kind: object.IntegerKind, Value: int64(0)}, want: int64(-1)},
		} {
			context, _ := NewExecutionContext(4, 4, 20)
			_ = context.OperandStack.Push(tc.value)
			if err := operatorNot(context); err != nil {
				t.Fatal(err)
			}
			if got, _ := context.OperandStack.Peek(0); got.Value != tc.want {
				t.Fatalf("not result = %#v; want %#v", got.Value, tc.want)
			}
		}
		badNot, _ := NewExecutionContext(4, 4, 20)
		_ = badNot.OperandStack.Push(object.Object{Kind: object.BooleanKind, Value: "bad"})
		if err := operatorNot(badNot); err == nil {
			t.Fatal("not accepted malformed boolean")
		}
		for _, tc := range []struct {
			value, shift int64
			want         int64
		}{
			{value: 3, shift: 1, want: 6},
			{value: -8, shift: -1, want: -4},
			{value: 3, shift: 64, want: 0},
			{value: -3, shift: -64, want: -1},
			{value: 3, shift: math.MinInt64, want: 0},
		} {
			context, _ := NewExecutionContext(4, 4, 20)
			_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: tc.value})
			_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: tc.shift})
			if err := operatorBitshift(context); err != nil {
				t.Fatal(err)
			}
			if got, _ := context.OperandStack.Peek(0); got.Value != tc.want {
				t.Errorf("bitshift(%d,%d) = %#v; want %d", tc.value, tc.shift, got.Value, tc.want)
			}
		}
	})

	t.Run("integer division and modulo", func(t *testing.T) {
		for _, tc := range []struct {
			name  string
			op    string
			left  int64
			right int64
			want  int64
			fail  error
		}{
			{name: "idiv success", op: "idiv", left: 7, right: 3, want: 2},
			{name: "mod success", op: "mod", left: 7, right: 3, want: 1},
			{name: "idiv zero", op: "idiv", left: 1, right: 0, fail: ErrUndefinedResult},
			{name: "mod zero", op: "mod", left: 1, right: 0, fail: ErrUndefinedResult},
			{name: "idiv overflow", op: "idiv", left: math.MinInt64, right: -1, fail: ErrRangeCheck},
		} {
			t.Run(tc.name, func(t *testing.T) {
				context, _ := NewExecutionContext(4, 4, 20)
				_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: tc.left})
				_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: tc.right})
				err := integerDivisionOperator(context, tc.op)
				if tc.fail != nil {
					if !errors.Is(err, tc.fail) {
						t.Fatalf("integer division error = %v; want %v", err, tc.fail)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				if got, _ := context.OperandStack.Peek(0); got.Value != tc.want {
					t.Fatalf("integer division result = %#v; want %d", got.Value, tc.want)
				}
			})
		}
	})

	t.Run("unary numeric domains and overflow", func(t *testing.T) {
		for _, tc := range []struct {
			op    string
			value object.Object
			fail  error
		}{
			{op: "neg", value: object.Object{Kind: object.IntegerKind, Value: int64(math.MinInt64)}, fail: ErrRangeCheck},
			{op: "abs", value: object.Object{Kind: object.IntegerKind, Value: int64(math.MinInt64)}, fail: ErrRangeCheck},
			{op: "sqrt", value: object.Object{Kind: object.RealKind, Value: -1.0}, fail: ErrUndefinedResult},
			{op: "ln", value: object.Object{Kind: object.RealKind, Value: 0.0}, fail: ErrUndefinedResult},
			{op: "log", value: object.Object{Kind: object.RealKind, Value: -1.0}, fail: ErrUndefinedResult},
			{op: "sin", value: object.Object{Kind: object.RealKind, Value: math.NaN()}, fail: ErrRangeCheck},
			{op: "sqrt", value: object.Object{Kind: object.NameKind, Value: "x"}, fail: ErrTypeCheck},
		} {
			t.Run(tc.op, func(t *testing.T) {
				context, _ := NewExecutionContext(4, 4, 20)
				_ = context.OperandStack.Push(tc.value)
				err := unaryNumericOperator(context, tc.op)
				if !errors.Is(err, tc.fail) {
					t.Fatalf("%s(%#v) = %v; want %v", tc.op, tc.value, err, tc.fail)
				}
			})
		}
	})

	t.Run("binary math atan and exp", func(t *testing.T) {
		for _, tc := range []struct {
			op          string
			left, right float64
			fail        error
		}{
			{op: "atan", left: 1, right: 1},
			{op: "atan", left: 0, right: 0, fail: ErrUndefinedResult},
			{op: "exp", left: 2, right: 3},
			{op: "exp", left: 0, right: -1, fail: ErrUndefinedResult},
			{op: "exp", left: 10, right: 1000, fail: ErrRangeCheck},
		} {
			context, _ := NewExecutionContext(4, 4, 20)
			_ = context.OperandStack.Push(object.Object{Kind: object.RealKind, Value: tc.left})
			_ = context.OperandStack.Push(object.Object{Kind: object.RealKind, Value: tc.right})
			err := binaryNumericMathOperator(context, tc.op)
			if tc.fail != nil {
				if !errors.Is(err, tc.fail) {
					t.Errorf("%s(%v,%v) = %v; want %v", tc.op, tc.left, tc.right, err, tc.fail)
				}
			} else if err != nil {
				t.Errorf("%s(%v,%v): %v", tc.op, tc.left, tc.right, err)
			}
		}
	})

	t.Run("random state operations", func(t *testing.T) {
		context, _ := NewExecutionContext(4, 4, 20)
		initial := context.randomState
		if err := operatorRRand(context); err != nil {
			t.Fatal(err)
		}
		if got, _ := context.OperandStack.Peek(0); got.Value != int64(initial) {
			t.Fatalf("rrand = %#v; want %d", got, initial)
		}
		context.OperandStack.Clear()
		_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(-1)})
		if err := operatorSRand(context); err != nil {
			t.Fatal(err)
		}
		if context.randomState != uint32(randomStateMask) {
			t.Fatalf("srand(-1) state = %d; want %d", context.randomState, randomStateMask)
		}
		if err := operatorRand(context); err != nil {
			t.Fatal(err)
		}
		if context.randomState == uint32(randomStateMask) {
			t.Fatal("rand did not advance state")
		}
		overflow, _ := NewExecutionContext(1, 4, 20)
		_ = overflow.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
		if err := operatorRand(overflow); !errors.Is(err, ErrStackOverflow) {
			t.Fatalf("rand full stack = %v; want ErrStackOverflow", err)
		}
	})
}

func TestVMArithmeticAndRelationalOperatorBranches(t *testing.T) {
	for _, tc := range []struct {
		name  string
		op    OperatorFunc
		left  object.Object
		right object.Object
		want  interface{}
		fail  error
	}{
		{name: "add integer", op: operatorAdd, left: object.Object{Kind: object.IntegerKind, Value: int64(2)}, right: object.Object{Kind: object.IntegerKind, Value: int64(3)}, want: int64(5)},
		{name: "sub integer", op: operatorSub, left: object.Object{Kind: object.IntegerKind, Value: int64(5)}, right: object.Object{Kind: object.IntegerKind, Value: int64(2)}, want: int64(3)},
		{name: "mul integer", op: operatorMul, left: object.Object{Kind: object.IntegerKind, Value: int64(3)}, right: object.Object{Kind: object.IntegerKind, Value: int64(4)}, want: int64(12)},
		{name: "add typecheck", op: operatorAdd, left: object.Object{Kind: object.BooleanKind, Value: true}, right: object.Object{Kind: object.IntegerKind, Value: int64(1)}, fail: ErrTypeCheck},
		{name: "add promotes overflow", op: operatorAdd, left: object.Object{Kind: object.IntegerKind, Value: int64(math.MaxInt64)}, right: object.Object{Kind: object.IntegerKind, Value: int64(1)}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			context, _ := NewExecutionContext(4, 4, 20)
			_ = context.OperandStack.Push(tc.left)
			_ = context.OperandStack.Push(tc.right)
			err := tc.op(context)
			if tc.fail != nil {
				if !errors.Is(err, tc.fail) {
					t.Fatalf("operator error = %v; want %v", err, tc.fail)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			got, _ := context.OperandStack.Peek(0)
			if tc.want != nil && got.Value != tc.want {
				t.Fatalf("operator result = %#v; want %#v", got.Value, tc.want)
			}
			if tc.name == "add promotes overflow" && got.Kind != object.RealKind {
				t.Fatalf("overflow result kind = %s; want real", got.Kind)
			}
		})
	}

	for _, tc := range []struct {
		name  string
		op    string
		left  int64
		right int64
		want  bool
	}{
		{name: "lt", op: "lt", left: 1, right: 2, want: true},
		{name: "le", op: "le", left: 2, right: 2, want: true},
		{name: "gt", op: "gt", left: 3, right: 2, want: true},
		{name: "ge", op: "ge", left: 2, right: 2, want: true},
	} {
		context, _ := NewExecutionContext(4, 4, 20)
		_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: tc.left})
		_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: tc.right})
		if err := relationalOperator(context, tc.op); err != nil {
			t.Fatalf("%s: %v", tc.op, err)
		}
		if got, _ := context.OperandStack.Peek(0); got.Value != tc.want {
			t.Errorf("%s result = %#v; want %v", tc.op, got.Value, tc.want)
		}
	}
}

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


type operatorCoverageShortWriter struct{}
func (operatorCoverageShortWriter) Write(p []byte) (int, error) { if len(p)==0{return 0,nil}; return len(p)-1,nil }

type operatorCoverageFailingCloser struct{ err error }
func (c operatorCoverageFailingCloser) Close() error { return c.err }

type operatorCoverageFailingFlusher struct{ err error }
func (f operatorCoverageFailingFlusher) Write(p []byte) (int, error) { return len(p), nil }
func (f operatorCoverageFailingFlusher) Flush() error { return f.err }

type operatorCoverageErrorReader struct{ err error }
func (r operatorCoverageErrorReader) Read([]byte) (int, error) { return 0, r.err }

func TestVMFileReadWriteCloseFlushOperatorBranches(t *testing.T) {
	t.Run("bytesavailable valid and invalid", func(t *testing.T) {
		file, _ := object.NewFile(bytes.NewBufferString("abc"), nil, nil, object.FileReadOnly)
		context, _ := NewExecutionContext(4, 4, 20)
		_ = context.OperandStack.Push(object.Object{Kind: object.FileKind, Value: file})
		if err := operatorBytesAvailable(context); err != nil {
			t.Fatal(err)
		}
		if got, _ := context.OperandStack.Peek(0); got.Value != int64(3) {
			t.Fatalf("bytesavailable = %#v; want 3", got)
		}
		bad, _ := NewExecutionContext(4, 4, 20)
		_ = bad.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
		if err := operatorBytesAvailable(bad); err == nil {
			t.Fatal("bytesavailable accepted non-file")
		}
	})

	t.Run("read success EOF access error and stack rollback", func(t *testing.T) {
		file, _ := object.NewFile(bytes.NewBufferString("A"), nil, nil, object.FileReadOnly)
		context, _ := NewExecutionContext(2, 4, 20)
		_ = context.OperandStack.Push(object.Object{Kind: object.FileKind, Value: file})
		if err := operatorRead(context); err != nil {
			t.Fatal(err)
		}
		flag, _ := context.OperandStack.Peek(0)
		char, _ := context.OperandStack.Peek(1)
		if flag.Value != true || char.Value != int64('A') {
			t.Fatalf("read result = %#v / %#v", char, flag)
		}

		eofFile, _ := object.NewFile(bytes.NewReader(nil), nil, nil, object.FileReadOnly)
		eof, _ := NewExecutionContext(2, 4, 20)
		_ = eof.OperandStack.Push(object.Object{Kind: object.FileKind, Value: eofFile})
		if err := operatorRead(eof); err != nil {
			t.Fatal(err)
		}
		if got, _ := eof.OperandStack.Peek(0); got.Value != false {
			t.Fatalf("read EOF result = %#v; want false", got)
		}

		writeOnly, _ := object.NewFile(nil, &bytes.Buffer{}, nil, object.FileWriteOnly)
		denied, _ := NewExecutionContext(2, 4, 20)
		_ = denied.OperandStack.Push(object.Object{Kind: object.FileKind, Value: writeOnly})
		if err := operatorRead(denied); err == nil {
			t.Fatal("read accepted write-only file")
		}

		overflowFile, _ := object.NewFile(bytes.NewBufferString("B"), nil, nil, object.FileReadOnly)
		overflow, _ := NewExecutionContext(1, 4, 20)
		_ = overflow.OperandStack.Push(object.Object{Kind: object.FileKind, Value: overflowFile})
		if err := operatorRead(overflow); !errors.Is(err, ErrStackOverflow) {
			t.Fatalf("read overflow = %v; want ErrStackOverflow", err)
		}
		var restored [1]byte
		if n, err := overflowFile.Read(restored[:]); n != 1 || err != nil || restored[0] != 'B' {
			t.Fatalf("read overflow did not restore byte: %d %q %v", n, restored, err)
		}
	})

	t.Run("write success range and short writer", func(t *testing.T) {
		var output bytes.Buffer
		file, _ := object.NewFile(nil, &output, nil, object.FileWriteOnly)
		context, _ := NewExecutionContext(4, 4, 20)
		_ = context.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64('Z')})
		_ = context.OperandStack.Push(object.Object{Kind: object.FileKind, Value: file})
		if err := operatorWrite(context); err != nil {
			t.Fatal(err)
		}
		if output.String() != "Z" || context.OperandStack.Len() != 0 {
			t.Fatalf("write output=%q stack=%d", output.String(), context.OperandStack.Len())
		}

		for _, value := range []object.Object{
			{Kind: object.IntegerKind, Value: int64(-1)},
			{Kind: object.IntegerKind, Value: int64(256)},
			{Kind: object.BooleanKind, Value: true},
		} {
			badFile, _ := object.NewFile(nil, &bytes.Buffer{}, nil, object.FileWriteOnly)
			bad, _ := NewExecutionContext(4, 4, 20)
			_ = bad.OperandStack.Push(value)
			_ = bad.OperandStack.Push(object.Object{Kind: object.FileKind, Value: badFile})
			if err := operatorWrite(bad); err == nil {
				t.Errorf("write accepted byte operand %#v", value)
			}
		}
		shortFile, _ := object.NewFile(nil, operatorCoverageShortWriter{}, nil, object.FileWriteOnly)
		short, _ := NewExecutionContext(4, 4, 20)
		_ = short.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(65)})
		_ = short.OperandStack.Push(object.Object{Kind: object.FileKind, Value: shortFile})
		if err := operatorWrite(short); !errors.Is(err, io.ErrShortWrite) {
			t.Fatalf("write short writer = %v; want io.ErrShortWrite", err)
		}
	})

	t.Run("writestring and writehexstring", func(t *testing.T) {
		var output bytes.Buffer
		file, _ := object.NewFile(nil, &output, nil, object.FileWriteOnly)
		context, _ := NewExecutionContext(4, 4, 20)
		_ = context.OperandStack.Push(object.Object{Kind: object.StringKind, Value: "raw"})
		_ = context.OperandStack.Push(object.Object{Kind: object.FileKind, Value: file})
		if err := operatorWriteString(context); err != nil {
			t.Fatal(err)
		}
		if output.String() != "raw" || context.OperandStack.Len() != 0 {
			t.Fatalf("writestring output=%q stack=%d", output.String(), context.OperandStack.Len())
		}

		output.Reset()
		hexFile, _ := object.NewFile(nil, &output, nil, object.FileWriteOnly)
		hexContext, _ := NewExecutionContext(4, 4, 20)
		_ = hexContext.OperandStack.Push(object.Object{Kind: object.StringKind, Value: "Az"})
		_ = hexContext.OperandStack.Push(object.Object{Kind: object.FileKind, Value: hexFile})
		if err := operatorWriteHexString(hexContext); err != nil {
			t.Fatal(err)
		}
		if output.String() != "417A" {
			t.Fatalf("writehexstring output = %q; want 417A", output.String())
		}

		bad, _ := NewExecutionContext(4, 4, 20)
		_ = bad.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
		_ = bad.OperandStack.Push(object.Object{Kind: object.FileKind, Value: file})
		if err := operatorWriteString(bad); err == nil {
			t.Fatal("writestring accepted non-string")
		}
	})

	t.Run("closefile and flushfile failures preserve operand", func(t *testing.T) {
		closeFailure := errors.New("close failure")
		closeFile, _ := object.NewFile(bytes.NewReader(nil), nil, operatorCoverageFailingCloser{err: closeFailure}, object.FileReadOnly)
		closeContext, _ := NewExecutionContext(4, 4, 20)
		_ = closeContext.OperandStack.Push(object.Object{Kind: object.FileKind, Value: closeFile})
		if err := operatorCloseFile(closeContext); !errors.Is(err, closeFailure) {
			t.Fatalf("closefile error = %v; want close failure", err)
		}
		if closeContext.OperandStack.Len() != 1 {
			t.Fatal("closefile consumed file operand after close failure")
		}

		flushFailure := errors.New("flush failure")
		flushFile, _ := object.NewFile(nil, operatorCoverageFailingFlusher{err: flushFailure}, nil, object.FileWriteOnly)
		flushContext, _ := NewExecutionContext(4, 4, 20)
		_ = flushContext.OperandStack.Push(object.Object{Kind: object.FileKind, Value: flushFile})
		if err := operatorFlushFile(flushContext); !errors.Is(err, flushFailure) {
			t.Fatalf("flushfile error = %v; want flush failure", err)
		}
		if flushContext.OperandStack.Len() != 1 {
			t.Fatal("flushfile consumed file operand after flush failure")
		}
	})

	t.Run("closefile and flushfile success", func(t *testing.T) {
		closeFile, _ := object.NewFile(bytes.NewReader(nil), nil, nil, object.FileReadOnly)
		closeContext, _ := NewExecutionContext(4, 4, 20)
		_ = closeContext.OperandStack.Push(object.Object{Kind: object.FileKind, Value: closeFile})
		if err := operatorCloseFile(closeContext); err != nil || closeContext.OperandStack.Len() != 0 {
			t.Fatalf("closefile success = %v stack=%d", err, closeContext.OperandStack.Len())
		}
		var output bytes.Buffer
		flushFile, _ := object.NewFile(nil, &output, nil, object.FileWriteOnly)
		flushContext, _ := NewExecutionContext(4, 4, 20)
		_ = flushContext.OperandStack.Push(object.Object{Kind: object.FileKind, Value: flushFile})
		if err := operatorFlushFile(flushContext); err != nil || flushContext.OperandStack.Len() != 0 {
			t.Fatalf("flushfile success = %v stack=%d", err, flushContext.OperandStack.Len())
		}
	})

	t.Run("read propagates non-EOF reader error", func(t *testing.T) {
		readFailure := errors.New("read failure")
		file, _ := object.NewFile(operatorCoverageErrorReader{err: readFailure}, nil, nil, object.FileReadOnly)
		context, _ := NewExecutionContext(4, 4, 20)
		_ = context.OperandStack.Push(object.Object{Kind: object.FileKind, Value: file})
		if err := operatorRead(context); !errors.Is(err, readFailure) {
			t.Fatalf("read error = %v; want read failure", err)
		}
	})
}


func TestVMBindNestedCompositeAndCycleBranches(t *testing.T) {
	context := newInitializedOperatorCoverageContext(t, 16, 4)
	operatorValue := object.Object{Kind: object.OperatorKind, Value: "noop"}
	if err := context.UserDictionary.Put(object.Object{Kind: object.LiteralNameKind, Value: "bound"}, operatorValue); err != nil {
		t.Fatal(err)
	}
	children := []object.Object{
		{Kind: object.NameKind, Value: "bound", Executable: true},
		{Kind: object.NameKind, Value: "literal", Executable: false},
		{Kind: object.LiteralNameKind, Value: "bound", Executable: true},
		{Kind: object.NameKind, Value: "missing", Executable: true},
	}
	bound, err := bindChildrenWithRootIdentity(context, children, &object.Identity{})
	if err != nil {
		t.Fatal(err)
	}
	if bound[0].Kind != object.OperatorKind || bound[1].Kind != object.NameKind || bound[2].Kind != object.LiteralNameKind || bound[3].Kind != object.NameKind {
		t.Fatalf("bind result kinds = %s, %s, %s, %s", bound[0].Kind, bound[1].Kind, bound[2].Kind, bound[3].Kind)
	}

	t.Run("malformed executable name", func(t *testing.T) {
		if _, err := bindChildrenWithRootIdentity(context, []object.Object{{Kind: object.NameKind, Value: 1, Executable: true}}, nil); err == nil {
			t.Fatal("bind accepted malformed executable name")
		}
	})
	t.Run("missing context and dictionary stack", func(t *testing.T) {
		if _, err := bindChildrenWithActivePath(nil, nil, map[any]bool{}, &[]pendingArrayBind{}); err == nil {
			t.Fatal("bind accepted nil context")
		}
		incomplete := &ExecutionContext{}
		if _, err := bindChildrenWithActivePath(incomplete, nil, map[any]bool{}, &[]pendingArrayBind{}); err == nil {
			t.Fatal("bind accepted missing dictionary stack")
		}
	})
	t.Run("cyclic procedure identity", func(t *testing.T) {
		identity := &object.Identity{}
		root := object.Object{Kind: object.ProcedureKind, Identity: identity}
		root.Children = []object.Object{{Kind: object.ProcedureKind, Identity: identity, Children: []object.Object{}}}
		if _, err := bindChildrenWithRootIdentity(context, root.Children, identity); err == nil {
			t.Fatal("bind accepted cyclic procedure identity")
		}
	})
	t.Run("nil malformed and read-only executable arrays", func(t *testing.T) {
		for _, value := range []object.Object{
			{Kind: object.ArrayKind, Executable: true, Value: (*object.Array)(nil)},
			{Kind: object.ArrayKind, Executable: true, Value: "bad"},
		} {
			if _, err := bindChildrenWithRootIdentity(context, []object.Object{value}, nil); err == nil {
				t.Errorf("bind accepted malformed executable array %#v", value)
			}
		}
		readOnly := object.ArrayFrom([]object.Object{{Kind: object.NameKind, Value: "bound", Executable: true}})
		_ = readOnly.SetAccess(object.ReadOnly)
		if _, err := bindChildrenWithRootIdentity(context, []object.Object{{Kind: object.ArrayKind, Executable: true, Value: readOnly}}, nil); err == nil {
			t.Fatal("bind accepted read-only executable array")
		}
	})
	t.Run("pending array updates are transactional", func(t *testing.T) {
		array := object.ArrayFrom([]object.Object{{Kind: object.NameKind, Value: "bound", Executable: true}})
		before, _ := array.Get(0)
		_, err := bindChildrenWithRootIdentity(context, []object.Object{
			{Kind: object.ArrayKind, Executable: true, Value: array},
			{Kind: object.NameKind, Value: 1, Executable: true},
		}, nil)
		if err == nil {
			t.Fatal("bind accepted later malformed sibling")
		}
		after, _ := array.Get(0)
		if before.Kind != after.Kind || after.Kind != object.NameKind {
			t.Fatalf("failed bind partially committed array update: before=%#v after=%#v", before, after)
		}
	})
}

func TestOperatorBindOperandAndAccessValidation(t *testing.T) {
	context := newInitializedOperatorCoverageContext(t, 8, 4)
	if err := operatorBind(context); errors.Is(err, ErrStackUnderflow) == false {
		t.Fatalf("bind underflow = %v; want stack underflow", err)
	}
	bad, _ := NewExecutionContext(4, 4, 20)
	if err := operatorBind(bad); err == nil {
		t.Fatal("bind accepted missing dictionary stack")
	}
	nonProcedure := newInitializedOperatorCoverageContext(t, 4, 4)
	_ = nonProcedure.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
	if err := operatorBind(nonProcedure); err == nil {
		t.Fatal("bind accepted non-procedure")
	}
	readOnly := object.Object{Kind: object.ProcedureKind, Identity: &object.Identity{}, Children: []object.Object{}}
	_ = readOnly.Identity.SetAccess(object.ReadOnly)
	denied := newInitializedOperatorCoverageContext(t, 4, 4)
	_ = denied.OperandStack.Push(readOnly)
	if err := operatorBind(denied); err == nil {
		t.Fatal("bind modified read-only procedure")
	}
	valid := newInitializedOperatorCoverageContext(t, 4, 4)
	procedure := object.Object{Kind: object.ProcedureKind, Identity: &object.Identity{}, Children: []object.Object{
		{Kind: object.NameKind, Value: "absent", Executable: true},
	}}
	_ = valid.OperandStack.Push(procedure)
	if err := operatorBind(valid); err != nil {
		t.Fatal(err)
	}
	if got, _ := valid.OperandStack.Peek(0); got.Kind != object.ProcedureKind {
		t.Fatalf("bind result = %#v; want procedure", got)
	}
}


func newInterpreterAdmissionCoverage(t *testing.T) (*Interpreter, *ExecutionContext) {
	t.Helper()
	context, err := NewExecutionContext(8, 8, 40)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 16)
	if err != nil {
		t.Fatal(err)
	}
	return interpreter, context
}

func TestExecuteWithOptionsAdmissionAndGuardResetBranches(t *testing.T) {
	program := &object.Program{Objects: []object.Object{}}
	var nilInterpreter *Interpreter
	if err := nilInterpreter.ExecuteWithOptions(program, ExecuteOptions{}); err == nil {
		t.Fatal("nil interpreter accepted execution")
	}
	interpreter, context := newInterpreterAdmissionCoverage(t)
	if err := interpreter.ExecuteWithOptions(nil, ExecuteOptions{}); err == nil {
		t.Fatal("nil program accepted")
	}

	t.Run("nil and active guard", func(t *testing.T) {
		i, _ := newInterpreterAdmissionCoverage(t)
		guard := i.executionGuard
		i.executionGuard = nil
		if err := i.ExecuteWithOptions(program, ExecuteOptions{}); err == nil {
			t.Fatal("interpreter without guard accepted execution")
		}
		i.executionGuard = guard
		guard.mu.Lock()
		guard.active = true
		guard.mu.Unlock()
		if err := i.ExecuteWithOptions(program, ExecuteOptions{}); err == nil {
			t.Fatal("active execution guard accepted concurrent execution")
		}
		guard.mu.Lock()
		guard.active = false
		guard.mu.Unlock()
	})

	t.Run("incomplete interpreter fields", func(t *testing.T) {
		for _, mutate := range []struct {
			name string
			fn   func(*Interpreter)
		}{
			{name: "context", fn: func(i *Interpreter) { i.Context = nil }},
			{name: "registry", fn: func(i *Interpreter) { i.Operators = nil }},
			{name: "execution stack", fn: func(i *Interpreter) { i.ExecutionStack = nil }},
			{name: "context identity", fn: func(i *Interpreter) { i.contextIdentity = nil }},
		} {
			t.Run(mutate.name, func(t *testing.T) {
				i, _ := newInterpreterAdmissionCoverage(t)
				mutate.fn(i)
				if err := i.ExecuteWithOptions(program, ExecuteOptions{}); err == nil {
					t.Fatal("incomplete interpreter accepted execution")
				}
				if i.executionGuard != nil {
					i.executionGuard.mu.Lock()
					active := i.executionGuard.active
					i.executionGuard.mu.Unlock()
					if active {
						t.Fatal("execution guard remained active after admission failure")
					}
				}
			})
		}
	})

	t.Run("context identity guard and stack consistency", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			fn   func(*ExecutionContext, *Interpreter)
		}{
			{name: "identity mismatch", fn: func(c *ExecutionContext, _ *Interpreter) { c.identity = nil }},
			{name: "guard mismatch", fn: func(c *ExecutionContext, _ *Interpreter) { c.executionGuard = nil }},
			{name: "nil operand stack", fn: func(c *ExecutionContext, _ *Interpreter) { c.OperandStack = nil }},
			{name: "nil dictionary stack", fn: func(c *ExecutionContext, _ *Interpreter) { c.DictionaryStack = nil }},
			{name: "invalid dictionary entry", fn: func(c *ExecutionContext, _ *Interpreter) { c.DictionaryStack.values = []*object.Dictionary{nil} }},
			{name: "permanent metadata", fn: func(c *ExecutionContext, _ *Interpreter) { c.SystemDictionary = nil }},
			{name: "execution stack attached", fn: func(c *ExecutionContext, i *Interpreter) { c.ExecutionStack = i.ExecutionStack }},
		} {
			t.Run(tc.name, func(t *testing.T) {
				i, c := newInterpreterAdmissionCoverage(t)
				tc.fn(c, i)
				if err := i.ExecuteWithOptions(program, ExecuteOptions{}); err == nil {
					t.Fatal("inconsistent execution context accepted")
				}
			})
		}
	})

	t.Run("nonempty execution stack", func(t *testing.T) {
		i, _ := newInterpreterAdmissionCoverage(t)
		if err := i.ExecutionStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)}); err != nil {
			t.Fatal(err)
		}
		if err := i.ExecuteWithOptions(program, ExecuteOptions{}); err == nil {
			t.Fatal("nonempty execution stack accepted")
		}
	})

	t.Run("successful empty execution releases guard", func(t *testing.T) {
		i, _ := newInterpreterAdmissionCoverage(t)
		if err := i.ExecuteWithOptions(program, ExecuteOptions{}); err != nil {
			t.Fatal(err)
		}
		i.executionGuard.mu.Lock()
		active := i.executionGuard.active
		i.executionGuard.mu.Unlock()
		if active {
			t.Fatal("successful ExecuteWithOptions left guard active")
		}
	})

	_ = context
}


func TestVMTypeEqualityAccessAndConversionOperators(t *testing.T) {
	t.Run("type and equality operators", func(t *testing.T) {
		for _, tc := range []struct {
			value object.Object
			want  string
		}{
			{value: object.Object{Kind: object.NullKind}, want: "nulltype"},
			{value: object.Object{Kind: object.IntegerKind, Value: int64(1)}, want: "integertype"},
			{value: object.Object{Kind: object.RealKind, Value: 1.0}, want: "realtype"},
			{value: object.Object{Kind: object.BooleanKind, Value: true}, want: "booleantype"},
			{value: object.Object{Kind: object.StringKind, Value: object.NewString(nil)}, want: "stringtype"},
			{value: object.Object{Kind: object.LiteralNameKind, Value: "x"}, want: "nametype"},
			{value: object.Object{Kind: object.MarkKind}, want: "marktype"},
			{value: object.Object{Kind: object.ArrayKind, Value: object.ArrayFrom(nil)}, want: "arraytype"},
			{value: object.Object{Kind: object.ProcedureKind, Children: []object.Object{}}, want: "arraytype"},
			{value: object.Object{Kind: object.DictionaryKind, Value: &object.Dictionary{}}, want: "dicttype"},
			{value: object.Object{Kind: object.OperatorKind}, want: "operatortype"},
			{value: object.Object{Kind: object.FileKind, Value: &object.File{}}, want: "filetype"},
		} {
			context, _ := NewExecutionContext(4, 4, 20)
			_ = context.OperandStack.Push(tc.value)
			if err := operatorType(context); err != nil {
				t.Fatal(err)
			}
			if got, _ := context.OperandStack.Peek(0); got.Value != tc.want {
				t.Errorf("type(%s) = %#v; want %s", tc.value.Kind, got.Value, tc.want)
			}
		}
		equal, _ := NewExecutionContext(4, 4, 20)
		_ = equal.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
		_ = equal.OperandStack.Push(object.Object{Kind: object.RealKind, Value: 1.0})
		if err := operatorEqual(equal); err != nil {
			t.Fatal(err)
		}
		if got, _ := equal.OperandStack.Peek(0); got.Value != true {
			t.Fatalf("eq integer/real = %#v; want true", got)
		}
		notEqual, _ := NewExecutionContext(4, 4, 20)
		_ = notEqual.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
		_ = notEqual.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(2)})
		if err := operatorNotEqual(notEqual); err != nil {
			t.Fatal(err)
		}
		if got, _ := notEqual.OperandStack.Peek(0); got.Value != true {
			t.Fatalf("ne result = %#v; want true", got)
		}
	})

	t.Run("access operators for composites", func(t *testing.T) {
		str := object.NewString([]byte("x"))
		stringContext, _ := NewExecutionContext(4, 4, 20)
		_ = stringContext.OperandStack.Push(object.Object{Kind: object.StringKind, Value: str})
		if err := operatorReadOnly(stringContext); err != nil || str.Access() != object.ReadOnly {
			t.Fatalf("readonly string = %v access=%v", err, str.Access())
		}

		array := object.ArrayFrom([]object.Object{})
		arrayContext, _ := NewExecutionContext(4, 4, 20)
		_ = arrayContext.OperandStack.Push(object.Object{Kind: object.ArrayKind, Value: array})
		if err := operatorNoAccess(arrayContext); err != nil || array.Access() != object.NoAccess {
			t.Fatalf("noaccess array = %v access=%v", err, array.Access())
		}

		dictionary, _ := object.NewDictionary(1)
		dictContext, _ := NewExecutionContext(4, 4, 20)
		_ = dictContext.OperandStack.Push(object.Object{Kind: object.DictionaryKind, Value: dictionary})
		if err := operatorExecuteOnly(dictContext); err != nil || dictionary.Access() != object.ExecuteOnly {
			t.Fatalf("executeonly dictionary = %v access=%v", err, dictionary.Access())
		}

		procedure := object.Object{Kind: object.ProcedureKind, Children: []object.Object{}}
		procContext, _ := NewExecutionContext(4, 4, 20)
		_ = procContext.OperandStack.Push(procedure)
		if err := operatorReadOnly(procContext); err != nil {
			t.Fatal(err)
		}
		got, _ := procContext.OperandStack.Peek(0)
		if got.Identity == nil || got.Identity.Access() != object.ReadOnly {
			t.Fatalf("readonly procedure identity = %#v", got.Identity)
		}

		invalid, _ := NewExecutionContext(4, 4, 20)
		_ = invalid.OperandStack.Push(object.Object{Kind: object.IntegerKind, Value: int64(1)})
		if err := operatorNoAccess(invalid); err == nil {
			t.Fatal("noaccess accepted scalar")
		}
	})

	t.Run("cvx and cvlit name/procedure conversions", func(t *testing.T) {
		for _, tc := range []struct {
			op   func(*ExecutionContext) error
			kind object.Kind
			want object.Kind
		}{
			{op: operatorCvx, kind: object.LiteralNameKind, want: object.NameKind},
			{op: operatorCvlit, kind: object.NameKind, want: object.LiteralNameKind},
		} {
			context, _ := NewExecutionContext(4, 4, 20)
			_ = context.OperandStack.Push(object.Object{Kind: tc.kind, Value: "name"})
			if err := tc.op(context); err != nil {
				t.Fatal(err)
			}
			if got, _ := context.OperandStack.Peek(0); got.Kind != tc.want {
				t.Fatalf("name conversion kind = %s; want %s", got.Kind, tc.want)
			}
		}
		procedure := object.Object{Kind: object.ProcedureKind, Identity: &object.Identity{}, Children: []object.Object{}}
		context, _ := NewExecutionContext(4, 4, 20)
		_ = context.OperandStack.Push(procedure)
		if err := operatorCvlit(context); err != nil {
			t.Fatal(err)
		}
		if got, _ := context.OperandStack.Peek(0); got.Kind != object.ArrayKind || got.Value == nil {
			t.Fatalf("cvlit procedure result = %#v; want array view", got)
		}
	})

	t.Run("cvi cvr cvn and malformed strings", func(t *testing.T) {
		for _, tc := range []struct {
			value object.Object
			op    func(*ExecutionContext) error
			kind  object.Kind
			want  interface{}
			fail  bool
		}{
			{value: object.Object{Kind: object.RealKind, Value: 3.9}, op: operatorCvi, kind: object.IntegerKind, want: int64(3)},
			{value: object.Object{Kind: object.StringKind, Value: "1.2e2"}, op: operatorCvi, kind: object.IntegerKind, want: int64(120)},
			{value: object.Object{Kind: object.RealKind, Value: 1.5}, op: operatorCvr, kind: object.RealKind, want: 1.5},
			{value: object.Object{Kind: object.StringKind, Value: "2.5"}, op: operatorCvr, kind: object.RealKind, want: 2.5},
			{value: object.Object{Kind: object.StringKind, Value: "newname"}, op: operatorCvn, kind: object.NameKind, want: "newname"},
			{value: object.Object{Kind: object.StringKind, Value: 17}, op: operatorCvi, fail: true},
			{value: object.Object{Kind: object.StringKind, Value: "1e999999999999"}, op: operatorCvi, fail: true},
			{value: object.Object{Kind: object.RealKind, Value: math.Inf(1)}, op: operatorCvr, fail: true},
			{value: object.Object{Kind: object.BooleanKind, Value: true}, op: operatorCvn, fail: true},
		} {
			context, _ := NewExecutionContext(4, 4, 20)
			_ = context.OperandStack.Push(tc.value)
			err := tc.op(context)
			if tc.fail {
				if err == nil {
					t.Errorf("conversion accepted %#v", tc.value)
				}
				continue
			}
			if err != nil {
				t.Errorf("conversion %#v: %v", tc.value, err)
				continue
			}
			got, _ := context.OperandStack.Peek(0)
			if got.Kind != tc.kind || got.Value != tc.want {
				t.Errorf("conversion %#v = %#v; want kind %s value %#v", tc.value, got, tc.kind, tc.want)
			}
		}
		if _, err := stringOperand(object.Object{Kind: object.StringKind, Value: (*object.String)(nil)}, "test"); err == nil {
			t.Fatal("stringOperand accepted nil string reference")
		}
		if _, err := stringOperand(object.Object{Kind: object.StringKind, Value: 17}, "test"); err == nil {
			t.Fatal("stringOperand accepted malformed payload")
		}
	})
}


func TestVMSaveRestoreOperators(t *testing.T) {
	t.Run("save returns a typed token and restore consumes it", func(t *testing.T) {
		context, err := NewExecutionContext(8, 4, 20)
		if err != nil {
			t.Fatal(err)
		}
		if err := operatorSave(context); err != nil {
			t.Fatal(err)
		}
		token, err := context.OperandStack.Peek(0)
		if err != nil {
			t.Fatal(err)
		}
		if token.Kind != object.SaveKind {
			t.Fatalf("save result kind = %v; want savetype", token.Kind)
		}
		if err := operatorDup(context); err != nil {
			t.Fatal(err)
		}
		if err := operatorType(context); err != nil {
			t.Fatal(err)
		}
		typeName, _ := context.OperandStack.Peek(0)
		if typeName.Value != "savetype" {
			t.Fatalf("type save = %v; want savetype", typeName.Value)
		}
		if err := operatorPop(context); err != nil {
			t.Fatal(err)
		}
		if err := operatorRestore(context); err != nil {
			t.Fatalf("restore live save token: %v", err)
		}
		if got := context.OperandStack.Len(); got != 0 {
			t.Fatalf("operand stack length after restore = %d; want 0", got)
		}
		if err := operatorRestore(context); !errors.Is(err, ErrStackUnderflow) {
			t.Fatalf("restore without operand = %v; want stackunderflow", err)
		}
	})

	t.Run("older restore invalidates newer save tokens", func(t *testing.T) {
		context, _ := NewExecutionContext(8, 4, 20)
		if err := operatorSave(context); err != nil {
			t.Fatal(err)
		}
		older, _ := context.OperandStack.Peek(0)
		if err := operatorSave(context); err != nil {
			t.Fatal(err)
		}
		newer, _ := context.OperandStack.Peek(0)
		if err := operatorPop(context); err != nil {
			t.Fatal(err)
		}
		if err := operatorRestore(context); err != nil {
			t.Fatal(err)
		}
		if err := context.OperandStack.Push(newer); err != nil {
			t.Fatal(err)
		}
		if err := operatorRestore(context); !errors.Is(err, ErrInvalidRestore) {
			t.Fatalf("restore invalidated newer token = %v; want invalidrestore", err)
		}
		if _, err := context.OperandStack.Pop(); err != nil {
			t.Fatal(err)
		}
		if err := context.OperandStack.Push(older); err != nil {
			t.Fatal(err)
		}
		if err := operatorRestore(context); !errors.Is(err, ErrInvalidRestore) {
			t.Fatalf("restore reused consumed token = %v; want invalidrestore", err)
		}
	})

	t.Run("save tokens cannot cross execution contexts", func(t *testing.T) {
		owner, _ := NewExecutionContext(4, 4, 20)
		other, _ := NewExecutionContext(4, 4, 20)
		if err := operatorSave(owner); err != nil {
			t.Fatal(err)
		}
		foreign, _ := owner.OperandStack.Peek(0)
		if err := other.OperandStack.Push(foreign); err != nil {
			t.Fatal(err)
		}
		if err := operatorRestore(other); !errors.Is(err, ErrInvalidRestore) {
			t.Fatalf("restore foreign save token = %v; want invalidrestore", err)
		}
		if got, _ := other.OperandStack.Peek(0); got.Kind != object.SaveKind || got.Value != foreign.Value {
			t.Fatalf("foreign save token was consumed or changed: %#v", got)
		}
	})

	t.Run("invalid operands are preserved", func(t *testing.T) {
		context, _ := NewExecutionContext(4, 4, 20)
		invalid := object.Object{Kind: object.IntegerKind, Value: int64(7)}
		if err := context.OperandStack.Push(invalid); err != nil {
			t.Fatal(err)
		}
		if err := operatorRestore(context); !errors.Is(err, ErrInvalidRestore) {
			t.Fatalf("restore integer = %v; want invalidrestore", err)
		}
		got, _ := context.OperandStack.Peek(0)
		if got.Kind != invalid.Kind || got.Value != invalid.Value {
			t.Fatalf("restore changed invalid operand: got %#v want %#v", got, invalid)
		}
	})

	t.Run("save stack overflow does not create a token", func(t *testing.T) {
		context, _ := NewExecutionContext(0, 4, 20)
		if err := operatorSave(context); !errors.Is(err, ErrStackOverflow) {
			t.Fatalf("save with full stack = %v; want stackoverflow", err)
		}
		if context.saveState != nil && len(context.saveState.tokens) != 0 {
			t.Fatalf("failed save registered %d tokens", len(context.saveState.tokens))
		}
	})
}


func TestStandardOperatorRegistryExposesSaveRestore(t *testing.T) {
	registry := NewStandardOperatorRegistry()
	for _, name := range []string{"save", "restore"} {
		if !registry.Has(name) {
			t.Fatalf("standard operator registry does not expose %q", name)
		}
	}

	context, err := NewExecutionContext(8, 4, 20)
	if err != nil {
		t.Fatal(err)
	}
	if err := context.InitializeDictionaries(registry); err != nil {
		t.Fatalf("initialize standard dictionaries: %v", err)
	}
	for _, name := range []string{"save", "restore"} {
		key := object.Object{Kind: object.LiteralNameKind, Value: name}
		value, found, err := context.DictionaryStack.Lookup(key)
		if err != nil {
			t.Fatalf("lookup %q: %v", name, err)
		}
		if !found || value.Kind != object.OperatorKind || value.Value != name {
			t.Fatalf("systemdict lookup %q = (%#v, %v), want registered operator", name, value, found)
		}
	}
}


func TestInterpreterResolvesSaveAndRestoreFromPostScriptObjects(t *testing.T) {
	context, err := NewExecutionContext(8, 4, 32)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 16)
	if err != nil {
		t.Fatal(err)
	}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.LiteralNameKind, Value: "doretreesave"},
		{Kind: object.NameKind, Value: "save", Executable: true},
		{Kind: object.NameKind, Value: "def", Executable: true},
		{Kind: object.NameKind, Value: "doretreesave", Executable: true},
		{Kind: object.NameKind, Value: "restore", Executable: true},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute save/restore executable names: %v", err)
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("operand stack depth after save/restore = %d, want 0", context.OperandStack.Len())
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("execution stack depth after save/restore = %d, want 0", interpreter.ExecutionStack.Len())
	}
}


func TestInterpreterRestoresSystemDictionarySaveTokenAfterClearingDictionaryStack(t *testing.T) {
	context, err := NewExecutionContext(16, 8, 64)
	if err != nil {
		t.Fatal(err)
	}
	interpreter, err := NewInterpreter(context, NewStandardOperatorRegistry(), 32)
	if err != nil {
		t.Fatal(err)
	}
	if available := context.SystemDictionary.Capacity() - context.SystemDictionary.Len(); available < 1024 {
		t.Fatalf("systemdict has %d spare entries, want at least 1024 for persistent document prolog definitions", available)
	}
	program := &object.Program{Objects: []object.Object{
		{Kind: object.NameKind, Value: "systemdict", Executable: true},
		{Kind: object.NameKind, Value: "begin", Executable: true},
		{Kind: object.LiteralNameKind, Value: "doretreesave"},
		{Kind: object.NameKind, Value: "save", Executable: true},
		{Kind: object.NameKind, Value: "def", Executable: true},
		{Kind: object.NameKind, Value: "end", Executable: true},
		{Kind: object.NameKind, Value: "clear", Executable: true},
		{Kind: object.NameKind, Value: "cleardictstack", Executable: true},
		{Kind: object.NameKind, Value: "doretreesave", Executable: true},
		{Kind: object.NameKind, Value: "restore", Executable: true},
	}}
	if err := interpreter.Execute(program); err != nil {
		t.Fatalf("execute systemdict save/clear-dictionary-stack/restore sequence: %v", err)
	}
	if context.OperandStack.Len() != 0 {
		t.Fatalf("operand stack depth after restore = %d, want 0", context.OperandStack.Len())
	}
	if interpreter.ExecutionStack.Len() != 0 {
		t.Fatalf("execution stack depth after restore = %d, want 0", interpreter.ExecutionStack.Len())
	}
}
