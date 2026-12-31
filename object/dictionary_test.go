package object

import (
	"math"
	"testing"

	"github.com/jilieryuyi/go-PostScript/lexer"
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
			name    string
			integer int64
			real    float64
		}{
			{name: "zero", integer: 0, real: 0},
			{name: "negative integer", integer: -42, real: -42},
			{name: "largest consecutive integer", integer: 1 << 53, real: float64(1 << 53)},
			{name: "minimum int64", integer: math.MinInt64, real: -0x1p63},
			{name: "largest exactly representable int64 below limit", integer: 1 << 62, real: float64(1 << 62)},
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
			name    string
			integer int64
			real    float64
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
		name    string
		integer int64
		real    float64
		want    bool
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

func TestDictionaryCopyFromSemantics(t *testing.T) {
	t.Run("overwrites source keys and retains destination-only keys", func(t *testing.T) {
		destination, _ := NewDictionary(4)
		source, _ := NewDictionary(2)
		if err := destination.Put(integerKey(1), Object{Kind: BooleanKind, Value: false}); err != nil {
			t.Fatal(err)
		}
		if err := destination.Put(integerKey(2), Object{Kind: BooleanKind, Value: true}); err != nil {
			t.Fatal(err)
		}
		if err := source.Put(integerKey(1), Object{Kind: BooleanKind, Value: true}); err != nil {
			t.Fatal(err)
		}
		if err := source.Put(integerKey(3), Object{Kind: BooleanKind, Value: false}); err != nil {
			t.Fatal(err)
		}

		if err := destination.CopyFrom(source); err != nil {
			t.Fatal(err)
		}
		entries := destination.Entries()
		if len(entries) != 3 {
			t.Fatalf("entry count = %d, want 3", len(entries))
		}
		wantKeys := []int64{1, 2, 3}
		for i, want := range wantKeys {
			if got := entries[i].Key.Value; got != want {
				t.Fatalf("entry %d key = %v, want %d", i, got, want)
			}
		}
		got, ok, err := destination.Get(integerKey(1))
		if err != nil || !ok || got.Value != true {
			t.Fatalf("overwritten key = (%#v, %v, %v), want true", got, ok, err)
		}
	})

	t.Run("capacity failure leaves destination unchanged", func(t *testing.T) {
		destination, _ := NewDictionary(2)
		source, _ := NewDictionary(2)
		_ = destination.Put(integerKey(1), integerKey(10))
		_ = destination.Put(integerKey(2), integerKey(20))
		_ = source.Put(integerKey(1), integerKey(11))
		_ = source.Put(integerKey(3), integerKey(30))
		before := destination.Entries()

		if err := destination.CopyFrom(source); err == nil {
			t.Fatal("CopyFrom succeeded despite insufficient capacity")
		}
		after := destination.Entries()
		if len(after) != len(before) {
			t.Fatalf("entry count changed from %d to %d", len(before), len(after))
		}
		for i := range before {
			if before[i].Key.Kind != after[i].Key.Kind || before[i].Key.Value != after[i].Key.Value ||
				before[i].Value.Kind != after[i].Value.Kind || before[i].Value.Value != after[i].Value.Value {
				t.Fatalf("destination entry %d changed after failed copy: before=%#v after=%#v", i, before[i], after[i])
			}
		}
	})

	t.Run("read-only source can be copied", func(t *testing.T) {
		source, _ := NewDictionary(1)
		destination, _ := NewDictionary(1)
		_ = source.Put(integerKey(1), integerKey(9))
		if err := source.SetAccess(ReadOnly); err != nil {
			t.Fatal(err)
		}
		if err := destination.CopyFrom(source); err != nil {
			t.Fatalf("CopyFrom(read-only source): %v", err)
		}
		got, ok, err := destination.Get(integerKey(1))
		if err != nil || !ok || got.Value != int64(9) {
			t.Fatalf("copied value = (%#v, %v, %v), want 9", got, ok, err)
		}
	})

	t.Run("execute-only source is not readable", func(t *testing.T) {
		source, _ := NewDictionary(1)
		destination, _ := NewDictionary(1)
		_ = source.Put(integerKey(1), integerKey(9))
		_ = source.SetAccess(ExecuteOnly)
		before := destination.Entries()
		if err := destination.CopyFrom(source); err == nil {
			t.Fatal("CopyFrom(execute-only source) succeeded")
		}
		if len(destination.Entries()) != len(before) {
			t.Fatal("destination mutated after rejected source")
		}
	})

	t.Run("self copy is harmless while writable", func(t *testing.T) {
		d, _ := NewDictionary(1)
		_ = d.Put(integerKey(1), integerKey(2))
		if err := d.CopyFrom(d); err != nil {
			t.Fatalf("CopyFrom(self): %v", err)
		}
		if d.Len() != 1 {
			t.Fatalf("Len() = %d, want 1", d.Len())
		}
	})
}

func TestDictionaryDeleteSemantics(t *testing.T) {
	d, _ := NewDictionary(3)
	for i := int64(1); i <= 3; i++ {
		if err := d.Put(integerKey(i), integerKey(i*10)); err != nil {
			t.Fatal(err)
		}
	}
	value, found, err := d.Delete(integerKey(2))
	if err != nil || !found || value.Value != int64(20) {
		t.Fatalf("Delete(2) = (%#v, %v, %v), want 20, true, nil", value, found, err)
	}
	entries := d.Entries()
	if len(entries) != 2 || entries[0].Key.Value != int64(1) || entries[1].Key.Value != int64(3) {
		t.Fatalf("entries after middle deletion = %#v, want keys [1, 3]", entries)
	}
	if _, found, err := d.Delete(integerKey(99)); err != nil || found {
		t.Fatalf("Delete(missing) = (found=%v, err=%v), want false, nil", found, err)
	}
	if d.Len() != 2 {
		t.Fatalf("Len() after missing deletion = %d, want 2", d.Len())
	}
}

func TestDictionaryAccessRestrictions(t *testing.T) {
	tests := []struct {
		name            string
		access          Access
		wantGetError    bool
		wantPutError    bool
		wantDeleteError bool
	}{
		{name: "read write", access: ReadWrite},
		{name: "read only", access: ReadOnly, wantPutError: true, wantDeleteError: true},
		{name: "execute only", access: ExecuteOnly, wantGetError: true, wantPutError: true, wantDeleteError: true},
		{name: "no access", access: NoAccess, wantGetError: true, wantPutError: true, wantDeleteError: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, _ := NewDictionary(2)
			if err := d.Put(integerKey(1), integerKey(10)); err != nil {
				t.Fatal(err)
			}
			if err := d.SetAccess(tt.access); err != nil {
				t.Fatal(err)
			}
			_, _, getErr := d.Get(integerKey(1))
			if (getErr != nil) != tt.wantGetError {
				t.Fatalf("Get error = %v, wantError=%v", getErr, tt.wantGetError)
			}
			putErr := d.Put(integerKey(2), integerKey(20))
			if (putErr != nil) != tt.wantPutError {
				t.Fatalf("Put error = %v, wantError=%v", putErr, tt.wantPutError)
			}
			_, _, deleteErr := d.Delete(integerKey(1))
			if (deleteErr != nil) != tt.wantDeleteError {
				t.Fatalf("Delete error = %v, wantError=%v", deleteErr, tt.wantDeleteError)
			}
		})
	}
}

