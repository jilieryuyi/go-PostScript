package object

import (
	"strings"
	"testing"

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
	root := parser.Node{Kind: parser.ArrayNode, Children: children}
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
