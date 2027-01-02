package lexer

import (
	"bytes"
	"encoding/ascii85"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"math/big"
	"reflect"
	"strconv"
	"strings"
	"testing"
)

func TestLexerNilReceiverReturnsLexicalError(t *testing.T) {
	var l *Lexer
	if _, err := l.Next(); err == nil {
		t.Fatal("expected nil lexer error")
	} else if lexErr, ok := err.(*LexError); !ok || lexErr.Message != "nil lexer" {
		t.Fatalf("Next error = %#v, want nil lexer LexError", err)
	}
	if _, err := l.All(); err == nil {
		t.Fatal("expected nil lexer error from All")
	} else if lexErr, ok := err.(*LexError); !ok || lexErr.Message != "nil lexer" {
		t.Fatalf("All error = %#v, want nil lexer LexError", err)
	}
}

func TestLexerNextIncrementalAndStableEOF(t *testing.T) {
	lexer := New([]byte("42"))
	first, err := lexer.Next()
	if err != nil {
		t.Fatal(err)
	}
	if first.Kind != Integer || first.Value != int64(42) {
		t.Fatalf("first token = %#v, want integer 42", first)
	}

	eof, err := lexer.Next()
	if err != nil {
		t.Fatal(err)
	}
	if eof.Kind != EOF {
		t.Fatalf("second token = %s, want EOF", eof.Kind)
	}
	repeated, err := lexer.Next()
	if err != nil {
		t.Fatal(err)
	}
	if repeated.Kind != EOF || repeated.Start != eof.Start || repeated.End != eof.End {
		t.Fatalf("repeated EOF = %#v, want stable EOF at %+v", repeated, eof.Start)
	}
}

func TestLexerAllDiscardsPartialTokensOnLexicalError(t *testing.T) {
	lexer := New([]byte("valid )"))
	tokens, err := lexer.All()
	if err == nil {
		t.Fatal("All() error = nil, want unexpected closing parenthesis")
	}
	if tokens != nil {
		t.Fatalf("All() tokens = %#v, want nil on error", tokens)
	}
	var lexErr *LexError
	if !errors.As(err, &lexErr) {
		t.Fatalf("error type = %T, want *LexError", err)
	}
	if lexErr.Message != "unexpected ')'" {
		t.Fatalf("error message = %q, want unexpected ')'", lexErr.Message)
	}
	if lexErr.Position.Offset != 6 {
		t.Fatalf("error offset = %d, want 6", lexErr.Position.Offset)
	}
	if lexer.off != 7 {
		t.Fatalf("lexer offset after All() error = %d, want 7", lexer.off)
	}
}

func TestLexFormFeedTerminatesComment(t *testing.T) {
	// Form Feed ends the comment; scanning resumes after it.
	tokens, err := New([]byte("% comment\fstill comment\n42")).All()
	if err != nil {
		t.Fatal(err)
	}
	if len(tokens) != 4 || tokens[0].Kind != Name || tokens[0].Value != "still" ||
		tokens[1].Kind != Name || tokens[1].Value != "comment" ||
		tokens[2].Kind != Integer || tokens[2].Value != int64(42) || tokens[3].Kind != EOF {
		t.Fatalf("tokens after form-feed comment = %#v, want names still/comment, integer 42, and EOF", tokens)
	}

	// Form Feed also remains ordinary PostScript whitespace outside comments.
	tokens, err = New([]byte("1\f2")).All()
	if err != nil {
		t.Fatal(err)
	}
	if len(tokens) != 3 || tokens[0].Value != int64(1) || tokens[1].Value != int64(2) {
		t.Fatalf("tokens separated by form feed = %#v, want 1 and 2", tokens)
	}

	// A comment ending directly at Form Feed must not swallow the next token.
	tokens, err = New([]byte("% comment\f42")).All()
	if err != nil {
		t.Fatal(err)
	}
	if len(tokens) != 2 || tokens[0].Kind != Integer || tokens[0].Value != int64(42) || tokens[1].Kind != EOF {
		t.Fatalf("tokens after terminal form-feed = %#v, want integer 42 and EOF", tokens)
	}
}

func TestLexBasicTokens(t *testing.T) {
	src := []byte("12 -3 4.5 1e2 /literal executable [ ] { } << >> % comment\n")
	got, err := New(src).All()
	if err != nil {
		t.Fatal(err)
	}
	want := []Kind{Integer, Integer, Real, Real, LiteralName, Name, ArrayStart, ArrayEnd, ProcedureStart, ProcedureEnd, DictionaryStart, DictionaryEnd, EOF}
	if len(got) != len(want) {
		t.Fatalf("got %d tokens, want %d", len(got), len(want))
	}
	for i, k := range want {
		if got[i].Kind != k {
			t.Errorf("token %d: got %s, want %s", i, got[i].Kind, k)
		}
	}
	if got[0].Value.(int64) != 12 {
		t.Fatalf("integer value = %v", got[0].Value)
	}
	if math.Abs(got[2].Value.(float64)-4.5) > 1e-9 {
		t.Fatalf("real value = %v", got[2].Value)
	}
}

func TestLexStrings(t *testing.T) {
	src := []byte("(a\n\\050b\\051 \\101 \\(x\\)) <4142 4> <~87cURD_*#TDfTZ)+T~>")
	got, err := New(src).All()
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Value != "a\n(b) A (x)" {
		t.Fatalf("literal string = %q", got[0].Value)
	}
	if got[1].Value != "AB@" {
		t.Fatalf("hex string = %q", got[1].Value)
	}
	if got[2].Value != "Hello, world!" {
		t.Fatalf("ASCII85 string = %q", got[2].Value)
	}
}

func TestLexRadixAndNames(t *testing.T) {
	got, err := New([]byte("16#ff /a#20b")).All()
	if err != nil {
		t.Fatal(err)
	}
	if got[0].Kind != Integer || got[0].Value != int64(255) {
		t.Fatalf("radix token = %#v, want integer 255", got[0])
	}
	if got[1].Kind != LiteralName || got[1].Value != "a#20b" {
		t.Fatalf("literal name = %#v, want literal spelling a#20b", got[1])
	}
}

func TestLexHashIsOrdinaryPostScriptNameCharacter(t *testing.T) {
	got, err := New([]byte("a#2Fb /x#23y //A#42")).All()
	if err != nil {
		t.Fatal(err)
	}
	want := []struct {
		kind  Kind
		value string
	}{
		{Name, "a#2Fb"}, {LiteralName, "x#23y"}, {ImmediatelyEvaluatedName, "A#42"},
	}
	for i, expected := range want {
		if got[i].Kind != expected.kind || got[i].Value != expected.value {
			t.Errorf("token %d = (%s, %#v), want (%s, %q)", i, got[i].Kind, got[i].Value, expected.kind, expected.value)
		}
	}
}

func TestLexErrors(t *testing.T) {
	for _, src := range []string{"(unterminated", "<414", ">", ")", "<xyz>", "(trailing escape\\", "<~unterminated"} {
		if _, err := New([]byte(src)).All(); err == nil {
			t.Errorf("expected error for %q", src)
		}
	}

	for _, tt := range []struct {
		name    string
		source  string
		message string
	}{
		{name: "unterminated nested string", source: "prefix\n  (outer(inner)", message: "unterminated string"},
		{name: "EOF after string escape", source: "prefix\n  (outer\\", message: "unterminated escape in string"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			lexer := New([]byte(tt.source))
			if token, err := lexer.Next(); err != nil || token.Kind != Name || token.Text != "prefix" {
				t.Fatalf("first token = %#v, error = %v; want Name(prefix)", token, err)
			}
			_, err := lexer.Next()
			lexErr, ok := err.(*LexError)
			if !ok {
				t.Fatalf("second Next() error = %T %v, want *LexError", err, err)
			}
			if lexErr.Message != tt.message {
				t.Errorf("error message = %q, want %q", lexErr.Message, tt.message)
			}
			want := Position{Offset: 9, Line: 2, Column: 3}
			if lexErr.Position != want {
				t.Errorf("error position = %+v, want %+v", lexErr.Position, want)
			}
		})
	}
}

func TestLexNestedStringAndLineContinuation(t *testing.T) {
	// Backslash followed by the letters n/r is a data escape. A physical
	// newline immediately after a backslash is a line continuation.
	for _, tt := range []struct {
		name   string
		source string
		want   string
	}{
		{name: "escaped n is data", source: "(outer(inner)\\ncontinued)", want: "outer(inner)\ncontinued"},
		{name: "escaped r is data", source: "(outer(inner)\\rcontinued)", want: "outer(inner)\rcontinued"},
		{name: "escaped LF continuation", source: "(outer(inner)\\\ncontinued)", want: "outer(inner)continued"},
		{name: "escaped CR continuation", source: "(outer(inner)\\\rcontinued)", want: "outer(inner)continued"},
		{name: "escaped CRLF continuation", source: "(outer(inner)\\\r\ncontinued)", want: "outer(inner)continued"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := New([]byte(tt.source)).All()
			if err != nil {
				t.Fatalf("%q: %v", tt.source, err)
			}
			if got[0].Value != tt.want {
				t.Errorf("%q decoded as %q, want %q", tt.source, got[0].Value, tt.want)
			}
		})
	}

	// Escaped parentheses are data, not nesting delimiters; unescaped nested
	// groups still contribute to the nesting depth.
	source := `(outer \(literal\) (inner (deep)) tail\) done) next`
	tokens, err := New([]byte(source)).All()
	if err != nil {
		t.Fatalf("lex escaped and nested delimiters: %v", err)
	}
	if len(tokens) != 3 || tokens[0].Kind != String || tokens[1].Kind != Name || tokens[1].Text != "next" || tokens[2].Kind != EOF {
		t.Fatalf("tokens = %#v, want String, Name(next), EOF", tokens)
	}
	if got, want := tokens[0].Value, "outer (literal) (inner (deep)) tail) done"; got != want {
		t.Errorf("decoded string = %q, want %q", got, want)
	}
	if got, want := tokens[0].Text, source[:strings.LastIndex(source, ") next")+1]; got != want {
		t.Errorf("string source text = %q, want %q", got, want)
	}
	if got, want := tokens[1].Start.Offset, len(tokens[0].Text)+1; got != want {
		t.Errorf("following name offset = %d, want %d", got, want)
	}
}

func TestStringLineEndingNormalization(t *testing.T) {
	for _, source := range []string{"(a\nb)", "(a\rb)", "(a\r\nb)"} {
		got, err := New([]byte(source)).All()
		if err != nil {
			t.Fatalf("%q: %v", source, err)
		}
		if got[0].Value != "a\nb" {
			t.Errorf("%q decoded as %q", source, got[0].Value)
		}
	}
}

func TestSourcePosition(t *testing.T) {
	got, err := New([]byte("a\nb")).All()
	if err != nil {
		t.Fatal(err)
	}
	if got[1].Start.Line != 2 || got[1].Start.Column != 1 {
		t.Fatalf("position = %+v", got[1].Start)
	}
}

func TestLexNumberFormsAndFallbackNames(t *testing.T) {
	tests := []struct {
		source string
		kind   Kind
		value  any
	}{
		{source: "+12", kind: Integer, value: int64(12)},
		{source: "-12", kind: Integer, value: int64(-12)},
		{source: ".5", kind: Real, value: float64(0.5)},
		{source: "2.", kind: Real, value: float64(2)},
		{source: "-.25", kind: Real, value: float64(-0.25)},
		{source: "1e+2", kind: Real, value: float64(100)},
		{source: "1E-2", kind: Real, value: float64(0.01)},
		{source: "2#101", kind: Integer, value: int64(5)},
		{source: "8#17", kind: Integer, value: int64(15)},
		{source: "36#z", kind: Integer, value: int64(35)},
		{source: "123abc", kind: Name, value: "123abc"},
		{source: "1e", kind: Name, value: "1e"},
	}
	for _, tt := range tests {
		t.Run(tt.source, func(t *testing.T) {
			tokens, err := New([]byte(tt.source)).All()
			if err != nil {
				t.Fatal(err)
			}
			if tokens[0].Kind != tt.kind || tokens[0].Value != tt.value {
				t.Fatalf("got (%v, %#v), want (%v, %#v)", tokens[0].Kind, tokens[0].Value, tt.kind, tt.value)
			}
		})
	}
}

func TestLexNumericRangeAndRadixBoundaries(t *testing.T) {
	valid := []struct {
		source string
		kind   Kind
		want   any
	}{
		{"9223372036854775807", Integer, int64(9223372036854775807)},
		{"-9223372036854775808", Integer, int64(-9223372036854775808)},
		{"9223372036854775808", Real, float64(9223372036854775808)},
		{"16#7FFFFFFFFFFFFFFF", Integer, int64(math.MaxInt64)},
		{"16#8000000000000000", Integer, int64(math.MinInt64)},
		{"16#FFFFFFFFFFFFFFFE", Integer, int64(-2)},
		{"16#FFFFFFFFFFFFFFFF", Integer, int64(-1)},
		{"2#1111111111111111111111111111111111111111111111111111111111111111", Integer, int64(-1)},
		{"36#Z", Integer, int64(35)},
	}
	for _, tt := range valid {
		tokens, err := New([]byte(tt.source)).All()
		if err != nil {
			t.Errorf("%q: %v", tt.source, err)
			continue
		}
		if tokens[0].Kind != tt.kind || tokens[0].Value != tt.want {
			t.Errorf("%q = (%v, %#v), want (%v, %#v)", tt.source, tokens[0].Kind, tokens[0].Value, tt.kind, tt.want)
		}
	}
	for _, source := range []string{"1e9999", "16#10000000000000000"} {
		if _, err := New([]byte(source)).All(); err == nil {
			t.Errorf("%q: expected numeric range error", source)
		}
	}
}

func TestLexAllWhitespaceAndCommentLineEndings(t *testing.T) {
	// Each PostScript whitespace byte independently separates adjacent tokens.
	for _, tt := range []struct {
		name       string
		separator  byte
		wantLine   int
		wantColumn int
	}{
		{name: "NUL", separator: 0, wantLine: 1, wantColumn: 3},
		{name: "TAB", separator: '\t', wantLine: 1, wantColumn: 3},
		{name: "LF", separator: '\n', wantLine: 2, wantColumn: 1},
		{name: "FF", separator: '\f', wantLine: 1, wantColumn: 3},
		{name: "CR", separator: '\r', wantLine: 2, wantColumn: 1},
		{name: "SPACE", separator: ' ', wantLine: 1, wantColumn: 3},
	} {
		t.Run("whitespace/"+tt.name, func(t *testing.T) {
			source := []byte{'1', tt.separator, '2'}
			tokens, err := New(source).All()
			if err != nil {
				t.Fatalf("All() error = %v", err)
			}
			if len(tokens) != 3 || tokens[0].Kind != Integer || tokens[0].Value != int64(1) ||
				tokens[1].Kind != Integer || tokens[1].Value != int64(2) || tokens[2].Kind != EOF {
				t.Fatalf("tokens = %#v, want integers 1, 2 and EOF", tokens)
			}
			if got, want := tokens[1].Start, (Position{Offset: 2, Line: tt.wantLine, Column: tt.wantColumn}); got != want {
				t.Errorf("second token start = %+v, want %+v", got, want)
			}
			if got, want := tokens[1].End.Offset, 3; got != want {
				t.Errorf("second token end offset = %d, want %d", got, want)
			}
		})
	}

	// Bytes adjacent to the PostScript whitespace set are not whitespace.
	for _, tt := range []struct {
		name string
		byte byte
	}{
		{name: "vertical tab", byte: '\v'},
		{name: "DEL", byte: 0x7f},
		{name: "high byte", byte: 0xa0},
	} {
		t.Run("not-whitespace/"+tt.name, func(t *testing.T) {
			source := []byte{'1', tt.byte, '2'}
			tokens, err := New(source).All()
			if err != nil {
				t.Fatalf("All() error = %v", err)
			}
			if len(tokens) != 2 || tokens[0].Kind != Name || tokens[0].Text != string(source) || tokens[1].Kind != EOF {
				t.Fatalf("tokens = %#v, want one name containing all source bytes and EOF", tokens)
			}
		})
	}

	// Comment termination remains consistent for all four PostScript line
	// endings, and a comment at EOF does not manufacture an extra token.
	for _, tt := range []struct {
		name   string
		end    string
		line   int
		column int
	}{
		{name: "LF", end: "\n", line: 2, column: 1},
		{name: "CR", end: "\r", line: 2, column: 1},
		{name: "CRLF", end: "\r\n", line: 2, column: 1},
		{name: "Form Feed", end: "\f", line: 1, column: 11},
	} {
		t.Run("comment/"+tt.name, func(t *testing.T) {
			source := []byte("% ignored" + tt.end + "42")
			tokens, err := New(source).All()
			if err != nil {
				t.Fatalf("All() error = %v", err)
			}
			if len(tokens) != 2 || tokens[0].Kind != Integer || tokens[0].Value != int64(42) || tokens[1].Kind != EOF {
				t.Fatalf("tokens = %#v, want integer 42 and EOF", tokens)
			}
			wantOffset := len("% ignored" + tt.end)
			if got, want := tokens[0].Start, (Position{Offset: wantOffset, Line: tt.line, Column: tt.column}); got != want {
				t.Errorf("post-comment token start = %+v, want %+v", got, want)
			}
		})
	}

	t.Run("comment at EOF", func(t *testing.T) {
		tokens, err := New([]byte("1% trailing comment")).All()
		if err != nil {
			t.Fatalf("All() error = %v", err)
		}
		if len(tokens) != 2 || tokens[0].Value != int64(1) || tokens[1].Kind != EOF {
			t.Fatalf("tokens = %#v, want integer 1 and EOF", tokens)
		}
	})
}

func TestLexStringOctalAndLineContinuationBoundaries(t *testing.T) {
	tests := []struct {
		name          string
		source        []byte
		want          string
		wantEndLine   int
		wantEndColumn int
	}{
		{
			name:          "octal-three-digit-wraps-to-byte",
			source:        []byte{'(', '\\', '7', '7', '7', ')'},
			want:          string([]byte{0xff}),
			wantEndLine:   1,
			wantEndColumn: 7,
		},
		{
			name:          "octal-consumes-at-most-three-digits",
			source:        []byte{'(', '\\', '1', '2', '3', '4', ')'},
			want:          "S4",
			wantEndLine:   1,
			wantEndColumn: 8,
		},
		{
			name:          "octal-one-two-and-three-digit-forms",
			source:        []byte{'(', '\\', '7', '\\', '1', '2', '\\', '1', '2', '3', ')'},
			want:          string([]byte{0x07, 0x0a, 'S'}),
			wantEndLine:   1,
			wantEndColumn: 12,
		},
		{
			name:          "escaped-lf-is-line-continuation",
			source:        []byte{'(', 'a', '\\', '\n', 'b', ')'},
			want:          "ab",
			wantEndLine:   2,
			wantEndColumn: 3,
		},
		{
			name:          "escaped-cr-is-line-continuation",
			source:        []byte{'(', 'a', '\\', '\r', 'b', ')'},
			want:          "ab",
			wantEndLine:   2,
			wantEndColumn: 3,
		},
		{
			name:          "escaped-crlf-is-line-continuation",
			source:        []byte{'(', 'a', '\\', '\r', '\n', 'b', ')'},
			want:          "ab",
			wantEndLine:   2,
			wantEndColumn: 3,
		},
		{
			name:          "escaped-crlf-then-independent-lf",
			source:        []byte{'(', 'a', '\\', '\r', '\n', '\n', 'b', ')'},
			want:          "a\nb",
			wantEndLine:   3,
			wantEndColumn: 3,
		},
		{
			name:          "ordinary-crlf-normalizes-to-one-newline",
			source:        []byte{'(', 'a', '\r', '\n', 'b', ')'},
			want:          "a\nb",
			wantEndLine:   2,
			wantEndColumn: 3,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := append(append([]byte(nil), tt.source...), []byte(" tail")...)
			wantString := Token{
				Kind:  String,
				Text:  string(tt.source),
				Value: tt.want,
				Start: Position{Offset: 0, Line: 1, Column: 1},
				End:   Position{Offset: len(tt.source), Line: tt.wantEndLine, Column: tt.wantEndColumn},
			}
			wantName := Token{
				Kind:  Name,
				Text:  "tail",
				Value: "tail",
				Start: Position{Offset: len(tt.source) + 1, Line: tt.wantEndLine, Column: tt.wantEndColumn + 1},
				End:   Position{Offset: len(tt.source) + 5, Line: tt.wantEndLine, Column: tt.wantEndColumn + 5},
			}
			wantEOF := Token{
				Kind:  EOF,
				Start: wantName.End,
				End:   wantName.End,
			}

			allLexer := New(source)
			allTokens, err := allLexer.All()
			if err != nil {
				t.Fatalf("All() error = %v", err)
			}
			wantTokens := []Token{wantString, wantName, wantEOF}
			if !reflect.DeepEqual(allTokens, wantTokens) {
				t.Fatalf("All() tokens = %#v, want %#v", allTokens, wantTokens)
			}

			nextLexer := New(source)
			for index, want := range wantTokens {
				got, err := nextLexer.Next()
				if err != nil {
					t.Fatalf("Next() token %d error = %v", index, err)
				}
				if !reflect.DeepEqual(got, want) {
					t.Errorf("Next() token %d = %#v, want %#v", index, got, want)
				}
			}
			if got := nextLexer.position(); got != wantEOF.End {
				t.Errorf("incremental lexer cursor = %+v, want EOF position %+v", got, wantEOF.End)
			}
		})
	}
}

func TestLexEveryStringEscape(t *testing.T) {
	source := []byte("(\n\r\t\\b\f\\(\\)\\q\\101\\7)")
	tokens, err := New(source).All()
	if err != nil {
		t.Fatal(err)
	}
	if got, want := tokens[0].Value, "\n\n\t\b\f()qA\x07"; got != want {
		t.Fatalf("decoded string = %q, want %q", got, want)
	}
}

func TestLexHexStrings(t *testing.T) {
	tests := []struct {
		source string
		want   string
	}{
		{"<>", ""},
		{"<41>", "A"},
		{"<4 1>", "A"},
		{"<4>", "@"},
		{"<000102>", "\x00\x01\x02"},
	}
	for _, tt := range tests {
		t.Run(tt.source, func(t *testing.T) {
			tokens, err := New([]byte(tt.source)).All()
			if err != nil {
				t.Fatal(err)
			}
			if tokens[0].Value != tt.want {
				t.Fatalf("got %q, want %q", tokens[0].Value, tt.want)
			}
		})
	}
}

// TestValidateASCII85Contract covers every validator acceptance and rejection
// path independently of the scanner's end-to-end tokenization tests.
func TestValidateASCII85Contract(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		wantErr string
	}{
		{name: "empty payload"},
		{name: "zero shorthand", payload: "z"},
		{name: "zero shorthand at tuple boundary", payload: "z!!!!!"},
		{name: "complete tuple", payload: "!!!!!"},
		{name: "two digit partial tuple", payload: "!!"},
		{name: "four digit partial tuple", payload: "!!!!"},
		{name: "zero shorthand inside tuple", payload: "!z", wantErr: "zero shorthand inside an ASCII85 tuple"},
		{name: "below alphabet", payload: " ", wantErr: "outside the ASCII85 alphabet"},
		{name: "above alphabet", payload: "v", wantErr: "outside the ASCII85 alphabet"},
		{name: "full tuple overflow", payload: "uuuuu", wantErr: "ASCII85 tuple exceeds 32-bit range"},
		{name: "one digit suffix", payload: "!", wantErr: "incomplete one-digit ASCII85 tuple"},
		{name: "partial tuple overflow", payload: "uu", wantErr: "partial ASCII85 tuple exceeds 32-bit range"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateASCII85([]byte(tt.payload))
			if tt.wantErr == "" {
				if err != nil {
					t.Fatalf("validateASCII85(%q) = %v, want success", tt.payload, err)
				}
				return
			}
			if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
				t.Fatalf("validateASCII85(%q) error = %v, want message containing %q", tt.payload, err, tt.wantErr)
			}
		})
	}
}

func TestLexASCII85ZeroTupleAndWhitespace(t *testing.T) {
	tests := []struct{ source, want string }{
		{"<~z~>", "\x00\x00\x00\x00"},
		{"<~ \nz\t~>", "\x00\x00\x00\x00"},
		{"<~\x00\t87cUR\fD_*#TDfTZ)+T ~>", "Hello, world!"},
	}
	for _, tt := range tests {
		tokens, err := New([]byte(tt.source)).All()
		if err != nil {
			t.Fatalf("%q: %v", tt.source, err)
		}
		if tokens[0].Value != tt.want {
			t.Errorf("%q decoded as %q, want %q", tt.source, tokens[0].Value, tt.want)
		}
	}
}

func TestLexASCII85PartialTupleBoundaries(t *testing.T) {
	valid := []struct{ source, want string }{
		{"<~~>", ""},
		{"<~!!~>", "\x00"},
		{"<~!!!~>", "\x00\x00"},
		{"<~!!!!~>", "\x00\x00\x00"},
		{"<~!!!!!~>", "\x00\x00\x00\x00"},
		{"<~zz~>", "\x00\x00\x00\x00\x00\x00\x00\x00"},
		{"<~zzz~>", strings.Repeat("\x00", 12)},
		{"<~zzzzzzzzzz~>", strings.Repeat("\x00", 40)},
	}
	for _, tt := range valid {
		tokens, err := New([]byte(tt.source)).All()
		if err != nil {
			t.Errorf("%q: %v", tt.source, err)
			continue
		}
		if tokens[0].Value != tt.want {
			t.Errorf("%q decoded as %q, want %q", tt.source, tokens[0].Value, tt.want)
		}
	}
	for _, source := range []string{"<~!~>", "<~!z~>", "<~!!!!z~>"} {
		if _, err := New([]byte(source)).All(); err == nil {
			t.Errorf("%q: expected malformed ASCII85 error", source)
		}
	}
}

func TestLexRejectsMalformedNamesAndEncodedStrings(t *testing.T) {
	for _, source := range []string{"<G0>", "<~!~>"} {
		t.Run(source, func(t *testing.T) {
			if _, err := New([]byte(source)).All(); err == nil {
				t.Fatalf("expected lexical error for %q", source)
			}
		})
	}
}

func TestLexTokenTextAndPositions(t *testing.T) {
	tokens, err := New([]byte(" /name\r\n42 ")).All()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Text != "/name" || tokens[0].Start.Offset != 1 || tokens[0].End.Offset != 6 {
		t.Fatalf("literal-name token = %#v", tokens[0])
	}
	if tokens[1].Text != "42" || tokens[1].Start.Line != 2 || tokens[1].Start.Column != 1 {
		t.Fatalf("integer token = %#v", tokens[1])
	}
}

func TestKindString(t *testing.T) {
	tests := []struct {
		kind Kind
		want string
	}{
		{Illegal, "Illegal"}, {EOF, "EOF"}, {Integer, "Integer"}, {Real, "Real"},
		{Name, "Name"}, {LiteralName, "LiteralName"}, {String, "String"},
		{ArrayStart, "["}, {ArrayEnd, "]"}, {ProcedureStart, "{"},
		{ProcedureEnd, "}"}, {DictionaryStart, "<<"}, {DictionaryEnd, ">>"},
		{ImmediatelyEvaluatedName, "ImmediatelyEvaluatedName"},
		{Boolean, "Boolean"}, {HomogeneousNumberArray, "HomogeneousNumberArray"},
		{EncodedName, "EncodedName"}, {BinaryObjectSequence, "BinaryObjectSequence"},
		{Null, "Null"}, {Mark, "Mark"}, {Kind(255), "Illegal"},
	}
	for _, tt := range tests {
		if got := tt.kind.String(); got != tt.want {
			t.Errorf("Kind(%d).String() = %q, want %q", tt.kind, got, tt.want)
		}
	}
}

func TestParseNumberInvalidForms(t *testing.T) {
	for _, source := range []string{"", "2#2", "1#0", "37#0", "16#", "16#ff#1", "1.2.3", "1e+", "--1"} {
		if _, ok := parseNumber(source); ok {
			t.Errorf("parseNumber(%q) unexpectedly succeeded", source)
		}
	}
}

func TestLexNameHashSuffixesRemainLiteral(t *testing.T) {
	for _, source := range []string{"#", "#0", "#GG", "a#", "a#0", "a#GG", "/#", "/a#0", "//a#GG"} {
		tokens, err := New([]byte(source)).All()
		if err != nil {
			t.Errorf("Lex(%q) error = %v; '#' is ordinary name data", source, err)
			continue
		}
		if len(tokens) != 2 {
			t.Errorf("Lex(%q) returned %d tokens, want name and EOF", source, len(tokens))
			continue
		}
		want := source
		if strings.HasPrefix(source, "//") {
			want = source[2:]
		} else if strings.HasPrefix(source, "/") {
			want = source[1:]
		}
		if tokens[0].Value != want {
			t.Errorf("Lex(%q) value = %#v, want %q", source, tokens[0].Value, want)
		}
	}
}

func TestHexDecode(t *testing.T) {
	dst := make([]byte, 2)
	if n, err := hexDecode(dst, []byte("4142")); err != nil || n != 2 || string(dst) != "AB" {
		t.Fatalf("hexDecode = %d, %q, %v", n, dst, err)
	}

	if n, err := hexDecode(nil, nil); err != nil || n != 0 {
		t.Fatalf("hexDecode empty input = %d, %v; want 0, nil", n, err)
	}

	for _, tt := range []struct {
		input byte
		want  bool
	}{
		{'0', true}, {'9', true}, {'A', true}, {'F', true},
		{'a', true}, {'f', true},
		{'/', false}, {':', false}, {'@', false}, {'G', false},
		{0x7f, false}, {0x80, false},
	} {
		if got := isHex(tt.input); got != tt.want {
			t.Errorf("isHex(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}

	for i := byte(0); i < 16; i++ {
		for _, input := range []byte{
			"0123456789abcdef"[i],
			"0123456789ABCDEF"[i],
		} {
			if got := hexValue(input); got != i {
				t.Errorf("hexValue(%q) = %d, want %d", input, got, i)
			}
		}
	}

	for input := byte('A'); input <= 'Z'; input++ {
		if got, want := lower(input), input+('a'-'A'); got != want {
			t.Errorf("lower(%q) = %q, want %q", input, got, want)
		}
	}
	for _, input := range []byte{'a', 'z', '0', ' ', 0x80, 0xff} {
		if got := lower(input); got != input {
			t.Errorf("lower(%q) = %q, want unchanged byte %q", input, got, input)
		}
	}

	for _, input := range []string{"G1", "1G"} {
		if _, err := hexDecode(make([]byte, 1), []byte(input)); err == nil {
			t.Errorf("hexDecode accepted invalid input %q", input)
		}
	}
	if _, err := hexDecode(make([]byte, 1), []byte("4")); err == nil {
		t.Fatal("hexDecode accepted a short input")
	}
	if _, err := hexDecode(make([]byte, 1), []byte("414")); err == nil {
		t.Fatal("hexDecode accepted excess input")
	}
}

func FuzzLexerNeverPanics(f *testing.F) {
	for _, seed := range []string{
		"42 /name (text) [1 2] {add} << /key 1 >>",
		"<~87cURD_*#TDfTZ)+T~>",
		"(nested (string)\\\\101)",
		"16#ff % comment\n",
		"<unterminated",
	} {
		f.Add([]byte(seed))
	}
	f.Add([]byte{128, 1, 0, 12, 1, 0, 0, 0, 0, 0, 0, 42})
	f.Add([]byte{129, 0, 1, 0, 16, 0, 0, 0, 4, 0, 0, 0, 1, 0, 0, 0})
	f.Add([]byte{128, 1, 0, 4})
	// Empty string/array value fields are disregarded when their lengths are zero.
	f.Add([]byte{128, 1, 0, 12, 9, 0, 0, 0, 0, 0, 0, 8})
	f.Add([]byte{128, 1, 0, 12, 5, 0, 0, 0, 0, 0, 0, 9})
	f.Add([]byte{128, 1, 0, 12, 9, 0, 0, 0, 0xff, 0xff, 0xff, 0xff})
	f.Add([]byte{128, 1, 0, 12, 5, 0, 0, 0, 0xff, 0xff, 0xff, 0xff})
	f.Add([]byte{128, 1, 0, 12, 9, 0, 0, 0, 0, 0, 0, 1})
	// Seed every supported BOS record type, including shared and cyclic array graphs.
	for _, payload := range [][]byte{
		bosObject(0, 0, 0, false),
		bosObject(1, 0, 0xffffffff, false),
		bosObject(2, 0, 0x3f800000, false),
		append(bosObject(3, 3, 8, false), []byte("foo")...),
		bosObject(4, 0, 1, false),
		append(bosObject(5, 2, 8, false), []byte("ok")...),
		bosObject(6, 0xffff, 7, false),
		bosObject(9, 1, 0, false), // self-referential array
		bosObject(10, 0, 0, false),
		append(bosObject(9, 1, 8, false), bosObject(1, 0, 42, false)...),
		append(append(bosObject(9, 1, 8, false), bosObject(9, 1, 16, false)...), bosObject(1, 0, 42, false)...),
	} {
		f.Add(bosNormal(128, 1, payload, false))
	}
	// Two top-level arrays share one target record; a separate pair forms a mutual cycle.
	sharedArrayTarget := append(bosObject(9, 1, 16, false), bosObject(9, 1, 16, false)...)
	sharedArrayTarget = append(sharedArrayTarget, bosObject(1, 0, 42, false)...)
	f.Add(bosNormal(128, 2, sharedArrayTarget, false))
	overlappingArrayRanges := append(bosObject(9, 2, 8, false), bosObject(9, 2, 16, false)...)
	overlappingArrayRanges = append(overlappingArrayRanges, bosObject(1, 0, 11, false)...)
	overlappingArrayRanges = append(overlappingArrayRanges, bosObject(1, 0, 22, false)...)
	f.Add(bosNormal(128, 2, overlappingArrayRanges, false))
	mutualArrayCycle := append(bosObject(9, 1, 8, false), bosObject(9, 1, 0, false)...)
	f.Add(bosNormal(128, 1, mutualArrayCycle, false))
	// Seed every binary primitive family and representative byte-order/length variants.
	for _, seed := range [][]byte{
		{132, 0, 0, 0, 1}, {133, 1, 0, 0, 0},
		{134, 0, 1}, {135, 1, 0}, {136, 0xff},
		{137, 0, 0, 0, 0, 1}, {137, 32, 0, 1},
		{137, 128, 1, 0, 0, 0}, {137, 160, 1, 0},
		{138, 0x3f, 0x80, 0, 0}, {139, 0, 0, 0x80, 0x3f}, {140, 0, 0, 0, 0},
		{141, 1}, {142, 2, 'o', 'k'}, {143, 0, 1, 'x'}, {144, 1, 0, 'x'},
		{145, 7}, {146, 7}, {147, 0}, {148, 0},
		{149, 0, 0, 1, 0, 0, 0, 1}, {149, 48, 0, 1, 0x3f, 0x80, 0, 0},
		{149, 176, 1, 0, 0, 0, 0x80, 0x3f},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, source []byte) {
		tokens, err := New(source).All()
		if err != nil {
			return
		}
		if len(tokens) == 0 || tokens[len(tokens)-1].Kind != EOF {
			t.Fatalf("successful scan did not terminate with EOF: %#v", tokens)
		}
		previousEnd := 0
		previousPosition := Position{Line: 1, Column: 1}
		for i, token := range tokens {
			if token.Start.Offset < previousEnd {
				t.Fatalf("token %d starts before previous token ends: previous end=%d, token=%#v", i, previousEnd, token)
			}
			if token.Start.Offset < 0 || token.End.Offset < token.Start.Offset || token.End.Offset > len(source) {
				t.Fatalf("token %d has invalid source span for %d input bytes: %#v", i, len(source), token)
			}
			if token.Start.Line < 1 || token.End.Line < 1 || token.Start.Column < 1 || token.End.Column < 1 {
				t.Fatalf("token %d has non-positive source coordinates: %#v", i, token)
			}
			if token.Start.Line < previousPosition.Line ||
				(token.Start.Line == previousPosition.Line && token.Start.Column < previousPosition.Column) ||
				token.End.Line < token.Start.Line ||
				(token.End.Line == token.Start.Line && token.End.Column < token.Start.Column) {
				t.Fatalf("token %d has non-monotonic source coordinates: previous=%#v token=%#v", i, previousPosition, token)
			}
			if token.Kind != EOF && token.Text != string(source[token.Start.Offset:token.End.Offset]) {
				t.Fatalf("token %d text does not match its source span: text=%q span=%q", i, token.Text, source[token.Start.Offset:token.End.Offset])
			}
			previousEnd = token.End.Offset
			previousPosition = token.End
		}
		eof := tokens[len(tokens)-1]
		if eof.Start.Offset != len(source) || eof.End.Offset != len(source) {
			t.Fatalf("EOF span = [%d,%d), want input end %d", eof.Start.Offset, eof.End.Offset, len(source))
		}
	})
}

func TestLexRejectsGoOnlyNumericFormsAsNumbers(t *testing.T) {
	for _, source := range []string{
		"NaN", "Inf", "-Inf", "Infinity", "0x1p2", "1_000",
		"1e", "1e+", "1e-", ".e2", "+.e2",
	} {
		t.Run(source, func(t *testing.T) {
			tokens, err := New([]byte(source)).All()
			if err != nil {
				t.Fatalf("invalid numeric spelling should remain a name: %v", err)
			}
			if tokens[0].Kind != Name {
				t.Fatalf("%q classified as %s, want Name", source, tokens[0].Kind)
			}
		})
	}
}

func TestLexPreservesMalformedRadixCandidatesAsNames(t *testing.T) {
	// A decimal-prefix word containing '#' is reserved for radix-number
	// recognition. If the radix spelling is invalid, keep the complete word
	// as a name rather than interpreting its '#' as a name escape.
	for _, source := range []string{"16#", "1#0", "37#0", "16#-FF"} {
		t.Run(source, func(t *testing.T) {
			token, err := New([]byte(source)).Next()
			if err != nil {
				t.Fatalf("invalid radix candidate should remain a name: %v", err)
			}
			if token.Kind != Name || token.Value != source {
				t.Fatalf("token = (%s, %#v), want Name %q", token.Kind, token.Value, source)
			}
		})
	}
}

// TestPostScriptRealExponentGrammarMatrix checks the PLRM real-number
// grammar across signs, decimal-point placement, exponent case/sign, and
// exponent digit forms. It verifies helper and public scanner agreement.
func TestPostScriptRealExponentGrammarMatrix(t *testing.T) {
	mantissas := []string{"1", "1.", "1.0", ".1"}
	leadingSigns := []string{"", "+", "-"}
	exponentMarkers := []string{"e", "E"}
	exponentSigns := []string{"", "+", "-"}
	exponentDigits := []string{"0", "7", "09"}

	validCount := 0
	for _, mantissa := range mantissas {
		for _, leadingSign := range leadingSigns {
			for _, marker := range exponentMarkers {
				for _, exponentSign := range exponentSigns {
					for _, digits := range exponentDigits {
						spelling := leadingSign + mantissa + marker + exponentSign + digits
						t.Run(spelling, func(t *testing.T) {
							if !numericSyntax(spelling) {
								t.Fatalf("numericSyntax(%q) = false, want true", spelling)
							}
							want, ok := parseNumber(spelling)
							if !ok {
								t.Fatalf("parseNumber(%q) rejected valid PLRM real", spelling)
							}
							if _, ok := want.(float64); !ok {
								t.Fatalf("parseNumber(%q) returned %T, want float64", spelling, want)
							}

							lexer := New([]byte(spelling))
							token, err := lexer.Next()
							if err != nil {
								t.Fatalf("Next() for %q: %v", spelling, err)
							}
							if token.Kind != Real || token.Text != spelling ||
								!reflect.DeepEqual(token.Value, want) {
								t.Fatalf("token = %#v, want Real %q with value %#v", token, spelling, want)
							}
							eof, err := lexer.Next()
							if err != nil || eof.Kind != EOF {
								t.Fatalf("Next() after %q = %#v, error = %v; want EOF", spelling, eof, err)
							}
						})
						validCount++
					}
				}
			}
		}
	}
	if validCount != 216 {
		t.Fatalf("valid exponent matrix contains %d cases, want 216", validCount)
	}

	invalid := []string{
		"e7", "E+7", ".e7", "+.e7", "-.E-7",
		"1e", "1E", "1e+", "1e-", "1E+", "1E-",
		"1e++7", "1e--7", "1e+-7", "1e-+7",
		"1ee7", "1e7e2", "1e7.0", "1.e+", ".1E-",
		"--1e2", "++1E2", "+-1e2",
	}
	for _, spelling := range invalid {
		t.Run("invalid/"+spelling, func(t *testing.T) {
			if numericSyntax(spelling) {
				t.Fatalf("numericSyntax(%q) = true, want false", spelling)
			}
			if value, ok := parseNumber(spelling); ok {
				t.Fatalf("parseNumber(%q) = %#v, want rejection", spelling, value)
			}
			token, err := New([]byte(spelling)).Next()
			if err != nil {
				t.Fatalf("Next() for malformed numeric candidate %q: %v", spelling, err)
			}
			if token.Kind != Name || token.Value != spelling || token.Text != spelling {
				t.Fatalf("token = %#v, want ordinary Name %q", token, spelling)
			}
		})
	}
}

func TestParseNumberStrictPostScriptForms(t *testing.T) {
	valid := []string{
		"0", "+0", "-0", "123", "+123", "-123",
		"0.0", "1.", ".1", "-.5", "+1.25",
		"1e2", "1E+2", "1e-2", "-.5E+3",
		"2#10", "8#17", "16#FF", "36#z", "36#Z",
	}
	for _, source := range valid {
		if _, ok := parseNumber(source); !ok {
			t.Errorf("parseNumber(%q) rejected valid form", source)
		}
	}
	invalid := []string{
		"", "+", "-", ".", "+.", "-.", "e2", ".e2", "1e", "1e+",
		"NaN", "Inf", "-Infinity", "0x1p2", "1_000", "16#-FF", "16#+FF",
		"+16#ff", "1#0", "37#0", "16#", "16#ff#1",
	}
	for _, source := range invalid {
		if _, ok := parseNumber(source); ok {
			t.Errorf("parseNumber(%q) accepted invalid form", source)
		}
	}
}

func TestLexEmptyAndImmediatelyEvaluatedNames(t *testing.T) {
	tests := []struct {
		source string
		kind   Kind
		value  string
	}{
		{source: "/", kind: LiteralName, value: ""},
		{source: "//name", kind: ImmediatelyEvaluatedName, value: "name"},
		{source: "//", kind: ImmediatelyEvaluatedName, value: ""},
		{source: "/name", kind: LiteralName, value: "name"},
		{source: "name", kind: Name, value: "name"},
	}
	for _, tt := range tests {
		t.Run(tt.source, func(t *testing.T) {
			tokens, err := New([]byte(tt.source)).All()
			if err != nil {
				t.Fatal(err)
			}
			if tokens[0].Kind != tt.kind || tokens[0].Value != tt.value {
				t.Fatalf("got (%s, %q), want (%s, %q)", tokens[0].Kind, tokens[0].Value, tt.kind, tt.value)
			}
		})
	}
}

func TestImmediatelyEvaluatedNameTokenText(t *testing.T) {
	tokens, err := New([]byte("//dict /dict")).All()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Text != "//dict" || tokens[0].Kind != ImmediatelyEvaluatedName {
		t.Fatalf("first token = %#v", tokens[0])
	}
	if tokens[1].Text != "/dict" || tokens[1].Kind != LiteralName {
		t.Fatalf("second token = %#v", tokens[1])
	}
}

func TestRadixDigitValidation(t *testing.T) {
	tests := []struct {
		source string
		valid  bool
	}{
		{"2#0", true}, {"2#1", true}, {"2#2", false},
		{"8#7", true}, {"8#8", false},
		{"10#9", true}, {"10#A", false},
		{"16#Ff", true}, {"16#G", false},
		{"36#Z", true}, {"36#z", true},
		{"36#-", false}, {"36#+1", false}, {"36#-1", false},
	}
	for _, tt := range tests {
		_, got := parseNumber(tt.source)
		if got != tt.valid {
			t.Errorf("parseNumber(%q) valid = %v, want %v", tt.source, got, tt.valid)
		}
	}
}

func TestLexIntegerRangeSemantics(t *testing.T) {
	tokens, err := New([]byte("9223372036854775808 16#FFFFFFFFFFFFFFFF")).All()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Kind != Real {
		t.Fatalf("out-of-range decimal integer kind = %s, want Real", tokens[0].Kind)
	}
	if tokens[1].Kind != Integer || tokens[1].Value != int64(-1) {
		t.Fatalf("radix two's-complement value = (%s, %v), want (Integer, -1)", tokens[1].Kind, tokens[1].Value)
	}
}

func TestParseNumberIntegerRangeAndOverflow(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   any
		valid  bool
	}{
		{name: "int64-max", source: "9223372036854775807", want: int64(9223372036854775807), valid: true},
		{name: "int64-min", source: "-9223372036854775808", want: int64(-9223372036854775808), valid: true},
		{name: "decimal-above-int64", source: "9223372036854775808", want: float64(9223372036854775808), valid: true},
		{name: "decimal-below-int64", source: "-9223372036854775809", want: float64(-9223372036854775808), valid: true},
		{name: "radix-signed-max", source: "16#7FFFFFFFFFFFFFFF", want: int64(math.MaxInt64), valid: true},
		{name: "radix-signed-min", source: "16#8000000000000000", want: int64(math.MinInt64), valid: true},
		{name: "radix-negative-two", source: "16#FFFFFFFFFFFFFFFE", want: int64(-2), valid: true},
		{name: "radix-uint64-max", source: "16#FFFFFFFFFFFFFFFF", want: int64(-1), valid: true},
		{name: "radix-uint64-overflow", source: "16#10000000000000000", valid: false},
		{name: "decimal-float-overflow", source: "1" + strings.Repeat("0", 400), valid: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseNumber(tt.source)
			if ok != tt.valid {
				t.Fatalf("parseNumber(%q) valid = %v, want %v", tt.source, ok, tt.valid)
			}
			if tt.valid && !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("parseNumber(%q) = (%T) %#v, want (%T) %#v", tt.source, got, got, tt.want, tt.want)
			}
		})
	}
}

// TestLexNumericValuesOutsideImplementationRange distinguishes valid
// PostScript numeric spellings that overflow the implementation from ordinary
// names that merely resemble malformed numbers.
func TestLexNumericValuesOutsideImplementationRange(t *testing.T) {
	for _, source := range []string{
		"16#10000000000000000",
		"1.7976931348623159e308",
	} {
		t.Run(source, func(t *testing.T) {
			_, err := New([]byte(source)).Next()
			lexErr, ok := err.(*LexError)
			if !ok {
				t.Fatalf("Next() error = %T (%v), want *LexError", err, err)
			}
			if lexErr.Message != "numeric value exceeds implementation range" {
				t.Fatalf("error message = %q, want numeric range diagnostic", lexErr.Message)
			}
			if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
				t.Errorf("error position = %+v, want token start", lexErr.Position)
			}
		})
	}

	for _, source := range []string{"1e+", "1.2.3", "16#GG", "999999999999999999999999999999999999#1"} {
		t.Run("non-numeric-"+source, func(t *testing.T) {
			token, err := New([]byte(source)).Next()
			if err != nil {
				t.Fatalf("Next() error = %v, want ordinary name", err)
			}
			if token.Kind != Name || token.Value != source {
				t.Fatalf("token = (%s, %#v), want Name %q", token.Kind, token.Value, source)
			}
		})
	}
}

func TestParseNumberLargeDecimalIntegerBecomesReal(t *testing.T) {
	value, ok := parseNumber("9223372036854775808")
	if !ok {
		t.Fatal("large decimal integer should convert to a real")
	}
	if _, ok := value.(float64); !ok {
		t.Fatalf("large decimal integer type = %T, want float64", value)
	}
}

func TestLexASCII85PartialTuples(t *testing.T) {
	tests := []struct {
		source string
		want   string
	}{
		{"<~!!~>", "\x00"},
		{"<~!!!~>", "\x00\x00"},
		{"<~!!!!~>", "\x00\x00\x00"},
		{"<~!!!!!~>", "\x00\x00\x00\x00"},
	}
	for _, tt := range tests {
		t.Run(tt.source, func(t *testing.T) {
			tokens, err := New([]byte(tt.source)).All()
			if err != nil {
				t.Fatal(err)
			}
			if got := tokens[0].Value; got != tt.want {
				t.Fatalf("decoded %q, want %q", got, tt.want)
			}
		})
	}
}

func TestLexASCII85RejectsInvalidTupleBoundaries(t *testing.T) {
	for _, source := range []string{
		"<~!~>",  // one-character final tuple
		"<~!z~>", // z is only valid at a tuple boundary
	} {
		if _, err := New([]byte(source)).All(); err == nil {
			t.Errorf("expected malformed ASCII85 error for %q", source)
		}
	}
	for _, source := range []string{"<~z!!!!~>", "<~!!!!!z~>"} {
		tokens, err := New([]byte(source)).All()
		if err != nil {
			t.Errorf("valid tuple boundary %q: %v", source, err)
		}
		if err == nil && tokens[0].Kind != String {
			t.Errorf("%q token kind = %s, want String", source, tokens[0].Kind)
		}
	}
}

func TestLexCommentSeparatesAdjacentTokens(t *testing.T) {
	tokens, err := New([]byte("first%comment\nsecond")).All()
	if err != nil {
		t.Fatal(err)
	}
	if len(tokens) != 3 || tokens[0].Kind != Name || tokens[0].Value != "first" ||
		tokens[1].Kind != Name || tokens[1].Value != "second" {
		t.Fatalf("comment did not separate tokens: %#v", tokens)
	}
}

func TestLexDelimiterBoundariesInsideNames(t *testing.T) {
	tokens, err := New([]byte("left(right)tail [x]")).All()
	if err != nil {
		t.Fatal(err)
	}
	want := []Kind{Name, String, Name, ArrayStart, Name, ArrayEnd, EOF}
	if len(tokens) != len(want) {
		t.Fatalf("got %d tokens, want %d: %#v", len(tokens), len(want), tokens)
	}
	for i, kind := range want {
		if tokens[i].Kind != kind {
			t.Errorf("token %d kind = %s, want %s", i, tokens[i].Kind, kind)
		}
	}
}

func TestLexCRLFPositionAndOffsets(t *testing.T) {
	tokens, err := New([]byte("one\r\ntwo")).All()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[1].Start.Offset != 5 || tokens[1].Start.Line != 2 || tokens[1].Start.Column != 1 {
		t.Fatalf("second token position = %+v, want offset 5 line 2 column 1", tokens[1].Start)
	}
}

func TestLexRejectsNumericValuesOutsideSupportedRange(t *testing.T) {
	for _, source := range []string{
		"16#10000000000000000",
		"1" + strings.Repeat("0", 400),
	} {
		t.Run(source[:min(len(source), 24)], func(t *testing.T) {
			if _, err := New([]byte(source)).All(); err == nil {
				t.Fatalf("expected numeric range error for %q", source)
			} else if _, ok := err.(*LexError); !ok {
				t.Fatalf("error type = %T, want *LexError", err)
			}
		})
	}
}

func TestLexHexErrorPointsAtInvalidByte(t *testing.T) {
	_, err := New([]byte("<4G>")).All()
	if err == nil {
		t.Fatal("expected invalid hexadecimal byte error")
	}
	lexErr, ok := err.(*LexError)
	if !ok {
		t.Fatalf("error type = %T, want *LexError", err)
	}
	if lexErr.Position.Offset != 2 || lexErr.Position.Line != 1 || lexErr.Position.Column != 3 {
		t.Fatalf("error position = %+v, want offset 2 line 1 column 3", lexErr.Position)
	}
}

func TestNumericSyntaxHelpers(t *testing.T) {
	tests := []struct {
		source string
		want   bool
	}{
		{"0", true}, {"-12", true}, {"+1.5", true}, {"1e+2", true},
		{"16#FF", true}, {"2#101", true}, {"", false}, {"name", false},
		{"1e+", false}, {"1.2.3", false}, {"1#0", false}, {"37#1", false},
		{"16#GG", false}, {"999999999999999999999999999999999999#1", false}, {"16#", false},
	}
	for _, tt := range tests {
		t.Run(tt.source, func(t *testing.T) {
			if got := numericSyntax(tt.source); got != tt.want {
				t.Errorf("numericSyntax(%q) = %v, want %v", tt.source, got, tt.want)
			}
		})
	}
}

func TestNumberGrammarHelpers(t *testing.T) {
	for _, tt := range []struct {
		source string
		want   bool
	}{{"0", true}, {"123", true}, {"", false}, {"12a", false}} {
		if got := decimalDigits(tt.source); got != tt.want {
			t.Errorf("decimalDigits(%q) = %v, want %v", tt.source, got, tt.want)
		}
	}
	for _, tt := range []struct {
		source string
		want   bool
	}{{"+1", true}, {"-1", true}, {"1", true}, {"+", false}, {"-", false}, {"", false}, {"--1", false}} {
		if got := signedDecimalDigits(tt.source); got != tt.want {
			t.Errorf("signedDecimalDigits(%q) = %v, want %v", tt.source, got, tt.want)
		}
	}
	for _, tt := range []struct {
		source string
		base   int
		want   bool
	}{{"0", 2, true}, {"1", 2, true}, {"2", 2, false}, {"Ff", 16, true}, {"G", 16, false}, {"Z", 36, true}, {"", 10, false}, {"+1", 10, false}} {
		if got := radixDigits(tt.source, tt.base); got != tt.want {
			t.Errorf("radixDigits(%q, %d) = %v, want %v", tt.source, tt.base, got, tt.want)
		}
	}
}

func TestRealSyntaxGrammarBoundaries(t *testing.T) {
	valid := []string{"1", "1.", ".1", "-.1", "+1.25", "1e2", "1E+2", "1e-2", "-.5E+3"}
	for _, source := range valid {
		if !realSyntax(source) {
			t.Errorf("realSyntax(%q) rejected valid spelling", source)
		}
	}
	invalid := []string{"", "+", "-", ".", "+.", "-.", "e2", ".e2", "1e", "1e+", "1e-", "1.2.3", "1e2x"}
	for _, source := range invalid {
		if realSyntax(source) {
			t.Errorf("realSyntax(%q) accepted invalid spelling", source)
		}
	}
}

func TestLexBinaryTokenPrimitives(t *testing.T) {
	tests := []struct {
		name string
		src  []byte
		kind Kind
		want any
	}{
		{"int32-be", []byte{132, 0, 0, 0, 123}, Integer, int64(123)},
		{"int32-le", []byte{133, 123, 0, 0, 0}, Integer, int64(123)},
		{"int16-be", []byte{134, 0, 123}, Integer, int64(123)},
		{"int16-le", []byte{135, 123, 0}, Integer, int64(123)},
		{"int8-negative", []byte{136, 0xfb}, Integer, int64(-5)},
		{"fixed32-be", []byte{137, 8, 0, 0, 1, 128}, Real, float64(1.5)},
		{"fixed32-le", []byte{137, 136, 0x80, 0x01, 0, 0}, Real, float64(1.5)},
		{"fixed16-be", []byte{137, 40, 0x01, 0x80}, Real, float64(1.5)},
		{"fixed16-le", []byte{137, 168, 0x80, 0xfe}, Real, float64(-1.5)},
		{"fixed32-scale-zero-be", []byte{137, 0, 0, 0, 0, 7}, Integer, int64(7)},
		{"fixed16-scale-zero-be", []byte{137, 32, 0, 7}, Integer, int64(7)},
		{"fixed32-scale-zero-le", []byte{137, 128, 7, 0, 0, 0}, Integer, int64(7)},
		{"fixed16-scale-zero-le", []byte{137, 160, 7, 0}, Integer, int64(7)},
		{"real32-be", []byte{138, 0x3f, 0xc0, 0, 0}, Real, float64(1.5)},
		{"real32-le", []byte{139, 0, 0, 0xc0, 0x3f}, Real, float64(1.5)},
		{"boolean-false", []byte{141, 0}, Boolean, false},
		{"boolean-true", []byte{141, 1}, Boolean, true},
		{"short-string", []byte{142, 3, 'a', 128, 'b'}, String, string([]byte{'a', 128, 'b'})},
		{"long-string-be", []byte{143, 0, 2, 'o', 'k'}, String, "ok"},
		{"long-string-le", []byte{144, 2, 0, 'o', 'k'}, String, "ok"},
	}
	nativeReal := []byte{140, 0, 0, 0, 0}
	binary.NativeEndian.PutUint32(nativeReal[1:], math.Float32bits(1.5))
	tests = append(tests, struct {
		name string
		src  []byte
		kind Kind
		want any
	}{"native-real", nativeReal, Real, float64(1.5)})
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := New(tt.src).All()
			if err != nil {
				t.Fatal(err)
			}
			if tokens[0].Kind != tt.kind || !reflect.DeepEqual(tokens[0].Value, tt.want) {
				t.Fatalf("got (%v, %#v), want (%v, %#v)", tokens[0].Kind, tokens[0].Value, tt.kind, tt.want)
			}
			if tokens[0].End.Offset != len(tt.src) {
				t.Fatalf("end offset = %d, want %d", tokens[0].End.Offset, len(tt.src))
			}
		})
	}
}

// TestLexBinaryIntegerSignedBoundaries verifies signed interpretation at the
// exact minimum and maximum of every binary integer width and byte order.
func TestLexBinaryIntegerPayloadDomainsExhaustive(t *testing.T) {
	tests := []struct {
		name string
		typ  byte
		size int
	}{
		{name: "int8", typ: 136, size: 1},
		{name: "int16-big-endian", typ: 134, size: 2},
		{name: "int16-little-endian", typ: 135, size: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			limit := 1 << (8 * tt.size)
			for raw := 0; raw < limit; raw++ {
				source := make([]byte, 0, 1+tt.size+2)
				source = append(source, tt.typ)
				switch {
				case tt.size == 1:
					source = append(source, byte(raw))
				case tt.typ == 134:
					source = append(source, byte(raw>>8), byte(raw))
				default:
					source = append(source, byte(raw), byte(raw>>8))
				}
				source = append(source, ' ', '7')

				lex := New(source)
				first, err := lex.Next()
				if err != nil {
					t.Fatalf("raw payload 0x%0*x: binary Next() error = %v", tt.size*2, raw, err)
				}
				second, err := lex.Next()
				if err != nil {
					t.Fatalf("raw payload 0x%0*x: trailing ASCII Next() error = %v", tt.size*2, raw, err)
				}
				third, err := lex.Next()
				if err != nil {
					t.Fatalf("raw payload 0x%0*x: EOF Next() error = %v", tt.size*2, raw, err)
				}
				if third.Kind != EOF {
					t.Fatalf("raw payload 0x%0*x: final token = %s, want EOF", tt.size*2, raw, third.Kind)
				}
				want := int64(int8(byte(raw)))
				if tt.size == 2 {
					want = int64(int16(uint16(raw)))
				}
				if first.Kind != Integer || first.Value != want {
					t.Fatalf("raw payload 0x%0*x: token = (%s, %#v), want (Integer, %d)", tt.size*2, raw, first.Kind, first.Value, want)
				}
				if first.End.Offset != 1+tt.size {
					t.Fatalf("raw payload 0x%0*x: binary token end = %d, want %d", tt.size*2, raw, first.End.Offset, 1+tt.size)
				}
				if second.Kind != Integer || second.Value != int64(7) {
					t.Fatalf("raw payload 0x%0*x: following token = (%s, %#v), want (Integer, 7)", tt.size*2, raw, second.Kind, second.Value)
				}
			}
		})
	}
}

func TestLexStandaloneBinaryNumericValueByteLanesExhaustive(t *testing.T) {
	tests := []struct {
		name  string
		token byte
		order binary.ByteOrder
		real  bool
	}{
		{name: "int32-big-endian", token: 132, order: binary.BigEndian},
		{name: "int32-little-endian", token: 133, order: binary.LittleEndian},
		{name: "real32-big-endian", token: 138, order: binary.BigEndian, real: true},
		{name: "real32-little-endian", token: 139, order: binary.LittleEndian, real: true},
		{name: "real32-native-endian", token: 140, order: binary.NativeEndian, real: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			for lane := 0; lane < 4; lane++ {
				for value := 0; value <= 0xff; value++ {
					var payload [4]byte
					payload[lane] = byte(value)
					source := []byte{tt.token}
					source = append(source, payload[:]...)
					source = append(source, ' ', '7')

					lexer := New(source)
					token, err := lexer.Next()
					if err != nil {
						t.Fatalf("lane %d value 0x%02x: Next() error = %v", lane, value, err)
					}
					if token.End.Offset != 5 || lexer.off != 5 {
						t.Fatalf("lane %d value 0x%02x token end/cursor = %d/%d, want 5",
							lane, value, token.End.Offset, lexer.off)
					}
					raw := tt.order.Uint32(payload[:])
					if tt.real {
						if token.Kind != Real {
							t.Fatalf("lane %d value 0x%02x kind = %s, want Real", lane, value, token.Kind)
						}
						got, ok := token.Value.(float64)
						want := float64(math.Float32frombits(raw))
						if !ok || math.Float64bits(got) != math.Float64bits(want) {
							t.Fatalf("lane %d value 0x%02x = %#v (%T), want float32 bits 0x%08x => %.17g",
								lane, value, token.Value, token.Value, raw, want)
						}
					} else {
						if token.Kind != Integer {
							t.Fatalf("lane %d value 0x%02x kind = %s, want Integer", lane, value, token.Kind)
						}
						want := int64(int32(raw))
						if got, ok := token.Value.(int64); !ok || got != want {
							t.Fatalf("lane %d value 0x%02x = %#v (%T), want int64(%d)",
								lane, value, token.Value, token.Value, want)
						}
					}

					following, err := lexer.Next()
					if err != nil || following.Kind != Integer || following.Value != int64(7) ||
						following.Start.Offset != 6 {
						t.Fatalf("lane %d value 0x%02x following token = %#v / %v, want integer 7 at offset 6",
							lane, value, following, err)
					}
					eof, err := lexer.Next()
					if err != nil || eof.Kind != EOF {
						t.Fatalf("lane %d value 0x%02x final token = %#v / %v, want EOF", lane, value, eof, err)
					}
				}
			}
		})
	}
}

func TestLexBinaryInt32DeterministicPayloadSamples(t *testing.T) {
	encodings := []struct {
		name string
		typ  byte
	}{
		{name: "big-endian", typ: 132},
		{name: "little-endian", typ: 133},
	}
	// A full 32-bit domain has 2^32 values and is not practical to enumerate
	// in the regular test suite. This fixed-seed full-period LCG samples 65,536
	// distinct payloads per byte order reproducibly, in addition to exact
	// signed-endpoint tests.
	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			state := uint32(0x6d2b79f5)
			for i := 0; i < 1<<16; i++ {
				state = state*1664525 + 1013904223
				source := []byte{encoding.typ, 0, 0, 0, 0, ' ', '9'}
				if encoding.typ == 132 {
					binary.BigEndian.PutUint32(source[1:5], state)
				} else {
					binary.LittleEndian.PutUint32(source[1:5], state)
				}
				lex := New(source)
				first, err := lex.Next()
				if err != nil {
					t.Fatalf("sample %d payload %#08x: binary Next() error = %v", i, state, err)
				}
				second, err := lex.Next()
				if err != nil {
					t.Fatalf("sample %d payload %#08x: trailing ASCII Next() error = %v", i, state, err)
				}
				third, err := lex.Next()
				if err != nil {
					t.Fatalf("sample %d payload %#08x: EOF Next() error = %v", i, state, err)
				}
				if third.Kind != EOF {
					t.Fatalf("sample %d payload %#08x: final token = %s, want EOF", i, state, third.Kind)
				}
				want := int64(int32(state))
				if first.Kind != Integer || first.Value != want {
					t.Fatalf("sample %d payload %#08x: token = (%s, %#v), want (Integer, %d)", i, state, first.Kind, first.Value, want)
				}
				if first.End.Offset != 5 {
					t.Fatalf("sample %d payload %#08x: end offset = %d, want 5", i, state, first.End.Offset)
				}
				if second.Kind != Integer || second.Value != int64(9) {
					t.Fatalf("sample %d payload %#08x: following token = (%s, %#v), want (Integer, 9)", i, state, second.Kind, second.Value)
				}
			}
		})
	}
}

func TestLexBinaryIntegerSignedBoundaries(t *testing.T) {
	tests := []struct {
		name   string
		source []byte
		want   int64
	}{
		{name: "int32-big-endian-min", source: []byte{132, 0x80, 0, 0, 0}, want: -1 << 31},
		{name: "int32-big-endian-max", source: []byte{132, 0x7f, 0xff, 0xff, 0xff}, want: 1<<31 - 1},
		{name: "int32-little-endian-min", source: []byte{133, 0, 0, 0, 0x80}, want: -1 << 31},
		{name: "int32-little-endian-max", source: []byte{133, 0xff, 0xff, 0xff, 0x7f}, want: 1<<31 - 1},
		{name: "int16-big-endian-min", source: []byte{134, 0x80, 0}, want: -1 << 15},
		{name: "int16-big-endian-max", source: []byte{134, 0x7f, 0xff}, want: 1<<15 - 1},
		{name: "int16-little-endian-min", source: []byte{135, 0, 0x80}, want: -1 << 15},
		{name: "int16-little-endian-max", source: []byte{135, 0xff, 0x7f}, want: 1<<15 - 1},
		{name: "int8-min", source: []byte{136, 0x80}, want: -1 << 7},
		{name: "int8-max", source: []byte{136, 0x7f}, want: 1<<7 - 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := New(tt.source).Next()
			if err != nil {
				t.Fatalf("Next() error = %v", err)
			}
			if token.Kind != Integer || token.Value != tt.want {
				t.Fatalf("token = (%s, %#v), want (Integer, %d)", token.Kind, token.Value, tt.want)
			}
			if token.End.Offset != len(tt.source) {
				t.Errorf("token end offset = %d, want %d", token.End.Offset, len(tt.source))
			}
		})
	}
}

func TestLexNameBoundariesAroundOpaqueBinaryPayload(t *testing.T) {
	tests := []struct {
		name   string
		prefix []byte
		kind   Kind
	}{
		{name: "executable", kind: Name},
		{name: "literal", prefix: []byte{'/'}, kind: LiteralName},
		{name: "immediately-evaluated", prefix: []byte{'/', '/'}, kind: ImmediatelyEvaluatedName},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			name := []byte("head")
			payload := []byte{128, '/', 159}
			source := append([]byte{}, tt.prefix...)
			source = append(source, name...)
			source = append(source, 142, byte(len(payload)))
			source = append(source, payload...)
			source = append(source, 't', 'a', 'i', 'l')

			tokens, err := New(source).All()
			if err != nil {
				t.Fatalf("Lex(% x): %v", source, err)
			}
			if len(tokens) != 4 {
				t.Fatalf("tokens = %#v, want name, binary string, tail, EOF", tokens)
			}
			if tokens[0].Kind != tt.kind || tokens[0].Value != "head" {
				t.Errorf("leading token = %#v, want %s(head)", tokens[0], tt.kind)
			}
			wantNameText := append(append([]byte{}, tt.prefix...), name...)
			if tokens[0].Text != string(wantNameText) {
				t.Errorf("leading token text = % x, want % x", []byte(tokens[0].Text), wantNameText)
			}
			if tokens[1].Kind != String || tokens[1].Value != string(payload) {
				t.Errorf("binary payload token = %#v, want String(% x)", tokens[1], payload)
			}
			if got, want := tokens[1].Text, string([]byte{142, byte(len(payload)), 128, '/', 159}); got != want {
				t.Errorf("binary token raw text = % x, want % x", []byte(got), []byte(want))
			}
			if tokens[2].Kind != Name || tokens[2].Value != "tail" || tokens[2].Text != "tail" {
				t.Errorf("trailing token = %#v, want Name(tail)", tokens[2])
			}
			wantTailOffset := len(tt.prefix) + len(name) + 2 + len(payload)
			if tokens[1].Start.Offset != len(tt.prefix)+len(name) || tokens[2].Start.Offset != wantTailOffset {
				t.Errorf("binary/tail offsets = %d/%d, want %d/%d", tokens[1].Start.Offset, tokens[2].Start.Offset, len(tt.prefix)+len(name), wantTailOffset)
			}
			if tokens[2].Start.Line != 1 || tokens[2].Start.Column != wantTailOffset+1 {
				t.Errorf("tail position = %+v, want line 1 column %d", tokens[2].Start, wantTailOffset+1)
			}
			if tokens[3].Kind != EOF {
				t.Errorf("terminator = %#v, want EOF", tokens[3])
			}
		})
	}
}

func TestLexMixedASCIIAndBinaryToken(t *testing.T) {
	source := append([]byte("add"), 132, 0, 0, 0, 7, '1', '2', '3', 133, 8, 0, 0, 0)
	tokens, err := New(source).All()
	if err != nil {
		t.Fatal(err)
	}
	if len(tokens) != 5 {
		t.Fatalf("mixed token count = %d, want four payload tokens plus EOF: %#v", len(tokens), tokens)
	}
	want := []struct {
		kind  Kind
		value any
	}{
		{kind: Name, value: "add"},
		{kind: Integer, value: int64(7)},
		{kind: Integer, value: int64(123)},
		{kind: Integer, value: int64(8)},
		{kind: EOF, value: nil},
	}
	for i, expected := range want {
		if tokens[i].Kind != expected.kind || tokens[i].Value != expected.value {
			t.Errorf("token[%d] = %#v, want kind=%s value=%#v", i, tokens[i], expected.kind, expected.value)
		}
	}
}

func TestLexBinaryTokenErrors(t *testing.T) {
	for _, source := range [][]byte{
		{132, 0, 0}, {134, 0}, {136}, {137}, {137, 48, 0, 0, 0, 1},
		{141}, {141, 2}, {142, 2, 'x'}, {143, 0, 2, 'x'},
		{128}, {129}, {130}, {131}, {145}, {146}, {147}, {148}, {149, 48}, {149, 50, 0, 0}, {149, 0, 0, 1, 0}, {150},
	} {
		if _, err := New(source).All(); err == nil {
			t.Errorf("expected error for bytes %v", source)
		}
	}
}

func TestLexBinaryTokenErrorRecovery(t *testing.T) {
	tests := []struct {
		name        string
		source      []byte
		wantMessage string
		wantOffset  int
	}{
		{
			name:        "invalid-binary-boolean",
			source:      []byte{141, 2, 'x'},
			wantMessage: "invalid binary boolean value",
			wantOffset:  2,
		},
		{
			name:        "invalid-fixed-point-representation",
			source:      []byte{137, 255, 'x'},
			wantMessage: "invalid fixed-point representation",
			wantOffset:  2,
		},
		{
			name:        "invalid-homogeneous-array-representation",
			source:      []byte{149, 50, 0, 0, 'x'},
			wantMessage: "invalid homogeneous-array representation",
			wantOffset:  4,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := New(tt.source)
			_, err := lexer.Next()
			lexErr, ok := err.(*LexError)
			if !ok {
				t.Fatalf("first Next() error = %T %v, want *LexError", err, err)
			}
			if !strings.HasPrefix(lexErr.Message, tt.wantMessage) {
				t.Errorf("error message = %q, want prefix %q", lexErr.Message, tt.wantMessage)
			}
			if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
				t.Errorf("error position = %+v, want binary token start", lexErr.Position)
			}

			next, err := lexer.Next()
			wantStart := Position{Offset: tt.wantOffset, Line: 1, Column: tt.wantOffset + 1}
			wantEnd := Position{Offset: tt.wantOffset + 1, Line: 1, Column: tt.wantOffset + 2}
			if err != nil || next.Kind != Name || next.Text != "x" || next.Value != "x" || next.Start != wantStart || next.End != wantEnd {
				t.Fatalf("Next() after binary error = %#v, error = %v; want Name(x) at %+v..%+v", next, err, wantStart, wantEnd)
			}

			eof, err := lexer.Next()
			wantEOF := wantEnd
			if err != nil || eof.Kind != EOF || eof.Start != wantEOF || eof.End != wantEOF {
				t.Errorf("EOF = %#v, error = %v; want EOF at %+v", eof, err, wantEOF)
			}
			repeated, err := lexer.Next()
			if err != nil || repeated.Kind != EOF || repeated.Start != wantEOF || repeated.End != wantEOF {
				t.Errorf("repeated EOF = %#v, error = %v; want stable EOF at %+v", repeated, err, wantEOF)
			}
		})
	}
}

func TestLexHomogeneousNumberArray(t *testing.T) {
	native := make([]byte, 8)
	native[0], native[1], native[2], native[3] = 149, 49, 0, 1
	binary.NativeEndian.PutUint32(native[4:], math.Float32bits(1.5))
	// Representation 177 selects the low-order-first header/count encoding,
	// but its native-real payload remains in the host's native real format.
	nativeLowOrder := make([]byte, 8)
	nativeLowOrder[0], nativeLowOrder[1], nativeLowOrder[2], nativeLowOrder[3] = 149, 177, 1, 0
	binary.NativeEndian.PutUint32(nativeLowOrder[4:], math.Float32bits(1.5))
	tests := []struct {
		name   string
		source []byte
		want   []any
	}{
		{"fixed32-be", []byte{149, 0, 0, 2, 0, 0, 0, 3, 0xff, 0xff, 0xff, 0xfe}, []any{int64(3), int64(-2)}},
		{"fixed16-be", []byte{149, 32, 0, 2, 0, 3, 0xff, 0xfe}, []any{int64(3), int64(-2)}},
		{"fixed32-le", []byte{149, 128, 2, 0, 3, 0, 0, 0, 0xfe, 0xff, 0xff, 0xff}, []any{int64(3), int64(-2)}},
		{"fixed16-le", []byte{149, 160, 2, 0, 3, 0, 0xfe, 0xff}, []any{int64(3), int64(-2)}},
		{"ieee-be", []byte{149, 48, 0, 1, 0x3f, 0xc0, 0, 0}, []any{float64(1.5)}},
		{"native-real", native, []any{float64(1.5)}},
		{"ieee-le", []byte{149, 176, 1, 0, 0, 0, 0xc0, 0x3f}, []any{float64(1.5)}},
		{"native-real-low-order-header", nativeLowOrder, []any{float64(1.5)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := New(tt.source).All()
			if err != nil {
				t.Fatal(err)
			}
			if tokens[0].Kind != HomogeneousNumberArray {
				t.Fatalf("kind = %v", tokens[0].Kind)
			}
			values, ok := tokens[0].Value.([]any)
			if !ok || !reflect.DeepEqual(values, tt.want) {
				t.Fatalf("values = %#v, want %#v", tokens[0].Value, tt.want)
			}
		})
	}
}

func TestLexEncodedSystemNameReferences(t *testing.T) {
	for _, tt := range []struct {
		token   byte
		literal bool
	}{{145, true}, {146, false}} {
		tokens, err := New([]byte{tt.token, 42}).All()
		if err != nil {
			t.Fatal(err)
		}
		if tokens[0].Kind != EncodedName {
			t.Fatalf("kind = %v", tokens[0].Kind)
		}
		ref, ok := tokens[0].Value.(EncodedSystemName)
		if !ok || ref.Index != 42 || ref.Literal != tt.literal {
			t.Fatalf("encoded name = %#v", tokens[0].Value)
		}
	}
}

func TestLexBinaryPayloadPreservesExactOffsetsAndLineEndings(t *testing.T) {
	tokens, err := New([]byte{142, 2, '\r', '\n', 'x'}).All()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[0].Value != "\r\n" || tokens[0].End.Offset != 4 {
		t.Fatalf("binary string = %#v, end = %+v", tokens[0].Value, tokens[0].End)
	}
	if tokens[1].Kind != Name || tokens[1].Value != "x" || tokens[1].Start.Line != 2 || tokens[1].Start.Column != 1 {
		t.Fatalf("following token position = %+v, want line 2 column 1", tokens[1].Start)
	}
}

func bosObject(kind byte, length uint16, value uint32, little bool) []byte {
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

func bosNormal(tokenType byte, topCount byte, payload []byte, little bool) []byte {
	out := []byte{tokenType, topCount, 0, 0}
	total := uint16(4 + len(payload))
	if little {
		binary.LittleEndian.PutUint16(out[2:4], total)
	} else {
		binary.BigEndian.PutUint16(out[2:4], total)
	}
	return append(out, payload...)
}

func TestLexBinaryObjectSequenceNormalHeaderAndNestedArray(t *testing.T) {
	for _, tt := range []struct {
		tokenType byte
		little    bool
	}{{128, false}, {129, true}, {130, false}, {131, true}} {
		t.Run(string(rune('0'+tt.tokenType-128)), func(t *testing.T) {
			payload := append(bosObject(1, 0, 42, tt.little), bosObject(9, 1, 16, tt.little)...)
			payload = append(payload, bosObject(1, 0, uint32(0xfffffff9), tt.little)...)
			source := append(bosNormal(tt.tokenType, 2, payload, tt.little), 'x')
			tokens, err := New(source).All()
			if err != nil {
				t.Fatal(err)
			}
			if len(tokens) != 3 || tokens[0].Kind != BinaryObjectSequence || tokens[1].Kind != Name || tokens[1].Value != "x" {
				t.Fatalf("unexpected tokens: %#v", tokens)
			}
			seq, ok := tokens[0].Value.(*BinaryObjectSequenceData)
			if !ok || seq.TopLevelCount != 2 || len(seq.Objects) != 3 || seq.TotalSize != 28 {
				t.Fatalf("sequence = %#v", tokens[0].Value)
			}
			if seq.Objects[0].Value != int64(42) {
				t.Fatalf("integer = %#v", seq.Objects[0])
			}
			ref, ok := seq.Objects[1].Value.(BinaryArrayReference)
			if !ok || ref.Offset != 2 || ref.Length != 1 {
				t.Fatalf("array reference = %#v", seq.Objects[1].Value)
			}
			if seq.Objects[2].Value != int64(-7) {
				t.Fatalf("subsidiary object = %#v", seq.Objects[2])
			}
		})
	}
}

func TestLexBinaryObjectSequenceExtendedHeader(t *testing.T) {
	source := []byte{129, 0, 1, 0, 16, 0, 0, 0}
	source = append(source, bosObject(4, 0, 1, true)...)
	tokens, err := New(source).All()
	if err != nil {
		t.Fatal(err)
	}
	seq := tokens[0].Value.(*BinaryObjectSequenceData)
	if seq.TopLevelCount != 1 || seq.TotalSize != 16 || seq.Objects[0].Value != true {
		t.Fatalf("extended sequence = %#v", seq)
	}
}

// Name and String objects both address the BOS character-data area. An
// identical byte range may be referenced by either object kind.
func TestLexBinaryObjectSequenceSharedNameAndStringStorage(t *testing.T) {
	payload := bosObject(3, 3, 16, false)
	payload = append(payload, bosObject(5, 3, 16, false)...)
	payload = append(payload, 'f', 'o', 'o')
	tokens, err := New(bosNormal(128, 2, payload, false)).All()
	if err != nil {
		t.Fatalf("shared name/string storage rejected: %v", err)
	}
	seq := tokens[0].Value.(*BinaryObjectSequenceData)
	if len(seq.Objects) != 2 || seq.Objects[0].Value != "foo" || seq.Objects[1].Value != "foo" {
		t.Fatalf("shared name/string values = %#v", seq.Objects)
	}
}

// Multiple name objects may intentionally share the same character storage.
// This is explicitly encouraged by PLRM because names are unique by definition.
func TestLexBinaryObjectSequenceSharedNameStorage(t *testing.T) {
	payload := bosObject(3, 3, 16, false)
	payload = append(payload, bosObject(3, 3, 16, false)...)
	payload = append(payload, 'f', 'o', 'o')
	source := append(bosNormal(128, 2, payload, false), 132, 0, 0, 0, 42)
	tokens, err := New(source).All()
	if err != nil {
		t.Fatalf("shared name storage rejected: %v", err)
	}
	if len(tokens) != 3 || tokens[0].Kind != BinaryObjectSequence ||
		tokens[1].Kind != Integer || tokens[1].Value != int64(42) {
		t.Fatalf("tokens after shared-name sequence = %#v", tokens)
	}
	seq := tokens[0].Value.(*BinaryObjectSequenceData)
	if len(seq.Objects) != 2 || seq.Objects[0].Value != "foo" || seq.Objects[1].Value != "foo" {
		t.Fatalf("shared name values = %#v", seq.Objects)
	}
	if seq.Objects[0].Value != seq.Objects[1].Value {
		t.Fatal("shared name text did not decode identically")
	}
}

func TestLexBinaryObjectSequenceStringAndNameOffsets(t *testing.T) {
	payload := bosObject(5, 2, 16, false)
	payload = append(payload, bosObject(3, 2, 18, false)...)
	payload = append(payload, 'o', 'k', 'n', 'm')
	tokens, err := New(bosNormal(128, 2, payload, false)).All()
	if err != nil {
		t.Fatal(err)
	}
	seq := tokens[0].Value.(*BinaryObjectSequenceData)
	if seq.Objects[0].Value != "ok" || seq.Objects[1].Value != "nm" {
		t.Fatalf("string/name values = %#v, %#v", seq.Objects[0].Value, seq.Objects[1].Value)
	}
}

func TestLexBinaryObjectSequenceOverlappingStringAndNameStorageAcrossEncodings(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			payload := bosObject(5, 4, 16, encoding.little)
			payload = append(payload, bosObject(3, 2, 18, encoding.little)...)
			payload = append(payload, 'a', 'b', 'c', 'd')
			tokens, err := New(bosNormal(encoding.tokenType, 2, payload, encoding.little)).All()
			if err != nil {
				t.Fatalf("decode overlapping string/name storage: %v", err)
			}
			seq := tokens[0].Value.(*BinaryObjectSequenceData)
			if len(seq.Objects) != 2 || seq.Objects[0].Value != "abcd" || seq.Objects[1].Value != "cd" {
				t.Fatalf("overlapping data values = %#v, want string abcd and name cd", seq.Objects)
			}
			if seq.TokenType != encoding.tokenType || seq.TotalSize != 24 {
				t.Fatalf("sequence metadata = type %d size %d", seq.TokenType, seq.TotalSize)
			}
		})
	}
}

func TestLexBinaryObjectSequenceSharedStringStorageWithDifferentLengths(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			payload := bosObject(5, 4, 16, encoding.little)
			payload = append(payload, bosObject(5, 2, 18, encoding.little)...)
			payload = append(payload, 'a', 'b', 'c', 'd')
			tokens, err := New(bosNormal(encoding.tokenType, 2, payload, encoding.little)).All()
			if err != nil {
				t.Fatalf("decode shared string storage: %v", err)
			}
			seq := tokens[0].Value.(*BinaryObjectSequenceData)
			if len(seq.Objects) != 2 || seq.Objects[0].Value != "abcd" || seq.Objects[1].Value != "cd" {
				t.Fatalf("shared string values = %#v, want abcd and cd", seq.Objects)
			}
		})
	}
}

func TestLexBinaryObjectSequenceFindsEarliestSharedDataOffset(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			// The first record points later in the data area. The second
			// record moves the boundary backwards and shares a contained range.
			payload := bosObject(5, 2, 24, encoding.little)
			payload = append(payload, bosObject(3, 4, 16, encoding.little)...)
			payload = append(payload, 'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i', 'j')
			tokens, err := New(bosNormal(encoding.tokenType, 2, payload, encoding.little)).All()
			if err != nil {
				t.Fatalf("decode reverse-ordered shared data offsets: %v", err)
			}
			seq := tokens[0].Value.(*BinaryObjectSequenceData)
			if len(seq.Objects) != 2 {
				t.Fatalf("decoded object count = %d, want 2", len(seq.Objects))
			}
			if seq.Objects[0].Value != "ij" || seq.Objects[1].Value != "abcd" {
				t.Fatalf("reverse-ordered shared data values = %#v", seq.Objects)
			}
		})
	}
}

func TestLexBinaryObjectSequenceRejectsMalformedInputs(t *testing.T) {
	tests := []struct {
		name   string
		source []byte
	}{
		{"truncated-normal-header", []byte{128, 1, 0}},
		{"size-smaller-than-header", []byte{128, 1, 0, 3}},
		{"truncated-payload", []byte{128, 1, 0, 12, 1, 0, 0, 0}},
		{"top-level-count-too-large", bosNormal(128, 2, bosObject(1, 0, 7, false), false)},
		{"reserved-byte", func() []byte {
			first := bosObject(1, 0, 7, false)
			second := bosObject(1, 0, 8, false)
			second[1] = 1 // Only the first record's second byte is the BOS tag.
			return bosNormal(128, 1, append(first, second...), false)
		}()},
		{"unknown-object-type", bosNormal(128, 1, []byte{11, 0, 0, 0, 0, 0, 0, 0}, false)},
		{"integer-unused-length", bosNormal(128, 1, bosObject(1, 1, 7, false), false)},
		{"real-scale-32-out-of-range", bosNormal(128, 1, bosObject(2, 32, 7, false), false)},
		{"real-scale-maximum-uint16-out-of-range", bosNormal(128, 1, bosObject(2, 65535, 7, false), false)},
		{"boolean-out-of-range", bosNormal(128, 1, bosObject(4, 0, 2, false), false)},
		{"boolean-nonzero-unused-length", bosNormal(128, 1, bosObject(4, 1, 1, false), false)},
		{"null-nonzero-unused-length", bosNormal(128, 1, bosObject(0, 1, 0, false), false)},
		{"mark-nonzero-unused-length", bosNormal(128, 1, bosObject(10, 1, 0, false), false)},
		{"array-unaligned-offset", bosNormal(128, 1, bosObject(9, 1, 1, false), false)},
		{"array-out-of-bounds", bosNormal(128, 1, bosObject(9, 2, 0, false), false)},
		{"array-overlaps-string-region", bosNormal(128, 1, append(bosObject(9, 1, 8, false), bosObject(5, 1, 8, false)...), false)},
		{"string-overlaps-records", bosNormal(128, 1, bosObject(5, 1, 0, false), false)},
		{"string-out-of-bounds", bosNormal(128, 1, bosObject(5, 2, 8, false), false)},
		{"name-overlaps-records", bosNormal(128, 1, bosObject(3, 1, 0, false), false)},
		{"name-out-of-bounds", bosNormal(128, 1, append(bosObject(3, 3, 8, false), 'a', 'b'), false)},
		{"negative-name-length", bosNormal(128, 1, bosObject(3, 0x8000, 0, false), false)},
		{"reserved-zero-name-length", bosNormal(128, 1, bosObject(3, 0, 42, false), false)},
		{"reserved-zero-immediately-evaluated-name-length", bosNormal(128, 1, bosObject(6, 0, 42, false), false)},

		{"nonzero-null-unused", bosNormal(128, 1, bosObject(0, 0, 1, false), false)},
		{"nonzero-mark-unused", bosNormal(128, 1, bosObject(10, 0, 1, false), false)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := New(tt.source).All()
			lexErr, ok := err.(*LexError)
			if !ok {
				t.Fatalf("error = %T (%v), want *LexError", err, err)
			}
			if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
				t.Errorf("position = %+v, want binary object sequence start", lexErr.Position)
			}
			if !strings.HasPrefix(lexErr.Message, "binary object sequence: ") {
				t.Errorf("message = %q, want binary object sequence context", lexErr.Message)
			}
		})
	}
}

func TestLexNamesPreserveNonASCIIBytesAndBytePositions(t *testing.T) {
	tests := []struct {
		name   string
		prefix []byte
		kind   Kind
	}{
		{name: "executable", prefix: nil, kind: Name},
		{name: "literal", prefix: []byte{'/'}, kind: LiteralName},
		{name: "immediately-evaluated", prefix: []byte{'/', '/'}, kind: ImmediatelyEvaluatedName},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			nameBytes := []byte{0xA0, 0xC3, 0xFF}
			source := append(append(append([]byte{}, tt.prefix...), nameBytes...), ' ', 'x')
			tokens, err := New(source).All()
			if err != nil {
				t.Fatalf("Lex(% x): %v", source, err)
			}
			if len(tokens) != 3 {
				t.Fatalf("tokens = %#v, want name, x, EOF", tokens)
			}
			if tokens[0].Kind != tt.kind || tokens[0].Value != string(nameBytes) {
				t.Errorf("first token = %#v, want %s with bytes % x", tokens[0], tt.kind, nameBytes)
			}
			if tokens[0].Text != string(source[:len(tt.prefix)+len(nameBytes)]) {
				t.Errorf("raw name text = % x, want % x", []byte(tokens[0].Text), source[:len(tt.prefix)+len(nameBytes)])
			}
			wantEnd := Position{Offset: len(tt.prefix) + len(nameBytes), Line: 1, Column: len(tt.prefix) + len(nameBytes) + 1}
			if tokens[0].End != wantEnd {
				t.Errorf("name end = %+v, want %+v", tokens[0].End, wantEnd)
			}
			if tokens[1].Kind != Name || tokens[1].Value != "x" || tokens[1].Start.Offset != wantEnd.Offset+1 {
				t.Errorf("following token = %#v, want Name(x) after one-byte separator", tokens[1])
			}
		})
	}
}

// TestLexEveryDelimiterTerminatesLiteralName verifies the complete PLRM
// delimiter set at the boundary of a literal name, including delimiters that
// begin compound tokens or comments. Only the name token is requested so the
// delimiter itself need not form a complete program.
func TestLexEveryDelimiterTerminatesLiteralName(t *testing.T) {
	for _, delimiter := range []byte{'(', ')', '<', '>', '[', ']', '{', '}', '/', '%'} {
		t.Run(fmt.Sprintf("0x%02x", delimiter), func(t *testing.T) {
			source := append([]byte("/left"), delimiter)
			lexer := New(source)
			token, err := lexer.Next()
			if err != nil {
				t.Fatalf("Next() error = %v", err)
			}
			if token.Kind != LiteralName {
				t.Errorf("token kind = %s, want %s", token.Kind, LiteralName)
			}
			if token.Value != "left" {
				t.Errorf("token value = %#v, want %q", token.Value, "left")
			}
			if token.Text != "/left" {
				t.Errorf("token text = %q, want %q", token.Text, "/left")
			}
			if token.Start != (Position{Offset: 0, Line: 1, Column: 1}) {
				t.Errorf("token start = %+v, want offset 0 at 1:1", token.Start)
			}
			if token.End != (Position{Offset: 5, Line: 1, Column: 6}) {
				t.Errorf("token end = %+v, want offset 5 at 1:6", token.End)
			}
			if lexer.off != 5 {
				t.Errorf("lexer offset after name = %d, want delimiter boundary 5", lexer.off)
			}
		})
	}
}

// TestLexExecutableNameKindsStopAtEveryDelimiter complements the literal
// name matrix with executable and immediately-evaluated names.
func TestLexExecutableNameKindsStopAtEveryDelimiter(t *testing.T) {
	prefixes := []struct {
		name  string
		text  string
		kind  Kind
		value string
	}{
		{name: "executable", text: "left", kind: Name, value: "left"},
		{name: "immediately-evaluated", text: "//left", kind: ImmediatelyEvaluatedName, value: "left"},
	}
	delimiters := []byte{'(', ')', '<', '>', '[', ']', '{', '}', '/', '%'}
	for _, prefix := range prefixes {
		for _, delimiter := range delimiters {
			t.Run(fmt.Sprintf("%s/0x%02x", prefix.name, delimiter), func(t *testing.T) {
				source := append([]byte(prefix.text), delimiter)
				lexer := New(source)
				token, err := lexer.Next()
				if err != nil {
					t.Fatalf("Next() error = %v", err)
				}
				if token.Kind != prefix.kind {
					t.Errorf("token kind = %s, want %s", token.Kind, prefix.kind)
				}
				if token.Value != prefix.value {
					t.Errorf("token value = %#v, want %q", token.Value, prefix.value)
				}
				if token.Text != prefix.text {
					t.Errorf("token text = %q, want %q", token.Text, prefix.text)
				}
				wantEnd := len(prefix.text)
				if token.Start != (Position{Offset: 0, Line: 1, Column: 1}) {
					t.Errorf("token start = %+v, want offset 0 at 1:1", token.Start)
				}
				if token.End != (Position{Offset: wantEnd, Line: 1, Column: wantEnd + 1}) {
					t.Errorf("token end = %+v, want offset %d at 1:%d", token.End, wantEnd, wantEnd+1)
				}
				if lexer.off != wantEnd {
					t.Errorf("lexer offset after name = %d, want delimiter boundary %d", lexer.off, wantEnd)
				}
			})
		}
	}
}

func TestLexNameDelimiterBoundaries(t *testing.T) {
	tests := []struct {
		source string
		kinds  []Kind
		values []any
	}{
		{"/[", []Kind{LiteralName, ArrayStart, EOF}, []any{"", nil, nil}},
		{"/%", []Kind{LiteralName, EOF}, []any{"", nil}},
		{"//{", []Kind{ImmediatelyEvaluatedName, ProcedureStart, EOF}, []any{"", nil, nil}},
		{"/a(b)", []Kind{LiteralName, String, EOF}, []any{"a", "b", nil}},
		{"/a<<>>", []Kind{LiteralName, DictionaryStart, DictionaryEnd, EOF}, []any{"a", nil, nil, nil}},
	}
	for _, tt := range tests {
		t.Run(tt.source, func(t *testing.T) {
			tokens, err := New([]byte(tt.source)).All()
			if err != nil {
				t.Fatal(err)
			}
			if len(tokens) != len(tt.kinds) {
				t.Fatalf("got %d tokens, want %d: %#v", len(tokens), len(tt.kinds), tokens)
			}
			for i, kind := range tt.kinds {
				if tokens[i].Kind != kind {
					t.Errorf("token %d kind = %s, want %s", i, tokens[i].Kind, kind)
				}
				if tokens[i].Value != tt.values[i] {
					t.Errorf("token %d value = %#v, want %#v", i, tokens[i].Value, tt.values[i])
				}
			}
		})
	}
}

// TestLexNameScannerStopsAtEveryPostScriptDelimiter verifies all name
// prefixes stop before every delimiter and whitespace byte, without consuming
// the boundary byte or changing the name's source span.
func TestLexNameScannerStopsAtEveryPostScriptDelimiter(t *testing.T) {
	prefixes := []struct {
		name string
		text string
		kind Kind
	}{
		{name: "executable", text: "", kind: Name},
		{name: "literal", text: "/", kind: LiteralName},
		{name: "immediately-evaluated", text: "//", kind: ImmediatelyEvaluatedName},
	}
	boundaries := []byte{0, '\t', '\n', '\f', '\r', ' ', '(', ')', '<', '>', '[', ']', '{', '}', '/', '%'}
	for _, prefix := range prefixes {
		for _, boundary := range boundaries {
			source := append([]byte(prefix.text+"ab"), boundary)
			t.Run(fmt.Sprintf("%s/boundary-%02x", prefix.name, boundary), func(t *testing.T) {
				lexer := New(source)
				token, err := lexer.Next()
				if err != nil {
					t.Fatalf("Next() for % x: %v", source, err)
				}
				wantText := prefix.text + "ab"
				if token.Kind != prefix.kind || token.Value != "ab" {
					t.Fatalf("token = %#v, want %s with value ab", token, prefix.kind)
				}
				if token.Text != wantText {
					t.Errorf("token text = %q, want %q", token.Text, wantText)
				}
				wantEnd := len(wantText)
				if token.Start.Offset != 0 || token.End.Offset != wantEnd || lexer.off != wantEnd {
					t.Errorf("token span/lexer offset = %+v..%+v / %d, want offsets 0..%d",
						token.Start, token.End, lexer.off, wantEnd)
				}
				if got, want := lexer.peek(), boundary; got != want {
					t.Errorf("boundary after name = 0x%02x, want unconsumed 0x%02x", got, want)
				}
			})
		}
	}
}

func TestLexCROnlyCommentAndPosition(t *testing.T) {
	tokens, err := New([]byte("% comment\r42\r% second\r7")).All()
	if err != nil {
		t.Fatal(err)
	}
	if len(tokens) != 3 || tokens[0].Value != int64(42) || tokens[1].Value != int64(7) {
		t.Fatalf("unexpected tokens: %#v", tokens)
	}
	if tokens[0].Start.Line != 2 || tokens[1].Start.Line != 4 {
		t.Fatalf("CR-only line positions = %+v, %+v", tokens[0].Start, tokens[1].Start)
	}
}

func TestLexBinaryObjectSequenceSystemNameIndex(t *testing.T) {
	record := bosObject(3, 0xffff, 0x1234, false)
	tokens, err := New(bosNormal(128, 1, record, false)).All()
	if err != nil {
		t.Fatal(err)
	}
	seq := tokens[0].Value.(*BinaryObjectSequenceData)
	name, ok := seq.Objects[0].Value.(EncodedSystemName)
	if !ok || name.Index != 0x1234 || !name.Literal {
		t.Fatalf("system name = %#v", seq.Objects[0].Value)
	}
}

func TestLexBOSImmediatelyEvaluatedSystemNameIgnoresAttribute(t *testing.T) {
	payload := bosObject(6, 0xffff, 0x1234, false)
	second := bosObject(6, 0xffff, 0x1234, false)
	second[0] |= 0x80
	payload = append(payload, second...)

	tokens, err := New(bosNormal(128, 2, payload, false)).All()
	if err != nil {
		t.Fatal(err)
	}
	seq := tokens[0].Value.(*BinaryObjectSequenceData)
	for i, obj := range seq.Objects[:2] {
		name, ok := obj.Value.(EncodedSystemName)
		if !ok || name.Index != 0x1234 || name.Literal {
			t.Errorf("unresolved Type 6 object %d = %#v, want index 0x1234 without literal attribute", i, obj.Value)
		}
	}

	resolver := SystemNameResolverFunc(func(index uint32) (string, bool) {
		return "resolvedName", index == 0x1234
	})
	resolved, err := NewWithSystemNameResolver(bosNormal(128, 2, payload, false), resolver).All()
	if err != nil {
		t.Fatal(err)
	}
	resolvedSeq := resolved[0].Value.(*BinaryObjectSequenceData)
	for i, obj := range resolvedSeq.Objects[:2] {
		if obj.Value != "resolvedName" {
			t.Errorf("resolved Type 6 object %d = %#v, want resolvedName", i, obj.Value)
		}
	}
}

func TestLexBinaryLengthHeaderCRLFCrossesPayloadBoundary(t *testing.T) {
	// The final byte of the 16-bit big-endian length header is CR; the
	// first payload byte is LF. Position tracking must treat the adjacent
	// bytes as one physical CRLF even though they are consumed by separate reads.
	source := []byte{143, 0, 13, '\n', 'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i', 'j', 'k', 'l', 142, 1, '\r', 'x'}
	tokens, err := New(source).All()
	if err != nil {
		t.Fatalf("scan adjacent binary tokens: %v", err)
	}
	if len(tokens) != 4 {
		t.Fatalf("tokens = %#v, want two strings, name, EOF", tokens)
	}
	wantPayload := string([]byte{'\n', 'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i', 'j', 'k', 'l'})
	if tokens[0].Kind != String || tokens[0].Value != wantPayload {
		t.Errorf("first binary string = %#v, want payload %q", tokens[0], wantPayload)
	}
	if tokens[1].Kind != String || tokens[1].Value != "\r" {
		t.Errorf("second binary string = %#v, want CR string", tokens[1])
	}
	if tokens[1].Start != (Position{Offset: 16, Line: 2, Column: 13}) {
		t.Errorf("second binary token start = %+v, want 16 at 2:13", tokens[1].Start)
	}
	if tokens[2].Kind != Name || tokens[2].Value != "x" || tokens[2].Start != (Position{Offset: 19, Line: 3, Column: 1}) {
		t.Errorf("trailing name = %#v, want Name(x) at 19 / 3:1", tokens[2])
	}
	if tokens[3].Kind != EOF || tokens[3].End != (Position{Offset: 20, Line: 3, Column: 2}) {
		t.Errorf("EOF = %#v, want end at 20 / 3:2", tokens[3])
	}
}

func TestLexConsecutiveBinaryTokensAfterPayloadCRLFBoundary(t *testing.T) {
	// The first opaque payload ends in CR; the following LF is ordinary
	// inter-token whitespace. The next binary token and text name must
	// retain byte offsets and physical line/column positions.
	source := []byte{142, 1, '\r', '\n', 136, 7, 'x'}
	tokens, err := New(source).All()
	if err != nil {
		t.Fatalf("scan consecutive binary tokens: %v", err)
	}
	if len(tokens) != 4 {
		t.Fatalf("tokens = %#v, want two binary tokens, name, EOF", tokens)
	}
	if tokens[0].Kind != String || tokens[0].Value != "\r" || tokens[0].Start != (Position{Offset: 0, Line: 1, Column: 1}) || tokens[0].End != (Position{Offset: 3, Line: 2, Column: 1}) {
		t.Errorf("first binary token = %#v, want CR payload ending at 3 / 2:1", tokens[0])
	}
	if tokens[1].Kind != Integer || tokens[1].Value != int64(7) || tokens[1].Start != (Position{Offset: 4, Line: 2, Column: 1}) || tokens[1].End != (Position{Offset: 6, Line: 2, Column: 3}) {
		t.Errorf("second binary token = %#v, want integer 7 at 4 / 2:1 ending 6 / 2:3", tokens[1])
	}
	if tokens[2].Kind != Name || tokens[2].Value != "x" || tokens[2].Start != (Position{Offset: 6, Line: 2, Column: 3}) || tokens[2].End != (Position{Offset: 7, Line: 2, Column: 4}) {
		t.Errorf("following name = %#v, want x at 6 / 2:3 ending 7 / 2:4", tokens[2])
	}
	if tokens[3].Kind != EOF || tokens[3].Start != (Position{Offset: 7, Line: 2, Column: 4}) {
		t.Errorf("EOF = %#v, want position 7 / 2:4", tokens[3])
	}
}

func TestLexBinaryPayloadCRLFCrossesTokenBoundary(t *testing.T) {
	tokens, err := New([]byte{142, 1, '\r', '\n', 'x'}).All()
	if err != nil {
		t.Fatal(err)
	}
	if tokens[1].Kind != Name || tokens[1].Start.Line != 2 || tokens[1].Start.Column != 1 {
		t.Fatalf("following token position = %+v, want line 2 column 1", tokens[1].Start)
	}
}

func TestLexBinaryObjectSequenceRejectsReservedZeroNameLength(t *testing.T) {
	for _, encoding := range []struct {
		tokenType byte
		little    bool
	}{{128, false}, {129, true}, {130, false}, {131, true}} {
		for _, objectType := range []byte{3, 6} {
			t.Run(fmt.Sprintf("token-%d/object-%d", encoding.tokenType, objectType), func(t *testing.T) {
				source := bosNormal(encoding.tokenType, 1, bosObject(objectType, 0, 42, encoding.little), encoding.little)
				_, err := New(source).All()
				lexErr, ok := err.(*LexError)
				if !ok {
					t.Fatalf("error = %T (%v), want *LexError", err, err)
				}
				if !strings.Contains(lexErr.Message, "reserved name length 0") {
					t.Fatalf("error = %q, want reserved zero name length", lexErr.Message)
				}
			})
		}
	}
}

func TestLexBinaryObjectSequenceSharedNameTextReferences(t *testing.T) {
	for _, encoding := range []struct {
		tokenType byte
		little    bool
	}{{128, false}, {129, true}, {130, false}, {131, true}} {
		t.Run(fmt.Sprintf("token-%d", encoding.tokenType), func(t *testing.T) {
			payload := append(bosObject(3, 3, 24, encoding.little), bosObject(3, 3, 24, encoding.little)...)
			payload = append(payload, bosObject(6, 3, 24, encoding.little)...)
			payload = append(payload, 'f', 'o', 'o')
			tokens, err := New(bosNormal(encoding.tokenType, 3, payload, encoding.little)).All()
			if err != nil {
				t.Fatalf("lex shared name text: %v", err)
			}
			seq := tokens[0].Value.(*BinaryObjectSequenceData)
			if len(seq.Objects) != 3 {
				t.Fatalf("decoded object count = %d, want 3", len(seq.Objects))
			}
			for i, obj := range seq.Objects {
				if obj.Value != "foo" {
					t.Errorf("object %d value = %#v, want shared name text %q", i, obj.Value, "foo")
				}
			}
		})
	}
}

func TestLexBinaryObjectSequenceCrossTypeSharedPayload(t *testing.T) {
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
			// Name and String records intentionally share the same trailing
			// data range. The object-record area must still end at offset 16.
			payload := bosObject(3, 3, 16, encoding.little)
			payload = append(payload, bosObject(5, 3, 16, encoding.little)...)
			payload = append(payload, 'f', 'o', 'o')

			source := bosNormal(encoding.tokenType, 2, payload, encoding.little)
			tokens, err := New(source).All()
			if err != nil {
				t.Fatalf("decode cross-type shared payload: %v", err)
			}
			if len(tokens) != 2 || tokens[0].Kind != BinaryObjectSequence || tokens[1].Kind != EOF {
				t.Fatalf("tokens = %#v, want BOS token followed by EOF", tokens)
			}

			seq, ok := tokens[0].Value.(*BinaryObjectSequenceData)
			if !ok {
				t.Fatalf("BOS value type = %T, want *BinaryObjectSequenceData", tokens[0].Value)
			}
			if seq.TokenType != encoding.tokenType || seq.TopLevelCount != 2 || seq.TotalSize != len(payload)+4 {
				t.Fatalf("sequence metadata = %#v", seq)
			}
			if len(seq.Objects) != 2 {
				t.Fatalf("decoded object count = %d, want 2", len(seq.Objects))
			}
			if seq.Objects[0].Type != 3 || seq.Objects[0].Value != "foo" {
				t.Errorf("Name object = %#v, want type 3 value %q", seq.Objects[0], "foo")
			}
			if seq.Objects[1].Type != 5 || seq.Objects[1].Value != "foo" {
				t.Errorf("String object = %#v, want type 5 value %q", seq.Objects[1], "foo")
			}
			if tokens[0].End.Offset != len(source) || tokens[1].Start.Offset != len(source) {
				t.Errorf("BOS/EOF offsets = %d/%d, want %d", tokens[0].End.Offset, tokens[1].Start.Offset, len(source))
			}
		})
	}
}

func TestLexBinaryObjectSequenceRemainingObjectTypes(t *testing.T) {
	tests := []struct {
		name       string
		object     []byte
		data       []byte
		want       any
		objectType byte
	}{
		{"null", bosObject(0, 0, 0, false), nil, nil, 0},
		{"real-ieee", bosObject(2, 0, 0x3fc00000, false), nil, float64(1.5), 2},
		{"real-fixed", bosObject(2, 2, 6, false), nil, float64(1.5), 2},
		{"immediately-evaluated-name", bosObject(6, 3, 8, false), []byte("foo"), "foo", 6},
		{"empty-string", bosObject(5, 0, 0xffffffff, false), nil, "", 5},
		{"empty-array", bosObject(9, 0, 0xffffffff, false), nil, BinaryArrayReference{}, 9},
		{"mark", bosObject(10, 0, 0, false), nil, nil, 10},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payload := append([]byte(nil), tt.object...)
			payload = append(payload, tt.data...)
			tokens, err := New(bosNormal(128, 1, payload, false)).All()
			if err != nil {
				t.Fatal(err)
			}
			seq := tokens[0].Value.(*BinaryObjectSequenceData)
			obj := seq.Objects[0]
			if obj.Value != tt.want || obj.Type != tt.objectType {
				t.Fatalf("object = %#v, want value %#v", obj, tt.want)
			}
			if tt.objectType == 9 {
				if ref, ok := obj.Value.(BinaryArrayReference); !ok || ref.Length != 0 {
					t.Fatalf("empty array ref = %#v", obj.Value)
				}
			}
		})
	}
}

func TestLexBinaryObjectSequenceObjectTypeAndExecutableByteDomainExhaustive(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-ieee", 128, false},
		{"little-ieee", 129, true},
		{"big-native", 130, false},
		{"little-native", 131, true},
	}
	const systemNameIndex = uint32(0xfedcba98)

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			for rawType := 0; rawType <= 0xff; rawType++ {
				code := byte(rawType) & 0x7f
				executable := byte(rawType)&0x80 != 0
				length := uint16(0)
				value := uint32(0)
				switch code {
				case 3, 6:
					length = 0xffff // system-name-table sentinel
					value = systemNameIndex
				case 5, 9:
					// Empty strings and arrays disregard the value field.
					value = ^uint32(0)
				}
				record := bosObject(code, length, value, encoding.little)
				record[0] = byte(rawType)
				token, err := New(bosNormal(encoding.tokenType, 1, record, encoding.little)).Next()

				valid := code == 0 || code == 1 || code == 2 || code == 3 ||
					code == 4 || code == 5 || code == 6 || code == 9 || code == 10
				if !valid {
					if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("undefined type code %d", code)) {
						t.Fatalf("record type byte 0x%02x error = %v, want undefined type code %d", rawType, err, code)
					}
					continue
				}
				if err != nil {
					t.Fatalf("valid record type byte 0x%02x rejected: %v", rawType, err)
				}
				sequence, ok := token.Value.(*BinaryObjectSequenceData)
				if token.Kind != BinaryObjectSequence || !ok || len(sequence.Objects) != 1 {
					t.Fatalf("record type byte 0x%02x token = %#v, want one-object BOS", rawType, token)
				}
				object := sequence.Objects[0]
				if object.Type != code || object.Executable != executable {
					t.Fatalf("record type byte 0x%02x metadata = type %d executable %t", rawType, object.Type, object.Executable)
				}

				var want any
				switch code {
				case 0, 10:
					want = nil
				case 1:
					want = int64(0)
				case 2:
					want = float64(0)
				case 3:
					want = EncodedSystemName{Index: systemNameIndex, Literal: !executable}
				case 4:
					want = false
				case 5:
					want = ""
				case 6:
					want = EncodedSystemName{Index: systemNameIndex, Literal: false}
				case 9:
					want = BinaryArrayReference{}
				}
				if object.Value != want {
					t.Errorf("record type byte 0x%02x value = %#v, want %#v", rawType, object.Value, want)
				}
			}
		})
	}
}

func TestLexBinaryObjectSequenceNormalHeaderTopLevelCountByteDomainExhaustive(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-ieee", 128, false},
		{"little-ieee", 129, true},
		{"big-native", 130, false},
		{"little-native", 131, true},
	}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			for count := 1; count <= 0xff; count++ {
				payload := make([]byte, count*8)
				for i := 0; i < count; i++ {
					copy(payload[i*8:], bosObject(1, 0, uint32(i), encoding.little))
				}
				source := bosNormal(encoding.tokenType, byte(count), payload, encoding.little)
				tokens, err := New(source).All()
				if err != nil {
					t.Fatalf("normal-header top-level count %d rejected: %v", count, err)
				}
				if len(tokens) != 2 || tokens[0].Kind != BinaryObjectSequence || tokens[1].Kind != EOF {
					t.Fatalf("top-level count %d tokens = %#v, want BOS token followed by EOF", count, tokens)
				}
				sequence, ok := tokens[0].Value.(*BinaryObjectSequenceData)
				if !ok || sequence.TopLevelCount != count || len(sequence.Objects) != count {
					t.Fatalf("top-level count %d metadata = %#v, want %d objects", count, tokens[0].Value, count)
				}
				for i, object := range sequence.Objects {
					if object.Type != 1 || object.Value != int64(i) {
						t.Fatalf("top-level count %d object %d = %#v, want integer %d", count, i, object, i)
					}
				}
			}
		})
	}
}

func TestLexBinaryObjectSequenceNormalHeaderDeclaredSizeFieldDomainExhaustive(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-ieee", 128, false},
		{"little-ieee", 129, true},
		{"big-native", 130, false},
		{"little-native", 131, true},
	}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			for declaredSize := 0; declaredSize <= 0xffff; declaredSize++ {
				record := bosObject(1, 0, 42, encoding.little)
				source := bosNormal(encoding.tokenType, 1, record, encoding.little)
				if encoding.little {
					binary.LittleEndian.PutUint16(source[2:4], uint16(declaredSize))
				} else {
					binary.BigEndian.PutUint16(source[2:4], uint16(declaredSize))
				}

				lexer := New(source)
				token, err := lexer.Next()
				if declaredSize == len(source) {
					if err != nil {
						t.Fatalf("declared size %d rejected: %v", declaredSize, err)
					}
					sequence, ok := token.Value.(*BinaryObjectSequenceData)
					if token.Kind != BinaryObjectSequence || !ok ||
						sequence.HeaderSize != 4 || sequence.TotalSize != declaredSize ||
						sequence.TopLevelCount != 1 || len(sequence.Objects) != 1 ||
						sequence.Objects[0].Type != 1 || sequence.Objects[0].Value != int64(42) {
						t.Fatalf("declared size %d decoded token = %#v, want one integer object 42", declaredSize, token)
					}
					if token.Start != (Position{Offset: 0, Line: 1, Column: 1}) ||
						token.End != (Position{Offset: declaredSize, Line: 1, Column: declaredSize + 1}) {
						t.Fatalf("declared size %d token span = %+v..%+v", declaredSize, token.Start, token.End)
					}
					eof, eofErr := lexer.Next()
					if eofErr != nil || eof.Kind != EOF || eof.Start.Offset != declaredSize {
						t.Fatalf("declared size %d EOF = %#v, error = %v", declaredSize, eof, eofErr)
					}
					continue
				}

				want := ""
				switch {
				case declaredSize < 4:
					want = "sequence length is smaller than its header"
				case declaredSize < len(source):
					want = "top-level object count exceeds sequence bounds"
				default:
					want = "extended sequence length exceeds input size"
				}
				var lexErr *LexError
				if !errors.As(err, &lexErr) || !strings.Contains(lexErr.Message, want) {
					t.Fatalf("declared size field 0x%04x error = %v, want %q", declaredSize, err, want)
				}
				if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
					t.Errorf("declared size field 0x%04x error position = %+v, want BOS start", declaredSize, lexErr.Position)
				}
				if lexer.off != 4 {
					t.Errorf("declared size field 0x%04x cursor = %d, want 4 at payload start", declaredSize, lexer.off)
				}
			}
		})
	}
}

func TestDecodeBinaryObjectSequenceRejectsMultiObjectFirstRecordReservedByte(t *testing.T) {
	for _, encoding := range []struct {
		name   string
		typ    byte
		little bool
	}{
		{name: "big-ieee", typ: 128},
		{name: "little-ieee", typ: 129, little: true},
		{name: "big-native", typ: 130},
		{name: "little-native", typ: 131, little: true},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			payload := []byte{
				1, 1, 0, 0, 0, 0, 0, 0,
				1, 0, 0, 0, 0, 0, 0, 1,
			}
			sequence, err := decodeBinaryObjectSequence(encoding.typ, 2, len(payload)+4, payload, encoding.little, nil)
			if err == nil || !strings.Contains(err.Error(), "object 0 has non-zero unused tag byte") {
				t.Fatalf("decode result = (%#v, %v), want first-record reserved-byte rejection", sequence, err)
			}
		})
	}
}

func TestLexBinaryObjectSequenceRecordTagByteDomainExhaustive(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-ieee", 128, false},
		{"little-ieee", 129, true},
		{"big-native", 130, false},
		{"little-native", 131, true},
	}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			for tag := 0; tag <= 0xff; tag++ {
				t.Run(fmt.Sprintf("top-level-tag-%02x", tag), func(t *testing.T) {
					payload := append(
						bosObject(1, 0, 17, encoding.little),
						bosObject(1, 0, 23, encoding.little)...,
					)
					payload[1] = byte(tag)
					tokens, err := New(bosNormal(encoding.tokenType, 1, payload, encoding.little)).All()
					if err != nil {
						t.Fatalf("single-object top-level tag 0x%02x rejected: %v", tag, err)
					}
					if len(tokens) != 2 || tokens[0].Kind != BinaryObjectSequence || tokens[1].Kind != EOF {
						t.Fatalf("single-object top-level tag 0x%02x tokens = %#v, want BOS followed by EOF", tag, tokens)
					}
					sequence, ok := tokens[0].Value.(*BinaryObjectSequenceData)
					if !ok || sequence.Tag != byte(tag) || sequence.TopLevelCount != 1 || len(sequence.Objects) != 2 ||
						sequence.Objects[0].Value != int64(17) || sequence.Objects[1].Value != int64(23) {
						t.Fatalf("top-level tag 0x%02x sequence = %#v, want tag preserved and two integer records", tag, tokens[0].Value)
					}
				})

				t.Run(fmt.Sprintf("subsidiary-tag-%02x", tag), func(t *testing.T) {
					payload := append(
						bosObject(9, 1, 8, encoding.little),
						bosObject(1, 0, 23, encoding.little)...,
					)
					payload[9] = byte(tag)
					lexer := New(bosNormal(encoding.tokenType, 1, payload, encoding.little))
					token, err := lexer.Next()
					if tag == 0 {
						if err != nil {
							t.Fatalf("zero subsidiary tag rejected: %v", err)
						}
						sequence, ok := token.Value.(*BinaryObjectSequenceData)
						if token.Kind != BinaryObjectSequence || !ok || sequence.Tag != 0 ||
							len(sequence.Objects) != 2 ||
							sequence.Objects[0].Value != (BinaryArrayReference{Offset: 1, Length: 1}) ||
							sequence.Objects[1].Value != int64(23) {
							t.Fatalf("zero subsidiary tag decoded token = %#v", token)
						}
						return
					}
					var lexErr *LexError
					if !errors.As(err, &lexErr) || !strings.Contains(lexErr.Message, "object 1 has non-zero unused tag byte") {
						t.Fatalf("subsidiary tag 0x%02x error = %v, want unused-tag LexError", tag, err)
					}
					if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
						t.Errorf("subsidiary tag 0x%02x error position = %+v, want BOS start", tag, lexErr.Position)
					}
					if lexer.off != 4 {
						t.Errorf("subsidiary tag 0x%02x cursor = %d, want payload start 4", tag, lexer.off)
					}
				})
			}
		})
	}
}

func TestLexBinaryObjectSequenceRecordTypeByteDomainExhaustive(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-ieee", 128, false},
		{"little-ieee", 129, true},
		{"big-native", 130, false},
		{"little-native", 131, true},
	}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			for rawType := 0; rawType <= 0xff; rawType++ {
				t.Run(fmt.Sprintf("record-type-%02x", rawType), func(t *testing.T) {
					typeCode := byte(rawType) & 0x7f
					executable := byte(rawType)&0x80 != 0
					var length uint16
					var value uint32
					valid := true
					wantError := ""

					switch typeCode {
					case 0: // null
						wantError = "non-zero unused null fields"
					case 1: // integer
					case 2: // IEEE/native real
					case 3, 6: // system name
						length = 0xffff
						value = 0xffffffff
					case 4: // boolean
						value = uint32(rawType & 1)
						wantError = "invalid boolean fields"
					case 5: // empty string; value field is ignored
						value = 0xffffffff
					case 9: // empty array; value field is ignored
						length = 0
						value = 0xffffffff
					case 10: // mark
						wantError = "non-zero unused mark fields"
					default:
						valid = false
						wantError = fmt.Sprintf("undefined type code %d", typeCode)
					}

					if typeCode == 0 || typeCode == 10 {
						value = 0
					}
					if typeCode == 4 && value > 1 {
						valid = false
					}
					if typeCode != 0 && typeCode != 1 && typeCode != 2 &&
						typeCode != 3 && typeCode != 4 && typeCode != 5 &&
						typeCode != 6 && typeCode != 9 && typeCode != 10 {
						valid = false
					}

					record := bosObject(byte(rawType), length, value, encoding.little)
					source := bosNormal(encoding.tokenType, 1, record, encoding.little)
					lexer := New(source)
					token, err := lexer.Next()
					if !valid {
						var lexErr *LexError
						if !errors.As(err, &lexErr) || !strings.Contains(lexErr.Message, wantError) {
							t.Fatalf("record type byte 0x%02x error = %v, want %q", rawType, err, wantError)
						}
						if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) || lexer.off != 4 {
							t.Fatalf("record type byte 0x%02x error position/cursor = %+v/%d", rawType, lexErr.Position, lexer.off)
						}
						return
					}
					if err != nil {
						t.Fatalf("record type byte 0x%02x rejected: %v", rawType, err)
					}
					sequence, ok := token.Value.(*BinaryObjectSequenceData)
					if token.Kind != BinaryObjectSequence || !ok || len(sequence.Objects) != 1 {
						t.Fatalf("record type byte 0x%02x token = %#v", rawType, token)
					}
					object := sequence.Objects[0]
					if object.Type != typeCode || object.Executable != executable {
						t.Fatalf("record type byte 0x%02x decoded type/executable = %d/%t", rawType, object.Type, object.Executable)
					}
					if typeCode == 1 && object.Value != int64(0) {
						t.Fatalf("integer type byte 0x%02x value = %#v", rawType, object.Value)
					}
					if typeCode == 4 && object.Value != (value == 1) {
						t.Fatalf("boolean type byte 0x%02x value = %#v", rawType, object.Value)
					}
					if typeCode == 5 && object.Value != "" {
						t.Fatalf("empty string type byte 0x%02x value = %#v", rawType, object.Value)
					}
					if typeCode == 9 && object.Value != (BinaryArrayReference{}) {
						t.Fatalf("empty array type byte 0x%02x value = %#v", rawType, object.Value)
					}
				})
			}
		})
	}
}

func TestLexBinaryObjectSequenceExtendedHeaderSizeByteLanesExhaustive(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-ieee", 128, false},
		{"little-ieee", 129, true},
		{"big-native", 130, false},
		{"little-native", 131, true},
	}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			check := func(size uint32) {
				t.Helper()
				source := []byte{encoding.tokenType, 0, 0, 1, 0, 0, 0, 0}
				if encoding.little {
					binary.LittleEndian.PutUint32(source[4:8], size)
				} else {
					binary.BigEndian.PutUint32(source[4:8], size)
				}
				lexer := New(source)
				_, err := lexer.Next()

				want := "extended sequence length exceeds input size"
				if size < 8 {
					want = "sequence length is smaller than its header"
				} else if size == 8 {
					want = "top-level object count exceeds sequence bounds"
				}
				var lexErr *LexError
				if !errors.As(err, &lexErr) || !strings.Contains(lexErr.Message, want) {
					t.Fatalf("extended size 0x%08x error = %T %v, want %q", size, err, err, want)
				}
				if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) || lexer.off != 8 {
					t.Fatalf("extended size 0x%08x error position/cursor = %+v/%d", size, lexErr.Position, lexer.off)
				}
			}

			for lane := 0; lane < 4; lane++ {
				for value := 0; value <= 0xff; value++ {
					check(uint32(value) << (8 * lane))
				}
			}
			for _, size := range []uint32{
				0, 1, 7, 8, 9, 15, 16,
				0x00000100, 0x00000108,
				0x01000000, 0x01000008,
				0x7fffffff, 0x80000000, 0xfffffffe, 0xffffffff,
			} {
				check(size)
			}
		})
	}
}

func TestLexBinaryObjectSequenceExtendedHeaderTopLevelCountFieldDomainExhaustive(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-ieee", 128, false},
		{"little-ieee", 129, true},
		{"big-native", 130, false},
		{"little-native", 131, true},
	}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			for count := 0; count <= 0xffff; count++ {
				source := []byte{encoding.tokenType, 0, 0, 0, 0, 0, 0, 16}
				if encoding.little {
					binary.LittleEndian.PutUint16(source[2:4], uint16(count))
					binary.LittleEndian.PutUint32(source[4:8], 16)
				} else {
					binary.BigEndian.PutUint16(source[2:4], uint16(count))
					binary.BigEndian.PutUint32(source[4:8], 16)
				}
				source = append(source, bosObject(1, 0, 42, encoding.little)...)

				tokens, err := New(source).All()
				if count == 1 {
					if err != nil {
						t.Fatalf("valid extended count 1 rejected: %v", err)
					}
					if len(tokens) != 2 || tokens[0].Kind != BinaryObjectSequence || tokens[1].Kind != EOF {
						t.Fatalf("count 1 tokens = %#v, want BOS and EOF", tokens)
					}
					sequence, ok := tokens[0].Value.(*BinaryObjectSequenceData)
					if !ok || sequence.TopLevelCount != 1 || len(sequence.Objects) != 1 || sequence.Objects[0].Value != int64(42) {
						t.Fatalf("count 1 sequence = %#v, want one integer object 42", tokens[0].Value)
					}
					continue
				}

				if err == nil {
					t.Fatalf("extended count field 0x%04x accepted with only one top-level record", count)
				}
				var lexErr *LexError
				if !errors.As(err, &lexErr) {
					t.Fatalf("count field 0x%04x error = %T, want *LexError: %v", count, err, err)
				}
				want := "top-level object count must be non-zero"
				if count != 0 {
					want = "top-level object count exceeds sequence bounds"
				}
				if !strings.Contains(lexErr.Message, want) {
					t.Fatalf("count field 0x%04x error = %q, want %q", count, lexErr.Message, want)
				}
			}
		})
	}
}

func TestLexBinaryObjectSequenceRejectsExtendedHeaderErrors(t *testing.T) {
	for _, source := range [][]byte{
		{128, 0, 0, 1, 0, 0},
		{129, 0, 1, 0, 7, 0, 0, 0},
		{128, 0, 1, 0, 0, 0, 0, 8},
	} {
		if _, err := New(source).All(); err == nil {
			t.Errorf("expected extended header error for %v", source)
		}
	}
}

func TestLexBinaryObjectSequenceAccepts32BitFixedPointScaleBoundary(t *testing.T) {
	for _, scale := range []uint16{1, 31} {
		source := bosNormal(128, 1, bosObject(2, scale, 7, false), false)
		tokens, err := New(source).All()
		if err != nil {
			t.Fatalf("scale %d: %v", scale, err)
		}
		got := tokens[0].Value.(*BinaryObjectSequenceData).Objects[0].Value
		want := math.Ldexp(7, -int(scale))
		if got != want {
			t.Errorf("scale %d = %v, want %v", scale, got, want)
		}
	}
}

func TestLexBinaryObjectSequenceParsesEntireRecordRegion(t *testing.T) {
	// The second record is subsidiary data even though the top-level object
	// does not reference it; the token's record region is still contiguous.
	payload := append(bosObject(1, 0, 7, false), bosObject(4, 0, 1, false)...)
	tokens, err := New(bosNormal(128, 1, payload, false)).All()
	if err != nil {
		t.Fatal(err)
	}
	seq := tokens[0].Value.(*BinaryObjectSequenceData)
	if len(seq.Objects) != 2 || seq.Objects[1].Value != true {
		t.Fatalf("decoded records = %#v", seq.Objects)
	}
}

func TestLexBinaryObjectSequenceRejectsPartialRecordRegion(t *testing.T) {
	payload := append(bosObject(1, 0, 7, false), 0xff)
	if _, err := New(bosNormal(128, 1, payload, false)).All(); err == nil {
		t.Fatal("expected trailing partial object record to be rejected")
	}
}

func TestLexBinaryObjectSequenceAcceptsUnalignedStringOffset(t *testing.T) {
	payload := bosObject(5, 1, 9, false)
	payload = append(payload, 0, 'x', 'y')
	tokens, err := New(bosNormal(128, 1, payload, false)).All()
	if err != nil {
		t.Fatalf("unaligned string offset was rejected: %v", err)
	}
	sequence := tokens[0].Value.(*BinaryObjectSequenceData)
	if got := sequence.Objects[0].Value; got != "x" {
		t.Fatalf("string value = %#v, want %q", got, "x")
	}
}

func TestLexBinaryObjectSequenceNativeRealUsesHostFormat(t *testing.T) {
	for _, tt := range []struct {
		tokenType byte
		little    bool
	}{{130, false}, {131, true}} {
		record := bosObject(2, 0, 0, tt.little)
		binary.NativeEndian.PutUint32(record[4:], math.Float32bits(1.5))
		tokens, err := New(bosNormal(tt.tokenType, 1, record, tt.little)).All()
		if err != nil {
			t.Fatalf("type %d: %v", tt.tokenType, err)
		}
		got := tokens[0].Value.(*BinaryObjectSequenceData).Objects[0].Value
		if got != float64(1.5) {
			t.Errorf("type %d native real = %v, want 1.5", tt.tokenType, got)
		}
	}
}

func TestLexBinaryObjectSequenceImmediatelyEvaluatedSystemNameIgnoresAttribute(t *testing.T) {
	record := bosObject(6, 0xffff, 42, false)
	tokens, err := New(bosNormal(128, 1, record, false)).All()
	if err != nil {
		t.Fatal(err)
	}
	name := tokens[0].Value.(*BinaryObjectSequenceData).Objects[0].Value.(EncodedSystemName)
	if name.Index != 42 || name.Literal {
		t.Fatalf("immediately evaluated system name = %#v; literal/executable attribute must be disregarded", name)
	}
}

func TestLexBinaryObjectSequenceExtendedHeaderLargeTopLevelArray(t *testing.T) {
	const count = 256
	payload := make([]byte, count*8)
	for i := 0; i < count; i++ {
		copy(payload[i*8:], bosObject(1, 0, uint32(i), true))
	}
	source := []byte{129, 0, 0, 1, 8, 8, 0, 0}
	source = append(source, payload...)
	tokens, err := New(source).All()
	if err != nil {
		t.Fatal(err)
	}
	seq := tokens[0].Value.(*BinaryObjectSequenceData)
	if seq.TopLevelCount != count || len(seq.Objects) != count || seq.Objects[count-1].Value != int64(count-1) {
		t.Fatalf("extended large sequence: top=%d records=%d last=%#v", seq.TopLevelCount, len(seq.Objects), seq.Objects[len(seq.Objects)-1])
	}
}

func TestLexEncodedSystemNamesWithResolver(t *testing.T) {
	resolver := SystemNameResolverFunc(func(index uint32) (string, bool) {
		names := []string{"add", "currentfile"}
		if index >= uint32(len(names)) {
			return "", false
		}
		return names[index], true
	})
	for _, tt := range []struct {
		typ   byte
		kind  Kind
		value string
		index byte
	}{
		{145, LiteralName, "add", 0},
		{146, Name, "currentfile", 1},
	} {
		tokens, err := NewWithSystemNameResolver([]byte{tt.typ, tt.index}, resolver).All()
		if err != nil {
			t.Fatal(err)
		}
		if tokens[0].Kind != tt.kind || tokens[0].Value != tt.value {
			t.Errorf("type %d token = %#v; want %s %q", tt.typ, tokens[0], tt.kind, tt.value)
		}
	}
	if _, err := NewWithSystemNameResolver([]byte{146, 2}, resolver).All(); err == nil {
		t.Fatal("expected unknown system-name index to fail")
	}
}

func TestLexBinaryObjectSequenceResolvesSystemNameReferences(t *testing.T) {
	resolver := SystemNameResolverFunc(func(index uint32) (string, bool) {
		names := []string{"add", "currentfile", "pop"}
		if index >= uint32(len(names)) {
			return "", false
		}
		return names[index], true
	})
	payload := bosObject(3, 0xffff, 0, false)
	executable := bosObject(3, 0xffff, 1, false)
	executable[0] |= 0x80
	immediate := bosObject(6, 0xffff, 2, false) // attribute bit is disregarded for type 6.
	payload = append(payload, executable...)
	payload = append(payload, immediate...)
	tokens, err := NewWithSystemNameResolver(bosNormal(128, 3, payload, false), resolver).All()
	if err != nil {
		t.Fatal(err)
	}
	seq := tokens[0].Value.(*BinaryObjectSequenceData)
	if seq.Objects[0].Value != "add" || seq.Objects[1].Value != "currentfile" || seq.Objects[2].Value != "pop" {
		t.Fatalf("resolved object values = %#v", seq.Objects)
	}
}

func TestLexBinaryObjectSequenceResolverPreservesInt32IndexBoundary(t *testing.T) {
	const maxIndex = uint32(0x7fffffff)
	for _, objectType := range []byte{3, 6} {
		t.Run(fmt.Sprintf("type-%d", objectType), func(t *testing.T) {
			called := false
			resolver := SystemNameResolverFunc(func(index uint32) (string, bool) {
				called = true
				if index != maxIndex {
					t.Fatalf("resolver index = %d, want %d", index, maxIndex)
				}
				return "boundaryName", true
			})
			record := bosObject(objectType, 0xffff, maxIndex, false)
			record[0] |= 0x80
			tokens, err := NewWithSystemNameResolver(bosNormal(128, 1, record, false), resolver).All()
			if err != nil {
				t.Fatalf("resolve maximum non-negative int32 index: %v", err)
			}
			if !called {
				t.Fatal("system-name resolver was not called")
			}
			seq := tokens[0].Value.(*BinaryObjectSequenceData)
			if seq.Objects[0].Value != "boundaryName" {
				t.Fatalf("resolved value = %#v, want boundaryName", seq.Objects[0].Value)
			}
		})
	}
}

func TestLexBinaryObjectSequencePreservesUnresolvedUnsignedSystemNameIndex(t *testing.T) {
	const index = uint32(0xffffffff)
	tokens, err := New(bosNormal(128, 1, bosObject(3, 0xffff, index, false), false)).All()
	if err != nil {
		t.Fatalf("decode unresolved unsigned system-name index: %v", err)
	}
	seq := tokens[0].Value.(*BinaryObjectSequenceData)
	want := EncodedSystemName{Index: index, Literal: true}
	if got := seq.Objects[0].Value; got != want {
		t.Fatalf("unresolved system-name value = %#v, want %#v", got, want)
	}
}

func TestLexBinaryObjectSequenceResolvesFullUint32SystemNameIndices(t *testing.T) {
	for _, rawIndex := range []uint32{0x80000000, 0xffffffff} {
		for _, objectType := range []byte{3, 6} {
			t.Run(fmt.Sprintf("type-%d/index-%08x", objectType, rawIndex), func(t *testing.T) {
				called := false
				resolver := SystemNameResolverFunc(func(index uint32) (string, bool) {
					called = true
					if index != rawIndex {
						t.Fatalf("resolver index = %#08x, want %#08x", index, rawIndex)
					}
					return "highIndexName", true
				})
				record := bosObject(objectType, 0xffff, rawIndex, false)
				tokens, err := NewWithSystemNameResolver(bosNormal(128, 1, record, false), resolver).All()
				if err != nil {
					t.Fatalf("resolve unsigned system-name index %#08x: %v", rawIndex, err)
				}
				if !called {
					t.Fatal("system-name resolver was not called")
				}
				seq := tokens[0].Value.(*BinaryObjectSequenceData)
				if seq.Objects[0].Value != "highIndexName" {
					t.Fatalf("resolved value = %#v, want highIndexName", seq.Objects[0].Value)
				}
			})
		}
	}
}

func TestLexBinaryObjectSequenceRejectsUnknownResolvedSystemName(t *testing.T) {
	resolver := SystemNameResolverFunc(func(index uint32) (string, bool) {
		if index == 1 {
			return "add", true
		}
		return "", false
	})
	record := bosObject(3, 0xffff, 2, false)
	if _, err := NewWithSystemNameResolver(bosNormal(128, 1, record, false), resolver).All(); err == nil {
		t.Fatal("expected unknown BOS system-name index to fail")
	}
}

func TestLexNilSystemNameResolverFailsWithoutPanic(t *testing.T) {
	var resolver SystemNameResolverFunc
	for _, tokenType := range []byte{145, 146} {
		t.Run(fmt.Sprintf("token-%d", tokenType), func(t *testing.T) {
			_, err := NewWithSystemNameResolver([]byte{tokenType, 0}, resolver).All()
			var lexErr *LexError
			if !errors.As(err, &lexErr) {
				t.Fatalf("All() error = %T (%v), want *LexError", err, err)
			}
			if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
				t.Errorf("error position = %+v, want encoded-name start", lexErr.Position)
			}
			if lexErr.Message != "undefined system name index 0" {
				t.Errorf("error message = %q, want undefined system name index 0", lexErr.Message)
			}
		})
	}
}

func TestLexBinaryObjectSequenceExtendedHeaderLargeByteLength(t *testing.T) {
	const count = 8192
	payload := make([]byte, count*8)
	for i := 0; i < count; i++ {
		record := bosObject(1, 0, uint32(i), false)
		copy(payload[i*8:], record)
	}
	// 8-byte extended header, 8192 top-level records, 65544 bytes total.
	source := []byte{128, 0, 0x20, 0, 0, 1, 0, 8}
	source = append(source, payload...)
	tokens, err := New(source).All()
	if err != nil {
		t.Fatal(err)
	}
	seq := tokens[0].Value.(*BinaryObjectSequenceData)
	if seq.TotalSize != 65544 || seq.TopLevelCount != count || len(seq.Objects) != count {
		t.Fatalf("extended sequence: size=%d top=%d records=%d", seq.TotalSize, seq.TopLevelCount, len(seq.Objects))
	}
}

func TestLexBinaryObjectSequencePreservesTopLevelTag(t *testing.T) {
	for _, encoding := range []struct {
		tokenType byte
		little    bool
	}{{128, false}, {129, true}, {130, false}, {131, true}} {
		t.Run(fmt.Sprintf("token-%d", encoding.tokenType), func(t *testing.T) {
			for tag := 0; tag <= 255; tag++ {
				payload := bosObject(1, 0, 42, encoding.little)
				payload[1] = byte(tag)
				tokens, err := New(bosNormal(encoding.tokenType, 1, payload, encoding.little)).All()
				if err != nil {
					t.Fatalf("tag %d: decode BOS: %v", tag, err)
				}
				if len(tokens) != 2 || tokens[0].Kind != BinaryObjectSequence || tokens[1].Kind != EOF {
					t.Fatalf("tag %d: tokens = %#v, want BOS and EOF", tag, tokens)
				}
				seq := tokens[0].Value.(*BinaryObjectSequenceData)
				if seq.Tag != byte(tag) {
					t.Fatalf("sequence tag = %d, want %d", seq.Tag, tag)
				}
				if seq.Objects[0].Value != int64(42) {
					t.Fatalf("tag %d changed top-level object: %#v", tag, seq.Objects[0])
				}
			}
		})
	}
}

func TestLexBinaryObjectSequenceExtendedHeaderTagSemantics(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{name: "big-ieee", tokenType: 128},
		{name: "little-ieee", tokenType: 129, little: true},
		{name: "big-native", tokenType: 130},
		{name: "little-native", tokenType: 131, little: true},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			makeHeader := func(count uint16, total uint32, payload []byte) []byte {
				header := []byte{encoding.tokenType, 0, 0, 0, 0, 0, 0, 0}
				if encoding.little {
					binary.LittleEndian.PutUint16(header[2:4], count)
					binary.LittleEndian.PutUint32(header[4:8], total)
				} else {
					binary.BigEndian.PutUint16(header[2:4], count)
					binary.BigEndian.PutUint32(header[4:8], total)
				}
				return append(header, payload...)
			}

			single := bosObject(1, 0, 42, encoding.little)
			single[1] = 0xa5
			tokens, err := New(makeHeader(1, 16, single)).All()
			if err != nil {
				t.Fatalf("single-root extended header with tag: %v", err)
			}
			seq := tokens[0].Value.(*BinaryObjectSequenceData)
			if seq.Tag != 0xa5 || seq.TopLevelCount != 1 || seq.Objects[0].Value != int64(42) {
				t.Fatalf("single-root extended metadata = %#v", seq)
			}

			multiple := append(
				bosObject(1, 0, 42, encoding.little),
				bosObject(1, 0, 43, encoding.little)...,
			)
			multiple[1] = 0xa5
			if _, err := New(makeHeader(2, 24, multiple)).All(); err == nil ||
				!strings.Contains(err.Error(), "object 0 has non-zero unused tag byte") {
				t.Fatalf("multi-root extended header error = %v, want reserved-byte rejection", err)
			}
		})
	}
}

func TestLexBinaryObjectSequenceTagOnlyForSingleTopLevelObject(t *testing.T) {
	for _, encoding := range []struct {
		tokenType byte
		little    bool
	}{{128, false}, {129, true}, {130, false}, {131, true}} {
		t.Run(fmt.Sprintf("token-%d", encoding.tokenType), func(t *testing.T) {
			first := bosObject(1, 0, 42, encoding.little)
			second := bosObject(1, 0, 43, encoding.little)
			payload := append(first, second...)

			// A multi-object top-level array has no printobject/writeobject
			// tag slot: its first record's second byte is an unused field.
			payload[1] = 1
			if _, err := New(bosNormal(encoding.tokenType, 2, payload, encoding.little)).All(); err == nil {
				t.Fatal("nonzero unused byte on a multi-object top-level array must be rejected")
			} else {
				var lexErr *LexError
				if !errors.As(err, &lexErr) || !strings.Contains(lexErr.Message, "object 0 has non-zero unused tag byte") {
					t.Fatalf("multi-object root reserved-byte error = %v, want positioned unused-tag LexError", err)
				}
			}

			payload[1] = 0
			tokens, err := New(bosNormal(encoding.tokenType, 2, payload, encoding.little)).All()
			if err != nil {
				t.Fatalf("zero unused byte on multi-object top-level array: %v", err)
			}
			seq := tokens[0].Value.(*BinaryObjectSequenceData)
			if seq.Tag != 0 || seq.TopLevelCount != 2 || len(seq.Objects) != 2 {
				t.Fatalf("multi-object sequence metadata = %#v", seq)
			}
		})
	}
}

func TestLexBinaryObjectSequenceRejectsNonzeroSubsidiaryTagByte(t *testing.T) {
	for _, encoding := range []struct {
		tokenType byte
		little    bool
	}{{128, false}, {129, true}, {130, false}, {131, true}} {
		t.Run(fmt.Sprintf("token-%d", encoding.tokenType), func(t *testing.T) {
			top := bosObject(9, 1, 8, encoding.little)
			subsidiary := bosObject(1, 0, 42, encoding.little)
			subsidiary[1] = 7
			payload := append(top, subsidiary...)
			if _, err := New(bosNormal(encoding.tokenType, 1, payload, encoding.little)).All(); err == nil {
				t.Fatal("expected nonzero subsidiary tag byte to be rejected")
			}
		})
	}
}

func TestLexHomogeneousNativeRealIgnoresIntegerByteOrder(t *testing.T) {
	for _, representation := range []byte{49, 177} {
		// Representation 49 stores the count big-endian; 177 stores it
		// little-endian. The float payload itself is native-endian in both.
		source := []byte{149, representation, 0, 1, 0, 0, 0, 0}
		if representation == 177 {
			source[2], source[3] = 1, 0
		}
		binary.NativeEndian.PutUint32(source[4:], math.Float32bits(-2.25))
		tokens, err := New(source).All()
		if err != nil {
			t.Fatalf("representation %d: %v", representation, err)
		}
		values := tokens[0].Value.([]any)
		if len(values) != 1 || values[0] != float64(-2.25) {
			t.Errorf("representation %d decoded %v; want native -2.25", representation, values)
		}
	}
}

func TestLexBinaryObjectSequenceStringEndingAtSequenceBoundary(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			payload := bosObject(5, 3, 8, encoding.little)
			payload = append(payload, 'e', 'n', 'd')
			tokens, err := New(bosNormal(encoding.tokenType, 1, payload, encoding.little)).All()
			if err != nil {
				t.Fatalf("string ending at final sequence byte: %v", err)
			}
			seq := tokens[0].Value.(*BinaryObjectSequenceData)
			if len(seq.Objects) != 1 || seq.Objects[0].Value != "end" {
				t.Fatalf("boundary string sequence = %#v", seq)
			}
			if seq.TotalSize != 15 {
				t.Fatalf("total size = %d, want 15", seq.TotalSize)
			}
		})
	}
}

func TestLexBinaryObjectSequenceDisregardsEmptyCompositeOffsets(t *testing.T) {
	for _, value := range []uint32{0, 1, 9, ^uint32(0)} {
		t.Run(fmt.Sprintf("empty-array-offset-%d", value), func(t *testing.T) {
			record := bosObject(9, 0, value, false)
			tokens, err := New(bosNormal(128, 1, record, false)).All()
			if err != nil {
				t.Fatalf("empty array value field must be disregarded: %v", err)
			}
			ref := tokens[0].Value.(*BinaryObjectSequenceData).Objects[0].Value.(BinaryArrayReference)
			if ref.Offset != 0 || ref.Length != 0 {
				t.Fatalf("empty array reference = %+v, want zero-value reference", ref)
			}
		})
		t.Run(fmt.Sprintf("empty-string-offset-%d", value), func(t *testing.T) {
			record := bosObject(5, 0, value, false)
			tokens, err := New(bosNormal(128, 1, record, false)).All()
			if err != nil {
				t.Fatalf("empty string value field must be disregarded: %v", err)
			}
			if got := tokens[0].Value.(*BinaryObjectSequenceData).Objects[0].Value; got != "" {
				t.Fatalf("empty string value = %#v", got)
			}
		})
	}
}

func TestLexBinaryFixedPointRepresentationBoundaries(t *testing.T) {
	tests := []struct {
		name   string
		source []byte
		kind   Kind
		want   any
	}{
		{"32be-scale-zero-min", []byte{137, 0, 0x80, 0, 0, 0}, Integer, int64(-2147483648)},
		{"32be-scale-max", []byte{137, 31, 0x7f, 0xff, 0xff, 0xff}, Real, math.Ldexp(float64(0x7fffffff), -31)},
		{"16be-scale-zero-min", []byte{137, 32, 0x80, 0}, Integer, int64(-32768)},
		{"16be-scale-max", []byte{137, 47, 0x7f, 0xff}, Real, math.Ldexp(float64(32767), -15)},
		{"32le-scale-zero-min", []byte{137, 128, 0, 0, 0, 0x80}, Integer, int64(-2147483648)},
		{"32le-scale-max", []byte{137, 159, 0xff, 0xff, 0xff, 0x7f}, Real, math.Ldexp(float64(0x7fffffff), -31)},
		{"16le-scale-zero-min", []byte{137, 160, 0, 0x80}, Integer, int64(-32768)},
		{"16le-scale-max", []byte{137, 175, 0xff, 0x7f}, Real, math.Ldexp(float64(32767), -15)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := New(tt.source).All()
			if err != nil {
				t.Fatal(err)
			}
			if len(tokens) != 2 || tokens[0].Kind != tt.kind || !reflect.DeepEqual(tokens[0].Value, tt.want) || tokens[1].Kind != EOF {
				t.Fatalf("got %#v, want kind=%v value=%#v", tokens, tt.kind, tt.want)
			}
		})
	}
}

func TestLexHomogeneousNumberArrayRepresentationBoundaries(t *testing.T) {
	tests := []struct {
		name    string
		rep     byte
		count   []byte
		payload []byte
		want    any
	}{
		{"fixed32-be-scale-zero", 0, []byte{0, 1}, []byte{0x80, 0, 0, 0}, []any{int64(-2147483648)}},
		{"fixed32-be-scale-max", 31, []byte{0, 1}, []byte{0x7f, 0xff, 0xff, 0xff}, []any{math.Ldexp(float64(0x7fffffff), -31)}},
		{"fixed16-be-scale-zero", 32, []byte{0, 1}, []byte{0x80, 0}, []any{int64(-32768)}},
		{"fixed16-be-scale-max", 47, []byte{0, 1}, []byte{0x7f, 0xff}, []any{math.Ldexp(float64(32767), -15)}},
		{"ieee-be", 48, []byte{0, 1}, []byte{0x3f, 0x80, 0, 0}, []any{float64(1)}},
		{"native-real", 49, []byte{0, 1}, func() []byte { b := make([]byte, 4); binary.NativeEndian.PutUint32(b, math.Float32bits(1)); return b }(), []any{float64(1)}},
		{"fixed32-le-scale-zero", 128, []byte{1, 0}, []byte{0, 0, 0, 0x80}, []any{int64(-2147483648)}},
		{"fixed32-le-scale-max", 159, []byte{1, 0}, []byte{0xff, 0xff, 0xff, 0x7f}, []any{math.Ldexp(float64(0x7fffffff), -31)}},
		{"fixed16-le-scale-zero", 160, []byte{1, 0}, []byte{0, 0x80}, []any{int64(-32768)}},
		{"fixed16-le-scale-max", 175, []byte{1, 0}, []byte{0xff, 0x7f}, []any{math.Ldexp(float64(32767), -15)}},
		{"ieee-le", 176, []byte{1, 0}, []byte{0, 0, 0x80, 0x3f}, []any{float64(1)}},
		{"native-real-le", 177, []byte{1, 0}, func() []byte { b := make([]byte, 4); binary.NativeEndian.PutUint32(b, math.Float32bits(1)); return b }(), []any{float64(1)}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := []byte{149, tt.rep}
			source = append(source, tt.count...)
			source = append(source, tt.payload...)
			tokens, err := New(source).All()
			if err != nil {
				t.Fatal(err)
			}
			if len(tokens) != 2 || tokens[0].Kind != HomogeneousNumberArray || !reflect.DeepEqual(tokens[0].Value, tt.want) || tokens[1].Kind != EOF {
				t.Fatalf("got %#v, want %#v", tokens, tt.want)
			}
		})
	}
}

func TestLexHomogeneousNumberArrayRejectsReservedRepresentations(t *testing.T) {
	for _, rep := range []byte{50, 127, 178, 255} {
		source := []byte{149, rep, 0, 0}
		if _, err := New(source).All(); err == nil {
			t.Errorf("representation %d: expected syntax error", rep)
		}
	}
}

func TestLexHomogeneousNumberArrayValueByteLanesExhaustive(t *testing.T) {
	type representation struct {
		code   byte
		size   int
		scale  int
		real   bool
		order  binary.ByteOrder
	}
	representations := make([]representation, 0, 68)
	for code := 0; code <= 31; code++ {
		representations = append(representations, representation{code: byte(code), size: 4, scale: code, order: binary.BigEndian})
	}
	for code := 32; code <= 47; code++ {
		representations = append(representations, representation{code: byte(code), size: 2, scale: code - 32, order: binary.BigEndian})
	}
	representations = append(representations,
		representation{code: 48, size: 4, real: true, order: binary.BigEndian},
		representation{code: 49, size: 4, real: true, order: binary.NativeEndian},
	)
	for code := 128; code <= 159; code++ {
		representations = append(representations, representation{code: byte(code), size: 4, scale: code - 128, order: binary.LittleEndian})
	}
	for code := 160; code <= 175; code++ {
		representations = append(representations, representation{code: byte(code), size: 2, scale: code - 160, order: binary.LittleEndian})
	}
	representations = append(representations,
		representation{code: 176, size: 4, real: true, order: binary.LittleEndian},
		representation{code: 177, size: 4, real: true, order: binary.NativeEndian},
	)

	for _, representation := range representations {
		t.Run(fmt.Sprintf("representation-%d", representation.code), func(t *testing.T) {
			for lane := 0; lane < representation.size; lane++ {
				for value := 0; value <= 0xff; value++ {
					payload := make([]byte, representation.size)
					payload[lane] = byte(value)
					source := []byte{149, representation.code, 0, 1}
					if representation.code >= 128 {
						source[2], source[3] = 1, 0
					}
					source = append(source, payload...)

					lexer := New(source)
					token, err := lexer.Next()
					if err != nil {
						t.Fatalf("lane %d value 0x%02x: %v", lane, value, err)
					}
					if token.Kind != HomogeneousNumberArray {
						t.Fatalf("lane %d value 0x%02x token kind = %v", lane, value, token.Kind)
					}
					values, ok := token.Value.([]any)
					if !ok || len(values) != 1 {
						t.Fatalf("lane %d value 0x%02x token value = %#v", lane, value, token.Value)
					}

					if representation.real {
						bits := representation.order.Uint32(payload)
						want := float64(math.Float32frombits(bits))
						if got, ok := values[0].(float64); !ok || got != want {
							t.Fatalf("lane %d value 0x%02x = %#v, want float64(%g) from bits 0x%08x",
								lane, value, values[0], want, bits)
						}
						continue
					}

					var raw int64
					if representation.size == 4 {
						raw = int64(int32(representation.order.Uint32(payload)))
					} else {
						raw = int64(int16(representation.order.Uint16(payload)))
					}
					if representation.scale == 0 {
						if got, ok := values[0].(int64); !ok || got != raw {
							t.Fatalf("lane %d value 0x%02x = %#v, want int64(%d)", lane, value, values[0], raw)
						}
					} else {
						want := math.Ldexp(float64(raw), -representation.scale)
						if got, ok := values[0].(float64); !ok || got != want {
							t.Fatalf("lane %d value 0x%02x = %#v, want float64(%g)", lane, value, values[0], want)
						}
					}
				}
			}
		})
	}
}

func TestLexHomogeneousNumberArrayRejectsEveryUnassignedRepresentation(t *testing.T) {
	// PLRM Table 3.13 assigns 0–49 and 128–177. Every other selector
	// byte must fail, including gaps between the assigned ranges.
	for rep := 0; rep <= 255; rep++ {
		if (rep <= 49) || (rep >= 128 && rep <= 177) {
			continue
		}
		source := []byte{149, byte(rep), 0, 0}

		nextLexer := New(source)
		_, nextErr := nextLexer.Next()
		var nextLexErr *LexError
		if !errors.As(nextErr, &nextLexErr) ||
			!strings.Contains(nextLexErr.Message, fmt.Sprintf("invalid homogeneous-array representation %d", rep)) {
			t.Fatalf("representation %d Next() error = %v, want invalid representation LexError", rep, nextErr)
		}
		if nextLexer.off != 4 {
			t.Errorf("representation %d Next() offset = %d, want 4 after selector/count header", rep, nextLexer.off)
		}

		allLexer := New(source)
		allTokens, allErr := allLexer.All()
		var allLexErr *LexError
		if allTokens != nil || !errors.As(allErr, &allLexErr) ||
			allLexErr.Message != nextLexErr.Message || allLexErr.Position != nextLexErr.Position {
			t.Errorf("representation %d All() = %#v / %v, want nil and same LexError as Next()", rep, allTokens, allErr)
		}
		if allLexer.off != nextLexer.off {
			t.Errorf("representation %d All() offset = %d, Next() offset = %d", rep, allLexer.off, nextLexer.off)
		}
	}
}

func TestLexHomogeneousNumberArrayZeroLengthAndTrailingToken(t *testing.T) {
	source := []byte{149, 0, 0, 0, '7'}
	tokens, err := New(source).All()
	if err != nil {
		t.Fatal(err)
	}
	if len(tokens) != 3 || tokens[0].Kind != HomogeneousNumberArray || tokens[1].Kind != Integer || tokens[1].Value != int64(7) || tokens[2].Kind != EOF {
		t.Fatalf("tokens = %#v, want empty array followed by integer token", tokens)
	}
	values, ok := tokens[0].Value.([]any)
	if !ok || len(values) != 0 {
		t.Fatalf("empty homogeneous array = %#v", tokens[0].Value)
	}
	if tokens[1].Kind != Integer || tokens[1].Value != int64(7) {
		t.Fatalf("trailing token = %#v, want integer 7", tokens[1])
	}
}

func TestLexBinaryFixedPointRejectsReservedRepresentations(t *testing.T) {
	for _, rep := range []byte{48, 127, 176, 177, 255} {
		source := []byte{137, rep, 0, 0, 0, 0}
		if _, err := New(source).All(); err == nil {
			t.Errorf("representation %d: expected syntax error", rep)
		}
	}
}

func TestLexHomogeneousNumberArrayRejectsTruncatedPayloads(t *testing.T) {
	for _, rep := range []byte{0, 32, 48, 49, 128, 160, 176, 177} {
		count := []byte{0, 1}
		if rep >= 128 {
			count = []byte{1, 0}
		}
		source := []byte{149, rep}
		source = append(source, count...)
		if _, err := New(source).All(); err == nil {
			t.Errorf("representation %d: expected truncated payload error", rep)
		}
	}
	for _, rep := range []byte{0, 32, 48, 49, 128, 160, 176, 177} {
		count := []byte{0xff, 0xff}
		if rep >= 128 {
			count = []byte{0xff, 0xff}
		}
		source := []byte{149, rep}
		source = append(source, count...)
		if _, err := New(source).All(); err == nil {
			t.Errorf("representation %d with maximum count: expected truncated payload error", rep)
		}
	}
}

func TestSystemNameResolverFuncNil(t *testing.T) {
	var resolver SystemNameResolverFunc
	if name, ok := resolver.ResolveSystemName(7); ok || name != "" {
		t.Fatalf("nil resolver returned (%q, %v), want empty unresolved result", name, ok)
	}
}

func TestLexReservedAndUnassignedBinaryTokenErrors(t *testing.T) {
	tests := []struct {
		name    string
		token   byte
		message string
	}{
		{"display-user-name-literal", 147, "Display PostScript encoded user-name token is unsupported"},
		{"display-user-name-executable", 148, "Display PostScript encoded user-name token is unsupported"},
		{"unassigned-150", 150, "unassigned binary token type 150"},
		{"unassigned-151", 151, "unassigned binary token type 151"},
		{"unassigned-152", 152, "unassigned binary token type 152"},
		{"unassigned-153", 153, "unassigned binary token type 153"},
		{"unassigned-154", 154, "unassigned binary token type 154"},
		{"unassigned-155", 155, "unassigned binary token type 155"},
		{"unassigned-156", 156, "unassigned binary token type 156"},
		{"unassigned-157", 157, "unassigned binary token type 157"},
		{"unassigned-158", 158, "unassigned binary token type 158"},
		{"unassigned-159", 159, "unassigned binary token type 159"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := New([]byte{' ', '\n', tt.token}).All()
			lexErr, ok := err.(*LexError)
			if !ok {
				t.Fatalf("error = %T (%v), want *LexError", err, err)
			}
			if lexErr.Message != tt.message {
				t.Errorf("message = %q, want %q", lexErr.Message, tt.message)
			}
			if lexErr.Position != (Position{Offset: 2, Line: 2, Column: 1}) {
				t.Errorf("position = %+v, want offset 2 line 2 column 1", lexErr.Position)
			}
		})
	}
}

func TestLexBinaryBooleanAcceptsOnlyAssignedPayloadBytes(t *testing.T) {
	// PLRM binary boolean payloads are exactly 0 (false) or 1 (true).
	for value := 0; value <= 255; value++ {
		source := []byte{141, byte(value), 'x'}
		nextLexer := New(source)
		token, nextErr := nextLexer.Next()
		if value <= 1 {
			want := value == 1
			if nextErr != nil || token.Kind != Boolean || token.Value != want {
				t.Fatalf("payload %d Next() = %#v / %v, want Boolean(%t)", value, token, nextErr, want)
			}
			if nextLexer.off != 2 || token.End.Offset != 2 {
				t.Errorf("payload %d cursor/token end = %d/%d, want 2", value, nextLexer.off, token.End.Offset)
			}
			allTokens, allErr := New(source).All()
			if allErr != nil || len(allTokens) != 3 || allTokens[0].Kind != Boolean || allTokens[0].Value != want || allTokens[1].Kind != Name || allTokens[1].Value != "x" || allTokens[2].Kind != EOF {
				t.Errorf("payload %d All() = %#v / %v, want boolean and following name", value, allTokens, allErr)
			}
			continue
		}
		var nextLexErr *LexError
		if !errors.As(nextErr, &nextLexErr) || nextLexErr.Message != fmt.Sprintf("invalid binary boolean value %d", value) {
			t.Fatalf("payload %d Next() error = %v, want invalid boolean LexError", value, nextErr)
		}
		if nextLexer.off != 2 {
			t.Errorf("payload %d Next() offset = %d, want 2", value, nextLexer.off)
		}
		allLexer := New(source)
		allTokens, allErr := allLexer.All()
		var allLexErr *LexError
		if allTokens != nil || !errors.As(allErr, &allLexErr) || allLexErr.Message != nextLexErr.Message || allLexErr.Position != nextLexErr.Position {
			t.Errorf("payload %d All() = %#v / %v, want nil and same LexError", value, allTokens, allErr)
		}
		if allLexer.off != nextLexer.off {
			t.Errorf("payload %d All() offset = %d, Next() offset = %d", value, allLexer.off, nextLexer.off)
		}
	}
}

func TestLexBinaryStringLengthDomainsAndPayloadBoundaries(t *testing.T) {
	// Type 142 carries an unsigned one-byte length: exercise every possible value.
	for length := 0; length <= 255; length++ {
		payload := make([]byte, length)
		for i := range payload {
			payload[i] = byte(i)
		}
		source := append([]byte{142, byte(length)}, payload...)
		source = append(source, '7')
		l := New(source)
		token, err := l.Next()
		if err != nil {
			t.Fatalf("type 142 length %d: Next() error = %v", length, err)
		}
		if token.Kind != String || token.Value != string(payload) || token.End.Offset != length+2 || l.off != length+2 {
			t.Fatalf("type 142 length %d: token=%#v cursor=%d", length, token, l.off)
		}
		tail, err := l.Next()
		if err != nil || tail.Kind != Integer || tail.Value != int64(7) {
			t.Fatalf("type 142 length %d: following token=%#v error=%v, want integer 7", length, tail, err)
		}
	}

	// Types 143/144 carry unsigned 16-bit lengths. Include zero, byte-boundary,
	// signed-boundary, and maximum lengths for both endian encodings.
	lengths := []int{0, 1, 255, 256, 32767, 32768, 65534, 65535}
	for _, typ := range []byte{143, 144} {
		for _, length := range lengths {
			payload := make([]byte, length)
			for i := range payload {
				payload[i] = byte(i*31 + 17)
			}
			header := make([]byte, 2)
			if typ == 143 {
				binary.BigEndian.PutUint16(header, uint16(length))
			} else {
				binary.LittleEndian.PutUint16(header, uint16(length))
			}
			source := append([]byte{typ}, header...)
			source = append(source, payload...)
			source = append(source, '7')
			l := New(source)
			token, err := l.Next()
			if err != nil {
				t.Fatalf("type %d length %d: Next() error = %v", typ, length, err)
			}
			if token.Kind != String || token.Value != string(payload) || token.End.Offset != length+3 || l.off != length+3 {
				t.Fatalf("type %d length %d: token end=%d cursor=%d value length=%d", typ, length, token.End.Offset, l.off, len(token.Value.(string)))
			}
			tail, err := l.Next()
			if err != nil || tail.Kind != Integer || tail.Value != int64(7) {
				t.Fatalf("type %d length %d: following token=%#v error=%v, want integer 7", typ, length, tail, err)
			}

			// A one-byte-short body must fail without consuming any body bytes.
			if length > 0 {
				truncated := source[:len(source)-2]
				truncatedLexer := New(truncated)
				_, truncErr := truncatedLexer.Next()
				var lexErr *LexError
				if !errors.As(truncErr, &lexErr) || !strings.Contains(lexErr.Message, "truncated binary token") {
					t.Errorf("type %d length %d truncated payload: error=%v, want truncated LexError", typ, length, truncErr)
				}
				if truncatedLexer.off != 3 {
					t.Errorf("type %d length %d truncated cursor=%d, want after 3-byte header", typ, length, truncatedLexer.off)
				}
			}
		}
	}
}

func TestLexBinarySystemNameIndexByteDomainExhaustive(t *testing.T) {
	for _, typ := range []byte{145, 146} {
		literal := typ == 145
		for index := 0; index <= 255; index++ {
			source := []byte{typ, byte(index), 'x'}
			l := New(source)
			token, err := l.Next()
			if err != nil {
				t.Fatalf("type %d index %d without resolver: Next() error = %v", typ, index, err)
			}
			ref, ok := token.Value.(EncodedSystemName)
			if !ok || token.Kind != EncodedName || ref.Index != uint32(index) || ref.Literal != literal {
				t.Fatalf("type %d index %d unresolved token = %#v, want EncodedSystemName literal=%t", typ, index, token, literal)
			}
			if token.End.Offset != 2 || l.off != 2 {
				t.Errorf("type %d index %d unresolved end/cursor = %d/%d, want 2", typ, index, token.End.Offset, l.off)
			}
			tail, err := l.Next()
			if err != nil || tail.Kind != Name || tail.Value != "x" {
				t.Errorf("type %d index %d following token = %#v / %v, want Name(x)", typ, index, tail, err)
			}
			all, err := New(source).All()
			if err != nil || len(all) != 3 || all[0].Kind != EncodedName || all[1].Kind != Name || all[2].Kind != EOF {
				t.Errorf("type %d index %d All() = %#v / %v, want encoded name, name, EOF", typ, index, all, err)
			}

			resolved, resolveErr := NewWithSystemNameResolver([]byte{typ, byte(index)}, PLRMSystemNameTable{}).All()
			assigned := index <= 225
			if assigned {
				if resolveErr != nil || len(resolved) != 2 || resolved[0].Value == "" {
					t.Errorf("type %d assigned index %d resolved = %#v / %v", typ, index, resolved, resolveErr)
				} else {
					wantKind := Name
					if literal {
						wantKind = LiteralName
					}
					if resolved[0].Kind != wantKind {
						t.Errorf("type %d index %d resolved kind = %v, want %v", typ, index, resolved[0].Kind, wantKind)
					}
				}
			} else {
				var lexErr *LexError
				if !errors.As(resolveErr, &lexErr) || lexErr.Message != fmt.Sprintf("undefined system name index %d", index) {
					t.Errorf("type %d unassigned index %d error = %v, want undefined-index LexError", typ, index, resolveErr)
				}
			}
		}
	}
}

func TestLexBinaryPrimitiveTokensRejectEveryTruncatedHeaderAndPayload(t *testing.T) {
	tests := []struct {
		name   string
		source []byte
	}{
		{"int32-be-short", []byte{132, 0, 0, 0}},
		{"int32-le-short", []byte{133, 0, 0, 0}},
		{"int16-be-short", []byte{134, 0}},
		{"int16-le-short", []byte{135, 0}},
		{"real32-be-short", []byte{138, 0, 0, 0}},
		{"real32-le-short", []byte{139, 0, 0, 0}},
		{"real32-native-short", []byte{140, 0, 0, 0}},
		{"boolean-short", []byte{141}},
		{"short-string-length-missing", []byte{142}},
		{"short-string-payload-short", []byte{142, 2, 'x'}},
		{"long-string-be-length-short", []byte{143, 0}},
		{"long-string-le-length-short", []byte{144, 0}},
		{"long-string-be-payload-short", []byte{143, 0, 2, 'x'}},
		{"long-string-le-payload-short", []byte{144, 2, 0, 'x'}},
		{"fixed-point-header-without-payload", []byte{137, 0}},
		{"homogeneous-array-representation-missing", []byte{149}},
		{"homogeneous-array-count-short", []byte{149, 0, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := New(tt.source).All()
			lexErr, ok := err.(*LexError)
			if !ok {
				t.Fatalf("error = %T (%v), want *LexError", err, err)
			}
			if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
				t.Errorf("position = %+v, want binary token start", lexErr.Position)
			}
			if lexErr.Message == "" {
				t.Error("truncated binary token error has empty message")
			}
		})
	}
}

func TestLexBinaryObjectSequenceRejectsZeroTopLevelCountInExtendedHeader(t *testing.T) {
	for _, tt := range []struct {
		tokenType byte
		little    bool
	}{{128, false}, {129, true}, {130, false}, {131, true}} {
		t.Run(fmt.Sprintf("type-%d", tt.tokenType), func(t *testing.T) {
			source := []byte{tt.tokenType, 0, 0, 0, 8, 0, 0, 0}
			if tt.little {
				binary.LittleEndian.PutUint32(source[4:8], 8)
			} else {
				binary.BigEndian.PutUint32(source[4:8], 8)
			}
			_, err := New(source).All()
			lexErr, ok := err.(*LexError)
			if !ok {
				t.Fatalf("error = %#v, want *LexError", err)
			}
			if !strings.Contains(lexErr.Message, "top-level object count must be non-zero") {
				t.Fatalf("error = %q, want zero top-level count diagnostic", lexErr.Message)
			}
		})
	}
}

func TestLexBinaryPayloadPreservesLineAccounting(t *testing.T) {
	tests := []struct {
		name                 string
		source               []byte
		wantLine, wantColumn int
	}{
		{
			name:     "crlf-inside-payload",
			source:   []byte{142, 2, '\r', '\n', '4', '2'},
			wantLine: 2, wantColumn: 1,
		},
		{
			name:     "cr-at-payload-boundary-before-lf",
			source:   []byte{142, 1, '\r', '\n', '4', '2'},
			wantLine: 2, wantColumn: 1,
		},
		{
			name:     "cr-at-payload-boundary-before-token",
			source:   []byte{142, 1, '\r', '4', '2'},
			wantLine: 2, wantColumn: 1,
		},
		{
			name:     "lf-inside-payload",
			source:   []byte{142, 1, '\n', '4', '2'},
			wantLine: 2, wantColumn: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := New(tt.source).All()
			if err != nil {
				t.Fatal(err)
			}
			if len(tokens) != 3 || tokens[0].Kind != String || tokens[0].Value != string(tt.source[2:2+int(tt.source[1])]) {
				t.Fatalf("unexpected binary string tokens: %#v", tokens)
			}
			if tokens[1].Kind != Integer || tokens[1].Value != int64(42) {
				t.Fatalf("following token = %#v, want integer 42", tokens[1])
			}
			if tokens[1].Start.Line != tt.wantLine || tokens[1].Start.Column != tt.wantColumn {
				t.Fatalf("following token position = %+v, want %d:%d", tokens[1].Start, tt.wantLine, tt.wantColumn)
			}
		})
	}
}

func TestDecodeBinaryObjectSequenceRejectsNegativeTopLevelCount(t *testing.T) {
	_, err := decodeBinaryObjectSequence(128, -1, 8, make([]byte, 8), false, nil)
	if err == nil || !strings.Contains(err.Error(), "top-level object count") {
		t.Fatalf("decodeBinaryObjectSequence error = %v, want invalid top-level object count", err)
	}
}

func TestDecodeBinaryObjectSequenceRejectsTopLevelCountBeyondPayload(t *testing.T) {
	payload := bosObject(1, 0, 7, false)
	_, err := decodeBinaryObjectSequence(128, 2, 12, payload, false, nil)
	if err == nil || !strings.Contains(err.Error(), "top-level object count exceeds sequence bounds") {
		t.Fatalf("decodeBinaryObjectSequence error = %v, want top-level count bounds error", err)
	}
}

func TestLexBinaryObjectSequenceObjectTypeByteDomainExhaustive(t *testing.T) {
	validTypes := map[byte]bool{0: true, 1: true, 2: true, 3: true, 4: true, 5: true, 6: true, 9: true, 10: true}
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-ieee", 128, false},
		{"little-ieee", 129, true},
		{"big-native", 130, false},
		{"little-native", 131, true},
	}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			for code := 0; code < 128; code++ {
				for _, executable := range []bool{false, true} {
					t.Run(fmt.Sprintf("type-%d/executable-%t", code, executable), func(t *testing.T) {
						length := uint16(0)
						if code == 3 || code == 6 {
							// A -1 length denotes a system-name index rather than
							// a character-data reference.
							length = 0xffff
						}
						record := bosObject(byte(code), length, 0, encoding.little)
						if executable {
							record[0] |= 0x80
						}
						source := bosNormal(encoding.tokenType, 1, record, encoding.little)
						token, err := New(source).Next()
						if validTypes[byte(code)] {
							if err != nil {
								t.Fatalf("assigned object type %d (executable=%t) rejected: %v", code, executable, err)
							}
							if token.Kind != BinaryObjectSequence {
								t.Fatalf("assigned object type %d returned token kind %s", code, token.Kind)
							}
							sequence, ok := token.Value.(*BinaryObjectSequenceData)
							if !ok || len(sequence.Objects) != 1 {
								t.Fatalf("assigned object type %d produced sequence %#v", code, token.Value)
							}
							object := sequence.Objects[0]
							if object.Type != byte(code) || object.Executable != executable {
								t.Fatalf("object metadata = type %d executable %t, want type %d executable %t",
									object.Type, object.Executable, code, executable)
							}
						} else if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("undefined type code %d", code)) {
							t.Fatalf("unassigned object type %d (executable=%t): error = %v", code, executable, err)
						}
					})
				}
			}
		})
	}
}

func TestLexBinaryObjectSequenceRejectsEveryUndefinedObjectTypeCode(t *testing.T) {
	for code := byte(7); code < 128; code++ {
		if code == 9 || code == 10 {
			continue
		}
		t.Run(fmt.Sprintf("object-type-%d", code), func(t *testing.T) {
			payload := bosObject(code, 0, 0, false)
			source := bosNormal(128, 1, payload, false)
			if _, err := New(source).All(); err == nil {
				t.Fatalf("undefined binary object type %d should be rejected", code)
			}
		})
	}
}

func TestLexMixedASCIIAndBinaryEncodingContexts(t *testing.T) {
	binarySeven := []byte{132, 0, 0, 0, 7}
	tests := []struct {
		name       string
		source     []byte
		wantKinds  []Kind
		wantValues []any
	}{
		{
			name:       "ascii-number-boundary",
			source:     append(append([]byte("123"), binarySeven...), []byte("456")...),
			wantKinds:  []Kind{Integer, Integer, Integer, EOF},
			wantValues: []any{int64(123), int64(7), int64(456), nil},
		},
		{
			name:       "ascii-name-boundary",
			source:     append(append([]byte("add"), binarySeven...), []byte("sub")...),
			wantKinds:  []Kind{Name, Integer, Name, EOF},
			wantValues: []any{"add", int64(7), "sub", nil},
		},
		{
			name:       "binary-bytes-inside-comment-are-ignored",
			source:     append(append([]byte("% ignored "), binarySeven...), append([]byte("\r\n"), binarySeven...)...),
			wantKinds:  []Kind{Integer, EOF},
			wantValues: []any{int64(7), nil},
		},
		{
			name:       "high-byte-inside-parenthesized-string-is-data",
			source:     append([]byte{'(', 132, ')'}, binarySeven...),
			wantKinds:  []Kind{String, Integer, EOF},
			wantValues: []any{string([]byte{132}), int64(7), nil},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := New(tt.source).All()
			if err != nil {
				t.Fatalf("mixed-encoding scan failed: %v", err)
			}
			if len(tokens) != len(tt.wantKinds) {
				t.Fatalf("token count = %d, want %d: %#v", len(tokens), len(tt.wantKinds), tokens)
			}
			for i, token := range tokens {
				if token.Kind != tt.wantKinds[i] {
					t.Errorf("token %d kind = %s, want %s", i, token.Kind, tt.wantKinds[i])
				}
				if !reflect.DeepEqual(token.Value, tt.wantValues[i]) {
					t.Errorf("token %d value = %#v, want %#v", i, token.Value, tt.wantValues[i])
				}
			}
		})
	}
}

func TestLexBinaryObjectSequenceNormalHeaderMaximumByteLength(t *testing.T) {
	// A normal header can represent at most 65,535 bytes including its header.
	const totalSize = 65535
	const headerSize = 4
	const recordSize = 8
	const stringSize = totalSize - headerSize - recordSize
	record := bosObject(5, stringSize, recordSize, false)
	payload := append(record, bytes.Repeat([]byte{'x'}, stringSize)...)
	source := bosNormal(128, 1, payload, false)
	if len(source) != totalSize {
		t.Fatalf("fixture size = %d, want %d", len(source), totalSize)
	}
	tokens, err := New(source).All()
	if err != nil {
		t.Fatalf("maximum-size normal sequence rejected: %v", err)
	}
	seq, ok := tokens[0].Value.(*BinaryObjectSequenceData)
	if !ok {
		t.Fatalf("token value = %T, want *BinaryObjectSequenceData", tokens[0].Value)
	}
	if seq.TotalSize != totalSize || seq.TopLevelCount != 1 || len(seq.Objects) != 1 {
		t.Fatalf("sequence metadata = size %d, top %d, objects %d", seq.TotalSize, seq.TopLevelCount, len(seq.Objects))
	}
	value, ok := seq.Objects[0].Value.(string)
	if !ok || len(value) != stringSize || value[0] != 'x' || value[len(value)-1] != 'x' {
		t.Fatalf("decoded maximum-size string has type %T and length %d", seq.Objects[0].Value, len(value))
	}
}

func TestLexBinaryObjectSequenceNormalHeaderMaximumTopLevelCount(t *testing.T) {
	const count = 255
	payload := make([]byte, count*8)
	for i := 0; i < count; i++ {
		copy(payload[i*8:], bosObject(1, 0, uint32(i), false))
	}
	source := bosNormal(128, count, payload, false)
	tokens, err := New(source).All()
	if err != nil {
		t.Fatalf("maximum normal-header top-level count rejected: %v", err)
	}
	seq := tokens[0].Value.(*BinaryObjectSequenceData)
	if seq.TopLevelCount != count || len(seq.Objects) != count || seq.Objects[count-1].Value != int64(count-1) {
		t.Fatalf("maximum normal sequence: top=%d records=%d last=%#v", seq.TopLevelCount, len(seq.Objects), seq.Objects[len(seq.Objects)-1])
	}
}

func TestLexBinaryObjectSequenceExtendedHeaderAt65536Bytes(t *testing.T) {
	const totalSize = 65536
	const headerSize = 8
	const recordSize = 8
	const stringSize = totalSize - headerSize - recordSize
	record := bosObject(5, stringSize, recordSize, false)
	payload := append(record, bytes.Repeat([]byte{'z'}, stringSize)...)
	// A zero first count byte selects the extended header; the following
	// 16-bit field carries the actual top-level count.
	source := []byte{128, 0, 0, 1, 0, 1, 0, 0}
	binary.BigEndian.PutUint32(source[4:8], totalSize)
	source = append(source, payload...)
	if len(source) != totalSize {
		t.Fatalf("fixture size = %d, want %d", len(source), totalSize)
	}
	tokens, err := New(source).All()
	if err != nil {
		t.Fatalf("minimum extended-header size above normal limit rejected: %v", err)
	}
	seq := tokens[0].Value.(*BinaryObjectSequenceData)
	value := seq.Objects[0].Value.(string)
	if seq.TotalSize != totalSize || seq.TopLevelCount != 1 || len(value) != stringSize || value[0] != 'z' || value[len(value)-1] != 'z' {
		t.Fatalf("extended boundary sequence: size=%d top=%d string-len=%d", seq.TotalSize, seq.TopLevelCount, len(value))
	}
}

func TestLexBinaryObjectSequenceOverlappingArrayRanges(t *testing.T) {
	payload := bosObject(9, 2, 8, false)                     // records [1, 3)
	payload = append(payload, bosObject(9, 2, 16, false)...) // records [2, 4)
	payload = append(payload, bosObject(1, 0, 11, false)...)
	payload = append(payload, bosObject(1, 0, 22, false)...)
	// The first array range [1,3) and the second [2,4) share record 2.
	tokens, err := New(bosNormal(128, 2, payload, false)).All()
	if err != nil {
		t.Fatalf("overlapping array ranges rejected: %v", err)
	}
	seq := tokens[0].Value.(*BinaryObjectSequenceData)
	if len(seq.Objects) != 4 || seq.Objects[0].Value != (BinaryArrayReference{Offset: 1, Length: 2}) ||
		seq.Objects[1].Value != (BinaryArrayReference{Offset: 2, Length: 2}) {
		t.Fatalf("overlapping array references = %#v", seq.Objects[:2])
	}
}

func TestLexCommentTerminatesAtFormFeedAfterDelimiters(t *testing.T) {
	source := []byte("left%()[]{}<>/%% nested-looking text\f still comment\n right")
	tokens, err := New(source).All()
	if err != nil {
		t.Fatalf("scan comment containing delimiters: %v", err)
	}
	want := []string{"left", "still", "comment", "right"}
	if len(tokens) != len(want)+1 {
		t.Fatalf("token count = %d, want %d: %#v", len(tokens), len(want)+1, tokens)
	}
	for i, value := range want {
		if tokens[i].Kind != Name || tokens[i].Value != value {
			t.Errorf("token %d = (%s, %q), want name %q", i, tokens[i].Kind, tokens[i].Value, value)
		}
	}
	if tokens[len(want)].Kind != EOF {
		t.Fatalf("last token = %s, want EOF", tokens[len(want)].Kind)
	}
	wantOffset := bytes.Index(source, []byte("still"))
	if tokens[1].Start.Offset != wantOffset {
		t.Fatalf("token after Form Feed offset = %d, want %d", tokens[1].Start.Offset, wantOffset)
	}
}

func TestLexCommentSkipsBinaryTokenBytesAndTerminatesAtFormFeed(t *testing.T) {
	source := []byte("before%")
	for b := 128; b <= 159; b++ {
		source = append(source, byte(b))
	}
	source = append(source, '\f')
	source = append(source, []byte("still comment\r\nafter")...)

	tokens, err := New(source).All()
	if err != nil {
		t.Fatalf("binary-token introducers inside comment must remain comment data: %v", err)
	}
	want := []string{"before", "still", "comment", "after"}
	if len(tokens) != len(want)+1 {
		t.Fatalf("token count = %d, want %d: %#v", len(tokens), len(want)+1, tokens)
	}
	for i, value := range want {
		if tokens[i].Kind != Name || tokens[i].Value != value {
			t.Errorf("token %d = (%s, %q), want name %q", i, tokens[i].Kind, tokens[i].Value, value)
		}
	}
	if tokens[len(want)].Kind != EOF {
		t.Fatalf("last token = %s, want EOF", tokens[len(want)].Kind)
	}
	if tokens[1].Start.Offset != bytes.Index(source, []byte("still")) {
		t.Fatalf("token after comment offset = %d, want %d", tokens[1].Start.Offset, bytes.Index(source, []byte("still")))
	}
}

func TestLexCommentResumesScanningAfterFormFeed(t *testing.T) {
	tokens, err := New([]byte("before% comment\fafter\nnext")).All()
	if err != nil {
		t.Fatalf("scan comment terminated by form feed: %v", err)
	}
	want := []string{"before", "after", "next"}
	if len(tokens) != len(want)+1 {
		t.Fatalf("token count = %d, want %d: %#v", len(tokens), len(want)+1, tokens)
	}
	for i, value := range want {
		if tokens[i].Kind != Name || tokens[i].Value != value {
			t.Errorf("token %d = (%s, %q), want name %q", i, tokens[i].Kind, tokens[i].Value, value)
		}
	}
	if tokens[len(want)].Kind != EOF {
		t.Fatalf("last token = %s, want EOF", tokens[len(want)].Kind)
	}
	if tokens[1].Start.Line != 1 || tokens[1].Start.Column <= 1 {
		t.Fatalf("token after Form Feed position = %+v, want same physical line after column 1", tokens[1].Start)
	}
	if tokens[2].Start.Line != 2 || tokens[2].Start.Column != 1 {
		t.Fatalf("token after CRLF position = %+v, want 2:1", tokens[2].Start)
	}
}

func TestLexBinaryTokenTerminatesPrecedingASCIIName(t *testing.T) {
	source := []byte{'n', 'a', 'm', 'e', 132, 0, 0, 0, 42}
	tokens, err := New(source).All()
	if err != nil {
		t.Fatalf("scan name followed by binary integer: %v", err)
	}
	if len(tokens) != 3 || tokens[0].Kind != Name || tokens[0].Value != "name" {
		t.Fatalf("name token = %#v, want name followed by binary integer and EOF", tokens)
	}
	if tokens[1].Kind != Integer || tokens[1].Value != int64(42) {
		t.Fatalf("binary token = %#v, want integer 42", tokens[1])
	}
	if tokens[1].Start.Offset != 4 || tokens[1].Start.Line != 1 || tokens[1].Start.Column != 5 {
		t.Fatalf("binary token start = %+v, want offset 4 at 1:5", tokens[1].Start)
	}
	if tokens[2].Kind != EOF {
		t.Fatalf("last token = %s, want EOF", tokens[2].Kind)
	}
}

func TestLexBinaryTokenTerminatesPrefixedNames(t *testing.T) {
	binarySeven := []byte{132, 0, 0, 0, 7}
	tests := []struct {
		name   string
		prefix []byte
		kind   Kind
		value  string
	}{
		{name: "literal-name", prefix: []byte("/literal"), kind: LiteralName, value: "literal"},
		{name: "immediately-evaluated-name", prefix: []byte("//immediate"), kind: ImmediatelyEvaluatedName, value: "immediate"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := append(append([]byte(nil), tt.prefix...), binarySeven...)
			tokens, err := New(source).All()
			if err != nil {
				t.Fatalf("scan prefixed name followed by binary token: %v", err)
			}
			if len(tokens) != 3 || tokens[0].Kind != tt.kind || tokens[0].Value != tt.value {
				t.Fatalf("name token = %#v, want %s %q", tokens, tt.kind, tt.value)
			}
			if tokens[1].Kind != Integer || tokens[1].Value != int64(7) {
				t.Fatalf("binary token = %#v, want integer 7", tokens[1])
			}
			if tokens[1].Start.Offset != len(tt.prefix) {
				t.Fatalf("binary token offset = %d, want %d", tokens[1].Start.Offset, len(tt.prefix))
			}
			if tokens[2].Kind != EOF {
				t.Fatalf("last token = %s, want EOF", tokens[2].Kind)
			}
		})
	}
}

func TestLexHashNamesTerminateAtBinaryToken(t *testing.T) {
	binarySeven := []byte{132, 0, 0, 0, 7}
	tests := []struct {
		name   string
		prefix []byte
		kind   Kind
		value  string
	}{
		{name: "executable-name", prefix: []byte("a#2Fb"), kind: Name, value: "a#2Fb"},
		{name: "literal-name", prefix: []byte("/a#2Fb"), kind: LiteralName, value: "a#2Fb"},
		{name: "immediately-evaluated-name", prefix: []byte("//a#2Fb"), kind: ImmediatelyEvaluatedName, value: "a#2Fb"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := append(append([]byte(nil), tt.prefix...), binarySeven...)
			tokens, err := New(source).All()
			if err != nil {
				t.Fatalf("scan hash name followed by binary token: %v", err)
			}
			if len(tokens) != 3 || tokens[0].Kind != tt.kind || tokens[0].Value != tt.value {
				t.Fatalf("name token = %#v, want %s %q", tokens, tt.kind, tt.value)
			}
			if tokens[1].Kind != Integer || tokens[1].Value != int64(7) {
				t.Fatalf("binary token = %#v, want integer 7", tokens[1])
			}
			if tokens[1].Start.Offset != len(tt.prefix) {
				t.Fatalf("binary token offset = %d, want %d", tokens[1].Start.Offset, len(tt.prefix))
			}
			if tokens[2].Kind != EOF {
				t.Fatalf("last token = %s, want EOF", tokens[2].Kind)
			}
		})
	}
}

func TestLexHashNameBoundariesBeforeBinaryToken(t *testing.T) {
	for _, prefix := range [][]byte{
		[]byte("name#"),
		[]byte("name#0"),
		[]byte("/name#"),
		[]byte("//name#0"),
	} {
		source := append(append([]byte(nil), prefix...), 132, 0, 0, 0, 7)
		tokens, err := New(source).All()
		if err != nil {
			t.Fatalf("scan literal hash name %q followed by binary token: %v", prefix, err)
		}
		if len(tokens) != 3 || tokens[1].Kind != Integer || tokens[1].Value != int64(7) || tokens[2].Kind != EOF {
			t.Fatalf("tokens after prefix %q = %#v, want name, binary integer 7, EOF", prefix, tokens)
		}
		wantName := string(prefix)
		if prefix[0] == '/' {
			wantName = string(prefix[1:])
		}
		if len(prefix) > 1 && prefix[0] == '/' && prefix[1] == '/' {
			wantName = string(prefix[2:])
		}
		if tokens[0].Value != wantName {
			t.Errorf("name value = %#v, want %q", tokens[0].Value, wantName)
		}
	}
}

func TestLexHighBytesOutsideBinaryTokenRangeRemainNameBytes(t *testing.T) {
	// Every byte outside the binary-token introducer range remains valid
	// name data. Exercise the complete 0xa0..0xff range, not just samples.
	name := make([]byte, 0x100-0xa0)
	for i := range name {
		name[i] = byte(0xa0 + i)
	}
	source := append([]byte(nil), name...)
	source = append(source, 132, 0x80, 0, 0, 0, 0xfe)

	tokens, err := New(source).All()
	if err != nil {
		t.Fatalf("scan high-byte names around a binary token: %v", err)
	}
	if len(tokens) != 4 {
		t.Fatalf("token count = %d, want 4: %#v", len(tokens), tokens)
	}
	if tokens[0].Kind != Name || tokens[0].Value != string(name) || tokens[0].Text != string(name) {
		t.Fatalf("first high-byte name = (%s, %q), want all original bytes", tokens[0].Kind, tokens[0].Value)
	}
	if tokens[1].Kind != Integer || tokens[1].Value != int64(-2147483648) {
		t.Fatalf("binary integer = (%s, %#v), want minimum int32", tokens[1].Kind, tokens[1].Value)
	}
	if tokens[2].Kind != Name || tokens[2].Value != string([]byte{0xfe}) {
		t.Fatalf("second high-byte name = (%s, %q), want 0xfe", tokens[2].Kind, tokens[2].Value)
	}
	if tokens[3].Kind != EOF {
		t.Fatalf("last token = %s, want EOF", tokens[3].Kind)
	}
}

func TestAdvanceOpaquePreservesCRLFAcrossSegments(t *testing.T) {
	tests := []struct {
		name   string
		source []byte
		want   Position
	}{
		{name: "lf-continues-crlf", source: []byte{'\r', '\n'}, want: Position{Offset: 2, Line: 2, Column: 1}},
		{name: "non-lf-starts-next-column", source: []byte{'\r', 'x'}, want: Position{Offset: 2, Line: 2, Column: 2}},
		{name: "cr-followed-by-crlf", source: []byte{'\r', '\r', '\n'}, want: Position{Offset: 3, Line: 3, Column: 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New(tt.source)
			for i := range tt.source {
				l.advanceOpaque(1)
				wantPendingCR := tt.source[i] == '\r' && i+1 < len(tt.source) && tt.source[i+1] == '\n'
				if l.pendingCR != wantPendingCR {
					t.Fatalf("pendingCR after segment %d = %v, want %v", i, l.pendingCR, wantPendingCR)
				}
			}
			if got := l.position(); got != tt.want {
				t.Fatalf("position = %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestLexBinaryPayloadCRAtBoundaryWithFollowingLF(t *testing.T) {
	tests := []struct {
		name      string
		source    []byte
		wantValue string
		wantEOF   Position
		wantNext  *Position
	}{
		{
			name:      "CR-in-payload-LF-outside",
			source:    []byte{142, 1, '\r', '\n', 'x'},
			wantValue: "\r",
			wantEOF:   Position{Offset: 5, Line: 2, Column: 2},
			wantNext:  &Position{Offset: 4, Line: 2, Column: 1},
		},
		{
			name:      "CR-in-payload-followed-by-name",
			source:    []byte{142, 1, '\r', 'x'},
			wantValue: "\r",
			wantEOF:   Position{Offset: 4, Line: 2, Column: 2},
			wantNext:  &Position{Offset: 3, Line: 2, Column: 1},
		},
		{
			name:      "LF-in-payload-followed-by-name",
			source:    []byte{142, 1, '\n', 'x'},
			wantValue: "\n",
			wantEOF:   Position{Offset: 4, Line: 2, Column: 2},
			wantNext:  &Position{Offset: 3, Line: 2, Column: 1},
		},
		{
			name:      "CRLF-entirely-in-payload",
			source:    []byte{142, 2, '\r', '\n', 'x'},
			wantValue: "\r\n",
			wantEOF:   Position{Offset: 5, Line: 2, Column: 2},
			wantNext:  &Position{Offset: 4, Line: 2, Column: 1},
		},
		{
			name:      "CR-at-end-of-input",
			source:    []byte{142, 1, '\r'},
			wantValue: "\r",
			wantEOF:   Position{Offset: 3, Line: 2, Column: 1},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := New(tt.source).All()
			if err != nil {
				t.Fatalf("scan binary string: %v", err)
			}
			if tokens[0].Kind != String || tokens[0].Value != tt.wantValue {
				t.Fatalf("binary string = %#v, want %q", tokens[0], tt.wantValue)
			}
			if tt.wantNext != nil {
				if len(tokens) != 3 || tokens[1].Kind != Name || tokens[1].Value != "x" {
					t.Fatalf("following tokens = %#v, want name x and EOF", tokens)
				}
				if tokens[1].Start != *tt.wantNext {
					t.Fatalf("following token position = %+v, want %+v", tokens[1].Start, *tt.wantNext)
				}
			} else if len(tokens) != 2 || tokens[1].Kind != EOF {
				t.Fatalf("tokens = %#v, want binary string and EOF", tokens)
			}
			if tokens[len(tokens)-1].End != tt.wantEOF {
				t.Fatalf("EOF position = %+v, want %+v", tokens[len(tokens)-1].End, tt.wantEOF)
			}
		})
	}
}

func TestLexErrorFormatting(t *testing.T) {
	err := (&LexError{
		Position: Position{Offset: 7, Line: 3, Column: 5},
		Message:  "bad token",
	}).Error()
	if err != "lexer: bad token at 3:5" {
		t.Fatalf("LexError.Error() = %q", err)
	}

	var nilError *LexError
	if got, want := nilError.Error(), "lexer: <nil>"; got != want {
		t.Fatalf("nil LexError.Error() = %q, want %q", got, want)
	}
}

// TestLexerGrammarHelperBoundaries keeps the lexical grammar's small
// predicates and decoders covered in one module-level test file. These helpers
// define the exact boundary between PostScript tokens and malformed input.
func TestLexerGrammarHelperBoundaries(t *testing.T) {
	t.Run("number-syntax", func(t *testing.T) {
		for _, tt := range []struct {
			source string
			want   any
			ok     bool
		}{
			{"0", int64(0), true},
			{"+17", int64(17), true},
			{"-17", int64(-17), true},
			{"16#ff", int64(255), true},
			{"2#111", int64(7), true},
			{"36#z", int64(35), true},
			{"0.5", float64(0.5), true},
			{".5", float64(0.5), true},
			{"1.", float64(1), true},
			{"1e+2", float64(100), true},
			{"NaN", nil, false},
			{"1e", nil, false},
			{"1#2", nil, false},
			{"37#z", nil, false},
			{"2#2", nil, false},
			{"--1", nil, false},
		} {
			got, ok := parseNumber(tt.source)
			if ok != tt.ok || (ok && got != tt.want) {
				t.Errorf("parseNumber(%q) = (%#v, %v), want (%#v, %v)", tt.source, got, ok, tt.want, tt.ok)
			}
		}
		for _, tt := range []struct {
			source string
			want   bool
		}{
			{"1", true}, {"-1", true}, {"16#ff", true}, {"1.0", true},
			{".5", true}, {"1e-2", true}, {"NaN", false}, {"1e", false},
			{"1#x", false}, {"37#z", false}, {"", false},
		} {
			if got := numericSyntax(tt.source); got != tt.want {
				t.Errorf("numericSyntax(%q) = %v, want %v", tt.source, got, tt.want)
			}
		}
	})

	t.Run("numeric-predicates", func(t *testing.T) {
		for _, tt := range []struct {
			source string
			base   int
			want   bool
		}{
			{"0", 2, true}, {"101", 2, true}, {"102", 2, false},
			{"z", 36, true}, {"Z", 36, true}, {"g", 16, false},
			{"", 10, false}, {"-", 10, false}, {"12", 1, false},
		} {
			if got := radixDigits(tt.source, tt.base); got != tt.want {
				t.Errorf("radixDigits(%q, %d) = %v, want %v", tt.source, tt.base, got, tt.want)
			}
		}
		for _, tt := range []struct {
			source string
			want   bool
		}{
			{"0", true}, {"123", true}, {"", false}, {"12a", false},
		} {
			if got := decimalDigits(tt.source); got != tt.want {
				t.Errorf("decimalDigits(%q) = %v, want %v", tt.source, got, tt.want)
			}
		}
		for _, tt := range []struct {
			source string
			want   bool
		}{
			{"1", true}, {"+1", true}, {"-1", true}, {"+", false},
			{"-", false}, {"", false}, {"1.0", false},
		} {
			if got := signedDecimalDigits(tt.source); got != tt.want {
				t.Errorf("signedDecimalDigits(%q) = %v, want %v", tt.source, got, tt.want)
			}
		}
		for _, tt := range []struct {
			source string
			want   bool
		}{
			{"0", true}, {".5", true}, {"1.", true}, {"1e2", true},
			{"-1.2E-3", true}, {"+.5", true}, {".", false}, {"e2", false},
			{"1e", false}, {"1e+", false}, {"1.2.3", false}, {"NaN", false},
		} {
			if got := realSyntax(tt.source); got != tt.want {
				t.Errorf("realSyntax(%q) = %v, want %v", tt.source, got, tt.want)
			}
		}
	})

	t.Run("byte-predicates-and-hex-decoder", func(t *testing.T) {
		for _, b := range []byte{0, 9, 10, 12, 13, 32} {
			if !isWhite(b) {
				t.Errorf("isWhite(0x%02x) = false", b)
			}
		}
		for _, b := range []byte{'(', ')', '<', '>', '[', ']', '{', '}', '/', '%'} {
			if !isDelimiterOrSpace(b) {
				t.Errorf("isDelimiterOrSpace(0x%02x) = false", b)
			}
		}
		for _, b := range []byte{128, 129, 158, 159} {
			if !isBinaryTokenIntroducer(b) {
				t.Errorf("isBinaryTokenIntroducer(0x%02x) = false", b)
			}
			if isDelimiterOrSpace(b) {
				t.Errorf("isDelimiterOrSpace(0x%02x) = true for binary introducer", b)
			}
		}
		for _, b := range []byte{127, 160} {
			if isBinaryTokenIntroducer(b) {
				t.Errorf("isBinaryTokenIntroducer(0x%02x) = true outside range", b)
			}
		}
		for _, b := range []byte{'a', 'f', 'A', 'F', '0', '9'} {
			if !isHex(b) {
				t.Errorf("isHex(%q) = false", b)
			}
		}
		for _, b := range []byte{'g', 'G', '/', 0xff} {
			if isHex(b) {
				t.Errorf("isHex(0x%02x) = true", b)
			}
		}
		if got := lower('Z'); got != 'z' {
			t.Errorf("lower('Z') = %q, want z", got)
		}
		if got := lower('z'); got != 'z' {
			t.Errorf("lower('z') = %q, want z", got)
		}
		dst := make([]byte, 2)
		if n, err := hexDecode(dst, []byte("41ff")); err != nil || n != 2 || !bytes.Equal(dst, []byte{0x41, 0xff}) {
			t.Errorf("hexDecode valid input = (%d, %v, %x)", n, err, dst)
		}
		if _, err := hexDecode(make([]byte, 1), []byte("0")); err == nil {
			t.Error("hexDecode accepted mismatched input length")
		}
		if _, err := hexDecode(make([]byte, 1), []byte("0g")); err == nil {
			t.Error("hexDecode accepted non-hex input")
		}
	})
}

// TestLexerByteGrammarExhaustive checks the complete byte domain rather than
// relying on representative ASCII samples. PostScript names are byte-oriented,
// and the binary-token introducer range is part of the lexical boundary.

// TestLexerEveryBinaryIntroducerTerminatesWordAndName exhaustively checks
// that each binary token introducer ends both executable and prefixed names.
func TestLexerEveryBinaryIntroducerTerminatesWordAndName(t *testing.T) {
	for value := 128; value <= 159; value++ {
		introducer := byte(value)
		t.Run(fmt.Sprintf("byte-%d", value), func(t *testing.T) {
			for _, tc := range []struct {
				name   string
				source []byte
				kind   Kind
			}{
				{name: "word", source: []byte{'x', introducer}, kind: Name},
				{name: "literal-name", source: []byte{'/', 'x', introducer}, kind: LiteralName},
				{name: "immediately-evaluated-name", source: []byte{'/', '/', 'x', introducer}, kind: ImmediatelyEvaluatedName},
			} {
				t.Run(tc.name, func(t *testing.T) {
					l := New(tc.source)
					tok, err := l.Next()
					if err != nil {
						t.Fatalf("Next() error = %v", err)
					}
					if tok.Kind != tc.kind || tok.Value != "x" {
						t.Fatalf("token = (%s, %#v), want (%s, %q)", tok.Kind, tok.Value, tc.kind, "x")
					}
					wantText := string(tc.source[:len(tc.source)-1])
					if tok.Text != wantText {
						t.Errorf("token text = % x, want % x", []byte(tok.Text), []byte(wantText))
					}
					wantEnd := len(wantText)
					if tok.Start != (Position{Offset: 0, Line: 1, Column: 1}) {
						t.Errorf("token start = %+v, want offset 0 at 1:1", tok.Start)
					}
					if tok.End != (Position{Offset: wantEnd, Line: 1, Column: wantEnd + 1}) {
						t.Errorf("token end = %+v, want offset %d at 1:%d", tok.End, wantEnd, wantEnd+1)
					}
					if l.off != wantEnd {
						t.Fatalf("lexer offset = %d, want introducer offset %d", l.off, wantEnd)
					}
				})
			}
		})
	}
}

func TestLexerByteGrammarExhaustive(t *testing.T) {
	isDelimiter := func(b byte) bool {
		switch b {
		case '(', ')', '<', '>', '[', ']', '{', '}', '/', '%':
			return true
		default:
			return false
		}
	}
	for value := 0; value < 256; value++ {
		b := byte(value)
		wantWhite := b == 0 || b == 9 || b == 10 || b == 12 || b == 13 || b == 32
		wantDelimiterOrSpace := wantWhite || isDelimiter(b)
		if got := isWhite(b); got != wantWhite {
			t.Errorf("isWhite(0x%02x) = %v, want %v", b, got, wantWhite)
		}
		if got := isDelimiterOrSpace(b); got != wantDelimiterOrSpace {
			t.Errorf("isDelimiterOrSpace(0x%02x) = %v, want %v", b, got, wantDelimiterOrSpace)
		}
		wantBinaryIntroducer := b >= 128 && b <= 159
		if got := isBinaryTokenIntroducer(b); got != wantBinaryIntroducer {
			t.Errorf("isBinaryTokenIntroducer(0x%02x) = %v, want %v", b, got, wantBinaryIntroducer)
		}
		wantHex := b >= '0' && b <= '9' || b >= 'a' && b <= 'f' || b >= 'A' && b <= 'F'
		if got := isHex(b); got != wantHex {
			t.Errorf("isHex(0x%02x) = %v, want %v", b, got, wantHex)
		}
		wantLower := b
		if b >= 'A' && b <= 'Z' {
			wantLower += 'a' - 'A'
		}
		if got := lower(b); got != wantLower {
			t.Errorf("lower(0x%02x) = 0x%02x, want 0x%02x", b, got, wantLower)
		}
		if wantHex {
			var want byte
			switch {
			case b >= '0' && b <= '9':
				want = b - '0'
			case b >= 'a' && b <= 'f':
				want = b - 'a' + 10
			default:
				want = b - 'A' + 10
			}
			if got := hexValue(b); got != want {
				t.Errorf("hexValue(0x%02x) = %d, want %d", b, got, want)
			}
		}
	}
}

// TestLexerKindStringExhaustive keeps the public token-kind diagnostics in
// sync with the complete token enumeration, including invalid future values.
func TestLexerKindStringExhaustive(t *testing.T) {
	want := []string{
		"Illegal", "EOF", "Integer", "Real", "Name", "LiteralName", "String",
		"[", "]", "{", "}", "<<", ">>", "ImmediatelyEvaluatedName", "Boolean",
		"HomogeneousNumberArray", "EncodedName", "BinaryObjectSequence", "Null", "Mark",
	}
	for value, expected := range want {
		if got := Kind(value).String(); got != expected {
			t.Errorf("Kind(%d).String() = %q, want %q", value, got, expected)
		}
	}
	for _, value := range []uint8{20, 127, 255} {
		if got := Kind(value).String(); got != "Illegal" {
			t.Errorf("unknown Kind(%d).String() = %q, want Illegal", value, got)
		}
	}
}

// TestDecodeBinaryObjectSequenceMetadataGuards exercises the decoder directly,
// independently of the token scanner's header validation.
func TestDecodeBinaryObjectSequenceMetadataGuards(t *testing.T) {
	tests := []struct {
		name      string
		typ       byte
		topCount  int
		totalSize int
		payload   []byte
		little    bool
		want      string
	}{
		{name: "invalid token type", typ: 127, topCount: 1, totalSize: 12, payload: make([]byte, 8), want: "invalid binary object sequence token type"},
		{name: "byte order mismatch", typ: 129, topCount: 1, totalSize: 12, payload: make([]byte, 8), little: false, want: "byte order does not match"},
		{name: "zero top-level count", typ: 128, topCount: 0, totalSize: 12, payload: make([]byte, 8), want: "must be non-zero"},
		{name: "negative top-level count", typ: 128, topCount: -1, totalSize: 12, payload: make([]byte, 8), want: "must be non-zero"},
		{name: "total size smaller than payload", typ: 128, topCount: 1, totalSize: 7, payload: make([]byte, 8), want: "smaller than payload"},
		{name: "invalid header size", typ: 128, topCount: 1, totalSize: 13, payload: make([]byte, 8), want: "invalid sequence header size"},
		{name: "normal header count overflow", typ: 128, topCount: 256, totalSize: 4, want: "top-level object count 256 exceeds the 4-byte header limit 255"},
		{name: "extended header count overflow", typ: 128, topCount: 65536, totalSize: 8, want: "top-level object count 65536 exceeds the 8-byte header limit 65535"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := decodeBinaryObjectSequence(tt.typ, tt.topCount, tt.totalSize, tt.payload, tt.little, nil)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("decodeBinaryObjectSequence() error = %v, want substring %q", err, tt.want)
			}
		})
	}
}

// TestScanBinaryObjectSequenceEntryGuards verifies the binary object
// sequence decoder rejects invalid internal scanner state before slicing.
func TestScanBinaryObjectSequenceEntryGuards(t *testing.T) {
	start := Position{Offset: 7, Line: 3, Column: 2}
	tests := []struct {
		name        string
		lexer       *Lexer
		typ         byte
		wantMessage string
	}{
		{name: "nil lexer", lexer: nil, typ: 128, wantMessage: "nil lexer"},
		{name: "invalid token below range", lexer: New(nil), typ: 127, wantMessage: "invalid binary object sequence token type"},
		{name: "invalid token above range", lexer: New(nil), typ: 132, wantMessage: "invalid binary object sequence token type"},
		{name: "negative offset", lexer: &Lexer{src: []byte{1}, off: -1}, typ: 128, wantMessage: "outside input bounds"},
		{name: "offset past input", lexer: &Lexer{src: []byte{1}, off: 2}, typ: 128, wantMessage: "outside input bounds"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.lexer.scanBinaryObjectSequence(start, tt.typ)
			if err == nil {
				t.Fatal("scanBinaryObjectSequence() error = nil, want LexError")
			}
			lexErr, ok := err.(*LexError)
			if !ok {
				t.Fatalf("error type = %T, want *LexError", err)
			}
			if lexErr.Position != start {
				t.Errorf("error position = %+v, want %+v", lexErr.Position, start)
			}
			if !strings.Contains(lexErr.Message, tt.wantMessage) {
				t.Errorf("error message = %q, want substring %q", lexErr.Message, tt.wantMessage)
			}
		})
	}
}

// TestScanBinaryEntryGuards covers invalid internal entry states without
// allowing a nil receiver, EOF, or a non-binary byte to panic or consume data.
func TestScanBinaryEntryGuards(t *testing.T) {
	start := Position{Offset: 4, Line: 2, Column: 3}
	tests := []struct {
		name        string
		lexer       *Lexer
		wantMessage string
		wantOffset  int
	}{
		{name: "nil lexer", lexer: nil, wantMessage: "nil lexer"},
		{name: "eof", lexer: New(nil), wantMessage: "unexpected end of input"},
		{name: "ascii byte", lexer: New([]byte("x")), wantMessage: "invalid binary token introducer"},
		{name: "low control byte", lexer: New([]byte{127}), wantMessage: "invalid binary token introducer"},
		{name: "high byte outside binary range", lexer: New([]byte{160}), wantMessage: "invalid binary token introducer"},
		{name: "negative offset", lexer: &Lexer{src: []byte{128}, off: -1}, wantMessage: "outside input bounds", wantOffset: -1},
		{name: "offset past input", lexer: &Lexer{src: []byte{128}, off: 2}, wantMessage: "outside input bounds", wantOffset: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := tt.lexer.scanBinary(start)
			if err == nil {
				t.Fatal("scanBinary() error = nil, want LexError")
			}
			lexErr, ok := err.(*LexError)
			if !ok {
				t.Fatalf("error type = %T, want *LexError", err)
			}
			if lexErr.Position != start {
				t.Errorf("error position = %+v, want %+v", lexErr.Position, start)
			}
			if !strings.Contains(lexErr.Message, tt.wantMessage) {
				t.Errorf("error message = %q, want substring %q", lexErr.Message, tt.wantMessage)
			}
			if tt.lexer != nil && tt.lexer.off != tt.wantOffset {
				t.Errorf("lexer offset = %d, want unchanged offset %d", tt.lexer.off, tt.wantOffset)
			}
		})
	}
}

// TestScanWordRejectsEmptyInternalInput exercises defensive branches used
// when scanWord is called directly with a delimiter or at end of input.
func TestScanWordRejectsEmptyInternalInput(t *testing.T) {
	tests := []struct {
		name        string
		source      string
		wantMessage string
	}{
		{name: "array end", source: "]", wantMessage: "unexpected byte"},
		{name: "parenthesis end", source: ")", wantMessage: "unexpected byte"},
		{name: "space", source: " ", wantMessage: "unexpected byte"},
		{name: "comment", source: "%", wantMessage: "unexpected byte"},
		{name: "eof", source: "", wantMessage: "unexpected end of input"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New([]byte(tt.source))
			start := l.position()
			token, err := l.scanWord(start)
			if err == nil {
				t.Fatalf("scanWord(%q) = (%#v, nil), want lexical error", tt.source, token)
			}
			lexErr, ok := err.(*LexError)
			if !ok {
				t.Fatalf("error type = %T, want *LexError", err)
			}
			if lexErr.Position != start {
				t.Errorf("error position = %+v, want %+v", lexErr.Position, start)
			}
			if !strings.Contains(lexErr.Message, tt.wantMessage) {
				t.Errorf("error message = %q, want substring %q", lexErr.Message, tt.wantMessage)
			}
			if l.off != 0 {
				t.Errorf("lexer offset = %d, want unchanged offset 0", l.off)
			}
		})
	}

	// When the byte limit stops after CR, the following LF must complete the
	// same physical newline without incrementing the line a second time.
	l := New([]byte("a\r\nb"))
	l.advanceN(2)
	l.advance()
	if got, want := l.position(), (Position{Offset: 3, Line: 2, Column: 1}); got != want {
		t.Fatalf("position after consuming boundary LF = %+v, want %+v", got, want)
	}
	l.advance()
	if got, want := l.position(), (Position{Offset: 4, Line: 2, Column: 2}); got != want {
		t.Fatalf("position after byte following boundary CRLF = %+v, want %+v", got, want)
	}
}

// TestLexerAdvanceNBoundaries exercises the bounded byte-advance helper at
// empty, negative, exact-end, and beyond-end counts. CRLF remains one line.
func TestLexerAdvanceNBoundaries(t *testing.T) {
	tests := []struct {
		name  string
		input string
		count int
		want  Position
	}{
		{name: "negative count", input: "abc", count: -1, want: Position{Offset: 0, Line: 1, Column: 1}},
		{name: "zero count", input: "abc", count: 0, want: Position{Offset: 0, Line: 1, Column: 1}},
		{name: "exact input length", input: "abc", count: 3, want: Position{Offset: 3, Line: 1, Column: 4}},
		{name: "count beyond input", input: "abc", count: 8, want: Position{Offset: 3, Line: 1, Column: 4}},
		{name: "maximum integer count", input: "abc", count: math.MaxInt, want: Position{Offset: 3, Line: 1, Column: 4}},
		{name: "CRLF pair", input: "a\r\nb", count: 3, want: Position{Offset: 3, Line: 2, Column: 1}},
		{name: "stop between CR and LF", input: "a\r\nb", count: 2, want: Position{Offset: 2, Line: 2, Column: 1}},
		{name: "stop before CRLF", input: "a\r\nb", count: 1, want: Position{Offset: 1, Line: 1, Column: 2}},
		{name: "empty input", input: "", count: 1, want: Position{Offset: 0, Line: 1, Column: 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New([]byte(tt.input))
			l.advanceN(tt.count)
			if got := l.position(); got != tt.want {
				t.Errorf("position after advanceN(%d) = %+v, want %+v", tt.count, got, tt.want)
			}
		})
	}
	// advanceN is intentionally safe on a nil receiver, matching its bounded
	// no-op contract for non-positive counts and exhausted input.
	var nilLexer *Lexer
	nilLexer.advanceN(1)

}

// TestLexBinaryRejectsReservedRepresentations covers malformed representation
// selectors and invalid boolean payloads in standalone binary tokens.
func TestLexBinaryRejectsReservedRepresentations(t *testing.T) {
	tests := []struct {
		name           string
		source         []byte
		want           string
		wantNextOffset int
	}{
		{name: "fixed point selector", source: []byte{137, 48}, want: "invalid fixed-point representation", wantNextOffset: 2},
		{name: "boolean payload", source: []byte{141, 2}, want: "invalid binary boolean value", wantNextOffset: 2},
		{name: "homogeneous array selector", source: []byte{149, 50, 0, 0}, want: "invalid homogeneous-array representation", wantNextOffset: 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := append(append([]byte(nil), tt.source...), '4', '2')
			lexer := New(source)
			_, err := lexer.Next()
			if err == nil {
				t.Fatal("Next() error = nil, want malformed binary token error")
			}
			lexErr, ok := err.(*LexError)
			if !ok {
				t.Fatalf("error type = %T, want *LexError", err)
			}
			if !strings.Contains(lexErr.Message, tt.want) {
				t.Errorf("error message = %q, want substring %q", lexErr.Message, tt.want)
			}
			if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
				t.Errorf("error position = %+v, want binary token start", lexErr.Position)
			}

			next, nextErr := lexer.Next()
			if nextErr != nil {
				t.Fatalf("Next() after malformed binary token: %v", nextErr)
			}
			if next.Kind != Integer || next.Value != int64(42) {
				t.Fatalf("recovery token = %#v, want integer 42", next)
			}
			if next.Start.Offset != tt.wantNextOffset || next.End.Offset != tt.wantNextOffset+2 {
				t.Errorf("recovery token span = %d..%d, want %d..%d", next.Start.Offset, next.End.Offset, tt.wantNextOffset, tt.wantNextOffset+2)
			}
			eof, eofErr := lexer.Next()
			if eofErr != nil || eof.Kind != EOF || eof.Start.Offset != len(source) {
				t.Errorf("EOF = %#v, error = %v; want EOF at %d", eof, eofErr, len(source))
			}
		})
	}
}

// TestDecodeBinaryObjectSequenceRejectsInvalidSystemNameReferences covers
// reserved negative name lengths and unresolved system-name references in BOS
// object records. The value field for a -1 name length is unsigned uint32.
func TestDecodeBinaryObjectSequenceRejectsInvalidSystemNameReferences(t *testing.T) {
	resolver := SystemNameResolverFunc(func(uint32) (string, bool) {
		return "", false
	})
	tests := []struct {
		name     string
		length   uint16
		value    uint32
		resolver SystemNameResolver
		want     string
	}{
		{
			name:   "reserved negative name length",
			length: 0xfffe,
			value:  0,
			want:   "reserved negative name length",
		},
		{
			name:   "minimum signed name length",
			length: 0x8000,
			value:  0,
			want:   "reserved negative name length",
		},
		{
			name:     "undefined resolved system name",
			length:   0xffff,
			value:    7,
			resolver: resolver,
			want:     "undefined system name index",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			payload := bosObject(3, tt.length, tt.value, false)
			_, err := decodeBinaryObjectSequence(128, 1, 12, payload, false, tt.resolver)
			if err == nil {
				t.Fatal("decodeBinaryObjectSequence() error = nil, want malformed system-name error")
			}
			if !strings.Contains(err.Error(), tt.want) {
				t.Errorf("error = %q, want substring %q", err, tt.want)
			}
		})
	}
}

// TestDecodeBinaryObjectSequenceValidatesArrayRecordRanges distinguishes
// payload bounds from the stricter object-record region bounds.
func TestDecodeBinaryObjectSequenceValidatesArrayRecordRanges(t *testing.T) {
	tests := []struct {
		name    string
		payload []byte
		want    string
	}{
		{
			name:    "unaligned offset",
			payload: bosObject(9, 1, 1, false),
			want:    "array offset is not 8-byte aligned",
		},
		{
			name:    "outside payload",
			payload: bosObject(9, 2, 0, false),
			want:    "array range is outside sequence bounds",
		},
		{
			name: "inside payload but outside record region",
			payload: append(
				bosObject(9, 2, 8, false),
				append(bosObject(5, 8, 16, false), []byte("12345678")...)...,
			),
			want: "object-record region overlaps string or name data",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := decodeBinaryObjectSequence(128, 1, 4+len(tt.payload), tt.payload, false, nil)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("decodeBinaryObjectSequence() error = %v, want %q", err, tt.want)
			}
		})
	}
}

// TestDecodeBinaryObjectSequenceRejectsPartialObjectRecord checks that a
// character-data offset cannot split the fixed-width object-record area.
func TestDecodeBinaryObjectSequenceRejectsPartialObjectRecord(t *testing.T) {
	payload := append(bosObject(1, 0, 7, false), bosObject(1, 0, 8, false)...)
	payload = append(payload, 0xff)
	_, err := decodeBinaryObjectSequence(128, 1, 4+len(payload), payload, false, nil)
	if err == nil || !strings.Contains(err.Error(), "object-record region boundary is not 8-byte aligned") {
		t.Fatalf("decodeBinaryObjectSequence() error = %v, want partial-record boundary error", err)
	}
}

// TestDecodeBinaryObjectSequenceRejectsCharacterDataOffsetsOutsidePayload
// exercises the independent name and string offset guards.
func TestDecodeBinaryObjectSequenceRejectsCharacterDataOffsetsOutsidePayload(t *testing.T) {
	tests := []struct {
		name   string
		object []byte
		want   string
	}{
		{
			name:   "name offset",
			object: bosObject(3, 1, 8, false),
			want:   "name offset is outside sequence bounds",
		},
		{
			name:   "string offset",
			object: bosObject(5, 1, 8, false),
			want:   "string offset is outside sequence bounds",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := decodeBinaryObjectSequence(128, 1, 12, tt.object, false, nil)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("decodeBinaryObjectSequence() error = %v, want %q", err, tt.want)
			}
		})
	}
}

// TestDecodeBinaryObjectSequenceRejectsInconsistentDeclaredSizes checks the
// decoder's payload-length and inferred-header-size preconditions.
func TestDecodeBinaryObjectSequenceRejectsInconsistentDeclaredSizes(t *testing.T) {
	payload := bosObject(1, 0, 7, false)
	tests := []struct {
		name      string
		totalSize int
		want      string
	}{
		{
			name:      "declared size smaller than payload",
			totalSize: 7,
			want:      "sequence length is smaller than payload",
		},
		{
			name:      "inferred header size is invalid",
			totalSize: 8,
			want:      "invalid sequence header size",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := decodeBinaryObjectSequence(128, 1, tt.totalSize, payload, false, nil)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("decodeBinaryObjectSequence() error = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestPLRMSystemNameTableIndices(t *testing.T) {
	resolver := PLRMSystemNameTable{}
	tests := []struct {
		index uint32
		want  string
		ok    bool
	}{
		{0, "abs", true},
		{48, "cvs", true},
		{49, "cvs", true},
		{225, "setpattern", true},
		{226, "", false},
		{255, "", false},
		{256, "=", true},
		{368, "wait", true},
		{376, "A", true},
		{427, "z", true},
		{428, "setvmthreshold", true},
		{429, "<<", true},
		{430, ">>", true},
		{480, "DeviceN", true},
		{481, "", false},
	}
	for _, tt := range tests {
		got, ok := resolver.ResolveSystemName(tt.index)
		if got != tt.want || ok != tt.ok {
			t.Errorf("ResolveSystemName(%d) = (%q, %v), want (%q, %v)", tt.index, got, ok, tt.want, tt.ok)
		}
	}
}

func TestLexBinaryTokensResolvePLRMSystemNames(t *testing.T) {
	for _, tt := range []struct {
		token    byte
		wantKind Kind
	}{
		{145, LiteralName},
		{146, Name},
	} {
		tokens, err := NewWithSystemNameResolver([]byte{tt.token, 0}, PLRMSystemNameTable{}).All()
		if err != nil {
			t.Fatal(err)
		}
		if tokens[0].Kind != tt.wantKind || tokens[0].Value != "abs" {
			t.Fatalf("token %d = (%v, %#v), want (%v, abs)", tt.token, tokens[0].Kind, tokens[0].Value, tt.wantKind)
		}
	}
	if _, err := NewWithSystemNameResolver([]byte{146, 226}, PLRMSystemNameTable{}).All(); err == nil {
		t.Fatal("binary token accepted unassigned system-name index 226")
	}
}

func TestLexBinaryObjectSequenceResolvesPLRMSystemNames(t *testing.T) {
	for _, objectType := range []byte{3, 6} {
		record := bosObject(objectType, 0xffff, 0, false)
		record[1] = 1
		source := bosNormal(128, 1, record, false)
		tokens, err := NewWithSystemNameResolver(source, PLRMSystemNameTable{}).All()
		if err != nil {
			t.Fatalf("object type %d: %v", objectType, err)
		}
		seq, ok := tokens[0].Value.(*BinaryObjectSequenceData)
		if !ok || len(seq.Objects) != 1 || seq.Objects[0].Value != "abs" {
			t.Fatalf("object type %d resolved sequence = %#v", objectType, tokens[0].Value)
		}
	}
}

// TestLexPLRMNumberGrammarConformance keeps the published PostScript number
// forms together as a small language-level regression corpus. The examples
// follow PLRM 3rd ed., section 3.2 (Numbers).
func TestLexPLRMNumberGrammarConformance(t *testing.T) {
	tests := []struct {
		source string
		kind   Kind
		value  any
	}{
		{"123", Integer, int64(123)},
		{"-98", Integer, int64(-98)},
		{"43445", Integer, int64(43445)},
		{"0", Integer, int64(0)},
		{"+17", Integer, int64(17)},
		{"-.002", Real, float64(-0.002)},
		{"34.5", Real, float64(34.5)},
		{"-3.62", Real, float64(-3.62)},
		{"123.6e10", Real, float64(123.6e10)},
		{"1.0E-5", Real, float64(1.0e-5)},
		{"1E6", Real, float64(1e6)},
		{"-1.", Real, float64(-1)},
		{"0.0", Real, float64(0)},
		{".0", Real, float64(0)},
		{"+.0", Real, float64(0)},
		{"0.", Real, float64(0)},
		{"+0.", Real, float64(0)},
		{"-0.", Real, float64(0)},
		{"0e0", Real, float64(0)},
		{"+0E+0", Real, float64(0)},
		{"-.1e+2", Real, float64(-10)},
		{"1.e-2", Real, float64(0.01)},
		{"+0.0", Real, float64(0)},
		{"+.5", Real, float64(0.5)},
		{"-.5", Real, float64(-0.5)},
		{"1.e2", Real, float64(100)},
		{"1E-6", Real, float64(1e-6)},
		{"8#1777", Integer, int64(1023)},
		{"16#FFFE", Integer, int64(65534)},
		{"2#1000", Integer, int64(8)},
		{"36#z", Integer, int64(35)},
		{"36#Z", Integer, int64(35)},
		{"2#111111", Integer, int64(63)},
		{"8#10", Integer, int64(8)},
		{"10#09", Integer, int64(9)},
		{"36#10", Integer, int64(36)},
		{"000123", Integer, int64(123)},
		{"+000", Integer, int64(0)},
		{"-000", Integer, int64(0)},
	}
	for _, tt := range tests {
		t.Run(tt.source, func(t *testing.T) {
			tokens, err := New([]byte(tt.source)).All()
			if err != nil {
				t.Fatalf("Lex(%q) error = %v", tt.source, err)
			}
			if len(tokens) != 2 || tokens[0].Kind != tt.kind || tokens[0].Text != tt.source {
				t.Fatalf("Lex(%q) first token = %#v, want kind %v and original text", tt.source, tokens[0], tt.kind)
			}
			switch want := tt.value.(type) {
			case int64:
				if got, ok := tokens[0].Value.(int64); !ok || got != want {
					t.Fatalf("Lex(%q) value = %#v, want int64(%d)", tt.source, tokens[0].Value, want)
				}
			case float64:
				if got, ok := tokens[0].Value.(float64); !ok || math.Abs(got-want) > math.Abs(want)*1e-12+1e-15 {
					t.Fatalf("Lex(%q) value = %#v, want float64(%g)", tt.source, tokens[0].Value, want)
				}
			}
			if tokens[1].Kind != EOF {
				t.Fatalf("Lex(%q) terminator = %v, want EOF", tt.source, tokens[1].Kind)
			}
		})
	}
}

// TestLexPLRMNumericLookalikesRemainNames verifies that numeric-looking words
// outside the PostScript number grammar remain executable names.
func TestLexPLRMNumericLookalikesRemainNames(t *testing.T) {
	for _, source := range []string{
		"23A", "1e", "1e+", "1.2.3", "1e2e3",
		"+", ".", "-.", "1e-", "1e++2", "16#", "16#gg", "37#z", "1#1",
	} {
		t.Run(source, func(t *testing.T) {
			tokens, err := New([]byte(source)).All()
			if err != nil {
				t.Fatalf("Lex(%q) error = %v", source, err)
			}
			if len(tokens) != 2 || tokens[0].Kind != Name || tokens[0].Value != source {
				t.Fatalf("Lex(%q) = %#v, want one executable name followed by EOF", source, tokens)
			}
		})
	}
}

// TestLexNameEscapesDecodeEveryByteValue verifies the complete two-hex-digit
// escape domain in PostScript names, including bytes that would otherwise be
// delimiters, whitespace, control characters, or binary-token prefixes.
func TestLexNameHashSequencesAreNotByteEscapes(t *testing.T) {
	for _, suffix := range []string{"00", "20", "23", "2F", "28", "29", "FF", "GG", "Q0"} {
		source := "/name#" + suffix
		tokens, err := New([]byte(source)).All()
		if err != nil {
			t.Fatalf("Lex(%q) error = %v", source, err)
		}
		if len(tokens) != 2 || tokens[0].Kind != LiteralName || tokens[0].Value != "name#"+suffix || tokens[1].Kind != EOF {
			t.Fatalf("Lex(%q) = %#v, want literal name %q and EOF", source, tokens, "name#"+suffix)
		}
	}
}

// TestLexStringOctalEscapesExhaustive covers every three-digit octal escape.
// PostScript string escapes consume at most three octal digits and append the
// resulting low byte, so values above 0377 intentionally wrap to one byte.
func TestLexStringOctalEscapesExhaustive(t *testing.T) {
	for value := 0; value < 8*8*8; value++ {
		source := fmt.Sprintf("(\\%03oZ)", value)
		t.Run(fmt.Sprintf("octal-%03o", value), func(t *testing.T) {
			tokens, err := New([]byte(source)).All()
			if err != nil {
				t.Fatalf("Lex(%q) error = %v", source, err)
			}
			want := string([]byte{byte(value), 'Z'})
			if len(tokens) != 2 || tokens[0].Kind != String || tokens[0].Value != want {
				t.Fatalf("Lex(%q) = %#v, want string bytes % x", source, tokens, []byte(want))
			}
			if tokens[0].Text != source || tokens[1].Kind != EOF {
				t.Fatalf("Lex(%q) token text/terminator = %#v", source, tokens)
			}
		})
	}
}

func TestLexStringOctalEscapeConsumesAtMostThreeDigits(t *testing.T) {
	tests := []struct {
		source string
		want   string
	}{
		{source: "(\\1X)", want: string([]byte{1, 'X'})},
		{source: "(\\12X)", want: string([]byte{10, 'X'})},
		{source: "(\\123X)", want: string([]byte{83, 'X'})},
		{source: "(\\1234)", want: string([]byte{83, '4'})},
		{source: "(\\128)", want: string([]byte{10, '8'})},
		{source: "(\\378)", want: string([]byte{31, '8'})},
		{source: "(\\008)", want: string([]byte{0, '8'})},
		{source: "(\\777)", want: string([]byte{255})},
		{source: "(\\7779)", want: string([]byte{255, '9'})},
		{source: "(\\400)", want: string([]byte{0})},
	}
	for _, tt := range tests {
		t.Run(tt.source, func(t *testing.T) {
			tokens, err := New([]byte(tt.source)).All()
			if err != nil {
				t.Fatal(err)
			}
			if tokens[0].Kind != String || tokens[0].Value != tt.want {
				t.Fatalf("value = % x, want % x", []byte(tokens[0].Value.(string)), []byte(tt.want))
			}
		})
	}
}

// TestLexStringOctalEscapePrefixSuffixCrossProduct verifies greedy octal
// escape consumption for every one-, two-, and three-digit prefix followed
// by each decimal digit. Only the first three octal digits belong to the
// escape; a non-octal digit, or any digit after a complete three-digit escape,
// remains ordinary string data.
func TestLexStringOctalEscapePrefixSuffixCrossProduct(t *testing.T) {
	for width := 1; width <= 3; width++ {
		limit := 1
		for i := 0; i < width; i++ {
			limit *= 8
		}
		for value := 0; value < limit; value++ {
			prefix := fmt.Sprintf("%0*o", width, value)
			for suffix := byte('0'); suffix <= '9'; suffix++ {
				digits := prefix
				consumed := len(prefix)
				if consumed < 3 && suffix >= '0' && suffix <= '7' {
					digits += string(suffix)
					consumed++
				}
				octalValue, err := strconv.ParseUint(digits, 8, 64)
				if err != nil {
					t.Fatalf("parse generated octal digits %q: %v", digits, err)
				}

				source := []byte{'(', '\\'}
				source = append(source, prefix...)
				source = append(source, suffix, ')')
				want := []byte{byte(octalValue)}
				if consumed == len(prefix) {
					want = append(want, suffix)
				}

				tokens, err := New(source).All()
				if err != nil {
					t.Fatalf("source %q: All() error = %v", source, err)
				}
				if len(tokens) != 2 || tokens[0].Kind != String || tokens[1].Kind != EOF {
					t.Fatalf("source %q: tokens = %#v, want String and EOF", source, tokens)
				}
				if got := []byte(tokens[0].Value.(string)); !bytes.Equal(got, want) {
					t.Fatalf("source %q: decoded bytes = % x, want % x (consumed %d octal digits)",
						source, got, want, consumed)
				}
				if tokens[0].Text != string(source) {
					t.Fatalf("source %q: token text = %q, want exact source spelling", source, tokens[0].Text)
				}
			}
		}
	}
}

// TestDecodeASCII85TokenPreservesDecoderErrors covers the defensive decoder
// error path independently of scanASCII85, whose prevalidation rejects malformed data.
func TestDecodeASCII85TokenPreservesDecoderErrors(t *testing.T) {
	start := Position{Offset: 0, Line: 1, Column: 1}
	tests := []struct {
		name    string
		source  []byte
		wantErr bool
		want    string
	}{
		{name: "empty payload", source: nil, want: ""},
		{name: "valid payload", source: []byte("87cURD_*#TDfTZ)+T"), want: "Hello, world!"},
		{name: "invalid alphabet byte", source: []byte("v"), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := New(tt.source)
			lexer.off = len(tt.source)
			token, err := lexer.decodeASCII85Token(start, tt.source)
			if (err != nil) != tt.wantErr {
				t.Fatalf("decodeASCII85Token(%q) error = %v, wantErr %v", tt.source, err, tt.wantErr)
			}
			if tt.wantErr {
				lexErr, ok := err.(*LexError)
				if !ok {
					t.Fatalf("error type = %T, want *LexError", err)
				}
				if lexErr.Position != start || !strings.HasPrefix(lexErr.Message, "invalid ASCII85 string:") {
					t.Fatalf("LexError = %+v, want source position %+v and ASCII85 prefix", lexErr, start)
				}
				return
			}
			if token.Kind != String || token.Value != tt.want {
				t.Fatalf("token = (%s, %q), want String %q", token.Kind, token.Value, tt.want)
			}
		})
	}
}

// TestLexASCII85RejectsOutOfRangeDigitsAndOverflowingTuples exercises the
// character and 32-bit tuple limits of the ASCII85 alphabet.
func TestLexASCII85RejectsOutOfRangeDigitsAndOverflowingTuples(t *testing.T) {
	for _, source := range []string{
		"<~v!!!!~>", // 'v' is outside the ASCII85 digit alphabet.
		"<~!!!!!v~>",
		"<~y!!!!~>", // 'y' is a btoa extension, not a PostScript ASCII85 abbreviation.
		"<~!!!!!y~>",
		"<~!~x>",
		"<~uuuuu~>",
		"<~uu~>", // Padding this partial tuple exceeds the unsigned 32-bit range.
	} {
		t.Run(source, func(t *testing.T) {
			_, err := New([]byte(source)).All()
			if err == nil {
				t.Fatalf("Lex(%q) unexpectedly accepted invalid ASCII85 data", source)
			}
			lexErr, ok := err.(*LexError)
			if !ok {
				t.Fatalf("error type = %T, want *LexError", err)
			}
			if lexErr.Message == "" {
				t.Fatal("LexError message is empty")
			}
		})
	}
}

// TestLexASCII85ErrorsPointToOpeningDelimiter keeps diagnostics anchored to
// the encoded string's opening delimiter rather than an internal decoder byte.
func TestLexASCII85ErrorsPointToOpeningDelimiter(t *testing.T) {
	for _, source := range []string{
		"  <~!~>",
		"\n<~unterminated",
		"\t<~v!!!!~>",
	} {
		_, err := New([]byte(source)).All()
		lexErr, ok := err.(*LexError)
		if !ok {
			t.Fatalf("Lex(%q) error = %#v, want *LexError", source, err)
		}
		start := strings.Index(source, "<~")
		expectedColumn := start - strings.LastIndex(source[:start], "\n")
		expectedLine := strings.Count(source[:start], "\n") + 1
		if lexErr.Position.Offset != start || lexErr.Position.Line != expectedLine || lexErr.Position.Column != expectedColumn {
			t.Errorf("Lex(%q) position = %+v, want opening delimiter at offset %d line %d column %d", source, lexErr.Position, start, expectedLine, expectedColumn)
		}
	}
}

func TestLexFixedPointRejectsEveryUnassignedRepresentation(t *testing.T) {
	// PLRM Table 3.12 assigns fixed-point selectors 0–47 and 128–175.
	// All remaining selector bytes are reserved and must be rejected.
	for rep := 0; rep <= 255; rep++ {
		if rep <= 47 || (rep >= 128 && rep <= 175) {
			continue
		}
		source := []byte{137, byte(rep), 'x'}

		nextLexer := New(source)
		_, nextErr := nextLexer.Next()
		var nextLexErr *LexError
		if !errors.As(nextErr, &nextLexErr) ||
			!strings.Contains(nextLexErr.Message, fmt.Sprintf("invalid fixed-point representation %d", rep)) {
			t.Fatalf("representation %d Next() error = %v, want invalid representation LexError", rep, nextErr)
		}
		if nextLexer.off != 2 {
			t.Errorf("representation %d Next() offset = %d, want 2 after selector", rep, nextLexer.off)
		}

		allLexer := New(source)
		allTokens, allErr := allLexer.All()
		var allLexErr *LexError
		if allTokens != nil || !errors.As(allErr, &allLexErr) ||
			allLexErr.Message != nextLexErr.Message || allLexErr.Position != nextLexErr.Position {
			t.Errorf("representation %d All() = %#v / %v, want nil and same LexError as Next()", rep, allTokens, allErr)
		}
		if allLexer.off != nextLexer.off {
			t.Errorf("representation %d All() offset = %d, Next() offset = %d", rep, allLexer.off, nextLexer.off)
		}
	}
}

func TestLexFixedPointRepresentationCodesExhaustive(t *testing.T) {
	tests := make([]struct {
		code  byte
		size  int
		scale int
		order binary.ByteOrder
	}, 0, 96)
	for code := 0; code <= 31; code++ {
		tests = append(tests, struct {
			code  byte
			size  int
			scale int
			order binary.ByteOrder
		}{byte(code), 4, code, binary.BigEndian})
	}
	for code := 32; code <= 47; code++ {
		tests = append(tests, struct {
			code  byte
			size  int
			scale int
			order binary.ByteOrder
		}{byte(code), 2, code - 32, binary.BigEndian})
	}
	for code := 128; code <= 159; code++ {
		tests = append(tests, struct {
			code  byte
			size  int
			scale int
			order binary.ByteOrder
		}{byte(code), 4, code - 128, binary.LittleEndian})
	}
	for code := 160; code <= 175; code++ {
		tests = append(tests, struct {
			code  byte
			size  int
			scale int
			order binary.ByteOrder
		}{byte(code), 2, code - 160, binary.LittleEndian})
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("representation-%d", tt.code), func(t *testing.T) {
			src := make([]byte, 2+tt.size)
			src[0], src[1] = 137, tt.code
			if tt.size == 4 {
				tt.order.PutUint32(src[2:], 1)
			} else {
				tt.order.PutUint16(src[2:], 1)
			}
			lex := New(src)
			token, err := lex.Next()
			if err != nil {
				t.Fatalf("Next() error: %v", err)
			}
			if tt.scale == 0 {
				if token.Kind != Integer || token.Value != int64(1) {
					t.Fatalf("token = %#v, want integer 1", token)
				}
				return
			}
			want := math.Ldexp(1, -tt.scale)
			if token.Kind != Real || token.Value != want {
				t.Fatalf("token = %#v, want real %g", token, want)
			}
			if token.Text != string(src) {
				t.Fatalf("token text = %v, want exact binary spelling %v", []byte(token.Text), src)
			}
		})
	}
}

// TestLexHomogeneousNumberArrayAssignedRepresentationsExhaustive exercises
// every assigned representation byte from PLRM Table 3.13, including both
// byte orders, both fixed-point widths, and native/IEEE real encodings.
func TestLexHomogeneousNumberArrayAssignedRepresentationsExhaustive(t *testing.T) {
	type representation struct {
		code  byte
		size  int
		scale int
		real  bool
		order binary.ByteOrder
	}
	tests := make([]representation, 0, 100)
	for code := 0; code <= 31; code++ {
		tests = append(tests, representation{code: byte(code), size: 4, scale: code, order: binary.BigEndian})
	}
	for code := 32; code <= 47; code++ {
		tests = append(tests, representation{code: byte(code), size: 2, scale: code - 32, order: binary.BigEndian})
	}
	tests = append(tests,
		representation{code: 48, size: 4, real: true, order: binary.BigEndian},
		representation{code: 49, size: 4, real: true, order: binary.NativeEndian},
	)
	for code := 128; code <= 159; code++ {
		tests = append(tests, representation{code: byte(code), size: 4, scale: code - 128, order: binary.LittleEndian})
	}
	for code := 160; code <= 175; code++ {
		tests = append(tests, representation{code: byte(code), size: 2, scale: code - 160, order: binary.LittleEndian})
	}
	tests = append(tests,
		representation{code: 176, size: 4, real: true, order: binary.LittleEndian},
		representation{code: 177, size: 4, real: true, order: binary.NativeEndian},
	)

	for _, tt := range tests {
		t.Run(fmt.Sprintf("representation-%d", tt.code), func(t *testing.T) {
			src := make([]byte, 4+tt.size)
			src[0], src[1] = 149, tt.code
			if tt.code >= 128 {
				binary.LittleEndian.PutUint16(src[2:4], 1)
			} else {
				binary.BigEndian.PutUint16(src[2:4], 1)
			}
			if tt.real {
				tt.order.PutUint32(src[4:], math.Float32bits(-1.25))
			} else if tt.size == 4 {
				tt.order.PutUint32(src[4:], uint32(0xfffffffe))
			} else {
				tt.order.PutUint16(src[4:], uint16(0xfffe))
			}

			lexer := New(src)
			token, err := lexer.Next()
			if err != nil {
				t.Fatalf("Next() error: %v", err)
			}
			if token.Kind != HomogeneousNumberArray {
				t.Fatalf("token kind = %v, want HomogeneousNumberArray", token.Kind)
			}
			values, ok := token.Value.([]any)
			if !ok || len(values) != 1 {
				t.Fatalf("token value = %#v, want one-element []any", token.Value)
			}
			if tt.real {
				if got, ok := values[0].(float64); !ok || got != -1.25 {
					t.Fatalf("element = %#v, want float64(-1.25)", values[0])
				}
			} else if tt.scale == 0 {
				if got, ok := values[0].(int64); !ok || got != -2 {
					t.Fatalf("element = %#v, want int64(-2)", values[0])
				}
			} else {
				want := math.Ldexp(-2, -tt.scale)
				if got, ok := values[0].(float64); !ok || got != want {
					t.Fatalf("element = %#v, want float64(%g)", values[0], want)
				}
			}
			if token.Text != string(src) {
				t.Fatalf("token text = %v, want original bytes %v", []byte(token.Text), src)
			}
			eof, err := lexer.Next()
			if err != nil || eof.Kind != EOF {
				t.Fatalf("second token = (%v, %v), want EOF", eof.Kind, err)
			}
		})
	}
}

func TestLexASCII85AcceptsEveryPostScriptWhitespaceByte(t *testing.T) {
	whitespace := []byte{0, '\t', '\n', '\f', '\r', ' '}
	for _, b := range whitespace {
		source := append([]byte("<~"), b)
		source = append(source, 'z')
		source = append(source, b)
		source = append(source, []byte("~>")...)
		t.Run(fmt.Sprintf("whitespace-0x%02x", b), func(t *testing.T) {
			tokens, err := New(source).All()
			if err != nil {
				t.Fatalf("lex ASCII85 with whitespace 0x%02x: %v", b, err)
			}
			if len(tokens) != 2 || tokens[0].Kind != String || tokens[0].Value != "\x00\x00\x00\x00" {
				t.Fatalf("tokens = %#v, want one ASCII85 string containing four zero bytes and EOF", tokens)
			}
			if tokens[0].Text != string(source) {
				t.Errorf("token text = %q, want original source %q", tokens[0].Text, source)
			}
			if tokens[1].Kind != EOF || tokens[1].Start.Offset != len(source) {
				t.Errorf("EOF = %#v, want offset %d", tokens[1], len(source))
			}
		})
	}
}

func TestLexASCII85RejectsVerticalTabAsWhitespace(t *testing.T) {
	source := []byte("<~!\v!~>")
	if _, err := New(source).All(); err == nil {
		t.Fatal("vertical tab must not be treated as PostScript whitespace in ASCII85 data")
	}
}

func TestLexBinaryTokenIntroducersTerminateASCIIWordsAndNames(t *testing.T) {
	// Binary token type bytes 128–159 terminate the preceding ASCII token.
	// Their payload bytes are then consumed opaquely by the binary scanner.
	source := []byte{'a', 'l', 'p', 'h', 'a', 136, 42, ' ', '/', 'b', 'e', 't', 'a', 136, 0xff, ' ', '1', '2', '3', 136, 1}
	tokens, err := New(source).All()
	if err != nil {
		t.Fatalf("lex ASCII words adjacent to binary tokens: %v", err)
	}
	if len(tokens) != 7 {
		t.Fatalf("token count = %d, want 7 (three ASCII tokens, three binary tokens, EOF): %#v", len(tokens), tokens)
	}
	want := []struct {
		kind  Kind
		value any
		text  string
	}{
		{kind: Name, value: "alpha", text: "alpha"},
		{kind: Integer, value: int64(42), text: string([]byte{136, 42})},
		{kind: LiteralName, value: "beta", text: "/beta"},
		{kind: Integer, value: int64(-1), text: string([]byte{136, 0xff})},
		{kind: Integer, value: int64(123), text: "123"},
		{kind: Integer, value: int64(1), text: string([]byte{136, 1})},
	}
	for i, expected := range want {
		if tokens[i].Kind != expected.kind || tokens[i].Value != expected.value || tokens[i].Text != expected.text {
			t.Errorf("token %d = (%s, %#v, % x), want (%s, %#v, % x)", i, tokens[i].Kind, tokens[i].Value, []byte(tokens[i].Text), expected.kind, expected.value, []byte(expected.text))
		}
	}
	if tokens[len(want)].Kind != EOF {
		t.Errorf("last token = %s, want EOF", tokens[len(want)].Kind)
	}
}

// TestLexEveryBinaryIntroducerTerminatesAllNameForms exhaustively verifies
// that reserved binary-token bytes terminate each ordinary name form and are
// scanned from their own byte offset rather than absorbed into the name.
func TestLexEveryBinaryIntroducerTerminatesAllNameForms(t *testing.T) {
	nameForms := []struct {
		name  string
		src   []byte
		kind  Kind
		value string
	}{
		{name: "executable", src: []byte("alpha"), kind: Name, value: "alpha"},
		{name: "literal", src: []byte("/beta"), kind: LiteralName, value: "beta"},
		{name: "immediately-evaluated", src: []byte("//gamma"), kind: ImmediatelyEvaluatedName, value: "gamma"},
	}

	for _, form := range nameForms {
		for value := 128; value <= 159; value++ {
			form := form
			value := value
			t.Run(fmt.Sprintf("%s/0x%02x", form.name, value), func(t *testing.T) {
				source := append(append([]byte(nil), form.src...), byte(value))
				lexer := New(source)

				token, err := lexer.Next()
				if err != nil {
					t.Fatalf("first Next() error = %v, want name token", err)
				}
				wantEnd := len(form.src)
				if token.Kind != form.kind || token.Value != form.value || token.Text != string(form.src) {
					t.Fatalf("name token = (%s, %#v, % x), want (%s, %q, % x)",
						token.Kind, token.Value, []byte(token.Text), form.kind, form.value, form.src)
				}
				if token.Start.Offset != 0 || token.End.Offset != wantEnd {
					t.Fatalf("name span = [%d,%d), want [0,%d)", token.Start.Offset, token.End.Offset, wantEnd)
				}

				_, err = lexer.Next()
				lexErr, ok := err.(*LexError)
				if !ok {
					t.Fatalf("second Next() error = %T (%v), want *LexError for truncated binary token", err, err)
				}
				if lexErr.Position.Offset != wantEnd {
					t.Errorf("binary-token error offset = %d, want introducer offset %d", lexErr.Position.Offset, wantEnd)
				}
			})
		}
	}
}

// TestLexEveryHighBitNameByteBeforeEveryBinaryIntroducer verifies the full
// boundary cross-product between ordinary high-bit name data and reserved
// binary-token introducers for all three PostScript name forms.
func TestLexEveryHighBitNameByteBeforeEveryBinaryIntroducer(t *testing.T) {
	nameForms := []struct {
		name   string
		prefix []byte
		kind   Kind
	}{
		{name: "executable", prefix: nil, kind: Name},
		{name: "literal", prefix: []byte{'/'}, kind: LiteralName},
		{name: "immediately-evaluated", prefix: []byte{'/', '/'}, kind: ImmediatelyEvaluatedName},
	}

	for _, form := range nameForms {
		form := form
		for highByte := 0xA0; highByte <= 0xFF; highByte++ {
			highByte := byte(highByte)
			for introducer := 0x80; introducer <= 0x9F; introducer++ {
				introducer := byte(introducer)
				t.Run(fmt.Sprintf("%s/0x%02x/0x%02x", form.name, highByte, introducer), func(t *testing.T) {
					nameBytes := append(append([]byte(nil), form.prefix...), highByte)
					source := append(append([]byte(nil), nameBytes...), introducer)
					lexer := New(source)

					token, err := lexer.Next()
					if err != nil {
						t.Fatalf("first Next() error = %v, want name token", err)
					}
					wantName := string([]byte{highByte})
					wantEnd := len(nameBytes)
					if token.Kind != form.kind || token.Value != wantName || token.Text != string(nameBytes) {
						t.Fatalf("name token = (%s, % x, % x), want (%s, % x, % x)",
							token.Kind, []byte(fmt.Sprint(token.Value)), []byte(token.Text),
							form.kind, []byte(wantName), nameBytes)
					}
					if token.Start.Offset != 0 || token.End.Offset != wantEnd {
						t.Fatalf("name span = [%d,%d), want [0,%d)", token.Start.Offset, token.End.Offset, wantEnd)
					}

					_, err = lexer.Next()
					lexErr, ok := err.(*LexError)
					if !ok {
						t.Fatalf("second Next() error = %T (%v), want *LexError for truncated binary token", err, err)
					}
					if lexErr.Position.Offset != wantEnd {
						t.Errorf("binary-token error offset = %d, want introducer offset %d", lexErr.Position.Offset, wantEnd)
					}
				})
			}
		}
	}
}

// TestLexAllEveryHighBitNameByteBeforeEveryBinaryIntroducer verifies that
// All() preserves the same lexical error, partial-result, and cursor contract
// as repeated Next() calls for the complete high-bit name boundary matrix.
func TestLexAllEveryHighBitNameByteBeforeEveryBinaryIntroducer(t *testing.T) {
	nameForms := []struct {
		name   string
		prefix []byte
	}{
		{name: "executable", prefix: nil},
		{name: "literal", prefix: []byte{'/'}},
		{name: "immediately-evaluated", prefix: []byte{'/', '/'}},
	}

	for _, form := range nameForms {
		form := form
		for highByte := 0xA0; highByte <= 0xFF; highByte++ {
			highByte := byte(highByte)
			for introducer := 0x80; introducer <= 0x9F; introducer++ {
				introducer := byte(introducer)
				t.Run(fmt.Sprintf("%s/0x%02x/0x%02x", form.name, highByte, introducer), func(t *testing.T) {
					nameBytes := append(append([]byte(nil), form.prefix...), highByte)
					source := append(append([]byte(nil), nameBytes...), introducer)
					lexer := New(source)

					tokens, err := lexer.All()
					if err == nil {
						t.Fatalf("All() tokens = %#v, want truncated binary-token error", tokens)
					}
					if tokens != nil {
						t.Fatalf("All() returned partial tokens %#v, want nil on lexical failure", tokens)
					}
					var lexErr *LexError
					if !errors.As(err, &lexErr) {
						t.Fatalf("All() error = %T (%v), want *LexError", err, err)
					}

					introducerOffset := len(nameBytes)
					wantPosition := Position{Offset: introducerOffset, Line: 1, Column: introducerOffset + 1}
					if lexErr.Position != wantPosition {
						t.Errorf("All() LexError position = %+v, want introducer position %+v", lexErr.Position, wantPosition)
					}
					if lexer.off != introducerOffset+1 {
						t.Errorf("cursor after All() error = %d, want %d (introducer consumed, payload absent)",
							lexer.off, introducerOffset+1)
					}
				})
			}
		}
	}
}

func TestLexHashDoesNotEscapeNameDelimiters(t *testing.T) {
	tests := []struct {
		source string
		kinds  []Kind
		values []any
	}{
		{"a#2Fb", []Kind{Name, EOF}, []any{"a#2Fb", nil}},
		{"/a#20b", []Kind{LiteralName, EOF}, []any{"a#20b", nil}},
		{"//a#2Fb", []Kind{ImmediatelyEvaluatedName, EOF}, []any{"a#2Fb", nil}},
		{"/a#(b)", []Kind{LiteralName, String, EOF}, []any{"a#", "b", nil}},
	}
	for _, tt := range tests {
		t.Run(tt.source, func(t *testing.T) {
			tokens, err := New([]byte(tt.source)).All()
			if err != nil {
				t.Fatalf("Lex(%q): %v", tt.source, err)
			}
			if len(tokens) != len(tt.kinds) {
				t.Fatalf("Lex(%q) tokens = %#v", tt.source, tokens)
			}
			for i := range tt.kinds {
				if tokens[i].Kind != tt.kinds[i] || tokens[i].Value != tt.values[i] {
					t.Errorf("token %d = (%s, %#v), want (%s, %#v)", i, tokens[i].Kind, tokens[i].Value, tt.kinds[i], tt.values[i])
				}
			}
		})
	}
}

func TestLexMalformedHashSequencesRemainNameData(t *testing.T) {
	for _, source := range []string{"bad#", "/bad#0", "//bad#GG", "/bad#Q0"} {
		tokens, err := New([]byte(source)).All()
		if err != nil {
			t.Fatalf("Lex(%q) error = %v; want ordinary name data", source, err)
		}
		if len(tokens) != 2 {
			t.Fatalf("Lex(%q) tokens = %#v", source, tokens)
		}
		want := strings.TrimLeft(source, "/")
		if tokens[0].Value != want {
			t.Errorf("Lex(%q) value = %#v, want %q", source, tokens[0].Value, want)
		}
	}
}

func TestSystemNameResolverFuncNilAndCallback(t *testing.T) {
	var nilResolver SystemNameResolverFunc
	if name, ok := nilResolver.ResolveSystemName(17); name != "" || ok {
		t.Fatalf("nil resolver returned (%q, %t), want empty name and false", name, ok)
	}

	called := false
	resolver := SystemNameResolverFunc(func(index uint32) (string, bool) {
		called = true
		if index != 17 {
			t.Errorf("resolver index = %d, want 17", index)
		}
		return "resolved", true
	})
	name, ok := resolver.ResolveSystemName(17)
	if !called {
		t.Fatal("resolver callback was not invoked")
	}
	if name != "resolved" || !ok {
		t.Fatalf("resolver returned (%q, %t), want (resolved, true)", name, ok)
	}
}

func TestBinaryTokenSystemNameResolutionAndOpaqueLineAccounting(t *testing.T) {
	resolver := SystemNameResolverFunc(func(index uint32) (string, bool) {
		switch index {
		case 7:
			return "system-literal", true
		case 8:
			return "system-executable", true
		default:
			return "", false
		}
	})

	tokens, err := NewWithSystemNameResolver([]byte{145, 7, 146, 8}, resolver).All()
	if err != nil {
		t.Fatal(err)
	}
	if len(tokens) != 3 {
		t.Fatalf("resolved tokens = %d, want 2 names and EOF: %#v", len(tokens), tokens)
	}
	if tokens[0].Kind != LiteralName || tokens[0].Value != "system-literal" {
		t.Errorf("literal system name = %#v, want LiteralName system-literal", tokens[0])
	}
	if tokens[1].Kind != Name || tokens[1].Value != "system-executable" {
		t.Errorf("executable system name = %#v, want Name system-executable", tokens[1])
	}

	// Without a resolver, the token retains its explicit system-name index.
	tokens, err = New([]byte{145, 7}).All()
	if err != nil {
		t.Fatal(err)
	}
	encoded, ok := tokens[0].Value.(EncodedSystemName)
	if !ok || encoded.Index != 7 || !encoded.Literal || tokens[0].Kind != EncodedName {
		t.Fatalf("unresolved system name = %#v, want literal EncodedSystemName index 7", tokens[0])
	}

	// A configured resolver must reject an unknown index rather than silently
	// converting it into an unresolved or ordinary name.
	if _, err := NewWithSystemNameResolver([]byte{146, 9}, resolver).All(); err == nil {
		t.Fatal("unknown system-name index unexpectedly resolved")
	}
	if _, err := NewWithSystemNameResolver([]byte{145, 7}, SystemNameResolverFunc(nil)).All(); err == nil {
		t.Fatal("nil resolver function unexpectedly resolved a system name")
	}

	// CR at the end of an opaque binary payload and the following LF form one
	// physical line ending, even though the scanner must not consume LF as data.
	source := []byte{142, 1, '\r', '\n', '7'}
	tokens, err = New(source).All()
	if err != nil {
		t.Fatal(err)
	}
	if len(tokens) != 3 || tokens[0].Kind != String || tokens[0].Value != "\r" {
		t.Fatalf("binary string tokens = %#v, want one CR string, integer, and EOF", tokens)
	}
	if tokens[1].Kind != Integer || tokens[1].Value != int64(7) {
		t.Fatalf("token after opaque CRLF = %#v, want integer 7", tokens[1])
	}
	if tokens[1].Start.Offset != 4 || tokens[1].Start.Line != 2 || tokens[1].Start.Column != 1 {
		t.Errorf("token after opaque CRLF position = %+v, want offset 4 at 2:1", tokens[1].Start)
	}
}

func TestLexHomogeneousNumberArrayEmptyAndTruncatedPayload(t *testing.T) {
	t.Run("empty-array", func(t *testing.T) {
		tokens, err := New([]byte{149, 0, 0, 0}).All()
		if err != nil {
			t.Fatal(err)
		}
		if len(tokens) != 2 || tokens[0].Kind != HomogeneousNumberArray {
			t.Fatalf("tokens = %#v, want homogeneous array and EOF", tokens)
		}
		values, ok := tokens[0].Value.([]any)
		if !ok || values == nil || len(values) != 0 {
			t.Fatalf("empty homogeneous array payload = %#v, want non-nil empty []any", tokens[0].Value)
		}
	})

	t.Run("truncated-four-byte-integer", func(t *testing.T) {
		// Representation 0 is a four-byte signed integer; count 1 requires
		// four payload bytes, but only three are present.
		_, err := New([]byte{149, 0, 0, 1, 0, 0, 42}).All()
		if err == nil {
			t.Fatal("truncated homogeneous integer payload unexpectedly succeeded")
		}
		if !strings.Contains(err.Error(), "truncated homogeneous number array payload") {
			t.Fatalf("error = %q, want truncated homogeneous number array payload", err)
		}
	})

	t.Run("truncated-two-byte-integer", func(t *testing.T) {
		// Representation 32 is a two-byte signed integer; count 2 requires
		// four payload bytes, but only three are present.
		_, err := New([]byte{149, 32, 0, 2, 0, 1, 0}).All()
		if err == nil {
			t.Fatal("truncated homogeneous two-byte integer payload unexpectedly succeeded")
		}
		if !strings.Contains(err.Error(), "truncated homogeneous number array payload") {
			t.Fatalf("error = %q, want truncated homogeneous number array payload", err)
		}
	})

	t.Run("truncated-ieee-real", func(t *testing.T) {
		// Representation 48 is a four-byte IEEE real.
		_, err := New([]byte{149, 48, 0, 1, 0x3f, 0x80}).All()
		if err == nil {
			t.Fatal("truncated homogeneous real payload unexpectedly succeeded")
		}
		if !strings.Contains(err.Error(), "truncated homogeneous number array payload") {
			t.Fatalf("error = %q, want truncated homogeneous number array payload", err)
		}
	})
}

func TestLexBinaryObjectSequenceRejectsMalformedRecordFields(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{{"big-endian", 128, false}, {"little-endian", 129, true}} {
		t.Run(encoding.name, func(t *testing.T) {
			tests := []struct {
				name        string
				objectType  byte
				length      uint16
				value       uint32
				wantMessage string
			}{
				{name: "null-unused-value", objectType: 0, value: 1, wantMessage: "non-zero unused null fields"},
				{name: "integer-unused-length", objectType: 1, length: 1, value: 7, wantMessage: "non-zero unused integer length"},
				{name: "real-fixed-point-scale", objectType: 2, length: 32, value: 1, wantMessage: "invalid 32-bit fixed-point scale"},
				{name: "reserved-name-length", objectType: 3, wantMessage: "reserved name length 0"},
				{name: "negative-name-length", objectType: 3, length: 0xfffe, wantMessage: "reserved negative name length"},
				{name: "name-offset-out-of-range", objectType: 3, length: 1, value: 8, wantMessage: "name offset is outside sequence bounds"},
				{name: "invalid-boolean", objectType: 4, value: 2, wantMessage: "invalid boolean fields"},
				{name: "string-offset-out-of-range", objectType: 5, length: 1, value: 8, wantMessage: "string offset is outside sequence bounds"},
				{name: "array-offset-unaligned", objectType: 9, length: 1, value: 1, wantMessage: "array offset is not 8-byte aligned"},
				{name: "array-range-out-of-range", objectType: 9, length: 1, value: 8, wantMessage: "array range is outside sequence bounds"},
				{name: "mark-unused-value", objectType: 10, value: 1, wantMessage: "non-zero unused mark fields"},
			}
			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					record := bosObject(tt.objectType, tt.length, tt.value, encoding.little)
					source := bosNormal(encoding.tokenType, 1, record, encoding.little)

					nextLexer := New(source)
					_, nextErr := nextLexer.Next()
					var nextLexErr *LexError
					if !errors.As(nextErr, &nextLexErr) || !strings.Contains(nextLexErr.Message, tt.wantMessage) {
						t.Fatalf("Next() error = %v, want *LexError containing %q", nextErr, tt.wantMessage)
					}
					if nextLexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
						t.Errorf("Next() error position = %+v, want BOS start", nextLexErr.Position)
					}
					if nextLexer.off != 4 || nextLexer.position() != (Position{Offset: 4, Line: 1, Column: 5}) {
						t.Errorf("Next() cursor = %d / %+v, want normal-header boundary 4", nextLexer.off, nextLexer.position())
					}

					allLexer := New(source)
					allTokens, allErr := allLexer.All()
					var allLexErr *LexError
					if allTokens != nil || !errors.As(allErr, &allLexErr) || !strings.Contains(allLexErr.Message, tt.wantMessage) {
						t.Fatalf("All() tokens/error = %#v / %v, want nil and *LexError containing %q", allTokens, allErr, tt.wantMessage)
					}
					if allLexErr.Message != nextLexErr.Message || allLexErr.Position != nextLexErr.Position {
						t.Errorf("All()/Next() diagnostics differ: All=%+v, Next=%+v", allLexErr, nextLexErr)
					}
					if allLexer.off != nextLexer.off || allLexer.position() != nextLexer.position() {
						t.Errorf("All()/Next() cursor differs: All=%d/%+v Next=%d/%+v", allLexer.off, allLexer.position(), nextLexer.off, nextLexer.position())
					}
				})
			}
			t.Run("non-zero-unused-tag-byte", func(t *testing.T) {
				first := bosObject(1, 0, 7, encoding.little)
				second := bosObject(1, 0, 8, encoding.little)
				second[1] = 1
				source := bosNormal(encoding.tokenType, 1, append(first, second...), encoding.little)
				for _, scan := range []struct {
					name string
					run  func(*Lexer) error
				} {
					{name: "Next", run: func(l *Lexer) error { _, err := l.Next(); return err }},
					{name: "All", run: func(l *Lexer) error { _, err := l.All(); return err }},
				} {
					t.Run(scan.name, func(t *testing.T) {
						l := New(source)
						err := scan.run(l)
						var lexErr *LexError
						if !errors.As(err, &lexErr) || !strings.Contains(lexErr.Message, "non-zero unused tag byte") {
							t.Fatalf("error = %v, want non-zero unused tag byte", err)
						}
						if l.off != 4 || lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
							t.Errorf("cursor/error position = %d / %+v, want header boundary and BOS start", l.off, lexErr.Position)
						}
					})
				}
			})
		})
	}
}
func TestLexBinaryObjectSequenceRejectsMalformedHeaders(t *testing.T) {
	tests := []struct {
		name        string
		source      []byte
		wantMessage string
	}{
		{name: "truncated-normal-header", source: []byte{128, 1}, wantMessage: "truncated header: need 3 bytes"},
		{name: "truncated-extended-header", source: []byte{128, 0, 0, 0, 0}, wantMessage: "truncated header: need 4 bytes"},
		{name: "zero-extended-top-level-count", source: []byte{128, 0, 0, 0, 0, 0, 0, 8}, wantMessage: "top-level object count must be non-zero"},
		{name: "normal-size-smaller-than-header", source: []byte{128, 1, 0, 3}, wantMessage: "sequence length is smaller than its header"},
		{name: "truncated-normal-payload", source: []byte{128, 1, 0, 12, 1, 0, 0, 0}, wantMessage: "extended sequence length exceeds input size"},
		{name: "extended-size-exceeds-input", source: []byte{128, 0, 0, 1, 0, 0, 0, 20}, wantMessage: "extended sequence length exceeds input size"},
		{name: "extended-size-smaller-than-header", source: []byte{128, 0, 0, 1, 0, 0, 0, 7}, wantMessage: "sequence length is smaller than its header"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := New(tt.source).All()
			if err == nil || !strings.Contains(err.Error(), tt.wantMessage) {
				t.Fatalf("error = %v, want message containing %q", err, tt.wantMessage)
			}
		})
	}
}

func TestDecodeBinaryObjectSequenceRejectsInvalidArguments(t *testing.T) {
	tests := []struct {
		name        string
		typ         byte
		topCount    int
		totalSize   int
		payload     []byte
		little      bool
		wantMessage string
	}{
		{name: "token-type-below-range", typ: 127, topCount: 1, totalSize: 12, payload: make([]byte, 8), wantMessage: "invalid binary object sequence token type"},
		{name: "token-type-above-range", typ: 132, topCount: 1, totalSize: 12, payload: make([]byte, 8), wantMessage: "invalid binary object sequence token type"},
		{name: "wrong-byte-order-for-big-endian", typ: 128, topCount: 1, totalSize: 12, payload: make([]byte, 8), little: true, wantMessage: "byte order does not match"},
		{name: "wrong-byte-order-for-little-endian", typ: 129, topCount: 1, totalSize: 12, payload: make([]byte, 8), wantMessage: "byte order does not match"},
		{name: "negative-top-level-count", typ: 128, topCount: -1, totalSize: 12, payload: make([]byte, 8), wantMessage: "top-level object count must be non-zero"},
		{name: "payload-larger-than-total-size", typ: 128, topCount: 1, totalSize: 7, payload: make([]byte, 8), wantMessage: "sequence length is smaller than payload"},
		{name: "unsupported-header-size", typ: 128, topCount: 1, totalSize: 13, payload: make([]byte, 8), wantMessage: "invalid sequence header size"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := decodeBinaryObjectSequence(tt.typ, tt.topCount, tt.totalSize, tt.payload, tt.little, nil)
			if err == nil || !strings.Contains(err.Error(), tt.wantMessage) {
				t.Fatalf("error = %v, want message containing %q", err, tt.wantMessage)
			}
		})
	}
}

func TestLexBinaryObjectSequenceAcceptsUnalignedStringDataRegion(t *testing.T) {
	record := bosObject(5, 1, 9, false)
	payload := append(record, make([]byte, 8)...)
	payload[9] = 'x'
	tokens, err := New(bosNormal(128, 1, payload, false)).All()
	if err != nil {
		t.Fatalf("unaligned string data region was rejected: %v", err)
	}
	sequence := tokens[0].Value.(*BinaryObjectSequenceData)
	if got := sequence.Objects[0].Value; got != "x" {
		t.Fatalf("string value = %#v, want %q", got, "x")
	}
}

func TestLexBinaryObjectSequenceRealAcrossAllByteOrderVariants(t *testing.T) {
	const want = float32(1.5)
	bits := math.Float32bits(want)
	for _, tt := range []struct {
		name   string
		typ    byte
		little bool
		native bool
	}{
		{name: "big-endian", typ: 128},
		{name: "little-endian", typ: 129, little: true},
		{name: "big-header-native-real", typ: 130, native: true},
		{name: "little-header-native-real", typ: 131, little: true, native: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			record := bosObject(2, 0, bits, tt.little)
			if tt.native {
				binary.NativeEndian.PutUint32(record[4:8], bits)
			}
			record[1] = 0x5a // The first record's tag is retained by the sequence.
			source := bosNormal(tt.typ, 1, record, tt.little)
			tokens, err := New(source).All()
			if err != nil {
				t.Fatalf("decode BOS real: %v", err)
			}
			if len(tokens) != 2 || tokens[0].Kind != BinaryObjectSequence {
				t.Fatalf("tokens = %#v, want BOS token and EOF", tokens)
			}
			seq, ok := tokens[0].Value.(*BinaryObjectSequenceData)
			if !ok {
				t.Fatalf("BOS value type = %T", tokens[0].Value)
			}
			if seq.TokenType != tt.typ || seq.Tag != 0x5a || len(seq.Objects) != 1 {
				t.Fatalf("sequence metadata = type %d tag %#x objects %d", seq.TokenType, seq.Tag, len(seq.Objects))
			}
			got, ok := seq.Objects[0].Value.(float64)
			if !ok || got != float64(want) {
				t.Fatalf("decoded real = %#v (%T), want %v", seq.Objects[0].Value, seq.Objects[0].Value, want)
			}
		})
	}
}

func TestLexBinaryObjectSequenceImmediatelyEvaluatedNameObject(t *testing.T) {
	record := bosObject(0x80|6, 3, 8, false)
	record[1] = 0x7f
	payload := append(record, []byte("abc")...)
	tokens, err := New(bosNormal(128, 1, payload, false)).All()
	if err != nil {
		t.Fatalf("decode immediately evaluated name object: %v", err)
	}
	seq := tokens[0].Value.(*BinaryObjectSequenceData)
	if len(seq.Objects) != 1 {
		t.Fatalf("object count = %d, want 1", len(seq.Objects))
	}
	obj := seq.Objects[0]
	if obj.Type != 6 || !obj.Executable || obj.Length != 3 || obj.Value != "abc" {
		t.Fatalf("decoded immediately evaluated name = %#v", obj)
	}
	if seq.Tag != 0x7f {
		t.Fatalf("sequence tag = %#x, want 0x7f", seq.Tag)
	}
}

func TestLexBinaryObjectSequenceExtendedHeaderAndArrayReferenceBounds(t *testing.T) {
	t.Run("valid-extended-header", func(t *testing.T) {
		record := bosObject(1, 0, 42, false)
		source := []byte{128, 0, 0, 1, 0, 0, 0, 16}
		source = append(source, record...)
		tokens, err := New(source).All()
		if err != nil {
			t.Fatalf("decode extended BOS header: %v", err)
		}
		seq := tokens[0].Value.(*BinaryObjectSequenceData)
		if seq.TopLevelCount != 1 || seq.TotalSize != 16 || len(seq.Objects) != 1 || seq.Objects[0].Value != int64(42) {
			t.Fatalf("decoded extended BOS = %#v", seq)
		}
	})

	t.Run("array-reference-into-string-area", func(t *testing.T) {
		array := bosObject(9, 1, 16, false)
		stringObject := bosObject(5, 1, 16, false)
		payload := append(array, stringObject...)
		payload = append(payload, 'x', 0, 0, 0, 0, 0, 0, 0)
		_, err := New(bosNormal(128, 1, payload, false)).All()
		if err == nil || !strings.Contains(err.Error(), "array reference 0 extends beyond the object-record region") {
			t.Fatalf("error = %v, want array reference beyond record region", err)
		}
	})
}

func TestLexBinaryObjectSequenceEmptyStringAndArrayIgnoreValueField(t *testing.T) {
	for _, tt := range []struct {
		name string
		code byte
		want any
	}{
		{name: "empty-string", code: 5, want: ""},
		{name: "empty-array", code: 9, want: BinaryArrayReference{}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			record := bosObject(tt.code, 0, 0xffffffff, false)
			tokens, err := New(bosNormal(128, 1, record, false)).All()
			if err != nil {
				t.Fatalf("decode empty object: %v", err)
			}
			seq := tokens[0].Value.(*BinaryObjectSequenceData)
			if len(seq.Objects) != 1 || !reflect.DeepEqual(seq.Objects[0].Value, tt.want) {
				t.Fatalf("decoded value = %#v, want %#v", seq.Objects, tt.want)
			}
		})
	}
}

func TestLexBinaryObjectSequenceNameExecutionAttributes(t *testing.T) {
	tests := []struct {
		name       string
		code       byte
		executable bool
	}{
		{name: "literal-name", code: 3, executable: false},
		{name: "executable-name", code: 3, executable: true},
		{name: "literal-immediately-evaluated-name", code: 6, executable: false},
		{name: "executable-immediately-evaluated-name", code: 6, executable: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code := tt.code
			if tt.executable {
				code |= 0x80
			}
			record := bosObject(code, 3, 8, false)
			payload := append(record, []byte("foo")...)
			tokens, err := New(bosNormal(128, 1, payload, false)).All()
			if err != nil {
				t.Fatalf("decode name object: %v", err)
			}
			seq := tokens[0].Value.(*BinaryObjectSequenceData)
			obj := seq.Objects[0]
			if obj.Type != tt.code || obj.Executable != tt.executable || obj.Value != "foo" {
				t.Fatalf("decoded name = %#v, want type %d executable %v value foo", obj, tt.code, tt.executable)
			}
		})
	}
}

func TestLexBinaryObjectSequenceFixedPointScaleDomainExhaustive(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-ieee", 128, false},
		{"little-ieee", 129, true},
		{"big-native", 130, false},
		{"little-native", 131, true},
	}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			for scale := 0; scale <= 0xffff; scale++ {
				record := bosObject(2, uint16(scale), 0x40000000, encoding.little)
				source := bosNormal(encoding.tokenType, 1, record, encoding.little)
				token, err := New(source).Next()
				if scale <= 31 {
					if err != nil {
						t.Fatalf("assigned fixed-point scale %d rejected: %v", scale, err)
					}
					if token.Kind != BinaryObjectSequence {
						t.Fatalf("scale %d token kind = %s, want BinaryObjectSequence", scale, token.Kind)
					}
					sequence, ok := token.Value.(*BinaryObjectSequenceData)
					if !ok || len(sequence.Objects) != 1 {
						t.Fatalf("scale %d sequence = %#v", scale, token.Value)
					}
					want := float64(math.Float32frombits(0x40000000))
					if scale == 0 && (encoding.tokenType == 130 || encoding.tokenType == 131) {
						// Native-real BOS variants interpret the four real bytes
						// in host byte order, independently of integer field order.
						want = float64(math.Float32frombits(binary.NativeEndian.Uint32(record[4:8])))
					} else if scale > 0 {
						want = math.Ldexp(float64(int32(0x40000000)), -scale)
					}
					got, ok := sequence.Objects[0].Value.(float64)
					if !ok || got != want {
						t.Fatalf("scale %d value = %#v (%T), want %.17g", scale, sequence.Objects[0].Value, sequence.Objects[0].Value, want)
					}
				} else if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("invalid 32-bit fixed-point scale %d", scale)) {
					t.Fatalf("unassigned fixed-point scale %d error = %v", scale, err)
				}
			}
		})
	}
}

func TestLexBinaryObjectSequenceStringLengthDomainExhaustive(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-ieee", 128, false},
		{"little-ieee", 129, true},
		{"big-native", 130, false},
		{"little-native", 131, true},
	}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			for length := 0; length <= 0xffff; length++ {
				valueOffset := uint32(8)
				if length == 0 {
					// Empty strings explicitly disregard the value field.
					valueOffset = 0xffffffff
				}
				record := bosObject(5, uint16(length), valueOffset, encoding.little)
				payload := append([]byte(nil), record...)
				if length > 0 {
					payload = append(payload, bytes.Repeat([]byte{'s'}, length)...)
				}
				var source []byte
				totalSize := 4 + len(payload)
				if totalSize <= 0xffff {
					source = bosNormal(encoding.tokenType, 1, payload, encoding.little)
				} else {
					// The normal header stores total sequence size in 16 bits.
					// Switch to the 8-byte extended header once the complete
					// sequence no longer fits, rather than allowing uint16 wrap.
					source = []byte{encoding.tokenType, 0, 0, 0, 0, 0, 0, 0}
					if encoding.little {
						binary.LittleEndian.PutUint16(source[2:4], 1)
						binary.LittleEndian.PutUint32(source[4:8], uint32(8+len(payload)))
					} else {
						binary.BigEndian.PutUint16(source[2:4], 1)
						binary.BigEndian.PutUint32(source[4:8], uint32(8+len(payload)))
					}
					source = append(source, payload...)
				}
				token, err := New(source).Next()
				if err != nil {
					t.Fatalf("string length %d rejected: %v", length, err)
				}
				if token.Kind != BinaryObjectSequence {
					t.Fatalf("string length %d token kind = %s, want BinaryObjectSequence", length, token.Kind)
				}
				sequence, ok := token.Value.(*BinaryObjectSequenceData)
				if !ok || len(sequence.Objects) != 1 {
					t.Fatalf("string length %d sequence = %#v", length, token.Value)
				}
				got, ok := sequence.Objects[0].Value.(string)
				if !ok || len(got) != length {
					t.Fatalf("string length %d decoded value length = %d (%T), want %d", length, len(got), sequence.Objects[0].Value, length)
				}
				if length > 0 && (got[0] != 's' || got[len(got)-1] != 's') {
					t.Fatalf("string length %d payload endpoints = %q, want 's'", length, got)
				}
			}
		})
	}
}

func TestLexBinaryObjectSequenceFixedPointSignedBoundaries(t *testing.T) {
	for _, tt := range []struct {
		name  string
		scale uint16
		raw   uint32
	}{
		{name: "negative-one-at-scale-one", scale: 1, raw: 0xfffffffe},
		{name: "minimum-int32-at-scale-one", scale: 1, raw: 0x80000000},
		{name: "maximum-int32-at-scale-thirty-one", scale: 31, raw: 0x7fffffff},
		{name: "minimum-int32-at-scale-thirty-one", scale: 31, raw: 0x80000000},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := New(bosNormal(128, 1, bosObject(2, tt.scale, tt.raw, false), false)).All()
			if err != nil {
				t.Fatalf("decode fixed-point real: %v", err)
			}
			got := tokens[0].Value.(*BinaryObjectSequenceData).Objects[0].Value
			want := math.Ldexp(float64(int32(tt.raw)), -int(tt.scale))
			if got != want {
				t.Fatalf("fixed-point value = %.17g, want %.17g", got, want)
			}
		})
	}
}

func TestLexDecimalRealIEEE754Boundaries(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		want     float64
		wantBits uint64
	}{
		{name: "largest-finite", source: "1.7976931348623157e308", want: math.MaxFloat64, wantBits: 0x7fefffffffffffff},
		{name: "smallest-normal", source: "2.2250738585072014e-308", want: math.SmallestNonzeroFloat64 * math.Exp2(52), wantBits: 0x0010000000000000},
		{name: "smallest-subnormal", source: "4.9406564584124654e-324", want: math.SmallestNonzeroFloat64, wantBits: 0x0000000000000001},
		{name: "negative-smallest-subnormal", source: "-4.9406564584124654e-324", want: -math.SmallestNonzeroFloat64, wantBits: 0x8000000000000001},
		{name: "underflow-to-positive-zero", source: "1e-324", want: 0, wantBits: 0x0000000000000000},
		{name: "underflow-to-negative-zero", source: "-1e-324", want: 0, wantBits: 0x8000000000000000},
		{name: "below-half-minimum-subnormal", source: "2.4703282292062327208828439643411068e-324", want: 0, wantBits: 0x0000000000000000},
		{name: "exact-half-minimum-subnormal", source: "2.4703282292062327208828439643411068618252990130716238221279284125033775363510437593264991818081799618989828234772285886546332835517796989819938739800539093906315035659515570226392290858392449105184435931802849936536152500319370457678249219365623669863658480757001585769269903706311928279558551332927834338409351978015531246597263579574622766465272827220056374006485499977096599470454020828166226237857393450736339007967761930577506740176324673600968951340535537458516661134223766678604162159680461914467291840300530057530849048765391711386591646239524912623653881879636239373280423891018672348497668235089863388587925628302755995657524455507255189313690836254779186948667994968324049705821028513185451396213837722826145437693412532098591327667236328125e-324", want: 0, wantBits: 0x0000000000000000},
		{name: "above-half-minimum-subnormal", source: "2.4703282292062327208828439643411069e-324", want: math.SmallestNonzeroFloat64, wantBits: 0x0000000000000001},
		{name: "negative-exact-half-minimum-subnormal", source: "-2.4703282292062327208828439643411068618252990130716238221279284125033775363510437593264991818081799618989828234772285886546332835517796989819938739800539093906315035659515570226392290858392449105184435931802849936536152500319370457678249219365623669863658480757001585769269903706311928279558551332927834338409351978015531246597263579574622766465272827220056374006485499977096599470454020828166226237857393450736339007967761930577506740176324673600968951340535537458516661134223766678604162159680461914467291840300530057530849048765391711386591646239524912623653881879636239373280423891018672348497668235089863388587925628302755995657524455507255189313690836254779186948667994968324049705821028513185451396213837722826145437693412532098591327667236328125e-324", want: 0, wantBits: 0x8000000000000000},
		{name: "negative-above-half-minimum-subnormal", source: "-2.4703282292062327208828439643411069e-324", want: -math.SmallestNonzeroFloat64, wantBits: 0x8000000000000001},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := New([]byte(tt.source)).All()
			if err != nil {
				t.Fatalf("lex %q: %v", tt.source, err)
			}
			if len(tokens) != 2 || tokens[0].Kind != Real {
				t.Fatalf("tokens = %#v, want one real and EOF", tokens)
			}
			got, ok := tokens[0].Value.(float64)
			if !ok || got != tt.want {
				t.Fatalf("real value = %#v (%T), want %.17g", tokens[0].Value, tokens[0].Value, tt.want)
			}
			if gotBits := math.Float64bits(got); gotBits != tt.wantBits {
				t.Fatalf("real bits = 0x%016x, want 0x%016x", gotBits, tt.wantBits)
			}
		})
	}
}

func TestParseNumberRadixAndDecimalConversionBoundaries(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   any
		ok     bool
	}{
		{name: "radix-minimum-base", source: "2#10", want: int64(2), ok: true},
		{name: "radix-maximum-base", source: "36#Z", want: int64(35), ok: true},
		{name: "radix-uint64-maximum", source: "10#18446744073709551615", want: int64(-1), ok: true},
		{name: "radix-uint64-overflow", source: "10#18446744073709551616", ok: false},
		{name: "decimal-int64-maximum", source: "9223372036854775807", want: int64(math.MaxInt64), ok: true},
		{name: "decimal-int64-minimum", source: "-9223372036854775808", want: int64(math.MinInt64), ok: true},
		{name: "decimal-promoted-to-real", source: "9223372036854775808", want: float64(9223372036854775808), ok: true},
		{name: "decimal-real-overflow", source: "1.7976931348623159e308", ok: false},
		{name: "invalid-radix-sign", source: "+16#FF", ok: false},
		{name: "duplicate-radix-separator", source: "16#F#F", ok: false},
		{name: "radix-base-overflows-int", source: "999999999999999999999999999999999999#1", ok: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseNumber(tt.source)
			if ok != tt.ok {
				t.Fatalf("parseNumber(%q) = (%#v, %v), want success %v", tt.source, got, ok, tt.ok)
			}
			if ok && got != tt.want {
				t.Fatalf("parseNumber(%q) = %#v (%T), want %#v (%T)", tt.source, got, got, tt.want, tt.want)
			}
		})
	}
}

func TestLexStringLineContinuationPreservesSourcePositions(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   string
		line   int
		column int
	}{
		{name: "escaped-n produces LF data", source: "(a\\nb) x", want: "a\nb", line: 1, column: 8},
		{name: "escaped-r produces CR data", source: "(a\\rb) x", want: "a\rb", line: 1, column: 8},
		{name: "escaped-crlf continuation", source: "(a\\\r\nb) x", want: "ab", line: 2, column: 4},
		{name: "escaped-crlf-followed-by-lf", source: "(a\\\r\n\nb) x", want: "a\nb", line: 3, column: 4},
		{name: "raw-crlf", source: "(a\r\nb) x", want: "a\nb", line: 2, column: 4},
		{name: "raw-crlf-followed-by-lf", source: "(a\r\n\nb) x", want: "a\n\nb", line: 3, column: 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := New([]byte(tt.source)).All()
			if err != nil {
				t.Fatalf("lex source: %v", err)
			}
			if len(tokens) != 3 || tokens[0].Kind != String || tokens[1].Kind != Name || tokens[2].Kind != EOF {
				t.Fatalf("tokens = %#v, want String, Name, EOF", tokens)
			}
			if tokens[0].Value != tt.want || tokens[0].Text != tt.source[:strings.Index(tt.source, ")")+1] {
				t.Fatalf("string token = %#v, want decoded %q and exact source spelling", tokens[0], tt.want)
			}
			if tokens[1].Start.Line != tt.line || tokens[1].Start.Column != tt.column {
				t.Fatalf("following token starts at %+v, want line %d column %d", tokens[1].Start, tt.line, tt.column)
			}
			if tokens[0].End.Offset != len(tokens[0].Text) {
				t.Fatalf("string end offset = %d, want byte length %d", tokens[0].End.Offset, len(tokens[0].Text))
			}
			if tokens[2].Start != tokens[1].End {
				t.Fatalf("EOF position %+v does not match preceding token end %+v", tokens[2].Start, tokens[1].End)
			}
		})
	}
}

func TestLexHexStringsAcceptEveryPostScriptWhitespaceByte(t *testing.T) {
	tests := []struct {
		name    string
		source  []byte
		want    string
		wantEnd Position
	}{
		{name: "nul", source: []byte{'<', '4', 0, '1', '>'}, want: "A", wantEnd: Position{Offset: 5, Line: 1, Column: 6}},
		{name: "tab", source: []byte{'<', '4', '\t', '1', '>'}, want: "A", wantEnd: Position{Offset: 5, Line: 1, Column: 6}},
		{name: "line-feed", source: []byte{'<', '4', '\n', '1', '>'}, want: "A", wantEnd: Position{Offset: 5, Line: 2, Column: 3}},
		{name: "form-feed", source: []byte{'<', '4', '\f', '1', '>'}, want: "A", wantEnd: Position{Offset: 5, Line: 1, Column: 6}},
		{name: "carriage-return", source: []byte{'<', '4', '\r', '1', '>'}, want: "A", wantEnd: Position{Offset: 5, Line: 2, Column: 3}},
		{name: "space", source: []byte{'<', '4', ' ', '1', '>'}, want: "A", wantEnd: Position{Offset: 5, Line: 1, Column: 6}},
		{name: "odd-nibble-across-whitespace", source: []byte{'<', 'A', '\r', '\n', '>'}, want: "\xa0", wantEnd: Position{Offset: 5, Line: 2, Column: 2}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := New(tt.source).All()
			if err != nil {
				t.Fatalf("lex % x: %v", tt.source, err)
			}
			if len(tokens) != 2 || tokens[0].Kind != String || tokens[0].Value != tt.want {
				t.Fatalf("tokens = %#v, want one String with value % x", tokens, []byte(tt.want))
			}
			if tokens[0].Text != string(tt.source) {
				t.Errorf("raw token text = % x, want original source % x", []byte(tokens[0].Text), tt.source)
			}
			wantStart := Position{Offset: 0, Line: 1, Column: 1}
			if tokens[0].Start != wantStart || tokens[0].End != tt.wantEnd {
				t.Errorf("token span = %+v..%+v, want %+v..%+v", tokens[0].Start, tokens[0].End, wantStart, tt.wantEnd)
			}
			if tokens[1].Kind != EOF || tokens[1].Start != tt.wantEnd || tokens[1].End != tt.wantEnd {
				t.Errorf("EOF token = %#v, want stable position %+v", tokens[1], tt.wantEnd)
			}
		})
	}
}

func TestLexHexErrorPositionAfterCRLF(t *testing.T) {
	// The invalid byte's position must remain exact after each PostScript
	// whitespace byte, including CRLF's single-line-break accounting.
	tests := []struct {
		name      string
		separator string
		want      Position
	}{
		{name: "NUL", separator: "\x00", want: Position{Offset: 3, Line: 1, Column: 4}},
		{name: "TAB", separator: "\t", want: Position{Offset: 3, Line: 1, Column: 4}},
		{name: "LF", separator: "\n", want: Position{Offset: 3, Line: 2, Column: 1}},
		{name: "FF", separator: "\f", want: Position{Offset: 3, Line: 1, Column: 4}},
		{name: "CR", separator: "\r", want: Position{Offset: 3, Line: 2, Column: 1}},
		{name: "CRLF", separator: "\r\n", want: Position{Offset: 4, Line: 2, Column: 1}},
		{name: "SPACE", separator: " ", want: Position{Offset: 3, Line: 1, Column: 4}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := New([]byte("<4" + tt.separator + "G>")).All()
			lexErr, ok := err.(*LexError)
			if !ok {
				t.Fatalf("error = %#v, want *LexError", err)
			}
			if lexErr.Message != "invalid byte in hexadecimal string" {
				t.Errorf("error message = %q, want invalid hexadecimal byte", lexErr.Message)
			}
			if lexErr.Position != tt.want {
				t.Errorf("error position = %+v, want %+v", lexErr.Position, tt.want)
			}
		})
	}

	// Unterminated input is anchored at the opening delimiter, whether EOF
	// follows a nibble directly or a CRLF sequence.
	for _, source := range []string{"<4", "<4\r\n"} {
		t.Run("unterminated/"+source, func(t *testing.T) {
			_, err := New([]byte(source)).All()
			lexErr, ok := err.(*LexError)
			if !ok {
				t.Fatalf("error = %#v, want *LexError", err)
			}
			if lexErr.Message != "unterminated hexadecimal string" {
				t.Errorf("error message = %q, want unterminated hexadecimal string", lexErr.Message)
			}
			want := Position{Offset: 0, Line: 1, Column: 1}
			if lexErr.Position != want {
				t.Errorf("error position = %+v, want %+v", lexErr.Position, want)
			}
		})
	}
}
func TestLexASCII85TerminatorAndEOFBoundaries(t *testing.T) {
	tests := []struct {
		name    string
		payload string
		message string
	}{
		{name: "missing-terminator", payload: "<~!!", message: "unterminated ASCII85 string"},
		{name: "single-trailing-tilde", payload: "<~!!~", message: "unterminated ASCII85 string"},
		{name: "tilde-followed-by-other-byte", payload: "<~!!~x", message: "unterminated ASCII85 string"},
		{name: "extra-tilde-before-terminator", payload: "<~!!~~>", message: "invalid ASCII85 string:"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := "prefix\r\n" + tt.payload
			lexer := New([]byte(source))
			first, err := lexer.Next()
			if err != nil || first.Kind != Name || first.Text != "prefix" {
				t.Fatalf("first Next() = %#v, error = %v; want Name(prefix)", first, err)
			}

			_, err = lexer.Next()
			lexErr, ok := err.(*LexError)
			if !ok {
				t.Fatalf("second Next() error = %T %v, want *LexError", err, err)
			}
			if !strings.HasPrefix(lexErr.Message, tt.message) {
				t.Errorf("error message = %q, want prefix %q", lexErr.Message, tt.message)
			}
			want := Position{Offset: len("prefix\r\n"), Line: 2, Column: 1}
			if lexErr.Position != want {
				t.Errorf("error position = %+v, want ASCII85 opening delimiter %+v", lexErr.Position, want)
			}
		})
	}
}

func TestLexErrorsLeaveDeterministicNextState(t *testing.T) {
	tests := []struct {
		name      string
		source    string
		wantError string
		wantNext  Kind
		wantText  string
		wantStart Position
		wantEnd   Position
	}{
		{
			name:      "invalid-hex-then-integer",
			source:    "<4G42",
			wantError: "invalid byte in hexadecimal string",
			wantNext:  Integer,
			wantText:  "42",
			wantStart: Position{Offset: 3, Line: 1, Column: 4},
			wantEnd:   Position{Offset: 5, Line: 1, Column: 6},
		},
		{
			name:      "invalid-hex-after-CRLF-then-integer",
			source:    "\r\n<4G42",
			wantError: "invalid byte in hexadecimal string",
			wantNext:  Integer,
			wantText:  "42",
			wantStart: Position{Offset: 5, Line: 2, Column: 4},
			wantEnd:   Position{Offset: 7, Line: 2, Column: 6},
		},
		{
			name:      "invalid-ascii85-then-integer",
			source:    "<~!!~~>42",
			wantError: "invalid ASCII85 string:",
			wantNext:  Integer,
			wantText:  "42",
			wantStart: Position{Offset: 7, Line: 1, Column: 8},
			wantEnd:   Position{Offset: 9, Line: 1, Column: 10},
		},
		{
			name:      "invalid-ascii85-after-CRLF-then-integer",
			source:    "\r\n<~!!~~>42",
			wantError: "invalid ASCII85 string:",
			wantNext:  Integer,
			wantText:  "42",
			wantStart: Position{Offset: 9, Line: 2, Column: 8},
			wantEnd:   Position{Offset: 11, Line: 2, Column: 10},
		},
		{
			name:      "out-of-range-real-then-name",
			source:    "1e9999 tail",
			wantError: "numeric value exceeds implementation range",
			wantNext:  Name,
			wantText:  "tail",
			wantStart: Position{Offset: 7, Line: 1, Column: 8},
			wantEnd:   Position{Offset: 11, Line: 1, Column: 12},
		},
		{
			name:      "out-of-range-radix-integer-then-name",
			source:    "16#10000000000000000 tail",
			wantError: "numeric value exceeds implementation range",
			wantNext:  Name,
			wantText:  "tail",
			wantStart: Position{Offset: 21, Line: 1, Column: 22},
			wantEnd:   Position{Offset: 25, Line: 1, Column: 26},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := New([]byte(tt.source))
			_, err := lexer.Next()
			lexErr, ok := err.(*LexError)
			if !ok {
				t.Fatalf("first Next() error = %T %v, want *LexError", err, err)
			}
			if !strings.HasPrefix(lexErr.Message, tt.wantError) {
				t.Errorf("error message = %q, want prefix %q", lexErr.Message, tt.wantError)
			}
			next, err := lexer.Next()
			if err != nil {
				t.Fatalf("Next() after lexical error: %v", err)
			}
			if next.Kind != tt.wantNext || next.Text != tt.wantText || next.Start != tt.wantStart || next.End != tt.wantEnd {
				t.Errorf("Next() after error = %#v, want kind %s text %q at %+v..%+v", next, tt.wantNext, tt.wantText, tt.wantStart, tt.wantEnd)
			}
			eof, err := lexer.Next()
			if err != nil || eof.Kind != EOF {
				t.Fatalf("Next() after recovered token = %#v, error = %v; want EOF", eof, err)
			}
			wantEOF := Position{Offset: len(tt.source), Line: tt.wantEnd.Line, Column: tt.wantEnd.Column}
			if eof.Start != wantEOF || eof.End != wantEOF {
				t.Errorf("EOF span = %+v..%+v, want %+v", eof.Start, eof.End, wantEOF)
			}
			repeatedEOF, err := lexer.Next()
			if err != nil || repeatedEOF.Kind != EOF || repeatedEOF.Start != eof.Start || repeatedEOF.End != eof.End {
				t.Errorf("repeated EOF = %#v, error = %v; want stable EOF at %+v", repeatedEOF, err, wantEOF)
			}
		})
	}
}

func TestLexErrorRecoveryAcrossCommentsAndMixedLineEndings(t *testing.T) {
	tests := []struct {
		name      string
		source    string
		wantStart Position
		wantEnd   Position
	}{
		{
			name:      "comment-cr",
			source:    "% comment\r<4G42",
			wantStart: Position{Offset: 13, Line: 2, Column: 4},
			wantEnd:   Position{Offset: 15, Line: 2, Column: 6},
		},
		{
			name:      "comment-lf-form-feed",
			source:    "% c\n\f<4G42",
			wantStart: Position{Offset: 8, Line: 2, Column: 5},
			wantEnd:   Position{Offset: 10, Line: 2, Column: 7},
		},
		{
			name:      "two-comments-crlf-and-lf",
			source:    "% c\r\n% d\n<4G42",
			wantStart: Position{Offset: 12, Line: 3, Column: 4},
			wantEnd:   Position{Offset: 14, Line: 3, Column: 6},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := New([]byte(tt.source))
			if _, err := lexer.Next(); err == nil {
				t.Fatal("Next() on malformed hexadecimal string succeeded, want lexical error")
			} else if _, ok := err.(*LexError); !ok {
				t.Fatalf("Next() error = %T %v, want *LexError", err, err)
			}
			next, err := lexer.Next()
			if err != nil {
				t.Fatalf("Next() after malformed string: %v", err)
			}
			if next.Kind != Integer || next.Text != "42" || next.Start != tt.wantStart || next.End != tt.wantEnd {
				t.Errorf("recovered token = %#v, want integer 42 at %+v..%+v", next, tt.wantStart, tt.wantEnd)
			}
			eof, err := lexer.Next()
			wantEOF := Position{Offset: len(tt.source), Line: tt.wantEnd.Line, Column: tt.wantEnd.Column}
			if err != nil || eof.Kind != EOF || eof.Start != wantEOF || eof.End != wantEOF {
				t.Errorf("EOF = %#v, error = %v; want stable end position %+v", eof, err, wantEOF)
			}
		})
	}
}

func TestLexAllStopsAtFirstErrorWhileNextCanRecover(t *testing.T) {
	source := "1 % comment\r\n<4G42"

	tokens, err := New([]byte(source)).All()
	if _, ok := err.(*LexError); !ok {
		t.Fatalf("All() error = %T %v, want *LexError", err, err)
	}
	if tokens != nil {
		t.Errorf("All() tokens = %#v, want nil on lexical error", tokens)
	}

	lexer := New([]byte(source))
	first, err := lexer.Next()
	if err != nil || first.Kind != Integer || first.Value != int64(1) {
		t.Fatalf("first Next() = %#v, error = %v; want integer 1", first, err)
	}
	if _, err := lexer.Next(); err == nil {
		t.Fatal("second Next() succeeded, want malformed-hex lexical error")
	} else if _, ok := err.(*LexError); !ok {
		t.Fatalf("second Next() error = %T %v, want *LexError", err, err)
	}
	recovered, err := lexer.Next()
	wantStart := Position{Offset: 16, Line: 2, Column: 4}
	wantEnd := Position{Offset: 18, Line: 2, Column: 6}
	if err != nil || recovered.Kind != Integer || recovered.Text != "42" || recovered.Start != wantStart || recovered.End != wantEnd {
		t.Errorf("Next() after error = %#v, error = %v; want integer 42 at %+v..%+v", recovered, err, wantStart, wantEnd)
	}
}

func TestLexUnexpectedClosingDelimiterRecovery(t *testing.T) {
	tests := []struct {
		name      string
		source    string
		wantError string
		wantStart Position
		wantEnd   Position
	}{
		{
			name:      "unexpected-right-parenthesis",
			source:    ")42",
			wantError: "unexpected ')'",
			wantStart: Position{Offset: 1, Line: 1, Column: 2},
			wantEnd:   Position{Offset: 3, Line: 1, Column: 4},
		},
		{
			name:      "isolated-greater-than",
			source:    ">42",
			wantError: "unexpected '>'",
			wantStart: Position{Offset: 1, Line: 1, Column: 2},
			wantEnd:   Position{Offset: 3, Line: 1, Column: 4},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := New([]byte(tt.source))
			_, err := lexer.Next()
			lexErr, ok := err.(*LexError)
			if !ok {
				t.Fatalf("first Next() error = %T %v, want *LexError", err, err)
			}
			if !strings.HasPrefix(lexErr.Message, tt.wantError) {
				t.Errorf("error message = %q, want prefix %q", lexErr.Message, tt.wantError)
			}
			next, err := lexer.Next()
			if err != nil {
				t.Fatalf("Next() after delimiter error: %v", err)
			}
			if next.Kind != Integer || next.Text != "42" || next.Start != tt.wantStart || next.End != tt.wantEnd {
				t.Errorf("Next() after error = %#v, want integer 42 at %+v..%+v", next, tt.wantStart, tt.wantEnd)
			}
			eof, err := lexer.Next()
			wantEOF := Position{Offset: len(tt.source), Line: 1, Column: 4}
			if err != nil || eof.Kind != EOF || eof.Start != wantEOF || eof.End != wantEOF {
				t.Errorf("EOF = %#v, error = %v; want EOF at %+v", eof, err, wantEOF)
			}
		})
	}
}

func TestLexBooleanWordsRemainExecutableNames(t *testing.T) {
	tokens, err := New([]byte("true false truex falsehood /true")).All()
	if err != nil {
		t.Fatalf("Lex boolean names: %v", err)
	}
	want := []struct {
		kind  Kind
		value any
	}{
		{Name, "true"},
		{Name, "false"},
		{Name, "truex"},
		{Name, "falsehood"},
		{LiteralName, "true"},
		{EOF, nil},
	}
	if len(tokens) != len(want) {
		t.Fatalf("token count = %d, want %d: %#v", len(tokens), len(want), tokens)
	}
	for i, expected := range want {
		if tokens[i].Kind != expected.kind || tokens[i].Value != expected.value {
			t.Errorf("token %d = (%s, %#v), want (%s, %#v)", i, tokens[i].Kind, tokens[i].Value, expected.kind, expected.value)
		}
	}
}

func TestLexUnterminatedErrorsReachStableEOF(t *testing.T) {
	for _, source := range []string{"<~unterminated", "(unterminated", "(trailing escape\\"} {
		t.Run(source, func(t *testing.T) {
			lexer := New([]byte(source))
			_, err := lexer.Next()
			if _, ok := err.(*LexError); !ok {
				t.Fatalf("first Next() error = %T %v, want *LexError", err, err)
			}
			firstEOF, err := lexer.Next()
			if err != nil || firstEOF.Kind != EOF {
				t.Fatalf("Next() after unterminated input = %#v, error = %v; want EOF", firstEOF, err)
			}
			secondEOF, err := lexer.Next()
			if err != nil || secondEOF.Kind != EOF || secondEOF.Start != firstEOF.Start || secondEOF.End != firstEOF.End {
				t.Errorf("repeated EOF = %#v, error = %v; want stable EOF at %+v", secondEOF, err, firstEOF.Start)
			}
		})
	}
}

func TestLexUTF8PositionsUseByteOffsetsAndColumns(t *testing.T) {
	tests := []struct {
		name           string
		source         string
		wantKind       Kind
		wantText       string
		wantStart      Position
		wantEnd        Position
		wantNextOffset int
	}{
		{
			name:           "literal-name",
			source:         "/é 1",
			wantKind:       LiteralName,
			wantText:       "/é",
			wantStart:      Position{Offset: 0, Line: 1, Column: 1},
			wantEnd:        Position{Offset: 3, Line: 1, Column: 4},
			wantNextOffset: 4,
		},
		{
			name:           "parenthesized-string",
			source:         "(é)42",
			wantKind:       String,
			wantText:       "(é)",
			wantStart:      Position{Offset: 0, Line: 1, Column: 1},
			wantEnd:        Position{Offset: 4, Line: 1, Column: 5},
			wantNextOffset: 4,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := New([]byte(tt.source)).All()
			if err != nil {
				t.Fatalf("Lex(%q): %v", tt.source, err)
			}
			if tokens[0].Kind != tt.wantKind || tokens[0].Text != tt.wantText {
				t.Errorf("first token = %#v, want %s text %q", tokens[0], tt.wantKind, tt.wantText)
			}
			if tokens[0].Start != tt.wantStart || tokens[0].End != tt.wantEnd {
				t.Errorf("first token span = %+v..%+v, want %+v..%+v", tokens[0].Start, tokens[0].End, tt.wantStart, tt.wantEnd)
			}
			if tokens[1].Kind != Integer || tokens[1].Start.Offset != tt.wantNextOffset {
				t.Errorf("following integer = %#v, want start offset %d", tokens[1], tt.wantNextOffset)
			}
		})
	}
}

func TestLexHexStringAdjacentTokenBoundaries(t *testing.T) {
	tests := []struct {
		name      string
		source    string
		wantKinds []Kind
		wantTexts []string
	}{
		{
			name:      "literal-name",
			source:    "<4142>/name",
			wantKinds: []Kind{String, LiteralName, EOF},
			wantTexts: []string{"<4142>", "/name"},
		},
		{
			name:      "immediately-evaluated-name",
			source:    "<4142>//name",
			wantKinds: []Kind{String, ImmediatelyEvaluatedName, EOF},
			wantTexts: []string{"<4142>", "//name"},
		},
		{
			name:      "literal-string",
			source:    "<4142>(x)",
			wantKinds: []Kind{String, String, EOF},
			wantTexts: []string{"<4142>", "(x)"},
		},
		{
			name:      "another-hex-string",
			source:    "<4142><43>",
			wantKinds: []Kind{String, String, EOF},
			wantTexts: []string{"<4142>", "<43>"},
		},
		{
			name:      "composite-delimiters",
			source:    "<4142>[]{}<<>>",
			wantKinds: []Kind{String, ArrayStart, ArrayEnd, ProcedureStart, ProcedureEnd, DictionaryStart, DictionaryEnd, EOF},
			wantTexts: []string{"<4142>", "[", "]", "{", "}", "<<", ">>"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := New([]byte(tt.source)).All()
			if err != nil {
				t.Fatalf("Lex(%q): %v", tt.source, err)
			}
			if len(tokens) != len(tt.wantKinds) {
				t.Fatalf("token count = %d, want %d: %#v", len(tokens), len(tt.wantKinds), tokens)
			}
			offset := 0
			for i, wantKind := range tt.wantKinds {
				token := tokens[i]
				if token.Kind != wantKind {
					t.Errorf("token %d kind = %s, want %s", i, token.Kind, wantKind)
				}
				if i < len(tt.wantTexts) {
					wantText := tt.wantTexts[i]
					if token.Text != wantText {
						t.Errorf("token %d text = %q, want %q", i, token.Text, wantText)
					}
					wantStart := Position{Offset: offset, Line: 1, Column: offset + 1}
					offset += len(wantText)
					wantEnd := Position{Offset: offset, Line: 1, Column: offset + 1}
					if token.Start != wantStart || token.End != wantEnd {
						t.Errorf("token %d span = %+v..%+v, want %+v..%+v", i, token.Start, token.End, wantStart, wantEnd)
					}
				} else {
					wantEOF := Position{Offset: len(tt.source), Line: 1, Column: len(tt.source) + 1}
					if token.Start != wantEOF || token.End != wantEOF {
						t.Errorf("EOF span = %+v..%+v, want %+v", token.Start, token.End, wantEOF)
					}
				}
			}
			if tokens[0].Value != "AB" {
				t.Errorf("first hexadecimal string value = %q, want AB", tokens[0].Value)
			}
		})
	}
}

func TestLexASCII85AdjacentNamesAndStringForms(t *testing.T) {
	tests := []struct {
		name      string
		source    string
		wantKind  Kind
		wantValue string
		wantEnd   Position
	}{
		{name: "literal-name", source: "<~z~>/name", wantKind: LiteralName, wantValue: "name", wantEnd: Position{Offset: 10, Line: 1, Column: 11}},
		{name: "immediately-evaluated-name", source: "<~z~>//name", wantKind: ImmediatelyEvaluatedName, wantValue: "name", wantEnd: Position{Offset: 11, Line: 1, Column: 12}},
		{name: "ordinary-string", source: "<~z~>(x)", wantKind: String, wantValue: "x", wantEnd: Position{Offset: 8, Line: 1, Column: 9}},
		{name: "hexadecimal-string", source: "<~z~><4142>", wantKind: String, wantValue: "AB", wantEnd: Position{Offset: 11, Line: 1, Column: 12}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := New([]byte(tt.source)).All()
			if err != nil {
				t.Fatalf("Lex(%q): %v", tt.source, err)
			}
			if len(tokens) != 3 {
				t.Fatalf("token count = %d, want 3: %#v", len(tokens), tokens)
			}
			if tokens[0].Kind != String || tokens[0].Value != "\x00\x00\x00\x00" || tokens[0].Text != "<~z~>" {
				t.Errorf("ASCII85 token = %#v", tokens[0])
			}
			if tokens[1].Kind != tt.wantKind || tokens[1].Value != tt.wantValue {
				t.Errorf("following token = %#v, want %s value %q", tokens[1], tt.wantKind, tt.wantValue)
			}
			wantStart := Position{Offset: 5, Line: 1, Column: 6}
			if tokens[1].Start != wantStart || tokens[1].End != tt.wantEnd {
				t.Errorf("following token span = %+v..%+v, want %+v..%+v", tokens[1].Start, tokens[1].End, wantStart, tt.wantEnd)
			}
			if tokens[2].Kind != EOF || tokens[2].Start.Offset != len(tt.source) {
				t.Errorf("EOF token = %#v, want offset %d", tokens[2], len(tt.source))
			}
		})
	}
}

func TestLexASCII85MixedWhitespaceCommentAndStableEOF(t *testing.T) {
	for _, ending := range []struct {
		name string
		text string
	}{
		{name: "LF", text: "\n"},
		{name: "CR", text: "\r"},
		{name: "CRLF", text: "\r\n"},
	} {
		t.Run(ending.name, func(t *testing.T) {
			prefix := "<~z~> \t% mixed comment" + ending.text
			source := prefix + "//after"
			lexer := New([]byte(source))

			first, err := lexer.Next()
			if err != nil {
				t.Fatalf("first Next(): %v", err)
			}
			if first.Kind != String || first.Text != "<~z~>" {
				t.Fatalf("first token = %#v, want ASCII85 String", first)
			}

			second, err := lexer.Next()
			if err != nil {
				t.Fatalf("second Next(): %v", err)
			}
			wantStart := Position{Offset: len(prefix), Line: 2, Column: 1}
			wantEnd := Position{Offset: len(source), Line: 2, Column: 8}
			if second.Kind != ImmediatelyEvaluatedName || second.Value != "after" || second.Start != wantStart || second.End != wantEnd {
				t.Errorf("name after mixed whitespace/comment = %#v, want span %+v..%+v", second, wantStart, wantEnd)
			}

			eof, err := lexer.Next()
			if err != nil {
				t.Fatalf("EOF Next(): %v", err)
			}
			repeated, err := lexer.Next()
			if err != nil {
				t.Fatalf("repeated EOF Next(): %v", err)
			}
			if eof.Kind != EOF || repeated.Kind != EOF || repeated.Start != eof.Start || repeated.End != eof.End {
				t.Errorf("EOF sequence = %#v then %#v; want stable EOF", eof, repeated)
			}
		})
	}
}

func TestLexASCII85CompositeDelimiterAndCommentBoundaries(t *testing.T) {
	t.Run("immediate-composite-delimiters", func(t *testing.T) {
		source := "<~z~>[]{}<<>>"
		tokens, err := New([]byte(source)).All()
		if err != nil {
			t.Fatalf("lex ASCII85 followed by composite delimiters: %v", err)
		}
		wantKinds := []Kind{String, ArrayStart, ArrayEnd, ProcedureStart, ProcedureEnd, DictionaryStart, DictionaryEnd, EOF}
		wantOffsets := []int{0, 5, 6, 7, 8, 9, 11, 13}
		if len(tokens) != len(wantKinds) {
			t.Fatalf("token count = %d, want %d: %#v", len(tokens), len(wantKinds), tokens)
		}
		for i, wantKind := range wantKinds {
			if tokens[i].Kind != wantKind {
				t.Errorf("token %d kind = %s, want %s", i, tokens[i].Kind, wantKind)
			}
			wantPosition := Position{Offset: wantOffsets[i], Line: 1, Column: wantOffsets[i] + 1}
			if tokens[i].Start != wantPosition {
				t.Errorf("token %d position = %+v, want %+v", i, tokens[i].Start, wantPosition)
			}
		}
		if tokens[0].Text != "<~z~>" || tokens[0].Value != "\x00\x00\x00\x00" {
			t.Errorf("ASCII85 token = %#v", tokens[0])
		}
	})

	for _, ending := range []struct {
		name string
		text string
	}{
		{name: "LF", text: "\n"},
		{name: "CR", text: "\r"},
		{name: "CRLF", text: "\r\n"},
	} {
		t.Run("comment-"+ending.name, func(t *testing.T) {
			source := "<~z~>%note" + ending.text + "42"
			tokens, err := New([]byte(source)).All()
			if err != nil {
				t.Fatalf("lex ASCII85 followed by comment: %v", err)
			}
			if len(tokens) != 3 {
				t.Fatalf("token count = %d, want 3: %#v", len(tokens), tokens)
			}
			if tokens[0].Kind != String || tokens[0].Text != "<~z~>" {
				t.Errorf("ASCII85 token = %#v", tokens[0])
			}
			wantOffset := len("<~z~>%note" + ending.text)
			wantPosition := Position{Offset: wantOffset, Line: 2, Column: 1}
			if tokens[1].Kind != Integer || tokens[1].Value != int64(42) || tokens[1].Start != wantPosition {
				t.Errorf("integer after %s comment = %#v, want position %+v", ending.name, tokens[1], wantPosition)
			}
			if tokens[2].Kind != EOF || tokens[2].Start.Offset != len(source) {
				t.Errorf("EOF token = %#v, want offset %d", tokens[2], len(source))
			}
		})
	}

	t.Run("incremental-next-matches-all", func(t *testing.T) {
		source := "<~z~>[]{}<<>>%tail\r\n/after"
		all, err := New([]byte(source)).All()
		if err != nil {
			t.Fatalf("All(): %v", err)
		}
		lexer := New([]byte(source))
		var incremental []Token
		for {
			token, nextErr := lexer.Next()
			if nextErr != nil {
				t.Fatalf("Next() after %d tokens: %v", len(incremental), nextErr)
			}
			incremental = append(incremental, token)
			if token.Kind == EOF {
				break
			}
			if len(incremental) > len(all)+1 {
				t.Fatalf("Next() did not reach EOF: %#v", incremental)
			}
		}
		if !reflect.DeepEqual(incremental, all) {
			t.Errorf("incremental Next() tokens differ from All()\nNext: %#v\nAll:  %#v", incremental, all)
		}
	})
}

func TestLexASCII85EmptyAndFollowingTokenPositions(t *testing.T) {
	tests := []struct {
		name      string
		source    string
		wantValue string
		wantText  string
		wantStart Position
	}{
		{name: "empty-before-integer", source: "<~~>42", wantValue: "", wantText: "<~~>", wantStart: Position{Offset: 4, Line: 1, Column: 5}},
		{name: "empty-before-CR-integer", source: "<~~>\r42", wantValue: "", wantText: "<~~>", wantStart: Position{Offset: 5, Line: 2, Column: 1}},
		{name: "empty-before-LF-integer", source: "<~~>\n42", wantValue: "", wantText: "<~~>", wantStart: Position{Offset: 5, Line: 2, Column: 1}},
		{name: "empty-before-CRLF-integer", source: "<~~>\r\n42", wantValue: "", wantText: "<~~>", wantStart: Position{Offset: 6, Line: 2, Column: 1}},
		{name: "CR-inside-payload", source: "<~z\r~>42", wantValue: "\x00\x00\x00\x00", wantText: "<~z\r~>", wantStart: Position{Offset: 6, Line: 2, Column: 3}},
		{name: "LF-inside-payload", source: "<~z\n~>42", wantValue: "\x00\x00\x00\x00", wantText: "<~z\n~>", wantStart: Position{Offset: 6, Line: 2, Column: 3}},
		{name: "CRLF-inside-payload", source: "<~z\r\n~>42", wantValue: "\x00\x00\x00\x00", wantText: "<~z\r\n~>", wantStart: Position{Offset: 7, Line: 2, Column: 3}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := New([]byte(tt.source)).All()
			if err != nil {
				t.Fatalf("Lex(%q): %v", tt.source, err)
			}
			if len(tokens) != 3 {
				t.Fatalf("token count = %d, want 3: %#v", len(tokens), tokens)
			}
			if tokens[0].Kind != String || tokens[0].Value != tt.wantValue {
				t.Errorf("ASCII85 token = %#v, want String value %q", tokens[0], tt.wantValue)
			}
			if tokens[0].Text != tt.wantText {
				t.Errorf("ASCII85 text = %q, want exact token spelling %q", tokens[0].Text, tt.wantText)
			}
			if tokens[1].Kind != Integer || tokens[1].Value != int64(42) {
				t.Errorf("following token = %#v, want Integer(42)", tokens[1])
			}
			if tokens[1].Start != tt.wantStart {
				t.Errorf("following token position = %+v, want %+v", tokens[1].Start, tt.wantStart)
			}
			if tokens[2].Kind != EOF || tokens[2].Start.Offset != len(tt.source) {
				t.Errorf("EOF token = %#v, want offset %d", tokens[2], len(tt.source))
			}
		})
	}

	// Empty and non-empty ASCII85 strings may be directly adjacent; neither
	// terminator may be consumed as part of the neighboring token.
	source := "<~~><~z~>42"
	tokens, err := New([]byte(source)).All()
	if err != nil {
		t.Fatalf("lex adjacent empty and non-empty ASCII85 strings: %v", err)
	}
	if len(tokens) != 4 {
		t.Fatalf("adjacent token count = %d, want 4: %#v", len(tokens), tokens)
	}
	if tokens[0].Kind != String || tokens[0].Value != "" || tokens[0].Text != "<~~>" {
		t.Errorf("empty ASCII85 token = %#v", tokens[0])
	}
	if tokens[1].Kind != String || tokens[1].Value != "\x00\x00\x00\x00" || tokens[1].Text != "<~z~>" {
		t.Errorf("non-empty ASCII85 token = %#v", tokens[1])
	}
	if tokens[2].Kind != Integer || tokens[2].Value != int64(42) || tokens[2].Start != (Position{Offset: 9, Line: 1, Column: 10}) {
		t.Errorf("integer after adjacent ASCII85 strings = %#v", tokens[2])
	}
	if tokens[3].Kind != EOF || tokens[3].Start.Offset != len(source) {
		t.Errorf("EOF token = %#v", tokens[3])
	}
}

func TestLexASCII85AdjacentTokensPreserveBoundaries(t *testing.T) {
	source := []byte("<~!!~><~!!!~>\r\n42 /next")
	tokens, err := New(source).All()
	if err != nil {
		t.Fatalf("lex adjacent ASCII85 strings: %v", err)
	}
	if len(tokens) != 5 {
		t.Fatalf("token count = %d, want 5: %#v", len(tokens), tokens)
	}
	if tokens[0].Kind != String || tokens[0].Value != "\x00" || tokens[0].Text != "<~!!~>" {
		t.Errorf("first ASCII85 token = %#v", tokens[0])
	}
	if tokens[1].Kind != String || tokens[1].Value != "\x00\x00" || tokens[1].Text != "<~!!!~>" {
		t.Errorf("second ASCII85 token = %#v", tokens[1])
	}
	if tokens[2].Kind != Integer || tokens[2].Value != int64(42) || tokens[2].Start != (Position{Offset: 15, Line: 2, Column: 1}) {
		t.Errorf("integer after ASCII85 strings = %#v", tokens[2])
	}
	if tokens[3].Kind != LiteralName || tokens[3].Value != "next" || tokens[3].Start != (Position{Offset: 18, Line: 2, Column: 4}) {
		t.Errorf("name after ASCII85 strings = %#v", tokens[3])
	}
	if tokens[4].Kind != EOF || tokens[4].Start.Offset != len(source) {
		t.Errorf("EOF token = %#v", tokens[4])
	}
}

func TestLexASCII85RejectsTrailingEncodedDataBeforeTerminator(t *testing.T) {
	for _, source := range []string{
		"<~!!!!!!~>",
		"<~!!!!z~>",
		"<~!!!!!x~>",
	} {
		t.Run(source, func(t *testing.T) {
			_, err := New([]byte(source)).All()
			if err == nil {
				t.Fatalf("expected malformed ASCII85 input to fail")
			}
			lexErr, ok := err.(*LexError)
			if !ok {
				t.Fatalf("error = %#v, want *LexError", err)
			}
			if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
				t.Fatalf("error position = %+v, want opening delimiter", lexErr.Position)
			}
		})
	}
}

// TestPLRMSystemNameTableExhaustiveAssignedRanges checks every published
// Appendix F index, including the intentionally unassigned gap.
func TestPLRMSystemNameTableExhaustiveAssignedRanges(t *testing.T) {
	resolver := PLRMSystemNameTable{}
	for index := uint32(0); index <= 480; index++ {
		_, ok := resolver.ResolveSystemName(index)
		assigned := index <= 225 || index >= 256
		if ok != assigned {
			t.Errorf("ResolveSystemName(%d) assigned = %v, want %v", index, ok, assigned)
		}
		if assigned {
			name, _ := resolver.ResolveSystemName(index)
			if name == "" {
				t.Errorf("ResolveSystemName(%d) returned an empty canonical name", index)
			}
		}
	}
	for _, index := range []uint32{481, ^uint32(0)} {
		if name, ok := resolver.ResolveSystemName(index); ok || name != "" {
			t.Errorf("ResolveSystemName(%d) = (%q, %v), want empty, false", index, name, ok)
		}
	}
}

// TestAdvanceOpaqueRejectsInvalidAdvanceState covers defensive no-op paths
// before advanceOpaque computes an end offset or reads from the source.
func TestAdvanceOpaqueRejectsInvalidAdvanceState(t *testing.T) {
	tests := []struct {
		name   string
		offset int
		count  int
	}{
		{name: "negative count", offset: 0, count: -1},
		{name: "zero count", offset: 0, count: 0},
		{name: "negative lexer offset", offset: -1, count: 1},
		{name: "offset at end", offset: 3, count: 1},
		{name: "offset beyond end", offset: 4, count: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New([]byte("abc"))
			l.off = tt.offset
			before := l.position()
			l.advanceOpaque(tt.count)
			if got := l.position(); got != before {
				t.Fatalf("position after advanceOpaque(%d) at offset %d = %+v, want unchanged %+v", tt.count, tt.offset, got, before)
			}
		})
	}

	var nilLexer *Lexer
	nilLexer.advanceOpaque(1)
}

func TestBinarySequenceLengthFitsUsesFullInputWidth(t *testing.T) {
	tests := []struct {
		name        string
		totalSize   uint32
		inputLength uint64
		want        bool
	}{
		{name: "equal length", totalSize: 128, inputLength: 128, want: true},
		{name: "input is longer", totalSize: 128, inputLength: 129, want: true},
		{name: "input is shorter", totalSize: 129, inputLength: 128, want: false},
		{name: "input exceeds uint32 range", totalSize: ^uint32(0), inputLength: uint64(1) << 32, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := binarySequenceLengthFits(tt.totalSize, tt.inputLength); got != tt.want {
				t.Fatalf("binarySequenceLengthFits(%d, %d) = %v, want %v", tt.totalSize, tt.inputLength, got, tt.want)
			}
		})
	}
}

// FuzzLexerTokenSpansAreMonotonicAndLossless checks scanner progress and
// source-span fidelity across arbitrary mixtures of PostScript text and bytes.
func FuzzLexerTokenSpansAreMonotonicAndLossless(f *testing.F) {
	for _, seed := range [][]byte{
		[]byte("123 /name //system (nested (string))"),
		[]byte("% comment\r\n[1 2 {3}]"),
		[]byte("<4142> <~!!~>"),
		[]byte{128, 1, 0, 0, 0, 0, 0, 0, 0},
		[]byte{132, 0, 0, 0, 42, 149, 0, 0, 0},
		[]byte{0, 9, 10, 12, 13, 32, 127, 128, 159, 160, 255},
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, source []byte) {
		l := New(source)
		previousEnd := 0
		for steps := 0; steps <= len(source)+1; steps++ {
			token, err := l.Next()
			if err != nil {
				if _, ok := err.(*LexError); !ok {
					t.Fatalf("Next() error type = %T, want *LexError", err)
				}
				return
			}
			if token.Start.Offset < previousEnd || token.End.Offset < token.Start.Offset ||
				token.End.Offset > len(source) {
				t.Fatalf("non-monotonic or out-of-range token span: previous end %d, token %#v, source length %d",
					previousEnd, token, len(source))
			}
			if token.Kind == EOF {
				if token.Start.Offset != len(source) || token.End.Offset != len(source) {
					t.Fatalf("EOF span = %+v..%+v, want source end %d", token.Start, token.End, len(source))
				}
				again, err := l.Next()
				if err != nil || again.Kind != EOF || again.Start != token.Start || again.End != token.End {
					t.Fatalf("repeated EOF = (%#v, %v), want stable EOF %#v", again, err, token)
				}
				return
			}
			if token.End.Offset <= token.Start.Offset {
				t.Fatalf("non-EOF token made no source progress: %#v", token)
			}
			if got, want := token.Text, string(source[token.Start.Offset:token.End.Offset]); got != want {
				t.Fatalf("token text = %q, want exact source span %q", got, want)
			}
			previousEnd = token.End.Offset
		}
		t.Fatalf("lexer did not terminate within source-length bound (len=%d, offset=%d)", len(source), l.off)
	})
}

// FuzzDecodeBinaryObjectSequenceRejectsMalformedPayloadsSafely exercises the
// binary object decoder directly, including header metadata and endian pairs.
func FuzzDecodeBinaryObjectSequenceRejectsMalformedPayloadsSafely(f *testing.F) {
	f.Add(byte(128), byte(1), byte(4), []byte{0, 7, 0, 0, 0, 0, 0, 0}, false)
	f.Add(byte(129), byte(1), byte(4), []byte{1, 0, 0, 0, 42, 0, 0, 0}, true)
	f.Add(byte(130), byte(1), byte(4), []byte{2, 0, 0, 0, 0, 0, 0, 0}, false)
	f.Add(byte(131), byte(1), byte(8), []byte{4, 0, 0, 0, 1, 0, 0, 0}, true)
	f.Add(byte(127), byte(0), byte(0), []byte{}, false)
	f.Add(byte(132), byte(255), byte(12), []byte{9, 0, 1, 0, 0, 0, 0, 0}, true)
	f.Fuzz(func(t *testing.T, typ, topCount, headerSize byte, payload []byte, little bool) {
		totalSize := len(payload) + int(headerSize)
		seq, err := decodeBinaryObjectSequence(typ, int(topCount), totalSize, payload, little, nil)
		if err != nil {
			return
		}
		if seq == nil {
			t.Fatal("decoder returned a nil sequence without an error")
		}
		if seq.TokenType != typ || seq.TopLevelCount != int(topCount) || seq.TotalSize != totalSize {
			t.Fatalf("sequence metadata = %+v, want type=%d topCount=%d totalSize=%d", seq, typ, topCount, totalSize)
		}
		if len(seq.Objects) < seq.TopLevelCount {
			t.Fatalf("decoded object count %d is smaller than top-level count %d", len(seq.Objects), seq.TopLevelCount)
		}
		for i, object := range seq.Objects {
			if ref, ok := object.Value.(BinaryArrayReference); ok {
				if ref.Offset < 0 || ref.Length < 0 || ref.Offset > len(seq.Objects) ||
					ref.Length > len(seq.Objects)-ref.Offset {
					t.Fatalf("object %d has out-of-range decoded array reference %+v for %d objects", i, ref, len(seq.Objects))
				}
			}
		}
	})
}

// FuzzPostScriptNamePreservesHashBytes checks that arbitrary regular name bytes,
// including '#xx'-looking sequences, are preserved without PDF-style decoding.
func FuzzPostScriptNamePreservesHashBytes(f *testing.F) {
	for _, seed := range []string{"plain-name", "#20", "a#2Fb", "##23", "#00#7f#FF", "#", "#0", "#GG", "name#2", "a#2g"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, suffix string) {
		for i := 0; i < len(suffix); i++ {
			b := suffix[i]
			if isWhite(b) || isDelimiterOrSpace(b) || isBinaryTokenIntroducer(b) {
				return
			}
		}
		source := "x" + suffix
		tokens, err := New([]byte(source)).All()
		if err != nil {
			t.Fatalf("Lex(%q) error = %v", source, err)
		}
		if len(tokens) != 2 || tokens[0].Kind != Name || tokens[0].Value != source || tokens[1].Kind != EOF {
			t.Fatalf("Lex(%q) = %#v, want exact executable name and EOF", source, tokens)
		}
	})
}

// FuzzPostScriptNumericGrammarClassification checks numericSyntax against an
// independent byte-level grammar and verifies parseNumber never accepts a
// token that the grammar classifies as a name.
func FuzzPostScriptNumericGrammarClassification(f *testing.F) {
	for _, seed := range []string{
		"0", "-0", "+17", "1.25", ".5", "5.", "-.25e+2",
		"2#101", "8#377", "16#ff", "36#z", "2#2", "1#0",
		"", "+", "-", ".", "e2", "1e", "1e+", "1..0",
		"NaN", "Inf", "0x1p2", "1_000", "01#1", "37#z",
		"2#101#1", "1e9999", "999999999999999999999999999999999999999",
		"１２３", "1\x00", "1a", "#20",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, source string) {
		want := referencePostScriptNumericSyntax(source)
		got := numericSyntax(source)
		if got != want {
			t.Fatalf("numericSyntax(%q) = %v, reference grammar = %v", source, got, want)
		}
		value, parsed := parseNumber(source)
		if parsed && !want {
			t.Fatalf("parseNumber(%q) accepted a token outside PostScript numeric grammar: %#v", source, value)
		}
		if !parsed {
			return // Valid numeric spellings may exceed the implementation's range.
		}
		switch number := value.(type) {
		case int64:
		case float64:
			if math.IsNaN(number) || math.IsInf(number, 0) {
				t.Fatalf("parseNumber(%q) returned non-finite real %v", source, number)
			}
		default:
			t.Fatalf("parseNumber(%q) returned unsupported numeric type %T", source, value)
		}
	})
}

// referencePostScriptNumericSyntax deliberately avoids the production grammar
// helpers so fuzzing can detect disagreements in their character handling.
func referencePostScriptNumericSyntax(s string) bool {
	if strings.Contains(s, "#") {
		if strings.Count(s, "#") != 1 {
			return false
		}
		parts := strings.SplitN(s, "#", 2)
		if parts[0] == "" || parts[1] == "" {
			return false
		}
		base := 0
		for i := 0; i < len(parts[0]); i++ {
			if parts[0][i] < '0' || parts[0][i] > '9' {
				return false
			}
			base = base*10 + int(parts[0][i]-'0')
			if base > 36 {
				return false
			}
		}
		if base < 2 {
			return false
		}
		for i := 0; i < len(parts[1]); i++ {
			b := parts[1][i]
			digit := -1
			switch {
			case b >= '0' && b <= '9':
				digit = int(b - '0')
			case b >= 'a' && b <= 'z':
				digit = int(b-'a') + 10
			case b >= 'A' && b <= 'Z':
				digit = int(b-'A') + 10
			}
			if digit < 0 || digit >= base {
				return false
			}
		}
		return true
	}
	i := 0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	before := i
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	hasDigits := i > before
	isReal := false
	if i < len(s) && s[i] == '.' {
		isReal = true
		i++
		after := i
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		hasDigits = hasDigits || i > after
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		isReal = true
		i++
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
		exponentStart := i
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i == exponentStart {
			return false
		}
	}
	return hasDigits && i == len(s) && (isReal || signedReferenceDecimal(s))
}

func signedReferenceDecimal(s string) bool {
	if s == "" {
		return false
	}
	if s[0] == '+' || s[0] == '-' {
		s = s[1:]
	}
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// FuzzASCII85RoundTripWithPostScriptWhitespace verifies successful ASCII85
// decoding for arbitrary payload bytes while exercising every PostScript
// whitespace byte inside the encoded representation (excluding vertical tab).
func FuzzASCII85RoundTripWithPostScriptWhitespace(f *testing.F) {
	for _, seed := range [][]byte{
		{}, {0}, {0, 1, 2, 3}, []byte("PostScript ASCII85"),
		[]byte{0, 0, 0, 0}, []byte{0xff, 0xfe, 0xfd, 0xfc, 0xfb},
		[]byte("~>"), []byte("\x00\r\n\t\f\v "),
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, payload []byte) {
		if len(payload) > 4096 {
			t.Skip()
		}
		encoded := make([]byte, ascii85.MaxEncodedLen(len(payload)))
		n := ascii85.Encode(encoded, payload)
		encoded = encoded[:n]
		whitespace := []byte{0, '\t', '\n', '\f', '\r', ' '}
		withWhitespace := make([]byte, 0, len(encoded)*2)
		for i, b := range encoded {
			withWhitespace = append(withWhitespace, b)
			if len(whitespace) > 0 && i%len(whitespace) == 0 {
				withWhitespace = append(withWhitespace, whitespace[(i/len(whitespace))%len(whitespace)])
			}
		}
		source := make([]byte, 0, len(withWhitespace)+4)
		source = append(source, '<', '~')
		source = append(source, withWhitespace...)
		source = append(source, '~', '>')
		l := New(source)
		token, err := l.Next()
		if err != nil {
			t.Fatalf("valid ASCII85 round trip failed for payload %x: %v", payload, err)
		}
		if token.Kind != String || token.Value != string(payload) {
			t.Fatalf("ASCII85 decoded token = (%v, %q), want String %q", token.Kind, token.Value, string(payload))
		}
		if token.Text != string(source) {
			t.Fatalf("ASCII85 token text = %q, want full source %q", token.Text, string(source))
		}
		eof, err := l.Next()
		if err != nil || eof.Kind != EOF || eof.Start.Offset != len(source) || eof.End.Offset != len(source) {
			t.Fatalf("EOF after ASCII85 token = (%+v, %v), want stable EOF at %d", eof, err, len(source))
		}
	})
}

func TestLexAllTriviaReturnsSingleEOFAtFinalPosition(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   Position
	}{
		{name: "empty input", source: "", want: Position{Offset: 0, Line: 1, Column: 1}},
		{name: "whitespace only", source: " \t\n", want: Position{Offset: 3, Line: 2, Column: 1}},
		{name: "comment to EOF", source: "% comment", want: Position{Offset: 9, Line: 1, Column: 10}},
		{name: "comment with CRLF", source: "%x\r\n", want: Position{Offset: 4, Line: 2, Column: 1}},
		{name: "comment with form feed", source: "%x\f", want: Position{Offset: 3, Line: 1, Column: 4}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := New([]byte(tt.source)).All()
			if err != nil {
				t.Fatalf("All() error = %v", err)
			}
			if len(tokens) != 1 {
				t.Fatalf("All() returned %d tokens, want only EOF: %#v", len(tokens), tokens)
			}
			if tokens[0].Kind != EOF {
				t.Fatalf("only token = %s, want EOF", tokens[0].Kind)
			}
			if tokens[0].Start != tt.want || tokens[0].End != tt.want {
				t.Fatalf("EOF span = %+v..%+v, want %+v", tokens[0].Start, tokens[0].End, tt.want)
			}
		})
	}
}

// TestAdvanceAfterOpaqueCRDistinguishesFollowingBytes locks down the pending-CR
// state when an opaque payload ends immediately after CR. A following LF is
// part of the same line ending; any other byte clears the pending state and is
// counted normally by both advancement paths.
func TestAdvanceAfterOpaqueCRDistinguishesFollowingBytes(t *testing.T) {
	tests := []struct {
		name             string
		advanceFollowing func(*Lexer)
	}{
		{name: "ordinary advance with non-LF", advanceFollowing: func(l *Lexer) { l.advance() }},
		{name: "opaque advance with non-LF", advanceFollowing: func(l *Lexer) { l.advanceOpaque(1) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			l := New([]byte("\rX\n"))
			l.advanceOpaque(1)
			if l.pendingCR {
				t.Fatal("pendingCR = true after boundary CR followed by non-LF, want false")
			}
			if got, want := l.position(), (Position{Offset: 1, Line: 2, Column: 1}); got != want {
				t.Fatalf("position after boundary CR = %+v, want %+v", got, want)
			}
			tt.advanceFollowing(l)
			if l.pendingCR {
				t.Fatal("pendingCR remained set after consuming a non-LF byte")
			}
			if got, want := l.position(), (Position{Offset: 2, Line: 2, Column: 2}); got != want {
				t.Fatalf("position after non-LF continuation = %+v, want %+v", got, want)
			}
			l.advance()
			if got, want := l.position(), (Position{Offset: 3, Line: 3, Column: 1}); got != want {
				t.Fatalf("position after subsequent LF = %+v, want %+v", got, want)
			}
		})
	}

	t.Run("stale pending CR clears before non-LF", func(t *testing.T) {
		l := New([]byte("X"))
		l.pendingCR = true
		l.advance()
		if l.pendingCR {
			t.Fatal("pendingCR remained set after non-LF byte")
		}
		if got, want := l.position(), (Position{Offset: 1, Line: 1, Column: 2}); got != want {
			t.Fatalf("position after non-LF continuation = %+v, want %+v", got, want)
		}
	})

	t.Run("opaque form feed preserves line", func(t *testing.T) {
		l := New([]byte("\fX"))
		l.advanceOpaque(1)
		if got, want := l.position(), (Position{Offset: 1, Line: 1, Column: 2}); got != want {
			t.Fatalf("position after opaque form feed = %+v, want %+v", got, want)
		}
		l.advance()
		if got, want := l.position(), (Position{Offset: 2, Line: 1, Column: 3}); got != want {
			t.Fatalf("position after following byte = %+v, want %+v", got, want)
		}
	})
}

// TestLexBinaryTokenErrorsLeaveDeterministicNextState verifies that a rejected
// binary token consumes only the bytes required to identify the error. A
// subsequent Next call must begin at the first byte after that consumed prefix.
func TestLexBOSTruncationErrorsPreserveNextPosition(t *testing.T) {
	tests := []struct {
		name       string
		source     []byte
		wantKinds  []Kind
		wantTexts  []string
		wantStarts []Position
		wantEnds   []Position
	}{
		{
			name:       "normal-header-short",
			source:     []byte{128, '1', ' ', 't'},
			wantKinds:  []Kind{EOF},
			wantTexts:  []string{""},
			wantStarts: []Position{{Offset: 4, Line: 1, Column: 5}},
			wantEnds:   []Position{{Offset: 4, Line: 1, Column: 5}},
		},
		{
			name:       "extended-header-short",
			source:     []byte{128, 0, 0, 't', 'a'},
			wantKinds:  []Kind{Name, EOF},
			wantTexts:  []string{"a", ""},
			wantStarts: []Position{{Offset: 4, Line: 1, Column: 5}, {Offset: 5, Line: 1, Column: 6}},
			wantEnds:   []Position{{Offset: 5, Line: 1, Column: 6}, {Offset: 5, Line: 1, Column: 6}},
		},
		{
			name:       "normal-payload-short-with-crlf",
			source:     []byte{128, 1, 0, 12, '\r', '\n', 'x'},
			wantKinds:  []Kind{Name, EOF},
			wantTexts:  []string{"x", ""},
			wantStarts: []Position{{Offset: 6, Line: 2, Column: 1}, {Offset: 7, Line: 2, Column: 2}},
			wantEnds:   []Position{{Offset: 7, Line: 2, Column: 2}, {Offset: 7, Line: 2, Column: 2}},
		},
		{
			name:       "extended-payload-short-with-crlf",
			source:     []byte{128, 0, 0, 1, 0, 0, 0, 16, '\r', '\n', 'x'},
			wantKinds:  []Kind{Name, EOF},
			wantTexts:  []string{"x", ""},
			wantStarts: []Position{{Offset: 10, Line: 2, Column: 1}, {Offset: 11, Line: 2, Column: 2}},
			wantEnds:   []Position{{Offset: 11, Line: 2, Column: 2}, {Offset: 11, Line: 2, Column: 2}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := New(tt.source)
			_, err := lexer.Next()
			var lexErr *LexError
			if !errors.As(err, &lexErr) {
				t.Fatalf("first Next() error = %T (%v), want *LexError", err, err)
			}
			if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
				t.Errorf("error position = %+v, want BOS token start", lexErr.Position)
			}
			for i, wantKind := range tt.wantKinds {
				token, nextErr := lexer.Next()
				if nextErr != nil {
					t.Fatalf("Next() recovery step %d: %v", i, nextErr)
				}
				if token.Kind != wantKind || token.Text != tt.wantTexts[i] || token.Start != tt.wantStarts[i] || token.End != tt.wantEnds[i] {
					t.Errorf("recovery token %d = %#v, want %s %q at %+v..%+v", i, token, wantKind, tt.wantTexts[i], tt.wantStarts[i], tt.wantEnds[i])
				}
			}
			repeated, nextErr := lexer.Next()
			last := tt.wantStarts[len(tt.wantStarts)-1]
			if nextErr != nil || repeated.Kind != EOF || repeated.Start != last || repeated.End != last {
				t.Errorf("repeated EOF = %#v, error = %v; want stable EOF at %+v", repeated, nextErr, last)
			}
		})
	}
}

func TestLexBOSArrayReferenceIntegerAndEmptyRangeBoundaries(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{name: "big-endian", tokenType: 128},
		{name: "little-endian", tokenType: 129, little: true},
		{name: "big-endian-native-real", tokenType: 130},
		{name: "little-endian-native-real", tokenType: 131, little: true},
	}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			header := func(topCount uint16, payloadSize int) []byte {
				out := []byte{encoding.tokenType, 0, 0, 0, 0, 0, 0, 0}
				if encoding.little {
					binary.LittleEndian.PutUint16(out[2:4], topCount)
					binary.LittleEndian.PutUint32(out[4:8], uint32(8+payloadSize))
				} else {
					binary.BigEndian.PutUint16(out[2:4], topCount)
					binary.BigEndian.PutUint32(out[4:8], uint32(8+payloadSize))
				}
				return out
			}
			assertDecodeError := func(t *testing.T, topCount uint16, payload []byte, want string) {
				t.Helper()
				lexer := New(append(header(topCount, len(payload)), payload...))
				_, err := lexer.Next()
				var lexErr *LexError
				if !errors.As(err, &lexErr) || !strings.Contains(lexErr.Message, want) {
					t.Fatalf("Next() error = %v, want %q", err, want)
				}
				if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
					t.Errorf("error position = %+v, want BOS introducer", lexErr.Position)
				}
				if lexer.off != 8 || lexer.position() != (Position{Offset: 8, Line: 1, Column: 9}) {
					t.Errorf("lexer position after error = %+v (offset %d), want offset 8 / 1:9", lexer.position(), lexer.off)
				}
			}

			t.Run("empty-array-ignores-maximal-value-field", func(t *testing.T) {
				payload := bosObject(9, 0, ^uint32(0), encoding.little)
				tokens, err := New(append(header(1, len(payload)), payload...)).All()
				if err != nil {
					t.Fatalf("decode empty array with ignored maximal value: %v", err)
				}
				seq := tokens[0].Value.(*BinaryObjectSequenceData)
				if len(seq.Objects) != 1 || seq.Objects[0].Value != (BinaryArrayReference{}) {
					t.Fatalf("empty array value = %#v, want zero BinaryArrayReference", seq.Objects)
				}
			})

			t.Run("empty-and-non-empty-arrays-coexist", func(t *testing.T) {
				payload := bosObject(9, 0, ^uint32(0), encoding.little)
				payload = append(payload, bosObject(9, 1, 16, encoding.little)...)
				payload = append(payload, bosObject(1, 0, 77, encoding.little)...)
				tokens, err := New(append(header(2, len(payload)), payload...)).All()
				if err != nil {
					t.Fatalf("decode mixed empty and non-empty arrays: %v", err)
				}
				seq := tokens[0].Value.(*BinaryObjectSequenceData)
				if len(seq.Objects) != 3 ||
					seq.Objects[0].Value != (BinaryArrayReference{}) ||
					seq.Objects[1].Value != (BinaryArrayReference{Offset: 2, Length: 1}) ||
					seq.Objects[2].Value != int64(77) {
					t.Fatalf("mixed array records = %#v", seq.Objects)
				}
			})

			t.Run("maximum-uint16-length-is-out-of-range", func(t *testing.T) {
				payload := bosObject(9, ^uint16(0), 0, encoding.little)
				assertDecodeError(t, 1, payload, "array range is outside sequence bounds")
			})

			t.Run("aligned-maximum-near-uint32-offset-is-out-of-range", func(t *testing.T) {
				payload := bosObject(9, 1, 0xfffffff8, encoding.little)
				assertDecodeError(t, 1, payload, "array range is outside sequence bounds")
			})

			t.Run("maximum-uint32-offset-is-unaligned", func(t *testing.T) {
				payload := bosObject(9, 1, ^uint32(0), encoding.little)
				assertDecodeError(t, 1, payload, "array offset is not 8-byte aligned")
			})
		})
	}
}

func TestLexBOSNestedAndCyclicArrayReferenceGraphs(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{name: "big-endian", tokenType: 128},
		{name: "little-endian", tokenType: 129, little: true},
		{name: "big-endian-native-real", tokenType: 130},
		{name: "little-endian-native-real", tokenType: 131, little: true},
	}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			header := func(topCount uint16, payloadSize int) []byte {
				out := []byte{encoding.tokenType, 0, 0, 0, 0, 0, 0, 0}
				if encoding.little {
					binary.LittleEndian.PutUint16(out[2:4], topCount)
					binary.LittleEndian.PutUint32(out[4:8], uint32(8+payloadSize))
				} else {
					binary.BigEndian.PutUint16(out[2:4], topCount)
					binary.BigEndian.PutUint32(out[4:8], uint32(8+payloadSize))
				}
				return out
			}
			decode := func(t *testing.T, topCount uint16, payload []byte) *BinaryObjectSequenceData {
				t.Helper()
				tokens, err := New(append(header(topCount, len(payload)), payload...)).All()
				if err != nil {
					t.Fatalf("decode reference graph: %v", err)
				}
				if len(tokens) != 2 || tokens[0].Kind != BinaryObjectSequence || tokens[1].Kind != EOF {
					t.Fatalf("tokens = %#v, want BOS and EOF", tokens)
				}
				return tokens[0].Value.(*BinaryObjectSequenceData)
			}
			assertBadSubsidiaryReference := func(t *testing.T, payload []byte) {
				t.Helper()
				lexer := New(append(header(1, len(payload)), payload...))
				_, err := lexer.Next()
				var lexErr *LexError
				if !errors.As(err, &lexErr) || !strings.Contains(lexErr.Message, "array range is outside sequence bounds") {
					t.Fatalf("Next() error = %v, want out-of-bounds subsidiary array reference", err)
				}
				if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
					t.Errorf("error position = %+v, want BOS introducer", lexErr.Position)
				}
				if lexer.off != 8 || lexer.position() != (Position{Offset: 8, Line: 1, Column: 9}) {
					t.Errorf("lexer position after error = %+v (offset %d), want offset 8 / 1:9", lexer.position(), lexer.off)
				}
			}

			t.Run("three-level-nesting", func(t *testing.T) {
				payload := bosObject(9, 1, 8, encoding.little)
				payload = append(payload, bosObject(9, 1, 16, encoding.little)...)
				payload = append(payload, bosObject(9, 1, 24, encoding.little)...)
				payload = append(payload, bosObject(1, 0, 123, encoding.little)...)
				seq := decode(t, 1, payload)
				wantRefs := []BinaryArrayReference{{Offset: 1, Length: 1}, {Offset: 2, Length: 1}, {Offset: 3, Length: 1}}
				if len(seq.Objects) != 4 {
					t.Fatalf("object count = %d, want 4", len(seq.Objects))
				}
				for i, want := range wantRefs {
					if got := seq.Objects[i].Value; got != want {
						t.Errorf("object %d reference = %#v, want %+v", i, got, want)
					}
				}
				if seq.Objects[3].Value != int64(123) {
					t.Errorf("terminal object = %#v, want integer 123", seq.Objects[3].Value)
				}
			})

			t.Run("self-reference", func(t *testing.T) {
				payload := bosObject(9, 1, 0, encoding.little)
				seq := decode(t, 1, payload)
				if len(seq.Objects) != 1 || seq.Objects[0].Value != (BinaryArrayReference{Offset: 0, Length: 1}) {
					t.Fatalf("self-reference graph = %#v", seq.Objects)
				}
			})

			t.Run("mutual-cycle", func(t *testing.T) {
				payload := bosObject(9, 1, 8, encoding.little)
				payload = append(payload, bosObject(9, 1, 0, encoding.little)...)
				seq := decode(t, 1, payload)
				if len(seq.Objects) != 2 || seq.Objects[0].Value != (BinaryArrayReference{Offset: 1, Length: 1}) ||
					seq.Objects[1].Value != (BinaryArrayReference{Offset: 0, Length: 1}) {
					t.Fatalf("mutual-cycle graph = %#v", seq.Objects)
				}
			})

			t.Run("invalid-subsidiary-reference", func(t *testing.T) {
				payload := bosObject(1, 0, 7, encoding.little)
				payload = append(payload, bosObject(9, 1, 24, encoding.little)...)
				payload = append(payload, bosObject(1, 0, 9, encoding.little)...)
				assertBadSubsidiaryReference(t, payload)
			})
		})
	}
}

func TestLexBOSArrayReferenceBoundariesAcrossEncodings(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{name: "big-endian", tokenType: 128},
		{name: "little-endian", tokenType: 129, little: true},
		{name: "big-endian-native-real", tokenType: 130},
		{name: "little-endian-native-real", tokenType: 131, little: true},
	}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			header := func(topCount uint16, totalSize uint32) []byte {
				out := []byte{encoding.tokenType, 0, 0, 0, 0, 0, 0, 0}
				if encoding.little {
					binary.LittleEndian.PutUint16(out[2:4], topCount)
					binary.LittleEndian.PutUint32(out[4:8], totalSize)
				} else {
					binary.BigEndian.PutUint16(out[2:4], topCount)
					binary.BigEndian.PutUint32(out[4:8], totalSize)
				}
				return out
			}
			assertDecodeError := func(t *testing.T, topCount uint16, payload []byte, want string) {
				t.Helper()
				source := append(header(topCount, uint32(8+len(payload))), payload...)
				lexer := New(source)
				_, err := lexer.Next()
				var lexErr *LexError
				if !errors.As(err, &lexErr) || !strings.Contains(lexErr.Message, want) {
					t.Fatalf("Next() error = %v, want %q", err, want)
				}
				if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
					t.Errorf("error position = %+v, want BOS introducer", lexErr.Position)
				}
				if lexer.off != 8 || lexer.position() != (Position{Offset: 8, Line: 1, Column: 9}) {
					t.Errorf("lexer position after error = %+v (offset %d), want offset 8 / 1:9", lexer.position(), lexer.off)
				}
			}

			t.Run("reference-ends-exactly-at-record-region-end", func(t *testing.T) {
				payload := bosObject(9, 2, 8, encoding.little)
				payload = append(payload, bosObject(1, 0, 11, encoding.little)...)
				payload = append(payload, bosObject(1, 0, 22, encoding.little)...)
				tokens, err := New(append(header(1, 32), payload...)).All()
				if err != nil {
					t.Fatalf("decode exact-end array reference: %v", err)
				}
				seq := tokens[0].Value.(*BinaryObjectSequenceData)
				if len(seq.Objects) != 3 || seq.Objects[0].Value != (BinaryArrayReference{Offset: 1, Length: 2}) {
					t.Fatalf("decoded objects = %#v, want array reference [1,3)", seq.Objects)
				}
				if seq.Objects[1].Value != int64(11) || seq.Objects[2].Value != int64(22) {
					t.Errorf("target records = %#v, want integers 11 and 22", seq.Objects[1:])
				}
			})

			t.Run("two-references-share-final-record", func(t *testing.T) {
				payload := bosObject(9, 1, 16, encoding.little)
				payload = append(payload, bosObject(9, 1, 16, encoding.little)...)
				payload = append(payload, bosObject(1, 0, 33, encoding.little)...)
				tokens, err := New(append(header(2, 32), payload...)).All()
				if err != nil {
					t.Fatalf("decode shared array target: %v", err)
				}
				seq := tokens[0].Value.(*BinaryObjectSequenceData)
				want := BinaryArrayReference{Offset: 2, Length: 1}
				if len(seq.Objects) != 3 || seq.Objects[0].Value != want || seq.Objects[1].Value != want {
					t.Fatalf("shared references = %#v, want both %+v", seq.Objects, want)
				}
				if seq.Objects[2].Value != int64(33) {
					t.Errorf("shared target = %#v, want integer 33", seq.Objects[2].Value)
				}
			})

			t.Run("unaligned-reference-offset", func(t *testing.T) {
				payload := bosObject(9, 1, 9, encoding.little)
				payload = append(payload, bosObject(1, 0, 0, encoding.little)...)
				assertDecodeError(t, 1, payload, "array offset is not 8-byte aligned")
			})

			t.Run("aligned-reference-extends-past-record-region", func(t *testing.T) {
				payload := bosObject(9, 1, 16, encoding.little)
				payload = append(payload, bosObject(1, 0, 0, encoding.little)...)
				assertDecodeError(t, 1, payload, "array range is outside sequence bounds")
			})
		})
	}
}

func TestLexBOSSharedStringPayloadAndEmptyStringOffsets(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{name: "big-endian", tokenType: 128},
		{name: "little-endian", tokenType: 129, little: true},
		{name: "big-endian-native-real", tokenType: 130},
		{name: "little-endian-native-real", tokenType: 131, little: true},
	}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			header := func(topCount uint16, payloadSize int) []byte {
				out := []byte{encoding.tokenType, 0, 0, 0, 0, 0, 0, 0}
				if encoding.little {
					binary.LittleEndian.PutUint16(out[2:4], topCount)
					binary.LittleEndian.PutUint32(out[4:8], uint32(8+payloadSize))
				} else {
					binary.BigEndian.PutUint16(out[2:4], topCount)
					binary.BigEndian.PutUint32(out[4:8], uint32(8+payloadSize))
				}
				return out
			}
			decodeError := func(t *testing.T, topCount uint16, payload []byte, want string) {
				t.Helper()
				lexer := New(append(header(topCount, len(payload)), payload...))
				_, err := lexer.Next()
				var lexErr *LexError
				if !errors.As(err, &lexErr) || !strings.Contains(lexErr.Message, want) {
					t.Fatalf("Next() error = %v, want %q", err, want)
				}
				if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
					t.Errorf("error position = %+v, want BOS introducer", lexErr.Position)
				}
				if lexer.off != 8 || lexer.position() != (Position{Offset: 8, Line: 1, Column: 9}) {
					t.Errorf("lexer position after decode error = %+v (offset %d), want offset 8 / 1:9", lexer.position(), lexer.off)
				}
			}

			t.Run("two-strings-share-exact-payload-range", func(t *testing.T) {
				payload := bosObject(5, 3, 16, encoding.little)
				payload = append(payload, bosObject(5, 3, 16, encoding.little)...)
				payload = append(payload, 's', 'h', 'r')
				tokens, err := New(append(header(2, len(payload)), payload...)).All()
				if err != nil {
					t.Fatalf("decode shared string payload: %v", err)
				}
				seq := tokens[0].Value.(*BinaryObjectSequenceData)
				if len(seq.Objects) != 2 || seq.Objects[0].Value != "shr" || seq.Objects[1].Value != "shr" {
					t.Fatalf("shared strings = %#v, want two String(\"shr\") values", seq.Objects)
				}
				if tokens[0].End.Offset != 27 || tokens[1].Kind != EOF {
					t.Errorf("BOS end/next token = %+v / %v, want end offset 27 then EOF", tokens[0].End, tokens[1].Kind)
				}
			})

			t.Run("empty-string-ignores-maximal-offset", func(t *testing.T) {
				payload := bosObject(5, 0, ^uint32(0), encoding.little)
				payload = append(payload, bosObject(5, 1, 16, encoding.little)...)
				payload = append(payload, 'z')
				tokens, err := New(append(header(2, len(payload)), payload...)).All()
				if err != nil {
					t.Fatalf("decode empty and non-empty strings: %v", err)
				}
				seq := tokens[0].Value.(*BinaryObjectSequenceData)
				if len(seq.Objects) != 2 || seq.Objects[0].Value != "" || seq.Objects[1].Value != "z" {
					t.Fatalf("empty/non-empty strings = %#v, want empty string and String(\"z\")", seq.Objects)
				}
			})

			t.Run("malformed-non-empty-offset-still-rejected-next-to-empty", func(t *testing.T) {
				payload := bosObject(5, 0, ^uint32(0), encoding.little)
				payload = append(payload, bosObject(5, 1, 17, encoding.little)...)
				payload = append(payload, 'z')
				decodeError(t, 2, payload, "string offset is outside sequence bounds")
			})
		})
	}
}

func TestLexBOSObjectRecordAndStringDataBoundaries(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{name: "big-endian", tokenType: 128},
		{name: "little-endian", tokenType: 129, little: true},
		{name: "big-endian-native-real", tokenType: 130},
		{name: "little-endian-native-real", tokenType: 131, little: true},
	}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			extendedHeader := func(totalSize uint32) []byte {
				header := []byte{encoding.tokenType, 0, 0, 1, 0, 0, 0, 0}
				binary.BigEndian.PutUint16(header[2:4], 1)
				if encoding.little {
					binary.LittleEndian.PutUint16(header[2:4], 1)
					binary.LittleEndian.PutUint32(header[4:8], totalSize)
				} else {
					binary.BigEndian.PutUint32(header[4:8], totalSize)
				}
				return header
			}
			decodeError := func(t *testing.T, payload []byte, totalSize uint32, wantMessage string) {
				t.Helper()
				source := append(extendedHeader(totalSize), payload...)
				lexer := New(source)
				_, err := lexer.Next()
				var lexErr *LexError
				if !errors.As(err, &lexErr) || !strings.Contains(lexErr.Message, wantMessage) {
					t.Fatalf("Next() error = %v, want %q", err, wantMessage)
				}
				if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
					t.Errorf("error position = %+v, want BOS introducer", lexErr.Position)
				}
				if lexer.off != 8 || lexer.position() != (Position{Offset: 8, Line: 1, Column: 9}) {
					t.Errorf("lexer position after decode error = %+v (offset %d), want offset 8 / 1:9", lexer.position(), lexer.off)
				}
			}

			t.Run("string-starts-at-record-boundary", func(t *testing.T) {
				record := bosObject(5, 1, 8, encoding.little)
				payload := append(record, 'x')
				tokens, err := New(append(extendedHeader(17), payload...)).All()
				if err != nil {
					t.Fatalf("decode string at exact record boundary: %v", err)
				}
				if len(tokens) != 2 || tokens[0].Kind != BinaryObjectSequence || tokens[1].Kind != EOF {
					t.Fatalf("tokens = %#v, want BOS and EOF", tokens)
				}
				seq, ok := tokens[0].Value.(*BinaryObjectSequenceData)
				if !ok || len(seq.Objects) != 1 || seq.Objects[0].Value != "x" {
					t.Errorf("decoded sequence = %#v, want one String(\"x\")", tokens[0].Value)
				}
				if tokens[0].End != (Position{Offset: 17, Line: 1, Column: 18}) || tokens[1].Start != tokens[0].End {
					t.Errorf("BOS/EOF boundary = %+v / %+v, want offset 17", tokens[0].End, tokens[1].Start)
				}
			})

			t.Run("string-overlaps-partial-record-region", func(t *testing.T) {
				record := bosObject(5, 1, 4, encoding.little)
				decodeError(t, record, 16, "object-record region overlaps string or name data")
			})

			t.Run("string-offset-at-payload-end", func(t *testing.T) {
				record := bosObject(5, 1, 8, encoding.little)
				decodeError(t, record, 16, "string offset is outside sequence bounds")
			})

			t.Run("string-offset-beyond-payload", func(t *testing.T) {
				record := bosObject(5, 1, 9, encoding.little)
				decodeError(t, record, 16, "string offset is outside sequence bounds")
			})
		})
	}
}

func TestLexBOSExtendedTotalLengthPayloadBoundaries(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{name: "big-endian", tokenType: 128},
		{name: "little-endian", tokenType: 129, little: true},
		{name: "big-endian-native-real", tokenType: 130},
		{name: "little-endian-native-real", tokenType: 131, little: true},
	}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			putU16 := func(dst []byte, value uint16) {
				if encoding.little {
					binary.LittleEndian.PutUint16(dst, value)
				} else {
					binary.BigEndian.PutUint16(dst, value)
				}
			}
			putU32 := func(dst []byte, value uint32) {
				if encoding.little {
					binary.LittleEndian.PutUint32(dst, value)
				} else {
					binary.BigEndian.PutUint32(dst, value)
				}
			}
			extendedHeader := func(totalSize uint32) []byte {
				header := []byte{encoding.tokenType, 0, 0, 1, 0, 0, 0, 0}
				putU16(header[2:4], 1)
				putU32(header[4:8], totalSize)
				return header
			}

			t.Run("header-only-size-eight", func(t *testing.T) {
				source := append(extendedHeader(8), []byte("tail")...)
				lexer := New(source)
				_, err := lexer.Next()
				var lexErr *LexError
				if !errors.As(err, &lexErr) || !strings.Contains(lexErr.Message, "top-level object count exceeds sequence bounds") {
					t.Fatalf("Next() error = %v, want top-level object count bounds error", err)
				}
				if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
					t.Errorf("error position = %+v, want BOS introducer", lexErr.Position)
				}
				token, err := lexer.Next()
				if err != nil || token.Kind != Name || token.Text != "tail" {
					t.Fatalf("recovery Next() = %#v, %v; want Name(tail)", token, err)
				}
				if token.Start != (Position{Offset: 8, Line: 1, Column: 9}) || token.End != (Position{Offset: 12, Line: 1, Column: 13}) {
					t.Errorf("recovery span = %+v..%+v, want 8..12 at 1:9..1:13", token.Start, token.End)
				}
				eof, err := lexer.Next()
				if err != nil || eof.Kind != EOF {
					t.Fatalf("EOF = %#v, %v", eof, err)
				}
			})

			t.Run("exact-input-size-sixteen", func(t *testing.T) {
				source := append(extendedHeader(16), bosObject(1, 0, 42, encoding.little)...)
				tokens, err := New(source).All()
				if err != nil {
					t.Fatalf("decode exact-size BOS: %v", err)
				}
				if len(tokens) != 2 || tokens[0].Kind != BinaryObjectSequence || tokens[1].Kind != EOF {
					t.Fatalf("tokens = %#v, want BOS and EOF", tokens)
				}
				if tokens[0].Start != (Position{Offset: 0, Line: 1, Column: 1}) ||
					tokens[0].End != (Position{Offset: 16, Line: 1, Column: 17}) {
					t.Errorf("BOS span = %+v..%+v, want 0..16 at 1:1..1:17", tokens[0].Start, tokens[0].End)
				}
				seq, ok := tokens[0].Value.(*BinaryObjectSequenceData)
				if !ok || seq.TotalSize != 16 || seq.TopLevelCount != 1 || len(seq.Objects) != 1 || seq.Objects[0].Value != int64(42) {
					t.Errorf("decoded sequence = %#v, want one Integer(42), total size 16", tokens[0].Value)
				}
				if tokens[1].Start != tokens[0].End || tokens[1].End != tokens[0].End {
					t.Errorf("EOF span = %+v..%+v, want stable end %+v", tokens[1].Start, tokens[1].End, tokens[0].End)
				}
			})

			t.Run("declared-size-exceeds-input-by-one", func(t *testing.T) {
				source := append(extendedHeader(17), []byte("tail")...)
				lexer := New(source)
				_, err := lexer.Next()
				var lexErr *LexError
				if !errors.As(err, &lexErr) || !strings.Contains(lexErr.Message, "extended sequence length exceeds input size") {
					t.Fatalf("Next() error = %v, want extended sequence length exceeds input size", err)
				}
				if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
					t.Errorf("error position = %+v, want BOS introducer", lexErr.Position)
				}
				token, err := lexer.Next()
				if err != nil || token.Kind != Name || token.Text != "tail" {
					t.Fatalf("recovery Next() = %#v, %v; want Name(tail)", token, err)
				}
				if token.Start != (Position{Offset: 8, Line: 1, Column: 9}) || token.End != (Position{Offset: 12, Line: 1, Column: 13}) {
					t.Errorf("recovery span = %+v..%+v, want 8..12 at 1:9..1:13", token.Start, token.End)
				}
				eof, err := lexer.Next()
				if err != nil || eof.Kind != EOF {
					t.Fatalf("EOF = %#v, %v", eof, err)
				}
			})
		})
	}
}

func TestLexBOSExtendedLengthIntegerBoundariesRecover(t *testing.T) {
	tests := []struct {
		name      string
		tokenType byte
		totalSize uint32
		wantError string
	}{
		{name: "big-endian-zero", tokenType: 128, totalSize: 0, wantError: "sequence length is smaller than its header"},
		{name: "little-endian-seven", tokenType: 129, totalSize: 7, wantError: "sequence length is smaller than its header"},
		{name: "big-endian-high-bit", tokenType: 128, totalSize: 0x80000000, wantError: "extended sequence length exceeds input size"},
		{name: "little-endian-high-bit", tokenType: 129, totalSize: 0x80000000, wantError: "extended sequence length exceeds input size"},
		{name: "big-endian-uint32-max", tokenType: 130, totalSize: ^uint32(0), wantError: "extended sequence length exceeds input size"},
		{name: "little-endian-uint32-max", tokenType: 131, totalSize: ^uint32(0), wantError: "extended sequence length exceeds input size"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			length := make([]byte, 4)
			if tt.tokenType == 129 || tt.tokenType == 131 {
				binary.LittleEndian.PutUint32(length, tt.totalSize)
			} else {
				binary.BigEndian.PutUint32(length, tt.totalSize)
			}
			source := []byte{tt.tokenType, 0, 0, 1}
			source = append(source, length...)
			source = append(source, []byte("tail")...)
			lexer := New(source)

			_, err := lexer.Next()
			var lexErr *LexError
			if !errors.As(err, &lexErr) {
				t.Fatalf("first Next() error = %T (%v), want *LexError", err, err)
			}
			if !strings.Contains(lexErr.Message, tt.wantError) {
				t.Errorf("error message = %q, want substring %q", lexErr.Message, tt.wantError)
			}
			if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
				t.Errorf("error position = %+v, want BOS introducer", lexErr.Position)
			}

			token, err := lexer.Next()
			if err != nil {
				t.Fatalf("Next() after extended-length error: %v", err)
			}
			if token.Kind != Name || token.Text != "tail" || token.Value != "tail" {
				t.Fatalf("recovery token = %#v, want Name(\"tail\")", token)
			}
			if token.Start != (Position{Offset: 8, Line: 1, Column: 9}) ||
				token.End != (Position{Offset: 12, Line: 1, Column: 13}) {
				t.Errorf("recovery token positions = %+v..%+v, want offset 8..12 at 1:9..1:13", token.Start, token.End)
			}

			eof, err := lexer.Next()
			if err != nil || eof.Kind != EOF {
				t.Fatalf("Next() after recovery token = %#v, error = %v; want EOF", eof, err)
			}
			repeated, err := lexer.Next()
			if err != nil || repeated.Kind != EOF || repeated.Start != eof.Start || repeated.End != eof.End {
				t.Errorf("repeated EOF = %#v, error = %v; want stable EOF at %+v", repeated, err, eof.Start)
			}
			allLexer := New(source)
			if tokens, allErr := allLexer.All(); tokens != nil || !errors.As(allErr, &lexErr) {
				t.Fatalf("initial All() = %#v, %v; want extended-length error", tokens, allErr)
			}
			recovered, allErr := allLexer.All()
			if allErr != nil || len(recovered) != 2 {
				t.Fatalf("recovered All() = %#v, %v; want tail and EOF", recovered, allErr)
			}
			if recovered[0].Kind != Name || recovered[0].Value != "tail" ||
				recovered[0].Start != (Position{Offset: 8, Line: 1, Column: 9}) ||
				recovered[0].End != (Position{Offset: 12, Line: 1, Column: 13}) ||
				recovered[1].Kind != EOF || recovered[1].Start != eof.Start {
				t.Errorf("recovered All() = %#v; want tail with exact span and stable EOF", recovered)
			}
		})
	}
}

func TestLexBOSExtendedHeaderCRLFSplitBoundaryRecovery(t *testing.T) {
	tests := []struct {
		name      string
		tokenType byte
	}{
		{name: "big-endian", tokenType: 128},
		{name: "little-endian", tokenType: 129},
		{name: "big-endian-native-real", tokenType: 130},
		{name: "little-endian-native-real", tokenType: 131},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// The initial three-byte header ends in CR. The first byte of
			// the extended four-byte length is LF, so the CRLF pair crosses
			// the two staged header reads. The length is oversized in both
			// byte orders and fails after all seven header bytes are read.
			source := []byte{tt.tokenType, 0, 0, '\r', '\n', 0, 0, 1, 't', 'a', 'i', 'l'}
			lexer := New(source)

			_, err := lexer.Next()
			var lexErr *LexError
			if !errors.As(err, &lexErr) {
				t.Fatalf("first Next() error = %T (%v), want *LexError", err, err)
			}
			if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
				t.Errorf("error position = %+v, want BOS introducer", lexErr.Position)
			}
			if !strings.Contains(lexErr.Message, "extended sequence length exceeds input size") {
				t.Errorf("error message = %q, want extended-length bounds error", lexErr.Message)
			}

			token, err := lexer.Next()
			if err != nil {
				t.Fatalf("Next() after extended-header error: %v", err)
			}
			if token.Kind != Name || token.Text != "tail" || token.Value != "tail" {
				t.Fatalf("recovery token = %#v, want Name(\"tail\")", token)
			}
			if token.Start != (Position{Offset: 8, Line: 2, Column: 4}) ||
				token.End != (Position{Offset: 12, Line: 2, Column: 8}) {
				t.Errorf("recovery token positions = %+v..%+v, want offset 8..12 at 2:4..2:8", token.Start, token.End)
			}

			eof, err := lexer.Next()
			if err != nil || eof.Kind != EOF {
				t.Fatalf("Next() after recovery token = %#v, error = %v; want EOF", eof, err)
			}
			repeated, err := lexer.Next()
			if err != nil || repeated.Kind != EOF || repeated.Start != eof.Start || repeated.End != eof.End {
				t.Errorf("repeated EOF = %#v, error = %v; want stable EOF at %+v", repeated, err, eof.Start)
			}
		})
	}
}

func TestLexBOSLateRecordDecodeErrorsRollbackPayload(t *testing.T) {
	tests := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{name: "big-endian", tokenType: 128},
		{name: "little-endian", tokenType: 129, little: true},
		{name: "big-endian-native-real", tokenType: 130},
		{name: "little-endian-native-real", tokenType: 131, little: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Keep the first record valid while embedding CRLF in its integer
			// value. The second record fails validation, after the decoder has
			// already inspected a complete earlier record.
			firstValue := uint32(0x0d0a0000)
			if tt.little {
				firstValue = 0x00000a0d
			}
			payload := append(
				bosObject(1, 0, firstValue, tt.little),
				bosObject(4, 0, 2, tt.little)...,
			)
			source := bosNormal(tt.tokenType, 2, payload, tt.little)
			lexer := New(source)

			_, err := lexer.Next()
			var lexErr *LexError
			if !errors.As(err, &lexErr) {
				t.Fatalf("Next() error = %T (%v), want *LexError", err, err)
			}
			if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
				t.Errorf("error position = %+v, want BOS token start", lexErr.Position)
			}
			if !strings.Contains(lexErr.Message, "invalid boolean fields") {
				t.Errorf("error message = %q, want late second-record boolean validation error", lexErr.Message)
			}

			if lexer.off != 4 {
				t.Errorf("lexer offset after decode error = %d, want payload start offset 4", lexer.off)
			}
			if lexer.line != 1 || lexer.col != 5 {
				t.Errorf("lexer position after decode error = %d:%d, want 1:5", lexer.line, lexer.col)
			}
			if lexer.pendingCR {
				t.Error("pendingCR = true after decode error; payload must remain unconsumed")
			}
			if string(lexer.src[lexer.off:]) != string(payload) {
				t.Errorf("remaining source = %v, want untouched payload %v", lexer.src[lexer.off:], payload)
			}
			allLexer := New(source)
			partial, allErr := allLexer.All()
			var allLexErr *LexError
			if partial != nil || !errors.As(allErr, &allLexErr) {
				t.Fatalf("All() = %#v, %v; want lexical error without partial tokens", partial, allErr)
			}
			if allLexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
				t.Errorf("All() error position = %+v, want BOS token start", allLexErr.Position)
			}
			if allLexer.off != 4 || allLexer.position() != (Position{Offset: 4, Line: 1, Column: 5}) {
				t.Errorf("All() cursor after late-record error = %d / %+v, want payload boundary", allLexer.off, allLexer.position())
			}
			if allLexer.pendingCR || !bytes.Equal(allLexer.src[allLexer.off:], payload) {
				t.Errorf("All() did not preserve untouched payload: offset=%d pendingCR=%v remaining=%v", allLexer.off, allLexer.pendingCR, allLexer.src[allLexer.off:])
			}

		})
	}
	// A successful resolver callback may have an external side effect before
	// a later record invalidates the BOS sequence. The lexer must nevertheless
	// keep the complete object payload unconsumed so callers can recover.
	t.Run("resolver-success-before-late-record-error", func(t *testing.T) {
		const systemNameIndex = uint32(0xfedcba98)
		payload := append(
			bosObject(3, ^uint16(0), systemNameIndex, false),
			bosObject(4, 0, 2, false)...,
		)
		source := bosNormal(128, 2, payload, false)
		resolverCalls := 0
		resolver := SystemNameResolverFunc(func(index uint32) (string, bool) {
			resolverCalls++
			if index != systemNameIndex {
				t.Fatalf("resolver index = %#08x, want %#08x", index, systemNameIndex)
			}
			return "resolved-before-error", true
		})
		l := NewWithSystemNameResolver(source, resolver)

		_, err := l.Next()
		var lexErr *LexError
		if !errors.As(err, &lexErr) {
			t.Fatalf("Next() error = %T (%v), want *LexError", err, err)
		}
		if !strings.Contains(lexErr.Message, "invalid boolean fields") {
			t.Fatalf("error message = %q, want late boolean-record error", lexErr.Message)
		}
		if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
			t.Errorf("error position = %+v, want BOS token start", lexErr.Position)
		}
		if resolverCalls != 1 {
			t.Errorf("resolver calls = %d, want 1 successful callback before later record failure", resolverCalls)
		}
		if l.off != 4 || l.position() != (Position{Offset: 4, Line: 1, Column: 5}) {
			t.Errorf("cursor after late-record error = %d / %+v, want payload boundary 4", l.off, l.position())
		}
		if l.pendingCR {
			t.Error("pendingCR = true after late-record error; payload must remain unconsumed")
		}
		if !bytes.Equal(l.src[l.off:], payload) {
			t.Errorf("remaining source = %v, want untouched payload %v", l.src[l.off:], payload)
		}

		allCalls := 0
		allResolver := SystemNameResolverFunc(func(index uint32) (string, bool) {
			allCalls++
			if index != systemNameIndex {
				t.Fatalf("All() resolver index = %#08x, want %#08x", index, systemNameIndex)
			}
			return "resolved-before-error", true
		})
		allLexer := NewWithSystemNameResolver(source, allResolver)
		partial, allErr := allLexer.All()
		var allLexErr *LexError
		if partial != nil || !errors.As(allErr, &allLexErr) {
			t.Fatalf("All() = %#v, %v; want late-record lexical error", partial, allErr)
		}
		if !strings.Contains(allLexErr.Message, "invalid boolean fields") || allLexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
			t.Errorf("All() error = %#v; want late boolean error at BOS start", allLexErr)
		}
		if allCalls != 1 {
			t.Errorf("All() resolver calls = %d, want 1", allCalls)
		}
		if allLexer.off != 4 || allLexer.position() != (Position{Offset: 4, Line: 1, Column: 5}) || allLexer.pendingCR || !bytes.Equal(allLexer.src[allLexer.off:], payload) {
			t.Errorf("All() rollback state = offset %d position %+v pendingCR=%v remaining=%v; want untouched payload at offset 4", allLexer.off, allLexer.position(), allLexer.pendingCR, allLexer.src[allLexer.off:])
		}
	})

}

func TestLexBOSDecodeErrorsPreservePayloadForRecovery(t *testing.T) {
	tests := []struct {
		name      string
		tokenType byte
		header    []byte
	}{
		{name: "big-endian", tokenType: 128, header: []byte{1, 0, 8}},
		{name: "little-endian", tokenType: 129, header: []byte{1, 8, 0}},
		{name: "big-endian-native-real", tokenType: 130, header: []byte{1, 0, 8}},
		{name: "little-endian-native-real", tokenType: 131, header: []byte{1, 8, 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := append([]byte{tt.tokenType}, tt.header...)
			source = append(source, []byte("tail")...)

			lexer := New(source)
			_, err := lexer.Next()
			var lexErr *LexError
			if !errors.As(err, &lexErr) {
				t.Fatalf("first Next() error = %T (%v), want *LexError", err, err)
			}
			if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
				t.Errorf("error position = %+v, want BOS token start", lexErr.Position)
			}

			token, err := lexer.Next()
			if err != nil {
				t.Fatalf("Next() after malformed BOS: %v", err)
			}
			if token.Kind != Name || token.Value != "tail" || token.Text != "tail" {
				t.Fatalf("recovery token = %#v, want Name(\"tail\")", token)
			}
			if token.Start != (Position{Offset: 4, Line: 1, Column: 5}) ||
				token.End != (Position{Offset: 8, Line: 1, Column: 9}) {
				t.Errorf("recovery token positions = %+v..%+v, want offset 4..8", token.Start, token.End)
			}

			eof, err := lexer.Next()
			if err != nil || eof.Kind != EOF {
				t.Fatalf("Next() after recovery token = %#v, error = %v; want EOF", eof, err)
			}
			repeated, err := lexer.Next()
			if err != nil || repeated.Kind != EOF || repeated.Start != eof.Start || repeated.End != eof.End {
				t.Errorf("repeated EOF = %#v, error = %v; want stable EOF at %+v", repeated, err, eof.Start)
			}
		})
	}
}

func TestLexBinaryTruncationErrorsPreserveNextPosition(t *testing.T) {
	tests := []struct {
		name     string
		source   []byte
		wantKind Kind
		wantNext Position
		wantEnd  Position
		wantText string
	}{
		{
			name:     "fixed-width-payload-remains-unconsumed-after-truncation",
			source:   []byte{132, '\r', '\n'},
			wantKind: EOF,
			wantNext: Position{Offset: 3, Line: 2, Column: 1},
			wantEnd:  Position{Offset: 3, Line: 2, Column: 1},
		},
		{
			name:     "long-string-length-header-consumed-before-truncated-payload",
			source:   []byte{143, '\r', '\n'},
			wantKind: EOF,
			wantNext: Position{Offset: 3, Line: 2, Column: 1},
			wantEnd:  Position{Offset: 3, Line: 2, Column: 1},
		},
		{
			name:     "short-string-truncated-payload-prefix-remains-unconsumed",
			source:   []byte{142, 3, 'x', '\r'},
			wantKind: Name,
			wantNext: Position{Offset: 2, Line: 1, Column: 3},
			wantEnd:  Position{Offset: 3, Line: 1, Column: 4},
			wantText: "x",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := New(tt.source)
			_, err := lexer.Next()
			var lexErr *LexError
			if !errors.As(err, &lexErr) {
				t.Fatalf("first Next() error = %T (%v), want *LexError", err, err)
			}
			if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
				t.Errorf("error position = %+v, want binary token start", lexErr.Position)
			}
			next, err := lexer.Next()
			if err != nil {
				t.Fatalf("Next() after truncated binary token: %v", err)
			}
			if next.Kind != tt.wantKind || next.Start != tt.wantNext || next.End != tt.wantEnd || (tt.wantText != "" && next.Text != tt.wantText) {
				t.Errorf("recovery token = %#v, want %s %q at %+v", next, tt.wantKind, tt.wantText, tt.wantNext)
			}
			eof := next
			if next.Kind != EOF {
				eof, err = lexer.Next()
				if err != nil || eof.Kind != EOF {
					t.Fatalf("Next() after recovery token = %#v, error = %v; want EOF", eof, err)
				}
			}
			repeated, err := lexer.Next()
			if err != nil || repeated.Kind != EOF || repeated.Start != eof.Start || repeated.End != eof.End {
				t.Errorf("repeated EOF = %#v, error = %v; want stable EOF at %+v", repeated, err, eof.Start)
			}
		})
	}
}

func TestLexBinaryTokenErrorsLeaveDeterministicNextState(t *testing.T) {
	resolver := SystemNameResolverFunc(func(uint32) (string, bool) {
		return "", false
	})
	tests := []struct {
		name     string
		source   []byte
		resolver SystemNameResolver
		offset   int
	}{
		{
			name:   "invalid-boolean-payload",
			source: []byte{141, 2, 't', 'a', 'i', 'l'},
			offset: 2,
		},
		{
			name:     "undefined-system-name",
			source:   []byte{146, 7, 't', 'a', 'i', 'l'},
			resolver: resolver,
			offset:   2,
		},
		{
			name:   "invalid-fixed-point-header",
			source: []byte{137, 48, 't', 'a', 'i', 'l'},
			offset: 2,
		},
		{
			name:   "unsupported-user-name-token",
			source: []byte{147, 't', 'a', 'i', 'l'},
			offset: 1,
		},
		{
			name:   "invalid-homogeneous-array-representation",
			source: []byte{149, 50, 0, 1, 't', 'a', 'i', 'l'},
			offset: 4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := NewWithSystemNameResolver(tt.source, tt.resolver)
			_, err := lexer.Next()
			var lexErr *LexError
			if !errors.As(err, &lexErr) {
				t.Fatalf("first Next() error = %T (%v), want *LexError", err, err)
			}
			if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
				t.Errorf("error position = %+v, want binary token start", lexErr.Position)
			}

			token, err := lexer.Next()
			if err != nil {
				t.Fatalf("second Next() error = %v", err)
			}
			if token.Kind != Name || token.Value != "tail" {
				t.Fatalf("second token = (%s, %#v), want Name %q", token.Kind, token.Value, "tail")
			}
			if token.Start != (Position{Offset: tt.offset, Line: 1, Column: tt.offset + 1}) {
				t.Errorf("recovery token start = %+v, want offset %d", token.Start, tt.offset)
			}
			if token.End.Offset != len(tt.source) {
				t.Errorf("recovery token end offset = %d, want %d", token.End.Offset, len(tt.source))
			}
		})
	}
}

// TestDecodeBinaryObjectSequenceFixedPointScaleMatrix covers every assigned
// non-zero BOS fixed-point scale, both byte orders, and all real-format token
// variants. Signed boundary mantissas ensure sign extension is preserved
// before applying the binary scale.
func TestDecodeBinaryObjectSequenceFixedPointScaleMatrix(t *testing.T) {
	formats := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{name: "big-endian", tokenType: 128},
		{name: "little-endian", tokenType: 129, little: true},
		{name: "big-endian-native-real", tokenType: 130},
		{name: "little-endian-native-real", tokenType: 131, little: true},
	}
	mantissas := []int32{int32(-1 << 31), -1, 0, 1, int32(1<<31 - 1)}
	for _, format := range formats {
		t.Run(format.name, func(t *testing.T) {
			for scale := uint16(1); scale <= 31; scale++ {
				for _, mantissa := range mantissas {
					t.Run(fmt.Sprintf("scale-%d/mantissa-%d", scale, mantissa), func(t *testing.T) {
						payload := bosObject(2, scale, uint32(mantissa), format.little)
						seq, err := decodeBinaryObjectSequence(format.tokenType, 1, 12, payload, format.little, nil)
						if err != nil {
							t.Fatalf("decodeBinaryObjectSequence() error = %v", err)
						}
						if len(seq.Objects) != 1 {
							t.Fatalf("object count = %d, want 1", len(seq.Objects))
						}
						got, ok := seq.Objects[0].Value.(float64)
						if !ok {
							t.Fatalf("decoded value type = %T, want float64", seq.Objects[0].Value)
						}
						want := math.Ldexp(float64(mantissa), -int(scale))
						if got != want {
							t.Errorf("decoded fixed-point value = %.17g, want %.17g", got, want)
						}
						if seq.Objects[0].Length != scale {
							t.Errorf("retained scale metadata = %d, want %d", seq.Objects[0].Length, scale)
						}
					})
				}
			}
		})
	}
}

func TestLexUnexpectedClosingDelimiterRecoveryConsumesDelimiter(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "single-greater-than", source: ">tail"},
		{name: "single-right-parenthesis", source: ")tail"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := New([]byte(tt.source))
			_, err := lexer.Next()
			var lexErr *LexError
			if !errors.As(err, &lexErr) {
				t.Fatalf("first Next() error = %T (%v), want *LexError", err, err)
			}
			if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
				t.Errorf("error position = %+v, want offending delimiter at 0:1:1", lexErr.Position)
			}
			if lexer.off != 1 {
				t.Fatalf("offset after delimiter error = %d, want 1 (delimiter consumed)", lexer.off)
			}

			next, err := lexer.Next()
			if err != nil {
				t.Fatalf("Next() after delimiter error: %v", err)
			}
			if next.Kind != Name || next.Value != "tail" || next.Text != "tail" {
				t.Fatalf("recovery token = %#v, want Name(tail)", next)
			}
			if next.Start != (Position{Offset: 1, Line: 1, Column: 2}) ||
				next.End != (Position{Offset: 5, Line: 1, Column: 6}) {
				t.Errorf("recovery token positions = %+v..%+v, want 1:1:2..5:1:6", next.Start, next.End)
			}

			eof, err := lexer.Next()
			if err != nil || eof.Kind != EOF {
				t.Fatalf("Next() after recovered token = %#v, error = %v; want EOF", eof, err)
			}
			repeated, err := lexer.Next()
			if err != nil || repeated.Kind != EOF || repeated.Start != eof.Start || repeated.End != eof.End {
				t.Errorf("repeated EOF = %#v, error = %v; want stable EOF at %+v", repeated, err, eof.Start)
			}
		})
	}
}

func TestLexTruncatedOctalStringEscapesReachStableEOF(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{name: "one-octal-digit", source: "(\\1"},
		{name: "two-octal-digits", source: "(\\12"},
		{name: "three-octal-digits", source: "(\\123"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := New([]byte(tt.source))
			_, err := lexer.Next()
			lexErr, ok := err.(*LexError)
			if !ok {
				t.Fatalf("Next() error = %T %v, want *LexError", err, err)
			}
			if lexErr.Message != "unterminated string" {
				t.Errorf("error message = %q, want unterminated string", lexErr.Message)
			}
			if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
				t.Errorf("error position = %+v, want opening parenthesis", lexErr.Position)
			}
			if lexer.off != len(tt.source) {
				t.Fatalf("offset after truncated string = %d, want input length %d", lexer.off, len(tt.source))
			}

			firstEOF, err := lexer.Next()
			if err != nil || firstEOF.Kind != EOF {
				t.Fatalf("Next() after truncated string = %#v, error = %v; want EOF", firstEOF, err)
			}
			wantEOF := Position{Offset: len(tt.source), Line: 1, Column: len(tt.source) + 1}
			if firstEOF.Start != wantEOF || firstEOF.End != wantEOF {
				t.Errorf("EOF position = %+v..%+v, want %+v", firstEOF.Start, firstEOF.End, wantEOF)
			}
			secondEOF, err := lexer.Next()
			if err != nil || secondEOF.Kind != EOF || secondEOF.Start != firstEOF.Start || secondEOF.End != firstEOF.End {
				t.Errorf("repeated EOF = %#v, error = %v; want stable EOF at %+v", secondEOF, err, firstEOF.Start)
			}
		})
	}
}

func TestLexStringEscapesEveryFollowingByte(t *testing.T) {
	for value := 0; value < 256; value++ {
		escaped := byte(value)
		source := []byte{'(', '\\', escaped, ')'}
		want := []byte{escaped}
		switch escaped {
		case 'n':
			want[0] = '\n'
		case 'r':
			want[0] = '\r'
		case 't':
			want[0] = '\t'
		case 'b':
			want[0] = '\b'
		case 'f':
			want[0] = '\f'
		case '\n', '\r':
			want = nil // Escaped line endings are continuations.
		default:
			if escaped >= '0' && escaped <= '7' {
				want[0] = escaped - '0'
			}
		}

		t.Run(fmt.Sprintf("byte-%02x", value), func(t *testing.T) {
			lexer := New(source)
			token, err := lexer.Next()
			if err != nil {
				t.Fatalf("Next() error = %v", err)
			}
			if token.Kind != String {
				t.Fatalf("token kind = %s, want String", token.Kind)
			}
			if got := []byte(token.Value.(string)); !bytes.Equal(got, want) {
				t.Fatalf("decoded bytes = % x, want % x", got, want)
			}
			if !bytes.Equal([]byte(token.Text), source) {
				t.Fatalf("token text = % x, want exact source % x", []byte(token.Text), source)
			}
			if token.Start != (Position{Offset: 0, Line: 1, Column: 1}) {
				t.Errorf("token start = %+v, want opening parenthesis", token.Start)
			}
			wantEnd := Position{Offset: len(source), Line: 1, Column: len(source) + 1}
			if escaped == '\n' || escaped == '\r' {
				wantEnd = Position{Offset: len(source), Line: 2, Column: 2}
			}
			if token.End != wantEnd {
				t.Errorf("token end = %+v, want %+v", token.End, wantEnd)
			}
		})
	}
}

func TestKindStringCoversDeclaredAndUnknownKinds(t *testing.T) {
	tests := []struct {
		kind Kind
		want string
	}{
		{Illegal, "Illegal"},
		{EOF, "EOF"},
		{Integer, "Integer"},
		{Real, "Real"},
		{Name, "Name"},
		{LiteralName, "LiteralName"},
		{String, "String"},
		{ArrayStart, "["},
		{ArrayEnd, "]"},
		{ProcedureStart, "{"},
		{ProcedureEnd, "}"},
		{DictionaryStart, "<<"},
		{DictionaryEnd, ">>"},
		{ImmediatelyEvaluatedName, "ImmediatelyEvaluatedName"},
		{Boolean, "Boolean"},
		{HomogeneousNumberArray, "HomogeneousNumberArray"},
		{EncodedName, "EncodedName"},
		{BinaryObjectSequence, "BinaryObjectSequence"},
		{Null, "Null"},
		{Mark, "Mark"},
		{Kind(255), "Illegal"},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("kind-%d", tt.kind), func(t *testing.T) {
			if got := tt.kind.String(); got != tt.want {
				t.Errorf("Kind(%d).String() = %q, want %q", tt.kind, got, tt.want)
			}
		})
	}
}

func TestLexerByteClassifiersCoverEveryByte(t *testing.T) {
	whitespace := map[byte]bool{
		0: true, '\t': true, '\n': true, '\f': true, '\r': true, ' ': true,
	}
	delimiters := map[byte]bool{
		'(': true, ')': true, '<': true, '>': true,
		'[': true, ']': true, '{': true, '}': true,
		'/': true, '%': true,
	}
	for value := 0; value < 256; value++ {
		b := byte(value)
		wantWhite := whitespace[b]
		if got := isWhite(b); got != wantWhite {
			t.Errorf("isWhite(0x%02x) = %v, want %v", b, got, wantWhite)
		}
		wantDelimiterOrSpace := wantWhite || delimiters[b]
		if got := isDelimiterOrSpace(b); got != wantDelimiterOrSpace {
			t.Errorf("isDelimiterOrSpace(0x%02x) = %v, want %v", b, got, wantDelimiterOrSpace)
		}
	}
}

func TestAdvanceOpaqueMatchesEverySegmentation(t *testing.T) {
	var check func([]byte)
	check = func(source []byte) {
		want := Position{Offset: len(source), Line: 1, Column: 1}
		for i := 0; i < len(source); {
			switch source[i] {
			case '\r':
				want.Line++
				want.Column = 1
				i++
				if i < len(source) && source[i] == '\n' {
					i++
				}
			case '\n':
				want.Line++
				want.Column = 1
				i++
			default:
				want.Column++
				i++
			}
		}

		whole := New(source)
		whole.advanceOpaque(len(source))
		if got := whole.position(); got != want {
			t.Fatalf("whole advance for %q = %+v, want %+v", source, got, want)
		}

		// Exercise every possible partition of the same byte sequence.
		partitions := 1
		if len(source) > 1 {
			partitions = 1 << (len(source) - 1)
		}
		for mask := 0; mask < partitions; mask++ {
			l := New(source)
			start := 0
			for i := 1; i < len(source); i++ {
				if mask&(1<<(i-1)) != 0 {
					l.advanceOpaque(i - start)
					start = i
				}
			}
			l.advanceOpaque(len(source) - start)
			if got := l.position(); got != want {
				t.Errorf("partition %0*b for %q = %+v, want %+v", max(1, len(source)-1), mask, source, got, want)
			}
		}
	}

	var generate func([]byte, int)
	generate = func(prefix []byte, remaining int) {
		check(prefix)
		if remaining == 0 {
			return
		}
		for _, b := range []byte{'x', '\r', '\n'} {
			next := append(append([]byte(nil), prefix...), b)
			generate(next, remaining-1)
		}
	}
	generate(nil, 5)
}

func TestAdvanceOpaqueBoundsAndNoOpCases(t *testing.T) {
	l := New([]byte("a\r\nb"))
	l.advanceOpaque(0)
	l.advanceOpaque(-3)
	if got, want := l.position(), (Position{Offset: 0, Line: 1, Column: 1}); got != want {
		t.Fatalf("position after no-op advances = %+v, want %+v", got, want)
	}
	l.advanceOpaque(math.MaxInt)
	if got, want := l.position(), (Position{Offset: 4, Line: 2, Column: 2}); got != want {
		t.Fatalf("position after oversized advance = %+v, want %+v", got, want)
	}
	l.advanceOpaque(1)
	if got, want := l.position(), (Position{Offset: 4, Line: 2, Column: 2}); got != want {
		t.Fatalf("position after EOF advance = %+v, want %+v", got, want)
	}
	var nilLexer *Lexer
	nilLexer.advanceOpaque(math.MaxInt)
}

// TestLexBinaryTokensRejectEveryProperPrefix systematically checks every
// truncation boundary of representative complete binary token encodings.
func TestLexBinaryTokensRejectEveryProperPrefix(t *testing.T) {
	fixtures := []struct {
		name   string
		source []byte
	}{
		{name: "int32-big-endian", source: []byte{132, 0, 0, 0, 42}},
		{name: "int16-big-endian", source: []byte{134, 0, 42}},
		{name: "int8", source: []byte{136, 42}},
		{name: "fixed-point-int32", source: []byte{137, 0, 0, 0, 0, 42}},
		{name: "real32-big-endian", source: []byte{138, 0x3f, 0x80, 0, 0}},
		{name: "boolean", source: []byte{141, 1}},
		{name: "short-string", source: []byte{142, 2, 'o', 'k'}},
		{name: "long-string-big-endian", source: []byte{143, 0, 2, 'o', 'k'}},
		{name: "encoded-system-name", source: []byte{145, 7}},
		{name: "homogeneous-int32-array", source: []byte{149, 0, 0, 1, 0, 0, 0, 42}},
		{name: "bos-ordinary", source: bosNormal(128, 1, bosObject(1, 0, 42, false), false)},
		{name: "bos-little-endian", source: bosNormal(129, 1, bosObject(1, 0, 42, true), true)},
		{name: "bos-native-real", source: bosNormal(130, 1, bosObject(1, 0, 42, false), false)},
		{name: "bos-little-native-real", source: bosNormal(131, 1, bosObject(1, 0, 42, true), true)},
	}
	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			if _, err := New(fixture.source).All(); err != nil {
				t.Fatalf("complete fixture rejected: %v; source=%v", err, fixture.source)
			}
			for cut := 1; cut < len(fixture.source); cut++ {
				prefix := append([]byte(nil), fixture.source[:cut]...)
				_, err := New(prefix).All()
				lexErr, ok := err.(*LexError)
				if !ok {
					t.Errorf("prefix length %d/%d error = %T (%v), want *LexError; prefix=%v",
						cut, len(fixture.source), err, err, prefix)
					continue
				}
				if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
					t.Errorf("prefix length %d/%d error position = %+v, want token start",
						cut, len(fixture.source), lexErr.Position)
				}
			}
		})
	}
}

func TestLexBinaryObjectSequenceExtendedHeaderTopLevelCountBoundaries(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	}
	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			for _, count := range []int{1, 255, 256, 65535} {
				t.Run(fmt.Sprintf("count-%d", count), func(t *testing.T) {
					const headerSize = 8
					payload := make([]byte, count*8)
					for i := 0; i < count; i++ {
						copy(payload[i*8:], bosObject(1, 0, uint32(i), encoding.little))
					}
					totalSize := headerSize + len(payload)
					source := []byte{encoding.tokenType, 0, 0, 0, 0, 0, 0, 0}
					if encoding.little {
						binary.LittleEndian.PutUint16(source[2:4], uint16(count))
						binary.LittleEndian.PutUint32(source[4:8], uint32(totalSize))
					} else {
						binary.BigEndian.PutUint16(source[2:4], uint16(count))
						binary.BigEndian.PutUint32(source[4:8], uint32(totalSize))
					}
					source = append(source, payload...)

					tokens, err := New(source).All()
					if err != nil {
						t.Fatalf("decode extended BOS count %d: %v", count, err)
					}
					if len(tokens) != 2 || tokens[0].Kind != BinaryObjectSequence || tokens[1].Kind != EOF {
						t.Fatalf("tokens = %#v, want BOS sequence and EOF", tokens)
					}
					seq, ok := tokens[0].Value.(*BinaryObjectSequenceData)
					if !ok {
						t.Fatalf("token value = %T, want *BinaryObjectSequenceData", tokens[0].Value)
					}
					if seq.TokenType != encoding.tokenType || seq.HeaderSize != headerSize || seq.TopLevelCount != count ||
						len(seq.Objects) != count || seq.TotalSize != totalSize {
						t.Fatalf("metadata: type=%d header=%d top=%d objects=%d total=%d, want %d/%d/%d/%d/%d",
							seq.TokenType, seq.HeaderSize, seq.TopLevelCount, len(seq.Objects), seq.TotalSize,
							encoding.tokenType, headerSize, count, count, totalSize)
					}
					if seq.Objects[0].Value != int64(0) || seq.Objects[count-1].Value != int64(count-1) {
						t.Fatalf("boundary object values = first %#v, last %#v; want 0 and %d",
							seq.Objects[0].Value, seq.Objects[count-1].Value, count-1)
					}
					if tokens[0].End.Offset != totalSize || tokens[1].Start.Offset != totalSize {
						t.Fatalf("token end / EOF offset = %d / %d, want %d",
							tokens[0].End.Offset, tokens[1].Start.Offset, totalSize)
					}
				})
			}
		})
	}
}

func TestLexBOSArrayReferenceExhaustiveSmallRangeMatrix(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{name: "big-endian", tokenType: 128},
		{name: "little-endian", tokenType: 129, little: true},
		{name: "big-endian-native-real", tokenType: 130},
		{name: "little-endian-native-real", tokenType: 131, little: true},
	}

	const recordCount = 5
	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			for start := 0; start <= recordCount+2; start++ {
				for length := 0; length <= recordCount+2; length++ {
					name := fmt.Sprintf("start-%d-length-%d", start, length)
					t.Run(name, func(t *testing.T) {
						payload := bosObject(9, uint16(length), uint32(start*8), encoding.little)
						for i := 1; i < recordCount; i++ {
							payload = append(payload, bosObject(1, 0, uint32(i), encoding.little)...)
						}

						tokens, err := New(bosNormal(encoding.tokenType, 1, payload, encoding.little)).All()
						valid := length == 0 || (start <= recordCount && start+length <= recordCount)
						if !valid {
							var lexErr *LexError
							if !errors.As(err, &lexErr) {
								t.Fatalf("decode out-of-range [%d,%d): error = %v, want *LexError", start, start+length, err)
							}
							if !strings.Contains(lexErr.Message, "array range is outside sequence bounds") {
								t.Fatalf("error = %q, want array range bounds error", lexErr.Message)
							}
							if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
								t.Errorf("error position = %+v, want BOS introducer", lexErr.Position)
							}
							return
						}
						if err != nil {
							t.Fatalf("decode valid range [%d,%d): %v", start, start+length, err)
						}
						if len(tokens) != 2 || tokens[0].Kind != BinaryObjectSequence || tokens[1].Kind != EOF {
							t.Fatalf("tokens = %#v, want BOS and EOF", tokens)
						}
						seq := tokens[0].Value.(*BinaryObjectSequenceData)
						want := BinaryArrayReference{}
						if length != 0 {
							want = BinaryArrayReference{Offset: start, Length: length}
						}
						if len(seq.Objects) != recordCount || seq.Objects[0].Value != want {
							t.Fatalf("decoded objects = %#v; first reference want %+v", seq.Objects, want)
						}
					})
				}
			}
		})
	}
}

func TestLexBOSStringAndNamePayloadRangeLayouts(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{name: "big-endian", tokenType: 128},
		{name: "little-endian", tokenType: 129, little: true},
		{name: "big-endian-native-real", tokenType: 130},
		{name: "little-endian-native-real", tokenType: 131, little: true},
	}
	cases := []struct {
		name   string
		first  []byte
		second []byte
		data   string
		want   [2]string
	}{
		{
			name:  "partially-overlapping-ranges",
			first: bosObject(5, 4, 16, false), second: bosObject(5, 3, 18, false),
			data: "abcde", want: [2]string{"abcd", "cde"},
		},
		{
			name:  "adjacent-ranges",
			first: bosObject(5, 2, 16, false), second: bosObject(5, 3, 18, false),
			data: "abcde", want: [2]string{"ab", "cde"},
		},
		{
			name:  "reverse-offset-order",
			first: bosObject(5, 2, 19, false), second: bosObject(5, 3, 16, false),
			data: "abcde", want: [2]string{"de", "abc"},
		},
		{
			name:  "gap-between-ranges",
			first: bosObject(5, 1, 16, false), second: bosObject(5, 1, 20, false),
			data: "aXYZb", want: [2]string{"a", "b"},
		},
		{
			name:  "mixed-name-and-string-ranges",
			first: bosObject(3, 3, 16, false), second: bosObject(5, 2, 19, false),
			data: "foo!!", want: [2]string{"foo", "!!"},
		},
	}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			for _, tc := range cases {
				t.Run(tc.name, func(t *testing.T) {
					first := bosObject(tc.first[0]&0x7f, binary.BigEndian.Uint16(tc.first[2:4]), binary.BigEndian.Uint32(tc.first[4:8]), encoding.little)
					second := bosObject(tc.second[0]&0x7f, binary.BigEndian.Uint16(tc.second[2:4]), binary.BigEndian.Uint32(tc.second[4:8]), encoding.little)
					payload := append(first, second...)
					payload = append(payload, []byte(tc.data)...)
					tokens, err := New(bosNormal(encoding.tokenType, 2, payload, encoding.little)).All()
					if err != nil {
						t.Fatalf("decode payload layout: %v", err)
					}
					if len(tokens) != 2 || tokens[0].Kind != BinaryObjectSequence || tokens[1].Kind != EOF {
						t.Fatalf("tokens = %#v, want BOS and EOF", tokens)
					}
					seq, ok := tokens[0].Value.(*BinaryObjectSequenceData)
					if !ok || len(seq.Objects) != 2 {
						t.Fatalf("decoded sequence = %#v, want two records", tokens[0].Value)
					}
					for i, want := range tc.want {
						if got, ok := seq.Objects[i].Value.(string); !ok || got != want {
							t.Errorf("object %d value = %#v, want %q", i, seq.Objects[i].Value, want)
						}
					}
					if tokens[0].End.Offset != len(payload)+4 {
						t.Errorf("BOS end offset = %d, want %d", tokens[0].End.Offset, len(payload)+4)
					}
				})
			}
		})
	}
}

func TestLexBOSExtremeStringAndNameLengthBoundaries(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{name: "big-endian", tokenType: 128},
		{name: "little-endian", tokenType: 129, little: true},
		{name: "big-endian-native-real", tokenType: 130},
		{name: "little-endian-native-real", tokenType: 131, little: true},
	}
	lengths := []struct {
		name   string
		kind   byte
		length uint16
	}{
		{name: "maximum-string-uint16", kind: 5, length: ^uint16(0)},
		{name: "maximum-positive-name-int16", kind: 3, length: 0x7fff},
	}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			makeSource := func(kind byte, length uint16, dataLength int) []byte {
				payload := bosObject(kind, length, 8, encoding.little)
				payload = append(payload, bytes.Repeat([]byte{'q'}, dataLength)...)
				header := []byte{encoding.tokenType, 0, 0, 1, 0, 0, 0, 0}
				if encoding.little {
					binary.LittleEndian.PutUint16(header[2:4], 1)
					binary.LittleEndian.PutUint32(header[4:8], uint32(8+len(payload)))
				} else {
					binary.BigEndian.PutUint16(header[2:4], 1)
					binary.BigEndian.PutUint32(header[4:8], uint32(8+len(payload)))
				}
				return append(header, payload...)
			}

			for _, tc := range lengths {
				t.Run(tc.name, func(t *testing.T) {
					source := makeSource(tc.kind, tc.length, int(tc.length))
					tokens, err := New(source).All()
					if err != nil {
						t.Fatalf("decode exact-fit maximum payload: %v", err)
					}
					if len(tokens) != 2 || tokens[0].Kind != BinaryObjectSequence || tokens[1].Kind != EOF {
						t.Fatalf("tokens = %#v, want BOS and EOF", tokens)
					}
					seq, ok := tokens[0].Value.(*BinaryObjectSequenceData)
					if !ok || len(seq.Objects) != 1 {
						t.Fatalf("decoded sequence = %#v, want one object", tokens[0].Value)
					}
					value, ok := seq.Objects[0].Value.(string)
					if !ok || len(value) != int(tc.length) || value[0] != 'q' || value[len(value)-1] != 'q' {
						t.Fatalf("decoded value type=%T length=%d, want string length %d", seq.Objects[0].Value, len(value), tc.length)
					}
					if tokens[0].End.Offset != len(source) || tokens[1].Start.Offset != len(source) {
						t.Errorf("BOS/EOF boundary = %d/%d, want %d", tokens[0].End.Offset, tokens[1].Start.Offset, len(source))
					}

					truncated := makeSource(tc.kind, tc.length, int(tc.length)-1)
					lexer := New(truncated)
					_, err = lexer.Next()
					var lexErr *LexError
					if !errors.As(err, &lexErr) || !strings.Contains(lexErr.Message, "offset is outside sequence bounds") {
						t.Fatalf("one-byte-truncated payload error = %v, want out-of-bounds *LexError", err)
					}
					if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
						t.Errorf("error position = %+v, want BOS introducer", lexErr.Position)
					}
				})
			}
		})
	}
}

func TestLexBOSSystemNameResolverEmptySuccessAndFailureMatrix(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{name: "big-endian", tokenType: 128},
		{name: "little-endian", tokenType: 129, little: true},
		{name: "big-endian-native-real", tokenType: 130},
		{name: "little-endian-native-real", tokenType: 131, little: true},
	}
	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			for _, objectType := range []byte{3, 6} {
				for _, executable := range []bool{false, true} {
					name := fmt.Sprintf("type-%d/executable-%t", objectType, executable)
					t.Run(name, func(t *testing.T) {
						record := bosObject(objectType, 0xffff, 0xfedcba98, encoding.little)
						if executable {
							record[0] |= 0x80
						}
						source := bosNormal(encoding.tokenType, 1, record, encoding.little)

						t.Run("empty-name-is-success", func(t *testing.T) {
							called := false
							resolver := SystemNameResolverFunc(func(index uint32) (string, bool) {
								called = true
								if index != 0xfedcba98 {
									t.Fatalf("resolver index = %#08x, want %#08x", index, uint32(0xfedcba98))
								}
								return "", true
							})
							tokens, err := NewWithSystemNameResolver(source, resolver).All()
							if err != nil {
								t.Fatalf("empty successful resolution rejected: %v", err)
							}
							if !called {
								t.Fatal("resolver was not called")
							}
							if len(tokens) != 2 || tokens[0].Kind != BinaryObjectSequence || tokens[1].Kind != EOF {
								t.Fatalf("tokens = %#v, want BOS and EOF", tokens)
							}
							seq := tokens[0].Value.(*BinaryObjectSequenceData)
							obj := seq.Objects[0]
							if obj.Value != "" || obj.Type != objectType || obj.Executable != executable {
								t.Errorf("resolved object = %#v, want empty name, type %d, executable %t", obj, objectType, executable)
							}
						})

						t.Run("non-empty-name-with-false-status-is-failure", func(t *testing.T) {
							resolver := SystemNameResolverFunc(func(index uint32) (string, bool) {
								if index != 0xfedcba98 {
									t.Fatalf("resolver index = %#08x, want %#08x", index, uint32(0xfedcba98))
								}
								return "must-not-be-accepted", false
							})
							lexer := NewWithSystemNameResolver(source, resolver)
							_, err := lexer.Next()
							var lexErr *LexError
							if !errors.As(err, &lexErr) || !strings.Contains(lexErr.Message, "undefined system name index") {
								t.Fatalf("unresolved name error = %v, want undefined-system-name *LexError", err)
							}
							if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
								t.Errorf("error position = %+v, want BOS introducer", lexErr.Position)
							}
						})
					})
				}
			}
		})
	}
}

func TestLexBOSRepeatedSystemNameResolutionIsPerObject(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{name: "big-endian", tokenType: 128},
		{name: "little-endian", tokenType: 129, little: true},
		{name: "big-endian-native-real", tokenType: 130},
		{name: "little-endian-native-real", tokenType: 131, little: true},
	}
	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			const index = uint32(0xfedcba98)
			first := bosObject(3, 0xffff, index, encoding.little)
			second := bosObject(6, 0xffff, index, encoding.little)
			payload := append(first, second...)
			bos := bosNormal(encoding.tokenType, 2, payload, encoding.little)
			source := append(append([]byte(nil), bos...), []byte("/after")...)

			calls := 0
			resolver := SystemNameResolverFunc(func(got uint32) (string, bool) {
				calls++
				if got != index {
					t.Errorf("resolver call %d index = %#08x, want %#08x", calls, got, index)
				}
				return fmt.Sprintf("resolved-%d", calls), true
			})
			lexer := NewWithSystemNameResolver(source, resolver)
			bosToken, err := lexer.Next()
			if err != nil {
				t.Fatalf("decode BOS: %v", err)
			}
			if bosToken.Kind != BinaryObjectSequence {
				t.Fatalf("first token kind = %s, want BinaryObjectSequence", bosToken.Kind)
			}
			if calls != 2 {
				t.Fatalf("resolver calls = %d, want one call per system-name object", calls)
			}
			seq, ok := bosToken.Value.(*BinaryObjectSequenceData)
			if !ok || len(seq.Objects) != 2 {
				t.Fatalf("BOS value = %#v, want two objects", bosToken.Value)
			}
			if seq.Objects[0].Value != "resolved-1" || seq.Objects[1].Value != "resolved-2" {
				t.Errorf("resolved object values = %#v, %#v; want per-occurrence results", seq.Objects[0].Value, seq.Objects[1].Value)
			}
			if bosToken.End.Offset != len(bos) {
				t.Fatalf("BOS end offset = %d, want %d", bosToken.End.Offset, len(bos))
			}

			next, err := lexer.Next()
			if err != nil {
				t.Fatalf("scan token after BOS: %v", err)
			}
			if next.Kind != LiteralName || next.Value != "after" {
				t.Fatalf("token after BOS = (%s, %#v), want LiteralName after", next.Kind, next.Value)
			}
			if next.Start.Offset != len(bos) || next.End.Offset != len(source) {
				t.Errorf("following token offsets = [%d,%d), want [%d,%d)", next.Start.Offset, next.End.Offset, len(bos), len(source))
			}
			eof, err := lexer.Next()
			if err != nil || eof.Kind != EOF || eof.Start.Offset != len(source) {
				t.Errorf("EOF = %#v, error = %v; want EOF at %d", eof, err, len(source))
			}
		})
	}
}

func TestLexBOSSystemNameResolverMissStopsLaterResolution(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{name: "big-endian", tokenType: 128},
		{name: "little-endian", tokenType: 129, little: true},
		{name: "big-endian-native-real", tokenType: 130},
		{name: "little-endian-native-real", tokenType: 131, little: true},
	}
	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			const firstIndex = uint32(0x01020304)
			const missingIndex = uint32(0xfedcba98)
			const laterIndex = uint32(0x87654321)
			payload := append(
				bosObject(3, 0xffff, firstIndex, encoding.little),
				bosObject(6, 0xffff, missingIndex, encoding.little)...,
			)
			payload = append(payload, bosObject(3, 0xffff, laterIndex, encoding.little)...)
			source := bosNormal(encoding.tokenType, 3, payload, encoding.little)

			var calls []uint32
			resolver := SystemNameResolverFunc(func(index uint32) (string, bool) {
				calls = append(calls, index)
				if index == firstIndex {
					return "first-resolved", true
				}
				if index == missingIndex {
					return "missing", false
				}
				return "later-must-not-be-called", true
			})
			l := NewWithSystemNameResolver(source, resolver)
			_, err := l.Next()
			var lexErr *LexError
			if !errors.As(err, &lexErr) {
				t.Fatalf("Next() error = %T (%v), want *LexError", err, err)
			}
			if !strings.Contains(lexErr.Message, "object 1 references undefined system name index") ||
				!strings.Contains(lexErr.Message, fmt.Sprintf("index %d", missingIndex)) {
				t.Errorf("error message = %q, want missing index %d in object 1", lexErr.Message, missingIndex)
			}
			if !reflect.DeepEqual(calls, []uint32{firstIndex, missingIndex}) {
				t.Errorf("resolver calls = %#v, want only first and failing indices [%d %d]", calls, firstIndex, missingIndex)
			}
			if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
				t.Errorf("error position = %+v, want BOS token start", lexErr.Position)
			}
			if l.off != 4 || l.position() != (Position{Offset: 4, Line: 1, Column: 5}) {
				t.Errorf("cursor after resolver miss = %d / %+v, want payload boundary 4", l.off, l.position())
			}
			if !bytes.Equal(l.src[l.off:], payload) {
				t.Errorf("remaining payload = %v, want untouched %v", l.src[l.off:], payload)
			}
		})
	}
}

func TestLexBinaryIntegerTruncatedPayloadCursor(t *testing.T) {
	encodings := []struct {
		code byte
		size int
	}{
		{132, 4}, {133, 4},
		{134, 2}, {135, 2},
		{136, 1},
	}

	for _, encoding := range encodings {
		for payloadLength := 0; payloadLength < encoding.size; payloadLength++ {
			t.Run(fmt.Sprintf("token-%d-payload-%d", encoding.code, payloadLength), func(t *testing.T) {
				source := []byte{encoding.code}
				source = append(source, []byte{0x12, 0x34, 0x56, 0x78}[:payloadLength]...)
				l := New(source)
				_, err := l.Next()
				if err == nil {
					t.Fatalf("Next() error = nil, want truncated binary integer")
				}
				wantMessage := fmt.Sprintf("truncated binary token %d: need %d payload bytes", encoding.code, encoding.size)
				if !strings.Contains(err.Error(), wantMessage) {
					t.Fatalf("Next() error = %v, want message containing %q", err, wantMessage)
				}
				lexErr, ok := err.(*LexError)
				if !ok {
					t.Fatalf("Next() error type = %T, want *LexError", err)
				}
				if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
					t.Errorf("error position = %+v, want 0:1:1", lexErr.Position)
				}
				if l.off != 1 {
					t.Errorf("cursor = %d, want 1 after token introducer", l.off)
				}
			})
		}
	}
}

func TestLexBinaryFixedPointTruncatedPayloadCursor(t *testing.T) {
	representations := []struct {
		name string
		code byte
		size int
	}{
		{"big-endian-32", 0, 4},
		{"big-endian-16", 32, 2},
		{"little-endian-32", 128, 4},
		{"little-endian-16", 160, 2},
	}

	t.Run("missing-representation-header", func(t *testing.T) {
		l := New([]byte{137})
		_, err := l.Next()
		if err == nil || !strings.Contains(err.Error(), "truncated binary token 137: need 1 payload bytes") {
			t.Fatalf("Next() error = %v, want missing one-byte representation header", err)
		}
		lexErr, ok := err.(*LexError)
		if !ok || lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
			t.Errorf("error = %#v, want LexError at 0:1:1", err)
		}
		if l.off != 1 {
			t.Errorf("cursor = %d, want 1 after token introducer", l.off)
		}
	})

	for _, representation := range representations {
		for payloadLength := 0; payloadLength < representation.size; payloadLength++ {
			t.Run(fmt.Sprintf("%s-payload-%d", representation.name, payloadLength), func(t *testing.T) {
				source := []byte{137, representation.code}
				source = append(source, []byte{0x12, 0x34, 0x56, 0x78}[:payloadLength]...)
				l := New(source)
				_, err := l.Next()
				if err == nil {
					t.Fatalf("Next() error = nil, want truncated fixed-point payload")
				}
				wantMessage := fmt.Sprintf("truncated binary token 137: need %d payload bytes", representation.size)
				if !strings.Contains(err.Error(), wantMessage) {
					t.Fatalf("Next() error = %v, want message containing %q", err, wantMessage)
				}
				lexErr, ok := err.(*LexError)
				if !ok {
					t.Fatalf("Next() error type = %T, want *LexError", err)
				}
				if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
					t.Errorf("error position = %+v, want 0:1:1", lexErr.Position)
				}
				if l.off != 2 {
					t.Errorf("cursor = %d, want 2 after token and representation header", l.off)
				}
			})
		}
	}

	t.Run("invalid-representation-header", func(t *testing.T) {
		l := New([]byte{137, 48})
		_, err := l.Next()
		if err == nil || !strings.Contains(err.Error(), "invalid fixed-point representation 48") {
			t.Fatalf("Next() error = %v, want invalid representation 48", err)
		}
		if l.off != 2 {
			t.Errorf("cursor = %d, want 2 after invalid representation header", l.off)
		}
	})
}

func TestLexHomogeneousNumberArrayHeaderTruncationCursor(t *testing.T) {
	for headerLength := 0; headerLength < 3; headerLength++ {
		t.Run(fmt.Sprintf("header-%d", headerLength), func(t *testing.T) {
			source := []byte{149, 0, 0, 1}
			source = source[:1+headerLength]
			l := New(source)
			_, err := l.Next()
			if err == nil || !strings.Contains(err.Error(), "truncated binary token 149: need 3 payload bytes") {
				t.Fatalf("Next() error = %v, want truncated three-byte array header", err)
			}
			lexErr, ok := err.(*LexError)
			if !ok || lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
				t.Errorf("error = %#v, want LexError at 0:1:1", err)
			}
			if l.off != 1 {
				t.Errorf("cursor = %d, want 1 after token introducer", l.off)
			}
		})
	}
}

func TestLexHomogeneousNumberArrayPayloadTruncationCursor(t *testing.T) {
	representations := []struct {
		name string
		code byte
		size int
	}{
		{"int32-big", 0, 4},
		{"int16-big", 32, 2},
		{"float32-big", 48, 4},
		{"int32-little", 128, 4},
		{"int16-little", 160, 2},
		{"float32-little", 176, 4},
	}
	for _, representation := range representations {
		for payloadLength := 0; payloadLength < 2*representation.size; payloadLength++ {
			t.Run(fmt.Sprintf("%s-payload-%d", representation.name, payloadLength), func(t *testing.T) {
				countHigh, countLow := byte(0), byte(2)
				if representation.code >= 128 {
					countHigh, countLow = 2, 0
				}
				source := []byte{149, representation.code, countHigh, countLow}
				source = append(source, make([]byte, payloadLength)...)
				l := New(source)
				_, err := l.Next()
				if err == nil || !strings.Contains(err.Error(), "truncated homogeneous number array payload") {
					t.Fatalf("Next() error = %v, want truncated homogeneous array payload", err)
				}
				lexErr, ok := err.(*LexError)
				if !ok || lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
					t.Errorf("error = %#v, want LexError at 0:1:1", err)
				}
				if l.off != 4 {
					t.Errorf("cursor = %d, want 4 after complete three-byte array header", l.off)
				}
			})
		}
	}
}

func TestLexHomogeneousNumberArrayInvalidRepresentationAndEmptyPayload(t *testing.T) {
	t.Run("invalid-representation", func(t *testing.T) {
		l := New([]byte{149, 50, 0, 1})
		_, err := l.Next()
		if err == nil || !strings.Contains(err.Error(), "invalid homogeneous-array representation 50") {
			t.Fatalf("Next() error = %v, want invalid representation 50", err)
		}
		if l.off != 4 {
			t.Errorf("cursor = %d, want 4 after complete array header", l.off)
		}
	})

	t.Run("zero-elements", func(t *testing.T) {
		l := New([]byte{149, 0, 0, 0})
		token, err := l.Next()
		if err != nil {
			t.Fatalf("Next() error = %v, want empty homogeneous array", err)
		}
		if token.Kind != HomogeneousNumberArray {
			t.Errorf("token type = %v, want HomogeneousNumberArray", token.Kind)
		}
		values, ok := token.Value.([]any)
		if !ok || len(values) != 0 {
			t.Errorf("token value = %#v, want empty []any", token.Value)
		}
		if l.off != 4 {
			t.Errorf("cursor = %d, want 4 after empty array header", l.off)
		}
	})
}

func TestLexBinaryObjectSequenceSemanticErrorCursorRecovery(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	}

	for _, encoding := range encodings {
		for _, extended := range []bool{false, true} {
			headerSize := 4
			headerName := "normal"
			if extended {
				headerSize = 8
				headerName = "extended"
			}
			t.Run(encoding.name+"/"+headerName, func(t *testing.T) {
				// The complete header declares one object, but the payload
				// begins with ordinary PostScript text rather than a valid
				// object record. Semantic decoding must not consume it.
				payload := []byte("42 xxxxx")
				var source []byte
				if !extended {
					source = bosNormal(encoding.tokenType, 1, payload, encoding.little)
				} else {
					source = []byte{encoding.tokenType, 0, 0, 1, 0, 0, 0, 16}
					if encoding.little {
						binary.LittleEndian.PutUint16(source[2:4], 1)
						binary.LittleEndian.PutUint32(source[4:8], 16)
					} else {
						binary.BigEndian.PutUint16(source[2:4], 1)
						binary.BigEndian.PutUint32(source[4:8], 16)
					}
					source = append(source, payload...)
				}

				l := New(source)
				_, err := l.Next()
				lexErr, ok := err.(*LexError)
				if !ok {
					t.Fatalf("first Next() error = %T %v, want *LexError", err, err)
				}
				if !strings.Contains(lexErr.Message, "binary object sequence:") ||
					!strings.Contains(lexErr.Message, "undefined type code") {
					t.Fatalf("error message = %q, want BOS semantic decode failure", lexErr.Message)
				}
				if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
					t.Errorf("error position = %+v, want BOS token start", lexErr.Position)
				}
				if l.off != headerSize || l.position() != (Position{Offset: headerSize, Line: 1, Column: headerSize + 1}) {
					t.Fatalf("cursor after semantic error = %d / %+v, want header boundary %d", l.off, l.position(), headerSize)
				}

				number, nextErr := l.Next()
				if nextErr != nil {
					t.Fatalf("Next() after semantic error: %v", nextErr)
				}
				if number.Kind != Integer || number.Value != int64(42) || number.Start.Offset != headerSize {
					t.Fatalf("recovered number = %#v, want integer 42 at offset %d", number, headerSize)
				}
				name, nextErr := l.Next()
				if nextErr != nil {
					t.Fatalf("Next() after recovered number: %v", nextErr)
				}
				if name.Kind != Name || name.Value != "xxxxx" || name.Start.Offset != headerSize+3 {
					t.Fatalf("recovered name = %#v, want name xxxxx at offset %d", name, headerSize+3)
				}
				eof, nextErr := l.Next()
				if nextErr != nil || eof.Kind != EOF || eof.Start.Offset != len(source) {
					t.Fatalf("final Next() = %#v, %v; want EOF at %d", eof, nextErr, len(source))
				}
			})
		}
	}
}

func TestLexBinaryObjectSequenceMaximumOffsetAndLengthGuards(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	}
	cases := []struct {
		name   string
		code   byte
		length uint16
		offset uint32
		want   string
	}{
		{"name-max-positive-length-and-max-offset", 3, 0x7fff, 0xffffffff, "name offset is outside sequence bounds"},
		{"string-max-length-and-max-offset", 5, 0xffff, 0xffffffff, "string offset is outside sequence bounds"},
		{"array-max-length-and-max-aligned-offset", 9, 0xffff, 0xfffffff8, "array range is outside sequence bounds"},
	}
	for _, encoding := range encodings {
		for _, tc := range cases {
			for _, extended := range []bool{false, true} {
				headerSize := 4
				headerName := "normal"
				if extended {
					headerSize = 8
					headerName = "extended"
				}
				t.Run(encoding.name+"/"+tc.name+"/"+headerName, func(t *testing.T) {
					payload := bosObject(tc.code, tc.length, tc.offset, encoding.little)
					totalSize := headerSize + len(payload)
					var source []byte
					if !extended {
						source = bosNormal(encoding.tokenType, 1, payload, encoding.little)
					} else {
						source = []byte{encoding.tokenType, 0, 0, 1, 0, 0, 0, 0}
						if encoding.little {
							binary.LittleEndian.PutUint16(source[2:4], 1)
							binary.LittleEndian.PutUint32(source[4:8], uint32(totalSize))
						} else {
							binary.BigEndian.PutUint16(source[2:4], 1)
							binary.BigEndian.PutUint32(source[4:8], uint32(totalSize))
						}
						source = append(source, payload...)
					}
					l := New(source)
					_, err := l.Next()
					if err == nil || !strings.Contains(err.Error(), tc.want) {
						t.Fatalf("Next() error = %v, want %q", err, tc.want)
					}
					lexErr, ok := err.(*LexError)
					if !ok || lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
						t.Errorf("error = %#v, want LexError at BOS start", err)
					}
					if l.off != headerSize {
						t.Errorf("cursor = %d, want header boundary %d", l.off, headerSize)
					}
				})
			}
		}
	}
}

func TestLexBinaryObjectSequenceCharacterDataExactEndBoundary(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	} {
		for _, code := range []byte{3, 5} {
			t.Run(encoding.name+"/"+map[byte]string{3: "name", 5: "string"}[code], func(t *testing.T) {
				record := bosObject(code, 1, 8, encoding.little)
				payload := append(record, 'z')
				source := bosNormal(encoding.tokenType, 1, payload, encoding.little)
				tokens, err := New(source).All()
				if err != nil {
					t.Fatalf("decode character data ending exactly at payload boundary: %v", err)
				}
				if len(tokens) != 2 || tokens[0].Kind != BinaryObjectSequence {
					t.Fatalf("tokens = %#v, want BOS and EOF", tokens)
				}
				seq, ok := tokens[0].Value.(*BinaryObjectSequenceData)
				if !ok || len(seq.Objects) != 1 || seq.Objects[0].Value != "z" {
					t.Fatalf("decoded sequence = %#v, want one character-data object with value z", tokens[0].Value)
				}
			})
		}
	}
}

func TestLexBinaryObjectSequenceDeclaredSizeTokenBoundaries(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	}
	for _, encoding := range encodings {
		for _, extended := range []bool{false, true} {
			headerSize := 4
			headerName := "normal"
			if extended {
				headerSize = 8
				headerName = "extended"
			}
			t.Run(encoding.name+"/"+headerName, func(t *testing.T) {
				payload := bosObject(1, 0, 73, encoding.little)
				totalSize := headerSize + len(payload)
				var source []byte
				if !extended {
					source = bosNormal(encoding.tokenType, 1, payload, encoding.little)
				} else {
					source = []byte{encoding.tokenType, 0, 0, 1, 0, 0, 0, 0}
					if encoding.little {
						binary.LittleEndian.PutUint16(source[2:4], 1)
						binary.LittleEndian.PutUint32(source[4:8], uint32(totalSize))
					} else {
						binary.BigEndian.PutUint16(source[2:4], 1)
						binary.BigEndian.PutUint32(source[4:8], uint32(totalSize))
					}
					source = append(source, payload...)
				}
				if len(source) != totalSize {
					t.Fatalf("fixture length = %d, declared size = %d", len(source), totalSize)
				}
				source = append(source, 'x')

				l := New(source)
				token, err := l.Next()
				if err != nil {
					t.Fatalf("Next() BOS: %v", err)
				}
				if token.Kind != BinaryObjectSequence {
					t.Fatalf("first token kind = %v, want BinaryObjectSequence", token.Kind)
				}
				seq, ok := token.Value.(*BinaryObjectSequenceData)
				if !ok || seq.TotalSize != totalSize || seq.TopLevelCount != 1 || len(seq.Objects) != 1 {
					t.Fatalf("sequence = %#v, want total size %d and one object", token.Value, totalSize)
				}
				if l.off != totalSize || l.position().Offset != totalSize {
					t.Fatalf("cursor after BOS = %d / %+v, want declared end %d", l.off, l.position(), totalSize)
				}

				next, err := l.Next()
				if err != nil {
					t.Fatalf("Next() trailing token: %v", err)
				}
				if next.Kind != Name || next.Value != "x" || next.Start.Offset != totalSize {
					t.Fatalf("trailing token = %#v, want name x at offset %d", next, totalSize)
				}
				eof, err := l.Next()
				if err != nil || eof.Kind != EOF || eof.Start.Offset != len(source) {
					t.Fatalf("final Next() = %#v, %v; want EOF at %d", eof, err, len(source))
				}
			})
		}
	}
}

func TestLexBinaryObjectSequenceDeclaredSizeTruncatedPayloadCursor(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	} {
		for _, extended := range []bool{false, true} {
			headerSize := 4
			headerName := "normal"
			if extended {
				headerSize = 8
				headerName = "extended"
			}
			t.Run(encoding.name+"/"+headerName, func(t *testing.T) {
				payload := bosObject(1, 0, 73, encoding.little)
				totalSize := headerSize + len(payload)
				var source []byte
				if !extended {
					source = []byte{encoding.tokenType, 1, 0, 0}
					if encoding.little {
						binary.LittleEndian.PutUint16(source[2:4], uint16(totalSize))
					} else {
						binary.BigEndian.PutUint16(source[2:4], uint16(totalSize))
					}
				} else {
					source = []byte{encoding.tokenType, 0, 0, 0, 0, 0, 0, 0}
					if encoding.little {
						binary.LittleEndian.PutUint16(source[2:4], 1)
						binary.LittleEndian.PutUint32(source[4:8], uint32(totalSize))
					} else {
						binary.BigEndian.PutUint16(source[2:4], 1)
						binary.BigEndian.PutUint32(source[4:8], uint32(totalSize))
					}
				}
				source = append(source, payload[:len(payload)-1]...)
				l := New(source)
				_, err := l.Next()
				if err == nil || !strings.Contains(err.Error(), "extended sequence length exceeds input size") {
					t.Fatalf("Next() error = %v, want truncated declared sequence payload", err)
				}
				lexErr, ok := err.(*LexError)
				if !ok || lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
					t.Errorf("error = %#v, want LexError at BOS start", err)
				}
				if l.off != headerSize {
					t.Errorf("cursor after truncation = %d, want complete header boundary %d", l.off, headerSize)
				}
			})
		}
	}
}

func TestLexStandaloneBinaryRealTruncatedPayloadCursor(t *testing.T) {
	encodings := []struct {
		name string
		code byte
	}{
		{"big-endian", 138},
		{"little-endian", 139},
		{"native-endian", 140},
	}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			for payloadLength := 0; payloadLength < 4; payloadLength++ {
				t.Run(fmt.Sprintf("payload-%d-bytes", payloadLength), func(t *testing.T) {
					source := []byte{encoding.code}
					source = append(source, []byte{0x3f, 0x80, 0x00}[:payloadLength]...)
					l := New(source)

					_, err := l.Next()
					if err == nil {
						t.Fatalf("Next() error = nil, want truncated binary Real payload")
					}
					wantMessage := fmt.Sprintf("truncated binary token %d: need 4 payload bytes", encoding.code)
					if !strings.Contains(err.Error(), wantMessage) {
						t.Fatalf("Next() error = %v, want message containing %q", err, wantMessage)
					}
					lexErr, ok := err.(*LexError)
					if !ok {
						t.Fatalf("Next() error type = %T, want *LexError", err)
					}
					if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
						t.Errorf("error position = %+v, want 0:1:1", lexErr.Position)
					}
					if l.off != 1 {
						t.Errorf("cursor after %d-byte truncated payload = %d, want 1 (immediately after introducer)", payloadLength, l.off)
					}
				})
			}
		})
	}
}

func TestLexStandaloneBinaryRealIEEE754Boundaries(t *testing.T) {
	encodings := []struct {
		name string
		code byte
		put  func([]byte, uint32)
	}{
		{"big-endian", 138, func(dst []byte, bits uint32) { binary.BigEndian.PutUint32(dst, bits) }},
		{"little-endian", 139, func(dst []byte, bits uint32) { binary.LittleEndian.PutUint32(dst, bits) }},
		{"native-endian", 140, func(dst []byte, bits uint32) { binary.NativeEndian.PutUint32(dst, bits) }},
	}
	patterns := []struct {
		name  string
		bits  uint32
		check func(float64) bool
	}{
		{"positive-zero", 0x00000000, func(v float64) bool { return v == 0 && !math.Signbit(v) }},
		{"negative-zero", 0x80000000, func(v float64) bool { return v == 0 && math.Signbit(v) }},
		{"positive-infinity", 0x7f800000, func(v float64) bool { return math.IsInf(v, 1) }},
		{"negative-infinity", 0xff800000, func(v float64) bool { return math.IsInf(v, -1) }},
		{"quiet-nan", 0x7fc12345, math.IsNaN},
		{"minimum-positive-subnormal", 0x00000001, func(v float64) bool { return v == float64(math.Float32frombits(0x00000001)) }},
		{"maximum-positive-subnormal", 0x007fffff, func(v float64) bool { return v == float64(math.Float32frombits(0x007fffff)) }},
		{"minimum-positive-normal", 0x00800000, func(v float64) bool { return v == float64(math.Float32frombits(0x00800000)) }},
		{"minimum-negative-subnormal", 0x80000001, func(v float64) bool { return v == float64(math.Float32frombits(0x80000001)) }},
		{"next-after-one", 0x3f800001, func(v float64) bool { return v == float64(math.Float32frombits(0x3f800001)) }},
		{"maximum-finite", 0x7f7fffff, func(v float64) bool { return v == float64(math.Float32frombits(0x7f7fffff)) }},
		{"negative-maximum-finite", 0xff7fffff, func(v float64) bool { return v == float64(math.Float32frombits(0xff7fffff)) }},
	}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			for _, pattern := range patterns {
				t.Run(pattern.name, func(t *testing.T) {
					payload := make([]byte, 4)
					encoding.put(payload, pattern.bits)
					source := append([]byte{encoding.code}, payload...)
					source = append(source, ' ', '4', '2')

					tokens, err := New(source).All()
					if err != nil {
						t.Fatalf("decode standalone Real bits %#08x: %v", pattern.bits, err)
					}
					if len(tokens) != 3 || tokens[0].Kind != Real || tokens[1].Kind != Integer || tokens[2].Kind != EOF {
						t.Fatalf("tokens = %#v, want Real, Integer, EOF", tokens)
					}
					got, ok := tokens[0].Value.(float64)
					if !ok {
						t.Fatalf("Real value = %#v (%T), want float64", tokens[0].Value, tokens[0].Value)
					}
					if !pattern.check(got) {
						t.Errorf("decoded bits %#08x as %.17g (signbit=%t)", pattern.bits, got, math.Signbit(got))
					}
					if tokens[0].Start.Offset != 0 || tokens[0].End.Offset != 5 {
						t.Errorf("Real span = %d..%d, want 0..5", tokens[0].Start.Offset, tokens[0].End.Offset)
					}
					if tokens[1].Value != int64(42) || tokens[1].Start.Offset != 6 {
						t.Errorf("following token = %#v, want integer 42 at offset 6", tokens[1])
					}
				})
			}
		})
	}
}

func TestLexBinaryObjectSequenceRealIEEE754BitPatterns(t *testing.T) {
	encodings := []struct {
		name   string
		typ    byte
		little bool
		native bool
	}{
		{name: "big-endian", typ: 128},
		{name: "little-endian", typ: 129, little: true},
		{name: "big-header-native-real", typ: 130, native: true},
		{name: "little-header-native-real", typ: 131, little: true, native: true},
	}
	patterns := []struct {
		name  string
		bits  uint32
		check func(float64) bool
	}{
		{name: "positive-zero", bits: 0x00000000, check: func(v float64) bool { return v == 0 && !math.Signbit(v) }},
		{name: "negative-zero", bits: 0x80000000, check: func(v float64) bool { return v == 0 && math.Signbit(v) }},
		{name: "positive-infinity", bits: 0x7f800000, check: func(v float64) bool { return math.IsInf(v, 1) }},
		{name: "negative-infinity", bits: 0xff800000, check: func(v float64) bool { return math.IsInf(v, -1) }},
		{name: "quiet-nan", bits: 0x7fc12345, check: math.IsNaN},
		{name: "minimum-positive-subnormal", bits: 0x00000001, check: func(v float64) bool { return v == float64(math.Float32frombits(0x00000001)) }},
		{name: "maximum-positive-subnormal", bits: 0x007fffff, check: func(v float64) bool { return v == float64(math.Float32frombits(0x007fffff)) }},
		{name: "minimum-positive-normal", bits: 0x00800000, check: func(v float64) bool { return v == float64(math.Float32frombits(0x00800000)) }},
		{name: "minimum-negative-subnormal", bits: 0x80000001, check: func(v float64) bool { return v == float64(math.Float32frombits(0x80000001)) }},
		{name: "next-after-one", bits: 0x3f800001, check: func(v float64) bool { return v == float64(math.Float32frombits(0x3f800001)) }},
		{name: "maximum-finite", bits: 0x7f7fffff, check: func(v float64) bool { return v == float64(math.Float32frombits(0x7f7fffff)) }},
		{name: "negative-maximum-finite", bits: 0xff7fffff, check: func(v float64) bool { return v == float64(math.Float32frombits(0xff7fffff)) }},
	}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			for _, pattern := range patterns {
				t.Run(pattern.name, func(t *testing.T) {
					record := bosObject(2, 0, pattern.bits, encoding.little)
					if encoding.native {
						binary.NativeEndian.PutUint32(record[4:8], pattern.bits)
					}
					tokens, err := New(bosNormal(encoding.typ, 1, record, encoding.little)).All()
					if err != nil {
						t.Fatalf("decode binary real bits %#08x: %v", pattern.bits, err)
					}
					if len(tokens) != 2 || tokens[0].Kind != BinaryObjectSequence || tokens[1].Kind != EOF {
						t.Fatalf("tokens = %#v, want binary object sequence and EOF", tokens)
					}
					sequence, ok := tokens[0].Value.(*BinaryObjectSequenceData)
					if !ok || len(sequence.Objects) != 1 {
						t.Fatalf("decoded sequence = %#v, want one object", tokens[0].Value)
					}
					got, ok := sequence.Objects[0].Value.(float64)
					if !ok {
						t.Fatalf("decoded value = %#v (%T), want float64", sequence.Objects[0].Value, sequence.Objects[0].Value)
					}
					if !pattern.check(got) {
						t.Errorf("decoded bits %#08x as %.17g (signbit=%t), unexpected IEEE-754 value", pattern.bits, got, math.Signbit(got))
					}
				})
			}
		})
	}
}

func TestLexHomogeneousNumberArrayRealIEEE754BitPatterns(t *testing.T) {
	representations := []struct {
		name   string
		code   byte
		little bool
		native bool
	}{
		{name: "big-endian", code: 48},
		{name: "little-endian", code: 176, little: true},
		{name: "big-header-native-real", code: 49, native: true},
		{name: "little-header-native-real", code: 177, little: true, native: true},
	}
	patterns := []struct {
		name  string
		bits  uint32
		check func(float64) bool
	}{
		{name: "positive-zero", bits: 0x00000000, check: func(v float64) bool { return v == 0 && !math.Signbit(v) }},
		{name: "negative-zero", bits: 0x80000000, check: func(v float64) bool { return v == 0 && math.Signbit(v) }},
		{name: "positive-infinity", bits: 0x7f800000, check: func(v float64) bool { return math.IsInf(v, 1) }},
		{name: "negative-infinity", bits: 0xff800000, check: func(v float64) bool { return math.IsInf(v, -1) }},
		{name: "quiet-nan", bits: 0x7fc12345, check: math.IsNaN},
		{name: "minimum-positive-subnormal", bits: 0x00000001, check: func(v float64) bool { return v == float64(math.Float32frombits(0x00000001)) }},
		{name: "maximum-positive-subnormal", bits: 0x007fffff, check: func(v float64) bool { return v == float64(math.Float32frombits(0x007fffff)) }},
		{name: "minimum-positive-normal", bits: 0x00800000, check: func(v float64) bool { return v == float64(math.Float32frombits(0x00800000)) }},
		{name: "minimum-negative-subnormal", bits: 0x80000001, check: func(v float64) bool { return v == float64(math.Float32frombits(0x80000001)) }},
		{name: "next-after-one", bits: 0x3f800001, check: func(v float64) bool { return v == float64(math.Float32frombits(0x3f800001)) }},
		{name: "maximum-finite", bits: 0x7f7fffff, check: func(v float64) bool { return v == float64(math.Float32frombits(0x7f7fffff)) }},
		{name: "negative-maximum-finite", bits: 0xff7fffff, check: func(v float64) bool { return v == float64(math.Float32frombits(0xff7fffff)) }},
	}

	for _, representation := range representations {
		t.Run(representation.name, func(t *testing.T) {
			for _, pattern := range patterns {
				t.Run(pattern.name, func(t *testing.T) {
					source := []byte{149, representation.code, 1, 0}
					if !representation.little {
						source[2], source[3] = 0, 1
					}
					payload := make([]byte, 4)
					if representation.native {
						binary.NativeEndian.PutUint32(payload, pattern.bits)
					} else if representation.little {
						binary.LittleEndian.PutUint32(payload, pattern.bits)
					} else {
						binary.BigEndian.PutUint32(payload, pattern.bits)
					}
					source = append(source, payload...)
					source = append(source, ' ', '4', '2')

					tokens, err := New(source).All()
					if err != nil {
						t.Fatalf("decode homogeneous real bits %#08x: %v", pattern.bits, err)
					}
					if len(tokens) != 3 || tokens[0].Kind != HomogeneousNumberArray || tokens[1].Kind != Integer || tokens[2].Kind != EOF {
						t.Fatalf("tokens = %#v, want homogeneous array, integer, EOF", tokens)
					}
					values, ok := tokens[0].Value.([]any)
					if !ok || len(values) != 1 {
						t.Fatalf("homogeneous values = %#v, want one value", tokens[0].Value)
					}
					got, ok := values[0].(float64)
					if !ok {
						t.Fatalf("decoded value = %#v (%T), want float64", values[0], values[0])
					}
					if !pattern.check(got) {
						t.Errorf("decoded bits %#08x as %.17g (signbit=%t), unexpected IEEE-754 value", pattern.bits, got, math.Signbit(got))
					}
					if tokens[1].Value != int64(42) || tokens[1].Start.Offset != len(source)-2 {
						t.Errorf("following token = %#v, want integer 42 at offset %d", tokens[1], len(source)-2)
					}
				})
			}
		})
	}
}

func TestLexHomogeneousNumberArrayCountBoundaries(t *testing.T) {
	t.Run("empty-array-preserves-following-token", func(t *testing.T) {
		source := []byte{149, 0, 0, 0, ' ', '4', '2'}
		tokens, err := New(source).All()
		if err != nil {
			t.Fatalf("decode empty homogeneous array: %v", err)
		}
		if len(tokens) != 3 || tokens[0].Kind != HomogeneousNumberArray || tokens[1].Kind != Integer || tokens[1].Value != int64(42) {
			t.Fatalf("tokens = %#v, want empty array followed by integer 42 and EOF", tokens)
		}
		values, ok := tokens[0].Value.([]any)
		if !ok || values == nil || len(values) != 0 {
			t.Fatalf("empty array value = %#v, want non-nil empty []any", tokens[0].Value)
		}
		if tokens[1].Start.Offset != 5 {
			t.Errorf("following integer offset = %d, want 5", tokens[1].Start.Offset)
		}
	})

	t.Run("maximum-uint16-count", func(t *testing.T) {
		const count = 1<<16 - 1
		source := make([]byte, 4+count*4+3)
		source[0], source[1], source[2], source[3] = 149, 0, 0xff, 0xff
		binary.BigEndian.PutUint32(source[4:8], uint32(1))
		binary.BigEndian.PutUint32(source[4+(count-1)*4:4+count*4], uint32(0xffffffff))
		copy(source[4+count*4:], []byte(" 42"))

		tokens, err := New(source).All()
		if err != nil {
			t.Fatalf("decode maximum uint16 element count: %v", err)
		}
		if len(tokens) != 3 || tokens[0].Kind != HomogeneousNumberArray || tokens[1].Kind != Integer || tokens[1].Value != int64(42) {
			t.Fatalf("tokens = %#v, want array followed by integer 42 and EOF", tokens)
		}
		values, ok := tokens[0].Value.([]any)
		if !ok || len(values) != count {
			t.Fatalf("decoded value type/length = %T/%d, want []any/%d", tokens[0].Value, len(values), count)
		}
		if values[0] != int64(1) || values[count-1] != int64(-1) {
			t.Errorf("boundary values = (%#v, %#v), want (1, -1)", values[0], values[count-1])
		}
		if tokens[1].Start.Offset != 4+count*4+1 {
			t.Errorf("following integer offset = %d, want %d", tokens[1].Start.Offset, 4+count*4+1)
		}
	})
}

func TestLexHomogeneousNumberArraySignedIntegerRepresentationBoundaries(t *testing.T) {
	representations := []struct {
		name   string
		code   byte
		bits   int
		little bool
		scale  int
	}{
		{name: "fixed32-be-scale0", code: 0, bits: 32},
		{name: "fixed32-be-scale31", code: 31, bits: 32, scale: 31},
		{name: "fixed16-be-scale0", code: 32, bits: 16},
		{name: "fixed16-be-scale15", code: 47, bits: 16, scale: 15},
		{name: "fixed32-le-scale0", code: 128, bits: 32, little: true},
		{name: "fixed32-le-scale31", code: 159, bits: 32, little: true, scale: 31},
		{name: "fixed16-le-scale0", code: 160, bits: 16, little: true},
		{name: "fixed16-le-scale15", code: 175, bits: 16, little: true, scale: 15},
	}
	for _, representation := range representations {
		t.Run(representation.name, func(t *testing.T) {
			minimum, maximum := int64(-1<<(representation.bits-1)), int64(1<<(representation.bits-1)-1)
			source := []byte{149, representation.code, 0, 2}
			if representation.little {
				source[2], source[3] = 2, 0
			}
			for _, value := range []int64{minimum, maximum} {
				if representation.bits == 32 {
					buf := make([]byte, 4)
					if representation.little {
						binary.LittleEndian.PutUint32(buf, uint32(int32(value)))
					} else {
						binary.BigEndian.PutUint32(buf, uint32(int32(value)))
					}
					source = append(source, buf...)
				} else {
					buf := make([]byte, 2)
					if representation.little {
						binary.LittleEndian.PutUint16(buf, uint16(int16(value)))
					} else {
						binary.BigEndian.PutUint16(buf, uint16(int16(value)))
					}
					source = append(source, buf...)
				}
			}
			tokens, err := New(source).All()
			if err != nil {
				t.Fatalf("decode signed representation boundaries: %v", err)
			}
			values, ok := tokens[0].Value.([]any)
			if !ok || len(values) != 2 {
				t.Fatalf("values = %#v, want two decoded values", tokens[0].Value)
			}
			for i, raw := range []int64{minimum, maximum} {
				want := math.Ldexp(float64(raw), -representation.scale)
				switch got := values[i].(type) {
				case int64:
					if representation.scale != 0 || got != raw {
						t.Errorf("value %d = %v, want scaled %v", i, got, want)
					}
				case float64:
					if representation.scale == 0 || got != want {
						t.Errorf("value %d = %.17g, want %.17g", i, got, want)
					}
				default:
					t.Errorf("value %d has type %T, want int64 or float64", i, values[i])
				}
			}
		})
	}
}

func TestLexHomogeneousArrayTruncationErrorPositionAndNextRecovery(t *testing.T) {
	tests := []struct {
		name           string
		source         []byte
		wantNextOffset int
	}{
		{
			name:           "truncated-array-header",
			source:         []byte{149, '4', '2'},
			wantNextOffset: 1,
		},
		{
			name:           "no-payload-bytes",
			source:         []byte{149, 0, 0, 1, '4', '2'},
			wantNextOffset: 4,
		},
		{
			name:           "partial-payload-bytes",
			source:         []byte{149, 0, 0, 1, ' ', '4', '2'},
			wantNextOffset: 5,
		},
		{
			name:           "partial-two-byte-elements",
			source:         []byte{149, 32, 0, 2, ' ', '4', '2'},
			wantNextOffset: 5,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := New(tt.source)
			_, err := lexer.Next()
			if err == nil {
				t.Fatal("malformed homogeneous array unexpectedly succeeded")
			}
			lexErr, ok := err.(*LexError)
			if !ok {
				t.Fatalf("error type = %T, want *LexError: %v", err, err)
			}
			if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
				t.Errorf("error position = %+v, want token start", lexErr.Position)
			}

			next, nextErr := lexer.Next()
			if nextErr != nil {
				t.Fatalf("Next after malformed token: %v", nextErr)
			}
			if next.Kind != Integer || next.Value != int64(42) {
				t.Fatalf("Next after malformed token = %#v, want integer 42", next)
			}
			if next.Start.Offset != tt.wantNextOffset {
				t.Errorf("recovery token offset = %d, want %d", next.Start.Offset, tt.wantNextOffset)
			}

			eof, eofErr := lexer.Next()
			if eofErr != nil || eof.Kind != EOF {
				t.Fatalf("Next after recovery token = %#v, %v; want EOF", eof, eofErr)
			}
			repeated, repeatedErr := lexer.Next()
			if repeatedErr != nil || repeated.Kind != EOF || repeated.Start != eof.Start {
				t.Fatalf("repeated EOF = %#v, %v; want stable EOF", repeated, repeatedErr)
			}
		})
	}
}

func TestLexBinaryObjectSequenceTruncationRecovery(t *testing.T) {
	tests := []struct {
		name       string
		source     []byte
		wantOffset int
	}{
		{"big-endian-short-normal-header", []byte{128, '4', '2'}, 1},
		{"little-endian-short-normal-header", []byte{129, '4', '2'}, 1},
		{"big-endian-short-extended-header", []byte{128, 0, 0, 0, '4', '2'}, 4},
		{"little-endian-short-extended-header", []byte{129, 0, 0, 0, '4', '2'}, 4},
		{"big-endian-size-smaller-than-header", []byte{128, 1, 0, 3, '4', '2'}, 4},
		{"little-endian-size-smaller-than-header", []byte{129, 1, 3, 0, '4', '2'}, 4},
		{"big-endian-truncated-payload", []byte{128, 1, 0, 12, '4', '2'}, 4},
		{"little-endian-truncated-payload", []byte{129, 1, 12, 0, '4', '2'}, 4},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := New(tt.source)
			_, err := lexer.Next()
			if err == nil {
				t.Fatal("truncated or invalid binary object sequence unexpectedly succeeded")
			}
			lexErr, ok := err.(*LexError)
			if !ok {
				t.Fatalf("error type = %T, want *LexError: %v", err, err)
			}
			if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
				t.Errorf("error position = %+v, want BOS token start", lexErr.Position)
			}
			if !strings.Contains(lexErr.Message, "binary object sequence:") {
				t.Errorf("error message = %q, want binary object sequence context", lexErr.Message)
			}

			next, nextErr := lexer.Next()
			if nextErr != nil {
				t.Fatalf("Next after BOS error: %v", nextErr)
			}
			if next.Kind != Integer || next.Value != int64(42) {
				t.Fatalf("Next after BOS error = %#v, want integer 42", next)
			}
			if next.Start.Offset != tt.wantOffset {
				t.Errorf("recovery token offset = %d, want %d", next.Start.Offset, tt.wantOffset)
			}
			eof, eofErr := lexer.Next()
			if eofErr != nil || eof.Kind != EOF {
				t.Fatalf("Next after recovery token = %#v, %v; want EOF", eof, eofErr)
			}
		})
	}
}

func TestLexBinaryObjectSequenceMalformedRecordRecoveryAcrossEncodings(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			// The first payload byte ('4') is not a valid BOS object type.
			// Decoder failure must leave the payload untouched so Next can
			// resume at the same byte and scan the ASCII integer "42".
			payload := []byte{'4', '2', ' ', 'x', 'x', 'x', 'x', 'x'}
			source := bosNormal(encoding.tokenType, 1, payload, encoding.little)
			lexer := New(source)

			_, err := lexer.Next()
			if err == nil {
				t.Fatal("malformed BOS object record unexpectedly succeeded")
			}
			lexErr, ok := err.(*LexError)
			if !ok {
				t.Fatalf("error type = %T, want *LexError: %v", err, err)
			}
			if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
				t.Errorf("error position = %+v, want BOS token start", lexErr.Position)
			}
			if !strings.Contains(lexErr.Message, "binary object sequence:") ||
				!strings.Contains(lexErr.Message, "undefined type code 52") {
				t.Errorf("error message = %q, want BOS context and invalid type code", lexErr.Message)
			}

			number, nextErr := lexer.Next()
			if nextErr != nil {
				t.Fatalf("Next after malformed BOS: %v", nextErr)
			}
			if number.Kind != Integer || number.Value != int64(42) || number.Start.Offset != 4 || number.Start.Line != 1 || number.Start.Column != 5 {
				t.Fatalf("recovered token = %#v, want integer 42 at payload offset 4", number)
			}
			name, nameErr := lexer.Next()
			if nameErr != nil {
				t.Fatalf("Next after recovered integer: %v", nameErr)
			}
			if name.Kind != Name || name.Value != "xxxxx" {
				t.Fatalf("following token = %#v, want name xxxxx", name)
			}
			eof, eofErr := lexer.Next()
			if eofErr != nil || eof.Kind != EOF {
				t.Fatalf("final Next = %#v, %v; want EOF", eof, eofErr)
			}
		})
	}
}

func TestLexBinaryObjectSequenceOverlappingCharacterDataBoundaries(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			// The Name references "foo"; the String references the
			// overlapping suffix "oo". The latter range ends exactly at
			// the end of the sequence payload.
			payload := bosObject(3, 3, 16, encoding.little)
			payload = append(payload, bosObject(5, 2, 17, encoding.little)...)
			payload = append(payload, []byte("foo")...)
			tokens, err := New(bosNormal(encoding.tokenType, 2, payload, encoding.little)).All()
			if err != nil {
				t.Fatalf("decode overlapping character data: %v", err)
			}
			if len(tokens) != 2 || tokens[0].Kind != BinaryObjectSequence || tokens[1].Kind != EOF {
				t.Fatalf("tokens = %#v, want BOS followed by EOF", tokens)
			}
			seq, ok := tokens[0].Value.(*BinaryObjectSequenceData)
			if !ok {
				t.Fatalf("BOS value type = %T, want *BinaryObjectSequenceData", tokens[0].Value)
			}
			if len(seq.Objects) != 2 {
				t.Fatalf("object count = %d, want 2", len(seq.Objects))
			}
			if seq.Objects[0].Value != "foo" {
				t.Errorf("Name value = %#v, want foo", seq.Objects[0].Value)
			}
			if seq.Objects[1].Value != "oo" {
				t.Errorf("String value = %#v, want oo", seq.Objects[1].Value)
			}
			if seq.TotalSize != 23 {
				t.Errorf("sequence size = %d, want 23", seq.TotalSize)
			}
		})
	}
}

func TestLexBinaryObjectSequenceSharedArrayReferenceBoundary(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			// Both top-level arrays share the final two subsidiary records.
			// Their [2,4) range ends exactly at the record-region boundary.
			payload := bosObject(9, 2, 16, encoding.little)
			payload = append(payload, bosObject(9, 2, 16, encoding.little)...)
			payload = append(payload, bosObject(1, 0, 11, encoding.little)...)
			payload = append(payload, bosObject(1, 0, 22, encoding.little)...)
			source := append(bosNormal(encoding.tokenType, 2, payload, encoding.little), 'x')

			tokens, err := New(source).All()
			if err != nil {
				t.Fatalf("decode shared array references: %v", err)
			}
			if len(tokens) != 3 || tokens[0].Kind != BinaryObjectSequence || tokens[1].Kind != Name || tokens[1].Value != "x" {
				t.Fatalf("tokens = %#v, want BOS, name x, EOF", tokens)
			}
			seq, ok := tokens[0].Value.(*BinaryObjectSequenceData)
			if !ok {
				t.Fatalf("BOS value type = %T", tokens[0].Value)
			}
			if seq.TopLevelCount != 2 || len(seq.Objects) != 4 || seq.TotalSize != 36 {
				t.Fatalf("sequence metadata = %#v", seq)
			}
			for i := 0; i < 2; i++ {
				ref, ok := seq.Objects[i].Value.(BinaryArrayReference)
				if !ok || ref.Offset != 2 || ref.Length != 2 {
					t.Errorf("array reference %d = %#v, want offset 2 length 2", i, seq.Objects[i].Value)
				}
			}
			if seq.Objects[2].Value != int64(11) || seq.Objects[3].Value != int64(22) {
				t.Errorf("subsidiary values = %#v, want 11 and 22", seq.Objects[2:])
			}
		})
	}
}

func TestLexBinaryObjectSequenceRecursiveOverlappingArrayReferences(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			// The first array references itself and the second top-level array.
			// The second array references itself and the following integer.
			// These ranges overlap at record 1 and must remain descriptors:
			// expanding them recursively would never terminate.
			payload := bosObject(9, 2, 0, encoding.little)
			payload = append(payload, bosObject(9, 2, 8, encoding.little)...)
			payload = append(payload, bosObject(1, 0, 31, encoding.little)...)
			source := append(bosNormal(encoding.tokenType, 2, payload, encoding.little), 'x')

			tokens, err := New(source).All()
			if err != nil {
				t.Fatalf("decode recursive/overlapping array references: %v", err)
			}
			if len(tokens) != 3 || tokens[0].Kind != BinaryObjectSequence ||
				tokens[1].Kind != Name || tokens[1].Value != "x" {
				t.Fatalf("tokens = %#v, want BOS, name x, EOF", tokens)
			}
			seq, ok := tokens[0].Value.(*BinaryObjectSequenceData)
			if !ok {
				t.Fatalf("BOS value type = %T, want *BinaryObjectSequenceData", tokens[0].Value)
			}
			if seq.TopLevelCount != 2 || len(seq.Objects) != 3 || seq.TotalSize != 28 {
				t.Fatalf("sequence metadata = %#v, want top-level 2, 3 records, size 28", seq)
			}
			want := []BinaryArrayReference{{Offset: 0, Length: 2}, {Offset: 1, Length: 2}}
			for i, expected := range want {
				got, ok := seq.Objects[i].Value.(BinaryArrayReference)
				if !ok || got != expected {
					t.Errorf("array reference %d = %#v, want %#v", i, seq.Objects[i].Value, expected)
				}
			}
			if seq.Objects[2].Type != 1 || seq.Objects[2].Value != int64(31) {
				t.Errorf("overlapping subsidiary object = %#v, want integer 31", seq.Objects[2])
			}
		})
	}
}

func TestLexBinaryObjectSequenceArrayOffsetByteLanesExhaustive(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-ieee", 128, false},
		{"little-ieee", 129, true},
		{"big-native", 130, false},
		{"little-native", 131, true},
	}
	patterns := []uint32{
		0, 1, 7, 8, 9,
		0x00000100, 0x00000108,
		0x01000000, 0x01000008,
		0x7ffffff8, 0x80000000, 0xfffffff8, 0xffffffff,
	}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			check := func(offset uint32) {
				t.Helper()
				record := bosObject(9, 1, offset, encoding.little)
				lexer := New(bosNormal(encoding.tokenType, 1, record, encoding.little))
				token, err := lexer.Next()
				if offset == 0 {
					if err != nil {
						t.Fatalf("zero array offset rejected: %v", err)
					}
					sequence, ok := token.Value.(*BinaryObjectSequenceData)
					if token.Kind != BinaryObjectSequence || !ok || len(sequence.Objects) != 1 {
						t.Fatalf("zero offset token = %#v", token)
					}
					ref, ok := sequence.Objects[0].Value.(BinaryArrayReference)
					if !ok || ref != (BinaryArrayReference{Offset: 0, Length: 1}) {
						t.Fatalf("zero offset reference = %#v", sequence.Objects[0].Value)
					}
					return
				}

				var want string
				if offset%8 != 0 {
					want = "array offset is not 8-byte aligned"
				} else {
					want = "array range is outside sequence bounds"
				}
				var lexErr *LexError
				if !errors.As(err, &lexErr) {
					t.Fatalf("offset 0x%08x error = %T %v, want *LexError", offset, err, err)
				}
				if !strings.Contains(lexErr.Message, want) {
					t.Fatalf("offset 0x%08x error = %q, want %q", offset, lexErr.Message, want)
				}
				if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) || lexer.off != 4 {
					t.Fatalf("offset 0x%08x error position/cursor = %+v/%d", offset, lexErr.Position, lexer.off)
				}
			}

			for lane := 0; lane < 4; lane++ {
				for value := 0; value <= 0xff; value++ {
					check(uint32(value) << (8 * lane))
				}
			}
			for _, offset := range patterns {
				check(offset)
			}
		})
	}
}

func TestLexBinaryObjectSequenceArrayLengthDomainExhaustive(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-ieee", 128, false},
		{"little-ieee", 129, true},
		{"big-native", 130, false},
		{"little-native", 131, true},
	}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			for field := 0; field <= 0xffff; field++ {
				length := uint16(field)
				offset := uint32(8)
				if length == 0 {
					// An empty array disregards its Value/offset field.
					offset = 0xffffffff
				}
				payload := bosObject(9, length, offset, encoding.little)
				payload = append(payload, bosObject(1, 0, 7, encoding.little)...)
				lexer := New(bosNormal(encoding.tokenType, 1, payload, encoding.little))
				token, err := lexer.Next()

				switch length {
				case 0:
					if err != nil {
						t.Fatalf("zero array length rejected: %v", err)
					}
					sequence, ok := token.Value.(*BinaryObjectSequenceData)
					if token.Kind != BinaryObjectSequence || !ok || len(sequence.Objects) != 2 {
						t.Fatalf("zero-length array token = %#v", token)
					}
					ref, ok := sequence.Objects[0].Value.(BinaryArrayReference)
					if !ok || ref != (BinaryArrayReference{}) {
						t.Fatalf("zero-length array reference = %#v, want empty descriptor", sequence.Objects[0].Value)
					}
				case 1:
					if err != nil {
						t.Fatalf("array length 1 rejected: %v", err)
					}
					sequence, ok := token.Value.(*BinaryObjectSequenceData)
					if token.Kind != BinaryObjectSequence || !ok || len(sequence.Objects) != 2 {
						t.Fatalf("one-record array token = %#v", token)
					}
					ref, ok := sequence.Objects[0].Value.(BinaryArrayReference)
					if !ok || ref != (BinaryArrayReference{Offset: 1, Length: 1}) {
						t.Fatalf("one-record array reference = %#v", sequence.Objects[0].Value)
					}
				default:
					var lexErr *LexError
					if !errors.As(err, &lexErr) || !strings.Contains(lexErr.Message, "array range is outside sequence bounds") {
						t.Fatalf("array length %d error = %T %v, want out-of-bounds LexError", length, err, err)
					}
					if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) || lexer.off != 4 {
						t.Fatalf("array length %d error position/cursor = %+v/%d", length, lexErr.Position, lexer.off)
					}
				}
			}
		})
	}
}

func TestLexBinaryObjectSequenceArrayReferenceValidationBoundaries(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			t.Run("reject unaligned offset", func(t *testing.T) {
				payload := bosObject(9, 1, 1, encoding.little)
				_, err := New(bosNormal(encoding.tokenType, 1, payload, encoding.little)).Next()
				if err == nil || !strings.Contains(err.Error(), "array offset is not 8-byte aligned") {
					t.Fatalf("Next error = %v, want unaligned array offset error", err)
				}
			})

			t.Run("reject character data target", func(t *testing.T) {
				// The reference starts at byte 24, exactly where the eight
				// bytes of string data begin. The payload is large enough for
				// the coarse payload bound; only the record-region bound
				// distinguishes this invalid target.
				payload := bosObject(9, 1, 24, encoding.little)
				payload = append(payload, bosObject(5, 8, 24, encoding.little)...)
				payload = append(payload, bosObject(1, 0, 7, encoding.little)...)
				payload = append(payload, []byte("abcdefgh")...)
				_, err := New(bosNormal(encoding.tokenType, 1, payload, encoding.little)).Next()
				if err == nil || !strings.Contains(err.Error(), "object-record region overlaps string or name data") {
					t.Fatalf("Next error = %v, want object-record region boundary error", err)
				}
			})

			t.Run("empty array ignores offset", func(t *testing.T) {
				payload := bosObject(9, 0, 0xffffffff, encoding.little)
				tokens, err := New(bosNormal(encoding.tokenType, 1, payload, encoding.little)).All()
				if err != nil {
					t.Fatalf("decode empty array with disregarded offset: %v", err)
				}
				if len(tokens) != 2 || tokens[0].Kind != BinaryObjectSequence {
					t.Fatalf("tokens = %#v, want BOS and EOF", tokens)
				}
				seq, ok := tokens[0].Value.(*BinaryObjectSequenceData)
				if !ok || len(seq.Objects) != 1 {
					t.Fatalf("sequence = %#v, want one decoded object", tokens[0].Value)
				}
				ref, ok := seq.Objects[0].Value.(BinaryArrayReference)
				if !ok || ref != (BinaryArrayReference{}) {
					t.Fatalf("empty array reference = %#v, want zero descriptor", seq.Objects[0].Value)
				}
			})
		})
	}
}

func TestLexBinaryObjectSequenceSharedCharacterDataRanges(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			t.Run("identical string ranges", func(t *testing.T) {
				payload := bosObject(5, 3, 16, encoding.little)
				payload = append(payload, bosObject(5, 3, 16, encoding.little)...)
				payload = append(payload, []byte("foo")...)
				source := append(bosNormal(encoding.tokenType, 2, payload, encoding.little), 'x')

				tokens, err := New(source).All()
				if err != nil {
					t.Fatalf("decode shared string range: %v", err)
				}
				if len(tokens) != 3 || tokens[0].Kind != BinaryObjectSequence ||
					tokens[1].Kind != Name || tokens[1].Value != "x" {
					t.Fatalf("tokens = %#v, want BOS, name x, EOF", tokens)
				}
				seq := tokens[0].Value.(*BinaryObjectSequenceData)
				if seq.TopLevelCount != 2 || len(seq.Objects) != 2 || seq.TotalSize != 23 {
					t.Fatalf("sequence metadata = %#v", seq)
				}
				for i, obj := range seq.Objects {
					if obj.Value != "foo" {
						t.Errorf("string object %d = %#v, want foo", i, obj.Value)
					}
				}
			})

			t.Run("partially overlapping string ranges", func(t *testing.T) {
				payload := bosObject(5, 4, 16, encoding.little)
				payload = append(payload, bosObject(5, 3, 17, encoding.little)...)
				payload = append(payload, []byte("foox")...)
				tokens, err := New(bosNormal(encoding.tokenType, 2, payload, encoding.little)).All()
				if err != nil {
					t.Fatalf("decode overlapping string ranges: %v", err)
				}
				seq := tokens[0].Value.(*BinaryObjectSequenceData)
				if len(seq.Objects) != 2 || seq.Objects[0].Value != "foox" || seq.Objects[1].Value != "oox" {
					t.Fatalf("decoded string objects = %#v, want foox and oox", seq.Objects)
				}
				if seq.TotalSize != 24 {
					t.Errorf("sequence size = %d, want 24", seq.TotalSize)
				}
			})

			t.Run("empty string ignores offset", func(t *testing.T) {
				payload := bosObject(5, 0, 0xffffffff, encoding.little)
				source := append(bosNormal(encoding.tokenType, 1, payload, encoding.little), 'x')
				tokens, err := New(source).All()
				if err != nil {
					t.Fatalf("decode empty string with disregarded offset: %v", err)
				}
				if len(tokens) != 3 || tokens[0].Kind != BinaryObjectSequence ||
					tokens[1].Kind != Name || tokens[1].Value != "x" {
					t.Fatalf("tokens = %#v, want BOS, name x, EOF", tokens)
				}
				seq := tokens[0].Value.(*BinaryObjectSequenceData)
				if seq.TopLevelCount != 1 || len(seq.Objects) != 1 || seq.Objects[0].Value != "" {
					t.Fatalf("empty string sequence = %#v", seq)
				}
				if seq.TotalSize != 12 {
					t.Errorf("sequence size = %d, want 12", seq.TotalSize)
				}
			})
		})
	}
}

func TestLexBinaryObjectSequenceExtendedHeaderAcrossEncodings(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			t.Run("valid extended header", func(t *testing.T) {
				header := make([]byte, 8)
				header[0] = encoding.tokenType
				if encoding.little {
					binary.LittleEndian.PutUint16(header[2:4], 1)
					binary.LittleEndian.PutUint32(header[4:8], 16)
				} else {
					binary.BigEndian.PutUint16(header[2:4], 1)
					binary.BigEndian.PutUint32(header[4:8], 16)
				}
				source := append(header, bosObject(1, 0, 77, encoding.little)...)
				source = append(source, 'x')

				tokens, err := New(source).All()
				if err != nil {
					t.Fatalf("decode extended BOS header: %v", err)
				}
				if len(tokens) != 3 || tokens[0].Kind != BinaryObjectSequence ||
					tokens[1].Kind != Name || tokens[1].Value != "x" {
					t.Fatalf("tokens = %#v, want BOS, name x, EOF", tokens)
				}
				seq, ok := tokens[0].Value.(*BinaryObjectSequenceData)
				if !ok || seq.TopLevelCount != 1 || seq.TotalSize != 16 ||
					len(seq.Objects) != 1 || seq.Objects[0].Value != int64(77) {
					t.Fatalf("extended sequence = %#v", tokens[0].Value)
				}
			})

			t.Run("reject zero extended count", func(t *testing.T) {
				header := make([]byte, 8)
				header[0] = encoding.tokenType
				if encoding.little {
					binary.LittleEndian.PutUint32(header[4:8], 8)
				} else {
					binary.BigEndian.PutUint32(header[4:8], 8)
				}
				_, err := New(header).Next()
				if err == nil || !strings.Contains(err.Error(), "top-level object count must be non-zero") {
					t.Fatalf("Next error = %v, want zero extended count error", err)
				}
			})

			t.Run("reject total size smaller than header", func(t *testing.T) {
				header := make([]byte, 8)
				header[0] = encoding.tokenType
				if encoding.little {
					binary.LittleEndian.PutUint16(header[2:4], 1)
					binary.LittleEndian.PutUint32(header[4:8], 7)
				} else {
					binary.BigEndian.PutUint16(header[2:4], 1)
					binary.BigEndian.PutUint32(header[4:8], 7)
				}
				_, err := New(header).Next()
				if err == nil || !strings.Contains(err.Error(), "sequence length is smaller than its header") {
					t.Fatalf("Next error = %v, want undersized extended header error", err)
				}
			})
		})
	}
}

func TestLexBinaryObjectSequenceTruncatedHeaderBoundaries(t *testing.T) {
	assertBOSLexError := func(t *testing.T, source []byte, want string) {
		t.Helper()
		_, err := New(source).Next()
		if err == nil {
			t.Fatal("Next() error = nil, want truncated BOS error")
		}
		lexErr, ok := err.(*LexError)
		if !ok {
			t.Fatalf("Next() error type = %T, want *LexError: %v", err, err)
		}
		if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
			t.Errorf("error position = %+v, want BOS token start", lexErr.Position)
		}
		if !strings.Contains(lexErr.Message, "binary object sequence:") ||
			!strings.Contains(lexErr.Message, want) {
			t.Errorf("error message = %q, want BOS context and %q", lexErr.Message, want)
		}
	}

	for _, tokenType := range []byte{128, 129, 130, 131} {
		t.Run(fmt.Sprintf("token-%d", tokenType), func(t *testing.T) {
			for available := 0; available < 3; available++ {
				source := []byte{tokenType}
				source = append(source, make([]byte, available)...)
				t.Run(fmt.Sprintf("normal-header-%d-bytes", available), func(t *testing.T) {
					assertBOSLexError(t, source, "truncated header")
				})
			}

			little := tokenType == 129 || tokenType == 131
			for available := 0; available < 4; available++ {
				header := []byte{tokenType, 0, 0, 0}
				if little {
					binary.LittleEndian.PutUint16(header[2:4], 1)
				} else {
					binary.BigEndian.PutUint16(header[2:4], 1)
				}
				header = append(header, make([]byte, available)...)
				t.Run(fmt.Sprintf("extended-header-extra-%d-bytes", available), func(t *testing.T) {
					assertBOSLexError(t, header, "truncated header")
				})
			}
		})
	}
	for _, encoding := range []struct {
		name string
		typ byte
		extended bool
		cursor int
	}{
		{name: "normal", typ: 128, cursor: 1},
		{name: "extended", typ: 128, extended: true, cursor: 4},
		{name: "normal-little", typ: 129, cursor: 1},
		{name: "extended-little", typ: 129, extended: true, cursor: 4},
		{name: "normal-native-real", typ: 130, cursor: 1},
		{name: "extended-native-real", typ: 130, extended: true, cursor: 4},
		{name: "normal-native-real-little", typ: 131, cursor: 1},
		{name: "extended-native-real-little", typ: 131, extended: true, cursor: 4},
	} {
		t.Run("recovery/"+encoding.name, func(t *testing.T) {
			var source []byte
			if encoding.extended {
				source = []byte{encoding.typ, 0, 0, 1, '4', '2'}
			} else {
				source = []byte{encoding.typ, '4', '2'}
			}
			l := New(source)
			if _, err := l.Next(); err == nil {
				t.Fatal("Next() error = nil, want truncated header")
			}
			if l.off != encoding.cursor {
				t.Fatalf("cursor after truncated header = %d, want %d", l.off, encoding.cursor)
			}
			number, err := l.Next()
			if err != nil || number.Kind != Integer || number.Value != int64(42) || number.Start.Offset != encoding.cursor {
				t.Fatalf("recovered Next() = %#v, %v; want integer 42 at %d", number, err, encoding.cursor)
			}
			eof, err := l.Next()
			if err != nil || eof.Kind != EOF {
				t.Fatalf("Next() after recovered integer = %#v, %v; want EOF", eof, err)
			}
			allLexer := New(source)
			if tokens, err := allLexer.All(); tokens != nil || err == nil {
				t.Fatalf("initial All() = %#v, %v; want truncated header error", tokens, err)
			}
			recovered, err := allLexer.All()
			if err != nil || len(recovered) != 2 || recovered[0].Kind != Integer ||
				recovered[0].Value != int64(42) || recovered[0].Start.Offset != encoding.cursor ||
				recovered[1].Kind != EOF {
				t.Fatalf("recovered All() = %#v, %v; want integer 42 and EOF", recovered, err)
			}
		})
	}

}

func TestLexBinaryObjectSequenceTruncatedPayloadBoundaries(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			t.Run("partial object record", func(t *testing.T) {
				// Header declares one complete eight-byte object record,
				// but only seven record bytes are present in the input.
				header := []byte{encoding.tokenType, 1, 0, 12}
				if encoding.little {
					binary.LittleEndian.PutUint16(header[2:4], 12)
				}
				source := append(header, make([]byte, 7)...)
				_, err := New(source).Next()
				lexErr, ok := err.(*LexError)
				if !ok || !strings.Contains(lexErr.Message, "extended sequence length exceeds input size") {
					t.Fatalf("Next() error = %T %v, want truncated sequence payload", err, err)
				}
				if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
					t.Errorf("error position = %+v, want BOS token start", lexErr.Position)
				}
			})

			t.Run("partial character data", func(t *testing.T) {
				// The complete object record references four bytes, while
				// only two bytes of the declared sequence payload exist.
				payload := bosObject(5, 4, 8, encoding.little)
				payload = append(payload, 'o', 'k')
				total := uint16(4 + 12)
				header := []byte{encoding.tokenType, 1, 0, 0}
				if encoding.little {
					binary.LittleEndian.PutUint16(header[2:4], total)
				} else {
					binary.BigEndian.PutUint16(header[2:4], total)
				}
				source := append(header, payload...)
				_, err := New(source).Next()
				lexErr, ok := err.(*LexError)
				if !ok || !strings.Contains(lexErr.Message, "extended sequence length exceeds input size") {
					t.Fatalf("Next() error = %T %v, want truncated sequence payload", err, err)
				}
				if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
					t.Errorf("error position = %+v, want BOS token start", lexErr.Position)
				}
			})
		})
	}
}

func TestLexBinaryObjectSequenceTruncatedPayloadRecoveryAcrossEncodings(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			// The BOS header declares an eight-byte payload, but only
			// seven ordinary-text bytes are available. The scanner must
			// leave those bytes untouched when reporting truncation.
			payload := []byte("42\nxxxx")
			source := []byte{encoding.tokenType, 1, 0, 12}
			if encoding.little {
				binary.LittleEndian.PutUint16(source[2:4], 12)
			} else {
				binary.BigEndian.PutUint16(source[2:4], 12)
			}
			source = append(source, payload...)
			lexer := New(source)

			_, err := lexer.Next()
			lexErr, ok := err.(*LexError)
			if !ok || !strings.Contains(lexErr.Message, "extended sequence length exceeds input size") {
				t.Fatalf("first Next() error = %T %v, want truncated sequence payload", err, err)
			}
			if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
				t.Errorf("error position = %+v, want BOS token start", lexErr.Position)
			}

			number, nextErr := lexer.Next()
			if nextErr != nil {
				t.Fatalf("Next after truncated BOS: %v", nextErr)
			}
			if number.Kind != Integer || number.Value != int64(42) || number.Start.Offset != 4 {
				t.Fatalf("recovery token = %#v, want integer 42 at offset 4", number)
			}
			name, nameErr := lexer.Next()
			if nameErr != nil {
				t.Fatalf("Next after recovered integer: %v", nameErr)
			}
			if name.Kind != Name || name.Value != "xxxx" || name.Start.Offset != 7 || name.Start.Line != 2 || name.Start.Column != 1 {
				t.Fatalf("following token = %#v, want name xxxx at offset 7", name)
			}
			eof, eofErr := lexer.Next()
			if eofErr != nil || eof.Kind != EOF {
				t.Fatalf("final Next() = %#v, %v; want EOF", eof, eofErr)
			}
			allLexer := New(source)
			if tokens, allErr := allLexer.All(); tokens != nil || allErr == nil {
				t.Fatalf("initial All() = %#v, %v; want truncated BOS error", tokens, allErr)
			}
			recovered, allErr := allLexer.All()
			if allErr != nil || len(recovered) != 3 {
				t.Fatalf("recovered All() = %#v, %v; want integer, name, EOF", recovered, allErr)
			}
			if recovered[0].Kind != Integer || recovered[0].Value != int64(42) ||
				recovered[0].Start.Offset != 4 || recovered[0].Start.Line != 1 || recovered[0].Start.Column != 5 ||
				recovered[1].Kind != Name || recovered[1].Value != "xxxx" ||
				recovered[1].Start.Offset != 7 || recovered[1].Start.Line != 2 || recovered[1].Start.Column != 1 ||
				recovered[2].Kind != EOF || recovered[2].Start.Offset != len(source) {
				t.Errorf("recovered All() tokens = %#v; want exact integer/name positions and EOF", recovered)
			}
		})
	}
}

func TestLexBinaryObjectSequenceValidMixedObjectTypes(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			records := [][]byte{
				bosObject(0, 0, 0, encoding.little),           // null
				bosObject(1, 0, 42, encoding.little),          // integer
				bosObject(2, 1, 6, encoding.little),           // fixed-point real: 3
				bosObject(0x80|3, 0xffff, 7, encoding.little), // executable system name
				bosObject(4, 0, 1, encoding.little),           // true
				bosObject(5, 0, 0xffffffff, encoding.little),  // empty string
				bosObject(9, 0, 0xffffffff, encoding.little),  // empty array
				bosObject(10, 0, 0, encoding.little),          // mark
			}
			payload := make([]byte, 0, len(records)*8)
			for _, record := range records {
				payload = append(payload, record...)
			}
			tokens, err := New(bosNormal(encoding.tokenType, byte(len(records)), payload, encoding.little)).All()
			if err != nil {
				t.Fatalf("decode mixed object types: %v", err)
			}
			if len(tokens) != 2 || tokens[0].Kind != BinaryObjectSequence || tokens[1].Kind != EOF {
				t.Fatalf("tokens = %#v, want BOS and EOF", tokens)
			}
			seq := tokens[0].Value.(*BinaryObjectSequenceData)
			if len(seq.Objects) != len(records) || seq.TopLevelCount != len(records) {
				t.Fatalf("sequence metadata = %#v", seq)
			}
			want := []any{nil, int64(42), float64(3), EncodedSystemName{Index: 7, Literal: false}, true, "", BinaryArrayReference{}, nil}
			for i := range want {
				if seq.Objects[i].Value != want[i] {
					t.Errorf("object %d value = %#v, want %#v", i, seq.Objects[i].Value, want[i])
				}
			}
		})
	}
}

func TestLexBinaryObjectSequenceRejectsInvalidObjectFields(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			tests := []struct {
				name   string
				record []byte
				want   string
			}{
				{"null-nonzero-length", bosObject(0, 1, 0, encoding.little), "non-zero unused null fields"},
				{"null-nonzero-value", bosObject(0, 0, 1, encoding.little), "non-zero unused null fields"},
				{"integer-nonzero-length", bosObject(1, 1, 42, encoding.little), "non-zero unused integer length"},
				{"real-invalid-scale", bosObject(2, 32, 42, encoding.little), "invalid 32-bit fixed-point scale"},
				{"name-reserved-zero-length", bosObject(3, 0, 0, encoding.little), "reserved name length 0"},
				{"name-reserved-negative-length", bosObject(3, 0xfffe, 0, encoding.little), "reserved negative name length"},
				{"boolean-nonzero-length", bosObject(4, 1, 1, encoding.little), "invalid boolean fields"},
				{"boolean-value-out-of-range", bosObject(4, 0, 2, encoding.little), "invalid boolean fields"},
				{"string-data-out-of-range", bosObject(5, 1, 8, encoding.little), "string offset is outside sequence bounds"},
				{"name-data-out-of-range", bosObject(3, 1, 8, encoding.little), "name offset is outside sequence bounds"},
				{"array-unaligned-offset", bosObject(9, 1, 1, encoding.little), "array offset is not 8-byte aligned"},
				{"array-range-out-of-range", bosObject(9, 2, 0, encoding.little), "array range is outside sequence bounds"},
				{"mark-nonzero-length", bosObject(10, 1, 0, encoding.little), "non-zero unused mark fields"},
				{"mark-nonzero-value", bosObject(10, 0, 1, encoding.little), "non-zero unused mark fields"},
				{"undefined-type", bosObject(7, 0, 0, encoding.little), "undefined type code 7"},
			}
			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					_, err := New(bosNormal(encoding.tokenType, 1, tt.record, encoding.little)).Next()
					if err == nil || !strings.Contains(err.Error(), tt.want) {
						t.Fatalf("Next() error = %v, want message containing %q", err, tt.want)
					}
				})
			}
		})
	}
}

func TestLexBinaryObjectSequenceResolvesSystemNameReferencesAcrossEncodings(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			record := bosObject(3, 0xffff, 17, encoding.little)
			lexer := NewWithSystemNameResolver(bosNormal(encoding.tokenType, 1, record, encoding.little), testSystemNameResolver{names: map[uint32]string{17: "system-name"}})
			tokens, err := lexer.All()
			if err != nil {
				t.Fatalf("decode resolved system name: %v", err)
			}
			seq := tokens[0].Value.(*BinaryObjectSequenceData)
			if seq.Objects[0].Value != "system-name" {
				t.Fatalf("resolved name = %#v, want system-name", seq.Objects[0].Value)
			}

			lexer = NewWithSystemNameResolver(bosNormal(encoding.tokenType, 1, record, encoding.little), testSystemNameResolver{names: map[uint32]string{}})
			_, err = lexer.Next()
			if err == nil || !strings.Contains(err.Error(), "undefined system name index 17") {
				t.Fatalf("unresolved system name error = %v", err)
			}
		})
	}
}

type testSystemNameResolver struct {
	names map[uint32]string
}

func (r testSystemNameResolver) ResolveSystemName(index uint32) (string, bool) {
	name, ok := r.names[index]
	return name, ok
}

func TestLexBinaryObjectSequenceArrayReferenceGraph(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			// Record 0 references records 1-2. Records 1 and 2 share
			// records 3-4. Record 4 points back to record 0, forming
			// a cycle. References remain descriptors; decoding must
			// not recursively walk the graph.
			records := [][]byte{
				bosObject(9, 2, 8, encoding.little),
				bosObject(9, 2, 24, encoding.little),
				bosObject(9, 2, 24, encoding.little),
				bosObject(1, 0, 33, encoding.little),
				bosObject(9, 1, 0, encoding.little),
			}
			payload := make([]byte, 0, len(records)*8)
			for _, record := range records {
				payload = append(payload, record...)
			}
			tokens, err := New(bosNormal(encoding.tokenType, 1, payload, encoding.little)).All()
			if err != nil {
				t.Fatalf("decode array reference graph: %v", err)
			}
			seq := tokens[0].Value.(*BinaryObjectSequenceData)
			if len(seq.Objects) != len(records) {
				t.Fatalf("decoded object count = %d, want %d", len(seq.Objects), len(records))
			}
			want := []BinaryArrayReference{
				{Offset: 1, Length: 2},
				{Offset: 3, Length: 2},
				{Offset: 3, Length: 2},
				{},
				{Offset: 0, Length: 1},
			}
			for i, expected := range want {
				if ref, ok := seq.Objects[i].Value.(BinaryArrayReference); ok {
					if ref != expected {
						t.Errorf("array reference %d = %#v, want %#v", i, ref, expected)
					}
				} else if i != 3 {
					t.Errorf("object %d value = %#v, want array reference %#v", i, seq.Objects[i].Value, expected)
				}
			}
			if seq.Objects[1].Value != seq.Objects[2].Value {
				t.Errorf("shared target references differ: %#v vs %#v", seq.Objects[1].Value, seq.Objects[2].Value)
			}
		})
	}
}

func TestLexBinaryObjectSequenceArraySelfReferenceAndOverlappingRanges(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			t.Run("self reference", func(t *testing.T) {
				record := bosObject(9, 1, 0, encoding.little)
				tokens, err := New(bosNormal(encoding.tokenType, 1, record, encoding.little)).All()
				if err != nil {
					t.Fatalf("decode self-referencing array: %v", err)
				}
				ref := tokens[0].Value.(*BinaryObjectSequenceData).Objects[0].Value.(BinaryArrayReference)
				if ref != (BinaryArrayReference{Offset: 0, Length: 1}) {
					t.Fatalf("self reference = %#v", ref)
				}
			})

			t.Run("overlapping ranges", func(t *testing.T) {
				records := [][]byte{
					bosObject(9, 3, 8, encoding.little),  // records 1, 2, 3
					bosObject(9, 2, 16, encoding.little), // records 2, 3
					bosObject(1, 0, 2, encoding.little),
					bosObject(1, 0, 3, encoding.little),
				}
				payload := make([]byte, 0, len(records)*8)
				for _, record := range records {
					payload = append(payload, record...)
				}
				tokens, err := New(bosNormal(encoding.tokenType, 1, payload, encoding.little)).All()
				if err != nil {
					t.Fatalf("decode overlapping array ranges: %v", err)
				}
				objects := tokens[0].Value.(*BinaryObjectSequenceData).Objects
				if got := objects[0].Value.(BinaryArrayReference); got != (BinaryArrayReference{Offset: 1, Length: 3}) {
					t.Errorf("outer range = %#v", got)
				}
				if got := objects[1].Value.(BinaryArrayReference); got != (BinaryArrayReference{Offset: 2, Length: 2}) {
					t.Errorf("overlapping range = %#v", got)
				}
			})
		})
	}
}

func TestLexBinaryObjectSequenceArrayReferenceCannotEnterStringData(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			t.Run("starts in character data", func(t *testing.T) {
				payload := bosObject(9, 1, 16, encoding.little)
				payload = append(payload, bosObject(5, 8, 16, encoding.little)...)
				payload = append(payload, []byte("data1234")...)
				_, err := New(bosNormal(encoding.tokenType, 1, payload, encoding.little)).Next()
				if err == nil || !strings.Contains(err.Error(), "object-record region overlaps string or name data") {
					t.Fatalf("Next() error = %v, want array reference outside object-record region", err)
				}
				allLexer := New(bosNormal(encoding.tokenType, 1, payload, encoding.little))
				partial, allErr := allLexer.All()
				var lexErr *LexError
				if partial != nil || !errors.As(allErr, &lexErr) {
					t.Fatalf("All() = %#v, %v; want character-data overlap error", partial, allErr)
				}
				if !strings.Contains(lexErr.Message, "object-record region overlaps string or name data") {
					t.Errorf("All() error = %q, want object-record/character-data overlap", lexErr.Message)
				}
				if allLexer.off != 4 || allLexer.position() != (Position{Offset: 4, Line: 1, Column: 5}) || !bytes.Equal(allLexer.src[allLexer.off:], payload) {
					t.Errorf("All() rollback = offset %d position %+v remaining %v; want untouched payload at offset 4", allLexer.off, allLexer.position(), allLexer.src[allLexer.off:])
				}
			})

			t.Run("crosses record boundary into character data", func(t *testing.T) {
				payload := bosObject(9, 2, 8, encoding.little)
				payload = append(payload, bosObject(1, 0, 11, encoding.little)...)
				payload = append(payload, bosObject(5, 8, 16, encoding.little)...)
				payload = append(payload, []byte("data1234")...)
				_, err := New(bosNormal(encoding.tokenType, 1, payload, encoding.little)).Next()
				if err == nil || !strings.Contains(err.Error(), "object-record region overlaps string or name data") {
					t.Fatalf("Next() error = %v, want array range crossing record boundary", err)
				}
				allLexer := New(bosNormal(encoding.tokenType, 1, payload, encoding.little))
				partial, allErr := allLexer.All()
				var lexErr *LexError
				if partial != nil || !errors.As(allErr, &lexErr) {
					t.Fatalf("All() = %#v, %v; want character-data overlap error", partial, allErr)
				}
				if !strings.Contains(lexErr.Message, "object-record region overlaps string or name data") {
					t.Errorf("All() error = %q, want object-record/character-data overlap", lexErr.Message)
				}
				if allLexer.off != 4 || allLexer.position() != (Position{Offset: 4, Line: 1, Column: 5}) || !bytes.Equal(allLexer.src[allLexer.off:], payload) {
					t.Errorf("All() rollback = offset %d position %+v remaining %v; want untouched payload at offset 4", allLexer.off, allLexer.position(), allLexer.src[allLexer.off:])
				}
			})
		})
	}
}

func TestLexBinaryObjectSequenceSharedAndOverlappingCharacterData(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			t.Run("shared name and string bytes", func(t *testing.T) {
				records := [][]byte{
					bosObject(3, 4, 24, encoding.little),
					bosObject(5, 4, 24, encoding.little),
					bosObject(1, 0, 9, encoding.little),
				}
				payload := make([]byte, 0, 28)
				for _, record := range records {
					payload = append(payload, record...)
				}
				payload = append(payload, []byte("same")...)
				tokens, err := New(bosNormal(encoding.tokenType, 3, payload, encoding.little)).All()
				if err != nil {
					t.Fatalf("decode shared character data: %v", err)
				}
				objects := tokens[0].Value.(*BinaryObjectSequenceData).Objects
				if objects[0].Value != "same" || objects[1].Value != "same" {
					t.Fatalf("shared values = %#v, %#v; want same", objects[0].Value, objects[1].Value)
				}
			})

			t.Run("overlapping and contained intervals", func(t *testing.T) {
				records := [][]byte{
					bosObject(5, 6, 32, encoding.little), // abcdef
					bosObject(3, 3, 35, encoding.little), // def, contained
					bosObject(5, 4, 34, encoding.little), // cdef, overlap
					bosObject(5, 2, 38, encoding.little), // gh, adjacent
				}
				payload := make([]byte, 0, 32)
				for _, record := range records {
					payload = append(payload, record...)
				}
				payload = append(payload, []byte("abcdefgh")...)
				tokens, err := New(bosNormal(encoding.tokenType, 4, payload, encoding.little)).All()
				if err != nil {
					t.Fatalf("decode overlapping character intervals: %v", err)
				}
				objects := tokens[0].Value.(*BinaryObjectSequenceData).Objects
				want := []string{"abcdef", "def", "cdef", "gh"}
				for i, expected := range want {
					if objects[i].Value != expected {
						t.Errorf("object %d = %#v, want %q", i, objects[i].Value, expected)
					}
				}
			})
		})
	}
}

func TestLexBinaryObjectSequenceCharacterDataRegionBoundaries(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			t.Run("unaligned earliest offset", func(t *testing.T) {
				record := bosObject(5, 1, 9, encoding.little)
				payload := append(record, 0, byte(120))
				tokens, err := New(bosNormal(encoding.tokenType, 1, payload, encoding.little)).All()
				if err != nil {
					t.Fatalf("Next() rejected valid unaligned string offset: %v", err)
				}
				sequence := tokens[0].Value.(*BinaryObjectSequenceData)
				if got := sequence.Objects[0].Value; got != "x" {
					t.Fatalf("string value = %#v, want %q", got, "x")
				}
			})

			t.Run("character data overlaps record", func(t *testing.T) {
				record := bosObject(5, 1, 0, encoding.little)
				_, err := New(bosNormal(encoding.tokenType, 1, record, encoding.little)).Next()
				if err == nil || !strings.Contains(err.Error(), "overlaps string or name data") {
					t.Fatalf("Next() error = %v, want record/data overlap", err)
				}
			})

			t.Run("empty values ignore offsets", func(t *testing.T) {
				payload := append(
					bosObject(5, 0, 0xffffffff, encoding.little),
					bosObject(9, 0, 0xffffffff, encoding.little)...,
				)
				tokens, err := New(bosNormal(encoding.tokenType, 2, payload, encoding.little)).All()
				if err != nil {
					t.Fatalf("decode empty string and array with ignored offsets: %v", err)
				}
				objects := tokens[0].Value.(*BinaryObjectSequenceData).Objects
				if objects[0].Value != "" || objects[1].Value != (BinaryArrayReference{}) {
					t.Fatalf("empty values = %#v, %#v", objects[0].Value, objects[1].Value)
				}
			})
		})
	}
}

func TestLexBinaryObjectSequenceCharacterDataExtremeFields(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			t.Run("maximum offset does not wrap", func(t *testing.T) {
				record := bosObject(5, 1, 0xffffffff, encoding.little)
				_, err := New(bosNormal(encoding.tokenType, 1, record, encoding.little)).Next()
				if err == nil || !strings.Contains(err.Error(), "string offset is outside sequence bounds") {
					t.Fatalf("Next() error = %v, want maximum offset rejection", err)
				}
			})

			t.Run("offset plus maximum length does not wrap", func(t *testing.T) {
				record := bosObject(5, 0xffff, 0xfffffffe, encoding.little)
				_, err := New(bosNormal(encoding.tokenType, 1, record, encoding.little)).Next()
				if err == nil || !strings.Contains(err.Error(), "string offset is outside sequence bounds") {
					t.Fatalf("Next() error = %v, want offset/length overflow-shaped range rejection", err)
				}
			})

			t.Run("maximum length with in-range offset is rejected", func(t *testing.T) {
				record := bosObject(5, 0xffff, 8, encoding.little)
				payload := append(record, bosObject(1, 0, 0, encoding.little)...)
				_, err := New(bosNormal(encoding.tokenType, 1, payload, encoding.little)).Next()
				if err == nil || !strings.Contains(err.Error(), "string offset is outside sequence bounds") {
					t.Fatalf("Next() error = %v, want insufficient payload rejection", err)
				}
			})

			t.Run("exact end and final byte ranges", func(t *testing.T) {
				for _, test := range []struct {
					name   string
					length uint16
					offset uint32
					data   []byte
					want   string
				}{
					{"exact end", 3, 16, []byte("abc"), "abc"},
					{"final byte", 1, 18, []byte("abc"), "c"},
				} {
					t.Run(test.name, func(t *testing.T) {
						payload := append(bosObject(5, test.length, test.offset, encoding.little), bosObject(1, 0, 0, encoding.little)...)
						payload = append(payload, test.data...)
						tokens, err := New(bosNormal(encoding.tokenType, 1, payload, encoding.little)).All()
						if err != nil {
							t.Fatalf("decode boundary range: %v", err)
						}
						got := tokens[0].Value.(*BinaryObjectSequenceData).Objects[0].Value
						if got != test.want {
							t.Fatalf("character data = %#v, want %q", got, test.want)
						}
					})
				}
			})

			t.Run("ordinary and extended headers agree", func(t *testing.T) {
				payload := append(bosObject(5, 3, 16, encoding.little), bosObject(1, 0, 0, encoding.little)...)
				payload = append(payload, []byte("xyz")...)
				ordinary := bosNormal(encoding.tokenType, 1, payload, encoding.little)
				var extended []byte
				extended = append(extended, encoding.tokenType, 0)
				count := make([]byte, 2)
				size := make([]byte, 4)
				if encoding.little {
					binary.LittleEndian.PutUint16(count, 1)
					binary.LittleEndian.PutUint32(size, uint32(8+len(payload)))
				} else {
					binary.BigEndian.PutUint16(count, 1)
					binary.BigEndian.PutUint32(size, uint32(8+len(payload)))
				}
				extended = append(extended, count...)
				extended = append(extended, size...)
				extended = append(extended, payload...)
				for _, input := range [][]byte{ordinary, extended} {
					tokens, err := New(input).All()
					if err != nil {
						t.Fatalf("decode header variant: %v", err)
					}
					got := tokens[0].Value.(*BinaryObjectSequenceData).Objects[0].Value
					if got != "xyz" {
						t.Fatalf("character data = %#v, want xyz", got)
					}
				}
			})
		})
	}
}

func TestLexBinaryObjectSequenceMixedArrayAndCharacterDataGraph(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			payload := bosObject(9, 2, 16, encoding.little)                    // records 2 and 3
			payload = append(payload, bosObject(5, 3, 40, encoding.little)...) // shared text
			payload = append(payload, bosObject(9, 1, 32, encoding.little)...) // record 4
			payload = append(payload, bosObject(3, 3, 40, encoding.little)...) // same text
			payload = append(payload, bosObject(1, 0, 99, encoding.little)...)
			payload = append(payload, []byte("abc")...)

			tokens, err := New(bosNormal(encoding.tokenType, 2, payload, encoding.little)).All()
			if err != nil {
				t.Fatalf("decode mixed array/character-data graph: %v", err)
			}
			seq := tokens[0].Value.(*BinaryObjectSequenceData)
			if seq.TopLevelCount != 2 || len(seq.Objects) != 5 {
				t.Fatalf("sequence shape: top=%d objects=%d, want top=2 objects=5", seq.TopLevelCount, len(seq.Objects))
			}
			root, ok := seq.Objects[0].Value.(BinaryArrayReference)
			if !ok || root != (BinaryArrayReference{Offset: 2, Length: 2}) {
				t.Fatalf("root array reference = %#v", seq.Objects[0].Value)
			}
			nested, ok := seq.Objects[2].Value.(BinaryArrayReference)
			if !ok || nested != (BinaryArrayReference{Offset: 4, Length: 1}) {
				t.Fatalf("nested array reference = %#v", seq.Objects[2].Value)
			}
			if seq.Objects[1].Value != "abc" || seq.Objects[3].Value != "abc" {
				t.Fatalf("shared character data values = %#v and %#v", seq.Objects[1].Value, seq.Objects[3].Value)
			}
			if seq.Objects[4].Value != int64(99) {
				t.Fatalf("nested target value = %#v, want 99", seq.Objects[4].Value)
			}
		})
	}
}

func TestLexBinaryObjectSequenceValidatesUnreachableMixedRecords(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			t.Run("unreachable valid string record is retained", func(t *testing.T) {
				payload := bosObject(1, 0, 7, encoding.little)
				payload = append(payload, bosObject(5, 3, 16, encoding.little)...)
				payload = append(payload, []byte("xyz")...)
				tokens, err := New(bosNormal(encoding.tokenType, 1, payload, encoding.little)).All()
				if err != nil {
					t.Fatalf("decode unreachable subsidiary record: %v", err)
				}
				seq := tokens[0].Value.(*BinaryObjectSequenceData)
				if len(seq.Objects) != 2 || seq.Objects[1].Value != "xyz" {
					t.Fatalf("unreachable record not retained: %#v", seq.Objects)
				}
			})

			t.Run("unreachable invalid record is rejected", func(t *testing.T) {
				payload := bosObject(1, 0, 7, encoding.little)
				payload = append(payload, bosObject(127, 0, 0, encoding.little)...)
				_, err := New(bosNormal(encoding.tokenType, 1, payload, encoding.little)).Next()
				if err == nil || !strings.Contains(err.Error(), "undefined type code") {
					t.Fatalf("Next() error = %v, want unreachable invalid record rejection", err)
				}
			})

			t.Run("top-level count cannot include character data", func(t *testing.T) {
				payload := bosObject(5, 1, 16, encoding.little)
				payload = append(payload, bosObject(1, 0, 0, encoding.little)...)
				payload = append(payload, []byte("abcdefgh")...)
				_, err := New(bosNormal(encoding.tokenType, 3, payload, encoding.little)).Next()
				if err == nil || !strings.Contains(err.Error(), "top-level object count exceeds object-record region") {
					t.Fatalf("Next() error = %v, want top-level count/record boundary rejection", err)
				}
			})
		})
	}
}

func TestLexBinaryObjectSequenceArrayReferenceTargetInvariants(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			t.Run("reference ends exactly at record boundary", func(t *testing.T) {
				payload := bosObject(9, 2, 8, encoding.little)
				payload = append(payload, bosObject(1, 0, 11, encoding.little)...)
				payload = append(payload, bosObject(1, 0, 22, encoding.little)...)
				tokens, err := New(bosNormal(encoding.tokenType, 1, payload, encoding.little)).All()
				if err != nil {
					t.Fatalf("decode reference ending at record boundary: %v", err)
				}
				seq := tokens[0].Value.(*BinaryObjectSequenceData)
				ref := seq.Objects[0].Value.(BinaryArrayReference)
				if ref != (BinaryArrayReference{Offset: 1, Length: 2}) {
					t.Fatalf("array reference = %#v", ref)
				}
			})

			t.Run("shared subsidiary target", func(t *testing.T) {
				payload := bosObject(9, 1, 16, encoding.little)
				payload = append(payload, bosObject(9, 1, 16, encoding.little)...)
				payload = append(payload, bosObject(1, 0, 77, encoding.little)...)
				tokens, err := New(bosNormal(encoding.tokenType, 2, payload, encoding.little)).All()
				if err != nil {
					t.Fatalf("decode shared subsidiary target: %v", err)
				}
				seq := tokens[0].Value.(*BinaryObjectSequenceData)
				for i := 0; i < 2; i++ {
					ref := seq.Objects[i].Value.(BinaryArrayReference)
					if ref != (BinaryArrayReference{Offset: 2, Length: 1}) {
						t.Errorf("reference %d = %#v", i, ref)
					}
				}
			})

			t.Run("mutual cycle and self reference", func(t *testing.T) {
				payload := bosObject(9, 2, 0, encoding.little)
				payload = append(payload, bosObject(9, 1, 0, encoding.little)...)
				tokens, err := New(bosNormal(encoding.tokenType, 2, payload, encoding.little)).All()
				if err != nil {
					t.Fatalf("decode cyclic array references: %v", err)
				}
				seq := tokens[0].Value.(*BinaryObjectSequenceData)
				first := seq.Objects[0].Value.(BinaryArrayReference)
				second := seq.Objects[1].Value.(BinaryArrayReference)
				if first != (BinaryArrayReference{Offset: 0, Length: 2}) ||
					second != (BinaryArrayReference{Offset: 0, Length: 1}) {
					t.Fatalf("cyclic references = %#v and %#v", first, second)
				}
			})

			t.Run("array target cannot start in character data", func(t *testing.T) {
				payload := bosObject(9, 1, 24, encoding.little)
				payload = append(payload, bosObject(5, 1, 24, encoding.little)...)
				payload = append(payload, bosObject(1, 0, 0, encoding.little)...)
				payload = append(payload, []byte("x")...)
				_, err := New(bosNormal(encoding.tokenType, 1, payload, encoding.little)).Next()
				if err == nil || !strings.Contains(err.Error(), "object-record region overlaps string or name data") {
					t.Fatalf("Next() error = %v, want character-data target rejection", err)
				}
			})

			t.Run("empty array disregards extreme offset", func(t *testing.T) {
				payload := bosObject(9, 0, 0xffffffff, encoding.little)
				tokens, err := New(bosNormal(encoding.tokenType, 1, payload, encoding.little)).All()
				if err != nil {
					t.Fatalf("decode empty array: %v", err)
				}
				ref := tokens[0].Value.(*BinaryObjectSequenceData).Objects[0].Value.(BinaryArrayReference)
				if ref != (BinaryArrayReference{}) {
					t.Fatalf("empty array reference = %#v", ref)
				}
			})
		})
	}
}

func TestLexBinaryObjectSequenceHeaderLengthAndCursorBoundaries(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"bos", 128, false},
		{"bos-low-order", 129, true},
		{"bos-native-real", 130, false},
		{"bos-low-order-native-real", 131, true},
	}
	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			put16 := func(dst []byte, value uint16) {
				if encoding.little {
					binary.LittleEndian.PutUint16(dst, value)
				} else {
					binary.BigEndian.PutUint16(dst, value)
				}
			}
			put32 := func(dst []byte, value uint32) {
				if encoding.little {
					binary.LittleEndian.PutUint32(dst, value)
				} else {
					binary.BigEndian.PutUint32(dst, value)
				}
			}

			t.Run("normal declared size equals header", func(t *testing.T) {
				source := []byte{encoding.tokenType, 1, 0, 4}
				if encoding.little {
					source[2], source[3] = 4, 0
				}
				l := New(source)
				_, err := l.Next()
				if err == nil || !strings.Contains(err.Error(), "top-level object count exceeds sequence bounds") {
					t.Fatalf("Next() error = %v, want empty normal sequence rejection", err)
				}
				if l.off != 4 {
					t.Fatalf("cursor = %d, want 4 after consuming normal header", l.off)
				}
			})

			t.Run("extended declared size equals header", func(t *testing.T) {
				source := make([]byte, 8)
				source[0], source[1] = encoding.tokenType, 0
				put16(source[2:4], 1)
				put32(source[4:8], 8)
				l := New(source)
				_, err := l.Next()
				if err == nil || !strings.Contains(err.Error(), "top-level object count exceeds sequence bounds") {
					t.Fatalf("Next() error = %v, want empty extended sequence rejection", err)
				}
				if l.off != 8 {
					t.Fatalf("cursor = %d, want 8 after consuming extended header", l.off)
				}
			})

			t.Run("normal header truncation leaves incomplete header unread", func(t *testing.T) {
				source := []byte{encoding.tokenType, 1}
				l := New(source)
				_, err := l.Next()
				if err == nil || !strings.Contains(err.Error(), "truncated header: need 3 bytes") {
					t.Fatalf("Next() error = %v, want truncated normal header", err)
				}
				if l.off != 1 {
					t.Fatalf("cursor = %d, want 1 after introducer only", l.off)
				}
			})

			t.Run("extended header truncation preserves partial extended field", func(t *testing.T) {
				source := []byte{encoding.tokenType, 0, 0, 1, 0, 0}
				l := New(source)
				_, err := l.Next()
				if err == nil || !strings.Contains(err.Error(), "truncated header: need 4 bytes") {
					t.Fatalf("Next() error = %v, want truncated extended header", err)
				}
				if l.off != 4 {
					t.Fatalf("cursor = %d, want 4 after normal prefix", l.off)
				}
			})

			t.Run("truncated payload stops at payload start", func(t *testing.T) {
				source := []byte{encoding.tokenType, 1, 0, 12, 1, 0, 0, 0}
				if encoding.little {
					source[2], source[3] = 12, 0
				}
				l := New(source)
				_, err := l.Next()
				if err == nil || !strings.Contains(err.Error(), "extended sequence length exceeds input size") {
					t.Fatalf("Next() error = %v, want truncated payload", err)
				}
				if l.off != 4 {
					t.Fatalf("cursor = %d, want 4 at payload start", l.off)
				}
			})

			t.Run("valid sequence consumes only declared bytes", func(t *testing.T) {
				payload := bosObject(1, 0, 42, encoding.little)
				source := bosNormal(encoding.tokenType, 1, payload, encoding.little)
				source = append(source, ' ', '7')
				l := New(source)
				first, err := l.Next()
				if err != nil {
					t.Fatalf("first Next(): %v", err)
				}
				if first.Kind != BinaryObjectSequence {
					t.Fatalf("first token kind = %v, want BinaryObjectSequence", first.Kind)
				}
				if l.off != 12 {
					t.Fatalf("cursor after BOS = %d, want 12", l.off)
				}
				second, err := l.Next()
				if err != nil {
					t.Fatalf("second Next(): %v", err)
				}
				if second.Kind != Integer || second.Value != int64(7) {
					t.Fatalf("trailing token = %#v, want integer 7", second)
				}
			})

			t.Run("normal declared size below header", func(t *testing.T) {
				source := []byte{encoding.tokenType, 1, 0, 3}
				if encoding.little {
					source[2], source[3] = 3, 0
				}
				_, err := New(source).Next()
				if err == nil || !strings.Contains(err.Error(), "sequence length is smaller than its header") {
					t.Fatalf("Next() error = %v, want undersized normal sequence", err)
				}
			})

			t.Run("extended declared size below header", func(t *testing.T) {
				source := make([]byte, 8)
				source[0] = encoding.tokenType
				put16(source[2:4], 1)
				put32(source[4:8], 7)
				_, err := New(source).Next()
				if err == nil || !strings.Contains(err.Error(), "sequence length is smaller than its header") {
					t.Fatalf("Next() error = %v, want undersized extended sequence", err)
				}
			})
		})
	}
}

// TestLexBinaryObjectSequenceCRLFBoundaryPositions verifies opaque BOS payload
// accounting when CRLF is split at the sequence boundary or contained entirely
// inside the payload. Both cases must count as one source line ending.
func TestLexBinaryObjectSequenceCRLFBoundaryPositions(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			t.Run("CRLF split across payload boundary", func(t *testing.T) {
				payload := bosObject(5, 1, 8, encoding.little)
				payload = append(payload, '\r')
				source := bosNormal(encoding.tokenType, 1, payload, encoding.little)
				source = append(source, '\n', '7')

				l := New(source)
				bos, err := l.Next()
				if err != nil {
					t.Fatalf("BOS Next(): %v", err)
				}
				if bos.Kind != BinaryObjectSequence {
					t.Fatalf("BOS token kind = %v, want BinaryObjectSequence", bos.Kind)
				}
				if bos.Start != (Position{Offset: 0, Line: 1, Column: 1}) ||
					bos.End != (Position{Offset: 13, Line: 2, Column: 1}) {
					t.Fatalf("BOS span = %+v..%+v, want 0:1:1..13:2:1", bos.Start, bos.End)
				}

				next, err := l.Next()
				if err != nil {
					t.Fatalf("trailing integer Next(): %v", err)
				}
				if next.Kind != Integer || next.Value != int64(7) {
					t.Fatalf("trailing token = %#v, want integer 7", next)
				}
				if next.Start != (Position{Offset: 14, Line: 2, Column: 1}) ||
					next.End != (Position{Offset: 15, Line: 2, Column: 2}) {
					t.Fatalf("trailing integer span = %+v..%+v, want 14:2:1..15:2:2", next.Start, next.End)
				}

				eof, err := l.Next()
				if err != nil || eof.Kind != EOF {
					t.Fatalf("EOF Next() = %#v, %v; want EOF", eof, err)
				}
				if eof.Start != (Position{Offset: 15, Line: 2, Column: 2}) ||
					eof.End != eof.Start {
					t.Fatalf("EOF span = %+v..%+v, want stable 15:2:2", eof.Start, eof.End)
				}
			})

			t.Run("CRLF fully inside payload", func(t *testing.T) {
				payload := bosObject(5, 2, 8, encoding.little)
				payload = append(payload, '\r', '\n')
				source := bosNormal(encoding.tokenType, 1, payload, encoding.little)
				source = append(source, '7')

				l := New(source)
				bos, err := l.Next()
				if err != nil {
					t.Fatalf("BOS Next(): %v", err)
				}
				if bos.Kind != BinaryObjectSequence ||
					bos.End != (Position{Offset: 14, Line: 2, Column: 1}) {
					t.Fatalf("BOS token = %#v, want end position 14:2:1", bos)
				}

				next, err := l.Next()
				if err != nil {
					t.Fatalf("trailing integer Next(): %v", err)
				}
				if next.Kind != Integer || next.Value != int64(7) ||
					next.Start != (Position{Offset: 14, Line: 2, Column: 1}) ||
					next.End != (Position{Offset: 15, Line: 2, Column: 2}) {
					t.Fatalf("trailing integer = %#v, want value 7 at 14:2:1..15:2:2", next)
				}

				eof, err := l.Next()
				if err != nil || eof.Kind != EOF ||
					eof.Start != (Position{Offset: 15, Line: 2, Column: 2}) ||
					eof.End != eof.Start {
					t.Fatalf("EOF = %#v, %v; want stable position 15:2:2", eof, err)
				}
			})
		})
	}
}

// TestLexBinaryObjectSequenceExtendedHeaderCRLFBoundaryPositions verifies
// source line accounting for CRLF at and within extended BOS payload boundaries.
func TestLexBinaryObjectSequenceExtendedHeaderCRLFBoundaryPositions(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			makeSource := func(payload []byte) []byte {
				source := make([]byte, 8)
				source[0] = encoding.tokenType
				if encoding.little {
					binary.LittleEndian.PutUint16(source[2:4], 1)
					binary.LittleEndian.PutUint32(source[4:8], uint32(8+len(payload)))
				} else {
					binary.BigEndian.PutUint16(source[2:4], 1)
					binary.BigEndian.PutUint32(source[4:8], uint32(8+len(payload)))
				}
				return append(source, payload...)
			}

			t.Run("CRLF split across extended payload boundary", func(t *testing.T) {
				payload := bosObject(5, 1, 8, encoding.little)
				payload = append(payload, '\r')
				source := makeSource(payload)
				source = append(source, '\n', '7')

				l := New(source)
				bos, err := l.Next()
				if err != nil {
					t.Fatalf("extended BOS Next(): %v", err)
				}
				if bos.Kind != BinaryObjectSequence ||
					bos.End != (Position{Offset: 17, Line: 2, Column: 1}) {
					t.Fatalf("extended BOS token = %#v, want end position 17:2:1", bos)
				}

				next, err := l.Next()
				if err != nil {
					t.Fatalf("trailing integer Next(): %v", err)
				}
				if next.Kind != Integer || next.Value != int64(7) ||
					next.Start != (Position{Offset: 18, Line: 2, Column: 1}) ||
					next.End != (Position{Offset: 19, Line: 2, Column: 2}) {
					t.Fatalf("trailing integer = %#v, want value 7 at 18:2:1..19:2:2", next)
				}

				eof, err := l.Next()
				if err != nil || eof.Kind != EOF ||
					eof.Start != (Position{Offset: 19, Line: 2, Column: 2}) ||
					eof.End != eof.Start {
					t.Fatalf("EOF = %#v, %v; want stable position 19:2:2", eof, err)
				}
			})

			t.Run("CRLF fully inside extended payload", func(t *testing.T) {
				payload := bosObject(5, 2, 8, encoding.little)
				payload = append(payload, '\r', '\n')
				source := makeSource(payload)
				source = append(source, '7')

				l := New(source)
				bos, err := l.Next()
				if err != nil {
					t.Fatalf("extended BOS Next(): %v", err)
				}
				if bos.Kind != BinaryObjectSequence ||
					bos.End != (Position{Offset: 18, Line: 2, Column: 1}) {
					t.Fatalf("extended BOS token = %#v, want end position 18:2:1", bos)
				}

				next, err := l.Next()
				if err != nil {
					t.Fatalf("trailing integer Next(): %v", err)
				}
				if next.Kind != Integer || next.Value != int64(7) ||
					next.Start != (Position{Offset: 18, Line: 2, Column: 1}) ||
					next.End != (Position{Offset: 19, Line: 2, Column: 2}) {
					t.Fatalf("trailing integer = %#v, want value 7 at 18:2:1..19:2:2", next)
				}

				eof, err := l.Next()
				if err != nil || eof.Kind != EOF ||
					eof.Start != (Position{Offset: 19, Line: 2, Column: 2}) ||
					eof.End != eof.Start {
					t.Fatalf("EOF = %#v, %v; want stable position 19:2:2", eof, err)
				}
			})
		})
	}
}

func FuzzLexerArbitraryByteInputDoesNotPanic(f *testing.F) {
	seeds := [][]byte{
		{},
		[]byte("42 /name [1 2] { add }"),
		[]byte("(nested (string)) <4142> <~87cURD_*#TDfTZ)+T~>"),
		[]byte(") (unterminated <414"),
		[]byte{0x00, 0x09, 0x0a, 0x0c, 0x0d, 0x20, 0x7f, 0x80, 0xff},
		{128, 0, 0, 1},
		{129, 0, 0, 1},
		{130, 0, 0, 1},
		{131, 0, 0, 1},
	}
	for _, seed := range seeds {
		f.Add(seed)
	}

	f.Fuzz(func(t *testing.T, source []byte) {
		// Keep each fuzz iteration bounded while still exercising malformed
		// and binary inputs substantially larger than ordinary PostScript tokens.
		if len(source) > 1<<16 {
			t.Skip()
		}

		// Lexical errors are expected for arbitrary byte sequences. The
		// bulk API and incremental API must nevertheless agree on the first
		// error, or produce exactly the same complete token stream.
		allTokens, allErr := New(source).All()
		lexer := New(source)
		incrementalTokens := make([]Token, 0, len(allTokens))
		maxTokens := len(source) + 2
		for i := 0; i < maxTokens; i++ {
			token, err := lexer.Next()
			if err != nil {
				allLexErr, allOK := allErr.(*LexError)
				nextLexErr, nextOK := err.(*LexError)
				if !allOK || !nextOK || !reflect.DeepEqual(allLexErr, nextLexErr) {
					t.Fatalf("All() error = %#v, Next() error = %#v; want identical first LexError", allErr, err)
				}
				return
			}
			incrementalTokens = append(incrementalTokens, token)
			if token.Kind == EOF {
				if allErr != nil {
					t.Fatalf("All() error = %v, incremental Next() reached EOF", allErr)
				}
				if !reflect.DeepEqual(allTokens, incrementalTokens) {
					t.Fatalf("All() tokens = %#v, incremental Next() tokens = %#v", allTokens, incrementalTokens)
				}
				return
			}
		}
		t.Fatalf("incremental lexer did not reach EOF or an error within %d calls", maxTokens)
	})
}

func TestLexerErrorRecoveryAndEOFState(t *testing.T) {
	t.Run("recoverable delimiter errors make forward progress", func(t *testing.T) {
		for _, source := range []string{") 7", "> 8"} {
			t.Run(source, func(t *testing.T) {
				l := New([]byte(source))
				_, err := l.Next()
				if err == nil {
					t.Fatal("Next() error = nil, want delimiter error")
				}

				token, err := l.Next()
				if err != nil {
					t.Fatalf("Next() after delimiter error: %v", err)
				}
				if token.Kind != Integer || token.Value != int64(source[len(source)-1]-'0') {
					t.Fatalf("token after error = %#v, want trailing integer", token)
				}
				if token.Start.Offset <= 0 || token.End.Offset <= token.Start.Offset {
					t.Fatalf("token positions after error = %#v, want forward progress", token)
				}

				firstEOF, err := l.Next()
				if err != nil || firstEOF.Kind != EOF {
					t.Fatalf("first EOF = %#v, %v", firstEOF, err)
				}
				secondEOF, err := l.Next()
				if err != nil || secondEOF != firstEOF {
					t.Fatalf("repeated EOF = %#v, %v; want stable %#v", secondEOF, err, firstEOF)
				}
			})
		}
	})

	t.Run("terminal malformed constructs leave stable EOF", func(t *testing.T) {
		for _, source := range []string{"(unterminated", "<414", "<~87cURD"} {
			t.Run(source, func(t *testing.T) {
				l := New([]byte(source))
				_, firstErr := l.Next()
				if firstErr == nil {
					t.Fatal("Next() error = nil, want unterminated construct error")
				}
				firstEOF, err := l.Next()
				if err != nil || firstEOF.Kind != EOF {
					t.Fatalf("Next() after terminal error = %#v, %v", firstEOF, err)
				}
				secondEOF, err := l.Next()
				if err != nil || secondEOF != firstEOF {
					t.Fatalf("repeated EOF = %#v, %v; want stable %#v", secondEOF, err, firstEOF)
				}
			})
		}
	})

	t.Run("All and Next report the same first error", func(t *testing.T) {
		for _, source := range []string{") 1", "> 2", "<G>", "(unterminated", "<~87cURD"} {
			t.Run(source, func(t *testing.T) {
				_, allErr := New([]byte(source)).All()
				_, nextErr := New([]byte(source)).Next()
				if allErr == nil || nextErr == nil {
					t.Fatalf("All() error = %v, Next() error = %v; both want errors", allErr, nextErr)
				}
				allLexErr, allOK := allErr.(*LexError)
				nextLexErr, nextOK := nextErr.(*LexError)
				if !allOK || !nextOK {
					t.Fatalf("error types: All() %T, Next() %T; want *LexError", allErr, nextErr)
				}
				if *allLexErr != *nextLexErr {
					t.Fatalf("All() error = %#v, Next() error = %#v; want equal first errors", allLexErr, nextLexErr)
				}
			})
		}
	})
}

func TestLexerLineEndingPositionInvariants(t *testing.T) {
	t.Run("standalone separators", func(t *testing.T) {
		tests := []struct {
			name        string
			source      string
			secondStart Position
			secondEnd   Position
		}{
			{name: "CR", source: "1\r2", secondStart: Position{Offset: 2, Line: 2, Column: 1}, secondEnd: Position{Offset: 3, Line: 2, Column: 2}},
			{name: "LF", source: "1\n2", secondStart: Position{Offset: 2, Line: 2, Column: 1}, secondEnd: Position{Offset: 3, Line: 2, Column: 2}},
			{name: "CRLF", source: "1\r\n2", secondStart: Position{Offset: 3, Line: 2, Column: 1}, secondEnd: Position{Offset: 4, Line: 2, Column: 2}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				tokens, err := New([]byte(tt.source)).All()
				if err != nil {
					t.Fatalf("All(): %v", err)
				}
				if len(tokens) != 3 || tokens[0].Kind != Integer || tokens[1].Kind != Integer {
					t.Fatalf("tokens = %#v, want two integers and EOF", tokens)
				}
				if tokens[1].Start != tt.secondStart || tokens[1].End != tt.secondEnd {
					t.Fatalf("second token positions = %#v..%#v, want %#v..%#v", tokens[1].Start, tokens[1].End, tt.secondStart, tt.secondEnd)
				}
			})
		}
	})

	t.Run("comment terminators", func(t *testing.T) {
		tests := []struct {
			name   string
			source string
			want   Position
			end    Position
		}{
			{name: "CR", source: "%x\r7", want: Position{Offset: 3, Line: 2, Column: 1}, end: Position{Offset: 4, Line: 2, Column: 2}},
			{name: "LF", source: "%x\n7", want: Position{Offset: 3, Line: 2, Column: 1}, end: Position{Offset: 4, Line: 2, Column: 2}},
			{name: "CRLF", source: "%x\r\n7", want: Position{Offset: 4, Line: 2, Column: 1}, end: Position{Offset: 5, Line: 2, Column: 2}},
			{name: "form feed", source: "%x\f7", want: Position{Offset: 3, Line: 1, Column: 4}, end: Position{Offset: 4, Line: 1, Column: 5}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				token, err := New([]byte(tt.source)).Next()
				if err != nil {
					t.Fatalf("Next(): %v", err)
				}
				if token.Kind != Integer || token.Value != int64(7) || token.Start != tt.want || token.End != tt.end {
					t.Fatalf("token = %#v, want integer 7 at %#v..%#v", token, tt.want, tt.end)
				}
			})
		}
	})

	t.Run("literal string line endings", func(t *testing.T) {
		tests := []struct {
			name        string
			source      string
			value       string
			stringEnd   Position
			numberStart Position
		}{
			{name: "CR", source: "(a\rb) 7", value: "a\nb", stringEnd: Position{Offset: 5, Line: 2, Column: 3}, numberStart: Position{Offset: 6, Line: 2, Column: 4}},
			{name: "LF", source: "(a\nb) 7", value: "a\nb", stringEnd: Position{Offset: 5, Line: 2, Column: 3}, numberStart: Position{Offset: 6, Line: 2, Column: 4}},
			{name: "CRLF", source: "(a\r\nb) 7", value: "a\nb", stringEnd: Position{Offset: 6, Line: 2, Column: 3}, numberStart: Position{Offset: 7, Line: 2, Column: 4}},
			{name: "escaped CRLF continuation", source: "(a\\\r\nb) 7", value: "ab", stringEnd: Position{Offset: 7, Line: 2, Column: 3}, numberStart: Position{Offset: 8, Line: 2, Column: 4}},
			{name: "escaped LF continuation", source: "(a\\\nb) 7", value: "ab", stringEnd: Position{Offset: 6, Line: 2, Column: 3}, numberStart: Position{Offset: 7, Line: 2, Column: 4}},
			{name: "escaped CR line continuation", source: "(a\\\rb) 7", value: "ab", stringEnd: Position{Offset: 6, Line: 2, Column: 3}, numberStart: Position{Offset: 7, Line: 2, Column: 4}},
			{name: "escaped r letter produces CR data", source: "(a\\rb) 7", value: "a\rb", stringEnd: Position{Offset: 6, Line: 1, Column: 7}, numberStart: Position{Offset: 7, Line: 1, Column: 8}},
			{name: "escaped CR then independent CR", source: "(a\\r\rb) 7", value: "a\r\nb", stringEnd: Position{Offset: 7, Line: 2, Column: 3}, numberStart: Position{Offset: 8, Line: 2, Column: 4}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				l := New([]byte(tt.source))
				str, err := l.Next()
				if err != nil {
					t.Fatalf("string Next(): %v", err)
				}
				if str.Kind != String || str.Value != tt.value || str.End != tt.stringEnd {
					t.Fatalf("string token = %#v, want value %q and end %#v", str, tt.value, tt.stringEnd)
				}
				number, err := l.Next()
				if err != nil {
					t.Fatalf("trailing integer Next(): %v", err)
				}
				if number.Kind != Integer || number.Value != int64(7) || number.Start != tt.numberStart {
					t.Fatalf("trailing token = %#v, want integer 7 at %#v", number, tt.numberStart)
				}
			})
		}
	})

	t.Run("binary string payload line endings", func(t *testing.T) {
		tests := []struct {
			name        string
			payload     []byte
			wantEnd     Position
			numberStart Position
		}{
			{name: "CR", payload: []byte{'a', '\r'}, wantEnd: Position{Offset: 4, Line: 2, Column: 1}, numberStart: Position{Offset: 4, Line: 2, Column: 1}},
			{name: "LF", payload: []byte{'a', '\n'}, wantEnd: Position{Offset: 4, Line: 2, Column: 1}, numberStart: Position{Offset: 4, Line: 2, Column: 1}},
			{name: "CRLF within payload", payload: []byte{'a', '\r', '\n', 'b'}, wantEnd: Position{Offset: 6, Line: 2, Column: 2}, numberStart: Position{Offset: 6, Line: 2, Column: 2}},
			{name: "CRLF split at payload boundary", payload: []byte{'a', '\r'}, wantEnd: Position{Offset: 4, Line: 2, Column: 1}, numberStart: Position{Offset: 5, Line: 2, Column: 1}},
		}
		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				source := []byte{142, byte(len(tt.payload))}
				source = append(source, tt.payload...)
				if tt.name == "CRLF split at payload boundary" {
					source = append(source, '\n')
				}
				source = append(source, '7')

				l := New(source)
				binaryToken, err := l.Next()
				if err != nil {
					t.Fatalf("binary string Next(): %v", err)
				}
				if binaryToken.Kind != String || binaryToken.End != tt.wantEnd {
					t.Fatalf("binary token = %#v, want String ending at %#v", binaryToken, tt.wantEnd)
				}
				number, err := l.Next()
				if err != nil {
					t.Fatalf("trailing integer Next(): %v", err)
				}
				if number.Kind != Integer || number.Value != int64(7) || number.Start != tt.numberStart {
					t.Fatalf("trailing token = %#v, want integer 7 at %#v", number, tt.numberStart)
				}
			})
		}
	})
}

func TestLexBinaryTokenTruncationAndStreamContinuity(t *testing.T) {
	bosPayload := bosObject(1, 0, 7, false)
	binaryFixtures := []struct {
		name   string
		source []byte
		kind   Kind
	}{
		{name: "bos-big-endian", source: bosNormal(128, 1, bosPayload, false), kind: BinaryObjectSequence},
		{name: "bos-little-endian", source: bosNormal(129, 1, bosObject(1, 0, 7, true), true), kind: BinaryObjectSequence},
		{name: "bos-native-real-big-endian", source: bosNormal(130, 1, bosPayload, false), kind: BinaryObjectSequence},
		{name: "bos-native-real-little-endian", source: bosNormal(131, 1, bosObject(1, 0, 7, true), true), kind: BinaryObjectSequence},
		{name: "int32-big-endian", source: []byte{132, 0, 0, 0, 7}, kind: Integer},
		{name: "int32-little-endian", source: []byte{133, 7, 0, 0, 0}, kind: Integer},
		{name: "int16-big-endian", source: []byte{134, 0, 7}, kind: Integer},
		{name: "int16-little-endian", source: []byte{135, 7, 0}, kind: Integer},
		{name: "int8", source: []byte{136, 7}, kind: Integer},
		{name: "fixed32", source: []byte{137, 0, 0, 0, 0, 7}, kind: Integer},
		{name: "real32-big-endian", source: []byte{138, 0x3f, 0x80, 0, 0}, kind: Real},
		{name: "real32-little-endian", source: []byte{139, 0, 0, 0x80, 0x3f}, kind: Real},
		{name: "real32-native", source: append([]byte{140}, nativeFloat32Bytes(1)...), kind: Real},
		{name: "boolean", source: []byte{141, 1}, kind: Boolean},
		{name: "short-string", source: []byte{142, 1, 'x'}, kind: String},
		{name: "long-string-big-endian", source: []byte{143, 0, 1, 'x'}, kind: String},
		{name: "long-string-little-endian", source: []byte{144, 1, 0, 'x'}, kind: String},
		{name: "system-name-literal", source: []byte{145, 1}, kind: EncodedName},
		{name: "system-name-executable", source: []byte{146, 1}, kind: EncodedName},
		{name: "homogeneous-number-array", source: []byte{149, 0, 0, 1, 0, 0, 0, 7}, kind: HomogeneousNumberArray},
	}

	for _, fixture := range binaryFixtures {
		t.Run(fixture.name, func(t *testing.T) {
			t.Run("every non-empty truncation reports the same first error", func(t *testing.T) {
				for end := 1; end < len(fixture.source); end++ {
					truncated := append([]byte(nil), fixture.source[:end]...)
					_, allErr := New(truncated).All()
					l := New(truncated)
					_, nextErr := l.Next()
					if allErr == nil || nextErr == nil {
						t.Fatalf("prefix length %d: All() error = %v, Next() error = %v; both want errors", end, allErr, nextErr)
					}
					allLexErr, allOK := allErr.(*LexError)
					nextLexErr, nextOK := nextErr.(*LexError)
					if !allOK || !nextOK {
						t.Fatalf("prefix length %d: error types are %T and %T, want *LexError", end, allErr, nextErr)
					}
					if *allLexErr != *nextLexErr {
						t.Fatalf("prefix length %d: All() error %#v differs from Next() error %#v", end, allLexErr, nextLexErr)
					}
					if allLexErr.Position.Offset != 0 {
						t.Fatalf("prefix length %d: error origin = %#v, want token start offset 0", end, allLexErr.Position)
					}
					if l.off < 0 || l.off > len(truncated) {
						t.Fatalf("prefix length %d: lexer cursor = %d, outside input bounds", end, l.off)
					}
				}
			})

			t.Run("complete token composes with following integer", func(t *testing.T) {
				source := append(append([]byte(nil), fixture.source...), '4', '2')
				tokens, err := New(source).All()
				if err != nil {
					t.Fatalf("All(): %v", err)
				}
				if len(tokens) != 3 {
					t.Fatalf("token count = %d, want binary token, integer, EOF: %#v", len(tokens), tokens)
				}
				if tokens[0].Kind != fixture.kind || tokens[0].Start.Offset != 0 ||
					tokens[0].End.Offset != len(fixture.source) {
					t.Fatalf("binary token = %#v, want kind %s and span 0..%d", tokens[0], fixture.kind, len(fixture.source))
				}
				if tokens[1].Kind != Integer || tokens[1].Value != int64(42) ||
					tokens[1].Start.Offset != len(fixture.source) ||
					tokens[1].End.Offset != len(source) {
					t.Fatalf("following token = %#v, want integer 42 at %d..%d", tokens[1], len(fixture.source), len(source))
				}
				if tokens[2].Kind != EOF || tokens[2].Start.Offset != len(source) {
					t.Fatalf("EOF token = %#v, want offset %d", tokens[2], len(source))
				}
			})
		})
	}

	t.Run("unsupported and unassigned introducers are explicit errors", func(t *testing.T) {
		for typ := byte(147); typ <= 159; typ++ {
			t.Run(fmt.Sprintf("type-%d", typ), func(t *testing.T) {
				source := []byte{typ, '4', '2'}
				_, allErr := New(source).All()
				lexer := New(source)
				_, nextErr := lexer.Next()
				if allErr == nil || nextErr == nil {
					t.Fatalf("type %d: All() error = %v, Next() error = %v; want errors", typ, allErr, nextErr)
				}
				allLexErr, allOK := allErr.(*LexError)
				nextLexErr, nextOK := nextErr.(*LexError)
				if !allOK || !nextOK || *allLexErr != *nextLexErr {
					t.Fatalf("type %d: All() error %#v and Next() error %#v must be equal *LexError values", typ, allErr, nextErr)
				}
				if allLexErr.Position.Offset != 0 {
					t.Fatalf("type %d: error position = %#v, want offset 0", typ, allLexErr.Position)
				}
				switch typ {
				case 147, 148:
					if !strings.Contains(allLexErr.Message, "unsupported") {
						t.Fatalf("type %d: message = %q, want unsupported marker", typ, allLexErr.Message)
					}
				case 149:
					// Type 149 is the supported homogeneous-number-array token.
					// The following two bytes leave its three-byte header truncated.
					if !strings.Contains(allLexErr.Message, "truncated") {
						t.Fatalf("type %d: message = %q, want truncated-header marker", typ, allLexErr.Message)
					}
				default:
					if !strings.Contains(allLexErr.Message, "unassigned") {
						t.Fatalf("type %d: message = %q, want unassigned marker", typ, allLexErr.Message)
					}
				}

				recovery, recoveryErr := lexer.Next()
				if recoveryErr != nil {
					t.Fatalf("type %d: Next() after error: %v", typ, recoveryErr)
				}
				if recovery.Kind != Integer || recovery.Value != int64(42) ||
					recovery.Start.Offset != 1 || recovery.End.Offset != 3 {
					t.Fatalf("type %d: recovery token = %#v, want integer 42 at offsets 1..3", typ, recovery)
				}
				eof, eofErr := lexer.Next()
				if eofErr != nil || eof.Kind != EOF || eof.Start.Offset != len(source) {
					t.Errorf("type %d: EOF = %#v, error = %v; want EOF at %d", typ, eof, eofErr, len(source))
				}
			})
		}
	})
}

func nativeFloat32Bytes(value float32) []byte {
	out := make([]byte, 4)
	binary.NativeEndian.PutUint32(out, math.Float32bits(value))
	return out
}

func TestLexBOSObjectExecutableAttributeMatrix(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{name: "big-endian", tokenType: 128},
		{name: "little-endian", tokenType: 129, little: true},
		{name: "big-endian-native-real", tokenType: 130},
		{name: "little-endian-native-real", tokenType: 131, little: true},
	}
	objectTypes := []byte{0, 1, 2, 3, 4, 5, 6, 9, 10}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			var payload []byte
			type expectedObject struct {
				kind       byte
				executable bool
				value      any
			}
			var expected []expectedObject

			for _, objectType := range objectTypes {
				for _, executable := range []bool{false, true} {
					var length uint16
					var raw uint32
					var want any
					switch objectType {
					case 0, 10:
						want = nil
					case 1:
						raw, want = 42, int64(42)
					case 2:
						length, raw, want = 1, 6, float64(3)
					case 3:
						length, raw = 0xffff, 7
						want = EncodedSystemName{Index: 7, Literal: !executable}
					case 4:
						raw, want = 1, true
					case 5:
						raw, want = 0xffffffff, ""
					case 6:
						length, raw = 0xffff, 7
						want = EncodedSystemName{Index: 7, Literal: false}
					case 9:
						length, raw = 0, 0xffffffff
						want = BinaryArrayReference{}
					}

					record := bosObject(objectType, length, raw, encoding.little)
					// The executable attribute is the high bit of the first
					// byte. The second byte is reserved for the single-object
					// structured-output tag and MUST be zero in this multi-object
					// top-level array (PLRM 3rd ed., §3.14).
					if executable {
						record[0] |= 0x80
					}
					record[1] = 0
					if record[1] != 0 {
						t.Fatalf("object %d reserved tag byte = %#x, want zero", len(expected), record[1])
					}
					payload = append(payload, record...)
					expected = append(expected, expectedObject{
						kind: objectType, executable: executable, value: want,
					})
				}
			}

			source := bosNormal(encoding.tokenType, byte(len(expected)), payload, encoding.little)
			tokens, err := New(source).All()
			if err != nil {
				t.Fatalf("decode object attribute matrix: %v", err)
			}
			if len(tokens) != 2 || tokens[0].Kind != BinaryObjectSequence || tokens[1].Kind != EOF {
				t.Fatalf("tokens = %#v, want BOS and EOF", tokens)
			}
			seq, ok := tokens[0].Value.(*BinaryObjectSequenceData)
			if !ok {
				t.Fatalf("BOS value type = %T, want *BinaryObjectSequenceData", tokens[0].Value)
			}
			if seq.TopLevelCount != len(expected) || len(seq.Objects) != len(expected) {
				t.Fatalf("BOS counts = top-level %d, records %d; want %d", seq.TopLevelCount, len(seq.Objects), len(expected))
			}
			if seq.Tag != 0 {
				t.Fatalf("BOS tag = %#x, want zero for a multi-object root", seq.Tag)
			}
			for i, want := range expected {
				got := seq.Objects[i]
				if got.Type != want.kind || got.Executable != want.executable {
					t.Errorf("object %d attributes = type %d executable %t; want type %d executable %t",
						i, got.Type, got.Executable, want.kind, want.executable)
				}
				if !reflect.DeepEqual(got.Value, want.value) {
					t.Errorf("object %d value = %#v, want %#v", i, got.Value, want.value)
				}
			}
		})
	}
}

func TestLexBOSNonMonotonicCharacterDataOffsets(t *testing.T) {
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
			// Record zero points to the later bytes ("cd"), while record one
			// points backwards to the earlier bytes ("ab"). Record two is an
			// ordinary integer and must still be included in the record area.
			payload := bosObject(5, 2, 26, encoding.little)
			payload = append(payload, bosObject(3, 2, 24, encoding.little)...)
			payload = append(payload, bosObject(1, 0, 73, encoding.little)...)
			payload = append(payload, []byte("abcd")...)

			bos := bosNormal(encoding.tokenType, 3, payload, encoding.little)
			source := append(append([]byte(nil), bos...), '4', '2')
			tokens, err := New(source).All()
			if err != nil {
				t.Fatalf("decode non-monotonic character-data offsets: %v", err)
			}
			if len(tokens) != 3 {
				t.Fatalf("token count = %d, want BOS, integer, EOF", len(tokens))
			}
			if tokens[0].Kind != BinaryObjectSequence || tokens[0].Start.Offset != 0 ||
				tokens[0].End.Offset != len(bos) {
				t.Fatalf("BOS token = %#v, want span 0..%d", tokens[0], len(bos))
			}
			seq, ok := tokens[0].Value.(*BinaryObjectSequenceData)
			if !ok {
				t.Fatalf("BOS value type = %T", tokens[0].Value)
			}
			if len(seq.Objects) != 3 || seq.TopLevelCount != 3 {
				t.Fatalf("BOS counts = records %d, top-level %d; want 3 and 3", len(seq.Objects), seq.TopLevelCount)
			}
			if seq.Objects[0].Value != "cd" || seq.Objects[1].Value != "ab" ||
				seq.Objects[2].Value != int64(73) {
				t.Fatalf("decoded objects = %#v, want cd, ab, 73", seq.Objects)
			}
			if tokens[1].Kind != Integer || tokens[1].Value != int64(42) ||
				tokens[1].Start.Offset != len(bos) || tokens[1].End.Offset != len(source) {
				t.Fatalf("following token = %#v, want integer 42 at %d..%d", tokens[1], len(bos), len(source))
			}
			if tokens[2].Kind != EOF || tokens[2].Start.Offset != len(source) {
				t.Fatalf("EOF = %#v, want offset %d", tokens[2], len(source))
			}

			// The last referenced byte is exactly the final byte of the BOS
			// payload. This confirms that no sentinel or trailing padding is
			// required after character data.
			finalBytePayload := bosObject(5, 1, 8, encoding.little)
			finalBytePayload = append(finalBytePayload, []byte("z")...)
			finalByteTokens, err := New(bosNormal(encoding.tokenType, 1, finalBytePayload, encoding.little)).All()
			if err != nil {
				t.Fatalf("decode character data ending at payload boundary: %v", err)
			}
			got := finalByteTokens[0].Value.(*BinaryObjectSequenceData).Objects[0].Value
			if got != "z" {
				t.Fatalf("final-byte string = %#v, want z", got)
			}
		})
	}
}

func TestLexBOSMultipleEmptyValuesWithPopulatedCharacterData(t *testing.T) {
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
			// The first three records carry no character data. Their offsets
			// must not move the record/data boundary or constrain the later
			// non-empty name and string records.
			payload := bosObject(5, 0, 0xffffffff, encoding.little)
			payload = append(payload, bosObject(5, 0, 1, encoding.little)...)
			payload = append(payload, bosObject(9, 0, 0xfffffffe, encoding.little)...)
			payload = append(payload, bosObject(3, 2, 40, encoding.little)...)
			payload = append(payload, bosObject(5, 3, 42, encoding.little)...)
			payload = append(payload, []byte("abcde")...)

			source := bosNormal(encoding.tokenType, 5, payload, encoding.little)
			allTokens, err := New(source).All()
			if err != nil {
				t.Fatalf("All() mixed empty/populated values: %v", err)
			}
			if len(allTokens) != 2 || allTokens[0].Kind != BinaryObjectSequence || allTokens[1].Kind != EOF {
				t.Fatalf("All() tokens = %#v, want BOS followed by EOF", allTokens)
			}

			seq, ok := allTokens[0].Value.(*BinaryObjectSequenceData)
			if !ok {
				t.Fatalf("BOS value type = %T, want *BinaryObjectSequenceData", allTokens[0].Value)
			}
			if len(seq.Objects) != 5 || seq.TopLevelCount != 5 {
				t.Fatalf("object counts = records %d, top-level %d; want 5 and 5", len(seq.Objects), seq.TopLevelCount)
			}
			if seq.Objects[0].Value != "" || seq.Objects[1].Value != "" {
				t.Errorf("empty strings = %#v and %#v; want empty strings", seq.Objects[0].Value, seq.Objects[1].Value)
			}
			if got, ok := seq.Objects[2].Value.(BinaryArrayReference); !ok || got != (BinaryArrayReference{}) {
				t.Errorf("empty array = %#v, want zero-value BinaryArrayReference", seq.Objects[2].Value)
			}
			if seq.Objects[3].Value != "ab" || seq.Objects[4].Value != "cde" {
				t.Errorf("populated values = %#v and %#v, want ab and cde", seq.Objects[3].Value, seq.Objects[4].Value)
			}
			if allTokens[0].Start.Offset != 0 || allTokens[0].End.Offset != len(source) ||
				allTokens[1].Start.Offset != len(source) {
				t.Errorf("All() token boundaries = BOS %d..%d, EOF %d; want 0..%d and %d",
					allTokens[0].Start.Offset, allTokens[0].End.Offset, allTokens[1].Start.Offset, len(source), len(source))
			}

			lexer := New(source)
			bosToken, err := lexer.Next()
			if err != nil {
				t.Fatalf("first Next(): %v", err)
			}
			nextEOF, err := lexer.Next()
			if err != nil {
				t.Fatalf("second Next(): %v", err)
			}
			if bosToken.Kind != allTokens[0].Kind || bosToken.Start != allTokens[0].Start ||
				bosToken.End != allTokens[0].End {
				t.Errorf("Next() BOS token boundaries differ from All(): %#v vs %#v", bosToken, allTokens[0])
			}
			nextSeq, ok := bosToken.Value.(*BinaryObjectSequenceData)
			if !ok || len(nextSeq.Objects) != len(seq.Objects) {
				t.Fatalf("Next() BOS object sequence = %#v, want %d objects", bosToken.Value, len(seq.Objects))
			}
			for i := range seq.Objects {
				if nextSeq.Objects[i].Type != seq.Objects[i].Type ||
					nextSeq.Objects[i].Length != seq.Objects[i].Length ||
					fmt.Sprint(nextSeq.Objects[i].Value) != fmt.Sprint(seq.Objects[i].Value) {
					t.Errorf("object %d differs between All() and Next(): %#v vs %#v",
						i, seq.Objects[i], nextSeq.Objects[i])
				}
			}
			if nextEOF.Kind != EOF || nextEOF.Start.Offset != allTokens[1].Start.Offset {
				t.Errorf("Next() EOF = %#v, want EOF at offset %d", nextEOF, allTokens[1].Start.Offset)
			}
		})
	}
}

func TestLexBOSCharacterDataErrorsPreserveHeaderCursorAcrossVariants(t *testing.T) {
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
			for _, invalid := range []struct {
				name       string
				recordCode byte
				want       string
			}{
				{name: "string-offset", recordCode: 5, want: "string offset is outside sequence bounds"},
				{name: "name-offset", recordCode: 3, want: "name offset is outside sequence bounds"},
			} {
				t.Run(invalid.name, func(t *testing.T) {
					var messages []string
					for _, extended := range []bool{false, true} {
						headerName := "normal"
						headerSize := 4
						payload := bosObject(invalid.recordCode, 1, 0xffffffff, encoding.little)
						var source []byte
						if !extended {
							source = bosNormal(encoding.tokenType, 1, payload, encoding.little)
						} else {
							headerName = "extended"
							headerSize = 8
							source = []byte{encoding.tokenType, 0, 0, 1, 0, 0, 0, 0}
							if encoding.little {
								binary.LittleEndian.PutUint16(source[2:4], 1)
								binary.LittleEndian.PutUint32(source[4:8], uint32(headerSize+len(payload)))
							} else {
								binary.BigEndian.PutUint16(source[2:4], 1)
								binary.BigEndian.PutUint32(source[4:8], uint32(headerSize+len(payload)))
							}
							source = append(source, payload...)
						}
						t.Run(headerName, func(t *testing.T) {
							lexer := New(source)
							_, err := lexer.Next()
							lexErr, ok := err.(*LexError)
							if !ok {
								t.Fatalf("Next() error = %T %v, want *LexError", err, err)
							}
							if !strings.Contains(lexErr.Message, invalid.want) {
								t.Fatalf("error message = %q, want %q", lexErr.Message, invalid.want)
							}
							if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
								t.Errorf("error position = %+v, want BOS start", lexErr.Position)
							}
							if lexer.off != headerSize ||
								lexer.position() != (Position{Offset: headerSize, Line: 1, Column: headerSize + 1}) {
								t.Fatalf("cursor after failure = %d / %+v, want header boundary %d",
									lexer.off, lexer.position(), headerSize)
							}
							messages = append(messages, lexErr.Message)

							// A subsequent read must start at the preserved payload
							// boundary, not after the malformed BOS payload.
							_, nextErr := lexer.Next()
							if nextErr != nil {
								var nextLexErr *LexError
								if errors.As(nextErr, &nextLexErr) && nextLexErr.Position.Offset != headerSize {
									t.Errorf("next error position = %+v, want payload boundary %d",
										nextLexErr.Position, headerSize)
								}
							}
						})
					}
					if len(messages) == 2 && messages[0] != messages[1] {
						t.Errorf("normal/extended diagnostics differ: %q vs %q", messages[0], messages[1])
					}
				})
			}
		})
	}
}

func TestLexBOSPartialRecordBoundaryAllNextParity(t *testing.T) {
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
			// No string data is referenced, so the entire payload is the
			// object-record area. One trailing byte must not be accepted as a
			// partial second record.
			payload := bosObject(1, 0, 0, encoding.little)
			payload = append(payload, 0)

			for _, extended := range []bool{false, true} {
				headerName := "normal-header"
				headerSize := 4
				source := bosNormal(encoding.tokenType, 1, payload, encoding.little)
				if extended {
					headerName = "extended-header"
					headerSize = 8
					source = []byte{encoding.tokenType, 0, 0, 0, 0, 0, 0, 0}
					if encoding.little {
						binary.LittleEndian.PutUint16(source[2:4], 1)
						binary.LittleEndian.PutUint32(source[4:8], uint32(headerSize+len(payload)))
					} else {
						binary.BigEndian.PutUint16(source[2:4], 1)
						binary.BigEndian.PutUint32(source[4:8], uint32(headerSize+len(payload)))
					}
					source = append(source, payload...)
				}

				t.Run(headerName, func(t *testing.T) {
					nextLexer := New(source)
					_, nextErr := nextLexer.Next()
					var nextLexErr *LexError
					if !errors.As(nextErr, &nextLexErr) {
						t.Fatalf("Next() error = %T %v, want *LexError", nextErr, nextErr)
					}
					if !strings.Contains(nextLexErr.Message, "object-record region boundary is not 8-byte aligned") {
						t.Fatalf("Next() message = %q, want partial-record boundary error", nextLexErr.Message)
					}
					if nextLexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
						t.Errorf("Next() error position = %+v, want BOS start", nextLexErr.Position)
					}
					if nextLexer.off != headerSize || nextLexer.position() != (Position{
						Offset: headerSize, Line: 1, Column: headerSize + 1,
					}) {
						t.Fatalf("Next() cursor = %d / %+v, want header boundary %d",
							nextLexer.off, nextLexer.position(), headerSize)
					}

					allLexer := New(source)
					allTokens, allErr := allLexer.All()
					var allLexErr *LexError
					if !errors.As(allErr, &allLexErr) {
						t.Fatalf("All() error = %T %v, want *LexError", allErr, allErr)
					}
					if allTokens != nil {
						t.Fatalf("All() tokens = %#v, want nil on lexical error", allTokens)
					}
					if allLexErr.Message != nextLexErr.Message || allLexErr.Position != nextLexErr.Position {
						t.Errorf("All()/Next() diagnostics differ: All=%+v, Next=%+v", allLexErr, nextLexErr)
					}
					if allLexer.off != headerSize || allLexer.position() != nextLexer.position() {
						t.Errorf("All() cursor = %d / %+v, Next() cursor = %d / %+v",
							allLexer.off, allLexer.position(), nextLexer.off, nextLexer.position())
					}
				})
			}
		})
	}
}

func TestLexBOSValidCharacterDataIntervalMatrix(t *testing.T) {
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
			tests := []struct {
				name    string
				records [][]byte
				data    []byte
				want    []any
			}{
				{
					name: "first-byte-shared-by-name-and-string",
					records: [][]byte{
						bosObject(5, 1, 16, encoding.little),
						bosObject(3, 1, 16, encoding.little),
					},
					data: []byte("abc"),
					want: []any{"a", "a"},
				},
				{
					name: "final-byte-exact-end",
					records: [][]byte{
						bosObject(5, 3, 16, encoding.little),
						bosObject(3, 3, 16, encoding.little),
					},
					data: []byte("abc"),
					want: []any{"abc", "abc"},
				},
				{
					name: "distinct-ranges-share-end",
					records: [][]byte{
						bosObject(5, 3, 16, encoding.little),
						bosObject(3, 2, 17, encoding.little),
					},
					data: []byte("abc"),
					want: []any{"abc", "bc"},
				},
				{
					name: "name-range-contained-in-string",
					records: [][]byte{
						bosObject(5, 4, 16, encoding.little),
						bosObject(3, 2, 17, encoding.little),
					},
					data: []byte("abcd"),
					want: []any{"abcd", "bc"},
				},
				{
					name: "empty-values-ignore-extreme-offsets",
					records: [][]byte{
						bosObject(5, 0, 0xffffffff, encoding.little),
						bosObject(9, 0, 0xffffffff, encoding.little),
						bosObject(3, 2, 32, encoding.little),
						bosObject(5, 2, 33, encoding.little),
					},
					data: []byte("abc"),
					want: []any{"", BinaryArrayReference{}, "ab", "bc"},
				},
			}

			for _, tt := range tests {
				t.Run(tt.name, func(t *testing.T) {
					var payload []byte
					for _, record := range tt.records {
						payload = append(payload, record...)
					}
					payload = append(payload, tt.data...)
					topCount := byte(len(tt.records))
					trailing := []byte{132, 0, 0, 0, 42}

					for _, extended := range []bool{false, true} {
						headerName := "normal-header"
						source := bosNormal(encoding.tokenType, topCount, payload, encoding.little)
						if extended {
							headerName = "extended-header"
							source = []byte{encoding.tokenType, 0, 0, 0, 0, 0, 0, 0}
							if encoding.little {
								binary.LittleEndian.PutUint16(source[2:4], uint16(len(tt.records)))
								binary.LittleEndian.PutUint32(source[4:8], uint32(8+len(payload)))
							} else {
								binary.BigEndian.PutUint16(source[2:4], uint16(len(tt.records)))
								binary.BigEndian.PutUint32(source[4:8], uint32(8+len(payload)))
							}
							source = append(source, payload...)
						}
						source = append(source, trailing...)

						t.Run(headerName, func(t *testing.T) {
							allTokens, allErr := New(source).All()
							if allErr != nil {
								t.Fatalf("All() error = %v", allErr)
							}
							if len(allTokens) != 3 || allTokens[0].Kind != BinaryObjectSequence ||
								allTokens[1].Kind != Integer || allTokens[1].Value != int64(42) ||
								allTokens[2].Kind != EOF {
								t.Fatalf("All() tokens = %#v, want BOS, Integer(42), EOF", allTokens)
							}
							seq, ok := allTokens[0].Value.(*BinaryObjectSequenceData)
							if !ok || len(seq.Objects) != len(tt.want) {
								t.Fatalf("BOS value = %#v, want %d decoded objects", allTokens[0].Value, len(tt.want))
							}
							for i, want := range tt.want {
								if !reflect.DeepEqual(seq.Objects[i].Value, want) {
									t.Errorf("object %d value = %#v, want %#v", i, seq.Objects[i].Value, want)
								}
							}
							if allTokens[1].Start.Offset != allTokens[0].End.Offset {
								t.Errorf("trailing integer starts at %d, BOS ends at %d",
									allTokens[1].Start.Offset, allTokens[0].End.Offset)
							}

							nextLexer := New(source)
							var nextTokens []Token
							for {
								token, err := nextLexer.Next()
								if err != nil {
									t.Fatalf("repeated Next() error: %v", err)
								}
								nextTokens = append(nextTokens, token)
								if token.Kind == EOF {
									break
								}
							}
							if !reflect.DeepEqual(nextTokens, allTokens) {
								t.Errorf("repeated Next() tokens differ from All():\nNext: %#v\nAll:  %#v",
									nextTokens, allTokens)
							}
						})
					}
				})
			}
		})
	}
}

func TestLexBOSEmptyArrayObjectSequenceHeaderBoundaries(t *testing.T) {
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
			for _, extended := range []bool{false, true} {
				headerName := "normal-header"
				var source []byte
				headerSize := 4
				if extended {
					headerName = "extended-header"
					headerSize = 8
					source = []byte{encoding.tokenType, 0, 0, 0, 0, 0, 0, 0}
					if encoding.little {
						binary.LittleEndian.PutUint16(source[2:4], 1)
						binary.LittleEndian.PutUint32(source[4:8], 16)
					} else {
						binary.BigEndian.PutUint16(source[2:4], 1)
						binary.BigEndian.PutUint32(source[4:8], 16)
					}
				} else {
					source = bosNormal(encoding.tokenType, 1, bosObject(9, 0, 0xffffffff, encoding.little), encoding.little)
				}
				if extended {
					source = append(source, bosObject(9, 0, 0xffffffff, encoding.little)...)
				}
				source = append(source, 132, 0, 0, 0, 42)

				t.Run(headerName, func(t *testing.T) {
					allTokens, err := New(source).All()
					if err != nil {
						t.Fatalf("All() error = %v", err)
					}
					if len(allTokens) != 3 {
						t.Fatalf("All() returned %d tokens, want BOS, Integer, EOF", len(allTokens))
					}
					bos := allTokens[0]
					if bos.Kind != BinaryObjectSequence || bos.Start.Offset != 0 || bos.End.Offset != headerSize+8 {
						t.Fatalf("BOS token = %#v, want span [0,%d)", bos, headerSize)
					}
					sequence, ok := bos.Value.(*BinaryObjectSequenceData)
					if !ok {
						t.Fatalf("BOS value type = %T, want *BinaryObjectSequenceData", bos.Value)
					}
					if sequence.TokenType != encoding.tokenType || sequence.TopLevelCount != 1 ||
						sequence.TotalSize != headerSize+8 || len(sequence.Objects) != 1 || sequence.Objects[0].Value != (BinaryArrayReference{}) {
						t.Errorf("empty sequence metadata = %#v", sequence)
					}
					if allTokens[1].Kind != Integer || allTokens[1].Value != int64(42) ||
						allTokens[1].Start.Offset != headerSize+8 || allTokens[1].End.Offset != headerSize+13 {
						t.Errorf("trailing token = %#v, want Integer(42) at [%d,%d)",
							allTokens[1], headerSize+8, headerSize+13)
					}
					if allTokens[2].Kind != EOF || allTokens[2].Start.Offset != headerSize+13 ||
						allTokens[2].End.Offset != headerSize+13 {
						t.Errorf("EOF token = %#v, want offset %d", allTokens[2], headerSize+13)
					}

					nextLexer := New(source)
					var nextTokens []Token
					for {
						token, nextErr := nextLexer.Next()
						if nextErr != nil {
							t.Fatalf("repeated Next() error: %v", nextErr)
						}
						nextTokens = append(nextTokens, token)
						if token.Kind == EOF {
							break
						}
					}
					if !reflect.DeepEqual(nextTokens, allTokens) {
						t.Errorf("repeated Next() tokens differ from All():\nNext: %#v\nAll:  %#v",
							nextTokens, allTokens)
					}
				})
			}
		})
	}
}

func FuzzBOSReferenceFieldsDoNotPanic(f *testing.F) {
	// Seeds cover valid references, empty values with ignored offsets,
	// out-of-range character data, unaligned arrays, and record overlap.
	f.Add([]byte{1, 1, 0, 0, 0, 8, 0})
	f.Add([]byte{1, 1, 0xff, 0xff, 0xff, 0xff, 0})
	f.Add([]byte{2, 1, 0, 0, 0, 0, 0})
	f.Add([]byte{2, 1, 0, 0, 0, 1, 0})
	f.Add([]byte{1, 1, 0, 0, 0, 1, 0})
	f.Add([]byte{1, 0, 0, 0, 0, 0, 0})

	f.Fuzz(func(t *testing.T, input []byte) {
		// Keep the fuzz target cheap and prevent fuzz data from controlling
		// allocation sizes. The BOS character-data area is fixed at 16 bytes.
		var fields [7]byte
		copy(fields[:], input)
		kinds := [...]byte{3, 5, 9}
		kind := kinds[int(fields[0])%len(kinds)]
		length := uint16(fields[1])
		offset := binary.BigEndian.Uint32(fields[2:6])
		if fields[6]&1 != 0 {
			length = 0
		}
		data := []byte("abcdefgh")

		for _, encoding := range []struct {
			tokenType byte
			little    bool
		}{
			{tokenType: 128},
			{tokenType: 129, little: true},
			{tokenType: 130},
			{tokenType: 131, little: true},
		} {
			payload := bosObject(kind, length, offset, encoding.little)
			payload = append(payload, data...)
			for _, extended := range []bool{false, true} {
				var source []byte
				if extended {
					source = []byte{encoding.tokenType, 0, 0, 1, 0, 0, 0, 0}
					if encoding.little {
						binary.LittleEndian.PutUint32(source[4:8], uint32(8+len(payload)))
					} else {
						binary.BigEndian.PutUint32(source[4:8], uint32(8+len(payload)))
					}
					source = append(source, payload...)
				} else {
					source = bosNormal(encoding.tokenType, 1, payload, encoding.little)
				}

				// A panic in either public iteration API is a fuzz failure.
				lexer := New(source)
				_, _ = lexer.Next()
				_, _ = New(source).All()
			}
		}
	})
}

func FuzzBOSPublicAPIsHaveConsistentResults(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		{128},
		{128, 1, 0},
		{128, 1, 0, 12, 255, 0, 0, 0, 0, 0, 0, 0}, // undefined object type
		{128, 1, 0, 12, 1, 0, 0, 0, 0, 0, 0, 42, 132, 0, 0, 0, 7},
		{129, 0, 1, 0, 16, 0, 0, 0, 4, 0, 0, 0, 1, 0, 0, 0},
		{130, 1, 0, 12, 4, 0, 0, 0, 1, 0, 0, 0},
		{131, 0, 1, 0, 16, 0, 0, 0, 4, 0, 0, 0, 1, 0, 0, 0},
		{'4', '2', ' ', ')'},
		{'[', '1', ' ', '/', 'x', ']'},
	} {
		f.Add(seed)
	}

	// Valid one-record sequences across all BOS variants and both header forms.
	for _, encoding := range []struct {
		tokenType byte
		little    bool
	}{
		{tokenType: 128},
		{tokenType: 129, little: true},
		{tokenType: 130},
		{tokenType: 131, little: true},
	} {
		payload := bosObject(1, 0, 42, encoding.little)
		f.Add(bosNormal(encoding.tokenType, 1, payload, encoding.little))
		extended := make([]byte, 8)
		extended[0] = encoding.tokenType
		if encoding.little {
			binary.LittleEndian.PutUint16(extended[2:4], 1)
			binary.LittleEndian.PutUint32(extended[4:8], uint32(8+len(payload)))
		} else {
			binary.BigEndian.PutUint16(extended[2:4], 1)
			binary.BigEndian.PutUint32(extended[4:8], uint32(8+len(payload)))
		}
		f.Add(append(extended, payload...))
	}

	f.Fuzz(func(t *testing.T, source []byte) {
		// A hard cap keeps each fuzz iteration bounded, including pathological
		// inputs that contain many tiny tokens or oversized declared lengths.
		if len(source) > 512 {
			source = source[:512]
		}

		allTokens, allErr := New(source).All()
		nextLexer := New(source)
		var nextTokens []Token
		var nextErr error
		for steps := 0; steps <= len(source)+1; steps++ {
			var token Token
			token, nextErr = nextLexer.Next()
			if nextErr != nil {
				break
			}
			nextTokens = append(nextTokens, token)
			if token.Kind == EOF {
				break
			}
		}
		if nextErr == nil && (len(nextTokens) == 0 || nextTokens[len(nextTokens)-1].Kind != EOF) {
			t.Fatalf("repeated Next() did not reach EOF within bounded steps for %d input bytes", len(source))
		}

		if allErr == nil {
			if nextErr != nil {
				t.Fatalf("All() succeeded but repeated Next() failed: %v", nextErr)
			}
			if !reflect.DeepEqual(nextTokens, allTokens) {
				t.Fatalf("All()/Next() token streams differ:\nAll:  %#v\nNext: %#v", allTokens, nextTokens)
			}
			return
		}
		if nextErr == nil {
			t.Fatalf("All() failed (%v) but repeated Next() succeeded", allErr)
		}
		var allLexErr, nextLexErr *LexError
		if !errors.As(allErr, &allLexErr) || !errors.As(nextErr, &nextLexErr) {
			t.Fatalf("errors are not LexError values: All()=%T %v, Next()=%T %v", allErr, allErr, nextErr, nextErr)
		}
		if allLexErr.Position != nextLexErr.Position || allLexErr.Message != nextLexErr.Message {
			t.Fatalf("All()/Next() errors differ: All()=%+v, Next()=%+v", allLexErr, nextLexErr)
		}
	})
}

func FuzzLexerForwardProgressAndCursorInvariants(f *testing.F) {
	for _, seed := range [][]byte{
		{},
		[]byte("42 /name //immediate (string) <4142> <~z~>"),
		[]byte(")tail"),
		[]byte(">tail"),
		[]byte("(unterminated"),
		[]byte("<414"),
		[]byte("<~unterminated"),
		[]byte("% comment\r\n42"),
		[]byte("% comment\r42"),
		[]byte("% comment\n42"),
		[]byte("(a\r\nb) 7"),
		{128}, {128, 1}, {129, 0, 1}, {130, 1, 0}, {131, 0, 1},
		{132}, {133}, {134}, {135}, {136}, {137}, {138}, {139}, {140},
		{141}, {142}, {143}, {144}, {145}, {146}, {147}, {148}, {149},
		{150}, {151}, {152}, {153}, {154}, {155}, {156}, {157}, {158}, {159},
	} {
		f.Add(seed)
	}
	for tokenType := byte(128); tokenType <= 159; tokenType++ {
		f.Add([]byte{tokenType, 't', 'a', 'i', 'l'})
	}

	f.Fuzz(func(t *testing.T, input []byte) {
		if len(input) > 512 {
			input = input[:512]
		}
		l := New(input)
		var previousOffset int
		previousPosition := l.position()
		reachedEOF := false

		// Every successful non-EOF token and every recoverable error must
		// consume input. The bound turns a regression into a finite failure.
		for step := 0; step <= len(input)+2; step++ {
			beforeOffset := l.off
			token, err := l.Next()
			afterOffset := l.off
			afterPosition := l.position()

			if afterOffset < beforeOffset || afterOffset < previousOffset {
				t.Fatalf("cursor offset regressed: before=%d after=%d previous=%d", beforeOffset, afterOffset, previousOffset)
			}
			if afterPosition.Offset != afterOffset {
				t.Fatalf("position offset=%d disagrees with lexer offset=%d", afterPosition.Offset, afterOffset)
			}
			if afterPosition.Line < previousPosition.Line ||
				(afterPosition.Line == previousPosition.Line && afterPosition.Column < previousPosition.Column) {
				t.Fatalf("position regressed: previous=%+v current=%+v", previousPosition, afterPosition)
			}

			if err != nil {
				var lexErr *LexError
				if !errors.As(err, &lexErr) {
					t.Fatalf("Next() error type = %T (%v), want *LexError", err, err)
				}
				if afterOffset == beforeOffset && beforeOffset < len(input) {
					t.Fatalf("lexical error made no progress at offset %d for %d input bytes: %v", beforeOffset, len(input), err)
				}
			} else if token.Kind == EOF {
				if afterOffset != len(input) {
					t.Fatalf("EOF at offset %d, want input length %d", afterOffset, len(input))
				}
				repeated, repeatedErr := l.Next()
				if repeatedErr != nil || repeated != token {
					t.Fatalf("repeated EOF = %#v, %v; want stable %#v", repeated, repeatedErr, token)
				}
				reachedEOF = true
				break
			} else if afterOffset <= beforeOffset {
				t.Fatalf("non-EOF token %s made no progress at offset %d", token.Kind, beforeOffset)
			}

			previousOffset = afterOffset
			previousPosition = afterPosition
		}
		if !reachedEOF {
			t.Fatalf("lexer did not reach EOF within bounded calls: offset=%d input=%d", l.off, len(input))
		}
	})
}

// TestLexEveryRadixDigitBoundary checks the complete supported radix domain.
// Each base accepts its highest legal digit and rejects the first digit beyond
// that base, including the case-insensitive alphabetic digit range.
func TestLexEveryRadixDigitBoundary(t *testing.T) {
	digit := func(value int) byte {
		if value < 10 {
			return byte('0' + value)
		}
		return byte('a' + value - 10)
	}
	for base := 2; base <= 36; base++ {
		t.Run(fmt.Sprintf("base-%02d", base), func(t *testing.T) {
			valid := fmt.Sprintf("%d#%c", base, digit(base-1))
			got, ok := parseNumber(valid)
			if !ok || got != int64(base-1) {
				t.Fatalf("parseNumber(%q) = (%#v, %v), want (%d, true)", valid, got, ok, base-1)
			}
			if !numericSyntax(valid) {
				t.Fatalf("numericSyntax(%q) = false, want true", valid)
			}

			zero := fmt.Sprintf("%d#0", base)
			if got, ok := parseNumber(zero); !ok || got != int64(0) {
				t.Fatalf("parseNumber(%q) = (%#v, %v), want (0, true)", zero, got, ok)
			}

			upper := digit(base - 1)
			if upper >= 'a' {
				upper -= 'a' - 'A'
				uppercase := fmt.Sprintf("%d#%c", base, upper)
				if got, ok := parseNumber(uppercase); !ok || got != int64(base-1) {
					t.Fatalf("parseNumber(%q) = (%#v, %v), want (%d, true)", uppercase, got, ok, base-1)
				}
			}

			invalidDigit := byte('@')
			if base <= 35 {
				invalidDigit = digit(base)
			}
			invalid := fmt.Sprintf("%d#%02x%c", base, invalidDigit, invalidDigit)
			wantName := invalid
			if numericSyntax(invalid) {
				t.Fatalf("numericSyntax(%q) = true, want false", invalid)
			}
			tokens, err := New([]byte(invalid)).All()
			if err != nil {
				t.Fatalf("lex invalid radix lookalike %q: %v", invalid, err)
			}
			if len(tokens) != 2 || tokens[0].Kind != Name || tokens[0].Value != wantName || tokens[1].Kind != EOF {
				t.Fatalf("lex %q = %#v, want Name followed by EOF", invalid, tokens)
			}
		})
	}
}

// TestLexEveryLegalRadixDigitValue verifies each digit value in every supported
// base, including uppercase alphabetic spellings and positional accumulation.
func TestLexEveryLegalRadixDigitValue(t *testing.T) {
	digit := func(value int, uppercase bool) byte {
		if value < 10 {
			return byte('0' + value)
		}
		b := byte('a' + value - 10)
		if uppercase {
			b -= 'a' - 'A'
		}
		return b
	}
	for base := 2; base <= 36; base++ {
		for value := 0; value < base; value++ {
			t.Run(fmt.Sprintf("base-%02d/digit-%02d", base, value), func(t *testing.T) {
				source := fmt.Sprintf("%d#%c", base, digit(value, false))
				got, ok := parseNumber(source)
				if !ok || got != int64(value) {
					t.Fatalf("parseNumber(%q) = (%#v, %v), want (%d, true)", source, got, ok, value)
				}
				if value >= 10 {
					upper := fmt.Sprintf("%d#%c", base, digit(value, true))
					got, ok := parseNumber(upper)
					if !ok || got != int64(value) {
						t.Fatalf("parseNumber(%q) = (%#v, %v), want (%d, true)", upper, got, ok, value)
					}
				}
			})
		}

		highest := digit(base-1, false)
		source := fmt.Sprintf("%d#%c0", base, highest)
		want := int64((base - 1) * base)
		got, ok := parseNumber(source)
		if !ok || got != want {
			t.Errorf("parseNumber(%q) = (%#v, %v), want (%d, true)", source, got, ok, want)
		}
	}
}

func TestLexPromotedDecimalIntegerFloat64RoundingBoundaries(t *testing.T) {
	tests := []struct {
		name     string
		source   string
		kind     Kind
		wantInt  int64
		wantBits uint64
	}{
		{name: "int64-maximum-remains-integer", source: "9223372036854775807", kind: Integer, wantInt: math.MaxInt64},
		{name: "int64-minimum-remains-integer", source: "-9223372036854775808", kind: Integer, wantInt: math.MinInt64},
		{name: "positive-first-promoted", source: "9223372036854775808", kind: Real, wantBits: 0x43e0000000000000},
		{name: "positive-one-above-halfway-origin", source: "9223372036854775809", kind: Real, wantBits: 0x43e0000000000000},
		{name: "positive-halfway-ties-to-even", source: "9223372036854776832", kind: Real, wantBits: 0x43e0000000000000},
		{name: "positive-next-float", source: "9223372036854776833", kind: Real, wantBits: 0x43e0000000000001},
		{name: "negative-first-promoted", source: "-9223372036854775809", kind: Real, wantBits: 0xc3e0000000000000},
		{name: "negative-halfway-ties-to-even", source: "-9223372036854776832", kind: Real, wantBits: 0xc3e0000000000000},
		{name: "negative-next-float", source: "-9223372036854776833", kind: Real, wantBits: 0xc3e0000000000001},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := New([]byte(tt.source)).All()
			if err != nil {
				t.Fatalf("lex %q: %v", tt.source, err)
			}
			if len(tokens) != 2 || tokens[0].Kind != tt.kind {
				t.Fatalf("tokens = %#v, want first kind %s and EOF", tokens, tt.kind)
			}
			switch tt.kind {
			case Integer:
				got, ok := tokens[0].Value.(int64)
				if !ok || got != tt.wantInt {
					t.Fatalf("integer value = %#v (%T), want int64(%d)", tokens[0].Value, tokens[0].Value, tt.wantInt)
				}
			case Real:
				got, ok := tokens[0].Value.(float64)
				if !ok || math.Float64bits(got) != tt.wantBits {
					t.Fatalf("real value = %#v (%T), bits %#016x; want %#016x", tokens[0].Value, tokens[0].Value, math.Float64bits(got), tt.wantBits)
				}
			}
		})
	}
}

func TestLexDecimalExponentPaddingAndRangeBoundaries(t *testing.T) {
	tests := []struct {
		name   string
		source string
		want   float64
	}{
		{name: "long-zero-padded-positive-exponent", source: "1e" + strings.Repeat("0", 256) + "308", want: 1e308},
		{name: "long-zero-padded-negative-exponent", source: "1E-" + strings.Repeat("0", 256) + "2", want: 0.01},
		{name: "explicit-plus-and-zero-padding", source: ".125e+" + strings.Repeat("0", 128) + "2", want: 12.5},
		{name: "negative-mantissa-and-uppercase", source: "-1.25E+2", want: -125},
		{name: "maximum-finite-exponent-boundary", source: "1.7976931348623157E+308", want: math.MaxFloat64},
		{name: "minimum-subnormal-exponent-boundary", source: "4.9406564584124654e-324", want: math.SmallestNonzeroFloat64},
		{name: "negative-underflow-to-zero", source: "-1e-324", want: math.Copysign(0, -1)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := New([]byte(tt.source)).All()
			if err != nil {
				t.Fatalf("lex %q: %v", tt.source, err)
			}
			if len(tokens) != 2 || tokens[0].Kind != Real || tokens[1].Kind != EOF {
				t.Fatalf("tokens = %#v, want Real and EOF", tokens)
			}
			got, ok := tokens[0].Value.(float64)
			if !ok || math.Float64bits(got) != math.Float64bits(tt.want) {
				t.Fatalf("real value = %#v (%T), bits %#016x; want %#016x", tokens[0].Value, tokens[0].Value, math.Float64bits(got), math.Float64bits(tt.want))
			}
		})
	}
}

func TestLexDecimalExponentOverflowAndMalformedClassification(t *testing.T) {
	for _, source := range []string{"1e309", "1E+309", "-1e309", "9.99e999999999999999999999999999999999999"} {
		t.Run("overflow/"+source, func(t *testing.T) {
			_, err := New([]byte(source)).Next()
			lexErr, ok := err.(*LexError)
			if !ok {
				t.Fatalf("Next() error = %T (%v), want *LexError", err, err)
			}
			if lexErr.Message != "numeric value exceeds implementation range" {
				t.Fatalf("error message = %q, want numeric range diagnostic", lexErr.Message)
			}
			if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
				t.Fatalf("error position = %+v, want token start", lexErr.Position)
			}
		})
	}
	for _, source := range []string{"1e", "1e+", "1e-", "1E++2", "1e--2", ".e2", "1e2x"} {
		t.Run("malformed/"+source, func(t *testing.T) {
			tokens, err := New([]byte(source)).All()
			if err != nil {
				t.Fatalf("malformed numeric-like name %q: %v", source, err)
			}
			if len(tokens) != 2 || tokens[0].Kind != Name || tokens[0].Value != source {
				t.Fatalf("tokens = %#v, want Name %q and EOF", tokens, source)
			}
		})
	}
}

func TestLexAllDecimalExponentOverflowIsAtomicAndMatchesNext(t *testing.T) {
	tests := []struct {
		name         string
		source       string
		wantPosition Position
		wantPrefix   []Kind
	}{
		{
			name:         "overflow-at-input-start",
			source:       "1e309",
			wantPosition: Position{Offset: 0, Line: 1, Column: 1},
		},
		{
			name:         "positive-overflow-after-integer",
			source:       "7 1E+309",
			wantPosition: Position{Offset: 2, Line: 1, Column: 3},
			wantPrefix:   []Kind{Integer},
		},
		{
			name:         "negative-overflow-after-real-and-crlf",
			source:       "1.5\r\n-1e309",
			wantPosition: Position{Offset: 5, Line: 2, Column: 1},
			wantPrefix:   []Kind{Real},
		},
		{
			name:         "exponent-parser-range-after-integer",
			source:       "8 9.99e999999999999999999999999999999999999",
			wantPosition: Position{Offset: 2, Line: 1, Column: 3},
			wantPrefix:   []Kind{Integer},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			allLexer := New([]byte(tt.source))
			allTokens, allErr := allLexer.All()
			if allTokens != nil {
				t.Fatalf("All() tokens = %#v, want nil on numeric overflow", allTokens)
			}
			var allLexErr *LexError
			if !errors.As(allErr, &allLexErr) {
				t.Fatalf("All() error = %T (%v), want *LexError", allErr, allErr)
			}
			if allLexErr.Position != tt.wantPosition {
				t.Errorf("All() error position = %+v, want %+v", allLexErr.Position, tt.wantPosition)
			}
			if allLexErr.Message != "numeric value exceeds implementation range" {
				t.Errorf("All() error message = %q, want numeric range diagnostic", allLexErr.Message)
			}

			nextLexer := New([]byte(tt.source))
			var prefix []Token
			var nextErr error
			for steps := 0; steps <= len(tt.source); steps++ {
				var token Token
				token, nextErr = nextLexer.Next()
				if nextErr != nil {
					break
				}
				if token.Kind == EOF {
					t.Fatal("Next() reached EOF; want numeric overflow error")
				}
				prefix = append(prefix, token)
			}
			var nextLexErr *LexError
			if !errors.As(nextErr, &nextLexErr) {
				t.Fatalf("incremental Next() error = %T (%v), want *LexError", nextErr, nextErr)
			}
			if nextLexErr.Position != allLexErr.Position || nextLexErr.Message != allLexErr.Message {
				t.Errorf("All()/Next() errors differ: All=%+v, Next=%+v", allLexErr, nextLexErr)
			}
			if len(prefix) != len(tt.wantPrefix) {
				t.Fatalf("Next() prefix has %d tokens, want %d: %#v", len(prefix), len(tt.wantPrefix), prefix)
			}
			for i, wantKind := range tt.wantPrefix {
				if prefix[i].Kind != wantKind {
					t.Errorf("prefix token %d kind = %s, want %s", i, prefix[i].Kind, wantKind)
				}
			}
			if allLexer.off != nextLexer.off || allLexer.position() != nextLexer.position() {
				t.Errorf("All() cursor = %d / %+v, Next() cursor = %d / %+v",
					allLexer.off, allLexer.position(), nextLexer.off, nextLexer.position())
			}
			if allLexer.off != len(tt.source) {
				t.Errorf("cursor after overflow = %d, want consumed token end %d", allLexer.off, len(tt.source))
			}
		})
	}
}

func TestLexAllDecimalExponentOverflowPreservesFollowingTokens(t *testing.T) {
	tests := []struct {
		name            string
		source          string
		wantError       Position
		wantCursor      Position
		wantPrefix      []Kind
		wantSuffixKind  Kind
		wantSuffixValue any
		wantSuffixText  string
		wantSuffixStart Position
		wantSuffixEnd   Position
	}{
		{
			name:            "overflow-at-start-before-name",
			source:          "1e309 tail",
			wantError:       Position{Offset: 0, Line: 1, Column: 1},
			wantCursor:      Position{Offset: 5, Line: 1, Column: 6},
			wantSuffixKind:  Name,
			wantSuffixValue: "tail",
			wantSuffixText:  "tail",
			wantSuffixStart: Position{Offset: 6, Line: 1, Column: 7},
			wantSuffixEnd:   Position{Offset: 10, Line: 1, Column: 11},
		},
		{
			name:            "overflow-after-integer-before-literal-name",
			source:          "7 1E+309 /after",
			wantError:       Position{Offset: 2, Line: 1, Column: 3},
			wantCursor:      Position{Offset: 8, Line: 1, Column: 9},
			wantPrefix:      []Kind{Integer},
			wantSuffixKind:  LiteralName,
			wantSuffixValue: "after",
			wantSuffixText:  "/after",
			wantSuffixStart: Position{Offset: 9, Line: 1, Column: 10},
			wantSuffixEnd:   Position{Offset: 15, Line: 1, Column: 16},
		},
		{
			name:            "crlf-overflow-before-executable-name",
			source:          "1.5\r\n-1e309 true",
			wantError:       Position{Offset: 5, Line: 2, Column: 1},
			wantCursor:      Position{Offset: 11, Line: 2, Column: 7},
			wantPrefix:      []Kind{Real},
			wantSuffixKind:  Name,
			wantSuffixValue: "true",
			wantSuffixText:  "true",
			wantSuffixStart: Position{Offset: 12, Line: 2, Column: 8},
			wantSuffixEnd:   Position{Offset: 16, Line: 2, Column: 12},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			allLexer := New([]byte(tt.source))
			allTokens, allErr := allLexer.All()
			if allTokens != nil {
				t.Fatalf("All() tokens = %#v, want nil on numeric overflow", allTokens)
			}
			var allLexErr *LexError
			if !errors.As(allErr, &allLexErr) {
				t.Fatalf("All() error = %T (%v), want *LexError", allErr, allErr)
			}
			if allLexErr.Position != tt.wantError {
				t.Errorf("All() error position = %+v, want %+v", allLexErr.Position, tt.wantError)
			}
			if allLexer.position() != tt.wantCursor {
				t.Errorf("All() cursor position = %+v, want overflow token end %+v", allLexer.position(), tt.wantCursor)
			}

			nextLexer := New([]byte(tt.source))
			var prefix []Token
			var nextErr error
			for steps := 0; steps <= len(tt.source); steps++ {
				var token Token
				token, nextErr = nextLexer.Next()
				if nextErr != nil {
					break
				}
				if token.Kind == EOF {
					t.Fatal("incremental Next() reached EOF; want numeric overflow error")
				}
				prefix = append(prefix, token)
			}
			var nextLexErr *LexError
			if !errors.As(nextErr, &nextLexErr) {
				t.Fatalf("incremental Next() error = %T (%v), want *LexError", nextErr, nextErr)
			}
			if nextLexErr.Position != allLexErr.Position || nextLexErr.Message != allLexErr.Message {
				t.Errorf("All()/Next() errors differ: All=%+v, Next=%+v", allLexErr, nextLexErr)
			}
			if len(prefix) != len(tt.wantPrefix) {
				t.Fatalf("Next() prefix has %d tokens, want %d: %#v", len(prefix), len(tt.wantPrefix), prefix)
			}
			for i, wantKind := range tt.wantPrefix {
				if prefix[i].Kind != wantKind {
					t.Errorf("prefix token %d kind = %s, want %s", i, prefix[i].Kind, wantKind)
				}
			}
			if nextLexer.position() != tt.wantCursor {
				t.Errorf("Next() cursor position = %+v, want overflow token end %+v", nextLexer.position(), tt.wantCursor)
			}

			for _, lexer := range []*Lexer{allLexer, nextLexer} {
				suffix, err := lexer.Next()
				if err != nil {
					t.Fatalf("Next() after numeric overflow: %v", err)
				}
				if suffix.Kind != tt.wantSuffixKind || suffix.Value != tt.wantSuffixValue ||
					suffix.Text != tt.wantSuffixText || suffix.Start != tt.wantSuffixStart || suffix.End != tt.wantSuffixEnd {
					t.Errorf("recovered suffix token = %#v, want kind=%s value=%#v text=%q span=[%+v, %+v)",
						suffix, tt.wantSuffixKind, tt.wantSuffixValue, tt.wantSuffixText, tt.wantSuffixStart, tt.wantSuffixEnd)
				}
				eof, err := lexer.Next()
				if err != nil || eof.Kind != EOF {
					t.Errorf("Next() after recovered suffix = %#v, %v; want EOF", eof, err)
				}
			}
		})
	}
}

// TestLexDecimalExponentTokenSpansAcrossSeparators pins down source positions
// for exponent-form reals separated by comments, tabs, CRLF, and LF.

func TestLexDecimalIntegerFloat64OverflowPreservesFollowingTokens(t *testing.T) {
	positive := "1" + strings.Repeat("0", 400)
	negative := "-" + positive
	tests := []struct {
		name            string
		source          string
		wantError       Position
		wantCursor      Position
		wantPrefix      []Kind
		wantSuffixStart Position
		wantSuffixEnd   Position
	}{
		{
			name:            "positive-overflow-at-input-start",
			source:          positive + " suffix",
			wantError:       Position{Offset: 0, Line: 1, Column: 1},
			wantCursor:      Position{Offset: len(positive), Line: 1, Column: len(positive) + 1},
			wantSuffixStart: Position{Offset: len(positive) + 1, Line: 1, Column: len(positive) + 2},
			wantSuffixEnd:   Position{Offset: len(positive) + 7, Line: 1, Column: len(positive) + 8},
		},
		{
			name:            "negative-overflow-at-input-start",
			source:          negative + " suffix",
			wantError:       Position{Offset: 0, Line: 1, Column: 1},
			wantCursor:      Position{Offset: len(negative), Line: 1, Column: len(negative) + 1},
			wantSuffixStart: Position{Offset: len(negative) + 1, Line: 1, Column: len(negative) + 2},
			wantSuffixEnd:   Position{Offset: len(negative) + 7, Line: 1, Column: len(negative) + 8},
		},
		{
			name:            "negative-overflow-after-prefix-and-crlf",
			source:          "7\r\n" + negative + " suffix",
			wantError:       Position{Offset: 3, Line: 2, Column: 1},
			wantCursor:      Position{Offset: 3 + len(negative), Line: 2, Column: len(negative) + 1},
			wantPrefix:      []Kind{Integer},
			wantSuffixStart: Position{Offset: 4 + len(negative), Line: 2, Column: len(negative) + 2},
			wantSuffixEnd:   Position{Offset: 10 + len(negative), Line: 2, Column: len(negative) + 8},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			allLexer := New([]byte(tt.source))
			allTokens, allErr := allLexer.All()
			if allTokens != nil {
				t.Fatalf("All() tokens = %#v, want nil on decimal integer overflow", allTokens)
			}
			var allLexErr *LexError
			if !errors.As(allErr, &allLexErr) {
				t.Fatalf("All() error = %T (%v), want *LexError", allErr, allErr)
			}
			if allLexErr.Message != "numeric value exceeds implementation range" {
				t.Errorf("All() error message = %q, want numeric range diagnostic", allLexErr.Message)
			}
			if allLexErr.Position != tt.wantError {
				t.Errorf("All() error position = %+v, want %+v", allLexErr.Position, tt.wantError)
			}
			if allLexer.position() != tt.wantCursor {
				t.Errorf("All() cursor = %+v, want overflow token end %+v", allLexer.position(), tt.wantCursor)
			}

			nextLexer := New([]byte(tt.source))
			var prefix []Token
			var nextErr error
			for steps := 0; steps <= len(tt.source); steps++ {
				var token Token
				token, nextErr = nextLexer.Next()
				if nextErr != nil {
					break
				}
				if token.Kind == EOF {
					t.Fatal("incremental Next() reached EOF; want decimal integer overflow")
				}
				prefix = append(prefix, token)
			}
			var nextLexErr *LexError
			if !errors.As(nextErr, &nextLexErr) {
				t.Fatalf("incremental Next() error = %T (%v), want *LexError", nextErr, nextErr)
			}
			if nextLexErr.Message != allLexErr.Message || nextLexErr.Position != allLexErr.Position {
				t.Errorf("All()/Next() errors differ: All=%+v, Next=%+v", allLexErr, nextLexErr)
			}
			if len(prefix) != len(tt.wantPrefix) {
				t.Fatalf("Next() prefix has %d tokens, want %d: %#v", len(prefix), len(tt.wantPrefix), prefix)
			}
			for i, wantKind := range tt.wantPrefix {
				if prefix[i].Kind != wantKind {
					t.Errorf("prefix token %d kind = %s, want %s", i, prefix[i].Kind, wantKind)
				}
			}
			if nextLexer.position() != tt.wantCursor {
				t.Errorf("Next() cursor = %+v, want overflow token end %+v", nextLexer.position(), tt.wantCursor)
			}

			for _, lexer := range []*Lexer{allLexer, nextLexer} {
				suffix, err := lexer.Next()
				if err != nil {
					t.Fatalf("Next() after decimal integer overflow: %v", err)
				}
				if suffix.Kind != Name || suffix.Text != "suffix" || suffix.Value != "suffix" ||
					suffix.Start != tt.wantSuffixStart || suffix.End != tt.wantSuffixEnd {
					t.Errorf("recovered suffix = %#v, want Name(suffix) span [%+v, %+v)",
						suffix, tt.wantSuffixStart, tt.wantSuffixEnd)
				}
				eof, err := lexer.Next()
				if err != nil || eof.Kind != EOF {
					t.Errorf("Next() after recovered suffix = %#v, %v; want EOF", eof, err)
				}
			}
		})
	}
}

func TestLexDecimalExponentTokenSpansAcrossSeparators(t *testing.T) {
	source := "% header\r\n1.25e+2\t-3E-2\n.5e1"
	tests := []struct {
		name       string
		text       string
		value      float64
		start, end Position
	}{
		{
			name: "after-crlf-comment", text: "1.25e+2", value: 125,
			start: Position{Offset: 10, Line: 2, Column: 1},
			end:   Position{Offset: 17, Line: 2, Column: 8},
		},
		{
			name: "after-tab", text: "-3E-2", value: -0.03,
			start: Position{Offset: 18, Line: 2, Column: 9},
			end:   Position{Offset: 23, Line: 2, Column: 14},
		},
		{
			name: "after-lf", text: ".5e1", value: 5,
			start: Position{Offset: 24, Line: 3, Column: 1},
			end:   Position{Offset: 28, Line: 3, Column: 5},
		},
	}

	lexer := New([]byte(source))
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			token, err := lexer.Next()
			if err != nil {
				t.Fatalf("Next() error = %v", err)
			}
			if token.Kind != Real || token.Text != tt.text {
				t.Fatalf("token = %#v, want Real token text %q", token, tt.text)
			}
			got, ok := token.Value.(float64)
			if !ok || math.Float64bits(got) != math.Float64bits(tt.value) {
				t.Fatalf("token value = %#v (%T), want float64(%v)", token.Value, token.Value, tt.value)
			}
			if token.Start != tt.start || token.End != tt.end {
				t.Fatalf("token span = [%+v, %+v), want [%+v, %+v)", token.Start, token.End, tt.start, tt.end)
			}
		})
	}

	eof, err := lexer.Next()
	if err != nil {
		t.Fatalf("Next() EOF error = %v", err)
	}
	wantEOF := Position{Offset: len(source), Line: 3, Column: 5}
	if eof.Kind != EOF || eof.Start != wantEOF || eof.End != wantEOF {
		t.Fatalf("EOF token = %#v, want stable EOF at %+v", eof, wantEOF)
	}
}

// FuzzLexerAdvanceOpaqueCRLFBoundarySplits verifies that consuming an opaque
// payload in two chunks produces the same physical source position as one
// uninterrupted consume, including a CRLF pair split across the chunk edge.
func FuzzLexerAdvanceOpaqueCRLFBoundarySplits(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte("\r\n"))
	f.Add([]byte("a\r\nb\rc\nd"))
	f.Add([]byte{0x00, '\r', '\n', 0xff, '\r', 0x80, '\n'})
	f.Add([]byte("\r\r\n\n\r"))

	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 4096 {
			data = data[:4096]
		}

		positionAfter := func(src []byte) (line, column int) {
			line, column = 1, 1
			for i := 0; i < len(src); i++ {
				switch src[i] {
				case '\r':
					if i+1 < len(src) && src[i+1] == '\n' {
						i++
					}
					line++
					column = 1
				case '\n':
					line++
					column = 1
				default:
					column++
				}
			}
			return line, column
		}

		wantLine, wantColumn := positionAfter(data)
		for split := 0; split <= len(data); split++ {
			lexer := &Lexer{src: data, line: 1, col: 1}
			lexer.advanceOpaque(split)

			prefixLine, prefixColumn := positionAfter(data[:split])
			if lexer.off != split || lexer.line != prefixLine || lexer.col != prefixColumn {
				t.Fatalf("split %d first segment = offset %d position %d:%d, want offset %d position %d:%d",
					split, lexer.off, lexer.line, lexer.col, split, prefixLine, prefixColumn)
			}
			wantPendingCR := split > 0 && split < len(data) &&
				data[split-1] == '\r' && data[split] == '\n'
			if lexer.pendingCR != wantPendingCR {
				t.Fatalf("split %d pendingCR = %v, want %v", split, lexer.pendingCR, wantPendingCR)
			}

			lexer.advanceOpaque(len(data) - split)
			if lexer.off != len(data) || lexer.line != wantLine || lexer.col != wantColumn {
				t.Fatalf("split %d final state = offset %d position %d:%d, want offset %d position %d:%d",
					split, lexer.off, lexer.line, lexer.col, len(data), wantLine, wantColumn)
			}
			if lexer.pendingCR {
				t.Fatalf("split %d left pendingCR set after consuming complete input", split)
			}
		}
	})
}

// FuzzLexerBinaryTokenTruncationAndBounds exercises every binary token
// introducer against every prefix of an arbitrary payload. Truncation must
// return a positioned LexError rather than panic or produce an invalid span.
func FuzzLexerBinaryTokenTruncationAndBounds(f *testing.F) {
	f.Add([]byte{})
	f.Add([]byte{0})
	f.Add([]byte{0, 0, 0, 0, 0, 0, 0, 0})
	f.Add([]byte{0xff, 0xff, 0xff, 0xff, '\r', '\n', 0x80, 0x9f})
	f.Add([]byte("PostScript binary payload"))

	f.Fuzz(func(t *testing.T, payload []byte) {
		if len(payload) > 256 {
			payload = payload[:256]
		}
		for introducer := 128; introducer <= 159; introducer++ {
			for prefixLength := 0; prefixLength <= len(payload); prefixLength++ {
				source := make([]byte, 1+prefixLength)
				source[0] = byte(introducer)
				copy(source[1:], payload[:prefixLength])

				lexer := New(source)
				token, err := lexer.Next()
				if lexer.off < 0 || lexer.off > len(source) {
					t.Fatalf("introducer 0x%02x prefix %d: lexer offset %d outside [0,%d]",
						introducer, prefixLength, lexer.off, len(source))
				}
				if lexer.line < 1 || lexer.col < 1 {
					t.Fatalf("introducer 0x%02x prefix %d: invalid lexer position %d:%d",
						introducer, prefixLength, lexer.line, lexer.col)
				}

				if err != nil {
					lexErr, ok := err.(*LexError)
					if !ok {
						t.Fatalf("introducer 0x%02x prefix %d: error type %T, want *LexError",
							introducer, prefixLength, err)
					}
					if lexErr.Position.Offset < 0 || lexErr.Position.Offset > len(source) ||
						lexErr.Position.Line < 1 || lexErr.Position.Column < 1 {
						t.Fatalf("introducer 0x%02x prefix %d: invalid error position %+v",
							introducer, prefixLength, lexErr.Position)
					}
					wantErrorPosition := (Position{Offset: 0, Line: 1, Column: 1})
					if lexErr.Position != wantErrorPosition {
						t.Fatalf("introducer 0x%02x prefix %d: error position %+v, want binary-token origin %+v",
							introducer, prefixLength, lexErr.Position, wantErrorPosition)
					}
					continue
				}

				if token.Start.Offset != 0 || token.Start.Line != 1 || token.Start.Column != 1 {
					t.Fatalf("introducer 0x%02x prefix %d: token start %+v, want source origin",
						introducer, prefixLength, token.Start)
				}
				if token.End.Offset <= token.Start.Offset || token.End.Offset != lexer.off ||
					token.End.Offset > len(source) {
					t.Fatalf("introducer 0x%02x prefix %d: invalid token span [%+v,%+v), lexer offset %d",
						introducer, prefixLength, token.Start, token.End, lexer.off)
				}
				if token.End.Line < token.Start.Line || token.End.Column < 1 {
					t.Fatalf("introducer 0x%02x prefix %d: invalid token end %+v",
						introducer, prefixLength, token.End)
				}
				if token.Text != string(source[:token.End.Offset]) {
					t.Fatalf("introducer 0x%02x prefix %d: token text does not match consumed source",
						introducer, prefixLength)
				}
			}
		}
	})
}

// FuzzDecodeBinaryObjectSequenceBounds feeds arbitrary BOS object-record and
// string-area bytes through the decoder and validates all successful graph
// references. The bounded payload keeps the target fast while exercising
// count/size, record-area, string-offset, and array-reference boundaries.
func FuzzDecodeBinaryObjectSequenceBounds(f *testing.F) {
	f.Add(byte(128), byte(1), byte(0), []byte{0, 0, 0, 0, 0, 0, 0, 0})
	f.Add(byte(129), byte(1), byte(1), []byte{0, 0, 0, 0, 0, 0, 0, 0})
	f.Add(byte(130), byte(1), byte(0), []byte{0x82, 0, 0, 0, 0x3f, 0x80, 0, 0})
	f.Add(byte(131), byte(1), byte(1), []byte{9, 0, 0, 1, 0, 0, 0, 0})
	f.Add(byte(128), byte(1), byte(0), []byte{5, 0, 0, 1, 0, 0, 0, 0})
	f.Add(byte(128), byte(2), byte(0), []byte{0, 0, 0, 0, 0, 0, 0})
	// A multi-object root has no Tag slot: the first record's second byte
	// must be zero for all four BOS token encodings.
	for _, typ := range []byte{128, 129, 130, 131} {
		payload := []byte{
			1, 1, 0, 0, 0, 0, 0, 0,
			1, 0, 0, 0, 0, 0, 0, 1,
		}
		f.Add(typ, byte(2), byte(0), payload)
	}
	f.Add(byte(132), byte(1), byte(0), []byte{0, 0, 0, 0, 0, 0, 0, 0})

	f.Fuzz(func(t *testing.T, typ, topCount, headerKind byte, payload []byte) {
		if len(payload) > 512 {
			payload = payload[:512]
		}
		headerSize := 4
		if headerKind&1 != 0 {
			headerSize = 8
		}
		little := typ == 129 || typ == 131
		sequence, err := decodeBinaryObjectSequence(
			typ,
			int(topCount),
			len(payload)+headerSize,
			payload,
			little,
			nil,
		)
		if typ >= 128 && typ <= 131 && topCount > 1 && int(topCount) <= len(payload)/8 && len(payload) >= 16 && payload[1] != 0 {
			if err == nil || !strings.Contains(err.Error(), "object 0 has non-zero unused tag byte") {
				t.Fatalf("multi-object root reserved-byte invariant: type=%d topCount=%d headerSize=%d payloadLen=%d firstReservedByte=0x%02x sequence=%#v error=%v; want unused-tag rejection",
					typ, topCount, headerSize, len(payload), payload[1], sequence, err)
			}
			return
		}
		if err != nil {
			return
		}
		if sequence == nil {
			t.Fatal("decoder returned a nil sequence without an error")
		}
		if sequence.TokenType != typ {
			t.Fatalf("sequence token type = %d, want %d", sequence.TokenType, typ)
		}
		if sequence.TotalSize != len(payload)+headerSize {
			t.Fatalf("sequence total size = %d, want %d", sequence.TotalSize, len(payload)+headerSize)
		}
		if sequence.TopLevelCount <= 0 || sequence.TopLevelCount > len(sequence.Objects) {
			t.Fatalf("top-level count %d outside object range [1,%d]", sequence.TopLevelCount, len(sequence.Objects))
		}
		if !sequence.Executable {
			t.Fatal("successfully decoded BOS sequence is not marked executable")
		}
		for index, object := range sequence.Objects {
			if object.Type == 9 {
				ref, ok := object.Value.(BinaryArrayReference)
				if !ok {
					t.Fatalf("object %d array reference has type %T", index, object.Value)
				}
				if ref.Offset < 0 || ref.Length < 0 || ref.Offset > len(sequence.Objects) ||
					ref.Length > len(sequence.Objects)-ref.Offset {
					t.Fatalf("object %d array reference %+v exceeds %d objects",
						index, ref, len(sequence.Objects))
				}
			}
		}
	})
}

// FuzzBOSSystemNameIndexResolution verifies that BOS system-name indices stay
// unsigned and lossless, and that resolver outcomes preserve name semantics.
func FuzzBOSSystemNameIndexResolution(f *testing.F) {
	f.Add(byte(3), false, uint32(0), byte(0), []byte("unused"))
	f.Add(byte(3), true, uint32(0x80000000), byte(0), []byte("unused"))
	f.Add(byte(6), false, uint32(0xffffffff), byte(0), []byte("unused"))
	f.Add(byte(6), true, uint32(0x12345678), byte(1), []byte("resolved"))
	f.Add(byte(3), false, uint32(0xffffffff), byte(2), []byte("not-found"))
	f.Add(byte(6), true, uint32(0), byte(1), []byte{0xff, 0x00, 0xc3, 0xa9})

	f.Fuzz(func(t *testing.T, objectType byte, executable bool, index uint32, resolverMode byte, nameBytes []byte) {
		if len(nameBytes) > 128 {
			nameBytes = nameBytes[:128]
		}
		code := objectType
		if code != 3 && code != 6 {
			code = 3 + code%2*3 // constrain to Type 3 or Type 6
		}
		recordType := code
		if executable {
			recordType |= 0x80
		}
		payload := bosObject(recordType, 0xffff, index, false)

		var resolver SystemNameResolver
		switch resolverMode % 3 {
		case 0:
			// Preserve the unresolved descriptor for exact index checks.
		case 1:
			resolver = SystemNameResolverFunc(func(got uint32) (string, bool) {
				if got != index {
					t.Errorf("resolver received index %#x, want %#x", got, index)
				}
				return string(nameBytes), true
			})
		case 2:
			resolver = SystemNameResolverFunc(func(got uint32) (string, bool) {
				if got != index {
					t.Errorf("resolver received index %#x, want %#x", got, index)
				}
				return "", false
			})
		}

		sequence, err := decodeBinaryObjectSequence(128, 1, 12, payload, false, resolver)
		switch resolverMode % 3 {
		case 2:
			if err == nil {
				t.Fatal("resolver miss unexpectedly decoded successfully")
			}
			return
		case 0:
			if err != nil {
				t.Fatalf("unresolved system-name descriptor rejected: %v", err)
			}
			encoded, ok := sequence.Objects[0].Value.(EncodedSystemName)
			if !ok {
				t.Fatalf("unresolved value type = %T, want EncodedSystemName", sequence.Objects[0].Value)
			}
			if encoded.Index != index {
				t.Fatalf("unresolved index = %#x, want %#x", encoded.Index, index)
			}
			wantLiteral := code == 3 && !executable
			if encoded.Literal != wantLiteral {
				t.Fatalf("literal flag = %t, want %t (type=%d executable=%t)",
					encoded.Literal, wantLiteral, code, executable)
			}
		case 1:
			if err != nil {
				t.Fatalf("resolver hit rejected: %v", err)
			}
			if got := sequence.Objects[0].Value; got != string(nameBytes) {
				t.Fatalf("resolved name = %q, want exact bytes %q", got, string(nameBytes))
			}
		}
	})
}

// FuzzBOSStringAreaReferenceBoundaries exercises shared, overlapping, empty,
// aligned, and out-of-range BOS string/name references without copying the
// referenced bytes into the object-record area.
func FuzzBOSStringAreaReferenceBoundaries(f *testing.F) {
	f.Add(uint32(16), uint16(4), uint32(16), uint16(4), []byte("same"))
	f.Add(uint32(16), uint16(5), uint32(18), uint16(3), []byte("abcdef"))
	f.Add(uint32(16), uint16(6), uint32(22), uint16(2), []byte("abcdefgh"))
	f.Add(uint32(16), uint16(0), uint32(16), uint16(3), []byte("abc"))
	f.Add(uint32(16), uint16(4), uint32(20), uint16(0), []byte("data"))
	f.Add(uint32(15), uint16(2), uint32(16), uint16(2), []byte("abcd"))
	f.Add(uint32(16), uint16(8), uint32(0xffffffff), uint16(1), []byte("abcd"))
	f.Add(uint32(16), uint16(8), uint32(16), uint16(9), []byte("12345678"))

	f.Fuzz(func(t *testing.T, offsetA uint32, lengthA uint16, offsetB uint32, lengthB uint16, data []byte) {
		if len(data) > 256 {
			data = data[:256]
		}
		// Keep enough source bytes for useful valid and invalid ranges while
		// varying the actual string-area length independently of descriptors.
		payload := make([]byte, 16+len(data))
		copy(payload[0:8], bosObject(5, lengthA, offsetA, false))
		nameOrEmptyStringType := byte(3)
		if lengthB == 0 {
			nameOrEmptyStringType = 5 // BOS names cannot have a zero-byte encoding.
		}
		copy(payload[8:16], bosObject(nameOrEmptyStringType, lengthB, offsetB, false))
		copy(payload[16:], data)

		sequence, err := decodeBinaryObjectSequence(128, 2, 4+len(payload), payload, false, nil)
		if err != nil {
			return
		}
		if sequence == nil || len(sequence.Objects) < 2 {
			t.Fatal("successful decode returned an incomplete object sequence")
		}
		check := func(index int, offset uint32, length uint16) {
			t.Helper()
			if length == 0 {
				want := ""
				if got, ok := sequence.Objects[index].Value.(string); !ok || got != want {
					t.Fatalf("object %d empty value = %#v, want empty string", index, sequence.Objects[index].Value)
				}
				return
			}
			if uint64(offset)+uint64(length) > uint64(len(payload)) {
				t.Fatalf("decoder accepted out-of-bounds range offset=%d length=%d payload=%d",
					offset, length, len(payload))
			}
			want := string(payload[int(offset) : int(offset)+int(length)])
			got, ok := sequence.Objects[index].Value.(string)
			if !ok {
				t.Fatalf("object %d value type = %T, want string", index, sequence.Objects[index].Value)
			}
			if got != want {
				t.Fatalf("object %d decoded %q, want exact source slice %q", index, got, want)
			}
		}
		check(0, offsetA, lengthA)
		check(1, offsetB, lengthB)
	})
}

// FuzzBOSArrayReferenceGraphBoundaries checks that self-referential, cyclic,
// nested, and shared BOS array ranges remain flat references into the object
// table and that arbitrary offsets never escape the decoded record region.
func FuzzBOSArrayReferenceGraphBoundaries(f *testing.F) {
	f.Add(byte(128), uint32(0), uint16(1), uint32(0), uint16(1), uint32(8), uint16(1))
	f.Add(byte(129), uint32(8), uint16(1), uint32(0), uint16(1), uint32(16), uint16(1))
	f.Add(byte(130), uint32(8), uint16(2), uint32(16), uint16(1), uint32(0), uint16(3))
	f.Add(byte(131), uint32(0), uint16(0), uint32(24), uint16(1), uint32(0), uint16(0))
	f.Add(byte(128), uint32(24), uint16(1), uint32(32), uint16(1), uint32(40), uint16(1))
	f.Add(byte(128), uint32(7), uint16(1), uint32(0), uint16(1), uint32(0), uint16(1))
	f.Add(byte(128), uint32(0xfffffff8), uint16(2), uint32(0), uint16(1), uint32(0), uint16(1))

	f.Fuzz(func(t *testing.T, tokenType byte, offsetA uint32, lengthA uint16, offsetB uint32, lengthB uint16, offsetC uint32, lengthC uint16) {
		if tokenType < 128 || tokenType > 131 {
			tokenType = 128 + tokenType%4
		}
		little := tokenType == 129 || tokenType == 131
		payload := make([]byte, 32)
		copy(payload[0:8], bosObject(9, lengthA, offsetA, little))
		copy(payload[8:16], bosObject(9, lengthB, offsetB, little))
		copy(payload[16:24], bosObject(9, lengthC, offsetC, little))
		copy(payload[24:32], bosObject(1, 0, 123, little))

		sequence, err := decodeBinaryObjectSequence(tokenType, 1, 4+len(payload), payload, little, nil)
		if err != nil {
			return
		}
		if sequence == nil || len(sequence.Objects) != 4 {
			t.Fatalf("successful decode returned sequence with %d objects", func() int {
				if sequence == nil {
					return 0
				}
				return len(sequence.Objects)
			}())
		}
		wantOffsets := []uint32{offsetA, offsetB, offsetC}
		wantLengths := []uint16{lengthA, lengthB, lengthC}
		for i := 0; i < 3; i++ {
			object := sequence.Objects[i]
			if object.Type != 9 {
				t.Fatalf("object %d type = %d, want array type 9", i, object.Type)
			}
			ref, ok := object.Value.(BinaryArrayReference)
			if !ok {
				t.Fatalf("object %d value type = %T, want BinaryArrayReference", i, object.Value)
			}
			if wantLengths[i] == 0 {
				if ref != (BinaryArrayReference{}) {
					t.Fatalf("empty array %d reference = %+v, want zero reference", i, ref)
				}
				continue
			}
			if wantOffsets[i]%8 != 0 {
				t.Fatalf("decoder accepted unaligned reference for object %d: %#x", i, wantOffsets[i])
			}
			start := uint64(wantOffsets[i] / 8)
			end := start + uint64(wantLengths[i])
			if end > uint64(len(sequence.Objects)) {
				t.Fatalf("decoder accepted out-of-range array %d: offset=%d length=%d objects=%d",
					i, start, wantLengths[i], len(sequence.Objects))
			}
			if ref.Offset != int(start) || ref.Length != int(wantLengths[i]) {
				t.Fatalf("array %d reference = %+v, want offset=%d length=%d",
					i, ref, start, wantLengths[i])
			}
		}
		if sequence.Objects[3].Value != int64(123) {
			t.Fatalf("terminal scalar value = %#v, want 123", sequence.Objects[3].Value)
		}
	})
}

// FuzzBOSScalarObjectFieldInvariants exercises reserved-field rules and
// numeric decoding for the scalar BOS object types.
func FuzzBOSScalarObjectFieldInvariants(f *testing.F) {
	f.Add(byte(128), byte(0), false, uint16(0), uint32(0))
	f.Add(byte(129), byte(1), true, uint16(0), uint32(0x80000000))
	f.Add(byte(130), byte(2), false, uint16(0), uint32(0x7fc00001))
	f.Add(byte(131), byte(2), true, uint16(31), uint32(0xffffffff))
	f.Add(byte(128), byte(4), false, uint16(0), uint32(1))
	f.Add(byte(129), byte(4), true, uint16(0), uint32(2))
	f.Add(byte(130), byte(10), false, uint16(0), uint32(0))
	f.Add(byte(131), byte(10), true, uint16(1), uint32(0))

	f.Fuzz(func(t *testing.T, tokenType, objectType byte, executable bool, length uint16, rawValue uint32) {
		if tokenType < 128 || tokenType > 131 {
			tokenType = 128 + tokenType%4
		}
		switch objectType % 5 {
		case 0:
			objectType = 0
		case 1:
			objectType = 1
		case 2:
			objectType = 2
		case 3:
			objectType = 4
		case 4:
			objectType = 10
		}
		recordType := objectType
		if executable {
			recordType |= 0x80
		}
		little := tokenType == 129 || tokenType == 131
		payload := bosObject(recordType, length, rawValue, little)

		valid := false
		switch objectType {
		case 0, 10:
			valid = length == 0 && rawValue == 0
		case 1:
			valid = length == 0
		case 2:
			valid = length <= 31
		case 4:
			valid = length == 0 && rawValue <= 1
		}
		sequence, err := decodeBinaryObjectSequence(tokenType, 1, 4+len(payload), payload, little, nil)
		if !valid {
			if err == nil {
				t.Fatalf("accepted invalid scalar fields: type=%d length=%d value=%#x", objectType, length, rawValue)
			}
			return
		}
		if err != nil {
			t.Fatalf("rejected valid scalar fields: type=%d length=%d value=%#x: %v", objectType, length, rawValue, err)
		}
		if sequence == nil || len(sequence.Objects) != 1 {
			t.Fatalf("successful scalar decode returned incomplete sequence: %#v", sequence)
		}
		object := sequence.Objects[0]
		if object.Type != objectType || object.Executable != executable || object.Length != length {
			t.Fatalf("decoded metadata = %+v, want type=%d executable=%t length=%d", object, objectType, executable, length)
		}
		switch objectType {
		case 0, 10:
			if object.Value != nil {
				t.Fatalf("null/mark value = %#v, want nil", object.Value)
			}
		case 1:
			if got, ok := object.Value.(int64); !ok || got != int64(int32(rawValue)) {
				t.Fatalf("integer value = %#v, want signed %d", object.Value, int32(rawValue))
			}
		case 2:
			got, ok := object.Value.(float64)
			if !ok {
				t.Fatalf("real value type = %T, want float64", object.Value)
			}
			var want float64
			if length == 0 {
				bits := rawValue
				if tokenType == 130 || tokenType == 131 {
					bits = binary.NativeEndian.Uint32(payload[4:8])
				}
				want = float64(math.Float32frombits(bits))
			} else {
				want = math.Ldexp(float64(int32(rawValue)), -int(length))
			}
			if math.IsNaN(want) {
				if !math.IsNaN(got) {
					t.Fatalf("real value = %v, want NaN", got)
				}
			} else if got != want {
				t.Fatalf("real value = %v, want %v", got, want)
			}
		case 4:
			if got, ok := object.Value.(bool); !ok || got != (rawValue == 1) {
				t.Fatalf("boolean value = %#v, want %t", object.Value, rawValue == 1)
			}
		}
	})
}

// FuzzBOSUndefinedObjectTypeCodes verifies that reserved BOS object type
// codes are rejected regardless of executable metadata or numeric fields.
func FuzzBOSUndefinedObjectTypeCodes(f *testing.F) {
	f.Add(byte(7), byte(128), false, uint16(0), uint32(0))
	f.Add(byte(8), byte(129), true, uint16(0xffff), uint32(0xffffffff))
	f.Add(byte(11), byte(130), false, uint16(1), uint32(0x80000000))
	f.Add(byte(127), byte(131), true, uint16(0x7fff), uint32(0x7fffffff))
	f.Add(byte(0xff), byte(128), true, uint16(0), uint32(0))

	f.Fuzz(func(t *testing.T, rawCode, tokenType byte, executable bool, length uint16, value uint32) {
		code := rawCode & 0x7f
		switch code {
		case 0, 1, 2, 3, 4, 5, 6, 9, 10:
			code = 7
		}
		if tokenType < 128 || tokenType > 131 {
			tokenType = 128 + tokenType%4
		}
		recordType := code
		if executable {
			recordType |= 0x80
		}
		little := tokenType == 129 || tokenType == 131
		payload := bosObject(recordType, length, value, little)
		if sequence, err := decodeBinaryObjectSequence(tokenType, 1, 4+len(payload), payload, little, nil); err == nil {
			t.Fatalf("undefined type code %d accepted (token=%d executable=%t length=%d value=%#x): %#v",
				code, tokenType, executable, length, value, sequence)
		}
	})
}

// FuzzBOSNameAndStringReferenceBoundaries exercises ordinary byte references,
// empty strings, and the reserved system-name index encoding.
func FuzzBOSNameAndStringReferenceBoundaries(f *testing.F) {
	f.Add(byte(3), uint32(16), uint16(4), byte(5), uint32(16), uint16(4), []byte("same"))
	f.Add(byte(6), uint32(16), uint16(5), byte(3), uint32(18), uint16(3), []byte("abcdef"))
	f.Add(byte(5), uint32(16), uint16(0), byte(5), uint32(0xffffffff), uint16(0), []byte("empty"))
	f.Add(byte(3), uint32(0x80000000), uint16(0xffff), byte(6), uint32(0xffffffff), uint16(0xffff), []byte("index"))
	f.Add(byte(3), uint32(16), uint16(0), byte(5), uint32(16), uint16(1), []byte("x"))
	f.Add(byte(5), uint32(15), uint16(2), byte(6), uint32(16), uint16(2), []byte("unaligned"))
	f.Add(byte(3), uint32(0xfffffff0), uint16(0x7fff), byte(5), uint32(16), uint16(2), []byte("overflow"))
	f.Add(byte(5), uint32(16), uint16(8), byte(3), uint32(16), uint16(8), []byte("12345678"))

	f.Fuzz(func(t *testing.T, typeA byte, offsetA uint32, lengthA uint16, typeB byte, offsetB uint32, lengthB uint16, data []byte) {
		if len(data) > 256 {
			data = data[:256]
		}
		normalize := func(code byte) byte {
			if code == 3 || code == 5 || code == 6 {
				return code
			}
			switch code % 3 {
			case 0:
				return 3
			case 1:
				return 5
			default:
				return 6
			}
		}
		typeA, typeB = normalize(typeA), normalize(typeB)
		payload := make([]byte, 16+len(data))
		copy(payload[:8], bosObject(typeA, lengthA, offsetA, false))
		copy(payload[8:16], bosObject(typeB, lengthB, offsetB, false))
		copy(payload[16:], data)

		sequence, err := decodeBinaryObjectSequence(128, 2, 4+len(payload), payload, false, nil)
		if err != nil {
			return
		}
		if sequence == nil || len(sequence.Objects) != 2 {
			t.Fatalf("successful decode returned incomplete sequence: %#v", sequence)
		}
		check := func(index int, code byte, offset uint32, length uint16) {
			t.Helper()
			object := sequence.Objects[index]
			if object.Type != code || object.Length != length {
				t.Fatalf("object %d metadata = %+v, want type=%d length=%d", index, object, code, length)
			}
			switch code {
			case 5:
				if length == 0 {
					if object.Value != "" {
						t.Fatalf("empty string value = %#v", object.Value)
					}
					return
				}
			case 3, 6:
				if int16(length) == -1 {
					encoded, ok := object.Value.(EncodedSystemName)
					if !ok || encoded.Index != offset || (encoded.Literal != (code == 3)) {
						t.Fatalf("system-name value = %#v, want index=%d literal=%t", object.Value, offset, code == 3)
					}
					return
				}
				if length == 0 {
					t.Fatalf("successful decode accepted reserved zero-length name")
				}
			}
			if offset > uint32(len(payload)) || uint64(offset)+uint64(length) > uint64(len(payload)) {
				t.Fatalf("successful decode accepted out-of-bounds reference: offset=%d length=%d payload=%d", offset, length, len(payload))
			}
			if int(offset) < 16 {
				t.Fatalf("successful decode accepted reference into object records: offset=%d", offset)
			}
			if got, ok := object.Value.(string); !ok || got != string(payload[int(offset):int(offset)+int(length)]) {
				t.Fatalf("object %d value = %#v, want exact referenced bytes", index, object.Value)
			}
		}
		check(0, typeA, offsetA, lengthA)
		check(1, typeB, offsetB, lengthB)
	})
}

// FuzzBOSObjectAndStringDataRegionBoundaries checks that BOS string data
// offsets delimit complete object records and that accepted references stay
// within the source payload.
func FuzzBOSObjectAndStringDataRegionBoundaries(f *testing.F) {
	f.Add(uint32(0), uint32(32), uint16(1), uint32(32), uint16(4), uint32(36), uint16(4), []byte("abcdefghijklmnop"))
	f.Add(uint32(1), uint32(33), uint16(1), uint32(40), uint16(2), uint32(42), uint16(3), []byte("unaligned-boundary"))
	f.Add(uint32(8), uint32(40), uint16(1), uint32(40), uint16(8), uint32(44), uint16(4), []byte("shared-overlap"))
	f.Add(uint32(0), uint32(32), uint16(1), uint32(0xffffffff), uint16(0), uint32(0xfffffff8), uint16(0), []byte("empty-offsets"))
	f.Add(uint32(0), uint32(32), uint16(1), uint32(32), uint16(0xffff), uint32(32), uint16(0xffff), []byte("short"))

	f.Fuzz(func(t *testing.T, boundary uint32, offsetB uint32, lengthB uint16, offsetC uint32, lengthC uint16, offsetD uint32, lengthD uint16, data []byte) {
		if len(data) == 0 {
			data = []byte{0}
		}
		if len(data) > 256 {
			data = data[:256]
		}
		payload := make([]byte, 32+len(data))
		copy(payload[0:8], bosObject(1, 0, 7, false))
		firstOffset := uint32(32) + boundary%uint32(len(data))
		copy(payload[8:16], bosObject(5, 1, firstOffset, false))
		copy(payload[16:24], bosObject(5, lengthB, offsetB, false))
		copy(payload[24:32], bosObject(5, lengthC, offsetC, false))
		copy(payload[32:], data)

		sequence, err := decodeBinaryObjectSequence(128, 1, 4+len(payload), payload, false, nil)
		if err != nil {
			return
		}
		if sequence == nil {
			t.Fatal("successful decode returned nil sequence")
		}
		minOffset := int(firstOffset)
		for _, descriptor := range []struct {
			offset uint32
			length uint16
		}{{offsetB, lengthB}, {offsetC, lengthC}} {
			if descriptor.length != 0 && int(descriptor.offset) < minOffset {
				minOffset = int(descriptor.offset)
			}
		}
		if minOffset > len(payload) {
			t.Fatalf("decoder accepted data boundary %d beyond payload %d", minOffset, len(payload))
		}
		if len(sequence.Objects) != minOffset/8 {
			t.Fatalf("decoded %d records, boundary %d implies %d records", len(sequence.Objects), minOffset, minOffset/8)
		}
		checkString := func(record int, offset uint32, length uint16) {
			t.Helper()
			if record >= len(sequence.Objects) {
				return
			}
			object := sequence.Objects[record]
			if object.Type != 5 || object.Length != length {
				t.Fatalf("record %d metadata = %+v, want string length %d", record, object, length)
			}
			if length == 0 {
				if object.Value != "" {
					t.Fatalf("empty string record %d value = %#v", record, object.Value)
				}
				return
			}
			end := uint64(offset) + uint64(length)
			if end > uint64(len(payload)) || offset > uint32(len(payload)) {
				t.Fatalf("decoder accepted out-of-range string record %d: offset=%d length=%d payload=%d", record, offset, length, len(payload))
			}
			if got, ok := object.Value.(string); !ok || got != string(payload[int(offset):int(end)]) {
				t.Fatalf("string record %d value = %#v, want exact referenced bytes", record, object.Value)
			}
		}
		checkString(1, firstOffset, 1)
		checkString(2, offsetB, lengthB)
		checkString(3, offsetC, lengthC)
	})
}

// FuzzBOSSequenceHeaderAndPayloadFraming validates ordinary/extended BOS
// headers, declared payload boundaries, and preservation of trailing source.
func FuzzBOSSequenceHeaderAndPayloadFraming(f *testing.F) {
	f.Add(byte(128), false, uint16(1), uint32(12), []byte{1, 0, 0, 0, 0, 0, 0, 0}, []byte("tail"))
	f.Add(byte(129), false, uint16(1), uint32(3), []byte{}, []byte("suffix"))
	f.Add(byte(130), true, uint16(1), uint32(16), []byte{4, 0, 0, 0, 0, 0, 0, 1}, []byte{0xff})
	f.Add(byte(131), true, uint16(0), uint32(0), []byte{}, []byte{})
	f.Add(byte(128), true, uint16(1), uint32(0xffffffff), []byte{0, 0, 0, 0}, []byte("x"))
	f.Add(byte(129), false, uint16(2), uint32(12), []byte{1, 0, 0, 0, 0, 0, 0, 0}, []byte("after"))

	f.Fuzz(func(t *testing.T, tokenType byte, extended bool, topCount uint16, declaredSize uint32, payload, suffix []byte) {
		if tokenType < 128 || tokenType > 131 {
			tokenType = 128 + tokenType%4
		}
		if len(payload) > 256 {
			payload = payload[:256]
		}
		if len(suffix) > 32 {
			suffix = suffix[:32]
		}
		little := tokenType == 129 || tokenType == 131
		var source []byte
		headerSize := 4
		if extended {
			headerSize = 8
			source = make([]byte, 8)
			source[0] = tokenType
			if little {
				binary.LittleEndian.PutUint16(source[2:4], topCount)
				binary.LittleEndian.PutUint32(source[4:8], declaredSize)
			} else {
				binary.BigEndian.PutUint16(source[2:4], topCount)
				binary.BigEndian.PutUint32(source[4:8], declaredSize)
			}
		} else {
			source = make([]byte, 4)
			source[0] = tokenType
			count := byte(topCount)
			if count == 0 {
				count = 1
			}
			source[1] = count
			if little {
				binary.LittleEndian.PutUint16(source[2:4], uint16(declaredSize))
			} else {
				binary.BigEndian.PutUint16(source[2:4], uint16(declaredSize))
			}
		}
		source = append(source, payload...)
		source = append(source, suffix...)

		lexer := New(source)
		token, err := lexer.Next()
		if lexer.off < 0 || lexer.off > len(source) {
			t.Fatalf("lexer offset %d outside source length %d", lexer.off, len(source))
		}
		if lexer.line < 1 || lexer.col < 1 {
			t.Fatalf("invalid lexer position %d:%d", lexer.line, lexer.col)
		}
		if err != nil {
			lexErr, ok := err.(*LexError)
			if !ok {
				t.Fatalf("error type %T, want *LexError", err)
			}
			if lexErr.Position.Offset < 0 || lexErr.Position.Offset > len(source) ||
				lexErr.Position.Line < 1 || lexErr.Position.Column < 1 {
				t.Fatalf("error position outside source: %+v", lexErr.Position)
			}
			return
		}
		if token.Kind != BinaryObjectSequence {
			t.Fatalf("successful token kind = %s, want BinaryObjectSequence", token.Kind)
		}
		if token.Start.Offset != 0 || token.End.Offset != lexer.off {
			t.Fatalf("token span [%d,%d), lexer offset %d", token.Start.Offset, token.End.Offset, lexer.off)
		}
		if token.End.Offset < headerSize || token.End.Offset > len(source) {
			t.Fatalf("token end %d outside framed source bounds", token.End.Offset)
		}
		if token.Text != string(source[:token.End.Offset]) {
			t.Fatal("token text does not match consumed source")
		}
		if token.Value == nil {
			t.Fatal("successful BOS token has nil value")
		}
		sequence, ok := token.Value.(*BinaryObjectSequenceData)
		if !ok {
			t.Fatalf("token value type %T, want *BinaryObjectSequenceData", token.Value)
		}
		if sequence.TotalSize != token.End.Offset {
			t.Fatalf("decoded total size %d, token span %d", sequence.TotalSize, token.End.Offset)
		}
	})
}

// FuzzBOSOpaquePayloadLineEndingContinuity checks CR/LF accounting across
// opaque BOS payload boundaries and subsequent ordinary PostScript tokens.
func FuzzBOSOpaquePayloadLineEndingContinuity(f *testing.F) {
	f.Add(byte(128), []byte("\r\ninside\n"), []byte("\rsecond\n"))
	f.Add(byte(129), []byte("\n\r\n"), []byte("plain"))
	f.Add(byte(130), []byte("no-newline"), []byte("\r\n\r"))
	f.Add(byte(131), []byte{0, '\r', 0xff, '\n', '\t'}, []byte{0xfe, '\r'})

	f.Fuzz(func(t *testing.T, tokenType byte, firstData, secondData []byte) {
		if tokenType < 128 || tokenType > 131 {
			tokenType = 128 + tokenType%4
		}
		if len(firstData) > 31 {
			firstData = firstData[:31]
		}
		if len(secondData) > 31 {
			secondData = secondData[:31]
		}
		// Force the boundary case: the following LF belongs to the same
		// logical CRLF even though it is outside the BOS token's byte span.
		firstData = append(append([]byte(nil), firstData...), '\r')
		secondData = append(append([]byte(nil), secondData...), '\r')
		little := tokenType == 129 || tokenType == 131

		makeSequence := func(data []byte) []byte {
			payload := append(bosObject(5, uint16(len(data)), 8, little), data...)
			return bosNormal(tokenType, 1, payload, little)
		}
		first := makeSequence(firstData)
		second := makeSequence(secondData)
		source := append([]byte(nil), first...)
		source = append(source, '\n')
		source = append(source, []byte("42 ")...)
		secondStart := len(source)
		source = append(source, second...)
		source = append(source, '\n')
		sevenStart := len(source)
		source = append(source, []byte("7")...)

		positionAt := func(offset int) Position {
			line, column := 1, 1
			for i := 0; i < offset; i++ {
				switch source[i] {
				case '\r':
					if i+1 < offset && source[i+1] == '\n' {
						i++
					}
					line++
					column = 1
				case '\n':
					line++
					column = 1
				default:
					column++
				}
			}
			return Position{Offset: offset, Line: line, Column: column}
		}
		assertPosition := func(got Position, offset int, where string) {
			t.Helper()
			want := positionAt(offset)
			if got != want {
				t.Fatalf("%s position = %+v, want %+v", where, got, want)
			}
		}

		lexer := New(source)
		firstToken, err := lexer.Next()
		if err != nil {
			t.Fatalf("first BOS: %v", err)
		}
		if firstToken.Kind != BinaryObjectSequence || firstToken.End.Offset != len(first) {
			t.Fatalf("first BOS token = %+v, want span [0,%d)", firstToken, len(first))
		}
		assertPosition(firstToken.Start, 0, "first BOS start")
		assertPosition(firstToken.End, len(first), "first BOS end")

		number, err := lexer.Next()
		if err != nil {
			t.Fatalf("text after first BOS: %v", err)
		}
		if number.Kind != Integer || number.Value != int64(42) {
			t.Fatalf("token after first BOS = %+v, want integer 42", number)
		}
		assertPosition(number.Start, len(first)+1, "integer 42 start")
		assertPosition(number.End, len(first)+3, "integer 42 end")

		secondToken, err := lexer.Next()
		if err != nil {
			t.Fatalf("second BOS: %v", err)
		}
		if secondToken.Kind != BinaryObjectSequence || secondToken.Start.Offset != secondStart ||
			secondToken.End.Offset != secondStart+len(second) {
			t.Fatalf("second BOS token = %+v, want span [%d,%d)", secondToken, secondStart, secondStart+len(second))
		}
		assertPosition(secondToken.Start, secondStart, "second BOS start")
		assertPosition(secondToken.End, secondStart+len(second), "second BOS end")

		lastNumber, err := lexer.Next()
		if err != nil {
			t.Fatalf("text after second BOS: %v", err)
		}
		if lastNumber.Kind != Integer || lastNumber.Value != int64(7) {
			t.Fatalf("token after second BOS = %+v, want integer 7", lastNumber)
		}
		assertPosition(lastNumber.Start, sevenStart, "integer 7 start")
		assertPosition(lastNumber.End, sevenStart+1, "integer 7 end")

		eof, err := lexer.Next()
		if err != nil || eof.Kind != EOF {
			t.Fatalf("EOF = %+v, error %v", eof, err)
		}
		assertPosition(eof.Start, len(source), "EOF")
	})
}

func TestLexerInternalInvariantEdges(t *testing.T) {
	t.Run("hex scanner decodes valid payload", func(t *testing.T) {
		tok, err := New([]byte("<aF10>")).Next()
		if err != nil {
			t.Fatalf("Next() error = %v", err)
		}
		if tok.Kind != String || !bytes.Equal([]byte(tok.Value.(string)), []byte{0xaf, 0x10}) {
			t.Fatalf("hex string token = %#v, want bytes af10", tok)
		}
	})

	t.Run("hex scanner pads odd digit count", func(t *testing.T) {
		tok, err := New([]byte("<abc>")).Next()
		if err != nil {
			t.Fatalf("Next() error = %v", err)
		}
		if tok.Kind != String || !bytes.Equal([]byte(tok.Value.(string)), []byte{0xab, 0xc0}) {
			t.Fatalf("odd-length hex token = %#v, want bytes abc0", tok)
		}
	})

	t.Run("hex scanner rejects invalid digit", func(t *testing.T) {
		if _, err := New([]byte("<g0>")).Next(); err == nil {
			t.Fatal("Next() error = nil, want invalid hexadecimal string error")
		}
	})

	t.Run("advance at EOF is stable", func(t *testing.T) {
		l := New(nil)
		before := l.position()
		l.advance()
		if got := l.position(); got != before {
			t.Fatalf("position after advance at EOF = %+v, want %+v", got, before)
		}
	})
}

func TestLexSystemNameResolverPanicsBecomeLexErrors(t *testing.T) {
	tests := []struct {
		name       string
		source     []byte
		wantOffset int
	}{
		{
			name:       "direct binary system-name token",
			source:     []byte{145, 17},
			wantOffset: 2,
		},
		{
			name:       "BOS system-name object",
			source:     bosNormal(128, 1, bosObject(3, 0xffff, 17, false), false),
			wantOffset: 4,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			resolver := SystemNameResolverFunc(func(uint32) (string, bool) {
				panic("resolver failure")
			})
			l := NewWithSystemNameResolver(tt.source, resolver)
			token, err := l.Next()
			var lexErr *LexError
			if !errors.As(err, &lexErr) {
				t.Fatalf("Next() = (%#v, %T %v), want *LexError", token, err, err)
			}
			if !strings.Contains(lexErr.Message, "system-name resolver panicked (value type string)") {
				t.Errorf("LexError message = %q, want contained resolver panic type", lexErr.Message)
			}
			if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
				t.Errorf("LexError position = %+v, want token start", lexErr.Position)
			}
			if l.off != tt.wantOffset {
				t.Errorf("lexer offset after resolver panic = %d, want %d", l.off, tt.wantOffset)
			}
		})
	}
}

func TestBinaryPayloadRangeFitsUsesWidePayloadLength(t *testing.T) {
	tests := []struct {
		name          string
		offset        uint32
		length        uint16
		payloadLength uint64
		want          bool
	}{
		{name: "empty range at end", offset: 12, length: 0, payloadLength: 12, want: true},
		{name: "range ending at payload boundary", offset: 10, length: 2, payloadLength: 12, want: true},
		{name: "range extends past payload", offset: 10, length: 3, payloadLength: 12},
		{name: "offset past payload", offset: 13, length: 0, payloadLength: 12},
		{name: "payload larger than uint32", offset: ^uint32(0), length: 1, payloadLength: uint64(^uint32(0)) + 2, want: true},
		{name: "wide payload still checks range end", offset: ^uint32(0), length: 2, payloadLength: uint64(^uint32(0)) + 1},
		{name: "zero payload", offset: 0, length: 0, payloadLength: 0, want: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := binaryPayloadRangeFits(tt.offset, tt.length, tt.payloadLength); got != tt.want {
				t.Fatalf("binaryPayloadRangeFits(%d, %d, %d) = %t, want %t",
					tt.offset, tt.length, tt.payloadLength, got, tt.want)
			}
		})
	}
}

func TestLexBOSExtendedHeaderTruncationCRLFRecoveryParity(t *testing.T) {
	for _, tokenType := range []byte{128, 129, 130, 131} {
		t.Run(fmt.Sprintf("token-%d", tokenType), func(t *testing.T) {
			// The initial three-byte header read ends with CR. The extended read
			// cannot obtain all four bytes, so LF is consumed only during recovery.
			source := []byte{tokenType, 0, 0, '\r', '\n', '4', '2'}
			wantError := "binary object sequence: truncated header: need 4 bytes"
			wantInteger := Position{Offset: 5, Line: 2, Column: 1}
			wantEnd := Position{Offset: 7, Line: 2, Column: 3}

			nextLexer := New(source)
			if _, err := nextLexer.Next(); err == nil || !strings.Contains(err.Error(), wantError) {
				t.Fatalf("Next() error = %v, want diagnostic containing %q", err, wantError)
			}
			if got := nextLexer.position(); got != (Position{Offset: 4, Line: 2, Column: 1}) || !nextLexer.pendingCR {
				t.Fatalf("Next() after truncation = %+v/pendingCR=%t, want offset 4 line 2 column 1 / true", got, nextLexer.pendingCR)
			}
			number, err := nextLexer.Next()
			if err != nil || number.Kind != Integer || number.Value != int64(42) ||
				number.Start != wantInteger || number.End != wantEnd {
				t.Fatalf("Next() recovery = %#v, %v; want Integer(42) at %+v..%+v", number, err, wantInteger, wantEnd)
			}
			eof, err := nextLexer.Next()
			if err != nil || eof.Kind != EOF || eof.Start != wantEnd || eof.End != wantEnd {
				t.Fatalf("Next() EOF = %#v, %v; want EOF at %+v", eof, err, wantEnd)
			}

			allLexer := New(source)
			if tokens, err := allLexer.All(); tokens != nil || err == nil || !strings.Contains(err.Error(), wantError) {
				t.Fatalf("All() initial = %#v, %v; want diagnostic containing %q", tokens, err, wantError)
			}
			if got := allLexer.position(); got != (Position{Offset: 4, Line: 2, Column: 1}) || !allLexer.pendingCR {
				t.Fatalf("All() after truncation = %+v/pendingCR=%t, want offset 4 line 2 column 1 / true", got, allLexer.pendingCR)
			}
			recovered, err := allLexer.All()
			if err != nil || len(recovered) != 2 ||
				recovered[0].Kind != Integer || recovered[0].Value != int64(42) ||
				recovered[0].Start != wantInteger || recovered[0].End != wantEnd ||
				recovered[1].Kind != EOF || recovered[1].Start != wantEnd || recovered[1].End != wantEnd {
				t.Fatalf("All() recovery = %#v, %v; want Integer(42) and EOF at expected positions", recovered, err)
			}
			if got := allLexer.position(); got != wantEnd || allLexer.pendingCR {
				t.Fatalf("All() final position/pendingCR = %+v/%t, want %+v/false", got, allLexer.pendingCR, wantEnd)
			}
		})
	}
}

func TestLexBOSHeaderCRLFAcrossStagedReads(t *testing.T) {
	// The CR terminates the three-byte normal-header prefix; the LF is the
	// first byte of the staged extended-size read and must count as one CRLF.
	source := []byte{128, 0, 0, '\r', '\n', 0, 0, 0}
	_, err := New(source).Next()
	if err == nil || !strings.Contains(err.Error(), "extended sequence length exceeds input size") {
		t.Fatalf("Next() error = %v, want extended-size bounds error after staged CRLF", err)
	}
}

func TestLexBOSHeaderCRLFWithinStagedRead(t *testing.T) {
	// The CRLF pair is wholly inside the initial three-byte header read.
	// The header declares an impossible payload, but the pair must advance
	// the source position exactly once before bounds validation fails.
	source := []byte{128, '\r', '\n', 0, 0, 0}
	l := &Lexer{src: source, off: 1, line: 1, col: 2}
	_, err := l.scanBinaryObjectSequence(Position{Offset: 0, Line: 1, Column: 1}, 128)
	if err == nil || !strings.Contains(err.Error(), "extended sequence length exceeds input size") {
		t.Fatalf("scanBinaryObjectSequence() error = %v, want truncated-payload error", err)
	}
	if got := l.position(); got != (Position{Offset: 4, Line: 2, Column: 2}) {
		t.Fatalf("position = %+v, want offset 4 line 2 column 2", got)
	}
}

func TestLexBOSExtendedHeaderCRLFWithinSizeRead(t *testing.T) {
	// Keep a CRLF pair wholly inside the staged four-byte extended-size read.
	// The oversized declaration fails after the complete header is consumed.
	source := []byte{128, 0, 0, 1, 0, '\r', '\n', 0}
	l := New(source)
	_, err := l.Next()
	if err == nil || !strings.Contains(err.Error(), "extended sequence length exceeds input size") {
		t.Fatalf("Next() error = %v, want extended-size bounds error", err)
	}
	if got := l.position(); got != (Position{Offset: 8, Line: 2, Column: 2}) || l.pendingCR {
		t.Fatalf("position/pendingCR = %+v/%t, want offset 8 line 2 column 2 / false", got, l.pendingCR)
	}
}

func TestLexBOSExtendedHeaderCRLFCrossesIntoPayload(t *testing.T) {
	// The final byte of the extended-size field is CR and the first payload
	// byte is LF. The declared size is intentionally too short for one object
	// record, so decoding fails after the staged header read; the split CRLF
	// must already be represented exactly once in the lexer position.
	source := []byte{128, 0, 1, 0, 0, 0, 0, '\r', '\n', 0, 0, 0, 0}
	nextLexer := New(source)
	_, nextErr := nextLexer.Next()
	if nextErr == nil || !strings.Contains(nextErr.Error(), "top-level object count exceeds sequence bounds") {
		t.Fatalf("Next() error = %v, want short-payload object-count diagnostic", nextErr)
	}
	allLexer := New(source)
	_, allErr := allLexer.All()
	if allErr == nil || allErr.Error() != nextErr.Error() {
		t.Fatalf("All() error = %v, want same diagnostic as Next(): %v", allErr, nextErr)
	}
	wantPosition := Position{Offset: 8, Line: 2, Column: 1}
	if got := nextLexer.position(); got != wantPosition || !nextLexer.pendingCR {
		t.Fatalf("Next() position/pendingCR = %+v/%t, want %+v/true", got, nextLexer.pendingCR, wantPosition)
	}
	if got := allLexer.position(); got != wantPosition || !allLexer.pendingCR {
		t.Fatalf("All() position/pendingCR = %+v/%t, want %+v/true", got, allLexer.pendingCR, wantPosition)
	}
}

func TestLexBOSHeaderCRLFCrossesIntoPayload(t *testing.T) {
	// Exercise the staged header reader with a CR at the end of its three-byte
	// read and an LF as the first payload byte. The short declared payload then
	// fails bounds validation, but the CRLF must already have advanced one line.
	source := []byte{128, 1, 0, '\r', '\n'}
	l := &Lexer{src: source, off: 1, line: 1, col: 2}
	_, err := l.scanBinaryObjectSequence(Position{Offset: 0, Line: 1, Column: 1}, 128)
	if err == nil || !strings.Contains(err.Error(), "extended sequence length exceeds input size") {
		t.Fatalf("scanBinaryObjectSequence() error = %v, want truncated-payload error", err)
	}
	if got := l.position(); got != (Position{Offset: 4, Line: 2, Column: 1}) || !l.pendingCR {
		t.Fatalf("position/pendingCR = %+v/%t, want offset 4 line 2 column 1 / true", got, l.pendingCR)
	}
}

func TestLexBinaryObjectSequenceAcceptsUnalignedNameOffset(t *testing.T) {
	payload := bosObject(3, 1, 9, false)
	payload = append(payload, 0, 'n')
	tokens, err := New(bosNormal(128, 1, payload, false)).All()
	if err != nil {
		t.Fatalf("unaligned name offset was rejected: %v", err)
	}
	sequence := tokens[0].Value.(*BinaryObjectSequenceData)
	if got := sequence.Objects[0].Value; got != "n" {
		t.Fatalf("name value = %#v, want %q", got, "n")
	}
}

func TestLexBOSNameRangeRejectsUnalignedPayloadEnd(t *testing.T) {
	payload := bosObject(1, 0, 0, false)
	payload = append(payload, bosObject(3, 8, 17, false)...)
	payload = append(payload, []byte("abcdefgh")...)
	_, err := New(bosNormal(128, 2, payload, false)).Next()
	if err == nil || !strings.Contains(err.Error(), "name offset is outside sequence bounds") {
		t.Fatalf("Next() error = %v, want out-of-range unaligned name diagnostic", err)
	}
}

func TestASCII85DecodedCapacityBoundaries(t *testing.T) {
	if _, ok := ascii85DecodedCapacity(-1, 0); ok {
		t.Fatal("negative encoded length must be rejected")
	}
	if _, ok := ascii85DecodedCapacity(1, -1); ok {
		t.Fatal("negative zero shorthand count must be rejected")
	}
	if _, ok := ascii85DecodedCapacity(1, 2); ok {
		t.Fatal("zero shorthand count greater than encoded length must be rejected")
	}

	ordinary, ok := ascii85DecodedCapacity(5, 0)
	if !ok || ordinary != 12 {
		t.Fatalf("ordinary capacity = (%d, %v), want (12, true)", ordinary, ok)
	}
	withShorthand, ok := ascii85DecodedCapacity(3, 3)
	if !ok || withShorthand != 22 {
		t.Fatalf("shorthand capacity = (%d, %v), want (22, true)", withShorthand, ok)
	}

	maxInt := int(^uint(0) >> 1)
	ordinaryAtLimit := maxInt/5*4 + maxInt%5*4/5
	maxZeroTuples := (maxInt - ordinaryAtLimit - 8) / 4
	want := ordinaryAtLimit + maxZeroTuples*4 + 8
	got, ok := ascii85DecodedCapacity(maxInt, maxZeroTuples)
	if !ok || got != want {
		t.Fatalf("largest representable capacity = (%d, %v), want (%d, true)", got, ok, want)
	}
	if _, ok := ascii85DecodedCapacity(maxInt, maxZeroTuples+1); ok {
		t.Fatal("capacity beyond MaxInt must be rejected")
	}

	position := Position{Offset: 7, Line: 2, Column: 3}
	_, err := New(nil).decodeASCII85TokenWithCapacity(position, nil, maxInt, maxZeroTuples+1)
	lexErr, isLexError := err.(*LexError)
	if !isLexError || lexErr.Position != position || lexErr.Message != "invalid ASCII85 string: decoded payload exceeds implementation capacity" {
		t.Fatalf("capacity validation error = %#v, want positioned LexError", err)
	}

	// Exercise the decoder-error path directly; production scanning validates
	// the alphabet first, but this helper must still preserve its error contract.
	_, err = New(nil).decodeASCII85TokenWithCapacity(position, []byte("!"), 1, 0)
	lexErr, isLexError = err.(*LexError)
	if !isLexError || lexErr.Position != position || !strings.HasPrefix(lexErr.Message, "invalid ASCII85 string: ") {
		t.Fatalf("decoder error = %#v, want positioned ASCII85 LexError", err)
	}
}

func TestLexBinaryObjectSequenceNumericSignedBoundariesAcrossEncodings(t *testing.T) {
	encodings := []struct {
		name   string
		typ    byte
		little bool
	}{
		{name: "big-endian", typ: 128},
		{name: "little-endian", typ: 129, little: true},
		{name: "big-header-native-real", typ: 130},
		{name: "little-header-native-real", typ: 131, little: true},
	}
	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			for _, raw := range []uint32{0, 1, 0x7fffffff, 0x80000000, 0xffffffff} {
				t.Run(fmt.Sprintf("integer-%08x", raw), func(t *testing.T) {
					record := bosObject(1, 0, raw, encoding.little)
					tokens, err := New(bosNormal(encoding.typ, 1, record, encoding.little)).All()
					if err != nil {
						t.Fatalf("decode integer %#08x: %v", raw, err)
					}
					seq := tokens[0].Value.(*BinaryObjectSequenceData)
					got, ok := seq.Objects[0].Value.(int64)
					want := int64(int32(raw))
					if !ok || got != want {
						t.Fatalf("integer %#08x = %#v (%T), want %d", raw, seq.Objects[0].Value, seq.Objects[0].Value, want)
					}
				})
			}

			for _, scale := range []uint16{1, 31} {
				for _, raw := range []uint32{0x7fffffff, 0x80000000} {
					t.Run(fmt.Sprintf("fixed-scale-%d-%08x", scale, raw), func(t *testing.T) {
						record := bosObject(2, scale, raw, encoding.little)
						tokens, err := New(bosNormal(encoding.typ, 1, record, encoding.little)).All()
						if err != nil {
							t.Fatalf("decode fixed-point %#08x at scale %d: %v", raw, scale, err)
						}
						got, ok := tokens[0].Value.(*BinaryObjectSequenceData).Objects[0].Value.(float64)
						want := math.Ldexp(float64(int32(raw)), -int(scale))
						if !ok || got != want {
							t.Fatalf("fixed-point %#08x at scale %d = %#v, want %.17g", raw, scale, got, want)
						}
					})
				}
			}
		})
	}
}

func TestLexBinaryObjectSequenceExecutableBitAcrossSupportedObjectTypes(t *testing.T) {
	encodings := []struct {
		name   string
		typ    byte
		little bool
	}{
		{name: "big-endian", typ: 128},
		{name: "little-endian", typ: 129, little: true},
		{name: "big-header-native-real", typ: 130},
		{name: "little-header-native-real", typ: 131, little: true},
	}
	objects := []struct {
		name   string
		code   byte
		length uint16
		value  uint32
	}{
		{name: "null", code: 0},
		{name: "integer", code: 1, value: 42},
		{name: "real", code: 2, value: 0x3fc00000},
		{name: "name-system-index", code: 3, length: 0xffff, value: 7},
		{name: "boolean", code: 4, value: 1},
		{name: "empty-string", code: 5, value: 0xffffffff},
		{name: "immediately-evaluated-name-system-index", code: 6, length: 0xffff, value: 7},
		{name: "empty-array", code: 9, value: 0xffffffff},
		{name: "mark", code: 10},
	}
	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			for _, object := range objects {
				for _, executable := range []bool{false, true} {
					name := object.name + "/literal"
					code := object.code
					if executable {
						name = object.name + "/executable"
						code |= 0x80
					}
					t.Run(name, func(t *testing.T) {
						record := bosObject(code, object.length, object.value, encoding.little)
						tokens, err := New(bosNormal(encoding.typ, 1, record, encoding.little)).All()
						if err != nil {
							t.Fatalf("decode object type %d executable=%v: %v", object.code, executable, err)
						}
						if len(tokens) != 2 || tokens[0].Kind != BinaryObjectSequence {
							t.Fatalf("tokens = %#v, want BOS and EOF", tokens)
						}
						seq := tokens[0].Value.(*BinaryObjectSequenceData)
						if len(seq.Objects) != 1 {
							t.Fatalf("decoded object count = %d, want 1", len(seq.Objects))
						}
						got := seq.Objects[0]
						if got.Type != object.code || got.Executable != executable {
							t.Fatalf("decoded object = %#v, want type %d executable=%v", got, object.code, executable)
						}
					})
				}
			}
		})
	}
}

func TestLexBinaryObjectSequenceCharacterPayloadsPreserveRawBytes(t *testing.T) {
	encodings := []struct {
		name   string
		typ    byte
		little bool
	}{
		{name: "big-endian", typ: 128},
		{name: "little-endian", typ: 129, little: true},
		{name: "big-header-native-real", typ: 130},
		{name: "little-header-native-real", typ: 131, little: true},
	}
	// PostScript character data is byte-oriented: the Name deliberately
	// contains invalid UTF-8, while the String contains a three-byte rune.
	nameBytes := []byte{0xff, 0xc3, 0xa9}
	stringBytes := []byte{0xe2, 0x82, 0xac}
	wantName, wantString := string(nameBytes), string(stringBytes)

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			payload := bosObject(3, uint16(len(nameBytes)), 16, encoding.little)
			payload = append(payload, bosObject(5, uint16(len(stringBytes)), 19, encoding.little)...)
			payload = append(payload, nameBytes...)
			payload = append(payload, stringBytes...)

			tokens, err := New(bosNormal(encoding.typ, 2, payload, encoding.little)).All()
			if err != nil {
				t.Fatalf("decode raw character bytes: %v", err)
			}
			if len(tokens) != 2 || tokens[0].Kind != BinaryObjectSequence || tokens[1].Kind != EOF {
				t.Fatalf("tokens = %#v, want BOS and EOF", tokens)
			}
			seq, ok := tokens[0].Value.(*BinaryObjectSequenceData)
			if !ok || len(seq.Objects) != 2 {
				t.Fatalf("decoded sequence = %#v, want two objects", tokens[0].Value)
			}
			if got := seq.Objects[0].Value; got != wantName {
				t.Errorf("Name bytes = % x, want % x", []byte(got.(string)), nameBytes)
			}
			if got := seq.Objects[1].Value; got != wantString {
				t.Errorf("String bytes = % x, want % x", []byte(got.(string)), stringBytes)
			}
			if got := len(seq.Objects[0].Value.(string)); got != len(nameBytes) {
				t.Errorf("Name byte length = %d, want %d", got, len(nameBytes))
			}
			if got := len(seq.Objects[1].Value.(string)); got != len(stringBytes) {
				t.Errorf("String byte length = %d, want %d", got, len(stringBytes))
			}
		})
	}
}

func TestLexBOSSemanticErrorCRLFPayloadRecoveryAcrossHeaders(t *testing.T) {
	encodings := []struct {
		name   string
		typ    byte
		little bool
	}{
		{name: "big-endian", typ: 128},
		{name: "little-endian", typ: 129, little: true},
		{name: "big-header-native-real", typ: 130},
		{name: "little-header-native-real", typ: 131, little: true},
	}

	for _, encoding := range encodings {
		for _, extended := range []bool{false, true} {
			headerSize := 4
			headerName := "normal"
			payload := []byte("\r\n42 tail")
			var source []byte
			if !extended {
				source = bosNormal(encoding.typ, 1, payload, encoding.little)
			} else {
				headerSize = 8
				headerName = "extended"
				source = []byte{encoding.typ, 0, 0, 1, 0, 0, 0, 0}
				if encoding.little {
					binary.LittleEndian.PutUint16(source[2:4], 1)
					binary.LittleEndian.PutUint32(source[4:8], uint32(headerSize+len(payload)))
				} else {
					binary.BigEndian.PutUint16(source[2:4], 1)
					binary.BigEndian.PutUint32(source[4:8], uint32(headerSize+len(payload)))
				}
				source = append(source, payload...)
			}

			t.Run(encoding.name+"/"+headerName, func(t *testing.T) {
				lexer := New(source)
				_, err := lexer.Next()
				var lexErr *LexError
				if !errors.As(err, &lexErr) {
					t.Fatalf("first Next() error = %T %v, want *LexError", err, err)
				}
				if !strings.Contains(lexErr.Message, "undefined type code 13") {
					t.Fatalf("error = %q, want malformed BOS record at CR", lexErr.Message)
				}
				if lexer.off != headerSize ||
					lexer.position() != (Position{Offset: headerSize, Line: 1, Column: headerSize + 1}) {
					t.Fatalf("cursor after BOS failure = %d / %+v, want header boundary %d",
						lexer.off, lexer.position(), headerSize)
				}

				number, nextErr := lexer.Next()
				if nextErr != nil {
					t.Fatalf("Next() after BOS failure: %v", nextErr)
				}
				if number.Kind != Integer || number.Value != int64(42) ||
					number.Start != (Position{Offset: headerSize + 2, Line: 2, Column: 1}) ||
					number.End != (Position{Offset: headerSize + 4, Line: 2, Column: 3}) {
					t.Fatalf("recovered integer = %#v, want 42 at %d (2:1)..%d (2:3)",
						number, headerSize+2, headerSize+4)
				}

				name, nextErr := lexer.Next()
				if nextErr != nil {
					t.Fatalf("Next() after recovered integer: %v", nextErr)
				}
				if name.Kind != Name || name.Value != "tail" ||
					name.Start != (Position{Offset: headerSize + 5, Line: 2, Column: 4}) ||
					name.End != (Position{Offset: headerSize + 9, Line: 2, Column: 8}) {
					t.Fatalf("recovered name = %#v, want tail at %d (2:4)..%d (2:8)",
						name, headerSize+5, headerSize+9)
				}

				eof, nextErr := lexer.Next()
				if nextErr != nil || eof.Kind != EOF ||
					eof.Start != (Position{Offset: len(source), Line: 2, Column: 8}) {
					t.Fatalf("final Next() = %#v, %v; want EOF at %d (2:8)",
						eof, nextErr, len(source))
				}
			})
		}
	}
}

func TestLexBOSAllRecoveryAfterDecodeErrorAcrossHeaders(t *testing.T) {
	encodings := []struct {
		name   string
		typ    byte
		little bool
	}{
		{name: "big-endian", typ: 128},
		{name: "little-endian", typ: 129, little: true},
		{name: "big-endian-native-real", typ: 130},
		{name: "little-endian-native-real", typ: 131, little: true},
	}

	for _, encoding := range encodings {
		for _, extended := range []bool{false, true} {
			headerSize := 4
			headerName := "normal"
			payload := []byte("\r\n42 tail")
			var source []byte
			if !extended {
				source = bosNormal(encoding.typ, 1, payload, encoding.little)
			} else {
				headerSize = 8
				headerName = "extended"
				source = []byte{encoding.typ, 0, 0, 1, 0, 0, 0, 0}
				if encoding.little {
					binary.LittleEndian.PutUint16(source[2:4], 1)
					binary.LittleEndian.PutUint32(source[4:8], uint32(headerSize+len(payload)))
				} else {
					binary.BigEndian.PutUint16(source[2:4], 1)
					binary.BigEndian.PutUint32(source[4:8], uint32(headerSize+len(payload)))
				}
				source = append(source, payload...)
			}

			t.Run(encoding.name+"/"+headerName, func(t *testing.T) {
				lexer := New(source)
				partial, err := lexer.All()
				var lexErr *LexError
				if !errors.As(err, &lexErr) {
					t.Fatalf("first All() error = %T (%v), want *LexError", err, err)
				}
				if partial != nil {
					t.Fatalf("first All() tokens = %#v, want nil on lexical failure", partial)
				}
				if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
					t.Errorf("error position = %+v, want BOS token start", lexErr.Position)
				}
				if !strings.Contains(lexErr.Message, "undefined type code 13") {
					t.Errorf("error message = %q, want malformed BOS record", lexErr.Message)
				}
				if lexer.off != headerSize ||
					lexer.position() != (Position{Offset: headerSize, Line: 1, Column: headerSize + 1}) {
					t.Fatalf("cursor after All() error = %d / %+v, want payload boundary %d",
						lexer.off, lexer.position(), headerSize)
				}

				tokens, resumeErr := lexer.All()
				if resumeErr != nil {
					t.Fatalf("All() after BOS error: %v", resumeErr)
				}
				if len(tokens) != 3 {
					t.Fatalf("recovered All() returned %d tokens, want Integer, Name, EOF: %#v", len(tokens), tokens)
				}
				if tokens[0].Kind != Integer || tokens[0].Value != int64(42) ||
					tokens[0].Start != (Position{Offset: headerSize + 2, Line: 2, Column: 1}) ||
					tokens[0].End != (Position{Offset: headerSize + 4, Line: 2, Column: 3}) {
					t.Errorf("recovered integer = %#v, want 42 at %d (2:1)..%d (2:3)",
						tokens[0], headerSize+2, headerSize+4)
				}
				if tokens[1].Kind != Name || tokens[1].Value != "tail" ||
					tokens[1].Start != (Position{Offset: headerSize + 5, Line: 2, Column: 4}) ||
					tokens[1].End != (Position{Offset: headerSize + 9, Line: 2, Column: 8}) {
					t.Errorf("recovered name = %#v, want tail at %d (2:4)..%d (2:8)",
						tokens[1], headerSize+5, headerSize+9)
				}
				wantEOF := Position{Offset: len(source), Line: 2, Column: 8}
				if tokens[2].Kind != EOF || tokens[2].Start != wantEOF || tokens[2].End != wantEOF {
					t.Errorf("recovered EOF = %#v, want stable position %+v", tokens[2], wantEOF)
				}

				repeated, repeatErr := lexer.All()
				if repeatErr != nil || len(repeated) != 1 ||
					repeated[0].Kind != EOF || repeated[0].Start != wantEOF || repeated[0].End != wantEOF {
					t.Errorf("repeated All() = %#v, error = %v; want one stable EOF at %+v",
						repeated, repeatErr, wantEOF)
				}
			})
		}
	}
}

// TestLexBinaryTokenIntroducersRemainDataInStringsAndComments exhaustively
// checks every byte reserved as a binary token introducer in the contexts where
// PostScript treats it as ordinary source data.
func TestLexBinaryTokenIntroducersRemainDataInStringsAndComments(t *testing.T) {
	for value := 128; value <= 159; value++ {
		b := byte(value)
		t.Run(fmt.Sprintf("byte-%d", value), func(t *testing.T) {
			stringSource := []byte{'(', b, ')'}
			stringTokens, err := New(stringSource).All()
			if err != nil {
				t.Fatalf("lex parenthesized string containing byte %d: %v", value, err)
			}
			if len(stringTokens) != 2 || stringTokens[0].Kind != String ||
				stringTokens[0].Value != string([]byte{b}) ||
				stringTokens[0].Text != string(stringSource) ||
				stringTokens[1].Kind != EOF {
				t.Fatalf("string tokens for byte %d = %#v, want one-byte String and EOF", value, stringTokens)
			}

			commentAtEOF := []byte{'%', b}
			eofTokens, err := New(commentAtEOF).All()
			if err != nil {
				t.Fatalf("lex comment containing byte %d through EOF: %v", value, err)
			}
			wantEOF := Position{Offset: len(commentAtEOF), Line: 1, Column: len(commentAtEOF) + 1}
			if len(eofTokens) != 1 || eofTokens[0].Kind != EOF ||
				eofTokens[0].Start != wantEOF || eofTokens[0].End != wantEOF {
				t.Fatalf("comment-at-EOF tokens for byte %d = %#v, want EOF at %+v", value, eofTokens, wantEOF)
			}

			for _, ending := range []struct {
				name string
				text string
			}{
				{name: "LF", text: "\n"},
				{name: "CR", text: "\r"},
				{name: "CRLF", text: "\r\n"},
				{name: "FormFeed", text: "\f"},
			} {
				t.Run("comment/"+ending.name, func(t *testing.T) {
					commentSource := append([]byte{'%', b}, []byte(ending.text+"tail")...)
					commentTokens, err := New(commentSource).All()
					if err != nil {
						t.Fatalf("lex comment containing byte %d with %s ending: %v", value, ending.name, err)
					}
					if len(commentTokens) != 2 || commentTokens[0].Kind != Name ||
						commentTokens[0].Value != "tail" || commentTokens[1].Kind != EOF {
						t.Fatalf("comment tokens for byte %d with %s ending = %#v, want Name(tail) and EOF", value, ending.name, commentTokens)
					}
				})
			}
		})
	}
}

// TestLexRadixIntegerOverflowIsAtomicAndMatchesNext checks the unsigned
// 64-bit radix boundary for every PLRM-supported base and verifies that
// overflow recovery is identical for All() and incremental Next().
func TestLexRadixIntegerOverflowIsAtomicAndMatchesNext(t *testing.T) {
	twoTo64 := new(big.Int).Lsh(big.NewInt(1), 64)
	maxUint64 := new(big.Int).Sub(new(big.Int).Set(twoTo64), big.NewInt(1))

	for base := 2; base <= 36; base++ {
		base := base
		t.Run(fmt.Sprintf("base-%02d", base), func(t *testing.T) {
			valid := fmt.Sprintf("%d#%s", base, maxUint64.Text(base))
			value, ok := parseNumber(valid)
			if !ok || value != int64(-1) {
				t.Fatalf("parseNumber(%q) = (%#v, %v), want int64(-1) bit pattern", valid, value, ok)
			}
			validTokens, err := New([]byte(valid)).All()
			if err != nil || len(validTokens) != 2 || validTokens[0].Kind != Integer ||
				validTokens[0].Value != int64(-1) || validTokens[1].Kind != EOF {
				t.Fatalf("lex maximum radix value %q = (%#v, %v), want Integer(-1), EOF", valid, validTokens, err)
			}

			overflow := fmt.Sprintf("%d#%s", base, twoTo64.Text(base))
			if !numericSyntax(overflow) {
				t.Fatalf("numericSyntax(%q) = false, want numeric token classified before range check", overflow)
			}
			source := "7\r\n" + overflow + " suffix"
			wantError := Position{Offset: 3, Line: 2, Column: 1}
			wantCursor := Position{Offset: 3 + len(overflow), Line: 2, Column: len(overflow) + 1}
			wantSuffixStart := Position{Offset: 4 + len(overflow), Line: 2, Column: len(overflow) + 2}
			wantSuffixEnd := Position{Offset: 10 + len(overflow), Line: 2, Column: len(overflow) + 8}

			allLexer := New([]byte(source))
			allTokens, allErr := allLexer.All()
			if allTokens != nil {
				t.Fatalf("All() tokens = %#v, want nil partial result on radix overflow", allTokens)
			}
			var allLexErr *LexError
			if !errors.As(allErr, &allLexErr) {
				t.Fatalf("All() error = %T (%v), want *LexError", allErr, allErr)
			}
			if allLexErr.Message != "numeric value exceeds implementation range" {
				t.Errorf("All() error message = %q, want numeric range diagnostic", allLexErr.Message)
			}
			if allLexErr.Position != wantError {
				t.Errorf("All() error position = %+v, want %+v", allLexErr.Position, wantError)
			}
			if allLexer.position() != wantCursor {
				t.Errorf("All() cursor = %+v, want offending token end %+v", allLexer.position(), wantCursor)
			}

			nextLexer := New([]byte(source))
			prefix, err := nextLexer.Next()
			if err != nil || prefix.Kind != Integer || prefix.Value != int64(7) {
				t.Fatalf("first Next() = (%#v, %v), want Integer(7)", prefix, err)
			}
			_, nextErr := nextLexer.Next()
			var nextLexErr *LexError
			if !errors.As(nextErr, &nextLexErr) {
				t.Fatalf("overflow Next() error = %T (%v), want *LexError", nextErr, nextErr)
			}
			if nextLexErr.Message != allLexErr.Message || nextLexErr.Position != allLexErr.Position {
				t.Errorf("All()/Next() errors differ: All=%+v, Next=%+v", allLexErr, nextLexErr)
			}
			if nextLexer.position() != wantCursor {
				t.Errorf("incremental Next() cursor = %+v, want %+v", nextLexer.position(), wantCursor)
			}

			for _, lexer := range []*Lexer{allLexer, nextLexer} {
				suffix, suffixErr := lexer.Next()
				if suffixErr != nil {
					t.Fatalf("Next() after radix overflow: %v", suffixErr)
				}
				if suffix.Kind != Name || suffix.Text != "suffix" || suffix.Value != "suffix" ||
					suffix.Start != wantSuffixStart || suffix.End != wantSuffixEnd {
					t.Errorf("recovered suffix = %#v, want Name(suffix) span [%+v, %+v)",
						suffix, wantSuffixStart, wantSuffixEnd)
				}
				eof, eofErr := lexer.Next()
				if eofErr != nil || eof.Kind != EOF {
					t.Errorf("Next() after recovered suffix = (%#v, %v), want EOF", eof, eofErr)
				}
			}
		})
	}
}



func TestLexBOSRecoveryContinuesIntoFollowingSequence(t *testing.T) {
	encodings := []struct {
		name   string
		typ    byte
		little bool
	}{
		{name: "big-endian", typ: 128},
		{name: "little-endian", typ: 129, little: true},
		{name: "big-endian-native-real", typ: 130},
		{name: "little-endian-native-real", typ: 131, little: true},
	}
	for _, encoding := range encodings {
		for _, extended := range []bool{false, true} {
			headerSize := 4
			headerName := "normal"
			if extended {
				headerSize = 8
				headerName = "extended"
			}
			makeSequence := func(payload []byte) []byte {
				if !extended {
					return bosNormal(encoding.typ, 1, payload, encoding.little)
				}
				header := []byte{encoding.typ, 0, 0, 0, 0, 0, 0, 0}
				if encoding.little {
					binary.LittleEndian.PutUint16(header[2:4], 1)
					binary.LittleEndian.PutUint32(header[4:8], uint32(len(header)+len(payload)))
				} else {
					binary.BigEndian.PutUint16(header[2:4], 1)
					binary.BigEndian.PutUint32(header[4:8], uint32(len(header)+len(payload)))
				}
				return append(header, payload...)
			}
			t.Run(encoding.name+"/"+headerName, func(t *testing.T) {
				firstValid := makeSequence(bosObject(1, 0, 11, encoding.little))
				badPayload := []byte("42\nxxxxx")
				badSequence := makeSequence(badPayload)
				lastValid := makeSequence(bosObject(1, 0, 77, encoding.little))
				source := append(append(append([]byte{}, firstValid...), badSequence...), lastValid...)
				badStart := len(firstValid)
				payloadStart := badStart + headerSize
				lastStart := payloadStart + len(badPayload)

				l := New(source)
				first, err := l.Next()
				if err != nil || first.Kind != BinaryObjectSequence || first.Start.Offset != 0 || first.End.Offset != badStart {
					t.Fatalf("first token = %#v, %v; want first valid BOS ending at %d", first, err, badStart)
				}
				_, err = l.Next()
				var lexErr *LexError
				if !errors.As(err, &lexErr) || lexErr.Position.Offset != badStart || !strings.Contains(lexErr.Message, "undefined type code 52") {
					t.Fatalf("malformed BOS error = %#v, %v; want error at %d", lexErr, err, badStart)
				}
				if l.off != payloadStart {
					t.Fatalf("cursor = %d, want malformed payload start %d", l.off, payloadStart)
				}
				number, err := l.Next()
				if err != nil || number.Kind != Integer || number.Value != int64(42) ||
					number.Start.Offset != payloadStart || number.Start.Line != 1 || number.Start.Column != payloadStart+1 {
					t.Fatalf("recovered integer = %#v, %v; want start at payload boundary", number, err)
				}
				name, err := l.Next()
				if err != nil || name.Kind != Name || name.Value != "xxxxx" ||
					name.Start.Offset != payloadStart+3 || name.Start.Line != 2 || name.Start.Column != 1 {
					t.Fatalf("recovered name = %#v, %v; want line 2 column 1", name, err)
				}
				last, err := l.Next()
				if err != nil || last.Kind != BinaryObjectSequence || last.Start.Offset != lastStart ||
					last.Start.Line != 2 || last.Start.Column != 6 || last.End.Offset != len(source) {
					t.Fatalf("following BOS = %#v, %v; want [%d,%d) at line 2 column 6", last, err, lastStart, len(source))
				}
				lastData, ok := last.Value.(*BinaryObjectSequenceData)
				if !ok || len(lastData.Objects) != 1 || lastData.Objects[0].Value != int64(77) {
					t.Fatalf("following BOS data = %#v, want integer object 77", last.Value)
				}
				eof, err := l.Next()
				if err != nil || eof.Kind != EOF || eof.Start.Offset != len(source) {
					t.Fatalf("EOF = %#v, %v; want offset %d", eof, err, len(source))
				}

				allLexer := New(source)
				initial, allErr := allLexer.All()
				if initial != nil || !errors.As(allErr, &lexErr) || lexErr.Position.Offset != badStart {
					t.Fatalf("initial All() = %#v, %#v; want error at %d", initial, allErr, badStart)
				}
				recovered, allErr := allLexer.All()
				if allErr != nil || len(recovered) != 4 {
					t.Fatalf("recovered All() = %#v, %v; want integer, name, BOS, EOF", recovered, allErr)
				}
				if recovered[0].Kind != Integer || recovered[0].Value != int64(42) ||
					recovered[0].Start.Offset != payloadStart || recovered[0].Start.Line != 1 || recovered[0].Start.Column != payloadStart+1 ||
					recovered[1].Kind != Name || recovered[1].Value != "xxxxx" ||
					recovered[1].Start.Offset != payloadStart+3 || recovered[1].Start.Line != 2 || recovered[1].Start.Column != 1 ||
					recovered[2].Kind != BinaryObjectSequence || recovered[2].Start.Offset != lastStart ||
					recovered[2].Start.Line != 2 || recovered[2].Start.Column != 6 ||
					recovered[3].Kind != EOF || recovered[3].Start.Offset != len(source) {
					t.Errorf("recovered token chain = %#v; want 42, xxxxx, BOS, EOF with matching source positions", recovered)
				}
				recoveredData, ok := recovered[2].Value.(*BinaryObjectSequenceData)
				if !ok || len(recoveredData.Objects) != 1 || recoveredData.Objects[0].Value != int64(77) {
					t.Errorf("All() following BOS data = %#v, want integer object 77", recovered[2].Value)
				}
			})
		}
	}
}



func TestLexBinaryObjectSequenceAllCharacterDataBoundaryErrors(t *testing.T) {
	for _, encoding := range []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	} {
		t.Run(encoding.name, func(t *testing.T) {
			tests := []struct {
				name       string
				topLevel   byte
				payload    []byte
				wantError  string
			}{
				{
					name:      "character data overlaps object record",
					topLevel:  1,
					payload:   bosObject(5, 1, 0, encoding.little),
					wantError: "overlaps string or name data",
				},
				{
					name:      "maximum offset does not wrap",
					topLevel:  1,
					payload:   bosObject(5, 1, 0xffffffff, encoding.little),
					wantError: "string offset is outside sequence bounds",
				},
				{
					name:      "offset plus maximum length does not wrap",
					topLevel:  1,
					payload:   bosObject(5, 0xffff, 0xfffffffe, encoding.little),
					wantError: "string offset is outside sequence bounds",
				},
				{
					name:      "maximum length exceeds available payload",
					topLevel:  1,
					payload:   append(bosObject(5, 0xffff, 8, encoding.little), bosObject(1, 0, 0, encoding.little)...),
					wantError: "string offset is outside sequence bounds",
				},
				{
					name:      "unreachable invalid record",
					topLevel:  1,
					payload:   append(bosObject(1, 0, 7, encoding.little), bosObject(127, 0, 0, encoding.little)...),
					wantError: "undefined type code",
				},
				{
					name:      "top-level count includes character data",
					topLevel:  3,
					payload:   append(append(bosObject(5, 8, 16, encoding.little), bosObject(1, 0, 0, encoding.little)...), []byte("abcdefgh")...),
					wantError: "top-level object count exceeds object-record region",
				},
			}
			for _, tc := range tests {
				t.Run(tc.name, func(t *testing.T) {
					input := bosNormal(encoding.tokenType, tc.topLevel, tc.payload, encoding.little)
					l := New(input)
					tokens, err := l.All()
					var lexErr *LexError
					if err == nil || !errors.As(err, &lexErr) {
						t.Fatalf("All() = %#v, %v; want positioned BOS validation error", tokens, err)
					}
					if !strings.Contains(lexErr.Message, tc.wantError) {
						t.Errorf("All() error = %q, want substring %q", lexErr.Message, tc.wantError)
					}
					if tokens != nil {
						t.Errorf("All() returned partial tokens %#v; want nil", tokens)
					}
					if l.off != 4 || l.position() != (Position{Offset: 4, Line: 1, Column: 5}) {
						t.Errorf("All() rollback = offset %d position %+v; want BOS payload boundary", l.off, l.position())
					}
					if !bytes.Equal(l.src[l.off:], tc.payload) {
						t.Errorf("All() changed unread payload: got %v, want %v", l.src[l.off:], tc.payload)
					}
				})
			}
		})
	}
}


func TestLexBinaryObjectSequenceAllHeaderFailureCursorParity(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	}
	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			tests := []struct {
				name        string
				source      []byte
				wantMessage string
			}{
				{
					name:        "normal header truncation",
					source:      []byte{encoding.tokenType, 1},
					wantMessage: "truncated header: need 3 bytes",
				},
				{
					name:        "extended header truncation",
					source:      []byte{encoding.tokenType, 0, 0, 1, 0, 0},
					wantMessage: "truncated header: need 4 bytes",
				},
				{
					name:        "truncated payload",
					source:      []byte{encoding.tokenType, 1, 0, 12, 1, 0, 0, 0},
					wantMessage: "extended sequence length exceeds input size",
				},
				{
					name: "extended declared size below header",
					source: func() []byte {
						source := make([]byte, 8)
						source[0] = encoding.tokenType
						if encoding.little {
							binary.LittleEndian.PutUint16(source[2:4], 1)
							binary.LittleEndian.PutUint32(source[4:8], 7)
						} else {
							binary.BigEndian.PutUint16(source[2:4], 1)
							binary.BigEndian.PutUint32(source[4:8], 7)
						}
						return source
					}(),
					wantMessage: "sequence length is smaller than its header",
				},
			}
			for _, tc := range tests {
				t.Run(tc.name, func(t *testing.T) {
					nextLexer := New(tc.source)
					_, nextErr := nextLexer.Next()
					allLexer := New(tc.source)
					tokens, allErr := allLexer.All()

					var nextLexErr, allLexErr *LexError
					if !errors.As(nextErr, &nextLexErr) || !errors.As(allErr, &allLexErr) {
						t.Fatalf("Next() error = %v; All() = %#v, %v; want LexError from both", nextErr, tokens, allErr)
					}
					if !strings.Contains(nextLexErr.Message, tc.wantMessage) ||
						!strings.Contains(allLexErr.Message, tc.wantMessage) {
						t.Fatalf("Next() error = %q; All() error = %q; want %q", nextLexErr.Message, allLexErr.Message, tc.wantMessage)
					}
					if allLexErr.Message != nextLexErr.Message || allLexErr.Position != nextLexErr.Position {
						t.Errorf("error parity: Next() = %+v; All() = %+v", nextLexErr, allLexErr)
					}
					if tokens != nil {
						t.Errorf("All() returned partial tokens %#v; want nil", tokens)
					}
					if allLexer.off != nextLexer.off || allLexer.position() != nextLexer.position() {
						t.Errorf("cursor parity: Next() offset=%d position=%+v; All() offset=%d position=%+v",
							nextLexer.off, nextLexer.position(), allLexer.off, allLexer.position())
					}
					if !bytes.Equal(allLexer.src[allLexer.off:], nextLexer.src[nextLexer.off:]) {
						t.Errorf("remaining input differs: Next() %v; All() %v",
							nextLexer.src[nextLexer.off:], allLexer.src[allLexer.off:])
					}
				})
			}
		})
	}
}


func TestLexBOSAllRecoveryAcrossMultipleMalformedSequences(t *testing.T) {
	encodings := []struct {
		name   string
		typ    byte
		little bool
	}{
		{"big-endian", 128, false},
		{"little-endian", 129, true},
		{"big-endian-native-real", 130, false},
		{"little-endian-native-real", 131, true},
	}
	lineEndings := []struct {
		name            string
		bytes           []byte
		separator       []byte
		secondBytes     []byte
		secondSeparator []byte
	}{
		{"LF", []byte("\n"), nil, []byte("\n"), nil},
		{"CR", []byte("\r"), nil, []byte("\r"), nil},
		{"CRLF", []byte("\r\n"), nil, []byte("\r\n"), nil},
		{"CRLF-split-at-payload-boundary", []byte("\r"), []byte("\n"), []byte("\r"), []byte("\n")},
		{"mixed-LF-then-split-CRLF", []byte("\n"), nil, []byte("\r"), []byte("\n")},
		{"mixed-split-CRLF-then-CR", []byte("\r"), []byte("\n"), []byte("\r"), nil},
	}
	for _, encoding := range encodings {
		for _, lineEnding := range lineEndings {
		for _, extended := range []bool{false, true} {
			headerSize := 4
			headerName := "normal"
			if extended {
				headerSize = 8
				headerName = "extended"
			}
			makeSequence := func(payload []byte) []byte {
				if !extended {
					return bosNormal(encoding.typ, 1, payload, encoding.little)
				}
				header := []byte{encoding.typ, 0, 0, 0, 0, 0, 0, 0}
				if encoding.little {
					binary.LittleEndian.PutUint16(header[2:4], 1)
					binary.LittleEndian.PutUint32(header[4:8], uint32(headerSize+len(payload)))
				} else {
					binary.BigEndian.PutUint16(header[2:4], 1)
					binary.BigEndian.PutUint32(header[4:8], uint32(headerSize+len(payload)))
				}
				return append(header, payload...)
			}

			t.Run(encoding.name+"/"+headerName+"/"+lineEnding.name, func(t *testing.T) {
				firstBad := makeSequence(append([]byte("11"), lineEnding.bytes...))
				secondBad := makeSequence(append([]byte("22"), lineEnding.secondBytes...))
				valid := makeSequence(bosObject(1, 0, 77, encoding.little))
				source := append([]byte{}, firstBad...)
				source = append(source, lineEnding.separator...)
				secondStart := len(source)
				source = append(source, secondBad...)
				source = append(source, lineEnding.secondSeparator...)
				validStart := len(source)
				source = append(source, valid...)

				l := New(source)
				tokens, err := l.All()
				var firstErr *LexError
				if !errors.As(err, &firstErr) || tokens != nil {
					t.Fatalf("initial All() = %#v, %v; want nil tokens and first BOS LexError", tokens, err)
				}
				if firstErr.Position.Offset != 0 || !strings.Contains(firstErr.Message, "top-level object count exceeds sequence bounds") {
					t.Fatalf("first BOS error = %+v, want top-level object count bounds error at offset 0", firstErr)
				}
				if l.off != headerSize || l.position() != (Position{Offset: headerSize, Line: 1, Column: headerSize + 1}) {
					t.Fatalf("cursor after first BOS error = %d / %+v, want payload boundary %d at line 1", l.off, l.position(), headerSize)
				}

				number, err := l.Next()
				if err != nil || number.Kind != Integer || number.Value != int64(11) ||
					number.Start != (Position{Offset: headerSize, Line: 1, Column: headerSize + 1}) ||
					number.End != (Position{Offset: headerSize + 2, Line: 1, Column: headerSize + 3}) {
					t.Fatalf("first recovery token = %#v, %v; want Integer(11)", number, err)
				}
				_, err = l.Next()
				var secondErr *LexError
				if !errors.As(err, &secondErr) || secondErr.Position != (Position{Offset: secondStart, Line: 2, Column: 1}) ||
					!strings.Contains(secondErr.Message, "top-level object count exceeds sequence bounds") {
					t.Fatalf("second malformed BOS error = %v; want LexError at %d", err, secondStart)
				}
				if l.off != secondStart+headerSize ||
					l.position() != (Position{Offset: secondStart + headerSize, Line: 2, Column: headerSize + 1}) {
					t.Fatalf("cursor after second BOS error = %d / %+v, want line 2 payload boundary", l.off, l.position())
				}

				recovered, resumeErr := l.All()
				if resumeErr != nil {
					t.Fatalf("All() resume after second malformed BOS: %v", resumeErr)
				}
				if len(recovered) != 3 || recovered[0].Kind != Integer || recovered[0].Value != int64(22) ||
					recovered[0].Start != (Position{Offset: secondStart + headerSize, Line: 2, Column: headerSize + 1}) ||
					recovered[0].End != (Position{Offset: secondStart + headerSize + 2, Line: 2, Column: headerSize + 3}) ||
					recovered[1].Kind != BinaryObjectSequence ||
					recovered[1].Start != (Position{Offset: validStart, Line: 3, Column: 1}) ||
					recovered[2].Kind != EOF || recovered[2].Start.Offset != len(source) {
					t.Fatalf("second recovery = %#v, want Integer(22), valid BOS, EOF", recovered)
				}
				data, ok := recovered[1].Value.(*BinaryObjectSequenceData)
				if !ok || len(data.Objects) != 1 || data.Objects[0].Value != int64(77) {
					t.Errorf("following valid BOS data = %#v, want Integer(77)", recovered[1].Value)
				}
				wantEOF := Position{Offset: len(source), Line: 3, Column: len(valid) + 1}
				repeated, repeatErr := l.All()
				if repeatErr != nil || len(repeated) != 1 || repeated[0].Kind != EOF ||
					repeated[0].Start != wantEOF || repeated[0].End != wantEOF {
					t.Errorf("repeated All() = %#v, %v; want stable EOF at %+v", repeated, repeatErr, wantEOF)
				}
			})
		}
		}
	}
}


func TestLexBinaryObjectSequenceReservedLengthFieldDomainsExhaustive(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-ieee", 128, false},
		{"little-ieee", 129, true},
		{"big-native", 130, false},
		{"little-native", 131, true},
	}
	objectTypes := []struct {
		name string
		code byte
	}{
		{"null", 0},
		{"integer", 1},
		{"boolean", 4},
		{"mark", 10},
	}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			for _, objectType := range objectTypes {
				t.Run(objectType.name, func(t *testing.T) {
					for length := 0; length <= 0xffff; length++ {
						record := bosObject(objectType.code, uint16(length), 0, encoding.little)
						lexer := New(bosNormal(encoding.tokenType, 1, record, encoding.little))
						token, err := lexer.Next()
						if length == 0 {
							if err != nil {
								t.Fatalf("zero %s length rejected: %v", objectType.name, err)
							}
							sequence, ok := token.Value.(*BinaryObjectSequenceData)
							if token.Kind != BinaryObjectSequence || !ok || len(sequence.Objects) != 1 ||
								sequence.Objects[0].Type != objectType.code || sequence.Objects[0].Length != 0 {
								t.Fatalf("zero %s length token = %#v", objectType.name, token)
							}
							continue
						}

						var lexErr *LexError
						if !errors.As(err, &lexErr) {
							t.Fatalf("%s length 0x%04x error = %T %v, want *LexError", objectType.name, length, err, err)
						}
						want := "non-zero unused"
						if objectType.code == 4 {
							want = "invalid boolean fields"
						}
						if !strings.Contains(lexErr.Message, want) {
							t.Fatalf("%s length 0x%04x error = %q, want substring %q", objectType.name, length, lexErr.Message, want)
						}
						if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) || lexer.off != 4 {
							t.Fatalf("%s length 0x%04x error position/cursor = %+v/%d", objectType.name, length, lexErr.Position, lexer.off)
						}
					}
				})
			}
		})
	}
}

func TestLexBinaryObjectSequenceReservedValueFieldByteLanesExhaustive(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-ieee", 128, false},
		{"little-ieee", 129, true},
		{"big-native", 130, false},
		{"little-native", 131, true},
	}
	objectTypes := []struct {
		name string
		code byte
	}{
		{"null", 0},
		{"boolean", 4},
		{"mark", 10},
	}
	patterns := []uint32{0x00000101, 0x01000001, 0x80000000, 0x80000001, 0xffffffff}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			for _, objectType := range objectTypes {
				t.Run(objectType.name, func(t *testing.T) {
					check := func(rawValue uint32) {
						t.Helper()
						record := bosObject(objectType.code, 0, rawValue, encoding.little)
						lexer := New(bosNormal(encoding.tokenType, 1, record, encoding.little))
						token, err := lexer.Next()
						valid := objectType.code == 4 && rawValue <= 1 || rawValue == 0
						if valid {
							if err != nil {
								t.Fatalf("value field 0x%08x rejected: %v", rawValue, err)
							}
							sequence, ok := token.Value.(*BinaryObjectSequenceData)
							if token.Kind != BinaryObjectSequence || !ok || len(sequence.Objects) != 1 {
								t.Fatalf("value field 0x%08x token = %#v", rawValue, token)
							}
							if objectType.code == 4 && sequence.Objects[0].Value != (rawValue == 1) {
								t.Fatalf("boolean value field 0x%08x decoded as %#v", rawValue, sequence.Objects[0].Value)
							}
							return
						}
						var lexErr *LexError
						if !errors.As(err, &lexErr) {
							t.Fatalf("value field 0x%08x error = %T %v, want *LexError", rawValue, err, err)
						}
						want := "non-zero unused"
						if objectType.code == 4 {
							want = "invalid boolean fields"
						}
						if !strings.Contains(lexErr.Message, want) {
							t.Fatalf("value field 0x%08x error = %q, want %q", rawValue, lexErr.Message, want)
						}
						if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) || lexer.off != 4 {
							t.Fatalf("value field 0x%08x error position/cursor = %+v/%d", rawValue, lexErr.Position, lexer.off)
						}
					}
					for lane := 0; lane < 4; lane++ {
						for value := 0; value <= 0xff; value++ {
							check(uint32(value) << (8 * lane))
						}
					}
					for _, value := range patterns {
						check(value)
					}
				})
			}
		})
	}
}

func TestLexBinaryObjectSequenceIntegerValueByteLanesExhaustive(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-ieee", 128, false},
		{"little-ieee", 129, true},
		{"big-native", 130, false},
		{"little-native", 131, true},
	}
	patterns := []uint32{0, 1, 0x7fffffff, 0x80000000, 0x80000001, 0xfffffffe, 0xffffffff, 0x01020304, 0x04030201}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			check := func(raw uint32) {
				t.Helper()
				record := bosObject(1, 0, raw, encoding.little)
				lexer := New(bosNormal(encoding.tokenType, 1, record, encoding.little))
				token, err := lexer.Next()
				if err != nil {
					t.Fatalf("integer value 0x%08x rejected: %v", raw, err)
				}
				sequence, ok := token.Value.(*BinaryObjectSequenceData)
				if token.Kind != BinaryObjectSequence || !ok || len(sequence.Objects) != 1 {
					t.Fatalf("integer value 0x%08x token = %#v", raw, token)
				}
				want := int64(int32(raw))
				if sequence.Objects[0].Value != want {
					t.Fatalf("integer raw value 0x%08x decoded as %#v, want %d", raw, sequence.Objects[0].Value, want)
				}
			}
			for lane := 0; lane < 4; lane++ {
				for value := 0; value <= 0xff; value++ {
					check(uint32(value) << (8 * lane))
				}
			}
			for _, raw := range patterns {
				check(raw)
			}
		})
	}
}

func TestLexBinaryObjectSequenceRealValueByteLanesExhaustive(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
		native    bool
	}{
		{"big-ieee", 128, false, false},
		{"little-ieee", 129, true, false},
		{"big-native", 130, false, true},
		{"little-native", 131, true, true},
	}
	patterns := []uint32{0, 1, 0x3f800000, 0x7f7fffff, 0x7f800000, 0xff800000, 0x7fc00000, 0x80000000, 0xffffffff}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			check := func(raw uint32) {
				t.Helper()
				record := bosObject(2, 0, raw, encoding.little)
				if encoding.native {
					binary.NativeEndian.PutUint32(record[4:8], raw)
				}
				lexer := New(bosNormal(encoding.tokenType, 1, record, encoding.little))
				token, err := lexer.Next()
				if err != nil {
					t.Fatalf("real value bits 0x%08x rejected: %v", raw, err)
				}
				sequence, ok := token.Value.(*BinaryObjectSequenceData)
				if token.Kind != BinaryObjectSequence || !ok || len(sequence.Objects) != 1 {
					t.Fatalf("real value bits 0x%08x token = %#v", raw, token)
				}
				got, ok := sequence.Objects[0].Value.(float64)
				if !ok {
					t.Fatalf("real value bits 0x%08x decoded as %T, want float64", raw, sequence.Objects[0].Value)
				}
				want := float64(math.Float32frombits(raw))
				if math.Float64bits(got) != math.Float64bits(want) {
					t.Fatalf("real value bits 0x%08x decoded as %016x, want %016x", raw, math.Float64bits(got), math.Float64bits(want))
				}
			}
			for lane := 0; lane < 4; lane++ {
				for value := 0; value <= 0xff; value++ {
					check(uint32(value) << (8 * lane))
				}
			}
			for _, raw := range patterns {
				check(raw)
			}
		})
	}
}

func TestLexBinaryObjectSequenceFixedPointValueByteLanesExhaustive(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-ieee", 128, false},
		{"little-ieee", 129, true},
		{"big-native", 130, false},
		{"little-native", 131, true},
	}
	scales := []uint16{1, 16, 31}
	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			for _, scale := range scales {
				t.Run(fmt.Sprintf("scale-%d", scale), func(t *testing.T) {
					check := func(raw uint32) {
						t.Helper()
						record := bosObject(2, scale, raw, encoding.little)
						token, err := New(bosNormal(encoding.tokenType, 1, record, encoding.little)).Next()
						if err != nil {
							t.Fatalf("fixed-point scale %d raw value 0x%08x rejected: %v", scale, raw, err)
						}
						sequence, ok := token.Value.(*BinaryObjectSequenceData)
						if token.Kind != BinaryObjectSequence || !ok || len(sequence.Objects) != 1 {
							t.Fatalf("fixed-point scale %d raw value 0x%08x token = %#v", scale, raw, token)
						}
						got, ok := sequence.Objects[0].Value.(float64)
						want := math.Ldexp(float64(int32(raw)), -int(scale))
						if !ok || got != want {
							t.Fatalf("fixed-point scale %d raw value 0x%08x decoded = %#v (%T), want %.17g", scale, raw, sequence.Objects[0].Value, sequence.Objects[0].Value, want)
						}
					}
					for lane := 0; lane < 4; lane++ {
						for value := 0; value <= 0xff; value++ {
							check(uint32(value) << (8 * lane))
						}
					}
					for _, raw := range []uint32{0, 1, 0x7fffffff, 0x80000000, 0xfffffffe, 0xffffffff, 0x01020304, 0x80000001} {
						check(raw)
					}
				})
			}
		})
	}
}

func TestLexBinaryObjectSequenceNativeCharacterDataOffsetAtFirstDataByte(t *testing.T) {
	// Native BOS byte order follows the host. Exercise the first legal
	// character-data byte explicitly, independent of the exhaustive lanes.
	nativeLittle := binary.NativeEndian.Uint16([]byte{1, 0}) == 1
	tokenType := byte(130)
	if nativeLittle {
		tokenType = 131
	}
	record := bosObject(5, 1, 8, nativeLittle)
	binary.NativeEndian.PutUint32(record[4:8], 8)
	payload := append(record, 'x')
	token, err := New(bosNormal(tokenType, 1, payload, nativeLittle)).Next()
	if err != nil {
		t.Fatalf("native string offset 8 rejected: %v", err)
	}
	sequence, ok := token.Value.(*BinaryObjectSequenceData)
	if token.Kind != BinaryObjectSequence || !ok || len(sequence.Objects) != 1 ||
		sequence.Objects[0].Value != "x" {
		t.Fatalf("native offset 8 decoded token = %#v, want one string object \"x\"", token)
	}
}

func TestLexBinaryObjectSequenceCharacterDataOffsetByteLanesExhaustive(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-ieee", 128, false},
		{"little-ieee", 129, true},
		{"big-native", 130, false},
		{"little-native", 131, true},
	}
	objectTypes := []struct {
		name string
		code byte
	}{
		{"string", 5},
		{"name", 3},
		{"immediately-evaluated-name", 6},
	}
	patterns := []uint32{0, 1, 7, 8, 9, 0x00000108, 0x01000008, 0x7fffffff, 0x80000000, 0xffffffff}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			for _, objectType := range objectTypes {
				t.Run(objectType.name, func(t *testing.T) {
					check := func(offset uint32) {
						t.Helper()
						record := bosObject(objectType.code, 1, offset, encoding.little)
						payload := append(record, bosObject(1, 0, 0, encoding.little)...)
						payload = append(payload, bosObject(1, 0, 0, encoding.little)...)
						payload = append(payload, 'x')
						lexer := New(bosNormal(encoding.tokenType, 1, payload, encoding.little))
						token, err := lexer.Next()
						// Character data may begin after any complete prefix of
						// object records. The record count is therefore determined
						// by floor(offset/8), not by the three records in this fixture.
						if offset >= 8 && offset <= 24 {
							if err != nil {
								t.Fatalf("valid offset 0x%08x rejected: %v", offset, err)
							}
							sequence, ok := token.Value.(*BinaryObjectSequenceData)
							wantRecords := int(offset / 8)
							wantValue := string(payload[int(offset)])
							if token.Kind != BinaryObjectSequence || !ok || len(sequence.Objects) != wantRecords ||
								sequence.Objects[0].Value != wantValue {
								t.Fatalf("valid offset 0x%08x decoded token = %#v, want %d records and string %q", offset, token, wantRecords, wantValue)
							}
							return
						}
						var lexErr *LexError
						if !errors.As(err, &lexErr) {
							t.Fatalf("offset 0x%08x error = %T %v, want *LexError", offset, err, err)
						}
						want := "string offset is outside sequence bounds"
						if objectType.code != 5 {
							want = "name offset is outside sequence bounds"
						}
						if offset < 8 {
							// The top-level record exists, but its character-data
							// pointer lands inside the object-record area. The
							// parser reports the overlap before any record-count
							// boundary diagnostic.
							want = "object-record region overlaps string or name data"
						}
						if !strings.Contains(lexErr.Message, want) {
							t.Fatalf("offset 0x%08x error = %q, want %q", offset, lexErr.Message, want)
						}
						if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) || lexer.off != 4 {
							t.Fatalf("offset 0x%08x error position/cursor = %+v/%d", offset, lexErr.Position, lexer.off)
						}
					}
					for lane := 0; lane < 4; lane++ {
						for value := 0; value <= 0xff; value++ {
							check(uint32(value) << (8 * lane))
						}
					}
					for _, offset := range patterns {
						check(offset)
					}
				})
			}
		})
	}
}

func TestLexBinaryObjectSequenceNameLengthDomainExhaustive(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-ieee", 128, false},
		{"little-ieee", 129, true},
		{"big-native", 130, false},
		{"little-native", 131, true},
	}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			for field := 0; field <= 0xffff; field++ {
				length := int16(uint16(field))
				valueOffset := uint32(8)
				if length == -1 {
					// -1 is the system-name-table sentinel; the value is an
					// unsigned index and must not be treated as character data.
					valueOffset = 0xfedcba98
				}
				record := bosObject(3, uint16(field), valueOffset, encoding.little)
				payload := append([]byte(nil), record...)
				if length > 0 {
					payload = append(payload, bytes.Repeat([]byte{'n'}, int(length))...)
				}
				tokens, err := New(bosNormal(encoding.tokenType, 1, payload, encoding.little)).All()
				if length == -1 {
					if err != nil {
						t.Fatalf("system-name sentinel field 0x%04x rejected: %v", field, err)
					}
					sequence := tokens[0].Value.(*BinaryObjectSequenceData)
					name, ok := sequence.Objects[0].Value.(EncodedSystemName)
					if !ok || name.Index != valueOffset || !name.Literal {
						t.Fatalf("system-name sentinel field 0x%04x = %#v, want index %#x literal", field, sequence.Objects[0].Value, valueOffset)
					}
					continue
				}
				if length > 0 {
					if err != nil {
						t.Fatalf("positive name length %d rejected: %v", length, err)
					}
					sequence := tokens[0].Value.(*BinaryObjectSequenceData)
					got, ok := sequence.Objects[0].Value.(string)
					if !ok || len(got) != int(length) || got[0] != 'n' || got[len(got)-1] != 'n' {
						t.Fatalf("positive name length %d decoded value = %#v (%T)", length, sequence.Objects[0].Value, sequence.Objects[0].Value)
					}
					continue
				}
				want := fmt.Sprintf("reserved negative name length %d", length)
				if length == 0 {
					want = "reserved name length 0"
				}
				if err == nil || !strings.Contains(err.Error(), want) {
					t.Fatalf("reserved name length field 0x%04x error = %v, want %q", field, err, want)
				}
			}
		})
	}
}


func TestLexBinaryObjectSequenceImmediatelyEvaluatedNameLengthDomainBoundaries(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-ieee", 128, false},
		{"little-ieee", 129, true},
		{"big-native", 130, false},
		{"little-native", 131, true},
	}
	fields := []struct {
		name   string
		length uint16
		want   string
		index  bool
		err    string
	}{
		{name: "zero-reserved", length: 0, err: "reserved name length 0"},
		{name: "minimum-positive", length: 1, want: "n"},
		{name: "maximum-positive", length: 0x7fff, want: strings.Repeat("n", 0x7fff)},
		{name: "minimum-negative-reserved", length: 0x8000, err: "reserved negative name length -32768"},
		{name: "minus-two-reserved", length: 0xfffe, err: "reserved negative name length -2"},
		{name: "minus-one-system-index", length: 0xffff, index: true},
	}

	for _, encoding := range encodings {
		for _, executable := range []bool{false, true} {
			for _, field := range fields {
				t.Run(fmt.Sprintf("%s/executable-%t/%s", encoding.name, executable, field.name), func(t *testing.T) {
					valueOffset := uint32(8)
					if field.index {
						valueOffset = 0xfedcba98
					}
					record := bosObject(6, field.length, valueOffset, encoding.little)
					if executable {
						record[0] |= 0x80
					}
					payload := append([]byte(nil), record...)
					if field.length > 0 && !field.index {
						payload = append(payload, []byte(field.want)...)
					}
					token, err := New(bosNormal(encoding.tokenType, 1, payload, encoding.little)).Next()
					if field.err != "" {
						if err == nil || !strings.Contains(err.Error(), field.err) {
							t.Fatalf("length field 0x%04x error = %v, want %q", field.length, err, field.err)
						}
						return
					}
					if err != nil {
						t.Fatalf("length field 0x%04x rejected: %v", field.length, err)
					}
					sequence, ok := token.Value.(*BinaryObjectSequenceData)
					if token.Kind != BinaryObjectSequence || !ok || len(sequence.Objects) != 1 {
						t.Fatalf("decoded token = %#v, want one-object BOS", token)
					}
					object := sequence.Objects[0]
					if object.Type != 6 || object.Executable != executable {
						t.Errorf("object metadata = type %d executable %t, want type 6 executable %t", object.Type, object.Executable, executable)
					}
					if field.index {
						name, ok := object.Value.(EncodedSystemName)
						if !ok || name.Index != 0xfedcba98 || name.Literal {
							t.Errorf("system name = %#v, want non-literal index 0xfedcba98", object.Value)
						}
					} else if object.Value != field.want {
						t.Errorf("decoded name length %d = %#v, want %d bytes", field.length, object.Value, len(field.want))
					}
				})
			}
		}
	}
}


func TestLexBinaryObjectSequenceImmediatelyEvaluatedNameLengthDomainExhaustive(t *testing.T) {
	encodings := []struct {
		name      string
		tokenType byte
		little    bool
	}{
		{"big-ieee", 128, false},
		{"little-ieee", 129, true},
		{"big-native", 130, false},
		{"little-native", 131, true},
	}

	for _, encoding := range encodings {
		t.Run(encoding.name, func(t *testing.T) {
			for field := 0; field <= 0xffff; field++ {
				length := int16(uint16(field))
				valueOffset := uint32(8)
				if length == -1 {
					// Type 6's -1 sentinel is always an immediately evaluated
					// system name, independent of the executable attribute.
					valueOffset = 0xfedcba98
				}
				record := bosObject(6, uint16(field), valueOffset, encoding.little)
				payload := append([]byte(nil), record...)
				if length > 0 {
					payload = append(payload, bytes.Repeat([]byte{'n'}, int(length))...)
				}
				token, err := New(bosNormal(encoding.tokenType, 1, payload, encoding.little)).Next()
				if length == -1 {
					if err != nil {
						t.Fatalf("system-name sentinel field 0x%04x rejected: %v", field, err)
					}
					sequence, ok := token.Value.(*BinaryObjectSequenceData)
					if token.Kind != BinaryObjectSequence || !ok || len(sequence.Objects) != 1 {
						t.Fatalf("system-name sentinel field 0x%04x token = %#v", field, token)
					}
					name, ok := sequence.Objects[0].Value.(EncodedSystemName)
					if !ok || name.Index != valueOffset || name.Literal {
						t.Fatalf("system-name sentinel field 0x%04x = %#v, want non-literal index %#x", field, sequence.Objects[0].Value, valueOffset)
					}
					continue
				}
				if length > 0 {
					if err != nil {
						t.Fatalf("positive immediately-evaluated name length %d rejected: %v", length, err)
					}
					sequence, ok := token.Value.(*BinaryObjectSequenceData)
					if token.Kind != BinaryObjectSequence || !ok || len(sequence.Objects) != 1 {
						t.Fatalf("positive name length %d token = %#v", length, token)
					}
					got, ok := sequence.Objects[0].Value.(string)
					if !ok || len(got) != int(length) || got[0] != 'n' || got[len(got)-1] != 'n' {
						t.Fatalf("positive name length %d decoded value = %#v (%T)", length, sequence.Objects[0].Value, sequence.Objects[0].Value)
					}
					continue
				}
				want := fmt.Sprintf("reserved negative name length %d", length)
				if length == 0 {
					want = "reserved name length 0"
				}
				if err == nil || !strings.Contains(err.Error(), want) {
					t.Fatalf("reserved immediately-evaluated name length field 0x%04x error = %v, want %q", field, err, want)
				}
			}
		})
	}
}


func TestLexBinaryStringPayloadByteDomainExhaustive(t *testing.T) {
	for _, typ := range []byte{142, 143, 144} {
		for value := 0; value <= 255; value++ {
			payload := []byte{byte(value)}
			source := []byte{typ}
			switch typ {
			case 142:
				source = append(source, 1)
			case 143:
				source = append(source, 0, 1)
			case 144:
				source = append(source, 1, 0)
			}
			source = append(source, payload...)
			source = append(source, '4')

			l := New(source)
			token, err := l.Next()
			if err != nil {
				t.Fatalf("type %d payload byte 0x%02x: Next() error = %v", typ, value, err)
			}
			got, ok := token.Value.(string)
			if token.Kind != String || !ok || !bytes.Equal([]byte(got), payload) {
				t.Fatalf("type %d payload byte 0x%02x: token = %#v, want exact one-byte string", typ, value, token)
			}
			if token.Start.Offset != 0 || token.End.Offset != len(source)-1 || l.off != len(source)-1 {
				t.Fatalf("type %d payload byte 0x%02x: span=%d..%d cursor=%d, want 0..%d",
					typ, value, token.Start.Offset, token.End.Offset, l.off, len(source)-1)
			}

			tail, err := l.Next()
			if err != nil || tail.Kind != Integer || tail.Value != int64(4) ||
				tail.Start.Offset != len(source)-1 || tail.End.Offset != len(source) {
				t.Fatalf("type %d payload byte 0x%02x: following token=%#v error=%v, want integer 4 at %d..%d",
					typ, value, tail, err, len(source)-1, len(source))
			}
			eof, err := l.Next()
			if err != nil || eof.Kind != EOF || eof.Start.Offset != len(source) {
				t.Fatalf("type %d payload byte 0x%02x: EOF=%#v error=%v, want offset %d",
					typ, value, eof, err, len(source))
			}
		}
	}
}


func TestLexLiteralStringByteDomainExhaustive(t *testing.T) {
	for value := 0; value <= 0xff; value++ {
		b := byte(value)
		source := []byte{'('}
		want := []byte{b}
		switch b {
		case '(':
			source = append(source, '\\', '(')
		case ')':
			source = append(source, '\\', ')')
		case '\\':
			source = append(source, '\\', '\\')
		case '\r', '\n':
			// Unescaped PostScript string line endings normalize to LF.
			want[0] = '\n'
			source = append(source, b)
		default:
			source = append(source, b)
		}
		source = append(source, ')')

		t.Run(fmt.Sprintf("byte-%02x", value), func(t *testing.T) {
			tokens, err := New(source).All()
			if err != nil {
				t.Fatalf("source % x: All() error = %v", source, err)
			}
			if len(tokens) != 2 || tokens[0].Kind != String ||
				!bytes.Equal([]byte(tokens[0].Value.(string)), want) {
				t.Fatalf("source % x: tokens = %#v, want decoded byte % x", source, tokens, want)
			}
			if !bytes.Equal([]byte(tokens[0].Text), source) {
				t.Errorf("raw token text = % x, want % x", []byte(tokens[0].Text), source)
			}
			wantEnd := Position{Offset: len(source), Line: 1, Column: len(source) + 1}
			if b == '\r' || b == '\n' {
				wantEnd = Position{Offset: len(source), Line: 2, Column: 2}
			}
			if tokens[0].Start != (Position{Offset: 0, Line: 1, Column: 1}) ||
				tokens[0].End != wantEnd {
				t.Errorf("token span = %+v..%+v, want start 0:1:1 and end %+v",
					tokens[0].Start, tokens[0].End, wantEnd)
			}
			if tokens[1].Kind != EOF || tokens[1].Start != wantEnd || tokens[1].End != wantEnd {
				t.Errorf("EOF token = %#v, want stable position %+v", tokens[1], wantEnd)
			}
		})
	}
}


func TestLexHexStringNibbleByteDomainExhaustive(t *testing.T) {
	for _, slot := range []string{"high-nibble", "low-nibble"} {
		for value := 0; value <= 0xff; value++ {
			candidate := byte(value)
			source := []byte{'<', 'A', '>'}
			if slot == "high-nibble" {
				source[1] = candidate
				source = []byte{'<', candidate, 'A', '>'}
			} else {
				source = []byte{'<', 'A', candidate, '>'}
			}

			t.Run(fmt.Sprintf("%s/byte-%02x", slot, value), func(t *testing.T) {
				if slot == "high-nibble" && candidate == '<' {
					lexer := New(source)
					token, err := lexer.Next()
					if err != nil || token.Kind != DictionaryStart || token.End.Offset != 2 || lexer.off != 2 {
						t.Fatalf("source % x: token = %#v / %v, want DictionaryStart ending at offset 2", source, token, err)
					}
					return
				}
				if slot == "high-nibble" && candidate == '~' {
					_, err := New(source).Next()
					var lexErr *LexError
					if !errors.As(err, &lexErr) || lexErr.Message != "unterminated ASCII85 string" {
						t.Fatalf("source % x: Next() error = %v, want unterminated ASCII85 LexError", source, err)
					}
					return
				}
				if candidate == '>' {
					lexer := New(source)
					token, err := lexer.Next()
					want := string([]byte(nil))
					wantEnd := 2
					if slot == "low-nibble" {
						want = string([]byte{0xa0})
						wantEnd = 3
					}
					if err != nil || token.Kind != String || token.Value != want || token.End.Offset != wantEnd || lexer.off != wantEnd {
						t.Fatalf("source % x: delimiter token = %#v / %v, want string % x ending at %d", source, token, err, []byte(want), wantEnd)
					}
					if slot == "high-nibble" {
						tail, tailErr := lexer.Next()
						if tailErr != nil || tail.Kind != Name || tail.Value != "A" {
							t.Errorf("source % x: token after early close = %#v / %v, want Name(A)", source, tail, tailErr)
						}
					}
					if _, err := lexer.Next(); err == nil {
						t.Errorf("source % x: trailing delimiter unexpectedly accepted", source)
					}
					return
				}
				var digits []byte
				for _, b := range source[1 : len(source)-1] {
					if isWhite(b) {
						continue
					}
					if !isHex(b) {
						_, err := New(source).Next()
						var lexErr *LexError
						if !errors.As(err, &lexErr) {
							t.Fatalf("source % x: Next() error = %v, want invalid-hex LexError", source, err)
						}
						if lexErr.Message != "invalid byte in hexadecimal string" {
							t.Errorf("error message = %q, want invalid hexadecimal byte", lexErr.Message)
						}
						return
					}
					digits = append(digits, b)
				}
				if len(digits)%2 == 1 {
					digits = append(digits, '0')
				}
				want := make([]byte, len(digits)/2)
				for i := range want {
					want[i] = hexValue(digits[i*2])<<4 | hexValue(digits[i*2+1])
				}

				lexer := New(source)
				token, err := lexer.Next()
				if err != nil {
					t.Fatalf("source % x: Next() error = %v", source, err)
				}
				got, ok := token.Value.(string)
				if token.Kind != String || !ok || !bytes.Equal([]byte(got), want) {
					t.Fatalf("source % x: token = %#v, want decoded bytes % x", source, token, want)
				}
				if !bytes.Equal([]byte(token.Text), source) {
					t.Errorf("raw token text = % x, want % x", []byte(token.Text), source)
				}
				if token.Start.Offset != 0 || token.End.Offset != len(source) || lexer.off != len(source) {
					t.Errorf("token span/cursor = %d..%d/%d, want 0..%d/%d",
						token.Start.Offset, token.End.Offset, lexer.off, len(source), len(source))
				}
				eof, err := lexer.Next()
				if err != nil || eof.Kind != EOF || eof.Start.Offset != len(source) || eof.End.Offset != len(source) {
					t.Errorf("EOF = %#v / %v, want stable offset %d", eof, err, len(source))
				}
			})
		}
	}
}


func TestLexASCII85PayloadByteDomainExhaustive(t *testing.T) {
	for value := 0; value <= 0xff; value++ {
		candidate := byte(value)
		var payload, want []byte
		valid := true
		switch {
		case isWhite(candidate):
			// Whitespace is ignored anywhere in the encoded data.
			payload = append([]byte("!!!!"), candidate)
			payload = append(payload, []byte("!!!!")...)
			want = []byte{0, 0, 0, 0, 0, 0}
		case candidate == 'z':
			// Zero shorthand is valid only at a tuple boundary.
			payload = []byte("z!!!!")
			want = []byte{0, 0, 0, 0, 0, 0, 0}
		case candidate >= '!' && candidate <= 'u':
			// Put the candidate in the least-significant base-85 digit so
			// every alphabet value remains within the unsigned 32-bit range.
			payload = append([]byte("!!!!"), candidate)
			want = []byte{0, 0, 0, candidate - '!'}
		default:
			payload = append([]byte{candidate}, []byte("!!!!")...)
			valid = false
		}
		source := append([]byte("<~"), payload...)
		source = append(source, []byte("~> 7")...)

		t.Run(fmt.Sprintf("byte-%02x", value), func(t *testing.T) {
			lexer := New(source)
			token, err := lexer.Next()
			if !valid {
				var lexErr *LexError
				if !errors.As(err, &lexErr) {
					t.Fatalf("source % x: Next() error = %v, want invalid ASCII85 LexError", source, err)
				}
				if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
					t.Errorf("error position = %+v, want opening delimiter", lexErr.Position)
				}
				return
			}
			if err != nil {
				t.Fatalf("source % x: Next() error = %v", source, err)
			}
			got, ok := token.Value.(string)
			if token.Kind != String || !ok || !bytes.Equal([]byte(got), want) {
				t.Fatalf("source % x: token = %#v, want decoded bytes % x", source, token, want)
			}
			if !bytes.Equal([]byte(token.Text), source[:len(source)-2]) {
				// Token text ends at the ASCII85 closing delimiter; trailing
				// whitespace and the following integer belong to later input.
				t.Errorf("raw token text = % x, want % x", []byte(token.Text), source[:len(source)-2])
			}
			if token.Start.Offset != 0 || token.End.Offset != len(source)-2 || lexer.off != len(source)-2 {
				t.Errorf("token span/cursor = %d..%d/%d, want 0..%d",
					token.Start.Offset, token.End.Offset, lexer.off, len(source)-2)
			}
			tail, tailErr := lexer.Next()
			if tailErr != nil || tail.Kind != Integer || tail.Value != int64(7) {
				t.Errorf("following token = %#v / %v, want integer 7", tail, tailErr)
			}
			eof, eofErr := lexer.Next()
			if eofErr != nil || eof.Kind != EOF || eof.Start.Offset != len(source) {
				t.Errorf("EOF = %#v / %v, want offset %d", eof, eofErr, len(source))
			}
		})
	}
}


// TestLexASCII85TupleDigitPositionDomainExhaustive exercises every legal
// ASCII85 digit in each of the five positions of a complete 32-bit tuple.
// The leading digit values 83 and 84 overflow uint32; all other combinations
// in this one-nonzero-digit matrix decode to an exact big-endian uint32.
func TestLexASCII85TupleDigitPositionDomainExhaustive(t *testing.T) {
	for position := 0; position < 5; position++ {
		for digit := 0; digit < 85; digit++ {
			position, digit := position, digit
			t.Run(fmt.Sprintf("position-%d/digit-%02d", position, digit), func(t *testing.T) {
				encoded := []byte("!!!!!")
				encoded[position] = byte('!' + digit)
				source := append([]byte("<~"), encoded...)
				source = append(source, []byte("~> 9")...)
				lexer := New(source)
				token, err := lexer.Next()
				overflow := position == 0 && digit >= 83
				if overflow {
					var lexErr *LexError
					if !errors.As(err, &lexErr) || !strings.Contains(lexErr.Message, "32-bit range") {
						t.Fatalf("encoded tuple %q error = %v, want 32-bit overflow LexError", encoded, err)
					}
					if lexer.off != len(source)-2 {
						t.Errorf("cursor after overflow = %d, want %d", lexer.off, len(source)-2)
					}
					return
				}
				if err != nil {
					t.Fatalf("encoded tuple %q: %v", encoded, err)
				}
				value := uint32(digit)
				for i := position; i < 4; i++ {
					value *= 85
				}
				var want [4]byte
				binary.BigEndian.PutUint32(want[:], value)
				got, ok := token.Value.(string)
				if token.Kind != String || !ok || !bytes.Equal([]byte(got), want[:]) {
					t.Fatalf("encoded tuple %q = %#v, want bytes % x", encoded, token, want)
				}
				if token.Text != string(source[:len(source)-2]) ||
					token.Start.Offset != 0 || token.End.Offset != len(source)-2 ||
					lexer.off != len(source)-2 {
					t.Errorf("token boundary/text mismatch: token=%#v cursor=%d", token, lexer.off)
				}
				tail, tailErr := lexer.Next()
				if tailErr != nil || tail.Kind != Integer || tail.Value != int64(9) {
					t.Errorf("following token = %#v / %v, want integer 9", tail, tailErr)
				}
			})
		}
	}
}


// TestLexASCII85PartialTupleDigitPositionDomainExhaustive covers every legal
// digit value at every present position of 2-, 3-, and 4-digit final tuples.
// Missing positions are padded with the maximum digit ('u') per ASCII85.
func TestLexASCII85PartialTupleDigitPositionDomainExhaustive(t *testing.T) {
	for digits := 2; digits <= 4; digits++ {
		for position := 0; position < digits; position++ {
			for digit := 0; digit < 85; digit++ {
				digits, position, digit := digits, position, digit
				t.Run(fmt.Sprintf("digits-%d/position-%d/value-%02d", digits, position, digit), func(t *testing.T) {
					encoded := bytes.Repeat([]byte{'!'}, digits)
					encoded[position] = byte('!' + digit)
					source := append([]byte("<~"), encoded...)
					source = append(source, []byte("~> 9")...)
					var tuple uint64
					for i := 0; i < 5; i++ {
						value := uint64(84)
						if i < digits {
							value = uint64(encoded[i] - '!')
						}
						tuple = tuple*85 + value
					}
					lexer := New(source)
					token, err := lexer.Next()
					if tuple > 0xffffffff {
						var lexErr *LexError
						if !errors.As(err, &lexErr) || !strings.Contains(lexErr.Message, "32-bit range") {
							t.Fatalf("partial tuple %q error = %v, want 32-bit overflow LexError", encoded, err)
						}
						if lexer.off != len(source)-2 {
							t.Errorf("cursor after overflow = %d, want %d", lexer.off, len(source)-2)
						}
						return
					}
					if err != nil {
						t.Fatalf("partial tuple %q: %v", encoded, err)
					}
					var full [4]byte
					binary.BigEndian.PutUint32(full[:], uint32(tuple))
					want := full[:digits-1]
					got, ok := token.Value.(string)
					if token.Kind != String || !ok || !bytes.Equal([]byte(got), want) {
						t.Fatalf("partial tuple %q = %#v, want decoded bytes % x", encoded, token, want)
					}
					if token.Text != string(source[:len(source)-2]) ||
						token.Start.Offset != 0 || token.End.Offset != len(source)-2 ||
						lexer.off != len(source)-2 {
						t.Errorf("token boundary/text mismatch: token=%#v cursor=%d", token, lexer.off)
					}
					tail, tailErr := lexer.Next()
					if tailErr != nil || tail.Kind != Integer || tail.Value != int64(9) {
						t.Errorf("following token = %#v / %v, want integer 9", tail, tailErr)
					}
				})
			}
		}
	}
}


// TestLexASCII85DigitPairDomainExhaustive exercises every pair of legal
// digits at every pair of positions in a complete five-digit tuple.
func TestLexASCII85DigitPairDomainExhaustive(t *testing.T) {
	for firstPosition := 0; firstPosition < 5; firstPosition++ {
		for secondPosition := firstPosition + 1; secondPosition < 5; secondPosition++ {
			for firstDigit := 0; firstDigit < 85; firstDigit++ {
				for secondDigit := 0; secondDigit < 85; secondDigit++ {
					encoded := []byte("!!!!!")
					encoded[firstPosition] = byte('!' + firstDigit)
					encoded[secondPosition] = byte('!' + secondDigit)
					var tuple uint64
					for _, digit := range encoded {
						tuple = tuple*85 + uint64(digit-'!')
					}
					source := append([]byte("<~"), encoded...)
					source = append(source, []byte("~> 11")...)
					expectedEnd := len(source) - len(" 11")
					lexer := New(source)
					token, err := lexer.Next()
					if tuple > 0xffffffff {
						var lexErr *LexError
						if !errors.As(err, &lexErr) || !strings.Contains(lexErr.Message, "32-bit range") {
							t.Errorf("positions %d,%d digits %d,%d tuple %q error = %v, want uint32 overflow",
								firstPosition, secondPosition, firstDigit, secondDigit, encoded, err)
						}
						if lexer.off != expectedEnd {
							t.Errorf("positions %d,%d overflow cursor = %d, want %d",
								firstPosition, secondPosition, lexer.off, expectedEnd)
						}
						continue
					}
					if err != nil {
						t.Errorf("positions %d,%d digits %d,%d tuple %q: %v",
							firstPosition, secondPosition, firstDigit, secondDigit, encoded, err)
						continue
					}
					var want [4]byte
					binary.BigEndian.PutUint32(want[:], uint32(tuple))
					got, ok := token.Value.(string)
					if token.Kind != String || !ok || !bytes.Equal([]byte(got), want[:]) {
						t.Errorf("positions %d,%d digits %d,%d tuple %q = %#v, want % x",
							firstPosition, secondPosition, firstDigit, secondDigit, encoded, token, want)
						continue
					}
					if token.Text != string(source[:expectedEnd]) ||
						token.Start.Offset != 0 || token.End.Offset != expectedEnd ||
						lexer.off != expectedEnd {
						t.Errorf("positions %d,%d token boundary mismatch: text=%q wantText=%q end=%d wantEnd=%d cursor=%d sourceLen=%d",
							firstPosition, secondPosition, token.Text, string(source[:expectedEnd]), token.End.Offset, expectedEnd, lexer.off, len(source))
					}
					tail, tailErr := lexer.Next()
					if tailErr != nil || tail.Kind != Integer || tail.Value != int64(11) {
						t.Errorf("positions %d,%d following token = %#v / %v, want integer 11",
							firstPosition, secondPosition, tail, tailErr)
					}
				}
			}
		}
	}
}


// TestLexASCII85WhitespaceAtEveryTupleDigitBoundaryExhaustive verifies that
// each PostScript whitespace byte is ignored immediately before and after
// every digit in a complete five-digit ASCII85 tuple.
func TestLexASCII85WhitespaceAtEveryTupleDigitBoundaryExhaustive(t *testing.T) {
	whitespace := []byte{0, '\t', '\n', '\f', '\r', ' '}
	encoded := []byte("87cUR") // ASCII85 encoding of "Hell".
	for position := 0; position < len(encoded); position++ {
		for _, b := range whitespace {
			for _, side := range []string{"before", "after"} {
				source := make([]byte, 0, len(encoded)+8)
				source = append(source, '<', '~')
				for i, digit := range encoded {
					if i == position && side == "before" {
						source = append(source, b)
					}
					source = append(source, digit)
					if i == position && side == "after" {
						source = append(source, b)
					}
				}
				source = append(source, []byte("~> 23")...)
				expectedEnd := len(source) - len(" 23")
				lexer := New(source)
				token, err := lexer.Next()
				if err != nil {
					t.Fatalf("position %d %s whitespace 0x%02x: %v", position, side, b, err)
				}
				if token.Kind != String || token.Value != "Hell" {
					t.Errorf("position %d %s whitespace 0x%02x token = %#v, want ASCII85 String %q",
						position, side, b, token, "Hell")
				}
				if token.Text != string(source[:expectedEnd]) ||
					token.Start.Offset != 0 || token.End.Offset != expectedEnd ||
					lexer.off != expectedEnd {
					t.Errorf("position %d %s whitespace 0x%02x token boundary mismatch: text=%q wantText=%q end=%d wantEnd=%d cursor=%d sourceLen=%d",
						position, side, b, token.Text, string(source[:expectedEnd]), token.End.Offset, expectedEnd, lexer.off, len(source))
				}
				tail, tailErr := lexer.Next()
				if tailErr != nil || tail.Kind != Integer || tail.Value != int64(23) {
					t.Errorf("position %d %s whitespace 0x%02x following token = %#v / %v, want integer 23",
						position, side, b, tail, tailErr)
				}
			}
		}
	}
}


// TestLexDecimalRealGrammarBoundaries covers the accepted decimal-real grammar
// and malformed near-misses that must remain executable names.
func TestLexDecimalRealGrammarBoundaries(t *testing.T) {
	valid := []struct {
		source string
		want   float64
	}{
		{".5", 0.5},
		{"-.5", -0.5},
		{"+.5", 0.5},
		{"0.", 0},
		{"2.", 2},
		{"+2.", 2},
		{"-2.", -2},
		{"0.25", 0.25},
		{"1e2", 100},
		{"1E2", 100},
		{"1e+2", 100},
		{"1e-2", 0.01},
		{"-1.25E-2", -0.0125},
		{"+.5e+1", 5},
		{"1.e2", 100},
		{".1E2", 10},
	}
	for _, tt := range valid {
		t.Run("valid/"+tt.source, func(t *testing.T) {
			tokens, err := New([]byte(tt.source + " 7")).All()
			if err != nil {
				t.Fatalf("All() error = %v", err)
			}
			if len(tokens) != 3 || tokens[0].Kind != Real || tokens[0].Value != tt.want {
				t.Fatalf("numeric token = %#v, want Real(%v)", tokens[0], tt.want)
			}
			if tokens[0].Text != tt.source || tokens[0].Start.Offset != 0 ||
				tokens[0].End.Offset != len(tt.source) {
				t.Errorf("numeric token boundaries = text %q span [%d,%d), want %q span [0,%d)",
					tokens[0].Text, tokens[0].Start.Offset, tokens[0].End.Offset, tt.source, len(tt.source))
			}
			if tokens[1].Kind != Integer || tokens[1].Value != int64(7) || tokens[2].Kind != EOF {
				t.Errorf("following tokens = %#v, want integer 7 and EOF", tokens[1:])
			}
		})
	}

	// These spellings resemble numbers but do not satisfy the PostScript
	// decimal-real grammar, so they are names rather than numeric errors.
	invalid := []string{
		".", "+.", "-.", "e1", ".e1", "1e", "1e+", "1e-",
		"1e++2", "1e--2", "1..0", "1.2.3", "1e2.0",
		"+e1", "-e1", "NaN", "Inf", "0x1p2",
	}
	for _, source := range invalid {
		t.Run("name/"+source, func(t *testing.T) {
			tokens, err := New([]byte(source + " 7")).All()
			if err != nil {
				t.Fatalf("All() error = %v; malformed numeric spelling should be a name", err)
			}
			if len(tokens) != 3 || tokens[0].Kind != Name || tokens[0].Value != source {
				t.Fatalf("first token = %#v, want executable Name(%q)", tokens[0], source)
			}
			if tokens[1].Kind != Integer || tokens[1].Value != int64(7) || tokens[2].Kind != EOF {
				t.Errorf("following tokens = %#v, want integer 7 and EOF", tokens[1:])
			}
		})
	}
}


// TestLexRadixDigitDomainExhaustive checks every alphanumeric digit against
// every supported radix, including the first digit outside each radix.
func TestLexRadixDigitDomainExhaustive(t *testing.T) {
	const alphabet = "0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ"
	for base := 2; base <= 36; base++ {
		for digit, spelling := range alphabet {
			source := fmt.Sprintf("%d#%c", base, spelling)
			t.Run(source, func(t *testing.T) {
				tokens, err := New([]byte(source + " 19")).All()
				if err != nil {
					t.Fatalf("All() error = %v", err)
				}
				if digit < base {
					if len(tokens) != 3 || tokens[0].Kind != Integer || tokens[0].Value != int64(digit) {
						t.Fatalf("radix token = %#v, want Integer(%d)", tokens[0], digit)
					}
				} else {
					if len(tokens) != 3 || tokens[0].Kind != Name || tokens[0].Value != source {
						t.Fatalf("out-of-radix spelling token = %#v, want Name(%q)", tokens[0], source)
					}
				}
				if tokens[0].Text != source || tokens[0].Start.Offset != 0 ||
					tokens[0].End.Offset != len(source) {
					t.Errorf("token text/span = %q [%d,%d), want %q [0,%d)",
						tokens[0].Text, tokens[0].Start.Offset, tokens[0].End.Offset, source, len(source))
				}
				if tokens[1].Kind != Integer || tokens[1].Value != int64(19) || tokens[2].Kind != EOF {
					t.Errorf("following tokens = %#v, want integer 19 and EOF", tokens[1:])
				}
			})
		}
	}

	// Radix bases outside the PLRM range are not radix-number tokens.
	for _, base := range []string{"0", "1", "37", "999999999999999999999999999999999999"} {
		source := base + "#0"
		tokens, err := New([]byte(source)).All()
		if err != nil {
			t.Errorf("%q: All() error = %v, want executable name", source, err)
			continue
		}
		if tokens[0].Kind != Name || tokens[0].Value != source {
			t.Errorf("%q token = %#v, want Name(%q)", source, tokens[0], source)
		}
	}
}


// TestLexRadixUint64BoundaryWithLeadingZeroes checks the value immediately
// below the unsigned 64-bit ceiling and confirms leading zeroes do not change
// the interpretation of the maximum representable radix integer.
func TestLexRadixUint64BoundaryWithLeadingZeroes(t *testing.T) {
	maxUint64 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 64), big.NewInt(1))
	belowMax := new(big.Int).Sub(new(big.Int).Set(maxUint64), big.NewInt(1))

	for base := 2; base <= 36; base++ {
		base := base
		t.Run(fmt.Sprintf("base-%02d", base), func(t *testing.T) {
			cases := []struct {
				name  string
				digits string
				want  int64
			}{
				{name: "one-below-uint64-max", digits: belowMax.Text(base), want: -2},
				{name: "uint64-max-with-leading-zeroes", digits: "000" + maxUint64.Text(base), want: -1},
			}
			for _, tt := range cases {
				t.Run(tt.name, func(t *testing.T) {
					source := fmt.Sprintf("%d#%s", base, tt.digits)
					value, ok := parseNumber(source)
					if !ok || value != tt.want {
						t.Fatalf("parseNumber(%q) = (%#v, %v), want int64(%d)", source, value, ok, tt.want)
					}
					tokens, err := New([]byte(source + " 23")).All()
					if err != nil {
						t.Fatalf("All() error = %v", err)
					}
					if len(tokens) != 3 || tokens[0].Kind != Integer || tokens[0].Value != tt.want {
						t.Fatalf("radix token = %#v, want Integer(%d)", tokens[0], tt.want)
					}
					if tokens[0].Text != source || tokens[0].Start.Offset != 0 ||
						tokens[0].End.Offset != len(source) {
						t.Errorf("token text/span = %q [%d,%d), want %q [0,%d)",
							tokens[0].Text, tokens[0].Start.Offset, tokens[0].End.Offset, source, len(source))
					}
					if tokens[1].Kind != Integer || tokens[1].Value != int64(23) || tokens[2].Kind != EOF {
						t.Errorf("following tokens = %#v, want integer 23 and EOF", tokens[1:])
					}
				})
			}
		})
	}
}


// TestLexRadixNumberDelimiterAdjacency verifies that a radix integer ends only
// at PostScript token separators, while adjacent ordinary name bytes remain
// part of the same word. It also checks the next token after each separator.
func TestLexRadixNumberDelimiterAdjacency(t *testing.T) {
	tests := []struct {
		name      string
		suffix    string
		nextKind  Kind
		nextValue any
		wantErr   string
	}{
		{name: "space", suffix: " 23", nextKind: Integer, nextValue: int64(23)},
		{name: "tab", suffix: "\t23", nextKind: Integer, nextValue: int64(23)},
		{name: "lf", suffix: "\n23", nextKind: Integer, nextValue: int64(23)},
		{name: "cr", suffix: "\r23", nextKind: Integer, nextValue: int64(23)},
		{name: "crlf", suffix: "\r\n23", nextKind: Integer, nextValue: int64(23)},
		{name: "comment", suffix: "% comment\n23", nextKind: Integer, nextValue: int64(23)},
		{name: "literal-string", suffix: "(x)", nextKind: String, nextValue: "x"},
		{name: "array-start", suffix: "[", nextKind: ArrayStart},
		{name: "array-end", suffix: "]", nextKind: ArrayEnd},
		{name: "procedure-start", suffix: "{", nextKind: ProcedureStart},
		{name: "procedure-end", suffix: "}", nextKind: ProcedureEnd},
		{name: "literal-name", suffix: "/next", nextKind: LiteralName, nextValue: "next"},
		{name: "empty-hex-string", suffix: "<>", nextKind: String, nextValue: ""},
		{name: "dictionary-start", suffix: "<<", nextKind: DictionaryStart},
		{name: "dictionary-end", suffix: ">>", nextKind: DictionaryEnd},
		{name: "unexpected-close-paren", suffix: ")", wantErr: "unexpected ')'"},
		{name: "unexpected-single-greater-than", suffix: ">", wantErr: "unexpected '>'"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := "16#FF" + tt.suffix
			lexer := New([]byte(source))
			first, err := lexer.Next()
			if err != nil {
				t.Fatalf("first Next() error = %v", err)
			}
			if first.Kind != Integer || first.Value != int64(255) ||
				first.Text != "16#FF" || first.Start.Offset != 0 || first.End.Offset != len("16#FF") {
				t.Fatalf("radix token = %#v, want Integer(255) spanning [0,5)", first)
			}
			next, err := lexer.Next()
			if tt.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tt.wantErr) {
					t.Fatalf("second Next() error = %v, want %q", err, tt.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("second Next() error = %v", err)
			}
			if next.Kind != tt.nextKind || (tt.nextValue != nil && next.Value != tt.nextValue) {
				t.Fatalf("second token = (%s, %#v), want (%s, %#v)", next.Kind, next.Value, tt.nextKind, tt.nextValue)
			}
		})
	}

	// A hash or an otherwise adjacent byte is ordinary word content, not a
	// separator that can terminate a valid radix number mid-word.
	for _, source := range []string{"16#FF#tail", "16#FFtail", "16#FF_"} {
		t.Run("adjacent-name/"+source, func(t *testing.T) {
			tokens, err := New([]byte(source)).All()
			if err != nil {
				t.Fatalf("All() error = %v", err)
			}
			if len(tokens) != 2 || tokens[0].Kind != Name || tokens[0].Value != source || tokens[1].Kind != EOF {
				t.Fatalf("tokens = %#v, want complete executable Name(%q) and EOF", tokens, source)
			}
		})
	}
}


// TestLexRadixOverflowClassificationAllBases distinguishes syntactically valid
// radix integers that exceed the uint64 implementation range from malformed
// radix-like executable names, for every supported base.
func TestLexRadixOverflowClassificationAllBases(t *testing.T) {
	maxUint64 := new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 64), big.NewInt(1))
	overflow := new(big.Int).Add(new(big.Int).Set(maxUint64), big.NewInt(1))

	for base := 2; base <= 36; base++ {
		base := base
		t.Run(fmt.Sprintf("base-%02d", base), func(t *testing.T) {
			validOverflow := fmt.Sprintf("%d#%s", base, overflow.Text(base))
			if !numericSyntax(validOverflow) {
				t.Fatalf("numericSyntax(%q) = false, want syntactically valid", validOverflow)
			}
			if value, ok := parseNumber(validOverflow); ok {
				t.Fatalf("parseNumber(%q) = (%#v, true), want range failure", validOverflow, value)
			}
			if _, err := New([]byte(validOverflow)).Next(); err == nil ||
				!strings.Contains(err.Error(), "numeric value exceeds implementation range") {
				t.Fatalf("lexing overflow %q error = %v, want numeric range error", validOverflow, err)
			}

			// A syntactically malformed digit sequence is a name, not a
			// numeric-range error, even when its magnitude is enormous.
			malformed := validOverflow + "@"
			if numericSyntax(malformed) {
				t.Fatalf("numericSyntax(%q) = true, want false", malformed)
			}
			if value, ok := parseNumber(malformed); ok {
				t.Fatalf("parseNumber(%q) = (%#v, true), want non-number", malformed, value)
			}
			tokens, err := New([]byte(malformed)).All()
			if err != nil {
				t.Fatalf("lexing malformed candidate %q: %v", malformed, err)
			}
			if len(tokens) != 2 || tokens[0].Kind != Name || tokens[0].Value != malformed || tokens[1].Kind != EOF {
				t.Fatalf("tokens = %#v, want complete executable Name(%q) and EOF", tokens, malformed)
			}
		})
	}
}


// TestLexDecimalIntegerFloat64OverflowMidpoint verifies decimal integer
// promotion at the exact IEEE-754 binary64 overflow threshold. Values below
// the midpoint round to the largest finite float; the midpoint and values
// above it overflow to infinity and must be reported as numeric range errors.
func TestLexDecimalIntegerFloat64OverflowMidpoint(t *testing.T) {
	one := big.NewInt(1)
	maxSignificand := new(big.Int).Sub(new(big.Int).Lsh(new(big.Int).Set(one), 53), one)
	maxFinite := new(big.Int).Lsh(maxSignificand, 971)
	overflowMidpoint := new(big.Int).Sub(
		new(big.Int).Lsh(new(big.Int).Set(one), 1024),
		new(big.Int).Lsh(new(big.Int).Set(one), 970),
	)
	belowMidpoint := new(big.Int).Sub(new(big.Int).Set(overflowMidpoint), one)
	aboveMidpoint := new(big.Int).Add(new(big.Int).Set(overflowMidpoint), one)

	tests := []struct {
		name       string
		source     string
		wantBits   uint64
		wantRange  bool
	}{
		{name: "positive-largest-finite", source: maxFinite.String(), wantBits: 0x7fefffffffffffff},
		{name: "negative-largest-finite", source: "-" + maxFinite.String(), wantBits: 0xffefffffffffffff},
		{name: "positive-one-below-overflow-midpoint", source: belowMidpoint.String(), wantBits: 0x7fefffffffffffff},
		{name: "negative-one-below-overflow-midpoint", source: "-" + belowMidpoint.String(), wantBits: 0xffefffffffffffff},
		{name: "positive-overflow-midpoint", source: overflowMidpoint.String(), wantRange: true},
		{name: "negative-overflow-midpoint", source: "-" + overflowMidpoint.String(), wantRange: true},
		{name: "positive-one-above-overflow-midpoint", source: aboveMidpoint.String(), wantRange: true},
		{name: "negative-one-above-overflow-midpoint", source: "-" + aboveMidpoint.String(), wantRange: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !numericSyntax(tt.source) {
				t.Fatalf("numericSyntax(%q) = false, want valid decimal integer syntax", tt.source)
			}
			value, ok := parseNumber(tt.source)
			if tt.wantRange {
				if ok {
					t.Fatalf("parseNumber(%q) = (%#v, true), want float64 range failure", tt.source, value)
				}
				_, err := New([]byte(tt.source)).Next()
				var lexErr *LexError
				if !errors.As(err, &lexErr) {
					t.Fatalf("Next() error = %T (%v), want positioned numeric range error", err, err)
				}
				if lexErr.Message != "numeric value exceeds implementation range" ||
					lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
					t.Fatalf("LexError = %+v, want numeric range error at token start", lexErr)
				}
				return
			}
			real, isReal := value.(float64)
			if !ok || !isReal || math.Float64bits(real) != tt.wantBits {
				t.Fatalf("parseNumber(%q) = (%#v, %v), bits=%#016x; want float64 bits %#016x",
					tt.source, value, ok, math.Float64bits(real), tt.wantBits)
			}
			tokens, err := New([]byte(tt.source + " 5")).All()
			if err != nil {
				t.Fatalf("All() for %q: %v", tt.source, err)
			}
			got, isReal := tokens[0].Value.(float64)
			if len(tokens) != 3 || tokens[0].Kind != Real || !isReal ||
				math.Float64bits(got) != tt.wantBits ||
				tokens[0].Text != tt.source || tokens[0].Start.Offset != 0 ||
				tokens[0].End.Offset != len(tt.source) ||
				tokens[1].Kind != Integer || tokens[1].Value != int64(5) ||
				tokens[2].Kind != EOF {
				t.Fatalf("tokens = %#v, want correctly rounded Real, following Integer(5), EOF", tokens)
			}
		})
	}
}


// TestLexDecimalAndRadixIntegerCommonRangeParity checks that decimal and
// radix spellings produce identical integer values throughout the shared
// non-negative int64 domain, including binary64 precision boundaries.
func TestLexDecimalAndRadixIntegerCommonRangeParity(t *testing.T) {
	values := []*big.Int{
		big.NewInt(0),
		big.NewInt(1),
		new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 53), big.NewInt(1)),
		new(big.Int).Lsh(big.NewInt(1), 53),
		new(big.Int).Add(new(big.Int).Lsh(big.NewInt(1), 53), big.NewInt(1)),
		new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 63), big.NewInt(2)),
		new(big.Int).Sub(new(big.Int).Lsh(big.NewInt(1), 63), big.NewInt(1)),
	}

	for base := 2; base <= 36; base++ {
		base := base
		t.Run(fmt.Sprintf("base-%02d", base), func(t *testing.T) {
			for _, value := range values {
				decimal := value.String()
				radix := fmt.Sprintf("%d#%s", base, value.Text(base))
				t.Run(decimal, func(t *testing.T) {
					decimalValue, decimalOK := parseNumber(decimal)
					radixValue, radixOK := parseNumber(radix)
					if !decimalOK || !radixOK {
						t.Fatalf("parseNumber(decimal=%q)=(%#v,%v), radix=%q=(%#v,%v); want both valid",
							decimal, decimalValue, decimalOK, radix, radixValue, radixOK)
					}
					if decimalValue != radixValue {
						t.Fatalf("decimal %q = (%#v, %T), radix %q = (%#v, %T); want equal integer values",
							decimal, decimalValue, decimalValue, radix, radixValue, radixValue)
					}
					if _, ok := decimalValue.(int64); !ok {
						t.Fatalf("decimal %q produced %T, want int64 within common representable range", decimal, decimalValue)
					}

					tokens, err := New([]byte(decimal + " " + radix)).All()
					if err != nil {
						t.Fatalf("lex decimal/radix pair: %v", err)
					}
					if len(tokens) != 3 ||
						tokens[0].Kind != Integer || tokens[1].Kind != Integer ||
						tokens[0].Value != decimalValue || tokens[1].Value != radixValue ||
						tokens[0].Text != decimal || tokens[1].Text != radix ||
						tokens[0].Start.Offset != 0 || tokens[0].End.Offset != len(decimal) ||
						tokens[1].Start.Offset != len(decimal)+1 ||
						tokens[1].End.Offset != len(decimal)+1+len(radix) ||
						tokens[2].Kind != EOF {
						t.Fatalf("tokens = %#v; want matching Integer tokens with exact spans and EOF", tokens)
					}
				})
			}
		})
	}
}


// Increment 3552: decimal integers promote to binary64 above MaxInt64,
// while radix integers preserve the uint64 bit pattern as an int64 value.
func TestLexDecimalRadixSignedBoundaryDivergenceAllBases(t *testing.T) {
	values := []uint64{
		uint64(math.MaxInt64),
		uint64(math.MaxInt64) + 1,
		uint64(math.MaxInt64) + 2,
		math.MaxUint64 - 1,
		math.MaxUint64,
	}
	for base := 2; base <= 36; base++ {
		for _, value := range values {
			decimal := fmt.Sprintf("%d", value)
			radix := fmt.Sprintf("%d#%s", base, new(big.Int).SetUint64(value).Text(base))
			source := decimal + " " + radix
			t.Run(fmt.Sprintf("base-%d/value-%d", base, value), func(t *testing.T) {
				lexer := New([]byte(source))
				decimalToken, err := lexer.Next()
				if err != nil {
					t.Fatalf("decimal token: %v", err)
				}
				radixToken, err := lexer.Next()
				if err != nil {
					t.Fatalf("radix token: %v", err)
				}
				eof, err := lexer.Next()
				if err != nil {
					t.Fatalf("EOF: %v", err)
				}

				wantDecimalKind := Integer
				var wantDecimalValue any = int64(value)
				if value > math.MaxInt64 {
					wantDecimalKind = Real
					wantDecimalValue = float64(value)
				}
				if decimalToken.Kind != wantDecimalKind || decimalToken.Value != wantDecimalValue {
					t.Errorf("decimal token = (%s, %#v), want (%s, %#v)",
						decimalToken.Kind, decimalToken.Value, wantDecimalKind, wantDecimalValue)
				}
				if decimalToken.Text != decimal || decimalToken.Start.Offset != 0 ||
					decimalToken.End.Offset != len(decimal) {
					t.Errorf("decimal token source metadata = %#v, want text %q at [0,%d)",
						decimalToken, decimal, len(decimal))
				}

				wantRadixValue := int64(value)
				if radixToken.Kind != Integer || radixToken.Value != wantRadixValue {
					t.Errorf("radix token = (%s, %#v), want (Integer, %d)",
						radixToken.Kind, radixToken.Value, wantRadixValue)
				}
				if radixToken.Text != radix || radixToken.Start.Offset != len(decimal)+1 ||
					radixToken.End.Offset != len(source) {
					t.Errorf("radix token source metadata = %#v, want text %q at [%d,%d)",
						radixToken, radix, len(decimal)+1, len(source))
				}
				if eof.Kind != EOF || eof.Start.Offset != len(source) || eof.End.Offset != len(source) {
					t.Errorf("EOF = %#v, want stable end offset %d", eof, len(source))
				}
			})
		}
	}
}


// Increment 3553: leading zeroes must not change radix value or its range.
func TestLexRadixLeadingZeroPaddingPreservesUint64Boundaries(t *testing.T) {
	values := []struct {
		name  string
		value *big.Int
		ok    bool
	}{
		{name: "zero", value: big.NewInt(0), ok: true},
		{name: "one", value: big.NewInt(1), ok: true},
		{name: "signed-boundary-bit", value: new(big.Int).Lsh(big.NewInt(1), 63), ok: true},
		{name: "uint64-maximum", value: new(big.Int).SetUint64(math.MaxUint64), ok: true},
		{name: "uint64-overflow", value: new(big.Int).Add(new(big.Int).SetUint64(math.MaxUint64), big.NewInt(1)), ok: false},
	}
	paddingWidths := []int{0, 1, 17, 64}
	for base := 2; base <= 36; base++ {
		for _, valueCase := range values {
			digits := valueCase.value.Text(base)
			for _, width := range paddingWidths {
				padding := strings.Repeat("0", width)
				for _, spelling := range []string{digits, strings.ToUpper(digits)} {
					payload := padding + spelling
					source := fmt.Sprintf("%d#%s", base, payload)
					name := fmt.Sprintf("base-%d/%s/zeroes-%d/upper-%t",
						base, valueCase.name, width, spelling == strings.ToUpper(digits))
					t.Run(name, func(t *testing.T) {
						if !numericSyntax(source) {
							t.Fatalf("numericSyntax(%q) = false, want true", source)
						}
						got, ok := parseNumber(source)
						if ok != valueCase.ok {
							t.Fatalf("parseNumber(%q) = (%#v, %v), want success %v",
								source, got, ok, valueCase.ok)
						}
						if valueCase.ok && got != int64(valueCase.value.Uint64()) {
							t.Fatalf("parseNumber(%q) = %#v, want int64(%d)",
								source, got, int64(valueCase.value.Uint64()))
						}

						token, err := New([]byte(source)).Next()
						if !valueCase.ok {
							lexErr, isLexError := err.(*LexError)
							if !isLexError || lexErr.Message != "numeric value exceeds implementation range" {
								t.Fatalf("Next() = (%#v, %v), want positioned numeric range error", token, err)
							}
							if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
								t.Errorf("range error position = %+v, want token start", lexErr.Position)
							}
							return
						}
						if err != nil {
							t.Fatalf("Next(): %v", err)
						}
						if token.Kind != Integer || token.Value != int64(valueCase.value.Uint64()) {
							t.Errorf("token = (%s, %#v), want Integer(%d)",
								token.Kind, token.Value, int64(valueCase.value.Uint64()))
						}
						if token.Text != source || token.Start.Offset != 0 || token.End.Offset != len(source) {
							t.Errorf("token source metadata = %#v, want exact source span [0,%d)",
								token, len(source))
						}
					})
				}
			}
		}
	}
}


// Increment 3554: radix base prefixes may contain arbitrary leading zeroes
// without changing the base or overflowing an intermediate machine integer.
func TestParseRadixBaseLeadingZeroPrefixes(t *testing.T) {
	for _, base := range []int{2, 3, 8, 10, 16, 35, 36} {
		for _, width := range []int{0, 1, 17, 64, 1024} {
			prefix := strings.Repeat("0", width) + strconv.Itoa(base)
			source := prefix + "#1"
			t.Run(fmt.Sprintf("base-%d/zeroes-%d", base, width), func(t *testing.T) {
				gotBase, ok := parseRadixBase(prefix)
				if !ok || gotBase != base {
					t.Fatalf("parseRadixBase(%q) = (%d, %v), want (%d, true)", prefix, gotBase, ok, base)
				}
				if !numericSyntax(source) {
					t.Fatalf("numericSyntax(%q) = false, want true", source)
				}
				got, ok := parseNumber(source)
				if !ok || got != int64(1) {
					t.Fatalf("parseNumber(%q) = (%#v, %v), want (int64(1), true)", source, got, ok)
				}
				tokens, err := New([]byte(source)).All()
				if err != nil {
					t.Fatalf("All(%q): %v", source, err)
				}
				if len(tokens) != 2 || tokens[0].Kind != Integer || tokens[0].Value != int64(1) ||
					tokens[0].Text != source || tokens[0].Start.Offset != 0 ||
					tokens[0].End.Offset != len(source) || tokens[1].Kind != EOF {
					t.Fatalf("tokens = %#v, want exact Integer(1) token and EOF", tokens)
				}
			})
		}
	}
}

func TestParseRadixBaseRejectsInvalidAndOutOfRangePrefixes(t *testing.T) {
	invalid := []string{
		"", "+2", "-2", "2a", "#2",
		"0", "00", "0001", "37", "999999999999999999999999999999999999999999999999999999999999999999999",
	}
	for _, prefix := range invalid {
		t.Run(fmt.Sprintf("prefix-%q", prefix), func(t *testing.T) {
			if base, ok := parseRadixBase(prefix); ok {
				t.Fatalf("parseRadixBase(%q) = (%d, true), want rejection", prefix, base)
			}
			source := prefix + "#1"
			if numericSyntax(source) {
				t.Fatalf("numericSyntax(%q) = true, want false", source)
			}
			if value, ok := parseNumber(source); ok {
				t.Fatalf("parseNumber(%q) = (%#v, true), want rejection", source, value)
			}
			tokens, err := New([]byte(source)).All()
			if err != nil {
				t.Fatalf("malformed radix-like name %q: %v", source, err)
			}
			if len(tokens) != 2 || tokens[0].Kind != Name || tokens[0].Value != source ||
				tokens[0].Text != source || tokens[1].Kind != EOF {
				t.Fatalf("tokens = %#v, want complete executable Name(%q) and EOF", tokens, source)
			}
		})
	}
}

func TestZeroPaddedRadixPrefixStillReportsValueOverflow(t *testing.T) {
	prefix := strings.Repeat("0", 1024) + "2"
	source := prefix + "#" + strings.Repeat("1", 65)
	if !numericSyntax(source) {
		t.Fatalf("numericSyntax(%q...) = false, want valid radix syntax", source[:32])
	}
	if value, ok := parseNumber(source); ok {
		t.Fatalf("parseNumber() = (%#v, true), want uint64 range failure", value)
	}
	_, err := New([]byte(source)).Next()
	var lexErr *LexError
	if !errors.As(err, &lexErr) {
		t.Fatalf("Next() error = %T (%v), want numeric range LexError", err, err)
	}
	if lexErr.Message != "numeric value exceeds implementation range" ||
		lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
		t.Fatalf("LexError = %+v, want numeric range error at token start", lexErr)
	}
}


// Increment 3555: numeric words must stop exactly at PostScript token
// boundaries, while comment bodies remain opaque and binary introducers are
// scanned as a separate token immediately after the number.
func TestLexRadixNumberScannerBoundaryMatrix(t *testing.T) {
	tests := []struct {
		name      string
		suffix    []byte
		nextKind  Kind
		nextValue any
	}{
		{name: "space", suffix: []byte(" 7"), nextKind: Integer, nextValue: int64(7)},
		{name: "tab", suffix: []byte("\t7"), nextKind: Integer, nextValue: int64(7)},
		{name: "lf", suffix: []byte("\n7"), nextKind: Integer, nextValue: int64(7)},
		{name: "cr", suffix: []byte("\r7"), nextKind: Integer, nextValue: int64(7)},
		{name: "crlf", suffix: []byte("\r\n7"), nextKind: Integer, nextValue: int64(7)},
		{name: "form-feed", suffix: []byte("\f7"), nextKind: Integer, nextValue: int64(7)},
		{name: "comment-lf", suffix: []byte("% comment\n7"), nextKind: Integer, nextValue: int64(7)},
		{name: "comment-cr", suffix: []byte("% comment\r7"), nextKind: Integer, nextValue: int64(7)},
		{name: "comment-crlf", suffix: []byte("% comment\r\n7"), nextKind: Integer, nextValue: int64(7)},
		{name: "comment-form-feed", suffix: []byte("% comment\f7"), nextKind: Integer, nextValue: int64(7)},
		{name: "array", suffix: []byte("[7]"), nextKind: ArrayStart},
		{name: "procedure", suffix: []byte("{7}"), nextKind: ProcedureStart},
		{name: "literal-name", suffix: []byte("/next"), nextKind: LiteralName, nextValue: "next"},
		{name: "binary-int8", suffix: []byte{136, 0x2a}, nextKind: Integer, nextValue: int64(42)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := append([]byte("2#10"), tt.suffix...)
			lexer := New(source)
			first, err := lexer.Next()
			if err != nil {
				t.Fatalf("first Next(): %v", err)
			}
			if first.Kind != Integer || first.Value != int64(2) || first.Text != "2#10" ||
				first.Start.Offset != 0 || first.End.Offset != 4 {
				t.Fatalf("first token = %#v, want Integer(2) spanning [0,4)", first)
			}
			next, err := lexer.Next()
			if err != nil {
				t.Fatalf("second Next(): %v", err)
			}
			if next.Kind != tt.nextKind || (tt.nextValue != nil && next.Value != tt.nextValue) {
				t.Fatalf("second token = (%s, %#v), want (%s, %#v)", next.Kind, next.Value, tt.nextKind, tt.nextValue)
			}
			if next.Start.Offset < first.End.Offset {
				t.Fatalf("next token starts at %d before radix token end %d", next.Start.Offset, first.End.Offset)
			}
		})
	}
}

func TestLexRadixCandidateMustEndBeforeNameBytes(t *testing.T) {
	for _, suffix := range []string{
		"#tail", "tail", "_tail", "@tail", ".tail", "E+2",
	} {
		source := "16#FF" + suffix
		t.Run(fmt.Sprintf("suffix-%q", suffix), func(t *testing.T) {
			tokens, err := New([]byte(source)).All()
			if err != nil {
				t.Fatalf("All(%q): %v", source, err)
			}
			if len(tokens) != 2 || tokens[0].Kind != Name || tokens[0].Value != source ||
				tokens[0].Text != source || tokens[1].Kind != EOF {
				t.Fatalf("tokens = %#v, want one complete executable Name(%q) and EOF", tokens, source)
			}
		})
	}
}


// Increment 3556: exercise the decimal integer/real grammar as a cross-product
// of optional signs, mantissa shapes, and exponent spellings.
func TestLexDecimalGrammarCrossProduct(t *testing.T) {
	signs := []string{"", "+", "-"}
	mantissas := []struct {
		text string
		real bool
	}{
		{text: "0"}, {text: "00"}, {text: "1"}, {text: "01"},
		{text: ".0", real: true}, {text: "0.", real: true},
		{text: "0.0", real: true}, {text: "1.", real: true},
		{text: ".1", real: true}, {text: "1.0", real: true},
	}
	exponents := []struct {
		text string
		real bool
	}{
		{text: ""}, {text: "e0", real: true}, {text: "E00", real: true},
		{text: "e+1", real: true}, {text: "E-01", real: true},
	}
	for _, sign := range signs {
		for _, mantissa := range mantissas {
			for _, exponent := range exponents {
				source := sign + mantissa.text + exponent.text
				wantKind := Integer
				if mantissa.real || exponent.real {
					wantKind = Real
				}
				t.Run(fmt.Sprintf("%q", source), func(t *testing.T) {
					if !numericSyntax(source) {
						t.Fatalf("numericSyntax(%q) = false, want true", source)
					}
					value, ok := parseNumber(source)
					if !ok {
						t.Fatalf("parseNumber(%q) failed", source)
					}
					switch wantKind {
					case Integer:
						if _, ok := value.(int64); !ok {
							t.Fatalf("parseNumber(%q) = %#v (%T), want int64", source, value, value)
						}
					case Real:
						if _, ok := value.(float64); !ok {
							t.Fatalf("parseNumber(%q) = %#v (%T), want float64", source, value, value)
						}
					}
					tokens, err := New([]byte(source + " 7")).All()
					if err != nil {
						t.Fatalf("All(%q): %v", source, err)
					}
					if len(tokens) != 3 || tokens[0].Kind != wantKind ||
						tokens[0].Text != source || tokens[0].Start.Offset != 0 ||
						tokens[0].End.Offset != len(source) {
						t.Fatalf("tokens = %#v, want %s token preserving %q and its exact span", tokens, wantKind, source)
					}
					if tokens[1].Kind != Integer || tokens[1].Value != int64(7) || tokens[2].Kind != EOF {
						t.Fatalf("following tokens = %#v, want Integer(7), EOF", tokens[1:])
					}
				})
			}
		}
	}
}

func TestLexDecimalGrammarMalformedCrossProductRemainsName(t *testing.T) {
	for _, source := range []string{
		"", "+", "-", ".", "+.", "-.", "e0", "E+1", ".e1", "1e", "1E+",
		"1E-", "1e++1", "1e--1", "1e+-1", "1e-+1", "1..", "..1",
		"1.0.0", "1e1.0", "1.0e1e2", "++1", "--1", "+-1", "-+1",
	} {
		if source == "" {
			continue // Empty input is EOF, not a word.
		}
		t.Run(fmt.Sprintf("%q", source), func(t *testing.T) {
			if numericSyntax(source) {
				t.Fatalf("numericSyntax(%q) = true, want false", source)
			}
			if _, ok := parseNumber(source); ok {
				t.Fatalf("parseNumber(%q) succeeded, want malformed spelling", source)
			}
			tokens, err := New([]byte(source)).All()
			if err != nil {
				t.Fatalf("All(%q): %v", source, err)
			}
			if len(tokens) != 2 || tokens[0].Kind != Name || tokens[0].Value != source ||
				tokens[0].Text != source || tokens[1].Kind != EOF {
				t.Fatalf("tokens = %#v, want complete executable Name(%q), EOF", tokens, source)
			}
		})
	}
}


// TestLexRadixCandidateEndingInHexExponentLettersIsValid verifies that e/E
// are ordinary radix digits in base 16, not decimal exponent markers.
func TestLexRadixCandidateEndingInHexExponentLettersIsValid(t *testing.T) {
	for _, tt := range []struct {
		source string
		want   int64
	}{
		{source: "16#FFe2", want: 65506},
		{source: "16#1E", want: 30},
		{source: "16#1e", want: 30},
	} {
		t.Run(tt.source, func(t *testing.T) {
			tokens, err := New([]byte(tt.source)).All()
			if err != nil {
				t.Fatalf("All(%q): %v", tt.source, err)
			}
			if len(tokens) != 2 || tokens[0].Kind != Integer || tokens[0].Value != tt.want ||
				tokens[0].Text != tt.source || tokens[1].Kind != EOF {
				t.Fatalf("tokens = %#v, want radix Integer(%d) and EOF", tokens, tt.want)
			}
		})
	}
}


// Increment 3557: exercise the same binary64 overflow midpoint through the
// decimal-real conversion path (rather than integer-to-real promotion).
func TestLexDecimalRealFloat64OverflowMidpoint(t *testing.T) {
	one := big.NewInt(1)
	overflowMidpoint := new(big.Int).Sub(
		new(big.Int).Lsh(new(big.Int).Set(one), 1024),
		new(big.Int).Lsh(new(big.Int).Set(one), 970),
	)
	belowMidpoint := new(big.Int).Sub(new(big.Int).Set(overflowMidpoint), one)
	aboveMidpoint := new(big.Int).Add(new(big.Int).Set(overflowMidpoint), one)

	tests := []struct {
		name      string
		source    string
		wantBits  uint64
		wantRange bool
	}{
		{name: "positive-below-midpoint", source: belowMidpoint.String() + ".0", wantBits: 0x7fefffffffffffff},
		{name: "negative-below-midpoint", source: "-" + belowMidpoint.String() + ".0", wantBits: 0xffefffffffffffff},
		{name: "positive-exact-midpoint", source: overflowMidpoint.String() + ".0", wantRange: true},
		{name: "negative-exact-midpoint", source: "-" + overflowMidpoint.String() + ".0", wantRange: true},
		{name: "positive-above-midpoint", source: aboveMidpoint.String() + ".0", wantRange: true},
		{name: "negative-above-midpoint", source: "-" + aboveMidpoint.String() + ".0", wantRange: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !numericSyntax(tt.source) {
				t.Fatalf("numericSyntax(%q) = false, want valid real syntax", tt.source)
			}
			value, ok := parseNumber(tt.source)
			if tt.wantRange {
				if ok {
					t.Fatalf("parseNumber(%q) = (%#v, true), want float64 range failure", tt.source, value)
				}
				_, err := New([]byte(tt.source)).Next()
				var lexErr *LexError
				if !errors.As(err, &lexErr) ||
					lexErr.Message != "numeric value exceeds implementation range" ||
					lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
					t.Fatalf("Next() error = %#v, want positioned numeric range error", err)
				}
				return
			}
			got, isReal := value.(float64)
			if !ok || !isReal || math.Float64bits(got) != tt.wantBits {
				t.Fatalf("parseNumber(%q) = (%#v, %v), bits %#016x; want %#016x",
					tt.source, value, ok, math.Float64bits(got), tt.wantBits)
			}
			tokens, err := New([]byte(tt.source + " 3")).All()
			if err != nil {
				t.Fatalf("All(%q): %v", tt.source, err)
			}
			if len(tokens) != 3 || tokens[0].Kind != Real ||
				math.Float64bits(tokens[0].Value.(float64)) != tt.wantBits ||
				tokens[0].Text != tt.source || tokens[0].End.Offset != len(tt.source) ||
				tokens[1].Kind != Integer || tokens[1].Value != int64(3) ||
				tokens[2].Kind != EOF {
				t.Fatalf("tokens = %#v, want correctly rounded Real, Integer(3), EOF", tokens)
			}
		})
	}
}


// Increment 3558: exhaustively classify every possible first source byte.
// This closes the top-level scanner dispatch inventory independently of the
// deeper payload/escape-domain tests.
func TestLexTopLevelByteDispatchExhaustive(t *testing.T) {
	for value := 0; value <= 255; value++ {
		b := byte(value)
		t.Run(fmt.Sprintf("byte-%02X", value), func(t *testing.T) {
			source := []byte{b, ' '}
			if isBinaryTokenIntroducer(b) {
				source = []byte{b} // no payload: every binary form must reject truncation
			}
			lexer := New(source)
			token, err := lexer.Next()

			if isWhite(b) {
				if err != nil || token.Kind != EOF {
					t.Fatalf("Next() = (%#v, %v), want EOF for PostScript whitespace 0x%02X", token, err, b)
				}
				return
			}

			if isBinaryTokenIntroducer(b) {
				var lexErr *LexError
				if !errors.As(err, &lexErr) {
					t.Fatalf("Next() = (%#v, %v), want positioned truncation error for binary introducer 0x%02X", token, err, b)
				}
				if lexErr.Position != (Position{Offset: 0, Line: 1, Column: 1}) {
					t.Fatalf("binary introducer error position = %+v, want token start", lexErr.Position)
				}
				return
			}

			switch b {
			case '(':
				if err == nil {
					t.Fatalf("Next() = %#v, want unterminated string error", token)
				}
				return
			case ')', '>':
				var lexErr *LexError
				if !errors.As(err, &lexErr) {
					t.Fatalf("Next() = (%#v, %v), want unexpected closing delimiter error", token, err)
				}
				return
			case ']':
				if err != nil || token.Kind != ArrayEnd {
					t.Fatalf("Next() = (%#v, %v), want ArrayEnd", token, err)
				}
			case '}':
				if err != nil || token.Kind != ProcedureEnd {
					t.Fatalf("Next() = (%#v, %v), want ProcedureEnd", token, err)
				}
			case '<':
				if err == nil {
					t.Fatalf("Next() = %#v, want unterminated hexadecimal string error", token)
				}
				return
			case '[':
				if err != nil || token.Kind != ArrayStart {
					t.Fatalf("Next() = (%#v, %v), want ArrayStart", token, err)
				}
			case '{':
				if err != nil || token.Kind != ProcedureStart {
					t.Fatalf("Next() = (%#v, %v), want ProcedureStart", token, err)
				}
			case '/':
				if err != nil || token.Kind != LiteralName || token.Value != "" {
					t.Fatalf("Next() = (%#v, %v), want empty LiteralName", token, err)
				}
			case '%':
				if err != nil || token.Kind != EOF {
					t.Fatalf("Next() = (%#v, %v), want comment-to-EOF", token, err)
				}
			case '0', '1', '2', '3', '4', '5', '6', '7', '8', '9':
				want := int64(b - '0')
				if err != nil || token.Kind != Integer || token.Value != want || token.Text != string([]byte{b}) {
					t.Fatalf("Next() = (%#v, %v), want one-byte decimal Integer %d", token, err, want)
				}
			default:
				if err != nil || token.Kind != Name || token.Value != string([]byte{b}) ||
					token.Text != string([]byte{b}) {
					t.Fatalf("Next() = (%#v, %v), want one-byte executable Name", token, err)
				}
			}
		})
	}
}


// Increment 3559: ambiguous multi-byte delimiter prefixes must be consumed
// atomically, without swallowing adjacent tokens or shifting byte positions.
func TestLexMultiByteDelimiterPrefixMatrix(t *testing.T) {
	tests := []struct {
		name   string
		source string
		kinds  []Kind
		values []any
		texts  []string
		ends   []int
	}{
		{
			name: "dictionary-open-close-adjacent",
			source: "<<x>>",
			kinds: []Kind{DictionaryStart, Name, DictionaryEnd, EOF},
			values: []any{nil, "x", nil, nil},
			texts: []string{"<<", "x", ">>", ""},
			ends: []int{2, 3, 5, 5},
		},
		{
			name: "ascii85-empty-adjacent-name",
			source: "<~~>tail",
			kinds: []Kind{String, Name, EOF},
			values: []any{"", "tail", nil},
			texts: []string{"<~~>", "tail", ""},
			ends: []int{4, 8, 8},
		},
		{
			name: "ascii85-zero-tuple-adjacent-name",
			source: "<~z~>x",
			kinds: []Kind{String, Name, EOF},
			values: []any{"\x00\x00\x00\x00", "x", nil},
			texts: []string{"<~z~>", "x", ""},
			ends: []int{5, 6, 6},
		},
		{
			name: "immediately-evaluated-name",
			source: "//name",
			kinds: []Kind{ImmediatelyEvaluatedName, EOF},
			values: []any{"name", nil},
			texts: []string{"//name", ""},
			ends: []int{6, 6},
		},
		{
			name: "empty-immediately-evaluated-name",
			source: "//",
			kinds: []Kind{ImmediatelyEvaluatedName, EOF},
			values: []any{"", nil},
			texts: []string{"//", ""},
			ends: []int{2, 2},
		},
		{
			name: "triple-slash-splits-after-empty-prefix",
			source: "///name",
			kinds: []Kind{ImmediatelyEvaluatedName, LiteralName, EOF},
			values: []any{"", "name", nil},
			texts: []string{"//", "/name", ""},
			ends: []int{2, 7, 7},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tokens, err := New([]byte(tt.source)).All()
			if err != nil {
				t.Fatalf("All(%q): %v", tt.source, err)
			}
			if len(tokens) != len(tt.kinds) {
				t.Fatalf("got %d tokens (%#v), want %d", len(tokens), tokens, len(tt.kinds))
			}
			start := 0
			for i, token := range tokens {
				if token.Kind != tt.kinds[i] || token.Value != tt.values[i] ||
					token.Text != tt.texts[i] || token.Start.Offset != start ||
					token.End.Offset != tt.ends[i] {
					t.Fatalf("token[%d] = %#v, want kind=%v value=%#v text=%q span=[%d,%d)",
						i, token, tt.kinds[i], tt.values[i], tt.texts[i], start, tt.ends[i])
				}
				start = tt.ends[i]
			}
		})
	}
}

func TestLexAmbiguousDelimiterPrefixTruncationAndRecovery(t *testing.T) {
	tests := []struct {
		name       string
		source     string
		firstKind  Kind
		firstText  string
		firstEnd   int
		secondErr  string
	}{
		{name: "single-less-than", source: "<<", firstKind: DictionaryStart, firstText: "<<", firstEnd: 2, secondErr: ""},
		{name: "single-greater-than", source: ">", secondErr: "unexpected '>'"},
		{name: "triple-less-than", source: "<<<", firstKind: DictionaryStart, firstText: "<<", firstEnd: 2, secondErr: "unterminated hexadecimal string"},
		{name: "triple-greater-than", source: ">>>", firstKind: DictionaryEnd, firstText: ">>", firstEnd: 2, secondErr: "unexpected '>'"},
		{name: "ascii85-opener-only", source: "<~", secondErr: "unterminated ASCII85 string"},
		{name: "hex-opener-only", source: "<", secondErr: "unterminated hexadecimal string"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			lexer := New([]byte(tt.source))
			if tt.firstText != "" {
				first, err := lexer.Next()
				if err != nil || first.Kind != tt.firstKind || first.Text != tt.firstText ||
					first.Start.Offset != 0 || first.End.Offset != tt.firstEnd {
					t.Fatalf("first Next() = (%#v, %v), want %v %q span [0,%d)",
						first, err, tt.firstKind, tt.firstText, tt.firstEnd)
				}
			}
			if tt.secondErr == "" {
				if tt.firstText == "" {
					t.Fatal("test requires either a first token or an expected error")
				}
				eof, err := lexer.Next()
				if err != nil || eof.Kind != EOF || eof.Start.Offset != len(tt.source) {
					t.Fatalf("final Next() = (%#v, %v), want EOF at %d", eof, err, len(tt.source))
				}
				return
			}
			_, err := lexer.Next()
			var lexErr *LexError
			if !errors.As(err, &lexErr) || lexErr.Message != tt.secondErr {
				t.Fatalf("Next() error = %#v, want %q", err, tt.secondErr)
			}
		})
	}
}




 
func TestLexHomogeneousNumberArrayPayloadLineEndings(t *testing.T) {
	tests := []struct {
		name       string
		payload    []byte
		wantLine   int
		wantColumn int
	}{
		{
			name:       "crlf-inside-opaque-payload-followed-by-lf",
			payload:    []byte{'\r', '\n', 0, 0},
			wantLine:   3,
			wantColumn: 1,
		},
		{
			name:       "crlf-split-at-payload-boundary",
			payload:    []byte{1, 2, 3, '\r'},
			wantLine:   2,
			wantColumn: 1,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := []byte{149, 0, 0, 1}
			source = append(source, tt.payload...)
			source = append(source, '\n', 'x')
			tokens, err := New(source).All()
			if err != nil {
				t.Fatal(err)
			}
			if len(tokens) != 3 || tokens[0].Kind != HomogeneousNumberArray {
				t.Fatalf("tokens = %#v", tokens)
			}
			next := tokens[1]
			if next.Kind != Name || next.Value != "x" {
				t.Fatalf("following token = %#v, want name x", next)
			}
			if next.Start.Line != tt.wantLine || next.Start.Column != tt.wantColumn {
				t.Fatalf("following token starts at %+v, want line %d column %d", next.Start, tt.wantLine, tt.wantColumn)
			}
		})
	}
}


func TestLexCommentTerminatorsHideCompositeDelimiters(t *testing.T) {
	for _, tc := range []struct {
		name      string
		terminator string
	}{
		{name: "LF", terminator: "\n"},
		{name: "CR", terminator: "\r"},
		{name: "CRLF", terminator: "\r\n"},
		{name: "FormFeed", terminator: "\f"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			source := []byte("% ] } >> [ { << " + tc.terminator + "42")
			tokens, err := New(source).All()
			if err != nil {
				t.Fatalf("lex comment terminated by %s: %v", tc.name, err)
			}
			if len(tokens) != 2 || tokens[0].Kind != Integer || tokens[0].Value != int64(42) || tokens[1].Kind != EOF {
				t.Fatalf("tokens after %s comment = %#v, want Integer(42), EOF", tc.name, tokens)
			}
			if got, want := tokens[0].Start.Offset, len(source)-2; got != want {
				t.Errorf("integer starts at byte %d, want %d", got, want)
			}
		})
	}
}


func TestLexBinaryIntegerAfterCommentTerminators(t *testing.T) {
	binary42 := []byte{132, 0, 0, 0, 42}
	for _, tc := range []struct {
		name       string
		terminator string
		wantLine   int
		wantColumn int
	}{
		{name: "LF", terminator: "\n", wantLine: 2, wantColumn: 1},
		{name: "CR", terminator: "\r", wantLine: 2, wantColumn: 1},
		{name: "CRLF", terminator: "\r\n", wantLine: 2, wantColumn: 1},
		{name: "FormFeed", terminator: "\f", wantLine: 1, wantColumn: 11},
	} {
		t.Run(tc.name, func(t *testing.T) {
			prefix := []byte("% ignored" + tc.terminator)
			source := append(append([]byte(nil), prefix...), binary42...)
			tokens, err := New(source).All()
			if err != nil {
				t.Fatalf("scan binary integer after %s comment: %v", tc.name, err)
			}
			if len(tokens) != 2 || tokens[0].Kind != Integer || tokens[0].Value != int64(42) || tokens[1].Kind != EOF {
				t.Fatalf("tokens = %#v, want binary Integer(42), EOF", tokens)
			}
			if got, want := tokens[0].Start, (Position{Offset: len(prefix), Line: tc.wantLine, Column: tc.wantColumn}); got != want {
				t.Errorf("binary token start = %+v, want %+v", got, want)
			}
			if got, want := tokens[0].End, (Position{Offset: len(source), Line: tc.wantLine, Column: tc.wantColumn + 5}); got != want {
				t.Errorf("binary token end = %+v, want %+v", got, want)
			}
		})
	}
}


func TestLexerAndRuntimeReaderShareSourceCursor(t *testing.T) {
	source := NewSource([]byte("/first\nRAW\r\n/second"))
	lexer := NewWithSource(source)

	first, err := lexer.Next()
	if err != nil {
		t.Fatal(err)
	}
	if first.Kind != LiteralName || first.Value != "first" {
		t.Fatalf("first token = %#v, want literal name /first", first)
	}
	if got, want := source.Position(), (Position{Offset: 6, Line: 1, Column: 7}); got != want {
		t.Fatalf("source position after lexer token = %+v, want %+v", got, want)
	}

	// Consume opaque bytes through the shared source exactly as a runtime
	// currentfile reader would. Split the CRLF pair across reads to verify
	// line accounting remains stable when the lexer resumes.
	raw := make([]byte, 5)
	n, err := source.Read(raw)
	if err != nil {
		t.Fatal(err)
	}
	if n != len(raw) || string(raw) != "\nRAW\r" {
		t.Fatalf("raw read = %d bytes %q, want %q", n, raw[:n], "\nRAW\r")
	}
	if got, want := source.Position(), (Position{Offset: 11, Line: 3, Column: 1}); got != want {
		t.Fatalf("source position after raw read = %+v, want %+v", got, want)
	}

	second, err := lexer.Next()
	if err != nil {
		t.Fatal(err)
	}
	if second.Kind != LiteralName || second.Value != "second" {
		t.Fatalf("resumed token = %#v, want literal name /second", second)
	}
	if got, want := second.Start, (Position{Offset: 12, Line: 3, Column: 1}); got != want {
		t.Fatalf("resumed token start = %+v, want %+v", got, want)
	}

	if got := source.Remaining(); got != 0 {
		t.Fatalf("remaining source bytes = %d, want 0", got)
	}
	if _, err := source.Read(raw); err != io.EOF {
		t.Fatalf("read at exhausted source = %v, want io.EOF", err)
	}
}

func TestNewWithSourceAndSystemNameResolverSharesCursor(t *testing.T) {
	source := NewSource([]byte("42"))
	resolver := SystemNameResolverFunc(func(index uint32) (string, bool) {
		return "resolved", index == 7
	})
	lexer := NewWithSourceAndSystemNameResolver(source, resolver)

	token, err := lexer.Next()
	if err != nil {
		t.Fatal(err)
	}
	if token.Kind != Integer || token.Value != int64(42) {
		t.Fatalf("token = %#v, want integer 42", token)
	}
	if got, want := source.Position(), token.End; got != want {
		t.Fatalf("shared source position = %+v, token end = %+v", got, want)
	}
}


// Increment 6084: cover nil and internally empty shared-source constructors,
// plus defensive Source receiver and cursor-boundary behavior.
func TestNewWithSourceAndSourceDefensiveBoundaries(t *testing.T) {
	for _, source := range []*Source{nil, {}} {
		lexer := NewWithSource(source)
		token, err := lexer.Next()
		if err != nil || token.Kind != EOF {
			t.Fatalf("NewWithSource(%#v).Next() = (%#v, %v), want EOF", source, token, err)
		}
	}

	var nilSource *Source
	if got := nilSource.Position(); got != (Position{}) {
		t.Fatalf("nil Source.Position() = %+v, want zero position", got)
	}
	if got := nilSource.Remaining(); got != 0 {
		t.Fatalf("nil Source.Remaining() = %d, want 0", got)
	}
	if n, err := nilSource.Read(make([]byte, 1)); n != 0 || err == nil {
		t.Fatalf("nil Source.Read() = (%d, %v), want (0, error)", n, err)
	}

	source := NewSource([]byte("x"))
	if n, err := source.Read(nil); n != 0 || err != nil {
		t.Fatalf("zero-length Source.Read() = (%d, %v), want (0, nil)", n, err)
	}
	for _, offset := range []int{-1, 2} {
		source.lexer.off = offset
		if n, err := source.Read(make([]byte, 1)); n != 0 || err == nil {
			t.Fatalf("Source.Read() with cursor %d = (%d, %v), want (0, error)", offset, n, err)
		}
	}
}