func TestDictionaryAccessCannotBeIncreased(t *testing.T) {
	tests := []struct {
		name      string
		initial   Access
		next      Access
		wantError bool
	}{
		{name: "read write to read only", initial: ReadWrite, next: ReadOnly},
		{name: "read write to execute only", initial: ReadWrite, next: ExecuteOnly},
		{name: "read write to no access", initial: ReadWrite, next: NoAccess},
		{name: "read only to no access", initial: ReadOnly, next: NoAccess},
		{name: "execute only to no access", initial: ExecuteOnly, next: NoAccess},
		{name: "read only cannot regain write", initial: ReadOnly, next: ReadWrite, wantError: true},
		{name: "execute only cannot regain read", initial: ExecuteOnly, next: ReadWrite, wantError: true},
		{name: "no access is irreversible", initial: NoAccess, next: ReadOnly, wantError: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d, _ := NewDictionary(1)
			if err := d.SetAccess(tt.initial); err != nil {
				t.Fatal(err)
			}
			err := d.SetAccess(tt.next)
			if (err != nil) != tt.wantError {
				t.Fatalf("SetAccess(%v) error = %v, wantError=%v", tt.next, err, tt.wantError)
			}
			if tt.wantError && d.Access() != tt.initial {
				t.Fatalf("access changed after rejected transition: got %v, want %v", d.Access(), tt.initial)
			}
		})
	}
}

func TestDictionaryEntriesReturnsDetachedSlice(t *testing.T) {
	d, _ := NewDictionary(1)
	_ = d.Put(integerKey(1), integerKey(10))
	snapshot := d.Entries()
	snapshot[0] = Entry{Key: integerKey(99), Value: integerKey(99)}
	got, ok, err := d.Get(integerKey(1))
	if err != nil || !ok || got.Value != int64(10) {
		t.Fatalf("dictionary changed through Entries snapshot: (%#v, %v, %v)", got, ok, err)
	}
}

// TestDictionaryPreservesCompositeReferenceAliases verifies that Dictionary
// operations copy Object headers shallowly and retain managed composite identity.
func TestDictionaryPreservesCompositeReferenceAliases(t *testing.T) {
	array := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}})
	stringValue := StringFromText("abc")
	nested, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	if err := nested.Put(integerKey(7), integerKey(70)); err != nil {
		t.Fatal(err)
	}

	source, err := NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	for _, entry := range []Entry{
		{Key: integerKey(1), Value: Object{Kind: ArrayKind, Value: array}},
		{Key: integerKey(2), Value: Object{Kind: StringKind, Value: stringValue}},
		{Key: integerKey(3), Value: Object{Kind: DictionaryKind, Value: nested}},
	} {
		if err := source.Put(entry.Key, entry.Value); err != nil {
			t.Fatal(err)
		}
	}

	t.Run("Get preserves pointer identity and mutations", func(t *testing.T) {
		gotArray, found, err := source.Get(integerKey(1))
		if err != nil || !found {
			t.Fatalf("Get(array): found=%v err=%v", found, err)
		}
		arrayAlias, ok := gotArray.Value.(*Array)
		if !ok || arrayAlias != array {
			t.Fatalf("array payload = %T %p, want original %p", gotArray.Value, arrayAlias, array)
		}
		if err := arrayAlias.Put(0, integerKey(11)); err != nil {
			t.Fatal(err)
		}
		if got, err := array.Get(0); err != nil || got.Value != int64(11) {
			t.Fatalf("original Array after alias mutation = %#v, %v; want 11", got, err)
		}

		gotString, found, err := source.Get(integerKey(2))
		if err != nil || !found {
			t.Fatalf("Get(string): found=%v err=%v", found, err)
		}
		stringAlias, ok := gotString.Value.(*String)
		if !ok || stringAlias != stringValue {
			t.Fatalf("string payload = %T %p, want original %p", gotString.Value, stringAlias, stringValue)
		}
		if err := stringAlias.Put(0, 'X'); err != nil {
			t.Fatal(err)
		}
		if got, err := stringValue.Text(); err != nil || got != "Xbc" {
			t.Fatalf("original String after alias mutation = %q, %v; want Xbc", got, err)
		}

		gotNested, found, err := source.Get(integerKey(3))
		if err != nil || !found {
			t.Fatalf("Get(nested dictionary): found=%v err=%v", found, err)
		}
		nestedAlias, ok := gotNested.Value.(*Dictionary)
		if !ok || nestedAlias != nested {
			t.Fatalf("dictionary payload = %T %p, want original %p", gotNested.Value, nestedAlias, nested)
		}
		if err := nestedAlias.Put(integerKey(8), integerKey(80)); err != nil {
			t.Fatal(err)
		}
		if got, found, err := nested.Get(integerKey(8)); err != nil || !found || got.Value != int64(80) {
			t.Fatalf("original nested Dictionary after alias mutation = (%#v, %v, %v); want 80", got, found, err)
		}
	})

	t.Run("Entries detaches entry slice but retains payload pointers", func(t *testing.T) {
		entries := source.Entries()
		if len(entries) != 3 {
			t.Fatalf("Entries length = %d, want 3", len(entries))
		}
		entries[0] = Entry{Key: integerKey(99), Value: integerKey(99)}
		for _, test := range []struct {
			key  int64
			want any
		}{
			{key: 1, want: array},
			{key: 2, want: stringValue},
			{key: 3, want: nested},
		} {
			got, found, err := source.Get(integerKey(test.key))
			if err != nil || !found || got.Value != test.want {
				t.Errorf("source.Get(%d) payload = %T %v, found=%v err=%v; want original %T",
					test.key, got.Value, got.Value, found, err, test.want)
			}
		}
	})

	t.Run("CopyFrom preserves composite pointers", func(t *testing.T) {
		destination, err := NewDictionary(3)
		if err != nil {
			t.Fatal(err)
		}
		if err := destination.CopyFrom(source); err != nil {
			t.Fatalf("CopyFrom: %v", err)
		}
		for _, test := range []struct {
			key  int64
			want any
		}{
			{key: 1, want: array},
			{key: 2, want: stringValue},
			{key: 3, want: nested},
		} {
			got, found, err := destination.Get(integerKey(test.key))
			if err != nil || !found || got.Value != test.want {
				t.Errorf("destination.Get(%d) payload = %T %v, found=%v err=%v; want original %T",
					test.key, got.Value, got.Value, found, err, test.want)
			}
		}
		if err := array.SetAccess(ReadOnly); err != nil {
			t.Fatal(err)
		}
		got, found, err := destination.Get(integerKey(1))
		if err != nil || !found {
			t.Fatalf("destination.Get(array after restriction): found=%v err=%v", found, err)
		}
		alias, ok := got.Value.(*Array)
		if !ok || alias.Access() != ReadOnly {
			t.Fatalf("destination array alias access = %v, want ReadOnly", alias.Access())
		}
	})

	t.Run("Delete returns original composite pointer", func(t *testing.T) {
		dictionary, err := NewDictionary(1)
		if err != nil {
			t.Fatal(err)
		}
		if err := dictionary.Put(integerKey(1), Object{Kind: StringKind, Value: stringValue}); err != nil {
			t.Fatal(err)
		}
		deleted, found, err := dictionary.Delete(integerKey(1))
		if err != nil || !found {
			t.Fatalf("Delete: found=%v err=%v", found, err)
		}
		alias, ok := deleted.Value.(*String)
		if !ok || alias != stringValue {
			t.Fatalf("deleted payload = %T %p, want original %p", deleted.Value, alias, stringValue)
		}
		if err := alias.Put(1, 'Y'); err != nil {
			t.Fatal(err)
		}
		if got, err := stringValue.Text(); err != nil || got != "XYc" {
			t.Fatalf("original String after deleted alias mutation = %q, %v; want XYc", got, err)
		}
	})
}

