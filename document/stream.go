package document

import (
	"fmt"

	"github.com/jilieryuyi/go-PostScript/lexer"
	"github.com/jilieryuyi/go-PostScript/object"
	"github.com/jilieryuyi/go-PostScript/parser"
	"github.com/jilieryuyi/go-PostScript/vm"
)

// ProgramStream converts one top-level PostScript object at a time. Its
// Source cursor is shared with the parser, allowing a runtime consumer to read
// opaque currentfile data between calls to NextProgram.
type ProgramStream struct {
	source *lexer.Source
	parser *parser.Stream
	done   bool
	file   *object.File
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


// CurrentFile returns a stable read-only runtime file backed by the exact
// source cursor used by the parser. Repeated calls return the same file object.
func (s *ProgramStream) CurrentFile() (*object.File, error) {
	if s == nil || s.source == nil {
		return nil, fmt.Errorf("document: nil program stream")
	}
	if s.file != nil {
		return s.file, nil
	}
	file, err := object.NewFile(s.source, nil, nil, object.FileReadOnly)
	if err != nil {
		return nil, fmt.Errorf("document: create current input file: %w", err)
	}
	s.file = file
	return file, nil
}

 
// ExecuteAll runs a program stream one top-level object at a time using one
// interpreter. Interpreter stacks and dictionaries therefore persist across
// objects, while currentfile reads share the parser's source cursor.
func (s *ProgramStream) ExecuteAll(interpreter *vm.Interpreter) error {
	return s.ExecuteAllWithOptions(interpreter, vm.ExecuteOptions{})
}

// ExecuteAllWithOptions is ExecuteAll with the VM's normal per-object execution
// options. In particular, cancellation is checked before each streamed object
// is executed, without sacrificing the shared currentfile source cursor.
func (s *ProgramStream) ExecuteAllWithOptions(interpreter *vm.Interpreter, options vm.ExecuteOptions) error {
	if s == nil {
		return fmt.Errorf("document: nil program stream")
	}
	if interpreter == nil || interpreter.Context == nil {
		return fmt.Errorf("document: nil stream interpreter or execution context")
	}
	currentFile, err := s.CurrentFile()
	if err != nil {
		return err
	}
	previousCurrentFile := interpreter.Context.CurrentFile
	interpreter.Context.CurrentFile = currentFile
	defer func() {
		interpreter.Context.CurrentFile = previousCurrentFile
	}()

	for index := 0; ; index++ {
		program, ok, err := s.NextProgram()
		if err != nil {
			return fmt.Errorf("document: execute stream object %d: %w", index, err)
		}
		if !ok {
			return nil
		}
		if err := interpreter.ExecuteWithOptions(program, options); err != nil {
			return fmt.Errorf("document: execute stream object %d: %w", index, err)
		}
	}
}
