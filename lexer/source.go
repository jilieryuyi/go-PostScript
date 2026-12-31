package lexer

import (
	"fmt"
	"io"
)

// Source owns the original PostScript bytes and the single cursor shared by
// lexical scanning and runtime raw-data consumers such as currentfile.
// Access must be serialized: a lexer token scan and a raw Read cannot overlap.
type Source struct {
	src       []byte
	off       int
	line      int
	col        int
	pendingCR bool
}

// NewSource creates a shared source cursor over src. The byte slice is retained,
// not copied, matching New's historical input ownership semantics.
func NewSource(src []byte) *Source {
	return &Source{src: src, line: 1, col: 1}
}

// Position reports the current one-based line/column and zero-based byte offset.
func (s *Source) Position() Position {
	if s == nil {
		return Position{}
	}
	return Position{Offset: s.off, Line: s.line, Column: s.col}
}

// Remaining reports the number of source bytes not yet consumed.
func (s *Source) Remaining() int {
	if s == nil || s.off < 0 || s.off >= len(s.src) {
		return 0
	}
	return len(s.src) - s.off
}

// Read consumes raw source bytes at the exact position where the lexer stopped.
// It never buffers ahead, so a later Lexer.Next resumes at the first unread byte.
func (s *Source) Read(p []byte) (int, error) {
	if s == nil {
		return 0, fmt.Errorf("lexer: nil source")
	}
	if len(p) == 0 {
		return 0, nil
	}
	if s.off < 0 || s.off > len(s.src) {
		return 0, fmt.Errorf("lexer: source cursor %d is outside input bounds", s.off)
	}
	if s.off == len(s.src) {
		return 0, io.EOF
	}
	n := copy(p, s.src[s.off:])
	s.advanceOpaque(n)
	return n, nil
}

// advanceOpaque consumes exactly n bytes while retaining the lexer's physical
// line accounting, including CRLF pairs split across raw-read boundaries.
func (s *Source) advanceOpaque(n int) {
	if s == nil || n <= 0 || s.off < 0 || s.off >= len(s.src) {
		return
	}
	remaining := len(s.src) - s.off
	if n > remaining {
		n = remaining
	}
	end := s.off + n
	for s.off < end {
		b := s.src[s.off]
		if s.pendingCR {
			s.pendingCR = false
			s.off++
			continue
		}
		s.off++
		switch b {
		case '\r':
			if s.off < end && s.src[s.off] == '\n' {
				s.off++
			} else if s.off == end && s.off < len(s.src) && s.src[s.off] == '\n' {
				s.pendingCR = true
			}
			s.line++
			s.col = 1
		case '\n':
			s.line++
			s.col = 1
		default:
			s.col++
		}
	}
}