// TestDictionaryCyclicReferenceSemantics verifies that ordinary dictionary
// operations preserve cyclic composite references without traversing the graph.
func TestDictionaryCyclicReferenceSemantics(t *testing.T) {
	t.Run("self reference survives Put Get CopyFrom and Delete", func(t *testing.T) {
		source, err := NewDictionary(2)
		if err != nil {
			t.Fatal(err)
		}
		if err := source.Put(integerKey(1), Object{Kind: DictionaryKind, Value: source}); err != nil {
			t.Fatalf("Put(self): %v", err)
		}
		got, found, err := source.Get(integerKey(1))
		if err != nil || !found {
			t.Fatalf("Get(self): found=%v err=%v", found, err)
		}
		self, ok := got.Value.(*Dictionary)
		if !ok || self != source {
			t.Fatalf("self-reference = %T %p, want source %p", got.Value, self, source)
		}

		destination, err := NewDictionary(2)
		if err != nil {
			t.Fatal(err)
		}
		if err := destination.CopyFrom(source); err != nil {
			t.Fatalf("CopyFrom(self-referential source): %v", err)
		}
		copied, found, err := destination.Get(integerKey(1))
		if err != nil || !found {
			t.Fatalf("destination.Get(self edge): found=%v err=%v", found, err)
		}
		copiedTarget, ok := copied.Value.(*Dictionary)
		if !ok || copiedTarget != source {
			t.Fatalf("copied edge = %T %p, want original source %p (CopyFrom must not graph-clone)", copied.Value, copiedTarget, source)
		}
		if copiedTarget == destination {
			t.Fatal("CopyFrom unexpectedly retargeted source self-reference to destination")
		}

		deleted, found, err := source.Delete(integerKey(1))
		if err != nil || !found {
			t.Fatalf("Delete(self edge): found=%v err=%v", found, err)
		}
		deletedTarget, ok := deleted.Value.(*Dictionary)
		if !ok || deletedTarget != source {
			t.Fatalf("deleted edge = %T %p, want original source %p", deleted.Value, deletedTarget, source)
		}
		if source.Len() != 0 {
			t.Fatalf("source Len() after deleting self edge = %d, want 0", source.Len())
		}
	})

	t.Run("mutual references survive snapshots and copy", func(t *testing.T) {
		left, err := NewDictionary(2)
		if err != nil {
			t.Fatal(err)
		}
		right, err := NewDictionary(2)
		if err != nil {
			t.Fatal(err)
		}
		if err := left.Put(integerKey(1), Object{Kind: DictionaryKind, Value: right}); err != nil {
			t.Fatalf("left -> right: %v", err)
		}
		if err := right.Put(integerKey(1), Object{Kind: DictionaryKind, Value: left}); err != nil {
			t.Fatalf("right -> left: %v", err)
		}

		leftSnapshot := left.Entries()
		rightSnapshot := right.Entries()
		leftTarget, ok := leftSnapshot[0].Value.Value.(*Dictionary)
		if !ok || leftTarget != right {
			t.Fatalf("left snapshot edge = %T %p, want right %p", leftSnapshot[0].Value.Value, leftTarget, right)
		}
		rightTarget, ok := rightSnapshot[0].Value.Value.(*Dictionary)
		if !ok || rightTarget != left {
			t.Fatalf("right snapshot edge = %T %p, want left %p", rightSnapshot[0].Value.Value, rightTarget, left)
		}

		copyOfLeft, err := NewDictionary(2)
		if err != nil {
			t.Fatal(err)
		}
		if err := copyOfLeft.CopyFrom(left); err != nil {
			t.Fatalf("CopyFrom(mutual-reference source): %v", err)
		}
		copiedEdge, found, err := copyOfLeft.Get(integerKey(1))
		if err != nil || !found {
			t.Fatalf("copyOfLeft.Get(edge): found=%v err=%v", found, err)
		}
		copiedTarget, ok := copiedEdge.Value.(*Dictionary)
		if !ok || copiedTarget != right {
			t.Fatalf("copied edge = %T %p, want original right dictionary %p", copiedEdge.Value, copiedTarget, right)
		}
		backEdge, found, err := copiedTarget.Get(integerKey(1))
		if err != nil || !found {
			t.Fatalf("right.Get(back edge): found=%v err=%v", found, err)
		}
		backTarget, ok := backEdge.Value.(*Dictionary)
		if !ok || backTarget != left {
			t.Fatalf("back edge = %T %p, want original left dictionary %p", backEdge.Value, backTarget, left)
		}
	})

	t.Run("replacing and deleting cycle edges is local", func(t *testing.T) {
		first, err := NewDictionary(2)
		if err != nil {
			t.Fatal(err)
		}
		second, err := NewDictionary(2)
		if err != nil {
			t.Fatal(err)
		}
		if err := first.Put(integerKey(1), Object{Kind: DictionaryKind, Value: second}); err != nil {
			t.Fatal(err)
		}
		if err := second.Put(integerKey(1), Object{Kind: DictionaryKind, Value: first}); err != nil {
			t.Fatal(err)
		}

		if err := first.Put(integerKey(1), integerKey(99)); err != nil {
			t.Fatalf("replace cycle edge: %v", err)
		}
		if got, found, err := first.Get(integerKey(1)); err != nil || !found || got.Value != int64(99) {
			t.Fatalf("first replacement = (%#v, %v, %v), want 99", got, found, err)
		}
		back, found, err := second.Get(integerKey(1))
		if err != nil || !found {
			t.Fatalf("second back edge after replacement: found=%v err=%v", found, err)
		}
		backTarget, ok := back.Value.(*Dictionary)
		if !ok || backTarget != first {
			t.Fatalf("second back edge = %T %p, want first %p", back.Value, backTarget, first)
		}

		deleted, found, err := second.Delete(integerKey(1))
		if err != nil || !found {
			t.Fatalf("Delete(back edge): found=%v err=%v", found, err)
		}
		deletedTarget, ok := deleted.Value.(*Dictionary)
		if !ok || deletedTarget != first {
			t.Fatalf("deleted back edge = %T %p, want first %p", deleted.Value, deletedTarget, first)
		}
		if first.Len() != 1 {
			t.Fatalf("first Len() = %d, want 1; deleting second's edge must not mutate first", first.Len())
		}
	})
}

