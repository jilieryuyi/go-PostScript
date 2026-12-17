package parser

import (
	"testing"

	"github.com/jilieryuyi/go-PostScript/lexer"
)

func parseSource(t *testing.T, source string) *Program {
	t.Helper()
	tokens, err := lexer.New([]byte(source)).All()
	if err != nil { t.Fatal(err) }
	program, err := New(tokens).Parse()
	if err != nil { t.Fatal(err) }
	return program
}

func TestParseTopLevelAndComposites(t *testing.T) {
	program := parseSource(t, "10 /x [1 2] { add } << /a 1 /b [2] >>")
	if len(program.Nodes) != 4 { t.Fatalf("got %d top-level nodes", len(program.Nodes)) }
	if program.Nodes[2].Kind != ProcedureNode { t.Fatalf("third node kind = %v", program.Nodes[2].Kind) }
	if program.Nodes[3].Kind != DictionaryNode { t.Fatalf("fourth node kind = %v", program.Nodes[3].Kind) }
	if len(program.Nodes[3].Children) != 4 { t.Fatalf("dictionary children = %d", len(program.Nodes[3].Children)) }
}

func TestParseNestedComposites(t *testing.T) {
	program := parseSource(t, "[{ << /key [1] >> }]")
	array := program.Nodes[0]
	if array.Kind != ArrayNode || len(array.Children) != 1 { t.Fatalf("unexpected array: %#v", array) }
	if array.Children[0].Kind != ProcedureNode { t.Fatalf("nested node = %v", array.Children[0].Kind) }
}

func TestParseRejectsMalformedComposites(t *testing.T) {
	for _, source := range []string{"[1 2", "{ 1 ] }", "<< /a >>", "1 ]"} {
		tokens, err := lexer.New([]byte(source)).All()
		if err != nil { t.Fatalf("lexer failed for %q: %v", source, err) }
		if _, err := New(tokens).Parse(); err == nil { t.Errorf("expected parse error for %q", source) }
	}
}

func TestParseNestingLimit(t *testing.T) {
	tokens, err := lexer.New([]byte("[[[1]]]")).All()
	if err != nil { t.Fatal(err) }
	if _, err := NewWithMaxDepth(tokens, 2).Parse(); err == nil { t.Fatal("expected nesting depth error") }
	if _, err := NewWithMaxDepth(tokens, 3).Parse(); err != nil { t.Fatalf("depth 3 should parse: %v", err) }
}

func TestParseEmptyProgram(t *testing.T) {
	program := parseSource(t, "% only a comment")
	if len(program.Nodes) != 0 { t.Fatalf("got %d nodes", len(program.Nodes)) }
}
