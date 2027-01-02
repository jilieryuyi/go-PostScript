package parser

import (
	"github.com/jilieryuyi/go-PostScript/lexer"
)

// Stream incrementally parses one top-level PostScript object at a time.
// Unlike ParseSource, it does not tokenize bytes beyond the returned object.
// A caller may execute that object (and consume raw currentfile data through
// the same Source) before asking Stream for the next object. Resolver callbacks
// are preflighted within each object, not across the not-yet-read remainder of
// the source; a later malformed object therefore cannot prevent callbacks for
// an earlier successfully parsed object.
type Stream struct {
	source   *lexer.Source
	lexer    *lexer.Lexer
	maxDepth int
	resolver lexer.SystemNameResolver
	done     bool
}

// NewStream creates an incremental parser over a shared lexer source cursor.
// Values of maxDepth less than one select the standard safe default.
func NewStream(source *lexer.Source, maxDepth int, resolver lexer.SystemNameResolver) *Stream {
	if source == nil {
		source = lexer.NewSource(nil)
	}
	if maxDepth < 1 {
		maxDepth = 256
	}
	return &Stream{
		source: source, lexer: lexer.NewWithSourceAndSystemNameResolver(source, resolver),
		maxDepth: maxDepth, resolver: resolver,
	}
}

// Source returns the exact cursor used by this stream's lexer. Runtime raw-data
// readers must use this value rather than creating a second reader over bytes.
func (s *Stream) Source() *lexer.Source {
	if s == nil {
		return nil
	}
	return s.source
}

// NextObject returns the next parsed top-level object. The bool is false only
// after the source reaches EOF. Lexical and structural errors are returned
// without scanning beyond the current top-level object.
func (s *Stream) NextObject() (node Node, ok bool, err error) {
	if s == nil || s.lexer == nil {
		return Node{}, false, &SyntaxError{Message: "nil parser stream"}
	}
	if s.done {
		return Node{}, false, nil
	}

	tokens := make([]lexer.Token, 0, 8)
	var expected []lexer.Kind
	for {
		token, lexErr := s.lexer.Next()
		if lexErr != nil {
			s.done = true
			return Node{}, false, lexErr
		}
		if token.Kind == lexer.EOF {
			s.done = true
			if len(tokens) == 0 {
				return Node{}, false, nil
			}
			tokens = append(tokens, token)
			break
		}

		tokens = append(tokens, token)
		switch token.Kind {
		case lexer.ArrayStart:
			expected = append(expected, lexer.ArrayEnd)
		case lexer.ProcedureStart:
			expected = append(expected, lexer.ProcedureEnd)
		case lexer.DictionaryStart:
			expected = append(expected, lexer.DictionaryEnd)
		case lexer.ArrayEnd, lexer.ProcedureEnd, lexer.DictionaryEnd:
			if len(expected) > 0 {
				expected = expected[:len(expected)-1]
			}
		}

		// A plain atom completes immediately. Composite objects complete when
		// their outermost closing token is reached; mismatches are left for the
		// normal parser to diagnose using its established error semantics.
		if len(expected) == 0 {
			break
		}
	}

	end := tokens[len(tokens)-1].End
	if tokens[len(tokens)-1].Kind != lexer.EOF {
		tokens = append(tokens, lexer.Token{Kind: lexer.EOF, Start: end, End: end})
	}
	program, parseErr := NewWithMaxDepthAndSystemNameResolver(tokens, s.maxDepth, s.resolver).Parse()
	if parseErr != nil {
		s.done = true
		return Node{}, false, parseErr
	}
	if program == nil || len(program.Nodes) != 1 {
		s.done = true
		return Node{}, false, &SyntaxError{Position: end, Message: "incremental parser did not produce exactly one object"}
	}
	return program.Nodes[0], true, nil
}