// TestDictionaryCopyFromAliasAndCapacitySemantics covers shared composite
// payloads, self-copy, capacity boundaries, and failure atomicity.
func TestDictionaryCopyFromAliasAndCapacitySemantics(t *testing.T) {
	t.Run("shared composite payload remains aliased", func(t *testing.T) {
		shared := ArrayFrom([]Object{integerKey(1)})
		source, err := NewDictionary(1)
		if err != nil {
			t.Fatal(err)
		}
		destination, err := NewDictionary(2)
		if err != nil {
			t.Fatal(err)
		}
		if err := source.Put(integerKey(1), Object{Kind: ArrayKind, Value: shared}); err != nil {
			t.Fatal(err)
		}
		if err := destination.Put(integerKey(2), Object{Kind: ArrayKind, Value: shared}); err != nil {
			t.Fatal(err)
		}
		if err := destination.CopyFrom(source); err != nil {
			t.Fatalf("CopyFrom with shared payload: %v", err)
		}
		for _, key := range []int64{1, 2} {
			got, found, err := destination.Get(integerKey(key))
			if err != nil || !found {
				t.Fatalf("Get(%d): found=%v err=%v", key, found, err)
			}
			alias, ok := got.Value.(*Array)
			if !ok || alias != shared {
				t.Fatalf("Get(%d) payload = %T %p, want shared array %p", key, got.Value, alias, shared)
			}
		}
		if err := shared.Put(0, integerKey(42)); err != nil {
			t.Fatal(err)
		}
		if got, err := shared.Get(0); err != nil || got.Value != int64(42) {
			t.Fatalf("shared array after mutation = (%#v, %v), want 42", got, err)
		}
	})

	t.Run("self copy is a no-op including self-reference", func(t *testing.T) {
		dictionary, err := NewDictionary(2)
		if err != nil {
			t.Fatal(err)
		}
		if err := dictionary.Put(integerKey(1), Object{Kind: DictionaryKind, Value: dictionary}); err != nil {
			t.Fatal(err)
		}
		if err := dictionary.Put(integerKey(2), integerKey(20)); err != nil {
			t.Fatal(err)
		}
		before := dictionary.Entries()
		if err := dictionary.CopyFrom(dictionary); err != nil {
			t.Fatalf("CopyFrom(self): %v", err)
		}
		after := dictionary.Entries()
		if len(after) != len(before) {
			t.Fatalf("entry count after self-copy = %d, want %d", len(after), len(before))
		}
		for i := range before {
			if !equalDictionaryKey(before[i].Key, after[i].Key) || before[i].Value.Kind != after[i].Value.Kind || before[i].Value.Value != after[i].Value.Value {
				t.Fatalf("entry %d changed after self-copy: before=%#v after=%#v", i, before[i], after[i])
			}
		}
	})

	t.Run("full capacity replacement succeeds without changing order", func(t *testing.T) {
		destination, err := NewDictionary(2)
		if err != nil {
			t.Fatal(err)
		}
		source, err := NewDictionary(2)
		if err != nil {
			t.Fatal(err)
		}
		_ = destination.Put(integerKey(1), integerKey(10))
		_ = destination.Put(integerKey(2), integerKey(20))
		_ = source.Put(integerKey(2), integerKey(200))
		if err := destination.CopyFrom(source); err != nil {
			t.Fatalf("CopyFrom replacement at capacity: %v", err)
		}
		entries := destination.Entries()
		if len(entries) != 2 || entries[0].Key.Value != int64(1) || entries[1].Key.Value != int64(2) {
			t.Fatalf("entry order after replacement = %#v, want keys [1 2]", entries)
		}
		if entries[1].Value.Value != int64(200) {
			t.Fatalf("replacement value = %#v, want 200", entries[1].Value)
		}
	})

	t.Run("capacity failure leaves destination untouched", func(t *testing.T) {
		destination, err := NewDictionary(2)
		if err != nil {
			t.Fatal(err)
		}
		source, err := NewDictionary(2)
		if err != nil {
			t.Fatal(err)
		}
		_ = destination.Put(integerKey(1), integerKey(10))
		_ = destination.Put(integerKey(2), integerKey(20))
		_ = source.Put(integerKey(2), integerKey(200))
		_ = source.Put(integerKey(3), integerKey(300))
		before := destination.Entries()
		if err := destination.CopyFrom(source); err == nil {
			t.Fatal("CopyFrom beyond capacity succeeded, want error")
		}
		after := destination.Entries()
		if len(after) != len(before) {
			t.Fatalf("destination entry count after failed CopyFrom = %d, want %d", len(after), len(before))
		}
		for i := range before {
			if before[i].Key.Value != after[i].Key.Value || before[i].Value.Value != after[i].Value.Value {
				t.Fatalf("destination entry %d changed after failed CopyFrom: before=%#v after=%#v", i, before[i], after[i])
			}
		}
	})

	t.Run("zero capacity accepts only empty copies", func(t *testing.T) {
		zero, err := NewDictionary(0)
		if err != nil {
			t.Fatal(err)
		}
		empty, err := NewDictionary(0)
		if err != nil {
			t.Fatal(err)
		}
		if err := zero.CopyFrom(empty); err != nil {
			t.Fatalf("CopyFrom(empty): %v", err)
		}
		if err := zero.Put(integerKey(1), integerKey(1)); err == nil {
			t.Fatal("Put into zero-capacity dictionary succeeded, want error")
		}
		nonEmpty, err := NewDictionary(1)
		if err != nil {
			t.Fatal(err)
		}
		_ = nonEmpty.Put(integerKey(1), integerKey(1))
		if err := zero.CopyFrom(nonEmpty); err == nil {
			t.Fatal("CopyFrom(non-empty) into zero-capacity dictionary succeeded, want error")
		}
		if zero.Len() != 0 {
			t.Fatalf("zero-capacity dictionary Len() after failed copy = %d, want 0", zero.Len())
		}
	})

	t.Run("deleted entry remains available through detached snapshot", func(t *testing.T) {
		payload := ArrayFrom([]Object{integerKey(5)})
		dictionary, err := NewDictionary(1)
		if err != nil {
			t.Fatal(err)
		}
		if err := dictionary.Put(integerKey(1), Object{Kind: ArrayKind, Value: payload}); err != nil {
			t.Fatal(err)
		}
		snapshot := dictionary.Entries()
		deleted, found, err := dictionary.Delete(integerKey(1))
		if err != nil || !found {
			t.Fatalf("Delete: found=%v err=%v", found, err)
		}
		for label, value := range map[string]Object{"Delete result": deleted, "Entries snapshot": snapshot[0].Value} {
			alias, ok := value.Value.(*Array)
			if !ok || alias != payload {
				t.Errorf("%s payload = %T %p, want original array %p", label, value.Value, alias, payload)
				continue
			}
			if err := alias.Put(0, integerKey(55)); err != nil {
				t.Errorf("%s alias mutation: %v", label, err)
			}
		}
		if got, err := payload.Get(0); err != nil || got.Value != int64(55) {
			t.Fatalf("payload after retained alias mutation = (%#v, %v), want 55", got, err)
		}
		if dictionary.Len() != 0 {
			t.Fatalf("dictionary Len() after Delete = %d, want 0", dictionary.Len())
		}
	})
}

