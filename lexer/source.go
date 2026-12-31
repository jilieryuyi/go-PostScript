package lexer

import (
	"fmt"
	"io"
)

// Source owns the original PostScript bytes and the single cursor shared by
// lexical scanning and runtime raw-data consumers such as currentfile.
// Access must be serialized: a lexer token scan and a raw Read cannot overlap.
type Source struct {
	lexer *Lexer
}

// NewSource creates a shared source cursor over src. The byte slice is retained,
// not copied, matching New's historical input ownership semantics.
func NewSource(src []byte) *Source {
	return &Source{lexer: &Lexer{src: src, line: 1, col: 1}}
}

// Position reports the current one-based line/column and zero-based byte offset.
func (s *Source) Position() Position {
	if s == nil || s.lexer == nil {
		return Position{}
	}
	return s.lexer.position()
}

// Remaining reports the number of source bytes not yet consumed.
func (s *Source) Remaining() int {
	if s == nil || s.lexer == nil || s.lexer.off < 0 || s.lexer.off >= len(s.lexer.src) {
		return 0
	}
	return len(s.lexer.src) - s.lexer.off
}

// Read consumes raw source bytes at the exact position where the lexer stopped.
// It never buffers ahead, so a later Lexer.Next resumes at the first unread byte.
func (s *Source) Read(p []byte) (int, error) {
	if s == nil || s.lexer == nil {
		return 0, fmt.Errorf("lexer: nil source")
	}
	if len(p) == 0 {
		return 0, nil
	}
	if s.lexer.off < 0 || s.lexer.off > len(s.lexer.src) {
		return 0, fmt.Errorf("lexer: source cursor %d is outside input bounds", s.lexer.off)
	}
	if s.lexer.off == len(s.lexer.src) {
		return 0, io.EOF
	}
	n := copy(p, s.lexer.src[s.lexer.off:])
	s.lexer.advanceOpaque(n)
	return n, nil
}

