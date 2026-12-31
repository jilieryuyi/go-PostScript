package document

import (
	"fmt"

	"github.com/jilieryuyi/go-PostScript/lexer"
	"github.com/jilieryuyi/go-PostScript/object"
	"github.com/jilieryuyi/go-PostScript/parser"
)

// ProgramStream converts one top-level PostScript object at a time. Its
// Source cursor is shared with the parser, allowing a runtime consumer to read
// opaque currentfile data between calls to NextProgram.
type ProgramStream struct {
	source *lexer.Source
	parser *parser.Stream
	done   bool
}

// NewProgramStream creates an incremental object stream over PostScript source
// bytes. The source is retained without copying; callers must not mutate it
// while the stream is in use.
func NewProgramStream(source []byte) *ProgramStream {
	cursor := lexer.NewSource(source)
	return &ProgramStream{
		source: cursor,
		parser: parser.NewStream(cursor, 256, nil),
	}
}

// Source returns the exact cursor used by the parser. Runtime file capabilities
// must read from this cursor rather than from a second reader over the input.
func (s *ProgramStream) Source() *lexer.Source {
	if s == nil {
		return nil
	}
	return s.source
}

// NextProgram returns a Program containing exactly the next top-level object.
// The returned bool is false only after EOF or a terminal conversion/parser
// failure. The caller may execute the returned object before requesting the
// next one, which is required for correct currentfile stream positioning.
func (s *ProgramStream) NextProgram() (*object.Program, bool, error) {
	if s == nil || s.parser == nil {
		return nil, false, fmt.Errorf("document: nil program stream")
	}
	if s.done {
		return nil, false, nil
	}
	node, ok, err := s.parser.NextObject()
	if err != nil {
		s.done = true
		return nil, false, fmt.Errorf("document: parse PostScript stream: %w", err)
	}
	if !ok {
		s.done = true
		return nil, false, nil
	}
	program, err := object.Convert(&parser.Program{Nodes: []parser.Node{node}})
	if err != nil {
		s.done = true
		return nil, false, fmt.Errorf("document: convert PostScript stream object: %w", err)
	}
	return program, true, nil
}
