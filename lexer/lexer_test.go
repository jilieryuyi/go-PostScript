package lexer

import (
	"math"
	"testing"
)

func TestLexBasicTokens(t *testing.T) {
	src := []byte("12 -3 4.5 1e2 /literal executable [ ] { } << >> % comment\n")
	got, err := New(src).All()
	if err != nil { t.Fatal(err) }
	want := []Kind{Integer,Integer,Real,Real,LiteralName,Name,ArrayStart,ArrayEnd,ProcedureStart,ProcedureEnd,DictionaryStart,DictionaryEnd,EOF}
	if len(got) != len(want) { t.Fatalf("got %d tokens, want %d",len(got),len(want)) }
	for i,k := range want { if got[i].Kind != k { t.Errorf("token %d: got %s, want %s",i,got[i].Kind,k) } }
	if got[0].Value.(int64) != 12 { t.Fatalf("integer value = %v",got[0].Value) }
	if math.Abs(got[2].Value.(float64)-4.5)>1e-9 { t.Fatalf("real value = %v",got[2].Value) }
}

func TestLexStrings(t *testing.T) {
	src := []byte("(a\\n\\050b\\051 \\101 \\(x\\)) <4142 4> <~87cURD_*#TDfTZ)+T~>")
	got, err := New(src).All()
	if err != nil { t.Fatal(err) }
	if got[0].Value != "a\n(b) A (x)" { t.Fatalf("literal string = %q",got[0].Value) }
	if got[1].Value != "AB@" { t.Fatalf("hex string = %q",got[1].Value) }
	if got[2].Value != "Hello, world!" { t.Fatalf("ASCII85 string = %q",got[2].Value) }
}

func TestLexRadixAndNames(t *testing.T) {
	got, err := New([]byte("16#ff /a#20b")).All()
	if err != nil { t.Fatal(err) }
	if got[0].Value.(int64) != 255 { t.Fatalf("radix value = %v",got[0].Value) }
	if got[1].Value != "a b" { t.Fatalf("name value = %v",got[1].Value) }
}

func TestLexNameEscapes(t *testing.T) {\n\tgot, err := New([]byte("a#2Fb /x#23y")).All()\n\tif err != nil { t.Fatal(err) }\n\tif got[0].Value != "a/b" || got[1].Value != "x#y" { t.Fatalf("decoded names = %v, %v", got[0].Value, got[1].Value) }\n}\n\nfunc TestLexErrors(t *testing.T) {
	for _,src := range []string{"(unterminated", "<414", ">", ")", "<xyz>", "bad#Q0name"} {
		if _,err := New([]byte(src)).All(); err == nil { t.Errorf("expected error for %q",src) }
	}
}

func TestLexNestedStringAndLineContinuation(t *testing.T) {
	got,err := New([]byte("(outer(inner)\\\ncontinued)")).All()
	if err != nil { t.Fatal(err) }
	if got[0].Value != "outer(inner)continued" { t.Fatalf("got %q",got[0].Value) }
}

func TestStringLineEndingNormalization(t *testing.T) {
	for _, source := range []string{"(a\\nb)", "(a\\rb)", "(a\\r\\nb)"} {
		got, err := New([]byte(source)).All()
		if err != nil { t.Fatalf("%q: %v", source, err) }
		if got[0].Value != "a\\nb" { t.Errorf("%q decoded as %q", source, got[0].Value) }
	}
}

func TestSourcePosition(t *testing.T) {
	got,err := New([]byte("a\nb")).All()
	if err != nil { t.Fatal(err) }
	if got[1].Start.Line != 2 || got[1].Start.Column != 1 { t.Fatalf("position = %+v",got[1].Start) }
}