// TestDictionaryKeyNormalizationBoundaries locks down scalar key aliases,
// duplicate normalization order, and CopyFrom validation atomicity.
func TestDictionaryKeyNormalizationBoundaries(t *testing.T) {
	t.Run("string and name forms share one canonical key", func(t *testing.T) {
		forms := []Object{
			{Kind: StringKind, Value: "alpha"},
			{Kind: NameKind, Value: "alpha"},
			{Kind: LiteralNameKind, Value: "alpha"},
			{Kind: ImmediateNameKind, Value: "alpha"},
		}
		dictionary, err := NewDictionary(1)
		if err != nil {
			t.Fatal(err)
		}
		for i, key := range forms {
			if err := dictionary.Put(key, integerKey(int64(i+1))); err != nil {
				t.Fatalf("Put form %d: %v", i, err)
			}
		}
		if dictionary.Len() != 1 {
			t.Fatalf("Len() = %d, want 1 for equivalent name forms", dictionary.Len())
		}
		entries := dictionary.Entries()
		if entries[0].Key.Kind != LiteralNameKind || entries[0].Key.Value != "alpha" {
			t.Fatalf("canonical stored key = %#v, want literal name alpha", entries[0].Key)
		}
		for _, key := range forms {
			got, found, err := dictionary.Get(key)
			if err != nil || !found || got.Value != int64(4) {
				t.Errorf("Get(%#v) = (%#v, %v, %v), want final value 4", key, got, found, err)
			}
		}
	})

	t.Run("normalization keeps first position and last equivalent value", func(t *testing.T) {
		entries, err := normalizeDictionaryEntries([]Entry{
			{Key: integerKey(1), Value: integerKey(10)},
			{Key: Object{Kind: StringKind, Value: "x"}, Value: integerKey(20)},
			{Key: Object{Kind: LiteralNameKind, Value: "x"}, Value: integerKey(30)},
			{Key: integerKey(2), Value: integerKey(40)},
		})
		if err != nil {
			t.Fatal(err)
		}
		if len(entries) != 3 {
			t.Fatalf("normalized length = %d, want 3", len(entries))
		}
		if entries[0].Key.Value != int64(1) || entries[1].Key.Kind != LiteralNameKind ||
			entries[1].Key.Value != "x" || entries[2].Key.Value != int64(2) {
			t.Fatalf("normalized key order = %#v, want [1 /x 2]", entries)
		}
		if entries[1].Value.Value != int64(30) {
			t.Fatalf("normalized duplicate value = %#v, want last value 30", entries[1].Value)
		}
	})

	t.Run("integer real aliases collapse at exact boundaries", func(t *testing.T) {
		tests := []struct {
			name    string
			integer int64
			real    float64
			equal   bool
		}{
			{name: "minimum int64", integer: math.MinInt64, real: -0x1p63, equal: true},
			{name: "exact 2^53", integer: 1 << 53, real: 0x1p53, equal: true},
			{name: "integer not representable by float64", integer: 1<<53 + 1, real: 0x1p53, equal: false},
			{name: "maximum int64 boundary", integer: math.MaxInt64, real: 0x1p63, equal: false},
			{name: "fractional", integer: 7, real: 7.5, equal: false},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				if got := equalDictionaryKey(integerKey(tt.integer), realKey(tt.real)); got != tt.equal {
					t.Fatalf("equalDictionaryKey(%d, %.17g) = %v, want %v", tt.integer, tt.real, got, tt.equal)
				}
			})
		}
	})

	t.Run("malformed source key leaves destination untouched", func(t *testing.T) {
		destination, err := NewDictionary(3)
		if err != nil {
			t.Fatal(err)
		}
		if err := destination.Put(integerKey(1), integerKey(10)); err != nil {
			t.Fatal(err)
		}
		before := destination.Entries()
		source, err := NewDictionary(2)
		if err != nil {
			t.Fatal(err)
		}
		source.entries = []Entry{
			{Key: integerKey(2), Value: integerKey(20)},
			{Key: Object{Kind: ArrayKind, Value: ArrayFrom(nil)}, Value: integerKey(30)},
		}
		if err := destination.CopyFrom(source); err == nil {
			t.Fatal("CopyFrom accepted malformed composite key, want error")
		}
		after := destination.Entries()
		if len(after) != len(before) || after[0].Key.Value != before[0].Key.Value || after[0].Value.Value != before[0].Value.Value {
			t.Fatalf("destination changed after invalid source: before=%#v after=%#v", before, after)
		}
	})

	t.Run("malformed destination key leaves destination untouched", func(t *testing.T) {
		destination, err := NewDictionary(3)
		if err != nil {
			t.Fatal(err)
		}
		destination.entries = []Entry{
			{Key: Object{Kind: ArrayKind, Value: ArrayFrom(nil)}, Value: integerKey(1)},
		}
		before := destination.Entries()
		source, err := NewDictionary(1)
		if err != nil {
			t.Fatal(err)
		}
		if err := source.Put(integerKey(2), integerKey(20)); err != nil {
			t.Fatal(err)
		}
		if err := destination.CopyFrom(source); err == nil {
			t.Fatal("CopyFrom accepted malformed destination snapshot, want error")
		}
		after := destination.Entries()
		if len(after) != len(before) || after[0].Key.Kind != before[0].Key.Kind || after[0].Key.Value != before[0].Key.Value {
			t.Fatalf("destination changed after invalid destination snapshot: before=%#v after=%#v", before, after)
		}
	})

	t.Run("capacity is checked after equivalent source keys collapse", func(t *testing.T) {
		destination, err := NewDictionary(1)
		if err != nil {
			t.Fatal(err)
		}
		source, err := NewDictionary(3)
		if err != nil {
			t.Fatal(err)
		}
		source.entries = []Entry{
			{Key: Object{Kind: StringKind, Value: "beta"}, Value: integerKey(1)},
			{Key: Object{Kind: NameKind, Value: "beta"}, Value: integerKey(2)},
			{Key: Object{Kind: ImmediateNameKind, Value: "beta"}, Value: integerKey(3)},
		}
		if err := destination.CopyFrom(source); err != nil {
			t.Fatalf("CopyFrom duplicate aliases into capacity 1: %v", err)
		}
		if destination.Len() != 1 {
			t.Fatalf("destination Len() = %d, want 1", destination.Len())
		}
		got, found, err := destination.Get(Object{Kind: LiteralNameKind, Value: "beta"})
		if err != nil || !found || got.Value != int64(3) {
			t.Fatalf("Get(/beta) = (%#v, %v, %v), want last value 3", got, found, err)
		}
	})
}

