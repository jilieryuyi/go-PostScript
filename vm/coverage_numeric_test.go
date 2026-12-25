package vm

import (
	"errors"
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
			{op: "abs", value: object.Object{Kind: object.IntegerKind, Value: math.MinInt64}, fail: ErrRangeCheck},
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
		if context.randomState != randomStateMask {
			t.Fatalf("srand(-1) state = %d; want %d", context.randomState, randomStateMask)
		}
		if err := operatorRand(context); err != nil {
			t.Fatal(err)
		}
		if context.randomState == randomStateMask {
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
