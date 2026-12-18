package object

import (
	"math"
	"testing"
)

func integerKey(value int64) Object {
	return Object{Kind: IntegerKind, Value: value}
}

func realKey(value float64) Object {
	return Object{Kind: RealKind, Value: value}
}

func TestDictionaryFloatingPointKeys(t *testing.T) {
	t.Run("equal real keys replace without changing order", func(t *testing.T) {
		d, err := NewDictionary(2)
		if err != nil {
			t.Fatal(err)
		}
		if err := d.Put(realKey(1.25), Object{Kind: BooleanKind, Value: false}); err != nil {
			t.Fatal(err)
		}
		if err := d.Put(realKey(2.5), Object{Kind: BooleanKind, Value: false}); err != nil {
			t.Fatal(err)
		}
		if err := d.Put(realKey(1.25), Object{Kind: BooleanKind, Value: true}); err != nil {
			t.Fatal(err)
		}
		if got := d.Len(); got != 2 {
			t.Fatalf("Len() = %d, want 2", got)
		}
		entries := d.Entries()
		if entries[0].Key.Kind != RealKind || entries[0].Key.Value != 1.25 {
			t.Fatalf("first key = %#v, want original 1.25 real key", entries[0].Key)
		}
		got, ok, err := d.Get(realKey(1.25))
		if err != nil || !ok || got.Value != true {
			t.Fatalf("Get(1.25) = (%#v, %v, %v), want true, true, nil", got, ok, err)
		}
	})

	t.Run("positive and negative zero are the same key", func(t *testing.T) {
		d, _ := NewDictionary(1)
		negativeZero := math.Copysign(0, -1)
		if err := d.Put(realKey(0), integerKey(10)); err != nil {
			t.Fatal(err)
		}
		if err := d.Put(realKey(negativeZero), integerKey(20)); err != nil {
			t.Fatal(err)
		}
		if d.Len() != 1 {
			t.Fatalf("Len() = %d, want 1", d.Len())
		}
		got, ok, err := d.Get(realKey(0))
		if err != nil || !ok || got.Value != int64(20) {
			t.Fatalf("Get(+0) = (%#v, %v, %v), want 20, true, nil", got, ok, err)
		}
	})

	t.Run("exact integer and real keys are equivalent", func(t *testing.T) {
		tests := []struct {
			name string
			integer int64
			real float64
		}{
			{name: "zero", integer: 0, real: 0},
			{name: "negative integer", integer: -42, real: -42},
			{name: "largest consecutive integer", integer: 1<<53, real: float64(1 << 53)},
			{name: "minimum int64", integer: math.MinInt64, real: -0x1p63},
			{name: "largest exactly representable int64 below limit", integer: 1<<62, real: float64(1 << 62)},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				d, _ := NewDictionary(1)
				if err := d.Put(integerKey(tt.integer), Object{Kind: BooleanKind, Value: false}); err != nil {
					t.Fatal(err)
				}
				if err := d.Put(realKey(tt.real), Object{Kind: BooleanKind, Value: true}); err != nil {
					t.Fatal(err)
				}
				if d.Len() != 1 {
					t.Fatalf("Len() = %d, want 1 for integer %d and real %.17g", d.Len(), tt.integer, tt.real)
				}
				got, ok, err := d.Get(integerKey(tt.integer))
				if err != nil || !ok || got.Value != true {
					t.Fatalf("Get(integer key) = (%#v, %v, %v), want true, true, nil", got, ok, err)
				}
			})
		}
	})

	t.Run("fractional and rounded large reals do not alias integers", func(t *testing.T) {
		tests := []struct {
			name string
			integer int64
			real float64
		}{
			{name: "fractional", integer: 1, real: 1.5},
			{name: "float rounding above 2^53", integer: 1<<53 + 1, real: float64(1 << 53)},
			{name: "positive int64 overflow boundary", integer: math.MaxInt64, real: 0x1p63},
			{name: "positive infinity", integer: 1, real: math.Inf(1)},
			{name: "negative infinity", integer: -1, real: math.Inf(-1)},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				if equalDictionaryKey(integerKey(tt.integer), realKey(tt.real)) {
					t.Fatalf("integer %d unexpectedly equals real %.17g", tt.integer, tt.real)
				}
			})
		}
	})

	t.Run("infinities are valid and retain normal float equality", func(t *testing.T) {
		for _, value := range []float64{math.Inf(1), math.Inf(-1)} {
			d, _ := NewDictionary(1)
			if err := d.Put(realKey(value), integerKey(7)); err != nil {
				t.Fatalf("Put(%v): %v", value, err)
			}
			got, ok, err := d.Get(realKey(value))
			if err != nil || !ok || got.Value != int64(7) {
				t.Fatalf("Get(%v) = (%#v, %v, %v), want 7, true, nil", value, got, ok, err)
			}
		}
	})

	t.Run("NaN is rejected on insert lookup and delete", func(t *testing.T) {
		d, _ := NewDictionary(2)
		nan := realKey(math.NaN())
		if err := d.Put(nan, integerKey(1)); err == nil {
			t.Fatal("Put(NaN) succeeded, want validation error")
		}
		if _, _, err := d.Get(nan); err == nil {
			t.Fatal("Get(NaN) succeeded, want validation error")
		}
		if _, _, err := d.Delete(nan); err == nil {
			t.Fatal("Delete(NaN) succeeded, want validation error")
		}
		if d.Len() != 0 {
			t.Fatalf("Len() = %d after rejected NaN operations, want 0", d.Len())
		}
	})
}

func TestEqualIntegerAndRealDoesNotRoundInt64(t *testing.T) {
	tests := []struct {
		name string
		integer int64
		real float64
		want bool
	}{
		{name: "exact small value", integer: 17, real: 17, want: true},
		{name: "exact negative value", integer: -17, real: -17, want: true},
		{name: "fractional real", integer: 17, real: 17.25, want: false},
		{name: "int64 value lost by float64 conversion", integer: 1<<53 + 1, real: float64(1 << 53), want: false},
		{name: "int64 minimum", integer: math.MinInt64, real: -0x1p63, want: true},
		{name: "int64 maximum rounds to out-of-range float", integer: math.MaxInt64, real: 0x1p63, want: false},
		{name: "positive infinity", integer: 1, real: math.Inf(1), want: false},
		{name: "negative infinity", integer: -1, real: math.Inf(-1), want: false},
		{name: "NaN", integer: 0, real: math.NaN(), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := equalIntegerAndReal(tt.integer, tt.real); got != tt.want {
				t.Fatalf("equalIntegerAndReal(%d, %.17g) = %v, want %v", tt.integer, tt.real, got, tt.want)
			}
		})
	}
}