// TestDictionaryAccessModePermissionMatrix verifies dictionary read/write
// permissions and the monotonic access restrictions shared by PostScript composites.
func TestDictionaryAccessModePermissionMatrix(t *testing.T) {
	modes := []struct {
		name   string
		access Access
		read   bool
		write  bool
	}{
		{name: "read-write", access: ReadWrite, read: true, write: true},
		{name: "read-only", access: ReadOnly, read: true, write: false},
		{name: "execute-only", access: ExecuteOnly, read: false, write: false},
		{name: "no-access", access: NoAccess, read: false, write: false},
	}
	for _, mode := range modes {
		t.Run(mode.name, func(t *testing.T) {
			dictionary, err := NewDictionary(3)
			if err != nil {
				t.Fatal(err)
			}
			if err := dictionary.Put(integerKey(1), integerKey(10)); err != nil {
				t.Fatal(err)
			}
			if err := dictionary.SetAccess(mode.access); err != nil {
				t.Fatal(err)
			}

			_, found, readErr := dictionary.Get(integerKey(1))
			if (readErr == nil && found) != mode.read {
				t.Fatalf("Get readable/found = %v/%v, err=%v; want readable=%v", readErr == nil, found, readErr, mode.read)
			}
			putErr := dictionary.Put(integerKey(2), integerKey(20))
			if (putErr == nil) != mode.write {
				t.Fatalf("Put err=%v; writable=%v, want %v", putErr, putErr == nil, mode.write)
			}
			_, deleted, deleteErr := dictionary.Delete(integerKey(1))
			if (deleteErr == nil && deleted) != mode.write {
				t.Fatalf("Delete deleted=%v err=%v; want writable=%v", deleted, deleteErr, mode.write)
			}

			source, err := NewDictionary(1)
			if err != nil {
				t.Fatal(err)
			}
			if err := source.Put(integerKey(3), integerKey(30)); err != nil {
				t.Fatal(err)
			}
			copyErr := dictionary.CopyFrom(source)
			if (copyErr == nil) != mode.write {
				t.Fatalf("CopyFrom as destination err=%v; want writable=%v", copyErr, mode.write)
			}
		})
	}

	t.Run("read-only source remains copyable", func(t *testing.T) {
		source, _ := NewDictionary(1)
		destination, _ := NewDictionary(1)
		if err := source.Put(integerKey(1), integerKey(10)); err != nil {
			t.Fatal(err)
		}
		if err := source.SetAccess(ReadOnly); err != nil {
			t.Fatal(err)
		}
		if err := destination.CopyFrom(source); err != nil {
			t.Fatalf("CopyFrom ReadOnly source: %v", err)
		}
		if got, found, err := destination.Get(integerKey(1)); err != nil || !found || got.Value != int64(10) {
			t.Fatalf("copied value = (%#v,%v,%v), want 10,true,nil", got, found, err)
		}
	})

	t.Run("execute-only and no-access sources are not copyable", func(t *testing.T) {
		for _, access := range []Access{ExecuteOnly, NoAccess} {
			source, _ := NewDictionary(1)
			destination, _ := NewDictionary(1)
			if err := source.Put(integerKey(1), integerKey(10)); err != nil {
				t.Fatal(err)
			}
			if err := source.SetAccess(access); err != nil {
				t.Fatal(err)
			}
			if err := destination.CopyFrom(source); err == nil {
				t.Errorf("CopyFrom source access %v unexpectedly succeeded", access)
			}
		}
	})

	t.Run("access restrictions cannot be relaxed", func(t *testing.T) {
		dictionary, _ := NewDictionary(1)
		if err := dictionary.SetAccess(ReadOnly); err != nil {
			t.Fatal(err)
		}
		if err := dictionary.SetAccess(ExecuteOnly); err != nil {
			t.Fatal(err)
		}
		if err := dictionary.SetAccess(ReadOnly); err == nil {
			t.Fatal("ExecuteOnly to ReadOnly unexpectedly restored read access")
		}
		if err := dictionary.SetAccess(ReadWrite); err == nil {
			t.Fatal("ExecuteOnly to ReadWrite unexpectedly restored permissions")
		}
	})
}


