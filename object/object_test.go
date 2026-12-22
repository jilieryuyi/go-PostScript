package object

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"math"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/jilieryuyi/go-PostScript/lexer"
	"github.com/jilieryuyi/go-PostScript/parser"
)

func TestConvertPreservesObjectKindsAndAttributes(t *testing.T) {
	source := []byte("42 3.5 true /literal executable (text) [1 /item] { add } << /key 7 >>")
	parsed, err := parser.ParseSource(source)
	if err != nil {
		t.Fatalf("parse source: %v", err)
	}
	program, err := Convert(parsed)
	if err != nil {
		t.Fatalf("convert program: %v", err)
	}
	if len(program.Objects) != 9 {
		t.Fatalf("objects = %d, want 9", len(program.Objects))
	}
	want := []Kind{
		IntegerKind, RealKind, BooleanKind, LiteralNameKind, NameKind,
		StringKind, ArrayKind, ProcedureKind, DictionaryKind,
	}
	for i, kind := range want {
		if got := program.Objects[i].Kind; got != kind {
			t.Errorf("object %d kind = %s, want %s", i, got, kind)
		}
	}
	if !program.Objects[4].Executable || program.Objects[3].Executable {
		t.Errorf("name execution attributes lost: literal=%v executable=%v", program.Objects[3].Executable, program.Objects[4].Executable)
	}
	if len(program.Objects[6].Children) != 2 || len(program.Objects[7].Children) != 1 || len(program.Objects[8].Children) != 2 {
		t.Fatalf("composite children counts = array:%d procedure:%d dictionary:%d",
			len(program.Objects[6].Children), len(program.Objects[7].Children), len(program.Objects[8].Children))
	}
	if program.Objects[6].Children[1].Kind != LiteralNameKind || !program.Objects[7].Executable {
		t.Fatalf("nested attributes not preserved: %#v / %#v", program.Objects[6].Children[1], program.Objects[7])
	}
	if program.Objects[0].Start.Offset != 0 || program.Objects[0].End.Offset <= program.Objects[0].Start.Offset {
		t.Errorf("source span not preserved: %#v", program.Objects[0])
	}
}

func TestConvertPreservesUnresolvedAndResolvedSystemNames(t *testing.T) {
	source := []byte{145, 7, 146, 8}
	parsed, err := parser.ParseSource(source)
	if err != nil {
		t.Fatalf("parse encoded names: %v", err)
	}
	program, err := Convert(parsed)
	if err != nil {
		t.Fatalf("convert encoded names: %v", err)
	}
	if len(program.Objects) != 2 || program.Objects[0].Kind != EncodedNameKind || program.Objects[1].Kind != EncodedNameKind {
		t.Fatalf("encoded objects = %#v", program.Objects)
	}
	first := program.Objects[0].Value.(lexer.EncodedSystemName)
	second := program.Objects[1].Value.(lexer.EncodedSystemName)
	if first.Index != 7 || !first.Literal || second.Index != 8 || second.Literal {
		t.Fatalf("encoded values = %#v, %#v", first, second)
	}

	resolver := lexer.SystemNameResolverFunc(func(index uint32) (string, bool) {
		return "resolved", index == 7
	})
	parsed, err = parser.ParseSourceWithSystemNameResolver(source, resolver)
	if err != nil {
		t.Fatalf("parse resolved name: %v", err)
	}
	program, err = Convert(parsed)
	if err != nil {
		t.Fatalf("convert resolved name: %v", err)
	}
	if program.Objects[0].Kind != LiteralNameKind || program.Objects[0].Value != "resolved" || program.Objects[0].Executable {
		t.Fatalf("resolved literal name = %#v", program.Objects[0])
	}
	if program.Objects[1].Kind != EncodedNameKind {
		t.Fatalf("unresolved executable name kind = %s, want encoded-name", program.Objects[1].Kind)
	}
}

func TestConvertRejectsInvalidProgramsAndPayloads(t *testing.T) {
	if _, err := Convert(nil); err == nil || !strings.Contains(err.Error(), "nil parser program") {
		t.Fatalf("Convert(nil) error = %v", err)
	}
	tests := []struct {
		name string
		node parser.Node
		want string
	}{
		{
			name: "unknown node kind",
			node: parser.Node{Kind: parser.NodeKind(255)},
			want: "unknown parser node kind",
		},
		{
			name: "mismatched integer payload",
			node: parser.Node{Kind: parser.AtomNode, Token: lexer.Token{Kind: lexer.Integer, Value: "not-an-integer"}},
			want: "integer token has payload",
		},
		{
			name: "unsupported atomic token",
			node: parser.Node{Kind: parser.AtomNode, Token: lexer.Token{Kind: lexer.ArrayStart}},
			want: "cannot represent an atomic object",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := Convert(&parser.Program{Nodes: []parser.Node{test.node}})
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("Convert() error = %v, want substring %q", err, test.want)
			}
		})
	}
}

func TestConvertEmptyProgramReturnsNonNilSlice(t *testing.T) {
	program, err := Convert(&parser.Program{})
	if err != nil {
		t.Fatalf("Convert(empty): %v", err)
	}
	if program == nil || program.Objects == nil || len(program.Objects) != 0 {
		t.Fatalf("empty object program = %#v, want non-nil empty Objects", program)
	}
}

func TestConvertRejectsCyclicOrExcessivelyNestedNodeGraphs(t *testing.T) {
	children := make([]parser.Node, 1)
	root := parser.Node{Kind: parser.ArrayNode, Token: lexer.Token{Kind: lexer.ArrayStart}, Children: children}
	children[0] = root
	_, err := Convert(&parser.Program{Nodes: []parser.Node{root}})
	if err == nil || !strings.Contains(err.Error(), "maximum object conversion depth") {
		t.Fatalf("Convert(cyclic node graph) error = %v, want bounded-depth error", err)
	}
}

func TestConvertPreservesNullAndMarkObjects(t *testing.T) {
	parsed := &parser.Program{Nodes: []parser.Node{
		{Kind: parser.AtomNode, Token: lexer.Token{Kind: lexer.Null}},
		{Kind: parser.AtomNode, Token: lexer.Token{Kind: lexer.Mark}},
	}}
	program, err := Convert(parsed)
	if err != nil {
		t.Fatalf("convert null and mark: %v", err)
	}
	if len(program.Objects) != 2 || program.Objects[0].Kind != NullKind || program.Objects[1].Kind != MarkKind {
		t.Fatalf("null/mark objects = %#v", program.Objects)
	}
}

func TestConvertRejectsMismatchedCompositeToken(t *testing.T) {
	parsed := &parser.Program{Nodes: []parser.Node{
		{Kind: parser.ArrayNode, Token: lexer.Token{Kind: lexer.String, Value: "not an array"}},
	}}
	_, err := Convert(parsed)
	if err == nil || !strings.Contains(err.Error(), "array node has incompatible token kind") {
		t.Fatalf("Convert(mismatched composite) error = %v", err)
	}
}

func TestDictionaryCRUDAndInsertionOrder(t *testing.T) {
	dictionary, err := NewDictionary(2)
	if err != nil {
		t.Fatalf("NewDictionary: %v", err)
	}
	firstKey := Object{Kind: LiteralNameKind, Value: "first"}
	secondKey := Object{Kind: IntegerKind, Value: int64(2)}
	if err := dictionary.Put(firstKey, Object{Kind: BooleanKind, Value: true}); err != nil {
		t.Fatalf("Put first: %v", err)
	}
	if err := dictionary.Put(secondKey, Object{Kind: StringKind, Value: "two"}); err != nil {
		t.Fatalf("Put second: %v", err)
	}
	if dictionary.Len() != 2 || dictionary.Capacity() != 2 {
		t.Fatalf("size/capacity = %d/%d", dictionary.Len(), dictionary.Capacity())
	}
	if err := dictionary.Put(firstKey, Object{Kind: BooleanKind, Value: false}); err != nil {
		t.Fatalf("replace at capacity: %v", err)
	}
	value, found, err := dictionary.Get(firstKey)
	if err != nil || !found || value.Value != false {
		t.Fatalf("Get first = %#v, %v, %v", value, found, err)
	}
	entries := dictionary.Entries()
	if len(entries) != 2 || entries[0].Key.Value != "first" || entries[1].Key.Value != int64(2) {
		t.Fatalf("insertion order = %#v", entries)
	}
	entries[0].Value.Value = "mutated snapshot"
	value, found, err = dictionary.Get(firstKey)
	if err != nil || !found || value.Value != false {
		t.Fatalf("Entries snapshot changed dictionary: %#v, %v, %v", value, found, err)
	}
	if err := dictionary.Put(Object{Kind: StringKind, Value: "third"}, Object{}); err == nil {
		t.Fatal("Put beyond capacity succeeded")
	}
	deleted, found, err := dictionary.Delete(firstKey)
	if err != nil || !found || deleted.Value != false {
		t.Fatalf("Delete first = %#v, %v, %v", deleted, found, err)
	}
	if dictionary.Len() != 1 {
		t.Fatalf("Len after delete = %d, want 1", dictionary.Len())
	}
	if _, found, err := dictionary.Get(firstKey); err != nil || found {
		t.Fatalf("Get deleted key = found %v, err %v", found, err)
	}
	if err := dictionary.Put(Object{Kind: StringKind, Value: "third"}, Object{Kind: NullKind}); err != nil {
		t.Fatalf("Put after delete: %v", err)
	}
}

func TestDictionaryRejectsUnsupportedAndMalformedKeys(t *testing.T) {
	dictionary, err := NewDictionary(3)
	if err != nil {
		t.Fatalf("NewDictionary: %v", err)
	}
	tests := []struct {
		name string
		key  Object
		want string
	}{
		{name: "array key", key: Object{Kind: ArrayKind}, want: "not supported as a scalar key"},
		{name: "procedure key", key: Object{Kind: ProcedureKind}, want: "not supported as a scalar key"},
		{name: "invalid integer payload", key: Object{Kind: IntegerKind, Value: "1"}, want: "integer dictionary key has payload"},
		{name: "invalid name payload", key: Object{Kind: NameKind, Value: 1}, want: "name dictionary key has payload"},
		{name: "null key with nil payload", key: Object{Kind: NullKind}, want: "null is not a valid dictionary key"},
		{name: "null key with malformed payload", key: Object{Kind: NullKind, Value: "bad"}, want: "null is not a valid dictionary key"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := dictionary.Put(test.key, Object{}); err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("Put error = %v, want substring %q", err, test.want)
			}
		})
	}
}

func TestDictionaryCapacityAndNilReceiver(t *testing.T) {
	if _, err := NewDictionary(-1); err == nil {
		t.Fatal("NewDictionary(-1) succeeded")
	}
	zero, err := NewDictionary(0)
	if err != nil {
		t.Fatalf("NewDictionary(0): %v", err)
	}
	if err := zero.Put(Object{Kind: IntegerKind, Value: int64(1)}, Object{}); err == nil {
		t.Fatal("zero-capacity dictionary accepted an entry")
	}
	var nilDictionary *Dictionary
	if nilDictionary.Access() != NoAccess {
		t.Fatalf("nil dictionary Access = %v, want NoAccess", nilDictionary.Access())
	}
	if nilDictionary.Len() != 0 || nilDictionary.Capacity() != 0 || nilDictionary.Entries() != nil {
		t.Fatal("nil dictionary accessors returned unexpected values")
	}
	if _, _, err := nilDictionary.Get(Object{Kind: NullKind}); err == nil {
		t.Fatal("nil dictionary Get succeeded")
	}
	if err := nilDictionary.Put(Object{Kind: NullKind}, Object{}); err == nil {
		t.Fatal("nil dictionary Put succeeded")
	}
	if _, _, err := nilDictionary.Delete(Object{Kind: NullKind}); err == nil {
		t.Fatal("nil dictionary Delete succeeded")
	}
}

func TestDictionaryNameAttributesDoNotAffectKeyIdentity(t *testing.T) {
	dictionary, err := NewDictionary(1)
	if err != nil {
		t.Fatalf("NewDictionary: %v", err)
	}
	if err := dictionary.Put(Object{Kind: NameKind, Value: "x", Executable: true}, Object{Value: int64(1)}); err != nil {
		t.Fatal(err)
	}
	if err := dictionary.Put(Object{Kind: LiteralNameKind, Value: "x"}, Object{Value: int64(2)}); err != nil {
		t.Fatal(err)
	}
	if dictionary.Len() != 1 {
		t.Fatalf("Len = %d, want one key for executable/literal name aliases", dictionary.Len())
	}
	got, found, err := dictionary.Get(Object{Kind: ImmediateNameKind, Value: "x", Executable: true})
	if err != nil || !found || got.Value != int64(2) {
		t.Fatalf("immediate-name alias lookup = %#v found=%v err=%v", got, found, err)
	}
}

func TestArrayMutationAccessAndSlices(t *testing.T) {
	array, err := NewArray(3)
	if err != nil {
		t.Fatalf("NewArray: %v", err)
	}
	if array.Len() != 3 {
		t.Fatalf("Len = %d, want 3", array.Len())
	}
	if err := array.Put(1, Object{Kind: IntegerKind, Value: int64(42)}); err != nil {
		t.Fatal(err)
	}
	value, err := array.Get(1)
	if err != nil || value.Value != int64(42) {
		t.Fatalf("Get = %#v, %v", value, err)
	}
	slice, err := array.Slice(1, 3)
	if err != nil {
		t.Fatal(err)
	}
	if slice.Len() != 2 {
		t.Fatalf("slice Len = %d, want 2", slice.Len())
	}
	if err := slice.Put(0, Object{Kind: IntegerKind, Value: int64(7)}); err != nil {
		t.Fatal(err)
	}
	value, _ = array.Get(1)
	if value.Value != int64(7) {
		t.Fatal("slice mutation was not visible in source array")
	}
	snapshot, err := array.Values()
	if err != nil {
		t.Fatal(err)
	}
	snapshot[1] = Object{Kind: NullKind}
	value, _ = array.Get(1)
	if value.Value != int64(7) {
		t.Fatal("Values snapshot changed source array")
	}
	if err := array.SetAccess(ReadOnly); err != nil {
		t.Fatal(err)
	}
	if err := array.Put(0, Object{}); err == nil {
		t.Fatal("write to read-only array succeeded")
	}
	if err := array.SetAccess(ExecuteOnly); err != nil {
		t.Fatalf("restrict read-only array to execute-only: %v", err)
	}
	if _, err := array.Get(0); err == nil {
		t.Fatal("read from execute-only array succeeded")
	}
	writeOnlyArray := ArrayFrom(nil)
	if err := writeOnlyArray.SetAccess(ExecuteOnly); err != nil {
		t.Fatal(err)
	}
	if _, err := writeOnlyArray.Get(0); err == nil {
		t.Fatal("read from execute-only array succeeded")
	}
	if err := writeOnlyArray.Put(0, Object{}); err == nil {
		t.Fatal("write to execute-only array succeeded")
	}
	if _, err := NewArray(-1); err == nil {
		t.Fatal("NewArray(-1) succeeded")
	}
	if _, err := array.Slice(-1, 1); err == nil {
		t.Fatal("invalid slice succeeded")
	}
	if err := array.SetAccess(Access(255)); err == nil {
		t.Fatal("invalid access mode accepted")
	}
}

func TestArrayFromCopiesInputAndNilReceiver(t *testing.T) {
	values := []Object{{Kind: IntegerKind, Value: int64(1)}}
	array := ArrayFrom(values)
	values[0].Value = int64(2)
	got, err := array.Get(0)
	if err != nil || got.Value != int64(1) {
		t.Fatalf("ArrayFrom did not copy input: %#v, %v", got, err)
	}
	var nilArray *Array
	if nilArray.Len() != 0 || nilArray.Access() != NoAccess {
		t.Fatalf("nil array Len/Access = %d/%v, want 0/NoAccess", nilArray.Len(), nilArray.Access())
	}
	if _, err := nilArray.Get(0); err == nil {
		t.Fatal("nil array Get succeeded")
	}
	if err := nilArray.Put(0, Object{}); err == nil {
		t.Fatal("nil array Put succeeded")
	}
	if _, err := nilArray.Slice(0, 0); err == nil {
		t.Fatal("nil array Slice succeeded")
	}
	if _, err := nilArray.Values(); err == nil {
		t.Fatal("nil array Values succeeded")
	}
}

func TestArrayFromCopiesOuterSlotsAndSharesCompositeChildren(t *testing.T) {
	children := []Object{
		{Kind: IntegerKind, Value: int64(1)},
		{Kind: IntegerKind, Value: int64(2)},
	}
	input := []Object{{Kind: ArrayKind, Children: children}}
	array := ArrayFrom(input)

	// ArrayFrom detaches the outer element slice, so replacing an input slot
	// must not replace the stored Object.
	input[0] = Object{Kind: BooleanKind, Value: true}
	stored, err := array.Get(0)
	if err != nil || stored.Kind != ArrayKind || len(stored.Children) != 2 {
		t.Fatalf("ArrayFrom outer slot = %#v, err=%v", stored, err)
	}

	// Object is copied shallowly: the nested Children storage remains shared.
	children[0].Value = int64(10)
	if got, err := array.Get(0); err != nil || got.Children[0].Value != int64(10) {
		t.Fatalf("ArrayFrom did not preserve nested Children sharing: %#v, err=%v", got, err)
	}

	// Replacing the caller's Children slice header is local to the caller's
	// Object; it must not retarget the Array's already-copied Object header.
	input = []Object{{Kind: ArrayKind, Children: []Object{{Kind: IntegerKind, Value: int64(99)}}}}
	if got, err := array.Get(0); err != nil || got.Children[0].Value != int64(10) {
		t.Fatalf("replacing caller Children header changed Array: %#v, err=%v", got, err)
	}

	// Mutating the shared backing storage remains visible through Array.Get.
	children[1] = Object{Kind: BooleanKind, Value: false}
	if got, err := array.Get(0); err != nil || got.Children[1].Kind != BooleanKind || got.Children[1].Value != false {
		t.Fatalf("nested Children slot mutation was not shared: %#v, err=%v", got, err)
	}
}

func TestArrayFromPreservesSharedChildrenAcrossSiblingObjects(t *testing.T) {
	shared := []Object{
		{Kind: IntegerKind, Value: int64(1)},
		{Kind: IntegerKind, Value: int64(2)},
	}
	input := []Object{
		{Kind: ArrayKind, Children: shared},
		{Kind: ProcedureKind, Children: shared},
	}
	array := ArrayFrom(input)

	// ArrayFrom copies the outer slots but must preserve the alias graph
	// between nested Children slices belonging to different root objects.
	left, err := array.Get(0)
	if err != nil {
		t.Fatal(err)
	}
	right, err := array.Get(1)
	if err != nil {
		t.Fatal(err)
	}
	left.Children[0].Value = int64(10)
	if got, err := array.Get(1); err != nil || got.Children[0].Value != int64(10) {
		t.Fatalf("sibling Children did not retain shared backing storage: %#v, err=%v", got, err)
	}

	right.Children[1] = Object{Kind: BooleanKind, Value: true}
	if got, err := array.Get(0); err != nil || got.Children[1].Kind != BooleanKind || got.Children[1].Value != true {
		t.Fatalf("reverse sibling Children mutation was not shared: %#v, err=%v", got, err)
	}

	// Replacing caller-owned outer slots must not replace either copied root.
	input[0] = Object{Kind: NullKind}
	input[1] = Object{Kind: NullKind}
	for index, wantKind := range []Kind{ArrayKind, ProcedureKind} {
		got, err := array.Get(index)
		if err != nil || got.Kind != wantKind {
			t.Fatalf("Array.Get(%d) after input replacement = %#v, err=%v; want kind %v", index, got, err, wantKind)
		}
	}
}

func TestArrayFromPreservesOverlappingChildrenViews(t *testing.T) {
	backing := []Object{
		{Kind: IntegerKind, Value: int64(1)},
		{Kind: IntegerKind, Value: int64(2)},
		{Kind: IntegerKind, Value: int64(3)},
		{Kind: IntegerKind, Value: int64(4)},
	}
	input := []Object{
		{Kind: ArrayKind, Children: backing[:3]},
		{Kind: ProcedureKind, Children: backing[1:]},
	}
	array := ArrayFrom(input)

	left, err := array.Get(0)
	if err != nil {
		t.Fatal(err)
	}
	right, err := array.Get(1)
	if err != nil {
		t.Fatal(err)
	}
	if len(left.Children) != 3 || len(right.Children) != 3 {
		t.Fatalf("overlapping Children lengths = %d/%d, want 3/3", len(left.Children), len(right.Children))
	}

	// The views begin at different offsets; only their intersecting slots alias.
	left.Children[1].Value = int64(20)
	if got := right.Children[0].Value; got != int64(20) {
		t.Fatalf("overlap mutation through left view = %#v, want 20", got)
	}
	right.Children[1] = Object{Kind: BooleanKind, Value: true}
	if got := left.Children[2]; got.Kind != BooleanKind || got.Value != true {
		t.Fatalf("overlap slot mutation through right view = %#v, want true Boolean", got)
	}

	// Non-overlapping endpoints remain distinct.
	left.Children[0].Value = int64(10)
	right.Children[2].Value = int64(40)
	if got := right.Children[0].Value; got != int64(20) {
		t.Fatalf("left endpoint write changed overlap unexpectedly: %#v", got)
	}
	if got := left.Children[2]; got.Kind != BooleanKind || got.Value != true {
		t.Fatalf("right endpoint write changed left view unexpectedly: %#v", got)
	}

	// Slice headers are copied into the outer Array slots. Re-slicing one
	// returned Object does not retarget the sibling's stored view.
	left.Children = left.Children[:1]
	if got, err := array.Get(0); err != nil || len(got.Children) != 3 {
		t.Fatalf("local Children header replacement changed stored view: %#v, err=%v", got, err)
	}
	if got, err := array.Get(1); err != nil || len(got.Children) != 3 {
		t.Fatalf("local Children header replacement changed sibling view: %#v, err=%v", got, err)
	}
}

func TestArrayFromChildrenAppendCapacityAndReallocation(t *testing.T) {
	t.Run("append within shared capacity", func(t *testing.T) {
		backing := make([]Object, 3, 6)
		backing[0] = Object{Kind: IntegerKind, Value: int64(1)}
		backing[1] = Object{Kind: IntegerKind, Value: int64(2)}
		backing[2] = Object{Kind: IntegerKind, Value: int64(3)}
		array := ArrayFrom([]Object{
			{Kind: ArrayKind, Children: backing[:2]},
			{Kind: ProcedureKind, Children: backing[1:3]},
		})

		left, err := array.Get(0)
		if err != nil {
			t.Fatal(err)
		}
		right, err := array.Get(1)
		if err != nil {
			t.Fatal(err)
		}
		left.Children = append(left.Children, Object{Kind: BooleanKind, Value: true})
		if len(left.Children) != 3 || left.Children[2].Kind != BooleanKind {
			t.Fatalf("appended local left view = %#v", left.Children)
		}
		if got := right.Children[1]; got.Kind != BooleanKind || got.Value != true {
			t.Fatalf("append within shared capacity was not visible in overlapping sibling: %#v", got)
		}
		storedLeft, err := array.Get(0)
		if err != nil {
			t.Fatal(err)
		}
		if len(storedLeft.Children) != 2 {
			t.Fatalf("append changed stored slice header length = %d, want 2", len(storedLeft.Children))
		}
	})

	t.Run("append reallocates and detaches", func(t *testing.T) {
		backing := []Object{
			{Kind: IntegerKind, Value: int64(10)},
			{Kind: IntegerKind, Value: int64(20)},
		}
		leftView := backing[:1:1]
		rightView := backing[:2:2]
		array := ArrayFrom([]Object{
			{Kind: ArrayKind, Children: leftView},
			{Kind: ProcedureKind, Children: rightView},
		})

		left, err := array.Get(0)
		if err != nil {
			t.Fatal(err)
		}
		right, err := array.Get(1)
		if err != nil {
			t.Fatal(err)
		}
		left.Children = append(left.Children, Object{Kind: BooleanKind, Value: true})
		if len(left.Children) != 2 || left.Children[1].Kind != BooleanKind {
			t.Fatalf("reallocated local left view = %#v", left.Children)
		}
		if got := right.Children[0]; got.Kind != IntegerKind || got.Value != int64(10) {
			t.Fatalf("reallocated append changed shared sibling backing storage: %#v", got)
		}
		if len(right.Children) != 2 || right.Children[1].Value != int64(20) {
			t.Fatalf("sibling view changed after reallocated append: %#v", right.Children)
		}
		storedLeft, err := array.Get(0)
		if err != nil {
			t.Fatal(err)
		}
		if len(storedLeft.Children) != 1 {
			t.Fatalf("reallocated append changed stored slice header length = %d, want 1", len(storedLeft.Children))
		}
	})
}

func TestArrayFromChildrenEmptyAndRepeatedAppendGrowth(t *testing.T) {
	t.Run("zero capacity empty view reallocates immediately", func(t *testing.T) {
		backing := []Object{{Kind: IntegerKind, Value: int64(7)}}
		empty := backing[:0:0]
		array := ArrayFrom([]Object{
			{Kind: ArrayKind, Children: empty},
			{Kind: ProcedureKind, Children: backing},
		})

		left, err := array.Get(0)
		if err != nil {
			t.Fatal(err)
		}
		right, err := array.Get(1)
		if err != nil {
			t.Fatal(err)
		}
		left.Children = append(left.Children, Object{Kind: BooleanKind, Value: true})
		if len(left.Children) != 1 || left.Children[0].Kind != BooleanKind {
			t.Fatalf("append to zero-capacity view = %#v", left.Children)
		}
		if got := right.Children[0]; got.Kind != IntegerKind || got.Value != int64(7) {
			t.Fatalf("zero-capacity append modified sibling storage: %#v", got)
		}
		if len(empty) != 0 || cap(empty) != 0 {
			t.Fatalf("original empty view changed: len=%d cap=%d", len(empty), cap(empty))
		}
	})

	t.Run("repeated append crosses capacity once", func(t *testing.T) {
		backing := make([]Object, 2, 3)
		backing[0] = Object{Kind: IntegerKind, Value: int64(10)}
		backing[1] = Object{Kind: IntegerKind, Value: int64(20)}
		leftView := backing[:2]
		siblingView := backing[1:2]
		array := ArrayFrom([]Object{
			{Kind: ArrayKind, Children: leftView},
			{Kind: ProcedureKind, Children: siblingView},
		})

		left, err := array.Get(0)
		if err != nil {
			t.Fatal(err)
		}
		sibling, err := array.Get(1)
		if err != nil {
			t.Fatal(err)
		}
		// First append consumes the sole spare slot in the shared backing array.
		left.Children = append(left.Children, Object{Kind: BooleanKind, Value: true})
		if got := sibling.Children[:1][0]; got.Kind != IntegerKind || got.Value != int64(20) {
			t.Fatalf("first append unexpectedly changed sibling's visible element: %#v", got)
		}
		if got := sibling.Children[:1:1]; len(got) != 1 {
			t.Fatalf("sibling view length = %d, want 1", len(got))
		}
		// The second append exceeds capacity and detaches the local left view.
		left.Children = append(left.Children, Object{Kind: IntegerKind, Value: int64(40)})
		if len(left.Children) != 4 || left.Children[2].Kind != BooleanKind || left.Children[3].Value != int64(40) {
			t.Fatalf("left view after capacity growth = %#v", left.Children)
		}
		if got := sibling.Children[0]; got.Kind != IntegerKind || got.Value != int64(20) {
			t.Fatalf("repeated append altered sibling's original view: %#v", got)
		}
		if len(leftView) != 2 || len(siblingView) != 1 {
			t.Fatalf("stored view lengths changed: left=%d sibling=%d", len(leftView), len(siblingView))
		}
	})
}

func TestArrayFromSiblingChildrenViewsAppendIndependently(t *testing.T) {
	backing := make([]Object, 3, 6)
	backing[0] = Object{Kind: IntegerKind, Value: int64(10)}
	backing[1] = Object{Kind: IntegerKind, Value: int64(20)}
	backing[2] = Object{Kind: IntegerKind, Value: int64(30)}
	leftView := backing[:1:3]
	rightView := backing[1:2:3]
	array := ArrayFrom([]Object{
		{Kind: ArrayKind, Children: leftView},
		{Kind: ProcedureKind, Children: rightView},
	})

	left, err := array.Get(0)
	if err != nil {
		t.Fatal(err)
	}
	right, err := array.Get(1)
	if err != nil {
		t.Fatal(err)
	}

	// Both views initially share the same backing array. Each append below
	// first consumes the spare slot visible to the sibling.
	left.Children = append(left.Children, Object{Kind: BooleanKind, Value: true})
	if got := right.Children[:1][0]; got.Kind != BooleanKind || got.Value != true {
		t.Fatalf("right view did not observe left append: %#v", got)
	}
	right.Children = append(right.Children, Object{Kind: StringKind, Value: "right"})
	if got := left.Children[:3][2]; got.Kind != StringKind || got.Value != "right" {
		t.Fatalf("left view did not observe right append: %#v", got)
	}

	// Force each local view to grow beyond its own capacity. The two
	// reallocated views now own independent backing arrays.
	left.Children = append(left.Children,
		Object{Kind: IntegerKind, Value: int64(40)},
		Object{Kind: IntegerKind, Value: int64(41)},
	)
	right.Children = append(right.Children, Object{Kind: IntegerKind, Value: int64(50)})
	if len(left.Children) != 4 || len(right.Children) != 3 {
		t.Fatalf("grown view lengths = %d/%d, want 4/3", len(left.Children), len(right.Children))
	}

	// Mutations through the original backing array remain visible to the
	// original sibling view, but must not leak into either detached copy.
	backing[1] = Object{Kind: IntegerKind, Value: int64(21)}
	if got := rightView[0]; got.Value != int64(21) {
		t.Fatalf("original right view lost backing-array alias: %#v", got)
	}
	if got := left.Children[1]; got.Kind != BooleanKind || got.Value != true {
		t.Fatalf("left detached copy changed after original backing mutation: %#v", got)
	}
	if got := right.Children[0]; got.Kind != BooleanKind || got.Value != true {
		t.Fatalf("right detached copy changed after original backing mutation: %#v", got)
	}

	// The detached arrays are independent from each other as well.
	left.Children[0] = Object{Kind: IntegerKind, Value: int64(111)}
	right.Children[0] = Object{Kind: IntegerKind, Value: int64(222)}
	if got := left.Children[0]; got.Value != int64(111) {
		t.Fatalf("left detached view mutation lost: %#v", got)
	}
	if got := right.Children[0]; got.Value != int64(222) {
		t.Fatalf("right detached view mutation lost: %#v", got)
	}
	if len(leftView) != 1 || len(rightView) != 1 {
		t.Fatalf("original stored view lengths changed: %d/%d", len(leftView), len(rightView))
	}
	storedLeft, err := array.Get(0)
	if err != nil {
		t.Fatal(err)
	}
	storedRight, err := array.Get(1)
	if err != nil {
		t.Fatal(err)
	}
	if len(storedLeft.Children) != 1 || len(storedRight.Children) != 1 {
		t.Fatalf("Array stored view headers changed: %d/%d", len(storedLeft.Children), len(storedRight.Children))
	}
}

func TestArrayFromNestedChildrenViewsAppendAndGrowth(t *testing.T) {
	innerBacking := make([]Object, 1, 3)
	innerBacking[0] = Object{Kind: IntegerKind, Value: int64(10)}
	outerBacking := make([]Object, 1, 3)
	outerBacking[0] = Object{Kind: ArrayKind, Children: innerBacking[:1]}
	array := ArrayFrom([]Object{
		{Kind: ArrayKind, Children: outerBacking[:1]},
	})

	root, err := array.Get(0)
	if err != nil {
		t.Fatal(err)
	}
	child := root.Children[0]

	// Grow the nested child view within its spare capacity. The original
	// nested backing array receives the appended slot.
	child.Children = append(child.Children, Object{Kind: BooleanKind, Value: true})
	if got := innerBacking[:2][1]; got.Kind != BooleanKind || got.Value != true {
		t.Fatalf("nested append did not use its original spare capacity: %#v", got)
	}

	// Grow the ancestor's Children view independently. This must not alter
	// the nested child's own backing array or slice header.
	root.Children = append(root.Children, Object{Kind: ProcedureKind})
	if len(root.Children) != 2 || root.Children[1].Kind != ProcedureKind {
		t.Fatalf("ancestor Children after append = %#v", root.Children)
	}
	if got := child.Children[1]; got.Kind != BooleanKind || got.Value != true {
		t.Fatalf("ancestor append changed nested child storage: %#v", got)
	}

	// Force the nested child view to reallocate, then force the ancestor
	// view to reallocate. Each local header grows independently.
	child.Children = append(child.Children,
		Object{Kind: IntegerKind, Value: int64(11)},
		Object{Kind: IntegerKind, Value: int64(12)},
	)
	root.Children = append(root.Children,
		Object{Kind: StringKind, Value: "outer-2"},
		Object{Kind: StringKind, Value: "outer-3"},
	)
	if len(child.Children) != 4 || child.Children[2].Value != int64(11) || child.Children[3].Value != int64(12) {
		t.Fatalf("nested child after reallocation = %#v", child.Children)
	}
	if len(root.Children) != 4 || root.Children[2].Value != "outer-2" || root.Children[3].Value != "outer-3" {
		t.Fatalf("ancestor after reallocation = %#v", root.Children)
	}

	// Reallocation at either level must not mutate the other level's
	// original backing array or the Array's stored root slice header.
	if len(outerBacking) != 1 || outerBacking[0].Kind != ArrayKind {
		t.Fatalf("original ancestor backing changed unexpectedly: %#v", outerBacking)
	}
	if len(innerBacking) != 1 || innerBacking[0].Value != int64(10) {
		t.Fatalf("original nested backing changed unexpectedly: %#v", innerBacking)
	}
	storedRoot, err := array.Get(0)
	if err != nil {
		t.Fatal(err)
	}
	if len(storedRoot.Children) != 1 {
		t.Fatalf("Array stored ancestor slice header length = %d, want 1", len(storedRoot.Children))
	}
	storedChild := storedRoot.Children[0]
	if len(storedChild.Children) != 1 {
		t.Fatalf("Array stored nested slice header length = %d, want 1", len(storedChild.Children))
	}
}

func TestArrayFromNestedViewsRetainAliasesAcrossAlternatingGrowth(t *testing.T) {
	// Two nested Objects hold overlapping views into one child backing array.
	childBacking := make([]Object, 3, 5)
	childBacking[0] = Object{Kind: IntegerKind, Value: int64(10)}
	childBacking[1] = Object{Kind: IntegerKind, Value: int64(20)}
	childBacking[2] = Object{Kind: IntegerKind, Value: int64(30)}
	leftChildren := childBacking[:1:3]
	rightChildren := childBacking[1:2:3]

	// The parent has no spare capacity, so appending to the local copy
	// necessarily detaches its Children slice header from the stored one.
	parentBacking := make([]Object, 1, 1)
	parentBacking[0] = Object{Kind: ArrayKind, Children: leftChildren}
	array := ArrayFrom([]Object{{Kind: ArrayKind, Children: parentBacking}})
	root, err := array.Get(0)
	if err != nil {
		t.Fatal(err)
	}

	root.Children = append(root.Children, Object{Kind: ProcedureKind})
	if len(root.Children) != 2 || len(parentBacking) != 1 {
		t.Fatalf("parent lengths after growth = local:%d stored:%d, want 2/1", len(root.Children), len(parentBacking))
	}

	// A second nested view is kept independently, while both views still
	// address the same child backing storage.
	right := Object{Kind: ProcedureKind, Children: rightChildren}
	left := root.Children[0]
	left.Children = append(left.Children, Object{Kind: BooleanKind, Value: true})
	if got := right.Children[:1][0]; got.Kind != BooleanKind || got.Value != true {
		t.Fatalf("sibling nested view did not observe append: %#v", got)
	}

	// Force only the left nested view to reallocate. The right view remains
	// attached to the original child backing array.
	left.Children = append(left.Children,
		Object{Kind: IntegerKind, Value: int64(40)},
		Object{Kind: IntegerKind, Value: int64(41)},
	)
	if len(left.Children) != 4 {
		t.Fatalf("left nested view length = %d, want 4", len(left.Children))
	}
	childBacking[1] = Object{Kind: IntegerKind, Value: int64(21)}
	if got := right.Children[0]; got.Value != int64(21) {
		t.Fatalf("right sibling lost original backing alias: %#v", got)
	}
	if got := left.Children[1]; got.Kind != BooleanKind || got.Value != true {
		t.Fatalf("left detached view changed with original backing: %#v", got)
	}

	// Mutate through the child Object still stored in the detached parent.
	// Its Children header was copied by value and remains attached to the
	// original backing storage, not to the local grown left.Children.
	storedParent, err := array.Get(0)
	if err != nil {
		t.Fatal(err)
	}
	storedChild := storedParent.Children[0]
	if len(storedChild.Children) != 1 {
		t.Fatalf("stored nested Children header length = %d, want 1", len(storedChild.Children))
	}
	storedChild.Children[0] = Object{Kind: IntegerKind, Value: int64(99)}
	if got := childBacking[0]; got.Value != int64(99) {
		t.Fatalf("stored child mutation did not reach original backing: %#v", got)
	}
	if got := left.Children[0]; got.Value != int64(10) {
		t.Fatalf("detached local child view changed after reallocation: %#v", got)
	}

	// Replacing the parent's local first element must not rewrite the
	// Array's stored parent element, although their nested slice payload
	// shared storage until the local child view reallocated.
	root.Children[0] = Object{Kind: StringKind, Value: "replacement"}
	storedParent, err = array.Get(0)
	if err != nil {
		t.Fatal(err)
	}
	if got := storedParent.Children[0]; got.Kind != ArrayKind {
		t.Fatalf("Array stored child replaced through local parent copy: %#v", got)
	}
	if got := root.Children[0]; got.Value != "replacement" {
		t.Fatalf("local parent replacement missing: %#v", got)
	}
}

func TestArrayFromRepeatedShallowCopiesPreserveNestedAliases(t *testing.T) {
	sharedChildren := make([]Object, 2, 4)
	sharedChildren[0] = Object{Kind: IntegerKind, Value: int64(10)}
	sharedChildren[1] = Object{Kind: IntegerKind, Value: int64(20)}

	original := []Object{
		{Kind: ArrayKind, Children: sharedChildren[:1]},
		{Kind: ProcedureKind, Children: sharedChildren[:1]},
	}
	firstCopy := ArrayFrom(original)
	secondCopy := ArrayFrom(original)

	// Replacing outer slots in either copy must remain local because
	// ArrayFrom copies the outer Object slots.
	if err := firstCopy.Put(0, Object{Kind: StringKind, Value: "first"}); err != nil {
		t.Fatalf("replace first copy slot: %v", err)
	}
	if err := secondCopy.Put(1, Object{Kind: StringKind, Value: "second"}); err != nil {
		t.Fatalf("replace second copy slot: %v", err)
	}
	if got := original[0].Kind; got != ArrayKind {
		t.Fatalf("original first slot kind = %v, want ArrayKind", got)
	}
	if got, _ := secondCopy.Get(0); got.Kind != ArrayKind {
		t.Fatalf("second copy first slot changed with first copy: %#v", got)
	}
	if got, _ := firstCopy.Get(1); got.Kind != ProcedureKind {
		t.Fatalf("first copy second slot changed with second copy: %#v", got)
	}

	// Recover the nested payloads from the independent copies. Their
	// Children slices still refer to the original shared backing array.
	firstNested, err := secondCopy.Get(0)
	if err != nil {
		t.Fatal(err)
	}
	secondNested, err := firstCopy.Get(1)
	if err != nil {
		t.Fatal(err)
	}
	firstNested.Children[0] = Object{Kind: IntegerKind, Value: int64(11)}
	if got := secondNested.Children[0]; got.Value != int64(11) {
		t.Fatalf("second nested view did not observe first nested write: %#v", got)
	}

	// Append through one nested slice within its spare capacity. The other
	// overlapping view must observe the written backing-array slot.
	firstNested.Children = append(firstNested.Children, Object{Kind: BooleanKind, Value: true})
	if got := secondNested.Children[:2][1]; got.Kind != BooleanKind || got.Value != true {
		t.Fatalf("overlapping nested view missed append: %#v", got)
	}

	// Force only the first nested view to reallocate. The second remains
	// attached to the original backing array and can still mutate it.
	firstNested.Children = append(firstNested.Children,
		Object{Kind: IntegerKind, Value: int64(30)},
		Object{Kind: IntegerKind, Value: int64(31)},
		Object{Kind: IntegerKind, Value: int64(32)},
	)
	sharedChildren[0] = Object{Kind: IntegerKind, Value: int64(12)}
	if got := secondNested.Children[0]; got.Value != int64(12) {
		t.Fatalf("second nested view lost original backing alias: %#v", got)
	}
	if got := firstNested.Children[0]; got.Value != int64(11) {
		t.Fatalf("detached first nested view unexpectedly changed: %#v", got)
	}

	// A fresh ArrayFrom from the original values creates another independent
	// outer-slot copy but retains the nested payload's current backing alias.
	thirdCopy := ArrayFrom(original)
	thirdNested, err := thirdCopy.Get(0)
	if err != nil {
		t.Fatal(err)
	}
	if got := thirdNested.Children[0]; got.Value != int64(12) {
		t.Fatalf("third copy nested payload = %#v, want shared value 12", got)
	}
	thirdNested.Children[0] = Object{Kind: IntegerKind, Value: int64(13)}
	if got := secondNested.Children[0]; got.Value != int64(13) {
		t.Fatalf("third copy nested write did not reach shared payload: %#v", got)
	}

	// Slice headers stored in the original and copies remain unchanged:
	// local append only changes the local Object's header.
	if len(original[0].Children) != 1 || len(original[1].Children) != 1 {
		t.Fatalf("original nested header lengths = %d/%d, want 1/1", len(original[0].Children), len(original[1].Children))
	}
	storedFirst, _ := secondCopy.Get(0)
	storedSecond, _ := firstCopy.Get(1)
	if len(storedFirst.Children) != 1 || len(storedSecond.Children) != 1 {
		t.Fatalf("stored nested header lengths = %d/%d, want 1/1", len(storedFirst.Children), len(storedSecond.Children))
	}
}

func TestArrayFromSharedNestedCompositeObjectsAcrossCopies(t *testing.T) {
	leafBacking := make([]Object, 2, 4)
	leafBacking[0] = Object{Kind: IntegerKind, Value: int64(10)}
	leafBacking[1] = Object{Kind: IntegerKind, Value: int64(20)}
	sharedComposite := Object{Kind: ArrayKind, Children: leafBacking[:2]}

	// Distinct parent containers both refer to the same nested composite
	// value, whose Children payload is itself shared by slice semantics.
	sharedParentChildren := []Object{sharedComposite}
	source := []Object{
		{Kind: ArrayKind, Children: sharedParentChildren},
		{Kind: ProcedureKind, Children: sharedParentChildren},
	}
	firstCopy := ArrayFrom(source)
	secondCopy := ArrayFrom(source)

	// Mutating a leaf through either copied parent reaches the shared leaf
	// backing array, and the other parent sees the same nested payload.
	leftParent, err := firstCopy.Get(0)
	if err != nil {
		t.Fatal(err)
	}
	rightParent, err := secondCopy.Get(1)
	if err != nil {
		t.Fatal(err)
	}
	leftNested := leftParent.Children[0]
	rightNested := rightParent.Children[0]
	leftNested.Children[0] = Object{Kind: IntegerKind, Value: int64(11)}
	if got := rightNested.Children[0]; got.Value != int64(11) {
		t.Fatalf("shared nested composite did not observe leaf mutation: %#v", got)
	}

	// Replacing the nested slot writes into the parent Children backing
	// array, which is also shared by the ArrayFrom shallow copies.
	leftParent.Children[0] = Object{Kind: StringKind, Value: "replaced-nested"}
	rightParent, err = secondCopy.Get(1)
	if err != nil {
		t.Fatal(err)
	}
	if got := rightParent.Children[0]; got.Kind != StringKind || got.Value != "replaced-nested" {
		t.Fatalf("sibling copy did not observe shared parent-child slot replacement: %#v", got)
	}

	// Restore the shared nested composite through the second parent, then
	// append within the nested payload's spare capacity.
	rightParent.Children[0] = sharedComposite
	rightNested = rightParent.Children[0]
	rightNested.Children = append(rightNested.Children, Object{Kind: BooleanKind, Value: true})
	if got := leafBacking[:3][2]; got.Kind != BooleanKind || got.Value != true {
		t.Fatalf("nested append did not write into shared spare capacity: %#v", got)
	}

	// Force one local nested Children view to reallocate. The shared source
	// and other copy remain attached to the original backing array.
	rightNested.Children = append(rightNested.Children,
		Object{Kind: IntegerKind, Value: int64(30)},
		Object{Kind: IntegerKind, Value: int64(31)},
	)
	leafBacking[0] = Object{Kind: IntegerKind, Value: int64(12)}
	if got := rightNested.Children[0]; got.Value != int64(11) {
		t.Fatalf("detached nested view changed after original backing mutation: %#v", got)
	}
	leftParent, err = firstCopy.Get(0)
	if err != nil {
		t.Fatal(err)
	}
	leftStoredNested := leftParent.Children[0]
	if got := leftStoredNested.Children[0]; got.Value != int64(12) {
		t.Fatalf("other copy lost original nested backing alias: %#v", got)
	}

	// Replacing an Array's own outer slot is isolated to that Array's values,
	// unlike replacement inside the shared Children slice above.
	if err := firstCopy.Put(0, Object{Kind: StringKind, Value: "outer-only"}); err != nil {
		t.Fatal(err)
	}
	if got, _ := secondCopy.Get(0); got.Kind != ArrayKind {
		t.Fatalf("second copy outer slot changed after first copy Put: %#v", got)
	}
	if got, _ := ArrayFrom(source).Get(0); got.Kind != ArrayKind {
		t.Fatalf("source outer slot changed after first copy Put: %#v", got)
	}

	// Local append changed only rightNested's slice header; the nested
	// Object stored in the shared parent Children slot retains its old length.
	storedParent, err := secondCopy.Get(1)
	if err != nil {
		t.Fatal(err)
	}
	storedNested := storedParent.Children[0]
	if len(storedNested.Children) != 2 {
		t.Fatalf("stored nested Children length = %d, want 2", len(storedNested.Children))
	}
	if len(leafBacking) != 2 {
		t.Fatalf("original leaf backing length = %d, want 2", len(leafBacking))
	}
}

func TestStringByteMutationAndAccess(t *testing.T) {
	input := []byte("A中")
	value := NewString(input)
	input[0] = 'Z'
	if value.Len() != len([]byte("A中")) {
		t.Fatalf("byte length = %d", value.Len())
	}
	first, err := value.Get(0)
	if err != nil || first != 'A' {
		t.Fatalf("Get(0) = %q, %v", first, err)
	}
	if err := value.Put(0, 'B'); err != nil {
		t.Fatal(err)
	}
	text, err := value.Text()
	if err != nil || text != "B中" {
		t.Fatalf("Text = %q, %v", text, err)
	}
	snapshot, err := value.Bytes()
	if err != nil {
		t.Fatal(err)
	}
	snapshot[0] = 'X'
	first, _ = value.Get(0)
	if first != 'B' {
		t.Fatal("Bytes snapshot changed string")
	}
	if err := value.SetAccess(ReadOnly); err != nil {
		t.Fatal(err)
	}
	if err := value.Put(0, 'C'); err == nil {
		t.Fatal("write to read-only string succeeded")
	}
	if err := value.SetAccess(ExecuteOnly); err != nil {
		t.Fatalf("restrict read-only string to execute-only: %v", err)
	}
	if _, err := value.Get(0); err == nil {
		t.Fatal("read from execute-only string succeeded")
	}
	writeOnlyString := NewString([]byte("x"))
	if err := writeOnlyString.SetAccess(ExecuteOnly); err != nil {
		t.Fatal(err)
	}
	if _, err := writeOnlyString.Get(0); err == nil {
		t.Fatal("read from execute-only string succeeded")
	}
	if _, err := writeOnlyString.Bytes(); err == nil {
		t.Fatal("Bytes on execute-only string succeeded")
	}
	if err := writeOnlyString.Put(0, 'y'); err == nil {
		t.Fatal("write to execute-only string succeeded")
	}
	if err := value.SetAccess(Access(255)); err == nil {
		t.Fatal("invalid access mode accepted")
	}
}

func TestStringEmptyAndNilReceiver(t *testing.T) {
	value := NewString(nil)
	if value.Len() != 0 {
		t.Fatalf("empty string Len = %d", value.Len())
	}
	text, err := value.Text()
	if err != nil || text != "" {
		t.Fatalf("empty Text = %q, %v", text, err)
	}
	if _, err := value.Get(0); err == nil {
		t.Fatal("empty string Get succeeded")
	}
	var nilString *String
	if nilString.Len() != 0 || nilString.Access() != NoAccess {
		t.Fatalf("nil string Len/Access = %d/%v, want 0/NoAccess", nilString.Len(), nilString.Access())
	}
	if _, err := nilString.Get(0); err == nil {
		t.Fatal("nil string Get succeeded")
	}
	if err := nilString.Put(0, 0); err == nil {
		t.Fatal("nil string Put succeeded")
	}
	if _, err := nilString.Bytes(); err == nil {
		t.Fatal("nil string Bytes succeeded")
	}
	if err := nilString.SetAccess(ReadOnly); err == nil {
		t.Fatal("nil string SetAccess succeeded")
	}
}

func TestArrayExecutableValuesAccessAndSnapshot(t *testing.T) {
	for _, access := range []Access{ReadWrite, ReadOnly, ExecuteOnly} {
		array := ArrayFrom([]Object{
			{Kind: IntegerKind, Value: int64(11)},
			{Kind: StringKind, Value: "payload"},
		})
		if err := array.SetAccess(access); err != nil {
			t.Fatalf("SetAccess(%v): %v", access, err)
		}

		snapshot, err := array.ExecutableValues()
		if err != nil {
			t.Fatalf("ExecutableValues with access %v: %v", access, err)
		}
		if !reflect.DeepEqual(snapshot, []Object{{Kind: IntegerKind, Value: int64(11)}, {Kind: StringKind, Value: "payload"}}) {
			t.Fatalf("ExecutableValues with access %v = %#v", access, snapshot)
		}
		snapshot[0] = Object{Kind: IntegerKind, Value: int64(99)}
		again, err := array.ExecutableValues()
		if err != nil {
			t.Fatalf("ExecutableValues second snapshot with access %v: %v", access, err)
		}
		if again[0].Value != int64(11) {
			t.Fatalf("mutating executable snapshot changed source with access %v: %#v", access, again[0])
		}
	}

	for _, access := range []Access{NoAccess} {
		array := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}})
		if err := array.SetAccess(access); err != nil {
			t.Fatalf("SetAccess(%v): %v", access, err)
		}
		if _, err := array.ExecutableValues(); err == nil {
			t.Errorf("ExecutableValues unexpectedly succeeded with access %v", access)
		}
	}

	var nilArray *Array
	if _, err := nilArray.ExecutableValues(); err == nil {
		t.Fatal("nil Array ExecutableValues succeeded")
	}
}

func TestStringExecutableBytesAccessAndSnapshot(t *testing.T) {
	for _, access := range []Access{ReadWrite, ExecuteOnly} {
		value := NewString([]byte("payload"))
		if err := value.SetAccess(access); err != nil {
			t.Fatalf("SetAccess(%v): %v", access, err)
		}

		snapshot, err := value.ExecutableBytes()
		if err != nil {
			t.Fatalf("ExecutableBytes with access %v: %v", access, err)
		}
		if string(snapshot) != "payload" {
			t.Fatalf("ExecutableBytes with access %v = %q", access, snapshot)
		}
		snapshot[0] = 'X'
		again, err := value.ExecutableBytes()
		if err != nil {
			t.Fatalf("ExecutableBytes second snapshot with access %v: %v", access, err)
		}
		if string(again) != "payload" {
			t.Fatalf("mutating executable snapshot changed source with access %v: %q", access, again)
		}
	}

	for _, access := range []Access{NoAccess} {
		value := NewString([]byte("payload"))
		if err := value.SetAccess(access); err != nil {
			t.Fatalf("SetAccess(%v): %v", access, err)
		}
		if _, err := value.ExecutableBytes(); err == nil {
			t.Errorf("ExecutableBytes unexpectedly succeeded with access %v", access)
		}
	}

	var nilString *String
	if _, err := nilString.ExecutableBytes(); err == nil {
		t.Fatal("nil String ExecutableBytes succeeded")
	}
}

func TestCompositeAccessCannotBeReenabled(t *testing.T) {
	tests := []struct {
		name        string
		access      Access
		wantRead    bool
		wantWrite   bool
		wantExecute bool
	}{
		{name: "read-write", access: ReadWrite, wantRead: true, wantWrite: true, wantExecute: true},
		{name: "read-only", access: ReadOnly, wantRead: true, wantExecute: true},
		{name: "execute-only", access: ExecuteOnly, wantExecute: true},
		{name: "no-access", access: NoAccess},
	}

	for _, test := range tests {
		t.Run(test.name+"/array", func(t *testing.T) {
			value := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(7)}})
			if err := value.SetAccess(test.access); err != nil {
				t.Fatal(err)
			}
			_, readErr := value.Get(0)
			writeErr := value.Put(0, Object{Kind: IntegerKind, Value: int64(8)})
			_, executeErr := value.ExecutableValues()
			if (readErr == nil) != test.wantRead || (writeErr == nil) != test.wantWrite || (executeErr == nil) != test.wantExecute {
				t.Fatalf("Array access %v: read=%v write=%v execute=%v; want %t/%t/%t",
					test.access, readErr, writeErr, executeErr, test.wantRead, test.wantWrite, test.wantExecute)
			}
			if value.CanExecute() != test.wantExecute {
				t.Fatalf("Array CanExecute = %t, want %t", value.CanExecute(), test.wantExecute)
			}
			if test.access != ReadWrite {
				if err := value.SetAccess(ReadWrite); err == nil {
					t.Fatal("Array access escalation succeeded")
				}
				if value.Access() != test.access {
					t.Fatalf("failed access escalation changed mode to %v", value.Access())
				}
			}
		})

		t.Run(test.name+"/string", func(t *testing.T) {
			value := NewString([]byte("x"))
			if err := value.SetAccess(test.access); err != nil {
				t.Fatal(err)
			}
			_, readErr := value.Get(0)
			writeErr := value.Put(0, 'y')
			_, executeErr := value.ExecutableBytes()
			if (readErr == nil) != test.wantRead || (writeErr == nil) != test.wantWrite || (executeErr == nil) != test.wantExecute {
				t.Fatalf("String access %v: read=%v write=%v execute=%v; want %t/%t/%t",
					test.access, readErr, writeErr, executeErr, test.wantRead, test.wantWrite, test.wantExecute)
			}
			if value.CanExecute() != test.wantExecute {
				t.Fatalf("String CanExecute = %t, want %t", value.CanExecute(), test.wantExecute)
			}
			if test.access != ReadWrite {
				if err := value.SetAccess(ReadWrite); err == nil {
					t.Fatal("String access escalation succeeded")
				}
				if value.Access() != test.access {
					t.Fatalf("failed access escalation changed mode to %v", value.Access())
				}
			}
		})
	}
}

func TestStringSliceSharesStorageAndPreservesAccess(t *testing.T) {
	value := NewString([]byte("abcd"))
	part, err := value.Slice(1, 3)
	if err != nil {
		t.Fatal(err)
	}
	if err := part.Put(0, 'X'); err != nil {
		t.Fatal(err)
	}
	text, err := value.Text()
	if err != nil || text != "aXcd" {
		t.Fatalf("parent string after interval write = %q, %v", text, err)
	}

	readOnly := NewString([]byte("xy"))
	if err := readOnly.SetAccess(ReadOnly); err != nil {
		t.Fatal(err)
	}
	view, err := readOnly.Slice(0, 1)
	if err != nil {
		t.Fatal(err)
	}
	if view.Access() != ReadOnly {
		t.Fatalf("slice access = %v, want ReadOnly", view.Access())
	}
	if err := view.Put(0, 'z'); err == nil {
		t.Fatal("write through read-only interval succeeded")
	}
	if _, err := value.Slice(-1, 1); err == nil {
		t.Fatal("invalid string interval succeeded")
	}
}

func TestCompositeSliceEmptyBoundariesAndAccess(t *testing.T) {
	array := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}, {Kind: IntegerKind, Value: int64(2)}})
	for _, boundary := range []int{0, 1, array.Len()} {
		part, err := array.Slice(boundary, boundary)
		if err != nil {
			t.Fatalf("Array.Slice(%d,%d): %v", boundary, boundary, err)
		}
		if part.Len() != 0 {
			t.Errorf("empty array slice Len = %d at boundary %d, want 0", part.Len(), boundary)
		}
		values, err := part.Values()
		if err != nil || len(values) != 0 {
			t.Errorf("empty array slice Values = %#v, %v", values, err)
		}
	}

	readOnlyArray := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}})
	if err := readOnlyArray.SetAccess(ReadOnly); err != nil {
		t.Fatal(err)
	}
	arrayView, err := readOnlyArray.Slice(0, 1)
	if err != nil {
		t.Fatalf("ReadOnly Array.Slice: %v", err)
	}
	if arrayView.Access() != ReadOnly {
		t.Fatalf("ReadOnly array slice access = %v", arrayView.Access())
	}
	if _, err := arrayView.ExecutableValues(); err != nil {
		t.Fatalf("ReadOnly array slice lost execute permission: %v", err)
	}
	if err := arrayView.Put(0, Object{Kind: IntegerKind, Value: int64(9)}); err == nil {
		t.Error("write through ReadOnly array slice succeeded")
	}

	for _, access := range []Access{ExecuteOnly, NoAccess} {
		value := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}})
		if err := value.SetAccess(access); err != nil {
			t.Fatal(err)
		}
		if _, err := value.Slice(0, 0); err == nil {
			t.Errorf("Array.Slice unexpectedly succeeded with access %v", access)
		}
	}
	if _, err := array.Slice(0, array.Len()+1); err == nil {
		t.Error("Array.Slice accepted end beyond length")
	}
	if _, err := array.Slice(2, 1); err == nil {
		t.Error("Array.Slice accepted reversed interval")
	}
	for _, bounds := range [][2]int{{-1, 0}, {0, -1}, {-1, -1}} {
		before, snapshotErr := array.Values()
		if snapshotErr != nil {
			t.Fatal(snapshotErr)
		}
		if _, err := array.Slice(bounds[0], bounds[1]); err == nil {
			t.Errorf("Array.Slice%v accepted negative boundary", bounds)
		}
		after, snapshotErr := array.Values()
		if snapshotErr != nil || !reflect.DeepEqual(after, before) || array.Len() != len(before) {
			t.Errorf("rejected Array.Slice%v changed source: values=%#v err=%v", bounds, after, snapshotErr)
		}
	}

	value := NewString([]byte("ab"))
	for _, boundary := range []int{0, 1, value.Len()} {
		part, err := value.Slice(boundary, boundary)
		if err != nil {
			t.Fatalf("String.Slice(%d,%d): %v", boundary, boundary, err)
		}
		if part.Len() != 0 {
			t.Errorf("empty string slice Len = %d at boundary %d, want 0", part.Len(), boundary)
		}
		bytes, err := part.Bytes()
		if err != nil || len(bytes) != 0 {
			t.Errorf("empty string slice Bytes = %q, %v", bytes, err)
		}
	}

	readOnlyString := NewString([]byte("x"))
	if err := readOnlyString.SetAccess(ReadOnly); err != nil {
		t.Fatal(err)
	}
	stringView, err := readOnlyString.Slice(0, 1)
	if err != nil {
		t.Fatalf("ReadOnly String.Slice: %v", err)
	}
	if stringView.Access() != ReadOnly {
		t.Fatalf("ReadOnly string slice access = %v", stringView.Access())
	}
	if _, err := stringView.ExecutableBytes(); err != nil {
		t.Fatalf("ReadOnly string slice lost execute permission: %v", err)
	}
	if err := stringView.Put(0, 'y'); err == nil {
		t.Error("write through ReadOnly string slice succeeded")
	}

	for _, access := range []Access{ExecuteOnly, NoAccess} {
		source := NewString([]byte("x"))
		if err := source.SetAccess(access); err != nil {
			t.Fatal(err)
		}
		if _, err := source.Slice(0, 0); err == nil {
			t.Errorf("String.Slice unexpectedly succeeded with access %v", access)
		}
	}
	if _, err := value.Slice(0, value.Len()+1); err == nil {
		t.Error("String.Slice accepted end beyond length")
	}
	if _, err := value.Slice(2, 1); err == nil {
		t.Error("String.Slice accepted reversed interval")
	}
	for _, bounds := range [][2]int{{-1, 0}, {0, -1}, {-1, -1}} {
		before, snapshotErr := value.Bytes()
		if snapshotErr != nil {
			t.Fatal(snapshotErr)
		}
		if _, err := value.Slice(bounds[0], bounds[1]); err == nil {
			t.Errorf("String.Slice%v accepted negative boundary", bounds)
		}
		after, snapshotErr := value.Bytes()
		if snapshotErr != nil || string(after) != string(before) || value.Len() != len(before) {
			t.Errorf("rejected String.Slice%v changed source: bytes=%q err=%v", bounds, after, snapshotErr)
		}
	}
}

func TestDictionaryCopyFromIsAtomicAndPreservesDestinationEntries(t *testing.T) {
	source, err := NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	sharedKey := Object{Kind: LiteralNameKind, Value: "get"}
	sourceOnly := Object{Kind: IntegerKind, Value: int64(2)}
	destinationOnly := Object{Kind: IntegerKind, Value: int64(3)}
	if err := source.Put(sharedKey, Object{Kind: IntegerKind, Value: int64(10)}); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(sourceOnly, Object{Kind: BooleanKind, Value: true}); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(sharedKey, Object{Kind: IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(destinationOnly, Object{Kind: IntegerKind, Value: int64(30)}); err != nil {
		t.Fatal(err)
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatal(err)
	}
	if got, found, err := destination.Get(sharedKey); err != nil || !found || got.Value != int64(10) {
		t.Fatalf("copied shared value = %#v, found=%v, err=%v", got, found, err)
	}
	if got, found, err := destination.Get(sourceOnly); err != nil || !found || got.Value != true {
		t.Fatalf("copied source-only value = %#v, found=%v, err=%v", got, found, err)
	}
	if got, found, err := destination.Get(destinationOnly); err != nil || !found || got.Value != int64(30) {
		t.Fatalf("destination-only value = %#v, found=%v, err=%v", got, found, err)
	}
	if destination.Len() != 3 {
		t.Fatalf("destination length = %d, want 3", destination.Len())
	}
	if err := destination.CopyFrom(destination); err != nil {
		t.Fatalf("writable dictionary self-copy: %v", err)
	}
}

func TestDictionaryCopyFromRejectsCapacityAndAccessBeforeMutation(t *testing.T) {
	keyA := Object{Kind: LiteralNameKind, Value: "a"}
	keyB := Object{Kind: LiteralNameKind, Value: "b"}
	source, _ := NewDictionary(2)
	_ = source.Put(keyA, Object{Kind: IntegerKind, Value: int64(10)})
	_ = source.Put(keyB, Object{Kind: IntegerKind, Value: int64(20)})
	destination, _ := NewDictionary(1)
	_ = destination.Put(keyA, Object{Kind: IntegerKind, Value: int64(1)})
	if err := destination.CopyFrom(source); err == nil {
		t.Fatal("copy succeeded beyond destination capacity")
	}
	if got, found, err := destination.Get(keyA); err != nil || !found || got.Value != int64(1) {
		t.Fatalf("destination changed after capacity failure: %#v, %v, %v", got, found, err)
	}
	if destination.Len() != 1 {
		t.Fatalf("destination length after capacity failure = %d", destination.Len())
	}

	if err := source.SetAccess(ExecuteOnly); err != nil {
		t.Fatal(err)
	}
	if err := destination.CopyFrom(source); err == nil {
		t.Fatal("copy accepted execute-only source")
	}
	if got, found, err := destination.Get(keyA); err != nil || !found || got.Value != int64(1) {
		t.Fatalf("destination changed after source access failure: %#v, %v, %v", got, found, err)
	}
	if err := source.SetAccess(NoAccess); err != nil {
		t.Fatal(err)
	}
	if err := destination.CopyFrom(source); err == nil {
		t.Fatal("copy accepted noaccess source")
	}
	if err := destination.SetAccess(ReadOnly); err != nil {
		t.Fatal(err)
	}
	if err := destination.CopyFrom(destination); err == nil {
		t.Fatal("readonly self-copy unexpectedly succeeded")
	}
}

func TestDictionarySupportedScalarKeyKindsRoundTrip(t *testing.T) {
	keys := []Object{
		{Kind: IntegerKind, Value: int64(17)},
		{Kind: RealKind, Value: 2.5},
		{Kind: BooleanKind, Value: true},
		{Kind: StringKind, Value: "scalar"},
		{Kind: EncodedNameKind, Value: lexer.EncodedSystemName{Index: 75, Literal: true}},
	}
	dictionary, err := NewDictionary(len(keys))
	if err != nil {
		t.Fatal(err)
	}
	for i, key := range keys {
		value := Object{Kind: IntegerKind, Value: int64(i + 100)}
		if err := dictionary.Put(key, value); err != nil {
			t.Fatalf("Put key kind %s: %v", key.Kind, err)
		}
	}
	for i, key := range keys {
		got, found, err := dictionary.Get(key)
		if err != nil || !found || got.Value != int64(i+100) {
			t.Fatalf("Get key kind %s = %#v, found=%v, err=%v", key.Kind, got, found, err)
		}
		if _, found, err := dictionary.Delete(key); err != nil || !found {
			t.Fatalf("Delete key kind %s found=%v, err=%v", key.Kind, found, err)
		}
		if err := dictionary.Put(key, Object{Kind: BooleanKind, Value: true}); err != nil {
			t.Fatalf("reuse capacity for key kind %s: %v", key.Kind, err)
		}
	}
	if dictionary.Len() != len(keys) {
		t.Fatalf("dictionary length after delete/reinsert = %d, want %d", dictionary.Len(), len(keys))
	}
}

func TestDictionaryDeletePreservesOrderAndReusesCapacity(t *testing.T) {
	dictionary, err := NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	keys := []Object{
		{Kind: LiteralNameKind, Value: "first"},
		{Kind: LiteralNameKind, Value: "middle"},
		{Kind: LiteralNameKind, Value: "last"},
	}
	for i, key := range keys {
		if err := dictionary.Put(key, Object{Kind: IntegerKind, Value: int64(i)}); err != nil {
			t.Fatal(err)
		}
	}
	if _, found, err := dictionary.Delete(keys[1]); err != nil || !found {
		t.Fatalf("Delete middle found=%v, err=%v", found, err)
	}
	replacement := Object{Kind: LiteralNameKind, Value: "replacement"}
	if err := dictionary.Put(replacement, Object{Kind: IntegerKind, Value: int64(9)}); err != nil {
		t.Fatalf("insert after delete: %v", err)
	}
	entries := dictionary.Entries()
	if len(entries) != 3 || entries[0].Key.Value != "first" || entries[1].Key.Value != "last" || entries[2].Key.Value != "replacement" {
		t.Fatalf("entry order after delete/reinsert = %#v", entries)
	}
	if _, found, err := dictionary.Delete(Object{Kind: LiteralNameKind, Value: "absent"}); err != nil || found {
		t.Fatalf("Delete absent key found=%v, err=%v", found, err)
	}
}

func TestDictionaryAccessPermissionMatrixAndMonotonicity(t *testing.T) {
	key := Object{Kind: LiteralNameKind, Value: "permission-key"}
	value := Object{Kind: IntegerKind, Value: int64(41)}
	for index, mode := range []Access{ReadWrite, ReadOnly, ExecuteOnly, NoAccess} {
		name := []string{"readwrite", "readonly", "executeonly", "noaccess"}[index]
		t.Run(name, func(t *testing.T) {
			dictionary, err := NewDictionary(2)
			if err != nil {
				t.Fatal(err)
			}
			if err := dictionary.Put(key, value); err != nil {
				t.Fatal(err)
			}
			if err := dictionary.SetAccess(mode); err != nil {
				t.Fatal(err)
			}
			_, found, getErr := dictionary.Get(key)
			readAllowed := mode == ReadWrite || mode == ReadOnly
			if readAllowed && (getErr != nil || !found) {
				t.Fatalf("Get denied: found=%v err=%v", found, getErr)
			}
			if !readAllowed && getErr == nil {
				t.Fatalf("Get allowed in mode %d", mode)
			}
			putErr := dictionary.Put(key, Object{Kind: IntegerKind, Value: int64(42)})
			writeAllowed := mode == ReadWrite
			if writeAllowed && putErr != nil {
				t.Fatalf("Put denied: %v", putErr)
			}
			if !writeAllowed && putErr == nil {
				t.Fatalf("Put allowed in mode %d", mode)
			}
			_, _, deleteErr := dictionary.Delete(key)
			if writeAllowed && deleteErr != nil {
				t.Fatalf("Delete denied: %v", deleteErr)
			}
			if !writeAllowed && deleteErr == nil {
				t.Fatalf("Delete allowed in mode %d", mode)
			}
			if !writeAllowed && dictionary.Len() != 1 {
				t.Fatalf("denied mutation changed length to %d", dictionary.Len())
			}
		})
	}

	for _, transition := range []struct {
		name string
		from Access
		to   Access
		ok   bool
	}{
		{"readwrite-to-readonly", ReadWrite, ReadOnly, true},
		{"readwrite-to-executeonly", ReadWrite, ExecuteOnly, true},
		{"readwrite-to-noaccess", ReadWrite, NoAccess, true},
		{"readonly-to-noaccess", ReadOnly, NoAccess, true},
		{"executeonly-to-noaccess", ExecuteOnly, NoAccess, true},
		{"readonly-to-executeonly", ReadOnly, ExecuteOnly, true},
		{"executeonly-to-readonly", ExecuteOnly, ReadOnly, false},
		{"noaccess-to-readwrite", NoAccess, ReadWrite, false},
	} {
		t.Run(transition.name, func(t *testing.T) {
			dictionary, err := NewDictionary(0)
			if err != nil {
				t.Fatal(err)
			}
			if err := dictionary.SetAccess(transition.from); err != nil {
				t.Fatal(err)
			}
			err = dictionary.SetAccess(transition.to)
			if transition.ok && err != nil {
				t.Fatalf("valid restriction rejected: %v", err)
			}
			if !transition.ok && err == nil {
				t.Fatal("permission escalation accepted")
			}
			want := transition.from
			if transition.ok {
				want = transition.to
			}
			if dictionary.Access() != want {
				t.Fatalf("access = %d, want %d", dictionary.Access(), want)
			}
		})
	}
}

func TestDictionaryLargeLogicalCapacityDoesNotPreallocateEntries(t *testing.T) {
	capacity := int(^uint(0) >> 1)
	dictionary, err := NewDictionary(capacity)
	if err != nil {
		t.Fatal(err)
	}
	if dictionary.Capacity() != capacity || dictionary.Len() != 0 {
		t.Fatalf("large dictionary state: capacity=%d length=%d", dictionary.Capacity(), dictionary.Len())
	}
	key := Object{Kind: LiteralNameKind, Value: "first"}
	if err := dictionary.Put(key, Object{Kind: IntegerKind, Value: int64(1)}); err != nil {
		t.Fatalf("insert into large logical-capacity dictionary: %v", err)
	}
	if dictionary.Len() != 1 {
		t.Fatalf("length after insert = %d, want 1", dictionary.Len())
	}
}

func TestDictionaryRealKeyEqualityRejectsNaNAndNormalizesSignedZero(t *testing.T) {
	dictionary, err := NewDictionary(4)
	if err != nil {
		t.Fatal(err)
	}
	nan := Object{Kind: RealKind, Value: math.NaN()}
	if err := dictionary.Put(nan, Object{Kind: IntegerKind, Value: int64(1)}); err == nil {
		t.Fatal("Put accepted NaN key")
	}
	if _, _, err := dictionary.Get(nan); err == nil {
		t.Fatal("Get accepted NaN key")
	}
	if _, _, err := dictionary.Delete(nan); err == nil {
		t.Fatal("Delete accepted NaN key")
	}

	positiveZero := Object{Kind: RealKind, Value: float64(0)}
	negativeZero := Object{Kind: RealKind, Value: math.Copysign(0, -1)}
	if err := dictionary.Put(positiveZero, Object{Kind: IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}
	if err := dictionary.Put(negativeZero, Object{Kind: IntegerKind, Value: int64(2)}); err != nil {
		t.Fatal(err)
	}
	if dictionary.Len() != 1 {
		t.Fatalf("signed zero produced %d entries, want one", dictionary.Len())
	}
	if got, found, err := dictionary.Get(positiveZero); err != nil || !found || got.Value != int64(2) {
		t.Fatalf("positive-zero lookup = %#v found=%v err=%v", got, found, err)
	}
	if got, found, err := dictionary.Get(negativeZero); err != nil || !found || got.Value != int64(2) {
		t.Fatalf("negative-zero lookup = %#v found=%v err=%v", got, found, err)
	}
}

func TestDictionaryEncodedNameKeysUseValueIdentity(t *testing.T) {
	dictionary, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	keyA := Object{Kind: EncodedNameKind, Value: lexer.EncodedSystemName{Index: 42, Literal: true}}
	keyB := Object{Kind: EncodedNameKind, Value: lexer.EncodedSystemName{Index: 42, Literal: true}}
	if err := dictionary.Put(keyA, Object{Kind: IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}
	if err := dictionary.Put(keyB, Object{Kind: IntegerKind, Value: int64(2)}); err != nil {
		t.Fatal(err)
	}
	if dictionary.Len() != 1 {
		t.Fatalf("equal encoded names produced %d entries", dictionary.Len())
	}
	if got, found, err := dictionary.Get(keyB); err != nil || !found || got.Value != int64(2) {
		t.Fatalf("encoded name lookup = %#v found=%v err=%v", got, found, err)
	}
	if _, found, err := dictionary.Delete(keyB); err != nil || !found {
		t.Fatalf("encoded name delete found=%v err=%v", found, err)
	}
}

func TestDictionaryCopyFromRejectsMalformedNonReflexiveSourceKeyAtomically(t *testing.T) {
	source, _ := NewDictionary(1)
	destination, _ := NewDictionary(1)
	source.entries = append(source.entries, Entry{
		Key:   Object{Kind: RealKind, Value: math.NaN()},
		Value: Object{Kind: IntegerKind, Value: int64(9)},
	})
	originalKey := Object{Kind: LiteralNameKind, Value: "keep"}
	if err := destination.Put(originalKey, Object{Kind: IntegerKind, Value: int64(7)}); err != nil {
		t.Fatal(err)
	}
	if err := destination.CopyFrom(source); err == nil {
		t.Fatal("CopyFrom accepted malformed NaN source key")
	}
	if got, found, err := destination.Get(originalKey); err != nil || !found || got.Value != int64(7) {
		t.Fatalf("destination changed after malformed source: %#v found=%v err=%v", got, found, err)
	}
	if destination.Len() != 1 {
		t.Fatalf("destination length = %d, want 1", destination.Len())
	}
}

func TestDictionaryCopyFromAccessMatrixAndInsertionOrder(t *testing.T) {
	for _, mode := range []Access{ReadOnly, ExecuteOnly, NoAccess} {
		t.Run(fmt.Sprintf("destination-%d", mode), func(t *testing.T) {
			source, _ := NewDictionary(2)
			destination, _ := NewDictionary(3)
			first := Object{Kind: LiteralNameKind, Value: "first"}
			second := Object{Kind: LiteralNameKind, Value: "second"}
			_ = source.Put(first, Object{Kind: IntegerKind, Value: int64(10)})
			_ = source.Put(second, Object{Kind: IntegerKind, Value: int64(20)})
			_ = destination.Put(first, Object{Kind: IntegerKind, Value: int64(1)})
			_ = destination.SetAccess(mode)
			before := destination.Entries()
			if err := destination.CopyFrom(source); err == nil {
				t.Fatal("CopyFrom accepted non-writable destination")
			}
			if !reflect.DeepEqual(destination.Entries(), before) {
				t.Fatal("destination changed after access failure")
			}
		})
	}
	for _, mode := range []Access{ExecuteOnly, NoAccess} {
		t.Run(fmt.Sprintf("source-%d", mode), func(t *testing.T) {
			source, _ := NewDictionary(1)
			destination, _ := NewDictionary(2)
			key := Object{Kind: LiteralNameKind, Value: "source"}
			_ = source.Put(key, Object{Kind: IntegerKind, Value: int64(10)})
			_ = source.SetAccess(mode)
			_ = destination.Put(Object{Kind: LiteralNameKind, Value: "keep"}, Object{Kind: IntegerKind, Value: int64(1)})
			before := destination.Entries()
			if err := destination.CopyFrom(source); err == nil {
				t.Fatal("CopyFrom accepted unreadable source")
			}
			if !reflect.DeepEqual(destination.Entries(), before) {
				t.Fatal("destination changed after source access failure")
			}
		})
	}
	source, _ := NewDictionary(2)
	destination, _ := NewDictionary(3)
	a := Object{Kind: LiteralNameKind, Value: "a"}
	b := Object{Kind: LiteralNameKind, Value: "b"}
	c := Object{Kind: LiteralNameKind, Value: "c"}
	_ = destination.Put(a, Object{Kind: IntegerKind, Value: int64(1)})
	_ = destination.Put(b, Object{Kind: IntegerKind, Value: int64(2)})
	_ = source.Put(b, Object{Kind: IntegerKind, Value: int64(22)})
	_ = source.Put(c, Object{Kind: IntegerKind, Value: int64(3)})
	if err := destination.CopyFrom(source); err != nil {
		t.Fatal(err)
	}
	entries := destination.Entries()
	if len(entries) != 3 || entries[0].Key.Value != "a" || entries[1].Key.Value != "b" || entries[2].Key.Value != "c" {
		t.Fatalf("copy changed insertion order: %#v", entries)
	}
	if entries[1].Value.Value != int64(22) {
		t.Fatalf("replacement value = %#v", entries[1].Value)
	}
	if err := destination.CopyFrom(destination); err != nil {
		t.Fatalf("self copy: %v", err)
	}
	if !reflect.DeepEqual(destination.Entries(), entries) {
		t.Fatal("self copy changed dictionary")
	}
}

func TestDictionaryDeleteReinsertReusesCapacity(t *testing.T) {
	dictionary, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	first := Object{Kind: LiteralNameKind, Value: "first"}
	second := Object{Kind: LiteralNameKind, Value: "second"}
	if err := dictionary.Put(first, Object{Kind: IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}
	if _, found, err := dictionary.Delete(first); err != nil || !found {
		t.Fatalf("delete found=%v err=%v", found, err)
	}
	if err := dictionary.Put(second, Object{Kind: IntegerKind, Value: int64(2)}); err != nil {
		t.Fatalf("reinsert after delete: %v", err)
	}
	if dictionary.Len() != 1 {
		t.Fatalf("length = %d, want 1", dictionary.Len())
	}
}

func TestDictionaryDeleteClearsVacatedBackingSlots(t *testing.T) {
	dictionary, err := NewDictionary(4)
	if err != nil {
		t.Fatal(err)
	}
	keys := []Object{
		{Kind: LiteralNameKind, Value: "first"},
		{Kind: LiteralNameKind, Value: "middle"},
		{Kind: LiteralNameKind, Value: "last"},
	}
	values := []Object{
		{Kind: StringKind, Value: "first-value"},
		{Kind: StringKind, Value: "middle-value"},
		{Kind: StringKind, Value: "last-value"},
	}
	for index := range keys {
		if err := dictionary.Put(keys[index], values[index]); err != nil {
			t.Fatal(err)
		}
	}
	capacity := dictionary.Capacity()
	backing := dictionary.entries

	if _, found, err := dictionary.Delete(keys[1]); err != nil || !found {
		t.Fatalf("Delete middle: found=%v err=%v", found, err)
	}
	if dictionary.Capacity() != capacity {
		t.Fatalf("capacity after middle delete = %d, want %d", dictionary.Capacity(), capacity)
	}
	if dictionary.Len() != 2 {
		t.Fatalf("length after middle delete = %d, want 2", dictionary.Len())
	}
	if !reflect.DeepEqual(backing[2], Entry{}) {
		t.Fatalf("vacated tail slot after middle delete = %#v, want zero Entry", backing[2])
	}
	if got := dictionary.Entries(); len(got) != 2 ||
		got[0].Key.Value != "first" || got[0].Value.Value != "first-value" ||
		got[1].Key.Value != "last" || got[1].Value.Value != "last-value" {
		t.Fatalf("entries after middle delete = %#v", got)
	}

	if _, found, err := dictionary.Delete(keys[2]); err != nil || !found {
		t.Fatalf("Delete tail: found=%v err=%v", found, err)
	}
	if dictionary.Capacity() != capacity {
		t.Fatalf("capacity after tail delete = %d, want %d", dictionary.Capacity(), capacity)
	}
	if dictionary.Len() != 1 {
		t.Fatalf("length after tail delete = %d, want 1", dictionary.Len())
	}
	if !reflect.DeepEqual(backing[1], Entry{}) {
		t.Fatalf("vacated tail slot after tail delete = %#v, want zero Entry", backing[1])
	}
	if got := dictionary.Entries(); len(got) != 1 ||
		got[0].Key.Value != "first" || got[0].Value.Value != "first-value" {
		t.Fatalf("entries after tail delete = %#v", got)
	}
}

func TestDictionaryCopyFromLateMalformedKeyIsAtomic(t *testing.T) {
	source, err := NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := NewDictionary(4)
	if err != nil {
		t.Fatal(err)
	}
	sharedKey := Object{Kind: LiteralNameKind, Value: "shared"}
	sourceOnlyKey := Object{Kind: LiteralNameKind, Value: "source-only"}
	destinationOnlyKey := Object{Kind: LiteralNameKind, Value: "destination-only"}
	if err := source.Put(sharedKey, Object{Kind: IntegerKind, Value: int64(100)}); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(sourceOnlyKey, Object{Kind: IntegerKind, Value: int64(200)}); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(sharedKey, Object{Kind: IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(destinationOnlyKey, Object{Kind: IntegerKind, Value: int64(3)}); err != nil {
		t.Fatal(err)
	}
	source.entries = append(source.entries, Entry{
		Key:   Object{Kind: RealKind, Value: math.NaN()},
		Value: Object{Kind: IntegerKind, Value: int64(999)},
	})

	beforeEntries := destination.Entries()
	beforeLength := destination.Len()
	beforeCapacity := destination.Capacity()
	if err := destination.CopyFrom(source); err == nil {
		t.Fatal("CopyFrom accepted a malformed key after valid replacement and append entries")
	}
	if got := destination.Entries(); !reflect.DeepEqual(got, beforeEntries) {
		t.Fatalf("destination entries changed after late validation failure: got %#v, want %#v", got, beforeEntries)
	}
	if destination.Len() != beforeLength {
		t.Fatalf("destination length after validation failure = %d, want %d", destination.Len(), beforeLength)
	}
	if destination.Capacity() != beforeCapacity {
		t.Fatalf("destination capacity after validation failure = %d, want %d", destination.Capacity(), beforeCapacity)
	}
	if got, found, err := destination.Get(sharedKey); err != nil || !found || got.Value != int64(1) {
		t.Fatalf("shared value after validation failure = %#v, found=%v, err=%v; want 1", got, found, err)
	}
	if _, found, err := destination.Get(sourceOnlyKey); err != nil || found {
		t.Fatalf("source-only key after validation failure found=%v err=%v; want absent", found, err)
	}
}

func TestDictionaryEntriesReturnsDetachedSnapshot(t *testing.T) {
	dictionary, err := NewDictionary(4)
	if err != nil {
		t.Fatal(err)
	}
	firstKey := Object{Kind: LiteralNameKind, Value: "first"}
	secondKey := Object{Kind: LiteralNameKind, Value: "second"}
	firstValue := Object{Kind: IntegerKind, Value: int64(1)}
	secondValue := Object{Kind: IntegerKind, Value: int64(2)}
	if err := dictionary.Put(firstKey, firstValue); err != nil {
		t.Fatal(err)
	}
	if err := dictionary.Put(secondKey, secondValue); err != nil {
		t.Fatal(err)
	}

	snapshot := dictionary.Entries()
	snapshot[0] = Entry{
		Key:   Object{Kind: LiteralNameKind, Value: "mutated"},
		Value: Object{Kind: IntegerKind, Value: int64(99)},
	}
	snapshot[1], snapshot[0] = snapshot[0], snapshot[1]
	snapshot = append(snapshot, Entry{
		Key:   Object{Kind: LiteralNameKind, Value: "snapshot-only"},
		Value: Object{Kind: BooleanKind, Value: true},
	})

	if got := dictionary.Entries(); len(got) != 2 ||
		got[0].Key.Value != "first" || got[0].Value.Value != int64(1) ||
		got[1].Key.Value != "second" || got[1].Value.Value != int64(2) {
		t.Fatalf("dictionary changed after snapshot mutation: %#v", got)
	}

	if err := dictionary.Put(firstKey, Object{Kind: IntegerKind, Value: int64(10)}); err != nil {
		t.Fatal(err)
	}
	if _, found, err := dictionary.Delete(secondKey); err != nil || !found {
		t.Fatalf("Delete second: found=%v err=%v", found, err)
	}
	if len(snapshot) != 3 || snapshot[0].Key.Value != "second" ||
		snapshot[1].Key.Value != "mutated" || snapshot[1].Value.Value != int64(99) {
		t.Fatalf("snapshot changed after dictionary mutation: %#v", snapshot)
	}
}

func TestDictionaryCopyFromKeepsSourceAndDestinationStorageIndependent(t *testing.T) {
	source, err := NewDictionary(4)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := NewDictionary(4)
	if err != nil {
		t.Fatal(err)
	}
	sharedKey := Object{Kind: LiteralNameKind, Value: "shared"}
	sourceOnlyKey := Object{Kind: LiteralNameKind, Value: "source-only"}
	destinationOnlyKey := Object{Kind: LiteralNameKind, Value: "destination-only"}
	if err := source.Put(sharedKey, Object{Kind: IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(sourceOnlyKey, Object{Kind: IntegerKind, Value: int64(2)}); err != nil {
		t.Fatal(err)
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatal(err)
	}

	if err := source.Put(sharedKey, Object{Kind: IntegerKind, Value: int64(10)}); err != nil {
		t.Fatal(err)
	}
	if _, found, err := source.Delete(sourceOnlyKey); err != nil || !found {
		t.Fatalf("source Delete: found=%v err=%v", found, err)
	}
	if got, found, err := destination.Get(sharedKey); err != nil || !found || got.Value != int64(1) {
		t.Fatalf("destination shared value after source mutation = %#v, found=%v, err=%v", got, found, err)
	}
	if got, found, err := destination.Get(sourceOnlyKey); err != nil || !found || got.Value != int64(2) {
		t.Fatalf("destination source-only value after source deletion = %#v, found=%v, err=%v", got, found, err)
	}

	if err := destination.Put(destinationOnlyKey, Object{Kind: IntegerKind, Value: int64(3)}); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(sharedKey, Object{Kind: IntegerKind, Value: int64(30)}); err != nil {
		t.Fatal(err)
	}
	if got, found, err := source.Get(sharedKey); err != nil || !found || got.Value != int64(10) {
		t.Fatalf("source shared value after destination mutation = %#v, found=%v, err=%v", got, found, err)
	}
	if _, found, err := source.Get(destinationOnlyKey); err != nil || found {
		t.Fatalf("destination-only key leaked into source: found=%v err=%v", found, err)
	}
	if got := destination.Entries(); len(got) != 3 ||
		got[0].Key.Value != "shared" || got[0].Value.Value != int64(30) ||
		got[1].Key.Value != "source-only" || got[1].Value.Value != int64(2) ||
		got[2].Key.Value != "destination-only" || got[2].Value.Value != int64(3) {
		t.Fatalf("destination entries after independent mutations = %#v", got)
	}
}

func TestDictionaryRealKeysHandleInfinityAndAdjacentFloats(t *testing.T) {
	dictionary, err := NewDictionary(4)
	if err != nil {
		t.Fatal(err)
	}

	positiveInfinity := Object{Kind: RealKind, Value: math.Inf(1)}
	negativeInfinity := Object{Kind: RealKind, Value: math.Inf(-1)}
	lower := Object{Kind: RealKind, Value: float64(1)}
	upper := Object{Kind: RealKind, Value: math.Nextafter(1, math.Inf(1))}

	keys := []Object{positiveInfinity, negativeInfinity, lower, upper}
	for i, key := range keys {
		if err := dictionary.Put(key, Object{Kind: IntegerKind, Value: int64(i + 1)}); err != nil {
			t.Fatalf("Put key %v: %v", key.Value, err)
		}
	}
	if dictionary.Len() != len(keys) {
		t.Fatalf("dictionary length = %d, want %d", dictionary.Len(), len(keys))
	}

	for i, key := range keys {
		got, found, err := dictionary.Get(key)
		if err != nil || !found || got.Value != int64(i+1) {
			t.Fatalf("Get key %v = %#v, found=%v, err=%v", key.Value, got, found, err)
		}
	}

	if err := dictionary.Put(positiveInfinity, Object{Kind: IntegerKind, Value: int64(10)}); err != nil {
		t.Fatalf("replace positive infinity: %v", err)
	}
	if dictionary.Len() != len(keys) {
		t.Fatalf("replacement changed dictionary length to %d", dictionary.Len())
	}
	if got, found, err := dictionary.Get(positiveInfinity); err != nil || !found || got.Value != int64(10) {
		t.Fatalf("positive infinity after replacement = %#v, found=%v, err=%v", got, found, err)
	}

	if _, found, err := dictionary.Delete(upper); err != nil || !found {
		t.Fatalf("delete upper adjacent float found=%v, err=%v", found, err)
	}
	if got, found, err := dictionary.Get(lower); err != nil || !found || got.Value != int64(3) {
		t.Fatalf("lower adjacent float after upper deletion = %#v, found=%v, err=%v", got, found, err)
	}
	if _, found, err := dictionary.Get(upper); err != nil || found {
		t.Fatalf("upper adjacent float remains after deletion: found=%v, err=%v", found, err)
	}
}

func TestDictionaryCopyFromEmptyAndZeroCapacityBoundaries(t *testing.T) {
	emptySource, err := NewDictionary(0)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	first := Object{Kind: LiteralNameKind, Value: "first"}
	second := Object{Kind: LiteralNameKind, Value: "second"}
	if err := destination.Put(first, Object{Kind: IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(second, Object{Kind: IntegerKind, Value: int64(2)}); err != nil {
		t.Fatal(err)
	}

	before := destination.Entries()
	if err := destination.CopyFrom(emptySource); err != nil {
		t.Fatalf("copy empty source into populated destination: %v", err)
	}
	after := destination.Entries()
	if !reflect.DeepEqual(after, before) {
		t.Fatalf("empty-source copy changed destination: got %#v, want %#v", after, before)
	}

	emptyDestination, err := NewDictionary(0)
	if err != nil {
		t.Fatal(err)
	}
	if err := emptyDestination.CopyFrom(emptySource); err != nil {
		t.Fatalf("copy empty source into zero-capacity destination: %v", err)
	}
	if emptyDestination.Len() != 0 || emptyDestination.Capacity() != 0 || len(emptyDestination.Entries()) != 0 {
		t.Fatalf("zero-capacity empty copy changed destination: len=%d cap=%d entries=%#v",
			emptyDestination.Len(), emptyDestination.Capacity(), emptyDestination.Entries())
	}

	nonEmptySource, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := nonEmptySource.Put(first, Object{Kind: IntegerKind, Value: int64(99)}); err != nil {
		t.Fatal(err)
	}
	if err := emptyDestination.CopyFrom(nonEmptySource); err == nil {
		t.Fatal("copy non-empty source into zero-capacity destination succeeded")
	}
	if emptyDestination.Len() != 0 || emptyDestination.Capacity() != 0 || len(emptyDestination.Entries()) != 0 {
		t.Fatalf("failed zero-capacity copy mutated destination: len=%d cap=%d entries=%#v",
			emptyDestination.Len(), emptyDestination.Capacity(), emptyDestination.Entries())
	}
}

func TestDictionaryCopyFromAllowsReadOnlySource(t *testing.T) {
	source, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	shared := Object{Kind: LiteralNameKind, Value: "shared"}
	sourceOnly := Object{Kind: LiteralNameKind, Value: "source-only"}
	destinationOnly := Object{Kind: LiteralNameKind, Value: "destination-only"}
	if err := source.Put(shared, Object{Kind: IntegerKind, Value: int64(20)}); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(sourceOnly, Object{Kind: IntegerKind, Value: int64(30)}); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(shared, Object{Kind: IntegerKind, Value: int64(2)}); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(destinationOnly, Object{Kind: IntegerKind, Value: int64(40)}); err != nil {
		t.Fatal(err)
	}
	if err := source.SetAccess(ReadOnly); err != nil {
		t.Fatal(err)
	}

	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom read-only source: %v", err)
	}
	entries := destination.Entries()
	if len(entries) != 3 ||
		entries[0].Key.Value != "shared" ||
		entries[1].Key.Value != "destination-only" ||
		entries[2].Key.Value != "source-only" {
		t.Fatalf("destination entries/order = %#v", entries)
	}
	if entries[0].Value.Value != int64(20) ||
		entries[1].Value.Value != int64(40) ||
		entries[2].Value.Value != int64(30) {
		t.Fatalf("destination values after copy = %#v", entries)
	}
	if source.Access() != ReadOnly {
		t.Fatalf("source access changed to %v", source.Access())
	}
	if destination.Access() != ReadWrite {
		t.Fatalf("destination access changed to %v", destination.Access())
	}
	if got, found, err := source.Get(shared); err != nil || !found || got.Value != int64(20) {
		t.Fatalf("read-only source changed: value=%#v found=%v err=%v", got, found, err)
	}
}

func TestDictionaryRejectsDistinctNaNRealKeyEncodingsAtomically(t *testing.T) {
	// Include positive/negative quiet NaNs and signaling NaN payloads. NaN
	// payload bits must never make a non-reflexive real key acceptable.
	nanBits := []uint64{
		0x7ff8000000000001,
		0x7fffffffffffffff,
		0xfff8000000000001,
		0xfff0000000000001,
		0x7ff0000000000001,
	}
	for _, bits := range nanBits {
		t.Run(fmt.Sprintf("bits_%016x", bits), func(t *testing.T) {
			key := Object{Kind: RealKind, Value: math.Float64frombits(bits)}
			dictionary, err := NewDictionary(2)
			if err != nil {
				t.Fatal(err)
			}
			if err := dictionary.Put(key, Object{Kind: IntegerKind, Value: int64(1)}); err == nil {
				t.Fatal("Put accepted NaN key")
			}
			if _, _, err := dictionary.Get(key); err == nil {
				t.Fatal("Get accepted NaN key")
			}
			if _, _, err := dictionary.Delete(key); err == nil {
				t.Fatal("Delete accepted NaN key")
			}
			if dictionary.Len() != 0 {
				t.Fatalf("rejected operations mutated dictionary: len=%d", dictionary.Len())
			}

			source, err := NewDictionary(1)
			if err != nil {
				t.Fatal(err)
			}
			// Model a malformed source supplied through an internal/corrupt
			// representation; public Put correctly refuses to create it.
			source.entries = append(source.entries, Entry{
				Key: key, Value: Object{Kind: IntegerKind, Value: int64(9)},
			})
			destination, err := NewDictionary(2)
			if err != nil {
				t.Fatal(err)
			}
			keep := Object{Kind: LiteralNameKind, Value: "keep"}
			tail := Object{Kind: IntegerKind, Value: int64(2)}
			if err := destination.Put(keep, Object{Kind: IntegerKind, Value: int64(7)}); err != nil {
				t.Fatal(err)
			}
			if err := destination.Put(tail, Object{Kind: StringKind, Value: "tail"}); err != nil {
				t.Fatal(err)
			}
			before := destination.Entries()
			if err := destination.CopyFrom(source); err == nil {
				t.Fatal("CopyFrom accepted malformed NaN source key")
			}
			after := destination.Entries()
			if !reflect.DeepEqual(after, before) {
				t.Fatalf("CopyFrom mutated destination: got %#v, want %#v", after, before)
			}
			if destination.Len() != 2 || destination.Capacity() != 2 {
				t.Fatalf("destination state after rejection: len=%d capacity=%d", destination.Len(), destination.Capacity())
			}
		})
	}
}

func TestDictionarySignedZeroDeleteReinsertAndCopyFromAlias(t *testing.T) {
	positiveZero := Object{Kind: RealKind, Value: float64(0)}
	negativeZero := Object{Kind: RealKind, Value: math.Copysign(0, -1)}
	value := func(n int64) Object { return Object{Kind: IntegerKind, Value: n} }

	t.Run("delete through opposite sign and reinsert", func(t *testing.T) {
		dictionary, err := NewDictionary(2)
		if err != nil {
			t.Fatal(err)
		}
		if err := dictionary.Put(positiveZero, value(1)); err != nil {
			t.Fatal(err)
		}
		deleted, found, err := dictionary.Delete(negativeZero)
		if err != nil || !found || deleted.Value != int64(1) {
			t.Fatalf("Delete(-0) = %#v found=%v err=%v", deleted, found, err)
		}
		if dictionary.Len() != 0 {
			t.Fatalf("Len after signed-zero Delete = %d, want 0", dictionary.Len())
		}
		if err := dictionary.Put(negativeZero, value(2)); err != nil {
			t.Fatal(err)
		}
		for label, key := range map[string]Object{"positive": positiveZero, "negative": negativeZero} {
			got, found, err := dictionary.Get(key)
			if err != nil || !found || got.Value != int64(2) {
				t.Fatalf("%s-zero lookup = %#v found=%v err=%v", label, got, found, err)
			}
		}
	})

	t.Run("copy replaces alias without duplicate or reordering", func(t *testing.T) {
		destination, err := NewDictionary(4)
		if err != nil {
			t.Fatal(err)
		}
		source, err := NewDictionary(2)
		if err != nil {
			t.Fatal(err)
		}
		first := Object{Kind: LiteralNameKind, Value: "first"}
		last := Object{Kind: LiteralNameKind, Value: "last"}
		if err := destination.Put(first, value(10)); err != nil {
			t.Fatal(err)
		}
		if err := destination.Put(positiveZero, value(11)); err != nil {
			t.Fatal(err)
		}
		if err := destination.Put(last, value(12)); err != nil {
			t.Fatal(err)
		}
		if err := source.Put(negativeZero, value(99)); err != nil {
			t.Fatal(err)
		}
		if err := source.Put(Object{Kind: LiteralNameKind, Value: "source-only"}, value(13)); err != nil {
			t.Fatal(err)
		}
		if err := destination.CopyFrom(source); err != nil {
			t.Fatal(err)
		}
		entries := destination.Entries()
		if len(entries) != 4 {
			t.Fatalf("destination entries = %d, want 4 (no duplicate zero key)", len(entries))
		}
		if entries[0].Key.Value != "first" || entries[1].Key.Kind != RealKind || entries[1].Key.Value != float64(0) || entries[2].Key.Value != "last" || entries[3].Key.Value != "source-only" {
			t.Fatalf("CopyFrom insertion order/key representation = %#v", entries)
		}
		for label, key := range map[string]Object{"positive": positiveZero, "negative": negativeZero} {
			got, found, err := destination.Get(key)
			if err != nil || !found || got.Value != int64(99) {
				t.Fatalf("%s-zero merged lookup = %#v found=%v err=%v", label, got, found, err)
			}
		}
		sourceValue, found, err := source.Get(negativeZero)
		if err != nil || !found || sourceValue.Value != int64(99) {
			t.Fatalf("source changed after CopyFrom: %#v found=%v err=%v", sourceValue, found, err)
		}
	})
}

func TestDictionaryCopyFromSignedZeroAliasPreservesKeySignAtCapacity(t *testing.T) {
	tests := []struct {
		name            string
		destinationZero float64
		sourceZero      float64
		wantNegative    bool
	}{
		{name: "destination positive source negative", destinationZero: 0, sourceZero: math.Copysign(0, -1), wantNegative: false},
		{name: "destination negative source positive", destinationZero: math.Copysign(0, -1), sourceZero: 0, wantNegative: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			destination, err := NewDictionary(2)
			if err != nil {
				t.Fatal(err)
			}
			source, err := NewDictionary(1)
			if err != nil {
				t.Fatal(err)
			}
			zeroKey := func(value float64) Object { return Object{Kind: RealKind, Value: value} }
			first := Object{Kind: LiteralNameKind, Value: "first"}
			if err := destination.Put(zeroKey(test.destinationZero), Object{Kind: IntegerKind, Value: int64(1)}); err != nil {
				t.Fatal(err)
			}
			if err := destination.Put(first, Object{Kind: IntegerKind, Value: int64(2)}); err != nil {
				t.Fatal(err)
			}
			if err := source.Put(zeroKey(test.sourceZero), Object{Kind: IntegerKind, Value: int64(99)}); err != nil {
				t.Fatal(err)
			}

			before := destination.Entries()
			if destination.Len() != destination.Capacity() {
				t.Fatalf("precondition: destination len=%d capacity=%d", destination.Len(), destination.Capacity())
			}
			if err := destination.CopyFrom(source); err != nil {
				t.Fatalf("CopyFrom signed-zero alias at full capacity: %v", err)
			}
			after := destination.Entries()
			if len(after) != 2 || after[0].Key.Kind != RealKind || after[1].Key.Value != "first" {
				t.Fatalf("entries/order after CopyFrom = %#v", after)
			}
			if !reflect.DeepEqual(after[1], before[1]) {
				t.Fatalf("unrelated destination entry changed: got %#v, want %#v", after[1], before[1])
			}
			retainedZero, ok := after[0].Key.Value.(float64)
			if !ok || math.Signbit(retainedZero) != test.wantNegative {
				t.Fatalf("retained zero key = %#v (negative=%v), want negative=%v", after[0].Key.Value, ok && math.Signbit(retainedZero), test.wantNegative)
			}
			if after[0].Value.Value != int64(99) {
				t.Fatalf("merged zero value = %#v, want 99", after[0].Value)
			}
			if destination.Len() != destination.Capacity() {
				t.Fatalf("destination size/capacity after alias replacement = %d/%d", destination.Len(), destination.Capacity())
			}
		})
	}
}

func TestDictionarySignedZeroDeleteMiddleEntryCompactsAndReusesCapacity(t *testing.T) {
	dictionary, err := NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	first := Object{Kind: LiteralNameKind, Value: "first"}
	zero := Object{Kind: RealKind, Value: float64(0)}
	last := Object{Kind: LiteralNameKind, Value: "last"}
	reused := Object{Kind: LiteralNameKind, Value: "reused"}
	put := func(key Object, value int64) {
		t.Helper()
		if err := dictionary.Put(key, Object{Kind: IntegerKind, Value: value}); err != nil {
			t.Fatalf("Put(%#v): %v", key, err)
		}
	}
	put(first, 1)
	put(zero, 2)
	put(last, 3)
	if dictionary.Len() != dictionary.Capacity() {
		t.Fatalf("precondition: len=%d capacity=%d", dictionary.Len(), dictionary.Capacity())
	}

	deleted, found, err := dictionary.Delete(Object{Kind: RealKind, Value: math.Copysign(0, -1)})
	if err != nil || !found || deleted.Value != int64(2) {
		t.Fatalf("Delete(-0) = %#v found=%v err=%v", deleted, found, err)
	}
	entries := dictionary.Entries()
	if len(entries) != 2 || entries[0].Key.Value != "first" || entries[1].Key.Value != "last" {
		t.Fatalf("entries after middle deletion = %#v", entries)
	}
	if entries[0].Value.Value != int64(1) || entries[1].Value.Value != int64(3) {
		t.Fatalf("survivor values after deletion = %#v", entries)
	}
	if dictionary.Len() != 2 || dictionary.Capacity() != 3 {
		t.Fatalf("state after deletion: len=%d capacity=%d", dictionary.Len(), dictionary.Capacity())
	}

	put(reused, 4)
	entries = dictionary.Entries()
	if len(entries) != 3 ||
		entries[0].Key.Value != "first" ||
		entries[1].Key.Value != "last" ||
		entries[2].Key.Value != "reused" {
		t.Fatalf("entries after capacity reuse = %#v", entries)
	}
	if entries[0].Value.Value != int64(1) || entries[1].Value.Value != int64(3) || entries[2].Value.Value != int64(4) {
		t.Fatalf("values after capacity reuse = %#v", entries)
	}
}

func TestDictionaryIntegerAndRealKeysShareExactNumericIdentity(t *testing.T) {
	tests := []struct {
		name    string
		integer int64
		real    float64
		equal   bool
	}{
		{name: "positive integer", integer: 1, real: 1, equal: true},
		{name: "negative integer", integer: -2, real: -2, equal: true},
		{name: "signed zero", integer: 0, real: math.Copysign(0, -1), equal: true},
		{name: "exact integer above float mantissa boundary", integer: 1 << 53, real: float64(1 << 53), equal: true},
		{name: "minimum int64", integer: math.MinInt64, real: -0x1p63, equal: true},
		{name: "fractional real", integer: 1, real: 1.5, equal: false},
		{name: "negative fractional real", integer: -1, real: -1.5, equal: false},
		{name: "adjacent int64 values collapse to same float", integer: (1 << 53) + 1, real: float64(1 << 53), equal: false},
		{name: "positive int64 upper boundary is exclusive", integer: math.MaxInt64, real: 0x1p63, equal: false},
		{name: "positive infinity", integer: 0, real: math.Inf(1), equal: false},
		{name: "negative infinity", integer: 0, real: math.Inf(-1), equal: false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			integerKey := Object{Kind: IntegerKind, Value: test.integer}
			realKey := Object{Kind: RealKind, Value: test.real}
			dictionary, err := NewDictionary(2)
			if err != nil {
				t.Fatal(err)
			}
			if err := dictionary.Put(integerKey, Object{Kind: IntegerKind, Value: int64(1)}); err != nil {
				t.Fatal(err)
			}
			if err := dictionary.Put(realKey, Object{Kind: IntegerKind, Value: int64(2)}); err != nil {
				t.Fatal(err)
			}

			wantLength := 2
			if test.equal {
				wantLength = 1
			}
			if dictionary.Len() != wantLength {
				t.Fatalf("Len after integer/real Put = %d, want %d", dictionary.Len(), wantLength)
			}
			for label, key := range map[string]Object{"integer": integerKey, "real": realKey} {
				got, found, err := dictionary.Get(key)
				if err != nil || !found {
					t.Fatalf("%s lookup found=%v err=%v", label, found, err)
				}
				wantValue := int64(1)
				if test.equal {
					wantValue = 2
				} else if label == "real" {
					wantValue = 2
				}
				if got.Value != wantValue {
					t.Fatalf("%s lookup value = %#v, want %d", label, got.Value, wantValue)
				}
			}
			if test.equal {
				deleted, found, err := dictionary.Delete(integerKey)
				if err != nil || !found || deleted.Value != int64(2) {
					t.Fatalf("Delete(integer alias) = %#v found=%v err=%v", deleted, found, err)
				}
				if dictionary.Len() != 0 {
					t.Fatalf("Len after alias Delete = %d, want 0", dictionary.Len())
				}
			}
		})
	}
}

func TestDictionaryCopyFromMergesIntegerAndRealNumericAliases(t *testing.T) {
	tests := []struct {
		name           string
		destinationKey Object
		sourceKey      Object
	}{
		{
			name:           "integer destination real source",
			destinationKey: Object{Kind: IntegerKind, Value: int64(7)},
			sourceKey:      Object{Kind: RealKind, Value: float64(7)},
		},
		{
			name:           "real destination integer source",
			destinationKey: Object{Kind: RealKind, Value: float64(-9)},
			sourceKey:      Object{Kind: IntegerKind, Value: int64(-9)},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			destination, err := NewDictionary(1)
			if err != nil {
				t.Fatal(err)
			}
			source, err := NewDictionary(1)
			if err != nil {
				t.Fatal(err)
			}
			if err := destination.Put(test.destinationKey, Object{Kind: IntegerKind, Value: int64(1)}); err != nil {
				t.Fatal(err)
			}
			if err := source.Put(test.sourceKey, Object{Kind: IntegerKind, Value: int64(99)}); err != nil {
				t.Fatal(err)
			}
			if err := destination.CopyFrom(source); err != nil {
				t.Fatalf("CopyFrom numeric alias at full capacity: %v", err)
			}
			if destination.Len() != 1 {
				t.Fatalf("destination Len = %d, want one numeric key", destination.Len())
			}
			got, found, err := destination.Get(test.destinationKey)
			if err != nil || !found || got.Value != int64(99) {
				t.Fatalf("destination lookup = %#v found=%v err=%v", got, found, err)
			}
		})
	}
}

func TestDictionaryStringAndNameKeysShareCanonicalIdentity(t *testing.T) {
	tests := []struct {
		name  string
		left  Object
		right Object
		want  string
	}{
		{name: "string and executable name", left: Object{Kind: StringKind, Value: "alpha"}, right: Object{Kind: NameKind, Value: "alpha", Executable: true}, want: "alpha"},
		{name: "literal and immediate name", left: Object{Kind: LiteralNameKind, Value: "beta"}, right: Object{Kind: ImmediateNameKind, Value: "beta"}, want: "beta"},
		{name: "string and encoded system name", left: Object{Kind: StringKind, Value: "get"}, right: Object{Kind: EncodedNameKind, Value: lexer.EncodedSystemName{Index: 75, Literal: false}}, want: "get"},
		{name: "encoded literal flag is ignored", left: Object{Kind: EncodedNameKind, Value: lexer.EncodedSystemName{Index: 75, Literal: true}}, right: Object{Kind: EncodedNameKind, Value: lexer.EncodedSystemName{Index: 75, Literal: false}}, want: "get"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dictionary, err := NewDictionary(1)
			if err != nil {
				t.Fatal(err)
			}
			if err := dictionary.Put(test.left, Object{Kind: IntegerKind, Value: int64(1)}); err != nil {
				t.Fatalf("Put(left): %v", err)
			}
			if err := dictionary.Put(test.right, Object{Kind: IntegerKind, Value: int64(2)}); err != nil {
				t.Fatalf("Put(right alias): %v", err)
			}
			if dictionary.Len() != 1 {
				t.Fatalf("Len = %d, want 1", dictionary.Len())
			}
			entries := dictionary.Entries()
			if entries[0].Key.Kind != LiteralNameKind || entries[0].Key.Value != test.want {
				t.Fatalf("stored key = %#v, want canonical literal name %q", entries[0].Key, test.want)
			}
			for _, key := range []Object{test.left, test.right} {
				got, found, err := dictionary.Get(key)
				if err != nil || !found || got.Value != int64(2) {
					t.Fatalf("Get(%s) = %#v found=%v err=%v", key.Kind, got, found, err)
				}
			}
			if _, found, err := dictionary.Delete(test.right); err != nil || !found || dictionary.Len() != 0 {
				t.Fatalf("Delete(alias) found=%v err=%v len=%d", found, err, dictionary.Len())
			}
		})
	}
}

func TestDictionaryNameKeysRemainCaseSensitive(t *testing.T) {
	dictionary, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	if err := dictionary.Put(Object{Kind: StringKind, Value: "Name"}, Object{Kind: IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}
	if err := dictionary.Put(Object{Kind: LiteralNameKind, Value: "name"}, Object{Kind: IntegerKind, Value: int64(2)}); err != nil {
		t.Fatal(err)
	}
	if dictionary.Len() != 2 {
		t.Fatalf("case-distinct names produced %d entries, want 2", dictionary.Len())
	}
}

func TestDictionaryCopyFromMergesStringAndNameAliases(t *testing.T) {
	destination, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(Object{Kind: StringKind, Value: "shared"}, Object{Kind: IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(Object{Kind: ImmediateNameKind, Value: "shared"}, Object{Kind: IntegerKind, Value: int64(9)}); err != nil {
		t.Fatal(err)
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom name alias at full capacity: %v", err)
	}
	if destination.Len() != 1 {
		t.Fatalf("destination Len = %d, want 1", destination.Len())
	}
	got, found, err := destination.Get(Object{Kind: StringKind, Value: "shared"})
	if err != nil || !found || got.Value != int64(9) {
		t.Fatalf("Get(string alias) = %#v found=%v err=%v", got, found, err)
	}
}

func TestDictionaryRejectsNullKeysForEveryOperationAndCopyFromAtomically(t *testing.T) {
	dictionary, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	validKey := Object{Kind: LiteralNameKind, Value: "stable"}
	if err := dictionary.Put(validKey, Object{Kind: IntegerKind, Value: int64(7)}); err != nil {
		t.Fatal(err)
	}
	before := dictionary.Entries()
	nullKey := Object{Kind: NullKind}
	if err := dictionary.Put(nullKey, Object{Kind: IntegerKind, Value: int64(8)}); err == nil || !strings.Contains(err.Error(), "null is not a valid dictionary key") {
		t.Fatalf("Put(null) error = %v", err)
	}
	if _, _, err := dictionary.Get(nullKey); err == nil || !strings.Contains(err.Error(), "null is not a valid dictionary key") {
		t.Fatalf("Get(null) error = %v", err)
	}
	if _, _, err := dictionary.Delete(nullKey); err == nil || !strings.Contains(err.Error(), "null is not a valid dictionary key") {
		t.Fatalf("Delete(null) error = %v", err)
	}
	if !reflect.DeepEqual(dictionary.Entries(), before) {
		t.Fatalf("dictionary mutated after null-key operations: got %#v want %#v", dictionary.Entries(), before)
	}

	source, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	source.entries = append(source.entries, Entry{Key: nullKey, Value: Object{Kind: IntegerKind, Value: int64(99)}})
	if err := dictionary.CopyFrom(source); err == nil || !strings.Contains(err.Error(), "null is not a valid dictionary key") {
		t.Fatalf("CopyFrom(null source key) error = %v", err)
	}
	if !reflect.DeepEqual(dictionary.Entries(), before) {
		t.Fatalf("CopyFrom(null) mutated destination: got %#v want %#v", dictionary.Entries(), before)
	}
}

func TestDictionaryRejectsUnresolvedEncodedNameKey(t *testing.T) {
	dictionary, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	key := Object{Kind: EncodedNameKind, Value: lexer.EncodedSystemName{Index: 226, Literal: true}}
	if err := dictionary.Put(key, Object{Kind: IntegerKind, Value: int64(1)}); err == nil || !strings.Contains(err.Error(), "not defined by the PostScript system-name table") {
		t.Fatalf("Put(unresolved encoded name) error = %v", err)
	}
}

func TestDictionaryCopyFromDeduplicatesEquivalentSourceKeys(t *testing.T) {
	destination, err := NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewDictionary(4)
	if err != nil {
		t.Fatal(err)
	}
	destinationOnly := Object{Kind: BooleanKind, Value: true}
	if err := destination.Put(destinationOnly, Object{Kind: StringKind, Value: "keep"}); err != nil {
		t.Fatal(err)
	}

	// Model a legacy or internally assembled source snapshot containing
	// multiple representations of the same logical PostScript keys.
	source.entries = []Entry{
		{Key: Object{Kind: StringKind, Value: "shared"}, Value: Object{Kind: IntegerKind, Value: int64(1)}},
		{Key: Object{Kind: IntegerKind, Value: int64(7)}, Value: Object{Kind: IntegerKind, Value: int64(2)}},
		{Key: Object{Kind: LiteralNameKind, Value: "shared"}, Value: Object{Kind: IntegerKind, Value: int64(3)}},
		{Key: Object{Kind: RealKind, Value: float64(7)}, Value: Object{Kind: IntegerKind, Value: int64(4)}},
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom duplicate aliases: %v", err)
	}
	entries := destination.Entries()
	if len(entries) != 3 {
		t.Fatalf("destination entries = %d, want 3", len(entries))
	}
	if entries[0].Key.Kind != BooleanKind || entries[0].Key.Value != true {
		t.Fatalf("destination-only entry moved: %#v", entries[0])
	}
	if entries[1].Key.Kind != LiteralNameKind || entries[1].Key.Value != "shared" || entries[1].Value.Value != int64(3) {
		t.Fatalf("name alias result = %#v, want first key position and last value", entries[1])
	}
	if entries[2].Key.Kind != IntegerKind || entries[2].Key.Value != int64(7) || entries[2].Value.Value != int64(4) {
		t.Fatalf("numeric alias result = %#v, want first key position and last value", entries[2])
	}
	if got, found, err := destination.Get(Object{Kind: StringKind, Value: "shared"}); err != nil || !found || got.Value != int64(3) {
		t.Fatalf("Get(name alias) = %#v found=%v err=%v", got, found, err)
	}
	if got, found, err := destination.Get(Object{Kind: RealKind, Value: float64(7)}); err != nil || !found || got.Value != int64(4) {
		t.Fatalf("Get(numeric alias) = %#v found=%v err=%v", got, found, err)
	}

	// Mutating either dictionary after the copy must not share entry storage.
	if _, found, err := source.Delete(Object{Kind: StringKind, Value: "shared"}); err != nil || !found {
		t.Fatalf("source Delete after copy: found=%v err=%v", found, err)
	}
	if got, found, err := destination.Get(Object{Kind: StringKind, Value: "shared"}); err != nil || !found || got.Value != int64(3) {
		t.Fatalf("destination changed after source mutation attempt: %#v found=%v err=%v", got, found, err)
	}
}

func TestDictionaryCopyFromDuplicateAliasesAtFullCapacity(t *testing.T) {
	destination, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	source.entries = []Entry{
		{Key: Object{Kind: StringKind, Value: "replace"}, Value: Object{Kind: IntegerKind, Value: int64(2)}},
		{Key: Object{Kind: NameKind, Value: "replace", Executable: true}, Value: Object{Kind: IntegerKind, Value: int64(3)}},
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom equivalent aliases into one available slot: %v", err)
	}
	if destination.Len() != 1 {
		t.Fatalf("destination Len = %d, want 1", destination.Len())
	}
	if got, found, err := destination.Get(Object{Kind: StringKind, Value: "replace"}); err != nil || !found || got.Value != int64(3) {
		t.Fatalf("Get replaced alias = %#v found=%v err=%v", got, found, err)
	}
}

func TestDictionaryAccessPermissionsApplyToCanonicalKeyAliases(t *testing.T) {
	stringKey := Object{Kind: StringKind, Value: "access_alias"}
	nameKey := Object{Kind: ImmediateNameKind, Value: "access_alias"}
	integerKey := Object{Kind: IntegerKind, Value: int64(7)}
	realKey := Object{Kind: RealKind, Value: float64(7)}
	value := Object{Kind: IntegerKind, Value: int64(11)}

	for _, mode := range []Access{ReadOnly, ExecuteOnly, NoAccess} {
		t.Run(fmt.Sprintf("mode-%d", mode), func(t *testing.T) {
			dictionary, err := NewDictionary(3)
			if err != nil {
				t.Fatal(err)
			}
			if err := dictionary.Put(stringKey, value); err != nil {
				t.Fatal(err)
			}
			if err := dictionary.Put(integerKey, value); err != nil {
				t.Fatal(err)
			}
			if err := dictionary.SetAccess(mode); err != nil {
				t.Fatal(err)
			}

			_, found, getErr := dictionary.Get(nameKey)
			readAllowed := mode == ReadOnly
			if readAllowed && (getErr != nil || !found) {
				t.Fatalf("Get(name alias): found=%v err=%v", found, getErr)
			}
			if !readAllowed && (getErr == nil || found) {
				t.Fatalf("Get(name alias) allowed in access mode %d", mode)
			}
			if _, found, getErr := dictionary.Get(realKey); readAllowed && (getErr != nil || !found) {
				t.Fatalf("Get(real alias): found=%v err=%v", found, getErr)
			} else if !readAllowed && getErr == nil {
				t.Fatalf("Get(real alias) allowed in access mode %d", mode)
			}

			before := dictionary.Entries()
			if err := dictionary.Put(nameKey, Object{Kind: IntegerKind, Value: int64(12)}); err == nil {
				t.Fatalf("Put(name alias) allowed in access mode %d", mode)
			}
			if _, found, err := dictionary.Delete(realKey); err == nil || found {
				t.Fatalf("Delete(real alias) allowed in access mode %d: found=%v err=%v", mode, found, err)
			}
			if !reflect.DeepEqual(dictionary.Entries(), before) {
				t.Fatalf("denied alias mutation changed entries: got %#v want %#v", dictionary.Entries(), before)
			}
		})
	}
}

func TestDictionaryCopyFromAccessPermissionsWithCanonicalAliases(t *testing.T) {
	key := Object{Kind: StringKind, Value: "copy_access_alias"}
	alias := Object{Kind: LiteralNameKind, Value: "copy_access_alias"}
	value := Object{Kind: IntegerKind, Value: int64(23)}

	for _, sourceMode := range []Access{ReadWrite, ReadOnly, ExecuteOnly, NoAccess} {
		t.Run(fmt.Sprintf("source-%d", sourceMode), func(t *testing.T) {
			source, err := NewDictionary(1)
			if err != nil {
				t.Fatal(err)
			}
			if err := source.Put(key, value); err != nil {
				t.Fatal(err)
			}
			if err := source.SetAccess(sourceMode); err != nil {
				t.Fatal(err)
			}
			destination, err := NewDictionary(1)
			if err != nil {
				t.Fatal(err)
			}
			before := destination.Entries()
			err = destination.CopyFrom(source)
			readAllowed := sourceMode == ReadWrite || sourceMode == ReadOnly
			if readAllowed && err != nil {
				t.Fatalf("CopyFrom readable source: %v", err)
			}
			if !readAllowed && err == nil {
				t.Fatalf("CopyFrom accepted source access %d", sourceMode)
			}
			if readAllowed {
				if got, found, getErr := destination.Get(alias); getErr != nil || !found || got.Value != int64(23) {
					t.Fatalf("destination alias = %#v found=%v err=%v", got, found, getErr)
				}
			} else if !reflect.DeepEqual(destination.Entries(), before) {
				t.Fatalf("failed CopyFrom changed destination: %#v", destination.Entries())
			}
		})
	}

	for _, destinationMode := range []Access{ReadOnly, ExecuteOnly, NoAccess} {
		t.Run(fmt.Sprintf("destination-%d", destinationMode), func(t *testing.T) {
			source, _ := NewDictionary(1)
			destination, _ := NewDictionary(1)
			if err := source.Put(key, value); err != nil {
				t.Fatal(err)
			}
			if err := destination.SetAccess(destinationMode); err != nil {
				t.Fatal(err)
			}
			before := destination.Entries()
			if err := destination.CopyFrom(source); err == nil {
				t.Fatalf("CopyFrom accepted destination access %d", destinationMode)
			}
			if !reflect.DeepEqual(destination.Entries(), before) {
				t.Fatalf("failed CopyFrom mutated restricted destination: %#v", destination.Entries())
			}
		})
	}
}

func TestDictionaryCopyFromSelfCopyRespectsAccessPermissions(t *testing.T) {
	key := Object{Kind: LiteralNameKind, Value: "self_copy"}
	value := Object{Kind: IntegerKind, Value: int64(73)}
	for _, mode := range []Access{ReadWrite, ReadOnly, ExecuteOnly, NoAccess} {
		t.Run(fmt.Sprintf("access-%d", mode), func(t *testing.T) {
			dictionary, err := NewDictionary(1)
			if err != nil {
				t.Fatal(err)
			}
			if err := dictionary.Put(key, value); err != nil {
				t.Fatal(err)
			}
			if err := dictionary.SetAccess(mode); err != nil {
				t.Fatal(err)
			}
			before := dictionary.Entries()
			err = dictionary.CopyFrom(dictionary)
			if mode == ReadWrite {
				if err != nil {
					t.Fatalf("ReadWrite self-copy failed: %v", err)
				}
			} else if err == nil {
				t.Fatalf("self-copy unexpectedly bypassed access mode %d", mode)
			}
			if !reflect.DeepEqual(dictionary.Entries(), before) {
				t.Fatalf("self-copy changed entries: got %#v want %#v", dictionary.Entries(), before)
			}
			if dictionary.Access() != mode {
				t.Fatalf("self-copy changed access from %d to %d", mode, dictionary.Access())
			}
		})
	}
}

func TestDictionaryFurtherAccessTighteningPreservesExistingEntries(t *testing.T) {
	dictionary, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	key := Object{Kind: StringKind, Value: "tighten"}
	value := Object{Kind: IntegerKind, Value: int64(81)}
	if err := dictionary.Put(key, value); err != nil {
		t.Fatal(err)
	}
	if err := dictionary.SetAccess(ReadOnly); err != nil {
		t.Fatal(err)
	}
	if err := dictionary.SetAccess(NoAccess); err != nil {
		t.Fatal(err)
	}
	if err := dictionary.SetAccess(ReadWrite); err == nil {
		t.Fatal("access escalation from NoAccess was accepted")
	}
	before := dictionary.Entries()
	if _, _, err := dictionary.Get(Object{Kind: LiteralNameKind, Value: "tighten"}); err == nil {
		t.Fatal("Get succeeded after tightening to NoAccess")
	}
	if err := dictionary.Put(key, Object{Kind: IntegerKind, Value: int64(82)}); err == nil {
		t.Fatal("Put succeeded after tightening to NoAccess")
	}
	if _, _, err := dictionary.Delete(key); err == nil {
		t.Fatal("Delete succeeded after tightening to NoAccess")
	}
	if !reflect.DeepEqual(dictionary.Entries(), before) {
		t.Fatalf("denied operations changed entries: got %#v want %#v", dictionary.Entries(), before)
	}
	if dictionary.Access() != NoAccess {
		t.Fatalf("access = %d, want NoAccess", dictionary.Access())
	}
}

func TestDictionaryCopyFromValidatesMalformedSourceBeforeCapacityFailure(t *testing.T) {
	destination, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	stableKey := Object{Kind: LiteralNameKind, Value: "stable"}
	if err := destination.Put(stableKey, Object{Kind: IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}
	source, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	source.entries = []Entry{
		{Key: Object{Kind: StringKind, Value: "would-overflow"}, Value: Object{Kind: IntegerKind, Value: int64(2)}},
		{Key: Object{Kind: NullKind}, Value: Object{Kind: IntegerKind, Value: int64(3)}},
	}
	before := destination.Entries()
	err = destination.CopyFrom(source)
	if err == nil || !strings.Contains(err.Error(), "null is not a valid dictionary key") {
		t.Fatalf("CopyFrom error = %v, want malformed-key validation before capacity check", err)
	}
	if !reflect.DeepEqual(destination.Entries(), before) {
		t.Fatalf("failed CopyFrom changed destination: got %#v want %#v", destination.Entries(), before)
	}
	if destination.Len() != 1 || destination.Capacity() != 1 {
		t.Fatalf("destination len/capacity = %d/%d, want 1/1", destination.Len(), destination.Capacity())
	}
}

func TestDictionaryKeyEqualityIsAnEquivalenceRelation(t *testing.T) {
	keys := []struct {
		name string
		key  Object
	}{
		{name: "integer negative", key: Object{Kind: IntegerKind, Value: int64(-1)}},
		{name: "real negative", key: Object{Kind: RealKind, Value: float64(-1)}},
		{name: "integer zero", key: Object{Kind: IntegerKind, Value: int64(0)}},
		{name: "positive real zero", key: Object{Kind: RealKind, Value: float64(0)}},
		{name: "negative real zero", key: Object{Kind: RealKind, Value: math.Copysign(0, -1)}},
		{name: "integer one", key: Object{Kind: IntegerKind, Value: int64(1)}},
		{name: "real one", key: Object{Kind: RealKind, Value: float64(1)}},
		{name: "boolean true", key: Object{Kind: BooleanKind, Value: true}},
		{name: "string numeric text", key: Object{Kind: StringKind, Value: "1"}},
		{name: "string name", key: Object{Kind: StringKind, Value: "get"}},
		{name: "executable name", key: Object{Kind: NameKind, Value: "get", Executable: true}},
		{name: "literal name", key: Object{Kind: LiteralNameKind, Value: "get"}},
		{name: "immediate name", key: Object{Kind: ImmediateNameKind, Value: "get"}},
		{name: "encoded literal name", key: Object{Kind: EncodedNameKind, Value: lexer.EncodedSystemName{Index: 75, Literal: true}}},
		{name: "encoded executable name", key: Object{Kind: EncodedNameKind, Value: lexer.EncodedSystemName{Index: 75, Literal: false}}},
		{name: "case-distinct name", key: Object{Kind: StringKind, Value: "Get"}},
	}

	for i := range keys {
		if !equalDictionaryKey(keys[i].key, keys[i].key) {
			t.Errorf("%s is not equal to itself", keys[i].name)
		}
		for j := range keys {
			forward := equalDictionaryKey(keys[i].key, keys[j].key)
			reverse := equalDictionaryKey(keys[j].key, keys[i].key)
			if forward != reverse {
				t.Errorf("equality is asymmetric for %s and %s: forward=%v reverse=%v", keys[i].name, keys[j].name, forward, reverse)
			}
		}
	}

	for i := range keys {
		for j := range keys {
			if !equalDictionaryKey(keys[i].key, keys[j].key) {
				continue
			}
			for k := range keys {
				if equalDictionaryKey(keys[j].key, keys[k].key) && !equalDictionaryKey(keys[i].key, keys[k].key) {
					t.Errorf("equality is not transitive: %s == %s and %s == %s, but %s != %s",
						keys[i].name, keys[j].name, keys[j].name, keys[k].name, keys[i].name, keys[k].name)
				}
			}
		}
	}

	if equalDictionaryKey(keys[5].key, keys[7].key) {
		t.Error("integer 1 and boolean true must remain distinct dictionary keys")
	}
	if equalDictionaryKey(keys[5].key, keys[8].key) {
		t.Error("integer 1 and string \"1\" must remain distinct dictionary keys")
	}
	if equalDictionaryKey(keys[9].key, keys[15].key) {
		t.Error("name equality must remain case-sensitive")
	}
}

func TestDictionaryCRUDUsesConsistentCanonicalKeyIdentity(t *testing.T) {
	stringKey := Object{Kind: StringKind, Value: "get"}
	literalName := Object{Kind: LiteralNameKind, Value: "get"}
	executableName := Object{Kind: NameKind, Value: "get", Executable: true}
	encodedName := Object{Kind: EncodedNameKind, Value: lexer.EncodedSystemName{Index: 75, Literal: false}}

	dictionary, err := NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	first := Object{Kind: IntegerKind, Value: int64(1)}
	second := Object{Kind: IntegerKind, Value: int64(2)}
	third := Object{Kind: IntegerKind, Value: int64(3)}

	if err := dictionary.Put(stringKey, first); err != nil {
		t.Fatal(err)
	}
	if err := dictionary.Put(executableName, second); err != nil {
		t.Fatal(err)
	}
	if dictionary.Len() != 1 {
		t.Fatalf("equivalent name Put created %d entries, want 1", dictionary.Len())
	}
	for _, alias := range []Object{stringKey, literalName, executableName, encodedName} {
		got, found, err := dictionary.Get(alias)
		if err != nil || !found || got.Value != int64(2) {
			t.Errorf("Get(%#v) = %#v, found=%v, err=%v; want replacement value 2", alias, got, found, err)
		}
	}

	// Numeric aliases must replace the same entry and preserve its position.
	if err := dictionary.Put(Object{Kind: IntegerKind, Value: int64(9)}, first); err != nil {
		t.Fatal(err)
	}
	if err := dictionary.Put(Object{Kind: RealKind, Value: float64(9)}, second); err != nil {
		t.Fatal(err)
	}
	if dictionary.Len() != 2 {
		t.Fatalf("integer/real replacement produced %d entries, want 2", dictionary.Len())
	}
	entries := dictionary.Entries()
	if entries[0].Key.Kind != LiteralNameKind || entries[0].Key.Value != "get" {
		t.Fatalf("first canonical key = %#v, want literal name get", entries[0].Key)
	}
	if entries[1].Value.Value != int64(2) {
		t.Fatalf("numeric alias replacement value = %#v, want 2", entries[1].Value)
	}

	deleted, found, err := dictionary.Delete(encodedName)
	if err != nil || !found || deleted.Value != int64(2) {
		t.Fatalf("Delete(encoded alias) = %#v, found=%v, err=%v; want value 2", deleted, found, err)
	}
	if dictionary.Len() != 1 {
		t.Fatalf("Len after name alias Delete = %d, want 1", dictionary.Len())
	}
	if _, found, err := dictionary.Get(literalName); err != nil || found {
		t.Fatalf("Get after alias Delete found=%v err=%v, want absent", found, err)
	}
	deleted, found, err = dictionary.Delete(Object{Kind: RealKind, Value: float64(9)})
	if err != nil || !found || deleted.Value != int64(2) {
		t.Fatalf("Delete(real alias) = %#v, found=%v, err=%v; want value 2", deleted, found, err)
	}
	if dictionary.Len() != 0 {
		t.Fatalf("Len after numeric alias Delete = %d, want 0", dictionary.Len())
	}

	// A fresh insertion after deletion must work and must not retain stale values.
	if err := dictionary.Put(literalName, third); err != nil {
		t.Fatal(err)
	}
	got, found, err := dictionary.Get(stringKey)
	if err != nil || !found || got.Value != int64(3) {
		t.Fatalf("Get after reinsert = %#v, found=%v, err=%v; want value 3", got, found, err)
	}
}

func TestDictionaryCopyFromUsesSameKeyIdentityAsCRUD(t *testing.T) {
	destination, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}

	destinationName := Object{Kind: StringKind, Value: "get"}
	sourceName := Object{Kind: EncodedNameKind, Value: lexer.EncodedSystemName{Index: 75, Literal: true}}
	destinationNumber := Object{Kind: IntegerKind, Value: int64(12)}
	sourceNumber := Object{Kind: RealKind, Value: float64(12)}

	if err := destination.Put(destinationName, Object{Kind: IntegerKind, Value: int64(10)}); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(destinationNumber, Object{Kind: IntegerKind, Value: int64(20)}); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(sourceName, Object{Kind: IntegerKind, Value: int64(11)}); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(sourceNumber, Object{Kind: IntegerKind, Value: int64(21)}); err != nil {
		t.Fatal(err)
	}

	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom equivalent aliases: %v", err)
	}
	if destination.Len() != 2 {
		t.Fatalf("CopyFrom created duplicate aliases: Len=%d, want 2", destination.Len())
	}
	for _, tc := range []struct {
		key  Object
		want int64
	}{
		{key: Object{Kind: LiteralNameKind, Value: "get"}, want: 11},
		{key: Object{Kind: IntegerKind, Value: int64(12)}, want: 21},
		{key: Object{Kind: RealKind, Value: float64(12)}, want: 21},
	} {
		got, found, err := destination.Get(tc.key)
		if err != nil || !found || got.Value != tc.want {
			t.Errorf("Get(%#v) = %#v, found=%v, err=%v; want %d", tc.key, got, found, err, tc.want)
		}
	}
	entries := destination.Entries()
	if entries[0].Key.Kind != LiteralNameKind || entries[0].Key.Value != "get" {
		t.Errorf("CopyFrom changed destination name-key position/canonical form: %#v", entries[0].Key)
	}
	if entries[1].Key.Kind != IntegerKind || entries[1].Key.Value != int64(12) {
		t.Errorf("CopyFrom changed destination numeric-key position/representation: %#v", entries[1].Key)
	}
}

func TestDictionaryCapacityBoundariesAndReplacement(t *testing.T) {
	zero, err := NewDictionary(0)
	if err != nil {
		t.Fatal(err)
	}
	zeroBefore := zero.Entries()
	if err := zero.Put(Object{Kind: LiteralNameKind, Value: "zero"}, Object{Kind: IntegerKind, Value: int64(0)}); err == nil {
		t.Fatal("Put succeeded with zero capacity")
	}
	if !reflect.DeepEqual(zero.Entries(), zeroBefore) || zero.Len() != 0 || zero.Capacity() != 0 {
		t.Fatalf("zero-capacity failure changed dictionary: entries=%#v len=%d cap=%d", zero.Entries(), zero.Len(), zero.Capacity())
	}

	dictionary, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	firstKey := Object{Kind: StringKind, Value: "first"}
	secondKey := Object{Kind: IntegerKind, Value: int64(2)}
	thirdKey := Object{Kind: LiteralNameKind, Value: "third"}
	firstValue := Object{Kind: IntegerKind, Value: int64(10)}
	replacement := Object{Kind: IntegerKind, Value: int64(11)}
	secondValue := Object{Kind: IntegerKind, Value: int64(20)}

	if err := dictionary.Put(firstKey, firstValue); err != nil {
		t.Fatal(err)
	}
	if err := dictionary.Put(secondKey, secondValue); err != nil {
		t.Fatal(err)
	}
	if dictionary.Len() != dictionary.Capacity() {
		t.Fatalf("full dictionary len/capacity = %d/%d, want equal", dictionary.Len(), dictionary.Capacity())
	}

	// Replacing an equivalent key in a full dictionary must not consume capacity.
	if err := dictionary.Put(Object{Kind: LiteralNameKind, Value: "first"}, replacement); err != nil {
		t.Fatalf("replacement at capacity failed: %v", err)
	}
	if dictionary.Len() != 2 {
		t.Fatalf("replacement changed Len to %d, want 2", dictionary.Len())
	}
	got, found, err := dictionary.Get(firstKey)
	if err != nil || !found || got.Value != int64(11) {
		t.Fatalf("Get replaced key = %#v found=%v err=%v, want value 11", got, found, err)
	}

	before := dictionary.Entries()
	if err := dictionary.Put(thirdKey, Object{Kind: IntegerKind, Value: int64(30)}); err == nil {
		t.Fatal("Put of a new key succeeded beyond capacity")
	}
	if !reflect.DeepEqual(dictionary.Entries(), before) {
		t.Fatalf("overflow Put changed dictionary: got %#v want %#v", dictionary.Entries(), before)
	}

	// Deleting an entry releases one slot, which can be reused.
	if deleted, found, err := dictionary.Delete(secondKey); err != nil || !found || deleted.Value != int64(20) {
		t.Fatalf("Delete at capacity = %#v found=%v err=%v, want value 20", deleted, found, err)
	}
	if err := dictionary.Put(thirdKey, Object{Kind: IntegerKind, Value: int64(30)}); err != nil {
		t.Fatalf("Put after Delete did not reuse capacity: %v", err)
	}
	if dictionary.Len() != 2 {
		t.Fatalf("Len after capacity reuse = %d, want 2", dictionary.Len())
	}
}

func TestDictionaryCopyFromCapacityFailureIsAtomic(t *testing.T) {
	destination, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}

	stableKey := Object{Kind: StringKind, Value: "stable"}
	destinationOnlyKey := Object{Kind: IntegerKind, Value: int64(2)}
	sourceNewKey := Object{Kind: LiteralNameKind, Value: "new"}
	originalStable := Object{Kind: IntegerKind, Value: int64(1)}
	replacementStable := Object{Kind: IntegerKind, Value: int64(10)}

	if err := destination.Put(stableKey, originalStable); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(destinationOnlyKey, Object{Kind: IntegerKind, Value: int64(2)}); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(Object{Kind: LiteralNameKind, Value: "stable"}, replacementStable); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(sourceNewKey, Object{Kind: IntegerKind, Value: int64(3)}); err != nil {
		t.Fatal(err)
	}

	before := destination.Entries()
	if err := destination.CopyFrom(source); err == nil {
		t.Fatal("CopyFrom succeeded although merged result exceeds destination capacity")
	}
	if !reflect.DeepEqual(destination.Entries(), before) {
		t.Fatalf("failed CopyFrom was not atomic: got %#v want %#v", destination.Entries(), before)
	}
	if destination.Len() != 2 || destination.Capacity() != 2 {
		t.Fatalf("destination len/capacity after failed CopyFrom = %d/%d, want 2/2", destination.Len(), destination.Capacity())
	}
	got, found, err := destination.Get(stableKey)
	if err != nil || !found || got.Value != int64(1) {
		t.Fatalf("failed CopyFrom partially replaced existing value: got %#v found=%v err=%v", got, found, err)
	}
	if _, found, err := destination.Get(sourceNewKey); err != nil || found {
		t.Fatalf("failed CopyFrom partially inserted new key: found=%v err=%v", found, err)
	}
}

func TestDictionaryCopyFromDeduplicatesEquivalentSourceEntriesDeterministically(t *testing.T) {
	destination, err := NewDictionary(4)
	if err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(Object{Kind: StringKind, Value: "destination"}, Object{Kind: IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}

	source, err := NewDictionary(4)
	if err != nil {
		t.Fatal(err)
	}
	// Simulate legacy/internal snapshots containing aliases that public Put
	// would already have coalesced. First occurrence owns the position and
	// canonical key; the last occurrence supplies the final value.
	source.entries = []Entry{
		{Key: Object{Kind: StringKind, Value: "get"}, Value: Object{Kind: IntegerKind, Value: int64(10)}},
		{Key: Object{Kind: IntegerKind, Value: int64(7)}, Value: Object{Kind: IntegerKind, Value: int64(70)}},
		{Key: Object{Kind: EncodedNameKind, Value: lexer.EncodedSystemName{Index: 75, Literal: true}}, Value: Object{Kind: IntegerKind, Value: int64(11)}},
		{Key: Object{Kind: RealKind, Value: float64(7)}, Value: Object{Kind: IntegerKind, Value: int64(71)}},
	}

	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom legacy duplicate source: %v", err)
	}
	if destination.Len() != 3 {
		t.Fatalf("Len after deduplication = %d, want 3", destination.Len())
	}
	entries := destination.Entries()
	if entries[0].Key.Value != "destination" || entries[1].Key.Kind != LiteralNameKind || entries[1].Key.Value != "get" || entries[2].Key.Kind != IntegerKind || entries[2].Key.Value != int64(7) {
		t.Fatalf("unexpected deterministic insertion order/canonical keys: %#v", entries)
	}
	if entries[1].Value.Value != int64(11) || entries[2].Value.Value != int64(71) {
		t.Fatalf("last equivalent source value did not win: %#v", entries)
	}
}

func TestDictionaryCopyFromEmptySourceAndEmptyDestination(t *testing.T) {
	emptyDestination, err := NewDictionary(0)
	if err != nil {
		t.Fatal(err)
	}
	emptySource, err := NewDictionary(0)
	if err != nil {
		t.Fatal(err)
	}
	if err := emptyDestination.CopyFrom(emptySource); err != nil {
		t.Fatalf("copy empty source to zero-capacity destination: %v", err)
	}
	if emptyDestination.Len() != 0 || len(emptyDestination.Entries()) != 0 {
		t.Fatalf("empty copy created entries: %#v", emptyDestination.Entries())
	}

	destination, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(Object{Kind: LiteralNameKind, Value: "keep"}, Object{Kind: IntegerKind, Value: int64(5)}); err != nil {
		t.Fatal(err)
	}
	before := destination.Entries()
	if err := destination.CopyFrom(emptySource); err != nil {
		t.Fatalf("copy empty source: %v", err)
	}
	if !reflect.DeepEqual(destination.Entries(), before) {
		t.Fatalf("copying empty source changed destination: got %#v want %#v", destination.Entries(), before)
	}

	source, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	if err := source.Put(Object{Kind: StringKind, Value: "from_source"}, Object{Kind: IntegerKind, Value: int64(8)}); err != nil {
		t.Fatal(err)
	}
	if err := emptyDestination.CopyFrom(source); err == nil {
		t.Fatal("copy non-empty source into zero-capacity destination succeeded")
	}
	if emptyDestination.Len() != 0 {
		t.Fatalf("failed copy into empty destination partially inserted entries: %#v", emptyDestination.Entries())
	}

	freshDestination, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	if err := freshDestination.CopyFrom(source); err != nil {
		t.Fatalf("copy into empty destination: %v", err)
	}
	if freshDestination.Len() != 1 {
		t.Fatalf("fresh destination Len = %d, want 1", freshDestination.Len())
	}
	got, found, err := freshDestination.Get(Object{Kind: LiteralNameKind, Value: "from_source"})
	if err != nil || !found || got.Value != int64(8) {
		t.Fatalf("copied value = %#v found=%v err=%v, want 8", got, found, err)
	}
}

func TestDictionaryEntriesSnapshotDoesNotMutateDictionary(t *testing.T) {
	dictionary, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	key := Object{Kind: StringKind, Value: "snapshot"}
	value := Object{Kind: IntegerKind, Value: int64(42)}
	if err := dictionary.Put(key, value); err != nil {
		t.Fatal(err)
	}

	snapshot := dictionary.Entries()
	snapshot[0].Key = Object{Kind: LiteralNameKind, Value: "changed"}
	snapshot[0].Value = Object{Kind: IntegerKind, Value: int64(99)}
	snapshot = append(snapshot, Entry{
		Key:   Object{Kind: LiteralNameKind, Value: "injected"},
		Value: Object{Kind: IntegerKind, Value: int64(100)},
	})

	if dictionary.Len() != 1 {
		t.Fatalf("mutating snapshot changed dictionary Len to %d", dictionary.Len())
	}
	got, found, err := dictionary.Get(key)
	if err != nil || !found || got.Value != int64(42) {
		t.Fatalf("mutating snapshot changed stored value: got %#v found=%v err=%v", got, found, err)
	}
	if _, found, err := dictionary.Get(Object{Kind: LiteralNameKind, Value: "changed"}); err != nil || found {
		t.Fatalf("mutating snapshot changed stored key: found=%v err=%v", found, err)
	}
	if _, found, err := dictionary.Get(Object{Kind: LiteralNameKind, Value: "injected"}); err != nil || found {
		t.Fatalf("appending to snapshot inserted key: found=%v err=%v", found, err)
	}
}

func TestDictionaryEntriesSnapshotPreservesCompositePayloadSharing(t *testing.T) {
	dictionary, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	key := Object{Kind: LiteralNameKind, Value: "array"}
	array := Object{Kind: ArrayKind, Children: []Object{
		{Kind: IntegerKind, Value: int64(1)},
	}}
	if err := dictionary.Put(key, array); err != nil {
		t.Fatal(err)
	}

	snapshot := dictionary.Entries()
	// The Entry slice is detached, but a composite Object's Children backing
	// storage remains shared. This is intentional shallow-copy behavior.
	snapshot[0].Value.Children[0].Value = int64(2)
	got, found, err := dictionary.Get(key)
	if err != nil || !found {
		t.Fatalf("Get composite value: found=%v err=%v", found, err)
	}
	if got.Children[0].Value != int64(2) {
		t.Fatalf("composite child mutation through snapshot was not shared: %#v", got.Children)
	}

	// Replacing the Object in the snapshot itself must not replace the entry.
	snapshot[0] = Entry{
		Key:   Object{Kind: LiteralNameKind, Value: "other"},
		Value: Object{Kind: IntegerKind, Value: int64(99)},
	}
	got, found, err = dictionary.Get(key)
	if err != nil || !found || got.Kind != ArrayKind {
		t.Fatalf("replacing snapshot entry changed dictionary entry: %#v found=%v err=%v", got, found, err)
	}
}

func TestDictionaryCopyFromPreservesCompositePayloadSharing(t *testing.T) {
	source, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	key := Object{Kind: LiteralNameKind, Value: "procedure"}
	procedure := Object{Kind: ProcedureKind, Children: []Object{
		{Kind: IntegerKind, Value: int64(10)},
	}}
	if err := source.Put(key, procedure); err != nil {
		t.Fatal(err)
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom composite value: %v", err)
	}

	// CopyFrom copies Object values shallowly; it does not clone the nested
	// composite payload. Mutations remain visible through either dictionary.
	source.entries[0].Value.Children[0].Value = int64(20)
	fromDestination, found, err := destination.Get(key)
	if err != nil || !found || fromDestination.Children[0].Value != int64(20) {
		t.Fatalf("source composite mutation not visible in destination: %#v found=%v err=%v", fromDestination, found, err)
	}

	fromDestination.Children[0].Value = int64(30)
	fromSource, found, err := source.Get(key)
	if err != nil || !found || fromSource.Children[0].Value != int64(30) {
		t.Fatalf("destination composite mutation not visible in source: %#v found=%v err=%v", fromSource, found, err)
	}
}

func TestDictionaryNestedDictionaryValuePreservesIdentity(t *testing.T) {
	inner, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	innerKey := Object{Kind: LiteralNameKind, Value: "inner"}
	if err := inner.Put(innerKey, Object{Kind: IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}

	outer, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	outerKey := Object{Kind: LiteralNameKind, Value: "nested"}
	if err := outer.Put(outerKey, Object{Kind: DictionaryKind, Value: inner}); err != nil {
		t.Fatal(err)
	}

	value, found, err := outer.Get(outerKey)
	if err != nil || !found {
		t.Fatalf("Get nested dictionary: found=%v err=%v", found, err)
	}
	gotInner, ok := value.Value.(*Dictionary)
	if !ok || gotInner != inner {
		t.Fatalf("nested dictionary identity = %p (%T), want original %p", gotInner, value.Value, inner)
	}

	if err := gotInner.Put(innerKey, Object{Kind: IntegerKind, Value: int64(2)}); err != nil {
		t.Fatalf("mutate nested dictionary through retrieved value: %v", err)
	}
	updated, found, err := inner.Get(innerKey)
	if err != nil || !found || updated.Value != int64(2) {
		t.Fatalf("nested mutation not visible through original dictionary: %#v found=%v err=%v", updated, found, err)
	}
}

func TestDictionaryCopyFromPreservesNestedDictionaryIdentity(t *testing.T) {
	nested, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	nestedKey := Object{Kind: LiteralNameKind, Value: "child"}
	if err := nested.Put(nestedKey, Object{Kind: IntegerKind, Value: int64(10)}); err != nil {
		t.Fatal(err)
	}

	source, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	outerKey := Object{Kind: LiteralNameKind, Value: "nested"}
	if err := source.Put(outerKey, Object{Kind: DictionaryKind, Value: nested}); err != nil {
		t.Fatal(err)
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom nested dictionary: %v", err)
	}

	sourceValue, sourceFound, sourceErr := source.Get(outerKey)
	destinationValue, destinationFound, destinationErr := destination.Get(outerKey)
	if sourceErr != nil || destinationErr != nil || !sourceFound || !destinationFound {
		t.Fatalf("Get nested values: source found=%v err=%v; destination found=%v err=%v", sourceFound, sourceErr, destinationFound, destinationErr)
	}
	sourceNested, sourceOK := sourceValue.Value.(*Dictionary)
	destinationNested, destinationOK := destinationValue.Value.(*Dictionary)
	if !sourceOK || !destinationOK || sourceNested != nested || destinationNested != nested || sourceNested != destinationNested {
		t.Fatalf("CopyFrom changed nested dictionary identity: source=%p destination=%p original=%p", sourceNested, destinationNested, nested)
	}

	if err := destinationNested.Put(nestedKey, Object{Kind: IntegerKind, Value: int64(20)}); err != nil {
		t.Fatalf("mutate nested dictionary through destination: %v", err)
	}
	updated, found, err := sourceNested.Get(nestedKey)
	if err != nil || !found || updated.Value != int64(20) {
		t.Fatalf("nested mutation through destination not visible in source: %#v found=%v err=%v", updated, found, err)
	}
}

func TestDictionaryDeleteRetainsExternalCompositeReferences(t *testing.T) {
	nested, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	nestedKey := Object{Kind: LiteralNameKind, Value: "still_alive"}
	if err := nested.Put(nestedKey, Object{Kind: BooleanKind, Value: true}); err != nil {
		t.Fatal(err)
	}

	outer, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	outerKey := Object{Kind: LiteralNameKind, Value: "nested"}
	if err := outer.Put(outerKey, Object{Kind: DictionaryKind, Value: nested}); err != nil {
		t.Fatal(err)
	}

	deleted, found, err := outer.Delete(outerKey)
	if err != nil || !found {
		t.Fatalf("Delete nested dictionary entry: found=%v err=%v", found, err)
	}
	deletedNested, ok := deleted.Value.(*Dictionary)
	if !ok || deletedNested != nested {
		t.Fatalf("Delete returned nested dictionary %p (%T), want original %p", deletedNested, deleted.Value, nested)
	}
	if outer.Len() != 0 {
		t.Fatalf("outer Len after Delete = %d, want 0", outer.Len())
	}

	if err := deletedNested.Put(Object{Kind: LiteralNameKind, Value: "after_delete"}, Object{Kind: IntegerKind, Value: int64(9)}); err != nil {
		t.Fatalf("external nested reference became unusable after Delete: %v", err)
	}
	got, found, err := nested.Get(Object{Kind: LiteralNameKind, Value: "after_delete"})
	if err != nil || !found || got.Value != int64(9) {
		t.Fatalf("nested dictionary mutation after Delete not retained: %#v found=%v err=%v", got, found, err)
	}
}

func TestDictionaryMultipleEntriesShareCompositeArrayPayload(t *testing.T) {
	dictionary, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	sharedChildren := []Object{{Kind: IntegerKind, Value: int64(1)}}
	firstKey := Object{Kind: LiteralNameKind, Value: "first"}
	secondKey := Object{Kind: LiteralNameKind, Value: "second"}
	if err := dictionary.Put(firstKey, Object{Kind: ArrayKind, Children: sharedChildren}); err != nil {
		t.Fatal(err)
	}
	if err := dictionary.Put(secondKey, Object{Kind: ArrayKind, Children: sharedChildren}); err != nil {
		t.Fatal(err)
	}

	first, found, err := dictionary.Get(firstKey)
	if err != nil || !found {
		t.Fatalf("Get first array: found=%v err=%v", found, err)
	}
	first.Children[0].Value = int64(2)
	second, found, err := dictionary.Get(secondKey)
	if err != nil || !found || second.Children[0].Value != int64(2) {
		t.Fatalf("second entry did not observe shared array payload: %#v found=%v err=%v", second, found, err)
	}
}

func TestDictionaryNestedProcedureArraySharingAcrossMultipleLevels(t *testing.T) {
	dictionary, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	key := Object{Kind: LiteralNameKind, Value: "program"}
	array := Object{Kind: ArrayKind, Children: []Object{
		{Kind: IntegerKind, Value: int64(3)},
	}}
	procedure := Object{Kind: ProcedureKind, Children: []Object{array}}
	if err := dictionary.Put(key, procedure); err != nil {
		t.Fatal(err)
	}

	snapshot := dictionary.Entries()
	snapshot[0].Value.Children[0].Children[0].Value = int64(33)
	got, found, err := dictionary.Get(key)
	if err != nil || !found {
		t.Fatalf("Get nested procedure: found=%v err=%v", found, err)
	}
	if got.Kind != ProcedureKind || len(got.Children) != 1 || got.Children[0].Kind != ArrayKind || got.Children[0].Children[0].Value != int64(33) {
		t.Fatalf("nested composite mutation was not shared across levels: %#v", got)
	}
}

func TestDictionaryReplacingAndDeletingCompositeValuesKeepsExternalReferences(t *testing.T) {
	dictionary, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	key := Object{Kind: LiteralNameKind, Value: "composite"}
	oldChildren := []Object{{Kind: IntegerKind, Value: int64(1)}}
	oldValue := Object{Kind: ArrayKind, Children: oldChildren}
	if err := dictionary.Put(key, oldValue); err != nil {
		t.Fatal(err)
	}

	externalSnapshot := dictionary.Entries()
	if err := dictionary.Put(key, Object{Kind: ProcedureKind, Children: []Object{
		{Kind: IntegerKind, Value: int64(9)},
	}}); err != nil {
		t.Fatalf("replace composite value: %v", err)
	}

	// Replacement changes the dictionary association, not previously copied
	// Object values that callers still hold.
	externalSnapshot[0].Value.Children[0].Value = int64(2)
	current, found, err := dictionary.Get(key)
	if err != nil || !found || current.Kind != ProcedureKind || current.Children[0].Value != int64(9) {
		t.Fatalf("mutating old external reference changed replacement: %#v found=%v err=%v", current, found, err)
	}
	if oldChildren[0].Value != int64(2) {
		t.Fatalf("old external composite reference unexpectedly became unusable: %#v", oldChildren)
	}

	deleted, found, err := dictionary.Delete(key)
	if err != nil || !found || deleted.Kind != ProcedureKind {
		t.Fatalf("Delete replacement value: %#v found=%v err=%v", deleted, found, err)
	}
	deleted.Children[0].Value = int64(10)
	if deleted.Children[0].Value != int64(10) || dictionary.Len() != 0 {
		t.Fatalf("deleted composite value did not remain externally usable: %#v len=%d", deleted, dictionary.Len())
	}
}

func TestDictionaryMutualCyclePreservesIdentityAndSharedMutation(t *testing.T) {
	left, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	right, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	leftKey := Object{Kind: LiteralNameKind, Value: "right"}
	rightKey := Object{Kind: LiteralNameKind, Value: "left"}
	stateKey := Object{Kind: LiteralNameKind, Value: "state"}

	if err := left.Put(leftKey, Object{Kind: DictionaryKind, Value: right}); err != nil {
		t.Fatal(err)
	}
	if err := right.Put(rightKey, Object{Kind: DictionaryKind, Value: left}); err != nil {
		t.Fatal(err)
	}
	if err := left.Put(stateKey, Object{Kind: IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}

	rightValue, found, err := left.Get(leftKey)
	if err != nil || !found {
		t.Fatalf("Get left -> right: found=%v err=%v", found, err)
	}
	gotRight, ok := rightValue.Value.(*Dictionary)
	if !ok || gotRight != right {
		t.Fatalf("left -> right identity = %p (%T), want %p", gotRight, rightValue.Value, right)
	}

	leftValue, found, err := gotRight.Get(rightKey)
	if err != nil || !found {
		t.Fatalf("Get right -> left: found=%v err=%v", found, err)
	}
	gotLeft, ok := leftValue.Value.(*Dictionary)
	if !ok || gotLeft != left {
		t.Fatalf("right -> left identity = %p (%T), want %p", gotLeft, leftValue.Value, left)
	}

	if err := gotLeft.Put(stateKey, Object{Kind: IntegerKind, Value: int64(2)}); err != nil {
		t.Fatal(err)
	}
	state, found, err := left.Get(stateKey)
	if err != nil || !found || state.Value != int64(2) {
		t.Fatalf("mutation through cyclic reference not visible at origin: %#v found=%v err=%v", state, found, err)
	}

	// Remove both graph edges so this test does not leave a cycle reachable
	// from local references longer than necessary.
	if _, found, err := left.Delete(leftKey); err != nil || !found {
		t.Fatalf("break left -> right edge: found=%v err=%v", found, err)
	}
	if _, found, err := right.Delete(rightKey); err != nil || !found {
		t.Fatalf("break right -> left edge: found=%v err=%v", found, err)
	}
}

func TestDictionaryCopyFromPreservesCyclicReferenceGraph(t *testing.T) {
	source, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	peer, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	sourceKey := Object{Kind: LiteralNameKind, Value: "peer"}
	peerKey := Object{Kind: LiteralNameKind, Value: "source"}
	stateKey := Object{Kind: LiteralNameKind, Value: "state"}
	if err := source.Put(sourceKey, Object{Kind: DictionaryKind, Value: peer}); err != nil {
		t.Fatal(err)
	}
	if err := peer.Put(peerKey, Object{Kind: DictionaryKind, Value: source}); err != nil {
		t.Fatal(err)
	}

	destination, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom cyclic source: %v", err)
	}

	copiedPeerValue, found, err := destination.Get(sourceKey)
	if err != nil || !found {
		t.Fatalf("Get copied peer: found=%v err=%v", found, err)
	}
	copiedPeer, ok := copiedPeerValue.Value.(*Dictionary)
	if !ok || copiedPeer != peer {
		t.Fatalf("CopyFrom changed peer identity: %p (%T), want %p", copiedPeer, copiedPeerValue.Value, peer)
	}
	backReference, found, err := copiedPeer.Get(peerKey)
	if err != nil || !found {
		t.Fatalf("Get peer back-reference: found=%v err=%v", found, err)
	}
	backToSource, ok := backReference.Value.(*Dictionary)
	if !ok || backToSource != source {
		t.Fatalf("peer back-reference identity = %p (%T), want original source %p", backToSource, backReference.Value, source)
	}

	if err := destination.Put(stateKey, Object{Kind: IntegerKind, Value: int64(42)}); err != nil {
		t.Fatal(err)
	}
	destinationValue, found, err := destination.Get(stateKey)
	if err != nil || !found || destinationValue.Value != int64(42) {
		t.Fatalf("destination mutation not retained: %#v found=%v err=%v", destinationValue, found, err)
	}
	if _, found, err := backToSource.Get(stateKey); err != nil || found {
		t.Fatalf("destination-only entry leaked through source back-reference: found=%v err=%v", found, err)
	}
	if _, found, err := peer.Delete(peerKey); err != nil || !found {
		t.Fatalf("break peer -> source edge: found=%v err=%v", found, err)
	}
	if _, found, err := source.Delete(sourceKey); err != nil || !found {
		t.Fatalf("break source -> peer edge: found=%v err=%v", found, err)
	}
}

func TestArrayAndProcedureCanRetainNestedDictionaryIdentity(t *testing.T) {
	nested, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	stateKey := Object{Kind: LiteralNameKind, Value: "state"}
	if err := nested.Put(stateKey, Object{Kind: IntegerKind, Value: int64(5)}); err != nil {
		t.Fatal(err)
	}

	array := Object{Kind: ArrayKind, Children: []Object{
		{Kind: DictionaryKind, Value: nested},
	}}
	procedure := Object{Kind: ProcedureKind, Children: []Object{array}}
	outer, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	outerKey := Object{Kind: LiteralNameKind, Value: "procedure"}
	if err := outer.Put(outerKey, procedure); err != nil {
		t.Fatal(err)
	}

	gotProcedure, found, err := outer.Get(outerKey)
	if err != nil || !found {
		t.Fatalf("Get procedure: found=%v err=%v", found, err)
	}
	gotNested, ok := gotProcedure.Children[0].Children[0].Value.(*Dictionary)
	if !ok || gotNested != nested {
		t.Fatalf("nested dictionary identity = %p (%T), want %p", gotNested, gotProcedure.Children[0].Children[0].Value, nested)
	}

	if err := gotNested.Put(stateKey, Object{Kind: IntegerKind, Value: int64(6)}); err != nil {
		t.Fatalf("mutate nested dictionary through Procedure -> Array: %v", err)
	}
	state, found, err := nested.Get(stateKey)
	if err != nil || !found || state.Value != int64(6) {
		t.Fatalf("mutation through Procedure -> Array -> Dictionary not shared: %#v found=%v err=%v", state, found, err)
	}
}

func TestDictionaryDirectSelfReferencePreservesIdentity(t *testing.T) {
	dictionary, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	selfKey := Object{Kind: LiteralNameKind, Value: "self"}
	stateKey := Object{Kind: LiteralNameKind, Value: "state"}
	if err := dictionary.Put(selfKey, Object{Kind: DictionaryKind, Value: dictionary}); err != nil {
		t.Fatal(err)
	}
	if err := dictionary.Put(stateKey, Object{Kind: IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}

	selfValue, found, err := dictionary.Get(selfKey)
	if err != nil || !found {
		t.Fatalf("Get self reference: found=%v err=%v", found, err)
	}
	self, ok := selfValue.Value.(*Dictionary)
	if !ok || self != dictionary {
		t.Fatalf("self reference = %p (%T), want %p", self, selfValue.Value, dictionary)
	}
	if err := self.Put(stateKey, Object{Kind: IntegerKind, Value: int64(7)}); err != nil {
		t.Fatal(err)
	}
	state, found, err := dictionary.Get(stateKey)
	if err != nil || !found || state.Value != int64(7) {
		t.Fatalf("self-reference mutation not visible: %#v found=%v err=%v", state, found, err)
	}
	if _, found, err := dictionary.Delete(selfKey); err != nil || !found {
		t.Fatalf("remove self-reference edge: found=%v err=%v", found, err)
	}
}

func TestDictionaryIndirectCycleAcrossThreeNodes(t *testing.T) {
	first, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	third, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	firstToSecond := Object{Kind: LiteralNameKind, Value: "next"}
	secondToThird := Object{Kind: LiteralNameKind, Value: "next"}
	thirdToFirst := Object{Kind: LiteralNameKind, Value: "next"}
	stateKey := Object{Kind: LiteralNameKind, Value: "state"}
	if err := first.Put(firstToSecond, Object{Kind: DictionaryKind, Value: second}); err != nil {
		t.Fatal(err)
	}
	if err := second.Put(secondToThird, Object{Kind: DictionaryKind, Value: third}); err != nil {
		t.Fatal(err)
	}
	if err := third.Put(thirdToFirst, Object{Kind: DictionaryKind, Value: first}); err != nil {
		t.Fatal(err)
	}
	if err := third.Put(stateKey, Object{Kind: BooleanKind, Value: false}); err != nil {
		t.Fatal(err)
	}

	next, found, err := first.Get(firstToSecond)
	if err != nil || !found {
		t.Fatalf("first -> second: found=%v err=%v", found, err)
	}
	secondRef, ok := next.Value.(*Dictionary)
	if !ok || secondRef != second {
		t.Fatalf("first -> second identity mismatch: %p (%T)", secondRef, next.Value)
	}
	next, found, err = secondRef.Get(secondToThird)
	if err != nil || !found {
		t.Fatalf("second -> third: found=%v err=%v", found, err)
	}
	thirdRef, ok := next.Value.(*Dictionary)
	if !ok || thirdRef != third {
		t.Fatalf("second -> third identity mismatch: %p (%T)", thirdRef, next.Value)
	}
	next, found, err = thirdRef.Get(thirdToFirst)
	if err != nil || !found {
		t.Fatalf("third -> first: found=%v err=%v", found, err)
	}
	firstRef, ok := next.Value.(*Dictionary)
	if !ok || firstRef != first {
		t.Fatalf("third -> first identity mismatch: %p (%T)", firstRef, next.Value)
	}

	if err := firstRef.Put(stateKey, Object{Kind: BooleanKind, Value: true}); err != nil {
		t.Fatal(err)
	}
	state, found, err := firstRef.Get(stateKey)
	if err != nil || !found || state.Value != true {
		t.Fatalf("three-node cycle mutation not visible through third -> first: %#v found=%v err=%v", state, found, err)
	}
	if _, found, err := first.Delete(firstToSecond); err != nil || !found {
		t.Fatalf("break first cycle edge: found=%v err=%v", found, err)
	}
	if _, found, err := second.Delete(secondToThird); err != nil || !found {
		t.Fatalf("break second cycle edge: found=%v err=%v", found, err)
	}
	if _, found, err := third.Delete(thirdToFirst); err != nil || !found {
		t.Fatalf("break third cycle edge: found=%v err=%v", found, err)
	}
}

func TestDictionaryCopyFromCyclicSourceCapacityFailureIsAtomic(t *testing.T) {
	source, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	peer, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	sourceCycleKey := Object{Kind: LiteralNameKind, Value: "peer"}
	peerCycleKey := Object{Kind: LiteralNameKind, Value: "source"}
	if err := source.Put(sourceCycleKey, Object{Kind: DictionaryKind, Value: peer}); err != nil {
		t.Fatal(err)
	}
	if err := peer.Put(peerCycleKey, Object{Kind: DictionaryKind, Value: source}); err != nil {
		t.Fatal(err)
	}

	destination, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	keptKey := Object{Kind: LiteralNameKind, Value: "kept"}
	if err := destination.Put(keptKey, Object{Kind: IntegerKind, Value: int64(11)}); err != nil {
		t.Fatal(err)
	}
	before := destination.Entries()
	if err := destination.CopyFrom(source); err == nil {
		t.Fatal("CopyFrom unexpectedly succeeded beyond destination capacity")
	}
	after := destination.Entries()
	if len(after) != len(before) || after[0].Key.Value != before[0].Key.Value || after[0].Value.Value != before[0].Value.Value {
		t.Fatalf("failed cyclic CopyFrom mutated destination: before=%#v after=%#v", before, after)
	}
	if source.Len() != 1 || peer.Len() != 1 {
		t.Fatalf("failed CopyFrom changed source cycle: source=%d peer=%d", source.Len(), peer.Len())
	}
	if _, found, err := source.Delete(sourceCycleKey); err != nil || !found {
		t.Fatalf("break source cycle edge: found=%v err=%v", found, err)
	}
	if _, found, err := peer.Delete(peerCycleKey); err != nil || !found {
		t.Fatalf("break peer cycle edge: found=%v err=%v", found, err)
	}
}

func TestMultipleDictionariesShareCycleAfterOuterReplacementAndDelete(t *testing.T) {
	root, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	peer, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	rootPeerKey := Object{Kind: LiteralNameKind, Value: "peer"}
	peerRootKey := Object{Kind: LiteralNameKind, Value: "root"}
	stateKey := Object{Kind: LiteralNameKind, Value: "state"}
	if err := root.Put(rootPeerKey, Object{Kind: DictionaryKind, Value: peer}); err != nil {
		t.Fatal(err)
	}
	if err := peer.Put(peerRootKey, Object{Kind: DictionaryKind, Value: root}); err != nil {
		t.Fatal(err)
	}

	firstOuter, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	secondOuter, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	firstKey := Object{Kind: LiteralNameKind, Value: "graph"}
	secondKey := Object{Kind: LiteralNameKind, Value: "graph"}
	if err := firstOuter.Put(firstKey, Object{Kind: DictionaryKind, Value: root}); err != nil {
		t.Fatal(err)
	}
	if err := secondOuter.Put(secondKey, Object{Kind: DictionaryKind, Value: root}); err != nil {
		t.Fatal(err)
	}

	if err := firstOuter.Put(firstKey, Object{Kind: IntegerKind, Value: int64(99)}); err != nil {
		t.Fatal(err)
	}
	if _, found, err := secondOuter.Delete(secondKey); err != nil || !found {
		t.Fatalf("delete second outer reference: found=%v err=%v", found, err)
	}
	if err := root.Put(stateKey, Object{Kind: IntegerKind, Value: int64(123)}); err != nil {
		t.Fatal(err)
	}
	back, found, err := peer.Get(peerRootKey)
	if err != nil || !found {
		t.Fatalf("Get peer -> root after outer changes: found=%v err=%v", found, err)
	}
	backRoot, ok := back.Value.(*Dictionary)
	if !ok || backRoot != root {
		t.Fatalf("cycle root identity changed: %p (%T), want %p", backRoot, back.Value, root)
	}
	state, found, err := backRoot.Get(stateKey)
	if err != nil || !found || state.Value != int64(123) {
		t.Fatalf("shared cycle became unusable after outer changes: %#v found=%v err=%v", state, found, err)
	}
	if _, found, err := root.Delete(rootPeerKey); err != nil || !found {
		t.Fatalf("break root -> peer edge: found=%v err=%v", found, err)
	}
	if _, found, err := peer.Delete(peerRootKey); err != nil || !found {
		t.Fatalf("break peer -> root edge: found=%v err=%v", found, err)
	}
}

func TestDictionaryCopyFromMutuallyReferencingSourceAndDestination(t *testing.T) {
	source, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	sourceToDestinationKey := Object{Kind: LiteralNameKind, Value: "destination"}
	destinationToSourceKey := Object{Kind: LiteralNameKind, Value: "source"}
	stateKey := Object{Kind: LiteralNameKind, Value: "state"}

	if err := source.Put(sourceToDestinationKey, Object{Kind: DictionaryKind, Value: destination}); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(destinationToSourceKey, Object{Kind: DictionaryKind, Value: source}); err != nil {
		t.Fatal(err)
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom mutually referencing dictionaries: %v", err)
	}

	copied, found, err := destination.Get(sourceToDestinationKey)
	if err != nil || !found {
		t.Fatalf("Get copied destination edge: found=%v err=%v", found, err)
	}
	self, ok := copied.Value.(*Dictionary)
	if !ok || self != destination {
		t.Fatalf("copied edge should point to destination itself: %p (%T), want %p", self, copied.Value, destination)
	}

	if err := self.Put(stateKey, Object{Kind: IntegerKind, Value: int64(17)}); err != nil {
		t.Fatal(err)
	}
	state, found, err := destination.Get(stateKey)
	if err != nil || !found || state.Value != int64(17) {
		t.Fatalf("self-reference created by CopyFrom did not retain identity: %#v found=%v err=%v", state, found, err)
	}
	if _, found, err := destination.Delete(sourceToDestinationKey); err != nil || !found {
		t.Fatalf("remove copied self-reference: found=%v err=%v", found, err)
	}
	if _, found, err := destination.Delete(destinationToSourceKey); err != nil || !found {
		t.Fatalf("remove original reverse reference: found=%v err=%v", found, err)
	}
	if _, found, err := source.Delete(sourceToDestinationKey); err != nil || !found {
		t.Fatalf("remove source -> destination reference: found=%v err=%v", found, err)
	}
}

func TestDictionaryCopyFromPreservesDestinationOrderWithCyclicValues(t *testing.T) {
	source, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	sourcePeer, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	sourceKey := Object{Kind: LiteralNameKind, Value: "shared"}
	sourcePeerKey := Object{Kind: LiteralNameKind, Value: "owner"}
	if err := source.Put(sourceKey, Object{Kind: DictionaryKind, Value: sourcePeer}); err != nil {
		t.Fatal(err)
	}
	if err := sourcePeer.Put(sourcePeerKey, Object{Kind: DictionaryKind, Value: source}); err != nil {
		t.Fatal(err)
	}

	destination, err := NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	destinationOnlyKey := Object{Kind: LiteralNameKind, Value: "local"}
	if err := destination.Put(sourceKey, Object{Kind: IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(destinationOnlyKey, Object{Kind: IntegerKind, Value: int64(2)}); err != nil {
		t.Fatal(err)
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom cyclic source: %v", err)
	}

	entries := destination.Entries()
	if len(entries) != 2 || entries[0].Key.Value != "shared" || entries[1].Key.Value != "local" {
		t.Fatalf("CopyFrom changed destination insertion order: %#v", entries)
	}
	shared, found, err := destination.Get(sourceKey)
	if err != nil || !found {
		t.Fatalf("Get shared cyclic value: found=%v err=%v", found, err)
	}
	gotPeer, ok := shared.Value.(*Dictionary)
	if !ok || gotPeer != sourcePeer {
		t.Fatalf("copied cyclic payload identity = %p (%T), want %p", gotPeer, shared.Value, sourcePeer)
	}
	back, found, err := gotPeer.Get(sourcePeerKey)
	if err != nil || !found {
		t.Fatalf("Get peer back edge: found=%v err=%v", found, err)
	}
	backSource, ok := back.Value.(*Dictionary)
	if !ok || backSource != source {
		t.Fatalf("peer back edge should retain source identity: %p (%T), want %p", backSource, back.Value, source)
	}

	if _, found, err := source.Delete(sourceKey); err != nil || !found {
		t.Fatalf("break source -> peer edge: found=%v err=%v", found, err)
	}
	if _, found, err := sourcePeer.Delete(sourcePeerKey); err != nil || !found {
		t.Fatalf("break peer -> source edge: found=%v err=%v", found, err)
	}
}

func TestDictionaryDeleteAndReinsertSameKeySeparatesOldAndNewReferences(t *testing.T) {
	dictionary, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	key := Object{Kind: LiteralNameKind, Value: "node"}
	oldNested, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	newNested, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	oldStateKey := Object{Kind: LiteralNameKind, Value: "old"}
	newStateKey := Object{Kind: LiteralNameKind, Value: "new"}
	if err := oldNested.Put(oldStateKey, Object{Kind: IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}
	if err := newNested.Put(newStateKey, Object{Kind: IntegerKind, Value: int64(2)}); err != nil {
		t.Fatal(err)
	}
	if err := dictionary.Put(key, Object{Kind: DictionaryKind, Value: oldNested}); err != nil {
		t.Fatal(err)
	}

	removed, found, err := dictionary.Delete(key)
	if err != nil || !found {
		t.Fatalf("Delete old nested value: found=%v err=%v", found, err)
	}
	if err := dictionary.Put(key, Object{Kind: DictionaryKind, Value: newNested}); err != nil {
		t.Fatalf("reinsert same key: %v", err)
	}

	current, found, err := dictionary.Get(key)
	if err != nil || !found {
		t.Fatalf("Get reinserted value: found=%v err=%v", found, err)
	}
	currentNested, ok := current.Value.(*Dictionary)
	if !ok || currentNested != newNested {
		t.Fatalf("reinserted identity = %p (%T), want new nested %p", currentNested, current.Value, newNested)
	}
	oldReference, ok := removed.Value.(*Dictionary)
	if !ok || oldReference != oldNested {
		t.Fatalf("deleted value identity = %p (%T), want old nested %p", oldReference, removed.Value, oldNested)
	}

	if err := oldReference.Put(oldStateKey, Object{Kind: IntegerKind, Value: int64(10)}); err != nil {
		t.Fatal(err)
	}
	if err := currentNested.Put(newStateKey, Object{Kind: IntegerKind, Value: int64(20)}); err != nil {
		t.Fatal(err)
	}
	oldState, found, err := oldNested.Get(oldStateKey)
	if err != nil || !found || oldState.Value != int64(10) {
		t.Fatalf("old reference mutation missing: %#v found=%v err=%v", oldState, found, err)
	}
	newState, found, err := currentNested.Get(newStateKey)
	if err != nil || !found || newState.Value != int64(20) {
		t.Fatalf("new reference mutation missing: %#v found=%v err=%v", newState, found, err)
	}
	if oldNested == newNested {
		t.Fatal("old and new nested dictionaries unexpectedly alias")
	}
}

func TestDictionaryMixedArrayProcedureCycleRetainsNestedIdentity(t *testing.T) {
	root, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	peer, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	rootKey := Object{Kind: LiteralNameKind, Value: "program"}
	peerKey := Object{Kind: LiteralNameKind, Value: "root"}
	stateKey := Object{Kind: LiteralNameKind, Value: "state"}

	array := Object{Kind: ArrayKind, Children: []Object{
		{Kind: DictionaryKind, Value: peer},
	}}
	procedure := Object{Kind: ProcedureKind, Children: []Object{array}}
	if err := root.Put(rootKey, procedure); err != nil {
		t.Fatal(err)
	}
	if err := peer.Put(peerKey, Object{Kind: DictionaryKind, Value: root}); err != nil {
		t.Fatal(err)
	}

	gotProcedure, found, err := root.Get(rootKey)
	if err != nil || !found {
		t.Fatalf("Get procedure: found=%v err=%v", found, err)
	}
	gotPeer, ok := gotProcedure.Children[0].Children[0].Value.(*Dictionary)
	if !ok || gotPeer != peer {
		t.Fatalf("Procedure -> Array -> Dictionary identity = %p (%T), want %p", gotPeer, gotProcedure.Children[0].Children[0].Value, peer)
	}
	back, found, err := gotPeer.Get(peerKey)
	if err != nil || !found {
		t.Fatalf("Get peer -> root: found=%v err=%v", found, err)
	}
	backRoot, ok := back.Value.(*Dictionary)
	if !ok || backRoot != root {
		t.Fatalf("peer back-reference identity = %p (%T), want %p", backRoot, back.Value, root)
	}
	if err := backRoot.Put(stateKey, Object{Kind: BooleanKind, Value: true}); err != nil {
		t.Fatal(err)
	}
	state, found, err := root.Get(stateKey)
	if err != nil || !found || state.Value != true {
		t.Fatalf("mixed cycle mutation not visible: %#v found=%v err=%v", state, found, err)
	}

	if _, found, err := root.Delete(rootKey); err != nil || !found {
		t.Fatalf("remove procedure edge: found=%v err=%v", found, err)
	}
	if _, found, err := peer.Delete(peerKey); err != nil || !found {
		t.Fatalf("break mixed cycle edge: found=%v err=%v", found, err)
	}
}

func TestDictionaryDeleteCompactsEntriesAndClearsVacatedSlots(t *testing.T) {
	dictionary, err := NewDictionary(4)
	if err != nil {
		t.Fatalf("NewDictionary: %v", err)
	}

	firstKey := Object{Kind: LiteralNameKind, Value: "first"}
	middleKey := Object{Kind: LiteralNameKind, Value: "middle"}
	thirdKey := Object{Kind: LiteralNameKind, Value: "third"}
	lastKey := Object{Kind: LiteralNameKind, Value: "last"}

	nested, err := NewDictionary(1)
	if err != nil {
		t.Fatalf("NewDictionary nested: %v", err)
	}
	if err := nested.Put(Object{Kind: LiteralNameKind, Value: "payload"}, Object{Kind: IntegerKind, Value: int64(9)}); err != nil {
		t.Fatal(err)
	}
	middleValue := Object{Kind: DictionaryKind, Value: nested}
	values := []Entry{
		{Key: firstKey, Value: Object{Kind: IntegerKind, Value: int64(1)}},
		{Key: middleKey, Value: middleValue},
		{Key: thirdKey, Value: Object{Kind: StringKind, Value: "third"}},
		{Key: lastKey, Value: Object{Kind: BooleanKind, Value: true}},
	}
	for _, entry := range values {
		if err := dictionary.Put(entry.Key, entry.Value); err != nil {
			t.Fatalf("Put %v: %v", entry.Key.Value, err)
		}
	}

	removed, found, err := dictionary.Delete(middleKey)
	if err != nil || !found {
		t.Fatalf("Delete middle: found=%v err=%v", found, err)
	}
	removedDictionary, ok := removed.Value.(*Dictionary)
	if !ok || removedDictionary != nested {
		t.Fatalf("removed composite identity = %p (%T), want %p", removedDictionary, removed.Value, nested)
	}
	entries := dictionary.Entries()
	if len(entries) != 3 || entries[0].Key.Value != "first" || entries[1].Key.Value != "third" || entries[2].Key.Value != "last" {
		t.Fatalf("entries after middle delete = %#v", entries)
	}
	if got := dictionary.entries[:cap(dictionary.entries)][len(dictionary.entries)]; !reflect.DeepEqual(got, Entry{}) {
		t.Fatalf("vacated middle-delete slot = %#v, want zero Entry", got)
	}

	if _, found, err := dictionary.Delete(firstKey); err != nil || !found {
		t.Fatalf("Delete first: found=%v err=%v", found, err)
	}
	if got := dictionary.entries[:cap(dictionary.entries)][len(dictionary.entries)]; !reflect.DeepEqual(got, Entry{}) {
		t.Fatalf("vacated first-delete slot = %#v, want zero Entry", got)
	}
	if _, found, err := dictionary.Delete(lastKey); err != nil || !found {
		t.Fatalf("Delete last: found=%v err=%v", found, err)
	}
	if got := dictionary.entries[:cap(dictionary.entries)][len(dictionary.entries)]; !reflect.DeepEqual(got, Entry{}) {
		t.Fatalf("vacated last-delete slot = %#v, want zero Entry", got)
	}

	replacement := Object{Kind: NullKind}
	if err := dictionary.Put(middleKey, replacement); err != nil {
		t.Fatalf("reinsert deleted key: %v", err)
	}
	entries = dictionary.Entries()
	if len(entries) != 2 || entries[0].Key.Value != "third" || entries[1].Key.Value != "middle" {
		t.Fatalf("entries after reinsertion = %#v, want third then middle", entries)
	}
	if got := dictionary.entries[:cap(dictionary.entries)][len(dictionary.entries)]; !reflect.DeepEqual(got, Entry{}) {
		t.Fatalf("vacated slot after reinsertion = %#v, want zero Entry", got)
	}
}

func TestDictionaryDeleteRejectedAndMissingRequestsAreAtomic(t *testing.T) {
	dictionary, err := NewDictionary(4)
	if err != nil {
		t.Fatalf("NewDictionary: %v", err)
	}
	keys := []Object{
		{Kind: LiteralNameKind, Value: "first"},
		{Kind: IntegerKind, Value: int64(2)},
	}
	for index, key := range keys {
		if err := dictionary.Put(key, Object{Kind: IntegerKind, Value: int64(index + 10)}); err != nil {
			t.Fatalf("Put key %d: %v", index, err)
		}
	}

	assertUnchanged := func(label string, before []Entry, beforeLen, beforeCap int) {
		t.Helper()
		if !reflect.DeepEqual(dictionary.entries, before[:beforeLen]) {
			t.Errorf("%s changed entries: got %#v want %#v", label, dictionary.entries, before[:beforeLen])
		}
		if len(dictionary.entries) != beforeLen || cap(dictionary.entries) != beforeCap {
			t.Errorf("%s changed len/cap: got %d/%d want %d/%d", label, len(dictionary.entries), cap(dictionary.entries), beforeLen, beforeCap)
		}
		if !reflect.DeepEqual(dictionary.entries[:cap(dictionary.entries)], before[:cap(before)]) {
			t.Errorf("%s changed backing storage: got %#v want %#v", label, dictionary.entries[:cap(dictionary.entries)], before[:cap(before)])
		}
	}

	before := make([]Entry, cap(dictionary.entries))
	copy(before, dictionary.entries[:cap(dictionary.entries)])
	beforeLen, beforeCap := len(dictionary.entries), cap(dictionary.entries)
	missing, found, err := dictionary.Delete(Object{Kind: LiteralNameKind, Value: "missing"})
	if err != nil || found || !reflect.DeepEqual(missing, Object{}) {
		t.Fatalf("Delete missing = %#v, found=%v, err=%v; want zero Object, false, nil", missing, found, err)
	}
	assertUnchanged("missing-key Delete", before, beforeLen, beforeCap)

	invalidKeys := []struct {
		name string
		key  Object
	}{
		{name: "malformed-integer", key: Object{Kind: IntegerKind, Value: int(2)}},
		{name: "nan", key: Object{Kind: RealKind, Value: math.NaN()}},
		{name: "null", key: Object{Kind: NullKind}},
	}
	for _, test := range invalidKeys {
		t.Run(test.name, func(t *testing.T) {
			before = make([]Entry, cap(dictionary.entries))
			copy(before, dictionary.entries[:cap(dictionary.entries)])
			beforeLen, beforeCap = len(dictionary.entries), cap(dictionary.entries)
			if _, found, err := dictionary.Delete(test.key); err == nil || found {
				t.Fatalf("Delete invalid key found=%v err=%v; want error and found=false", found, err)
			}
			assertUnchanged("invalid-key Delete", before, beforeLen, beforeCap)
		})
	}

	for _, mode := range []Access{ReadOnly, ExecuteOnly, NoAccess} {
		t.Run(fmt.Sprintf("access-%d", mode), func(t *testing.T) {
			if err := dictionary.SetAccess(ReadWrite); err != nil {
				t.Fatal(err)
			}
			if err := dictionary.SetAccess(mode); err != nil {
				t.Fatal(err)
			}
			before = append(before[:0], dictionary.entries[:cap(dictionary.entries)]...)
			beforeLen, beforeCap = len(dictionary.entries), cap(dictionary.entries)
			if _, found, err := dictionary.Delete(keys[0]); err == nil || found {
				t.Fatalf("Delete in access mode %d found=%v err=%v; want error and found=false", mode, found, err)
			}
			assertUnchanged("access-denied Delete", before, beforeLen, beforeCap)
			// Each access mode is monotonic; use a fresh dictionary for the next case.
			dictionary, err = NewDictionary(4)
			if err != nil {
				t.Fatal(err)
			}
			for index, key := range keys {
				if err := dictionary.Put(key, Object{Kind: IntegerKind, Value: int64(index + 10)}); err != nil {
					t.Fatal(err)
				}
			}
		})
	}
}

func TestDictionaryDeleteKeepsAdjacentIntegerAndRealKeysDistinct(t *testing.T) {
	integerKey := Object{Kind: IntegerKind, Value: int64((1 << 53) + 1)}
	realKey := Object{Kind: RealKind, Value: float64(1 << 53)}
	integerValue := Object{Kind: StringKind, Value: "integer"}
	realValue := Object{Kind: StringKind, Value: "real"}

	dictionary, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	if err := dictionary.Put(integerKey, integerValue); err != nil {
		t.Fatalf("Put adjacent integer key: %v", err)
	}
	if err := dictionary.Put(realKey, realValue); err != nil {
		t.Fatalf("Put rounded real key: %v", err)
	}
	if dictionary.Len() != 2 {
		t.Fatalf("Len with adjacent integer/real keys = %d, want 2", dictionary.Len())
	}

	deleted, found, err := dictionary.Delete(realKey)
	if err != nil || !found || deleted.Value != "real" {
		t.Fatalf("Delete(real) = %#v found=%v err=%v, want real value", deleted, found, err)
	}
	got, found, err := dictionary.Get(integerKey)
	if err != nil || !found || got.Value != "integer" {
		t.Fatalf("adjacent integer after Delete(real) = %#v found=%v err=%v", got, found, err)
	}
	if _, found, err := dictionary.Get(realKey); err != nil || found {
		t.Fatalf("real key after Delete(real) found=%v err=%v, want absent", found, err)
	}

	// A real lookup/deletion must not alias the adjacent integer even when the
	// real key is absent from the dictionary.
	before := dictionary.Entries()
	if deleted, found, err := dictionary.Delete(realKey); err != nil || found || !reflect.DeepEqual(deleted, Object{}) {
		t.Fatalf("Delete(absent real alias) = %#v found=%v err=%v, want zero,false,nil", deleted, found, err)
	}
	if !reflect.DeepEqual(dictionary.Entries(), before) {
		t.Fatalf("absent real deletion changed entries: got %#v want %#v", dictionary.Entries(), before)
	}

	if err := dictionary.Put(realKey, realValue); err != nil {
		t.Fatalf("reinsert real key: %v", err)
	}
	deleted, found, err = dictionary.Delete(integerKey)
	if err != nil || !found || deleted.Value != "integer" {
		t.Fatalf("Delete(integer) = %#v found=%v err=%v, want integer value", deleted, found, err)
	}
	got, found, err = dictionary.Get(realKey)
	if err != nil || !found || got.Value != "real" {
		t.Fatalf("real key after Delete(integer) = %#v found=%v err=%v", got, found, err)
	}
	if dictionary.Len() != 1 {
		t.Fatalf("Len after deleting adjacent integer = %d, want 1", dictionary.Len())
	}
}

func TestDictionaryDeleteNegativeNumericBoundariesRemainDistinct(t *testing.T) {
	tests := []struct {
		name       string
		integerKey int64
		realKey    float64
	}{
		{name: "adjacent negative integer below mantissa boundary", integerKey: -((1 << 53) + 1), realKey: -float64(1 << 53)},
		{name: "negative fractional real", integerKey: -1, realKey: -1.5},
		{name: "positive infinity", integerKey: 0, realKey: math.Inf(1)},
		{name: "negative infinity", integerKey: 0, realKey: math.Inf(-1)},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			integerKey := Object{Kind: IntegerKind, Value: test.integerKey}
			realKey := Object{Kind: RealKind, Value: test.realKey}
			integerValue := Object{Kind: StringKind, Value: "integer"}
			realValue := Object{Kind: StringKind, Value: "real"}
			dictionary, err := NewDictionary(2)
			if err != nil {
				t.Fatal(err)
			}
			if err := dictionary.Put(integerKey, integerValue); err != nil {
				t.Fatalf("Put integer key: %v", err)
			}
			if err := dictionary.Put(realKey, realValue); err != nil {
				t.Fatalf("Put real key: %v", err)
			}
			if dictionary.Len() != 2 {
				t.Fatalf("Len = %d, want 2 distinct keys", dictionary.Len())
			}

			deleted, found, err := dictionary.Delete(realKey)
			if err != nil || !found || deleted.Value != "real" {
				t.Fatalf("Delete(real) = %#v found=%v err=%v", deleted, found, err)
			}
			got, found, err := dictionary.Get(integerKey)
			if err != nil || !found || got.Value != "integer" {
				t.Fatalf("integer after Delete(real) = %#v found=%v err=%v", got, found, err)
			}

			if err := dictionary.Put(realKey, realValue); err != nil {
				t.Fatalf("reinsert real key: %v", err)
			}
			deleted, found, err = dictionary.Delete(integerKey)
			if err != nil || !found || deleted.Value != "integer" {
				t.Fatalf("Delete(integer) = %#v found=%v err=%v", deleted, found, err)
			}
			got, found, err = dictionary.Get(realKey)
			if err != nil || !found || got.Value != "real" {
				t.Fatalf("real after Delete(integer) = %#v found=%v err=%v", got, found, err)
			}
			if dictionary.Len() != 1 {
				t.Fatalf("Len after deleting integer = %d, want 1", dictionary.Len())
			}
		})
	}

	t.Run("minimum int64 and negative 2^63 are aliases", func(t *testing.T) {
		integerKey := Object{Kind: IntegerKind, Value: int64(math.MinInt64)}
		realKey := Object{Kind: RealKind, Value: -0x1p63}
		dictionary, err := NewDictionary(1)
		if err != nil {
			t.Fatal(err)
		}
		if err := dictionary.Put(integerKey, Object{Kind: StringKind, Value: "integer"}); err != nil {
			t.Fatal(err)
		}
		if err := dictionary.Put(realKey, Object{Kind: StringKind, Value: "real"}); err != nil {
			t.Fatal(err)
		}
		if dictionary.Len() != 1 {
			t.Fatalf("Len after exact MinInt64 alias replacement = %d, want 1", dictionary.Len())
		}
		deleted, found, err := dictionary.Delete(realKey)
		if err != nil || !found || deleted.Value != "real" || dictionary.Len() != 0 {
			t.Fatalf("Delete(-2^63) = %#v found=%v err=%v len=%d", deleted, found, err, dictionary.Len())
		}
	})
}

func TestDictionaryDeleteUsesCanonicalSignedZeroAliases(t *testing.T) {
	tests := []struct {
		name      string
		insertKey Object
		deleteKey Object
	}{
		{
			name:      "positive real zero deleted by negative real zero",
			insertKey: Object{Kind: RealKind, Value: float64(0)},
			deleteKey: Object{Kind: RealKind, Value: math.Copysign(0, -1)},
		},
		{
			name:      "negative real zero deleted by positive real zero",
			insertKey: Object{Kind: RealKind, Value: math.Copysign(0, -1)},
			deleteKey: Object{Kind: RealKind, Value: float64(0)},
		},
		{
			name:      "integer zero deleted by negative real zero",
			insertKey: Object{Kind: IntegerKind, Value: int64(0)},
			deleteKey: Object{Kind: RealKind, Value: math.Copysign(0, -1)},
		},
		{
			name:      "negative real zero deleted by integer zero",
			insertKey: Object{Kind: RealKind, Value: math.Copysign(0, -1)},
			deleteKey: Object{Kind: IntegerKind, Value: int64(0)},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			dictionary, err := NewDictionary(1)
			if err != nil {
				t.Fatal(err)
			}
			if err := dictionary.Put(test.insertKey, Object{Kind: StringKind, Value: "zero"}); err != nil {
				t.Fatal(err)
			}
			if err := dictionary.Put(test.deleteKey, Object{Kind: StringKind, Value: "replacement"}); err != nil {
				t.Fatalf("Put numeric zero alias: %v", err)
			}
			if dictionary.Len() != 1 {
				t.Fatalf("Len after alias replacement = %d, want 1", dictionary.Len())
			}
			deleted, found, err := dictionary.Delete(test.deleteKey)
			if err != nil || !found || deleted.Value != "replacement" || dictionary.Len() != 0 {
				t.Fatalf("Delete(alias) = %#v found=%v err=%v len=%d", deleted, found, err, dictionary.Len())
			}
		})
	}

	t.Run("interleaved entries preserve order across delete and reinsert", func(t *testing.T) {
		dictionary, err := NewDictionary(4)
		if err != nil {
			t.Fatal(err)
		}
		beforeKey := Object{Kind: LiteralNameKind, Value: "before"}
		integerZero := Object{Kind: IntegerKind, Value: int64(0)}
		middleKey := Object{Kind: LiteralNameKind, Value: "middle"}
		negativeZero := Object{Kind: RealKind, Value: math.Copysign(0, -1)}
		afterKey := Object{Kind: LiteralNameKind, Value: "after"}
		for _, entry := range []Entry{
			{Key: beforeKey, Value: Object{Kind: StringKind, Value: "before-value"}},
			{Key: integerZero, Value: Object{Kind: StringKind, Value: "old-zero"}},
			{Key: middleKey, Value: Object{Kind: StringKind, Value: "middle-value"}},
			{Key: afterKey, Value: Object{Kind: StringKind, Value: "after-value"}},
		} {
			if err := dictionary.Put(entry.Key, entry.Value); err != nil {
				t.Fatal(err)
			}
		}
		if err := dictionary.Put(negativeZero, Object{Kind: StringKind, Value: "new-zero"}); err != nil {
			t.Fatalf("replace zero through signed alias: %v", err)
		}
		deleted, found, err := dictionary.Delete(Object{Kind: RealKind, Value: float64(0)})
		if err != nil || !found || deleted.Value != "new-zero" {
			t.Fatalf("Delete(positive real zero) = %#v found=%v err=%v", deleted, found, err)
		}
		wantAfterDelete := []Entry{
			{Key: beforeKey, Value: Object{Kind: StringKind, Value: "before-value"}},
			{Key: middleKey, Value: Object{Kind: StringKind, Value: "middle-value"}},
			{Key: afterKey, Value: Object{Kind: StringKind, Value: "after-value"}},
		}
		if got := dictionary.Entries(); !reflect.DeepEqual(got, wantAfterDelete) {
			t.Fatalf("Entries after zero deletion = %#v, want %#v", got, wantAfterDelete)
		}

		if err := dictionary.Put(Object{Kind: RealKind, Value: float64(0)}, Object{Kind: StringKind, Value: "reinserted-zero"}); err != nil {
			t.Fatalf("reinsert positive real zero: %v", err)
		}
		deleted, found, err = dictionary.Delete(negativeZero)
		if err != nil || !found || deleted.Value != "reinserted-zero" {
			t.Fatalf("Delete(negative real zero) after reinsertion = %#v found=%v err=%v", deleted, found, err)
		}
		if got := dictionary.Entries(); !reflect.DeepEqual(got, wantAfterDelete) {
			t.Fatalf("Entries after second zero deletion = %#v, want %#v", got, wantAfterDelete)
		}
	})

	t.Run("missing signed zero aliases preserve snapshot", func(t *testing.T) {
		dictionary, err := NewDictionary(1)
		if err != nil {
			t.Fatal(err)
		}
		key := Object{Kind: LiteralNameKind, Value: "kept"}
		value := Object{Kind: StringKind, Value: "value"}
		if err := dictionary.Put(key, value); err != nil {
			t.Fatal(err)
		}
		before := dictionary.Entries()
		for _, missingKey := range []Object{
			{Kind: IntegerKind, Value: int64(0)},
			{Kind: RealKind, Value: float64(0)},
			{Kind: RealKind, Value: math.Copysign(0, -1)},
		} {
			deleted, found, err := dictionary.Delete(missingKey)
			if err != nil || found || !reflect.DeepEqual(deleted, Object{}) {
				t.Fatalf("Delete(absent zero alias) = %#v found=%v err=%v", deleted, found, err)
			}
			if got := dictionary.Entries(); !reflect.DeepEqual(got, before) {
				t.Fatalf("absent zero deletion changed entries: got %#v want %#v", got, before)
			}
		}
	})
}

func TestDictionaryDeleteAfterInterleavedNumericAliasUpdates(t *testing.T) {
	dictionary, err := NewDictionary(8)
	if err != nil {
		t.Fatal(err)
	}
	integerSeven := Object{Kind: IntegerKind, Value: int64(7)}
	realSeven := Object{Kind: RealKind, Value: float64(7)}
	integerMinusNine := Object{Kind: IntegerKind, Value: int64(-9)}
	realMinusNine := Object{Kind: RealKind, Value: float64(-9)}
	adjacentInteger := Object{Kind: IntegerKind, Value: int64((1 << 53) + 1)}
	roundedReal := Object{Kind: RealKind, Value: float64(1 << 53)}
	nameA := Object{Kind: LiteralNameKind, Value: "a"}
	nameB := Object{Kind: LiteralNameKind, Value: "b"}

	put := func(key Object, value string) {
		t.Helper()
		if err := dictionary.Put(key, Object{Kind: StringKind, Value: value}); err != nil {
			t.Fatalf("Put(%#v): %v", key, err)
		}
	}
	assertValue := func(label string, key Object, want string) {
		t.Helper()
		got, found, err := dictionary.Get(key)
		if err != nil || !found || got.Value != want {
			t.Fatalf("%s Get(%#v) = %#v found=%v err=%v, want %q", label, key, got, found, err, want)
		}
	}

	put(integerSeven, "seven-first")
	put(nameA, "a-value")
	put(realSeven, "seven-replaced")
	put(integerMinusNine, "minus-nine-first")
	put(nameB, "b-value")
	put(realMinusNine, "minus-nine-replaced")
	put(adjacentInteger, "adjacent-integer")
	put(roundedReal, "rounded-real")

	if dictionary.Len() != 6 {
		t.Fatalf("Len after alias replacements and distinct boundary inserts = %d, want 6", dictionary.Len())
	}
	assertValue("positive alias via Integer", integerSeven, "seven-replaced")
	assertValue("positive alias via Real", realSeven, "seven-replaced")
	assertValue("negative alias via Integer", integerMinusNine, "minus-nine-replaced")
	assertValue("negative alias via Real", realMinusNine, "minus-nine-replaced")

	wantInitial := []Entry{
		{Key: integerSeven, Value: Object{Kind: StringKind, Value: "seven-replaced"}},
		{Key: nameA, Value: Object{Kind: StringKind, Value: "a-value"}},
		{Key: integerMinusNine, Value: Object{Kind: StringKind, Value: "minus-nine-replaced"}},
		{Key: nameB, Value: Object{Kind: StringKind, Value: "b-value"}},
		{Key: adjacentInteger, Value: Object{Kind: StringKind, Value: "adjacent-integer"}},
		{Key: roundedReal, Value: Object{Kind: StringKind, Value: "rounded-real"}},
	}
	if got := dictionary.Entries(); !reflect.DeepEqual(got, wantInitial) {
		t.Fatalf("Entries after alias replacements = %#v, want %#v", got, wantInitial)
	}

	deleted, found, err := dictionary.Delete(realSeven)
	if err != nil || !found || deleted.Value != "seven-replaced" {
		t.Fatalf("Delete(Real 7) = %#v found=%v err=%v", deleted, found, err)
	}
	deleted, found, err = dictionary.Delete(integerMinusNine)
	if err != nil || !found || deleted.Value != "minus-nine-replaced" {
		t.Fatalf("Delete(Integer -9) = %#v found=%v err=%v", deleted, found, err)
	}
	wantSurvivors := []Entry{
		{Key: nameA, Value: Object{Kind: StringKind, Value: "a-value"}},
		{Key: nameB, Value: Object{Kind: StringKind, Value: "b-value"}},
		{Key: adjacentInteger, Value: Object{Kind: StringKind, Value: "adjacent-integer"}},
		{Key: roundedReal, Value: Object{Kind: StringKind, Value: "rounded-real"}},
	}
	if got := dictionary.Entries(); !reflect.DeepEqual(got, wantSurvivors) {
		t.Fatalf("Entries after deleting aliases = %#v, want %#v", got, wantSurvivors)
	}
	assertValue("adjacent Integer survives alias deletes", adjacentInteger, "adjacent-integer")
	assertValue("rounded Real survives alias deletes", roundedReal, "rounded-real")

	put(realSeven, "seven-reinserted")
	assertValue("reinserted alias via Integer", integerSeven, "seven-reinserted")
	assertValue("reinserted alias via Real", realSeven, "seven-reinserted")
	wantReinserted := append(append([]Entry(nil), wantSurvivors...),
		Entry{Key: realSeven, Value: Object{Kind: StringKind, Value: "seven-reinserted"}},
	)
	if got := dictionary.Entries(); !reflect.DeepEqual(got, wantReinserted) {
		t.Fatalf("Entries after alias reinsertion = %#v, want %#v", got, wantReinserted)
	}

	deleted, found, err = dictionary.Delete(roundedReal)
	if err != nil || !found || deleted.Value != "rounded-real" {
		t.Fatalf("Delete(rounded Real) = %#v found=%v err=%v", deleted, found, err)
	}
	assertValue("adjacent Integer after rounded Real deletion", adjacentInteger, "adjacent-integer")
	if got := dictionary.Entries(); !reflect.DeepEqual(got, []Entry{
		{Key: nameA, Value: Object{Kind: StringKind, Value: "a-value"}},
		{Key: nameB, Value: Object{Kind: StringKind, Value: "b-value"}},
		{Key: adjacentInteger, Value: Object{Kind: StringKind, Value: "adjacent-integer"}},
		{Key: realSeven, Value: Object{Kind: StringKind, Value: "seven-reinserted"}},
	}) {
		t.Fatalf("Entries after deleting rounded Real = %#v", got)
	}
}

func TestDictionaryDeleteNumericAliasesPreservesCapacityAndBackingStorage(t *testing.T) {
	dictionary, err := NewDictionary(5)
	if err != nil {
		t.Fatal(err)
	}
	first := Object{Kind: IntegerKind, Value: int64(10)}
	middle := Object{Kind: IntegerKind, Value: int64(20)}
	last := Object{Kind: IntegerKind, Value: int64(30)}
	nameA := Object{Kind: LiteralNameKind, Value: "a"}
	nameB := Object{Kind: LiteralNameKind, Value: "b"}
	realFirst := Object{Kind: RealKind, Value: float64(10)}
	realMiddle := Object{Kind: RealKind, Value: float64(20)}
	realLast := Object{Kind: RealKind, Value: float64(30)}
	put := func(key Object, value string) {
		t.Helper()
		if err := dictionary.Put(key, Object{Kind: StringKind, Value: value}); err != nil {
			t.Fatalf("Put(%#v): %v", key, err)
		}
	}
	backingCapacity := 0
	assertEntries := func(label string, want []Entry) {
		t.Helper()
		if got := dictionary.Entries(); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s entries = %#v, want %#v", label, got, want)
		}
		if dictionary.Capacity() != 5 || cap(dictionary.entries) != backingCapacity {
			t.Fatalf("%s logical/backing capacity = %d/%d, want 5/%d", label, dictionary.Capacity(), cap(dictionary.entries), backingCapacity)
		}
	}
	assertBacking := func(label string, backing []Entry) {
		t.Helper()
		if len(backing) == 0 || len(dictionary.entries) == 0 || &backing[0] != &dictionary.entries[0] {
			t.Fatalf("%s changed backing array", label)
		}
	}
	value := func(key Object, want string) {
		t.Helper()
		got, found, err := dictionary.Get(key)
		if err != nil || !found || got.Value != want {
			t.Fatalf("Get(%#v) = %#v found=%v err=%v, want %q", key, got, found, err, want)
		}
	}

	put(first, "first")
	put(nameA, "a")
	put(middle, "middle")
	put(nameB, "b")
	put(last, "last")
	backingCapacity = cap(dictionary.entries)
	if dictionary.Len() != dictionary.Capacity() {
		t.Fatalf("precondition len/cap = %d/%d, want full capacity", dictionary.Len(), dictionary.Capacity())
	}
	backing := dictionary.entries

	deleted, found, err := dictionary.Delete(realFirst)
	if err != nil || !found || deleted.Value != "first" {
		t.Fatalf("Delete(first alias) = %#v found=%v err=%v", deleted, found, err)
	}
	assertBacking("delete first", backing)
	assertEntries("after deleting first", []Entry{
		{Key: nameA, Value: Object{Kind: StringKind, Value: "a"}},
		{Key: middle, Value: Object{Kind: StringKind, Value: "middle"}},
		{Key: nameB, Value: Object{Kind: StringKind, Value: "b"}},
		{Key: last, Value: Object{Kind: StringKind, Value: "last"}},
	})
	put(realFirst, "first-reinserted")
	assertBacking("reinsert first", backing)
	value(first, "first-reinserted")
	value(realFirst, "first-reinserted")

	deleted, found, err = dictionary.Delete(realMiddle)
	if err != nil || !found || deleted.Value != "middle" {
		t.Fatalf("Delete(middle alias) = %#v found=%v err=%v", deleted, found, err)
	}
	assertBacking("delete middle", backing)
	assertEntries("after deleting middle", []Entry{
		{Key: nameA, Value: Object{Kind: StringKind, Value: "a"}},
		{Key: nameB, Value: Object{Kind: StringKind, Value: "b"}},
		{Key: last, Value: Object{Kind: StringKind, Value: "last"}},
		{Key: realFirst, Value: Object{Kind: StringKind, Value: "first-reinserted"}},
	})
	put(middle, "middle-reinserted")
	assertBacking("reinsert middle", backing)
	value(realMiddle, "middle-reinserted")

	deleted, found, err = dictionary.Delete(realLast)
	if err != nil || !found || deleted.Value != "last" {
		t.Fatalf("Delete(last alias) = %#v found=%v err=%v", deleted, found, err)
	}
	assertBacking("delete last", backing)
	assertEntries("after deleting last", []Entry{
		{Key: nameA, Value: Object{Kind: StringKind, Value: "a"}},
		{Key: nameB, Value: Object{Kind: StringKind, Value: "b"}},
		{Key: realFirst, Value: Object{Kind: StringKind, Value: "first-reinserted"}},
		{Key: middle, Value: Object{Kind: StringKind, Value: "middle-reinserted"}},
	})
	put(last, "last-reinserted")
	assertBacking("reinsert last", backing)
	value(realLast, "last-reinserted")

	if dictionary.Len() != 5 {
		t.Fatalf("Len after filling reused capacity = %d, want 5", dictionary.Len())
	}
	assertEntries("after all reinsertion", []Entry{
		{Key: nameA, Value: Object{Kind: StringKind, Value: "a"}},
		{Key: nameB, Value: Object{Kind: StringKind, Value: "b"}},
		{Key: realFirst, Value: Object{Kind: StringKind, Value: "first-reinserted"}},
		{Key: middle, Value: Object{Kind: StringKind, Value: "middle-reinserted"}},
		{Key: last, Value: Object{Kind: StringKind, Value: "last-reinserted"}},
	})

	before := dictionary.Entries()
	beforeLen, beforeCap := len(dictionary.entries), cap(dictionary.entries)
	for _, missing := range []Object{
		Object{Kind: IntegerKind, Value: int64(11)},
		Object{Kind: RealKind, Value: float64(21)},
		Object{Kind: IntegerKind, Value: int64(31)},
	} {
		deleted, found, err := dictionary.Delete(missing)
		if err != nil || found || !reflect.DeepEqual(deleted, Object{}) {
			t.Fatalf("Delete(absent alias %#v) = %#v found=%v err=%v", missing, deleted, found, err)
		}
		if !reflect.DeepEqual(dictionary.Entries(), before) || len(dictionary.entries) != beforeLen || cap(dictionary.entries) != beforeCap {
			t.Fatalf("repeated absent alias deletion mutated dictionary: entries=%#v", dictionary.Entries())
		}
		assertBacking("repeated absent delete", backing)
	}
}

func TestDictionaryDeleteReinsertNumericAliasLifecycle(t *testing.T) {
	dictionary, err := NewDictionary(4)
	if err != nil {
		t.Fatal(err)
	}
	integerAlias := Object{Kind: IntegerKind, Value: int64(42)}
	realAlias := Object{Kind: RealKind, Value: float64(42)}
	lower := Object{Kind: IntegerKind, Value: int64(41)}
	upper := Object{Kind: RealKind, Value: float64(43)}
	sentinel := Object{Kind: LiteralNameKind, Value: "sentinel"}
	put := func(key Object, value string) {
		t.Helper()
		if err := dictionary.Put(key, Object{Kind: StringKind, Value: value}); err != nil {
			t.Fatalf("Put(%#v): %v", key, err)
		}
	}
	want := func(entries ...Entry) {
		t.Helper()
		if got := dictionary.Entries(); !reflect.DeepEqual(got, entries) {
			t.Fatalf("Entries = %#v, want %#v", got, entries)
		}
		if dictionary.Len() != len(entries) || dictionary.Capacity() != 4 {
			t.Fatalf("Len/Capacity = %d/%d, want %d/4", dictionary.Len(), dictionary.Capacity(), len(entries))
		}
	}
	entry := func(key Object, value string) Entry {
		return Entry{Key: key, Value: Object{Kind: StringKind, Value: value}}
	}
	assertAliasValue := func(label, expected string) {
		t.Helper()
		for _, key := range []Object{integerAlias, realAlias} {
			got, found, err := dictionary.Get(key)
			if err != nil || !found || got.Value != expected {
				t.Fatalf("%s Get(%#v) = %#v found=%v err=%v, want %q", label, key, got, found, err, expected)
			}
		}
	}

	put(integerAlias, "generation-0")
	put(lower, "lower")
	put(sentinel, "sentinel")
	put(upper, "upper")
	want(entry(integerAlias, "generation-0"), entry(lower, "lower"), entry(sentinel, "sentinel"), entry(upper, "upper"))

	for cycle := 1; cycle <= 4; cycle++ {
		deleteKey := realAlias
		insertKey := integerAlias
		if cycle%2 == 0 {
			deleteKey, insertKey = integerAlias, realAlias
		}
		deleted, found, err := dictionary.Delete(deleteKey)
		if err != nil || !found || deleted.Value != "generation-"+strconv.Itoa(cycle-1) {
			t.Fatalf("cycle %d Delete(%#v) = %#v found=%v err=%v", cycle, deleteKey, deleted, found, err)
		}
		want(entry(lower, "lower"), entry(sentinel, "sentinel"), entry(upper, "upper"))

		before := dictionary.Entries()
		deleted, found, err = dictionary.Delete(insertKey)
		if err != nil || found || !reflect.DeepEqual(deleted, Object{}) {
			t.Fatalf("cycle %d repeated Delete(%#v) = %#v found=%v err=%v", cycle, insertKey, deleted, found, err)
		}
		if !reflect.DeepEqual(dictionary.Entries(), before) || dictionary.Len() != 3 || dictionary.Capacity() != 4 {
			t.Fatalf("cycle %d absent alias deletion mutated state: %#v", cycle, dictionary.Entries())
		}

		generation := "generation-" + strconv.Itoa(cycle)
		put(insertKey, generation)
		want(entry(lower, "lower"), entry(sentinel, "sentinel"), entry(upper, "upper"), entry(insertKey, generation))
		assertAliasValue("cycle "+strconv.Itoa(cycle), generation)

		// The neighboring numeric identities must retain their independent values.
		for _, neighbor := range []struct {
			key   Object
			value string
		}{{lower, "lower"}, {upper, "upper"}} {
			got, found, err := dictionary.Get(neighbor.key)
			if err != nil || !found || got.Value != neighbor.value {
				t.Fatalf("cycle %d neighbor Get(%#v) = %#v found=%v err=%v", cycle, neighbor.key, got, found, err)
			}
		}
	}
}

func TestDictionaryDeleteInterleavedNumericAliasesPreservesGlobalOrder(t *testing.T) {
	dictionary, err := NewDictionary(5)
	if err != nil {
		t.Fatal(err)
	}
	key10 := Object{Kind: IntegerKind, Value: int64(10)}
	real10 := Object{Kind: RealKind, Value: float64(10)}
	key20 := Object{Kind: IntegerKind, Value: int64(20)}
	real20 := Object{Kind: RealKind, Value: float64(20)}
	key30 := Object{Kind: IntegerKind, Value: int64(30)}
	real30 := Object{Kind: RealKind, Value: float64(30)}
	nameA := Object{Kind: LiteralNameKind, Value: "a"}
	nameB := Object{Kind: LiteralNameKind, Value: "b"}

	entry := func(key Object, value string) Entry {
		return Entry{Key: key, Value: Object{Kind: StringKind, Value: value}}
	}
	put := func(key Object, value string) {
		t.Helper()
		if err := dictionary.Put(key, Object{Kind: StringKind, Value: value}); err != nil {
			t.Fatalf("Put(%#v): %v", key, err)
		}
	}
	assertState := func(label string, want ...Entry) {
		t.Helper()
		if got := dictionary.Entries(); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s entries = %#v, want %#v", label, got, want)
		}
		if dictionary.Len() != len(want) || dictionary.Capacity() != 5 {
			t.Fatalf("%s Len/Capacity = %d/%d, want %d/5", label, dictionary.Len(), dictionary.Capacity(), len(want))
		}
	}
	assertValue := func(label string, key Object, want string) {
		t.Helper()
		got, found, err := dictionary.Get(key)
		if err != nil || !found || got.Value != want {
			t.Fatalf("%s Get(%#v) = %#v found=%v err=%v, want %q", label, key, got, found, err, want)
		}
	}

	put(key10, "ten-v1")
	put(nameA, "a")
	put(key20, "twenty-v1")
	put(nameB, "b")
	put(key30, "thirty-v1")
	assertState("initial", entry(key10, "ten-v1"), entry(nameA, "a"), entry(key20, "twenty-v1"), entry(nameB, "b"), entry(key30, "thirty-v1"))

	deleted, found, err := dictionary.Delete(real20)
	if err != nil || !found || deleted.Value != "twenty-v1" {
		t.Fatalf("Delete(Real 20) = %#v found=%v err=%v", deleted, found, err)
	}
	assertState("after deleting 20", entry(key10, "ten-v1"), entry(nameA, "a"), entry(nameB, "b"), entry(key30, "thirty-v1"))

	deleted, found, err = dictionary.Delete(real10)
	if err != nil || !found || deleted.Value != "ten-v1" {
		t.Fatalf("Delete(Real 10) = %#v found=%v err=%v", deleted, found, err)
	}
	assertState("after deleting 10", entry(nameA, "a"), entry(nameB, "b"), entry(key30, "thirty-v1"))

	put(real20, "twenty-v2")
	assertState("after reinserting 20", entry(nameA, "a"), entry(nameB, "b"), entry(key30, "thirty-v1"), entry(real20, "twenty-v2"))
	put(real10, "ten-v2")
	assertState("after reinserting 10", entry(nameA, "a"), entry(nameB, "b"), entry(key30, "thirty-v1"), entry(real20, "twenty-v2"), entry(real10, "ten-v2"))

	// Replacing through an alias updates the existing entry in place.
	put(key20, "twenty-v3")
	assertState("after alias replacement", entry(nameA, "a"), entry(nameB, "b"), entry(key30, "thirty-v1"), entry(real20, "twenty-v3"), entry(real10, "ten-v2"))

	deleted, found, err = dictionary.Delete(key30)
	if err != nil || !found || deleted.Value != "thirty-v1" {
		t.Fatalf("Delete(Integer 30) = %#v found=%v err=%v", deleted, found, err)
	}
	assertState("after deleting 30", entry(nameA, "a"), entry(nameB, "b"), entry(real20, "twenty-v3"), entry(real10, "ten-v2"))
	put(real30, "thirty-v2")
	assertState("after reinserting 30", entry(nameA, "a"), entry(nameB, "b"), entry(real20, "twenty-v3"), entry(real10, "ten-v2"), entry(real30, "thirty-v2"))

	for _, check := range []struct {
		key  Object
		want string
	}{
		{key10, "ten-v2"}, {real10, "ten-v2"},
		{key20, "twenty-v3"}, {real20, "twenty-v3"},
		{key30, "thirty-v2"}, {real30, "thirty-v2"},
		{nameA, "a"}, {nameB, "b"},
	} {
		assertValue("final state", check.key, check.want)
	}
}

func TestDictionaryDeleteMultipleNumericAliasesAndCapacityBoundaries(t *testing.T) {
	dictionary, err := NewDictionary(6)
	if err != nil {
		t.Fatal(err)
	}
	key5 := Object{Kind: IntegerKind, Value: int64(5)}
	real5 := Object{Kind: RealKind, Value: float64(5)}
	key6 := Object{Kind: IntegerKind, Value: int64(6)}
	real6 := Object{Kind: RealKind, Value: float64(6)}
	key7 := Object{Kind: IntegerKind, Value: int64(7)}
	real7 := Object{Kind: RealKind, Value: float64(7)}
	key8 := Object{Kind: IntegerKind, Value: int64(8)}
	real8 := Object{Kind: RealKind, Value: float64(8)}
	key9 := Object{Kind: IntegerKind, Value: int64(9)}
	nameA := Object{Kind: LiteralNameKind, Value: "a"}
	nameB := Object{Kind: LiteralNameKind, Value: "b"}

	entry := func(key Object, value string) Entry {
		return Entry{Key: key, Value: Object{Kind: StringKind, Value: value}}
	}
	put := func(key Object, value string) error {
		t.Helper()
		return dictionary.Put(key, Object{Kind: StringKind, Value: value})
	}
	assertState := func(label string, want ...Entry) {
		t.Helper()
		if got := dictionary.Entries(); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s entries = %#v, want %#v", label, got, want)
		}
		if dictionary.Len() != len(want) || dictionary.Capacity() != 6 {
			t.Fatalf("%s Len/Capacity = %d/%d, want %d/6", label, dictionary.Len(), dictionary.Capacity(), len(want))
		}
	}
	assertValue := func(label string, key Object, expected string) {
		t.Helper()
		got, found, err := dictionary.Get(key)
		if err != nil || !found || got.Value != expected {
			t.Fatalf("%s Get(%#v) = %#v found=%v err=%v, want %q", label, key, got, found, err, expected)
		}
	}

	for _, item := range []struct {
		key   Object
		value string
	}{
		{key5, "five-v1"}, {nameA, "a"}, {key6, "six-v1"},
		{key7, "seven-v1"}, {nameB, "b"}, {key8, "eight-v1"},
	} {
		if err := put(item.key, item.value); err != nil {
			t.Fatalf("initial Put(%#v): %v", item.key, err)
		}
	}
	assertState("initial full dictionary",
		entry(key5, "five-v1"), entry(nameA, "a"), entry(key6, "six-v1"),
		entry(key7, "seven-v1"), entry(nameB, "b"), entry(key8, "eight-v1"))

	for _, item := range []struct {
		key   Object
		value string
	}{
		{real6, "six-v1"}, {real8, "eight-v1"},
	} {
		deleted, found, err := dictionary.Delete(item.key)
		if err != nil || !found || deleted.Value != item.value {
			t.Fatalf("Delete(%#v) = %#v found=%v err=%v, want %q", item.key, deleted, found, err, item.value)
		}
	}
	assertState("after deleting two aliases",
		entry(key5, "five-v1"), entry(nameA, "a"), entry(key7, "seven-v1"), entry(nameB, "b"))

	// Replacing the surviving key through its Real alias must not move it.
	if err := put(real7, "seven-v2"); err != nil {
		t.Fatal(err)
	}
	assertState("after updating surviving alias",
		entry(key5, "five-v1"), entry(nameA, "a"), entry(key7, "seven-v2"), entry(nameB, "b"))

	// Reinsert in reverse deletion order; each identity is appended once.
	if err := put(key8, "eight-v2"); err != nil {
		t.Fatal(err)
	}
	if err := put(real6, "six-v2"); err != nil {
		t.Fatal(err)
	}
	assertState("after reverse reinsertion",
		entry(key5, "five-v1"), entry(nameA, "a"), entry(key7, "seven-v2"),
		entry(nameB, "b"), entry(key8, "eight-v2"), entry(real6, "six-v2"))
	for _, item := range []struct {
		key   Object
		value string
	}{
		{key5, "five-v1"}, {real5, "five-v1"},
		{key6, "six-v2"}, {real6, "six-v2"},
		{key7, "seven-v2"}, {real7, "seven-v2"},
		{key8, "eight-v2"}, {real8, "eight-v2"},
		{nameA, "a"}, {nameB, "b"},
	} {
		assertValue("full dictionary", item.key, item.value)
	}

	before := dictionary.Entries()
	if err := put(key9, "nine"); err == nil {
		t.Fatal("Put at full capacity unexpectedly succeeded")
	}
	assertState("after rejected overflow", before...)
	if !reflect.DeepEqual(dictionary.Entries(), before) {
		t.Fatal("rejected overflow mutated dictionary entries")
	}

	deleted, found, err := dictionary.Delete(real5)
	if err != nil || !found || deleted.Value != "five-v1" {
		t.Fatalf("Delete(Real 5) = %#v found=%v err=%v", deleted, found, err)
	}
	if err := put(real5, "five-v2"); err != nil {
		t.Fatalf("Put after deletion did not reuse released capacity: %v", err)
	}
	assertState("after capacity reuse",
		entry(nameA, "a"), entry(key7, "seven-v2"), entry(nameB, "b"),
		entry(key8, "eight-v2"), entry(real6, "six-v2"), entry(real5, "five-v2"))
	assertValue("reused key integer alias", key5, "five-v2")
	assertValue("reused key real alias", real5, "five-v2")
}

func TestCompositeSliceBidirectionalAliasingAndIndependentAccess(t *testing.T) {
	t.Run("array shared storage", func(t *testing.T) {
		parent := ArrayFrom([]Object{
			{Kind: IntegerKind, Value: int64(1)},
			{Kind: IntegerKind, Value: int64(2)},
			{Kind: IntegerKind, Value: int64(3)},
		})
		view, err := parent.Slice(1, 3)
		if err != nil {
			t.Fatal(err)
		}

		if err := view.Put(0, Object{Kind: IntegerKind, Value: int64(20)}); err != nil {
			t.Fatalf("write through view: %v", err)
		}
		got, err := parent.Get(1)
		if err != nil || got.Value != int64(20) {
			t.Fatalf("parent after view write = %#v, %v; want 20", got, err)
		}

		if err := parent.Put(2, Object{Kind: IntegerKind, Value: int64(30)}); err != nil {
			t.Fatalf("write through parent: %v", err)
		}
		got, err = view.Get(1)
		if err != nil || got.Value != int64(30) {
			t.Fatalf("view after parent write = %#v, %v; want 30", got, err)
		}
	})

	t.Run("string shared storage", func(t *testing.T) {
		parent := NewString([]byte("abcd"))
		view, err := parent.Slice(1, 3)
		if err != nil {
			t.Fatal(err)
		}

		if err := view.Put(0, 'X'); err != nil {
			t.Fatalf("write through view: %v", err)
		}
		if got, err := parent.Text(); err != nil || got != "aXcd" {
			t.Fatalf("parent after view write = %q, %v; want aXcd", got, err)
		}

		if err := parent.Put(2, 'Y'); err != nil {
			t.Fatalf("write through parent: %v", err)
		}
		if got, err := view.Text(); err != nil || got != "XY" {
			t.Fatalf("view after parent write = %q, %v; want XY", got, err)
		}
	})

	t.Run("slice restriction is independent and monotonic", func(t *testing.T) {
		parent := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}})
		view, err := parent.Slice(0, 1)
		if err != nil {
			t.Fatal(err)
		}
		sibling, err := parent.Slice(0, 1)
		if err != nil {
			t.Fatal(err)
		}
		if err := view.SetAccess(ReadOnly); err != nil {
			t.Fatal(err)
		}
		if parent.Access() != ReadWrite || sibling.Access() != ReadWrite || view.Access() != ReadOnly {
			t.Fatalf("restricting view changed another access snapshot: parent=%v sibling=%v view=%v; want ReadWrite/ReadWrite/ReadOnly", parent.Access(), sibling.Access(), view.Access())
		}
		if err := view.Put(0, Object{Kind: IntegerKind, Value: int64(2)}); err == nil {
			t.Fatal("ReadOnly view accepted a write")
		}
		if err := sibling.SetAccess(ExecuteOnly); err != nil {
			t.Fatal(err)
		}
		if parent.Access() != ReadWrite || view.Access() != ReadOnly || sibling.Access() != ExecuteOnly {
			t.Fatalf("sibling restriction changed another access snapshot: parent=%v view=%v sibling=%v", parent.Access(), view.Access(), sibling.Access())
		}
		if err := sibling.SetAccess(ReadWrite); err == nil {
			t.Fatal("sibling access restriction was reversible")
		}
	})
	t.Run("parent restriction does not rewrite existing view metadata", func(t *testing.T) {
		parent := NewString([]byte("xy"))
		view, err := parent.Slice(0, 2)
		if err != nil {
			t.Fatal(err)
		}
		if err := parent.SetAccess(ReadOnly); err != nil {
			t.Fatal(err)
		}
		if parent.Access() != ReadOnly || view.Access() != ReadWrite {
			t.Fatalf("access after parent restriction: parent=%v view=%v; want ReadOnly/ReadWrite", parent.Access(), view.Access())
		}
		if err := view.Put(1, 'Z'); err != nil {
			t.Fatalf("existing independently writable view rejected write: %v", err)
		}
		if got, err := parent.Text(); err != nil || got != "xZ" {
			t.Fatalf("parent after existing view write = %q, %v; want xZ", got, err)
		}
		if err := view.SetAccess(ExecuteOnly); err != nil {
			t.Fatalf("view can independently restrict to ExecuteOnly: %v", err)
		}
		if view.Access() != ExecuteOnly || parent.Access() != ReadOnly {
			t.Fatalf("independent access states after view restriction: parent=%v view=%v", parent.Access(), view.Access())
		}
	})
}

func TestNestedCompositeSlicesPreserveAliasingAndAccess(t *testing.T) {
	t.Run("nested array views", func(t *testing.T) {
		root := ArrayFrom([]Object{
			{Kind: IntegerKind, Value: int64(0)},
			{Kind: IntegerKind, Value: int64(1)},
			{Kind: IntegerKind, Value: int64(2)},
			{Kind: IntegerKind, Value: int64(3)},
			{Kind: IntegerKind, Value: int64(4)},
		})
		outer, err := root.Slice(1, 4)
		if err != nil {
			t.Fatal(err)
		}
		inner, err := outer.Slice(1, 3)
		if err != nil {
			t.Fatal(err)
		}
		if inner.Len() != 2 {
			t.Fatalf("nested array Len = %d, want 2", inner.Len())
		}

		if err := inner.Put(0, Object{Kind: IntegerKind, Value: int64(20)}); err != nil {
			t.Fatalf("write through nested array: %v", err)
		}
		got, err := root.Get(2)
		if err != nil || got.Value != int64(20) {
			t.Fatalf("root after nested write = %#v, %v; want 20", got, err)
		}
		if err := root.Put(3, Object{Kind: IntegerKind, Value: int64(30)}); err != nil {
			t.Fatalf("write through root array: %v", err)
		}
		got, err = inner.Get(1)
		if err != nil || got.Value != int64(30) {
			t.Fatalf("nested view after root write = %#v, %v; want 30", got, err)
		}
		deep, err := inner.Slice(1, 2)
		if err != nil {
			t.Fatal(err)
		}
		if err := deep.Put(0, Object{Kind: IntegerKind, Value: int64(31)}); err != nil {
			t.Fatalf("write through third-level array view: %v", err)
		}
		got, err = root.Get(3)
		if err != nil || got.Value != int64(31) {
			t.Fatalf("root after third-level write = %#v, %v; want 31", got, err)
		}
	})

	t.Run("nested string views", func(t *testing.T) {
		root := NewString([]byte("abcdef"))
		outer, err := root.Slice(1, 5)
		if err != nil {
			t.Fatal(err)
		}
		inner, err := outer.Slice(1, 3)
		if err != nil {
			t.Fatal(err)
		}
		if inner.Len() != 2 {
			t.Fatalf("nested string Len = %d, want 2", inner.Len())
		}

		if err := inner.Put(0, 'X'); err != nil {
			t.Fatalf("write through nested string: %v", err)
		}
		if got, err := root.Text(); err != nil || got != "abXdef" {
			t.Fatalf("root after nested write = %q, %v; want abXdef", got, err)
		}
		if err := root.Put(3, 'Y'); err != nil {
			t.Fatalf("write through root string: %v", err)
		}
		if got, err := inner.Text(); err != nil || got != "XY" {
			t.Fatalf("nested view after root write = %q, %v; want XY", got, err)
		}
		deep, err := inner.Slice(1, 2)
		if err != nil {
			t.Fatal(err)
		}
		if err := deep.Put(0, 'Z'); err != nil {
			t.Fatalf("write through third-level string view: %v", err)
		}
		if got, err := root.Text(); err != nil || got != "abXZef" {
			t.Fatalf("root after third-level write = %q, %v; want abXZef", got, err)
		}
	})

	t.Run("empty nested views", func(t *testing.T) {
		array := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}, {Kind: IntegerKind, Value: int64(2)}})
		for _, boundary := range []int{0, 1, array.Len()} {
			outer, err := array.Slice(boundary, boundary)
			if err != nil {
				t.Fatalf("Array.Slice empty at %d: %v", boundary, err)
			}
			inner, err := outer.Slice(0, 0)
			if err != nil {
				t.Fatalf("nested empty Array.Slice at %d: %v", boundary, err)
			}
			if inner.Len() != 0 {
				t.Errorf("nested empty array Len at %d = %d, want 0", boundary, inner.Len())
			}
		}

		value := NewString([]byte("ab"))
		for _, boundary := range []int{0, 1, value.Len()} {
			outer, err := value.Slice(boundary, boundary)
			if err != nil {
				t.Fatalf("String.Slice empty at %d: %v", boundary, err)
			}
			inner, err := outer.Slice(0, 0)
			if err != nil {
				t.Fatalf("nested empty String.Slice at %d: %v", boundary, err)
			}
			if inner.Len() != 0 {
				t.Errorf("nested empty string Len at %d = %d, want 0", boundary, inner.Len())
			}
		}
	})

	t.Run("nested array access snapshots and string snapshots", func(t *testing.T) {
		array := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}})
		if err := array.SetAccess(ReadOnly); err != nil {
			t.Fatal(err)
		}
		child, err := array.Slice(0, 1)
		if err != nil {
			t.Fatal(err)
		}
		grandchild, err := child.Slice(0, 1)
		if err != nil {
			t.Fatal(err)
		}
		if child.Access() != ReadOnly || grandchild.Access() != ReadOnly {
			t.Fatalf("nested access = child:%v grandchild:%v; want ReadOnly/ReadOnly", child.Access(), grandchild.Access())
		}
		if err := grandchild.SetAccess(NoAccess); err != nil {
			t.Fatal(err)
		}
		if child.Access() != ReadOnly || array.Access() != ReadOnly || grandchild.Access() != NoAccess {
			t.Fatalf("restricting grandchild changed another access snapshot: root=%v child=%v grandchild=%v; want ReadOnly/ReadOnly/NoAccess", array.Access(), child.Access(), grandchild.Access())
		}
		if err := grandchild.SetAccess(ReadOnly); err == nil {
			t.Fatal("grandchild access restriction was reversible")
		}

		value := NewString([]byte("xy"))
		childString, err := value.Slice(0, 2)
		if err != nil {
			t.Fatal(err)
		}
		grandchildString, err := childString.Slice(0, 2)
		if err != nil {
			t.Fatal(err)
		}
		if err := value.SetAccess(ReadOnly); err != nil {
			t.Fatal(err)
		}
		if err := childString.SetAccess(ExecuteOnly); err != nil {
			t.Fatal(err)
		}
		if value.Access() != ReadOnly || childString.Access() != ExecuteOnly || grandchildString.Access() != ReadWrite {
			t.Fatalf("access states after ancestor restrictions: root=%v child=%v grandchild=%v", value.Access(), childString.Access(), grandchildString.Access())
		}
		if err := grandchildString.Put(0, 'Z'); err != nil {
			t.Fatalf("grandchild should retain its creation-time ReadWrite access: %v", err)
		}
		if got, err := value.Text(); err != nil || got != "Zy" {
			t.Fatalf("root after grandchild write = %q, %v; want Zy", got, err)
		}
	})
}

func TestCompositeSliceVisibleBoundaryIsolation(t *testing.T) {
	t.Run("array view boundaries", func(t *testing.T) {
		root := ArrayFrom([]Object{
			{Kind: IntegerKind, Value: int64(10)},
			{Kind: IntegerKind, Value: int64(20)},
			{Kind: IntegerKind, Value: int64(30)},
			{Kind: IntegerKind, Value: int64(40)},
			{Kind: IntegerKind, Value: int64(50)},
		})
		view, err := root.Slice(1, 4)
		if err != nil {
			t.Fatal(err)
		}
		if err := view.Put(0, Object{Kind: IntegerKind, Value: int64(21)}); err != nil {
			t.Fatalf("write first visible element: %v", err)
		}
		if err := view.Put(view.Len()-1, Object{Kind: IntegerKind, Value: int64(39)}); err != nil {
			t.Fatalf("write last visible element: %v", err)
		}
		for index, want := range []int64{10, 21, 30, 39, 50} {
			got, err := root.Get(index)
			if err != nil || got.Value != want {
				t.Fatalf("root[%d] = %#v, %v; want %d", index, got, err, want)
			}
		}
		for _, index := range []int{-1, view.Len()} {
			if err := view.Put(index, Object{Kind: IntegerKind, Value: int64(99)}); err == nil {
				t.Errorf("view.Put(%d) unexpectedly succeeded", index)
			}
		}
		for index, want := range []int64{10, 21, 30, 39, 50} {
			got, err := root.Get(index)
			if err != nil || got.Value != want {
				t.Fatalf("root[%d] after rejected boundary writes = %#v, %v; want %d", index, got, err, want)
			}
		}
	})

	t.Run("string view boundaries", func(t *testing.T) {
		root := NewString([]byte("abcde"))
		view, err := root.Slice(1, 4)
		if err != nil {
			t.Fatal(err)
		}
		if err := view.Put(0, 'B'); err != nil {
			t.Fatalf("write first visible byte: %v", err)
		}
		if err := view.Put(view.Len()-1, 'D'); err != nil {
			t.Fatalf("write last visible byte: %v", err)
		}
		if got, err := root.Text(); err != nil || got != "aBcDe" {
			t.Fatalf("root after in-view writes = %q, %v; want aBcDe", got, err)
		}
		for _, index := range []int{-1, view.Len()} {
			if err := view.Put(index, 'X'); err == nil {
				t.Errorf("view.Put(%d) unexpectedly succeeded", index)
			}
		}
		if got, err := root.Text(); err != nil || got != "aBcDe" {
			t.Fatalf("root after rejected boundary writes = %q, %v; want aBcDe", got, err)
		}
	})

	t.Run("empty views reject writes", func(t *testing.T) {
		array := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}, {Kind: IntegerKind, Value: int64(2)}})
		emptyArray, err := array.Slice(1, 1)
		if err != nil {
			t.Fatal(err)
		}
		if err := emptyArray.Put(0, Object{Kind: IntegerKind, Value: int64(9)}); err == nil {
			t.Fatal("empty array view accepted index 0")
		}
		for index, want := range []int64{1, 2} {
			got, err := array.Get(index)
			if err != nil || got.Value != want {
				t.Fatalf("array[%d] after rejected empty-view write = %#v, %v; want %d", index, got, err, want)
			}
		}

		value := NewString([]byte("xy"))
		emptyString, err := value.Slice(1, 1)
		if err != nil {
			t.Fatal(err)
		}
		if err := emptyString.Put(0, 'Z'); err == nil {
			t.Fatal("empty string view accepted index 0")
		}
		if got, err := value.Text(); err != nil || got != "xy" {
			t.Fatalf("string after rejected empty-view write = %q, %v; want xy", got, err)
		}
	})
}

func TestCompositeValueSnapshotsAreDetachedFromSourceAndViews(t *testing.T) {
	t.Run("array snapshots are independently detached", func(t *testing.T) {
		root := ArrayFrom([]Object{
			{Kind: IntegerKind, Value: int64(1)},
			{Kind: IntegerKind, Value: int64(2)},
			{Kind: IntegerKind, Value: int64(3)},
		})
		first, err := root.Values()
		if err != nil {
			t.Fatal(err)
		}
		if err := root.Put(0, Object{Kind: IntegerKind, Value: int64(10)}); err != nil {
			t.Fatalf("mutate source after snapshot: %v", err)
		}
		if first[0].Value != int64(1) {
			t.Fatalf("first snapshot changed after source mutation: %#v", first)
		}

		second, err := root.Values()
		if err != nil {
			t.Fatal(err)
		}
		first[1] = Object{Kind: IntegerKind, Value: int64(20)}
		if first[1].Value != int64(20) {
			t.Fatalf("first snapshot mutation not retained locally: %#v", first[1])
		}
		current, err := root.Get(1)
		if err != nil || current.Value != int64(2) {
			t.Fatalf("source changed after snapshot mutation: %#v, %v; want 2", current, err)
		}
		if second[1].Value != int64(2) {
			t.Fatalf("second snapshot aliases first snapshot: %#v", second)
		}

		view, err := root.Slice(1, 3)
		if err != nil {
			t.Fatal(err)
		}
		viewSnapshot, err := view.Values()
		if err != nil {
			t.Fatal(err)
		}
		viewSnapshot[0] = Object{Kind: IntegerKind, Value: int64(200)}
		got, err := view.Get(0)
		if err != nil || got.Value != int64(2) {
			t.Fatalf("view changed after snapshot mutation: %#v, %v; want 2", got, err)
		}
		if err := view.Put(1, Object{Kind: IntegerKind, Value: int64(30)}); err != nil {
			t.Fatalf("mutate view after snapshot: %v", err)
		}
		if viewSnapshot[1].Value != int64(3) {
			t.Fatalf("view snapshot changed after view mutation: %#v", viewSnapshot)
		}
		rootValue, err := root.Get(2)
		if err != nil || rootValue.Value != int64(30) {
			t.Fatalf("root did not observe view mutation: %#v, %v; want 30", rootValue, err)
		}
	})

	t.Run("string snapshots are independently detached", func(t *testing.T) {
		root := NewString([]byte("abc"))
		first, err := root.Bytes()
		if err != nil {
			t.Fatal(err)
		}
		if err := root.Put(0, 'A'); err != nil {
			t.Fatalf("mutate source after snapshot: %v", err)
		}
		if string(first) != "abc" {
			t.Fatalf("first byte snapshot changed after source mutation: %q", first)
		}

		second, err := root.Bytes()
		if err != nil {
			t.Fatal(err)
		}
		first[1] = 'B'
		if string(first) != "aBc" {
			t.Fatalf("first snapshot mutation not retained locally: %q", first)
		}
		if got, err := root.Text(); err != nil || got != "Abc" {
			t.Fatalf("source changed after snapshot mutation: %q, %v; want Abc", got, err)
		}
		if string(second) != "Abc" {
			t.Fatalf("second snapshot aliases first snapshot: %q", second)
		}

		view, err := root.Slice(1, 3)
		if err != nil {
			t.Fatal(err)
		}
		viewSnapshot, err := view.Bytes()
		if err != nil {
			t.Fatal(err)
		}
		viewSnapshot[0] = 'X'
		if got, err := view.Text(); err != nil || got != "bc" {
			t.Fatalf("string view changed after snapshot mutation: %q, %v; want bc", got, err)
		}
		if err := view.Put(1, 'C'); err != nil {
			t.Fatalf("mutate string view after snapshot: %v", err)
		}
		if string(viewSnapshot) != "Xc" {
			t.Fatalf("view byte snapshot changed after view mutation: %q", viewSnapshot)
		}
		if got, err := root.Text(); err != nil || got != "AbC" {
			t.Fatalf("root did not observe view mutation: %q, %v; want AbC", got, err)
		}
	})

	t.Run("empty snapshots remain valid and independent", func(t *testing.T) {
		array := ArrayFrom(nil)
		arrayFirst, err := array.Values()
		if err != nil {
			t.Fatalf("empty Array.Values: %v", err)
		}
		arraySecond, err := array.Values()
		if err != nil {
			t.Fatalf("second empty Array.Values: %v", err)
		}
		if len(arrayFirst) != 0 || len(arraySecond) != 0 {
			t.Fatalf("empty array snapshots lengths = %d/%d, want 0/0", len(arrayFirst), len(arraySecond))
		}

		value := NewString(nil)
		bytesFirst, err := value.Bytes()
		if err != nil {
			t.Fatalf("empty String.Bytes: %v", err)
		}
		bytesSecond, err := value.Bytes()
		if err != nil {
			t.Fatalf("second empty String.Bytes: %v", err)
		}
		if len(bytesFirst) != 0 || len(bytesSecond) != 0 {
			t.Fatalf("empty string snapshots lengths = %d/%d, want 0/0", len(bytesFirst), len(bytesSecond))
		}
	})
}

func TestCompositeSnapshotAccessLifecycle(t *testing.T) {
	t.Run("array readable and executable snapshots", func(t *testing.T) {
		for _, access := range []Access{ReadWrite, ReadOnly} {
			array := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(7)}})
			if err := array.SetAccess(access); err != nil {
				t.Fatal(err)
			}
			snapshot, err := array.Values()
			if err != nil {
				t.Fatalf("Values with %v: %v", access, err)
			}
			if len(snapshot) != 1 || snapshot[0].Value != int64(7) {
				t.Fatalf("Values with %v = %#v", access, snapshot)
			}
			if err := array.SetAccess(NoAccess); err != nil {
				t.Fatal(err)
			}
			snapshot[0] = Object{Kind: IntegerKind, Value: int64(70)}
			if snapshot[0].Value != int64(70) {
				t.Fatalf("previous snapshot was not independently mutable: %#v", snapshot)
			}
			if _, err := array.Values(); err == nil {
				t.Fatal("Values succeeded after NoAccess restriction")
			}
			if _, err := array.ExecutableValues(); err == nil {
				t.Fatal("ExecutableValues succeeded after NoAccess restriction")
			}
			if array.Len() != 1 || array.Access() != NoAccess {
				t.Fatalf("array state after denied requests: Len=%d Access=%v", array.Len(), array.Access())
			}
		}

		for _, access := range []Access{ReadWrite, ExecuteOnly} {
			array := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(8)}})
			if err := array.SetAccess(access); err != nil {
				t.Fatal(err)
			}
			snapshot, err := array.ExecutableValues()
			if err != nil {
				t.Fatalf("ExecutableValues with %v: %v", access, err)
			}
			if len(snapshot) != 1 || snapshot[0].Value != int64(8) {
				t.Fatalf("ExecutableValues with %v = %#v", access, snapshot)
			}
			if err := array.SetAccess(NoAccess); err != nil {
				t.Fatal(err)
			}
			snapshot[0] = Object{Kind: IntegerKind, Value: int64(80)}
			if _, err := array.ExecutableValues(); err == nil {
				t.Fatal("ExecutableValues succeeded after NoAccess restriction")
			}
			if array.Len() != 1 || array.Access() != NoAccess {
				t.Fatalf("array state after denied executable request: Len=%d Access=%v", array.Len(), array.Access())
			}
		}

		for _, access := range []Access{ExecuteOnly, NoAccess} {
			array := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(9)}})
			if err := array.SetAccess(access); err != nil {
				t.Fatal(err)
			}
			if _, err := array.Values(); err == nil {
				t.Errorf("Values unexpectedly succeeded with %v", access)
			}
		}
		for _, access := range []Access{NoAccess} {
			array := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(9)}})
			if err := array.SetAccess(access); err != nil {
				t.Fatal(err)
			}
			if _, err := array.ExecutableValues(); err == nil {
				t.Errorf("ExecutableValues unexpectedly succeeded with %v", access)
			}
		}
	})

	t.Run("string readable and executable snapshots", func(t *testing.T) {
		for _, access := range []Access{ReadWrite, ReadOnly} {
			value := NewString([]byte("read"))
			if err := value.SetAccess(access); err != nil {
				t.Fatal(err)
			}
			snapshot, err := value.Bytes()
			if err != nil {
				t.Fatalf("Bytes with %v: %v", access, err)
			}
			if string(snapshot) != "read" {
				t.Fatalf("Bytes with %v = %q", access, snapshot)
			}
			if err := value.SetAccess(NoAccess); err != nil {
				t.Fatal(err)
			}
			snapshot[0] = 'R'
			if string(snapshot) != "Read" {
				t.Fatalf("previous byte snapshot changed unexpectedly: %q", snapshot)
			}
			if _, err := value.Bytes(); err == nil {
				t.Fatal("Bytes succeeded after NoAccess restriction")
			}
			if _, err := value.ExecutableBytes(); err == nil {
				t.Fatal("ExecutableBytes succeeded after NoAccess restriction")
			}
			if value.Len() != 4 || value.Access() != NoAccess {
				t.Fatalf("string state after denied requests: Len=%d Access=%v", value.Len(), value.Access())
			}
		}

		for _, access := range []Access{ReadWrite, ExecuteOnly} {
			value := NewString([]byte("exec"))
			if err := value.SetAccess(access); err != nil {
				t.Fatal(err)
			}
			snapshot, err := value.ExecutableBytes()
			if err != nil {
				t.Fatalf("ExecutableBytes with %v: %v", access, err)
			}
			if string(snapshot) != "exec" {
				t.Fatalf("ExecutableBytes with %v = %q", access, snapshot)
			}
			if err := value.SetAccess(NoAccess); err != nil {
				t.Fatal(err)
			}
			snapshot[0] = 'E'
			if _, err := value.ExecutableBytes(); err == nil {
				t.Fatal("ExecutableBytes succeeded after NoAccess restriction")
			}
			if value.Len() != 4 || value.Access() != NoAccess {
				t.Fatalf("string state after denied executable request: Len=%d Access=%v", value.Len(), value.Access())
			}
		}

		for _, access := range []Access{ExecuteOnly, NoAccess} {
			value := NewString([]byte("read"))
			if err := value.SetAccess(access); err != nil {
				t.Fatal(err)
			}
			if _, err := value.Bytes(); err == nil {
				t.Errorf("Bytes unexpectedly succeeded with %v", access)
			}
		}
		for _, access := range []Access{NoAccess} {
			value := NewString([]byte("exec"))
			if err := value.SetAccess(access); err != nil {
				t.Fatal(err)
			}
			if _, err := value.ExecutableBytes(); err == nil {
				t.Errorf("ExecutableBytes unexpectedly succeeded with %v", access)
			}
		}
	})

	t.Run("nil receivers reject all snapshot APIs", func(t *testing.T) {
		var array *Array
		if _, err := array.Values(); err == nil {
			t.Error("nil Array.Values succeeded")
		}
		if _, err := array.ExecutableValues(); err == nil {
			t.Error("nil Array.ExecutableValues succeeded")
		}
		var value *String
		if _, err := value.Bytes(); err == nil {
			t.Error("nil String.Bytes succeeded")
		}
		if _, err := value.ExecutableBytes(); err == nil {
			t.Error("nil String.ExecutableBytes succeeded")
		}
	})
}

func TestEmptyCompositeSnapshotSemantics(t *testing.T) {
	t.Run("array Values empty sources and access", func(t *testing.T) {
		newSources := map[string]func() *Array{
			"ArrayFrom": func() *Array { return ArrayFrom(nil) },
			"NewArray": func() *Array {
				value, err := NewArray(0)
				if err != nil {
					t.Fatal(err)
				}
				return value
			},
			"zero-length view": func() *Array {
				root := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}})
				view, err := root.Slice(0, 0)
				if err != nil {
					t.Fatal(err)
				}
				return view
			},
		}
		for name, create := range newSources {
			for _, access := range []Access{ReadWrite, ReadOnly} {
				array := create()
				if err := array.SetAccess(access); err != nil {
					t.Fatal(err)
				}
				snapshot, err := array.Values()
				if err != nil {
					t.Fatalf("%s Values with %v: %v", name, access, err)
				}
				if snapshot == nil || len(snapshot) != 0 {
					t.Fatalf("%s Values with %v = %#v (nil=%v, len=%d), want non-nil empty snapshot", name, access, snapshot, snapshot == nil, len(snapshot))
				}
			}
			for _, access := range []Access{ExecuteOnly, NoAccess} {
				array := create()
				if err := array.SetAccess(access); err != nil {
					t.Fatal(err)
				}
				if snapshot, err := array.Values(); err == nil || snapshot != nil {
					t.Errorf("%s Values with %v = %#v, %v; want nil snapshot and error", name, access, snapshot, err)
				}
				if array.Len() != 0 || array.Access() != access {
					t.Errorf("%s state after denied Values: Len=%d Access=%v", name, array.Len(), array.Access())
				}
			}
		}
	})

	t.Run("array ExecutableValues empty sources and access", func(t *testing.T) {
		for _, access := range []Access{ReadWrite, ExecuteOnly} {
			array, err := NewArray(0)
			if err != nil {
				t.Fatal(err)
			}
			if err := array.SetAccess(access); err != nil {
				t.Fatal(err)
			}
			snapshot, err := array.ExecutableValues()
			if err != nil {
				t.Fatalf("ExecutableValues with %v: %v", access, err)
			}
			if snapshot == nil || len(snapshot) != 0 {
				t.Fatalf("ExecutableValues with %v = %#v, want non-nil empty snapshot", access, snapshot)
			}
		}
		for _, access := range []Access{NoAccess} {
			array, err := NewArray(0)
			if err != nil {
				t.Fatal(err)
			}
			if err := array.SetAccess(access); err != nil {
				t.Fatal(err)
			}
			if snapshot, err := array.ExecutableValues(); err == nil || snapshot != nil {
				t.Errorf("ExecutableValues with %v = %#v, %v; want nil snapshot and error", access, snapshot, err)
			}
			if array.Len() != 0 || array.Access() != access {
				t.Errorf("array state after denied ExecutableValues: Len=%d Access=%v", array.Len(), array.Access())
			}
		}
	})

	t.Run("string Bytes empty sources and access", func(t *testing.T) {
		newSources := map[string]func() *String{
			"NewString":      func() *String { return NewString(nil) },
			"StringFromText": func() *String { return StringFromText("") },
			"zero-length view": func() *String {
				root := NewString([]byte("x"))
				view, err := root.Slice(0, 0)
				if err != nil {
					t.Fatal(err)
				}
				return view
			},
		}
		for name, create := range newSources {
			for _, access := range []Access{ReadWrite, ReadOnly} {
				value := create()
				if err := value.SetAccess(access); err != nil {
					t.Fatal(err)
				}
				snapshot, err := value.Bytes()
				if err != nil {
					t.Fatalf("%s Bytes with %v: %v", name, access, err)
				}
				if snapshot == nil || len(snapshot) != 0 {
					t.Fatalf("%s Bytes with %v = %#v (nil=%v, len=%d), want non-nil empty snapshot", name, access, snapshot, snapshot == nil, len(snapshot))
				}
			}
			for _, access := range []Access{ExecuteOnly, NoAccess} {
				value := create()
				if err := value.SetAccess(access); err != nil {
					t.Fatal(err)
				}
				if snapshot, err := value.Bytes(); err == nil || snapshot != nil {
					t.Errorf("%s Bytes with %v = %#v, %v; want nil snapshot and error", name, access, snapshot, err)
				}
				if value.Len() != 0 || value.Access() != access {
					t.Errorf("%s state after denied Bytes: Len=%d Access=%v", name, value.Len(), value.Access())
				}
			}
		}
	})

	t.Run("string ExecutableBytes empty sources and access", func(t *testing.T) {
		for _, access := range []Access{ReadWrite, ExecuteOnly} {
			value := NewString(nil)
			if err := value.SetAccess(access); err != nil {
				t.Fatal(err)
			}
			snapshot, err := value.ExecutableBytes()
			if err != nil {
				t.Fatalf("ExecutableBytes with %v: %v", access, err)
			}
			if snapshot == nil || len(snapshot) != 0 {
				t.Fatalf("ExecutableBytes with %v = %#v, want non-nil empty snapshot", access, snapshot)
			}
		}
		for _, access := range []Access{NoAccess} {
			value := NewString(nil)
			if err := value.SetAccess(access); err != nil {
				t.Fatal(err)
			}
			if snapshot, err := value.ExecutableBytes(); err == nil || snapshot != nil {
				t.Errorf("ExecutableBytes with %v = %#v, %v; want nil snapshot and error", access, snapshot, err)
			}
			if value.Len() != 0 || value.Access() != access {
				t.Errorf("string state after denied ExecutableBytes: Len=%d Access=%v", value.Len(), value.Access())
			}
		}
	})

	t.Run("empty success differs from nil receiver failure", func(t *testing.T) {
		array := ArrayFrom(nil)
		arrayValues, arrayErr := array.Values()
		if arrayErr != nil || arrayValues == nil {
			t.Fatalf("empty Array.Values = %#v, %v; want non-nil empty snapshot, nil", arrayValues, arrayErr)
		}
		var nilArray *Array
		if nilValues, err := nilArray.Values(); err == nil || nilValues != nil {
			t.Fatalf("nil Array.Values = %#v, %v; want nil and non-nil error", nilValues, err)
		}
		value := NewString(nil)
		stringBytes, stringErr := value.Bytes()
		if stringErr != nil || stringBytes == nil {
			t.Fatalf("empty String.Bytes = %#v, %v; want non-nil empty snapshot, nil", stringBytes, stringErr)
		}
		var nilString *String
		if nilBytes, err := nilString.Bytes(); err == nil || nilBytes != nil {
			t.Fatalf("nil String.Bytes = %#v, %v; want nil and non-nil error", nilBytes, err)
		}
	})
}

func TestCompositeSnapshotsRemainDetachedAcrossRepeatedMutations(t *testing.T) {
	t.Run("array snapshots across mutation epochs", func(t *testing.T) {
		root := ArrayFrom([]Object{
			{Kind: IntegerKind, Value: int64(1)},
			{Kind: IntegerKind, Value: int64(2)},
			{Kind: IntegerKind, Value: int64(3)},
		})
		first, err := root.Values()
		if err != nil {
			t.Fatal(err)
		}
		if err := root.Put(0, Object{Kind: IntegerKind, Value: int64(10)}); err != nil {
			t.Fatal(err)
		}
		second, err := root.ExecutableValues()
		if err != nil {
			t.Fatal(err)
		}
		if err := root.Put(1, Object{Kind: IntegerKind, Value: int64(20)}); err != nil {
			t.Fatal(err)
		}
		third, err := root.Values()
		if err != nil {
			t.Fatal(err)
		}
		if err := root.Put(2, Object{Kind: IntegerKind, Value: int64(30)}); err != nil {
			t.Fatal(err)
		}

		assertValues := func(label string, values []Object, want []int64) {
			t.Helper()
			if len(values) != len(want) {
				t.Fatalf("%s length = %d, want %d", label, len(values), len(want))
			}
			for i, expected := range want {
				if values[i].Value != expected {
					t.Errorf("%s[%d] = %#v, want %d", label, i, values[i].Value, expected)
				}
			}
		}
		assertValues("first snapshot", first, []int64{1, 2, 3})
		assertValues("second snapshot", second, []int64{10, 2, 3})
		assertValues("third snapshot", third, []int64{10, 20, 3})
		current, err := root.Values()
		if err != nil {
			t.Fatal(err)
		}
		assertValues("current source snapshot", current, []int64{10, 20, 30})

		if err := root.SetAccess(ReadOnly); err != nil {
			t.Fatal(err)
		}
		if err := root.SetAccess(NoAccess); err != nil {
			t.Fatal(err)
		}
		if _, err := root.Values(); err == nil {
			t.Fatal("Values succeeded after source access was restricted to NoAccess")
		}
		first[0] = Object{Kind: IntegerKind, Value: int64(100)}
		second[1] = Object{Kind: IntegerKind, Value: int64(200)}
		third[2] = Object{Kind: IntegerKind, Value: int64(300)}
		assertValues("first snapshot after restriction and local write", first, []int64{100, 2, 3})
		assertValues("second snapshot after restriction and local write", second, []int64{10, 200, 3})
		assertValues("third snapshot after restriction and local write", third, []int64{10, 20, 300})
	})

	t.Run("array view snapshots across root and view writes", func(t *testing.T) {
		root := ArrayFrom([]Object{
			{Kind: IntegerKind, Value: int64(1)},
			{Kind: IntegerKind, Value: int64(2)},
			{Kind: IntegerKind, Value: int64(3)},
			{Kind: IntegerKind, Value: int64(4)},
		})
		view, err := root.Slice(1, 3)
		if err != nil {
			t.Fatal(err)
		}
		fromViewFirst, err := view.Values()
		if err != nil {
			t.Fatal(err)
		}
		if err := root.Put(1, Object{Kind: IntegerKind, Value: int64(20)}); err != nil {
			t.Fatal(err)
		}
		fromViewSecond, err := view.ExecutableValues()
		if err != nil {
			t.Fatal(err)
		}
		if err := view.Put(1, Object{Kind: IntegerKind, Value: int64(300)}); err != nil {
			t.Fatal(err)
		}
		if err := root.Put(0, Object{Kind: IntegerKind, Value: int64(10)}); err != nil {
			t.Fatal(err)
		}

		if got := []int64{fromViewFirst[0].Value.(int64), fromViewFirst[1].Value.(int64)}; got[0] != 2 || got[1] != 3 {
			t.Fatalf("first view snapshot changed: %v", got)
		}
		if got := []int64{fromViewSecond[0].Value.(int64), fromViewSecond[1].Value.(int64)}; got[0] != 20 || got[1] != 3 {
			t.Fatalf("second view snapshot changed: %v", got)
		}
		rootValues, err := root.Values()
		if err != nil {
			t.Fatal(err)
		}
		wantRoot := []int64{10, 20, 300, 4}
		for i, want := range wantRoot {
			if rootValues[i].Value != want {
				t.Errorf("root[%d] = %#v, want %d", i, rootValues[i].Value, want)
			}
		}
		if err := view.SetAccess(NoAccess); err != nil {
			t.Fatal(err)
		}
		if err := root.SetAccess(ReadOnly); err != nil {
			t.Fatal(err)
		}
		if err := root.SetAccess(NoAccess); err != nil {
			t.Fatal(err)
		}
		if _, err := view.Values(); err == nil {
			t.Fatal("view Values succeeded after view restriction")
		}
		fromViewFirst[0] = Object{Kind: IntegerKind, Value: int64(2000)}
		fromViewSecond[1] = Object{Kind: IntegerKind, Value: int64(3000)}
		if fromViewFirst[0].Value != int64(2000) || fromViewSecond[1].Value != int64(3000) {
			t.Fatal("view snapshots were not independently mutable after access restriction")
		}
	})

	t.Run("string snapshots across mutation epochs", func(t *testing.T) {
		root := NewString([]byte("abc"))
		first, err := root.Bytes()
		if err != nil {
			t.Fatal(err)
		}
		if err := root.Put(0, 'A'); err != nil {
			t.Fatal(err)
		}
		second, err := root.ExecutableBytes()
		if err != nil {
			t.Fatal(err)
		}
		if err := root.Put(1, 'B'); err != nil {
			t.Fatal(err)
		}
		third, err := root.Bytes()
		if err != nil {
			t.Fatal(err)
		}
		if err := root.Put(2, 'C'); err != nil {
			t.Fatal(err)
		}
		if string(first) != "abc" || string(second) != "Abc" || string(third) != "ABc" {
			t.Fatalf("snapshots across mutation epochs = %q / %q / %q", first, second, third)
		}
		if err := root.SetAccess(ReadOnly); err != nil {
			t.Fatal(err)
		}
		if err := root.SetAccess(NoAccess); err != nil {
			t.Fatal(err)
		}
		if _, err := root.Bytes(); err == nil {
			t.Fatal("Bytes succeeded after source access was restricted to NoAccess")
		}
		first[0], second[1], third[2] = 'x', 'y', 'z'
		if string(first) != "xbc" || string(second) != "Ayc" || string(third) != "ABz" {
			t.Fatalf("snapshots not independently mutable after restriction: %q / %q / %q", first, second, third)
		}
	})

	t.Run("string view snapshots across root and view writes", func(t *testing.T) {
		root := NewString([]byte("abcd"))
		view, err := root.Slice(1, 3)
		if err != nil {
			t.Fatal(err)
		}
		fromViewFirst, err := view.Bytes()
		if err != nil {
			t.Fatal(err)
		}
		if err := root.Put(1, 'B'); err != nil {
			t.Fatal(err)
		}
		fromViewSecond, err := view.ExecutableBytes()
		if err != nil {
			t.Fatal(err)
		}
		if err := view.Put(1, 'C'); err != nil {
			t.Fatal(err)
		}
		if err := root.Put(0, 'A'); err != nil {
			t.Fatal(err)
		}
		if string(fromViewFirst) != "bc" || string(fromViewSecond) != "Bc" {
			t.Fatalf("view snapshots changed after shared-storage writes: %q / %q", fromViewFirst, fromViewSecond)
		}
		if got, err := root.Text(); err != nil || got != "ABCd" {
			t.Fatalf("root after root/view writes = %q, %v; want ABCd", got, err)
		}
		if err := view.SetAccess(NoAccess); err != nil {
			t.Fatal(err)
		}
		if err := root.SetAccess(ReadOnly); err != nil {
			t.Fatal(err)
		}
		if err := root.SetAccess(NoAccess); err != nil {
			t.Fatal(err)
		}
		if _, err := view.Bytes(); err == nil {
			t.Fatal("view Bytes succeeded after access restriction")
		}
		fromViewFirst[0], fromViewSecond[1] = 'x', 'y'
		if string(fromViewFirst) != "xc" || string(fromViewSecond) != "By" {
			t.Fatalf("view snapshots not independently mutable after restriction: %q / %q", fromViewFirst, fromViewSecond)
		}
	})
}

func TestDictionaryEntriesSnapshotsRemainStableAcrossCopyDeleteAndReinsert(t *testing.T) {
	target, err := NewDictionary(4)
	if err != nil {
		t.Fatal(err)
	}
	alpha := Object{Kind: LiteralNameKind, Value: "alpha"}
	beta := Object{Kind: LiteralNameKind, Value: "beta"}
	gamma := Object{Kind: LiteralNameKind, Value: "gamma"}
	putInteger := func(dictionary *Dictionary, key Object, value int64) {
		t.Helper()
		if err := dictionary.Put(key, Object{Kind: IntegerKind, Value: value}); err != nil {
			t.Fatalf("Put(%v, %d): %v", key.Value, value, err)
		}
	}
	putInteger(target, alpha, 1)
	putInteger(target, beta, 2)
	initial := target.Entries()

	source, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	putInteger(source, alpha, 10)
	putInteger(source, gamma, 3)
	if err := target.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom: %v", err)
	}
	afterCopy := target.Entries()

	if deleted, found, err := target.Delete(beta); err != nil || !found || deleted.Value != int64(2) {
		t.Fatalf("Delete beta = %#v found=%v err=%v", deleted, found, err)
	}
	putInteger(target, beta, 20)
	afterReinsert := target.Entries()

	entry := func(key Object, value int64) Entry {
		return Entry{Key: key, Value: Object{Kind: IntegerKind, Value: value}}
	}
	assertEntries := func(label string, got []Entry, want ...Entry) {
		t.Helper()
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("%s snapshot = %#v, want %#v", label, got, want)
		}
	}
	assertEntries("initial", initial, entry(alpha, 1), entry(beta, 2))
	assertEntries("after CopyFrom", afterCopy, entry(alpha, 10), entry(beta, 2), entry(gamma, 3))
	assertEntries("after delete/reinsert", afterReinsert, entry(alpha, 10), entry(gamma, 3), entry(beta, 20))

	// Mutating an older snapshot must not affect other snapshots or the live dictionary.
	initial[0].Value.Value = int64(99)
	initial = append(initial, entry(gamma, 99))
	assertEntries("initial after caller mutation", initial, entry(alpha, 99), entry(beta, 2), entry(gamma, 99))
	assertEntries("after CopyFrom remains stable", afterCopy, entry(alpha, 10), entry(beta, 2), entry(gamma, 3))
	assertEntries("after reinsert remains stable", afterReinsert, entry(alpha, 10), entry(gamma, 3), entry(beta, 20))
	assertEntries("dictionary current state", target.Entries(), entry(alpha, 10), entry(gamma, 3), entry(beta, 20))
}

func TestDictionaryCopyFromRepeatedMergesPreserveOrderAndSnapshots(t *testing.T) {
	destination, err := NewDictionary(5)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	alpha := Object{Kind: LiteralNameKind, Value: "alpha"}
	beta := Object{Kind: LiteralNameKind, Value: "beta"}
	gamma := Object{Kind: LiteralNameKind, Value: "gamma"}
	delta := Object{Kind: LiteralNameKind, Value: "delta"}
	epsilon := Object{Kind: LiteralNameKind, Value: "epsilon"}

	put := func(dictionary *Dictionary, key Object, value int64) {
		t.Helper()
		if err := dictionary.Put(key, Object{Kind: IntegerKind, Value: value}); err != nil {
			t.Fatalf("Put(%v, %d): %v", key.Value, value, err)
		}
	}
	entry := func(key Object, value int64) Entry {
		return Entry{Key: key, Value: Object{Kind: IntegerKind, Value: value}}
	}
	assertEntries := func(label string, dictionary *Dictionary, want ...Entry) {
		t.Helper()
		if got := dictionary.Entries(); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s entries = %#v, want %#v", label, got, want)
		}
	}

	put(destination, alpha, 1)
	put(destination, beta, 2)
	put(source, beta, 20)
	put(source, gamma, 3)
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("first CopyFrom: %v", err)
	}
	firstSnapshot := destination.Entries()
	assertEntries("after first copy", destination, entry(alpha, 1), entry(beta, 20), entry(gamma, 3))

	// Updating a source key and deleting another source key must not mutate
	// the destination until the next explicit CopyFrom operation.
	put(source, beta, 200)
	if _, found, err := source.Delete(gamma); err != nil || !found {
		t.Fatalf("source Delete gamma: found=%v err=%v", found, err)
	}
	put(source, delta, 4)
	assertEntries("destination before second copy", destination, entry(alpha, 1), entry(beta, 20), entry(gamma, 3))

	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("second CopyFrom: %v", err)
	}
	secondSnapshot := destination.Entries()
	assertEntries("after second copy", destination,
		entry(alpha, 1), entry(beta, 200), entry(gamma, 3), entry(delta, 4))

	// A third source update replaces keys in place and appends only the new key.
	thirdSource, err := NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	put(thirdSource, alpha, 10)
	put(thirdSource, delta, 40)
	put(thirdSource, epsilon, 5)
	if err := destination.CopyFrom(thirdSource); err != nil {
		t.Fatalf("third CopyFrom: %v", err)
	}
	assertEntries("after third copy", destination,
		entry(alpha, 10), entry(beta, 200), entry(gamma, 3), entry(delta, 40), entry(epsilon, 5))

	// Historical snapshots preserve both values and insertion order.
	if !reflect.DeepEqual(firstSnapshot, []Entry{entry(alpha, 1), entry(beta, 20), entry(gamma, 3)}) {
		t.Fatalf("first snapshot changed: %#v", firstSnapshot)
	}
	if !reflect.DeepEqual(secondSnapshot, []Entry{
		entry(alpha, 1), entry(beta, 200), entry(gamma, 3), entry(delta, 4),
	}) {
		t.Fatalf("second snapshot changed: %#v", secondSnapshot)
	}

	// Source and destination remain independently mutable after all merges.
	put(source, beta, 201)
	put(thirdSource, delta, 41)
	assertEntries("destination after source mutations", destination,
		entry(alpha, 10), entry(beta, 200), entry(gamma, 3), entry(delta, 40), entry(epsilon, 5))
	put(destination, beta, 202)
	assertEntries("source after destination mutation", source, entry(beta, 201), entry(delta, 4))
	assertEntries("third source after destination mutation", thirdSource,
		entry(alpha, 10), entry(delta, 41), entry(epsilon, 5))
}

func TestDictionaryCopyFromRepeatedCapacityFailuresAreAtomicAndRecoverable(t *testing.T) {
	destination, err := NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	alpha := Object{Kind: LiteralNameKind, Value: "alpha"}
	beta := Object{Kind: LiteralNameKind, Value: "beta"}
	gamma := Object{Kind: LiteralNameKind, Value: "gamma"}
	local := Object{Kind: LiteralNameKind, Value: "local"}
	put := func(dictionary *Dictionary, key Object, value int64) {
		t.Helper()
		if err := dictionary.Put(key, Object{Kind: IntegerKind, Value: value}); err != nil {
			t.Fatalf("Put(%v, %d): %v", key.Value, value, err)
		}
	}
	want := func(key Object, value int64) Entry {
		return Entry{Key: key, Value: Object{Kind: IntegerKind, Value: value}}
	}

	put(destination, alpha, 1)
	put(destination, beta, 2)
	put(destination, local, 9)
	put(source, beta, 20)
	put(source, gamma, 3)

	before := destination.Entries()
	backing := &destination.entries[0]
	length, capacity := len(destination.entries), cap(destination.entries)
	for attempt := 1; attempt <= 2; attempt++ {
		if err := destination.CopyFrom(source); err == nil {
			t.Fatalf("CopyFrom attempt %d unexpectedly succeeded beyond capacity", attempt)
		}
		if got := destination.Entries(); !reflect.DeepEqual(got, before) {
			t.Fatalf("destination changed after failed attempt %d: got %#v, want %#v", attempt, got, before)
		}
		if len(destination.entries) != length || cap(destination.entries) != capacity || &destination.entries[0] != backing {
			t.Fatalf("destination storage changed after failed attempt %d: len=%d cap=%d", attempt, len(destination.entries), cap(destination.entries))
		}
	}

	// Free one destination-only slot, then retry the same merge. The failed
	// attempts must not have partially applied beta's replacement or gamma.
	if deleted, found, err := destination.Delete(local); err != nil || !found || deleted.Value != int64(9) {
		t.Fatalf("Delete local after failed copies: value=%#v found=%v err=%v", deleted, found, err)
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom after freeing capacity: %v", err)
	}
	got := destination.Entries()
	expected := []Entry{want(alpha, 1), want(beta, 20), want(gamma, 3)}
	if !reflect.DeepEqual(got, expected) {
		t.Fatalf("destination after successful retry = %#v, want %#v", got, expected)
	}
	if destination.Len() != destination.Capacity() {
		t.Fatalf("destination length/capacity = %d/%d, want full capacity", destination.Len(), destination.Capacity())
	}

	// A later over-capacity merge must again be atomic after a successful retry.
	epsilon := Object{Kind: LiteralNameKind, Value: "epsilon"}
	put(source, epsilon, 5)
	before = destination.Entries()
	if err := destination.CopyFrom(source); err == nil {
		t.Fatal("CopyFrom unexpectedly succeeded after source grew beyond capacity")
	}
	if got := destination.Entries(); !reflect.DeepEqual(got, before) {
		t.Fatalf("destination changed after post-recovery capacity failure: got %#v, want %#v", got, before)
	}
}

func TestDictionaryCopyFromRepeatedNumericAliasesNormalizeAtCapacityBoundaries(t *testing.T) {
	destination, err := NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewDictionary(4)
	if err != nil {
		t.Fatal(err)
	}
	integer7 := Object{Kind: IntegerKind, Value: int64(7)}
	real7 := Object{Kind: RealKind, Value: float64(7)}
	integer8 := Object{Kind: IntegerKind, Value: int64(8)}
	real8 := Object{Kind: RealKind, Value: float64(8)}
	integer9 := Object{Kind: IntegerKind, Value: int64(9)}
	name := Object{Kind: LiteralNameKind, Value: "marker"}
	entry := func(key Object, value int64) Entry {
		return Entry{Key: key, Value: Object{Kind: IntegerKind, Value: value}}
	}
	assertEntries := func(label string, dictionary *Dictionary, want ...Entry) {
		t.Helper()
		if got := dictionary.Entries(); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s entries = %#v, want %#v", label, got, want)
		}
	}

	if err := destination.Put(real7, Object{Kind: IntegerKind, Value: int64(70)}); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(name, Object{Kind: IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}
	// Public Put already coalesces numeric aliases. Populate the source's
	// internal entries to model legacy snapshots with mixed Integer/Real keys.
	source.entries = []Entry{
		entry(integer7, 700),
		entry(integer8, 80),
		entry(real7, 701),
		entry(real8, 81),
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("first CopyFrom with aliases: %v", err)
	}
	firstSnapshot := destination.Entries()
	assertEntries("first merge at exact capacity",
		destination, entry(real7, 701), entry(name, 1), entry(integer8, 81))
	if destination.Len() != destination.Capacity() {
		t.Fatalf("Len/Capacity after first merge = %d/%d, want full", destination.Len(), destination.Capacity())
	}

	// Reverse the alias order. The destination keeps its original Real(7)
	// key position and representation, while the last source alias wins.
	source.entries = []Entry{
		entry(real8, 800),
		entry(integer7, 710),
		entry(integer8, 801),
		entry(real7, 711),
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("second CopyFrom with reversed aliases: %v", err)
	}
	secondSnapshot := destination.Entries()
	assertEntries("second merge retains destination key identities and order",
		destination, entry(real7, 711), entry(name, 1), entry(integer8, 801))

	// A third distinct numeric key exceeds capacity. Equivalent aliases for
	// existing keys must still normalize, but the new identity must fail atomically.
	source.entries = append(source.entries, entry(integer9, 90), entry(Object{Kind: RealKind, Value: float64(9)}, 91))
	before := destination.Entries()
	backing := &destination.entries[0]
	length, capacity := len(destination.entries), cap(destination.entries)
	if err := destination.CopyFrom(source); err == nil {
		t.Fatal("CopyFrom with a third distinct numeric key unexpectedly succeeded")
	}
	assertEntries("after over-capacity alias merge", destination, before...)
	if len(destination.entries) != length || cap(destination.entries) != capacity || &destination.entries[0] != backing {
		t.Fatalf("destination storage changed after failed alias merge: len=%d cap=%d", len(destination.entries), cap(destination.entries))
	}
	if !reflect.DeepEqual(firstSnapshot, []Entry{entry(real7, 701), entry(name, 1), entry(integer8, 81)}) {
		t.Fatalf("first snapshot changed after later merges: %#v", firstSnapshot)
	}
	if !reflect.DeepEqual(secondSnapshot, []Entry{entry(real7, 711), entry(name, 1), entry(integer8, 801)}) {
		t.Fatalf("second snapshot changed after failed merge: %#v", secondSnapshot)
	}
}

func TestDictionaryCopyFromNumericExtremeBoundariesAndInvalidNaNAreAtomic(t *testing.T) {
	destination, err := NewDictionary(5)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewDictionary(5)
	if err != nil {
		t.Fatal(err)
	}
	minInteger := Object{Kind: IntegerKind, Value: int64(math.MinInt64)}
	maxInteger := Object{Kind: IntegerKind, Value: int64(math.MaxInt64)}
	adjacentInteger := Object{Kind: IntegerKind, Value: int64((1 << 53) + 1)}
	roundedReal := Object{Kind: RealKind, Value: float64(1 << 53)}
	minReal := Object{Kind: RealKind, Value: -0x1p63}
	upperReal := Object{Kind: RealKind, Value: 0x1p63}
	value := func(n int64) Object { return Object{Kind: IntegerKind, Value: n} }
	entry := func(key Object, n int64) Entry { return Entry{Key: key, Value: value(n)} }
	assertEntries := func(label string, dictionary *Dictionary, want ...Entry) {
		t.Helper()
		if got := dictionary.Entries(); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s entries = %#v, want %#v", label, got, want)
		}
	}

	for _, item := range []Entry{
		entry(minInteger, 1),
		entry(maxInteger, 2),
		entry(adjacentInteger, 3),
		entry(roundedReal, 4),
	} {
		if err := destination.Put(item.Key, item.Value); err != nil {
			t.Fatalf("destination Put(%#v): %v", item.Key, err)
		}
	}

	// MinInt64 and -2^63 are the same key; 2^53 and 2^53+1 are
	// different; +2^63 must not alias MaxInt64.
	source.entries = []Entry{
		entry(minReal, 10),
		entry(Object{Kind: RealKind, Value: float64(1 << 53)}, 20),
		entry(upperReal, 30),
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom numeric extremes: %v", err)
	}
	assertEntries("merged numeric extremes", destination,
		entry(minInteger, 10),
		entry(maxInteger, 2),
		entry(adjacentInteger, 3),
		entry(roundedReal, 20),
		entry(upperReal, 30))
	if destination.Len() != destination.Capacity() {
		t.Fatalf("Len/Capacity = %d/%d, want exact capacity", destination.Len(), destination.Capacity())
	}
	for _, item := range []struct {
		key  Object
		want int64
	}{
		{minInteger, 10}, {minReal, 10},
		{maxInteger, 2}, {upperReal, 30},
		{adjacentInteger, 3}, {roundedReal, 20},
	} {
		got, found, err := destination.Get(item.key)
		if err != nil || !found || got.Value != item.want {
			t.Fatalf("Get(%#v) = %#v found=%v err=%v, want %d", item.key, got, found, err, item.want)
		}
	}

	before := destination.Entries()
	backing := &destination.entries[0]
	length, capacity := len(destination.entries), cap(destination.entries)
	source.entries = []Entry{
		entry(minInteger, 100),
		{Key: Object{Kind: RealKind, Value: math.NaN()}, Value: value(200)},
	}
	if err := destination.CopyFrom(source); err == nil {
		t.Fatal("CopyFrom accepted NaN in an internally assembled source snapshot")
	}
	assertEntries("after rejected NaN source", destination, before...)
	if len(destination.entries) != length || cap(destination.entries) != capacity || &destination.entries[0] != backing {
		t.Fatalf("destination storage changed after NaN rejection: len=%d cap=%d", len(destination.entries), cap(destination.entries))
	}
}

func TestDictionaryCopyFromSignedZeroAliasesFailureDeleteRetryLifecycle(t *testing.T) {
	destination, err := NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewDictionary(4)
	if err != nil {
		t.Fatal(err)
	}
	positiveZero := Object{Kind: RealKind, Value: float64(0)}
	negativeZero := Object{Kind: RealKind, Value: math.Copysign(0, -1)}
	integerZero := Object{Kind: IntegerKind, Value: int64(0)}
	local := Object{Kind: LiteralNameKind, Value: "local"}
	anchor := Object{Kind: LiteralNameKind, Value: "anchor"}
	incoming := Object{Kind: LiteralNameKind, Value: "incoming"}
	value := func(n int64) Object { return Object{Kind: IntegerKind, Value: n} }
	entry := func(key Object, n int64) Entry { return Entry{Key: key, Value: value(n)} }
	assertEntries := func(label string, dictionary *Dictionary, want ...Entry) {
		t.Helper()
		if got := dictionary.Entries(); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s entries = %#v, want %#v", label, got, want)
		}
	}

	if err := destination.Put(negativeZero, value(1)); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(local, value(2)); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(anchor, value(3)); err != nil {
		t.Fatal(err)
	}
	// A legacy source snapshot may contain all three representations of zero.
	// The first key retains the source's canonical position; the last value wins.
	source.entries = []Entry{
		entry(integerZero, 10),
		entry(incoming, 20),
		entry(positiveZero, 11),
		entry(negativeZero, 12),
	}
	before := destination.Entries()
	backing := &destination.entries[0]
	if err := destination.CopyFrom(source); err == nil {
		t.Fatal("CopyFrom with one new key beyond capacity unexpectedly succeeded")
	}
	assertEntries("after capacity failure", destination, before...)
	if &destination.entries[0] != backing || destination.Len() != 3 || destination.Capacity() != 3 {
		t.Fatalf("destination storage/size changed after failure: len=%d cap=%d", destination.Len(), cap(destination.entries))
	}
	for label, key := range map[string]Object{"integer zero": integerZero, "positive zero": positiveZero, "negative zero": negativeZero} {
		got, found, err := destination.Get(key)
		if err != nil || !found || got.Value != int64(1) {
			t.Fatalf("%s after failed copy = %#v found=%v err=%v, want original value", label, got, found, err)
		}
	}

	deleted, found, err := destination.Delete(local)
	if err != nil || !found || deleted.Value != int64(2) {
		t.Fatalf("Delete(local) = %#v found=%v err=%v", deleted, found, err)
	}
	// Free the destination-only slot; retry now fits exactly, and source alias
	// deduplication still picks the last value.
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom after freeing destination-only slot: %v", err)
	}
	assertEntries("after successful retry",
		destination, entry(negativeZero, 12), entry(anchor, 3), entry(incoming, 20))
	if destination.Len() != destination.Capacity() {
		t.Fatalf("Len/Capacity after retry = %d/%d, want exact capacity", destination.Len(), destination.Capacity())
	}
	for label, key := range map[string]Object{"integer zero": integerZero, "positive zero": positiveZero, "negative zero": negativeZero} {
		got, found, err := destination.Get(key)
		if err != nil || !found || got.Value != int64(12) {
			t.Fatalf("%s after retry = %#v found=%v err=%v, want 12", label, got, found, err)
		}
	}

	// A later source round begins with negative zero; the destination's retained
	// Real(-0) key representation and position must remain unchanged.
	source.entries = []Entry{
		entry(negativeZero, 30),
		entry(integerZero, 31),
		entry(positiveZero, 32),
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("repeated zero-alias replacement: %v", err)
	}
	assertEntries("after repeated zero-alias replacement",
		destination, entry(negativeZero, 32), entry(anchor, 3), entry(incoming, 20))
}

func TestDictionaryCopyFromPreservesSharedNestedCompositePayloadsAcrossRetry(t *testing.T) {
	destination, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	sharedKey := Object{Kind: LiteralNameKind, Value: "shared"}
	localKey := Object{Kind: LiteralNameKind, Value: "local"}
	procedureKey := Object{Kind: LiteralNameKind, Value: "procedure"}
	value := func(n int64) Object { return Object{Kind: IntegerKind, Value: n} }

	leafChildren := []Object{value(1)}
	nestedArray := Object{Kind: ArrayKind, Children: leafChildren}
	arrayRoot := Object{Kind: ArrayKind, Children: []Object{nestedArray}}
	procedureRoot := Object{Kind: ProcedureKind, Children: []Object{nestedArray}}

	if err := destination.Put(sharedKey, value(10)); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(localKey, value(20)); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(sharedKey, arrayRoot); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(procedureKey, procedureRoot); err != nil {
		t.Fatal(err)
	}

	before := destination.Entries()
	backing := &destination.entries[0]
	if err := destination.CopyFrom(source); err == nil {
		t.Fatal("CopyFrom unexpectedly succeeded beyond destination capacity")
	}
	if got := destination.Entries(); !reflect.DeepEqual(got, before) {
		t.Fatalf("failed CopyFrom changed destination entries: got %#v, want %#v", got, before)
	}
	if &destination.entries[0] != backing {
		t.Fatal("failed CopyFrom replaced destination backing storage")
	}
	unchanged, found, err := source.Get(sharedKey)
	if err != nil || !found || unchanged.Kind != ArrayKind || unchanged.Children[0].Children[0].Value != int64(1) {
		t.Fatalf("failed CopyFrom changed source composite graph: %#v found=%v err=%v", unchanged, found, err)
	}

	deleted, found, err := destination.Delete(localKey)
	if err != nil || !found || deleted.Value != int64(20) {
		t.Fatalf("Delete(local) = %#v found=%v err=%v", deleted, found, err)
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom after freeing destination slot: %v", err)
	}
	entries := destination.Entries()
	if len(entries) != 2 || entries[0].Key.Value != "shared" || entries[1].Key.Value != "procedure" {
		t.Fatalf("entry order after retry = %#v", entries)
	}

	copiedArray, found, err := destination.Get(sharedKey)
	if err != nil || !found || copiedArray.Kind != ArrayKind {
		t.Fatalf("Get copied array: %#v found=%v err=%v", copiedArray, found, err)
	}
	copiedProcedure, found, err := destination.Get(procedureKey)
	if err != nil || !found || copiedProcedure.Kind != ProcedureKind {
		t.Fatalf("Get copied procedure: %#v found=%v err=%v", copiedProcedure, found, err)
	}
	if &copiedArray.Children[0].Children[0] != &copiedProcedure.Children[0].Children[0] {
		t.Fatal("copied array and procedure no longer share the nested leaf slot")
	}

	// Mutations through the destination's array path must be visible through
	// its procedure path and through the source's original composite objects.
	copiedArray.Children[0].Children[0].Value = int64(42)
	sourceShared, found, err := source.Get(sharedKey)
	if err != nil || !found || sourceShared.Children[0].Children[0].Value != int64(42) {
		t.Fatalf("source did not observe nested destination mutation: %#v found=%v err=%v", sourceShared, found, err)
	}
	destinationProcedure, found, err := destination.Get(procedureKey)
	if err != nil || !found || destinationProcedure.Children[0].Children[0].Value != int64(42) {
		t.Fatalf("procedure path did not observe shared nested mutation: %#v found=%v err=%v", destinationProcedure, found, err)
	}

	// A mutation through the source's procedure path must flow back through
	// the destination's array path as well.
	sourceProcedure, found, err := source.Get(procedureKey)
	if err != nil || !found {
		t.Fatalf("Get source procedure: found=%v err=%v", found, err)
	}
	sourceProcedure.Children[0].Children[0].Value = int64(99)
	destinationArray, found, err := destination.Get(sharedKey)
	if err != nil || !found || destinationArray.Children[0].Children[0].Value != int64(99) {
		t.Fatalf("destination did not observe source nested mutation: %#v found=%v err=%v", destinationArray, found, err)
	}
}

func TestDictionaryCopyFromSharedNestedDictionaryDeleteReinsertAcrossRounds(t *testing.T) {
	shared, err := NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	leftKey := Object{Kind: LiteralNameKind, Value: "left"}
	rightKey := Object{Kind: LiteralNameKind, Value: "right"}
	localKey := Object{Kind: LiteralNameKind, Value: "local"}
	stateKey := Object{Kind: LiteralNameKind, Value: "state"}
	value := func(n int64) Object { return Object{Kind: IntegerKind, Value: n} }

	if err := shared.Put(stateKey, value(1)); err != nil {
		t.Fatal(err)
	}
	sharedValue := Object{Kind: DictionaryKind, Value: shared}
	if err := source.Put(leftKey, sharedValue); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(rightKey, sharedValue); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(leftKey, value(10)); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(localKey, value(20)); err != nil {
		t.Fatal(err)
	}

	// First merge updates the existing key in place and appends the second
	// alias to the same nested dictionary without cloning its identity.
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("first CopyFrom: %v", err)
	}
	entries := destination.Entries()
	if len(entries) != 3 || entries[0].Key.Value != "left" || entries[1].Key.Value != "local" || entries[2].Key.Value != "right" {
		t.Fatalf("first merge order = %#v", entries)
	}
	left, found, err := destination.Get(leftKey)
	if err != nil || !found {
		t.Fatalf("Get left after first merge: found=%v err=%v", found, err)
	}
	right, found, err := destination.Get(rightKey)
	if err != nil || !found {
		t.Fatalf("Get right after first merge: found=%v err=%v", found, err)
	}
	leftNested, leftOK := left.Value.(*Dictionary)
	rightNested, rightOK := right.Value.(*Dictionary)
	if !leftOK || !rightOK || leftNested != shared || rightNested != shared || leftNested != rightNested {
		t.Fatalf("first merge split shared nested identity: left=%p right=%p original=%p", leftNested, rightNested, shared)
	}

	// A second merge must retain destination order and the shared object.
	if err := shared.Put(stateKey, value(2)); err != nil {
		t.Fatal(err)
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("second CopyFrom: %v", err)
	}
	left, _, _ = destination.Get(leftKey)
	right, _, _ = destination.Get(rightKey)
	leftNested, _ = left.Value.(*Dictionary)
	rightNested, _ = right.Value.(*Dictionary)
	if leftNested != rightNested || leftNested != shared {
		t.Fatal("second merge changed shared nested dictionary identity")
	}

	// Removing and reinserting one outer key must not retarget the remaining
	// outer key, the source aliases, or the original nested dictionary.
	if _, found, err := destination.Delete(leftKey); err != nil || !found {
		t.Fatalf("Delete(left): found=%v err=%v", found, err)
	}
	replacement, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := replacement.Put(stateKey, value(7)); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(leftKey, Object{Kind: DictionaryKind, Value: replacement}); err != nil {
		t.Fatalf("reinsert left with replacement: %v", err)
	}

	right, found, err = destination.Get(rightKey)
	if err != nil || !found {
		t.Fatalf("Get right after reinsert: found=%v err=%v", found, err)
	}
	rightNested, ok := right.Value.(*Dictionary)
	if !ok || rightNested != shared || rightNested == replacement {
		t.Fatalf("right reference changed after left reinsert: %p (%T), want shared %p", rightNested, right.Value, shared)
	}
	if err := rightNested.Put(stateKey, value(99)); err != nil {
		t.Fatal(err)
	}
	sourceLeft, found, err := source.Get(leftKey)
	if err != nil || !found {
		t.Fatalf("Get source left: found=%v err=%v", found, err)
	}
	sourceNested, ok := sourceLeft.Value.(*Dictionary)
	if !ok || sourceNested != shared {
		t.Fatalf("source alias lost shared identity: %p (%T), want %p", sourceNested, sourceLeft.Value, shared)
	}
	updated, found, err := sourceNested.Get(stateKey)
	if err != nil || !found || updated.Value != int64(99) {
		t.Fatalf("source alias did not observe mutation through destination right: %#v found=%v err=%v", updated, found, err)
	}
	replacementValue, found, err := replacement.Get(stateKey)
	if err != nil || !found || replacementValue.Value != int64(7) {
		t.Fatalf("replacement dictionary was unexpectedly mutated: %#v found=%v err=%v", replacementValue, found, err)
	}
}

func TestDictionaryCopyFromMixedCompositeCycleCapacityRetryAndEdgeRemoval(t *testing.T) {
	root, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	second, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	third, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}

	programKey := Object{Kind: LiteralNameKind, Value: "program"}
	metadataKey := Object{Kind: LiteralNameKind, Value: "metadata"}
	secondNextKey := Object{Kind: LiteralNameKind, Value: "next"}
	thirdNextKey := Object{Kind: LiteralNameKind, Value: "next"}
	stateKey := Object{Kind: LiteralNameKind, Value: "state"}
	localKey := Object{Kind: LiteralNameKind, Value: "local"}
	value := func(n int64) Object { return Object{Kind: IntegerKind, Value: n} }

	// root -> Procedure -> Array -> second -> third -> root
	array := Object{Kind: ArrayKind, Children: []Object{
		{Kind: DictionaryKind, Value: second},
	}}
	procedure := Object{Kind: ProcedureKind, Children: []Object{array}}
	if err := root.Put(programKey, procedure); err != nil {
		t.Fatal(err)
	}
	if err := second.Put(secondNextKey, Object{Kind: DictionaryKind, Value: third}); err != nil {
		t.Fatal(err)
	}
	if err := third.Put(thirdNextKey, Object{Kind: DictionaryKind, Value: root}); err != nil {
		t.Fatal(err)
	}
	if err := third.Put(stateKey, value(1)); err != nil {
		t.Fatal(err)
	}
	if err := root.Put(metadataKey, value(2)); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(localKey, value(9)); err != nil {
		t.Fatal(err)
	}

	before := destination.Entries()
	backing := &destination.entries[0]
	if err := destination.CopyFrom(root); err == nil {
		t.Fatal("CopyFrom unexpectedly succeeded beyond destination capacity")
	}
	if !reflect.DeepEqual(destination.Entries(), before) {
		t.Fatalf("failed CopyFrom changed destination: got %#v, want %#v", destination.Entries(), before)
	}
	if &destination.entries[0] != backing {
		t.Fatal("failed CopyFrom replaced destination backing storage")
	}
	if root.Len() != 2 || second.Len() != 1 || third.Len() != 2 {
		t.Fatalf("failed CopyFrom changed cycle node sizes: root=%d second=%d third=%d", root.Len(), second.Len(), third.Len())
	}

	if _, found, err := destination.Delete(localKey); err != nil || !found {
		t.Fatalf("Delete(local): found=%v err=%v", found, err)
	}
	if err := destination.CopyFrom(root); err != nil {
		t.Fatalf("CopyFrom after freeing capacity: %v", err)
	}
	entries := destination.Entries()
	if len(entries) != 2 || entries[0].Key.Value != "program" || entries[1].Key.Value != "metadata" {
		t.Fatalf("destination order after retry = %#v", entries)
	}

	copiedProgram, found, err := destination.Get(programKey)
	if err != nil || !found || copiedProgram.Kind != ProcedureKind {
		t.Fatalf("Get copied program: %#v found=%v err=%v", copiedProgram, found, err)
	}
	copiedSecond, ok := copiedProgram.Children[0].Children[0].Value.(*Dictionary)
	if !ok || copiedSecond != second {
		t.Fatalf("procedure/array edge identity = %p (%T), want second %p", copiedSecond, copiedProgram.Children[0].Children[0].Value, second)
	}
	next, found, err := copiedSecond.Get(secondNextKey)
	if err != nil || !found {
		t.Fatalf("second -> third: found=%v err=%v", found, err)
	}
	copiedThird, ok := next.Value.(*Dictionary)
	if !ok || copiedThird != third {
		t.Fatalf("second -> third identity = %p (%T), want third %p", copiedThird, next.Value, third)
	}
	back, found, err := copiedThird.Get(thirdNextKey)
	if err != nil || !found {
		t.Fatalf("third -> root: found=%v err=%v", found, err)
	}
	backRoot, ok := back.Value.(*Dictionary)
	if !ok || backRoot != root {
		t.Fatalf("third -> root identity = %p (%T), want source root %p", backRoot, back.Value, root)
	}

	// Mutate through the destination's composite path and observe it at the
	// source cycle endpoint; then remove only the root's outer edge.
	if err := copiedThird.Put(stateKey, value(42)); err != nil {
		t.Fatal(err)
	}
	state, found, err := third.Get(stateKey)
	if err != nil || !found || state.Value != int64(42) {
		t.Fatalf("shared cycle mutation not visible: %#v found=%v err=%v", state, found, err)
	}
	if _, found, err := destination.Delete(programKey); err != nil || !found {
		t.Fatalf("remove destination program edge: found=%v err=%v", found, err)
	}
	if root.Len() != 2 || second.Len() != 1 || third.Len() != 2 {
		t.Fatalf("removing destination edge mutated source graph: root=%d second=%d third=%d", root.Len(), second.Len(), third.Len())
	}

	// Break the actual cycle explicitly, one edge at a time, and ensure the
	// remaining composite path can still be traversed until its edge is removed.
	if _, found, err := third.Delete(thirdNextKey); err != nil || !found {
		t.Fatalf("remove third -> root edge: found=%v err=%v", found, err)
	}
	if _, found, err := second.Delete(secondNextKey); err != nil || !found {
		t.Fatalf("remove second -> third edge: found=%v err=%v", found, err)
	}
	if _, found, err := root.Delete(programKey); err != nil || !found {
		t.Fatalf("remove root composite edge: found=%v err=%v", found, err)
	}
	if _, found, err := root.Delete(metadataKey); err != nil || !found {
		t.Fatalf("remove root metadata edge: found=%v err=%v", found, err)
	}
}

func TestDictionaryCopyFromSharedCycleAliasesDeleteReinsertAndReconcile(t *testing.T) {
	source, err := NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	shared, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}

	leftKey := Object{Kind: LiteralNameKind, Value: "left"}
	rightKey := Object{Kind: LiteralNameKind, Value: "right"}
	ownerKey := Object{Kind: LiteralNameKind, Value: "owner"}
	stateKey := Object{Kind: LiteralNameKind, Value: "state"}
	localKey := Object{Kind: LiteralNameKind, Value: "local"}
	value := func(n int64) Object { return Object{Kind: IntegerKind, Value: n} }

	sharedValue := Object{Kind: DictionaryKind, Value: shared}
	if err := source.Put(leftKey, sharedValue); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(rightKey, sharedValue); err != nil {
		t.Fatal(err)
	}
	if err := shared.Put(ownerKey, Object{Kind: DictionaryKind, Value: source}); err != nil {
		t.Fatal(err)
	}
	if err := shared.Put(stateKey, value(1)); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(localKey, value(9)); err != nil {
		t.Fatal(err)
	}

	before := destination.Entries()
	backing := &destination.entries[0]
	if err := destination.CopyFrom(source); err == nil {
		t.Fatal("CopyFrom unexpectedly succeeded beyond destination capacity")
	}
	if !reflect.DeepEqual(destination.Entries(), before) {
		t.Fatalf("failed CopyFrom changed destination entries: got %#v, want %#v", destination.Entries(), before)
	}
	if &destination.entries[0] != backing {
		t.Fatal("failed CopyFrom replaced destination backing storage")
	}
	owner, found, err := shared.Get(ownerKey)
	if err != nil || !found {
		t.Fatalf("Get shared owner after failure: found=%v err=%v", found, err)
	}
	ownerSource, ok := owner.Value.(*Dictionary)
	if !ok || ownerSource != source {
		t.Fatalf("failed CopyFrom changed cycle owner: %p (%T), want source %p", ownerSource, owner.Value, source)
	}

	if _, found, err := destination.Delete(localKey); err != nil || !found {
		t.Fatalf("Delete(local): found=%v err=%v", found, err)
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom after freeing capacity: %v", err)
	}
	entries := destination.Entries()
	if len(entries) != 2 || entries[0].Key.Value != "left" || entries[1].Key.Value != "right" {
		t.Fatalf("destination order after retry: %#v", entries)
	}
	left, found, err := destination.Get(leftKey)
	if err != nil || !found {
		t.Fatalf("Get left: found=%v err=%v", found, err)
	}
	right, found, err := destination.Get(rightKey)
	if err != nil || !found {
		t.Fatalf("Get right: found=%v err=%v", found, err)
	}
	leftShared, leftOK := left.Value.(*Dictionary)
	rightShared, rightOK := right.Value.(*Dictionary)
	if !leftOK || !rightOK || leftShared != shared || rightShared != shared || leftShared != rightShared {
		t.Fatalf("destination aliases lost shared identity: left=%p right=%p expected=%p", leftShared, rightShared, shared)
	}

	if _, found, err := destination.Delete(leftKey); err != nil || !found {
		t.Fatalf("Delete(left): found=%v err=%v", found, err)
	}
	right, found, err = destination.Get(rightKey)
	if err != nil || !found {
		t.Fatalf("remaining right alias after delete: found=%v err=%v", found, err)
	}
	rightShared, rightOK = right.Value.(*Dictionary)
	if !rightOK || rightShared != shared {
		t.Fatalf("remaining alias changed identity: %p (%T), want %p", rightShared, right.Value, shared)
	}
	if err := rightShared.Put(stateKey, value(42)); err != nil {
		t.Fatal(err)
	}
	state, found, err := shared.Get(stateKey)
	if err != nil || !found || state.Value != int64(42) {
		t.Fatalf("shared node mutation missing: %#v found=%v err=%v", state, found, err)
	}
	owner, found, err = rightShared.Get(ownerKey)
	if err != nil || !found {
		t.Fatalf("Get owner after deleting one destination alias: found=%v err=%v", found, err)
	}
	ownerSource, ok = owner.Value.(*Dictionary)
	if !ok || ownerSource != source {
		t.Fatalf("remaining cycle edge changed owner: %p (%T), want source %p", ownerSource, owner.Value, source)
	}

	replacement, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := replacement.Put(stateKey, value(7)); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(leftKey, Object{Kind: DictionaryKind, Value: replacement}); err != nil {
		t.Fatalf("reinsert left replacement: %v", err)
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("reconcile destination from source: %v", err)
	}
	entries = destination.Entries()
	if len(entries) != 2 || entries[0].Key.Value != "right" || entries[1].Key.Value != "left" {
		t.Fatalf("reconciled destination order: %#v", entries)
	}
	left, found, err = destination.Get(leftKey)
	if err != nil || !found {
		t.Fatalf("Get left after reconciliation: found=%v err=%v", found, err)
	}
	right, found, err = destination.Get(rightKey)
	if err != nil || !found {
		t.Fatalf("Get right after reconciliation: found=%v err=%v", found, err)
	}
	leftShared, leftOK = left.Value.(*Dictionary)
	rightShared, rightOK = right.Value.(*Dictionary)
	if !leftOK || !rightOK || leftShared != shared || rightShared != shared || leftShared != rightShared {
		t.Fatalf("reconciliation did not restore source alias graph: left=%p right=%p expected=%p", leftShared, rightShared, shared)
	}
	if replacement == shared {
		t.Fatal("replacement unexpectedly aliases original shared node")
	}
	state, found, err = replacement.Get(stateKey)
	if err != nil || !found || state.Value != int64(7) {
		t.Fatalf("reconciliation mutated detached replacement: %#v found=%v err=%v", state, found, err)
	}

	// Break the cycle after all assertions so the test leaves no live cycle
	// reachable through the local fixture.
	if _, found, err := shared.Delete(ownerKey); err != nil || !found {
		t.Fatalf("break shared -> source cycle edge: found=%v err=%v", found, err)
	}
	if _, found, err := source.Delete(leftKey); err != nil || !found {
		t.Fatalf("remove source left edge: found=%v err=%v", found, err)
	}
	if _, found, err := source.Delete(rightKey); err != nil || !found {
		t.Fatalf("remove source right edge: found=%v err=%v", found, err)
	}
}

// TestDictionaryCopyFromPreservesCompositeSliceSharingAndObjectMetadata verifies
// CopyFrom keeps Object metadata and the documented shallow Children-slice
// sharing while detaching the dictionary's top-level entry storage.
func TestDictionaryCopyFromPreservesCompositeSliceSharingAndObjectMetadata(t *testing.T) {
	source, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}

	key := Object{Kind: LiteralNameKind, Value: "composite"}
	start := lexer.Position{Offset: 12, Line: 2, Column: 4}
	end := lexer.Position{Offset: 29, Line: 2, Column: 21}
	children := []Object{
		{Kind: IntegerKind, Value: int64(11)},
		{Kind: StringKind, Value: "shared"},
	}
	composite := Object{
		Kind:       ArrayKind,
		Executable: true,
		Start:      start,
		End:        end,
		Children:   children,
	}
	if err := source.Put(key, composite); err != nil {
		t.Fatal(err)
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom composite: %v", err)
	}

	copied, found, err := destination.Get(key)
	if err != nil || !found {
		t.Fatalf("Get copied composite: found=%v err=%v", found, err)
	}
	if copied.Kind != composite.Kind || copied.Executable != composite.Executable ||
		copied.Start != start || copied.End != end {
		t.Fatalf("copied composite metadata = %#v, want kind/executable/positions preserved", copied)
	}
	if len(copied.Children) != 2 || &copied.Children[0] != &children[0] {
		t.Fatalf("copied Children storage = %#v, want shared two-element slice", copied.Children)
	}

	// Mutations through either Object slice remain visible through the other.
	children[0].Value = int64(22)
	if copied.Children[0].Value != int64(22) {
		t.Fatalf("source child mutation not visible in destination: %#v", copied.Children[0])
	}
	copied.Children[1].Value = "updated"
	if children[1].Value != "updated" {
		t.Fatalf("destination child mutation not visible in source: %#v", children[1])
	}

	// Replacing the source's top-level value changes its entry, not the
	// already-copied Object header or the shared child storage.
	replacement := Object{Kind: ArrayKind, Children: []Object{{Kind: BooleanKind, Value: true}}}
	if err := source.Put(key, replacement); err != nil {
		t.Fatalf("replace source composite: %v", err)
	}
	afterReplacement, found, err := destination.Get(key)
	if err != nil || !found {
		t.Fatalf("Get destination after source replacement: found=%v err=%v", found, err)
	}
	if afterReplacement.Executable != composite.Executable ||
		afterReplacement.Start != start || afterReplacement.End != end ||
		len(afterReplacement.Children) != 2 || afterReplacement.Children[0].Value != int64(22) {
		t.Fatalf("source top-level replacement leaked into destination: %#v", afterReplacement)
	}

	// The entry slice itself is detached: changing a returned snapshot's
	// Object header cannot replace the dictionary's stored value.
	snapshot := destination.Entries()
	snapshot[0].Value = replacement
	stored, found, err := destination.Get(key)
	if err != nil || !found {
		t.Fatalf("Get destination after snapshot edit: found=%v err=%v", found, err)
	}
	if stored.Kind != ArrayKind || stored.Executable != composite.Executable ||
		len(stored.Children) != 2 || stored.Children[1].Value != "updated" {
		t.Fatalf("detached entry snapshot changed stored composite: %#v", stored)
	}
}

// TestDictionaryCopyFromCompositeChildrenAppendBoundaries documents that
// CopyFrom copies the Children slice header by value: lengths and capacities
// can diverge, while elements remain shared only as long as backing storage is.
func TestDictionaryCopyFromCompositeChildrenAppendBoundaries(t *testing.T) {
	t.Run("append within shared capacity", func(t *testing.T) {
		children := make([]Object, 2, 4)
		children[0] = Object{Kind: IntegerKind, Value: int64(1)}
		children[1] = Object{Kind: IntegerKind, Value: int64(2)}
		source, err := NewDictionary(1)
		if err != nil {
			t.Fatal(err)
		}
		destination, err := NewDictionary(1)
		if err != nil {
			t.Fatal(err)
		}
		key := Object{Kind: LiteralNameKind, Value: "items"}
		if err := source.Put(key, Object{Kind: ArrayKind, Children: children}); err != nil {
			t.Fatal(err)
		}
		if err := destination.CopyFrom(source); err != nil {
			t.Fatal(err)
		}

		sourceValue, found, err := source.Get(key)
		if err != nil || !found {
			t.Fatalf("Get source: found=%v err=%v", found, err)
		}
		destinationValue, found, err := destination.Get(key)
		if err != nil || !found {
			t.Fatalf("Get destination: found=%v err=%v", found, err)
		}
		if len(sourceValue.Children) != 2 || len(destinationValue.Children) != 2 ||
			cap(sourceValue.Children) != 4 || cap(destinationValue.Children) != 4 {
			t.Fatalf("initial slice headers source len/cap=%d/%d destination=%d/%d",
				len(sourceValue.Children), cap(sourceValue.Children),
				len(destinationValue.Children), cap(destinationValue.Children))
		}

		sourceValue.Children = append(sourceValue.Children, Object{Kind: IntegerKind, Value: int64(3)})
		if len(sourceValue.Children) != 3 || len(destinationValue.Children) != 2 {
			t.Fatalf("append changed copied slice lengths: source=%d destination=%d",
				len(sourceValue.Children), len(destinationValue.Children))
		}
		// The destination retains its original length, but its spare capacity
		// still points at the same backing array and therefore sees the element.
		destinationExtended := destinationValue.Children[:3]
		if got := destinationExtended[2].Value; got != int64(3) {
			t.Fatalf("shared backing slot after source append = %#v, want 3", got)
		}

		// Extend the destination header to include the slot already written
		// through the source header, then append into the next shared slot.
		destinationValue.Children = destinationValue.Children[:3]
		destinationValue.Children = append(destinationValue.Children, Object{Kind: IntegerKind, Value: int64(4)})
		if len(destinationValue.Children) != 4 || len(sourceValue.Children) != 3 {
			t.Fatalf("destination append changed slice lengths: source=%d destination=%d",
				len(sourceValue.Children), len(destinationValue.Children))
		}
		sourceExtended := sourceValue.Children[:4]
		if got := sourceExtended[3].Value; got != int64(4) {
			t.Fatalf("shared backing slot after destination append = %#v, want 4", got)
		}
	})

	t.Run("append beyond capacity detaches backing storage", func(t *testing.T) {
		children := make([]Object, 2, 2)
		children[0] = Object{Kind: IntegerKind, Value: int64(10)}
		children[1] = Object{Kind: IntegerKind, Value: int64(20)}
		source, err := NewDictionary(1)
		if err != nil {
			t.Fatal(err)
		}
		destination, err := NewDictionary(1)
		if err != nil {
			t.Fatal(err)
		}
		key := Object{Kind: LiteralNameKind, Value: "fixed"}
		if err := source.Put(key, Object{Kind: ProcedureKind, Children: children}); err != nil {
			t.Fatal(err)
		}
		if err := destination.CopyFrom(source); err != nil {
			t.Fatal(err)
		}

		sourceValue, found, err := source.Get(key)
		if err != nil || !found {
			t.Fatalf("Get source: found=%v err=%v", found, err)
		}
		destinationValue, found, err := destination.Get(key)
		if err != nil || !found {
			t.Fatalf("Get destination: found=%v err=%v", found, err)
		}
		if cap(sourceValue.Children) != 2 || cap(destinationValue.Children) != 2 {
			t.Fatalf("initial capacities source=%d destination=%d",
				cap(sourceValue.Children), cap(destinationValue.Children))
		}

		oldDestinationBacking := &destinationValue.Children[0]
		sourceValue.Children = append(sourceValue.Children, Object{Kind: IntegerKind, Value: int64(30)})
		if len(sourceValue.Children) != 3 || len(destinationValue.Children) != 2 {
			t.Fatalf("append lengths source=%d destination=%d",
				len(sourceValue.Children), len(destinationValue.Children))
		}
		if &destinationValue.Children[0] != oldDestinationBacking {
			t.Fatal("destination unexpectedly changed its backing storage")
		}
		if got := destinationValue.Children[1].Value; got != int64(20) {
			t.Fatalf("destination existing element changed after source reallocation: %#v", got)
		}
		sourceValue.Children[0].Value = int64(99)
		if got := destinationValue.Children[0].Value; got != int64(10) {
			t.Fatalf("destination observed mutation after source reallocation: %#v", got)
		}
	})

	t.Run("shared append then one-sided reallocation detaches", func(t *testing.T) {
		children := make([]Object, 2, 3)
		children[0] = Object{Kind: IntegerKind, Value: int64(1)}
		children[1] = Object{Kind: IntegerKind, Value: int64(2)}
		source, err := NewDictionary(1)
		if err != nil {
			t.Fatal(err)
		}
		destination, err := NewDictionary(1)
		if err != nil {
			t.Fatal(err)
		}
		key := Object{Kind: LiteralNameKind, Value: "staged"}
		if err := source.Put(key, Object{Kind: ArrayKind, Children: children}); err != nil {
			t.Fatal(err)
		}
		if err := destination.CopyFrom(source); err != nil {
			t.Fatal(err)
		}
		sourceValue, found, err := source.Get(key)
		if err != nil || !found {
			t.Fatalf("Get source: found=%v err=%v", found, err)
		}
		destinationValue, found, err := destination.Get(key)
		if err != nil || !found {
			t.Fatalf("Get destination: found=%v err=%v", found, err)
		}
		oldBacking := &sourceValue.Children[0]
		if oldBacking != &destinationValue.Children[0] {
			t.Fatal("CopyFrom did not preserve initial Children backing storage")
		}

		// Consume the single spare slot while both headers still share storage.
		sourceValue.Children = append(sourceValue.Children, Object{Kind: IntegerKind, Value: int64(3)})
		destinationValue.Children = destinationValue.Children[:3]
		if got := destinationValue.Children[2].Value; got != int64(3) {
			t.Fatalf("destination did not observe in-capacity append: %#v", got)
		}

		// The next append exceeds capacity and must allocate a new backing array.
		destinationValue.Children = append(destinationValue.Children, Object{Kind: IntegerKind, Value: int64(4)})
		if len(destinationValue.Children) != 4 || len(sourceValue.Children) != 3 {
			t.Fatalf("lengths after one-sided growth source=%d destination=%d", len(sourceValue.Children), len(destinationValue.Children))
		}
		if &destinationValue.Children[0] == oldBacking {
			t.Fatal("destination retained old backing storage after capacity overflow")
		}
		if &sourceValue.Children[0] != oldBacking {
			t.Fatal("source unexpectedly detached during destination growth")
		}
		if got := sourceValue.Children[2].Value; got != int64(3) {
			t.Fatalf("old shared backing slot changed after destination reallocation: %#v", got)
		}

		destinationValue.Children[0].Value = int64(40)
		sourceValue.Children[0].Value = int64(10)
		if got := destinationValue.Children[0].Value; got != int64(40) {
			t.Fatalf("destination mutation lost after detachment: %#v", got)
		}
		if got := sourceValue.Children[0].Value; got != int64(10) {
			t.Fatalf("source mutation lost on old backing: %#v", got)
		}
		if got := destinationValue.Children[2].Value; got != int64(3) {
			t.Fatalf("destination lost copied old slot after detachment: %#v", got)
		}
	})

	t.Run("nested header growth follows parent slot sharing boundary", func(t *testing.T) {
		inner := make([]Object, 1, 1)
		inner[0] = Object{Kind: IntegerKind, Value: int64(11)}
		outer := make([]Object, 1, 2)
		outer[0] = Object{Kind: ProcedureKind, Children: inner}
		source, err := NewDictionary(1)
		if err != nil {
			t.Fatal(err)
		}
		destination, err := NewDictionary(1)
		if err != nil {
			t.Fatal(err)
		}
		key := Object{Kind: LiteralNameKind, Value: "nested"}
		if err := source.Put(key, Object{Kind: ArrayKind, Children: outer}); err != nil {
			t.Fatal(err)
		}
		if err := destination.CopyFrom(source); err != nil {
			t.Fatal(err)
		}
		sourceValue, found, err := source.Get(key)
		if err != nil || !found {
			t.Fatalf("Get source: found=%v err=%v", found, err)
		}
		destinationValue, found, err := destination.Get(key)
		if err != nil || !found {
			t.Fatalf("Get destination: found=%v err=%v", found, err)
		}

		// Growing a local copy of the nested slice header reallocates that
		// nested slice but does not implicitly write the new header to its parent.
		grownProcedure := sourceValue.Children[0]
		oldNestedBacking := &grownProcedure.Children[0]
		grownProcedure.Children = append(grownProcedure.Children, Object{Kind: IntegerKind, Value: int64(12)})
		if &grownProcedure.Children[0] == oldNestedBacking {
			t.Fatal("nested append beyond capacity did not allocate new storage")
		}
		if len(sourceValue.Children[0].Children) != 1 || len(destinationValue.Children[0].Children) != 1 {
			t.Fatal("local nested slice-header growth unexpectedly rewrote parent slot")
		}

		// Writing the updated Object into the still-shared outer Children slot
		// makes the new nested header visible through both dictionary values.
		sourceValue.Children[0] = grownProcedure
		if len(destinationValue.Children[0].Children) != 2 ||
			destinationValue.Children[0].Children[1].Value != int64(12) {
			t.Fatalf("parent-slot writeback was not visible through destination: %#v", destinationValue.Children[0])
		}
		grownProcedure.Children[0].Value = int64(21)
		if got := destinationValue.Children[0].Children[0].Value; got != int64(21) {
			t.Fatalf("nested payload mutation not shared after parent-slot writeback: %#v", got)
		}

		// Reallocate the outer Children slice. Its new slots are no longer
		// shared with the destination's original outer backing array.
		oldOuterBacking := &destinationValue.Children[0]
		sourceValue.Children = append(sourceValue.Children,
			Object{Kind: IntegerKind, Value: int64(13)},
			Object{Kind: IntegerKind, Value: int64(14)},
		)
		if len(sourceValue.Children) != 3 || len(destinationValue.Children) != 1 {
			t.Fatalf("outer growth lengths source=%d destination=%d", len(sourceValue.Children), len(destinationValue.Children))
		}
		if &sourceValue.Children[0] == oldOuterBacking {
			t.Fatal("outer append beyond capacity did not detach source storage")
		}
		sourceValue.Children[0] = Object{Kind: ProcedureKind, Children: []Object{{Kind: IntegerKind, Value: int64(99)}}}
		if got := destinationValue.Children[0].Children[0].Value; got != int64(21) {
			t.Fatalf("outer slot replacement after detach leaked to destination: %#v", got)
		}
	})

}

// TestDictionaryCopyFromMultiHopCompositeReferenceConsistency verifies that
// successive shallow CopyFrom operations preserve nested Dictionary identity,
// while later top-level replacements remain isolated until explicitly copied.
func TestDictionaryCopyFromMultiHopCompositeReferenceConsistency(t *testing.T) {
	source, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	middle, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	shared, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	stateKey := Object{Kind: LiteralNameKind, Value: "state"}
	linkKey := Object{Kind: LiteralNameKind, Value: "link"}
	if err := shared.Put(stateKey, Object{Kind: IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(linkKey, Object{Kind: DictionaryKind, Value: shared}); err != nil {
		t.Fatal(err)
	}

	if err := middle.CopyFrom(source); err != nil {
		t.Fatalf("middle.CopyFrom(source): %v", err)
	}
	if err := destination.CopyFrom(middle); err != nil {
		t.Fatalf("destination.CopyFrom(middle): %v", err)
	}

	getNested := func(t *testing.T, owner *Dictionary, label string) *Dictionary {
		t.Helper()
		value, found, err := owner.Get(linkKey)
		if err != nil || !found {
			t.Fatalf("%s Get link: found=%v err=%v", label, found, err)
		}
		nested, ok := value.Value.(*Dictionary)
		if !ok || nested == nil {
			t.Fatalf("%s link payload = %T, want non-nil *Dictionary", label, value.Value)
		}
		return nested
	}
	sourceNested := getNested(t, source, "source")
	middleNested := getNested(t, middle, "middle")
	destinationNested := getNested(t, destination, "destination")
	if sourceNested != shared || middleNested != shared || destinationNested != shared {
		t.Fatalf("multi-hop CopyFrom changed nested identity: source=%p middle=%p destination=%p shared=%p",
			sourceNested, middleNested, destinationNested, shared)
	}

	// Mutations through the deepest shared node are visible through every
	// copied root because each composite Object retains the same pointer.
	if err := destinationNested.Put(stateKey, Object{Kind: IntegerKind, Value: int64(2)}); err != nil {
		t.Fatalf("mutate shared nested dictionary: %v", err)
	}
	for label, nested := range map[string]*Dictionary{
		"source": sourceNested, "middle": middleNested, "destination": destinationNested,
	} {
		state, found, err := nested.Get(stateKey)
		if err != nil || !found || state.Value != int64(2) {
			t.Fatalf("%s shared state = %#v found=%v err=%v", label, state, found, err)
		}
	}

	// Replacing the middle root's entry does not rewrite either earlier copy.
	replacement, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	if err := replacement.Put(stateKey, Object{Kind: IntegerKind, Value: int64(10)}); err != nil {
		t.Fatal(err)
	}
	if err := middle.Put(linkKey, Object{Kind: DictionaryKind, Value: replacement}); err != nil {
		t.Fatalf("replace middle link: %v", err)
	}
	if got := getNested(t, source, "source after replacement"); got != shared {
		t.Fatalf("source link changed after middle replacement: %p", got)
	}
	if got := getNested(t, destination, "destination before reconciliation"); got != shared {
		t.Fatalf("destination link changed before reconciliation: %p", got)
	}
	if got := getNested(t, middle, "middle after replacement"); got != replacement {
		t.Fatalf("middle replacement identity = %p, want %p", got, replacement)
	}

	// A later copy reconciles the destination to the replacement without
	// changing the source's earlier snapshot.
	if err := destination.CopyFrom(middle); err != nil {
		t.Fatalf("destination.CopyFrom(middle) after replacement: %v", err)
	}
	if got := getNested(t, destination, "destination after reconciliation"); got != replacement {
		t.Fatalf("destination did not adopt replacement identity: %p, want %p", got, replacement)
	}
	if got := getNested(t, source, "source remains detached"); got != shared {
		t.Fatalf("source unexpectedly adopted replacement: %p, want %p", got, shared)
	}

	if err := replacement.Put(stateKey, Object{Kind: IntegerKind, Value: int64(20)}); err != nil {
		t.Fatal(err)
	}
	reconciledState, found, err := getNested(t, destination, "destination final").Get(stateKey)
	if err != nil || !found || reconciledState.Value != int64(20) {
		t.Fatalf("destination replacement state = %#v found=%v err=%v", reconciledState, found, err)
	}
	originalState, found, err := shared.Get(stateKey)
	if err != nil || !found || originalState.Value != int64(2) {
		t.Fatalf("original shared state changed after replacement mutation = %#v found=%v err=%v",
			originalState, found, err)
	}
}

// TestDictionaryCopyFromNestedCompositeMutationAndReplacementIsolation covers
// mixed Array → Procedure → Dictionary graphs copied through Dictionary values.
func TestDictionaryCopyFromNestedCompositeMutationAndReplacementIsolation(t *testing.T) {
	source, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	nested, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	stateKey := Object{Kind: LiteralNameKind, Value: "state"}
	rootKey := Object{Kind: LiteralNameKind, Value: "graph"}
	if err := nested.Put(stateKey, Object{Kind: IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}

	leaf := Object{Kind: DictionaryKind, Value: nested}
	procedure := Object{Kind: ProcedureKind, Children: []Object{leaf}}
	root := Object{Kind: ArrayKind, Children: []Object{procedure}}
	if err := source.Put(rootKey, root); err != nil {
		t.Fatal(err)
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("destination.CopyFrom(source): %v", err)
	}

	getGraph := func(t *testing.T, owner *Dictionary, label string) Object {
		t.Helper()
		value, found, err := owner.Get(rootKey)
		if err != nil || !found {
			t.Fatalf("%s Get graph: found=%v err=%v", label, found, err)
		}
		if value.Kind != ArrayKind || len(value.Children) != 1 {
			t.Fatalf("%s root = %#v, want one-child Array", label, value)
		}
		proc := value.Children[0]
		if proc.Kind != ProcedureKind || len(proc.Children) != 1 {
			t.Fatalf("%s procedure = %#v, want one-child Procedure", label, proc)
		}
		dictObject := proc.Children[0]
		if dictObject.Kind != DictionaryKind {
			t.Fatalf("%s leaf kind = %v, want Dictionary", label, dictObject.Kind)
		}
		dict, ok := dictObject.Value.(*Dictionary)
		if !ok || dict == nil {
			t.Fatalf("%s leaf payload = %T, want non-nil *Dictionary", label, dictObject.Value)
		}
		return value
	}
	sourceGraph := getGraph(t, source, "source")
	destinationGraph := getGraph(t, destination, "destination")
	sourceLeaf := sourceGraph.Children[0].Children[0].Value.(*Dictionary)
	destinationLeaf := destinationGraph.Children[0].Children[0].Value.(*Dictionary)
	if sourceLeaf != nested || destinationLeaf != nested || sourceLeaf != destinationLeaf {
		t.Fatalf("nested dictionary identity differs: source=%p destination=%p nested=%p",
			sourceLeaf, destinationLeaf, nested)
	}
	if &sourceGraph.Children[0] != &destinationGraph.Children[0] {
		t.Fatal("root Array children backing storage was not shared")
	}

	// Mutate at each composite layer: the nested slice storage and Dictionary
	// pointer are shared, so both root snapshots observe the changes.
	sourceGraph.Children[0].Children[0].Executable = true
	if !destinationGraph.Children[0].Children[0].Executable {
		t.Fatal("Procedure child metadata mutation was not visible in destination")
	}
	if err := destinationLeaf.Put(stateKey, Object{Kind: IntegerKind, Value: int64(2)}); err != nil {
		t.Fatalf("mutate nested dictionary through destination: %v", err)
	}
	state, found, err := sourceLeaf.Get(stateKey)
	if err != nil || !found || state.Value != int64(2) {
		t.Fatalf("nested state through source = %#v found=%v err=%v", state, found, err)
	}

	// Replace the source root entry with a different graph. The destination's
	// copied root header still points to the old graph and nested dictionary.
	replacementDictionary, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := replacementDictionary.Put(stateKey, Object{Kind: IntegerKind, Value: int64(9)}); err != nil {
		t.Fatal(err)
	}
	replacement := Object{Kind: ArrayKind, Children: []Object{{
		Kind:     ProcedureKind,
		Children: []Object{{Kind: DictionaryKind, Value: replacementDictionary}},
	}}}
	if err := source.Put(rootKey, replacement); err != nil {
		t.Fatalf("replace source graph: %v", err)
	}
	destinationAfterReplacement := getGraph(t, destination, "destination after source replacement")
	if got := destinationAfterReplacement.Children[0].Children[0].Value.(*Dictionary); got != nested {
		t.Fatalf("destination graph adopted source replacement unexpectedly: got %p want %p", got, nested)
	}
	if got := destinationAfterReplacement.Children[0].Children[0].Executable; !got {
		t.Fatal("destination lost prior shared Procedure metadata mutation")
	}

	// Mutating the replacement graph remains isolated until another CopyFrom.
	sourceReplacement := getGraph(t, source, "source replacement")
	if got := sourceReplacement.Children[0].Children[0].Value.(*Dictionary); got != replacementDictionary {
		t.Fatalf("source replacement dictionary = %p want %p", got, replacementDictionary)
	}
	if err := replacementDictionary.Put(stateKey, Object{Kind: IntegerKind, Value: int64(10)}); err != nil {
		t.Fatal(err)
	}
	oldState, found, err := destinationAfterReplacement.Children[0].Children[0].Value.(*Dictionary).Get(stateKey)
	if err != nil || !found || oldState.Value != int64(2) {
		t.Fatalf("destination old nested state changed = %#v found=%v err=%v", oldState, found, err)
	}

	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("destination.CopyFrom(source) reconciliation: %v", err)
	}
	reconciled := getGraph(t, destination, "destination after reconciliation")
	if got := reconciled.Children[0].Children[0].Value.(*Dictionary); got != replacementDictionary {
		t.Fatalf("destination did not adopt replacement graph: got %p want %p", got, replacementDictionary)
	}
}

// TestDictionaryCopyFromNilOperandsAndAccessFailuresPreserveDestinationState
// checks CopyFrom's early validation paths before any destination mutation.

func TestDictionaryCopyFromReplacementCapacityFailureRetryRetainsSnapshots(t *testing.T) {
	sharedKey := Object{Kind: LiteralNameKind, Value: "shared"}
	localKey := Object{Kind: LiteralNameKind, Value: "local"}
	extraKey := Object{Kind: LiteralNameKind, Value: "extra"}
	value := func(n int64) Object { return Object{Kind: IntegerKind, Value: n} }
	oldLeaf := ArrayFrom([]Object{value(1)})
	newLeaf := ArrayFrom([]Object{value(10)})

	destination, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(sharedKey, Object{Kind: ArrayKind, Value: oldLeaf}); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(localKey, value(2)); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(sharedKey, Object{Kind: ArrayKind, Value: oldLeaf}); err != nil {
		t.Fatal(err)
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("initial CopyFrom: %v", err)
	}
	oldSnapshot := destination.Entries()
	if len(oldSnapshot) != 2 || oldSnapshot[0].Value.Value != oldLeaf {
		t.Fatalf("initial snapshot = %#v", oldSnapshot)
	}

	// Source replaces the shared graph and adds a key, so the destination
	// cannot accept the complete candidate until its local-only key is removed.
	if err := source.Put(sharedKey, Object{Kind: ArrayKind, Value: newLeaf}); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(extraKey, value(3)); err != nil {
		t.Fatal(err)
	}
	if err := destination.CopyFrom(source); err == nil {
		t.Fatal("CopyFrom unexpectedly succeeded beyond destination capacity")
	}
	current, found, err := destination.Get(sharedKey)
	if err != nil || !found || current.Value != oldLeaf {
		t.Fatalf("failed CopyFrom replaced destination graph: %#v found=%v err=%v", current, found, err)
	}
	if got := destination.Entries(); !reflect.DeepEqual(got, oldSnapshot) {
		t.Fatalf("failed CopyFrom changed entries: got %#v want %#v", got, oldSnapshot)
	}
	if got, err := newLeaf.Get(0); err != nil || got.Value != int64(10) {
		t.Fatalf("new source graph changed during failed copy: %#v err=%v", got, err)
	}
	if err := oldLeaf.Put(0, value(11)); err != nil {
		t.Fatal(err)
	}
	if got, err := newLeaf.Get(0); err != nil || got.Value != int64(10) {
		t.Fatalf("failed copy leaked new graph alias into old destination: %#v err=%v", got, err)
	}

	deleted, found, err := destination.Delete(localKey)
	if err != nil || !found || deleted.Value != int64(2) {
		t.Fatalf("Delete local = %#v found=%v err=%v", deleted, found, err)
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom retry after freeing capacity: %v", err)
	}
	reconciled, found, err := destination.Get(sharedKey)
	if err != nil || !found || reconciled.Value != newLeaf {
		t.Fatalf("reconciled graph = %#v found=%v err=%v", reconciled, found, err)
	}
	if _, found, err := destination.Get(extraKey); err != nil || !found {
		t.Fatalf("extra key missing after retry: found=%v err=%v", found, err)
	}
	if oldSnapshot[0].Value.Value != oldLeaf {
		t.Fatal("pre-update snapshot no longer retains old composite identity")
	}
	if err := newLeaf.Put(0, value(12)); err != nil {
		t.Fatal(err)
	}
	if got, err := oldLeaf.Get(0); err != nil || got.Value != int64(11) {
		t.Fatalf("old snapshot graph followed new graph mutation: %#v err=%v", got, err)
	}
	if got, err := oldSnapshot[0].Value.Value.(*Array).Get(0); err != nil || got.Value != int64(11) {
		t.Fatalf("old snapshot payload changed after retry: %#v err=%v", got, err)
	}
	if got, found, err := source.Get(sharedKey); err != nil || !found || got.Value != newLeaf {
		t.Fatalf("source graph after retry = %#v found=%v err=%v", got, found, err)
	}
}

func TestDictionaryCopyFromNilOperandsAndAccessFailuresPreserveDestinationState(t *testing.T) {
	key := Object{Kind: LiteralNameKind, Value: "graph"}
	stateKey := Object{Kind: LiteralNameKind, Value: "state"}

	t.Run("nil destination", func(t *testing.T) {
		source, err := NewDictionary(1)
		if err != nil {
			t.Fatal(err)
		}
		var destination *Dictionary
		if err := destination.CopyFrom(source); err == nil || !strings.Contains(err.Error(), "nil destination") {
			t.Fatalf("CopyFrom with nil destination error = %v", err)
		}
	})

	t.Run("nil source", func(t *testing.T) {
		destination, err := NewDictionary(1)
		if err != nil {
			t.Fatal(err)
		}
		if err := destination.Put(key, Object{Kind: IntegerKind, Value: int64(7)}); err != nil {
			t.Fatal(err)
		}
		before := destination.Entries()
		backing := &destination.entries[0]
		var source *Dictionary
		if err := destination.CopyFrom(source); err == nil || !strings.Contains(err.Error(), "nil source") {
			t.Fatalf("CopyFrom with nil source error = %v", err)
		}
		if !reflect.DeepEqual(destination.Entries(), before) || &destination.entries[0] != backing {
			t.Fatal("nil-source failure changed destination entries or backing storage")
		}
	})

	for _, test := range []struct {
		name              string
		sourceAccess      Access
		destinationAccess Access
	}{
		{name: "execute-only source", sourceAccess: ExecuteOnly, destinationAccess: ReadWrite},
		{name: "no-access source", sourceAccess: NoAccess, destinationAccess: ReadWrite},
		{name: "read-only destination", sourceAccess: ReadWrite, destinationAccess: ReadOnly},
	} {
		t.Run(test.name, func(t *testing.T) {
			destination, err := NewDictionary(2)
			if err != nil {
				t.Fatal(err)
			}
			source, err := NewDictionary(1)
			if err != nil {
				t.Fatal(err)
			}
			nested, err := NewDictionary(1)
			if err != nil {
				t.Fatal(err)
			}
			if err := nested.Put(stateKey, Object{Kind: IntegerKind, Value: int64(11)}); err != nil {
				t.Fatal(err)
			}
			if err := destination.Put(key, Object{Kind: DictionaryKind, Value: nested}); err != nil {
				t.Fatal(err)
			}
			if err := source.Put(key, Object{Kind: IntegerKind, Value: int64(99)}); err != nil {
				t.Fatal(err)
			}
			if err := source.SetAccess(test.sourceAccess); err != nil {
				t.Fatal(err)
			}
			if err := destination.SetAccess(test.destinationAccess); err != nil {
				t.Fatal(err)
			}

			before := destination.Entries()
			backing := &destination.entries[0]
			length, capacity := len(destination.entries), cap(destination.entries)
			if err := destination.CopyFrom(source); err == nil {
				t.Fatal("CopyFrom unexpectedly succeeded despite access restriction")
			}
			if !reflect.DeepEqual(destination.Entries(), before) {
				t.Fatalf("destination entries changed: got %#v want %#v", destination.Entries(), before)
			}
			if len(destination.entries) != length || cap(destination.entries) != capacity || &destination.entries[0] != backing {
				t.Fatalf("destination storage changed: len=%d cap=%d", len(destination.entries), cap(destination.entries))
			}
			gotNested, ok := destination.entries[0].Value.Value.(*Dictionary)
			if !ok || gotNested != nested {
				t.Fatalf("destination nested reference changed: got %p (%T), want %p", gotNested, destination.entries[0].Value.Value, nested)
			}
			state, found, err := nested.Get(stateKey)
			if err != nil || !found || state.Value != int64(11) {
				t.Fatalf("nested state after failed CopyFrom = %#v found=%v err=%v", state, found, err)
			}
		})
	}
}

// TestDictionaryDeleteNumericAliasThenCopyFromDeduplicatesAndReinsertsAtTail
// exercises the combined delete/reinsert and legacy-alias merge lifecycle.
func TestDictionaryDeleteNumericAliasThenCopyFromDeduplicatesAndReinsertsAtTail(t *testing.T) {
	dictionary, err := NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	integerKey := Object{Kind: IntegerKind, Value: int64(7)}
	realKey := Object{Kind: RealKind, Value: float64(7)}
	markerKey := Object{Kind: LiteralNameKind, Value: "marker"}
	tailKey := Object{Kind: LiteralNameKind, Value: "tail"}
	value := func(n int64) Object { return Object{Kind: IntegerKind, Value: n} }
	entry := func(key, v Object) Entry { return Entry{Key: key, Value: v} }
	assertEntries := func(label string, want ...Entry) {
		t.Helper()
		if got := dictionary.Entries(); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s entries = %#v, want %#v", label, got, want)
		}
	}

	if err := dictionary.Put(integerKey, value(1)); err != nil {
		t.Fatal(err)
	}
	if err := dictionary.Put(markerKey, value(2)); err != nil {
		t.Fatal(err)
	}
	if err := dictionary.Put(tailKey, value(3)); err != nil {
		t.Fatal(err)
	}
	beforeDeleteSnapshot := dictionary.Entries()
	backing := dictionary.entries
	if deleted, found, err := dictionary.Delete(realKey); err != nil || !found || deleted.Value != int64(1) {
		t.Fatalf("Delete(real alias) = %#v found=%v err=%v", deleted, found, err)
	}
	if len(backing) == 0 || &backing[0] != &dictionary.entries[:cap(dictionary.entries)][0] {
		t.Fatal("Delete(real alias) unexpectedly replaced the backing array")
	}
	assertEntries("after alias delete", entry(markerKey, value(2)), entry(tailKey, value(3)))

	// Model a legacy source snapshot containing both numeric representations.
	// The last equivalent key supplies the value, while the first source key
	// determines the representation of the newly appended canonical entry.
	source.entries = []Entry{
		entry(realKey, value(70)),
		entry(integerKey, value(71)),
	}
	if err := dictionary.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom after deleting numeric alias: %v", err)
	}
	assertEntries("after alias merge",
		entry(markerKey, value(2)),
		entry(tailKey, value(3)),
		entry(realKey, value(71)),
	)
	if dictionary.Len() != dictionary.Capacity() {
		t.Fatalf("Len/Capacity after merge = %d/%d, want full", dictionary.Len(), dictionary.Capacity())
	}
	if got, found, err := dictionary.Get(integerKey); err != nil || !found || got.Value != int64(71) {
		t.Fatalf("Get(integer alias) = %#v found=%v err=%v, want 71", got, found, err)
	}
	if got, found, err := dictionary.Get(realKey); err != nil || !found || got.Value != int64(71) {
		t.Fatalf("Get(real alias) = %#v found=%v err=%v, want 71", got, found, err)
	}

	// Put through the other numeric representation must replace the appended
	// entry in place instead of consuming capacity or moving its position.
	if err := dictionary.Put(integerKey, value(72)); err != nil {
		t.Fatalf("Put(integer alias) at full capacity: %v", err)
	}
	assertEntries("after alias replacement",
		entry(markerKey, value(2)),
		entry(tailKey, value(3)),
		entry(realKey, value(72)),
	)

	// Snapshots taken before deletion are detached from later compaction,
	// CopyFrom replacement, and alias-based Put operations.
	wantSnapshot := []Entry{entry(integerKey, value(1)), entry(markerKey, value(2)), entry(tailKey, value(3))}
	if !reflect.DeepEqual(beforeDeleteSnapshot, wantSnapshot) {
		t.Fatalf("pre-delete snapshot changed: got %#v want %#v", beforeDeleteSnapshot, wantSnapshot)
	}
}

// TestDictionaryCopyFromMixedAliasDeleteAndReinsertPreservesGlobalOrder
// combines string/name and integer/real aliases in one mutation lifecycle.
func TestDictionaryCopyFromMixedAliasDeleteAndReinsertPreservesGlobalOrder(t *testing.T) {
	dictionary, err := NewDictionary(4)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}

	literalAlpha := Object{Kind: LiteralNameKind, Value: "alpha"}
	executableAlpha := Object{Kind: NameKind, Value: "alpha"}
	stringBeta := Object{Kind: StringKind, Value: "beta"}
	literalBeta := Object{Kind: LiteralNameKind, Value: "beta"}
	immediateAlpha := Object{Kind: ImmediateNameKind, Value: "alpha"}
	integerKey := Object{Kind: IntegerKind, Value: int64(4)}
	realKey := Object{Kind: RealKind, Value: float64(4)}
	markerKey := Object{Kind: LiteralNameKind, Value: "marker"}
	value := func(n int64) Object { return Object{Kind: IntegerKind, Value: n} }
	entry := func(key, v Object) Entry { return Entry{Key: key, Value: v} }
	assertEntries := func(label string, want ...Entry) {
		t.Helper()
		if got := dictionary.Entries(); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s entries = %#v, want %#v", label, got, want)
		}
	}

	if err := dictionary.Put(literalAlpha, value(1)); err != nil {
		t.Fatal(err)
	}
	if err := dictionary.Put(integerKey, value(2)); err != nil {
		t.Fatal(err)
	}
	if err := dictionary.Put(markerKey, value(3)); err != nil {
		t.Fatal(err)
	}
	initialSnapshot := dictionary.Entries()

	// Existing aliases replace values in place and retain destination key
	// representations; the new string key is canonicalized and appended.
	if err := source.Put(executableAlpha, value(10)); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(realKey, value(20)); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(stringBeta, value(30)); err != nil {
		t.Fatal(err)
	}
	if err := dictionary.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom mixed aliases: %v", err)
	}
	assertEntries("after mixed CopyFrom",
		entry(literalAlpha, value(10)),
		entry(integerKey, value(20)),
		entry(markerKey, value(3)),
		entry(literalBeta, value(30)),
	)

	// Delete each existing key through a different equivalent representation.
	if deleted, found, err := dictionary.Delete(Object{Kind: StringKind, Value: "alpha"}); err != nil || !found || deleted.Value != int64(10) {
		t.Fatalf("Delete(string alpha) = %#v found=%v err=%v", deleted, found, err)
	}
	if deleted, found, err := dictionary.Delete(realKey); err != nil || !found || deleted.Value != int64(20) {
		t.Fatalf("Delete(real numeric alias) = %#v found=%v err=%v", deleted, found, err)
	}
	assertEntries("after mixed alias deletes",
		entry(markerKey, value(3)),
		entry(literalBeta, value(30)),
	)

	// Reinsert through yet other name/numeric representations. Reinserted
	// entries move to the tail, while canonical name storage is preserved.
	if err := dictionary.Put(immediateAlpha, value(11)); err != nil {
		t.Fatalf("reinsert alpha through immediate-name alias: %v", err)
	}
	if err := dictionary.Put(integerKey, value(21)); err != nil {
		t.Fatalf("reinsert numeric key: %v", err)
	}
	assertEntries("after mixed alias reinsertion",
		entry(markerKey, value(3)),
		entry(literalBeta, value(30)),
		entry(literalAlpha, value(11)),
		entry(integerKey, value(21)),
	)
	if dictionary.Len() != dictionary.Capacity() {
		t.Fatalf("Len/Capacity = %d/%d, want full", dictionary.Len(), dictionary.Capacity())
	}

	for _, key := range []Object{literalAlpha, executableAlpha, immediateAlpha, Object{Kind: StringKind, Value: "alpha"}} {
		got, found, err := dictionary.Get(key)
		if err != nil || !found || got.Value != int64(11) {
			t.Fatalf("Get(%v alias) = %#v found=%v err=%v, want 11", key.Kind, got, found, err)
		}
	}
	for _, key := range []Object{integerKey, realKey} {
		got, found, err := dictionary.Get(key)
		if err != nil || !found || got.Value != int64(21) {
			t.Fatalf("Get(%v numeric alias) = %#v found=%v err=%v, want 21", key.Kind, got, found, err)
		}
	}
	if !reflect.DeepEqual(initialSnapshot, []Entry{
		entry(literalAlpha, value(1)),
		entry(integerKey, value(2)),
		entry(markerKey, value(3)),
	}) {
		t.Fatalf("initial Entries snapshot changed: %#v", initialSnapshot)
	}
}

// TestDictionaryCopyFromMixedAliasesCapacityFailureDeleteRetryAndReconcile
// verifies that mixed key-family normalization remains atomic across retries.
func TestDictionaryCopyFromMixedAliasesCapacityFailureDeleteRetryAndReconcile(t *testing.T) {
	dictionary, err := NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewDictionary(0)
	if err != nil {
		t.Fatal(err)
	}

	alpha := Object{Kind: LiteralNameKind, Value: "alpha"}
	alphaName := Object{Kind: NameKind, Value: "alpha"}
	alphaString := Object{Kind: StringKind, Value: "alpha"}
	alphaImmediate := Object{Kind: ImmediateNameKind, Value: "alpha"}
	number := Object{Kind: IntegerKind, Value: int64(9)}
	numberReal := Object{Kind: RealKind, Value: float64(9)}
	marker := Object{Kind: LiteralNameKind, Value: "marker"}
	tail := Object{Kind: LiteralNameKind, Value: "tail"}
	value := func(n int64) Object { return Object{Kind: IntegerKind, Value: n} }
	entry := func(key, v Object) Entry { return Entry{Key: key, Value: v} }
	assertEntries := func(label string, want ...Entry) {
		t.Helper()
		if got := dictionary.Entries(); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s entries = %#v, want %#v", label, got, want)
		}
	}

	for _, item := range []Entry{
		entry(alpha, value(1)),
		entry(number, value(2)),
		entry(marker, value(3)),
	} {
		if err := dictionary.Put(item.Key, item.Value); err != nil {
			t.Fatal(err)
		}
	}
	beforeFailure := dictionary.Entries()

	// Simulate a legacy source snapshot containing duplicate aliases in both
	// key families, followed by a genuinely new key.
	source.entries = []Entry{
		entry(alphaName, value(10)),
		entry(alphaString, value(11)),
		entry(numberReal, value(20)),
		entry(number, value(21)),
		entry(Object{Kind: StringKind, Value: "tail"}, value(30)),
	}
	if err := dictionary.CopyFrom(source); err == nil {
		t.Fatal("CopyFrom at full capacity with one new normalized key succeeded, want capacity error")
	}
	if got := dictionary.Entries(); !reflect.DeepEqual(got, beforeFailure) {
		t.Fatalf("destination changed after failed mixed-alias CopyFrom: got %#v want %#v", got, beforeFailure)
	}

	// Free one slot, then retry the identical source. Duplicate aliases must
	// collapse before capacity is calculated, and their last values must win.
	if deleted, found, err := dictionary.Delete(marker); err != nil || !found || deleted.Value != int64(3) {
		t.Fatalf("Delete(marker) = %#v found=%v err=%v", deleted, found, err)
	}
	if err := dictionary.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom retry after freeing capacity: %v", err)
	}
	assertEntries("after successful retry",
		entry(alpha, value(11)),
		entry(number, value(21)),
		entry(tail, value(30)),
	)
	if dictionary.Len() != dictionary.Capacity() {
		t.Fatalf("Len/Capacity after retry = %d/%d, want full", dictionary.Len(), dictionary.Capacity())
	}

	// Remove alpha through a String alias and reinsert through ImmediateName.
	// A subsequent CopyFrom must update that new position rather than moving it.
	if deleted, found, err := dictionary.Delete(alphaString); err != nil || !found || deleted.Value != int64(11) {
		t.Fatalf("Delete(alpha string alias) = %#v found=%v err=%v", deleted, found, err)
	}
	if err := dictionary.Put(alphaImmediate, value(40)); err != nil {
		t.Fatalf("reinsert alpha through ImmediateName: %v", err)
	}
	assertEntries("after alpha reinsertion",
		entry(number, value(21)),
		entry(tail, value(30)),
		entry(alpha, value(40)),
	)

	source.entries = []Entry{
		entry(alphaString, value(41)),
		entry(numberReal, value(42)),
	}
	if err := dictionary.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom reconciliation after reinsertion: %v", err)
	}
	assertEntries("after reconciliation",
		entry(number, value(42)),
		entry(tail, value(30)),
		entry(alpha, value(41)),
	)

	for _, check := range []struct {
		keys []Object
		want int64
	}{
		{[]Object{alpha, alphaName, alphaString, alphaImmediate}, 41},
		{[]Object{number, numberReal}, 42},
		{[]Object{tail}, 30},
	} {
		for _, key := range check.keys {
			got, found, err := dictionary.Get(key)
			if err != nil || !found || got.Value != check.want {
				t.Fatalf("Get(%v) = %#v found=%v err=%v, want %d", key.Kind, got, found, err, check.want)
			}
		}
	}
	if !reflect.DeepEqual(beforeFailure, []Entry{
		entry(alpha, value(1)),
		entry(number, value(2)),
		entry(marker, value(3)),
	}) {
		t.Fatalf("pre-failure snapshot changed after retry and reconciliation: %#v", beforeFailure)
	}
}

// TestDictionaryEncodedNameAliasCopyDeleteReinsertLifecycle verifies that a
// resolved PLRM system name shares identity with ordinary name keys throughout
// repeated CopyFrom, Delete, and reinsertion operations.
func TestDictionaryEncodedNameAliasCopyDeleteReinsertLifecycle(t *testing.T) {
	dictionary, err := NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewDictionary(0)
	if err != nil {
		t.Fatal(err)
	}

	literal := Object{Kind: LiteralNameKind, Value: "currentshared"}
	name := Object{Kind: NameKind, Value: "currentshared"}
	stringKey := Object{Kind: StringKind, Value: "currentshared"}
	encodedLiteral := Object{Kind: EncodedNameKind, Value: lexer.EncodedSystemName{Index: 42, Literal: true}}
	encodedExecutable := Object{Kind: EncodedNameKind, Value: lexer.EncodedSystemName{Index: 42, Literal: false}}
	marker := Object{Kind: LiteralNameKind, Value: "marker"}
	tail := Object{Kind: LiteralNameKind, Value: "tail"}
	value := func(n int64) Object { return Object{Kind: IntegerKind, Value: n} }
	entry := func(key, v Object) Entry { return Entry{Key: key, Value: v} }
	assertEntries := func(label string, want ...Entry) {
		t.Helper()
		if got := dictionary.Entries(); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s entries = %#v, want %#v", label, got, want)
		}
	}

	if err := dictionary.Put(literal, value(1)); err != nil {
		t.Fatal(err)
	}
	if err := dictionary.Put(marker, value(2)); err != nil {
		t.Fatal(err)
	}
	initialSnapshot := dictionary.Entries()

	// Encoded literal and executable forms resolve to the same system name;
	// repeated source aliases collapse and update the destination in place.
	source.entries = []Entry{
		entry(encodedLiteral, value(10)),
		entry(encodedExecutable, value(11)),
		entry(tail, value(3)),
	}
	if err := dictionary.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom encoded aliases: %v", err)
	}
	assertEntries("after encoded CopyFrom",
		entry(literal, value(11)),
		entry(marker, value(2)),
		entry(tail, value(3)),
	)

	// Delete through an encoded representation, then reinsert through an
	// ordinary Name. The canonical LiteralName key returns at the tail.
	if deleted, found, err := dictionary.Delete(encodedExecutable); err != nil || !found || deleted.Value != int64(11) {
		t.Fatalf("Delete(encoded alias) = %#v found=%v err=%v", deleted, found, err)
	}
	if err := dictionary.Put(name, value(20)); err != nil {
		t.Fatalf("reinsert through Name: %v", err)
	}
	assertEntries("after encoded delete and name reinsertion",
		entry(marker, value(2)),
		entry(tail, value(3)),
		entry(literal, value(20)),
	)

	// A subsequent CopyFrom via String and encoded aliases must update the
	// reinserted slot without moving it or changing its canonical key.
	source.entries = []Entry{
		entry(stringKey, value(30)),
		entry(encodedLiteral, value(31)),
	}
	if err := dictionary.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom after encoded delete/reinsert: %v", err)
	}
	assertEntries("after encoded reconciliation",
		entry(marker, value(2)),
		entry(tail, value(3)),
		entry(literal, value(31)),
	)

	for _, key := range []Object{literal, name, stringKey, encodedLiteral, encodedExecutable} {
		got, found, err := dictionary.Get(key)
		if err != nil || !found || got.Value != int64(31) {
			t.Fatalf("Get(%v) = %#v found=%v err=%v, want 31", key.Kind, got, found, err)
		}
	}
	if !reflect.DeepEqual(initialSnapshot, []Entry{
		entry(literal, value(1)),
		entry(marker, value(2)),
	}) {
		t.Fatalf("initial Entries snapshot changed: %#v", initialSnapshot)
	}
}

// TestDictionaryMultipleEncodedSystemNamesRemainIndependentAcrossDeleteAndRetry
// verifies that distinct resolved system-name indices never alias each other.
func TestDictionaryMultipleEncodedSystemNamesRemainIndependentAcrossDeleteAndRetry(t *testing.T) {
	dictionary, err := NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewDictionary(0)
	if err != nil {
		t.Fatal(err)
	}

	currentShared := Object{Kind: LiteralNameKind, Value: "currentshared"}
	getName := Object{Kind: LiteralNameKind, Value: "get"}
	marker := Object{Kind: LiteralNameKind, Value: "marker"}
	tail := Object{Kind: LiteralNameKind, Value: "tail"}
	encodedCurrentLiteral := Object{Kind: EncodedNameKind, Value: lexer.EncodedSystemName{Index: 42, Literal: true}}
	encodedCurrentExecutable := Object{Kind: EncodedNameKind, Value: lexer.EncodedSystemName{Index: 42, Literal: false}}
	encodedGetLiteral := Object{Kind: EncodedNameKind, Value: lexer.EncodedSystemName{Index: 75, Literal: true}}
	encodedGetExecutable := Object{Kind: EncodedNameKind, Value: lexer.EncodedSystemName{Index: 75, Literal: false}}
	value := func(n int64) Object { return Object{Kind: IntegerKind, Value: n} }
	entry := func(key, v Object) Entry { return Entry{Key: key, Value: v} }
	assertEntries := func(label string, want ...Entry) {
		t.Helper()
		if got := dictionary.Entries(); !reflect.DeepEqual(got, want) {
			t.Fatalf("%s entries = %#v, want %#v", label, got, want)
		}
	}
	assertValue := func(label string, key Object, want int64) {
		t.Helper()
		got, found, err := dictionary.Get(key)
		if err != nil || !found || got.Value != want {
			t.Fatalf("%s Get(%v) = %#v found=%v err=%v, want %d", label, key.Kind, got, found, err, want)
		}
	}

	for _, item := range []Entry{
		entry(currentShared, value(1)),
		entry(getName, value(2)),
		entry(marker, value(3)),
	} {
		if err := dictionary.Put(item.Key, item.Value); err != nil {
			t.Fatal(err)
		}
	}

	// Both encodings of each index resolve to one name, while index 42 and
	// index 75 remain independent keys.
	source.entries = []Entry{
		entry(encodedCurrentLiteral, value(10)),
		entry(encodedCurrentExecutable, value(11)),
		entry(encodedGetLiteral, value(20)),
		entry(encodedGetExecutable, value(21)),
	}
	if err := dictionary.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom two encoded names: %v", err)
	}
	assertEntries("after two-name CopyFrom",
		entry(currentShared, value(11)),
		entry(getName, value(21)),
		entry(marker, value(3)),
	)
	assertValue("encoded currentShared", encodedCurrentExecutable, 11)
	assertValue("encoded get", encodedGetExecutable, 21)

	// Removing one encoded name must not affect the other encoded identity.
	if deleted, found, err := dictionary.Delete(encodedCurrentLiteral); err != nil || !found || deleted.Value != int64(11) {
		t.Fatalf("Delete(encoded currentshared) = %#v found=%v err=%v", deleted, found, err)
	}
	assertValue("other encoded name survives deletion", encodedGetLiteral, 21)
	assertValue("marker survives deletion", marker, 3)

	// Reinsert the removed name through an ordinary Name representation.
	if err := dictionary.Put(Object{Kind: NameKind, Value: "currentshared"}, value(30)); err != nil {
		t.Fatalf("reinsert currentshared: %v", err)
	}
	assertEntries("after independent delete/reinsert",
		entry(getName, value(21)),
		entry(marker, value(3)),
		entry(currentShared, value(30)),
	)

	// At capacity, a source that adds a fourth distinct key must fail without
	// changing either encoded-name identity. Removing marker allows exact retry.
	source.entries = []Entry{
		entry(encodedGetExecutable, value(40)),
		entry(encodedCurrentLiteral, value(31)),
		entry(tail, value(50)),
	}
	beforeFailure := dictionary.Entries()
	if err := dictionary.CopyFrom(source); err == nil {
		t.Fatal("CopyFrom with a fourth distinct key succeeded at full capacity")
	}
	if got := dictionary.Entries(); !reflect.DeepEqual(got, beforeFailure) {
		t.Fatalf("destination changed after capacity failure: got %#v want %#v", got, beforeFailure)
	}
	if deleted, found, err := dictionary.Delete(marker); err != nil || !found || deleted.Value != int64(3) {
		t.Fatalf("Delete(marker) = %#v found=%v err=%v", deleted, found, err)
	}
	if err := dictionary.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom retry after freeing capacity: %v", err)
	}
	assertEntries("after successful retry",
		entry(getName, value(40)),
		entry(currentShared, value(31)),
		entry(tail, value(50)),
	)

	for _, check := range []struct {
		keys []Object
		want int64
	}{
		{[]Object{getName, encodedGetLiteral, encodedGetExecutable}, 40},
		{[]Object{currentShared, encodedCurrentLiteral, encodedCurrentExecutable}, 31},
		{[]Object{tail}, 50},
	} {
		for _, key := range check.keys {
			assertValue("final identity reconciliation", key, check.want)
		}
	}
}

func TestDictionaryCopyFromNormalizesDestinationSnapshotAtomically(t *testing.T) {
	t.Run("deduplicates destination aliases before merging source", func(t *testing.T) {
		destination, err := NewDictionary(3)
		if err != nil {
			t.Fatal(err)
		}
		source, err := NewDictionary(1)
		if err != nil {
			t.Fatal(err)
		}

		// Simulate a legacy destination snapshot with two aliases for one key.
		destination.entries = []Entry{
			{Key: Object{Kind: StringKind, Value: "shared"}, Value: Object{Kind: IntegerKind, Value: int64(1)}},
			{Key: Object{Kind: LiteralNameKind, Value: "shared"}, Value: Object{Kind: IntegerKind, Value: int64(2)}},
			{Key: Object{Kind: BooleanKind, Value: true}, Value: Object{Kind: IntegerKind, Value: int64(3)}},
		}
		if err := source.Put(Object{Kind: StringKind, Value: "shared"}, Object{Kind: IntegerKind, Value: int64(4)}); err != nil {
			t.Fatal(err)
		}

		if err := destination.CopyFrom(source); err != nil {
			t.Fatalf("CopyFrom legacy destination: %v", err)
		}
		want := []Entry{
			{Key: Object{Kind: LiteralNameKind, Value: "shared"}, Value: Object{Kind: IntegerKind, Value: int64(4)}},
			{Key: Object{Kind: BooleanKind, Value: true}, Value: Object{Kind: IntegerKind, Value: int64(3)}},
		}
		if got := destination.Entries(); !reflect.DeepEqual(got, want) {
			t.Fatalf("normalized destination entries = %#v, want %#v", got, want)
		}
		if destination.Len() != 2 || destination.Capacity() != 3 {
			t.Fatalf("destination len/capacity = %d/%d, want 2/3", destination.Len(), destination.Capacity())
		}
	})

	t.Run("rejects malformed destination entry without mutation", func(t *testing.T) {
		destination, err := NewDictionary(2)
		if err != nil {
			t.Fatal(err)
		}
		source, err := NewDictionary(1)
		if err != nil {
			t.Fatal(err)
		}
		destination.entries = []Entry{
			{Key: Object{Kind: LiteralNameKind, Value: "valid"}, Value: Object{Kind: IntegerKind, Value: int64(1)}},
			{Key: Object{Kind: IntegerKind, Value: "malformed"}, Value: Object{Kind: IntegerKind, Value: int64(2)}},
		}
		if err := source.Put(Object{Kind: LiteralNameKind, Value: "source"}, Object{Kind: IntegerKind, Value: int64(3)}); err != nil {
			t.Fatal(err)
		}

		beforeDestination := destination.Entries()
		beforeSource := source.Entries()
		if err := destination.CopyFrom(source); err == nil || !strings.Contains(err.Error(), "invalid destination dictionary entry") {
			t.Fatalf("CopyFrom malformed destination error = %v, want destination-entry validation error", err)
		}
		if got := destination.Entries(); !reflect.DeepEqual(got, beforeDestination) {
			t.Fatalf("malformed destination changed: got %#v want %#v", got, beforeDestination)
		}
		if got := source.Entries(); !reflect.DeepEqual(got, beforeSource) {
			t.Fatalf("source changed after malformed destination rejection: got %#v want %#v", got, beforeSource)
		}
		if destination.Len() != 2 || destination.Capacity() != 2 {
			t.Fatalf("destination len/capacity = %d/%d, want 2/2", destination.Len(), destination.Capacity())
		}
	})
}

func TestDictionaryCopyFromNormalizedCapacityBoundariesAndRetry(t *testing.T) {
	newDictionary := func(capacity int) *Dictionary {
		t.Helper()
		dictionary, err := NewDictionary(capacity)
		if err != nil {
			t.Fatal(err)
		}
		return dictionary
	}
	key := func(kind Kind, value any) Object { return Object{Kind: kind, Value: value} }
	entry := func(k Object, value int64) Entry {
		return Entry{Key: k, Value: Object{Kind: IntegerKind, Value: value}}
	}

	t.Run("normalized destination plus source exactly fills capacity", func(t *testing.T) {
		destination := newDictionary(3)
		source := newDictionary(1)
		sharedString := key(StringKind, "shared")
		sharedName := key(LiteralNameKind, "shared")
		flag := key(BooleanKind, true)
		newKey := key(LiteralNameKind, "new")
		// The raw legacy snapshot occupies all three slots, but two entries
		// represent the same logical key and normalize to a single slot.
		destination.entries = []Entry{
			entry(sharedString, 1),
			entry(sharedName, 2),
			entry(flag, 3),
		}
		if err := source.Put(newKey, Object{Kind: IntegerKind, Value: int64(4)}); err != nil {
			t.Fatal(err)
		}

		if err := destination.CopyFrom(source); err != nil {
			t.Fatalf("CopyFrom normalized result at exact capacity: %v", err)
		}
		want := []Entry{entry(sharedName, 2), entry(flag, 3), entry(newKey, 4)}
		if got := destination.Entries(); !reflect.DeepEqual(got, want) {
			t.Fatalf("exact-capacity normalized entries = %#v, want %#v", got, want)
		}
		if destination.Len() != 3 || destination.Capacity() != 3 {
			t.Fatalf("exact-capacity len/capacity = %d/%d, want 3/3", destination.Len(), destination.Capacity())
		}
	})

	t.Run("overflow after normalization is atomic and succeeds after deletion", func(t *testing.T) {
		destination := newDictionary(3)
		source := newDictionary(2)
		sharedString := key(StringKind, "shared")
		sharedName := key(LiteralNameKind, "shared")
		removeKey := key(BooleanKind, true)
		beta := key(LiteralNameKind, "beta")
		gamma := key(LiteralNameKind, "gamma")
		destination.entries = []Entry{
			entry(sharedString, 1),
			entry(sharedName, 2),
			entry(removeKey, 3),
		}
		if err := source.Put(beta, Object{Kind: IntegerKind, Value: int64(20)}); err != nil {
			t.Fatal(err)
		}
		if err := source.Put(gamma, Object{Kind: IntegerKind, Value: int64(30)}); err != nil {
			t.Fatal(err)
		}

		beforeDestination := destination.Entries()
		beforeSource := source.Entries()
		if err := destination.CopyFrom(source); err == nil || !strings.Contains(err.Error(), "requires 4 entries") {
			t.Fatalf("CopyFrom normalized overflow error = %v, want four-entry capacity error", err)
		}
		if got := destination.Entries(); !reflect.DeepEqual(got, beforeDestination) {
			t.Fatalf("destination changed after normalized overflow: got %#v want %#v", got, beforeDestination)
		}
		if got := source.Entries(); !reflect.DeepEqual(got, beforeSource) {
			t.Fatalf("source changed after normalized overflow: got %#v want %#v", got, beforeSource)
		}
		if destination.Len() != 3 || destination.Capacity() != 3 {
			t.Fatalf("destination after failed copy len/capacity = %d/%d, want 3/3", destination.Len(), destination.Capacity())
		}

		if deleted, found, err := destination.Delete(removeKey); err != nil || !found || deleted.Value != int64(3) {
			t.Fatalf("Delete capacity-releasing entry = %#v found=%v err=%v", deleted, found, err)
		}
		if err := destination.CopyFrom(source); err != nil {
			t.Fatalf("CopyFrom after deleting destination-only entry: %v", err)
		}
		want := []Entry{
			entry(sharedName, 2),
			entry(beta, 20),
			entry(gamma, 30),
		}
		if got := destination.Entries(); !reflect.DeepEqual(got, want) {
			t.Fatalf("destination after delete/retry = %#v, want %#v", got, want)
		}
		if destination.Len() != 3 || destination.Capacity() != 3 {
			t.Fatalf("destination after retry len/capacity = %d/%d, want 3/3", destination.Len(), destination.Capacity())
		}
	})
}

func TestDictionaryCopyFromDetachesEntryStorageAfterMerge(t *testing.T) {
	destination, err := NewDictionary(4)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}

	shared := Object{Kind: LiteralNameKind, Value: "shared"}
	local := Object{Kind: LiteralNameKind, Value: "local"}
	sourceOnly := Object{Kind: LiteralNameKind, Value: "source-only"}
	sourceTail := Object{Kind: LiteralNameKind, Value: "source-tail"}
	value := func(n int64) Object { return Object{Kind: IntegerKind, Value: n} }
	entry := func(key Object, n int64) Entry { return Entry{Key: key, Value: value(n)} }

	// Give both dictionaries spare backing capacity so a regression that
	// reuses either input slice can be detected independently of logical Len.
	destination.entries = make([]Entry, 1, 8)
	destination.entries[0] = entry(shared, 1)
	source.entries = make([]Entry, 2, 8)
	source.entries[0] = entry(shared, 10)
	source.entries[1] = entry(sourceOnly, 20)
	destinationBacking := destination.entries[:cap(destination.entries)]
	sourceBacking := source.entries[:cap(source.entries)]

	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom: %v", err)
	}
	want := []Entry{entry(shared, 10), entry(sourceOnly, 20)}
	if got := destination.Entries(); !reflect.DeepEqual(got, want) {
		t.Fatalf("destination after CopyFrom = %#v, want %#v", got, want)
	}
	if len(destination.entries) == 0 || &destination.entries[0] == &destinationBacking[0] {
		t.Fatal("CopyFrom reused destination's original entries backing array")
	}
	if len(destination.entries) == 0 || &destination.entries[0] == &sourceBacking[0] {
		t.Fatal("CopyFrom reused source's entries backing array")
	}

	// Mutate both original backing arrays directly. The committed destination
	// must remain independent while retaining the expected shallow Object data.
	destinationBacking[0] = entry(local, 30)
	sourceBacking[0] = entry(shared, 40)
	sourceBacking[1] = entry(sourceTail, 50)
	if got := destination.Entries(); !reflect.DeepEqual(got, want) {
		t.Fatalf("destination changed after input backing-array mutation: got %#v want %#v", got, want)
	}
	if got, found, err := destination.Get(shared); err != nil || !found || !reflect.DeepEqual(got, value(10)) {
		t.Fatalf("destination shared value after input mutation = %#v found=%v err=%v", got, found, err)
	}
	if got, found, err := destination.Get(sourceOnly); err != nil || !found || !reflect.DeepEqual(got, value(20)) {
		t.Fatalf("destination source-only value after input mutation = %#v found=%v err=%v", got, found, err)
	}
	if _, found, err := destination.Get(local); err != nil || found {
		t.Fatalf("destination unexpectedly observed old destination backing mutation: found=%v err=%v", found, err)
	}
	if _, found, err := destination.Get(sourceTail); err != nil || found {
		t.Fatalf("destination unexpectedly observed source backing append: found=%v err=%v", found, err)
	}
}

func TestDictionaryCopyFromOverlappingEntryStorageIsolated(t *testing.T) {
	destination, err := NewDictionary(3)
	if err != nil {
		t.Fatalf("NewDictionary destination: %v", err)
	}
	source, err := NewDictionary(2)
	if err != nil {
		t.Fatalf("NewDictionary source: %v", err)
	}

	key := func(name string) Object { return Object{Kind: LiteralNameKind, Value: name} }
	value := func(n int64) Object { return Object{Kind: IntegerKind, Value: n} }
	entry := func(name string, n int64) Entry { return Entry{Key: key(name), Value: value(n)} }

	// Distinct Dictionary objects can be wired to partially overlapping
	// slices by package-internal construction. Index 1 belongs to both views.
	sharedBacking := make([]Entry, 3, 6)
	sharedBacking[0] = entry("destination", 1)
	sharedBacking[1] = entry("shared", 2)
	sharedBacking[2] = entry("source-only", 3)
	destination.entries = sharedBacking[:2]
	source.entries = sharedBacking[1:3]

	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom overlapping slices: %v", err)
	}
	want := []Entry{
		entry("destination", 1),
		entry("shared", 2),
		entry("source-only", 3),
	}
	if got := destination.Entries(); !reflect.DeepEqual(got, want) {
		t.Fatalf("destination after overlapping CopyFrom = %#v, want %#v", got, want)
	}
	if len(destination.entries) == 0 || &destination.entries[0] == &sharedBacking[0] {
		t.Fatal("CopyFrom retained overlapping source/destination backing storage")
	}

	// Mutating every region of the shared input array must not mutate the
	// committed result, even though source and destination were overlapping.
	sharedBacking[0] = entry("overwritten-destination", 10)
	sharedBacking[1] = entry("overwritten-shared", 20)
	sharedBacking[2] = entry("overwritten-source-only", 30)
	if got := destination.Entries(); !reflect.DeepEqual(got, want) {
		t.Fatalf("destination changed after shared backing mutation: got %#v want %#v", got, want)
	}
	for _, expected := range want {
		got, found, err := destination.Get(expected.Key)
		if err != nil || !found || !reflect.DeepEqual(got, expected.Value) {
			t.Fatalf("Get(%v) = %#v found=%v err=%v, want %#v", expected.Key.Value, got, found, err, expected.Value)
		}
	}
}

func TestDictionaryCopyFromOverlappingStorageMalformedSourceIsAtomic(t *testing.T) {
	destination, err := NewDictionary(3)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}

	key := func(name string) Object {
		return Object{Kind: LiteralNameKind, Value: name}
	}
	value := func(n int64) Object {
		return Object{Kind: IntegerKind, Value: n}
	}
	entry := func(k Object, v Object) Entry {
		return Entry{Key: k, Value: v}
	}

	sharedBacking := make([]Entry, 3, 6)
	sharedBacking[0] = entry(key("destination-only"), value(1))
	sharedBacking[1] = entry(key("shared"), value(2))
	sharedBacking[2] = entry(Object{Kind: IntegerKind, Value: "malformed-key"}, value(3))
	destination.entries = sharedBacking[:2]
	source.entries = sharedBacking[1:3]

	beforeDestination := destination.Entries()
	beforeSource := source.Entries()
	beforeBacking := append([]Entry(nil), sharedBacking...)
	if err := destination.CopyFrom(source); err == nil {
		t.Fatal("CopyFrom accepted malformed source-only key")
	}
	if got := destination.Entries(); !reflect.DeepEqual(got, beforeDestination) {
		t.Fatalf("destination changed after malformed overlapping CopyFrom: got %#v want %#v", got, beforeDestination)
	}
	if got := source.Entries(); !reflect.DeepEqual(got, beforeSource) {
		t.Fatalf("source changed after malformed overlapping CopyFrom: got %#v want %#v", got, beforeSource)
	}
	if !reflect.DeepEqual(sharedBacking, beforeBacking) {
		t.Fatalf("shared backing array changed after failed CopyFrom: got %#v want %#v", sharedBacking, beforeBacking)
	}
	if len(destination.entries) != 2 || len(source.entries) != 2 ||
		&destination.entries[0] != &sharedBacking[0] || &source.entries[0] != &sharedBacking[1] {
		t.Fatal("failed CopyFrom changed original overlapping slice headers or storage")
	}
}

func TestDictionaryCopyFromOverlappingStorageCapacityFailureIsAtomicAndRetryable(t *testing.T) {
	destination, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	key := func(name string) Object { return Object{Kind: LiteralNameKind, Value: name} }
	value := func(n int64) Object { return Object{Kind: IntegerKind, Value: n} }
	entry := func(name string, n int64) Entry { return Entry{Key: key(name), Value: value(n)} }
	sharedBacking := make([]Entry, 3, 6)
	sharedBacking[0] = entry("destination-only", 1)
	sharedBacking[1] = entry("shared", 2)
	sharedBacking[2] = entry("source-only", 3)
	destination.entries = sharedBacking[:2]
	source.entries = sharedBacking[1:3]
	beforeDestination := destination.Entries()
	beforeSource := source.Entries()
	beforeBacking := append([]Entry(nil), sharedBacking...)
	if err := destination.CopyFrom(source); err == nil || !strings.Contains(err.Error(), "requires 3 entries") {
		t.Fatalf("CopyFrom overlapping capacity error = %v, want three-entry capacity error", err)
	}
	if !reflect.DeepEqual(destination.Entries(), beforeDestination) {
		t.Fatalf("destination changed after capacity failure: got %#v want %#v", destination.Entries(), beforeDestination)
	}
	if !reflect.DeepEqual(source.Entries(), beforeSource) {
		t.Fatalf("source changed after capacity failure: got %#v want %#v", source.Entries(), beforeSource)
	}
	if !reflect.DeepEqual(sharedBacking, beforeBacking) {
		t.Fatalf("shared backing changed after capacity failure: got %#v want %#v", sharedBacking, beforeBacking)
	}
	destination.capacity = 3
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom after capacity increase: %v", err)
	}
	want := []Entry{entry("destination-only", 1), entry("shared", 2), entry("source-only", 3)}
	if got := destination.Entries(); !reflect.DeepEqual(got, want) {
		t.Fatalf("destination after successful retry = %#v want %#v", got, want)
	}
	if &destination.entries[0] == &sharedBacking[0] {
		t.Fatal("successful retry retained overlapping input backing storage")
	}
}

func TestDictionaryCopyFromOverlappingStorageNormalizesNameAliasesAtCapacity(t *testing.T) {
	destination, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	source, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	stringAlias := Object{Kind: StringKind, Value: "shared"}
	nameAlias := Object{Kind: NameKind, Value: "shared"}
	literalAlias := Object{Kind: LiteralNameKind, Value: "shared"}
	destinationOnly := Object{Kind: LiteralNameKind, Value: "destination-only"}
	value := func(n int64) Object { return Object{Kind: IntegerKind, Value: n} }
	entry := func(key, value Object) Entry { return Entry{Key: key, Value: value} }
	sharedBacking := make([]Entry, 3, 5)
	sharedBacking[0] = entry(destinationOnly, value(1))
	sharedBacking[1] = entry(stringAlias, value(2))
	sharedBacking[2] = entry(nameAlias, value(3))
	destination.entries = sharedBacking[:2]
	source.entries = sharedBacking[1:3]
	beforeBacking := append([]Entry(nil), sharedBacking...)
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom overlapping name aliases at exact capacity: %v", err)
	}
	want := []Entry{entry(destinationOnly, value(1)), entry(literalAlias, value(3))}
	if got := destination.Entries(); !reflect.DeepEqual(got, want) {
		t.Fatalf("destination after alias-normalized overlap merge = %#v, want %#v", got, want)
	}
	if !reflect.DeepEqual(sharedBacking, beforeBacking) {
		t.Fatalf("CopyFrom mutated overlapping alias input storage: got %#v want %#v", sharedBacking, beforeBacking)
	}
	if &destination.entries[0] == &sharedBacking[0] {
		t.Fatal("CopyFrom retained overlapping input storage after alias normalization")
	}
	got, found, err := destination.Get(stringAlias)
	if err != nil || !found || got.Value != int64(3) {
		t.Fatalf("Get string alias = %#v found=%v err=%v, want last source value 3", got, found, err)
	}
}

// TestDictionaryCopyFromSelfCopyPreservesEntryStorage verifies the self-copy
// fast path is a true no-op for both logical contents and backing storage.
func TestDictionaryCopyFromSelfCopyPreservesEntryStorage(t *testing.T) {
	dictionary, err := NewDictionary(4)
	if err != nil {
		t.Fatal(err)
	}
	dictionary.entries = make([]Entry, 2, 8)
	dictionary.entries[0] = Entry{
		Key:   Object{Kind: LiteralNameKind, Value: "first"},
		Value: Object{Kind: IntegerKind, Value: int64(11)},
	}
	dictionary.entries[1] = Entry{
		Key:   Object{Kind: BooleanKind, Value: true},
		Value: Object{Kind: IntegerKind, Value: int64(22)},
	}

	before := dictionary.Entries()
	beforeLen, beforeCap := len(dictionary.entries), cap(dictionary.entries)
	beforeBacking := &dictionary.entries[0]
	if err := dictionary.CopyFrom(dictionary); err != nil {
		t.Fatalf("self CopyFrom: %v", err)
	}
	if got := dictionary.Entries(); !reflect.DeepEqual(got, before) {
		t.Fatalf("self CopyFrom changed entries: got %#v, want %#v", got, before)
	}
	if len(dictionary.entries) != beforeLen || cap(dictionary.entries) != beforeCap {
		t.Fatalf("self CopyFrom changed slice dimensions: len/cap=%d/%d, want %d/%d",
			len(dictionary.entries), cap(dictionary.entries), beforeLen, beforeCap)
	}
	if &dictionary.entries[0] != beforeBacking {
		t.Fatal("self CopyFrom replaced the original Entry backing storage")
	}
}

// TestDictionaryCopyFromPreservesArrayAndStringObjectIdentity verifies that
// runtime Array and String payload pointers remain shared across a shallow copy.
func TestDictionaryCopyFromPreservesArrayAndStringObjectIdentity(t *testing.T) {
	source, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}

	array, err := NewArray(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := array.Put(0, Object{Kind: IntegerKind, Value: int64(10)}); err != nil {
		t.Fatal(err)
	}
	stringValue := NewString([]byte("before"))
	arrayKey := Object{Kind: LiteralNameKind, Value: "array"}
	stringKey := Object{Kind: LiteralNameKind, Value: "string"}
	if err := source.Put(arrayKey, Object{Kind: ArrayKind, Value: array}); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(stringKey, Object{Kind: StringKind, Value: stringValue}); err != nil {
		t.Fatal(err)
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom runtime composite payloads: %v", err)
	}

	copiedArrayObject, found, err := destination.Get(arrayKey)
	if err != nil || !found {
		t.Fatalf("Get copied array: found=%v err=%v", found, err)
	}
	copiedArray, ok := copiedArrayObject.Value.(*Array)
	if !ok || copiedArray != array {
		t.Fatalf("copied Array identity = %p (%T), want original %p", copiedArray, copiedArrayObject.Value, array)
	}
	copiedStringObject, found, err := destination.Get(stringKey)
	if err != nil || !found {
		t.Fatalf("Get copied string: found=%v err=%v", found, err)
	}
	copiedString, ok := copiedStringObject.Value.(*String)
	if !ok || copiedString != stringValue {
		t.Fatalf("copied String identity = %p (%T), want original %p", copiedString, copiedStringObject.Value, stringValue)
	}

	if err := copiedArray.Put(0, Object{Kind: IntegerKind, Value: int64(20)}); err != nil {
		t.Fatalf("mutate copied Array: %v", err)
	}
	sourceArrayObject, found, err := source.Get(arrayKey)
	if err != nil || !found {
		t.Fatalf("Get source array after destination mutation: found=%v err=%v", found, err)
	}
	sourceArray := sourceArrayObject.Value.(*Array)
	arrayElement, err := sourceArray.Get(0)
	if err != nil || arrayElement.Value != int64(20) {
		t.Fatalf("source Array element after destination mutation = %#v, err=%v; want 20", arrayElement, err)
	}

	if err := copiedString.Put(0, 'a'); err != nil {
		t.Fatalf("mutate copied String: %v", err)
	}
	sourceStringObject, found, err := source.Get(stringKey)
	if err != nil || !found {
		t.Fatalf("Get source string after destination mutation: found=%v err=%v", found, err)
	}
	sourceString := sourceStringObject.Value.(*String)
	firstByte, err := sourceString.Get(0)
	if err != nil || firstByte != 'a' {
		t.Fatalf("source String first byte after destination mutation = %q, err=%v; want 'a'", firstByte, err)
	}
}

// TestDictionaryCopyFromPreservesRuntimeObjectAccess verifies CopyFrom retains
// the identity and restrictive access mode of referenced Array and String values.
func TestDictionaryCopyFromPreservesRuntimeObjectAccess(t *testing.T) {
	modes := []struct {
		name       string
		access     Access
		readable   bool
		writable   bool
		executable bool
	}{
		{name: "read-write", access: ReadWrite, readable: true, writable: true, executable: true},
		{name: "read-only", access: ReadOnly, readable: true, writable: false, executable: true},
		{name: "execute-only", access: ExecuteOnly, readable: false, writable: false, executable: true},
		{name: "no-access", access: NoAccess, readable: false, writable: false, executable: false},
	}

	for _, mode := range modes {
		t.Run(mode.name, func(t *testing.T) {
			source, err := NewDictionary(2)
			if err != nil {
				t.Fatal(err)
			}
			destination, err := NewDictionary(2)
			if err != nil {
				t.Fatal(err)
			}

			array := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}})
			if err := array.SetAccess(mode.access); err != nil {
				t.Fatalf("set Array access: %v", err)
			}
			stringValue := NewString([]byte("x"))
			if err := stringValue.SetAccess(mode.access); err != nil {
				t.Fatalf("set String access: %v", err)
			}
			arrayKey := Object{Kind: LiteralNameKind, Value: "array"}
			stringKey := Object{Kind: LiteralNameKind, Value: "string"}
			if err := source.Put(arrayKey, Object{Kind: ArrayKind, Value: array}); err != nil {
				t.Fatalf("source Put Array: %v", err)
			}
			if err := source.Put(stringKey, Object{Kind: StringKind, Value: stringValue}); err != nil {
				t.Fatalf("source Put String: %v", err)
			}
			if err := destination.CopyFrom(source); err != nil {
				t.Fatalf("CopyFrom: %v", err)
			}

			arrayObject, found, err := destination.Get(arrayKey)
			if err != nil || !found {
				t.Fatalf("destination Get Array: found=%v err=%v", found, err)
			}
			copiedArray, ok := arrayObject.Value.(*Array)
			if !ok {
				t.Fatalf("copied Array payload has type %T, want *Array", arrayObject.Value)
			}
			if copiedArray != array || copiedArray.Access() != mode.access {
				t.Fatalf("copied Array = %p, access=%v; want %p access=%v",
					copiedArray, copiedArray.Access(), array, mode.access)
			}
			stringObject, found, err := destination.Get(stringKey)
			if err != nil || !found {
				t.Fatalf("destination Get String: found=%v err=%v", found, err)
			}
			copiedString, ok := stringObject.Value.(*String)
			if !ok {
				t.Fatalf("copied String payload has type %T, want *String", stringObject.Value)
			}
			if copiedString != stringValue || copiedString.Access() != mode.access {
				t.Fatalf("copied String = %p, access=%v; want %p access=%v",
					copiedString, copiedString.Access(), stringValue, mode.access)
			}

			_, arrayReadErr := copiedArray.Get(0)
			if (arrayReadErr == nil) != mode.readable {
				t.Errorf("Array.Get readable=%v, want %v (err=%v)", arrayReadErr == nil, mode.readable, arrayReadErr)
			}
			arrayWriteErr := copiedArray.Put(0, Object{Kind: IntegerKind, Value: int64(2)})
			if (arrayWriteErr == nil) != mode.writable {
				t.Errorf("Array.Put writable=%v, want %v (err=%v)", arrayWriteErr == nil, mode.writable, arrayWriteErr)
			}
			_, arrayExecuteErr := copiedArray.ExecutableValues()
			if (arrayExecuteErr == nil) != mode.executable {
				t.Errorf("Array executable=%v, want %v (err=%v)", arrayExecuteErr == nil, mode.executable, arrayExecuteErr)
			}

			_, stringReadErr := copiedString.Get(0)
			if (stringReadErr == nil) != mode.readable {
				t.Errorf("String.Get readable=%v, want %v (err=%v)", stringReadErr == nil, mode.readable, stringReadErr)
			}
			stringWriteErr := copiedString.Put(0, 'y')
			if (stringWriteErr == nil) != mode.writable {
				t.Errorf("String.Put writable=%v, want %v (err=%v)", stringWriteErr == nil, mode.writable, stringWriteErr)
			}
			_, stringExecuteErr := copiedString.ExecutableBytes()
			if (stringExecuteErr == nil) != mode.executable {
				t.Errorf("String executable=%v, want %v (err=%v)", stringExecuteErr == nil, mode.executable, stringExecuteErr)
			}

			sourceArrayObject, found, err := source.Get(arrayKey)
			if err != nil || !found || sourceArrayObject.Value.(*Array) != array {
				t.Errorf("source Array reference changed after CopyFrom: found=%v err=%v value=%#v", found, err, sourceArrayObject.Value)
			}
			sourceStringObject, found, err := source.Get(stringKey)
			if err != nil || !found || sourceStringObject.Value.(*String) != stringValue {
				t.Errorf("source String reference changed after CopyFrom: found=%v err=%v value=%#v", found, err, sourceStringObject.Value)
			}
		})
	}
}

// TestDictionaryCopyFromPreservesNestedRuntimeObjectAccessGraph verifies that
// access restrictions on runtime objects nested inside an Array remain shared
// and observable through both dictionaries after a shallow CopyFrom.
func TestDictionaryCopyFromPreservesNestedRuntimeObjectAccessGraph(t *testing.T) {
	inner, err := NewArray(2)
	if err != nil {
		t.Fatal(err)
	}
	textValue := NewString([]byte("nested"))
	nestedDictionary, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := nestedDictionary.Put(Object{Kind: LiteralNameKind, Value: "item"}, Object{Kind: IntegerKind, Value: int64(7)}); err != nil {
		t.Fatal(err)
	}
	if err := inner.Put(0, Object{Kind: StringKind, Value: textValue}); err != nil {
		t.Fatal(err)
	}
	if err := inner.Put(1, Object{Kind: DictionaryKind, Value: nestedDictionary}); err != nil {
		t.Fatal(err)
	}
	root, err := NewArray(1)
	if err != nil {
		t.Fatal(err)
	}
	if err := root.Put(0, Object{Kind: ArrayKind, Value: inner}); err != nil {
		t.Fatal(err)
	}

	source, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	key := Object{Kind: LiteralNameKind, Value: "graph"}
	if err := source.Put(key, Object{Kind: ArrayKind, Value: root}); err != nil {
		t.Fatal(err)
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom nested runtime graph: %v", err)
	}

	copiedRootObject, found, err := destination.Get(key)
	if err != nil || !found {
		t.Fatalf("destination Get root: found=%v err=%v", found, err)
	}
	copiedRoot, ok := copiedRootObject.Value.(*Array)
	if !ok || copiedRoot != root {
		t.Fatalf("root Array identity = %p (%T), want %p", copiedRoot, copiedRootObject.Value, root)
	}
	copiedInnerObject, err := copiedRoot.Get(0)
	if err != nil {
		t.Fatalf("root Get nested Array: %v", err)
	}
	copiedInner, ok := copiedInnerObject.Value.(*Array)
	if !ok || copiedInner != inner {
		t.Fatalf("nested Array identity = %p (%T), want %p", copiedInner, copiedInnerObject.Value, inner)
	}
	copiedTextObject, err := copiedInner.Get(0)
	if err != nil {
		t.Fatalf("nested Array Get String: %v", err)
	}
	copiedText, ok := copiedTextObject.Value.(*String)
	if !ok || copiedText != textValue {
		t.Fatalf("nested String identity = %p (%T), want %p", copiedText, copiedTextObject.Value, textValue)
	}
	copiedDictionaryObject, err := copiedInner.Get(1)
	if err != nil {
		t.Fatalf("nested Array Get Dictionary: %v", err)
	}
	copiedDictionary, ok := copiedDictionaryObject.Value.(*Dictionary)
	if !ok || copiedDictionary != nestedDictionary {
		t.Fatalf("nested Dictionary identity = %p (%T), want %p", copiedDictionary, copiedDictionaryObject.Value, nestedDictionary)
	}

	if err := copiedText.SetAccess(ExecuteOnly); err != nil {
		t.Fatalf("restrict nested String through destination: %v", err)
	}
	if err := copiedDictionary.SetAccess(ReadOnly); err != nil {
		t.Fatalf("restrict nested Dictionary through destination: %v", err)
	}
	if textValue.Access() != ExecuteOnly {
		t.Fatalf("source nested String access = %v, want ExecuteOnly", textValue.Access())
	}
	if nestedDictionary.Access() != ReadOnly {
		t.Fatalf("source nested Dictionary access = %v, want ReadOnly", nestedDictionary.Access())
	}
	if _, err := textValue.Get(0); err == nil {
		t.Fatal("source nested String remained readable after ExecuteOnly restriction")
	}
	if _, err := textValue.ExecutableBytes(); err != nil {
		t.Fatalf("source nested String lost execute access: %v", err)
	}
	if _, _, err := nestedDictionary.Get(Object{Kind: LiteralNameKind, Value: "item"}); err != nil {
		t.Fatalf("source nested Dictionary lost read access: %v", err)
	}
	if err := nestedDictionary.Put(Object{Kind: LiteralNameKind, Value: "other"}, Object{Kind: IntegerKind, Value: int64(8)}); err == nil {
		t.Fatal("source nested Dictionary remained writable after ReadOnly restriction")
	}
}

// TestDictionaryCopyFromKeepsParentAndAliasedChildAccessIndependent verifies
// parent Array restrictions do not cascade into child objects, aliases retain
// one shared child's permissions, and replacing one slot leaves other aliases intact.
func TestDictionaryCopyFromKeepsParentAndAliasedChildAccessIndependent(t *testing.T) {
	child := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}})
	parent := ArrayFrom([]Object{
		{Kind: ArrayKind, Value: child},
		{Kind: ArrayKind, Value: child},
	})
	source, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := NewDictionary(1)
	if err != nil {
		t.Fatal(err)
	}
	key := Object{Kind: LiteralNameKind, Value: "parent"}
	if err := source.Put(key, Object{Kind: ArrayKind, Value: parent}); err != nil {
		t.Fatal(err)
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom: %v", err)
	}

	copiedObject, found, err := destination.Get(key)
	if err != nil || !found {
		t.Fatalf("destination Get: found=%v err=%v", found, err)
	}
	copiedParent, ok := copiedObject.Value.(*Array)
	if !ok || copiedParent != parent {
		t.Fatalf("parent identity = %p (%T), want %p", copiedParent, copiedObject.Value, parent)
	}
	if err := copiedParent.SetAccess(ExecuteOnly); err != nil {
		t.Fatalf("restrict parent: %v", err)
	}
	if copiedParent.Access() != ExecuteOnly || child.Access() != ReadWrite {
		t.Fatalf("parent/child access = %v/%v, want ExecuteOnly/ReadWrite", copiedParent.Access(), child.Access())
	}
	if _, err := copiedParent.Get(0); err == nil {
		t.Fatal("ExecuteOnly parent unexpectedly allowed read")
	}
	if _, err := copiedParent.ExecutableValues(); err != nil {
		t.Fatalf("ExecuteOnly parent should remain executable: %v", err)
	}

	// A retained child reference remains independently writable even though
	// its containing Array is ExecuteOnly.
	if err := child.Put(0, Object{Kind: IntegerKind, Value: int64(2)}); err != nil {
		t.Fatalf("child permission incorrectly inherited parent restriction: %v", err)
	}
	if err := copiedParent.SetAccess(NoAccess); err != nil {
		t.Fatalf("further restrict parent: %v", err)
	}
	if child.Access() != ReadWrite {
		t.Fatalf("child access changed with parent: got %v", child.Access())
	}

	// The second alias is the same child object and therefore observes its
	// own permission changes regardless of the parent's access mode.
	if err := child.SetAccess(ReadOnly); err != nil {
		t.Fatalf("restrict shared child: %v", err)
	}
	if child.Access() != ReadOnly {
		t.Fatalf("shared child access = %v, want ReadOnly", child.Access())
	}
	if err := child.Put(0, Object{Kind: IntegerKind, Value: int64(3)}); err == nil {
		t.Fatal("ReadOnly shared child unexpectedly allowed write")
	}

	// Replace the first slot through a separate writable parent that aliases
	// the same child graph; the second slot must continue to reference child.
	replacement := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(9)}})
	editableParent := ArrayFrom([]Object{
		{Kind: ArrayKind, Value: child},
		{Kind: ArrayKind, Value: child},
	})
	if err := editableParent.Put(0, Object{Kind: ArrayKind, Value: replacement}); err != nil {
		t.Fatalf("replace first alias: %v", err)
	}
	first, err := editableParent.Get(0)
	if err != nil {
		t.Fatalf("read replacement slot: %v", err)
	}
	second, err := editableParent.Get(1)
	if err != nil {
		t.Fatalf("read retained alias slot: %v", err)
	}
	firstArray, firstOK := first.Value.(*Array)
	secondArray, secondOK := second.Value.(*Array)
	if !firstOK || firstArray != replacement {
		t.Fatalf("first slot identity = %p (%T), want replacement %p", firstArray, first.Value, replacement)
	}
	if !secondOK || secondArray != child {
		t.Fatalf("second slot identity = %p (%T), want original child %p", secondArray, second.Value, child)
	}
	if child.Access() != ReadOnly || replacement.Access() != ReadWrite {
		t.Fatalf("replacement changed access isolation: old=%v new=%v", child.Access(), replacement.Access())
	}
}

// TestDictionaryCopyFromPreservesArrayAndStringSliceViews verifies CopyFrom
// retains runtime slice-view identity, shared backing storage, and independent
// access state for each view and its original composite.
func TestDictionaryCopyFromPreservesArrayAndStringSliceViews(t *testing.T) {
	array := ArrayFrom([]Object{
		{Kind: IntegerKind, Value: int64(1)},
		{Kind: IntegerKind, Value: int64(2)},
		{Kind: IntegerKind, Value: int64(3)},
	})
	arrayView, err := array.Slice(1, 3)
	if err != nil {
		t.Fatalf("Array.Slice: %v", err)
	}
	stringValue := NewString([]byte("abcd"))
	stringView, err := stringValue.Slice(1, 3)
	if err != nil {
		t.Fatalf("String.Slice: %v", err)
	}

	source, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	destination, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	arrayKey := Object{Kind: LiteralNameKind, Value: "array-view"}
	stringKey := Object{Kind: LiteralNameKind, Value: "string-view"}
	if err := source.Put(arrayKey, Object{Kind: ArrayKind, Value: arrayView}); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(stringKey, Object{Kind: StringKind, Value: stringView}); err != nil {
		t.Fatal(err)
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom: %v", err)
	}

	arrayObject, found, err := destination.Get(arrayKey)
	if err != nil || !found {
		t.Fatalf("Get Array view: found=%v err=%v", found, err)
	}
	copiedArrayView, ok := arrayObject.Value.(*Array)
	if !ok || copiedArrayView != arrayView {
		t.Fatalf("Array view identity = %p (%T), want %p", copiedArrayView, arrayObject.Value, arrayView)
	}
	stringObject, found, err := destination.Get(stringKey)
	if err != nil || !found {
		t.Fatalf("Get String view: found=%v err=%v", found, err)
	}
	copiedStringView, ok := stringObject.Value.(*String)
	if !ok || copiedStringView != stringView {
		t.Fatalf("String view identity = %p (%T), want %p", copiedStringView, stringObject.Value, stringView)
	}

	// Mutate through copied views and observe the shared backing storage.
	if err := copiedArrayView.Put(0, Object{Kind: IntegerKind, Value: int64(20)}); err != nil {
		t.Fatalf("write Array view: %v", err)
	}
	arrayValue, err := array.Get(1)
	if err != nil || arrayValue.Value != int64(20) {
		t.Fatalf("original Array after view write = %#v, err=%v; want 20", arrayValue, err)
	}
	if err := copiedStringView.Put(0, 'X'); err != nil {
		t.Fatalf("write String view: %v", err)
	}
	stringByte, err := stringValue.Get(1)
	if err != nil || stringByte != 'X' {
		t.Fatalf("original String after view write = %q, err=%v; want X", stringByte, err)
	}

	// Restricting the view is local: the original composite retains its
	// independent access mode, while both references to the view see its mode.
	if err := copiedArrayView.SetAccess(ReadOnly); err != nil {
		t.Fatalf("restrict Array view: %v", err)
	}
	if err := copiedStringView.SetAccess(ExecuteOnly); err != nil {
		t.Fatalf("restrict String view: %v", err)
	}
	if arrayView.Access() != ReadOnly || array.Access() != ReadWrite {
		t.Fatalf("Array view/original access = %v/%v, want ReadOnly/ReadWrite", arrayView.Access(), array.Access())
	}
	if stringView.Access() != ExecuteOnly || stringValue.Access() != ReadWrite {
		t.Fatalf("String view/original access = %v/%v, want ExecuteOnly/ReadWrite", stringView.Access(), stringValue.Access())
	}
	if _, err := copiedArrayView.Get(0); err != nil {
		t.Fatalf("ReadOnly Array view should remain readable: %v", err)
	}
	if err := copiedArrayView.Put(0, Object{Kind: IntegerKind, Value: int64(21)}); err == nil {
		t.Fatal("ReadOnly Array view allowed write")
	}
	if _, err := copiedStringView.Get(0); err == nil {
		t.Fatal("ExecuteOnly String view allowed read")
	}
	if _, err := copiedStringView.ExecutableBytes(); err != nil {
		t.Fatalf("ExecuteOnly String view should remain executable: %v", err)
	}
	if err := array.Put(1, Object{Kind: IntegerKind, Value: int64(22)}); err != nil {
		t.Fatalf("original Array access was changed by view restriction: %v", err)
	}
	if err := stringValue.Put(1, 'Y'); err != nil {
		t.Fatalf("original String access was changed by view restriction: %v", err)
	}
}

// TestNestedArraySliceAccessSnapshotsAcrossAncestorRestrictions verifies
// Array views capture their own access mode at creation, even when ancestors
// are restricted later, matching the corresponding String view semantics.
func TestNestedArraySliceAccessSnapshotsAcrossAncestorRestrictions(t *testing.T) {
	root := ArrayFrom([]Object{
		{Kind: IntegerKind, Value: int64(1)},
		{Kind: IntegerKind, Value: int64(2)},
		{Kind: IntegerKind, Value: int64(3)},
	})
	child, err := root.Slice(0, 3)
	if err != nil {
		t.Fatalf("root Slice: %v", err)
	}
	grandchild, err := child.Slice(1, 3)
	if err != nil {
		t.Fatalf("child Slice: %v", err)
	}

	if err := root.SetAccess(ReadOnly); err != nil {
		t.Fatalf("restrict root: %v", err)
	}
	if err := child.SetAccess(ExecuteOnly); err != nil {
		t.Fatalf("restrict child: %v", err)
	}
	if root.Access() != ReadOnly || child.Access() != ExecuteOnly || grandchild.Access() != ReadWrite {
		t.Fatalf("access after ancestor restrictions: root=%v child=%v grandchild=%v; want ReadOnly/ExecuteOnly/ReadWrite", root.Access(), child.Access(), grandchild.Access())
	}

	// The grandchild retains its creation-time ReadWrite permission and still
	// aliases the root's backing array despite both ancestors being restricted.
	if err := grandchild.Put(0, Object{Kind: IntegerKind, Value: int64(20)}); err != nil {
		t.Fatalf("grandchild should retain ReadWrite access: %v", err)
	}
	if got, err := root.Get(1); err != nil || got.Value != int64(20) {
		t.Fatalf("root after grandchild write = %#v, %v; want 20", got, err)
	}
	if _, err := child.Get(0); err == nil {
		t.Fatal("ExecuteOnly child unexpectedly allowed read")
	}
	if _, err := child.ExecutableValues(); err != nil {
		t.Fatalf("ExecuteOnly child should remain executable: %v", err)
	}
	if err := grandchild.SetAccess(NoAccess); err != nil {
		t.Fatalf("restrict grandchild: %v", err)
	}
	if root.Access() != ReadOnly || child.Access() != ExecuteOnly || grandchild.Access() != NoAccess {
		t.Fatalf("restricting grandchild changed another view: root=%v child=%v grandchild=%v", root.Access(), child.Access(), grandchild.Access())
	}
	if err := grandchild.SetAccess(ReadOnly); err == nil {
		t.Fatal("grandchild access restriction was reversible")
	}
}

// TestCompositeSliceAccessCannotBeElevatedAcrossNestedViews exercises the
// permission inheritance and non-escalation matrix for both composite types.
func TestCompositeSliceAccessCannotBeElevatedAcrossNestedViews(t *testing.T) {
	t.Run("array", func(t *testing.T) {
		root := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}, {Kind: IntegerKind, Value: int64(2)}})
		if err := root.SetAccess(ReadOnly); err != nil {
			t.Fatal(err)
		}
		child, err := root.Slice(0, 2)
		if err != nil {
			t.Fatalf("ReadOnly root Slice: %v", err)
		}
		grandchild, err := child.Slice(0, 1)
		if err != nil {
			t.Fatalf("ReadOnly child Slice: %v", err)
		}
		for name, view := range map[string]*Array{"child": child, "grandchild": grandchild} {
			if view.Access() != ReadOnly {
				t.Errorf("%s access = %v, want ReadOnly", name, view.Access())
			}
			if err := view.SetAccess(ReadWrite); err == nil {
				t.Errorf("%s access escalation to ReadWrite succeeded", name)
			}
			if err := view.Put(0, Object{Kind: IntegerKind, Value: int64(9)}); err == nil {
				t.Errorf("%s allowed write with ReadOnly access", name)
			}
		}
		if got, err := root.Get(0); err != nil || got.Value != int64(1) {
			t.Fatalf("root changed after rejected escalation: %#v, %v", got, err)
		}
	})

	t.Run("string", func(t *testing.T) {
		root := NewString([]byte("ab"))
		if err := root.SetAccess(ReadOnly); err != nil {
			t.Fatal(err)
		}
		child, err := root.Slice(0, 2)
		if err != nil {
			t.Fatalf("ReadOnly root Slice: %v", err)
		}
		grandchild, err := child.Slice(0, 1)
		if err != nil {
			t.Fatalf("ReadOnly child Slice: %v", err)
		}
		for name, view := range map[string]*String{"child": child, "grandchild": grandchild} {
			if view.Access() != ReadOnly {
				t.Errorf("%s access = %v, want ReadOnly", name, view.Access())
			}
			if err := view.SetAccess(ReadWrite); err == nil {
				t.Errorf("%s access escalation to ReadWrite succeeded", name)
			}
			if err := view.Put(0, 'X'); err == nil {
				t.Errorf("%s allowed write with ReadOnly access", name)
			}
		}
		if got, err := root.Text(); err != nil || got != "ab" {
			t.Fatalf("root changed after rejected escalation: %q, %v", got, err)
		}
	})
}

// TestCompositeAccessEntryPointMatrix keeps Array and String permission
// behavior aligned across ordinary, executable, mutation, and Slice APIs.
func TestCompositeAccessEntryPointMatrix(t *testing.T) {
	modes := []struct {
		name                                      string
		access                                    Access
		readable, writable, executable, sliceable bool
	}{
		{name: "read-write", access: ReadWrite, readable: true, writable: true, executable: true, sliceable: true},
		{name: "read-only", access: ReadOnly, readable: true, executable: true, sliceable: true},
		{name: "execute-only", access: ExecuteOnly, executable: true},
		{name: "no-access", access: NoAccess},
	}

	for _, mode := range modes {
		t.Run("array/"+mode.name, func(t *testing.T) {
			value := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(7)}})
			if err := value.SetAccess(mode.access); err != nil {
				t.Fatal(err)
			}
			_, getErr := value.Get(0)
			_, valuesErr := value.Values()
			_, execErr := value.ExecutableValues()
			putErr := value.Put(0, Object{Kind: IntegerKind, Value: int64(8)})
			_, sliceErr := value.Slice(0, 1)
			if (getErr == nil) != mode.readable {
				t.Errorf("Get allowed=%v, want %v (err=%v)", getErr == nil, mode.readable, getErr)
			}
			if (valuesErr == nil) != mode.readable {
				t.Errorf("Values allowed=%v, want %v (err=%v)", valuesErr == nil, mode.readable, valuesErr)
			}
			if (execErr == nil) != mode.executable {
				t.Errorf("ExecutableValues allowed=%v, want %v (err=%v)", execErr == nil, mode.executable, execErr)
			}
			if (putErr == nil) != mode.writable {
				t.Errorf("Put allowed=%v, want %v (err=%v)", putErr == nil, mode.writable, putErr)
			}
			if (sliceErr == nil) != mode.sliceable {
				t.Errorf("Slice allowed=%v, want %v (err=%v)", sliceErr == nil, mode.sliceable, sliceErr)
			}
			if got := value.Len(); got != 1 {
				t.Errorf("Len = %d, want 1", got)
			}
			if value.Access() != mode.access {
				t.Errorf("Access = %v, want %v", value.Access(), mode.access)
			}
		})

		t.Run("string/"+mode.name, func(t *testing.T) {
			value := NewString([]byte("x"))
			if err := value.SetAccess(mode.access); err != nil {
				t.Fatal(err)
			}
			_, getErr := value.Get(0)
			_, bytesErr := value.Bytes()
			_, execErr := value.ExecutableBytes()
			putErr := value.Put(0, 'y')
			_, sliceErr := value.Slice(0, 1)
			if (getErr == nil) != mode.readable {
				t.Errorf("Get allowed=%v, want %v (err=%v)", getErr == nil, mode.readable, getErr)
			}
			if (bytesErr == nil) != mode.readable {
				t.Errorf("Bytes allowed=%v, want %v (err=%v)", bytesErr == nil, mode.readable, bytesErr)
			}
			if (execErr == nil) != mode.executable {
				t.Errorf("ExecutableBytes allowed=%v, want %v (err=%v)", execErr == nil, mode.executable, execErr)
			}
			if (putErr == nil) != mode.writable {
				t.Errorf("Put allowed=%v, want %v (err=%v)", putErr == nil, mode.writable, putErr)
			}
			if (sliceErr == nil) != mode.sliceable {
				t.Errorf("Slice allowed=%v, want %v (err=%v)", sliceErr == nil, mode.sliceable, sliceErr)
			}
			if got := value.Len(); got != 1 {
				t.Errorf("Len = %d, want 1", got)
			}
			if value.Access() != mode.access {
				t.Errorf("Access = %v, want %v", value.Access(), mode.access)
			}
		})
	}
}

// TestCompositeExecutableSnapshotsAreDetachedAndViewScoped verifies that
// executable snapshots copy the selected composite storage rather than
// exposing its backing slice, for both roots and nested views.
func TestCompositeExecutableSnapshotsAreDetachedAndViewScoped(t *testing.T) {
	t.Run("array executable snapshots preserve nested composite identity", func(t *testing.T) {
		nested := NewString([]byte("inner"))
		root := ArrayFrom([]Object{{Kind: StringKind, Value: nested}})
		if err := root.SetAccess(ExecuteOnly); err != nil {
			t.Fatalf("root.SetAccess(ExecuteOnly): %v", err)
		}

		snapshot, err := root.ExecutableValues()
		if err != nil {
			t.Fatalf("ExecutableValues: %v", err)
		}
		if len(snapshot) != 1 || snapshot[0].Value != nested {
			t.Fatalf("nested payload identity = %#v, want original String %p", snapshot, nested)
		}

		// The Object slot is detached, but reference-backed payload identity
		// remains shared, matching Values() and PostScript composite semantics.
		snapshot[0] = Object{Kind: NullKind}
		if got, err := root.ExecutableValues(); err != nil || got[0].Value != nested {
			t.Fatalf("replacing snapshot slot changed root: %#v err=%v", got, err)
		}
		if err := nested.Put(0, 'I'); err != nil {
			t.Fatalf("mutate nested String: %v", err)
		}
		stored, err := root.ExecutableValues()
		if err != nil {
			t.Fatalf("ExecutableValues after nested mutation: %v", err)
		}
		if got, err := stored[0].Value.(*String).Text(); err != nil || got != "Inner" {
			t.Fatalf("nested payload through executable snapshot = %q err=%v, want Inner", got, err)
		}
	})

	t.Run("array root and view", func(t *testing.T) {
		root := ArrayFrom([]Object{
			{Kind: IntegerKind, Value: int64(1)},
			{Kind: IntegerKind, Value: int64(2)},
			{Kind: IntegerKind, Value: int64(3)},
		})
		view, err := root.Slice(1, 3)
		if err != nil {
			t.Fatal(err)
		}
		if err := root.SetAccess(ExecuteOnly); err != nil {
			t.Fatal(err)
		}
		rootSnapshot, err := root.ExecutableValues()
		if err != nil {
			t.Fatal(err)
		}
		rootSnapshot[0] = Object{Kind: IntegerKind, Value: int64(90)}
		current, err := root.ExecutableValues()
		if err != nil {
			t.Fatal(err)
		}
		if current[0].Value != int64(1) {
			t.Fatalf("root changed through snapshot: %#v", current[0])
		}

		if err := root.SetAccess(ReadWrite); err == nil {
			t.Fatal("ExecuteOnly root access unexpectedly elevated")
		}
		// The pre-existing view keeps its creation-time access snapshot;
		// restrict it independently before requesting its executable contents.
		if err := view.SetAccess(ExecuteOnly); err != nil {
			t.Fatal(err)
		}
		viewSnapshot, err := view.ExecutableValues()
		if err != nil {
			t.Fatal(err)
		}
		if len(viewSnapshot) != 2 || viewSnapshot[0].Value != int64(2) || viewSnapshot[1].Value != int64(3) {
			t.Fatalf("view snapshot = %#v, want [2 3]", viewSnapshot)
		}
		viewSnapshot[0] = Object{Kind: IntegerKind, Value: int64(80)}
		again, err := view.ExecutableValues()
		if err != nil {
			t.Fatal(err)
		}
		if again[0].Value != int64(2) {
			t.Fatalf("view changed through snapshot: %#v", again[0])
		}
		if err := view.Put(0, Object{Kind: IntegerKind, Value: int64(20)}); err == nil {
			t.Fatal("ExecuteOnly view unexpectedly allowed mutation")
		}
	})

	t.Run("string root and view", func(t *testing.T) {
		root := NewString([]byte("abcd"))
		view, err := root.Slice(1, 3)
		if err != nil {
			t.Fatal(err)
		}
		if err := root.SetAccess(ExecuteOnly); err != nil {
			t.Fatal(err)
		}
		if err := view.SetAccess(ExecuteOnly); err != nil {
			t.Fatal(err)
		}
		rootSnapshot, err := root.ExecutableBytes()
		if err != nil {
			t.Fatal(err)
		}
		rootSnapshot[0] = 'X'
		current, err := root.ExecutableBytes()
		if err != nil {
			t.Fatal(err)
		}
		if string(current) != "abcd" {
			t.Fatalf("root changed through snapshot: %q", current)
		}

		viewSnapshot, err := view.ExecutableBytes()
		if err != nil {
			t.Fatal(err)
		}
		if string(viewSnapshot) != "bc" {
			t.Fatalf("view snapshot = %q, want bc", viewSnapshot)
		}
		viewSnapshot[0] = 'Y'
		again, err := view.ExecutableBytes()
		if err != nil {
			t.Fatal(err)
		}
		if string(again) != "bc" {
			t.Fatalf("view changed through snapshot: %q", again)
		}
		if err := view.Put(0, 'Z'); err == nil {
			t.Fatal("ExecuteOnly view unexpectedly allowed mutation")
		}
	})
}

// TestCompositeExecutableSnapshotsRemainStableAfterSourceMutation verifies
// executable snapshots retain their captured values when the source composite
// or a parent of a view changes after the snapshot was taken.
func TestCompositeExecutableSnapshotsRemainStableAfterSourceMutation(t *testing.T) {
	t.Run("array root and view", func(t *testing.T) {
		root := ArrayFrom([]Object{
			{Kind: IntegerKind, Value: int64(1)},
			{Kind: IntegerKind, Value: int64(2)},
			{Kind: IntegerKind, Value: int64(3)},
			{Kind: IntegerKind, Value: int64(4)},
		})
		view, err := root.Slice(1, 3)
		if err != nil {
			t.Fatal(err)
		}
		rootSnapshot, err := root.ExecutableValues()
		if err != nil {
			t.Fatal(err)
		}
		viewSnapshot, err := view.ExecutableValues()
		if err != nil {
			t.Fatal(err)
		}

		if err := root.Put(1, Object{Kind: IntegerKind, Value: int64(20)}); err != nil {
			t.Fatalf("mutate root index 1: %v", err)
		}
		if err := root.Put(2, Object{Kind: IntegerKind, Value: int64(30)}); err != nil {
			t.Fatalf("mutate root index 2: %v", err)
		}
		if rootSnapshot[1].Value != int64(2) || rootSnapshot[2].Value != int64(3) {
			t.Fatalf("root snapshot changed after source mutation: %#v", rootSnapshot)
		}
		if len(viewSnapshot) != 2 || viewSnapshot[0].Value != int64(2) || viewSnapshot[1].Value != int64(3) {
			t.Fatalf("view snapshot changed after parent mutation: %#v", viewSnapshot)
		}

		currentView, err := view.ExecutableValues()
		if err != nil {
			t.Fatal(err)
		}
		if len(currentView) != 2 || currentView[0].Value != int64(20) || currentView[1].Value != int64(30) {
			t.Fatalf("fresh view snapshot = %#v, want [20 30]", currentView)
		}
	})

	t.Run("string root and view", func(t *testing.T) {
		root := NewString([]byte("abcd"))
		view, err := root.Slice(1, 3)
		if err != nil {
			t.Fatal(err)
		}
		rootSnapshot, err := root.ExecutableBytes()
		if err != nil {
			t.Fatal(err)
		}
		viewSnapshot, err := view.ExecutableBytes()
		if err != nil {
			t.Fatal(err)
		}

		if err := root.Put(1, 'X'); err != nil {
			t.Fatalf("mutate root index 1: %v", err)
		}
		if err := root.Put(2, 'Y'); err != nil {
			t.Fatalf("mutate root index 2: %v", err)
		}
		if string(rootSnapshot) != "abcd" {
			t.Fatalf("root snapshot changed after source mutation: %q", rootSnapshot)
		}
		if string(viewSnapshot) != "bc" {
			t.Fatalf("view snapshot changed after parent mutation: %q", viewSnapshot)
		}

		currentView, err := view.ExecutableBytes()
		if err != nil {
			t.Fatal(err)
		}
		if string(currentView) != "XY" {
			t.Fatalf("fresh view snapshot = %q, want XY", currentView)
		}
	})
}

// TestCompositeEmptyExecutableSnapshotsAndViews verifies zero-length roots and
// boundary views preserve snapshot, access, and range semantics.
func TestCompositeEmptyExecutableSnapshotsAndViews(t *testing.T) {
	t.Run("empty array root", func(t *testing.T) {
		root := ArrayFrom(nil)
		snapshot, err := root.ExecutableValues()
		if err != nil {
			t.Fatalf("ExecutableValues on empty root: %v", err)
		}
		if len(snapshot) != 0 || cap(snapshot) != 0 {
			t.Fatalf("empty root snapshot len/cap = %d/%d, want 0/0", len(snapshot), cap(snapshot))
		}
		snapshot = append(snapshot, Object{Kind: IntegerKind, Value: int64(9)})
		if root.Len() != 0 {
			t.Fatalf("appending to empty snapshot changed root length: %d", root.Len())
		}
		if err := root.SetAccess(ExecuteOnly); err != nil {
			t.Fatal(err)
		}
		if got, err := root.ExecutableValues(); err != nil || len(got) != 0 {
			t.Fatalf("ExecuteOnly empty root snapshot = %#v, %v", got, err)
		}
		if err := root.SetAccess(NoAccess); err != nil {
			t.Fatal(err)
		}
		if _, err := root.ExecutableValues(); err == nil {
			t.Fatal("NoAccess empty root produced executable snapshot")
		}
	})

	t.Run("array boundary views", func(t *testing.T) {
		root := ArrayFrom([]Object{
			{Kind: IntegerKind, Value: int64(1)},
			{Kind: IntegerKind, Value: int64(2)},
		})
		for _, boundary := range []int{0, root.Len()} {
			view, err := root.Slice(boundary, boundary)
			if err != nil {
				t.Fatalf("Slice(%d,%d): %v", boundary, boundary, err)
			}
			snapshot, err := view.ExecutableValues()
			if err != nil {
				t.Fatalf("ExecutableValues at boundary %d: %v", boundary, err)
			}
			if len(snapshot) != 0 || cap(snapshot) != 0 || view.Len() != 0 {
				t.Fatalf("boundary %d view/snapshot len/cap = %d/%d/%d", boundary, view.Len(), len(snapshot), cap(snapshot))
			}
			if err := view.Put(0, Object{Kind: IntegerKind, Value: int64(9)}); err == nil {
				t.Fatalf("empty boundary view %d accepted index 0 write", boundary)
			}
		}
		if got, err := root.Values(); err != nil || len(got) != 2 || got[0].Value != int64(1) || got[1].Value != int64(2) {
			t.Fatalf("root changed through empty boundary views: %#v, %v", got, err)
		}
	})

	t.Run("empty string root", func(t *testing.T) {
		root := NewString(nil)
		snapshot, err := root.ExecutableBytes()
		if err != nil {
			t.Fatalf("ExecutableBytes on empty root: %v", err)
		}
		if len(snapshot) != 0 || cap(snapshot) != 0 {
			t.Fatalf("empty root snapshot len/cap = %d/%d, want 0/0", len(snapshot), cap(snapshot))
		}
		snapshot = append(snapshot, 'x')
		if root.Len() != 0 {
			t.Fatalf("appending to empty snapshot changed root length: %d", root.Len())
		}
		if err := root.SetAccess(ExecuteOnly); err != nil {
			t.Fatal(err)
		}
		if got, err := root.ExecutableBytes(); err != nil || len(got) != 0 {
			t.Fatalf("ExecuteOnly empty root snapshot = %q, %v", got, err)
		}
		if err := root.SetAccess(NoAccess); err != nil {
			t.Fatal(err)
		}
		if _, err := root.ExecutableBytes(); err == nil {
			t.Fatal("NoAccess empty root produced executable snapshot")
		}
	})

	t.Run("string boundary views", func(t *testing.T) {
		root := NewString([]byte("ab"))
		for _, boundary := range []int{0, root.Len()} {
			view, err := root.Slice(boundary, boundary)
			if err != nil {
				t.Fatalf("Slice(%d,%d): %v", boundary, boundary, err)
			}
			snapshot, err := view.ExecutableBytes()
			if err != nil {
				t.Fatalf("ExecutableBytes at boundary %d: %v", boundary, err)
			}
			if len(snapshot) != 0 || cap(snapshot) != 0 || view.Len() != 0 {
				t.Fatalf("boundary %d view/snapshot len/cap = %d/%d/%d", boundary, view.Len(), len(snapshot), cap(snapshot))
			}
			if err := view.Put(0, 'x'); err == nil {
				t.Fatalf("empty boundary view %d accepted index 0 write", boundary)
			}
		}
		if got, err := root.Text(); err != nil || got != "ab" {
			t.Fatalf("root changed through empty boundary views: %q, %v", got, err)
		}
	})
}

// TestCompositeNestedEmptyViewsPreserveRangeAndAccess verifies that repeated
// zero-length slicing keeps an empty range and carries access restrictions
// through every descendant view for both composite object types.
func TestCompositeNestedEmptyViewsPreserveRangeAndAccess(t *testing.T) {
	t.Run("array nested empty views", func(t *testing.T) {
		root := ArrayFrom([]Object{
			{Kind: IntegerKind, Value: int64(1)},
			{Kind: IntegerKind, Value: int64(2)},
		})
		for _, boundary := range []int{0, root.Len()} {
			t.Run(fmt.Sprintf("boundary_%d", boundary), func(t *testing.T) {
				child, err := root.Slice(boundary, boundary)
				if err != nil {
					t.Fatal(err)
				}
				if err := child.SetAccess(ReadOnly); err != nil {
					t.Fatal(err)
				}
				grandchild, err := child.Slice(0, 0)
				if err != nil {
					t.Fatalf("slice empty child: %v", err)
				}
				greatGrandchild, err := grandchild.Slice(0, 0)
				if err != nil {
					t.Fatalf("slice empty grandchild: %v", err)
				}
				for name, view := range map[string]*Array{
					"child": child, "grandchild": grandchild, "great-grandchild": greatGrandchild,
				} {
					if view.Len() != 0 {
						t.Errorf("%s Len = %d, want 0", name, view.Len())
					}
					if view.Access() != ReadOnly {
						t.Errorf("%s Access = %v, want ReadOnly", name, view.Access())
					}
					if err := view.SetAccess(ReadWrite); err == nil {
						t.Errorf("%s unexpectedly elevated access", name)
					}
					if _, err := view.ExecutableValues(); err != nil {
						t.Errorf("%s executable snapshot failed despite retained execute access: %v", name, err)
					}
					if err := view.Put(0, Object{Kind: IntegerKind, Value: int64(9)}); err == nil {
						t.Errorf("%s unexpectedly accepted index-zero write", name)
					}
				}
				if boundary < root.Len() {
					if err := root.Put(boundary, Object{Kind: IntegerKind, Value: int64(7)}); err != nil {
						t.Fatalf("mutate parent at boundary %d: %v", boundary, err)
					}
				}
				for name, view := range map[string]*Array{
					"child": child, "grandchild": grandchild, "great-grandchild": greatGrandchild,
				} {
					snapshot, err := view.Values()
					if err != nil {
						t.Fatalf("%s Values: %v", name, err)
					}
					if len(snapshot) != 0 {
						t.Errorf("%s became non-empty after parent mutation: %#v", name, snapshot)
					}
				}
			})
		}
	})

	t.Run("string nested empty views", func(t *testing.T) {
		root := NewString([]byte("ab"))
		for _, boundary := range []int{0, root.Len()} {
			t.Run(fmt.Sprintf("boundary_%d", boundary), func(t *testing.T) {
				child, err := root.Slice(boundary, boundary)
				if err != nil {
					t.Fatal(err)
				}
				if err := child.SetAccess(ReadOnly); err != nil {
					t.Fatal(err)
				}
				grandchild, err := child.Slice(0, 0)
				if err != nil {
					t.Fatalf("slice empty child: %v", err)
				}
				greatGrandchild, err := grandchild.Slice(0, 0)
				if err != nil {
					t.Fatalf("slice empty grandchild: %v", err)
				}
				for name, view := range map[string]*String{
					"child": child, "grandchild": grandchild, "great-grandchild": greatGrandchild,
				} {
					if view.Len() != 0 {
						t.Errorf("%s Len = %d, want 0", name, view.Len())
					}
					if view.Access() != ReadOnly {
						t.Errorf("%s Access = %v, want ReadOnly", name, view.Access())
					}
					if err := view.SetAccess(ReadWrite); err == nil {
						t.Errorf("%s unexpectedly elevated access", name)
					}
					if _, err := view.ExecutableBytes(); err != nil {
						t.Errorf("%s executable snapshot failed despite retained execute access: %v", name, err)
					}
					if err := view.Put(0, 'x'); err == nil {
						t.Errorf("%s unexpectedly accepted index-zero write", name)
					}
				}
				if boundary < root.Len() {
					if err := root.Put(boundary, 'z'); err != nil {
						t.Fatalf("mutate parent at boundary %d: %v", boundary, err)
					}
				}
				for name, view := range map[string]*String{
					"child": child, "grandchild": grandchild, "great-grandchild": greatGrandchild,
				} {
					snapshot, err := view.Bytes()
					if err != nil {
						t.Fatalf("%s Bytes: %v", name, err)
					}
					if len(snapshot) != 0 {
						t.Errorf("%s became non-empty after parent mutation: %q", name, snapshot)
					}
				}
			})
		}
	})
}

// TestCompositeNestedSliceOffsetsAndEmptyRangeValidation verifies nested
// non-empty views map relative indices to the original backing storage and
// empty views cannot be sliced into a non-empty or out-of-range region.
func TestCompositeNestedSliceOffsetsAndEmptyRangeValidation(t *testing.T) {
	t.Run("array relative offsets", func(t *testing.T) {
		root := ArrayFrom([]Object{
			{Kind: IntegerKind, Value: int64(10)},
			{Kind: IntegerKind, Value: int64(20)},
			{Kind: IntegerKind, Value: int64(30)},
			{Kind: IntegerKind, Value: int64(40)},
			{Kind: IntegerKind, Value: int64(50)},
		})
		parent, err := root.Slice(1, 5)
		if err != nil {
			t.Fatal(err)
		}
		child, err := parent.Slice(1, 3)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := child.Values(); err != nil || len(got) != 2 || got[0].Value != int64(30) || got[1].Value != int64(40) {
			t.Fatalf("nested child values = %#v, %v; want [30 40]", got, err)
		}
		if err := child.Put(0, Object{Kind: IntegerKind, Value: int64(300)}); err != nil {
			t.Fatalf("write child index 0: %v", err)
		}
		grandchild, err := child.Slice(1, 2)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := grandchild.Get(0); err != nil || got.Value != int64(40) {
			t.Fatalf("grandchild index 0 = %#v, %v; want 40", got, err)
		}
		if err := grandchild.Put(0, Object{Kind: IntegerKind, Value: int64(400)}); err != nil {
			t.Fatalf("write grandchild index 0: %v", err)
		}
		rootValues, err := root.Values()
		if err != nil {
			t.Fatal(err)
		}
		want := []int64{10, 20, 300, 400, 50}
		for i, value := range want {
			if rootValues[i].Value != value {
				t.Errorf("root[%d] = %v, want %d", i, rootValues[i].Value, value)
			}
		}
	})

	t.Run("array empty range validation", func(t *testing.T) {
		root := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}, {Kind: IntegerKind, Value: int64(2)}})
		parent, err := root.Slice(1, 2)
		if err != nil {
			t.Fatal(err)
		}
		empty, err := parent.Slice(1, 1)
		if err != nil {
			t.Fatal(err)
		}
		if view, err := empty.Slice(0, 0); err != nil || view.Len() != 0 {
			t.Fatalf("Slice(0,0) on empty nested view = %#v, %v", view, err)
		}
		for _, bounds := range [][2]int{{0, 1}, {1, 1}, {-1, 0}, {0, -1}} {
			if _, err := empty.Slice(bounds[0], bounds[1]); err == nil {
				t.Errorf("empty view Slice(%d,%d) unexpectedly succeeded", bounds[0], bounds[1])
			}
		}
		values, err := root.Values()
		if err != nil || len(values) != 2 || values[0].Value != int64(1) || values[1].Value != int64(2) {
			t.Fatalf("root changed after invalid empty-view slicing: %#v, %v", values, err)
		}
	})

	t.Run("string relative offsets", func(t *testing.T) {
		root := NewString([]byte("abcdef"))
		parent, err := root.Slice(1, 6)
		if err != nil {
			t.Fatal(err)
		}
		child, err := parent.Slice(2, 5)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := child.Text(); err != nil || got != "def" {
			t.Fatalf("nested child text = %q, %v; want def", got, err)
		}
		if err := child.Put(0, 'D'); err != nil {
			t.Fatalf("write child index 0: %v", err)
		}
		grandchild, err := child.Slice(1, 3)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := grandchild.Text(); err != nil || got != "ef" {
			t.Fatalf("grandchild text = %q, %v; want ef", got, err)
		}
		if err := grandchild.Put(0, 'E'); err != nil {
			t.Fatalf("write grandchild index 0: %v", err)
		}
		text, err := root.Text()
		if err != nil || text != "abcDEf" {
			t.Fatalf("root text = %q, %v; want abcDEf", text, err)
		}
	})

	t.Run("string empty range validation", func(t *testing.T) {
		root := NewString([]byte("xy"))
		parent, err := root.Slice(1, 2)
		if err != nil {
			t.Fatal(err)
		}
		empty, err := parent.Slice(1, 1)
		if err != nil {
			t.Fatal(err)
		}
		if view, err := empty.Slice(0, 0); err != nil || view.Len() != 0 {
			t.Fatalf("Slice(0,0) on empty nested view = %#v, %v", view, err)
		}
		for _, bounds := range [][2]int{{0, 1}, {1, 1}, {-1, 0}, {0, -1}} {
			if _, err := empty.Slice(bounds[0], bounds[1]); err == nil {
				t.Errorf("empty view Slice(%d,%d) unexpectedly succeeded", bounds[0], bounds[1])
			}
		}
		text, err := root.Text()
		if err != nil || text != "xy" {
			t.Fatalf("root changed after invalid empty-view slicing: %q, %v", text, err)
		}
	})
}

// TestCompositeSiblingViewBoundariesAndOverlap verifies first, last, and
// single-element slices from an intermediate view, plus shared writes across
// overlapping sibling views without affecting disjoint elements.
func TestCompositeSiblingViewBoundariesAndOverlap(t *testing.T) {
	t.Run("array boundaries and overlapping siblings", func(t *testing.T) {
		root := ArrayFrom([]Object{
			{Kind: IntegerKind, Value: int64(0)},
			{Kind: IntegerKind, Value: int64(1)},
			{Kind: IntegerKind, Value: int64(2)},
			{Kind: IntegerKind, Value: int64(3)},
			{Kind: IntegerKind, Value: int64(4)},
			{Kind: IntegerKind, Value: int64(5)},
		})
		middle, err := root.Slice(1, 5)
		if err != nil {
			t.Fatal(err)
		}
		cases := []struct {
			name       string
			start, end int
			want       []int64
		}{
			{"first element", 0, 1, []int64{1}},
			{"last element", 3, 4, []int64{4}},
			{"middle element", 1, 2, []int64{2}},
			{"whole parent", 0, 4, []int64{1, 2, 3, 4}},
			{"empty start", 0, 0, nil},
			{"empty end", 4, 4, nil},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				view, err := middle.Slice(tc.start, tc.end)
				if err != nil {
					t.Fatalf("Slice(%d,%d): %v", tc.start, tc.end, err)
				}
				got, err := view.Values()
				if err != nil {
					t.Fatal(err)
				}
				if len(got) != len(tc.want) {
					t.Fatalf("view length = %d, want %d", len(got), len(tc.want))
				}
				for i, want := range tc.want {
					if got[i].Value != want {
						t.Errorf("view[%d] = %v, want %d", i, got[i].Value, want)
					}
				}
			})
		}
		left, err := root.Slice(1, 4)
		if err != nil {
			t.Fatal(err)
		}
		right, err := root.Slice(3, 6)
		if err != nil {
			t.Fatal(err)
		}
		if err := left.Put(2, Object{Kind: IntegerKind, Value: int64(30)}); err != nil {
			t.Fatal(err)
		}
		if got, err := right.Get(0); err != nil || got.Value != int64(30) {
			t.Fatalf("overlap visible through right sibling = %#v, %v; want 30", got, err)
		}
		if err := right.Put(1, Object{Kind: IntegerKind, Value: int64(40)}); err != nil {
			t.Fatal(err)
		}
		if got, err := left.Get(2); err != nil || got.Value != int64(30) {
			t.Fatalf("left overlap after right disjoint write = %#v, %v; want 30", got, err)
		}
		values, err := root.Values()
		if err != nil {
			t.Fatal(err)
		}
		wantRoot := []int64{0, 1, 2, 30, 40, 5}
		for i, want := range wantRoot {
			if values[i].Value != want {
				t.Errorf("root[%d] = %v, want %d", i, values[i].Value, want)
			}
		}
	})

	t.Run("string boundaries and overlapping siblings", func(t *testing.T) {
		root := NewString([]byte("abcdef"))
		middle, err := root.Slice(1, 5)
		if err != nil {
			t.Fatal(err)
		}
		cases := []struct {
			name       string
			start, end int
			want       string
		}{
			{"first byte", 0, 1, "b"},
			{"last byte", 3, 4, "e"},
			{"middle byte", 1, 2, "c"},
			{"whole parent", 0, 4, "bcde"},
			{"empty start", 0, 0, ""},
			{"empty end", 4, 4, ""},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				view, err := middle.Slice(tc.start, tc.end)
				if err != nil {
					t.Fatalf("Slice(%d,%d): %v", tc.start, tc.end, err)
				}
				got, err := view.Text()
				if err != nil || got != tc.want {
					t.Fatalf("view text = %q, %v; want %q", got, err, tc.want)
				}
			})
		}
		left, err := root.Slice(1, 4)
		if err != nil {
			t.Fatal(err)
		}
		right, err := root.Slice(3, 6)
		if err != nil {
			t.Fatal(err)
		}
		if err := left.Put(2, 'D'); err != nil {
			t.Fatal(err)
		}
		if got, err := right.Get(0); err != nil || got != 'D' {
			t.Fatalf("overlap visible through right sibling = %q, %v; want D", got, err)
		}
		if err := right.Put(1, 'E'); err != nil {
			t.Fatal(err)
		}
		if got, err := left.Get(2); err != nil || got != 'D' {
			t.Fatalf("left overlap after right disjoint write = %q, %v; want D", got, err)
		}
		text, err := root.Text()
		if err != nil || text != "abcDEf" {
			t.Fatalf("root text = %q, %v; want abcDEf", text, err)
		}
	})
}

// TestCompositeSiblingAndDescendantAccessRestrictions verifies access changes
// are local snapshots: restricting one view does not rewrite its parent,
// siblings, or descendants that were created earlier.
func TestCompositeSiblingAndDescendantAccessRestrictions(t *testing.T) {
	t.Run("array local restrictions", func(t *testing.T) {
		root := ArrayFrom([]Object{
			{Kind: IntegerKind, Value: int64(10)},
			{Kind: IntegerKind, Value: int64(20)},
			{Kind: IntegerKind, Value: int64(30)},
		})
		restricted, err := root.Slice(0, 2)
		if err != nil {
			t.Fatal(err)
		}
		sibling, err := root.Slice(1, 3)
		if err != nil {
			t.Fatal(err)
		}
		existingDescendant, err := restricted.Slice(0, 2)
		if err != nil {
			t.Fatal(err)
		}
		if err := restricted.SetAccess(ReadOnly); err != nil {
			t.Fatal(err)
		}
		inheritedDescendant, err := restricted.Slice(1, 2)
		if err != nil {
			t.Fatalf("slice from ReadOnly view: %v", err)
		}
		if inheritedDescendant.Access() != ReadOnly {
			t.Fatalf("new descendant access = %v, want ReadOnly", inheritedDescendant.Access())
		}
		if err := restricted.SetAccess(NoAccess); err != nil {
			t.Fatal(err)
		}
		if _, err := restricted.Slice(0, 1); err == nil {
			t.Fatal("NoAccess view unexpectedly allowed Slice")
		}
		if root.Access() != ReadWrite || sibling.Access() != ReadWrite || existingDescendant.Access() != ReadWrite || inheritedDescendant.Access() != ReadOnly {
			t.Fatalf("access states root/restricted/sibling/existing/new = %v/%v/%v/%v/%v",
				root.Access(), restricted.Access(), sibling.Access(), existingDescendant.Access(), inheritedDescendant.Access())
		}
		if err := root.Put(0, Object{Kind: IntegerKind, Value: int64(11)}); err != nil {
			t.Fatalf("root write after local restrictions: %v", err)
		}
		if got, err := existingDescendant.Get(0); err != nil || got.Value != int64(11) {
			t.Fatalf("existing descendant after root write = %#v, %v; want 11", got, err)
		}
		if err := sibling.Put(0, Object{Kind: IntegerKind, Value: int64(31)}); err != nil {
			t.Fatalf("sibling write after local restrictions: %v", err)
		}
		if got, err := existingDescendant.Get(1); err != nil || got.Value != int64(31) {
			t.Fatalf("existing descendant after sibling write = %#v, %v; want 31", got, err)
		}
		if err := inheritedDescendant.Put(0, Object{Kind: IntegerKind, Value: int64(99)}); err == nil {
			t.Fatal("ReadOnly descendant unexpectedly allowed write")
		}
		if err := existingDescendant.SetAccess(ReadWrite); err != nil {
			t.Fatalf("existing descendant should retain independent ReadWrite access: %v", err)
		}
		if err := inheritedDescendant.SetAccess(ReadWrite); err == nil {
			t.Fatal("ReadOnly descendant unexpectedly elevated access")
		}
	})

	t.Run("string local restrictions", func(t *testing.T) {
		root := NewString([]byte("abc"))
		restricted, err := root.Slice(0, 2)
		if err != nil {
			t.Fatal(err)
		}
		sibling, err := root.Slice(1, 3)
		if err != nil {
			t.Fatal(err)
		}
		existingDescendant, err := restricted.Slice(0, 2)
		if err != nil {
			t.Fatal(err)
		}
		if err := restricted.SetAccess(ReadOnly); err != nil {
			t.Fatal(err)
		}
		inheritedDescendant, err := restricted.Slice(1, 2)
		if err != nil {
			t.Fatalf("slice from ReadOnly view: %v", err)
		}
		if inheritedDescendant.Access() != ReadOnly {
			t.Fatalf("new descendant access = %v, want ReadOnly", inheritedDescendant.Access())
		}
		if err := restricted.SetAccess(NoAccess); err != nil {
			t.Fatal(err)
		}
		if _, err := restricted.Slice(0, 1); err == nil {
			t.Fatal("NoAccess view unexpectedly allowed Slice")
		}
		if root.Access() != ReadWrite || sibling.Access() != ReadWrite || existingDescendant.Access() != ReadWrite || inheritedDescendant.Access() != ReadOnly {
			t.Fatalf("access states root/restricted/sibling/existing/new = %v/%v/%v/%v/%v",
				root.Access(), restricted.Access(), sibling.Access(), existingDescendant.Access(), inheritedDescendant.Access())
		}
		if err := root.Put(0, 'A'); err != nil {
			t.Fatalf("root write after local restrictions: %v", err)
		}
		if got, err := existingDescendant.Text(); err != nil || got != "Ab" {
			t.Fatalf("existing descendant after root write = %q, %v; want Ab", got, err)
		}
		if err := sibling.Put(0, 'C'); err != nil {
			t.Fatalf("sibling write after local restrictions: %v", err)
		}
		if got, err := existingDescendant.Get(1); err != nil || got != 'C' {
			t.Fatalf("existing descendant after sibling write = %q, %v; want C", got, err)
		}
		if err := inheritedDescendant.Put(0, 'X'); err == nil {
			t.Fatal("ReadOnly descendant unexpectedly allowed write")
		}
		if err := existingDescendant.SetAccess(ReadWrite); err != nil {
			t.Fatalf("existing descendant should retain independent ReadWrite access: %v", err)
		}
		if err := inheritedDescendant.SetAccess(ReadWrite); err == nil {
			t.Fatal("ReadOnly descendant unexpectedly elevated access")
		}
	})
}

// TestCompositeExecuteOnlyViewTransitionsAndIsolation covers the ExecuteOnly
// transition path on nested views and confirms it cannot be used to derive a
// readable or writable child view.
func TestCompositeExecuteOnlyViewTransitionsAndIsolation(t *testing.T) {
	t.Run("array", func(t *testing.T) {
		root := ArrayFrom([]Object{
			{Kind: IntegerKind, Value: int64(4)},
			{Kind: IntegerKind, Value: int64(5)},
			{Kind: IntegerKind, Value: int64(6)},
		})
		executable, err := root.Slice(0, 2)
		if err != nil {
			t.Fatal(err)
		}
		sibling, err := root.Slice(1, 3)
		if err != nil {
			t.Fatal(err)
		}
		if err := executable.SetAccess(ExecuteOnly); err != nil {
			t.Fatal(err)
		}
		if !executable.CanExecute() {
			t.Fatal("ExecuteOnly array view cannot execute")
		}
		if _, err := executable.ExecutableValues(); err != nil {
			t.Fatalf("ExecuteOnly snapshot: %v", err)
		}
		if _, err := executable.Get(0); err == nil {
			t.Fatal("ExecuteOnly view unexpectedly readable")
		}
		if _, err := executable.Values(); err == nil {
			t.Fatal("ExecuteOnly Values unexpectedly succeeded")
		}
		if err := executable.Put(0, Object{Kind: IntegerKind, Value: int64(40)}); err == nil {
			t.Fatal("ExecuteOnly view unexpectedly writable")
		}
		if _, err := executable.Slice(0, 1); err == nil {
			t.Fatal("ExecuteOnly view unexpectedly allowed a derived slice")
		}
		for _, access := range []Access{ReadWrite, ReadOnly} {
			if err := executable.SetAccess(access); err == nil {
				t.Errorf("ExecuteOnly view unexpectedly elevated/changed to access %v", access)
			}
		}
		if err := executable.SetAccess(NoAccess); err != nil {
			t.Fatalf("ExecuteOnly to NoAccess: %v", err)
		}
		if executable.CanExecute() {
			t.Fatal("NoAccess view still reports executable")
		}
		if _, err := executable.ExecutableValues(); err == nil {
			t.Fatal("NoAccess executable snapshot unexpectedly succeeded")
		}
		if got, err := root.Get(0); err != nil || got.Value != int64(4) {
			t.Fatalf("root after rejected view operations = %#v, %v", got, err)
		}
		if err := sibling.Put(0, Object{Kind: IntegerKind, Value: int64(60)}); err != nil {
			t.Fatalf("sibling should remain writable: %v", err)
		}
		if got, err := root.Get(1); err != nil || got.Value != int64(60) {
			t.Fatalf("root after sibling write = %#v, %v; want 60", got, err)
		}
	})

	t.Run("string", func(t *testing.T) {
		root := NewString([]byte("abc"))
		executable, err := root.Slice(0, 2)
		if err != nil {
			t.Fatal(err)
		}
		sibling, err := root.Slice(1, 3)
		if err != nil {
			t.Fatal(err)
		}
		if err := executable.SetAccess(ExecuteOnly); err != nil {
			t.Fatal(err)
		}
		if !executable.CanExecute() {
			t.Fatal("ExecuteOnly string view cannot execute")
		}
		if _, err := executable.ExecutableBytes(); err != nil {
			t.Fatalf("ExecuteOnly snapshot: %v", err)
		}
		if _, err := executable.Get(0); err == nil {
			t.Fatal("ExecuteOnly view unexpectedly readable")
		}
		if _, err := executable.Bytes(); err == nil {
			t.Fatal("ExecuteOnly Bytes unexpectedly succeeded")
		}
		if err := executable.Put(0, 'X'); err == nil {
			t.Fatal("ExecuteOnly view unexpectedly writable")
		}
		if _, err := executable.Slice(0, 1); err == nil {
			t.Fatal("ExecuteOnly view unexpectedly allowed a derived slice")
		}
		for _, access := range []Access{ReadWrite, ReadOnly} {
			if err := executable.SetAccess(access); err == nil {
				t.Errorf("ExecuteOnly view unexpectedly elevated/changed to access %v", access)
			}
		}
		if err := executable.SetAccess(NoAccess); err != nil {
			t.Fatalf("ExecuteOnly to NoAccess: %v", err)
		}
		if executable.CanExecute() {
			t.Fatal("NoAccess view still reports executable")
		}
		if _, err := executable.ExecutableBytes(); err == nil {
			t.Fatal("NoAccess executable snapshot unexpectedly succeeded")
		}
		if got, err := root.Text(); err != nil || got != "abc" {
			t.Fatalf("root after rejected view operations = %q, %v", got, err)
		}
		if err := sibling.Put(0, 'C'); err != nil {
			t.Fatalf("sibling should remain writable: %v", err)
		}
		if got, err := root.Text(); err != nil || got != "aCc" {
			t.Fatalf("root after sibling write = %q, %v; want aCc", got, err)
		}
	})
}

// TestCompositeAccessTransitionMatrix verifies every old/new permission pair
// and confirms rejected or invalid transitions leave the current mode intact.
func TestCompositeAccessTransitionMatrix(t *testing.T) {
	modes := []Access{ReadWrite, ReadOnly, ExecuteOnly, NoAccess}
	allowed := map[Access]map[Access]bool{
		ReadWrite:   {ReadWrite: true, ReadOnly: true, ExecuteOnly: true, NoAccess: true},
		ReadOnly:    {ReadOnly: true, ExecuteOnly: true, NoAccess: true},
		ExecuteOnly: {ExecuteOnly: true, NoAccess: true},
		NoAccess:    {NoAccess: true},
	}

	for _, initial := range modes {
		for _, next := range modes {
			wantAllowed := allowed[initial][next]
			t.Run(fmt.Sprintf("array/%d-to-%d", initial, next), func(t *testing.T) {
				value := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}})
				if err := value.SetAccess(initial); err != nil {
					t.Fatalf("set initial access %v: %v", initial, err)
				}
				err := value.SetAccess(next)
				if (err == nil) != wantAllowed {
					t.Fatalf("SetAccess(%v -> %v) error = %v, allowed = %v", initial, next, err, wantAllowed)
				}
				want := initial
				if wantAllowed {
					want = next
				}
				if got := value.Access(); got != want {
					t.Fatalf("access after transition = %v, want %v", got, want)
				}
			})

			t.Run(fmt.Sprintf("string/%d-to-%d", initial, next), func(t *testing.T) {
				value := NewString([]byte("x"))
				if err := value.SetAccess(initial); err != nil {
					t.Fatalf("set initial access %v: %v", initial, err)
				}
				err := value.SetAccess(next)
				if (err == nil) != wantAllowed {
					t.Fatalf("SetAccess(%v -> %v) error = %v, allowed = %v", initial, next, err, wantAllowed)
				}
				want := initial
				if wantAllowed {
					want = next
				}
				if got := value.Access(); got != want {
					t.Fatalf("access after transition = %v, want %v", got, want)
				}
			})
		}
	}

	t.Run("invalid mode preserves array access", func(t *testing.T) {
		value := ArrayFrom([]Object{{Kind: NullKind}})
		for _, invalid := range []Access{4, 255} {
			if err := value.SetAccess(invalid); err == nil {
				t.Errorf("SetAccess(%d) unexpectedly succeeded", invalid)
			}
			if got := value.Access(); got != ReadWrite {
				t.Errorf("access after invalid mode %d = %v, want ReadWrite", invalid, got)
			}
		}
	})
	t.Run("invalid mode preserves string access", func(t *testing.T) {
		value := NewString([]byte("x"))
		for _, invalid := range []Access{4, 255} {
			if err := value.SetAccess(invalid); err == nil {
				t.Errorf("SetAccess(%d) unexpectedly succeeded", invalid)
			}
			if got := value.Access(); got != ReadWrite {
				t.Errorf("access after invalid mode %d = %v, want ReadWrite", invalid, got)
			}
		}
	})
}

// TestCompositeEmptyViewAccessMatrix verifies that zero-length Array and
// String views enforce the same read/write/execute/slice permissions as
// non-empty values, without allowing boundary operations to escape the view.
func TestCompositeEmptyViewAccessMatrix(t *testing.T) {
	modes := []struct {
		name                            string
		access                          Access
		readable, executable, sliceable bool
	}{
		{name: "read-write", access: ReadWrite, readable: true, executable: true, sliceable: true},
		{name: "read-only", access: ReadOnly, readable: true, executable: true, sliceable: true},
		{name: "execute-only", access: ExecuteOnly, executable: true},
		{name: "no-access", access: NoAccess},
	}

	for _, mode := range modes {
		t.Run("array/"+mode.name, func(t *testing.T) {
			root := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}, {Kind: IntegerKind, Value: int64(2)}})
			view, err := root.Slice(1, 1)
			if err != nil {
				t.Fatal(err)
			}
			if err := view.SetAccess(mode.access); err != nil {
				t.Fatal(err)
			}
			if view.Len() != 0 {
				t.Fatalf("Len = %d, want 0", view.Len())
			}
			values, valuesErr := view.Values()
			executableValues, executableErr := view.ExecutableValues()
			if valuesErr == nil && (values == nil || len(values) != 0) {
				t.Errorf("Values() = %#v, want non-nil empty snapshot", values)
			}
			if executableErr == nil && (executableValues == nil || len(executableValues) != 0) {
				t.Errorf("ExecutableValues() = %#v, want non-nil empty snapshot", executableValues)
			}
			_, getErr := view.Get(0)
			putErr := view.Put(0, Object{Kind: IntegerKind, Value: int64(9)})
			_, sliceErr := view.Slice(0, 0)
			if (valuesErr == nil) != mode.readable {
				t.Errorf("Values allowed=%v, want %v (err=%v)", valuesErr == nil, mode.readable, valuesErr)
			}
			if (executableErr == nil) != mode.executable {
				t.Errorf("ExecutableValues allowed=%v, want %v (err=%v)", executableErr == nil, mode.executable, executableErr)
			}
			if getErr == nil {
				t.Error("Get(0) succeeded on empty view")
			}
			if putErr == nil {
				t.Error("Put(0) succeeded on empty view")
			}
			if (sliceErr == nil) != mode.sliceable {
				t.Errorf("Slice(0,0) allowed=%v, want %v (err=%v)", sliceErr == nil, mode.sliceable, sliceErr)
			}
			if sliceErr == nil {
				child, err := view.Slice(0, 0)
				if err != nil {
					t.Fatal(err)
				}
				if child.Len() != 0 || child.Access() != mode.access {
					t.Errorf("child Len/Access = %d/%v, want 0/%v", child.Len(), child.Access(), mode.access)
				}
			}
			if got, err := root.Values(); err != nil || len(got) != 2 || got[0].Value != int64(1) || got[1].Value != int64(2) {
				t.Errorf("root changed through empty view: %#v, %v", got, err)
			}
		})

		t.Run("string/"+mode.name, func(t *testing.T) {
			root := NewString([]byte("ab"))
			view, err := root.Slice(1, 1)
			if err != nil {
				t.Fatal(err)
			}
			if err := view.SetAccess(mode.access); err != nil {
				t.Fatal(err)
			}
			if view.Len() != 0 {
				t.Fatalf("Len = %d, want 0", view.Len())
			}
			data, bytesErr := view.Bytes()
			executableData, executableErr := view.ExecutableBytes()
			if bytesErr == nil && (data == nil || len(data) != 0) {
				t.Errorf("Bytes() = %#v, want non-nil empty snapshot", data)
			}
			if executableErr == nil && (executableData == nil || len(executableData) != 0) {
				t.Errorf("ExecutableBytes() = %#v, want non-nil empty snapshot", executableData)
			}
			_, getErr := view.Get(0)
			putErr := view.Put(0, 'x')
			_, sliceErr := view.Slice(0, 0)
			if (bytesErr == nil) != mode.readable {
				t.Errorf("Bytes allowed=%v, want %v (err=%v)", bytesErr == nil, mode.readable, bytesErr)
			}
			if (executableErr == nil) != mode.executable {
				t.Errorf("ExecutableBytes allowed=%v, want %v (err=%v)", executableErr == nil, mode.executable, executableErr)
			}
			if getErr == nil {
				t.Error("Get(0) succeeded on empty view")
			}
			if putErr == nil {
				t.Error("Put(0) succeeded on empty view")
			}
			if (sliceErr == nil) != mode.sliceable {
				t.Errorf("Slice(0,0) allowed=%v, want %v (err=%v)", sliceErr == nil, mode.sliceable, sliceErr)
			}
			if sliceErr == nil {
				child, err := view.Slice(0, 0)
				if err != nil {
					t.Fatal(err)
				}
				if child.Len() != 0 || child.Access() != mode.access {
					t.Errorf("child Len/Access = %d/%v, want 0/%v", child.Len(), child.Access(), mode.access)
				}
			}
			if got, err := root.Text(); err != nil || got != "ab" {
				t.Errorf("root changed through empty view: %q, %v", got, err)
			}
		})
	}
}

// TestCompositeNestedExecuteOnlySnapshotsAndSiblingIsolation verifies that
// nested ExecuteOnly views expose only their own executable snapshots while
// preserving independent permissions and shared backing-store visibility.
func TestCompositeNestedExecuteOnlySnapshotsAndSiblingIsolation(t *testing.T) {
	t.Run("array nested views", func(t *testing.T) {
		root := ArrayFrom([]Object{
			{Kind: IntegerKind, Value: int64(0)},
			{Kind: IntegerKind, Value: int64(1)},
			{Kind: IntegerKind, Value: int64(2)},
			{Kind: IntegerKind, Value: int64(3)},
			{Kind: IntegerKind, Value: int64(4)},
			{Kind: IntegerKind, Value: int64(5)},
		})
		parent, err := root.Slice(1, 5)
		if err != nil {
			t.Fatal(err)
		}
		child, err := parent.Slice(1, 3)
		if err != nil {
			t.Fatal(err)
		}
		grandchild, err := child.Slice(0, 2)
		if err != nil {
			t.Fatal(err)
		}
		sibling, err := root.Slice(2, 4)
		if err != nil {
			t.Fatal(err)
		}

		if err := child.SetAccess(ExecuteOnly); err != nil {
			t.Fatal(err)
		}
		if err := grandchild.SetAccess(ExecuteOnly); err != nil {
			t.Fatal(err)
		}
		for name, view := range map[string]*Array{"child": child, "grandchild": grandchild} {
			if !view.CanExecute() {
				t.Errorf("%s should be executable", name)
			}
			if _, err := view.Get(0); err == nil {
				t.Errorf("%s unexpectedly readable", name)
			}
			if _, err := view.Values(); err == nil {
				t.Errorf("%s Values unexpectedly succeeded", name)
			}
			if err := view.Put(0, Object{Kind: IntegerKind, Value: int64(90)}); err == nil {
				t.Errorf("%s unexpectedly writable", name)
			}
			if _, err := view.Slice(0, 1); err == nil {
				t.Errorf("%s unexpectedly allowed nested Slice", name)
			}
		}
		snapshot, err := child.ExecutableValues()
		if err != nil {
			t.Fatal(err)
		}
		if len(snapshot) != 2 || snapshot[0].Value != int64(2) || snapshot[1].Value != int64(3) {
			t.Fatalf("child snapshot = %#v, want [2 3]", snapshot)
		}
		grandSnapshot, err := grandchild.ExecutableValues()
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(grandSnapshot, snapshot) {
			t.Fatalf("grandchild snapshot = %#v, want %#v", grandSnapshot, snapshot)
		}
		snapshot[0] = Object{Kind: IntegerKind, Value: int64(200)}
		if fresh, err := child.ExecutableValues(); err != nil || fresh[0].Value != int64(2) {
			t.Fatalf("mutating snapshot changed child: %#v, %v", fresh, err)
		}

		if parent.Access() != ReadWrite || root.Access() != ReadWrite || sibling.Access() != ReadWrite {
			t.Fatalf("unrelated permissions changed: root/parent/sibling=%v/%v/%v", root.Access(), parent.Access(), sibling.Access())
		}
		if err := root.Put(2, Object{Kind: IntegerKind, Value: int64(20)}); err != nil {
			t.Fatal(err)
		}
		if snapshot[1].Value != int64(3) {
			t.Fatalf("captured snapshot changed after root mutation: %#v", snapshot)
		}
		if fresh, err := child.ExecutableValues(); err != nil || fresh[0].Value != int64(20) {
			t.Fatalf("fresh child snapshot after root mutation = %#v, %v", fresh, err)
		}
		if got, err := sibling.Get(0); err != nil || got.Value != int64(20) {
			t.Fatalf("sibling did not observe shared write: %#v, %v", got, err)
		}
		if err := sibling.Put(1, Object{Kind: IntegerKind, Value: int64(30)}); err != nil {
			t.Fatal(err)
		}
		if fresh, err := child.ExecutableValues(); err != nil || fresh[1].Value != int64(30) {
			t.Fatalf("child snapshot did not observe sibling write: %#v, %v", fresh, err)
		}
	})

	t.Run("string nested views", func(t *testing.T) {
		root := NewString([]byte("012345"))
		parent, err := root.Slice(1, 5)
		if err != nil {
			t.Fatal(err)
		}
		child, err := parent.Slice(1, 3)
		if err != nil {
			t.Fatal(err)
		}
		grandchild, err := child.Slice(0, 2)
		if err != nil {
			t.Fatal(err)
		}
		sibling, err := root.Slice(2, 4)
		if err != nil {
			t.Fatal(err)
		}

		if err := child.SetAccess(ExecuteOnly); err != nil {
			t.Fatal(err)
		}
		if err := grandchild.SetAccess(ExecuteOnly); err != nil {
			t.Fatal(err)
		}
		for name, view := range map[string]*String{"child": child, "grandchild": grandchild} {
			if !view.CanExecute() {
				t.Errorf("%s should be executable", name)
			}
			if _, err := view.Get(0); err == nil {
				t.Errorf("%s unexpectedly readable", name)
			}
			if _, err := view.Bytes(); err == nil {
				t.Errorf("%s Bytes unexpectedly succeeded", name)
			}
			if err := view.Put(0, 'X'); err == nil {
				t.Errorf("%s unexpectedly writable", name)
			}
			if _, err := view.Slice(0, 1); err == nil {
				t.Errorf("%s unexpectedly allowed nested Slice", name)
			}
		}
		snapshot, err := child.ExecutableBytes()
		if err != nil {
			t.Fatal(err)
		}
		if string(snapshot) != "23" {
			t.Fatalf("child snapshot = %q, want 23", snapshot)
		}
		grandSnapshot, err := grandchild.ExecutableBytes()
		if err != nil {
			t.Fatal(err)
		}
		if string(grandSnapshot) != string(snapshot) {
			t.Fatalf("grandchild snapshot = %q, want %q", grandSnapshot, snapshot)
		}
		snapshot[0] = 'X'
		if fresh, err := child.ExecutableBytes(); err != nil || string(fresh) != "23" {
			t.Fatalf("mutating snapshot changed child: %q, %v", fresh, err)
		}

		if parent.Access() != ReadWrite || root.Access() != ReadWrite || sibling.Access() != ReadWrite {
			t.Fatalf("unrelated permissions changed: root/parent/sibling=%v/%v/%v", root.Access(), parent.Access(), sibling.Access())
		}
		if err := root.Put(2, 'A'); err != nil {
			t.Fatal(err)
		}
		if string(snapshot) != "X3" {
			t.Fatalf("captured snapshot changed after root mutation: %q", snapshot)
		}
		if fresh, err := child.ExecutableBytes(); err != nil || string(fresh) != "A3" {
			t.Fatalf("fresh child snapshot after root mutation = %q, %v", fresh, err)
		}
		if got, err := sibling.Get(0); err != nil || got != 'A' {
			t.Fatalf("sibling did not observe shared write: %q, %v", got, err)
		}
		if err := sibling.Put(1, 'B'); err != nil {
			t.Fatal(err)
		}
		if fresh, err := child.ExecutableBytes(); err != nil || string(fresh) != "AB" {
			t.Fatalf("child snapshot did not observe sibling write: %q, %v", fresh, err)
		}
	})
}

func TestDictionaryEntriesShallowCompositeSnapshotContract(t *testing.T) {
	dictionary, err := NewDictionary(3)
	if err != nil {
		t.Fatalf("NewDictionary: %v", err)
	}

	array := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}})
	stringValue := NewString([]byte("abc"))
	structural := Object{Kind: ArrayKind, Children: []Object{{Kind: IntegerKind, Value: int64(7)}}}
	entries := []Entry{
		{Key: Object{Kind: LiteralNameKind, Value: "array"}, Value: Object{Kind: ArrayKind, Value: array}},
		{Key: Object{Kind: LiteralNameKind, Value: "string"}, Value: Object{Kind: StringKind, Value: stringValue}},
		{Key: Object{Kind: LiteralNameKind, Value: "structural"}, Value: structural},
	}
	for _, entry := range entries {
		if err := dictionary.Put(entry.Key, entry.Value); err != nil {
			t.Fatalf("Put %v: %v", entry.Key.Value, err)
		}
	}

	snapshot := dictionary.Entries()
	if len(snapshot) != 3 {
		t.Fatalf("Entries length = %d, want 3", len(snapshot))
	}

	// Keep shallow payload copies before replacing the detached Entry slot.
	arraySnapshot := snapshot[0].Value
	stringSnapshot := snapshot[1].Value
	structuralSnapshot := snapshot[2].Value

	// The Entry slice and its slots are detached from dictionary storage.
	snapshot[0].Key.Value = "changed-key"
	snapshot[0].Value = Object{Kind: BooleanKind, Value: false}
	got, found, err := dictionary.Get(Object{Kind: LiteralNameKind, Value: "array"})
	if err != nil || !found || got.Kind != ArrayKind || got.Value != array {
		t.Fatalf("dictionary entry changed after replacing snapshot slot: %#v found=%v err=%v", got, found, err)
	}
	if _, found, err := dictionary.Get(Object{Kind: LiteralNameKind, Value: "changed-key"}); err != nil || found {
		t.Fatalf("snapshot key mutation leaked into dictionary: found=%v err=%v", found, err)
	}

	// Object payloads are intentionally shallow: runtime composite references
	// remain shared between the dictionary and the returned entry snapshot.
	if err := stringSnapshot.Value.(*String).Put(0, 'X'); err != nil {
		t.Fatalf("mutate shared String payload: %v", err)
	}
	storedString, found, err := dictionary.Get(Object{Kind: LiteralNameKind, Value: "string"})
	if err != nil || !found {
		t.Fatalf("Get string entry: found=%v err=%v", found, err)
	}
	text, err := storedString.Value.(*String).Text()
	if err != nil || text != "Xbc" {
		t.Fatalf("shared String payload = %q, %v; want Xbc", text, err)
	}

	if err := arraySnapshot.Value.(*Array).Put(0, Object{Kind: IntegerKind, Value: int64(9)}); err != nil {
		t.Fatalf("mutate shared Array payload: %v", err)
	}
	storedArray, found, err := dictionary.Get(Object{Kind: LiteralNameKind, Value: "array"})
	if err != nil || !found {
		t.Fatalf("Get array entry: found=%v err=%v", found, err)
	}
	arrayValue, err := storedArray.Value.(*Array).Get(0)
	if err != nil || arrayValue.Value != int64(9) {
		t.Fatalf("shared Array payload = %#v, %v; want 9", arrayValue, err)
	}

	// Parsed/structural composites preserve their Children backing relationship
	// under the same shallow Object copy contract.
	structuralSnapshot.Children[0].Value = int64(11)
	storedStructural, found, err := dictionary.Get(Object{Kind: LiteralNameKind, Value: "structural"})
	if err != nil || !found || storedStructural.Children[0].Value != int64(11) {
		t.Fatalf("shared structural Children = %#v found=%v err=%v; want child 11", storedStructural.Children, found, err)
	}
}

func TestDictionaryCopyFromPreservesCompositePayloadAliases(t *testing.T) {
	source, err := NewDictionary(4)
	if err != nil {
		t.Fatalf("NewDictionary source: %v", err)
	}
	destination, err := NewDictionary(4)
	if err != nil {
		t.Fatalf("NewDictionary destination: %v", err)
	}

	sharedArrayKey := Object{Kind: LiteralNameKind, Value: "shared-array"}
	sourceStringKey := Object{Kind: LiteralNameKind, Value: "source-string"}
	structuralKey := Object{Kind: LiteralNameKind, Value: "structural"}
	destinationOnlyKey := Object{Kind: LiteralNameKind, Value: "destination-only"}

	sharedArray := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}})
	sourceString := NewString([]byte("source"))
	structural := Object{Kind: ProcedureKind, Children: []Object{
		{Kind: IntegerKind, Value: int64(7)},
		{Kind: LiteralNameKind, Value: "nested"},
	}}
	if err := source.Put(sharedArrayKey, Object{Kind: ArrayKind, Value: sharedArray}); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(sourceStringKey, Object{Kind: StringKind, Value: sourceString}); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(structuralKey, structural); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(destinationOnlyKey, Object{Kind: BooleanKind, Value: true}); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(sharedArrayKey, Object{Kind: ArrayKind, Value: ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(99)}})}); err != nil {
		t.Fatal(err)
	}

	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom: %v", err)
	}

	entries := destination.Entries()
	wantOrder := []string{"destination-only", "shared-array", "source-string", "structural"}
	if len(entries) != len(wantOrder) {
		t.Fatalf("destination entry count = %d, want %d", len(entries), len(wantOrder))
	}
	for i, want := range wantOrder {
		if entries[i].Key.Value != want {
			t.Errorf("destination entry %d key = %v, want %q", i, entries[i].Key.Value, want)
		}
	}

	// CopyFrom replaces the matching value and appends source-only keys, but
	// the copied Object payloads deliberately retain shallow composite aliases.
	if err := sharedArray.Put(0, Object{Kind: IntegerKind, Value: int64(2)}); err != nil {
		t.Fatalf("mutate source Array: %v", err)
	}
	copiedArray, found, err := destination.Get(sharedArrayKey)
	if err != nil || !found {
		t.Fatalf("Get copied Array: found=%v err=%v", found, err)
	}
	arrayElement, err := copiedArray.Value.(*Array).Get(0)
	if err != nil || arrayElement.Value != int64(2) {
		t.Fatalf("copied Array payload = %#v, %v; want shared value 2", arrayElement, err)
	}

	copiedString, found, err := destination.Get(sourceStringKey)
	if err != nil || !found {
		t.Fatalf("Get copied String: found=%v err=%v", found, err)
	}
	if err := copiedString.Value.(*String).Put(0, 'S'); err != nil {
		t.Fatalf("mutate copied String: %v", err)
	}
	sourceText, err := sourceString.Text()
	if err != nil || sourceText != "Source" {
		t.Fatalf("source String after destination mutation = %q, %v; want Source", sourceText, err)
	}

	structural.Children[1].Value = "changed"
	copiedStructural, found, err := destination.Get(structuralKey)
	if err != nil || !found || copiedStructural.Children[1].Value != "changed" {
		t.Fatalf("copied structural Children = %#v found=%v err=%v; want shared child", copiedStructural.Children, found, err)
	}

	// Dictionary membership is copied into independent entry slices even
	// though composite payloads are shared.
	if _, found, err := source.Get(destinationOnlyKey); err != nil || found {
		t.Fatalf("destination-only key leaked into source: found=%v err=%v", found, err)
	}
	if _, found, err := source.Delete(sourceStringKey); err != nil || !found {
		t.Fatalf("Delete source-only entry: found=%v err=%v", found, err)
	}
	if _, found, err := destination.Get(sourceStringKey); err != nil || !found {
		t.Fatalf("source deletion changed destination membership: found=%v err=%v", found, err)
	}
	if _, found, err := destination.Delete(destinationOnlyKey); err != nil || !found {
		t.Fatalf("Delete destination-only entry: found=%v err=%v", found, err)
	}
	if _, found, err := source.Get(destinationOnlyKey); err != nil || found {
		t.Fatalf("destination deletion changed source membership: found=%v err=%v", found, err)
	}
}

func TestDictionaryCopyFromPreservesNestedDictionaryReferenceGraph(t *testing.T) {
	leaf, err := NewDictionary(4)
	if err != nil {
		t.Fatalf("NewDictionary leaf: %v", err)
	}
	middle, err := NewDictionary(4)
	if err != nil {
		t.Fatalf("NewDictionary middle: %v", err)
	}
	source, err := NewDictionary(4)
	if err != nil {
		t.Fatalf("NewDictionary source: %v", err)
	}
	destination, err := NewDictionary(5)
	if err != nil {
		t.Fatalf("NewDictionary destination: %v", err)
	}

	leafKey := Object{Kind: LiteralNameKind, Value: "leaf"}
	leafAliasKey := Object{Kind: LiteralNameKind, Value: "leaf-alias"}
	middleKey := Object{Kind: LiteralNameKind, Value: "middle"}
	directKey := Object{Kind: LiteralNameKind, Value: "direct"}
	arrayKey := Object{Kind: LiteralNameKind, Value: "through-array"}
	procedureKey := Object{Kind: LiteralNameKind, Value: "through-procedure"}
	sourceOnlyKey := Object{Kind: LiteralNameKind, Value: "source-only"}
	destinationOnlyKey := Object{Kind: LiteralNameKind, Value: "destination-only"}

	if err := leaf.Put(leafKey, Object{Kind: IntegerKind, Value: int64(1)}); err != nil {
		t.Fatal(err)
	}
	leafObject := Object{Kind: DictionaryKind, Value: leaf}
	if err := middle.Put(middleKey, leafObject); err != nil {
		t.Fatal(err)
	}
	if err := middle.Put(leafAliasKey, leafObject); err != nil {
		t.Fatal(err)
	}
	array := ArrayFrom([]Object{{Kind: DictionaryKind, Value: middle}})
	procedure := Object{Kind: ProcedureKind, Children: []Object{
		{Kind: DictionaryKind, Value: middle},
		{Kind: DictionaryKind, Value: leaf},
	}}
	if err := source.Put(directKey, Object{Kind: DictionaryKind, Value: middle}); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(arrayKey, Object{Kind: ArrayKind, Value: array}); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(procedureKey, procedure); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(sourceOnlyKey, Object{Kind: BooleanKind, Value: true}); err != nil {
		t.Fatal(err)
	}
	if err := destination.Put(destinationOnlyKey, Object{Kind: BooleanKind, Value: false}); err != nil {
		t.Fatal(err)
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom: %v", err)
	}

	copiedMiddle, found, err := destination.Get(directKey)
	if err != nil || !found || copiedMiddle.Value != middle {
		t.Fatalf("direct nested Dictionary = %#v found=%v err=%v", copiedMiddle, found, err)
	}
	copiedArrayObject, found, err := destination.Get(arrayKey)
	if err != nil || !found {
		t.Fatalf("Get Array wrapper: found=%v err=%v", found, err)
	}
	arrayElement, err := copiedArrayObject.Value.(*Array).Get(0)
	if err != nil || arrayElement.Value != middle {
		t.Fatalf("Array nested Dictionary = %#v err=%v; want shared middle pointer", arrayElement, err)
	}
	copiedProcedure, found, err := destination.Get(procedureKey)
	if err != nil || !found || len(copiedProcedure.Children) != 2 {
		t.Fatalf("Get Procedure wrapper: %#v found=%v err=%v", copiedProcedure, found, err)
	}
	if copiedProcedure.Children[0].Value != middle || copiedProcedure.Children[1].Value != leaf {
		t.Fatalf("Procedure nested references = %#v; want middle and leaf pointers", copiedProcedure.Children)
	}

	// The same nested Dictionary is reachable through direct, Array, and
	// Procedure paths. Its child Dictionary is itself referenced by two keys.
	for _, key := range []Object{middleKey, leafAliasKey} {
		nestedLeaf, found, err := middle.Get(key)
		if err != nil || !found || nestedLeaf.Value != leaf {
			t.Fatalf("middle alias %v = %#v found=%v err=%v", key.Value, nestedLeaf, found, err)
		}
	}

	// Mutations through one route must be visible through all other aliases.
	if err := leaf.Put(Object{Kind: LiteralNameKind, Value: "added"}, Object{Kind: IntegerKind, Value: int64(2)}); err != nil {
		t.Fatal(err)
	}
	leafViaMiddle, found, err := middle.Get(middleKey)
	if err != nil || !found {
		t.Fatalf("Get leaf through middle: found=%v err=%v", found, err)
	}
	if got, found, err := leafViaMiddle.Value.(*Dictionary).Get(Object{Kind: LiteralNameKind, Value: "added"}); err != nil || !found || got.Value != int64(2) {
		t.Fatalf("nested mutation not visible through middle: %#v found=%v err=%v", got, found, err)
	}
	leafViaProcedure := copiedProcedure.Children[1].Value.(*Dictionary)
	if _, found, err := leafViaProcedure.Delete(Object{Kind: LiteralNameKind, Value: "added"}); err != nil || !found {
		t.Fatalf("Delete through Procedure alias: found=%v err=%v", found, err)
	}
	if _, found, err := leaf.Get(Object{Kind: LiteralNameKind, Value: "added"}); err != nil || found {
		t.Fatalf("leaf deletion did not propagate to shared Dictionary: found=%v err=%v", found, err)
	}

	// CopyFrom duplicates the outer entry collection, not the nested graph.
	if _, found, err := source.Get(destinationOnlyKey); err != nil || found {
		t.Fatalf("destination-only key leaked into source: found=%v err=%v", found, err)
	}
	if _, found, err := destination.Get(sourceOnlyKey); err != nil || !found {
		t.Fatalf("source-only key missing from destination: found=%v err=%v", found, err)
	}
	if _, found, err := source.Delete(sourceOnlyKey); err != nil || !found {
		t.Fatalf("Delete source-only key: found=%v err=%v", found, err)
	}
	if _, found, err := destination.Get(sourceOnlyKey); err != nil || !found {
		t.Fatalf("source membership mutation changed destination: found=%v err=%v", found, err)
	}
	if _, found, err := destination.Delete(destinationOnlyKey); err != nil || !found {
		t.Fatalf("Delete destination-only key: found=%v err=%v", found, err)
	}
	if _, found, err := source.Get(destinationOnlyKey); err != nil || found {
		t.Fatalf("destination membership mutation changed source: found=%v err=%v", found, err)
	}
}

func TestDictionaryCopyFromPreservesSelfAndMutualCycles(t *testing.T) {
	source, err := NewDictionary(4)
	if err != nil {
		t.Fatalf("NewDictionary source: %v", err)
	}
	peer, err := NewDictionary(3)
	if err != nil {
		t.Fatalf("NewDictionary peer: %v", err)
	}
	destination, err := NewDictionary(4)
	if err != nil {
		t.Fatalf("NewDictionary destination: %v", err)
	}

	selfKey := Object{Kind: LiteralNameKind, Value: "self"}
	peerKey := Object{Kind: LiteralNameKind, Value: "peer"}
	backKey := Object{Kind: LiteralNameKind, Value: "back"}
	destinationOnlyKey := Object{Kind: LiteralNameKind, Value: "destination-only"}
	peerMarkerKey := Object{Kind: LiteralNameKind, Value: "peer-marker"}

	// Build both a direct self-cycle and a mutual source <-> peer cycle.
	if err := source.Put(selfKey, Object{Kind: DictionaryKind, Value: source}); err != nil {
		t.Fatalf("source self-reference: %v", err)
	}
	if err := source.Put(peerKey, Object{Kind: DictionaryKind, Value: peer}); err != nil {
		t.Fatalf("source peer reference: %v", err)
	}
	if err := peer.Put(backKey, Object{Kind: DictionaryKind, Value: source}); err != nil {
		t.Fatalf("peer back-reference: %v", err)
	}
	if err := destination.Put(destinationOnlyKey, Object{Kind: BooleanKind, Value: true}); err != nil {
		t.Fatalf("destination-only entry: %v", err)
	}

	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom cyclic source: %v", err)
	}

	copiedSelf, found, err := destination.Get(selfKey)
	if err != nil || !found {
		t.Fatalf("Get copied self-reference: found=%v err=%v", found, err)
	}
	if copiedSelf.Kind != DictionaryKind || copiedSelf.Value != source || copiedSelf.Value == destination {
		t.Fatalf("copied self-reference target = %p; want original source %p, not destination %p", copiedSelf.Value, source, destination)
	}

	copiedPeer, found, err := destination.Get(peerKey)
	if err != nil || !found {
		t.Fatalf("Get copied peer-reference: found=%v err=%v", found, err)
	}
	if copiedPeer.Kind != DictionaryKind || copiedPeer.Value != peer {
		t.Fatalf("copied peer target = %p; want original peer %p", copiedPeer.Value, peer)
	}
	backReference, found, err := peer.Get(backKey)
	if err != nil || !found {
		t.Fatalf("Get peer back-reference: found=%v err=%v", found, err)
	}
	if backReference.Value != source {
		t.Fatalf("peer back-reference target = %p; want original source %p", backReference.Value, source)
	}

	// Mutating the peer through the copied edge remains visible through the
	// original source edge, proving that the cycle was preserved, not cloned.
	if err := peer.Put(peerMarkerKey, Object{Kind: IntegerKind, Value: int64(448)}); err != nil {
		t.Fatalf("mutate peer Dictionary: %v", err)
	}
	peerViaSource, found, err := source.Get(peerKey)
	if err != nil || !found {
		t.Fatalf("Get peer through source: found=%v err=%v", found, err)
	}
	if got, found, err := peerViaSource.Value.(*Dictionary).Get(peerMarkerKey); err != nil || !found || got.Value != int64(448) {
		t.Fatalf("peer mutation not visible through source edge: %#v found=%v err=%v", got, found, err)
	}

	// The destination's own entry collection remains independent even though
	// its copied values still point into the original cyclic graph.
	if err := destination.Put(Object{Kind: LiteralNameKind, Value: "destination-added"}, Object{Kind: BooleanKind, Value: false}); err != nil {
		t.Fatalf("add destination-only key: %v", err)
	}
	if _, found, err := source.Get(Object{Kind: LiteralNameKind, Value: "destination-added"}); err != nil || found {
		t.Fatalf("destination membership leaked into source: found=%v err=%v", found, err)
	}
	if _, found, err := destination.Delete(selfKey); err != nil || !found {
		t.Fatalf("Delete copied self entry from destination: found=%v err=%v", found, err)
	}
	if got, found, err := source.Get(selfKey); err != nil || !found || got.Value != source {
		t.Fatalf("destination deletion changed source self-cycle: %#v found=%v err=%v", got, found, err)
	}
}

func TestDictionaryCopyFromCyclicMutationAndFailureAtomicity(t *testing.T) {
	source, err := NewDictionary(3)
	if err != nil {
		t.Fatalf("NewDictionary source: %v", err)
	}
	peer, err := NewDictionary(2)
	if err != nil {
		t.Fatalf("NewDictionary peer: %v", err)
	}
	first, err := NewDictionary(4)
	if err != nil {
		t.Fatalf("NewDictionary first destination: %v", err)
	}
	second, err := NewDictionary(3)
	if err != nil {
		t.Fatalf("NewDictionary second destination: %v", err)
	}
	failing, err := NewDictionary(2)
	if err != nil {
		t.Fatalf("NewDictionary failing destination: %v", err)
	}

	selfKey := Object{Kind: LiteralNameKind, Value: "self"}
	peerKey := Object{Kind: LiteralNameKind, Value: "peer"}
	backKey := Object{Kind: LiteralNameKind, Value: "back"}
	localKey := Object{Kind: LiteralNameKind, Value: "local"}
	failureKey := Object{Kind: LiteralNameKind, Value: "failure-only"}
	replacementKey := Object{Kind: LiteralNameKind, Value: "replacement"}

	if err := source.Put(selfKey, Object{Kind: DictionaryKind, Value: source}); err != nil {
		t.Fatalf("source self-reference: %v", err)
	}
	if err := source.Put(peerKey, Object{Kind: DictionaryKind, Value: peer}); err != nil {
		t.Fatalf("source peer-reference: %v", err)
	}
	if err := peer.Put(backKey, Object{Kind: DictionaryKind, Value: source}); err != nil {
		t.Fatalf("peer back-reference: %v", err)
	}
	if err := first.Put(localKey, Object{Kind: BooleanKind, Value: true}); err != nil {
		t.Fatalf("first destination local entry: %v", err)
	}
	if err := second.Put(localKey, Object{Kind: BooleanKind, Value: false}); err != nil {
		t.Fatalf("second destination local entry: %v", err)
	}
	if err := first.CopyFrom(source); err != nil {
		t.Fatalf("first CopyFrom: %v", err)
	}
	if err := second.CopyFrom(source); err != nil {
		t.Fatalf("second CopyFrom: %v", err)
	}

	// Each destination owns its top-level entries but keeps shallow references
	// into the same original cyclic graph.
	for label, destination := range map[string]*Dictionary{"first": first, "second": second} {
		self, found, err := destination.Get(selfKey)
		if err != nil || !found || self.Value != source {
			t.Errorf("%s self edge = %#v found=%v err=%v; want source pointer", label, self, found, err)
		}
		peerValue, found, err := destination.Get(peerKey)
		if err != nil || !found || peerValue.Value != peer {
			t.Errorf("%s peer edge = %#v found=%v err=%v; want peer pointer", label, peerValue, found, err)
		}
	}
	if err := first.Put(replacementKey, Object{Kind: IntegerKind, Value: int64(449)}); err != nil {
		t.Fatalf("add first-only key: %v", err)
	}
	if _, found, err := second.Get(replacementKey); err != nil || found {
		t.Fatalf("first destination membership leaked into second: found=%v err=%v", found, err)
	}

	// Replacing then deleting a cyclic edge changes only the selected entry.
	if err := first.Put(selfKey, Object{Kind: DictionaryKind, Value: peer}); err != nil {
		t.Fatalf("replace self edge with peer edge: %v", err)
	}
	replaced, found, err := first.Get(selfKey)
	if err != nil || !found || replaced.Value != peer {
		t.Fatalf("replaced edge = %#v found=%v err=%v; want peer", replaced, found, err)
	}
	deleted, found, err := first.Delete(selfKey)
	if err != nil || !found || deleted.Value != peer {
		t.Fatalf("delete replaced edge = %#v found=%v err=%v", deleted, found, err)
	}
	sourceSelf, found, err := source.Get(selfKey)
	if err != nil || !found || sourceSelf.Value != source {
		t.Fatalf("source self-cycle changed by destination replace/delete: %#v found=%v err=%v", sourceSelf, found, err)
	}
	peerBack, found, err := peer.Get(backKey)
	if err != nil || !found || peerBack.Value != source {
		t.Fatalf("peer back-edge changed by destination replace/delete: %#v found=%v err=%v", peerBack, found, err)
	}

	// Repeating CopyFrom restores source entries without duplicating keys and
	// keeps all cyclic payload references pointed at the original graph.
	if err := first.CopyFrom(source); err != nil {
		t.Fatalf("repeat CopyFrom: %v", err)
	}
	if first.Len() != 4 {
		t.Fatalf("first destination length after repeat CopyFrom = %d, want 4", first.Len())
	}
	selfAgain, found, err := first.Get(selfKey)
	if err != nil || !found || selfAgain.Value != source {
		t.Fatalf("self edge after repeat CopyFrom = %#v found=%v err=%v", selfAgain, found, err)
	}
	if _, found, err := source.Get(replacementKey); err != nil || found {
		t.Fatalf("first-only replacement key leaked into source: found=%v err=%v", found, err)
	}

	// A capacity failure must leave every existing destination entry intact.
	if err := failing.Put(failureKey, Object{Kind: BooleanKind, Value: true}); err != nil {
		t.Fatalf("seed failing destination: %v", err)
	}
	before := failing.Entries()
	if err := failing.CopyFrom(source); err == nil {
		t.Fatal("CopyFrom with insufficient capacity succeeded; want error")
	}
	after := failing.Entries()
	if len(after) != len(before) {
		t.Fatalf("failed CopyFrom changed destination length: got %d, want %d", len(after), len(before))
	}
	for i := range before {
		if after[i].Key.Kind != before[i].Key.Kind || after[i].Key.Value != before[i].Key.Value || after[i].Value.Kind != before[i].Value.Kind || after[i].Value.Value != before[i].Value.Value {
			t.Fatalf("failed CopyFrom changed destination entry %d: before=%#v after=%#v", i, before[i], after[i])
		}
	}
	if _, found, err := failing.Get(failureKey); err != nil || !found {
		t.Fatalf("failed CopyFrom removed original destination entry: found=%v err=%v", found, err)
	}
	if _, found, err := failing.Get(selfKey); err != nil || found {
		t.Fatalf("failed CopyFrom partially installed cyclic source entry: found=%v err=%v", found, err)
	}
}

func TestDictionaryCopyFromMixedCompositeCyclesAndAccess(t *testing.T) {
	source, err := NewDictionary(3)
	if err != nil {
		t.Fatalf("NewDictionary source: %v", err)
	}
	peer, err := NewDictionary(2)
	if err != nil {
		t.Fatalf("NewDictionary peer: %v", err)
	}
	destination, err := NewDictionary(4)
	if err != nil {
		t.Fatalf("NewDictionary destination: %v", err)
	}

	directKey := Object{Kind: LiteralNameKind, Value: "direct"}
	arrayKey := Object{Kind: LiteralNameKind, Value: "array"}
	procedureKey := Object{Kind: LiteralNameKind, Value: "procedure"}
	backKey := Object{Kind: LiteralNameKind, Value: "back"}
	markerKey := Object{Kind: LiteralNameKind, Value: "marker"}
	localKey := Object{Kind: LiteralNameKind, Value: "local"}

	if err := source.Put(directKey, Object{Kind: DictionaryKind, Value: peer}); err != nil {
		t.Fatalf("source direct peer edge: %v", err)
	}
	array := ArrayFrom([]Object{
		{Kind: DictionaryKind, Value: source},
		{Kind: DictionaryKind, Value: peer},
		{Kind: DictionaryKind, Value: peer},
	})
	if err := source.Put(arrayKey, Object{Kind: ArrayKind, Value: array}); err != nil {
		t.Fatalf("source Array wrapper: %v", err)
	}
	procedure := Object{Kind: ProcedureKind, Children: []Object{
		{Kind: DictionaryKind, Value: peer},
		{Kind: DictionaryKind, Value: source},
		{Kind: DictionaryKind, Value: peer},
	}}
	if err := source.Put(procedureKey, procedure); err != nil {
		t.Fatalf("source Procedure wrapper: %v", err)
	}
	if err := peer.Put(backKey, Object{Kind: DictionaryKind, Value: source}); err != nil {
		t.Fatalf("peer back-edge: %v", err)
	}
	if err := destination.Put(localKey, Object{Kind: BooleanKind, Value: true}); err != nil {
		t.Fatalf("destination local entry: %v", err)
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom mixed cyclic graph: %v", err)
	}

	copiedDirect, found, err := destination.Get(directKey)
	if err != nil || !found || copiedDirect.Value != peer {
		t.Fatalf("direct peer reference = %#v found=%v err=%v", copiedDirect, found, err)
	}
	copiedArray, found, err := destination.Get(arrayKey)
	if err != nil || !found {
		t.Fatalf("Get copied Array: found=%v err=%v", found, err)
	}
	for i, want := range []*Dictionary{source, peer, peer} {
		got, err := copiedArray.Value.(*Array).Get(i)
		if err != nil || got.Kind != DictionaryKind || got.Value != want {
			t.Fatalf("Array element %d = %#v err=%v; want pointer %p", i, got, err, want)
		}
	}
	copiedProcedure, found, err := destination.Get(procedureKey)
	if err != nil || !found || len(copiedProcedure.Children) != 3 {
		t.Fatalf("Get copied Procedure: %#v found=%v err=%v", copiedProcedure, found, err)
	}
	for i, want := range []*Dictionary{peer, source, peer} {
		got := copiedProcedure.Children[i]
		if got.Kind != DictionaryKind || got.Value != want {
			t.Fatalf("Procedure child %d = %#v; want pointer %p", i, got, want)
		}
	}

	// The same peer is reachable by direct, Array, and Procedure edges.
	if err := peer.Put(markerKey, Object{Kind: IntegerKind, Value: int64(450)}); err != nil {
		t.Fatalf("mutate peer: %v", err)
	}
	arrayPeer, err := copiedArray.Value.(*Array).Get(1)
	if err != nil || arrayPeer.Kind != DictionaryKind {
		t.Fatalf("array peer route = %#v, err=%v; want dictionary", arrayPeer, err)
	}
	arrayPeerDictionary, ok := arrayPeer.Value.(*Dictionary)
	if !ok {
		t.Fatalf("array peer value = %T, want *Dictionary", arrayPeer.Value)
	}
	peerRoutes := map[string]*Dictionary{
		"direct":    copiedDirect.Value.(*Dictionary),
		"array":     arrayPeerDictionary,
		"procedure": copiedProcedure.Children[0].Value.(*Dictionary),
	}
	for label, reference := range peerRoutes {
		got, found, err := reference.Get(markerKey)
		if err != nil || !found || got.Value != int64(450) {
			t.Errorf("%s route did not observe shared peer mutation: %#v found=%v err=%v", label, got, found, err)
		}
	}
	back, found, err := peer.Get(backKey)
	if err != nil || !found || back.Value != source {
		t.Fatalf("peer back-edge changed: %#v found=%v err=%v", back, found, err)
	}

	restrictedSource, err := NewDictionary(1)
	if err != nil {
		t.Fatalf("NewDictionary restricted source: %v", err)
	}
	if err := restrictedSource.Put(directKey, Object{Kind: IntegerKind, Value: int64(1)}); err != nil {
		t.Fatalf("seed restricted source: %v", err)
	}
	if err := restrictedSource.SetAccess(ExecuteOnly); err != nil {
		t.Fatalf("restrict source access: %v", err)
	}
	before := destination.Entries()
	if err := destination.CopyFrom(restrictedSource); err == nil {
		t.Fatal("CopyFrom ExecuteOnly source succeeded; want access error")
	}
	after := destination.Entries()
	if len(after) != len(before) {
		t.Fatalf("rejected source CopyFrom changed destination length: got %d want %d", len(after), len(before))
	}
	for i := range before {
		if after[i].Key.Kind != before[i].Key.Kind || after[i].Key.Value != before[i].Key.Value ||
			after[i].Value.Kind != before[i].Value.Kind || after[i].Value.Value != before[i].Value.Value {
			t.Fatalf("rejected source CopyFrom changed destination entry %d", i)
		}
	}

	readOnlyDestination, err := NewDictionary(1)
	if err != nil {
		t.Fatalf("NewDictionary read-only destination: %v", err)
	}
	if err := readOnlyDestination.Put(localKey, Object{Kind: BooleanKind, Value: true}); err != nil {
		t.Fatalf("seed read-only destination: %v", err)
	}
	if err := readOnlyDestination.SetAccess(ReadOnly); err != nil {
		t.Fatalf("restrict destination access: %v", err)
	}
	if err := readOnlyDestination.CopyFrom(source); err == nil {
		t.Fatal("CopyFrom into ReadOnly destination succeeded; want access error")
	}
	if readOnlyDestination.Len() != 1 || readOnlyDestination.Access() != ReadOnly {
		t.Fatalf("rejected destination CopyFrom changed state: len=%d access=%v", readOnlyDestination.Len(), readOnlyDestination.Access())
	}
	if err := restrictedSource.CopyFrom(restrictedSource); err == nil {
		t.Fatal("self CopyFrom on ExecuteOnly dictionary succeeded; want access error")
	}
}

func TestArrayAccessRestrictionsPreserveNestedDictionaryBoundaries(t *testing.T) {
	nested, err := NewDictionary(2)
	if err != nil {
		t.Fatalf("NewDictionary nested: %v", err)
	}
	key := Object{Kind: LiteralNameKind, Value: "value"}
	if err := nested.Put(key, Object{Kind: IntegerKind, Value: int64(451)}); err != nil {
		t.Fatalf("seed nested Dictionary: %v", err)
	}

	array := ArrayFrom([]Object{{Kind: DictionaryKind, Value: nested}})
	if err := array.SetAccess(ReadOnly); err != nil {
		t.Fatalf("restrict Array to ReadOnly: %v", err)
	}
	readValue, err := array.Get(0)
	if err != nil || readValue.Kind != DictionaryKind || readValue.Value != nested {
		t.Fatalf("ReadOnly Array.Get = %#v err=%v", readValue, err)
	}
	if err := array.Put(0, Object{Kind: NullKind}); err == nil {
		t.Fatal("ReadOnly Array.Put succeeded; want access error")
	}
	if nested.Access() != ReadWrite {
		t.Fatalf("restricting Array changed nested Dictionary access to %v", nested.Access())
	}
	if got, found, err := nested.Get(key); err != nil || !found || got.Value != int64(451) {
		t.Fatalf("nested Dictionary became unreadable through independent access: %#v found=%v err=%v", got, found, err)
	}

	// A slice inherits the current access mode but has its own permission
	// state while sharing the original Array's backing storage.
	slice, err := array.Slice(0, 1)
	if err != nil {
		t.Fatalf("Slice ReadOnly Array: %v", err)
	}
	if slice.Access() != ReadOnly {
		t.Fatalf("slice access = %v; want ReadOnly", slice.Access())
	}
	if err := slice.SetAccess(NoAccess); err != nil {
		t.Fatalf("restrict slice to NoAccess: %v", err)
	}
	if array.Access() != ReadOnly {
		t.Fatalf("restricting slice changed source Array access to %v", array.Access())
	}
	replacement := Object{Kind: DictionaryKind, Value: nested}
	if err := array.SetAccess(ReadWrite); err == nil {
		t.Fatal("Array access was increased from ReadOnly; want monotonic restriction error")
	}
	// The original Array remains ReadOnly, so use a fresh writable view to
	// demonstrate that the slice shares storage without weakening its own ACL.
	writable := ArrayFrom([]Object{{Kind: DictionaryKind, Value: nested}})
	writableSlice, err := writable.Slice(0, 1)
	if err != nil {
		t.Fatalf("Slice writable Array: %v", err)
	}
	if err := writableSlice.SetAccess(ReadOnly); err != nil {
		t.Fatalf("restrict writable slice: %v", err)
	}
	if err := writable.Put(0, replacement); err != nil {
		t.Fatalf("mutate source Array backing storage: %v", err)
	}
	sharedValue, err := writableSlice.Get(0)
	if err != nil || sharedValue.Kind != DictionaryKind || sharedValue.Value != nested {
		t.Fatalf("shared backing mutation not visible through slice: %#v err=%v", sharedValue, err)
	}
	if err := writableSlice.Put(0, Object{Kind: NullKind}); err == nil {
		t.Fatal("ReadOnly slice accepted Put; want access error")
	}
	if writable.Access() != ReadWrite || writableSlice.Access() != ReadOnly {
		t.Fatalf("slice/source access states coupled unexpectedly: source=%v slice=%v", writable.Access(), writableSlice.Access())
	}

	executable := ArrayFrom([]Object{{Kind: DictionaryKind, Value: nested}})
	if err := executable.SetAccess(ExecuteOnly); err != nil {
		t.Fatalf("restrict Array to ExecuteOnly: %v", err)
	}
	if _, err := executable.Get(0); err == nil {
		t.Fatal("ExecuteOnly Array.Get succeeded; want read error")
	}
	values, err := executable.ExecutableValues()
	if err != nil || len(values) != 1 || values[0].Value != nested {
		t.Fatalf("ExecuteOnly Array.ExecutableValues = %#v err=%v", values, err)
	}
	if nested.Access() != ReadWrite {
		t.Fatalf("ExecuteOnly Array changed nested Dictionary access to %v", nested.Access())
	}
	if err := executable.SetAccess(NoAccess); err != nil {
		t.Fatalf("restrict ExecuteOnly Array to NoAccess: %v", err)
	}
	if _, err := executable.ExecutableValues(); err == nil {
		t.Fatal("NoAccess Array.ExecutableValues succeeded; want access error")
	}
	if _, err := executable.Values(); err == nil {
		t.Fatal("NoAccess Array.Values succeeded; want read error")
	}
	if nested.Access() != ReadWrite {
		t.Fatalf("NoAccess Array changed nested Dictionary access to %v", nested.Access())
	}
}

func TestProcedureNestedObjectsEnforceIndependentAccess(t *testing.T) {
	nested, err := NewDictionary(1)
	if err != nil {
		t.Fatalf("NewDictionary nested: %v", err)
	}
	key := Object{Kind: LiteralNameKind, Value: "payload"}
	if err := nested.Put(key, Object{Kind: IntegerKind, Value: int64(452)}); err != nil {
		t.Fatalf("seed nested Dictionary: %v", err)
	}
	array := ArrayFrom([]Object{{Kind: DictionaryKind, Value: nested}})
	procedure := Object{Kind: ProcedureKind, Children: []Object{
		{Kind: ArrayKind, Value: array},
		{Kind: DictionaryKind, Value: nested},
	}}

	source, err := NewDictionary(1)
	if err != nil {
		t.Fatalf("NewDictionary source: %v", err)
	}
	destination, err := NewDictionary(1)
	if err != nil {
		t.Fatalf("NewDictionary destination: %v", err)
	}
	procedureKey := Object{Kind: LiteralNameKind, Value: "procedure"}
	if err := source.Put(procedureKey, procedure); err != nil {
		t.Fatalf("store Procedure: %v", err)
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom Procedure wrapper: %v", err)
	}

	copied, found, err := destination.Get(procedureKey)
	if err != nil || !found || copied.Kind != ProcedureKind || len(copied.Children) != 2 {
		t.Fatalf("Get copied Procedure: %#v found=%v err=%v", copied, found, err)
	}
	copiedArray, ok := copied.Children[0].Value.(*Array)
	if copied.Children[0].Kind != ArrayKind || !ok || copiedArray != array {
		t.Fatalf("Procedure Array reference = %#v; want original Array %p", copied.Children[0], array)
	}
	copiedDictionary, ok := copied.Children[1].Value.(*Dictionary)
	if copied.Children[1].Kind != DictionaryKind || !ok || copiedDictionary != nested {
		t.Fatalf("Procedure Dictionary reference = %#v; want original Dictionary %p", copied.Children[1], nested)
	}

	// Procedure.Children exposes structural Object values, but the referenced
	// mutable objects must still enforce their own independent permissions.
	if err := array.SetAccess(ExecuteOnly); err != nil {
		t.Fatalf("restrict nested Array: %v", err)
	}
	if _, err := copiedArray.Get(0); err == nil {
		t.Fatal("Procedure path bypassed ExecuteOnly Array read restriction")
	}
	values, err := copiedArray.ExecutableValues()
	if err != nil || len(values) != 1 || values[0].Kind != DictionaryKind || values[0].Value != nested {
		t.Fatalf("Procedure Array executable snapshot = %#v err=%v", values, err)
	}

	if err := nested.SetAccess(NoAccess); err != nil {
		t.Fatalf("restrict nested Dictionary: %v", err)
	}
	if _, _, err := copiedDictionary.Get(key); err == nil {
		t.Fatal("Procedure path bypassed NoAccess Dictionary restriction")
	}
	if _, _, err := values[0].Value.(*Dictionary).Get(key); err == nil {
		t.Fatal("Array executable snapshot bypassed nested NoAccess Dictionary restriction")
	}

	if err := array.SetAccess(NoAccess); err != nil {
		t.Fatalf("further restrict nested Array: %v", err)
	}
	if _, err := copiedArray.ExecutableValues(); err == nil {
		t.Fatal("Procedure path bypassed NoAccess Array execution restriction")
	}
	if copied.Kind != ProcedureKind || copied.Children[0].Value != array || copied.Children[1].Value != nested {
		t.Fatal("nested permission changes unexpectedly rewrote Procedure structural references")
	}
}

func TestDictionaryCopyFromPreservesStringAliasesAcrossCompositePaths(t *testing.T) {
	root := NewString([]byte("abcdef"))
	view, err := root.Slice(1, 4)
	if err != nil {
		t.Fatalf("String.Slice view: %v", err)
	}
	sibling, err := root.Slice(2, 5)
	if err != nil {
		t.Fatalf("String.Slice sibling: %v", err)
	}
	array := ArrayFrom([]Object{
		{Kind: StringKind, Value: root},
		{Kind: StringKind, Value: view},
	})
	procedure := Object{Kind: ProcedureKind, Children: []Object{
		{Kind: StringKind, Value: view},
		{Kind: ArrayKind, Value: array},
	}}
	source, err := NewDictionary(3)
	if err != nil {
		t.Fatalf("NewDictionary source: %v", err)
	}
	destination, err := NewDictionary(3)
	if err != nil {
		t.Fatalf("NewDictionary destination: %v", err)
	}
	rootKey := Object{Kind: LiteralNameKind, Value: "root"}
	arrayKey := Object{Kind: LiteralNameKind, Value: "array"}
	procedureKey := Object{Kind: LiteralNameKind, Value: "procedure"}
	for _, entry := range []struct {
		key   Object
		value Object
	}{
		{rootKey, Object{Kind: StringKind, Value: root}},
		{arrayKey, Object{Kind: ArrayKind, Value: array}},
		{procedureKey, procedure},
	} {
		if err := source.Put(entry.key, entry.value); err != nil {
			t.Fatalf("source.Put(%v): %v", entry.key.Value, err)
		}
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("Dictionary.CopyFrom: %v", err)
	}

	copiedRoot, found, err := destination.Get(rootKey)
	if err != nil || !found || copiedRoot.Value != root {
		t.Fatalf("copied direct String = %#v found=%v err=%v; want %p", copiedRoot, found, err, root)
	}
	copiedArrayObject, found, err := destination.Get(arrayKey)
	if err != nil || !found || copiedArrayObject.Kind != ArrayKind {
		t.Fatalf("copied Array = %#v found=%v err=%v", copiedArrayObject, found, err)
	}
	copiedArray := copiedArrayObject.Value.(*Array)
	arrayRoot, err := copiedArray.Get(0)
	if err != nil || arrayRoot.Value != root {
		t.Fatalf("Array root String = %#v err=%v; want %p", arrayRoot, err, root)
	}
	arrayView, err := copiedArray.Get(1)
	if err != nil || arrayView.Value != view {
		t.Fatalf("Array view String = %#v err=%v; want %p", arrayView, err, view)
	}
	copiedProcedure, found, err := destination.Get(procedureKey)
	if err != nil || !found || copiedProcedure.Kind != ProcedureKind || len(copiedProcedure.Children) != 2 {
		t.Fatalf("copied Procedure = %#v found=%v err=%v", copiedProcedure, found, err)
	}
	if copiedProcedure.Children[0].Value != view || copiedProcedure.Children[1].Value != array {
		t.Fatal("Procedure did not retain shared String/Array references")
	}

	snapshot, err := view.ExecutableBytes()
	if err != nil || string(snapshot) != "bcd" {
		t.Fatalf("initial view snapshot = %q err=%v", snapshot, err)
	}
	if err := root.Put(2, 'X'); err != nil {
		t.Fatalf("mutate root String: %v", err)
	}
	if string(snapshot) != "bcd" {
		t.Fatalf("detached snapshot changed after source mutation: %q", snapshot)
	}
	if got, err := view.Bytes(); err != nil || string(got) != "bXd" {
		t.Fatalf("view did not observe root mutation: %q err=%v", got, err)
	}
	if got, err := sibling.Bytes(); err != nil || string(got) != "Xde" {
		t.Fatalf("sibling did not observe root mutation: %q err=%v", got, err)
	}

	if err := view.SetAccess(ExecuteOnly); err != nil {
		t.Fatalf("restrict String view: %v", err)
	}
	aliases := []*String{
		arrayView.Value.(*String),
		copiedProcedure.Children[0].Value.(*String),
	}
	for i, alias := range aliases {
		if alias != view {
			t.Fatalf("alias %d = %p, want shared view %p", i, alias, view)
		}
		if _, err := alias.Bytes(); err == nil {
			t.Errorf("alias %d bypassed ExecuteOnly String read restriction", i)
		}
		if got, err := alias.ExecutableBytes(); err != nil || string(got) != "bXd" {
			t.Errorf("alias %d ExecutableBytes = %q err=%v", i, got, err)
		}
	}
	if root.Access() != ReadWrite || sibling.Access() != ReadWrite {
		t.Fatalf("restricting view changed source/sibling access: %v/%v", root.Access(), sibling.Access())
	}
	if err := root.Put(1, 'Y'); err != nil {
		t.Fatalf("mutate root after view restriction: %v", err)
	}
	if got, err := view.ExecutableBytes(); err != nil || string(got) != "YXd" {
		t.Fatalf("restricted view did not observe shared mutation: %q err=%v", got, err)
	}

	if err := view.SetAccess(NoAccess); err != nil {
		t.Fatalf("further restrict String view: %v", err)
	}
	if _, err := arrayView.Value.(*String).ExecutableBytes(); err == nil {
		t.Fatal("Array alias bypassed NoAccess String execution restriction")
	}
	if _, err := copiedProcedure.Children[0].Value.(*String).ExecutableBytes(); err == nil {
		t.Fatal("Procedure alias bypassed NoAccess String execution restriction")
	}
	if got, err := root.Text(); err != nil || got != "aYXdef" {
		t.Fatalf("root String access/storage changed unexpectedly: %q err=%v", got, err)
	}
}

func TestDictionaryStringReplacementAndDeletionPreserveExternalViews(t *testing.T) {
	root := NewString([]byte("abcdef"))
	view, err := root.Slice(1, 4)
	if err != nil {
		t.Fatalf("String.Slice: %v", err)
	}
	dictionary, err := NewDictionary(2)
	if err != nil {
		t.Fatalf("NewDictionary: %v", err)
	}
	rootKey := Object{Kind: LiteralNameKind, Value: "root"}
	viewKey := Object{Kind: LiteralNameKind, Value: "view"}
	if err := dictionary.Put(rootKey, Object{Kind: StringKind, Value: root}); err != nil {
		t.Fatalf("Put root String: %v", err)
	}
	if err := dictionary.Put(viewKey, Object{Kind: StringKind, Value: view}); err != nil {
		t.Fatalf("Put String view: %v", err)
	}

	externalEntries := dictionary.Entries()
	externalView, ok := externalEntries[1].Value.Value.(*String)
	if !ok || externalView != view {
		t.Fatalf("external view pointer = %p (%T), want %p", externalView, externalEntries[1].Value.Value, view)
	}
	replacement := NewString([]byte("replacement"))
	if err := dictionary.Put(viewKey, Object{Kind: StringKind, Value: replacement}); err != nil {
		t.Fatalf("replace String view entry: %v", err)
	}
	current, found, err := dictionary.Get(viewKey)
	if err != nil || !found || current.Value != replacement {
		t.Fatalf("replacement entry = %#v found=%v err=%v", current, found, err)
	}
	if got, err := externalView.Bytes(); err != nil || string(got) != "bcd" {
		t.Fatalf("replaced external view became unusable: %q err=%v", got, err)
	}

	if err := root.Put(2, 'X'); err != nil {
		t.Fatalf("mutate root after replacement: %v", err)
	}
	if got, err := externalView.Bytes(); err != nil || string(got) != "bXd" {
		t.Fatalf("external view lost shared storage after replacement: %q err=%v", got, err)
	}
	deleted, found, err := dictionary.Delete(rootKey)
	if err != nil || !found || deleted.Kind != StringKind || deleted.Value != root {
		t.Fatalf("Delete root String = %#v found=%v err=%v; want original pointer %p", deleted, found, err, root)
	}
	if dictionary.Len() != 1 {
		t.Fatalf("Dictionary.Len after deleting root = %d, want 1", dictionary.Len())
	}
	deletedRoot, ok := deleted.Value.(*String)
	if !ok || deletedRoot != root {
		t.Fatalf("deleted String pointer = %p (%T), want %p", deletedRoot, deleted.Value, root)
	}
	if err := deletedRoot.Put(1, 'Y'); err != nil {
		t.Fatalf("mutate deleted external String: %v", err)
	}
	if got, err := externalView.Bytes(); err != nil || string(got) != "YXd" {
		t.Fatalf("external view did not observe deleted String mutation: %q err=%v", got, err)
	}

	if err := externalView.SetAccess(NoAccess); err != nil {
		t.Fatalf("restrict detached external view: %v", err)
	}
	if _, err := externalView.Bytes(); err == nil {
		t.Fatal("NoAccess external view allowed ordinary byte access")
	}
	if got, err := deletedRoot.Text(); err != nil || got != "aYXdef" {
		t.Fatalf("restricting external view changed deleted root access/storage: %q err=%v", got, err)
	}
	if deletedRoot.Access() != ReadWrite || externalView.Access() != NoAccess {
		t.Fatalf("root/view access states coupled: root=%v view=%v", deletedRoot.Access(), externalView.Access())
	}
	if got, found, err := dictionary.Get(viewKey); err != nil || !found || got.Value != replacement {
		t.Fatalf("view replacement changed after external view restriction: %#v found=%v err=%v", got, found, err)
	}
}

func TestStringRoundTripsArbitraryByteSequences(t *testing.T) {
	input := []byte{0x00, 0x09, 0x7f, 0x80, 0xff, 0xc3, 0x28}
	value := NewString(input)
	textValue := StringFromText(string(input))

	// Construction must preserve every byte, including NUL and invalid UTF-8.
	for label, current := range map[string]*String{
		"NewString":      value,
		"StringFromText": textValue,
	} {
		got, err := current.Bytes()
		if err != nil {
			t.Fatalf("%s.Bytes: %v", label, err)
		}
		if !bytes.Equal(got, input) {
			t.Errorf("%s bytes = %v, want %v", label, got, input)
		}
		gotText, err := current.Text()
		if err != nil {
			t.Fatalf("%s.Text: %v", label, err)
		}
		if !bytes.Equal([]byte(gotText), input) {
			t.Errorf("%s.Text round-trip bytes = %v, want %v", label, []byte(gotText), input)
		}
	}

	view, err := value.Slice(2, 6)
	if err != nil {
		t.Fatalf("Slice byte range [2,6): %v", err)
	}
	viewSnapshot, err := view.Bytes()
	if err != nil {
		t.Fatalf("view.Bytes: %v", err)
	}
	if !bytes.Equal(viewSnapshot, input[2:6]) {
		t.Fatalf("slice bytes = %v, want %v", viewSnapshot, input[2:6])
	}

	if err := view.Put(1, 0xfe); err != nil {
		t.Fatalf("mutate byte view: %v", err)
	}
	want := []byte{0x00, 0x09, 0x7f, 0xfe, 0xff, 0xc3, 0x28}
	got, err := value.Bytes()
	if err != nil {
		t.Fatalf("value.Bytes after slice mutation: %v", err)
	}
	if !bytes.Equal(got, want) {
		t.Fatalf("parent bytes after slice mutation = %v, want %v", got, want)
	}
	if !bytes.Equal(viewSnapshot, input[2:6]) {
		t.Fatalf("detached view snapshot changed after mutation: %v", viewSnapshot)
	}
}

func TestStringEmptySliceBoundariesAndNestedViews(t *testing.T) {
	value := NewString([]byte("abcd"))
	validRanges := []struct {
		name       string
		start, end int
	}{
		{name: "beginning", start: 0, end: 0},
		{name: "interior", start: 2, end: 2},
		{name: "end", start: 4, end: 4},
	}
	for _, tc := range validRanges {
		t.Run(tc.name, func(t *testing.T) {
			view, err := value.Slice(tc.start, tc.end)
			if err != nil {
				t.Fatalf("Slice(%d,%d): %v", tc.start, tc.end, err)
			}
			if view == nil || view.Len() != 0 {
				t.Fatalf("empty view = %#v, Len = %d", view, view.Len())
			}
			if _, err := view.Get(0); err == nil {
				t.Fatal("Get on empty view succeeded")
			}
			if err := view.Put(0, 'x'); err == nil {
				t.Fatal("Put on empty view succeeded")
			}
			nested, err := view.Slice(0, 0)
			if err != nil {
				t.Fatalf("nested empty Slice: %v", err)
			}
			if nested == nil || nested.Len() != 0 {
				t.Fatalf("nested empty view = %#v", nested)
			}
			if _, err := nested.Slice(0, 1); err == nil {
				t.Fatal("nested view expanded beyond its visible range")
			}
		})
	}

	emptySource := NewString(nil)
	emptyView, err := emptySource.Slice(0, 0)
	if err != nil {
		t.Fatalf("empty source Slice(0,0): %v", err)
	}
	if emptyView == nil || emptyView.Len() != 0 {
		t.Fatalf("empty source view = %#v", emptyView)
	}

	readOnly := NewString([]byte("xy"))
	if err := readOnly.SetAccess(ReadOnly); err != nil {
		t.Fatal(err)
	}
	restricted, err := readOnly.Slice(1, 1)
	if err != nil {
		t.Fatalf("ReadOnly empty Slice: %v", err)
	}
	if restricted.Access() != ReadOnly {
		t.Fatalf("empty view access = %v, want ReadOnly", restricted.Access())
	}
	if err := restricted.SetAccess(NoAccess); err != nil {
		t.Fatalf("restrict empty view: %v", err)
	}
	if _, err := restricted.Slice(0, 0); err == nil {
		t.Fatal("nested Slice from NoAccess empty view succeeded")
	}
	if readOnly.Access() != ReadOnly {
		t.Fatalf("restricting empty view changed source access to %v", readOnly.Access())
	}

	for _, bounds := range [][2]int{{-1, -1}, {-1, 0}, {2, 1}, {0, 5}, {5, 5}} {
		if _, err := value.Slice(bounds[0], bounds[1]); err == nil {
			t.Errorf("Slice(%d,%d) unexpectedly succeeded", bounds[0], bounds[1])
		}
	}
	got, err := value.Text()
	if err != nil {
		t.Fatal(err)
	}
	if got != "abcd" {
		t.Fatalf("invalid/empty slicing changed source = %q, want %q", got, "abcd")
	}
}

func TestArraySnapshotsPreserveStringPayloadIdentity(t *testing.T) {
	stringValue := NewString([]byte("shared"))
	input := []Object{{Kind: StringKind, Value: stringValue}}
	array := ArrayFrom(input)
	input[0] = Object{Kind: IntegerKind, Value: int64(99)}

	arrayValue, err := array.Get(0)
	if err != nil {
		t.Fatalf("Array.Get: %v", err)
	}
	if arrayValue.Value != stringValue {
		t.Fatalf("ArrayFrom String payload = %p, want original %p", arrayValue.Value, stringValue)
	}

	values, err := array.Values()
	if err != nil {
		t.Fatalf("Array.Values: %v", err)
	}
	if values[0].Value != stringValue {
		t.Fatalf("Values String payload = %p, want original %p", values[0].Value, stringValue)
	}
	values[0] = Object{Kind: IntegerKind, Value: int64(7)}
	if got, err := array.Get(0); err != nil || got.Value != stringValue {
		t.Fatalf("replacing Values slot changed Array slot: %#v err=%v", got, err)
	}
	if got, ok := values[0].Value.(int64); !ok || got != 7 {
		t.Fatalf("detached Values slot = %#v, want integer 7", values[0])
	}

	if err := stringValue.Put(0, 'S'); err != nil {
		t.Fatalf("mutate String through original pointer: %v", err)
	}
	arrayString := arrayValue.Value.(*String)
	if got, err := arrayString.Text(); err != nil || got != "Shared" {
		t.Fatalf("Array String payload after shared mutation = %q err=%v", got, err)
	}

	if err := array.SetAccess(ExecuteOnly); err != nil {
		t.Fatalf("set Array ExecuteOnly: %v", err)
	}
	executable, err := array.ExecutableValues()
	if err != nil {
		t.Fatalf("Array.ExecutableValues: %v", err)
	}
	if executable[0].Value != stringValue {
		t.Fatalf("ExecutableValues String payload = %p, want original %p", executable[0].Value, stringValue)
	}
	executable[0] = Object{Kind: IntegerKind, Value: int64(8)}
	if got, err := array.ExecutableValues(); err != nil || got[0].Value != stringValue {
		t.Fatalf("replacing executable snapshot slot changed Array: %#v err=%v", got, err)
	}
	if got, ok := executable[0].Value.(int64); !ok || got != 8 {
		t.Fatalf("detached executable slot = %#v, want integer 8", executable[0])
	}

	if err := stringValue.SetAccess(NoAccess); err != nil {
		t.Fatalf("restrict shared String: %v", err)
	}
	if _, err := arrayString.Bytes(); err == nil {
		t.Fatal("Array's String reference bypassed shared NoAccess restriction")
	}
}

func TestArraySnapshotsPreserveStructuralChildrenSharing(t *testing.T) {
	array := ArrayFrom([]Object{
		{
			Kind: ArrayKind,
			Children: []Object{
				{Kind: IntegerKind, Value: int64(1)},
				{Kind: IntegerKind, Value: int64(2)},
			},
		},
	})
	values, err := array.Values()
	if err != nil {
		t.Fatalf("Array.Values: %v", err)
	}
	if len(values) != 1 || len(values[0].Children) != 2 {
		t.Fatalf("Values snapshot = %#v", values)
	}

	// The outer Object slot is detached, but its structural Children remain
	// shallow-shared with the Array's stored Object.
	values[0] = Object{Kind: IntegerKind, Value: int64(99)}
	stored, err := array.Get(0)
	if err != nil || stored.Kind != ArrayKind || len(stored.Children) != 2 {
		t.Fatalf("replacing snapshot slot changed Array: %#v err=%v", stored, err)
	}
	values[0] = stored
	values[0].Children[0].Value = int64(10)
	if got, err := array.Get(0); err != nil || got.Children[0].Value != int64(10) {
		t.Fatalf("child mutation through Values not shared: %#v err=%v", got, err)
	}
	values[0].Children[1] = Object{Kind: BooleanKind, Value: true}
	if got, err := array.Get(0); err != nil || got.Children[1].Kind != BooleanKind || got.Children[1].Value != true {
		t.Fatalf("child slot replacement through Values not shared: %#v err=%v", got, err)
	}

	if err := array.SetAccess(ExecuteOnly); err != nil {
		t.Fatalf("Array.SetAccess(ExecuteOnly): %v", err)
	}
	if _, err := array.Values(); err == nil {
		t.Fatal("Values succeeded for ExecuteOnly Array")
	}
	executable, err := array.ExecutableValues()
	if err != nil {
		t.Fatalf("Array.ExecutableValues: %v", err)
	}
	if len(executable) != 1 || executable[0].Kind != ArrayKind || len(executable[0].Children) != 2 {
		t.Fatalf("ExecutableValues snapshot = %#v", executable)
	}
	executable[0].Children[0].Value = int64(20)
	if got, err := array.ExecutableValues(); err != nil || got[0].Children[0].Value != int64(20) {
		t.Fatalf("ExecutableValues child mutation not shared: %#v err=%v", got, err)
	}
	executable[0] = Object{Kind: NullKind}
	if got, err := array.ExecutableValues(); err != nil || got[0].Kind != ArrayKind {
		t.Fatalf("replacing executable snapshot slot changed Array: %#v err=%v", got, err)
	}

	if err := array.SetAccess(NoAccess); err != nil {
		t.Fatalf("Array.SetAccess(NoAccess): %v", err)
	}
	if _, err := array.Values(); err == nil {
		t.Fatal("Values succeeded for NoAccess Array")
	}
	if _, err := array.ExecutableValues(); err == nil {
		t.Fatal("ExecutableValues succeeded for NoAccess Array")
	}
	// Structural child storage has no independent runtime ACL; restricting
	// the Array blocks snapshot access without rewriting the child objects.
	if executable[0].Kind != NullKind || executable[0].Value != nil {
		t.Fatalf("detached executable slot changed unexpectedly: %#v", executable[0])
	}
}

func TestDictionaryArraySnapshotsPreserveMultiHopChildrenSharing(t *testing.T) {
	key := Object{Kind: LiteralNameKind, Value: "graph"}
	dictionary, err := NewDictionary(1)
	if err != nil {
		t.Fatalf("NewDictionary: %v", err)
	}
	original := Object{
		Kind: ArrayKind,
		Children: []Object{{
			Kind:     ArrayKind,
			Children: []Object{{Kind: IntegerKind, Value: int64(1)}},
		}},
	}
	if err := dictionary.Put(key, original); err != nil {
		t.Fatalf("Dictionary.Put: %v", err)
	}

	entries := dictionary.Entries()
	if len(entries) != 1 || len(entries[0].Value.Children) != 1 {
		t.Fatalf("Entries snapshot = %#v", entries)
	}
	array := ArrayFrom(entries[0].Value.Children)
	values, err := array.Values()
	if err != nil {
		t.Fatalf("Array.Values: %v", err)
	}
	if len(values) != 1 || len(values[0].Children) != 1 {
		t.Fatalf("Array.Values snapshot = %#v", values)
	}

	// Each API detaches its own outer slots, while the nested Children
	// backing array remains shared across Dictionary -> Entries -> Array -> Values.
	values[0].Children[0].Value = int64(42)
	stored, found, err := dictionary.Get(key)
	if err != nil || !found {
		t.Fatalf("Dictionary.Get after leaf mutation: found=%v err=%v", found, err)
	}
	if got := stored.Children[0].Children[0].Value; got != int64(42) {
		t.Fatalf("nested leaf through Dictionary = %#v, want 42", got)
	}

	// Replacing the outer Entry value is local to the Entries snapshot.
	entries[0].Value = Object{Kind: IntegerKind, Value: int64(100)}
	stored, found, err = dictionary.Get(key)
	if err != nil || !found || stored.Kind != ArrayKind {
		t.Fatalf("replacing Entry snapshot value changed Dictionary: %#v found=%v err=%v", stored, found, err)
	}

	// Replacing the Array's element is local to Array storage, and replacing
	// the Values slot is local to that returned snapshot.
	if err := array.Put(0, Object{Kind: IntegerKind, Value: int64(200)}); err != nil {
		t.Fatalf("Array.Put: %v", err)
	}
	if got, err := array.Get(0); err != nil || got.Kind != IntegerKind || got.Value != int64(200) {
		t.Fatalf("Array slot after Put = %#v err=%v", got, err)
	}
	values[0] = Object{Kind: IntegerKind, Value: int64(300)}
	if got, err := array.Get(0); err != nil || got.Kind != IntegerKind || got.Value != int64(200) {
		t.Fatalf("Values slot replacement changed Array: %#v err=%v", got, err)
	}
	stored, found, err = dictionary.Get(key)
	if err != nil || !found || stored.Children[0].Kind != ArrayKind {
		t.Fatalf("Array slot replacement leaked into Dictionary: %#v found=%v err=%v", stored, found, err)
	}
	if got := stored.Children[0].Children[0].Value; got != int64(42) {
		t.Fatalf("shared nested leaf changed after slot replacement = %#v, want 42", got)
	}

	freshEntries := dictionary.Entries()
	freshArray := ArrayFrom(freshEntries[0].Value.Children)
	freshValues, err := freshArray.Values()
	if err != nil {
		t.Fatalf("fresh Array.Values: %v", err)
	}
	if got := freshValues[0].Children[0].Value; got != int64(42) {
		t.Fatalf("fresh multi-hop snapshot leaf = %#v, want 42", got)
	}
}

func TestDictionaryCopyFromCompositeCapacityFailureDoesNotLeakAliases(t *testing.T) {
	sharedKey := Object{Kind: LiteralNameKind, Value: "shared"}
	sourceOnlyKey := Object{Kind: LiteralNameKind, Value: "source-only"}
	destinationArray := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}})
	sourceArray := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(10)}})
	sourceOnlyArray := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(20)}})

	destination, err := NewDictionary(1)
	if err != nil {
		t.Fatalf("NewDictionary destination: %v", err)
	}
	source, err := NewDictionary(2)
	if err != nil {
		t.Fatalf("NewDictionary source: %v", err)
	}
	if err := destination.Put(sharedKey, Object{Kind: ArrayKind, Value: destinationArray}); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(sharedKey, Object{Kind: ArrayKind, Value: sourceArray}); err != nil {
		t.Fatal(err)
	}
	if err := source.Put(sourceOnlyKey, Object{Kind: ArrayKind, Value: sourceOnlyArray}); err != nil {
		t.Fatal(err)
	}

	before := destination.Entries()
	if err := destination.CopyFrom(source); err == nil {
		t.Fatal("CopyFrom over capacity succeeded")
	}
	if after := destination.Entries(); !reflect.DeepEqual(after, before) {
		t.Fatalf("failed CopyFrom changed destination: before=%#v after=%#v", before, after)
	}
	retained, found, err := destination.Get(sharedKey)
	if err != nil || !found || retained.Value != destinationArray {
		t.Fatalf("destination composite after failure = %#v found=%v err=%v", retained, found, err)
	}
	if _, found, err := destination.Get(sourceOnlyKey); err != nil || found {
		t.Fatalf("failed CopyFrom installed source-only entry: found=%v err=%v", found, err)
	}

	if err := sourceArray.Put(0, Object{Kind: IntegerKind, Value: int64(11)}); err != nil {
		t.Fatal(err)
	}
	if got, err := destinationArray.Get(0); err != nil || got.Value != int64(1) {
		t.Fatalf("destination observed rejected source alias: %#v err=%v", got, err)
	}
	if err := destinationArray.Put(0, Object{Kind: IntegerKind, Value: int64(2)}); err != nil {
		t.Fatal(err)
	}
	if got, err := sourceArray.Get(0); err != nil || got.Value != int64(11) {
		t.Fatalf("source observed destination mutation: %#v err=%v", got, err)
	}
	if source.Len() != 2 {
		t.Fatalf("failed CopyFrom changed source length = %d", source.Len())
	}

	rebuilt, err := NewDictionary(2)
	if err != nil {
		t.Fatal(err)
	}
	if err := rebuilt.CopyFrom(source); err != nil {
		t.Fatalf("CopyFrom retry: %v", err)
	}
	if got, found, err := rebuilt.Get(sharedKey); err != nil || !found || got.Value != sourceArray {
		t.Fatalf("retry shared Array = %#v found=%v err=%v", got, found, err)
	}
	if got, found, err := rebuilt.Get(sourceOnlyKey); err != nil || !found || got.Value != sourceOnlyArray {
		t.Fatalf("retry source-only Array = %#v found=%v err=%v", got, found, err)
	}
}

func TestDictionaryStructuralSnapshotSurvivesDeleteAndReinsert(t *testing.T) {
	dictionary, err := NewDictionary(1)
	if err != nil {
		t.Fatalf("NewDictionary: %v", err)
	}
	key := Object{Kind: LiteralNameKind, Value: "graph"}
	oldGraph := Object{Kind: ArrayKind, Children: []Object{{
		Kind:     ProcedureKind,
		Children: []Object{{Kind: IntegerKind, Value: int64(1)}},
	}}}
	if err := dictionary.Put(key, oldGraph); err != nil {
		t.Fatalf("Put original graph: %v", err)
	}

	snapshot := dictionary.Entries()
	if len(snapshot) != 1 || len(snapshot[0].Value.Children) != 1 {
		t.Fatalf("initial Entries snapshot = %#v", snapshot)
	}
	oldProcedure := snapshot[0].Value.Children[0]
	if oldProcedure.Kind != ProcedureKind || len(oldProcedure.Children) != 1 {
		t.Fatalf("snapshot procedure = %#v", oldProcedure)
	}

	deleted, found, err := dictionary.Delete(key)
	if err != nil || !found {
		t.Fatalf("Delete original graph: found=%v err=%v", found, err)
	}
	if deleted.Kind != ArrayKind || len(deleted.Children) != 1 ||
		&deleted.Children[0] != &snapshot[0].Value.Children[0] {
		t.Fatal("Delete result did not retain the snapshot's original Children storage")
	}

	newGraph := Object{Kind: ArrayKind, Children: []Object{{
		Kind:     ProcedureKind,
		Children: []Object{{Kind: IntegerKind, Value: int64(2)}},
	}}}
	if err := dictionary.Put(key, newGraph); err != nil {
		t.Fatalf("reinsert replacement graph: %v", err)
	}

	// The old snapshot and Delete result intentionally keep the original
	// structural Children storage; reinserting the same key must not retarget it.
	snapshot[0].Value.Children[0].Children[0].Value = int64(10)
	if got := deleted.Children[0].Children[0].Value; got != int64(10) {
		t.Fatalf("deleted graph did not observe old snapshot mutation: %#v", got)
	}
	current, found, err := dictionary.Get(key)
	if err != nil || !found || current.Kind != ArrayKind || len(current.Children) != 1 {
		t.Fatalf("Get reinserted graph: %#v found=%v err=%v", current, found, err)
	}
	if got := current.Children[0].Children[0].Value; got != int64(2) {
		t.Fatalf("old snapshot mutation leaked into reinserted graph: %#v, want 2", got)
	}

	// Replacing the detached Entry slot is local to the snapshot and does not
	// replace either the deleted graph held by the caller or the live graph.
	snapshot[0].Value = Object{Kind: IntegerKind, Value: int64(99)}
	if deleted.Children[0].Children[0].Value != int64(10) {
		t.Fatal("replacing snapshot Entry slot changed deleted structural graph")
	}
	current, found, err = dictionary.Get(key)
	if err != nil || !found || current.Children[0].Children[0].Value != int64(2) {
		t.Fatalf("replacing snapshot Entry slot changed live graph: %#v found=%v err=%v", current, found, err)
	}

	// The newly inserted graph remains independently mutable.
	current.Children[0].Children[0].Value = int64(20)
	if deleted.Children[0].Children[0].Value != int64(10) {
		t.Fatalf("new graph mutation changed deleted graph: %#v", deleted.Children[0].Children[0].Value)
	}
}

func TestArrayFromPreservesNestedArrayPayloadIdentityAndAccess(t *testing.T) {
	nested := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}})
	input := []Object{{Kind: ArrayKind, Value: nested}}
	outer := ArrayFrom(input)

	// ArrayFrom detaches its outer Object slots but preserves reference-backed
	// payload identity, so access restrictions and mutations belong to nested.
	input[0] = Object{Kind: NullKind}
	stored, err := outer.Get(0)
	if err != nil {
		t.Fatalf("outer.Get: %v", err)
	}
	if stored.Value != nested {
		t.Fatalf("nested Array payload = %p, want original %p", stored.Value, nested)
	}

	if err := nested.Put(0, Object{Kind: IntegerKind, Value: int64(2)}); err != nil {
		t.Fatalf("nested.Put: %v", err)
	}
	storedNested := stored.Value.(*Array)
	if got, err := storedNested.Get(0); err != nil || got.Value != int64(2) {
		t.Fatalf("nested mutation through ArrayFrom payload = %#v err=%v", got, err)
	}

	if err := nested.SetAccess(ReadOnly); err != nil {
		t.Fatalf("nested.SetAccess(ReadOnly): %v", err)
	}
	if err := storedNested.Put(0, Object{Kind: IntegerKind, Value: int64(3)}); err == nil {
		t.Fatal("nested Array reference bypassed shared ReadOnly restriction")
	}
	if got, err := storedNested.Get(0); err != nil || got.Value != int64(2) {
		t.Fatalf("nested value after rejected write = %#v err=%v", got, err)
	}

	// Replacing the outer Array slot is local and must not detach or mutate
	// the separately held nested Array reference.
	if err := outer.Put(0, Object{Kind: NullKind}); err != nil {
		t.Fatalf("outer.Put: %v", err)
	}
	if nested.Access() != ReadOnly {
		t.Fatalf("nested access after outer slot replacement = %v, want ReadOnly", nested.Access())
	}
	if got, err := nested.Get(0); err != nil || got.Value != int64(2) {
		t.Fatalf("nested Array after outer slot replacement = %#v err=%v", got, err)
	}
}

func TestDictionaryArrayPayloadSurvivesReplaceAndDelete(t *testing.T) {
	key := Object{Kind: LiteralNameKind, Value: "payload"}
	oldArray := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}})
	replacement := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(2)}})
	dictionary, err := NewDictionary(1)
	if err != nil {
		t.Fatalf("NewDictionary: %v", err)
	}
	if err := dictionary.Put(key, Object{Kind: ArrayKind, Value: oldArray}); err != nil {
		t.Fatalf("Put original Array: %v", err)
	}

	snapshot := dictionary.Entries()
	if len(snapshot) != 1 || snapshot[0].Value.Value != oldArray {
		t.Fatalf("initial Entries snapshot = %#v", snapshot)
	}
	if err := dictionary.Put(key, Object{Kind: ArrayKind, Value: replacement}); err != nil {
		t.Fatalf("replace Array payload: %v", err)
	}
	current, found, err := dictionary.Get(key)
	if err != nil || !found || current.Value != replacement {
		t.Fatalf("Get replacement = %#v found=%v err=%v", current, found, err)
	}

	// Replacing the dictionary slot must not retarget references already
	// returned by Get or Entries, nor merge the old and new Array storage.
	if err := oldArray.Put(0, Object{Kind: IntegerKind, Value: int64(10)}); err != nil {
		t.Fatalf("mutate retained old Array: %v", err)
	}
	if got, err := snapshot[0].Value.Value.(*Array).Get(0); err != nil || got.Value != int64(10) {
		t.Fatalf("old snapshot Array after replacement = %#v err=%v", got, err)
	}
	if got, err := replacement.Get(0); err != nil || got.Value != int64(2) {
		t.Fatalf("replacement Array changed with old reference = %#v err=%v", got, err)
	}

	deleted, found, err := dictionary.Delete(key)
	if err != nil || !found || deleted.Value != replacement {
		t.Fatalf("Delete replacement = %#v found=%v err=%v", deleted, found, err)
	}
	if dictionary.Len() != 0 {
		t.Fatalf("Dictionary.Len after Delete = %d, want 0", dictionary.Len())
	}
	if err := replacement.Put(0, Object{Kind: IntegerKind, Value: int64(20)}); err != nil {
		t.Fatalf("mutate deleted Array: %v", err)
	}
	deletedArray := deleted.Value.(*Array)
	if got, err := deletedArray.Get(0); err != nil || got.Value != int64(20) {
		t.Fatalf("deleted Array reference after mutation = %#v err=%v", got, err)
	}
	if got, err := oldArray.Get(0); err != nil || got.Value != int64(10) {
		t.Fatalf("old replaced Array after deleting replacement = %#v err=%v", got, err)
	}

	if err := replacement.SetAccess(ReadOnly); err != nil {
		t.Fatalf("restrict deleted Array: %v", err)
	}
	if err := deletedArray.Put(0, Object{Kind: IntegerKind, Value: int64(30)}); err == nil {
		t.Fatal("Delete result bypassed the retained Array's ReadOnly restriction")
	}
	if got, err := replacement.Get(0); err != nil || got.Value != int64(20) {
		t.Fatalf("deleted Array after rejected write = %#v err=%v", got, err)
	}
}

func TestArraySiblingSlicesShareOverlappingStorageAndIndependentAccess(t *testing.T) {
	root := ArrayFrom([]Object{
		{Kind: IntegerKind, Value: int64(0)},
		{Kind: IntegerKind, Value: int64(1)},
		{Kind: IntegerKind, Value: int64(2)},
		{Kind: IntegerKind, Value: int64(3)},
		{Kind: IntegerKind, Value: int64(4)},
		{Kind: IntegerKind, Value: int64(5)},
	})
	left, err := root.Slice(1, 4) // root indexes 1, 2, 3
	if err != nil {
		t.Fatalf("left Slice: %v", err)
	}
	right, err := root.Slice(3, 6) // root indexes 3, 4, 5
	if err != nil {
		t.Fatalf("right Slice: %v", err)
	}

	// Sibling views overlap only at root index 3 (left[2], right[0]).
	// A write through that shared slot is visible through both views.
	if err := right.Put(0, Object{Kind: IntegerKind, Value: int64(30)}); err != nil {
		t.Fatalf("right.Put overlapping slot: %v", err)
	}
	if got, err := left.Get(2); err != nil || got.Value != int64(30) {
		t.Fatalf("left overlapping slot = %#v err=%v, want 30", got, err)
	}
	if got, err := root.Get(3); err != nil || got.Value != int64(30) {
		t.Fatalf("root overlapping slot = %#v err=%v, want 30", got, err)
	}

	// Writes outside the intersection must not appear in the sibling view.
	if err := right.Put(1, Object{Kind: IntegerKind, Value: int64(40)}); err != nil {
		t.Fatalf("right.Put non-overlapping slot: %v", err)
	}
	if got, err := left.Get(2); err != nil || got.Value != int64(30) {
		t.Fatalf("right non-overlap write leaked into left: %#v err=%v", got, err)
	}
	if err := root.Put(1, Object{Kind: IntegerKind, Value: int64(10)}); err != nil {
		t.Fatalf("root.Put left-only slot: %v", err)
	}
	if got, err := left.Get(0); err != nil || got.Value != int64(10) {
		t.Fatalf("left-only root write missing from left: %#v err=%v", got, err)
	}
	if got, err := right.Get(0); err != nil || got.Value != int64(30) {
		t.Fatalf("left-only root write leaked into right: %#v err=%v", got, err)
	}

	// Restricting one sibling is local to that view. The other sibling and
	// the root remain writable, and their writes remain observable by readers.
	if err := left.SetAccess(ReadOnly); err != nil {
		t.Fatalf("left.SetAccess(ReadOnly): %v", err)
	}
	if err := left.Put(2, Object{Kind: IntegerKind, Value: int64(99)}); err == nil {
		t.Fatal("ReadOnly left sibling accepted a write")
	}
	if right.Access() != ReadWrite || root.Access() != ReadWrite {
		t.Fatalf("left restriction propagated: root=%v right=%v", root.Access(), right.Access())
	}
	if err := right.Put(0, Object{Kind: IntegerKind, Value: int64(31)}); err != nil {
		t.Fatalf("right sibling should remain writable: %v", err)
	}
	if got, err := left.Get(2); err != nil || got.Value != int64(31) {
		t.Fatalf("ReadOnly left sibling did not observe right write: %#v err=%v", got, err)
	}
	if got, err := root.Get(3); err != nil || got.Value != int64(31) {
		t.Fatalf("root after right sibling write = %#v err=%v", got, err)
	}
}

func TestArrayEmptySiblingViewsKeepIndependentAccessAndZeroLengthSource(t *testing.T) {
	root := ArrayFrom([]Object{
		{Kind: IntegerKind, Value: int64(1)},
		{Kind: IntegerKind, Value: int64(2)},
	})
	first, err := root.Slice(1, 1)
	if err != nil {
		t.Fatalf("first empty Slice: %v", err)
	}
	second, err := root.Slice(1, 1)
	if err != nil {
		t.Fatalf("second empty Slice: %v", err)
	}
	if first == second {
		t.Fatal("independent Slice calls returned the same view")
	}
	if first.Len() != 0 || second.Len() != 0 {
		t.Fatalf("empty sibling lengths = %d, %d; want 0, 0", first.Len(), second.Len())
	}

	// Empty sibling views have independent access state even though they
	// originate from the same backing Array and the same boundary.
	if err := first.SetAccess(ReadOnly); err != nil {
		t.Fatalf("first.SetAccess(ReadOnly): %v", err)
	}
	if err := second.SetAccess(NoAccess); err != nil {
		t.Fatalf("second.SetAccess(NoAccess): %v", err)
	}
	if first.Access() != ReadOnly || second.Access() != NoAccess || root.Access() != ReadWrite {
		t.Fatalf("access states after restricting siblings: first=%v second=%v root=%v",
			first.Access(), second.Access(), root.Access())
	}
	if _, err := first.Values(); err != nil {
		t.Fatalf("ReadOnly empty sibling Values: %v", err)
	}
	if _, err := second.Values(); err == nil {
		t.Fatal("NoAccess empty sibling unexpectedly allowed Values")
	}
	if err := first.SetAccess(ReadWrite); err == nil {
		t.Fatal("ReadOnly empty sibling unexpectedly elevated access")
	}
	if _, err := first.Slice(0, 0); err != nil {
		t.Fatalf("ReadOnly empty sibling nested Slice: %v", err)
	}
	if _, err := second.Slice(0, 0); err == nil {
		t.Fatal("NoAccess empty sibling unexpectedly allowed nested Slice")
	}

	// Mutating either side of the zero-width boundary cannot make an empty
	// view expose elements or alter its captured range.
	if err := root.Put(0, Object{Kind: IntegerKind, Value: int64(10)}); err != nil {
		t.Fatalf("root.Put before empty boundary: %v", err)
	}
	if err := root.Put(1, Object{Kind: IntegerKind, Value: int64(20)}); err != nil {
		t.Fatalf("root.Put after empty boundary: %v", err)
	}
	for name, view := range map[string]*Array{"first": first, "second": second} {
		if view.Len() != 0 {
			t.Errorf("%s empty sibling grew after adjacent root writes: Len=%d", name, view.Len())
		}
		if values, err := view.Values(); name == "first" && (err != nil || len(values) != 0) {
			t.Errorf("%s Values = %#v, err=%v; want empty snapshot", name, values, err)
		}
	}

	// A genuinely zero-length source still supports an empty view and nested
	// empty views, without manufacturing capacity visible as elements.
	emptyRoot := ArrayFrom(nil)
	empty, err := emptyRoot.Slice(0, 0)
	if err != nil {
		t.Fatalf("zero-length source Slice(0,0): %v", err)
	}
	nested, err := empty.Slice(0, 0)
	if err != nil {
		t.Fatalf("zero-length nested Slice(0,0): %v", err)
	}
	if empty.Len() != 0 || nested.Len() != 0 {
		t.Fatalf("zero-length source/view lengths = %d/%d, want 0/0", empty.Len(), nested.Len())
	}
	if _, err := nested.Slice(0, 1); err == nil {
		t.Fatal("nested empty view expanded beyond its visible range")
	}
	if emptyRoot.Len() != 0 {
		t.Fatalf("zero-length source changed after slicing: Len=%d", emptyRoot.Len())
	}
}

func TestArrayNestedEmptyAndAdjacentNonEmptyViewsRemainIsolated(t *testing.T) {
	root := ArrayFrom([]Object{
		{Kind: IntegerKind, Value: int64(0)},
		{Kind: IntegerKind, Value: int64(1)},
		{Kind: IntegerKind, Value: int64(2)},
		{Kind: IntegerKind, Value: int64(3)},
		{Kind: IntegerKind, Value: int64(4)},
		{Kind: IntegerKind, Value: int64(5)},
	})
	parent, err := root.Slice(1, 5) // root indexes 1..4
	if err != nil {
		t.Fatalf("parent Slice: %v", err)
	}
	empty, err := parent.Slice(2, 2) // zero-width boundary at root index 3
	if err != nil {
		t.Fatalf("empty child Slice: %v", err)
	}
	adjacent, err := parent.Slice(1, 4) // root indexes 2..4
	if err != nil {
		t.Fatalf("adjacent child Slice: %v", err)
	}
	nestedEmpty, err := empty.Slice(0, 0)
	if err != nil {
		t.Fatalf("nested empty Slice: %v", err)
	}
	if empty.Len() != 0 || nestedEmpty.Len() != 0 || adjacent.Len() != 3 {
		t.Fatalf("initial lengths empty/nested/adjacent = %d/%d/%d; want 0/0/3",
			empty.Len(), nestedEmpty.Len(), adjacent.Len())
	}

	// Writes on both sides of the empty boundary through a non-empty
	// descendant must remain visible in the adjacent view and root, while
	// neither the empty view nor its nested child may acquire elements.
	if err := adjacent.Put(0, Object{Kind: IntegerKind, Value: int64(20)}); err != nil {
		t.Fatalf("adjacent.Put before boundary: %v", err)
	}
	if err := adjacent.Put(1, Object{Kind: IntegerKind, Value: int64(30)}); err != nil {
		t.Fatalf("adjacent.Put at boundary's right element: %v", err)
	}
	for label, view := range map[string]*Array{"empty": empty, "nested empty": nestedEmpty} {
		if view.Len() != 0 {
			t.Errorf("%s view grew after adjacent writes: Len=%d", label, view.Len())
		}
		values, err := view.Values()
		if err != nil || len(values) != 0 {
			t.Errorf("%s Values = %#v, err=%v; want empty", label, values, err)
		}
	}
	if got, err := adjacent.Values(); err != nil || len(got) != 3 ||
		got[0].Value != int64(20) || got[1].Value != int64(30) || got[2].Value != int64(4) {
		t.Fatalf("adjacent Values = %#v, err=%v", got, err)
	}
	if got, err := root.Values(); err != nil || len(got) != 6 ||
		got[2].Value != int64(20) || got[3].Value != int64(30) {
		t.Fatalf("root Values after adjacent writes = %#v, err=%v", got, err)
	}

	// Restricting the empty branch is local and cannot restrict its parent
	// or the adjacent non-empty branch that shares the backing array.
	if err := empty.SetAccess(ReadOnly); err != nil {
		t.Fatalf("empty.SetAccess(ReadOnly): %v", err)
	}
	if err := nestedEmpty.SetAccess(NoAccess); err != nil {
		t.Fatalf("nestedEmpty.SetAccess(NoAccess): %v", err)
	}
	if parent.Access() != ReadWrite || adjacent.Access() != ReadWrite || empty.Access() != ReadOnly || nestedEmpty.Access() != NoAccess {
		t.Fatalf("access states parent/adjacent/empty/nested = %v/%v/%v/%v",
			parent.Access(), adjacent.Access(), empty.Access(), nestedEmpty.Access())
	}
	if err := adjacent.Put(2, Object{Kind: IntegerKind, Value: int64(40)}); err != nil {
		t.Fatalf("adjacent remains writable after empty branch restriction: %v", err)
	}
	if got, err := empty.Values(); err != nil || len(got) != 0 {
		t.Fatalf("ReadOnly empty view after sibling write = %#v, err=%v", got, err)
	}
	if _, err := nestedEmpty.Values(); err == nil {
		t.Fatal("NoAccess nested empty view unexpectedly allowed Values")
	}

	// Rejected relative ranges on the empty branch do not affect the
	// parent, adjacent view, or the root's shared contents.
	before, err := root.Values()
	if err != nil {
		t.Fatal(err)
	}
	for _, bounds := range [][2]int{{0, 1}, {1, 1}, {-1, 0}, {0, -1}} {
		if _, err := empty.Slice(bounds[0], bounds[1]); err == nil {
			t.Errorf("empty.Slice(%d,%d) unexpectedly succeeded", bounds[0], bounds[1])
		}
	}
	after, err := root.Values()
	if err != nil || len(after) != len(before) {
		t.Fatalf("root snapshot after rejected nested slices = %#v, err=%v", after, err)
	}
	for i := range before {
		if !reflect.DeepEqual(after[i], before[i]) {
			t.Errorf("rejected nested slice changed root[%d]: got %#v want %#v", i, after[i], before[i])
		}
	}
}

func TestCompositeArrayStringNestedSliceSemanticsStayAligned(t *testing.T) {
	t.Run("array nested offsets and empty sibling", func(t *testing.T) {
		root := ArrayFrom([]Object{
			{Kind: IntegerKind, Value: int64(0)},
			{Kind: IntegerKind, Value: int64(1)},
			{Kind: IntegerKind, Value: int64(2)},
			{Kind: IntegerKind, Value: int64(3)},
			{Kind: IntegerKind, Value: int64(4)},
			{Kind: IntegerKind, Value: int64(5)},
			{Kind: IntegerKind, Value: int64(6)},
		})
		outer, err := root.Slice(1, 6)
		if err != nil {
			t.Fatalf("outer Slice: %v", err)
		}
		middle, err := outer.Slice(1, 4)
		if err != nil {
			t.Fatalf("middle Slice: %v", err)
		}
		empty, err := middle.Slice(1, 1)
		if err != nil {
			t.Fatalf("empty sibling Slice: %v", err)
		}
		leaf, err := middle.Slice(1, 3)
		if err != nil {
			t.Fatalf("leaf Slice: %v", err)
		}
		if empty.Len() != 0 || leaf.Len() != 2 {
			t.Fatalf("empty/leaf lengths = %d/%d; want 0/2", empty.Len(), leaf.Len())
		}
		if err := leaf.Put(0, Object{Kind: IntegerKind, Value: int64(30)}); err != nil {
			t.Fatalf("leaf.Put: %v", err)
		}
		if got, err := root.Get(3); err != nil || got.Value != int64(30) {
			t.Fatalf("root[3] = %#v, %v; want 30", got, err)
		}
		if empty.Len() != 0 {
			t.Fatalf("empty sibling grew after leaf write: Len=%d", empty.Len())
		}
		if err := empty.SetAccess(ReadOnly); err != nil {
			t.Fatalf("empty.SetAccess: %v", err)
		}
		nestedEmpty, err := empty.Slice(0, 0)
		if err != nil {
			t.Fatalf("nested empty Slice: %v", err)
		}
		if err := nestedEmpty.SetAccess(NoAccess); err != nil {
			t.Fatalf("nestedEmpty.SetAccess: %v", err)
		}
		if err := leaf.Put(1, Object{Kind: IntegerKind, Value: int64(40)}); err != nil {
			t.Fatalf("leaf remains writable: %v", err)
		}
		if _, err := empty.Values(); err != nil {
			t.Fatalf("ReadOnly empty Values: %v", err)
		}
		if _, err := nestedEmpty.Values(); err == nil {
			t.Fatal("NoAccess nested empty Values unexpectedly succeeded")
		}
		if got, err := root.Values(); err != nil || got[3].Value != int64(30) || got[4].Value != int64(40) {
			t.Fatalf("root after nested Array writes = %#v, %v", got, err)
		}
	})

	t.Run("string nested offsets and empty sibling", func(t *testing.T) {
		root := NewString([]byte("0123456"))
		outer, err := root.Slice(1, 6)
		if err != nil {
			t.Fatalf("outer Slice: %v", err)
		}
		middle, err := outer.Slice(1, 4)
		if err != nil {
			t.Fatalf("middle Slice: %v", err)
		}
		empty, err := middle.Slice(1, 1)
		if err != nil {
			t.Fatalf("empty sibling Slice: %v", err)
		}
		leaf, err := middle.Slice(1, 3)
		if err != nil {
			t.Fatalf("leaf Slice: %v", err)
		}
		if empty.Len() != 0 || leaf.Len() != 2 {
			t.Fatalf("empty/leaf lengths = %d/%d; want 0/2", empty.Len(), leaf.Len())
		}
		if err := leaf.Put(0, 'A'); err != nil {
			t.Fatalf("leaf.Put: %v", err)
		}
		if got, err := root.Get(3); err != nil || got != 'A' {
			t.Fatalf("root[3] = %q, %v; want A", got, err)
		}
		if empty.Len() != 0 {
			t.Fatalf("empty sibling grew after leaf write: Len=%d", empty.Len())
		}
		if err := empty.SetAccess(ReadOnly); err != nil {
			t.Fatalf("empty.SetAccess: %v", err)
		}
		nestedEmpty, err := empty.Slice(0, 0)
		if err != nil {
			t.Fatalf("nested empty Slice: %v", err)
		}
		if err := nestedEmpty.SetAccess(NoAccess); err != nil {
			t.Fatalf("nestedEmpty.SetAccess: %v", err)
		}
		if err := leaf.Put(1, 'B'); err != nil {
			t.Fatalf("leaf remains writable: %v", err)
		}
		if _, err := empty.Bytes(); err != nil {
			t.Fatalf("ReadOnly empty Bytes: %v", err)
		}
		if _, err := nestedEmpty.Bytes(); err == nil {
			t.Fatal("NoAccess nested empty Bytes unexpectedly succeeded")
		}
		if got, err := root.Text(); err != nil || got != "012AB56" {
			t.Fatalf("root text after nested String writes = %q, %v; want 012AB56", got, err)
		}
	})
}

func TestCompositeSliceCapacityCannotReachSiblingStorage(t *testing.T) {
	t.Run("array slice append cannot overwrite sibling", func(t *testing.T) {
		root := ArrayFrom([]Object{
			{Kind: IntegerKind, Value: int64(10)},
			{Kind: IntegerKind, Value: int64(20)},
			{Kind: IntegerKind, Value: int64(30)},
			{Kind: IntegerKind, Value: int64(40)},
		})
		left, err := root.Slice(0, 1)
		if err != nil {
			t.Fatalf("left Slice: %v", err)
		}
		right, err := root.Slice(1, 3)
		if err != nil {
			t.Fatalf("right Slice: %v", err)
		}
		if cap(left.values) != left.Len() || cap(right.values) != right.Len() {
			t.Fatalf("slice capacities left/right = %d/%d; lengths = %d/%d",
				cap(left.values), cap(right.values), left.Len(), right.Len())
		}
		extended := append(left.values, Object{Kind: IntegerKind, Value: int64(99)})
		if len(extended) != 2 || extended[1].Value != int64(99) {
			t.Fatalf("appended left view = %#v", extended)
		}
		if got, err := root.Get(1); err != nil || got.Value != int64(20) {
			t.Fatalf("root sibling element after append = %#v, %v; want 20", got, err)
		}
		if got, err := right.Get(0); err != nil || got.Value != int64(20) {
			t.Fatalf("right sibling after append = %#v, %v; want 20", got, err)
		}
		if left.Len() != 1 || right.Len() != 2 {
			t.Fatalf("stored view lengths changed: %d/%d", left.Len(), right.Len())
		}
	})

	t.Run("string slice append cannot overwrite sibling", func(t *testing.T) {
		root := NewString([]byte("abcd"))
		left, err := root.Slice(0, 1)
		if err != nil {
			t.Fatalf("left Slice: %v", err)
		}
		right, err := root.Slice(1, 3)
		if err != nil {
			t.Fatalf("right Slice: %v", err)
		}
		if cap(left.bytes) != left.Len() || cap(right.bytes) != right.Len() {
			t.Fatalf("slice capacities left/right = %d/%d; lengths = %d/%d",
				cap(left.bytes), cap(right.bytes), left.Len(), right.Len())
		}
		extended := append(left.bytes, 'Z')
		if len(extended) != 2 || extended[1] != 'Z' {
			t.Fatalf("appended left view = %q", extended)
		}
		if got, err := root.Get(1); err != nil || got != 'b' {
			t.Fatalf("root sibling byte after append = %q, %v; want b", got, err)
		}
		if got, err := right.Get(0); err != nil || got != 'b' {
			t.Fatalf("right sibling after append = %q, %v; want b", got, err)
		}
		if left.Len() != 1 || right.Len() != 2 {
			t.Fatalf("stored view lengths changed: %d/%d", left.Len(), right.Len())
		}
	})

	t.Run("nested empty views have zero capacity", func(t *testing.T) {
		arrayRoot := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}, {Kind: IntegerKind, Value: int64(2)}})
		arrayView, err := arrayRoot.Slice(1, 1)
		if err != nil {
			t.Fatalf("array empty Slice: %v", err)
		}
		arrayNested, err := arrayView.Slice(0, 0)
		if err != nil {
			t.Fatalf("array nested empty Slice: %v", err)
		}
		if cap(arrayView.values) != 0 || cap(arrayNested.values) != 0 {
			t.Fatalf("Array empty capacities = %d/%d; want 0/0", cap(arrayView.values), cap(arrayNested.values))
		}

		stringRoot := NewString([]byte("xy"))
		stringView, err := stringRoot.Slice(1, 1)
		if err != nil {
			t.Fatalf("string empty Slice: %v", err)
		}
		stringNested, err := stringView.Slice(0, 0)
		if err != nil {
			t.Fatalf("string nested empty Slice: %v", err)
		}
		if cap(stringView.bytes) != 0 || cap(stringNested.bytes) != 0 {
			t.Fatalf("String empty capacities = %d/%d; want 0/0", cap(stringView.bytes), cap(stringNested.bytes))
		}
	})
}

func TestBoundedSliceCapacitySurvivesArrayAndDictionaryCopies(t *testing.T) {
	t.Run("ArrayFrom preserves bounded nested Children capacity", func(t *testing.T) {
		root := ArrayFrom([]Object{
			{Kind: IntegerKind, Value: int64(10)},
			{Kind: IntegerKind, Value: int64(20)},
			{Kind: IntegerKind, Value: int64(30)},
			{Kind: IntegerKind, Value: int64(40)},
		})
		parent, err := root.Slice(0, 3)
		if err != nil {
			t.Fatalf("parent Slice: %v", err)
		}
		view, err := parent.Slice(1, 2)
		if err != nil {
			t.Fatalf("nested Slice: %v", err)
		}
		if cap(view.values) != view.Len() {
			t.Fatalf("nested view capacity = %d, length = %d", cap(view.values), view.Len())
		}
		wrapper := ArrayFrom([]Object{{Kind: ArrayKind, Children: view.values}})
		wrapped, err := wrapper.Get(0)
		if err != nil {
			t.Fatalf("wrapper.Get: %v", err)
		}
		if cap(wrapped.Children) != len(wrapped.Children) {
			t.Fatalf("ArrayFrom widened nested Children capacity: cap=%d len=%d",
				cap(wrapped.Children), len(wrapped.Children))
		}
		extended := append(wrapped.Children, Object{Kind: IntegerKind, Value: int64(99)})
		if len(extended) != 2 || extended[1].Value != int64(99) {
			t.Fatalf("append to copied nested Children = %#v", extended)
		}
		if got, err := root.Get(2); err != nil || got.Value != int64(30) {
			t.Fatalf("root sibling after copied Children append = %#v, %v; want 30", got, err)
		}
	})

	t.Run("Dictionary CopyFrom preserves bounded nested Children capacity", func(t *testing.T) {
		root := ArrayFrom([]Object{
			{Kind: IntegerKind, Value: int64(1)},
			{Kind: IntegerKind, Value: int64(2)},
			{Kind: IntegerKind, Value: int64(3)},
			{Kind: IntegerKind, Value: int64(4)},
		})
		view, err := root.Slice(1, 2)
		if err != nil {
			t.Fatalf("root Slice: %v", err)
		}
		source, err := NewDictionary(1)
		if err != nil {
			t.Fatalf("NewDictionary source: %v", err)
		}
		destination, err := NewDictionary(1)
		if err != nil {
			t.Fatalf("NewDictionary destination: %v", err)
		}
		key := Object{Kind: LiteralNameKind, Value: "bounded-view"}
		if err := source.Put(key, Object{Kind: ArrayKind, Children: view.values}); err != nil {
			t.Fatalf("source.Put: %v", err)
		}
		if err := destination.CopyFrom(source); err != nil {
			t.Fatalf("CopyFrom: %v", err)
		}
		copied, found, err := destination.Get(key)
		if err != nil || !found {
			t.Fatalf("destination.Get: found=%v err=%v", found, err)
		}
		if cap(copied.Children) != len(copied.Children) {
			t.Fatalf("Dictionary CopyFrom widened nested Children capacity: cap=%d len=%d",
				cap(copied.Children), len(copied.Children))
		}
		extended := append(copied.Children, Object{Kind: IntegerKind, Value: int64(99)})
		if len(extended) != 2 || extended[1].Value != int64(99) {
			t.Fatalf("append to copied dictionary payload = %#v", extended)
		}
		if got, err := root.Get(2); err != nil || got.Value != int64(3) {
			t.Fatalf("root sibling after dictionary payload append = %#v, %v; want 3", got, err)
		}
		snapshot := destination.Entries()
		if len(snapshot) != 1 || cap(snapshot[0].Value.Children) != len(snapshot[0].Value.Children) {
			t.Fatalf("Entries snapshot did not preserve bounded view header: %#v", snapshot)
		}
	})
}

func TestBoundedStringSliceIdentitySurvivesCompositeObjectCopies(t *testing.T) {
	root := NewString([]byte("abcdef"))
	view, err := root.Slice(1, 4)
	if err != nil {
		t.Fatalf("root.Slice: %v", err)
	}
	sibling, err := root.Slice(4, 6)
	if err != nil {
		t.Fatalf("sibling Slice: %v", err)
	}
	if cap(view.bytes) != view.Len() || cap(sibling.bytes) != sibling.Len() {
		t.Fatalf("initial String view capacities = %d/%d; lengths = %d/%d",
			cap(view.bytes), cap(sibling.bytes), view.Len(), sibling.Len())
	}

	array := ArrayFrom([]Object{
		{Kind: StringKind, Value: root},
		{Kind: StringKind, Value: view},
		{Kind: StringKind, Value: sibling},
	})
	arrayValues, err := array.Values()
	if err != nil {
		t.Fatalf("Array.Values: %v", err)
	}
	copiedView, ok := arrayValues[1].Value.(*String)
	if !ok || copiedView != view {
		t.Fatalf("Array snapshot String view identity = %p (%T), want %p", copiedView, arrayValues[1].Value, view)
	}
	if cap(copiedView.bytes) != copiedView.Len() {
		t.Fatalf("Array snapshot widened String view capacity: cap=%d len=%d", cap(copiedView.bytes), copiedView.Len())
	}

	source, err := NewDictionary(3)
	if err != nil {
		t.Fatalf("NewDictionary source: %v", err)
	}
	destination, err := NewDictionary(3)
	if err != nil {
		t.Fatalf("NewDictionary destination: %v", err)
	}
	keys := []Object{
		{Kind: LiteralNameKind, Value: "root-string"},
		{Kind: LiteralNameKind, Value: "view-string"},
		{Kind: LiteralNameKind, Value: "sibling-string"},
	}
	values := []Object{
		{Kind: StringKind, Value: root},
		{Kind: StringKind, Value: view},
		{Kind: StringKind, Value: sibling},
	}
	for i := range keys {
		if err := source.Put(keys[i], values[i]); err != nil {
			t.Fatalf("source.Put(%d): %v", i, err)
		}
	}
	if err := destination.CopyFrom(source); err != nil {
		t.Fatalf("Dictionary.CopyFrom: %v", err)
	}
	entries := destination.Entries()
	if len(entries) != 3 {
		t.Fatalf("Entries length = %d; want 3", len(entries))
	}
	for i, want := range []*String{root, view, sibling} {
		got, found, err := destination.Get(keys[i])
		if err != nil || !found {
			t.Fatalf("destination.Get(%d): found=%v err=%v", i, found, err)
		}
		payload, ok := got.Value.(*String)
		if !ok || payload != want {
			t.Fatalf("Dictionary payload %d identity = %p (%T), want %p", i, payload, got.Value, want)
		}
		if cap(payload.bytes) != payload.Len() && i != 0 {
			t.Fatalf("Dictionary String view %d capacity = %d; length = %d", i, cap(payload.bytes), payload.Len())
		}
		if entries[i].Value.Value != want {
			t.Fatalf("Entries snapshot %d payload = %#v; want original String pointer %p", i, entries[i].Value.Value, want)
		}
	}

	if err := view.Put(0, 'X'); err != nil {
		t.Fatalf("view.Put: %v", err)
	}
	if got, err := root.Text(); err != nil || got != "aXcdef" {
		t.Fatalf("root after copied-view alias mutation = %q, %v; want aXcdef", got, err)
	}
	if err := copiedView.Put(1, 'Y'); err != nil {
		t.Fatalf("copiedView.Put: %v", err)
	}
	if got, err := root.Text(); err != nil || got != "aXYdef" {
		t.Fatalf("root after Array snapshot alias mutation = %q, %v; want aXYdef", got, err)
	}

	extended := append(copiedView.bytes, 'Z')
	if len(extended) != copiedView.Len()+1 || extended[len(extended)-1] != 'Z' {
		t.Fatalf("append to copied String view = %q", extended)
	}
	if got, err := root.Text(); err != nil || got != "aXYdef" {
		t.Fatalf("root after append to copied view = %q, %v; want aXYdef", got, err)
	}
	if got, err := sibling.Text(); err != nil || got != "ef" {
		t.Fatalf("sibling String view after append = %q, %v; want ef", got, err)
	}
	if cap(copiedView.bytes) != copiedView.Len() {
		t.Fatalf("copied String view capacity changed: cap=%d len=%d", cap(copiedView.bytes), copiedView.Len())
	}
}

func TestDictionaryStringViewCapacityAcrossReplaceDeleteReinsert(t *testing.T) {
	oldRoot := NewString([]byte("abcdef"))
	oldView, err := oldRoot.Slice(1, 3)
	if err != nil {
		t.Fatalf("oldRoot.Slice: %v", err)
	}
	newRoot := NewString([]byte("uvwxyz"))
	newView, err := newRoot.Slice(2, 4)
	if err != nil {
		t.Fatalf("newRoot.Slice: %v", err)
	}
	if cap(oldView.bytes) != oldView.Len() || cap(newView.bytes) != newView.Len() {
		t.Fatalf("initial view capacities old/new = %d/%d; lengths = %d/%d",
			cap(oldView.bytes), cap(newView.bytes), oldView.Len(), newView.Len())
	}

	dictionary, err := NewDictionary(1)
	if err != nil {
		t.Fatalf("NewDictionary: %v", err)
	}
	key := Object{Kind: LiteralNameKind, Value: "payload"}
	if err := dictionary.Put(key, Object{Kind: StringKind, Value: oldView}); err != nil {
		t.Fatalf("Put old view: %v", err)
	}
	oldSnapshot := dictionary.Entries()
	if len(oldSnapshot) != 1 || oldSnapshot[0].Value.Value != oldView {
		t.Fatalf("initial Entries snapshot = %#v; want old view %p", oldSnapshot, oldView)
	}

	if err := dictionary.Put(key, Object{Kind: StringKind, Value: newView}); err != nil {
		t.Fatalf("replace with new view: %v", err)
	}
	current, found, err := dictionary.Get(key)
	if err != nil || !found || current.Value != newView {
		t.Fatalf("Get replacement = %#v found=%v err=%v; want new view %p", current, found, err, newView)
	}
	if oldSnapshot[0].Value.Value != oldView {
		t.Fatalf("replacement mutated prior snapshot payload: %#v", oldSnapshot[0].Value)
	}
	if cap(oldSnapshot[0].Value.Value.(*String).bytes) != oldView.Len() {
		t.Fatalf("old snapshot view capacity widened: cap=%d len=%d",
			cap(oldView.bytes), oldView.Len())
	}
	if cap(current.Value.(*String).bytes) != newView.Len() {
		t.Fatalf("replacement view capacity widened: cap=%d len=%d",
			cap(newView.bytes), newView.Len())
	}

	if err := oldRoot.Put(1, 'A'); err != nil {
		t.Fatalf("mutate oldRoot: %v", err)
	}
	if got, err := oldView.Text(); err != nil || got != "Ac" {
		t.Fatalf("old snapshot view after replacement = %q, %v; want Ac", got, err)
	}
	if err := newRoot.Put(2, 'X'); err != nil {
		t.Fatalf("mutate newRoot: %v", err)
	}
	if got, err := newView.Text(); err != nil || got != "Xx" {
		t.Fatalf("current replacement view = %q, %v; want Xx", got, err)
	}
	if got := oldSnapshot[0].Value.Value.(*String); got != oldView {
		t.Fatalf("old snapshot identity changed = %p; want %p", got, oldView)
	}

	deleted, found, err := dictionary.Delete(key)
	if err != nil || !found || deleted.Value != newView {
		t.Fatalf("Delete replacement = %#v found=%v err=%v; want new view %p", deleted, found, err, newView)
	}
	if dictionary.Len() != 0 {
		t.Fatalf("Len after Delete = %d; want 0", dictionary.Len())
	}
	if got, err := newView.Text(); err != nil || got != "Xx" {
		t.Fatalf("deleted external view = %q, %v; want Xx", got, err)
	}
	if cap(deleted.Value.(*String).bytes) != newView.Len() {
		t.Fatalf("deleted view capacity = %d; want %d", cap(newView.bytes), newView.Len())
	}

	if err := dictionary.Put(key, Object{Kind: StringKind, Value: oldView}); err != nil {
		t.Fatalf("reinsert old view: %v", err)
	}
	reinserted, found, err := dictionary.Get(key)
	if err != nil || !found || reinserted.Value != oldView {
		t.Fatalf("Get reinserted old view = %#v found=%v err=%v; want %p", reinserted, found, err, oldView)
	}
	if cap(reinserted.Value.(*String).bytes) != oldView.Len() {
		t.Fatalf("reinserted view capacity = %d; want %d", cap(oldView.bytes), oldView.Len())
	}

	extendedOld := append(oldSnapshot[0].Value.Value.(*String).bytes, '!')
	extendedNew := append(deleted.Value.(*String).bytes, '?')
	if len(extendedOld) != oldView.Len()+1 || extendedOld[len(extendedOld)-1] != '!' {
		t.Fatalf("append to old snapshot view = %q", extendedOld)
	}
	if len(extendedNew) != newView.Len()+1 || extendedNew[len(extendedNew)-1] != '?' {
		t.Fatalf("append to deleted view = %q", extendedNew)
	}
	if got, err := oldRoot.Text(); err != nil || got != "aAcdef" {
		t.Fatalf("old root after append to detached views = %q, %v; want aAcdef", got, err)
	}
	if got, err := newRoot.Text(); err != nil || got != "uvXxyz" {
		t.Fatalf("new root after append to detached views = %q, %v; want uvXxyz", got, err)
	}
	if got, err := reinserted.Value.(*String).Text(); err != nil || got != "Ac" {
		t.Fatalf("reinserted old view after detached append = %q, %v; want Ac", got, err)
	}
}

func TestCompositePutRangeValidationAndAtomicity(t *testing.T) {
	t.Run("array valid and empty ranges", func(t *testing.T) {
		a := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}, {Kind: IntegerKind, Value: int64(2)}, {Kind: IntegerKind, Value: int64(3)}})
		if err := a.PutRange(1, []Object{{Kind: IntegerKind, Value: int64(8)}, {Kind: IntegerKind, Value: int64(9)}}); err != nil {
			t.Fatal(err)
		}
		if err := a.PutRange(a.Len(), nil); err != nil {
			t.Fatal(err)
		}
		values, err := a.Values()
		if err != nil {
			t.Fatal(err)
		}
		want := []Object{{Kind: IntegerKind, Value: int64(1)}, {Kind: IntegerKind, Value: int64(8)}, {Kind: IntegerKind, Value: int64(9)}}
		if !reflect.DeepEqual(values, want) {
			t.Fatalf("array values = %#v; want %#v", values, want)
		}
	})

	t.Run("array invalid ranges preserve contents", func(t *testing.T) {
		for _, start := range []int{-1, 4} {
			a := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}, {Kind: IntegerKind, Value: int64(2)}, {Kind: IntegerKind, Value: int64(3)}})
			if err := a.PutRange(start, []Object{{Kind: IntegerKind, Value: int64(7)}}); err == nil {
				t.Fatalf("PutRange(%d) unexpectedly succeeded", start)
			}
			values, err := a.Values()
			if err != nil {
				t.Fatal(err)
			}
			want := []Object{{Kind: IntegerKind, Value: int64(1)}, {Kind: IntegerKind, Value: int64(2)}, {Kind: IntegerKind, Value: int64(3)}}
			if !reflect.DeepEqual(values, want) {
				t.Fatalf("array mutated after invalid range: %#v", values)
			}
		}
	})

	t.Run("array restricted access preserves contents", func(t *testing.T) {
		a := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}})
		if err := a.SetAccess(ReadOnly); err != nil {
			t.Fatal(err)
		}
		if err := a.PutRange(0, []Object{{Kind: IntegerKind, Value: int64(7)}}); err == nil {
			t.Fatal("PutRange unexpectedly succeeded")
		}
		// Restore is intentionally impossible; inspect through the existing
		// public read operation, which remains allowed for ReadOnly.
		values, err := a.Values()
		if err != nil {
			t.Fatal(err)
		}
		if len(values) != 1 || values[0].Value != int64(1) {
			t.Fatalf("array mutated: %#v", values)
		}
	})

	t.Run("string valid and empty ranges", func(t *testing.T) {
		s := StringFromText("abcd")
		if err := s.PutRange(1, []byte("XY")); err != nil {
			t.Fatal(err)
		}
		if err := s.PutRange(s.Len(), nil); err != nil {
			t.Fatal(err)
		}
		got, err := s.Text()
		if err != nil || got != "aXYd" {
			t.Fatalf("string = %q, %v; want aXYd", got, err)
		}
	})

	t.Run("string invalid ranges preserve contents", func(t *testing.T) {
		for _, start := range []int{-1, 4} {
			s := StringFromText("abcd")
			if err := s.PutRange(start, []byte("Z")); err == nil {
				t.Fatalf("PutRange(%d) unexpectedly succeeded", start)
			}
			got, err := s.Text()
			if err != nil || got != "abcd" {
				t.Fatalf("string mutated: %q, %v", got, err)
			}
		}
	})

	t.Run("string restricted access preserves contents", func(t *testing.T) {
		s := StringFromText("a")
		if err := s.SetAccess(ReadOnly); err != nil {
			t.Fatal(err)
		}
		if err := s.PutRange(0, []byte("z")); err == nil {
			t.Fatal("PutRange unexpectedly succeeded")
		}
		got, err := s.Text()
		if err != nil || got != "a" {
			t.Fatalf("string mutated: %q, %v", got, err)
		}
	})
}

func TestIdentityArraySlicePutRangeOverlappingAliases(t *testing.T) {
	tests := []struct {
		name       string
		start      int
		sourceFrom int
		sourceTo   int
		want       []int64
	}{
		{name: "source before destination", start: 0, sourceFrom: 1, sourceTo: 4, want: []int64{2, 3, 4, 4}},
		{name: "source after destination", start: 1, sourceFrom: 0, sourceTo: 3, want: []int64{1, 1, 2, 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			values := []Object{
				{Kind: IntegerKind, Value: int64(1)},
				{Kind: IntegerKind, Value: int64(2)},
				{Kind: IntegerKind, Value: int64(3)},
				{Kind: IntegerKind, Value: int64(4)},
			}
			identity := &Identity{}
			root, err := ArrayViewForIdentity(values, identity)
			if err != nil {
				t.Fatalf("ArrayViewForIdentity: %v", err)
			}
			sourceView, err := root.Slice(tt.sourceFrom, tt.sourceTo)
			if err != nil {
				t.Fatalf("source Slice: %v", err)
			}
			destinationView, err := root.Slice(0, len(values))
			if err != nil {
				t.Fatalf("destination Slice: %v", err)
			}
			// Pass the actual aliased backing slice (not Values' detached
			// snapshot) to exercise overlapping source/destination storage.
			if err := destinationView.PutRange(tt.start, sourceView.values); err != nil {
				t.Fatalf("PutRange: %v", err)
			}
			for i, want := range tt.want {
				if values[i].Kind != IntegerKind || values[i].Value != want {
					t.Errorf("backing value[%d] = %#v; want integer %d", i, values[i], want)
				}
				got, err := root.Get(i)
				if err != nil || got.Value != want {
					t.Errorf("root.Get(%d) = %#v, %v; want integer %d", i, got, err, want)
				}
			}
			if identity.Access() != ReadWrite || root.Access() != ReadWrite ||
				sourceView.Access() != ReadWrite || destinationView.Access() != ReadWrite {
				t.Fatalf("PutRange changed shared access: identity=%v root=%v source=%v destination=%v",
					identity.Access(), root.Access(), sourceView.Access(), destinationView.Access())
			}
		})
	}
}

func TestCompositePutRangeAliasingAndByteBoundaries(t *testing.T) {
	t.Run("array overlapping source before destination", func(t *testing.T) {
		a := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}, {Kind: IntegerKind, Value: int64(2)}, {Kind: IntegerKind, Value: int64(3)}, {Kind: IntegerKind, Value: int64(4)}})
		source := a.values[:3]
		if err := a.PutRange(1, source); err != nil {
			t.Fatal(err)
		}
		want := []Object{{Kind: IntegerKind, Value: int64(1)}, {Kind: IntegerKind, Value: int64(1)}, {Kind: IntegerKind, Value: int64(2)}, {Kind: IntegerKind, Value: int64(3)}}
		if !reflect.DeepEqual(a.values, want) {
			t.Fatalf("array = %#v; want %#v", a.values, want)
		}
	})

	t.Run("array overlapping source after destination", func(t *testing.T) {
		a := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}, {Kind: IntegerKind, Value: int64(2)}, {Kind: IntegerKind, Value: int64(3)}, {Kind: IntegerKind, Value: int64(4)}})
		source := a.values[1:]
		if err := a.PutRange(0, source); err != nil {
			t.Fatal(err)
		}
		want := []Object{{Kind: IntegerKind, Value: int64(2)}, {Kind: IntegerKind, Value: int64(3)}, {Kind: IntegerKind, Value: int64(4)}, {Kind: IntegerKind, Value: int64(4)}}
		if !reflect.DeepEqual(a.values, want) {
			t.Fatalf("array = %#v; want %#v", a.values, want)
		}
	})

	t.Run("string overlapping source before destination", func(t *testing.T) {
		s := StringFromText("abcd")
		if err := s.PutRange(1, s.bytes[:3]); err != nil {
			t.Fatal(err)
		}
		if got := string(s.bytes); got != "aabc" {
			t.Fatalf("string bytes = %q; want aabc", got)
		}
	})

	t.Run("string overlapping source after destination", func(t *testing.T) {
		s := StringFromText("abcd")
		if err := s.PutRange(0, s.bytes[1:]); err != nil {
			t.Fatal(err)
		}
		if got := string(s.bytes); got != "bcdd" {
			t.Fatalf("string bytes = %q; want bcdd", got)
		}
	})

	t.Run("string indexes utf8 by bytes", func(t *testing.T) {
		s := StringFromText("你A")
		if s.Len() != 4 {
			t.Fatalf("byte length = %d; want 4", s.Len())
		}
		if err := s.PutRange(1, []byte{0x58}); err != nil {
			t.Fatal(err)
		}
		want := []byte{0xe4, 0x58, 0xa0, 'A'}
		if !reflect.DeepEqual(s.bytes, want) {
			t.Fatalf("bytes = % x; want % x", s.bytes, want)
		}
	})

	t.Run("max integer index rejected without mutation", func(t *testing.T) {
		a := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(7)}})
		if err := a.PutRange(int(^uint(0)>>1), []Object{{Kind: IntegerKind, Value: int64(8)}}); err == nil {
			t.Fatal("array max-int range unexpectedly succeeded")
		}
		if len(a.values) != 1 || a.values[0].Value != int64(7) {
			t.Fatalf("array mutated: %#v", a.values)
		}
		s := StringFromText("q")
		if err := s.PutRange(int(^uint(0)>>1), []byte("r")); err == nil {
			t.Fatal("string max-int range unexpectedly succeeded")
		}
		if string(s.bytes) != "q" {
			t.Fatalf("string mutated: %q", s.bytes)
		}
	})

	t.Run("empty range at end", func(t *testing.T) {
		a := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}})
		if err := a.PutRange(a.Len(), nil); err != nil {
			t.Fatal(err)
		}
		s := StringFromText("z")
		if err := s.PutRange(s.Len(), nil); err != nil {
			t.Fatal(err)
		}
	})
}

func TestCompositePutRangeEmptyBoundaryMatrixAndNilReceivers(t *testing.T) {
	t.Run("array empty writes at every boundary are no-ops", func(t *testing.T) {
		a := ArrayFrom([]Object{
			{Kind: IntegerKind, Value: int64(1)},
			{Kind: IntegerKind, Value: int64(2)},
			{Kind: IntegerKind, Value: int64(3)},
		})
		before, err := a.Values()
		if err != nil {
			t.Fatal(err)
		}
		for _, index := range []int{0, 1, a.Len()} {
			for _, values := range [][]Object{nil, {}} {
				if err := a.PutRange(index, values); err != nil {
					t.Errorf("PutRange(%d, %#v): %v", index, values, err)
				}
			}
		}
		after, err := a.Values()
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(after, before) {
			t.Fatalf("array changed after empty writes: got %#v, want %#v", after, before)
		}
	})

	t.Run("array invalid empty writes preserve contents", func(t *testing.T) {
		a := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(7)}})
		before, err := a.Values()
		if err != nil {
			t.Fatal(err)
		}
		for _, index := range []int{-1, a.Len() + 1, int(^uint(0) >> 1)} {
			if err := a.PutRange(index, nil); err == nil {
				t.Errorf("PutRange(%d, nil) unexpectedly succeeded", index)
			}
		}
		after, err := a.Values()
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(after, before) {
			t.Fatalf("array changed after invalid empty writes: got %#v, want %#v", after, before)
		}
	})

	t.Run("string empty writes at every boundary are no-ops", func(t *testing.T) {
		s := StringFromText("abc")
		before, err := s.Bytes()
		if err != nil {
			t.Fatal(err)
		}
		for _, index := range []int{0, 1, s.Len()} {
			for _, data := range [][]byte{nil, {}} {
				if err := s.PutRange(index, data); err != nil {
					t.Errorf("PutRange(%d, %#v): %v", index, data, err)
				}
			}
		}
		after, err := s.Bytes()
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(after, before) {
			t.Fatalf("string changed after empty writes: got %q, want %q", after, before)
		}
	})

	t.Run("string invalid empty writes preserve contents", func(t *testing.T) {
		s := StringFromText("q")
		before, err := s.Bytes()
		if err != nil {
			t.Fatal(err)
		}
		for _, index := range []int{-1, s.Len() + 1, int(^uint(0) >> 1)} {
			if err := s.PutRange(index, nil); err == nil {
				t.Errorf("PutRange(%d, nil) unexpectedly succeeded", index)
			}
		}
		after, err := s.Bytes()
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(after, before) {
			t.Fatalf("string changed after invalid empty writes: got %q, want %q", after, before)
		}
	})

	t.Run("nil receivers return errors", func(t *testing.T) {
		var a *Array
		if err := a.PutRange(0, nil); err == nil {
			t.Error("nil Array.PutRange unexpectedly succeeded")
		}
		var s *String
		if err := s.PutRange(0, nil); err == nil {
			t.Error("nil String.PutRange unexpectedly succeeded")
		}
	})
}

func TestCompositeSliceNestedAliasingAndCapacityIsolation(t *testing.T) {
	t.Run("nested array views share selected elements", func(t *testing.T) {
		root := ArrayFrom([]Object{
			{Kind: IntegerKind, Value: int64(10)},
			{Kind: IntegerKind, Value: int64(20)},
			{Kind: IntegerKind, Value: int64(30)},
			{Kind: IntegerKind, Value: int64(40)},
			{Kind: IntegerKind, Value: int64(50)},
		})
		outer, err := root.Slice(1, 4)
		if err != nil {
			t.Fatal(err)
		}
		inner, err := outer.Slice(1, 2)
		if err != nil {
			t.Fatal(err)
		}
		if inner.Len() != 1 || cap(inner.values) != 1 {
			t.Fatalf("nested array view len/cap = %d/%d, want 1/1", inner.Len(), cap(inner.values))
		}
		if err := inner.Put(0, Object{Kind: IntegerKind, Value: int64(99)}); err != nil {
			t.Fatal(err)
		}
		got, err := root.Get(2)
		if err != nil || got.Value != int64(99) {
			t.Fatalf("root element after nested write = %#v, %v; want 99", got, err)
		}
	})

	t.Run("array append cannot overwrite adjacent parent elements", func(t *testing.T) {
		root := ArrayFrom([]Object{
			{Kind: IntegerKind, Value: int64(1)},
			{Kind: IntegerKind, Value: int64(2)},
			{Kind: IntegerKind, Value: int64(3)},
			{Kind: IntegerKind, Value: int64(4)},
		})
		view, err := root.Slice(1, 3)
		if err != nil {
			t.Fatal(err)
		}
		if cap(view.values) != view.Len() {
			t.Fatalf("array view capacity = %d, want len %d", cap(view.values), view.Len())
		}
		extended := append(view.values, Object{Kind: IntegerKind, Value: int64(77)})
		if len(extended) != 3 || extended[2].Value != int64(77) {
			t.Fatalf("appended array view = %#v", extended)
		}
		got, err := root.Values()
		if err != nil {
			t.Fatal(err)
		}
		want := []Object{
			{Kind: IntegerKind, Value: int64(1)},
			{Kind: IntegerKind, Value: int64(2)},
			{Kind: IntegerKind, Value: int64(3)},
			{Kind: IntegerKind, Value: int64(4)},
		}
		if !reflect.DeepEqual(got, want) {
			t.Fatalf("parent array changed after append: got %#v, want %#v", got, want)
		}
	})

	t.Run("empty array view append cannot reach parent tail", func(t *testing.T) {
		root := ArrayFrom([]Object{
			{Kind: IntegerKind, Value: int64(5)},
			{Kind: IntegerKind, Value: int64(6)},
		})
		empty, err := root.Slice(1, 1)
		if err != nil {
			t.Fatal(err)
		}
		if cap(empty.values) != 0 {
			t.Fatalf("empty array view capacity = %d, want 0", cap(empty.values))
		}
		extended := append(empty.values, Object{Kind: IntegerKind, Value: int64(88)})
		if len(extended) != 1 || extended[0].Value != int64(88) {
			t.Fatalf("appended empty array view = %#v", extended)
		}
		got, err := root.Get(1)
		if err != nil || got.Value != int64(6) {
			t.Fatalf("parent tail after empty-view append = %#v, %v; want 6", got, err)
		}
	})

	t.Run("nested string views share selected bytes", func(t *testing.T) {
		root := StringFromText("abcdef")
		outer, err := root.Slice(1, 5)
		if err != nil {
			t.Fatal(err)
		}
		inner, err := outer.Slice(1, 3)
		if err != nil {
			t.Fatal(err)
		}
		if inner.Len() != 2 || cap(inner.bytes) != 2 {
			t.Fatalf("nested string view len/cap = %d/%d, want 2/2", inner.Len(), cap(inner.bytes))
		}
		if err := inner.Put(0, 'X'); err != nil {
			t.Fatal(err)
		}
		got, err := root.Text()
		if err != nil || got != "abXdef" {
			t.Fatalf("root string after nested write = %q, %v; want abXdef", got, err)
		}
	})

	t.Run("string append cannot overwrite adjacent parent bytes", func(t *testing.T) {
		root := StringFromText("abcd")
		view, err := root.Slice(1, 3)
		if err != nil {
			t.Fatal(err)
		}
		if cap(view.bytes) != view.Len() {
			t.Fatalf("string view capacity = %d, want len %d", cap(view.bytes), view.Len())
		}
		extended := append(view.bytes, 'X')
		if string(extended) != "bcX" {
			t.Fatalf("appended string view = %q, want bcX", extended)
		}
		got, err := root.Text()
		if err != nil || got != "abcd" {
			t.Fatalf("parent string changed after append: %q, %v; want abcd", got, err)
		}
	})

	t.Run("empty string view append cannot reach parent tail", func(t *testing.T) {
		root := StringFromText("xy")
		empty, err := root.Slice(1, 1)
		if err != nil {
			t.Fatal(err)
		}
		if cap(empty.bytes) != 0 {
			t.Fatalf("empty string view capacity = %d, want 0", cap(empty.bytes))
		}
		extended := append(empty.bytes, 'Z')
		if string(extended) != "Z" {
			t.Fatalf("appended empty string view = %q, want Z", extended)
		}
		got, err := root.Text()
		if err != nil || got != "xy" {
			t.Fatalf("parent string changed after empty-view append: %q, %v; want xy", got, err)
		}
	})
}

// TestCompositeSliceAccessSnapshotIndependence documents that access modes are
// copied when views are created and then restricted independently per view.
func TestCompositeSliceAccessSnapshotIndependence(t *testing.T) {
	t.Run("array access snapshots", func(t *testing.T) {
		root := ArrayFrom([]Object{
			{Kind: IntegerKind, Value: int64(1)},
			{Kind: IntegerKind, Value: int64(2)},
		})
		child, err := root.Slice(0, 2)
		if err != nil {
			t.Fatal(err)
		}
		grandchild, err := child.Slice(0, 1)
		if err != nil {
			t.Fatal(err)
		}

		if err := root.SetAccess(ReadOnly); err != nil {
			t.Fatal(err)
		}
		if root.Access() != ReadOnly || child.Access() != ReadWrite || grandchild.Access() != ReadWrite {
			t.Fatalf("access after restricting root: root=%v child=%v grandchild=%v; want ReadOnly/ReadWrite/ReadWrite",
				root.Access(), child.Access(), grandchild.Access())
		}
		if err := child.Put(0, Object{Kind: IntegerKind, Value: int64(10)}); err != nil {
			t.Fatalf("existing child should retain its creation-time write access: %v", err)
		}

		restrictedChild, err := root.Slice(0, 1)
		if err != nil {
			t.Fatalf("slice from ReadOnly root: %v", err)
		}
		if restrictedChild.Access() != ReadOnly {
			t.Fatalf("new child access = %v, want ReadOnly", restrictedChild.Access())
		}
		if err := restrictedChild.SetAccess(ReadWrite); err == nil {
			t.Fatal("new child elevated inherited ReadOnly access")
		}

		if err := child.SetAccess(ExecuteOnly); err != nil {
			t.Fatal(err)
		}
		if root.Access() != ReadOnly || child.Access() != ExecuteOnly || grandchild.Access() != ReadWrite {
			t.Fatalf("access after restricting child: root=%v child=%v grandchild=%v; want ReadOnly/ExecuteOnly/ReadWrite",
				root.Access(), child.Access(), grandchild.Access())
		}
		if err := grandchild.Put(0, Object{Kind: IntegerKind, Value: int64(11)}); err != nil {
			t.Fatalf("pre-existing grandchild should retain its own access: %v", err)
		}
		if got, err := root.Get(0); err != nil || got.Value != int64(11) {
			t.Fatalf("ReadOnly root Get result = %#v, %v; want latest shared value 11", got, err)
		}
		if !root.CanExecute() {
			t.Fatal("ReadOnly array lost execute permission")
		}
	})

	t.Run("string access snapshots", func(t *testing.T) {
		root := StringFromText("ab")
		child, err := root.Slice(0, 2)
		if err != nil {
			t.Fatal(err)
		}
		grandchild, err := child.Slice(0, 1)
		if err != nil {
			t.Fatal(err)
		}

		if err := root.SetAccess(NoAccess); err != nil {
			t.Fatal(err)
		}
		if root.Access() != NoAccess || child.Access() != ReadWrite || grandchild.Access() != ReadWrite {
			t.Fatalf("access after restricting root: root=%v child=%v grandchild=%v; want NoAccess/ReadWrite/ReadWrite",
				root.Access(), child.Access(), grandchild.Access())
		}
		if err := child.Put(1, 'X'); err != nil {
			t.Fatalf("existing child should retain its creation-time write access: %v", err)
		}

		restrictedChild, err := child.Slice(0, 1)
		if err != nil {
			t.Fatalf("slice from independently writable child: %v", err)
		}
		if restrictedChild.Access() != ReadWrite {
			t.Fatalf("new child access = %v, want ReadWrite", restrictedChild.Access())
		}
		if err := child.SetAccess(ExecuteOnly); err != nil {
			t.Fatal(err)
		}
		if root.Access() != NoAccess || child.Access() != ExecuteOnly ||
			grandchild.Access() != ReadWrite || restrictedChild.Access() != ReadWrite {
			t.Fatalf("independent access states: root=%v child=%v grandchild=%v newChild=%v; want NoAccess/ExecuteOnly/ReadWrite/ReadWrite",
				root.Access(), child.Access(), grandchild.Access(), restrictedChild.Access())
		}
		if err := grandchild.Put(0, 'Y'); err != nil {
			t.Fatalf("pre-existing grandchild should retain its own access: %v", err)
		}
		if _, err := root.Text(); err == nil {
			t.Fatal("NoAccess root unexpectedly allowed Text")
		}
		if got, err := child.ExecutableBytes(); err != nil || string(got) != "YX" {
			t.Fatalf("ExecuteOnly child executable bytes = %q, %v; want YX", got, err)
		}
	})
}

// TestCompositeAccessModePermissionMatrix verifies the PostScript r/w/x
// permission matrix for arrays and strings, including monotonic restrictions.
func TestCompositeAccessModePermissionMatrix(t *testing.T) {
	modes := []struct {
		access  Access
		read    bool
		write   bool
		execute bool
	}{
		{access: ReadWrite, read: true, write: true, execute: true},
		{access: ReadOnly, read: true, write: false, execute: true},
		{access: ExecuteOnly, read: false, write: false, execute: true},
		{access: NoAccess, read: false, write: false, execute: false},
	}
	for _, mode := range modes {
		t.Run(fmt.Sprintf("array/%d", mode.access), func(t *testing.T) {
			array := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}})
			if err := array.SetAccess(mode.access); err != nil {
				t.Fatal(err)
			}
			if array.CanExecute() != mode.execute {
				t.Fatalf("CanExecute = %v, want %v", array.CanExecute(), mode.execute)
			}
			_, readErr := array.Get(0)
			if (readErr == nil) != mode.read {
				t.Fatalf("Get error = %v, readable = %v; want %v", readErr, readErr == nil, mode.read)
			}
			writeErr := array.Put(0, Object{Kind: IntegerKind, Value: int64(2)})
			if (writeErr == nil) != mode.write {
				t.Fatalf("Put error = %v, writable = %v; want %v", writeErr, writeErr == nil, mode.write)
			}
		})
		t.Run(fmt.Sprintf("string/%d", mode.access), func(t *testing.T) {
			str := StringFromText("a")
			if err := str.SetAccess(mode.access); err != nil {
				t.Fatal(err)
			}
			if str.CanExecute() != mode.execute {
				t.Fatalf("CanExecute = %v, want %v", str.CanExecute(), mode.execute)
			}
			_, readErr := str.Get(0)
			if (readErr == nil) != mode.read {
				t.Fatalf("Get error = %v, readable = %v; want %v", readErr, readErr == nil, mode.read)
			}
			writeErr := str.Put(0, 'b')
			if (writeErr == nil) != mode.write {
				t.Fatalf("Put error = %v, writable = %v; want %v", writeErr, writeErr == nil, mode.write)
			}
		})
	}
	t.Run("ReadOnly can be reached from ReadWrite and further restricted", func(t *testing.T) {
		array := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(1)}})
		if err := array.SetAccess(ReadOnly); err != nil {
			t.Fatalf("ReadWrite to ReadOnly: %v", err)
		}
		if err := array.SetAccess(ExecuteOnly); err != nil {
			t.Fatalf("ReadOnly to ExecuteOnly: %v", err)
		}
		if err := array.SetAccess(ReadOnly); err == nil {
			t.Fatal("ExecuteOnly to ReadOnly unexpectedly restored read access")
		}
		str := StringFromText("a")
		if err := str.SetAccess(ReadOnly); err != nil {
			t.Fatalf("string ReadWrite to ReadOnly: %v", err)
		}
		if err := str.SetAccess(ExecuteOnly); err != nil {
			t.Fatalf("string ReadOnly to ExecuteOnly: %v", err)
		}
		if err := str.SetAccess(ReadOnly); err == nil {
			t.Fatal("string ExecuteOnly to ReadOnly unexpectedly restored read access")
		}
	})
}

// TestConvertScopesBOSArrayIdentityCacheToOwningSequence verifies that array
// references are shared within one BOS sequence but never across sequences
// with coincidentally identical offset/length metadata.
func TestConvertScopesBOSArrayIdentityCacheToOwningSequence(t *testing.T) {
	makeReference := func(value int64) parser.Node {
		return parser.Node{
			Kind: parser.ArrayNode,
			Token: lexer.Token{
				Kind:  lexer.ArrayStart,
				Value: lexer.BinaryArrayReference{Offset: 0, Length: 1},
			},
			Children: []parser.Node{{
				Kind:  parser.AtomNode,
				Token: lexer.Token{Kind: lexer.Integer, Value: value},
			}},
		}
	}
	makeSequenceRoot := func(sequence *lexer.BinaryObjectSequenceData, children ...parser.Node) parser.Node {
		return parser.Node{
			Kind: parser.ArrayNode,
			Token: lexer.Token{
				Kind:  lexer.BinaryObjectSequence,
				Value: sequence,
			},
			Children: children,
		}
	}

	firstSequence := &lexer.BinaryObjectSequenceData{TokenType: 128}
	secondSequence := &lexer.BinaryObjectSequenceData{TokenType: 128}
	parsed := &parser.Program{Nodes: []parser.Node{
		makeSequenceRoot(firstSequence, makeReference(11), makeReference(11)),
		makeSequenceRoot(secondSequence, makeReference(22)),
	}}

	program, err := Convert(parsed)
	if err != nil {
		t.Fatalf("Convert(two BOS sequences): %v", err)
	}
	if len(program.Objects) != 2 {
		t.Fatalf("converted top-level objects = %d, want 2", len(program.Objects))
	}
	firstRoot := program.Objects[0]
	secondRoot := program.Objects[1]
	if len(firstRoot.Children) != 2 || len(secondRoot.Children) != 1 {
		t.Fatalf("converted BOS child counts = %d and %d, want 2 and 1",
			len(firstRoot.Children), len(secondRoot.Children))
	}

	firstArray, ok := firstRoot.Children[0].Value.(*Array)
	if !ok || firstArray == nil {
		t.Fatalf("first sequence array value = %#v, want *Array", firstRoot.Children[0].Value)
	}
	firstAlias, ok := firstRoot.Children[1].Value.(*Array)
	if !ok || firstAlias == nil {
		t.Fatalf("same-sequence alias value = %#v, want *Array", firstRoot.Children[1].Value)
	}
	secondArray, ok := secondRoot.Children[0].Value.(*Array)
	if !ok || secondArray == nil {
		t.Fatalf("second sequence array value = %#v, want *Array", secondRoot.Children[0].Value)
	}
	if firstArray != firstAlias {
		t.Fatal("repeated references in one BOS sequence did not preserve array identity")
	}
	if firstArray == secondArray {
		t.Fatal("different BOS sequences with equal reference metadata shared one runtime array")
	}

	if got, err := firstArray.Get(0); err != nil || got.Value != int64(11) {
		t.Fatalf("first sequence initial value = %#v, %v; want 11", got, err)
	}
	if got, err := secondArray.Get(0); err != nil || got.Value != int64(22) {
		t.Fatalf("second sequence initial value = %#v, %v; want 22", got, err)
	}
	if err := firstArray.Put(0, Object{Kind: IntegerKind, Value: int64(99)}); err != nil {
		t.Fatalf("mutate first sequence array: %v", err)
	}
	if got, err := firstAlias.Get(0); err != nil || got.Value != int64(99) {
		t.Fatalf("same-sequence alias after mutation = %#v, %v; want 99", got, err)
	}
	if got, err := secondArray.Get(0); err != nil || got.Value != int64(22) {
		t.Fatalf("second sequence value after first sequence mutation = %#v, %v; want unchanged 22", got, err)
	}
}

func TestFileObjectAccessAndLifecycle(t *testing.T) {
	readWriteBuffer := bytes.NewBufferString("input")
	writeBuffer := &bytes.Buffer{}
	file, err := NewFile(readWriteBuffer, writeBuffer, io.NopCloser(strings.NewReader("")), FileReadWrite)
	if err != nil {
		t.Fatalf("NewFile(read-write): %v", err)
	}
	if got := (Object{Kind: FileKind, Value: file}).Kind.String(); got != "file" {
		t.Fatalf("FileKind.String() = %q, want file", got)
	}
	if got := file.Access(); got != FileReadWrite {
		t.Fatalf("file access = %d, want FileReadWrite", got)
	}
	if !file.HasCloser() {
		t.Fatal("HasCloser() = false before Close; want true")
	}
	var data [5]byte
	if n, err := file.Read(data[:]); err != nil || n != 5 || string(data[:]) != "input" {
		t.Fatalf("Read() = %d, %q, %v; want 5, input, nil", n, data, err)
	}
	if n, err := file.Write([]byte("output")); err != nil || n != 6 {
		t.Fatalf("Write() = %d, %v; want 6, nil", n, err)
	}
	if got := writeBuffer.String(); got != "output" {
		t.Fatalf("written bytes = %q, want output", got)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("Close(): %v", err)
	}
	if !file.IsClosed() {
		t.Fatal("IsClosed() = false after Close")
	}
	if file.HasCloser() || file.HasPendingByte() || file.HasDeferredDataEOF() {
		t.Errorf("terminal state retained: HasCloser=%v HasPendingByte=%v HasDeferredDataEOF=%v",
			file.HasCloser(), file.HasPendingByte(), file.HasDeferredDataEOF())
	}
	if _, err := file.Read(data[:]); err == nil {
		t.Fatal("Read() after Close succeeded")
	}
	if n, err := file.Read(nil); n != 0 || err == nil || !strings.Contains(err.Error(), "file is closed") {
		t.Fatalf("zero-length Read after Close = %d, %v; want closed-file error", n, err)
	}
	if _, err := file.Write([]byte("x")); err == nil {
		t.Fatal("Write() after Close succeeded")
	}
	if err := file.Close(); err != nil {
		t.Fatalf("second Close() = %v; want nil for an already closed file", err)
	}
}

// sharedDeferredErrorStream reports one non-EOF error together with its initial data.
type sharedDeferredErrorStream struct {
	data []byte
	readErr error
}

func (s *sharedDeferredErrorStream) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	if len(s.data) == 0 {
		err := s.readErr
		s.readErr = nil
		return 0, err
	}
	n := copy(p, s.data)
	s.data = s.data[n:]
	err := s.readErr
	s.readErr = nil
	return n, err
}

func (s *sharedDeferredErrorStream) Write(p []byte) (int, error) {
	s.data = append(s.data, p...)
	return len(p), nil
}

func (s *sharedDeferredErrorStream) Len() int { return len(s.data) }

// sharedFlushAppendStream exposes staged output to its reader only after Flush.
type comparableFileValue int

func (comparableFileValue) Read([]byte) (int, error) { return 0, io.EOF }
func (comparableFileValue) Write(p []byte) (int, error) { return len(p), nil }

type uncomparableFileValue []byte

func (uncomparableFileValue) Read([]byte) (int, error) { return 0, io.EOF }
func (uncomparableFileValue) Write(p []byte) (int, error) { return len(p), nil }

type sharedFlushAppendStream struct {
	readable      []byte
	staged        []byte
	flushes       int
	readCalls     int
	readBytes     []byte
	flushErr      error
	readErr       error
	closeCalls    int
	closeErr      error
	closeReadable string
	writeLimit    int
	writeErr      error
	flushLimit    int
	eofWithData   bool
	emptyReads    int
}

// sharedFlushAppendAvailabilityStream exposes the currently readable bytes
// to BytesAvailable without changing the behavior of other Flush fixtures.
type sharedFlushAppendAvailabilityStream struct {
	*sharedFlushAppendStream
}

func (s *sharedFlushAppendAvailabilityStream) Len() int {
	return len(s.readable)
}

func (s *sharedFlushAppendStream) Read(p []byte) (int, error) {
	s.readCalls++
	if s.emptyReads > 0 {
		s.emptyReads--
		return 0, nil
	}
	if len(s.readable) == 0 {
		return 0, io.EOF
	}
	n := copy(p, s.readable)
	s.readBytes = append(s.readBytes, p[:n]...)
	s.readable = s.readable[n:]
	if s.readErr != nil {
		err := s.readErr
		s.readErr = nil
		return n, err
	}
	if s.eofWithData && len(s.readable) == 0 {
		return n, io.EOF
	}
	return n, nil
}

func (s *sharedFlushAppendStream) Write(p []byte) (int, error) {
	n := len(p)
	if s.writeLimit > 0 && n > s.writeLimit {
		n = s.writeLimit
	}
	s.staged = append(s.staged, p[:n]...)
	if s.writeErr != nil {
		return n, s.writeErr
	}
	return n, nil
}

func (s *sharedFlushAppendStream) Flush() error {
	s.flushes++
	n := len(s.staged)
	if s.flushLimit > 0 && n > s.flushLimit {
		n = s.flushLimit
	}
	s.readable = append(s.readable, s.staged[:n]...)
	s.staged = s.staged[n:]
	return s.flushErr
}

func (s *sharedFlushAppendStream) Close() error {
	s.closeCalls++
	s.closeReadable = string(s.readable)
	return s.closeErr
}

// sharedEOFAppendStream models a shared endpoint that reports data and EOF together.
type sharedEOFAppendStream struct {
	data []byte
}

func (s *sharedEOFAppendStream) Read(p []byte) (int, error) {
	if len(s.data) == 0 { return 0, io.EOF }
	n := copy(p, s.data)
	s.data = s.data[n:]
	if len(s.data) == 0 { return n, io.EOF }
	return n, nil
}

func (s *sharedEOFAppendStream) Write(p []byte) (int, error) {
	s.data = append(s.data, p...)
	return len(p), nil
}

func (s *sharedEOFAppendStream) Len() int { return len(s.data) }

func TestReadWriteFileCanReadDataWrittenAfterEOFOnSharedEndpoint(t *testing.T) {
	stream := bytes.NewBufferString("a")
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read at initial EOF = %d, %v; want 0, EOF", n, err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != -1 {
		t.Fatalf("BytesAvailable at initial EOF = %d, %v; want -1, nil", available, err)
	}
	if n, err := file.Write([]byte("b")); n != 1 || err != nil {
		t.Fatalf("Write after EOF = %d, %v; want 1, nil", n, err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 1 {
		t.Fatalf("BytesAvailable after append = %d, %v; want 1, nil", available, err)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'b' {
		t.Fatalf("Read after shared-endpoint Write = %d, %q, %v; want 1, b, nil", n, one[0], err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 0 {
		t.Fatalf("BytesAvailable after appended byte consumed = %d, %v; want 0, nil before EOF is observed", available, err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after appended data = %d, %v; want EOF", n, err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != -1 {
		t.Fatalf("BytesAvailable after re-observed EOF = %d, %v; want -1, nil", available, err)
	}
}

func TestReadWriteFileSharedEndpointStateTransitions(t *testing.T) {
	t.Run("writer Flush publishes partial bytes before error and retry drains remainder", func(t *testing.T) {
		flushErr := errors.New("shared writer Flush published partially")
		stream := &sharedFlushAppendStream{
			readable:   []byte("a"),
			staged:     []byte("bc"),
			eofWithData: true,
			flushLimit: 1,
			flushErr:   flushErr,
		}
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("initial data+EOF Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if !file.HasDeferredDataEOF() {
			t.Fatal("initial data+EOF Read did not defer EOF")
		}
		file.MarkDataEOFOrigin("readstring")
		if file.DataEOFOrigin() != "readstring" {
			t.Fatalf("initial EOF origin = %q; want readstring", file.DataEOFOrigin())
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatalf("UnreadByte before failed Flush: %v", err)
		}

		if err := file.Flush(); !errors.Is(err, flushErr) {
			t.Fatalf("first Flush = %v; want %v", err, flushErr)
		}
		if stream.flushes != 1 || string(stream.readable) != "b" || string(stream.staged) != "c" {
			t.Fatalf("partial publication: flushes=%d readable=%q staged=%q; want 1, b, c",
				stream.flushes, stream.readable, stream.staged)
		}
		if file.eof || file.pendingErr != nil || file.HasDeferredDataEOF() ||
			file.DataEOFOrigin() != "" || file.WasFlushedToEOF() {
			t.Fatalf("EOF state after publishing Flush error: eof=%v pendingErr=%v deferred=%v origin=%q flushed=%v; want fresh input epoch",
				file.eof, file.pendingErr, file.HasDeferredDataEOF(), file.DataEOFOrigin(), file.WasFlushedToEOF())
		}
		if !file.HasPendingByte() || file.pendingByte != 'a' || !file.coalescePending || !file.canUnread || file.IsClosed() {
			t.Fatalf("pushback state after publishing Flush error: pending=%v byte=%q coalesce=%v canUnread=%v closed=%v; want retained/coalesced pushback with unread eligibility and open file",
				file.HasPendingByte(), file.pendingByte, file.coalescePending, file.canUnread, file.IsClosed())
		}

		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("Read preserved pushback = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'b' {
			t.Fatalf("Read partially published byte = %d, %q, %v; want 1, b, nil", n, one[0], err)
		}

		stream.flushErr = nil
		if err := file.Flush(); err != nil {
			t.Fatalf("retry Flush: %v", err)
		}
		if stream.flushes != 2 || len(stream.readable) != 0 || len(stream.staged) != 0 {
			t.Fatalf("retry publication/drain: flushes=%d readable=%q staged=%q; want 2, empty, empty",
				stream.flushes, stream.readable, stream.staged)
		}
		if !file.eof || file.pendingErr != io.EOF || file.HasPendingByte() || file.canUnread ||
			!file.WasFlushedToEOF() || file.DataEOFOrigin() != "flushfile" || file.IsClosed() {
			t.Fatalf("state after retry Flush: eof=%v pendingErr=%v pending=%v canUnread=%v flushed=%v origin=%q closed=%v; want stable flushfile EOF",
				file.eof, file.pendingErr, file.HasPendingByte(), file.canUnread, file.WasFlushedToEOF(), file.DataEOFOrigin(), file.IsClosed())
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after retry Flush = %d, %v; want EOF", n, err)
		}
	})
	t.Run("Flush publish preserves deferred read error and pushback until delivery", func(t *testing.T) {
		readErr := errors.New("shared read failed after returning data")
		stream := &sharedFlushAppendStream{
			readable: []byte("a"),
			staged:   []byte("b"),
			readErr:  readErr,
		}
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("initial data+error Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if file.pendingErr != readErr {
			t.Fatalf("deferred read error = %v; want original %v", file.pendingErr, readErr)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatalf("UnreadByte before Flush: %v", err)
		}
		if err := file.Flush(); !errors.Is(err, readErr) {
			t.Fatalf("Flush with deferred read error = %v; want %v", err, readErr)
		}
		if stream.flushes != 1 || string(stream.readable) != "b" || len(stream.staged) != 0 {
			t.Fatalf("published output after blocked Flush: flushes=%d readable=%q staged=%q; want b published once",
				stream.flushes, stream.readable, stream.staged)
		}
		if file.pendingErr != readErr || !file.hasPending || file.pendingByte != 'a' || file.canUnread || file.IsClosed() {
			t.Fatalf("state after blocked Flush: pendingErr=%v hasPending=%v byte=%q canUnread=%v closed=%v; want deferred error and pushback preserved, unread eligibility revoked",
				file.pendingErr, file.hasPending, file.pendingByte, file.canUnread, file.IsClosed())
		}
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("Read preserved pushback = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if n, err := file.Read(one[:]); n != 0 || !errors.Is(err, readErr) {
			t.Fatalf("Read deferred error = %d, %v; want original error", n, err)
		}
		if file.pendingErr != nil {
			t.Fatalf("pendingErr after delivery = %v; want nil", file.pendingErr)
		}
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'b' {
			t.Fatalf("Read published output after error delivery = %d, %q, %v; want 1, b, nil", n, one[0], err)
		}
		if err := file.Flush(); err != nil {
			t.Fatalf("retry Flush after deferred error delivery: %v", err)
		}
		if !file.eof || file.pendingErr != io.EOF || file.hasPending || file.canUnread || !file.WasFlushedToEOF() ||
			file.DataEOFOrigin() != "flushfile" || file.IsClosed() {
			t.Fatalf("state after retry Flush: eof=%v pendingErr=%v pending=%v canUnread=%v flushed=%v origin=%q closed=%v; want flushfile EOF and cleared pushback",
				file.eof, file.pendingErr, file.hasPending, file.canUnread, file.WasFlushedToEOF(), file.DataEOFOrigin(), file.IsClosed())
		}
	})
	t.Run("zero-length Read preserves observed EOF and shared append recovery", func(t *testing.T) {
		stream := &sharedEOFAppendStream{data: []byte("a")}
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil { t.Fatal(err) }
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("observe EOF = %d, %v; want 0, EOF", n, err)
		}
		if n, err := file.Read(nil); n != 0 || err != nil {
			t.Fatalf("zero-length Read at EOF = %d, %v; want 0, nil", n, err)
		}
		if available, err := file.BytesAvailable(); err != nil || available != -1 {
			t.Fatalf("BytesAvailable after zero-length Read at EOF = %d, %v; want -1", available, err)
		}
		if n, err := file.Write([]byte("b")); n != 1 || err != nil {
			t.Fatalf("Write after EOF = %d, %v; want 1, nil", n, err)
		}
		if available, err := file.BytesAvailable(); err != nil || available != 1 {
			t.Fatalf("BytesAvailable after append = %d, %v; want 1", available, err)
		}
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'b' {
			t.Fatalf("Read appended byte = %d, %q, %v; want 1, b, nil", n, one[0], err)
		}
	})
	t.Run("Flush clears pushback but shared append recovers deferred EOF", func(t *testing.T) {
		stream := &sharedEOFAppendStream{data: []byte("a")}
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil { t.Fatal(err) }
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if err := file.UnreadByte(); err != nil { t.Fatal(err) }
		if err := file.Flush(); err != nil { t.Fatalf("Flush with deferred EOF: %v", err) }
		if available, err := file.BytesAvailable(); err != nil || available != -1 {
			t.Fatalf("BytesAvailable after Flush = %d, %v; want -1", available, err)
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after Flush = %d, %v; want deferred EOF", n, err)
		}
		if n, err := file.Write([]byte("b")); n != 1 || err != nil {
			t.Fatalf("Write after flushed EOF = %d, %v; want 1, nil", n, err)
		}
		if available, err := file.BytesAvailable(); err != nil || available != 1 {
			t.Fatalf("BytesAvailable after post-Flush append = %d, %v; want 1", available, err)
		}
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'b' {
			t.Fatalf("Read post-Flush append = %d, %q, %v; want 1, b, nil", n, one[0], err)
		}
	})
	t.Run("zero-length Read preserves pushback and deferred error", func(t *testing.T) {
		readErr := errors.New("shared endpoint read failure")
		stream := &sharedDeferredErrorStream{data: []byte("x"), readErr: readErr}
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil { t.Fatal(err) }
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'x' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, x, nil", n, one[0], err)
		}
		if err := file.UnreadByte(); err != nil { t.Fatal(err) }
		if n, err := file.Read(nil); n != 0 || err != nil {
			t.Fatalf("zero-length Read with pushback = %d, %v; want 0, nil", n, err)
		}
		if available, err := file.BytesAvailable(); err != nil || available != 1 {
			t.Fatalf("BytesAvailable after zero-length Read = %d, %v; want 1", available, err)
		}
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'x' {
			t.Fatalf("Read preserved pushback = %d, %q, %v; want 1, x, nil", n, one[0], err)
		}
		if n, err := file.Read(nil); n != 0 || err != nil {
			t.Fatalf("zero-length Read with deferred error = %d, %v; want 0, nil", n, err)
		}
		if n, err := file.Read(one[:]); n != 0 || !errors.Is(err, readErr) {
			t.Fatalf("Read deferred error after zero-length Read = %d, %v; want original error", n, err)
		}
		if available, err := file.BytesAvailable(); err != nil || available != 0 {
			t.Fatalf("BytesAvailable after deferred error = %d, %v; want 0", available, err)
		}
		if n, err := file.Write([]byte("y")); n != 1 || err != nil {
			t.Fatalf("Write after error delivery = %d, %v; want 1, nil", n, err)
		}
		if available, err := file.BytesAvailable(); err != nil || available != 1 {
			t.Fatalf("BytesAvailable after recovery write = %d, %v; want 1", available, err)
		}
	})
	t.Run("pushback combines with subsequent data and defers its error", func(t *testing.T) {
		readErr := errors.New("read failed after pushback")
		stream := &sharedDeferredErrorStream{data: []byte("a")}
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil { t.Fatal(err) }
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if err := file.UnreadByte(); err != nil { t.Fatal(err) }
		stream.readErr = readErr
		if n, err := file.Write([]byte("b")); n != 1 || err != nil {
			t.Fatalf("Write appended data = %d, %v; want 1, nil", n, err)
		}
		var two [2]byte
		if n, err := file.Read(two[:]); n != 2 || err != nil || string(two[:]) != "ab" {
			t.Fatalf("Read pushback with appended data = %d, %q, %v; want 2, ab, nil", n, two[:n], err)
		}
		if n, err := file.Read(one[:]); n != 0 || !errors.Is(err, readErr) {
			t.Fatalf("Read deferred error after combined data = %d, %v; want original error", n, err)
		}
		stream.data = []byte("c")
		if available, err := file.BytesAvailable(); err != nil || available != 1 {
			t.Fatalf("BytesAvailable after error and appended data = %d, %v; want 1", available, err)
		}
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'c' {
			t.Fatalf("Read after deferred error = %d, %q, %v; want 1, c, nil", n, one[0], err)
		}
	})

	 t.Run("pushback is returned before a subsequent zero-byte error", func(t *testing.T) {
		readErr := errors.New("read failed after pushback")
		stream := &sharedDeferredErrorStream{data: []byte("a")}
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil { t.Fatal(err) }
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if err := file.UnreadByte(); err != nil { t.Fatal(err) }
		stream.readErr = readErr
		var two [2]byte
		if n, err := file.Read(two[:]); n != 1 || err != nil || two[0] != 'a' {
			t.Fatalf("Read pushback before error = %d, %q, %v; want 1, a, nil", n, two[:], err)
		}
		if n, err := file.Read(one[:]); n != 0 || !errors.Is(err, readErr) {
			t.Fatalf("Read deferred zero-byte error = %d, %v; want original error", n, err)
		}
	})
	t.Run("non-EOF deferred error is delivered before appended bytes", func(t *testing.T) {
		readErr := errors.New("shared endpoint read failure")
		stream := &sharedDeferredErrorStream{data: []byte("x"), readErr: readErr}
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil { t.Fatal(err) }
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'x' {
			t.Fatalf("initial data+error Read = %d, %q, %v; want 1, x, nil", n, one[0], err)
		}
		if available, err := file.BytesAvailable(); err != nil || available != 0 {
			t.Fatalf("BytesAvailable while deferred error blocks appended data = %d, %v; want 0, nil", available, err)
		}
		if n, err := file.Write([]byte("y")); n != 1 || err != nil {
			t.Fatalf("Write after deferred error = %d, %v; want 1, nil", n, err)
		}
		if available, err := file.BytesAvailable(); err != nil || available != 0 {
			t.Fatalf("BytesAvailable after append but before deferred error delivery = %d, %v; want 0, nil", available, err)
		}
		if n, err := file.Read(one[:]); n != 0 || !errors.Is(err, readErr) {
			t.Fatalf("Read deferred error after append = %d, %v; want original error", n, err)
		}
		if available, err := file.BytesAvailable(); err != nil || available != 1 {
			t.Fatalf("BytesAvailable after deferred error delivery = %d, %v; want 1, nil", available, err)
		}
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'y' {
			t.Fatalf("Read appended data after deferred error = %d, %q, %v; want 1, y, nil", n, one[0], err)
		}
	})
	t.Run("pushback is the only available byte before deferred error", func(t *testing.T) {
		readErr := errors.New("shared endpoint read failure")
		stream := &sharedDeferredErrorStream{data: []byte("x"), readErr: readErr}
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil { t.Fatal(err) }
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'x' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, x, nil", n, one[0], err)
		}
		if err := file.UnreadByte(); err != nil { t.Fatal(err) }
		if n, err := file.Write([]byte("y")); n != 1 || err != nil {
			t.Fatalf("Write with pushback = %d, %v; want 1, nil", n, err)
		}
		if available, err := file.BytesAvailable(); err != nil || available != 1 {
			t.Fatalf("BytesAvailable with pushback before deferred error = %d, %v; want 1, nil", available, err)
		}
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'x' {
			t.Fatalf("Read pushback before deferred error = %d, %q, %v; want 1, x, nil", n, one[0], err)
		}
		if n, err := file.Read(one[:]); n != 0 || !errors.Is(err, readErr) {
			t.Fatalf("Read deferred error = %d, %v; want original error", n, err)
		}
		if available, err := file.BytesAvailable(); err != nil || available != 1 {
			t.Fatalf("BytesAvailable after deferred error = %d, %v; want appended byte only", available, err)
		}
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'y' {
			t.Fatalf("Read appended byte = %d, %q, %v; want 1, y, nil", n, one[0], err)
		}
	})
	t.Run("pushback and appended data recover deferred EOF", func(t *testing.T) {
		stream := &sharedEOFAppendStream{data: []byte("a")}
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil { t.Fatal(err) }
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("Read data with deferred EOF = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if err := file.UnreadByte(); err != nil { t.Fatalf("UnreadByte before append: %v", err) }
		if available, err := file.BytesAvailable(); err != nil || available != 1 {
			t.Fatalf("BytesAvailable with deferred EOF and pushback = %d, %v; want 1, nil", available, err)
		}
		if n, err := file.Write([]byte("b")); n != 1 || err != nil {
			t.Fatalf("Write after deferred EOF = %d, %v; want 1, nil", n, err)
		}
		if available, err := file.BytesAvailable(); err != nil || available != 2 {
			t.Fatalf("BytesAvailable after append = %d, %v; want 2 including pushback", available, err)
		}
		var two [2]byte
		if n, err := file.Read(two[:]); n != 2 || err != nil || string(two[:]) != "ab" {
			t.Fatalf("Read pushback with appended data = %d, %q, %v; want 2, ab, nil", n, two[:n], err)
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF { t.Fatalf("Read after appended data = %d, %v; want EOF", n, err) }
		if available, err := file.BytesAvailable(); err != nil || available != -1 {
			t.Fatalf("BytesAvailable after recovered EOF = %d, %v; want -1, nil", available, err)
		}
	})
	t.Run("pushback combines in order with bytes appended by write", func(t *testing.T) {
		stream := bytes.NewBufferString("a")
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("initial Read = %d, %q, %v", n, one[0], err)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatal(err)
		}
		if n, err := file.Write([]byte("b")); n != 1 || err != nil {
			t.Fatalf("Write = %d, %v; want 1, nil", n, err)
		}
		if available, err := file.BytesAvailable(); err != nil || available != 2 {
			t.Fatalf("BytesAvailable with pushback and appended byte = %d, %v; want 2, nil", available, err)
		}
		var two [2]byte
		if n, err := file.Read(two[:]); n != 2 || err != nil || string(two[:]) != "ab" {
			t.Fatalf("Read pushback with appended byte = %d, %q, %v; want 2, ab, nil", n, two[:n], err)
		}
	})
	t.Run("failed zero-progress shared write preserves EOF until data is accepted", func(t *testing.T) {
		writeErr := errors.New("shared endpoint temporarily unavailable")
		stream := &partialWriteSharedStream{data: []byte("a"), writeErr: writeErr, writeLimit: 0}
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("initial EOF = %d, %v; want EOF", n, err)
		}
		file.MarkEOFOrigin("readstring")
		if got := file.DataEOFOrigin(); got != "readstring" {
			t.Fatalf("origin before failed write = %q; want readstring", got)
		}
		if n, err := file.Write([]byte("b")); n != 0 || !errors.Is(err, writeErr) {
			t.Fatalf("zero-progress Write = %d, %v; want 0 and original writer error", n, err)
		}
		if available, err := file.BytesAvailable(); available != -1 || err != nil {
			t.Fatalf("BytesAvailable after failed zero-progress Write = %d, %v; want -1, nil", available, err)
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after failed zero-progress Write = %d, %v; want stable EOF", n, err)
		}
		if !file.observedDataEOF || file.DataEOFOrigin() != "readstring" {
			t.Fatalf("failed write changed EOF ownership: observed=%v origin=%q; want preserved readstring",
				file.observedDataEOF, file.DataEOFOrigin())
		}

		stream.writeErr = nil
		stream.writeLimit = 1
		if n, err := file.Write([]byte("b")); n != 1 || err != nil {
			t.Fatalf("successful retry Write = %d, %v; want 1, nil", n, err)
		}
		if file.observedDataEOF || file.flushEOF || file.DataEOFOrigin() != "" {
			t.Fatalf("successful write did not start fresh EOF epoch: observed=%v flushed=%v origin=%q",
				file.observedDataEOF, file.flushEOF, file.DataEOFOrigin())
		}
		if available, err := file.BytesAvailable(); available != 1 || err != nil {
			t.Fatalf("BytesAvailable after accepted retry = %d, %v; want 1, nil", available, err)
		}
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'b' {
			t.Fatalf("Read after accepted retry = %d, %q, %v; want 1, b, nil", n, one[0], err)
		}
	})

	t.Run("zero-byte write does not clear observed EOF", func(t *testing.T) {
		stream := bytes.NewBufferString("a")
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("initial Read = %d, %q, %v", n, one[0], err)
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("EOF Read = %d, %v; want 0, EOF", n, err)
		}
		if n, err := file.Write(nil); n != 0 || err != nil {
			t.Fatalf("zero-byte Write = %d, %v; want 0, nil", n, err)
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after zero-byte Write = %d, %v; want stable EOF", n, err)
		}
	})
}

func TestReadWriteFileAlternatesReadAndWriteWithPushback(t *testing.T) {
	t.Run("write invalidates unread eligibility after consumed input", func(t *testing.T) {
		stream := bytes.NewBufferString("ab")
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("Read initial = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if n, err := file.Write([]byte("X")); n != 1 || err != nil {
			t.Fatalf("Write = %d, %v; want 1, nil", n, err)
		}
		if err := file.UnreadByte(); err == nil {
			t.Fatal("UnreadByte succeeded after Write; want read history invalidated")
		}
		var rest [2]byte
		if n, err := file.Read(rest[:]); n != 2 || err != nil || string(rest[:]) != "bX" {
			t.Fatalf("Read after Write = %d, %q, %v; want 2, bX, nil", n, rest, err)
		}
	})

	t.Run("write preserves an already queued pushback byte", func(t *testing.T) {
		stream := bytes.NewBufferString("ab")
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("Read initial = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatalf("UnreadByte: %v", err)
		}
		if n, err := file.Write([]byte("X")); n != 1 || err != nil {
			t.Fatalf("Write = %d, %v; want 1, nil", n, err)
		}
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("Read queued pushback = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		var rest [2]byte
		if n, err := file.Read(rest[:]); n != 2 || err != nil || string(rest[:]) != "bX" {
			t.Fatalf("Read after pushback = %d, %q, %v; want 2, bX, nil", n, rest, err)
		}
	})
}

func TestFileObjectEnforcesDirectionalAccess(t *testing.T) {
	readOnly, err := NewFile(strings.NewReader("read"), nil, nil, FileReadOnly)
	if err != nil {
		t.Fatalf("NewFile(read-only): %v", err)
	}
	if _, err := readOnly.Write([]byte("x")); err == nil {
		t.Fatal("write to read-only file succeeded")
	}
	writeBuffer := &bytes.Buffer{}
	writeOnly, err := NewFile(nil, writeBuffer, nil, FileWriteOnly)
	if err != nil {
		t.Fatalf("NewFile(write-only): %v", err)
	}
	if _, err := writeOnly.Read(make([]byte, 1)); err == nil {
		t.Fatal("read from write-only file succeeded")
	}
	if n, err := writeOnly.Read(nil); n != 0 || err == nil || !strings.Contains(err.Error(), "not readable") {
		t.Fatalf("zero-length Read from write-only file = %d, %v; want not-readable error", n, err)
	}
	if _, err := writeOnly.Write([]byte("x")); err != nil {
		t.Fatalf("write to write-only file: %v", err)
	}
	if got := writeBuffer.String(); got != "x" {
		t.Fatalf("write-only output = %q, want x", got)
	}
}

type nilFileEndpointReader struct{}
func (*nilFileEndpointReader) Read([]byte) (int, error) { return 0, nil }

type nilFileEndpointWriter struct{}
func (*nilFileEndpointWriter) Write([]byte) (int, error) { return 0, nil }

type nilFileEndpointCloser struct{}
func (*nilFileEndpointCloser) Close() error { return nil }

type nilFileEndpointFunc func([]byte) (int, error)
func (nilFileEndpointFunc) Read([]byte) (int, error) { panic("typed-nil function reader must not be called") }
func (nilFileEndpointFunc) Write([]byte) (int, error) { panic("typed-nil function writer must not be called") }

type nilFileEndpointMap map[string]int
func (nilFileEndpointMap) Read([]byte) (int, error) { panic("typed-nil map reader must not be called") }
func (nilFileEndpointMap) Write([]byte) (int, error) { panic("typed-nil map writer must not be called") }

type nilFileEndpointSlice []byte
func (nilFileEndpointSlice) Read([]byte) (int, error) { panic("typed-nil slice reader must not be called") }
func (nilFileEndpointSlice) Write([]byte) (int, error) { panic("typed-nil slice writer must not be called") }

type nilFileEndpointChan chan struct{}
func (nilFileEndpointChan) Read([]byte) (int, error) { panic("typed-nil channel reader must not be called") }
func (nilFileEndpointChan) Write([]byte) (int, error) { panic("typed-nil channel writer must not be called") }

func TestNewFileRejectsInvalidEndpointsAndAccess(t *testing.T) {
	cases := []struct {
		name   string
		reader io.Reader
		writer io.Writer
		access FileAccess
	}{
		{name: "read-only without reader", access: FileReadOnly},
		{name: "write-only without writer", access: FileWriteOnly},
		{name: "read-write without reader", writer: &bytes.Buffer{}, access: FileReadWrite},
		{name: "read-write without writer", reader: strings.NewReader("x"), access: FileReadWrite},
		{name: "invalid access", reader: strings.NewReader("x"), writer: &bytes.Buffer{}, access: FileAccess(255)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if file, err := NewFile(tc.reader, tc.writer, nil, tc.access); err == nil || file != nil {
				t.Fatalf("NewFile() = %#v, %v; want nil file and error", file, err)
			}
		})
	}

	t.Run("typed nil required endpoints are rejected", func(t *testing.T) {
		var reader *nilFileEndpointReader
		if file, err := NewFile(reader, nil, nil, FileReadOnly); err == nil || file != nil {
			t.Fatalf("NewFile(typed-nil reader) = %#v, %v; want nil file and error", file, err)
		}
		var writer *nilFileEndpointWriter
		if file, err := NewFile(nil, writer, nil, FileWriteOnly); err == nil || file != nil {
			t.Fatalf("NewFile(typed-nil writer) = %#v, %v; want nil file and error", file, err)
		}
	})

	t.Run("typed nil reader values of every nil-able kind are rejected", func(t *testing.T) {
		var function nilFileEndpointFunc
		var mapping nilFileEndpointMap
		var slice nilFileEndpointSlice
		var channel nilFileEndpointChan
		for _, tc := range []struct {
			name string
			reader io.Reader
		}{
			{name: "func", reader: function},
			{name: "map", reader: mapping},
			{name: "slice", reader: slice},
			{name: "chan", reader: channel},
		} {
			t.Run(tc.name, func(t *testing.T) {
				if file, err := NewFile(tc.reader, nil, nil, FileReadOnly); err == nil || file != nil {
					t.Fatalf("NewFile(typed-nil %s reader) = %#v, %v; want nil file and error", tc.name, file, err)
				}
			})
		}
	})

	t.Run("typed nil optional closer is normalized to nil", func(t *testing.T) {
		var closer *nilFileEndpointCloser
		file, err := NewFile(strings.NewReader("x"), nil, closer, FileReadOnly)
		if err != nil {
			t.Fatalf("NewFile with typed-nil optional closer: %v", err)
		}
		if file.closer != nil {
			t.Fatalf("closer = %#v; want nil", file.closer)
		}
		if err := file.Close(); err != nil {
			t.Fatalf("Close without an effective closer: %v", err)
		}
	})
}

func TestFileUnreadByteRoundTripAndValidation(t *testing.T) {
	t.Run("shared ReadWrite preserves pushback across append", func(t *testing.T) {
		stream := bytes.NewBufferString("a")
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil { t.Fatal(err) }
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if err := file.UnreadByte(); err != nil { t.Fatal(err) }
		if n, err := file.Write([]byte("b")); n != 1 || err != nil {
			t.Fatalf("Write appended byte = %d, %v; want 1, nil", n, err)
		}
		if available, err := file.BytesAvailable(); err != nil || available != 2 {
			t.Fatalf("BytesAvailable with pushback and append = %d, %v; want 2, nil", available, err)
		}
		var got [2]byte
		if n, err := file.Read(got[:]); n != 2 || err != nil || string(got[:]) != "ab" {
			t.Fatalf("Read pushback plus appended data = %d, %q, %v; want 2, ab, nil", n, got[:], err)
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after pushback and append = %d, %v; want EOF", n, err)
		}
	})

	file, err := NewFile(strings.NewReader("AB"), nil, nil, FileReadOnly)
	if err != nil {
		t.Fatal(err)
	}
	var got [1]byte
	if n, err := file.Read(got[:]); err != nil || n != 1 || got[0] != 'A' {
		t.Fatalf("Read initial byte = %d, %q, %v; want 1, A, nil", n, got[0], err)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte: %v", err)
	}
	if err := file.UnreadByte(); err == nil {
		t.Fatal("second pending UnreadByte succeeded")
	}
	if n, err := file.Read(got[:]); err != nil || n != 1 || got[0] != 'A' {
		t.Fatalf("Read pushed-back byte = %d, %q, %v; want 1, A, nil", n, got[0], err)
	}
	if n, err := file.Read(got[:]); err != nil || n != 1 || got[0] != 'B' {
		t.Fatalf("Read following byte = %d, %q, %v; want 1, B, nil", n, got[0], err)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatal(err)
	}
	if err := file.UnreadByte(); err == nil {
		t.Fatal("UnreadByte after Close succeeded")
	}
}

func TestFileBytesAvailableKnownUnknownEOFAndAccess(t *testing.T) {
	t.Run("known remaining bytes and pushback", func(t *testing.T) {
		file, err := NewFile(strings.NewReader("abc"), nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := file.BytesAvailable(); err != nil || got != 3 {
			t.Fatalf("BytesAvailable initially = %d, %v; want 3, nil", got, err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); err != nil || n != 1 || one[0] != 'a' {
			t.Fatalf("Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if got, err := file.BytesAvailable(); err != nil || got != 2 {
			t.Fatalf("BytesAvailable after read = %d, %v; want 2, nil", got, err)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatal(err)
		}
		if got, err := file.BytesAvailable(); err != nil || got != 3 {
			t.Fatalf("BytesAvailable after pushback = %d, %v; want 3, nil", got, err)
		}
	})
	t.Run("buffered reader reports prefetched bytes", func(t *testing.T) {
		reader := bufio.NewReader(strings.NewReader("abc"))
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := reader.Peek(3); err != nil {
			t.Fatalf("prefetch reader bytes: %v", err)
		}
		if available, err := file.BytesAvailable(); err != nil || available != 3 {
			t.Fatalf("BytesAvailable initially = %d, %v; want 3, nil", available, err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if available, err := file.BytesAvailable(); err != nil || available != 2 {
			t.Fatalf("BytesAvailable after buffered read = %d, %v; want 2, nil", available, err)
		}
	})
	t.Run("unknown reader", func(t *testing.T) {
		reader := struct{ io.Reader }{Reader: strings.NewReader("x")}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		if got, err := file.BytesAvailable(); err != nil || got != -1 {
			t.Fatalf("BytesAvailable for unknown reader = %d, %v; want -1, nil", got, err)
		}
	})
	t.Run("unknown reader with pushed-back byte", func(t *testing.T) {
		reader := struct{ io.Reader }{Reader: strings.NewReader("x")}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'x' {
			t.Fatalf("Read = %d, %q, %v; want 1, x, nil", n, one[0], err)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatal(err)
		}
		if got, err := file.BytesAvailable(); err != nil || got != 1 {
			t.Fatalf("BytesAvailable with pushback and unknown reader = %d, %v; want 1, nil", got, err)
		}
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'x' {
			t.Fatalf("Read pushed-back byte = %d, %q, %v; want 1, x, nil", n, one[0], err)
		}
		if got, err := file.BytesAvailable(); err != nil || got != -1 {
			t.Fatalf("BytesAvailable after pushback consumed = %d, %v; want -1, nil", got, err)
		}
	})
	t.Run("EOF after read returns negative one", func(t *testing.T) {
		file, err := NewFile(strings.NewReader("x"), nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); err != nil || n != 1 {
			t.Fatalf("Read final byte = %d, %v; want 1, nil", n, err)
		}
		if got, err := file.BytesAvailable(); err != nil || got != 0 {
			t.Fatalf("BytesAvailable before EOF observation = %d, %v; want 0, nil", got, err)
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read EOF = %d, %v; want 0, EOF", n, err)
		}
		if got, err := file.BytesAvailable(); err != nil || got != -1 {
			t.Fatalf("BytesAvailable after EOF = %d, %v; want -1, nil", got, err)
		}
	})
	t.Run("closed and unreadable files reject query", func(t *testing.T) {
		file, err := NewFile(strings.NewReader("x"), nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
		if _, err := file.BytesAvailable(); err == nil {
			t.Fatal("BytesAvailable accepted a closed file")
		}
		writeOnly, err := NewFile(nil, &bytes.Buffer{}, nil, FileWriteOnly)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := writeOnly.BytesAvailable(); err == nil {
			t.Fatal("BytesAvailable accepted a write-only file")
		}
	})
}

type fileReadResult struct {
	data []byte
	err  error
}

type sequenceFileReader struct {
	results   []fileReadResult
	readCalls int
}

func (r *sequenceFileReader) Read(p []byte) (int, error) {
	r.readCalls++
	if len(r.results) == 0 {
		return 0, io.EOF
	}
	result := r.results[0]
	r.results = r.results[1:]
	return copy(p, result.data), result.err
}

type deferredErrorLenReader struct {
	data []byte
	err  error
	done bool
}

func (r *deferredErrorLenReader) Read(p []byte) (int, error) {
	if !r.done {
		r.done = true
		if len(r.data) == 0 {
			return 0, r.err
		}
		n := copy(p, r.data[:1])
		r.data = r.data[n:]
		return n, r.err
	}
	n := copy(p, r.data)
	r.data = r.data[n:]
	return n, nil
}

func (r *deferredErrorLenReader) Len() int { return len(r.data) }


type sharedDualAvailabilityBuffer struct {
	*bytes.Buffer
	unknownLen    bool
	bufferedExtra int
	writeLimit    int
	writeErr      error
}

func (b *sharedDualAvailabilityBuffer) Write(p []byte) (int, error) {
	n := len(p)
	if b.writeLimit > 0 && n > b.writeLimit {
		n = b.writeLimit
	}
	written, err := b.Buffer.Write(p[:n])
	if err != nil {
		return written, err
	}
	return written, b.writeErr
}

func (b *sharedDualAvailabilityBuffer) Len() int {
	if b.unknownLen {
		return -1
	}
	return b.Buffer.Len()
}

func (b *sharedDualAvailabilityBuffer) Buffered() int {
	return b.Buffer.Len() + b.bufferedExtra
}

func TestFileBytesAvailableSharedEndpointPartialWriteError(t *testing.T) {
	writeErr := errors.New("shared partial write failed after committing bytes")
	stream := &sharedDualAvailabilityBuffer{
		Buffer:     bytes.NewBufferString("old"),
		writeLimit: 2,
		writeErr:   writeErr,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var data [3]byte
	if n, err := file.Read(data[:]); n != 3 || err != nil || string(data[:]) != "old" {
		t.Fatalf("initial Read = %d, %q, %v; want 3, old, nil", n, data[:], err)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte before shared partial Write: %v", err)
	}

	if n, err := file.Write([]byte("new")); n != 2 || !errors.Is(err, writeErr) {
		t.Fatalf("partial Write = %d, %v; want 2 and original write error", n, err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 3 {
		t.Fatalf("BytesAvailable after partial Write error = %d, %v; want 1 pushed-back plus 2 committed bytes", available, err)
	}
	var written [3]byte
	if n, err := file.Read(written[:]); n != 3 || err != nil || string(written[:]) != "dne" {
		t.Fatalf("Read pushed-back byte and committed bytes = %d, %q, %v; want 3, dne, nil", n, written[:], err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 0 {
		t.Fatalf("BytesAvailable after consuming pushed-back and committed bytes = %d, %v; want 0 before EOF observation", available, err)
	}
	if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after committed bytes = %d, %v; want 0, EOF", n, err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != -1 {
		t.Fatalf("BytesAvailable after observing EOF = %d, %v; want -1", available, err)
	}
}

func TestFileBytesAvailableSharedEndpointLenAndBufferedAfterWrite(t *testing.T) {
	tests := []struct {
		name          string
		unknownLen    bool
		bufferedExtra int
		want          int64
	}{
		{name: "usable Len takes precedence", bufferedExtra: 5, want: 3},
		{name: "Buffered fallback when Len is unknown", unknownLen: true, want: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stream := &sharedDualAvailabilityBuffer{
				Buffer:        bytes.NewBufferString("old"),
				unknownLen:    tt.unknownLen,
				bufferedExtra: tt.bufferedExtra,
			}
			file, err := NewFile(stream, stream, nil, FileReadWrite)
			if err != nil {
				t.Fatal(err)
			}

			var data [3]byte
			if n, err := file.Read(data[:]); n != 3 || err != nil || string(data[:]) != "old" {
				t.Fatalf("initial Read = %d, %q, %v; want 3, old, nil", n, data[:], err)
			}
			if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
				t.Fatalf("Read at initial EOF = %d, %v; want 0, EOF", n, err)
			}
			if n, err := file.Write([]byte("new")); n != 3 || err != nil {
				t.Fatalf("Write after EOF = %d, %v; want 3, nil", n, err)
			}
			if available, err := file.BytesAvailable(); err != nil || available != tt.want {
				t.Fatalf("BytesAvailable after shared Write = %d, %v; want %d", available, err, tt.want)
			}
			if n, err := file.Read(data[:1]); n != 1 || err != nil || data[0] != 'n' {
				t.Fatalf("Read newly written byte = %d, %q, %v; want 1, n, nil", n, data[:1], err)
			}
			if available, err := file.BytesAvailable(); err != nil || available != 2 {
				t.Fatalf("BytesAvailable after consuming one written byte = %d, %v; want 2", available, err)
			}
		})
	}
}

type dualAvailabilityReader struct {
	*bytes.Reader
	lenValue      int
	bufferedValue int
}

func (r *dualAvailabilityReader) Len() int      { return r.lenValue }
func (r *dualAvailabilityReader) Buffered() int { return r.bufferedValue }

type dataAndErrorReader struct {
	data []byte
	err  error
	done bool
}

func (r *dataAndErrorReader) Read(p []byte) (int, error) {
	if r.done {
		return 0, nil
	}
	r.done = true
	n := copy(p, r.data)
	return n, r.err
}

func TestFileReadDefersErrorsUntilReturnedBytesAreConsumed(t *testing.T) {
	readErr := errors.New("one-shot reader failure")

	t.Run("data and non-EOF error", func(t *testing.T) {
		reader := &dataAndErrorReader{data: []byte("ab"), err: readErr}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		var data [2]byte
		if n, gotErr := file.Read(data[:]); n != 2 || gotErr != nil || string(data[:]) != "ab" {
			t.Fatalf("first Read = %d, %q, %v; want 2, ab, nil", n, data, gotErr)
		}
		if n, gotErr := file.Read(data[:]); n != 0 || !errors.Is(gotErr, readErr) {
			t.Fatalf("deferred Read = %d, %v; want preserved reader error", n, gotErr)
		}
	})

	t.Run("pushback precedes deferred error", func(t *testing.T) {
		reader := &dataAndErrorReader{data: []byte("a"), err: readErr}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, gotErr := file.Read(one[:]); n != 1 || gotErr != nil || one[0] != 'a' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], gotErr)
		}
		if available, gotErr := file.BytesAvailable(); gotErr != nil || available != 0 {
			t.Fatalf("BytesAvailable with deferred error and no pushback = %d, %v; want 0, nil", available, gotErr)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatal(err)
		}
		if n, gotErr := file.Read(nil); n != 0 || gotErr != nil {
			t.Fatalf("zero-length Read with pushback = %d, %v; want 0, nil", n, gotErr)
		}
		if available, gotErr := file.BytesAvailable(); gotErr != nil || available != 1 {
			t.Fatalf("BytesAvailable after zero-length Read = %d, %v; want 1, nil", available, gotErr)
		}
		if err := file.UnreadByte(); err == nil {
			t.Fatal("second UnreadByte with deferred reader error succeeded")
		}
		if available, gotErr := file.BytesAvailable(); gotErr != nil || available != 1 {
			t.Fatalf("BytesAvailable after rejected second UnreadByte = %d, %v; want 1, nil", available, gotErr)
		}
		var two [2]byte
		if n, gotErr := file.Read(two[:]); n != 1 || gotErr != nil || two[0] != 'a' {
			t.Fatalf("pushed-back Read into larger buffer = %d, %q, %v; want 1, a, nil", n, two[:n], gotErr)
		}
		if available, gotErr := file.BytesAvailable(); gotErr != nil || available != 0 {
			t.Fatalf("BytesAvailable after pushback consumed = %d, %v; want 0, nil before deferred error", available, gotErr)
		}
		if n, gotErr := file.Read(one[:]); n != 0 || !errors.Is(gotErr, readErr) {
			t.Fatalf("deferred Read after pushback = %d, %v; want preserved reader error", n, gotErr)
		}
	})

	t.Run("deferred error invalidates unread eligibility", func(t *testing.T) {
		file, err := NewFile(&dataAndErrorReader{data: []byte("a"), err: readErr}, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if n, err := file.Read(one[:]); n != 0 || !errors.Is(err, readErr) {
			t.Fatalf("deferred Read = %d, %v; want reader error", n, err)
		}
		if err := file.UnreadByte(); err == nil {
			t.Fatal("UnreadByte after deferred error succeeded; want no-byte-read state")
		}
	})

	t.Run("zero-length read preserves unread eligibility", func(t *testing.T) {
		file, err := NewFile(strings.NewReader("a"), nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if n, err := file.Read(nil); n != 0 || err != nil {
			t.Fatalf("zero-length Read = %d, %v; want 0, nil", n, err)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatalf("UnreadByte after zero-length Read: %v", err)
		}
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("Read pushed-back byte = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
	})

	t.Run("zero-byte reads invalidate unread eligibility", func(t *testing.T) {
		cases := []struct {
			name   string
			result fileReadResult
			wantErr error
		}{
			{name: "no progress"},
			{name: "reader error", result: fileReadResult{err: readErr}, wantErr: readErr},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				reader := &sequenceFileReader{results: []fileReadResult{
					{data: []byte("a")},
					tc.result,
				}}
				file, err := NewFile(reader, nil, nil, FileReadOnly)
				if err != nil {
					t.Fatal(err)
				}
				var one [1]byte
				if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
					t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
				}
				if n, err := file.Read(one[:]); n != 0 || !errors.Is(err, tc.wantErr) {
					t.Fatalf("zero-byte Read = %d, %v; want %v", n, err, tc.wantErr)
				}
				if err := file.UnreadByte(); err == nil {
					t.Fatal("UnreadByte after zero-byte read succeeded")
				}
			})
		}
	})

	t.Run("no-progress read after consuming pushback invalidates unread eligibility", func(t *testing.T) {
		reader := &sequenceFileReader{results: []fileReadResult{
			{data: []byte("a")},
			{},
			{},
		}}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatal(err)
		}
		var two [2]byte
		if n, err := file.Read(two[:]); n != 1 || err != nil || two[0] != 'a' {
			t.Fatalf("Read consuming pushback with no underlying progress = %d, %q, %v; want 1, a, nil", n, two[:], err)
		}
		if n, err := file.Read(one[:]); n != 0 || err != nil {
			t.Fatalf("subsequent no-progress Read = %d, %v; want 0, nil", n, err)
		}
		if err := file.UnreadByte(); err == nil {
			t.Fatal("UnreadByte after no-progress read succeeded")
		}
	})

	t.Run("pushback combines with data and deferred reader error", func(t *testing.T) {
		for _, tc := range []struct {
			name string
			result fileReadResult
			want string
		}{
			{name: "additional data", result: fileReadResult{data: []byte("bc"), err: readErr}, want: "abc"},
			{name: "error without additional data", result: fileReadResult{err: readErr}, want: "a"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				reader := &sequenceFileReader{results: []fileReadResult{
					{data: []byte("a")},
					tc.result,
				}}
				file, err := NewFile(reader, nil, nil, FileReadOnly)
				if err != nil {
					t.Fatal(err)
				}
				var one [1]byte
				if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
					t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
				}
				if err := file.UnreadByte(); err != nil {
					t.Fatal(err)
				}
				var data [3]byte
				n, gotErr := file.Read(data[:])
				if n != len(tc.want) || gotErr != nil || string(data[:n]) != tc.want {
					t.Fatalf("Read with pushback and deferred error = %d, %q, %v; want %d, %q, nil", n, data[:n], gotErr, len(tc.want), tc.want)
				}
				if n, gotErr := file.Read(one[:]); n != 0 || !errors.Is(gotErr, readErr) {
					t.Fatalf("deferred error after returned bytes = %d, %v; want preserved reader error", n, gotErr)
				}
			})
		}
	})

	t.Run("repeated pushback preserves deferred EOF", func(t *testing.T) {
		file, err := NewFile(&dataAndErrorReader{data: []byte("x"), err: io.EOF}, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, gotErr := file.Read(one[:]); n != 1 || gotErr != nil || one[0] != 'x' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, x, nil", n, one[0], gotErr)
		}
		for attempt := 1; attempt <= 2; attempt++ {
			if err := file.UnreadByte(); err != nil {
				t.Fatalf("UnreadByte attempt %d: %v", attempt, err)
			}
			var two [2]byte
			if n, gotErr := file.Read(two[:]); n != 1 || gotErr != nil || two[0] != 'x' {
				t.Fatalf("Read after pushback attempt %d = %d, %q, %v; want 1, x, nil", attempt, n, two[:n], gotErr)
			}
		}
		if n, gotErr := file.Read(one[:]); n != 0 || gotErr != io.EOF {
			t.Fatalf("deferred EOF after repeated pushback = %d, %v; want 0, EOF", n, gotErr)
		}
	})

	t.Run("observed EOF remains stable without another host read", func(t *testing.T) {
		reader := &sequenceFileReader{results: []fileReadResult{
			{err: io.EOF},
			{data: []byte("unexpected")},
		}}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		var data [16]byte
		if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
			t.Fatalf("first Read = %d, %q, %v; want 0, EOF", n, data[:n], err)
		}
		if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
			t.Fatalf("second Read = %d, %q, %v; want stable 0, EOF", n, data[:n], err)
		}
		if len(reader.results) != 1 {
			t.Fatalf("remaining scripted host reads = %d, want 1 (must not read after EOF)", len(reader.results))
		}
	})

	t.Run("data and EOF marks stream exhausted", func(t *testing.T) {
		reader := &dataAndErrorReader{data: []byte("x"), err: io.EOF}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, gotErr := file.Read(one[:]); n != 1 || gotErr != nil || one[0] != 'x' {
			t.Fatalf("Read final byte = %d, %q, %v; want 1, x, nil", n, one[0], gotErr)
		}
		if available, gotErr := file.BytesAvailable(); gotErr != nil || available != -1 {
			t.Fatalf("BytesAvailable after data+EOF = %d, %v; want -1, nil", available, gotErr)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatal(err)
		}
		if err := file.UnreadByte(); err == nil {
			t.Fatal("second UnreadByte with deferred EOF succeeded")
		}
		if available, gotErr := file.BytesAvailable(); gotErr != nil || available != 1 {
			t.Fatalf("BytesAvailable after rejected second UnreadByte = %d, %v; want 1, nil", available, gotErr)
		}
		var two [2]byte
		if n, gotErr := file.Read(two[:]); n != 1 || gotErr != nil || two[0] != 'x' {
			t.Fatalf("Read pushed-back final byte into larger buffer = %d, %q, %v; want 1, x, nil", n, two[:n], gotErr)
		}
		if n, gotErr := file.Read(one[:]); n != 0 || gotErr != io.EOF {
			t.Fatalf("deferred EOF = %d, %v; want 0, EOF", n, gotErr)
		}
	})
}

type transientDiscardReader struct {
	reader          *bufio.Reader
	discardErr      error
	discardPartial  int
	discardCalls    int
}

func (r *transientDiscardReader) Read(p []byte) (int, error) {
	return r.reader.Read(p)
}

func (r *transientDiscardReader) Buffered() int {
	return r.reader.Buffered()
}

func (r *transientDiscardReader) Discard(n int) (int, error) {
	r.discardCalls++
	if r.discardCalls == 1 {
		if r.discardPartial > 0 {
			discarded, _ := r.reader.Discard(r.discardPartial)
			return discarded, r.discardErr
		}
		return 0, r.discardErr
	}
	return r.reader.Discard(n)
}

type failingDiscardReader struct {
	io.Reader
	discardN     int
	discardErr   error
	discardCalls int
}

func (r *failingDiscardReader) Buffered() int {
	return 1
}

type negativeBufferedDiscardReader struct {
	*failingDiscardReader
}

func (r *negativeBufferedDiscardReader) Buffered() int {
	return -1
}

type zeroBufferedDiscardReader struct {
	*failingDiscardReader
}

func (r *zeroBufferedDiscardReader) Buffered() int {
	return 0
}

func (r *failingDiscardReader) Discard(n int) (int, error) {
	r.discardCalls++
	return r.discardN, r.discardErr
}

type flushTestWriter struct {
	bytes.Buffer
	flushErr error
	flushes  int
	events   *[]string
}

func (w *flushTestWriter) Flush() error {
	w.flushes++
	if w.events != nil {
		*w.events = append(*w.events, "flush")
	}
	return w.flushErr
}

type noProgressAfterFirstByteReader struct {
	read bool
}

func (r *noProgressAfterFirstByteReader) Read(p []byte) (int, error) {
	if !r.read {
		r.read = true
		p[0] = 'x'
		return 1, nil
	}
	return 0, nil
}

type partialWriteSharedStream struct {
	data []byte
	writeErr error
	writeLimit int
}

func (s *partialWriteSharedStream) Read(p []byte) (int, error) {
	if len(s.data) == 0 { return 0, io.EOF }
	n := copy(p, s.data)
	s.data = s.data[n:]
	if len(s.data) == 0 { return n, io.EOF }
	return n, nil
}

func (s *partialWriteSharedStream) Write(p []byte) (int, error) {
	n := len(p)
	if s.writeLimit >= 0 && n > s.writeLimit { n = s.writeLimit }
	s.data = append(s.data, p[:n]...)
	return n, s.writeErr
}

func (s *partialWriteSharedStream) Len() int { return len(s.data) }

func TestFileFlushChecksAccessAndPropagatesWriterErrors(t *testing.T) {
	t.Run("flush-capable writer", func(t *testing.T) {
		writer := &flushTestWriter{}
		file, err := NewFile(nil, writer, nil, FileWriteOnly)
		if err != nil {
			t.Fatal(err)
		}
		if err := file.Flush(); err != nil {
			t.Fatalf("Flush: %v", err)
		}
		if writer.flushes != 1 {
			t.Fatalf("flush count = %d, want 1", writer.flushes)
		}
	})

	t.Run("input flush discards wrapper pushback", func(t *testing.T) {
		file, err := NewFile(strings.NewReader("ab"), nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatal(err)
		}
		if err := file.Flush(); err != nil {
			t.Fatalf("Flush: %v", err)
		}
		if file.IsClosed() {
			t.Fatal("input Flush closed the file; flushfile must leave ordinary input files open")
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after flush = %d, %q, %v; want 0, EOF after draining input", n, one[0], err)
		}
	})

	t.Run("repeated input flush after observed EOF does not read host again", func(t *testing.T) {
		reader := &sequenceFileReader{results: []fileReadResult{
			{err: io.EOF},
			{data: []byte("unexpected")},
		}}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("initial Read = %d, %v; want 0, EOF", n, err)
		}
		for attempt := 1; attempt <= 2; attempt++ {
			if err := file.Flush(); err != nil {
				t.Fatalf("Flush attempt %d: %v", attempt, err)
			}
			if available, err := file.BytesAvailable(); err != nil || available != -1 {
				t.Fatalf("BytesAvailable after Flush attempt %d = %d, %v; want -1, nil", attempt, available, err)
			}
		}
		if file.IsClosed() {
			t.Fatal("input Flush closed the file after EOF")
		}
		if len(reader.results) != 1 {
			t.Fatalf("remaining scripted host reads = %d, want 1 (Flush must not read after EOF)", len(reader.results))
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after repeated Flush = %d, %v; want stable EOF", n, err)
		}
	})

	t.Run("input flush drains all remaining data", func(t *testing.T) {
		file, err := NewFile(strings.NewReader("remaining input"), nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		if err := file.Flush(); err != nil {
			t.Fatalf("Flush: %v", err)
		}
		if file.IsClosed() {
			t.Fatal("Flush closed the input file")
		}
		var data [1]byte
		if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after input Flush = %d, %v; want EOF", n, err)
		}
	})

	t.Run("one-shot EOF remains observable after flush", func(t *testing.T) {
		file, err := NewFile(&dataAndErrorReader{data: []byte("x"), err: io.EOF}, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		if err := file.Flush(); err != nil {
			t.Fatalf("Flush: %v", err)
		}
		if file.IsClosed() {
			t.Fatal("Flush closed the ordinary input file")
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after one-shot EOF flush = %d, %v; want 0, EOF", n, err)
		}
	})

	t.Run("failed input discard preserves wrapper pushback", func(t *testing.T) {
		discardErr := errors.New("discard failed")
		cases := []struct {
			name             string
			discardN         int
			discardErr       error
			wantErr          error
			wantInvalidCount bool
		}{
			{name: "discard error", discardErr: discardErr, wantErr: discardErr},
			{name: "partial discard", discardN: 0, wantErr: io.ErrUnexpectedEOF},
			{name: "negative discard count", discardN: -1, wantInvalidCount: true},
			{name: "oversized discard count", discardN: 2, wantInvalidCount: true},
			{name: "invalid count and discard error", discardN: -1, discardErr: discardErr, wantInvalidCount: true, wantErr: discardErr},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				reader := &failingDiscardReader{
					Reader:     strings.NewReader("ab"),
					discardN:   tc.discardN,
					discardErr: tc.discardErr,
				}
				file, err := NewFile(reader, nil, nil, FileReadOnly)
				if err != nil {
					t.Fatal(err)
				}
				var one [1]byte
				if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
					t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
				}
				if err := file.UnreadByte(); err != nil {
					t.Fatal(err)
				}
				flushErr := file.Flush()
				if tc.wantErr != nil && !errors.Is(flushErr, tc.wantErr) {
					t.Fatalf("Flush error = %v, want %v", flushErr, tc.wantErr)
				}
				if tc.wantErr == nil && flushErr == nil {
					t.Fatal("Flush unexpectedly succeeded")
				}
				if tc.wantInvalidCount && (flushErr == nil || !strings.Contains(flushErr.Error(), "invalid count")) {
					t.Fatalf("Flush error = %v, want invalid discard count", flushErr)
				}
				if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
					t.Fatalf("Read after failed Flush = %d, %q, %v; want preserved byte a", n, one[0], err)
				}
			})
		}
	})

	t.Run("data with non-EOF error preserves pushback and permits retry", func(t *testing.T) {
		readErr := errors.New("flush drain interrupted after data")
		reader := &sequenceFileReader{results: []fileReadResult{
			{data: []byte("a")},
			{data: []byte("discarded"), err: readErr},
			{err: io.EOF},
		}}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatal(err)
		}
		if err := file.Flush(); !errors.Is(err, readErr) {
			t.Fatalf("first Flush = %v; want %v", err, readErr)
		}
		if !file.hasPending || file.pendingByte != 'a' || file.eof {
			t.Fatalf("state after failed Flush: pending=%v byte=%q eof=%v; want preserved pushback and no EOF",
				file.hasPending, file.pendingByte, file.eof)
		}
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("Read preserved pushback = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if err := file.Flush(); err != nil {
			t.Fatalf("retry Flush: %v", err)
		}
		if !file.eof || file.hasPending || file.canUnread {
			t.Fatalf("state after retry: eof=%v pending=%v canUnread=%v; want stable EOF", file.eof, file.hasPending, file.canUnread)
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after retry Flush = %d, %v; want EOF", n, err)
		}
	})

	t.Run("zero Buffered count skips Discard and drains underlying input", func(t *testing.T) {
		base := &failingDiscardReader{Reader: strings.NewReader("remaining"), discardN: 0}
		reader := &zeroBufferedDiscardReader{failingDiscardReader: base}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		if err := file.Flush(); err != nil {
			t.Fatalf("Flush: %v", err)
		}
		if base.discardCalls != 0 {
			t.Fatalf("Discard calls = %d, want 0 for empty buffer", base.discardCalls)
		}
		if !file.eof || file.hasPending || file.canUnread {
			t.Fatalf("state after Flush: eof=%v pending=%v canUnread=%v; want stable EOF", file.eof, file.hasPending, file.canUnread)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after Flush = %d, %v; want stable EOF", n, err)
		}
	})

	t.Run("negative Buffered count is rejected without consuming input or pushback", func(t *testing.T) {
		base := &failingDiscardReader{Reader: strings.NewReader("ab"), discardN: 1}
		reader := &negativeBufferedDiscardReader{failingDiscardReader: base}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatal(err)
		}
		flushErr := file.Flush()
		if flushErr == nil || !strings.Contains(flushErr.Error(), "invalid buffered count") {
			t.Fatalf("Flush error = %v, want invalid buffered count", flushErr)
		}
		if base.discardCalls != 0 {
			t.Fatalf("Discard calls = %d, want 0", base.discardCalls)
		}
		if !file.hasPending || file.pendingByte != 'a' || file.eof {
			t.Fatalf("state after rejected Buffered count: pending=%v byte=%q eof=%v; want preserved pushback and no EOF",
				file.hasPending, file.pendingByte, file.eof)
		}
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("Read after failed Flush = %d, %q, %v; want preserved byte a", n, one[0], err)
		}
	})

	t.Run("partial buffered discard with error preserves pushback and retries", func(t *testing.T) {
		discardErr := errors.New("partial buffered discard failed")
		reader := &transientDiscardReader{
			reader:         bufio.NewReader(strings.NewReader("remaining")),
			discardErr:     discardErr,
			discardPartial: 2,
		}
		if _, err := reader.reader.Peek(1); err != nil {
			t.Fatal(err)
		}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'r' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, r, nil", n, one[0], err)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatalf("UnreadByte: %v", err)
		}
		if err := file.Flush(); !errors.Is(err, discardErr) {
			t.Fatalf("first Flush = %v; want %v", err, discardErr)
		}
		if reader.discardCalls != 1 || reader.Buffered() != len("aining") {
			t.Fatalf("after partial discard: calls=%d buffered=%d; want 1, %d",
				reader.discardCalls, reader.Buffered(), len("aining"))
		}
		if !file.hasPending || file.pendingByte != 'r' || file.eof {
			t.Fatalf("wrapper state after partial discard: pending=%v byte=%q eof=%v; want pushed-back r and no EOF",
				file.hasPending, file.pendingByte, file.eof)
		}
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'r' {
			t.Fatalf("Read preserved pushback = %d, %q, %v; want 1, r, nil", n, one[0], err)
		}
		if err := file.Flush(); err != nil {
			t.Fatalf("retry Flush: %v", err)
		}
		if reader.discardCalls != 2 || reader.Buffered() != 0 || !file.eof || file.hasPending || file.canUnread {
			t.Fatalf("after retry: calls=%d buffered=%d eof=%v pending=%v canUnread=%v; want drained EOF",
				reader.discardCalls, reader.Buffered(), file.eof, file.hasPending, file.canUnread)
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after retry Flush = %d, %v; want EOF", n, err)
		}
	})

	t.Run("complete buffered discard with error preserves pushback and retries", func(t *testing.T) {
		discardErr := errors.New("complete buffered discard reported an error")
		reader := &transientDiscardReader{
			reader:         bufio.NewReader(strings.NewReader("remaining")),
			discardErr:     discardErr,
			discardPartial: len("remaining"),
		}
		if _, err := reader.reader.Peek(1); err != nil {
			t.Fatal(err)
		}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'r' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, r, nil", n, one[0], err)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatalf("UnreadByte: %v", err)
		}
		if err := file.Flush(); !errors.Is(err, discardErr) {
			t.Fatalf("first Flush = %v; want %v", err, discardErr)
		}
		if reader.discardCalls != 1 || reader.Buffered() != 0 {
			t.Fatalf("after complete discard: calls=%d buffered=%d; want 1, 0", reader.discardCalls, reader.Buffered())
		}
		if !file.hasPending || file.pendingByte != 'r' || file.eof {
			t.Fatalf("wrapper state after complete discard: pending=%v byte=%q eof=%v; want pushed-back r and no EOF",
				file.hasPending, file.pendingByte, file.eof)
		}
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'r' {
			t.Fatalf("Read preserved pushback = %d, %q, %v; want 1, r, nil", n, one[0], err)
		}
		if err := file.Flush(); err != nil {
			t.Fatalf("retry Flush after complete discard: %v", err)
		}
		if reader.discardCalls != 1 || reader.Buffered() != 0 || !file.eof || file.hasPending || file.canUnread {
			t.Fatalf("after retry: calls=%d buffered=%d eof=%v pending=%v canUnread=%v; want stable drained EOF",
				reader.discardCalls, reader.Buffered(), file.eof, file.hasPending, file.canUnread)
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after retry Flush = %d, %v; want EOF", n, err)
		}
	})

	t.Run("short buffered discard without error preserves pushback and retries", func(t *testing.T) {
		reader := &transientDiscardReader{
			reader:         bufio.NewReader(strings.NewReader("remaining")),
			discardPartial: 2,
		}
		if _, err := reader.reader.Peek(1); err != nil {
			t.Fatal(err)
		}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'r' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, r, nil", n, one[0], err)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatalf("UnreadByte: %v", err)
		}
		if err := file.Flush(); err != io.ErrUnexpectedEOF {
			t.Fatalf("first Flush = %v; want %v", err, io.ErrUnexpectedEOF)
		}
		if reader.discardCalls != 1 || reader.Buffered() != len("aining") {
			t.Fatalf("after short discard: calls=%d buffered=%d; want 1, %d",
				reader.discardCalls, reader.Buffered(), len("aining"))
		}
		if !file.hasPending || file.pendingByte != 'r' || file.eof {
			t.Fatalf("state after short discard: pending=%v byte=%q eof=%v; want pushed-back r and no EOF",
				file.hasPending, file.pendingByte, file.eof)
		}
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'r' {
			t.Fatalf("Read preserved pushback = %d, %q, %v; want 1, r, nil", n, one[0], err)
		}
		if err := file.Flush(); err != nil {
			t.Fatalf("retry Flush: %v", err)
		}
		if reader.discardCalls != 2 || reader.Buffered() != 0 || !file.eof || file.hasPending || file.canUnread {
			t.Fatalf("after retry: calls=%d buffered=%d eof=%v pending=%v canUnread=%v; want drained EOF",
				reader.discardCalls, reader.Buffered(), file.eof, file.hasPending, file.canUnread)
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after retry Flush = %d, %v; want EOF", n, err)
		}
	})

	t.Run("zero-progress buffered discard without error preserves pushback and retries", func(t *testing.T) {
		reader := &transientDiscardReader{
			reader: bufio.NewReader(strings.NewReader("remaining")),
		}
		if _, err := reader.reader.Peek(1); err != nil {
			t.Fatal(err)
		}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'r' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, r, nil", n, one[0], err)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatalf("UnreadByte: %v", err)
		}
		if err := file.Flush(); err != io.ErrUnexpectedEOF {
			t.Fatalf("first Flush = %v; want %v", err, io.ErrUnexpectedEOF)
		}
		if reader.discardCalls != 1 || reader.Buffered() != len("emaining") {
			t.Fatalf("after zero-progress discard: calls=%d buffered=%d; want 1, %d",
				reader.discardCalls, reader.Buffered(), len("emaining"))
		}
		if !file.hasPending || file.pendingByte != 'r' || file.eof {
			t.Fatalf("state after zero-progress discard: pending=%v byte=%q eof=%v; want pushed-back r and no EOF",
				file.hasPending, file.pendingByte, file.eof)
		}
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'r' {
			t.Fatalf("Read preserved pushback = %d, %q, %v; want 1, r, nil", n, one[0], err)
		}
		if err := file.Flush(); err != nil {
			t.Fatalf("retry Flush after zero-progress discard: %v", err)
		}
		if reader.discardCalls != 2 || reader.Buffered() != 0 || !file.eof || file.hasPending || file.canUnread {
			t.Fatalf("after retry: calls=%d buffered=%d eof=%v pending=%v canUnread=%v; want drained EOF",
				reader.discardCalls, reader.Buffered(), file.eof, file.hasPending, file.canUnread)
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after retry Flush = %d, %v; want EOF", n, err)
		}
	})

	t.Run("input flush discards pushback but preserves deferred errors", func(t *testing.T) {
		readErr := errors.New("deferred read failure")
		cases := []struct {
			name string
			err  error
		}{
			{name: "non-EOF error", err: readErr},
			{name: "EOF", err: io.EOF},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				file, err := NewFile(&dataAndErrorReader{data: []byte("x"), err: tc.err}, nil, nil, FileReadOnly)
				if err != nil {
					t.Fatal(err)
				}
				var one [1]byte
				if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'x' {
					t.Fatalf("initial Read = %d, %q, %v; want 1, x, nil", n, one[0], err)
				}
				if err := file.UnreadByte(); err != nil {
					t.Fatal(err)
				}
				flushErr := file.Flush()
				if tc.err == io.EOF {
					if flushErr != nil {
						t.Fatalf("Flush with deferred EOF: %v", flushErr)
					}
					if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
						t.Fatalf("Read after Flush = %d, %v; want deferred EOF", n, err)
					}
					return
				}
				if !errors.Is(flushErr, tc.err) {
					t.Fatalf("Flush error = %v, want deferred %v", flushErr, tc.err)
				}
				if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'x' {
					t.Fatalf("Read after failed Flush = %d, %q, %v; want preserved pushback x", n, one[0], err)
				}
				if n, err := file.Read(one[:]); n != 0 || !errors.Is(err, tc.err) {
					t.Fatalf("Read after preserved pushback = %d, %v; want deferred %v", n, err, tc.err)
				}
			})
		}
	})

	t.Run("read-write file flushes output and discards input", func(t *testing.T) {
		reader := bufio.NewReader(strings.NewReader("abc"))
		if _, err := reader.Peek(2); err != nil {
			t.Fatal(err)
		}
		writer := &flushTestWriter{}
		file, err := NewFile(reader, writer, nil, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		if err := file.Flush(); err != nil {
			t.Fatalf("Flush: %v", err)
		}
		if writer.flushes != 1 {
			t.Fatalf("writer flush count = %d, want 1", writer.flushes)
		}
		if file.IsClosed() {
			t.Fatal("ReadWrite Flush closed the file; flushfile must leave it open")
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after Flush = %d, %q, %v; want 0, EOF", n, one[0], err)
		}
	})

	t.Run("shared read-write flush drains bytes appended through writer", func(t *testing.T) {
		stream := &bytes.Buffer{}
		stream.WriteString("input")
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil { t.Fatal(err) }
		if n, err := file.Write([]byte("output")); n != len("output") || err != nil {
			t.Fatalf("Write shared output = %d, %v; want %d, nil", n, err, len("output"))
		}
		if available, err := file.BytesAvailable(); err != nil || available != int64(len("inputoutput")) {
			t.Fatalf("BytesAvailable before Flush = %d, %v; want %d", available, err, len("inputoutput"))
		}
		if err := file.Flush(); err != nil { t.Fatalf("Flush shared ReadWrite endpoint: %v", err) }
		if stream.Len() != 0 {
			t.Fatalf("shared stream remaining bytes = %d, want 0 after input drain", stream.Len())
		}
		if file.IsClosed() { t.Fatal("shared ReadWrite Flush closed the file") }
		if available, err := file.BytesAvailable(); err != nil || available != -1 {
			t.Fatalf("BytesAvailable after Flush = %d, %v; want -1", available, err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after shared Flush = %d, %v; want EOF", n, err)
		}
	})

	t.Run("shared output Flush commits bytes before input drain", func(t *testing.T) {
		stream := &sharedFlushAppendStream{
			readable: []byte("input"),
			staged:   []byte("output"),
		}
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		if err := file.Flush(); err != nil {
			t.Fatalf("Flush shared endpoint: %v", err)
		}
		if stream.flushes != 1 {
			t.Fatalf("endpoint Flush count = %d, want 1", stream.flushes)
		}
		if len(stream.readable) != 0 || len(stream.staged) != 0 {
			t.Fatalf("remaining readable/staged bytes = %q/%q; want both empty", stream.readable, stream.staged)
		}
		if file.IsClosed() {
			t.Fatal("Flush closed the shared ReadWrite file")
		}
		if available, err := file.BytesAvailable(); err != nil || available != -1 {
			t.Fatalf("BytesAvailable after Flush = %d, %v; want -1, nil", available, err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after Flush = %d, %v; want stable EOF", n, err)
		}
	})

	t.Run("shared no-progress preserves pushback across deferred EOF", func(t *testing.T) {
		stream := &sharedFlushAppendStream{readable: []byte("a"), eofWithData: true}
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil { t.Fatal(err) }
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' { t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err) }
		if !file.eof || file.pendingErr != io.EOF { t.Fatalf("initial state: eof=%v pendingErr=%v; want deferred EOF", file.eof, file.pendingErr) }
		if err := file.UnreadByte(); err != nil { t.Fatal(err) }
		stream.staged = []byte("b")
		stream.emptyReads = 100
		if err := file.Flush(); !errors.Is(err, io.ErrNoProgress) { t.Fatalf("first Flush = %v; want io.ErrNoProgress", err) }
		if !file.hasPending || file.pendingByte != 'a' || !file.canUnread || file.eof || file.pendingErr != nil || !file.coalescePending {
			t.Fatalf("state after interrupted Flush: pending=%v byte=%q canUnread=%v eof=%v pendingErr=%v coalesce=%v; want preserved pushback and reopened EOF", file.hasPending, file.pendingByte, file.canUnread, file.eof, file.pendingErr, file.coalescePending)
		}
		stream.emptyReads = 0
		if err := file.Flush(); err != nil { t.Fatalf("retry Flush: %v", err) }
		if file.hasPending || file.canUnread || !file.eof || file.pendingErr != io.EOF || file.IsClosed() {
			t.Fatalf("state after retry: pending=%v canUnread=%v eof=%v pendingErr=%v closed=%v; want cleared pushback, stable EOF, open file", file.hasPending, file.canUnread, file.eof, file.pendingErr, file.IsClosed())
		}
	})

		t.Run("shared Flush defers non-EOF read error before published bytes", func(t *testing.T) {
		readErr := errors.New("shared deferred read failure")
		stream := &sharedFlushAppendStream{readable: []byte("a"), readErr: readErr}
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil { t.Fatal(err) }
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' { t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err) }
		if file.pendingErr != readErr { t.Fatalf("deferred error = %v; want original read error", file.pendingErr) }
		if err := file.UnreadByte(); err != nil { t.Fatal(err) }
		if n, err := file.Write([]byte("b")); n != 1 || err != nil { t.Fatalf("Write appended byte = %d, %v; want 1, nil", n, err) }
		if err := file.Flush(); !errors.Is(err, readErr) { t.Fatalf("Flush = %v; want deferred read error", err) }
		if stream.flushes != 1 || string(stream.readable) != "b" || len(stream.staged) != 0 { t.Fatalf("after interrupted Flush: flushes=%d readable=%q staged=%q", stream.flushes, stream.readable, stream.staged) }
		if !file.hasPending || file.pendingByte != 'a' || file.canUnread || file.pendingErr != readErr || file.IsClosed() { t.Fatalf("state after interrupted Flush: pending=%v byte=%q canUnread=%v pendingErr=%v closed=%v; want retained pushback, revoked unread eligibility, deferred error, open file", file.hasPending, file.pendingByte, file.canUnread, file.pendingErr, file.IsClosed()) }
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' { t.Fatalf("Read pushback before deferred error = %d, %q, %v; want 1, a, nil", n, one[0], err) }
		if n, err := file.Read(one[:]); n != 0 || !errors.Is(err, readErr) { t.Fatalf("Read deferred error = %d, %v; want original read error", n, err) }
		if err := file.Flush(); err != nil { t.Fatalf("retry Flush after error delivery: %v", err) }
		if len(stream.readable) != 0 || !file.eof || file.pendingErr != io.EOF || file.hasPending || file.IsClosed() { t.Fatalf("state after retry: readable=%q eof=%v pendingErr=%v pending=%v closed=%v; want drained input, stable EOF, no pushback, open file", stream.readable, file.eof, file.pendingErr, file.hasPending, file.IsClosed()) }
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF { t.Fatalf("Read after retry Flush = %d, %v; want EOF", n, err) }
	})

t.Run("shared input no-progress Flush can be retried after output publication", func(t *testing.T) {
		stream := &sharedFlushAppendStream{
			readable:   []byte("input"),
			staged:     []byte("output"),
			emptyReads: 100,
		}
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		if err := file.Flush(); !errors.Is(err, io.ErrNoProgress) {
			t.Fatalf("first Flush error = %v; want io.ErrNoProgress", err)
		}
		if stream.flushes != 1 || len(stream.readable) != len("inputoutput") || len(stream.staged) != 0 {
			t.Fatalf("after interrupted Flush: flushes=%d readable=%q staged=%q", stream.flushes, stream.readable, stream.staged)
		}
		if file.IsClosed() {
			t.Fatal("interrupted Flush closed the shared file")
		}
		stream.emptyReads = 0
		if err := file.Flush(); err != nil {
			t.Fatalf("retry Flush after no-progress: %v", err)
		}
		if stream.flushes != 2 || len(stream.readable) != 0 || len(stream.staged) != 0 {
			t.Fatalf("after retry: flushes=%d readable=%q staged=%q; want two flushes and drained input", stream.flushes, stream.readable, stream.staged)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after retry Flush = %d, %v; want EOF", n, err)
		}
	})

	t.Run("shared output Flush error preserves newly readable input", func(t *testing.T) {
		flushErr := errors.New("shared output flush failed after publish")
		stream := &sharedFlushAppendStream{
			readable: []byte("input"),
			staged:   []byte("output"),
			flushErr: flushErr,
		}
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		if err := file.Flush(); !errors.Is(err, flushErr) {
			t.Fatalf("Flush error = %v, want %v", err, flushErr)
		}
		if stream.flushes != 1 || stream.readCalls != 0 {
			t.Fatalf("endpoint flushes = %d, reads = %d; want 1, 0 (output failure must short-circuit input drain)", stream.flushes, stream.readCalls)
		}
		if string(stream.readable) != "inputoutput" || len(stream.staged) != 0 {
			t.Fatalf("readable/staged bytes = %q/%q; want inputoutput/empty", stream.readable, stream.staged)
		}
		if file.IsClosed() {
			t.Fatal("failed Flush closed the shared ReadWrite file")
		}
		var got [11]byte
		if n, err := file.Read(got[:]); n != len("inputoutput") || err != nil || string(got[:n]) != "inputoutput" {
			t.Fatalf("Read after failed Flush = %d, %q, %v; want all published inputoutput bytes", n, got[:n], err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after published bytes = %d, %v; want EOF", n, err)
		}
	})

	t.Run("shared write after Flush reopens readable endpoint", func(t *testing.T) {
		stream := &bytes.Buffer{}
		stream.WriteString("discard")
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil { t.Fatal(err) }
		if err := file.Flush(); err != nil { t.Fatalf("initial Flush: %v", err) }
		var one [4]byte
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after initial Flush = %d, %v; want EOF", n, err)
		}
		if n, err := file.Write([]byte("next")); n != 4 || err != nil {
			t.Fatalf("Write after Flush = %d, %v; want 4, nil", n, err)
		}
		if available, err := file.BytesAvailable(); err != nil || available != 4 {
			t.Fatalf("BytesAvailable after shared append = %d, %v; want 4", available, err)
		}
		if n, err := file.Read(one[:]); n != 4 || err != nil || string(one[:]) != "next" {
			t.Fatalf("Read appended data = %d, %q, %v; want 4, next, nil", n, one[:n], err)
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after appended data = %d, %v; want EOF", n, err)
		}
	})

	t.Run("repeated input Flush remains stable at EOF", func(t *testing.T) {
		reader := &sequenceFileReader{results: []fileReadResult{{data: []byte("drain")}, {err: io.EOF}, {data: []byte("must not be read")}}}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil { t.Fatal(err) }
		for attempt := 1; attempt <= 3; attempt++ {
			if err := file.Flush(); err != nil { t.Fatalf("Flush attempt %d: %v", attempt, err) }
		}
		if len(reader.results) != 1 {
			t.Fatalf("remaining scripted reads = %d, want 1 (repeated Flush must not read past EOF)", len(reader.results))
		}
		if available, err := file.BytesAvailable(); err != nil || available != -1 {
			t.Fatalf("BytesAvailable after repeated Flush = %d, %v; want -1", available, err)
		}
	})

	t.Run("partial shared write error still exposes appended bytes after EOF", func(t *testing.T) {
		writeErr := errors.New("partial shared write failed")
		stream := &partialWriteSharedStream{data: []byte("old"), writeErr: writeErr, writeLimit: 2}
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil { t.Fatal(err) }
		var data [4]byte
		if n, err := file.Read(data[:]); n != 3 || err != nil || string(data[:n]) != "old" {
			t.Fatalf("initial Read = %d, %q, %v; want 3, old, nil", n, data[:n], err)
		}
		if n, err := file.Read(data[:]); n != 0 || err != io.EOF { t.Fatalf("initial EOF = %d, %v; want EOF", n, err) }
		if n, err := file.Write([]byte("new")); n != 2 || !errors.Is(err, writeErr) {
			t.Fatalf("partial Write = %d, %v; want 2 and writer error", n, err)
		}
		if available, err := file.BytesAvailable(); err != nil || available != 2 {
			t.Fatalf("BytesAvailable after partial shared write = %d, %v; want 2", available, err)
		}
		if n, err := file.Read(data[:]); n != 2 || err != nil || string(data[:n]) != "ne" {
			t.Fatalf("Read partial appended data = %d, %q, %v; want 2, ne, nil", n, data[:n], err)
		}
		if n, err := file.Read(data[:]); n != 0 || err != io.EOF { t.Fatalf("EOF after partial append = %d, %v; want EOF", n, err) }
	})

	t.Run("shared short write after EOF recovers by retrying unwritten suffix", func(t *testing.T) {
		stream := &partialWriteSharedStream{data: []byte("old"), writeLimit: 2}
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		var data [8]byte
		if n, err := file.Read(data[:]); n != 3 || err != nil || string(data[:n]) != "old" {
			t.Fatalf("initial Read = %d, %q, %v; want 3, old, nil", n, data[:n], err)
		}
		if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
			t.Fatalf("initial EOF = %d, %v; want EOF", n, err)
		}
		if n, err := file.Write([]byte("new")); n != 2 || !errors.Is(err, io.ErrShortWrite) {
			t.Fatalf("short Write = %d, %v; want 2 and io.ErrShortWrite", n, err)
		}
		if available, err := file.BytesAvailable(); err != nil || available != 2 {
			t.Fatalf("BytesAvailable after short Write = %d, %v; want 2", available, err)
		}
		stream.writeLimit = 8
		if n, err := file.Write([]byte("w")); n != 1 || err != nil {
			t.Fatalf("retry Write of unwritten suffix = %d, %v; want 1, nil", n, err)
		}
		if available, err := file.BytesAvailable(); err != nil || available != 3 {
			t.Fatalf("BytesAvailable after retry = %d, %v; want 3", available, err)
		}
		if n, err := file.Read(data[:]); n != 3 || err != nil || string(data[:n]) != "new" {
			t.Fatalf("Read appended bytes = %d, %q, %v; want 3, new, nil", n, data[:n], err)
		}
		if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
			t.Fatalf("EOF after retry data = %d, %v; want EOF", n, err)
		}
	})

	t.Run("shared partial write error recovers after accepted prefix reaches EOF", func(t *testing.T) {
		writeErr := errors.New("temporary shared write failure")
		stream := &partialWriteSharedStream{data: []byte("old"), writeErr: writeErr, writeLimit: 2}
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		var data [8]byte
		if n, err := file.Read(data[:]); n != 3 || err != nil || string(data[:n]) != "old" {
			t.Fatalf("initial Read = %d, %q, %v; want 3, old, nil", n, data[:n], err)
		}
		if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
			t.Fatalf("initial EOF = %d, %v; want EOF", n, err)
		}
		if n, err := file.Write([]byte("new")); n != 2 || !errors.Is(err, writeErr) {
			t.Fatalf("partial Write = %d, %v; want 2 and writer error", n, err)
		}
		if available, err := file.BytesAvailable(); err != nil || available != 2 {
			t.Fatalf("BytesAvailable after errored Write = %d, %v; want 2", available, err)
		}
		if n, err := file.Read(data[:]); n != 2 || err != nil || string(data[:n]) != "ne" {
			t.Fatalf("Read accepted prefix = %d, %q, %v; want 2, ne, nil", n, data[:n], err)
		}
		if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
			t.Fatalf("EOF after accepted prefix = %d, %v; want EOF", n, err)
		}
		stream.writeErr = nil
		stream.writeLimit = 8
		if n, err := file.Write([]byte("w")); n != 1 || err != nil {
			t.Fatalf("retry unwritten suffix = %d, %v; want 1, nil", n, err)
		}
		if available, err := file.BytesAvailable(); err != nil || available != 1 {
			t.Fatalf("BytesAvailable after recovered Write = %d, %v; want 1", available, err)
		}
		if n, err := file.Read(data[:]); n != 1 || err != nil || string(data[:n]) != "w" {
			t.Fatalf("Read recovered suffix = %d, %q, %v; want 1, w, nil", n, data[:n], err)
		}
		if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
			t.Fatalf("EOF after recovered suffix = %d, %v; want EOF", n, err)
		}
	})

	t.Run("shared partial write Flush discards prefix and permits suffix recovery", func(t *testing.T) {
		writeErr := errors.New("temporary shared write failure before Flush")
		stream := &partialWriteSharedStream{data: []byte("old"), writeErr: writeErr, writeLimit: 2}
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		var data [8]byte
		if n, err := file.Read(data[:]); n != 3 || err != nil || string(data[:n]) != "old" {
			t.Fatalf("initial Read = %d, %q, %v; want 3, old, nil", n, data[:n], err)
		}
		if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
			t.Fatalf("initial EOF = %d, %v; want EOF", n, err)
		}
		if n, err := file.Write([]byte("new")); n != 2 || !errors.Is(err, writeErr) {
			t.Fatalf("partial Write = %d, %v; want 2 and writer error", n, err)
		}
		if err := file.Flush(); err != nil {
			t.Fatalf("Flush after partial Write: %v", err)
		}
		if file.IsClosed() {
			t.Fatal("Flush closed the shared ReadWrite file")
		}
		if available, err := file.BytesAvailable(); err != nil || available != -1 {
			t.Fatalf("BytesAvailable after Flush = %d, %v; want -1 at EOF", available, err)
		}
		if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after Flush = %d, %v; want EOF", n, err)
		}
		stream.writeErr = nil
		stream.writeLimit = 8
		if n, err := file.Write([]byte("w")); n != 1 || err != nil {
			t.Fatalf("retry unwritten suffix = %d, %v; want 1, nil", n, err)
		}
		if available, err := file.BytesAvailable(); err != nil || available != 1 {
			t.Fatalf("BytesAvailable after suffix retry = %d, %v; want 1", available, err)
		}
		if n, err := file.Read(data[:]); n != 1 || err != nil || string(data[:n]) != "w" {
			t.Fatalf("Read suffix after Flush = %d, %q, %v; want 1, w, nil", n, data[:n], err)
		}
		if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
			t.Fatalf("EOF after suffix recovery = %d, %v; want EOF", n, err)
		}
	})

	t.Run("writer Flush failure preserves deferred input error for retry", func(t *testing.T) {
		readErr := errors.New("deferred input failure")
		writeFlushErr := errors.New("output flush failure")
		reader := &sequenceFileReader{results: []fileReadResult{
			{data: []byte("a"), err: readErr},
			{data: []byte("remaining")},
			{err: io.EOF},
		}}
		writer := &flushTestWriter{flushErr: writeFlushErr}
		file, err := NewFile(reader, writer, nil, FileReadWrite)
		if err != nil { t.Fatal(err) }
		if err := file.Flush(); !errors.Is(err, writeFlushErr) {
			t.Fatalf("initial Flush = %v; want output flush error", err)
		}
		if writer.flushes != 1 {
			t.Fatalf("writer Flush calls = %d; want 1", writer.flushes)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("Read preserved input = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if n, err := file.Read(one[:]); n != 0 || !errors.Is(err, readErr) {
			t.Fatalf("Read deferred input error = %d, %v; want %v", n, err, readErr)
		}
		writer.flushErr = nil
		if err := file.Flush(); err != nil {
			t.Fatalf("retry Flush after observing input error: %v", err)
		}
		if writer.flushes != 2 {
			t.Fatalf("writer Flush calls after retry = %d; want 2", writer.flushes)
		}
		if len(reader.results) != 0 {
			t.Fatalf("remaining scripted Reader results = %d; want 0", len(reader.results))
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after successful retry Flush = %d, %v; want EOF", n, err)
		}
	})

	t.Run("input Flush retries after deferred error is observed", func(t *testing.T) {
		readErr := errors.New("deferred transient input error")
		reader := &sequenceFileReader{results: []fileReadResult{
			{data: []byte("a"), err: readErr},
			{data: []byte("remaining")},
			{err: io.EOF},
		}}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil { t.Fatal(err) }
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if err := file.UnreadByte(); err != nil { t.Fatal(err) }
		if err := file.Flush(); !errors.Is(err, readErr) {
			t.Fatalf("Flush with deferred error = %v; want %v", err, readErr)
		}
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("Read preserved pushback = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if n, err := file.Read(one[:]); n != 0 || !errors.Is(err, readErr) {
			t.Fatalf("Read deferred error = %d, %v; want %v", n, err, readErr)
		}
		if err := file.Flush(); err != nil { t.Fatalf("retry Flush after observing deferred error: %v", err) }
		if len(reader.results) != 0 {
			t.Fatalf("remaining scripted reader results = %d; want 0 after successful retry", len(reader.results))
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after successful retry Flush = %d, %v; want EOF", n, err)
		}
	})

	t.Run("read-write writer flush failure leaves input state untouched", func(t *testing.T) {
		flushErr := errors.New("output flush failed")
		reader := &failingDiscardReader{Reader: strings.NewReader("ab"), discardN: 1}
		writer := &flushTestWriter{flushErr: flushErr}
		file, err := NewFile(reader, writer, nil, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatal(err)
		}
		if err := file.Flush(); !errors.Is(err, flushErr) {
			t.Fatalf("Flush error = %v, want %v", err, flushErr)
		}
		if reader.discardCalls != 0 {
			t.Fatalf("input discard calls = %d, want 0 after output flush failure", reader.discardCalls)
		}
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("Read after failed Flush = %d, %q, %v; want preserved byte a", n, one[0], err)
		}
	})


	t.Run("read-write input discard failure preserves pushback after output flush", func(t *testing.T) {
		discardErr := errors.New("read-write input discard failed")
		cases := []struct {
			name       string
			discardN   int
			discardErr error
			wantErr    error
		}{
			{name: "discard error", discardErr: discardErr, wantErr: discardErr},
			{name: "partial discard", discardN: 0, wantErr: io.ErrUnexpectedEOF},
		}
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				reader := &failingDiscardReader{
					Reader:     strings.NewReader("ab"),
					discardN:   tc.discardN,
					discardErr: tc.discardErr,
				}
				writer := &flushTestWriter{}
				file, err := NewFile(reader, writer, nil, FileReadWrite)
				if err != nil {
					t.Fatal(err)
				}
				var one [1]byte
				if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
					t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
				}
				if err := file.UnreadByte(); err != nil {
					t.Fatal(err)
				}
				if err := file.Flush(); !errors.Is(err, tc.wantErr) {
					t.Fatalf("Flush error = %v, want %v", err, tc.wantErr)
				}
				if writer.flushes != 1 {
					t.Fatalf("writer flush count = %d, want 1 before input discard failure", writer.flushes)
				}
				if reader.discardCalls != 1 {
					t.Fatalf("input discard calls = %d, want 1", reader.discardCalls)
				}
				if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
					t.Fatalf("Read after failed input discard = %d, %q, %v; want preserved byte a", n, one[0], err)
				}
			})
		}
	})

	t.Run("input flush reports no progress and preserves pushback", func(t *testing.T) {
		reader := &noProgressAfterFirstByteReader{}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'x' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, x, nil", n, one[0], err)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatal(err)
		}
		if err := file.Flush(); !errors.Is(err, io.ErrNoProgress) {
			t.Fatalf("Flush error = %v, want io.ErrNoProgress", err)
		}
		if file.IsClosed() {
			t.Fatal("failed input Flush closed the file")
		}
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'x' {
			t.Fatalf("Read after failed Flush = %d, %q, %v; want preserved pushback x", n, one[0], err)
		}
		if n, err := file.Read(one[:]); n != 0 || err != nil {
			t.Fatalf("Read after pushback = %d, %v; want 0, nil rather than false EOF", n, err)
		}
	})

	t.Run("writer can recover after a failed flush", func(t *testing.T) {
		flushErr := errors.New("temporary flush failure")
		writer := &flushTestWriter{flushErr: flushErr}
		file, err := NewFile(nil, writer, nil, FileWriteOnly)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := file.Write([]byte("first")); err != nil {
			t.Fatalf("initial Write: %v", err)
		}
		if err := file.Flush(); !errors.Is(err, flushErr) {
			t.Fatalf("first Flush = %v; want %v", err, flushErr)
		}
		if file.IsClosed() {
			t.Fatal("failed Flush closed the file")
		}
		writer.flushErr = nil
		if _, err := file.Write([]byte("second")); err != nil {
			t.Fatalf("Write after failed Flush: %v", err)
		}
		if err := file.Flush(); err != nil {
			t.Fatalf("retry Flush: %v", err)
		}
		if writer.flushes != 2 {
			t.Fatalf("flush count = %d; want 2", writer.flushes)
		}
		if got := writer.String(); got != "firstsecond" {
			t.Fatalf("writer contents = %q; want firstsecond", got)
		}
	})
	t.Run("read-write Flush retry completes input discard after transient discard error", func(t *testing.T) {
		discardErr := errors.New("temporary buffered input discard failure")
		reader := &transientDiscardReader{reader: bufio.NewReader(strings.NewReader("remaining")), discardErr: discardErr}
		if _, err := reader.reader.Peek(1); err != nil {
			t.Fatal(err)
		}
		writer := &flushTestWriter{}
		file, err := NewFile(reader, writer, nil, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		if err := file.Flush(); !errors.Is(err, discardErr) {
			t.Fatalf("first Flush = %v; want %v", err, discardErr)
		}
		if writer.flushes != 1 || reader.discardCalls != 1 {
			t.Fatalf("after first Flush: writer flushes = %d, discard calls = %d; want 1, 1", writer.flushes, reader.discardCalls)
		}
		if file.IsClosed() {
			t.Fatal("failed ReadWrite Flush closed the file")
		}
		if err := file.Flush(); err != nil {
			t.Fatalf("retry Flush: %v", err)
		}
		if writer.flushes != 2 || reader.discardCalls != 2 {
			t.Fatalf("after retry: writer flushes = %d, discard calls = %d; want 2, 2", writer.flushes, reader.discardCalls)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after successful retry Flush = %d, %v; want EOF", n, err)
		}
	})

	t.Run("input flush can recover after a transient reader error", func(t *testing.T) {
		readErr := errors.New("temporary reader failure")
		reader := &sequenceFileReader{results: []fileReadResult{
			{err: readErr},
			{data: []byte("remaining")},
			{err: io.EOF},
		}}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		if err := file.Flush(); !errors.Is(err, readErr) {
			t.Fatalf("first Flush = %v; want %v", err, readErr)
		}
		if file.IsClosed() {
			t.Fatal("failed input Flush closed the file")
		}
		if err := file.Flush(); err != nil {
			t.Fatalf("retry Flush after reader recovery: %v", err)
		}
		if len(reader.results) != 0 {
			t.Fatalf("unconsumed scripted reader results = %d; want 0", len(reader.results))
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after recovered Flush = %d, %v; want EOF", n, err)
		}
	})
	t.Run("deferred read error is preserved until observed before flush retry", func(t *testing.T) {
		readErr := errors.New("deferred read failure")
		reader := &sequenceFileReader{results: []fileReadResult{
			{data: []byte("a"), err: readErr},
			{data: []byte("remaining")},
			{err: io.EOF},
		}}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatal(err)
		}
		if err := file.Flush(); !errors.Is(err, readErr) {
			t.Fatalf("Flush with deferred read error = %v; want %v", err, readErr)
		}
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("Read pushed-back byte = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if n, err := file.Read(one[:]); n != 0 || !errors.Is(err, readErr) {
			t.Fatalf("Read deferred error = %d, %v; want %v", n, err, readErr)
		}
		if err := file.Flush(); err != nil {
			t.Fatalf("Flush retry after observing deferred error: %v", err)
		}
		if len(reader.results) != 0 {
			t.Fatalf("unconsumed scripted reader results = %d; want 0", len(reader.results))
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after recovered Flush = %d, %v; want EOF", n, err)
		}
	})

	t.Run("writer without buffering", func(t *testing.T) {
		file, err := NewFile(nil, &bytes.Buffer{}, nil, FileWriteOnly)
		if err != nil {
			t.Fatal(err)
		}
		if err := file.Flush(); err != nil {
			t.Fatalf("Flush on unbuffered writer: %v", err)
		}
	})

	t.Run("writer error", func(t *testing.T) {
		flushErr := errors.New("flush failed")
		writer := &flushTestWriter{flushErr: flushErr}
		file, err := NewFile(nil, writer, nil, FileWriteOnly)
		if err != nil {
			t.Fatal(err)
		}
		if err := file.Flush(); !errors.Is(err, flushErr) {
			t.Fatalf("Flush error = %v, want %v", err, flushErr)
		}
	})

	t.Run("read-only and closed files", func(t *testing.T) {
		readOnly, err := NewFile(strings.NewReader("x"), nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		if err := readOnly.Flush(); err != nil {
			t.Fatalf("Flush on unbuffered read-only file: %v", err)
		}
		bufferedReader := bufio.NewReader(strings.NewReader("abc"))
		if _, err := bufferedReader.Peek(2); err != nil {
			t.Fatal(err)
		}
		bufferedFile, err := NewFile(bufferedReader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		if err := bufferedFile.Flush(); err != nil {
			t.Fatalf("Flush buffered input: %v", err)
		}
		var remaining [1]byte
		if n, err := bufferedFile.Read(remaining[:]); n != 0 || err != io.EOF {
			t.Fatalf("read after input flush = %d, %q, %v; want 0, EOF", n, remaining[0], err)
		}
		writeOnly, err := NewFile(nil, &bytes.Buffer{}, nil, FileWriteOnly)
		if err != nil {
			t.Fatal(err)
		}
		if err := writeOnly.Close(); err != nil {
			t.Fatal(err)
		}
		if err := writeOnly.Flush(); err == nil {
			t.Fatal("Flush accepted closed file")
		}
	})
}

type contractReader struct {
	data  []byte
	count int
}

func (r *contractReader) Read(p []byte) (int, error) {
	if r.count != 0 {
		return r.count, nil
	}
	n := copy(p, r.data)
	r.data = r.data[n:]
	return n, nil
}

type errorContractWriter struct {
	count int
	err   error
}

func (w *errorContractWriter) Write(p []byte) (int, error) {
	return w.count, w.err
}

type contractWriter struct {
	count int
}

func (w *contractWriter) Write(p []byte) (int, error) {
	return w.count, nil
}

type sharedInvalidCountWithPendingEndpoint struct {
	readCalls   int
	writeCount int
	eofWithData bool
}

func (e *sharedInvalidCountWithPendingEndpoint) Read(p []byte) (int, error) {
	e.readCalls++
	if e.readCalls == 1 {
		n := copy(p, "a")
		if e.eofWithData {
			return n, io.EOF
		}
		return n, nil
	}
	return 0, io.EOF
}

func (e *sharedInvalidCountWithPendingEndpoint) Write([]byte) (int, error) {
	return e.writeCount, nil
}

type sharedInvalidCountEndpoint struct {
	writeCount int
}

func (e *sharedInvalidCountEndpoint) Read([]byte) (int, error) {
	return 0, io.EOF
}

func (e *sharedInvalidCountEndpoint) Write([]byte) (int, error) {
	return e.writeCount, nil
}

func (e *sharedInvalidCountEndpoint) Len() int { return 0 }

func TestFileReadPreservesErrorsWithInvalidCounts(t *testing.T) {
	readErr := errors.New("reader rejected invalid count")

	t.Run("ordinary read", func(t *testing.T) {
		file, err := NewFile(&errorContractReader{count: -1, err: readErr}, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, gotErr := file.Read(one[:]); n != 0 || !errors.Is(gotErr, readErr) || !strings.Contains(gotErr.Error(), "invalid count") {
			t.Fatalf("Read = %d, %v; want invalid-count diagnostic and reader cause", n, gotErr)
		}
	})

	t.Run("pending pushback read", func(t *testing.T) {
		reader := &sequenceThenInvalidReaderWithError{cause: readErr}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, gotErr := file.Read(one[:]); n != 1 || gotErr != nil || one[0] != 'a' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], gotErr)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatal(err)
		}
		var two [2]byte
		if n, gotErr := file.Read(two[:]); n != 0 || !errors.Is(gotErr, readErr) || !strings.Contains(gotErr.Error(), "invalid count") {
			t.Fatalf("Read with pushback = %d, %v; want invalid-count diagnostic and reader cause", n, gotErr)
		}
		if n, gotErr := file.Read(two[:]); n != 2 || gotErr != nil || string(two[:]) != "ab" {
			t.Fatalf("Read after invalid count = %d, %q, %v; want restored ab", n, two[:], gotErr)
		}
	})

	t.Run("shared pushback coalescing preserves cause and restores after invalid count", func(t *testing.T) {
		reader := &sequenceThenInvalidReaderWithError{cause: readErr}
		file, err := NewFile(reader, reader, nil, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, gotErr := file.Read(one[:]); n != 1 || gotErr != nil || one[0] != 'a' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], gotErr)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatalf("UnreadByte: %v", err)
		}
		if n, gotErr := file.Write([]byte("b")); n != 1 || gotErr != nil {
			t.Fatalf("shared Write = %d, %v; want 1, nil", n, gotErr)
		}
		var two [2]byte
		if n, gotErr := file.Read(two[:]); n != 0 || !errors.Is(gotErr, readErr) || !strings.Contains(gotErr.Error(), "invalid count") {
			t.Fatalf("shared Read = %d, %v; want invalid-count diagnostic and reader cause", n, gotErr)
		}
		if !file.hasPending || file.pendingByte != 'a' || !file.coalescePending {
			t.Fatalf("state after failed shared Read: pending=%v byte=%q coalesce=%v; want restored pushback and coalescing",
				file.hasPending, file.pendingByte, file.coalescePending)
		}
		if n, gotErr := file.Read(two[:]); n != 2 || gotErr != nil || string(two[:]) != "ab" {
			t.Fatalf("shared Read after invalid count = %d, %q, %v; want ab", n, two[:], gotErr)
		}
		if file.hasPending || file.coalescePending {
			t.Fatalf("state after recovered shared Read: pending=%v coalesce=%v; want cleared", file.hasPending, file.coalescePending)
		}
		if n, gotErr := file.Read(one[:]); n != 0 || gotErr != io.EOF {
			t.Fatalf("Read after recovered shared data = %d, %v; want EOF", n, gotErr)
		}
	})
}

type errorContractReader struct {
	count int
	err error
}

func (r *errorContractReader) Read([]byte) (int, error) {
	return r.count, r.err
}

type sequenceThenInvalidReaderWithError struct {
	calls int
	cause error
	appended []byte
}

func (r *sequenceThenInvalidReaderWithError) Read(p []byte) (int, error) {
	r.calls++
	switch r.calls {
	case 1:
		return copy(p, []byte("a")), nil
	case 2:
		return len(p) + 1, r.cause
	case 3:
		if len(r.appended) > 0 {
			n := copy(p, r.appended)
			r.appended = r.appended[n:]
			return n, nil
		}
		return copy(p, []byte("b")), nil
	default:
		return 0, io.EOF
	}
}

func (r *sequenceThenInvalidReaderWithError) Write(p []byte) (int, error) {
	r.appended = append(r.appended, p...)
	return len(p), nil
}

func TestFileValidatesHostReaderAndWriterCounts(t *testing.T) {
	t.Run("reader rejects negative and oversized counts", func(t *testing.T) {
		for _, count := range []int{-1, 2} {
			reader := &contractReader{count: count}
			file, err := NewFile(reader, nil, nil, FileReadOnly)
			if err != nil {
				t.Fatal(err)
			}
			var one [1]byte
			if n, err := file.Read(one[:]); n != 0 || err == nil {
				t.Fatalf("Read with count %d = %d, %v; want contract error", count, n, err)
			}
		}
	})

	t.Run("invalid reader count clears previous unread eligibility", func(t *testing.T) {
		reader := &contractReader{data: []byte("a")}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		reader.count = 2
		if n, err := file.Read(one[:]); n != 0 || err == nil {
			t.Fatalf("Read with invalid count = %d, %v; want contract error", n, err)
		}
		if err := file.UnreadByte(); err == nil {
			t.Fatal("UnreadByte succeeded after invalid reader count; want previous byte eligibility cleared")
		}
	})

	t.Run("pending byte is restored after invalid reader count", func(t *testing.T) {
		reader := &contractReader{data: []byte("a")}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatal(err)
		}
		reader.count = 2 // The pending-byte path gives the reader a one-byte slice.
		var two [2]byte
		if n, err := file.Read(two[:]); n != 0 || err == nil {
			t.Fatalf("Read with invalid post-pushback count = %d, %v; want contract error", n, err)
		}
		if available, err := file.BytesAvailable(); err != nil || available != 1 {
			t.Fatalf("BytesAvailable after invalid post-pushback count = %d, %v; want 1, nil", available, err)
		}
		if err := file.UnreadByte(); err == nil {
			t.Fatal("UnreadByte succeeded while restored pushback was pending")
		}
		reader.count = 0
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("Read restored pushback = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
	})

	t.Run("writer preserves errors returned with full or partial writes", func(t *testing.T) {
		writeErr := errors.New("writer failed")
		for _, tc := range []struct {
			name  string
			count int
		}{
			{name: "partial", count: 1},
			{name: "full", count: 2},
		} {
			t.Run(tc.name, func(t *testing.T) {
				file, err := NewFile(nil, &errorContractWriter{count: tc.count, err: writeErr}, nil, FileWriteOnly)
				if err != nil {
					t.Fatal(err)
				}
				if n, err := file.Write([]byte("ab")); n != tc.count || !errors.Is(err, writeErr) {
					t.Fatalf("Write = %d, %v; want %d and writer error", n, err, tc.count)
				}
			})
		}
	})

	t.Run("zero-byte write without error reports short write", func(t *testing.T) {
		file, err := NewFile(nil, &contractWriter{count: 0}, nil, FileWriteOnly)
		if err != nil {
			t.Fatal(err)
		}
		if n, err := file.Write([]byte("ab")); n != 0 || !errors.Is(err, io.ErrShortWrite) {
			t.Fatalf("zero-byte Write = %d, %v; want 0, ErrShortWrite", n, err)
		}
	})

	t.Run("invalid shared writer counts do not reopen an exhausted reader", func(t *testing.T) {
		for _, count := range []int{-1, 2} {
			t.Run(fmt.Sprintf("count_%d", count), func(t *testing.T) {
				endpoint := &sharedInvalidCountEndpoint{writeCount: count}
				file, err := NewFile(endpoint, endpoint, nil, FileReadWrite)
				if err != nil { t.Fatal(err) }
				var one [1]byte
				if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
					t.Fatalf("initial Read = %d, %v; want EOF", n, err)
				}
				if n, err := file.Write([]byte("x")); n != 0 || err == nil {
					t.Fatalf("invalid shared Write = %d, %v; want contract error", n, err)
				}
				if available, err := file.BytesAvailable(); err != nil || available != -1 {
					t.Fatalf("BytesAvailable after invalid shared Write = %d, %v; want -1", available, err)
				}
				if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
					t.Fatalf("Read after invalid shared Write = %d, %v; want stable EOF", n, err)
				}
			})
		}
	})

	t.Run("failed writes invalidate unread eligibility", func(t *testing.T) {
		writeErr := errors.New("writer rejected data")
		for _, tc := range []struct {
			name   string
			writer io.Writer
		}{
			{name: "short write", writer: &contractWriter{count: 0}},
			{name: "write error", writer: &errorContractWriter{count: 0, err: writeErr}},
			{name: "invalid count", writer: &contractWriter{count: -1}},
		} {
			t.Run(tc.name, func(t *testing.T) {
				file, err := NewFile(strings.NewReader("a"), tc.writer, nil, FileReadWrite)
				if err != nil { t.Fatal(err) }
				var one [1]byte
				if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
					t.Fatalf("Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
				}
				if _, err := file.Write([]byte("x")); err == nil {
					t.Fatal("Write unexpectedly succeeded")
				}
				if err := file.UnreadByte(); err == nil {
					t.Fatal("UnreadByte succeeded after failed Write; want read history invalidated")
				}
			})
		}
	})

	t.Run("invalid writer counts preserve accompanying errors", func(t *testing.T) {
		writeErr := errors.New("writer rejected invalid count")
		for _, count := range []int{-1, 3} {
			t.Run(fmt.Sprintf("count_%d", count), func(t *testing.T) {
				file, err := NewFile(nil, &errorContractWriter{count: count, err: writeErr}, nil, FileWriteOnly)
				if err != nil {
					t.Fatal(err)
				}
				if n, err := file.Write([]byte("ab")); n != 0 || !errors.Is(err, writeErr) || !strings.Contains(err.Error(), "invalid count") {
					t.Fatalf("Write with invalid count %d = %d, %v; want contract error and writer cause", count, n, err)
				}
			})
		}
	})

	t.Run("writer rejects invalid counts and normalizes short writes", func(t *testing.T) {
		for _, count := range []int{-1, 3} {
			file, err := NewFile(nil, &contractWriter{count: count}, nil, FileWriteOnly)
			if err != nil {
				t.Fatal(err)
			}
			if n, err := file.Write([]byte("ab")); n != 0 || err == nil {
				t.Fatalf("Write with count %d = %d, %v; want contract error", count, n, err)
			}
		}
		file, err := NewFile(nil, &contractWriter{count: 1}, nil, FileWriteOnly)
		if err != nil {
			t.Fatal(err)
		}
		if n, err := file.Write([]byte("ab")); n != 1 || !errors.Is(err, io.ErrShortWrite) {
			t.Fatalf("short Write = %d, %v; want 1, ErrShortWrite", n, err)
		}
	})

	t.Run("invalid shared writer count preserves queued pushback and EOF", func(t *testing.T) {
		endpoint := &sharedInvalidCountWithPendingEndpoint{writeCount: -1}
		file, err := NewFile(endpoint, endpoint, nil, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatalf("UnreadByte: %v", err)
		}
		if n, err := file.Write([]byte("x")); n != 0 || err == nil || !strings.Contains(err.Error(), "invalid count") {
			t.Fatalf("invalid shared Write = %d, %v; want invalid-count error", n, err)
		}
		if available, err := file.BytesAvailable(); err != nil || available != 1 {
			t.Fatalf("BytesAvailable after invalid Write = %d, %v; want queued byte only", available, err)
		}
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("Read queued pushback = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after queued pushback = %d, %v; want stable EOF", n, err)
		}
	})


	t.Run("invalid shared writer count preserves deferred data EOF behind pushback", func(t *testing.T) {
		endpoint := &sharedInvalidCountWithPendingEndpoint{
			writeCount: -1,
			eofWithData: true,
		}
		file, err := NewFile(endpoint, endpoint, nil, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, gotErr := file.Read(one[:]); n != 1 || gotErr != nil || one[0] != 'a' {
			t.Fatalf("data+EOF Read = %d, %q, %v; want 1, a, nil", n, one[0], gotErr)
		}
		if !file.HasDeferredDataEOF() {
			t.Fatal("data-bearing EOF was not deferred")
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatalf("UnreadByte: %v", err)
		}
		if n, gotErr := file.Write([]byte("x")); n != 0 || gotErr == nil || !strings.Contains(gotErr.Error(), "invalid count") {
			t.Fatalf("invalid shared Write = %d, %v; want invalid-count error", n, gotErr)
		}
		if !file.hasPending || file.pendingByte != 'a' || file.pendingErr != io.EOF ||
			!file.pendingDataEOF || !file.eof || file.IsClosed() {
			t.Fatalf("state after invalid Write: pending=%v byte=%q pendingErr=%v dataEOF=%v eof=%v closed=%v; want pushback and deferred EOF preserved",
				file.hasPending, file.pendingByte, file.pendingErr, file.pendingDataEOF, file.eof, file.IsClosed())
		}
		if !file.HasDeferredDataEOF() {
			t.Fatal("invalid Write cleared deferred data-bearing EOF")
		}
		if n, gotErr := file.Read(one[:]); n != 1 || gotErr != nil || one[0] != 'a' {
			t.Fatalf("Read preserved pushback = %d, %q, %v; want 1, a, nil", n, one[0], gotErr)
		}
		if n, gotErr := file.Read(one[:]); n != 0 || gotErr != io.EOF {
			t.Fatalf("Read deferred EOF = %d, %v; want EOF", n, gotErr)
		}
		if file.HasDeferredDataEOF() || file.IsClosed() {
			t.Fatalf("state after EOF delivery: deferred=%v closed=%v; want delivered EOF and open file",
				file.HasDeferredDataEOF(), file.IsClosed())
		}
	})
}


type countingFileCloser struct {
	calls  int
	err    error
	events *[]string
}

func (c *countingFileCloser) Close() error {
	c.calls++
	if c.events != nil {
		*c.events = append(*c.events, "close")
	}
	return c.err
}

type blockingFileCloser struct {
	started chan struct{}
	release chan struct{}
	calls   int
	err     error
}

func (c *blockingFileCloser) Close() error {
	c.calls++
	close(c.started)
	<-c.release
	return c.err
}

type blockingFileReader struct {
	started chan struct{}
	release chan struct{}
}

func (r *blockingFileReader) Read(p []byte) (int, error) {
	close(r.started)
	<-r.release
	return copy(p, "x"), nil
}

type orderedBlockingFlushWriter struct {
	started chan struct{}
	release chan struct{}
	events  []string
}

func (w *orderedBlockingFlushWriter) Write(p []byte) (int, error) {
	w.events = append(w.events, "write")
	return len(p), nil
}

func (w *orderedBlockingFlushWriter) Flush() error {
	w.events = append(w.events, "flush-start")
	close(w.started)
	<-w.release
	w.events = append(w.events, "flush-end")
	return nil
}

type blockingFileFlusher struct {
	started chan struct{}
	release chan struct{}
	calls   int
}

func (f *blockingFileFlusher) Write(p []byte) (int, error) {
	return len(p), nil
}

func (f *blockingFileFlusher) Flush() error {
	f.calls++
	if f.calls == 1 {
		close(f.started)
		<-f.release
	}
	return nil
}

type blockingFileWriter struct {
	started chan struct{}
	release chan struct{}
}

func (w *blockingFileWriter) Write(p []byte) (int, error) {
	close(w.started)
	<-w.release
	return len(p), nil
}

func TestFileCloseFlushesOutputBeforeClosingResource(t *testing.T) {
	t.Run("flushes output before closing", func(t *testing.T) {
		var events []string
		writer := &flushTestWriter{events: &events}
		closer := &countingFileCloser{events: &events}
		file, err := NewFile(nil, writer, closer, FileWriteOnly)
		if err != nil {
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
		if got := strings.Join(events, ","); got != "flush,close" {
			t.Fatalf("close event order = %q, want flush,close", got)
		}
		if !file.IsClosed() || closer.calls != 1 {
			t.Fatalf("closed = %v, close calls = %d; want true, 1", file.IsClosed(), closer.calls)
		}
	})

	t.Run("second close is a no-op after successful close", func(t *testing.T) {
		writer := &flushTestWriter{}
		closer := &countingFileCloser{}
		file, err := NewFile(nil, writer, closer, FileWriteOnly)
		if err != nil {
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatalf("first Close: %v", err)
		}
		if err := file.CloseError(); err != nil {
			t.Errorf("CloseError() after successful Close = %v; want nil", err)
		}
		if err := file.Close(); err != nil {
			t.Fatalf("second Close: %v; want nil", err)
		}
		if closer.calls != 1 || writer.flushes != 1 {
			t.Fatalf("underlying Close calls = %d, flushes = %d; want 1, 1", closer.calls, writer.flushes)
		}
	})

	t.Run("flushes buffered bytes before closing", func(t *testing.T) {
		var output bytes.Buffer
		writer := bufio.NewWriter(&output)
		file, err := NewFile(nil, writer, &countingFileCloser{}, FileWriteOnly)
		if err != nil {
			t.Fatal(err)
		}
		if n, err := file.Write([]byte("buffered payload")); n != len("buffered payload") || err != nil {
			t.Fatalf("Write = %d, %v; want full buffered payload", n, err)
		}
		if output.Len() != 0 {
			t.Fatalf("underlying output before Close = %q; want buffered", output.String())
		}
		if err := file.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
		if got := output.String(); got != "buffered payload" {
			t.Fatalf("underlying output after Close = %q; want buffered payload", got)
		}
	})

	t.Run("read-write close flushes output", func(t *testing.T) {
		writer := &flushTestWriter{}
		closer := &countingFileCloser{}
		file, err := NewFile(strings.NewReader("input"), writer, closer, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
		if writer.flushes != 1 || closer.calls != 1 {
			t.Fatalf("flushes = %d, close calls = %d; want 1, 1", writer.flushes, closer.calls)
		}
	})

	t.Run("flush failure without underlying closer still releases writer", func(t *testing.T) {
		flushErr := errors.New("flush failed without closer")
		writer := &flushTestWriter{flushErr: flushErr}
		file, err := NewFile(nil, writer, nil, FileWriteOnly)
		if err != nil {
			t.Fatal(err)
		}
		if err := file.Close(); !errors.Is(err, flushErr) {
			t.Fatalf("Close error = %v; want %v", err, flushErr)
		}
		if !file.IsClosed() || writer.flushes != 1 {
			t.Fatalf("closed = %v, flushes = %d; want true, 1", file.IsClosed(), writer.flushes)
		}
		if file.writer != nil || file.closer != nil {
			t.Fatalf("endpoints retained after Close without closer: writer=%T closer=%T", file.writer, file.closer)
		}
		if err := file.Close(); err != nil {
			t.Fatalf("repeated Close = %v; want nil", err)
		}
		if writer.flushes != 1 {
			t.Fatalf("repeated Close retried Flush %d times; want exactly 1", writer.flushes)
		}
	})

	t.Run("flush failure still closes and is returned", func(t *testing.T) {
		flushErr := errors.New("close flush failed")
		closer := &countingFileCloser{}
		file, err := NewFile(nil, &flushTestWriter{flushErr: flushErr}, closer, FileWriteOnly)
		if err != nil {
			t.Fatal(err)
		}
		if err := file.Close(); !errors.Is(err, flushErr) {
			t.Fatalf("Close error = %v, want flush error %v", err, flushErr)
		}
		if !file.IsClosed() || closer.calls != 1 {
			t.Fatalf("closed = %v, close calls = %d; want true, 1", file.IsClosed(), closer.calls)
		}
	})

	t.Run("flush and close errors are both preserved", func(t *testing.T) {
		flushErr := errors.New("flush failed")
		closeErr := errors.New("close failed")
		closer := &countingFileCloser{err: closeErr}
		file, err := NewFile(nil, &flushTestWriter{flushErr: flushErr}, closer, FileWriteOnly)
		if err != nil {
			t.Fatal(err)
		}
		err = file.Close()
		if !errors.Is(err, flushErr) || !errors.Is(err, closeErr) {
			t.Fatalf("Close error = %v, want both %v and %v", err, flushErr, closeErr)
		}
		if closer.calls != 1 || !file.IsClosed() {
			t.Fatalf("close calls = %d, closed = %v; want 1, true", closer.calls, file.IsClosed())
		}
		if file.reader != nil || file.writer != nil || file.closer != nil {
			t.Fatalf("endpoints retained after combined cleanup errors: reader=%T writer=%T closer=%T", file.reader, file.writer, file.closer)
		}
		if file.sharedIO || file.eof || file.pendingErr != nil || file.pendingByte != 0 || file.hasPending || file.lastReadByte != 0 || file.canUnread {
			t.Fatal("wrapper state retained after combined cleanup errors")
		}
	})

	t.Run("close after combined errors is terminal and idempotent", func(t *testing.T) {
		flushErr := errors.New("terminal flush failure")
		closeErr := errors.New("terminal close failure")
		writer := &flushTestWriter{flushErr: flushErr}
		closer := &countingFileCloser{err: closeErr}
		file, err := NewFile(nil, writer, closer, FileWriteOnly)
		if err != nil { t.Fatal(err) }
		firstErr := file.Close()
		if !errors.Is(firstErr, flushErr) || !errors.Is(firstErr, closeErr) {
			t.Fatalf("first Close error = %v; want both flush and close errors", firstErr)
		}
		if err := file.Close(); err != nil {
			t.Fatalf("second Close = %v; want nil no-op after terminal close", err)
		}
		if writer.flushes != 1 || closer.calls != 1 || !file.IsClosed() {
			t.Fatalf("flushes = %d, close calls = %d, closed = %v; want 1, 1, true", writer.flushes, closer.calls, file.IsClosed())
		}
	})

	t.Run("shared read-write close flushes before closing and preserves both errors", func(t *testing.T) {
		flushErr := errors.New("shared close flush failed")
		closeErr := errors.New("shared endpoint close failed")
		stream := &sharedFlushAppendStream{
			readable: []byte("input"),
			staged:   []byte("output"),
			flushErr: flushErr,
			closeErr: closeErr,
		}
		file, err := NewFile(stream, stream, stream, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		closeErrResult := file.Close()
		if !errors.Is(closeErrResult, flushErr) || !errors.Is(closeErrResult, closeErr) {
			t.Fatalf("Close error = %v; want both %v and %v", closeErrResult, flushErr, closeErr)
		}
		if stream.flushes != 1 || stream.closeCalls != 1 || stream.readCalls != 0 {
			t.Fatalf("flushes = %d, close calls = %d, reads = %d; want 1, 1, 0", stream.flushes, stream.closeCalls, stream.readCalls)
		}
		if stream.closeReadable != "inputoutput" || len(stream.staged) != 0 {
			t.Fatalf("bytes visible at Close = %q, staged = %q; want inputoutput and empty staged output", stream.closeReadable, stream.staged)
		}
		if !file.IsClosed() {
			t.Fatal("File must be terminally closed after endpoint Close")
		}
		if err := file.Close(); err != nil {
			t.Fatalf("repeated Close = %v; want nil", err)
		}
		if stream.flushes != 1 || stream.closeCalls != 1 {
			t.Fatalf("repeated Close changed calls: flushes = %d, close calls = %d; want 1, 1", stream.flushes, stream.closeCalls)
		}
	})

	t.Run("shared partial write close flushes only accepted prefix", func(t *testing.T) {
		writeErr := errors.New("shared partial write failed before Close")
		stream := &sharedFlushAppendStream{
			readable:   []byte("input"),
			writeLimit: 2,
			writeErr:   writeErr,
		}
		file, err := NewFile(stream, stream, stream, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		if n, err := file.Write([]byte("new")); n != 2 || !errors.Is(err, writeErr) {
			t.Fatalf("Write = %d, %v; want 2 and configured writer error", n, err)
		}
		if got := string(stream.staged); got != "ne" {
			t.Fatalf("staged bytes before Close = %q; want accepted prefix ne", got)
		}
		if err := file.Close(); err != nil {
			t.Fatalf("Close after partial Write: %v", err)
		}
		if stream.flushes != 1 || stream.closeCalls != 1 {
			t.Fatalf("flushes = %d, close calls = %d; want 1, 1", stream.flushes, stream.closeCalls)
		}
		if stream.closeReadable != "inputne" || len(stream.staged) != 0 {
			t.Fatalf("bytes visible at Close = %q, staged = %q; want inputne and empty staged output", stream.closeReadable, stream.staged)
		}
		if !file.IsClosed() {
			t.Fatal("File is not closed after Close")
		}
		if _, err := file.Read(make([]byte, 1)); err == nil {
			t.Fatal("Read after Close succeeded")
		}
		if _, err := file.Write([]byte("w")); err == nil {
			t.Fatal("Write after Close succeeded")
		}
		if err := file.Close(); err != nil {
			t.Fatalf("repeated Close = %v; want nil", err)
		}
		if stream.flushes != 1 || stream.closeCalls != 1 {
			t.Fatalf("repeated Close changed calls: flushes = %d, close calls = %d; want 1, 1", stream.flushes, stream.closeCalls)
		}
	})

	t.Run("shared partial write Close aggregates flush and endpoint errors", func(t *testing.T) {
		writeErr := errors.New("shared partial write error")
		flushErr := errors.New("shared partial close flush error")
		closeErr := errors.New("shared partial endpoint close error")
		stream := &sharedFlushAppendStream{
			readable:   []byte("input"),
			writeLimit: 2,
			writeErr:   writeErr,
			flushErr:   flushErr,
			closeErr:   closeErr,
		}
		file, err := NewFile(stream, stream, stream, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		if n, err := file.Write([]byte("new")); n != 2 || !errors.Is(err, writeErr) {
			t.Fatalf("Write = %d, %v; want accepted prefix 2 and write error", n, err)
		}
		// Seed every wrapper-owned read/EOF marker so terminal cleanup is
		// verified even when both endpoint operations fail.
		file.eof = true
		file.pendingErr = io.EOF
		file.pendingDataEOF = true
		file.observedDataEOF = true
		file.dataEOFOrigin = "readstring"
		file.flushEOF = true
		file.pendingByte = 'p'
		file.hasPending = true
		file.coalescePending = true
		file.literalizeNextToken = true
		file.lastReadByte = 'p'
		file.canUnread = true
		closeResult := file.Close()
		if !errors.Is(closeResult, flushErr) || !errors.Is(closeResult, closeErr) {
			t.Fatalf("Close error = %v; want both flush error %v and endpoint error %v", closeResult, flushErr, closeErr)
		}
		if errors.Is(closeResult, writeErr) {
			t.Fatalf("Close error unexpectedly includes prior Write error %v", writeErr)
		}
		if stream.flushes != 1 || stream.closeCalls != 1 {
			t.Fatalf("flushes = %d, endpoint Close calls = %d; want 1, 1 despite Flush failure", stream.flushes, stream.closeCalls)
		}
		if stream.closeReadable != "inputne" || len(stream.staged) != 0 {
			t.Fatalf("bytes visible at endpoint Close = %q, staged = %q; want inputne and empty staged output", stream.closeReadable, stream.staged)
		}
		if !file.IsClosed() {
			t.Fatal("File must remain terminally closed when Flush and endpoint Close fail")
		}
		if file.reader != nil || file.writer != nil || file.closer != nil || file.sharedIO ||
			file.eof || file.pendingErr != nil || file.pendingDataEOF || file.observedDataEOF ||
			file.dataEOFOrigin != "" || file.flushEOF || file.pendingByte != 0 ||
			file.hasPending || file.coalescePending || file.literalizeNextToken ||
			file.lastReadByte != 0 || file.canUnread {
			t.Fatalf("wrapper state retained after combined Close errors: reader=%T writer=%T closer=%T shared=%v eof=%v pendingErr=%v pendingDataEOF=%v observedDataEOF=%v origin=%q flushEOF=%v pendingByte=%q hasPending=%v coalesce=%v literalize=%v lastRead=%q canUnread=%v",
				file.reader, file.writer, file.closer, file.sharedIO, file.eof, file.pendingErr,
				file.pendingDataEOF, file.observedDataEOF, file.dataEOFOrigin, file.flushEOF,
				file.pendingByte, file.hasPending, file.coalescePending, file.literalizeNextToken,
				file.lastReadByte, file.canUnread)
		}
		if err := file.Close(); err != nil {
			t.Fatalf("repeated Close = %v; want nil", err)
		}
		if stream.flushes != 1 || stream.closeCalls != 1 {
			t.Fatalf("repeated Close retried endpoint operations: flushes = %d, closes = %d; want 1, 1", stream.flushes, stream.closeCalls)
		}
	})

	t.Run("read-only close does not flush", func(t *testing.T) {
		writer := &flushTestWriter{}
		closer := &countingFileCloser{}
		file, err := NewFile(strings.NewReader("input"), writer, closer, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
		if writer.flushes != 0 || closer.calls != 1 {
			t.Fatalf("flushes = %d, close calls = %d; want 0, 1", writer.flushes, closer.calls)
		}
	})
}

func TestFileFlushSerializesWithReadWrite(t *testing.T) {
	writer := &orderedBlockingFlushWriter{
		started: make(chan struct{}),
		release: make(chan struct{}),
	}
	file, err := NewFile(strings.NewReader("input"), writer, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	flushResult := make(chan error, 1)
	go func() { flushResult <- file.Flush() }()
	<-writer.started

	writeResult := make(chan error, 1)
	go func() {
		n, err := file.Write([]byte("output"))
		if err == nil && n != len("output") {
			err = fmt.Errorf("Write() = %d, nil; want %d", n, len("output"))
		}
		writeResult <- err
	}()

	close(writer.release)
	if err := <-flushResult; err != nil {
		t.Fatalf("in-flight Flush: %v", err)
	}
	if err := <-writeResult; err != nil {
		t.Fatalf("Write after Flush: %v", err)
	}
	if got, want := strings.Join(writer.events, ","), "flush-start,flush-end,write"; got != want {
		t.Fatalf("operation order = %q; want %q", got, want)
	}
	var one [1]byte
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after Flush drained input = %d, %v; want EOF", n, err)
	}
}

func TestFileFlushSerializesWithClose(t *testing.T) {
	flusher := &blockingFileFlusher{
		started: make(chan struct{}),
		release: make(chan struct{}),
	}
	closer := &countingFileCloser{}
	file, err := NewFile(nil, flusher, closer, FileWriteOnly)
	if err != nil {
		t.Fatal(err)
	}

	flushResult := make(chan error, 1)
	go func() { flushResult <- file.Flush() }()
	select {
	case <-flusher.started:
	case <-time.After(time.Second):
		t.Fatal("Flush did not enter the blocking flusher")
	}

	closeStarted := make(chan struct{})
	closeResult := make(chan error, 1)
	go func() {
		close(closeStarted)
		closeResult <- file.Close()
	}()
	<-closeStarted
	select {
	case err := <-closeResult:
		t.Fatalf("Close completed while explicit Flush was blocked: %v", err)
	case <-time.After(20 * time.Millisecond):
	}
	if closer.calls != 0 || flusher.calls != 1 {
		t.Fatalf("while explicit Flush blocked: Flush calls=%d Close calls=%d; want 1, 0",
			flusher.calls, closer.calls)
	}

	close(flusher.release)
	if err := <-flushResult; err != nil {
		t.Fatalf("in-flight Flush: %v", err)
	}
	if err := <-closeResult; err != nil {
		t.Fatalf("Close after Flush: %v", err)
	}
	if flusher.calls != 2 {
		t.Fatalf("Flush calls = %d, want 2 (explicit Flush then Close flush)", flusher.calls)
	}
	if closer.calls != 1 || !file.IsClosed() {
		t.Fatalf("closer calls = %d, closed = %v; want 1, true", closer.calls, file.IsClosed())
	}
	if err := file.Flush(); err == nil {
		t.Fatal("Flush after Close succeeded; want closed-file error")
	}
}

func TestFileCloseLifecycleAndConcurrentRead(t *testing.T) {
	t.Run("close makes pending pushback and availability inaccessible", func(t *testing.T) {
		file, err := NewFile(strings.NewReader("abc"), nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatalf("UnreadByte before Close: %v", err)
		}
		if available, err := file.BytesAvailable(); available != 3 || err != nil {
			t.Fatalf("BytesAvailable with pending pushback = %d, %v; want 3, nil", available, err)
		}
		if !file.CanRead() || file.CanWrite() {
			t.Fatalf("capabilities before Close: CanRead = %v, CanWrite = %v; want true, false", file.CanRead(), file.CanWrite())
		}
		if err := file.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
		if file.CanRead() || file.CanWrite() || !file.IsClosed() {
			t.Fatalf("capabilities after Close: CanRead = %v, CanWrite = %v, IsClosed = %v; want false, false, true", file.CanRead(), file.CanWrite(), file.IsClosed())
		}
		if n, err := file.Read(one[:]); n != 0 || err == nil {
			t.Fatalf("Read after Close = %d, %v; want closed-file error", n, err)
		}
		if err := file.UnreadByte(); err == nil {
			t.Fatal("UnreadByte after Close succeeded; want closed-file error")
		}
		if available, err := file.BytesAvailable(); available != -1 || err == nil {
			t.Fatalf("BytesAvailable after Close = %d, %v; want -1 and closed-file error", available, err)
		}
		if err := file.Close(); err != nil {
			t.Fatalf("repeated Close = %v; want nil", err)
		}
		if file.CanRead() || file.CanWrite() || !file.IsClosed() {
			t.Fatal("repeated Close changed the terminal closed state")
		}
	})

	t.Run("close error still finalizes resource exactly once", func(t *testing.T) {
		closeErr := errors.New("close failed")
		closer := &countingFileCloser{err: closeErr}
		file, err := NewFile(strings.NewReader("x"), nil, closer, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		file.eof = true
		file.pendingErr = errors.New("pending read error")
		file.pendingDataEOF = true
		file.observedDataEOF = true
		file.dataEOFOrigin = "test"
		file.flushEOF = true
		file.pendingByte = 'x'
		file.hasPending = true
		file.coalescePending = true
		file.literalizeNextToken = true
		file.lastReadByte = 'y'
		file.canUnread = true
		if err := file.Close(); !errors.Is(err, closeErr) {
			t.Fatalf("Close() = %v, want %v", err, closeErr)
		}
		if !file.IsClosed() {
			t.Fatal("file must remain closed after underlying Close error")
		}
		if file.Access() != FileReadOnly || file.CanRead() || file.CanWrite() {
			t.Fatalf("state after failed Close: Access=%v CanRead=%v CanWrite=%v; want ReadOnly, false, false", file.Access(), file.CanRead(), file.CanWrite())
		}
		if err := file.Close(); err != nil {
			t.Fatalf("second Close() = %v, want nil for an already closed file", err)
		}
		if closer.calls != 1 {
			t.Fatalf("underlying Close calls = %d, want 1", closer.calls)
		}
		if file.reader != nil || file.writer != nil || file.closer != nil {
			t.Fatalf("endpoints retained after failed Close: reader=%T writer=%T closer=%T", file.reader, file.writer, file.closer)
		}
		if file.sharedIO || file.eof || file.pendingErr != nil || file.pendingDataEOF || file.observedDataEOF || file.dataEOFOrigin != "" || file.flushEOF || file.pendingByte != 0 || file.hasPending || file.coalescePending || file.literalizeNextToken || file.lastReadByte != 0 || file.canUnread {
			t.Fatalf("wrapper state retained after failed Close: sharedIO=%v eof=%v pendingErr=%v pendingDataEOF=%v observedDataEOF=%v dataEOFOrigin=%q flushEOF=%v pendingByte=%d hasPending=%v coalescePending=%v literalizeNextToken=%v lastReadByte=%d canUnread=%v", file.sharedIO, file.eof, file.pendingErr, file.pendingDataEOF, file.observedDataEOF, file.dataEOFOrigin, file.flushEOF, file.pendingByte, file.hasPending, file.coalescePending, file.literalizeNextToken, file.lastReadByte, file.canUnread)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 0 || err == nil {
			t.Fatalf("Read after failed Close = %d, %v; want closed-file error", n, err)
		}
	})

	t.Run("failed Close revokes capabilities for every access mode", func(t *testing.T) {
		closeErr := errors.New("mode-specific close failure")
		tests := []struct {
			name   string
			access FileAccess
			reader io.Reader
			writer io.Writer
			wantRead bool
			wantWrite bool
		}{
			{name: "read-only", access: FileReadOnly, reader: strings.NewReader("input"), wantRead: true},
			{name: "write-only", access: FileWriteOnly, writer: &bytes.Buffer{}, wantWrite: true},
			{name: "read-write", access: FileReadWrite, reader: strings.NewReader("input"), writer: &bytes.Buffer{}, wantRead: true, wantWrite: true},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				closer := &countingFileCloser{err: closeErr}
				file, err := NewFile(tt.reader, tt.writer, closer, tt.access)
				if err != nil {
					t.Fatal(err)
				}
				if file.CanRead() != tt.wantRead || file.CanWrite() != tt.wantWrite {
					t.Fatalf("capabilities before Close: read=%v write=%v; want %v %v", file.CanRead(), file.CanWrite(), tt.wantRead, tt.wantWrite)
				}
				if err := file.Close(); !errors.Is(err, closeErr) {
					t.Fatalf("Close() = %v; want %v", err, closeErr)
				}
				if file.Access() != tt.access || !file.IsClosed() || file.CanRead() || file.CanWrite() {
					t.Fatalf("state after failed Close: access=%v closed=%v read=%v write=%v; want %v true false false", file.Access(), file.IsClosed(), file.CanRead(), file.CanWrite(), tt.access)
				}
				if closer.calls != 1 {
					t.Fatalf("underlying Close calls = %d; want 1", closer.calls)
				}
			})
		}
	})

	t.Run("successful close releases endpoints and pending wrapper state", func(t *testing.T) {
		stream := bytes.NewBufferString("abc")
		closer := &countingFileCloser{}
		file, err := NewFile(stream, stream, closer, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatalf("UnreadByte: %v", err)
		}
		file.eof = true
		file.pendingErr = errors.New("pending read error")
		file.pendingDataEOF = true
		file.observedDataEOF = true
		file.dataEOFOrigin = "test"
		file.flushEOF = true
		file.coalescePending = true
		file.literalizeNextToken = true
		if err := file.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
		if file.reader != nil || file.writer != nil || file.closer != nil {
			t.Fatalf("endpoints retained after Close: reader=%T writer=%T closer=%T", file.reader, file.writer, file.closer)
		}
		if file.sharedIO || file.eof || file.pendingErr != nil || file.pendingDataEOF || file.observedDataEOF || file.dataEOFOrigin != "" || file.flushEOF || file.pendingByte != 0 || file.hasPending || file.coalescePending || file.literalizeNextToken || file.lastReadByte != 0 || file.canUnread {
			t.Fatalf("wrapper state retained after Close: sharedIO=%v eof=%v pendingErr=%v pendingDataEOF=%v observedDataEOF=%v dataEOFOrigin=%q flushEOF=%v pendingByte=%d hasPending=%v coalescePending=%v literalizeNextToken=%v lastReadByte=%d canUnread=%v", file.sharedIO, file.eof, file.pendingErr, file.pendingDataEOF, file.observedDataEOF, file.dataEOFOrigin, file.flushEOF, file.pendingByte, file.hasPending, file.coalescePending, file.literalizeNextToken, file.lastReadByte, file.canUnread)
		}
		if file.Access() != FileReadWrite || !file.IsClosed() || closer.calls != 1 {
			t.Fatalf("Access=%v closed=%v close calls=%d; want ReadWrite, true, 1", file.Access(), file.IsClosed(), closer.calls)
		}
	})

	t.Run("concurrent Close calls close the endpoint once", func(t *testing.T) {
		closer := &blockingFileCloser{started: make(chan struct{}), release: make(chan struct{})}
		file, err := NewFile(nil, &bytes.Buffer{}, closer, FileWriteOnly)
		if err != nil { t.Fatal(err) }
		results := make(chan error, 2)
		go func() { results <- file.Close() }()
		<-closer.started
		go func() { results <- file.Close() }()
		close(closer.release)
		for i := 0; i < 2; i++ {
			if err := <-results; err != nil {
				t.Fatalf("concurrent Close %d: %v", i+1, err)
			}
		}
		if closer.calls != 1 || !file.IsClosed() {
			t.Fatalf("closer calls = %d, closed = %v; want 1, true", closer.calls, file.IsClosed())
		}
	})

	t.Run("close serializes behind an in-flight read", func(t *testing.T) {
		reader := &blockingFileReader{
			started: make(chan struct{}),
			release: make(chan struct{}),
		}
		closer := &countingFileCloser{}
		file, err := NewFile(reader, nil, closer, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		readResult := make(chan error, 1)
		go func() {
			var one [1]byte
			n, err := file.Read(one[:])
			if err == nil && (n != 1 || one[0] != 'x') {
				err = fmt.Errorf("Read() = %d, %q, nil; want 1, x", n, one[0])
			}
			readResult <- err
		}()
		<-reader.started
		closeResult := make(chan error, 1)
		go func() {
			closeResult <- file.Close()
		}()
		close(reader.release)
		if err := <-readResult; err != nil {
			t.Fatalf("in-flight Read: %v", err)
		}
		if err := <-closeResult; err != nil {
			t.Fatalf("Close after Read: %v", err)
		}
		if closer.calls != 1 || !file.IsClosed() {
			t.Fatalf("closer calls = %d, closed = %v; want 1, true", closer.calls, file.IsClosed())
		}
	})

	t.Run("close serializes behind an in-flight write", func(t *testing.T) {
		writer := &blockingFileWriter{
			started: make(chan struct{}),
			release: make(chan struct{}),
		}
		closer := &countingFileCloser{}
		file, err := NewFile(nil, writer, closer, FileWriteOnly)
		if err != nil {
			t.Fatal(err)
		}
		writeResult := make(chan error, 1)
		go func() {
			n, err := file.Write([]byte("payload"))
			if err == nil && n != len("payload") {
				err = fmt.Errorf("Write() = %d, nil; want %d", n, len("payload"))
			}
			writeResult <- err
		}()
		<-writer.started
		closeResult := make(chan error, 1)
		go func() {
			closeResult <- file.Close()
		}()
		close(writer.release)
		if err := <-writeResult; err != nil {
			t.Fatalf("in-flight Write: %v", err)
		}
		if err := <-closeResult; err != nil {
			t.Fatalf("Close after Write: %v", err)
		}
		if closer.calls != 1 || !file.IsClosed() {
			t.Fatalf("closer calls = %d, closed = %v; want 1, true", closer.calls, file.IsClosed())
		}
	})
}

func TestFileConcurrentStateQueriesAndClose(t *testing.T) {
	file, err := NewFile(strings.NewReader("input"), &bytes.Buffer{}, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	const workers = 16
	start := make(chan struct{})
	var wg sync.WaitGroup
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			<-start
			for j := 0; j < 100; j++ {
				_ = file.Access()
				_ = file.CanRead()
				_ = file.CanWrite()
				_ = file.IsClosed()
			}
		}()
	}
	close(start)
	if err := file.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	wg.Wait()

	if file.CanRead() || file.CanWrite() || !file.IsClosed() {
		t.Fatalf("terminal state: CanRead=%v CanWrite=%v IsClosed=%v; want false, false, true",
			file.CanRead(), file.CanWrite(), file.IsClosed())
	}
}

func TestFilePublicMethodsAfterClose(t *testing.T) {
	stream := bytes.NewBufferString("input")
	closer := &countingFileCloser{}
	file, err := NewFile(stream, stream, closer, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 0 || err == nil || !strings.Contains(err.Error(), "closed") {
		t.Errorf("Read after Close = %d, %v; want closed-file error", n, err)
	}
	if available, err := file.BytesAvailable(); available != -1 || err == nil || !strings.Contains(err.Error(), "closed") {
		t.Errorf("BytesAvailable after Close = %d, %v; want -1 and closed-file error", available, err)
	}
	if err := file.UnreadByte(); err == nil || !strings.Contains(err.Error(), "closed") {
		t.Errorf("UnreadByte after Close = %v; want closed-file error", err)
	}
	if n, err := file.Write([]byte("output")); n != 0 || err == nil || !strings.Contains(err.Error(), "closed") {
		t.Errorf("Write after Close = %d, %v; want closed-file error", n, err)
	}
	if err := file.Flush(); err == nil || !strings.Contains(err.Error(), "closed") {
		t.Errorf("Flush after Close = %v; want closed-file error", err)
	}
	if file.Access() != FileReadWrite || file.CanRead() || file.CanWrite() || !file.IsClosed() {
		t.Errorf("post-close queries: access=%v canRead=%v canWrite=%v closed=%v; want ReadWrite,false,false,true",
			file.Access(), file.CanRead(), file.CanWrite(), file.IsClosed())
	}
	if closer.calls != 1 {
		t.Errorf("underlying Close calls = %d; want 1", closer.calls)
	}
	if stream.String() != "input" {
		t.Errorf("underlying stream changed after Close: %q", stream.String())
	}
}


func TestFileOperationErrorIdentity(t *testing.T) {
	t.Run("Read defers wrapped error without losing identity", func(t *testing.T) {
		cause := errors.New("reader root cause")
		reader := &sequenceFileReader{results: []fileReadResult{{
			data: []byte("payload"),
			err:  fmt.Errorf("reader context: %w", cause),
		}}}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		buf := make([]byte, len("payload"))
		if n, err := file.Read(buf); n != len(buf) || err != nil || string(buf) != "payload" {
			t.Fatalf("first Read = %d, %v, %q; want payload with nil error", n, err, buf)
		}
		if n, err := file.Read(buf); n != 0 || !errors.Is(err, cause) || !strings.Contains(err.Error(), "reader context") {
			t.Fatalf("deferred Read = %d, %v; want wrapped reader cause", n, err)
		}
	})

	t.Run("Write returns wrapped error identity", func(t *testing.T) {
		cause := errors.New("writer root cause")
		writer := &errorContractWriter{count: 1, err: fmt.Errorf("writer context: %w", cause)}
		file, err := NewFile(nil, writer, nil, FileWriteOnly)
		if err != nil {
			t.Fatal(err)
		}
		if n, err := file.Write([]byte("xy")); n != 1 || !errors.Is(err, cause) || !strings.Contains(err.Error(), "writer context") {
			t.Fatalf("Write = %d, %v; want partial count and wrapped writer cause", n, err)
		}
	})

	t.Run("short Write preserves standard sentinel", func(t *testing.T) {
		writer := &errorContractWriter{count: 1}
		file, err := NewFile(nil, writer, nil, FileWriteOnly)
		if err != nil {
			t.Fatal(err)
		}
		if n, err := file.Write([]byte("xy")); n != 1 || !errors.Is(err, io.ErrShortWrite) {
			t.Fatalf("Write = %d, %v; want partial count and io.ErrShortWrite", n, err)
		}
	})

	t.Run("Flush returns wrapped error identity", func(t *testing.T) {
		cause := errors.New("flush root cause")
		writer := &flushTestWriter{flushErr: fmt.Errorf("flush context: %w", cause)}
		file, err := NewFile(nil, writer, nil, FileWriteOnly)
		if err != nil {
			t.Fatal(err)
		}
		if err := file.Flush(); !errors.Is(err, cause) || !strings.Contains(err.Error(), "flush context") {
			t.Fatalf("Flush = %v; want wrapped flush cause", err)
		}
	})
}

func TestFileClosePreservesNestedFlushAndCloseErrorCauses(t *testing.T) {
	flushCause := errors.New("flush root cause")
	closeCause := errors.New("close root cause")
	writer := &flushTestWriter{flushErr: fmt.Errorf("flush wrapper: %w", flushCause)}
	closer := &countingFileCloser{err: fmt.Errorf("close wrapper: %w", closeCause)}
	file, err := NewFile(nil, writer, closer, FileWriteOnly)
	if err != nil {
		t.Fatal(err)
	}
	file.MarkReadLineErrorRecovery()
	if err := file.CloseError(); err != nil {
		t.Fatalf("CloseError before first Close = %v; want nil", err)
	}

	closeErr := file.Close()
	if !errors.Is(closeErr, flushCause) {
		t.Errorf("Close error %v does not preserve nested flush cause %v", closeErr, flushCause)
	}
	if !errors.Is(closeErr, closeCause) {
		t.Errorf("Close error %v does not preserve nested close cause %v", closeErr, closeCause)
	}
	if !strings.Contains(closeErr.Error(), "flush wrapper") || !strings.Contains(closeErr.Error(), "close wrapper") {
		t.Errorf("Close error %q does not retain both contextual wrappers", closeErr)
	}
	cachedErr := file.CloseError()
	if !errors.Is(cachedErr, flushCause) || !errors.Is(cachedErr, closeCause) ||
		!strings.Contains(cachedErr.Error(), "flush wrapper") || !strings.Contains(cachedErr.Error(), "close wrapper") {
		t.Errorf("CloseError() = %v; want both original nested causes and wrappers", cachedErr)
	}
	if writer.flushes != 1 || closer.calls != 1 || !file.IsClosed() {
		t.Errorf("flushes=%d close calls=%d closed=%v; want 1, 1, true", writer.flushes, closer.calls, file.IsClosed())
	}
	if file.literalizeNextToken {
		t.Error("combined Flush/Close failure retained readline recovery marker")
	}
	if file.reader != nil || file.writer != nil || file.closer != nil {
		t.Errorf("combined Flush/Close failure retained endpoints: reader=%v writer=%v closer=%v", file.reader, file.writer, file.closer)
	}
	if err := file.Close(); err != nil {
		t.Errorf("idempotent Close = %v; want nil", err)
	}
	if got := file.CloseError(); !errors.Is(got, flushCause) || !errors.Is(got, closeCause) {
		t.Errorf("CloseError() after idempotent Close = %v; want cached original failure", got)
	}
}



func TestFileReadRestoresPushbackAfterInvalidReaderCount(t *testing.T) {
	file, err := NewFile(&sequenceThenInvalidReader{first: []byte("a"), invalid: true}, nil, nil, FileReadOnly)
	if err != nil {
		t.Fatal(err)
	}
	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatal(err)
	}
	var two [2]byte
	if n, err := file.Read(two[:]); n != 0 || err == nil || !strings.Contains(err.Error(), "invalid count") {
		t.Fatalf("Read with pending pushback and invalid endpoint count = %d, %v; want invalid-count error", n, err)
	}
	if n, err := file.Read(two[:]); n != 2 || err != nil || string(two[:]) != "ab" {
		t.Fatalf("Read after invalid-count recovery = %d, %q, %v; want 2, ab, nil", n, two[:], err)
	}
}

func TestReadWriteFileSharedPushbackCoalescingRestoresAfterInvalidReaderCount(t *testing.T) {
	stream := &sequenceThenInvalidReader{first: []byte("a"), invalid: true}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte: %v", err)
	}
	if n, err := file.Write([]byte("b")); n != 1 || err != nil {
		t.Fatalf("shared Write = %d, %v; want 1, nil", n, err)
	}
	if !file.hasPending || file.pendingByte != 'a' || !file.coalescePending {
		t.Fatalf("state before invalid Read: pending=%v byte=%q coalesce=%v; want retained pushback and coalescing",
			file.hasPending, file.pendingByte, file.coalescePending)
	}

	var combined [2]byte
	if n, err := file.Read(combined[:]); n != 0 || err == nil || !strings.Contains(err.Error(), "invalid count") {
		t.Fatalf("shared Read with invalid endpoint count = %d, %q, %v; want invalid-count error", n, combined[:n], err)
	}
	if !file.hasPending || file.pendingByte != 'a' || !file.coalescePending || file.IsClosed() {
		t.Fatalf("state after invalid Read: pending=%v byte=%q coalesce=%v closed=%v; want pushback/coalescing retained and file open",
			file.hasPending, file.pendingByte, file.coalescePending, file.IsClosed())
	}

	if n, err := file.Read(combined[:]); n != 2 || err != nil || string(combined[:]) != "ab" {
		t.Fatalf("shared Read after invalid-count recovery = %d, %q, %v; want 2, ab, nil", n, combined[:n], err)
	}
	if file.hasPending || file.coalescePending {
		t.Fatalf("state after recovered coalesced Read: pending=%v coalesce=%v; want both cleared", file.hasPending, file.coalescePending)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after recovered data = %d, %v; want EOF", n, err)
	}
}

type sequenceThenInvalidReader struct {
	first []byte
	appended []byte
	calls int
	invalid bool
}

func (r *sequenceThenInvalidReader) Read(p []byte) (int, error) {
	r.calls++
	if r.calls == 1 {
		return copy(p, r.first), nil
	}
	if r.invalid && r.calls == 2 {
		return len(p) + 1, nil
	}
	if len(r.appended) > 0 {
		n := copy(p, r.appended)
		r.appended = r.appended[n:]
		return n, nil
	}
	if r.calls == 3 {
		return copy(p, []byte("b")), nil
	}
	return 0, io.EOF
}

func (r *sequenceThenInvalidReader) Write(p []byte) (int, error) {
	r.appended = append(r.appended, p...)
	return len(p), nil
}


func TestFileReadDataAndEOFState(t *testing.T) {
	t.Run("EOF origin is first-writer-wins within an input epoch", func(t *testing.T) {
		reader := &dataAndErrorReader{data: []byte("x"), err: io.EOF}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		var first [1]byte
		if n, readErr := file.Read(first[:]); n != 1 || readErr != nil || first[0] != 'x' {
			t.Fatalf("initial Read = %d, %q, %v; want 1, x, nil", n, first[0], readErr)
		}
		if n, readErr := file.Read(first[:]); n != 0 || readErr != io.EOF {
			t.Fatalf("EOF observation Read = %d, %v; want 0, EOF", n, readErr)
		}
		file.MarkEOFOrigin("")
		if got := file.DataEOFOrigin(); got != "" {
			t.Fatalf("empty MarkEOFOrigin changed origin to %q", got)
		}
		file.MarkEOFOrigin("readline")
		file.MarkEOFOrigin("token")
		if got := file.DataEOFOrigin(); got != "readline" {
			t.Fatalf("first EOF observer origin = %q; want readline", got)
		}

		dataFile, err := NewFile(&dataAndErrorReader{data: []byte("y"), err: io.EOF}, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, readErr := dataFile.Read(one[:]); n != 1 || readErr != nil || one[0] != 'y' {
			t.Fatalf("Read data+EOF = %d, %q, %v; want 1, y, nil", n, one[0], readErr)
		}
		dataFile.MarkDataEOFOrigin("token")
		dataFile.MarkDataEOFOrigin("readline")
		dataFile.MarkEOFOrigin("later")
		if got := dataFile.DataEOFOrigin(); got != "token" {
			t.Fatalf("data EOF origin = %q; want first token owner", got)
		}
		if err := dataFile.Close(); err != nil {
			t.Fatal(err)
		}
		if got := dataFile.DataEOFOrigin(); got != "" {
			t.Fatalf("closed file EOF origin = %q; want empty", got)
		}
	})
	t.Run("pushback remains available before deferred EOF", func(t *testing.T) {
		reader := &dataAndErrorReader{data: []byte("ab"), err: io.EOF}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}

		var data [2]byte
		if n, err := file.Read(data[:]); n != 2 || err != nil || string(data[:]) != "ab" {
			t.Fatalf("Read data with EOF = %d, %q, %v; want 2, ab, nil", n, data, err)
		}
		if !file.HasDeferredDataEOF() || file.HasPendingByte() {
			t.Fatalf("after data+EOF: deferred=%v pendingByte=%v; want true,false", file.HasDeferredDataEOF(), file.HasPendingByte())
		}
		if available, err := file.BytesAvailable(); available != -1 || err != nil {
			t.Fatalf("BytesAvailable before pushback = %d, %v; want -1, nil", available, err)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatalf("UnreadByte after data+EOF = %v", err)
		}
		if !file.HasPendingByte() || !file.HasDeferredDataEOF() {
			t.Fatalf("after UnreadByte: pendingByte=%v deferred=%v; want true,true", file.HasPendingByte(), file.HasDeferredDataEOF())
		}
		if available, err := file.BytesAvailable(); available != 1 || err != nil {
			t.Fatalf("BytesAvailable with pushed-back byte = %d, %v; want 1, nil", available, err)
		}

		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'b' {
			t.Fatalf("Read pushed-back byte = %d, %q, %v; want 1, b, nil", n, one[0], err)
		}
		if file.HasPendingByte() || !file.HasDeferredDataEOF() {
			t.Fatalf("after consuming pushback: pendingByte=%v deferred=%v; want false,true", file.HasPendingByte(), file.HasDeferredDataEOF())
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read deferred EOF = %d, %v; want 0, EOF", n, err)
		}
		if file.HasDeferredDataEOF() || file.HasPendingByte() {
			t.Fatalf("after deferred EOF delivery: deferred=%v pendingByte=%v; want false,false", file.HasDeferredDataEOF(), file.HasPendingByte())
		}
		if available, err := file.BytesAvailable(); available != -1 || err != nil {
			t.Fatalf("BytesAvailable after EOF = %d, %v; want -1, nil", available, err)
		}
	})

	t.Run("input Flush discards pushback without losing EOF", func(t *testing.T) {
		reader := &dataAndErrorReader{data: []byte("ab"), err: io.EOF}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		var data [2]byte
		if n, err := file.Read(data[:]); n != 2 || err != nil || string(data[:]) != "ab" {
			t.Fatalf("Read data with EOF = %d, %q, %v; want 2, ab, nil", n, data, err)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatalf("UnreadByte before Flush: %v", err)
		}
		if err := file.Flush(); err != nil {
			t.Fatalf("Flush after data+EOF: %v", err)
		}
		if available, err := file.BytesAvailable(); available != -1 || err != nil {
			t.Fatalf("BytesAvailable after Flush = %d, %v; want -1, nil", available, err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after Flush = %d, %v; want 0, EOF", n, err)
		}
	})

	t.Run("larger read returns pushed-back byte before deferred EOF", func(t *testing.T) {
		reader := &dataAndErrorReader{data: []byte("ab"), err: io.EOF}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		var data [2]byte
		if n, err := file.Read(data[:]); n != 2 || err != nil || string(data[:]) != "ab" {
			t.Fatalf("initial Read = %d, %q, %v; want 2, ab, nil", n, data, err)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatalf("UnreadByte: %v", err)
		}
		var larger [8]byte
		if n, err := file.Read(larger[:]); n != 1 || err != nil || larger[0] != 'b' {
			t.Fatalf("Read pushed-back byte into larger buffer = %d, %q, %v; want 1, b, nil", n, larger[:n], err)
		}
		if n, err := file.Read(larger[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after pushed-back byte = %d, %v; want deferred EOF", n, err)
		}
	})

}


func TestReadWriteFileWriteBeforeDeferredEOFObservation(t *testing.T) {
	stream := &sharedEOFAppendStream{data: []byte("a")}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("initial data+EOF Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if !file.eof || file.pendingErr != io.EOF {
		t.Fatalf("state after data+EOF = eof %v, pendingErr %v; want latched EOF", file.eof, file.pendingErr)
	}
	if n, err := file.Write([]byte("b")); n != 1 || err != nil {
		t.Fatalf("Write before deferred EOF observation = %d, %v; want 1, nil", n, err)
	}
	if file.eof || file.pendingErr != nil {
		t.Fatalf("state after shared append = eof %v, pendingErr %v; want cleared EOF", file.eof, file.pendingErr)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 1 {
		t.Fatalf("BytesAvailable after append = %d, %v; want 1, nil", available, err)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'b' {
		t.Fatalf("Read appended byte = %d, %q, %v; want 1, b, nil", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after appended byte = %d, %v; want EOF", n, err)
	}
}


// sharedEOFAppendPartialWriter exposes a shared reader/writer endpoint whose
// Write can append a prefix and still report an error.
type sharedEOFAppendPartialWriter struct {
	*sharedEOFAppendStream
	writeLimit int
	writeErr   error
}

func (s *sharedEOFAppendPartialWriter) Write(p []byte) (int, error) {
	n := len(p)
	if s.writeLimit >= 0 && n > s.writeLimit {
		n = s.writeLimit
	}
	s.data = append(s.data, p[:n]...)
	return n, s.writeErr
}


func TestReadWriteFilePartialWriteAndDeferredEOF(t *testing.T) {
	t.Run("successful prefix with error clears deferred EOF", func(t *testing.T) {
		writeErr := errors.New("partial shared write")
		stream := &sharedEOFAppendPartialWriter{
			sharedEOFAppendStream: &sharedEOFAppendStream{data: []byte("a")},
			writeLimit:            1,
			writeErr:              writeErr,
		}
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("initial data+EOF Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if n, err := file.Write([]byte("bc")); n != 1 || !errors.Is(err, writeErr) {
			t.Fatalf("partial Write = %d, %v; want 1 and original write error", n, err)
		}
		if file.eof || file.pendingErr != nil {
			t.Fatalf("state after partial append = eof %v, pendingErr %v; want cleared EOF", file.eof, file.pendingErr)
		}
		if available, err := file.BytesAvailable(); err != nil || available != 1 {
			t.Fatalf("BytesAvailable after partial append = %d, %v; want 1, nil", available, err)
		}
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'b' {
			t.Fatalf("Read appended prefix = %d, %q, %v; want 1, b, nil", n, one[0], err)
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after appended prefix = %d, %v; want EOF", n, err)
		}
	})

	t.Run("zero-byte failed write preserves deferred EOF", func(t *testing.T) {
		writeErr := errors.New("zero-byte shared write")
		stream := &sharedEOFAppendPartialWriter{
			sharedEOFAppendStream: &sharedEOFAppendStream{data: []byte("a")},
			writeLimit:            0,
			writeErr:              writeErr,
		}
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("initial data+EOF Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if n, err := file.Write([]byte("b")); n != 0 || !errors.Is(err, writeErr) {
			t.Fatalf("zero-byte Write = %d, %v; want 0 and original write error", n, err)
		}
		if !file.eof || file.pendingErr != io.EOF {
			t.Fatalf("state after zero-byte failed write = eof %v, pendingErr %v; want deferred EOF preserved", file.eof, file.pendingErr)
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read deferred EOF after zero-byte write = %d, %v; want EOF", n, err)
		}
	})
}


func TestReadWriteFileShortSharedWriteClearsDeferredEOF(t *testing.T) {
	stream := &sharedEOFAppendPartialWriter{
		sharedEOFAppendStream: &sharedEOFAppendStream{data: []byte("a")},
		writeLimit:            1,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("initial data+EOF Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if n, err := file.Write([]byte("bc")); n != 1 || !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("short Write = %d, %v; want 1 and io.ErrShortWrite", n, err)
	}
	if file.eof || file.pendingErr != nil {
		t.Fatalf("state after short append = eof %v, pendingErr %v; want cleared EOF", file.eof, file.pendingErr)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 1 {
		t.Fatalf("BytesAvailable after short append = %d, %v; want 1, nil", available, err)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'b' {
		t.Fatalf("Read appended prefix = %d, %q, %v; want 1, b, nil", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after appended prefix = %d, %v; want EOF", n, err)
	}
}


func TestReadWriteFileZeroByteWritesPreserveSharedEOF(t *testing.T) {
	t.Run("zero-byte short write does not reopen reader", func(t *testing.T) {
		stream := &sharedEOFAppendPartialWriter{
			sharedEOFAppendStream: &sharedEOFAppendStream{data: []byte("a")},
			writeLimit:            0,
		}
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("initial data+EOF Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("observe EOF = %d, %v; want EOF", n, err)
		}
		if n, err := file.Write([]byte("b")); n != 0 || !errors.Is(err, io.ErrShortWrite) {
			t.Fatalf("zero-byte Write = %d, %v; want 0 and io.ErrShortWrite", n, err)
		}
		if !file.eof || file.pendingErr != nil {
			t.Fatalf("state after zero-byte Write = eof %v, pendingErr %v; want observed EOF preserved", file.eof, file.pendingErr)
		}
		if available, err := file.BytesAvailable(); err != nil || available != -1 {
			t.Fatalf("BytesAvailable after zero-byte Write = %d, %v; want -1, nil", available, err)
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after zero-byte Write = %d, %v; want stable EOF", n, err)
		}
	})

	t.Run("empty Write does not reopen reader", func(t *testing.T) {
		stream := &sharedEOFAppendPartialWriter{
			sharedEOFAppendStream: &sharedEOFAppendStream{data: []byte("a")},
			writeLimit:            0,
		}
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
			t.Fatalf("initial data+EOF Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("observe EOF = %d, %v; want EOF", n, err)
		}
		if n, err := file.Write(nil); n != 0 || err != nil {
			t.Fatalf("empty Write = %d, %v; want 0, nil", n, err)
		}
		if !file.eof || file.pendingErr != nil {
			t.Fatalf("state after empty Write = eof %v, pendingErr %v; want observed EOF preserved", file.eof, file.pendingErr)
		}
		if available, err := file.BytesAvailable(); err != nil || available != -1 {
			t.Fatalf("BytesAvailable after empty Write = %d, %v; want -1, nil", available, err)
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after empty Write = %d, %v; want stable EOF", n, err)
		}
	})
}


func TestReadWriteFileRetriesSharedOutputFlushBeforeDrainingInput(t *testing.T) {
	flushErr := errors.New("temporary shared output flush failure")
	stream := &sharedFlushAppendStream{
		readable: []byte("input"),
		staged:   []byte("first"),
		flushErr: flushErr,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	if err := file.Flush(); !errors.Is(err, flushErr) {
		t.Fatalf("initial Flush = %v; want %v", err, flushErr)
	}
	if stream.flushes != 1 || stream.readCalls != 0 {
		t.Fatalf("after failed Flush: flushes=%d reads=%d; want 1, 0", stream.flushes, stream.readCalls)
	}
	if got := string(stream.readable); got != "inputfirst" {
		t.Fatalf("readable bytes after publishing failed Flush = %q; want inputfirst", got)
	}
	if file.eof || file.pendingErr != nil {
		t.Fatalf("File state after failed output Flush = eof %v, pendingErr %v; want input state untouched", file.eof, file.pendingErr)
	}

	stream.staged = append(stream.staged, []byte("retry")...)
	stream.flushErr = nil
	if err := file.Flush(); err != nil {
		t.Fatalf("retry Flush = %v; want nil", err)
	}
	if stream.flushes != 2 {
		t.Fatalf("output Flush calls after retry = %d; want 2", stream.flushes)
	}
	if len(stream.readable) != 0 || len(stream.staged) != 0 {
		t.Fatalf("remaining readable/staged data = %q/%q; want both empty after input drain", stream.readable, stream.staged)
	}
	if !file.eof || file.pendingErr != io.EOF {
		t.Fatalf("File state after successful retry Flush = eof %v, pendingErr %v; want EOF latched", file.eof, file.pendingErr)
	}
	if available, err := file.BytesAvailable(); err != nil || available != -1 {
		t.Fatalf("BytesAvailable after retry Flush = %d, %v; want -1, nil", available, err)
	}
	var one [1]byte
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after retry Flush = %d, %v; want stable EOF", n, err)
	}
}


func TestFileCloseAfterSuccessfulSharedFlushDoesNotRedrainInput(t *testing.T) {
	stream := &sharedFlushAppendStream{
		staged: []byte("payload"),
	}
	file, err := NewFile(stream, stream, stream, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	if err := file.Flush(); err != nil {
		t.Fatalf("initial Flush = %v; want nil", err)
	}
	if stream.flushes != 1 || string(stream.readBytes) != "payload" ||
		len(stream.readable) != 0 || len(stream.staged) != 0 {
		t.Fatalf("after initial Flush: flushes=%d readBytes=%q readable=%q staged=%q; want 1, payload, empty, empty",
			stream.flushes, stream.readBytes, stream.readable, stream.staged)
	}
	if !file.eof || file.pendingErr != io.EOF {
		t.Fatalf("state after initial Flush: eof=%v pendingErr=%v; want EOF latched", file.eof, file.pendingErr)
	}
	readsBeforeClose := stream.readCalls

	if err := file.Close(); err != nil {
		t.Fatalf("Close after successful Flush = %v; want nil", err)
	}
	if stream.flushes != 2 || stream.closeCalls != 1 {
		t.Fatalf("endpoint calls after Close: Flush=%d Close=%d; want 2, 1",
			stream.flushes, stream.closeCalls)
	}
	if stream.readCalls != readsBeforeClose || string(stream.readBytes) != "payload" {
		t.Fatalf("Close performed extra input reads: readCalls=%d (before %d), readBytes=%q; want no redrain",
			stream.readCalls, readsBeforeClose, stream.readBytes)
	}
	if !file.IsClosed() || file.reader != nil || file.writer != nil || file.closer != nil ||
		file.sharedIO || file.eof || file.pendingErr != nil || file.pendingByte != 0 ||
		file.hasPending || file.canUnread || file.lastReadByte != 0 {
		t.Fatalf("state after Close: closed=%v reader=%v writer=%v closer=%v shared=%v eof=%v pendingErr=%v pendingByte=%q hasPending=%v canUnread=%v lastReadByte=%q",
			file.IsClosed(), file.reader, file.writer, file.closer, file.sharedIO, file.eof,
			file.pendingErr, file.pendingByte, file.hasPending, file.canUnread, file.lastReadByte)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("repeated Close = %v; want nil", err)
	}
	if stream.flushes != 2 || stream.closeCalls != 1 {
		t.Fatalf("repeated Close retried endpoint operations: Flush=%d Close=%d; want 2, 1",
			stream.flushes, stream.closeCalls)
	}
}

func TestFileCloseReleasesSharedPushbackAndDeferredEOF(t *testing.T) {
	stream := &sharedFlushAppendStream{
		readable:    []byte("x"),
		eofWithData: true,
	}
	file, err := NewFile(stream, stream, stream, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'x' {
		t.Fatalf("Read data with EOF = %d, %q, %v; want 1, x, nil", n, one[0], err)
	}
	file.MarkDataEOFOrigin("readstring")
	file.MarkReadLineErrorRecovery()
	if !file.observedDataEOF || !file.pendingDataEOF || file.DataEOFOrigin() != "readstring" || !file.literalizeNextToken {
		t.Fatalf("terminal metadata setup: observed=%v pendingDataEOF=%v origin=%q recovery=%v; want true, true, readstring, true",
			file.observedDataEOF, file.pendingDataEOF, file.DataEOFOrigin(), file.literalizeNextToken)
	}
	if !file.eof || file.pendingErr != io.EOF {
		t.Fatalf("deferred EOF setup: eof=%v pendingErr=%v; want true, EOF", file.eof, file.pendingErr)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte before Close = %v; want nil", err)
	}
	if !file.hasPending || file.pendingByte != 'x' {
		t.Fatalf("pushback setup: hasPending=%v pendingByte=%q; want true, x", file.hasPending, file.pendingByte)
	}

	if err := file.Close(); err != nil {
		t.Fatalf("Close = %v; want nil", err)
	}
	if stream.flushes != 1 || stream.closeCalls != 1 || stream.readCalls != 1 {
		t.Fatalf("endpoint calls: Flush=%d Close=%d Read=%d; want 1, 1, 1",
			stream.flushes, stream.closeCalls, stream.readCalls)
	}
	if !file.IsClosed() || file.reader != nil || file.writer != nil || file.closer != nil ||
		file.sharedIO || file.eof || file.pendingErr != nil || file.pendingDataEOF ||
		file.observedDataEOF || file.dataEOFOrigin != "" || file.flushEOF ||
		file.pendingByte != 0 || file.hasPending || file.coalescePending ||
		file.literalizeNextToken || file.canUnread || file.lastReadByte != 0 {
		t.Fatalf("state after Close: closed=%v reader=%v writer=%v closer=%v shared=%v eof=%v pendingErr=%v pendingDataEOF=%v observedDataEOF=%v dataEOFOrigin=%q flushEOF=%v pendingByte=%q hasPending=%v coalescePending=%v literalizeNextToken=%v canUnread=%v lastReadByte=%q",
			file.IsClosed(), file.reader, file.writer, file.closer, file.sharedIO, file.eof,
			file.pendingErr, file.pendingDataEOF, file.observedDataEOF, file.dataEOFOrigin,
			file.flushEOF, file.pendingByte, file.hasPending, file.coalescePending,
			file.literalizeNextToken, file.canUnread, file.lastReadByte)
	}
	if n, err := file.Read(one[:]); n != 0 || err == nil || !strings.Contains(err.Error(), "closed") {
		t.Fatalf("Read after Close = %d, %v; want closed-file error", n, err)
	}
	if err := file.UnreadByte(); err == nil || !strings.Contains(err.Error(), "closed") {
		t.Fatalf("UnreadByte after Close = %v; want closed-file error", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("repeated Close = %v; want nil", err)
	}
	if stream.flushes != 1 || stream.closeCalls != 1 || stream.readCalls != 1 {
		t.Fatalf("repeated Close changed endpoint calls: Flush=%d Close=%d Read=%d; want 1, 1, 1",
			stream.flushes, stream.closeCalls, stream.readCalls)
	}
}

func TestFileCloseReleasesSharedPushbackState(t *testing.T) {
	stream := &sharedFlushAppendStream{readable: []byte("x")}
	file, err := NewFile(stream, stream, stream, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'x' {
		t.Fatalf("Read before UnreadByte = %d, %q, %v; want 1, x, nil", n, one[0], err)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte before Close = %v; want nil", err)
	}
	if !file.hasPending || file.pendingByte != 'x' {
		t.Fatalf("pushback setup: hasPending=%v pendingByte=%q; want true, x", file.hasPending, file.pendingByte)
	}

	if err := file.Close(); err != nil {
		t.Fatalf("Close = %v; want nil", err)
	}
	if stream.flushes != 1 || stream.closeCalls != 1 || stream.readCalls != 1 {
		t.Fatalf("endpoint calls: Flush=%d Close=%d Read=%d; want 1, 1, 1",
			stream.flushes, stream.closeCalls, stream.readCalls)
	}
	if !file.IsClosed() || file.reader != nil || file.writer != nil || file.closer != nil ||
		file.sharedIO || file.eof || file.pendingErr != nil || file.pendingByte != 0 ||
		file.hasPending || file.canUnread || file.lastReadByte != 0 {
		t.Fatalf("state after Close: closed=%v reader=%v writer=%v closer=%v shared=%v eof=%v pendingErr=%v pendingByte=%q hasPending=%v canUnread=%v lastReadByte=%q",
			file.IsClosed(), file.reader, file.writer, file.closer, file.sharedIO, file.eof,
			file.pendingErr, file.pendingByte, file.hasPending, file.canUnread, file.lastReadByte)
	}
	if n, err := file.Read(one[:]); n != 0 || err == nil || !strings.Contains(err.Error(), "closed") {
		t.Fatalf("Read after Close = %d, %v; want closed-file error", n, err)
	}
	if err := file.UnreadByte(); err == nil || !strings.Contains(err.Error(), "closed") {
		t.Fatalf("UnreadByte after Close = %v; want closed-file error", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("repeated Close = %v; want nil", err)
	}
	if stream.flushes != 1 || stream.closeCalls != 1 || stream.readCalls != 1 {
		t.Fatalf("repeated Close changed endpoint calls: Flush=%d Close=%d Read=%d; want 1, 1, 1",
			stream.flushes, stream.closeCalls, stream.readCalls)
	}
}

func TestFileClosePreservesOnlyPartialSharedFlushError(t *testing.T) {
	flushErr := errors.New("shared flush failed after partial publication")
	stream := &sharedFlushAppendStream{
		staged:     []byte("tail"),
		flushErr:   flushErr,
		flushLimit: 2,
	}
	file, err := NewFile(stream, stream, stream, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	gotErr := file.Close()
	if !errors.Is(gotErr, flushErr) {
		t.Fatalf("Close error = %v; want original Flush error", gotErr)
	}
	if strings.Contains(gotErr.Error(), "close") {
		t.Fatalf("Close error unexpectedly contains a close failure: %v", gotErr)
	}
	if stream.flushes != 1 || stream.closeCalls != 1 {
		t.Fatalf("endpoint calls: Flush=%d Close=%d; want 1, 1", stream.flushes, stream.closeCalls)
	}
	if stream.closeReadable != "ta" || string(stream.staged) != "il" {
		t.Fatalf("partial publication at Close: readable=%q staged=%q; want ta/il",
			stream.closeReadable, stream.staged)
	}
	if stream.readCalls != 0 {
		t.Fatalf("Close performed %d input reads; want no input drain", stream.readCalls)
	}
	if !file.IsClosed() || file.reader != nil || file.writer != nil || file.closer != nil ||
		file.sharedIO || file.eof || file.pendingErr != nil || file.pendingByte != 0 ||
		file.hasPending || file.canUnread || file.lastReadByte != 0 {
		t.Fatalf("state after Close: closed=%v reader=%v writer=%v closer=%v shared=%v eof=%v pendingErr=%v pendingByte=%q hasPending=%v canUnread=%v lastReadByte=%q",
			file.IsClosed(), file.reader, file.writer, file.closer, file.sharedIO, file.eof,
			file.pendingErr, file.pendingByte, file.hasPending, file.canUnread, file.lastReadByte)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("repeated Close = %v; want nil", err)
	}
	if stream.flushes != 1 || stream.closeCalls != 1 {
		t.Fatalf("repeated Close retried endpoint operations: Flush=%d Close=%d; want 1, 1",
			stream.flushes, stream.closeCalls)
	}
}

func TestFileCloseJoinsSharedPartialFlushAndEndpointCloseErrors(t *testing.T) {
	flushErr := errors.New("shared flush failed after partial publication")
	closeErr := errors.New("shared endpoint close failed")
	stream := &sharedFlushAppendStream{
		staged:    []byte("payload"),
		flushErr:  flushErr,
		closeErr:  closeErr,
		flushLimit: 3,
	}
	file, err := NewFile(stream, stream, stream, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	// Seed every read-side terminal bookkeeping field so the failed-Close
	// path proves it releases the complete wrapper state, not just endpoints.
	file.eof = true
	file.pendingErr = io.EOF
	file.pendingDataEOF = true
	file.observedDataEOF = true
	file.dataEOFOrigin = "read"
	file.flushEOF = true
	file.pendingByte = 'x'
	file.hasPending = true
	file.coalescePending = true
	file.lastReadByte = 'y'
	file.canUnread = true
	file.literalizeNextToken = true

	gotErr := file.Close()
	if !errors.Is(gotErr, flushErr) || !errors.Is(gotErr, closeErr) {
		t.Fatalf("Close error = %v; want both flush and endpoint close causes", gotErr)
	}
	if stream.flushes != 1 || stream.closeCalls != 1 {
		t.Fatalf("endpoint calls: Flush=%d Close=%d; want 1, 1", stream.flushes, stream.closeCalls)
	}
	if stream.closeReadable != "pay" || string(stream.staged) != "load" {
		t.Fatalf("partial publication at Close: readable=%q staged=%q; want pay/load",
			stream.closeReadable, stream.staged)
	}
	if stream.readCalls != 0 {
		t.Fatalf("Close performed %d input reads; want no input drain", stream.readCalls)
	}
	if !file.IsClosed() || file.reader != nil || file.writer != nil || file.closer != nil ||
		file.sharedIO || file.eof || file.pendingErr != nil || file.pendingDataEOF ||
		file.observedDataEOF || file.dataEOFOrigin != "" || file.flushEOF ||
		file.pendingByte != 0 || file.hasPending || file.coalescePending ||
		file.canUnread || file.lastReadByte != 0 || file.literalizeNextToken {
		t.Fatalf("state after failed Close was not cleared: closed=%v reader=%v writer=%v closer=%v shared=%v eof=%v pendingErr=%v pendingDataEOF=%v observedDataEOF=%v dataEOFOrigin=%q flushEOF=%v pendingByte=%q hasPending=%v coalescePending=%v canUnread=%v lastReadByte=%q literalizeNextToken=%v",
			file.IsClosed(), file.reader, file.writer, file.closer, file.sharedIO, file.eof,
			file.pendingErr, file.pendingDataEOF, file.observedDataEOF, file.dataEOFOrigin,
			file.flushEOF, file.pendingByte, file.hasPending, file.coalescePending,
			file.canUnread, file.lastReadByte, file.literalizeNextToken)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("repeated Close = %v; want nil", err)
	}
	if stream.flushes != 1 || stream.closeCalls != 1 {
		t.Fatalf("repeated Close retried endpoint operations: Flush=%d Close=%d; want 1, 1",
			stream.flushes, stream.closeCalls)
	}
}

func TestFileCloseReleasesDeferredInputStateWithoutDraining(t *testing.T) {
	readErr := errors.New("deferred input read failure")
	reader := &sequenceFileReader{results: []fileReadResult{
		{data: []byte("a"), err: readErr},
	}}
	writer := &flushTestWriter{}
	closer := &countingFileCloser{}
	file, err := NewFile(reader, writer, closer, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("Read before Close = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if !errors.Is(file.pendingErr, readErr) {
		t.Fatalf("deferred input error = %v; want %v", file.pendingErr, readErr)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte before Close: %v", err)
	}
	if !file.hasPending || !file.canUnread {
		t.Fatalf("input wrapper state before Close: hasPending=%v canUnread=%v; want both true", file.hasPending, file.canUnread)
	}

	if err := file.Close(); err != nil {
		t.Fatalf("Close = %v; want nil (deferred read error is not a Close error)", err)
	}
	if writer.flushes != 1 || closer.calls != 1 {
		t.Fatalf("Flush calls = %d, endpoint Close calls = %d; want 1, 1", writer.flushes, closer.calls)
	}
	if reader.readCalls != 1 {
		t.Fatalf("reader Read calls = %d; want exactly 1 (Close must not drain input)", reader.readCalls)
	}
	if file.reader != nil || file.writer != nil || file.closer != nil {
		t.Fatalf("endpoints retained after Close: reader=%T writer=%T closer=%T", file.reader, file.writer, file.closer)
	}
	if file.sharedIO || file.eof || file.pendingErr != nil || file.pendingByte != 0 || file.hasPending || file.lastReadByte != 0 || file.canUnread {
		t.Fatal("deferred input or pushback state retained after Close")
	}
	if err := file.Close(); err != nil {
		t.Fatalf("repeated Close = %v; want nil", err)
	}
	if writer.flushes != 1 || closer.calls != 1 {
		t.Fatalf("repeated Close retried endpoint operations: Flush=%d Close=%d; want 1, 1", writer.flushes, closer.calls)
	}
}


func TestFileCloseSerializesWaitingReadBehindCloseFlush(t *testing.T) {
	flusher := &blockingFileFlusher{
		started: make(chan struct{}),
		release: make(chan struct{}),
	}
	closer := &countingFileCloser{}
	file, err := NewFile(strings.NewReader("input"), flusher, closer, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	closeResult := make(chan error, 1)
	go func() { closeResult <- file.Close() }()
	<-flusher.started

	readStarted := make(chan struct{})
	readResult := make(chan error, 1)
	go func() {
		close(readStarted)
		var one [1]byte
		n, err := file.Read(one[:])
		if n != 0 || err == nil || !strings.Contains(err.Error(), "closed") {
			readResult <- fmt.Errorf("Read behind Close = %d, %v; want closed-file error", n, err)
			return
		}
		readResult <- nil
	}()
	<-readStarted

	close(flusher.release)
	if err := <-closeResult; err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := <-readResult; err != nil {
		t.Fatal(err)
	}
	if flusher.calls != 1 || closer.calls != 1 || !file.IsClosed() {
		t.Fatalf("Flush calls=%d Close calls=%d closed=%v; want 1, 1, true", flusher.calls, closer.calls, file.IsClosed())
	}
}


func TestConcurrentFileClosePreservesFirstCloseError(t *testing.T) {
	closeErr := errors.New("concurrent endpoint close failed")
	closer := &blockingFileCloser{
		started: make(chan struct{}),
		release: make(chan struct{}),
		err:     closeErr,
	}
	file, err := NewFile(strings.NewReader(""), nil, closer, FileReadOnly)
	if err != nil {
		t.Fatal(err)
	}

	firstResult := make(chan error, 1)
	go func() { firstResult <- file.Close() }()
	select {
	case <-closer.started:
	case <-time.After(time.Second):
		t.Fatal("first Close did not enter underlying Close")
	}

	secondStarted := make(chan struct{})
	secondResult := make(chan error, 1)
	go func() {
		close(secondStarted)
		secondResult <- file.Close()
	}()
	<-secondStarted

	closeErrorStarted := make(chan struct{})
	closeErrorResult := make(chan error, 1)
	go func() {
		close(closeErrorStarted)
		closeErrorResult <- file.CloseError()
	}()
	<-closeErrorStarted

	select {
	case err := <-secondResult:
		t.Fatalf("second Close completed before first Close released endpoint: %v", err)
	case <-time.After(20 * time.Millisecond):
	}
	select {
	case err := <-closeErrorResult:
		t.Fatalf("CloseError completed before first Close released endpoint: %v", err)
	case <-time.After(20 * time.Millisecond):
	}

	close(closer.release)
	if err := <-firstResult; !errors.Is(err, closeErr) {
		t.Fatalf("first Close = %v; want endpoint error %v", err, closeErr)
	}
	if err := <-secondResult; err != nil {
		t.Fatalf("second Close = %v; want terminal no-op nil", err)
	}
	if err := <-closeErrorResult; !errors.Is(err, closeErr) {
		t.Fatalf("concurrent CloseError() = %v; want preserved first Close error %v", err, closeErr)
	}
	if err := file.CloseError(); !errors.Is(err, closeErr) {
		t.Fatalf("CloseError() = %v; want preserved first Close error %v", err, closeErr)
	}
	if closer.calls != 1 || !file.IsClosed() {
		t.Fatalf("underlying Close calls = %d, closed = %v; want 1, true", closer.calls, file.IsClosed())
	}
}

func TestFileCloseSerializesWaitingWriteWhenEndpointCloseFails(t *testing.T) {
	closeErr := errors.New("blocked endpoint close failed")
	closer := &blockingFileCloser{
		started: make(chan struct{}),
		release: make(chan struct{}),
		err:     closeErr,
	}
	var output bytes.Buffer
	file, err := NewFile(nil, &output, closer, FileWriteOnly)
	if err != nil {
		t.Fatal(err)
	}

	closeResult := make(chan error, 1)
	go func() { closeResult <- file.Close() }()
	<-closer.started

	writeStarted := make(chan struct{})
	writeResult := make(chan error, 1)
	go func() {
		close(writeStarted)
		n, err := file.Write([]byte("late"))
		if n != 0 || err == nil || !strings.Contains(err.Error(), "closed") {
			writeResult <- fmt.Errorf("Write behind Close = %d, %v; want closed-file error", n, err)
			return
		}
		writeResult <- nil
	}()
	<-writeStarted

	close(closer.release)
	if err := <-closeResult; !errors.Is(err, closeErr) {
		t.Fatalf("Close = %v; want endpoint close error %v", err, closeErr)
	}
	if err := <-writeResult; err != nil {
		t.Fatal(err)
	}
	if output.Len() != 0 {
		t.Fatalf("writer received %q after Close began; want no writes", output.String())
	}
	if closer.calls != 1 || !file.IsClosed() {
		t.Fatalf("endpoint Close calls=%d closed=%v; want 1, true", closer.calls, file.IsClosed())
	}
	if err := file.Close(); err != nil {
		t.Fatalf("repeated Close = %v; want nil", err)
	}
	if closer.calls != 1 {
		t.Fatalf("repeated Close called endpoint %d times; want 1", closer.calls)
	}
}


func TestReadWriteFileCloseFlushesAndClosesSingleSharedEndpointOnce(t *testing.T) {
	stream := &sharedFlushAppendStream{readable: []byte("input")}
	file, err := NewFile(stream, stream, stream, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	if !file.sharedIO {
		t.Fatal("shared reader/writer endpoint was not recognized")
	}
	if n, err := file.Write([]byte("output")); n != len("output") || err != nil {
		t.Fatalf("Write = %d, %v; want %d, nil", n, err, len("output"))
	}
	if err := file.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if stream.flushes != 1 || stream.closeCalls != 1 {
		t.Fatalf("shared endpoint Flush calls=%d Close calls=%d; want 1, 1", stream.flushes, stream.closeCalls)
	}
	if stream.closeReadable != "inputoutput" {
		t.Fatalf("data visible at endpoint Close = %q; want %q", stream.closeReadable, "inputoutput")
	}
	if stream.readCalls != 0 {
		t.Fatalf("Close unexpectedly read from shared endpoint %d times; want 0", stream.readCalls)
	}
	if file.reader != nil || file.writer != nil || file.closer != nil || file.sharedIO {
		t.Fatal("shared endpoint references or identity state retained after Close")
	}
	if err := file.Close(); err != nil {
		t.Fatalf("repeated Close: %v", err)
	}
	if stream.flushes != 1 || stream.closeCalls != 1 {
		t.Fatalf("repeated Close repeated endpoint operations: Flush=%d Close=%d", stream.flushes, stream.closeCalls)
	}
}


func TestReadWriteFileCloseJoinsFlushAndCloseErrorsOnSharedEndpoint(t *testing.T) {
	flushErr := errors.New("shared endpoint flush failed")
	closeErr := errors.New("shared endpoint close failed")
	stream := &sharedFlushAppendStream{flushErr: flushErr, closeErr: closeErr}
	file, err := NewFile(stream, stream, stream, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	err = file.Close()
	if !errors.Is(err, flushErr) || !errors.Is(err, closeErr) {
		t.Fatalf("Close error = %v; want both shared Flush and Close causes", err)
	}
	if closeError := file.CloseError(); !errors.Is(closeError, flushErr) || !errors.Is(closeError, closeErr) {
		t.Fatalf("CloseError() = %v; want both shared Flush and Close causes", closeError)
	}
	if stream.flushes != 1 || stream.closeCalls != 1 {
		t.Fatalf("shared endpoint Flush calls=%d Close calls=%d; want 1, 1", stream.flushes, stream.closeCalls)
	}
	if !file.IsClosed() || file.reader != nil || file.writer != nil || file.closer != nil || file.sharedIO {
		t.Fatal("failed shared endpoint Close did not leave a fully released terminal File")
	}
	if err := file.Close(); err != nil {
		t.Fatalf("repeated Close = %v; want nil", err)
	}
	if closeError := file.CloseError(); !errors.Is(closeError, flushErr) || !errors.Is(closeError, closeErr) {
		t.Fatalf("CloseError() after repeated Close = %v; want original joined causes", closeError)
	}
	if stream.flushes != 1 || stream.closeCalls != 1 {
		t.Fatalf("repeated Close retried failed endpoint operations: Flush=%d Close=%d", stream.flushes, stream.closeCalls)
	}
}


func TestNewFileRejectedConstructionDoesNotCloseCallerEndpoints(t *testing.T) {
	cases := []struct {
		name   string
		reader io.Reader
		writer io.Writer
		access FileAccess
	}{
		{name: "missing required reader", writer: &bytes.Buffer{}, access: FileReadWrite},
		{name: "missing required writer", reader: strings.NewReader("input"), access: FileReadWrite},
		{name: "invalid access", reader: strings.NewReader("input"), writer: &bytes.Buffer{}, access: FileAccess(255)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			closer := &countingFileCloser{}
			file, err := NewFile(tc.reader, tc.writer, closer, tc.access)
			if err == nil || file != nil {
				t.Fatalf("NewFile() = %#v, %v; want nil file and error", file, err)
			}
			if closer.calls != 0 {
				t.Fatalf("rejected construction closed caller-owned endpoint %d times; want 0", closer.calls)
			}
		})
	}
}

func TestNewFileTypedNilWriterKindsAreRejected(t *testing.T) {
	var function nilFileEndpointFunc
	var mapping nilFileEndpointMap
	var slice nilFileEndpointSlice
	var channel nilFileEndpointChan
	for _, tc := range []struct {
		name   string
		writer io.Writer
	}{
		{name: "func", writer: function},
		{name: "map", writer: mapping},
		{name: "slice", writer: slice},
		{name: "chan", writer: channel},
	} {
		t.Run(tc.name, func(t *testing.T) {
			file, err := NewFile(nil, tc.writer, nil, FileWriteOnly)
			if err == nil || file != nil {
				t.Fatalf("NewFile(typed-nil %s writer) = %#v, %v; want nil file and error", tc.name, file, err)
			}
		})
	}
}


func TestFileFlushDiscardsDataReturnedWithEOF(t *testing.T) {
	reader := &sequenceFileReader{results: []fileReadResult{
		{data: []byte("discard me"), err: io.EOF},
	}}
	file, err := NewFile(reader, nil, nil, FileReadOnly)
	if err != nil {
		t.Fatal(err)
	}

	if err := file.Flush(); err != nil {
		t.Fatalf("Flush with final data and EOF: %v", err)
	}
	if reader.readCalls != 1 {
		t.Fatalf("host Read calls after Flush = %d; want 1", reader.readCalls)
	}
	if !file.eof || file.pendingErr != io.EOF || !file.WasFlushedToEOF() {
		t.Fatalf("state after Flush: eof=%v pendingErr=%v flushEOF=%v; want stable flush-owned EOF",
			file.eof, file.pendingErr, file.WasFlushedToEOF())
	}
	if file.pendingDataEOF || file.HasDeferredDataEOF() {
		t.Fatalf("Flush retained deferred data EOF: pendingDataEOF=%v HasDeferredDataEOF=%v; want false",
			file.pendingDataEOF, file.HasDeferredDataEOF())
	}
	if got := file.DataEOFOrigin(); got != "flushfile" {
		t.Fatalf("DataEOFOrigin after Flush = %q; want flushfile", got)
	}
	if file.IsClosed() {
		t.Fatal("input Flush closed the file")
	}
	if available, err := file.BytesAvailable(); err != nil || available != -1 {
		t.Fatalf("BytesAvailable immediately after Flush = %d, %v; want unknown/exhausted (-1)", available, err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after Flush = %d, %v; want 0, EOF", n, err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != -1 {
		t.Fatalf("BytesAvailable after observing Flush EOF = %d, %v; want unknown/exhausted (-1)", available, err)
	}
	if reader.readCalls != 1 {
		t.Fatalf("host Read calls after observing flushed EOF = %d; want 1", reader.readCalls)
	}
}

func TestFileFlushRetriesAfterReaderReturnsDataAndError(t *testing.T) {
	readErr := errors.New("flush reader returned data with error")
	reader := &sequenceFileReader{results: []fileReadResult{
		{data: []byte("discarded"), err: readErr},
		{data: []byte("remaining")},
		{err: io.EOF},
	}}
	file, err := NewFile(reader, nil, nil, FileReadOnly)
	if err != nil {
		t.Fatal(err)
	}

	if err := file.Flush(); !errors.Is(err, readErr) {
		t.Fatalf("first Flush = %v; want original reader error %v", err, readErr)
	}
	if file.IsClosed() {
		t.Fatal("failed input Flush closed the file")
	}
	if reader.readCalls != 1 {
		t.Fatalf("reader calls after failed Flush = %d; want 1", reader.readCalls)
	}

	if err := file.Flush(); err != nil {
		t.Fatalf("retry Flush: %v", err)
	}
	if reader.readCalls != 3 {
		t.Fatalf("reader calls after successful retry = %d; want 3", reader.readCalls)
	}
	if file.IsClosed() {
		t.Fatal("successful input Flush closed the file")
	}
	var one [1]byte
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after successful retry Flush = %d, %v; want 0, EOF", n, err)
	}
}


func TestReadWriteFileRetriesInputDrainAfterOutputFlush(t *testing.T) {
	readErr := errors.New("temporary input drain failure")
	reader := &sequenceFileReader{results: []fileReadResult{
		{data: []byte("discarded"), err: readErr},
		{data: []byte("remaining")},
		{err: io.EOF},
	}}
	writer := &sharedFlushAppendStream{staged: []byte("output")}
	closer := &countingFileCloser{}
	file, err := NewFile(reader, writer, closer, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	if err := file.Flush(); !errors.Is(err, readErr) {
		t.Fatalf("first Flush = %v; want input reader error %v", err, readErr)
	}
	if writer.flushes != 1 || reader.readCalls != 1 {
		t.Fatalf("after failed Flush: output flushes=%d input reads=%d; want 1, 1", writer.flushes, reader.readCalls)
	}
	if file.IsClosed() || closer.calls != 0 {
		t.Fatal("failed input drain closed the file or its endpoint")
	}
	if file.pendingErr != nil || file.eof {
		t.Fatalf("input state after failed drain: pendingErr=%v eof=%v; want no deferred state", file.pendingErr, file.eof)
	}

	if err := file.Flush(); err != nil {
		t.Fatalf("retry Flush: %v", err)
	}
	if writer.flushes != 2 || reader.readCalls != 3 {
		t.Fatalf("after successful retry: output flushes=%d input reads=%d; want 2, 3", writer.flushes, reader.readCalls)
	}
	if !file.eof || file.pendingErr != io.EOF {
		t.Fatalf("input state after successful retry: eof=%v pendingErr=%v; want latched EOF", file.eof, file.pendingErr)
	}
	if file.IsClosed() || closer.calls != 0 {
		t.Fatal("successful input drain Flush closed the file or its endpoint")
	}
	var one [1]byte
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after successful retry Flush = %d, %v; want 0, EOF", n, err)
	}
}


type emptyReadThenDataReader struct {
	steps [][]byte
	calls int
}

func (r *emptyReadThenDataReader) Read(p []byte) (int, error) {
	r.calls++
	if len(r.steps) == 0 {
		return 0, io.EOF
	}
	step := r.steps[0]
	r.steps = r.steps[1:]
	return copy(p, step), nil
}

func TestFileEmptyReadInvalidatesUnreadByteAndAllowsRecovery(t *testing.T) {
	reader := &emptyReadThenDataReader{steps: [][]byte{
		[]byte("A"),
		{},
		[]byte("B"),
	}}
	file, err := NewFile(reader, nil, nil, FileReadOnly)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'A' {
		t.Fatalf("initial Read = %d, %q, %v; want 1, A, nil", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != nil {
		t.Fatalf("empty Read = %d, %v; want 0, nil", n, err)
	}
	if file.eof || file.IsClosed() {
		t.Fatalf("file state after empty Read: eof=%v closed=%v; want false / false", file.eof, file.IsClosed())
	}
	if err := file.UnreadByte(); err == nil {
		t.Fatal("UnreadByte after empty Read succeeded; want no-byte-available error")
	}
	if file.hasPending || file.canUnread {
		t.Fatalf("wrapper state after empty Read: hasPending=%v canUnread=%v; want false / false", file.hasPending, file.canUnread)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'B' {
		t.Fatalf("Read after empty result = %d, %q, %v; want 1, B, nil", n, one[0], err)
	}
	if reader.calls != 3 {
		t.Fatalf("underlying Read calls = %d; want 3", reader.calls)
	}
	if file.eof || file.IsClosed() {
		t.Fatalf("file state after recovery: eof=%v closed=%v; want false / false", file.eof, file.IsClosed())
	}
}


type flushNoProgressReader struct {
	first       []byte
	remaining   []byte
	emptyReads  int
	calls       int
}

func (r *flushNoProgressReader) Read(p []byte) (int, error) {
	r.calls++
	if len(r.first) > 0 {
		n := copy(p, r.first)
		r.first = r.first[n:]
		return n, nil
	}
	if r.emptyReads > 0 {
		r.emptyReads--
		return 0, nil
	}
	if len(r.remaining) > 0 {
		n := copy(p, r.remaining)
		r.remaining = r.remaining[n:]
		return n, io.EOF
	}
	return 0, io.EOF
}

func TestFileFlushResetsNoProgressAfterSuccessfulReads(t *testing.T) {
	results := []fileReadResult{{data: []byte("seed")}}
	for i := 0; i < 99; i++ { results = append(results, fileReadResult{}) }
	results = append(results, fileReadResult{data: []byte("a")})
	for i := 0; i < 99; i++ { results = append(results, fileReadResult{}) }
	results = append(results, fileReadResult{data: []byte("b")}, fileReadResult{err: io.EOF})
	reader := &sequenceFileReader{results: results}
	file, err := NewFile(reader, nil, nil, FileReadOnly)
	if err != nil { t.Fatal(err) }
	if err := file.Flush(); err != nil { t.Fatalf("Flush after intermittent progress: %v; want success", err) }
	if !file.eof || file.IsClosed() { t.Fatalf("state after Flush: eof=%v closed=%v; want EOF and open", file.eof, file.IsClosed()) }
	var one [1]byte
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF { t.Fatalf("Read after Flush = %d, %v; want EOF", n, err) }
}

func TestFileFlushReturnsNoProgressAndPreservesInputState(t *testing.T) {
	reader := &flushNoProgressReader{
		first:       []byte("A"),
		remaining:   []byte("B"),
		emptyReads: 100,
	}
	file, err := NewFile(reader, nil, nil, FileReadOnly)
	if err != nil {
		t.Fatal(err)
	}
	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'A' {
		t.Fatalf("initial Read = %d, %q, %v; want 1, A, nil", n, one[0], err)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte before Flush: %v", err)
	}
	if err := file.Flush(); !errors.Is(err, io.ErrNoProgress) {
		t.Fatalf("Flush with repeated empty reads = %v; want io.ErrNoProgress", err)
	}
	if !file.hasPending || file.pendingByte != 'A' || file.eof || file.IsClosed() {
		t.Fatalf("wrapper state after failed Flush: hasPending=%v pendingByte=%q eof=%v closed=%v; want pushed-back A, open, not EOF",
			file.hasPending, file.pendingByte, file.eof, file.IsClosed())
	}
	if reader.calls != 101 {
		t.Fatalf("reader calls after bounded Flush = %d; want initial read + 100 empty reads", reader.calls)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'A' {
		t.Fatalf("Read preserved pushback after failed Flush = %d, %q, %v; want 1, A, nil", n, one[0], err)
	}
	if file.hasPending || !file.canUnread || file.eof {
		t.Fatalf("state after replaying pushback: pending=%v canUnread=%v eof=%v; want consumed pushback, unread eligible, not EOF",
			file.hasPending, file.canUnread, file.eof)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'B' {
		t.Fatalf("Read after replayed pushback = %d, %q, %v; want remaining byte B exactly once", n, one[0], err)
	}

	if err := file.Flush(); err != nil {
		t.Fatalf("Flush after reader resumes: %v", err)
	}
	if file.hasPending || file.canUnread || !file.eof || file.IsClosed() {
		t.Fatalf("wrapper state after successful Flush: hasPending=%v canUnread=%v eof=%v closed=%v; want cleared input, EOF, open",
			file.hasPending, file.canUnread, file.eof, file.IsClosed())
	}
	var data [1]byte
	if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after successful Flush = %d, %v; want EOF", n, err)
	}
}


func TestFileFlushRecoversAfterDataAndErrorFromSameRead(t *testing.T) {
	readErr := errors.New("flush reader returned data and transient error")
	reader := &sequenceFileReader{results: []fileReadResult{
		{data: []byte("d")},
		{data: []byte("error data"), err: readErr},
		{data: []byte("remaining")},
		{err: io.EOF},
	}}
	file, err := NewFile(reader, nil, nil, FileReadOnly)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'd' {
		t.Fatalf("initial Read = %d, %q, %v; want 1, d, nil", n, one[0], err)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte: %v", err)
	}
	if err := file.Flush(); !errors.Is(err, readErr) {
		t.Fatalf("first Flush = %v; want original reader error", err)
	}
	if !file.hasPending || file.pendingByte != 'd' || file.eof || file.IsClosed() {
		t.Fatalf("state after failed Flush: pending=%v byte=%q eof=%v closed=%v; want pushed-back d, open, not EOF",
			file.hasPending, file.pendingByte, file.eof, file.IsClosed())
	}
	if reader.readCalls != 2 {
		t.Fatalf("host Read calls after first Flush = %d; want initial read plus Flush read (2)", reader.readCalls)
	}

	if err := file.Flush(); err != nil {
		t.Fatalf("Flush retry: %v", err)
	}
	if file.hasPending || file.canUnread || !file.eof || file.IsClosed() {
		t.Fatalf("state after successful retry: pending=%v canUnread=%v eof=%v closed=%v; want cleared, EOF, open",
			file.hasPending, file.canUnread, file.eof, file.IsClosed())
	}
	if reader.readCalls != 4 {
		t.Fatalf("host Read calls after retry = %d; want initial data, error data, remaining data, EOF (4)", reader.readCalls)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after successful Flush retry = %d, %v; want stable EOF", n, err)
	}
}


type flushInvalidCountReader struct {
	invalidCount int
	calls        int
}

func (r *flushInvalidCountReader) Read(p []byte) (int, error) {
	r.calls++
	switch r.calls {
	case 1:
		return copy(p, "A"), nil
	case 2:
		return r.invalidCount, nil
	case 3:
		return copy(p, "B"), nil
	default:
		return 0, io.EOF
	}
}

func TestFileFlushRejectsInvalidReaderCountsAndRecovers(t *testing.T) {
	for _, tc := range []struct {
		name         string
		invalidCount int
	}{
		{name: "negative count", invalidCount: -1},
		{name: "count exceeds buffer", invalidCount: 32*1024 + 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			reader := &flushInvalidCountReader{invalidCount: tc.invalidCount}
			file, err := NewFile(reader, nil, nil, FileReadOnly)
			if err != nil {
				t.Fatal(err)
			}
			var one [1]byte
			if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'A' {
				t.Fatalf("initial Read = %d, %q, %v; want 1, A, nil", n, one[0], err)
			}
			if err := file.UnreadByte(); err != nil {
				t.Fatalf("UnreadByte: %v", err)
			}
			if err := file.Flush(); err == nil || !strings.Contains(err.Error(), "invalid count") {
				t.Fatalf("Flush with invalid Reader count = %v; want invalid-count error", err)
			}
			if !file.hasPending || file.pendingByte != 'A' || file.eof || file.IsClosed() {
				t.Fatalf("state after invalid count: pending=%v byte=%q eof=%v closed=%v; want pushed-back A, open, not EOF",
					file.hasPending, file.pendingByte, file.eof, file.IsClosed())
			}
			if reader.calls != 2 {
				t.Fatalf("Reader calls after invalid count = %d; want 2", reader.calls)
			}

			if err := file.Flush(); err != nil {
				t.Fatalf("Flush retry after Reader recovery: %v", err)
			}
			if file.hasPending || file.canUnread || !file.eof || file.IsClosed() {
				t.Fatalf("state after successful retry: pending=%v canUnread=%v eof=%v closed=%v; want cleared, EOF, open",
					file.hasPending, file.canUnread, file.eof, file.IsClosed())
			}
			if reader.calls != 4 {
				t.Fatalf("Reader calls after retry = %d; want initial byte, invalid count, recovery byte, EOF (4)", reader.calls)
			}
			if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
				t.Fatalf("Read after successful retry = %d, %v; want stable EOF", n, err)
			}
		})
	}
}


type retryableFlushWriter struct {
	flushErr error
	flushes  int
}

func (w *retryableFlushWriter) Write(p []byte) (int, error) {
	return len(p), nil
}

func (w *retryableFlushWriter) Flush() error {
	w.flushes++
	if w.flushes == 1 {
		return w.flushErr
	}
	return nil
}

func TestReadWriteFileSharedPartialFlushRetriesPreserveDeferredReadErrorOrder(t *testing.T) {
	readErr := errors.New("deferred read error across partial shared flushes")
	flushErr := errors.New("partial shared flush failed")
	stream := &sharedFlushAppendAvailabilityStream{sharedFlushAppendStream: &sharedFlushAppendStream{
		readable:   []byte("old"),
		readErr:    readErr,
		flushErr:   flushErr,
		flushLimit: 1,
	}}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var data [3]byte
	if n, err := file.Read(data[:]); n != 3 || err != nil || string(data[:]) != "old" {
		t.Fatalf("initial data+error Read = %d, %q, %v; want 3, old, nil", n, data[:n], err)
	}
	if !errors.Is(file.pendingErr, readErr) {
		t.Fatalf("deferred read error = %v; want original error", file.pendingErr)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte: %v", err)
	}
	if n, err := file.Write([]byte("new")); n != 3 || err != nil {
		t.Fatalf("Write staged output = %d, %v; want 3, nil", n, err)
	}

	for attempt, want := range []string{"n", "ne"} {
		if err := file.Flush(); !errors.Is(err, flushErr) {
			t.Fatalf("partial Flush attempt %d = %v; want %v", attempt+1, err, flushErr)
		}
		if got := string(stream.readable); got != want {
			t.Fatalf("published bytes after Flush attempt %d = %q; want %q", attempt+1, got, want)
		}
		if got := string(stream.staged); got != string([]byte("new")[attempt+1:]) {
			t.Fatalf("staged suffix after Flush attempt %d = %q; want %q", attempt+1, got, string([]byte("new")[attempt+1:]))
		}
		if !file.hasPending || file.pendingByte != 'd' || !errors.Is(file.pendingErr, readErr) || file.IsClosed() {
			t.Fatalf("state after partial Flush %d: pending=%v byte=%q pendingErr=%v closed=%v; want pushback d, deferred error, open",
				attempt+1, file.hasPending, file.pendingByte, file.pendingErr, file.IsClosed())
		}
	}

	if n, err := file.Read(data[:]); n != 1 || err != nil || data[0] != 'd' {
		t.Fatalf("Read pushback = %d, %q, %v; want 1, d, nil", n, data[:n], err)
	}
	if n, err := file.Read(data[:]); n != 0 || !errors.Is(err, readErr) {
		t.Fatalf("Read deferred error = %d, %v; want original read error", n, err)
	}
	if n, err := file.Read(data[:]); n != 2 || err != nil || string(data[:n]) != "ne" {
		t.Fatalf("Read published prefix = %d, %q, %v; want 2, ne, nil", n, data[:n], err)
	}

	stream.flushErr = nil
	stream.flushLimit = 0
	if err := file.Flush(); err != nil {
		t.Fatalf("final Flush: %v", err)
	}
	if stream.flushes != 3 || len(stream.readable) != 0 || len(stream.staged) != 0 {
		t.Fatalf("after final Flush: flushes=%d readable=%q staged=%q; want 3 and empty buffers",
			stream.flushes, stream.readable, stream.staged)
	}
	if got := string(stream.readBytes); got != "oldnew" {
		t.Fatalf("bytes consumed from shared endpoint = %q; want oldnew exactly once", got)
	}
	if !file.eof || file.pendingErr != io.EOF || file.hasPending || file.IsClosed() {
		t.Fatalf("final state: eof=%v pendingErr=%v pending=%v closed=%v; want stable EOF and open file",
			file.eof, file.pendingErr, file.hasPending, file.IsClosed())
	}
}


func TestReadWriteFileSharedRepeatedPartialFlushPreservesPushbackOrder(t *testing.T) {
	flushErr := errors.New("repeated partial shared flush failure")
	stream := &sharedFlushAppendStream{
		readable:   []byte("a"),
		eofWithData: true,
		flushErr:   flushErr,
		flushLimit: 1,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("initial data+EOF Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if !file.HasDeferredDataEOF() {
		t.Fatal("initial Read did not defer data-bearing EOF")
	}
	// Keep the complete host-read history. Compare the appended-output suffix
	// separately so the initial input byte cannot be mistaken for a duplicate.
	initialReadBytes := len(stream.readBytes)
	if got := string(stream.readBytes); got != "a" {
		t.Fatalf("underlying bytes consumed by initial Read = %q; want a exactly once", got)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte: %v", err)
	}
	if n, err := file.Write([]byte("bc")); n != 2 || err != nil {
		t.Fatalf("Write staged output = %d, %v; want 2, nil", n, err)
	}

	for attempt, wantPublished := range []string{"b", "bc"} {
		if err := file.Flush(); !errors.Is(err, flushErr) {
			t.Fatalf("Flush attempt %d = %v; want configured publication error", attempt+1, err)
		}
		if got := string(stream.readable); got != wantPublished {
			t.Fatalf("published bytes after Flush %d = %q; want %q", attempt+1, got, wantPublished)
		}
		if got := string(stream.staged); got != string([]byte("bc")[attempt+1:]) {
			t.Fatalf("staged suffix after Flush %d = %q; want %q", attempt+1, got, string([]byte("bc")[attempt+1:]))
		}
		if !file.hasPending || file.pendingByte != 'a' || !file.coalescePending || file.IsClosed() {
			t.Fatalf("state after Flush %d: pending=%v byte=%q coalesce=%v closed=%v; want retained pushback/coalescing and open file", attempt+1, file.hasPending, file.pendingByte, file.coalescePending, file.IsClosed())
		}
	}

	var combined [3]byte
	if n, err := file.Read(combined[:]); n != 3 || err != nil || string(combined[:]) != "abc" {
		t.Fatalf("Read after repeated partial Flush = %d, %q, %v; want abc in order", n, combined[:n], err)
	}
	if file.hasPending || file.coalescePending || !file.HasDeferredDataEOF() {
		t.Fatalf("state after combined Read: pending=%v coalesce=%v deferredEOF=%v; want pushback/coalescing cleared and EOF deferred", file.hasPending, file.coalescePending, file.HasDeferredDataEOF())
	}
	if initialReadBytes > len(stream.readBytes) || string(stream.readBytes[:initialReadBytes]) != "a" {
		t.Fatalf("initial underlying read history = %q; want original a preserved exactly once", stream.readBytes[:initialReadBytes])
	}
	if got := string(stream.readBytes[initialReadBytes:]); got != "bc" {
		t.Fatalf("appended underlying bytes consumed = %q; want bc exactly once", got)
	}
	if got := string(stream.readBytes); got != "abc" {
		t.Fatalf("complete underlying read history = %q; want abc (initial a plus appended bc)", got)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read deferred EOF = %d, %v; want EOF", n, err)
	}
	if file.IsClosed() || !file.eof || file.pendingErr != nil || file.pendingDataEOF {
		t.Fatalf("final state: closed=%v eof=%v pendingErr=%v pendingDataEOF=%v; want open file with delivered, stable EOF",
			file.IsClosed(), file.eof, file.pendingErr, file.pendingDataEOF)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read stable EOF again = %d, %v; want EOF", n, err)
	}
}

func TestReadWriteFilePartialWriteFlushFailurePreservesPushbackOrder(t *testing.T) {
	writeErr := errors.New("partial shared write before flush")
	flushErr := errors.New("shared flush failed after publishing partial write")
	stream := &sharedFlushAppendStream{
		readable:   []byte("a"),
		eofWithData: true,
		writeLimit: 1,
		writeErr:   writeErr,
		flushErr:   flushErr,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("initial data+EOF Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if !file.HasDeferredDataEOF() {
		t.Fatal("initial Read did not defer data-bearing EOF")
	}
	// Count only bytes consumed after the initial input read; pushback is wrapper state.
	stream.readBytes = nil
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte: %v", err)
	}

	if n, err := file.Write([]byte("bc")); n != 1 || !errors.Is(err, writeErr) {
		t.Fatalf("partial Write = %d, %v; want one committed byte and original error", n, err)
	}
	if !file.hasPending || file.pendingByte != 'a' || !file.coalescePending || file.eof || file.pendingErr != nil {
		t.Fatalf("state after partial Write: pending=%v byte=%q coalesce=%v eof=%v pendingErr=%v; want retained pushback and reopened input",
			file.hasPending, file.pendingByte, file.coalescePending, file.eof, file.pendingErr)
	}

	if err := file.Flush(); !errors.Is(err, flushErr) {
		t.Fatalf("first Flush = %v; want publication error", err)
	}
	if stream.flushes != 1 || string(stream.readable) != "b" || len(stream.staged) != 0 {
		t.Fatalf("after failed Flush: flushes=%d readable=%q staged=%q; want b published once",
			stream.flushes, stream.readable, stream.staged)
	}
	if !file.hasPending || file.pendingByte != 'a' || !file.coalescePending || file.IsClosed() {
		t.Fatalf("state after failed Flush: pending=%v byte=%q coalesce=%v closed=%v; want pushback retained and coalescing enabled",
			file.hasPending, file.pendingByte, file.coalescePending, file.IsClosed())
	}

	var combined [2]byte
	if n, err := file.Read(combined[:]); n != 2 || err != nil || string(combined[:]) != "ab" {
		t.Fatalf("Read pushback with published prefix = %d, %q, %v; want ab in order", n, combined[:n], err)
	}
	if file.hasPending || file.coalescePending || !file.HasDeferredDataEOF() {
		t.Fatalf("state after combined Read: pending=%v coalesce=%v deferredEOF=%v; want pushback cleared and data EOF deferred",
			file.hasPending, file.coalescePending, file.HasDeferredDataEOF())
	}

	stream.writeLimit = 0
	stream.writeErr = nil
	if n, err := file.Write([]byte("c")); n != 1 || err != nil {
		t.Fatalf("Write suffix after partial failure = %d, %v; want 1, nil", n, err)
	}
	stream.flushErr = nil
	if err := file.Flush(); err != nil {
		t.Fatalf("retry Flush after suffix Write = %v", err)
	}
	if stream.flushes != 2 || len(stream.readable) != 0 || len(stream.staged) != 0 || string(stream.readBytes) != "bc" {
		t.Fatalf("final stream state: flushes=%d readable=%q staged=%q consumed=%q; want 2 flushes, empty buffers, appended bc consumed exactly once",
			stream.flushes, stream.readable, stream.staged, stream.readBytes)
	}
	if !file.eof || file.pendingErr != io.EOF || file.hasPending || file.coalescePending || file.IsClosed() {
		t.Fatalf("final File state: eof=%v pendingErr=%v pending=%v coalesce=%v closed=%v; want stable Flush EOF and open file",
			file.eof, file.pendingErr, file.hasPending, file.coalescePending, file.IsClosed())
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after retry Flush = %d, %v; want stable EOF", n, err)
	}
}

func TestReadWriteFileSharedFlushFailurePreservesPushbackAndDeferredReadError(t *testing.T) {
	readErr := errors.New("deferred shared read error across output flush failure")
	flushErr := errors.New("shared output flush publishes then fails")
	stream := &sharedFlushAppendStream{
		readable: []byte("a"),
		readErr:  readErr,
		flushErr: flushErr,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("data+error Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if !errors.Is(file.pendingErr, readErr) {
		t.Fatalf("deferred read error = %v; want original error", file.pendingErr)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte: %v", err)
	}
	if n, err := file.Write([]byte("b")); n != 1 || err != nil {
		t.Fatalf("Write staged output = %d, %v; want 1, nil", n, err)
	}

	if err := file.Flush(); !errors.Is(err, flushErr) {
		t.Fatalf("first Flush = %v; want output flush error", err)
	}
	if stream.flushes != 1 || string(stream.readable) != "b" || len(stream.staged) != 0 {
		t.Fatalf("after failed publishing Flush: flushes=%d readable=%q staged=%q; want b published exactly once", stream.flushes, stream.readable, stream.staged)
	}
	if !file.hasPending || file.pendingByte != 'a' || file.canUnread || !errors.Is(file.pendingErr, readErr) || file.IsClosed() {
		t.Fatalf("state after failed Flush: pending=%v byte=%q canUnread=%v pendingErr=%v closed=%v; want pushback a retained, unread eligibility revoked by intervening Write, deferred error, open file",
			file.hasPending, file.pendingByte, file.canUnread, file.pendingErr, file.IsClosed())
	}

	// The fixture's output error is persistent until explicitly cleared.
	// Verify output-error precedence on another retry, then allow output Flush
	// to succeed so the input phase can report the deferred read error.
	if err := file.Flush(); !errors.Is(err, flushErr) {
		t.Fatalf("second Flush = %v; want persistent output flush error", err)
	}
	if stream.flushes != 2 || stream.readCalls != 1 || !file.hasPending ||
		file.pendingByte != 'a' || !errors.Is(file.pendingErr, readErr) {
		t.Fatalf("after repeated output failure: flushes=%d reads=%d pending=%v byte=%q pendingErr=%v; want input state untouched",
			stream.flushes, stream.readCalls, file.hasPending, file.pendingByte, file.pendingErr)
	}
	stream.flushErr = nil
	if err := file.Flush(); !errors.Is(err, readErr) {
		t.Fatalf("third Flush = %v; want deferred read error without draining input", err)
	}
	if stream.flushes != 3 || stream.readCalls != 1 || !file.hasPending || file.pendingByte != 'a' ||
		!errors.Is(file.pendingErr, readErr) || file.canUnread {
		t.Fatalf("after deferred-error Flush: flushes=%d reads=%d pending=%v byte=%q pendingErr=%v canUnread=%v; want preserved pushback/error and revoked UnreadByte eligibility",
			stream.flushes, stream.readCalls, file.hasPending, file.pendingByte, file.pendingErr, file.canUnread)
	}

	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("Read pushback = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 0 || !errors.Is(err, readErr) {
		t.Fatalf("Read deferred error = %d, %v; want original read error", n, err)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'b' {
		t.Fatalf("Read published output = %d, %q, %v; want 1, b, nil", n, one[0], err)
	}

	if err := file.Flush(); err != nil {
		t.Fatalf("final Flush after delivering deferred error: %v", err)
	}
	if stream.flushes != 4 || !file.eof || file.pendingErr != io.EOF || file.hasPending || file.canUnread || file.IsClosed() {
		t.Fatalf("final state: flushes=%d eof=%v pendingErr=%v pending=%v canUnread=%v closed=%v; want completed input flush and open file",
			stream.flushes, file.eof, file.pendingErr, file.hasPending, file.canUnread, file.IsClosed())
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after final Flush = %d, %v; want stable EOF", n, err)
	}
}

func TestReadWriteFileFlushOutputFailurePreservesInputForRetry(t *testing.T) {
	flushErr := errors.New("transient output flush failure")
	writer := &retryableFlushWriter{flushErr: flushErr}
	reader := &sequenceFileReader{results: []fileReadResult{
		{data: []byte("input")},
		{err: io.EOF},
	}}
	file, err := NewFile(reader, writer, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	if err := file.Flush(); !errors.Is(err, flushErr) {
		t.Fatalf("first Flush = %v; want output flush error", err)
	}
	if writer.flushes != 1 || reader.readCalls != 0 || file.eof || file.IsClosed() {
		t.Fatalf("state after output flush failure: flushes=%d reads=%d eof=%v closed=%v; want 1, 0, false, false",
			writer.flushes, reader.readCalls, file.eof, file.IsClosed())
	}

	if err := file.Flush(); err != nil {
		t.Fatalf("Flush retry: %v", err)
	}
	if writer.flushes != 2 || reader.readCalls != 2 || !file.eof || file.IsClosed() {
		t.Fatalf("state after successful retry: flushes=%d reads=%d eof=%v closed=%v; want 2, 2, true, false",
			writer.flushes, reader.readCalls, file.eof, file.IsClosed())
	}
	if n, err := file.Read(make([]byte, 1)); n != 0 || err != io.EOF {
		t.Fatalf("Read after successful Flush = %d, %v; want stable EOF", n, err)
	}
}


type sharedPartialWriteErrorStream struct {
	data         []byte
	writeErr     error
	writeErrOnce bool
	readErr      error
}

func (s *sharedPartialWriteErrorStream) Read(p []byte) (int, error) {
	if len(s.data) == 0 {
		return 0, io.EOF
	}
	n := copy(p, s.data)
	s.data = s.data[n:]
	if len(s.data) == 0 && s.readErr != nil {
		err := s.readErr
		s.readErr = nil
		return n, err
	}
	if len(s.data) == 0 {
		return n, io.EOF
	}
	return n, nil
}

func (s *sharedPartialWriteErrorStream) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	s.data = append(s.data, p[0])
	err := s.writeErr
	if s.writeErrOnce {
		s.writeErr = nil
	}
	return 1, err
}

func (s *sharedPartialWriteErrorStream) Len() int { return len(s.data) }

func TestReadWriteFileRecoversSharedEOFAfterPartialWriteError(t *testing.T) {
	writeErr := errors.New("partial shared write failure")
	stream := &sharedPartialWriteErrorStream{
		data:     []byte("a"),
		writeErr: writeErr,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("observe EOF = %d, %v; want 0, EOF", n, err)
	}

	if n, err := file.Write([]byte("bc")); n != 1 || !errors.Is(err, writeErr) {
		t.Fatalf("partial Write after EOF = %d, %v; want 1 and original write error", n, err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 1 {
		t.Fatalf("BytesAvailable after partial write error = %d, %v; want 1", available, err)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'b' {
		t.Fatalf("Read appended byte after partial write error = %d, %q, %v; want 1, b, nil", n, one[0], err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 0 {
		t.Fatalf("BytesAvailable after consuming appended byte = %d, %v; want 0 before EOF is observed", available, err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after appended byte = %d, %v; want EOF", n, err)
	}
}


type sharedWriteCountStream struct {
	writeCount    int
	writeErr      error
	readErr       error
	data          []byte
	eofWithData   bool
}

func (s *sharedWriteCountStream) Read(p []byte) (int, error) {
	if len(s.data) == 0 {
		return 0, io.EOF
	}
	n := copy(p, s.data)
	s.data = s.data[n:]
	if s.readErr != nil {
		err := s.readErr
		s.readErr = nil
		return n, err
	}
	if s.eofWithData && len(s.data) == 0 {
		return n, io.EOF
	}
	return n, nil
}

func (s *sharedWriteCountStream) Write(p []byte) (int, error) {
	n := s.writeCount
	if n >= 0 && n <= len(p) {
		s.data = append(s.data, p[:n]...)
	}
	return n, s.writeErr
}

func (s *sharedWriteCountStream) Len() int { return len(s.data) }

func TestReadWriteFileDoesNotClearSharedEOFWithoutSuccessfulWriteBytes(t *testing.T) {
	writeErr := errors.New("zero-byte shared write failure")
	tests := []struct {
		name       string
		writeCount int
		writeErr   error
		wantErr    error
	}{
		{name: "zero bytes with error", writeCount: 0, writeErr: writeErr, wantErr: writeErr},
		{name: "zero bytes short write", writeCount: 0, wantErr: io.ErrShortWrite},
		{name: "invalid count", writeCount: 2, wantErr: errors.New("invalid count")},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stream := &sharedWriteCountStream{writeCount: tt.writeCount, writeErr: tt.writeErr}
			file, err := NewFile(stream, stream, nil, FileReadWrite)
			if err != nil {
				t.Fatal(err)
			}
			var one [1]byte
			if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
				t.Fatalf("initial Read = %d, %v; want EOF", n, err)
			}

			n, writeErr := file.Write([]byte("x"))
			if n != 0 {
				t.Fatalf("Write count = %d; want 0", n)
			}
			if tt.name == "invalid count" {
				if writeErr == nil || !strings.Contains(writeErr.Error(), "invalid count") {
					t.Fatalf("Write error = %v; want invalid count error", writeErr)
				}
			} else if !errors.Is(writeErr, tt.wantErr) {
				t.Fatalf("Write error = %v; want %v", writeErr, tt.wantErr)
			}

			if available, err := file.BytesAvailable(); err != nil || available != -1 {
				t.Fatalf("BytesAvailable after unsuccessful Write = %d, %v; want -1, nil", available, err)
			}
			if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
				t.Fatalf("Read after unsuccessful Write = %d, %v; want stable EOF", n, err)
			}
		})
	}
}


func TestReadWriteFileClearsSharedEOFAfterSuccessfulWrite(t *testing.T) {
	stream := &sharedWriteCountStream{
		writeCount: 1,
		data:       []byte("a"),
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("observe EOF = %d, %v; want 0, EOF", n, err)
	}

	if n, err := file.Write([]byte("b")); n != 1 || err != nil {
		t.Fatalf("Write after EOF = %d, %v; want 1, nil", n, err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 1 {
		t.Fatalf("BytesAvailable after successful Write = %d, %v; want 1, nil", available, err)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'b' {
		t.Fatalf("Read appended byte = %d, %q, %v; want 1, b, nil", n, one[0], err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 0 {
		t.Fatalf("BytesAvailable after consuming appended byte = %d, %v; want 0, nil", available, err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after appended byte = %d, %v; want EOF", n, err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != -1 {
		t.Fatalf("BytesAvailable after re-observing EOF = %d, %v; want -1, nil", available, err)
	}
}


func TestReadWriteFileWritesAfterDeferredSharedReadErrorDelivery(t *testing.T) {
	readErr := errors.New("shared read boundary failure")
	stream := &sharedWriteCountStream{
		writeCount: 1,
		readErr:    readErr,
		data:       []byte("old"),
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var data [3]byte
	if n, err := file.Read(data[:]); n != 3 || err != nil || string(data[:]) != "old" {
		t.Fatalf("initial data+error Read = %d, %q, %v; want 3, old, nil", n, data[:], err)
	}
	if !errors.Is(file.pendingErr, readErr) {
		t.Fatalf("deferred read error = %v; want original error", file.pendingErr)
	}
	if n, err := file.Read(data[:]); n != 0 || !errors.Is(err, readErr) {
		t.Fatalf("deliver deferred read error = %d, %v; want original error", n, err)
	}
	if file.pendingErr != nil {
		t.Fatalf("pending error after delivery = %v; want nil", file.pendingErr)
	}
	if err := file.UnreadByte(); err == nil {
		t.Fatal("UnreadByte succeeded after deferred non-EOF error delivery")
	}

	if n, err := file.Write([]byte("x")); n != 1 || err != nil {
		t.Fatalf("Write after deferred read error = %d, %v; want 1, nil", n, err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 1 {
		t.Fatalf("BytesAvailable after recovery Write = %d, %v; want 1", available, err)
	}
	if n, err := file.Read(data[:1]); n != 1 || err != nil || data[0] != 'x' {
		t.Fatalf("Read after recovery Write = %d, %q, %v; want 1, x, nil", n, data[:1], err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 0 {
		t.Fatalf("BytesAvailable after consuming recovery byte = %d, %v; want 0", available, err)
	}
	if n, err := file.Read(data[:1]); n != 0 || err != io.EOF {
		t.Fatalf("Read after recovery byte = %d, %v; want EOF", n, err)
	}
}

func TestReadWriteFileClearsDeferredSharedEOFAfterSuccessfulWrite(t *testing.T) {
	stream := &sharedWriteCountStream{
		writeCount:  1,
		data:        []byte("a"),
		eofWithData: true,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("Read with deferred EOF = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if !file.eof || file.pendingErr != io.EOF {
		t.Fatalf("state after data+EOF Read: eof=%v pendingErr=%v; want deferred EOF", file.eof, file.pendingErr)
	}

	if n, err := file.Write([]byte("b")); n != 1 || err != nil {
		t.Fatalf("Write after deferred EOF = %d, %v; want 1, nil", n, err)
	}
	if file.eof || file.pendingErr != nil {
		t.Fatalf("state after successful Write: eof=%v pendingErr=%v; want cleared EOF", file.eof, file.pendingErr)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 1 {
		t.Fatalf("BytesAvailable after successful Write = %d, %v; want 1, nil", available, err)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'b' {
		t.Fatalf("Read appended byte = %d, %q, %v; want 1, b, nil", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after appended byte = %d, %v; want EOF", n, err)
	}
}


func TestReadWriteFilePreservesPushbackWhenSuccessfulWriteClearsDeferredEOF(t *testing.T) {
	stream := &sharedWriteCountStream{
		writeCount:  1,
		data:        []byte("a"),
		eofWithData: true,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("Read with deferred EOF = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte before deferred EOF delivery: %v", err)
	}
	if !file.hasPending || !file.eof || file.pendingErr != io.EOF {
		t.Fatalf("state before Write: hasPending=%v eof=%v pendingErr=%v; want pushback and deferred EOF", file.hasPending, file.eof, file.pendingErr)
	}

	if n, err := file.Write([]byte("b")); n != 1 || err != nil {
		t.Fatalf("Write after pushback/deferred EOF = %d, %v; want 1, nil", n, err)
	}
	if !file.hasPending || file.eof || file.pendingErr != nil {
		t.Fatalf("state after Write: hasPending=%v eof=%v pendingErr=%v; want pushback retained and EOF cleared", file.hasPending, file.eof, file.pendingErr)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 2 {
		t.Fatalf("BytesAvailable after Write = %d, %v; want 2 (pushback plus appended byte)", available, err)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("Read pushed-back byte = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'b' {
		t.Fatalf("Read appended byte = %d, %q, %v; want 1, b, nil", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after consuming pushback and appended byte = %d, %v; want EOF", n, err)
	}
}


func TestReadWriteFilePartialSharedWriteClearsEOFAndPreservesWriteResult(t *testing.T) {
	writeErr := errors.New("partial shared write failure")
	tests := []struct {
		name     string
		writeErr error
		wantErr  error
	}{
		{name: "partial write with error", writeErr: writeErr, wantErr: writeErr},
		{name: "partial write without error", wantErr: io.ErrShortWrite},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stream := &sharedWriteCountStream{writeCount: 1, writeErr: tt.writeErr}
			file, err := NewFile(stream, stream, nil, FileReadWrite)
			if err != nil {
				t.Fatal(err)
			}
			var one [1]byte
			if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
				t.Fatalf("initial Read = %d, %v; want EOF", n, err)
			}

			n, err := file.Write([]byte("xy"))
			if n != 1 || !errors.Is(err, tt.wantErr) {
				t.Fatalf("partial Write = %d, %v; want 1, %v", n, err, tt.wantErr)
			}
			if file.eof || file.pendingErr != nil {
				t.Fatalf("state after partial Write: eof=%v pendingErr=%v; want cleared read EOF", file.eof, file.pendingErr)
			}
			if available, err := file.BytesAvailable(); available != 1 || err != nil {
				t.Fatalf("BytesAvailable after partial Write = %d, %v; want 1, nil", available, err)
			}
			if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'x' {
				t.Fatalf("Read partially written byte = %d, %q, %v; want 1, x, nil", n, one[0], err)
			}
			if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
				t.Fatalf("Read after partial output = %d, %v; want EOF", n, err)
			}
		})
	}
}


func TestReadWriteFileCloseReleasesPushbackAndDeferredEOFAfterFlushFailure(t *testing.T) {
	flushErr := errors.New("close output flush failure")
	stream := &sharedEOFAppendStream{data: []byte("a")}
	writer := &flushTestWriter{flushErr: flushErr}
	closer := &countingFileCloser{}
	file, err := NewFile(stream, writer, closer, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("Read with deferred EOF = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if !file.eof || file.pendingErr != io.EOF {
		t.Fatalf("state after data+EOF Read: eof=%v pendingErr=%v; want deferred EOF", file.eof, file.pendingErr)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte before Close: %v", err)
	}

	if err := file.Close(); !errors.Is(err, flushErr) {
		t.Fatalf("Close = %v; want output flush error %v", err, flushErr)
	}
	if writer.flushes != 1 || closer.calls != 1 {
		t.Fatalf("endpoint calls: Flush=%d Close=%d; want 1, 1", writer.flushes, closer.calls)
	}
	if !file.IsClosed() {
		t.Fatal("Close with flush failure left file open")
	}
	if file.reader != nil || file.writer != nil || file.closer != nil {
		t.Fatalf("endpoints retained after Close: reader=%T writer=%T closer=%T", file.reader, file.writer, file.closer)
	}
	if file.sharedIO || file.eof || file.pendingErr != nil || file.pendingByte != 0 || file.hasPending || file.lastReadByte != 0 || file.canUnread {
		t.Fatal("pushback or deferred EOF state retained after failed-flush Close")
	}
	if err := file.Close(); err != nil {
		t.Fatalf("repeated Close = %v; want nil", err)
	}
	if writer.flushes != 1 || closer.calls != 1 {
		t.Fatalf("repeated Close retried endpoint operations: Flush=%d Close=%d; want 1, 1", writer.flushes, closer.calls)
	}
}


func TestReadWriteFileFlushRetryPreservesPushbackAfterInputDrainError(t *testing.T) {
	readErr := errors.New("temporary read-write input drain failure")
	reader := &sequenceFileReader{results: []fileReadResult{
		{data: []byte("a")},
		{data: []byte("discarded"), err: readErr},
		{data: []byte("remaining")},
		{err: io.EOF},
	}}
	writer := &retryableFlushWriter{}
	file, err := NewFile(reader, writer, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte before Flush: %v", err)
	}

	if err := file.Flush(); !errors.Is(err, readErr) {
		t.Fatalf("first Flush = %v; want input drain error %v", err, readErr)
	}
	if writer.flushes != 1 || reader.readCalls != 2 {
		t.Fatalf("after failed Flush: output flushes=%d input reads=%d; want 1, 2", writer.flushes, reader.readCalls)
	}
	if !file.hasPending || file.pendingByte != 'a' || !file.canUnread || file.eof || file.IsClosed() {
		t.Fatalf("state after failed input drain: pending=%v byte=%q canUnread=%v eof=%v closed=%v; want pushed-back a still unread-eligible, open, not EOF",
			file.hasPending, file.pendingByte, file.canUnread, file.eof, file.IsClosed())
	}
	if available, err := file.BytesAvailable(); err != nil || available != 1 {
		t.Fatalf("BytesAvailable after failed Flush = %d, %v; want pushed-back byte only", available, err)
	}

	if err := file.Flush(); err != nil {
		t.Fatalf("retry Flush: %v", err)
	}
	if writer.flushes != 2 || reader.readCalls != 4 {
		t.Fatalf("after retry: output flushes=%d input reads=%d; want 2, 4", writer.flushes, reader.readCalls)
	}
	if file.hasPending || file.canUnread || !file.eof || file.pendingErr != io.EOF || file.IsClosed() {
		t.Fatalf("state after successful retry: pending=%v canUnread=%v eof=%v pendingErr=%v closed=%v; want cleared input, latched EOF, open",
			file.hasPending, file.canUnread, file.eof, file.pendingErr, file.IsClosed())
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after successful retry Flush = %d, %v; want stable EOF", n, err)
	}
}


func TestFileBytesAvailableRevealsBufferedDataOnlyAfterDeferredError(t *testing.T) {
	readErr := errors.New("reader boundary error")
	reader := &deferredErrorLenReader{data: []byte("abc"), err: readErr}
	file, err := NewFile(reader, nil, nil, FileReadOnly)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 0 {
		t.Fatalf("BytesAvailable before deferred error = %d, %v; want 0, nil", available, err)
	}
	if n, err := file.Read(one[:]); n != 0 || !errors.Is(err, readErr) {
		t.Fatalf("deferred Read = %d, %v; want boundary error", n, err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 2 {
		t.Fatalf("BytesAvailable after deferred error = %d, %v; want 2 buffered bytes", available, err)
	}
	var rest [2]byte
	if n, err := file.Read(rest[:]); n != 2 || err != nil || string(rest[:]) != "bc" {
		t.Fatalf("Read after deferred error = %d, %q, %v; want 2, bc, nil", n, rest, err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 0 {
		t.Fatalf("BytesAvailable after consuming buffered data = %d, %v; want 0, nil", available, err)
	}
}



func TestFileBytesAvailablePushbackThenDeferredErrorThenBufferedData(t *testing.T) {
	readErr := errors.New("reader boundary error")
	reader := &deferredErrorLenReader{data: []byte("abc"), err: readErr}
	file, err := NewFile(reader, nil, nil, FileReadOnly)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte before deferred error: %v", err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 1 {
		t.Fatalf("BytesAvailable with pushback and deferred error = %d, %v; want 1", available, err)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("Read pushed-back byte = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 0 {
		t.Fatalf("BytesAvailable after pushback, before error delivery = %d, %v; want 0", available, err)
	}
	if n, err := file.Read(one[:]); n != 0 || !errors.Is(err, readErr) {
		t.Fatalf("deferred Read = %d, %v; want boundary error", n, err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 2 {
		t.Fatalf("BytesAvailable after deferred error delivery = %d, %v; want 2", available, err)
	}
	var rest [2]byte
	if n, err := file.Read(rest[:]); n != 2 || err != nil || string(rest[:]) != "bc" {
		t.Fatalf("Read buffered suffix = %d, %q, %v; want 2, bc, nil", n, rest, err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 0 {
		t.Fatalf("BytesAvailable after suffix consumption = %d, %v; want 0", available, err)
	}
}


func TestFileBytesAvailablePrefersUsableLenAndFallsBackToBuffered(t *testing.T) {
	t.Run("Len takes precedence when nonnegative", func(t *testing.T) {
		reader := &dualAvailabilityReader{
			Reader:        bytes.NewReader([]byte("data")),
			lenValue:      3,
			bufferedValue: 4,
		}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		if available, err := file.BytesAvailable(); err != nil || available != 3 {
			t.Fatalf("BytesAvailable = %d, %v; want Len value 3", available, err)
		}
	})

	t.Run("Buffered is fallback when Len is unknown", func(t *testing.T) {
		reader := &dualAvailabilityReader{
			Reader:        bytes.NewReader([]byte("data")),
			lenValue:      -1,
			bufferedValue: 4,
		}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		if err := file.UnreadByte(); err == nil {
			t.Fatal("UnreadByte succeeded before any byte was read")
		}
		if available, err := file.BytesAvailable(); err != nil || available != 4 {
			t.Fatalf("BytesAvailable = %d, %v; want Buffered fallback 4", available, err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'd' {
			t.Fatalf("Read = %d, %q, %v; want 1, d, nil", n, one[0], err)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatalf("UnreadByte: %v", err)
		}
		if available, err := file.BytesAvailable(); err != nil || available != 5 {
			t.Fatalf("BytesAvailable with pushback = %d, %v; want Buffered fallback plus pushback 5", available, err)
		}
	})
	t.Run("negative Len and Buffered without pushback remain unknown", func(t *testing.T) {
		reader := &dualAvailabilityReader{
			Reader:        bytes.NewReader([]byte("x")),
			lenValue:      -1,
			bufferedValue: -2,
		}
		file, err := NewFile(reader, nil, nil, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}
		if available, err := file.BytesAvailable(); err != nil || available != -1 {
			t.Fatalf("BytesAvailable with negative Len and Buffered = %d, %v; want unknown (-1), nil", available, err)
		}
	})

}


func TestFileBytesAvailableSaturatesPushbackCountAtMaxInt64(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	reader := &dualAvailabilityReader{
		Reader:        bytes.NewReader([]byte("x")),
		lenValue:      maxInt,
		bufferedValue: maxInt,
	}
	file, err := NewFile(reader, nil, nil, FileReadOnly)
	if err != nil {
		t.Fatal(err)
	}
	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'x' {
		t.Fatalf("Read = %d, %q, %v; want 1, x, nil", n, one[0], err)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte: %v", err)
	}
	want := int64(maxInt) + 1
	if int64(maxInt) == int64(^uint64(0)>>1) {
		want = int64(^uint64(0) >> 1)
	}
	if available, err := file.BytesAvailable(); err != nil || available != want {
		t.Fatalf("BytesAvailable = %d, %v; want %d", available, err, want)
	}
}

func TestFileBytesAvailableUnknownCountStillIncludesPushback(t *testing.T) {
	reader := &dualAvailabilityReader{
		Reader:        bytes.NewReader([]byte("x")),
		lenValue:      -1,
		bufferedValue: -1,
	}
	file, err := NewFile(reader, nil, nil, FileReadOnly)
	if err != nil {
		t.Fatal(err)
	}
	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'x' {
		t.Fatalf("Read = %d, %q, %v; want 1, x, nil", n, one[0], err)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte: %v", err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 1 {
		t.Fatalf("BytesAvailable with unknown underlying count and pushback = %d, %v; want 1", available, err)
	}
}

func TestFileReadZeroLengthPreservesPushbackAndDeferredError(t *testing.T) {
	readErr := errors.New("deferred zero-length read boundary")
	reader := &deferredErrorLenReader{data: []byte("abc"), err: readErr}
	file, err := NewFile(reader, nil, nil, FileReadOnly)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte: %v", err)
	}

	if n, err := file.Read(nil); n != 0 || err != nil {
		t.Fatalf("zero-length Read with pushback/deferred error = %d, %v; want 0, nil", n, err)
	}
	if !file.hasPending || file.pendingByte != 'a' || file.pendingErr != readErr {
		t.Fatalf("zero-length Read changed pending state: hasPending=%v byte=%q pendingErr=%v",
			file.hasPending, file.pendingByte, file.pendingErr)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 1 {
		t.Fatalf("BytesAvailable after zero-length Read = %d, %v; want 1", available, err)
	}

	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("Read pushed-back byte = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 0 || !errors.Is(err, readErr) {
		t.Fatalf("Read deferred error = %d, %v; want deferred boundary error", n, err)
	}
	var rest [2]byte
	if n, err := file.Read(rest[:]); n != 2 || err != nil || string(rest[:]) != "bc" {
		t.Fatalf("Read after deferred error = %d, %q, %v; want 2, bc, nil", n, rest, err)
	}
}

func TestFileReadZeroLengthPreservesUnreadEligibility(t *testing.T) {
	file, err := NewFile(bytes.NewReader([]byte("x")), nil, nil, FileReadOnly)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'x' {
		t.Fatalf("initial Read = %d, %q, %v; want 1, x, nil", n, one[0], err)
	}
	if n, err := file.Read(nil); n != 0 || err != nil {
		t.Fatalf("zero-length Read after data = %d, %v; want 0, nil", n, err)
	}
	if !file.canUnread || file.lastReadByte != 'x' {
		t.Fatalf("zero-length Read changed last-byte state: canUnread=%v lastReadByte=%q; want true, x",
			file.canUnread, file.lastReadByte)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte after zero-length Read: %v", err)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'x' {
		t.Fatalf("Read unread byte = %d, %q, %v; want 1, x, nil", n, one[0], err)
	}
}

func TestFileReadZeroLengthPreservesDeferredEOF(t *testing.T) {
	reader := &deferredErrorLenReader{data: []byte("a"), err: io.EOF}
	file, err := NewFile(reader, nil, nil, FileReadOnly)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if !file.eof || file.pendingErr != io.EOF {
		t.Fatalf("state before zero-length Read: eof=%v pendingErr=%v; want deferred EOF", file.eof, file.pendingErr)
	}

	if n, err := file.Read(nil); n != 0 || err != nil {
		t.Fatalf("zero-length Read with deferred EOF = %d, %v; want 0, nil", n, err)
	}
	if !file.eof || file.pendingErr != io.EOF {
		t.Fatalf("zero-length Read changed deferred EOF state: eof=%v pendingErr=%v", file.eof, file.pendingErr)
	}

	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read deferred EOF = %d, %v; want 0, EOF", n, err)
	}
	if !file.eof || file.pendingErr != nil {
		t.Fatalf("state after deferred EOF delivery: eof=%v pendingErr=%v; want latched EOF", file.eof, file.pendingErr)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after EOF = %d, %v; want stable EOF", n, err)
	}
}

func TestFileUnreadByteAfterDeferredEOFDeliveryIsRejected(t *testing.T) {
	reader := &deferredErrorLenReader{data: []byte("z"), err: io.EOF}
	file, err := NewFile(reader, nil, nil, FileReadOnly)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'z' {
		t.Fatalf("Read data = %d, %q, %v; want 1, z, nil", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read deferred EOF = %d, %v; want 0, EOF", n, err)
	}
	if file.canUnread {
		t.Fatal("canUnread remains true after EOF delivery")
	}
	if err := file.UnreadByte(); err == nil {
		t.Fatal("UnreadByte after EOF delivery succeeded; want no-byte-available error")
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after rejected UnreadByte = %d, %v; want stable EOF", n, err)
	}
}

func TestFileReadMultiByteDataAndErrorPreservesUnreadOrdering(t *testing.T) {
	readErr := errors.New("multi-byte reader boundary failure")
	reader := &dataAndErrorReader{data: []byte("ab"), err: readErr}
	file, err := NewFile(reader, nil, nil, FileReadOnly)
	if err != nil {
		t.Fatal(err)
	}

	var two [2]byte
	if n, err := file.Read(two[:]); n != 2 || err != nil || string(two[:]) != "ab" {
		t.Fatalf("Read data+error = %d, %q, %v; want 2, ab, nil", n, two[:], err)
	}
	if file.pendingErr != readErr || !file.canUnread || file.lastReadByte != 'b' {
		t.Fatalf("state after data+error: pendingErr=%v canUnread=%v lastReadByte=%q; want deferred error and final byte b unreadable",
			file.pendingErr, file.canUnread, file.lastReadByte)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte of final returned byte: %v", err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'b' {
		t.Fatalf("Read pushed-back final byte = %d, %q, %v; want 1, b, nil", n, one[0], err)
	}
	if file.pendingErr != readErr {
		t.Fatalf("pushback consumption lost deferred error: %v", file.pendingErr)
	}
	if n, err := file.Read(one[:]); n != 0 || !errors.Is(err, readErr) {
		t.Fatalf("Read deferred error after pushback = %d, %v; want original error", n, err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != nil {
		t.Fatalf("Read after one-shot error delivery = %d, %v; want underlying reader's next result 0, nil", n, err)
	}
}

func TestFileUnreadByteRequiresReadBetweenUnreadCalls(t *testing.T) {
	file, err := NewFile(bytes.NewBufferString("xy"), nil, nil, FileReadOnly)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'x' {
		t.Fatalf("initial Read = %d, %q, %v; want 1, x, nil", n, one[0], err)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("first UnreadByte: %v", err)
	}
	if err := file.UnreadByte(); err == nil {
		t.Fatal("second consecutive UnreadByte succeeded without an intervening Read")
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'x' {
		t.Fatalf("Read after pushback = %d, %q, %v; want 1, x, nil", n, one[0], err)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte after consuming pushed-back byte: %v", err)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'x' {
		t.Fatalf("second pushback replay = %d, %q, %v; want 1, x, nil", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'y' {
		t.Fatalf("Read following replay = %d, %q, %v; want 1, y, nil", n, one[0], err)
	}
}

func TestFileUnreadBytePushbackPrecedesDeferredErrorWithLargerBuffer(t *testing.T) {
	readErr := errors.New("deferred error after pushed-back byte")
	reader := &dataAndErrorReader{data: []byte("a"), err: readErr}
	file, err := NewFile(reader, nil, nil, FileReadOnly)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte: %v", err)
	}

	var larger [4]byte
	if n, err := file.Read(larger[:]); n != 1 || err != nil || larger[0] != 'a' {
		t.Fatalf("Read pushed-back byte with larger buffer = %d, %q, %v; want 1, a, nil", n, larger[:n], err)
	}
	if file.pendingErr != readErr {
		t.Fatalf("deferred error after pushback = %v; want original error", file.pendingErr)
	}
	if n, err := file.Read(larger[:]); n != 0 || !errors.Is(err, readErr) {
		t.Fatalf("Read deferred error = %d, %v; want original error", n, err)
	}
	if n, err := file.Read(larger[:]); n != 0 || err != nil {
		t.Fatalf("Read after one-shot error delivery = %d, %v; want reader's next result 0, nil", n, err)
	}
}

func TestFileUnreadBytePushbackPrecedesDeferredEOFWithLargerBuffer(t *testing.T) {
	reader := &deferredErrorLenReader{data: []byte("e"), err: io.EOF}
	file, err := NewFile(reader, nil, nil, FileReadOnly)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'e' {
		t.Fatalf("initial Read = %d, %q, %v; want 1, e, nil", n, one[0], err)
	}
	if !file.eof || file.pendingErr != io.EOF {
		t.Fatalf("state after data+EOF: eof=%v pendingErr=%v; want deferred EOF", file.eof, file.pendingErr)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte: %v", err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 1 {
		t.Fatalf("BytesAvailable with pushed-back byte and deferred EOF = %d, %v; want 1", available, err)
	}

	var larger [8]byte
	if n, err := file.Read(larger[:]); n != 1 || err != nil || larger[0] != 'e' {
		t.Fatalf("Read pushed-back byte with larger buffer = %d, %q, %v; want 1, e, nil", n, larger[:n], err)
	}
	if file.pendingErr != io.EOF || !file.eof {
		t.Fatalf("state after pushback = eof:%v pendingErr:%v; want deferred EOF retained", file.eof, file.pendingErr)
	}
	if n, err := file.Read(larger[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read deferred EOF = %d, %v; want 0, EOF", n, err)
	}
	if n, err := file.Read(larger[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after deferred EOF = %d, %v; want stable EOF", n, err)
	}
}

func TestFileReadWriteSharedEndpointCanReadDataAppendedAfterEOF(t *testing.T) {
	stream := bytes.NewBufferString("a")
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read at initial EOF = %d, %v; want 0, EOF", n, err)
	}
	if !file.eof {
		t.Fatal("EOF was not latched after exhausted shared stream")
	}

	if n, err := file.Write([]byte("b")); n != 1 || err != nil {
		t.Fatalf("Write after EOF = %d, %v; want 1, nil", n, err)
	}
	if file.eof || file.pendingErr == io.EOF {
		t.Fatalf("successful shared-endpoint write did not clear EOF: eof=%v pendingErr=%v", file.eof, file.pendingErr)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'b' {
		t.Fatalf("Read appended data after EOF = %d, %q, %v; want 1, b, nil", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after appended data = %d, %v; want 0, EOF", n, err)
	}
}

type zeroProgressSharedBuffer struct {
	*bytes.Buffer
}

func (*zeroProgressSharedBuffer) Write([]byte) (int, error) {
	return 0, nil
}

func TestFileReadWriteSharedEndpointZeroLengthWritePreservesEOF(t *testing.T) {
	stream := bytes.NewBufferString("a")
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read at EOF = %d, %v; want 0, EOF", n, err)
	}

	if n, err := file.Write(nil); n != 0 || err != nil {
		t.Fatalf("zero-length Write at EOF = %d, %v; want 0, nil", n, err)
	}
	if !file.eof || file.pendingErr != nil || file.hasPending {
		t.Fatalf("zero-length Write changed EOF state: eof=%v pendingErr=%v hasPending=%v", file.eof, file.pendingErr, file.hasPending)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after zero-length Write = %d, %v; want stable EOF", n, err)
	}

	if n, err := file.Write([]byte("b")); n != 1 || err != nil {
		t.Fatalf("non-empty Write after EOF = %d, %v; want 1, nil", n, err)
	}
	if file.eof || file.pendingErr == io.EOF {
		t.Fatalf("successful write did not clear EOF: eof=%v pendingErr=%v", file.eof, file.pendingErr)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'b' {
		t.Fatalf("Read appended data = %d, %q, %v; want 1, b, nil", n, one[0], err)
	}
}

type invalidCountSharedBuffer struct {
	*bytes.Buffer
	count int
	err   error
}

func (w *invalidCountSharedBuffer) Write([]byte) (int, error) {
	return w.count, w.err
}

type partialErrorSharedBuffer struct {
	*bytes.Buffer
	err error
}

func (w *partialErrorSharedBuffer) Write(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	n, _ := w.Buffer.Write(p[:1])
	return n, w.err
}

func TestFileReadWriteSharedEndpointShortWritePreservesEOF(t *testing.T) {
	stream := &zeroProgressSharedBuffer{Buffer: bytes.NewBufferString("a")}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read at EOF = %d, %v; want 0, EOF", n, err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != -1 {
		t.Fatalf("BytesAvailable before zero-progress Write = %d, %v; want -1 at observed EOF", available, err)
	}

	if n, err := file.Write([]byte("b")); n != 0 || err != io.ErrShortWrite {
		t.Fatalf("zero-progress Write = %d, %v; want 0, ErrShortWrite", n, err)
	}
	if !file.eof || file.pendingErr != nil || file.hasPending {
		t.Fatalf("failed write changed EOF state: eof=%v pendingErr=%v hasPending=%v", file.eof, file.pendingErr, file.hasPending)
	}
	if available, err := file.BytesAvailable(); err != nil || available != -1 {
		t.Fatalf("BytesAvailable after zero-progress Write = %d, %v; want -1 because no bytes were committed", available, err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after failed write = %d, %v; want stable EOF", n, err)
	}
}

func TestFileReadWriteSharedEndpointPartialWriteWithErrorClearsEOF(t *testing.T) {
	writeErr := errors.New("partial shared write")
	stream := &partialErrorSharedBuffer{Buffer: bytes.NewBufferString("a"), err: writeErr}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read at EOF = %d, %v; want 0, EOF", n, err)
	}

	if n, err := file.Write([]byte("bc")); n != 1 || !errors.Is(err, writeErr) {
		t.Fatalf("partial Write = %d, %v; want 1 and original write error", n, err)
	}
	if file.eof || file.pendingErr == io.EOF {
		t.Fatalf("partial successful write did not clear EOF: eof=%v pendingErr=%v", file.eof, file.pendingErr)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 1 {
		t.Fatalf("BytesAvailable after partial Write = %d, %v; want 1 committed byte", available, err)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'b' {
		t.Fatalf("Read partially appended data = %d, %q, %v; want 1, b, nil", n, one[0], err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 0 {
		t.Fatalf("BytesAvailable after consuming committed byte = %d, %v; want 0 before EOF observation", available, err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after partial appended data = %d, %v; want 0, EOF", n, err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != -1 {
		t.Fatalf("BytesAvailable after observing appended-data EOF = %d, %v; want -1", available, err)
	}
}

func TestFileReadWriteSharedEndpointInvalidWriteCountPreservesEOF(t *testing.T) {
	writeErr := errors.New("invalid-count writer error")
	for _, count := range []int{-1, 2} {
		t.Run(fmt.Sprintf("count_%d", count), func(t *testing.T) {
			stream := &invalidCountSharedBuffer{
				Buffer: bytes.NewBufferString("a"),
				count:  count,
				err:    writeErr,
			}
			file, err := NewFile(stream, stream, nil, FileReadWrite)
			if err != nil {
				t.Fatal(err)
				}

			var one [1]byte
			if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
				t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
			}
			if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
				t.Fatalf("Read at EOF = %d, %v; want 0, EOF", n, err)
			}

			n, err := file.Write([]byte("b"))
			if n != 0 || !errors.Is(err, writeErr) || !strings.Contains(err.Error(), "invalid count") {
				t.Fatalf("Write with invalid count %d = %d, %v; want zero and joined count/writer errors", count, n, err)
			}
			if !file.eof || file.pendingErr != nil || file.hasPending {
				t.Fatalf("invalid write count changed EOF state: eof=%v pendingErr=%v hasPending=%v", file.eof, file.pendingErr, file.hasPending)
			}
			if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
				t.Fatalf("Read after invalid write = %d, %v; want stable EOF", n, err)
			}
		})
	}
}

func TestFileReadWriteSharedEndpointPartialWriteWithEOFErrorClearsEOF(t *testing.T) {
	stream := &partialErrorSharedBuffer{Buffer: bytes.NewBufferString("a"), err: io.EOF}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read at EOF = %d, %v; want 0, EOF", n, err)
	}

	if n, err := file.Write([]byte("bc")); n != 1 || err != io.EOF {
		t.Fatalf("partial Write with EOF = %d, %v; want 1, EOF", n, err)
	}
	if file.eof || file.pendingErr == io.EOF {
		t.Fatalf("write progress with EOF error did not clear read EOF: eof=%v pendingErr=%v", file.eof, file.pendingErr)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'b' {
		t.Fatalf("Read partially appended data = %d, %q, %v; want 1, b, nil", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after appended data = %d, %v; want 0, EOF", n, err)
	}
}

func TestFileReadWriteSharedFlushAfterObservedEOFDrainsPublishedBytes(t *testing.T) {
	stream := &sharedFlushAppendStream{
		readable: []byte("old"),
		staged:   []byte("new"),
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var data [3]byte
	if n, err := file.Read(data[:]); n != 3 || err != nil || string(data[:]) != "old" {
		t.Fatalf("initial Read = %d, %q, %v; want 3, old, nil", n, data[:n], err)
	}
	if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read at initial EOF = %d, %v; want 0, EOF", n, err)
	}

	if err := file.Flush(); err != nil {
		t.Fatalf("Flush after observed EOF: %v", err)
	}
	if stream.flushes != 1 {
		t.Fatalf("endpoint flush count = %d; want 1", stream.flushes)
	}
	if len(stream.readable) != 0 || len(stream.staged) != 0 {
		t.Fatalf("remaining readable/staged bytes = %q/%q; want both empty after Flush drains newly published bytes", stream.readable, stream.staged)
	}
	if stream.readCalls != 4 {
		t.Fatalf("endpoint read calls = %d; want 4 (initial data, initial EOF, published data, final EOF)", stream.readCalls)
	}
	if !file.eof || file.pendingErr != io.EOF {
		t.Fatalf("state after Flush = eof:%v pendingErr:%v; want latched EOF after draining published bytes", file.eof, file.pendingErr)
	}
	if file.IsClosed() {
		t.Fatal("Flush closed the shared ReadWrite file")
	}
	if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after Flush = %d, %v; want stable EOF", n, err)
	}
}

func TestFileReadWriteSharedFailedFlushAfterObservedEOFExposesPublishedBytes(t *testing.T) {
	flushErr := errors.New("flush failed after publishing bytes")
	stream := &sharedFlushAppendStream{
		readable: []byte("old"),
		staged:   []byte("new"),
		flushErr: flushErr,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var data [3]byte
	if n, err := file.Read(data[:]); n != 3 || err != nil || string(data[:]) != "old" {
		t.Fatalf("initial Read = %d, %q, %v; want 3, old, nil", n, data[:n], err)
	}
	if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read at initial EOF = %d, %v; want 0, EOF", n, err)
	}

	if err := file.Flush(); !errors.Is(err, flushErr) {
		t.Fatalf("Flush error = %v; want %v", err, flushErr)
	}
	if stream.flushes != 1 || string(stream.readable) != "new" || len(stream.staged) != 0 {
		t.Fatalf("after failed Flush: flushes=%d readable=%q staged=%q; want 1, new, empty", stream.flushes, stream.readable, stream.staged)
	}
	if file.eof || file.pendingErr == io.EOF {
		t.Fatalf("failed Flush retained stale EOF: eof=%v pendingErr=%v", file.eof, file.pendingErr)
	}
	if file.IsClosed() {
		t.Fatal("failed Flush closed the shared ReadWrite file")
	}
	if n, err := file.Read(data[:]); n != 3 || err != nil || string(data[:]) != "new" {
		t.Fatalf("Read published bytes after failed Flush = %d, %q, %v; want 3, new, nil", n, data[:n], err)
	}
	if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after published bytes = %d, %v; want EOF", n, err)
	}
}

func TestFileReadWriteSharedPartialFailedFlushCanRetryWithoutLosingData(t *testing.T) {
	flushErr := errors.New("partial flush failed")
	stream := &sharedFlushAppendStream{
		readable:   []byte("old"),
		staged:     []byte("new"),
		flushErr:   flushErr,
		flushLimit: 2,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var data [3]byte
	if n, err := file.Read(data[:]); n != 3 || err != nil || string(data[:]) != "old" {
		t.Fatalf("initial Read = %d, %q, %v; want 3, old, nil", n, data[:n], err)
	}
	if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read at initial EOF = %d, %v; want EOF", n, err)
	}
	if err := file.Flush(); !errors.Is(err, flushErr) {
		t.Fatalf("first Flush = %v; want %v", err, flushErr)
	}
	if string(stream.readable) != "ne" || string(stream.staged) != "w" {
		t.Fatalf("after partial failed Flush: readable=%q staged=%q; want ne/w", stream.readable, stream.staged)
	}
	if file.eof || file.pendingErr == io.EOF {
		t.Fatalf("partial failed Flush retained stale EOF: eof=%v pendingErr=%v", file.eof, file.pendingErr)
	}
	if n, err := file.Read(data[:]); n != 2 || err != nil || string(data[:n]) != "ne" {
		t.Fatalf("Read published prefix = %d, %q, %v; want 2, ne, nil", n, data[:n], err)
	}
	if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after published prefix = %d, %v; want EOF", n, err)
	}

	stream.flushErr = nil
	stream.flushLimit = 0
	if err := file.Flush(); err != nil {
		t.Fatalf("retry Flush: %v", err)
	}
	if stream.flushes != 2 || len(stream.readable) != 0 || len(stream.staged) != 0 {
		t.Fatalf("after retry: flushes=%d readable=%q staged=%q; want 2 and both buffers empty", stream.flushes, stream.readable, stream.staged)
	}
	if !file.eof || file.pendingErr != io.EOF {
		t.Fatalf("state after retry = eof:%v pendingErr:%v; want EOF", file.eof, file.pendingErr)
	}
	if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after retry Flush = %d, %v; want stable EOF", n, err)
	}
}

func TestFileReadWriteSharedRepeatedPartialFlushRetriesDoNotDuplicateBytes(t *testing.T) {
	flushErr := errors.New("partial flush failed")
	stream := &sharedFlushAppendStream{
		readable:   []byte("old"),
		staged:     []byte("new"),
		flushErr:   flushErr,
		flushLimit: 1,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var data [3]byte
	if n, err := file.Read(data[:]); n != 3 || err != nil || string(data[:n]) != "old" {
		t.Fatalf("initial Read = %d, %q, %v; want 3, old, nil", n, data[:n], err)
	}
	if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
		t.Fatalf("initial EOF Read = %d, %v; want EOF", n, err)
	}

	for attempt, want := range []string{"n", "e"} {
		if err := file.Flush(); !errors.Is(err, flushErr) {
			t.Fatalf("Flush attempt %d = %v; want %v", attempt+1, err, flushErr)
		}
		if got := string(stream.readable); got != want {
			t.Fatalf("readable after Flush attempt %d = %q; want %q", attempt+1, got, want)
		}
		if n, err := file.Read(data[:]); n != 1 || err != nil || string(data[:n]) != want {
			t.Fatalf("Read after Flush attempt %d = %d, %q, %v; want 1, %q, nil", attempt+1, n, data[:n], err, want)
		}
		if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
			t.Fatalf("EOF after Flush attempt %d = %d, %v; want EOF", attempt+1, n, err)
		}
	}

	stream.flushErr = nil
	if err := file.Flush(); err != nil {
		t.Fatalf("final Flush retry: %v", err)
	}
	if stream.flushes != 3 || len(stream.readable) != 0 || len(stream.staged) != 0 {
		t.Fatalf("after final retry: flushes=%d readable=%q staged=%q; want 3 and empty buffers", stream.flushes, stream.readable, stream.staged)
	}
	if got := string(stream.readBytes); got != "oldnew" {
		t.Fatalf("bytes consumed from shared stream = %q; want oldnew exactly once", got)
	}
	if !file.eof || file.pendingErr != io.EOF {
		t.Fatalf("state after final retry = eof:%v pendingErr:%v; want EOF", file.eof, file.pendingErr)
	}
	if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after final retry = %d, %v; want stable EOF", n, err)
	}
}

func TestFileReadWriteSharedEmptyFlushThenWriteAndFlushDrainsNewBytes(t *testing.T) {
	stream := &sharedFlushAppendStream{readable: []byte("old")}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var data [3]byte
	if n, err := file.Read(data[:]); n != 3 || err != nil || string(data[:n]) != "old" {
		t.Fatalf("initial Read = %d, %q, %v; want 3, old, nil", n, data[:n], err)
	}
	if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
		t.Fatalf("initial EOF = %d, %v; want EOF", n, err)
	}
	if err := file.Flush(); err != nil {
		t.Fatalf("empty Flush at EOF: %v", err)
	}
	if stream.flushes != 1 || !file.eof || file.pendingErr != io.EOF {
		t.Fatalf("after empty Flush: flushes=%d eof=%v pendingErr=%v; want 1 and stable EOF", stream.flushes, file.eof, file.pendingErr)
	}

	if n, err := file.Write([]byte("new")); n != 3 || err != nil {
		t.Fatalf("Write after empty Flush = %d, %v; want 3, nil", n, err)
	}
	if file.eof || file.pendingErr == io.EOF {
		t.Fatalf("Write did not invalidate EOF after empty Flush: eof=%v pendingErr=%v", file.eof, file.pendingErr)
	}
	if err := file.Flush(); err != nil {
		t.Fatalf("Flush after Write: %v", err)
	}
	if stream.flushes != 2 || len(stream.readable) != 0 || len(stream.staged) != 0 {
		t.Fatalf("after second Flush: flushes=%d readable=%q staged=%q; want 2 and empty buffers", stream.flushes, stream.readable, stream.staged)
	}
	if got := string(stream.readBytes); got != "oldnew" {
		t.Fatalf("bytes consumed by shared endpoint = %q; want oldnew exactly once", got)
	}
	if !file.eof || file.pendingErr != io.EOF {
		t.Fatalf("state after second Flush = eof:%v pendingErr:%v; want stable EOF", file.eof, file.pendingErr)
	}
	if file.IsClosed() {
		t.Fatal("Flush closed the shared ReadWrite file")
	}
}



func TestFileReadWriteSharedFlushDiscardsPushbackAfterDeferredEOFAndDrainsPublishedBytes(t *testing.T) {
	stream := &sharedFlushAppendStream{
		readable:    []byte("old"),
		staged:      []byte("new"),
		eofWithData: true,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var data [4]byte
	if n, err := file.Read(data[:3]); n != 3 || err != nil || string(data[:3]) != "old" {
		t.Fatalf("initial data+EOF Read = %d, %q, %v; want 3, old, nil", n, data[:3], err)
	}
	if !file.eof || file.pendingErr != io.EOF {
		t.Fatalf("state after data+EOF Read: eof=%v pendingErr=%v; want deferred EOF", file.eof, file.pendingErr)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte at deferred EOF: %v", err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 1 {
		t.Fatalf("BytesAvailable with pushed-back byte and deferred EOF = %d, %v; want 1", available, err)
	}

	if err := file.Flush(); err != nil {
		t.Fatalf("Flush with pushed-back byte and deferred EOF: %v", err)
	}
	if stream.flushes != 1 {
		t.Fatalf("endpoint Flush calls = %d; want 1", stream.flushes)
	}
	if got := string(stream.readBytes); got != "oldnew" {
		t.Fatalf("bytes consumed from shared endpoint = %q; want oldnew exactly once", got)
	}
	if len(stream.readable) != 0 || len(stream.staged) != 0 {
		t.Fatalf("remaining readable/staged bytes = %q/%q; want both empty", stream.readable, stream.staged)
	}
	if stream.readCalls != 2 {
		t.Fatalf("endpoint Read calls = %d; want 2 (initial data+EOF and published data+EOF)", stream.readCalls)
	}
	if file.hasPending || file.canUnread || !file.eof || file.pendingErr != io.EOF {
		t.Fatalf("state after Flush: pending=%v canUnread=%v eof=%v pendingErr=%v; want cleared pushback and stable EOF",
			file.hasPending, file.canUnread, file.eof, file.pendingErr)
	}
	if file.IsClosed() {
		t.Fatal("Flush closed the shared ReadWrite file")
	}
	if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after Flush = %d, %v; want stable EOF", n, err)
	}
}


func TestFileReadWriteSharedFlushDefersPublishedBytesBehindPendingReadError(t *testing.T) {
	readErr := errors.New("shared read failed before output flush")
	stream := &sharedFlushAppendAvailabilityStream{sharedFlushAppendStream: &sharedFlushAppendStream{
		readable: []byte("old"),
		staged:   []byte("new"),
		readErr:  readErr,
	}}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	if !file.sharedIO {
		t.Fatal("NewFile did not recognize the shared reader/writer endpoint")
	}

	var data [4]byte
	if n, err := file.Read(data[:3]); n != 3 || err != nil || string(data[:3]) != "old" {
		t.Fatalf("initial data+error Read = %d, %q, %v; want 3, old, nil", n, data[:3], err)
	}
	if !errors.Is(file.pendingErr, readErr) {
		t.Fatalf("deferred read error = %v; want original error", file.pendingErr)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte before Flush: %v", err)
	}

	if err := file.Flush(); !errors.Is(err, readErr) {
		t.Fatalf("Flush = %v; want deferred read error", err)
	}
	if stream.flushes != 1 || string(stream.readable) != "new" || len(stream.staged) != 0 {
		t.Fatalf("after output Flush: flushes=%d readable=%q staged=%q; want published new bytes", stream.flushes, stream.readable, stream.staged)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 1 {
		t.Fatalf("BytesAvailable while deferred read error blocks published data = %d, %v; want pushback only", available, err)
	}

	// A retry while the deferred read error is still pending may flush the
	// writer again, but must neither replace the error nor duplicate published
	// bytes or discard wrapper pushback.
	if err := file.Flush(); !errors.Is(err, readErr) {
		t.Fatalf("repeated Flush = %v; want the same deferred read error", err)
	}
	if stream.flushes != 2 || string(stream.readable) != "new" || len(stream.staged) != 0 {
		t.Fatalf("after repeated Flush: flushes=%d readable=%q staged=%q; want one published copy of new", stream.flushes, stream.readable, stream.staged)
	}
	if !file.hasPending || file.pendingByte != 'd' || file.pendingErr != readErr || file.canUnread || file.eof {
		t.Fatalf("state after failed input Flush: pending=%v byte=%q pendingErr=%v canUnread=%v eof=%v; want pushback and deferred error preserved",
			file.hasPending, file.pendingByte, file.pendingErr, file.canUnread, file.eof)
	}

	if n, err := file.Read(data[:]); n != 1 || err != nil || data[0] != 'd' {
		t.Fatalf("Read pushback before deferred error = %d, %q, %v; want 1, d, nil", n, data[:n], err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 0 {
		t.Fatalf("BytesAvailable after pushback before deferred error delivery = %d, %v; want 0", available, err)
	}
	if n, err := file.Read(data[:]); n != 0 || !errors.Is(err, readErr) {
		t.Fatalf("Read deferred error = %d, %v; want original read error", n, err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 3 {
		t.Fatalf("BytesAvailable after deferred error delivery = %d, %v; want three published bytes", available, err)
	}
	if n, err := file.Read(data[:]); n != 3 || err != nil || string(data[:n]) != "new" {
		t.Fatalf("Read published bytes after deferred error = %d, %q, %v; want 3, new, nil", n, data[:n], err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 0 {
		t.Fatalf("BytesAvailable after consuming published bytes = %d, %v; want 0 before EOF drain", available, err)
	}
	if got := string(stream.readBytes); got != "oldnew" {
		t.Fatalf("bytes consumed from shared endpoint = %q; want oldnew exactly once", got)
	}
	if err := file.Flush(); err != nil {
		t.Fatalf("Flush after deferred error delivery: %v", err)
	}
	if !file.eof || file.pendingErr != io.EOF || file.hasPending || file.canUnread || file.IsClosed() {
		t.Fatalf("final state: eof=%v pendingErr=%v pending=%v canUnread=%v closed=%v; want stable EOF, cleared input, open",
			file.eof, file.pendingErr, file.hasPending, file.canUnread, file.IsClosed())
	}
	if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after final Flush = %d, %v; want stable EOF", n, err)
	}
}

func TestFileReadWriteCloseAfterFlushDeferredReadErrorReleasesState(t *testing.T) {
	readErr := errors.New("shared read failed before close")
	closeErr := errors.New("shared endpoint close failed")
	stream := &sharedFlushAppendStream{
		readable: []byte("old"),
		staged:   []byte("new"),
		readErr:  readErr,
		closeErr: closeErr,
	}
	file, err := NewFile(stream, stream, stream, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	if !file.sharedIO {
		t.Fatal("NewFile did not recognize the shared reader/writer endpoint")
	}

	var data [3]byte
	if n, err := file.Read(data[:]); n != 3 || err != nil || string(data[:]) != "old" {
		t.Fatalf("initial data+error Read = %d, %q, %v; want 3, old, nil", n, data[:], err)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte before Flush: %v", err)
	}
	if err := file.Flush(); !errors.Is(err, readErr) {
		t.Fatalf("Flush = %v; want deferred read error", err)
	}
	if !file.hasPending || file.pendingErr != readErr || file.pendingByte != 'd' {
		t.Fatalf("pre-Close input state: pending=%v byte=%q err=%v; want preserved pushback and read error",
			file.hasPending, file.pendingByte, file.pendingErr)
	}

	if err := file.Close(); !errors.Is(err, closeErr) {
		t.Fatalf("Close = %v; want underlying close error", err)
	}
	if stream.flushes != 2 || stream.closeCalls != 1 || stream.closeReadable != "new" {
		t.Fatalf("endpoint lifecycle: flushes=%d closeCalls=%d closeReadable=%q; want 2, 1, new",
			stream.flushes, stream.closeCalls, stream.closeReadable)
	}
	if !file.IsClosed() || file.reader != nil || file.writer != nil || file.closer != nil ||
		file.sharedIO || file.eof || file.pendingErr != nil || file.pendingByte != 0 ||
		file.hasPending || file.canUnread || file.lastReadByte != 0 {
		t.Fatalf("state after Close: closed=%v reader=%v writer=%v closer=%v shared=%v eof=%v pendingErr=%v pendingByte=%q hasPending=%v canUnread=%v lastReadByte=%q; want terminal cleared state",
			file.IsClosed(), file.reader, file.writer, file.closer, file.sharedIO, file.eof,
			file.pendingErr, file.pendingByte, file.hasPending, file.canUnread, file.lastReadByte)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("idempotent Close = %v; want nil", err)
	}
	if stream.closeCalls != 1 {
		t.Fatalf("underlying Close calls after retry = %d; want 1", stream.closeCalls)
	}
}

func TestFileReadWriteSharedFailedFlushPreservesPushbackAfterPublishingBytes(t *testing.T) {
	flushErr := errors.New("shared output flush failed after publishing pushed-back input")
	stream := &sharedFlushAppendStream{
		readable:    []byte("old"),
		staged:      []byte("new"),
		flushErr:    flushErr,
		eofWithData: true,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var data [4]byte
	if n, err := file.Read(data[:]); n != 3 || err != nil || string(data[:n]) != "old" {
		t.Fatalf("initial data+EOF Read = %d, %q, %v; want 3, old, nil", n, data[:n], err)
	}
	if !file.eof || file.pendingErr != io.EOF {
		t.Fatalf("state after data+EOF Read: eof=%v pendingErr=%v; want deferred EOF", file.eof, file.pendingErr)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte before failed Flush: %v", err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 1 {
		t.Fatalf("BytesAvailable before failed Flush = %d, %v; want pushed-back byte only", available, err)
	}

	if err := file.Flush(); !errors.Is(err, flushErr) {
		t.Fatalf("Flush error = %v; want %v", err, flushErr)
	}
	if stream.flushes != 1 || string(stream.readable) != "new" || len(stream.staged) != 0 {
		t.Fatalf("endpoint after failed Flush: flushes=%d readable=%q staged=%q; want 1, new, empty", stream.flushes, stream.readable, stream.staged)
	}
	if !file.hasPending || file.pendingByte != 'd' || !file.canUnread {
		t.Fatalf("pushback after failed Flush: hasPending=%v byte=%q canUnread=%v; want pushed-back d", file.hasPending, file.pendingByte, file.canUnread)
	}
	if file.eof || file.pendingErr == io.EOF || file.IsClosed() {
		t.Fatalf("state after failed Flush: eof=%v pendingErr=%v closed=%v; want reopened input and open file", file.eof, file.pendingErr, file.IsClosed())
	}

	n, err := file.Read(data[:])
	if n != 4 || err != nil || string(data[:n]) != "dnew" {
		t.Fatalf("Read after failed Flush = %d, %q, %v; want 4, dnew, nil", n, data[:n], err)
	}
	if got := string(stream.readBytes); got != "oldnew" {
		t.Fatalf("bytes consumed from shared endpoint = %q; want oldnew exactly once", got)
	}
	if len(stream.readable) != 0 || len(stream.staged) != 0 {
		t.Fatalf("remaining readable/staged bytes = %q/%q; want empty", stream.readable, stream.staged)
	}
	if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after published sequence = %d, %v; want EOF", n, err)
	}
	if !file.eof || file.pendingErr != nil || file.IsClosed() {
		t.Fatalf("final state: eof=%v pendingErr=%v closed=%v; want stable EOF and open file", file.eof, file.pendingErr, file.IsClosed())
	}
}


func TestFileReadWriteSharedWriteAfterDeferredEOFPreservesPushback(t *testing.T) {
	stream := &sharedEOFAppendStream{data: []byte("abc")}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var initial [3]byte
	if n, err := file.Read(initial[:]); n != 3 || err != nil || string(initial[:]) != "abc" {
		t.Fatalf("initial data+EOF Read = %d, %q, %v; want 3, abc, nil", n, initial, err)
	}
	if !file.eof || file.pendingErr != io.EOF {
		t.Fatalf("state after initial data+EOF Read: eof=%v pendingErr=%v; want deferred EOF", file.eof, file.pendingErr)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte at deferred EOF: %v", err)
	}

	if n, err := file.Write([]byte("new")); n != 3 || err != nil {
		t.Fatalf("Write after deferred EOF = %d, %v; want 3, nil", n, err)
	}
	if file.eof || file.pendingErr == io.EOF || !file.hasPending || file.pendingByte != 'c' {
		t.Fatalf("state after shared Write: eof=%v pendingErr=%v hasPending=%v byte=%q; want reopened stream and pushed-back c",
			file.eof, file.pendingErr, file.hasPending, file.pendingByte)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 4 {
		t.Fatalf("BytesAvailable after shared Write = %d, %v; want 4 (pushback + appended bytes)", available, err)
	}

	var combined [4]byte
	if n, err := file.Read(combined[:]); n != 4 || err != nil || string(combined[:]) != "cnew" {
		t.Fatalf("Read pushed-back and appended bytes = %d, %q, %v; want 4, cnew, nil", n, combined, err)
	}
	if got := string(stream.data); got != "" {
		t.Fatalf("remaining shared endpoint data = %q; want empty", got)
	}
	if n, err := file.Read(combined[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after appended data = %d, %v; want stable EOF", n, err)
	}
	if !file.eof || file.pendingErr != nil || file.IsClosed() {
		t.Fatalf("final state: eof=%v pendingErr=%v closed=%v; want stable EOF and open file", file.eof, file.pendingErr, file.IsClosed())
	}
}


func TestFileWriteDiscardingUnreadDropsSharedPushbackAfterCommittedWrite(t *testing.T) {
	endpoint := bytes.NewBufferString("ab")
	file, err := NewFile(endpoint, endpoint, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte before write = %v", err)
	}
	if n, err := file.WriteDiscardingUnread([]byte("X")); n != 1 || err != nil {
		t.Fatalf("WriteDiscardingUnread = %d, %v; want 1, nil", n, err)
	}
	if file.hasPending || file.canUnread {
		t.Fatalf("read state after committed write: hasPending=%v canUnread=%v; want both false", file.hasPending, file.canUnread)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'b' {
		t.Fatalf("Read after WriteDiscardingUnread = %d, %q, %v; want 1, b, nil", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'X' {
		t.Fatalf("Read appended byte = %d, %q, %v; want 1, X, nil", n, one[0], err)
	}
}


func TestReadWriteFilePartialSharedWriteErrorPreservesPushbackBeforeDeferredReadError(t *testing.T) {
	readErr := errors.New("deferred shared read error before partial write")
	writeErr := errors.New("partial shared write after deferred read error")
	stream := &sharedPartialWriteErrorStream{
		data:     []byte("a"),
		readErr:  readErr,
		writeErr: writeErr,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("data+error Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if !errors.Is(file.pendingErr, readErr) {
		t.Fatalf("deferred read error = %v; want original read error", file.pendingErr)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte before deferred error delivery: %v", err)
	}

	if n, err := file.Write([]byte("bc")); n != 1 || !errors.Is(err, writeErr) {
		t.Fatalf("partial Write = %d, %v; want one committed byte and original write error", n, err)
	}
	if !file.hasPending || file.pendingByte != 'a' || !errors.Is(file.pendingErr, readErr) {
		t.Fatalf("state after partial Write: pending=%v byte=%q pendingErr=%v; want pushed-back a and deferred read error", file.hasPending, file.pendingByte, file.pendingErr)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 1 {
		t.Fatalf("BytesAvailable before pushback read = %d, %v; want pushback only", available, err)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("Read pushback before deferred error = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 0 {
		t.Fatalf("BytesAvailable while deferred read error remains = %d, %v; want 0", available, err)
	}
	if n, err := file.Read(one[:]); n != 0 || !errors.Is(err, readErr) {
		t.Fatalf("Read deferred error = %d, %v; want original read error", n, err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 1 {
		t.Fatalf("BytesAvailable after deferred error delivery = %d, %v; want committed byte", available, err)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'b' {
		t.Fatalf("Read committed partial byte = %d, %q, %v; want 1, b, nil", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after committed byte = %d, %v; want EOF", n, err)
	}
}

func TestReadWriteFileRetriesOnlyUnwrittenSuffixAfterDeferredReadError(t *testing.T) {
	readErr := errors.New("deferred shared read error before write retry")
	writeErr := errors.New("partial shared write requiring suffix retry")
	stream := &sharedPartialWriteErrorStream{
		data:         []byte("a"),
		readErr:      readErr,
		writeErr:     writeErr,
		writeErrOnce: true,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("data+error Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte: %v", err)
	}
	if n, err := file.Write([]byte("bc")); n != 1 || !errors.Is(err, writeErr) {
		t.Fatalf("initial partial Write = %d, %v; want committed b and write error", n, err)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("Read pushback = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 0 || !errors.Is(err, readErr) {
		t.Fatalf("Read deferred error = %d, %v; want original read error", n, err)
	}

	if n, err := file.Write([]byte("c")); n != 1 || err != nil {
		t.Fatalf("retry unwritten suffix = %d, %v; want 1, nil", n, err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 2 {
		t.Fatalf("BytesAvailable after suffix retry = %d, %v; want 2 committed bytes", available, err)
	}
	var committed [2]byte
	if n, err := file.Read(committed[:]); n != 2 || err != nil || string(committed[:]) != "bc" {
		t.Fatalf("Read committed output = %d, %q, %v; want exactly bc", n, committed[:], err)
	}
	if len(stream.data) != 0 {
		t.Fatalf("remaining shared endpoint data = %q; want empty", stream.data)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after retried suffix = %d, %v; want EOF", n, err)
	}
}

func TestReadWriteFileDiscardingUnreadRetriesSharedWriteErrorBeforeDeferredReadError(t *testing.T) {
	readErr := errors.New("deferred shared read error before discarding write retry")
	writeErr := errors.New("partial shared write error while discarding unread")
	stream := &sharedPartialWriteErrorStream{
		data:         []byte("a"),
		readErr:      readErr,
		writeErr:     writeErr,
		writeErrOnce: true,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("data+error Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte: %v", err)
	}

	for _, tc := range []struct {
		input   string
		want    byte
		wantErr error
	}{
		{input: "bcde", want: 'b', wantErr: writeErr},
		{input: "cde", want: 'c', wantErr: io.ErrShortWrite},
		{input: "de", want: 'd', wantErr: io.ErrShortWrite},
		{input: "e", want: 'e'},
	} {
		n, err := file.WriteDiscardingUnread([]byte(tc.input))
		if n != 1 || (tc.wantErr != nil && !errors.Is(err, tc.wantErr)) || (tc.wantErr == nil && err != nil) {
			t.Fatalf("WriteDiscardingUnread(%q) = %d, %v; want one byte %q and error %v", tc.input, n, err, tc.want, tc.wantErr)
		}
		if got := stream.data[len(stream.data)-1]; got != tc.want {
			t.Fatalf("last committed byte after WriteDiscardingUnread(%q) = %q; want %q", tc.input, got, tc.want)
		}
		if file.hasPending {
			t.Fatalf("WriteDiscardingUnread(%q) retained pushed-back byte %q; want it discarded after committed output", tc.input, file.pendingByte)
		}
		if !errors.Is(file.pendingErr, readErr) {
			t.Fatalf("pending read error after WriteDiscardingUnread(%q) = %v; want original deferred error", tc.input, file.pendingErr)
		}
	}

	if n, err := file.Read(one[:]); n != 0 || !errors.Is(err, readErr) {
		t.Fatalf("Read deferred error = %d, %v; want original read error before output", n, err)
	}
	var committed [4]byte
	if n, err := file.Read(committed[:]); n != 4 || err != nil || string(committed[:]) != "bcde" {
		t.Fatalf("Read committed output = %d, %q, %v; want exactly bcde", n, committed[:], err)
	}
	if len(stream.data) != 0 {
		t.Fatalf("remaining shared endpoint data = %q; want empty", stream.data)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after committed output = %d, %v; want EOF", n, err)
	}
}

func TestReadWriteFileRepeatedShortSharedWritesPreserveWriteErrorRetryState(t *testing.T) {
	readErr := errors.New("deferred read error across repeated short writes with write failure")
	writeErr := errors.New("first shared short write failure")
	stream := &sharedPartialWriteErrorStream{
		data:         []byte("a"),
		readErr:      readErr,
		writeErr:     writeErr,
		writeErrOnce: true,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("data+error Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte: %v", err)
	}

	for _, tc := range []struct {
		input   string
		want    byte
		wantErr error
	}{
		{input: "bcde", want: 'b', wantErr: writeErr},
		{input: "cde", want: 'c', wantErr: io.ErrShortWrite},
		{input: "de", want: 'd', wantErr: io.ErrShortWrite},
		{input: "e", want: 'e'},
	} {
		n, err := file.Write([]byte(tc.input))
		if n != 1 || (tc.wantErr != nil && !errors.Is(err, tc.wantErr)) || (tc.wantErr == nil && err != nil) {
			t.Fatalf("Write(%q) = %d, %v; want one byte %q and error %v", tc.input, n, err, tc.want, tc.wantErr)
		}
		if got := stream.data[len(stream.data)-1]; got != tc.want {
			t.Fatalf("last committed byte after Write(%q) = %q; want %q", tc.input, got, tc.want)
		}
		if !errors.Is(file.pendingErr, readErr) || !file.hasPending || file.pendingByte != 'a' {
			t.Fatalf("state after Write(%q): pending=%v byte=%q pendingErr=%v; want pushed-back a and deferred read error", tc.input, file.hasPending, file.pendingByte, file.pendingErr)
		}
	}

	if available, err := file.BytesAvailable(); err != nil || available != 1 {
		t.Fatalf("BytesAvailable before pushback = %d, %v; want 1", available, err)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("Read pushback = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 0 {
		t.Fatalf("BytesAvailable while deferred error pending = %d, %v; want 0", available, err)
	}
	if n, err := file.Read(one[:]); n != 0 || !errors.Is(err, readErr) {
		t.Fatalf("Read deferred error = %d, %v; want original read error", n, err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 4 {
		t.Fatalf("BytesAvailable after deferred error delivery = %d, %v; want 4", available, err)
	}
	var committed [4]byte
	if n, err := file.Read(committed[:]); n != 4 || err != nil || string(committed[:]) != "bcde" {
		t.Fatalf("Read committed bytes = %d, %q, %v; want exactly bcde", n, committed[:], err)
	}
	if len(stream.data) != 0 {
		t.Fatalf("remaining shared data = %q; want empty", stream.data)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after committed bytes = %d, %v; want EOF", n, err)
	}
}

func TestReadWriteFileRepeatedShortSharedWritesPreserveDeferredReadErrorOrdering(t *testing.T) {
	readErr := errors.New("deferred read error across repeated short writes")
	stream := &sharedPartialWriteErrorStream{
		data:    []byte("a"),
		readErr: readErr,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("data+error Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte: %v", err)
	}

	for _, tc := range []struct {
		input string
		want  byte
	}{
		{input: "bcde", want: 'b'},
		{input: "cde", want: 'c'},
		{input: "de", want: 'd'},
		{input: "e", want: 'e'},
	} {
		n, err := file.Write([]byte(tc.input))
		if n != 1 || (tc.want != 'e' && !errors.Is(err, io.ErrShortWrite)) || (tc.want == 'e' && err != nil) {
			t.Fatalf("Write(%q) = %d, %v; want one byte %q and expected short-write status", tc.input, n, err, tc.want)
		}
		if got := stream.data[len(stream.data)-1]; got != tc.want {
			t.Fatalf("last committed byte after Write(%q) = %q; want %q", tc.input, got, tc.want)
		}
		if !errors.Is(file.pendingErr, readErr) || !file.hasPending || file.pendingByte != 'a' {
			t.Fatalf("state after Write(%q): pending=%v byte=%q pendingErr=%v; want pushed-back a and deferred read error", tc.input, file.hasPending, file.pendingByte, file.pendingErr)
		}
	}
	if available, err := file.BytesAvailable(); err != nil || available != 1 {
		t.Fatalf("BytesAvailable before pushback = %d, %v; want 1", available, err)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("Read pushback = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 0 {
		t.Fatalf("BytesAvailable while deferred error pending = %d, %v; want 0", available, err)
	}
	if n, err := file.Read(one[:]); n != 0 || !errors.Is(err, readErr) {
		t.Fatalf("Read deferred error = %d, %v; want original read error", n, err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 4 {
		t.Fatalf("BytesAvailable after deferred error delivery = %d, %v; want 4", available, err)
	}
	var committed [4]byte
	if n, err := file.Read(committed[:]); n != 4 || err != nil || string(committed[:]) != "bcde" {
		t.Fatalf("Read committed bytes = %d, %q, %v; want exactly bcde", n, committed[:], err)
	}
	if len(stream.data) != 0 {
		t.Fatalf("remaining shared data = %q; want empty", stream.data)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after committed bytes = %d, %v; want EOF", n, err)
	}
}

func TestReadWriteFilePartialSharedWriteErrorPreservesPushbackAfterEOF(t *testing.T) {
	writeErr := errors.New("partial shared write with pushed-back input")
	stream := &sharedPartialWriteErrorStream{
		data:     []byte("a"),
		writeErr: writeErr,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read at EOF = %d, %v; want 0, EOF", n, err)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte after observed EOF: %v", err)
	}

	if n, err := file.Write([]byte("bc")); n != 1 || !errors.Is(err, writeErr) {
		t.Fatalf("partial shared Write = %d, %v; want 1 and original write error", n, err)
	}
	if file.eof || file.pendingErr == io.EOF || !file.hasPending || file.pendingByte != 'a' || file.canUnread {
		t.Fatalf("state after partial Write: eof=%v pendingErr=%v hasPending=%v byte=%q canUnread=%v; want EOF cleared and pushed-back a retained",
			file.eof, file.pendingErr, file.hasPending, file.pendingByte, file.canUnread)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 2 {
		t.Fatalf("BytesAvailable after partial Write = %d, %v; want 2 (pushback + appended byte)", available, err)
	}

	var combined [2]byte
	if n, err := file.Read(combined[:]); n != 2 || err != nil || string(combined[:]) != "ab" {
		t.Fatalf("Read pushed-back and appended bytes = %d, %q, %v; want 2, ab, nil", n, combined, err)
	}
	if len(stream.data) != 0 {
		t.Fatalf("remaining shared endpoint data = %q; want empty", stream.data)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after combined data = %d, %v; want stable EOF", n, err)
	}
	if !file.eof || file.pendingErr != nil || file.IsClosed() {
		t.Fatalf("final state: eof=%v pendingErr=%v closed=%v; want stable EOF and open file", file.eof, file.pendingErr, file.IsClosed())
	}
}


func TestFileReadWriteSharedZeroLengthWritePreservesUnreadEligibility(t *testing.T) {
	stream := bytes.NewBufferString("ab")
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if n, err := file.Write(nil); n != 0 || err != nil {
		t.Fatalf("zero-length Write = %d, %v; want 0, nil", n, err)
	}
	if !file.canUnread || file.lastReadByte != 'a' {
		t.Fatalf("zero-length Write changed unread state: canUnread=%v lastReadByte=%q; want true, a",
			file.canUnread, file.lastReadByte)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte after zero-length Write: %v", err)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("Read pushed-back byte = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'b' {
		t.Fatalf("Read following byte = %d, %q, %v; want 1, b, nil", n, one[0], err)
	}
	if stream.Len() != 0 {
		t.Fatalf("remaining shared endpoint data = %q; want empty", stream.String())
	}
}


func TestFileReadWriteZeroLengthReadPreservesPendingInputState(t *testing.T) {
	for _, empty := range [][]byte{nil, {}} {
		name := "nil"
		if empty != nil {
			name = "empty"
		}
		t.Run(name, func(t *testing.T) {
			stream := bytes.NewBufferString("ab")
			file, err := NewFile(stream, stream, nil, FileReadWrite)
			if err != nil {
				t.Fatal(err)
			}
			var one [1]byte
			if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
				t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
			}
			if n, err := file.Read(empty); n != 0 || err != nil {
				t.Fatalf("zero-length Read = %d, %v; want 0, nil", n, err)
			}
			if !file.canUnread || file.lastReadByte != 'a' {
				t.Fatalf("zero-length Read changed unread state: canUnread=%v lastReadByte=%q; want true, a",
					file.canUnread, file.lastReadByte)
			}
			if err := file.UnreadByte(); err != nil {
				t.Fatalf("UnreadByte after zero-length Read: %v", err)
			}
			if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
				t.Fatalf("Read pushed-back byte = %d, %q, %v; want 1, a, nil", n, one[0], err)
			}
			if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'b' {
				t.Fatalf("Read following byte = %d, %q, %v; want 1, b, nil", n, one[0], err)
			}
		})
	}

	t.Run("deferred EOF remains pending", func(t *testing.T) {
		stream := &sharedEOFAppendStream{data: []byte("x")}
		file, err := NewFile(stream, stream, nil, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		var one [1]byte
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'x' {
			t.Fatalf("data+EOF Read = %d, %q, %v; want 1, x, nil", n, one[0], err)
		}
		if file.pendingErr != io.EOF || !file.eof {
			t.Fatalf("state after data+EOF = pendingErr:%v eof:%v; want deferred EOF", file.pendingErr, file.eof)
		}
		if n, err := file.Read(nil); n != 0 || err != nil {
			t.Fatalf("zero-length Read with deferred EOF = %d, %v; want 0, nil", n, err)
		}
		if file.pendingErr != io.EOF || !file.eof || !file.canUnread {
			t.Fatalf("zero-length Read consumed deferred state: pendingErr=%v eof=%v canUnread=%v; want EOF pending and last byte still unread-eligible",
				file.pendingErr, file.eof, file.canUnread)
		}
		if err := file.UnreadByte(); err != nil {
			t.Fatalf("UnreadByte after zero-length Read with deferred EOF: %v", err)
		}
		if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'x' {
			t.Fatalf("Read pushed-back byte = %d, %q, %v; want 1, x, nil", n, one[0], err)
		}
		if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
			t.Fatalf("Read after pushed-back byte = %d, %v; want deferred EOF", n, err)
		}
	})
}


func TestFileReadZeroLengthDoesNotCallHostReader(t *testing.T) {
	readErr := errors.New("one-shot reader result")
	reader := &sequenceFileReader{results: []fileReadResult{
		{data: []byte("x"), err: readErr},
	}}
	file, err := NewFile(reader, nil, nil, FileReadOnly)
	if err != nil {
		t.Fatal(err)
	}

	for _, empty := range [][]byte{nil, {}} {
		if n, err := file.Read(empty); n != 0 || err != nil {
			t.Fatalf("zero-length Read = %d, %v; want 0, nil", n, err)
		}
		if reader.readCalls != 0 || len(reader.results) != 1 {
			t.Fatalf("zero-length Read touched host reader: calls=%d remaining results=%d; want 0, 1",
				reader.readCalls, len(reader.results))
		}
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'x' {
		t.Fatalf("non-empty Read = %d, %q, %v; want 1, x, nil", n, one[0], err)
	}
	if reader.readCalls != 1 || len(reader.results) != 0 || file.pendingErr != readErr {
		t.Fatalf("state after non-empty Read: calls=%d remaining=%d pendingErr=%v; want 1, 0, deferred error",
			reader.readCalls, len(reader.results), file.pendingErr)
	}
	if n, err := file.Read(one[:]); n != 0 || !errors.Is(err, readErr) {
		t.Fatalf("deferred Read error = %d, %v; want %v", n, err, readErr)
	}
}

func TestReadWriteFileZeroProgressWritePreservesDeferredEOFAndPushback(t *testing.T) {
	stream := &partialWriteSharedStream{
		data:       []byte("abc"),
		writeLimit: 0,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var data [3]byte
	if n, err := file.Read(data[:]); n != 3 || err != nil || string(data[:]) != "abc" {
		t.Fatalf("initial data+EOF Read = %d, %q, %v; want 3, abc, nil", n, data[:], err)
	}
	if !file.eof || file.pendingErr != io.EOF {
		t.Fatalf("state after data+EOF Read: eof=%v pendingErr=%v; want deferred EOF", file.eof, file.pendingErr)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte at deferred EOF: %v", err)
	}

	if n, err := file.Write([]byte("new")); n != 0 || !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("zero-progress shared Write = %d, %v; want 0 and io.ErrShortWrite", n, err)
	}
	if !file.eof || file.pendingErr != io.EOF || !file.hasPending ||
		file.pendingByte != 'c' || file.canUnread {
		t.Fatalf("state after zero-progress Write: eof=%v pendingErr=%v pending=%v byte=%q canUnread=%v; want deferred EOF and pushed-back c",
			file.eof, file.pendingErr, file.hasPending, file.pendingByte, file.canUnread)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 1 {
		t.Fatalf("BytesAvailable after zero-progress Write = %d, %v; want pushed-back byte only", available, err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'c' {
		t.Fatalf("Read pushed-back byte after zero-progress Write = %d, %q, %v; want 1, c, nil", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read deferred EOF after pushback = %d, %v; want 0, EOF", n, err)
	}
	if !file.eof || file.pendingErr != nil || file.hasPending || file.IsClosed() {
		t.Fatalf("final state: eof=%v pendingErr=%v pending=%v closed=%v; want stable EOF and open file",
			file.eof, file.pendingErr, file.hasPending, file.IsClosed())
	}
	if got := string(stream.data); got != "" {
		t.Fatalf("remaining shared endpoint data = %q; want empty", got)
	}
}


func TestReadWriteFileInvalidWriteCountPreservesPushbackAndDeferredReadError(t *testing.T) {
	readErr := errors.New("shared deferred read error before invalid write")
	writeErr := errors.New("shared writer error accompanying invalid count")
	stream := &sharedWriteCountStream{
		writeCount: 2,
		writeErr:   writeErr,
		readErr:    readErr,
		data:       []byte("a"),
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, gotErr := file.Read(one[:]); n != 1 || gotErr != nil || one[0] != 'a' {
		t.Fatalf("data+error Read = %d, %q, %v; want 1, a, nil", n, one[0], gotErr)
	}
	if !errors.Is(file.pendingErr, readErr) {
		t.Fatalf("deferred read error = %v; want original read error", file.pendingErr)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte: %v", err)
	}

	if n, gotErr := file.Write([]byte("x")); n != 0 ||
		!errors.Is(gotErr, writeErr) || !strings.Contains(gotErr.Error(), "invalid count") {
		t.Fatalf("invalid shared Write = %d, %v; want invalid-count diagnostic and writer cause", n, gotErr)
	}
	if !file.hasPending || file.pendingByte != 'a' || !errors.Is(file.pendingErr, readErr) ||
		file.coalescePending || file.IsClosed() {
		t.Fatalf("state after invalid Write: pending=%v byte=%q pendingErr=%v coalesce=%v closed=%v; want pushback and deferred read error preserved",
			file.hasPending, file.pendingByte, file.pendingErr, file.coalescePending, file.IsClosed())
	}
	if len(stream.data) != 0 {
		t.Fatalf("shared endpoint data after invalid Write = %q; want no committed bytes", stream.data)
	}
	if available, gotErr := file.BytesAvailable(); available != 1 || gotErr != nil {
		t.Fatalf("BytesAvailable after invalid Write = %d, %v; want pushed-back byte only", available, gotErr)
	}
	if n, gotErr := file.Read(one[:]); n != 1 || gotErr != nil || one[0] != 'a' {
		t.Fatalf("Read pushback = %d, %q, %v; want 1, a, nil", n, one[0], gotErr)
	}
	if n, gotErr := file.Read(one[:]); n != 0 || !errors.Is(gotErr, readErr) {
		t.Fatalf("Read deferred error = %d, %v; want original read error", n, gotErr)
	}
	if n, gotErr := file.Read(one[:]); n != 0 || gotErr != io.EOF {
		t.Fatalf("Read after deferred error = %d, %v; want EOF", n, gotErr)
	}
}

func TestReadWriteFileInvalidWriteCountsPreserveDeferredEOFAndPushback(t *testing.T) {
	tests := []struct {
		name       string
		writeCount int
	}{
		{name: "negative writer count", writeCount: -1},
		{name: "oversized writer count", writeCount: 2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stream := &sharedWriteCountStream{
				writeCount:  tt.writeCount,
				data:        []byte("a"),
				eofWithData: true,
			}
			file, err := NewFile(stream, stream, nil, FileReadWrite)
			if err != nil {
				t.Fatal(err)
			}

			var one [1]byte
			if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
				t.Fatalf("initial data+EOF Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
			}
			if !file.eof || file.pendingErr != io.EOF {
				t.Fatalf("state after initial Read: eof=%v pendingErr=%v; want deferred EOF", file.eof, file.pendingErr)
			}
			if err := file.UnreadByte(); err != nil {
				t.Fatalf("UnreadByte: %v", err)
			}

			if n, err := file.Write([]byte("x")); n != 0 || err == nil || !strings.Contains(err.Error(), "invalid count") {
				t.Fatalf("invalid shared Write = %d, %v; want invalid-count error", n, err)
			}
			if !file.eof || file.pendingErr != io.EOF || !file.hasPending ||
				file.pendingByte != 'a' || file.canUnread {
				t.Fatalf("state after invalid Write: eof=%v pendingErr=%v pending=%v byte=%q canUnread=%v; want deferred EOF and pushed-back a",
					file.eof, file.pendingErr, file.hasPending, file.pendingByte, file.canUnread)
			}
			if available, err := file.BytesAvailable(); err != nil || available != 1 {
				t.Fatalf("BytesAvailable after invalid Write = %d, %v; want pushed-back byte only", available, err)
			}

			// A successful retry starts a fresh shared-input EOF epoch. It must
			// retain the wrapper pushback byte and coalesce it before the newly
			// appended byte rather than exposing the stale deferred EOF.
			stream.writeCount = 1
			if n, err := file.Write([]byte("x")); n != 1 || err != nil {
				t.Fatalf("valid Write retry = %d, %v; want 1, nil", n, err)
			}
			if file.eof || file.pendingErr != nil || file.pendingDataEOF ||
				file.observedDataEOF || file.dataEOFOrigin != "" || file.flushEOF ||
				!file.hasPending || file.pendingByte != 'a' || !file.coalescePending {
				t.Fatalf("state after valid retry: eof=%v pendingErr=%v pendingDataEOF=%v observedDataEOF=%v origin=%q flushEOF=%v pending=%v byte=%q coalesce=%v; want fresh epoch with pushback retained",
					file.eof, file.pendingErr, file.pendingDataEOF, file.observedDataEOF,
					file.dataEOFOrigin, file.flushEOF, file.hasPending, file.pendingByte, file.coalescePending)
			}
			if available, err := file.BytesAvailable(); err != nil || available != 2 {
				t.Fatalf("BytesAvailable after valid retry = %d, %v; want pushback plus appended byte", available, err)
			}

			var combined [2]byte
			if n, err := file.Read(combined[:]); n != 2 || err != nil || string(combined[:]) != "ax" {
				t.Fatalf("Read coalesced pushback and retry output = %d, %q, %v; want 2, ax, nil", n, combined[:n], err)
			}
			if !file.HasDeferredDataEOF() {
				t.Fatal("coalesced data+EOF did not defer EOF in the new epoch")
			}
			if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
				t.Fatalf("Read deferred EOF after retry output = %d, %v; want 0, EOF", n, err)
			}
			if !file.eof || file.pendingErr != nil || file.hasPending || file.coalescePending || file.IsClosed() {
				t.Fatalf("final state: eof=%v pendingErr=%v pending=%v coalesce=%v closed=%v; want stable EOF and open file",
					file.eof, file.pendingErr, file.hasPending, file.coalescePending, file.IsClosed())
			}
		})
	}
}


func TestReadWriteFileSharedFlushFailureAfterPublishPreservesPushbackForRetry(t *testing.T) {
	flushErr := errors.New("shared flush published output before failing")
	stream := &sharedFlushAppendAvailabilityStream{
		sharedFlushAppendStream: &sharedFlushAppendStream{
			readable:    []byte("a"),
			staged:      []byte("b"),
			flushErr:    flushErr,
			eofWithData: true,
		},
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("initial data+EOF Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	file.MarkDataEOFOrigin("readstring")
	if got := file.DataEOFOrigin(); got != "readstring" {
		t.Fatalf("origin before Flush = %q; want readstring", got)
	}
	if !file.eof || file.pendingErr != io.EOF {
		t.Fatalf("state after initial Read: eof=%v pendingErr=%v; want deferred EOF", file.eof, file.pendingErr)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte: %v", err)
	}

	if err := file.Flush(); !errors.Is(err, flushErr) {
		t.Fatalf("first Flush = %v; want published-output error %v", err, flushErr)
	}
	if stream.flushes != 1 || string(stream.readable) != "b" || len(stream.staged) != 0 {
		t.Fatalf("after failed Flush: flushes=%d readable=%q staged=%q; want published b exactly once", stream.flushes, stream.readable, stream.staged)
	}
	if file.eof || file.pendingErr != nil || !file.hasPending || file.pendingByte != 'a' ||
		!file.canUnread || file.IsClosed() {
		t.Fatalf("state after failed Flush: eof=%v pendingErr=%v pending=%v byte=%q canUnread=%v closed=%v; want pushback a still unread-eligible, cleared stale EOF, open file",
			file.eof, file.pendingErr, file.hasPending, file.pendingByte, file.canUnread, file.IsClosed())
	}
	if file.observedDataEOF || file.flushEOF || file.DataEOFOrigin() != "" || file.WasFlushedToEOF() {
		t.Fatalf("EOF ownership after failed publishing Flush: observed=%v flushed=%v origin=%q WasFlushedToEOF=%v; want cleared epoch",
			file.observedDataEOF, file.flushEOF, file.DataEOFOrigin(), file.WasFlushedToEOF())
	}
	if available, err := file.BytesAvailable(); err != nil || available != 2 {
		t.Fatalf("BytesAvailable after failed Flush = %d, %v; want pushed-back byte plus one published byte", available, err)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("Read preserved pushback = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 1 {
		t.Fatalf("BytesAvailable after consuming pushback = %d, %v; want one published byte", available, err)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'b' {
		t.Fatalf("Read published output = %d, %q, %v; want 1, b, nil", n, one[0], err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 0 {
		t.Fatalf("BytesAvailable after consuming published output = %d, %v; want 0 before EOF observation", available, err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read EOF after published output = %d, %v; want EOF", n, err)
	}
	if available, err := file.BytesAvailable(); err != nil || available != -1 {
		t.Fatalf("BytesAvailable after observing EOF = %d, %v; want -1", available, err)
	}

	stream.flushErr = nil
	if err := file.Flush(); err != nil {
		t.Fatalf("retry Flush: %v", err)
	}
	if stream.flushes != 2 || len(stream.readable) != 0 || len(stream.staged) != 0 {
		t.Fatalf("after retry Flush: flushes=%d readable=%q staged=%q; want no duplicate publication or unread data", stream.flushes, stream.readable, stream.staged)
	}
	if !file.eof || file.pendingErr != io.EOF || file.hasPending || file.canUnread || file.IsClosed() {
		t.Fatalf("state after retry Flush: eof=%v pendingErr=%v pending=%v canUnread=%v closed=%v; want stable EOF, cleared pushback, open file",
			file.eof, file.pendingErr, file.hasPending, file.canUnread, file.IsClosed())
	}
	if !file.WasFlushedToEOF() || file.DataEOFOrigin() != "flushfile" || !file.flushEOF {
		t.Fatalf("EOF ownership after successful retry Flush: WasFlushedToEOF=%v flushEOF=%v origin=%q; want flushfile ownership",
			file.WasFlushedToEOF(), file.flushEOF, file.DataEOFOrigin())
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after successful retry Flush = %d, %v; want stable EOF", n, err)
	}
}


func TestReadWriteFilePartialSharedWriteErrorPreservesPushbackAndReopensEOF(t *testing.T) {
	writeErr := errors.New("partial shared write with pushed-back input")
	stream := &sharedPartialWriteErrorStream{
		data:     []byte("a"),
		writeErr: writeErr,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("initial data+EOF Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if !file.eof || file.pendingErr != io.EOF {
		t.Fatalf("state after initial Read: eof=%v pendingErr=%v; want deferred EOF", file.eof, file.pendingErr)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte: %v", err)
	}

	if n, err := file.Write([]byte("bc")); n != 1 || !errors.Is(err, writeErr) {
		t.Fatalf("partial shared Write = %d, %v; want 1 and original writer error", n, err)
	}
	if file.eof || file.pendingErr != nil || !file.hasPending || file.pendingByte != 'a' || file.canUnread {
		t.Fatalf("state after partial Write: eof=%v pendingErr=%v pending=%v byte=%q canUnread=%v; want reopened stream and retained pushback",
			file.eof, file.pendingErr, file.hasPending, file.pendingByte, file.canUnread)
	}
	if available, err := file.BytesAvailable(); err != nil || available != 2 {
		t.Fatalf("BytesAvailable after partial Write = %d, %v; want pushback plus published byte", available, err)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("Read pushed-back byte = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'b' {
		t.Fatalf("Read partially written byte = %d, %q, %v; want 1, b, nil", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after pushback and partial output = %d, %v; want EOF", n, err)
	}
}


func TestEmptyCompositeSnapshotsAreNonNil(t *testing.T) {
	t.Run("readable empty array Values", func(t *testing.T) {
		array, err := NewArray(0)
		if err != nil {
			t.Fatal(err)
		}
		values, err := array.Values()
		if err != nil {
			t.Fatalf("Values(): %v", err)
		}
		if values == nil || len(values) != 0 {
			t.Fatalf("Values() = %#v, want non-nil empty slice", values)
		}
	})
	t.Run("executable empty array snapshot", func(t *testing.T) {
		array := ArrayFrom(nil)
		if err := array.SetAccess(ExecuteOnly); err != nil {
			t.Fatal(err)
		}
		values, err := array.ExecutableValues()
		if err != nil {
			t.Fatalf("ExecutableValues(): %v", err)
		}
		if values == nil || len(values) != 0 {
			t.Fatalf("ExecutableValues() = %#v, want non-nil empty slice", values)
		}
	})
	t.Run("readable empty string Bytes", func(t *testing.T) {
		str := NewString(nil)
		data, err := str.Bytes()
		if err != nil {
			t.Fatalf("Bytes(): %v", err)
		}
		if data == nil || len(data) != 0 {
			t.Fatalf("Bytes() = %#v, want non-nil empty slice", data)
		}
	})
	t.Run("executable empty string snapshot", func(t *testing.T) {
		str := NewString(nil)
		if err := str.SetAccess(ExecuteOnly); err != nil {
			t.Fatal(err)
		}
		data, err := str.ExecutableBytes()
		if err != nil {
			t.Fatalf("ExecutableBytes(): %v", err)
		}
		if data == nil || len(data) != 0 {
			t.Fatalf("ExecutableBytes() = %#v, want non-nil empty slice", data)
		}
	})
}


func TestCompositeEmptySnapshotNilnessAcrossConstructorsAndViews(t *testing.T) {
	t.Run("array constructors and empty views", func(t *testing.T) {
		constructors := map[string]func() *Array{
			"ArrayFrom nil": func() *Array { return ArrayFrom(nil) },
			"ArrayFrom empty": func() *Array { return ArrayFrom([]Object{}) },
			"NewArray zero": func() *Array {
				array, err := NewArray(0)
				if err != nil {
					t.Fatalf("NewArray(0): %v", err)
				}
				return array
			},
		}
		for name, newArray := range constructors {
			t.Run(name, func(t *testing.T) {
				root := newArray()
				for label, current := range map[string]*Array{
					"root": root,
				} {
					values, err := current.Values()
					if err != nil {
						t.Fatalf("%s Values(): %v", label, err)
					}
					if values == nil || len(values) != 0 {
						t.Fatalf("%s Values() = %#v, want non-nil empty snapshot", label, values)
					}
				}
				view, err := root.Slice(0, 0)
				if err != nil {
					t.Fatalf("Slice(0, 0): %v", err)
				}
				values, err := view.Values()
				if err != nil {
					t.Fatalf("empty view Values(): %v", err)
				}
				if values == nil || len(values) != 0 {
					t.Fatalf("empty view Values() = %#v, want non-nil empty snapshot", values)
				}
			})
		}
	})

	t.Run("string constructors and empty views", func(t *testing.T) {
		constructors := map[string]func() *String{
			"NewString nil": func() *String { return NewString(nil) },
			"NewString empty": func() *String { return NewString([]byte{}) },
			"StringFromText empty": func() *String { return StringFromText("") },
		}
		for name, newString := range constructors {
			t.Run(name, func(t *testing.T) {
				root := newString()
				data, err := root.Bytes()
				if err != nil {
					t.Fatalf("Bytes(): %v", err)
				}
				if data == nil || len(data) != 0 {
					t.Fatalf("Bytes() = %#v, want non-nil empty snapshot", data)
				}
				view, err := root.Slice(0, 0)
				if err != nil {
					t.Fatalf("Slice(0, 0): %v", err)
				}
				data, err = view.Bytes()
				if err != nil {
					t.Fatalf("empty view Bytes(): %v", err)
				}
				if data == nil || len(data) != 0 {
					t.Fatalf("empty view Bytes() = %#v, want non-nil empty snapshot", data)
				}
			})
		}
	})
}


func TestFileStateQueriesWaitForCloseToFinish(t *testing.T) {
	closer := &blockingFileCloser{started: make(chan struct{}), release: make(chan struct{})}
	file, err := NewFile(strings.NewReader("input"), &bytes.Buffer{}, closer, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	closeDone := make(chan error, 1)
	go func() { closeDone <- file.Close() }()
	select {
	case <-closer.started:
	case <-time.After(time.Second):
		t.Fatal("Close did not enter the blocking underlying closer")
	}

	type queryResult struct {
		name     string
		access   FileAccess
		canRead  bool
		canWrite bool
		closed   bool
	}
	queries := []struct {
		name string
		call func() queryResult
	}{
		{name: "Access", call: func() queryResult { return queryResult{name: "Access", access: file.Access()} }},
		{name: "CanRead", call: func() queryResult { return queryResult{name: "CanRead", canRead: file.CanRead()} }},
		{name: "CanWrite", call: func() queryResult { return queryResult{name: "CanWrite", canWrite: file.CanWrite()} }},
		{name: "IsClosed", call: func() queryResult { return queryResult{name: "IsClosed", closed: file.IsClosed()} }},
	}
	started := make(chan struct{}, len(queries))
	results := make(chan queryResult, len(queries))
	for _, query := range queries {
		query := query
		go func() {
			started <- struct{}{}
			results <- query.call()
		}()
	}
	for range queries {
		select {
		case <-started:
		case <-time.After(time.Second):
			close(closer.release)
			t.Fatal("timed out starting state queries")
		}
	}

	var early []queryResult
	earlyBeforeRelease := false
	select {
	case result := <-results:
		early = append(early, result)
		earlyBeforeRelease = true
	case <-time.After(20 * time.Millisecond):
	}
	close(closer.release)
	if err := <-closeDone; err != nil {
		t.Fatalf("Close: %v", err)
	}
	for i := len(early); i < len(queries); i++ {
		select {
		case result := <-results:
			early = append(early, result)
		case <-time.After(time.Second):
			t.Fatal("timed out waiting for state query")
		}
	}
	if len(early) != len(queries) {
		t.Fatalf("state query results = %d; want %d", len(early), len(queries))
	}
	if earlyBeforeRelease {
		t.Fatal("a state query completed while Close was blocked; want queries serialized behind Close")
	}
	for _, result := range early {
		if result.name == "Access" && result.access != FileReadWrite {
			t.Errorf("Access after Close = %v; want immutable ReadWrite", result.access)
		}
		if result.name == "CanRead" && result.canRead {
			t.Error("CanRead after Close = true; want false")
		}
		if result.name == "CanWrite" && result.canWrite {
			t.Error("CanWrite after Close = true; want false")
		}
		if result.name == "IsClosed" && !result.closed {
			t.Error("IsClosed after Close = false; want true")
		}
	}
	if closer.calls != 1 {
		t.Fatalf("underlying Close calls = %d; want exactly 1", closer.calls)
	}
}


// closeSerializingReader blocks an in-flight File.Read until the test releases it.
type closeSerializingReader struct {
	entered chan struct{}
	release chan struct{}
}

func (r *closeSerializingReader) Read(p []byte) (int, error) {
	close(r.entered)
	<-r.release
	return copy(p, []byte("x")), nil
}



func TestNilFileReceiverPublicMethodContract(t *testing.T) {
	var file *File
	if got := file.Access(); got != FileReadOnly {
		t.Errorf("nil Access = %v; want safe default %v", got, FileReadOnly)
	}
	if file.CanRead() {
		t.Error("nil CanRead = true; want false")
	}
	if file.CanWrite() {
		t.Error("nil CanWrite = true; want false")
	}
	if file.HasCloser() || file.HasDeferredDataEOF() || file.HasPendingByte() {
		t.Errorf("nil state queries: HasCloser=%v HasDeferredDataEOF=%v HasPendingByte=%v; want false",
			file.HasCloser(), file.HasDeferredDataEOF(), file.HasPendingByte())
	}
	if !file.IsClosed() {
		t.Error("nil IsClosed = false; want true")
	}
	if err := file.CloseError(); err != nil {
		t.Errorf("nil CloseError = %v; want nil", err)
	}
	file.MarkEOFOrigin("readline")
	file.MarkDataEOFOrigin("token")
	if got := file.DataEOFOrigin(); got != "" {
		t.Errorf("nil DataEOFOrigin = %q; want empty", got)
	}

	var buffer [1]byte
	if n, err := file.Read(buffer[:]); n != 0 || err == nil {
		t.Errorf("nil Read = %d, %v; want zero and error", n, err)
	}
	if n, err := file.Write([]byte("x")); n != 0 || err == nil {
		t.Errorf("nil Write = %d, %v; want zero and error", n, err)
	}
	if available, err := file.BytesAvailable(); available != -1 || err == nil {
		t.Errorf("nil BytesAvailable = %d, %v; want -1 and error", available, err)
	}
	if err := file.UnreadByte(); err == nil {
		t.Error("nil UnreadByte succeeded; want error")
	}
	if err := file.Flush(); err == nil {
		t.Error("nil Flush succeeded; want error")
	}
	if err := file.Close(); err == nil {
		t.Error("nil Close succeeded; want error")
	}
}


func TestReadWriteFileSharedWriteReopensEOFForCommittedBytesWithError(t *testing.T) {
	writeErr := errors.New("writer committed bytes before reporting failure")
	tests := []struct {
		name       string
		writeCount int
		writeErr   error
		input      string
		wantErr    error
		wantData   string
	}{
		{
			name:       "full count with error",
			writeCount: 1,
			writeErr:   writeErr,
			input:      "b",
			wantErr:    writeErr,
			wantData:   "b",
		},
		{
			name:       "short count without error",
			writeCount: 1,
			input:      "bc",
			wantErr:    io.ErrShortWrite,
			wantData:   "b",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stream := &sharedWriteCountStream{writeCount: tt.writeCount, writeErr: tt.writeErr}
			file, err := NewFile(stream, stream, nil, FileReadWrite)
			if err != nil {
				t.Fatal(err)
			}

			var one [1]byte
			if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
				t.Fatalf("initial Read = %d, %v; want EOF", n, err)
			}
			file.MarkEOFOrigin("readstring")
			if got := file.DataEOFOrigin(); got != "readstring" {
				t.Fatalf("origin before committed write = %q; want readstring", got)
			}
			if n, err := file.Write([]byte(tt.input)); n != tt.writeCount || !errors.Is(err, tt.wantErr) {
				t.Fatalf("Write = %d, %v; want %d, %v", n, err, tt.writeCount, tt.wantErr)
			}
			if file.eof || file.pendingErr != nil {
				t.Fatalf("state after committed write: eof=%v pendingErr=%v; want reopened input epoch", file.eof, file.pendingErr)
			}
			if file.observedDataEOF || file.flushEOF || file.DataEOFOrigin() != "" {
				t.Fatalf("EOF ownership after committed write: observed=%v flushed=%v origin=%q; want cleared epoch",
					file.observedDataEOF, file.flushEOF, file.DataEOFOrigin())
			}
			if available, err := file.BytesAvailable(); err != nil || available != int64(len(tt.wantData)) {
				t.Fatalf("BytesAvailable after committed write = %d, %v; want %d", available, err, len(tt.wantData))
			}
			if n, err := file.Read(one[:]); n != 1 || err != nil || string(one[:]) != tt.wantData {
				t.Fatalf("Read committed byte = %d, %q, %v; want 1, %q, nil", n, one[:], err, tt.wantData)
			}
			if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
				t.Fatalf("Read after committed bytes = %d, %v; want EOF", n, err)
			}
		})
	}
}


func TestReadWriteFileSharedFlushStartsNewEOFOwnershipAfterDeferredEOFWasDelivered(t *testing.T) {
	stream := &sharedFlushAppendStream{
		readable:    []byte("old"),
		staged:      []byte("new"),
		eofWithData: true,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var data [3]byte
	if n, err := file.Read(data[:]); n != 3 || err != nil || string(data[:]) != "old" {
		t.Fatalf("initial data+EOF Read = %d, %q, %v; want 3, old, nil", n, data[:], err)
	}
	file.MarkDataEOFOrigin("readstring")
	if got := file.DataEOFOrigin(); got != "readstring" {
		t.Fatalf("initial EOF origin = %q; want readstring", got)
	}
	if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
		t.Fatalf("deliver deferred EOF = %d, %v; want EOF", n, err)
	}
	if file.pendingErr != nil || !file.observedDataEOF {
		t.Fatalf("state after deferred EOF delivery: pendingErr=%v observedDataEOF=%v; want delivered EOF", file.pendingErr, file.observedDataEOF)
	}

	if err := file.Flush(); err != nil {
		t.Fatalf("Flush new shared output: %v", err)
	}
	if got := string(stream.readBytes); got != "oldnew" {
		t.Fatalf("shared endpoint consumed = %q; want oldnew", got)
	}
	if got := file.DataEOFOrigin(); got != "flushfile" {
		t.Fatalf("EOF origin after Flush = %q; want flushfile, not stale readstring", got)
	}
	if !file.WasFlushedToEOF() || !file.eof || file.pendingErr != io.EOF {
		t.Fatalf("state after Flush: flushed=%v eof=%v pendingErr=%v; want flushfile EOF", file.WasFlushedToEOF(), file.eof, file.pendingErr)
	}
}


func TestArrayViewForIdentitySharesAccessStateAcrossAliases(t *testing.T) {
	values := []Object{{Kind: IntegerKind, Value: int64(1)}}
	identity := &Identity{}

	first, err := ArrayViewForIdentity(values, identity)
	if err != nil {
		t.Fatalf("ArrayViewForIdentity first: %v", err)
	}
	second, err := ArrayViewForIdentity(values, identity)
	if err != nil {
		t.Fatalf("ArrayViewForIdentity second: %v", err)
	}
	if first.Access() != ReadWrite || second.Access() != ReadWrite || identity.Access() != ReadWrite {
		t.Fatalf("initial access = first:%v second:%v identity:%v; want ReadWrite", first.Access(), second.Access(), identity.Access())
	}

	if err := first.SetAccess(ReadOnly); err != nil {
		t.Fatalf("first.SetAccess(ReadOnly): %v", err)
	}
	if first.Access() != ReadOnly || second.Access() != ReadOnly || identity.Access() != ReadOnly {
		t.Fatalf("shared access after view restriction = first:%v second:%v identity:%v; want ReadOnly", first.Access(), second.Access(), identity.Access())
	}
	if err := second.Put(0, Object{Kind: IntegerKind, Value: int64(2)}); err == nil {
		t.Fatal("second identity alias accepted a write after first alias became ReadOnly")
	}
	if err := identity.SetAccess(NoAccess); err != nil {
		t.Fatalf("identity.SetAccess(NoAccess): %v", err)
	}
	if first.Access() != NoAccess || second.Access() != NoAccess {
		t.Fatalf("shared access after identity restriction = first:%v second:%v; want NoAccess", first.Access(), second.Access())
	}
	if err := second.SetAccess(ReadOnly); err == nil {
		t.Fatal("identity alias access restriction was reversible")
	}
}

func TestArrayViewForIdentityNilAndStandaloneViewsKeepIndependentAccess(t *testing.T) {
	values := []Object{{Kind: IntegerKind, Value: int64(1)}}
	first, err := ArrayViewForIdentity(values, nil)
	if err != nil {
		t.Fatalf("ArrayViewForIdentity nil identity: %v", err)
	}
	second, err := ArrayViewForIdentity(values, nil)
	if err != nil {
		t.Fatalf("second ArrayViewForIdentity nil identity: %v", err)
	}
	standalone, err := ArrayView(values, ReadWrite)
	if err != nil {
		t.Fatalf("ArrayView: %v", err)
	}

	if err := first.SetAccess(ExecuteOnly); err != nil {
		t.Fatalf("first.SetAccess(ExecuteOnly): %v", err)
	}
	if first.Access() != ExecuteOnly || second.Access() != ReadWrite || standalone.Access() != ReadWrite {
		t.Fatalf("independent view access = first:%v second:%v standalone:%v; want ExecuteOnly/ReadWrite/ReadWrite", first.Access(), second.Access(), standalone.Access())
	}
	if err := standalone.SetAccess(ReadOnly); err != nil {
		t.Fatalf("standalone.SetAccess(ReadOnly): %v", err)
	}
	if second.Access() != ReadWrite || standalone.Access() != ReadOnly {
		t.Fatalf("standalone restriction leaked: second:%v standalone:%v; want ReadWrite/ReadOnly", second.Access(), standalone.Access())
	}
}


func TestArrayViewForIdentityNestedSlicesShareAccessState(t *testing.T) {
	values := []Object{
		{Kind: IntegerKind, Value: int64(1)},
		{Kind: IntegerKind, Value: int64(2)},
		{Kind: IntegerKind, Value: int64(3)},
	}
	identity := &Identity{}
	root, err := ArrayViewForIdentity(values, identity)
	if err != nil {
		t.Fatalf("ArrayViewForIdentity: %v", err)
	}
	nested, err := root.Slice(0, 2)
	if err != nil {
		t.Fatalf("root.Slice: %v", err)
	}
	sibling, err := root.Slice(1, 3)
	if err != nil {
		t.Fatalf("second root.Slice: %v", err)
	}

	if err := nested.SetAccess(ReadOnly); err != nil {
		t.Fatalf("nested.SetAccess(ReadOnly): %v", err)
	}
	for name, access := range map[string]Access{
		"identity": identity.Access(),
		"root": root.Access(),
		"nested": nested.Access(),
		"sibling": sibling.Access(),
	} {
		if access != ReadOnly {
			t.Errorf("%s access = %v; want ReadOnly", name, access)
		}
	}
	if err := sibling.Put(0, Object{Kind: IntegerKind, Value: int64(9)}); err == nil {
		t.Fatal("sibling identity slice accepted a write after nested restriction")
	}
	if values[1].Value != int64(2) {
		t.Fatalf("rejected sibling write changed backing values: %#v", values)
	}
}


func TestDeepMixedArrayViewNestingKeepsAccessScopesIndependent(t *testing.T) {
	values := []Object{
		{Kind: IntegerKind, Value: int64(10)},
		{Kind: IntegerKind, Value: int64(20)},
		{Kind: IntegerKind, Value: int64(30)},
		{Kind: IntegerKind, Value: int64(40)},
		{Kind: IntegerKind, Value: int64(50)},
	}
	identity := &Identity{}
	identityRoot, err := ArrayViewForIdentity(values, identity)
	if err != nil {
		t.Fatalf("ArrayViewForIdentity: %v", err)
	}
	identityChild, err := identityRoot.Slice(1, 5)
	if err != nil {
		t.Fatalf("identityRoot.Slice: %v", err)
	}
	identityGrandchild, err := identityChild.Slice(1, 3)
	if err != nil {
		t.Fatalf("identityChild.Slice: %v", err)
	}

	// Build a separate access domain over the same storage, then nest it.
	standaloneRoot, err := ArrayView(values[1:5], ReadWrite)
	if err != nil {
		t.Fatalf("ArrayView standalone: %v", err)
	}
	standaloneChild, err := standaloneRoot.Slice(1, 4)
	if err != nil {
		t.Fatalf("standaloneRoot.Slice: %v", err)
	}
	standaloneGrandchild, err := standaloneChild.Slice(0, 2)
	if err != nil {
		t.Fatalf("standaloneChild.Slice: %v", err)
	}

	if err := standaloneChild.SetAccess(ReadOnly); err != nil {
		t.Fatalf("standaloneChild.SetAccess(ReadOnly): %v", err)
	}
	if standaloneRoot.Access() != ReadWrite || standaloneChild.Access() != ReadOnly ||
		standaloneGrandchild.Access() != ReadWrite {
		t.Fatalf("standalone access scopes = root:%v child:%v grandchild:%v; want ReadWrite/ReadOnly/ReadWrite",
			standaloneRoot.Access(), standaloneChild.Access(), standaloneGrandchild.Access())
	}
	if identity.Access() != ReadWrite || identityRoot.Access() != ReadWrite ||
		identityChild.Access() != ReadWrite || identityGrandchild.Access() != ReadWrite {
		t.Fatalf("standalone restriction leaked into Identity domain: identity:%v root:%v child:%v grandchild:%v",
			identity.Access(), identityRoot.Access(), identityChild.Access(), identityGrandchild.Access())
	}

	// The standalone child is read-only, but its independent grandchild and
	// the Identity domain still address the same backing slots.
	if err := standaloneGrandchild.Put(0, Object{Kind: IntegerKind, Value: int64(77)}); err != nil {
		t.Fatalf("standaloneGrandchild.Put: %v", err)
	}
	if got, err := identityRoot.Get(2); err != nil || got.Value != int64(77) {
		t.Fatalf("Identity alias did not observe standalone write: %#v, %v", got, err)
	}
	if err := identityGrandchild.SetAccess(NoAccess); err != nil {
		t.Fatalf("identityGrandchild.SetAccess(NoAccess): %v", err)
	}
	if identity.Access() != NoAccess || identityRoot.Access() != NoAccess ||
		identityChild.Access() != NoAccess || identityGrandchild.Access() != NoAccess {
		t.Fatalf("Identity restriction did not propagate through deep aliases: identity:%v root:%v child:%v grandchild:%v",
			identity.Access(), identityRoot.Access(), identityChild.Access(), identityGrandchild.Access())
	}
	if standaloneRoot.Access() != ReadWrite || standaloneChild.Access() != ReadOnly ||
		standaloneGrandchild.Access() != ReadWrite {
		t.Fatalf("Identity restriction leaked into standalone domain: root:%v child:%v grandchild:%v",
			standaloneRoot.Access(), standaloneChild.Access(), standaloneGrandchild.Access())
	}
	if err := identityRoot.Put(2, Object{Kind: IntegerKind, Value: int64(88)}); err == nil {
		t.Fatal("NoAccess Identity alias accepted Put")
	}
	if got := values[2].Value; got != int64(77) {
		t.Fatalf("rejected Identity write changed shared backing value: got %v, want 77", got)
	}
}

func TestIdentityAndStandaloneArrayViewsKeepMixedNestedAccessIsolation(t *testing.T) {
	values := []Object{
		{Kind: IntegerKind, Value: int64(1)},
		{Kind: IntegerKind, Value: int64(2)},
		{Kind: IntegerKind, Value: int64(3)},
		{Kind: IntegerKind, Value: int64(4)},
	}
	identity := &Identity{}
	identityRoot, err := ArrayViewForIdentity(values, identity)
	if err != nil {
		t.Fatalf("ArrayViewForIdentity: %v", err)
	}
	identityNested, err := identityRoot.Slice(1, 4)
	if err != nil {
		t.Fatalf("identityRoot.Slice: %v", err)
	}
	standaloneRoot, err := ArrayView(values, ReadWrite)
	if err != nil {
		t.Fatalf("ArrayView: %v", err)
	}
	standaloneNested, err := standaloneRoot.Slice(1, 4)
	if err != nil {
		t.Fatalf("standaloneRoot.Slice: %v", err)
	}

	// The views intentionally alias the same backing values, but only slices
	// derived from an Identity-backed view share its access state.
	if err := identityNested.SetAccess(ReadOnly); err != nil {
		t.Fatalf("identityNested.SetAccess(ReadOnly): %v", err)
	}
	for name, access := range map[string]Access{
		"identity": identity.Access(),
		"identity root": identityRoot.Access(),
		"identity nested": identityNested.Access(),
	} {
		if access != ReadOnly {
			t.Errorf("%s access = %v; want ReadOnly", name, access)
		}
	}
	if standaloneRoot.Access() != ReadWrite || standaloneNested.Access() != ReadWrite {
		t.Fatalf("identity restriction leaked into standalone views: root=%v nested=%v; want ReadWrite/ReadWrite", standaloneRoot.Access(), standaloneNested.Access())
	}
	if err := standaloneNested.Put(0, Object{Kind: IntegerKind, Value: int64(20)}); err != nil {
		t.Fatalf("standalone nested alias should retain its independent write access: %v", err)
	}
	if got := values[1].Value; got != int64(20) {
		t.Fatalf("standalone nested write backing value = %v; want 20", got)
	}
	if got, err := identityRoot.Get(1); err != nil || got.Value != int64(20) {
		t.Fatalf("identity view did not observe shared backing write: %#v, %v", got, err)
	}

	if err := standaloneNested.SetAccess(ExecuteOnly); err != nil {
		t.Fatalf("standaloneNested.SetAccess(ExecuteOnly): %v", err)
	}
	if standaloneRoot.Access() != ReadWrite || standaloneNested.Access() != ExecuteOnly {
		t.Fatalf("standalone restriction did not remain local: root=%v nested=%v", standaloneRoot.Access(), standaloneNested.Access())
	}
	if identity.Access() != ReadOnly || identityRoot.Access() != ReadOnly || identityNested.Access() != ReadOnly {
		t.Fatalf("standalone restriction leaked into Identity aliases: identity=%v root=%v nested=%v", identity.Access(), identityRoot.Access(), identityNested.Access())
	}
	if err := identityRoot.SetAccess(NoAccess); err != nil {
		t.Fatalf("identityRoot.SetAccess(NoAccess): %v", err)
	}
	if identity.Access() != NoAccess || identityNested.Access() != NoAccess {
		t.Fatalf("Identity restriction did not reach nested Identity alias: identity=%v nested=%v", identity.Access(), identityNested.Access())
	}
	if standaloneRoot.Access() != ReadWrite || standaloneNested.Access() != ExecuteOnly {
		t.Fatalf("Identity restriction leaked into standalone aliases: root=%v nested=%v", standaloneRoot.Access(), standaloneNested.Access())
	}
}


// TestArrayViewForIdentityInheritsExistingRestrictionsAndMonotonicTransitions
// verifies Identity state created before a view is materialized is not lost.
func TestArrayViewForIdentityInheritsExistingRestrictionsAndMonotonicTransitions(t *testing.T) {
	values := []Object{{Kind: IntegerKind, Value: int64(1)}}
	identity := &Identity{}
	if err := identity.SetAccess(ReadOnly); err != nil {
		t.Fatalf("identity.SetAccess(ReadOnly) before view: %v", err)
	}

	root, err := ArrayViewForIdentity(values, identity)
	if err != nil {
		t.Fatalf("ArrayViewForIdentity: %v", err)
	}
	nested, err := root.Slice(0, 1)
	if err != nil {
		t.Fatalf("root.Slice: %v", err)
	}
	if root.Access() != ReadOnly || nested.Access() != ReadOnly || identity.Access() != ReadOnly {
		t.Fatalf("initial inherited access = root:%v nested:%v identity:%v; want ReadOnly", root.Access(), nested.Access(), identity.Access())
	}
	if got, err := nested.Get(0); err != nil || got.Value != int64(1) {
		t.Fatalf("ReadOnly nested Get = %#v, %v; want integer 1", got, err)
	}
	if err := nested.Put(0, Object{Kind: IntegerKind, Value: int64(2)}); err == nil {
		t.Fatal("ReadOnly nested view accepted Put")
	}

	// ReadOnly -> ExecuteOnly removes read access but preserves execute access.
	if err := identity.SetAccess(ExecuteOnly); err != nil {
		t.Fatalf("identity.SetAccess(ExecuteOnly): %v", err)
	}
	if root.Access() != ExecuteOnly || nested.Access() != ExecuteOnly {
		t.Fatalf("ExecuteOnly transition = root:%v nested:%v; want ExecuteOnly", root.Access(), nested.Access())
	}
	if _, err := nested.Get(0); err == nil {
		t.Fatal("ExecuteOnly nested view accepted Get")
	}
	if _, err := nested.Values(); err == nil {
		t.Fatal("ExecuteOnly nested view accepted Values")
	}
	if _, err := nested.Slice(0, 1); err == nil {
		t.Fatal("ExecuteOnly nested view accepted Slice")
	}
	if snapshot, err := nested.ExecutableValues(); err != nil || len(snapshot) != 1 || snapshot[0].Value != int64(1) {
		t.Fatalf("ExecuteOnly nested ExecutableValues = %#v, %v; want one integer", snapshot, err)
	}
	if err := identity.SetAccess(ReadOnly); err == nil {
		t.Fatal("Identity widened ExecuteOnly back to ReadOnly")
	}
	if err := nested.SetAccess(ReadOnly); err == nil {
		t.Fatal("nested view widened ExecuteOnly back to ReadOnly")
	}

	// A view created after the restriction must inherit the same state too.
	lateAlias, err := ArrayViewForIdentity(values, identity)
	if err != nil {
		t.Fatalf("late ArrayViewForIdentity: %v", err)
	}
	if lateAlias.Access() != ExecuteOnly {
		t.Fatalf("late alias access = %v; want ExecuteOnly", lateAlias.Access())
	}
	if err := nested.SetAccess(NoAccess); err != nil {
		t.Fatalf("nested.SetAccess(NoAccess): %v", err)
	}
	if identity.Access() != NoAccess || root.Access() != NoAccess || nested.Access() != NoAccess || lateAlias.Access() != NoAccess {
		t.Fatalf("NoAccess did not propagate to all Identity aliases: identity:%v root:%v nested:%v late:%v", identity.Access(), root.Access(), nested.Access(), lateAlias.Access())
	}
	if _, err := lateAlias.ExecutableValues(); err == nil {
		t.Fatal("NoAccess late alias accepted ExecutableValues")
	}
	if err := identity.SetAccess(ExecuteOnly); err == nil {
		t.Fatal("Identity widened NoAccess to ExecuteOnly")
	}
}

func TestArrayViewForIdentitySharesRestrictionsAcrossAliasEntryPoints(t *testing.T) {
	values := []Object{{Kind: IntegerKind, Value: int64(17)}}
	identity := &Identity{}
	root, err := ArrayViewForIdentity(values, identity)
	if err != nil {
		t.Fatalf("ArrayViewForIdentity: %v", err)
	}
	nested, err := root.Slice(0, 1)
	if err != nil {
		t.Fatalf("root.Slice: %v", err)
	}
	sibling, err := ArrayViewForIdentity(values, identity)
	if err != nil {
		t.Fatalf("second ArrayViewForIdentity: %v", err)
	}

	// Restrict through the root view and observe the Identity and all aliases.
	if err := root.SetAccess(ReadOnly); err != nil {
		t.Fatalf("root.SetAccess(ReadOnly): %v", err)
	}
	for name, access := range map[string]Access{
		"identity": identity.Access(),
		"root":     root.Access(),
		"nested":   nested.Access(),
		"sibling":  sibling.Access(),
	} {
		if access != ReadOnly {
			t.Errorf("%s access = %v, want ReadOnly", name, access)
		}
	}

	// Restrict through a nested view; all existing aliases must observe the
	// same transition, and execute-only access must retain its distinct API.
	if err := nested.SetAccess(ExecuteOnly); err != nil {
		t.Fatalf("nested.SetAccess(ExecuteOnly): %v", err)
	}
	for name, access := range map[string]Access{
		"identity": identity.Access(),
		"root":     root.Access(),
		"nested":   nested.Access(),
		"sibling":  sibling.Access(),
	} {
		if access != ExecuteOnly {
			t.Errorf("%s access = %v, want ExecuteOnly", name, access)
		}
	}
	if _, err := sibling.Get(0); err == nil {
		t.Fatal("ExecuteOnly sibling accepted Get")
	}
	if snapshot, err := sibling.ExecutableValues(); err != nil || len(snapshot) != 1 || snapshot[0].Value != int64(17) {
		t.Fatalf("ExecuteOnly sibling ExecutableValues = %#v, %v", snapshot, err)
	}

	// A later alias must join the already-restricted shared state.
	late, err := ArrayViewForIdentity(values, identity)
	if err != nil {
		t.Fatalf("late ArrayViewForIdentity: %v", err)
	}
	if late.Access() != ExecuteOnly {
		t.Fatalf("late alias access = %v, want ExecuteOnly", late.Access())
	}

	// Restrict through a sibling alias to NoAccess and verify that no alias
	// can continue reading or executing.
	if err := sibling.SetAccess(NoAccess); err != nil {
		t.Fatalf("sibling.SetAccess(NoAccess): %v", err)
	}
	for name, access := range map[string]Access{
		"identity": identity.Access(),
		"root":     root.Access(),
		"nested":   nested.Access(),
		"sibling":  sibling.Access(),
		"late":     late.Access(),
	} {
		if access != NoAccess {
			t.Errorf("%s access = %v, want NoAccess", name, access)
		}
	}
	if _, err := late.ExecutableValues(); err == nil {
		t.Fatal("NoAccess late alias accepted ExecutableValues")
	}
	if err := identity.SetAccess(ReadOnly); err == nil {
		t.Fatal("Identity widened NoAccess back to ReadOnly")
	}
}

func TestProcedureChildReplacementPreservesDetachedIdentityAndAtomicPutRange(t *testing.T) {
	oldChild := Object{
		Kind:     ProcedureKind,
		Identity: &Identity{},
		Children: []Object{{Kind: IntegerKind, Value: int64(11)}},
	}
	newChild := Object{
		Kind:     ProcedureKind,
		Identity: &Identity{},
		Children: []Object{{Kind: IntegerKind, Value: int64(22)}},
	}
	oldView, err := ArrayViewForIdentity(oldChild.Children, oldChild.Identity)
	if err != nil {
		t.Fatalf("ArrayViewForIdentity(old child): %v", err)
	}
	if err := oldView.SetAccess(NoAccess); err != nil {
		t.Fatalf("oldView.SetAccess(NoAccess): %v", err)
	}

	parent := Object{
		Kind:     ProcedureKind,
		Identity: &Identity{},
		Children: []Object{oldChild, {Kind: IntegerKind, Value: int64(33)}},
	}
	parentView, err := ArrayViewForIdentity(parent.Children, parent.Identity)
	if err != nil {
		t.Fatalf("ArrayViewForIdentity(parent): %v", err)
	}

	// Replacing the parent slot must not mutate the detached old child's
	// Identity token, and the replacement must retain its own token.
	if err := parentView.Put(0, newChild); err != nil {
		t.Fatalf("parentView.Put replacement: %v", err)
	}
	replaced, err := parentView.Get(0)
	if err != nil {
		t.Fatalf("parentView.Get(0): %v", err)
	}
	if replaced.Identity != newChild.Identity {
		t.Fatal("replacement procedure did not retain its Identity token")
	}
	if oldChild.Identity.Access() != NoAccess || oldView.Access() != NoAccess {
		t.Fatalf("replacing child changed detached old identity: identity=%v view=%v", oldChild.Identity.Access(), oldView.Access())
	}
	if newChild.Identity.Access() != ReadWrite {
		t.Fatalf("replacement child access = %v, want independent ReadWrite", newChild.Identity.Access())
	}

	// An invalid range must be rejected before any element is copied.
	before, err := parentView.Values()
	if err != nil {
		t.Fatalf("parentView.Values before invalid PutRange: %v", err)
	}
	replacement := []Object{
		{Kind: IntegerKind, Value: int64(44)},
		{Kind: IntegerKind, Value: int64(55)},
	}
	if err := parentView.PutRange(1, replacement); err == nil {
		t.Fatal("out-of-range PutRange unexpectedly succeeded")
	}
	after, err := parentView.Values()
	if err != nil {
		t.Fatalf("parentView.Values after invalid PutRange: %v", err)
	}
	if len(after) != len(before) {
		t.Fatalf("failed PutRange changed length: got %d, want %d", len(after), len(before))
	}
	for i := range before {
		if after[i].Kind != before[i].Kind || after[i].Value != before[i].Value || after[i].Identity != before[i].Identity {
			t.Fatalf("failed PutRange changed element %d: before=%#v after=%#v", i, before[i], after[i])
		}
	}
}

func TestDeepArrayProcedureArrayNestingPreservesIsolationAndAtomicity(t *testing.T) {
	leaf := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(71)}})
	leafSibling, err := leaf.Slice(0, 1)
	if err != nil {
		t.Fatalf("leaf.Slice: %v", err)
	}
	innerProcedure := Object{
		Kind:     ProcedureKind,
		Identity: &Identity{},
		Children: []Object{{Kind: ArrayKind, Value: leaf}},
	}
	middle := ArrayFrom([]Object{innerProcedure})
	rootProcedure := Object{
		Kind:     ProcedureKind,
		Identity: &Identity{},
		Children: []Object{{Kind: ArrayKind, Value: middle}},
	}
	rootView, err := ArrayViewForIdentity(rootProcedure.Children, rootProcedure.Identity)
	if err != nil {
		t.Fatalf("ArrayViewForIdentity(root): %v", err)
	}
	rootNested, err := rootView.Slice(0, 1)
	if err != nil {
		t.Fatalf("rootView.Slice: %v", err)
	}
	innerView, err := ArrayViewForIdentity(innerProcedure.Children, innerProcedure.Identity)
	if err != nil {
		t.Fatalf("ArrayViewForIdentity(inner): %v", err)
	}
	innerNested, err := innerView.Slice(0, 1)
	if err != nil {
		t.Fatalf("innerView.Slice: %v", err)
	}

	if err := innerNested.SetAccess(NoAccess); err != nil {
		t.Fatalf("innerNested.SetAccess(NoAccess): %v", err)
	}
	for name, access := range map[string]Access{
		"inner identity": innerProcedure.Identity.Access(),
		"inner view":     innerView.Access(),
		"inner nested":   innerNested.Access(),
	} {
		if access != NoAccess {
			t.Errorf("%s access = %v, want NoAccess", name, access)
		}
	}
	for name, access := range map[string]Access{
		"root identity": rootProcedure.Identity.Access(),
		"root view":     rootView.Access(),
		"root nested":   rootNested.Access(),
		"middle array":  middle.Access(),
		"leaf array":    leaf.Access(),
		"leaf sibling":  leafSibling.Access(),
	} {
		if access != ReadWrite {
			t.Errorf("%s access = %v, want independent ReadWrite", name, access)
		}
	}
	if _, err := innerNested.Get(0); err == nil {
		t.Fatal("NoAccess nested procedure view unexpectedly allowed Get")
	}
	if err := innerNested.Put(0, Object{Kind: IntegerKind, Value: int64(99)}); err == nil {
		t.Fatal("NoAccess nested procedure view unexpectedly allowed Put")
	}
	if err := innerNested.SetAccess(ReadOnly); err == nil {
		t.Fatal("NoAccess nested procedure view unexpectedly widened to ReadOnly")
	}

	// An independent Array view over the same leaf storage can verify that
	// rejected writes did not modify the backing element.
	leafValue, err := leafSibling.Get(0)
	if err != nil {
		t.Fatalf("leafSibling.Get(0): %v", err)
	}
	if leafValue.Kind != IntegerKind || leafValue.Value != int64(71) {
		t.Fatalf("failed NoAccess operations changed leaf backing value: got %#v, want integer 71", leafValue)
	}
}

func TestMixedArrayProcedureNestingKeepsAccessStatesIndependent(t *testing.T) {
	array := ArrayFrom([]Object{{Kind: IntegerKind, Value: int64(31)}})
	arraySibling, err := array.Slice(0, 1)
	if err != nil {
		t.Fatalf("array.Slice: %v", err)
	}
	nestedProcedure := Object{
		Kind:     ProcedureKind,
		Identity: &Identity{},
		Children: []Object{{Kind: IntegerKind, Value: int64(47)}},
	}
	parent := Object{
		Kind:     ProcedureKind,
		Identity: &Identity{},
		Children: []Object{{Kind: ArrayKind, Value: array}, nestedProcedure},
	}
	parentView, err := ArrayViewForIdentity(parent.Children, parent.Identity)
	if err != nil {
		t.Fatalf("ArrayViewForIdentity(parent): %v", err)
	}
	nestedView, err := ArrayViewForIdentity(nestedProcedure.Children, nestedProcedure.Identity)
	if err != nil {
		t.Fatalf("ArrayViewForIdentity(nested procedure): %v", err)
	}

	// Restricting a nested procedure must not affect its containing procedure
	// or a distinct Array stored beside it.
	if err := nestedView.SetAccess(NoAccess); err != nil {
		t.Fatalf("nestedView.SetAccess(NoAccess): %v", err)
	}
	if parentView.Access() != ReadWrite || parent.Identity.Access() != ReadWrite {
		t.Fatalf("parent access changed after nested procedure restriction: view=%v identity=%v", parentView.Access(), parent.Identity.Access())
	}
	if array.Access() != ReadWrite || arraySibling.Access() != ReadWrite {
		t.Fatalf("sibling Array access changed after nested procedure restriction: root=%v sibling=%v", array.Access(), arraySibling.Access())
	}
	if _, err := nestedView.Get(0); err == nil {
		t.Fatal("NoAccess nested procedure view unexpectedly allowed reading")
	}

	// Restricting the Array does not mutate either Procedure identity.
	if err := array.SetAccess(ReadOnly); err != nil {
		t.Fatalf("array.SetAccess(ReadOnly): %v", err)
	}
	if nestedProcedure.Identity.Access() != NoAccess {
		t.Fatalf("nested procedure access = %v, want unchanged NoAccess", nestedProcedure.Identity.Access())
	}
	if parent.Identity.Access() != ReadWrite {
		t.Fatalf("parent procedure access = %v, want unchanged ReadWrite", parent.Identity.Access())
	}

	// A failed write through a restricted Array must preserve the backing value.
	if err := array.Put(0, Object{Kind: IntegerKind, Value: int64(99)}); err == nil {
		t.Fatal("ReadOnly Array unexpectedly allowed Put")
	}
	value, err := arraySibling.Get(0)
	if err != nil {
		t.Fatalf("arraySibling.Get(0): %v", err)
	}
	if value.Kind != IntegerKind || value.Value != int64(31) {
		t.Fatalf("failed restricted write changed backing value: got %#v, want integer 31", value)
	}
}

func TestNestedProcedureObjectsHaveIndependentIdentityAccessStates(t *testing.T) {
	emptyA := Object{Kind: ProcedureKind, Identity: &Identity{}}
	emptyB := Object{Kind: ProcedureKind, Identity: &Identity{}}
	if emptyA.Identity == nil || emptyB.Identity == nil {
		t.Fatal("empty procedures must have stable identities")
	}
	if emptyA.Identity == emptyB.Identity {
		t.Fatal("distinct empty procedures unexpectedly share an identity")
	}

	parent := Object{
		Kind: ProcedureKind,
		Identity: &Identity{},
		Children: []Object{
			emptyA,
			emptyB,
		},
	}
	parentView, err := ArrayViewForIdentity(parent.Children, parent.Identity)
	if err != nil {
		t.Fatalf("ArrayViewForIdentity(parent): %v", err)
	}
	firstView, err := ArrayViewForIdentity(emptyA.Children, emptyA.Identity)
	if err != nil {
		t.Fatalf("ArrayViewForIdentity(first empty procedure): %v", err)
	}
	secondView, err := ArrayViewForIdentity(emptyB.Children, emptyB.Identity)
	if err != nil {
		t.Fatalf("ArrayViewForIdentity(second empty procedure): %v", err)
	}

	if err := firstView.SetAccess(ReadOnly); err != nil {
		t.Fatalf("firstView.SetAccess(ReadOnly): %v", err)
	}
	if emptyA.Identity.Access() != ReadOnly {
		t.Fatalf("first empty procedure access = %v, want ReadOnly", emptyA.Identity.Access())
	}
	if parent.Identity.Access() != ReadWrite {
		t.Fatalf("parent procedure access = %v, want independent ReadWrite", parent.Identity.Access())
	}
	if emptyB.Identity.Access() != ReadWrite || secondView.Access() != ReadWrite {
		t.Fatalf("sibling empty procedure access = %v/%v, want independent ReadWrite", emptyB.Identity.Access(), secondView.Access())
	}
	if parentView.Access() != ReadWrite {
		t.Fatalf("parent view access = %v, want independent ReadWrite", parentView.Access())
	}

	// A shallow copy of the nested procedure retains its own identity token.
	copiedNested := emptyA
	if copiedNested.Identity != emptyA.Identity {
		t.Fatal("nested procedure copy did not preserve identity")
	}
	copiedView, err := ArrayViewForIdentity(copiedNested.Children, copiedNested.Identity)
	if err != nil {
		t.Fatalf("ArrayViewForIdentity(copied nested procedure): %v", err)
	}
	if copiedView.Access() != ReadOnly {
		t.Fatalf("copied nested procedure access = %v, want inherited ReadOnly", copiedView.Access())
	}
}

func TestProcedureObjectCopiesPreserveIdentityAccessState(t *testing.T) {
	original := Object{
		Kind:     ProcedureKind,
		Children: []Object{{Kind: IntegerKind, Value: int64(23)}},
		Identity: &Identity{},
	}
	copied := original
	if copied.Identity != original.Identity {
		t.Fatal("shallow Object copy did not preserve procedure Identity")
	}

	originalView, err := ArrayViewForIdentity(original.Children, original.Identity)
	if err != nil {
		t.Fatalf("ArrayViewForIdentity(original): %v", err)
	}
	if err := originalView.SetAccess(ReadOnly); err != nil {
		t.Fatalf("originalView.SetAccess(ReadOnly): %v", err)
	}
	if copied.Identity.Access() != ReadOnly {
		t.Fatalf("copied Identity access = %v, want ReadOnly", copied.Identity.Access())
	}

	copiedView, err := ArrayViewForIdentity(copied.Children, copied.Identity)
	if err != nil {
		t.Fatalf("ArrayViewForIdentity(copied): %v", err)
	}
	if copiedView.Access() != ReadOnly {
		t.Fatalf("copied view access = %v, want inherited ReadOnly", copiedView.Access())
	}
	value, err := copiedView.Get(0)
	if err != nil {
		t.Fatalf("ReadOnly copied view must allow Get(0): %v", err)
	}
	if value.Kind != IntegerKind || value.Value != int64(23) {
		t.Fatalf("copied view Get(0) = %#v; want integer 23", value)
	}
	if err := copiedView.SetAccess(ExecuteOnly); err != nil {
		t.Fatalf("copiedView.SetAccess(ExecuteOnly): %v", err)
	}
	if original.Identity.Access() != ExecuteOnly {
		t.Fatalf("original Identity access = %v, want shared ExecuteOnly", original.Identity.Access())
	}

	// Replacing the copied Object's Identity must not mutate the original token.
	copied.Identity = &Identity{}
	if original.Identity.Access() != ExecuteOnly {
		t.Fatalf("replacing copied Identity changed original access to %v", original.Identity.Access())
	}
}


func TestEmptyNestedIdentityArrayViewsRetainSharedAccessScope(t *testing.T) {
	values := []Object{
		{Kind: IntegerKind, Value: int64(10)},
		{Kind: IntegerKind, Value: int64(20)},
	}
	identity := &Identity{}
	root, err := ArrayViewForIdentity(values, identity)
	if err != nil {
		t.Fatalf("ArrayViewForIdentity: %v", err)
	}
	empty, err := root.Slice(1, 1)
	if err != nil {
		t.Fatalf("root.Slice empty range: %v", err)
	}
	deepEmpty, err := empty.Slice(0, 0)
	if err != nil {
		t.Fatalf("empty.Slice empty range: %v", err)
	}

	// A standalone view over the same storage is a separate access domain,
	// even when both of its descendants are empty.
	standalone, err := ArrayView(values, ReadWrite)
	if err != nil {
		t.Fatalf("ArrayView standalone: %v", err)
	}
	standaloneEmpty, err := standalone.Slice(1, 1)
	if err != nil {
		t.Fatalf("standalone.Slice empty range: %v", err)
	}
	standaloneDeepEmpty, err := standaloneEmpty.Slice(0, 0)
	if err != nil {
		t.Fatalf("standaloneEmpty.Slice empty range: %v", err)
	}

	if err := deepEmpty.SetAccess(NoAccess); err != nil {
		t.Fatalf("deepEmpty.SetAccess(NoAccess): %v", err)
	}
	for name, access := range map[string]Access{
		"identity": identity.Access(),
		"root": root.Access(),
		"empty": empty.Access(),
		"deep empty": deepEmpty.Access(),
	} {
		if access != NoAccess {
			t.Errorf("%s access = %v, want NoAccess", name, access)
		}
	}
	for name, access := range map[string]Access{
		"standalone": standalone.Access(),
		"standalone empty": standaloneEmpty.Access(),
		"standalone deep empty": standaloneDeepEmpty.Access(),
	} {
		if access != ReadWrite {
			t.Errorf("%s access = %v, want independent ReadWrite", name, access)
		}
	}

	if err := standaloneDeepEmpty.SetAccess(ReadOnly); err != nil {
		t.Fatalf("standaloneDeepEmpty.SetAccess(ReadOnly): %v", err)
	}
	if standalone.Access() != ReadWrite || standaloneEmpty.Access() != ReadWrite ||
		standaloneDeepEmpty.Access() != ReadOnly {
		t.Fatalf("standalone empty access scopes = %v/%v/%v; want ReadWrite/ReadWrite/ReadOnly",
			standalone.Access(), standaloneEmpty.Access(), standaloneDeepEmpty.Access())
	}
	if identity.Access() != NoAccess || root.Access() != NoAccess ||
		empty.Access() != NoAccess || deepEmpty.Access() != NoAccess {
		t.Fatal("standalone empty-view restriction changed the Identity access scope")
	}
}


// TestIdentityArrayViewsCreatedAfterRestrictionInheritAccess verifies that
// aliases created after each permission transition join the existing
// procedure-identity access scope, including for empty backing storage.
func TestIdentityArrayViewsCreatedAfterRestrictionInheritAccess(t *testing.T) {
	for _, values := range [][]Object{nil, {}} {
		identity := &Identity{}
		root, err := ArrayViewForIdentity(values, identity)
		if err != nil {
			t.Fatalf("ArrayViewForIdentity(%#v): %v", values, err)
		}

		if err := identity.SetAccess(ReadOnly); err != nil {
			t.Fatalf("identity.SetAccess(ReadOnly): %v", err)
		}
		readOnlyAlias, err := ArrayViewForIdentity(values, identity)
		if err != nil {
			t.Fatalf("ArrayViewForIdentity after ReadOnly: %v", err)
		}
		readOnlyChild, err := root.Slice(0, 0)
		if err != nil {
			t.Fatalf("root.Slice after ReadOnly: %v", err)
		}
		for name, view := range map[string]*Array{
			"root": root, "late alias": readOnlyAlias, "late child": readOnlyChild,
		} {
			if view.Access() != ReadOnly {
				t.Errorf("%s access = %v, want ReadOnly", name, view.Access())
			}
		}
		if snapshot, err := readOnlyAlias.Values(); err != nil || snapshot == nil || len(snapshot) != 0 {
			t.Errorf("ReadOnly empty Values() = %#v, %v; want non-nil empty snapshot", snapshot, err)
		}

		if err := readOnlyChild.SetAccess(ExecuteOnly); err != nil {
			t.Fatalf("readOnlyChild.SetAccess(ExecuteOnly): %v", err)
		}
		executeOnlyAlias, err := ArrayViewForIdentity(values, identity)
		if err != nil {
			t.Fatalf("ArrayViewForIdentity after ExecuteOnly: %v", err)
		}
		for name, view := range map[string]*Array{
			"root": root, "ReadOnly alias": readOnlyAlias,
			"ReadOnly child": readOnlyChild, "late ExecuteOnly alias": executeOnlyAlias,
		} {
			if view.Access() != ExecuteOnly {
				t.Errorf("%s access = %v, want ExecuteOnly", name, view.Access())
			}
		}
		if snapshot, err := executeOnlyAlias.ExecutableValues(); err != nil || snapshot == nil || len(snapshot) != 0 {
			t.Errorf("ExecuteOnly empty ExecutableValues() = %#v, %v; want non-nil empty snapshot", snapshot, err)
		}
		if _, err := executeOnlyAlias.Values(); err == nil {
			t.Error("ExecuteOnly empty Values() unexpectedly succeeded")
		}

		if err := executeOnlyAlias.SetAccess(NoAccess); err != nil {
			t.Fatalf("executeOnlyAlias.SetAccess(NoAccess): %v", err)
		}
		noAccessAlias, err := ArrayViewForIdentity(values, identity)
		if err != nil {
			t.Fatalf("ArrayViewForIdentity after NoAccess: %v", err)
		}
		for name, view := range map[string]*Array{
			"root": root, "ReadOnly alias": readOnlyAlias,
			"ReadOnly child": readOnlyChild, "ExecuteOnly alias": executeOnlyAlias,
			"late NoAccess alias": noAccessAlias,
		} {
			if view.Access() != NoAccess {
				t.Errorf("%s access = %v, want NoAccess", name, view.Access())
			}
			if err := view.SetAccess(ReadWrite); err == nil {
				t.Errorf("%s unexpectedly widened NoAccess to ReadWrite", name)
			}
		}
	}
}


// TestIdentityAccessScopeIsIndependentFromArrayBackingStorage verifies that
// procedure identity controls permissions, while the supplied slices alone
// control element aliasing.
func TestIdentityAccessScopeIsIndependentFromArrayBackingStorage(t *testing.T) {
	firstStorage := []Object{{Kind: IntegerKind, Value: int64(11)}}
	secondStorage := []Object{{Kind: IntegerKind, Value: int64(22)}}
	identity := &Identity{}

	first, err := ArrayViewForIdentity(firstStorage, identity)
	if err != nil {
		t.Fatalf("ArrayViewForIdentity(first storage): %v", err)
	}
	second, err := ArrayViewForIdentity(secondStorage, identity)
	if err != nil {
		t.Fatalf("ArrayViewForIdentity(second storage): %v", err)
	}
	if first.state != second.state {
		t.Fatal("views for the same identity do not share access state")
	}

	if err := first.SetAccess(ReadOnly); err != nil {
		t.Fatalf("first.SetAccess(ReadOnly): %v", err)
	}
	if second.Access() != ReadOnly || identity.Access() != ReadOnly {
		t.Fatalf("same-identity access = %v/%v, want ReadOnly", second.Access(), identity.Access())
	}
	if err := second.Put(0, Object{Kind: IntegerKind, Value: int64(99)}); err == nil {
		t.Fatal("second view with same identity unexpectedly allowed Put")
	}
	if firstStorage[0].Value != int64(11) || secondStorage[0].Value != int64(22) {
		t.Fatalf("rejected write changed storage: first=%#v second=%#v", firstStorage[0], secondStorage[0])
	}

	// A distinct identity over the first slice shares element storage but owns
	// an independent permission scope.
	independentIdentity := &Identity{}
	independent, err := ArrayViewForIdentity(firstStorage, independentIdentity)
	if err != nil {
		t.Fatalf("ArrayViewForIdentity(independent identity): %v", err)
	}
	if independent.Access() != ReadWrite {
		t.Fatalf("independent identity access = %v, want ReadWrite", independent.Access())
	}
	if err := independent.Put(0, Object{Kind: IntegerKind, Value: int64(33)}); err != nil {
		t.Fatalf("independent.Put: %v", err)
	}
	if firstStorage[0].Value != int64(33) {
		t.Fatalf("shared backing storage value = %#v, want 33", firstStorage[0].Value)
	}
	if first.Access() != ReadOnly || second.Access() != ReadOnly {
		t.Fatalf("independent write changed original identity permissions: %v/%v", first.Access(), second.Access())
	}

	if err := second.SetAccess(NoAccess); err != nil {
		t.Fatalf("second.SetAccess(NoAccess): %v", err)
	}
	if first.Access() != NoAccess || identity.Access() != NoAccess {
		t.Fatalf("same identity did not observe NoAccess: %v/%v", first.Access(), identity.Access())
	}
	if independent.Access() != ReadWrite || independentIdentity.Access() != ReadWrite {
		t.Fatalf("NoAccess leaked to independent identity: %v/%v", independent.Access(), independentIdentity.Access())
	}
	if _, err := independent.Get(0); err != nil {
		t.Fatalf("independent identity should remain readable: %v", err)
	}
}


// TestNilIdentityArrayViewsUseIndependentAccessScopes verifies that the
// legacy nil-identity path creates ordinary views: backing storage is shared,
// but each returned view and its descendants own independent access state.
func TestNilIdentityArrayViewsUseIndependentAccessScopes(t *testing.T) {
	storage := []Object{
		{Kind: IntegerKind, Value: int64(41)},
		{Kind: IntegerKind, Value: int64(42)},
	}
	first, err := ArrayViewForIdentity(storage, nil)
	if err != nil {
		t.Fatalf("ArrayViewForIdentity(first, nil): %v", err)
	}
	second, err := ArrayViewForIdentity(storage, nil)
	if err != nil {
		t.Fatalf("ArrayViewForIdentity(second, nil): %v", err)
	}
	if first.sharedAccess || second.sharedAccess {
		t.Fatal("nil-identity views unexpectedly claim a shared identity access scope")
	}
	if first.state == second.state {
		t.Fatal("nil-identity views unexpectedly share access state")
	}

	firstChild, err := first.Slice(0, 2)
	if err != nil {
		t.Fatalf("first.Slice: %v", err)
	}
	if firstChild.state == first.state {
		t.Fatal("ordinary child view unexpectedly shares its parent's access state")
	}
	if err := firstChild.SetAccess(ReadOnly); err != nil {
		t.Fatalf("firstChild.SetAccess(ReadOnly): %v", err)
	}
	if first.Access() != ReadWrite || second.Access() != ReadWrite {
		t.Fatalf("child restriction leaked to parent/sibling: %v/%v", first.Access(), second.Access())
	}
	if firstChild.Access() != ReadOnly {
		t.Fatalf("child access = %v, want ReadOnly", firstChild.Access())
	}

	if err := second.Put(0, Object{Kind: IntegerKind, Value: int64(43)}); err != nil {
		t.Fatalf("second.Put: %v", err)
	}
	if storage[0].Value != int64(43) {
		t.Fatalf("shared storage value = %#v, want 43", storage[0].Value)
	}
	if value, err := first.Get(0); err != nil || value.Value != int64(43) {
		t.Fatalf("first.Get after sibling write = %#v, %v; want 43", value, err)
	}
	if err := firstChild.Put(0, Object{Kind: IntegerKind, Value: int64(99)}); err == nil {
		t.Fatal("ReadOnly child unexpectedly allowed Put")
	}
	if storage[0].Value != int64(43) {
		t.Fatalf("rejected child write changed shared storage: %#v", storage[0].Value)
	}
}


// TestIdentityArrayAccessTransitionsInterleavedWithBackingStorageChanges
// verifies that permission transitions remain shared while the reference-backed
// storage continues to reflect writes made through independent slice aliases.
func TestIdentityArrayAccessTransitionsInterleavedWithBackingStorageChanges(t *testing.T) {
	storage := []Object{
		{Kind: IntegerKind, Value: int64(10)},
		{Kind: IntegerKind, Value: int64(20)},
		{Kind: IntegerKind, Value: int64(30)},
	}
	identity := &Identity{}
	root, err := ArrayViewForIdentity(storage, identity)
	if err != nil {
		t.Fatalf("ArrayViewForIdentity(root): %v", err)
	}
	child, err := root.Slice(1, 3)
	if err != nil {
		t.Fatalf("root.Slice(child): %v", err)
	}
	alias, err := ArrayViewForIdentity(storage, identity)
	if err != nil {
		t.Fatalf("ArrayViewForIdentity(alias): %v", err)
	}

	// A ReadOnly transition through one view affects every identity alias,
	// without freezing the caller-owned backing slice.
	if err := child.SetAccess(ReadOnly); err != nil {
		t.Fatalf("child.SetAccess(ReadOnly): %v", err)
	}
	storage[1] = Object{Kind: IntegerKind, Value: int64(21)}
	if got, err := root.Get(1); err != nil || got.Value != int64(21) {
		t.Fatalf("root.Get after external backing update = %#v, %v; want 21", got, err)
	}
	if got, err := alias.Get(1); err != nil || got.Value != int64(21) {
		t.Fatalf("alias.Get after external backing update = %#v, %v; want 21", got, err)
	}
	if err := alias.Put(1, Object{Kind: IntegerKind, Value: int64(99)}); err == nil {
		t.Fatal("ReadOnly identity alias unexpectedly allowed Put")
	}
	if storage[1].Value != int64(21) {
		t.Fatalf("rejected ReadOnly write changed backing storage: %#v", storage[1])
	}

	// Slicing remains available in ReadOnly mode and every derived view stays
	// attached to the identity-wide access state.
	readOnlyChild, err := alias.Slice(0, 2)
	if err != nil {
		t.Fatalf("alias.Slice in ReadOnly mode: %v", err)
	}
	if err := readOnlyChild.SetAccess(ExecuteOnly); err != nil {
		t.Fatalf("readOnlyChild.SetAccess(ExecuteOnly): %v", err)
	}
	if identity.Access() != ExecuteOnly || root.Access() != ExecuteOnly ||
		child.Access() != ExecuteOnly || alias.Access() != ExecuteOnly ||
		readOnlyChild.Access() != ExecuteOnly {
		t.Fatalf("ExecuteOnly transition diverged: identity=%v root=%v child=%v alias=%v derived=%v",
			identity.Access(), root.Access(), child.Access(), alias.Access(), readOnlyChild.Access())
	}
	storage[2] = Object{Kind: IntegerKind, Value: int64(31)}
	snapshot, err := alias.ExecutableValues()
	if err != nil {
		t.Fatalf("alias.ExecutableValues after backing update: %v", err)
	}
	if len(snapshot) != 3 || snapshot[2].Value != int64(31) {
		t.Fatalf("ExecuteOnly snapshot = %#v; want latest backing value 31", snapshot)
	}
	if _, err := alias.Get(2); err == nil {
		t.Fatal("ExecuteOnly alias unexpectedly allowed Get")
	}

	// An alias created directly after ExecuteOnly joins the same state; its
	// transition to NoAccess must invalidate every older and newer view.
	lateAlias, err := ArrayViewForIdentity(storage, identity)
	if err != nil {
		t.Fatalf("late ArrayViewForIdentity: %v", err)
	}
	if lateAlias.Access() != ExecuteOnly {
		t.Fatalf("late alias access = %v, want ExecuteOnly", lateAlias.Access())
	}
	if err := lateAlias.SetAccess(NoAccess); err != nil {
		t.Fatalf("lateAlias.SetAccess(NoAccess): %v", err)
	}
	for name, view := range map[string]*Array{
		"root": root, "child": child, "alias": alias,
		"derived": readOnlyChild, "late alias": lateAlias,
	} {
		if view.Access() != NoAccess {
			t.Errorf("%s access = %v, want NoAccess", name, view.Access())
		}
		if _, err := view.ExecutableValues(); err == nil {
			t.Errorf("%s unexpectedly exposed executable values after NoAccess", name)
		}
	}
	if identity.Access() != NoAccess {
		t.Fatalf("identity access = %v, want NoAccess", identity.Access())
	}
}


// TestNestedIdentityArraySliceCapacityCannotReachAdjacentStorage verifies
// that bounded capacity survives multiple slices of an Identity-backed view.
// Appending to a nested view must allocate rather than overwrite the next
// element in the shared backing array.
func TestNestedIdentityArraySliceCapacityCannotReachAdjacentStorage(t *testing.T) {
	storage := []Object{
		{Kind: IntegerKind, Value: int64(10)},
		{Kind: IntegerKind, Value: int64(20)},
		{Kind: IntegerKind, Value: int64(30)},
		{Kind: IntegerKind, Value: int64(40)},
		{Kind: IntegerKind, Value: int64(50)},
	}
	identity := &Identity{}
	root, err := ArrayViewForIdentity(storage, identity)
	if err != nil {
		t.Fatalf("ArrayViewForIdentity: %v", err)
	}
	outer, err := root.Slice(1, 4)
	if err != nil {
		t.Fatalf("root.Slice(1, 4): %v", err)
	}
	inner, err := outer.Slice(1, 2)
	if err != nil {
		t.Fatalf("outer.Slice(1, 2): %v", err)
	}
	if inner.Len() != 1 || cap(inner.values) != 1 {
		t.Fatalf("nested view len/cap = %d/%d, want 1/1", inner.Len(), cap(inner.values))
	}
	if inner.values[0].Value != int64(30) {
		t.Fatalf("nested view value = %#v, want 30", inner.values[0])
	}

	appended := append(inner.values, Object{Kind: IntegerKind, Value: int64(99)})
	if len(appended) != 2 || appended[1].Value != int64(99) {
		t.Fatalf("append result = %#v, want appended value 99", appended)
	}
	if storage[3].Value != int64(40) {
		t.Fatalf("append to nested view overwrote adjacent backing storage: got %#v, want 40", storage[3])
	}
	if got, err := root.Get(3); err != nil || got.Value != int64(40) {
		t.Fatalf("root.Get(3) after append = %#v, %v; want 40", got, err)
	}
	if got, err := outer.Get(2); err != nil || got.Value != int64(40) {
		t.Fatalf("outer.Get(2) after append = %#v, %v; want 40", got, err)
	}
	if inner.Len() != 1 || cap(inner.values) != 1 {
		t.Fatalf("stored nested view changed after append: len/cap=%d/%d", inner.Len(), cap(inner.values))
	}
	if identity.Access() != ReadWrite || root.Access() != ReadWrite ||
		outer.Access() != ReadWrite || inner.Access() != ReadWrite {
		t.Fatalf("capacity check changed Identity access: %v/%v/%v/%v",
			identity.Access(), root.Access(), outer.Access(), inner.Access())
	}

	// Empty nested views at an interior boundary must not retain capacity into
	// adjacent storage either, including when derived from the identity slice.
	empty, err := outer.Slice(1, 1)
	if err != nil {
		t.Fatalf("outer.Slice(1, 1): %v", err)
	}
	deepEmpty, err := empty.Slice(0, 0)
	if err != nil {
		t.Fatalf("empty.Slice(0, 0): %v", err)
	}
	if empty.Len() != 0 || cap(empty.values) != 0 ||
		deepEmpty.Len() != 0 || cap(deepEmpty.values) != 0 {
		t.Fatalf("empty nested len/cap = %d/%d and %d/%d; want zero",
			empty.Len(), cap(empty.values), deepEmpty.Len(), cap(deepEmpty.values))
	}
	appendedEmpty := append(deepEmpty.values, Object{Kind: IntegerKind, Value: int64(77)})
	if len(appendedEmpty) != 1 || appendedEmpty[0].Value != int64(77) {
		t.Fatalf("append to deep empty view = %#v", appendedEmpty)
	}
	if storage[3].Value != int64(40) {
		t.Fatalf("append to deep empty view changed adjacent storage: %#v", storage[3])
	}
}


// TestNestedIdentityArrayPutRangeOverlappingViews verifies PutRange's
// overlap-safe copy semantics when source and destination are independently
// derived from a non-zero-offset Identity-backed parent view.
func TestNestedIdentityArrayPutRangeOverlappingViews(t *testing.T) {
	tests := []struct {
		name       string
		sourceFrom int
		sourceTo   int
		destFrom   int
		destTo     int
		want       []int64
	}{
		{
			name: "nested source before destination",
			sourceFrom: 0, sourceTo: 3, destFrom: 1, destTo: 4,
			want: []int64{10, 20, 20, 30, 40, 60},
		},
		{
			name: "nested source after destination",
			sourceFrom: 1, sourceTo: 4, destFrom: 0, destTo: 3,
			want: []int64{10, 30, 40, 50, 50, 60},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			storage := []Object{
				{Kind: IntegerKind, Value: int64(10)},
				{Kind: IntegerKind, Value: int64(20)},
				{Kind: IntegerKind, Value: int64(30)},
				{Kind: IntegerKind, Value: int64(40)},
				{Kind: IntegerKind, Value: int64(50)},
				{Kind: IntegerKind, Value: int64(60)},
			}
			identity := &Identity{}
			root, err := ArrayViewForIdentity(storage, identity)
			if err != nil {
				t.Fatalf("ArrayViewForIdentity: %v", err)
			}
			parent, err := root.Slice(1, 5)
			if err != nil {
				t.Fatalf("root.Slice(1, 5): %v", err)
			}
			source, err := parent.Slice(tt.sourceFrom, tt.sourceTo)
			if err != nil {
				t.Fatalf("parent.Slice(source): %v", err)
			}
			destination, err := parent.Slice(tt.destFrom, tt.destTo)
			if err != nil {
				t.Fatalf("parent.Slice(destination): %v", err)
			}
			if source.Len() != destination.Len() {
				t.Fatalf("source/destination lengths = %d/%d", source.Len(), destination.Len())
			}
			if err := destination.PutRange(0, source.values); err != nil {
				t.Fatalf("destination.PutRange: %v", err)
			}
			for i, want := range tt.want {
				if got := storage[i]; got.Kind != IntegerKind || got.Value != want {
					t.Errorf("storage[%d] = %#v; want integer %d", i, got, want)
				}
				got, err := root.Get(i)
				if err != nil || got.Value != want {
					t.Errorf("root.Get(%d) = %#v, %v; want %d", i, got, err, want)
				}
			}
			for name, view := range map[string]*Array{
				"root": root, "parent": parent, "source": source, "destination": destination,
			} {
				if view.Access() != ReadWrite || view.state != root.state || !view.sharedAccess {
					t.Errorf("%s access scope = access:%v shared:%v sameState:%v; want shared ReadWrite",
						name, view.Access(), view.sharedAccess, view.state == root.state)
				}
			}
		})
	}

	t.Run("invalid nested overlapping range is atomic", func(t *testing.T) {
		storage := []Object{
			{Kind: IntegerKind, Value: int64(1)},
			{Kind: IntegerKind, Value: int64(2)},
			{Kind: IntegerKind, Value: int64(3)},
			{Kind: IntegerKind, Value: int64(4)},
		}
		identity := &Identity{}
		root, err := ArrayViewForIdentity(storage, identity)
		if err != nil {
			t.Fatal(err)
		}
		parent, err := root.Slice(1, 4)
		if err != nil {
			t.Fatal(err)
		}
		source, err := parent.Slice(0, 2)
		if err != nil {
			t.Fatal(err)
		}
		destination, err := parent.Slice(1, 3)
		if err != nil {
			t.Fatal(err)
		}
		before := append([]Object(nil), storage...)
		if err := destination.PutRange(1, source.values); err == nil {
			t.Fatal("out-of-range nested PutRange unexpectedly succeeded")
		}
		for i := range storage {
			if storage[i].Kind != before[i].Kind || storage[i].Value != before[i].Value {
				t.Errorf("failed PutRange changed storage[%d]: got %#v want %#v", i, storage[i], before[i])
			}
		}
	})
}


// TestNestedIdentityArrayPutRangeSelfAliasEmptyRangesAndAccess verifies
// self-aliasing copies, empty boundary operations, and permission checks on
// nested Identity-backed views.
func TestNestedIdentityArrayPutRangeSelfAliasEmptyRangesAndAccess(t *testing.T) {
	t.Run("exact self alias is stable", func(t *testing.T) {
		storage := []Object{
			{Kind: IntegerKind, Value: int64(11)},
			{Kind: IntegerKind, Value: int64(22)},
			{Kind: IntegerKind, Value: int64(33)},
			{Kind: IntegerKind, Value: int64(44)},
		}
		identity := &Identity{}
		root, err := ArrayViewForIdentity(storage, identity)
		if err != nil {
			t.Fatal(err)
		}
		parent, err := root.Slice(1, 4)
		if err != nil {
			t.Fatal(err)
		}
		child, err := parent.Slice(0, 3)
		if err != nil {
			t.Fatal(err)
		}
		before := append([]Object(nil), storage...)
		if err := child.PutRange(0, child.values); err != nil {
			t.Fatalf("exact self PutRange: %v", err)
		}
		if err := child.PutRange(child.Len(), nil); err != nil {
			t.Fatalf("empty end-boundary PutRange: %v", err)
		}
		if err := child.PutRange(0, []Object{}); err != nil {
			t.Fatalf("empty start-boundary PutRange: %v", err)
		}
		for i := range storage {
			if storage[i].Kind != before[i].Kind || storage[i].Value != before[i].Value {
				t.Errorf("self/empty PutRange changed storage[%d]: got %#v want %#v", i, storage[i], before[i])
			}
		}
		for name, view := range map[string]*Array{"root": root, "parent": parent, "child": child} {
			if view.Access() != ReadWrite || view.state != root.state {
				t.Errorf("%s access/state changed: access=%v sharedState=%v", name, view.Access(), view.state == root.state)
			}
		}
	})

	for _, access := range []Access{ReadOnly, ExecuteOnly, NoAccess} {
		t.Run(fmt.Sprintf("restricted nested view rejects empty and non-empty PutRange at access %v", access), func(t *testing.T) {
			storage := []Object{
				{Kind: IntegerKind, Value: int64(1)},
				{Kind: IntegerKind, Value: int64(2)},
				{Kind: IntegerKind, Value: int64(3)},
			}
			identity := &Identity{}
			root, err := ArrayViewForIdentity(storage, identity)
			if err != nil {
				t.Fatal(err)
			}
			parent, err := root.Slice(1, 3)
			if err != nil {
				t.Fatal(err)
			}
			child, err := parent.Slice(0, 2)
			if err != nil {
				t.Fatal(err)
			}
			if err := child.SetAccess(access); err != nil {
				t.Fatalf("child.SetAccess(%v): %v", access, err)
			}
			before := append([]Object(nil), storage...)
			if err := child.PutRange(child.Len(), nil); err == nil {
				t.Fatal("empty boundary PutRange unexpectedly succeeded on restricted view")
			}
			if err := child.PutRange(0, []Object{{Kind: IntegerKind, Value: int64(9)}}); err == nil {
				t.Fatal("non-empty PutRange unexpectedly succeeded on restricted view")
			}
			maxInt := int(^uint(0) >> 1)
			minInt := -maxInt - 1
			for _, start := range []int{-1, minInt, maxInt} {
				if err := child.PutRange(start, nil); err == nil {
					t.Errorf("PutRange(%d, nil) unexpectedly succeeded on restricted view", start)
				}
				if err := child.PutRange(start, []Object{{Kind: IntegerKind, Value: int64(10)}}); err == nil {
					t.Errorf("PutRange(%d, non-empty) unexpectedly succeeded on restricted view", start)
				}
			}
			for i := range storage {
				if storage[i].Kind != before[i].Kind || storage[i].Value != before[i].Value {
					t.Errorf("rejected PutRange changed storage[%d]: got %#v want %#v", i, storage[i], before[i])
				}
			}
			for name, view := range map[string]*Array{"root": root, "parent": parent, "child": child} {
				if view.Access() != access {
					t.Errorf("%s access = %v, want shared %v", name, view.Access(), access)
				}
			}
		})
	}
}


// TestNestedIdentityArrayPutRangeExtremeOffsetsAreAtomic verifies invalid
// integer offsets cannot overflow range validation or partially mutate a
// nested Identity-backed array view.
func TestNestedIdentityArrayPutRangeExtremeOffsetsAreAtomic(t *testing.T) {
	storage := []Object{
		{Kind: IntegerKind, Value: int64(5)},
		{Kind: IntegerKind, Value: int64(6)},
		{Kind: IntegerKind, Value: int64(7)},
		{Kind: IntegerKind, Value: int64(8)},
	}
	identity := &Identity{}
	root, err := ArrayViewForIdentity(storage, identity)
	if err != nil {
		t.Fatal(err)
	}
	parent, err := root.Slice(1, 4)
	if err != nil {
		t.Fatal(err)
	}
	child, err := parent.Slice(0, 2)
	if err != nil {
		t.Fatal(err)
	}
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	invalidStarts := []struct {
		name  string
		start int
	}{
		{name: "negative one", start: -1},
		{name: "minimum int", start: minInt},
		{name: "maximum int", start: maxInt},
	}
	for _, tc := range invalidStarts {
		t.Run(tc.name, func(t *testing.T) {
			before := append([]Object(nil), storage...)
			if err := child.PutRange(tc.start, []Object{{Kind: IntegerKind, Value: int64(99)}}); err == nil {
				t.Fatalf("PutRange(%d, one value) unexpectedly succeeded", tc.start)
			}
			if err := child.PutRange(tc.start, nil); err == nil {
				t.Fatalf("PutRange(%d, nil) unexpectedly succeeded", tc.start)
			}
			for i := range storage {
				if storage[i].Kind != before[i].Kind || storage[i].Value != before[i].Value {
					t.Errorf("invalid offset changed storage[%d]: got %#v want %#v", i, storage[i], before[i])
				}
			}
		})
	}
	if err := child.PutRange(child.Len(), nil); err != nil {
		t.Fatalf("valid empty end-boundary PutRange: %v", err)
	}
	if err := child.PutRange(child.Len(), []Object{{Kind: IntegerKind, Value: int64(99)}}); err == nil {
		t.Fatal("non-empty PutRange at end boundary unexpectedly succeeded")
	}
	if storage[0].Value != int64(5) || storage[1].Value != int64(6) ||
		storage[2].Value != int64(7) || storage[3].Value != int64(8) {
		t.Fatalf("boundary checks changed backing storage: %#v", storage)
	}
	if root.Access() != ReadWrite || parent.Access() != ReadWrite || child.Access() != ReadWrite {
		t.Fatalf("range checks changed shared permissions: root=%v parent=%v child=%v",
			root.Access(), parent.Access(), child.Access())
	}
}


func TestFileCloseClearsReadLineErrorRecoveryMarker(t *testing.T) {
	file, err := NewFile(strings.NewReader("input"), nil, nil, FileReadOnly)
	if err != nil {
		t.Fatal(err)
	}
	file.MarkReadLineErrorRecovery()
	if !file.literalizeNextToken {
		t.Fatal("recovery marker was not set before Close")
	}
	if err := file.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if file.literalizeNextToken {
		t.Fatal("Close retained the readline error-recovery marker")
	}
	if file.ConsumeReadLineErrorRecovery() {
		t.Fatal("closed file consumed a stale readline error-recovery marker")
	}
	if err := file.Close(); err != nil {
		t.Fatalf("second Close: %v; want idempotent nil", err)
	}
	if file.literalizeNextToken {
		t.Fatal("second Close changed recovery marker state")
	}
}


func TestReadWriteFileSharedWriteZeroProgressRetryPreservesPushbackAndDeferredReadError(t *testing.T) {
	readErr := errors.New("deferred read error across ordinary zero-progress write")
	stream := &sharedWriteCountStream{
		writeCount: 0,
		readErr:    readErr,
		data:       []byte("a"),
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("data+error Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if !errors.Is(file.pendingErr, readErr) {
		t.Fatalf("deferred read error = %v; want original read error", file.pendingErr)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte: %v", err)
	}

	if n, err := file.Write([]byte("X")); n != 0 || !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("zero-progress Write = %d, %v; want 0 and io.ErrShortWrite", n, err)
	}
	if !file.hasPending || file.pendingByte != 'a' || !errors.Is(file.pendingErr, readErr) {
		t.Fatalf("state after zero-progress Write: pushback=%v byte=%q pendingErr=%v; want a and deferred read error",
			file.hasPending, file.pendingByte, file.pendingErr)
	}

	stream.writeCount = 1
	if n, err := file.Write([]byte("X")); n != 1 || err != nil {
		t.Fatalf("Write retry = %d, %v; want 1, nil", n, err)
	}
	if !file.hasPending || file.pendingByte != 'a' || !errors.Is(file.pendingErr, readErr) {
		t.Fatalf("state after committed ordinary Write: pushback=%v byte=%q pendingErr=%v; want pushback/error retained",
			file.hasPending, file.pendingByte, file.pendingErr)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("Read pushback = %d, %q, %v; want a", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 0 || !errors.Is(err, readErr) {
		t.Fatalf("Read deferred error = %d, %v; want original read error", n, err)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'X' {
		t.Fatalf("Read appended output = %d, %q, %v; want X", n, one[0], err)
	}
}

func TestReadWriteFileSharedPartialWriteErrorPreservesPushbackAndDeferredReadError(t *testing.T) {
	readErr := errors.New("deferred read error across partial shared write")
	writeErr := errors.New("shared writer committed prefix before error")
	stream := &sharedWriteCountStream{
		writeCount: 1,
		writeErr:   writeErr,
		readErr:    readErr,
		data:       []byte("a"),
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("data+error Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if !errors.Is(file.pendingErr, readErr) {
		t.Fatalf("deferred read error = %v; want original read error", file.pendingErr)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte: %v", err)
	}

	if n, err := file.Write([]byte("XY")); n != 1 || !errors.Is(err, writeErr) {
		t.Fatalf("partial Write = %d, %v; want 1 and writer error", n, err)
	}
	if !file.hasPending || file.pendingByte != 'a' || !errors.Is(file.pendingErr, readErr) || !file.coalescePending {
		t.Fatalf("state after partial Write: pushback=%v byte=%q pendingErr=%v coalesce=%v; want a, deferred error, coalescing",
			file.hasPending, file.pendingByte, file.pendingErr, file.coalescePending)
	}
	if got := string(stream.data); got != "X" {
		t.Fatalf("shared endpoint after partial Write = %q; want only committed suffix X (a remains wrapper pushback)", got)
	}
	for _, empty := range [][]byte{nil, []byte{}} {
		if n, err := file.Write(empty); n != 0 || err != nil {
			t.Fatalf("empty Write after partial error = %d, %v; want 0, nil", n, err)
		}
		if !file.hasPending || file.pendingByte != 'a' || !errors.Is(file.pendingErr, readErr) || !file.coalescePending {
			t.Fatalf("state after empty Write: pushback=%v byte=%q pendingErr=%v coalesce=%v; want original pending state",
				file.hasPending, file.pendingByte, file.pendingErr, file.coalescePending)
		}
		if got := string(stream.data); got != "X" {
			t.Fatalf("shared endpoint after empty Write = %q; want unchanged X", got)
		}
	}

	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("Read pushback = %d, %q, %v; want a before deferred error", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 0 || !errors.Is(err, readErr) {
		t.Fatalf("Read deferred error = %d, %v; want original read error", n, err)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'X' {
		t.Fatalf("Read committed prefix = %d, %q, %v; want X", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after committed prefix = %d, %v; want EOF", n, err)
	}
}

func TestReadWriteFileSharedInvalidWriteCountPreservesPushbackAndDeferredReadError(t *testing.T) {
	readErr := errors.New("deferred read error across invalid shared write count")
	writeErr := errors.New("writer error accompanying invalid count")
	stream := &sharedWriteCountStream{
		writeCount: 2,
		writeErr:   writeErr,
		readErr:    readErr,
		data:       []byte("a"),
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("data+error Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if !errors.Is(file.pendingErr, readErr) {
		t.Fatalf("deferred read error = %v; want original read error", file.pendingErr)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte: %v", err)
	}

	if n, err := file.Write([]byte("X")); n != 0 || err == nil || !strings.Contains(err.Error(), "invalid count") || !errors.Is(err, writeErr) {
		t.Fatalf("invalid-count Write = %d, %v; want invalid-count and writer errors", n, err)
	}
	if !file.hasPending || file.pendingByte != 'a' || !errors.Is(file.pendingErr, readErr) || file.coalescePending {
		t.Fatalf("state after invalid Write: pushback=%v byte=%q pendingErr=%v coalesce=%v; want pushback/error preserved without coalescing",
			file.hasPending, file.pendingByte, file.pendingErr, file.coalescePending)
	}
	if len(stream.data) != 0 {
		t.Fatalf("shared endpoint after invalid Write = %q; want unchanged empty endpoint", stream.data)
	}

	stream.writeCount = 1
	stream.writeErr = nil
	if n, err := file.Write([]byte("X")); n != 1 || err != nil {
		t.Fatalf("valid Write retry = %d, %v; want 1, nil", n, err)
	}
	if !file.hasPending || file.pendingByte != 'a' || !errors.Is(file.pendingErr, readErr) || !file.coalescePending {
		t.Fatalf("state after valid retry: pushback=%v byte=%q pendingErr=%v coalesce=%v; want pushback/error and reopened coalescing",
			file.hasPending, file.pendingByte, file.pendingErr, file.coalescePending)
	}

	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("Read pushback = %d, %q, %v; want a", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 0 || !errors.Is(err, readErr) {
		t.Fatalf("Read deferred error = %d, %v; want original read error", n, err)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'X' {
		t.Fatalf("Read committed output = %d, %q, %v; want X", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after committed output = %d, %v; want EOF", n, err)
	}
}

func TestFileWriteDiscardingUnreadZeroProgressRetryPreservesDeferredReadError(t *testing.T) {
	readErr := errors.New("deferred read error across zero-progress discarding write")
	writeErr := errors.New("zero-progress discarding write failure")
	stream := &sharedWriteCountStream{
		writeCount: 0,
		writeErr:   writeErr,
		readErr:    readErr,
		data:       []byte("a"),
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("data+error Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte: %v", err)
	}

	if n, err := file.WriteDiscardingUnread([]byte("XY")); n != 0 || !errors.Is(err, writeErr) {
		t.Fatalf("zero-progress WriteDiscardingUnread = %d, %v; want 0 and original write error", n, err)
	}
	if !file.hasPending || file.pendingByte != 'a' || !errors.Is(file.pendingErr, readErr) {
		t.Fatalf("state after zero-progress write: pushback=%v byte=%q pendingErr=%v; want a and deferred read error", file.hasPending, file.pendingByte, file.pendingErr)
	}

	stream.writeCount = 1
	stream.writeErr = nil
	if n, err := file.WriteDiscardingUnread([]byte("XY")); n != 1 || !errors.Is(err, io.ErrShortWrite) {
		t.Fatalf("partial retry WriteDiscardingUnread = %d, %v; want one byte and ErrShortWrite", n, err)
	}
	if file.hasPending || !errors.Is(file.pendingErr, readErr) {
		t.Fatalf("state after first committed retry: pushback=%v pendingErr=%v; want pushback discarded and deferred error retained", file.hasPending, file.pendingErr)
	}

	stream.writeCount = 1
	if n, err := file.WriteDiscardingUnread([]byte("Y")); n != 1 || err != nil {
		t.Fatalf("final suffix retry = %d, %v; want 1, nil", n, err)
	}
	if !errors.Is(file.pendingErr, readErr) {
		t.Fatalf("pending read error after final retry = %v; want original deferred error", file.pendingErr)
	}
	if n, err := file.Read(one[:]); n != 0 || !errors.Is(err, readErr) {
		t.Fatalf("Read deferred error = %d, %v; want original error before output", n, err)
	}
	var committed [2]byte
	if n, err := file.Read(committed[:]); n != 2 || err != nil || string(committed[:]) != "XY" {
		t.Fatalf("Read committed output = %d, %q, %v; want exactly XY", n, committed[:], err)
	}
	if len(stream.data) != 0 {
		t.Fatalf("remaining shared endpoint data = %q; want empty", stream.data)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after committed output = %d, %v; want EOF", n, err)
	}
}

func TestFileWriteDiscardingUnreadPreservesPushbackUntilBytesCommit(t *testing.T) {
	writeErr := errors.New("discarding write failed")
	tests := []struct {
		name          string
		writeCount    int
		writeErr      error
		wantErr       error
		wantInvalid   bool
		wantPushback  bool
	}{
		{name: "zero bytes with writer error", writeCount: 0, writeErr: writeErr, wantErr: writeErr, wantPushback: true},
		{name: "zero bytes without writer error", writeCount: 0, wantErr: io.ErrShortWrite, wantPushback: true},
		{name: "partial bytes with writer error", writeCount: 1, writeErr: writeErr, wantErr: writeErr},
		{name: "partial bytes without writer error", writeCount: 1, wantErr: io.ErrShortWrite},
		{name: "all bytes committed", writeCount: 2},
		{name: "invalid count with writer error", writeCount: 3, writeErr: writeErr, wantInvalid: true, wantPushback: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stream := &sharedWriteCountStream{
				writeCount: tt.writeCount,
				writeErr:   tt.writeErr,
				data:       []byte("ab"),
			}
			file, err := NewFile(stream, stream, nil, FileReadWrite)
			if err != nil {
				t.Fatal(err)
			}

			var one [1]byte
			if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
				t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
			}
			if err := file.UnreadByte(); err != nil {
				t.Fatalf("UnreadByte before write: %v", err)
			}

			n, writeErr := file.WriteDiscardingUnread([]byte("XY"))
			if tt.wantInvalid {
				if n != 0 || writeErr == nil || !strings.Contains(writeErr.Error(), "invalid count") {
					t.Fatalf("WriteDiscardingUnread = %d, %v; want invalid-count error", n, writeErr)
				}
				if tt.writeErr != nil && !errors.Is(writeErr, tt.writeErr) {
					t.Fatalf("invalid-count error %v does not preserve writer cause %v", writeErr, tt.writeErr)
				}
			} else {
				if n != tt.writeCount {
					t.Fatalf("WriteDiscardingUnread count = %d; want %d", n, tt.writeCount)
				}
				if tt.wantErr == nil {
					if writeErr != nil {
						t.Fatalf("WriteDiscardingUnread error = %v; want nil", writeErr)
					}
				} else if !errors.Is(writeErr, tt.wantErr) {
					t.Fatalf("WriteDiscardingUnread error = %v; want %v", writeErr, tt.wantErr)
				}
			}

			if file.hasPending != tt.wantPushback {
				t.Fatalf("hasPending = %v; want %v", file.hasPending, tt.wantPushback)
			}
			if tt.wantPushback && file.pendingByte != 'a' {
				t.Fatalf("pendingByte = %q; want a", file.pendingByte)
			}
			if file.canUnread {
				t.Fatal("write attempt retained UnreadByte eligibility")
			}

			committed := tt.writeCount
			if committed < 0 || committed > 2 {
				committed = 0
			}
			wantAvailable := int64(1 + committed)
			if tt.wantPushback {
				wantAvailable++
			}
			if available, err := file.BytesAvailable(); err != nil || available != wantAvailable {
				t.Fatalf("BytesAvailable after WriteDiscardingUnread = %d, %v; want %d (remaining source + committed output + retained pushback)", available, err, wantAvailable)
			}

			wantRead := "b" + string([]byte("XY")[:committed])
			if tt.wantPushback {
				wantRead = "a" + wantRead
			}
			got := make([]byte, len(wantRead))
			if _, err := io.ReadFull(file, got); err != nil {
				t.Fatalf("read committed stream bytes: %v", err)
			}
			if string(got) != wantRead {
				t.Fatalf("read bytes = %q; want %q", got, wantRead)
			}
			if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
				t.Fatalf("Read after committed bytes = %d, %v; want stable EOF", n, err)
			}
		})
	}
}


func TestFileWriteDiscardingUnreadInvalidCountPreservesDeferredEOF(t *testing.T) {
	stream := &sharedWriteCountStream{
		writeCount: 3,
		data:       []byte("a"),
		eofWithData: true,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("data+EOF Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if !file.HasDeferredDataEOF() {
		t.Fatal("initial Read did not defer data-bearing EOF")
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte: %v", err)
	}

	if n, err := file.WriteDiscardingUnread([]byte("XY")); n != 0 || err == nil || !strings.Contains(err.Error(), "invalid count") {
		t.Fatalf("invalid WriteDiscardingUnread = %d, %v; want invalid-count error", n, err)
	}
	if !file.hasPending || file.pendingByte != 'a' || file.pendingErr != io.EOF ||
		!file.pendingDataEOF || !file.eof || file.canUnread || file.IsClosed() {
		t.Fatalf("state after invalid discarding Write: pending=%v byte=%q pendingErr=%v dataEOF=%v eof=%v canUnread=%v closed=%v; want pushback and deferred EOF preserved",
			file.hasPending, file.pendingByte, file.pendingErr, file.pendingDataEOF, file.eof, file.canUnread, file.IsClosed())
	}
	if !file.HasDeferredDataEOF() {
		t.Fatal("invalid WriteDiscardingUnread cleared deferred data-bearing EOF")
	}
	if got := string(stream.data); got != "" {
		t.Fatalf("endpoint data after invalid WriteDiscardingUnread = %q; want no committed output", got)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("Read preserved pushback = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read deferred EOF = %d, %v; want 0, EOF", n, err)
	}
	if file.HasDeferredDataEOF() || file.IsClosed() {
		t.Fatalf("final state: deferred=%v closed=%v; want delivered EOF and open file",
			file.HasDeferredDataEOF(), file.IsClosed())
	}
}

func TestReadWriteFileDiscardingUnreadPartialRetryReopensDeferredDataEOF(t *testing.T) {
	writeErr := errors.New("partial discarding write after deferred data EOF")
	stream := &sharedWriteCountStream{
		writeCount: 1,
		writeErr:   writeErr,
		data:       []byte("a"),
		eofWithData: true,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("data+EOF Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if !file.HasDeferredDataEOF() {
		t.Fatal("initial Read did not defer data-bearing EOF")
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte: %v", err)
	}

	if n, err := file.WriteDiscardingUnread([]byte("XY")); n != 1 || !errors.Is(err, writeErr) {
		t.Fatalf("partial WriteDiscardingUnread = %d, %v; want committed X and original write error", n, err)
	}
	if file.hasPending || file.pendingErr == io.EOF || file.pendingDataEOF || file.eof ||
		file.IsClosed() || string(stream.data) != "X" {
		t.Fatalf("state after partial commit: pending=%v pendingErr=%v dataEOF=%v eof=%v closed=%v data=%q; want pushback and stale EOF cleared, X committed, file open",
			file.hasPending, file.pendingErr, file.pendingDataEOF, file.eof, file.IsClosed(), stream.data)
	}
	if file.HasDeferredDataEOF() {
		t.Fatal("committed discarding write did not reopen shared input epoch")
	}

	stream.writeCount = 1
	stream.writeErr = nil
	if n, err := file.WriteDiscardingUnread([]byte("Y")); n != 1 || err != nil {
		t.Fatalf("retry unwritten suffix = %d, %v; want 1, nil", n, err)
	}
	if got := string(stream.data); got != "XY" {
		t.Fatalf("committed shared bytes after retry = %q; want XY exactly once and in order", got)
	}
	if file.pendingErr == io.EOF || file.pendingDataEOF || file.eof || file.IsClosed() {
		t.Fatalf("state after suffix retry: pendingErr=%v dataEOF=%v eof=%v closed=%v; want open non-EOF epoch",
			file.pendingErr, file.pendingDataEOF, file.eof, file.IsClosed())
	}
	var committed [2]byte
	if n, err := file.Read(committed[:]); n != 2 || err != nil || string(committed[:]) != "XY" {
		t.Fatalf("Read committed output = %d, %q, %v; want exactly XY", n, committed[:], err)
	}
	if len(stream.data) != 0 {
		t.Fatalf("remaining shared endpoint data = %q; want empty", stream.data)
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after committed output = %d, %v; want EOF", n, err)
	}
	if !file.eof || file.pendingErr != nil || file.IsClosed() {
		t.Fatalf("final state: eof=%v pendingErr=%v closed=%v; want stable EOF and open file",
			file.eof, file.pendingErr, file.IsClosed())
	}
}

func TestFileCloseWaitsForInFlightReadAndWrite(t *testing.T) {
	t.Run("blocked Read completes before Close", func(t *testing.T) {
		reader := &blockingFileReader{started: make(chan struct{}), release: make(chan struct{})}
		closer := &countingFileCloser{}
		file, err := NewFile(reader, nil, closer, FileReadOnly)
		if err != nil {
			t.Fatal(err)
		}

		readResult := make(chan error, 1)
		go func() {
			var buffer [1]byte
			n, err := file.Read(buffer[:])
			if n != 1 || err != nil || buffer[0] != 'x' {
				readResult <- fmt.Errorf("Read = %d, %q, %v; want 1, x, nil", n, buffer[0], err)
				return
			}
			readResult <- nil
		}()
		select {
		case <-reader.started:
		case <-time.After(time.Second):
			t.Fatal("Read did not enter the blocking reader")
		}

		closeStarted := make(chan struct{})
		closeResult := make(chan error, 1)
		go func() {
			close(closeStarted)
			closeResult <- file.Close()
		}()
		<-closeStarted
		select {
		case err := <-closeResult:
			t.Fatalf("Close completed while Read was blocked: %v", err)
		case <-time.After(20 * time.Millisecond):
		}
		if closer.calls != 0 {
			t.Fatalf("underlying Close calls while Read blocked = %d; want 0", closer.calls)
		}

		close(reader.release)
		if err := <-readResult; err != nil {
			t.Fatal(err)
		}
		if err := <-closeResult; err != nil {
			t.Fatalf("Close after Read completed: %v", err)
		}
		if closer.calls != 1 || !file.IsClosed() {
			t.Fatalf("underlying Close calls=%d closed=%v; want 1, true", closer.calls, file.IsClosed())
		}
	})

	t.Run("blocked Write completes before Close", func(t *testing.T) {
		writer := &blockingFileWriter{started: make(chan struct{}), release: make(chan struct{})}
		closer := &countingFileCloser{}
		file, err := NewFile(nil, writer, closer, FileWriteOnly)
		if err != nil {
			t.Fatal(err)
		}

		writeResult := make(chan error, 1)
		go func() {
			n, err := file.Write([]byte("payload"))
			if n != len("payload") || err != nil {
				writeResult <- fmt.Errorf("Write = %d, %v; want full write", n, err)
				return
			}
			writeResult <- nil
		}()
		select {
		case <-writer.started:
		case <-time.After(time.Second):
			t.Fatal("Write did not enter the blocking writer")
		}

		closeStarted := make(chan struct{})
		closeResult := make(chan error, 1)
		go func() {
			close(closeStarted)
			closeResult <- file.Close()
		}()
		<-closeStarted
		select {
		case err := <-closeResult:
			t.Fatalf("Close completed while Write was blocked: %v", err)
		case <-time.After(20 * time.Millisecond):
		}
		if closer.calls != 0 {
			t.Fatalf("underlying Close calls while Write blocked = %d; want 0", closer.calls)
		}

		close(writer.release)
		if err := <-writeResult; err != nil {
			t.Fatal(err)
		}
		if err := <-closeResult; err != nil {
			t.Fatalf("Close after Write completed: %v", err)
		}
		if closer.calls != 1 || !file.IsClosed() {
			t.Fatalf("underlying Close calls=%d closed=%v; want 1, true", closer.calls, file.IsClosed())
		}
	})
}


func TestNewFileSharedEndpointIdentityComparison(t *testing.T) {
	t.Run("equal comparable values are shared", func(t *testing.T) {
		file, err := NewFile(comparableFileValue(7), comparableFileValue(7), nil, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		if !file.sharedIO {
			t.Fatal("equal comparable reader/writer values were not recognized as a shared endpoint")
		}
	})

	t.Run("different comparable values are independent", func(t *testing.T) {
		file, err := NewFile(comparableFileValue(7), comparableFileValue(8), nil, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		if file.sharedIO {
			t.Fatal("different comparable reader/writer values were incorrectly recognized as shared")
		}
	})

	t.Run("uncomparable values are conservatively independent", func(t *testing.T) {
		endpoint := uncomparableFileValue([]byte("shared backing data"))
		file, err := NewFile(endpoint, endpoint, nil, FileReadWrite)
		if err != nil {
			t.Fatal(err)
		}
		if file.sharedIO {
			t.Fatal("uncomparable reader/writer values were unexpectedly treated as a shared endpoint")
		}
	})
}


func TestFileNilReceiverPublicAPISafety(t *testing.T) {
	var file *File

	if got := file.Access(); got != FileReadOnly {
		t.Fatalf("nil Access = %v; want FileReadOnly zero value", got)
	}
	if file.CanRead() || file.CanWrite() {
		t.Fatal("nil File unexpectedly reports readable or writable")
	}
	if !file.IsClosed() {
		t.Fatal("nil File must report closed")
	}
	if file.CloseError() != nil {
		t.Fatalf("nil CloseError = %v; want nil", file.CloseError())
	}
	if file.HasCloser() || file.HasDeferredDataEOF() || file.WasFlushedToEOF() || file.HasPendingByte() {
		t.Fatal("nil File unexpectedly reports active lifecycle state")
	}
	if got := file.DataEOFOrigin(); got != "" {
		t.Fatalf("nil DataEOFOrigin = %q; want empty", got)
	}
	if file.ConsumeReadLineErrorRecovery() {
		t.Fatal("nil File consumed a readline recovery marker")
	}

	// Marker setters are intentionally harmless no-ops for nil receivers.
	file.MarkDataEOFOrigin("token")
	file.MarkEOFOrigin("readline")
	file.MarkReadLineErrorRecovery()

	var one [1]byte
	if n, err := file.Read(one[:]); n != 0 || err == nil {
		t.Fatalf("nil Read = %d, %v; want 0 and error", n, err)
	}
	if n, err := file.Write(one[:]); n != 0 || err == nil {
		t.Fatalf("nil Write = %d, %v; want 0 and error", n, err)
	}
	if n, err := file.WriteDiscardingUnread(one[:]); n != 0 || err == nil {
		t.Fatalf("nil WriteDiscardingUnread = %d, %v; want 0 and error", n, err)
	}
	if available, err := file.BytesAvailable(); available != -1 || err == nil {
		t.Fatalf("nil BytesAvailable = %d, %v; want -1 and error", available, err)
	}
	if err := file.UnreadByte(); err == nil {
		t.Fatal("nil UnreadByte succeeded; want error")
	}
	if err := file.Flush(); err == nil {
		t.Fatal("nil Flush succeeded; want error")
	}
	if err := file.Close(); err == nil {
		t.Fatal("nil Close succeeded; want error")
	}
}


// flushZeroProgressReader simulates a reader that temporarily cannot make
// progress before eventually reaching EOF.
type flushZeroProgressReader struct {
	remaining int
}

func (r *flushZeroProgressReader) Read([]byte) (int, error) {
	if r.remaining > 0 {
		r.remaining--
		return 0, nil
	}
	return 0, io.EOF
}

// TestFileFlushCanRetryAfterReaderNoProgress verifies a failed input Flush
// leaves the File retryable when the reader temporarily returns no progress.
func TestFileFlushCanRetryAfterReaderNoProgress(t *testing.T) {
	reader := &flushZeroProgressReader{remaining: 100}
	file, err := NewFile(reader, nil, nil, FileReadOnly)
	if err != nil {
		t.Fatal(err)
	}

	if err := file.Flush(); !errors.Is(err, io.ErrNoProgress) {
		t.Fatalf("first Flush = %v; want io.ErrNoProgress", err)
	}
	if file.IsClosed() || file.WasFlushedToEOF() {
		t.Fatalf("state after no-progress Flush: closed=%v flushedToEOF=%v; want open and not flushed",
			file.IsClosed(), file.WasFlushedToEOF())
	}
	if file.eof || file.pendingErr != nil || file.pendingDataEOF {
		t.Fatalf("no-progress Flush committed terminal state: eof=%v pendingErr=%v pendingDataEOF=%v",
			file.eof, file.pendingErr, file.pendingDataEOF)
	}

	if err := file.Flush(); err != nil {
		t.Fatalf("retry Flush = %v; want success", err)
	}
	if !file.WasFlushedToEOF() || !file.eof || file.pendingErr != io.EOF {
		t.Fatalf("state after successful retry: flushedToEOF=%v eof=%v pendingErr=%v; want terminal Flush EOF",
			file.WasFlushedToEOF(), file.eof, file.pendingErr)
	}
	var one [1]byte
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after successful retry = %d, %v; want stable EOF", n, err)
	}
	if !file.WasFlushedToEOF() {
		t.Fatal("observing Flush EOF cleared its ownership marker")
	}
}


// sharedFlushNoProgressStream publishes staged output during Flush, then
// temporarily reports no read progress before exposing the published bytes.
type sharedFlushNoProgressStream struct {
	remainingNoProgress int
	staged              []byte
	readable            []byte
	readBytes           []byte
	flushes             int
	readCalls           int
}

func (s *sharedFlushNoProgressStream) Read(p []byte) (int, error) {
	s.readCalls++
	if s.remainingNoProgress > 0 {
		s.remainingNoProgress--
		return 0, nil
	}
	if len(s.readable) == 0 {
		return 0, io.EOF
	}
	n := copy(p, s.readable)
	s.readBytes = append(s.readBytes, s.readable[:n]...)
	s.readable = s.readable[n:]
	return n, nil
}

func (s *sharedFlushNoProgressStream) Write(p []byte) (int, error) {
	s.staged = append(s.staged, p...)
	return len(p), nil
}

func (s *sharedFlushNoProgressStream) Flush() error {
	s.flushes++
	s.readable = append(s.readable, s.staged...)
	s.staged = nil
	return nil
}

// TestReadWriteFileSharedFlushCanRetryAfterReaderNoProgress verifies a shared
// endpoint can retry input draining after its output Flush already published
// bytes and the first input drain exhausted the no-progress budget.
type sharedFlushInvalidCountStream struct {
	*sharedFlushAppendStream
	reads              int
	invalidCount       int
	invalidErr         error
	repeatInvalidCount bool
}

func (s *sharedFlushInvalidCountStream) Read(p []byte) (int, error) {
	s.reads++
	if s.reads == 2 || (s.repeatInvalidCount && s.reads == 3) {
		return s.invalidCount, s.invalidErr
	}
	return s.sharedFlushAppendStream.Read(p)
}

func TestReadWriteFileSharedFlushInvalidReaderCountPreservesPublishedBytesAndPushback(t *testing.T) {
	readErr := errors.New("shared flush reader invalid-count cause")
	stream := &sharedFlushInvalidCountStream{
		sharedFlushAppendStream: &sharedFlushAppendStream{
			readable: []byte("a"),
			staged:   []byte("b"),
		},
		invalidCount: 32*1024 + 1,
		invalidErr:   readErr,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, gotErr := file.Read(one[:]); n != 1 || gotErr != nil || one[0] != 'a' {
		t.Fatalf("initial Read = %d, %q, %v; want 1, a, nil", n, one[0], gotErr)
	}
	initialReadBytes := len(stream.readBytes)
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte: %v", err)
	}

	if gotErr := file.Flush(); !errors.Is(gotErr, readErr) || !strings.Contains(gotErr.Error(), "invalid count") {
		t.Fatalf("Flush with invalid shared Reader count = %v; want invalid-count diagnostic and reader cause", gotErr)
	}
	if stream.flushes != 1 || string(stream.readable) != "b" || len(stream.staged) != 0 {
		t.Fatalf("after failed Flush: flushes=%d readable=%q staged=%q; want b published once", stream.flushes, stream.readable, stream.staged)
	}
	if !file.hasPending || file.pendingByte != 'a' || file.eof || file.pendingErr != nil || file.IsClosed() {
		t.Fatalf("state after invalid-count Flush: pending=%v byte=%q eof=%v pendingErr=%v closed=%v; want pushback a, open non-EOF state",
			file.hasPending, file.pendingByte, file.eof, file.pendingErr, file.IsClosed())
	}
	if stream.reads != 2 {
		t.Fatalf("shared Reader calls after invalid count = %d; want initial read and failed drain", stream.reads)
	}

	if gotErr := file.Flush(); gotErr != nil {
		t.Fatalf("Flush retry after Reader recovery: %v", gotErr)
	}
	if stream.flushes != 2 || string(stream.readBytes[initialReadBytes:]) != "b" ||
		string(stream.readBytes) != "ab" || len(stream.readable) != 0 || len(stream.staged) != 0 {
		t.Fatalf("after retry: flushes=%d readBytes=%q newlyDrained=%q readable=%q staged=%q; want initial a plus b drained exactly once",
			stream.flushes, stream.readBytes, stream.readBytes[initialReadBytes:], stream.readable, stream.staged)
	}
	if file.hasPending || file.canUnread || !file.eof || file.pendingErr != io.EOF || file.IsClosed() {
		t.Fatalf("state after successful retry: pending=%v canUnread=%v eof=%v pendingErr=%v closed=%v; want cleared pushback, Flush EOF, open",
			file.hasPending, file.canUnread, file.eof, file.pendingErr, file.IsClosed())
	}
	if n, gotErr := file.Read(one[:]); n != 0 || gotErr != io.EOF {
		t.Fatalf("Read after successful retry = %d, %v; want stable EOF", n, gotErr)
	}
}

func TestReadWriteFileSharedFlushInvalidReaderCountPreservesDeferredEOFCoalescing(t *testing.T) {
	readErr := errors.New("shared deferred EOF invalid-count cause")
	stream := &sharedFlushInvalidCountStream{
		sharedFlushAppendStream: &sharedFlushAppendStream{
			readable:    []byte("a"),
			staged:      []byte("b"),
			eofWithData: true,
		},
		invalidCount: 32*1024 + 1,
		invalidErr:   readErr,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, gotErr := file.Read(one[:]); n != 1 || gotErr != nil || one[0] != 'a' {
		t.Fatalf("initial data+EOF Read = %d, %q, %v; want 1, a, nil", n, one[0], gotErr)
	}
	initialReadBytes := len(stream.readBytes)
	if !file.HasDeferredDataEOF() {
		t.Fatal("initial data-bearing EOF was not deferred")
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte: %v", err)
	}

	if gotErr := file.Flush(); !errors.Is(gotErr, readErr) || !strings.Contains(gotErr.Error(), "invalid count") {
		t.Fatalf("Flush with invalid shared Reader count = %v; want invalid-count diagnostic and reader cause", gotErr)
	}
	if !file.hasPending || file.pendingByte != 'a' || !file.coalescePending ||
		file.pendingErr != nil || file.eof || file.IsClosed() {
		t.Fatalf("state after failed Flush: pending=%v byte=%q coalesce=%v pendingErr=%v eof=%v closed=%v; want pushback a, coalescing retained, open non-EOF state",
			file.hasPending, file.pendingByte, file.coalescePending, file.pendingErr, file.eof, file.IsClosed())
	}
	if string(stream.readable) != "b" || len(stream.staged) != 0 || stream.flushes != 1 {
		t.Fatalf("published output after failed Flush: readable=%q staged=%q flushes=%d; want b published once",
			stream.readable, stream.staged, stream.flushes)
	}

	if gotErr := file.Flush(); gotErr != nil {
		t.Fatalf("Flush retry: %v", gotErr)
	}
	if string(stream.readBytes[initialReadBytes:]) != "b" || string(stream.readBytes) != "ab" ||
		len(stream.readable) != 0 || len(stream.staged) != 0 {
		t.Fatalf("retry drain: readBytes=%q newlyDrained=%q readable=%q staged=%q; want initial a plus b drained exactly once",
			stream.readBytes, stream.readBytes[initialReadBytes:], stream.readable, stream.staged)
	}
	if file.hasPending || file.coalescePending || file.canUnread || !file.eof ||
		file.pendingErr != io.EOF || file.IsClosed() {
		t.Fatalf("state after successful retry: pending=%v coalesce=%v canUnread=%v eof=%v pendingErr=%v closed=%v; want cleared wrapper state, Flush EOF, open",
			file.hasPending, file.coalescePending, file.canUnread, file.eof, file.pendingErr, file.IsClosed())
	}
	if n, gotErr := file.Read(one[:]); n != 0 || gotErr != io.EOF {
		t.Fatalf("Read after retry = %d, %v; want stable EOF", n, gotErr)
	}
}


func TestReadWriteFileSharedFlushPreservesPushbackAcrossRepeatedInvalidReaderCounts(t *testing.T) {
	readErr := errors.New("repeated shared flush invalid-count cause")
	stream := &sharedFlushInvalidCountStream{
		sharedFlushAppendStream: &sharedFlushAppendStream{
			readable:    []byte("a"),
			staged:      []byte("b"),
			eofWithData: true,
		},
		invalidCount:       32*1024 + 1,
		invalidErr:         readErr,
		repeatInvalidCount: true,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, gotErr := file.Read(one[:]); n != 1 || gotErr != nil || one[0] != 'a' {
		t.Fatalf("initial data+EOF Read = %d, %q, %v; want 1, a, nil", n, one[0], gotErr)
	}
	initialReadBytes := len(stream.readBytes)
	if !file.HasDeferredDataEOF() {
		t.Fatal("initial data-bearing EOF was not deferred")
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte: %v", err)
	}

	for attempt := 1; attempt <= 2; attempt++ {
		gotErr := file.Flush()
		if !errors.Is(gotErr, readErr) || !strings.Contains(gotErr.Error(), "invalid count") {
			t.Fatalf("Flush attempt %d = %v; want invalid-count diagnostic and reader cause", attempt, gotErr)
		}
		if stream.flushes != attempt || string(stream.readable) != "b" || len(stream.staged) != 0 {
			t.Fatalf("after failed Flush %d: flushes=%d readable=%q staged=%q; want b published once",
				attempt, stream.flushes, stream.readable, stream.staged)
		}
		if !file.hasPending || file.pendingByte != 'a' || !file.coalescePending ||
			file.pendingErr != nil || file.eof || file.IsClosed() {
			t.Fatalf("state after failed Flush %d: pending=%v byte=%q coalesce=%v pendingErr=%v eof=%v closed=%v; want pushback/coalescing retained and open",
				attempt, file.hasPending, file.pendingByte, file.coalescePending, file.pendingErr, file.eof, file.IsClosed())
		}
		if string(stream.readBytes) != "a" {
			t.Fatalf("underlying read history after failed Flush %d = %q; want initial a only", attempt, stream.readBytes)
		}
	}

	if gotErr := file.Flush(); gotErr != nil {
		t.Fatalf("Flush after repeated Reader recovery: %v", gotErr)
	}
	if stream.flushes != 3 || stream.reads != 4 ||
		string(stream.readBytes[initialReadBytes:]) != "b" || string(stream.readBytes) != "ab" ||
		len(stream.readable) != 0 || len(stream.staged) != 0 {
		t.Fatalf("after final retry: flushes=%d reads=%d readBytes=%q newlyDrained=%q readable=%q staged=%q; want b drained once after two failed attempts",
			stream.flushes, stream.reads, stream.readBytes, stream.readBytes[initialReadBytes:], stream.readable, stream.staged)
	}
	if file.hasPending || file.coalescePending || file.canUnread || !file.eof ||
		file.pendingErr != io.EOF || file.IsClosed() {
		t.Fatalf("state after final retry: pending=%v coalesce=%v canUnread=%v eof=%v pendingErr=%v closed=%v; want cleared wrapper state, Flush EOF, open",
			file.hasPending, file.coalescePending, file.canUnread, file.eof, file.pendingErr, file.IsClosed())
	}
	if n, gotErr := file.Read(one[:]); n != 0 || gotErr != io.EOF {
		t.Fatalf("Read after final retry = %d, %v; want stable EOF", n, gotErr)
	}
}

func TestReadWriteFileSharedFlushCanRetryAfterReaderNoProgress(t *testing.T) {
	stream := &sharedFlushNoProgressStream{remainingNoProgress: 100}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}
	if !file.sharedIO {
		t.Fatal("NewFile did not recognize the shared endpoint")
	}
	if n, err := file.Write([]byte("published")); n != len("published") || err != nil {
		t.Fatalf("Write = %d, %v; want full write", n, err)
	}

	if err := file.Flush(); !errors.Is(err, io.ErrNoProgress) {
		t.Fatalf("first Flush = %v; want io.ErrNoProgress", err)
	}
	if stream.flushes != 1 || string(stream.readable) != "published" || len(stream.staged) != 0 {
		t.Fatalf("after first Flush: flushes=%d readable=%q staged=%q; want one publication",
			stream.flushes, stream.readable, stream.staged)
	}
	if file.IsClosed() || file.eof || file.pendingErr != nil || file.WasFlushedToEOF() {
		t.Fatalf("state after failed shared Flush: closed=%v eof=%v pendingErr=%v flushedToEOF=%v; want open, nonterminal state",
			file.IsClosed(), file.eof, file.pendingErr, file.WasFlushedToEOF())
	}

	if err := file.Flush(); err != nil {
		t.Fatalf("retry Flush = %v; want success", err)
	}
	if stream.flushes != 2 || len(stream.readable) != 0 || len(stream.staged) != 0 {
		t.Fatalf("after retry: flushes=%d readable=%q staged=%q; want two Flush calls and empty buffers",
			stream.flushes, stream.readable, stream.staged)
	}
	if got := string(stream.readBytes); got != "published" {
		t.Fatalf("bytes drained from shared endpoint = %q; want published exactly once", got)
	}
	if !file.WasFlushedToEOF() || !file.eof || file.pendingErr != io.EOF || file.IsClosed() {
		t.Fatalf("state after retry: flushedToEOF=%v eof=%v pendingErr=%v closed=%v; want Flush EOF and open file",
			file.WasFlushedToEOF(), file.eof, file.pendingErr, file.IsClosed())
	}
	var one [1]byte
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after retry = %d, %v; want stable EOF", n, err)
	}
	if !file.WasFlushedToEOF() {
		t.Fatal("observing Flush EOF cleared its ownership marker")
	}
}


func TestReadWriteFileSharedPartialFlushRetryPreservesPushbackAndDeferredDataEOF(t *testing.T) {
	flushErr := errors.New("partial publication with pushed-back data EOF")
	stream := &sharedFlushAppendStream{
		readable:    []byte("a"),
		eofWithData: true,
		staged:      []byte("XY"),
		flushErr:    flushErr,
		flushLimit:  1,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var one [1]byte
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'a' {
		t.Fatalf("initial data+EOF Read = %d, %q, %v; want 1, a, nil", n, one[0], err)
	}
	if !file.HasDeferredDataEOF() {
		t.Fatal("initial Read did not defer data-bearing EOF")
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte: %v", err)
	}

	if err := file.Flush(); !errors.Is(err, flushErr) {
		t.Fatalf("partial Flush = %v; want publication error", err)
	}
	if string(stream.readable) != "X" || string(stream.staged) != "Y" {
		t.Fatalf("after partial Flush: readable=%q staged=%q; want X/Y", stream.readable, stream.staged)
	}
	if !file.hasPending || file.pendingByte != 'a' || !file.coalescePending || file.eof || file.pendingErr == io.EOF {
		t.Fatalf("state after partial Flush: pushback=%v byte=%q coalesce=%v eof=%v pendingErr=%v; want a retained and new input epoch",
			file.hasPending, file.pendingByte, file.coalescePending, file.eof, file.pendingErr)
	}

	var combined [2]byte
	if n, err := file.Read(combined[:]); n != 2 || err != nil || string(combined[:]) != "aX" {
		t.Fatalf("Read pushback plus published prefix = %d, %q, %v; want aX", n, combined[:], err)
	}
	if !file.HasDeferredDataEOF() {
		t.Fatal("Read of published prefix did not defer its data-bearing EOF")
	}
	if got := string(stream.readBytes); got != "aX" {
		t.Fatalf("bytes read before Flush retry = %q; want aX", got)
	}

	stream.flushErr = nil
	stream.flushLimit = 0
	if err := file.Flush(); err != nil {
		t.Fatalf("retry Flush = %v; want nil", err)
	}
	if stream.flushes != 2 || len(stream.readable) != 0 || len(stream.staged) != 0 {
		t.Fatalf("after retry: flushes=%d readable=%q staged=%q; want two flushes and empty buffers",
			stream.flushes, stream.readable, stream.staged)
	}
	if got := string(stream.readBytes); got != "aXY" {
		t.Fatalf("shared endpoint bytes consumed = %q; want aXY exactly once and in order", got)
	}
	if !file.eof || file.pendingErr != io.EOF || !file.WasFlushedToEOF() || file.IsClosed() {
		t.Fatalf("final state: eof=%v pendingErr=%v flushedToEOF=%v closed=%v; want Flush EOF and open file",
			file.eof, file.pendingErr, file.WasFlushedToEOF(), file.IsClosed())
	}
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after retry Flush = %d, %v; want stable EOF", n, err)
	}
}

func TestReadWriteFileSharedPartialFlushInterleavedWritesPreserveDeferredReadErrorOrder(t *testing.T) {
	readErr := errors.New("deferred read error across interleaved partial flushes")
	flushErr := errors.New("partial publication failed with deferred read error")
	stream := &sharedFlushAppendAvailabilityStream{sharedFlushAppendStream: &sharedFlushAppendStream{
		readable: []byte("old"),
		readErr: readErr,
		flushErr: flushErr,
		flushLimit: 1,
	}}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil { t.Fatal(err) }

	var data [3]byte
	if n, err := file.Read(data[:]); n != 3 || err != nil || string(data[:]) != "old" {
		t.Fatalf("initial data+error Read = %d, %q, %v; want 3, old, nil", n, data[:n], err)
	}
	if !errors.Is(file.pendingErr, readErr) { t.Fatalf("deferred error = %v; want original read error", file.pendingErr) }
	if err := file.UnreadByte(); err != nil { t.Fatalf("UnreadByte = %v", err) }
	if n, err := file.Write([]byte("new")); n != 3 || err != nil { t.Fatalf("initial Write = %d, %v; want 3, nil", n, err) }

	if err := file.Flush(); !errors.Is(err, flushErr) { t.Fatalf("first Flush = %v; want partial flush error", err) }
	if string(stream.readable) != "n" || string(stream.staged) != "ew" {
		t.Fatalf("after first partial Flush: readable=%q staged=%q; want n/ew", stream.readable, stream.staged)
	}
	if !file.hasPending || file.pendingByte != 'd' || !errors.Is(file.pendingErr, readErr) || file.IsClosed() {
		t.Fatalf("after first Flush: pending=%v byte=%q pendingErr=%v closed=%v; want pushback d, deferred read error, open", file.hasPending, file.pendingByte, file.pendingErr, file.IsClosed())
	}
	if n, err := file.Write([]byte("!")); n != 1 || err != nil { t.Fatalf("interleaved Write = %d, %v; want 1, nil", n, err) }
	if string(stream.staged) != "ew!" { t.Fatalf("staged after interleaved Write = %q; want ew!", stream.staged) }

	if err := file.Flush(); !errors.Is(err, flushErr) { t.Fatalf("second Flush = %v; want partial flush error", err) }
	if string(stream.readable) != "ne" || string(stream.staged) != "w!" {
		t.Fatalf("after second partial Flush: readable=%q staged=%q; want ne/w!", stream.readable, stream.staged)
	}
	if !file.hasPending || file.pendingByte != 'd' || !errors.Is(file.pendingErr, readErr) || file.IsClosed() {
		t.Fatalf("after second Flush: pending=%v byte=%q pendingErr=%v closed=%v; want pushback/error retained and open", file.hasPending, file.pendingByte, file.pendingErr, file.IsClosed())
	}

	var one [1]byte
	// Empty reads must be observational no-ops even while pushback and a
	// deferred read error are queued behind a partially flushed prefix.
	if n, err := file.Read(nil); n != 0 || err != nil { t.Fatalf("empty Read before pushback = %d, %v; want 0, nil", n, err) }
	if !file.hasPending || file.pendingByte != 'd' || !errors.Is(file.pendingErr, readErr) {
		t.Fatalf("empty Read changed queued state: pending=%v byte=%q pendingErr=%v", file.hasPending, file.pendingByte, file.pendingErr)
	}
	if n, err := file.Write(nil); n != 0 || err != nil { t.Fatalf("empty Write before pushback = %d, %v; want 0, nil", n, err) }
	if !file.hasPending || file.pendingByte != 'd' || !errors.Is(file.pendingErr, readErr) {
		t.Fatalf("empty Write changed queued state: pending=%v byte=%q pendingErr=%v", file.hasPending, file.pendingByte, file.pendingErr)
	}
	if n, err := file.Read(one[:]); n != 1 || err != nil || one[0] != 'd' { t.Fatalf("Read pushback = %d, %q, %v; want d", n, one[0], err) }
	if n, err := file.Read(nil); n != 0 || err != nil { t.Fatalf("empty Read before deferred error = %d, %v; want 0, nil", n, err) }
	if !errors.Is(file.pendingErr, readErr) { t.Fatalf("empty Read consumed deferred error: %v", file.pendingErr) }
	if n, err := file.Write([]byte{}); n != 0 || err != nil { t.Fatalf("empty Write before deferred error = %d, %v; want 0, nil", n, err) }
	if !errors.Is(file.pendingErr, readErr) { t.Fatalf("empty Write consumed deferred error: %v", file.pendingErr) }
	if n, err := file.Read(one[:]); n != 0 || !errors.Is(err, readErr) { t.Fatalf("Read deferred error = %d, %v; want original error", n, err) }
	var published [2]byte
	if n, err := file.Read(published[:]); n != 2 || err != nil || string(published[:]) != "ne" {
		t.Fatalf("Read published prefix = %d, %q, %v; want ne", n, published[:n], err)
	}

	stream.flushErr = nil
	stream.flushLimit = 0
	if err := file.Flush(); err != nil { t.Fatalf("final Flush = %v", err) }
	if stream.flushes != 3 || len(stream.readable) != 0 || len(stream.staged) != 0 {
		t.Fatalf("after final Flush: flushes=%d readable=%q staged=%q; want 3 and empty buffers", stream.flushes, stream.readable, stream.staged)
	}
	if got := string(stream.readBytes); got != "oldnew!" { t.Fatalf("underlying read history = %q; want oldnew! exactly once", got) }
	if !file.eof || file.pendingErr != io.EOF || file.hasPending || file.IsClosed() {
		t.Fatalf("final state: eof=%v pendingErr=%v pending=%v closed=%v; want stable EOF and open", file.eof, file.pendingErr, file.hasPending, file.IsClosed())
	}
}

func TestReadWriteFileSharedRepeatedPartialFlushFailuresWithInterleavedWritesPreserveOrder(t *testing.T) {
	flushErr := errors.New("repeated shared partial publication failure")
	stream := &sharedFlushAppendStream{
		staged:     []byte("old"),
		flushErr:   flushErr,
		flushLimit: 1,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil { t.Fatal(err) }

	if err := file.Flush(); !errors.Is(err, flushErr) {
		t.Fatalf("first Flush = %v; want partial publication error", err)
	}
	if string(stream.readable) != "o" || string(stream.staged) != "ld" {
		t.Fatalf("after first partial Flush: readable=%q staged=%q; want o/ld", stream.readable, stream.staged)
	}
	if n, err := file.Write([]byte("!")); n != 1 || err != nil {
		t.Fatalf("first interleaved Write = %d, %v; want 1, nil", n, err)
	}
	if string(stream.staged) != "ld!" {
		t.Fatalf("staged bytes after first append = %q; want ld!", stream.staged)
	}

	if err := file.Flush(); !errors.Is(err, flushErr) {
		t.Fatalf("second Flush = %v; want partial publication error", err)
	}
	if string(stream.readable) != "ol" || string(stream.staged) != "d!" {
		t.Fatalf("after second partial Flush: readable=%q staged=%q; want ol/d!", stream.readable, stream.staged)
	}
	if n, err := file.Write([]byte("?")); n != 1 || err != nil {
		t.Fatalf("second interleaved Write = %d, %v; want 1, nil", n, err)
	}
	if string(stream.staged) != "d!?" {
		t.Fatalf("staged bytes after second append = %q; want d!?", stream.staged)
	}

	stream.flushErr = nil
	stream.flushLimit = 0
	if err := file.Flush(); err != nil { t.Fatalf("final Flush = %v; want nil", err) }
	if stream.flushes != 3 || len(stream.readable) != 0 || len(stream.staged) != 0 {
		t.Fatalf("after final Flush: flushes=%d readable=%q staged=%q; want 3 and empty buffers", stream.flushes, stream.readable, stream.staged)
	}
	if got := string(stream.readBytes); got != "old!?" {
		t.Fatalf("shared endpoint bytes drained = %q; want old!? exactly once and in order", got)
	}
	if !file.eof || file.pendingErr != io.EOF || !file.WasFlushedToEOF() || file.IsClosed() {
		t.Fatalf("final state: eof=%v pendingErr=%v flushedToEOF=%v closed=%v; want stable Flush EOF and open file", file.eof, file.pendingErr, file.WasFlushedToEOF(), file.IsClosed())
	}
	var one [1]byte
	if n, err := file.Read(one[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after final Flush = %d, %v; want stable EOF", n, err)
	}
}

func TestReadWriteFileSharedWriteAfterPartialFlushFailurePreservesPublishedOrder(t *testing.T) {
	flushErr := errors.New("shared partial publication failed")
	stream := &sharedFlushAppendStream{
		staged:     []byte("old"),
		flushErr:   flushErr,
		flushLimit: 1,
	}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	// The first Flush publishes only the prefix and fails. That prefix must
	// remain readable even though the suffix is still staged.
	if err := file.Flush(); !errors.Is(err, flushErr) {
		t.Fatalf("first Flush = %v; want partial publication error", err)
	}
	if string(stream.readable) != "o" || string(stream.staged) != "ld" {
		t.Fatalf("after partial Flush: readable=%q staged=%q; want o/ld", stream.readable, stream.staged)
	}
	if file.eof || file.pendingErr == io.EOF || file.IsClosed() {
		t.Fatalf("state after partial Flush: eof=%v pendingErr=%v closed=%v; want open non-EOF state",
			file.eof, file.pendingErr, file.IsClosed())
	}

	var data [3]byte
	if n, err := file.Read(data[:]); n != 1 || err != nil || string(data[:n]) != "o" {
		t.Fatalf("Read published prefix = %d, %q, %v; want 1, o, nil", n, data[:n], err)
	}
	if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after published prefix = %d, %v; want EOF", n, err)
	}

	// Append while the previous publication's suffix is still staged. A
	// successful retry must publish the old suffix before the new byte.
	if n, err := file.Write([]byte("!")); n != 1 || err != nil {
		t.Fatalf("Write after partial Flush = %d, %v; want 1, nil", n, err)
	}
	if file.eof || file.pendingErr == io.EOF {
		t.Fatalf("Write did not reopen shared input epoch: eof=%v pendingErr=%v", file.eof, file.pendingErr)
	}

	stream.flushErr = nil
	stream.flushLimit = 0
	if err := file.Flush(); err != nil {
		t.Fatalf("retry Flush after append = %v", err)
	}
	if stream.flushes != 2 || len(stream.readable) != 0 || len(stream.staged) != 0 {
		t.Fatalf("after retry: flushes=%d readable=%q staged=%q; want two flushes and empty buffers",
			stream.flushes, stream.readable, stream.staged)
	}
	if got := string(stream.readBytes); got != "old!" {
		t.Fatalf("shared endpoint bytes drained = %q; want old! exactly once and in order", got)
	}
	if !file.eof || file.pendingErr != io.EOF || !file.WasFlushedToEOF() || file.IsClosed() {
		t.Fatalf("final state: eof=%v pendingErr=%v flushedToEOF=%v closed=%v; want Flush EOF and open file",
			file.eof, file.pendingErr, file.WasFlushedToEOF(), file.IsClosed())
	}
	if n, err := file.Read(data[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after retry = %d, %v; want stable EOF", n, err)
	}
}


// sharedWriteTransientEmptyReadStream exposes appended bytes after a
// configurable zero-progress read, exercising pushback coalescing retries.
type sharedWriteTransientEmptyReadStream struct {
	data       []byte
	emptyReads int
	readErr    error
}

func (s *sharedWriteTransientEmptyReadStream) Read(p []byte) (int, error) {
	if s.emptyReads > 0 {
		s.emptyReads--
		return 0, nil
	}
	if len(s.data) == 0 {
		if s.readErr != nil {
			err := s.readErr
			s.readErr = nil
			return 0, err
		}
		return 0, io.EOF
	}
	n := copy(p, s.data)
	s.data = s.data[n:]
	if len(s.data) == 0 && s.readErr != nil {
		err := s.readErr
		s.readErr = nil
		return n, err
	}
	if len(s.data) == 0 {
		return n, io.EOF
	}
	return n, nil
}

func (s *sharedWriteTransientEmptyReadStream) Write(p []byte) (int, error) {
	s.data = append(s.data, p...)
	return len(p), nil
}

func TestReadWriteFileSharedPushbackCoalescingSurvivesTransientEmptyRead(t *testing.T) {
	stream := &sharedWriteTransientEmptyReadStream{data: []byte("old")}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var initial [3]byte
	if n, err := file.Read(initial[:]); n != 3 || err != nil || string(initial[:]) != "old" {
		t.Fatalf("initial data+EOF Read = %d, %q, %v; want 3, old, nil", n, initial[:], err)
	}
	if !file.HasDeferredDataEOF() {
		t.Fatal("initial Read did not defer the data-bearing EOF")
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte before append = %v", err)
	}
	if n, err := file.Write([]byte("new")); n != 3 || err != nil {
		t.Fatalf("shared Write after EOF = %d, %v; want 3, nil", n, err)
	}
	stream.emptyReads = 1
	if !file.hasPending || !file.coalescePending || file.eof || file.pendingErr != nil {
		t.Fatalf("state after append: pending=%v coalesce=%v eof=%v pendingErr=%v; want retained pushback, coalescing permission, reopened input",
			file.hasPending, file.coalescePending, file.eof, file.pendingErr)
	}

	var combined [4]byte
	if n, err := file.Read(combined[:]); n != 1 || err != nil || string(combined[:1]) != "d" {
		t.Fatalf("Read across transient empty result = %d, %q, %v; want pushed-back d only", n, combined[:n], err)
	}
	if !file.coalescePending {
		t.Fatal("zero-progress underlying Read cleared shared pushback coalescing permission")
	}
	if n, err := file.Read(combined[:]); n != 3 || err != nil || string(combined[:3]) != "new" {
		t.Fatalf("Read appended bytes after retry = %d, %q, %v; want new exactly once", n, combined[:n], err)
	}
	if file.coalescePending || len(stream.data) != 0 {
		t.Fatalf("final state: coalesce=%v remaining endpoint data=%q; want cleared and empty", file.coalescePending, stream.data)
	}
	if n, err := file.Read(combined[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after appended data = %d, %v; want EOF", n, err)
	}
}

// TestReadWriteFileSharedPushbackCoalescingDefersReadError verifies that a
// transient empty read does not lose a later data-bearing non-EOF error.
func TestReadWriteFileSharedPushbackCoalescingDefersReadError(t *testing.T) {
	readErr := errors.New("shared coalesced read failed after data")
	stream := &sharedWriteTransientEmptyReadStream{data: []byte("old")}
	file, err := NewFile(stream, stream, nil, FileReadWrite)
	if err != nil {
		t.Fatal(err)
	}

	var initial [3]byte
	if n, err := file.Read(initial[:]); n != 3 || err != nil || string(initial[:]) != "old" {
		t.Fatalf("initial data+EOF Read = %d, %q, %v; want 3, old, nil", n, initial[:], err)
	}
	if err := file.UnreadByte(); err != nil {
		t.Fatalf("UnreadByte before append = %v", err)
	}
	if n, err := file.Write([]byte("new")); n != 3 || err != nil {
		t.Fatalf("shared Write after EOF = %d, %v; want 3, nil", n, err)
	}

	stream.emptyReads = 1
	stream.readErr = readErr
	var combined [4]byte
	if n, err := file.Read(combined[:]); n != 1 || err != nil || combined[0] != 'd' {
		t.Fatalf("Read through transient empty result = %d, %q, %v; want pushed-back d only", n, combined[:n], err)
	}
	if !file.coalescePending {
		t.Fatal("transient empty read cleared coalescing permission")
	}

	if n, err := file.Read(combined[:]); n != 3 || err != nil || string(combined[:3]) != "new" {
		t.Fatalf("coalesced data+error Read = %d, %q, %v; want new with deferred error", n, combined[:n], err)
	}
	if file.coalescePending || file.pendingErr != readErr || len(stream.data) != 0 {
		t.Fatalf("state after data-bearing error: coalesce=%v pendingErr=%v remaining=%q; want cleared, deferred original error, empty endpoint",
			file.coalescePending, file.pendingErr, stream.data)
	}
	if n, err := file.Read(combined[:]); n != 0 || !errors.Is(err, readErr) {
		t.Fatalf("deferred coalesced read error = %d, %v; want original error", n, err)
	}
	if n, err := file.Read(combined[:]); n != 0 || err != io.EOF {
		t.Fatalf("Read after deferred error = %d, %v; want EOF", n, err)
	}
}

