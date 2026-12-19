package parser

import (
	"encoding/binary"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"sync"
	"testing"

	"github.com/jilieryuyi/go-PostScript/lexer"
)

func parseSource(t *testing.T, source string) *Program {
	t.Helper()
	tokens, err := lexer.New([]byte(source)).All()
	if err != nil {
		t.Fatal(err)
	}
	program, err := New(tokens).Parse()
	if err != nil {
		t.Fatal(err)
	}
	return program
}

func TestParseTopLevelAndComposites(t *testing.T) {
	program := parseSource(t, "10 /x [1 2] { add } << /a 1 /b [2] >>")
	if len(program.Nodes) != 5 {
		t.Fatalf("got %d top-level nodes", len(program.Nodes))
	}
	if program.Nodes[3].Kind != ProcedureNode {
		t.Fatalf("fourth node kind = %v", program.Nodes[3].Kind)
	}
	if !program.Nodes[3].Executable {
		t.Error("procedure node must be executable")
	}
	if program.Nodes[2].Executable {
		t.Error("bracket array node must be literal")
	}
	if program.Nodes[4].Kind != DictionaryNode {
		t.Fatalf("fifth node kind = %v", program.Nodes[4].Kind)
	}
	if program.Nodes[4].Executable {
		t.Error("dictionary node must be literal")
	}
	if len(program.Nodes[4].Children) != 4 {
		t.Fatalf("dictionary children = %d", len(program.Nodes[4].Children))
	}
}

func TestParseNestedComposites(t *testing.T) {
	program := parseSource(t, "[{ << /key [1] >> }]")
	array := program.Nodes[0]
	if array.Kind != ArrayNode || len(array.Children) != 1 {
		t.Fatalf("unexpected array: %#v", array)
	}
	if array.Children[0].Kind != ProcedureNode {
		t.Fatalf("nested node = %v", array.Children[0].Kind)
	}
}

func TestParseRejectsMalformedComposites(t *testing.T) {
	for _, source := range []string{"[1 2", "{ 1 ] }", "1 ]"} {
		tokens, err := lexer.New([]byte(source)).All()
		if err != nil {
			t.Fatalf("lexer failed for %q: %v", source, err)
		}
		if _, err := New(tokens).Parse(); err == nil {
			t.Errorf("expected parse error for %q", source)
		}
	}
}

func TestParseNestingLimit(t *testing.T) {
	tokens, err := lexer.New([]byte("[[[1]]]")).All()
	if err != nil {
		t.Fatal(err)
	}
	_, err = NewWithMaxDepth(tokens, 2).Parse()
	syntaxErr, ok := err.(*SyntaxError)
	if !ok {
		t.Fatalf("depth 2 error = %#v, want *SyntaxError", err)
	}
	if syntaxErr.Message != "maximum composite nesting depth exceeded" {
		t.Errorf("depth 2 message = %q, want maximum composite nesting depth exceeded", syntaxErr.Message)
	}
	if syntaxErr.Position != tokens[2].Start {
		t.Errorf("depth 2 position = %+v, want third opener %+v", syntaxErr.Position, tokens[2].Start)
	}
	if _, err := NewWithMaxDepth(tokens, 3).Parse(); err != nil {
		t.Fatalf("depth 3 should parse: %v", err)
	}
}

func TestParseEmptyProgram(t *testing.T) {
	program := parseSource(t, "% only a comment")
	if len(program.Nodes) != 0 {
		t.Fatalf("got %d nodes", len(program.Nodes))
	}
}

func TestParseRejectsMalformedAtomPayloads(t *testing.T) {
	position := lexer.Position{Offset: 12, Line: 2, Column: 4}
	tests := []struct {
		name        string
		kind        lexer.Kind
		value       any
		wantMessage string
	}{
		{name: "integer wrong type", kind: lexer.Integer, value: "7", wantMessage: "invalid integer token payload: string"},
		{name: "integer nil", kind: lexer.Integer, value: nil, wantMessage: "invalid integer token payload: <nil>"},
		{name: "real wrong type", kind: lexer.Real, value: int64(7), wantMessage: "invalid real token payload: int64"},
		{name: "real nil", kind: lexer.Real, value: nil, wantMessage: "invalid real token payload: <nil>"},
		{name: "name wrong type", kind: lexer.Name, value: int64(7), wantMessage: "invalid Name token payload: int64"},
		{name: "literal name wrong type", kind: lexer.LiteralName, value: int64(7), wantMessage: "invalid LiteralName token payload: int64"},
		{name: "immediately evaluated name wrong type", kind: lexer.ImmediatelyEvaluatedName, value: int64(7), wantMessage: "invalid ImmediatelyEvaluatedName token payload: int64"},
		{name: "string wrong type", kind: lexer.String, value: []byte("text"), wantMessage: "invalid String token payload: []uint8"},
		{name: "boolean wrong type", kind: lexer.Boolean, value: "true", wantMessage: "invalid boolean token payload: string"},
		{name: "encoded system name wrong type", kind: lexer.EncodedName, value: "name", wantMessage: "invalid encoded system-name payload: string"},
		{name: "null non-nil", kind: lexer.Null, value: false, wantMessage: "invalid Null token payload: bool"},
		{name: "mark non-nil", kind: lexer.Mark, value: int64(1), wantMessage: "invalid Mark token payload: int64"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := []lexer.Token{
				{Kind: lexer.Integer, Value: int64(5), Start: lexer.Position{Offset: 0, Line: 1, Column: 1}},
				{Kind: tt.kind, Value: tt.value, Start: position},
				{Kind: lexer.EOF, Start: position},
			}
			p := New(tokens)
			program, err := p.Parse()
			if program != nil {
				t.Fatalf("program = %#v, want nil for malformed atom", program)
			}
			syntaxErr, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("error type = %T (%v), want *SyntaxError", err, err)
			}
			if syntaxErr.Position != position {
				t.Errorf("error position = %+v, want %+v", syntaxErr.Position, position)
			}
			if syntaxErr.Message != tt.wantMessage {
				t.Errorf("error message = %q, want %q", syntaxErr.Message, tt.wantMessage)
			}
			if p.pos != 1 {
				t.Errorf("parser cursor after malformed atom = %d, want failing token index 1", p.pos)
			}
			_, repeatedErr := p.Parse()
			if repeatedErr != err {
				t.Errorf("repeated Parse error = %v (%p), want cached error %v (%p)", repeatedErr, repeatedErr, err, err)
			}
			if p.pos != 1 {
				t.Errorf("parser cursor after cached malformed-atom error = %d, want 1", p.pos)
			}
		})
	}
}

func TestParseRejectsIllegalToken(t *testing.T) {
	tokens := []lexer.Token{
		{Kind: lexer.Illegal, Start: lexer.Position{Line: 1, Column: 1}},
		{Kind: lexer.EOF, Start: lexer.Position{Line: 1, Column: 2}},
	}
	if _, err := New(tokens).Parse(); err == nil {
		t.Fatal("expected illegal token error")
	}
}

func TestParseTokenStreamBoundaries(t *testing.T) {
	tests := []struct {
		name        string
		tokens      []lexer.Token
		wantMessage string
		wantPos     int
	}{
		{name: "empty stream", wantMessage: "token stream is missing EOF"},
		{name: "missing EOF", tokens: []lexer.Token{{Kind: lexer.Integer}}, wantMessage: "token stream is missing EOF", wantPos: 1},
		{name: "tokens after EOF", tokens: []lexer.Token{{Kind: lexer.EOF}, {Kind: lexer.Integer}}, wantMessage: "tokens found after EOF", wantPos: 1},
		{name: "array without EOF", tokens: []lexer.Token{{Kind: lexer.ArrayStart}}, wantMessage: "unterminated composite; expected ArrayEnd"},
		{name: "procedure without EOF", tokens: []lexer.Token{{Kind: lexer.ProcedureStart}}, wantMessage: "unterminated composite; expected ProcedureEnd"},
		{name: "dictionary without EOF", tokens: []lexer.Token{{Kind: lexer.DictionaryStart}}, wantMessage: "unterminated dictionary; expected >>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := New(tt.tokens)
			_, err := p.Parse()
			syntaxErr, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("error = %#v, want *SyntaxError", err)
			}
			if p.pos != tt.wantPos {
				t.Errorf("parser cursor = %d, want %d", p.pos, tt.wantPos)
			}
			if syntaxErr.Message != tt.wantMessage {
				t.Errorf("message = %q, want %q", syntaxErr.Message, tt.wantMessage)
			}
			if syntaxErr.Position != (lexer.Position{}) {
				t.Errorf("position = %+v, want zero position", syntaxErr.Position)
			}
		})
	}
}


func TestParseTopLevelFailureKeepsCursorAndCachedErrorStable(t *testing.T) {
	tokens := []lexer.Token{
		{Kind: lexer.Integer, Value: int64(17), Start: lexer.Position{Offset: 0, Line: 1, Column: 1}},
		{Kind: lexer.Illegal, Start: lexer.Position{Offset: 3, Line: 1, Column: 4}},
		{Kind: lexer.EOF, Start: lexer.Position{Offset: 4, Line: 1, Column: 5}},
	}
	p := New(tokens)
	firstProgram, firstErr := p.Parse()
	if firstProgram != nil {
		t.Fatalf("first Parse() program = %#v, want nil on top-level failure", firstProgram)
	}
	firstSyntaxErr, ok := firstErr.(*SyntaxError)
	if !ok {
		t.Fatalf("first Parse() error = %T (%v), want *SyntaxError", firstErr, firstErr)
	}
	if firstSyntaxErr.Message != "illegal token" || firstSyntaxErr.Position != tokens[1].Start {
		t.Errorf("first error = %+v, want illegal token at %+v", firstSyntaxErr, tokens[1].Start)
	}
	if p.pos != 1 {
		t.Fatalf("cursor after top-level failure = %d, want 1 (the failing token)", p.pos)
	}

	secondProgram, secondErr := p.Parse()
	if secondProgram != nil {
		t.Fatalf("second Parse() program = %#v, want cached nil result", secondProgram)
	}
	if secondErr != firstErr {
		t.Fatalf("second Parse() error = %v (%p), want cached error %v (%p)", secondErr, secondErr, firstErr, firstErr)
	}
	if p.pos != 1 {
		t.Errorf("cursor after cached failure = %d, want unchanged 1", p.pos)
	}
}

func TestParseMismatchedAndUnterminatedDelimiters(t *testing.T) {
	tests := []string{
		"[1 }",
		"[1 >>",
		"{1 ]",
		"{1 >>",
		"<< /a 1 ] >>",
		"<< /a 1 } >>",
		"[1",
		"{1",
		"<< /a 1",
	}
	for _, source := range tests {
		t.Run(source, func(t *testing.T) {
			tokens, err := lexer.New([]byte(source)).All()
			if err != nil {
				t.Fatalf("lex %q: %v", source, err)
			}
			if _, err := New(tokens).Parse(); err == nil {
				t.Fatalf("expected parse error for %q", source)
			}
		})
	}
}

func TestParseEmptyAndValidDictionaries(t *testing.T) {
	for _, source := range []string{"[]", "{}", "<<>>", "<< /key 1 >>"} {
		t.Run(source, func(t *testing.T) {
			program := parseSource(t, source)
			if len(program.Nodes) != 1 {
				t.Fatalf("got %d top-level nodes", len(program.Nodes))
			}
		})
	}
}

func TestParseDefaultDepthForNonPositiveLimit(t *testing.T) {
	tokens, err := lexer.New([]byte("[1]")).All()
	if err != nil {
		t.Fatal(err)
	}
	for _, limit := range []int{0, -1, -256} {
		if _, err := NewWithMaxDepth(tokens, limit).Parse(); err != nil {
			t.Errorf("limit %d should select default depth: %v", limit, err)
		}
	}
}

func TestParseObjectWithoutTokens(t *testing.T) {
	if _, err := (&Parser{}).parseObject(); err == nil {
		t.Fatal("expected empty token stream error")
	}
	if _, err := (*Parser)(nil).parseObject(); err == nil {
		t.Fatal("expected nil parser error")
	} else if syntaxErr, ok := err.(*SyntaxError); !ok || syntaxErr.Message != "nil parser" {
		t.Fatalf("nil parser error = %#v, want nil parser SyntaxError", err)
	}
	if _, err := (*Parser)(nil).parse(); err == nil {
		t.Fatal("expected nil parser traversal error")
	} else if syntaxErr, ok := err.(*SyntaxError); !ok || syntaxErr.Message != "nil parser" {
		t.Fatalf("nil parser traversal error = %#v, want nil parser SyntaxError", err)
	}
}

func TestParseUnexpectedClosingDelimiters(t *testing.T) {
	for _, kind := range []lexer.Kind{lexer.ArrayEnd, lexer.ProcedureEnd, lexer.DictionaryEnd, lexer.EOF} {
		p := New([]lexer.Token{{Kind: kind}, {Kind: lexer.EOF}})
		if _, err := p.parseObject(); err == nil {
			t.Errorf("expected parseObject error for token kind %v", kind)
		}
	}
}

func TestCompositeDepthRestoredAfterDirectParse(t *testing.T) {
	tests := []struct {
		name string
		kind NodeKind
		closing lexer.Kind
		tokens []lexer.Token
		wantErr bool
	}{
		{name: "array success", kind: ArrayNode, closing: lexer.ArrayEnd, tokens: []lexer.Token{{Kind: lexer.ArrayStart}, {Kind: lexer.ArrayEnd}}},
		{name: "array mismatch", kind: ArrayNode, closing: lexer.ArrayEnd, tokens: []lexer.Token{{Kind: lexer.ArrayStart}, {Kind: lexer.ProcedureEnd}}, wantErr: true},
		{name: "array unterminated", kind: ArrayNode, closing: lexer.ArrayEnd, tokens: []lexer.Token{{Kind: lexer.ArrayStart}, {Kind: lexer.EOF}}, wantErr: true},
		{name: "dictionary success", kind: DictionaryNode, tokens: []lexer.Token{{Kind: lexer.DictionaryStart}, {Kind: lexer.DictionaryEnd}}},
		{name: "dictionary mismatch", kind: DictionaryNode, tokens: []lexer.Token{{Kind: lexer.DictionaryStart}, {Kind: lexer.ArrayEnd}}, wantErr: true},
		{name: "dictionary unterminated", kind: DictionaryNode, tokens: []lexer.Token{{Kind: lexer.DictionaryStart}, {Kind: lexer.EOF}}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := New(tt.tokens)
			if tt.kind == DictionaryNode {
				_, err := p.parseDictionary()
				if (err != nil) != tt.wantErr {
					t.Fatalf("parseDictionary error = %v, wantErr %v", err, tt.wantErr)
				}
			} else {
				_, err := p.parseComposite(tt.kind, tt.closing)
				if (err != nil) != tt.wantErr {
					t.Fatalf("parseComposite error = %v, wantErr %v", err, tt.wantErr)
				}
			}
			if p.depth != 0 {
				t.Fatalf("depth after parse = %d, want 0", p.depth)
			}
		})
	}
}

func TestParseSiblingCompositesReuseDepthBudget(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Objects: []lexer.BinaryObject{
			{Type: 1, Value: int64(9)},
		},
	}
	tokens := []lexer.Token{
		{Kind: lexer.ArrayStart},
		{Kind: lexer.Integer, Value: int64(1)},
		{Kind: lexer.ArrayEnd},
		{Kind: lexer.ProcedureStart},
		{Kind: lexer.Integer, Value: int64(2)},
		{Kind: lexer.ProcedureEnd},
		{Kind: lexer.DictionaryStart},
		{Kind: lexer.LiteralName, Value: "key"},
		{Kind: lexer.Integer, Value: int64(3)},
		{Kind: lexer.DictionaryEnd},
		{Kind: lexer.BinaryObjectSequence, Value: seq},
		{Kind: lexer.HomogeneousNumberArray, Value: []any{int64(4), float64(5)}},
		{Kind: lexer.EOF},
	}

	program, err := NewWithMaxDepth(tokens, 1).Parse()
	if err != nil {
		t.Fatalf("independent top-level composites should each fit depth 1: %v", err)
	}
	if len(program.Nodes) != 5 {
		t.Fatalf("top-level node count = %d, want 5", len(program.Nodes))
	}
	wantKinds := []NodeKind{ArrayNode, ProcedureNode, DictionaryNode, ArrayNode, ArrayNode}
	for i, want := range wantKinds {
		if program.Nodes[i].Kind != want {
			t.Errorf("node %d kind = %v, want %v", i, program.Nodes[i].Kind, want)
		}
	}
}

func TestParseCompositeDepthBoundary(t *testing.T) {
	tokens, err := lexer.New([]byte("[{}]")).All()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := NewWithMaxDepth(tokens, 1).Parse(); err == nil {
		t.Fatal("expected nested composite to exceed depth one")
	}
	if _, err := NewWithMaxDepth(tokens, 2).Parse(); err != nil {
		t.Fatalf("depth two should accept nested composites: %v", err)
	}
}

func TestParseMixedCompositeIllegalTokenBeforeEOFUnwindsAndCachesError(t *testing.T) {
	position := func(offset int) lexer.Position {
		return lexer.Position{Offset: offset, Line: 1, Column: offset + 1}
	}
	tokens := []lexer.Token{
		{Kind: lexer.ArrayStart, Start: position(0), End: position(1)},
		{Kind: lexer.ProcedureStart, Start: position(1), End: position(2)},
		{Kind: lexer.DictionaryStart, Start: position(2), End: position(4)},
		{Kind: lexer.LiteralName, Text: "/k", Value: "k", Start: position(5), End: position(7)},
		{Kind: lexer.ArrayStart, Start: position(8), End: position(9)},
		{Kind: lexer.Integer, Text: "1", Value: int64(1), Start: position(9), End: position(10)},
		{Kind: lexer.Illegal, Text: "@", Start: position(11), End: position(12)},
		{Kind: lexer.EOF, Start: position(12), End: position(12)},
	}
	p := NewWithMaxDepth(tokens, 8)
	program, firstErr := p.Parse()
	if program != nil {
		t.Fatalf("program = %#v, want nil", program)
	}
	syntaxErr, ok := firstErr.(*SyntaxError)
	if !ok {
		t.Fatalf("error type = %T (%v), want *SyntaxError", firstErr, firstErr)
	}
	if syntaxErr.Message != "illegal token" {
		t.Errorf("error message = %q, want illegal token", syntaxErr.Message)
	}
	if syntaxErr.Position != tokens[6].Start {
		t.Errorf("error position = %+v, want illegal token start %+v", syntaxErr.Position, tokens[6].Start)
	}
	if p.pos != 0 {
		t.Errorf("cursor after nested illegal token = %d, want outer Array start 0", p.pos)
	}
	if p.depth != 0 {
		t.Errorf("depth after nested illegal token = %d, want 0", p.depth)
	}

	secondProgram, secondErr := p.Parse()
	if secondProgram != nil {
		t.Errorf("repeated Parse program = %#v, want nil", secondProgram)
	}
	if secondErr != firstErr {
		t.Errorf("repeated Parse error = %v, want cached error %v", secondErr, firstErr)
	}
	if p.pos != 0 || p.depth != 0 {
		t.Errorf("state after cached illegal-token failure: cursor=%d depth=%d, want 0/0", p.pos, p.depth)
	}
}

func TestParseMixedCompositeEOFUnwindsAndCachesError(t *testing.T) {
	source := "[{<< /key [1"
	tokensWithEOF, err := lexer.New([]byte(source)).All()
	if err != nil {
		t.Fatalf("lex source: %v", err)
	}
	if len(tokensWithEOF) < 2 || tokensWithEOF[len(tokensWithEOF)-1].Kind != lexer.EOF {
		t.Fatal("lexer output does not end with EOF")
	}

	tests := []struct {
		name   string
		tokens []lexer.Token
		want   lexer.Position
	}{
		{
			name:   "explicit EOF token",
			tokens: tokensWithEOF,
			want:   tokensWithEOF[len(tokensWithEOF)-1].Start,
		},
		{
			name:   "token stream ends without EOF",
			tokens: tokensWithEOF[:len(tokensWithEOF)-1],
			want:   tokensWithEOF[len(tokensWithEOF)-2].End,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NewWithMaxDepth(tt.tokens, 8)
			program, firstErr := p.Parse()
			if program != nil {
				t.Fatalf("program = %#v, want nil", program)
			}
			syntaxErr, ok := firstErr.(*SyntaxError)
			if !ok {
				t.Fatalf("error type = %T (%v), want *SyntaxError", firstErr, firstErr)
			}
			if syntaxErr.Position != tt.want {
				t.Errorf("error position = %+v, want stream end %+v", syntaxErr.Position, tt.want)
			}
			if syntaxErr.Message != "unterminated composite; expected ArrayEnd" {
				t.Errorf("error message = %q", syntaxErr.Message)
			}
			if p.pos != 0 {
				t.Errorf("cursor after mixed EOF failure = %d, want top-level start 0", p.pos)
			}
			if p.depth != 0 {
				t.Errorf("depth after mixed EOF failure = %d, want 0", p.depth)
			}

			secondProgram, secondErr := p.Parse()
			if secondProgram != nil {
				t.Errorf("repeated Parse program = %#v, want nil", secondProgram)
			}
			if secondErr != firstErr {
				t.Errorf("repeated Parse error = %v, want cached error %v", secondErr, firstErr)
			}
			if p.pos != 0 || p.depth != 0 {
				t.Errorf("state after cached EOF failure: cursor=%d depth=%d, want 0/0", p.pos, p.depth)
			}
		})
	}
}

func TestParseMixedCompositeFailureRollsBackAndCachesError(t *testing.T) {
	source := "[{<< /key [1 } >> }]"
	tokens, err := lexer.New([]byte(source)).All()
	if err != nil {
		t.Fatalf("lex source: %v", err)
	}
	var failure lexer.Token
	for _, tok := range tokens {
		if tok.Kind == lexer.ProcedureEnd {
			failure = tok
			break
		}
	}
	if failure.Kind != lexer.ProcedureEnd {
		t.Fatal("fixture has no mismatched procedure end")
	}

	p := NewWithMaxDepth(tokens, 4)
	program, firstErr := p.Parse()
	if program != nil {
		t.Fatalf("program = %#v, want nil", program)
	}
	syntaxErr, ok := firstErr.(*SyntaxError)
	if !ok {
		t.Fatalf("error type = %T (%v), want *SyntaxError", firstErr, firstErr)
	}
	if syntaxErr.Position != failure.Start {
		t.Errorf("error position = %+v, want mismatched delimiter %+v", syntaxErr.Position, failure.Start)
	}
	if syntaxErr.Message != "mismatched closing delimiter ProcedureEnd" {
		t.Errorf("error message = %q", syntaxErr.Message)
	}
	if p.pos != 0 {
		t.Errorf("cursor after mixed composite failure = %d, want top-level array start 0", p.pos)
	}
	if p.depth != 0 {
		t.Errorf("depth after mixed composite failure = %d, want 0", p.depth)
	}

	secondProgram, secondErr := p.Parse()
	if secondProgram != nil {
		t.Errorf("repeated Parse program = %#v, want nil", secondProgram)
	}
	if secondErr != firstErr {
		t.Errorf("repeated Parse error = %v, want cached error %v", secondErr, firstErr)
	}
	if p.pos != 0 || p.depth != 0 {
		t.Errorf("state after cached failure: cursor=%d depth=%d, want 0/0", p.pos, p.depth)
	}
}

func TestParseNestedDictionaryFailureRollsBackAndCachesError(t *testing.T) {
	source := "<< /outer << /inner 1 ] >> >>"
	tokens, err := lexer.New([]byte(source)).All()
	if err != nil { t.Fatalf("lex source: %v", err) }
	var failure lexer.Token
	for _, tok := range tokens { if tok.Kind == lexer.ArrayEnd { failure = tok; break } }
	if failure.Kind != lexer.ArrayEnd { t.Fatal("fixture has no mismatched array end") }
	p := New(tokens)
	program, firstErr := p.Parse()
	if program != nil { t.Fatalf("program = %#v, want nil", program) }
	syntaxErr, ok := firstErr.(*SyntaxError)
	if !ok { t.Fatalf("error type = %T (%v), want *SyntaxError", firstErr, firstErr) }
	if syntaxErr.Position != failure.Start { t.Errorf("error position = %+v, want mismatched delimiter %+v", syntaxErr.Position, failure.Start) }
	if syntaxErr.Message != "mismatched closing delimiter ArrayEnd" { t.Errorf("error message = %q", syntaxErr.Message) }
	if p.pos != 0 { t.Errorf("cursor after nested dictionary failure = %d, want outer dictionary start 0", p.pos) }
	secondProgram, secondErr := p.Parse()
	if secondProgram != nil { t.Errorf("repeated Parse program = %#v, want nil", secondProgram) }
	if secondErr != firstErr { t.Errorf("repeated Parse error = %v, want cached error %v", secondErr, firstErr) }
	if p.pos != 0 { t.Errorf("cursor after cached failure = %d, want 0", p.pos) }
}

func TestParseDictionaryPreservesOperandSequence(t *testing.T) {
	tests := []struct {
		name string
		source string
		wantKinds []NodeKind
	}{
		{
			name: "odd operand count",
			source: "<< /key >>",
			wantKinds: []NodeKind{AtomNode},
		},
		{
			name: "non-name key and composite operand",
			source: "<< 7 (not-a-name) [1] >>",
			wantKinds: []NodeKind{AtomNode, AtomNode, ArrayNode},
		},
		{
			name: "multiple unpaired operands",
			source: "<< /a 1 /b >>",
			wantKinds: []NodeKind{AtomNode, AtomNode, AtomNode},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := lexer.New([]byte(tt.source)).All()
			if err != nil {
				t.Fatalf("lex %q: %v", tt.source, err)
			}
			program, err := New(tokens).Parse()
			if err != nil {
				t.Fatalf("structural parsing must preserve operands for runtime validation: %v", err)
			}
			if len(program.Nodes) != 1 || program.Nodes[0].Kind != DictionaryNode {
				t.Fatalf("unexpected program: %#v", program)
			}
			children := program.Nodes[0].Children
			if len(children) != len(tt.wantKinds) {
				t.Fatalf("dictionary operand count = %d, want %d", len(children), len(tt.wantKinds))
			}
			for i, want := range tt.wantKinds {
				if children[i].Kind != want {
					t.Errorf("operand %d kind = %v, want %v", i, children[i].Kind, want)
				}
			}
		})
	}
}

func TestParseRejectsUnknownTokenKind(t *testing.T) {
	tokens := []lexer.Token{
		{Kind: lexer.Kind(255), Start: lexer.Position{Line: 2, Column: 4}},
		{Kind: lexer.EOF},
	}
	if _, err := New(tokens).Parse(); err == nil {
		t.Fatal("expected unknown token kind error")
	}
}

func TestParseAllAtomKinds(t *testing.T) {
	source := `12 1.5 executable /literal //early / (text) /a#20b (a\nb)`
	program := parseSource(t, source)
	if len(program.Nodes) != 9 {
		t.Fatalf("got %d atoms, want 9", len(program.Nodes))
	}
	for i, node := range program.Nodes {
		if node.Kind != AtomNode {
			t.Errorf("node %d kind = %v, want AtomNode", i, node.Kind)
		}
	}
	wantKinds := []lexer.Kind{lexer.Integer, lexer.Real, lexer.Name, lexer.LiteralName, lexer.ImmediatelyEvaluatedName, lexer.LiteralName, lexer.String, lexer.LiteralName, lexer.String}
	wantText := []string{"12", "1.5", "executable", "/literal", "//early", "/", "(text)", "/a#20b", `(a\nb)`}
	wantValues := []any{int64(12), float64(1.5), "executable", "literal", "early", "", "text", "a b", "a\nb"}
	wantExecutable := []bool{false, false, true, false, false, false, false, false, false}
	for i, node := range program.Nodes {
		if node.Token.Kind != wantKinds[i] {
			t.Errorf("atom %d token kind = %v, want %v", i, node.Token.Kind, wantKinds[i])
		}
		if node.Token.Text != wantText[i] {
			t.Errorf("atom %d token text = %q, want source spelling %q", i, node.Token.Text, wantText[i])
		}
		if node.Token.Value != wantValues[i] {
			t.Errorf("atom %d token value = %#v, want decoded value %#v", i, node.Token.Value, wantValues[i])
		}
		if node.Token.Start.Offset < 0 || node.Token.End.Offset > len(source) || node.Token.Start.Offset > node.Token.End.Offset {
			t.Errorf("atom %d has invalid source span: %+v..%+v", i, node.Token.Start, node.Token.End)
		} else if got := source[node.Token.Start.Offset:node.Token.End.Offset]; got != node.Token.Text {
			t.Errorf("atom %d source slice = %q, token text = %q", i, got, node.Token.Text)
		}
		if node.Executable != wantExecutable[i] {
			t.Errorf("atom %d executable = %v, want %v", i, node.Executable, wantExecutable[i])
		}
	}
}

func TestParsePreservesAtomSourcePositions(t *testing.T) {
	start := lexer.Position{Offset: 31, Line: 4, Column: 8}
	end := lexer.Position{Offset: 37, Line: 4, Column: 14}
	tokens := []lexer.Token{
		{Kind: lexer.Name, Text: "sample", Value: "sample", Start: start, End: end},
		{Kind: lexer.EOF, Start: end, End: end},
	}
	program, err := New(tokens).Parse()
	if err != nil {
		t.Fatal(err)
	}
	if len(program.Nodes) != 1 {
		t.Fatalf("node count = %d, want 1", len(program.Nodes))
	}
	got := program.Nodes[0].Token
	if got.Start != start {
		t.Errorf("token Start = %+v, want %+v", got.Start, start)
	}
	if got.End != end {
		t.Errorf("token End = %+v, want %+v", got.End, end)
	}
	if got.Text != "sample" || got.Value != "sample" {
		t.Errorf("token source/value = (%q, %#v), want (sample, sample)", got.Text, got.Value)
	}
}

func TestParseAtomPositionErrorUsesStartAndKeepsCursor(t *testing.T) {
	start := lexer.Position{Offset: 19, Line: 3, Column: 5}
	end := lexer.Position{Offset: 25, Line: 3, Column: 11}
	tokens := []lexer.Token{
		{Kind: lexer.Integer, Text: "1", Value: int64(1)},
		{Kind: lexer.Real, Text: "bad", Value: "not-real", Start: start, End: end},
		{Kind: lexer.EOF},
	}
	p := New(tokens)
	program, err := p.Parse()
	if program != nil {
		t.Fatalf("program = %#v, want nil", program)
	}
	syntaxErr, ok := err.(*SyntaxError)
	if !ok {
		t.Fatalf("error type = %T (%v), want *SyntaxError", err, err)
	}
	if syntaxErr.Position != start {
		t.Errorf("error position = %+v, want token Start %+v (not End %+v)", syntaxErr.Position, start, end)
	}
	if p.pos != 1 {
		t.Errorf("parser cursor = %d, want failing atom index 1", p.pos)
	}
	_, repeatedErr := p.Parse()
	if repeatedErr != err {
		t.Errorf("repeated Parse error = %v, want cached error %v", repeatedErr, err)
	}
	if p.pos != 1 {
		t.Errorf("cursor after cached error = %d, want 1", p.pos)
	}
}

func TestParserCopiesInputTokens(t *testing.T) {
	tokens, err := lexer.New([]byte("42")).All()
	if err != nil {
		t.Fatal(err)
	}
	p := New(tokens)
	tokens[0].Kind = lexer.Illegal
	program, err := p.Parse()
	if err != nil {
		t.Fatal(err)
	}
	if len(program.Nodes) != 1 || program.Nodes[0].Token.Kind != lexer.Integer {
		t.Fatalf("parser did not retain its token snapshot: %#v", program)
	}
}


func FuzzParserNeverPanics(f *testing.F) {
	for _, seed := range []string{
		"1 /name (string) [1 2] {add} << /key 1 >>",
		"[[[[[]]]]]",
		"<< /a [1] /b {2} >>",
		"[ { << /a [1] >> } ]",
		"<< /outer << /inner [ { 1 } ] >> >>",
		"[ << /a { [ << /b 2 >> ] } >> ]",
		"[[[[[[[[1]]]]]]]]",
		"/ // /name //name",
		"-2147483649 16#ff .5 1. 1e-3",
		"(nested (string)\\(escaped\\)) <4142> <~z~>",
		"/a#20b //systemName",
		"[true false null] { dup } << /key 7 >>",
		"% comments terminate on form feed\f1 2",
		"[1 }",
		"<< /key >>",
	} {
		f.Add([]byte(seed))
	}
	f.Add([]byte{128, 1, 0, 12, 1, 0, 0, 0, 0, 0, 0, 42})
	f.Add([]byte{128, 1, 0, 12, 9, 0, 0, 1, 0, 0, 0, 0})
	// Empty subsidiary array at the end of the record region.
	f.Add([]byte{128, 1, 0, 12, 9, 0, 0, 0, 0, 0, 0, 8})
	f.Add([]byte{128, 1, 0, 12, 9, 0, 0, 0, 0xff, 0xff, 0xff, 0xff})
	// Keep small local BOS builders here: lexer test helpers are package-private.
	bosRecord := func(kind byte, length uint16, value uint32) []byte {
		record := make([]byte, 8)
		record[0] = kind
		binary.BigEndian.PutUint16(record[2:4], length)
		binary.BigEndian.PutUint32(record[4:8], value)
		return record
	}
	bosSequence := func(topCount byte, payload []byte) []byte {
		source := []byte{128, topCount, 0, 0}
		binary.BigEndian.PutUint16(source[2:4], uint16(4+len(payload)))
		return append(source, payload...)
	}
	// Exercise parser materialization for each supported BOS object kind and graph shape.
	for _, payload := range [][]byte{
		bosRecord(0, 0, 0),
		bosRecord(1, 0, 0xffffffff),
		bosRecord(2, 0, 0x3f800000),
		append(bosRecord(3, 3, 8), []byte("foo")...),
		bosRecord(4, 0, 1),
		append(bosRecord(5, 2, 8), []byte("ok")...),
		bosRecord(6, 0xffff, 7),
		bosRecord(9, 1, 0),
		bosRecord(10, 0, 0),
		append(bosRecord(9, 1, 8), bosRecord(1, 0, 42)...),
	} {
		f.Add(bosSequence(1, payload))
	}
	sharedArrayTarget := append(bosRecord(9, 1, 16), bosRecord(9, 1, 16)...)
	sharedArrayTarget = append(sharedArrayTarget, bosRecord(1, 0, 42)...)
	f.Add(bosSequence(2, sharedArrayTarget))
	overlappingArrayRanges := append(bosRecord(9, 2, 8), bosRecord(9, 2, 16)...)
	overlappingArrayRanges = append(overlappingArrayRanges, bosRecord(1, 0, 11)...)
	overlappingArrayRanges = append(overlappingArrayRanges, bosRecord(1, 0, 22)...)
	f.Add(bosSequence(2, overlappingArrayRanges))
	mutualArrayCycle := append(bosRecord(9, 1, 8), bosRecord(9, 1, 0)...)
	f.Add(bosSequence(1, mutualArrayCycle))
	// Include primitive binary tokens, homogeneous arrays, and mixed ASCII/binary streams.
	for _, seed := range [][]byte{
		{132, 0, 0, 0, 42}, {133, 42, 0, 0, 0},
		{138, 0x3f, 0x80, 0, 0}, {141, 1},
		{142, 2, 'o', 'k'}, {145, 3}, {146, 3},
		{149, 48, 0, 1, 0x3f, 0x80, 0, 0},
		append([]byte("add "), []byte{132, 0, 0, 0, 1}...),
		{128, 1, 0, 12, 1, 0, 0, 0, 0, 0, 0, 7},
		{129, 1, 12, 0, 1, 0, 0, 0, 7, 0, 0, 0},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, source []byte) {
		tokens, err := lexer.New(source).All()
		if err != nil {
			return
		}
		program, err := New(tokens).Parse()
		if err != nil {
			return
		}
		if program == nil {
			t.Fatal("successful source parse returned a nil program")
		}
		var checkDepth func(Node, int)
		checkDepth = func(node Node, depth int) {
			t.Helper()
			if depth > 256 {
				t.Fatalf("AST depth %d exceeds parser default limit", depth)
			}
			switch node.Kind {
			case AtomNode:
				if len(node.Children) != 0 {
					t.Fatalf("atom node contains children: %#v", node)
				}
			case ArrayNode:
				if node.Token.Kind != lexer.ArrayStart &&
					node.Token.Kind != lexer.BinaryObjectSequence &&
					node.Token.Kind != lexer.HomogeneousNumberArray {
					t.Fatalf("array node has unexpected token kind %v", node.Token.Kind)
				}
			case ProcedureNode:
				if node.Token.Kind != lexer.ProcedureStart {
					t.Fatalf("procedure node has unexpected token kind %v", node.Token.Kind)
				}
			case DictionaryNode:
				if node.Token.Kind != lexer.DictionaryStart {
					t.Fatalf("dictionary node has unexpected token kind %v", node.Token.Kind)
				}
			default:
				t.Fatalf("unknown AST node kind %d", node.Kind)
			}
			for _, child := range node.Children {
				checkDepth(child, depth+1)
			}
		}
		for _, node := range program.Nodes {
			checkDepth(node, 1)
		}
	})
}


func TestParsePreservesEmptyAndImmediatelyEvaluatedNameValues(t *testing.T) {
	program := parseSource(t, "/ //")
	if len(program.Nodes) != 2 {
		t.Fatalf("got %d nodes, want 2", len(program.Nodes))
	}
	if program.Nodes[0].Token.Kind != lexer.LiteralName || program.Nodes[0].Token.Value != "" {
		t.Fatalf("empty literal name not preserved: %#v", program.Nodes[0].Token)
	}
	if program.Nodes[1].Token.Kind != lexer.ImmediatelyEvaluatedName || program.Nodes[1].Token.Value != "" {
		t.Fatalf("empty immediately evaluated name not preserved: %#v", program.Nodes[1].Token)
	}
}

func TestParseDictionaryOperandOrderAndNesting(t *testing.T) {
	program := parseSource(t, "<< /a [1] /b {2} >>")
	dict := program.Nodes[0]
	if dict.Kind != DictionaryNode || len(dict.Children) != 4 {
		t.Fatalf("unexpected dictionary structure: %#v", dict)
	}
	if dict.Executable {
		t.Fatal("dictionary object constructed by << >> must be literal")
	}
	if dict.Children[0].Token.Value != "a" || dict.Children[1].Kind != ArrayNode ||
		dict.Children[2].Token.Value != "b" || dict.Children[3].Kind != ProcedureNode {
		t.Fatalf("dictionary operand order was not preserved: %#v", dict.Children)
	}
}

func TestNilSyntaxErrorErrorMethodIsSafe(t *testing.T) {
	var syntaxErr *SyntaxError
	if got := syntaxErr.Error(); got != "parser: <nil>" {
		t.Fatalf("nil SyntaxError.Error() = %q, want %q", got, "parser: <nil>")
	}
}

func TestSyntaxErrorIncludesSourcePosition(t *testing.T) {
	tokens, err := lexer.New([]byte("1\n]")).All()
	if err != nil {
		t.Fatal(err)
	}
	_, err = New(tokens).Parse()
	if err == nil {
		t.Fatal("expected syntax error")
	}
	syntaxErr, ok := err.(*SyntaxError)
	if !ok {
		t.Fatalf("error type = %T, want *SyntaxError", err)
	}
	if syntaxErr.Position.Line != 2 || syntaxErr.Position.Column != 1 {
		t.Fatalf("error position = %+v, want 2:1", syntaxErr.Position)
	}
	if got := syntaxErr.Error(); got != "parser: unexpected closing delimiter ] at 2:1" {
		t.Fatalf("error text = %q", got)
	}
}

func TestParseBinaryBooleanAndHomogeneousArray(t *testing.T) {
	source := []byte{141, 1, 149, 0, 0, 2, 0, 0, 0, 3, 0xff, 0xff, 0xff, 0xfe}
	tokens, err := lexer.New(source).All()
	if err != nil { t.Fatal(err) }
	program, err := New(tokens).Parse()
	if err != nil { t.Fatal(err) }
	if len(program.Nodes) != 2 { t.Fatalf("node count = %d, want 2", len(program.Nodes)) }
	if program.Nodes[0].Token.Kind != lexer.Boolean || program.Nodes[0].Token.Value != true {
		t.Fatalf("boolean node = %#v", program.Nodes[0])
	}
	array := program.Nodes[1]
	if array.Kind != ArrayNode || array.Token.Kind != lexer.HomogeneousNumberArray || len(array.Children) != 2 {
		t.Fatalf("homogeneous array = %#v", array)
	}
	if array.Children[0].Token.Kind != lexer.Integer || array.Children[0].Token.Value != int64(3) ||
		array.Children[1].Token.Kind != lexer.Integer || array.Children[1].Token.Value != int64(-2) {
		t.Fatalf("array elements = %#v", array.Children)
	}
}

func TestParseRejectsMalformedHomogeneousArrayToken(t *testing.T) {
	tokens := []lexer.Token{
		{Kind: lexer.HomogeneousNumberArray, Start: lexer.Position{Line: 1, Column: 1}},
		{Kind: lexer.EOF},
	}
	_, err := New(tokens).Parse()
	if err == nil { t.Fatal("expected malformed homogeneous array payload error") }
	if syntaxErr, ok := err.(*SyntaxError); !ok || syntaxErr.Message != "invalid homogeneous number array payload" {
		t.Fatalf("error = %#v, want homogeneous array payload SyntaxError", err)
	}
}

func TestParseEncodedSystemNameReferences(t *testing.T) {
	tokens, err := lexer.New([]byte{145, 7, 146, 8}).All()
	if err != nil { t.Fatal(err) }
	program, err := New(tokens).Parse()
	if err != nil { t.Fatal(err) }
	if len(program.Nodes) != 2 || program.Nodes[0].Token.Kind != lexer.EncodedName || program.Nodes[1].Token.Kind != lexer.EncodedName {
		t.Fatalf("encoded name nodes = %#v", program.Nodes)
	}
	first := program.Nodes[0].Token.Value.(lexer.EncodedSystemName)
	second := program.Nodes[1].Token.Value.(lexer.EncodedSystemName)
	if first.Index != 7 || !first.Literal || second.Index != 8 || second.Literal {
		t.Fatalf("encoded system names = %#v, %#v", first, second)
	}
}

func TestParseResolvedBOSSystemNamesEndToEnd(t *testing.T) {
	// Two 8-byte BOS records: an executable Type 3 name and a Type 6
	// immediately evaluated name. Both use the 0xffff system-name sentinel.
	record := func(objectType byte, executable bool, index byte) []byte {
		first := objectType
		if executable {
			first |= 0x80
		}
		return []byte{first, 0, 0xff, 0xff, 0, 0, 0, index}
	}
	payload := append(record(3, true, 1), record(6, true, 2)...)
	source := append([]byte{128, 2, 0, 20}, payload...)
	resolver := lexer.SystemNameResolverFunc(func(index uint32) (string, bool) {
		switch index {
		case 1:
			return "add", true
		case 2:
			return "currentfile", true
		default:
			return "", false
		}
	})
	program, err := ParseSourceWithSystemNameResolver(source, resolver)
	if err != nil {
		t.Fatalf("parse resolved BOS names: %v", err)
	}
	if len(program.Nodes) != 1 || len(program.Nodes[0].Children) != 2 {
		t.Fatalf("parsed program = %#v", program)
	}
	children := program.Nodes[0].Children
	if children[0].Token.Kind != lexer.Name || children[0].Token.Value != "add" || !children[0].Executable {
		t.Errorf("resolved Type 3 node = %#v, want executable name add", children[0])
	}
	if children[1].Token.Kind != lexer.ImmediatelyEvaluatedName || children[1].Token.Value != "currentfile" || children[1].Executable {
		t.Errorf("resolved Type 6 node = %#v, want non-executable immediately evaluated name", children[1])
	}
}

func TestParseBOSArrayReferenceGraphsEndToEnd(t *testing.T) {
	makeObject := func(kind byte, length uint16, value uint32) []byte {
		record := make([]byte, 8)
		record[0] = kind
		binary.BigEndian.PutUint16(record[2:4], length)
		binary.BigEndian.PutUint32(record[4:8], value)
		return record
	}
	makeSequence := func(topCount byte, objects ...[]byte) []byte {
		payload := make([]byte, 0, len(objects)*8)
		for _, object := range objects {
			payload = append(payload, object...)
		}
		source := []byte{128, topCount, 0, byte(4 + len(payload))}
		return append(source, payload...)
	}

	t.Run("shared array references expand independently", func(t *testing.T) {
		// The first two records both reference record 2 (byte offset 16).
		source := makeSequence(2,
			makeObject(9, 1, 16),
			makeObject(9, 1, 16),
			makeObject(1, 0, 42),
		)
		tokens, err := lexer.New(source).All()
		if err != nil {
			t.Fatalf("lex shared references: %v", err)
		}
		program, err := New(tokens).Parse()
		if err != nil {
			t.Fatalf("parse shared references: %v", err)
		}
		root := program.Nodes[0]
		if len(root.Children) != 2 {
			t.Fatalf("root children = %d, want 2", len(root.Children))
		}
		for i, child := range root.Children {
			if child.Kind != ArrayNode || len(child.Children) != 1 ||
				child.Children[0].Token.Kind != lexer.Integer || child.Children[0].Token.Value != int64(42) {
				t.Errorf("shared reference %d = %#v, want independent [42] array", i, child)
			}
		}
	})

	t.Run("two-node cycle closes as finite tree", func(t *testing.T) {
		// Record 0 points to record 1 and record 1 points back to record 0.
		source := makeSequence(1,
			makeObject(9, 1, 8),
			makeObject(9, 1, 0),
		)
		tokens, err := lexer.New(source).All()
		if err != nil {
			t.Fatalf("lex cyclic references: %v", err)
		}
		program, err := NewWithMaxDepth(tokens, 4).Parse()
		if err != nil {
			t.Fatalf("parse cyclic references: %v", err)
		}
		root := program.Nodes[0]
		if len(root.Children) != 1 || len(root.Children[0].Children) != 1 ||
			len(root.Children[0].Children[0].Children) != 1 ||
			len(root.Children[0].Children[0].Children[0].Children) != 0 {
			t.Fatalf("cycle was not represented as a finite leaf: %#v", root)
		}
	})
}

func TestParseBinaryObjectSequenceAST(t *testing.T) {
	payload := []byte{
		1, 0, 0, 0, 0, 0, 0, 42, // integer 42
		9, 0, 0, 1, 0, 0, 0, 16, // array of one object at record 2
		0x84, 0, 0, 0, 0, 0, 0, 1, // executable boolean true
	}
	source := append([]byte{128, 2, 0, 28}, payload...)
	tokens, err := lexer.New(source).All()
	if err != nil { t.Fatal(err) }
	program, err := New(tokens).Parse()
	if err != nil { t.Fatal(err) }
	if len(program.Nodes) != 1 || program.Nodes[0].Kind != ArrayNode || len(program.Nodes[0].Children) != 2 {
		t.Fatalf("binary sequence AST = %#v", program.Nodes)
	}
	top := program.Nodes[0]
	if top.Children[0].Token.Kind != lexer.Integer || top.Children[0].Token.Value != int64(42) {
		t.Fatalf("first object = %#v", top.Children[0])
	}
	nested := top.Children[1]
	if nested.Kind != ArrayNode || len(nested.Children) != 1 ||
		nested.Children[0].Token.Kind != lexer.Boolean || nested.Children[0].Token.Value != true {
		t.Fatalf("nested array = %#v", nested)
	}
}

func TestParseRejectsMalformedBinaryObjectSequencePayload(t *testing.T) {
	tokens := []lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: "not a sequence"},
		{Kind: lexer.EOF},
	}
	_, err := New(tokens).Parse()
	if err == nil { t.Fatal("expected invalid binary object sequence payload error") }
}

func TestParseBinaryObjectSequenceNullMarkAndEncodedName(t *testing.T) {
	payload := append([]byte(nil), []byte{0, 0, 0, 0, 0, 0, 0, 0}...)
	payload = append(payload, []byte{10, 0, 0, 0, 0, 0, 0, 0}...)
	source := append([]byte{128, 2, 0, 20}, payload...)
	tokens, err := lexer.New(source).All()
	if err != nil { t.Fatal(err) }
	program, err := New(tokens).Parse()
	if err != nil { t.Fatal(err) }
	children := program.Nodes[0].Children
	if len(children) != 2 || children[0].Token.Kind != lexer.Null || children[1].Token.Kind != lexer.Mark {
		t.Fatalf("null/mark nodes = %#v", children)
	}
	if !tokens[0].Value.(*lexer.BinaryObjectSequence).Executable {
		t.Fatal("binary object sequence top-level array must be executable")
	}
}

func TestParseBinaryObjectSequenceEncodedNameNode(t *testing.T) {
	record := []byte{3, 0, 0xff, 0xff, 0, 0, 0, 7}
	source := append([]byte{128, 1, 0, 12}, record...)
	tokens, err := lexer.New(source).All()
	if err != nil { t.Fatal(err) }
	program, err := New(tokens).Parse()
	if err != nil { t.Fatal(err) }
	name := program.Nodes[0].Children[0].Token
	if name.Kind != lexer.EncodedName {
		t.Fatalf("encoded name token kind = %v", name.Kind)
	}
	ref := name.Value.(lexer.EncodedSystemName)
	if ref.Index != 7 || !ref.Literal { t.Fatalf("encoded name = %#v", ref) }
}

// TestParseBinaryObjectSequenceDepthAcrossNestedASCIIComposites protects
// the combined depth budget when a BOS subsidiary array is nested in ASCII
// arrays. The BOS root and its referenced array both consume depth.
func TestParseBinaryObjectSequenceDepthAcrossNestedASCIIComposites(t *testing.T) {
	bosPosition := lexer.Position{Offset: 2, Line: 1, Column: 3}
	makeBOS := func() lexer.Token {
		return lexer.Token{
			Kind:  lexer.BinaryObjectSequence,
			Start: bosPosition,
			Value: &lexer.BinaryObjectSequence{
				TopLevelCount: 1,
				Objects: []lexer.BinaryObject{
					{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
					{Type: 1, Value: int64(37)},
				},
			},
		}
	}
	tests := []struct {
		name      string
		tokens    []lexer.Token
		limit     int
		wantError bool
	}{
		{
			name: "one ASCII level below exact BOS boundary",
			tokens: []lexer.Token{
				{Kind: lexer.ArrayStart},
				makeBOS(),
				{Kind: lexer.ArrayEnd},
				{Kind: lexer.EOF},
			},
			limit:     2,
			wantError: true,
		},
		{
			name: "one ASCII level at exact BOS boundary",
			tokens: []lexer.Token{
				{Kind: lexer.ArrayStart},
				makeBOS(),
				{Kind: lexer.ArrayEnd},
				{Kind: lexer.EOF},
			},
			limit: 3,
		},
		{
			name: "two ASCII levels below exact BOS boundary",
			tokens: []lexer.Token{
				{Kind: lexer.ArrayStart},
				{Kind: lexer.ArrayStart},
				makeBOS(),
				{Kind: lexer.ArrayEnd},
				{Kind: lexer.ArrayEnd},
				{Kind: lexer.EOF},
			},
			limit:     3,
			wantError: true,
		},
		{
			name: "two ASCII levels at exact BOS boundary",
			tokens: []lexer.Token{
				{Kind: lexer.ArrayStart},
				{Kind: lexer.ArrayStart},
				makeBOS(),
				{Kind: lexer.ArrayEnd},
				{Kind: lexer.ArrayEnd},
				{Kind: lexer.EOF},
			},
			limit: 4,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			program, err := NewWithMaxDepth(tt.tokens, tt.limit).Parse()
			if (err != nil) != tt.wantError {
				t.Fatalf("Parse() error = %v, wantError %v", err, tt.wantError)
			}
			if tt.wantError {
				syntaxErr, ok := err.(*SyntaxError)
				if !ok {
					t.Fatalf("error = %T (%v), want *SyntaxError", err, err)
				}
				if syntaxErr.Position != bosPosition {
					t.Errorf("depth error position = %+v, want BOS start %+v", syntaxErr.Position, bosPosition)
				}
				return
			}
			if program == nil || len(program.Nodes) != 1 {
				t.Fatalf("program = %#v, want one top-level composite", program)
			}
			node := program.Nodes[0]
			for node.Kind == ArrayNode && len(node.Children) == 1 && node.Children[0].Kind == ArrayNode {
				node = node.Children[0]
			}
			if node.Kind != ArrayNode || len(node.Children) != 1 ||
				node.Children[0].Kind != ArrayNode || len(node.Children[0].Children) != 1 ||
				node.Children[0].Children[0].Token.Value != int64(37) {
				t.Fatalf("nested BOS AST = %#v, want referenced array containing integer 37", program.Nodes[0])
			}
		})
	}
}

func TestParseBinaryObjectSequenceHonorsMaxDepth(t *testing.T) {
	payload := []byte{
		9, 0, 0, 1, 0, 0, 0, 8,
		1, 0, 0, 0, 0, 0, 0, 5,
	}
	tokens, err := lexer.New(append([]byte{128, 1, 0, 20}, payload...)).All()
	if err != nil { t.Fatal(err) }
	if _, err := NewWithMaxDepth(tokens, 1).Parse(); err == nil {
		t.Fatal("expected nested binary array to exceed max depth 1")
	}
	if _, err := NewWithMaxDepth(tokens, 2).Parse(); err != nil {
		t.Fatalf("depth 2 should accept one nested binary array: %v", err)
	}
}
func TestParseBinaryObjectSequenceSupportsSharedAndMutualArrayReferences(t *testing.T) {
	t.Run("shared subsidiary array expands independently", func(t *testing.T) {
		payload := []byte{
			9, 0, 0, 2, 0, 0, 0, 16, // top-level array A -> records 2 and 3
			9, 0, 0, 2, 0, 0, 0, 16, // top-level array B -> same records 2 and 3
			1, 0, 0, 0, 0, 0, 0, 11,
			1, 0, 0, 0, 0, 0, 0, 22,
		}
		source := append([]byte{128, 2, 0, 36}, payload...)
		tokens, err := lexer.New(source).All()
		if err != nil {
			t.Fatalf("lex shared array references: %v", err)
		}
		program, err := New(tokens).Parse()
		if err != nil {
			t.Fatalf("parse shared array references: %v", err)
		}
		if len(program.Nodes) != 1 || len(program.Nodes[0].Children) != 2 {
			t.Fatalf("top-level nodes = %#v", program.Nodes)
		}
		for i, array := range program.Nodes[0].Children {
			if array.Kind != ArrayNode || len(array.Children) != 2 {
				t.Fatalf("array %d = %#v; want two expanded children", i, array)
			}
			if array.Children[0].Token.Value != int64(11) || array.Children[1].Token.Value != int64(22) {
				t.Errorf("array %d children = %#v; want [11 22]", i, array.Children)
			}
		}
	})
	t.Run("mutually recursive arrays terminate", func(t *testing.T) {
		payload := []byte{
			9, 0, 0, 1, 0, 0, 0, 8, // record 0 -> record 1
			9, 0, 0, 1, 0, 0, 0, 0, // record 1 -> record 0
		}
		source := append([]byte{128, 1, 0, 20}, payload...)
		tokens, err := lexer.New(source).All()
		if err != nil {
			t.Fatalf("lex mutually recursive arrays: %v", err)
		}
		program, err := New(tokens).Parse()
		if err != nil {
			t.Fatalf("parse mutually recursive arrays: %v", err)
		}
		if len(program.Nodes) != 1 || len(program.Nodes[0].Children) != 1 {
			t.Fatalf("root = %#v", program.Nodes)
		}
		first := program.Nodes[0].Children[0]
		if first.Kind != ArrayNode || len(first.Children) != 1 {
			t.Fatalf("first referenced array = %#v", first)
		}
		second := first.Children[0]
		if second.Kind != ArrayNode || len(second.Children) != 0 {
			t.Fatalf("cycle-closing reference = %#v; want bounded leaf array", second)
		}
		ref, ok := second.Token.Value.(lexer.BinaryArrayReference)
		if !ok || ref.Offset != 0 || ref.Length != 1 {
			t.Fatalf("cycle-closing reference metadata = %#v", second.Token.Value)
		}
	})
}

func TestParseBinaryObjectSequenceRecursiveArrayReference(t *testing.T) {
	payload := []byte{9, 0, 0, 1, 0, 0, 0, 0}
	tokens, err := lexer.New(append([]byte{128, 1, 0, 12}, payload...)).All()
	if err != nil { t.Fatal(err) }
	program, err := New(tokens).Parse()
	if err != nil { t.Fatal(err) }
	root := program.Nodes[0]
	if len(root.Children) != 1 || root.Children[0].Kind != ArrayNode || len(root.Children[0].Children) != 0 {
		t.Fatalf("recursive array AST = %#v", root)
	}
	ref, ok := root.Children[0].Token.Value.(lexer.BinaryArrayReference)
	if !ok || ref.Offset != 0 || ref.Length != 1 { t.Fatalf("recursive array reference = %#v", root.Children[0].Token.Value) }
}

func TestParseBinaryObjectSequenceCountsEnclosingCompositeDepth(t *testing.T) {
	source := []byte{'[', 128, 0, 0, 0, 0, 0, 0, 8, ']'}
	tokens, err := lexer.New(source).All()
	if err != nil { t.Fatal(err) }
	if _, err := NewWithMaxDepth(tokens, 1).Parse(); err == nil {
		t.Fatal("expected binary sequence inside an array to exceed depth 1")
	}
	if _, err := NewWithMaxDepth(tokens, 2).Parse(); err != nil {
		t.Fatalf("depth 2 should accept one ASCII array containing an empty binary sequence: %v", err)
	}
}

func TestParseBinaryObjectSequenceNameAttributes(t *testing.T) {
	payload := []byte{
		0x83, 0, 0, 1, 0, 0, 0, 24,
		0x03, 0, 0, 1, 0, 0, 0, 25,
		0x06, 0, 0, 1, 0, 0, 0, 26,
		'n', 'l', 'i',
	}
	tokens, err := lexer.New(append([]byte{128, 3, 0, 31}, payload...)).All()
	if err != nil { t.Fatal(err) }
	program, err := New(tokens).Parse()
	if err != nil { t.Fatal(err) }
	children := program.Nodes[0].Children
	if len(children) != 3 ||
		children[0].Token.Kind != lexer.Name || children[0].Token.Value != "n" ||
		children[1].Token.Kind != lexer.LiteralName || children[1].Token.Value != "l" ||
		children[2].Token.Kind != lexer.ImmediatelyEvaluatedName || children[2].Token.Value != "i" {
		t.Fatalf("binary name attributes = %#v", children)
	}
}

func TestParseResolvedBinaryObjectSequenceNames(t *testing.T) {
	resolver := lexer.SystemNameResolverFunc(func(index uint32) (string, bool) {
		names := []string{"add", "currentfile", "pop"}
		if index >= uint32(len(names)) { return "", false }
		return names[index], true
	})
	payload := bosParserObject(3, 0xffff, 0, false)
	executable := bosParserObject(3, 0xffff, 1, false)
	executable[0] |= 0x80
	immediate := bosParserObject(6, 0xffff, 2, false)
	immediate[0] |= 0x80 // Type 6 ignores this encoded executable attribute.
	payload = append(payload, executable...)
	payload = append(payload, immediate...)
	tokens, err := lexer.NewWithSystemNameResolver(append([]byte{128, 3, 0, 28}, payload...), resolver).All()
	if err != nil { t.Fatal(err) }
	program, err := New(tokens).Parse()
	if err != nil { t.Fatal(err) }
	children := program.Nodes[0].Children
	if len(children) != 3 ||
		children[0].Token.Kind != lexer.LiteralName || children[0].Token.Value != "add" ||
		children[1].Token.Kind != lexer.Name || children[1].Token.Value != "currentfile" ||
		children[2].Token.Kind != lexer.ImmediatelyEvaluatedName || children[2].Token.Value != "pop" ||
		children[2].Executable {
		t.Fatalf("resolved names = %#v", children)
	}
}

func bosParserObject(kind byte, length uint16, value uint32, little bool) []byte {
	record := make([]byte, 8)
	record[0] = kind
	if little {
		binary.LittleEndian.PutUint16(record[2:4], length)
		binary.LittleEndian.PutUint32(record[4:8], value)
	} else {
		binary.BigEndian.PutUint16(record[2:4], length)
		binary.BigEndian.PutUint32(record[4:8], value)
	}
	return record
}

func TestParseBinaryObjectSequencePreservesTagMetadata(t *testing.T) {
	record := bosParserObject(1, 0, 99, false)
	record[1] = 250
	source := append([]byte{128, 1, 0, 12}, record...)
	tokens, err := lexer.New(source).All()
	if err != nil { t.Fatal(err) }
	program, err := New(tokens).Parse()
	if err != nil { t.Fatal(err) }
	seq, ok := program.Nodes[0].Token.Value.(*lexer.BinaryObjectSequence)
	if !ok || seq.Tag != 250 {
		t.Fatalf("Parser lost BOS tag metadata: %#v", program.Nodes[0].Token.Value)
	}
}

func TestParseBinaryObjectSequenceEmptyArrayReference(t *testing.T) {
	record := bosParserObject(9, 0, 8, false)
	source := append([]byte{128, 1, 0, 12}, record...)
	tokens, err := lexer.New(source).All()
	if err != nil { t.Fatal(err) }
	program, err := New(tokens).Parse()
	if err != nil { t.Fatal(err) }
	if len(program.Nodes) != 1 || program.Nodes[0].Kind != ArrayNode || len(program.Nodes[0].Children) != 1 {
		t.Fatalf("program nodes = %#v", program.Nodes)
	}
	empty := program.Nodes[0].Children[0]
	if empty.Kind != ArrayNode || len(empty.Children) != 0 {
		t.Fatalf("empty array node = %#v", empty)
	}
	ref, ok := empty.Token.Value.(lexer.BinaryArrayReference)
	if !ok || ref.Offset != 0 || ref.Length != 0 {
		t.Fatalf("empty array reference = %#v, want zero-value reference", empty.Token.Value)
	}
}


func TestParseBinaryFixedPointScaleZeroAsInteger(t *testing.T) {
	for _, source := range [][]byte{
		{137, 0, 0, 0, 0, 7},
		{137, 32, 0, 7},
		{137, 128, 7, 0, 0, 0},
		{137, 160, 7, 0},
	} {
		tokens, err := lexer.New(source).All()
		if err != nil { t.Fatalf("source %v: %v", source, err) }
		program, err := New(tokens).Parse()
		if err != nil { t.Fatalf("source %v: %v", source, err) }
		if len(program.Nodes) != 1 || program.Nodes[0].Kind != AtomNode ||
			program.Nodes[0].Token.Kind != lexer.Integer || program.Nodes[0].Token.Value != int64(7) {
			t.Errorf("source %v parsed as %#v; want integer 7", source, program.Nodes)
		}
	}
}


func TestParseHomogeneousArrayPreservesIntegerAndRealElementKinds(t *testing.T) {
	tests := []struct {
		name string
		source []byte
		kind lexer.Kind
		want any
	}{
		{"fixed32-be-integer", []byte{149, 0, 0, 1, 0xff, 0xff, 0xff, 0xfe}, lexer.Integer, int64(-2)},
		{"fixed16-be-integer", []byte{149, 32, 0, 1, 0xff, 0xfe}, lexer.Integer, int64(-2)},
		{"fixed32-le-integer", []byte{149, 128, 1, 0, 0xfe, 0xff, 0xff, 0xff}, lexer.Integer, int64(-2)},
		{"fixed16-le-integer", []byte{149, 160, 1, 0, 0xfe, 0xff}, lexer.Integer, int64(-2)},
		{"fixed32-be-real", []byte{149, 31, 0, 1, 0x40, 0, 0, 0}, lexer.Real, float64(0.5)},
		{"fixed16-be-real", []byte{149, 47, 0, 1, 0x40, 0}, lexer.Real, float64(0.5)},
		{"fixed32-le-real", []byte{149, 159, 1, 0, 0, 0, 0, 0x40}, lexer.Real, float64(0.5)},
		{"fixed16-le-real", []byte{149, 175, 1, 0, 0, 0x40}, lexer.Real, float64(0.5)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := lexer.New(tt.source).All()
			if err != nil { t.Fatal(err) }
			program, err := New(tokens).Parse()
			if err != nil { t.Fatal(err) }
			if len(program.Nodes) != 1 || program.Nodes[0].Kind != ArrayNode || len(program.Nodes[0].Children) != 1 {
				t.Fatalf("program = %#v", program.Nodes)
			}
			child := program.Nodes[0].Children[0]
			if child.Kind != AtomNode || child.Token.Kind != tt.kind || child.Token.Value != tt.want {
				t.Fatalf("child = %#v, want %v %#v", child, tt.kind, tt.want)
			}
		})
	}
}


func TestParseBinaryObjectSequenceRejectsMalformedMetadata(t *testing.T) {
	tests := []struct {
		name  string
		value any
	}{
		{name: "nil payload"},
		{name: "wrong payload type", value: "not a sequence"},
		{name: "negative top-level count", value: &lexer.BinaryObjectSequence{TopLevelCount: -1}},
		{name: "zero top-level count", value: &lexer.BinaryObjectSequence{TopLevelCount: 0}},
		{name: "top-level count exceeds records", value: &lexer.BinaryObjectSequence{TopLevelCount: 2, Objects: []lexer.BinaryObject{{Type: 1}}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := []lexer.Token{{Kind: lexer.BinaryObjectSequence, Value: tt.value}, {Kind: lexer.EOF}}
			if _, err := New(tokens).Parse(); err == nil {
				t.Fatal("expected malformed binary object sequence error")
			}
		})
	}
}

func TestParseBinaryObjectSequenceRejectsInvalidObjectRecords(t *testing.T) {
	tests := []struct {
		name string
		obj  lexer.BinaryObject
	}{
		{name: "unsupported object type", obj: lexer.BinaryObject{Type: 7}},
		{name: "invalid array reference payload", obj: lexer.BinaryObject{Type: 9, Value: "not a reference"}},
		{name: "negative array reference", obj: lexer.BinaryObject{Type: 9, Value: lexer.BinaryArrayReference{Offset: -1, Length: 1}}},
		{name: "array reference beyond records", obj: lexer.BinaryObject{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seq := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: []lexer.BinaryObject{tt.obj}}
			tokens := []lexer.Token{{Kind: lexer.BinaryObjectSequence, Value: seq}, {Kind: lexer.EOF}}
			if _, err := New(tokens).Parse(); err == nil {
				t.Fatal("expected invalid binary object record error")
			}
		})
	}
}

func TestParseBinaryObjectSequenceRejectsExcessiveReferencedArrayDepth(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
			{Type: 1, Value: int64(42)},
		},
	}
	tokens := []lexer.Token{{Kind: lexer.BinaryObjectSequence, Value: seq}, {Kind: lexer.EOF}}
	if _, err := NewWithMaxDepth(tokens, 2).Parse(); err == nil {
		t.Fatal("expected referenced binary array nesting to exceed max depth")
	}
}

func TestParseObjectRejectsBinarySequenceAtCompositeDepthLimit(t *testing.T) {
	tokens := []lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: &lexer.BinaryObjectSequence{}},
		{Kind: lexer.EOF},
	}
	p := NewWithMaxDepth(tokens, 1)
	p.depth = 1
	if _, err := p.parseObject(); err == nil {
		t.Fatal("expected binary object sequence at depth limit to fail")
	}
}

// TestParseBinaryObjectSequenceMaterializesEverySupportedObjectKind keeps
// the parser's BOS object-type dispatch covered in one focused module test.
func TestParseBinaryObjectSequenceMaterializesEverySupportedObjectKind(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{
		TopLevelCount: 9,
		Objects: []lexer.BinaryObject{
			{Type: 0, Value: nil},
			{Type: 1, Value: int64(-7)},
			{Type: 2, Value: float64(1.25)},
			{Type: 3, Value: "literal", Executable: false},
			{Type: 4, Value: true},
			{Type: 5, Value: "text"},
			{Type: 6, Value: "immediate"},
			{Type: 9, Value: lexer.BinaryArrayReference{}},
			{Type: 10, Value: nil},
		},
	}
	tokens := []lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: seq},
		{Kind: lexer.EOF},
	}
	program, err := New(tokens).Parse()
	if err != nil {
		t.Fatal(err)
	}
	if len(program.Nodes) != 1 || len(program.Nodes[0].Children) != len(seq.Objects) {
		t.Fatalf("BOS AST = %#v", program.Nodes)
	}
	children := program.Nodes[0].Children
	want := []struct {
		kind lexer.Kind
		node NodeKind
	}{
		{lexer.Null, AtomNode},
		{lexer.Integer, AtomNode},
		{lexer.Real, AtomNode},
		{lexer.LiteralName, AtomNode},
		{lexer.Boolean, AtomNode},
		{lexer.String, AtomNode},
		{lexer.ImmediatelyEvaluatedName, AtomNode},
		{lexer.ArrayStart, ArrayNode},
		{lexer.Mark, AtomNode},
	}
	for i, expected := range want {
		if children[i].Token.Kind != expected.kind || children[i].Kind != expected.node {
			t.Errorf("object %d = kind %v/node %v, want %v/node %v", i,
				children[i].Token.Kind, children[i].Kind, expected.kind, expected.node)
		}
	}
}

// TestBinaryObjectNodeRejectsInvalidPayloadShapes covers the value-type
// contract between the BOS decoder and parser materializer.
func TestBinaryObjectNodeRejectsInvalidPayloadShapes(t *testing.T) {
	position := lexer.Position{Offset: 9, Line: 2, Column: 4}
	tests := []struct {
		name string
		object lexer.BinaryObject
	}{
		{name: "null-non-nil", object: lexer.BinaryObject{Type: 0, Value: int64(0)}},
		{name: "integer-not-int64", object: lexer.BinaryObject{Type: 1, Value: int(1)}},
		{name: "real-not-float64", object: lexer.BinaryObject{Type: 2, Value: int64(1)}},
		{name: "name-invalid-value", object: lexer.BinaryObject{Type: 3, Value: true}},
		{name: "immediately-evaluated-name-invalid-value", object: lexer.BinaryObject{Type: 6, Value: []byte("name")}},
		{name: "boolean-not-bool", object: lexer.BinaryObject{Type: 4, Value: int64(1)}},
		{name: "string-not-string", object: lexer.BinaryObject{Type: 5, Value: []byte("text")}},
		{name: "array-reference-not-reference", object: lexer.BinaryObject{Type: 9, Value: int64(0)}},
		{name: "array-reference-length-metadata-mismatch", object: lexer.BinaryObject{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 0, Length: 0}}},
		{name: "mark-non-nil", object: lexer.BinaryObject{Type: 10, Value: false}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seq := &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{tt.object}}
			_, err := binaryObjectNode(seq, 0, nil, 1, position, lexer.Position{}, 8)
			syntaxErr, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("error = %#v, want *SyntaxError", err)
			}
			if syntaxErr.Position != position {
				t.Errorf("error position = %+v, want %+v", syntaxErr.Position, position)
			}
		})
	}
}

func TestParseBinaryObjectSequenceRejectsNegativeArrayReferenceComponents(t *testing.T) {
	tests := []struct {
		name string
		ref lexer.BinaryArrayReference
	}{
		{name: "negative-offset", ref: lexer.BinaryArrayReference{Offset: -1, Length: 0}},
		{name: "negative-length", ref: lexer.BinaryArrayReference{Offset: 0, Length: -1}},
		{name: "both-negative", ref: lexer.BinaryArrayReference{Offset: -1, Length: -1}},
		{name: "offset-beyond-end-with-empty-range", ref: lexer.BinaryArrayReference{Offset: 2, Length: 0}},
		{name: "length-beyond-end", ref: lexer.BinaryArrayReference{Offset: 0, Length: 2}},
		{name: "integer-overflow-range", ref: lexer.BinaryArrayReference{Offset: int(^uint(0) >> 1), Length: 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seq := &lexer.BinaryObjectSequence{
				TopLevelCount: 1,
				Objects: []lexer.BinaryObject{{Type: 9, Value: tt.ref}},
			}
			tokens := []lexer.Token{
				{Kind: lexer.BinaryObjectSequence, Value: seq},
				{Kind: lexer.EOF},
			}
			if _, err := New(tokens).Parse(); err == nil {
				t.Fatalf("expected invalid reference error for %+v", tt.ref)
			}
		})
	}
}

func TestParseBinaryObjectSequenceAcceptsBoundaryEmptyAndRecursiveReferences(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{
		TopLevelCount: 2,
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 0, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 2, Length: 0}},
		},
	}
	tokens := []lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: seq},
		{Kind: lexer.EOF},
	}
	program, err := New(tokens).Parse()
	if err != nil {
		t.Fatalf("valid self-reference and empty end-boundary reference rejected: %v", err)
	}
	if len(program.Nodes) != 1 || len(program.Nodes[0].Children) != 2 {
		t.Fatalf("program shape = %#v", program.Nodes)
	}
	self := program.Nodes[0].Children[0]
	if self.Kind != ArrayNode || len(self.Children) != 1 ||
		self.Children[0].Kind != ArrayNode || len(self.Children[0].Children) != 0 {
		t.Fatalf("self-referential array materialization = %#v", self)
	}
	empty := program.Nodes[0].Children[1]
	if empty.Kind != ArrayNode || len(empty.Children) != 0 {
		t.Fatalf("empty boundary array = %#v", empty)
	}
}

func TestParseBinaryObjectSequenceHandlesMutualAndSharedArrayReferences(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{
		TopLevelCount: 4,
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 0, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}},
			{Type: 1, Value: int64(42)},
		},
	}
	tokens := []lexer.Token{{Kind: lexer.BinaryObjectSequence, Value: seq}, {Kind: lexer.EOF}}
	program, err := New(tokens).Parse()
	if err != nil {
		t.Fatalf("mutual/shared references rejected: %v", err)
	}
	if len(program.Nodes) != 1 || len(program.Nodes[0].Children) != seq.TopLevelCount {
		t.Fatalf("BOS root has %d top-level children, want %d: %#v",
			len(program.Nodes[0].Children), seq.TopLevelCount, program.Nodes)
	}
	first := program.Nodes[0].Children[0]
	if len(first.Children) != 1 || len(first.Children[0].Children) != 1 ||
		len(first.Children[0].Children[0].Children) != 0 {
		t.Fatalf("mutual reference did not terminate at cycle: %#v", first)
	}
	for i := 2; i <= 3; i++ {
		array := program.Nodes[0].Children[i]
		if len(array.Children) != 1 || array.Children[0].Token.Kind != lexer.Integer ||
			array.Children[0].Token.Value != int64(42) {
			t.Fatalf("shared target %d materialized incorrectly: %#v", i, array)
		}
	}

	// A completed top-level self-cycle must not leave its index in the
	// shared recursion path and truncate a later top-level reference.
	topLevelCycle := &lexer.BinaryObjectSequence{
		TopLevelCount: 2,
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 0, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 0, Length: 1}},
		},
	}
	topLevelTokens := []lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: topLevelCycle},
		{Kind: lexer.EOF},
	}
	topLevelProgram, err := New(topLevelTokens).Parse()
	if err != nil {
		t.Fatalf("parse top-level records sharing a cyclic target: %v", err)
	}
	if len(topLevelProgram.Nodes) != 1 || len(topLevelProgram.Nodes[0].Children) != 2 {
		t.Fatalf("top-level cycle program = %#v, want two top-level arrays", topLevelProgram.Nodes)
	}
	firstRoot, secondRoot := topLevelProgram.Nodes[0].Children[0], topLevelProgram.Nodes[0].Children[1]
	if firstRoot.Kind != ArrayNode || len(firstRoot.Children) != 1 ||
		firstRoot.Children[0].Kind != ArrayNode || len(firstRoot.Children[0].Children) != 0 {
		t.Fatalf("first top-level self-cycle = %#v", firstRoot)
	}
	if secondRoot.Kind != ArrayNode || len(secondRoot.Children) != 1 ||
		secondRoot.Children[0].Kind != ArrayNode || len(secondRoot.Children[0].Children) != 1 ||
		secondRoot.Children[0].Children[0].Kind != ArrayNode ||
		len(secondRoot.Children[0].Children[0].Children) != 0 {
		t.Fatalf("second top-level reference inherited stale cycle path: %#v", secondRoot)
	}
}

func TestBinaryObjectNodeRejectsOutOfRangeIndex(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{}
	_, err := binaryObjectNode(seq, -1, make(map[int]bool), 1, lexer.Position{}, lexer.Position{}, 8)
	if err == nil {
		t.Fatal("expected out-of-range binary object index error")
	}
	syntaxErr, ok := err.(*SyntaxError)
	if !ok || syntaxErr.Message != "binary object reference is outside sequence" {
		t.Fatalf("error = %#v, want out-of-range SyntaxError", err)
	}
}

func TestSyntaxErrorWithoutPosition(t *testing.T) {
	err := (&SyntaxError{Message: "missing EOF"}).Error()
	if err != "parser: missing EOF at 0:0" {
		t.Fatalf("error = %q, want parser: missing EOF at 0:0", err)
	}
}

func TestParseHomogeneousArrayHonorsEnclosingCompositeDepth(t *testing.T) {
	// Binary homogeneous-number arrays are composite AST nodes too. Verify
	// that every ASCII composite parent consumes one level of the same budget.
	tests := []struct {
		name   string
		prefix []byte
		suffix []byte
	}{
		{name: "array", prefix: []byte{'['}, suffix: []byte{']'}},
		{name: "procedure", prefix: []byte{'{'}, suffix: []byte{'}'}},
		{name: "dictionary", prefix: []byte{'<', '<'}, suffix: []byte{'>', '>'}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := append([]byte{}, tt.prefix...)
			source = append(source, 149, 0, 0, 1, 0, 0, 0, 1)
			source = append(source, tt.suffix...)
			tokens, err := lexer.New(source).All()
			if err != nil {
				t.Fatal(err)
			}
			if _, err := NewWithMaxDepth(tokens, 1).Parse(); err == nil {
				t.Fatal("expected nested homogeneous array to exceed max depth 1")
			}
			if _, err := NewWithMaxDepth(tokens, 2).Parse(); err != nil {
				t.Fatalf("depth 2 should accept one ASCII composite containing a homogeneous array: %v", err)
			}
		})
	}
}

func TestBinaryObjectNodeSharedAndCyclicReferences(t *testing.T) {
	position := lexer.Position{Offset: 4, Line: 1, Column: 5}
	end := lexer.Position{Offset: 12, Line: 1, Column: 13}
	seq := &lexer.BinaryObjectSequence{
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 3, Length: 1}},
			{Type: 1, Value: int64(42)},
		},
	}

	// Two independent roots share a nested array record, not merely an atom.
	// Each root must receive a complete independent expansion of that subtree.
	first, err := binaryObjectNode(seq, 0, make(map[int]bool), 1, position, end, 8)
	if err != nil {
		t.Fatal(err)
	}
	second, err := binaryObjectNode(seq, 1, make(map[int]bool), 1, position, end, 8)
	if err != nil {
		t.Fatal(err)
	}
	for name, node := range map[string]Node{"first": first, "second": second} {
		if node.Kind != ArrayNode || len(node.Children) != 1 ||
			node.Children[0].Kind != ArrayNode || len(node.Children[0].Children) != 1 ||
			node.Children[0].Children[0].Token.Kind != lexer.Integer ||
			node.Children[0].Children[0].Token.Value != int64(42) {
			t.Errorf("%s shared nested-reference expansion = %#v", name, node)
		}
	}

	// Record 3 points to itself. The cycle is represented as a finite empty
	// array node rather than recursing indefinitely.
	cyclic, err := binaryObjectNode(seq, 3, make(map[int]bool), 1, position, end, 8)
	if err != nil {
		t.Fatal(err)
	}
	if cyclic.Kind != ArrayNode || len(cyclic.Children) != 1 ||
		cyclic.Children[0].Kind != ArrayNode || len(cyclic.Children[0].Children) != 0 {
		t.Fatalf("cyclic reference expansion = %#v", cyclic)
	}

	// The same self-cyclic array is referenced by two sibling positions.
	// The first branch must not leave its path marker behind and cause the
	// second branch to be mistaken for a cycle at its root.
	siblingCycleSequence := &lexer.BinaryObjectSequence{
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 2}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
		},
	}
	siblings, err := binaryObjectNode(siblingCycleSequence, 0, make(map[int]bool), 1, position, end, 8)
	if err != nil {
		t.Fatalf("expand sibling references to cyclic array: %v", err)
	}
	if siblings.Kind != ArrayNode || len(siblings.Children) != 2 {
		t.Fatalf("sibling cycle root = %#v, want two array children", siblings)
	}
	for i, sibling := range siblings.Children {
		if sibling.Kind != ArrayNode || len(sibling.Children) != 1 ||
			sibling.Children[0].Kind != ArrayNode || len(sibling.Children[0].Children) != 0 {
			t.Errorf("sibling %d cycle expansion = %#v, want one finite cycle-closing child", i, sibling)
		}
	}
}

func TestBinaryObjectNodeCleansReferencePathAfterFailure(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
			{Type: 7},
		},
	}
	path := map[int]bool{99: true}
	_, err := binaryObjectNode(seq, 0, path, 0, lexer.Position{}, lexer.Position{}, 8)
	if err == nil {
		t.Fatal("expected unsupported nested object error")
	}
	if len(path) != 1 || !path[99] {
		t.Fatalf("reference path after failed expansion = %#v, want only pre-existing entry 99", path)
	}

	// Successful expansion must also remove only entries introduced by the
	// current call, leaving caller-owned path state untouched.
	successSequence := &lexer.BinaryObjectSequence{
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
			{Type: 1, Value: int64(42)},
		},
	}
	successPath := map[int]bool{99: true}
	successNode, err := binaryObjectNode(successSequence, 0, successPath, 1, lexer.Position{}, lexer.Position{}, 8)
	if err != nil {
		t.Fatalf("successful nested expansion: %v", err)
	}
	if successNode.Kind != ArrayNode || len(successNode.Children) != 1 ||
		successNode.Children[0].Token.Kind != lexer.Integer || successNode.Children[0].Token.Value != int64(42) {
		t.Fatalf("successful nested expansion = %#v", successNode)
	}
	if len(successPath) != 1 || !successPath[99] {
		t.Fatalf("reference path after successful expansion = %#v, want only pre-existing entry 99", successPath)
	}

	// The same cleanup contract applies when recursion terminates normally
	// by recognizing a back-edge rather than by reaching a scalar leaf.
	cycleSequence := &lexer.BinaryObjectSequence{
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 0, Length: 1}},
		},
	}
	cyclePath := map[int]bool{99: true}
	cycleNode, err := binaryObjectNode(cycleSequence, 0, cyclePath, 1, lexer.Position{}, lexer.Position{}, 8)
	if err != nil {
		t.Fatalf("successful cycle-closing expansion: %v", err)
	}
	if cycleNode.Kind != ArrayNode || len(cycleNode.Children) != 1 ||
		cycleNode.Children[0].Kind != ArrayNode || len(cycleNode.Children[0].Children) != 1 ||
		cycleNode.Children[0].Children[0].Kind != ArrayNode ||
		len(cycleNode.Children[0].Children[0].Children) != 0 {
		t.Fatalf("cycle-closing expansion = %#v", cycleNode)
	}
	if len(cyclePath) != 1 || !cyclePath[99] {
		t.Fatalf("reference path after cycle-closing expansion = %#v, want only pre-existing entry 99", cyclePath)
	}
}

func TestBinaryObjectNodeDepthBoundary(t *testing.T) {
	position := lexer.Position{Offset: 11, Line: 2, Column: 4}
	seq := &lexer.BinaryObjectSequence{
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
			{Type: 1, Value: int64(7)},
		},
	}

	node, err := binaryObjectNode(seq, 0, make(map[int]bool), 1, position, position, 2)
	if err != nil {
		t.Fatalf("nested arrays at depth limit should parse: %v", err)
	}
	if node.Kind != ArrayNode || len(node.Children) != 1 ||
		node.Children[0].Kind != ArrayNode || len(node.Children[0].Children) != 1 ||
		node.Children[0].Children[0].Token.Kind != lexer.Integer {
		t.Fatalf("nested arrays at depth limit produced unexpected AST: %#v", node)
	}

	_, err = binaryObjectNode(seq, 0, make(map[int]bool), 1, position, position, 1)
	syntaxErr, ok := err.(*SyntaxError)
	if !ok {
		t.Fatalf("depth overflow error = %#v, want *SyntaxError", err)
	}
	if syntaxErr.Message != "binary object nesting depth exceeded" {
		t.Fatalf("depth overflow message = %q", syntaxErr.Message)
	}
	if syntaxErr.Position != position {
		t.Fatalf("depth overflow position = %+v, want %+v", syntaxErr.Position, position)
	}
}

func TestBinaryObjectNodeErrorsPreserveSourcePosition(t *testing.T) {
	position := lexer.Position{Offset: 17, Line: 3, Column: 5}
	tests := []struct {
		name  string
		seq   *lexer.BinaryObjectSequence
		index int
		depth int
		limit int
	}{
		{name: "nil-sequence", seq: nil, index: 0, depth: 1, limit: 8},
		{name: "index-out-of-range", seq: &lexer.BinaryObjectSequence{}, index: 0, depth: 1, limit: 8},
		{name: "unsupported-type", seq: &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{{Type: 7}}}, index: 0, depth: 1, limit: 8},
		{name: "invalid-array-reference", seq: &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{{Type: 9, Value: "invalid"}}}, index: 0, depth: 1, limit: 8},
		{name: "negative-array-reference", seq: &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{{Type: 9, Value: lexer.BinaryArrayReference{Offset: -1, Length: 1}}}}, index: 0, depth: 1, limit: 8},
		{name: "array-reference-out-of-range", seq: &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}}}}, index: 0, depth: 1, limit: 8},
		{name: "array-depth-exceeded", seq: &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{{Type: 9, Value: lexer.BinaryArrayReference{Offset: 0, Length: 0}}}}, index: 0, depth: 2, limit: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := binaryObjectNode(tt.seq, tt.index, make(map[int]bool), tt.depth, position, lexer.Position{}, tt.limit)
			syntaxErr, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("error = %#v, want *SyntaxError", err)
			}
			if syntaxErr.Position != position {
				t.Fatalf("error position = %+v, want %+v", syntaxErr.Position, position)
			}
		})
	}
}

func TestParseMissingEOFReportsEndPosition(t *testing.T) {
	tokens, err := lexer.New([]byte("42\n/name")).All()
	if err != nil {
		t.Fatal(err)
	}
	tokens = tokens[:len(tokens)-1] // Remove EOF while retaining the final token.
	_, err = New(tokens).Parse()
	syntaxErr, ok := err.(*SyntaxError)
	if !ok {
		t.Fatalf("error = %#v, want *SyntaxError", err)
	}
	want := lexer.Position{Offset: 8, Line: 2, Column: 6}
	if syntaxErr.Position != want {
		t.Fatalf("missing-EOF position = %+v, want %+v", syntaxErr.Position, want)
	}
	if syntaxErr.Message != "token stream is missing EOF" {
		t.Fatalf("message = %q", syntaxErr.Message)
	}
}


func TestParseUnterminatedCompositesReportEndPosition(t *testing.T) {
	for _, source := range []string{"[", "{", "<<"} {
		t.Run(source, func(t *testing.T) {
			tokens, err := lexer.New([]byte(source)).All()
			if err != nil {
				t.Fatal(err)
			}
			_, err = New(tokens).Parse()
			syntaxErr, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("error = %#v, want *SyntaxError", err)
			}
			want := lexer.Position{Offset: len(source), Line: 1, Column: len(source) + 1}
			if syntaxErr.Position != want {
				t.Fatalf("unterminated position = %+v, want %+v", syntaxErr.Position, want)
			}
		})
	}

	for _, source := range []string{"[", "{", "<<"} {
		t.Run("missing-EOF-"+source, func(t *testing.T) {
			tokens, err := lexer.New([]byte(source)).All()
			if err != nil {
				t.Fatal(err)
			}
			tokens = tokens[:len(tokens)-1]
			_, err = New(tokens).Parse()
			syntaxErr, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("error = %#v, want *SyntaxError", err)
			}
			want := lexer.Position{Offset: len(source), Line: 1, Column: len(source) + 1}
			if syntaxErr.Position != want {				t.Fatalf("truncated composite position = %+v, want %+v", syntaxErr.Position, want)
			}
		})
	}
}


func TestParseUnterminatedCompositePositionsAfterNestedContent(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "array", source: "[1\n2"},
		{name: "procedure", source: "{1\n2"},
		{name: "dictionary", source: "<< /a 1\n/b 2"},
	}
	for _, tt := range tests {
		t.Run(tt.name+"/with-EOF", func(t *testing.T) {
			tokens, err := lexer.New([]byte(tt.source)).All()
			if err != nil {
				t.Fatal(err)
			}
			want := tokens[len(tokens)-1].Start
			_, err = New(tokens).Parse()
			syntaxErr, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("error = %#v, want *SyntaxError", err)
			}
			if syntaxErr.Position != want {
				t.Fatalf("position = %+v, want EOF start %+v", syntaxErr.Position, want)
			}
		})
		t.Run(tt.name+"/without-EOF", func(t *testing.T) {
			tokens, err := lexer.New([]byte(tt.source)).All()
			if err != nil {
				t.Fatal(err)
			}
			tokens = tokens[:len(tokens)-1]
			want := tokens[len(tokens)-1].End
			_, err = New(tokens).Parse()
			syntaxErr, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("error = %#v, want *SyntaxError", err)
			}
			if syntaxErr.Position != want {
				t.Fatalf("position = %+v, want final token end %+v", syntaxErr.Position, want)
			}
		})
	}
}


func TestParseRejectsInvalidHomogeneousNumberArrayElements(t *testing.T) {
	tests := []struct {
		name  string
		value any
	}{
		{name: "string", value: "12"},
		{name: "nil", value: nil},
		{name: "unsigned integer", value: uint64(12)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := []lexer.Token{
				{Kind: lexer.HomogeneousNumberArray, Value: []any{tt.value}, Start: lexer.Position{Line: 1, Column: 1}},
				{Kind: lexer.EOF},
			}
			_, err := New(tokens).Parse()
			syntaxErr, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("error = %#v, want *SyntaxError", err)
			}
			if syntaxErr.Message != "invalid homogeneous number array element" {
				t.Fatalf("message = %q", syntaxErr.Message)
			}
		})
	}
}


func TestParseBinaryObjectSequenceRejectsMismatchedObjectPayloadTypes(t *testing.T) {
	tests := []struct {
		name string
		obj lexer.BinaryObject
		wantMessage string
	}{
		{name: "null payload", obj: lexer.BinaryObject{Type: 0, Value: "not null"}, wantMessage: "binary object type 0 has invalid payload"},
		{name: "integer payload", obj: lexer.BinaryObject{Type: 1, Value: "42"}, wantMessage: "binary integer object has invalid payload"},
		{name: "real payload", obj: lexer.BinaryObject{Type: 2, Value: int64(42)}, wantMessage: "binary real object has invalid payload"},
		{name: "name payload", obj: lexer.BinaryObject{Type: 3, Value: int64(42)}, wantMessage: "binary name object type 3 has invalid payload"},
		{name: "boolean payload", obj: lexer.BinaryObject{Type: 4, Value: "true"}, wantMessage: "binary boolean object has invalid payload"},
		{name: "string payload", obj: lexer.BinaryObject{Type: 5, Value: []byte("text")}, wantMessage: "binary string object has invalid payload"},
		{name: "immediately evaluated name payload", obj: lexer.BinaryObject{Type: 6, Value: false}, wantMessage: "binary name object type 6 has invalid payload"},
		{name: "array payload", obj: lexer.BinaryObject{Type: 9, Value: "[]"}, wantMessage: "invalid binary array reference"},
		{name: "mark payload", obj: lexer.BinaryObject{Type: 10, Value: true}, wantMessage: "binary object type 10 has invalid payload"},
	}
	position := lexer.Position{Offset: 19, Line: 3, Column: 7}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seq := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: []lexer.BinaryObject{tt.obj}}
			tokens := []lexer.Token{
				{Kind: lexer.BinaryObjectSequence, Value: seq, Start: position},
				{Kind: lexer.EOF},
			}
			_, err := New(tokens).Parse()
			syntaxErr, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("error = %#v, want *SyntaxError", err)
			}
			if syntaxErr.Message != tt.wantMessage {
				t.Errorf("message = %q, want %q", syntaxErr.Message, tt.wantMessage)
			}
			if syntaxErr.Position != position {
				t.Errorf("position = %+v, want %+v", syntaxErr.Position, position)
			}
		})
	}
}

func TestParseBinaryArrayReferenceBounds(t *testing.T) {
	tests := []struct {
		name string
		ref  lexer.BinaryArrayReference
	}{
		{name: "negative offset", ref: lexer.BinaryArrayReference{Offset: -1, Length: 1}},
		{name: "negative length", ref: lexer.BinaryArrayReference{Offset: 0, Length: -1}},
		{name: "offset beyond records", ref: lexer.BinaryArrayReference{Offset: 3, Length: 0}},
		{name: "range exceeds records", ref: lexer.BinaryArrayReference{Offset: 1, Length: 2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seq := &lexer.BinaryObjectSequence{
				TopLevelCount: 1,
				Objects: []lexer.BinaryObject{
					{Type: 9, Value: tt.ref},
					{Type: 1, Value: int64(42)},
				},
			}
			tokens := []lexer.Token{{Kind: lexer.BinaryObjectSequence, Value: seq}, {Kind: lexer.EOF}}
			if _, err := New(tokens).Parse(); err == nil {
				t.Fatalf("reference %+v should be rejected", tt.ref)
			}
		})
	}
}

func TestParseBinaryArrayReferenceAtEndWithZeroLength(t *testing.T) {
	tests := []struct {
		name   string
		offset int
	}{
		{name: "object table start", offset: 0},
		{name: "inside object table", offset: 1},
		{name: "exact object table end", offset: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seq := &lexer.BinaryObjectSequence{
				TopLevelCount: 1,
				Objects: []lexer.BinaryObject{
					{Type: 9, Value: lexer.BinaryArrayReference{Offset: tt.offset, Length: 0}},
					{Type: 1, Value: int64(42)},
				},
			}
			tokens := []lexer.Token{{Kind: lexer.BinaryObjectSequence, Value: seq}, {Kind: lexer.EOF}}
			program, err := New(tokens).Parse()
			if err != nil {
				t.Fatalf("empty reference at offset %d should be valid: %v", tt.offset, err)
			}
			if len(program.Nodes) != 1 || len(program.Nodes[0].Children) != 1 {
				t.Fatalf("program shape = %#v", program.Nodes)
			}
			array := program.Nodes[0].Children[0]
			ref, ok := array.Token.Value.(lexer.BinaryArrayReference)
			if array.Kind != ArrayNode || len(array.Children) != 0 || !ok ||
				ref.Offset != tt.offset || ref.Length != 0 {
				t.Fatalf("empty array node = %#v; want offset %d length 0", array, tt.offset)
			}
		})
	}
}

func TestParseBinaryArraySharedReferenceExpandsIndependently(t *testing.T) {
	shared := lexer.BinaryArrayReference{Offset: 2, Length: 1}
	seq := &lexer.BinaryObjectSequence{
		TopLevelCount: 2,
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: shared},
			{Type: 9, Value: shared},
			{Type: 1, Value: int64(42)},
		},
	}
	tokens := []lexer.Token{{Kind: lexer.BinaryObjectSequence, Value: seq}, {Kind: lexer.EOF}}
	program, err := New(tokens).Parse()
	if err != nil {
		t.Fatal(err)
	}
	children := program.Nodes[0].Children
	if len(children) != 2 {
		t.Fatalf("top-level child count = %d, want 2", len(children))
	}
	for i, child := range children {
		if child.Kind != ArrayNode || len(child.Children) != 1 ||
			child.Children[0].Token.Kind != lexer.Integer || child.Children[0].Token.Value != int64(42) {
			t.Errorf("shared reference expansion %d = %#v", i, child)
		}
	}
}


func TestParseBinaryObjectSequencePreservesNameExecutionAttributes(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{
		TopLevelCount: 6,
		Objects: []lexer.BinaryObject{
			{Type: 3, Executable: false, Length: 0xffff, Value: lexer.EncodedSystemName{Index: 1, Literal: true}},
			{Type: 3, Executable: true, Length: 0xffff, Value: lexer.EncodedSystemName{Index: 2}},
			{Type: 3, Executable: false, Value: "literalName"},
			{Type: 3, Executable: true, Value: "add"},
			{Type: 6, Executable: false, Value: "currentfile"},
			{Type: 6, Executable: true, Value: "immediateName"},
		},
	}
	tokens := []lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: seq},
		{Kind: lexer.EOF},
	}
	program, err := New(tokens).Parse()
	if err != nil {
		t.Fatal(err)
	}
	if len(program.Nodes) != 1 || len(program.Nodes[0].Children) != 6 {
		t.Fatalf("BOS AST = %#v", program.Nodes)
	}
	want := []struct {
		kind  lexer.Kind
		value any
	}{
		{lexer.EncodedName, lexer.EncodedSystemName{Index: 1, Literal: true}},
		{lexer.EncodedName, lexer.EncodedSystemName{Index: 2}},
		{lexer.LiteralName, "literalName"},
		{lexer.Name, "add"},
		{lexer.ImmediatelyEvaluatedName, "currentfile"},
		{lexer.ImmediatelyEvaluatedName, "immediateName"},
	}
	for i, expected := range want {
		got := program.Nodes[0].Children[i].Token
		if got.Kind != expected.kind || got.Value != expected.value {
			t.Errorf("name object %d = (%s, %#v), want (%s, %#v)",
				i, got.Kind, got.Value, expected.kind, expected.value)
		}
		if i == 5 && program.Nodes[0].Children[i].Executable {
			t.Error("Type 6 string name inherited executable attribute; want false")
		}
	}
}

func TestBinaryObjectNodeRejectsUnsupportedObjectTypes(t *testing.T) {
	// Binary object type codes are bytes. Exercise the entire unsupported
	// upper half as well as the reserved codes between the defined types.
	for code := 7; code <= 255; code++ {
		if code == 9 || code == 10 {
			continue
		}
		objectType := byte(code)
		t.Run(fmt.Sprintf("type-%d", code), func(t *testing.T) {
			seq := &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{{Type: objectType}}}
			_, err := binaryObjectNode(seq, 0, map[int]bool{}, 0, lexer.Position{Line: 3, Column: 5}, lexer.Position{Line: 3, Column: 6}, 16)
			syntaxErr, ok := err.(*SyntaxError)
			if !ok || syntaxErr.Message != fmt.Sprintf("unsupported binary object type %d", code) {
				t.Fatalf("error = %#v, want unsupported type %d", err, code)
			}
		})
	}
}

func TestBinaryObjectNodeRejectsNegativeAndPastEndIndices(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{{Type: 1, Value: int64(1)}}}
	for _, index := range []int{-1, len(seq.Objects)} {
		if _, err := binaryObjectNode(seq, index, map[int]bool{}, 0, lexer.Position{}, lexer.Position{}, 16); err == nil {
			t.Errorf("index %d should be rejected", index)
		}
	}
}

func TestBinaryObjectNodeRejectsNilSequence(t *testing.T) {
	_, err := binaryObjectNode(nil, 0, nil, 0, lexer.Position{Line: 1, Column: 1}, lexer.Position{}, 16)
	syntaxErr, ok := err.(*SyntaxError)
	if !ok || syntaxErr.Message != "invalid binary object sequence payload" {
		t.Fatalf("error = %#v, want invalid sequence payload", err)
	}
}

func TestBinaryObjectNodeAcceptsNilReferencePath(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{
		{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
		{Type: 1, Value: int64(42)},
	}}
	node, err := binaryObjectNode(seq, 0, nil, 0, lexer.Position{}, lexer.Position{}, 16)
	if err != nil {
		t.Fatalf("nil recursion path should be initialized safely: %v", err)
	}
	if node.Kind != ArrayNode || len(node.Children) != 1 || node.Children[0].Token.Value != int64(42) {
		t.Fatalf("materialized node = %#v", node)
	}
}

func TestParseNilParserReturnsSyntaxError(t *testing.T) {
	var p *Parser
	program, err := p.Parse()
	if program != nil {
		t.Fatalf("program = %#v, want nil", program)
	}
	syntaxErr, ok := err.(*SyntaxError)
	if !ok || syntaxErr.Message != "nil parser" {
		t.Fatalf("error = %#v, want nil parser SyntaxError", err)
	}
}

func TestNewSnapshotsTokenSliceBeforeParsing(t *testing.T) {
	tokens, err := lexer.New([]byte("42 /name")).All()
	if err != nil {
		t.Fatal(err)
	}
	parser := New(tokens)
	// New promises an independent token-slice snapshot. Mutating the caller's
	// slice after construction must not change the program being parsed.
	tokens[0] = lexer.Token{Kind: lexer.Integer, Text: "99", Value: int64(99)}
	tokens[1] = lexer.Token{Kind: lexer.Integer, Text: "7", Value: int64(7)}
	program, err := parser.Parse()
	if err != nil {
		t.Fatal(err)
	}
	if len(program.Nodes) != 2 {
		t.Fatalf("parsed node count = %d, want 2", len(program.Nodes))
	}
	if program.Nodes[0].Token.Kind != lexer.Integer || program.Nodes[0].Token.Value != int64(42) {
		t.Fatalf("first node reflects caller mutation: %#v", program.Nodes[0])
	}
	if program.Nodes[1].Token.Kind != lexer.LiteralName || program.Nodes[1].Token.Value != "name" {
		t.Fatalf("second node reflects caller mutation: %#v", program.Nodes[1])
	}
}

func TestParseCachesSuccessfulResult(t *testing.T) {
	tokens, err := lexer.New([]byte("[1]")).All()
	if err != nil {
		t.Fatal(err)
	}
	p := New(tokens)
	first, firstErr := p.Parse()
	if firstErr != nil {
		t.Fatal(firstErr)
	}
	second, secondErr := p.Parse()
	if secondErr != nil {
		t.Fatal(secondErr)
	}
	if first != second {
		t.Fatalf("repeated Parse returned different Program pointers: %p and %p", first, second)
	}
}

func TestParseCachesFailureAfterConsumingTokens(t *testing.T) {
	tokens, err := lexer.New([]byte("[1")).All()
	if err != nil {
		t.Fatal(err)
	}
	p := New(tokens)
	first, firstErr := p.Parse()
	if firstErr == nil || first != nil {
		t.Fatalf("first Parse = (%#v, %v), want nil program and error", first, firstErr)
	}
	second, secondErr := p.Parse()
	if secondErr == nil || second != nil {
		t.Fatalf("second Parse = (%#v, %v), want nil program and error", second, secondErr)
	}
	if firstErr != secondErr {
		t.Fatalf("repeated Parse returned different errors: %v and %v", firstErr, secondErr)
	}
}

func TestParseConcurrentCallsShareCachedResult(t *testing.T) {
	tokens, err := lexer.New([]byte("[1 {2}]")).All()
	if err != nil { t.Fatal(err) }
	p := New(tokens)
	const callers = 16
	results := make(chan *Program, callers)
	errors := make(chan error, callers)
	var wg sync.WaitGroup
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			program, parseErr := p.Parse()
			results <- program
			errors <- parseErr
		}()
	}
	wg.Wait()
	close(results)
	close(errors)
	var first *Program
	for program := range results {
		if program == nil { t.Fatal("concurrent Parse returned nil program") }
		if first == nil { first = program } else if first != program { t.Fatal("concurrent Parse calls returned different Program pointers") }
	}
	for parseErr := range errors { if parseErr != nil { t.Fatalf("concurrent Parse error: %v", parseErr) } }
	if p.pos != len(tokens) {
		t.Errorf("parser cursor after concurrent successful Parse calls = %d, want end of stream %d", p.pos, len(tokens))
	}
	repeated, repeatedErr := p.Parse()
	if repeatedErr != nil {
		t.Fatalf("repeated Parse() error = %v, want cached success", repeatedErr)
	}
	if repeated != first {
		t.Errorf("repeated Parse() program = %p, want cached program %p", repeated, first)
	}
	if p.pos != len(tokens) {
		t.Errorf("parser cursor after cached successful Parse = %d, want unchanged end of stream %d", p.pos, len(tokens))
	}
}


func TestParseBinaryObjectSequenceRejectsMalformedPayloads(t *testing.T) {
	var typedNil *lexer.BinaryObjectSequence
	tests := []struct {
		name string
		value any
	}{
		{name: "nil-interface", value: nil},
		{name: "typed-nil", value: typedNil},
		{name: "wrong-payload-type", value: "not a binary object sequence"},
		{name: "negative-top-level-count", value: &lexer.BinaryObjectSequence{TopLevelCount: -1}},
		{name: "top-level-count-exceeds-records", value: &lexer.BinaryObjectSequence{TopLevelCount: 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := []lexer.Token{
				{Kind: lexer.BinaryObjectSequence, Value: tt.value, Start: lexer.Position{Offset: 4, Line: 2, Column: 3}},
				{Kind: lexer.EOF},
			}
			_, err := New(tokens).Parse()
			syntaxErr, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("error = %T (%v), want *SyntaxError", err, err)
			}
			if syntaxErr.Message != "invalid binary object sequence payload" {
				t.Errorf("message = %q, want invalid binary object sequence payload", syntaxErr.Message)
			}
			if syntaxErr.Position != (lexer.Position{Offset: 4, Line: 2, Column: 3}) {
				t.Errorf("position = %+v, want binary token start", syntaxErr.Position)
			}
		})
	}
}


func TestParseObjectRejectsEOFDirectly(t *testing.T) {
	p := New([]lexer.Token{{Kind: lexer.EOF}})
	_, err := p.parseObject()
	syntaxErr, ok := err.(*SyntaxError)
	if !ok || syntaxErr.Message != "unexpected EOF" {
		t.Fatalf("parseObject EOF error = %#v, want unexpected EOF syntax error", err)
	}
}


func TestParseBinaryObjectSequenceOverlappingArrayRanges(t *testing.T) {
	payload := []byte{}
	appendRecord := func(record []byte) { payload = append(payload, record...) }
	appendRecord([]byte{9, 0, 0, 2, 0, 0, 0, 8})  // records [1, 3)
	appendRecord([]byte{9, 0, 0, 2, 0, 0, 0, 16}) // records [2, 4)
	appendRecord([]byte{9, 0, 0, 1, 0, 0, 0, 32}) // record [4, 5)
	appendRecord([]byte{1, 0, 0, 0, 0, 0, 0, 22})
	appendRecord([]byte{1, 0, 0, 0, 0, 0, 0, 11})
	source := append([]byte{128, 2, 0, 44}, payload...)
	tokens, err := lexer.New(source).All()
	if err != nil {
		t.Fatalf("lex overlapping BOS arrays: %v", err)
	}
	program, err := New(tokens).Parse()
	if err != nil {
		t.Fatalf("parse overlapping BOS arrays: %v", err)
	}
	if len(program.Nodes) != 1 || len(program.Nodes[0].Children) != 2 {
		t.Fatalf("BOS root = %#v", program.Nodes)
	}
	first, second := program.Nodes[0].Children[0], program.Nodes[0].Children[1]
	if first.Kind != ArrayNode || len(first.Children) != 2 ||
		first.Children[0].Kind != ArrayNode || len(first.Children[0].Children) != 2 ||
		first.Children[0].Children[0].Kind != ArrayNode ||
		len(first.Children[0].Children[0].Children) != 1 ||
		first.Children[0].Children[0].Children[0].Token.Value != int64(11) ||
		first.Children[0].Children[1].Token.Value != int64(22) ||
		first.Children[1].Kind != ArrayNode || len(first.Children[1].Children) != 1 ||
		first.Children[1].Children[0].Token.Value != int64(11) {
		t.Fatalf("first overlapping range = %#v", first)
	}
	if second.Kind != ArrayNode || len(second.Children) != 2 ||
		second.Children[0].Kind != ArrayNode || len(second.Children[0].Children) != 1 ||
		second.Children[0].Children[0].Token.Value != int64(11) ||
		second.Children[1].Token.Value != int64(22) {
		t.Fatalf("second overlapping range = %#v", second)
	}

	// The same nested record is expanded through three overlapping paths.
	// Mutating one materialization must not alter either sibling copy.
	first.Children[0].Children[0].Children[0].Token.Value = int64(99)
	if first.Children[1].Children[0].Token.Value != int64(11) ||
		second.Children[0].Children[0].Token.Value != int64(11) {
		t.Fatalf("shared nested record materializations alias: first=%#v second=%#v", first, second)
	}
}

func TestParsePreservesHighByteNameSource(t *testing.T) {
	source := []byte{0xa0, 0xff}
	tokens, err := lexer.New(source).All()
	if err != nil {
		t.Fatalf("lex high-byte name: %v", err)
	}
	program, err := New(tokens).Parse()
	if err != nil {
		t.Fatalf("parse high-byte name: %v", err)
	}
	if len(program.Nodes) != 1 {
		t.Fatalf("top-level node count = %d, want 1", len(program.Nodes))
	}
	node := program.Nodes[0]
	want := string(source)
	if node.Kind != AtomNode || node.Token.Kind != lexer.Name || node.Token.Value != want || node.Token.Text != want {
		t.Fatalf("high-byte name node = %#v, want original byte spelling", node)
	}
}

// TestParseBinaryObjectSequenceAcceptsArrayAtExactDepthLimit ensures the
// maximum depth is inclusive for a referenced array and that scalar leaves
// do not consume additional composite nesting depth.
func TestParseBinaryObjectSequenceAcceptsArrayAtExactDepthLimit(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
			{Type: 1, Value: int64(42)},
		},
	}
	tokens := []lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: seq},
		{Kind: lexer.EOF},
	}
	program, err := NewWithMaxDepth(tokens, 2).Parse()
	if err != nil {
		t.Fatalf("array at the exact composite depth limit should parse: %v", err)
	}
	if len(program.Nodes) != 1 || len(program.Nodes[0].Children) != 1 {
		t.Fatalf("unexpected BOS program shape: %#v", program)
	}
	array := program.Nodes[0].Children[0]
	if array.Kind != ArrayNode || len(array.Children) != 1 ||
		array.Children[0].Token.Kind != lexer.Integer ||
		array.Children[0].Token.Value != int64(42) {
		t.Fatalf("exact-depth array materialized incorrectly: %#v", array)
	}
}


// TestParseEmptyHomogeneousArrayAtDepthLimit covers the empty representation
// and confirms a top-level homogeneous array is accepted at depth one.
func TestParseEmptyBOSArrayReferenceDepthBoundary(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 0}},
		},
	}
	tokens := []lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: seq},
		{Kind: lexer.EOF},
	}
	if _, err := NewWithMaxDepth(tokens, 1).Parse(); err == nil {
		t.Fatal("empty referenced array must count as a nested composite at depth 1")
	}
	program, err := NewWithMaxDepth(tokens, 2).Parse()
	if err != nil {
		t.Fatalf("depth 2 should accept an empty referenced array: %v", err)
	}
	if len(program.Nodes) != 1 || len(program.Nodes[0].Children) != 1 {
		t.Fatalf("program = %#v, want one root with one empty child array", program)
	}
	child := program.Nodes[0].Children[0]
	if child.Kind != ArrayNode || len(child.Children) != 0 {
		t.Fatalf("referenced empty array = %#v", child)
	}
	ref, ok := child.Token.Value.(lexer.BinaryArrayReference)
	if !ok || ref.Offset != 1 || ref.Length != 0 {
		t.Fatalf("empty reference metadata = %#v", child.Token.Value)
	}
}

func TestParseRejectsEmptyBinaryObjectSequence(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{
		TopLevelCount: 0,
		Objects:       []lexer.BinaryObject{},
	}
	position := lexer.Position{Offset: 7, Line: 2, Column: 3}
	tokens := []lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: seq, Start: position},
		{Kind: lexer.EOF},
	}
	_, err := NewWithMaxDepth(tokens, 1).Parse()
	syntaxErr, ok := err.(*SyntaxError)
	if !ok {
		t.Fatalf("Parse() error = %#v, want *SyntaxError", err)
	}
	if syntaxErr.Message != "invalid binary object sequence payload" {
		t.Errorf("message = %q, want invalid binary object sequence payload", syntaxErr.Message)
	}
	if syntaxErr.Position != position {
		t.Errorf("position = %+v, want %+v", syntaxErr.Position, position)
	}
}

func TestParseEmptyHomogeneousArrayAtDepthLimit(t *testing.T) {
	tokens := []lexer.Token{
		{Kind: lexer.HomogeneousNumberArray, Value: []any{}},
		{Kind: lexer.EOF},
	}
	program, err := NewWithMaxDepth(tokens, 1).Parse()
	if err != nil {
		t.Fatalf("empty homogeneous array at depth one should parse: %v", err)
	}
	if len(program.Nodes) != 1 || program.Nodes[0].Kind != ArrayNode ||
		program.Nodes[0].Token.Kind != lexer.HomogeneousNumberArray ||
		len(program.Nodes[0].Children) != 0 {
		t.Fatalf("empty homogeneous array AST = %#v", program.Nodes)
	}
}


func TestParseConcurrentCallsShareCachedFailure(t *testing.T) {
	tokens, err := lexer.New([]byte("{1")).All()
	if err != nil {
		t.Fatal(err)
	}
	p := New(tokens)
	const callers = 16
	results := make(chan error, callers)
	var wg sync.WaitGroup
	for i := 0; i < callers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, parseErr := p.Parse()
			results <- parseErr
		}()
	}
	wg.Wait()
	close(results)

	var first error
	for parseErr := range results {
		if parseErr == nil {
			t.Fatal("concurrent Parse unexpectedly succeeded")
		}
		if first == nil {
			first = parseErr
			continue
		}
		if parseErr != first {
			t.Fatalf("concurrent Parse returned distinct cached errors: %p and %p", first, parseErr)
		}
	}
	if syntaxErr, ok := first.(*SyntaxError); !ok || syntaxErr.Message != "unterminated composite; expected }" {
		t.Fatalf("cached error = %#v, want unterminated procedure SyntaxError", first)
	}
}

// FuzzParserArbitraryTokenStreams exercises parser validation independently of
// the lexer. This reaches malformed token payloads and delimiter sequences
// that cannot be produced by a well-behaved lexer.
func FuzzParserArbitraryTokenStreams(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{byte(lexer.ArrayStart), byte(lexer.ArrayEnd)},
		{byte(lexer.ProcedureStart), byte(lexer.DictionaryStart), byte(lexer.ArrayEnd)},
		{byte(lexer.ArrayStart), byte(lexer.ProcedureStart), byte(lexer.DictionaryStart), byte(lexer.DictionaryEnd), byte(lexer.ProcedureEnd), byte(lexer.ArrayEnd)},
		{byte(lexer.Integer), byte(lexer.Real), byte(lexer.Name), byte(lexer.LiteralName), byte(lexer.String)},
		{byte(lexer.ImmediatelyEvaluatedName), byte(lexer.Boolean), byte(lexer.EncodedName), byte(lexer.Null), byte(lexer.Mark)},
		{byte(lexer.BinaryObjectSequence), 0xff},
		{byte(lexer.BinaryObjectSequence), 1},
		{byte(lexer.BinaryObjectSequence), 8},
		{byte(lexer.BinaryObjectSequence), 41},
		{byte(lexer.BinaryObjectSequence), 117}, // valid top-level array reference to an integer
		{byte(lexer.BinaryObjectSequence), 161}, // valid top-level array reference to the following integer
		{byte(lexer.BinaryObjectSequence), 172}, // self-referential top-level array with a valid second root
		{byte(lexer.BinaryObjectSequence), 62},  // empty array reference exactly at the sequence end
		{byte(lexer.HomogeneousNumberArray), 0x7f},
		{byte(lexer.EOF), byte(lexer.Integer)},
		// Unterminated composites legitimately stop at the final EOF token.
		{byte(lexer.ArrayStart)},
		{byte(lexer.ProcedureStart)},
		{byte(lexer.DictionaryStart)},
		{byte(lexer.ArrayStart), byte(lexer.ProcedureStart)},
		{byte(lexer.DictionaryStart), byte(lexer.ArrayStart)},
		{byte(lexer.Kind(255))},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, data []byte) {
		tokens := make([]lexer.Token, 0, len(data)+1)
		for i, value := range data {
			kind := lexer.Kind(value)
			token := lexer.Token{
				Kind:  kind,
				Start: lexer.Position{Offset: i, Line: 1, Column: i + 1},
				End:   lexer.Position{Offset: i + 1, Line: 1, Column: i + 2},
			}
			switch kind {
			case lexer.BinaryObjectSequence:
				// Use following input bytes as payload selectors. The current
				// byte is fixed by the BOS token kind, so deriving all metadata
				// from it would accidentally exercise only one object shape.
				selector := byte(i * 37)
				if i+1 < len(data) {
					selector = data[i+1]
				}
				objectType := []byte{0, 1, 2, 3, 4, 5, 6, 9, 10, 7, 255}[int(selector)%11]
				object := lexer.BinaryObject{Type: objectType}
				switch objectType {
				case 0, 10:
					object.Value = nil
				case 1:
					object.Value = int64(value)
				case 2:
					object.Value = float64(value)
				case 3, 5, 6:
					object.Value = string([]byte{value})
				case 4:
					object.Value = value%2 == 0
				case 9:
					references := []lexer.BinaryArrayReference{
						{Offset: 0, Length: 1}, // self-reference
						{Offset: 1, Length: 1}, // valid child
						{Offset: 2, Length: 0}, // empty reference at end
						{Offset: 2, Length: 1}, // out-of-range child
					}
					object.Value = references[int(selector)%len(references)]
				default:
					object.Value = int64(value)
				}
				topLevelCounts := []int{-1, 0, 1, 2, 3}
				token.Value = &lexer.BinaryObjectSequence{
					TopLevelCount: topLevelCounts[int(selector)%len(topLevelCounts)],
					Objects: []lexer.BinaryObject{
						object,
						{Type: 1, Value: int64(value)},
					},
				}
			case lexer.HomogeneousNumberArray:
				if value%2 == 0 {
					token.Value = []any{int64(value), float64(value)}
				} else {
					token.Value = []any{int64(value), float64(value), "invalid"}
				}
			}
			tokens = append(tokens, token)
		}
		tokens = append(tokens, lexer.Token{
			Kind: lexer.EOF,
			Start: lexer.Position{Offset: len(data), Line: 1, Column: len(data) + 1},
			End:   lexer.Position{Offset: len(data), Line: 1, Column: len(data) + 1},
		})
		limit := 1
		if len(data) > 0 {
			limit = int(data[0]%8) + 1
		}
		p := NewWithMaxDepth(tokens, limit)
		program, err := p.Parse()
		firstPos, firstDepth := p.pos, p.depth
		if firstDepth != 0 {
			t.Fatalf("parser composite depth after Parse() = %d, want fully unwound depth 0 (err=%v)", firstDepth, err)
		}
		if err == nil && firstPos != len(tokens) {
			t.Fatalf("parser cursor after successful Parse() = %d, want complete token consumption %d", firstPos, len(tokens))
		}
		cachedProgram, cachedErr := p.Parse()
		if p.pos != firstPos || p.depth != firstDepth {
			t.Fatalf("repeated Parse() changed parser state: pos/depth = %d/%d, want %d/%d", p.pos, p.depth, firstPos, firstDepth)
		}
		if err != nil {
			if p.depth != 0 {
				t.Fatalf("parser composite depth after failed Parse() = %d, want 0 (err=%v)", p.depth, err)
			}
			if p.pos < 0 || p.pos >= len(p.tokens) {
				t.Fatalf("parser cursor after failed Parse() = %d, want a valid unconsumed failure token within %d tokens", p.pos, len(p.tokens))
			}
			current, ok := p.current()
			if !ok {
				t.Fatalf("current token after failed Parse() is unavailable at cursor %d", p.pos)
			}
			// EOF is a valid failure location for unterminated composites. If
			// parsing stops there, it must be the final token in the snapshot.
			if current.Kind == lexer.EOF && p.pos != len(p.tokens)-1 {
				t.Fatalf("failure cursor points to non-final EOF at %d of %d tokens", p.pos, len(p.tokens))
			}
			if program != nil {
				t.Fatalf("failed Parse() returned partial program %#v", program)
			}
			if cachedProgram != nil {
				t.Fatalf("cached failed Parse() returned partial program %#v", cachedProgram)
			}
			if cachedErr != err {
				t.Fatalf("cached Parse() error = %p, want identical cached error %p", cachedErr, err)
			}
			return
		}
		if cachedErr != nil {
			t.Fatalf("cached successful Parse() error = %v, want nil", cachedErr)
		}
		if cachedProgram != program {
			t.Fatalf("cached successful Parse() returned Program %p, want original %p", cachedProgram, program)
		}
		if program == nil {
			t.Fatal("successful parse returned a nil program")
		}
		var validate func(Node, int)
		validate = func(node Node, compositeDepth int) {
			t.Helper()
			if node.Kind != AtomNode {
				compositeDepth++
				if compositeDepth > limit {
					t.Fatalf("AST composite depth %d exceeds configured parser limit %d", compositeDepth, limit)
				}
			}
			if node.Token.Start.Offset > node.Token.End.Offset {
				t.Fatalf("AST node has inverted source span: start=%+v end=%+v", node.Token.Start, node.Token.End)
			}
			if node.Token.Kind == lexer.ArrayStart || node.Token.Kind == lexer.ProcedureStart || node.Token.Kind == lexer.DictionaryStart {
				_, isBOSArrayReference := node.Token.Value.(lexer.BinaryArrayReference)
				if !isBOSArrayReference {
					foundOpeningToken := false
					for _, sourceToken := range p.tokens {
						if sourceToken.Kind != node.Token.Kind || sourceToken.Start.Offset != node.Token.Start.Offset {
							continue
						}
						foundOpeningToken = true
						if !reflect.DeepEqual(node.Token, sourceToken) {
							t.Fatalf("composite node opening token = %#v, want exact parser input token %#v", node.Token, sourceToken)
						}
						break
					}
					if !foundOpeningToken {
						t.Fatalf("composite node opening token %v at offset %d is absent from parser input snapshot", node.Token.Kind, node.Token.Start.Offset)
					}
				}
			}
			wantExecutable := false
			switch node.Kind {
			case AtomNode:
				if len(node.Children) != 0 {
					t.Fatalf("atom node has children: %#v", node)
				}
				switch node.Token.Kind {
				case lexer.Integer, lexer.Real, lexer.Name, lexer.LiteralName,
					lexer.ImmediatelyEvaluatedName, lexer.String, lexer.Boolean,
					lexer.EncodedName, lexer.Null, lexer.Mark:
				default:
					t.Fatalf("atom node has non-atom token kind %v", node.Token.Kind)
				}
				wantExecutable = node.Token.Kind == lexer.Name
				if node.Token.Kind == lexer.EncodedName {
					encoded, ok := node.Token.Value.(lexer.EncodedSystemName)
					if !ok {
						t.Fatalf("encoded-name node has payload %T, want lexer.EncodedSystemName", node.Token.Value)
					}
					wantExecutable = !encoded.Literal
				}
			case ArrayNode:
				switch node.Token.Kind {
				case lexer.ArrayStart:
					// ASCII bracket arrays and generated BOS array references are literal.
					if reference, isBOSReference := node.Token.Value.(lexer.BinaryArrayReference); isBOSReference {
						wantExecutable = false
						if len(node.Children) != reference.Length {
							t.Fatalf("BOS array-reference child count = %d, want reference length %d", len(node.Children), reference.Length)
						}
					}
				case lexer.BinaryObjectSequence:
					wantExecutable = true
					sequence, ok := node.Token.Value.(*lexer.BinaryObjectSequence)
					if !ok || sequence == nil {
						t.Fatalf("BOS root array payload = %T, want non-nil *lexer.BinaryObjectSequence", node.Token.Value)
					}
					if len(node.Children) != sequence.TopLevelCount {
						t.Fatalf("BOS root array child count = %d, want declared top-level count %d", len(node.Children), sequence.TopLevelCount)
					}
				case lexer.HomogeneousNumberArray:
					wantExecutable = false
					values, ok := node.Token.Value.([]any)
					if !ok {
						t.Fatalf("homogeneous array payload = %T, want []any", node.Token.Value)
					}
					if len(node.Children) != len(values) {
						t.Fatalf("homogeneous array child count = %d, want payload length %d", len(node.Children), len(values))
					}
					for i, child := range node.Children {
						if child.Kind != AtomNode || (child.Token.Kind != lexer.Integer && child.Token.Kind != lexer.Real) {
							t.Fatalf("homogeneous array child %d = %#v, want numeric AtomNode", i, child)
						}
						if !reflect.DeepEqual(child.Token.Value, values[i]) {
							t.Fatalf("homogeneous array child %d Value = %#v, want payload value %#v", i, child.Token.Value, values[i])
						}
					}
				default:
					t.Fatalf("array node has invalid opening token kind %v", node.Token.Kind)
				}
			case ProcedureNode:
				if node.Token.Kind != lexer.ProcedureStart {
					t.Fatalf("procedure node has opening token kind %v", node.Token.Kind)
				}
				wantExecutable = true
			case DictionaryNode:
				if node.Token.Kind != lexer.DictionaryStart {
					t.Fatalf("dictionary node has opening token kind %v", node.Token.Kind)
				}
			default:
				t.Fatalf("unknown AST node kind %d", node.Kind)
			}
			if node.Executable != wantExecutable {
				t.Fatalf("node kind/token %d/%v Executable = %t, want %t", node.Kind, node.Token.Kind, node.Executable, wantExecutable)
			}
			previousChildOffset := -1
			for i, child := range node.Children {
				if child.Token.Start.Offset < previousChildOffset {
					t.Fatalf("node %v child %d starts at offset %d before previous sibling offset %d", node.Kind, i, child.Token.Start.Offset, previousChildOffset)
				}
				previousChildOffset = child.Token.Start.Offset
				validate(child, compositeDepth)
			}
		}
		previousTopLevelOffset := -1
		for i, node := range program.Nodes {
			if node.Token.Start.Offset < previousTopLevelOffset {
				t.Fatalf("top-level node %d starts at offset %d before previous sibling offset %d", i, node.Token.Start.Offset, previousTopLevelOffset)
			}
			previousTopLevelOffset = node.Token.Start.Offset
			validate(node, 0)
			if node.Token.Kind == lexer.BinaryObjectSequence {
				sequence := node.Token.Value.(*lexer.BinaryObjectSequence)
				var validateBOSObject func(Node, int, map[int]bool)
				validateBOSObject = func(materialized Node, objectIndex int, path map[int]bool) {
					t.Helper()
					if objectIndex < 0 || objectIndex >= len(sequence.Objects) {
						t.Fatalf("BOS AST references object index %d outside %d records", objectIndex, len(sequence.Objects))
					}
					object := sequence.Objects[objectIndex]
					wantKind := lexer.Null
					switch object.Type {
					case 0:
						wantKind = lexer.Null
					case 1:
						wantKind = lexer.Integer
					case 2:
						wantKind = lexer.Real
					case 3:
						switch object.Value.(type) {
						case lexer.EncodedSystemName:
							wantKind = lexer.EncodedName
						default:
							if object.Executable {
								wantKind = lexer.Name
							} else {
								wantKind = lexer.LiteralName
							}
						}
					case 4:
						wantKind = lexer.Boolean
					case 5:
						wantKind = lexer.String
					case 6:
						wantKind = lexer.ImmediatelyEvaluatedName
					case 9:
						wantKind = lexer.ArrayStart
					case 10:
						wantKind = lexer.Mark
					default:
						t.Fatalf("successful BOS AST maps unsupported object type %d", object.Type)
					}
					if !reflect.DeepEqual(materialized.Token.Value, object.Value) {
						t.Fatalf("BOS object %d AST Value = %#v, want source payload %#v", objectIndex, materialized.Token.Value, object.Value)
					}
					if materialized.Token.Text != fmt.Sprint(object.Value) {
						t.Fatalf("BOS object %d AST Text = %q, want formatted source payload %q", objectIndex, materialized.Token.Text, fmt.Sprint(object.Value))
					}
					if !reflect.DeepEqual(materialized.Token.Start, node.Token.Start) || !reflect.DeepEqual(materialized.Token.End, node.Token.End) {
						t.Fatalf("BOS object %d source span = %+v..%+v, want BOS root span %+v..%+v", objectIndex, materialized.Token.Start, materialized.Token.End, node.Token.Start, node.Token.End)
					}
					if materialized.Token.Kind != wantKind {
						t.Fatalf("BOS object %d AST token kind = %v, want %v", objectIndex, materialized.Token.Kind, wantKind)
					}
					if object.Type == 9 {
						if materialized.Kind != ArrayNode || materialized.Executable != object.Executable {
							t.Fatalf("BOS array object %d materialized as kind/executable %d/%t, want ArrayNode/%t", objectIndex, materialized.Kind, materialized.Executable, object.Executable)
						}
						reference, ok := object.Value.(lexer.BinaryArrayReference)
						if !ok {
							t.Fatalf("BOS array object %d payload = %T, want BinaryArrayReference", objectIndex, object.Value)
						}
						if path[objectIndex] {
							if len(materialized.Children) != 0 {
								t.Fatalf("cyclic BOS array object %d unexpectedly expanded %d children", objectIndex, len(materialized.Children))
							}
							return
						}
						if len(materialized.Children) != reference.Length {
							t.Fatalf("BOS array object %d child count = %d, want reference length %d", objectIndex, len(materialized.Children), reference.Length)
						}
						path[objectIndex] = true
						defer delete(path, objectIndex)
						for childIndex, child := range materialized.Children {
							validateBOSObject(child, reference.Offset+childIndex, path)
						}
						return
					}
					if materialized.Kind != AtomNode {
						t.Fatalf("BOS atom object %d materialized as node kind %d, want AtomNode", objectIndex, materialized.Kind)
					}
					wantExecutable := object.Executable && (object.Type == 3 || object.Type == 5)
					if encoded, ok := object.Value.(lexer.EncodedSystemName); ok && object.Type == 3 {
						wantExecutable = !encoded.Literal
					}
					if materialized.Executable != wantExecutable {
						t.Fatalf("BOS atom object %d Executable = %t, want %t", objectIndex, materialized.Executable, wantExecutable)
					}
				}
				for childIndex, child := range node.Children {
					validateBOSObject(child, childIndex, make(map[int]bool))
				}
			}
		}
	})
}


// TestParseIntegratedPostScriptLexicalForms verifies that the parser preserves
// the complete token stream produced by representative PLRM lexical forms.
// Lexical decoding is tested in lexer; this test protects the lexer/parser
// boundary and AST atom/composite classification.

func TestParseBinaryObjectSequencePreservesExecutableAttributes(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{
		TopLevelCount: 6,
		Objects: []lexer.BinaryObject{
			{Type: 9, Executable: true, Value: lexer.BinaryArrayReference{Offset: 6, Length: 1}},
			{Type: 9, Executable: false, Value: lexer.BinaryArrayReference{Offset: 7, Length: 1}},
			{Type: 5, Executable: true, Value: "exec"},
			{Type: 5, Executable: false, Value: "literal"},
			{Type: 3, Executable: true, Value: "executable-name"},
			{Type: 3, Executable: false, Value: "literal-name"},
			{Type: 9, Executable: false, Value: lexer.BinaryArrayReference{Offset: 8, Length: 1}},
			{Type: 9, Executable: true, Value: lexer.BinaryArrayReference{Offset: 8, Length: 1}},
			{Type: 1, Value: int64(1)},
		},
	}
	tokens := []lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: seq},
		{Kind: lexer.EOF},
	}
	program, err := New(tokens).Parse()
	if err != nil {
		t.Fatalf("parse binary object sequence: %v", err)
	}
	root := program.Nodes[0]
	if !root.Executable {
		t.Fatal("binary object sequence root must be executable")
	}
	if len(root.Children) != 6 {
		t.Fatalf("root child count = %d, want 6", len(root.Children))
	}
	for i, want := range []bool{true, false, true, false, true, false} {
		if got := root.Children[i].Executable; got != want {
			t.Errorf("child %d executable = %v, want %v", i, got, want)
		}
	}
	if root.Children[0].Kind != ArrayNode || root.Children[1].Kind != ArrayNode {
		t.Fatalf("array object nodes = %v, %v; want ArrayNode", root.Children[0].Kind, root.Children[1].Kind)
	}
	if root.Children[2].Token.Kind != lexer.String || root.Children[3].Token.Kind != lexer.String {
		t.Fatalf("string object token kinds = %v, %v", root.Children[2].Token.Kind, root.Children[3].Token.Kind)
	}
	if root.Children[4].Token.Kind != lexer.Name || root.Children[5].Token.Kind != lexer.LiteralName {
		t.Fatalf("name object token kinds = %v, %v; want Name and LiteralName",
			root.Children[4].Token.Kind, root.Children[5].Token.Kind)
	}
	if len(root.Children[0].Children) != 1 || len(root.Children[1].Children) != 1 {
		t.Fatalf("array object children = %d, %d; want one each",
			len(root.Children[0].Children), len(root.Children[1].Children))
	}
	nestedLiteral := root.Children[0].Children[0]
	nestedExecutable := root.Children[1].Children[0]
	if nestedLiteral.Kind != ArrayNode || nestedLiteral.Executable {
		t.Errorf("nested array under executable parent = %#v, want literal ArrayNode", nestedLiteral)
	}
	if nestedExecutable.Kind != ArrayNode || !nestedExecutable.Executable {
		t.Errorf("nested array under literal parent = %#v, want executable ArrayNode", nestedExecutable)
	}
	if len(nestedLiteral.Children) != 1 || len(nestedExecutable.Children) != 1 {
		t.Fatalf("nested array child counts = %d/%d, want one each",
			len(nestedLiteral.Children), len(nestedExecutable.Children))
	}
	if nestedLiteral.Children[0].Token.Value != int64(1) ||
		nestedExecutable.Children[0].Token.Value != int64(1) {
		t.Errorf("nested array scalar values = %#v / %#v, want int64(1)",
			nestedLiteral.Children[0].Token.Value, nestedExecutable.Children[0].Token.Value)
	}
}


func TestParseEncodedSystemNamePreservesExecutableAttribute(t *testing.T) {
	tokens := []lexer.Token{
		{Kind: lexer.EncodedName, Value: lexer.EncodedSystemName{Index: 12, Literal: false}},
		{Kind: lexer.EncodedName, Value: lexer.EncodedSystemName{Index: 13, Literal: true}},
		{Kind: lexer.EOF},
	}
	program, err := New(tokens).Parse()
	if err != nil {
		t.Fatalf("parse encoded system names: %v", err)
	}
	if len(program.Nodes) != 2 {
		t.Fatalf("node count = %d, want 2", len(program.Nodes))
	}
	if !program.Nodes[0].Executable || program.Nodes[1].Executable {
		t.Fatalf("encoded name executable flags = %v, %v; want true, false",
			program.Nodes[0].Executable, program.Nodes[1].Executable)
	}
}

func TestParseASCIICompositeExecutableAttributes(t *testing.T) {
	program := parseSource(t, "[{} {[]} << /p {} /a [] >>] {[] << /p {} >>}")
	if len(program.Nodes) != 2 {
		t.Fatalf("top-level node count = %d, want 2", len(program.Nodes))
	}

	assertExecutable := func(node Node, want bool, context string) {
		t.Helper()
		if node.Executable != want {
			t.Errorf("%s executable = %t, want %t", context, node.Executable, want)
		}
	}
	assertExecutable(program.Nodes[0], false, "top-level bracket array")
	assertExecutable(program.Nodes[1], true, "top-level procedure")

	array := program.Nodes[0]
	if len(array.Children) != 3 {
		t.Fatalf("top-level array children = %d, want 3", len(array.Children))
	}
	assertExecutable(array.Children[0], true, "nested procedure")
	assertExecutable(array.Children[1], true, "nested procedure containing array")
	if len(array.Children[1].Children) != 1 || array.Children[1].Children[0].Kind != ArrayNode {
		t.Fatalf("nested procedure body = %#v, want one bracket array", array.Children[1].Children)
	}
	assertExecutable(array.Children[1].Children[0], false, "bracket array inside procedure")

	dictionary := array.Children[2]
	if dictionary.Kind != DictionaryNode || len(dictionary.Children) != 4 {
		t.Fatalf("nested dictionary = %#v, want four operands", dictionary)
	}
	assertExecutable(dictionary, false, "dictionary inside array")
	assertExecutable(dictionary.Children[1], true, "procedure dictionary value")
	assertExecutable(dictionary.Children[3], false, "array dictionary value")

	procedure := program.Nodes[1]
	if len(procedure.Children) != 2 || procedure.Children[0].Kind != ArrayNode ||
		procedure.Children[1].Kind != DictionaryNode {
		t.Fatalf("top-level procedure children = %#v, want array and dictionary", procedure.Children)
	}
	assertExecutable(procedure.Children[0], false, "bracket array inside top-level procedure")
	assertExecutable(procedure.Children[1], false, "dictionary inside top-level procedure")
	if len(procedure.Children[1].Children) != 2 {
		t.Fatalf("nested procedure dictionary operands = %d, want 2", len(procedure.Children[1].Children))
	}
	assertExecutable(procedure.Children[1].Children[1], true, "procedure dictionary value inside procedure")
}

func TestParseCompositeTokenSpansAcrossCRLF(t *testing.T) {
	source := "[\r\n /key\r\n (value)\r\n]"
	program := parseSource(t, source)
	root := program.Nodes[0]
	tests := []struct {
		name string
		token lexer.Token
		text string
		startOffset, endOffset int
		startLine, startColumn int
		endLine, endColumn int
	}{
		{name: "array opener", token: root.Token, text: "[", startOffset: 0, endOffset: 1, startLine: 1, startColumn: 1, endLine: 1, endColumn: 2},
		{name: "literal name", token: root.Children[0].Token, text: "/key", startOffset: 4, endOffset: 8, startLine: 2, startColumn: 2, endLine: 2, endColumn: 6},
		{name: "parenthesized string", token: root.Children[1].Token, text: "(value)", startOffset: 11, endOffset: 18, startLine: 3, startColumn: 2, endLine: 3, endColumn: 9},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.token.Text != tt.text {
				t.Errorf("token text = %q, want %q", tt.token.Text, tt.text)
			}
			if tt.token.Start.Offset != tt.startOffset || tt.token.End.Offset != tt.endOffset {
				t.Errorf("offset span = [%d,%d), want [%d,%d)", tt.token.Start.Offset, tt.token.End.Offset, tt.startOffset, tt.endOffset)
			}
			if tt.token.Start.Line != tt.startLine || tt.token.Start.Column != tt.startColumn ||
				tt.token.End.Line != tt.endLine || tt.token.End.Column != tt.endColumn {
				t.Errorf("positions = start %+v end %+v, want start %d:%d end %d:%d",
					tt.token.Start, tt.token.End, tt.startLine, tt.startColumn, tt.endLine, tt.endColumn)
			}
		})
	}
}

func TestParseCompositeTokensPreserveExactSourceSpans(t *testing.T) {
	source := "[1 {2} << /k 3 >>]"
	program := parseSource(t, source)
	root := program.Nodes[0]
	procedure := root.Children[1]
	dictionary := root.Children[2]

	tests := []struct {
		name string
		token lexer.Token
		text string
		startOffset int
		endOffset int
	}{
		{name: "array opener", token: root.Token, text: "[", startOffset: 0, endOffset: 1},
		{name: "procedure opener", token: procedure.Token, text: "{", startOffset: 3, endOffset: 4},
		{name: "dictionary opener", token: dictionary.Token, text: "<<", startOffset: 7, endOffset: 9},
		{name: "dictionary key", token: dictionary.Children[0].Token, text: "/k", startOffset: 10, endOffset: 12},
		{name: "dictionary value", token: dictionary.Children[1].Token, text: "3", startOffset: 13, endOffset: 14},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.token.Text != tt.text {
				t.Errorf("token text = %q, want %q", tt.token.Text, tt.text)
			}
			if tt.token.Start.Offset != tt.startOffset || tt.token.End.Offset != tt.endOffset {
				t.Errorf("token span = [%d,%d), want [%d,%d)", tt.token.Start.Offset, tt.token.End.Offset, tt.startOffset, tt.endOffset)
			}
			if tt.token.Start.Offset < 0 || tt.token.End.Offset < tt.token.Start.Offset || tt.token.End.Offset > len(source) {
				t.Fatalf("token has invalid source span [%d,%d) for %d-byte source",
					tt.token.Start.Offset, tt.token.End.Offset, len(source))
			}
			if got := source[tt.token.Start.Offset:tt.token.End.Offset]; got != tt.text {
				t.Errorf("source slice = %q, want %q", got, tt.text)
			}
			if tt.token.Start.Line != 1 || tt.token.End.Line != 1 ||
				tt.token.Start.Column != tt.startOffset+1 || tt.token.End.Column != tt.endOffset+1 {
				t.Errorf("token positions = start %+v end %+v, want line 1 columns %d and %d",
					tt.token.Start, tt.token.End, tt.startOffset+1, tt.endOffset+1)
			}
		})
	}
}

func TestParseDeepMixedCompositeTreePreservesOrder(t *testing.T) {
	program := parseSource(t, "[1 {2 << /inner [3] >>} << /key {4} >>]")
	if len(program.Nodes) != 1 || program.Nodes[0].Kind != ArrayNode {
		t.Fatalf("top-level program = %#v, want one array", program.Nodes)
	}

	root := program.Nodes[0]
	if len(root.Children) != 3 {
		t.Fatalf("root children = %d, want 3", len(root.Children))
	}
	if root.Children[0].Token.Kind != lexer.Integer || root.Children[0].Token.Value != int64(1) {
		t.Fatalf("first array child = %#v, want integer 1", root.Children[0])
	}

	procedure := root.Children[1]
	if procedure.Kind != ProcedureNode || len(procedure.Children) != 2 {
		t.Fatalf("second array child = %#v, want procedure with two operands", procedure)
	}
	if procedure.Children[0].Token.Value != int64(2) {
		t.Fatalf("first procedure operand = %#v, want integer 2", procedure.Children[0].Token)
	}
	innerDictionary := procedure.Children[1]
	if innerDictionary.Kind != DictionaryNode || len(innerDictionary.Children) != 2 {
		t.Fatalf("nested procedure dictionary = %#v", innerDictionary)
	}
	if innerDictionary.Children[0].Token.Value != "inner" ||
		innerDictionary.Children[1].Kind != ArrayNode ||
		len(innerDictionary.Children[1].Children) != 1 ||
		innerDictionary.Children[1].Children[0].Token.Value != int64(3) {
		t.Fatalf("nested dictionary operands = %#v", innerDictionary.Children)
	}

	dictionary := root.Children[2]
	if dictionary.Kind != DictionaryNode || len(dictionary.Children) != 2 {
		t.Fatalf("third array child = %#v, want dictionary with two operands", dictionary)
	}
	if dictionary.Children[0].Token.Value != "key" ||
		dictionary.Children[1].Kind != ProcedureNode ||
		len(dictionary.Children[1].Children) != 1 ||
		dictionary.Children[1].Children[0].Token.Value != int64(4) {
		t.Fatalf("outer dictionary operands = %#v", dictionary.Children)
	}
}

func TestParseIntegratedPostScriptLexicalForms(t *testing.T) {
	source := "% leading comment\n" +
		"-2147483649 16#ff .5 1. " +
		"(outer (nested)\\(literal\\)) <4142> <~z~> " +
		"/a#20b //name " +
		"[true false null] { dup } << /key 7 >> % trailing comment\n"

	program := parseSource(t, source)
	wantKinds := []NodeKind{
		AtomNode, AtomNode, AtomNode, AtomNode, AtomNode, AtomNode,
		AtomNode, AtomNode, AtomNode, ArrayNode, ProcedureNode, DictionaryNode,
	}
	if len(program.Nodes) != len(wantKinds) {
		t.Fatalf("top-level node count = %d, want %d: %#v", len(program.Nodes), len(wantKinds), program.Nodes)
	}
	for i, want := range wantKinds {
		if got := program.Nodes[i].Kind; got != want {
			t.Errorf("node %d kind = %v, want %v", i, got, want)
		}
	}

	wantTokenKinds := []lexer.Kind{
		lexer.Integer, lexer.Integer, lexer.Real, lexer.Real, lexer.String, lexer.String,
		lexer.String, lexer.LiteralName, lexer.ImmediatelyEvaluatedName,
	}
	for i, want := range wantTokenKinds {
		if got := program.Nodes[i].Token.Kind; got != want {
			t.Errorf("atom %d token kind = %v, want %v", i, got, want)
		}
	}
	if got := program.Nodes[7].Token.Value; got != "a b" {
		t.Errorf("escaped literal name value = %#v, want %q", got, "a b")
	}
	if got := program.Nodes[9].Children; len(got) != 3 {
		t.Errorf("array child count = %d, want 3", len(got))
	}
	if got := program.Nodes[10].Children; len(got) != 1 || got[0].Token.Value != "dup" {
		t.Errorf("procedure children = %#v, want executable name dup", got)
	}
	if got := program.Nodes[11].Children; len(got) != 2 {
		t.Errorf("dictionary operands = %d, want 2", len(got))
	}
}


func TestParseBinaryEncodedSystemNameUsesLiteralAttribute(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{
		TopLevelCount: 4,
		Objects: []lexer.BinaryObject{
			{Type: 3, Executable: false, Value: lexer.EncodedSystemName{Index: 17, Literal: false}},
			{Type: 3, Executable: true, Value: lexer.EncodedSystemName{Index: 23, Literal: true}},
			// Type 6 is an immediately evaluated name. Its encoded
			// executable/literal bit must not leak into the resulting AST.
			{Type: 6, Executable: false, Value: lexer.EncodedSystemName{Index: 31, Literal: false}},
			{Type: 6, Executable: true, Value: lexer.EncodedSystemName{Index: 37, Literal: true}},
		},
	}
	tokens := []lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: seq, Start: lexer.Position{Line: 1, Column: 1}},
		{Kind: lexer.EOF},
	}
	program, err := New(tokens).Parse()
	if err != nil {
		t.Fatalf("parse encoded system names: %v", err)
	}
	if len(program.Nodes) != 1 || len(program.Nodes[0].Children) != 4 {
		t.Fatalf("BOS AST shape = %#v", program.Nodes)
	}
	for i, wantExecutable := range []bool{true, false, false, false} {
		node := program.Nodes[0].Children[i]
		wantKind := lexer.EncodedName
		if i >= 2 {
			wantKind = lexer.ImmediatelyEvaluatedName
		}
		if node.Kind != AtomNode || node.Token.Kind != wantKind {
			t.Errorf("node %d = %#v, want %s atom", i, node, wantKind)
		}
		if node.Executable != wantExecutable {
			t.Errorf("node %d executable = %t, want %t", i, node.Executable, wantExecutable)
		}
		encoded, ok := node.Token.Value.(lexer.EncodedSystemName)
		if !ok {
			t.Errorf("node %d encoded payload = %#v, want EncodedSystemName", i, node.Token.Value)
		} else if i < 2 && encoded.Literal == wantExecutable {
			t.Errorf("node %d encoded payload = %#v, inconsistent with executable=%t", i, encoded, wantExecutable)
		}
	}
}


// TestParseAtomKindsAndExecutionAttributes is a table-driven audit of every
// atom token accepted by parseObject. It keeps token classification and the
// executable/literal distinction explicit at the lexer/parser boundary.
func TestParseAtomKindsAndExecutionAttributes(t *testing.T) {
	tests := []struct {
		name       string
		kind       lexer.Kind
		value      any
		wantExec   bool
	}{
		{name: "integer", kind: lexer.Integer, value: int64(7)},
		{name: "real", kind: lexer.Real, value: 1.5},
		{name: "executable name", kind: lexer.Name, value: "add", wantExec: true},
		{name: "literal name", kind: lexer.LiteralName, value: "key"},
		{name: "immediately evaluated name", kind: lexer.ImmediatelyEvaluatedName, value: "name"},
		{name: "string", kind: lexer.String, value: "text"},
		{name: "boolean", kind: lexer.Boolean, value: true},
		{name: "encoded executable name", kind: lexer.EncodedName, value: lexer.EncodedSystemName{Index: 1, Literal: false}, wantExec: true},
		{name: "encoded literal name", kind: lexer.EncodedName, value: lexer.EncodedSystemName{Index: 2, Literal: true}},
		{name: "null", kind: lexer.Null},
		{name: "mark", kind: lexer.Mark},
	}
	tokens := make([]lexer.Token, 0, len(tests)+1)
	for _, tt := range tests {
		tokens = append(tokens, lexer.Token{Kind: tt.kind, Value: tt.value})
	}
	tokens = append(tokens, lexer.Token{Kind: lexer.EOF})
	program, err := New(tokens).Parse()
	if err != nil {
		t.Fatalf("parse atom token matrix: %v", err)
	}
	if len(program.Nodes) != len(tests) {
		t.Fatalf("node count = %d, want %d", len(program.Nodes), len(tests))
	}
	for i, tt := range tests {
		node := program.Nodes[i]
		if node.Kind != AtomNode || node.Token.Kind != tt.kind {
			t.Errorf("%s: node = %#v, want AtomNode with token kind %v", tt.name, node, tt.kind)
		}
		if node.Executable != tt.wantExec {
			t.Errorf("%s: executable = %t, want %t", tt.name, node.Executable, tt.wantExec)
		}
	}
}

// TestParseRejectsEveryUnknownTokenKind exhaustively covers the uint8 token
// kind space beyond the currently assigned public token enumeration.
func TestParseRejectsEveryUnknownTokenKind(t *testing.T) {
	for value := uint8(20); ; value++ {
		kind := lexer.Kind(value)
		t.Run(fmt.Sprintf("kind-%d", value), func(t *testing.T) {
			start := lexer.Position{Offset: 7, Line: 2, Column: 8}
			tokens := []lexer.Token{{Kind: kind, Start: start}, {Kind: lexer.EOF}}
			_, err := New(tokens).Parse()
			syntaxErr, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("error = %#v, want *SyntaxError", err)
			}
			want := fmt.Sprintf("unknown token kind %d", value)
			if syntaxErr.Message != want {
				t.Errorf("message = %q, want %q", syntaxErr.Message, want)
			}
			if syntaxErr.Position != start {
				t.Errorf("position = %+v, want %+v", syntaxErr.Position, start)
			}
		})
		if value == 255 {
			break
		}
	}
}

func TestParseRejectsUnknownTokenKindPreservesPosition(t *testing.T) {
	tokens := []lexer.Token{{Kind: lexer.Kind(255), Start: lexer.Position{Line: 4, Column: 9}}, {Kind: lexer.EOF}}
	_, err := New(tokens).Parse()
	syntaxErr, ok := err.(*SyntaxError)
	if !ok {
		t.Fatalf("error = %#v, want *SyntaxError", err)
	}
	if syntaxErr.Message != "unknown token kind 255" {
		t.Errorf("message = %q, want unknown token kind 255", syntaxErr.Message)
	}
	if syntaxErr.Position != (lexer.Position{Line: 4, Column: 9}) {
		t.Errorf("position = %+v, want token start", syntaxErr.Position)
	}
}


func TestCompositeParserEntryGuards(t *testing.T) {
	tests := []struct {
		name  string
		parse func() (Node, error)
		want  string
	}{
		{name: "nil composite parser", parse: func() (Node, error) { return (*Parser)(nil).parseComposite(ArrayNode, lexer.ArrayEnd) }, want: "nil parser"},
		{name: "empty composite stream", parse: func() (Node, error) { return New(nil).parseComposite(ArrayNode, lexer.ArrayEnd) }, want: "unexpected end of token stream"},
		{name: "wrong array opener", parse: func() (Node, error) { return New([]lexer.Token{{Kind: lexer.ProcedureStart}}).parseComposite(ArrayNode, lexer.ArrayEnd) }, want: "unexpected composite opening token"},
		{name: "array with procedure closer", parse: func() (Node, error) { return New([]lexer.Token{{Kind: lexer.ArrayStart}}).parseComposite(ArrayNode, lexer.ProcedureEnd) }, want: "invalid composite closing token"},
		{name: "procedure with array closer", parse: func() (Node, error) { return New([]lexer.Token{{Kind: lexer.ProcedureStart}}).parseComposite(ProcedureNode, lexer.ArrayEnd) }, want: "invalid composite closing token"},
		{name: "unsupported composite node kind", parse: func() (Node, error) { return New([]lexer.Token{{Kind: lexer.ArrayStart}}).parseComposite(DictionaryNode, lexer.ArrayEnd) }, want: "invalid composite node kind"},
		{name: "nil dictionary parser", parse: func() (Node, error) { return (*Parser)(nil).parseDictionary() }, want: "nil parser"},
		{name: "empty dictionary stream", parse: func() (Node, error) { return New(nil).parseDictionary() }, want: "unexpected end of token stream"},
		{name: "wrong dictionary opener", parse: func() (Node, error) { return New([]lexer.Token{{Kind: lexer.ArrayStart}}).parseDictionary() }, want: "unexpected dictionary opening token"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.parse()
			if err == nil {
				t.Fatal("expected syntax error")
			}
			syntaxErr, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("error type = %T, want *SyntaxError", err)
			}
			if !strings.Contains(syntaxErr.Message, tt.want) {
				t.Errorf("message = %q, want substring %q", syntaxErr.Message, tt.want)
			}
		})
	}
}

// TestParserInternalBoundaryHelpers covers the parser's defensive entry
// points and source-position helpers directly. These branches are not all
// reachable through Parse, but remain part of the package's error contract.
func TestParserInternalBoundaryHelpers(t *testing.T) {
	var nilParser *Parser
	if _, err := nilParser.parse(); err == nil || !strings.Contains(err.Error(), "nil parser") {
		t.Fatalf("nil parser.parse() error = %v, want nil parser", err)
	}
	if _, err := nilParser.parseObject(); err == nil || !strings.Contains(err.Error(), "nil parser") {
		t.Fatalf("nil parser.parseObject() error = %v, want nil parser", err)
	}

	empty := New(nil)
	if _, ok := empty.current(); ok {
		t.Fatal("current() on an empty token stream reported a token")
	}
	if got := empty.endPosition(); got != (lexer.Position{}) {
		t.Fatalf("empty endPosition() = %+v, want zero position", got)
	}

	last := lexer.Token{
		Kind: lexer.Integer,
		Start: lexer.Position{Offset: 2, Line: 1, Column: 3},
		End: lexer.Position{Offset: 5, Line: 1, Column: 6},
	}
	p := New([]lexer.Token{last})
	if got, ok := p.current(); !ok || got != last {
		t.Fatalf("current() = (%+v, %v), want last token", got, ok)
	}
	if got := p.endPosition(); got != last.Start {
		t.Fatalf("endPosition() with current token = %+v, want start %+v", got, last.Start)
	}
	p.pos = len(p.tokens)
	if got := p.endPosition(); got != last.End {
		t.Fatalf("endPosition() after stream = %+v, want end %+v", got, last.End)
	}
}


// TestParseCompositeMismatchedClosersReportExactPosition asserts the precise
// delimiter diagnostic for each composite parser, not merely that parsing
// fails. This distinguishes the array, procedure, and dictionary branches.
func TestParseCompositeMismatchedClosersReportExactPosition(t *testing.T) {
	position := lexer.Position{Offset: 12, Line: 2, Column: 5}
	tests := []struct {
		name string
		open lexer.Kind
		close lexer.Kind
		want string
	}{
		{name: "array closed by procedure delimiter", open: lexer.ArrayStart, close: lexer.ProcedureEnd, want: "mismatched closing delimiter ProcedureEnd"},
		{name: "array closed by dictionary delimiter", open: lexer.ArrayStart, close: lexer.DictionaryEnd, want: "mismatched closing delimiter DictionaryEnd"},
		{name: "procedure closed by array delimiter", open: lexer.ProcedureStart, close: lexer.ArrayEnd, want: "mismatched closing delimiter ArrayEnd"},
		{name: "procedure closed by dictionary delimiter", open: lexer.ProcedureStart, close: lexer.DictionaryEnd, want: "mismatched closing delimiter DictionaryEnd"},
		{name: "dictionary closed by array delimiter", open: lexer.DictionaryStart, close: lexer.ArrayEnd, want: "mismatched closing delimiter ArrayEnd"},
		{name: "dictionary closed by procedure delimiter", open: lexer.DictionaryStart, close: lexer.ProcedureEnd, want: "mismatched closing delimiter ProcedureEnd"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := []lexer.Token{
				{Kind: tt.open, Start: lexer.Position{Offset: 1, Line: 1, Column: 2}},
				{Kind: tt.close, Start: position},
				{Kind: lexer.EOF},
			}
			_, err := New(tokens).Parse()
			syntaxErr, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("Parse() error = %#v, want *SyntaxError", err)
			}
			if syntaxErr.Message != tt.want {
				t.Errorf("message = %q, want %q", syntaxErr.Message, tt.want)
			}
			if syntaxErr.Position != position {
				t.Errorf("position = %+v, want %+v", syntaxErr.Position, position)
			}
		})
	}
}




// TestParseBinaryArrayReferenceAtExactObjectTableEnd distinguishes an empty
// range at the one-past-the-end offset from a non-empty out-of-bounds range.
func TestParseBinaryArrayReferenceAtExactObjectTableEnd(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 0}},
		},
	}
	tokens := []lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: seq},
		{Kind: lexer.EOF},
	}
	program, err := New(tokens).Parse()
	if err != nil {
		t.Fatalf("empty array range at exact object-table end should be valid: %v", err)
	}
	if len(program.Nodes) != 1 || len(program.Nodes[0].Children) != 1 {
		t.Fatalf("unexpected BOS AST shape: %#v", program.Nodes)
	}
	empty := program.Nodes[0].Children[0]
	ref, ok := empty.Token.Value.(lexer.BinaryArrayReference)
	if empty.Kind != ArrayNode || len(empty.Children) != 0 || !ok ||
		ref.Offset != len(seq.Objects) || ref.Length != 0 {
		t.Fatalf("exact-end empty array = %#v, want offset %d length 0", empty, len(seq.Objects))
	}

	seq.Objects[0].Value = lexer.BinaryArrayReference{Offset: len(seq.Objects), Length: 1}
	if _, err := New(tokens).Parse(); err == nil {
		t.Fatal("non-empty array range starting at object-table end must be rejected")
	}
}


// TestBinaryObjectNodeRestoresReferencePathAfterChildFailure verifies that
// recursive-path bookkeeping is scoped to one expansion, including failures.
func TestBinaryObjectNodeRestoresReferencePathAfterChildFailure(t *testing.T) {
	position := lexer.Position{Offset: 2, Line: 1, Column: 3}
	seq := &lexer.BinaryObjectSequence{
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 2}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 3, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}},
			{Type: 1, Value: int64(7)},
			{Type: 1, Value: "invalid integer payload"},
		},
	}
	path := make(map[int]bool)
	if _, err := binaryObjectNode(seq, 0, path, 1, position, position, 8); err == nil {
		t.Fatal("expected malformed second nested branch to fail expansion")
	}
	if len(path) != 0 {
		t.Fatalf("reference path leaked after nested branch failure: %#v", path)
	}

	// Repair the failing leaf and retry with the same path map. The first
	// branch succeeded before the second branch failed, so this also proves
	// that no ancestor or completed-sibling index remains marked.
	seq.Objects[4] = lexer.BinaryObject{Type: 1, Value: int64(9)}
	node, err := binaryObjectNode(seq, 0, path, 1, position, position, 8)
	if err != nil {
		t.Fatalf("retry after repairing second branch failed: %v", err)
	}
	if len(path) != 0 {
		t.Fatalf("reference path leaked after successful expansion: %#v", path)
	}
	if node.Kind != ArrayNode || len(node.Children) != 2 {
		t.Fatalf("re-expanded root = %#v, want two nested array branches", node)
	}
	for i, want := range []int64{7, 9} {
		child := node.Children[i]
		if child.Kind != ArrayNode || len(child.Children) != 1 ||
			child.Children[0].Token.Kind != lexer.Integer || child.Children[0].Token.Value != want {
			t.Errorf("re-expanded branch %d = %#v, want one integer %d", i, child, want)
		}
	}

	// A completed two-node cycle in the first sibling must also be cleaned
	// when a later sibling fails. Retrying with the same path map must expand
	// both branches afresh rather than mistaking the cycle root for a back-edge.
	cyclicSequence := &lexer.BinaryObjectSequence{
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 2}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}},
			{Type: 1, Value: "invalid integer payload"},
		},
	}
	cyclicPath := make(map[int]bool)
	if _, err := binaryObjectNode(cyclicSequence, 0, cyclicPath, 1, position, position, 8); err == nil {
		t.Fatal("expected later malformed sibling to fail after first sibling cycle completed")
	}
	if len(cyclicPath) != 0 {
		t.Fatalf("reference path leaked after cyclic sibling followed by failure: %#v", cyclicPath)
	}

	cyclicSequence.Objects[4] = lexer.BinaryObject{Type: 1, Value: int64(11)}
	cyclicNode, err := binaryObjectNode(cyclicSequence, 0, cyclicPath, 1, position, position, 8)
	if err != nil {
		t.Fatalf("retry after repairing sibling following cycle: %v", err)
	}
	if len(cyclicPath) != 0 {
		t.Fatalf("reference path leaked after cyclic retry: %#v", cyclicPath)
	}
	if cyclicNode.Kind != ArrayNode || len(cyclicNode.Children) != 2 {
		t.Fatalf("cyclic retry root = %#v, want two siblings", cyclicNode)
	}
	cycleBranch, scalarBranch := cyclicNode.Children[0], cyclicNode.Children[1]
	if cycleBranch.Kind != ArrayNode || len(cycleBranch.Children) != 1 ||
		cycleBranch.Children[0].Kind != ArrayNode || len(cycleBranch.Children[0].Children) != 1 ||
		cycleBranch.Children[0].Children[0].Kind != ArrayNode ||
		len(cycleBranch.Children[0].Children[0].Children) != 0 {
		t.Fatalf("cycle sibling did not independently re-expand and close: %#v", cycleBranch)
	}
	if scalarBranch.Kind != ArrayNode || len(scalarBranch.Children) != 1 ||
		scalarBranch.Children[0].Kind != AtomNode ||
		scalarBranch.Children[0].Token.Kind != lexer.Integer ||
		scalarBranch.Children[0].Token.Value != int64(11) {
		t.Fatalf("repaired sibling = %#v, want nested integer 11", scalarBranch)
	}

	// Preserve path marks owned by an enclosing traversal. The child closes
	// against caller-owned index 0, then a later malformed sibling unwinds.
	callerPathSequence := &lexer.BinaryObjectSequence{
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 0, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 2, Length: 2}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 0, Length: 1}},
			{Type: 1, Value: "invalid integer payload"},
		},
	}
	callerPath := map[int]bool{0: true}
	if _, err := binaryObjectNode(callerPathSequence, 1, callerPath, 1, position, position, 8); err == nil {
		t.Fatal("expected malformed later sibling to fail with a caller-owned ancestor mark")
	}
	if len(callerPath) != 1 || !callerPath[0] {
		t.Fatalf("failure cleanup changed caller-owned path marks: %#v, want only index 0", callerPath)
	}

	// Retry with the same map: transient marks must be cleaned while the
	// caller-owned ancestor remains available to close the cycle.
	callerPathSequence.Objects[3] = lexer.BinaryObject{Type: 1, Value: int64(17)}
	callerPathNode, err := binaryObjectNode(callerPathSequence, 1, callerPath, 1, position, position, 8)
	if err != nil {
		t.Fatalf("retry with caller-owned ancestor mark failed: %v", err)
	}
	if len(callerPath) != 1 || !callerPath[0] {
		t.Fatalf("successful expansion changed caller-owned path marks: %#v, want only index 0", callerPath)
	}
	if callerPathNode.Kind != ArrayNode || len(callerPathNode.Children) != 2 {
		t.Fatalf("caller-path retry root = %#v, want two children", callerPathNode)
	}
	closedAncestor, repairedSibling := callerPathNode.Children[0], callerPathNode.Children[1]
	if closedAncestor.Kind != ArrayNode || len(closedAncestor.Children) != 1 ||
		closedAncestor.Children[0].Kind != ArrayNode || len(closedAncestor.Children[0].Children) != 0 {
		t.Fatalf("caller-owned ancestor cycle did not close as a finite leaf: %#v", closedAncestor)
	}
	if repairedSibling.Kind != AtomNode || repairedSibling.Token.Kind != lexer.Integer ||
		repairedSibling.Token.Value != int64(17) {
		t.Fatalf("repaired sibling = %#v, want integer 17", repairedSibling)
	}

	// A caller may own an explicit false entry. Temporarily marking the
	// current index must restore that entry rather than deleting its key.
	falseMarkSequence := &lexer.BinaryObjectSequence{
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 2}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 0, Length: 1}},
			{Type: 1, Value: "invalid integer payload"},
		},
	}
	falseMarkPath := map[int]bool{0: false}
	if _, err := binaryObjectNode(falseMarkSequence, 0, falseMarkPath, 1, position, position, 8); err == nil {
		t.Fatal("expected malformed sibling to fail with a caller-owned false path mark")
	}
	if len(falseMarkPath) != 1 {
		t.Fatalf("failure cleanup changed caller-owned false path map: %#v", falseMarkPath)
	}
	if value, exists := falseMarkPath[0]; !exists || value {
		t.Fatalf("failure cleanup did not restore caller-owned false mark: %#v", falseMarkPath)
	}

	// A successful retry must restore the same explicit false entry too.
	falseMarkSequence.Objects[2] = lexer.BinaryObject{Type: 1, Value: int64(23)}
	falseMarkNode, err := binaryObjectNode(falseMarkSequence, 0, falseMarkPath, 1, position, position, 8)
	if err != nil {
		t.Fatalf("retry with caller-owned false mark failed: %v", err)
	}
	if len(falseMarkPath) != 1 {
		t.Fatalf("successful expansion changed caller-owned false path map: %#v", falseMarkPath)
	}
	if value, exists := falseMarkPath[0]; !exists || value {
		t.Fatalf("successful expansion did not restore caller-owned false mark: %#v", falseMarkPath)
	}
	if falseMarkNode.Kind != ArrayNode || len(falseMarkNode.Children) != 2 ||
		falseMarkNode.Children[0].Kind != ArrayNode || len(falseMarkNode.Children[0].Children) != 0 ||
		falseMarkNode.Children[1].Token.Value != int64(23) {
		t.Fatalf("false-mark retry produced unexpected AST: %#v", falseMarkNode)
	}

	// Multiple nested arrays may each temporarily overwrite a caller-owned
	// false mark. A failure several levels down must restore every frame's
	// original entry and leave unrelated caller-owned entries untouched.
	nestedFalseSequence := &lexer.BinaryObjectSequence{
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 2, Length: 2}},
			{Type: 1, Value: int64(29)},
			{Type: 1, Value: "invalid nested integer payload"},
		},
	}
	nestedFalsePath := map[int]bool{0: false, 1: false, 77: true, 78: false}
	if _, err := binaryObjectNode(nestedFalseSequence, 0, nestedFalsePath, 1, position, position, 8); err == nil {
		t.Fatal("expected nested malformed sibling to fail")
	}
	wantCallerPath := map[int]bool{0: false, 1: false, 77: true, 78: false}
	if len(nestedFalsePath) != len(wantCallerPath) {
		t.Fatalf("nested failure changed caller path size: got %#v, want %#v", nestedFalsePath, wantCallerPath)
	}
	for index, want := range wantCallerPath {
		if got, exists := nestedFalsePath[index]; !exists || got != want {
			t.Fatalf("nested failure path[%d] = %v (exists=%v), want %v; full path %#v", index, got, exists, want, nestedFalsePath)
		}
	}

	// Repair the deepest sibling and retry with exactly the same path map.
	// Both recursive frames must restore their false entries after success.
	nestedFalseSequence.Objects[3] = lexer.BinaryObject{Type: 1, Value: int64(31)}
	nestedFalseNode, err := binaryObjectNode(nestedFalseSequence, 0, nestedFalsePath, 1, position, position, 8)
	if err != nil {
		t.Fatalf("nested retry with caller-owned marks failed: %v", err)
	}
	for index, want := range wantCallerPath {
		if got, exists := nestedFalsePath[index]; !exists || got != want {
			t.Fatalf("nested success path[%d] = %v (exists=%v), want %v; full path %#v", index, got, exists, want, nestedFalsePath)
		}
	}
	if nestedFalseNode.Kind != ArrayNode || len(nestedFalseNode.Children) != 1 {
		t.Fatalf("nested retry root = %#v, want one child array", nestedFalseNode)
	}
	nestedChild := nestedFalseNode.Children[0]
	if nestedChild.Kind != ArrayNode || len(nestedChild.Children) != 2 ||
		nestedChild.Children[0].Token.Value != int64(29) ||
		nestedChild.Children[1].Token.Value != int64(31) {
		t.Fatalf("nested retry child = %#v, want integer siblings 29 and 31", nestedChild)
	}

	// A depth error at the cycle-closing edge occurs before the cycle check.
	// Both active frames must still restore caller-owned false entries.
	depthCycleSequence := &lexer.BinaryObjectSequence{
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 0, Length: 1}},
		},
	}
	depthCyclePath := map[int]bool{0: false, 1: false, 90: true, 91: false}
	wantDepthCyclePath := map[int]bool{0: false, 1: false, 90: true, 91: false}
	if _, err := binaryObjectNode(depthCycleSequence, 0, depthCyclePath, 1, position, position, 2); err == nil {
		t.Fatal("expected cycle-closing array at depth 3 to exceed max depth 2")
	} else if syntaxErr, ok := err.(*SyntaxError); !ok || syntaxErr.Message != "binary object nesting depth exceeded" {
		t.Fatalf("depth error = %#v, want binary object nesting depth exceeded", err)
	}
	for index, want := range wantDepthCyclePath {
		if got, exists := depthCyclePath[index]; !exists || got != want {
			t.Fatalf("depth failure path[%d] = %v (exists=%v), want %v; full path %#v", index, got, exists, want, depthCyclePath)
		}
	}
	if len(depthCyclePath) != len(wantDepthCyclePath) {
		t.Fatalf("depth failure changed caller path keys: got %#v, want %#v", depthCyclePath, wantDepthCyclePath)
	}

	// The same graph and path map must succeed when the depth limit admits
	// the cycle-closing node; successful unwinding must preserve all marks.
	depthCycleNode, err := binaryObjectNode(depthCycleSequence, 0, depthCyclePath, 1, position, position, 3)
	if err != nil {
		t.Fatalf("retry at max depth 3 failed: %v", err)
	}
	for index, want := range wantDepthCyclePath {
		if got, exists := depthCyclePath[index]; !exists || got != want {
			t.Fatalf("depth retry path[%d] = %v (exists=%v), want %v; full path %#v", index, got, exists, want, depthCyclePath)
		}
	}
	if len(depthCyclePath) != len(wantDepthCyclePath) {
		t.Fatalf("depth retry changed caller path keys: got %#v, want %#v", depthCyclePath, wantDepthCyclePath)
	}
	if depthCycleNode.Kind != ArrayNode || len(depthCycleNode.Children) != 1 ||
		depthCycleNode.Children[0].Kind != ArrayNode || len(depthCycleNode.Children[0].Children) != 1 ||
		depthCycleNode.Children[0].Children[0].Kind != ArrayNode ||
		len(depthCycleNode.Children[0].Children[0].Children) != 0 {
		t.Fatalf("depth retry did not close the mutual cycle at depth 3: %#v", depthCycleNode)
	}

	// Two different siblings share the same cyclic descendant. The first
	// expansion must not leave a stale path mark that changes the second
	// sibling; a later malformed sibling then forces both completed branches
	// to unwind before the caller retries with the same path map.
	sharedCycleSequence := &lexer.BinaryObjectSequence{
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 3}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
			{Type: 1, Value: "invalid shared-cycle sibling"},
		},
	}
	sharedCyclePath := make(map[int]bool)
	if _, err := binaryObjectNode(sharedCycleSequence, 0, sharedCyclePath, 1, position, position, 8); err == nil {
		t.Fatal("expected malformed final sibling after two shared-cycle expansions")
	}
	if len(sharedCyclePath) != 0 {
		t.Fatalf("shared-cycle branches leaked path marks after later sibling failure: %#v", sharedCyclePath)
	}

	sharedCycleSequence.Objects[3] = lexer.BinaryObject{Type: 1, Value: int64(37)}
	sharedCycleNode, err := binaryObjectNode(sharedCycleSequence, 0, sharedCyclePath, 1, position, position, 8)
	if err != nil {
		t.Fatalf("retry after repairing shared-cycle sibling failed: %v", err)
	}
	if len(sharedCyclePath) != 0 {
		t.Fatalf("shared-cycle retry leaked path marks: %#v", sharedCyclePath)
	}
	if sharedCycleNode.Kind != ArrayNode || len(sharedCycleNode.Children) != 3 {
		t.Fatalf("shared-cycle retry root = %#v, want three siblings", sharedCycleNode)
	}
	for i := 0; i < 2; i++ {
		branch := sharedCycleNode.Children[i]
		if branch.Kind != ArrayNode || len(branch.Children) != 1 ||
			branch.Children[0].Kind != ArrayNode || len(branch.Children[0].Children) != 1 ||
			branch.Children[0].Children[0].Kind != ArrayNode ||
			len(branch.Children[0].Children[0].Children) != 0 {
			t.Errorf("shared-cycle sibling %d did not independently expand and close: %#v", i, branch)
		}
	}
	lastSibling := sharedCycleNode.Children[2]
	if lastSibling.Kind != AtomNode || lastSibling.Token.Kind != lexer.Integer ||
		lastSibling.Token.Value != int64(37) {
		t.Fatalf("repaired final sibling = %#v, want integer 37", lastSibling)
	}

	// Empty arrays and multiple references to one shared cyclic descendant
	// must coexist without leaking path state. A shallow limit rejects the
	// cycle-closing node reached through a wrapper; retrying with a larger
	// limit must rebuild every sibling using the same caller-owned map.
	mixedSharedSequence := &lexer.BinaryObjectSequence{
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 4}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 5, Length: 0}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}},
		},
	}
	mixedSharedPath := map[int]bool{80: true, 81: false}
	wantMixedSharedPath := map[int]bool{80: true, 81: false}
	if _, err := binaryObjectNode(mixedSharedSequence, 0, mixedSharedPath, 1, position, position, 3); err == nil {
		t.Fatal("expected shared cycle closure through nested wrapper to exceed max depth 3")
	} else if syntaxErr, ok := err.(*SyntaxError); !ok || syntaxErr.Message != "binary object nesting depth exceeded" {
		t.Fatalf("mixed shared shallow-depth error = %#v, want nesting-depth SyntaxError", err)
	}
	if len(mixedSharedPath) != len(wantMixedSharedPath) {
		t.Fatalf("mixed shared depth failure changed caller path keys: got %#v, want %#v", mixedSharedPath, wantMixedSharedPath)
	}
	for index, want := range wantMixedSharedPath {
		if got, exists := mixedSharedPath[index]; !exists || got != want {
			t.Fatalf("mixed shared depth failure path[%d] = %v (exists=%v), want %v; full path %#v", index, got, exists, want, mixedSharedPath)
		}
	}

	// Increasing only the depth limit must allow the exact same graph and
	// map to expand. The empty sibling remains empty and all references to
	// the shared self-cycle close independently in the materialized tree.
	mixedSharedNode, err := binaryObjectNode(mixedSharedSequence, 0, mixedSharedPath, 1, position, position, 4)
	if err != nil {
		t.Fatalf("mixed shared graph retry at max depth 4 failed: %v", err)
	}
	if len(mixedSharedPath) != len(wantMixedSharedPath) {
		t.Fatalf("mixed shared retry changed caller path keys: got %#v, want %#v", mixedSharedPath, wantMixedSharedPath)
	}
	for index, want := range wantMixedSharedPath {
		if got, exists := mixedSharedPath[index]; !exists || got != want {
			t.Fatalf("mixed shared retry path[%d] = %v (exists=%v), want %v; full path %#v", index, got, exists, want, mixedSharedPath)
		}
	}
	if mixedSharedNode.Kind != ArrayNode || len(mixedSharedNode.Children) != 4 {
		t.Fatalf("mixed shared root = %#v, want four children", mixedSharedNode)
	}
	if emptySibling := mixedSharedNode.Children[0]; emptySibling.Kind != ArrayNode || len(emptySibling.Children) != 0 {
		t.Fatalf("empty sibling = %#v, want empty array", emptySibling)
	}
	assertClosedSharedCycle := func(label string, branch Node, wrapper bool) {
		t.Helper()
		current := branch
		if wrapper {
			if current.Kind != ArrayNode || len(current.Children) != 1 {
				t.Errorf("%s wrapper = %#v, want one shared-cycle child", label, current)
				return
			}
			current = current.Children[0]
		}
		if current.Kind != ArrayNode || len(current.Children) != 1 ||
			current.Children[0].Kind != ArrayNode || len(current.Children[0].Children) != 0 {
			t.Errorf("%s shared cycle = %#v, want one finite cycle-closing leaf", label, current)
		}
	}
	assertClosedSharedCycle("direct shared reference", mixedSharedNode.Children[3], false)
	assertClosedSharedCycle("first wrapper", mixedSharedNode.Children[1], true)
	assertClosedSharedCycle("second wrapper", mixedSharedNode.Children[2], true)

	// Two multi-level wrappers converge on the same self-cycle. The first
	// sibling completes, while the deeper second sibling exceeds the depth
	// limit at the cycle-closing node. Retrying with a larger limit reaches
	// a malformed final reference; repairing that reference then permits a
	// final retry with the same caller-owned path map.
	multiWrapperSequence := &lexer.BinaryObjectSequence{
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 3}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 5, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 6, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 999, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 5, Length: 1}},
		},
	}
	multiWrapperPath := map[int]bool{90: true, 91: false}
	wantMultiWrapperPath := map[int]bool{90: true, 91: false}
	assertMultiWrapperPath := func(stage string) {
		t.Helper()
		if len(multiWrapperPath) != len(wantMultiWrapperPath) {
			t.Fatalf("%s changed caller path keys: got %#v, want %#v", stage, multiWrapperPath, wantMultiWrapperPath)
		}
		for index, want := range wantMultiWrapperPath {
			if got, exists := multiWrapperPath[index]; !exists || got != want {
				t.Fatalf("%s path[%d] = %v (exists=%v), want %v; full path %#v", stage, index, got, exists, want, multiWrapperPath)
			}
		}
	}
	if _, err := binaryObjectNode(multiWrapperSequence, 0, multiWrapperPath, 1, position, position, 5); err == nil {
		t.Fatal("expected deeper shared-cycle sibling to exceed max depth 5")
	} else if syntaxErr, ok := err.(*SyntaxError); !ok || syntaxErr.Message != "binary object nesting depth exceeded" {
		t.Fatalf("multi-wrapper depth error = %#v, want nesting-depth SyntaxError", err)
	}
	assertMultiWrapperPath("depth failure")

	if _, err := binaryObjectNode(multiWrapperSequence, 0, multiWrapperPath, 1, position, position, 8); err == nil {
		t.Fatal("expected malformed final array reference after shared-cycle siblings")
	} else if syntaxErr, ok := err.(*SyntaxError); !ok || syntaxErr.Message != "binary array reference is outside sequence" {
		t.Fatalf("multi-wrapper range error = %#v, want out-of-sequence SyntaxError", err)
	}
	assertMultiWrapperPath("range failure")

	multiWrapperSequence.Objects[3] = lexer.BinaryObject{Type: 1, Value: int64(41)}
	multiWrapperNode, err := binaryObjectNode(multiWrapperSequence, 0, multiWrapperPath, 1, position, position, 8)
	if err != nil {
		t.Fatalf("multi-wrapper retry after repairing range failed: %v", err)
	}
	assertMultiWrapperPath("successful retry")
	if multiWrapperNode.Kind != ArrayNode || len(multiWrapperNode.Children) != 3 {
		t.Fatalf("multi-wrapper root = %#v, want three children", multiWrapperNode)
	}
	assertCycleLeaf := func(label string, node Node) {
		t.Helper()
		if node.Kind != ArrayNode || len(node.Children) != 1 ||
			node.Children[0].Kind != ArrayNode || len(node.Children[0].Children) != 1 ||
			node.Children[0].Children[0].Kind != ArrayNode ||
			len(node.Children[0].Children[0].Children) != 0 {
			t.Errorf("%s = %#v, want two wrappers ending in a finite cycle leaf", label, node)
		}
	}
	assertCycleLeaf("first multi-wrapper sibling", multiWrapperNode.Children[0])
	secondWrapper := multiWrapperNode.Children[1]
	if secondWrapper.Kind != ArrayNode || len(secondWrapper.Children) != 1 {
		t.Fatalf("second multi-wrapper sibling = %#v, want one nested wrapper", secondWrapper)
	}
	assertCycleLeaf("second multi-wrapper nested branch", secondWrapper.Children[0])
	lastMultiWrapperSibling := multiWrapperNode.Children[2]
	if lastMultiWrapperSibling.Kind != AtomNode || lastMultiWrapperSibling.Token.Kind != lexer.Integer ||
		lastMultiWrapperSibling.Token.Value != int64(41) {
		t.Fatalf("repaired multi-wrapper sibling = %#v, want integer 41", lastMultiWrapperSibling)
	}

	// A three-node strongly connected component has overlapping back-edges:
	// A -> B -> C -> {A, B}. Each root sibling enters the same component at
	// a different node. A malformed sibling after all three expansions
	// exercises deferred path cleanup across nested and cross-linked cycles.
	crossLinkedSequence := &lexer.BinaryObjectSequence{
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 4}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 3, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 2}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 999, Length: 1}},
		},
	}
	crossLinkedPath := map[int]bool{70: true, 71: false}
	wantCrossLinkedPath := map[int]bool{70: true, 71: false}
	assertCrossLinkedPath := func(stage string) {
		t.Helper()
		if len(crossLinkedPath) != len(wantCrossLinkedPath) {
			t.Fatalf("%s changed caller path keys: got %#v, want %#v", stage, crossLinkedPath, wantCrossLinkedPath)
		}
		for index, want := range wantCrossLinkedPath {
			if got, exists := crossLinkedPath[index]; !exists || got != want {
				t.Fatalf("%s path[%d] = %v (exists=%v), want %v; full path %#v", stage, index, got, exists, want, crossLinkedPath)
			}
		}
	}
	if _, err := binaryObjectNode(crossLinkedSequence, 0, crossLinkedPath, 1, position, position, 12); err == nil {
		t.Fatal("expected trailing invalid reference after expanding cross-linked cycle component")
	} else if syntaxErr, ok := err.(*SyntaxError); !ok || syntaxErr.Message != "binary array reference is outside sequence" {
		t.Fatalf("cross-linked cycle error = %#v, want out-of-sequence SyntaxError", err)
	}
	assertCrossLinkedPath("cross-linked range failure")

	crossLinkedSequence.Objects[4] = lexer.BinaryObject{Type: 1, Value: int64(43)}
	crossLinkedNode, err := binaryObjectNode(crossLinkedSequence, 0, crossLinkedPath, 1, position, position, 12)
	if err != nil {
		t.Fatalf("cross-linked cycle retry failed: %v", err)
	}
	assertCrossLinkedPath("cross-linked successful retry")
	if crossLinkedNode.Kind != ArrayNode || len(crossLinkedNode.Children) != 4 {
		t.Fatalf("cross-linked root = %#v, want three SCC entries and one atom", crossLinkedNode)
	}
	assertCrossLinkedEntry := func(label string, entry Node) {
		t.Helper()
		if entry.Kind != ArrayNode || len(entry.Children) == 0 {
			t.Errorf("%s = %#v, want expanded array entry", label, entry)
		}
	}
	assertCrossLinkedEntry("entry A", crossLinkedNode.Children[0])
	assertCrossLinkedEntry("entry B", crossLinkedNode.Children[1])
	assertCrossLinkedEntry("entry C", crossLinkedNode.Children[2])
	lastCrossLinked := crossLinkedNode.Children[3]
	if lastCrossLinked.Kind != AtomNode || lastCrossLinked.Token.Kind != lexer.Integer ||
		lastCrossLinked.Token.Value != int64(43) {
		t.Fatalf("repaired cross-linked sibling = %#v, want integer 43", lastCrossLinked)
	}

	// Two strongly connected components are connected by a one-way edge.
	// The first component (A <-> B) reaches the second (D <-> E, with F
	// pointing back to E); the root also enters the second component directly.
	// A depth failure in the nested component is followed by a range failure
	// on a retry, then a successful retry with the same caller-owned path map.
	multiComponentSequence := &lexer.BinaryObjectSequence{
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 7}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 2, Length: 2}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 5, Length: 2}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 5, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 999, Length: 1}},
		},
	}
	multiComponentPath := map[int]bool{60: true, 61: false, 62: true}
	wantMultiComponentPath := map[int]bool{60: true, 61: false, 62: true}
	assertMultiComponentPath := func(stage string) {
		t.Helper()
		if len(multiComponentPath) != len(wantMultiComponentPath) {
			t.Fatalf("%s changed caller path keys: got %#v, want %#v", stage, multiComponentPath, wantMultiComponentPath)
		}
		for index, want := range wantMultiComponentPath {
			if got, exists := multiComponentPath[index]; !exists || got != want {
				t.Fatalf("%s path[%d] = %v (exists=%v), want %v; full path %#v", stage, index, got, exists, want, multiComponentPath)
			}
		}
	}
	if _, err := binaryObjectNode(multiComponentSequence, 0, multiComponentPath, 1, position, position, 5); err == nil {
		t.Fatal("expected nested second component to exceed max depth 5")
	} else if syntaxErr, ok := err.(*SyntaxError); !ok || syntaxErr.Message != "binary object nesting depth exceeded" {
		t.Fatalf("multi-component depth error = %#v, want nesting-depth SyntaxError", err)
	}
	assertMultiComponentPath("multi-component depth failure")

	if _, err := binaryObjectNode(multiComponentSequence, 0, multiComponentPath, 1, position, position, 8); err == nil {
		t.Fatal("expected trailing invalid reference after both cyclic components")
	} else if syntaxErr, ok := err.(*SyntaxError); !ok || syntaxErr.Message != "binary array reference is outside sequence" {
		t.Fatalf("multi-component range error = %#v, want out-of-sequence SyntaxError", err)
	}
	assertMultiComponentPath("multi-component range failure")

	multiComponentSequence.Objects[7] = lexer.BinaryObject{Type: 1, Value: int64(47)}
	multiComponentNode, err := binaryObjectNode(multiComponentSequence, 0, multiComponentPath, 1, position, position, 8)
	if err != nil {
		t.Fatalf("multi-component retry after repairing range failed: %v", err)
	}
	assertMultiComponentPath("multi-component successful retry")
	if multiComponentNode.Kind != ArrayNode || len(multiComponentNode.Children) != 7 {
		t.Fatalf("multi-component root = %#v, want seven indexed entries", multiComponentNode)
	}
	firstComponentEntry := multiComponentNode.Children[0]
	if firstComponentEntry.Kind != ArrayNode || len(firstComponentEntry.Children) != 2 ||
		firstComponentEntry.Children[0].Kind != ArrayNode || len(firstComponentEntry.Children[0].Children) != 1 ||
		firstComponentEntry.Children[0].Children[0].Kind != ArrayNode ||
		len(firstComponentEntry.Children[0].Children[0].Children) != 0 {
		t.Errorf("first component expansion = %#v, want A/B cycle with finite closure", firstComponentEntry)
	}
	nestedSecondComponent := firstComponentEntry.Children[1].Children[0]
	if nestedSecondComponent.Kind != ArrayNode || len(nestedSecondComponent.Children) != 2 {
		t.Errorf("nested second component = %#v, want D with E/F children", nestedSecondComponent)
	}
	directSecondComponent := multiComponentNode.Children[3]
	if directSecondComponent.Kind != ArrayNode || len(directSecondComponent.Children) != 2 {
		t.Errorf("direct second component = %#v, want D with E/F children", directSecondComponent)
	}
	lastMultiComponent := multiComponentNode.Children[6]
	if lastMultiComponent.Kind != AtomNode || lastMultiComponent.Token.Kind != lexer.Integer ||
		lastMultiComponent.Token.Value != int64(47) {
		t.Fatalf("repaired multi-component sibling = %#v, want integer 47", lastMultiComponent)
	}

	// Empty arrays and multiple root entries into a shared two-node SCC are
	// followed by one invalid reference. Exercise two distinct validation
	// failures (negative offset, then out-of-range offset) before repairing
	// the same object to an atom and retrying with the same path map.
	mixedEmptyCycleSequence := &lexer.BinaryObjectSequence{
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 4}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 6, Length: 0}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 3, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 2, Length: 2}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: -1, Length: 1}},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 5, Length: 0}},
		},
	}
	mixedEmptyCyclePath := map[int]bool{50: true, 51: false, 52: true}
	wantMixedEmptyCyclePath := map[int]bool{50: true, 51: false, 52: true}
	assertMixedEmptyCyclePath := func(stage string) {
		t.Helper()
		if len(mixedEmptyCyclePath) != len(wantMixedEmptyCyclePath) {
			t.Fatalf("%s changed caller path keys: got %#v, want %#v", stage, mixedEmptyCyclePath, wantMixedEmptyCyclePath)
		}
		for index, want := range wantMixedEmptyCyclePath {
			if got, exists := mixedEmptyCyclePath[index]; !exists || got != want {
				t.Fatalf("%s path[%d] = %v (exists=%v), want %v; full path %#v", stage, index, got, exists, want, mixedEmptyCyclePath)
			}
		}
	}
	if _, err := binaryObjectNode(mixedEmptyCycleSequence, 0, mixedEmptyCyclePath, 1, position, position, 10); err == nil {
		t.Fatal("expected negative array reference offset error")
	} else if syntaxErr, ok := err.(*SyntaxError); !ok || syntaxErr.Message != "binary array reference has negative offset or length" {
		t.Fatalf("negative array reference error = %#v, want negative-offset SyntaxError", err)
	}
	assertMixedEmptyCyclePath("negative-offset failure")

	mixedEmptyCycleSequence.Objects[4] = lexer.BinaryObject{Type: 9, Value: lexer.BinaryArrayReference{Offset: 999, Length: 1}}
	if _, err := binaryObjectNode(mixedEmptyCycleSequence, 0, mixedEmptyCyclePath, 1, position, position, 10); err == nil {
		t.Fatal("expected out-of-range array reference error after negative-offset repair")
	} else if syntaxErr, ok := err.(*SyntaxError); !ok || syntaxErr.Message != "binary array reference is outside sequence" {
		t.Fatalf("out-of-range array reference error = %#v, want range SyntaxError", err)
	}
	assertMixedEmptyCyclePath("range failure")

	mixedEmptyCycleSequence.Objects[4] = lexer.BinaryObject{Type: 1, Value: int64(53)}
	mixedEmptyCycleNode, err := binaryObjectNode(mixedEmptyCycleSequence, 0, mixedEmptyCyclePath, 1, position, position, 10)
	if err != nil {
		t.Fatalf("empty/shared-cycle retry after repairing reference failed: %v", err)
	}
	assertMixedEmptyCyclePath("successful retry")
	if mixedEmptyCycleNode.Kind != ArrayNode || len(mixedEmptyCycleNode.Children) != 4 {
		t.Fatalf("empty/shared-cycle root = %#v, want four children", mixedEmptyCycleNode)
	}
	if empty := mixedEmptyCycleNode.Children[0]; empty.Kind != ArrayNode || len(empty.Children) != 0 {
		t.Errorf("empty-array sibling = %#v, want empty ArrayNode", empty)
	}
	assertFiniteCycleEntry := func(label string, entry Node) {
		t.Helper()
		if entry.Kind != ArrayNode || len(entry.Children) != 1 ||
			entry.Children[0].Kind != ArrayNode || len(entry.Children[0].Children) != 2 ||
			entry.Children[0].Children[0].Kind != ArrayNode || len(entry.Children[0].Children[0].Children) != 0 ||
			entry.Children[0].Children[1].Kind != ArrayNode || len(entry.Children[0].Children[1].Children) != 0 {
			t.Errorf("%s = %#v, want finite expansion of shared two-node SCC", label, entry)
		}
	}
	assertFiniteCycleEntry("first shared-cycle entry", mixedEmptyCycleNode.Children[1])
	secondSharedCycleEntry := mixedEmptyCycleNode.Children[2]
	if secondSharedCycleEntry.Kind != ArrayNode || len(secondSharedCycleEntry.Children) != 2 {
		t.Errorf("second shared-cycle entry = %#v, want B with two cycle-closing children", secondSharedCycleEntry)
	} else {
		for i, child := range secondSharedCycleEntry.Children {
			if child.Kind != ArrayNode || len(child.Children) != 0 {
				t.Errorf("second shared-cycle entry child %d = %#v, want finite cycle leaf", i, child)
			}
		}
	}
	repairedMixedSibling := mixedEmptyCycleNode.Children[3]
	if repairedMixedSibling.Kind != AtomNode || repairedMixedSibling.Token.Kind != lexer.Integer ||
		repairedMixedSibling.Token.Value != int64(53) {
		t.Fatalf("repaired mixed sibling = %#v, want integer 53", repairedMixedSibling)
	}

}

func TestParsePreservesNameExecutionAndDecodedBytes(t *testing.T) {
	source := "run /lit //eval a#2Fb /x#20y //z#00q"
	tokens, err := lexer.New([]byte(source)).All()
	if err != nil {
		t.Fatalf("lex source: %v", err)
	}
	program, err := New(tokens).Parse()
	if err != nil {
		t.Fatalf("parse source: %v", err)
	}
	tests := []struct {
		kind       lexer.Kind
		value      string
		executable bool
		raw        string
	}{
		{lexer.Name, "run", true, "run"},
		{lexer.LiteralName, "lit", false, "/lit"},
		{lexer.ImmediatelyEvaluatedName, "eval", false, "//eval"},
		{lexer.Name, "a/b", true, "a#2Fb"},
		{lexer.LiteralName, "x y", false, "/x#20y"},
		{lexer.ImmediatelyEvaluatedName, string([]byte{'z', 0, 'q'}), false, "//z#00q"},
	}
	if len(program.Nodes) != len(tests) {
		t.Fatalf("nodes = %d, want %d: %#v", len(program.Nodes), len(tests), program.Nodes)
	}
	for i, tt := range tests {
		node := program.Nodes[i]
		if node.Kind != AtomNode || node.Token.Kind != tt.kind ||
			node.Token.Value != tt.value || node.Executable != tt.executable ||
			node.Token.Text != tt.raw {
			t.Errorf("node[%d] = {kind:%v token:%#v executable:%v}, want token kind %v value % x raw %q executable %v",
				i, node.Kind, node.Token, node.Executable, tt.kind, []byte(tt.value), tt.raw, tt.executable)
		}
	}
}


func TestParseBinaryObjectSequenceCycleHonorsMaxDepth(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 0, Length: 1}},
		},
	}
	tokens := []lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: seq},
		{Kind: lexer.EOF},
	}

	if _, err := NewWithMaxDepth(tokens, 2).Parse(); err == nil {
		t.Fatal("cycle-closing array at depth 3 must exceed max depth 2")
	} else if syntaxErr, ok := err.(*SyntaxError); !ok || syntaxErr.Message != "binary object nesting depth exceeded" {
		t.Fatalf("depth error = %#v, want binary object nesting depth exceeded", err)
	}

	if _, err := NewWithMaxDepth(tokens, 3).Parse(); err != nil {
		t.Fatalf("cycle-closing array at depth 3 should parse at max depth 3: %v", err)
	}
}


func TestParseBinaryObjectSequenceReferenceGraphTraversal(t *testing.T) {
	t.Run("multi-node cycle is bounded by depth", func(t *testing.T) {
		seq := &lexer.BinaryObjectSequence{
			TopLevelCount: 1,
			Objects: []lexer.BinaryObject{
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 0, Length: 1}},
			},
		}
		tokens := []lexer.Token{{Kind: lexer.BinaryObjectSequence, Value: seq}, {Kind: lexer.EOF}}
		if _, err := NewWithMaxDepth(tokens, 3).Parse(); err == nil {
			t.Fatal("two-array cycle closing at depth 4 must exceed max depth 3")
		}
		program, err := NewWithMaxDepth(tokens, 4).Parse()
		if err != nil {
			t.Fatalf("two-array cycle at max depth 4: %v", err)
		}
		root := program.Nodes[0]
		if len(root.Children) != 1 || len(root.Children[0].Children) != 1 ||
			len(root.Children[0].Children[0].Children) != 1 ||
			len(root.Children[0].Children[0].Children[0].Children) != 0 {
			t.Fatalf("cycle was not closed as a finite leaf: %#v", root)
		}
	})

	t.Run("shared array is expanded independently for siblings", func(t *testing.T) {
		seq := &lexer.BinaryObjectSequence{
			TopLevelCount: 2,
			Objects: []lexer.BinaryObject{
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
				{Type: 1, Value: int64(42)},
			},
		}
		tokens := []lexer.Token{{Kind: lexer.BinaryObjectSequence, Value: seq}, {Kind: lexer.EOF}}
		program, err := New(tokens).Parse()
		if err != nil {
			t.Fatalf("parse shared array references: %v", err)
		}
		root := program.Nodes[0]
		if len(root.Children) != 2 {
			t.Fatalf("root children = %d, want 2", len(root.Children))
		}
		for i, child := range root.Children {
			if child.Kind != ArrayNode || len(child.Children) != 1 ||
				child.Children[0].Token.Kind != lexer.Integer || child.Children[0].Token.Value != int64(42) {
				t.Errorf("sibling %d did not independently expand shared array: %#v", i, child)
			}
		}
	})

	t.Run("diamond branches independently expand a nested cyclic subgraph", func(t *testing.T) {
		seq := &lexer.BinaryObjectSequence{
			TopLevelCount: 1,
			Objects: []lexer.BinaryObject{
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 2}},
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 3, Length: 1}},
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 3, Length: 1}},
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 4, Length: 2}},
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 3, Length: 1}},
				{Type: 1, Value: int64(99)},
			},
		}
		tokens := []lexer.Token{{Kind: lexer.BinaryObjectSequence, Value: seq}, {Kind: lexer.EOF}}
		program, err := New(tokens).Parse()
		if err != nil {
			t.Fatalf("parse diamond graph with nested cycle: %v", err)
		}
		if len(program.Nodes) != 1 || len(program.Nodes[0].Children) != 1 ||
			len(program.Nodes[0].Children[0].Children) != 2 {
			t.Fatalf("diamond graph root shape = %#v", program.Nodes)
		}
		left, right := program.Nodes[0].Children[0].Children[0], program.Nodes[0].Children[0].Children[1]
		for i, branch := range []Node{left, right} {
			if branch.Kind != ArrayNode || len(branch.Children) != 1 {
				t.Fatalf("branch %d = %#v, want one shared-subgraph child", i, branch)
			}
			shared := branch.Children[0]
			if shared.Kind != ArrayNode || len(shared.Children) != 2 ||
				shared.Children[0].Kind != ArrayNode || len(shared.Children[0].Children) != 0 ||
				shared.Children[1].Token.Kind != lexer.Integer || shared.Children[1].Token.Value != int64(99) {
				t.Fatalf("branch %d shared cyclic subgraph = %#v", i, shared)
			}
		}

		// Both paths must materialize independent AST nodes even though they
		// traverse the same object-table records.
		left.Children[0].Children[1].Token.Value = int64(7)
		if right.Children[0].Children[1].Token.Value != int64(99) {
			t.Fatalf("mutating left materialization changed right branch: %#v", right)
		}
	})

	t.Run("nested empty reference at object-table end preserves following sibling", func(t *testing.T) {
		seq := &lexer.BinaryObjectSequence{
			TopLevelCount: 1,
			Objects: []lexer.BinaryObject{
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 2}},
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 3, Length: 0}},
				{Type: 1, Value: int64(73)},
			},
		}
		tokens := []lexer.Token{{Kind: lexer.BinaryObjectSequence, Value: seq}, {Kind: lexer.EOF}}
		program, err := New(tokens).Parse()
		if err != nil {
			t.Fatalf("parse nested empty end-boundary reference: %v", err)
		}
		if len(program.Nodes) != 1 || program.Nodes[0].Kind != ArrayNode ||
			len(program.Nodes[0].Children) != 2 {
			t.Fatalf("parent array shape = %#v", program.Nodes)
		}
		empty, sibling := program.Nodes[0].Children[0], program.Nodes[0].Children[1]
		if empty.Kind != ArrayNode || len(empty.Children) != 0 {
			t.Fatalf("nested end-boundary reference = %#v, want empty array", empty)
		}
		if sibling.Kind != AtomNode || sibling.Token.Kind != lexer.Integer ||
			sibling.Token.Value != int64(73) {
			t.Fatalf("sibling after empty reference = %#v, want integer 73", sibling)
		}
	})

	t.Run("repeated references to the same empty end boundary are independent", func(t *testing.T) {
		seq := &lexer.BinaryObjectSequence{
			TopLevelCount: 1,
			Objects: []lexer.BinaryObject{
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 3}},
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 4, Length: 0}},
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 4, Length: 0}},
				{Type: 1, Value: int64(73)},
			},
		}
		tokens := []lexer.Token{{Kind: lexer.BinaryObjectSequence, Value: seq}, {Kind: lexer.EOF}}
		program, err := New(tokens).Parse()
		if err != nil {
			t.Fatalf("parse repeated empty end-boundary references: %v", err)
		}
		if len(program.Nodes) != 1 || len(program.Nodes[0].Children) != 3 {
			t.Fatalf("parent array shape = %#v", program.Nodes)
		}
		first, second, sibling := program.Nodes[0].Children[0], program.Nodes[0].Children[1], program.Nodes[0].Children[2]
		for i, empty := range []Node{first, second} {
			if empty.Kind != ArrayNode || len(empty.Children) != 0 {
				t.Fatalf("empty reference %d = %#v, want independent empty array", i, empty)
			}
		}
		if sibling.Kind != AtomNode || sibling.Token.Kind != lexer.Integer ||
			sibling.Token.Value != int64(73) {
			t.Fatalf("sibling after repeated empty references = %#v, want integer 73", sibling)
		}

		// Mutating one materialized node must not alter the other empty node.
		first.Children = append(first.Children, Node{Kind: AtomNode, Token: lexer.Token{Kind: lexer.Integer, Value: int64(5)}})
		if len(second.Children) != 0 {
			t.Fatalf("mutating first empty node changed second node: %#v", second)
		}
	})

	t.Run("empty end-boundary sibling does not bypass self-cycle depth accounting", func(t *testing.T) {
		seq := &lexer.BinaryObjectSequence{
			TopLevelCount: 1,
			Objects: []lexer.BinaryObject{
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 2}},
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 3, Length: 0}},
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
			}
		}
		tokens := []lexer.Token{{Kind: lexer.BinaryObjectSequence, Value: seq}, {Kind: lexer.EOF}}
		if _, err := NewWithMaxDepth(tokens, 2).Parse(); err == nil {
			t.Fatal("self-cycle closing at depth 3 must exceed max depth 2")
		}
		program, err := NewWithMaxDepth(tokens, 3).Parse()
		if err != nil {
			t.Fatalf("parse mixed empty and self-cycle graph at max depth 3: %v", err)
		}
		if len(program.Nodes) != 1 || len(program.Nodes[0].Children) != 2 {
			t.Fatalf("mixed graph root shape = %#v", program.Nodes)
		}
		empty, cycle := program.Nodes[0].Children[0], program.Nodes[0].Children[1]
		if empty.Kind != ArrayNode || len(empty.Children) != 0 {
			t.Fatalf("empty end-boundary sibling = %#v, want empty array", empty)
		}
		if cycle.Kind != ArrayNode || len(cycle.Children) != 1 ||
			cycle.Children[0].Kind != ArrayNode || len(cycle.Children[0].Children) != 0 {
			t.Fatalf("self-cycle sibling was not finitely closed: %#v", cycle)
		}
	})

	t.Run("empty end-boundary sibling preserves mutual-cycle path and depth", func(t *testing.T) {
		seq := &lexer.BinaryObjectSequence{
			TopLevelCount: 1,
			Objects: []lexer.BinaryObject{
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 3}},
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 4, Length: 0}},
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 3, Length: 1}},
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
			}
		}
		tokens := []lexer.Token{{Kind: lexer.BinaryObjectSequence, Value: seq}, {Kind: lexer.EOF}}
		if _, err := NewWithMaxDepth(tokens, 3).Parse(); err == nil {
			t.Fatal("mutual-cycle closing edge at depth 4 must exceed max depth 3")
		}
		program, err := NewWithMaxDepth(tokens, 4).Parse()
		if err != nil {
			t.Fatalf("parse empty sibling and mutual cycle at max depth 4: %v", err)
		}
		if len(program.Nodes) != 1 || len(program.Nodes[0].Children) != 3 {
			t.Fatalf("mixed graph root shape = %#v", program.Nodes)
		}
		empty, first, second := program.Nodes[0].Children[0], program.Nodes[0].Children[1], program.Nodes[0].Children[2]
		if empty.Kind != ArrayNode || len(empty.Children) != 0 {
			t.Fatalf("empty end-boundary sibling = %#v, want empty array", empty)
		}
		if first.Kind != ArrayNode || len(first.Children) != 1 ||
			second.Kind != ArrayNode || len(second.Children) != 1 {
			t.Fatalf("mutual-cycle branches have unexpected shape: first=%#v second=%#v", first, second)
		}
		if first.Children[0].Kind != ArrayNode || len(first.Children[0].Children) != 1 ||
			first.Children[0].Children[0].Kind != ArrayNode ||
			len(first.Children[0].Children[0].Children) != 0 {
			t.Fatalf("mutual cycle did not close as a finite leaf: %#v", first)
		}
		if second.Children[0].Kind != ArrayNode || len(second.Children[0].Children) != 1 ||
			second.Children[0].Children[0].Kind != ArrayNode ||
			len(second.Children[0].Children[0].Children) != 0 {
			t.Fatalf("reverse mutual cycle did not close as a finite leaf: %#v", second)
		}
	})
}


func TestNewDetachesMutableTokenPayloads(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
			{Type: 1, Value: int64(42)},
		},
	}
	homogeneous := []any{int64(7), float64(2.5)}
	tokens := []lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: seq},
		{Kind: lexer.HomogeneousNumberArray, Value: homogeneous},
		{Kind: lexer.EOF},
	}
	p := New(tokens)

	// Mutate every caller-owned container after parser construction.
	seq.Objects[0].Value = lexer.BinaryArrayReference{Offset: 99, Length: 1}
	seq.Objects[1].Value = int64(99)
	homogeneous[0] = int64(99)
	tokens[0].Value = nil
	tokens[1].Value = nil

	program, err := p.Parse()
	if err != nil {
		t.Fatalf("parse detached token snapshot: %v", err)
	}
	if len(program.Nodes) != 2 {
		t.Fatalf("node count = %d, want 2", len(program.Nodes))
	}
	array := program.Nodes[0]
	if len(array.Children) != 1 || array.Children[0].Token.Value != int64(42) {
		t.Fatalf("BOS payload changed after New: %#v", array)
	}
	values := program.Nodes[1]
	if len(values.Children) != 2 || values.Children[0].Token.Value != int64(7) ||
		values.Children[1].Token.Value != float64(2.5) {
		t.Fatalf("homogeneous array payload changed after New: %#v", values)
	}
}

// TestCloneTokenValueByteSlicesDetachesBytesAndPreservesNilness covers the
// mutable byte-slice snapshot path, including the distinction between nil and
// a non-nil empty payload. Nested byte slices are cloned through []any too.
func TestCloneTokenValueByteSlicesDetachesBytesAndPreservesNilness(t *testing.T) {
	original := []byte{1, 2, 3}
	empty := make([]byte, 0)
	var nilBytes []byte
	nested := []any{[]byte{4, 5}}

	cloned := cloneTokenValue(original).([]byte)
	clonedEmpty := cloneTokenValue(empty).([]byte)
	clonedNil := cloneTokenValue(nilBytes).([]byte)
	clonedNested := cloneTokenValue(nested).([]any)
	clonedNestedBytes := clonedNested[0].([]byte)

	original[0] = 9
	nested[0].([]byte)[0] = 8

	if cloned[0] != 1 || cloned[1] != 2 || cloned[2] != 3 {
		t.Fatalf("cloned bytes = %v, want [1 2 3]", cloned)
	}
	if clonedNestedBytes[0] != 4 || clonedNestedBytes[1] != 5 {
		t.Fatalf("nested cloned bytes = %v, want [4 5]", clonedNestedBytes)
	}
	if clonedEmpty == nil || len(clonedEmpty) != 0 {
		t.Fatalf("cloned empty bytes = %#v, want non-nil empty slice", clonedEmpty)
	}
	if clonedNil != nil {
		t.Fatalf("cloned nil bytes = %#v, want nil", clonedNil)
	}
	var nilValues []any
	emptyValues := make([]any, 0)
	clonedNilValues := cloneTokenValue(nilValues).([]any)
	clonedEmptyValues := cloneTokenValue(emptyValues).([]any)
	if clonedNilValues != nil {
		t.Fatalf("cloned nil values = %#v, want nil", clonedNilValues)
	}
	if clonedEmptyValues == nil || len(clonedEmptyValues) != 0 {
		t.Fatalf("cloned empty values = %#v, want non-nil empty slice", clonedEmptyValues)
	}

	var nilSequence *lexer.BinaryObjectSequence
	if got := cloneTokenValue(nilSequence); got != (*lexer.BinaryObjectSequence)(nil) {
		t.Fatalf("cloned nil binary sequence = %#v, want typed nil", got)
	}
}

// TestCloneTokenValuePreservesCyclicPayloadGraphs ensures defensive snapshot
// cloning terminates and preserves self-references in mutable token payloads.
func TestCloneTokenValuePreservesCyclicPayloadGraphs(t *testing.T) {
	cyclicValues := make([]any, 1)
	cyclicValues[0] = cyclicValues
	clonedValues := cloneTokenValue(cyclicValues).([]any)
	innerValues, ok := clonedValues[0].([]any)
	if !ok {
		t.Fatalf("cloned cyclic value type = %T, want []any", clonedValues[0])
	}
	if &innerValues[0] != &clonedValues[0] {
		t.Fatal("cloned []any self-reference does not point to the cloned slice")
	}

	sequence := &lexer.BinaryObjectSequence{TokenType: 129, Tag: 7, TopLevelCount: 1, Executable: true, TotalSize: 88, Objects: make([]lexer.BinaryObject, 1)}
	sequence.Objects[0].Value = sequence
	clonedSequence := cloneTokenValue(sequence).(*lexer.BinaryObjectSequence)
	if clonedSequence.TokenType != sequence.TokenType || clonedSequence.Tag != sequence.Tag || clonedSequence.TopLevelCount != sequence.TopLevelCount || clonedSequence.Executable != sequence.Executable || clonedSequence.TotalSize != sequence.TotalSize {
		t.Fatalf("cloned sequence metadata = %+v, want %+v", clonedSequence, sequence)
	}
	backReference, ok := clonedSequence.Objects[0].Value.(*lexer.BinaryObjectSequence)
	if !ok {
		t.Fatalf("cloned sequence back-reference type = %T, want *lexer.BinaryObjectSequence", clonedSequence.Objects[0].Value)
	}
	if backReference != clonedSequence {
		t.Fatal("cloned binary sequence back-reference does not point to the cloned sequence")
	}
	if clonedSequence == sequence {
		t.Fatal("cloned binary sequence aliases the original sequence")
	}
}

func TestCloneTokenValueDistinguishesOverlappingSliceViews(t *testing.T) {
	backing := []any{int64(11), int64(22), int64(33)}
	shortView := backing[:1]
	longView := backing[:3]
	payload := []any{shortView, longView}

	cloned := cloneTokenValue(payload).([]any)
	if len(cloned) != 2 {
		t.Fatalf("cloned outer length = %d, want 2", len(cloned))
	}
	clonedShort, ok := cloned[0].([]any)
	if !ok {
		t.Fatalf("cloned short view type = %T, want []any", cloned[0])
	}
	clonedLong, ok := cloned[1].([]any)
	if !ok {
		t.Fatalf("cloned long view type = %T, want []any", cloned[1])
	}
	if len(clonedShort) != 1 || len(clonedLong) != 3 {
		t.Fatalf("cloned view lengths = %d and %d, want 1 and 3", len(clonedShort), len(clonedLong))
	}
	backing[0] = int64(99)
	backing[2] = int64(99)
	if clonedShort[0] != int64(11) || clonedLong[2] != int64(33) {
		t.Fatalf("cloned views still alias caller backing array: %#v / %#v", clonedShort, clonedLong)
	}
}

func TestCloneTokenValuePreservesAndDetachesSliceCapacity(t *testing.T) {
	backing := []any{int64(41), int64(42), int64(43)}
	view := backing[:1]
	clonedOuter := cloneTokenValue([]any{view}).([]any)
	clonedView, ok := clonedOuter[0].([]any)
	if !ok {
		t.Fatalf("cloned view type = %T, want []any", clonedOuter[0])
	}
	if len(clonedView) != 1 || cap(clonedView) != 3 {
		t.Fatalf("cloned view len/cap = %d/%d, want 1/3", len(clonedView), cap(clonedView))
	}
	backing[1] = int64(99)
	backing[2] = int64(100)
	extended := clonedView[:cap(clonedView)]
	if extended[1] != int64(42) || extended[2] != int64(43) {
		t.Fatalf("resliced clone aliases original backing array: %#v", extended)
	}
}

func TestCloneTokenValuePreservesByteAndBinaryObjectCapacity(t *testing.T) {
	byteBacking := []byte{7, 8, 9}
	byteView := byteBacking[:1]
	clonedBytes := cloneTokenValue(byteView).([]byte)
	if len(clonedBytes) != 1 || cap(clonedBytes) != 3 {
		t.Fatalf("cloned byte len/cap = %d/%d, want 1/3", len(clonedBytes), cap(clonedBytes))
	}
	byteBacking[1], byteBacking[2] = 80, 90
	extendedBytes := clonedBytes[:cap(clonedBytes)]
	if extendedBytes[0] != 7 || extendedBytes[1] != 8 || extendedBytes[2] != 9 {
		t.Fatalf("resliced byte clone = %v, want [7 8 9]", extendedBytes)
	}

	objectBacking := []lexer.BinaryObject{
		{Type: 1, Value: int64(11)},
		{Type: 1, Value: int64(22)},
	}
	sequence := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: objectBacking[:1]}
	clonedSequence := cloneTokenValue(sequence).(*lexer.BinaryObjectSequence)
	if len(clonedSequence.Objects) != 1 || cap(clonedSequence.Objects) != 2 {
		t.Fatalf("cloned object len/cap = %d/%d, want 1/2", len(clonedSequence.Objects), cap(clonedSequence.Objects))
	}
	objectBacking[1].Value = int64(99)
	if got := clonedSequence.Objects[:cap(clonedSequence.Objects)][1].Value; got != int64(22) {
		t.Fatalf("resliced binary object clone value = %#v, want 22", got)
	}

	nilSequence := &lexer.BinaryObjectSequence{}
	clonedNilSequence := cloneTokenValue(nilSequence).(*lexer.BinaryObjectSequence)
	if clonedNilSequence.Objects != nil {
		t.Fatalf("cloned nil Objects = %#v, want nil", clonedNilSequence.Objects)
	}
}

func TestParseBinaryObjectSequenceRejectsInvalidObjectPayloads(t *testing.T) {
	tests := []struct {
		name string
		object lexer.BinaryObject
	}{
		{name: "null payload", object: lexer.BinaryObject{Type: 0, Value: int64(1)}},
		{name: "integer payload", object: lexer.BinaryObject{Type: 1, Value: "1"}},
		{name: "real payload", object: lexer.BinaryObject{Type: 2, Value: int64(1)}},
		{name: "name payload", object: lexer.BinaryObject{Type: 3, Value: int64(1)}},
		{name: "immediately evaluated name payload", object: lexer.BinaryObject{Type: 6, Value: int64(1)}},
		{name: "boolean payload", object: lexer.BinaryObject{Type: 4, Value: int64(1)}},
		{name: "string payload", object: lexer.BinaryObject{Type: 5, Value: []byte("text")}},
		{name: "array reference payload", object: lexer.BinaryObject{Type: 9, Value: "not a reference"}},
		{name: "unsupported object type 7", object: lexer.BinaryObject{Type: 7}},
		{name: "unsupported object type 8", object: lexer.BinaryObject{Type: 8}},
		{name: "mark payload", object: lexer.BinaryObject{Type: 10, Value: false}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seq := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: []lexer.BinaryObject{tt.object}}
			tokens := []lexer.Token{{Kind: lexer.BinaryObjectSequence, Value: seq}, {Kind: lexer.EOF}}
			if _, err := New(tokens).Parse(); err == nil {
				t.Fatal("expected invalid binary object payload error")
			}
		})
	}
}

func TestParseBinaryObjectSequenceRejectsInvalidArrayReferenceRanges(t *testing.T) {
	tests := []struct {
		name string
		ref  lexer.BinaryArrayReference
	}{
		{name: "negative offset", ref: lexer.BinaryArrayReference{Offset: -1, Length: 0}},
		{name: "negative length", ref: lexer.BinaryArrayReference{Offset: 0, Length: -1}},
		{name: "offset beyond object list", ref: lexer.BinaryArrayReference{Offset: 2, Length: 0}},
		{name: "length beyond object list", ref: lexer.BinaryArrayReference{Offset: 0, Length: 2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seq := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: []lexer.BinaryObject{{Type: 9, Value: tt.ref}}}
			tokens := []lexer.Token{{Kind: lexer.BinaryObjectSequence, Value: seq}, {Kind: lexer.EOF}}
			if _, err := New(tokens).Parse(); err == nil {
				t.Fatal("expected invalid binary array reference error")
			}
		})
	}
}

func TestParseRejectsMalformedEncodedNamePayload(t *testing.T) {
	tests := []struct {
		name  string
		value any
	}{
		{name: "nil", value: nil},
		{name: "string", value: "name"},
		{name: "integer", value: int64(12)},
		{name: "wrong pointer", value: &lexer.EncodedSystemName{Index: 12}},
		{name: "uint32 index is not a typed encoded name", value: uint32(12)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := []lexer.Token{
				{Kind: lexer.EncodedName, Value: tt.value},
				{Kind: lexer.EOF},
			}
			if _, err := New(tokens).Parse(); err == nil {
				t.Fatal("expected malformed encoded-name payload error")
			}
		})
	}
}

func TestParseRejectsMalformedAtomicTokenPayloads(t *testing.T) {
	tests := []struct {
		name string
		kind lexer.Kind
		value any
	}{
		{name: "integer", kind: lexer.Integer, value: "1"},
		{name: "real", kind: lexer.Real, value: int64(1)},
		{name: "name", kind: lexer.Name, value: int64(1)},
		{name: "literal name", kind: lexer.LiteralName, value: nil},
		{name: "immediately evaluated name", kind: lexer.ImmediatelyEvaluatedName, value: false},
		{name: "string", kind: lexer.String, value: []byte("text")},
		{name: "boolean", kind: lexer.Boolean, value: "true"},
		{name: "null", kind: lexer.Null, value: false},
		{name: "mark", kind: lexer.Mark, value: int64(0)},
		{name: "encoded name", kind: lexer.EncodedName, value: "system-name"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := []lexer.Token{
				{Kind: tt.kind, Value: tt.value},
				{Kind: lexer.EOF},
			}
			if _, err := New(tokens).Parse(); err == nil {
				t.Fatalf("expected malformed %s payload error", tt.kind)
			}
		})
	}
}

func TestParseAcceptsValidAtomicTokenPayloads(t *testing.T) {
	tokens := []lexer.Token{
		{Kind: lexer.Integer, Value: int64(1)},
		{Kind: lexer.Real, Value: float64(1.5)},
		{Kind: lexer.Name, Value: "name"},
		{Kind: lexer.LiteralName, Value: "literal"},
		{Kind: lexer.ImmediatelyEvaluatedName, Value: "immediate"},
		{Kind: lexer.String, Value: "string"},
		{Kind: lexer.Boolean, Value: true},
		{Kind: lexer.EncodedName, Value: lexer.EncodedSystemName{Index: 7}},
		{Kind: lexer.Null},
		{Kind: lexer.Mark},
		{Kind: lexer.EOF},
	}
	program, err := New(tokens).Parse()
	if err != nil {
		t.Fatalf("valid atomic payloads rejected: %v", err)
	}
	if len(program.Nodes) != len(tokens)-1 {
		t.Fatalf("parsed node count = %d, want %d", len(program.Nodes), len(tokens)-1)
	}
}


func TestParseEmptyHomogeneousNumberArray(t *testing.T) {
	tokens := []lexer.Token{
		{
			Kind:  lexer.HomogeneousNumberArray,
			Value: []any{},
			Start: lexer.Position{Line: 1, Column: 1},
			End:   lexer.Position{Line: 1, Column: 5},
		},
		{Kind: lexer.EOF, Start: lexer.Position{Line: 1, Column: 5}, End: lexer.Position{Line: 1, Column: 5}},
	}
	program, err := New(tokens).Parse()
	if err != nil {
		t.Fatal(err)
	}
	if len(program.Nodes) != 1 {
		t.Fatalf("top-level nodes = %d, want 1", len(program.Nodes))
	}
	node := program.Nodes[0]
	if node.Kind != ArrayNode || node.Token.Kind != lexer.HomogeneousNumberArray {
		t.Fatalf("node = %#v, want homogeneous array node", node)
	}
	if node.Children == nil || len(node.Children) != 0 {
		t.Fatalf("empty homogeneous array children = %#v, want non-nil empty slice", node.Children)
	}
}

// TestValidateAtomPayload exercises the parser's atomic-token contract directly.
// Keep these cases in the parser's single module test file so validation
// coverage does not create a collection of one-off test files.
func TestValidateAtomPayloadIgnoresNonAtomicTokenKinds(t *testing.T) {
	kinds := []lexer.Kind{
		lexer.EOF,
		lexer.Illegal,
		lexer.ArrayStart,
		lexer.ArrayEnd,
		lexer.ProcedureStart,
		lexer.ProcedureEnd,
		lexer.DictionaryStart,
		lexer.DictionaryEnd,
		lexer.BinaryObjectSequence,
		lexer.HomogeneousNumberArray,
		lexer.Kind(255),
	}
	for _, kind := range kinds {
		t.Run(kind.String(), func(t *testing.T) {
			if err := validateAtomPayload(lexer.Token{Kind: kind, Value: struct{} {}}); err != nil {
				t.Fatalf("validateAtomPayload(%s) = %v, want nil for non-atomic token", kind, err)
			}
		})
	}
}

func TestValidateAtomPayload(t *testing.T) {
	tests := []struct {
		name    string
		token   lexer.Token
		wantErr bool
	}{
		{name: "integer", token: lexer.Token{Kind: lexer.Integer, Value: int64(7)}},
		{name: "invalid integer", token: lexer.Token{Kind: lexer.Integer, Value: "7"}, wantErr: true},
		{name: "real", token: lexer.Token{Kind: lexer.Real, Value: float64(1.25)}},
		{name: "invalid real", token: lexer.Token{Kind: lexer.Real, Value: int64(1)}, wantErr: true},
		{name: "name", token: lexer.Token{Kind: lexer.Name, Value: "name"}},
		{name: "literal name", token: lexer.Token{Kind: lexer.LiteralName, Value: "name"}},
		{name: "immediately evaluated name", token: lexer.Token{Kind: lexer.ImmediatelyEvaluatedName, Value: "name"}},
		{name: "string", token: lexer.Token{Kind: lexer.String, Value: "text"}},
		{name: "invalid string", token: lexer.Token{Kind: lexer.String, Value: []byte("text")}, wantErr: true},
		{name: "boolean", token: lexer.Token{Kind: lexer.Boolean, Value: true}},
		{name: "invalid boolean", token: lexer.Token{Kind: lexer.Boolean, Value: "true"}, wantErr: true},
		{name: "encoded system name", token: lexer.Token{Kind: lexer.EncodedName, Value: lexer.EncodedSystemName{Index: 9}}},
		{name: "invalid encoded system name", token: lexer.Token{Kind: lexer.EncodedName, Value: "name"}, wantErr: true},
		{name: "null", token: lexer.Token{Kind: lexer.Null}},
		{name: "invalid null", token: lexer.Token{Kind: lexer.Null, Value: false}, wantErr: true},
		{name: "mark", token: lexer.Token{Kind: lexer.Mark}},
		{name: "invalid mark", token: lexer.Token{Kind: lexer.Mark, Value: int64(1)}, wantErr: true},
		{name: "non-atomic token is ignored", token: lexer.Token{Kind: lexer.ArrayStart}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateAtomPayload(tt.token)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateAtomPayload(%s, %#v) error = %v, wantErr %v", tt.token.Kind, tt.token.Value, err, tt.wantErr)
			}
		})
	}
}


// TestCloneTokenValuePreservesSharedSliceIdentity verifies that repeated
// references to the same []any view resolve to one detached clone, rather
// than producing independent copies or retaining the caller's backing array.
func TestCloneTokenValuePreservesSharedSliceIdentity(t *testing.T) {
	backing := []any{int64(17), int64(29)}
	shared := backing[:]
	payload := []any{shared, shared}

	cloned := cloneTokenValue(payload).([]any)
	if len(cloned) != 2 {
		t.Fatalf("cloned outer length = %d, want 2", len(cloned))
	}
	first, ok := cloned[0].([]any)
	if !ok {
		t.Fatalf("first cloned view type = %T, want []any", cloned[0])
	}
	second, ok := cloned[1].([]any)
	if !ok {
		t.Fatalf("second cloned view type = %T, want []any", cloned[1])
	}
	if len(first) == 0 || len(second) == 0 || &first[0] != &second[0] {
		t.Fatal("repeated references to one source slice did not preserve clone identity")
	}
	backing[0] = int64(99)
	if first[0] != int64(17) || second[1] != int64(29) {
		t.Fatalf("shared clone aliases source or changed unexpectedly: %#v / %#v", first, second)
	}
	first[0] = int64(41)
	if second[0] != int64(41) {
		t.Fatalf("shared clone views no longer alias each other: %#v / %#v", first, second)
	}
}


// TestCloneTokenValuePreservesEmptySliceCapacityAndIdentity covers a zero-length
// view with spare capacity. The clone must retain the resliceable range and
// preserve identity when that exact empty view appears more than once.
func TestCloneTokenValuePreservesEmptySliceCapacityAndIdentity(t *testing.T) {
	backing := []any{int64(31), int64(47)}
	emptyView := backing[:0]
	cloned := cloneTokenValue([]any{emptyView, emptyView}).([]any)
	if len(cloned) != 2 {
		t.Fatalf("cloned outer length = %d, want 2", len(cloned))
	}
	first, ok := cloned[0].([]any)
	if !ok {
		t.Fatalf("first empty view type = %T, want []any", cloned[0])
	}
	second, ok := cloned[1].([]any)
	if !ok {
		t.Fatalf("second empty view type = %T, want []any", cloned[1])
	}
	if len(first) != 0 || len(second) != 0 || cap(first) != 2 || cap(second) != 2 {
		t.Fatalf("empty clone len/cap = %d/%d and %d/%d, want 0/2 for both", len(first), cap(first), len(second), cap(second))
	}
	firstFull := first[:cap(first)]
	secondFull := second[:cap(second)]
	if &firstFull[0] != &secondFull[0] {
		t.Fatal("repeated empty views did not preserve cloned backing-array identity")
	}
	backing[0], backing[1] = int64(99), int64(100)
	if firstFull[0] != int64(31) || firstFull[1] != int64(47) {
		t.Fatalf("resliced empty clone aliases original backing array: %#v", firstFull)
	}
}


func TestCloneTokenValuePreservesSharedByteSliceIdentity(t *testing.T) {
	backing := []byte{3, 5, 8, 13}
	shared := backing[:2]
	payload := []any{shared, shared}
	cloned := cloneTokenValue(payload).([]any)
	if len(cloned) != 2 {
		t.Fatalf("cloned outer length = %d, want 2", len(cloned))
	}
	first, ok := cloned[0].([]byte)
	if !ok {
		t.Fatalf("first cloned value type = %T, want []byte", cloned[0])
	}
	second, ok := cloned[1].([]byte)
	if !ok {
		t.Fatalf("second cloned value type = %T, want []byte", cloned[1])
	}
	if len(first) != 2 || cap(first) != 4 || len(second) != 2 || cap(second) != 4 {
		t.Fatalf("cloned byte len/cap = %d/%d and %d/%d, want 2/4 for both", len(first), cap(first), len(second), cap(second))
	}
	firstFull := first[:cap(first)]
	secondFull := second[:cap(second)]
	if &firstFull[0] != &secondFull[0] {
		t.Fatal("repeated references to one byte slice did not preserve clone identity")
	}
	backing[0], backing[2] = 99, 100
	if firstFull[0] != 3 || firstFull[2] != 8 {
		t.Fatalf("cloned byte slice aliases original backing array: %v", firstFull)
	}
	first[0] = 21
	if second[0] != 21 {
		t.Fatalf("shared byte-slice clone views no longer alias: %v / %v", first, second)
	}
}


func TestCloneTokenValuePreservesPrefixViewsOfSharedBacking(t *testing.T) {
	t.Run("interface slice", func(t *testing.T) {
		backing := []any{"head", "middle", "tail"}
		shortView := backing[:1]
		longView := backing[:2]
		cloned := cloneTokenValue([]any{shortView, longView}).([]any)
		shortClone := cloned[0].([]any)
		longClone := cloned[1].([]any)
		if len(shortClone) != 1 || len(longClone) != 2 || cap(shortClone) != 3 || cap(longClone) != 3 {
			t.Fatalf("cloned views len/cap = %d/%d and %d/%d, want 1/3 and 2/3", len(shortClone), cap(shortClone), len(longClone), cap(longClone))
		}
		shortFull := shortClone[:cap(shortClone)]
		longFull := longClone[:cap(longClone)]
		if &shortFull[0] != &longFull[0] {
			t.Fatal("prefix views of the same []any backing array were cloned independently")
		}
		backing[0] = "original changed"
		if shortFull[0] != "head" {
			t.Fatalf("cloned []any backing array aliases source: %#v", shortFull)
		}
		longClone[1] = "shared clone changed"
		if shortFull[1] != "shared clone changed" {
			t.Fatalf("prefix clone views do not share backing storage: %#v", shortFull)
		}
	})

	t.Run("byte slice", func(t *testing.T) {
		backing := []byte{2, 4, 6, 8}
		shortView := backing[:1]
		longView := backing[:3]
		cloned := cloneTokenValue([]any{shortView, longView}).([]any)
		shortClone := cloned[0].([]byte)
		longClone := cloned[1].([]byte)
		if len(shortClone) != 1 || len(longClone) != 3 || cap(shortClone) != 4 || cap(longClone) != 4 {
			t.Fatalf("cloned views len/cap = %d/%d and %d/%d, want 1/4 and 3/4", len(shortClone), cap(shortClone), len(longClone), cap(longClone))
		}
		shortFull := shortClone[:cap(shortClone)]
		longFull := longClone[:cap(longClone)]
		if &shortFull[0] != &longFull[0] {
			t.Fatal("prefix views of the same []byte backing array were cloned independently")
		}
		backing[0] = 99
		if shortFull[0] != 2 {
			t.Fatalf("cloned []byte backing array aliases source: %v", shortFull)
		}
		longClone[1] = 12
		if shortFull[1] != 12 {
			t.Fatalf("prefix byte-slice clone views do not share backing storage: %v", shortFull)
		}
	})
}


func TestCloneTokenValuePreservesContainedOverlappingSliceViews(t *testing.T) {
	t.Run("interface slice", func(t *testing.T) {
		backing := []any{"zero", "one", "two", "three", "four"}
		wide := backing[:2]
		shifted := backing[1:3]
		cloned := cloneTokenValue([]any{wide, shifted}).([]any)
		wideClone := cloned[0].([]any)
		shiftedClone := cloned[1].([]any)
		if len(wideClone) != 2 || cap(wideClone) != 5 || len(shiftedClone) != 2 || cap(shiftedClone) != 4 {
			t.Fatalf("cloned views len/cap = %d/%d and %d/%d, want 2/5 and 2/4", len(wideClone), cap(wideClone), len(shiftedClone), cap(shiftedClone))
		}
		if &wideClone[1] != &shiftedClone[0] {
			t.Fatal("contained offset []any views do not share cloned backing storage")
		}
		shiftedClone[0] = "updated through shifted view"
		if wideClone[1] != "updated through shifted view" {
			t.Fatalf("overlapping []any clone write not visible: %#v", wideClone)
		}
		backing[1] = "source changed"
		if wideClone[1] != "updated through shifted view" {
			t.Fatalf("cloned []any views alias source backing storage: %#v", wideClone)
		}
	})

	t.Run("byte slice", func(t *testing.T) {
		backing := []byte{10, 20, 30, 40, 50}
		wide := backing[:2]
		shifted := backing[1:3]
		cloned := cloneTokenValue([]any{wide, shifted}).([]any)
		wideClone := cloned[0].([]byte)
		shiftedClone := cloned[1].([]byte)
		if len(wideClone) != 2 || cap(wideClone) != 5 || len(shiftedClone) != 2 || cap(shiftedClone) != 4 {
			t.Fatalf("cloned views len/cap = %d/%d and %d/%d, want 2/5 and 2/4", len(wideClone), cap(wideClone), len(shiftedClone), cap(shiftedClone))
		}
		if &wideClone[1] != &shiftedClone[0] {
			t.Fatal("contained offset []byte views do not share cloned backing storage")
		}
		shiftedClone[0] = 99
		if wideClone[1] != 99 {
			t.Fatalf("overlapping []byte clone write not visible: %v", wideClone)
		}
		backing[1] = 88
		if wideClone[1] != 99 {
			t.Fatalf("cloned []byte views alias source backing storage: %v", wideClone)
		}
	})
}


func TestCloneTokenValuePreservesByteSliceIdentityAcrossBinarySequence(t *testing.T) {
	backing := []byte{17, 19, 23, 29}
	shared := backing[:2]
	sequence := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Objects: []lexer.BinaryObject{{Type: 1, Value: shared}},
	}
	payload := []any{shared, sequence}
	cloned := cloneTokenValue(payload).([]any)
	clonedTop, ok := cloned[0].([]byte)
	if !ok {
		t.Fatalf("top-level cloned value type = %T, want []byte", cloned[0])
	}
	clonedSequence, ok := cloned[1].(*lexer.BinaryObjectSequence)
	if !ok {
		t.Fatalf("cloned sequence type = %T, want *lexer.BinaryObjectSequence", cloned[1])
	}
	clonedNested, ok := clonedSequence.Objects[0].Value.([]byte)
	if !ok {
		t.Fatalf("nested cloned value type = %T, want []byte", clonedSequence.Objects[0].Value)
	}
	if len(clonedTop) != len(clonedNested) || cap(clonedTop) != cap(clonedNested) {
		t.Fatalf("top/nested len-cap = %d/%d and %d/%d, want identical views", len(clonedTop), cap(clonedTop), len(clonedNested), cap(clonedNested))
	}
	if &clonedTop[:cap(clonedTop)][0] != &clonedNested[:cap(clonedNested)][0] {
		t.Fatal("byte slice identity was not preserved across top-level and binary sequence payloads")
	}
	backing[0] = 99
	if clonedTop[0] != 17 || clonedNested[0] != 17 {
		t.Fatalf("cloned payload aliases original bytes: top=%v nested=%v", clonedTop, clonedNested)
	}
	clonedNested[1] = 88
	if clonedTop[1] != 88 {
		t.Fatalf("cross-container cloned aliases diverged: top=%v nested=%v", clonedTop, clonedNested)
	}
}


func TestNewPreservesSharedByteSliceAcrossTokenValues(t *testing.T) {
	backing := []byte{31, 37, 41, 43}
	first := backing[:2]
	second := backing[:2]
	tokens := []lexer.Token{
		{Kind: lexer.String, Value: first},
		{Kind: lexer.String, Value: second},
	}
	parser := New(tokens)
	clonedFirst := parser.tokens[0].Value.([]byte)
	clonedSecond := parser.tokens[1].Value.([]byte)
	if len(clonedFirst) != 2 || cap(clonedFirst) != 4 || len(clonedSecond) != 2 || cap(clonedSecond) != 4 {
		t.Fatalf("cloned token len-cap = %d/%d and %d/%d, want 2/4 for both", len(clonedFirst), cap(clonedFirst), len(clonedSecond), cap(clonedSecond))
	}
	if &clonedFirst[:cap(clonedFirst)][0] != &clonedSecond[:cap(clonedSecond)][0] {
		t.Fatal("token payloads sharing one source byte slice lost their shared clone backing")
	}
	backing[0] = 99
	if clonedFirst[0] != 31 || clonedSecond[0] != 31 {
		t.Fatalf("cloned token payload aliases source: %v / %v", clonedFirst, clonedSecond)
	}
	clonedFirst[1] = 88
	if clonedSecond[1] != 88 {
		t.Fatalf("cloned token payload aliases diverged: %v / %v", clonedFirst, clonedSecond)
	}
}

// TestCloneTokenValuePreservesOverlapsWhenInteriorViewAppearsFirst guards
// against traversal-order-dependent cloning. An interior slice can be visited
// before a wider view whose start precedes it; both must still share storage.
func TestCloneTokenValuePreservesOverlapsWhenInteriorViewAppearsFirst(t *testing.T) {
	t.Run("interface slice", func(t *testing.T) {
		backing := []any{"zero", "one", "two", "three", "four"}
		interior := backing[1:3]
		wider := backing[:2]
		cloned := cloneTokenValue([]any{interior, wider}).([]any)
		interiorClone := cloned[0].([]any)
		widerClone := cloned[1].([]any)
		if &interiorClone[0] != &widerClone[1] {
			t.Fatal("overlapping []any views lost shared backing when interior view was visited first")
		}
		interiorClone[0] = "updated"
		if widerClone[1] != "updated" {
			t.Fatalf("overlapping []any clone write not visible through wider view: %#v", widerClone)
		}
		backing[1] = "source changed"
		if widerClone[1] != "updated" {
			t.Fatalf("cloned []any views alias source: %#v", widerClone)
		}
	})

	t.Run("byte slice", func(t *testing.T) {
		backing := []byte{10, 20, 30, 40, 50}
		interior := backing[1:3]
		wider := backing[:2]
		cloned := cloneTokenValue([]any{interior, wider}).([]any)
		interiorClone := cloned[0].([]byte)
		widerClone := cloned[1].([]byte)
		if &interiorClone[0] != &widerClone[1] {
			t.Fatal("overlapping []byte views lost shared backing when interior view was visited first")
		}
		interiorClone[0] = 99
		if widerClone[1] != 99 {
			t.Fatalf("overlapping []byte clone write not visible through wider view: %v", widerClone)
		}
		backing[1] = 88
		if widerClone[1] != 99 {
			t.Fatalf("cloned []byte views alias source: %v", widerClone)
		}
	})
}

func TestNewPreservesReverseOrderOverlappingAnySlicesAcrossTokens(t *testing.T) {
	backing := []any{"zero", "one", "two", "three"}
	interior := backing[1:3]
	wider := backing[:2]
	tokens := []lexer.Token{
		{Kind: lexer.ArrayStart, Value: interior},
		{Kind: lexer.ArrayStart, Value: wider},
	}
	p := New(tokens)
	interiorClone := p.tokens[0].Value.([]any)
	widerClone := p.tokens[1].Value.([]any)
	if &interiorClone[0] != &widerClone[1] {
		t.Fatal("New split reverse-order overlapping []any payloads across token values")
	}
	interiorClone[0] = "updated through first token"
	if widerClone[1] != "updated through first token" {
		t.Fatalf("shared token payload write not visible: %#v", widerClone)
	}
	backing[1] = "source mutation"
	if widerClone[1] != "updated through first token" {
		t.Fatalf("parser token snapshot aliases caller backing: %#v", widerClone)
	}
}

func TestCloneTokenValuePreservesSelfReferentialPayloadGraphs(t *testing.T) {
	t.Run("self-referential interface slice", func(t *testing.T) {
		backing := make([]any, 1)
		backing[0] = backing
		cloned := cloneTokenValue(backing).([]any)
		recursive, ok := cloned[0].([]any)
		if !ok || len(recursive) != 1 {
			t.Fatalf("recursive clone = %#v (%T), want one-element []any", cloned[0], cloned[0])
		}
		if &recursive[0] != &cloned[0] {
			t.Fatal("self-referential []any payload did not retain its cloned cycle")
		}
		backing[0] = "mutated source"
		if _, ok := cloned[0].([]any); !ok {
			t.Fatalf("cloned cycle was changed through source mutation: %#v", cloned[0])
		}
	})

	t.Run("self-referential binary sequence", func(t *testing.T) {
		sequence := &lexer.BinaryObjectSequence{TopLevelCount: 1}
		sequence.Objects = []lexer.BinaryObject{{Type: 1, Value: sequence}}
		cloned := cloneTokenValue(sequence).(*lexer.BinaryObjectSequence)
		recursive, ok := cloned.Objects[0].Value.(*lexer.BinaryObjectSequence)
		if !ok || recursive != cloned {
			t.Fatalf("recursive sequence clone = %#v, want cloned sequence identity %p", cloned.Objects[0].Value, cloned)
		}
		sequence.Objects[0].Value = "mutated source"
		if cloned.Objects[0].Value != cloned {
			t.Fatal("cloned sequence cycle was changed through source mutation")
		}
	})
}

func TestCloneTokenValuePreservesMutuallyRecursiveInterfaceSlices(t *testing.T) {
	first := make([]any, 1)
	second := make([]any, 1)
	first[0] = second
	second[0] = first

	clonedFirst := cloneTokenValue(first).([]any)
	clonedSecond, ok := clonedFirst[0].([]any)
	if !ok || len(clonedSecond) != 1 {
		t.Fatalf("second cloned node = %#v (%T), want one-element []any", clonedFirst[0], clonedFirst[0])
	}
	backToFirst, ok := clonedSecond[0].([]any)
	if !ok || len(backToFirst) != 1 {
		t.Fatalf("cycle-closing node = %#v (%T), want cloned first slice", clonedSecond[0], clonedSecond[0])
	}
	if &backToFirst[0] != &clonedFirst[0] {
		t.Fatal("mutually recursive slices did not close onto the cloned first slice")
	}

	first[0] = "source first changed"
	second[0] = "source second changed"
	if _, ok := clonedFirst[0].([]any); !ok {
		t.Fatalf("first cloned edge changed through source mutation: %#v", clonedFirst[0])
	}
	if _, ok := clonedSecond[0].([]any); !ok {
		t.Fatalf("second cloned edge changed through source mutation: %#v", clonedSecond[0])
	}
}

// TestNewPreservesOverlappingBinaryObjectTableBackingAcrossSequences verifies
// distinct BOS sequence pointers retain overlapping Objects storage in the
// parser snapshot, including the capacity tail shared by both views.
func TestNewPreservesOverlappingBinaryObjectTableBackingAcrossSequences(t *testing.T) {
	backing := make([]lexer.BinaryObject, 3)
	firstView := backing[:2]
	secondView := backing[1:3]
	first := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: firstView}
	second := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: secondView}
	backing[0] = lexer.BinaryObject{Type: 1, Value: int64(10)}
	backing[1] = lexer.BinaryObject{Type: 1, Value: int64(20)}
	backing[2] = lexer.BinaryObject{Type: 1, Value: int64(30)}

	parser := New([]lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: first},
		{Kind: lexer.BinaryObjectSequence, Value: second},
	})
	clonedFirst := parser.tokens[0].Value.(*lexer.BinaryObjectSequence)
	clonedSecond := parser.tokens[1].Value.(*lexer.BinaryObjectSequence)
	if clonedFirst == first || clonedSecond == second {
		t.Fatal("New retained caller-owned sequence pointers")
	}
	if len(clonedFirst.Objects) != 2 || cap(clonedFirst.Objects) != 3 ||
		len(clonedSecond.Objects) != 2 || cap(clonedSecond.Objects) != 2 {
		t.Fatalf("cloned object table len/cap = %d/%d and %d/%d, want 2/3 and 2/2",
			len(clonedFirst.Objects), cap(clonedFirst.Objects), len(clonedSecond.Objects), cap(clonedSecond.Objects))
	}
	firstFull := clonedFirst.Objects[:cap(clonedFirst.Objects)]
	if &firstFull[1] != &clonedSecond.Objects[0] {
		t.Fatal("overlapping BOS object-table views lost shared backing identity")
	}
	backing[1].Value = int64(99)
	if clonedFirst.Objects[1].Value != int64(20) || clonedSecond.Objects[0].Value != int64(20) {
		t.Fatal("parser snapshot aliases caller-owned object-table backing")
	}
	clonedSecond.Objects[0].Value = int64(77)
	if clonedFirst.Objects[1].Value != int64(77) {
		t.Fatal("mutating one cloned object-table view was not visible through the overlapping view")
	}
	firstFull[2].Value = int64(88)
	if clonedSecond.Objects[:cap(clonedSecond.Objects)][1].Value != int64(88) {
		t.Fatal("capacity-tail object-table alias was not preserved")
	}
}

// TestNewPreservesCrossTokenOverlappingBOSCycle verifies that object-table
// views rooted in different tokens retain shared storage while cyclic edges
// resolve to the same cloned sequence pointers.
func TestNewPreservesCrossTokenOverlappingBOSCycle(t *testing.T) {
	backing := make([]lexer.BinaryObject, 3)
	first := &lexer.BinaryObjectSequence{
		TokenType: 128, Tag: 11, TopLevelCount: 2,
		Objects: backing[:2],
	}
	second := &lexer.BinaryObjectSequence{
		TokenType: 129, Tag: 22, TopLevelCount: 2,
		Objects: backing[1:],
	}
	backing[0] = lexer.BinaryObject{Type: 1, Value: second}
	backing[1] = lexer.BinaryObject{Type: 1, Value: first}
	backing[2] = lexer.BinaryObject{Type: 1, Value: second}

	parser := New([]lexer.Token{
		{Value: first},
		{Value: second},
	})
	clonedFirst, ok := parser.tokens[0].Value.(*lexer.BinaryObjectSequence)
	if !ok || clonedFirst == nil {
		t.Fatalf("first token value = %#v, want cloned BOS sequence", parser.tokens[0].Value)
	}
	clonedSecond, ok := parser.tokens[1].Value.(*lexer.BinaryObjectSequence)
	if !ok || clonedSecond == nil {
		t.Fatalf("second token value = %#v, want cloned BOS sequence", parser.tokens[1].Value)
	}
	if clonedFirst == first || clonedSecond == second {
		t.Fatal("cross-token BOS snapshot retained a caller-owned sequence pointer")
	}
	if &clonedFirst.Objects[1] != &clonedSecond.Objects[0] {
		t.Fatal("cross-token overlapping object-table views lost shared backing identity")
	}
	firstEdge, ok := clonedFirst.Objects[0].Value.(*lexer.BinaryObjectSequence)
	if !ok || firstEdge != clonedSecond {
		t.Fatalf("first sequence edge = %#v, want second token's clone", clonedFirst.Objects[0].Value)
	}
	secondEdge, ok := clonedSecond.Objects[0].Value.(*lexer.BinaryObjectSequence)
	if !ok || secondEdge != clonedFirst {
		t.Fatalf("second sequence edge = %#v, want first token's clone", clonedSecond.Objects[0].Value)
	}
	repeatedEdge, ok := clonedSecond.Objects[1].Value.(*lexer.BinaryObjectSequence)
	if !ok || repeatedEdge != clonedSecond {
		t.Fatalf("repeated sequence edge = %#v, want the existing second clone", clonedSecond.Objects[1].Value)
	}

	first.Tag = 101
	second.Tag = 202
	backing[0].Value = nil
	if clonedFirst.Tag != 11 || clonedSecond.Tag != 22 {
		t.Fatal("source sequence header mutation leaked into the snapshot")
	}
	if clonedFirst.Objects[0].Value != clonedSecond || clonedSecond.Objects[0].Value != clonedFirst {
		t.Fatal("source object-table mutation changed the cloned cycle")
	}
	clonedSecond.Tag = 303
	if firstEdge.Tag != 303 || repeatedEdge.Tag != 303 {
		t.Fatal("repeated references do not observe mutation of the shared cloned sequence")
	}
}

// TestNewPreservesCrossTokenBOSCapacityTailIdentity verifies that distinct
// token roots preserve overlapping object-table views with different capacity
// windows, including a cycle reachable only through one view's capacity tail.
func TestNewPreservesCrossTokenBOSCapacityTailIdentity(t *testing.T) {
	backing := make([]lexer.BinaryObject, 5)
	first := &lexer.BinaryObjectSequence{
		TokenType: 128, Tag: 31, TopLevelCount: 1,
		Objects: backing[0:1:4],
	}
	second := &lexer.BinaryObjectSequence{
		TokenType: 129, Tag: 32, TopLevelCount: 2,
		Objects: backing[2:4:5],
	}
	target := &lexer.BinaryObjectSequence{
		TokenType: 130, Tag: 33, TopLevelCount: 1,
		Objects: make([]lexer.BinaryObject, 1),
	}
	nested := []any{target}
	deepNested := []any{nested, target}
	backing[0] = lexer.BinaryObject{Type: 1, Value: int64(10)}
	backing[1] = lexer.BinaryObject{Type: 1, Value: int64(11)}
	backing[2] = lexer.BinaryObject{Type: 1, Value: nested}
	backing[3] = lexer.BinaryObject{Type: 1, Value: target}
	backing[4] = lexer.BinaryObject{Type: 1, Value: int64(14)}
	target.Objects[0] = lexer.BinaryObject{Type: 1, Value: first}

	parser := New([]lexer.Token{
		{Value: first},
		{Value: second},
		{Value: deepNested},
	})
	firstClone := parser.tokens[0].Value.(*lexer.BinaryObjectSequence)
	secondClone := parser.tokens[1].Value.(*lexer.BinaryObjectSequence)
	clonedNested := parser.tokens[2].Value.([]any)
	clonedInner := clonedNested[0].([]any)
	targetFromTail, ok := firstClone.Objects[:cap(firstClone.Objects)][3].Value.(*lexer.BinaryObjectSequence)
	if !ok || targetFromTail == target {
		t.Fatalf("capacity-tail target = %#v, want detached sequence clone", firstClone.Objects[:cap(firstClone.Objects)][3].Value)
	}
	targetFromNested, ok := clonedInner[0].(*lexer.BinaryObjectSequence)
	if !ok || targetFromNested != targetFromTail {
		t.Fatalf("nested target = %#v, want capacity-tail sequence clone %#v", clonedInner[0], targetFromTail)
	}
	targetFromSecondNested, ok := clonedNested[1].(*lexer.BinaryObjectSequence)
	if !ok || targetFromSecondNested != targetFromTail {
		t.Fatalf("second nested target = %#v, want same sequence clone %#v", clonedNested[1], targetFromTail)
	}
	if firstClone == first || secondClone == second {
		t.Fatal("Parser retained caller-owned BOS sequence pointers")
	}
	if len(firstClone.Objects) != 1 || cap(firstClone.Objects) != 4 ||
		len(secondClone.Objects) != 2 || cap(secondClone.Objects) != 3 {
		t.Fatalf("cloned object table len/cap = %d/%d and %d/%d, want 1/4 and 2/3",
			len(firstClone.Objects), cap(firstClone.Objects), len(secondClone.Objects), cap(secondClone.Objects))
	}
	firstFull := firstClone.Objects[:cap(firstClone.Objects)]
	secondFull := secondClone.Objects[:cap(secondClone.Objects)]
	if &firstFull[2] != &secondFull[0] {
		t.Fatal("overlapping object-table views with different capacities lost shared storage")
	}
	targetBackEdge, ok := targetFromTail.Objects[0].Value.(*lexer.BinaryObjectSequence)
	if !ok || targetBackEdge != firstClone {
		t.Fatalf("target back edge = %#v, want first sequence clone", targetFromTail.Objects[0].Value)
	}

	backing[3].Value = nil
	target.Tag = 99
	if firstFull[3].Value != targetFromTail || targetFromTail.Tag != 33 {
		t.Fatal("source capacity-tail or nested sequence mutation leaked into snapshot")
	}
	secondFull[0].Value = int64(77)
	if firstFull[2].Value != int64(77) {
		t.Fatal("shared object-table storage mutation was not visible through first view")
	}
}

// TestNewPreservesTransitiveOverlappingBinaryObjectTables verifies three
// distinct sequence views whose object-table ranges overlap transitively.
func TestNewPreservesTransitiveOverlappingBinaryObjectTables(t *testing.T) {
	backing := make([]lexer.BinaryObject, 8)
	for i := range backing {
		backing[i] = lexer.BinaryObject{Type: 1, Value: int64(i)}
	}
	first := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: backing[:2:4]}
	second := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: backing[2:4:6]}
	third := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: backing[5:6:8]}

	parser := New([]lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: first},
		{Kind: lexer.BinaryObjectSequence, Value: second},
		{Kind: lexer.BinaryObjectSequence, Value: third},
	})
	firstClone := parser.tokens[0].Value.(*lexer.BinaryObjectSequence)
	secondClone := parser.tokens[1].Value.(*lexer.BinaryObjectSequence)
	thirdClone := parser.tokens[2].Value.(*lexer.BinaryObjectSequence)
	if cap(firstClone.Objects) != 4 || cap(secondClone.Objects) != 4 || cap(thirdClone.Objects) != 3 {
		t.Fatalf("cloned capacities = %d/%d/%d, want 4/4/3",
			cap(firstClone.Objects), cap(secondClone.Objects), cap(thirdClone.Objects))
	}
	firstFull := firstClone.Objects[:cap(firstClone.Objects)]
	secondFull := secondClone.Objects[:cap(secondClone.Objects)]
	if &firstFull[2] != &secondFull[0] || &secondFull[3] != &thirdClone.Objects[:cap(thirdClone.Objects)][0] {
		t.Fatal("transitively overlapping BOS object-table views lost their shared offsets")
	}
	secondFull[3].Value = int64(55)
	if thirdClone.Objects[:cap(thirdClone.Objects)][0].Value != int64(55) {
		t.Fatal("write through middle object-table view is not visible through third view")
	}
	backing[5].Value = int64(99)
	if thirdClone.Objects[0].Value != int64(55) {
		t.Fatal("transitive object-table clone still aliases source backing")
	}
}

// TestNewKeepsAdjacentAndDisjointBinaryObjectTablesSeparate ensures that
// object-table regions are merged only when their capacity ranges overlap.
func TestNewKeepsAdjacentAndDisjointBinaryObjectTablesSeparate(t *testing.T) {
	tests := []struct {
		name string
		firstStart, firstEnd int
		secondStart, secondEnd int
	}{
		{name: "adjacent", firstStart: 0, firstEnd: 2, secondStart: 2, secondEnd: 4},
		{name: "disjoint", firstStart: 0, firstEnd: 1, secondStart: 3, secondEnd: 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			backing := make([]lexer.BinaryObject, 4)
			for i := range backing {
				backing[i] = lexer.BinaryObject{Type: 1, Value: int64(i + 1)}
			}
			first := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: backing[tt.firstStart:tt.firstEnd:tt.firstEnd]}
			second := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: backing[tt.secondStart:tt.secondEnd:tt.secondEnd]}
			parser := New([]lexer.Token{
				{Kind: lexer.BinaryObjectSequence, Value: first},
				{Kind: lexer.BinaryObjectSequence, Value: second},
			})
			firstClone := parser.tokens[0].Value.(*lexer.BinaryObjectSequence)
			secondClone := parser.tokens[1].Value.(*lexer.BinaryObjectSequence)
			if &firstClone.Objects[:cap(firstClone.Objects)][0] == &secondClone.Objects[:cap(secondClone.Objects)][0] {
				t.Fatal("non-overlapping BOS object-table regions unexpectedly share cloned storage")
			}
			firstClone.Objects[0].Value = int64(88)
			if secondClone.Objects[0].Value != int64(tt.secondStart+1) {
				t.Fatalf("mutating first clone changed second region: got %#v", secondClone.Objects[0].Value)
			}
			backing[tt.secondStart].Value = int64(99)
			if secondClone.Objects[0].Value != int64(tt.secondStart+1) {
				t.Fatal("second cloned object table still aliases source storage")
			}
		})
	}
}

// TestNewPreservesNestedPayloadIdentityAcrossBinaryObjects verifies that
// repeated references to a mutable nested payload remain shared in the clone.
func TestNewPreservesNestedPayloadIdentityAcrossBinaryObjects(t *testing.T) {
	payload := []any{[]byte("shared")}
	sequence := &lexer.BinaryObjectSequence{
		TopLevelCount: 2,
		Objects: []lexer.BinaryObject{
			{Type: 4, Value: payload},
			{Type: 4, Value: payload},
		},
	}
	parser := New([]lexer.Token{{Value: sequence}})
	clone := parser.tokens[0].Value.(*lexer.BinaryObjectSequence)
	first, ok := clone.Objects[0].Value.([]any)
	if !ok {
		t.Fatalf("first object payload type = %T, want []any", clone.Objects[0].Value)
	}
	second, ok := clone.Objects[1].Value.([]any)
	if !ok {
		t.Fatalf("second object payload type = %T, want []any", clone.Objects[1].Value)
	}
	if reflect.ValueOf(first).Pointer() != reflect.ValueOf(second).Pointer() {
		t.Fatal("shared nested payload was cloned more than once")
	}
	firstBytes := first[0].([]byte)
	secondBytes := second[0].([]byte)
	firstBytes[0] = 'S'
	if secondBytes[0] != 'S' {
		t.Fatal("nested byte payload mutation is not visible through the second object")
	}
	payloadBytes := payload[0].([]byte)
	payloadBytes[0] = 'X'
	if secondBytes[0] != 'S' {
		t.Fatal("cloned nested payload still aliases caller storage")
	}
}

// TestNewPreservesSharedPayloadIdentityAcrossTokens verifies that one
// mutable payload referenced by multiple tokens is detached only once.
func TestNewPreservesSharedPayloadIdentityAcrossTokens(t *testing.T) {
	payload := []any{[]byte("shared across tokens")}
	parser := New([]lexer.Token{
		{Value: payload},
		{Kind: lexer.Array, Value: payload},
	})
	first, ok := parser.tokens[0].Value.([]any)
	if !ok {
		t.Fatalf("first token payload type = %T, want []any", parser.tokens[0].Value)
	}
	second, ok := parser.tokens[1].Value.([]any)
	if !ok {
		t.Fatalf("second token payload type = %T, want []any", parser.tokens[1].Value)
	}
	if reflect.ValueOf(first).Pointer() != reflect.ValueOf(second).Pointer() {
		t.Fatal("tokens sharing one source payload received different cloned slices")
	}
	firstBytes := first[0].([]byte)
	secondBytes := second[0].([]byte)
	firstBytes[0] = 'S'
	if secondBytes[0] != 'S' {
		t.Fatal("nested payload mutation is not visible through the second token")
	}
	payloadBytes := payload[0].([]byte)
	payloadBytes[0] = 'X'
	if secondBytes[0] != 'S' {
		t.Fatal("token payload clone still aliases caller-owned storage")
	}
}

// TestNewTokenRootOrderDoesNotChangeCloneGraph verifies that the same
// cyclic payload graph has identical alias topology when Token roots are
// supplied in forward or reverse order.
func TestNewTokenRootOrderDoesNotChangeCloneGraph(t *testing.T) {
	first := &lexer.BinaryObjectSequence{TokenType: 128, Tag: 51, Objects: make([]lexer.BinaryObject, 1)}
	second := &lexer.BinaryObjectSequence{TokenType: 129, Tag: 52, Objects: make([]lexer.BinaryObject, 1)}
	third := &lexer.BinaryObjectSequence{TokenType: 130, Tag: 53, Objects: make([]lexer.BinaryObject, 1)}
	shared := []any{first, second}
	nested := []any{shared, third}
	thirdPayload := []any{first, nested}
	first.Objects[0] = lexer.BinaryObject{Type: 1, Value: nested}
	second.Objects[0] = lexer.BinaryObject{Type: 1, Value: shared}
	third.Objects[0] = lexer.BinaryObject{Type: 1, Value: thirdPayload}

	forward := []lexer.Token{{Value: shared}, {Value: first}, {Value: second}, {Value: third}, {Value: nested}}
	reverse := []lexer.Token{{Value: nested}, {Value: third}, {Value: second}, {Value: first}, {Value: shared}}
	forwardParser := New(forward)
	reverseParser := New(reverse)

	assertGraph := func(t *testing.T, tokens []lexer.Token, sharedIndex, firstIndex, secondIndex, thirdIndex, nestedIndex int) {
		t.Helper()
		clonedShared := tokens[sharedIndex].Value.([]any)
		cloneFirst := tokens[firstIndex].Value.(*lexer.BinaryObjectSequence)
		cloneSecond := tokens[secondIndex].Value.(*lexer.BinaryObjectSequence)
		cloneThird := tokens[thirdIndex].Value.(*lexer.BinaryObjectSequence)
		clonedNested := tokens[nestedIndex].Value.([]any)
		if clonedShared[0] != cloneFirst || clonedShared[1] != cloneSecond {
			t.Fatal("shared payload does not point to the token-root sequence clones")
		}
		if reflect.ValueOf(clonedNested[0]).Pointer() != reflect.ValueOf(clonedShared).Pointer() || clonedNested[1] != cloneThird {
			t.Fatal("nested payload lost its shared slice or third sequence alias")
		}
		firstNested, ok := cloneFirst.Objects[0].Value.([]any)
		if !ok || reflect.ValueOf(firstNested).Pointer() != reflect.ValueOf(clonedNested).Pointer() {
			t.Fatal("first BOS region does not point to the shared nested payload")
		}
		secondShared, ok := cloneSecond.Objects[0].Value.([]any)
		if !ok || reflect.ValueOf(secondShared).Pointer() != reflect.ValueOf(clonedShared).Pointer() {
			t.Fatal("second BOS region does not point to the shared payload")
		}
		thirdPayload, ok := cloneThird.Objects[0].Value.([]any)
		if !ok || thirdPayload[0] != cloneFirst || reflect.ValueOf(thirdPayload[1]).Pointer() != reflect.ValueOf(clonedNested).Pointer() {
			t.Fatal("third BOS region does not preserve cross-region cycle edges")
		}
		if cloneFirst == first || cloneSecond == second || cloneThird == third {
			t.Fatal("snapshot retained a caller-owned sequence pointer")
		}
		if reflect.ValueOf(clonedShared).Pointer() == reflect.ValueOf(shared).Pointer() ||
			reflect.ValueOf(clonedNested).Pointer() == reflect.ValueOf(nested).Pointer() {
			t.Fatal("snapshot retained caller-owned slice storage")
		}
	}

	t.Run("forward", func(t *testing.T) {
		assertGraph(t, forwardParser.tokens, 0, 1, 2, 3, 4)
	})
	t.Run("reverse", func(t *testing.T) {
		assertGraph(t, reverseParser.tokens, 4, 3, 2, 1, 0)
	})

	forwardParser.tokens[0].Value.([]any)[0] = nil
	reverseParser.tokens[4].Value.([]any)[0] = nil
	if forwardParser.tokens[1].Value.(*lexer.BinaryObjectSequence).Tag != 51 ||
		reverseParser.tokens[3].Value.(*lexer.BinaryObjectSequence).Tag != 51 {
		t.Fatal("mutating one snapshot's shared payload affected its sequence clone")
	}
	if shared[0] != first || shared[1] != second {
		t.Fatal("snapshot mutation leaked into caller-owned payload")
	}
}

// TestNewPreservesMultiRegionBOSCrossGraphIdentity verifies that distinct
// BOS object-table regions connected through shared nested payloads form one
// coherent detached clone graph across multiple token roots.
func TestNewPreservesMultiRegionBOSCrossGraphIdentity(t *testing.T) {
	first := &lexer.BinaryObjectSequence{
		TokenType: 128, Tag: 41, TopLevelCount: 1,
		Objects: make([]lexer.BinaryObject, 1),
	}
	second := &lexer.BinaryObjectSequence{
		TokenType: 129, Tag: 42, TopLevelCount: 1,
		Objects: make([]lexer.BinaryObject, 1),
	}
	third := &lexer.BinaryObjectSequence{
		TokenType: 130, Tag: 43, TopLevelCount: 1,
		Objects: make([]lexer.BinaryObject, 1),
	}

	shared := []any{first, second, third}
	inner := []any{second, shared}
	nested := []any{shared, inner}
	first.Objects[0] = lexer.BinaryObject{Type: 1, Value: nested}
	second.Objects[0] = lexer.BinaryObject{Type: 1, Value: shared}
	third.Objects[0] = lexer.BinaryObject{Type: 1, Value: inner}

	parser := New([]lexer.Token{
		{Value: shared},
		{Value: nested},
		{Value: first},
		{Value: second},
		{Value: third},
	})
	clonedShared := parser.tokens[0].Value.([]any)
	clonedNested := parser.tokens[1].Value.([]any)
	clonedInner := clonedNested[1].([]any)
	cloneFirst := parser.tokens[2].Value.(*lexer.BinaryObjectSequence)
	cloneSecond := parser.tokens[3].Value.(*lexer.BinaryObjectSequence)
	cloneThird := parser.tokens[4].Value.(*lexer.BinaryObjectSequence)

	if cloneFirst == first || cloneSecond == second || cloneThird == third {
		t.Fatal("Parser retained a caller-owned sequence pointer")
	}
	if cloneFirst == cloneSecond || cloneSecond == cloneThird || cloneFirst == cloneThird {
		t.Fatal("distinct source sequences were merged into one clone")
	}
	if reflect.ValueOf(clonedShared).Pointer() != reflect.ValueOf(clonedNested[0]).Pointer() {
		t.Fatal("shared payload reached through separate token roots lost slice identity")
	}
	if reflect.ValueOf(clonedInner).Pointer() != reflect.ValueOf(cloneThird.Objects[0].Value.([]any)).Pointer() {
		t.Fatal("third object-table region lost its nested payload alias")
	}
	if clonedShared[0] != cloneFirst || clonedShared[1] != cloneSecond || clonedShared[2] != cloneThird {
		t.Fatal("shared payload edges do not point to the corresponding sequence clones")
	}
	firstNested, ok := cloneFirst.Objects[0].Value.([]any)
	if !ok || reflect.ValueOf(firstNested).Pointer() != reflect.ValueOf(clonedNested).Pointer() {
		t.Fatalf("first region nested edge = %#v, want shared nested clone", cloneFirst.Objects[0].Value)
	}
	secondShared, ok := cloneSecond.Objects[0].Value.([]any)
	if !ok || reflect.ValueOf(secondShared).Pointer() != reflect.ValueOf(clonedShared).Pointer() {
		t.Fatalf("second region shared edge = %#v, want shared payload clone", cloneSecond.Objects[0].Value)
	}
	thirdInner, ok := cloneThird.Objects[0].Value.([]any)
	if !ok || reflect.ValueOf(thirdInner).Pointer() != reflect.ValueOf(clonedInner).Pointer() {
		t.Fatalf("third region edge = %#v, want shared inner payload clone", cloneThird.Objects[0].Value)
	}
	if clonedInner[0] != cloneSecond || clonedInner[1] == nil {
		t.Fatal("inner payload did not preserve its sequence edge and nested back-reference")
	}
	innerBackReference, ok := clonedInner[1].([]any)
	if !ok || reflect.ValueOf(innerBackReference).Pointer() != reflect.ValueOf(clonedShared).Pointer() {
		t.Fatal("nested cross-region cycle does not close on the shared cloned payload")
	}

	first.Tag, second.Tag, third.Tag = 141, 142, 143
	shared[0], shared[1], shared[2] = nil, nil, nil
	nested[0], inner[0] = nil, nil
	if cloneFirst.Tag != 41 || cloneSecond.Tag != 42 || cloneThird.Tag != 43 {
		t.Fatal("source sequence header mutation leaked into cloned graph")
	}
	if clonedShared[0] != cloneFirst || clonedShared[1] != cloneSecond || clonedShared[2] != cloneThird {
		t.Fatal("source payload mutation leaked into cloned graph")
	}
	cloneThird.Tag = 999
	if clonedInner[0].(*lexer.BinaryObjectSequence).Tag != 42 {
		t.Fatal("cross-region sequence identity changed after source mutation")
	}
}

// TestNewPreservesCrossTypePayloadCycle verifies that a cycle crossing a
// token payload and a BOS object table closes on the cloned graph.
func TestNewPreservesCrossTypePayloadCycle(t *testing.T) {
	payload := make([]any, 1)
	sequence := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Objects:       make([]lexer.BinaryObject, 1),
	}
	payload[0] = sequence
	sequence.Objects[0] = lexer.BinaryObject{Type: 4, Value: payload}

	parser := New([]lexer.Token{
		{Kind: lexer.Array, Value: payload},
		{Kind: lexer.BinaryObjectSequence, Value: sequence},
	})
	clonedPayload, ok := parser.tokens[0].Value.([]any)
	if !ok {
		t.Fatalf("array token payload type = %T, want []any", parser.tokens[0].Value)
	}
	clonedSequence, ok := parser.tokens[1].Value.(*lexer.BinaryObjectSequence)
	if !ok {
		t.Fatalf("BOS token payload type = %T, want *lexer.BinaryObjectSequence", parser.tokens[1].Value)
	}
	if clonedSequence == sequence || reflect.ValueOf(clonedPayload).Pointer() == reflect.ValueOf(payload).Pointer() {
		t.Fatal("cross-type cyclic graph retained caller-owned nodes")
	}
	payloadEdge, ok := clonedPayload[0].(*lexer.BinaryObjectSequence)
	if !ok || payloadEdge != clonedSequence {
		t.Fatalf("cloned []any edge = %#v, want cloned BOS sequence", clonedPayload[0])
	}
	objectEdge, ok := clonedSequence.Objects[0].Value.([]any)
	if !ok || reflect.ValueOf(objectEdge).Pointer() != reflect.ValueOf(clonedPayload).Pointer() {
		t.Fatalf("cloned BOS edge = %#v, want the token's cloned []any payload", clonedSequence.Objects[0].Value)
	}

	sequence.Tag = 999
	payload[0] = nil
	if clonedSequence.Tag == 999 || clonedPayload[0] != clonedSequence ||
		reflect.ValueOf(clonedSequence.Objects[0].Value.([]any)).Pointer() != reflect.ValueOf(clonedPayload).Pointer() {
		t.Fatal("source mutation changed the detached cyclic snapshot")
	}
	clonedSequence.Tag = 77
	if payloadEdge.Tag != 77 {
		t.Fatal("mutating the cloned sequence was not visible through the cloned cycle")
	}
}

// TestNewPreservesMutualBinarySequenceGraphIdentityAcrossTokens verifies
// that one snapshot context clones a mutually recursive pair exactly once.
func TestNewPreservesMutualBinarySequenceGraphIdentityAcrossTokens(t *testing.T) {
	first := &lexer.BinaryObjectSequence{
		TokenType: 128,
		Tag:       11,
		Objects:   make([]lexer.BinaryObject, 1),
	}
	second := &lexer.BinaryObjectSequence{
		TokenType: 129,
		Tag:       22,
		Objects:   make([]lexer.BinaryObject, 1),
	}
	first.Objects[0] = lexer.BinaryObject{Type: 1, Value: second}
	second.Objects[0] = lexer.BinaryObject{Type: 1, Value: first}

	parser := New([]lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: first},
		{Kind: lexer.BinaryObjectSequence, Value: second},
	})

	clonedFirst, ok := parser.tokens[0].Value.(*lexer.BinaryObjectSequence)
	if !ok || clonedFirst == nil {
		t.Fatalf("first token payload = %#v, want cloned sequence", parser.tokens[0].Value)
	}
	clonedSecond, ok := parser.tokens[1].Value.(*lexer.BinaryObjectSequence)
	if !ok || clonedSecond == nil {
		t.Fatalf("second token payload = %#v, want cloned sequence", parser.tokens[1].Value)
	}
	if clonedFirst == first || clonedSecond == second {
		t.Fatal("New retained a caller-owned BinaryObjectSequence pointer")
	}
	firstEdge, ok := clonedFirst.Objects[0].Value.(*lexer.BinaryObjectSequence)
	if !ok || firstEdge != clonedSecond {
		t.Fatalf("first cloned edge = %#v, want second token's cloned sequence", clonedFirst.Objects[0].Value)
	}
	secondEdge, ok := clonedSecond.Objects[0].Value.(*lexer.BinaryObjectSequence)
	if !ok || secondEdge != clonedFirst {
		t.Fatalf("second cloned edge = %#v, want first token's cloned sequence", clonedSecond.Objects[0].Value)
	}

	// Mutations to either source header after New must not leak into the
	// detached graph, and mutations to a clone must be visible through every
	// edge that refers to that same cloned node.
	first.Tag = 111
	second.Tag = 222
	first.TokenType = 130
	second.TokenType = 131
	if clonedFirst.Tag != 11 || clonedFirst.TokenType != 128 ||
		clonedSecond.Tag != 22 || clonedSecond.TokenType != 129 {
		t.Fatalf("cloned sequence metadata changed with source: first=%+v second=%+v", clonedFirst, clonedSecond)
	}
	clonedSecond.Tag = 33
	if got := firstEdge.Tag; got != 33 {
		t.Fatalf("mutated second clone tag through first edge = %d, want 33", got)
	}
	if got := secondEdge.Tag; got != 11 {
		t.Fatalf("second edge does not close on first clone: tag = %d, want 11", got)
	}
}

func TestNewPreservesSharedBinarySequenceIdentityAcrossTokens(t *testing.T) {
	sequence := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Objects:       []lexer.BinaryObject{{Type: 1, Value: int64(7)}},
	}
	tokens := []lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: sequence},
		{Kind: lexer.BinaryObjectSequence, Value: sequence},
	}
	p := New(tokens)
	first, ok := p.tokens[0].Value.(*lexer.BinaryObjectSequence)
	if !ok {
		t.Fatalf("first token value = %T, want *BinaryObjectSequence", p.tokens[0].Value)
	}
	second, ok := p.tokens[1].Value.(*lexer.BinaryObjectSequence)
	if !ok {
		t.Fatalf("second token value = %T, want *BinaryObjectSequence", p.tokens[1].Value)
	}
	if first != second {
		t.Fatal("New cloned one shared BinaryObjectSequence pointer into distinct objects")
	}
	if first == sequence {
		t.Fatal("New retained the caller's BinaryObjectSequence pointer")
	}
	program, err := p.Parse()
	if err != nil {
		t.Fatalf("parse tokens sharing one cloned sequence: %v", err)
	}
	if len(program.Nodes) != 2 {
		t.Fatalf("parsed node count = %d, want 2", len(program.Nodes))
	}
	for i, node := range program.Nodes {
		if node.Kind != ArrayNode || len(node.Children) != 1 ||
			node.Children[0].Token.Kind != lexer.Integer ||
			node.Children[0].Token.Value != int64(7) {
			t.Fatalf("materialized node %d = %#v, want independent array containing integer 7", i, node)
		}
	}
	program.Nodes[0].Children[0].Token.Value = int64(70)
	if got := program.Nodes[1].Children[0].Token.Value; got != int64(7) {
		t.Fatalf("materialized ASTs alias through shared token sequence: second leaf = %#v, want 7", got)
	}
	sequence.Objects[0].Value = int64(99)
	if first.Objects[0].Value != int64(7) {
		t.Fatalf("cloned shared sequence aliases caller Objects: %#v", first.Objects)
	}
}

func TestNewPreservesReverseOrderOverlappingByteSlicesAcrossTokens(t *testing.T) {
	backing := []byte{11, 22, 33, 44}
	interior := backing[1:3]
	wider := backing[:2]
	tokens := []lexer.Token{
		{Kind: lexer.String, Value: interior},
		{Kind: lexer.String, Value: wider},
	}
	p := New(tokens)
	interiorClone := p.tokens[0].Value.([]byte)
	widerClone := p.tokens[1].Value.([]byte)
	if &interiorClone[0] != &widerClone[1] {
		t.Fatal("New split reverse-order overlapping []byte payloads across token values")
	}
	interiorClone[0] = 77
	if widerClone[1] != 77 {
		t.Fatalf("shared byte payload write not visible: %v", widerClone)
	}
	backing[1] = 99
	if widerClone[1] != 77 {
		t.Fatalf("parser byte snapshot aliases caller backing: %v", widerClone)
	}
}

func TestNewPreservesSameStartSlicesWithDifferentCapacities(t *testing.T) {
	backing := []any{"a", "b", "c", "d"}
	short := backing[:1:2]
	long := backing[:2:4]
	tokens := []lexer.Token{
		{Kind: lexer.ArrayStart, Value: short},
		{Kind: lexer.ArrayStart, Value: long},
	}
	p := New(tokens)
	shortClone := p.tokens[0].Value.([]any)
	longClone := p.tokens[1].Value.([]any)
	if cap(shortClone) != 2 || cap(longClone) != 4 {
		t.Fatalf("cloned capacities = %d and %d, want 2 and 4", cap(shortClone), cap(longClone))
	}
	if &shortClone[:cap(shortClone)][0] != &longClone[:cap(longClone)][0] {
		t.Fatal("same-start views with different capacities lost shared backing")
	}
	shortClone[:cap(shortClone)][1] = "shared-capacity-slot"
	if longClone[:cap(longClone)][1] != "shared-capacity-slot" {
		t.Fatalf("shared capacity slot not visible in wider view: %#v", longClone)
	}
	backing[1] = "source mutation"
	if longClone[:cap(longClone)][1] != "shared-capacity-slot" {
		t.Fatalf("cloned capacity region aliases source backing: %#v", longClone)
	}
}


// TestParseCompositePreconditionErrors exercises the internal composite
// parser's defensive preconditions independently of the normal dispatch path.
func TestParseCompositePreconditionErrors(t *testing.T) {
	position := lexer.Position{Offset: 3, Line: 2, Column: 1}
	arrayOpen := lexer.Token{Kind: lexer.ArrayStart, Start: position}
	tests := []struct {
		name    string
		parser  *Parser
		kind    NodeKind
		closing lexer.Kind
		want    string
	}{
		{name: "nil parser", parser: nil, kind: ArrayNode, closing: lexer.ArrayEnd, want: "nil parser"},
		{name: "empty stream", parser: &Parser{}, kind: ArrayNode, closing: lexer.ArrayEnd, want: "unexpected end of token stream"},
		{name: "invalid node kind", parser: &Parser{tokens: []lexer.Token{arrayOpen}}, kind: DictionaryNode, closing: lexer.ArrayEnd, want: "invalid composite node kind"},
		{name: "invalid closing token", parser: &Parser{tokens: []lexer.Token{arrayOpen}}, kind: ArrayNode, closing: lexer.ProcedureEnd, want: "invalid composite closing token"},
		{name: "unexpected opening token", parser: &Parser{tokens: []lexer.Token{{Kind: lexer.ProcedureStart, Start: position}}}, kind: ArrayNode, closing: lexer.ArrayEnd, want: "unexpected composite opening token"},
		{name: "depth limit", parser: &Parser{tokens: []lexer.Token{arrayOpen}, depth: 1, maxDepth: 1}, kind: ArrayNode, closing: lexer.ArrayEnd, want: "maximum composite nesting depth exceeded"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initialDepth := 0
			if tt.parser != nil {
				initialDepth = tt.parser.depth
			}
			_, err := tt.parser.parseComposite(tt.kind, tt.closing)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("parseComposite() error = %v, want substring %q", err, tt.want)
			}
			if tt.parser != nil {
				if tt.parser.pos != 0 {
					t.Errorf("cursor after rejected precondition = %d, want unchanged 0", tt.parser.pos)
				}
				if tt.parser.depth != initialDepth {
					t.Errorf("depth after rejected precondition = %d, want unchanged %d", tt.parser.depth, initialDepth)
				}
			}
		})
	}
}

// TestParseDictionaryPreconditionErrors covers defensive dictionary entry
// paths that valid lexer dispatch does not normally invoke.
func TestParseDictionaryPreconditionErrors(t *testing.T) {
	position := lexer.Position{Offset: 5, Line: 1, Column: 6}
	tests := []struct {
		name   string
		parser *Parser
		want   string
	}{
		{name: "nil parser", parser: nil, want: "nil parser"},
		{name: "empty stream", parser: &Parser{}, want: "unexpected end of token stream"},
		{name: "unexpected opening token", parser: &Parser{tokens: []lexer.Token{{Kind: lexer.Integer, Start: position}}}, want: "unexpected dictionary opening token"},
		{name: "depth limit", parser: &Parser{tokens: []lexer.Token{{Kind: lexer.DictionaryStart, Start: position}}, depth: 1, maxDepth: 1}, want: "maximum composite nesting depth exceeded"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			initialDepth := 0
			if tt.parser != nil {
				initialDepth = tt.parser.depth
			}
			_, err := tt.parser.parseDictionary()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("parseDictionary() error = %v, want substring %q", err, tt.want)
			}
			if tt.parser != nil {
				if tt.parser.pos != 0 {
					t.Errorf("cursor after rejected precondition = %d, want unchanged 0", tt.parser.pos)
				}
				if tt.parser.depth != initialDepth {
					t.Errorf("depth after rejected precondition = %d, want unchanged %d", tt.parser.depth, initialDepth)
				}
			}
		})
	}
}


func TestBinaryObjectNodeAcceptsResolvedSystemNames(t *testing.T) {
	tests := []struct {
		name string
		obj  lexer.BinaryObject
		want lexer.Kind
		exec bool
	}{
		{name: "executable name", obj: lexer.BinaryObject{Type: 3, Executable: true, Length: 0xffff, Value: "add"}, want: lexer.Name, exec: true},
		{name: "literal name", obj: lexer.BinaryObject{Type: 3, Executable: false, Length: 0xffff, Value: "add"}, want: lexer.LiteralName},
		{name: "immediately evaluated name", obj: lexer.BinaryObject{Type: 6, Executable: true, Length: 0xffff, Value: "add"}, want: lexer.ImmediatelyEvaluatedName},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seq := &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{tt.obj}}
			node, err := binaryObjectNode(seq, 0, nil, 0, lexer.Position{}, lexer.Position{}, 8)
			if err != nil {
				t.Fatalf("binaryObjectNode() error = %v", err)
			}
			if node.Token.Kind != tt.want || node.Executable != tt.exec {
				t.Fatalf("node kind/executable = %v/%v, want %v/%v", node.Token.Kind, node.Executable, tt.want, tt.exec)
			}
		})
	}
}

func TestBinaryObjectNodeUsesByteLengthForUTF8PayloadMetadata(t *testing.T) {
	tests := []struct {
		name   string
		kind   uint8
		value  string
		length uint16
		wantOK bool
	}{
		{name: "name exact UTF-8 byte length", kind: 3, value: "é", length: 2, wantOK: true},
		{name: "name rune count is not byte length", kind: 3, value: "é", length: 1},
		{name: "immediately evaluated name exact byte length", kind: 6, value: "界", length: 3, wantOK: true},
		{name: "immediately evaluated name rune count is not byte length", kind: 6, value: "界", length: 1},
		{name: "string exact UTF-8 byte length", kind: 5, value: "🙂", length: 4, wantOK: true},
		{name: "string rune count is not byte length", kind: 5, value: "🙂", length: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seq := &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{{
				Type: tt.kind, Length: tt.length, Value: tt.value,
			}}}
			node, err := binaryObjectNode(seq, 0, nil, 0, lexer.Position{}, lexer.Position{}, 8)
			if tt.wantOK {
				if err != nil {
					t.Fatalf("binaryObjectNode() rejected %q with byte length %d: %v", tt.value, tt.length, err)
				}
				if node.Kind != AtomNode || node.Token.Value != tt.value {
					t.Fatalf("node = %#v, want atom preserving UTF-8 payload", node)
				}
				return
			}
			if err == nil {
				t.Fatalf("binaryObjectNode() accepted %q with rune-count length %d; want byte-length mismatch", tt.value, tt.length)
			}
		})
	}
}

func TestBinaryObjectNodeAcceptsEmptyNamePayloadBoundaries(t *testing.T) {
	tests := []struct {
		name     string
		object   lexer.BinaryObject
		wantKind lexer.Kind
		wantExec bool
	}{
		{
			name: "empty ordinary literal name",
			object: lexer.BinaryObject{Type: 3, Value: ""},
			wantKind: lexer.LiteralName,
		},
		{
			name: "empty ordinary immediately evaluated name",
			object: lexer.BinaryObject{Type: 6, Value: ""},
			wantKind: lexer.ImmediatelyEvaluatedName,
		},
		{
			name: "empty resolved executable system name",
			object: lexer.BinaryObject{Type: 3, Length: ^uint16(0), Executable: true, Value: ""},
			wantKind: lexer.Name,
			wantExec: true,
		},
		{
			name: "empty resolved literal system name",
			object: lexer.BinaryObject{Type: 3, Length: ^uint16(0), Value: ""},
			wantKind: lexer.LiteralName,
		},
		{
			name: "empty resolved immediately evaluated system name",
			object: lexer.BinaryObject{Type: 6, Length: ^uint16(0), Executable: true, Value: ""},
			wantKind: lexer.ImmediatelyEvaluatedName,
		},
		{
			name: "empty unresolved encoded system name",
			object: lexer.BinaryObject{Type: 3, Length: ^uint16(0), Value: lexer.EncodedSystemName{}},
			wantKind: lexer.EncodedName,
			wantExec: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seq := &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{tt.object}}
			node, err := binaryObjectNode(seq, 0, nil, 0, lexer.Position{}, lexer.Position{}, 8)
			if err != nil {
				t.Fatalf("binaryObjectNode() rejected empty name payload: %v", err)
			}
			if node.Kind != AtomNode || node.Token.Kind != tt.wantKind {
				t.Fatalf("node = %#v, want AtomNode with token kind %v", node, tt.wantKind)
			}
			if node.Executable != tt.wantExec {
				t.Errorf("Executable = %t, want %t", node.Executable, tt.wantExec)
			}
			switch value := node.Token.Value.(type) {
			case string:
				if value != "" {
					t.Errorf("resolved name payload = %q, want empty string", value)
				}
			case lexer.EncodedSystemName:
				if value.Name != "" || value.Literal {
					t.Errorf("encoded name payload = %#v, want empty executable system name", value)
				}
			default:
				t.Errorf("name payload type = %T, want string or EncodedSystemName", node.Token.Value)
			}
		})
	}
}

func TestBinaryObjectNodeAcceptsMaximumRealScale(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{
		Objects: []lexer.BinaryObject{
			{Type: 2, Length: 31, Value: float64(1.25)},
		},
	}
	node, err := binaryObjectNode(seq, 0, nil, 0, lexer.Position{}, lexer.Position{}, 8)
	if err != nil {
		t.Fatalf("maximum valid real scale metadata was rejected: %v", err)
	}
	if node.Kind != AtomNode || node.Token.Kind != lexer.Real || node.Token.Value != float64(1.25) {
		t.Fatalf("node = %#v, want real atom with value 1.25", node)
	}
}

func TestBinaryObjectNodeRejectsInvalidLengthMetadata(t *testing.T) {
	tests := []struct {
		name string
		object lexer.BinaryObject
		want  string
	}{
		{name: "null", object: lexer.BinaryObject{Type: 0, Length: 1}, want: "binary object type 0 has invalid length metadata"},
		{name: "integer", object: lexer.BinaryObject{Type: 1, Length: 1, Value: int64(1)}, want: "binary integer object has invalid length metadata"},
		{name: "real scale", object: lexer.BinaryObject{Type: 2, Length: 32, Value: float64(1)}, want: "binary real object has invalid fixed-point scale metadata"},
		{name: "name length", object: lexer.BinaryObject{Type: 3, Length: 2, Value: "x"}, want: "binary name object type 3 has inconsistent length metadata"},
		{name: "immediately evaluated name length", object: lexer.BinaryObject{Type: 6, Length: 2, Value: "x"}, want: "binary name object type 6 has inconsistent length metadata"},
		{name: "encoded name sentinel", object: lexer.BinaryObject{Type: 3, Length: 1, Value: lexer.EncodedSystemName{Index: 7}}, want: "binary name object type 3 has invalid system-name metadata"},
		{name: "immediately evaluated encoded name sentinel", object: lexer.BinaryObject{Type: 6, Length: 1, Value: lexer.EncodedSystemName{Index: 8}}, want: "binary name object type 6 has invalid system-name metadata"},
		{name: "boolean", object: lexer.BinaryObject{Type: 4, Length: 1, Value: true}, want: "binary boolean object has invalid length metadata"},
		{name: "string", object: lexer.BinaryObject{Type: 5, Length: 2, Value: "x"}, want: "binary string object has inconsistent length metadata"},
		{name: "mark", object: lexer.BinaryObject{Type: 10, Length: 1}, want: "binary object type 10 has invalid length metadata"},
		{name: "array reference length", object: lexer.BinaryObject{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 0, Length: 1}}, want: "binary array reference length metadata does not match payload"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seq := &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{tt.object}}
			_, err := binaryObjectNode(seq, 0, nil, 0, lexer.Position{}, lexer.Position{}, 8)
			syntaxErr, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("error = %#v, want *SyntaxError", err)
			}
			if syntaxErr.Message != tt.want {
				t.Errorf("error message = %q, want %q", syntaxErr.Message, tt.want)
			}
		})
	}
}

func TestBinaryObjectNodeAcceptsEmptyArrayReferenceAtSequenceEnd(t *testing.T) {
	position := lexer.Position{Offset: 23, Line: 4, Column: 6}
	seq := &lexer.BinaryObjectSequence{
		Objects: []lexer.BinaryObject{
			{Type: 1, Value: int64(9)},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 2, Length: 0}},
		},
	}
	node, err := binaryObjectNode(seq, 1, nil, 1, position, position, 8)
	if err != nil {
		t.Fatalf("empty array reference at sequence end rejected: %v", err)
	}
	if node.Kind != ArrayNode || node.Token.Kind != lexer.ArrayStart || len(node.Children) != 0 {
		t.Fatalf("node = %#v, want empty array node", node)
	}
	if node.Token.Value != (lexer.BinaryArrayReference{Offset: 2, Length: 0}) {
		t.Fatalf("array reference payload = %#v, want end-exclusive empty range", node.Token.Value)
	}
}

func TestBinaryObjectNodeRejectsInvalidArrayReferenceRanges(t *testing.T) {
	position := lexer.Position{Offset: 13, Line: 3, Column: 2}
	tests := []struct {
		name string
		ref  lexer.BinaryArrayReference
		want string
	}{
		{name: "negative offset", ref: lexer.BinaryArrayReference{Offset: -1, Length: 0}, want: "negative offset or length"},
		{name: "negative length", ref: lexer.BinaryArrayReference{Offset: 0, Length: -1}, want: "negative offset or length"},
		{name: "offset beyond sequence", ref: lexer.BinaryArrayReference{Offset: 3, Length: 0}, want: "outside sequence"},
		{name: "non-empty range beginning at sequence end", ref: lexer.BinaryArrayReference{Offset: 2, Length: 1}, want: "outside sequence"},
		{name: "length beyond sequence", ref: lexer.BinaryArrayReference{Offset: 1, Length: 2}, want: "outside sequence"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seq := &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{
				{Type: 9, Value: tt.ref},
				{Type: 1, Value: int64(7)},
			}}
			_, err := binaryObjectNode(seq, 0, nil, 0, position, lexer.Position{}, 8)
			syntaxErr, ok := err.(*SyntaxError)
			if !ok || !strings.Contains(syntaxErr.Message, tt.want) {
				t.Fatalf("binaryObjectNode() error = %#v, want message containing %q", err, tt.want)
			}
			if syntaxErr.Position != position {
				t.Fatalf("error position = %+v, want %+v", syntaxErr.Position, position)
			}
		})
	}
}


func TestBinaryObjectNodeExecutableAttributeMatrix(t *testing.T) {
	position := lexer.Position{Offset: 21, Line: 4, Column: 2}
	tests := []struct {
		name     string
		object   lexer.BinaryObject
		wantKind lexer.Kind
		wantExec bool
	}{
		{name: "null ignores executable bit", object: lexer.BinaryObject{Type: 0, Executable: true}, wantKind: lexer.Null},
		{name: "integer ignores executable bit", object: lexer.BinaryObject{Type: 1, Value: int64(7), Executable: true}, wantKind: lexer.Integer},
		{name: "real ignores executable bit", object: lexer.BinaryObject{Type: 2, Value: float64(1.5), Executable: true}, wantKind: lexer.Real},
		{name: "ordinary executable name", object: lexer.BinaryObject{Type: 3, Value: "add", Executable: true}, wantKind: lexer.Name, wantExec: true},
		{name: "ordinary literal name", object: lexer.BinaryObject{Type: 3, Value: "add"}, wantKind: lexer.LiteralName},
		{name: "boolean ignores executable bit", object: lexer.BinaryObject{Type: 4, Value: true, Executable: true}, wantKind: lexer.Boolean},
		{name: "executable string", object: lexer.BinaryObject{Type: 5, Value: "text", Executable: true}, wantKind: lexer.String, wantExec: true},
		{name: "literal string", object: lexer.BinaryObject{Type: 5, Value: "text"}, wantKind: lexer.String},
		{name: "immediately evaluated name ignores executable bit", object: lexer.BinaryObject{Type: 6, Value: "add", Executable: true}, wantKind: lexer.ImmediatelyEvaluatedName},
		{name: "mark ignores executable bit", object: lexer.BinaryObject{Type: 10, Executable: true}, wantKind: lexer.Mark},
		{name: "encoded ordinary name literal", object: lexer.BinaryObject{Type: 3, Length: ^uint16(0), Value: lexer.EncodedSystemName{Name: "add", Literal: true}, Executable: true}, wantKind: lexer.EncodedName},
		{name: "encoded ordinary name executable", object: lexer.BinaryObject{Type: 3, Length: ^uint16(0), Value: lexer.EncodedSystemName{Name: "add"}, Executable: false}, wantKind: lexer.EncodedName, wantExec: true},
		{name: "encoded immediately evaluated name ignores encoded bit", object: lexer.BinaryObject{Type: 6, Length: ^uint16(0), Value: lexer.EncodedSystemName{Name: "add"}, Executable: true}, wantKind: lexer.ImmediatelyEvaluatedName},
		{name: "encoded immediately evaluated name ignores literal bit", object: lexer.BinaryObject{Type: 6, Length: ^uint16(0), Value: lexer.EncodedSystemName{Name: "add", Literal: true}}, wantKind: lexer.ImmediatelyEvaluatedName},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seq := &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{tt.object}}
			node, err := binaryObjectNode(seq, 0, nil, 0, position, lexer.Position{}, 8)
			if err != nil {
				t.Fatalf("binaryObjectNode() error = %v", err)
			}
			if node.Kind != AtomNode || node.Token.Kind != tt.wantKind {
				t.Fatalf("node kind/token kind = %v/%v, want %v/%v", node.Kind, node.Token.Kind, AtomNode, tt.wantKind)
			}
			if node.Executable != tt.wantExec {
				t.Errorf("Executable = %t, want %t", node.Executable, tt.wantExec)
			}
			if node.Token.Start != position {
				t.Errorf("token start = %+v, want %+v", node.Token.Start, position)
			}
			if node.Token.Value != tt.object.Value {
				t.Errorf("token value = %#v, want %#v", node.Token.Value, tt.object.Value)
			}
		})
	}
}


func TestValidateAtomPayloadRejectsEveryStringBackedKind(t *testing.T) {
	kinds := []lexer.Kind{
		lexer.Name,
		lexer.LiteralName,
		lexer.ImmediatelyEvaluatedName,
		lexer.String,
	}
	for _, kind := range kinds {
		t.Run(kind.String(), func(t *testing.T) {
			for _, value := range []any{nil, int64(1), []byte("value"), true} {
				err := validateAtomPayload(lexer.Token{Kind: kind, Value: value})
				if err == nil {
					t.Errorf("validateAtomPayload(%s, %#v) = nil, want error", kind, value)
				}
			}
		})
	}
}

func TestValidateAtomPayloadAcceptsEmptyStringValues(t *testing.T) {
	for _, kind := range []lexer.Kind{
		lexer.Name,
		lexer.LiteralName,
		lexer.ImmediatelyEvaluatedName,
		lexer.String,
	} {
		t.Run(kind.String(), func(t *testing.T) {
			if err := validateAtomPayload(lexer.Token{Kind: kind, Value: ""}); err != nil {
				t.Fatalf("empty string payload rejected for %s: %v", kind, err)
			}
		})
	}
}


func TestCompositeDepthIsRestoredAfterEveryExit(t *testing.T) {
	tests := []struct {
		name    string
		p       *Parser
		parse   func(*Parser) (Node, error)
		wantErr bool
	}{
		{
			name:  "array success",
			p:     New([]lexer.Token{{Kind: lexer.ArrayStart}, {Kind: lexer.Integer, Value: int64(1)}, {Kind: lexer.ArrayEnd}}),
			parse: func(p *Parser) (Node, error) { return p.parseComposite(ArrayNode, lexer.ArrayEnd) },
		},
		{
			name:    "array child error",
			p:       New([]lexer.Token{{Kind: lexer.ArrayStart}, {Kind: lexer.Illegal}, {Kind: lexer.ArrayEnd}}),
			parse:   func(p *Parser) (Node, error) { return p.parseComposite(ArrayNode, lexer.ArrayEnd) },
			wantErr: true,
		},
		{
			name: "array nested child error rolls back outer cursor",
			p: New([]lexer.Token{
				{Kind: lexer.ArrayStart}, {Kind: lexer.ArrayStart},
				{Kind: lexer.Illegal}, {Kind: lexer.ArrayEnd}, {Kind: lexer.ArrayEnd},
			}),
			parse: func(p *Parser) (Node, error) { return p.parseComposite(ArrayNode, lexer.ArrayEnd) },
			wantErr: true,
		},
		{
			name:    "array unterminated",
			p:       New([]lexer.Token{{Kind: lexer.ArrayStart}, {Kind: lexer.EOF}}),
			parse:   func(p *Parser) (Node, error) { return p.parseComposite(ArrayNode, lexer.ArrayEnd) },
			wantErr: true,
		},
		{
			name:  "dictionary success",
			p:     New([]lexer.Token{{Kind: lexer.DictionaryStart}, {Kind: lexer.DictionaryEnd}}),
			parse: func(p *Parser) (Node, error) { return p.parseDictionary() },
		},
		{
			name:    "dictionary child error",
			p:       New([]lexer.Token{{Kind: lexer.DictionaryStart}, {Kind: lexer.ArrayEnd}}),
			parse:   func(p *Parser) (Node, error) { return p.parseDictionary() },
			wantErr: true,
		},
		{
			name: "dictionary nested child error rolls back outer cursor",
			p: New([]lexer.Token{
				{Kind: lexer.DictionaryStart}, {Kind: lexer.ArrayStart},
				{Kind: lexer.Illegal}, {Kind: lexer.ArrayEnd}, {Kind: lexer.DictionaryEnd},
			}),
			parse: func(p *Parser) (Node, error) { return p.parseDictionary() },
			wantErr: true,
		},
		{
			name:    "dictionary unterminated",
			p:       New([]lexer.Token{{Kind: lexer.DictionaryStart}, {Kind: lexer.EOF}}),
			parse:   func(p *Parser) (Node, error) { return p.parseDictionary() },
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.p.depth = 2
			tt.p.maxDepth = 8
			_, err := tt.parse(tt.p)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parse() error = %v, wantErr %t", err, tt.wantErr)
			}
			if tt.p.depth != 2 {
				t.Errorf("depth after parse = %d, want restored depth 2", tt.p.depth)
			}
			wantPos := len(tt.p.tokens)
			if tt.wantErr {
				wantPos = 0
			}
			if tt.p.pos != wantPos {
				t.Errorf("cursor after parse = %d, want %d (error rollback / full success)", tt.p.pos, wantPos)
			}
		})
	}
}


func TestParserInternalBoundaryHelpersRejectNegativeCursor(t *testing.T) {
	last := lexer.Token{
		Kind:  lexer.Integer,
		Start: lexer.Position{Offset: 2, Line: 1, Column: 3},
		End:   lexer.Position{Offset: 5, Line: 1, Column: 6},
	}
	p := New([]lexer.Token{last})
	p.pos = -1
	if got, ok := p.current(); ok || got != (lexer.Token{}) {
		t.Fatalf("current() at negative cursor = (%+v, %t), want zero token and false", got, ok)
	}
	if got := p.endPosition(); got != last.End {
		t.Fatalf("endPosition() at negative cursor = %+v, want final token end %+v", got, last.End)
	}
}


func TestParseObjectPreservesCursorOnInvalidAtomicPayloads(t *testing.T) {
	position := lexer.Position{Offset: 19, Line: 3, Column: 7}
	tests := []struct {
		name  string
		kind  lexer.Kind
		value any
	}{
		{name: "integer", kind: lexer.Integer, value: "1"},
		{name: "real", kind: lexer.Real, value: int64(1)},
		{name: "name", kind: lexer.Name, value: []byte("name")},
		{name: "literal name", kind: lexer.LiteralName, value: nil},
		{name: "immediately evaluated name", kind: lexer.ImmediatelyEvaluatedName, value: false},
		{name: "string", kind: lexer.String, value: []byte("text")},
		{name: "boolean", kind: lexer.Boolean, value: "true"},
		{name: "encoded name", kind: lexer.EncodedName, value: uint32(7)},
		{name: "null", kind: lexer.Null, value: false},
		{name: "mark", kind: lexer.Mark, value: int64(0)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := New([]lexer.Token{{Kind: tt.kind, Value: tt.value, Start: position}})
			_, err := p.parseObject()
			syntaxErr, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("parseObject() error = %#v, want *SyntaxError", err)
			}
			if syntaxErr.Position != position {
				t.Errorf("error position = %+v, want %+v", syntaxErr.Position, position)
			}
			if p.pos != 0 {
				t.Errorf("parser cursor after malformed %s = %d, want unchanged cursor 0", tt.kind, p.pos)
			}
		})
	}
}

func TestParseObjectPreservesCursorOnInvalidArrayPayloads(t *testing.T) {
	tests := []struct {
		name     string
		kind     lexer.Kind
		value    any
		depth    int
		maxDepth int
	}{
		{
			name:  "binary sequence wrong payload type",
			kind:  lexer.BinaryObjectSequence,
			value: "not a sequence",
		},
		{
			name: "binary sequence invalid child object",
			kind: lexer.BinaryObjectSequence,
			value: &lexer.BinaryObjectSequence{
				TopLevelCount: 1,
				Objects:       []lexer.BinaryObject{{Type: 1, Value: "not an integer"}},
			},
		},
		{
			name:  "binary sequence at depth limit",
			kind:  lexer.BinaryObjectSequence,
			value: &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: []lexer.BinaryObject{{Type: 1, Value: int64(1)}}},
			depth: 1, maxDepth: 1,
		},
		{
			name:  "homogeneous array wrong payload type",
			kind:  lexer.HomogeneousNumberArray,
			value: "not an array",
		},
		{
			name:  "homogeneous array invalid element",
			kind:  lexer.HomogeneousNumberArray,
			value: []any{int64(1), "not a number"},
		},
		{
			name:  "homogeneous array at depth limit",
			kind:  lexer.HomogeneousNumberArray,
			value: []any{int64(1)},
			depth: 1, maxDepth: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := New([]lexer.Token{{Kind: tt.kind, Value: tt.value}})
			p.depth = tt.depth
			if tt.maxDepth > 0 {
				p.maxDepth = tt.maxDepth
			}
			startDepth := p.depth
			if _, err := p.parseObject(); err == nil {
				t.Fatal("parseObject() error = nil, want malformed array payload or depth-limit error")
			}
			if p.pos != 0 {
				t.Errorf("parser cursor after failure = %d, want unchanged cursor 0", p.pos)
			}
			if p.depth != startDepth {
				t.Errorf("parser depth after failure = %d, want unchanged depth %d", p.depth, startDepth)
			}
		})
	}
}

func TestParseObjectAdvancesCursorAfterValidArrayPayloads(t *testing.T) {
	tests := []struct {
		name  string
		kind  lexer.Kind
		value any
	}{
		{
			name: "valid binary sequence",
			kind: lexer.BinaryObjectSequence,
			value: &lexer.BinaryObjectSequence{
				TopLevelCount: 1,
				Objects:       []lexer.BinaryObject{{Type: 1, Value: int64(42)}},
			},
		},
		{
			name:  "valid homogeneous array",
			kind:  lexer.HomogeneousNumberArray,
			value: []any{int64(1), float64(2.5)},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := New([]lexer.Token{{Kind: tt.kind, Value: tt.value}})
			if _, err := p.parseObject(); err != nil {
				t.Fatalf("parseObject() error = %v", err)
			}
			if p.pos != 1 {
				t.Errorf("parser cursor after success = %d, want 1", p.pos)
			}
		})
	}
}


func TestCompositeParsersRollbackCursorOnFailure(t *testing.T) {
	tests := []struct {
		name   string
		tokens []lexer.Token
		parse  func(*Parser) (Node, error)
	}{
		{
			name: "procedure illegal child",
			tokens: []lexer.Token{
				{Kind: lexer.ProcedureStart},
				{Kind: lexer.Integer, Value: int64(1)},
				{Kind: lexer.Illegal},
				{Kind: lexer.ProcedureEnd},
			},
			parse: func(p *Parser) (Node, error) {
				return p.parseComposite(ProcedureNode, lexer.ProcedureEnd)
			},
		},
		{
			name: "array illegal child",
			tokens: []lexer.Token{
				{Kind: lexer.ArrayStart},
				{Kind: lexer.Integer, Value: int64(1)},
				{Kind: lexer.Illegal},
				{Kind: lexer.ArrayEnd},
			},
			parse: func(p *Parser) (Node, error) { return p.parseComposite(ArrayNode, lexer.ArrayEnd) },
		},
		{
			name:   "array mismatched closer",
			tokens: []lexer.Token{{Kind: lexer.ArrayStart}, {Kind: lexer.DictionaryEnd}},
			parse:  func(p *Parser) (Node, error) { return p.parseComposite(ArrayNode, lexer.ArrayEnd) },
		},
		{
			name:   "array unterminated",
			tokens: []lexer.Token{{Kind: lexer.ArrayStart}, {Kind: lexer.Integer, Value: int64(1)}, {Kind: lexer.EOF}},
			parse:  func(p *Parser) (Node, error) { return p.parseComposite(ArrayNode, lexer.ArrayEnd) },
		},
		{
			name: "dictionary illegal child",
			tokens: []lexer.Token{
				{Kind: lexer.DictionaryStart},
				{Kind: lexer.Integer, Value: int64(1)},
				{Kind: lexer.Illegal},
				{Kind: lexer.DictionaryEnd},
			},
			parse: func(p *Parser) (Node, error) { return p.parseDictionary() },
		},
		{
			name:   "dictionary mismatched closer",
			tokens: []lexer.Token{{Kind: lexer.DictionaryStart}, {Kind: lexer.ProcedureEnd}},
			parse:  func(p *Parser) (Node, error) { return p.parseDictionary() },
		},
		{
			name:   "dictionary unterminated",
			tokens: []lexer.Token{{Kind: lexer.DictionaryStart}, {Kind: lexer.Integer, Value: int64(1)}, {Kind: lexer.EOF}},
			parse:  func(p *Parser) (Node, error) { return p.parseDictionary() },
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := New(tt.tokens)
			_, err := tt.parse(p)
			if err == nil {
				t.Fatal("parse() error = nil, want failure")
			}
			if p.pos != 0 {
				t.Errorf("cursor after failed composite parse = %d, want rollback to opening token 0", p.pos)
			}
			if p.depth != 0 {
				t.Errorf("depth after failed composite parse = %d, want 0", p.depth)
			}
		})
	}
}

func TestCompositeParsersCommitCursorOnSuccess(t *testing.T) {
	tests := []struct {
		name    string
		tokens  []lexer.Token
		parse   func(*Parser) (Node, error)
		wantPos int
	}{
		{
			name:    "array",
			tokens:  []lexer.Token{{Kind: lexer.ArrayStart}, {Kind: lexer.Integer, Value: int64(1)}, {Kind: lexer.ArrayEnd}},
			parse:   func(p *Parser) (Node, error) { return p.parseComposite(ArrayNode, lexer.ArrayEnd) },
			wantPos: 3,
		},
		{
			name: "procedure",
			tokens: []lexer.Token{
				{Kind: lexer.ProcedureStart},
				{Kind: lexer.Integer, Value: int64(1)},
				{Kind: lexer.ProcedureEnd},
			},
			parse: func(p *Parser) (Node, error) {
				return p.parseComposite(ProcedureNode, lexer.ProcedureEnd)
			},
			wantPos: 3,
		},
		{
			name:    "dictionary",
			tokens:  []lexer.Token{{Kind: lexer.DictionaryStart}, {Kind: lexer.Integer, Value: int64(1)}, {Kind: lexer.DictionaryEnd}},
			parse:   func(p *Parser) (Node, error) { return p.parseDictionary() },
			wantPos: 3,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := New(tt.tokens)
			if _, err := tt.parse(p); err != nil {
				t.Fatalf("parse() error = %v", err)
			}
			if p.pos != tt.wantPos {
				t.Errorf("cursor after successful parse = %d, want %d", p.pos, tt.wantPos)
			}
		})
	}
}


// TestCompositeParsersCommitCursorAfterNestedBOS verifies successful BOS
// materialization commits through enclosing ASCII arrays and dictionaries.
func TestCompositeParsersCommitCursorAfterNestedBOS(t *testing.T) {
	bos := func() lexer.Token {
		return lexer.Token{
			Kind: lexer.BinaryObjectSequence,
			Value: &lexer.BinaryObjectSequence{
				TopLevelCount: 1,
				Objects:       []lexer.BinaryObject{{Type: 1, Value: int64(7)}},
			},
		}
	}
	tests := []struct {
		name    string
		tokens  []lexer.Token
		parse   func(*Parser) (Node, error)
		wantPos int
	}{
		{
			name: "array with BOS followed by sibling",
			tokens: []lexer.Token{
				{Kind: lexer.ArrayStart},
				bos(),
				{Kind: lexer.Integer, Value: int64(9)},
				{Kind: lexer.ArrayEnd},
				{Kind: lexer.EOF},
			},
			parse: func(p *Parser) (Node, error) {
				return p.parseComposite(ArrayNode, lexer.ArrayEnd)
			},
			wantPos: 4,
		},
		{
			name: "dictionary with BOS value",
			tokens: []lexer.Token{
				{Kind: lexer.DictionaryStart},
				{Kind: lexer.LiteralName, Value: "key"},
				bos(),
				{Kind: lexer.DictionaryEnd},
				{Kind: lexer.EOF},
			},
			parse: func(p *Parser) (Node, error) { return p.parseDictionary() },
			wantPos: 4,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := New(tt.tokens)
			node, err := tt.parse(p)
			if err != nil {
				t.Fatalf("parse() error = %v", err)
			}
			if p.pos != tt.wantPos {
				t.Fatalf("cursor after successful nested BOS parse = %d, want %d", p.pos, tt.wantPos)
			}
			if p.depth != 0 {
				t.Errorf("depth after successful parse = %d, want 0", p.depth)
			}
			if len(node.Children) == 0 {
				t.Fatal("composite has no children, want nested BOS node")
			}
			bosNode := node.Children[len(node.Children)-1]
			if tt.name == "array with BOS followed by sibling" {
				bosNode = node.Children[0]
			}
			if bosNode.Kind != ArrayNode || len(bosNode.Children) != 1 {
				t.Fatalf("nested BOS node = %#v, want one-element ArrayNode", bosNode)
			}
			leaf := bosNode.Children[0]
			if leaf.Kind != AtomNode || leaf.Token.Kind != lexer.Integer || leaf.Token.Value != int64(7) {
				t.Errorf("nested BOS leaf = %#v, want integer 7", leaf)
			}
			if tok, ok := p.current(); !ok || tok.Kind != lexer.EOF {
				t.Errorf("current token after composite parse = %#v, ok=%v; want EOF", tok, ok)
			}
		})
	}
}

func TestNestedCompositeFailureRollsBackEveryEnclosingCursor(t *testing.T) {
	tests := []struct {
		name   string
		tokens []lexer.Token
		parse  func(*Parser) (Node, error)
	}{
		{
			name: "nested procedure in procedure",
			tokens: []lexer.Token{
				{Kind: lexer.ProcedureStart},
				{Kind: lexer.Integer, Value: int64(1)},
				{Kind: lexer.ProcedureStart},
				{Kind: lexer.Illegal},
				{Kind: lexer.ProcedureEnd},
				{Kind: lexer.ProcedureEnd},
			},
			parse: func(p *Parser) (Node, error) {
				return p.parseComposite(ProcedureNode, lexer.ProcedureEnd)
			},
		},
		{
			name: "nested array in array",
			tokens: []lexer.Token{
				{Kind: lexer.ArrayStart},
				{Kind: lexer.Integer, Value: int64(1)},
				{Kind: lexer.ArrayStart},
				{Kind: lexer.Illegal},
				{Kind: lexer.ArrayEnd},
				{Kind: lexer.ArrayEnd},
			},
			parse: func(p *Parser) (Node, error) {
				return p.parseComposite(ArrayNode, lexer.ArrayEnd)
			},
		},
		{
			name: "nested dictionary in array",
			tokens: []lexer.Token{
				{Kind: lexer.ArrayStart},
				{Kind: lexer.DictionaryStart},
				{Kind: lexer.Integer, Value: int64(1)},
				{Kind: lexer.ProcedureEnd},
				{Kind: lexer.DictionaryEnd},
				{Kind: lexer.ArrayEnd},
			},
			parse: func(p *Parser) (Node, error) {
				return p.parseComposite(ArrayNode, lexer.ArrayEnd)
			},
		},
		{
			name: "nested array in dictionary",
			tokens: []lexer.Token{
				{Kind: lexer.DictionaryStart},
				{Kind: lexer.ArrayStart},
				{Kind: lexer.Illegal},
				{Kind: lexer.ArrayEnd},
				{Kind: lexer.DictionaryEnd},
			},
			parse: func(p *Parser) (Node, error) {
				return p.parseDictionary()
			},
		},
		{
			name: "nested dictionary in dictionary",
			tokens: []lexer.Token{
				{Kind: lexer.DictionaryStart},
				{Kind: lexer.DictionaryStart},
				{Kind: lexer.Illegal},
				{Kind: lexer.DictionaryEnd},
				{Kind: lexer.DictionaryEnd},
			},
			parse: func(p *Parser) (Node, error) {
				return p.parseDictionary()
			},
		},
		{
			name: "malformed BOS in nested array",
			tokens: []lexer.Token{
				{Kind: lexer.ArrayStart},
				{Kind: lexer.BinaryObjectSequence, Value: &lexer.BinaryObjectSequence{
					TopLevelCount: 1,
					Objects:       []lexer.BinaryObject{{Type: 1, Value: "malformed"}},
				}},
				{Kind: lexer.ArrayEnd},
			},
			parse: func(p *Parser) (Node, error) {
				return p.parseComposite(ArrayNode, lexer.ArrayEnd)
			},
		},
		{
			name: "malformed BOS in nested dictionary",
			tokens: []lexer.Token{
				{Kind: lexer.DictionaryStart},
				{Kind: lexer.BinaryObjectSequence, Value: &lexer.BinaryObjectSequence{
					TopLevelCount: 1,
					Objects:       []lexer.BinaryObject{{Type: 1, Value: "malformed"}},
				}},
				{Kind: lexer.DictionaryEnd},
			},
			parse: func(p *Parser) (Node, error) {
				return p.parseDictionary()
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := New(tt.tokens)
			_, err := tt.parse(p)
			if err == nil {
				t.Fatal("nested parse error = nil, want failure")
			}
			if p.pos != 0 {
				t.Errorf("cursor after nested failure = %d, want outer opening token 0", p.pos)
			}
			if p.depth != 0 {
				t.Errorf("depth after nested failure = %d, want 0", p.depth)
			}
		})
	}
}


// TestCloneTokenValuePreservesOffsetOverlappingViews covers overlapping
// slice views whose data pointers differ and whose later view extends the
// first view's capacity region. Both []any and []byte payloads must retain
// shared-view identity while remaining detached from caller-owned storage.
func TestCloneTokenValuePreservesOffsetOverlappingViews(t *testing.T) {
	t.Run("any slices", func(t *testing.T) {
		backing := []any{int64(10), int64(20), int64(30), int64(40), int64(50)}
		first := backing[:2:2]
		second := backing[1:4]
		cloned := cloneTokenValue([]any{first, second}).([]any)
		clonedFirst := cloned[0].([]any)
		clonedSecond := cloned[1].([]any)

		if len(clonedFirst) != 2 || cap(clonedFirst) != 2 ||
			len(clonedSecond) != 3 || cap(clonedSecond) != 4 {
			t.Fatalf("cloned views = len/cap %d/%d and %d/%d; want 2/2 and 3/4",
				len(clonedFirst), cap(clonedFirst), len(clonedSecond), cap(clonedSecond))
		}
		clonedFirst[1] = int64(99)
		if clonedSecond[0] != int64(99) {
			t.Fatalf("overlapping any views lost shared storage: first=%#v second=%#v",
				clonedFirst, clonedSecond)
		}
		backing[1] = int64(77)
		if clonedFirst[1] != int64(99) || clonedSecond[0] != int64(99) {
			t.Fatal("cloned any views still alias caller backing storage")
		}
	})

	t.Run("byte slices", func(t *testing.T) {
		backing := []byte{10, 20, 30, 40, 50}
		first := backing[:2:2]
		second := backing[1:4]
		cloned := cloneTokenValue([]any{first, second}).([]any)
		clonedFirst := cloned[0].([]byte)
		clonedSecond := cloned[1].([]byte)

		if len(clonedFirst) != 2 || cap(clonedFirst) != 2 ||
			len(clonedSecond) != 3 || cap(clonedSecond) != 4 {
			t.Fatalf("cloned byte views = len/cap %d/%d and %d/%d; want 2/2 and 3/4",
				len(clonedFirst), cap(clonedFirst), len(clonedSecond), cap(clonedSecond))
		}
		clonedFirst[1] = 99
		if clonedSecond[0] != 99 {
			t.Fatalf("overlapping byte views lost shared storage: first=%v second=%v",
				clonedFirst, clonedSecond)
		}
		backing[1] = 77
		if clonedFirst[1] != 99 || clonedSecond[0] != 99 {
			t.Fatal("cloned byte views still alias caller backing storage")
		}
	})
}


// TestNewPreservesOverlappingViewsAcrossTokenPayloads verifies that the
// parser's single snapshot graph context preserves shared storage even when
// overlapping views are rooted in different tokens.
func TestNewPreservesOverlappingViewsAcrossTokenPayloads(t *testing.T) {
	t.Run("any slices", func(t *testing.T) {
		backing := []any{int64(1), int64(2), int64(3), int64(4)}
		tokens := []lexer.Token{
			{Kind: lexer.HomogeneousNumberArray, Value: backing[:2:2]},
			{Kind: lexer.HomogeneousNumberArray, Value: backing[1:3]},
			{Kind: lexer.EOF},
		}
		p := New(tokens)
		first := p.tokens[0].Value.([]any)
		second := p.tokens[1].Value.([]any)
		first[1] = int64(22)
		if second[0] != int64(22) {
			t.Fatalf("token payload views no longer overlap: first=%#v second=%#v", first, second)
		}
		backing[1] = int64(99)
		if first[1] != int64(22) || second[0] != int64(22) {
			t.Fatal("token snapshot still aliases caller-owned any slice")
		}
	})

	t.Run("byte slices nested in token payloads", func(t *testing.T) {
		backing := []byte{1, 2, 3, 4}
		tokens := []lexer.Token{
			{Kind: lexer.HomogeneousNumberArray, Value: []any{backing[:2:2]}},
			{Kind: lexer.HomogeneousNumberArray, Value: []any{backing[1:3]}},
			{Kind: lexer.EOF},
		}
		p := New(tokens)
		first := p.tokens[0].Value.([]any)[0].([]byte)
		second := p.tokens[1].Value.([]any)[0].([]byte)
		first[1] = 22
		if second[0] != 22 {
			t.Fatalf("nested token byte views no longer overlap: first=%v second=%v", first, second)
		}
		backing[1] = 99
		if first[1] != 22 || second[0] != 22 {
			t.Fatal("token snapshot still aliases caller-owned byte slice")
		}
	})
}


func TestCompositeParserDepthGuardsDoNotAdvanceCursor(t *testing.T) {
	tests := []struct {
		name  string
		p     *Parser
		parse func(*Parser) (Node, error)
	}{
		{
			name: "array",
			p: func() *Parser {
				p := New([]lexer.Token{{Kind: lexer.ArrayStart}})
				p.depth, p.maxDepth = 3, 3
				return p
			}(),
			parse: func(p *Parser) (Node, error) {
				return p.parseComposite(ArrayNode, lexer.ArrayEnd)
			},
		},
		{
			name: "procedure",
			p: func() *Parser {
				p := New([]lexer.Token{{Kind: lexer.ProcedureStart}})
				p.depth, p.maxDepth = 3, 3
				return p
			}(),
			parse: func(p *Parser) (Node, error) {
				return p.parseComposite(ProcedureNode, lexer.ProcedureEnd)
			},
		},
		{
			name: "dictionary",
			p: func() *Parser {
				p := New([]lexer.Token{{Kind: lexer.DictionaryStart}})
				p.depth, p.maxDepth = 3, 3
				return p
			}(),
			parse: func(p *Parser) (Node, error) {
				return p.parseDictionary()
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.parse(tt.p)
			if err == nil {
				t.Fatal("depth-limited composite unexpectedly parsed")
			}
			syntaxErr, ok := err.(*SyntaxError)
			if !ok || !strings.Contains(syntaxErr.Message, "maximum composite nesting depth exceeded") {
				t.Fatalf("error = %T %v, want composite depth SyntaxError", err, err)
			}
			if tt.p.pos != 0 {
				t.Errorf("cursor = %d, want unchanged opening-token position 0", tt.p.pos)
			}
			if tt.p.depth != 3 {
				t.Errorf("depth = %d, want unchanged caller depth 3", tt.p.depth)
			}
		})
	}
}


func TestCloneTokenValueNilAndZeroCapacityPayloads(t *testing.T) {
	t.Run("nil interface slice", func(t *testing.T) {
		var source []any
		clone, ok := cloneTokenValue(source).([]any)
		if !ok || clone != nil {
			t.Fatalf("clone = %#v (%T), want nil []any", clone, clone)
		}
	})

	t.Run("nil byte slice", func(t *testing.T) {
		var source []byte
		clone, ok := cloneTokenValue(source).([]byte)
		if !ok || clone != nil {
			t.Fatalf("clone = %#v (%T), want nil []byte", clone, clone)
		}
	})

	t.Run("zero capacity interface slice", func(t *testing.T) {
		source := make([]any, 0)
		clone, ok := cloneTokenValue(source).([]any)
		if !ok || clone == nil || len(clone) != 0 || cap(clone) != 0 {
			t.Fatalf("clone = %#v, want non-nil empty []any", clone)
		}
	})

	t.Run("zero capacity byte slice", func(t *testing.T) {
		source := make([]byte, 0)
		clone, ok := cloneTokenValue(source).([]byte)
		if !ok || clone == nil || len(clone) != 0 || cap(clone) != 0 {
			t.Fatalf("clone = %#v, want non-nil empty []byte", clone)
		}
	})

	t.Run("nil binary sequence", func(t *testing.T) {
		var source *lexer.BinaryObjectSequence
		clone, ok := cloneTokenValue(source).(*lexer.BinaryObjectSequence)
		if !ok || clone != nil {
			t.Fatalf("clone = %#v (%T), want nil binary sequence", clone, clone)
		}
	})

	t.Run("binary sequence with nil object table", func(t *testing.T) {
		source := &lexer.BinaryObjectSequence{TopLevelCount: 0}
		clone, ok := cloneTokenValue(source).(*lexer.BinaryObjectSequence)
		if !ok || clone == nil {
			t.Fatalf("clone = %#v (%T), want non-nil binary sequence", clone, clone)
		}
		if clone == source {
			t.Fatal("binary sequence clone aliases caller-owned sequence")
		}
		if clone.Objects != nil {
			t.Fatalf("clone.Objects = %#v, want nil", clone.Objects)
		}
	})
}

func TestCloneTokenValueKeepsDisjointSliceRegionsSeparate(t *testing.T) {
	t.Run("any slices", func(t *testing.T) {
		backing := []any{int64(1), int64(2), int64(3), int64(4), int64(5)}
		first, second := backing[:1:1], backing[3:4:1]
		cloned := cloneTokenValue([]any{first, second}).([]any)
		clonedFirst, clonedSecond := cloned[0].([]any), cloned[1].([]any)
		clonedFirst[0] = int64(10)
		if clonedSecond[0] != int64(4) {
			t.Fatalf("disjoint any regions unexpectedly share storage: first=%#v second=%#v", clonedFirst, clonedSecond)
		}
		backing[3] = int64(40)
		if clonedSecond[0] != int64(4) {
			t.Fatal("cloned any region still aliases caller backing storage")
		}
	})

	t.Run("byte slices", func(t *testing.T) {
		backing := []byte{1, 2, 3, 4, 5}
		first, second := backing[:1:1], backing[3:4:1]
		cloned := cloneTokenValue([]any{first, second}).([]any)
		clonedFirst, clonedSecond := cloned[0].([]byte), cloned[1].([]byte)
		clonedFirst[0] = 10
		if clonedSecond[0] != 4 {
			t.Fatalf("disjoint byte regions unexpectedly share storage: first=%v second=%v", clonedFirst, clonedSecond)
		}
		backing[3] = 40
		if clonedSecond[0] != 4 {
			t.Fatal("cloned byte region still aliases caller backing storage")
		}
	})
}

func TestCloneTokenValueKeepsAdjacentSliceRegionsSeparate(t *testing.T) {
	t.Run("any slices", func(t *testing.T) {
		backing := []any{int64(1), int64(2), int64(3), int64(4)}
		first, second := backing[:2:2], backing[2:4:2]
		cloned := cloneTokenValue([]any{first, second}).([]any)
		clonedFirst, clonedSecond := cloned[0].([]any), cloned[1].([]any)
		clonedFirst[1] = int64(20)
		if clonedSecond[0] != int64(3) {
			t.Fatalf("adjacent any regions unexpectedly merged: first=%#v second=%#v", clonedFirst, clonedSecond)
		}
		backing[2] = int64(30)
		if clonedSecond[0] != int64(3) {
			t.Fatal("cloned adjacent any region still aliases caller backing storage")
		}
	})

	t.Run("byte slices", func(t *testing.T) {
		backing := []byte{1, 2, 3, 4}
		first, second := backing[:2:2], backing[2:4:2]
		cloned := cloneTokenValue([]any{first, second}).([]any)
		clonedFirst, clonedSecond := cloned[0].([]byte), cloned[1].([]byte)
		clonedFirst[1] = 20
		if clonedSecond[0] != 3 {
			t.Fatalf("adjacent byte regions unexpectedly merged: first=%v second=%v", clonedFirst, clonedSecond)
		}
		backing[2] = 30
		if clonedSecond[0] != 3 {
			t.Fatal("cloned adjacent byte region still aliases caller backing storage")
		}
	})
}

func TestCloneTokenValueMergesTransitiveOverlappingSliceRegions(t *testing.T) {
	t.Run("interface slices", func(t *testing.T) {
		backing := []any{"zero", "one", "two", "three", "four", "five", "six", "seven"}
		first := backing[:2:4]
		second := backing[2:4:6]
		third := backing[5:6:8]

		cloned := cloneTokenValue([]any{first, second, third}).([]any)
		firstClone := cloned[0].([]any)
		secondClone := cloned[1].([]any)
		thirdClone := cloned[2].([]any)
		if cap(firstClone) != 4 || cap(secondClone) != 4 || cap(thirdClone) != 3 {
			t.Fatalf("clone capacities = %d/%d/%d, want 4/4/3", cap(firstClone), cap(secondClone), cap(thirdClone))
		}
		firstFull := firstClone[:cap(firstClone)]
		secondFull := secondClone[:cap(secondClone)]
		thirdFull := thirdClone[:cap(thirdClone)]
		if &firstFull[2] != &secondFull[0] || &secondFull[3] != &thirdFull[0] {
			t.Fatal("transitively overlapping []any views do not share the expected cloned offsets")
		}
		secondFull[3] = "clone-only"
		if thirdFull[0] != "clone-only" {
			t.Fatal("write through second []any view is not visible through third view")
		}
		backing[5] = "source-only"
		if thirdFull[0] != "clone-only" {
			t.Fatal("transitive []any clone still aliases source backing")
		}
	})

	t.Run("byte slices", func(t *testing.T) {
		backing := []byte("01234567")
		first := backing[:2:4]
		second := backing[2:4:6]
		third := backing[5:6:8]

		cloned := cloneTokenValue([]any{first, second, third}).([]any)
		firstClone := cloned[0].([]byte)
		secondClone := cloned[1].([]byte)
		thirdClone := cloned[2].([]byte)
		if cap(firstClone) != 4 || cap(secondClone) != 4 || cap(thirdClone) != 3 {
			t.Fatalf("clone capacities = %d/%d/%d, want 4/4/3", cap(firstClone), cap(secondClone), cap(thirdClone))
		}
		firstFull := firstClone[:cap(firstClone)]
		secondFull := secondClone[:cap(secondClone)]
		thirdFull := thirdClone[:cap(thirdClone)]
		if &firstFull[2] != &secondFull[0] || &secondFull[3] != &thirdFull[0] {
			t.Fatal("transitively overlapping []byte views do not share the expected cloned offsets")
		}
		secondFull[3] = 'X'
		if thirdFull[0] != 'X' {
			t.Fatal("write through second []byte view is not visible through third view")
		}
		backing[5] = 'Y'
		if thirdFull[0] != 'X' {
			t.Fatal("transitive []byte clone still aliases source backing")
		}
	})
}


func TestCloneTokenValueDiscoversPayloadsInBinaryObjectCapacityTail(t *testing.T) {
	backing := []byte{7, 8, 9, 10}
	shared := backing[1:3]
	objects := make([]lexer.BinaryObject, 1, 2)
	objects[:cap(objects)][1] = lexer.BinaryObject{Type: 5, Value: shared}
	sequence := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: objects}
	cloned := cloneTokenValue([]any{shared, sequence}).([]any)
	clonedTop, ok := cloned[0].([]byte)
	if !ok {
		t.Fatalf("top-level clone type = %T, want []byte", cloned[0])
	}
	clonedSequence, ok := cloned[1].(*lexer.BinaryObjectSequence)
	if !ok {
		t.Fatalf("sequence clone type = %T, want *BinaryObjectSequence", cloned[1])
	}
	if len(clonedSequence.Objects) != 1 || cap(clonedSequence.Objects) != 2 {
		t.Fatalf("cloned object table len/cap = %d/%d, want 1/2", len(clonedSequence.Objects), cap(clonedSequence.Objects))
	}
	tail := clonedSequence.Objects[:cap(clonedSequence.Objects)][1].Value
	clonedTail, ok := tail.([]byte)
	if !ok {
		t.Fatalf("capacity-tail payload type = %T, want []byte", tail)
	}
	if &clonedTop[:cap(clonedTop)][0] != &clonedTail[:cap(clonedTail)][0] {
		t.Fatal("top-level and capacity-tail byte views lost shared cloned backing")
	}
	backing[1] = 99
	if clonedTop[0] != 8 || clonedTail[0] != 8 {
		t.Fatalf("capacity-tail payload aliases source: top=%v tail=%v", clonedTop, clonedTail)
	}
	clonedTail[1] = 77
	if clonedTop[1] != 77 {
		t.Fatalf("shared clone mutation not visible across capacity tail: top=%v tail=%v", clonedTop, clonedTail)
	}
}


func TestCloneTokenValueDiscoversAnyPayloadsInBinaryObjectCapacityTail(t *testing.T) {
	backing := []any{"zero", "one", "two", "three"}
	shared := backing[1:3]
	objects := make([]lexer.BinaryObject, 1, 2)
	objects[:cap(objects)][1] = lexer.BinaryObject{Type: 3, Value: shared}
	sequence := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: objects}
	cloned := cloneTokenValue([]any{shared, sequence}).([]any)
	clonedTop, ok := cloned[0].([]any)
	if !ok {
		t.Fatalf("top-level clone type = %T, want []any", cloned[0])
	}
	clonedSequence, ok := cloned[1].(*lexer.BinaryObjectSequence)
	if !ok {
		t.Fatalf("sequence clone type = %T, want *BinaryObjectSequence", cloned[1])
	}
	if len(clonedSequence.Objects) != 1 || cap(clonedSequence.Objects) != 2 {
		t.Fatalf("cloned object table len/cap = %d/%d, want 1/2", len(clonedSequence.Objects), cap(clonedSequence.Objects))
	}
	tail := clonedSequence.Objects[:cap(clonedSequence.Objects)][1].Value
	clonedTail, ok := tail.([]any)
	if !ok {
		t.Fatalf("capacity-tail payload type = %T, want []any", tail)
	}
	if &clonedTop[:cap(clonedTop)][0] != &clonedTail[:cap(clonedTail)][0] {
		t.Fatal("top-level and capacity-tail any views lost shared cloned backing")
	}
	backing[1] = "source changed"
	if clonedTop[0] != "one" || clonedTail[0] != "one" {
		t.Fatalf("capacity-tail payload aliases source: top=%#v tail=%#v", clonedTop, clonedTail)
	}
	clonedTail[1] = "clone changed"
	if clonedTop[1] != "clone changed" {
		t.Fatalf("shared clone mutation not visible across capacity tail: top=%#v tail=%#v", clonedTop, clonedTail)
	}
}


func TestParseBinaryObjectSequenceUsesDeclaredTopLevelCount(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Objects: []lexer.BinaryObject{
			{Type: 1, Value: int64(17)},
			{Type: 1, Value: int64(23)},
			{Type: 5, Value: "referenced-only"},
		},
	}
	tokens := []lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: seq},
		{Kind: lexer.EOF},
	}
	program, err := New(tokens).Parse()
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(program.Nodes) != 1 {
		t.Fatalf("top-level node count = %d, want 1", len(program.Nodes))
	}
	root := program.Nodes[0]
	if root.Kind != ArrayNode || len(root.Children) != 1 {
		t.Fatalf("BOS root = %#v, want one declared top-level child", root)
	}
	if got := root.Children[0].Token.Value; got != int64(17) {
		t.Fatalf("declared top-level value = %#v, want 17", got)
	}
	if root.Children[0].Token.Value == int64(23) || root.Children[0].Token.Value == "referenced-only" {
		t.Fatalf("object-table tail leaked into top-level AST: %#v", root.Children)
	}
}


func TestParseBinaryObjectSequenceValidatesOnlyMaterializedRecords(t *testing.T) {
	tests := []struct {
		name    string
		objects []lexer.BinaryObject
		wantErr bool
	}{
		{
			name: "unreferenced unsupported tail record is ignored",
			objects: []lexer.BinaryObject{
				{Type: 1, Value: int64(5)},
				{Type: 7},
			},
		},
		{
			name: "referenced unsupported tail record is rejected",
			objects: []lexer.BinaryObject{
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
				{Type: 7},
			},
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seq := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: tt.objects}
			program, err := New([]lexer.Token{
				{Kind: lexer.BinaryObjectSequence, Value: seq},
				{Kind: lexer.EOF},
			}).Parse()
			if tt.wantErr {
				if err == nil {
					t.Fatal("Parse() error = nil, want unsupported referenced object error")
				}
				if program != nil {
					t.Fatalf("Parse() program = %#v, want nil on referenced invalid record", program)
				}
				return
			}
			if err != nil {
				t.Fatalf("Parse() rejected unreferenced object-table tail: %v", err)
			}
			if len(program.Nodes) != 1 || len(program.Nodes[0].Children) != 1 {
				t.Fatalf("program shape = %#v, want one materialized top-level atom", program)
			}
			if got := program.Nodes[0].Children[0].Token.Value; got != int64(5) {
				t.Fatalf("top-level value = %#v, want 5", got)
			}
		})
	}
}

func TestParseBinaryObjectSequenceTopLevelArrayCanReferenceTailRecords(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 2}},
			{Type: 1, Value: int64(31)},
			{Type: 1, Value: int64(47)},
		},
	}
	program, err := New([]lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: seq},
		{Kind: lexer.EOF},
	}).Parse()
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(program.Nodes) != 1 {
		t.Fatalf("program node count = %d, want 1", len(program.Nodes))
	}
	root := program.Nodes[0]
	if root.Kind != ArrayNode || len(root.Children) != 1 {
		t.Fatalf("top-level BOS node = %#v, want one array-reference object", root)
	}
	array := root.Children[0]
	if array.Kind != ArrayNode || len(array.Children) != 2 {
		t.Fatalf("referenced array = %#v, want two children", array)
	}
	if got := []any{array.Children[0].Token.Value, array.Children[1].Token.Value}; got[0] != int64(31) || got[1] != int64(47) {
		t.Fatalf("referenced tail values = %#v, want [31 47]", got)
	}
}

// TestParseInternalNilParserReturnsSyntaxError covers the defensive nil
// receiver guard of the internal parse traversal independently of Parse.
func TestParseInternalNilParserReturnsSyntaxError(t *testing.T) {
	var parser *Parser
	program, err := parser.parse()
	if program != nil {
		t.Fatalf("parse() program = %#v, want nil", program)
	}
	syntaxErr, ok := err.(*SyntaxError)
	if !ok {
		t.Fatalf("parse() error = %#v, want *SyntaxError", err)
	}
	if syntaxErr.Message != "nil parser" {
		t.Fatalf("parse() error message = %q, want %q", syntaxErr.Message, "nil parser")
	}
	if syntaxErr.Position != (lexer.Position{}) {
		t.Fatalf("parse() error position = %+v, want zero position", syntaxErr.Position)
	}
}

// TestParseNilReceiverReturnsSyntaxError covers the public Parse nil-receiver guard.
func TestParseNilReceiverReturnsSyntaxError(t *testing.T) {
	var parser *Parser
	program, err := parser.Parse()
	if program != nil {
		t.Fatalf("Parse() program = %#v, want nil", program)
	}
	syntaxErr, ok := err.(*SyntaxError)
	if !ok {
		t.Fatalf("Parse() error = %#v, want *SyntaxError", err)
	}
	if syntaxErr.Message != "nil parser" {
		t.Fatalf("Parse() error message = %q, want %q", syntaxErr.Message, "nil parser")
	}
	if syntaxErr.Position != (lexer.Position{}) {
		t.Fatalf("Parse() error position = %+v, want zero position", syntaxErr.Position)
	}
}

func TestNewWithMaxDepthNonPositiveUsesDefaultLimit(t *testing.T) {
	// A non-positive explicit limit selects the documented default (256),
	// rather than disabling the nesting guard or rejecting all composites.
	makeNestedTokens := func(depth int) []lexer.Token {
		tokens := make([]lexer.Token, 0, depth*2+2)
		for i := 0; i < depth; i++ {
			tokens = append(tokens, lexer.Token{Kind: lexer.ArrayStart})
		}
		tokens = append(tokens, lexer.Token{Kind: lexer.Integer, Value: int64(1)})
		for i := 0; i < depth; i++ {
			tokens = append(tokens, lexer.Token{Kind: lexer.ArrayEnd})
		}
		return append(tokens, lexer.Token{Kind: lexer.EOF})
	}

	for _, limit := range []int{0, -1, -256} {
		t.Run(fmt.Sprintf("limit_%d", limit), func(t *testing.T) {
			if _, err := NewWithMaxDepth(makeNestedTokens(256), limit).Parse(); err != nil {
				t.Fatalf("256-level nesting should fit the default limit: %v", err)
			}
			_, err := NewWithMaxDepth(makeNestedTokens(257), limit).Parse()
			syntaxErr, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("257-level nesting error = %T %v, want *SyntaxError", err, err)
			}
			if syntaxErr.Message != "maximum composite nesting depth exceeded" {
				t.Fatalf("error message = %q, want maximum composite nesting depth exceeded", syntaxErr.Message)
			}
		})
	}
}

// TestCloneTokenValueWithoutSliceRegionRegistry exercises the defensive clone
// paths used when slice-region registries are not supplied by an internal
// caller. The cloned slices must still detach from caller-owned storage.
func TestCloneTokenValueWithoutSliceRegionRegistry(t *testing.T) {
	sequences := make(map[*lexer.BinaryObjectSequence]*lexer.BinaryObjectSequence)

	t.Run("interface slice", func(t *testing.T) {
		sourceBytes := []byte{1, 2, 3}
		source := []any{int64(7), sourceBytes}
		cloned := cloneTokenValueWithSeen(source, sequences, nil, nil, nil).([]any)
		if len(cloned) != len(source) || cloned[0] != int64(7) {
			t.Fatalf("cloned interface slice = %#v, want [7 byte-slice]", cloned)
		}
		clonedBytes, ok := cloned[1].([]byte)
		if !ok {
			t.Fatalf("nested clone type = %T, want []byte", cloned[1])
		}
		clonedBytes[0] = 9
		if sourceBytes[0] != 1 {
			t.Fatalf("nested byte clone aliases source: source=%v clone=%v", sourceBytes, clonedBytes)
		}
	})

	t.Run("byte slice", func(t *testing.T) {
		source := []byte{4, 5, 6}
		cloned := cloneTokenValueWithSeen(source, sequences, nil, nil, nil).([]byte)
		if len(cloned) != len(source) || cap(cloned) != cap(source) {
			t.Fatalf("cloned byte slice len/cap = %d/%d, want %d/%d", len(cloned), cap(cloned), len(source), cap(source))
		}
		cloned[0] = 8
		if source[0] != 4 {
			t.Fatalf("byte clone aliases source: source=%v clone=%v", source, cloned)
		}
	})

	t.Run("interface slice capacity tail", func(t *testing.T) {
		backing := make([]any, 3)
		backing[0] = int64(11)
		tailBytes := []byte{7, 8}
		backing[1] = tailBytes
		backing[2] = int64(13)
		source := backing[:1:3]
		cloned := cloneTokenValueWithSeen(source, sequences, nil, nil, nil).([]any)
		if len(cloned) != 1 || cap(cloned) != 3 {
			t.Fatalf("cloned interface slice len/cap = %d/%d, want 1/3", len(cloned), cap(cloned))
		}
		fullClone := cloned[:cap(cloned)]
		clonedTail, ok := fullClone[1].([]byte)
		if !ok {
			t.Fatalf("capacity-tail value type = %T, want []byte", fullClone[1])
		}
		clonedTail[0] = 99
		if tailBytes[0] != 7 {
			t.Fatalf("capacity-tail byte slice aliases source: source=%v clone=%v", tailBytes, clonedTail)
		}
		fullClone[2] = int64(17)
		if backing[2] != int64(13) {
			t.Fatalf("capacity-tail interface element aliases source: source=%#v clone=%#v", backing[2], fullClone[2])
		}
	})


	t.Run("binary sequence identity and capacity tail", func(t *testing.T) {
		backing := make([]lexer.BinaryObject, 1, 2)
		sequence := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: backing}
		tailBytes := []byte{21, 22}
		backing[0] = lexer.BinaryObject{Type: 5, Value: tailBytes, Length: 2}
		fullBacking := backing[:cap(backing)]
		fullBacking[1] = lexer.BinaryObject{Type: 3, Value: []any{sequence}}

		cloned, ok := cloneTokenValueWithSeen(sequence, sequences, nil, nil, nil).(*lexer.BinaryObjectSequence)
		if !ok || cloned == nil || cloned == sequence {
			t.Fatalf("sequence clone = %#v, want a distinct non-nil sequence", cloned)
		}
		if clonedAgain := cloneTokenValueWithSeen(sequence, sequences, nil, nil, nil); clonedAgain != cloned {
			t.Fatalf("repeated sequence clone = %#v, want shared clone %#v", clonedAgain, cloned)
		}
		if len(cloned.Objects) != 1 || cap(cloned.Objects) != 2 {
			t.Fatalf("cloned object slice len/cap = %d/%d, want 1/2", len(cloned.Objects), cap(cloned.Objects))
		}
		clonedObjects := cloned.Objects[:cap(cloned.Objects)]
		clonedTailBytes, ok := clonedObjects[0].Value.([]byte)
		if !ok {
			t.Fatalf("cloned object payload type = %T, want []byte", clonedObjects[0].Value)
		}
		clonedTailBytes[0] = 99
		if tailBytes[0] != 21 {
			t.Fatalf("cloned binary object payload aliases source: source=%v clone=%v", tailBytes, clonedTailBytes)
		}
		tailGraph, ok := clonedObjects[1].Value.([]any)
		if !ok || len(tailGraph) != 1 || tailGraph[0] != cloned {
			t.Fatalf("capacity-tail recursive sequence graph = %#v, want a back-reference to cloned sequence", clonedObjects[1].Value)
		}
	})

	t.Run("nil and zero-capacity payloads", func(t *testing.T) {
		var nilSequence *lexer.BinaryObjectSequence
		clonedSequence, ok := cloneTokenValueWithSeen(nilSequence, sequences, nil, nil, nil).(*lexer.BinaryObjectSequence)
		if !ok || clonedSequence != nil {
			t.Fatalf("nil sequence clone = %#v (%T), want typed nil sequence", clonedSequence, clonedSequence)
		}

		var nilAny []any
		clonedNilAny, ok := cloneTokenValueWithSeen(nilAny, sequences, nil, nil, nil).([]any)
		if !ok || clonedNilAny != nil {
			t.Fatalf("nil interface-slice clone = %#v (%T), want typed nil slice", clonedNilAny, clonedNilAny)
		}
		var nilBytes []byte
		clonedNilBytes, ok := cloneTokenValueWithSeen(nilBytes, sequences, nil, nil, nil).([]byte)
		if !ok || clonedNilBytes != nil {
			t.Fatalf("nil byte-slice clone = %#v (%T), want typed nil slice", clonedNilBytes, clonedNilBytes)
		}

		emptyAny := make([]any, 0)
		clonedEmptyAny, ok := cloneTokenValueWithSeen(emptyAny, sequences, nil, nil, nil).([]any)
		if !ok || clonedEmptyAny == nil || len(clonedEmptyAny) != 0 || cap(clonedEmptyAny) != 0 {
			t.Fatalf("zero-capacity interface-slice clone = %#v (%T), want non-nil empty slice", clonedEmptyAny, clonedEmptyAny)
		}
		emptyBytes := make([]byte, 0)
		clonedEmptyBytes, ok := cloneTokenValueWithSeen(emptyBytes, sequences, nil, nil, nil).([]byte)
		if !ok || clonedEmptyBytes == nil || len(clonedEmptyBytes) != 0 || cap(clonedEmptyBytes) != 0 {
			t.Fatalf("zero-capacity byte-slice clone = %#v (%T), want non-nil empty slice", clonedEmptyBytes, clonedEmptyBytes)
		}
	})

	t.Run("byte slice capacity tail", func(t *testing.T) {
		backing := []byte{4, 5, 6, 7}
		source := backing[:2:4]
		cloned := cloneTokenValueWithSeen(source, sequences, nil, nil, nil).([]byte)
		if len(cloned) != 2 || cap(cloned) != 4 {
			t.Fatalf("cloned byte slice len/cap = %d/%d, want 2/4", len(cloned), cap(cloned))
		}
		fullClone := cloned[:cap(cloned)]
		fullClone[3] = 8
		if backing[3] != 7 {
			t.Fatalf("capacity-tail byte aliases source: source=%v clone=%v", backing, fullClone)
		}
	})
}


func TestParseBinaryObjectSequencePreservesSourceSpanAcrossMaterializedGraph(t *testing.T) {
	start := lexer.Position{Offset: 17, Line: 3, Column: 5}
	end := lexer.Position{Offset: 29, Line: 3, Column: 17}
	seq := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Objects: []lexer.BinaryObject{
			{Type: 9, Executable: true, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
			{Type: 9, Executable: false, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
			{Type: 1, Value: int64(42)},
		},
	}
	program, err := New([]lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: seq, Start: start, End: end},
		{Kind: lexer.EOF, Start: end, End: end},
	}).Parse()
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(program.Nodes) != 1 || len(program.Nodes[0].Children) != 1 {
		t.Fatalf("program shape = %#v, want one root with one materialized object", program.Nodes)
	}
	outer := program.Nodes[0].Children[0]
	if outer.Kind != ArrayNode || !outer.Executable {
		t.Fatalf("outer materialized array = %#v, want executable ArrayNode", outer)
	}
	if len(outer.Children) != 1 {
		t.Fatalf("outer child count = %d, want 1", len(outer.Children))
	}
	inner := outer.Children[0]
	if inner.Kind != ArrayNode || inner.Executable {
		t.Fatalf("inner materialized array = %#v, want literal ArrayNode", inner)
	}
	if len(inner.Children) != 1 {
		t.Fatalf("inner child count = %d, want 1", len(inner.Children))
	}
	leaf := inner.Children[0]
	if leaf.Kind != AtomNode || leaf.Token.Kind != lexer.Integer || leaf.Token.Value != int64(42) {
		t.Fatalf("materialized leaf = %#v, want integer atom 42", leaf)
	}
	for path, node := range map[string]Node{
		"outer array": outer,
		"inner array": inner,
		"leaf atom":   leaf,
	} {
		if node.Token.Start != start || node.Token.End != end {
			t.Errorf("%s source span = [%+v, %+v), want [%+v, %+v)", path, node.Token.Start, node.Token.End, start, end)
		}
	}
}


func TestParseBinaryObjectSequencePreservesCursorOnMaterializationFailure(t *testing.T) {
	position := lexer.Position{Offset: 23, Line: 4, Column: 8}
	tests := []struct {
		name    string
		objects []lexer.BinaryObject
		count   int
	}{
		{
			name: "later top-level record is invalid",
			objects: []lexer.BinaryObject{
				{Type: 1, Value: int64(11)},
				{Type: 1, Value: "malformed"},
			},
			count: 2,
		},
		{
			name: "nested referenced record is invalid",
			objects: []lexer.BinaryObject{
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 2}},
				{Type: 1, Value: int64(17)},
				{Type: 4, Value: "not a boolean"},
			},
			count: 1,
		},
		{
			name: "later top-level array reference is invalid",
			objects: []lexer.BinaryObject{
				{Type: 1, Value: int64(19)},
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 3, Length: 1}},
			},
			count: 2,
		},
		{
			name: "array reference length metadata mismatches payload",
			objects: []lexer.BinaryObject{
				{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
				{Type: 1, Value: int64(23)},
			},
			count: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seq := &lexer.BinaryObjectSequence{TopLevelCount: tt.count, Objects: tt.objects}
			p := New([]lexer.Token{
				{Kind: lexer.BinaryObjectSequence, Value: seq, Start: position},
				{Kind: lexer.EOF},
			})
			node, err := p.parseObject()
			if err == nil {
				t.Fatalf("parseObject() node = %#v, want materialization error", node)
			}
			syntaxErr, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("parseObject() error = %T (%v), want *SyntaxError", err, err)
			}
			if syntaxErr.Position != position {
				t.Errorf("error position = %+v, want BOS start %+v", syntaxErr.Position, position)
			}
			if p.pos != 0 {
				t.Errorf("parser cursor after failed BOS materialization = %d, want unchanged 0", p.pos)
			}
		})
	}
}


func TestParseRejectsTokensAfterEOFAtEOFPosition(t *testing.T) {
	eofPosition := lexer.Position{Offset: 12, Line: 2, Column: 4}
	trailingPosition := lexer.Position{Offset: 13, Line: 2, Column: 5}
	p := New([]lexer.Token{
		{Kind: lexer.Integer, Value: int64(7)},
		{Kind: lexer.EOF, Start: eofPosition, End: eofPosition},
		{Kind: lexer.Integer, Value: int64(9), Start: trailingPosition, End: trailingPosition},
	})
	program, err := p.Parse()
	if program != nil {
		t.Fatalf("Parse() program = %#v, want nil when tokens follow EOF", program)
	}
	syntaxErr, ok := err.(*SyntaxError)
	if !ok {
		t.Fatalf("Parse() error = %T (%v), want *SyntaxError", err, err)
	}
	if syntaxErr.Message != "tokens found after EOF" {
		t.Errorf("error message = %q, want %q", syntaxErr.Message, "tokens found after EOF")
	}
	if syntaxErr.Position != eofPosition {
		t.Errorf("error position = %+v, want EOF position %+v", syntaxErr.Position, eofPosition)
	}
	if p.pos != 2 {
		t.Errorf("parser cursor after trailing-token error = %d, want 2 (immediately after EOF)", p.pos)
	}
	_, repeatedErr := p.Parse()
	if repeatedErr != err {
		t.Errorf("repeated Parse() error = %p, want cached error %p", repeatedErr, err)
	}
	if p.pos != 2 {
		t.Errorf("parser cursor after cached error = %d, want unchanged 2", p.pos)
	}
}


func TestNewDetachesTokenSliceAndTokenMetadata(t *testing.T) {
	valuePosition := lexer.Position{Offset: 3, Line: 1, Column: 4}
	eofPosition := lexer.Position{Offset: 4, Line: 1, Column: 5}
	tokens := []lexer.Token{
		{Kind: lexer.Integer, Text: "7", Value: int64(7), Start: valuePosition, End: eofPosition},
		{Kind: lexer.EOF, Start: eofPosition, End: eofPosition},
	}
	p := New(tokens)

	// Mutate the caller-owned token slice and the token structs themselves.
	tokens[0].Kind = lexer.Illegal
	tokens[0].Text = "corrupted"
	tokens[0].Value = "not an integer"
	tokens[0].Start = lexer.Position{Offset: 99, Line: 9, Column: 9}
	tokens[1] = lexer.Token{Kind: lexer.Integer, Value: int64(99)}
	tokens[0] = lexer.Token{Kind: lexer.Illegal}

	program, err := p.Parse()
	if err != nil {
		t.Fatalf("Parse() after caller token mutation = %v, want success from detached snapshot", err)
	}
	if len(program.Nodes) != 1 {
		t.Fatalf("node count = %d, want 1", len(program.Nodes))
	}
	node := program.Nodes[0]
	if node.Kind != AtomNode || node.Token.Kind != lexer.Integer || node.Token.Value != int64(7) {
		t.Fatalf("parsed node = %#v, want original integer token with value 7", node)
	}
	if node.Token.Text != "7" || node.Token.Start != valuePosition || node.Token.End != eofPosition {
		t.Errorf("parsed token metadata = text %q, start %+v, end %+v; want original metadata", node.Token.Text, node.Token.Start, node.Token.End)
	}
}


func TestParserCurrentAndEndPositionBoundaries(t *testing.T) {
	position := lexer.Position{Offset: 2, Line: 1, Column: 3}
	end := lexer.Position{Offset: 5, Line: 2, Column: 2}
	tokens := []lexer.Token{
		{Kind: lexer.Integer, Start: position, End: end},
		{Kind: lexer.EOF, Start: end, End: end},
	}
	tests := []struct {
		name string
		pos int
		want lexer.Position
		ok bool
	}{
		{name: "negative cursor", pos: -1, want: end},
		{name: "first token", pos: 0, want: position, ok: true},
		{name: "EOF token", pos: 1, want: end, ok: true},
		{name: "cursor at end", pos: 2, want: end},
		{name: "cursor beyond end", pos: 3, want: end},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := &Parser{tokens: tokens, pos: tt.pos}
			token, ok := p.current()
			if ok != tt.ok {
				t.Fatalf("current() ok = %t, want %t", ok, tt.ok)
			}
			if tt.ok && token.Start != tt.want {
				t.Errorf("current token start = %+v, want %+v", token.Start, tt.want)
			}
			if got := p.endPosition(); got != tt.want {
				t.Errorf("endPosition() = %+v, want %+v", got, tt.want)
			}
			if p.pos != tt.pos {
				t.Errorf("helpers changed cursor to %d, want %d", p.pos, tt.pos)
			}
		})
	}

	if token, ok := (*Parser)(nil).current(); ok || token != (lexer.Token{}) {
		t.Errorf("nil parser current() = (%#v, %t), want zero token and false", token, ok)
	}
	if got := (&Parser{}).endPosition(); got != (lexer.Position{}) {
		t.Errorf("empty parser endPosition() = %+v, want zero position", got)
	}
}


// TestPrepareTokenSliceClonesSkipsEmptyPayloadsAndTerminatesSequenceCycles
// exercises the graph-discovery guards before any mutable slice region exists.
func TestPrepareTokenSliceClonesSkipsEmptyPayloadsAndTerminatesSequenceCycles(t *testing.T) {
	var nilAny []any
	emptyAny := make([]any, 0)
	var nilBytes []byte
	emptyBytes := make([]byte, 0)
	var nilSequence *lexer.BinaryObjectSequence
	sequenceWithoutObjects := &lexer.BinaryObjectSequence{}
	cyclicSequence := &lexer.BinaryObjectSequence{}
	cyclicSequence.Objects = []lexer.BinaryObject{{Value: cyclicSequence}}

	tests := []struct {
		name               string
		values             []any
		wantObjectRegions int
	}{
		{
			name: "nil and zero-capacity payloads",
			values: []any{
				nilAny, emptyAny, nilBytes, emptyBytes, nilSequence,
				sequenceWithoutObjects,
			},
		},
		{
			name:               "self-referential binary sequence",
			values:             []any{cyclicSequence},
			wantObjectRegions: 1,
		},
		{
			name:   "empty root values",
			values: nil,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			anyRegions, byteRegions, objectRegions := prepareTokenSliceClones(tt.values)
			if len(anyRegions) != 0 {
				t.Errorf("any slice regions = %d, want 0", len(anyRegions))
			}
			if len(byteRegions) != 0 {
				t.Errorf("byte slice regions = %d, want 0", len(byteRegions))
			}
			if len(objectRegions) != tt.wantObjectRegions {
				t.Errorf("binary object slice regions = %d, want %d", len(objectRegions), tt.wantObjectRegions)
			}
		})
	}
}


// TestCloneTokenValuePreservesNonNilEmptyBinaryObjectTable verifies that an
// allocated but empty BOS object table remains distinct from a nil table.
func TestCloneTokenValuePreservesNonNilEmptyBinaryObjectTable(t *testing.T) {
	original := &lexer.BinaryObjectSequence{
		TopLevelCount: 0,
		Objects:       make([]lexer.BinaryObject, 0),
	}

	clonedValue := cloneTokenValue(original)
	cloned, ok := clonedValue.(*lexer.BinaryObjectSequence)
	if !ok || cloned == nil {
		t.Fatalf("cloneTokenValue() = %#v, want non-nil BinaryObjectSequence", clonedValue)
	}
	if cloned == original {
		t.Fatal("cloneTokenValue() returned the original sequence")
	}
	if cloned.Objects == nil {
		t.Fatal("cloned Objects is nil, want non-nil empty object table")
	}
	if len(cloned.Objects) != 0 || cap(cloned.Objects) != 0 {
		t.Fatalf("cloned Objects len/cap = %d/%d, want 0/0", len(cloned.Objects), cap(cloned.Objects))
	}
}


// TestCloneTokenValueDetachesZeroLengthBinaryObjectCapacityTail verifies that
// hidden capacity-tail records are cloned even when the visible Objects slice
// has length zero, including mutable payloads reachable only through that tail.
func TestCloneTokenValueDetachesZeroLengthBinaryObjectCapacityTail(t *testing.T) {
	payload := []byte("capacity-tail")
	objects := make([]lexer.BinaryObject, 0, 1)
	objects[:cap(objects)][0] = lexer.BinaryObject{Type: 5, Length: uint16(len(payload)), Value: payload}
	original := &lexer.BinaryObjectSequence{Objects: objects}

	clonedValue := cloneTokenValue(original)
	cloned, ok := clonedValue.(*lexer.BinaryObjectSequence)
	if !ok || cloned == nil {
		t.Fatalf("cloneTokenValue() = %#v, want non-nil BinaryObjectSequence", clonedValue)
	}
	if cloned.Objects == nil || len(cloned.Objects) != 0 || cap(cloned.Objects) != 1 {
		t.Fatalf("cloned Objects nil/len/cap = %t/%d/%d, want false/0/1",
			cloned.Objects == nil, len(cloned.Objects), cap(cloned.Objects))
	}

	originalTail := original.Objects[:cap(original.Objects)]
	clonedTail := cloned.Objects[:cap(cloned.Objects)]
	if &originalTail[0] == &clonedTail[0] {
		t.Fatal("cloned capacity-tail record shares storage with original")
	}
	originalPayload, ok := originalTail[0].Value.([]byte)
	if !ok {
		t.Fatalf("original capacity-tail payload = %T, want []byte", originalTail[0].Value)
	}
	clonedPayload, ok := clonedTail[0].Value.([]byte)
	if !ok {
		t.Fatalf("cloned capacity-tail payload = %T, want []byte", clonedTail[0].Value)
	}
	if &originalPayload[0] == &clonedPayload[0] {
		t.Fatal("cloned capacity-tail byte payload shares storage with original")
	}
	clonedPayload[0] = 'C'
	if originalPayload[0] != 'c' {
		t.Fatalf("mutating cloned tail payload changed original: %q", originalPayload)
	}
}


// TestCloneTokenValueDetachesEmptyBytePayloadInZeroLengthObjectTail verifies
// that a non-nil zero-length byte view retains and detaches its capacity
// backing when reachable only through an invisible BOS object-table tail.
func TestCloneTokenValueDetachesEmptyBytePayloadInZeroLengthObjectTail(t *testing.T) {
	backing := []byte("hidden-byte-tail")
	payload := backing[:0]
	objects := make([]lexer.BinaryObject, 0, 1)
	objects[:cap(objects)][0] = lexer.BinaryObject{Type: 5, Value: payload}
	original := &lexer.BinaryObjectSequence{Objects: objects}

	cloned := cloneTokenValue(original).(*lexer.BinaryObjectSequence)
	if cloned.Objects == nil || len(cloned.Objects) != 0 || cap(cloned.Objects) != 1 {
		t.Fatalf("cloned Objects nil/len/cap = %t/%d/%d, want false/0/1",
			cloned.Objects == nil, len(cloned.Objects), cap(cloned.Objects))
	}

	originalPayload := original.Objects[:cap(original.Objects)][0].Value.([]byte)
	clonedPayload := cloned.Objects[:cap(cloned.Objects)][0].Value.([]byte)
	if originalPayload == nil || clonedPayload == nil {
		t.Fatalf("payload nilness = original:%t cloned:%t, want both non-nil",
			originalPayload == nil, clonedPayload == nil)
	}
	if len(clonedPayload) != 0 || cap(clonedPayload) != len(backing) {
		t.Fatalf("cloned payload len/cap = %d/%d, want 0/%d",
			len(clonedPayload), cap(clonedPayload), len(backing))
	}
	originalFull := originalPayload[:cap(originalPayload)]
	clonedFull := clonedPayload[:cap(clonedPayload)]
	if &originalFull[0] == &clonedFull[0] {
		t.Fatal("empty cloned byte payload shares backing storage with original")
	}
	backing[0] = 'H'
	if clonedFull[0] != 'h' {
		t.Fatalf("mutating original hidden byte capacity changed clone: %q", clonedFull)
	}
	clonedFull[1] = 'C'
	if backing[1] != 'i' {
		t.Fatalf("mutating cloned hidden byte capacity changed original: %q", backing)
	}
}


// TestCloneTokenValuePreservesInteriorEmptyViews verifies that zero-length
// views with positive capacity retain their offset into a shared backing array
// even when discovered before the wider view that contains them.
func TestCloneTokenValuePreservesInteriorEmptyViews(t *testing.T) {
	t.Run("interface slice", func(t *testing.T) {
		backing := []any{"zero", "one", "two", "three", "four"}
		empty := backing[2:2]
		wide := backing[:4]
		cloned := cloneTokenValue([]any{empty, wide}).([]any)
		emptyClone := cloned[0].([]any)
		wideClone := cloned[1].([]any)

		if len(emptyClone) != 0 || cap(emptyClone) != 3 {
			t.Fatalf("empty clone len/cap = %d/%d, want 0/3", len(emptyClone), cap(emptyClone))
		}
		if &emptyClone[:cap(emptyClone)][0] != &wideClone[2] {
			t.Fatal("interior empty []any view lost its offset into the shared cloned backing")
		}
		emptyClone[:cap(emptyClone)][0] = "changed through empty view"
		if wideClone[2] != "changed through empty view" {
			t.Fatalf("write through resliced empty view not visible in wider view: %#v", wideClone)
		}
		backing[2] = "source mutation"
		if wideClone[2] != "changed through empty view" {
			t.Fatalf("interior empty []any clone aliases source: %#v", wideClone)
		}
	})

	t.Run("byte slice", func(t *testing.T) {
		backing := []byte("01234")
		empty := backing[2:2]
		wide := backing[:4]
		cloned := cloneTokenValue([]any{empty, wide}).([]any)
		emptyClone := cloned[0].([]byte)
		wideClone := cloned[1].([]byte)

		if len(emptyClone) != 0 || cap(emptyClone) != 3 {
			t.Fatalf("empty clone len/cap = %d/%d, want 0/3", len(emptyClone), cap(emptyClone))
		}
		if &emptyClone[:cap(emptyClone)][0] != &wideClone[2] {
			t.Fatal("interior empty []byte view lost its offset into the shared cloned backing")
		}
		emptyClone[:cap(emptyClone)][0] = 'X'
		if wideClone[2] != 'X' {
			t.Fatalf("write through resliced empty view not visible in wider view: %q", wideClone)
		}
		backing[2] = 'Y'
		if wideClone[2] != 'X' {
			t.Fatalf("interior empty []byte clone aliases source: %q", wideClone)
		}
	})
}


// TestCloneTokenValueMergesTransitiveOverlappingViews verifies that a chain of
// overlapping slice views is represented by one detached backing region even
// when each later view extends the region discovered by the previous view.

func TestCloneTokenValuePreservesAnySliceIdentityAcrossBinarySequence(t *testing.T) {
	backing := []any{int64(17), int64(29), int64(31)}
	shared := backing[:2]
	sequence := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Objects:       []lexer.BinaryObject{{Type: 1, Value: shared}},
	}
	payload := []any{shared, sequence}

	cloned := cloneTokenValue(payload).([]any)
	clonedTop, ok := cloned[0].([]any)
	if !ok {
		t.Fatalf("top-level cloned value type = %T, want []any", cloned[0])
	}
	clonedSequence, ok := cloned[1].(*lexer.BinaryObjectSequence)
	if !ok {
		t.Fatalf("cloned sequence type = %T, want *BinaryObjectSequence", cloned[1])
	}
	clonedNested, ok := clonedSequence.Objects[0].Value.([]any)
	if !ok {
		t.Fatalf("nested cloned value type = %T, want []any", clonedSequence.Objects[0].Value)
	}
	if len(clonedTop) != 2 || cap(clonedTop) != 3 ||
		len(clonedNested) != 2 || cap(clonedNested) != 3 {
		t.Fatalf("top/nested len-cap = %d/%d and %d/%d, want 2/3 for both",
			len(clonedTop), cap(clonedTop), len(clonedNested), cap(clonedNested))
	}
	if &clonedTop[0] != &clonedNested[0] {
		t.Fatal("[]any slice identity was not preserved across top-level and binary sequence payloads")
	}

	backing[0] = int64(99)
	if clonedTop[0] != int64(17) || clonedNested[0] != int64(17) {
		t.Fatalf("cloned payload aliases original backing: top=%#v nested=%#v", clonedTop, clonedNested)
	}
	clonedNested[1] = int64(88)
	if clonedTop[1] != int64(88) {
		t.Fatalf("cross-container cloned aliases diverged: top=%#v nested=%#v", clonedTop, clonedNested)
	}
	clonedTopFull := clonedTop[:cap(clonedTop)]
	clonedNestedFull := clonedNested[:cap(clonedNested)]
	clonedTopFull[2] = int64(55)
	if clonedNestedFull[2] != int64(55) {
		t.Fatalf("cross-container capacity-tail aliases diverged: top=%#v nested=%#v", clonedTopFull, clonedNestedFull)
	}
}

func TestNewPreservesSharedAnySliceIdentityAcrossBinarySequenceTokens(t *testing.T) {
	backing := []any{int64(13), int64(17), int64(19)}
	shared := backing[:2]
	sequence := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Objects:       []lexer.BinaryObject{{Type: 1, Value: shared}},
	}
	tokens := []lexer.Token{
		{Kind: lexer.String, Value: shared},
		{Kind: lexer.BinaryObjectSequence, Value: sequence},
	}

	parser := New(tokens)
	clonedTop, ok := parser.tokens[0].Value.([]any)
	if !ok {
		t.Fatalf("first token payload type = %T, want []any", parser.tokens[0].Value)
	}
	clonedSequence, ok := parser.tokens[1].Value.(*lexer.BinaryObjectSequence)
	if !ok {
		t.Fatalf("second token payload type = %T, want *BinaryObjectSequence", parser.tokens[1].Value)
	}
	clonedNested, ok := clonedSequence.Objects[0].Value.([]any)
	if !ok {
		t.Fatalf("nested object payload type = %T, want []any", clonedSequence.Objects[0].Value)
	}
	if len(clonedTop) != 2 || cap(clonedTop) != 3 ||
		len(clonedNested) != 2 || cap(clonedNested) != 3 {
		t.Fatalf("top/nested len-cap = %d/%d and %d/%d, want 2/3 for both",
			len(clonedTop), cap(clonedTop), len(clonedNested), cap(clonedNested))
	}
	if &clonedTop[0] != &clonedNested[0] {
		t.Fatal("New did not preserve []any backing identity across tokens and BOS payloads")
	}

	backing[0] = int64(99)
	if clonedTop[0] != int64(13) || clonedNested[0] != int64(13) {
		t.Fatalf("parser snapshot aliases caller backing: top=%#v nested=%#v", clonedTop, clonedNested)
	}
	clonedNested[1] = int64(23)
	if clonedTop[1] != int64(23) {
		t.Fatalf("cross-token shared clone diverged: top=%#v nested=%#v", clonedTop, clonedNested)
	}
	clonedTop[:cap(clonedTop)][2] = int64(29)
	if clonedNested[:cap(clonedNested)][2] != int64(29) {
		t.Fatal("cross-token capacity-tail alias was not preserved")
	}
}


// TestParseSourceEndToEnd covers the public source-to-program entry point,
// including empty input and both lexical and structural failure paths.
func TestParseSourceEndToEnd(t *testing.T) {
	t.Run("valid nested source", func(t *testing.T) {
		program, err := ParseSource([]byte("[1 /item { add }]"))
		if err != nil {
			t.Fatalf("ParseSource() error = %v", err)
		}
		if program == nil || len(program.Nodes) != 1 {
			t.Fatalf("program = %#v, want one top-level array", program)
		}
		array := program.Nodes[0]
		if array.Kind != ArrayNode || len(array.Children) != 3 {
			t.Fatalf("array node = %#v, want three children", array)
		}
		if array.Children[2].Kind != ProcedureNode {
			t.Fatalf("third child kind = %v, want ProcedureNode", array.Children[2].Kind)
		}
	})

	t.Run("empty source", func(t *testing.T) {
		program, err := ParseSource(nil)
		if err != nil {
			t.Fatalf("ParseSource(nil) error = %v", err)
		}
		if program == nil || len(program.Nodes) != 0 {
			t.Fatalf("empty program = %#v, want non-nil empty Program", program)
		}
	})

	t.Run("lexical error after valid top-level objects does not return a partial program", func(t *testing.T) {
		source := []byte("17 /name (unterminated")
		program, err := ParseSource(source)
		if program != nil {
			t.Fatalf("program = %#v, want nil when lexing fails after valid objects", program)
		}
		lexErr, ok := err.(*lexer.LexError)
		if !ok {
			t.Fatalf("error type = %T (%v), want *lexer.LexError", err, err)
		}
		wantPosition := (lexer.Position{Offset: 9, Line: 1, Column: 10})
		if lexErr.Position != wantPosition {
			t.Errorf("lexical error position = %+v, want %+v", lexErr.Position, wantPosition)
		}
		if lexErr.Message != "unterminated string" {
			t.Errorf("lexical error message = %q, want %q", lexErr.Message, "unterminated string")
		}
	})

	t.Run("lexical error is preserved", func(t *testing.T) {
		program, err := ParseSource([]byte("(unterminated"))
		if program != nil {
			t.Fatalf("program = %#v, want nil on lexical error", program)
		}
		lexErr, ok := err.(*lexer.LexError)
		if !ok {
			t.Fatalf("error type = %T (%v), want *lexer.LexError", err, err)
		}
		wantPosition := (lexer.Position{Offset: 0, Line: 1, Column: 1})
		if lexErr.Position != wantPosition {
			t.Errorf("lexical error position = %+v, want %+v", lexErr.Position, wantPosition)
		}
		if lexErr.Message != "unterminated string" {
			t.Errorf("lexical error message = %q, want %q", lexErr.Message, "unterminated string")
		}
	})

	t.Run("lexical error after CRLF comment preserves source position", func(t *testing.T) {
		source := []byte("% preface\r\n(unterminated")
		program, err := ParseSource(source)
		if program != nil {
			t.Fatalf("program = %#v, want nil on lexical error", program)
		}
		lexErr, ok := err.(*lexer.LexError)
		if !ok {
			t.Fatalf("error type = %T (%v), want *lexer.LexError", err, err)
		}
		wantPosition := (lexer.Position{Offset: 11, Line: 2, Column: 1})
		if lexErr.Position != wantPosition {
			t.Errorf("lexical error position = %+v, want %+v", lexErr.Position, wantPosition)
		}
		if lexErr.Message != "unterminated string" {
			t.Errorf("lexical error message = %q, want %q", lexErr.Message, "unterminated string")
		}
	})

	t.Run("unterminated dictionary reports EOF position", func(t *testing.T) {
		program, err := ParseSource([]byte("<< /key 1"))
		if program != nil {
			t.Fatalf("program = %#v, want nil on syntax error", program)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("error type = %T (%v), want *SyntaxError", err, err)
		}
		wantPosition := (lexer.Position{Offset: 9, Line: 1, Column: 10})
		if syntaxErr.Position != wantPosition {
			t.Errorf("syntax error position = %+v, want %+v", syntaxErr.Position, wantPosition)
		}
		if syntaxErr.Message != "unterminated dictionary; expected >>" {
			t.Errorf("syntax error message = %q, want %q", syntaxErr.Message, "unterminated dictionary; expected >>")
		}
	})

	t.Run("unterminated procedure reports EOF position", func(t *testing.T) {
		program, err := ParseSource([]byte("{ 1"))
		if program != nil {
			t.Fatalf("program = %#v, want nil on syntax error", program)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("error type = %T (%v), want *SyntaxError", err, err)
		}
		wantPosition := (lexer.Position{Offset: 3, Line: 1, Column: 4})
		if syntaxErr.Position != wantPosition {
			t.Errorf("syntax error position = %+v, want %+v", syntaxErr.Position, wantPosition)
		}
		if syntaxErr.Message != "unterminated composite; expected ProcedureEnd" {
			t.Errorf("syntax error message = %q, want %q", syntaxErr.Message, "unterminated composite; expected ProcedureEnd")
		}
	})

	t.Run("mixed composite delimiters preserve source positions", func(t *testing.T) {
		tests := []struct {
			name        string
			source      string
			position    lexer.Position
			wantMessage string
		}{
			{
				name:        "array closed by dictionary delimiter",
				source:      "[1 >>",
				position:    lexer.Position{Offset: 3, Line: 1, Column: 4},
				wantMessage: "mismatched closing delimiter >>",
			},
			{
				name:        "procedure closed by array delimiter",
				source:      "{ 1 ]",
				position:    lexer.Position{Offset: 4, Line: 1, Column: 5},
				wantMessage: "mismatched closing delimiter ]",
			},
			{
				name:        "dictionary closed by procedure delimiter",
				source:      "<< /key 1 }",
				position:    lexer.Position{Offset: 10, Line: 1, Column: 11},
				wantMessage: "mismatched closing delimiter }",
			},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				program, err := ParseSource([]byte(tt.source))
				if program != nil {
					t.Fatalf("program = %#v, want nil for mismatched delimiter", program)
				}
				syntaxErr, ok := err.(*SyntaxError)
				if !ok {
					t.Fatalf("error type = %T (%v), want *SyntaxError", err, err)
				}
				if syntaxErr.Position != tt.position {
					t.Errorf("syntax error position = %+v, want %+v", syntaxErr.Position, tt.position)
				}
				if syntaxErr.Message != tt.wantMessage {
					t.Errorf("syntax error message = %q, want %q", syntaxErr.Message, tt.wantMessage)
				}
			})
		}
	})

	t.Run("syntax error is preserved", func(t *testing.T) {
		program, err := ParseSource([]byte("[1"))
		if program != nil {
			t.Fatalf("program = %#v, want nil on syntax error", program)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("error type = %T (%v), want *SyntaxError", err, err)
		}
		wantPosition := (lexer.Position{Offset: 2, Line: 1, Column: 3})
		if syntaxErr.Position != wantPosition {
			t.Errorf("syntax error position = %+v, want %+v", syntaxErr.Position, wantPosition)
		}
		if syntaxErr.Message != "unterminated composite; expected ]" {
			t.Errorf("syntax error message = %q, want %q", syntaxErr.Message, "unterminated composite; expected ]")
		}
	})
}


// TestParseSourceWithSystemNameResolverPreservesNameAttributes verifies that
// the public source-to-AST entry point carries resolved binary system names
// through lexical decoding without losing literal/executable semantics.
func TestParseSourceWithSystemNameResolverPreservesNameAttributes(t *testing.T) {
	resolver := lexer.SystemNameResolverFunc(func(index uint32) (string, bool) {
		switch index {
		case 0:
			return "add", true
		case 1:
			return "currentfile", true
		default:
			return "", false
		}
	})

	program, err := ParseSourceWithSystemNameResolver([]byte{145, 0, 146, 1}, resolver)
	if err != nil {
		t.Fatalf("ParseSourceWithSystemNameResolver() error = %v", err)
	}
	if program == nil || len(program.Nodes) != 2 {
		t.Fatalf("program = %#v, want two resolved name nodes", program)
	}

	literal, executable := program.Nodes[0], program.Nodes[1]
	if literal.Kind != AtomNode || literal.Token.Kind != lexer.LiteralName ||
		literal.Token.Value != "add" || literal.Executable {
		t.Errorf("literal system name = %#v, want literal /add", literal)
	}
	if executable.Kind != AtomNode || executable.Token.Kind != lexer.Name ||
		executable.Token.Value != "currentfile" || !executable.Executable {
		t.Errorf("executable system name = %#v, want executable currentfile", executable)
	}
}

// TestParseDictionaryFailuresRestoreCursorAndDepth verifies that dictionary
// parsing is transactional even when a nested object parser has already moved
// the cursor before failing.
func TestParseDictionaryFailuresRestoreCursorAndDepth(t *testing.T) {
	tests := []struct {
		name   string
		tokens []lexer.Token
	}{
		{
			name: "mismatched closer",
			tokens: []lexer.Token{
				{Kind: lexer.DictionaryStart, Start: lexer.Position{Offset: 0, Line: 1, Column: 1}},
				{Kind: lexer.ArrayEnd, Start: lexer.Position{Offset: 2, Line: 1, Column: 3}},
				{Kind: lexer.EOF, Start: lexer.Position{Offset: 3, Line: 1, Column: 4}},
			},
		},
		{
			name: "nested unterminated array",
			tokens: []lexer.Token{
				{Kind: lexer.DictionaryStart, Start: lexer.Position{Offset: 0, Line: 1, Column: 1}},
				{Kind: lexer.ArrayStart, Start: lexer.Position{Offset: 2, Line: 1, Column: 3}},
				{Kind: lexer.Integer, Value: int64(1), Start: lexer.Position{Offset: 3, Line: 1, Column: 4}},
				{Kind: lexer.EOF, Start: lexer.Position{Offset: 4, Line: 1, Column: 5}},
			},
		},
		{
			name: "invalid binary object nested in dictionary",
			tokens: []lexer.Token{
				{Kind: lexer.DictionaryStart, Start: lexer.Position{Offset: 0, Line: 1, Column: 1}},
				{Kind: lexer.BinaryObjectSequence, Value: &lexer.BinaryObjectSequence{
					TopLevelCount: 1,
					Objects:       []lexer.BinaryObject{{Type: 1, Value: "invalid integer"}},
				}, Start: lexer.Position{Offset: 2, Line: 1, Column: 3}},
				{Kind: lexer.EOF, Start: lexer.Position{Offset: 3, Line: 1, Column: 4}},
			},
		},
		{
			name: "invalid homogeneous array nested in dictionary",
			tokens: []lexer.Token{
				{Kind: lexer.DictionaryStart, Start: lexer.Position{Offset: 0, Line: 1, Column: 1}},
				{Kind: lexer.HomogeneousNumberArray, Value: []any{int64(1), "invalid"}, Start: lexer.Position{Offset: 2, Line: 1, Column: 3}},
				{Kind: lexer.EOF, Start: lexer.Position{Offset: 3, Line: 1, Column: 4}},
			},
		},
		{
			name: "missing EOF inside dictionary",
			tokens: []lexer.Token{
				{Kind: lexer.DictionaryStart, Start: lexer.Position{Offset: 0, Line: 1, Column: 1}},
				{Kind: lexer.Integer, Value: int64(9), Start: lexer.Position{Offset: 2, Line: 1, Column: 3}},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := New(tt.tokens)
			p.depth = 2
			startPosition := p.pos
			startDepth := p.depth

			_, err := p.parseDictionary()
			if _, ok := err.(*SyntaxError); !ok {
				t.Fatalf("parseDictionary() error = %T (%v), want *SyntaxError", err, err)
			}
			if p.pos != startPosition {
				t.Fatalf("parser cursor after failure = %d, want entry cursor %d", p.pos, startPosition)
			}
			if p.depth != startDepth {
				t.Fatalf("parser depth after failure = %d, want entry depth %d", p.depth, startDepth)
			}
		})
	}
}



// TestParseSourceWithSystemNameResolverPreservesUnresolvedBOSNames verifies
// that a resolver miss keeps the original BOS system-name reference instead
// of replacing it with an empty or partially resolved name.
func TestParseSourceWithSystemNameResolverPreservesUnresolvedBOSNames(t *testing.T) {
	record := func(objectType byte, executable bool, index byte) []byte {
		first := objectType
		if executable {
			first |= 0x80
		}
		return []byte{first, 0, 0xff, 0xff, 0, 0, 0, index}
	}
	payload := append(record(3, true, 7), record(6, true, 8)...)
	source := append([]byte{128, 2, 0, 20}, payload...)
	resolver := lexer.SystemNameResolverFunc(func(uint32) (string, bool) {
		return "", false
	})

	program, err := ParseSourceWithSystemNameResolver(source, resolver)
	if err != nil {
		t.Fatalf("ParseSourceWithSystemNameResolver() error = %v", err)
	}
	if program == nil || len(program.Nodes) != 1 || len(program.Nodes[0].Children) != 2 {
		t.Fatalf("program = %#v, want one BOS array with two unresolved names", program)
	}

	ordinary := program.Nodes[0].Children[0]
	encoded, ok := ordinary.Token.Value.(lexer.EncodedSystemName)
	if !ok {
		t.Fatalf("ordinary name payload = %#v (%T), want EncodedSystemName", ordinary.Token.Value, ordinary.Token.Value)
	}
	if ordinary.Token.Kind != lexer.EncodedName || encoded.Index != 7 || encoded.Literal || !ordinary.Executable {
		t.Errorf("unresolved ordinary name = %#v, encoded=%#v; want executable encoded index 7", ordinary, encoded)
	}

	immediate := program.Nodes[0].Children[1]
	immediateEncoded, ok := immediate.Token.Value.(lexer.EncodedSystemName)
	if !ok {
		t.Fatalf("immediately evaluated name payload = %#v (%T), want EncodedSystemName", immediate.Token.Value, immediate.Token.Value)
	}
	if immediate.Token.Kind != lexer.ImmediatelyEvaluatedName || immediateEncoded.Index != 8 || immediate.Executable {
		t.Errorf("unresolved immediately evaluated name = %#v, encoded=%#v; want non-executable immediate name index 8", immediate, immediateEncoded)
	}
}


// TestBinaryObjectNodeRejectsInvalidMetadata keeps each BOS record's
// length/scale validation branch covered in the Parser module test file.
func TestBinaryObjectNodeRejectsInvalidMetadata(t *testing.T) {
	position := lexer.Position{Offset: 12, Line: 3, Column: 5}
	tests := []struct {
		name string
		object lexer.BinaryObject
		want string
	}{
		{"null length", lexer.BinaryObject{Type: 0, Length: 1}, "binary object type 0 has invalid length metadata"},
		{"null payload", lexer.BinaryObject{Type: 0, Value: int64(1)}, "binary object type 0 has invalid payload"},
		{"mark length", lexer.BinaryObject{Type: 10, Length: 1}, "binary object type 10 has invalid length metadata"},
		{"mark payload", lexer.BinaryObject{Type: 10, Value: int64(1)}, "binary object type 10 has invalid payload"},
		{"integer length", lexer.BinaryObject{Type: 1, Length: 1, Value: int64(1)}, "binary integer object has invalid length metadata"},
		{"real scale", lexer.BinaryObject{Type: 2, Length: 32, Value: float64(1)}, "binary real object has invalid fixed-point scale metadata"},
		{"name string length", lexer.BinaryObject{Type: 3, Length: 2, Value: "x"}, "binary name object type 3 has inconsistent length metadata"},
		{"name encoded sentinel", lexer.BinaryObject{Type: 3, Length: 1, Value: lexer.EncodedSystemName{Index: 1}}, "binary name object type 3 has invalid system-name metadata"},
		{"immediate name string length", lexer.BinaryObject{Type: 6, Length: 2, Value: "x"}, "binary name object type 6 has inconsistent length metadata"},
		{"immediate name encoded sentinel", lexer.BinaryObject{Type: 6, Length: 1, Value: lexer.EncodedSystemName{Index: 1}}, "binary name object type 6 has invalid system-name metadata"},
		{"boolean length", lexer.BinaryObject{Type: 4, Length: 1, Value: true}, "binary boolean object has invalid length metadata"},
		{"string length", lexer.BinaryObject{Type: 5, Length: 2, Value: "x"}, "binary string object has inconsistent length metadata"},
		{"array reference length", lexer.BinaryObject{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 0, Length: 1}}, "binary array reference length metadata does not match payload"},
		{"unsupported type", lexer.BinaryObject{Type: 7}, "unsupported binary object type 7"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seq := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: []lexer.BinaryObject{tt.object}}
			_, err := binaryObjectNode(seq, 0, nil, 1, position, position, 8)
			syntaxErr, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("error = %#v, want *SyntaxError", err)
			}
			if syntaxErr.Position != position {
				t.Errorf("position = %+v, want %+v", syntaxErr.Position, position)
			}
			if syntaxErr.Message != tt.want {
				t.Errorf("message = %q, want %q", syntaxErr.Message, tt.want)
			}
		})
	}
}


// TestBinaryObjectNodeAcceptsBoundaryMetadata covers valid edge metadata that
// must not be confused with malformed BOS records: maximum real scale and the
// system-name sentinel on both name object encodings.
func TestBinaryObjectNodeAcceptsBoundaryMetadata(t *testing.T) {
	position := lexer.Position{Offset: 23, Line: 4, Column: 6}
	seq := &lexer.BinaryObjectSequence{
		Objects: []lexer.BinaryObject{
			{Type: 2, Length: 31, Value: float64(1.5)},
			{Type: 3, Length: ^uint16(0), Executable: true, Value: "resolvedName"},
			{Type: 6, Length: ^uint16(0), Executable: true, Value: "resolvedImmediateName"},
			{Type: 3, Length: ^uint16(0), Value: lexer.EncodedSystemName{Index: 7, Literal: true}},
			{Type: 3, Length: ^uint16(0), Value: lexer.EncodedSystemName{Index: 8}},
			{Type: 6, Length: ^uint16(0), Value: lexer.EncodedSystemName{Index: 9}},
		},
	}
	wantKinds := []lexer.Kind{
		lexer.Real,
		lexer.Name,
		lexer.ImmediatelyEvaluatedName,
		lexer.EncodedName,
		lexer.EncodedName,
		lexer.EncodedName,
	}
	for i, wantKind := range wantKinds {
		t.Run(fmt.Sprintf("record-%d", i), func(t *testing.T) {
			node, err := binaryObjectNode(seq, i, nil, 1, position, position, 8)
			if err != nil {
				t.Fatalf("valid boundary metadata rejected: %v", err)
			}
			if node.Token.Kind != wantKind {
				t.Errorf("token kind = %s, want %s", node.Token.Kind, wantKind)
			}
			if node.Token.Start != position || node.Token.End != position {
				t.Errorf("token positions = (%+v, %+v), want (%+v, %+v)", node.Token.Start, node.Token.End, position, position)
			}
			if i == 1 && !node.Executable {
				t.Error("resolved executable name lost executable attribute")
			}
			if i >= 3 && i <= 4 {
				encoded := node.Token.Value.(lexer.EncodedSystemName)
				if node.Executable == encoded.Literal {
					t.Errorf("encoded name executable = %v for literal=%v", node.Executable, encoded.Literal)
				}
			}
			if i == 5 && node.Executable {
				t.Error("immediately evaluated encoded name must ignore executable attribute")
			}
		})
	}
}


// TestParseHomogeneousNumberArrayRejectsMalformedPayloads covers the parser
// boundary for homogeneous-array tokens supplied by the binary decoder.
func TestParseHomogeneousNumberArrayRejectsMalformedPayloads(t *testing.T) {
	position := lexer.Position{Offset: 17, Line: 3, Column: 8}
	tests := []struct {
		name        string
		value       any
		wantMessage string
	}{
		{name: "nil payload", value: nil, wantMessage: "invalid homogeneous number array payload"},
		{name: "wrong payload type", value: []int64{1, 2}, wantMessage: "invalid homogeneous number array payload"},
		{name: "string element", value: []any{int64(1), "2"}, wantMessage: "invalid homogeneous number array element"},
		{name: "boolean element", value: []any{true}, wantMessage: "invalid homogeneous number array element"},
		{name: "nil element", value: []any{nil}, wantMessage: "invalid homogeneous number array element"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := []lexer.Token{
				{Kind: lexer.HomogeneousNumberArray, Value: tt.value, Start: position, End: position},
				{Kind: lexer.EOF},
			}
			program, err := New(tokens).Parse()
			if program != nil {
				t.Fatalf("program = %#v, want nil", program)
			}
			syntaxErr, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("error = %#v, want *SyntaxError", err)
			}
			if syntaxErr.Position != position {
				t.Errorf("position = %+v, want %+v", syntaxErr.Position, position)
			}
			if syntaxErr.Message != tt.wantMessage {
				t.Errorf("message = %q, want %q", syntaxErr.Message, tt.wantMessage)
			}
		})
	}
}

// TestParseHomogeneousNumberArrayEmptyAndDepthBoundary protects the empty
// valid representation and the composite-depth guard for this token kind.
func TestParseHomogeneousNumberArrayEmptyAndDepthBoundary(t *testing.T) {
	position := lexer.Position{Offset: 5, Line: 1, Column: 6}
	tokens := []lexer.Token{
		{Kind: lexer.HomogeneousNumberArray, Value: []any{}, Start: position, End: position},
		{Kind: lexer.EOF},
	}
	program, err := New(tokens).Parse()
	if err != nil {
		t.Fatalf("empty homogeneous number array should parse: %v", err)
	}
	if len(program.Nodes) != 1 || program.Nodes[0].Kind != ArrayNode || len(program.Nodes[0].Children) != 0 {
		t.Fatalf("empty homogeneous array AST = %#v", program.Nodes)
	}

	p := NewWithMaxDepth(tokens, 1)
	p.depth = 1
	_, err = p.parseObject()
	syntaxErr, ok := err.(*SyntaxError)
	if !ok || syntaxErr.Message != "maximum composite nesting depth exceeded" {
		t.Fatalf("depth-limit error = %#v, want maximum composite nesting depth exceeded", err)
	}
	if syntaxErr.Position != position {
		t.Errorf("depth-limit position = %+v, want %+v", syntaxErr.Position, position)
	}
}


// TestParseHomogeneousNumberArrayDepthAcrossNestedASCIIComposites verifies
// that homogeneous arrays consume one composite level at every ASCII depth.
func TestParseHomogeneousNumberArrayDepthAcrossNestedASCIIComposites(t *testing.T) {
	position := lexer.Position{Offset: 11, Line: 2, Column: 4}
	makeHomogeneous := func() lexer.Token {
		return lexer.Token{
			Kind:  lexer.HomogeneousNumberArray,
			Value: []any{int64(23), float64(2.5)},
			Start: position,
			End:   position,
		}
	}
	tests := []struct {
		name      string
		asciiDepth int
		limit     int
		wantError bool
	}{
		{name: "one ASCII level below boundary", asciiDepth: 1, limit: 1, wantError: true},
		{name: "one ASCII level at boundary", asciiDepth: 1, limit: 2},
		{name: "two ASCII levels below boundary", asciiDepth: 2, limit: 2, wantError: true},
		{name: "two ASCII levels at boundary", asciiDepth: 2, limit: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := make([]lexer.Token, 0, tt.asciiDepth*2+2)
			for i := 0; i < tt.asciiDepth; i++ {
				tokens = append(tokens, lexer.Token{Kind: lexer.ArrayStart})
			}
			tokens = append(tokens, makeHomogeneous())
			for i := 0; i < tt.asciiDepth; i++ {
				tokens = append(tokens, lexer.Token{Kind: lexer.ArrayEnd})
			}
			tokens = append(tokens, lexer.Token{Kind: lexer.EOF})
			p := NewWithMaxDepth(tokens, tt.limit)
			program, err := p.Parse()
			if (err != nil) != tt.wantError {
				t.Fatalf("Parse() error = %v, wantError %v", err, tt.wantError)
			}
			if tt.wantError {
				syntaxErr, ok := err.(*SyntaxError)
				if !ok {
					t.Fatalf("error = %T (%v), want *SyntaxError", err, err)
				}
				if syntaxErr.Position != position {
					t.Errorf("depth error position = %+v, want homogeneous-array start %+v", syntaxErr.Position, position)
				}
				if p.depth != 0 {
					t.Errorf("depth after failed Parse() = %d, want 0", p.depth)
				}
				return
			}
			if program == nil || len(program.Nodes) != 1 {
				t.Fatalf("program = %#v, want one top-level composite", program)
			}
			node := program.Nodes[0]
			for i := 0; i < tt.asciiDepth; i++ {
				if node.Kind != ArrayNode || len(node.Children) != 1 {
					t.Fatalf("ASCII level %d = %#v, want one child", i, node)
				}
				node = node.Children[0]
			}
			if node.Kind != ArrayNode || len(node.Children) != 2 {
				t.Fatalf("homogeneous array = %#v, want two numeric children", node)
			}
			if node.Children[0].Token.Kind != lexer.Integer || node.Children[0].Token.Value != int64(23) ||
				node.Children[1].Token.Kind != lexer.Real || node.Children[1].Token.Value != float64(2.5) {
				t.Errorf("homogeneous children = %#v, want integer 23 and real 2.5", node.Children)
			}
			if p.depth != 0 {
				t.Errorf("depth after successful Parse() = %d, want 0", p.depth)
			}
		})
	}
}

// TestParseMixedBinaryArraySiblingsCommitCursor verifies that homogeneous
// arrays and BOS sequences can be interleaved as siblings in one ASCII array.
func TestParseMixedBinaryArraySiblingsCommitCursor(t *testing.T) {
	position := lexer.Position{Offset: 19, Line: 3, Column: 2}
	bos := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Objects:       []lexer.BinaryObject{{Type: 1, Value: int64(31)}},
	}
	tokens := []lexer.Token{
		{Kind: lexer.ArrayStart},
		{Kind: lexer.HomogeneousNumberArray, Value: []any{int64(11)}, Start: position, End: position},
		{Kind: lexer.BinaryObjectSequence, Value: bos, Start: position, End: position},
		{Kind: lexer.HomogeneousNumberArray, Value: []any{float64(4.5)}, Start: position, End: position},
		{Kind: lexer.ArrayEnd},
		{Kind: lexer.EOF},
	}
	p := NewWithMaxDepth(tokens, 4)
	program, err := p.Parse()
	if err != nil {
		t.Fatalf("Parse() mixed binary siblings: %v", err)
	}
	if len(program.Nodes) != 1 || len(program.Nodes[0].Children) != 3 {
		t.Fatalf("mixed sibling AST = %#v, want three children", program.Nodes)
	}
	children := program.Nodes[0].Children
	if children[0].Kind != ArrayNode || len(children[0].Children) != 1 ||
		children[0].Children[0].Token.Value != int64(11) {
		t.Errorf("first homogeneous child = %#v", children[0])
	}
	if children[1].Kind != ArrayNode || len(children[1].Children) != 1 ||
		children[1].Children[0].Token.Value != int64(31) {
		t.Errorf("middle BOS child = %#v", children[1])
	}
	if children[2].Kind != ArrayNode || len(children[2].Children) != 1 ||
		children[2].Children[0].Token.Value != float64(4.5) {
		t.Errorf("last homogeneous child = %#v", children[2])
	}
	if p.pos != len(tokens) {
		t.Errorf("cursor after Parse() = %d, want %d", p.pos, len(tokens))
	}
	if p.depth != 0 {
		t.Errorf("depth after Parse() = %d, want 0", p.depth)
	}
}

// TestParseObjectBinaryPayloadFailuresPreserveCursor verifies that malformed
// binary-backed tokens never consume the token before returning an error.
func TestParseObjectBinaryPayloadFailuresPreserveCursor(t *testing.T) {
	position := lexer.Position{Offset: 29, Line: 5, Column: 7}
	tests := []struct {
		name  string
		token lexer.Token
	}{
		{
			name:  "nil binary sequence",
			token: lexer.Token{Kind: lexer.BinaryObjectSequence, Value: (*lexer.BinaryObjectSequence)(nil), Start: position},
		},
		{
			name: "invalid referenced BOS object",
			token: lexer.Token{
				Kind: lexer.BinaryObjectSequence,
				Value: &lexer.BinaryObjectSequence{
					TopLevelCount: 1,
					Objects:       []lexer.BinaryObject{{Type: 7}},
				},
				Start: position,
			},
		},
		{
			name:  "invalid homogeneous payload",
			token: lexer.Token{Kind: lexer.HomogeneousNumberArray, Value: []int64{1}, Start: position},
		},
		{
			name:  "invalid homogeneous element",
			token: lexer.Token{Kind: lexer.HomogeneousNumberArray, Value: []any{int64(1), "bad"}, Start: position},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := New([]lexer.Token{tt.token, {Kind: lexer.EOF}})
			_, firstErr := p.parseObject()
			if firstErr == nil {
				t.Fatal("parseObject() error = nil, want malformed binary payload error")
			}
			if p.pos != 0 {
				t.Fatalf("cursor after failed parseObject = %d, want 0", p.pos)
			}
			_, secondErr := p.parseObject()
			if secondErr == nil || secondErr.Error() != firstErr.Error() {
				t.Fatalf("repeated parseObject error = %v, want stable error %v", secondErr, firstErr)
			}
			if p.pos != 0 {
				t.Errorf("cursor after repeated failure = %d, want 0", p.pos)
			}
		})
	}
}

// TestParseObjectBinaryPayloadSuccessConsumesExactlyOneToken protects the
// successful cursor contract for the two binary-backed array token kinds.
func TestParseObjectBinaryPayloadSuccessConsumesExactlyOneToken(t *testing.T) {
	tests := []struct {
		name  string
		token lexer.Token
	}{
		{
			name: "binary object sequence",
			token: lexer.Token{
				Kind: lexer.BinaryObjectSequence,
				Value: &lexer.BinaryObjectSequence{
					TopLevelCount: 1,
					Objects:       []lexer.BinaryObject{{Type: 1, Value: int64(7)}},
				},
			},
		},
		{
			name:  "homogeneous number array",
			token: lexer.Token{Kind: lexer.HomogeneousNumberArray, Value: []any{int64(7), float64(1.5)}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := New([]lexer.Token{tt.token, {Kind: lexer.EOF}})
			node, err := p.parseObject()
			if err != nil {
				t.Fatalf("parseObject() error = %v", err)
			}
			if node.Kind != ArrayNode {
				t.Errorf("node kind = %v, want ArrayNode", node.Kind)
			}
			if p.pos != 1 {
				t.Fatalf("cursor after successful parseObject = %d, want 1", p.pos)
			}
			if tok, ok := p.current(); !ok || tok.Kind != lexer.EOF {
				t.Errorf("current token after parse = %#v, ok=%v; want EOF", tok, ok)
			}
		})
	}
}


// TestNewDetachesBinarySequenceObjectGraphBeforeParse verifies that New takes
// a deep snapshot of BOS metadata, object-table storage, and array references.
func TestNewDetachesBinarySequenceObjectGraphBeforeParse(t *testing.T) {
	objects := []lexer.BinaryObject{
		{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
		{Type: 1, Value: int64(17)},
	}
	sequence := &lexer.BinaryObjectSequence{
		TokenType:     129,
		Tag:           7,
		TopLevelCount: 1,
		Executable:    true,
		TotalSize:     24,
		Objects:       objects,
	}
	p := New([]lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: sequence},
		{Kind: lexer.EOF},
	})

	// Mutate both the sequence header and the original object-table backing
	// storage after construction. Parsing must continue from the snapshot.
	sequence.TokenType = 0
	sequence.Tag = 0
	sequence.TopLevelCount = 0
	sequence.Executable = false
	sequence.TotalSize = 0
	objects[0] = lexer.BinaryObject{Type: 7}
	objects[1] = lexer.BinaryObject{Type: 4, Value: false}

	program, err := p.Parse()
	if err != nil {
		t.Fatalf("Parse() after caller mutation = %v, want successful snapshot parse", err)
	}
	if len(program.Nodes) != 1 {
		t.Fatalf("top-level node count = %d, want 1", len(program.Nodes))
	}
	root := program.Nodes[0]
	if root.Kind != ArrayNode || len(root.Children) != 1 {
		t.Fatalf("root = %#v, want one top-level array child", root)
	}
	nested := root.Children[0]
	if nested.Kind != ArrayNode || len(nested.Children) != 1 {
		t.Fatalf("nested reference = %#v, want one-element array", nested)
	}
	leaf := nested.Children[0]
	if leaf.Kind != AtomNode || leaf.Token.Kind != lexer.Integer || leaf.Token.Value != int64(17) {
		t.Fatalf("nested referenced leaf = %#v, want integer 17 from construction-time snapshot", leaf)
	}

	clonedSequence, ok := root.Token.Value.(*lexer.BinaryObjectSequence)
	if !ok || clonedSequence == nil {
		t.Fatalf("root token payload = %#v, want cloned BOS pointer", root.Token.Value)
	}
	if clonedSequence == sequence {
		t.Fatal("AST root token retained caller-owned BOS pointer")
	}
	if clonedSequence.TokenType != 129 || clonedSequence.Tag != 7 ||
		clonedSequence.TopLevelCount != 1 || !clonedSequence.Executable ||
		clonedSequence.TotalSize != 24 {
		t.Fatalf("AST root BOS metadata = %+v, want construction-time metadata", clonedSequence)
	}
	if clonedSequence.Objects[0].Type != 9 ||
		clonedSequence.Objects[0].Value != (lexer.BinaryArrayReference{Offset: 1, Length: 1}) ||
		clonedSequence.Objects[1].Type != 1 ||
		clonedSequence.Objects[1].Value != int64(17) {
		t.Fatalf("AST root BOS object table = %#v, want original object graph", clonedSequence.Objects)
	}
}

// TestParseCompositeKindsHonorExactDepthBoundaries keeps the three ASCII
// composite entry paths aligned on the same depth budget. Binary composite
// kinds are covered separately because their sequence wrapper has distinct
// depth accounting.
func TestParseCompositeKindsHonorExactDepthBoundaries(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		maxDepth   int
		wantRoot   NodeKind
		wantError  bool
		errorToken int
	}{
		{name: "array at depth one", source: "[1]", maxDepth: 1, wantRoot: ArrayNode},
		{name: "procedure at depth one", source: "{1}", maxDepth: 1, wantRoot: ProcedureNode},
		{name: "dictionary at depth one", source: "<< 1 >>", maxDepth: 1, wantRoot: DictionaryNode},
		{name: "array procedure dictionary rejects depth two", source: "[{<< 1 >>}]", maxDepth: 2, wantRoot: ArrayNode, wantError: true, errorToken: 2},
		{name: "array procedure dictionary accepts depth three", source: "[{<< 1 >>}]", maxDepth: 3, wantRoot: ArrayNode},
		{name: "dictionary procedure array rejects depth two", source: "<< { [1] } >>", maxDepth: 2, wantRoot: DictionaryNode, wantError: true, errorToken: 2},
		{name: "dictionary procedure array accepts depth three", source: "<< { [1] } >>", maxDepth: 3, wantRoot: DictionaryNode},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := lexer.New([]byte(tt.source)).All()
			if err != nil {
				t.Fatalf("lex source: %v", err)
			}
			p := NewWithMaxDepth(tokens, tt.maxDepth)
			program, err := p.Parse()
			if tt.wantError {
				syntaxErr, ok := err.(*SyntaxError)
				if !ok {
					t.Fatalf("Parse() error = %#v, want *SyntaxError", err)
				}
				if program != nil {
					t.Fatalf("program = %#v, want nil", program)
				}
				if syntaxErr.Message != "maximum composite nesting depth exceeded" {
					t.Errorf("error message = %q, want maximum composite nesting depth exceeded", syntaxErr.Message)
				}
				if syntaxErr.Position != tokens[tt.errorToken].Start {
					t.Errorf("error position = %+v, want third composite opener %+v", syntaxErr.Position, tokens[tt.errorToken].Start)
				}
				if p.pos != 0 {
					t.Errorf("cursor after failed parse = %d, want rollback to 0", p.pos)
				}
			} else {
				if err != nil {
					t.Fatalf("Parse() error = %v", err)
				}
				if program == nil || len(program.Nodes) != 1 {
					t.Fatalf("program = %#v, want one root node", program)
				}
				if program.Nodes[0].Kind != tt.wantRoot {
					t.Errorf("root kind = %v, want %v", program.Nodes[0].Kind, tt.wantRoot)
				}
				if p.pos != len(tokens) {
					t.Errorf("cursor after successful parse = %d, want %d", p.pos, len(tokens))
				}
			}
			if p.depth != 0 {
				t.Errorf("parser depth after Parse() = %d, want 0", p.depth)
			}
		})
	}
}


// TestParseMixedCompositeUnknownTokenKindUnwindsAndCachesError protects the
// parser's default token-kind rejection path inside nested composites.
func TestParseMixedCompositeUnknownTokenKindUnwindsAndCachesError(t *testing.T) {
	unknown := lexer.Kind(255)
	tokens := []lexer.Token{
		{Kind: lexer.ArrayStart, Start: lexer.Position{Offset: 0, Line: 1, Column: 1}},
		{Kind: lexer.ProcedureStart, Start: lexer.Position{Offset: 1, Line: 1, Column: 2}},
		{Kind: lexer.DictionaryStart, Start: lexer.Position{Offset: 2, Line: 1, Column: 3}},
		{Kind: lexer.ArrayStart, Start: lexer.Position{Offset: 3, Line: 1, Column: 4}},
		{Kind: unknown, Start: lexer.Position{Offset: 4, Line: 1, Column: 5}},
		{Kind: lexer.EOF, Start: lexer.Position{Offset: 5, Line: 1, Column: 6}},
	}
	p := New(tokens)

	program, firstErr := p.Parse()
	if program != nil {
		t.Fatalf("program = %#v, want nil", program)
	}
	syntaxErr, ok := firstErr.(*SyntaxError)
	if !ok {
		t.Fatalf("Parse() error = %#v, want *SyntaxError", firstErr)
	}
	if syntaxErr.Position != tokens[4].Start {
		t.Errorf("error position = %+v, want unknown token start %+v", syntaxErr.Position, tokens[4].Start)
	}
	wantMessage := "unknown token kind 255"
	if syntaxErr.Message != wantMessage {
		t.Errorf("error message = %q, want %q", syntaxErr.Message, wantMessage)
	}
	if p.pos != 0 || p.depth != 0 {
		t.Errorf("state after failure = pos %d, depth %d; want 0/0", p.pos, p.depth)
	}

	secondProgram, secondErr := p.Parse()
	if secondProgram != nil {
		t.Errorf("second program = %#v, want nil", secondProgram)
	}
	if secondErr != firstErr {
		t.Errorf("second error %p = %v, want cached error %p = %v", secondErr, secondErr, firstErr, firstErr)
	}
	if p.pos != 0 || p.depth != 0 {
		t.Errorf("state after cached failure = pos %d, depth %d; want 0/0", p.pos, p.depth)
	}
}


// TestParseCompositeExecutableAttributesAreLocal verifies that executable
// status belongs to each PostScript object and is not inherited by children.
func TestParseCompositeExecutableAttributesAreLocal(t *testing.T) {
	program := parseSource(t, "{ /literal executable [ /nested { run } ] << /key /value >> } [ { /inside } ] << /proc { exec } >>")
	if len(program.Nodes) != 3 {
		t.Fatalf("top-level node count = %d, want 3", len(program.Nodes))
	}

	procedure := program.Nodes[0]
	if procedure.Kind != ProcedureNode || !procedure.Executable || len(procedure.Children) != 4 {
		t.Fatalf("procedure = %#v, want executable procedure with four operands", procedure)
	}
	if procedure.Children[0].Kind != AtomNode || procedure.Children[0].Executable {
		t.Errorf("literal name child = %#v, want non-executable atom", procedure.Children[0])
	}
	if procedure.Children[1].Kind != AtomNode || !procedure.Children[1].Executable {
		t.Errorf("executable name child = %#v, want executable atom", procedure.Children[1])
	}
	array := procedure.Children[2]
	if array.Kind != ArrayNode || array.Executable || len(array.Children) != 2 {
		t.Fatalf("nested array = %#v, want literal array with two operands", array)
	}
	if array.Children[0].Kind != AtomNode || array.Children[0].Executable {
		t.Errorf("array literal-name child = %#v, want non-executable atom", array.Children[0])
	}
	if array.Children[1].Kind != ProcedureNode || !array.Children[1].Executable ||
		len(array.Children[1].Children) != 1 || !array.Children[1].Children[0].Executable {
		t.Errorf("array procedure child = %#v, want executable procedure containing executable name", array.Children[1])
	}
	dictionary := procedure.Children[3]
	if dictionary.Kind != DictionaryNode || dictionary.Executable || len(dictionary.Children) != 2 {
		t.Errorf("nested dictionary = %#v, want literal dictionary with two operands", dictionary)
	}

	secondArray := program.Nodes[1]
	if secondArray.Kind != ArrayNode || secondArray.Executable || len(secondArray.Children) != 1 ||
		secondArray.Children[0].Kind != ProcedureNode || !secondArray.Children[0].Executable {
		t.Errorf("second top-level array = %#v, want literal array containing executable procedure", secondArray)
	}
	thirdDictionary := program.Nodes[2]
	if thirdDictionary.Kind != DictionaryNode || thirdDictionary.Executable || len(thirdDictionary.Children) != 2 ||
		thirdDictionary.Children[1].Kind != ProcedureNode || !thirdDictionary.Children[1].Executable {
		t.Errorf("third top-level dictionary = %#v, want literal dictionary containing executable procedure", thirdDictionary)
	}
}


// TestParseBOSArrayExecutableAttributesRemainLocal verifies that executable
// attributes on the BOS sequence wrapper and referenced array records remain
// independent, including when an executable name is nested below a literal
// subsidiary array.
func TestParseBOSArrayExecutableAttributesRemainLocal(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Executable:    true,
		Objects: []lexer.BinaryObject{
			{
				Type:       9,
				Executable: false,
				Length:     2,
				Value:      lexer.BinaryArrayReference{Offset: 1, Length: 2},
			},
			{
				Type:       9,
				Executable: false,
				Length:     1,
				Value:      lexer.BinaryArrayReference{Offset: 3, Length: 1},
			},
			{Type: 3, Executable: true, Value: "run", Length: 3},
			{Type: 3, Executable: false, Value: "literal", Length: 7},
		},
	}
	program, err := New([]lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: seq},
		{Kind: lexer.EOF},
	}).Parse()
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(program.Nodes) != 1 {
		t.Fatalf("top-level nodes = %d, want 1", len(program.Nodes))
	}
	wrapper := program.Nodes[0]
	if wrapper.Kind != ArrayNode || !wrapper.Executable || len(wrapper.Children) != 1 {
		t.Fatalf("BOS wrapper = %#v, want executable wrapper with one top-level object", wrapper)
	}

	rootArray := wrapper.Children[0]
	if rootArray.Kind != ArrayNode || rootArray.Executable || len(rootArray.Children) != 2 {
		t.Fatalf("root referenced array = %#v, want literal array with two children", rootArray)
	}
	nestedArray := rootArray.Children[0]
	if nestedArray.Kind != ArrayNode || nestedArray.Executable || len(nestedArray.Children) != 1 {
		t.Fatalf("nested referenced array = %#v, want literal one-element array", nestedArray)
	}
	literal := nestedArray.Children[0]
	if literal.Kind != AtomNode || literal.Token.Kind != lexer.LiteralName || literal.Token.Value != "literal" || literal.Executable {
		t.Errorf("nested literal name = %#v, want non-executable literal name", literal)
	}

	executable := rootArray.Children[1]
	if executable.Kind != AtomNode || executable.Token.Kind != lexer.Name || executable.Token.Value != "run" || !executable.Executable {
		t.Errorf("sibling executable name = %#v, want executable name run", executable)
	}
	if !wrapper.Executable || rootArray.Executable || nestedArray.Executable || !executable.Executable {
		t.Errorf("execution attributes leaked across BOS nodes: wrapper=%t root=%t nested=%t name=%t",
			wrapper.Executable, rootArray.Executable, nestedArray.Executable, executable.Executable)
	}
}


// TestBinaryObjectNodeCycleClosurePreservesArrayExecutableAttribute ensures
// cycle detection truncates expansion without replacing the closing record's
// own array kind or executable attribute.
func TestBinaryObjectNodeCycleClosurePreservesArrayExecutableAttribute(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{
		Objects: []lexer.BinaryObject{
			{Type: 9, Executable: false, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
			{Type: 9, Executable: true, Value: lexer.BinaryArrayReference{Offset: 0, Length: 1}},
		},
	}
	path := make(map[int]bool)
	root, err := binaryObjectNode(seq, 0, path, 1, lexer.Position{}, lexer.Position{}, 4)
	if err != nil {
		t.Fatalf("binaryObjectNode() error = %v", err)
	}
	if root.Kind != ArrayNode || root.Executable || len(root.Children) != 1 {
		t.Fatalf("root array = %#v, want literal array with one child", root)
	}
	closing := root.Children[0]
	if closing.Kind != ArrayNode || !closing.Executable || len(closing.Children) != 0 {
		t.Fatalf("cycle-closing array = %#v, want executable finite leaf array", closing)
	}
	if len(path) != 0 {
		t.Fatalf("reference path after successful cycle closure = %#v, want empty path", path)
	}
}


// TestParseBOSDepthBudgetAcrossAllASCIICompositeKinds ensures arrays,
// procedures, and dictionaries contribute equally to the depth budget when
// they enclose a BOS sequence with a referenced subsidiary array.
func TestParseBOSDepthBudgetAcrossAllASCIICompositeKinds(t *testing.T) {
	position := lexer.Position{Offset: 23, Line: 2, Column: 7}
	makeBOS := func() lexer.Token {
		return lexer.Token{
			Kind:  lexer.BinaryObjectSequence,
			Start: position,
			Value: &lexer.BinaryObjectSequence{
				TopLevelCount: 1,
				Objects: []lexer.BinaryObject{
					{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
					{Type: 1, Value: int64(73)},
				},
			},
		}
	}
	tests := []struct {
		name    string
		open    lexer.Kind
		close   lexer.Kind
	}{
		{name: "array", open: lexer.ArrayStart, close: lexer.ArrayEnd},
		{name: "procedure", open: lexer.ProcedureStart, close: lexer.ProcedureEnd},
		{name: "dictionary", open: lexer.DictionaryStart, close: lexer.DictionaryEnd},
	}
	for _, tt := range tests {
		t.Run(tt.name+" rejects one below boundary and rolls back", func(t *testing.T) {
			tokens := []lexer.Token{{Kind: tt.open}, makeBOS(), {Kind: tt.close}, {Kind: lexer.EOF}}
			p := NewWithMaxDepth(tokens, 2)
			_, err := p.Parse()
			syntaxErr, ok := err.(*SyntaxError)
			if !ok || syntaxErr.Message != "binary object nesting depth exceeded" {
				t.Fatalf("Parse() error = %#v, want BOS nesting-depth SyntaxError", err)
			}
			if syntaxErr.Position != position {
				t.Errorf("error position = %+v, want BOS position %+v", syntaxErr.Position, position)
			}
			if p.pos != 0 || p.depth != 0 {
				t.Errorf("parser state after failure = pos %d depth %d, want 0/0", p.pos, p.depth)
			}
			firstErr := err
			_, cachedErr := p.Parse()
			if cachedErr != firstErr {
				t.Errorf("cached error = %#v, want same error instance %#v", cachedErr, firstErr)
			}
			if p.pos != 0 || p.depth != 0 {
				t.Errorf("parser state after cached failure = pos %d depth %d, want 0/0", p.pos, p.depth)
			}
		})
		t.Run(tt.name+" accepts exact boundary", func(t *testing.T) {
			tokens := []lexer.Token{{Kind: tt.open}, makeBOS(), {Kind: tt.close}, {Kind: lexer.EOF}}
			p := NewWithMaxDepth(tokens, 3)
			program, err := p.Parse()
			if err != nil {
				t.Fatalf("Parse() at exact depth boundary: %v", err)
			}
			if program == nil || len(program.Nodes) != 1 || len(program.Nodes[0].Children) != 1 {
				t.Fatalf("program = %#v, want one enclosing composite with one BOS child", program)
			}
			bos := program.Nodes[0].Children[0]
			if bos.Kind != ArrayNode || len(bos.Children) != 1 ||
				bos.Children[0].Kind != ArrayNode || len(bos.Children[0].Children) != 1 ||
				bos.Children[0].Children[0].Token.Value != int64(73) {
				t.Fatalf("BOS AST = %#v, want subsidiary array containing 73", bos)
			}
			if p.pos != len(tokens) || p.depth != 0 {
				t.Errorf("parser state after success = pos %d depth %d, want EOF cursor %d and depth 0", p.pos, p.depth, len(tokens))
			}
		})
	}
}


// TestParseBOSDefaultDepthLimitCoversReferencedArrayChains ensures the
// constructor's default depth limit also bounds deeply nested Type 9 arrays.
func TestParseBOSDefaultDepthLimitCoversReferencedArrayChains(t *testing.T) {
	makeTokens := func(arrayCount int) []lexer.Token {
		objects := make([]lexer.BinaryObject, arrayCount+1)
		for i := 0; i < arrayCount; i++ {
			objects[i] = lexer.BinaryObject{
				Type:   9,
				Length: 1,
				Value:  lexer.BinaryArrayReference{Offset: i + 1, Length: 1},
			}
		}
		objects[arrayCount] = lexer.BinaryObject{Type: 1, Value: int64(256)}
		return []lexer.Token{
			{
				Kind: lexer.BinaryObjectSequence,
				Value: &lexer.BinaryObjectSequence{
					TopLevelCount: 1,
					Objects:       objects,
				},
			},
			{Kind: lexer.EOF},
		}
	}

	t.Run("accepts 255 referenced arrays at default depth 256", func(t *testing.T) {
		program, err := NewWithMaxDepth(makeTokens(255), 0).Parse()
		if err != nil {
			t.Fatalf("default depth should accept 255 referenced arrays: %v", err)
		}
		if program == nil || len(program.Nodes) != 1 {
			t.Fatalf("program = %#v, want one BOS wrapper", program)
		}
		node := program.Nodes[0]
		if node.Kind != ArrayNode || len(node.Children) != 1 {
			t.Fatalf("BOS wrapper = %#v, want one root reference", node)
		}
		for i := 0; i < 255; i++ {
			if node.Children[0].Kind != ArrayNode || len(node.Children[0].Children) != 1 {
				t.Fatalf("reference level %d = %#v, want one-child array", i+1, node.Children[0])
			}
			node = Node{Kind: ArrayNode, Children: node.Children[0].Children}
		}
		if got := node.Children[0].Token.Value; got != int64(256) {
			t.Fatalf("terminal value = %#v, want int64(256)", got)
		}
	})

	t.Run("rejects 256 referenced arrays beyond default depth 256", func(t *testing.T) {
		p := NewWithMaxDepth(makeTokens(256), 0)
		_, err := p.Parse()
		syntaxErr, ok := err.(*SyntaxError)
		if !ok || syntaxErr.Message != "binary object nesting depth exceeded" {
			t.Fatalf("Parse() error = %#v, want binary object nesting depth exceeded", err)
		}
		if p.pos != 0 || p.depth != 0 {
			t.Errorf("parser state after depth failure = pos %d depth %d, want 0/0", p.pos, p.depth)
		}
		firstErr := err
		_, cachedErr := p.Parse()
		if cachedErr != firstErr {
			t.Errorf("cached error = %#v, want same error instance %#v", cachedErr, firstErr)
		}
	})
}


// TestParseBOSIsolatesTopLevelExpansionAndFailure verifies that each declared
// BOS root gets a fresh reference path and that a later root failure never
// leaks an earlier partial Program through Parse.
func TestParseBOSIsolatesTopLevelExpansionAndFailure(t *testing.T) {
	t.Run("cycle in earlier root does not contaminate later root", func(t *testing.T) {
		seq := &lexer.BinaryObjectSequence{
			TopLevelCount: 2,
			Objects: []lexer.BinaryObject{
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 0, Length: 1}},
			},
		}
		program, err := New([]lexer.Token{
			{Kind: lexer.BinaryObjectSequence, Value: seq},
			{Kind: lexer.EOF},
		}).Parse()
		if err != nil {
			t.Fatalf("Parse() = %v, want success", err)
		}
		if len(program.Nodes) != 1 || len(program.Nodes[0].Children) != 2 {
			t.Fatalf("BOS program = %#v, want two declared roots", program)
		}
		first, second := program.Nodes[0].Children[0], program.Nodes[0].Children[1]
		if first.Kind != ArrayNode || len(first.Children) != 1 ||
			first.Children[0].Kind != ArrayNode || len(first.Children[0].Children) != 0 {
			t.Fatalf("first root cycle = %#v, want finite two-node expansion", first)
		}
		if second.Kind != ArrayNode || len(second.Children) != 1 ||
			second.Children[0].Kind != ArrayNode || len(second.Children[0].Children) != 1 ||
			second.Children[0].Children[0].Kind != ArrayNode ||
			len(second.Children[0].Children[0].Children) != 1 ||
			second.Children[0].Children[0].Children[0].Kind != ArrayNode ||
			len(second.Children[0].Children[0].Children[0].Children) != 0 {
			t.Fatalf("second root expansion = %#v, want independent expansion ending at a cycle leaf", second)
		}
	})

	t.Run("later invalid root returns no partial program and caches failure", func(t *testing.T) {
		position := lexer.Position{Offset: 31, Line: 3, Column: 9}
		seq := &lexer.BinaryObjectSequence{
			TopLevelCount: 2,
			Objects: []lexer.BinaryObject{
				{Type: 1, Value: int64(17)},
				{Type: 1, Value: "invalid second root"},
			},
		}
		p := New([]lexer.Token{
			{Kind: lexer.Integer, Value: int64(5)},
			{Kind: lexer.BinaryObjectSequence, Value: seq, Start: position},
			{Kind: lexer.EOF},
		})
		program, err := p.Parse()
		if program != nil {
			t.Fatalf("Parse() program = %#v, want nil rather than partial prefix", program)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok || syntaxErr.Message != "binary integer object has invalid payload" {
			t.Fatalf("Parse() error = %#v, want malformed second BOS root SyntaxError", err)
		}
		if syntaxErr.Position != position {
			t.Errorf("error position = %+v, want BOS position %+v", syntaxErr.Position, position)
		}
		if p.pos != 1 || p.depth != 0 {
			t.Errorf("parser state after later-root failure = pos %d depth %d, want 1/0", p.pos, p.depth)
		}
		firstErr := err
		cachedProgram, cachedErr := p.Parse()
		if cachedProgram != nil || cachedErr != firstErr {
			t.Errorf("cached Parse() = (%#v, %#v), want (nil, same error %#v)", cachedProgram, cachedErr, firstErr)
		}
		if p.pos != 1 || p.depth != 0 {
			t.Errorf("parser state after cached failure = pos %d depth %d, want 1/0", p.pos, p.depth)
		}
	})
}


// TestBinaryObjectNodeValidatesEndBoundaryBeforeCycleAndDepthShortcuts
// verifies empty end-exclusive ranges are valid, while malformed ranges are
// rejected even when the referenced object is already on the active path.
func TestBinaryObjectNodeValidatesEndBoundaryBeforeCycleAndDepthShortcuts(t *testing.T) {
	position := lexer.Position{Offset: 41, Line: 5, Column: 2}
	t.Run("empty range at exact end is valid", func(t *testing.T) {
		seq := &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{
			{Type: 1, Value: int64(8)},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 2, Length: 0}},
		}}
		node, err := binaryObjectNode(seq, 1, nil, 1, position, position, 1)
		if err != nil {
			t.Fatalf("empty end-boundary reference: %v", err)
		}
		if node.Kind != ArrayNode || len(node.Children) != 0 {
			t.Fatalf("node = %#v, want empty ArrayNode", node)
		}
	})
	t.Run("non-empty range at exact end is invalid", func(t *testing.T) {
		seq := &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
		}}
		path := map[int]bool{0: true}
		_, err := binaryObjectNode(seq, 0, path, 99, position, position, 1)
		syntaxErr, ok := err.(*SyntaxError)
		if !ok || syntaxErr.Message != "binary array reference is outside sequence" {
			t.Fatalf("error = %#v, want out-of-sequence error before depth/cycle handling", err)
		}
		if syntaxErr.Position != position {
			t.Errorf("error position = %+v, want %+v", syntaxErr.Position, position)
		}
		if len(path) != 1 || !path[0] {
			t.Errorf("caller path changed on range validation failure: %#v", path)
		}
	})
	t.Run("offset beyond end remains invalid for empty range", func(t *testing.T) {
		seq := &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 2, Length: 0}},
		}}
		_, err := binaryObjectNode(seq, 0, nil, 0, position, position, 4)
		syntaxErr, ok := err.(*SyntaxError)
		if !ok || syntaxErr.Message != "binary array reference is outside sequence" {
			t.Fatalf("error = %#v, want out-of-sequence error", err)
		}
	})
}


// TestBinaryObjectNodeRejectsExtremeArrayReferenceRangesWithoutOverflow
// ensures the range check remains subtraction-based for machine-sized offsets.
func TestBinaryObjectNodeRejectsExtremeArrayReferenceRangesWithoutOverflow(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	position := lexer.Position{Offset: 52, Line: 6, Column: 4}
	tests := []struct {
		name string
		ref lexer.BinaryArrayReference
		length uint16
	}{
		{name: "maximum offset with empty range", ref: lexer.BinaryArrayReference{Offset: maxInt, Length: 0}},
		{name: "maximum offset with one element", ref: lexer.BinaryArrayReference{Offset: maxInt, Length: 1}, length: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seq := &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{
				{Type: 9, Length: tt.length, Value: tt.ref},
			}}
			path := map[int]bool{77: true}
			_, err := binaryObjectNode(seq, 0, path, 1, position, position, 8)
			syntaxErr, ok := err.(*SyntaxError)
			if !ok || syntaxErr.Message != "binary array reference is outside sequence" {
				t.Fatalf("binaryObjectNode() error = %#v, want out-of-sequence SyntaxError", err)
			}
			if syntaxErr.Position != position {
				t.Errorf("error position = %+v, want %+v", syntaxErr.Position, position)
			}
			if len(path) != 1 || !path[77] {
				t.Errorf("extreme range failure changed caller path: %#v", path)
			}
		})
	}
}


func TestParseBinaryObjectSequenceRejectsExtremeTopLevelCounts(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	position := lexer.Position{Offset: 91, Line: 8, Column: 3}
	tests := []struct {
		name string
		count int
		objects []lexer.BinaryObject
	}{
		{name: "maximum count with empty object table", count: maxInt},
		{name: "minimum count with empty object table", count: minInt},
		{name: "maximum count with one object", count: maxInt, objects: []lexer.BinaryObject{{Type: 1, Value: int64(7)}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens := []lexer.Token{
				{Kind: lexer.BinaryObjectSequence, Value: &lexer.BinaryObjectSequence{TopLevelCount: tt.count, Objects: tt.objects}, Start: position, End: position},
				{Kind: lexer.EOF},
			}
			_, err := New(tokens).Parse()
			syntaxErr, ok := err.(*SyntaxError)
			if !ok || syntaxErr.Message != "invalid binary object sequence payload" {
				t.Fatalf("Parse() error = %#v, want invalid payload SyntaxError", err)
			}
			if syntaxErr.Position != position {
				t.Errorf("error position = %+v, want %+v", syntaxErr.Position, position)
			}
		})
	}
}


// TestParseBOSUsesOnlyDeclaredTopLevelRoots verifies that the BOS root count
// controls materialization without requiring every object-table record to be
// reachable from a declared root.
func TestParseBOSUsesOnlyDeclaredTopLevelRoots(t *testing.T) {
	position := lexer.Position{Offset: 104, Line: 9, Column: 6}

	t.Run("ignores malformed records beyond declared root count", func(t *testing.T) {
		seq := &lexer.BinaryObjectSequence{
			TopLevelCount: 1,
			Objects: []lexer.BinaryObject{
				{Type: 1, Value: int64(23)},
				{Type: 1, Value: "unreachable malformed record"},
			},
		}
		program, err := New([]lexer.Token{
			{Kind: lexer.BinaryObjectSequence, Value: seq, Start: position, End: position},
			{Kind: lexer.EOF},
		}).Parse()
		if err != nil {
			t.Fatalf("Parse() error = %v, want success for one declared root", err)
		}
		if program == nil || len(program.Nodes) != 1 {
			t.Fatalf("program = %#v, want one BOS wrapper", program)
		}
		wrapper := program.Nodes[0]
		if wrapper.Kind != ArrayNode || len(wrapper.Children) != 1 {
			t.Fatalf("BOS wrapper = %#v, want exactly one declared root", wrapper)
		}
		root := wrapper.Children[0]
		if root.Kind != AtomNode || root.Token.Kind != lexer.Integer || root.Token.Value != int64(23) {
			t.Fatalf("declared root = %#v, want integer 23", root)
		}
	})

	t.Run("accepts every record when count equals object table length", func(t *testing.T) {
		seq := &lexer.BinaryObjectSequence{
			TopLevelCount: 2,
			Objects: []lexer.BinaryObject{
				{Type: 1, Value: int64(29)},
				{Type: 1, Value: int64(31)},
			},
		}
		program, err := New([]lexer.Token{
			{Kind: lexer.BinaryObjectSequence, Value: seq, Start: position, End: position},
			{Kind: lexer.EOF},
		}).Parse()
		if err != nil {
			t.Fatalf("Parse() error = %v, want success", err)
		}
		if program == nil || len(program.Nodes) != 1 {
			t.Fatalf("program = %#v, want one BOS wrapper", program)
		}
		wrapper := program.Nodes[0]
		if wrapper.Kind != ArrayNode || len(wrapper.Children) != 2 {
			t.Fatalf("BOS wrapper = %#v, want two declared roots", wrapper)
		}
		for i, want := range []int64{29, 31} {
			root := wrapper.Children[i]
			if root.Kind != AtomNode || root.Token.Kind != lexer.Integer || root.Token.Value != want {
				t.Errorf("root %d = %#v, want integer %d", i, root, want)
			}
		}
	})
}


// TestParseBOSRepeatedRootReferencesMaterializeIndependentTrees verifies
// repeated references to the same object-table range produce independent AST
// nodes rather than sharing mutable child slices or token values.
func TestParseBOSRepeatedRootReferencesMaterializeIndependentTrees(t *testing.T) {
	position := lexer.Position{Offset: 117, Line: 10, Column: 4}
	seq := &lexer.BinaryObjectSequence{
		TopLevelCount: 2,
		Objects: []lexer.BinaryObject{
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
			{Type: 1, Value: int64(37)},
		},
	}
	program, err := New([]lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: seq, Start: position, End: position},
		{Kind: lexer.EOF},
	}).Parse()
	if err != nil {
		t.Fatalf("Parse() error = %v, want success", err)
	}
	if program == nil || len(program.Nodes) != 1 {
		t.Fatalf("program = %#v, want one BOS wrapper", program)
	}
	wrapper := program.Nodes[0]
	if wrapper.Kind != ArrayNode || len(wrapper.Children) != 2 {
		t.Fatalf("BOS wrapper = %#v, want two roots", wrapper)
	}
	first, second := wrapper.Children[0], wrapper.Children[1]
	for i, root := range []Node{first, second} {
		if root.Kind != ArrayNode || len(root.Children) != 1 {
			t.Fatalf("root %d = %#v, want one-child array", i, root)
		}
		leaf := root.Children[0]
		if leaf.Kind != AtomNode || leaf.Token.Kind != lexer.Integer || leaf.Token.Value != int64(37) {
			t.Fatalf("root %d leaf = %#v, want integer 37", i, leaf)
		}
	}
	if &first.Children[0] == &second.Children[0] {
		t.Fatal("repeated roots unexpectedly share child storage")
	}

	first.Children[0].Token.Value = int64(99)
	if got := second.Children[0].Token.Value; got != int64(37) {
		t.Fatalf("mutating first root changed second root leaf to %#v, want int64(37)", got)
	}
	if got := second.Children[0].Token.Text; got != "37" {
		t.Fatalf("second root leaf text = %q, want unchanged text 37", got)
	}
}


// TestNewBOSInputSnapshotIsolatedFromCallerMutation verifies New detaches the
// complete BOS object graph so caller mutations after construction cannot
// change the parser's eventual AST.
func TestNewBOSInputSnapshotIsolatedFromCallerMutation(t *testing.T) {
	position := lexer.Position{Offset: 128, Line: 11, Column: 7}
	seq := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Objects: []lexer.BinaryObject{
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
			{Type: 1, Value: int64(41)},
		},
	}
	p := New([]lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: seq, Start: position, End: position},
		{Kind: lexer.EOF},
	})

	// Change both the nested record and the referenced object after New has
	// captured its snapshot. The parser must continue to observe the old graph.
	seq.Objects[0].Value = lexer.BinaryArrayReference{Offset: 2, Length: 0}
	seq.Objects[1].Value = int64(99)
	seq.Objects[1].Type = 4

	program, err := p.Parse()
	if err != nil {
		t.Fatalf("Parse() error = %v, want success from detached snapshot", err)
	}
	if program == nil || len(program.Nodes) != 1 {
		t.Fatalf("program = %#v, want one BOS wrapper", program)
	}
	wrapper := program.Nodes[0]
	if wrapper.Kind != ArrayNode || len(wrapper.Children) != 1 {
		t.Fatalf("BOS wrapper = %#v, want one root", wrapper)
	}
	root := wrapper.Children[0]
	if root.Kind != ArrayNode || len(root.Children) != 1 {
		t.Fatalf("root = %#v, want one-child array from original reference", root)
	}
	leaf := root.Children[0]
	if leaf.Kind != AtomNode || leaf.Token.Kind != lexer.Integer || leaf.Token.Value != int64(41) {
		t.Fatalf("leaf = %#v, want original integer 41", leaf)
	}

	if got := seq.Objects[1].Value; got != int64(99) {
		t.Errorf("parser mutated caller-owned object graph: leaf value = %#v, want 99", got)
	}
	if seq.Objects[1].Type != 4 {
		t.Errorf("parser mutated caller-owned object type = %d, want unchanged type 4", seq.Objects[1].Type)
	}
}


// TestParseBOSRepeatedCyclicSiblingReferencesExpandIndependently verifies
// cycle detection is path-local: the same cyclic object referenced twice by
// one parent must be expanded and closed independently for each sibling.
func TestParseBOSRepeatedCyclicSiblingReferencesExpandIndependently(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Objects: []lexer.BinaryObject{
			{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 1, Length: 2}},
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 3, Length: 1}},
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 3, Length: 1}},
			{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 3, Length: 2}},
			{Type: 1, Value: int64(53)},
		}
	}
	program, err := New([]lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: seq},
		{Kind: lexer.EOF},
	}).Parse()
	if err != nil {
		t.Fatalf("Parse() error = %v, want success", err)
	}
	if program == nil || len(program.Nodes) != 1 || len(program.Nodes[0].Children) != 1 {
		t.Fatalf("program = %#v, want one BOS root", program)
	}
	root := program.Nodes[0].Children[0]
	if root.Kind != ArrayNode || len(root.Children) != 2 {
		t.Fatalf("root = %#v, want two cyclic sibling references", root)
	}

	for i, sibling := range root.Children {
		if sibling.Kind != ArrayNode || len(sibling.Children) != 2 {
			t.Fatalf("sibling %d = %#v, want two children", i, sibling)
		}
		cycle, leaf := sibling.Children[0], sibling.Children[1]
		if cycle.Kind != ArrayNode || len(cycle.Children) != 0 {
			t.Fatalf("sibling %d cycle closure = %#v, want empty cycle leaf", i, cycle)
		}
		if leaf.Kind != AtomNode || leaf.Token.Kind != lexer.Integer || leaf.Token.Value != int64(53) {
			t.Fatalf("sibling %d trailing leaf = %#v, want integer 53", i, leaf)
		}
	}
	first, second := root.Children[0], root.Children[1]
	if &first.Children[0] == &second.Children[0] || &first.Children[1] == &second.Children[1] {
		t.Fatal("repeated cyclic siblings unexpectedly share AST child storage")
	}

	first.Children[1].Token.Value = int64(88)
	if got := second.Children[1].Token.Value; got != int64(53) {
		t.Fatalf("mutating first cyclic sibling changed second sibling leaf to %#v, want 53", got)
	}
}


// TestParseBOSRepeatedCyclicSiblingsShareDepthBoundary verifies that repeated
// cyclic references are each charged for their full materialized depth: a
// previously completed sibling cannot make a later sibling bypass maxDepth.
func TestParseBOSRepeatedCyclicSiblingsShareDepthBoundary(t *testing.T) {
	makeTokens := func() []lexer.Token {
		seq := &lexer.BinaryObjectSequence{
			TopLevelCount: 1,
			Objects: []lexer.BinaryObject{
				{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 1, Length: 2}},
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 3, Length: 1}},
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 3, Length: 1}},
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 3, Length: 1}},
			}
		}
		return []lexer.Token{{Kind: lexer.BinaryObjectSequence, Value: seq}, {Kind: lexer.EOF}}
	}

	t.Run("rejects one below repeated cycle boundary", func(t *testing.T) {
		p := NewWithMaxDepth(makeTokens(), 4)
		program, err := p.Parse()
		if program != nil {
			t.Fatalf("Parse() program = %#v, want nil on depth failure", program)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok || syntaxErr.Message != "binary object nesting depth exceeded" {
			t.Fatalf("Parse() error = %#v, want nesting-depth SyntaxError", err)
		}
		if p.pos != 0 || p.depth != 0 {
			t.Errorf("parser state after failure = pos %d depth %d, want 0/0", p.pos, p.depth)
		}
	})

	t.Run("accepts both siblings at exact cycle boundary", func(t *testing.T) {
		p := NewWithMaxDepth(makeTokens(), 5)
		program, err := p.Parse()
		if err != nil {
			t.Fatalf("Parse() at exact repeated-cycle boundary: %v", err)
		}
		if program == nil || len(program.Nodes) != 1 || len(program.Nodes[0].Children) != 1 {
			t.Fatalf("program = %#v, want one BOS root", program)
		}
		root := program.Nodes[0].Children[0]
		if root.Kind != ArrayNode || len(root.Children) != 2 {
			t.Fatalf("root = %#v, want two sibling references", root)
		}
		for i, sibling := range root.Children {
			if sibling.Kind != ArrayNode || len(sibling.Children) != 1 {
				t.Fatalf("sibling %d = %#v, want one cycle child", i, sibling)
			}
			cycle := sibling.Children[0]
			if cycle.Kind != ArrayNode || len(cycle.Children) != 0 {
				t.Fatalf("sibling %d cycle closure = %#v, want empty array", i, cycle)
			}
		}
		if p.pos != 1 || p.depth != 0 {
			t.Errorf("parser state after success = pos %d depth %d, want 1/0", p.pos, p.depth)
		}
	})
}


// TestBinaryObjectNodeMultiNodeCyclePreservesPerNodeMetadata verifies each
// materialized node, including the cycle-closing node, retains the metadata
// and executable bit of the object-table record it represents.
func TestBinaryObjectNodeMultiNodeCyclePreservesPerNodeMetadata(t *testing.T) {
	start := lexer.Position{Offset: 211, Line: 17, Column: 9}
	end := lexer.Position{Offset: 229, Line: 17, Column: 27}
	seq := &lexer.BinaryObjectSequence{
		Objects: []lexer.BinaryObject{
			{Type: 9, Executable: false, Length: 1, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
			{Type: 9, Executable: true, Length: 1, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
			{Type: 9, Executable: false, Length: 1, Value: lexer.BinaryArrayReference{Offset: 0, Length: 1}},
		},
	}
	path := make(map[int]bool)
	root, err := binaryObjectNode(seq, 0, path, 1, start, end, 8)
	if err != nil {
		t.Fatalf("binaryObjectNode() error = %v", err)
	}
	if len(path) != 0 {
		t.Fatalf("reference path after successful traversal = %#v, want empty map", path)
	}

	wantExecutable := []bool{false, true, false, false}
	wantOffsets := []int{0, 1, 2, 0}
	node := root
	for i := range wantExecutable {
		if node.Kind != ArrayNode || node.Executable != wantExecutable[i] {
			t.Fatalf("node %d = %#v, want array Executable=%v", i, node, wantExecutable[i])
		}
		if node.Token.Kind != lexer.ArrayStart {
			t.Errorf("node %d token kind = %v, want ArrayStart", i, node.Token.Kind)
		}
		if node.Token.Start != start || node.Token.End != end {
			t.Errorf("node %d token span = %+v..%+v, want %+v..%+v", i, node.Token.Start, node.Token.End, start, end)
		}
		wantReference := lexer.BinaryArrayReference{Offset: wantOffsets[i], Length: 1}
		gotReference, ok := node.Token.Value.(lexer.BinaryArrayReference)
		if !ok || gotReference != wantReference {
			t.Errorf("node %d token payload = %#v, want %#v", i, node.Token.Value, wantReference)
		}
		wantText := fmt.Sprint(wantReference)
		if node.Token.Text != wantText {
			t.Errorf("node %d token text = %q, want %q", i, node.Token.Text, wantText)
		}
		if i == len(wantExecutable)-1 {
			if len(node.Children) != 0 {
				t.Errorf("cycle-closing node children = %#v, want none", node.Children)
			}
			break
		}
		if len(node.Children) != 1 {
			t.Fatalf("node %d children = %d, want 1", i, len(node.Children))
		}
		node = node.Children[0]
	}
}


// TestBinaryObjectNodeFailureRestoresPreexistingReferencePathMarks verifies
// recursive failure unwinds only marks introduced by this traversal.
func TestBinaryObjectNodeFailureRestoresPreexistingReferencePathMarks(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{
		Objects: []lexer.BinaryObject{
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
			{Type: 1, Value: "not-an-integer"},
		},
	}
	path := map[int]bool{
		0:  false,
		77: true,
	}
	start := lexer.Position{Offset: 301, Line: 22, Column: 4}
	end := lexer.Position{Offset: 319, Line: 22, Column: 22}

	_, err := binaryObjectNode(seq, 0, path, 1, start, end, 8)
	if err == nil {
		t.Fatal("binaryObjectNode() error = nil, want malformed nested integer payload error")
	}
	if !strings.Contains(err.Error(), "binary integer object has invalid payload") {
		t.Fatalf("binaryObjectNode() error = %v, want invalid integer payload", err)
	}
	if value, ok := path[0]; !ok || value {
		t.Errorf("preexisting false mark path[0] = %v, present=%v; want present false", value, ok)
	}
	if value, ok := path[77]; !ok || !value {
		t.Errorf("unrelated path[77] = %v, present=%v; want present true", value, ok)
	}
	if _, ok := path[1]; ok {
		t.Errorf("introduced path[1] mark remains after failure: %#v", path)
	}
	if len(path) != 2 {
		t.Errorf("path after failure = %#v, want exactly the two preexisting entries", path)
	}
}


// TestBinaryObjectNodeSharedMalformedLeafProducesStableErrors verifies two
// distinct parent paths reaching one malformed shared record report the same
// error and independently unwind their recursion marks.
func TestBinaryObjectNodeSharedMalformedLeafProducesStableErrors(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{
		Objects: []lexer.BinaryObject{
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
			{Type: 1, Value: "malformed"},
		},
	}
	start := lexer.Position{Offset: 401, Line: 31, Column: 2}
	end := lexer.Position{Offset: 419, Line: 31, Column: 20}

	paths := []map[int]bool{
		{},
		{},
	}
	var firstError string
	for i, rootIndex := range []int{0, 1} {
		_, err := binaryObjectNode(seq, rootIndex, paths[i], 1, start, end, 8)
		if err == nil {
			t.Fatalf("traversal %d error = nil, want malformed shared leaf error", i)
		}
		if !strings.Contains(err.Error(), "binary integer object has invalid payload") {
			t.Fatalf("traversal %d error = %v, want malformed integer payload", i, err)
		}
		if i == 0 {
			firstError = err.Error()
		} else if err.Error() != firstError {
			t.Errorf("shared leaf errors differ: first %q, second %q", firstError, err.Error())
		}
		if len(paths[i]) != 0 {
			t.Errorf("traversal %d path after failure = %#v, want empty map", i, paths[i])
		}
	}
}


// TestBinaryObjectNodeRejectsNegativeRangesBeforeCycleAndDepthShortcuts
// fixes the validation priority for malformed references on a cycle path.
func TestBinaryObjectNodeRejectsNegativeRangesBeforeCycleAndDepthShortcuts(t *testing.T) {
	position := lexer.Position{Offset: 531, Line: 38, Column: 7}
	tests := []struct {
		name string
		ref  lexer.BinaryArrayReference
		length uint16
		want string
	}{
		{name: "negative offset", ref: lexer.BinaryArrayReference{Offset: -1, Length: 0}, want: "binary array reference has negative offset or length"},
		{name: "negative length with unrepresentable BOS length metadata", ref: lexer.BinaryArrayReference{Offset: 0, Length: -1}, want: "binary array reference length metadata does not match payload"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			seq := &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{
				{Type: 9, Length: tt.length, Value: tt.ref},
			}}
			path := map[int]bool{0: true, 91: true}
			_, err := binaryObjectNode(seq, 0, path, 99, position, position, 1)
			syntaxErr, ok := err.(*SyntaxError)
			if !ok || syntaxErr.Message != tt.want {
				t.Fatalf("binaryObjectNode() error = %#v, want %q before cycle/depth handling", err, tt.want)
			}
			if syntaxErr.Position != position {
				t.Errorf("error position = %+v, want %+v", syntaxErr.Position, position)
			}
			if len(path) != 2 || !path[0] || !path[91] {
				t.Errorf("path changed on pre-traversal validation failure: %#v", path)
			}
		})
	}
}


// TestBinaryObjectNodeRejectsReservedObjectTypes verifies that every currently
// unsupported BOS object type is rejected consistently, independent of its
// otherwise-invalid metadata or payload, without mutating traversal state.
func TestBinaryObjectNodeRejectsReservedObjectTypes(t *testing.T) {
	position := lexer.Position{Offset: 547, Line: 39, Column: 8}
	unsupportedTypes := make([]byte, 0, 247)
	unsupportedTypes = append(unsupportedTypes, 7, 8)
	for objectType := 11; objectType <= 255; objectType++ {
		unsupportedTypes = append(unsupportedTypes, byte(objectType))
	}
	for _, objectType := range unsupportedTypes {
		t.Run(fmt.Sprintf("type-%d", objectType), func(t *testing.T) {
			seq := &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{{
				Type: objectType, Length: ^uint16(0), Value: struct{ Marker string }{Marker: "opaque"},
			}}}
			path := map[int]bool{0: true, 77: false}
			_, err := binaryObjectNode(seq, 0, path, 0, position, position, 8)
			syntaxErr, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("binaryObjectNode() error = %#v, want *SyntaxError", err)
			}
			want := fmt.Sprintf("unsupported binary object type %d", objectType)
			if syntaxErr.Message != want {
				t.Errorf("error message = %q, want %q", syntaxErr.Message, want)
			}
			if syntaxErr.Position != position {
				t.Errorf("error position = %+v, want %+v", syntaxErr.Position, position)
			}
			if len(path) != 2 || !path[0] || path[77] {
				t.Errorf("path changed on unsupported type: %#v", path)
			}
		})
	}
}


// TestParseBOSDecodedPrimitiveObjectsEndToEnd verifies the complete binary
// source -> lexer object table -> parser AST path for the primitive payload
// representations shared by the BOS decoder and materializer.
func TestParseBOSDecodedPrimitiveObjectsEndToEnd(t *testing.T) {
	payload := []byte{
		0, 0, 0, 0, 0, 0, 0, 0, // null
		1, 0, 0, 0, 0xff, 0xff, 0xff, 0xf9, // integer -7
		2, 0, 0, 2, 0, 0, 0, 6, // fixed-point real 6 / 2^2 = 1.5
		4, 0, 0, 0, 0, 0, 0, 1, // boolean true
		10, 0, 0, 0, 0, 0, 0, 0, // mark
	}
	source := append([]byte{128, 5, 0, 44}, payload...)
	tokens, err := lexer.New(source).All()
	if err != nil {
		t.Fatalf("lexer.All() error = %v", err)
	}
	if len(tokens) != 2 || tokens[0].Kind != lexer.BinaryObjectSequence {
		t.Fatalf("lexer tokens = %#v, want one BOS token and EOF", tokens)
	}
	seq, ok := tokens[0].Value.(*lexer.BinaryObjectSequence)
	if !ok || len(seq.Objects) != 5 {
		t.Fatalf("decoded BOS sequence = %#v, want five objects", tokens[0].Value)
	}

	program, err := New(tokens).Parse()
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if len(program.Nodes) != 1 || program.Nodes[0].Kind != ArrayNode {
		t.Fatalf("program nodes = %#v, want one array root", program.Nodes)
	}
	children := program.Nodes[0].Children
	if len(children) != 5 {
		t.Fatalf("root child count = %d, want 5", len(children))
	}
	checks := []struct {
		index int
		kind  lexer.Kind
		value any
	}{
		{index: 0, kind: lexer.Null, value: nil},
		{index: 1, kind: lexer.Integer, value: int64(-7)},
		{index: 2, kind: lexer.Real, value: float64(1.5)},
		{index: 3, kind: lexer.Boolean, value: true},
		{index: 4, kind: lexer.Mark, value: nil},
	}
	for _, check := range checks {
		node := children[check.index]
		if node.Kind != AtomNode || node.Token.Kind != check.kind {
			t.Errorf("child %d kind = %v/%v, want %v/%v", check.index, node.Kind, node.Token.Kind, AtomNode, check.kind)
		}
		if node.Token.Value != check.value {
			t.Errorf("child %d value = %#v, want %#v", check.index, node.Token.Value, check.value)
		}
	}
}


// TestParseBOSCompositeCharacterDataAndArrayReferencesEndToEnd verifies that
// character-data offsets and array-record references survive the complete
// BOS byte stream -> Lexer -> Parser AST pipeline for all four token variants.
func TestParseBOSCompositeCharacterDataAndArrayReferencesEndToEnd(t *testing.T) {
	encodings := []struct {
		name string
		tokenType byte
		little bool
	}{
		{name: "big-endian", tokenType: 128},
		{name: "little-endian", tokenType: 129, little: true},
		{name: "big-endian-native-real", tokenType: 130},
		{name: "little-endian-native-real", tokenType: 131, little: true},
	}
	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			payload := bosParserObject(5, 4, 32, encoding.little) // string "abcd"
			payload = append(payload, bosParserObject(3, 2, 34, encoding.little)...) // name "cd"
			payload = append(payload, bosParserObject(9, 1, 24, encoding.little)...) // array -> record 3
			payload = append(payload, bosParserObject(1, 0, 42, encoding.little)...) // integer 42
			payload = append(payload, 'a', 'b', 'c', 'd')
			source := append([]byte{encoding.tokenType, 3, 0, 40}, payload...)

			program, err := ParseSource(source)
			if err != nil {
				t.Fatalf("ParseSource() error = %v", err)
			}
			if len(program.Nodes) != 1 || program.Nodes[0].Kind != ArrayNode {
				t.Fatalf("program root = %#v, want one array node", program.Nodes)
			}
			children := program.Nodes[0].Children
			if len(children) != 3 {
				t.Fatalf("root child count = %d, want 3", len(children))
			}
			if children[0].Token.Kind != lexer.String || children[0].Token.Value != "abcd" {
				t.Errorf("string node = %#v, want string abcd", children[0])
			}
			if children[1].Token.Kind != lexer.LiteralName || children[1].Token.Value != "cd" {
				t.Errorf("name node = %#v, want literal name cd", children[1])
			}
			array := children[2]
			if array.Kind != ArrayNode || len(array.Children) != 1 ||
				array.Children[0].Token.Kind != lexer.Integer || array.Children[0].Token.Value != int64(42) {
				t.Errorf("referenced array = %#v, want [42]", array)
			}
		})
	}
}


// TestParseBOSEmptyCharacterObjectsAtDataBoundaryEndToEnd checks that zero-length
// String and Name records do not consume or alias the following character data.
func TestParseBOSEmptyCharacterObjectsAtDataBoundaryEndToEnd(t *testing.T) {
	encodings := []struct {
		name string
		tokenType byte
		little bool
	}{
		{name: "big-endian", tokenType: 128},
		{name: "little-endian", tokenType: 129, little: true},
		{name: "big-endian-native-real", tokenType: 130},
		{name: "little-endian-native-real", tokenType: 131, little: true},
	}
	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			payload := bosParserObject(5, 0, 0xffffffff, encoding.little)
			payload = append(payload, bosParserObject(5, 0, 0xffffffff, encoding.little)...)
			payload = append(payload, bosParserObject(3, 1, 24, encoding.little)...)
			payload = append(payload, 'z')
			source := append([]byte{encoding.tokenType, 3, 0, 29}, payload...)

			program, err := ParseSource(source)
			if err != nil {
				t.Fatalf("ParseSource() error = %v", err)
			}
			if len(program.Nodes) != 1 || program.Nodes[0].Kind != ArrayNode {
				t.Fatalf("program root = %#v, want one array node", program.Nodes)
			}
			children := program.Nodes[0].Children
			if len(children) != 3 {
				t.Fatalf("root child count = %d, want 3", len(children))
			}
			wants := []struct {
				kind lexer.Kind
				value string
			}{
				{kind: lexer.String, value: ""},
				{kind: lexer.String, value: ""},
				{kind: lexer.LiteralName, value: "z"},
			}
			for i, want := range wants {
				if children[i].Token.Kind != want.kind || children[i].Token.Value != want.value {
					t.Errorf("child %d = %v/%#v, want %v/%#v", i, children[i].Token.Kind, children[i].Token.Value, want.kind, want.value)
				}
			}
		})
	}
}


func TestParseBOSSharedCharacterStorageEndToEnd(t *testing.T) {
	encodings := []struct {
		name string
		tokenType byte
		little bool
	}{
		{name: "big-endian", tokenType: 128},
		{name: "little-endian", tokenType: 129, little: true},
		{name: "big-endian-native-real", tokenType: 130},
		{name: "little-endian-native-real", tokenType: 131, little: true},
	}
	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			payload := bosParserObject(5, 4, 24, encoding.little)
			payload = append(payload, bosParserObject(5, 4, 24, encoding.little)...)
			payload = append(payload, bosParserObject(3, 2, 26, encoding.little)...)
			payload = append(payload, 'a', 'b', 'c', 'd')
			source := append([]byte{encoding.tokenType, 3, 0, 28}, payload...)

			program, err := ParseSource(source)
			if err != nil {
				t.Fatalf("ParseSource() error = %v", err)
			}
			if len(program.Nodes) != 1 || program.Nodes[0].Kind != ArrayNode {
				t.Fatalf("program root = %#v, want one array node", program.Nodes)
			}
			children := program.Nodes[0].Children
			if len(children) != 3 {
				t.Fatalf("root child count = %d, want 3", len(children))
			}
			wants := []struct {
				kind lexer.Kind
				value string
			}{
				{kind: lexer.String, value: "abcd"},
				{kind: lexer.String, value: "abcd"},
				{kind: lexer.LiteralName, value: "cd"},
			}
			for i, want := range wants {
				if children[i].Token.Kind != want.kind || children[i].Token.Value != want.value {
					t.Errorf("child %d = %v/%#v, want %v/%#v", i, children[i].Token.Kind, children[i].Token.Value, want.kind, want.value)
				}
			}
		})
	}
}



// TestParseBOSMixedCharacterRangesAndSourceSpansEndToEnd exercises
// non-monotonic offsets, overlapping suffixes, and an independent range.
func TestParseBOSMixedCharacterRangesAndSourceSpansEndToEnd(t *testing.T) {
	encodings := []struct {
		name string
		tokenType byte
		little bool
	}{
		{name: "big-endian", tokenType: 128},
		{name: "little-endian", tokenType: 129, little: true},
		{name: "big-endian-native-real", tokenType: 130},
		{name: "little-endian-native-real", tokenType: 131, little: true},
	}
	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			// Record order deliberately differs from character-data order:
			// "wxyz", "xy", "yz" overlap; "ab" is an independent range.
			payload := bosParserObject(5, 4, 38, encoding.little)
			payload = append(payload, bosParserObject(5, 2, 39, encoding.little)...)
			payload = append(payload, bosParserObject(3, 2, 40, encoding.little)...)
			payload = append(payload, bosParserObject(5, 2, 36, encoding.little)...)
			payload = append(payload, 'a', 'b', 'w', 'x', 'y', 'z')
			source := append([]byte{encoding.tokenType, 4, 0, 42}, payload...)

			program, err := ParseSource(source)
			if err != nil {
				t.Fatalf("ParseSource() error = %v", err)
			}
			if len(program.Nodes) != 1 || program.Nodes[0].Kind != ArrayNode {
				t.Fatalf("program root = %#v, want one array node", program.Nodes)
			}
			root := program.Nodes[0]
			if len(root.Children) != 4 {
				t.Fatalf("root child count = %d, want 4", len(root.Children))
			}
			wants := []struct {
				kind lexer.Kind
				value string
			}{
				{kind: lexer.String, value: "wxyz"},
				{kind: lexer.String, value: "xy"},
				{kind: lexer.LiteralName, value: "yz"},
				{kind: lexer.String, value: "ab"},
			}
			for i, want := range wants {
				child := root.Children[i]
				if child.Kind != AtomNode || child.Token.Kind != want.kind || child.Token.Value != want.value || child.Token.Text != want.value {
					t.Errorf("child %d = node %v token %v value %#v text %q, want %v/%q", i, child.Kind, child.Token.Kind, child.Token.Value, child.Token.Text, want.kind, want.value)
				}
				if child.Token.Start != root.Token.Start || child.Token.End != root.Token.End {
					t.Errorf("child %d source span = %+v..%+v, want BOS span %+v..%+v", i, child.Token.Start, child.Token.End, root.Token.Start, root.Token.End)
				}
			}
		})
	}
}



// TestParseBOSMixedEmptyAndNonEmptyCharacterObjectsEndToEnd verifies that
// zero-length records ignore their offsets without disturbing adjacent data.
func TestParseBOSMixedEmptyAndNonEmptyCharacterObjectsEndToEnd(t *testing.T) {
	encodings := []struct {
		name string
		tokenType byte
		little bool
	}{
		{name: "big-endian", tokenType: 128},
		{name: "little-endian", tokenType: 129, little: true},
		{name: "big-endian-native-real", tokenType: 130},
		{name: "little-endian-native-real", tokenType: 131, little: true},
	}
	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			payload := bosParserObject(5, 0, ^uint32(0), encoding.little)
			payload = append(payload, bosParserObject(5, 2, 46, encoding.little)...)
			payload = append(payload, bosParserObject(0x83, 2, 44, encoding.little)...)
			payload = append(payload, bosParserObject(6, 2, 48, encoding.little)...)
			payload = append(payload, bosParserObject(5, 0, 0, encoding.little)...)
			payload = append(payload, 'a', 'b', 'c', 'd', 'e', 'f')
			source := append([]byte{encoding.tokenType, 5, 0, 50}, payload...)

			program, err := ParseSource(source)
			if err != nil {
				t.Fatalf("ParseSource() error = %v", err)
			}
			if len(program.Nodes) != 1 || program.Nodes[0].Kind != ArrayNode {
				t.Fatalf("program root = %#v, want one array node", program.Nodes)
			}
			children := program.Nodes[0].Children
			if len(children) != 5 {
				t.Fatalf("root child count = %d, want 5", len(children))
			}
			wants := []struct {
				kind lexer.Kind
				value string
				executable bool
			}{
				{kind: lexer.String, value: "", executable: false},
				{kind: lexer.String, value: "cd", executable: false},
				{kind: lexer.Name, value: "ab", executable: true},
				{kind: lexer.ImmediatelyEvaluatedName, value: "ef", executable: false},
				{kind: lexer.String, value: "", executable: false},
			}
			for i, want := range wants {
				child := children[i]
				if child.Kind != AtomNode || child.Token.Kind != want.kind || child.Token.Value != want.value || child.Token.Text != want.value || child.Executable != want.executable {
					t.Errorf("child %d = node %v token %v value %#v text %q executable %v, want %v/%q executable %v", i, child.Kind, child.Token.Kind, child.Token.Value, child.Token.Text, child.Executable, want.kind, want.value, want.executable)
				}
			}
		})
	}
}



// TestParseBOSCrossTypeSharedPayloadEndToEnd verifies that a literal Name
// and String can alias the same BOS payload through the public ParseSource API.
func TestParseBOSCrossTypeSharedPayloadEndToEnd(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{name: "big-endian", tokenType: 128},
		{name: "little-endian", tokenType: 129, little: true},
		{name: "big-endian-native-real", tokenType: 130},
		{name: "little-endian-native-real", tokenType: 131, little: true},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			payload := bosParserObject(3, 3, 16, encoding.little)
			payload = append(payload, bosParserObject(5, 3, 16, encoding.little)...)
			payload = append(payload, 'f', 'o', 'o')
			source := append([]byte{encoding.tokenType, 2, 0, 23}, payload...)

			program, err := ParseSource(source)
			if err != nil {
				t.Fatalf("ParseSource() error = %v", err)
			}
			if len(program.Nodes) != 1 || program.Nodes[0].Kind != ArrayNode ||
				!program.Nodes[0].Executable || len(program.Nodes[0].Children) != 2 {
				t.Fatalf("program root = %#v, want executable BOS array with two children", program.Nodes)
			}

			wants := []struct {
				kind       lexer.Kind
				value      string
				executable bool
			}{
				{kind: lexer.LiteralName, value: "foo"},
				{kind: lexer.String, value: "foo"},
			}
			for i, want := range wants {
				node := program.Nodes[0].Children[i]
				if node.Kind != AtomNode || node.Token.Kind != want.kind ||
					node.Token.Value != want.value || node.Token.Text != want.value ||
					node.Executable != want.executable {
					t.Errorf("child %d = %#v, want atom %v value/text %q executable %v",
						i, node, want.kind, want.value, want.executable)
				}
			}

			seq, ok := program.Nodes[0].Token.Value.(*lexer.BinaryObjectSequence)
			if !ok {
				t.Fatalf("BOS root token payload = %T, want *BinaryObjectSequence", program.Nodes[0].Token.Value)
			}
			if seq.TokenType != encoding.tokenType || seq.TopLevelCount != 2 ||
				seq.TotalSize != len(source) || len(seq.Objects) != 2 {
				t.Errorf("retained BOS metadata = %#v", seq)
			}
		})
	}
}

// TestParseBOSIdenticalContainedAndReverseCharacterRangesEndToEnd exercises
// exact aliases, contained views, and non-monotonic record offsets together.
func TestParseBOSIdenticalContainedAndReverseCharacterRangesEndToEnd(t *testing.T) {
	encodings := []struct {
		name string
		tokenType byte
		little bool
	}{
		{name: "big-endian", tokenType: 128},
		{name: "little-endian", tokenType: 129, little: true},
		{name: "big-endian-native-real", tokenType: 130},
		{name: "little-endian-native-real", tokenType: 131, little: true},
	}
	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			payload := bosParserObject(5, 4, 44, encoding.little)
			payload = append(payload, bosParserObject(5, 4, 44, encoding.little)...)
			payload = append(payload, bosParserObject(3, 2, 45, encoding.little)...)
			payload = append(payload, bosParserObject(6, 2, 46, encoding.little)...)
			payload = append(payload, bosParserObject(0x83, 2, 48, encoding.little)...)
			payload = append(payload, 'a', 'b', 'c', 'd', 'e', 'f')
			source := append([]byte{encoding.tokenType, 5, 0, 50}, payload...)

			program, err := ParseSource(source)
			if err != nil {
				t.Fatalf("ParseSource() error = %v", err)
			}
			if len(program.Nodes) != 1 || program.Nodes[0].Kind != ArrayNode {
				t.Fatalf("program root = %#v, want one array node", program.Nodes)
			}
			children := program.Nodes[0].Children
			if len(children) != 5 {
				t.Fatalf("root child count = %d, want 5", len(children))
			}
			wants := []struct {
				kind lexer.Kind
				value string
				executable bool
			}{
				{kind: lexer.String, value: "abcd", executable: false},
				{kind: lexer.String, value: "abcd", executable: false},
				{kind: lexer.LiteralName, value: "bc", executable: false},
				{kind: lexer.ImmediatelyEvaluatedName, value: "cd", executable: false},
				{kind: lexer.Name, value: "ef", executable: true},
			}
			for i, want := range wants {
				child := children[i]
				if child.Kind != AtomNode || child.Token.Kind != want.kind || child.Token.Value != want.value || child.Token.Text != want.value || child.Executable != want.executable {
					t.Errorf("child %d = node %v token %v value %#v text %q executable %v, want %v/%q executable %v", i, child.Kind, child.Token.Kind, child.Token.Value, child.Token.Text, child.Executable, want.kind, want.value, want.executable)
				}
			}
		})
	}
}


// TestNewPreservesZeroLengthSliceViewAliases verifies that zero-length views
// with positive capacity retain their overlapping backing storage in snapshots.
func TestNewPreservesZeroLengthSliceViewAliases(t *testing.T) {
	anyBacking := []any{"head", "zero", "tail", "end"}
	anyEmpty := anyBacking[1:1:4]
	anyTail := anyBacking[2:4]

	byteBacking := []byte("head")
	byteEmpty := byteBacking[1:1:4]
	byteTail := byteBacking[2:4]

	root := []any{anyEmpty, anyTail, byteEmpty, byteTail}
	parser := New([]lexer.Token{
		{Kind: lexer.Null, Value: root},
		{Kind: lexer.EOF},
	})
	snapshot, ok := parser.tokens[0].Value.([]any)
	if !ok || len(snapshot) != 4 {
		t.Fatalf("snapshot root = %#v, want four-element []any", parser.tokens[0].Value)
	}

	snapshotAnyEmpty := snapshot[0].([]any)
	snapshotAnyTail := snapshot[1].([]any)
	if len(snapshotAnyEmpty) != 0 || cap(snapshotAnyEmpty) != 3 {
		t.Fatalf("zero-length []any view len/cap = %d/%d, want 0/3", len(snapshotAnyEmpty), cap(snapshotAnyEmpty))
	}
	if len(snapshotAnyTail) != 2 || cap(snapshotAnyTail) != 2 {
		t.Fatalf("overlapping []any view len/cap = %d/%d, want 2/2", len(snapshotAnyTail), cap(snapshotAnyTail))
	}
	anyExtended := append(snapshotAnyEmpty, "x", "y", "z")
	if len(anyExtended) != 3 || anyExtended[0] != "x" || anyExtended[2] != "z" {
		t.Fatalf("appended []any view = %#v, want [x y z]", anyExtended)
	}
	if snapshotAnyTail[0] != "y" {
		t.Errorf("overlapping []any view first value = %#v, want append-visible y", snapshotAnyTail[0])
	}
	if anyBacking[2] != "tail" {
		t.Errorf("source []any storage changed to %#v, want tail", anyBacking[2])
	}

	snapshotByteEmpty := snapshot[2].([]byte)
	snapshotByteTail := snapshot[3].([]byte)
	if len(snapshotByteEmpty) != 0 || cap(snapshotByteEmpty) != 3 {
		t.Fatalf("zero-length []byte view len/cap = %d/%d, want 0/3", len(snapshotByteEmpty), cap(snapshotByteEmpty))
	}
	if len(snapshotByteTail) != 2 || cap(snapshotByteTail) != 2 {
		t.Fatalf("overlapping []byte view len/cap = %d/%d, want 2/2", len(snapshotByteTail), cap(snapshotByteTail))
	}
	byteExtended := append(snapshotByteEmpty, 'x', 'y', 'z')
	if string(byteExtended) != "xyz" {
		t.Fatalf("appended []byte view = %q, want xyz", byteExtended)
	}
	if snapshotByteTail[0] != 'y' {
		t.Errorf("overlapping []byte view first byte = %q, want append-visible y", snapshotByteTail[0])
	}
	if string(byteBacking) != "head" {
		t.Errorf("source []byte storage changed to %q, want head", byteBacking)
	}
}


// TestNewPreservesNilAndEmptySliceSemantics verifies that zero-capacity slices
// retain nilness when detached into a Parser snapshot.
func TestNewPreservesNilAndEmptySliceSemantics(t *testing.T) {
	var nilAny []any
	emptyAny := make([]any, 0)
	var nilBytes []byte
	emptyBytes := make([]byte, 0)

	root := []any{nilAny, emptyAny, nilBytes, emptyBytes}
	parser := New([]lexer.Token{
		{Kind: lexer.Null, Value: root},
		{Kind: lexer.EOF},
	})
	snapshot, ok := parser.tokens[0].Value.([]any)
	if !ok || len(snapshot) != len(root) {
		t.Fatalf("snapshot root = %#v, want four-element []any", parser.tokens[0].Value)
	}

	if got, ok := snapshot[0].([]any); !ok || got != nil {
		t.Errorf("nil []any snapshot = %#v (%T), want nil []any", snapshot[0], snapshot[0])
	}
	if got, ok := snapshot[1].([]any); !ok || got == nil || len(got) != 0 || cap(got) != 0 {
		t.Errorf("empty []any snapshot = %#v (%T), want non-nil len/cap 0/0", snapshot[1], snapshot[1])
	}
	if got, ok := snapshot[2].([]byte); !ok || got != nil {
		t.Errorf("nil []byte snapshot = %#v (%T), want nil []byte", snapshot[2], snapshot[2])
	}
	if got, ok := snapshot[3].([]byte); !ok || got == nil || len(got) != 0 || cap(got) != 0 {
		t.Errorf("empty []byte snapshot = %#v (%T), want non-nil len/cap 0/0", snapshot[3], snapshot[3])
	}

	if got := root[0].([]any); got != nil {
		t.Errorf("caller-owned nil []any changed: %#v", got)
	}
	if got := root[2].([]byte); got != nil {
		t.Errorf("caller-owned nil []byte changed: %#v", got)
	}
	if got := root[1].([]any); got == nil || len(got) != 0 || cap(got) != 0 {
		t.Errorf("caller-owned empty []any changed: %#v", got)
	}
	if got := root[3].([]byte); got == nil || len(got) != 0 || cap(got) != 0 {
		t.Errorf("caller-owned empty []byte changed: %#v", got)
	}
}


// TestNewKeepsAdjacentSliceRegionsIndependent verifies that slice views whose
// full-capacity ranges only touch at a boundary do not become aliases.
func TestNewKeepsAdjacentSliceRegionsIndependent(t *testing.T) {
	anyBacking := []any{"left", "middle", "edge", "right", "tail"}
	anyLeft := anyBacking[0:1:3]
	anyRight := anyBacking[3:4:5]

	byteBacking := []byte("abcde")
	byteLeft := byteBacking[0:1:3]
	byteRight := byteBacking[3:4:5]

	root := []any{anyLeft, anyRight, byteLeft, byteRight}
	parser := New([]lexer.Token{
		{Kind: lexer.Null, Value: root},
		{Kind: lexer.EOF},
	})
	snapshot, ok := parser.tokens[0].Value.([]any)
	if !ok || len(snapshot) != 4 {
		t.Fatalf("snapshot root = %#v, want four-element []any", parser.tokens[0].Value)
	}

	snapshotAnyLeft := snapshot[0].([]any)
	snapshotAnyRight := snapshot[1].([]any)
	if len(snapshotAnyLeft) != 1 || cap(snapshotAnyLeft) != 3 {
		t.Fatalf("left []any view len/cap = %d/%d, want 1/3", len(snapshotAnyLeft), cap(snapshotAnyLeft))
	}
	if len(snapshotAnyRight) != 1 || cap(snapshotAnyRight) != 2 {
		t.Fatalf("right []any view len/cap = %d/%d, want 1/2", len(snapshotAnyRight), cap(snapshotAnyRight))
	}
	snapshotAnyLeft[:3][2] = "left-boundary-write"
	if snapshotAnyRight[0] != "right" {
		t.Errorf("adjacent []any region changed to %#v, want right", snapshotAnyRight[0])
	}
	if anyBacking[2] != "edge" || anyBacking[3] != "right" {
		t.Errorf("source []any storage changed: %#v", anyBacking)
	}

	snapshotByteLeft := snapshot[2].([]byte)
	snapshotByteRight := snapshot[3].([]byte)
	if len(snapshotByteLeft) != 1 || cap(snapshotByteLeft) != 3 {
		t.Fatalf("left []byte view len/cap = %d/%d, want 1/3", len(snapshotByteLeft), cap(snapshotByteLeft))
	}
	if len(snapshotByteRight) != 1 || cap(snapshotByteRight) != 2 {
		t.Fatalf("right []byte view len/cap = %d/%d, want 1/2", len(snapshotByteRight), cap(snapshotByteRight))
	}
	snapshotByteLeft[:3][2] = 'X'
	if snapshotByteRight[0] != 'd' {
		t.Errorf("adjacent []byte region changed to %q, want d", snapshotByteRight[0])
	}
	if string(byteBacking) != "abcde" {
		t.Errorf("source []byte storage changed to %q, want abcde", byteBacking)
	}
}


// TestNewKeepsAdjacentBOSObjectSliceRegionsIndependent verifies that
// BinaryObjectSequence object slices with adjacent capacity ranges stay
// independent in the Parser snapshot.
func TestNewKeepsAdjacentBOSObjectSliceRegionsIndependent(t *testing.T) {
	backing := []lexer.BinaryObject{
		{Type: 1, Value: int64(10)},
		{Type: 1, Value: int64(20)},
		{Type: 1, Value: int64(30)},
		{Type: 1, Value: int64(40)},
		{Type: 1, Value: int64(50)},
	}
	left := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Objects:       backing[0:1:3],
	}
	right := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Objects:       backing[3:4:5],
	}
	root := []any{left, right}

	parser := New([]lexer.Token{
		{Kind: lexer.Null, Value: root},
		{Kind: lexer.EOF},
	})
	snapshot, ok := parser.tokens[0].Value.([]any)
	if !ok || len(snapshot) != 2 {
		t.Fatalf("snapshot root = %#v, want two-element []any", parser.tokens[0].Value)
	}
	snapshotLeft, ok := snapshot[0].(*lexer.BinaryObjectSequence)
	if !ok || snapshotLeft == nil {
		t.Fatalf("left snapshot sequence = %#v, want non-nil sequence", snapshot[0])
	}
	snapshotRight, ok := snapshot[1].(*lexer.BinaryObjectSequence)
	if !ok || snapshotRight == nil {
		t.Fatalf("right snapshot sequence = %#v, want non-nil sequence", snapshot[1])
	}

	if len(snapshotLeft.Objects) != 1 || cap(snapshotLeft.Objects) != 3 {
		t.Fatalf("left Objects len/cap = %d/%d, want 1/3", len(snapshotLeft.Objects), cap(snapshotLeft.Objects))
	}
	if len(snapshotRight.Objects) != 1 || cap(snapshotRight.Objects) != 2 {
		t.Fatalf("right Objects len/cap = %d/%d, want 1/2", len(snapshotRight.Objects), cap(snapshotRight.Objects))
	}
	leftFull := snapshotLeft.Objects[:cap(snapshotLeft.Objects)]
	rightFull := snapshotRight.Objects[:cap(snapshotRight.Objects)]
	if &leftFull[2] == &rightFull[0] {
		t.Fatal("adjacent snapshot object regions unexpectedly share an element address")
	}

	leftFull[2] = lexer.BinaryObject{Type: 2, Value: float64(99)}
	if rightFull[0].Type != 1 || rightFull[0].Value != int64(40) {
		t.Errorf("right adjacent snapshot record changed to %#v, want original integer 40", rightFull[0])
	}
	if backing[2].Type != 1 || backing[2].Value != int64(30) ||
		backing[3].Type != 1 || backing[3].Value != int64(40) {
		t.Errorf("caller-owned object backing storage changed: %#v", backing)
	}
}


// TestNewPreservesCyclicBOSSequenceIdentity verifies that cyclic BOS sequence
// pointers are cloned as one detached graph with their reference identity intact.
func TestNewPreservesCyclicBOSSequenceIdentity(t *testing.T) {
	a := &lexer.BinaryObjectSequence{TopLevelCount: 1}
	b := &lexer.BinaryObjectSequence{TopLevelCount: 1}
	c := &lexer.BinaryObjectSequence{TopLevelCount: 1}
	a.Objects = []lexer.BinaryObject{{Type: 1, Value: b}}
	b.Objects = []lexer.BinaryObject{{Type: 1, Value: c}}
	c.Objects = []lexer.BinaryObject{{Type: 1, Value: a}}

	root := []any{a, b, c, a}
	parser := New([]lexer.Token{
		{Kind: lexer.Null, Value: root},
		{Kind: lexer.EOF},
	})
	snapshot, ok := parser.tokens[0].Value.([]any)
	if !ok || len(snapshot) != 4 {
		t.Fatalf("snapshot root = %#v, want four-element []any", parser.tokens[0].Value)
	}

	cloneA, ok := snapshot[0].(*lexer.BinaryObjectSequence)
	if !ok || cloneA == nil {
		t.Fatalf("snapshot A = %#v, want non-nil BOS sequence", snapshot[0])
	}
	cloneB, ok := snapshot[1].(*lexer.BinaryObjectSequence)
	if !ok || cloneB == nil {
		t.Fatalf("snapshot B = %#v, want non-nil BOS sequence", snapshot[1])
	}
	cloneC, ok := snapshot[2].(*lexer.BinaryObjectSequence)
	if !ok || cloneC == nil {
		t.Fatalf("snapshot C = %#v, want non-nil BOS sequence", snapshot[2])
	}
	cloneAAgain, ok := snapshot[3].(*lexer.BinaryObjectSequence)
	if !ok || cloneAAgain != cloneA {
		t.Fatalf("repeated snapshot A = %#v, want same pointer %p", snapshot[3], cloneA)
	}
	if cloneA == a || cloneB == b || cloneC == c {
		t.Fatal("snapshot reused a caller-owned BOS sequence pointer")
	}
	if len(cloneA.Objects) != 1 || len(cloneB.Objects) != 1 || len(cloneC.Objects) != 1 {
		t.Fatalf("snapshot object lengths = %d/%d/%d, want 1/1/1",
			len(cloneA.Objects), len(cloneB.Objects), len(cloneC.Objects))
	}

	if got, ok := cloneA.Objects[0].Value.(*lexer.BinaryObjectSequence); !ok || got != cloneB {
		t.Fatalf("A -> B edge = %#v, want cloned B %p", cloneA.Objects[0].Value, cloneB)
	}
	if got, ok := cloneB.Objects[0].Value.(*lexer.BinaryObjectSequence); !ok || got != cloneC {
		t.Fatalf("B -> C edge = %#v, want cloned C %p", cloneB.Objects[0].Value, cloneC)
	}
	if got, ok := cloneC.Objects[0].Value.(*lexer.BinaryObjectSequence); !ok || got != cloneA {
		t.Fatalf("C -> A cycle edge = %#v, want cloned A %p", cloneC.Objects[0].Value, cloneA)
	}

	cloneB.Objects[0].Value = int64(99)
	if got, ok := b.Objects[0].Value.(*lexer.BinaryObjectSequence); !ok || got != c {
		t.Errorf("mutating cloned B changed source B -> C edge: %#v", b.Objects[0].Value)
	}
	if got, ok := a.Objects[0].Value.(*lexer.BinaryObjectSequence); !ok || got != b {
		t.Errorf("source A -> B edge changed: %#v", a.Objects[0].Value)
	}
	if got, ok := c.Objects[0].Value.(*lexer.BinaryObjectSequence); !ok || got != a {
		t.Errorf("source C -> A cycle edge changed: %#v", c.Objects[0].Value)
	}
}


// TestNewPreservesOverlappingBOSObjectSliceRegions verifies that BOS object
// slices with different starts and partially overlapping capacities retain one
// shared, detached backing region in the Parser snapshot.
func TestNewPreservesOverlappingBOSObjectSliceRegions(t *testing.T) {
	nested := []byte("nested")
	backing := []lexer.BinaryObject{
		{Type: 1, Value: int64(10)},
		{Type: 1, Value: int64(20)},
		{Type: 5, Value: nested},
		{Type: 1, Value: int64(40)},
		{Type: 1, Value: int64(50)},
		{Type: 1, Value: int64(60)},
		{Type: 1, Value: int64(70)},
	}
	left := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Objects:       backing[0:1:4],
	}
	right := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Objects:       backing[2:3:7],
	}
	parser := New([]lexer.Token{
		{Kind: lexer.Null, Value: []any{left, right}},
		{Kind: lexer.EOF},
	})

	root, ok := parser.tokens[0].Value.([]any)
	if !ok || len(root) != 2 {
		t.Fatalf("snapshot root = %#v, want two sequence references", parser.tokens[0].Value)
	}
	cloneLeft, ok := root[0].(*lexer.BinaryObjectSequence)
	if !ok || cloneLeft == nil {
		t.Fatalf("left sequence = %#v, want non-nil snapshot", root[0])
	}
	cloneRight, ok := root[1].(*lexer.BinaryObjectSequence)
	if !ok || cloneRight == nil {
		t.Fatalf("right sequence = %#v, want non-nil snapshot", root[1])
	}
	if len(cloneLeft.Objects) != 1 || cap(cloneLeft.Objects) != 4 {
		t.Fatalf("left Objects len/cap = %d/%d, want 1/4",
			len(cloneLeft.Objects), cap(cloneLeft.Objects))
	}
	if len(cloneRight.Objects) != 1 || cap(cloneRight.Objects) != 5 {
		t.Fatalf("right Objects len/cap = %d/%d, want 1/5",
			len(cloneRight.Objects), cap(cloneRight.Objects))
	}

	leftFull := cloneLeft.Objects[:cap(cloneLeft.Objects)]
	rightFull := cloneRight.Objects[:cap(cloneRight.Objects)]
	if &leftFull[2] != &rightFull[0] || &leftFull[3] != &rightFull[1] {
		t.Fatal("overlapping object records do not share the same snapshot addresses")
	}
	if &leftFull[0] == &backing[0] || &rightFull[0] == &backing[2] {
		t.Fatal("snapshot object region still aliases caller-owned backing storage")
	}

	cloneNested, ok := leftFull[2].Value.([]byte)
	if !ok || string(cloneNested) != "nested" {
		t.Fatalf("cloned nested payload = %#v, want []byte(nested)", leftFull[2].Value)
	}
	cloneNested[0] = 'N'
	if string(nested) != "nested" {
		t.Errorf("mutating nested snapshot bytes changed source payload to %q", nested)
	}
	if got := rightFull[0].Value.([]byte)[0]; got != 'N' {
		t.Errorf("overlapping view did not observe shared cloned nested payload: %q", got)
	}

	leftFull[3] = lexer.BinaryObject{Type: 2, Value: float64(99)}
	if rightFull[1].Type != 2 || rightFull[1].Value != float64(99) {
		t.Errorf("overlapping snapshot record not shared: right = %#v", rightFull[1])
	}
	if backing[3].Type != 1 || backing[3].Value != int64(40) {
		t.Errorf("mutating overlapping snapshot record changed source: %#v", backing[3])
	}
	if backing[2].Value.([]byte)[0] != 'n' {
		t.Errorf("nested source bytes changed through snapshot: %q", backing[2].Value)
	}
}


// TestNewPreservesCombinedCyclicOverlappingBOSGraph verifies that sequence
// cycles, partially overlapping object tables, and nested cyclic slices are
// cloned together without losing graph identity or sharing mutable source data.
func TestNewPreservesCombinedCyclicOverlappingBOSGraph(t *testing.T) {
	nestedBytes := []byte("payload")
	nested := make([]any, 3)
	nested[0] = nested
	nested[1] = nestedBytes

	backing := []lexer.BinaryObject{
		{Type: 1}, // A's first record points to B.
		{Type: 1, Value: int64(11)},
		{Type: 1}, // Shared record points back to A.
		{Type: 5, Value: nested},
		{Type: 5, Value: nestedBytes},
		{Type: 1, Value: int64(55)},
		{Type: 1, Value: int64(66)},
	}
	a := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: backing[0:1:4]}
	b := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: backing[2:3:7]}
	backing[0].Value = b
	backing[2].Value = a
	nested[2] = a

	parser := New([]lexer.Token{
		{Kind: lexer.Null, Value: []any{a, b, a}},
		{Kind: lexer.EOF},
	})
	root, ok := parser.tokens[0].Value.([]any)
	if !ok || len(root) != 3 {
		t.Fatalf("snapshot root = %#v, want three references", parser.tokens[0].Value)
	}
	cloneA, ok := root[0].(*lexer.BinaryObjectSequence)
	if !ok || cloneA == nil {
		t.Fatalf("snapshot A = %#v, want non-nil sequence", root[0])
	}
	cloneB, ok := root[1].(*lexer.BinaryObjectSequence)
	if !ok || cloneB == nil {
		t.Fatalf("snapshot B = %#v, want non-nil sequence", root[1])
	}
	if cloneA == a || cloneB == b {
		t.Fatal("snapshot sequence pointers alias caller-owned sequences")
	}
	if again, ok := root[2].(*lexer.BinaryObjectSequence); !ok || again != cloneA {
		t.Fatalf("repeated A reference = %#v, want snapshot A %p", root[2], cloneA)
	}

	aFull := cloneA.Objects[:cap(cloneA.Objects)]
	bFull := cloneB.Objects[:cap(cloneB.Objects)]
	if len(cloneA.Objects) != 1 || cap(cloneA.Objects) != 4 ||
		len(cloneB.Objects) != 1 || cap(cloneB.Objects) != 5 {
		t.Fatalf("snapshot object len/cap = %d/%d and %d/%d, want 1/4 and 1/5",
			len(cloneA.Objects), cap(cloneA.Objects), len(cloneB.Objects), cap(cloneB.Objects))
	}
	if &aFull[2] != &bFull[0] || &aFull[3] != &bFull[1] {
		t.Fatal("overlapping object records do not share snapshot addresses")
	}
	if &aFull[0] == &backing[0] || &bFull[0] == &backing[2] {
		t.Fatal("snapshot object records still alias caller-owned backing storage")
	}

	if edge, ok := aFull[0].Value.(*lexer.BinaryObjectSequence); !ok || edge != cloneB {
		t.Fatalf("A -> B edge = %#v, want snapshot B %p", aFull[0].Value, cloneB)
	}
	if edge, ok := bFull[0].Value.(*lexer.BinaryObjectSequence); !ok || edge != cloneA {
		t.Fatalf("B -> A cycle edge = %#v, want snapshot A %p", bFull[0].Value, cloneA)
	}

	cloneNested, ok := aFull[3].Value.([]any)
	if !ok || len(cloneNested) != 3 {
		t.Fatalf("nested snapshot payload = %#v, want three-element []any", aFull[3].Value)
	}
	if self, ok := cloneNested[0].([]any); !ok || reflect.ValueOf(self).Pointer() != reflect.ValueOf(cloneNested).Pointer() {
		t.Fatal("nested []any self-reference does not close onto its snapshot")
	}
	if edge, ok := cloneNested[2].(*lexer.BinaryObjectSequence); !ok || edge != cloneA {
		t.Fatalf("nested payload -> A edge = %#v, want snapshot A %p", cloneNested[2], cloneA)
	}
	cloneNestedBytes, ok := cloneNested[1].([]byte)
	if !ok || string(cloneNestedBytes) != "payload" {
		t.Fatalf("nested byte payload = %#v, want payload", cloneNested[1])
	}
	if cloneNestedBytes[0] != 'p' {
		t.Fatalf("unexpected initial cloned byte %q", cloneNestedBytes[0])
	}

	cloneNestedBytes[0] = 'P'
	if string(nestedBytes) != "payload" {
		t.Errorf("mutating nested snapshot bytes changed source to %q", nestedBytes)
	}
	if got := bFull[2].Value.([]byte)[0]; got != 'P' {
		t.Errorf("overlapping view does not share nested cloned bytes: %q", got)
	}
	aFull[3] = lexer.BinaryObject{Type: 2, Value: float64(123)}
	if bFull[1].Type != 2 || bFull[1].Value != float64(123) {
		t.Errorf("overlapping object record mutation was not shared: %#v", bFull[1])
	}
	if backing[3].Type != 5 || backing[3].Value.([]any)[1].([]byte)[0] != 'p' {
		t.Errorf("source object record or nested bytes changed: %#v", backing[3])
	}
	if backing[0].Value != b || backing[2].Value != a || nested[0] == nil ||
		reflect.ValueOf(nested[0]).Pointer() != reflect.ValueOf(nested).Pointer() {
		t.Error("caller-owned cyclic sequence/slice graph was modified")
	}
}

// TestParseSourceWithSystemNameResolverPreservesLexicalFailure verifies that
// resolver-aware source parsing does not leak a partial AST when a later
// lexical error follows a successfully decoded binary system-name reference.
func TestParseSourceWithSystemNameResolverPreservesLexicalFailure(t *testing.T) {
	record := []byte{0x83, 0, 0xff, 0xff, 0, 0, 0, 7}
	secondRecord := []byte{0x86, 0, 0xff, 0xff, 0, 0, 0, 8}
	payload := append(record, secondRecord...)
	source := append([]byte{128, 2, 0, 20}, payload...)
	source = append(source, '(')
	var calls []uint32
	resolver := lexer.SystemNameResolverFunc(func(index uint32) (string, bool) {
		calls = append(calls, index)
		return "resolved", true
	})

	program, err := ParseSourceWithSystemNameResolver(source, resolver)
	if program != nil {
		t.Fatalf("program = %#v, want nil when lexing fails after a BOS reference", program)
	}
	lexErr, ok := err.(*lexer.LexError)
	if !ok {
		t.Fatalf("error = %#v (%T), want *lexer.LexError", err, err)
	}
	wantPosition := (lexer.Position{Offset: len(source) - 1, Line: 1, Column: len(source)})
	if lexErr.Position != wantPosition {
		t.Errorf("lexical error position = %+v, want %+v", lexErr.Position, wantPosition)
	}
	if lexErr.Message != "unterminated string" {
		t.Errorf("lexical error message = %q, want %q", lexErr.Message, "unterminated string")
	}
	if len(calls) != 2 || calls[0] != 7 || calls[1] != 8 {
		t.Errorf("resolver calls = %v, want exactly [7 8]", calls)
	}
}

// TestParseSourceNilResolverMatchesDefaultAPI verifies that explicitly passing
// a nil resolver is equivalent to ParseSource and preserves all unresolved BOS
// name-reference attributes.
func TestParseSourceNilResolverMatchesDefaultAPI(t *testing.T) {
	record := func(objectType byte, executable bool, index byte) []byte {
		first := objectType
		if executable {
			first |= 0x80
		}
		return []byte{first, 0, 0xff, 0xff, 0, 0, 0, index}
	}
	payload := append(record(3, true, 7), record(3, false, 8)...)
	payload = append(payload, record(6, true, 9)...)
	source := append([]byte{128, 3, 0, 28}, payload...)

	defaultProgram, err := ParseSource(source)
	if err != nil {
		t.Fatalf("ParseSource() error = %v", err)
	}
	nilResolverProgram, err := ParseSourceWithSystemNameResolver(source, nil)
	if err != nil {
		t.Fatalf("ParseSourceWithSystemNameResolver(nil) error = %v", err)
	}
	if !reflect.DeepEqual(nilResolverProgram, defaultProgram) {
		t.Fatalf("nil-resolver program = %#v, ParseSource program = %#v; want deeply equal ASTs", nilResolverProgram, defaultProgram)
	}
	if len(nilResolverProgram.Nodes) != 1 || len(nilResolverProgram.Nodes[0].Children) != 3 {
		t.Fatalf("program = %#v, want one BOS array with three children", nilResolverProgram)
	}
	want := []struct {
		kind       lexer.Kind
		index      uint32
		literal    bool
		executable bool
	}{
		{kind: lexer.EncodedName, index: 7, literal: false, executable: true},
		{kind: lexer.EncodedName, index: 8, literal: true, executable: false},
		{kind: lexer.ImmediatelyEvaluatedName, index: 9, literal: false, executable: false},
	}
	for i, expected := range want {
		child := nilResolverProgram.Nodes[0].Children[i]
		encoded, ok := child.Token.Value.(lexer.EncodedSystemName)
		if !ok {
			t.Fatalf("child %d payload = %#v (%T), want EncodedSystemName", i, child.Token.Value, child.Token.Value)
		}
		if child.Kind != AtomNode || child.Token.Kind != expected.kind || encoded.Index != expected.index || encoded.Literal != expected.literal || child.Executable != expected.executable {
			t.Errorf("child %d = %#v, encoded=%#v; want kind=%v index=%d literal=%v executable=%v", i, child, encoded, expected.kind, expected.index, expected.literal, expected.executable)
		}
	}
}

// TestParseSourceWithSystemNameResolverMixedOutcomes verifies resolved and
// unresolved BOS name references coexist in one source-level parse.
func TestParseSourceWithSystemNameResolverMixedOutcomes(t *testing.T) {
	record := func(objectType byte, executable bool, index byte) []byte {
		first := objectType
		if executable {
			first |= 0x80
		}
		return []byte{first, 0, 0xff, 0xff, 0, 0, 0, index}
	}
	payload := append(record(3, true, 7), record(3, false, 8)...)
	payload = append(payload, record(6, true, 9)...)
	source := append([]byte{128, 3, 0, 28}, payload...)
	var calls []uint32
	resolver := lexer.SystemNameResolverFunc(func(index uint32) (string, bool) {
		calls = append(calls, index)
		switch index {
		case 7:
			return "known", true
		case 9:
			return "immediate", true
		default:
			return "", false
		}
	})

	program, err := ParseSourceWithSystemNameResolver(source, resolver)
	if err != nil {
		t.Fatalf("ParseSourceWithSystemNameResolver() error = %v", err)
	}
	if !reflect.DeepEqual(calls, []uint32{7, 8, 9}) {
		t.Fatalf("resolver calls = %v, want [7 8 9] in source order", calls)
	}
	if program == nil || len(program.Nodes) != 1 || len(program.Nodes[0].Children) != 3 {
		t.Fatalf("program = %#v, want one BOS array with three children", program)
	}
	children := program.Nodes[0].Children
	if children[0].Token.Kind != lexer.Name || children[0].Token.Value != "known" || !children[0].Executable {
		t.Errorf("resolved Type 3 name = %#v, want executable /known", children[0])
	}
	encoded, ok := children[1].Token.Value.(lexer.EncodedSystemName)
	if !ok {
		t.Fatalf("unresolved Type 3 payload = %#v (%T), want EncodedSystemName", children[1].Token.Value, children[1].Token.Value)
	}
	if children[1].Token.Kind != lexer.EncodedName || encoded.Index != 8 || !encoded.Literal || children[1].Executable {
		t.Errorf("unresolved Type 3 name = %#v, encoded=%#v; want literal unresolved index 8", children[1], encoded)
	}
	if children[2].Token.Kind != lexer.ImmediatelyEvaluatedName || children[2].Token.Value != "immediate" || children[2].Executable {
		t.Errorf("resolved Type 6 name = %#v, want non-executable immediately evaluated name", children[2])
	}
}

// TestParseSourceWithSystemNameResolverRepeatedIndexIsPerOccurrence verifies
// repeated BOS references are resolved independently during source parsing,
// including a successful empty-string result.
func TestParseSourceWithSystemNameResolverRepeatedIndexIsPerOccurrence(t *testing.T) {
	const index = byte(42)
	record := func(objectType byte) []byte {
		return []byte{objectType, 0, 0xff, 0xff, 0, 0, 0, index}
	}
	payload := append(record(3), record(6)...)
	source := append([]byte{128, 2, 0, 20}, payload...)
	var calls []uint32
	resolver := lexer.SystemNameResolverFunc(func(got uint32) (string, bool) {
		calls = append(calls, got)
		switch len(calls) {
		case 1:
			return "", true
		case 2:
			return "second", true
		default:
			return "unexpected", true
		}
	})

	program, err := ParseSourceWithSystemNameResolver(source, resolver)
	if err != nil {
		t.Fatalf("ParseSourceWithSystemNameResolver() error = %v", err)
	}
	if !reflect.DeepEqual(calls, []uint32{42, 42}) {
		t.Fatalf("resolver calls = %v, want two independent calls for index 42", calls)
	}
	if program == nil || len(program.Nodes) != 1 || len(program.Nodes[0].Children) != 2 {
		t.Fatalf("program = %#v, want one BOS array with two children", program)
	}
	first, second := program.Nodes[0].Children[0], program.Nodes[0].Children[1]
	if first.Kind != AtomNode || first.Token.Kind != lexer.LiteralName || first.Token.Value != "" || first.Executable {
		t.Errorf("first resolved empty name = %#v, want literal empty name", first)
	}
	if second.Kind != AtomNode || second.Token.Kind != lexer.ImmediatelyEvaluatedName || second.Token.Value != "second" || second.Executable {
		t.Errorf("second resolved Type 6 name = %#v, want non-executable immediately evaluated name", second)
	}
}

// TestParseSourceWithSystemNameResolverBOSByteOrderEquivalence verifies
// equivalent BOS name records produce identical ASTs across all normal
// byte-order/header variants.
func TestParseSourceWithSystemNameResolverBOSByteOrderEquivalence(t *testing.T) {
	encodings := []struct {
		name string
		tokenType byte
		little bool
	}{
		{name: "big-endian", tokenType: 128},
		{name: "little-endian", tokenType: 129, little: true},
		{name: "big-endian-native-real", tokenType: 130},
		{name: "little-endian-native-real", tokenType: 131, little: true},
	}
	var baseline *Program
	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			put16 := func(dst []byte, value uint16) {
				if encoding.little { binary.LittleEndian.PutUint16(dst, value) } else { binary.BigEndian.PutUint16(dst, value) }
			}
			put32 := func(dst []byte, value uint32) {
				if encoding.little { binary.LittleEndian.PutUint32(dst, value) } else { binary.BigEndian.PutUint32(dst, value) }
			}
			record := func(objectType byte, flags byte, index uint32) []byte {
				out := make([]byte, 8)
				out[0] = objectType | flags
				put16(out[2:4], 0xffff)
				put32(out[4:8], index)
				return out
			}
			payload := append(record(3, 0x80, 17), record(3, 0, 18)...)
			payload = append(payload, record(6, 0, 19)... )
			source := []byte{encoding.tokenType, 3, 0, 0}
			put16(source[2:4], uint16(4+len(payload)))
			source = append(source, payload...)
			var calls []uint32
			resolver := lexer.SystemNameResolverFunc(func(index uint32) (string, bool) {
				calls = append(calls, index)
				return fmt.Sprintf("name-%d", index), true
			})
			program, err := ParseSourceWithSystemNameResolver(source, resolver)
			if err != nil { t.Fatalf("ParseSourceWithSystemNameResolver() error = %v", err) }
			if !reflect.DeepEqual(calls, []uint32{17, 18, 19}) { t.Fatalf("resolver calls = %v, want [17 18 19]", calls) }
			if program == nil || len(program.Nodes) != 1 || len(program.Nodes[0].Children) != 3 {
				t.Fatalf("program = %#v, want one BOS node with three children", program)
			}
			children := program.Nodes[0].Children
			if children[0].Token.Kind != lexer.Name || !children[0].Executable || children[0].Token.Value != "name-17" {
				t.Errorf("Type 3 executable child = %#v", children[0])
			}
			if children[1].Token.Kind != lexer.LiteralName || children[1].Executable || children[1].Token.Value != "name-18" {
				t.Errorf("Type 3 literal child = %#v", children[1])
			}
			if children[2].Token.Kind != lexer.ImmediatelyEvaluatedName || children[2].Executable || children[2].Token.Value != "name-19" {
				t.Errorf("Type 6 child = %#v", children[2])
			}
			if baseline == nil { baseline = program } else if !reflect.DeepEqual(program, baseline) {
				t.Errorf("AST differs from %s encoding", encodings[0].name)
			}
		})
	}
}

// TestParseSourceBOSInlineUTF8PayloadMetadata verifies inline name and string
// offsets/byte lengths survive binary decoding and AST construction.
func TestParseSourceBOSInlineUTF8PayloadMetadata(t *testing.T) {
	name := []byte("é")
	value := []byte("🙂")
	payload := make([]byte, 16)
	payload[0] = 0x83 // executable Type 3 name
	binary.BigEndian.PutUint16(payload[2:4], uint16(len(name)))
	binary.BigEndian.PutUint32(payload[4:8], 16)
	payload[8] = 5 // literal Type 5 string
	binary.BigEndian.PutUint16(payload[10:12], uint16(len(value)))
	binary.BigEndian.PutUint32(payload[12:16], 18)
	payload = append(payload, name...)
	payload = append(payload, value...)
	source := []byte{128, 2, 0, 0}
	binary.BigEndian.PutUint16(source[2:4], uint16(4+len(payload)))
	source = append(source, payload...)

	program, err := ParseSource(source)
	if err != nil {
		t.Fatalf("ParseSource() error = %v", err)
	}
	if program == nil || len(program.Nodes) != 2 {
		t.Fatalf("program = %#v, want two top-level nodes", program)
	}
	nameNode, stringNode := program.Nodes[0], program.Nodes[1]
	if nameNode.Kind != AtomNode || nameNode.Token.Kind != lexer.Name || nameNode.Token.Value != string(name) || !nameNode.Executable {
		t.Errorf("inline UTF-8 name node = %#v, want executable Name %q", nameNode, string(name))
	}
	if stringNode.Kind != AtomNode || stringNode.Token.Kind != lexer.String || stringNode.Token.Value != string(value) || stringNode.Executable {
		t.Errorf("inline UTF-8 string node = %#v, want literal String %q", stringNode, string(value))
	}
	if nameNode.Token.Start.Offset != 0 || stringNode.Token.Start.Offset != 0 {
		t.Errorf("BOS child source starts = %d and %d, want BOS start offset 0", nameNode.Token.Start.Offset, stringNode.Token.Start.Offset)
	}
}

// TestParseSourceBOSOutOfOrderInlineStringOffsets verifies BOS inline payload
// offsets are independent of object-record order and do not reorder AST nodes.
func TestParseSourceBOSOutOfOrderInlineStringOffsets(t *testing.T) {
	firstPayload := []byte("first")
	secondPayload := []byte("second")
	payload := make([]byte, 16+len(firstPayload)+len(secondPayload))
	payload[0] = 5
	binary.BigEndian.PutUint16(payload[2:4], uint16(len(firstPayload)))
	binary.BigEndian.PutUint32(payload[4:8], 16+uint32(len(secondPayload)))
	payload[8] = 5
	binary.BigEndian.PutUint16(payload[10:12], uint16(len(secondPayload)))
	binary.BigEndian.PutUint32(payload[12:16], 16)
	copy(payload[16:], secondPayload)
	copy(payload[16+len(secondPayload):], firstPayload)
	source := []byte{128, 2, 0, 0}
	binary.BigEndian.PutUint16(source[2:4], uint16(4+len(payload)))
	source = append(source, payload...)

	program, err := ParseSource(source)
	if err != nil {
		t.Fatalf("ParseSource() error = %v", err)
	}
	if program == nil || len(program.Nodes) != 2 {
		t.Fatalf("program = %#v, want two top-level string nodes", program)
	}
	for i, want := range []string{"first", "second"} {
		node := program.Nodes[i]
		if node.Kind != AtomNode || node.Token.Kind != lexer.String || node.Token.Value != want || node.Executable {
			t.Errorf("node %d = %#v, want literal string %q", i, node, want)
		}
	}
}

// TestParseSourceBOSSharedInlinePayloadAcrossObjectTypes verifies that distinct
// BOS object records may share one inline byte range without losing AST semantics.
func TestParseSourceBOSSharedInlinePayloadAcrossObjectTypes(t *testing.T) {
	shared := []byte("shared")
	payload := make([]byte, 16+len(shared))
	payload[0] = 0x83 // executable Type 3 inline name
	binary.BigEndian.PutUint16(payload[2:4], uint16(len(shared)))
	binary.BigEndian.PutUint32(payload[4:8], 16)
	payload[8] = 5 // literal Type 5 inline string
	binary.BigEndian.PutUint16(payload[10:12], uint16(len(shared)))
	binary.BigEndian.PutUint32(payload[12:16], 16)
	copy(payload[16:], shared)
	source := []byte{128, 2, 0, 0}
	binary.BigEndian.PutUint16(source[2:4], uint16(4+len(payload)))
	source = append(source, payload...)

	program, err := ParseSource(source)
	if err != nil {
		t.Fatalf("ParseSource() error = %v", err)
	}
	if program == nil || len(program.Nodes) != 2 {
		t.Fatalf("program = %#v, want two top-level nodes", program)
	}
	nameNode, stringNode := program.Nodes[0], program.Nodes[1]
	if nameNode.Kind != AtomNode || nameNode.Token.Kind != lexer.Name || nameNode.Token.Value != string(shared) || !nameNode.Executable {
		t.Errorf("shared inline name node = %#v, want executable Name %q", nameNode, shared)
	}
	if stringNode.Kind != AtomNode || stringNode.Token.Kind != lexer.String || stringNode.Token.Value != string(shared) || stringNode.Executable {
		t.Errorf("shared inline string node = %#v, want literal String %q", stringNode, shared)
	}
}

// TestParseSourceBOSNestedArraysWithInlinePayloads verifies nested array
// references can contain inline strings and names without losing AST structure.
func TestParseSourceBOSNestedArraysWithInlinePayloads(t *testing.T) {
	payload := bosParserObject(9, 2, 8, false) // root -> records 1 and 2
	payload = append(payload, bosParserObject(9, 2, 16, false)...) // nested -> records 2 and 3
	payload = append(payload, bosParserObject(5, 3, 40, false)...) // inline string
	payload = append(payload, bosParserObject(3, 1, 43, false)...) // inline literal name
	payload = append(payload, bosParserObject(1, 0, 99, false)...) // unrelated record
	payload = append(payload, 'a', 'b', 'c', 'x')
	source := append([]byte{128, 1, 0, 48}, payload...)

	program, err := ParseSource(source)
	if err != nil {
		t.Fatalf("ParseSource() error = %v", err)
	}
	if program == nil || len(program.Nodes) != 1 || program.Nodes[0].Kind != ArrayNode {
		t.Fatalf("program = %#v, want one root array", program)
	}
	root := program.Nodes[0]
	if len(root.Children) != 2 || root.Children[0].Kind != ArrayNode {
		t.Fatalf("root children = %#v, want nested array and string", root.Children)
	}
	nested := root.Children[0]
	if len(nested.Children) != 2 {
		t.Fatalf("nested children = %#v, want string and literal name", nested.Children)
	}
	stringNode, nameNode := nested.Children[0], nested.Children[1]
	if stringNode.Token.Kind != lexer.String || stringNode.Token.Value != "abc" || stringNode.Executable {
		t.Errorf("nested string = %#v, want literal String abc", stringNode)
	}
	if nameNode.Token.Kind != lexer.LiteralName || nameNode.Token.Value != "x" || nameNode.Executable {
		t.Errorf("nested name = %#v, want literal Name x", nameNode)
	}
	if root.Children[1].Token.Kind != lexer.String || root.Children[1].Token.Value != "abc" {
		t.Errorf("root sibling = %#v, want shared string abc", root.Children[1])
	}
}


// TestParseSourceWithSystemNameResolverNestedBOSArrays verifies system-name
// references are resolved in traversal order when they are nested in BOS arrays.
func TestParseSourceWithSystemNameResolverNestedBOSArrays(t *testing.T) {
	record := func(objectType byte, executable bool, index uint32) []byte {
		first := objectType
		if executable {
			first |= 0x80
		}
		out := make([]byte, 8)
		out[0] = first
		binary.BigEndian.PutUint16(out[2:4], 0xffff)
		binary.BigEndian.PutUint32(out[4:8], index)
		return out
	}
	payload := bosParserObject(9, 1, 8, false) // root -> nested array record
	payload = append(payload, bosParserObject(9, 3, 16, false)...) // nested -> three name records
	payload = append(payload, record(3, true, 17)...)
	payload = append(payload, record(3, false, 18)...)
	payload = append(payload, record(6, true, 19)...)
	source := []byte{128, 1, 0, 0}
	binary.BigEndian.PutUint16(source[2:4], uint16(4+len(payload)))
	source = append(source, payload...)

	var calls []uint32
	resolver := lexer.SystemNameResolverFunc(func(index uint32) (string, bool) {
		calls = append(calls, index)
		return fmt.Sprintf("nested-%d", index), true
	})
	program, err := ParseSourceWithSystemNameResolver(source, resolver)
	if err != nil {
		t.Fatalf("ParseSourceWithSystemNameResolver() error = %v", err)
	}
	if !reflect.DeepEqual(calls, []uint32{17, 18, 19}) {
		t.Fatalf("resolver calls = %v, want [17 18 19] in nested traversal order", calls)
	}
	if program == nil || len(program.Nodes) != 1 || program.Nodes[0].Kind != ArrayNode || len(program.Nodes[0].Children) != 1 {
		t.Fatalf("program = %#v, want one root array with one nested array", program)
	}
	nested := program.Nodes[0].Children[0]
	if nested.Kind != ArrayNode || len(nested.Children) != 3 {
		t.Fatalf("nested node = %#v, want three resolved name children", nested)
	}
	children := nested.Children
	if children[0].Token.Kind != lexer.Name || children[0].Token.Value != "nested-17" || !children[0].Executable {
		t.Errorf("nested executable Type 3 name = %#v", children[0])
	}
	if children[1].Token.Kind != lexer.LiteralName || children[1].Token.Value != "nested-18" || children[1].Executable {
		t.Errorf("nested literal Type 3 name = %#v", children[1])
	}
	if children[2].Token.Kind != lexer.ImmediatelyEvaluatedName || children[2].Token.Value != "nested-19" || children[2].Executable {
		t.Errorf("nested Type 6 name = %#v", children[2])
	}
}


// TestParseSourceWithSystemNameResolverSharedNestedBOSReference verifies a
// shared BOS name record is resolved independently through each nested array path.
func TestParseSourceWithSystemNameResolverSharedNestedBOSReference(t *testing.T) {
	payload := bosParserObject(9, 2, 8, false)  // root -> records 1 and 2
	payload = append(payload, bosParserObject(9, 1, 24, false)...) // record 1 -> record 3
	payload = append(payload, bosParserObject(9, 1, 24, false)...) // record 2 -> record 3
	name := bosParserObject(3, 0xffff, 77, false)
	payload = append(payload, name...)
	source := []byte{128, 1, 0, 0}
	binary.BigEndian.PutUint16(source[2:4], uint16(4+len(payload)))
	source = append(source, payload...)

	var calls []uint32
	resolver := lexer.SystemNameResolverFunc(func(index uint32) (string, bool) {
		calls = append(calls, index)
		if len(calls) == 1 {
			return "first-occurrence", true
		}
		return "second-occurrence", true
	})
	program, err := ParseSourceWithSystemNameResolver(source, resolver)
	if err != nil {
		t.Fatalf("ParseSourceWithSystemNameResolver() error = %v", err)
	}
	if !reflect.DeepEqual(calls, []uint32{77, 77}) {
		t.Fatalf("resolver calls = %v, want shared object index 77 resolved twice", calls)
	}
	if program == nil || len(program.Nodes) != 1 || program.Nodes[0].Kind != ArrayNode || len(program.Nodes[0].Children) != 2 {
		t.Fatalf("program = %#v, want root array with two nested paths", program)
	}
	first, second := program.Nodes[0].Children[0], program.Nodes[0].Children[1]
	if first.Kind != ArrayNode || len(first.Children) != 1 {
		t.Fatalf("first nested path = %#v, want one child", first)
	}
	if second.Kind != ArrayNode || len(second.Children) != 1 {
		t.Fatalf("second nested path = %#v, want one child", second)
	}
	firstName, secondName := first.Children[0], second.Children[0]
	if firstName.Token.Kind != lexer.Name || firstName.Token.Value != "first-occurrence" || !firstName.Executable {
		t.Errorf("first shared-name occurrence = %#v, want executable first-occurrence", firstName)
	}
	if secondName.Token.Kind != lexer.Name || secondName.Token.Value != "second-occurrence" || !secondName.Executable {
		t.Errorf("second shared-name occurrence = %#v, want executable second-occurrence", secondName)
	}
}


// TestParseSourceBOSInsideDictionaryPreservesFollowingOperands verifies a
// source-level BOS value does not disturb dictionary operand ordering or siblings.
func TestParseSourceBOSInsideDictionaryPreservesFollowingOperands(t *testing.T) {
	source := append([]byte("<< /payload "), byte(128), 1, 0, 12)
	source = append(source, bosParserObject(1, 0, 7, false)...)
	source = append(source, []byte(" /tail 9 >>")...)

	program, err := ParseSource(source)
	if err != nil {
		t.Fatalf("ParseSource() error = %v", err)
	}
	if program == nil || len(program.Nodes) != 1 || program.Nodes[0].Kind != DictionaryNode {
		t.Fatalf("program = %#v, want one dictionary node", program)
	}
	dict := program.Nodes[0]
	if len(dict.Children) != 4 {
		t.Fatalf("dictionary operands = %d, want 4: %#v", len(dict.Children), dict.Children)
	}
	if dict.Children[0].Token.Kind != lexer.LiteralName || dict.Children[0].Token.Value != "payload" {
		t.Errorf("first dictionary key = %#v, want literal name payload", dict.Children[0])
	}
	bos := dict.Children[1]
	if bos.Kind != ArrayNode || len(bos.Children) != 1 {
		t.Fatalf("BOS dictionary value = %#v, want one-element array", bos)
	}
	if bos.Children[0].Kind != AtomNode || bos.Children[0].Token.Kind != lexer.Integer || bos.Children[0].Token.Value != int64(7) {
		t.Errorf("BOS dictionary value child = %#v, want integer 7", bos.Children[0])
	}
	if dict.Children[2].Token.Kind != lexer.LiteralName || dict.Children[2].Token.Value != "tail" {
		t.Errorf("following dictionary key = %#v, want literal name tail", dict.Children[2])
	}
	if dict.Children[3].Kind != AtomNode || dict.Children[3].Token.Kind != lexer.Integer || dict.Children[3].Token.Value != int64(9) {
		t.Errorf("following dictionary value = %#v, want integer 9", dict.Children[3])
	}
}


// TestNestedDictionaryArrayBOSFailureRestoresNonZeroEntryState verifies a
// malformed BOS deep inside a Dictionary restores every enclosing frame to
// the caller's non-zero cursor and depth.
func TestNestedDictionaryArrayBOSFailureRestoresNonZeroEntryState(t *testing.T) {
	bosPosition := lexer.Position{Offset: 23, Line: 2, Column: 8}
	tokens := []lexer.Token{
		{Kind: lexer.Integer, Value: int64(99)}, // already-consumed prefix
		{Kind: lexer.ArrayStart, Start: lexer.Position{Offset: 1, Line: 1, Column: 2}},
			{Kind: lexer.DictionaryStart, Start: lexer.Position{Offset: 3, Line: 1, Column: 4}},
		{Kind: lexer.LiteralName, Text: "/before", Value: "before", Start: lexer.Position{Offset: 4, Line: 1, Column: 5}},
		{Kind: lexer.BinaryObjectSequence, Start: bosPosition, Value: &lexer.BinaryObjectSequence{
			TopLevelCount: 1,
			Objects:       []lexer.BinaryObject{{Type: 1, Value: "malformed integer payload"}},
		}},
		{Kind: lexer.DictionaryEnd},
		{Kind: lexer.ArrayEnd},
		{Kind: lexer.EOF},
	}

	p := New(tokens)
	p.pos = 1
	p.depth = 1
	entryPos, entryDepth := p.pos, p.depth

	for attempt := 1; attempt <= 2; attempt++ {
		_, err := p.parseComposite(ArrayNode, lexer.ArrayEnd)
		syntaxErr, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("attempt %d parseComposite() error = %T (%v), want *SyntaxError", attempt, err, err)
		}
		if syntaxErr.Message != "binary integer object has invalid payload" {
			t.Errorf("attempt %d error message = %q, want malformed BOS integer payload", attempt, syntaxErr.Message)
		}
		if syntaxErr.Position != bosPosition {
			t.Errorf("attempt %d error position = %+v, want BOS position %+v", attempt, syntaxErr.Position, bosPosition)
		}
		if p.pos != entryPos {
			t.Errorf("attempt %d cursor after nested failure = %d, want entry cursor %d", attempt, p.pos, entryPos)
		}
		if p.depth != entryDepth {
			t.Errorf("attempt %d depth after nested failure = %d, want entry depth %d", attempt, p.depth, entryDepth)
		}
		current, ok := p.current()
		if !ok || current.Kind != lexer.ArrayStart {
			t.Errorf("attempt %d current token = %#v, ok=%v; want original ArrayStart", attempt, current, ok)
		}
	}
}


// TestParseRepeatedBOSTokensResetCycleExpansionState verifies separate BOS
// tokens that share one cyclic object sequence expand independently and keep
// the source span belonging to each token occurrence.
func TestParseRepeatedBOSTokensResetCycleExpansionState(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Objects: []lexer.BinaryObject{
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 0, Length: 1}},
		},
	}
	firstStart := lexer.Position{Offset: 10, Line: 2, Column: 3}
	firstEnd := lexer.Position{Offset: 18, Line: 2, Column: 11}
	secondStart := lexer.Position{Offset: 40, Line: 4, Column: 5}
	secondEnd := lexer.Position{Offset: 48, Line: 4, Column: 13}
	p := New([]lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: seq, Start: firstStart, End: firstEnd},
		{Kind: lexer.BinaryObjectSequence, Value: seq, Start: secondStart, End: secondEnd},
		{Kind: lexer.EOF},
	})

	program, err := p.Parse()
	if err != nil {
		t.Fatalf("Parse() error = %v, want success", err)
	}
	if program == nil || len(program.Nodes) != 2 {
		t.Fatalf("program = %#v, want two independent BOS token nodes", program)
	}

	firstWrapper, secondWrapper := program.Nodes[0], program.Nodes[1]
	for i, wrapper := range []Node{firstWrapper, secondWrapper} {
		if wrapper.Kind != ArrayNode || len(wrapper.Children) != 1 {
			t.Fatalf("wrapper %d = %#v, want one root array", i, wrapper)
		}
		root := wrapper.Children[0]
		if root.Kind != ArrayNode || len(root.Children) != 1 {
			t.Fatalf("wrapper %d root = %#v, want one cycle-closing child", i, root)
		}
		cycle := root.Children[0]
		if cycle.Kind != ArrayNode || len(cycle.Children) != 0 {
			t.Fatalf("wrapper %d cycle closure = %#v, want finite empty array leaf", i, cycle)
		}
	}

	if firstWrapper.Token.Start != firstStart || firstWrapper.Token.End != firstEnd {
		t.Errorf("first wrapper span = %+v..%+v, want %+v..%+v", firstWrapper.Token.Start, firstWrapper.Token.End, firstStart, firstEnd)
	}
	if secondWrapper.Token.Start != secondStart || secondWrapper.Token.End != secondEnd {
		t.Errorf("second wrapper span = %+v..%+v, want %+v..%+v", secondWrapper.Token.Start, secondWrapper.Token.End, secondStart, secondEnd)
	}

	firstCycle := &firstWrapper.Children[0].Children[0]
	secondCycle := &secondWrapper.Children[0].Children[0]
	if firstCycle == secondCycle {
		t.Fatal("separate BOS tokens unexpectedly share materialized cycle nodes")
	}
	firstCycle.Token.Text = "mutated-first-token"
	if secondCycle.Token.Text == "mutated-first-token" {
		t.Fatal("mutating first BOS expansion changed the second expansion")
	}
	if p.pos != 2 || p.depth != 0 {
		t.Errorf("parser state after success = pos %d depth %d, want 2/0", p.pos, p.depth)
	}
}


// TestParseOverlappingBOSTokensIsolatesSuccessFromLaterFailure verifies that
// sequential BOS tokens backed by overlapping object-table views do not let a
// later malformed record corrupt an earlier successful AST or cursor state.
func TestParseOverlappingBOSTokensIsolatesSuccessFromLaterFailure(t *testing.T) {
	backing := []lexer.BinaryObject{
		{Type: 1, Value: int64(73)},
		{Type: 1, Value: "malformed second-token integer"},
	}
	firstSequence := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Objects:       backing[0:1:2],
	}
	secondSequence := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Objects:       backing[1:2:2],
	}
	firstStart := lexer.Position{Offset: 12, Line: 2, Column: 4}
	firstEnd := lexer.Position{Offset: 20, Line: 2, Column: 12}
	secondStart := lexer.Position{Offset: 35, Line: 4, Column: 6}
	secondEnd := lexer.Position{Offset: 43, Line: 4, Column: 14}
	p := New([]lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: firstSequence, Start: firstStart, End: firstEnd},
		{Kind: lexer.BinaryObjectSequence, Value: secondSequence, Start: secondStart, End: secondEnd},
		{Kind: lexer.EOF},
	})

	firstSnapshot := p.tokens[0].Value.(*lexer.BinaryObjectSequence)
	secondSnapshot := p.tokens[1].Value.(*lexer.BinaryObjectSequence)
	firstFull := firstSnapshot.Objects[:cap(firstSnapshot.Objects)]
	secondFull := secondSnapshot.Objects[:cap(secondSnapshot.Objects)]
	if &firstFull[1] != &secondFull[0] {
		t.Fatal("overlapping BOS token views lost their shared snapshot backing")
	}
	if &firstFull[0] == &backing[0] || &secondFull[0] == &backing[1] {
		t.Fatal("BOS snapshot still aliases caller-owned object storage")
	}

	firstNode, firstErr := p.parseObject()
	if firstErr != nil {
		t.Fatalf("first parseObject() error = %v, want success", firstErr)
	}
	if p.pos != 1 || firstNode.Kind != ArrayNode || len(firstNode.Children) != 1 {
		t.Fatalf("first parse result/state = %#v, pos %d; want one-node array and cursor 1", firstNode, p.pos)
	}
	firstLeaf := firstNode.Children[0]
	if firstLeaf.Kind != AtomNode || firstLeaf.Token.Kind != lexer.Integer || firstLeaf.Token.Value != int64(73) {
		t.Fatalf("first BOS leaf = %#v, want integer 73", firstLeaf)
	}
	if firstNode.Token.Start != firstStart || firstNode.Token.End != firstEnd {
		t.Errorf("first BOS span = %+v..%+v, want %+v..%+v", firstNode.Token.Start, firstNode.Token.End, firstStart, firstEnd)
	}

	_, secondErr := p.parseObject()
	syntaxErr, ok := secondErr.(*SyntaxError)
	if !ok || syntaxErr.Message != "binary integer object has invalid payload" {
		t.Fatalf("second parseObject() error = %#v, want malformed integer SyntaxError", secondErr)
	}
	if syntaxErr.Position != secondStart {
		t.Errorf("second error position = %+v, want second BOS start %+v", syntaxErr.Position, secondStart)
	}
	if p.pos != 1 {
		t.Errorf("cursor after second-token failure = %d, want 1", p.pos)
	}

	_, repeatedErr := p.parseObject()
	if repeatedErr == nil || repeatedErr.Error() != secondErr.Error() {
		t.Errorf("repeated second parseObject() error = %v, want stable error %v", repeatedErr, secondErr)
	}
	if p.pos != 1 {
		t.Errorf("cursor after repeated second-token failure = %d, want 1", p.pos)
	}
	if got := firstNode.Children[0].Token.Value; got != int64(73) {
		t.Errorf("later BOS failure changed first AST leaf to %#v, want int64(73)", got)
	}
	if got := backing[1].Value; got != "malformed second-token integer" {
		t.Errorf("parser mutated caller-owned second object to %#v", got)
	}
}


// TestParseSharedNestedBOSRecordsFromDistinctTokenRoots verifies that two
// BOS tokens entering a shared nested object graph at different roots produce
// independent AST expansions and retain their own source locations.
func TestParseSharedNestedBOSRecordsFromDistinctTokenRoots(t *testing.T) {
	backing := []lexer.BinaryObject{
		{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
		{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
		{Type: 1, Value: int64(99)},
	}
	outerRoot := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: backing[0:3:3]}
	sharedRoot := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: backing[1:3:3]}
	firstStart := lexer.Position{Offset: 8, Line: 1, Column: 9}
	firstEnd := lexer.Position{Offset: 16, Line: 1, Column: 17}
	secondStart := lexer.Position{Offset: 29, Line: 3, Column: 4}
	secondEnd := lexer.Position{Offset: 37, Line: 3, Column: 12}
	p := New([]lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: outerRoot, Start: firstStart, End: firstEnd},
		{Kind: lexer.BinaryObjectSequence, Value: sharedRoot, Start: secondStart, End: secondEnd},
		{Kind: lexer.EOF},
	})

	firstSnapshot := p.tokens[0].Value.(*lexer.BinaryObjectSequence)
	secondSnapshot := p.tokens[1].Value.(*lexer.BinaryObjectSequence)
	if &firstSnapshot.Objects[1] != &secondSnapshot.Objects[0] ||
		&firstSnapshot.Objects[2] != &secondSnapshot.Objects[1] {
		t.Fatal("overlapping BOS views did not preserve shared nested records")
	}

	program, err := p.Parse()
	if err != nil {
		t.Fatalf("Parse() error = %v, want success", err)
	}
	if program == nil || len(program.Nodes) != 2 {
		t.Fatalf("program = %#v, want two BOS token nodes", program)
	}
	first, second := program.Nodes[0], program.Nodes[1]
	if first.Kind != ArrayNode || len(first.Children) != 1 ||
		first.Children[0].Kind != ArrayNode || len(first.Children[0].Children) != 1 {
		t.Fatalf("first token AST = %#v, want outer -> shared -> integer", first)
	}
	if second.Kind != ArrayNode || len(second.Children) != 1 ||
		second.Children[0].Kind != ArrayNode || len(second.Children[0].Children) != 1 {
		t.Fatalf("second token AST = %#v, want shared -> integer", second)
	}
	firstLeaf := &first.Children[0].Children[0]
	secondLeaf := &second.Children[0].Children[0]
	if firstLeaf.Token.Kind != lexer.Integer || firstLeaf.Token.Value != int64(99) ||
		secondLeaf.Token.Kind != lexer.Integer || secondLeaf.Token.Value != int64(99) {
		t.Fatalf("shared leaves = %#v and %#v, want independent integer 99 nodes", firstLeaf, secondLeaf)
	}
	if first.Token.Start != firstStart || first.Token.End != firstEnd {
		t.Errorf("first token span = %+v..%+v, want %+v..%+v", first.Token.Start, first.Token.End, firstStart, firstEnd)
	}
	if second.Token.Start != secondStart || second.Token.End != secondEnd {
		t.Errorf("second token span = %+v..%+v, want %+v..%+v", second.Token.Start, second.Token.End, secondStart, secondEnd)
	}
	if firstLeaf == secondLeaf {
		t.Fatal("different BOS roots unexpectedly share a materialized AST leaf")
	}
	firstLeaf.Token.Value = int64(100)
	if secondLeaf.Token.Value != int64(99) {
		t.Errorf("mutating first AST leaf changed second token value to %#v", secondLeaf.Token.Value)
	}
	if backing[2].Value != int64(99) {
		t.Errorf("AST mutation changed caller-owned object record to %#v", backing[2].Value)
	}
	if p.pos != 2 || p.depth != 0 {
		t.Errorf("parser state after success = pos %d depth %d, want 2/0", p.pos, p.depth)
	}
}


// TestParseSharedCyclicBOSRootsAcrossTokens verifies that independent BOS
// tokens expand different declared roots into the same cyclic object graph
// without sharing cycle state or materialized AST nodes.
func TestParseSharedCyclicBOSRootsAcrossTokens(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{
		TopLevelCount: 2,
		Objects: []lexer.BinaryObject{
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
			{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 2, Length: 2}},
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
			{Type: 1, Value: int64(53)},
		},
	}
	firstStart := lexer.Position{Offset: 51, Line: 5, Column: 2}
	firstEnd := lexer.Position{Offset: 59, Line: 5, Column: 10}
	secondStart := lexer.Position{Offset: 91, Line: 9, Column: 2}
	secondEnd := lexer.Position{Offset: 99, Line: 9, Column: 10}
	makeTokens := func() []lexer.Token {
		return []lexer.Token{
			{Kind: lexer.BinaryObjectSequence, Value: seq, Start: firstStart, End: firstEnd},
			{Kind: lexer.BinaryObjectSequence, Value: seq, Start: secondStart, End: secondEnd},
			{Kind: lexer.EOF},
		}
	}

	t.Run("both roots close their own cycle at exact depth boundary", func(t *testing.T) {
		p := NewWithMaxDepth(makeTokens(), 5)
		program, err := p.Parse()
		if err != nil {
			t.Fatalf("Parse() at exact cycle depth boundary: %v", err)
		}
		if program == nil || len(program.Nodes) != 2 {
			t.Fatalf("program = %#v, want two BOS token nodes", program)
		}
		for tokenIndex, wrapper := range program.Nodes {
			if wrapper.Kind != ArrayNode || len(wrapper.Children) != 2 {
				t.Fatalf("token %d wrapper = %#v, want two declared roots", tokenIndex, wrapper)
			}
			outer, direct := wrapper.Children[0], wrapper.Children[1]
			if outer.Kind != ArrayNode || len(outer.Children) != 1 {
				t.Fatalf("token %d outer root = %#v, want one shared-graph child", tokenIndex, outer)
			}
			sharedFromOuter := outer.Children[0]
			if sharedFromOuter.Kind != ArrayNode || len(sharedFromOuter.Children) != 2 {
				t.Fatalf("token %d shared outer entry = %#v, want cycle and integer siblings", tokenIndex, sharedFromOuter)
			}
			cycleFromOuter := sharedFromOuter.Children[0]
			if cycleFromOuter.Kind != ArrayNode || len(cycleFromOuter.Children) != 1 ||
				cycleFromOuter.Children[0].Kind != ArrayNode || len(cycleFromOuter.Children[0].Children) != 0 {
				t.Fatalf("token %d outer-entry cycle = %#v, want finite B -> C -> B closure", tokenIndex, cycleFromOuter)
			}
			leafFromOuter := sharedFromOuter.Children[1]
			if leafFromOuter.Kind != AtomNode || leafFromOuter.Token.Kind != lexer.Integer || leafFromOuter.Token.Value != int64(53) {
				t.Fatalf("token %d outer-entry sibling = %#v, want integer 53", tokenIndex, leafFromOuter)
			}
			if direct.Kind != ArrayNode || len(direct.Children) != 2 {
				t.Fatalf("token %d direct root = %#v, want cycle and integer siblings", tokenIndex, direct)
			}
			cycleFromDirect := direct.Children[0]
			if cycleFromDirect.Kind != ArrayNode || len(cycleFromDirect.Children) != 1 ||
				cycleFromDirect.Children[0].Kind != ArrayNode || len(cycleFromDirect.Children[0].Children) != 0 {
				t.Fatalf("token %d direct-entry cycle = %#v, want finite C -> B -> C closure", tokenIndex, cycleFromDirect)
			}
			leafFromDirect := direct.Children[1]
			if leafFromDirect.Kind != AtomNode || leafFromDirect.Token.Kind != lexer.Integer || leafFromDirect.Token.Value != int64(53) {
				t.Fatalf("token %d direct-entry sibling = %#v, want integer 53", tokenIndex, leafFromDirect)
			}
			wantStart, wantEnd := firstStart, firstEnd
			if tokenIndex == 1 {
				wantStart, wantEnd = secondStart, secondEnd
			}
			if wrapper.Token.Start != wantStart || wrapper.Token.End != wantEnd {
				t.Errorf("token %d span = %+v..%+v, want %+v..%+v", tokenIndex, wrapper.Token.Start, wrapper.Token.End, wantStart, wantEnd)
			}
		}

		firstCycle := &program.Nodes[0].Children[0].Children[0].Children[0].Children[0]
		secondCycle := &program.Nodes[1].Children[0].Children[0].Children[0].Children[0]
		if firstCycle == secondCycle {
			t.Fatal("independent BOS tokens unexpectedly share a cycle-closure AST node")
		}
		firstCycle.Token.Text = "mutated-first-cycle"
		if secondCycle.Token.Text == "mutated-first-cycle" {
			t.Fatal("mutating first token's cycle node changed second token's AST")
		}
		if p.pos != 2 || p.depth != 0 {
			t.Errorf("parser state after success = pos %d depth %d, want 2/0", p.pos, p.depth)
		}
	})

	t.Run("one below the deepest cycle closure fails atomically", func(t *testing.T) {
		p := NewWithMaxDepth(makeTokens(), 4)
		program, err := p.Parse()
		if program != nil {
			t.Fatalf("Parse() program = %#v, want nil on depth failure", program)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok || syntaxErr.Message != "binary object nesting depth exceeded" {
			t.Fatalf("Parse() error = %#v, want binary-object depth SyntaxError", err)
		}
		if syntaxErr.Position != firstStart {
			t.Errorf("depth error position = %+v, want first token position %+v", syntaxErr.Position, firstStart)
		}
		if p.pos != 0 || p.depth != 0 {
			t.Errorf("parser state after depth failure = pos %d depth %d, want 0/0", p.pos, p.depth)
		}
	})
}


// TestBinaryObjectNodeSharedCycleDepthFailureDoesNotContaminateOtherRoot
// verifies different-depth roots converging on one cycle remain isolated when
// the deeper traversal fails and the shallower traversal is retried.
func TestBinaryObjectNodeSharedCycleDepthFailureDoesNotContaminateOtherRoot(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{
		Objects: []lexer.BinaryObject{
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}},
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}},
			{Type: 1, Value: int64(0)},
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 5, Length: 1}},
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}},
		},
	}
	start := lexer.Position{Offset: 121, Line: 12, Column: 2}
	end := lexer.Position{Offset: 139, Line: 12, Column: 20}

	t.Run("both roots succeed at exact deeper boundary", func(t *testing.T) {
		deep, err := binaryObjectNode(seq, 0, make(map[int]bool), 1, start, end, 5)
		if err != nil {
			t.Fatalf("deep root at exact boundary: %v", err)
		}
		shallow, err := binaryObjectNode(seq, 1, make(map[int]bool), 1, start, end, 5)
		if err != nil {
			t.Fatalf("shallow root at exact boundary: %v", err)
		}
		if deep.Kind != ArrayNode || len(deep.Children) != 1 ||
			len(deep.Children[0].Children) != 1 ||
			len(deep.Children[0].Children[0].Children) != 1 ||
			len(deep.Children[0].Children[0].Children[0].Children[0].Children) != 0 {
			t.Fatalf("deep root = %#v, want outer -> shared cycle -> finite closure", deep)
		}
		if shallow.Kind != ArrayNode || len(shallow.Children) != 1 ||
			len(shallow.Children[0].Children) != 1 ||
			len(shallow.Children[0].Children[0].Children[0].Children) != 0 {
			t.Fatalf("shallow root = %#v, want direct shared cycle -> finite closure", shallow)
		}
	})

	t.Run("deep failure then shallow success preserves caller path mark", func(t *testing.T) {
		path := map[int]bool{77: true}
		_, firstErr := binaryObjectNode(seq, 0, path, 1, start, end, 4)
		syntaxErr, ok := firstErr.(*SyntaxError)
		if !ok || syntaxErr.Message != "binary object nesting depth exceeded" {
			t.Fatalf("deep root error = %#v, want nesting-depth SyntaxError", firstErr)
		}
		if syntaxErr.Position != start {
			t.Errorf("deep root error position = %+v, want %+v", syntaxErr.Position, start)
		}
		if len(path) != 1 || !path[77] {
			t.Fatalf("path after deep failure = %#v, want only preserved caller mark 77", path)
		}

		shallow, err := binaryObjectNode(seq, 1, path, 1, start, end, 4)
		if err != nil {
			t.Fatalf("shallow root after deep failure: %v", err)
		}
		if shallow.Kind != ArrayNode || len(shallow.Children) != 1 ||
			len(shallow.Children[0].Children) != 1 ||
			len(shallow.Children[0].Children[0].Children[0].Children) != 0 {
			t.Fatalf("shallow root after failure = %#v, want complete finite cycle", shallow)
		}
		if len(path) != 1 || !path[77] {
			t.Fatalf("path after shallow success = %#v, want only preserved caller mark 77", path)
		}

		_, retryErr := binaryObjectNode(seq, 0, path, 1, start, end, 4)
		if retryErr == nil || retryErr.Error() != firstErr.Error() {
			t.Fatalf("repeated deep error = %#v, want stable error %q", retryErr, firstErr)
		}
		if len(path) != 1 || !path[77] {
			t.Fatalf("path after repeated deep failure = %#v, want only preserved caller mark 77", path)
		}
	})

	t.Run("shallow success then deep failure remains isolated", func(t *testing.T) {
		path := make(map[int]bool)
		if _, err := binaryObjectNode(seq, 1, path, 1, start, end, 4); err != nil {
			t.Fatalf("shallow root: %v", err)
		}
		if len(path) != 0 {
			t.Fatalf("path after shallow success = %#v, want empty", path)
		}
		_, err := binaryObjectNode(seq, 0, path, 1, start, end, 4)
		syntaxErr, ok := err.(*SyntaxError)
		if !ok || syntaxErr.Message != "binary object nesting depth exceeded" {
			t.Fatalf("deep root after shallow success error = %#v, want nesting-depth SyntaxError", err)
		}
		if len(path) != 0 {
			t.Fatalf("path after deep failure = %#v, want empty", path)
		}
	})
}


// TestBinaryObjectNodeEmptyAdjacentRangesAroundSharedCycle verifies empty
// end-exclusive ranges and adjacent object slices do not disturb expansion
// or cycle tracking when multiple roots enter a shared cyclic component.
func TestBinaryObjectNodeEmptyAdjacentRangesAroundSharedCycle(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{
		Objects: []lexer.BinaryObject{
			{Type: 9, Length: 3, Value: lexer.BinaryArrayReference{Offset: 1, Length: 3}},
			{Type: 9, Length: 0, Value: lexer.BinaryArrayReference{Offset: 4, Length: 0}},
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}},
			{Type: 1, Value: int64(71)},
			{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 2, Length: 2}},
		},
	}
	start := lexer.Position{Offset: 151, Line: 15, Column: 3}
	end := lexer.Position{Offset: 173, Line: 15, Column: 25}
	path := make(map[int]bool)

	t.Run("outer root preserves empty and adjacent siblings", func(t *testing.T) {
		node, err := binaryObjectNode(seq, 0, path, 1, start, end, 4)
		if err != nil {
			t.Fatalf("outer root: %v", err)
		}
		if node.Kind != ArrayNode || len(node.Children) != 3 {
			t.Fatalf("outer root = %#v, want three adjacent children", node)
		}
		empty, shared, adjacent := node.Children[0], node.Children[1], node.Children[2]
		if empty.Kind != ArrayNode || len(empty.Children) != 0 ||
			empty.Token.Value != (lexer.BinaryArrayReference{Offset: 4, Length: 0}) {
			t.Fatalf("empty sibling = %#v, want valid zero-length range at sequence end", empty)
		}
		if shared.Kind != ArrayNode || len(shared.Children) != 1 ||
			shared.Children[0].Kind != ArrayNode || len(shared.Children[0].Children) != 2 {
			t.Fatalf("shared sibling = %#v, want finite shared cycle plus integer sibling", shared)
		}
		closure := shared.Children[0].Children[0]
		leaf := shared.Children[0].Children[1]
		if closure.Kind != ArrayNode || len(closure.Children) != 0 {
			t.Fatalf("cycle closure = %#v, want empty finite array", closure)
		}
		if leaf.Kind != AtomNode || leaf.Token.Kind != lexer.Integer || leaf.Token.Value != int64(71) {
			t.Fatalf("cycle sibling = %#v, want integer 71", leaf)
		}
		if adjacent.Kind != AtomNode || adjacent.Token.Kind != lexer.Integer || adjacent.Token.Value != int64(71) {
			t.Fatalf("adjacent object = %#v, want integer 71", adjacent)
		}
		if len(path) != 0 {
			t.Errorf("reference path after outer root = %#v, want empty", path)
		}
	})

	t.Run("empty root at sequence end does not mark later cycle nodes", func(t *testing.T) {
		empty, err := binaryObjectNode(seq, 1, path, 1, start, end, 4)
		if err != nil {
			t.Fatalf("empty root: %v", err)
		}
		if empty.Kind != ArrayNode || len(empty.Children) != 0 {
			t.Fatalf("empty root = %#v, want empty array", empty)
		}
		if len(path) != 0 {
			t.Errorf("reference path after empty root = %#v, want empty", path)
		}
	})

	t.Run("direct shared-cycle root expands independently", func(t *testing.T) {
		direct, err := binaryObjectNode(seq, 2, path, 1, start, end, 4)
		if err != nil {
			t.Fatalf("direct shared root: %v", err)
		}
		if direct.Kind != ArrayNode || len(direct.Children) != 1 ||
			direct.Children[0].Kind != ArrayNode || len(direct.Children[0].Children) != 2 {
			t.Fatalf("direct root = %#v, want shared cycle and integer siblings", direct)
		}
		cycleClosure := direct.Children[0].Children[0]
		leaf := direct.Children[0].Children[1]
		if cycleClosure.Kind != ArrayNode || len(cycleClosure.Children) != 0 {
			t.Fatalf("direct cycle closure = %#v, want finite empty array", cycleClosure)
		}
		if leaf.Kind != AtomNode || leaf.Token.Kind != lexer.Integer || leaf.Token.Value != int64(71) {
			t.Fatalf("direct cycle sibling = %#v, want integer 71", leaf)
		}
		if len(path) != 0 {
			t.Errorf("reference path after direct root = %#v, want empty", path)
		}
	})
}


// TestBinaryObjectNodeEmptyArrayReferenceOffsetBoundaries verifies zero-length
// BOS array references are accepted at the start, inside, and end of the object
// table, while invalid offsets fail without disturbing caller traversal state.
func TestBinaryObjectNodeEmptyArrayReferenceOffsetBoundaries(t *testing.T) {
	seq := &lexer.BinaryObjectSequence{
		Objects: []lexer.BinaryObject{
			{Type: 9, Length: 0, Value: lexer.BinaryArrayReference{Offset: 0, Length: 0}},
			{Type: 9, Length: 0, Value: lexer.BinaryArrayReference{Offset: 1, Length: 0}},
			{Type: 1, Value: int64(89)},
			{Type: 9, Length: 0, Value: lexer.BinaryArrayReference{Offset: 4, Length: 0}},
		},
	}
	start := lexer.Position{Offset: 181, Line: 18, Column: 2}
	end := lexer.Position{Offset: 194, Line: 18, Column: 15}

	t.Run("valid empty ranges", func(t *testing.T) {
		path := map[int]bool{77: true}
		for _, boundary := range []struct{ index, offset int }{{0, 0}, {1, 1}, {3, len(seq.Objects)}} {
			node, err := binaryObjectNode(seq, boundary.index, path, 1, start, end, 4)
			if err != nil {
				t.Fatalf("empty reference at offset %d (object %d): %v", boundary.offset, boundary.index, err)
			}
			want := lexer.BinaryArrayReference{Offset: boundary.offset, Length: 0}
			if node.Kind != ArrayNode || len(node.Children) != 0 || node.Token.Value != want {
				t.Errorf("node at offset %d = %#v, want empty array carrying %+v", boundary.offset, node, want)
			}
			if len(path) != 1 || !path[77] {
				t.Fatalf("path after empty reference at offset %d = %#v, want preserved caller mark 77", boundary.offset, path)
			}
		}
	})

	t.Run("invalid empty range offsets", func(t *testing.T) {
		for _, offset := range []int{-1, len(seq.Objects) + 1} {
			obj := lexer.BinaryObject{
				Type: 9, Length: 0,
				Value: lexer.BinaryArrayReference{Offset: offset, Length: 0},
			}
			invalid := &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{obj}}
			path := map[int]bool{91: true}
			_, err := binaryObjectNode(invalid, 0, path, 1, start, end, 4)
			syntaxErr, ok := err.(*SyntaxError)
			if !ok || syntaxErr.Message != "binary array reference is outside sequence" {
				t.Errorf("offset %d error = %#v, want out-of-sequence SyntaxError", offset, err)
			}
			if len(path) != 1 || !path[91] {
				t.Errorf("path after invalid offset %d = %#v, want preserved caller mark 91", offset, path)
			}
		}
	})
}

func TestNewWithMaxDepthNonPositiveUsesDefaultBoundary(t *testing.T) {
	const defaultDepth = 256
	makeNestedSource := func(depth int) []byte {
		source := make([]byte, 0, depth*2+1)
		for i := 0; i < depth; i++ {
			source = append(source, '[')
		}
		for i := 0; i < depth; i++ {
			source = append(source, ']')
		}
		return source
	}

	for _, limit := range []int{0, -1, -256} {
		t.Run(fmt.Sprintf("limit-%d", limit), func(t *testing.T) {
			tokens, err := lexer.New(makeNestedSource(defaultDepth)).All()
			if err != nil {
				t.Fatalf("lex at default depth: %v", err)
			}
			program, err := NewWithMaxDepth(tokens, limit).Parse()
			if err != nil {
				t.Fatalf("non-positive max depth %d did not select default %d: %v", limit, defaultDepth, err)
			}
			if len(program.Nodes) != 1 {
				t.Fatalf("top-level node count = %d, want 1", len(program.Nodes))
			}
		})
	}

	tokens, err := lexer.New(makeNestedSource(defaultDepth + 1)).All()
	if err != nil {
		t.Fatalf("lex beyond default depth: %v", err)
	}
	program, err := NewWithMaxDepth(tokens, 0).Parse()
	if program != nil {
		t.Fatalf("Parse() returned a program beyond default depth: %#v", program)
	}
	syntaxErr, ok := err.(*SyntaxError)
	if !ok || syntaxErr.Message != "composite nesting depth exceeded" {
		t.Fatalf("Parse() error = %#v, want default-depth SyntaxError", err)
	}
}


func FuzzParseSourcePublicAPIParity(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		[]byte("1 /name (text) [2 { add } << /key true >>]"),
		[]byte("[[[]]] { << /nested [1 2] >> }"),
		[]byte("[1 }"),
		[]byte("<< /key >>"),
		[]byte("(unterminated"),
		[]byte("<414"),
		[]byte("<~unterminated"),
		[]byte("% comment\r\n[1 2]"),
		[]byte("<< /a [1] /b {2} >>"),
		{132, 0, 0, 0, 42},
		{141, 1},
		{142, 2, 'o', 'k'},
		{149, 48, 0, 1, 0x3f, 0x80, 0, 0},
		{128, 1, 0, 12, 1, 0, 0, 0, 0, 0, 0, 42},
		{129, 1, 12, 0, 1, 0, 0, 0, 42, 0, 0, 0},
		{128, 1, 0, 12, 9, 0, 0, 0, 0, 0, 0, 8},
		append([]byte("[1] "), []byte{132, 0, 0, 0, 7}...),
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, source []byte) {
		if len(source) > 512 {
			source = source[:512]
		}

		publicProgram, publicErr := ParseSource(source)
		tokens, lexErr := lexer.New(source).All()
		if lexErr != nil {
			if publicProgram != nil {
				t.Fatalf("ParseSource returned partial program %#v after lexical error %v", publicProgram, lexErr)
			}
			publicLexErr, ok := publicErr.(*lexer.LexError)
			if !ok {
				t.Fatalf("ParseSource error = %T (%v), want preserved *lexer.LexError", publicErr, publicErr)
			}
			if !reflect.DeepEqual(publicLexErr, lexErr) {
				t.Fatalf("ParseSource lexical error = %#v, lexer error = %#v", publicLexErr, lexErr)
			}
			return
		}

		pipelineProgram, pipelineErr := New(tokens).Parse()
		if pipelineErr != nil {
			if publicProgram != nil {
				t.Fatalf("ParseSource returned partial program %#v after parser error %v", publicProgram, pipelineErr)
			}
			publicSyntaxErr, ok := publicErr.(*SyntaxError)
			if !ok {
				t.Fatalf("ParseSource error = %T (%v), want *SyntaxError", publicErr, publicErr)
			}
			pipelineSyntaxErr, ok := pipelineErr.(*SyntaxError)
			if !ok {
				t.Fatalf("explicit parser pipeline error = %T (%v), want *SyntaxError", pipelineErr, pipelineErr)
			}
			if !reflect.DeepEqual(publicSyntaxErr, pipelineSyntaxErr) {
				t.Fatalf("ParseSource syntax error = %#v, pipeline error = %#v", publicSyntaxErr, pipelineSyntaxErr)
			}
			return
		}

		if publicErr != nil {
			t.Fatalf("ParseSource error = %T (%v), explicit pipeline succeeded", publicErr, publicErr)
		}
		if publicProgram == nil || pipelineProgram == nil {
			t.Fatalf("successful parse returned nil program: public=%#v pipeline=%#v", publicProgram, pipelineProgram)
		}
		if !reflect.DeepEqual(publicProgram, pipelineProgram) {
			t.Fatalf("ParseSource AST differs from explicit pipeline:\npublic:   %#v\npipeline: %#v", publicProgram, pipelineProgram)
		}

		var validateNode func(Node, int)
		validateNode = func(node Node, depth int) {
			t.Helper()
			if depth > 256 {
				t.Fatalf("AST depth %d exceeds default parser limit", depth)
			}
			switch node.Kind {
			case AtomNode:
				if len(node.Children) != 0 {
					t.Fatalf("atom node has children: %#v", node)
				}
			case ArrayNode:
				if node.Token.Kind != lexer.ArrayStart &&
					node.Token.Kind != lexer.BinaryObjectSequence &&
					node.Token.Kind != lexer.HomogeneousNumberArray {
					t.Fatalf("array node token kind = %v", node.Token.Kind)
				}
			case ProcedureNode:
				if node.Token.Kind != lexer.ProcedureStart {
					t.Fatalf("procedure node token kind = %v", node.Token.Kind)
				}
			case DictionaryNode:
				if node.Token.Kind != lexer.DictionaryStart {
					t.Fatalf("dictionary node token kind = %v", node.Token.Kind)
				}
			default:
				t.Fatalf("unknown AST node kind %d", node.Kind)
			}
			for _, child := range node.Children {
				validateNode(child, depth+1)
			}
		}
		for _, node := range publicProgram.Nodes {
			validateNode(node, 1)
		}
	})
}


func FuzzParseSourceWithSystemNameResolverParity(f *testing.F) {
	f.Add([]byte{3, 1, 0, 0, 0, 1, 6, 1, 0, 0, 0, 2})
	f.Add([]byte{3, 0, 0, 0, 0, 3, 6, 0, 0, 0, 0, 4})
	// Index 10 is deliberately unresolved by the deterministic resolver.
	f.Add([]byte{3, 1, 0, 0, 0, 10})
	f.Add([]byte{})
	f.Add([]byte{6, 1, 0xff, 0xff, 0xff, 0xff})

	f.Fuzz(func(t *testing.T, input []byte) {
		// Six input bytes describe one BOS system-name record. Keep the
		// generated sequence small and its 16-bit BOS byte length bounded.
		if len(input) > 24*6 {
			input = input[:24*6]
		}
		count := len(input) / 6
		if count == 0 {
			return
		}
		payload := make([]byte, 0, count*8)
		indices := make([]uint32, 0, count)
		kinds := make([]byte, 0, count)
		executable := make([]bool, 0, count)
		for i := 0; i < count; i++ {
			recordInput := input[i*6 : i*6+6]
			kind := byte(3)
			if recordInput[0]&1 != 0 {
				kind = 6
			}
			isExecutable := recordInput[1]&1 != 0
			if kind == 3 && isExecutable {
				kind |= 0x80
			}
			index := binary.BigEndian.Uint32(recordInput[2:6])
			record := bosParserObject(kind, 0xffff, index, false)
			payload = append(payload, record...)
			indices = append(indices, index)
			kinds = append(kinds, kind&0x7f)
			executable = append(executable, isExecutable)
		}

		totalLength := 4 + len(payload)
		source := []byte{128, byte(count), byte(totalLength >> 8), byte(totalLength)}
		source = append(source, payload...)

		newResolver := func() (lexer.SystemNameResolver, *[]uint32) {
			calls := make([]uint32, 0, count)
			resolver := lexer.SystemNameResolverFunc(func(index uint32) (string, bool) {
				calls = append(calls, index)
				if index%11 == 10 {
					return "", false
				}
				return fmt.Sprintf("sys_%08x", index), true
			})
			return resolver, &calls
		}

		publicResolver, publicCalls := newResolver()
		publicProgram, publicErr := ParseSourceWithSystemNameResolver(source, publicResolver)

		pipelineResolver, pipelineCalls := newResolver()
		tokens, lexErr := lexer.NewWithSystemNameResolver(source, pipelineResolver).All()
		if lexErr != nil {
			if publicProgram != nil {
				t.Fatalf("public API returned partial program after resolver error: %#v", publicProgram)
			}
			if !reflect.DeepEqual(publicErr, lexErr) {
				t.Fatalf("public API resolver error = %#v, lexer error = %#v", publicErr, lexErr)
			}
			if !reflect.DeepEqual(*publicCalls, *pipelineCalls) {
				t.Fatalf("resolver calls differ: public=%v pipeline=%v", *publicCalls, *pipelineCalls)
			}
			wantCalls := make([]uint32, 0, len(indices))
			for _, index := range indices {
				wantCalls = append(wantCalls, index)
				if index%11 == 10 {
					break
				}
			}
			if !reflect.DeepEqual(*publicCalls, wantCalls) {
				t.Fatalf("resolver calls = %v, want sequential prefix %v", *publicCalls, wantCalls)
			}
			return
		}

		pipelineProgram, pipelineErr := New(tokens).Parse()
		if !reflect.DeepEqual(publicErr, pipelineErr) {
			t.Fatalf("public API error = %#v, explicit pipeline error = %#v", publicErr, pipelineErr)
		}
		if !reflect.DeepEqual(*publicCalls, *pipelineCalls) {
			t.Fatalf("resolver calls differ: public=%v pipeline=%v", *publicCalls, *pipelineCalls)
		}
		if !reflect.DeepEqual(*publicCalls, indices) {
			t.Fatalf("resolver calls = %v, want all indices %v", *publicCalls, indices)
		}
		if pipelineErr != nil {
			if publicProgram != nil {
				t.Fatalf("public API returned partial program after parser error: %#v", publicProgram)
			}
			return
		}
		if publicProgram == nil || pipelineProgram == nil {
			t.Fatalf("successful resolver parse returned nil program: public=%#v pipeline=%#v", publicProgram, pipelineProgram)
		}
		if !reflect.DeepEqual(publicProgram, pipelineProgram) {
			t.Fatalf("resolver public API AST differs from explicit pipeline:\npublic:   %#v\npipeline: %#v", publicProgram, pipelineProgram)
		}
		if len(publicProgram.Nodes) != 1 || publicProgram.Nodes[0].Kind != ArrayNode {
			t.Fatalf("resolved BOS root = %#v, want one array node", publicProgram.Nodes)
		}
		children := publicProgram.Nodes[0].Children
		if len(children) != count {
			t.Fatalf("resolved BOS child count = %d, want %d", len(children), count)
		}
		for i, child := range children {
			wantValue := fmt.Sprintf("sys_%08x", indices[i])
			switch kinds[i] {
			case 3:
				wantKind := lexer.LiteralName
				if executable[i] {
					wantKind = lexer.Name
				}
				if child.Token.Kind != wantKind || child.Token.Value != wantValue || child.Executable != executable[i] {
					t.Fatalf("Type 3 child %d = %#v executable=%t, want %s %q executable=%t", i, child.Token, child.Executable, wantKind, wantValue, executable[i])
				}
			case 6:
				if child.Token.Kind != lexer.ImmediatelyEvaluatedName || child.Token.Value != wantValue || child.Executable {
					t.Fatalf("Type 6 child %d = %#v executable=%t, want immediately evaluated %q", i, child.Token, child.Executable, wantValue)
				}
			default:
				t.Fatalf("unexpected generated BOS object kind %d", kinds[i])
			}
		}
	})
}


func TestParseConcurrentCallsShareCachedResultAndError(t *testing.T) {
	const callers = 32

	runConcurrent := func(p *Parser) []struct {
		program *Program
		err     error
	} {
		t.Helper()
		results := make(chan struct {
			program *Program
			err     error
		}, callers)
		start := make(chan struct{})
		var wg sync.WaitGroup
		wg.Add(callers)
		for i := 0; i < callers; i++ {
			go func() {
				defer wg.Done()
				<-start
				program, err := p.Parse()
				results <- struct {
					program *Program
					err     error
				}{program: program, err: err}
			}()
		}
		close(start)
		wg.Wait()
		close(results)
		collected := make([]struct {
			program *Program
			err     error
		}, 0, callers)
		for result := range results {
			collected = append(collected, result)
		}
		return collected
	}

	t.Run("successful parse publishes one program", func(t *testing.T) {
		tokens, err := lexer.New([]byte("[1 {add}] 42")).All()
		if err != nil {
			t.Fatal(err)
		}
		p := New(tokens)
		results := runConcurrent(p)
		if len(results) != callers {
			t.Fatalf("received %d results, want %d", len(results), callers)
		}
		first := results[0].program
		if first == nil {
			t.Fatal("concurrent Parse() returned nil program")
		}
		if results[0].err != nil {
			t.Fatalf("concurrent Parse() error = %v, want nil", results[0].err)
		}
		for i, result := range results {
			if result.program != first {
				t.Errorf("caller %d received Program %p, want shared Program %p", i, result.program, first)
			}
			if result.err != nil {
				t.Errorf("caller %d error = %v, want nil", i, result.err)
			}
		}
		if len(first.Nodes) != 2 || first.Nodes[0].Kind != ArrayNode || first.Nodes[1].Token.Value != int64(42) {
			t.Fatalf("cached program has unexpected AST: %#v", first)
		}
		again, againErr := p.Parse()
		if again != first || againErr != nil {
			t.Fatalf("post-concurrency Parse() = (%p, %v), want (%p, nil)", again, againErr, first)
		}
	})

	t.Run("failed parse publishes one syntax error", func(t *testing.T) {
		position := lexer.Position{Offset: 2, Line: 1, Column: 3}
		tokens := []lexer.Token{
			{Kind: lexer.Integer, Value: int64(7)},
			{Kind: lexer.Illegal, Start: position},
			{Kind: lexer.EOF},
		}
		p := New(tokens)
		results := runConcurrent(p)
		if len(results) != callers {
			t.Fatalf("received %d results, want %d", len(results), callers)
		}
		firstErr := results[0].err
		syntaxErr, ok := firstErr.(*SyntaxError)
		if !ok {
			t.Fatalf("concurrent Parse() error = %#v, want *SyntaxError", firstErr)
		}
		if syntaxErr.Message != "illegal token" || syntaxErr.Position != position {
			t.Fatalf("cached syntax error = %+v, want illegal token at %+v", syntaxErr, position)
		}
		for i, result := range results {
			if result.program != nil {
				t.Errorf("caller %d received partial program %#v, want nil", i, result.program)
			}
			if result.err != firstErr {
				t.Errorf("caller %d received error %p, want shared error %p", i, result.err, firstErr)
			}
		}
		again, againErr := p.Parse()
		if again != nil || againErr != firstErr {
			t.Fatalf("post-concurrency Parse() = (%p, %p), want (nil, %p)", again, againErr, firstErr)
		}
	})
}


// FuzzParserEOFBoundaryLayouts exercises EOF placement independently of the
// lexer, including token streams that a normal lexer never emits.
func FuzzParserEOFBoundaryLayouts(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{0},
		{1, 7},
		{2, 1, 2, 3},
		{3, 0xff, 0, 0x80},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		// One byte selects the EOF layout; the remaining bytes become integer
		// token values. Keep the generated token stream bounded.
		if len(input) > 65 {
			input = input[:65]
		}
		mode := byte(0)
		values := input
		if len(input) > 0 {
			mode = input[0] & 3
			values = input[1:]
		}
		if len(values) > 64 {
			values = values[:64]
		}

		position := func(index int) lexer.Position {
			return lexer.Position{Offset: index * 2, Line: 1, Column: index*2 + 1}
		}
		tokens := make([]lexer.Token, 0, len(values)+2)
		for i, value := range values {
			tokens = append(tokens, lexer.Token{
				Kind:  lexer.Integer,
				Text:  fmt.Sprintf("%d", value),
				Value: int64(value),
				Start: position(i),
				End:   lexer.Position{Offset: i*2 + 1, Line: 1, Column: i*2 + 2},
			})
		}
		eofPosition := position(len(values))
		eof := lexer.Token{Kind: lexer.EOF, Start: eofPosition, End: eofPosition}

		switch mode {
		case 0:
			tokens = append(tokens, eof)
		case 1:
			// Deliberately omit EOF.
		case 2:
			tokens = append(tokens, eof, eof)
		case 3:
			tokens = append(tokens, eof, lexer.Token{
				Kind:  lexer.Integer,
				Text:  "999",
				Value: int64(999),
				Start: position(len(values) + 1),
				End:   lexer.Position{Offset: (len(values)+1)*2 + 1, Line: 1, Column: (len(values)+1)*2 + 2},
			})
		}

		p := New(tokens)
		program, err := p.Parse()
		if mode == 0 {
			if err != nil {
				t.Fatalf("valid terminal EOF layout returned error: %v", err)
			}
			if program == nil {
				t.Fatal("valid terminal EOF layout returned nil program")
			}
			if len(program.Nodes) != len(values) {
				t.Fatalf("AST node count = %d, want %d", len(program.Nodes), len(values))
			}
			for i, node := range program.Nodes {
				if node.Token.Kind != lexer.Integer || node.Token.Value != int64(values[i]) {
					t.Fatalf("AST node %d = %#v, want integer %d", i, node, values[i])
				}
			}
			if p.pos != len(tokens) {
				t.Fatalf("cursor after successful parse = %d, want %d", p.pos, len(tokens))
			}
			again, againErr := p.Parse()
			if again != program || againErr != nil {
				t.Fatalf("cached Parse() = (%p, %v), want (%p, nil)", again, againErr, program)
			}
			return
		}

		if program != nil {
			t.Fatalf("invalid EOF layout returned partial program %#v", program)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("invalid EOF layout error = %#v, want *SyntaxError", err)
		}
		wantMessage := "token stream is missing EOF"
		wantPosition := lexer.Position{}
		wantCursor := len(values)
		if len(values) > 0 {
			wantPosition = tokens[len(values)-1].End
		}
		if mode == 2 || mode == 3 {
			wantMessage = "tokens found after EOF"
			wantPosition = eofPosition
			wantCursor = len(values) + 1
		}
		if syntaxErr.Message != wantMessage {
			t.Fatalf("error message = %q, want %q", syntaxErr.Message, wantMessage)
		}
		if syntaxErr.Position != wantPosition {
			t.Fatalf("error position = %+v, want %+v", syntaxErr.Position, wantPosition)
		}
		if p.pos != wantCursor {
			t.Fatalf("cursor after invalid EOF layout = %d, want %d", p.pos, wantCursor)
		}
		_, repeatedErr := p.Parse()
		if repeatedErr != err {
			t.Fatalf("cached error = %p, want original error %p", repeatedErr, err)
		}
		if p.pos != wantCursor {
			t.Fatalf("cursor after cached failure = %d, want %d", p.pos, wantCursor)
		}
	})
}


// FuzzParserMixedCompositeDepthBoundaries verifies that all composite kinds
// share one nesting budget and that an overflow unwinds the outer parse.
func FuzzParserMixedCompositeDepthBoundaries(f *testing.F) {
	for _, seed := range [][]byte{
		{0, 0},
		{0, 1, 2},
		{3, 2, 1, 0},
		{7, 0, 1, 2, 0, 1},
		{15, 2, 2, 1, 0, 1, 2, 0},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 33 {
			input = input[:33]
		}
		maxDepth := 1
		pattern := input
		if len(input) > 0 {
			maxDepth = int(input[0]%16) + 1
			pattern = input[1:]
		}
		if len(pattern) == 0 {
			pattern = []byte{0}
		}
		if len(pattern) > 32 {
			pattern = pattern[:32]
		}

		openKinds := [...]lexer.Kind{lexer.ArrayStart, lexer.ProcedureStart, lexer.DictionaryStart}
		closeKinds := [...]lexer.Kind{lexer.ArrayEnd, lexer.ProcedureEnd, lexer.DictionaryEnd}
		tokens := make([]lexer.Token, 0, len(pattern)*2+2)
		for i, selector := range pattern {
			position := lexer.Position{Offset: i * 2, Line: 1, Column: i*2 + 1}
			tokens = append(tokens, lexer.Token{
				Kind:  openKinds[int(selector)%len(openKinds)],
				Start: position,
				End:   lexer.Position{Offset: i*2 + 1, Line: 1, Column: i*2 + 2},
			})
		}
		for i := len(pattern) - 1; i >= 0; i-- {
			position := lexer.Position{Offset: (len(pattern)+i)*2, Line: 1, Column: (len(pattern)+i)*2 + 1}
			tokens = append(tokens, lexer.Token{
				Kind:  closeKinds[int(pattern[i])%len(closeKinds)],
				Start: position,
				End:   lexer.Position{Offset: (len(pattern)+i)*2 + 1, Line: 1, Column: (len(pattern)+i)*2 + 2},
			})
		}
		eofPosition := lexer.Position{Offset: len(pattern) * 4, Line: 1, Column: len(pattern)*4 + 1}
		tokens = append(tokens, lexer.Token{Kind: lexer.EOF, Start: eofPosition, End: eofPosition})

		p := NewWithMaxDepth(tokens, maxDepth)
		program, err := p.Parse()
		if len(pattern) <= maxDepth {
			if err != nil {
				t.Fatalf("depth %d with maxDepth %d returned error: %v", len(pattern), maxDepth, err)
			}
			if program == nil || len(program.Nodes) != 1 {
				t.Fatalf("successful parse program = %#v, want one top-level composite", program)
			}
			if p.pos != len(tokens) {
				t.Fatalf("successful parse cursor = %d, want %d", p.pos, len(tokens))
			}
			if p.depth != 0 {
				t.Fatalf("successful parse depth = %d, want 0", p.depth)
			}
			return
		}

		if program != nil {
			t.Fatalf("depth overflow returned partial program %#v", program)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("depth overflow error = %T (%v), want *SyntaxError", err, err)
		}
		if syntaxErr.Message != "maximum composite nesting depth exceeded" {
			t.Fatalf("depth overflow message = %q", syntaxErr.Message)
		}
		wantPosition := tokens[maxDepth].Start
		if syntaxErr.Position != wantPosition {
			t.Fatalf("depth overflow position = %+v, want %+v", syntaxErr.Position, wantPosition)
		}
		if p.pos != 0 {
			t.Fatalf("cursor after outer parse failure = %d, want entry cursor 0", p.pos)
		}
		if p.depth != 0 {
			t.Fatalf("depth after outer parse failure = %d, want entry depth 0", p.depth)
		}
	})
}


// FuzzParserSequentialCompositeFailureIsolation checks that a malformed
// composite after a valid top-level object rolls back only to its own opener.
func FuzzParserSequentialCompositeFailureIsolation(f *testing.F) {
	for _, seed := range [][]byte{
		{0, 1, 0},
		{1, 2, 1},
		{2, 0, 0},
		{2, 1, 1},
		{255, 255, 255},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 3 {
			input = input[:3]
		}
		var selectors [3]byte
		copy(selectors[:], input)
		firstKind := int(selectors[0] % 3)
		secondKind := int(selectors[1] % 3)
		failureMode := selectors[2] % 2

		openKinds := [...]lexer.Kind{lexer.ArrayStart, lexer.ProcedureStart, lexer.DictionaryStart}
		closeKinds := [...]lexer.Kind{lexer.ArrayEnd, lexer.ProcedureEnd, lexer.DictionaryEnd}
		position := func(index int) lexer.Position {
			return lexer.Position{Offset: index * 2, Line: 1, Column: index*2 + 1}
		}
		token := func(kind lexer.Kind, index int, value any) lexer.Token {
			return lexer.Token{
				Kind:  kind,
				Text:  fmt.Sprint(value),
				Value: value,
				Start: position(index),
				End:   lexer.Position{Offset: index*2 + 1, Line: 1, Column: index*2 + 2},
			}
		}

		tokens := []lexer.Token{
			token(openKinds[firstKind], 0, nil),
			token(lexer.Integer, 1, int64(41)),
			token(closeKinds[firstKind], 2, nil),
			token(openKinds[secondKind], 3, nil),
		}
		wantMessage := "illegal token"
		if failureMode == 0 {
			tokens = append(tokens, token(lexer.Illegal, 4, nil))
		} else {
			wrongCloser := closeKinds[(secondKind+1)%len(closeKinds)]
			tokens = append(tokens, token(wrongCloser, 4, nil))
			wantMessage = "mismatched closing delimiter " + wrongCloser.String()
		}
		tokens = append(tokens,
			token(closeKinds[secondKind], 5, nil),
			token(lexer.EOF, 6, nil),
		)

		p := New(tokens)
		program, err := p.Parse()
		if program != nil {
			t.Fatalf("Parse() returned partial program %#v after second composite failed", program)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("Parse() error = %T (%v), want *SyntaxError", err, err)
		}
		if syntaxErr.Message != wantMessage {
			t.Fatalf("error message = %q, want %q", syntaxErr.Message, wantMessage)
		}
		if syntaxErr.Position != position(4) {
			t.Fatalf("error position = %+v, want second composite failure position %+v", syntaxErr.Position, position(4))
		}
		if p.pos != 3 {
			t.Fatalf("cursor after second composite failure = %d, want second opener index 3", p.pos)
		}
		if p.depth != 0 {
			t.Fatalf("depth after second composite failure = %d, want 0", p.depth)
		}

		_, repeatedErr := p.Parse()
		if repeatedErr != err {
			t.Fatalf("cached Parse() error = %p, want original error %p", repeatedErr, err)
		}
		if p.pos != 3 {
			t.Fatalf("cursor after cached failure = %d, want 3", p.pos)
		}
		if p.depth != 0 {
			t.Fatalf("depth after cached failure = %d, want 0", p.depth)
		}
	})
}


// FuzzParserSequentialCompositeSuccessContinuation verifies that consecutive
// top-level composites leave the parser positioned for subsequent objects.
func FuzzParserSequentialCompositeSuccessContinuation(f *testing.F) {
	for _, seed := range [][]byte{
		{0, 0},
		{1, 2},
		{2, 1},
		{255, 255},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 2 {
			input = input[:2]
		}
		var selectors [2]byte
		copy(selectors[:], input)

		openKinds := [...]lexer.Kind{lexer.ArrayStart, lexer.ProcedureStart, lexer.DictionaryStart}
		closeKinds := [...]lexer.Kind{lexer.ArrayEnd, lexer.ProcedureEnd, lexer.DictionaryEnd}
		position := func(index int) lexer.Position {
			return lexer.Position{Offset: index * 2, Line: 1, Column: index*2 + 1}
		}
		token := func(kind lexer.Kind, index int, value any) lexer.Token {
			return lexer.Token{
				Kind: kind, Text: fmt.Sprint(value), Value: value,
				Start: position(index),
				End: lexer.Position{Offset: index*2 + 1, Line: 1, Column: index*2 + 2},
			}
		}

		firstKind := int(selectors[0] % 3)
		secondKind := int(selectors[1] % 3)
		tokens := []lexer.Token{
			token(openKinds[firstKind], 0, nil),
			token(lexer.Integer, 1, int64(101)),
			token(closeKinds[firstKind], 2, nil),
			token(openKinds[secondKind], 3, nil),
			token(lexer.Integer, 4, int64(202)),
			token(closeKinds[secondKind], 5, nil),
			token(lexer.Integer, 6, int64(303)),
			token(lexer.EOF, 7, nil),
		}

		p := New(tokens)
		program, err := p.Parse()
		if err != nil {
			t.Fatalf("Parse() error = %v, want success", err)
		}
		if program == nil || len(program.Nodes) != 3 {
			t.Fatalf("program = %#v, want three top-level nodes", program)
		}
		for i, want := range []struct {
			kind  NodeKind
			value int64
		}{
			{nodeKinds[firstKind], 101},
			{nodeKinds[secondKind], 202},
		} {
			node := program.Nodes[i]
			if node.Kind != want.kind {
				t.Errorf("node %d kind = %v, want %v", i, node.Kind, want.kind)
			}
			if len(node.Children) != 1 {
				t.Errorf("node %d children = %d, want 1", i, len(node.Children))
				continue
			}
			if got := node.Children[0].Token.Value; got != want.value {
				t.Errorf("node %d child value = %#v, want %d", i, got, want.value)
			}
		}
		if got := program.Nodes[2].Token.Value; got != int64(303) {
			t.Fatalf("trailing top-level atom = %#v, want 303", got)
		}
		if p.pos != len(tokens) {
			t.Fatalf("cursor after successful parse = %d, want %d", p.pos, len(tokens))
		}
		if p.depth != 0 {
			t.Fatalf("depth after successful parse = %d, want 0", p.depth)
		}

		again, againErr := p.Parse()
		if again != program || againErr != nil {
			t.Fatalf("cached Parse() = (%p, %v), want (%p, nil)", again, againErr, program)
		}
		if p.pos != len(tokens) || p.depth != 0 {
			t.Fatalf("parser state after cached success = (cursor %d, depth %d), want (%d, 0)", p.pos, p.depth, len(tokens))
		}
	})
}


// FuzzParserMixedCompositeNestingSuccess verifies successful mixed-kind
// nesting and that parsing continues through later top-level objects.
func FuzzParserMixedCompositeNestingSuccess(f *testing.F) {
	for _, seed := range [][]byte{
		{0, 1, 2, 0},
		{1, 2, 0, 1},
		{2, 0, 1, 2},
		{255, 255, 255, 255},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 4 {
			input = input[:4]
		}
		var selectors [4]byte
		copy(selectors[:], input)

		openKinds := [...]lexer.Kind{lexer.ArrayStart, lexer.ProcedureStart, lexer.DictionaryStart}
		closeKinds := [...]lexer.Kind{lexer.ArrayEnd, lexer.ProcedureEnd, lexer.DictionaryEnd}
		nodeKinds := [...]NodeKind{ArrayNode, ProcedureNode, DictionaryNode}
		position := func(index int) lexer.Position {
			return lexer.Position{Offset: index * 2, Line: 1, Column: index*2 + 1}
		}
		token := func(kind lexer.Kind, index int, value any) lexer.Token {
			return lexer.Token{
				Kind: kind, Text: fmt.Sprint(value), Value: value,
				Start: position(index),
				End: lexer.Position{Offset: index*2 + 1, Line: 1, Column: index*2 + 2},
			}
		}

		outerKind := int(selectors[0] % 3)
		innerKind := int(selectors[1] % 3)
		secondKind := int(selectors[2] % 3)
		leafValue := int64(410 + selectors[3])
		tailValue := int64(510 + selectors[0])
		tokens := []lexer.Token{
			token(openKinds[outerKind], 0, nil),
			token(openKinds[innerKind], 1, nil),
			token(lexer.Integer, 2, leafValue),
			token(closeKinds[innerKind], 3, nil),
			token(closeKinds[outerKind], 4, nil),
			token(openKinds[secondKind], 5, nil),
			token(lexer.Integer, 6, int64(620)),
			token(closeKinds[secondKind], 7, nil),
			token(lexer.Integer, 8, tailValue),
			token(lexer.EOF, 9, nil),
		}

		p := New(tokens)
		program, err := p.Parse()
		if err != nil {
			t.Fatalf("Parse() error = %v, want success", err)
		}
		if program == nil || len(program.Nodes) != 3 {
			t.Fatalf("program = %#v, want three top-level nodes", program)
		}

		first := program.Nodes[0]
		if first.Kind != nodeKinds[outerKind] || len(first.Children) != 1 {
			t.Fatalf("first composite = %#v, want %v with one child", first, nodeKinds[outerKind])
		}
		inner := first.Children[0]
		if inner.Kind != nodeKinds[innerKind] || len(inner.Children) != 1 {
			t.Fatalf("nested composite = %#v, want %v with one child", inner, nodeKinds[innerKind])
		}
		if got := inner.Children[0].Token.Value; got != leafValue {
			t.Fatalf("nested leaf = %#v, want %d", got, leafValue)
		}

		second := program.Nodes[1]
		if second.Kind != nodeKinds[secondKind] || len(second.Children) != 1 {
			t.Fatalf("second top-level composite = %#v, want %v with one child", second, nodeKinds[secondKind])
		}
		if got := second.Children[0].Token.Value; got != int64(620) {
			t.Fatalf("second composite child = %#v, want 620", got)
		}
		if got := program.Nodes[2].Token.Value; got != tailValue {
			t.Fatalf("trailing top-level atom = %#v, want %d", got, tailValue)
		}
		if p.pos != len(tokens) {
			t.Fatalf("cursor after successful parse = %d, want %d", p.pos, len(tokens))
		}
		if p.depth != 0 {
			t.Fatalf("depth after successful parse = %d, want 0", p.depth)
		}

		again, againErr := p.Parse()
		if again != program || againErr != nil {
			t.Fatalf("cached Parse() = (%p, %v), want (%p, nil)", again, againErr, program)
		}
		if p.pos != len(tokens) || p.depth != 0 {
			t.Fatalf("parser state after cached success = (cursor %d, depth %d), want (%d, 0)", p.pos, p.depth, len(tokens))
		}
	})
}


// FuzzParserTopLevelInvalidTokenIsolation checks malformed top-level tokens
// after valid objects and verifies EOF-boundary failures remain cached.
func FuzzParserTopLevelInvalidTokenIsolation(f *testing.F) {
	for _, seed := range [][]byte{
		{0, 0, 0},
		{1, 1, 1},
		{2, 2, 2},
		{255, 255, 255},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 3 {
			input = input[:3]
		}
		var selectors [3]byte
		copy(selectors[:], input)

		openKinds := [...]lexer.Kind{lexer.ArrayStart, lexer.ProcedureStart, lexer.DictionaryStart}
		closeKinds := [...]lexer.Kind{lexer.ArrayEnd, lexer.ProcedureEnd, lexer.DictionaryEnd}
		compositeKind := int(selectors[0] % 3)
		failureMode := selectors[1] % 3
		position := func(index int) lexer.Position {
			return lexer.Position{Offset: index * 3, Line: 1, Column: index*3 + 1}
		}
		token := func(kind lexer.Kind, index int, value any) lexer.Token {
			return lexer.Token{
				Kind: kind, Text: fmt.Sprint(value), Value: value,
				Start: position(index),
				End: lexer.Position{Offset: index*3 + 2, Line: 1, Column: index*3 + 3},
			}
		}

		tokens := []lexer.Token{
			token(lexer.Integer, 0, int64(71)),
			token(openKinds[compositeKind], 1, nil),
			token(lexer.Integer, 2, int64(72)),
			token(closeKinds[compositeKind], 3, nil),
		}
		wantMessage := ""
		wantPosition := position(4)
		wantCursor := 4
		switch failureMode {
		case 0:
			tokens = append(tokens,
				token(lexer.Illegal, 4, "@"),
				token(lexer.EOF, 5, nil),
			)
			wantMessage = "illegal token"
		case 1:
			tokens = append(tokens,
				token(lexer.Kind(255), 4, nil),
				token(lexer.EOF, 5, nil),
			)
			wantMessage = "unknown token kind 255"
		case 2:
			tokens = append(tokens,
				token(lexer.EOF, 4, nil),
				token(lexer.Integer, 5, int64(73)),
			)
			wantMessage = "tokens found after EOF"
			wantPosition = position(4)
			wantCursor = 5
		}

		p := New(tokens)
		program, err := p.Parse()
		if program != nil {
			t.Fatalf("Parse() returned partial program %#v after top-level failure", program)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("Parse() error = %T (%v), want *SyntaxError", err, err)
		}
		if syntaxErr.Message != wantMessage {
			t.Fatalf("error message = %q, want %q", syntaxErr.Message, wantMessage)
		}
		if syntaxErr.Position != wantPosition {
			t.Fatalf("error position = %+v, want %+v", syntaxErr.Position, wantPosition)
		}
		if p.pos != wantCursor {
			t.Fatalf("cursor after top-level failure = %d, want %d", p.pos, wantCursor)
		}
		if p.depth != 0 {
			t.Fatalf("depth after top-level failure = %d, want 0", p.depth)
		}

		cachedProgram, cachedErr := p.Parse()
		if cachedProgram != nil {
			t.Fatalf("cached Parse() program = %#v, want nil", cachedProgram)
		}
		if cachedErr != err {
			t.Fatalf("cached Parse() error = %p, want original error %p", cachedErr, err)
		}
		if p.pos != wantCursor || p.depth != 0 {
			t.Fatalf("state after cached failure = (cursor %d, depth %d), want (%d, 0)", p.pos, p.depth, wantCursor)
		}
	})
}


// FuzzParserCompositeDelimiterBoundaryMatrix exercises every composite
// opener/closer pairing and both explicit and truncated EOF boundaries.
func FuzzParserCompositeDelimiterBoundaryMatrix(f *testing.F) {
	for _, seed := range [][]byte{
		{0, 0, 0},
		{1, 1, 0},
		{2, 2, 0},
		{0, 1, 0},
		{1, 2, 1},
		{2, 0, 2},
		{255, 255, 255},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 3 {
			input = input[:3]
		}
		var selectors [3]byte
		copy(selectors[:], input)

		openKinds := [...]lexer.Kind{lexer.ArrayStart, lexer.ProcedureStart, lexer.DictionaryStart}
		closeKinds := [...]lexer.Kind{lexer.ArrayEnd, lexer.ProcedureEnd, lexer.DictionaryEnd}
		openIndex := int(selectors[0] % 3)
		closeIndex := int(selectors[1] % 3)
		boundaryMode := selectors[2] % 3
		position := func(index int) lexer.Position {
			return lexer.Position{Offset: index * 2, Line: 1, Column: index*2 + 1}
		}
		token := func(kind lexer.Kind, index int, value any) lexer.Token {
			return lexer.Token{
				Kind: kind, Text: fmt.Sprint(value), Value: value,
				Start: position(index),
				End: lexer.Position{Offset: index*2 + 1, Line: 1, Column: index*2 + 2},
			}
		}

		tokens := []lexer.Token{token(openKinds[openIndex], 0, nil)}
		wantErr := ""
		wantPosition := lexer.Position{}
		wantCursor := 0
		switch boundaryMode {
		case 0:
			tokens = append(tokens, token(closeKinds[closeIndex], 1, nil))
			if openIndex == closeIndex {
				tokens = append(tokens, token(lexer.EOF, 2, nil))
				wantCursor = 3
			} else {
				tokens = append(tokens, token(lexer.EOF, 2, nil))
				wantErr = "mismatched closing delimiter " + closeKinds[closeIndex].String()
				wantPosition = position(1)
			}
		case 1:
			tokens = append(tokens, token(lexer.EOF, 1, nil))
			wantErr = "unterminated "
			if openIndex == 2 {
				wantErr += "dictionary; expected >>"
			} else {
				wantErr += "composite; expected " + closeKinds[openIndex].String()
			}
			wantPosition = position(1)
		case 2:
			wantErr = "unterminated "
			if openIndex == 2 {
				wantErr += "dictionary; expected >>"
			} else {
				wantErr += "composite; expected " + closeKinds[openIndex].String()
			}
			wantPosition = position(0)
		}

		p := New(tokens)
		program, err := p.Parse()
		if wantErr == "" {
			if err != nil {
				t.Fatalf("Parse() error = %v, want success", err)
			}
			if program == nil || len(program.Nodes) != 1 || program.Nodes[0].Kind != []NodeKind{ArrayNode, ProcedureNode, DictionaryNode}[openIndex] {
				t.Fatalf("Parse() program = %#v, want one %v node", program, []NodeKind{ArrayNode, ProcedureNode, DictionaryNode}[openIndex])
			}
			if p.pos != wantCursor {
				t.Fatalf("cursor after successful boundary parse = %d, want %d", p.pos, wantCursor)
			}
			if p.depth != 0 {
				t.Fatalf("depth after successful boundary parse = %d, want 0", p.depth)
			}
			cached, cachedErr := p.Parse()
			if cached != program || cachedErr != nil {
				t.Fatalf("cached Parse() = (%p, %v), want (%p, nil)", cached, cachedErr, program)
			}
			return
		}

		if program != nil {
			t.Fatalf("Parse() returned partial program %#v, want nil", program)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("Parse() error = %T (%v), want *SyntaxError", err, err)
		}
		if syntaxErr.Message != wantErr {
			t.Fatalf("error message = %q, want %q", syntaxErr.Message, wantErr)
		}
		if syntaxErr.Position != wantPosition {
			t.Fatalf("error position = %+v, want %+v", syntaxErr.Position, wantPosition)
		}
		if p.pos != wantCursor {
			t.Fatalf("cursor after failed boundary parse = %d, want %d", p.pos, wantCursor)
		}
		if p.depth != 0 {
			t.Fatalf("depth after failed boundary parse = %d, want 0", p.depth)
		}
		cached, cachedErr := p.Parse()
		if cached != nil || cachedErr != err {
			t.Fatalf("cached Parse() = (%p, %p), want (nil, %p)", cached, cachedErr, err)
		}
		if p.pos != wantCursor || p.depth != 0 {
			t.Fatalf("state after cached boundary failure = (cursor %d, depth %d), want (%d, 0)", p.pos, p.depth, wantCursor)
		}
	})
}


// FuzzParserNestedFailureStateConsistency verifies that failures at varying
// mixed-composite depths unwind every active frame and remain cached.
func FuzzParserNestedFailureStateConsistency(f *testing.F) {
	for _, seed := range [][]byte{
		{0, 1, 2, 0, 0, 0},
		{2, 1, 0, 2, 1, 1},
		{1, 1, 1, 1, 2, 2},
		{255, 255, 255, 255, 255, 255},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 6 {
			input = input[:6]
		}
		var selectors [6]byte
		copy(selectors[:], input)

		openKinds := [...]lexer.Kind{lexer.ArrayStart, lexer.ProcedureStart, lexer.DictionaryStart}
		closeKinds := [...]lexer.Kind{lexer.ArrayEnd, lexer.ProcedureEnd, lexer.DictionaryEnd}
		nodeKinds := [...]NodeKind{ArrayNode, ProcedureNode, DictionaryNode}
		nesting := 1 + int(selectors[0]%4)
		failureMode := selectors[5] % 4

		position := func(index int) lexer.Position {
			return lexer.Position{Offset: index * 2, Line: 1, Column: index*2 + 1}
		}
		token := func(kind lexer.Kind, index int, value any) lexer.Token {
			return lexer.Token{
				Kind: kind, Text: fmt.Sprint(value), Value: value,
				Start: position(index),
				End: lexer.Position{Offset: index*2 + 1, Line: 1, Column: index*2 + 2},
			}
		}

		// A valid prefix ensures rollback is scoped to the failed outer
		// composite rather than rewinding already completed top-level objects.
		tokens := []lexer.Token{token(lexer.Integer, 0, int64(900))}
		kinds := make([]int, nesting)
		for i := 0; i < nesting; i++ {
			kinds[i] = (int(selectors[(i+1)%5]) + i) % 3
			tokens = append(tokens, token(openKinds[kinds[i]], len(tokens), nil))
		}

		var wantMessage string
		var wantPosition lexer.Position
		wantCursor := 1
		switch failureMode {
		case 0:
			tokens = append(tokens, token(lexer.Illegal, len(tokens), "@"))
			wantMessage = "illegal token"
			wantPosition = tokens[len(tokens)-1].Start
		case 1:
			wrongClose := closeKinds[(kinds[nesting-1]+1)%3]
			tokens = append(tokens, token(wrongClose, len(tokens), nil))
			wantMessage = "mismatched closing delimiter " + wrongClose.String()
			wantPosition = tokens[len(tokens)-1].Start
		case 2:
			tokens = append(tokens, token(lexer.EOF, len(tokens), nil))
			wantPosition = tokens[len(tokens)-1].Start
		case 3:
			wantPosition = tokens[len(tokens)-1].End
		}
		if failureMode == 2 || failureMode == 3 {
			innerKind := kinds[nesting-1]
			wantMessage = "unterminated "
			if innerKind == 2 {
				wantMessage += "dictionary; expected >>"
			} else {
				wantMessage += "composite; expected " + closeKinds[innerKind].String()
			}
		}

		p := NewWithMaxDepth(tokens, 8)
		program, firstErr := p.Parse()
		if program != nil {
			t.Fatalf("Parse() returned partial program %#v, want nil", program)
		}
		syntaxErr, ok := firstErr.(*SyntaxError)
		if !ok {
			t.Fatalf("Parse() error = %T (%v), want *SyntaxError", firstErr, firstErr)
		}
		if syntaxErr.Message != wantMessage {
			t.Fatalf("error message = %q, want %q", syntaxErr.Message, wantMessage)
		}
		if syntaxErr.Position != wantPosition {
			t.Fatalf("error position = %+v, want %+v", syntaxErr.Position, wantPosition)
		}
		if p.pos != wantCursor {
			t.Fatalf("cursor after nested failure = %d, want failed outer opener at %d", p.pos, wantCursor)
		}
		if p.depth != 0 {
			t.Fatalf("depth after nested failure = %d, want 0", p.depth)
		}

		cachedProgram, cachedErr := p.Parse()
		if cachedProgram != nil || cachedErr != firstErr {
			t.Fatalf("cached Parse() = (%p, %p), want (nil, %p)", cachedProgram, cachedErr, firstErr)
		}
		if p.pos != wantCursor || p.depth != 0 {
			t.Fatalf("state after cached nested failure = (cursor %d, depth %d), want (%d, 0)", p.pos, p.depth, wantCursor)
		}

	})
}


// FuzzParserTokenHeaderSnapshotIsolation verifies that caller mutations to
// token headers and slice entries cannot alter either successful or failed
// parsing after New has captured its construction-time snapshot.
func FuzzParserTokenHeaderSnapshotIsolation(f *testing.F) {
	for _, seed := range [][]byte{
		{0, 1, 2, 3},
		{1, 9, 8, 7},
		{2, 255, 0, 255},
		{255, 0, 255, 1},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 4 {
			input = input[:4]
		}
		var selectors [4]byte
		copy(selectors[:], input)

		kind := lexer.Integer
		value := any(int64(selectors[1])<<8 | int64(selectors[2]))
		wantMessage := ""
		if selectors[0]%2 == 1 {
			kind = lexer.Illegal
			value = "initial-illegal-token"
			wantMessage = "illegal token"
		}
		wantText := fmt.Sprint(value)
		wantPosition := lexer.Position{
			Offset: int(selectors[3]) + 10,
			Line:   int(selectors[2]) + 2,
			Column: int(selectors[1]) + 3,
		}
		wantEnd := lexer.Position{
			Offset: wantPosition.Offset + 2,
			Line:   wantPosition.Line,
			Column: wantPosition.Column + 2,
		}

		tokens := []lexer.Token{
			{Kind: kind, Text: wantText, Value: value, Start: wantPosition, End: wantEnd},
			{Kind: lexer.EOF},
		}
		p := New(tokens)

		// Change every observable field in the caller-owned token slice,
		// including the EOF entry, after the parser has been constructed.
		tokens[0].Kind = lexer.Illegal
		tokens[0].Text = "mutated-text"
		tokens[0].Value = "mutated-value"
		tokens[0].Start = lexer.Position{Offset: 900, Line: 90, Column: 90}
		tokens[0].End = lexer.Position{Offset: 901, Line: 90, Column: 91}
		tokens[1].Kind = lexer.Integer
		tokens[1].Text = "not-eof"
		tokens[1].Value = int64(999)
		tokens = append(tokens, lexer.Token{Kind: lexer.Illegal, Text: "appended"})

		firstProgram, firstErr := p.Parse()
		if wantMessage == "" {
			if firstErr != nil {
				t.Fatalf("Parse() error = %v, want success from original snapshot", firstErr)
			}
			if firstProgram == nil || len(firstProgram.Nodes) != 1 {
				t.Fatalf("Parse() program = %#v, want one original integer node", firstProgram)
			}
			got := firstProgram.Nodes[0].Token
			if got.Kind != lexer.Integer || got.Text != wantText || got.Value != value ||
				got.Start != wantPosition || got.End != wantEnd {
				t.Fatalf("parsed token = %#v, want original header (kind %v, text %q, value %#v, start %+v, end %+v)",
					got, lexer.Integer, wantText, value, wantPosition, wantEnd)
			}
			cachedProgram, cachedErr := p.Parse()
			if cachedProgram != firstProgram || cachedErr != nil {
				t.Fatalf("cached Parse() = (%p, %v), want (%p, nil)", cachedProgram, cachedErr, firstProgram)
			}
		} else {
			if firstProgram != nil {
				t.Fatalf("Parse() program = %#v, want nil for original illegal token", firstProgram)
			}
			syntaxErr, ok := firstErr.(*SyntaxError)
			if !ok {
				t.Fatalf("Parse() error = %T (%v), want *SyntaxError", firstErr, firstErr)
			}
			if syntaxErr.Message != wantMessage || syntaxErr.Position != wantPosition {
				t.Fatalf("SyntaxError = (%q, %+v), want (%q, %+v)",
					syntaxErr.Message, syntaxErr.Position, wantMessage, wantPosition)
			}
			cachedProgram, cachedErr := p.Parse()
			if cachedProgram != nil || cachedErr != firstErr {
				t.Fatalf("cached Parse() = (%p, %p), want (nil, %p)", cachedProgram, cachedErr, firstErr)
			}
		}
	})
}


// FuzzParserCrossTokenOverlappingPayloadViews varies the geometry and root
// order of overlapping mutable slices supplied by separate lexer tokens.
func FuzzParserCrossTokenOverlappingPayloadViews(f *testing.F) {
	for _, seed := range [][]byte{
		{3, 0, 1, 0},
		{7, 2, 5, 1},
		{10, 4, 8, 0},
		{255, 255, 255, 255},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 4 {
			input = input[:4]
		}
		var selectors [4]byte
		copy(selectors[:], input)

		backingLen := 3 + int(selectors[0]%8)
		leftStart := int(selectors[1]) % (backingLen - 2)
		overlap := leftStart + 1 + int(selectors[2])%(backingLen-leftStart-1)
		rightEnd := overlap + 1 + int(selectors[3])%(backingLen-overlap)
		anyBacking := make([]any, backingLen)
		byteBacking := make([]byte, backingLen)
		for i := 0; i < backingLen; i++ {
			anyBacking[i] = int64(100 + i)
			byteBacking[i] = byte(i + 20)
		}

		anyLeft := anyBacking[leftStart : overlap+1 : backingLen]
		anyRight := anyBacking[overlap:rightEnd:backingLen]
		byteLeft := byteBacking[leftStart : overlap+1 : backingLen]
		byteRight := byteBacking[overlap:rightEnd:backingLen]
		wantAnyOverlap := anyBacking[overlap]
		wantByteOverlap := byteBacking[overlap]

		forwardTokens := []lexer.Token{
			{Kind: lexer.HomogeneousNumberArray, Value: anyLeft},
			{Kind: lexer.HomogeneousNumberArray, Value: anyRight},
			{Kind: lexer.HomogeneousNumberArray, Value: []any{byteLeft}},
			{Kind: lexer.HomogeneousNumberArray, Value: []any{byteRight}},
		}
		reverseTokens := []lexer.Token{
			forwardTokens[3], forwardTokens[2], forwardTokens[1], forwardTokens[0],
		}
		for _, testCase := range []struct {
			name   string
			tokens []lexer.Token
			left   int
			right  int
			byteLeft int
			byteRight int
		}{
			{name: "forward roots", tokens: forwardTokens, left: 0, right: 1, byteLeft: 2, byteRight: 3},
			{name: "reverse roots", tokens: reverseTokens, left: 3, right: 2, byteLeft: 1, byteRight: 0},
		} {
			t.Run(testCase.name, func(t *testing.T) {
				p := New(testCase.tokens)
				clonedAnyLeft := p.tokens[testCase.left].Value.([]any)
				clonedAnyRight := p.tokens[testCase.right].Value.([]any)
				leftOverlap := overlap - leftStart
				if len(clonedAnyLeft) != leftOverlap+1 || clonedAnyRight[0] != wantAnyOverlap {
					t.Fatalf("cloned []any views = %#v / %#v, want overlap %#v", clonedAnyLeft, clonedAnyRight, wantAnyOverlap)
				}
				if &clonedAnyLeft[leftOverlap] != &clonedAnyRight[0] {
					t.Fatal("overlapping []any token views lost shared snapshot backing")
				}
				clonedAnyLeft[leftOverlap] = int64(777)
				if clonedAnyRight[0] != int64(777) {
					t.Fatal("write through first []any view was not visible through second")
				}
				if anyBacking[overlap] != wantAnyOverlap {
					t.Fatalf("snapshot []any write changed caller backing: %#v", anyBacking)
				}

				clonedByteLeft := p.tokens[testCase.byteLeft].Value.([]any)[0].([]byte)
				clonedByteRight := p.tokens[testCase.byteRight].Value.([]any)[0].([]byte)
				if len(clonedByteLeft) != leftOverlap+1 || clonedByteRight[0] != wantByteOverlap {
					t.Fatalf("cloned []byte views = %v / %v, want overlap %d", clonedByteLeft, clonedByteRight, wantByteOverlap)
				}
				if &clonedByteLeft[leftOverlap] != &clonedByteRight[0] {
					t.Fatal("overlapping []byte token views lost shared snapshot backing")
				}
				clonedByteLeft[leftOverlap] = 0
				if clonedByteRight[0] != 0 {
					t.Fatal("write through first []byte view was not visible through second")
				}
				if byteBacking[overlap] != wantByteOverlap {
					t.Fatalf("snapshot []byte write changed caller backing: %v", byteBacking)
				}
			})
		}
	})
}


// FuzzParserSharedCyclicBOSRootsAcrossTokens varies scalar metadata and token
// order while multiple roots reference one mixed cyclic BOS/slice object graph.
func FuzzParserSharedCyclicBOSRootsAcrossTokens(f *testing.F) {
	for _, seed := range [][]byte{
		{53, 11, 22, 0},
		{0, 255, 1, 1},
		{127, 64, 192, 0},
		{255, 255, 255, 1},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 4 {
			input = input[:4]
		}
		var selectors [4]byte
		copy(selectors[:], input)
		leafValue := int64(selectors[0])*257 + int64(selectors[1])
		firstTag, secondTag := selectors[2], selectors[3]
		firstStart := lexer.Position{Offset: int(selectors[0]) + 10, Line: 3, Column: 2}
		firstEnd := lexer.Position{Offset: firstStart.Offset + 8, Line: firstStart.Line, Column: firstStart.Column + 8}
		secondStart := lexer.Position{Offset: int(selectors[1]) + 30, Line: 7, Column: 4}
		secondEnd := lexer.Position{Offset: secondStart.Offset + 8, Line: secondStart.Line, Column: secondStart.Column + 8}

		sequence := &lexer.BinaryObjectSequence{
			TopLevelCount: 2,
			Tag:           firstTag,
			Objects: []lexer.BinaryObject{
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
				{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 2, Length: 2}},
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
				{Type: 1, Value: leafValue},
			},
		}
		sequence.Objects[3].Length = uint32(secondTag)
		mixedBytes := []byte{selectors[0], selectors[1], selectors[2], selectors[3]}
		mixedPayload := []any{sequence, mixedBytes}
		tokens := []lexer.Token{
			{Kind: lexer.BinaryObjectSequence, Value: sequence, Start: firstStart, End: firstEnd},
			{Kind: lexer.BinaryObjectSequence, Value: sequence, Start: secondStart, End: secondEnd},
			{Kind: lexer.String, Value: mixedPayload},
			{Kind: lexer.EOF},
		}
		if selectors[3]&1 != 0 {
			tokens[0], tokens[1] = tokens[1], tokens[0]
		}
		wantStarts := []lexer.Position{tokens[0].Start, tokens[1].Start}
		wantEnds := []lexer.Position{tokens[0].End, tokens[1].End}

		p := NewWithMaxDepth(tokens, 5)
		clonedFirst := p.tokens[0].Value.(*lexer.BinaryObjectSequence)
		clonedSecond := p.tokens[1].Value.(*lexer.BinaryObjectSequence)
		if clonedFirst != clonedSecond {
			t.Fatal("shared BOS token roots were cloned into distinct graph nodes")
		}
		if clonedFirst == sequence {
			t.Fatal("parser snapshot retained caller-owned BOS sequence")
		}
		clonedMixed := p.tokens[2].Value.([]any)
		if clonedMixed[0] != clonedFirst {
			t.Fatal("ordinary token payload does not point to the shared BOS snapshot")
		}
		clonedMixedBytes := clonedMixed[1].([]byte)
		mixedBytes[0] ^= 0xff
		if clonedMixedBytes[0] != selectors[0] {
			t.Fatal("ordinary nested byte payload aliases caller-owned storage")
		}
		sequence.Tag = firstTag ^ 0xff
		sequence.Objects[3].Value = int64(-1)
		if clonedFirst.Tag != firstTag || clonedFirst.Objects[3].Value != leafValue {
			t.Fatal("mutating source BOS graph changed the detached parser snapshot")
		}

		program, err := p.Parse()
		if err != nil {
			t.Fatalf("Parse() shared cyclic BOS graph: %v", err)
		}
		if program == nil || len(program.Nodes) != 3 {
			t.Fatalf("program = %#v, want two BOS roots and one ordinary token", program)
		}
		for i := 0; i < 2; i++ {
			wrapper := program.Nodes[i]
			if wrapper.Kind != ArrayNode || len(wrapper.Children) != 2 {
				t.Fatalf("BOS root %d = %#v, want two declared roots", i, wrapper)
			}
			outer, direct := wrapper.Children[0], wrapper.Children[1]
			if outer.Kind != ArrayNode || len(outer.Children) != 1 ||
				direct.Kind != ArrayNode || len(direct.Children) != 2 {
				t.Fatalf("BOS root %d has unexpected outer/direct structure: %#v", i, wrapper)
			}
			shared := outer.Children[0]
			if shared.Kind != ArrayNode || len(shared.Children) != 2 {
				t.Fatalf("BOS root %d shared child = %#v, want cycle and scalar", i, shared)
			}
			cycle := shared.Children[0]
			if cycle.Kind != ArrayNode || len(cycle.Children) != 1 ||
				cycle.Children[0].Kind != ArrayNode || len(cycle.Children[0].Children) != 0 {
				t.Fatalf("BOS root %d cycle closure = %#v, want finite cycle terminator", i, cycle)
			}
			leaf := shared.Children[1]
			if leaf.Kind != AtomNode || leaf.Token.Kind != lexer.Integer || leaf.Token.Value != leafValue {
				t.Fatalf("BOS root %d leaf = %#v, want integer %d", i, leaf, leafValue)
			}
			if wrapper.Token.Start != wantStarts[i] || wrapper.Token.End != wantEnds[i] {
				t.Fatalf("BOS root %d span = %+v..%+v, want %+v..%+v", i, wrapper.Token.Start, wrapper.Token.End, wantStarts[i], wantEnds[i])
			}
			var checkMetadata func(Node)
			checkMetadata = func(node Node) {
				t.Helper()
				if node.Token.Start != wantStarts[i] || node.Token.End != wantEnds[i] {
					t.Fatalf("BOS root %d descendant span = %+v..%+v, want root span %+v..%+v", i, node.Token.Start, node.Token.End, wantStarts[i], wantEnds[i])
				}
				if node.Token.Text != fmt.Sprint(node.Token.Value) {
					t.Fatalf("BOS root %d descendant Token.Text = %q, want formatted Value %q", i, node.Token.Text, fmt.Sprint(node.Token.Value))
				}
				for _, child := range node.Children {
					checkMetadata(child)
				}
			}
			for _, child := range wrapper.Children {
				checkMetadata(child)
			}
		}
		if program.Nodes[2].Token.Kind != lexer.String {
			t.Fatalf("ordinary mixed-graph node token kind = %v, want String", program.Nodes[2].Token.Kind)
		}
		parsedMixed, ok := program.Nodes[2].Token.Value.([]any)
		if !ok || len(parsedMixed) != 2 || parsedMixed[0] != clonedFirst {
			t.Fatalf("ordinary token payload = %#v, want shared cloned graph and bytes", program.Nodes[2].Token.Value)
		}
		parsedBytes, ok := parsedMixed[1].([]byte)
		if !ok || parsedBytes[0] != selectors[0] {
			t.Fatalf("ordinary token nested bytes = %#v, want detached original bytes", parsedMixed[1])
		}

		firstLeaf := &program.Nodes[0].Children[0].Children[0].Children[1]
		secondLeaf := &program.Nodes[1].Children[0].Children[0].Children[1]
		firstLeaf.Token.Value = int64(-2)
		firstLeaf.Token.Text = "mutated-first-root"
		firstLeaf.Token.Start.Offset--
		if got := secondLeaf.Token.Value; got != leafValue {
			t.Fatalf("ASTs for shared BOS roots alias values: second leaf = %#v, want %d", got, leafValue)
		}
		if secondLeaf.Token.Text != fmt.Sprint(leafValue) || secondLeaf.Token.Start != wantStarts[1] || secondLeaf.Token.End != wantEnds[1] {
			t.Fatalf("mutating first root metadata changed second leaf: %#v", secondLeaf.Token)
		}
		if clonedFirst.Objects[3].Value != leafValue {
			t.Fatalf("mutating AST metadata changed parser's BOS snapshot value to %#v", clonedFirst.Objects[3].Value)
		}
		cachedProgram, cachedErr := p.Parse()
		if cachedProgram != program || cachedErr != nil {
			t.Fatalf("cached Parse() = (%p, %v), want (%p, nil)", cachedProgram, cachedErr, program)
		}
	})
}


// FuzzBinaryObjectNodeSharedCycleDepthIsolation varies depth limits and root
// traversal order for roots that converge on one cyclic BOS subgraph.
func FuzzBinaryObjectNodeSharedCycleDepthIsolation(f *testing.F) {
	for _, seed := range [][]byte{
		{0, 0, 0},
		{1, 1, 1},
		{2, 255, 17},
		{255, 0, 99},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 3 {
			input = input[:3]
		}
		var selectors [3]byte
		copy(selectors[:], input)
		maxDepth := 4 + int(selectors[0]%3)
		start := lexer.Position{
			Offset: int(selectors[1]) + 100,
			Line:   int(selectors[2]) + 1,
			Column: int(selectors[1]%17) + 1,
		}
		end := lexer.Position{Offset: start.Offset + 18, Line: start.Line, Column: start.Column + 18}
		seq := &lexer.BinaryObjectSequence{
			Objects: []lexer.BinaryObject{
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}},
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}},
				{Type: 1, Value: int64(selectors[2])},
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 5, Length: 1}},
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}},
			},
		}
		assertPath := func(path map[int]bool, label string) {
			t.Helper()
			if len(path) != 1 || !path[77] {
				t.Fatalf("%s path = %#v, want only preserved caller mark 77", label, path)
			}
		}
		assertDepthError := func(err error, label string) {
			t.Helper()
			syntaxErr, ok := err.(*SyntaxError)
			if !ok || syntaxErr.Message != "binary object nesting depth exceeded" {
				t.Fatalf("%s error = %#v, want binary object nesting depth SyntaxError", label, err)
			}
			if syntaxErr.Position != start {
				t.Fatalf("%s error position = %+v, want %+v", label, syntaxErr.Position, start)
			}
		}
		assertDeep := func(node Node, label string) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 1 ||
				len(node.Children[0].Children) != 1 ||
				len(node.Children[0].Children[0].Children) != 1 ||
				len(node.Children[0].Children[0].Children[0].Children[0].Children) != 0 {
				t.Fatalf("%s node = %#v, want deep finite shared-cycle expansion", label, node)
			}
		}
		assertShallow := func(node Node, label string) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 1 ||
				len(node.Children[0].Children) != 1 ||
				len(node.Children[0].Children[0].Children[0].Children) != 0 {
				t.Fatalf("%s node = %#v, want shallow finite shared-cycle expansion", label, node)
			}
		}

		path := map[int]bool{77: true}
		deepFirst := selectors[2]&1 == 0
		if deepFirst {
			deep, deepErr := binaryObjectNode(seq, 0, path, 1, start, end, maxDepth)
			if maxDepth < 5 {
				assertDepthError(deepErr, "deep-first root")
				assertPath(path, "after deep-first failure")
			} else {
				if deepErr != nil {
					t.Fatalf("deep-first root at depth %d: %v", maxDepth, deepErr)
				}
				assertDeep(deep, "deep-first root")
				assertPath(path, "after deep-first success")
			}

			shallow, shallowErr := binaryObjectNode(seq, 1, path, 1, start, end, maxDepth)
			if maxDepth < 4 {
				assertDepthError(shallowErr, "shallow root after deep attempt")
			} else {
				if shallowErr != nil {
					t.Fatalf("shallow root after deep attempt at depth %d: %v", maxDepth, shallowErr)
				}
				assertShallow(shallow, "shallow root after deep attempt")
			}
			assertPath(path, "after shallow root")

			retry, retryErr := binaryObjectNode(seq, 0, path, 1, start, end, maxDepth)
			if maxDepth < 5 {
				assertDepthError(retryErr, "deep retry")
			} else {
				if retryErr != nil {
					t.Fatalf("deep retry at depth %d: %v", maxDepth, retryErr)
				}
				assertDeep(retry, "deep retry")
			}
			assertPath(path, "after deep retry")
		} else {
			shallow, shallowErr := binaryObjectNode(seq, 1, path, 1, start, end, maxDepth)
			if maxDepth < 4 {
				assertDepthError(shallowErr, "shallow-first root")
			} else {
				if shallowErr != nil {
					t.Fatalf("shallow-first root at depth %d: %v", maxDepth, shallowErr)
				}
				assertShallow(shallow, "shallow-first root")
			}
			assertPath(path, "after shallow-first attempt")

			deep, deepErr := binaryObjectNode(seq, 0, path, 1, start, end, maxDepth)
			if maxDepth < 5 {
				assertDepthError(deepErr, "deep root after shallow attempt")
			} else {
				if deepErr != nil {
					t.Fatalf("deep root after shallow attempt at depth %d: %v", maxDepth, deepErr)
				}
				assertDeep(deep, "deep root after shallow attempt")
			}
			assertPath(path, "after deep root")

			shallowRetry, shallowRetryErr := binaryObjectNode(seq, 1, path, 1, start, end, maxDepth)
			if maxDepth < 4 {
				assertDepthError(shallowRetryErr, "shallow retry")
			} else {
				if shallowRetryErr != nil {
					t.Fatalf("shallow retry at depth %d: %v", maxDepth, shallowRetryErr)
				}
				assertShallow(shallowRetry, "shallow retry")
			}
			assertPath(path, "after shallow retry")
		}
	})
}


// FuzzBinaryObjectNodeSharedMalformedLeafIsolation varies source metadata and
// malformed leaf text while multiple roots converge on the same bad record.
func FuzzBinaryObjectNodeSharedMalformedLeafIsolation(f *testing.F) {
	for _, seed := range [][]byte{
		{0, 0, 0, 0},
		{1, 2, 3, 4},
		{127, 255, 17, 91},
		{255, 0, 255, 1},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 4 {
			input = input[:4]
		}
		var selectors [4]byte
		copy(selectors[:], input)
		malformedPayload := fmt.Sprintf("invalid-%d-%d", selectors[0], selectors[1])
		validValue := int64(selectors[2])*256 + int64(selectors[3])
		start := lexer.Position{
			Offset: int(selectors[0]) + 500,
			Line:   int(selectors[1]) + 1,
			Column: int(selectors[2]) + 1,
		}
		end := lexer.Position{
			Offset: start.Offset + len(malformedPayload) + 3,
			Line:   start.Line,
			Column: start.Column + len(malformedPayload) + 3,
		}
		seq := &lexer.BinaryObjectSequence{
			Objects: []lexer.BinaryObject{
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
				{Type: 1, Value: malformedPayload},
				{Type: 1, Value: validValue},
			},
		}
		path := map[int]bool{0: false, 77: true, 88: false}
		assertPathRestored := func(label string) {
			t.Helper()
			if len(path) != 3 {
				t.Fatalf("%s path = %#v, want exactly three caller-owned marks", label, path)
			}
			for key, want := range map[int]bool{0: false, 77: true, 88: false} {
				if got, ok := path[key]; !ok || got != want {
					t.Fatalf("%s path[%d] = %v (present %v), want %v", label, key, got, ok, want)
				}
			}
			if _, ok := path[1]; ok || path[2] {
				t.Fatalf("%s path contains leaked traversal marks: %#v", label, path)
			}
		}
		assertMalformed := func(root int, label string) string {
			t.Helper()
			_, err := binaryObjectNode(seq, root, path, 1, start, end, 8)
			syntaxErr, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("%s error = %#v, want *SyntaxError", label, err)
			}
			if syntaxErr.Message != "binary integer object has invalid payload" {
				t.Fatalf("%s error message = %q, want invalid integer payload", label, syntaxErr.Message)
			}
			if syntaxErr.Position != start {
				t.Fatalf("%s error position = %+v, want %+v", label, syntaxErr.Position, start)
			}
			assertPathRestored(label)
			return err.Error()
		}

		firstError := assertMalformed(0, "first shared root")
		secondError := assertMalformed(1, "second shared root")
		if firstError != secondError {
			t.Fatalf("shared root errors differ: %q != %q", firstError, secondError)
		}

		valid, err := binaryObjectNode(seq, 3, path, 1, start, end, 8)
		if err != nil {
			t.Fatalf("valid independent root after failures: %v", err)
		}
		if valid.Kind != AtomNode || valid.Token.Kind != lexer.Integer ||
			valid.Token.Value != validValue || valid.Token.Start != start || valid.Token.End != end {
			t.Fatalf("valid independent node = %#v, want integer %d with supplied positions", valid, validValue)
		}
		assertPathRestored("after independent success")

		retryError := assertMalformed(0, "failed root retry")
		if retryError != firstError {
			t.Fatalf("retry error = %q, want stable error %q", retryError, firstError)
		}
	})
}


// FuzzBinaryObjectNodeSharedMalformedPayloadKinds exercises distinct BOS
// record-validation branches when multiple roots converge on one malformed
// leaf, and verifies that failures do not poison later traversals.
func FuzzBinaryObjectNodeSharedMalformedPayloadKinds(f *testing.F) {
	for _, seed := range [][]byte{
		{0, 0, 0},
		{1, 17, 29},
		{2, 127, 255},
		{3, 255, 1},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 3 {
			input = input[:3]
		}
		var selectors [3]byte
		copy(selectors[:], input)
		validValue := int64(selectors[1])*256 + int64(selectors[2])
		start := lexer.Position{
			Offset: int(selectors[1]) + 700,
			Line:   int(selectors[2]) + 1,
			Column: int(selectors[0]) + 1,
		}
		end := lexer.Position{Offset: start.Offset + 24, Line: start.Line, Column: start.Column + 24}

		malformed := lexer.BinaryObject{}
		wantMessage := ""
		switch selectors[0] % 4 {
		case 0:
			malformed = lexer.BinaryObject{Type: 2, Length: 32, Value: float64(validValue)}
			wantMessage = "binary real object has invalid fixed-point scale metadata"
		case 1:
			malformed = lexer.BinaryObject{Type: 3, Length: 1, Value: validValue}
			wantMessage = "binary name object type 3 has invalid payload"
		case 2:
			malformed = lexer.BinaryObject{Type: 5, Length: 1, Value: "mismatch"}
			wantMessage = "binary string object has inconsistent length metadata"
		case 3:
			malformed = lexer.BinaryObject{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: -1, Length: 1}}
			wantMessage = "binary array reference has negative offset or length"
		}

		seq := &lexer.BinaryObjectSequence{
			Objects: []lexer.BinaryObject{
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
				malformed,
				{Type: 1, Value: validValue},
			},
		}
		path := map[int]bool{0: false, 77: true, 88: false}
		assertPath := func(label string) {
			t.Helper()
			want := map[int]bool{0: false, 77: true, 88: false}
			if len(path) != len(want) {
				t.Fatalf("%s path = %#v, want caller marks only", label, path)
			}
			for key, value := range want {
				if got, ok := path[key]; !ok || got != value {
					t.Fatalf("%s path[%d] = %v (present %v), want %v", label, key, got, ok, value)
				}
			}
		}
		assertMalformed := func(root int, label string) string {
			t.Helper()
			_, err := binaryObjectNode(seq, root, path, 1, start, end, 8)
			syntaxErr, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("%s error = %#v, want *SyntaxError", label, err)
			}
			if syntaxErr.Message != wantMessage {
				t.Fatalf("%s message = %q, want %q", label, syntaxErr.Message, wantMessage)
			}
			if syntaxErr.Position != start {
				t.Fatalf("%s position = %+v, want %+v", label, syntaxErr.Position, start)
			}
			assertPath(label)
			return err.Error()
		}

		first := assertMalformed(0, "first root")
		second := assertMalformed(1, "second root")
		if first != second {
			t.Fatalf("converging root errors differ: %q != %q", first, second)
		}

		valid, err := binaryObjectNode(seq, 3, path, 1, start, end, 8)
		if err != nil {
			t.Fatalf("independent valid scalar after malformed roots: %v", err)
		}
		if valid.Kind != AtomNode || valid.Token.Kind != lexer.Integer ||
			valid.Token.Value != validValue || valid.Token.Start != start || valid.Token.End != end {
			t.Fatalf("valid scalar = %#v, want integer %d with supplied positions", valid, validValue)
		}
		assertPath("after independent success")

		retry := assertMalformed(0, "failed root retry")
		if retry != first {
			t.Fatalf("retry error = %q, want stable error %q", retry, first)
		}
	})
}


// FuzzBinaryObjectNodeSharedSentinelBooleanAndUnsupportedIsolation extends
// shared malformed-leaf coverage to sentinel, boolean, and unsupported types.
func FuzzBinaryObjectNodeSharedSentinelBooleanAndUnsupportedIsolation(f *testing.F) {
	for _, seed := range [][]byte{
		{0, 0, 1},
		{1, 17, 29},
		{2, 127, 255},
		{3, 255, 1},
		{4, 42, 99},
		{5, 200, 3},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 3 {
			input = input[:3]
		}
		var selectors [3]byte
		copy(selectors[:], input)
		validValue := int64(selectors[1])*256 + int64(selectors[2])
		start := lexer.Position{
			Offset: int(selectors[1]) + 900,
			Line:   int(selectors[2]) + 1,
			Column: int(selectors[0]) + 1,
		}
		end := lexer.Position{Offset: start.Offset + 26, Line: start.Line, Column: start.Column + 26}

		malformed := lexer.BinaryObject{}
		wantMessage := ""
		switch selectors[0] % 6 {
		case 0:
			malformed = lexer.BinaryObject{Type: 0, Length: 1}
			wantMessage = "binary object type 0 has invalid length metadata"
		case 1:
			malformed = lexer.BinaryObject{Type: 10, Value: int64(validValue)}
			wantMessage = "binary object type 10 has invalid payload"
		case 2:
			malformed = lexer.BinaryObject{Type: 4, Length: 1, Value: true}
			wantMessage = "binary boolean object has invalid length metadata"
		case 3:
			malformed = lexer.BinaryObject{Type: 4, Value: int64(validValue)}
			wantMessage = "binary boolean object has invalid payload"
		case 4:
			malformed = lexer.BinaryObject{Type: 6, Length: 1, Value: lexer.EncodedSystemName{Index: uint16(selectors[1])}}
			wantMessage = "binary name object type 6 has invalid system-name metadata"
		case 5:
			malformed = lexer.BinaryObject{Type: 7}
			wantMessage = "unsupported binary object type 7"
		}

		seq := &lexer.BinaryObjectSequence{
			Objects: []lexer.BinaryObject{
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
				malformed,
				{Type: 1, Value: validValue},
			},
		}
		path := map[int]bool{0: false, 77: true, 88: false}
		assertPath := func(label string) {
			t.Helper()
			want := map[int]bool{0: false, 77: true, 88: false}
			if len(path) != len(want) {
				t.Fatalf("%s path = %#v, want caller marks only", label, path)
			}
			for key, value := range want {
				if got, ok := path[key]; !ok || got != value {
					t.Fatalf("%s path[%d] = %v (present %v), want %v", label, key, got, ok, value)
				}
			}
		}
		assertMalformed := func(root int, label string) string {
			t.Helper()
			_, err := binaryObjectNode(seq, root, path, 1, start, end, 8)
			syntaxErr, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("%s error = %#v, want *SyntaxError", label, err)
			}
			if syntaxErr.Message != wantMessage {
				t.Fatalf("%s message = %q, want %q", label, syntaxErr.Message, wantMessage)
			}
			if syntaxErr.Position != start {
				t.Fatalf("%s position = %+v, want %+v", label, syntaxErr.Position, start)
			}
			assertPath(label)
			return err.Error()
		}

		first := assertMalformed(0, "first root")
		second := assertMalformed(1, "second root")
		if first != second {
			t.Fatalf("converging root errors differ: %q != %q", first, second)
		}

		valid, err := binaryObjectNode(seq, 3, path, 1, start, end, 8)
		if err != nil {
			t.Fatalf("independent valid scalar after malformed roots: %v", err)
		}
		if valid.Kind != AtomNode || valid.Token.Kind != lexer.Integer ||
			valid.Token.Value != validValue || valid.Token.Start != start || valid.Token.End != end {
			t.Fatalf("valid scalar = %#v, want integer %d with supplied positions", valid, validValue)
		}
		assertPath("after independent success")

		retry := assertMalformed(0, "failed root retry")
		if retry != first {
			t.Fatalf("retry error = %q, want stable error %q", retry, first)
		}
	})
}


// FuzzBinaryObjectNodeSharedArrayRangeErrorIsolation checks that malformed
// array-reference ranges do not leak traversal state between converging roots.
func FuzzBinaryObjectNodeSharedArrayRangeErrorIsolation(f *testing.F) {
	for _, seed := range [][]byte{
		{0, 0, 1},
		{1, 17, 29},
		{2, 127, 255},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 3 {
			input = input[:3]
		}
		var selectors [3]byte
		copy(selectors[:], input)
		validValue := int64(selectors[1])*256 + int64(selectors[2])
		start := lexer.Position{
			Offset: int(selectors[1]) + 1100,
			Line:   int(selectors[2]) + 1,
			Column: int(selectors[0]) + 1,
		}
		end := lexer.Position{Offset: start.Offset + 28, Line: start.Line, Column: start.Column + 28}

		ref := lexer.BinaryArrayReference{Offset: -1, Length: 1}
		wantMessage := "binary array reference has negative offset or length"
		switch selectors[0] % 3 {
		case 0:
			ref = lexer.BinaryArrayReference{Offset: -1 - int(selectors[1]), Length: 1}
			wantMessage = "binary array reference has negative offset or length"
		case 1:
			ref = lexer.BinaryArrayReference{Offset: 4 + int(selectors[1]), Length: 1}
			wantMessage = "binary array reference is outside sequence"
		case 2:
			ref = lexer.BinaryArrayReference{Offset: 2, Length: 3 + int(selectors[1])}
			wantMessage = "binary array reference is outside sequence"
		}

		seq := &lexer.BinaryObjectSequence{
			Objects: []lexer.BinaryObject{
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
				{Type: 9, Length: uint16(ref.Length), Value: ref},
				{Type: 1, Value: validValue},
			},
		}
		path := map[int]bool{0: false, 77: true, 88: false}
		assertPath := func(label string) {
			t.Helper()
			want := map[int]bool{0: false, 77: true, 88: false}
			if len(path) != len(want) {
				t.Fatalf("%s path = %#v, want caller marks only", label, path)
			}
			for key, value := range want {
				if got, ok := path[key]; !ok || got != value {
					t.Fatalf("%s path[%d] = %v (present %v), want %v", label, key, got, ok, value)
				}
			}
		}
		assertMalformed := func(root int, label string) string {
			t.Helper()
			_, err := binaryObjectNode(seq, root, path, 1, start, end, 8)
			syntaxErr, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("%s error = %#v, want *SyntaxError", label, err)
			}
			if syntaxErr.Message != wantMessage {
				t.Fatalf("%s message = %q, want %q", label, syntaxErr.Message, wantMessage)
			}
			if syntaxErr.Position != start {
				t.Fatalf("%s position = %+v, want %+v", label, syntaxErr.Position, start)
			}
			assertPath(label)
			return err.Error()
		}

		first := assertMalformed(0, "first root")
		second := assertMalformed(1, "second root")
		if first != second {
			t.Fatalf("converging root errors differ: %q != %q", first, second)
		}

		valid, err := binaryObjectNode(seq, 3, path, 1, start, end, 8)
		if err != nil {
			t.Fatalf("independent valid scalar after malformed roots: %v", err)
		}
		if valid.Kind != AtomNode || valid.Token.Kind != lexer.Integer ||
			valid.Token.Value != validValue || valid.Token.Start != start || valid.Token.End != end {
			t.Fatalf("valid scalar = %#v, want integer %d with supplied positions", valid, validValue)
		}
		assertPath("after independent success")

		retry := assertMalformed(0, "failed root retry")
		if retry != first {
			t.Fatalf("retry error = %q, want stable error %q", retry, first)
		}
	})
}


// FuzzBinaryObjectNodeSharedCycleDepthBoundary isolates the exact depth limit
// for two roots that enter the same two-node cycle.
func FuzzBinaryObjectNodeSharedCycleDepthBoundary(f *testing.F) {
	for _, seed := range [][]byte{
		{0, 0, 0},
		{1, 1, 1},
		{2, 7, 2},
		{3, 255, 0},
		{4, 31, 1},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 3 {
			input = input[:3]
		}
		var selectors [3]byte
		copy(selectors[:], input)
		startDepth := 1 + int(selectors[1]%8)
		// The closing reference is visited at startDepth+3. Exercise the
		// immediately-below, exact, and immediately-above maxDepth values.
		maxDepth := startDepth + 2 + int(selectors[0]%3)
		start := lexer.Position{
			Offset: int(selectors[1]) + 1300,
			Line:   int(selectors[2]) + 1,
			Column: int(selectors[0]) + 1,
		}
		end := lexer.Position{Offset: start.Offset + 30, Line: start.Line, Column: start.Column + 30}
		validValue := int64(selectors[1])*256 + int64(selectors[2])
		seq := &lexer.BinaryObjectSequence{
			Objects: []lexer.BinaryObject{
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 3, Length: 1}},
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
				{Type: 1, Value: validValue},
			},
		}
		path := map[int]bool{77: true, 88: false}
		assertPath := func(label string) {
			t.Helper()
			if len(path) != 2 || !path[77] || path[88] {
				t.Fatalf("%s path = %#v, want preserved caller marks {77:true, 88:false}", label, path)
			}
		}
		assertDepthError := func(err error, label string) {
			t.Helper()
			syntaxErr, ok := err.(*SyntaxError)
			if !ok || syntaxErr.Message != "binary object nesting depth exceeded" {
				t.Fatalf("%s error = %#v, want binary object nesting depth SyntaxError", label, err)
			}
			if syntaxErr.Position != start {
				t.Fatalf("%s position = %+v, want %+v", label, syntaxErr.Position, start)
			}
		}
		assertCycleTree := func(node Node, label string) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 1 {
				t.Fatalf("%s root = %#v, want one child", label, node)
			}
			first := node.Children[0]
			if first.Kind != ArrayNode || len(first.Children) != 1 {
				t.Fatalf("%s first shared node = %#v, want one child", label, first)
			}
			second := first.Children[0]
			if second.Kind != ArrayNode || len(second.Children) != 1 {
				t.Fatalf("%s second shared node = %#v, want cycle-closing child", label, second)
			}
			closing := second.Children[0]
			if closing.Kind != ArrayNode || len(closing.Children) != 0 {
				t.Fatalf("%s cycle closure = %#v, want finite leaf array", label, closing)
			}
		}
		parseRoot := func(root int, label string) (Node, error) {
			t.Helper()
			node, err := binaryObjectNode(seq, root, path, startDepth, start, end, maxDepth)
			assertPath(label)
			return node, err
		}

		shouldSucceed := maxDepth >= startDepth+3
		first, firstErr := parseRoot(0, "first root")
		second, secondErr := parseRoot(1, "second root")
		if shouldSucceed {
			if firstErr != nil || secondErr != nil {
				t.Fatalf("roots at maxDepth %d should succeed: first=%v second=%v", maxDepth, firstErr, secondErr)
			}
			assertCycleTree(first, "first root")
			assertCycleTree(second, "second root")
		} else {
			assertDepthError(firstErr, "first root")
			assertDepthError(secondErr, "second root")
			if firstErr.Error() != secondErr.Error() {
				t.Fatalf("shared-cycle errors differ: %q != %q", firstErr, secondErr)
			}
		}

		scalar, scalarErr := binaryObjectNode(seq, 4, path, startDepth, start, end, maxDepth)
		if scalarErr != nil {
			t.Fatalf("independent scalar after cycle traversal: %v", scalarErr)
		}
		if scalar.Kind != AtomNode || scalar.Token.Kind != lexer.Integer ||
			scalar.Token.Value != validValue || scalar.Token.Start != start || scalar.Token.End != end {
			t.Fatalf("independent scalar = %#v, want integer %d", scalar, validValue)
		}
		assertPath("after independent scalar")

		retry, retryErr := parseRoot(0, "first root retry")
		if shouldSucceed {
			if retryErr != nil {
				t.Fatalf("successful root retry: %v", retryErr)
			}
			assertCycleTree(retry, "first root retry")
		} else {
			assertDepthError(retryErr, "first root retry")
			if retryErr.Error() != firstErr.Error() {
				t.Fatalf("retry error = %q, want %q", retryErr, firstErr)
			}
		}
	})
}


// FuzzBinaryObjectNodeEmptyRangeSharedCycleComposition varies legal empty
// ranges while two independent roots traverse the same cyclic object subgraph.
func FuzzBinaryObjectNodeEmptyRangeSharedCycleComposition(f *testing.F) {
	for _, seed := range [][]byte{
		{0, 0, 0},
		{1, 2, 17},
		{2, 5, 255},
		{3, 6, 71},
		{4, 3, 128},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 3 {
			input = input[:3]
		}
		var selectors [3]byte
		copy(selectors[:], input)
		emptyOffset := int(selectors[0]) % 7
		scalarValue := int64(selectors[1])*256 + int64(selectors[2])
		start := lexer.Position{
			Offset: int(selectors[1]) + 1700,
			Line:   int(selectors[2]) + 1,
			Column: int(selectors[0]) + 1,
		}
		end := lexer.Position{Offset: start.Offset + 24, Line: start.Line, Column: start.Column + 24}
		seq := &lexer.BinaryObjectSequence{
			Objects: []lexer.BinaryObject{
				{Type: 9, Length: 0, Value: lexer.BinaryArrayReference{Offset: emptyOffset, Length: 0}},
				{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 2, Length: 2}},
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}},
				{Type: 1, Value: scalarValue},
				{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 2, Length: 2}},
				{Type: 1, Value: scalarValue + 1},
			},
		}
		path := map[int]bool{77: true, 88: false}
		assertPath := func(label string) {
			t.Helper()
			if len(path) != 2 || !path[77] || path[88] {
				t.Fatalf("%s path = %#v, want preserved caller marks {77:true, 88:false}", label, path)
			}
		}
		empty, err := binaryObjectNode(seq, 0, path, 1, start, end, 8)
		if err != nil {
			t.Fatalf("empty root at offset %d: %v", emptyOffset, err)
		}
		if empty.Kind != ArrayNode || len(empty.Children) != 0 ||
			empty.Token.Value != (lexer.BinaryArrayReference{Offset: emptyOffset, Length: 0}) {
			t.Fatalf("empty root = %#v, want empty array at offset %d", empty, emptyOffset)
		}
		assertPath("after empty root")

		assertCycle := func(node Node, label string) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 2 {
				t.Fatalf("%s root = %#v, want shared cycle and scalar siblings", label, node)
			}
			cycle, sibling := node.Children[0], node.Children[1]
			if cycle.Kind != ArrayNode || len(cycle.Children) != 1 {
				t.Fatalf("%s cycle node = %#v, want one child", label, cycle)
			}
			inner := cycle.Children[0]
			if inner.Kind != ArrayNode || len(inner.Children) != 2 {
				t.Fatalf("%s inner cycle node = %#v, want cycle closure and scalar", label, inner)
			}
			closure, nestedScalar := inner.Children[0], inner.Children[1]
			if closure.Kind != ArrayNode || len(closure.Children) != 0 {
				t.Fatalf("%s cycle closure = %#v, want finite empty array", label, closure)
			}
			if nestedScalar.Kind != AtomNode || nestedScalar.Token.Kind != lexer.Integer ||
				nestedScalar.Token.Value != scalarValue {
				t.Fatalf("%s nested scalar = %#v, want %d", label, nestedScalar, scalarValue)
			}
			if sibling.Kind != AtomNode || sibling.Token.Kind != lexer.Integer ||
				sibling.Token.Value != scalarValue {
				t.Fatalf("%s adjacent scalar = %#v, want %d", label, sibling, scalarValue)
			}
		}
		first, err := binaryObjectNode(seq, 1, path, 1, start, end, 8)
		if err != nil {
			t.Fatalf("first shared-cycle root after empty range: %v", err)
		}
		assertCycle(first, "first shared-cycle root")
		assertPath("after first shared-cycle root")

		direct, err := binaryObjectNode(seq, 2, path, 1, start, end, 8)
		if err != nil {
			t.Fatalf("direct shared-cycle root: %v", err)
		}
		if direct.Kind != ArrayNode || len(direct.Children) != 1 {
			t.Fatalf("direct root = %#v, want one cycle child", direct)
		}
		directInner := direct.Children[0]
		if directInner.Kind != ArrayNode || len(directInner.Children) != 2 ||
			directInner.Children[0].Kind != ArrayNode || len(directInner.Children[0].Children) != 0 ||
			directInner.Children[1].Kind != AtomNode || directInner.Children[1].Token.Value != scalarValue {
			t.Fatalf("direct shared-cycle tree = %#v, want finite closure and scalar sibling", direct)
		}
		assertPath("after direct shared-cycle root")

		scalar, err := binaryObjectNode(seq, 5, path, 1, start, end, 8)
		if err != nil {
			t.Fatalf("independent scalar: %v", err)
		}
		if scalar.Kind != AtomNode || scalar.Token.Kind != lexer.Integer ||
			scalar.Token.Value != scalarValue+1 || scalar.Token.Start != start || scalar.Token.End != end {
			t.Fatalf("independent scalar = %#v, want integer %d", scalar, scalarValue+1)
		}
		assertPath("after independent scalar")
	})
}


// FuzzBinaryObjectNodeSharedEmptyChildWithCyclicSibling verifies that two
// roots can share an empty array child without contaminating a cyclic sibling.
func FuzzBinaryObjectNodeSharedEmptyChildWithCyclicSibling(f *testing.F) {
	for _, seed := range [][]byte{
		{0, 0, 0},
		{1, 1, 17},
		{2, 2, 255},
		{3, 5, 71},
		{4, 6, 128},
		{5, 3, 42},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 3 {
			input = input[:3]
		}
		var selectors [3]byte
		copy(selectors[:], input)
		emptyOffset := int(selectors[0]) % 7
		scalarValue := int64(selectors[1])*256 + int64(selectors[2])
		start := lexer.Position{
			Offset: int(selectors[1]) + 1800,
			Line:   int(selectors[2]) + 1,
			Column: int(selectors[0]) + 1,
		}
		end := lexer.Position{Offset: start.Offset + 26, Line: start.Line, Column: start.Column + 26}
		seq := &lexer.BinaryObjectSequence{
			Objects: []lexer.BinaryObject{
				{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 2, Length: 2}},
				{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 2, Length: 2}},
				{Type: 9, Length: 0, Value: lexer.BinaryArrayReference{Offset: emptyOffset, Length: 0}},
				{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 4, Length: 2}},
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 3, Length: 1}},
				{Type: 1, Value: scalarValue},
				{Type: 1, Value: scalarValue + 1},
			},
		}
		path := map[int]bool{77: true, 88: false}
		assertPath := func(label string) {
			t.Helper()
			if len(path) != 2 || !path[77] || path[88] {
				t.Fatalf("%s path = %#v, want caller marks {77:true, 88:false}", label, path)
			}
		}
		assertRoot := func(node Node, label string) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 2 {
				t.Fatalf("%s root = %#v, want empty and cyclic children", label, node)
			}
			empty, cycle := node.Children[0], node.Children[1]
			if empty.Kind != ArrayNode || len(empty.Children) != 0 ||
				empty.Token.Value != (lexer.BinaryArrayReference{Offset: emptyOffset, Length: 0}) {
				t.Fatalf("%s shared empty child = %#v, want zero-length reference at offset %d", label, empty, emptyOffset)
			}
			if cycle.Kind != ArrayNode || len(cycle.Children) != 2 {
				t.Fatalf("%s cyclic sibling = %#v, want cycle closure and scalar", label, cycle)
			}
			closure, nestedScalar := cycle.Children[0], cycle.Children[1]
			if closure.Kind != ArrayNode || len(closure.Children) != 0 {
				t.Fatalf("%s cycle closure = %#v, want finite empty array", label, closure)
			}
			if nestedScalar.Kind != AtomNode || nestedScalar.Token.Kind != lexer.Integer ||
				nestedScalar.Token.Value != scalarValue {
				t.Fatalf("%s nested scalar = %#v, want integer %d", label, nestedScalar, scalarValue)
			}
		}

		first, err := binaryObjectNode(seq, 0, path, 1, start, end, 8)
		if err != nil {
			t.Fatalf("first root: %v", err)
		}
		assertRoot(first, "first root")
		assertPath("after first root")

		second, err := binaryObjectNode(seq, 1, path, 1, start, end, 8)
		if err != nil {
			t.Fatalf("second root sharing empty and cyclic children: %v", err)
		}
		assertRoot(second, "second root")
		assertPath("after second root")

		scalar, err := binaryObjectNode(seq, 6, path, 1, start, end, 8)
		if err != nil {
			t.Fatalf("independent scalar: %v", err)
		}
		if scalar.Kind != AtomNode || scalar.Token.Kind != lexer.Integer ||
			scalar.Token.Value != scalarValue+1 || scalar.Token.Start != start || scalar.Token.End != end {
			t.Fatalf("independent scalar = %#v, want integer %d with supplied positions", scalar, scalarValue+1)
		}
		assertPath("after independent scalar")
	})
}


// FuzzBinaryObjectNodeMultipleSharedEmptyNodesNestedCycle exercises two
// shared empty arrays nested around a cycle and reached from independent roots.
func FuzzBinaryObjectNodeMultipleSharedEmptyNodesNestedCycle(f *testing.F) {
	for _, seed := range [][]byte{
		{0, 0, 0},
		{1, 2, 17},
		{2, 5, 255},
		{3, 7, 71},
		{4, 3, 128},
		{5, 6, 42},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 3 {
			input = input[:3]
		}
		var selectors [3]byte
		copy(selectors[:], input)
		emptyAOffset := int(selectors[0]) % 8
		emptyBOffset := int(selectors[1]) % 8
		scalarValue := int64(selectors[2])*257 + int64(selectors[0])
		start := lexer.Position{
			Offset: int(selectors[2]) + 1900,
			Line:   int(selectors[1]) + 1,
			Column: int(selectors[0]) + 1,
		}
		end := lexer.Position{Offset: start.Offset + 28, Line: start.Line, Column: start.Column + 28}
		seq := &lexer.BinaryObjectSequence{
			Objects: []lexer.BinaryObject{
				{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 2, Length: 2}},
				{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 2, Length: 2}},
				{Type: 9, Length: 0, Value: lexer.BinaryArrayReference{Offset: emptyAOffset, Length: 0}},
				{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 4, Length: 2}},
				{Type: 9, Length: 0, Value: lexer.BinaryArrayReference{Offset: emptyBOffset, Length: 0}},
				{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 3, Length: 2}},
				{Type: 1, Value: scalarValue},
			},
		}
		newPath := func() map[int]bool {
			return map[int]bool{77: true, 88: false}
		}
		assertPath := func(path map[int]bool, label string) {
			t.Helper()
			if len(path) != 2 || !path[77] || path[88] {
				t.Fatalf("%s path = %#v, want caller marks {77:true, 88:false}", label, path)
			}
		}
		assertTree := func(root Node, label string) {
			t.Helper()
			if root.Kind != ArrayNode || len(root.Children) != 2 {
				t.Fatalf("%s = %#v, want two children", label, root)
			}
			emptyA, cycle := root.Children[0], root.Children[1]
			if emptyA.Kind != ArrayNode || len(emptyA.Children) != 0 ||
				emptyA.Token.Value != (lexer.BinaryArrayReference{Offset: emptyAOffset, Length: 0}) {
				t.Fatalf("%s first empty node = %#v, want offset %d", label, emptyA, emptyAOffset)
			}
			if cycle.Kind != ArrayNode || len(cycle.Children) != 2 {
				t.Fatalf("%s cycle = %#v, want nested empty and back-edge", label, cycle)
			}
			emptyB, backEdge := cycle.Children[0], cycle.Children[1]
			if emptyB.Kind != ArrayNode || len(emptyB.Children) != 0 ||
				emptyB.Token.Value != (lexer.BinaryArrayReference{Offset: emptyBOffset, Length: 0}) {
				t.Fatalf("%s nested empty node = %#v, want offset %d", label, emptyB, emptyBOffset)
			}
			if backEdge.Kind != ArrayNode || len(backEdge.Children) != 2 {
				t.Fatalf("%s back-edge node = %#v, want closure and repeated empty", label, backEdge)
			}
			closure, repeatedEmpty := backEdge.Children[0], backEdge.Children[1]
			if closure.Kind != ArrayNode || len(closure.Children) != 0 {
				t.Fatalf("%s cycle closure = %#v, want finite empty array", label, closure)
			}
			if repeatedEmpty.Kind != ArrayNode || len(repeatedEmpty.Children) != 0 ||
				repeatedEmpty.Token.Value != (lexer.BinaryArrayReference{Offset: emptyBOffset, Length: 0}) {
				t.Fatalf("%s repeated empty node = %#v, want offset %d", label, repeatedEmpty, emptyBOffset)
			}
		}

		path := newPath()
		first, err := binaryObjectNode(seq, 0, path, 1, start, end, 9)
		if err != nil {
			t.Fatalf("first root: %v", err)
		}
		assertTree(first, "first root")
		assertPath(path, "after first root")

		second, err := binaryObjectNode(seq, 1, path, 1, start, end, 9)
		if err != nil {
			t.Fatalf("second root: %v", err)
		}
		assertTree(second, "second root")
		assertPath(path, "after second root")

		reversePath := newPath()
		secondFirst, err := binaryObjectNode(seq, 1, reversePath, 1, start, end, 9)
		if err != nil {
			t.Fatalf("second root in reverse traversal: %v", err)
		}
		assertTree(secondFirst, "second root first")
		assertPath(reversePath, "after reverse second root")
		firstSecond, err := binaryObjectNode(seq, 0, reversePath, 1, start, end, 9)
		if err != nil {
			t.Fatalf("first root after reverse traversal: %v", err)
		}
		assertTree(firstSecond, "first root second")
		assertPath(reversePath, "after reverse first root")

		scalar, err := binaryObjectNode(seq, 6, path, 1, start, end, 9)
		if err != nil {
			t.Fatalf("independent scalar: %v", err)
		}
		if scalar.Kind != AtomNode || scalar.Token.Kind != lexer.Integer ||
			scalar.Token.Value != scalarValue || scalar.Token.Start != start || scalar.Token.End != end {
			t.Fatalf("independent scalar = %#v, want integer %d with supplied positions", scalar, scalarValue)
		}
		assertPath(path, "after independent scalar")
	})
}


// FuzzBinaryObjectNodeSharedCycleDifferentEntryDepths verifies that separate
// roots can enter one cyclic subgraph at different recursion depths.
func FuzzBinaryObjectNodeSharedCycleDifferentEntryDepths(f *testing.F) {
	for _, seed := range [][]byte{
		{0, 0, 0},
		{1, 1, 17},
		{2, 2, 255},
		{3, 5, 71},
		{4, 6, 128},
		{5, 3, 42},
		{6, 4, 99},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 3 {
			input = input[:3]
		}
		var selectors [3]byte
		copy(selectors[:], input)
		emptyOffset := int(selectors[0]) % 8
		scalarValue := int64(selectors[1])*257 + int64(selectors[2])
		start := lexer.Position{
			Offset: int(selectors[2]) + 2000,
			Line:   int(selectors[1]) + 1,
			Column: int(selectors[0]) + 1,
		}
		end := lexer.Position{Offset: start.Offset + 30, Line: start.Line, Column: start.Column + 30}
		seq := &lexer.BinaryObjectSequence{
			Objects: []lexer.BinaryObject{
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}}, // shallow root -> A
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}}, // deep root -> bridge
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}}, // bridge -> A
				{Type: 1, Value: scalarValue + 1},
				{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 5, Length: 3}}, // A -> B, empty, scalar
				{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 4, Length: 2}}, // B -> A, B (both cycle closures)
				{Type: 9, Length: 0, Value: lexer.BinaryArrayReference{Offset: emptyOffset, Length: 0}},
				{Type: 1, Value: scalarValue},
			},
		}
		newPath := func() map[int]bool {
			return map[int]bool{77: true, 88: false}
		}
		assertPath := func(path map[int]bool, label string) {
			t.Helper()
			if len(path) != 2 || !path[77] || path[88] {
				t.Fatalf("%s path = %#v, want caller marks {77:true, 88:false}", label, path)
			}
		}
		assertCycle := func(a Node, label string) {
			t.Helper()
			if a.Kind != ArrayNode || len(a.Children) != 3 {
				t.Fatalf("%s cycle node A = %#v, want B, empty, and scalar children", label, a)
			}
			b, empty, scalar := a.Children[0], a.Children[1], a.Children[2]
			if b.Kind != ArrayNode || len(b.Children) != 2 {
				t.Fatalf("%s cycle node B = %#v, want two cycle-closing children", label, b)
			}
			for i, closure := range b.Children {
				if closure.Kind != ArrayNode || len(closure.Children) != 0 {
					t.Fatalf("%s cycle closure %d = %#v, want finite empty array", label, i, closure)
				}
			}
			if empty.Kind != ArrayNode || len(empty.Children) != 0 ||
				empty.Token.Value != (lexer.BinaryArrayReference{Offset: emptyOffset, Length: 0}) {
				t.Fatalf("%s empty sibling = %#v, want offset %d", label, empty, emptyOffset)
			}
			if scalar.Kind != AtomNode || scalar.Token.Kind != lexer.Integer || scalar.Token.Value != scalarValue {
				t.Fatalf("%s scalar sibling = %#v, want %d", label, scalar, scalarValue)
			}
		}
		assertShallow := func(root Node, label string) {
			t.Helper()
			if root.Kind != ArrayNode || len(root.Children) != 1 {
				t.Fatalf("%s = %#v, want one A child", label, root)
			}
			assertCycle(root.Children[0], label)
		}
		assertDeep := func(root Node, label string) {
			t.Helper()
			if root.Kind != ArrayNode || len(root.Children) != 1 {
				t.Fatalf("%s = %#v, want one bridge child", label, root)
			}
			bridge := root.Children[0]
			if bridge.Kind != ArrayNode || len(bridge.Children) != 1 {
				t.Fatalf("%s bridge = %#v, want one A child", label, bridge)
			}
			assertCycle(bridge.Children[0], label+" through bridge")
		}

		path := newPath()
		shallow, err := binaryObjectNode(seq, 0, path, 1, start, end, 10)
		if err != nil {
			t.Fatalf("shallow root: %v", err)
		}
		assertShallow(shallow, "shallow root")
		assertPath(path, "after shallow root")

		deep, err := binaryObjectNode(seq, 1, path, 1, start, end, 10)
		if err != nil {
			t.Fatalf("deep root: %v", err)
		}
		assertDeep(deep, "deep root")
		assertPath(path, "after deep root")

		reversePath := newPath()
		deepFirst, err := binaryObjectNode(seq, 1, reversePath, 1, start, end, 10)
		if err != nil {
			t.Fatalf("deep root in reverse order: %v", err)
		}
		assertDeep(deepFirst, "deep root first")
		assertPath(reversePath, "after deep root first")
		shallowSecond, err := binaryObjectNode(seq, 0, reversePath, 1, start, end, 10)
		if err != nil {
			t.Fatalf("shallow root after deep root: %v", err)
		}
		assertShallow(shallowSecond, "shallow root second")
		assertPath(reversePath, "after shallow root second")

		scalar, err := binaryObjectNode(seq, 7, path, 1, start, end, 10)
		if err != nil {
			t.Fatalf("independent scalar: %v", err)
		}
		if scalar.Kind != AtomNode || scalar.Token.Kind != lexer.Integer ||
			scalar.Token.Value != scalarValue || scalar.Token.Start != start || scalar.Token.End != end {
			t.Fatalf("independent scalar = %#v, want integer %d with supplied positions", scalar, scalarValue)
		}
		assertPath(path, "after independent scalar")
	})
}


// FuzzBinaryObjectNodeThreeDepthSharedCycleMaxDepthBoundary checks one shared
// cycle through three roots that enter it at different recursion depths.
func FuzzBinaryObjectNodeThreeDepthSharedCycleMaxDepthBoundary(f *testing.F) {
	for _, seed := range [][]byte{
		{0, 0, 0},
		{1, 1, 17},
		{2, 2, 255},
		{3, 3, 71},
		{4, 4, 128},
		{5, 5, 42},
		{6, 2, 99},
		{7, 4, 13},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 3 {
			input = input[:3]
		}
		var selectors [3]byte
		copy(selectors[:], input)
		emptyOffset := int(selectors[0]) % 11
		maxDepth := 2 + int(selectors[1])%5
		scalarValue := int64(selectors[2])*257 + int64(selectors[0])
		start := lexer.Position{
			Offset: int(selectors[2]) + 2100,
			Line:   int(selectors[1]) + 1,
			Column: int(selectors[0]) + 1,
		}
		end := lexer.Position{Offset: start.Offset + 32, Line: start.Line, Column: start.Column + 32}
		seq := &lexer.BinaryObjectSequence{
			Objects: []lexer.BinaryObject{
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 6, Length: 1}}, // root 0 -> A
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 5, Length: 1}}, // root 1 -> bridge 1
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}}, // root 2 -> bridge 2
				{Type: 9, Length: 0, Value: lexer.BinaryArrayReference{Offset: emptyOffset, Length: 0}},
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 5, Length: 1}}, // bridge 2 -> bridge 1
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 6, Length: 1}}, // bridge 1 -> A
				{Type: 9, Length: 3, Value: lexer.BinaryArrayReference{Offset: 7, Length: 3}}, // A -> B, empty, scalar
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 6, Length: 1}}, // B -> A
				{Type: 9, Length: 0, Value: lexer.BinaryArrayReference{Offset: emptyOffset, Length: 0}},
				{Type: 1, Value: scalarValue},
				{Type: 1, Value: scalarValue + 1},
			},
		}
		newPath := func() map[int]bool {
			return map[int]bool{77: true, 88: false}
		}
		assertPath := func(path map[int]bool, label string) {
			t.Helper()
			if len(path) != 2 || !path[77] || path[88] {
				t.Fatalf("%s path = %#v, want caller marks {77:true, 88:false}", label, path)
			}
		}
		assertCycle := func(a Node, label string) {
			t.Helper()
			if a.Kind != ArrayNode || len(a.Children) != 3 {
				t.Fatalf("%s A = %#v, want B, empty, scalar children", label, a)
			}
			b, empty, scalar := a.Children[0], a.Children[1], a.Children[2]
			if b.Kind != ArrayNode || len(b.Children) != 1 {
				t.Fatalf("%s B = %#v, want one cycle-closing child", label, b)
			}
			closure := b.Children[0]
			if closure.Kind != ArrayNode || len(closure.Children) != 0 {
				t.Fatalf("%s cycle closure = %#v, want finite empty array", label, closure)
			}
			if empty.Kind != ArrayNode || len(empty.Children) != 0 ||
				empty.Token.Value != (lexer.BinaryArrayReference{Offset: emptyOffset, Length: 0}) {
				t.Fatalf("%s empty sibling = %#v, want offset %d", label, empty, emptyOffset)
			}
			if scalar.Kind != AtomNode || scalar.Token.Kind != lexer.Integer || scalar.Token.Value != scalarValue {
				t.Fatalf("%s scalar sibling = %#v, want integer %d", label, scalar, scalarValue)
			}
		}
		entryDepth := map[int]int{0: 2, 1: 3, 2: 4}
		assertRoot := func(rootIndex int, root Node, label string) {
			t.Helper()
			if root.Kind != ArrayNode || len(root.Children) != 1 {
				t.Fatalf("%s root = %#v, want one child", label, root)
			}
			current := root.Children[0]
			if rootIndex == 1 {
				if current.Kind != ArrayNode || len(current.Children) != 1 {
					t.Fatalf("%s bridge 1 = %#v, want one A child", label, current)
				}
				current = current.Children[0]
			}
			if rootIndex == 2 {
				if current.Kind != ArrayNode || len(current.Children) != 1 {
					t.Fatalf("%s bridge 2 = %#v, want one bridge 1 child", label, current)
				}
				current = current.Children[0]
				if current.Kind != ArrayNode || len(current.Children) != 1 {
					t.Fatalf("%s bridge 1 = %#v, want one A child", label, current)
				}
				current = current.Children[0]
			}
			assertCycle(current, label)
		}
		assertOutcome := func(rootIndex int, path map[int]bool, label string) {
			t.Helper()
			root, err := binaryObjectNode(seq, rootIndex, path, 1, start, end, maxDepth)
			wantSuccess := maxDepth >= entryDepth[rootIndex]+2
			if wantSuccess {
				if err != nil {
					t.Fatalf("%s at maxDepth %d: unexpected error: %v", label, maxDepth, err)
				}
				assertRoot(rootIndex, root, label)
			} else {
				if err == nil {
					t.Fatalf("%s at maxDepth %d: expected nesting-depth error", label, maxDepth)
				}
				if !strings.Contains(err.Error(), "binary object nesting depth exceeded") {
					t.Fatalf("%s at maxDepth %d: error = %v, want nesting-depth error", label, maxDepth, err)
				}
			}
			assertPath(path, label+" path restoration")
		}

		path := newPath()
		for _, rootIndex := range []int{0, 1, 2} {
			assertOutcome(rootIndex, path, fmt.Sprintf("root %d forward", rootIndex))
		}
		reversePath := newPath()
		for _, rootIndex := range []int{2, 1, 0} {
			assertOutcome(rootIndex, reversePath, fmt.Sprintf("root %d reverse", rootIndex))
		}

		scalar, err := binaryObjectNode(seq, 10, path, 1, start, end, maxDepth)
		if err != nil {
			t.Fatalf("independent scalar: %v", err)
		}
		if scalar.Kind != AtomNode || scalar.Token.Kind != lexer.Integer ||
			scalar.Token.Value != scalarValue+1 || scalar.Token.Start != start || scalar.Token.End != end {
			t.Fatalf("independent scalar = %#v, want integer %d with supplied positions", scalar, scalarValue+1)
		}
		assertPath(path, "after independent scalar")
	})
}


// FuzzBinaryObjectNodeSharedCycleBranchFailureSiblingIsolation ensures a
// depth failure in one branch cannot contaminate a later sibling traversal.
func FuzzBinaryObjectNodeSharedCycleBranchFailureSiblingIsolation(f *testing.F) {
	for _, seed := range [][]byte{{0, 0}, {1, 1}, {2, 2}, {3, 3}, {4, 4}, {5, 5}, {6, 6}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 2 {
			input = input[:2]
		}
		var data [2]byte
		copy(data[:], input)
		maxDepth := 3 + int(data[0])%3 // 3..5
		value := int64(data[1])*1009 + int64(data[0])
		start := lexer.Position{Offset: 3200 + int(data[1]), Line: 2 + int(data[0]), Column: 3 + int(data[1])}
		end := lexer.Position{Offset: start.Offset + 19, Line: start.Line, Column: start.Column + 19}
		seq := &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}}, // deep root -> bridge
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}}, // shallow root -> A
			{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 5, Length: 2}}, // A -> cycle branch, sibling
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}}, // bridge -> A
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}}, // A (index 4) -> A? placeholder
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}}, // cycle branch -> A
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 7, Length: 1}}, // sibling -> scalar
			{Type: 1, Value: value},
			{Type: 1, Value: value + 1},
		}}
		// Root 0 reaches A through object 3. Root 1 reaches A directly.
		// A's children are objects 5 and 6: a cycle-closing branch and a
		// separate nested sibling array. The unused object 4 is a valid
		// self-reference fixture retained to exercise index isolation.
		path := map[int]bool{71: true, 72: false}
		assertPath := func(label string) {
			t.Helper()
			if len(path) != 2 || !path[71] || path[72] {
				t.Fatalf("%s path = %#v, want caller marks preserved", label, path)
			}
		}
		deep, deepErr := binaryObjectNode(seq, 0, path, 1, start, end, maxDepth)
		deepShouldSucceed := maxDepth >= 5
		if deepShouldSucceed {
			if deepErr != nil {
				t.Fatalf("deep traversal at maxDepth %d: %v", maxDepth, deepErr)
			}
			if deep.Kind != ArrayNode || len(deep.Children) != 1 {
				t.Fatalf("deep root = %#v, want bridge", deep)
			}
		} else {
			if deepErr == nil || !strings.Contains(deepErr.Error(), "binary object nesting depth exceeded") {
				t.Fatalf("deep traversal at maxDepth %d error = %v, want nesting-depth error", maxDepth, deepErr)
			}
		}
		assertPath("after deep traversal")

		shallow, shallowErr := binaryObjectNode(seq, 1, path, 1, start, end, maxDepth)
		shallowShouldSucceed := maxDepth >= 4
		if shallowShouldSucceed {
			if shallowErr != nil {
				t.Fatalf("shallow traversal at maxDepth %d after deep attempt: %v", maxDepth, shallowErr)
			}
			if shallow.Kind != ArrayNode || len(shallow.Children) != 2 {
				t.Fatalf("shallow A = %#v, want cycle and sibling branches", shallow)
			}
			cycleBranch, sibling := shallow.Children[0], shallow.Children[1]
			if cycleBranch.Kind != ArrayNode || len(cycleBranch.Children) != 1 ||
				cycleBranch.Children[0].Kind != ArrayNode || len(cycleBranch.Children[0].Children) != 0 {
				t.Fatalf("cycle branch = %#v, want finite cycle closure", cycleBranch)
			}
			if sibling.Kind != ArrayNode || len(sibling.Children) != 1 ||
				sibling.Children[0].Kind != AtomNode || sibling.Children[0].Token.Value != value {
				t.Fatalf("sibling branch = %#v, want nested integer %d", sibling, value)
			}
			if sibling.Token.Start != start || sibling.Token.End != end {
				t.Fatalf("sibling positions = (%v,%v), want (%v,%v)", sibling.Token.Start, sibling.Token.End, start, end)
			}
		} else if shallowErr == nil || !strings.Contains(shallowErr.Error(), "binary object nesting depth exceeded") {
			t.Fatalf("shallow traversal at maxDepth %d error = %v, want nesting-depth error", maxDepth, shallowErr)
		}
		assertPath("after shallow traversal")

		// The sibling is a separate root in the sequence. It must remain
		// independently parseable even if the enclosing branch failed.
		siblingRoot, siblingErr := binaryObjectNode(seq, 6, path, 1, start, end, maxDepth)
		if siblingErr != nil {
			t.Fatalf("independent sibling parse after branch traversal: %v", siblingErr)
		}
		if siblingRoot.Kind != ArrayNode || len(siblingRoot.Children) != 1 ||
			siblingRoot.Children[0].Kind != AtomNode || siblingRoot.Children[0].Token.Value != value {
			t.Fatalf("independent sibling = %#v, want integer %d", siblingRoot, value)
		}
		assertPath("after independent sibling")

		scalar, scalarErr := binaryObjectNode(seq, 8, path, 1, start, end, maxDepth)
		if scalarErr != nil || scalar.Kind != AtomNode || scalar.Token.Value != value+1 ||
			scalar.Token.Start != start || scalar.Token.End != end {
			t.Fatalf("independent scalar = %#v, error %v; want %d with source positions", scalar, scalarErr, value+1)
		}
		assertPath("after independent scalar")

		// Reverse the order to prove a successful shallow parse also leaves
		// the path reusable for the deeper failing traversal.
		reversePath := map[int]bool{71: true, 72: false}
		_, reverseShallowErr := binaryObjectNode(seq, 1, reversePath, 1, start, end, maxDepth)
		if shallowShouldSucceed != (reverseShallowErr == nil) {
			t.Fatalf("reverse shallow error = %v, success expected %v", reverseShallowErr, shallowShouldSucceed)
		}
		_, reverseDeepErr := binaryObjectNode(seq, 0, reversePath, 1, start, end, maxDepth)
		if deepShouldSucceed != (reverseDeepErr == nil) {
			t.Fatalf("reverse deep error = %v, success expected %v", reverseDeepErr, deepShouldSucceed)
		}
		if len(reversePath) != 2 || !reversePath[71] || reversePath[72] {
			t.Fatalf("reverse traversal path = %#v, want caller marks preserved", reversePath)
		}
	})
}


// FuzzBinaryObjectNodeCallerPathMarkRestoration verifies that traversals restore
// caller-owned path entries even when those entries overlap actual object indexes.
func FuzzBinaryObjectNodeCallerPathMarkRestoration(f *testing.F) {
	for _, seed := range [][]byte{{0, 0}, {1, 1}, {2, 2}, {127, 255}, {255, 127}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 2 {
			input = input[:2]
		}
		var data [2]byte
		copy(data[:], input)
		value := int64(data[0])*257 + int64(data[1])
		start := lexer.Position{Offset: 4100 + int(data[0]), Line: 1 + int(data[1]), Column: 2 + int(data[0])}
		end := lexer.Position{Offset: start.Offset + 23, Line: start.Line, Column: start.Column + 23}
		seq := &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{
			{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 1, Length: 2}}, // root -> child, scalar
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 3, Length: 1}}, // child -> scalar
			{Type: 1, Value: value},
			{Type: 1, Value: value + 1},
		}}
		path := map[int]bool{0: false, 1: false, 77: true, 78: false}
		assertPath := func(label string) {
			t.Helper()
			if len(path) != 4 || path[0] || path[1] || !path[77] || path[78] {
				t.Fatalf("%s path = %#v, want caller marks {0:false, 1:false, 77:true, 78:false}", label, path)
			}
		}

		// The first traversal fails after entering the root because its child
		// array would exceed the depth limit. Both overlapping false marks must
		// be restored before the same map is reused.
		if _, err := binaryObjectNode(seq, 0, path, 1, start, end, 1); err == nil ||
			!strings.Contains(err.Error(), "binary object nesting depth exceeded") {
			t.Fatalf("limited traversal error = %v, want nesting-depth error", err)
		}
		assertPath("after depth failure")

		root, err := binaryObjectNode(seq, 0, path, 1, start, end, 2)
		if err != nil {
			t.Fatalf("retry after depth failure: %v", err)
		}
		if root.Kind != ArrayNode || len(root.Children) != 2 {
			t.Fatalf("root = %#v, want child array and scalar", root)
		}
		child, sibling := root.Children[0], root.Children[1]
		if child.Kind != ArrayNode || len(child.Children) != 1 ||
			child.Children[0].Kind != AtomNode || child.Children[0].Token.Value != value+1 {
			t.Fatalf("nested child = %#v, want integer %d", child, value+1)
		}
		if sibling.Kind != AtomNode || sibling.Token.Kind != lexer.Integer ||
			sibling.Token.Value != value || sibling.Token.Start != start || sibling.Token.End != end {
			t.Fatalf("sibling = %#v, want integer %d with supplied positions", sibling, value)
		}
		assertPath("after successful retry")

		// Re-enter the nested object directly: its pre-existing false mark
		// must still permit traversal and remain false afterward.
		direct, err := binaryObjectNode(seq, 1, path, 1, start, end, 1)
		if err != nil || direct.Kind != ArrayNode || len(direct.Children) != 1 ||
			direct.Children[0].Kind != AtomNode || direct.Children[0].Token.Value != value+1 {
			t.Fatalf("direct nested traversal = %#v, error %v", direct, err)
		}
		assertPath("after direct nested traversal")
	})
}


// FuzzBinaryObjectNodeMixedSharedDAGCycleParity checks that shared descendants
// and cycle-closing edges are materialized independently for each sibling path.
func FuzzBinaryObjectNodeMixedSharedDAGCycleParity(f *testing.F) {
	for _, seed := range [][]byte{{0, 0, 0}, {1, 2, 3}, {17, 91, 203}, {255, 127, 64}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 3 {
			input = input[:3]
		}
		var data [3]byte
		copy(data[:], input)
		values := [3]int64{
			int64(data[0])*257 + int64(data[1]),
			int64(data[1])*263 + int64(data[2]),
			int64(data[2])*269 + int64(data[0]),
		}
		start := lexer.Position{Offset: 5200 + int(data[0]), Line: 1 + int(data[1]), Column: 1 + int(data[2])}
		end := lexer.Position{Offset: start.Offset + 31, Line: start.Line, Column: start.Column + 31}
		seq := &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{
			{Type: 9, Length: 3, Value: lexer.BinaryArrayReference{Offset: 1, Length: 3}}, // root -> left, right, scalar
			{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 4, Length: 2}}, // left -> shared, left scalar
			{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 4, Length: 2}}, // right -> shared, right scalar
			{Type: 1, Value: values[2]},                                                   // root sibling scalar
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}}, // shared -> left (cycle)
			{Type: 1, Value: values[0]},
			{Type: 1, Value: values[1]},
		}}
		newPath := func() map[int]bool {
			return map[int]bool{0: false, 1: false, 2: false, 4: false, 71: true, 72: false}
		}
		assertPath := func(t *testing.T, path map[int]bool, label string) {
			t.Helper()
			if len(path) != 6 || path[0] || path[1] || path[2] || path[4] || !path[71] || path[72] {
				t.Fatalf("%s path = %#v, want caller-owned marks unchanged", label, path)
			}
		}
		assertBranch := func(t *testing.T, node Node, scalar int64, label string) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 2 {
				t.Fatalf("%s = %#v, want shared node and scalar sibling", label, node)
			}
			shared := node.Children[0]
			if shared.Kind != ArrayNode || len(shared.Children) != 1 ||
				shared.Children[0].Kind != ArrayNode || len(shared.Children[0].Children) != 1 ||
				shared.Children[0].Children[0].Kind != ArrayNode ||
				len(shared.Children[0].Children[0].Children) != 0 {
				t.Fatalf("%s shared descendant = %#v, want finite shared -> back-edge -> cycle-closure chain", label, shared)
			}
			leaf := node.Children[1]
			if leaf.Kind != AtomNode || leaf.Token.Kind != lexer.Integer || leaf.Token.Value != scalar ||
				leaf.Token.Start != start || leaf.Token.End != end {
				t.Fatalf("%s scalar = %#v, want %d with source positions", label, leaf, scalar)
			}
		}

		path := newPath()
		root, err := binaryObjectNode(seq, 0, path, 1, start, end, 8)
		if err != nil {
			t.Fatalf("root traversal: %v", err)
		}
		if root.Kind != ArrayNode || len(root.Children) != 3 {
			t.Fatalf("root = %#v, want two branches and scalar sibling", root)
		}
		assertBranch(t, root.Children[0], values[0], "left branch")
		assertBranch(t, root.Children[1], values[1], "right branch")
		sibling := root.Children[2]
		if sibling.Kind != AtomNode || sibling.Token.Value != values[2] ||
			sibling.Token.Start != start || sibling.Token.End != end {
			t.Fatalf("root sibling = %#v, want %d with source positions", sibling, values[2])
		}
		assertPath(t, path, "after root")

		// Parse each converging branch as an independent root in reverse order.
		// The second traversal must not inherit cycle marks from the first.
		for _, index := range []int{2, 1} {
			directPath := newPath()
			direct, directErr := binaryObjectNode(seq, index, directPath, 1, start, end, 8)
			if directErr != nil {
				t.Fatalf("direct root %d: %v", index, directErr)
			}
			scalar := values[0]
			if index == 2 {
				scalar = values[1]
			}
			assertBranch(t, direct, scalar, "direct branch")
			assertPath(t, directPath, "after direct branch")
		}
	})
}


// FuzzBinaryObjectNodeMultiNodeCycleEntryParity checks cycle closure from
// different entry points into a shared, mutually recursive BOS subgraph.
func FuzzBinaryObjectNodeMultiNodeCycleEntryParity(f *testing.F) {
	for _, seed := range [][]byte{{0, 0, 0, 0}, {1, 2, 3, 4}, {17, 91, 203, 255}, {255, 127, 64, 32}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 4 {
			input = input[:4]
		}
		var data [4]byte
		copy(data[:], input)
		values := [4]int64{
			int64(data[0])*257 + int64(data[1]),
			int64(data[1])*263 + int64(data[2]),
			int64(data[2])*269 + int64(data[3]),
			int64(data[3])*271 + int64(data[0]),
		}
		start := lexer.Position{Offset: 6300 + int(data[0]), Line: 1 + int(data[1]), Column: 1 + int(data[2])}
		end := lexer.Position{Offset: start.Offset + 37, Line: start.Line, Column: start.Column + 37}
		seq := &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{
			{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 1, Length: 2}}, // root -> A, B
			{Type: 9, Length: 3, Value: lexer.BinaryArrayReference{Offset: 3, Length: 3}}, // A -> X, Y, scalar A
			{Type: 9, Length: 3, Value: lexer.BinaryArrayReference{Offset: 4, Length: 3}}, // B -> Y, X, scalar B
			{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 4, Length: 2}}, // X -> Y, scalar X
			{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 3, Length: 2}}, // Y -> X, scalar Y
			{Type: 1, Value: values[0]},
			{Type: 1, Value: values[1]},
			{Type: 1, Value: values[2]},
			{Type: 1, Value: values[3]},
		}}
		newPath := func() map[int]bool {
			return map[int]bool{0: false, 1: false, 2: false, 3: false, 4: false, 91: true, 92: false}
		}
		assertPath := func(t *testing.T, path map[int]bool, label string) {
			t.Helper()
			if len(path) != 7 || path[0] || path[1] || path[2] || path[3] || path[4] || !path[91] || path[92] {
				t.Fatalf("%s path = %#v, want caller marks unchanged", label, path)
			}
		}
		assertLeaf := func(t *testing.T, node Node, value int64, label string) {
			t.Helper()
			if node.Kind != AtomNode || node.Token.Kind != lexer.Integer || node.Token.Value != value ||
				node.Token.Start != start || node.Token.End != end {
				t.Fatalf("%s = %#v, want integer %d with source positions", label, node, value)
			}
		}
		assertXEntry := func(t *testing.T, node Node, label string) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 2 {
				t.Fatalf("%s = %#v, want X with Y and scalar children", label, node)
			}
			y := node.Children[0]
			if y.Kind != ArrayNode || len(y.Children) != 2 ||
				y.Children[0].Kind != ArrayNode || len(y.Children[0].Children) != 0 {
				t.Fatalf("%s Y branch = %#v, want Y -> empty X cycle closure", label, y)
			}
			assertLeaf(t, y.Children[1], values[3], label+" Y leaf")
			assertLeaf(t, node.Children[1], values[2], label+" X leaf")
		}
		assertYEntry := func(t *testing.T, node Node, label string) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 2 {
				t.Fatalf("%s = %#v, want Y with X and scalar children", label, node)
			}
			x := node.Children[0]
			if x.Kind != ArrayNode || len(x.Children) != 2 ||
				x.Children[0].Kind != ArrayNode || len(x.Children[0].Children) != 0 {
				t.Fatalf("%s X branch = %#v, want X -> empty Y cycle closure", label, x)
			}
			assertLeaf(t, x.Children[1], values[2], label+" X leaf")
			assertLeaf(t, node.Children[1], values[3], label+" Y leaf")
		}
		assertParent := func(t *testing.T, node Node, first, second int64, label string) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 2 {
				t.Fatalf("%s = %#v, want two sibling branches", label, node)
			}
			for i, child := range node.Children {
				if child.Kind != ArrayNode || len(child.Children) != 3 {
					t.Fatalf("%s child %d = %#v, want two shared nodes and scalar", label, i, child)
				}
				if i == 0 {
					assertXEntry(t, child.Children[0], label+" first X entry")
					assertYEntry(t, child.Children[1], label+" first Y entry")
					assertLeaf(t, child.Children[2], first, label+" first scalar")
				} else {
					assertYEntry(t, child.Children[0], label+" second Y entry")
					assertXEntry(t, child.Children[1], label+" second X entry")
					assertLeaf(t, child.Children[2], second, label+" second scalar")
				}
			}
		}

		path := newPath()
		root, err := binaryObjectNode(seq, 0, path, 1, start, end, 12)
		if err != nil {
			t.Fatalf("root traversal: %v", err)
		}
		assertParent(t, root, values[0], values[1], "root")
		assertPath(t, path, "after root")

		// Re-enter the two parent branches in reverse order, then enter X/Y
		// directly in both orders to detect leaked recursion-path state.
		for _, index := range []int{2, 1} {
			directPath := newPath()
			direct, directErr := binaryObjectNode(seq, index, directPath, 1, start, end, 12)
			if directErr != nil {
				t.Fatalf("direct parent %d: %v", index, directErr)
			}
			if direct.Kind != ArrayNode || len(direct.Children) != 3 {
				t.Fatalf("direct parent %d = %#v, want three children", index, direct)
			}
			if index == 1 {
				assertXEntry(t, direct.Children[0], "direct A X")
				assertYEntry(t, direct.Children[1], "direct A Y")
				assertLeaf(t, direct.Children[2], values[0], "direct A scalar")
			} else {
				assertYEntry(t, direct.Children[0], "direct B Y")
				assertXEntry(t, direct.Children[1], "direct B X")
				assertLeaf(t, direct.Children[2], values[1], "direct B scalar")
			}
			assertPath(t, directPath, "after direct parent")
		}
		for _, index := range []int{4, 3} {
			directPath := newPath()
			direct, directErr := binaryObjectNode(seq, index, directPath, 1, start, end, 12)
			if directErr != nil {
				t.Fatalf("direct shared node %d: %v", index, directErr)
			}
			if index == 3 {
				assertXEntry(t, direct, "direct X")
			} else {
				assertYEntry(t, direct, "direct Y")
			}
			assertPath(t, directPath, "after direct shared node")
		}
	})
}


// FuzzBinaryObjectNodeCycleDepthBoundaryRetryParity verifies that a cycle-closing
// array still consumes maxDepth and that a failed traversal can be retried.
func FuzzBinaryObjectNodeCycleDepthBoundaryRetryParity(f *testing.F) {
	for _, seed := range [][]byte{{0, 0, 0}, {1, 2, 3}, {17, 91, 203}, {255, 127, 64}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 3 {
			input = input[:3]
		}
		var data [3]byte
		copy(data[:], input)
		value := int64(data[0])*257 + int64(data[1])*263 + int64(data[2])
		start := lexer.Position{Offset: 7400 + int(data[0]), Line: 1 + int(data[1]), Column: 1 + int(data[2])}
		end := lexer.Position{Offset: start.Offset + 41, Line: start.Line, Column: start.Column + 41}
		seq := &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}}, // root -> A
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 3, Length: 1}}, // A -> B
			{Type: 1, Value: value}, // scalar adjacent to A for B's contiguous span
			{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 1, Length: 2}}, // B -> A, scalar
		}}
		newPath := func() map[int]bool {
			return map[int]bool{0: false, 1: false, 3: false, 101: true, 102: false}
		}
		assertPath := func(t *testing.T, path map[int]bool, label string) {
			t.Helper()
			if len(path) != 5 || path[0] || path[1] || path[3] || !path[101] || path[102] {
				t.Fatalf("%s path = %#v, want caller marks unchanged", label, path)
			}
		}
		assertLeaf := func(t *testing.T, node Node, label string) {
			t.Helper()
			if node.Kind != AtomNode || node.Token.Kind != lexer.Integer || node.Token.Value != value ||
				node.Token.Start != start || node.Token.End != end {
				t.Fatalf("%s = %#v, want integer %d with source positions", label, node, value)
			}
		}
		assertRootEntry := func(t *testing.T, node Node) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 1 {
				t.Fatalf("root = %#v, want one A child", node)
			}
			a := node.Children[0]
			if a.Kind != ArrayNode || len(a.Children) != 1 {
				t.Fatalf("root A = %#v, want one B child", a)
			}
			b := a.Children[0]
			if b.Kind != ArrayNode || len(b.Children) != 2 ||
				b.Children[0].Kind != ArrayNode || len(b.Children[0].Children) != 0 {
				t.Fatalf("root B = %#v, want B -> empty A cycle closure and scalar", b)
			}
			assertLeaf(t, b.Children[1], "root scalar")
		}
		assertAEntry := func(t *testing.T, node Node) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 1 {
				t.Fatalf("A = %#v, want one B child", node)
			}
			b := node.Children[0]
			if b.Kind != ArrayNode || len(b.Children) != 2 ||
				b.Children[0].Kind != ArrayNode || len(b.Children[0].Children) != 0 {
				t.Fatalf("A B = %#v, want B -> empty A cycle closure and scalar", b)
			}
			assertLeaf(t, b.Children[1], "A scalar")
		}
		assertBEntry := func(t *testing.T, node Node) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 2 ||
				node.Children[0].Kind != ArrayNode || len(node.Children[0].Children) != 1 ||
				node.Children[0].Children[0].Kind != ArrayNode ||
				len(node.Children[0].Children[0].Children) != 0 {
				t.Fatalf("B = %#v, want B -> A -> empty B cycle closure and scalar", node)
			}
			assertLeaf(t, node.Children[1], "B scalar")
		}

		type entryCase struct {
			index       int
			failDepth   int
			successDepth int
			assert      func(*testing.T, Node)
			label       string
		}
		entries := []entryCase{
			{index: 0, failDepth: 3, successDepth: 4, assert: assertRootEntry, label: "root"},
			{index: 1, failDepth: 2, successDepth: 3, assert: assertAEntry, label: "A"},
			{index: 3, failDepth: 2, successDepth: 3, assert: assertBEntry, label: "B"},
		}
		if data[0]&1 != 0 {
			entries[0], entries[2] = entries[2], entries[0]
		}
		for _, entry := range entries {
			path := newPath()
			_, limitedErr := binaryObjectNode(seq, entry.index, path, 1, start, end, entry.failDepth)
			if limitedErr == nil || !strings.Contains(limitedErr.Error(), "binary object nesting depth exceeded") ||
				!strings.Contains(limitedErr.Error(), fmt.Sprintf("at %d:%d", start.Line, start.Column)) {
				t.Fatalf("%s limited error = %v, want nesting-depth error at %v", entry.label, limitedErr, start)
			}
			assertPath(t, path, entry.label+" after depth failure")

			node, retryErr := binaryObjectNode(seq, entry.index, path, 1, start, end, entry.successDepth)
			if retryErr != nil {
				t.Fatalf("%s retry at depth %d: %v", entry.label, entry.successDepth, retryErr)
			}
			entry.assert(t, node)
			assertPath(t, path, entry.label+" after successful retry")
		}
	})
}


// FuzzBinaryObjectNodeSharedDeepBranchFailureIsolation verifies that a deep
// branch failure does not leak recursion-path state into a shallow sibling
// that converges on the same shared BOS node.
func FuzzBinaryObjectNodeSharedDeepBranchFailureIsolation(f *testing.F) {
	for _, seed := range [][]byte{{0, 0, 0, 0}, {1, 2, 3, 4}, {17, 91, 203, 255}, {255, 127, 64, 32}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 4 {
			input = input[:4]
		}
		var data [4]byte
		copy(data[:], input)
		deepValue := int64(data[0])*257 + int64(data[1])
		start := lexer.Position{Offset: 8500 + int(data[0]), Line: 1 + int(data[1]), Column: 1 + int(data[2])}
		end := lexer.Position{Offset: start.Offset + 43, Line: start.Line, Column: start.Column + 43}
		seq := &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{
			{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 1, Length: 2}}, // root -> A, B
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 3, Length: 1}}, // A -> P
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}}, // B -> X
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}}, // P -> X
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 5, Length: 1}}, // X -> deep scalar
			{Type: 1, Value: deepValue},
		}}
		newPath := func() map[int]bool {
			return map[int]bool{0: false, 1: false, 2: false, 3: false, 4: false, 101: true, 102: false}
		}
		assertPath := func(t *testing.T, path map[int]bool, label string) {
			t.Helper()
			if len(path) != 7 || path[0] || path[1] || path[2] || path[3] || path[4] || !path[101] || path[102] {
				t.Fatalf("%s path = %#v, want caller marks unchanged", label, path)
			}
		}
		assertScalar := func(t *testing.T, node Node, want int64, label string) {
			t.Helper()
			if node.Kind != AtomNode || node.Token.Kind != lexer.Integer || node.Token.Value != want ||
				node.Token.Start != start || node.Token.End != end {
				t.Fatalf("%s = %#v, want integer %d and source positions", label, node, want)
			}
		}
		assertX := func(t *testing.T, node Node, label string) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 1 {
				t.Fatalf("%s = %#v, want shared X with one scalar", label, node)
			}
			assertScalar(t, node.Children[0], deepValue, label+" leaf")
		}
		assertRoot := func(t *testing.T, node Node) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 2 ||
				node.Children[0].Kind != ArrayNode || len(node.Children[0].Children) != 1 ||
				node.Children[1].Kind != ArrayNode || len(node.Children[1].Children) != 1 {
				t.Fatalf("root = %#v, want A/P/X and B/X branches", node)
			}
			assertX(t, node.Children[0].Children[0].Children[0], "deep shared X")
			assertX(t, node.Children[1].Children[0], "shallow shared X")
		}

		// Root traversal reaches the deep A→P→X path first and fails at X.
		// Its path map must be restored so B can immediately traverse X.
		path := newPath()
		_, err := binaryObjectNode(seq, 0, path, 1, start, end, 3)
		if err == nil || !strings.Contains(err.Error(), "binary object nesting depth exceeded") {
			t.Fatalf("root limited traversal error = %v, want depth error", err)
		}
		assertPath(t, path, "after deep-branch failure")
		shallow, err := binaryObjectNode(seq, 2, path, 1, start, end, 2)
		if err != nil {
			t.Fatalf("shallow B traversal after failure: %v", err)
		}
		if shallow.Kind != ArrayNode || len(shallow.Children) != 1 {
			t.Fatalf("B = %#v, want one shared X child", shallow)
		}
		assertX(t, shallow.Children[0], "B shared X")
		assertPath(t, path, "after shallow sibling traversal")

		// Retry the complete root at sufficient depth with the same map.
		root, err := binaryObjectNode(seq, 0, path, 1, start, end, 4)
		if err != nil {
			t.Fatalf("root retry at sufficient depth: %v", err)
		}
		assertRoot(t, root)
		assertPath(t, path, "after successful root retry")

		// Direct A and P roots exercise the deep route independently; direct X
		// verifies the shared subgraph is stable regardless of entry order.
		for _, index := range []int{1, 3, 4} {
			direct, directErr := binaryObjectNode(seq, index, path, 1, start, end, 3)
			if directErr != nil {
				t.Fatalf("direct root %d: %v", index, directErr)
			}
			switch index {
			case 1:
				if len(direct.Children) != 1 || len(direct.Children[0].Children) != 1 {
					t.Fatalf("direct A = %#v, want P -> X", direct)
				}
				assertX(t, direct.Children[0].Children[0], "direct A X")
			case 3:
				if len(direct.Children) != 1 {
					t.Fatalf("direct P = %#v, want X", direct)
				}
				assertX(t, direct.Children[0], "direct P X")
			case 4:
				assertX(t, direct, "direct X")
			}
			assertPath(t, path, "after direct traversal")
		}
	})
}


// FuzzBinaryObjectNodeSharedSubtreeDepthOrderParity verifies that sibling
// traversal order does not alter a shared multi-level subtree, while each
// entry path still observes its own maxDepth boundary.
func FuzzBinaryObjectNodeSharedSubtreeDepthOrderParity(f *testing.F) {
	for _, seed := range [][]byte{{0, 0, 0}, {1, 2, 3}, {17, 91, 203}, {255, 127, 64}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 3 {
			input = input[:3]
		}
		var data [3]byte
		copy(data[:], input)
		value := int64(data[0])*257 + int64(data[1])*263 + int64(data[2])
		start := lexer.Position{Offset: 9300 + int(data[0]), Line: 1 + int(data[1]), Column: 1 + int(data[2])}
		end := lexer.Position{Offset: start.Offset + 47, Line: start.Line, Column: start.Column + 47}
		seq := &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{
			{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 1, Length: 2}}, // root -> shallow A, deep B
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 3, Length: 1}}, // A -> shared X
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}}, // B -> P
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 5, Length: 1}}, // X -> Y
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 5, Length: 1}}, // P -> X
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 6, Length: 1}}, // Y -> scalar
			{Type: 1, Value: value},
		}}
		path := map[int]bool{0: false, 1: false, 2: false, 3: false, 4: false, 5: false, 101: true, 102: false}
		assertPath := func(label string) {
			t.Helper()
			if len(path) != 8 || path[0] || path[1] || path[2] || path[3] || path[4] || path[5] || !path[101] || path[102] {
				t.Fatalf("%s path = %#v, want caller marks unchanged", label, path)
			}
		}
		assertScalar := func(node Node, label string) {
			t.Helper()
			if node.Kind != AtomNode || node.Token.Kind != lexer.Integer || node.Token.Value != value ||
				node.Token.Start != start || node.Token.End != end {
				t.Fatalf("%s = %#v, want integer %d with source positions", label, node, value)
			}
		}
		assertY := func(node Node, label string) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 1 {
				t.Fatalf("%s = %#v, want Y with one scalar child", label, node)
			}
			assertScalar(node.Children[0], label+" scalar")
		}
		assertX := func(node Node, label string) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 1 {
				t.Fatalf("%s = %#v, want X with one Y child", label, node)
			}
			assertY(node.Children[0], label+" Y")
		}

		// A is visited first and fits maxDepth=4. B then reaches the same
		// X→Y subtree one level deeper and must fail at Y.
		_, err := binaryObjectNode(seq, 0, path, 1, start, end, 4)
		if err == nil || !strings.Contains(err.Error(), "binary object nesting depth exceeded") ||
			!strings.Contains(err.Error(), fmt.Sprintf("at %d:%d", start.Line, start.Column)) {
			t.Fatalf("shallow-first root traversal error = %v, want depth error at %d:%d", err, start.Line, start.Column)
		}
		assertPath("after deep-second failure")

		// The failed root must not poison a direct traversal of its deep branch.
		deep, err := binaryObjectNode(seq, 2, path, 1, start, end, 4)
		if err != nil {
			t.Fatalf("deep branch retry from B: %v", err)
		}
		if deep.Kind != ArrayNode || len(deep.Children) != 1 {
			t.Fatalf("B = %#v, want P child", deep)
		}
		p := deep.Children[0]
		if p.Kind != ArrayNode || len(p.Children) != 1 {
			t.Fatalf("B.P = %#v, want X child", p)
		}
		assertX(p.Children[0], "B.P.X")
		assertPath("after deep branch retry")

		// A full traversal succeeds when the deeper route is given one more
		// level. Both independently expanded references must have X→Y shape.
		root, err := binaryObjectNode(seq, 0, path, 1, start, end, 5)
		if err != nil {
			t.Fatalf("root retry at maxDepth=5: %v", err)
		}
		if root.Kind != ArrayNode || len(root.Children) != 2 {
			t.Fatalf("root = %#v, want shallow and deep siblings", root)
		}
		a := root.Children[0]
		if a.Kind != ArrayNode || len(a.Children) != 1 {
			t.Fatalf("root.A = %#v, want X child", a)
		}
		assertX(a.Children[0], "root.A.X")
		b := root.Children[1]
		if b.Kind != ArrayNode || len(b.Children) != 1 || b.Children[0].Kind != ArrayNode ||
			len(b.Children[0].Children) != 1 {
			t.Fatalf("root.B = %#v, want P→X", b)
		}
		assertX(b.Children[0].Children[0], "root.B.P.X")
		assertPath("after root retry")

		// Enter shared X and Y directly after the parent traversals.
		x, err := binaryObjectNode(seq, 3, path, 1, start, end, 2)
		if err != nil {
			t.Fatalf("direct X: %v", err)
		}
		assertX(x, "direct X")
		y, err := binaryObjectNode(seq, 5, path, 1, start, end, 1)
		if err != nil {
			t.Fatalf("direct Y: %v", err)
		}
		assertY(y, "direct Y")
		assertPath("after direct shared subtree roots")
	})
}


// FuzzBinaryObjectNodeThreeWayCrossLinkedCycleRetryParity exercises three
// distinct roots that converge on mutually recursive X/Y arrays.
func FuzzBinaryObjectNodeThreeWayCrossLinkedCycleRetryParity(f *testing.F) {
	for _, seed := range [][]byte{{0, 0, 0}, {1, 2, 3}, {17, 91, 203}, {255, 127, 64}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 3 {
			input = input[:3]
		}
		var data [3]byte
		copy(data[:], input)
		value := int64(data[0])*257 + int64(data[1])*263 + int64(data[2])
		start := lexer.Position{Offset: 10100 + int(data[0]), Line: 1 + int(data[1]), Column: 1 + int(data[2])}
		end := lexer.Position{Offset: start.Offset + 53, Line: start.Line, Column: start.Column + 53}
		seq := &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{
			{Type: 9, Length: 3, Value: lexer.BinaryArrayReference{Offset: 1, Length: 3}}, // root -> A, B, C
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}}, // A -> X
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 5, Length: 1}}, // B -> P
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 6, Length: 1}}, // C -> Q
			{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 7, Length: 2}}, // X -> Y, scalar
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}}, // P -> X
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 7, Length: 1}}, // Q -> Y
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}}, // Y -> X
			{Type: 1, Value: value},
		}}
		path := map[int]bool{0: false, 1: false, 2: false, 3: false, 4: false, 5: false, 6: false, 7: false, 101: true, 102: false}
		assertPath := func(label string) {
			t.Helper()
			if len(path) != 10 || path[0] || path[1] || path[2] || path[3] || path[4] ||
				path[5] || path[6] || path[7] || !path[101] || path[102] {
				t.Fatalf("%s path = %#v, want caller marks unchanged", label, path)
			}
		}
		assertScalar := func(node Node, label string) {
			t.Helper()
			if node.Kind != AtomNode || node.Token.Kind != lexer.Integer || node.Token.Value != value ||
				node.Token.Start != start || node.Token.End != end {
				t.Fatalf("%s = %#v, want integer %d with source positions", label, node, value)
			}
		}
		assertX := func(node Node, label string) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 2 {
				t.Fatalf("%s = %#v, want X with Y and scalar children", label, node)
			}
			y := node.Children[0]
			if y.Kind != ArrayNode || len(y.Children) != 1 ||
				y.Children[0].Kind != ArrayNode || len(y.Children[0].Children) != 0 {
				t.Fatalf("%s Y = %#v, want Y→empty X cycle closure", label, y)
			}
			assertScalar(node.Children[1], label+" scalar")
		}
		assertY := func(node Node, label string) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 1 ||
				node.Children[0].Kind != ArrayNode || len(node.Children[0].Children) != 2 {
				t.Fatalf("%s = %#v, want Y→X→(Y, scalar)", label, node)
			}
			x := node.Children[0]
			if x.Children[0].Kind != ArrayNode || len(x.Children[0].Children) != 0 {
				t.Fatalf("%s X = %#v, want empty Y cycle closure", label, x)
			}
			assertScalar(x.Children[1], label+" X scalar")
		}

		type entryCase struct {
			index int
			limit int
			ok    int
			check func(Node, string)
			name  string
		}
		checkA := func(node Node, label string) {
			if node.Kind != ArrayNode || len(node.Children) != 1 { t.Fatalf("%s = %#v, want X", label, node) }
			assertX(node.Children[0], label+" X")
		}
		checkB := func(node Node, label string) {
			if node.Kind != ArrayNode || len(node.Children) != 1 || node.Children[0].Kind != ArrayNode || len(node.Children[0].Children) != 1 {
				t.Fatalf("%s = %#v, want P→X", label, node)
			}
			assertX(node.Children[0].Children[0], label+" P.X")
		}
		checkC := func(node Node, label string) {
			if node.Kind != ArrayNode || len(node.Children) != 1 { t.Fatalf("%s = %#v, want Q", label, node) }
			assertY(node.Children[0].Children[0], label+" Q.Y")
		}
		entries := []entryCase{
			{index: 0, limit: 5, ok: 6, check: func(n Node, label string) {
				if n.Kind != ArrayNode || len(n.Children) != 3 { t.Fatalf("%s = %#v, want A/B/C", label, n) }
				checkA(n.Children[0], label+" A")
				checkB(n.Children[1], label+" B")
				checkC(n.Children[2], label+" C")
			}, name: "root"},
			{index: 1, limit: 3, ok: 4, check: checkA, name: "A"},
			{index: 2, limit: 4, ok: 5, check: checkB, name: "B"},
			{index: 3, limit: 4, ok: 5, check: checkC, name: "C"},
			{index: 4, limit: 2, ok: 3, check: assertX, name: "X"},
			{index: 7, limit: 2, ok: 3, check: assertY, name: "Y"},
		}
		if data[0]&1 != 0 {
			entries[1], entries[3] = entries[3], entries[1]
		}
		for _, entry := range entries {
			_, err := binaryObjectNode(seq, entry.index, path, 1, start, end, entry.limit)
			if err == nil || !strings.Contains(err.Error(), "binary object nesting depth exceeded") ||
				!strings.Contains(err.Error(), fmt.Sprintf("at %d:%d", start.Line, start.Column)) {
				t.Fatalf("%s at maxDepth %d error = %v, want positioned depth error", entry.name, entry.limit, err)
			}
			assertPath(entry.name + " after limited traversal")
			node, err := binaryObjectNode(seq, entry.index, path, 1, start, end, entry.ok)
			if err != nil { t.Fatalf("%s retry at maxDepth %d: %v", entry.name, entry.ok, err) }
			entry.check(node, entry.name+" retry")
			assertPath(entry.name + " after successful retry")
		}

		// Re-enter all three branches and the shared cycle in a different
		// order, proving no completed or failed path is cached globally.
		for _, index := range []int{3, 1, 2, 7, 5, 4, 6} {
			depth := 5
			if index == 4 || index == 7 { depth = 3 }
			if index == 5 || index == 6 { depth = 4 }
			node, err := binaryObjectNode(seq, index, path, 1, start, end, depth)
			if err != nil { t.Fatalf("alternate entry %d: %v", index, err) }
			switch index {
			case 1: checkA(node, "alternate A")
			case 2: checkB(node, "alternate B")
			case 3: checkC(node, "alternate C")
			case 4: assertX(node, "alternate X")
			case 7: assertY(node, "alternate Y")
			case 5:
				if node.Kind != ArrayNode || len(node.Children) != 1 { t.Fatalf("alternate P = %#v", node) }
				assertX(node.Children[0], "alternate P.X")
			case 6:
				if node.Kind != ArrayNode || len(node.Children) != 1 { t.Fatalf("alternate Q = %#v", node) }
				assertY(node.Children[0], "alternate Q.Y")
			}
			assertPath("after alternate entry")
		}
	})
}


// FuzzBinaryObjectNodeThreeNodeCrossCycleRetryIsolation exercises a
// three-node X→Y→Z→X cycle through branches with different entry depths.
func FuzzBinaryObjectNodeThreeNodeCrossCycleRetryIsolation(f *testing.F) {
	for _, seed := range [][]byte{{0, 0, 0}, {1, 2, 3}, {17, 91, 203}, {255, 127, 64}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 3 {
			input = input[:3]
		}
		var data [3]byte
		copy(data[:], input)
		value := int64(data[0])*257 + int64(data[1])*263 + int64(data[2])
		start := lexer.Position{Offset: 11200 + int(data[0]), Line: 1 + int(data[1]), Column: 1 + int(data[2])}
		end := lexer.Position{Offset: start.Offset + 59, Line: start.Line, Column: start.Column + 59}
		seq := &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{
			{Type: 9, Length: 3, Value: lexer.BinaryArrayReference{Offset: 1, Length: 3}}, // root -> A, B, C
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}}, // A -> X
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 5, Length: 1}}, // B -> P
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 9, Length: 1}}, // C -> Q
			{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 6, Length: 2}}, // X -> Y, scalar
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 6, Length: 1}}, // P -> Y
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 8, Length: 1}}, // Y -> Z
			{Type: 1, Value: value},                                                        // scalar sibling of Y
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}}, // Z -> X
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 8, Length: 1}}, // Q -> Z
		}}
		path := map[int]bool{
			0: false, 1: false, 2: false, 3: false, 4: false,
			5: false, 6: false, 8: false, 9: false, 101: true, 102: false,
		}
		assertPath := func(label string) {
			t.Helper()
			if len(path) != 11 || path[0] || path[1] || path[2] || path[3] ||
				path[4] || path[5] || path[6] || path[8] || path[9] ||
				!path[101] || path[102] {
				t.Fatalf("%s path = %#v, want caller marks unchanged", label, path)
			}
		}
		assertScalar := func(node Node, label string) {
			t.Helper()
			if node.Kind != AtomNode || node.Token.Kind != lexer.Integer ||
				node.Token.Value != value || node.Token.Start != start || node.Token.End != end {
				t.Fatalf("%s = %#v, want integer %d with source positions", label, node, value)
			}
		}
		assertX := func(node Node, label string) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 2 {
				t.Fatalf("%s = %#v, want X with Y and scalar children", label, node)
			}
			y := node.Children[0]
			if y.Kind != ArrayNode || len(y.Children) != 1 {
				t.Fatalf("%s Y = %#v, want Z child", label, y)
			}
			z := y.Children[0]
			if z.Kind != ArrayNode || len(z.Children) != 1 ||
				z.Children[0].Kind != ArrayNode || len(z.Children[0].Children) != 0 {
				t.Fatalf("%s Z = %#v, want empty X cycle closure", label, z)
			}
			assertScalar(node.Children[1], label+" scalar")
		}
		assertY := func(node Node, label string) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 1 {
				t.Fatalf("%s = %#v, want Z child", label, node)
			}
			z := node.Children[0]
			if z.Kind != ArrayNode || len(z.Children) != 1 {
				t.Fatalf("%s Z = %#v, want X child", label, z)
			}
			x := z.Children[0]
			if x.Kind != ArrayNode || len(x.Children) != 2 ||
				x.Children[0].Kind != ArrayNode || len(x.Children[0].Children) != 0 {
				t.Fatalf("%s X = %#v, want empty Y closure and scalar", label, x)
			}
			assertScalar(x.Children[1], label+" scalar")
		}
		assertZ := func(node Node, label string) {
			if node.Kind != ArrayNode || len(node.Children) != 1 {
				t.Fatalf("%s = %#v, want X child", label, node)
			}
			x := node.Children[0]
			if x.Kind != ArrayNode || len(x.Children) != 2 ||
				x.Children[0].Kind != ArrayNode || len(x.Children[0].Children) != 1 {
				t.Fatalf("%s X = %#v, want Y and scalar", label, x)
			}
			y := x.Children[0]
			if y.Children[0].Kind != ArrayNode || len(y.Children[0].Children) != 0 {
				t.Fatalf("%s Y = %#v, want empty Z cycle closure", label, y)
			}
			assertScalar(x.Children[1], label+" scalar")
		}
		checkA := func(node Node, label string) {
			if node.Kind != ArrayNode || len(node.Children) != 1 {
				t.Fatalf("%s = %#v, want X child", label, node)
			}
			assertX(node.Children[0], label+" X")
		}
		checkB := func(node Node, label string) {
			if node.Kind != ArrayNode || len(node.Children) != 1 ||
				node.Children[0].Kind != ArrayNode || len(node.Children[0].Children) != 1 {
				t.Fatalf("%s = %#v, want P→Y", label, node)
			}
			assertY(node.Children[0].Children[0], label+" P.Y")
		}
		checkC := func(node Node, label string) {
			if node.Kind != ArrayNode || len(node.Children) != 1 ||
				node.Children[0].Kind != ArrayNode || len(node.Children[0].Children) != 1 {
				t.Fatalf("%s = %#v, want Q→Z", label, node)
			}
			assertZ(node.Children[0].Children[0], label+" Q.Z")
		}

		type entryCase struct {
			index, failDepth, passDepth int
			name                        string
			check                       func(Node, string)
		}
		rootCheck := func(node Node, label string) {
			if node.Kind != ArrayNode || len(node.Children) != 3 {
				t.Fatalf("%s = %#v, want A/B/C branches", label, node)
			}
			checkA(node.Children[0], label+" A")
			checkB(node.Children[1], label+" B")
			checkC(node.Children[2], label+" C")
		}
		entries := []entryCase{
			{0, 5, 6, "root", rootCheck},
			{1, 4, 5, "A", checkA},
			{2, 5, 6, "B", checkB},
			{3, 5, 6, "C", checkC},
			{4, 3, 4, "X", assertX},
			{6, 3, 4, "Y", assertY},
			{8, 3, 4, "Z", assertZ},
		}
		if data[0]&1 != 0 {
			entries[1], entries[3] = entries[3], entries[1]
		}
		for i, entry := range entries {
			_, err := binaryObjectNode(seq, entry.index, path, 1, start, end, entry.failDepth)
			if err == nil || !strings.Contains(err.Error(), "binary object nesting depth exceeded") ||
				!strings.Contains(err.Error(), fmt.Sprintf("at %d:%d", start.Line, start.Column)) {
				t.Fatalf("%s at maxDepth %d error = %v, want positioned depth error", entry.name, entry.failDepth, err)
			}
			assertPath(fmt.Sprintf("%s after failure %d", entry.name, i))
			node, err := binaryObjectNode(seq, entry.index, path, 1, start, end, entry.passDepth)
			if err != nil {
				t.Fatalf("%s retry at maxDepth %d: %v", entry.name, entry.passDepth, err)
			}
			entry.check(node, entry.name+" retry")
			assertPath(entry.name + " after success")
		}

		// Alternate between cycle roots and wrapper roots after all boundary
		// checks; no failed or successful traversal may cache a global visit.
		for _, index := range []int{8, 1, 6, 3, 4, 2, 9, 5} {
			depth := 6
			if index == 4 || index == 6 || index == 8 {
				depth = 4
			}
			if index == 5 || index == 9 {
				depth = 5
			}
			node, err := binaryObjectNode(seq, index, path, 1, start, end, depth)
			if err != nil {
				t.Fatalf("alternate entry %d: %v", index, err)
			}
			switch index {
			case 1:
				checkA(node, "alternate A")
			case 2:
				checkB(node, "alternate B")
			case 3:
				checkC(node, "alternate C")
			case 4:
				assertX(node, "alternate X")
			case 5:
				if node.Kind != ArrayNode || len(node.Children) != 1 {
					t.Fatalf("alternate P = %#v", node)
				}
				assertY(node.Children[0], "alternate P.Y")
			case 6:
				assertY(node, "alternate Y")
			case 8:
				assertZ(node, "alternate Z")
			case 9:
				if node.Kind != ArrayNode || len(node.Children) != 1 {
					t.Fatalf("alternate Q = %#v", node)
				}
				assertZ(node.Children[0], "alternate Q.Z")
			}
			assertPath("after alternate entry")
		}
	})
}


// FuzzBinaryObjectNodeFourNodeCycleEntryOrderParity checks depth boundaries
// and traversal-order independence for four branches entering X→Y→Z→W→X.
func FuzzBinaryObjectNodeFourNodeCycleEntryOrderParity(f *testing.F) {
	for _, seed := range [][]byte{{0, 0, 0}, {1, 2, 3}, {31, 127, 211}, {255, 64, 9}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 3 {
			input = input[:3]
		}
		var data [3]byte
		copy(data[:], input)
		value := int64(data[0])*269 + int64(data[1])*271 + int64(data[2])
		start := lexer.Position{Offset: 11800 + int(data[0]), Line: 1 + int(data[1]), Column: 1 + int(data[2])}
		end := lexer.Position{Offset: start.Offset + 61, Line: start.Line, Column: start.Column + 61}
		seq := &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{
			{Type: 9, Length: 4, Value: lexer.BinaryArrayReference{Offset: 1, Length: 4}},  // root -> A/B/C/D
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 5, Length: 1}},  // A -> X
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 6, Length: 1}},  // B -> P
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 9, Length: 1}},  // C -> Q
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 11, Length: 1}}, // D -> R
			{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 7, Length: 2}},  // X -> Y, scalar
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 7, Length: 1}},  // P -> Y
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 10, Length: 1}}, // Y -> Z
			{Type: 1, Value: value},                                                        // scalar sibling under X
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 10, Length: 1}}, // Q -> Z
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 12, Length: 1}}, // Z -> W
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 12, Length: 1}}, // R -> W
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 5, Length: 1}},  // W -> X
		}}
		path := make(map[int]bool, 15)
		for i := 0; i <= 12; i++ {
			path[i] = false
		}
		path[100] = true
		path[101] = false
		assertPath := func(label string) {
			t.Helper()
			if len(path) != 15 || path[100] != true || path[101] != false {
				t.Fatalf("%s path sentinels/size = %#v", label, path)
			}
			for i := 0; i <= 12; i++ {
				if path[i] {
					t.Fatalf("%s leaked path mark at object %d: %#v", label, i, path)
				}
			}
		}
		cycleIndices := []int{5, 7, 10, 12} // X, Y, Z, W
		assertCycle := func(node Node, entry int, label string) {
			t.Helper()
			startAt := -1
			for i, index := range cycleIndices {
				if index == entry {
					startAt = i
					break
				}
			}
			if startAt < 0 {
				t.Fatalf("%s invalid cycle entry %d", label, entry)
			}
			current := node
			xSeen := false
			for step := 0; step < len(cycleIndices); step++ {
				index := cycleIndices[(startAt+step)%len(cycleIndices)]
				if current.Kind != ArrayNode {
					t.Fatalf("%s step %d object %d = %#v, want array", label, step, index, current)
				}
				if index == 5 {
					xSeen = true
					if len(current.Children) != 2 {
						t.Fatalf("%s X children = %#v, want Y and scalar", label, current.Children)
					}
					scalar := current.Children[1]
					if scalar.Kind != AtomNode || scalar.Token.Kind != lexer.Integer ||
						scalar.Token.Value != value || scalar.Token.Start != start || scalar.Token.End != end {
						t.Fatalf("%s X scalar = %#v, want %d with source positions", label, scalar, value)
					}
					current = current.Children[0]
				} else {
					if len(current.Children) != 1 {
						t.Fatalf("%s object %d children = %#v, want one edge", label, index, current.Children)
					}
					current = current.Children[0]
				}
			}
			if !xSeen || current.Kind != ArrayNode || len(current.Children) != 0 {
				t.Fatalf("%s cycle closure = %#v, want finite empty array after four nodes", label, current)
			}
		}
		checkWrapper := func(node Node, wrapper, cycleEntry int, label string) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 1 {
				t.Fatalf("%s wrapper = %#v, want one child", label, node)
			}
			assertCycle(node.Children[0], cycleEntry, label+" cycle")
			_ = wrapper // wrapper index is included in the case table for diagnostics.
		}
		checkNestedWrapper := func(node Node, cycleEntry int, label string) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 1 ||
				node.Children[0].Kind != ArrayNode || len(node.Children[0].Children) != 1 {
				t.Fatalf("%s nested wrapper = %#v, want two one-child arrays", label, node)
			}
			assertCycle(node.Children[0].Children[0], cycleEntry, label+" cycle")
		}
		rootCheck := func(node Node, label string) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 4 {
				t.Fatalf("%s root = %#v, want A/B/C/D", label, node)
			}
			checkWrapper(node.Children[0], 1, 5, label+" branch A")
			checkNestedWrapper(node.Children[1], 7, label+" branch B")
			checkNestedWrapper(node.Children[2], 10, label+" branch C")
			checkNestedWrapper(node.Children[3], 12, label+" branch D")
		}
		type entryCase struct {
			index, failDepth, passDepth, cycleEntry int
			name                                    string
			check                                   func(Node, string)
		}
		entries := []entryCase{
			{0, 7, 8, 0, "root", rootCheck},
			{1, 5, 6, 5, "A", func(n Node, s string) { checkWrapper(n, 1, 5, s) }},
			{2, 6, 7, 7, "B", func(n Node, s string) { checkNestedWrapper(n, 7, s) }},
			{3, 6, 7, 10, "C", func(n Node, s string) { checkNestedWrapper(n, 10, s) }},
			{4, 6, 7, 12, "D", func(n Node, s string) { checkNestedWrapper(n, 12, s) }},
			{5, 4, 5, 5, "X", func(n Node, s string) { assertCycle(n, 5, s) }},
			{7, 4, 5, 7, "Y", func(n Node, s string) { assertCycle(n, 7, s) }},
			{10, 4, 5, 10, "Z", func(n Node, s string) { assertCycle(n, 10, s) }},
			{12, 4, 5, 12, "W", func(n Node, s string) { assertCycle(n, 12, s) }},
		}
		if data[0]&1 != 0 {
			entries[1], entries[4] = entries[4], entries[1]
		}
		for i, entry := range entries {
			_, err := binaryObjectNode(seq, entry.index, path, 1, start, end, entry.failDepth)
			if err == nil || !strings.Contains(err.Error(), "binary object nesting depth exceeded") ||
				!strings.Contains(err.Error(), fmt.Sprintf("at %d:%d", start.Line, start.Column)) {
				t.Fatalf("%s at maxDepth %d error = %v, want positioned depth error", entry.name, entry.failDepth, err)
			}
			assertPath(fmt.Sprintf("%s after failure %d", entry.name, i))
			node, err := binaryObjectNode(seq, entry.index, path, 1, start, end, entry.passDepth)
			if err != nil {
				t.Fatalf("%s retry at maxDepth %d: %v", entry.name, entry.passDepth, err)
			}
			entry.check(node, entry.name+" retry")
			assertPath(entry.name + " after success")
		}

		order := []int{12, 1, 10, 3, 7, 4, 5, 2, 0}
		if data[1]&1 != 0 {
			order = []int{5, 3, 12, 2, 10, 1, 7, 4, 0}
		}
		for _, index := range order {
			depth := 8
			switch index {
			case 1:
				depth = 6
			case 2, 3, 4:
				depth = 7
			case 5, 7, 10, 12:
				depth = 5
			}
			node, err := binaryObjectNode(seq, index, path, 1, start, end, depth)
			if err != nil {
				t.Fatalf("alternate entry %d: %v", index, err)
			}
			switch index {
			case 0:
				rootCheck(node, "alternate root")
			case 1:
				checkWrapper(node, 1, 5, "alternate A")
			case 2:
				checkNestedWrapper(node, 7, "alternate B.P.Y")
			case 3:
				checkNestedWrapper(node, 10, "alternate C.Q.Z")
			case 4:
				checkNestedWrapper(node, 12, "alternate D.R.W")
			case 5, 7, 10, 12:
				assertCycle(node, index, "alternate cycle")
			}
			assertPath("after alternate traversal")
		}
	})
}


// FuzzBinaryObjectNodeSharedNodeDualCycleRetryParity verifies both cycles
// sharing X are expanded independently and closed against the active path.
func FuzzBinaryObjectNodeSharedNodeDualCycleRetryParity(f *testing.F) {
	for _, seed := range [][]byte{{0, 0, 0}, {1, 2, 3}, {47, 131, 229}, {255, 64, 17}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 3 {
			input = input[:3]
		}
		var data [3]byte
		copy(data[:], input)
		value := int64(data[0])*277 + int64(data[1])*281 + int64(data[2])
		start := lexer.Position{Offset: 12400 + int(data[0]), Line: 1 + int(data[1]), Column: 1 + int(data[2])}
		end := lexer.Position{Offset: start.Offset + 67, Line: start.Line, Column: start.Column + 67}
		seq := &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{
			{Type: 9, Length: 3, Value: lexer.BinaryArrayReference{Offset: 1, Length: 3}}, // root -> A/B/C
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}}, // A -> X
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 5, Length: 1}}, // B -> Y
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 6, Length: 1}}, // C -> Z
			{Type: 9, Length: 3, Value: lexer.BinaryArrayReference{Offset: 5, Length: 3}}, // X -> Y, Z, scalar
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}}, // Y -> X
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 7, Length: 1}}, // Z -> W
			{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}}, // W -> X
			{Type: 1, Value: value},                                                       // scalar sibling under X
		}}
		path := map[int]bool{0: false, 1: false, 2: false, 3: false, 4: false,
			5: false, 6: false, 7: false, 8: false, 90: true, 91: false}
		assertPath := func(label string) {
			t.Helper()
			if len(path) != 11 || !path[90] || path[91] {
				t.Fatalf("%s caller path sentinels/size = %#v", label, path)
			}
			for i := 0; i <= 8; i++ {
				if path[i] {
					t.Fatalf("%s leaked active mark for object %d: %#v", label, i, path)
				}
			}
		}
		assertScalar := func(node Node, label string) {
			t.Helper()
			if node.Kind != AtomNode || node.Token.Kind != lexer.Integer ||
				node.Token.Value != value || node.Token.Start != start || node.Token.End != end {
				t.Fatalf("%s scalar = %#v, want %d with source positions", label, node, value)
			}
		}
		assertEmptyClosure := func(node Node, label string) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 0 {
				t.Fatalf("%s cycle closure = %#v, want empty array", label, node)
			}
		}
		assertFullX := func(node Node, label string) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 3 {
				t.Fatalf("%s X = %#v, want Y/Z/scalar", label, node)
			}
			y := node.Children[0]
			if y.Kind != ArrayNode || len(y.Children) != 1 {
				t.Fatalf("%s Y = %#v, want edge to active X", label, y)
			}
			assertEmptyClosure(y.Children[0], label+" Y→X")
			z := node.Children[1]
			if z.Kind != ArrayNode || len(z.Children) != 1 {
				t.Fatalf("%s Z = %#v, want W child", label, z)
			}
			w := z.Children[0]
			if w.Kind != ArrayNode || len(w.Children) != 1 {
				t.Fatalf("%s W = %#v, want edge to active X", label, w)
			}
			assertEmptyClosure(w.Children[0], label+" W→X")
			assertScalar(node.Children[2], label+" scalar")
		}
		assertFromY := func(node Node, label string) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 1 {
				t.Fatalf("%s Y = %#v, want X child", label, node)
			}
			assertFullX(node.Children[0], label+" X")
		}
		assertFromZ := func(node Node, label string) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 1 {
				t.Fatalf("%s Z = %#v, want W child", label, node)
			}
			w := node.Children[0]
			if w.Kind != ArrayNode || len(w.Children) != 1 {
				t.Fatalf("%s W = %#v, want X child", label, w)
			}
			x := w.Children[0]
			if x.Kind != ArrayNode || len(x.Children) != 3 {
				t.Fatalf("%s X = %#v, want Y/Z/scalar", label, x)
			}
			y := x.Children[0]
			if y.Kind != ArrayNode || len(y.Children) != 1 {
				t.Fatalf("%s X.Y = %#v, want active X edge", label, y)
			}
			assertEmptyClosure(y.Children[0], label+" X.Y→X")
			assertEmptyClosure(x.Children[1], label+" X.Z→Z")
			assertScalar(x.Children[2], label+" scalar")
		}
		assertFromW := func(node Node, label string) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 1 {
				t.Fatalf("%s W = %#v, want X child", label, node)
			}
			assertFullX(node.Children[0], label+" X")
		}
		checkA := func(node Node, label string) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 1 {
				t.Fatalf("%s A = %#v, want X child", label, node)
			}
			assertFullX(node.Children[0], label+" X")
		}
		checkB := func(node Node, label string) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 1 {
				t.Fatalf("%s B = %#v, want Y child", label, node)
			}
			assertFromY(node.Children[0], label+" Y")
		}
		checkC := func(node Node, label string) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 1 {
				t.Fatalf("%s C = %#v, want Z child", label, node)
			}
			assertFromZ(node.Children[0], label+" Z")
		}
		rootCheck := func(node Node, label string) {
			t.Helper()
			if node.Kind != ArrayNode || len(node.Children) != 3 {
				t.Fatalf("%s root = %#v, want A/B/C", label, node)
			}
			checkA(node.Children[0], label+" A")
			checkB(node.Children[1], label+" B")
			checkC(node.Children[2], label+" C")
		}
		type entryCase struct {
			index, failDepth, passDepth int
			name                        string
			check                       func(Node, string)
		}
		entries := []entryCase{
			{0, 5, 6, "root", rootCheck},
			{1, 4, 5, "A", checkA},
			{2, 5, 6, "B", checkB},
			{3, 5, 6, "C", checkC},
			{4, 3, 4, "X", assertFullX},
			{5, 4, 5, "Y", assertFromY},
			{6, 3, 4, "Z", assertFromZ},
			{7, 3, 4, "W", assertFromW},
		}
		if data[0]&1 != 0 {
			entries[1], entries[3] = entries[3], entries[1]
		}
		for i, entry := range entries {
			_, err := binaryObjectNode(seq, entry.index, path, 1, start, end, entry.failDepth)
			if err == nil || !strings.Contains(err.Error(), "binary object nesting depth exceeded") ||
				!strings.Contains(err.Error(), fmt.Sprintf("at %d:%d", start.Line, start.Column)) {
				t.Fatalf("%s at maxDepth %d error = %v, want positioned depth error", entry.name, entry.failDepth, err)
			}
			assertPath(fmt.Sprintf("%s after failure %d", entry.name, i))
			node, err := binaryObjectNode(seq, entry.index, path, 1, start, end, entry.passDepth)
			if err != nil {
				t.Fatalf("%s retry at maxDepth %d: %v", entry.name, entry.passDepth, err)
			}
			entry.check(node, entry.name+" retry")
			assertPath(entry.name + " after success")
		}

		order := []int{7, 2, 6, 1, 5, 3, 4, 0}
		if data[1]&1 != 0 {
			order = []int{5, 3, 7, 1, 6, 2, 4, 0}
		}
		for _, index := range order {
			depth := 6
			switch index {
			case 1:
				depth = 5
			case 2, 3:
				depth = 6
			case 4, 7:
				depth = 4
			case 5:
				depth = 5
			case 6:
				depth = 4
			}
			node, err := binaryObjectNode(seq, index, path, 1, start, end, depth)
			if err != nil {
				t.Fatalf("alternate entry %d: %v", index, err)
			}
			switch index {
			case 0:
				rootCheck(node, "alternate root")
			case 1:
				checkA(node, "alternate A")
			case 2:
				checkB(node, "alternate B")
			case 3:
				checkC(node, "alternate C")
			case 4:
				assertFullX(node, "alternate X")
			case 5:
				assertFromY(node, "alternate Y")
			case 6:
				assertFromZ(node, "alternate Z")
			case 7:
				assertFromW(node, "alternate W")
			}
			assertPath("after alternate traversal")
		}
	})
}




// FuzzParseHomogeneousNumberArrayPayloadKinds checks the complete accepted
// payload domain and preserves element order, numeric kinds, and source spans.
func FuzzParseHomogeneousNumberArrayPayloadKinds(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{0},
		{1, 1, 1},
		{0, 1, 0, 1},
		{2},
		{0, 2, 1},
		{3, 4, 5},
		{1, 0, 2, 1, 0},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 16 {
			input = input[:16]
		}
		start := lexer.Position{Offset: 120, Line: 8, Column: 5}
		end := lexer.Position{Offset: 120 + len(input) + 2, Line: 8, Column: 5 + len(input) + 2}
		values := make([]any, len(input))
		wantKinds := make([]lexer.Kind, len(input))
		valid := true
		for i, selector := range input {
			switch selector % 5 {
			case 0:
				values[i] = int64(int8(selector))
				wantKinds[i] = lexer.Integer
			case 1:
				values[i] = float64(selector) / 4
				wantKinds[i] = lexer.Real
			case 2:
				values[i] = fmt.Sprintf("not-a-number-%d", selector)
				valid = false
			case 3:
				values[i] = nil
				valid = false
			case 4:
				values[i] = selector%2 == 0
				valid = false
			}
		}

		p := New([]lexer.Token{
			{Kind: lexer.HomogeneousNumberArray, Value: values, Start: start, End: end},
			{Kind: lexer.EOF, Start: end, End: end},
		})
		program, err := p.Parse()
		if valid {
			if err != nil {
				t.Fatalf("Parse() error = %v for valid values %#v", err, values)
			}
			if program == nil || len(program.Nodes) != 1 {
				t.Fatalf("Parse() program = %#v, want one array node", program)
			}
			node := program.Nodes[0]
			if node.Kind != ArrayNode || node.Executable || len(node.Children) != len(values) {
				t.Fatalf("array node = %#v, want literal array with %d children", node, len(values))
			}
			for i, child := range node.Children {
				if child.Kind != AtomNode || child.Token.Kind != wantKinds[i] || !reflect.DeepEqual(child.Token.Value, values[i]) {
					t.Fatalf("child %d = %#v, want atom kind %v value %#v", i, child, wantKinds[i], values[i])
				}
				if child.Token.Start != start || child.Token.End != end {
					t.Fatalf("child %d positions = (%#v, %#v), want (%#v, %#v)", i, child.Token.Start, child.Token.End, start, end)
				}
			}
			return
		}

		if err == nil || program != nil {
			t.Fatalf("Parse() = (%#v, %v), want nil Program and payload error", program, err)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok || syntaxErr.Position != start || syntaxErr.Message != "invalid homogeneous number array element" {
			t.Fatalf("Parse() error = %#v, want positioned homogeneous element SyntaxError", err)
		}
		secondProgram, secondErr := p.Parse()
		if secondProgram != nil || secondErr != err {
			t.Fatalf("repeated Parse() = (%#v, %v), want nil Program and identical cached error", secondProgram, secondErr)
		}
	})
}


// FuzzParseBOSDeclaredRootReferencedTailIsolation checks that declared roots
// may reference valid records in the object-table tail without accidentally
// materializing unrelated malformed records beyond the referenced range.
func FuzzParseBOSDeclaredRootReferencedTailIsolation(f *testing.F) {
	for _, seed := range [][]byte{
		{0},
		{0, 7},
		{0, 7, 9, 11},
		{1, 1, 2},
		{2, 3, 4},
		{3, 5, 6},
		{4, 7, 8},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 12 {
			input = input[:12]
		}
		mode := byte(0)
		if len(input) > 0 {
			mode = input[0] % 5
		}
		payload := input
		if len(payload) > 0 {
			payload = payload[1:]
		}
		if len(payload) > 8 {
			payload = payload[:8]
		}

		position := lexer.Position{Offset: 211, Line: 12, Column: 7}
		objects := make([]lexer.BinaryObject, 0, len(payload)+2)
		for _, value := range payload {
			objects = append(objects, lexer.BinaryObject{Type: 1, Value: int64(int8(value))})
		}
		objects = append(objects, lexer.BinaryObject{Type: 7, Value: "unreachable reserved record"})

		ref := lexer.BinaryArrayReference{Offset: 1, Length: len(payload)}
		wantError := ""
		switch mode {
		case 1:
			ref.Offset = len(objects) + 2
			ref.Length = 0
			wantError = "binary array reference is outside sequence"
		case 2:
			ref.Offset = 1
			ref.Length = len(payload) + 2
			wantError = "binary array reference is outside sequence"
		case 3:
			ref.Offset = -1
			ref.Length = len(payload)
			wantError = "binary array reference has negative offset or length"
		case 4:
			ref.Offset = 1
			ref.Length = -1
			wantError = "binary array reference length metadata does not match payload"
		}
		root := lexer.BinaryObject{Type: 9, Length: uint16(ref.Length), Value: ref}
		sequenceObjects := append([]lexer.BinaryObject{root}, objects...)
		sequence := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: sequenceObjects}
		p := New([]lexer.Token{
			{Kind: lexer.BinaryObjectSequence, Value: sequence, Start: position, End: position},
			{Kind: lexer.EOF, Start: position, End: position},
		})

		if wantError != "" {
			node, err := p.parseObject()
			if err == nil || !reflect.DeepEqual(node, Node{}) {
				t.Fatalf("parseObject() = (%#v, %v), want materialization error", node, err)
			}
			syntaxErr, ok := err.(*SyntaxError)
			if !ok || syntaxErr.Message != wantError || syntaxErr.Position != position {
				t.Fatalf("parseObject() error = %#v, want %q at %+v", err, wantError, position)
			}
			if p.pos != 0 {
				t.Fatalf("parser cursor after failed materialization = %d, want unchanged 0", p.pos)
			}
			return
		}

		program, err := p.Parse()
		if err != nil {
			t.Fatalf("Parse() error = %v for valid referenced tail", err)
		}
		if program == nil || len(program.Nodes) != 1 {
			t.Fatalf("program = %#v, want one BOS wrapper", program)
		}
		wrapper := program.Nodes[0]
		if wrapper.Kind != ArrayNode || len(wrapper.Children) != 1 {
			t.Fatalf("BOS wrapper = %#v, want exactly one declared root", wrapper)
		}
		array := wrapper.Children[0]
		if array.Kind != ArrayNode || len(array.Children) != len(payload) {
			t.Fatalf("referenced array = %#v, want %d children", array, len(payload))
		}
		for i, child := range array.Children {
			want := int64(int8(payload[i]))
			if child.Kind != AtomNode || child.Token.Kind != lexer.Integer || child.Token.Value != want {
				t.Fatalf("child %d = %#v, want integer %d", i, child, want)
			}
			if child.Token.Start != position || child.Token.End != position {
				t.Fatalf("child %d source span = (%+v, %+v), want BOS span %+v", i, child.Token.Start, child.Token.End, position)
			}
		}
	})
}


// FuzzParserBOSExpansionInsideASCIIComposite crosses each ASCII composite
// kind with a nested BOS array expansion and checks local execution metadata.
func FuzzParserBOSExpansionInsideASCIIComposite(f *testing.F) {
	for _, seed := range [][]byte{
		{0, 0},
		{0, 1},
		{1, 0},
		{1, 1},
		{2, 0},
		{2, 1},
		{255, 255},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 2 {
			input = input[:2]
		}
		var selectors [2]byte
		copy(selectors[:], input)
		outerIndex := int(selectors[0] % 3)
		bosArrayExecutable := selectors[1]&1 != 0

		openKinds := [...]lexer.Kind{lexer.ArrayStart, lexer.ProcedureStart, lexer.DictionaryStart}
		closeKinds := [...]lexer.Kind{lexer.ArrayEnd, lexer.ProcedureEnd, lexer.DictionaryEnd}
		nodeKinds := [...]NodeKind{ArrayNode, ProcedureNode, DictionaryNode}
		position := func(index int) lexer.Position {
			return lexer.Position{Offset: index * 4, Line: 3, Column: index*4 + 1}
		}
		token := func(kind lexer.Kind, index int, value any) lexer.Token {
			return lexer.Token{
				Kind: kind, Text: fmt.Sprint(value), Value: value,
				Start: position(index),
				End: lexer.Position{Offset: index*4 + 2, Line: 3, Column: index*4 + 3},
			}
		}

		bosStart, bosEnd := position(1), lexer.Position{Offset: 6, Line: 3, Column: 7}
		sequence := &lexer.BinaryObjectSequence{
			TopLevelCount: 1,
			Objects: []lexer.BinaryObject{
				{Type: 9, Length: 1, Executable: bosArrayExecutable, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
				{Type: 1, Value: int64(700 + selectors[0])},
			},
		}
		bosToken := lexer.Token{Kind: lexer.BinaryObjectSequence, Value: sequence, Start: bosStart, End: bosEnd}
		tailValue := int64(900 + selectors[1])
		tokens := []lexer.Token{
			token(openKinds[outerIndex], 0, nil),
			bosToken,
			token(closeKinds[outerIndex], 2, nil),
			token(lexer.Integer, 3, tailValue),
			token(lexer.EOF, 4, nil),
		}

		p := New(tokens)
		program, err := p.Parse()
		if err != nil {
			t.Fatalf("Parse() error = %v", err)
		}
		if program == nil || len(program.Nodes) != 2 {
			t.Fatalf("program = %#v, want enclosing composite and following operand", program)
		}
		outer := program.Nodes[0]
		wantOuterExecutable := outerIndex == 1
		if outer.Kind != nodeKinds[outerIndex] || outer.Executable != wantOuterExecutable || len(outer.Children) != 1 {
			t.Fatalf("outer node = %#v, want %v executable=%v with one BOS child", outer, nodeKinds[outerIndex], wantOuterExecutable)
		}
		wrapper := outer.Children[0]
		if wrapper.Kind != ArrayNode || !wrapper.Executable || len(wrapper.Children) != 1 {
			t.Fatalf("BOS wrapper = %#v, want executable array wrapper with one root", wrapper)
		}
		array := wrapper.Children[0]
		if array.Kind != ArrayNode || array.Executable != bosArrayExecutable || len(array.Children) != 1 {
			t.Fatalf("BOS array root = %#v, want executable=%v with one child", array, bosArrayExecutable)
		}
		leaf := array.Children[0]
		wantLeaf := int64(700 + selectors[0])
		if leaf.Kind != AtomNode || leaf.Token.Kind != lexer.Integer || leaf.Token.Value != wantLeaf || leaf.Executable {
			t.Fatalf("BOS leaf = %#v, want literal integer %d", leaf, wantLeaf)
		}
		if wrapper.Token.Start != bosStart || wrapper.Token.End != bosEnd ||
			array.Token.Start != bosStart || array.Token.End != bosEnd ||
			leaf.Token.Start != bosStart || leaf.Token.End != bosEnd {
			t.Fatalf("BOS source spans not preserved: wrapper=%+v..%+v array=%+v..%+v leaf=%+v..%+v",
				wrapper.Token.Start, wrapper.Token.End, array.Token.Start, array.Token.End, leaf.Token.Start, leaf.Token.End)
		}
		if got := program.Nodes[1].Token.Value; got != tailValue {
			t.Fatalf("following top-level operand = %#v, want %d", got, tailValue)
		}
		if p.pos != len(tokens) || p.depth != 0 {
			t.Fatalf("parser state after success = (cursor %d, depth %d), want (%d, 0)", p.pos, p.depth, len(tokens))
		}
	})
}


// FuzzParserBOSFailureRollbackAcrossASCIIComposites verifies that a failed
// BOS expansion cannot leak nested cursor/depth state through any ASCII
// composite kind, and that Parse caches the original failure.
func FuzzParserBOSFailureRollbackAcrossASCIIComposites(f *testing.F) {
	for _, seed := range [][]byte{
		{0, 0, 0},
		{1, 0, 1},
		{2, 1, 0},
		{0, 1, 244},
		{1, 1, 128},
		{2, 0, 255},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 3 {
			input = input[:3]
		}
		var selectors [3]byte
		copy(selectors[:], input)
		outerIndex := int(selectors[0] % 3)
		nested := selectors[1]&1 != 0
		unsupportedType := byte(11 + int(selectors[2])%245)

		openKinds := [...]lexer.Kind{lexer.ArrayStart, lexer.ProcedureStart, lexer.DictionaryStart}
		closeKinds := [...]lexer.Kind{lexer.ArrayEnd, lexer.ProcedureEnd, lexer.DictionaryEnd}
		position := func(index int) lexer.Position {
			return lexer.Position{Offset: index * 3, Line: 4, Column: index*3 + 1}
		}
		token := func(kind lexer.Kind, index int, value any) lexer.Token {
			return lexer.Token{
				Kind: kind, Text: fmt.Sprint(value), Value: value,
				Start: position(index),
				End: lexer.Position{Offset: index*3 + 2, Line: 4, Column: index*3 + 3},
			}
		}

		bosIndex := 2
		if nested {
			bosIndex = 3
		}
		bosStart := position(bosIndex)
		bosEnd := lexer.Position{Offset: bosIndex*3 + 2, Line: 4, Column: bosIndex*3 + 3}
		sequence := &lexer.BinaryObjectSequence{
			TopLevelCount: 1,
			Objects: []lexer.BinaryObject{
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
				{Type: unsupportedType},
			},
		}
		bosToken := lexer.Token{Kind: lexer.BinaryObjectSequence, Value: sequence, Start: bosStart, End: bosEnd}

		// Start parsing after a valid prefix token so rollback is checked
		// against a non-zero entry cursor, not merely the zero value.
		tokens := []lexer.Token{token(lexer.Integer, 0, int64(17))}
		tokens = append(tokens, token(openKinds[outerIndex], 1, nil))
		if nested {
			tokens = append(tokens, token(openKinds[outerIndex], 2, nil))
		}
		tokens = append(tokens, bosToken)
		if nested {
			tokens = append(tokens, token(closeKinds[outerIndex], bosIndex+1, nil))
		}
		tokens = append(tokens,
			token(closeKinds[outerIndex], len(tokens), nil),
			token(lexer.Integer, len(tokens)+1, int64(91)),
			token(lexer.EOF, len(tokens)+2, nil),
		)

		p := New(tokens)
		p.pos = 1
		program, firstErr := p.Parse()
		if program != nil {
			t.Fatalf("Parse() program = %#v, want nil on BOS expansion failure", program)
		}
		if firstErr == nil {
			t.Fatal("Parse() error = nil, want unsupported BOS object error")
		}
		syntaxErr, ok := firstErr.(*SyntaxError)
		wantMessage := fmt.Sprintf("unsupported binary object type %d", unsupportedType)
		if !ok || syntaxErr.Message != wantMessage || syntaxErr.Position != bosStart {
			t.Fatalf("Parse() error = %#v, want positioned SyntaxError %q at %+v", firstErr, wantMessage, bosStart)
		}
		if p.pos != 1 || p.depth != 0 {
			t.Fatalf("parser state after failure = (cursor %d, depth %d), want (1, 0)", p.pos, p.depth)
		}
		if current, ok := p.current(); !ok || current.Kind != openKinds[outerIndex] {
			t.Fatalf("current token after rollback = %#v, %v; want original outer opener", current, ok)
		}

		secondProgram, secondErr := p.Parse()
		if secondProgram != nil || secondErr != firstErr {
			t.Fatalf("cached Parse() = (%#v, %v), want (nil, original error %v)", secondProgram, secondErr, firstErr)
		}
		if p.pos != 1 || p.depth != 0 {
			t.Fatalf("parser state after cached failure = (cursor %d, depth %d), want (1, 0)", p.pos, p.depth)
		}
	})
}


// FuzzParserSequentialBOSFailureRecovery verifies that a malformed middle
// BOS token neither consumes itself nor contaminates a later independent
// BOS expansion after the caller explicitly skips the failed token.
func FuzzParserSequentialBOSFailureRecovery(f *testing.F) {
	for _, seed := range [][]byte{
		{0, 1, 2, 3, 4},
		{255, 0, 127, 64, 192},
		{1, 255, 0, 255, 1},
		{128, 2, 254, 3, 250},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 5 {
			input = input[:5]
		}
		var selectors [5]byte
		copy(selectors[:], input)
		firstValue := int64(selectors[0])*257 + int64(selectors[1])
		lastValue := int64(selectors[3])*257 + int64(selectors[4])
		unsupportedType := byte(7)
		switch selectors[2] % 3 {
		case 1:
			unsupportedType = 8
		case 2:
			unsupportedType = byte(11 + int(selectors[2])%245)
		}

		position := func(offset, line, column int) lexer.Position {
			return lexer.Position{Offset: offset, Line: line, Column: column}
		}
		firstStart := position(int(selectors[0])+2, 1, int(selectors[1])+1)
		firstEnd := position(firstStart.Offset+6, 1, firstStart.Column+6)
		middleStart := position(int(selectors[2])+30, 3, int(selectors[2])+2)
		middleEnd := position(middleStart.Offset+8, 3, middleStart.Column+8)
		lastStart := position(int(selectors[3])+70, 6, int(selectors[4])+3)
		lastEnd := position(lastStart.Offset+10, 6, lastStart.Column+10)

		makeSequence := func(value any, objectType byte) *lexer.BinaryObjectSequence {
			return &lexer.BinaryObjectSequence{
				TopLevelCount: 1,
				Objects: []lexer.BinaryObject{{Type: objectType, Value: value}},
			}
		}
		tokens := []lexer.Token{
			{Kind: lexer.BinaryObjectSequence, Value: makeSequence(firstValue, 1), Start: firstStart, End: firstEnd},
			{Kind: lexer.BinaryObjectSequence, Value: makeSequence(nil, unsupportedType), Start: middleStart, End: middleEnd},
			{Kind: lexer.BinaryObjectSequence, Value: makeSequence(lastValue, 1), Start: lastStart, End: lastEnd},
			{Kind: lexer.EOF},
		}
		p := New(tokens)

		first, err := p.parseObject()
		if err != nil {
			t.Fatalf("first parseObject() error = %v, want success", err)
		}
		if p.pos != 1 || first.Kind != ArrayNode || len(first.Children) != 1 ||
			first.Children[0].Kind != AtomNode || first.Children[0].Token.Value != firstValue {
			t.Fatalf("first BOS result/state = %#v, cursor %d; want one integer %d and cursor 1", first, p.pos, firstValue)
		}

		failed, middleErr := p.parseObject()
		wantMessage := fmt.Sprintf("unsupported binary object type %d", unsupportedType)
		syntaxErr, ok := middleErr.(*SyntaxError)
		if !ok || syntaxErr.Message != wantMessage || syntaxErr.Position != middleStart {
			t.Fatalf("middle parseObject() = (%#v, %v), want zero Node and %q at %+v", failed, middleErr, wantMessage, middleStart)
		}
		if !reflect.DeepEqual(failed, Node{}) {
			t.Fatalf("failed middle node = %#v, want zero Node", failed)
		}
		if p.pos != 1 || p.depth != 0 {
			t.Fatalf("state after middle failure = cursor %d depth %d, want 1/0", p.pos, p.depth)
		}
		if current, ok := p.current(); !ok || current.Kind != lexer.BinaryObjectSequence || current.Start != middleStart {
			t.Fatalf("current token after middle failure = %#v, %v; want failed middle BOS at %+v", current, ok, middleStart)
		}
		if got := first.Children[0].Token.Value; got != firstValue {
			t.Fatalf("middle failure mutated first AST leaf to %#v, want %d", got, firstValue)
		}

		// Recovery is explicit: skip the failed token, then ensure the
		// independent third BOS token can still be materialized normally.
		p.pos++
		last, lastErr := p.parseObject()
		if lastErr != nil {
			t.Fatalf("third parseObject() after explicit skip: %v", lastErr)
		}
		if last.Kind != ArrayNode || len(last.Children) != 1 ||
			last.Children[0].Kind != AtomNode || last.Children[0].Token.Kind != lexer.Integer ||
			last.Children[0].Token.Value != lastValue {
			t.Fatalf("third BOS result = %#v, want independent integer %d", last, lastValue)
		}
		if last.Token.Start != lastStart || last.Token.End != lastEnd {
			t.Fatalf("third BOS span = %+v..%+v, want %+v..%+v", last.Token.Start, last.Token.End, lastStart, lastEnd)
		}
		if p.pos != 3 || p.depth != 0 {
			t.Fatalf("final parser state = cursor %d depth %d, want 3/0", p.pos, p.depth)
		}
		if got := first.Children[0].Token.Value; got != firstValue {
			t.Fatalf("third BOS expansion mutated first AST leaf to %#v, want %d", got, firstValue)
		}
	})
}


// FuzzParserBOSMultiRootLateFailureAtomicity verifies that a BOS token with a
// variable-length valid declared-root prefix followed by one malformed root
// fails atomically without exposing a partial Program or consuming the token.
func FuzzParserBOSMultiRootLateFailureAtomicity(f *testing.F) {
	for _, seed := range [][]byte{
		{1, 0, 0, 0},
		{2, 1, 1, 0},
		{5, 2, 2, 1},
		{8, 3, 3, 2},
		{13, 4, 0, 3},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 4 {
			input = input[:4]
		}
		var selectors [4]byte
		copy(selectors[:], input)
		prefixCount := int(selectors[0]%6) + 1
		malformedKind := selectors[1] % 4
		position := lexer.Position{
			Offset: int(selectors[2])*3 + 17,
			Line:   int(selectors[3]) + 2,
			Column: int(selectors[1]) + 5,
		}

		objects := make([]lexer.BinaryObject, 0, prefixCount+1)
		wantValues := make([]int64, prefixCount)
		for i := 0; i < prefixCount; i++ {
			value := int64(selectors[(i+2)%len(selectors)])*257 + int64(i)
			wantValues[i] = value
			objects = append(objects, lexer.BinaryObject{Type: 1, Value: value})
		}
		bad := lexer.BinaryObject{}
		wantMessage := ""
		switch malformedKind {
		case 0:
			bad = lexer.BinaryObject{Type: 1, Value: "invalid late integer"}
			wantMessage = "binary integer object has invalid payload"
		case 1:
			bad = lexer.BinaryObject{Type: 5, Length: 9, Value: "x"}
			wantMessage = "binary string object has inconsistent length metadata"
		case 2:
			bad = lexer.BinaryObject{Type: 9, Length: 1, Value: "not an array reference"}
			wantMessage = "invalid binary array reference"
		case 3:
			bad = lexer.BinaryObject{Type: 7, Value: "reserved"}
			wantMessage = "unsupported binary object type 7"
		}
		objects = append(objects, bad)
		sequence := &lexer.BinaryObjectSequence{
			TopLevelCount: uint16(prefixCount + 1),
			Objects:       objects,
		}
		originalObjects := append([]lexer.BinaryObject(nil), objects...)
		p := New([]lexer.Token{
			{Kind: lexer.BinaryObjectSequence, Value: sequence, Start: position, End: position},
			{Kind: lexer.EOF},
		})

		program, err := p.Parse()
		if program != nil {
			t.Fatalf("Parse() returned partial Program %#v after %d valid roots", program, prefixCount)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok || syntaxErr.Message != wantMessage || syntaxErr.Position != position {
			t.Fatalf("Parse() error = %#v, want %q at %+v", err, wantMessage, position)
		}
		if p.pos != 0 || p.depth != 0 {
			t.Fatalf("parser state after late root failure = pos %d depth %d, want 0/0", p.pos, p.depth)
		}
		if current, ok := p.current(); !ok || current.Kind != lexer.BinaryObjectSequence || current.Start != position {
			t.Fatalf("current token after failure = %#v, %v; want original BOS token", current, ok)
		}
		if !reflect.DeepEqual(sequence.Objects, originalObjects) {
			t.Fatalf("Parse() mutated caller-owned BOS objects: got %#v, want %#v", sequence.Objects, originalObjects)
		}

		cachedProgram, cachedErr := p.Parse()
		if cachedProgram != nil || cachedErr != err {
			t.Fatalf("repeated Parse() = (%#v, %v), want nil Program and identical cached error %v", cachedProgram, cachedErr, err)
		}
		if p.pos != 0 || p.depth != 0 {
			t.Fatalf("parser state after cached failure = pos %d depth %d, want 0/0", p.pos, p.depth)
		}
		for i, want := range wantValues {
			if got := sequence.Objects[i].Value; got != want {
				t.Fatalf("caller-owned valid root %d changed to %#v, want %d", i, got, want)
			}
		}
	})
}


// FuzzParserHomogeneousArrayLateElementFailureAtomicity exercises failures
// after a variable-length numeric prefix and the corresponding all-valid path.
func FuzzParserHomogeneousArrayLateElementFailureAtomicity(f *testing.F) {
	for _, seed := range [][]byte{
		{0, 0, 1, 2, 3},
		{1, 7, 9, 8, 7, 6, 5, 4, 3},
		{2, 3, 255, 0, 127},
		{3, 5, 11, 22, 33, 44, 55},
		{4, 6, 1, 2, 3, 4, 5, 6},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 18 {
			input = input[:18]
		}
		var selector byte
		if len(input) > 0 {
			selector = input[0]
		}
		prefixCount := 0
		if len(input) > 1 {
			prefixCount = int(input[1] % 9)
		}
		position := lexer.Position{
			Offset: int(selector)*2 + 9,
			Line:   int(selector%7) + 1,
			Column: int(selector%11) + 1,
		}
		values := make([]any, 0, prefixCount+1)
		wantValues := make([]any, 0, prefixCount+1)
		for i := 0; i < prefixCount; i++ {
			var b byte
			if len(input) > 2+i {
				b = input[2+i]
			}
			if b%2 == 0 {
				value := int64(int8(b))*31 + int64(i)
				values = append(values, value)
				wantValues = append(wantValues, value)
			} else {
				value := float64(int8(b))/8 + float64(i)/4
				values = append(values, value)
				wantValues = append(wantValues, value)
			}
		}

		validCase := selector%5 == 4
		wantMessage := ""
		if !validCase {
			var invalid any
			switch selector % 4 {
			case 0:
				invalid = nil
			case 1:
				invalid = "not numeric"
			case 2:
				invalid = true
			case 3:
				invalid = []byte{1, 2, 3}
			}
			values = append(values, invalid)
			wantMessage = "invalid homogeneous number array element"
		}
		original := append([]any(nil), values...)
		p := New([]lexer.Token{
			{Kind: lexer.HomogeneousNumberArray, Value: values, Start: position, End: position},
			{Kind: lexer.EOF},
		})

		if validCase {
			node, err := p.parseObject()
			if err != nil {
				t.Fatalf("valid homogeneous parseObject() error = %v", err)
			}
			if node.Kind != ArrayNode || len(node.Children) != len(wantValues) {
				t.Fatalf("valid homogeneous node = %#v, want %d children", node, len(wantValues))
			}
			for i, want := range wantValues {
				if got := node.Children[i].Token.Value; got != want {
					t.Fatalf("child %d value = %#v, want %#v", i, got, want)
				}
				if node.Children[i].Token.Start != position || node.Children[i].Token.End != position {
					t.Fatalf("child %d span = %+v..%+v, want %+v", i, node.Children[i].Token.Start, node.Children[i].Token.End, position)
				}
			}
			if p.pos != 1 || p.depth != 0 {
				t.Fatalf("valid parser state = pos %d depth %d, want 1/0", p.pos, p.depth)
			}
			return
		}

		node, err := p.parseObject()
		if !reflect.DeepEqual(node, Node{}) {
			t.Fatalf("failed homogeneous node = %#v, want zero Node", node)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok || syntaxErr.Message != wantMessage || syntaxErr.Position != position {
			t.Fatalf("parseObject() error = %#v, want %q at %+v", err, wantMessage, position)
		}
		if p.pos != 0 || p.depth != 0 {
			t.Fatalf("state after failure = pos %d depth %d, want 0/0", p.pos, p.depth)
		}
		if !reflect.DeepEqual(p.tokens[0].Value, original) {
			t.Fatalf("parser snapshot changed after failure: got %#v, want %#v", p.tokens[0].Value, original)
		}
		_, repeatedErr := p.parseObject()
		if repeatedErr == nil || repeatedErr.Error() != err.Error() {
			t.Fatalf("repeated parseObject() error = %v, want stable %v", repeatedErr, err)
		}
		if p.pos != 0 || p.depth != 0 {
			t.Fatalf("state after repeated failure = pos %d depth %d, want 0/0", p.pos, p.depth)
		}
	})
}


// FuzzParserAtomicPayloadLateFailure verifies malformed atomic payloads after
// a valid prefix and retains valid controls for every atomic token contract.
func FuzzParserAtomicPayloadLateFailure(f *testing.F) {
	for _, seed := range [][]byte{
		{0, 0, 0, 1},
		{1, 3, 2, 7, 9},
		{2, 1, 4, 8},
		{3, 2, 6, 5, 4},
		{4, 0, 8, 3},
		{5, 3, 1, 2, 3},
		{6, 2, 9, 7},
		{7, 1, 5, 4},
		{8, 3, 2, 1},
		{9, 2, 7, 6},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 12 {
			input = input[:12]
		}
		var selectors [4]byte
		copy(selectors[:], input)
		kinds := [...]lexer.Kind{
			lexer.Integer, lexer.Real, lexer.Name, lexer.LiteralName,
			lexer.ImmediatelyEvaluatedName, lexer.String, lexer.Boolean,
			lexer.EncodedName, lexer.Null, lexer.Mark,
		}
		kind := kinds[int(selectors[0])%len(kinds)]
		prefixCount := int(selectors[1] % 4)
		validCase := selectors[2]%7 == 6
		position := lexer.Position{
			Offset: int(selectors[3])*3 + 17,
			Line:   int(selectors[3]%9) + 1,
			Column: int(selectors[3]%13) + 1,
		}
		tokens := make([]lexer.Token, 0, prefixCount+2)
		prefixTokens := make([]lexer.Token, 0, prefixCount)
		prefixKinds := [...]lexer.Kind{
			lexer.Integer, lexer.Real, lexer.Name, lexer.LiteralName,
			lexer.ImmediatelyEvaluatedName, lexer.String, lexer.Boolean,
			lexer.EncodedName, lexer.Null, lexer.Mark,
		}
		for i := 0; i < prefixCount; i++ {
			prefixKind := prefixKinds[(int(selectors[1])+i)%len(prefixKinds)]
			var prefixValue any
			switch prefixKind {
			case lexer.Integer:
				prefixValue = int64(i + 11)
			case lexer.Real:
				prefixValue = float64(i) + 0.5
			case lexer.Name, lexer.LiteralName, lexer.ImmediatelyEvaluatedName, lexer.String:
				prefixValue = fmt.Sprintf("prefix%d", i)
			case lexer.Boolean:
				prefixValue = i%2 == 0
			case lexer.EncodedName:
				prefixValue = lexer.EncodedSystemName{Index: uint16(i + 1), Literal: (i+int(selectors[1]))%2 == 0}
			case lexer.Null, lexer.Mark:
				prefixValue = nil
			}
			prefix := lexer.Token{
				Kind: prefixKind, Value: prefixValue,
				Start: lexer.Position{Offset: i * 2, Line: 1, Column: i*2 + 1},
				End: lexer.Position{Offset: i*2 + 1, Line: 1, Column: i*2 + 2},
			}
			prefixTokens = append(prefixTokens, prefix)
			tokens = append(tokens, prefix)
		}

		var payload any
		wantMessage := ""
		if validCase {
			switch kind {
			case lexer.Integer:
				payload = int64(int8(selectors[3]))
			case lexer.Real:
				payload = float64(int8(selectors[3])) / 4
			case lexer.Name, lexer.LiteralName, lexer.ImmediatelyEvaluatedName, lexer.String:
				payload = fmt.Sprintf("value-%d", selectors[3])
			case lexer.Boolean:
				payload = selectors[3]%2 == 0
			case lexer.EncodedName:
				payload = lexer.EncodedSystemName{Index: uint16(selectors[3])}
			case lexer.Null, lexer.Mark:
				payload = nil
			}
		} else {
			switch kind {
			case lexer.Integer:
				payload = "not an integer"
				wantMessage = fmt.Sprintf("invalid integer token payload: %T", payload)
			case lexer.Real:
				payload = int64(7)
				wantMessage = fmt.Sprintf("invalid real token payload: %T", payload)
			case lexer.Name, lexer.LiteralName, lexer.ImmediatelyEvaluatedName, lexer.String:
				payload = []byte("not a string")
				wantMessage = fmt.Sprintf("invalid %s token payload: %T", kind, payload)
			case lexer.Boolean:
				payload = "true"
				wantMessage = fmt.Sprintf("invalid boolean token payload: %T", payload)
			case lexer.EncodedName:
				payload = "system-name"
				wantMessage = fmt.Sprintf("invalid encoded system-name payload: %T", payload)
			case lexer.Null, lexer.Mark:
				payload = false
				wantMessage = fmt.Sprintf("invalid %s token payload: %T", kind, payload)
			}
		}
		tokens = append(tokens,
			lexer.Token{Kind: kind, Value: payload, Start: position, End: position},
			lexer.Token{Kind: lexer.EOF},
		)

		p := New(tokens)
		program, err := p.Parse()
		if validCase {
			if err != nil {
				t.Fatalf("valid %s payload rejected: %v", kind, err)
			}
			if program == nil || len(program.Nodes) != prefixCount+1 {
				t.Fatalf("valid %s program = %#v, want %d nodes", kind, program, prefixCount+1)
			}
			for i, wantToken := range prefixTokens {
				got := program.Nodes[i]
				wantExecutable := wantToken.Kind == lexer.Name
				if wantToken.Kind == lexer.EncodedName {
					wantExecutable = !wantToken.Value.(lexer.EncodedSystemName).Literal
				}
				if got.Kind != AtomNode || got.Token.Kind != wantToken.Kind || got.Token.Value != wantToken.Value {
					t.Fatalf("prefix node %d = %#v, want atom %s with payload %#v", i, got, wantToken.Kind, wantToken.Value)
				}
				if got.Token.Start != wantToken.Start || got.Token.End != wantToken.End {
					t.Fatalf("prefix node %d span = %+v..%+v, want %+v..%+v", i, got.Token.Start, got.Token.End, wantToken.Start, wantToken.End)
				}
				if got.Executable != wantExecutable {
					t.Fatalf("prefix node %d executable = %v, want %v", i, got.Executable, wantExecutable)
				}
			}
			last := program.Nodes[len(program.Nodes)-1]
			if last.Kind != AtomNode || last.Token.Kind != kind || last.Token.Value != payload {
				t.Fatalf("valid final atom = %#v, want %s payload %#v", last, kind, payload)
			}
			wantExecutable := kind == lexer.Name
			if kind == lexer.EncodedName {
				wantExecutable = !payload.(lexer.EncodedSystemName).Literal
			}
			if last.Executable != wantExecutable {
				t.Fatalf("%s executable = %v, want %v", kind, last.Executable, wantExecutable)
			}
			if p.pos != len(tokens) || p.depth != 0 {
				t.Fatalf("valid parser state = pos %d depth %d, want %d/0", p.pos, len(tokens), 0)
			}
			return
		}

		if program != nil {
			t.Fatalf("malformed %s payload returned partial program %#v", kind, program)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok || syntaxErr.Message != wantMessage || syntaxErr.Position != position {
			t.Fatalf("%s error = %#v, want %q at %+v", kind, err, wantMessage, position)
		}
		if p.pos != prefixCount || p.depth != 0 {
			t.Fatalf("state after malformed %s = pos %d depth %d, want %d/0", kind, p.pos, p.depth, prefixCount)
		}
		cachedProgram, cachedErr := p.Parse()
		if cachedProgram != nil || cachedErr != err {
			t.Fatalf("cached parse = (%#v, %p), want (nil, %p)", cachedProgram, cachedErr, err)
		}
		if p.pos != prefixCount || p.depth != 0 {
			t.Fatalf("state after cached failure = pos %d depth %d, want %d/0", p.pos, p.depth, prefixCount)
		}
	})
}


// TestParseCompositeFailureAllowsExplicitCallerSkipAndRecovery verifies
// that a caller can deliberately skip a failed composite after rollback and
// continue parsing a later independent composite with the same Parser.
func TestParseCompositeFailureAllowsExplicitCallerSkipAndRecovery(t *testing.T) {
	openKinds := []lexer.Kind{lexer.ArrayStart, lexer.ProcedureStart, lexer.DictionaryStart}
	closeKinds := []lexer.Kind{lexer.ArrayEnd, lexer.ProcedureEnd, lexer.DictionaryEnd}
	for outerIndex, outerOpen := range openKinds {
		t.Run(outerOpen.String(), func(t *testing.T) {
			outerClose := closeKinds[outerIndex]
			tokens := []lexer.Token{
				{Kind: lexer.Integer, Value: int64(17)}, // completed prefix
				{Kind: outerOpen},
				{Kind: lexer.DictionaryStart},
				{Kind: lexer.Integer, Value: int64(23)},
				{Kind: lexer.ProcedureEnd}, // mismatches the nested dictionary
				{Kind: lexer.DictionaryEnd},
				{Kind: outerClose},
				{Kind: lexer.ArrayStart},
				{Kind: lexer.Integer, Value: int64(91)},
				{Kind: lexer.ArrayEnd},
				{Kind: lexer.EOF},
			}
			p := New(tokens)

			prefix, err := p.parseObject()
			if err != nil || prefix.Kind != AtomNode || prefix.Token.Value != int64(17) || p.pos != 1 {
				t.Fatalf("prefix parse = (%#v, %v), cursor %d; want integer 17 and cursor 1", prefix, err, p.pos)
			}

			failed, err := p.parseObject()
			if err == nil {
				t.Fatal("malformed composite parse error = nil, want mismatched closer")
			}
			if !reflect.DeepEqual(failed, Node{}) {
				t.Fatalf("failed composite node = %#v, want zero Node", failed)
			}
			if p.pos != 1 || p.depth != 0 {
				t.Fatalf("state after failure = cursor %d depth %d, want 1/0", p.pos, p.depth)
			}
			if current, ok := p.current(); !ok || current.Kind != outerOpen {
				t.Fatalf("current token after rollback = %#v, %v; want failed outer opener", current, ok)
			}

			// Recovery is intentionally caller-directed: skip the malformed
			// composite's known token range, then parse the independent array.
			p.pos = 7
			recovered, err := p.parseObject()
			if err != nil {
				t.Fatalf("parseObject() after explicit skip: %v", err)
			}
			if recovered.Kind != ArrayNode || len(recovered.Children) != 1 ||
				recovered.Children[0].Kind != AtomNode || recovered.Children[0].Token.Value != int64(91) {
				t.Fatalf("recovered node = %#v, want array containing integer 91", recovered)
			}
			if p.pos != 10 || p.depth != 0 {
				t.Fatalf("state after recovery = cursor %d depth %d, want 10/0", p.pos, p.depth)
			}
			if current, ok := p.current(); !ok || current.Kind != lexer.EOF {
				t.Fatalf("current token after recovery = %#v, %v; want EOF", current, ok)
			}
		})
	}
}


// TestRepeatedCompositeFailuresDoNotContaminateLaterParsing verifies that
// multiple caller-directed skips, interleaved with successful composites,
// do not leak cursor or depth state into subsequent parses.
func TestRepeatedCompositeFailuresDoNotContaminateLaterParsing(t *testing.T) {
	tokens := []lexer.Token{
		{Kind: lexer.ArrayStart},
		{Kind: lexer.Integer, Value: int64(1)},
		{Kind: lexer.ArrayEnd},
		{Kind: lexer.DictionaryStart},
		{Kind: lexer.ProcedureEnd}, // mismatches dictionary
		{Kind: lexer.DictionaryEnd},
		{Kind: lexer.ProcedureStart},
		{Kind: lexer.Integer, Value: int64(2)},
		{Kind: lexer.ProcedureEnd},
		{Kind: lexer.ArrayStart},
		{Kind: lexer.DictionaryEnd}, // mismatches array
		{Kind: lexer.ArrayEnd},
		{Kind: lexer.DictionaryStart},
		{Kind: lexer.Integer, Value: int64(3)},
		{Kind: lexer.DictionaryEnd},
		{Kind: lexer.EOF},
	}
	p := New(tokens)

	assertSuccess := func(wantKind NodeKind, wantValue any, wantCursor int) {
		t.Helper()
		node, err := p.parseObject()
		if err != nil {
			t.Fatalf("parseObject() at cursor %d: %v", p.pos, err)
		}
		if node.Kind != wantKind {
			t.Fatalf("node kind = %v, want %v", node.Kind, wantKind)
		}
		if wantValue != nil && (len(node.Children) != 1 || node.Children[0].Token.Value != wantValue) {
			t.Fatalf("node children = %#v, want one child with value %#v", node.Children, wantValue)
		}
		if p.pos != wantCursor || p.depth != 0 {
			t.Fatalf("state after success = cursor %d depth %d, want %d/0", p.pos, p.depth, wantCursor)
		}
	}
	assertFailure := func(wantCursor int, wantCloser lexer.Kind) {
		t.Helper()
		node, err := p.parseObject()
		if err == nil {
			t.Fatalf("parseObject() at cursor %d returned node %#v without error", p.pos, node)
		}
		if !reflect.DeepEqual(node, Node{}) {
			t.Fatalf("failed parse returned partial node %#v", node)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("failure error = %T (%v), want *SyntaxError", err, err)
		}
		wantMessage := "mismatched closing delimiter " + wantCloser.String()
		if syntaxErr.Message != wantMessage {
			t.Fatalf("failure message = %q, want %q", syntaxErr.Message, wantMessage)
		}
		if p.pos != wantCursor || p.depth != 0 {
			t.Fatalf("state after failure = cursor %d depth %d, want %d/0", p.pos, p.depth, wantCursor)
		}
		if current, ok := p.current(); !ok || current.Kind != tokens[wantCursor].Kind {
			t.Fatalf("current token after failure = %#v, %v; want opener %v", current, ok, tokens[wantCursor].Kind)
		}
	}

	assertSuccess(ArrayNode, int64(1), 3)
	assertFailure(3, lexer.ProcedureEnd)
	p.pos = 6 // caller skips the malformed dictionary range

	assertSuccess(ProcedureNode, int64(2), 9)
	assertFailure(9, lexer.DictionaryEnd)
	p.pos = 12 // caller skips the malformed array range

	assertSuccess(DictionaryNode, int64(3), 15)
	if current, ok := p.current(); !ok || current.Kind != lexer.EOF {
		t.Fatalf("final current token = %#v, %v; want EOF", current, ok)
	}
}


// TestNestedCompositeErrorPositionIsIndependentOfRollbackCursor ensures
// diagnostics retain the offending token position even when nested parsing
// rolls the cursor back to a non-zero outer composite opener.
func TestNestedCompositeErrorPositionIsIndependentOfRollbackCursor(t *testing.T) {
	outerKinds := []struct {
		name  string
		open  lexer.Kind
		close lexer.Kind
	}{
		{name: "array", open: lexer.ArrayStart, close: lexer.ArrayEnd},
		{name: "procedure", open: lexer.ProcedureStart, close: lexer.ProcedureEnd},
		{name: "dictionary", open: lexer.DictionaryStart, close: lexer.DictionaryEnd},
	}
	errorKinds := []struct {
		name    string
		kind    lexer.Kind
		message string
	}{
		{name: "illegal-token", kind: lexer.Illegal, message: "illegal token"},
		{name: "mismatched-closer", kind: lexer.ProcedureEnd, message: "mismatched closing delimiter ProcedureEnd"},
	}
	prefixPosition := lexer.Position{Offset: 2, Line: 1, Column: 3}
	outerPosition := lexer.Position{Offset: 7, Line: 2, Column: 1}
	innerPosition := lexer.Position{Offset: 11, Line: 2, Column: 5}
	failurePosition := lexer.Position{Offset: 19, Line: 3, Column: 4}

	for _, outer := range outerKinds {
		for _, failure := range errorKinds {
			t.Run(outer.name+"/"+failure.name, func(t *testing.T) {
				tokens := []lexer.Token{
					{Kind: lexer.Integer, Value: int64(5), Start: prefixPosition},
					{Kind: outer.open, Start: outerPosition},
					{Kind: lexer.ArrayStart, Start: innerPosition},
					{Kind: failure.kind, Start: failurePosition},
					{Kind: lexer.ArrayEnd},
					{Kind: outer.close},
					{Kind: lexer.EOF},
				}
				p := New(tokens)
				prefix, err := p.parseObject()
				if err != nil || prefix.Kind != AtomNode || p.pos != 1 {
					t.Fatalf("prefix parse = (%#v, %v), cursor %d; want integer and cursor 1", prefix, err, p.pos)
				}

				node, err := p.parseObject()
				if err == nil {
					t.Fatalf("malformed nested composite returned node %#v without error", node)
				}
				syntaxErr, ok := err.(*SyntaxError)
				if !ok {
					t.Fatalf("error = %T (%v), want *SyntaxError", err, err)
				}
				if syntaxErr.Message != failure.message {
					t.Errorf("error message = %q, want %q", syntaxErr.Message, failure.message)
				}
				if syntaxErr.Position != failurePosition {
					t.Errorf("diagnostic position = %+v, want offending token position %+v", syntaxErr.Position, failurePosition)
				}
				if !reflect.DeepEqual(node, Node{}) {
					t.Errorf("failed parse node = %#v, want zero Node", node)
				}
				if p.pos != 1 || p.depth != 0 {
					t.Errorf("state after rollback = cursor %d depth %d, want 1/0", p.pos, p.depth)
				}
				if current, ok := p.current(); !ok || current.Kind != outer.open {
					t.Errorf("current token after rollback = %#v, %v; want outer opener %v", current, ok, outer.open)
				}
			})
		}
	}
}


// TestCompositeDiagnosticsTrackMixedNewlineSourcePositions checks that
// nested failures and unterminated composites report lexer positions exactly
// across CRLF and LF line endings.
func TestCompositeDiagnosticsTrackMixedNewlineSourcePositions(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		position lexer.Position
		message  string
	}{
		{
			name: "array containing procedure illegal token",
			source: "[1\r\n {2\n @\r\n}]",
			position: lexer.Position{Offset: 9, Line: 3, Column: 2},
			message: "illegal token",
		},
		{
			name: "procedure containing array illegal token",
			source: "{1\r\n [2\n @]}",
			position: lexer.Position{Offset: 9, Line: 3, Column: 2},
			message: "illegal token",
		},
		{
			name: "dictionary containing array illegal token",
			source: "<< /a [1\r\n @] >>",
			position: lexer.Position{Offset: 11, Line: 3, Column: 2},
			message: "illegal token",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := lexer.New([]byte(tt.source)).All()
			if err != nil {
				t.Fatalf("lex source: %v", err)
			}
			var illegal *lexer.Token
			for i := range tokens {
				if tokens[i].Kind == lexer.Illegal {
					illegal = &tokens[i]
					break
				}
			}
			if illegal == nil {
				t.Fatal("lexer produced no Illegal token")
			}
			if illegal.Start != tt.position {
				t.Fatalf("lexer illegal-token position = %+v, want %+v", illegal.Start, tt.position)
			}
			_, err = New(tokens).Parse()
			syntaxErr, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("Parse() error = %T (%v), want *SyntaxError", err, err)
			}
			if syntaxErr.Message != tt.message {
				t.Errorf("error message = %q, want %q", syntaxErr.Message, tt.message)
			}
			if syntaxErr.Position != tt.position {
				t.Errorf("diagnostic position = %+v, want %+v", syntaxErr.Position, tt.position)
			}
		})
	}

	unterminated := []struct {
		name   string
		source string
	}{
		{name: "array", source: "[1\r\n 2\n"},
		{name: "procedure", source: "{1\n 2\r\n"},
		{name: "dictionary", source: "<< /a 1\r\n /b 2\n"},
	}
	for _, tt := range unterminated {
		t.Run("unterminated-"+tt.name, func(t *testing.T) {
			tokens, err := lexer.New([]byte(tt.source)).All()
			if err != nil {
				t.Fatalf("lex source: %v", err)
			}
			want := tokens[len(tokens)-1].Start
			_, err = New(tokens).Parse()
			syntaxErr, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("Parse() error = %T (%v), want *SyntaxError", err, err)
			}
			if syntaxErr.Position != want {
				t.Errorf("unterminated diagnostic position = %+v, want EOF start %+v", syntaxErr.Position, want)
			}
		})
	}
}


// TestNestedDictionaryDiagnosticsPreserveInnerFailureAndOuterEOFPositions
// covers errors discovered while parsing dictionary operands, including
// nested composite failures and an unterminated outer dictionary.
func TestNestedDictionaryDiagnosticsPreserveInnerFailureAndOuterEOFPositions(t *testing.T) {
	positionAt := func(source, marker string) lexer.Position {
		offset := strings.Index(source, marker)
		if offset < 0 {
			t.Fatalf("marker %q not found in source %q", marker, source)
		}
		position := lexer.Position{Offset: offset, Line: 1, Column: 1}
		for i := 0; i < offset; i++ {
			if source[i] == '\r' {
				position.Line++
				position.Column = 1
				if i+1 < offset && source[i+1] == '\n' {
					i++
				}
			} else if source[i] == '\n' {
				position.Line++
				position.Column = 1
			} else {
				position.Column++
			}
		}
		return position
	}

	tests := []struct {
		name   string
		source string
		marker string
		want   string
	}{
		{
			name: "dictionary array operand sees dictionary closer",
			source: "<< /a 1\r\n /b [2\n /c 3 >>",
			marker: ">>",
			want: "mismatched closing delimiter DictionaryEnd",
		},
		{
			name: "dictionary procedure operand sees array closer",
			source: "<< /outer {1\r\n /inner 2 ] >>",
			marker: "]",
			want: "mismatched closing delimiter ArrayEnd",
		},
		{
			name: "nested dictionary operand sees procedure closer",
			source: "<< /outer << /a 1\r\n /b 2 } >>",
			marker: "}",
			want: "mismatched closing delimiter ProcedureEnd",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := lexer.New([]byte(tt.source)).All()
			if err != nil {
				t.Fatalf("lex source: %v", err)
			}
			wantPosition := positionAt(tt.source, tt.marker)
			_, err = New(tokens).Parse()
			syntaxErr, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("Parse() error = %T (%v), want *SyntaxError", err, err)
			}
			if syntaxErr.Message != tt.want {
				t.Errorf("error message = %q, want %q", syntaxErr.Message, tt.want)
			}
			if syntaxErr.Position != wantPosition {
				t.Errorf("error position = %+v, want marker position %+v", syntaxErr.Position, wantPosition)
			}
		})
	}

	t.Run("nested dictionary outer missing closer with EOF", func(t *testing.T) {
		source := "<< /outer << /a 1\r\n /b [2] >>"
		tokens, err := lexer.New([]byte(source)).All()
		if err != nil {
			t.Fatalf("lex source: %v", err)
		}
		want := tokens[len(tokens)-1].Start
		_, err = New(tokens).Parse()
		syntaxErr, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("Parse() error = %T (%v), want *SyntaxError", err, err)
		}
		if syntaxErr.Message != "unterminated dictionary; expected >>" {
			t.Errorf("error message = %q, want unterminated dictionary", syntaxErr.Message)
		}
		if syntaxErr.Position != want {
			t.Errorf("error position = %+v, want EOF start %+v", syntaxErr.Position, want)
		}
	})

	t.Run("nested dictionary outer missing EOF token", func(t *testing.T) {
		source := "<< /outer << /a 1\r\n /b [2] >>"
		tokens, err := lexer.New([]byte(source)).All()
		if err != nil {
			t.Fatalf("lex source: %v", err)
		}
		tokens = tokens[:len(tokens)-1]
		want := tokens[len(tokens)-1].End
		_, err = New(tokens).Parse()
		syntaxErr, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("Parse() error = %T (%v), want *SyntaxError", err, err)
		}
		if syntaxErr.Message != "unterminated dictionary; expected >>" {
			t.Errorf("error message = %q, want unterminated dictionary", syntaxErr.Message)
		}
		if syntaxErr.Position != want {
			t.Errorf("error position = %+v, want final token end %+v", syntaxErr.Position, want)
		}
	})
}


// TestDeepDictionaryNestingPreservesStructureAndRecoversAfterFailure verifies
// deeply interleaved dictionary composites, exact nested diagnostics, rollback
// to a non-zero entry cursor, and caller-directed recovery.
func TestDeepDictionaryNestingPreservesStructureAndRecoversAfterFailure(t *testing.T) {
	t.Run("successful interleaved composites retain structure and following object", func(t *testing.T) {
		source := "17\r\n<< /a [1\n{2\r\n<< /deep 3 >>\n} ] /b << /c [4] >> >>\n99"
		tokens, err := lexer.New([]byte(source)).All()
		if err != nil {
			t.Fatalf("lex source: %v", err)
		}
		p := New(tokens)
		prefix, err := p.parseObject()
		if err != nil || prefix.Kind != AtomNode || prefix.Token.Value != int64(17) {
			t.Fatalf("prefix = (%#v, %v), want integer 17", prefix, err)
		}
		dictionary, err := p.parseObject()
		if err != nil {
			t.Fatalf("parse nested dictionary: %v", err)
		}
		if dictionary.Kind != DictionaryNode || len(dictionary.Children) != 4 {
			t.Fatalf("dictionary structure = %#v, want four ordered operands", dictionary)
		}
		if dictionary.Children[1].Kind != ArrayNode ||
			dictionary.Children[1].Children[1].Kind != ProcedureNode ||
			dictionary.Children[1].Children[1].Children[1].Kind != DictionaryNode {
			t.Fatalf("deeply nested operand kinds are incorrect: %#v", dictionary.Children[1])
		}
		if dictionary.Children[3].Kind != DictionaryNode ||
			len(dictionary.Children[3].Children) != 2 ||
			dictionary.Children[3].Children[1].Kind != ArrayNode {
			t.Fatalf("second nested dictionary structure is incorrect: %#v", dictionary.Children[3])
		}
		following, err := p.parseObject()
		if err != nil || following.Kind != AtomNode || following.Token.Value != int64(99) {
			t.Fatalf("following object = (%#v, %v), want integer 99", following, err)
		}
		if p.depth != 0 || p.pos != len(tokens)-1 {
			t.Fatalf("final parser state = cursor %d depth %d, want %d/0", p.pos, p.depth, len(tokens)-1)
		}
	})

	t.Run("deep nested mismatch reports source and rolls back for recovery", func(t *testing.T) {
		source := "17\r\n<< /a [1\n{2\r\n<< /deep 3 ] >> } ] >>\n99"
		tokens, err := lexer.New([]byte(source)).All()
		if err != nil {
			t.Fatalf("lex source: %v", err)
		}
		p := New(tokens)
		if _, err := p.parseObject(); err != nil {
			t.Fatalf("parse prefix: %v", err)
		}
		entry := p.pos
		_, err = p.parseObject()
		syntaxErr, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("nested parse error = %T (%v), want *SyntaxError", err, err)
		}
		offset := strings.Index(source, "]")
		wantPosition := lexer.Position{Offset: offset, Line: 1, Column: 1}
		for i := 0; i < offset; i++ {
			switch source[i] {
			case '\r':
				wantPosition.Line++
				wantPosition.Column = 1
				if i+1 < offset && source[i+1] == '\n' {
					i++
				}
			case '\n':
				wantPosition.Line++
				wantPosition.Column = 1
			default:
				wantPosition.Column++
			}
		}
		if syntaxErr.Message != "mismatched closing delimiter ArrayEnd" {
			t.Errorf("error message = %q, want mismatched ArrayEnd", syntaxErr.Message)
		}
		if syntaxErr.Position != wantPosition {
			t.Errorf("error position = %+v, want offending closer %+v", syntaxErr.Position, wantPosition)
		}
		if p.pos != entry || p.depth != 0 {
			t.Fatalf("state after failure = cursor %d depth %d, want %d/0", p.pos, p.depth, entry)
		}
		if current, ok := p.current(); !ok || current.Kind != lexer.DictionaryStart {
			t.Fatalf("current token after rollback = %#v, %v; want outer DictionaryStart", current, ok)
		}

		// Skip the malformed dictionary range explicitly and prove the parser
		// can continue with an independent top-level object.
		for p.pos < len(tokens) {
			if tokens[p.pos].Kind == lexer.Integer && tokens[p.pos].Value == int64(99) {
				break
			}
			p.pos++
		}
		recovered, err := p.parseObject()
		if err != nil || recovered.Kind != AtomNode || recovered.Token.Value != int64(99) {
			t.Fatalf("parse after caller skip = (%#v, %v), want integer 99", recovered, err)
		}
		if p.depth != 0 {
			t.Fatalf("depth after recovery = %d, want 0", p.depth)
		}
	})
}


// TestNestedDelimiterOwnershipAcrossCompositeLevels verifies each enclosing
// composite reports a closer that belongs to a different active level.
func TestNestedDelimiterOwnershipAcrossCompositeLevels(t *testing.T) {
	positionAt := func(source string, offset int) lexer.Position {
		position := lexer.Position{Offset: offset, Line: 1, Column: 1}
		for i := 0; i < offset; i++ {
			switch source[i] {
			case '\r':
				position.Line++
				position.Column = 1
				if i+1 < offset && source[i+1] == '\n' {
					i++
				}
			case '\n':
				position.Line++
				position.Column = 1
			default:
				position.Column++
			}
		}
		return position
	}
	tests := []struct {
		name       string
		source     string
		badCloser  byte
		last       bool
		want       string
	}{
		{
			name: "innermost dictionary receives array closer",
			source: "<< /a [\r\n { << /x 1 ] >> } ] >>",
			badCloser: ']',
			want: "mismatched closing delimiter ArrayEnd",
		},
		{
			name: "procedure receives array closer after dictionary closes",
			source: "<< /a [\r\n { << /x 1 >> ] } ] >>",
			badCloser: ']',
			want: "mismatched closing delimiter ArrayEnd",
		},
		{
			name: "array receives procedure closer after procedure closes",
			source: "<< /a [\r\n { << /x 1 >> } } ] >>",
			badCloser: '}',
			last: true,
			want: "mismatched closing delimiter ProcedureEnd",
		},
		{
			name: "outer dictionary receives array closer after array closes",
			source: "<< /a [\r\n { << /x 1 >> } ] ] >>",
			badCloser: ']',
			last: true,
			want: "mismatched closing delimiter ArrayEnd",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := lexer.New([]byte(tt.source)).All()
			if err != nil {
				t.Fatalf("lex source: %v", err)
			}
			offset := strings.IndexByte(tt.source, tt.badCloser)
			if tt.last {
				offset = strings.LastIndexByte(tt.source, tt.badCloser)
			}
			if offset < 0 {
				t.Fatalf("closer %q not found in source", tt.badCloser)
			}
			wantPosition := positionAt(tt.source, offset)
			p := New(tokens)
			node, err := p.Parse()
			if err == nil {
				t.Fatalf("Parse() returned program %#v, want delimiter mismatch", node)
			}
			syntaxErr, ok := err.(*SyntaxError)
			if !ok {
				t.Fatalf("Parse() error = %T (%v), want *SyntaxError", err, err)
			}
			if syntaxErr.Message != tt.want {
				t.Errorf("error message = %q, want %q", syntaxErr.Message, tt.want)
			}
			if syntaxErr.Position != wantPosition {
				t.Errorf("error position = %+v, want offending closer %+v", syntaxErr.Position, wantPosition)
			}
		})
	}
}

// TestRepeatedDeepDictionaryFailureKeepsRollbackStateStable verifies retries
// of the same deeply nested malformed dictionary produce stable diagnostics,
// then permit caller-directed recovery to a following top-level object.
func TestRepeatedDeepDictionaryFailureKeepsRollbackStateStable(t *testing.T) {
	source := "17\r\n<< /a [\n { << /x 1 >> ] } ] >>\r\n77"
	tokens, err := lexer.New([]byte(source)).All()
	if err != nil {
		t.Fatalf("lex source: %v", err)
	}
	p := New(tokens)
	if prefix, err := p.parseObject(); err != nil || prefix.Kind != AtomNode || prefix.Token.Value != int64(17) {
		t.Fatalf("prefix = (%#v, %v), want integer 17", prefix, err)
	}
	entry := p.pos
	var first lexer.Position
	for attempt := 1; attempt <= 3; attempt++ {
		node, parseErr := p.parseObject()
		if parseErr == nil {
			t.Fatalf("attempt %d returned node %#v without error", attempt, node)
		}
		syntaxErr, ok := parseErr.(*SyntaxError)
		if !ok {
			t.Fatalf("attempt %d error = %T (%v), want *SyntaxError", attempt, parseErr, parseErr)
		}
		if syntaxErr.Message != "mismatched closing delimiter ArrayEnd" {
			t.Fatalf("attempt %d message = %q, want mismatched ArrayEnd", attempt, syntaxErr.Message)
		}
		if attempt == 1 {
			first = syntaxErr.Position
		} else if syntaxErr.Position != first {
			t.Errorf("attempt %d position = %+v, first attempt %+v", attempt, syntaxErr.Position, first)
		}
		if p.pos != entry || p.depth != 0 {
			t.Fatalf("attempt %d state = cursor %d depth %d, want %d/0", attempt, p.pos, p.depth, entry)
		}
	}
	for p.pos < len(tokens) && !(tokens[p.pos].Kind == lexer.Integer && tokens[p.pos].Value == int64(77)) {
		p.pos++
	}
	recovered, err := p.parseObject()
	if err != nil || recovered.Kind != AtomNode || recovered.Token.Value != int64(77) {
		t.Fatalf("recovery parse = (%#v, %v), want integer 77", recovered, err)
	}
	if p.depth != 0 {
		t.Fatalf("depth after recovery = %d, want 0", p.depth)
	}
}


// TestValidNestedCompositeClosureOrdersPreserveTopLevelCursor verifies several
// legal interleavings of Dictionary, Array, and Procedure delimiters and checks
// that parsing stops at the exact following top-level object and EOF boundary.
func TestValidNestedCompositeClosureOrdersPreserveTopLevelCursor(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{
			name: "dictionary array procedure dictionary",
			source: "7\r\n<< /a [ { << /x 1 >> } ] >>\n42",
		},
		{
			name: "dictionary procedure array dictionary",
			source: "7\n<< /a { [ << /x 1 >> ] } >>\r\n42",
		},
		{
			name: "dictionary nested dictionary array procedure",
			source: "7\r\n<< /a << /b [ { 1 } ] >> >>\n42",
		},
		{
			name: "alternating nested composites",
			source: "7\n<< /a [ << /b { [ 1 ] } >> ] >>\r\n42",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := lexer.New([]byte(tt.source)).All()
			if err != nil {
				t.Fatalf("lex source: %v", err)
			}
			p := New(tokens)
			prefix, err := p.parseObject()
			if err != nil || prefix.Kind != AtomNode || prefix.Token.Value != int64(7) {
				t.Fatalf("prefix = (%#v, %v), want integer 7", prefix, err)
			}
			composite, err := p.parseObject()
			if err != nil {
				t.Fatalf("parse composite: %v", err)
			}
			if composite.Kind != DictionaryNode {
				t.Fatalf("composite kind = %v, want DictionaryNode", composite.Kind)
			}
			if len(composite.Children) != 2 {
				t.Fatalf("dictionary has %d operands, want 2: %#v", len(composite.Children), composite.Children)
			}
			following, err := p.parseObject()
			if err != nil || following.Kind != AtomNode || following.Token.Value != int64(42) {
				t.Fatalf("following object = (%#v, %v), want integer 42", following, err)
			}
			if p.pos != len(tokens)-1 {
				t.Fatalf("cursor after final object = %d, want EOF index %d", p.pos, len(tokens)-1)
			}
			if eof, ok := p.current(); !ok || eof.Kind != lexer.EOF {
				t.Fatalf("current token = %#v, %v; want EOF", eof, ok)
			}
			if p.depth != 0 {
				t.Fatalf("depth after successful sequence = %d, want 0", p.depth)
			}
		})
	}
}

// TestNestedCompositeEOFAfterClosedChildrenReportsOuterBoundary verifies that
// fully closed inner composites do not hide a missing outer Dictionary closer.
func TestNestedCompositeEOFAfterClosedChildrenReportsOuterBoundary(t *testing.T) {
	source := "5\r\n<< /a [ { << /x 1 >> } ]"
	tokens, err := lexer.New([]byte(source)).All()
	if err != nil {
		t.Fatalf("lex source: %v", err)
	}
	p := New(tokens)
	if prefix, err := p.parseObject(); err != nil || prefix.Kind != AtomNode || prefix.Token.Value != int64(5) {
		t.Fatalf("prefix = (%#v, %v), want integer 5", prefix, err)
	}
	entry := p.pos
	wantPosition := tokens[len(tokens)-1].Start
	for attempt := 1; attempt <= 2; attempt++ {
		node, parseErr := p.parseObject()
		if node.Kind != 0 {
			t.Errorf("attempt %d returned partial node %#v, want zero node", attempt, node)
		}
		syntaxErr, ok := parseErr.(*SyntaxError)
		if !ok {
			t.Fatalf("attempt %d error = %T (%v), want *SyntaxError", attempt, parseErr, parseErr)
		}
		if syntaxErr.Message != "unterminated dictionary; expected >>" {
			t.Errorf("attempt %d message = %q, want unterminated dictionary", attempt, syntaxErr.Message)
		}
		if syntaxErr.Position != wantPosition {
			t.Errorf("attempt %d position = %+v, want EOF %+v", attempt, syntaxErr.Position, wantPosition)
		}
		if p.pos != entry || p.depth != 0 {
			t.Fatalf("attempt %d state = cursor %d depth %d, want %d/0", attempt, p.pos, p.depth, entry)
		}
	}
}


// TestValidMixedCompositeRootsPreserveRecursiveASTShape verifies that valid
// nested Array and Procedure roots retain their recursive child structure and
// source order when different composite kinds are interleaved.
func TestValidMixedCompositeRootsPreserveRecursiveASTShape(t *testing.T) {
	tests := []struct {
		name          string
		source        string
		rootKind      NodeKind
		firstKind     NodeKind
		secondKind    NodeKind
		procedureRoot bool
	}{
		{
			name:       "array root with dictionary procedure and nested array",
			source:     "[ << /a { 1 } >> [ 2 ] ]",
			rootKind:   ArrayNode,
			firstKind:  DictionaryNode,
			secondKind: ArrayNode,
		},
		{
			name:          "procedure root with array and dictionary branches",
			source:        "{ [ << /a 1 >> ] << /b [ 2 ] >> }",
			rootKind:      ProcedureNode,
			firstKind:     ArrayNode,
			secondKind:    DictionaryNode,
			procedureRoot: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := lexer.New([]byte(tt.source)).All()
			if err != nil {
				t.Fatalf("lex source: %v", err)
			}
			program, err := New(tokens).Parse()
			if err != nil {
				t.Fatalf("Parse() error = %v", err)
			}
			if program == nil || len(program.Nodes) != 1 {
				t.Fatalf("program = %#v, want exactly one root node", program)
			}
			root := program.Nodes[0]
			if root.Kind != tt.rootKind {
				t.Fatalf("root kind = %v, want %v", root.Kind, tt.rootKind)
			}
			if root.Executable != tt.procedureRoot {
				t.Errorf("root Executable = %v, want %v", root.Executable, tt.procedureRoot)
			}
			if len(root.Children) != 2 {
				t.Fatalf("root has %d children, want 2: %#v", len(root.Children), root.Children)
			}
			if root.Children[0].Kind != tt.firstKind || root.Children[1].Kind != tt.secondKind {
				t.Fatalf("root child kinds = (%v, %v), want (%v, %v)",
					root.Children[0].Kind, root.Children[1].Kind, tt.firstKind, tt.secondKind)
			}

			switch tt.rootKind {
			case ArrayNode:
				dictionary := root.Children[0]
				if len(dictionary.Children) != 2 ||
					dictionary.Children[0].Kind != AtomNode ||
					dictionary.Children[1].Kind != ProcedureNode {
					t.Fatalf("dictionary branch shape = %#v, want name/procedure pair", dictionary.Children)
				}
				procedure := dictionary.Children[1]
				if len(procedure.Children) != 1 ||
					procedure.Children[0].Kind != AtomNode ||
					procedure.Children[0].Token.Value != int64(1) {
					t.Errorf("nested procedure children = %#v, want integer 1", procedure.Children)
				}
				nestedArray := root.Children[1]
				if len(nestedArray.Children) != 1 ||
					nestedArray.Children[0].Kind != AtomNode ||
					nestedArray.Children[0].Token.Value != int64(2) {
					t.Errorf("nested array children = %#v, want integer 2", nestedArray.Children)
				}
			case ProcedureNode:
				array := root.Children[0]
				if len(array.Children) != 1 || array.Children[0].Kind != DictionaryNode {
					t.Fatalf("array branch shape = %#v, want one dictionary", array.Children)
				}
				firstDictionary := array.Children[0]
				if len(firstDictionary.Children) != 2 ||
					firstDictionary.Children[0].Kind != AtomNode ||
					firstDictionary.Children[1].Kind != AtomNode ||
					firstDictionary.Children[1].Token.Value != int64(1) {
					t.Fatalf("first dictionary children = %#v, want name/integer pair", firstDictionary.Children)
				}
				secondDictionary := root.Children[1]
				if len(secondDictionary.Children) != 2 ||
					secondDictionary.Children[0].Kind != AtomNode ||
					secondDictionary.Children[1].Kind != ArrayNode {
					t.Fatalf("second dictionary shape = %#v, want name/array pair", secondDictionary.Children)
				}
				nestedArray := secondDictionary.Children[1]
				if len(nestedArray.Children) != 1 ||
					nestedArray.Children[0].Kind != AtomNode ||
					nestedArray.Children[0].Token.Value != int64(2) {
					t.Errorf("nested array children = %#v, want integer 2", nestedArray.Children)
				}
			}

			if root.Token.Start.Offset >= root.Token.End.Offset {
				t.Errorf("root source span = [%d,%d), want non-empty span",
					root.Token.Start.Offset, root.Token.End.Offset)
			}
		})
	}
}


// TestParseMixedCompositeOpeningTokensMatchLexerSourcePositions verifies that
// every ASCII composite node retains the exact lexer token for its own opener,
// even when nested composites and mixed newline conventions are interleaved.
func TestParseMixedCompositeOpeningTokensMatchLexerSourcePositions(t *testing.T) {
	source := "11\r\n[ /array {\n << /dictionary [ (value) ] >>\r\n} ]\n<< /tail { 22 } >>"
	tokens, err := lexer.New([]byte(source)).All()
	if err != nil {
		t.Fatalf("lex source: %v", err)
	}
	program, err := New(tokens).Parse()
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}

	openers := make(map[int]lexer.Token)
	for _, token := range tokens {
		switch token.Kind {
		case lexer.ArrayStart, lexer.ProcedureStart, lexer.DictionaryStart:
			openers[token.Start.Offset] = token
		}
	}
	var visit func(Node, string)
	visit = func(node Node, path string) {
		t.Helper()
		if node.Kind == AtomNode {
			return
		}
		if node.Kind != ArrayNode && node.Kind != ProcedureNode && node.Kind != DictionaryNode {
			t.Fatalf("%s has unexpected node kind %v", path, node.Kind)
		}
		want, ok := openers[node.Token.Start.Offset]
		if !ok {
			t.Fatalf("%s opener at offset %d is absent from lexer stream", path, node.Token.Start.Offset)
		}
		if !reflect.DeepEqual(node.Token, want) {
			t.Errorf("%s opening token = %#v, want exact lexer token %#v", path, node.Token, want)
		}
		if node.Token.End.Offset > len(source) ||
			source[node.Token.Start.Offset:node.Token.End.Offset] != node.Token.Text {
			t.Errorf("%s opener source slice does not match token text %q", path, node.Token.Text)
		}
		for i, child := range node.Children {
			visit(child, fmt.Sprintf("%s/%d", path, i))
		}
	}

	if len(program.Nodes) != 3 {
		t.Fatalf("top-level node count = %d, want 3", len(program.Nodes))
	}
	for i, node := range program.Nodes {
		visit(node, fmt.Sprintf("root[%d]", i))
	}
	if got := len(openers); got != 6 {
		t.Errorf("lexer composite opener count = %d, want 6", got)
	}
}


// TestParseUnexpectedTopLevelClosingDelimiters checks that every PostScript
// composite closer is rejected at top level without consuming the offending
// token or leaking composite parser depth.
func TestParseUnexpectedTopLevelClosingDelimiters(t *testing.T) {
	tests := []struct {
		name      string
		source    string
		kind      lexer.Kind
		wantError string
	}{
		{
			name:      "array closer",
			source:    "17\r\n]",
			kind:      lexer.ArrayEnd,
			wantError: "unexpected closing delimiter ArrayEnd",
		},
		{
			name:      "procedure closer",
			source:    "17\n}",
			kind:      lexer.ProcedureEnd,
			wantError: "unexpected closing delimiter ProcedureEnd",
		},
		{
			name:      "dictionary closer",
			source:    "17\r\n>>",
			kind:      lexer.DictionaryEnd,
			wantError: "unexpected closing delimiter DictionaryEnd",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := lexer.New([]byte(tt.source)).All()
			if err != nil {
				t.Fatalf("lex source: %v", err)
			}
			closingIndex := -1
			for i, token := range tokens {
				if token.Kind == tt.kind {
					closingIndex = i
					break
				}
			}
			if closingIndex < 0 {
				t.Fatalf("lexer output does not contain %v: %#v", tt.kind, tokens)
			}
			wantPosition := tokens[closingIndex].Start
			p := New(tokens)
			program, parseErr := p.Parse()
			if program != nil {
				t.Errorf("Parse() returned partial program %#v, want nil", program)
			}
			syntaxErr, ok := parseErr.(*SyntaxError)
			if !ok {
				t.Fatalf("Parse() error = %T (%v), want *SyntaxError", parseErr, parseErr)
			}
			if syntaxErr.Message != tt.wantError {
				t.Errorf("error message = %q, want %q", syntaxErr.Message, tt.wantError)
			}
			if syntaxErr.Position != wantPosition {
				t.Errorf("error position = %+v, want closing-token start %+v", syntaxErr.Position, wantPosition)
			}
			if p.pos != closingIndex {
				t.Errorf("parser cursor = %d, want offending delimiter index %d", p.pos, closingIndex)
			}
			if current, ok := p.current(); !ok || current.Kind != tt.kind {
				t.Errorf("current token = %#v, %v; want unconsumed %v", current, ok, tt.kind)
			}
			if p.depth != 0 {
				t.Errorf("parser composite depth = %d, want 0", p.depth)
			}
			cachedProgram, cachedErr := p.Parse()
			if cachedProgram != nil || cachedErr != parseErr {
				t.Errorf("repeated Parse() = (%#v, %v), want nil and identical cached error %p", cachedProgram, cachedErr, parseErr)
			}
			if p.pos != closingIndex || p.depth != 0 {
				t.Errorf("repeated Parse() changed parser state to cursor %d depth %d", p.pos, p.depth)
			}
		})
	}
}


// TestParseUnterminatedCompositeKindsReportTheirOwnBoundary verifies EOF
// diagnostics for each composite parser after it has consumed a valid child.
func TestParseUnterminatedCompositeKindsReportTheirOwnBoundary(t *testing.T) {
	tests := []struct {
		name        string
		source      string
		wantMessage string
	}{
		{
			name:        "array",
			source:      "[ 17",
			wantMessage: "unterminated composite; expected ArrayEnd",
		},
		{
			name:        "procedure",
			source:      "{ 17",
			wantMessage: "unterminated composite; expected ProcedureEnd",
		},
		{
			name:        "dictionary",
			source:      "<< /key 17",
			wantMessage: "unterminated dictionary; expected >>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokensWithEOF, err := lexer.New([]byte(tt.source)).All()
			if err != nil {
				t.Fatalf("lex source: %v", err)
			}
			if len(tokensWithEOF) < 2 || tokensWithEOF[len(tokensWithEOF)-1].Kind != lexer.EOF {
				t.Fatalf("lexer output does not end with EOF: %#v", tokensWithEOF)
			}
			eof := tokensWithEOF[len(tokensWithEOF)-1]
			cases := []struct {
				name   string
				tokens []lexer.Token
				want   lexer.Position
			}{
				{name: "explicit EOF", tokens: tokensWithEOF, want: eof.Start},
				{name: "missing EOF", tokens: tokensWithEOF[:len(tokensWithEOF)-1], want: tokensWithEOF[len(tokensWithEOF)-2].End},
			}

			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					p := New(tc.tokens)
					program, firstErr := p.Parse()
					if program != nil {
						t.Fatalf("Parse() program = %#v, want nil", program)
					}
					syntaxErr, ok := firstErr.(*SyntaxError)
					if !ok {
						t.Fatalf("Parse() error = %T (%v), want *SyntaxError", firstErr, firstErr)
					}
					if syntaxErr.Message != tt.wantMessage {
						t.Errorf("error message = %q, want %q", syntaxErr.Message, tt.wantMessage)
					}
					if syntaxErr.Position != tc.want {
						t.Errorf("error position = %+v, want composite boundary %+v", syntaxErr.Position, tc.want)
					}
					if p.pos != 0 || p.depth != 0 {
						t.Errorf("state after EOF failure = cursor %d depth %d, want 0/0", p.pos, p.depth)
					}
					secondProgram, secondErr := p.Parse()
					if secondProgram != nil || secondErr != firstErr {
						t.Errorf("repeated Parse() = (%#v, %v), want nil and cached error %p", secondProgram, secondErr, firstErr)
					}
					if p.pos != 0 || p.depth != 0 {
						t.Errorf("state after cached EOF failure = cursor %d depth %d, want 0/0", p.pos, p.depth)
					}
				})
			}
		})
	}
}


// TestParseDiscardsPartialProgramAfterCompositePrefixFailure verifies that
// successfully built composite roots are not exposed when a later top-level
// token makes the complete Program invalid.

// BenchmarkNewTokenSnapshot provides allocation and throughput baselines for
// the three payload shapes that dominate Parser snapshot construction.
func BenchmarkNewTokenSnapshot(b *testing.B) {
	b.Run("scalar-1024", func(b *testing.B) {
		tokens := make([]lexer.Token, 1024)
		for i := range tokens {
			tokens[i] = lexer.Token{Kind: lexer.Integer, Value: int64(i)}
		}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = New(tokens)
		}
	})

	b.Run("overlapping-any-slice-views", func(b *testing.B) {
		backing := make([]any, 64)
		for i := range backing {
			backing[i] = []byte{byte(i), byte(i >> 1), byte(i >> 2)}
		}
		tokens := make([]lexer.Token, len(backing))
		for i := range backing {
			// Each token exposes a suffix view into the same backing array.
			tokens[i] = lexer.Token{Kind: lexer.ArrayStart, Value: backing[i : i+1]}
		}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = New(tokens)
		}
	})

	b.Run("shared-binary-object-sequence", func(b *testing.B) {
		sequence := &lexer.BinaryObjectSequence{
			TokenType: 128, TopLevelCount: 128, TotalSize: 128,
			Objects: make([]lexer.BinaryObject, 128),
		}
		for i := range sequence.Objects {
			sequence.Objects[i] = lexer.BinaryObject{
				Type: 2, Length: 3, Value: []byte{byte(i), byte(i >> 1), byte(i >> 2)},
			}
		}
		tokens := make([]lexer.Token, 64)
		for i := range tokens {
			tokens[i] = lexer.Token{Kind: lexer.ArrayStart, Value: sequence}
		}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = New(tokens)
		}
	})
	b.Run("reverse-order-disjoint-byte-slices-512", func(b *testing.B) {
		tokens := make([]lexer.Token, 512)
		for i := range tokens {
			payload := []byte{byte(i), byte(i >> 1), byte(i >> 2), byte(i >> 3)}
			tokens[len(tokens)-1-i] = lexer.Token{Kind: lexer.String, Value: payload}
		}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = New(tokens)
		}
	})

	b.Run("overlapping-any-slice-suffix-views-512", func(b *testing.B) {
		backing := make([]any, 512)
		for i := range backing {
			backing[i] = int64(i)
		}
		tokens := make([]lexer.Token, len(backing))
		for i := range backing {
			tokens[i] = lexer.Token{Kind: lexer.ArrayStart, Value: backing[i : i+1]}
		}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = New(tokens)
		}
	})
	b.Run("overlapping-any-slice-suffix-views-2048", func(b *testing.B) {
		backing := make([]any, 2048)
		for i := range backing {
			backing[i] = int64(i)
		}
		tokens := make([]lexer.Token, len(backing))
		for i := range backing {
			tokens[i] = lexer.Token{Kind: lexer.ArrayStart, Value: backing[i : i+1]}
		}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = New(tokens)
		}
	})

	for _, size := range []int{512, 2048} {
		b.Run(fmt.Sprintf("overlapping-any-two-element-windows-%d", size), func(b *testing.B) {
			backing := make([]any, size+1)
			for i := range backing {
				backing[i] = int64(i)
			}
			tokens := make([]lexer.Token, size)
			for i := range tokens {
				// Full-slice expressions cap each view at two elements.
				// Adjacent views overlap by one element and extend the union
				// one element at a time.
				tokens[i] = lexer.Token{Kind: lexer.ArrayStart, Value: backing[i : i+2 : i+2]}
			}
			b.ReportAllocs()
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				_ = New(tokens)
			}
		})
	}

	b.Run("many-disjoint-byte-slices", func(b *testing.B) {
		tokens := make([]lexer.Token, 512)
		for i := range tokens {
			payload := []byte{byte(i), byte(i >> 1), byte(i >> 2), byte(i >> 3)}
			tokens[i] = lexer.Token{Kind: lexer.String, Value: payload}
		}
		b.ReportAllocs()
		b.ResetTimer()
		for i := 0; i < b.N; i++ {
			_ = New(tokens)
		}
	})

}

func TestParseDiscardsPartialProgramAfterCompositePrefixFailure(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "array prefix", source: "[1 2] @"},
		{name: "procedure prefix", source: "{ 1 2 } @"},
		{name: "dictionary prefix", source: "<< /key [1] >> @"},
		{name: "mixed composite prefix", source: "[{<< /key 1 >>}] 23 @"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := lexer.New([]byte(tt.source)).All()
			if err != nil {
				t.Fatalf("lex source: %v", err)
			}
			failureIndex := -1
			for i, tok := range tokens {
				if tok.Kind == lexer.Illegal {
					failureIndex = i
					break
				}
			}
			if failureIndex < 1 {
				t.Fatalf("fixture %q has no Illegal token after a valid prefix: %#v", tt.source, tokens)
			}

			p := New(tokens)
			firstProgram, firstErr := p.Parse()
			if firstProgram != nil {
				t.Fatalf("Parse() returned partial Program with %d nodes, want nil", len(firstProgram.Nodes))
			}
			syntaxErr, ok := firstErr.(*SyntaxError)
			if !ok {
				t.Fatalf("Parse() error = %T (%v), want *SyntaxError", firstErr, firstErr)
			}
			if syntaxErr.Message != "illegal token" {
				t.Errorf("error message = %q, want illegal token", syntaxErr.Message)
			}
			if syntaxErr.Position != tokens[failureIndex].Start {
				t.Errorf("error position = %+v, want failing token start %+v", syntaxErr.Position, tokens[failureIndex].Start)
			}
			if p.pos != failureIndex {
				t.Errorf("cursor after failure = %d, want failing token index %d", p.pos, failureIndex)
			}
			if p.depth != 0 {
				t.Errorf("depth after failure = %d, want 0", p.depth)
			}

			secondProgram, secondErr := p.Parse()
			if secondProgram != nil {
				t.Errorf("repeated Parse() returned partial Program %#v, want nil", secondProgram)
			}
			if secondErr != firstErr {
				t.Errorf("repeated Parse() error = %v, want cached error %v", secondErr, firstErr)
			}
			if p.pos != failureIndex || p.depth != 0 {
				t.Errorf("state after cached failure = cursor %d depth %d, want %d/0", p.pos, p.depth, failureIndex)
			}
		})
	}
}


// FuzzParserManyRootFailureAtomicity verifies that any number of completed
// top-level composite roots remain isolated from a later malformed composite.
func FuzzParserManyRootFailureAtomicity(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{0, 0, 1, 2, 0},
		{5, 2, 1, 0, 2, 1, 3, 0},
		{255, 255, 255, 255, 255, 255, 255, 255},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 32 {
			input = input[:32]
		}
		if len(input) == 0 {
			input = []byte{0}
		}

		openKinds := [...]lexer.Kind{lexer.ArrayStart, lexer.ProcedureStart, lexer.DictionaryStart}
		closeKinds := [...]lexer.Kind{lexer.ArrayEnd, lexer.ProcedureEnd, lexer.DictionaryEnd}
		position := func(index int) lexer.Position {
			return lexer.Position{Offset: index * 3, Line: 1, Column: index*3 + 1}
		}
		token := func(kind lexer.Kind, index int, value any) lexer.Token {
			return lexer.Token{
				Kind: kind, Text: fmt.Sprint(value), Value: value,
				Start: position(index),
				End: lexer.Position{Offset: index*3 + 2, Line: 1, Column: index*3 + 3},
			}
		}

		rootCount := 1 + int(input[0]%6)
		tokens := make([]lexer.Token, 0, rootCount*4+5)
		for root := 0; root < rootCount; root++ {
			kind := int(input[(root+1)%len(input)] % 3)
			tokens = append(tokens, token(openKinds[kind], len(tokens), nil))
			if kind == 2 {
				tokens = append(tokens,
					token(lexer.LiteralName, len(tokens), fmt.Sprintf("key_%d", root)),
					token(lexer.Integer, len(tokens), int64(root+1)),
				)
			} else {
				tokens = append(tokens, token(lexer.Integer, len(tokens), int64(root+1)))
			}
			tokens = append(tokens, token(closeKinds[kind], len(tokens), nil))
		}

		failedKind := int(input[len(input)-1] % 3)
		failureStart := len(tokens)
		tokens = append(tokens, token(openKinds[failedKind], len(tokens), nil))
		tokens = append(tokens, token(lexer.Integer, len(tokens), int64(900)))
		failureMode := input[0] % 4
		wantMessage := ""
		wantPosition := position(len(tokens))
		switch failureMode {
		case 0:
			tokens = append(tokens, token(lexer.Illegal, len(tokens), "@"))
			wantMessage = "illegal token"
			wantPosition = tokens[len(tokens)-1].Start
		case 1:
			wrongCloser := closeKinds[(failedKind+1)%len(closeKinds)]
			tokens = append(tokens, token(wrongCloser, len(tokens), nil))
			wantMessage = "mismatched closing delimiter " + wrongCloser.String()
			wantPosition = tokens[len(tokens)-1].Start
		case 2:
			tokens = append(tokens, token(lexer.EOF, len(tokens), nil))
			wantPosition = tokens[len(tokens)-1].Start
			if failedKind == 2 {
				wantMessage = "unterminated dictionary; expected >>"
			} else {
				wantMessage = "unterminated composite; expected " + closeKinds[failedKind].String()
			}
		case 3:
			last := tokens[len(tokens)-1]
			wantPosition = last.End
			if failedKind == 2 {
				wantMessage = "unterminated dictionary; expected >>"
			} else {
				wantMessage = "unterminated composite; expected " + closeKinds[failedKind].String()
			}
		}
		if failureMode != 3 {
			tokens = append(tokens, token(lexer.EOF, len(tokens), nil))
		}

		p := New(tokens)
		program, firstErr := p.Parse()
		if program != nil {
			t.Fatalf("Parse() returned partial Program with %d roots after %d completed roots and a failed composite", len(program.Nodes), rootCount)
		}
		syntaxErr, ok := firstErr.(*SyntaxError)
		if !ok {
			t.Fatalf("Parse() error = %T (%v), want *SyntaxError", firstErr, firstErr)
		}
		if syntaxErr.Message != wantMessage {
			t.Fatalf("error message = %q, want %q", syntaxErr.Message, wantMessage)
		}
		if syntaxErr.Position != wantPosition {
			t.Fatalf("error position = %+v, want %+v", syntaxErr.Position, wantPosition)
		}
		if p.pos != failureStart {
			t.Fatalf("cursor after failed root = %d, want failed root opener %d", p.pos, failureStart)
		}
		if p.depth != 0 {
			t.Fatalf("depth after failed root = %d, want 0", p.depth)
		}

		cachedProgram, cachedErr := p.Parse()
		if cachedProgram != nil || cachedErr != firstErr {
			t.Fatalf("cached Parse() = (%#v, %p), want (nil, %p)", cachedProgram, cachedErr, firstErr)
		}
		if p.pos != failureStart || p.depth != 0 {
			t.Fatalf("state after cached failure = cursor %d depth %d, want %d/0", p.pos, p.depth, failureStart)
		}
	})
}


// TestPrepareTokenSliceClonesProducesSortedDisjointRegions verifies the
// predecessor-search invariant for every mutable slice region type. It mixes
// overlapping views, disjoint views, and zero-length views with spare capacity.
func TestPrepareTokenSliceClonesProducesSortedDisjointRegions(t *testing.T) {
	anyBacking := make([]any, 16)
	anyViews := []any{
		anyBacking[0:4:12],
		anyBacking[3:5:8],
		anyBacking[12:12:16],
	}

	byteBacking := make([]byte, 16)
	byteViews := [][]byte{
		byteBacking[0:4:12],
		byteBacking[3:5:8],
		byteBacking[12:12:16],
	}

	objectBacking := make([]lexer.BinaryObject, 16)
	objectViews := []*lexer.BinaryObjectSequence{
		{Objects: objectBacking[0:4:12]},
		{Objects: objectBacking[3:5:8]},
		{Objects: objectBacking[12:12:16]},
	}

	values := make([]any, 0, len(anyViews)+len(byteViews)+len(objectViews))
	for _, view := range anyViews {
		values = append(values, view)
	}
	for _, view := range byteViews {
		values = append(values, view)
	}
	for _, view := range objectViews {
		values = append(values, view)
	}

	anyRegions, byteRegions, objectRegions := prepareTokenSliceClones(values)

	assertSortedDisjoint := func(name string, pointers []uintptr, capacities []int, elementSize uintptr) {
		t.Helper()
		if len(pointers) != len(capacities) {
			t.Fatalf("%s region metadata lengths = %d/%d, want equal", name, len(pointers), len(capacities))
		}
		for i := range pointers {
			if capacities[i] <= 0 {
				t.Errorf("%s region %d has non-positive capacity %d", name, i, capacities[i])
			}
			if i == 0 {
				continue
			}
			if pointers[i] <= pointers[i-1] {
				t.Errorf("%s region pointers are not strictly increasing at %d: %#x then %#x", name, i, pointers[i-1], pointers[i])
			}
			previousEnd := pointers[i-1] + uintptr(capacities[i-1])*elementSize
			if pointers[i] < previousEnd {
				t.Errorf("%s regions %d and %d overlap: previous end %#x, next start %#x", name, i-1, i, previousEnd, pointers[i])
			}
		}
	}

	anyPointers := make([]uintptr, len(anyRegions))
	anyCapacities := make([]int, len(anyRegions))
	for i, region := range anyRegions {
		anyPointers[i], anyCapacities[i] = region.pointer, region.capacity
	}
	assertSortedDisjoint("[]any", anyPointers, anyCapacities, reflect.TypeOf((*any)(nil)).Elem().Size())

	bytePointers := make([]uintptr, len(byteRegions))
	byteCapacities := make([]int, len(byteRegions))
	for i, region := range byteRegions {
		bytePointers[i], byteCapacities[i] = region.pointer, region.capacity
	}
	assertSortedDisjoint("[]byte", bytePointers, byteCapacities, 1)

	objectPointers := make([]uintptr, len(objectRegions))
	objectCapacities := make([]int, len(objectRegions))
	for i, region := range objectRegions {
		objectPointers[i], objectCapacities[i] = region.pointer, region.capacity
	}
	assertSortedDisjoint("[]lexer.BinaryObject", objectPointers, objectCapacities, reflect.TypeOf(lexer.BinaryObject{}).Size())
}


// FuzzPrepareTokenSliceCloneRegionsMatchIntervalUnion checks that arbitrary
// overlapping and adjacent views produce the exact sorted interval union for
// every mutable slice payload type used by Parser snapshots.
func FuzzPrepareTokenSliceCloneRegionsMatchIntervalUnion(f *testing.F) {
	for _, seed := range [][]byte{
		{0},
		{1, 0, 15, 15, 0, 1, 14, 15, 0, 2, 13, 15},
		{7, 15, 0, 0, 8, 0, 0, 15, 0, 1, 0, 0, 0, 15, 0, 0, 8, 0, 0, 0, 15, 0, 1, 0, 0},
		{255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) == 0 {
			input = []byte{0}
		}
		if len(input) > 128 {
			input = input[:128]
		}
		count := 1 + int(input[0]%8)
		starts := make([]int, count)
		capacities := make([]int, count)

		anyBacking := make([]any, 16)
		byteBacking := make([]byte, 16)
		objectBacking := make([]lexer.BinaryObject, 16)
		values := make([]any, 0, count*3)
		for i := 0; i < count; i++ {
			at := (1 + i*3) % len(input)
			start := int(input[at] % 16)
			capacity := 1 + int(input[(at+1)%len(input)])%(16-start)
			length := int(input[(at+2)%len(input)]) % (capacity + 1)
			starts[i], capacities[i] = start, capacity

			values = append(values, anyBacking[start:start+length:start+capacity])
			values = append(values, byteBacking[start:start+length:start+capacity])
			values = append(values, &lexer.BinaryObjectSequence{
				Objects: objectBacking[start : start+length : start+capacity],
			})
		}

		type interval struct {
			start int
			end   int
		}
		intervals := make([]interval, count)
		for i := range intervals {
			intervals[i] = interval{start: starts[i], end: starts[i] + capacities[i]}
		}
		sort.Slice(intervals, func(i, j int) bool {
			return intervals[i].start < intervals[j].start
		})
		wantCount := 0
		wantCapacity := 0
		for _, current := range intervals {
			if wantCount == 0 || current.start >= intervals[wantCount-1].end {
				intervals[wantCount] = current
				wantCount++
				wantCapacity += current.end - current.start
				continue
			}
			last := &intervals[wantCount-1]
			if current.end > last.end {
				wantCapacity += current.end - last.end
				last.end = current.end
			}
		}

		anyRegions, byteRegions, objectRegions := prepareTokenSliceClones(values)
		baseStart := intervals[0].start
		check := func(name string, got []interval) {
			t.Helper()
			if len(got) != wantCount {
				t.Fatalf("%s region count = %d, want %d", name, len(got), wantCount)
			}
			total := 0
			for i, region := range got {
				want := interval{start: intervals[i].start - baseStart, end: intervals[i].end - baseStart}
				if region != want {
					t.Fatalf("%s region %d = %+v, want relative interval %+v", name, i, region, want)
				}
				if region.end <= region.start {
					t.Fatalf("%s region %d is invalid: %+v", name, i, region)
				}
				if i > 0 && region.start <= got[i-1].start {
					t.Fatalf("%s starts are not strictly increasing: %+v", name, got)
				}
				if i > 0 && region.start < got[i-1].end {
					t.Fatalf("%s regions overlap: %+v", name, got)
				}
				total += region.end - region.start
			}
			if total != wantCapacity {
				t.Fatalf("%s total capacity = %d, want interval union capacity %d", name, total, wantCapacity)
			}
		}

		anyIntervals := make([]interval, len(anyRegions))
		for i, region := range anyRegions {
			anyIntervals[i] = interval{start: int((region.pointer - anyRegions[0].pointer) / reflect.TypeOf((*any)(nil)).Elem().Size()), end: 0}
			anyIntervals[i].end = anyIntervals[i].start + region.capacity
		}
		byteIntervals := make([]interval, len(byteRegions))
		for i, region := range byteRegions {
			byteIntervals[i] = interval{start: int(region.pointer - byteRegions[0].pointer), end: 0}
			byteIntervals[i].end = byteIntervals[i].start + region.capacity
		}
		objectIntervals := make([]interval, len(objectRegions))
		objectSize := reflect.TypeOf(lexer.BinaryObject{}).Size()
		for i, region := range objectRegions {
			objectIntervals[i] = interval{start: int((region.pointer - objectRegions[0].pointer) / objectSize), end: 0}
			objectIntervals[i].end = objectIntervals[i].start + region.capacity
		}

		// Compare the three independently discovered region unions. Absolute
		// addresses differ by backing allocation, so compare relative offsets.
		check("[]any", anyIntervals)
		check("[]byte", byteIntervals)
		check("[]lexer.BinaryObject", objectIntervals)
	})
}

// FuzzNewPreservesSnapshotAliasTopologyAcrossSliceViews generates bounded
// overlapping, nested, adjacent, and disjoint views and checks that snapshots
// preserve exactly the source alias topology for all mutable slice families.
func FuzzNewPreservesSnapshotAliasTopologyAcrossSliceViews(f *testing.F) {
	for _, seed := range [][]byte{
		{1, 0, 4, 4, 2, 4, 4, 2, 9, 2, 2, 1, 12, 2, 2, 1, 16, 2, 2, 1},
		{6, 0, 8, 8, 0, 2, 6, 6, 1, 3, 5, 5, 9, 3, 3, 2, 15, 2, 2, 2},
		{3, 0, 1, 1, 4, 1, 1, 1, 8, 2, 2, 1, 12, 3, 3, 2, 18, 2, 2, 1},
		{255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255, 255},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) == 0 {
			input = []byte{0}
		}
		if len(input) > 96 {
			input = input[:96]
		}
		const backingSize = 24
		count := 1 + int(input[0]%6)
		type view struct {
			start, length, capacity int
		}
		views := make([]view, count)
		for i := range views {
			at := (1 + i*3) % len(input)
			start := int(input[at] % backingSize)
			capacity := 1 + int(input[(at+1)%len(input)])%(backingSize-start)
			length := int(input[(at+2)%len(input)]) % (capacity + 1)
			views[i] = view{start: start, length: length, capacity: capacity}
		}

		anyBacking := make([]any, backingSize)
		byteBacking := make([]byte, backingSize)
		objectBacking := make([]lexer.BinaryObject, backingSize)
		for i := 0; i < backingSize; i++ {
			anyBacking[i] = int64(i + 100)
			byteBacking[i] = byte(i + 1)
			objectBacking[i] = lexer.BinaryObject{Type: 1, Value: int64(i + 200)}
		}

		tokens := make([]lexer.Token, 0, count*3)
		for _, v := range views {
			tokens = append(tokens,
				lexer.Token{Kind: lexer.HomogeneousNumberArray, Value: anyBacking[v.start : v.start+v.length : v.start+v.capacity]},
				lexer.Token{Kind: lexer.String, Value: byteBacking[v.start : v.start+v.length : v.start+v.capacity]},
				lexer.Token{Kind: lexer.BinaryObjectSequence, Value: &lexer.BinaryObjectSequence{
					TopLevelCount: 1,
					Objects:       objectBacking[v.start : v.start+v.length : v.start+v.capacity],
				}},
			)
		}
		snapshot := New(tokens)

		anyPointers := make([]uintptr, count)
		bytePointers := make([]uintptr, count)
		objectPointers := make([]uintptr, count)
		anySize := reflect.TypeOf((*any)(nil)).Elem().Size()
		objectSize := reflect.TypeOf(lexer.BinaryObject{}).Size()
		for i, v := range views {
			clonedAny, ok := snapshot.tokens[i*3].Value.([]any)
			if !ok || len(clonedAny) != v.length || cap(clonedAny) != v.capacity {
				t.Fatalf("any view %d len/cap = %d/%d, want %d/%d", i, len(clonedAny), cap(clonedAny), v.length, v.capacity)
			}
			clonedBytes, ok := snapshot.tokens[i*3+1].Value.([]byte)
			if !ok || len(clonedBytes) != v.length || cap(clonedBytes) != v.capacity {
				t.Fatalf("byte view %d len/cap = %d/%d, want %d/%d", i, len(clonedBytes), cap(clonedBytes), v.length, v.capacity)
			}
			clonedSequence, ok := snapshot.tokens[i*3+2].Value.(*lexer.BinaryObjectSequence)
			if !ok || clonedSequence == nil || len(clonedSequence.Objects) != v.length || cap(clonedSequence.Objects) != v.capacity {
				if ok && clonedSequence != nil {
					t.Fatalf("object view %d len/cap = %d/%d, want %d/%d", i, len(clonedSequence.Objects), cap(clonedSequence.Objects), v.length, v.capacity)
				}
				t.Fatalf("object view %d = %#v, want sequence", i, snapshot.tokens[i*3+2].Value)
			}
			anyFull := clonedAny[:cap(clonedAny)]
			byteFull := clonedBytes[:cap(clonedBytes)]
			objectFull := clonedSequence.Objects[:cap(clonedSequence.Objects)]
			anyPointers[i] = reflect.ValueOf(anyFull).Pointer()
			bytePointers[i] = reflect.ValueOf(byteFull).Pointer()
			objectPointers[i] = reflect.ValueOf(objectFull).Pointer()
			for j := 0; j < v.capacity; j++ {
				if anyFull[j] != int64(v.start+j+100) {
					t.Fatalf("any view %d element %d = %#v, want %d", i, j, anyFull[j], v.start+j+100)
				}
				if byteFull[j] != byte(v.start+j+1) {
					t.Fatalf("byte view %d element %d = %d, want %d", i, j, byteFull[j], byte(v.start+j+1))
				}
				if got := objectFull[j]; got.Type != 1 || got.Value != int64(v.start+j+200) {
					t.Fatalf("object view %d element %d = %#v, want source record %d", i, j, got, v.start+j+200)
				}
			}
			if anyPointers[i] == reflect.ValueOf(anyBacking[v.start:v.start+v.capacity]).Pointer() ||
				bytePointers[i] == reflect.ValueOf(byteBacking[v.start:v.start+v.capacity]).Pointer() ||
				objectPointers[i] == reflect.ValueOf(objectBacking[v.start:v.start+v.capacity]).Pointer() {
				t.Fatalf("view %d still aliases caller-owned storage", i)
			}
		}

		checkTopology := func(name string, pointers []uintptr, elementSize uintptr) {
			t.Helper()
			for i := 0; i < count; i++ {
				for j := i + 1; j < count; j++ {
					a, b := views[i], views[j]
					overlapStart := a.start
					if b.start > overlapStart {
						overlapStart = b.start
					}
					overlapEnd := a.start + a.capacity
					if end := b.start + b.capacity; end < overlapEnd {
						overlapEnd = end
					}
					if overlapStart < overlapEnd {
						wantDelta := uintptr(b.start-a.start) * elementSize
						if pointers[j] < pointers[i] {
							wantDelta = uintptr(a.start-b.start) * elementSize
							if pointers[i]-pointers[j] != wantDelta {
								t.Fatalf("%s views %d/%d overlap but cloned pointers differ by %d, want %d", name, i, j, pointers[i]-pointers[j], wantDelta)
							}
						} else if pointers[j]-pointers[i] != wantDelta {
							t.Fatalf("%s views %d/%d overlap but cloned pointers differ by %d, want %d", name, i, j, pointers[j]-pointers[i], wantDelta)
						}
					} else if pointers[i] == pointers[j] {
						t.Fatalf("%s disjoint views %d/%d unexpectedly share their first element", name, i, j)
					}
				}
			}
		}
		checkTopology("[]any", anyPointers, anySize)
		checkTopology("[]byte", bytePointers, 1)
		checkTopology("[]lexer.BinaryObject", objectPointers, objectSize)

		// Mutate a cell covered by every view that contains it. All aliases in
		// the snapshot must observe the write, while the original backing stays
		// unchanged.
		for i, a := range views {
			for j, b := range views {
				if i == j {
					continue
				}
				cell := a.start
				if cell < b.start || cell >= b.start+b.capacity {
					continue
				}
				anyA := snapshot.tokens[i*3].Value.([]any)[:a.capacity]
				anyB := snapshot.tokens[j*3].Value.([]any)[:b.capacity]
				byteA := snapshot.tokens[i*3+1].Value.([]byte)[:a.capacity]
				byteB := snapshot.tokens[j*3+1].Value.([]byte)[:b.capacity]
				objectA := snapshot.tokens[i*3+2].Value.(*lexer.BinaryObjectSequence).Objects[:a.capacity]
				objectB := snapshot.tokens[j*3+2].Value.(*lexer.BinaryObjectSequence).Objects[:b.capacity]
				ai, bi := cell-a.start, cell-b.start
				anyA[ai] = int64(999)
				byteA[ai] = 250
				objectA[ai] = lexer.BinaryObject{Type: 2, Value: "mutated"}
				if anyB[bi] != int64(999) || byteB[bi] != 250 ||
					objectB[bi].Type != 2 || objectB[bi].Value != "mutated" {
					t.Fatalf("overlapping view mutation was not shared for views %d/%d at source cell %d", i, j, cell)
				}
				if anyBacking[cell] != int64(cell+100) || byteBacking[cell] != byte(cell+1) ||
					objectBacking[cell].Type != 1 || objectBacking[cell].Value != int64(cell+200) {
					t.Fatalf("snapshot mutation leaked into caller storage at cell %d", cell)
				}
				return
			}
		}
	})
}

// TestNewPreservesReverseOrderOverlappingBOSObjectSlicesAcrossTokens verifies
// reverse-order discovery retains shared, detached object-table storage.
func TestNewPreservesReverseOrderOverlappingBOSObjectSlicesAcrossTokens(t *testing.T) {
	nested := []byte("nested")
	backing := []lexer.BinaryObject{
		{Type: 1, Value: int64(10)},
		{Type: 5, Value: nested},
		{Type: 1, Value: int64(30)},
		{Type: 1, Value: int64(40)},
	}
	interior := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: backing[1:2:4]}
	wider := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: backing[0:1:3]}
	p := New([]lexer.Token{
		{Kind: lexer.ArrayStart, Value: interior},
		{Kind: lexer.ArrayStart, Value: wider},
	})
	interiorClone, ok := p.tokens[0].Value.(*lexer.BinaryObjectSequence)
	if !ok || interiorClone == nil {
		t.Fatalf("interior snapshot = %#v, want sequence", p.tokens[0].Value)
	}
	widerClone, ok := p.tokens[1].Value.(*lexer.BinaryObjectSequence)
	if !ok || widerClone == nil {
		t.Fatalf("wider snapshot = %#v, want sequence", p.tokens[1].Value)
	}
	if len(interiorClone.Objects) != 1 || cap(interiorClone.Objects) != 3 {
		t.Fatalf("interior Objects len/cap = %d/%d, want 1/3", len(interiorClone.Objects), cap(interiorClone.Objects))
	}
	if len(widerClone.Objects) != 1 || cap(widerClone.Objects) != 3 {
		t.Fatalf("wider Objects len/cap = %d/%d, want 1/3", len(widerClone.Objects), cap(widerClone.Objects))
	}
	interiorFull := interiorClone.Objects[:cap(interiorClone.Objects)]
	widerFull := widerClone.Objects[:cap(widerClone.Objects)]
	if &interiorFull[0] != &widerFull[1] || &interiorFull[1] != &widerFull[2] {
		t.Fatal("reverse-order overlapping BOS views lost their shared cloned offsets")
	}
	clonedNested, ok := interiorFull[0].Value.([]byte)
	if !ok || string(clonedNested) != "nested" {
		t.Fatalf("nested snapshot payload = %#v, want []byte(nested)", interiorFull[0].Value)
	}
	clonedNested[0] = 'N'
	if string(nested) != "nested" {
		t.Fatalf("mutating nested snapshot changed source payload: %q", nested)
	}
	if got := widerFull[1].Value.([]byte)[0]; got != 'N' {
		t.Fatalf("overlapping view does not observe shared cloned nested payload: %q", got)
	}
	interiorFull[1] = lexer.BinaryObject{Type: 2, Value: float64(99)}
	if got := widerFull[2]; got.Type != 2 || got.Value != float64(99) {
		t.Fatalf("overlapping object write not shared: %#v", got)
	}
	if backing[2].Type != 1 || backing[2].Value != int64(30) || string(nested) != "nested" {
		t.Fatalf("snapshot mutation leaked into caller storage: %#v nested=%q", backing, nested)
	}
}

// TestNewMergesTransitiveOverlappingBOSObjectRegions verifies that a middle
// object-table view bridges two views that do not directly overlap.
func TestNewMergesTransitiveOverlappingBOSObjectRegions(t *testing.T) {
	backing := []lexer.BinaryObject{
		{Type: 1, Value: int64(10)},
		{Type: 1, Value: int64(20)},
		{Type: 1, Value: int64(30)},
		{Type: 1, Value: int64(40)},
		{Type: 1, Value: int64(50)},
		{Type: 1, Value: int64(60)},
	}
	left := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: backing[0:1:3]}
	middle := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: backing[2:3:5]}
	right := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: backing[4:5:6]}
	p := New([]lexer.Token{{Value: right}, {Value: middle}, {Value: left}})
	clonedRight := p.tokens[0].Value.(*lexer.BinaryObjectSequence)
	clonedMiddle := p.tokens[1].Value.(*lexer.BinaryObjectSequence)
	clonedLeft := p.tokens[2].Value.(*lexer.BinaryObjectSequence)
	rightFull := clonedRight.Objects[:cap(clonedRight.Objects)]
	middleFull := clonedMiddle.Objects[:cap(clonedMiddle.Objects)]
	leftFull := clonedLeft.Objects[:cap(clonedLeft.Objects)]
	if &leftFull[2] != &middleFull[0] {
		t.Fatal("left and middle views lost their overlapping cloned record")
	}
	if &middleFull[2] != &rightFull[0] {
		t.Fatal("middle and right views lost their overlapping cloned record")
	}
	if &leftFull[0] == &rightFull[0] || &leftFull[2] == &rightFull[0] {
		t.Fatal("non-overlapping left and right ranges unexpectedly share an element")
	}
	middleFull[0] = lexer.BinaryObject{Type: 2, Value: "left-middle"}
	if got := leftFull[2]; got.Type != 2 || got.Value != "left-middle" {
		t.Fatalf("left view did not observe middle mutation: %#v", got)
	}
	middleFull[2] = lexer.BinaryObject{Type: 3, Value: "middle-right"}
	if got := rightFull[0]; got.Type != 3 || got.Value != "middle-right" {
		t.Fatalf("right view did not observe middle mutation: %#v", got)
	}
	if backing[2].Type != 1 || backing[2].Value != int64(30) ||
		backing[4].Type != 1 || backing[4].Value != int64(50) {
		t.Fatalf("mutating transitive cloned region changed caller storage: %#v", backing)
	}
}

// TestParseTransitiveOverlappingBOSRootsMaterializeIndependently verifies
// that three token roots backed by transitively overlapping object tables
// materialize their own ASTs while reading the correct shared-region offsets.
func TestParseTransitiveOverlappingBOSRootsMaterializeIndependently(t *testing.T) {
	backing := []lexer.BinaryObject{
		{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
		{Type: 1, Value: int64(41)},
		{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
		{Type: 1, Value: int64(82)},
		{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
		{Type: 1, Value: int64(123)},
	}
	first := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: backing[0:1:3]}
	second := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: backing[2:3:5]}
	third := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: backing[4:5:6]}
	spans := [][2]lexer.Position{
		{{Offset: 10, Line: 1, Column: 11}, {Offset: 18, Line: 1, Column: 19}},
		{{Offset: 30, Line: 2, Column: 11}, {Offset: 38, Line: 2, Column: 19}},
		{{Offset: 50, Line: 3, Column: 11}, {Offset: 58, Line: 3, Column: 19}},
	}
	p := New([]lexer.Token{
		{Kind: lexer.BinaryObjectSequence, Value: first, Start: spans[0][0], End: spans[0][1]},
		{Kind: lexer.BinaryObjectSequence, Value: second, Start: spans[1][0], End: spans[1][1]},
		{Kind: lexer.BinaryObjectSequence, Value: third, Start: spans[2][0], End: spans[2][1]},
		{Kind: lexer.EOF},
	})
	firstClone := p.tokens[0].Value.(*lexer.BinaryObjectSequence)
	secondClone := p.tokens[1].Value.(*lexer.BinaryObjectSequence)
	thirdClone := p.tokens[2].Value.(*lexer.BinaryObjectSequence)
	if &firstClone.Objects[:cap(firstClone.Objects)][2] != &secondClone.Objects[:cap(secondClone.Objects)][0] ||
		&secondClone.Objects[:cap(secondClone.Objects)][2] != &thirdClone.Objects[:cap(thirdClone.Objects)][0] {
		t.Fatal("transitive object-table overlap was not preserved in parser snapshot")
	}
	program, err := p.Parse()
	if err != nil {
		t.Fatalf("Parse() error = %v, want success", err)
	}
	if program == nil || len(program.Nodes) != 3 {
		t.Fatalf("program nodes = %#v, want three token roots", program)
	}
	wantValues := []int64{41, 82, 123}
	for i, node := range program.Nodes {
		if node.Kind != ArrayNode || len(node.Children) != 1 {
			t.Fatalf("node %d = %#v, want one-element array", i, node)
		}
		leaf := node.Children[0]
		if leaf.Kind != AtomNode || leaf.Token.Kind != lexer.Integer || leaf.Token.Value != wantValues[i] {
			t.Fatalf("node %d leaf = %#v, want integer %d", i, leaf, wantValues[i])
		}
		if node.Token.Start != spans[i][0] || node.Token.End != spans[i][1] {
			t.Errorf("node %d span = %+v..%+v, want %+v..%+v", i, node.Token.Start, node.Token.End, spans[i][0], spans[i][1])
		}
	}
	program.Nodes[0].Children[0].Token.Value = int64(999)
	if program.Nodes[1].Children[0].Token.Value != int64(82) ||
		program.Nodes[2].Children[0].Token.Value != int64(123) {
		t.Fatal("mutating one materialized AST leaf changed another token's AST")
	}
	if backing[1].Value != int64(41) || backing[3].Value != int64(82) || backing[5].Value != int64(123) {
		t.Fatalf("AST mutation changed caller-owned object records: %#v", backing)
	}
	if p.pos != 3 || p.depth != 0 {
		t.Fatalf("parser state after Parse() = pos %d depth %d, want 3/0", p.pos, p.depth)
	}
}

// TestNewPreservesBOSIdentityAcrossNestedAndDirectTokenRoots verifies that
// one sequence reached through a container and as a direct token root is
// discovered and cloned once.
func TestNewPreservesBOSIdentityAcrossNestedAndDirectTokenRoots(t *testing.T) {
	payload := []byte("shared nested bytes")
	sequence := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Objects: []lexer.BinaryObject{{Type: 5, Value: payload}},
	}
	nestedRoot := []any{sequence}
	p := New([]lexer.Token{
		{Kind: lexer.Null, Value: nestedRoot},
		{Kind: lexer.BinaryObjectSequence, Value: sequence},
		{Kind: lexer.EOF},
	})
	nestedCloneRoot, ok := p.tokens[0].Value.([]any)
	if !ok || len(nestedCloneRoot) != 1 {
		t.Fatalf("nested token snapshot = %#v, want one sequence", p.tokens[0].Value)
	}
	nestedClone, ok := nestedCloneRoot[0].(*lexer.BinaryObjectSequence)
	if !ok || nestedClone == nil {
		t.Fatalf("nested sequence clone = %#v, want non-nil sequence", nestedCloneRoot[0])
	}
	directClone, ok := p.tokens[1].Value.(*lexer.BinaryObjectSequence)
	if !ok || directClone == nil {
		t.Fatalf("direct sequence clone = %#v, want non-nil sequence", p.tokens[1].Value)
	}
	if nestedClone != directClone {
		t.Fatal("nested and direct token roots cloned the same BOS sequence more than once")
	}
	if nestedClone == sequence {
		t.Fatal("snapshot retained caller-owned BOS sequence pointer")
	}
	clonedPayload, ok := directClone.Objects[0].Value.([]byte)
	if !ok || string(clonedPayload) != "shared nested bytes" {
		t.Fatalf("cloned sequence payload = %#v, want detached byte slice", directClone.Objects[0].Value)
	}
	clonedPayload[0] = 'S'
	if nestedClone.Objects[0].Value.([]byte)[0] != 'S' {
		t.Fatal("shared sequence clone did not retain nested payload identity")
	}
	payload[0] = 'X'
	if clonedPayload[0] != 'S' {
		t.Fatal("cloned sequence payload still aliases caller-owned bytes")
	}
	if p.tokens[2].Kind != lexer.EOF {
		t.Fatalf("trailing token kind = %v, want EOF", p.tokens[2].Kind)
	}
}

// TestNewPreservesMixedAnyBOSCycleAndSharedBytePayload verifies a cyclic
// graph crossing []any and BOS storage while a byte payload is shared by
// both object types.
func TestNewPreservesMixedAnyBOSCycleAndSharedBytePayload(t *testing.T) {
	sharedBytes := []byte("cross-type payload")
	container := make([]any, 2)
	sequence := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: container},
			{Type: 5, Value: sharedBytes},
		},
	}
	container[0] = sequence
	container[1] = sharedBytes
	p := New([]lexer.Token{
		{Kind: lexer.Null, Value: container},
		{Kind: lexer.BinaryObjectSequence, Value: sequence},
		{Kind: lexer.EOF},
	})
	clonedContainer, ok := p.tokens[0].Value.([]any)
	if !ok || len(clonedContainer) != 2 {
		t.Fatalf("container snapshot = %#v, want two entries", p.tokens[0].Value)
	}
	clonedSequence, ok := p.tokens[1].Value.(*lexer.BinaryObjectSequence)
	if !ok || clonedSequence == nil {
		t.Fatalf("sequence snapshot = %#v, want non-nil BOS", p.tokens[1].Value)
	}
	if got, ok := clonedContainer[0].(*lexer.BinaryObjectSequence); !ok || got != clonedSequence {
		t.Fatalf("container-to-BOS edge = %#v, want shared cloned sequence %p", clonedContainer[0], clonedSequence)
	}
	backEdge, ok := clonedSequence.Objects[0].Value.([]any)
	if !ok || len(backEdge) != 2 || &backEdge[0] != &clonedContainer[0] {
		t.Fatalf("BOS-to-container edge = %#v, want cloned container cycle", clonedSequence.Objects[0].Value)
	}
	containerBytes, ok := clonedContainer[1].([]byte)
	if !ok {
		t.Fatalf("container byte payload = %T, want []byte", clonedContainer[1])
	}
	sequenceBytes, ok := clonedSequence.Objects[1].Value.([]byte)
	if !ok || len(sequenceBytes) == 0 || &containerBytes[0] != &sequenceBytes[0] {
		t.Fatal("shared []byte payload lost identity across []any and BOS paths")
	}
	containerBytes[0] = 'C'
	if sequenceBytes[0] != 'C' {
		t.Fatal("mutation through container byte view was not visible through BOS")
	}
	sharedBytes[0] = 'X'
	if sequenceBytes[0] != 'C' {
		t.Fatal("cloned cross-type payload still aliases caller-owned bytes")
	}
	if p.tokens[2].Kind != lexer.EOF {
		t.Fatalf("trailing token kind = %v, want EOF", p.tokens[2].Kind)
	}
}

// TestNewMixedAnyBOSCycleIsIndependentOfTokenRootOrder verifies that
// reversing roots in a mixed cyclic graph does not change alias topology.
func TestNewMixedAnyBOSCycleIsIndependentOfTokenRootOrder(t *testing.T) {
	sharedBytes := []byte("ordered cross-type bytes")
	container := make([]any, 2)
	sequence := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Objects: []lexer.BinaryObject{
			{Type: 9, Value: container},
			{Type: 5, Value: sharedBytes},
		},
	}
	container[0] = sequence
	container[1] = sharedBytes
	forward := New([]lexer.Token{
		{Kind: lexer.Null, Value: container},
		{Kind: lexer.BinaryObjectSequence, Value: sequence},
		{Kind: lexer.String, Value: sharedBytes},
	})
	reverse := New([]lexer.Token{
		{Kind: lexer.String, Value: sharedBytes},
		{Kind: lexer.BinaryObjectSequence, Value: sequence},
		{Kind: lexer.Null, Value: container},
	})
	assertSnapshot := func(t *testing.T, tokens []lexer.Token, containerIndex, sequenceIndex, bytesIndex int) {
		t.Helper()
		clonedContainer, ok := tokens[containerIndex].Value.([]any)
		if !ok || len(clonedContainer) != 2 {
			t.Fatalf("container root = %#v, want two-element []any", tokens[containerIndex].Value)
		}
		clonedSequence, ok := tokens[sequenceIndex].Value.(*lexer.BinaryObjectSequence)
		if !ok || clonedSequence == nil {
			t.Fatalf("sequence root = %#v, want BOS", tokens[sequenceIndex].Value)
		}
		clonedBytes, ok := tokens[bytesIndex].Value.([]byte)
		if !ok || len(clonedBytes) == 0 {
			t.Fatalf("byte root = %#v, want non-empty []byte", tokens[bytesIndex].Value)
		}
		if clonedContainer[0] != clonedSequence {
			t.Fatal("container-to-sequence edge differs from direct sequence root")
		}
		backEdge, ok := clonedSequence.Objects[0].Value.([]any)
		if !ok || len(backEdge) != 2 || reflect.ValueOf(backEdge).Pointer() != reflect.ValueOf(clonedContainer).Pointer() {
			t.Fatal("BOS back-edge does not point to the cloned container root")
		}
		containerBytes, ok := clonedContainer[1].([]byte)
		if !ok || len(containerBytes) == 0 {
			t.Fatalf("container byte edge = %#v, want non-empty []byte", clonedContainer[1])
		}
		sequenceBytes, ok := clonedSequence.Objects[1].Value.([]byte)
		if !ok || len(sequenceBytes) == 0 {
			t.Fatalf("BOS byte edge = %#v, want non-empty []byte", clonedSequence.Objects[1].Value)
		}
		if &clonedBytes[0] != &containerBytes[0] || &clonedBytes[0] != &sequenceBytes[0] {
			t.Fatal("byte payload alias topology changed across token roots")
		}
		if clonedSequence == sequence || reflect.ValueOf(clonedContainer).Pointer() == reflect.ValueOf(container).Pointer() || &clonedBytes[0] == &sharedBytes[0] {
			t.Fatal("snapshot retained caller-owned graph storage")
		}
	}
	t.Run("forward", func(t *testing.T) { assertSnapshot(t, forward.tokens, 0, 1, 2) })
	t.Run("reverse", func(t *testing.T) { assertSnapshot(t, reverse.tokens, 2, 1, 0) })
	forwardBytes := forward.tokens[2].Value.([]byte)
	reverseBytes := reverse.tokens[0].Value.([]byte)
	forwardBytes[0] = 'F'
	if forward.tokens[0].Value.([]any)[1].([]byte)[0] != 'F' {
		t.Fatal("forward snapshot mutation did not propagate through shared byte aliases")
	}
	if reverseBytes[0] != 'o' || sharedBytes[0] != 'o' {
		t.Fatal("mutating forward snapshot affected another snapshot or caller storage")
	}
	reverseBytes[0] = 'R'
	if reverse.tokens[2].Value.([]any)[1].([]byte)[0] != 'R' {
		t.Fatal("reverse snapshot mutation did not propagate through shared byte aliases")
	}
	if sharedBytes[0] != 'o' {
		t.Fatal("mutating reverse snapshot affected caller storage")
	}
}


// TestNewClonesNestedPayloadsInNewlyMergedAnySliceTail ensures the tail-only
// region merge still discovers and detaches mutable values reachable only
// through the newly uncovered part of an overlapping []any view.
func TestNewClonesNestedPayloadsInNewlyMergedAnySliceTail(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		name := "prefix-first"
		if reverse {
			name = "overlap-first"
		}
		t.Run(name, func(t *testing.T) {
			backing := make([]any, 4)
			sharedBytes := []byte("newly-covered-tail")
			backing[0], backing[1], backing[2], backing[3] = "head", "shared", sharedBytes, "tail"
			prefix := backing[:2:2]
			overlap := backing[1:4:3]

			input := []lexer.Token{
				{Kind: lexer.Null, Value: prefix},
				{Kind: lexer.Null, Value: overlap},
				{Kind: lexer.String, Value: sharedBytes},
			}
			if reverse {
				input[0], input[1] = input[1], input[0]
			}
			snapshot := New(input)

			clonedPrefix := snapshot.tokens[0].Value.([]any)
			clonedOverlap := snapshot.tokens[1].Value.([]any)
			clonedBytes := snapshot.tokens[2].Value.([]byte)
			if reverse {
				clonedPrefix, clonedOverlap = clonedOverlap, clonedPrefix
			}
			if len(clonedPrefix) != 2 || cap(clonedPrefix) != 2 ||
				len(clonedOverlap) != 3 || cap(clonedOverlap) != 3 {
				t.Fatalf("cloned views = len/cap %d/%d and %d/%d, want 2/2 and 3/3",
					len(clonedPrefix), cap(clonedPrefix), len(clonedOverlap), cap(clonedOverlap))
			}
			elementSize := reflect.TypeOf((*any)(nil)).Elem().Size()
			if got := reflect.ValueOf(clonedOverlap).Pointer() - reflect.ValueOf(clonedPrefix).Pointer(); got != elementSize {
				t.Fatalf("overlap view starts %d bytes after prefix, want one element (%d bytes)", got, elementSize)
			}
			tailBytes, ok := clonedOverlap[1].([]byte)
			if !ok || len(tailBytes) == 0 {
				t.Fatalf("newly covered tail payload = %#v, want non-empty []byte", clonedOverlap[1])
			}
			if &tailBytes[0] != &clonedBytes[0] {
				t.Fatal("tail payload and direct token root do not share the same cloned byte storage")
			}
			if &tailBytes[0] == &sharedBytes[0] {
				t.Fatal("newly covered tail payload still aliases caller-owned bytes")
			}
			tailBytes[0] = 'N'
			if clonedBytes[0] != 'N' {
				t.Fatal("mutating the tail payload did not propagate through its shared snapshot alias")
			}
			if sharedBytes[0] != 'n' {
				t.Fatal("mutating the snapshot changed caller-owned bytes")
			}
		})
	}
}

// TestNewClonesNestedPayloadsInNewlyMergedObjectSliceTail exercises the same
// tail-only merge invariant for BinaryObjectSequence.Objects views.
func TestNewClonesNestedPayloadsInNewlyMergedObjectSliceTail(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		name := "prefix-first"
		if reverse {
			name = "overlap-first"
		}
		t.Run(name, func(t *testing.T) {
			sharedBytes := []byte("object-tail-payload")
			backing := []lexer.BinaryObject{
				{Type: 1, Value: int64(10)},
				{Type: 5, Length: uint16(len(sharedBytes)), Value: sharedBytes},
				{Type: 1, Value: int64(30)},
				{Type: 1, Value: int64(40)},
			}
			prefix := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: backing[:2:2]}
			overlap := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: backing[1:4:3]}
			input := []lexer.Token{
				{Kind: lexer.BinaryObjectSequence, Value: prefix},
				{Kind: lexer.BinaryObjectSequence, Value: overlap},
				{Kind: lexer.String, Value: sharedBytes},
			}
			if reverse {
				input[0], input[1] = input[1], input[0]
			}
			snapshot := New(input)

			clonedPrefix := snapshot.tokens[0].Value.(*lexer.BinaryObjectSequence)
			clonedOverlap := snapshot.tokens[1].Value.(*lexer.BinaryObjectSequence)
			clonedBytes := snapshot.tokens[2].Value.([]byte)
			if reverse {
				clonedPrefix, clonedOverlap = clonedOverlap, clonedPrefix
			}
			if len(clonedPrefix.Objects) != 2 || cap(clonedPrefix.Objects) != 2 ||
				len(clonedOverlap.Objects) != 3 || cap(clonedOverlap.Objects) != 3 {
				t.Fatalf("cloned object views = len/cap %d/%d and %d/%d, want 2/2 and 3/3",
					len(clonedPrefix.Objects), cap(clonedPrefix.Objects),
					len(clonedOverlap.Objects), cap(clonedOverlap.Objects))
			}
			objectSize := reflect.TypeOf(lexer.BinaryObject{}).Size()
			if got := reflect.ValueOf(clonedOverlap.Objects).Pointer() - reflect.ValueOf(clonedPrefix.Objects).Pointer(); got != objectSize {
				t.Fatalf("overlap object view starts %d bytes after prefix, want one object (%d bytes)", got, objectSize)
			}
			tailBytes, ok := clonedOverlap.Objects[0].Value.([]byte)
			if !ok || len(tailBytes) == 0 {
				t.Fatalf("newly covered object payload = %#v, want non-empty []byte", clonedOverlap.Objects[0].Value)
			}
			if &tailBytes[0] != &clonedBytes[0] {
				t.Fatal("object tail payload and direct token root do not share cloned byte storage")
			}
			if &tailBytes[0] == &sharedBytes[0] {
				t.Fatal("newly covered object tail still aliases caller-owned bytes")
			}
			tailBytes[0] = 'O'
			if clonedBytes[0] != 'O' {
				t.Fatal("mutating the object tail payload did not propagate through its shared snapshot alias")
			}
			if sharedBytes[0] != 'o' {
				t.Fatal("mutating the object snapshot changed caller-owned bytes")
			}
		})
	}
}


// TestNewPreservesNilEmptyAndZeroLengthPayloadSemantics verifies snapshot
// cloning distinguishes nil slices from non-nil empty slices and preserves
// zero-length views that still carry spare capacity.
func TestNewPreservesNilEmptyAndZeroLengthPayloadSemantics(t *testing.T) {
	anyBacking := []any{int64(11), int64(22), int64(33)}
	byteBacking := []byte{11, 22, 33}
	objectBacking := []lexer.BinaryObject{
		{Type: 1, Value: int64(11)},
		{Type: 1, Value: int64(22)},
		{Type: 1, Value: int64(33)},
	}
	tokens := []lexer.Token{
		{Kind: lexer.Null, Value: []any(nil)},
		{Kind: lexer.Null, Value: []any{}},
		{Kind: lexer.Null, Value: anyBacking[:0:3]},
		{Kind: lexer.String, Value: []byte(nil)},
		{Kind: lexer.String, Value: []byte{}},
		{Kind: lexer.String, Value: byteBacking[:0:3]},
		{Kind: lexer.BinaryObjectSequence, Value: &lexer.BinaryObjectSequence{}},
		{Kind: lexer.BinaryObjectSequence, Value: &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{}}},
		{Kind: lexer.BinaryObjectSequence, Value: &lexer.BinaryObjectSequence{Objects: objectBacking[:0:3]}},
	}
	snapshot := New(tokens)

	checkAny := func(index, wantCapacity int, wantNil bool) []any {
		t.Helper()
		got, ok := snapshot.tokens[index].Value.([]any)
		if !ok {
			t.Fatalf("token %d payload type = %T, want []any", index, snapshot.tokens[index].Value)
		}
		if (got == nil) != wantNil || len(got) != 0 || cap(got) != wantCapacity {
			t.Fatalf("token %d []any nil/len/cap = %t/%d/%d, want %t/0/%d",
				index, got == nil, len(got), cap(got), wantNil, wantCapacity)
		}
		return got
	}
	checkBytes := func(index, wantCapacity int, wantNil bool) []byte {
		t.Helper()
		got, ok := snapshot.tokens[index].Value.([]byte)
		if !ok {
			t.Fatalf("token %d payload type = %T, want []byte", index, snapshot.tokens[index].Value)
		}
		if (got == nil) != wantNil || len(got) != 0 || cap(got) != wantCapacity {
			t.Fatalf("token %d []byte nil/len/cap = %t/%d/%d, want %t/0/%d",
				index, got == nil, len(got), cap(got), wantNil, wantCapacity)
		}
		return got
	}
	checkAny(0, 0, true)
	checkAny(1, 0, false)
	emptyAny := checkAny(2, 3, false)
	checkBytes(3, 0, true)
	checkBytes(4, 0, false)
	emptyBytes := checkBytes(5, 3, false)

	nilSequence := snapshot.tokens[6].Value.(*lexer.BinaryObjectSequence)
	emptySequence := snapshot.tokens[7].Value.(*lexer.BinaryObjectSequence)
	spareSequence := snapshot.tokens[8].Value.(*lexer.BinaryObjectSequence)
	if nilSequence.Objects != nil || len(nilSequence.Objects) != 0 || cap(nilSequence.Objects) != 0 {
		t.Fatalf("nil BOS Objects = %#v, want nil slice", nilSequence.Objects)
	}
	if emptySequence.Objects == nil || len(emptySequence.Objects) != 0 || cap(emptySequence.Objects) != 0 {
		t.Fatalf("empty BOS Objects nil/len/cap = %t/%d/%d, want false/0/0",
			emptySequence.Objects == nil, len(emptySequence.Objects), cap(emptySequence.Objects))
	}
	if spareSequence.Objects == nil || len(spareSequence.Objects) != 0 || cap(spareSequence.Objects) != 3 {
		t.Fatalf("spare BOS Objects nil/len/cap = %t/%d/%d, want false/0/3",
			spareSequence.Objects == nil, len(spareSequence.Objects), cap(spareSequence.Objects))
	}

	anyFull := emptyAny[:cap(emptyAny)]
	byteFull := emptyBytes[:cap(emptyBytes)]
	objectFull := spareSequence.Objects[:cap(spareSequence.Objects)]
	if &anyFull[0] == &anyBacking[0] || &byteFull[0] == &byteBacking[0] ||
		&objectFull[0] == &objectBacking[0] {
		t.Fatal("zero-length snapshot view still aliases caller-owned backing storage")
	}
	anyFull[0] = int64(99)
	byteFull[0] = 99
	objectFull[0] = lexer.BinaryObject{Type: 2, Value: int64(99)}
	if anyBacking[0] != int64(11) || byteBacking[0] != 11 ||
		objectBacking[0].Type != 1 || objectBacking[0].Value != int64(11) {
		t.Fatal("mutating zero-length snapshot capacity changed caller-owned storage")
	}
}


// TestNewPreservesSameStartCapacityViewsAcrossTokenRootOrders verifies that
// same-start views with different capacities retain their individual headers,
// shared backing offsets, and nested payload aliases regardless of root order.
func TestNewPreservesSameStartCapacityViewsAcrossTokenRootOrders(t *testing.T) {
	for _, reverse := range []bool{false, true} {
		name := "narrow-first"
		if reverse {
			name = "wide-first"
		}
		t.Run(name, func(t *testing.T) {
			nested := []byte("tail-payload")
			anyBacking := []any{int64(10), int64(20), nested, int64(40)}
			byteBacking := []byte{10, 20, 30, 40}
			objectBacking := []lexer.BinaryObject{
				{Type: 1, Value: int64(10)},
				{Type: 1, Value: int64(20)},
				{Type: 5, Value: nested},
				{Type: 1, Value: int64(40)},
			}
			shortAny, wideAny := anyBacking[:1:2], anyBacking[:2:4]
			shortBytes, wideBytes := byteBacking[:1:2], byteBacking[:2:4]
			shortObjects := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: objectBacking[:1:2]}
			wideObjects := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: objectBacking[:2:4]}

			roots := []lexer.Token{
				{Kind: lexer.HomogeneousNumberArray, Value: shortAny},
				{Kind: lexer.HomogeneousNumberArray, Value: wideAny},
				{Kind: lexer.String, Value: shortBytes},
				{Kind: lexer.String, Value: wideBytes},
				{Kind: lexer.BinaryObjectSequence, Value: shortObjects},
				{Kind: lexer.BinaryObjectSequence, Value: wideObjects},
			}
			if reverse {
				for left, right := 0, len(roots)-1; left < right; left, right = left+1, right-1 {
					roots[left], roots[right] = roots[right], roots[left]
				}
			}
			snapshot := New(roots)

			findAny := func(wantLen, wantCap int) []any {
				t.Helper()
				for _, token := range snapshot.tokens {
					if value, ok := token.Value.([]any); ok && len(value) == wantLen && cap(value) == wantCap {
						return value
					}
				}
				t.Fatalf("missing []any view len/cap %d/%d", wantLen, wantCap)
				return nil
			}
			findBytes := func(wantLen, wantCap int) []byte {
				t.Helper()
				for _, token := range snapshot.tokens {
					if value, ok := token.Value.([]byte); ok && len(value) == wantLen && cap(value) == wantCap {
						return value
					}
				}
				t.Fatalf("missing []byte view len/cap %d/%d", wantLen, wantCap)
				return nil
			}
			findObjects := func(wantLen, wantCap int) []lexer.BinaryObject {
				t.Helper()
				for _, token := range snapshot.tokens {
					if sequence, ok := token.Value.(*lexer.BinaryObjectSequence); ok &&
						sequence != nil && len(sequence.Objects) == wantLen && cap(sequence.Objects) == wantCap {
						return sequence.Objects
					}
				}
				t.Fatalf("missing BOS Objects view len/cap %d/%d", wantLen, wantCap)
				return nil
			}

			shortAnyClone, wideAnyClone := findAny(1, 2), findAny(2, 4)
			shortBytesClone, wideBytesClone := findBytes(1, 2), findBytes(2, 4)
			shortObjectsClone, wideObjectsClone := findObjects(1, 2), findObjects(2, 4)
			shortAnyFull, wideAnyFull := shortAnyClone[:2], wideAnyClone[:4]
			shortBytesFull, wideBytesFull := shortBytesClone[:2], wideBytesClone[:4]
			shortObjectsFull, wideObjectsFull := shortObjectsClone[:2], wideObjectsClone[:4]

			if &shortAnyFull[0] != &wideAnyFull[0] || &shortAnyFull[1] != &wideAnyFull[1] {
				t.Fatal("same-start []any views lost shared capacity slots")
			}
			if &shortBytesFull[0] != &wideBytesFull[0] || &shortBytesFull[1] != &wideBytesFull[1] {
				t.Fatal("same-start []byte views lost shared capacity slots")
			}
			if &shortObjectsFull[0] != &wideObjectsFull[0] || &shortObjectsFull[1] != &wideObjectsFull[1] {
				t.Fatal("same-start BOS views lost shared capacity slots")
			}

			anyNested, ok := wideAnyFull[2].([]byte)
			if !ok || string(anyNested) != "tail-payload" {
				t.Fatalf("wide []any capacity-tail payload = %#v", wideAnyFull[2])
			}
			objectNested, ok := wideObjectsFull[2].Value.([]byte)
			if !ok || string(objectNested) != "tail-payload" {
				t.Fatalf("wide BOS capacity-tail payload = %#v", wideObjectsFull[2].Value)
			}
			if &anyNested[0] != &objectNested[0] {
				t.Fatal("nested payload reachable through separate roots was cloned more than once")
			}
			if &anyNested[0] == &nested[0] {
				t.Fatal("nested capacity-tail payload still aliases caller storage")
			}

			shortAnyFull[1] = int64(222)
			shortBytesFull[1] = 222
			shortObjectsFull[1] = lexer.BinaryObject{Type: 2, Value: "shared-slot"}
			if wideAnyFull[1] != int64(222) || wideBytesFull[1] != 222 ||
				wideObjectsFull[1].Type != 2 || wideObjectsFull[1].Value != "shared-slot" {
				t.Fatal("writes through narrow capacity tails were not visible in wide views")
			}
			anyNested[0] = 'T'
			if objectNested[0] != 'T' {
				t.Fatal("nested payload alias was not shared across cloned token roots")
			}
			if anyBacking[1] != int64(20) || byteBacking[1] != 20 ||
				objectBacking[1].Type != 1 || objectBacking[1].Value != int64(20) ||
				string(nested) != "tail-payload" {
				t.Fatal("snapshot mutations leaked into caller-owned storage")
			}
		})
	}
}


// FuzzParserDelimiterStreamsKeepCachedOutcome generates malformed and valid
// composite token streams and verifies Parse is panic-free and idempotent.
func FuzzParserDelimiterStreamsKeepCachedOutcome(f *testing.F) {
	for _, seed := range [][]byte{
		{0, 6, 1},
		{2, 7, 3},
		{4, 7, 6, 5},
		{0, 2, 6, 3, 1},
		{0, 3, 12},
		{4, 0, 5, 1, 12},
		{6, 7, 8, 9},
		{11, 6, 12, 7},
		{12, 6},
		{0, 4, 2, 6, 1, 5, 3},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 64 {
			input = input[:64]
		}
		kinds := []lexer.Kind{
			lexer.ArrayStart,
			lexer.ArrayEnd,
			lexer.ProcedureStart,
			lexer.ProcedureEnd,
			lexer.DictionaryStart,
			lexer.DictionaryEnd,
			lexer.Integer,
			lexer.Name,
			lexer.Boolean,
			lexer.String,
			lexer.Illegal,
			lexer.Kind(255),
			lexer.EOF,
			lexer.LiteralName,
		}
		tokens := make([]lexer.Token, 0, len(input)+1)
		for i, value := range input {
			kind := kinds[int(value)%len(kinds)]
			token := lexer.Token{
				Kind:  kind,
				Start: lexer.Position{Offset: i, Line: 1, Column: i + 1},
				End:   lexer.Position{Offset: i + 1, Line: 1, Column: i + 2},
			}
			switch kind {
			case lexer.Integer:
				token.Value = int64(value)
				token.Text = fmt.Sprint(value)
			case lexer.Name, lexer.LiteralName:
				token.Value = fmt.Sprintf("name-%d", value)
				token.Text = fmt.Sprintf("name-%d", value)
			case lexer.Boolean:
				token.Value = value%2 == 0
				token.Text = fmt.Sprint(token.Value)
			case lexer.String:
				token.Value = []byte{value}
			}
			tokens = append(tokens, token)
		}
		if len(input) == 0 || input[len(input)-1]&1 == 0 {
			position := lexer.Position{Offset: len(input), Line: 1, Column: len(input) + 1}
			tokens = append(tokens, lexer.Token{Kind: lexer.EOF, Start: position, End: position})
		}

		p := New(tokens)
		firstProgram, firstErr := p.Parse()
		firstPosition := p.pos
		secondProgram, secondErr := p.Parse()
		if firstProgram != secondProgram {
			t.Fatal("repeated Parse calls returned different Program pointers")
		}
		if firstErr != secondErr {
			t.Fatal("repeated Parse calls returned different cached errors")
		}
		if p.pos != firstPosition {
			t.Fatalf("repeated Parse changed cursor from %d to %d", firstPosition, p.pos)
		}
	})
}


// FuzzParserValidCompositeStreamsMatchGeneratedAST builds balanced nested
// PostScript composites and checks the resulting AST accounts for every
// generated object while preserving composite kinds and execution attributes.
func FuzzParserValidCompositeStreamsMatchGeneratedAST(f *testing.F) {
	for _, seed := range [][]byte{
		{0, 1, 2, 3, 4, 5},
		{4, 4, 4, 4, 4, 4, 4, 4, 4},
		{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12},
		{0, 5, 10, 15, 20, 25, 30, 35},
		{255, 254, 253, 252, 251, 250},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 64 {
			input = input[:64]
		}
		type frame struct {
			closing lexer.Kind
		}
		stack := make([]frame, 0, 8)
		tokens := make([]lexer.Token, 0, len(input)+9)
		topLevelObjects, totalObjects := 0, 0
		appendToken := func(kind lexer.Kind, value any, text string) {
			offset := len(tokens)
			tokens = append(tokens, lexer.Token{
				Kind:  kind,
				Value: value,
				Text:  text,
				Start: lexer.Position{Offset: offset, Line: 1, Column: offset + 1},
				End:   lexer.Position{Offset: offset + 1, Line: 1, Column: offset + 2},
			})
		}

		for _, value := range input {
			if len(stack) > 0 && value%5 == 0 {
				appendToken(stack[len(stack)-1].closing, nil, "")
				stack = stack[:len(stack)-1]
				continue
			}
			if len(stack) < 8 && value%4 == 0 {
				var opening, closing lexer.Kind
				switch value % 3 {
				case 0:
					opening, closing = lexer.ArrayStart, lexer.ArrayEnd
				case 1:
					opening, closing = lexer.ProcedureStart, lexer.ProcedureEnd
				default:
					opening, closing = lexer.DictionaryStart, lexer.DictionaryEnd
				}
				if len(stack) == 0 {
					topLevelObjects++
				}
				totalObjects++
				appendToken(opening, nil, "")
				stack = append(stack, frame{closing: closing})
				continue
			}

			var kind lexer.Kind
			var atom any
			var text string
			switch value % 4 {
			case 0:
				kind, atom, text = lexer.Integer, int64(value), fmt.Sprint(value)
			case 1:
				text = fmt.Sprintf("name-%d", value)
				kind, atom = lexer.Name, text
			case 2:
				kind, atom = lexer.Boolean, value%2 == 0
				text = fmt.Sprint(atom)
			default:
				kind, atom = lexer.String, string([]byte{value})
			}
			if len(stack) == 0 {
				topLevelObjects++
			}
			totalObjects++
			appendToken(kind, atom, text)
		}
		for len(stack) > 0 {
			appendToken(stack[len(stack)-1].closing, nil, "")
			stack = stack[:len(stack)-1]
		}
		position := lexer.Position{Offset: len(tokens), Line: 1, Column: len(tokens) + 1}
		tokens = append(tokens, lexer.Token{Kind: lexer.EOF, Start: position, End: position})

		program, err := New(tokens).Parse()
		if err != nil {
			t.Fatalf("generated balanced token stream failed to parse: %v", err)
		}
		if len(program.Nodes) != topLevelObjects {
			t.Fatalf("top-level AST nodes = %d, want %d", len(program.Nodes), topLevelObjects)
		}
		var countAST func(Node) int
		countAST = func(node Node) int {
			count := 1
			switch node.Kind {
			case ArrayNode:
				if node.Token.Kind != lexer.ArrayStart || node.Executable {
					t.Fatalf("array AST node has token %s and executable=%t", node.Token.Kind, node.Executable)
				}
			case ProcedureNode:
				if node.Token.Kind != lexer.ProcedureStart || !node.Executable {
					t.Fatalf("procedure AST node has token %s and executable=%t", node.Token.Kind, node.Executable)
				}
			case DictionaryNode:
				if node.Token.Kind != lexer.DictionaryStart || node.Executable {
					t.Fatalf("dictionary AST node has token %s and executable=%t", node.Token.Kind, node.Executable)
				}
			case AtomNode:
				if len(node.Children) != 0 {
					t.Fatalf("atom node unexpectedly has %d children", len(node.Children))
				}
			default:
				t.Fatalf("unknown AST node kind %d", node.Kind)
			}
			for _, child := range node.Children {
				count += countAST(child)
			}
			return count
		}
		gotObjects := 0
		for _, node := range program.Nodes {
			gotObjects += countAST(node)
		}
		if gotObjects != totalObjects {
			t.Fatalf("recursive AST object count = %d, want %d", gotObjects, totalObjects)
		}

		// Walk the generated token stream and AST in lockstep. This checks
		// exact token provenance, source order, matching delimiters, and
		// complete consumption rather than relying only on aggregate counts.
		cursor := 0
		var assertNodeMatches func(Node)
		assertNodeMatches = func(node Node) {
			t.Helper()
			if cursor >= len(tokens)-1 {
				t.Fatalf("AST contains more nodes than source tokens at cursor %d", cursor)
			}
			origin := tokens[cursor]
			if !reflect.DeepEqual(node.Token, origin) {
				t.Fatalf("AST token at cursor %d = %#v, want exact source token %#v", cursor, node.Token, origin)
			}
			cursor++
			var closing lexer.Kind
			switch origin.Kind {
			case lexer.ArrayStart:
				closing = lexer.ArrayEnd
				if node.Kind != ArrayNode || node.Executable {
					t.Fatalf("array opener produced node kind %v executable=%t", node.Kind, node.Executable)
				}
			case lexer.ProcedureStart:
				closing = lexer.ProcedureEnd
				if node.Kind != ProcedureNode || !node.Executable {
					t.Fatalf("procedure opener produced node kind %v executable=%t", node.Kind, node.Executable)
				}
			case lexer.DictionaryStart:
				closing = lexer.DictionaryEnd
				if node.Kind != DictionaryNode || node.Executable {
					t.Fatalf("dictionary opener produced node kind %v executable=%t", node.Kind, node.Executable)
				}
			default:
				if node.Kind != AtomNode || len(node.Children) != 0 {
					t.Fatalf("atomic token %s produced non-atomic AST node %#v", origin.Kind, node)
				}
				if !reflect.DeepEqual(node.Token.Value, origin.Value) {
					t.Fatalf("atomic AST value = %#v, want %#v", node.Token.Value, origin.Value)
				}
				return
			}

			childIndex := 0
			for {
				if cursor >= len(tokens) {
					t.Fatalf("composite %s has no closing token", origin.Kind)
				}
				next := tokens[cursor]
				if next.Kind == closing {
					cursor++
					break
				}
				if next.Kind == lexer.EOF || next.Kind == lexer.ArrayEnd ||
					next.Kind == lexer.ProcedureEnd || next.Kind == lexer.DictionaryEnd {
					t.Fatalf("composite %s encountered mismatched token %s at cursor %d", origin.Kind, next.Kind, cursor)
				}
				if childIndex >= len(node.Children) {
					t.Fatalf("composite %s has extra source child %s at cursor %d", origin.Kind, next.Kind, cursor)
				}
				assertNodeMatches(node.Children[childIndex])
				childIndex++
			}
			if childIndex != len(node.Children) {
				t.Fatalf("composite %s AST has %d children but source has %d", origin.Kind, len(node.Children), childIndex)
			}
		}
		for _, node := range program.Nodes {
			assertNodeMatches(node)
		}
		if cursor != len(tokens)-1 || tokens[cursor].Kind != lexer.EOF {
			t.Fatalf("AST consumed through token %d of %d; expected terminal EOF at %d", cursor, len(tokens), len(tokens)-1)
		}
	})
}


// TestParserAtomicPayloadTypeMatrix checks every supported atomic token's
// payload contract, cursor behavior, and executable-name semantics.
func TestParserAtomicPayloadTypeMatrix(t *testing.T) {
	type payloadCase struct {
		kind       lexer.Kind
		valid      any
		invalid    []any
		executable bool
	}
	cases := []payloadCase{
		{kind: lexer.Integer, valid: int64(42), invalid: []any{int(42), uint64(42), "42"}},
		{kind: lexer.Real, valid: float64(4.25), invalid: []any{float32(4.25), int64(4), "4.25"}},
		{kind: lexer.Name, valid: "add", invalid: []any{[]byte("add"), 42, nil}, executable: true},
		{kind: lexer.LiteralName, valid: "add", invalid: []any{[]byte("add"), 42, nil}},
		{kind: lexer.ImmediatelyEvaluatedName, valid: "add", invalid: []any{[]byte("add"), 42, nil}},
		{kind: lexer.String, valid: "(text)", invalid: []any{[]byte("text"), 42, nil}},
		{kind: lexer.Boolean, valid: true, invalid: []any{"true", int(1), nil}},
		{kind: lexer.EncodedName, valid: lexer.EncodedSystemName{Index: 7}, invalid: []any{uint16(7), "system-name", nil}, executable: true},
		{kind: lexer.Null, valid: nil, invalid: []any{false, int(0), ""}},
		{kind: lexer.Mark, valid: nil, invalid: []any{false, int(0), ""}},
	}

	for _, tc := range cases {
		t.Run(tc.kind.String()+"/valid", func(t *testing.T) {
			p := New([]lexer.Token{{Kind: tc.kind, Value: tc.valid}})
			node, err := p.parseObject()
			if err != nil {
				t.Fatalf("parseObject() rejected valid payload %#v: %v", tc.valid, err)
			}
			if node.Kind != AtomNode || node.Token.Kind != tc.kind || node.Token.Value != tc.valid {
				t.Fatalf("node = %#v, want atom %s with payload %#v", node, tc.kind, tc.valid)
			}
			if node.Executable != tc.executable {
				t.Fatalf("Executable = %t, want %t", node.Executable, tc.executable)
			}
			if p.pos != 1 || p.depth != 0 {
				t.Fatalf("state after valid atom = pos %d depth %d, want 1/0", p.pos, p.depth)
			}
		})

		for invalidIndex, invalid := range tc.invalid {
			t.Run(fmt.Sprintf("%s/invalid-%d", tc.kind, invalidIndex), func(t *testing.T) {
				position := lexer.Position{Offset: 31, Line: 4, Column: 9}
				p := New([]lexer.Token{{Kind: tc.kind, Value: invalid, Start: position, End: position}})
				node, err := p.parseObject()
				if !reflect.DeepEqual(node, Node{}) {
					t.Fatalf("failed parseObject() node = %#v, want zero Node", node)
				}
				syntaxErr, ok := err.(*SyntaxError)
				if !ok {
					t.Fatalf("parseObject() error = %T %v, want *SyntaxError", err, err)
				}
				wantMessage := ""
				switch tc.kind {
				case lexer.Integer:
					wantMessage = fmt.Sprintf("invalid integer token payload: %T", invalid)
				case lexer.Real:
					wantMessage = fmt.Sprintf("invalid real token payload: %T", invalid)
				case lexer.Name, lexer.LiteralName, lexer.ImmediatelyEvaluatedName, lexer.String:
					wantMessage = fmt.Sprintf("invalid %s token payload: %T", tc.kind, invalid)
				case lexer.Boolean:
					wantMessage = fmt.Sprintf("invalid boolean token payload: %T", invalid)
				case lexer.EncodedName:
					wantMessage = fmt.Sprintf("invalid encoded system-name payload: %T", invalid)
				case lexer.Null, lexer.Mark:
					wantMessage = fmt.Sprintf("invalid %s token payload: %T", tc.kind, invalid)
				}
				if syntaxErr.Message != wantMessage || syntaxErr.Position != position {
					t.Fatalf("SyntaxError = %#v, want %q at %+v", syntaxErr, wantMessage, position)
				}
				if p.pos != 0 || p.depth != 0 {
					t.Fatalf("state after invalid atom = pos %d depth %d, want 0/0", p.pos, p.depth)
				}
			})
		}
	}

	for _, literal := range []bool{false, true} {
		t.Run(fmt.Sprintf("EncodedName/literal-%t", literal), func(t *testing.T) {
			value := lexer.EncodedSystemName{Index: 11, Literal: literal}
			p := New([]lexer.Token{{Kind: lexer.EncodedName, Value: value}})
			node, err := p.parseObject()
			if err != nil {
				t.Fatal(err)
			}
			if node.Executable == literal {
				t.Fatalf("EncodedName Literal=%t produced Executable=%t", literal, node.Executable)
			}
		})
	}
}


// TestParserDictionaryPreservesStructuralOperands verifies that dictionary
// parsing preserves operand order and defers key/value policy to execution.
func TestParserDictionaryPreservesStructuralOperands(t *testing.T) {
	tests := []struct {
		name     string
		children []lexer.Token
	}{
		{name: "empty"},
		{name: "odd operand count", children: []lexer.Token{
			{Kind: lexer.Integer, Value: int64(17)},
		}},
		{name: "non-name key", children: []lexer.Token{
			{Kind: lexer.Boolean, Value: true},
			{Kind: lexer.String, Value: "value"},
		}},
		{name: "mixed key types", children: []lexer.Token{
			{Kind: lexer.Integer, Value: int64(1)},
			{Kind: lexer.Name, Value: "one"},
			{Kind: lexer.Boolean, Value: false},
			{Kind: lexer.Real, Value: 2.5},
			{Kind: lexer.LiteralName, Value: "literal"},
		}},
		{name: "nested composite value", children: []lexer.Token{
			{Kind: lexer.Name, Value: "items"},
			{Kind: lexer.ArrayStart},
			{Kind: lexer.Integer, Value: int64(1)},
			{Kind: lexer.ProcedureStart},
			{Kind: lexer.Name, Value: "add"},
			{Kind: lexer.ProcedureEnd},
			{Kind: lexer.ArrayEnd},
		}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tokens := make([]lexer.Token, 0, len(tc.children)+2)
			tokens = append(tokens, lexer.Token{Kind: lexer.DictionaryStart})
			tokens = append(tokens, tc.children...)
			tokens = append(tokens, lexer.Token{Kind: lexer.DictionaryEnd})
			p := New(tokens)
			node, err := p.parseObject()
			if err != nil {
				t.Fatalf("parseObject() rejected structurally valid dictionary: %v", err)
			}
			if node.Kind != DictionaryNode || len(node.Children) != len(tc.children) {
				t.Fatalf("dictionary node = kind %v with %d children, want %d", node.Kind, len(node.Children), len(tc.children))
			}
			if p.pos != len(tokens) || p.depth != 0 {
				t.Fatalf("state after dictionary = pos %d depth %d, want %d/0", p.pos, p.depth, len(tokens))
			}
			for i, want := range tc.children {
				got := node.Children[i]
				if got.Token.Kind != want.Kind || !reflect.DeepEqual(got.Token.Value, want.Value) {
					t.Fatalf("child %d = %s/%#v, want %s/%#v", i, got.Token.Kind, got.Token.Value, want.Kind, want.Value)
				}
			}
		})
	}

	for _, closing := range []lexer.Kind{lexer.ArrayEnd, lexer.ProcedureEnd} {
		t.Run("mismatched-"+closing.String(), func(t *testing.T) {
			p := New([]lexer.Token{
				{Kind: lexer.DictionaryStart},
				{Kind: lexer.Integer, Value: int64(9)},
				{Kind: closing},
				{Kind: lexer.DictionaryEnd},
			})
			node, err := p.parseObject()
			if err == nil || !reflect.DeepEqual(node, Node{}) {
				t.Fatalf("mismatched dictionary result = (%#v, %v), want zero node and error", node, err)
			}
			if p.pos != 0 || p.depth != 0 {
				t.Fatalf("state after mismatched dictionary = pos %d depth %d, want 0/0", p.pos, p.depth)
			}
		})
	}
	t.Run("unterminated", func(t *testing.T) {
		p := New([]lexer.Token{
			{Kind: lexer.DictionaryStart},
			{Kind: lexer.Integer, Value: int64(9)},
			{Kind: lexer.EOF},
		})
		node, err := p.parseObject()
		if err == nil || !reflect.DeepEqual(node, Node{}) {
			t.Fatalf("unterminated dictionary result = (%#v, %v), want zero node and error", node, err)
		}
		if p.pos != 0 || p.depth != 0 {
			t.Fatalf("state after unterminated dictionary = pos %d depth %d, want 0/0", p.pos, p.depth)
		}
	})
}

// FuzzParserDictionaryOperandStreamsPreserveOrder verifies arbitrary bounded
// dictionary operands remain ordered structural children without key pairing.
func FuzzParserDictionaryOperandStreamsPreserveOrder(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{1},
		{0, 1},
		{2, 3, 0},
		{3, 2, 1, 0, 3},
		{255, 254, 253, 252, 251},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 64 {
			input = input[:64]
		}
		tokens := make([]lexer.Token, 0, len(input)+2)
		tokens = append(tokens, lexer.Token{Kind: lexer.DictionaryStart})
		want := make([]lexer.Token, 0, len(input))
		for i, value := range input {
			var token lexer.Token
			switch value % 4 {
			case 0:
				token = lexer.Token{Kind: lexer.Integer, Value: int64(value)}
			case 1:
				token = lexer.Token{Kind: lexer.Name, Value: fmt.Sprintf("name-%d", value)}
			case 2:
				token = lexer.Token{Kind: lexer.Boolean, Value: value%2 == 0}
			default:
				token = lexer.Token{Kind: lexer.String, Value: fmt.Sprintf("string-%d", value)}
			}
			token.Start = lexer.Position{Offset: i, Line: 1, Column: i + 1}
			token.End = lexer.Position{Offset: i + 1, Line: 1, Column: i + 2}
			want = append(want, token)
			tokens = append(tokens, token)
		}
		tokens = append(tokens, lexer.Token{Kind: lexer.DictionaryEnd})
		p := New(tokens)
		node, err := p.parseObject()
		if err != nil {
			t.Fatalf("dictionary with %d operands failed: %v", len(input), err)
		}
		if node.Kind != DictionaryNode || len(node.Children) != len(want) {
			t.Fatalf("dictionary = kind %v with %d children, want %d", node.Kind, len(node.Children), len(want))
		}
		if p.pos != len(tokens) || p.depth != 0 {
			t.Fatalf("parser state = pos %d depth %d, want %d/0", p.pos, p.depth, len(tokens))
		}
		for i, expected := range want {
			got := node.Children[i].Token
			if got.Kind != expected.Kind || !reflect.DeepEqual(got.Value, expected.Value) ||
				got.Start != expected.Start || got.End != expected.End {
				t.Fatalf("child %d = %#v, want %#v", i, got, expected)
			}
		}
	})
}


// TestParserConcurrentParseSingleFlight verifies concurrent callers observe
// one cached Program or one cached SyntaxError from the same Parser.
func TestParserConcurrentParseSingleFlight(t *testing.T) {
	const callers = 64
	tests := []struct {
		name      string
		tokens    []lexer.Token
		wantError bool
		wantPos   int
	}{
		{
			name: "success",
			tokens: []lexer.Token{
				{Kind: lexer.Integer, Value: int64(17)},
				{Kind: lexer.ArrayStart},
				{Kind: lexer.Name, Value: "add"},
				{Kind: lexer.ArrayEnd},
				{Kind: lexer.EOF},
			},
			wantPos: 5,
		},
		{
			name: "cached failure",
			tokens: []lexer.Token{
				{Kind: lexer.Integer, Value: int64(17)},
				{Kind: lexer.ArrayStart},
				{Kind: lexer.Integer, Value: int64(23)},
				{Kind: lexer.EOF},
			},
			wantError: true,
			wantPos:   1,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := New(tc.tokens)
			type result struct {
				program *Program
				err     error
			}
			results := make([]result, callers)
			start := make(chan struct{})
			var wg sync.WaitGroup
			wg.Add(callers)
			for i := 0; i < callers; i++ {
				go func(index int) {
					defer wg.Done()
					<-start
					results[index].program, results[index].err = p.Parse()
				}(i)
			}
			close(start)
			wg.Wait()

			first := results[0]
			if tc.wantError {
				if first.program != nil {
					t.Fatalf("failed Parse returned Program %#v", first.program)
				}
				if first.err == nil {
					t.Fatal("failed Parse returned nil error")
				}
				for i, got := range results {
					if got.program != nil || got.err != first.err {
						t.Fatalf("caller %d received (%p, %p), want (nil, %p)", i, got.program, got.err, first.err)
					}
				}
			} else {
				if first.program == nil || first.err != nil {
					t.Fatalf("successful Parse returned (%p, %v)", first.program, first.err)
				}
				for i, got := range results {
					if got.program != first.program || got.err != nil {
						t.Fatalf("caller %d received (%p, %v), want shared Program %p", i, got.program, got.err, first.program)
					}
				}
			}
			if p.pos != tc.wantPos || p.depth != 0 {
				t.Fatalf("final parser state = pos %d depth %d, want %d/0", p.pos, p.depth, tc.wantPos)
			}
		})
	}
}


// TestParserParseFailureCacheAndCursorMatrix verifies every major top-level
// syntax failure is cached once and leaves a stable parser boundary.
func TestParserParseFailureCacheAndCursorMatrix(t *testing.T) {
	tests := []struct {
		name      string
		tokens    []lexer.Token
		maxDepth  int
		wantCursor int
	}{
		{name: "missing EOF"},
		{name: "tokens after EOF", tokens: []lexer.Token{
			{Kind: lexer.EOF},
			{Kind: lexer.Integer, Value: int64(1)},
			{Kind: lexer.EOF},
		}, wantCursor: 1},
		{name: "unexpected closing delimiter", tokens: []lexer.Token{
			{Kind: lexer.ArrayEnd}, {Kind: lexer.EOF},
		}},
		{name: "illegal token", tokens: []lexer.Token{
			{Kind: lexer.Illegal}, {Kind: lexer.EOF},
		}},
		{name: "unknown token kind", tokens: []lexer.Token{
			{Kind: lexer.Kind(255)}, {Kind: lexer.EOF},
		}},
		{name: "invalid atomic payload", tokens: []lexer.Token{
			{Kind: lexer.Integer, Value: "not-an-integer"}, {Kind: lexer.EOF},
		}},
		{name: "invalid binary object sequence", tokens: []lexer.Token{
			{Kind: lexer.BinaryObjectSequence, Value: nil}, {Kind: lexer.EOF},
		}},
		{name: "invalid homogeneous array element", tokens: []lexer.Token{
			{Kind: lexer.HomogeneousNumberArray, Value: []any{int(7)}}, {Kind: lexer.EOF},
		}},
		{name: "mismatched composite closer", tokens: []lexer.Token{
			{Kind: lexer.ArrayStart}, {Kind: lexer.DictionaryEnd}, {Kind: lexer.EOF},
		}},
		{name: "unterminated dictionary", tokens: []lexer.Token{
			{Kind: lexer.DictionaryStart}, {Kind: lexer.EOF},
		}},
		{name: "nested composite depth overflow", tokens: []lexer.Token{
			{Kind: lexer.ArrayStart}, {Kind: lexer.ArrayStart},
			{Kind: lexer.ArrayEnd}, {Kind: lexer.ArrayEnd}, {Kind: lexer.EOF},
		}, maxDepth: 1},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			p := NewWithMaxDepth(tc.tokens, tc.maxDepth)
			program, err := p.Parse()
			if program != nil {
				t.Fatalf("Parse() returned partial Program %#v", program)
			}
			if _, ok := err.(*SyntaxError); !ok {
				t.Fatalf("Parse() error = %T %v, want *SyntaxError", err, err)
			}
			if p.pos != tc.wantCursor || p.depth != 0 {
				t.Fatalf("state after failure = pos %d depth %d, want %d/0", p.pos, p.depth, tc.wantCursor)
			}
			again, againErr := p.Parse()
			if again != nil || againErr != err {
				t.Fatalf("cached Parse() = (%p, %p), want (nil, %p)", again, againErr, err)
			}
			if p.pos != tc.wantCursor || p.depth != 0 {
				t.Fatalf("state after cached failure = pos %d depth %d, want %d/0", p.pos, p.depth, tc.wantCursor)
			}
		})
	}
}


// TestParserTopLevelRootsPreserveAtomicKindsOrderAndSourceSpans exercises the
// public Parse path for every atomic token kind and mixed composite roots.
func TestParserTopLevelRootsPreserveAtomicKindsOrderAndSourceSpans(t *testing.T) {
	tokens := make([]lexer.Token, 0, 24)
	offset := 0
	add := func(kind lexer.Kind, text string, value any) lexer.Token {
		start := lexer.Position{Offset: offset, Line: 1, Column: offset + 1}
		offset += len(text) + 1
		end := lexer.Position{Offset: offset, Line: 1, Column: offset + 1}
		token := lexer.Token{Kind: kind, Text: text, Value: value, Start: start, End: end}
		tokens = append(tokens, token)
		return token
	}

	add(lexer.Integer, "17", int64(17))
	add(lexer.Real, "2.5", float64(2.5))
	add(lexer.Name, "add", "add")
	add(lexer.LiteralName, "/item", "item")
	add(lexer.ImmediatelyEvaluatedName, "//currentdict", "currentdict")
	add(lexer.String, "(text)", "text")
	add(lexer.Boolean, "true", true)
	add(lexer.EncodedName, "encoded-executable", lexer.EncodedSystemName{Index: 7})
	add(lexer.EncodedName, "encoded-literal", lexer.EncodedSystemName{Index: 8, Literal: true})
	add(lexer.Null, "null", nil)
	add(lexer.Mark, "mark", nil)
	arrayOpen := add(lexer.ArrayStart, "[", nil)
	arrayValue := add(lexer.Integer, "23", int64(23))
	add(lexer.ArrayEnd, "]", nil)
	procedureOpen := add(lexer.ProcedureStart, "{", nil)
	procedureValue := add(lexer.Name, "dup", "dup")
	add(lexer.ProcedureEnd, "}", nil)
	dictionaryOpen := add(lexer.DictionaryStart, "<<", nil)
	dictionaryKey := add(lexer.LiteralName, "/key", "key")
	dictionaryValue := add(lexer.Boolean, "false", false)
	add(lexer.DictionaryEnd, ">>", nil)
	eof := add(lexer.EOF, "", nil)

	p := New(tokens)
	program, err := p.Parse()
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if program == nil {
		t.Fatal("Parse() returned nil Program")
	}
	want := []struct {
		token      lexer.Token
		kind       NodeKind
		executable bool
		children   []lexer.Token
	}{
		{token: tokens[0], kind: AtomNode},
		{token: tokens[1], kind: AtomNode},
		{token: tokens[2], kind: AtomNode, executable: true},
		{token: tokens[3], kind: AtomNode},
		{token: tokens[4], kind: AtomNode},
		{token: tokens[5], kind: AtomNode},
		{token: tokens[6], kind: AtomNode},
		{token: tokens[7], kind: AtomNode, executable: true},
		{token: tokens[8], kind: AtomNode},
		{token: tokens[9], kind: AtomNode},
		{token: tokens[10], kind: AtomNode},
		{token: arrayOpen, kind: ArrayNode, children: []lexer.Token{arrayValue}},
		{token: procedureOpen, kind: ProcedureNode, executable: true, children: []lexer.Token{procedureValue}},
		{token: dictionaryOpen, kind: DictionaryNode, children: []lexer.Token{dictionaryKey, dictionaryValue}},
	}
	if len(program.Nodes) != len(want) {
		t.Fatalf("Program has %d roots, want %d (EOF must not become a root)", len(program.Nodes), len(want))
	}
	for i, expected := range want {
		got := program.Nodes[i]
		if !reflect.DeepEqual(got.Token, expected.token) {
			t.Errorf("root %d token = %#v, want exact source token %#v", i, got.Token, expected.token)
		}
		if got.Kind != expected.kind || got.Executable != expected.executable {
			t.Errorf("root %d kind/executable = %v/%t, want %v/%t", i, got.Kind, got.Executable, expected.kind, expected.executable)
		}
		if len(got.Children) != len(expected.children) {
			t.Errorf("root %d has %d children, want %d", i, len(got.Children), len(expected.children))
			continue
		}
		for childIndex, childToken := range expected.children {
			if !reflect.DeepEqual(got.Children[childIndex].Token, childToken) {
				t.Errorf("root %d child %d token = %#v, want %#v", i, childIndex, got.Children[childIndex].Token, childToken)
			}
		}
	}
	if !reflect.DeepEqual(tokens[len(tokens)-1], eof) {
		t.Fatal("test fixture EOF token unexpectedly changed")
	}
	if p.pos != len(tokens) || p.depth != 0 {
		t.Fatalf("final parser state = pos %d depth %d, want %d/0", p.pos, p.depth, len(tokens))
	}
}


// FuzzParserTopLevelAtomicStreamsPreserveRootOrder generates valid atomic
// token streams and checks their Program roots retain exact source metadata.
func FuzzParserTopLevelAtomicStreamsPreserveRootOrder(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{0, 1, 2, 3, 4, 5, 6, 7, 8, 9},
		{9, 8, 7, 6, 5, 4, 3, 2, 1, 0},
		{2, 2, 7, 7, 8, 8, 0, 0},
		{255, 254, 253, 252, 251, 250},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 128 {
			input = input[:128]
		}
		tokens := make([]lexer.Token, 0, len(input)+1)
		wantExecutable := make([]bool, 0, len(input))
		offset := 0
		for i, selector := range input {
			var kind lexer.Kind
			var value any
			var tokenText string
			executable := false
			switch selector % 10 {
			case 0:
				kind, value = lexer.Integer, int64(int8(selector))*int64(i+1)
				tokenText = fmt.Sprintf("%d", value)
			case 1:
				kind, value = lexer.Real, float64(int8(selector))/float64(i+1)
				tokenText = fmt.Sprintf("%g", value)
			case 2:
				kind, value, executable = lexer.Name, fmt.Sprintf("name_%d", selector), true
				tokenText = value.(string)
			case 3:
				kind, value = lexer.LiteralName, fmt.Sprintf("literal_%d", selector)
				tokenText = "/" + value.(string)
			case 4:
				kind, value = lexer.ImmediatelyEvaluatedName, fmt.Sprintf("immediate_%d", selector)
				tokenText = "//" + value.(string)
			case 5:
				kind, value = lexer.String, fmt.Sprintf("string_%d", selector)
				tokenText = "(" + value.(string) + ")"
			case 6:
				kind, value = lexer.Boolean, selector&1 != 0
				tokenText = fmt.Sprint(value)
			case 7:
				literal := selector&0x80 != 0
				kind, value = lexer.EncodedName, lexer.EncodedSystemName{Index: uint32(selector) + uint32(i)*257, Literal: literal}
				executable = !literal
				tokenText = fmt.Sprintf("encoded_%d", selector)
			case 8:
				kind, value, tokenText = lexer.Null, nil, "null"
			default:
				kind, value, tokenText = lexer.Mark, nil, "mark"
			}
			start := lexer.Position{Offset: offset, Line: 1, Column: offset + 1}
			offset += len(tokenText) + 1
			end := lexer.Position{Offset: offset, Line: 1, Column: offset + 1}
			tokens = append(tokens, lexer.Token{
				Kind: kind, Text: tokenText, Value: value, Start: start, End: end,
			})
			wantExecutable = append(wantExecutable, executable)
		}
		eofStart := lexer.Position{Offset: offset, Line: 1, Column: offset + 1}
		tokens = append(tokens, lexer.Token{Kind: lexer.EOF, Start: eofStart, End: eofStart})

		p := New(tokens)
		program, err := p.Parse()
		if err != nil {
			t.Fatalf("Parse() rejected generated valid atomic stream: %v", err)
		}
		if program == nil || len(program.Nodes) != len(input) {
			got := -1
			if program != nil {
				got = len(program.Nodes)
			}
			t.Fatalf("Program root count = %d, want %d", got, len(input))
		}
		for i, expected := range tokens[:len(input)] {
			got := program.Nodes[i]
			if got.Kind != AtomNode || got.Executable != wantExecutable[i] {
				t.Fatalf("root %d = kind %v executable=%t, want AtomNode/%t", i, got.Kind, got.Executable, wantExecutable[i])
			}
			if !reflect.DeepEqual(got.Token, expected) {
				t.Fatalf("root %d token = %#v, want exact source token %#v", i, got.Token, expected)
			}
		}
		if p.pos != len(tokens) || p.depth != 0 {
			t.Fatalf("parser state = pos %d depth %d, want %d/0", p.pos, p.depth, len(tokens))
		}
	})
}


// TestParserDispatchesEveryLexerKind keeps the parser's token-kind switch
// exhaustive as the lexer vocabulary evolves.
func TestParserDispatchesEveryLexerKind(t *testing.T) {
	type dispatchCase struct {
		tokens       []lexer.Token
		accepted     bool
		nodeKind     NodeKind
		executable   bool
		childCount   int
	}
	cases := map[lexer.Kind]dispatchCase{
		lexer.Illegal: {tokens: []lexer.Token{{Kind: lexer.Illegal}}},
		lexer.EOF: {tokens: []lexer.Token{{Kind: lexer.EOF}}},
		lexer.Integer: {tokens: []lexer.Token{{Kind: lexer.Integer, Text: "5", Value: int64(5)}}, accepted: true, nodeKind: AtomNode},
		lexer.Real: {tokens: []lexer.Token{{Kind: lexer.Real, Text: "2.5", Value: float64(2.5)}}, accepted: true, nodeKind: AtomNode},
		lexer.Name: {tokens: []lexer.Token{{Kind: lexer.Name, Text: "add", Value: "add"}}, accepted: true, nodeKind: AtomNode, executable: true},
		lexer.LiteralName: {tokens: []lexer.Token{{Kind: lexer.LiteralName, Text: "/add", Value: "add"}}, accepted: true, nodeKind: AtomNode},
		lexer.String: {tokens: []lexer.Token{{Kind: lexer.String, Text: "(text)", Value: "text"}}, accepted: true, nodeKind: AtomNode},
		lexer.ArrayStart: {tokens: []lexer.Token{{Kind: lexer.ArrayStart}, {Kind: lexer.Integer, Value: int64(1)}, {Kind: lexer.ArrayEnd}}, accepted: true, nodeKind: ArrayNode, childCount: 1},
		lexer.ArrayEnd: {tokens: []lexer.Token{{Kind: lexer.ArrayEnd}}},
		lexer.ProcedureStart: {tokens: []lexer.Token{{Kind: lexer.ProcedureStart}, {Kind: lexer.Name, Value: "dup"}, {Kind: lexer.ProcedureEnd}}, accepted: true, nodeKind: ProcedureNode, executable: true, childCount: 1},
		lexer.ProcedureEnd: {tokens: []lexer.Token{{Kind: lexer.ProcedureEnd}}},
		lexer.DictionaryStart: {tokens: []lexer.Token{{Kind: lexer.DictionaryStart}, {Kind: lexer.LiteralName, Value: "key"}, {Kind: lexer.Integer, Value: int64(1)}, {Kind: lexer.DictionaryEnd}}, accepted: true, nodeKind: DictionaryNode, childCount: 2},
		lexer.DictionaryEnd: {tokens: []lexer.Token{{Kind: lexer.DictionaryEnd}}},
		lexer.ImmediatelyEvaluatedName: {tokens: []lexer.Token{{Kind: lexer.ImmediatelyEvaluatedName, Text: "//name", Value: "name"}}, accepted: true, nodeKind: AtomNode},
		lexer.Boolean: {tokens: []lexer.Token{{Kind: lexer.Boolean, Text: "true", Value: true}}, accepted: true, nodeKind: AtomNode},
		lexer.HomogeneousNumberArray: {tokens: []lexer.Token{{Kind: lexer.HomogeneousNumberArray, Value: []any{int64(3), float64(4.5)}}}, accepted: true, nodeKind: ArrayNode, childCount: 2},
		lexer.EncodedName: {tokens: []lexer.Token{{Kind: lexer.EncodedName, Value: lexer.EncodedSystemName{Index: 9}}}, accepted: true, nodeKind: AtomNode, executable: true},
		lexer.BinaryObjectSequence: {tokens: []lexer.Token{{
			Kind: lexer.BinaryObjectSequence,
			Value: &lexer.BinaryObjectSequence{
				TopLevelCount: 1,
				Objects: []lexer.BinaryObject{{Type: 1, Value: int64(11)}},
			},
		}}, accepted: true, nodeKind: ArrayNode, executable: true, childCount: 1},
		lexer.Null: {tokens: []lexer.Token{{Kind: lexer.Null, Text: "null"}}, accepted: true, nodeKind: AtomNode},
		lexer.Mark: {tokens: []lexer.Token{{Kind: lexer.Mark, Text: "mark"}}, accepted: true, nodeKind: AtomNode},
	}

	for kind := lexer.Illegal; kind <= lexer.Mark; kind++ {
		tc, ok := cases[kind]
		if !ok {
			t.Errorf("lexer.Kind %d (%s) has no parser dispatch case", kind, kind)
			continue
		}
		t.Run(kind.String(), func(t *testing.T) {
			position := lexer.Position{Offset: 13, Line: 2, Column: 6}
			tokens := append([]lexer.Token(nil), tc.tokens...)
			for i := range tokens {
				tokens[i].Start = position
				tokens[i].End = lexer.Position{Offset: position.Offset + 1, Line: position.Line, Column: position.Column + 1}
			}
			p := New(tokens)
			node, err := p.parseObject()
			if !tc.accepted {
				if err == nil || !reflect.DeepEqual(node, Node{}) {
					t.Fatalf("parseObject() = (%#v, %v), want zero node and syntax error", node, err)
				}
				if _, ok := err.(*SyntaxError); !ok {
					t.Fatalf("parseObject() error = %T, want *SyntaxError", err)
				}
				if p.pos != 0 || p.depth != 0 {
					t.Fatalf("rejected token state = pos %d depth %d, want 0/0", p.pos, p.depth)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseObject() rejected lexer.Kind %s: %v", kind, err)
			}
			if node.Kind != tc.nodeKind || node.Executable != tc.executable {
				t.Fatalf("node kind/executable = %v/%t, want %v/%t", node.Kind, node.Executable, tc.nodeKind, tc.executable)
			}
			if node.Token.Kind != kind || !reflect.DeepEqual(node.Token, tokens[0]) {
				t.Fatalf("node token = %#v, want source token %#v", node.Token, tokens[0])
			}
			if len(node.Children) != tc.childCount {
				t.Fatalf("node child count = %d, want %d", len(node.Children), tc.childCount)
			}
			if p.pos != len(tokens) || p.depth != 0 {
				t.Fatalf("accepted token state = pos %d depth %d, want %d/0", p.pos, p.depth, len(tokens))
			}
		})
	}
	t.Run("unknown future kind fails closed", func(t *testing.T) {
		p := New([]lexer.Token{{Kind: lexer.Kind(255)}})
		node, err := p.parseObject()
		if err == nil || !reflect.DeepEqual(node, Node{}) {
			t.Fatalf("unknown kind result = (%#v, %v), want zero node and error", node, err)
		}
		if p.pos != 0 || p.depth != 0 {
			t.Fatalf("unknown kind state = pos %d depth %d, want 0/0", p.pos, p.depth)
		}
	})
}


// TestParseNestedDictionariesPreserveMultipleBOSOperands verifies that repeated
// BOS values at different dictionary/array depths do not consume following
// operands or leak expansion state between token roots.
func TestParseNestedDictionariesPreserveMultipleBOSOperands(t *testing.T) {
	firstBOS := &lexer.BinaryObjectSequence{
		TopLevelCount: 2,
		Objects: []lexer.BinaryObject{
			{Type: 1, Value: int64(7)},
			{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 2, Length: 2}},
			{Type: 1, Value: int64(11)},
			{Type: 4, Value: true},
		},
	}
	secondBOS := &lexer.BinaryObjectSequence{
		TopLevelCount: 1,
		Objects: []lexer.BinaryObject{
			{Type: 3, Length: 8, Executable: true, Value: "execName"},
			{Type: 5, Length: 3, Executable: true, Value: "abc"},
		},
	}

	var tokens []lexer.Token
	offset := 0
	appendToken := func(kind lexer.Kind, text string, value any) lexer.Token {
		start := lexer.Position{Offset: offset, Line: 1, Column: offset + 1}
		offset += len(text) + 1
		end := lexer.Position{Offset: offset, Line: 1, Column: offset + 1}
		token := lexer.Token{Kind: kind, Text: text, Value: value, Start: start, End: end}
		tokens = append(tokens, token)
		return token
	}

	appendToken(lexer.DictionaryStart, "<<", nil)
	firstKey := appendToken(lexer.LiteralName, "/first", "first")
	firstBOSToken := appendToken(lexer.BinaryObjectSequence, "BOS-A", firstBOS)
	appendToken(lexer.LiteralName, "/nested", "nested")
	appendToken(lexer.DictionaryStart, "<<", nil)
	appendToken(lexer.LiteralName, "/second", "second")
	appendToken(lexer.ArrayStart, "[", nil)
	secondBOSToken := appendToken(lexer.BinaryObjectSequence, "BOS-B", secondBOS)
	tailToken := appendToken(lexer.LiteralName, "/tail", "tail")
	appendToken(lexer.Integer, "42", int64(42))
	appendToken(lexer.ArrayEnd, "]", nil)
	appendToken(lexer.DictionaryEnd, ">>", nil)
	lastKey := appendToken(lexer.LiteralName, "/last", "last")
	lastValue := appendToken(lexer.Integer, "9", int64(9))
	appendToken(lexer.DictionaryEnd, ">>", nil)
	eofPosition := lexer.Position{Offset: offset, Line: 1, Column: offset + 1}
	appendToken(lexer.EOF, "", nil)

	p := New(tokens)
	program, err := p.Parse()
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if program == nil || len(program.Nodes) != 1 {
		t.Fatalf("Program = %#v, want one root dictionary", program)
	}
	outer := program.Nodes[0]
	if outer.Kind != DictionaryNode || len(outer.Children) != 5 {
		t.Fatalf("outer dictionary = %#v, want five ordered operands", outer)
	}
	if !reflect.DeepEqual(outer.Children[0].Token, firstKey) {
		t.Errorf("first key token = %#v, want %#v", outer.Children[0].Token, firstKey)
	}
	first := outer.Children[1]
	if first.Kind != ArrayNode || !first.Executable || !reflect.DeepEqual(first.Token, firstBOSToken) || len(first.Children) != 2 {
		t.Fatalf("first BOS node = %#v, want executable array with two declared roots", first)
	}
	if first.Children[0].Token.Kind != lexer.Integer || first.Children[0].Token.Value != int64(7) {
		t.Errorf("first BOS root = %#v, want integer 7", first.Children[0])
	}
	referenced := first.Children[1]
	if referenced.Kind != ArrayNode || referenced.Executable || len(referenced.Children) != 2 {
		t.Fatalf("first BOS referenced array = %#v, want literal array with two children", referenced)
	}
	if referenced.Children[0].Token.Value != int64(11) || referenced.Children[1].Token.Kind != lexer.Boolean || referenced.Children[1].Token.Value != true {
		t.Errorf("first BOS referenced children = %#v, want [11 true]", referenced.Children)
	}

	nested := outer.Children[2]
	if nested.Kind != DictionaryNode || len(nested.Children) != 2 {
		t.Fatalf("nested dictionary = %#v, want two operands", nested)
	}
	if nested.Children[0].Token.Kind != lexer.LiteralName || nested.Children[0].Token.Value != "second" {
		t.Errorf("nested key = %#v, want literal name second", nested.Children[0])
	}
	array := nested.Children[1]
	if array.Kind != ArrayNode || len(array.Children) != 2 {
		t.Fatalf("nested array = %#v, want BOS and trailing operand", array)
	}
	second := array.Children[0]
	if second.Kind != ArrayNode || !second.Executable || !reflect.DeepEqual(second.Token, secondBOSToken) || len(second.Children) != 2 {
		t.Fatalf("second BOS node = %#v, want executable array with two children", second)
	}
	if second.Children[0].Token.Kind != lexer.Name || second.Children[0].Token.Value != "execName" || !second.Children[0].Executable {
		t.Errorf("second BOS name = %#v, want executable name execName", second.Children[0])
	}
	if second.Children[1].Token.Kind != lexer.String || second.Children[1].Token.Value != "abc" || !second.Children[1].Executable {
		t.Errorf("second BOS string = %#v, want executable string abc", second.Children[1])
	}
	if !reflect.DeepEqual(array.Children[1].Token, tailToken) {
		t.Errorf("operand after nested BOS = %#v, want %#v", array.Children[1].Token, tailToken)
	}
	if !reflect.DeepEqual(outer.Children[3].Token, lastKey) || !reflect.DeepEqual(outer.Children[4].Token, lastValue) {
		t.Errorf("outer trailing operands = (%#v, %#v), want (%#v, %#v)", outer.Children[3].Token, outer.Children[4].Token, lastKey, lastValue)
	}
	if outer.Token.Start != tokens[0].Start || outer.Token.End != tokens[0].End {
		t.Errorf("outer dictionary source span = %+v..%+v, want %+v..%+v", outer.Token.Start, outer.Token.End, tokens[0].Start, tokens[0].End)
	}
	if p.pos != len(tokens) || p.depth != 0 {
		t.Fatalf("final parser state = pos %d depth %d, want %d/0 (EOF at %+v)", p.pos, p.depth, len(tokens), eofPosition)
	}
}


// FuzzParserDictionaryBOSOperandsPreserveOrder generates dictionaries with
// repeated BOS values, both direct and nested in arrays, and checks siblings.
func FuzzParserDictionaryBOSOperandsPreserveOrder(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{0},
		{1, 2, 3, 4},
		{255, 0, 127, 128, 64},
		{9, 9, 9, 9, 9, 9},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 32 {
			input = input[:32]
		}
		var tokens []lexer.Token
		offset := 0
		appendToken := func(kind lexer.Kind, text string, value any) {
			start := lexer.Position{Offset: offset, Line: 1, Column: offset + 1}
			offset += len(text) + 1
			end := lexer.Position{Offset: offset, Line: 1, Column: offset + 1}
			tokens = append(tokens, lexer.Token{Kind: kind, Text: text, Value: value, Start: start, End: end})
		}
		appendToken(lexer.DictionaryStart, "<<", nil)
		for i, selector := range input {
			key := fmt.Sprintf("key_%d", i)
			appendToken(lexer.LiteralName, "/"+key, key)
			bos := &lexer.BinaryObjectSequence{
				TopLevelCount: 1,
				Objects: []lexer.BinaryObject{{Type: 1, Value: int64(selector)}},
			}
			bosText := fmt.Sprintf("BOS_%d", i)
			if selector&1 == 0 {
				appendToken(lexer.BinaryObjectSequence, bosText, bos)
				continue
			}
			appendToken(lexer.ArrayStart, "[", nil)
			appendToken(lexer.BinaryObjectSequence, bosText, bos)
			appendToken(lexer.Integer, fmt.Sprintf("%d", int64(selector)+100), int64(selector)+100)
			appendToken(lexer.ArrayEnd, "]", nil)
		}
		appendToken(lexer.DictionaryEnd, ">>", nil)
		eofPosition := lexer.Position{Offset: offset, Line: 1, Column: offset + 1}
		appendToken(lexer.EOF, "", nil)

		p := New(tokens)
		program, err := p.Parse()
		if err != nil {
			t.Fatalf("Parse() rejected generated dictionary/BOS stream: %v", err)
		}
		if program == nil || len(program.Nodes) != 1 {
			t.Fatalf("Program = %#v, want one dictionary root", program)
		}
		dict := program.Nodes[0]
		if dict.Kind != DictionaryNode || len(dict.Children) != len(input)*2 {
			t.Fatalf("dictionary has kind %v and %d operands, want DictionaryNode/%d", dict.Kind, len(dict.Children), len(input)*2)
		}
		for i, selector := range input {
			keyNode, valueNode := dict.Children[i*2], dict.Children[i*2+1]
			wantKey := fmt.Sprintf("key_%d", i)
			if keyNode.Token.Kind != lexer.LiteralName || keyNode.Token.Value != wantKey {
				t.Fatalf("operand %d key = %#v, want literal name %q", i, keyNode.Token, wantKey)
			}
			if selector&1 == 0 {
				if valueNode.Kind != ArrayNode || !valueNode.Executable || len(valueNode.Children) != 1 {
					t.Fatalf("operand %d direct BOS value = %#v, want executable one-child array", i, valueNode)
				}
				if valueNode.Children[0].Token.Kind != lexer.Integer || valueNode.Children[0].Token.Value != int64(selector) {
					t.Fatalf("operand %d BOS child = %#v, want integer %d", i, valueNode.Children[0], selector)
				}
				continue
			}
			if valueNode.Kind != ArrayNode || valueNode.Executable || len(valueNode.Children) != 2 {
				t.Fatalf("operand %d nested array = %#v, want literal array with two children", i, valueNode)
			}
			bosNode := valueNode.Children[0]
			if bosNode.Kind != ArrayNode || !bosNode.Executable || len(bosNode.Children) != 1 {
				t.Fatalf("operand %d nested BOS = %#v, want executable one-child array", i, bosNode)
			}
			if bosNode.Children[0].Token.Kind != lexer.Integer || bosNode.Children[0].Token.Value != int64(selector) {
				t.Fatalf("operand %d nested BOS child = %#v, want integer %d", i, bosNode.Children[0], selector)
			}
			tail := valueNode.Children[1]
			wantTail := int64(selector) + 100
			if tail.Token.Kind != lexer.Integer || tail.Token.Value != wantTail {
				t.Fatalf("operand %d trailing array sibling = %#v, want integer %d", i, tail, wantTail)
			}
		}
		if p.pos != len(tokens) || p.depth != 0 {
			t.Fatalf("final parser state = pos %d depth %d, want %d/0 (EOF at %+v)", p.pos, p.depth, len(tokens), eofPosition)
		}
	})
}


// FuzzParserMixedBOSPrimitiveAndCharacterRecordsPreserveOrder exercises the
// interleaved materialization of all supported non-array BOS record types.
func FuzzParserMixedBOSPrimitiveAndCharacterRecordsPreserveOrder(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{0, 1, 2, 3, 4, 5, 6, 7},
		{7, 6, 5, 4, 3, 2, 1, 0},
		{255, 128, 64, 32, 16, 8, 4, 2, 1},
		{3, 3, 5, 5, 6, 6},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 64 {
			input = input[:64]
		}
		objects := make([]lexer.BinaryObject, 0, len(input))
		want := make([]struct {
			kind       lexer.Kind
			value      any
			executable bool
		}, 0, len(input))
		for i, selector := range input {
			executable := selector&0x40 != 0
			switch selector % 8 {
			case 0:
				objects = append(objects, lexer.BinaryObject{Type: 0})
				want = append(want, struct {
					kind       lexer.Kind
					value      any
					executable bool
				}{kind: lexer.Null})
			case 1:
				value := int64(int8(selector))*int64(i+1)
				objects = append(objects, lexer.BinaryObject{Type: 1, Value: value})
				want = append(want, struct {
					kind       lexer.Kind
					value      any
					executable bool
				}{kind: lexer.Integer, value: value})
			case 2:
				value := float64(int8(selector)) / float64(i+1)
				scale := uint16(selector & 31)
				objects = append(objects, lexer.BinaryObject{Type: 2, Length: scale, Value: value, Executable: executable})
				want = append(want, struct {
					kind       lexer.Kind
					value      any
					executable bool
				}{kind: lexer.Real, value: value})
			case 3:
				if selector&0x80 != 0 {
					encoded := lexer.EncodedSystemName{Index: uint32(selector) + uint32(i)*257, Literal: selector&0x20 != 0}
					objects = append(objects, lexer.BinaryObject{Type: 3, Length: ^uint16(0), Value: encoded, Executable: executable})
					want = append(want, struct {
						kind       lexer.Kind
						value      any
						executable bool
					}{kind: lexer.EncodedName, value: encoded, executable: !encoded.Literal})
				} else {
					value := fmt.Sprintf("name_%d_界", selector)
					objects = append(objects, lexer.BinaryObject{Type: 3, Length: uint16(len(value)), Value: value, Executable: executable})
					want = append(want, struct {
						kind       lexer.Kind
						value      any
						executable bool
					}{kind: func() lexer.Kind { if executable { return lexer.Name }; return lexer.LiteralName }(), value: value, executable: executable})
				}
			case 4:
				value := selector&1 != 0
				objects = append(objects, lexer.BinaryObject{Type: 4, Value: value, Executable: executable})
				want = append(want, struct {
					kind       lexer.Kind
					value      any
					executable bool
				}{kind: lexer.Boolean, value: value})
			case 5:
				value := ""
				if selector&1 != 0 {
					value = fmt.Sprintf("text_%d_雪", selector)
				}
				objects = append(objects, lexer.BinaryObject{Type: 5, Length: uint16(len(value)), Value: value, Executable: executable})
				want = append(want, struct {
					kind       lexer.Kind
					value      any
					executable bool
				}{kind: lexer.String, value: value, executable: executable})
			case 6:
				if selector&0x80 != 0 {
					encoded := lexer.EncodedSystemName{Index: uint32(selector) + uint32(i)*131, Literal: selector&0x20 != 0}
					objects = append(objects, lexer.BinaryObject{Type: 6, Length: ^uint16(0), Value: encoded, Executable: executable})
					want = append(want, struct {
						kind       lexer.Kind
						value      any
						executable bool
					}{kind: lexer.ImmediatelyEvaluatedName, value: encoded})
				} else {
					value := fmt.Sprintf("immediate_%d_名", selector)
					objects = append(objects, lexer.BinaryObject{Type: 6, Length: uint16(len(value)), Value: value, Executable: executable})
					want = append(want, struct {
						kind       lexer.Kind
						value      any
						executable bool
					}{kind: lexer.ImmediatelyEvaluatedName, value: value})
				}
			case 7:
				objects = append(objects, lexer.BinaryObject{Type: 10, Executable: executable})
				want = append(want, struct {
					kind       lexer.Kind
					value      any
					executable bool
				}{kind: lexer.Mark})
			}
		}
		if len(objects) == 0 {
			objects = append(objects, lexer.BinaryObject{Type: 0})
			want = append(want, struct {
				kind       lexer.Kind
				value      any
				executable bool
			}{kind: lexer.Null})
		}
		sequence := &lexer.BinaryObjectSequence{TopLevelCount: len(objects), Objects: objects}
		start := lexer.Position{Offset: 3, Line: 1, Column: 4}
		end := lexer.Position{Offset: 9, Line: 1, Column: 10}
		bosToken := lexer.Token{Kind: lexer.BinaryObjectSequence, Text: "BOS", Value: sequence, Start: start, End: end}
		eofPosition := lexer.Position{Offset: 10, Line: 1, Column: 11}
		tokens := []lexer.Token{bosToken, {Kind: lexer.EOF, Start: eofPosition, End: eofPosition}}

		p := New(tokens)
		program, err := p.Parse()
		if err != nil {
			t.Fatalf("Parse() rejected generated valid mixed BOS records: %v", err)
		}
		if program == nil || len(program.Nodes) != 1 {
			t.Fatalf("Program = %#v, want one BOS root", program)
		}
		root := program.Nodes[0]
		if root.Kind != ArrayNode || !root.Executable || !reflect.DeepEqual(root.Token, bosToken) {
			t.Fatalf("BOS root = %#v, want executable array retaining source token", root)
		}
		if len(root.Children) != len(want) {
			t.Fatalf("BOS child count = %d, want %d", len(root.Children), len(want))
		}
		for i, expected := range want {
			got := root.Children[i]
			if got.Kind != AtomNode || got.Token.Kind != expected.kind || got.Executable != expected.executable {
				t.Fatalf("child %d kind/token/executable = %v/%v/%t, want AtomNode/%v/%t", i, got.Kind, got.Token.Kind, got.Executable, expected.kind, expected.executable)
			}
			if !reflect.DeepEqual(got.Token.Value, expected.value) {
				t.Fatalf("child %d payload = %#v, want %#v", i, got.Token.Value, expected.value)
			}
			if got.Token.Start != start || got.Token.End != end {
				t.Fatalf("child %d source span = %+v..%+v, want %+v..%+v", i, got.Token.Start, got.Token.End, start, end)
			}
		}
		if p.pos != len(tokens) || p.depth != 0 {
			t.Fatalf("final parser state = pos %d depth %d, want %d/0", p.pos, p.depth, len(tokens))
		}
	})
}


// FuzzParserOverlappingBOSArrayGraphsExpandRootsIndependently exercises
// overlapping nested array ranges, a cycle-closing reference, and mixed leaves.
func FuzzParserOverlappingBOSArrayGraphsExpandRootsIndependently(f *testing.F) {
	for _, seed := range [][]byte{
		{0, 1, 2, 3, 4, 5, 6},
		{255, 254, 253, 252, 251, 250, 249},
		{0x40, 0x80, 0xc0, 0x20, 0x60, 0xa0, 0xe0},
		{},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 64 {
			input = input[:64]
		}
		byteAt := func(index int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[index%len(input)]
		}
		makeLeaf := func(selector byte) (lexer.BinaryObject, lexer.Kind, any, bool) {
			executable := selector&0x40 != 0
			switch selector % 5 {
			case 0:
				value := int64(int8(selector)) * 17
				return lexer.BinaryObject{Type: 1, Value: value, Executable: executable}, lexer.Integer, value, false
			case 1:
				value := float64(int8(selector)) / 7
				return lexer.BinaryObject{Type: 2, Length: uint16(selector & 31), Value: value, Executable: executable}, lexer.Real, value, false
			case 2:
				value := fmt.Sprintf("n_%d_界", selector)
				return lexer.BinaryObject{Type: 3, Length: uint16(len(value)), Value: value, Executable: executable}, func() lexer.Kind {
					if executable { return lexer.Name }
					return lexer.LiteralName
				}(), value, executable
			case 3:
				value := selector&1 != 0
				return lexer.BinaryObject{Type: 4, Value: value, Executable: executable}, lexer.Boolean, value, false
			default:
				value := ""
				if selector&1 != 0 {
					value = fmt.Sprintf("s_%d_雪", selector)
				}
				return lexer.BinaryObject{Type: 5, Length: uint16(len(value)), Value: value, Executable: executable}, lexer.String, value, executable
			}
		}

		first, firstKind, firstValue, firstExec := makeLeaf(byteAt(0))
		last, lastKind, lastValue, lastExec := makeLeaf(byteAt(1))
		rootExecA := byteAt(3)&1 != 0
		rootExecB := byteAt(4)&1 != 0
		nestedExec := byteAt(5)&1 != 0

		// Roots 0 and 1 overlap. Both reach record 3, whose [3,5) range
		// includes itself and record 4, creating a finite cycle closure.
		objects := []lexer.BinaryObject{
			{Type: 9, Length: 3, Value: lexer.BinaryArrayReference{Offset: 2, Length: 3}, Executable: rootExecA},
			{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 3, Length: 2}, Executable: rootExecB},
			first,
			{Type: 9, Length: 2, Value: lexer.BinaryArrayReference{Offset: 3, Length: 2}, Executable: nestedExec},
			last,
		}
		sequence := &lexer.BinaryObjectSequence{TopLevelCount: 2, Objects: objects}
		start := lexer.Position{Offset: 11, Line: 2, Column: 3}
		end := lexer.Position{Offset: 51, Line: 2, Column: 43}
		eof := lexer.Position{Offset: 52, Line: 2, Column: 44}
		tokens := []lexer.Token{
			{Kind: lexer.BinaryObjectSequence, Text: "BOS", Value: sequence, Start: start, End: end},
			{Kind: lexer.EOF, Start: eof, End: eof},
		}
		p := New(tokens)
		program, err := p.Parse()
		if err != nil {
			t.Fatalf("Parse() rejected valid overlapping BOS graph: %v", err)
		}
		if program == nil || len(program.Nodes) != 1 {
			t.Fatalf("Program = %#v, want one BOS root", program)
		}
		root := program.Nodes[0]
		if root.Kind != ArrayNode || !root.Executable || root.Token.Start != start || root.Token.End != end {
			t.Fatalf("BOS root = %#v, want executable root with source span", root)
		}
		if len(root.Children) != 2 {
			t.Fatalf("BOS top-level children = %d, want 2", len(root.Children))
		}

		checkLeaf := func(label string, node Node, kind lexer.Kind, value any, executable bool) {
			t.Helper()
			if node.Kind != AtomNode || node.Token.Kind != kind || node.Executable != executable {
				t.Errorf("%s kind/token/executable = %v/%v/%t, want AtomNode/%v/%t", label, node.Kind, node.Token.Kind, node.Executable, kind, executable)
			}
			if !reflect.DeepEqual(node.Token.Value, value) {
				t.Errorf("%s value = %#v, want %#v", label, node.Token.Value, value)
			}
			if node.Token.Start != start || node.Token.End != end {
				t.Errorf("%s span = %+v..%+v, want %+v..%+v", label, node.Token.Start, node.Token.End, start, end)
			}
		}
		checkArray := func(label string, node Node, executable bool, children int) {
			t.Helper()
			if node.Kind != ArrayNode || node.Token.Kind != lexer.ArrayStart || node.Executable != executable || len(node.Children) != children {
				t.Errorf("%s = kind %v token %v executable %t children %d; want ArrayNode/ArrayStart/%t/%d", label, node.Kind, node.Token.Kind, node.Executable, len(node.Children), executable, children)
			}
			if node.Token.Start != start || node.Token.End != end {
				t.Errorf("%s span = %+v..%+v, want %+v..%+v", label, node.Token.Start, node.Token.End, start, end)
			}
		}

		rootA, rootB := root.Children[0], root.Children[1]
		checkArray("first root reference", rootA, rootExecA, 3)
		checkArray("second root reference", rootB, rootExecB, 2)
		checkLeaf("first root first leaf", rootA.Children[0], firstKind, firstValue, firstExec)
		checkArray("first root nested shared range", rootA.Children[1], nestedExec, 2)
		checkLeaf("first root final leaf", rootA.Children[2], lastKind, lastValue, lastExec)
		checkArray("second root shared range", rootB.Children[0], nestedExec, 2)
		checkLeaf("second root final leaf", rootB.Children[1], lastKind, lastValue, lastExec)

		for _, item := range []struct {
			label string
			node  Node
		}{
			{"first root cycle closure", rootA.Children[1].Children[0]},
			{"second root cycle closure", rootB.Children[0].Children[0]},
		} {
			checkArray(item.label, item.node, nestedExec, 0)
		}
		checkLeaf("first root shared leaf", rootA.Children[1].Children[1], lastKind, lastValue, lastExec)
		checkLeaf("second root shared leaf", rootB.Children[0].Children[1], lastKind, lastValue, lastExec)

		// Expanding the same record range from distinct roots must yield
		// independent AST nodes rather than shared mutable child slices.
		rootA.Children[1].Children[1].Token.Value = "mutated"
		if !reflect.DeepEqual(rootB.Children[0].Children[1].Token.Value, lastValue) {
			t.Errorf("second root shared-range value changed after first-root mutation: %#v", rootB.Children[0].Children[1].Token.Value)
		}
		if p.pos != len(tokens) || p.depth != 0 {
			t.Fatalf("final parser state = pos %d depth %d, want %d/0", p.pos, p.depth, len(tokens))
		}
	})
}


// FuzzParserBOSEmptyArrayReferenceBoundariesPreserveMetadata checks every
// generated zero-length reference at object-table boundaries and nearby errors.
func FuzzParserBOSEmptyArrayReferenceBoundariesPreserveMetadata(f *testing.F) {
	for _, seed := range [][]byte{
		{0},
		{1, 2, 3, 4, 5, 6, 7, 8},
		{255, 254, 253, 252, 251, 250},
		{0x40, 0x41, 0x42, 0x43},
		{},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 64 {
			input = input[:64]
		}
		count := len(input)
		if count == 0 {
			count = 1
		}
		objects := make([]lexer.BinaryObject, count)
		wantOffsets := make([]int, count)
		wantExecutable := make([]bool, count)
		for i := range objects {
			var selector byte
			if len(input) > 0 {
				selector = input[i]
			}
			offset := int(selector) % (count + 1)
			executable := selector&0x80 != 0
			wantOffsets[i] = offset
			wantExecutable[i] = executable
			objects[i] = lexer.BinaryObject{
				Type: 9, Length: 0,
				Value: lexer.BinaryArrayReference{Offset: offset, Length: 0},
				Executable: executable,
			}
		}
		sequence := &lexer.BinaryObjectSequence{TopLevelCount: count, Objects: objects}
		start := lexer.Position{Offset: 211, Line: 21, Column: 2}
		end := lexer.Position{Offset: 239, Line: 21, Column: 30}
		eof := lexer.Position{Offset: 240, Line: 21, Column: 31}
		tokens := []lexer.Token{
			{Kind: lexer.BinaryObjectSequence, Text: "BOS", Value: sequence, Start: start, End: end},
			{Kind: lexer.EOF, Start: eof, End: eof},
		}
		p := New(tokens)
		program, err := p.Parse()
		if err != nil {
			t.Fatalf("Parse() rejected valid empty reference boundary graph: %v", err)
		}
		if program == nil || len(program.Nodes) != 1 {
			t.Fatalf("Program = %#v, want one BOS root", program)
		}
		root := program.Nodes[0]
		if root.Kind != ArrayNode || !root.Executable || len(root.Children) != count {
			t.Fatalf("BOS root = kind %v executable %t children %d, want ArrayNode/true/%d", root.Kind, root.Executable, len(root.Children), count)
		}
		for i, child := range root.Children {
			want := lexer.BinaryArrayReference{Offset: wantOffsets[i], Length: 0}
			got, ok := child.Token.Value.(lexer.BinaryArrayReference)
			if child.Kind != ArrayNode || child.Token.Kind != lexer.ArrayStart || len(child.Children) != 0 ||
				!ok || got != want || child.Executable != wantExecutable[i] {
				t.Errorf("empty reference %d = %#v, want empty array ref %+v executable %t", i, child, want, wantExecutable[i])
			}
			if child.Token.Start != start || child.Token.End != end {
				t.Errorf("empty reference %d span = %+v..%+v, want %+v..%+v", i, child.Token.Start, child.Token.End, start, end)
			}
			for j := 0; j < i; j++ {
				if &root.Children[j] == &root.Children[i] {
					t.Fatalf("empty references %d and %d unexpectedly share a node slot", j, i)
				}
			}
		}
		if p.pos != len(tokens) || p.depth != 0 {
			t.Fatalf("final parser state = pos %d depth %d, want %d/0", p.pos, p.depth, len(tokens))
		}

		// Empty ranges permit the exact object-table end, but not negative
		// offsets or the first position beyond that boundary.
		position := lexer.Position{Offset: 247, Line: 22, Column: 8}
		for _, invalidOffset := range []int{-1, count + 1} {
			invalidSequence := &lexer.BinaryObjectSequence{Objects: []lexer.BinaryObject{
				{Type: 9, Length: 0, Value: lexer.BinaryArrayReference{Offset: invalidOffset, Length: 0}},
			}}
			path := map[int]bool{91: true}
			_, err := binaryObjectNode(invalidSequence, 0, path, 1, position, position, 8)
			syntaxErr, ok := err.(*SyntaxError)
			if !ok || syntaxErr.Message != "binary array reference is outside sequence" {
				t.Errorf("invalid empty offset %d error = %#v, want out-of-sequence SyntaxError", invalidOffset, err)
			}
			if ok && syntaxErr.Position != position {
				t.Errorf("invalid empty offset %d position = %+v, want %+v", invalidOffset, syntaxErr.Position, position)
			}
			if len(path) != 1 || !path[91] {
				t.Errorf("invalid empty offset %d changed caller path: %#v", invalidOffset, path)
			}
		}
	})
}


// FuzzParserBOSEmptyReferenceFailureAtomicity verifies that a malformed
// zero-length array reference cannot expose a partially materialized BOS node.
func FuzzParserBOSEmptyReferenceFailureAtomicity(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{1},
		{2, 3, 4, 5, 6},
		{255, 128, 64, 32, 16, 8},
		{7, 7, 7, 7, 7, 7, 7, 7},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 32 {
			input = input[:32]
		}
		byteAt := func(index int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[index%len(input)]
		}
		count := len(input)%16 + 1
		failureIndex := int(byteAt(1)) % count
		prefixCount := int(byteAt(2) % 3)
		negativeOffset := byteAt(3)&1 != 0

		objects := make([]lexer.BinaryObject, count)
		for i := range objects {
			selector := byteAt(i + 4)
			offset := int(selector) % (count + 1)
			if i == failureIndex {
				if negativeOffset {
					offset = -1
				} else {
					offset = count + 1
				}
			}
			objects[i] = lexer.BinaryObject{
				Type: 9, Length: 0,
				Value: lexer.BinaryArrayReference{Offset: offset, Length: 0},
				Executable: selector&0x80 != 0,
			}
		}

		start := lexer.Position{Offset: 301, Line: 31, Column: 2}
		end := lexer.Position{Offset: 349, Line: 31, Column: 50}
		tokens := make([]lexer.Token, 0, prefixCount+2)
		for i := 0; i < prefixCount; i++ {
			position := lexer.Position{Offset: i, Line: 1, Column: i + 1}
			tokens = append(tokens, lexer.Token{
				Kind: lexer.Integer, Text: fmt.Sprint(i), Value: int64(i),
				Start: position, End: position,
			})
		}
		tokens = append(tokens, lexer.Token{
			Kind: lexer.BinaryObjectSequence, Text: "BOS",
			Value: &lexer.BinaryObjectSequence{TopLevelCount: count, Objects: objects},
			Start: start, End: end,
		})
		eof := lexer.Position{Offset: 350, Line: 31, Column: 51}
		tokens = append(tokens, lexer.Token{Kind: lexer.EOF, Start: eof, End: eof})

		p := New(tokens)
		program, err := p.Parse()
		if program != nil {
			t.Fatalf("Parse() returned partial Program %#v after malformed BOS root %d", program, failureIndex)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("Parse() error = %#v, want *SyntaxError", err)
		}
		wantMessage := "binary array reference is outside sequence"
		if negativeOffset {
			wantMessage = "binary array reference has negative offset or length"
		}
		if syntaxErr.Message != wantMessage || syntaxErr.Position != start {
			t.Fatalf("Parse() error = %#v, want %q at %+v", syntaxErr, wantMessage, start)
		}
		if p.pos != prefixCount || p.depth != 0 {
			t.Fatalf("parser state after BOS failure = pos %d depth %d, want %d/0", p.pos, p.depth, prefixCount)
		}

		again, repeatedErr := p.Parse()
		if again != nil || repeatedErr != err {
			t.Fatalf("repeated Parse() = (%#v, %v), want (nil, cached %v)", again, repeatedErr, err)
		}
		if p.pos != prefixCount || p.depth != 0 {
			t.Fatalf("parser state after cached failure = pos %d depth %d, want %d/0", p.pos, p.depth, prefixCount)
		}
	})
}


// FuzzParserNestedArrayBOSErrorRollback verifies that a BOS materialization
// error unwinds every enclosing ordinary Array without leaking partial nodes.
func FuzzParserNestedArrayBOSErrorRollback(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{1, 2, 3, 4, 5, 6},
		{255, 254, 253, 252, 251, 250},
		{0x40, 0x80, 0xc0, 0x20, 0x60, 0xa0, 0xe0},
		{7, 7, 7, 7, 7, 7, 7, 7},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 64 {
			input = input[:64]
		}
		byteAt := func(index int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[index%len(input)]
		}

		nestedDepth := int(byteAt(0)%4) + 1
		prefixCount := int(byteAt(1) % 3)
		objectCount := int(byteAt(2)%5) + 2
		failureIndex := int(byteAt(3)) % objectCount
		negativeOffset := byteAt(4)&1 != 0

		objects := make([]lexer.BinaryObject, objectCount)
		for i := range objects {
			offset := int(byteAt(i+5)) % (objectCount + 1)
			if i == failureIndex {
				if negativeOffset {
					offset = -1
				} else {
					offset = objectCount + 1
				}
			}
			objects[i] = lexer.BinaryObject{
				Type: 9, Length: 0,
				Value: lexer.BinaryArrayReference{Offset: offset, Length: 0},
				Executable: byteAt(i+5)&0x80 != 0,
			}
		}

		tokens := make([]lexer.Token, 0, prefixCount+nestedDepth*2+2)
		for i := 0; i < prefixCount; i++ {
			position := lexer.Position{Offset: i + 1, Line: 1, Column: i + 2}
			tokens = append(tokens, lexer.Token{
				Kind: lexer.Integer, Text: fmt.Sprint(i), Value: int64(i),
				Start: position, End: position,
			})
		}
		for i := 0; i < nestedDepth; i++ {
			start := lexer.Position{Offset: 100 + i, Line: 8, Column: 1 + i}
			end := lexer.Position{Offset: 101 + i, Line: 8, Column: 2 + i}
			tokens = append(tokens, lexer.Token{Kind: lexer.ArrayStart, Text: "[", Start: start, End: end})
		}

		bosStart := lexer.Position{Offset: 200, Line: 12, Column: 4}
		bosEnd := lexer.Position{Offset: 240, Line: 12, Column: 44}
		tokens = append(tokens, lexer.Token{
			Kind: lexer.BinaryObjectSequence, Text: "BOS",
			Value: &lexer.BinaryObjectSequence{TopLevelCount: objectCount, Objects: objects},
			Start: bosStart, End: bosEnd,
		})
		for i := nestedDepth - 1; i >= 0; i-- {
			position := lexer.Position{Offset: 300 + i, Line: 13, Column: 1 + i}
			tokens = append(tokens, lexer.Token{Kind: lexer.ArrayEnd, Text: "]", Start: position, End: position})
		}
		eof := lexer.Position{Offset: 400, Line: 14, Column: 1}
		tokens = append(tokens, lexer.Token{Kind: lexer.EOF, Start: eof, End: eof})

		p := New(tokens)
		program, err := p.Parse()
		if program != nil {
			t.Fatalf("Parse() returned partial Program %#v after nested BOS failure", program)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("Parse() error = %#v, want *SyntaxError", err)
		}
		wantMessage := "binary array reference is outside sequence"
		if negativeOffset {
			wantMessage = "binary array reference has negative offset or length"
		}
		if syntaxErr.Message != wantMessage || syntaxErr.Position != bosStart {
			t.Fatalf("Parse() error = %#v, want %q at %+v", syntaxErr, wantMessage, bosStart)
		}
		if p.pos != prefixCount || p.depth != 0 {
			t.Fatalf("parser state after nested BOS failure = pos %d depth %d, want %d/0", p.pos, p.depth, prefixCount)
		}

		again, repeatedErr := p.Parse()
		if again != nil || repeatedErr != err {
			t.Fatalf("repeated Parse() = (%#v, %v), want (nil, cached %v)", again, repeatedErr, err)
		}
		if p.pos != prefixCount || p.depth != 0 {
			t.Fatalf("parser state after cached nested failure = pos %d depth %d, want %d/0", p.pos, p.depth, prefixCount)
		}
	})
}


// FuzzParserNestedProcedureBOSErrorRollback verifies that BOS materialization
// failures unwind executable Procedure composites without exposing partial nodes.
func FuzzParserNestedProcedureBOSErrorRollback(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{1, 2, 3, 4, 5, 6},
		{255, 254, 253, 252, 251, 250},
		{0x40, 0x80, 0xc0, 0x20, 0x60, 0xa0, 0xe0},
		{9, 9, 9, 9, 9, 9, 9, 9},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 64 {
			input = input[:64]
		}
		byteAt := func(index int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[index%len(input)]
		}

		nestedDepth := int(byteAt(0)%4) + 1
		prefixCount := int(byteAt(1) % 3)
		objectCount := int(byteAt(2)%5) + 2
		failureIndex := int(byteAt(3)) % objectCount
		negativeOffset := byteAt(4)&1 != 0

		objects := make([]lexer.BinaryObject, objectCount)
		for i := range objects {
			offset := int(byteAt(i+5)) % (objectCount + 1)
			if i == failureIndex {
				if negativeOffset {
					offset = -1
				} else {
					offset = objectCount + 1
				}
			}
			objects[i] = lexer.BinaryObject{
				Type: 9, Length: 0,
				Value: lexer.BinaryArrayReference{Offset: offset, Length: 0},
				Executable: byteAt(i+5)&0x80 != 0,
			}
		}

		tokens := make([]lexer.Token, 0, prefixCount+nestedDepth*2+2)
		for i := 0; i < prefixCount; i++ {
			position := lexer.Position{Offset: i + 1, Line: 1, Column: i + 2}
			tokens = append(tokens, lexer.Token{
				Kind: lexer.Integer, Text: fmt.Sprint(i), Value: int64(i),
				Start: position, End: position,
			})
		}
		for i := 0; i < nestedDepth; i++ {
			start := lexer.Position{Offset: 500 + i, Line: 18, Column: 1 + i}
			end := lexer.Position{Offset: 501 + i, Line: 18, Column: 2 + i}
			tokens = append(tokens, lexer.Token{Kind: lexer.ProcedureStart, Text: "{", Start: start, End: end})
		}

		bosStart := lexer.Position{Offset: 600, Line: 22, Column: 6}
		bosEnd := lexer.Position{Offset: 640, Line: 22, Column: 46}
		tokens = append(tokens, lexer.Token{
			Kind: lexer.BinaryObjectSequence, Text: "BOS",
			Value: &lexer.BinaryObjectSequence{TopLevelCount: objectCount, Objects: objects},
			Start: bosStart, End: bosEnd,
		})
		for i := nestedDepth - 1; i >= 0; i-- {
			position := lexer.Position{Offset: 700 + i, Line: 23, Column: 1 + i}
			tokens = append(tokens, lexer.Token{Kind: lexer.ProcedureEnd, Text: "}", Start: position, End: position})
		}
		eof := lexer.Position{Offset: 800, Line: 24, Column: 1}
		tokens = append(tokens, lexer.Token{Kind: lexer.EOF, Start: eof, End: eof})

		p := New(tokens)
		program, err := p.Parse()
		if program != nil {
			t.Fatalf("Parse() returned partial Program %#v after nested Procedure BOS failure", program)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("Parse() error = %#v, want *SyntaxError", err)
		}
		wantMessage := "binary array reference is outside sequence"
		if negativeOffset {
			wantMessage = "binary array reference has negative offset or length"
		}
		if syntaxErr.Message != wantMessage || syntaxErr.Position != bosStart {
			t.Fatalf("Parse() error = %#v, want %q at %+v", syntaxErr, wantMessage, bosStart)
		}
		if p.pos != prefixCount || p.depth != 0 {
			t.Fatalf("parser state after nested Procedure BOS failure = pos %d depth %d, want %d/0", p.pos, p.depth, prefixCount)
		}

		again, repeatedErr := p.Parse()
		if again != nil || repeatedErr != err {
			t.Fatalf("repeated Parse() = (%#v, %v), want (nil, cached %v)", again, repeatedErr, err)
		}
		if p.pos != prefixCount || p.depth != 0 {
			t.Fatalf("parser state after cached Procedure failure = pos %d depth %d, want %d/0", p.pos, p.depth, prefixCount)
		}
	})
}


// FuzzParserNestedDictionaryBOSErrorRollback verifies that BOS materialization
// failures unwind Dictionary composites without exposing partial nodes.
func FuzzParserNestedDictionaryBOSErrorRollback(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{1, 2, 3, 4, 5, 6},
		{255, 254, 253, 252, 251, 250},
		{0x40, 0x80, 0xc0, 0x20, 0x60, 0xa0, 0xe0},
		{11, 11, 11, 11, 11, 11, 11, 11},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 64 {
			input = input[:64]
		}
		byteAt := func(index int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[index%len(input)]
		}

		nestedDepth := int(byteAt(0)%4) + 1
		prefixCount := int(byteAt(1) % 3)
		objectCount := int(byteAt(2)%5) + 2
		failureIndex := int(byteAt(3)) % objectCount
		negativeOffset := byteAt(4)&1 != 0

		objects := make([]lexer.BinaryObject, objectCount)
		for i := range objects {
			offset := int(byteAt(i+5)) % (objectCount + 1)
			if i == failureIndex {
				if negativeOffset {
					offset = -1
				} else {
					offset = objectCount + 1
				}
			}
			objects[i] = lexer.BinaryObject{
				Type: 9, Length: 0,
				Value: lexer.BinaryArrayReference{Offset: offset, Length: 0},
				Executable: byteAt(i+5)&0x80 != 0,
			}
		}

		tokens := make([]lexer.Token, 0, prefixCount+nestedDepth*2+2)
		for i := 0; i < prefixCount; i++ {
			position := lexer.Position{Offset: i + 1, Line: 1, Column: i + 2}
			tokens = append(tokens, lexer.Token{
				Kind: lexer.Integer, Text: fmt.Sprint(i), Value: int64(i),
				Start: position, End: position,
			})
		}
		for i := 0; i < nestedDepth; i++ {
			start := lexer.Position{Offset: 900 + i, Line: 28, Column: 1 + i}
			end := lexer.Position{Offset: 902 + i, Line: 28, Column: 3 + i}
			tokens = append(tokens, lexer.Token{Kind: lexer.DictionaryStart, Text: "<<", Start: start, End: end})
		}

		bosStart := lexer.Position{Offset: 1000, Line: 32, Column: 7}
		bosEnd := lexer.Position{Offset: 1040, Line: 32, Column: 47}
		tokens = append(tokens, lexer.Token{
			Kind: lexer.BinaryObjectSequence, Text: "BOS",
			Value: &lexer.BinaryObjectSequence{TopLevelCount: objectCount, Objects: objects},
			Start: bosStart, End: bosEnd,
		})
		for i := nestedDepth - 1; i >= 0; i-- {
			position := lexer.Position{Offset: 1100 + i, Line: 33, Column: 1 + i}
			tokens = append(tokens, lexer.Token{Kind: lexer.DictionaryEnd, Text: ">>", Start: position, End: position})
		}
		eof := lexer.Position{Offset: 1200, Line: 34, Column: 1}
		tokens = append(tokens, lexer.Token{Kind: lexer.EOF, Start: eof, End: eof})

		p := New(tokens)
		program, err := p.Parse()
		if program != nil {
			t.Fatalf("Parse() returned partial Program %#v after nested Dictionary BOS failure", program)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("Parse() error = %#v, want *SyntaxError", err)
		}
		wantMessage := "binary array reference is outside sequence"
		if negativeOffset {
			wantMessage = "binary array reference has negative offset or length"
		}
		if syntaxErr.Message != wantMessage || syntaxErr.Position != bosStart {
			t.Fatalf("Parse() error = %#v, want %q at %+v", syntaxErr, wantMessage, bosStart)
		}
		if p.pos != prefixCount || p.depth != 0 {
			t.Fatalf("parser state after nested Dictionary BOS failure = pos %d depth %d, want %d/0", p.pos, p.depth, prefixCount)
		}

		again, repeatedErr := p.Parse()
		if again != nil || repeatedErr != err {
			t.Fatalf("repeated Parse() = (%#v, %v), want (nil, cached %v)", again, repeatedErr, err)
		}
		if p.pos != prefixCount || p.depth != 0 {
			t.Fatalf("parser state after cached Dictionary failure = pos %d depth %d, want %d/0", p.pos, p.depth, prefixCount)
		}
	})
}


// FuzzParserMixedCompositeBOSErrorRollback verifies that BOS failures unwind
// heterogeneous nested Array, Procedure, and Dictionary composites atomically.
func FuzzParserMixedCompositeBOSErrorRollback(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{1, 2, 3, 4, 5, 6, 7},
		{255, 254, 253, 252, 251, 250, 249},
		{0x40, 0x80, 0xc0, 0x20, 0x60, 0xa0, 0xe0},
		{13, 13, 13, 13, 13, 13, 13, 13},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 64 {
			input = input[:64]
		}
		byteAt := func(index int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[index%len(input)]
		}

		nestedDepth := int(byteAt(0)%5) + 2
		prefixCount := int(byteAt(1) % 3)
		rotation := int(byteAt(2) % 3)
		objectCount := int(byteAt(3)%5) + 2
		failureIndex := int(byteAt(4)) % objectCount
		negativeOffset := byteAt(5)&1 != 0

		objects := make([]lexer.BinaryObject, objectCount)
		for i := range objects {
			offset := int(byteAt(i+6)) % (objectCount + 1)
			if i == failureIndex {
				if negativeOffset {
					offset = -1
				} else {
					offset = objectCount + 1
				}
			}
			objects[i] = lexer.BinaryObject{
				Type: 9, Length: 0,
				Value: lexer.BinaryArrayReference{Offset: offset, Length: 0},
				Executable: byteAt(i+6)&0x80 != 0,
			}
		}

		openKinds := []lexer.Kind{lexer.ArrayStart, lexer.ProcedureStart, lexer.DictionaryStart}
		closeKinds := []lexer.Kind{lexer.ArrayEnd, lexer.ProcedureEnd, lexer.DictionaryEnd}
		openTexts := []string{"[", "{", "<<"}
		closeTexts := []string{"]", "}", ">>"}
		wrappers := make([]int, nestedDepth)
		for i := range wrappers {
			wrappers[i] = (rotation + i) % len(openKinds)
		}

		tokens := make([]lexer.Token, 0, prefixCount+nestedDepth*2+2)
		for i := 0; i < prefixCount; i++ {
			position := lexer.Position{Offset: i + 1, Line: 1, Column: i + 2}
			tokens = append(tokens, lexer.Token{
				Kind: lexer.Integer, Text: fmt.Sprint(i), Value: int64(i),
				Start: position, End: position,
			})
		}
		for i, wrapper := range wrappers {
			start := lexer.Position{Offset: 1300 + i*3, Line: 38, Column: 1 + i*3}
			end := lexer.Position{Offset: 1301 + i*3, Line: 38, Column: 2 + i*3}
			tokens = append(tokens, lexer.Token{Kind: openKinds[wrapper], Text: openTexts[wrapper], Start: start, End: end})
		}

		bosStart := lexer.Position{Offset: 1500, Line: 42, Column: 9}
		bosEnd := lexer.Position{Offset: 1540, Line: 42, Column: 49}
		tokens = append(tokens, lexer.Token{
			Kind: lexer.BinaryObjectSequence, Text: "BOS",
			Value: &lexer.BinaryObjectSequence{TopLevelCount: objectCount, Objects: objects},
			Start: bosStart, End: bosEnd,
		})
		for i := len(wrappers) - 1; i >= 0; i-- {
			wrapper := wrappers[i]
			position := lexer.Position{Offset: 1600 + i*3, Line: 43, Column: 1 + i*3}
			tokens = append(tokens, lexer.Token{Kind: closeKinds[wrapper], Text: closeTexts[wrapper], Start: position, End: position})
		}
		eof := lexer.Position{Offset: 1800, Line: 44, Column: 1}
		tokens = append(tokens, lexer.Token{Kind: lexer.EOF, Start: eof, End: eof})

		p := New(tokens)
		program, err := p.Parse()
		if program != nil {
			t.Fatalf("Parse() returned partial Program %#v after mixed-composite BOS failure", program)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("Parse() error = %#v, want *SyntaxError", err)
		}
		wantMessage := "binary array reference is outside sequence"
		if negativeOffset {
			wantMessage = "binary array reference has negative offset or length"
		}
		if syntaxErr.Message != wantMessage || syntaxErr.Position != bosStart {
			t.Fatalf("Parse() error = %#v, want %q at %+v", syntaxErr, wantMessage, bosStart)
		}
		if p.pos != prefixCount || p.depth != 0 {
			t.Fatalf("parser state after mixed-composite BOS failure = pos %d depth %d, want %d/0", p.pos, p.depth, prefixCount)
		}

		again, repeatedErr := p.Parse()
		if again != nil || repeatedErr != err {
			t.Fatalf("repeated Parse() = (%#v, %v), want (nil, cached %v)", again, repeatedErr, err)
		}
		if p.pos != prefixCount || p.depth != 0 {
			t.Fatalf("parser state after cached mixed-composite failure = pos %d depth %d, want %d/0", p.pos, p.depth, prefixCount)
		}
	})
}


// FuzzParserBOSOrdinaryTokenInterleaving verifies cursor consistency when
// ordinary operands and successful BOS objects precede a malformed BOS object.
func FuzzParserBOSOrdinaryTokenInterleaving(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{1, 2, 3, 4, 5, 6, 7, 8},
		{255, 254, 253, 252, 251, 250, 249},
		{0x40, 0x80, 0xc0, 0x20, 0x60, 0xa0, 0xe0},
		{17, 17, 17, 17, 17, 17, 17, 17},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 64 {
			input = input[:64]
		}
		byteAt := func(index int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[index%len(input)]
		}

		prefixCount := int(byteAt(0) % 4)
		validBOSCount := int(byteAt(1)%3) + 1
		objectCount := int(byteAt(2)%5) + 2
		failureIndex := int(byteAt(3)) % objectCount
		negativeOffset := byteAt(4)&1 != 0

		tokens := make([]lexer.Token, 0, prefixCount+validBOSCount*2+3)
		for i := 0; i < prefixCount; i++ {
			position := lexer.Position{Offset: 10 + i, Line: 2, Column: 1 + i}
			tokens = append(tokens, lexer.Token{
				Kind: lexer.Integer, Text: fmt.Sprint(i), Value: int64(i),
				Start: position, End: position,
			})
		}
		for i := 0; i < validBOSCount; i++ {
			start := lexer.Position{Offset: 100 + i*20, Line: 5 + i, Column: 3}
			end := lexer.Position{Offset: 110 + i*20, Line: 5 + i, Column: 13}
			tokens = append(tokens, lexer.Token{
				Kind: lexer.BinaryObjectSequence, Text: "BOS-valid",
				Value: &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: []lexer.BinaryObject{{Type: 0}}},
				Start: start, End: end,
			})
			ordinaryPosition := lexer.Position{Offset: 120 + i*20, Line: 5 + i, Column: 23}
			tokens = append(tokens, lexer.Token{
				Kind: lexer.Name, Text: fmt.Sprintf("ordinary%d", i), Value: fmt.Sprintf("ordinary%d", i),
				Start: ordinaryPosition, End: ordinaryPosition,
			})
		}

		objects := make([]lexer.BinaryObject, objectCount)
		for i := range objects {
			objects[i] = lexer.BinaryObject{Type: 0}
		}
		offset := objectCount + 1
		if negativeOffset {
			offset = -1
		}
		objects[failureIndex] = lexer.BinaryObject{
			Type: 9, Length: 0,
			Value: lexer.BinaryArrayReference{Offset: offset, Length: 0},
		}
		bosStart := lexer.Position{Offset: 500, Line: 20, Column: 5}
		bosEnd := lexer.Position{Offset: 540, Line: 20, Column: 45}
		failingBOSIndex := len(tokens)
		tokens = append(tokens, lexer.Token{
			Kind: lexer.BinaryObjectSequence, Text: "BOS-invalid",
			Value: &lexer.BinaryObjectSequence{TopLevelCount: objectCount, Objects: objects},
			Start: bosStart, End: bosEnd,
		})
		trailingPosition := lexer.Position{Offset: 600, Line: 21, Column: 1}
		tokens = append(tokens, lexer.Token{
			Kind: lexer.Integer, Text: "999", Value: int64(999),
			Start: trailingPosition, End: trailingPosition,
		})
		eof := lexer.Position{Offset: 700, Line: 22, Column: 1}
		tokens = append(tokens, lexer.Token{Kind: lexer.EOF, Start: eof, End: eof})

		p := New(tokens)
		program, err := p.Parse()
		if program != nil {
			t.Fatalf("Parse() returned partial Program %#v after malformed interleaved BOS", program)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("Parse() error = %#v, want *SyntaxError", err)
		}
		wantMessage := "binary array reference is outside sequence"
		if negativeOffset {
			wantMessage = "binary array reference has negative offset or length"
		}
		if syntaxErr.Message != wantMessage || syntaxErr.Position != bosStart {
			t.Fatalf("Parse() error = %#v, want %q at %+v", syntaxErr, wantMessage, bosStart)
		}
		if p.pos != failingBOSIndex || p.depth != 0 {
			t.Fatalf("parser state after interleaved BOS failure = pos %d depth %d, want %d/0", p.pos, p.depth, failingBOSIndex)
		}

		again, repeatedErr := p.Parse()
		if again != nil || repeatedErr != err {
			t.Fatalf("repeated Parse() = (%#v, %v), want (nil, cached %v)", again, repeatedErr, err)
		}
		if p.pos != failingBOSIndex || p.depth != 0 {
			t.Fatalf("parser state after cached interleaved BOS failure = pos %d depth %d, want %d/0", p.pos, p.depth, failingBOSIndex)
		}
	})
}


// FuzzParserCompositeDepthBoundaries checks exact and over-limit nesting for
// heterogeneous composites and binary object sequences.
func FuzzParserCompositeDepthBoundaries(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{1, 0, 0, 0},
		{8, 0, 1, 2},
		{4, 1, 0, 2},
		{7, 1, 1, 1},
		{255, 255, 255, 255},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 32 {
			input = input[:32]
		}
		byteAt := func(index int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[index%len(input)]
		}

		maxDepth := int(byteAt(0)%8) + 1
		bosMode := byteAt(1)&1 != 0
		overLimit := byteAt(2)&1 != 0
		rotation := int(byteAt(3) % 3)
		depth := maxDepth
		if bosMode {
			if !overLimit {
				depth = maxDepth - 1
			}
		} else if !overLimit {
			depth = maxDepth
		} else {
			depth = maxDepth + 1
		}

		openKinds := []lexer.Kind{lexer.ArrayStart, lexer.ProcedureStart, lexer.DictionaryStart}
		closeKinds := []lexer.Kind{lexer.ArrayEnd, lexer.ProcedureEnd, lexer.DictionaryEnd}
		openTexts := []string{"[", "{", "<<"}
		closeTexts := []string{"]", "}", ">>"}
		tokens := make([]lexer.Token, 0, depth*2+3)
		positions := make([]lexer.Position, depth)
		for i := 0; i < depth; i++ {
			kind := (rotation + i) % len(openKinds)
			position := lexer.Position{Offset: 100 + i*10, Line: 3 + i, Column: 1 + i}
			positions[i] = position
			tokens = append(tokens, lexer.Token{Kind: openKinds[kind], Text: openTexts[kind], Start: position, End: position})
		}

		var bosPosition lexer.Position
		if bosMode {
			bosPosition = lexer.Position{Offset: 500, Line: 30, Column: 7}
			tokens = append(tokens, lexer.Token{
				Kind: lexer.BinaryObjectSequence, Text: "BOS",
				Value: &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: []lexer.BinaryObject{{Type: 0}}},
				Start: bosPosition, End: lexer.Position{Offset: 510, Line: 30, Column: 17},
			})
		}
		for i := depth - 1; i >= 0; i-- {
			kind := (rotation + i) % len(closeKinds)
			position := lexer.Position{Offset: 600 + i*10, Line: 40 + i, Column: 2 + i}
			tokens = append(tokens, lexer.Token{Kind: closeKinds[kind], Text: closeTexts[kind], Start: position, End: position})
		}
		eof := lexer.Position{Offset: 900, Line: 60, Column: 1}
		tokens = append(tokens, lexer.Token{Kind: lexer.EOF, Start: eof, End: eof})

		p := NewWithMaxDepth(tokens, maxDepth)
		program, err := p.Parse()
		wantFailure := overLimit
		if !bosMode && !overLimit {
			wantFailure = false
		}
		if !wantFailure {
			if err != nil || program == nil {
				t.Fatalf("Parse() = (%#v, %v), want successful parse at depth %d with maxDepth %d", program, err, depth, maxDepth)
			}
			if p.pos != len(tokens) || p.depth != 0 {
				t.Fatalf("parser state after boundary success = pos %d depth %d, want %d/0", p.pos, p.depth, len(tokens))
			}
			return
		}

		if program != nil {
			t.Fatalf("Parse() returned partial Program %#v after depth overflow", program)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("Parse() error = %#v, want *SyntaxError", err)
		}
		wantPosition := positions[maxDepth]
		if bosMode {
			wantPosition = bosPosition
		}
		if syntaxErr.Message != "maximum composite nesting depth exceeded" || syntaxErr.Position != wantPosition {
			t.Fatalf("Parse() error = %#v, want depth error at %+v", syntaxErr, wantPosition)
		}
		if p.pos != 0 || p.depth != 0 {
			t.Fatalf("parser state after depth overflow = pos %d depth %d, want 0/0", p.pos, p.depth)
		}
		again, repeatedErr := p.Parse()
		if again != nil || repeatedErr != err {
			t.Fatalf("repeated Parse() = (%#v, %v), want (nil, cached %v)", again, repeatedErr, err)
		}
		if p.pos != 0 || p.depth != 0 {
			t.Fatalf("parser state after cached depth overflow = pos %d depth %d, want 0/0", p.pos, p.depth)
		}
	})
}


// FuzzParserDeepCompositeBOSLevels exercises BOS tokens at successive levels
// of mixed composite nesting and checks the deepest allowed/forbidden level.
func FuzzParserDeepCompositeBOSLevels(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{1, 0, 0, 0},
		{8, 1, 1, 1},
		{4, 2, 0, 1},
		{7, 0, 2, 2},
		{255, 255, 255, 255},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 32 {
			input = input[:32]
		}
		byteAt := func(index int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[index%len(input)]
		}

		maxDepth := int(byteAt(0)%8) + 1
		overLimit := byteAt(1)&1 != 0
		rotation := int(byteAt(2) % 3)
		depth := maxDepth - 1
		if overLimit {
			depth = maxDepth
		}
		openKinds := []lexer.Kind{lexer.ArrayStart, lexer.ProcedureStart, lexer.DictionaryStart}
		closeKinds := []lexer.Kind{lexer.ArrayEnd, lexer.ProcedureEnd, lexer.DictionaryEnd}
		openTexts := []string{"[", "{", "<<"}
		closeTexts := []string{"]", "}", ">>"}
		tokens := make([]lexer.Token, 0, depth*3+3)
		bosPosition := func(i int) lexer.Position {
			return lexer.Position{Offset: 70 + i*30, Line: 1 + i*3, Column: 11}
		}
		appendBOS := func(i int) {
			position := bosPosition(i)
			tokens = append(tokens, lexer.Token{
				Kind: lexer.BinaryObjectSequence, Text: fmt.Sprintf("BOS-level-%d", i),
				Value: &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: []lexer.BinaryObject{{Type: 0}}},
				Start: position, End: lexer.Position{Offset: position.Offset + 5, Line: position.Line, Column: position.Column + 5},
			})
		}

		// A root BOS is always valid and establishes the outermost level.
		appendBOS(0)
		for i := 0; i < depth; i++ {
			kind := (rotation + i) % len(openKinds)
			openPosition := lexer.Position{Offset: 100 + i*30, Line: 2 + i*3, Column: 1}
			tokens = append(tokens, lexer.Token{Kind: openKinds[kind], Text: openTexts[kind], Start: openPosition, End: openPosition})
			if !overLimit || i < depth-1 {
				appendBOS(i + 1)
			}
		}
		var failingPosition lexer.Position
		if overLimit {
			failingPosition = lexer.Position{Offset: 800, Line: 40, Column: 9}
			tokens = append(tokens, lexer.Token{
				Kind: lexer.BinaryObjectSequence, Text: "BOS-over-limit",
				Value: &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: []lexer.BinaryObject{{Type: 0}}},
				Start: failingPosition, End: lexer.Position{Offset: 810, Line: 40, Column: 19},
			})
		}
		for i := depth - 1; i >= 0; i-- {
			kind := (rotation + i) % len(closeKinds)
			position := lexer.Position{Offset: 900 + i*10, Line: 50 + i, Column: 2}
			tokens = append(tokens, lexer.Token{Kind: closeKinds[kind], Text: closeTexts[kind], Start: position, End: position})
		}
		eof := lexer.Position{Offset: 1200, Line: 70, Column: 1}
		tokens = append(tokens, lexer.Token{Kind: lexer.EOF, Start: eof, End: eof})

		p := NewWithMaxDepth(tokens, maxDepth)
		program, err := p.Parse()
		if !overLimit {
			if err != nil || program == nil {
				t.Fatalf("Parse() = (%#v, %v), want successful nested BOS parse at maxDepth %d", program, err, maxDepth)
			}
			if p.pos != len(tokens) || p.depth != 0 {
				t.Fatalf("parser state after nested BOS success = pos %d depth %d, want %d/0", p.pos, p.depth, len(tokens))
			}
			return
		}
		if program != nil {
			t.Fatalf("Parse() returned partial Program %#v after over-depth BOS", program)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("Parse() error = %#v, want *SyntaxError", err)
		}
		if syntaxErr.Message != "maximum composite nesting depth exceeded" || syntaxErr.Position != failingPosition {
			t.Fatalf("Parse() error = %#v, want depth error at %+v", syntaxErr, failingPosition)
		}
		if p.pos != 0 || p.depth != 0 {
			t.Fatalf("parser state after nested BOS overflow = pos %d depth %d, want 0/0", p.pos, p.depth)
		}
		again, repeatedErr := p.Parse()
		if again != nil || repeatedErr != err {
			t.Fatalf("repeated Parse() = (%#v, %v), want (nil, cached %v)", again, repeatedErr, err)
		}
		if p.pos != 0 || p.depth != 0 {
			t.Fatalf("parser state after cached nested BOS overflow = pos %d depth %d, want 0/0", p.pos, p.depth)
		}
	})
}


// FuzzParserSequentialCompositeDepthRecovery verifies that successful
// top-level composites release their nesting depth before later siblings.
func FuzzParserSequentialCompositeDepthRecovery(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{1, 1, 1, 0},
		{6, 3, 2, 1},
		{255, 0, 255, 1},
		{4, 7, 2, 2, 9},
		{17, 31, 63, 127},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 32 {
			input = input[:32]
		}
		byteAt := func(index int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[index%len(input)]
		}

		maxDepth := int(byteAt(0)%7) + 1
		siblingCount := int(byteAt(1)%3) + 1
		rotation := int(byteAt(2) % 3)
		openKinds := []lexer.Kind{lexer.ArrayStart, lexer.ProcedureStart, lexer.DictionaryStart}
		closeKinds := []lexer.Kind{lexer.ArrayEnd, lexer.ProcedureEnd, lexer.DictionaryEnd}
		openTexts := []string{"[", "{", "<<"}
		closeTexts := []string{"]", "}", ">>"}

		makeStream := func(failing bool) ([]lexer.Token, int, lexer.Position) {
			tokens := make([]lexer.Token, 0, (siblingCount+2)*(maxDepth+1)*2)
			appendComposite := func(depth, kindOffset, baseOffset int) (int, lexer.Position) {
				startIndex := len(tokens)
				var rejectedPosition lexer.Position
				for level := 0; level < depth; level++ {
					kind := (kindOffset + level) % len(openKinds)
					position := lexer.Position{Offset: baseOffset + level*10, Line: 2 + level, Column: 1 + level}
					if failing && level == maxDepth {
						rejectedPosition = position
					}
					tokens = append(tokens, lexer.Token{
						Kind: openKinds[kind], Text: openTexts[kind],
						Start: position, End: position,
					})
				}
				for level := depth - 1; level >= 0; level-- {
					kind := (kindOffset + level) % len(closeKinds)
					position := lexer.Position{Offset: baseOffset + 500 + level*10, Line: 30 + level, Column: 2 + level}
					tokens = append(tokens, lexer.Token{
						Kind: closeKinds[kind], Text: closeTexts[kind],
						Start: position, End: position,
					})
				}
				return startIndex, rejectedPosition
			}

			for sibling := 0; sibling < siblingCount; sibling++ {
				depth := int(byteAt(3+sibling)%maxDepth) + 1
				appendComposite(depth, rotation+sibling, 100+sibling*1000)
			}
			failureIndex := len(tokens)
			var rejectedPosition lexer.Position
			if failing {
				_, rejectedPosition = appendComposite(maxDepth+1, rotation+siblingCount, 10000)
			}
			eof := lexer.Position{Offset: 30000, Line: 100, Column: 1}
			tokens = append(tokens, lexer.Token{Kind: lexer.EOF, Start: eof, End: eof})
			return tokens, failureIndex, rejectedPosition
		}

		failingTokens, failureIndex, rejectedPosition := makeStream(true)
		p := NewWithMaxDepth(failingTokens, maxDepth)
		program, err := p.Parse()
		if program != nil {
			t.Fatalf("Parse() returned partial Program %#v after later sibling overflow", program)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("Parse() error = %#v, want *SyntaxError", err)
		}
		if syntaxErr.Message != "maximum composite nesting depth exceeded" || syntaxErr.Position != rejectedPosition {
			t.Fatalf("Parse() error = %#v, want depth error at %+v", syntaxErr, rejectedPosition)
		}
		if p.pos != failureIndex || p.depth != 0 {
			t.Fatalf("parser state after later sibling failure = pos %d depth %d, want %d/0", p.pos, p.depth, failureIndex)
		}
		again, repeatedErr := p.Parse()
		if again != nil || repeatedErr != err {
			t.Fatalf("repeated Parse() = (%#v, %v), want (nil, cached %v)", again, repeatedErr, err)
		}
		if p.pos != failureIndex || p.depth != 0 {
			t.Fatalf("parser state after cached failure = pos %d depth %d, want %d/0", p.pos, p.depth, failureIndex)
		}

		validTokens, _, _ := makeStream(false)
		fresh := NewWithMaxDepth(validTokens, maxDepth)
		validProgram, validErr := fresh.Parse()
		if validErr != nil || validProgram == nil {
			t.Fatalf("fresh Parser after prior failure = (%#v, %v), want successful parse", validProgram, validErr)
		}
		if fresh.pos != len(validTokens) || fresh.depth != 0 {
			t.Fatalf("fresh Parser state = pos %d depth %d, want %d/0", fresh.pos, fresh.depth, len(validTokens))
		}
	})
}


// FuzzParserNestedCompositeErrorRollback checks that nested syntax errors
// unwind every enclosing composite without rewinding an earlier top-level node.
func FuzzParserNestedCompositeErrorRollback(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{1, 0, 0, 0},
		{7, 6, 3, 2, 1},
		{255, 255, 255, 255, 255},
		{4, 2, 1, 5, 9, 3},
		{16, 31, 63, 127, 255},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 32 {
			input = input[:32]
		}
		byteAt := func(index int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[index%len(input)]
		}

		maxDepth := int(byteAt(0)%8) + 1
		depth := int(byteAt(1)%byte(maxDepth)) + 1
		failureLevel := int(byteAt(2) % byte(depth))
		prefixOperands := int(byteAt(3) % 4)
		rotation := int(byteAt(4) % 3)
		openKinds := []lexer.Kind{lexer.ArrayStart, lexer.ProcedureStart, lexer.DictionaryStart}
		closeKinds := []lexer.Kind{lexer.ArrayEnd, lexer.ProcedureEnd, lexer.DictionaryEnd}
		openTexts := []string{"[", "{", "<<"}
		closeTexts := []string{"]", "}", ">>"}

		tokens := []lexer.Token{
			{Kind: lexer.ArrayStart, Text: "[", Start: lexer.Position{Offset: 1, Line: 1, Column: 1}},
			{Kind: lexer.ArrayEnd, Text: "]", Start: lexer.Position{Offset: 2, Line: 1, Column: 2}},
		}
		failingRootIndex := len(tokens)
		rootPosition := lexer.Position{Offset: 100, Line: 10, Column: 1}
		for level := 0; level < depth; level++ {
			kind := (rotation + level) % len(openKinds)
			position := lexer.Position{Offset: 100 + level*20, Line: 10 + level, Column: 1 + level}
			tokens = append(tokens, lexer.Token{
				Kind: openKinds[kind], Text: openTexts[kind],
				Start: position, End: position,
			})
			if level == failureLevel {
				for operand := 0; operand < prefixOperands; operand++ {
					operandPosition := lexer.Position{
						Offset: 500 + operand*3, Line: 50 + operand, Column: 4,
					}
					tokens = append(tokens, lexer.Token{
						Kind: lexer.Integer, Text: fmt.Sprintf("%d", operand+1),
						Value: int64(operand + 1), Start: operandPosition, End: operandPosition,
					})
				}
				wrongClosing := closeKinds[(kind+1)%len(closeKinds)]
				errorPosition := lexer.Position{Offset: 900, Line: 90, Column: 7}
				tokens = append(tokens, lexer.Token{
					Kind: wrongClosing, Text: closeTexts[(kind+1)%len(closeTexts)],
					Start: errorPosition, End: errorPosition,
				})
				break
			}
		}
		eof := lexer.Position{Offset: 1200, Line: 120, Column: 1}
		tokens = append(tokens, lexer.Token{Kind: lexer.EOF, Start: eof, End: eof})

		p := NewWithMaxDepth(tokens, maxDepth)
		program, err := p.Parse()
		if program != nil {
			t.Fatalf("Parse() returned partial Program %#v after nested delimiter mismatch", program)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("Parse() error = %#v, want *SyntaxError", err)
		}
		errorPosition := lexer.Position{Offset: 900, Line: 90, Column: 7}
		wrongClosing := closeKinds[(rotation+failureLevel+1)%len(closeKinds)]
		wantMessage := "mismatched closing delimiter " + wrongClosing.String()
		if syntaxErr.Message != wantMessage || syntaxErr.Position != errorPosition {
			t.Fatalf("Parse() error = %#v, want %q at %+v", syntaxErr, wantMessage, errorPosition)
		}
		if p.pos != failingRootIndex || p.depth != 0 {
			t.Fatalf("parser state after nested error = pos %d depth %d, want %d/0", p.pos, p.depth, failingRootIndex)
		}
		again, repeatedErr := p.Parse()
		if again != nil || repeatedErr != err {
			t.Fatalf("repeated Parse() = (%#v, %v), want (nil, cached %v)", again, repeatedErr, err)
		}
		if p.pos != failingRootIndex || p.depth != 0 {
			t.Fatalf("parser state after cached nested error = pos %d depth %d, want %d/0", p.pos, p.depth, failingRootIndex)
		}
		if rootPosition.Offset != tokens[failingRootIndex].Start.Offset {
			t.Fatalf("generated failing root position = %+v, token position = %+v", rootPosition, tokens[failingRootIndex].Start)
		}
	})
}


// FuzzParserNestedCompositeEOFRollback verifies that EOF inside a heterogeneous
// composite chain unwinds every enclosing parser frame without losing a prefix.
func FuzzParserNestedCompositeEOFRollback(f *testing.F) {
	for _, seed := range [][]byte{
		{}, {1}, {2, 1}, {3, 2, 1}, {7, 6, 5, 4, 3, 2}, {255, 255, 255, 255, 255, 255},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 24 {
			input = input[:24]
		}
		byteAt := func(index int) byte {
			if len(input) == 0 { return 0 }
			return input[index%len(input)]
		}
		depth := int(byteAt(0)%6) + 1
		rotation := int(byteAt(1)%3)
		openKinds := []lexer.Kind{lexer.ArrayStart, lexer.ProcedureStart, lexer.DictionaryStart}
		openTexts := []string{"[", "{", "<<"}
		closeTexts := []string{"]", "}", ">>"}
		tokens := []lexer.Token{
			{Kind: lexer.ArrayStart, Text: "[", Start: lexer.Position{Offset: 1, Line: 1, Column: 1}},
			{Kind: lexer.ArrayEnd, Text: "]", Start: lexer.Position{Offset: 2, Line: 1, Column: 2}},
		}
		failingRootIndex := len(tokens)
		innermostKind := 0
		for level := 0; level < depth; level++ {
			kind := (rotation + level) % len(openKinds)
			if level == depth-1 { innermostKind = kind }
			position := lexer.Position{Offset: 100 + level*20, Line: 10 + level, Column: 1 + level}
			tokens = append(tokens, lexer.Token{
				Kind: openKinds[kind], Text: openTexts[kind], Start: position, End: position,
			})
			operandCount := int(byteAt(2+level) % 3)
			for operand := 0; operand < operandCount; operand++ {
				operandPosition := lexer.Position{Offset: 500 + level*10 + operand, Line: 50 + level, Column: 2 + operand}
				tokens = append(tokens, lexer.Token{
					Kind: lexer.Integer, Text: fmt.Sprintf("%d", operand+1),
					Value: int64(operand+1), Start: operandPosition, End: operandPosition,
				})
			}
		}
		eof := lexer.Position{Offset: 2000, Line: 200, Column: 1}
		tokens = append(tokens, lexer.Token{Kind: lexer.EOF, Start: eof, End: eof})
		p := New(tokens)
		program, err := p.Parse()
		if program != nil {
			t.Fatalf("Parse() returned partial Program %#v for unterminated nested composites", program)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok { t.Fatalf("Parse() error = %#v, want *SyntaxError", err) }
		wantMessage := "unterminated composite; expected " + closeTexts[innermostKind]
		if innermostKind == 2 { wantMessage = "unterminated dictionary; expected >>" }
		if syntaxErr.Message != wantMessage || syntaxErr.Position != eof {
			t.Fatalf("Parse() error = %#v, want %q at %+v", syntaxErr, wantMessage, eof)
		}
		if p.pos != failingRootIndex || p.depth != 0 {
			t.Fatalf("parser state after nested EOF = pos %d depth %d, want %d/0", p.pos, p.depth, failingRootIndex)
		}
		again, repeatedErr := p.Parse()
		if again != nil || repeatedErr != err {
			t.Fatalf("repeated Parse() = (%#v, %v), want (nil, cached %v)", again, repeatedErr, err)
		}
		if p.pos != failingRootIndex || p.depth != 0 {
			t.Fatalf("parser state after cached EOF = pos %d depth %d, want %d/0", p.pos, p.depth, failingRootIndex)
		}
	})
}


// FuzzParserNestedCompositeInvalidAtomRollback verifies that malformed atom
// payloads unwind every enclosing composite and preserve the prior top-level prefix.
func FuzzParserNestedCompositeInvalidAtomRollback(f *testing.F) {
	for _, seed := range [][]byte{
		{}, {1}, {2, 1, 0}, {3, 2, 1, 2}, {7, 6, 5, 4, 3}, {255, 255, 255, 255, 255},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 24 {
			input = input[:24]
		}
		byteAt := func(index int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[index%len(input)]
		}
		depth := int(byteAt(0)%6) + 1
		failureLevel := int(byteAt(1) % byte(depth))
		rotation := int(byteAt(2) % 3)
		prefixOperands := int(byteAt(3) % 4)
		openKinds := []lexer.Kind{lexer.ArrayStart, lexer.ProcedureStart, lexer.DictionaryStart}
		openTexts := []string{"[", "{", "<<"}
		tokens := []lexer.Token{
			{Kind: lexer.ArrayStart, Text: "[", Start: lexer.Position{Offset: 1, Line: 1, Column: 1}},
			{Kind: lexer.ArrayEnd, Text: "]", Start: lexer.Position{Offset: 2, Line: 1, Column: 2}},
		}
		failingRootIndex := len(tokens)
		for level := 0; level <= failureLevel; level++ {
			kind := (rotation + level) % len(openKinds)
			position := lexer.Position{Offset: 100 + level*20, Line: 10 + level, Column: 1 + level}
			tokens = append(tokens, lexer.Token{
				Kind: openKinds[kind], Text: openTexts[kind], Start: position, End: position,
			})
			if level != failureLevel {
				continue
			}
			for operand := 0; operand < prefixOperands; operand++ {
				operandPosition := lexer.Position{Offset: 500 + operand*3, Line: 50 + operand, Column: 4}
				tokens = append(tokens, lexer.Token{
					Kind: lexer.Integer, Text: fmt.Sprintf("%d", operand+1),
					Value: int64(operand + 1), Start: operandPosition, End: operandPosition,
				})
			}
		}
		badPosition := lexer.Position{Offset: 900, Line: 90, Column: 7}
		tokens = append(tokens, lexer.Token{
			Kind: lexer.Integer, Text: "not-an-integer", Value: "malformed",
			Start: badPosition, End: badPosition,
		})
		eof := lexer.Position{Offset: 1200, Line: 120, Column: 1}
		tokens = append(tokens, lexer.Token{Kind: lexer.EOF, Start: eof, End: eof})

		p := New(tokens)
		program, err := p.Parse()
		if program != nil {
			t.Fatalf("Parse() returned partial Program %#v after invalid nested atom payload", program)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("Parse() error = %#v, want *SyntaxError", err)
		}
		wantMessage := "invalid integer token payload: string"
		if syntaxErr.Message != wantMessage || syntaxErr.Position != badPosition {
			t.Fatalf("Parse() error = %#v, want %q at %+v", syntaxErr, wantMessage, badPosition)
		}
		if p.pos != failingRootIndex || p.depth != 0 {
			t.Fatalf("parser state after nested invalid atom = pos %d depth %d, want %d/0", p.pos, p.depth, failingRootIndex)
		}
		again, repeatedErr := p.Parse()
		if again != nil || repeatedErr != err {
			t.Fatalf("repeated Parse() = (%#v, %v), want (nil, cached %v)", again, repeatedErr, err)
		}
		if p.pos != failingRootIndex || p.depth != 0 {
			t.Fatalf("parser state after cached invalid atom = pos %d depth %d, want %d/0", p.pos, p.depth, failingRootIndex)
		}
	})
}


// FuzzParserNestedCompositeAtomPayloadMatrix exercises every atom payload
// validator while propagating failures through mixed nested composites.
func FuzzParserNestedCompositeAtomPayloadMatrix(f *testing.F) {
	for _, seed := range [][]byte{
		{}, {0}, {1, 1}, {2, 2, 2}, {3, 3, 3, 3}, {4, 4, 4, 4, 4},
		{5, 5, 5, 5, 5, 5}, {6, 6, 6, 6, 6, 6}, {7, 7, 7, 7, 7, 7}, {8, 8, 8, 8, 8, 8},
		{255, 254, 253, 252, 251, 250},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 24 {
			input = input[:24]
		}
		byteAt := func(index int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[index%len(input)]
		}
		type invalidAtom struct {
			kind lexer.Kind
			value interface{}
			want  string
		}
		atoms := []invalidAtom{
			{lexer.Real, "bad-real", "invalid real token payload: string"},
			{lexer.Name, int64(7), "invalid name token payload: int64"},
			{lexer.LiteralName, false, "invalid literal-name token payload: bool"},
			{lexer.ImmediatelyEvaluatedName, []byte("name"), "invalid immediately-evaluated-name token payload: []uint8"},
			{lexer.String, int64(9), "invalid string token payload: int64"},
			{lexer.Boolean, "true", "invalid boolean token payload: string"},
			{lexer.EncodedName, "system-name", "invalid encoded system-name payload: string"},
			{lexer.Null, "not-null", "invalid null token payload: string"},
			{lexer.Mark, "not-mark", "invalid mark token payload: string"},
		}
		depth := int(byteAt(0)%6) + 1
		failureLevel := int(byteAt(1) % byte(depth))
		rotation := int(byteAt(2) % 3)
		atom := atoms[int(byteAt(3))%len(atoms)]
		prefixOperands := int(byteAt(4) % 4)
		openKinds := []lexer.Kind{lexer.ArrayStart, lexer.ProcedureStart, lexer.DictionaryStart}
		openTexts := []string{"[", "{", "<<"}
		tokens := []lexer.Token{
			{Kind: lexer.ArrayStart, Text: "[", Start: lexer.Position{Offset: 1, Line: 1, Column: 1}},
			{Kind: lexer.ArrayEnd, Text: "]", Start: lexer.Position{Offset: 2, Line: 1, Column: 2}},
		}
		failingRootIndex := len(tokens)
		for level := 0; level <= failureLevel; level++ {
			kind := (rotation + level) % len(openKinds)
			position := lexer.Position{Offset: 100 + level*20, Line: 10 + level, Column: 1 + level}
			tokens = append(tokens, lexer.Token{
				Kind: openKinds[kind], Text: openTexts[kind], Start: position, End: position,
			})
			if level != failureLevel {
				continue
			}
			for operand := 0; operand < prefixOperands; operand++ {
				operandPosition := lexer.Position{Offset: 500 + operand*3, Line: 50 + operand, Column: 4}
				tokens = append(tokens, lexer.Token{
					Kind: lexer.Integer, Text: fmt.Sprintf("%d", operand+1),
					Value: int64(operand + 1), Start: operandPosition, End: operandPosition,
				})
			}
		}
		badPosition := lexer.Position{Offset: 900, Line: 90, Column: 7}
		tokens = append(tokens, lexer.Token{
			Kind: atom.kind, Text: "malformed", Value: atom.value,
			Start: badPosition, End: badPosition,
		})
		eof := lexer.Position{Offset: 1200, Line: 120, Column: 1}
		tokens = append(tokens, lexer.Token{Kind: lexer.EOF, Start: eof, End: eof})

		p := New(tokens)
		program, err := p.Parse()
		if program != nil {
			t.Fatalf("Parse() returned partial Program %#v after invalid %s payload", program, atom.kind)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("Parse() error = %#v, want *SyntaxError for %s", err, atom.kind)
		}
		if syntaxErr.Message != atom.want || syntaxErr.Position != badPosition {
			t.Fatalf("Parse() error = %#v, want %q at %+v", syntaxErr, atom.want, badPosition)
		}
		if p.pos != failingRootIndex || p.depth != 0 {
			t.Fatalf("parser state after nested %s payload error = pos %d depth %d, want %d/0", atom.kind, p.pos, p.depth, failingRootIndex)
		}
		again, repeatedErr := p.Parse()
		if again != nil || repeatedErr != err {
			t.Fatalf("repeated Parse() = (%#v, %v), want (nil, cached %v)", again, repeatedErr, err)
		}
		if p.pos != failingRootIndex || p.depth != 0 {
			t.Fatalf("parser state after cached %s payload error = pos %d depth %d, want %d/0", atom.kind, p.pos, p.depth, failingRootIndex)
		}
	})
}


// FuzzParserNestedUnknownTokenKindRollback verifies that unknown token kinds
// fail deterministically inside heterogeneous composites and unwind all frames.
func FuzzParserNestedUnknownTokenKindRollback(f *testing.F) {
	for _, seed := range [][]byte{
		{}, {1}, {2, 1}, {3, 2, 1}, {7, 6, 5, 4}, {255, 254, 253, 252},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 24 {
			input = input[:24]
		}
		byteAt := func(index int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[index%len(input)]
		}
		depth := int(byteAt(0)%6) + 1
		failureLevel := int(byteAt(1) % byte(depth))
		rotation := int(byteAt(2) % 3)
		prefixCount := int(byteAt(3) % 4)
		unknownKind := lexer.Kind(200 + byteAt(4))
		openKinds := []lexer.Kind{lexer.ArrayStart, lexer.ProcedureStart, lexer.DictionaryStart}
		openTexts := []string{"[", "{", "<<"}
		tokens := []lexer.Token{
			{Kind: lexer.ArrayStart, Text: "[", Start: lexer.Position{Offset: 1, Line: 1, Column: 1}},
			{Kind: lexer.ArrayEnd, Text: "]", Start: lexer.Position{Offset: 2, Line: 1, Column: 2}},
		}
		failingRootIndex := len(tokens)
		for level := 0; level <= failureLevel; level++ {
			kind := (rotation + level) % len(openKinds)
			position := lexer.Position{Offset: 100 + level*20, Line: 10 + level, Column: 1 + level}
			tokens = append(tokens, lexer.Token{Kind: openKinds[kind], Text: openTexts[kind], Start: position, End: position})
			if level != failureLevel {
				continue
			}
			for i := 0; i < prefixCount; i++ {
				pos := lexer.Position{Offset: 500 + i, Line: 50 + i, Column: 3}
				tokens = append(tokens, lexer.Token{Kind: lexer.Integer, Text: fmt.Sprintf("%d", i), Value: int64(i), Start: pos, End: pos})
			}
		}
		badPosition := lexer.Position{Offset: 900, Line: 90, Column: 9}
		tokens = append(tokens, lexer.Token{Kind: unknownKind, Text: "unknown", Start: badPosition, End: badPosition})
		eof := lexer.Position{Offset: 1200, Line: 120, Column: 1}
		tokens = append(tokens, lexer.Token{Kind: lexer.EOF, Start: eof, End: eof})

		p := New(tokens)
		program, err := p.Parse()
		if program != nil {
			t.Fatalf("Parse() returned partial Program %#v for unknown token kind %d", program, unknownKind)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("Parse() error = %#v, want *SyntaxError", err)
		}
		want := fmt.Sprintf("unknown token kind %d", unknownKind)
		if syntaxErr.Message != want || syntaxErr.Position != badPosition {
			t.Fatalf("Parse() error = %#v, want %q at %+v", syntaxErr, want, badPosition)
		}
		if p.pos != failingRootIndex || p.depth != 0 {
			t.Fatalf("parser state after unknown token = pos %d depth %d, want %d/0", p.pos, p.depth, failingRootIndex)
		}
		again, repeatedErr := p.Parse()
		if again != nil || repeatedErr != err {
			t.Fatalf("repeated Parse() = (%#v, %v), want (nil, cached %v)", again, repeatedErr, err)
		}
	})
}

// FuzzParserEOFBoundaryRollback covers missing EOF and tokens following EOF.
func FuzzParserEOFBoundaryRollback(f *testing.F) {
	for _, seed := range [][]byte{{}, {0}, {1}, {2, 3}, {255, 0, 255}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 16 {
			input = input[:16]
		}
		byteAt := func(index int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[index%len(input)]
		}
		position := lexer.Position{Offset: 700, Line: 70, Column: 7}
		eof := lexer.Position{Offset: 800, Line: 80, Column: 8}
		valid := lexer.Token{Kind: lexer.Integer, Text: "42", Value: int64(42), Start: position, End: position}
		mode := byteAt(0) % 2
		var tokens []lexer.Token
		wantMessage := ""
		wantPosition := position
		wantPos := 1
		if mode == 0 {
			// A valid top-level object without the required EOF sentinel.
			tokens = []lexer.Token{valid}
			wantMessage = "token stream is missing EOF"
		} else {
			// EOF is terminal: any subsequent token is rejected at EOF.
			tokens = []lexer.Token{{Kind: lexer.EOF, Start: eof, End: eof}, valid}
			wantMessage = "tokens found after EOF"
			wantPosition = eof
			wantPos = 1
		}
		p := New(tokens)
		program, err := p.Parse()
		if program != nil {
			t.Fatalf("Parse() returned partial Program %#v for EOF boundary mode %d", program, mode)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("Parse() error = %#v, want *SyntaxError", err)
		}
		if syntaxErr.Message != wantMessage || syntaxErr.Position != wantPosition {
			t.Fatalf("Parse() error = %#v, want %q at %+v", syntaxErr, wantMessage, wantPosition)
		}
		if p.pos != wantPos || p.depth != 0 {
			t.Fatalf("parser state after EOF boundary error = pos %d depth %d, want %d/0", p.pos, p.depth, wantPos)
		}
		again, repeatedErr := p.Parse()
		if again != nil || repeatedErr != err {
			t.Fatalf("repeated Parse() = (%#v, %v), want (nil, cached %v)", again, repeatedErr, err)
		}
	})
}


// FuzzParserDictionaryOperandParity confirms parsing preserves dictionary
// operands without applying execution-time key/value pair validation.
func FuzzParserDictionaryOperandParity(f *testing.F) {
	for _, seed := range [][]byte{{}, {1}, {2}, {3, 4}, {255, 0, 1}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 32 {
			input = input[:32]
		}
		count := 0
		if len(input) > 0 {
			count = int(input[0] % 17)
		}
		start := lexer.Position{Offset: 10, Line: 1, Column: 11}
		prefixPos := lexer.Position{Offset: 1, Line: 1, Column: 2}
		tokens := []lexer.Token{
			{Kind: lexer.Integer, Text: "7", Value: int64(7), Start: prefixPos, End: prefixPos},
			{Kind: lexer.DictionaryStart, Text: "<<", Start: start, End: start},
		}
		for i := 0; i < count; i++ {
			pos := lexer.Position{Offset: 20 + i, Line: 2, Column: i + 1}
			tokens = append(tokens, lexer.Token{Kind: lexer.Integer, Text: fmt.Sprintf("%d", i), Value: int64(i), Start: pos, End: pos})
		}
		end := lexer.Position{Offset: 100, Line: 3, Column: 1}
		tokens = append(tokens,
			lexer.Token{Kind: lexer.DictionaryEnd, Text: ">>", Start: end, End: end},
			lexer.Token{Kind: lexer.EOF, Start: end, End: end},
		)
		program, err := New(tokens).Parse()
		if err != nil {
			t.Fatalf("Parse() rejected dictionary with %d operands: %v", count, err)
		}
		if program == nil || len(program.Nodes) != 2 {
			t.Fatalf("Parse() program = %#v, want two top-level nodes", program)
		}
		dictionary := program.Nodes[1]
		if dictionary.Kind != DictionaryNode || len(dictionary.Children) != count {
			t.Fatalf("dictionary = kind %v with %d children, want DictionaryNode with %d", dictionary.Kind, len(dictionary.Children), count)
		}
	})
}

// FuzzParserNestedEOFUnwindsCompositeFrames checks EOF in arbitrary mixed
// nesting and verifies that every enclosing frame restores its entry cursor.
func FuzzParserNestedEOFUnwindsCompositeFrames(f *testing.F) {
	for _, seed := range [][]byte{{}, {1}, {2, 1}, {3, 2, 1}, {255, 254, 253, 252}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 24 {
			input = input[:24]
		}
		byteAt := func(index int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[index%len(input)]
		}
		depth := int(byteAt(0)%8) + 1
		kinds := []lexer.Kind{lexer.ArrayStart, lexer.ProcedureStart, lexer.DictionaryStart}
		texts := []string{"[", "{", "<<"}
		closers := []string{"]", "}", ">>"}
		tokens := []lexer.Token{
			{Kind: lexer.Integer, Text: "99", Value: int64(99), Start: lexer.Position{Offset: 1, Line: 1, Column: 1}},
		}
		failingRootIndex := len(tokens)
		var innermost lexer.Kind
		for level := 0; level < depth; level++ {
			choice := int(byteAt(level+1)) % len(kinds)
			kind := kinds[choice]
			innermost = kind
			pos := lexer.Position{Offset: 100 + level*10, Line: 10 + level, Column: 2}
			tokens = append(tokens, lexer.Token{Kind: kind, Text: texts[choice], Start: pos, End: pos})
		}
		eof := lexer.Position{Offset: 900, Line: 90, Column: 9}
		tokens = append(tokens, lexer.Token{Kind: lexer.EOF, Start: eof, End: eof})
		want := ""
		switch innermost {
		case lexer.ArrayStart:
			want = "unterminated composite; expected ]"
		case lexer.ProcedureStart:
			want = "unterminated composite; expected }"
		case lexer.DictionaryStart:
			want = "unterminated dictionary; expected >>"
		}
		p := New(tokens)
		program, err := p.Parse()
		if program != nil {
			t.Fatalf("Parse() returned partial Program %#v for nested EOF", program)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("Parse() error = %#v, want *SyntaxError", err)
		}
		if syntaxErr.Message != want || syntaxErr.Position != eof {
			t.Fatalf("Parse() error = %#v, want %q at %+v", syntaxErr, want, eof)
		}
		if p.pos != failingRootIndex || p.depth != 0 {
			t.Fatalf("parser state after nested EOF = pos %d depth %d, want %d/0", p.pos, p.depth, failingRootIndex)
		}
		again, repeatedErr := p.Parse()
		if again != nil || repeatedErr != err {
			t.Fatalf("repeated Parse() = (%#v, %v), want (nil, cached %v)", again, repeatedErr, err)
		}
	})
}


// FuzzParserMismatchedCompositeClosers checks that crossed delimiters are
// diagnosed at the offending closer and unwind the complete top-level object.
func FuzzParserMismatchedCompositeClosers(f *testing.F) {
	for _, seed := range [][]byte{{}, {1}, {2, 1}, {3, 2, 1}, {255, 254, 253}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 24 {
			input = input[:24]
		}
		byteAt := func(i int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[i%len(input)]
		}
		opens := []lexer.Kind{lexer.ArrayStart, lexer.ProcedureStart, lexer.DictionaryStart}
		openTexts := []string{"[", "{", "<<"}
		closes := []lexer.Kind{lexer.ArrayEnd, lexer.ProcedureEnd, lexer.DictionaryEnd}
		depth := int(byteAt(0)%7) + 1
		tokens := []lexer.Token{{Kind: lexer.Integer, Text: "5", Value: int64(5), Start: lexer.Position{Offset: 1, Line: 1, Column: 1}}}
		rootIndex := len(tokens)
		for i := 0; i < depth; i++ {
			choice := int(byteAt(i+1)) % len(opens)
			pos := lexer.Position{Offset: 100 + i*10, Line: 10 + i, Column: 1}
			tokens = append(tokens, lexer.Token{Kind: opens[choice], Text: openTexts[choice], Start: pos, End: pos})
		}
		innermost := tokens[len(tokens)-1].Kind
		wrong := (int(byteAt(depth+1)) % (len(closes)-1))
		correct := 0
		switch innermost {
		case lexer.ArrayStart:
			correct = 0
		case lexer.ProcedureStart:
			correct = 1
		case lexer.DictionaryStart:
			correct = 2
		}
		if wrong >= correct {
			wrong++
		}
		badKind := closes[wrong]
		badPos := lexer.Position{Offset: 800, Line: 80, Column: 8}
		tokens = append(tokens, lexer.Token{Kind: badKind, Text: badKind.String(), Start: badPos, End: badPos})
		eof := lexer.Position{Offset: 900, Line: 90, Column: 9}
		tokens = append(tokens, lexer.Token{Kind: lexer.EOF, Start: eof, End: eof})
		p := New(tokens)
		program, err := p.Parse()
		if program != nil {
			t.Fatalf("Parse() returned partial Program %#v for mismatched closer", program)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok {
			t.Fatalf("Parse() error = %#v, want *SyntaxError", err)
		}
		want := "mismatched closing delimiter " + badKind.String()
		if syntaxErr.Message != want || syntaxErr.Position != badPos {
			t.Fatalf("Parse() error = %#v, want %q at %+v", syntaxErr, want, badPos)
		}
		if p.pos != rootIndex || p.depth != 0 {
			t.Fatalf("parser state = pos %d depth %d, want %d/0", p.pos, p.depth, rootIndex)
		}
		again, repeatedErr := p.Parse()
		if again != nil || repeatedErr != err {
			t.Fatalf("repeated Parse() = (%#v, %v), want cached error %v", again, repeatedErr, err)
		}
	})
}

// FuzzParserAdjacentCompositeSequence verifies ordered parsing of empty and
// populated adjacent composites without accidental frame or cursor leakage.
func FuzzParserAdjacentCompositeSequence(f *testing.F) {
	for _, seed := range [][]byte{{}, {1}, {2, 1}, {3, 2, 1}, {255, 0, 255}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 24 {
			input = input[:24]
		}
		byteAt := func(i int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[i%len(input)]
		}
		starts := []lexer.Kind{lexer.ArrayStart, lexer.ProcedureStart, lexer.DictionaryStart}
		ends := []lexer.Kind{lexer.ArrayEnd, lexer.ProcedureEnd, lexer.DictionaryEnd}
		texts := []string{"[", "{", "<<"}
		count := int(byteAt(0)%12) + 1
		tokens := make([]lexer.Token, 0, count*4+1)
		wantKinds := make([]NodeKind, 0, count)
		for i := 0; i < count; i++ {
			choice := int(byteAt(i+1)) % len(starts)
			pos := lexer.Position{Offset: 10 + i*10, Line: 1, Column: i + 1}
			tokens = append(tokens, lexer.Token{Kind: starts[choice], Text: texts[choice], Start: pos, End: pos})
			want := []NodeKind{ArrayNode, ProcedureNode, DictionaryNode}[choice]
			wantKinds = append(wantKinds, want)
			if byteAt(i+count+1)%2 == 1 {
				valuePos := lexer.Position{Offset: 11 + i*10, Line: 1, Column: i + 2}
				tokens = append(tokens, lexer.Token{Kind: lexer.Integer, Text: "1", Value: int64(1), Start: valuePos, End: valuePos})
			}
			endPos := lexer.Position{Offset: 12 + i*10, Line: 1, Column: i + 3}
			tokens = append(tokens, lexer.Token{Kind: ends[choice], Text: ends[choice].String(), Start: endPos, End: endPos})
		}
		eof := lexer.Position{Offset: 1000, Line: 100, Column: 1}
		tokens = append(tokens, lexer.Token{Kind: lexer.EOF, Start: eof, End: eof})
		program, err := New(tokens).Parse()
		if err != nil {
			t.Fatalf("Parse() rejected adjacent composites: %v", err)
		}
		if program == nil || len(program.Nodes) != count {
			t.Fatalf("Parse() produced program %#v, want %d top-level nodes", program, count)
		}
		for i, want := range wantKinds {
			if program.Nodes[i].Kind != want {
				t.Fatalf("node %d kind = %v, want %v", i, program.Nodes[i].Kind, want)
			}
		}
	})
}


// FuzzParserEOFSentinelCardinality covers empty input, one EOF, and repeated
// EOF sentinels with and without a preceding valid object.
func FuzzParserEOFSentinelCardinality(f *testing.F) {
	for _, seed := range [][]byte{{}, {0}, {1}, {2}, {3}, {255, 1}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 16 {
			input = input[:16]
		}
		byteAt := func(i int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[i%len(input)]
		}
		mode := byteAt(0) % 4
		pos := lexer.Position{Offset: 40, Line: 4, Column: 1}
		eofPos := lexer.Position{Offset: 90, Line: 9, Column: 1}
		var tokens []lexer.Token
		wantMessage := ""
		wantPos := 0
		wantError := true
		switch mode {
		case 0:
			// Empty stream has no EOF token.
			wantMessage = "token stream is missing EOF"
		case 1:
			tokens = []lexer.Token{{Kind: lexer.EOF, Start: eofPos, End: eofPos}}
			wantError = false
			wantPos = 1
		case 2:
			tokens = []lexer.Token{
				{Kind: lexer.EOF, Start: eofPos, End: eofPos},
				{Kind: lexer.EOF, Start: eofPos, End: eofPos},
			}
			wantMessage = "tokens found after EOF"
			wantPos = 1
		case 3:
			tokens = []lexer.Token{
				{Kind: lexer.Integer, Text: "1", Value: int64(1), Start: pos, End: pos},
				{Kind: lexer.EOF, Start: eofPos, End: eofPos},
				{Kind: lexer.EOF, Start: eofPos, End: eofPos},
			}
			wantMessage = "tokens found after EOF"
			wantPos = 2
		}
		p := New(tokens)
		program, err := p.Parse()
		if !wantError {
			if err != nil || program == nil || len(program.Nodes) != 0 {
				t.Fatalf("single EOF Parse() = (%#v, %v), want empty Program", program, err)
			}
		} else {
			if program != nil {
				t.Fatalf("Parse() returned partial Program %#v", program)
			}
			syntaxErr, ok := err.(*SyntaxError)
			if !ok || syntaxErr.Message != wantMessage {
				t.Fatalf("Parse() error = %#v, want SyntaxError %q", err, wantMessage)
			}
			if mode == 2 || mode == 3 {
				if syntaxErr.Position != eofPos {
					t.Fatalf("error position = %+v, want %+v", syntaxErr.Position, eofPos)
				}
			}
		}
		if p.pos != wantPos || p.depth != 0 {
			t.Fatalf("parser state = pos %d depth %d, want %d/0", p.pos, p.depth, wantPos)
		}
		again, repeatedErr := p.Parse()
		if again != program || repeatedErr != err {
			t.Fatalf("repeated Parse() = (%#v, %v), want cached (%#v, %v)", again, repeatedErr, program, err)
		}
	})
}

// FuzzParserConfiguredDepthBoundary checks successful parses at or below the
// configured depth and deterministic rollback one level beyond the limit.
func FuzzParserConfiguredDepthBoundary(f *testing.F) {
	for _, seed := range [][]byte{{}, {1}, {2, 1}, {3, 2, 1}, {255, 0, 255}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 24 {
			input = input[:24]
		}
		byteAt := func(i int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[i%len(input)]
		}
		maxDepth := int(byteAt(0)%8) + 1
		extraDepth := int(byteAt(1) % 3) // below, at, or above maxDepth
		depth := maxDepth - 1 + extraDepth
		if depth < 1 {
			depth = 1
		}
		tokens := make([]lexer.Token, 0, depth*2+1)
		for i := 0; i < depth; i++ {
			pos := lexer.Position{Offset: 10 + i*2, Line: 1, Column: i + 1}
			tokens = append(tokens, lexer.Token{Kind: lexer.ArrayStart, Text: "[", Start: pos, End: pos})
		}
		for i := depth - 1; i >= 0; i-- {
			pos := lexer.Position{Offset: 100 + i*2, Line: 2, Column: depth - i}
			tokens = append(tokens, lexer.Token{Kind: lexer.ArrayEnd, Text: "]", Start: pos, End: pos})
		}
		eof := lexer.Position{Offset: 500, Line: 5, Column: 1}
		tokens = append(tokens, lexer.Token{Kind: lexer.EOF, Start: eof, End: eof})
		p := NewWithMaxDepth(tokens, maxDepth)
		program, err := p.Parse()
		if depth <= maxDepth {
			if err != nil || program == nil || len(program.Nodes) != 1 {
				t.Fatalf("depth %d with max %d Parse() = (%#v, %v), want one node", depth, maxDepth, program, err)
			}
			if p.depth != 0 || p.pos != len(tokens) {
				t.Fatalf("successful parser state = pos %d depth %d, want %d/0", p.pos, p.depth, len(tokens))
			}
		} else {
			if program != nil {
				t.Fatalf("over-depth Parse() returned partial Program %#v", program)
			}
			syntaxErr, ok := err.(*SyntaxError)
			if !ok || syntaxErr.Message != "maximum composite nesting depth exceeded" {
				t.Fatalf("over-depth error = %#v, want maximum-depth SyntaxError", err)
			}
			wantPos := tokens[maxDepth].Start
			if syntaxErr.Position != wantPos {
				t.Fatalf("depth error position = %+v, want %+v", syntaxErr.Position, wantPos)
			}
			if p.pos != 0 || p.depth != 0 {
				t.Fatalf("over-depth parser state = pos %d depth %d, want 0/0", p.pos, p.depth)
			}
		}
		again, repeatedErr := p.Parse()
		if again != program || repeatedErr != err {
			t.Fatalf("repeated Parse() = (%#v, %v), want cached (%#v, %v)", again, repeatedErr, program, err)
		}
	})
}

// FuzzParserFailureDoesNotPublishFollowingComposite verifies that a valid
// object after a malformed composite is not leaked as a partial Program.
func FuzzParserFailureDoesNotPublishFollowingComposite(f *testing.F) {
	for _, seed := range [][]byte{{}, {1}, {2, 1}, {3, 2, 1}, {255, 0, 255}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 16 {
			input = input[:16]
		}
		byteAt := func(i int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[i%len(input)]
		}
		openKinds := []lexer.Kind{lexer.ArrayStart, lexer.ProcedureStart, lexer.DictionaryStart}
		openTexts := []string{"[", "{", "<<"}
		closeKinds := []lexer.Kind{lexer.ArrayEnd, lexer.ProcedureEnd, lexer.DictionaryEnd}
		choice := int(byteAt(0)) % len(openKinds)
		openPos := lexer.Position{Offset: 10, Line: 1, Column: 1}
		badPos := lexer.Position{Offset: 20, Line: 1, Column: 11}
		eof := lexer.Position{Offset: 50, Line: 1, Column: 31}
		goodPos := lexer.Position{Offset: 30, Line: 1, Column: 21}
		wrong := (choice + 1 + int(byteAt(1))%2) % len(closeKinds)
		tokens := []lexer.Token{
			{Kind: openKinds[choice], Text: openTexts[choice], Start: openPos, End: openPos},
			{Kind: closeKinds[wrong], Text: closeKinds[wrong].String(), Start: badPos, End: badPos},
			{Kind: lexer.ArrayStart, Text: "[", Start: goodPos, End: goodPos},
			{Kind: lexer.ArrayEnd, Text: "]", Start: goodPos, End: goodPos},
			{Kind: lexer.EOF, Start: eof, End: eof},
		}
		p := New(tokens)
		program, err := p.Parse()
		if program != nil {
			t.Fatalf("Parse() published partial Program %#v after malformed first object", program)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok || syntaxErr.Message != "mismatched closing delimiter "+closeKinds[wrong].String() || syntaxErr.Position != badPos {
			t.Fatalf("Parse() error = %#v, want mismatched closer %s at %+v", err, closeKinds[wrong], badPos)
		}
		if p.pos != 0 || p.depth != 0 {
			t.Fatalf("parser state = pos %d depth %d, want 0/0", p.pos, p.depth)
		}
		again, repeatedErr := p.Parse()
		if again != nil || repeatedErr != err {
			t.Fatalf("repeated Parse() = (%#v, %v), want nil and cached error", again, repeatedErr)
		}
	})
}


// FuzzParserBinarySequenceMixedTopLevel verifies that materialized binary
// arrays coexist with ordinary atoms and text composites without reordering.
func FuzzParserBinarySequenceMixedTopLevel(f *testing.F) {
	for _, seed := range [][]byte{{}, {1}, {2, 1}, {3, 2, 1}, {255, 0, 255}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 16 {
			input = input[:16]
		}
		byteAt := func(i int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[i%len(input)]
		}
		pos := lexer.Position{Offset: 10, Line: 1, Column: 1}
		binary := &lexer.BinaryObjectSequence{
			TopLevelCount: 1,
			Objects: []lexer.BinaryObject{
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
				{Type: 1, Value: int64(byteAt(0))},
			},
		}
		tokens := []lexer.Token{
			{Kind: lexer.Integer, Text: "7", Value: int64(7), Start: pos, End: pos},
			{Kind: lexer.BinaryObjectSequence, Value: binary, Start: pos, End: pos},
			{Kind: lexer.ArrayStart, Text: "[", Start: pos, End: pos},
			{Kind: lexer.Name, Text: "x", Value: "x", Start: pos, End: pos},
			{Kind: lexer.ArrayEnd, Text: "]", Start: pos, End: pos},
			{Kind: lexer.EOF, Start: pos, End: pos},
		}
		program, err := New(tokens).Parse()
		if err != nil {
			t.Fatalf("Parse() rejected mixed binary/text sequence: %v", err)
		}
		if program == nil || len(program.Nodes) != 3 {
			t.Fatalf("Parse() produced %#v, want three top-level nodes", program)
		}
		want := []NodeKind{AtomNode, ArrayNode, ArrayNode}
		for i, kind := range want {
			if program.Nodes[i].Kind != kind {
				t.Fatalf("node %d kind = %v, want %v", i, program.Nodes[i].Kind, kind)
			}
		}
		if len(program.Nodes[1].Children) != 1 || program.Nodes[1].Children[0].Token.Value != int64(byteAt(0)) {
			t.Fatalf("binary array children = %#v, want one integer payload", program.Nodes[1].Children)
		}
		if len(program.Nodes[2].Children) != 1 || program.Nodes[2].Children[0].Token.Text != "x" {
			t.Fatalf("text array children = %#v, want name x", program.Nodes[2].Children)
		}
	})
}

// FuzzParserBinarySequenceMalformedGraph exercises invalid binary object
// records and array references while checking top-level rollback.
func FuzzParserBinarySequenceMalformedGraph(f *testing.F) {
	for _, seed := range [][]byte{{}, {1}, {2, 1}, {3, 2, 1}, {255, 0, 255}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 16 {
			input = input[:16]
		}
		byteAt := func(i int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[i%len(input)]
		}
		choice := int(byteAt(0) % 5)
		objects := []lexer.BinaryObject{{Type: 9, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}}, {Type: 1, Value: int64(1)}}
		want := ""
		switch choice {
		case 0:
			objects[0].Value = lexer.BinaryArrayReference{Offset: 3, Length: 1}
			want = "binary array reference is outside sequence"
		case 1:
			objects[0].Value = lexer.BinaryArrayReference{Offset: -1, Length: 1}
			want = "binary array reference has negative offset or length"
		case 2:
			objects[0].Length = 2
			want = "binary array reference length metadata does not match payload"
		case 3:
			objects[1] = lexer.BinaryObject{Type: 99}
			want = "unsupported binary object type 99"
		case 4:
			objects[1] = lexer.BinaryObject{Type: 1, Value: "not-an-integer"}
			want = "binary integer object has invalid payload"
		}
		pos := lexer.Position{Offset: 70, Line: 7, Column: 3}
		seq := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: objects}
		p := New([]lexer.Token{
			{Kind: lexer.Integer, Text: "8", Value: int64(8), Start: pos, End: pos},
			{Kind: lexer.BinaryObjectSequence, Value: seq, Start: pos, End: pos},
			{Kind: lexer.EOF, Start: pos, End: pos},
		})
		program, err := p.Parse()
		if program != nil {
			t.Fatalf("Parse() returned partial Program %#v", program)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok || syntaxErr.Message != want || syntaxErr.Position != pos {
			t.Fatalf("Parse() error = %#v, want %q at %+v", err, want, pos)
		}
		if p.pos != 1 || p.depth != 0 {
			t.Fatalf("parser state = pos %d depth %d, want 1/0", p.pos, p.depth)
		}
	})
}

// FuzzParserBinarySequenceSharedAndCyclicReferences checks graph sharing,
// cycle termination, and the depth guard on a cycle-closing array node.
func FuzzParserBinarySequenceSharedAndCyclicReferences(f *testing.F) {
	for _, seed := range [][]byte{{}, {1}, {2, 1}, {3, 2, 1}, {255, 0, 255}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 16 {
			input = input[:16]
		}
		byteAt := func(i int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[i%len(input)]
		}
		pos := lexer.Position{Offset: 80, Line: 8, Column: 1}
		shared := &lexer.BinaryObjectSequence{
			TopLevelCount: 2,
			Objects: []lexer.BinaryObject{
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
				{Type: 1, Value: int64(byteAt(0))},
			},
		}
		program, err := New([]lexer.Token{{Kind: lexer.BinaryObjectSequence, Value: shared, Start: pos, End: pos}, {Kind: lexer.EOF, Start: pos, End: pos}}).Parse()
		if err != nil || program == nil || len(program.Nodes) != 2 {
			t.Fatalf("shared-reference Parse() = (%#v, %v), want two arrays", program, err)
		}
		for i := range program.Nodes {
			if len(program.Nodes[i].Children) != 1 || program.Nodes[i].Children[0].Token.Value != int64(byteAt(0)) {
				t.Fatalf("shared node %d = %#v, want one referenced integer", i, program.Nodes[i])
			}
		}
		cycle := &lexer.BinaryObjectSequence{
			TopLevelCount: 1,
			Objects: []lexer.BinaryObject{{Type: 9, Value: lexer.BinaryArrayReference{Offset: 0, Length: 1}}},
		}
		cycleToken := lexer.Token{Kind: lexer.BinaryObjectSequence, Value: cycle, Start: pos, End: pos}
		maxDepth := 2 + int(byteAt(1)%3)
		cycleProgram, cycleErr := NewWithMaxDepth([]lexer.Token{cycleToken, {Kind: lexer.EOF, Start: pos, End: pos}}, maxDepth).Parse()
		if maxDepth == 2 {
			if cycleProgram != nil {
				t.Fatalf("cycle at maxDepth 2 returned Program %#v", cycleProgram)
			}
			syntaxErr, ok := cycleErr.(*SyntaxError)
			if !ok || syntaxErr.Message != "binary object nesting depth exceeded" {
				t.Fatalf("cycle depth error = %#v", cycleErr)
			}
		} else if cycleErr != nil || cycleProgram == nil || len(cycleProgram.Nodes) != 1 || len(cycleProgram.Nodes[0].Children) != 1 {
			t.Fatalf("cycle at maxDepth %d = (%#v, %v), want finite cyclic materialization", maxDepth, cycleProgram, cycleErr)
		}
	})
}


// FuzzParserBinaryObjectPayloadMatrix covers the supported scalar object
// encodings and verifies their materialized token values and node ordering.
func FuzzParserBinaryObjectPayloadMatrix(f *testing.F) {
	for _, seed := range [][]byte{{}, {0}, {1}, {2}, {3}, {4}, {5}, {6}, {10}, {255, 1, 2}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 32 {
			input = input[:32]
		}
		byteAt := func(i int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[i%len(input)]
		}
		count := 8
		objects := []lexer.BinaryObject{
			{Type: 0},
			{Type: 1, Value: int64(byteAt(0))},
			{Type: 2, Length: uint16(byteAt(1) % 32), Value: float64(int(byteAt(2)) - 128) / 10},
			{Type: 3, Executable: true, Length: 4, Value: "name"},
			{Type: 4, Value: byteAt(3)%2 == 0},
			{Type: 5, Length: 4, Value: "text"},
			{Type: 6, Length: 4, Value: "eval"},
			{Type: 10},
		}
		seq := &lexer.BinaryObjectSequence{TopLevelCount: count, Objects: objects}
		pos := lexer.Position{Offset: 90, Line: 9, Column: 1}
		program, err := New([]lexer.Token{{Kind: lexer.BinaryObjectSequence, Value: seq, Start: pos, End: pos}, {Kind: lexer.EOF, Start: pos, End: pos}}).Parse()
		if err != nil {
			t.Fatalf("valid scalar matrix rejected: %v", err)
		}
		if program == nil || len(program.Nodes) != count {
			t.Fatalf("matrix Parse() returned %#v, want %d nodes", program, count)
		}
		wantKinds := []lexer.Kind{lexer.Null, lexer.Integer, lexer.Real, lexer.Name, lexer.Boolean, lexer.String, lexer.ImmediatelyEvaluatedName, lexer.Mark}
		for i, wantKind := range wantKinds {
			if program.Nodes[i].Kind != AtomNode || program.Nodes[i].Token.Kind != wantKind {
				t.Fatalf("node %d = %#v, want AtomNode token kind %v", i, program.Nodes[i], wantKind)
			}
		}
		if program.Nodes[1].Token.Value != objects[1].Value ||
			program.Nodes[2].Token.Value != objects[2].Value ||
			program.Nodes[3].Token.Value != "name" ||
			program.Nodes[4].Token.Value != objects[4].Value ||
			program.Nodes[5].Token.Value != "text" ||
			program.Nodes[6].Token.Value != "eval" {
			t.Fatalf("materialized scalar values do not match source objects: %#v", program.Nodes)
		}
		if !program.Nodes[3].Executable || program.Nodes[6].Executable {
			t.Fatalf("name executable flags = %v/%v, want true/false", program.Nodes[3].Executable, program.Nodes[6].Executable)
		}
	})
}

// FuzzParserBinaryTopLevelCountBoundaries verifies the binary sequence
// envelope rejects invalid top-level counts and accepts the exact boundary.
func FuzzParserBinaryTopLevelCountBoundaries(f *testing.F) {
	for _, seed := range [][]byte{{}, {0}, {1}, {2}, {3}, {255}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 16 {
			input = input[:16]
		}
		byteAt := func(i int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[i%len(input)]
		}
		objectCount := 1 + int(byteAt(0)%5)
		mode := byteAt(1) % 4
		topCount := objectCount
		switch mode {
		case 0:
			topCount = -1
		case 1:
			topCount = 0
		case 2:
			topCount = objectCount + 1
		}
		objects := make([]lexer.BinaryObject, objectCount)
		for i := range objects {
			objects[i] = lexer.BinaryObject{Type: 1, Value: int64(i)}
		}
		seq := &lexer.BinaryObjectSequence{TopLevelCount: topCount, Objects: objects}
		pos := lexer.Position{Offset: 100, Line: 10, Column: 1}
		p := New([]lexer.Token{{Kind: lexer.BinaryObjectSequence, Value: seq, Start: pos, End: pos}, {Kind: lexer.EOF, Start: pos, End: pos}})
		program, err := p.Parse()
		if mode == 3 {
			if err != nil || program == nil || len(program.Nodes) != objectCount {
				t.Fatalf("valid top-level count %d/%d = (%#v, %v)", topCount, objectCount, program, err)
			}
			for i, node := range program.Nodes {
				if node.Token.Value != int64(i) {
					t.Fatalf("node %d value = %#v, want %d", i, node.Token.Value, i)
				}
			}
		} else {
			if program != nil {
				t.Fatalf("invalid top-level count %d returned Program %#v", topCount, program)
			}
			syntaxErr, ok := err.(*SyntaxError)
			if !ok || syntaxErr.Message != "invalid binary object sequence payload" || syntaxErr.Position != pos {
				t.Fatalf("invalid top-level count error = %#v", err)
			}
			if p.pos != 0 || p.depth != 0 {
				t.Fatalf("invalid envelope parser state = pos %d depth %d, want 0/0", p.pos, p.depth)
			}
		}
	})
}

// FuzzParserBinaryNestedArrayDepthBoundary exercises nested binary arrays
// immediately within and beyond the configured materialization depth.
func FuzzParserBinaryNestedArrayDepthBoundary(f *testing.F) {
	for _, seed := range [][]byte{{}, {1}, {2}, {3}, {4}, {255}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 16 {
			input = input[:16]
		}
		byteAt := func(i int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[i%len(input)]
		}
		arrayCount := 1 + int(byteAt(0)%4)
		maxDepth := 2 + arrayCount - 1 + int(byteAt(1)%2)
		objects := make([]lexer.BinaryObject, arrayCount+1)
		for i := 0; i < arrayCount; i++ {
			objects[i] = lexer.BinaryObject{Type: 9, Value: lexer.BinaryArrayReference{Offset: i + 1, Length: 1}}
		}
		objects[arrayCount] = lexer.BinaryObject{Type: 1, Value: int64(byteAt(2))}
		seq := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: objects}
		pos := lexer.Position{Offset: 120, Line: 12, Column: 1}
		p := NewWithMaxDepth([]lexer.Token{{Kind: lexer.BinaryObjectSequence, Value: seq, Start: pos, End: pos}, {Kind: lexer.EOF, Start: pos, End: pos}}, maxDepth)
		program, err := p.Parse()
		deepestArrayDepth := arrayCount + 1
		if deepestArrayDepth <= maxDepth {
			if err != nil || program == nil || len(program.Nodes) != 1 {
				t.Fatalf("nested binary arrays (%d) maxDepth %d = (%#v, %v), want success", arrayCount, maxDepth, program, err)
			}
			if p.pos != 2 || p.depth != 0 {
				t.Fatalf("successful nested parse state = pos %d depth %d", p.pos, p.depth)
			}
		} else {
			if program != nil {
				t.Fatalf("over-depth binary arrays returned Program %#v", program)
			}
			syntaxErr, ok := err.(*SyntaxError)
			if !ok || syntaxErr.Message != "binary object nesting depth exceeded" || syntaxErr.Position != pos {
				t.Fatalf("over-depth binary error = %#v", err)
			}
			if p.pos != 0 || p.depth != 0 {
				t.Fatalf("over-depth parser state = pos %d depth %d, want 0/0", p.pos, p.depth)
			}
		}
	})
}


// FuzzParserBinaryExecutableFlagMatrix verifies that binary object executable
// bits are interpreted according to each object's PLRM-specific semantics.
func FuzzParserBinaryExecutableFlagMatrix(f *testing.F) {
	for _, seed := range [][]byte{{}, {0}, {1}, {2}, {3}, {4}, {5}, {255}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 16 {
			input = input[:16]
		}
		byteAt := func(i int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[i%len(input)]
		}
		nameExec := byteAt(0)&1 != 0
		stringExec := byteAt(1)&1 != 0
		immediateExec := byteAt(2)&1 != 0
		arrayExec := byteAt(3)&1 != 0
		objects := []lexer.BinaryObject{
			{Type: 3, Executable: nameExec, Length: 4, Value: "name"},
			{Type: 5, Executable: stringExec, Length: 4, Value: "text"},
			{Type: 6, Executable: immediateExec, Length: 4, Value: "eval"},
			{Type: 9, Executable: arrayExec, Length: 1, Value: lexer.BinaryArrayReference{Offset: 4, Length: 1}},
			{Type: 1, Value: int64(byteAt(4))},
		}
		seq := &lexer.BinaryObjectSequence{TopLevelCount: 4, Objects: objects}
		pos := lexer.Position{Offset: 140, Line: 14, Column: 1}
		program, err := New([]lexer.Token{{Kind: lexer.BinaryObjectSequence, Value: seq, Start: pos, End: pos}, {Kind: lexer.EOF, Start: pos, End: pos}}).Parse()
		if err != nil || program == nil || len(program.Nodes) != 4 {
			t.Fatalf("executable matrix Parse() = (%#v, %v)", program, err)
		}
		want := []bool{nameExec, stringExec, false, arrayExec}
		for i, expected := range want {
			if program.Nodes[i].Executable != expected {
				t.Fatalf("node %d executable = %v, want %v", i, program.Nodes[i].Executable, expected)
			}
		}
		wantNameKind := lexer.LiteralName
		if nameExec {
			wantNameKind = lexer.Name
		}
		if program.Nodes[0].Token.Kind != wantNameKind || program.Nodes[1].Token.Kind != lexer.String || program.Nodes[2].Token.Kind != lexer.ImmediatelyEvaluatedName || program.Nodes[3].Kind != ArrayNode {
			t.Fatalf("unexpected node/token kinds: %#v", program.Nodes)
		}
		// An unresolved encoded system name stores literalness separately;
		// its executable flag is derived from that encoded attribute.
		encodedObjects := []lexer.BinaryObject{
			{Type: 3, Length: ^uint16(0), Value: lexer.EncodedSystemName{Index: uint32(byteAt(5)), Literal: byteAt(6)&1 != 0}},
			{Type: 6, Executable: true, Length: ^uint16(0), Value: lexer.EncodedSystemName{Index: uint32(byteAt(7)), Literal: true}},
		}
		encodedSeq := &lexer.BinaryObjectSequence{TopLevelCount: 2, Objects: encodedObjects}
		encodedProgram, encodedErr := New([]lexer.Token{{Kind: lexer.BinaryObjectSequence, Value: encodedSeq, Start: pos, End: pos}, {Kind: lexer.EOF, Start: pos, End: pos}}).Parse()
		if encodedErr != nil || encodedProgram == nil {
			t.Fatalf("encoded-name Parse() = (%#v, %v)", encodedProgram, encodedErr)
		}
		if encodedProgram.Nodes[0].Executable != !encodedObjects[0].Value.(lexer.EncodedSystemName).Literal || encodedProgram.Nodes[1].Executable {
			t.Fatalf("encoded-name executable flags = %v/%v", encodedProgram.Nodes[0].Executable, encodedProgram.Nodes[1].Executable)
		}
	})
}

// FuzzParserBinaryOverlappingArrayReferences verifies overlapping ranges
// materialize independent, correct subtrees without corrupting shared records.
func FuzzParserBinaryOverlappingArrayReferences(f *testing.F) {
	for _, seed := range [][]byte{{}, {1}, {2}, {3}, {4}, {255}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 16 {
			input = input[:16]
		}
		byteAt := func(i int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[i%len(input)]
		}
		a, b, c := int64(byteAt(0)), int64(byteAt(1)), int64(byteAt(2))
		objects := []lexer.BinaryObject{
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 2, Length: 2}, Length: 2},
			{Type: 9, Value: lexer.BinaryArrayReference{Offset: 3, Length: 2}, Length: 2},
			{Type: 1, Value: a},
			{Type: 1, Value: b},
			{Type: 1, Value: c},
		}
		seq := &lexer.BinaryObjectSequence{TopLevelCount: 2, Objects: objects}
		pos := lexer.Position{Offset: 150, Line: 15, Column: 1}
		program, err := New([]lexer.Token{{Kind: lexer.BinaryObjectSequence, Value: seq, Start: pos, End: pos}, {Kind: lexer.EOF, Start: pos, End: pos}}).Parse()
		if err != nil || program == nil || len(program.Nodes) != 2 {
			t.Fatalf("overlapping references Parse() = (%#v, %v)", program, err)
		}
		want := [][]int64{{a, b}, {b, c}}
		for i := range want {
			if len(program.Nodes[i].Children) != 2 {
				t.Fatalf("array %d children = %#v", i, program.Nodes[i].Children)
			}
			for j := range want[i] {
				if program.Nodes[i].Children[j].Token.Value != want[i][j] {
					t.Fatalf("array %d child %d = %#v, want %d", i, j, program.Nodes[i].Children[j], want[i][j])
				}
			}
		}
	})
}

// FuzzParserBinarySequenceEnvelopeMetadata preserves the decoded sequence
// envelope as the source token payload while materializing its top-level nodes.
func FuzzParserBinarySequenceEnvelopeMetadata(f *testing.F) {
	for _, seed := range [][]byte{{}, {1}, {2}, {3}, {255}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 16 {
			input = input[:16]
		}
		byteAt := func(i int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[i%len(input)]
		}
		tokenType := byte(128 + byteAt(0)%4)
		tag := byteAt(1)
		executable := byteAt(2)&1 != 0
		totalSize := int(byteAt(3)) + 8
		seq := &lexer.BinaryObjectSequence{
			TokenType: tokenType, Tag: tag, TopLevelCount: 1,
			Executable: executable, TotalSize: totalSize,
			Objects: []lexer.BinaryObject{{Type: 9, Executable: executable, Length: 1, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}}, {Type: 1, Value: int64(byteAt(4))}},
		}
		pos := lexer.Position{Offset: 160, Line: 16, Column: 1}
		program, err := New([]lexer.Token{{Kind: lexer.BinaryObjectSequence, Value: seq, Start: pos, End: pos}, {Kind: lexer.EOF, Start: pos, End: pos}}).Parse()
		if err != nil || program == nil || len(program.Nodes) != 1 {
			t.Fatalf("metadata sequence Parse() = (%#v, %v)", program, err)
		}
		got, ok := program.Nodes[0].Token.Value.(*lexer.BinaryObjectSequence)
		if !ok || got != seq {
			t.Fatalf("binary token payload = %#v, want original sequence pointer", program.Nodes[0].Token.Value)
		}
		if got.TokenType != tokenType || got.Tag != tag || got.Executable != executable || got.TotalSize != totalSize {
			t.Fatalf("sequence metadata changed: %#v", got)
		}
		if !program.Nodes[0].Executable || len(program.Nodes[0].Children) != 1 || program.Nodes[0].Children[0].Token.Value != seq.Objects[1].Value {
			t.Fatalf("top-level binary array materialization = %#v", program.Nodes[0])
		}
	})
}


// FuzzParseSourceBOSOpaquePayloadLineEndingPositions checks that byte-oriented
// BOS payloads advance physical source positions correctly, including a CRLF
// pair split between the opaque binary payload and following PostScript text.
func FuzzParseSourceBOSOpaquePayloadLineEndingPositions(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{'\r'},
		{'\n'},
		{'\r', '\n'},
		{'x', '\r'},
		{'x', '\r', '\n'},
		{'\r', 'x', '\n'},
		{0, 255, '\r', '\n', 1},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, payload []byte) {
		if len(payload) > 48 {
			payload = payload[:48]
		}

		// A Type 5 record points at inline string bytes immediately after the
		// eight-byte object table. The string is opaque, so CR/LF bytes inside
		// it must affect positions but must never become PostScript tokens.
		record := make([]byte, 8)
		record[0] = 5
		binary.BigEndian.PutUint16(record[2:4], uint16(len(payload)))
		binary.BigEndian.PutUint32(record[4:8], 8)
		totalSize := 4 + len(record) + len(payload)
		header := []byte{128, 1, 0, 0}
		binary.BigEndian.PutUint16(header[2:4], uint16(totalSize))

		const prefix = "1 "
		source := append([]byte(prefix), header...)
		source = append(source, record...)
		source = append(source, payload...)
		binaryEnd := len(source)
		source = append(source, '\n', '4', '2')
		followingOffset := binaryEnd + 1

		positionAt := func(offset int) lexer.Position {
			position := lexer.Position{Line: 1, Column: 1}
			for i := 0; i < offset; i++ {
				switch source[i] {
				case '\r':
					if i+1 < offset && source[i+1] == '\n' {
						i++
					}
					position.Line++
					position.Column = 1
				case '\n':
					position.Line++
					position.Column = 1
				default:
					position.Column++
				}
				position.Offset = i + 1
			}
			position.Offset = offset
			return position
		}

		program, err := ParseSource(source)
		if err != nil {
			t.Fatalf("ParseSource() rejected valid opaque BOS payload %x: %v", payload, err)
		}
		if program == nil || len(program.Nodes) != 3 {
			t.Fatalf("ParseSource() program = %#v, want integer/BOS/integer roots", program)
		}
		if program.Nodes[0].Token.Kind != lexer.Integer || program.Nodes[0].Token.Value != int64(1) {
			t.Fatalf("first root = %#v, want integer 1", program.Nodes[0])
		}

		root := program.Nodes[1]
		if root.Kind != ArrayNode || len(root.Children) != 1 ||
			root.Children[0].Kind != AtomNode || root.Children[0].Token.Kind != lexer.String ||
			root.Children[0].Token.Value != string(payload) {
			t.Fatalf("BOS root = %#v, want one literal string child preserving payload bytes", root)
		}
		if root.Token.Start != positionAt(len(prefix)) {
			t.Errorf("BOS start = %+v, want %+v", root.Token.Start, positionAt(len(prefix)))
		}
		if root.Token.End != positionAt(binaryEnd) {
			t.Errorf("BOS end = %+v, want %+v", root.Token.End, positionAt(binaryEnd))
		}

		following := program.Nodes[2].Token
		if following.Kind != lexer.Integer || following.Value != int64(42) {
			t.Fatalf("following root = %#v, want integer 42", following)
		}
		if following.Start != positionAt(followingOffset) {
			t.Errorf("following token start = %+v, want %+v", following.Start, positionAt(followingOffset))
		}
		if following.End != positionAt(followingOffset+2) {
			t.Errorf("following token end = %+v, want %+v", following.End, positionAt(followingOffset+2))
		}
	})
}


// FuzzParseSourceAdjacentBinaryTokensPreservePositions verifies that an
// opaque BOS payload can be followed immediately by another binary token
// without a textual separator and without corrupting source positions.
func FuzzParseSourceAdjacentBinaryTokensPreservePositions(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{'\r'},
		{'\n'},
		{'\r', '\n'},
		{'x', '\r'},
		{'x', '\r', '\n'},
		{'\r', 'x', '\n'},
		{0, 127, 128, 255, '\r', '\n'},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, payload []byte) {
		if len(payload) > 48 {
			payload = payload[:48]
		}

		record := make([]byte, 8)
		record[0] = 5 // inline literal String
		binary.BigEndian.PutUint16(record[2:4], uint16(len(payload)))
		binary.BigEndian.PutUint32(record[4:8], 8)

		totalSize := 4 + len(record) + len(payload)
		header := []byte{128, 1, 0, 0}
		binary.BigEndian.PutUint16(header[2:4], uint16(totalSize))

		const prefix = "1 "
		source := append([]byte(prefix), header...)
		source = append(source, record...)
		source = append(source, payload...)
		firstEnd := len(source)

		// Binary int32 token 132 follows the BOS payload with no separator.
		source = append(source, 132, 0, 0, 0, 42)

		positionAt := func(offset int) lexer.Position {
			position := lexer.Position{Line: 1, Column: 1}
			for i := 0; i < offset; i++ {
				switch source[i] {
				case '\r':
					if i+1 < offset && source[i+1] == '\n' {
						i++
					}
					position.Line++
					position.Column = 1
				case '\n':
					position.Line++
					position.Column = 1
				default:
					position.Column++
				}
				position.Offset = i + 1
			}
			position.Offset = offset
			return position
		}

		program, err := ParseSource(source)
		if err != nil {
			t.Fatalf("ParseSource() error for opaque payload %x: %v", payload, err)
		}
		if program == nil || len(program.Nodes) != 3 {
			t.Fatalf("program = %#v, want three roots: integer, BOS array, binary integer", program)
		}
		if program.Nodes[0].Kind != AtomNode ||
			program.Nodes[0].Token.Kind != lexer.Integer ||
			program.Nodes[0].Token.Value != int64(1) {
			t.Fatalf("first root = %#v, want integer 1", program.Nodes[0])
		}

		bos := program.Nodes[1]
		if bos.Kind != ArrayNode || len(bos.Children) != 1 ||
			bos.Children[0].Token.Kind != lexer.String ||
			bos.Children[0].Token.Value != string(payload) {
			t.Fatalf("BOS root = %#v, want one inline String preserving payload bytes", bos)
		}
		if bos.Token.Start != positionAt(len(prefix)) || bos.Token.End != positionAt(firstEnd) {
			t.Errorf("BOS span = %+v..%+v, want %+v..%+v",
				bos.Token.Start, bos.Token.End, positionAt(len(prefix)), positionAt(firstEnd))
		}

		following := program.Nodes[2].Token
		if following.Kind != lexer.Integer || following.Value != int64(42) {
			t.Fatalf("adjacent binary token = %#v, want integer 42", following)
		}
		if following.Start != positionAt(firstEnd) {
			t.Errorf("adjacent binary token start = %+v, want %+v", following.Start, positionAt(firstEnd))
		}
		if following.End != positionAt(firstEnd+5) {
			t.Errorf("adjacent binary token end = %+v, want %+v", following.End, positionAt(firstEnd+5))
		}
	})
}


// FuzzParseSourceConsecutiveBOSAndASCIIMixedRoots checks that adjacent BOS
// envelopes remain independent across byte-order changes and an ASCII
// composite inserted between the binary sequences.
func FuzzParseSourceConsecutiveBOSAndASCIIMixedRoots(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{1},
		{42, 7, 99, 123},
		{0, 255, 128, 127},
		{255, 0, 1, 2},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 16 {
			input = input[:16]
		}
		byteAt := func(i int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[i%len(input)]
		}

		makeSequence := func(tokenType byte, value byte) []byte {
			little := tokenType == 129 || tokenType == 131
			record := bosParserObject(1, 0, uint32(value), little)
			header := []byte{tokenType, 1, 0, 12}
			if little {
				header[2], header[3] = 12, 0
			}
			return append(header, record...)
		}

		source := make([]byte, 0, 4*12+3)
		values := []byte{byteAt(0), byteAt(1), byteAt(2), byteAt(3)}
		types := []byte{128, 129, 130, 131}
		spans := make([][2]int, 0, len(types))
		for i := 0; i < 2; i++ {
			start := len(source)
			source = append(source, makeSequence(types[i], values[i])...)
			spans = append(spans, [2]int{start, len(source)})
		}

		asciiStart := len(source)
		source = append(source, '[', '7', ']')
		asciiEnd := len(source)

		for i := 2; i < len(types); i++ {
			start := len(source)
			source = append(source, makeSequence(types[i], values[i])...)
			spans = append(spans, [2]int{start, len(source)})
		}

		program, err := ParseSource(source)
		if err != nil {
			t.Fatalf("ParseSource() rejected consecutive mixed BOS source: %v", err)
		}
		if program == nil || len(program.Nodes) != 5 {
			t.Fatalf("program = %#v, want four BOS roots and one ASCII array", program)
		}

		wantOrder := []struct {
			kind  NodeKind
			value int64
		}{
			{ArrayNode, int64(values[0])},
			{ArrayNode, int64(values[1])},
			{ArrayNode, 7},
			{ArrayNode, int64(values[2])},
			{ArrayNode, int64(values[3])},
		}
		for i, want := range wantOrder {
			node := program.Nodes[i]
			if node.Kind != want.kind || len(node.Children) != 1 ||
				node.Children[0].Token.Kind != lexer.Integer ||
				node.Children[0].Token.Value != want.value {
				t.Fatalf("root %d = %#v, want %v containing integer %d",
					i, node, want.kind, want.value)
			}
		}

		positionAt := func(offset int) lexer.Position {
			return lexer.Position{Offset: offset, Line: 1, Column: offset + 1}
		}
		for i, rootIndex := range []int{0, 1, 3, 4} {
			start, end := spans[i][0], spans[i][1]
			node := program.Nodes[rootIndex]
			if node.Token.Start != positionAt(start) || node.Token.End != positionAt(end) {
				t.Errorf("BOS root %d span = %+v..%+v, want %+v..%+v",
					rootIndex, node.Token.Start, node.Token.End, positionAt(start), positionAt(end))
			}
		}
		ascii := program.Nodes[2]
		if ascii.Token.Start != positionAt(asciiStart) || ascii.Token.End != positionAt(asciiEnd) {
			t.Errorf("ASCII array span = %+v..%+v, want %+v..%+v",
				ascii.Token.Start, ascii.Token.End, positionAt(asciiStart), positionAt(asciiEnd))
		}
	})
}


// FuzzParserLateMalformedBOSRollsBackProgramAndIsolatesState verifies that a
// malformed BOS after valid binary and ASCII roots never publishes a partial
// Program and does not poison a fresh Parser instance.
func FuzzParserLateMalformedBOSRollsBackProgramAndIsolatesState(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{0},
		{1, 42},
		{2, 255},
		{3, 7},
		{4, 128, 255},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 16 {
			input = input[:16]
		}
		byteAt := func(i int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[i%len(input)]
		}

		validSequence := &lexer.BinaryObjectSequence{
			TopLevelCount: 1,
			Objects:       []lexer.BinaryObject{{Type: 1, Value: int64(byteAt(1))}},
		}
		validBOSPos := lexer.Position{Offset: 10, Line: 2, Column: 1}
		asciiOpenPos := lexer.Position{Offset: 20, Line: 3, Column: 1}
		asciiValuePos := lexer.Position{Offset: 21, Line: 3, Column: 2}
		asciiClosePos := lexer.Position{Offset: 22, Line: 3, Column: 3}
		malformedPos := lexer.Position{Offset: 30, Line: 4, Column: 1}
		eofPos := lexer.Position{Offset: 31, Line: 4, Column: 2}

		malformed := &lexer.BinaryObjectSequence{
			TopLevelCount: 1,
			Objects:       []lexer.BinaryObject{{Type: 1, Value: int64(1)}},
		}
		wantMessage := ""
		switch byteAt(0) % 4 {
		case 0:
			malformed.TopLevelCount = 0
			wantMessage = "invalid binary object sequence payload"
		case 1:
			malformed.Objects = []lexer.BinaryObject{
				{Type: 9, Value: lexer.BinaryArrayReference{Offset: 8, Length: 1}},
				{Type: 1, Value: int64(1)},
			}
			wantMessage = "binary array reference is outside sequence"
		case 2:
			malformed.Objects = []lexer.BinaryObject{{Type: 99}}
			wantMessage = "unsupported binary object type 99"
		case 3:
			malformed.Objects = []lexer.BinaryObject{{Type: 1, Value: "invalid"}}
			wantMessage = "binary integer object has invalid payload"
		}

		validPrefix := []lexer.Token{
			{Kind: lexer.BinaryObjectSequence, Value: validSequence, Start: validBOSPos, End: validBOSPos},
			{Kind: lexer.ArrayStart, Text: "[", Start: asciiOpenPos, End: asciiOpenPos},
			{Kind: lexer.Integer, Text: "7", Value: int64(7), Start: asciiValuePos, End: asciiValuePos},
			{Kind: lexer.ArrayEnd, Text: "]", Start: asciiClosePos, End: asciiClosePos},
		}
		tokens := append([]lexer.Token(nil), validPrefix...)
		tokens = append(tokens,
			lexer.Token{Kind: lexer.BinaryObjectSequence, Value: malformed, Start: malformedPos, End: malformedPos},
			lexer.Token{Kind: lexer.EOF, Start: eofPos, End: eofPos},
		)

		p := New(tokens)
		program, err := p.Parse()
		if program != nil {
			t.Fatalf("Parse() published partial Program %#v after malformed trailing BOS", program)
		}
		syntaxErr, ok := err.(*SyntaxError)
		if !ok || syntaxErr.Message != wantMessage || syntaxErr.Position != malformedPos {
			t.Fatalf("Parse() error = %#v, want %q at %+v", err, wantMessage, malformedPos)
		}
		if p.pos != len(validPrefix) || p.depth != 0 {
			t.Fatalf("parser state after failure = pos %d depth %d, want %d/0",
				p.pos, p.depth, len(validPrefix))
		}

		again, repeatedErr := p.Parse()
		if again != nil || repeatedErr != err {
			t.Fatalf("repeated Parse() = (%#v, %v), want nil and cached error %v",
				again, repeatedErr, err)
		}
		if p.pos != len(validPrefix) || p.depth != 0 {
			t.Fatalf("parser state after repeated failure = pos %d depth %d, want %d/0",
				p.pos, p.depth, len(validPrefix))
		}

		freshTokens := append([]lexer.Token(nil), validPrefix...)
		freshTokens = append(freshTokens, lexer.Token{Kind: lexer.EOF, Start: eofPos, End: eofPos})
		freshProgram, freshErr := New(freshTokens).Parse()
		if freshErr != nil || freshProgram == nil || len(freshProgram.Nodes) != 2 {
			t.Fatalf("fresh Parser on valid prefix = (%#v, %v), want two independent roots",
				freshProgram, freshErr)
		}
		if freshProgram.Nodes[0].Kind != ArrayNode ||
			len(freshProgram.Nodes[0].Children) != 1 ||
			freshProgram.Nodes[0].Children[0].Token.Value != int64(byteAt(1)) {
			t.Fatalf("fresh BOS root = %#v, want integer %d", freshProgram.Nodes[0], byteAt(1))
		}
		if freshProgram.Nodes[1].Kind != ArrayNode ||
			len(freshProgram.Nodes[1].Children) != 1 ||
			freshProgram.Nodes[1].Children[0].Token.Value != int64(7) {
			t.Fatalf("fresh ASCII root = %#v, want array containing integer 7", freshProgram.Nodes[1])
		}
	})
}


// FuzzParserMixedASCIIBOSDepthAccounting verifies that ASCII composite frames
// and nested BOS array references share one consistent maximum-depth budget.
func FuzzParserMixedASCIIBOSDepthAccounting(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{1, 1, 0},
		{2, 3, 1},
		{3, 4, 2},
		{4, 2, 0},
		{255, 255, 255},
	} {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 16 {
			input = input[:16]
		}
		byteAt := func(i int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[i%len(input)]
		}

		asciiDepth := 1 + int(byteAt(0)%4)
		binaryArrayCount := 1 + int(byteAt(1)%4)
		rotation := int(byteAt(2) % 3)
		openKinds := []lexer.Kind{lexer.ArrayStart, lexer.ProcedureStart, lexer.DictionaryStart}
		closeKinds := []lexer.Kind{lexer.ArrayEnd, lexer.ProcedureEnd, lexer.DictionaryEnd}
		openTexts := []string{"[", "{", "<<"}
		closeTexts := []string{"]", "}", ">>"}
		nodeKinds := []NodeKind{ArrayNode, ProcedureNode, DictionaryNode}

		objects := make([]lexer.BinaryObject, binaryArrayCount+1)
		for i := 0; i < binaryArrayCount; i++ {
			objects[i] = lexer.BinaryObject{
				Type: 9, Length: 1,
				Value: lexer.BinaryArrayReference{Offset: i + 1, Length: 1},
			}
		}
		integerValue := int64(byteAt(3))
		objects[binaryArrayCount] = lexer.BinaryObject{Type: 1, Value: integerValue}
		sequence := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: objects}

		tokens := make([]lexer.Token, 0, asciiDepth*2+2)
		positions := make([]lexer.Position, asciiDepth)
		for level := 0; level < asciiDepth; level++ {
			kind := (rotation + level) % len(openKinds)
			position := lexer.Position{Offset: 100 + level*20, Line: 2 + level, Column: 1 + level}
			positions[level] = position
			tokens = append(tokens, lexer.Token{
				Kind: openKinds[kind], Text: openTexts[kind], Start: position, End: position,
			})
		}
		bosPosition := lexer.Position{Offset: 500, Line: 20, Column: 7}
		bosEnd := lexer.Position{Offset: 520, Line: 20, Column: 27}
		tokens = append(tokens, lexer.Token{
			Kind: lexer.BinaryObjectSequence, Text: "BOS",
			Value: sequence, Start: bosPosition, End: bosEnd,
		})
		for level := asciiDepth - 1; level >= 0; level-- {
			kind := (rotation + level) % len(closeKinds)
			position := lexer.Position{Offset: 700 + level*20, Line: 30 + level, Column: 2 + level}
			tokens = append(tokens, lexer.Token{
				Kind: closeKinds[kind], Text: closeTexts[kind], Start: position, End: position,
			})
		}
		eofPosition := lexer.Position{Offset: 900, Line: 50, Column: 1}
		tokens = append(tokens, lexer.Token{Kind: lexer.EOF, Start: eofPosition, End: eofPosition})

		// A BOS top-level array begins at ASCII depth + 2 in the parser's
		// materialized tree; each nested binary array adds one more level.
		exactMaxDepth := asciiDepth + 2 + binaryArrayCount - 1
		exactParser := NewWithMaxDepth(tokens, exactMaxDepth)
		program, err := exactParser.Parse()
		if err != nil || program == nil || len(program.Nodes) != 1 {
			t.Fatalf("exact mixed depth %d Parse() = (%#v, %v), want success",
				exactMaxDepth, program, err)
		}
		if exactParser.pos != len(tokens) || exactParser.depth != 0 {
			t.Fatalf("exact-depth state = pos %d depth %d, want %d/0",
				exactParser.pos, exactParser.depth, len(tokens))
		}

		current := program.Nodes[0]
		for level := 0; level < asciiDepth; level++ {
			wantKind := nodeKinds[(rotation+level)%len(nodeKinds)]
			if current.Kind != wantKind || len(current.Children) != 1 {
				t.Fatalf("ASCII level %d = %#v, want kind %v with one child", level, current, wantKind)
			}
			current = current.Children[0]
		}
		if current.Token.Kind != lexer.BinaryObjectSequence || len(current.Children) != 1 {
			t.Fatalf("BOS node = %#v, want one binary root array", current)
		}
		current = current.Children[0]
		for level := 0; level < binaryArrayCount; level++ {
			if current.Kind != ArrayNode {
				t.Fatalf("binary array level %d kind = %v, want ArrayNode", level, current.Kind)
			}
			if level == binaryArrayCount-1 {
				if len(current.Children) != 1 || current.Children[0].Token.Value != integerValue {
					t.Fatalf("deepest binary array = %#v, want integer %d", current, integerValue)
				}
				current = current.Children[0]
			} else {
				if len(current.Children) != 1 {
					t.Fatalf("binary array level %d has %d children, want one", level, len(current.Children))
				}
				current = current.Children[0]
			}
		}
		if current.Token.Kind != lexer.Integer || current.Token.Value != integerValue {
			t.Fatalf("terminal binary node = %#v, want integer %d", current, integerValue)
		}

		overDepth := exactMaxDepth - 1
		failingParser := NewWithMaxDepth(tokens, overDepth)
		failedProgram, failedErr := failingParser.Parse()
		if failedProgram != nil {
			t.Fatalf("over-depth mixed parse returned partial Program %#v", failedProgram)
		}
		syntaxErr, ok := failedErr.(*SyntaxError)
		if !ok || syntaxErr.Message != "binary object nesting depth exceeded" || syntaxErr.Position != bosPosition {
			t.Fatalf("over-depth error = %#v, want binary depth error at %+v", failedErr, bosPosition)
		}
		if failingParser.pos != 0 || failingParser.depth != 0 {
			t.Fatalf("over-depth rollback = pos %d depth %d, want 0/0",
				failingParser.pos, failingParser.depth)
		}
		again, repeatedErr := failingParser.Parse()
		if again != nil || repeatedErr != failedErr {
			t.Fatalf("repeated over-depth Parse() = (%#v, %v), want cached error %v",
				again, repeatedErr, failedErr)
		}
		if failingParser.pos != 0 || failingParser.depth != 0 {
			t.Fatalf("cached failure state = pos %d depth %d, want 0/0",
				failingParser.pos, failingParser.depth)
		}
	})
}


// FuzzParserBOSSharedReferencesInsideASCIIComposites exercises shared BOS
// array-reference graphs as operands nested in ordinary ASCII composites.
func FuzzParserBOSSharedReferencesInsideASCIIComposites(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{1, 0, 0},
		{2, 1, 1},
		{3, 2, 2},
		{4, 3, 1},
		{255, 255, 255},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 16 {
			input = input[:16]
		}
		byteAt := func(i int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[i%len(input)]
		}
		asciiDepth := 1 + int(byteAt(0)%4)
		rotation := int(byteAt(1) % 3)
		integerValue := int64(byteAt(2))

		openKinds := []lexer.Kind{lexer.ArrayStart, lexer.ProcedureStart, lexer.DictionaryStart}
		closeKinds := []lexer.Kind{lexer.ArrayEnd, lexer.ProcedureEnd, lexer.DictionaryEnd}
		openTexts := []string{"[", "{", "<<"}
		closeTexts := []string{"]", "}", ">>"}
		nodeKinds := []NodeKind{ArrayNode, ProcedureNode, DictionaryNode}

		sharedSequence := &lexer.BinaryObjectSequence{
			TopLevelCount: 2,
			Objects: []lexer.BinaryObject{
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 2, Length: 1}},
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 3, Length: 1}},
				{Type: 1, Value: integerValue},
			},
		}
		tokens := make([]lexer.Token, 0, asciiDepth*2+2)
		for level := 0; level < asciiDepth; level++ {
			kind := (rotation + level) % len(openKinds)
			position := lexer.Position{Offset: 100 + level*20, Line: 2 + level, Column: 1 + level}
			tokens = append(tokens, lexer.Token{
				Kind: openKinds[kind], Text: openTexts[kind], Start: position, End: position,
			})
		}
		bosPosition := lexer.Position{Offset: 500, Line: 20, Column: 7}
		bosEnd := lexer.Position{Offset: 510, Line: 20, Column: 17}
		tokens = append(tokens, lexer.Token{
			Kind: lexer.BinaryObjectSequence, Text: "BOS",
			Value: sharedSequence, Start: bosPosition, End: bosEnd,
		})
		for level := asciiDepth - 1; level >= 0; level-- {
			kind := (rotation + level) % len(closeKinds)
			position := lexer.Position{Offset: 700 + level*20, Line: 30 + level, Column: 2 + level}
			tokens = append(tokens, lexer.Token{
				Kind: closeKinds[kind], Text: closeTexts[kind], Start: position, End: position,
			})
		}
		eof := lexer.Position{Offset: 900, Line: 50, Column: 1}
		tokens = append(tokens, lexer.Token{Kind: lexer.EOF, Start: eof, End: eof})

		exactDepth := asciiDepth + 3
		p := NewWithMaxDepth(tokens, exactDepth)
		program, err := p.Parse()
		if err != nil || program == nil || len(program.Nodes) != 1 {
			t.Fatalf("shared BOS inside ASCII composites = (%#v, %v), want success", program, err)
		}
		current := program.Nodes[0]
		for level := 0; level < asciiDepth; level++ {
			wantKind := nodeKinds[(rotation+level)%len(nodeKinds)]
			if current.Kind != wantKind || len(current.Children) != 1 {
				t.Fatalf("ASCII level %d = %#v, want %v with one child", level, current, wantKind)
			}
			current = current.Children[0]
		}
		if current.Token.Kind != lexer.BinaryObjectSequence || len(current.Children) != 2 {
			t.Fatalf("BOS node = %#v, want two shared top-level roots", current)
		}
		for rootIndex := 0; rootIndex < 2; rootIndex++ {
			root := current.Children[rootIndex]
			if root.Kind != ArrayNode || len(root.Children) != 1 {
				t.Fatalf("shared root %d = %#v, want one nested array", rootIndex, root)
			}
			nested := root.Children[0]
			if nested.Kind != ArrayNode || len(nested.Children) != 1 ||
				nested.Children[0].Token.Kind != lexer.Integer ||
				nested.Children[0].Token.Value != integerValue {
				t.Fatalf("shared root %d nested subtree = %#v, want integer %d", rootIndex, nested, integerValue)
			}
		}
		if p.pos != len(tokens) || p.depth != 0 {
			t.Fatalf("successful shared graph state = pos %d depth %d, want %d/0",
				p.pos, p.depth, len(tokens))
		}

		tooShallow := NewWithMaxDepth(tokens, exactDepth-1)
		partial, depthErr := tooShallow.Parse()
		syntaxErr, ok := depthErr.(*SyntaxError)
		if partial != nil || !ok ||
			syntaxErr.Message != "binary object nesting depth exceeded" ||
			syntaxErr.Position != bosPosition {
			t.Fatalf("one-level-over Parse() = (%#v, %v), want binary depth error at %+v",
				partial, depthErr, bosPosition)
		}
		if tooShallow.pos != 0 || tooShallow.depth != 0 {
			t.Fatalf("one-level-over rollback = pos %d depth %d, want 0/0",
				tooShallow.pos, tooShallow.depth)
		}
		again, repeatedErr := tooShallow.Parse()
		if again != nil || repeatedErr != depthErr {
			t.Fatalf("repeated failed Parse() = (%#v, %v), want cached error %v",
				again, repeatedErr, depthErr)
		}

		cycle := &lexer.BinaryObjectSequence{
			TopLevelCount: 1,
			Objects: []lexer.BinaryObject{{
				Type: 9, Length: 1,
				Value: lexer.BinaryArrayReference{Offset: 0, Length: 1},
			}},
		}
		cycleTokens := append([]lexer.Token(nil), tokens[:asciiDepth]...)
		cycleTokens = append(cycleTokens,
			lexer.Token{Kind: lexer.BinaryObjectSequence, Text: "BOS-cycle", Value: cycle, Start: bosPosition, End: bosEnd},
		)
		for level := asciiDepth - 1; level >= 0; level-- {
			kind := (rotation + level) % len(closeKinds)
			position := lexer.Position{Offset: 1100 + level*20, Line: 60 + level, Column: 2}
			cycleTokens = append(cycleTokens, lexer.Token{
				Kind: closeKinds[kind], Text: closeTexts[kind], Start: position, End: position,
			})
		}
		cycleTokens = append(cycleTokens, lexer.Token{Kind: lexer.EOF, Start: eof, End: eof})
		cycleAtBoundary, cycleErr := NewWithMaxDepth(cycleTokens, asciiDepth+3).Parse()
		if cycleErr != nil || cycleAtBoundary == nil {
			t.Fatalf("cycle at closing-reference boundary = (%#v, %v), want finite success", cycleAtBoundary, cycleErr)
		}
		cycleOver, cycleOverErr := NewWithMaxDepth(cycleTokens, asciiDepth+2).Parse()
		cycleSyntaxErr, cycleOK := cycleOverErr.(*SyntaxError)
		if cycleOver != nil || !cycleOK ||
			cycleSyntaxErr.Message != "binary object nesting depth exceeded" ||
			cycleSyntaxErr.Position != bosPosition {
			t.Fatalf("cycle over depth = (%#v, %v), want depth error at %+v",
				cycleOver, cycleOverErr, bosPosition)
		}
	})
}


// FuzzParserInstancesIsolateSharedBOSGraphs verifies that repeated token roots
// share one detached graph within a Parser, but never across Parser instances.
func FuzzParserInstancesIsolateSharedBOSGraphs(f *testing.F) {
	for _, seed := range [][]byte{{}, {1}, {2, 0}, {3, 1}, {255, 1}} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 16 {
			input = input[:16]
		}
		byteAt := func(i int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[i%len(input)]
		}
		value := int64(byteAt(0))
		position := lexer.Position{Offset: 240, Line: 24, Column: 3}
		sequence := &lexer.BinaryObjectSequence{
			TokenType: 128, Tag: uint32(byteAt(1)), TopLevelCount: 1,
			Objects: []lexer.BinaryObject{
				{Type: 9, Length: 1, Value: lexer.BinaryArrayReference{Offset: 1, Length: 1}},
				{Type: 1, Value: value},
			},
		}
		tokens := []lexer.Token{
			{Kind: lexer.BinaryObjectSequence, Value: sequence, Start: position, End: position},
			{Kind: lexer.BinaryObjectSequence, Value: sequence, Start: position, End: position},
			{Kind: lexer.EOF, Start: position, End: position},
		}

		first := New(tokens)
		second := New(tokens)
		firstGraph := first.tokens[0].Value.(*lexer.BinaryObjectSequence)
		firstRepeatedGraph := first.tokens[1].Value.(*lexer.BinaryObjectSequence)
		secondGraph := second.tokens[0].Value.(*lexer.BinaryObjectSequence)
		secondRepeatedGraph := second.tokens[1].Value.(*lexer.BinaryObjectSequence)
		if firstGraph != firstRepeatedGraph || secondGraph != secondRepeatedGraph {
			t.Fatal("repeated roots lost shared sequence identity within a Parser snapshot")
		}
		if firstGraph == sequence || secondGraph == sequence || firstGraph == secondGraph {
			t.Fatal("Parser snapshots alias caller data or each other")
		}

		firstProgram, firstErr := first.Parse()
		if firstErr != nil || firstProgram == nil || len(firstProgram.Nodes) != 2 {
			t.Fatalf("first Parse() = (%#v, %v), want two BOS roots", firstProgram, firstErr)
		}
		for i, root := range firstProgram.Nodes {
			if root.Token.Value.(*lexer.BinaryObjectSequence) != firstGraph ||
				len(root.Children) != 1 || len(root.Children[0].Children) != 1 ||
				root.Children[0].Children[0].Token.Value != value {
				t.Fatalf("first root %d = %#v, want original shared graph value %d", i, root, value)
			}
		}

		// Mutate the first Parser's private snapshot after it has parsed. Neither
		// another existing Parser nor a later Parser may observe this mutation.
		firstGraph.Objects[1].Value = int64(900 + byteAt(2))
		firstGraph.Tag++
		secondProgram, secondErr := second.Parse()
		if secondErr != nil || secondProgram == nil || len(secondProgram.Nodes) != 2 {
			t.Fatalf("second Parse() = (%#v, %v), want two isolated BOS roots", secondProgram, secondErr)
		}
		for i, root := range secondProgram.Nodes {
			if root.Token.Value.(*lexer.BinaryObjectSequence) != secondGraph ||
				len(root.Children) != 1 || len(root.Children[0].Children) != 1 ||
				root.Children[0].Children[0].Token.Value != value {
				t.Fatalf("second root %d = %#v, want unmodified value %d", i, root, value)
			}
		}
		fresh := New(tokens)
		freshGraph := fresh.tokens[0].Value.(*lexer.BinaryObjectSequence)
		if freshGraph == firstGraph || freshGraph == secondGraph {
			t.Fatal("fresh Parser reused another Parser's snapshot")
		}
		freshProgram, freshErr := fresh.Parse()
		if freshErr != nil || freshProgram == nil || len(freshProgram.Nodes) != 2 {
			t.Fatalf("fresh Parse() = (%#v, %v), want two roots", freshProgram, freshErr)
		}
		for i, root := range freshProgram.Nodes {
			if root.Token.Value.(*lexer.BinaryObjectSequence) != freshGraph ||
				len(root.Children) != 1 || len(root.Children[0].Children) != 1 ||
				root.Children[0].Children[0].Token.Value != value {
				t.Fatalf("fresh root %d = %#v, want source value %d", i, root, value)
			}
		}
		if sequence.Tag != uint32(byteAt(1)) || sequence.Objects[1].Value != value {
			t.Fatal("parsing or mutating a Parser snapshot changed caller-owned BOS data")
		}

		// A malformed source graph must fail atomically in each independent
		// Parser; one cached failure must not poison a newly constructed Parser.
		malformed := &lexer.BinaryObjectSequence{
			TopLevelCount: 2,
			Objects: []lexer.BinaryObject{
				{Type: 1, Value: value},
				{Type: 4, Value: "invalid boolean payload"},
			},
		}
		badTokens := []lexer.Token{
			{Kind: lexer.BinaryObjectSequence, Value: malformed, Start: position, End: position},
			{Kind: lexer.EOF, Start: position, End: position},
		}
		badFirst := New(badTokens)
		badSecond := New(badTokens)
		partial, badErr := badFirst.Parse()
		if partial != nil || badErr == nil || badFirst.pos != 0 || badFirst.depth != 0 {
			t.Fatalf("malformed first Parse() = (%#v, %v), state %d/%d; want atomic failure",
				partial, badErr, badFirst.pos, badFirst.depth)
		}
		repeated, repeatedErr := badFirst.Parse()
		if repeated != nil || repeatedErr != badErr {
			t.Fatalf("repeated malformed Parse() = (%#v, %v), want cached error %v",
				repeated, repeatedErr, badErr)
		}
		other, otherErr := badSecond.Parse()
		if other != nil || otherErr == nil || badSecond.pos != 0 || badSecond.depth != 0 {
			t.Fatalf("independent malformed Parse() = (%#v, %v), state %d/%d; want isolated atomic failure",
				other, otherErr, badSecond.pos, badSecond.depth)
		}
	})
}


// FuzzParserBOSGraphCloneRootPermutationInvariance checks that graph cloning
// preserves one cyclic alias topology regardless of token-root discovery order.
func FuzzParserBOSGraphCloneRootPermutationInvariance(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{0, 1, 2, 3, 4},
		{4, 3, 2, 1, 0},
		{1, 4, 0, 3, 2},
		{255, 0, 255, 1, 128},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 32 {
			input = input[:32]
		}
		first := &lexer.BinaryObjectSequence{TokenType: 128, Tag: 51, Objects: make([]lexer.BinaryObject, 1)}
		second := &lexer.BinaryObjectSequence{TokenType: 129, Tag: 52, Objects: make([]lexer.BinaryObject, 1)}
		third := &lexer.BinaryObjectSequence{TokenType: 130, Tag: 53, Objects: make([]lexer.BinaryObject, 1)}
		shared := []any{first, second}
		nested := []any{shared, third}
		thirdPayload := []any{first, nested}
		first.Objects[0] = lexer.BinaryObject{Type: 1, Value: nested}
		second.Objects[0] = lexer.BinaryObject{Type: 1, Value: shared}
		third.Objects[0] = lexer.BinaryObject{Type: 1, Value: thirdPayload}

		roots := []lexer.Token{
			{Kind: lexer.Null, Value: shared},
			{Kind: lexer.Boolean, Value: first},
			{Kind: lexer.Integer, Value: second},
			{Kind: lexer.Real, Value: third},
			{Kind: lexer.String, Value: nested},
		}
		permutation := []int{0, 1, 2, 3, 4}
		for i, b := range input {
			left := len(permutation) - 1 - (i % len(permutation))
			right := int(b) % len(permutation)
			permutation[left], permutation[right] = permutation[right], permutation[left]
		}
		tokens := make([]lexer.Token, len(roots))
		for i, index := range permutation {
			tokens[i] = roots[index]
		}

		snapshot := New(tokens)
		byKind := make(map[lexer.Kind]any, len(snapshot.tokens))
		for _, token := range snapshot.tokens {
			byKind[token.Kind] = token.Value
		}
		clonedShared, ok := byKind[lexer.Null].([]any)
		if !ok || len(clonedShared) != 2 {
			t.Fatalf("shared clone = %#v, want two-element []any", byKind[lexer.Null])
		}
		cloneFirst, ok := byKind[lexer.Boolean].(*lexer.BinaryObjectSequence)
		if !ok || cloneFirst == nil {
			t.Fatalf("first clone = %#v, want BOS", byKind[lexer.Boolean])
		}
		cloneSecond, ok := byKind[lexer.Integer].(*lexer.BinaryObjectSequence)
		if !ok || cloneSecond == nil {
			t.Fatalf("second clone = %#v, want BOS", byKind[lexer.Integer])
		}
		cloneThird, ok := byKind[lexer.Real].(*lexer.BinaryObjectSequence)
		if !ok || cloneThird == nil {
			t.Fatalf("third clone = %#v, want BOS", byKind[lexer.Real])
		}
		clonedNested, ok := byKind[lexer.String].([]any)
		if !ok || len(clonedNested) != 2 {
			t.Fatalf("nested clone = %#v, want two-element []any", byKind[lexer.String])
		}
		clonedInner, ok := clonedNested[0].([]any)
		if !ok || len(clonedInner) != 2 {
			t.Fatalf("nested shared edge = %#v, want two-element shared slice", clonedNested[0])
		}
		if clonedShared[0] != cloneFirst || clonedShared[1] != cloneSecond ||
			clonedNested[1] != cloneThird || clonedInner[0] != cloneFirst ||
			clonedInner[1] != cloneSecond {
			t.Fatal("root permutation changed sequence identities or shared-slice edges")
		}
		firstEdge, ok := cloneFirst.Objects[0].Value.([]any)
		if !ok || reflect.ValueOf(firstEdge).Pointer() != reflect.ValueOf(clonedNested).Pointer() {
			t.Fatal("first BOS edge does not point to the shared nested clone")
		}
		secondEdge, ok := cloneSecond.Objects[0].Value.([]any)
		if !ok || reflect.ValueOf(secondEdge).Pointer() != reflect.ValueOf(clonedShared).Pointer() {
			t.Fatal("second BOS edge does not point to the shared clone")
		}
		thirdEdge, ok := cloneThird.Objects[0].Value.([]any)
		if !ok || len(thirdEdge) != 2 || thirdEdge[0] != cloneFirst ||
			reflect.ValueOf(thirdEdge[1]).Pointer() != reflect.ValueOf(clonedNested).Pointer() {
			t.Fatal("third BOS cross-cycle edges changed with root order")
		}
		if cloneFirst == first || cloneSecond == second || cloneThird == third ||
			reflect.ValueOf(clonedShared).Pointer() == reflect.ValueOf(shared).Pointer() ||
			reflect.ValueOf(clonedNested).Pointer() == reflect.ValueOf(nested).Pointer() {
			t.Fatal("snapshot retained caller-owned graph nodes or slice storage")
		}

		other := New(tokens)
		otherByKind := make(map[lexer.Kind]any, len(other.tokens))
		for _, token := range other.tokens {
			otherByKind[token.Kind] = token.Value
		}
		otherShared := otherByKind[lexer.Null].([]any)
		otherFirst := otherByKind[lexer.Boolean].(*lexer.BinaryObjectSequence)
		if otherShared[0] != otherFirst || otherFirst == cloneFirst {
			t.Fatal("independent Parser did not preserve its own detached graph topology")
		}

		// The same []any alias is reachable through the nested root and BOS
		// object table. Mutation must propagate within this snapshot only.
		clonedInner[0] = nil
		if clonedShared[0] != nil || secondEdge[0] != nil ||
			firstEdge[0].([]any)[0] != nil {
			t.Fatal("mutation through one shared-slice edge was not visible through aliases")
		}
		if shared[0] != first || otherShared[0] != otherFirst {
			t.Fatal("snapshot mutation leaked into source graph or another Parser")
		}
	})
}


// FuzzParserOverlappingBOSObjectViewsPreserveCrossCycles checks partially
// overlapping object-table views that contain cross-sequence cycles and
// aliased []any/byte payloads, independent of token discovery order.
func FuzzParserOverlappingBOSObjectViewsPreserveCrossCycles(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{0},
		{1, 2, 3, 4},
		{4, 3, 2, 1},
		{255, 0, 128, 64, 32},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 24 {
			input = input[:24]
		}
		byteAt := func(i int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[i%len(input)]
		}
		// Both views overlap at backing indexes 2 and 3. Their capacities
		// extend through the same backing array, exposing its capacity tail.
		backing := make([]lexer.BinaryObject, 6)
		first := &lexer.BinaryObjectSequence{TokenType: 128, Tag: uint32(byteAt(0)), Objects: backing[0:4:6]}
		second := &lexer.BinaryObjectSequence{TokenType: 129, Tag: uint32(byteAt(1)), Objects: backing[2:5:6]}
		payload := []byte{byteAt(2), byteAt(3), byteAt(4), byteAt(5), byteAt(6), byteAt(7), byteAt(8), byteAt(9)}
		byteViewA := payload[0:5:8]
		byteViewB := payload[2:7:8]
		sharedAny := []any{first, second, byteViewA}
		backing[0] = lexer.BinaryObject{Type: 1, Value: second}
		backing[1] = lexer.BinaryObject{Type: 1, Value: sharedAny}
		backing[2] = lexer.BinaryObject{Type: 1, Value: byteViewA}
		backing[3] = lexer.BinaryObject{Type: 1, Value: byteViewB}
		backing[4] = lexer.BinaryObject{Type: 1, Value: first}
		backing[5] = lexer.BinaryObject{Type: 1, Value: sharedAny}

		roots := []lexer.Token{
			{Kind: lexer.Null, Value: first},
			{Kind: lexer.Boolean, Value: second},
		}
		tokens := make([]lexer.Token, len(roots))
		if byteAt(10)&1 == 0 {
			tokens[0], tokens[1] = roots[0], roots[1]
		} else {
			tokens[0], tokens[1] = roots[1], roots[0]
		}

		verify := func(label string, parser *Parser) (*lexer.BinaryObjectSequence, *lexer.BinaryObjectSequence, []any, []byte, []byte) {
			t.Helper()
			var cloneFirst, cloneSecond *lexer.BinaryObjectSequence
			for _, token := range parser.tokens {
				switch token.Kind {
				case lexer.Null:
					cloneFirst, _ = token.Value.(*lexer.BinaryObjectSequence)
				case lexer.Boolean:
					cloneSecond, _ = token.Value.(*lexer.BinaryObjectSequence)
				}
			}
			if cloneFirst == nil || cloneSecond == nil {
				t.Fatalf("%s: missing cloned BOS roots", label)
			}
			if cloneFirst == first || cloneSecond == second || cloneFirst == cloneSecond {
				t.Fatalf("%s: clone roots alias source or each other", label)
			}
			if len(cloneFirst.Objects) != 4 || cap(cloneFirst.Objects) != 6 ||
				len(cloneSecond.Objects) != 3 || cap(cloneSecond.Objects) != 4 {
				t.Fatalf("%s: cloned view shapes = %d/%d and %d/%d, want 4/6 and 3/4",
					label, len(cloneFirst.Objects), cap(cloneFirst.Objects),
					len(cloneSecond.Objects), cap(cloneSecond.Objects))
			}
			if &cloneFirst.Objects[2] != &cloneSecond.Objects[0] ||
				&cloneFirst.Objects[3] != &cloneSecond.Objects[1] {
				t.Fatalf("%s: overlapping object-table views lost shared backing identity", label)
			}
			if cloneFirst.Objects[0].Value != cloneSecond ||
				cloneSecond.Objects[2].Value != cloneFirst {
				t.Fatalf("%s: cross-sequence cycle edges were not preserved", label)
			}
			anyFromFirst, ok := cloneFirst.Objects[1].Value.([]any)
			if !ok || len(anyFromFirst) != 3 ||
				anyFromFirst[0] != cloneFirst || anyFromFirst[1] != cloneSecond {
				t.Fatalf("%s: shared []any graph = %#v", label, cloneFirst.Objects[1].Value)
			}
			anyFromCapacityTail := cloneSecond.Objects[:cap(cloneSecond.Objects)][3].Value
			anyFromTail, ok := anyFromCapacityTail.([]any)
			if !ok || len(anyFromTail) != 3 ||
				reflect.ValueOf(anyFromTail).Pointer() != reflect.ValueOf(anyFromFirst).Pointer() {
				t.Fatalf("%s: capacity-tail []any alias was not preserved", label)
			}
			clonedByteA, okA := cloneFirst.Objects[2].Value.([]byte)
			clonedByteB, okB := cloneFirst.Objects[3].Value.([]byte)
			if !okA || !okB || len(clonedByteA) != 5 || len(clonedByteB) != 5 ||
				cap(clonedByteA) != 8 || cap(clonedByteB) != 6 ||
				clonedByteA[2] != clonedByteB[0] {
				t.Fatalf("%s: overlapping byte views = %#v / %#v", label, clonedByteA, clonedByteB)
			}
			if clonedByteA[0] != payload[0] || clonedByteB[0] != payload[2] {
				t.Fatalf("%s: byte payload contents changed during clone", label)
			}
			return cloneFirst, cloneSecond, anyFromFirst, clonedByteA, clonedByteB
		}

		firstParser := New(tokens)
		cloneA, cloneB, clonedAny, cloneBytesA, cloneBytesB := verify("first snapshot", firstParser)
		secondParser := New(tokens)
		otherA, otherB, otherAny, otherBytesA, otherBytesB := verify("second snapshot", secondParser)
		if cloneA == otherA || cloneB == otherB ||
			reflect.ValueOf(clonedAny).Pointer() == reflect.ValueOf(otherAny).Pointer() ||
			reflect.ValueOf(cloneBytesA).Pointer() == reflect.ValueOf(otherBytesA).Pointer() {
			t.Fatal("separate Parser instances share cloned storage")
		}

		cloneBytesA[2] ^= 0xff
		if cloneBytesB[0] != cloneBytesA[2] {
			t.Fatal("overlapping byte view mutation did not propagate within snapshot")
		}
		if otherBytesA[2] != payload[2] || otherBytesB[0] != payload[2] ||
			byteViewA[2] != payload[2] {
			t.Fatal("byte view mutation leaked to source or another Parser")
		}
		cloneA.Objects[2].Value = "snapshot-local"
		if cloneB.Objects[0].Value != "snapshot-local" ||
			otherA.Objects[2].Value == "snapshot-local" ||
			backing[2].Value == "snapshot-local" {
			t.Fatal("overlapping object-table mutation did not remain snapshot-local")
		}
		clonedAny[0] = nil
		if otherAny[0] != otherA || sharedAny[0] != first {
			t.Fatal("shared []any mutation leaked across graph snapshots")
		}
	})
}


// FuzzParserZeroLengthBOSViewBridgesTransitiveCycle verifies that a
// zero-length BOS object-table view with spare capacity can connect two
// otherwise disjoint views into one transitive cloned region.
func FuzzParserZeroLengthBOSViewBridgesTransitiveCycle(f *testing.F) {
	for i := byte(0); i < 6; i++ {
		f.Add([]byte{i, i + 1, i + 2, i + 3, i + 4, i + 5})
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 24 {
			input = input[:24]
		}
		byteAt := func(i int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[i%len(input)]
		}

		backing := make([]lexer.BinaryObject, 6)
		a := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: backing[0:1:3]}
		bridge := &lexer.BinaryObjectSequence{TopLevelCount: 0, Objects: backing[2:2:5]}
		c := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: backing[4:5:6]}
		payload := []byte{byteAt(0), byteAt(1), byteAt(2), byteAt(3), byteAt(4), byteAt(5)}
		byteA := payload[0:3:6]
		byteB := payload[2:5:6]
		shared := []any{a, bridge, c, byteA}

		// A covers [0,3), bridge covers [2,5), and C covers [4,6).
		// The empty middle view is the only link between A and C.
		backing[0] = lexer.BinaryObject{Type: 1, Value: bridge}
		backing[1] = lexer.BinaryObject{Type: 1, Value: int64(byteAt(6))}
		backing[2] = lexer.BinaryObject{Type: 1, Value: c}
		backing[3] = lexer.BinaryObject{Type: 5, Value: shared}
		backing[4] = lexer.BinaryObject{Type: 1, Value: a}
		backing[5] = lexer.BinaryObject{Type: 5, Value: byteB}

		roots := []lexer.Token{
			{Kind: lexer.Null, Value: a},
			{Kind: lexer.Boolean, Value: bridge},
			{Kind: lexer.Integer, Value: c},
		}
		permutations := [6][3]int{
			{0, 1, 2}, {0, 2, 1}, {1, 0, 2},
			{1, 2, 0}, {2, 0, 1}, {2, 1, 0},
		}
		order := permutations[int(byteAt(7))%len(permutations)]
		tokens := []lexer.Token{roots[order[0]], roots[order[1]], roots[order[2]]}

		type snapshot struct {
			a, bridge, c *lexer.BinaryObjectSequence
			shared       []any
			byteA, byteB []byte
		}
		verify := func(label string, p *Parser) snapshot {
			t.Helper()
			var got snapshot
			for _, token := range p.tokens {
				switch token.Kind {
				case lexer.Null:
					got.a, _ = token.Value.(*lexer.BinaryObjectSequence)
				case lexer.Boolean:
					got.bridge, _ = token.Value.(*lexer.BinaryObjectSequence)
				case lexer.Integer:
					got.c, _ = token.Value.(*lexer.BinaryObjectSequence)
				}
			}
			if got.a == nil || got.bridge == nil || got.c == nil {
				t.Fatalf("%s: missing one of the cloned BOS roots", label)
			}
			if got.a == a || got.bridge == bridge || got.c == c {
				t.Fatalf("%s: cloned BOS root aliases caller-owned sequence", label)
			}
			if len(got.bridge.Objects) != 0 || cap(got.bridge.Objects) != 3 {
				t.Fatalf("%s: bridge len/cap = %d/%d, want 0/3",
					label, len(got.bridge.Objects), cap(got.bridge.Objects))
			}
			fullA := got.a.Objects[:cap(got.a.Objects)]
			fullBridge := got.bridge.Objects[:cap(got.bridge.Objects)]
			fullC := got.c.Objects[:cap(got.c.Objects)]
			if len(fullA) != 3 || len(fullBridge) != 3 || len(fullC) != 2 {
				t.Fatalf("%s: unexpected capacity-tail lengths %d/%d/%d",
					label, len(fullA), len(fullBridge), len(fullC))
			}
			if &fullA[2] != &fullBridge[0] || &fullBridge[2] != &fullC[0] {
				t.Fatalf("%s: zero-length bridge did not preserve transitive shared backing", label)
			}
			if fullA[0].Value != got.bridge ||
				fullBridge[0].Value != got.c ||
				fullC[0].Value != got.a {
				t.Fatalf("%s: A→bridge→C→A cycle was not preserved", label)
			}
			var ok bool
			got.shared, ok = fullBridge[1].Value.([]any)
			if !ok || len(got.shared) != 4 ||
				got.shared[0] != got.a || got.shared[1] != got.bridge ||
				got.shared[2] != got.c {
				t.Fatalf("%s: shared payload graph = %#v", label, fullBridge[1].Value)
			}
			got.byteA, ok = got.shared[3].([]byte)
			if !ok || len(got.byteA) != 3 || cap(got.byteA) != 6 {
				t.Fatalf("%s: first byte view = %#v", label, got.shared[3])
			}
			got.byteB, ok = fullC[1].Value.([]byte)
			if !ok || len(got.byteB) != 3 || cap(got.byteB) != 4 ||
				&got.byteA[2] != &got.byteB[0] {
				t.Fatalf("%s: overlapping byte views lost their shared region", label)
			}
			if got.byteA[0] != payload[0] || got.byteB[0] != payload[2] {
				t.Fatalf("%s: byte payload contents changed", label)
			}
			return got
		}

		first := verify("first Parser", New(tokens))
		second := verify("second Parser", New(tokens))
		if first.a == second.a || first.bridge == second.bridge || first.c == second.c ||
			&first.bridge.Objects[:cap(first.bridge.Objects)][0] ==
				&second.bridge.Objects[:cap(second.bridge.Objects)][0] ||
			reflect.ValueOf(first.shared).Pointer() == reflect.ValueOf(second.shared).Pointer() ||
			&first.byteA[0] == &second.byteA[0] {
			t.Fatal("separate Parser snapshots share cloned graph storage")
		}

		firstBridge := first.bridge.Objects[:cap(first.bridge.Objects)]
		firstA := first.a.Objects[:cap(first.a.Objects)]
		firstC := first.c.Objects[:cap(first.c.Objects)]
		firstBridge[0] = lexer.BinaryObject{Type: 9, Value: "bridge-to-A"}
		if firstA[2].Value != "bridge-to-A" {
			t.Fatal("mutation through empty bridge did not reach the left view")
		}
		firstBridge[2] = lexer.BinaryObject{Type: 8, Value: "bridge-to-C"}
		if firstC[0].Value != "bridge-to-C" {
			t.Fatal("mutation through empty bridge did not reach the right view")
		}
		if backing[2].Value != c || backing[4].Value != a ||
			second.bridge.Objects[:cap(second.bridge.Objects)][0].Value != second.c ||
			second.bridge.Objects[:cap(second.bridge.Objects)][2].Value != second.a {
			t.Fatal("bridge mutation leaked to source or another Parser")
		}

		first.byteA[2] ^= 0xff
		if first.byteB[0] != first.byteA[2] || second.byteA[2] != payload[2] ||
			payload[2] != byteB[0] {
			t.Fatal("overlapping byte mutation leaked across snapshots or lost aliasing")
		}
		first.shared[0] = nil
		if second.shared[0] != second.a || shared[0] != a {
			t.Fatal("shared []any mutation leaked across snapshots")
		}
	})
}


// FuzzParserMultipleZeroLengthBOSViewsBridgeTransitiveChain verifies that
// consecutive empty BOS views with spare capacity participate in transitive
// overlap discovery regardless of token-root order.
func FuzzParserMultipleZeroLengthBOSViewsBridgeTransitiveChain(f *testing.F) {
	for i := byte(0); i < 24; i++ {
		f.Add([]byte{i, i + 1, i + 2})
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 24 {
			input = input[:24]
		}
		byteAt := func(i int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[i%len(input)]
		}

		backing := make([]lexer.BinaryObject, 5)
		a := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: backing[0:1:3]}
		bridge1 := &lexer.BinaryObjectSequence{TopLevelCount: 0, Objects: backing[2:2:4]}
		bridge2 := &lexer.BinaryObjectSequence{TopLevelCount: 0, Objects: backing[3:3:5]}
		c := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: backing[4:5:5]}
		backing[0] = lexer.BinaryObject{Type: 1, Value: bridge1}
		backing[1] = lexer.BinaryObject{Type: 1, Value: int64(byteAt(1))}
		backing[2] = lexer.BinaryObject{Type: 1, Value: bridge2}
		backing[3] = lexer.BinaryObject{Type: 1, Value: c}
		backing[4] = lexer.BinaryObject{Type: 1, Value: a}

		roots := []lexer.Token{
			{Kind: lexer.Null, Value: a},
			{Kind: lexer.Boolean, Value: bridge1},
			{Kind: lexer.Integer, Value: bridge2},
			{Kind: lexer.Real, Value: c},
		}
		permutations := [24][4]int{
			{0, 1, 2, 3}, {0, 1, 3, 2}, {0, 2, 1, 3}, {0, 2, 3, 1},
			{0, 3, 1, 2}, {0, 3, 2, 1}, {1, 0, 2, 3}, {1, 0, 3, 2},
			{1, 2, 0, 3}, {1, 2, 3, 0}, {1, 3, 0, 2}, {1, 3, 2, 0},
			{2, 0, 1, 3}, {2, 0, 3, 1}, {2, 1, 0, 3}, {2, 1, 3, 0},
			{2, 3, 0, 1}, {2, 3, 1, 0}, {3, 0, 1, 2}, {3, 0, 2, 1},
			{3, 1, 0, 2}, {3, 1, 2, 0}, {3, 2, 0, 1}, {3, 2, 1, 0},
		}
		order := permutations[int(byteAt(0))%len(permutations)]
		tokens := make([]lexer.Token, len(roots))
		for i, rootIndex := range order {
			tokens[i] = roots[rootIndex]
		}

		type snapshot struct {
			a, bridge1, bridge2, c *lexer.BinaryObjectSequence
		}
		verify := func(label string, p *Parser) snapshot {
			t.Helper()
			var got snapshot
			for _, token := range p.tokens {
				switch token.Kind {
				case lexer.Null:
					got.a, _ = token.Value.(*lexer.BinaryObjectSequence)
				case lexer.Boolean:
					got.bridge1, _ = token.Value.(*lexer.BinaryObjectSequence)
				case lexer.Integer:
					got.bridge2, _ = token.Value.(*lexer.BinaryObjectSequence)
				case lexer.Real:
					got.c, _ = token.Value.(*lexer.BinaryObjectSequence)
				}
			}
			if got.a == nil || got.bridge1 == nil || got.bridge2 == nil || got.c == nil {
				t.Fatalf("%s: missing cloned BOS root", label)
			}
			if got.a == a || got.bridge1 == bridge1 || got.bridge2 == bridge2 || got.c == c {
				t.Fatalf("%s: cloned BOS root aliases caller-owned sequence", label)
			}
			if len(got.a.Objects) != 1 || cap(got.a.Objects) != 3 ||
				len(got.bridge1.Objects) != 0 || cap(got.bridge1.Objects) != 2 ||
				len(got.bridge2.Objects) != 0 || cap(got.bridge2.Objects) != 2 ||
				len(got.c.Objects) != 1 || cap(got.c.Objects) != 1 {
				t.Fatalf("%s: view headers = A %d/%d, bridge1 %d/%d, bridge2 %d/%d, C %d/%d",
					label,
					len(got.a.Objects), cap(got.a.Objects),
					len(got.bridge1.Objects), cap(got.bridge1.Objects),
					len(got.bridge2.Objects), cap(got.bridge2.Objects),
					len(got.c.Objects), cap(got.c.Objects))
			}

			fullA := got.a.Objects[:cap(got.a.Objects)]
			fullBridge1 := got.bridge1.Objects[:cap(got.bridge1.Objects)]
			fullBridge2 := got.bridge2.Objects[:cap(got.bridge2.Objects)]
			fullC := got.c.Objects[:cap(got.c.Objects)]
			if &fullA[2] != &fullBridge1[0] ||
				&fullBridge1[1] != &fullBridge2[0] ||
				&fullBridge2[1] != &fullC[0] {
				t.Fatalf("%s: consecutive empty views did not preserve the transitive backing chain", label)
			}
			if fullA[0].Value != got.bridge1 ||
				fullBridge1[0].Value != got.bridge2 ||
				fullBridge2[0].Value != got.c ||
				fullC[0].Value != got.a {
				t.Fatalf("%s: A→bridge1→bridge2→C→A cycle was not preserved", label)
			}
			if fullA[1].Value != int64(byteAt(1)) {
				t.Fatalf("%s: middle backing record = %#v, want %d", label, fullA[1].Value, byteAt(1))
			}
			return got
		}

		first := verify("first Parser", New(tokens))
		second := verify("second Parser", New(tokens))
		if first.a == second.a || first.bridge1 == second.bridge1 ||
			first.bridge2 == second.bridge2 || first.c == second.c ||
			&first.bridge1.Objects[:cap(first.bridge1.Objects)][0] ==
				&second.bridge1.Objects[:cap(second.bridge1.Objects)][0] {
			t.Fatal("independent Parser snapshots share cloned BOS storage")
		}

		firstBridge1 := first.bridge1.Objects[:cap(first.bridge1.Objects)]
		firstBridge2 := first.bridge2.Objects[:cap(first.bridge2.Objects)]
		secondBridge2 := second.bridge2.Objects[:cap(second.bridge2.Objects)]
		firstBridge1[1].Type = 77
		if firstBridge2[0].Type != 77 {
			t.Fatal("mutation through first empty view was not visible through second empty view")
		}
		if secondBridge2[0].Type == 77 || backing[3].Type == 77 {
			t.Fatal("overlap-chain mutation leaked to another Parser or caller storage")
		}
	})
}


// FuzzParserSameStartBOSViewsPreserveEmptyHeadersAndAliases verifies that
// same-start object-table views with different capacities, including empty
// views, retain their headers and shared backing regardless of root order.
func FuzzParserSameStartBOSViewsPreserveEmptyHeadersAndAliases(f *testing.F) {
	for i := byte(0); i < 24; i++ {
		f.Add([]byte{i, i + 1})
	}
	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 32 {
			input = input[:32]
		}
		byteAt := func(i int) byte {
			if len(input) == 0 {
				return 0
			}
			return input[i%len(input)]
		}

		backing := make([]lexer.BinaryObject, 4)
		root := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: backing[0:1:4]}
		wideEmpty := &lexer.BinaryObjectSequence{TopLevelCount: 0, Objects: backing[1:1:4]}
		narrowEmpty := &lexer.BinaryObjectSequence{TopLevelCount: 0, Objects: backing[1:1:3]}
		populated := &lexer.BinaryObjectSequence{TopLevelCount: 1, Objects: backing[1:2:4]}
		backing[0] = lexer.BinaryObject{Type: 1, Value: wideEmpty}
		backing[1] = lexer.BinaryObject{Type: 1, Value: narrowEmpty}
		backing[2] = lexer.BinaryObject{Type: 1, Value: populated}
		backing[3] = lexer.BinaryObject{Type: 1, Value: root}

		roots := []lexer.Token{
			{Kind: lexer.Null, Value: root},
			{Kind: lexer.Boolean, Value: wideEmpty},
			{Kind: lexer.Integer, Value: narrowEmpty},
			{Kind: lexer.Real, Value: populated},
		}
		permutations := [24][4]int{
			{0, 1, 2, 3}, {0, 1, 3, 2}, {0, 2, 1, 3}, {0, 2, 3, 1},
			{0, 3, 1, 2}, {0, 3, 2, 1}, {1, 0, 2, 3}, {1, 0, 3, 2},
			{1, 2, 0, 3}, {1, 2, 3, 0}, {1, 3, 0, 2}, {1, 3, 2, 0},
			{2, 0, 1, 3}, {2, 0, 3, 1}, {2, 1, 0, 3}, {2, 1, 3, 0},
			{2, 3, 0, 1}, {2, 3, 1, 0}, {3, 0, 1, 2}, {3, 0, 2, 1},
			{3, 1, 0, 2}, {3, 1, 2, 0}, {3, 2, 0, 1}, {3, 2, 1, 0},
		}
		order := permutations[int(byteAt(3))%len(permutations)]
		tokens := make([]lexer.Token, len(roots))
		for i, rootIndex := range order {
			tokens[i] = roots[rootIndex]
		}

		type snapshot struct {
			root, wideEmpty, narrowEmpty, populated *lexer.BinaryObjectSequence
		}
		verify := func(label string, p *Parser) snapshot {
			t.Helper()
			var got snapshot
			for _, token := range p.tokens {
				switch token.Kind {
				case lexer.Null:
					got.root, _ = token.Value.(*lexer.BinaryObjectSequence)
				case lexer.Boolean:
					got.wideEmpty, _ = token.Value.(*lexer.BinaryObjectSequence)
				case lexer.Integer:
					got.narrowEmpty, _ = token.Value.(*lexer.BinaryObjectSequence)
				case lexer.Real:
					got.populated, _ = token.Value.(*lexer.BinaryObjectSequence)
				}
			}
			if got.root == nil || got.wideEmpty == nil || got.narrowEmpty == nil || got.populated == nil {
				t.Fatalf("%s: missing cloned BOS root", label)
			}
			if got.root == root || got.wideEmpty == wideEmpty ||
				got.narrowEmpty == narrowEmpty || got.populated == populated {
				t.Fatalf("%s: cloned BOS root aliases caller-owned sequence", label)
			}
			if len(got.root.Objects) != 1 || cap(got.root.Objects) != 4 ||
				len(got.wideEmpty.Objects) != 0 || cap(got.wideEmpty.Objects) != 3 ||
				len(got.narrowEmpty.Objects) != 0 || cap(got.narrowEmpty.Objects) != 2 ||
				len(got.populated.Objects) != 1 || cap(got.populated.Objects) != 3 {
				t.Fatalf("%s: view headers root=%d/%d wide=%d/%d narrow=%d/%d populated=%d/%d",
					label,
					len(got.root.Objects), cap(got.root.Objects),
					len(got.wideEmpty.Objects), cap(got.wideEmpty.Objects),
					len(got.narrowEmpty.Objects), cap(got.narrowEmpty.Objects),
					len(got.populated.Objects), cap(got.populated.Objects))
			}

			fullRoot := got.root.Objects[:cap(got.root.Objects)]
			fullWide := got.wideEmpty.Objects[:cap(got.wideEmpty.Objects)]
			fullNarrow := got.narrowEmpty.Objects[:cap(got.narrowEmpty.Objects)]
			fullPopulated := got.populated.Objects[:cap(got.populated.Objects)]
			if &fullRoot[1] != &fullWide[0] ||
				&fullWide[0] != &fullNarrow[0] ||
				&fullNarrow[0] != &fullPopulated[0] ||
				&fullWide[2] != &fullPopulated[2] {
				t.Fatalf("%s: same-start views lost shared backing slots", label)
			}
			if fullRoot[0].Value != got.wideEmpty ||
				fullWide[0].Value != got.narrowEmpty ||
				fullNarrow[1].Value != got.populated ||
				fullPopulated[2].Value != got.root {
				t.Fatalf("%s: shared BOS cycle topology was not preserved", label)
			}
			return got
		}

		first := verify("first Parser", New(tokens))
		second := verify("second Parser", New(tokens))
		if first.root == second.root || first.wideEmpty == second.wideEmpty ||
			first.narrowEmpty == second.narrowEmpty || first.populated == second.populated ||
			&first.wideEmpty.Objects[:cap(first.wideEmpty.Objects)][0] ==
				&second.wideEmpty.Objects[:cap(second.wideEmpty.Objects)][0] {
			t.Fatal("independent Parser snapshots share cloned BOS graph storage")
		}

		firstWide := first.wideEmpty.Objects[:cap(first.wideEmpty.Objects)]
		firstNarrow := first.narrowEmpty.Objects[:cap(first.narrowEmpty.Objects)]
		firstPopulated := first.populated.Objects[:cap(first.populated.Objects)]
		secondWide := second.wideEmpty.Objects[:cap(second.wideEmpty.Objects)]
		firstWide[1].Type = 91
		if firstNarrow[1].Type != 91 || firstPopulated[1].Type != 91 {
			t.Fatal("mutation through same-start wide view was not visible through sibling views")
		}
		if secondWide[1].Type == 91 || backing[2].Type == 91 {
			t.Fatal("same-start view mutation leaked to another Parser or caller storage")
		}
	})
}


// TestCloneTokenValuePreservesCrossTypeAnyBOSCycles verifies that a BOS
// object can point back into its owning []any graph while overlapping []any
// views retain their shared detached backing array.
func TestCloneTokenValuePreservesCrossTypeAnyBOSCycles(t *testing.T) {
	rootBacking := make([]any, 4)
	root := rootBacking[:2:4]
	sequence := &lexer.BinaryObjectSequence{
		TokenType:      129,
		TopLevelCount:  1,
		Objects:        make([]lexer.BinaryObject, 1, 2),
	}
	root[0] = sequence
	alias := rootBacking[0:2:4]
	root[1] = alias
	sequence.Objects[0].Value = root

	first := cloneTokenValue(root).([]any)
	second := cloneTokenValue(root).([]any)
	firstSequence, ok := first[0].(*lexer.BinaryObjectSequence)
	if !ok || firstSequence == sequence {
		t.Fatalf("first cloned sequence = %#v; want detached BOS sequence", first[0])
	}
	secondSequence, ok := second[0].(*lexer.BinaryObjectSequence)
	if !ok || secondSequence == sequence {
		t.Fatalf("second cloned sequence = %#v; want detached BOS sequence", second[0])
	}
	if firstSequence == secondSequence {
		t.Fatal("independent clone calls share BOS sequence identity")
	}
	if len(first) != 2 || cap(first) != 4 {
		t.Fatalf("first root header = len %d cap %d, want 2/4", len(first), cap(first))
	}
	firstAlias, ok := first[1].([]any)
	if !ok {
		t.Fatalf("first alias type = %T, want []any", first[1])
	}
	secondAlias, ok := second[1].([]any)
	if !ok {
		t.Fatalf("second alias type = %T, want []any", second[1])
	}
	if len(firstAlias) != 2 || cap(firstAlias) != 4 ||
		len(secondAlias) != 2 || cap(secondAlias) != 4 {
		t.Fatalf("alias headers first=%d/%d second=%d/%d; want 2/4",
			len(firstAlias), cap(firstAlias), len(secondAlias), cap(secondAlias))
	}
	if &firstAlias[0] != &first[0] || &secondAlias[0] != &second[0] {
		t.Fatal("overlapping []any view does not share the cloned root backing")
	}

	firstBackReference, ok := firstSequence.Objects[0].Value.([]any)
	if !ok {
		t.Fatalf("first BOS back-reference type = %T, want []any", firstSequence.Objects[0].Value)
	}
	secondBackReference, ok := secondSequence.Objects[0].Value.([]any)
	if !ok {
		t.Fatalf("second BOS back-reference type = %T, want []any", secondSequence.Objects[0].Value)
	}
	if &firstBackReference[0] != &first[0] || &secondBackReference[0] != &second[0] {
		t.Fatal("BOS back-reference does not resolve to its cloned root slice")
	}
	if &firstBackReference[0] == &secondBackReference[0] ||
		&firstBackReference[0] == &root[0] {
		t.Fatal("cross-type graph clones share source or sibling backing storage")
	}

	marker := "mutated clone"
	first[0] = marker
	if firstAlias[0] != marker || firstBackReference[0] != marker {
		t.Fatal("mutation through cloned root was not visible through aliases and BOS back-reference")
	}
	if second[0] == marker || secondAlias[0] == marker || secondBackReference[0] == marker {
		t.Fatal("mutation leaked into independent clone")
	}
	if root[0] != sequence || alias[0] != sequence {
		t.Fatal("mutation leaked into caller-owned graph")
	}
}


// TestCloneTokenValueReusesSharedAnySubgraphAcrossBOSSequences verifies that
// distinct BOS sequences which reference the same []any child retain one
// cloned child identity, including child self-cycles and BOS back-references.
func TestCloneTokenValueReusesSharedAnySubgraphAcrossBOSSequences(t *testing.T) {
	shared := make([]any, 3)
	firstSequence := &lexer.BinaryObjectSequence{
		TokenType: 129, TopLevelCount: 1,
		Objects: []lexer.BinaryObject{{Type: 1, Value: shared}},
	}
	secondSequence := &lexer.BinaryObjectSequence{
		TokenType: 129, TopLevelCount: 1,
		Objects: []lexer.BinaryObject{{Type: 1, Value: shared}},
	}
	shared[0] = firstSequence
	shared[1] = secondSequence
	shared[2] = shared
	root := []any{firstSequence, secondSequence}

	cloneGraph := func() ([]any, *lexer.BinaryObjectSequence, *lexer.BinaryObjectSequence, []any) {
		clonedRoot, ok := cloneTokenValue(root).([]any)
		if !ok || len(clonedRoot) != 2 {
			t.Fatalf("cloned root = %#v, want two-element []any", clonedRoot)
		}
		clonedFirst, ok := clonedRoot[0].(*lexer.BinaryObjectSequence)
		if !ok || clonedFirst == firstSequence {
			t.Fatalf("first BOS clone = %#v, want detached sequence", clonedRoot[0])
		}
		clonedSecond, ok := clonedRoot[1].(*lexer.BinaryObjectSequence)
		if !ok || clonedSecond == secondSequence {
			t.Fatalf("second BOS clone = %#v, want detached sequence", clonedRoot[1])
		}
		firstChild, ok := clonedFirst.Objects[0].Value.([]any)
		if !ok {
			t.Fatalf("first BOS child type = %T, want []any", clonedFirst.Objects[0].Value)
		}
		secondChild, ok := clonedSecond.Objects[0].Value.([]any)
		if !ok {
			t.Fatalf("second BOS child type = %T, want []any", clonedSecond.Objects[0].Value)
		}
		if len(firstChild) != 3 || len(secondChild) != 3 {
			t.Fatalf("shared child lengths first=%d second=%d, want 3", len(firstChild), len(secondChild))
		}
		if &firstChild[0] != &secondChild[0] {
			t.Fatal("two BOS paths do not reuse the same cloned []any child")
		}
		if firstChild[0] != clonedFirst || firstChild[1] != clonedSecond {
			t.Fatal("shared child BOS back-references do not resolve to cloned sequences")
		}
		self, ok := firstChild[2].([]any)
		if !ok || &self[0] != &firstChild[0] {
			t.Fatal("shared child self-reference does not resolve to cloned child")
		}
		if &firstChild[0] == &shared[0] {
			t.Fatal("shared child clone aliases caller-owned backing")
		}
		return clonedRoot, clonedFirst, clonedSecond, firstChild
	}

	firstRoot, firstBOS, secondBOS, firstChild := cloneGraph()
	secondRoot, secondCloneBOS, secondCloneBOS2, secondChild := cloneGraph()
	if firstBOS == secondCloneBOS || secondBOS == secondCloneBOS2 ||
		&firstChild[0] == &secondChild[0] {
		t.Fatal("independent clone calls share mutable graph nodes")
	}
	if firstRoot[0] != firstBOS || firstRoot[1] != secondBOS ||
		secondRoot[0] != secondCloneBOS || secondRoot[1] != secondCloneBOS2 {
		t.Fatal("root references do not match each clone's BOS nodes")
	}

	marker := "changed"
	firstChild[0] = marker
	if firstChild[0] != marker || secondChild[0] == marker ||
		shared[0] != firstSequence || root[0] != firstSequence {
		t.Fatal("mutation crossed shared-child, clone, or caller graph boundaries")
	}
}