func TestDictionaryEntriesRespectsReadAccess(t *testing.T) {
	for _, access := range []Access{ReadWrite, ReadOnly, ExecuteOnly, NoAccess} {
		t.Run(map[Access]string{ReadWrite: "read-write", ReadOnly: "read-only", ExecuteOnly: "execute-only", NoAccess: "no-access"}[access], func(t *testing.T) {
			dictionary, err := NewDictionary(1)
			if err != nil {
				t.Fatal(err)
			}
			if err := dictionary.Put(integerKey(1), integerKey(10)); err != nil {
				t.Fatal(err)
			}
			if err := dictionary.SetAccess(access); err != nil {
				t.Fatal(err)
			}
			entries := dictionary.Entries()
			if access == ExecuteOnly || access == NoAccess {
				if entries != nil {
					t.Fatalf("Entries() = %#v, want nil for unreadable dictionary", entries)
				}
				return
			}
			if len(entries) != 1 || entries[0].Key.Value != int64(1) || entries[0].Value.Value != int64(10) {
				t.Fatalf("Entries() = %#v, want one readable entry", entries)
			}
			entries[0] = Entry{Key: integerKey(99), Value: integerKey(99)}
			value, found, err := dictionary.Get(integerKey(1))
			if err != nil || !found || value.Value != int64(10) {
				t.Fatalf("mutating Entries snapshot changed dictionary: value=%#v found=%v err=%v", value, found, err)
			}
		})
	}
}


func TestDictionaryEntriesRechecksAccessAfterRestrictions(t *testing.T) {
	dictionary, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	if err := dictionary.Put(integerKey(1), integerKey(10)); err != nil {
		t.Fatal(err)
	}

	initial := dictionary.Entries()
	if len(initial) != 1 {
		t.Fatalf("initial Entries() length = %d, want 1", len(initial))
	}
	for _, access := range []Access{ExecuteOnly, NoAccess} {
		if err := dictionary.SetAccess(access); err != nil {
			t.Fatalf("SetAccess(%v): %v", access, err)
		}
		if entries := dictionary.Entries(); entries != nil {
			t.Errorf("Entries() after access restriction %v = %#v, want nil", access, entries)
		}
		// A detached snapshot acquired before restriction cannot be revoked;
		// the restriction applies to subsequent reads from the live dictionary.
		if len(initial) != 1 || initial[0].Key.Value != int64(1) || initial[0].Value.Value != int64(10) {
			t.Errorf("pre-restriction detached snapshot changed after access %v: %#v", access, initial)
		}
	}
}


func TestDictionaryEntriesDistinguishesEmptyReadableFromUnreadable(t *testing.T) {
	readable, err := NewDictionary(0)
	if err != nil {
		t.Fatal(err)
	}
	entries := readable.Entries()
	if entries == nil {
		t.Fatal("Entries() on an empty readable dictionary returned nil; want a non-nil empty snapshot")
	}
	if len(entries) != 0 {
		t.Fatalf("empty dictionary Entries() length = %d, want 0", len(entries))
	}

	for _, access := range []Access{ExecuteOnly, NoAccess} {
		restricted, err := NewDictionary(0)
		if err != nil {
			t.Fatal(err)
		}
		if err := restricted.SetAccess(access); err != nil {
			t.Fatal(err)
		}
		if got := restricted.Entries(); got != nil {
			t.Errorf("Entries() at access %v = %#v, want nil", access, got)
		}
	}
}


func TestArraySliceSharesElementsAndCapsCapacity(t *testing.T) {
	array := ArrayFrom([]Object{integerKey(1), integerKey(2), integerKey(3), integerKey(4)})
	view, err := array.Slice(1, 3)
	if err != nil {
		t.Fatalf("Slice(1, 3): %v", err)
	}
	if view.Len() != 2 {
		t.Fatalf("slice length = %d, want 2", view.Len())
	}
	if cap(view.values) != view.Len() {
		t.Fatalf("slice capacity = %d, want clipped capacity %d", cap(view.values), view.Len())
	}
	if err := view.Put(0, integerKey(20)); err != nil {
		t.Fatalf("mutate slice view: %v", err)
	}
	if got, err := array.Get(1); err != nil || got.Value != int64(20) {
		t.Fatalf("parent element after view mutation = (%#v, %v), want 20", got, err)
	}

	view.values = append(view.values, integerKey(99))
	if array.Len() != 4 {
		t.Fatalf("parent length after appending to view = %d, want 4", array.Len())
	}
	if got, err := array.Get(3); err != nil || got.Value != int64(4) {
		t.Fatalf("parent trailing element after append to view = (%#v, %v), want 4", got, err)
	}
}


