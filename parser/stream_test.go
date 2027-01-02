package parser

import (
	"testing"

	"github.com/jilieryuyi/go-PostScript/lexer"
)

func TestStreamBecomesTerminalAfterLexicalError(t *testing.T) {
	source := lexer.NewSource([]byte("/before <GG> /after"))
	stream := NewStream(source, 0, nil)

	if node, ok, err := stream.NextObject(); err != nil || !ok ||
		node.Kind != AtomNode || node.Token.Kind != lexer.LiteralName || node.Token.Value != "before" {
		t.Fatalf("first NextObject() = (%#v, %t, %v), want literal name /before", node, ok, err)
	}

	if node, ok, err := stream.NextObject(); err == nil || ok {
		t.Fatalf("malformed hex string NextObject() = (%#v, %t, %v), want lexical error", node, ok, err)
	}

	remainingAfterError := source.Remaining()
	if node, ok, err := stream.NextObject(); err != nil || ok {
		t.Fatalf("NextObject() after lexical error = (%#v, %t, %v), want terminal (zero-value, false, nil)", node, ok, err)
	}
	if got := source.Remaining(); got != remainingAfterError {
		t.Fatalf("source consumed %d additional bytes after terminal lexical error; remaining before=%d after=%d",
			remainingAfterError-got, remainingAfterError, got)
	}
}

func TestStreamBecomesTerminalAfterStructuralError(t *testing.T) {
	source := lexer.NewSource([]byte("[1"))
	stream := NewStream(source, 0, nil)

	if node, ok, err := stream.NextObject(); err == nil || ok {
		t.Fatalf("unterminated array NextObject() = (%#v, %t, %v), want syntax error", node, ok, err)
	}
	if got := source.Remaining(); got != 0 {
		t.Fatalf("source remaining after unterminated array = %d, want EOF", got)
	}

	if node, ok, err := stream.NextObject(); err != nil || ok {
		t.Fatalf("NextObject() after structural error = (%#v, %t, %v), want terminal (zero-value, false, nil)", node, ok, err)
	}
}

func TestNilStreamNextObjectReturnsSyntaxError(t *testing.T) {
	var stream *Stream
	if node, ok, err := stream.NextObject(); err == nil || ok {
		t.Fatalf("nil stream NextObject() = (%#v, %t, %v), want syntax error", node, ok, err)
	}
}


func TestStreamNilSourceAndEmptySource(t *testing.T) {
	stream := NewStream(nil, 0, nil)
	if stream.Source() == nil {
		t.Fatal("NewStream(nil, ...) returned a nil source")
	}
	if stream.maxDepth != 256 {
		t.Fatalf("default maxDepth = %d, want 256", stream.maxDepth)
	}
	if node, ok, err := stream.NextObject(); err != nil || ok {
		t.Fatalf("empty stream NextObject() = (%#v, %t, %v), want EOF", node, ok, err)
	}
	if node, ok, err := stream.NextObject(); err != nil || ok {
		t.Fatalf("repeated empty stream NextObject() = (%#v, %t, %v), want terminal EOF", node, ok, err)
	}

	var nilStream *Stream
	if got := nilStream.Source(); got != nil {
		t.Fatalf("nil Stream.Source() = %p, want nil", got)
	}
	if node, ok, err := (&Stream{}).NextObject(); err == nil || ok {
		t.Fatalf("stream without lexer NextObject() = (%#v, %t, %v), want syntax error", node, ok, err)
	}
}

func TestStreamParserRejectsMismatchedCompositeCloser(t *testing.T) {
	stream := NewStream(lexer.NewSource([]byte("[1}")), 0, nil)
	if node, ok, err := stream.NextObject(); err == nil || ok {
		t.Fatalf("mismatched composite NextObject() = (%#v, %t, %v), want parser syntax error", node, ok, err)
	}
	if node, ok, err := stream.NextObject(); err != nil || ok {
		t.Fatalf("NextObject() after parser error = (%#v, %t, %v), want terminal EOF", node, ok, err)
	}
}
