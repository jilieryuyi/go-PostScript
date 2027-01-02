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