// TestDictionaryKeyValidationMalformedPayloadMatrix covers every scalar key
// family with malformed payloads and unsupported composite/operator kinds.
func TestDictionaryKeyValidationMalformedPayloadMatrix(t *testing.T) {
	malformed := []struct {
		name string
		key  Object
	}{
		{name: "integer payload", key: Object{Kind: IntegerKind, Value: "1"}},
		{name: "real payload", key: Object{Kind: RealKind, Value: int64(1)}},
		{name: "boolean payload", key: Object{Kind: BooleanKind, Value: "true"}},
		{name: "string payload", key: Object{Kind: StringKind, Value: []byte("key")}},
		{name: "name payload", key: Object{Kind: NameKind, Value: 1}},
		{name: "literal name payload", key: Object{Kind: LiteralNameKind, Value: 1}},
		{name: "immediate name payload", key: Object{Kind: ImmediateNameKind, Value: 1}},
		{name: "encoded name payload", key: Object{Kind: EncodedNameKind, Value: "encoded"}},
		{name: "unresolved encoded name", key: Object{Kind: EncodedNameKind, Value: lexer.EncodedSystemName{Index: 226}}},
		{name: "array", key: Object{Kind: ArrayKind, Value: &Array{}}},
		{name: "procedure", key: Object{Kind: ProcedureKind}},
		{name: "operator", key: Object{Kind: OperatorKind, Value: "add"}},
		{name: "null", key: Object{Kind: NullKind}},
	}
	for _, tc := range malformed {
		t.Run(tc.name, func(t *testing.T) {
			if err := validateDictionaryKey(tc.key); err == nil {
				t.Fatalf("validateDictionaryKey(%#v) succeeded", tc.key)
			}
			if _, ok := dictionaryName(tc.key); ok {
				t.Fatalf("dictionaryName(%#v) unexpectedly resolved a name", tc.key)
			}
			if equalDictionaryKey(tc.key, tc.key) {
				t.Fatalf("malformed/unsupported key unexpectedly equals itself: %#v", tc.key)
			}
		})
	}
}

func TestDictionaryAccessSetAccessDefensiveBranches(t *testing.T) {
	var nilDictionary *Dictionary
	if nilDictionary.Access() != NoAccess {
		t.Fatalf("nil dictionary Access() = %v, want NoAccess", nilDictionary.Access())
	}
	if err := nilDictionary.SetAccess(ReadOnly); err == nil {
		t.Fatal("nil dictionary SetAccess succeeded")
	}

	dictionary, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := dictionary.SetAccess(Access(255)); err == nil {
		t.Fatal("dictionary accepted invalid access mode")
	}
	if err := dictionary.SetAccess(ReadOnly); err != nil {
		t.Fatal(err)
	}
	if err := dictionary.SetAccess(ReadWrite); err == nil {
		t.Fatal("dictionary access was increased")
	}
}

// TestDictionaryLookupIndexTracksScalarAliasesAndMutations ensures the
// accelerated lookup path preserves PostScript key equivalence and mutation semantics.
func TestDictionaryLookupIndexTracksScalarAliasesAndMutations(t *testing.T) {
	dictionary, err := NewDictionary(5)
	if err != nil {
		t.Fatal(err)
	}
	if err := dictionary.Put(Object{Kind: StringKind, Value: "alpha"}, integerKey(10)); err != nil {
		t.Fatal(err)
	}
	if err := dictionary.Put(realKey(7), integerKey(20)); err != nil {
		t.Fatal(err)
	}
	if err := dictionary.Put(realKey(7.5), integerKey(30)); err != nil {
		t.Fatal(err)
	}

	// Build the index through a read, then exercise replacement through an
	// integer alias and retrieval through every supported name spelling.
	for _, key := range []Object{
		{Kind: LiteralNameKind, Value: "alpha"},
		{Kind: NameKind, Value: "alpha"},
		{Kind: ImmediateNameKind, Value: "alpha"},
	} {
		if got, found, err := dictionary.Get(key); err != nil || !found || got.Value != int64(10) {
			t.Fatalf("Get(%#v) = (%#v, %v, %v), want 10,true,nil", key, got, found, err)
		}
	}
	if err := dictionary.Put(integerKey(7), integerKey(21)); err != nil {
		t.Fatal(err)
	}
	if dictionary.Len() != 3 {
		t.Fatalf("Len after equivalent numeric replacement = %d, want 3", dictionary.Len())
	}
	if got, found, err := dictionary.Get(realKey(7)); err != nil || !found || got.Value != int64(21) {
		t.Fatalf("Get(7.0) after integer replacement = (%#v, %v, %v), want 21,true,nil", got, found, err)
	}

	if _, deleted, err := dictionary.Delete(Object{Kind: StringKind, Value: "alpha"}); err != nil || !deleted {
		t.Fatalf("Delete(string alpha) = deleted %v, err %v; want true,nil", deleted, err)
	}
	if _, found, err := dictionary.Get(Object{Kind: LiteralNameKind, Value: "alpha"}); err != nil || found {
		t.Fatalf("Get(/alpha) after delete = found %v, err %v; want false,nil", found, err)
	}
	if err := dictionary.Put(Object{Kind: BooleanKind, Value: true}, integerKey(40)); err != nil {
		t.Fatal(err)
	}
	if got, found, err := dictionary.Get(Object{Kind: BooleanKind, Value: true}); err != nil || !found || got.Value != int64(40) {
		t.Fatalf("Get(true) after delete/append = (%#v, %v, %v), want 40,true,nil", got, found, err)
	}

	source, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := source.Put(Object{Kind: EncodedNameKind, Value: lexer.EncodedSystemName{Index: 0}}, integerKey(50)); err != nil {
		t.Fatalf("Put encoded name: %v", err)
	}
	if err := dictionary.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom: %v", err)
	}
	encodedName, ok := dictionaryName(Object{Kind: EncodedNameKind, Value: lexer.EncodedSystemName{Index: 0}})
	if !ok {
		t.Fatal("encoded system name index 0 did not resolve")
	}
	if got, found, err := dictionary.Get(Object{Kind: LiteralNameKind, Value: encodedName}); err != nil || !found || got.Value != int64(50) {
		t.Fatalf("Get(canonical encoded name) = (%#v, %v, %v), want 50,true,nil", got, found, err)
	}
}
