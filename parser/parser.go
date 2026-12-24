// Package parser builds a structural representation of PostScript source.
package parser

import (
	"fmt"
	"math"
	"reflect"
	"sort"
	"sync"

	"github.com/jilieryuyi/go-PostScript/lexer"
)

// NodeKind identifies a parsed source construct.
type NodeKind uint8

const (
	AtomNode NodeKind = iota
	ArrayNode
	ProcedureNode
	DictionaryNode
)

// Node represents one PostScript object or composite source construct.
// Atom stores the original lexer token; composite nodes store their children.
type Node struct {
	Kind  NodeKind
	Token lexer.Token
	// Executable preserves the PostScript executable/literal attribute for
	// objects whose representation carries it (notably binary arrays/strings).
	// Procedure syntax is executable; ordinary bracket arrays are literal.
	Executable bool
	// DeferredExecution marks a BOS encountered while scanning a procedure.
	// PLRM §3.14.2 suppresses BOS immediate execution in deferred contexts.
	DeferredExecution bool
	Children          []Node
}

// Program is the ordered sequence of top-level PostScript objects.
type Program struct {
	Nodes []Node
}

// SyntaxError reports a structural syntax error at a source position.
type SyntaxError struct {
	Position lexer.Position
	Message  string
}

// ResolverPanicError reports a panic raised by a caller-provided system-name
// resolver while the parser is materializing an encoded name.
type ResolverPanicError struct {
	Value any
}

func (e *ResolverPanicError) Error() string {
	if e == nil {
		return "parser: <nil resolver panic>"
	}
	return fmt.Sprintf("parser: system-name resolver panicked (value type %T)", e.Value)
}

// resolveSystemName contains panics from caller-provided resolver code and
// converts them into ordinary parse errors so sync.Once can cache a stable
// non-nil result for every Parse caller.
func resolveSystemName(resolver lexer.SystemNameResolver, index uint32) (name string, found bool, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			name = ""
			found = false
			err = &ResolverPanicError{Value: recovered}
		}
	}()
	name, found = resolver.ResolveSystemName(index)
	return name, found, nil
}

func (e *SyntaxError) Error() string {
	if e == nil {
		return "parser: <nil>"
	}
	return fmt.Sprintf("parser: %s at %d:%d", e.Message, e.Position.Line, e.Position.Column)
}

// Parser consumes a complete token stream, including its EOF token.
type Parser struct {
	tokens         []lexer.Token
	pos            int
	depth          int
	procedureDepth int
	maxDepth       int
	resolver       lexer.SystemNameResolver
	once     sync.Once
	result   *Program
	err      error
}

// ParseSource tokenizes and parses a complete PostScript source byte slice.
// Lexical errors are returned unchanged; structural errors are reported as
// SyntaxError values by the parser. Encoded system-name references remain
// explicit when no resolver is supplied.
func ParseSource(source []byte) (*Program, error) {
	return ParseSourceWithMaxDepth(source, 256)
}

// ParseSourceWithMaxDepth tokenizes and parses PostScript source with an
// explicit composite nesting limit. Values less than one select the safe
// default of 256.
func ParseSourceWithMaxDepth(source []byte, maxDepth int) (*Program, error) {
	return ParseSourceWithMaxDepthAndSystemNameResolver(source, maxDepth, nil)
}

// ParseSourceWithSystemNameResolver tokenizes and parses source while resolving
// encoded PostScript system-name references through resolver. If resolution is
// unavailable (or resolver is nil), encoded references remain explicit. The
// default composite nesting limit is 256.
func ParseSourceWithSystemNameResolver(source []byte, resolver lexer.SystemNameResolver) (*Program, error) {
	return ParseSourceWithMaxDepthAndSystemNameResolver(source, 256, resolver)
}

// ParseSourceWithMaxDepthAndSystemNameResolver tokenizes and parses source with
// an explicit composite nesting limit and an optional encoded system-name
// resolver. Values less than one select the safe default of 256. Resolver
// callbacks are not invoked if lexing or parser preflight fails.
func ParseSourceWithMaxDepthAndSystemNameResolver(source []byte, maxDepth int, resolver lexer.SystemNameResolver) (*Program, error) {
	tokens, err := lexer.New(source).All()
	if err != nil {
		return nil, err
	}
	return NewWithMaxDepthAndSystemNameResolver(tokens, maxDepth, resolver).Parse()
}

// New creates a parser from lexer tokens. The token slice is copied so callers
// may safely reuse or modify their original slice after construction.
func New(tokens []lexer.Token) *Parser {
	return NewWithMaxDepth(tokens, 256)
}

// NewWithSystemNameResolver creates a parser that resolves encoded BOS system-name
// references each time a shared object is materialized in the AST. Resolver callbacks
// may parse other Parser instances, but must not recursively call Parse on this same
// Parser: Parse is single-flight, so same-instance recursive calls cannot complete. Separate Parser
// instances do not serialize calls to a shared Resolver; implementations shared across concurrent
// parses must be concurrency-safe, or callers must provide their own synchronization.
func NewWithSystemNameResolver(tokens []lexer.Token, resolver lexer.SystemNameResolver) *Parser {
	return NewWithMaxDepthAndSystemNameResolver(tokens, 256, resolver)
}

// NewWithMaxDepthAndSystemNameResolver creates a parser with an explicit
// composite nesting limit and an optional encoded system-name resolver.
// Values less than one select the safe default of 256. Resolver callbacks are
// invoked only after the complete token stream has passed side-effect-free
// structural preflight.
func NewWithMaxDepthAndSystemNameResolver(tokens []lexer.Token, maxDepth int, resolver lexer.SystemNameResolver) *Parser {
	p := NewWithMaxDepth(tokens, maxDepth)
	p.resolver = resolver
	return p
}

// NewWithMaxDepth creates a parser with an explicit maximum composite nesting
// depth. Values less than one select the safe default of 256.
func NewWithMaxDepth(tokens []lexer.Token, maxDepth int) *Parser {
	copied := append([]lexer.Token(nil), tokens...)
	// Clone all token payloads with one graph context. Distinct tokens may
	// reference the same mutable backing storage or binary object sequence.
	values := make([]any, len(copied))
	for i := range copied {
		values[i] = copied[i].Value
	}
	slices, byteSlices, objectSlices := prepareTokenSliceClones(values)
	sequences := make(map[*lexer.BinaryObjectSequenceData]*lexer.BinaryObjectSequenceData)
	for i := range copied {
		copied[i].Value = cloneTokenValueWithSeen(copied[i].Value, sequences, &slices, &byteSlices, &objectSlices)
	}
	if maxDepth < 1 {
		maxDepth = 256
	}
	return &Parser{tokens: copied, maxDepth: maxDepth}
}

// cloneTokenValue detaches mutable lexer payloads from caller-owned token data.
// Parser instances promise a stable token snapshot after construction.
type anySliceCloneRegion struct {
	pointer   uintptr
	capacity  int
	clone     []any
	source    []any
	populated bool
}

type byteSliceCloneRegion struct {
	pointer  uintptr
	capacity int
	clone    []byte
	source   []byte
}

type binaryObjectSliceCloneRegion struct {
	pointer   uintptr
	capacity  int
	clone     []lexer.BinaryObject
	source    []lexer.BinaryObject
	populated bool
}

func cloneTokenValue(value any) any {
	slices, byteSlices, objectSlices := prepareTokenSliceClones([]any{value})
	return cloneTokenValueWithSeen(value, make(map[*lexer.BinaryObjectSequenceData]*lexer.BinaryObjectSequenceData), &slices, &byteSlices, &objectSlices)
}

// prepareTokenSliceClones discovers reachable slice views before cloning so
// overlapping views share storage regardless of traversal order.
func prepareTokenSliceClones(values []any) ([]anySliceCloneRegion, []byteSliceCloneRegion, []binaryObjectSliceCloneRegion) {
	var anyViews []anySliceCloneRegion
	var byteViews []byteSliceCloneRegion
	var objectViews []binaryObjectSliceCloneRegion
	seenAny := make(map[[2]uintptr]bool)
	seenBytes := make(map[[2]uintptr]bool)
	seenObjects := make(map[[2]uintptr]bool)
	seenSequences := make(map[*lexer.BinaryObjectSequenceData]bool)

	var visit func(any)
	visit = func(value any) {
		switch v := value.(type) {
		case []any:
			if v == nil || cap(v) == 0 {
				return
			}
			full := v[:cap(v)]
			pointer := reflect.ValueOf(full).Pointer()
			key := [2]uintptr{pointer, uintptr(cap(v))}
			if seenAny[key] {
				return
			}
			seenAny[key] = true
			anyViews = append(anyViews, anySliceCloneRegion{
				pointer: pointer, capacity: cap(v), source: full,
			})
			for _, item := range full {
				visit(item)
			}
		case []byte:
			if v == nil || cap(v) == 0 {
				return
			}
			full := v[:cap(v)]
			pointer := reflect.ValueOf(full).Pointer()
			key := [2]uintptr{pointer, uintptr(cap(v))}
			if !seenBytes[key] {
				seenBytes[key] = true
				byteViews = append(byteViews, byteSliceCloneRegion{
					pointer: pointer, capacity: cap(v), source: v[:cap(v)],
				})
			}
		case *lexer.BinaryObjectSequenceData:
			if v == nil || seenSequences[v] {
				return
			}
			seenSequences[v] = true
			if v.Objects != nil && cap(v.Objects) > 0 {
				fullObjects := v.Objects[:cap(v.Objects)]
				pointer := reflect.ValueOf(fullObjects).Pointer()
				key := [2]uintptr{pointer, uintptr(cap(v.Objects))}
				if !seenObjects[key] {
					seenObjects[key] = true
					objectViews = append(objectViews, binaryObjectSliceCloneRegion{pointer: pointer, capacity: cap(v.Objects), source: v.Objects[:cap(v.Objects)]})
				}
				for _, object := range fullObjects {
					visit(object.Value)
				}
			}
		}
	}
	for _, value := range values {
		visit(value)
	}

	elementSize := reflect.TypeOf((*any)(nil)).Elem().Size()
	objectSize := reflect.TypeOf(lexer.BinaryObject{}).Size()
	sort.Slice(anyViews, func(i, j int) bool {
		return anyViews[i].pointer < anyViews[j].pointer
	})
	var anyRegions []anySliceCloneRegion
	for i := 0; i < len(anyViews); {
		start := anyViews[i].pointer
		end := start + uintptr(anyViews[i].capacity)*elementSize
		j := i + 1
		for j < len(anyViews) && anyViews[j].pointer < end {
			viewEnd := anyViews[j].pointer + uintptr(anyViews[j].capacity)*elementSize
			if viewEnd > end {
				end = viewEnd
			}
			j++
		}
		capacity := int((end - start) / elementSize)
		source := anyViews[i].source
		if capacity != anyViews[i].capacity {
			source = make([]any, capacity)
			copiedEnd := start
			for k := i; k < j; k++ {
				view := anyViews[k]
				viewEnd := view.pointer + uintptr(view.capacity)*elementSize
				if viewEnd <= copiedEnd {
					continue
				}
				dstOffset := int((copiedEnd - start) / elementSize)
				srcOffset := 0
				if copiedEnd > view.pointer {
					srcOffset = int((copiedEnd - view.pointer) / elementSize)
				}
				copy(source[dstOffset:], view.source[srcOffset:])
				copiedEnd = viewEnd
			}
		}
		anyRegions = append(anyRegions, anySliceCloneRegion{
			pointer: start, capacity: capacity, source: source,
		})
		i = j
	}
	for i := range anyRegions {
		anyRegions[i].clone = make([]any, anyRegions[i].capacity)
	}

	sort.Slice(byteViews, func(i, j int) bool {
		return byteViews[i].pointer < byteViews[j].pointer
	})
	var byteRegions []byteSliceCloneRegion
	for i := 0; i < len(byteViews); {
		start := byteViews[i].pointer
		end := start + uintptr(byteViews[i].capacity)
		j := i + 1
		for j < len(byteViews) && byteViews[j].pointer < end {
			viewEnd := byteViews[j].pointer + uintptr(byteViews[j].capacity)
			if viewEnd > end {
				end = viewEnd
			}
			j++
		}
		capacity := int(end - start)
		source := byteViews[i].source
		if capacity != byteViews[i].capacity {
			source = make([]byte, capacity)
			copiedEnd := start
			for k := i; k < j; k++ {
				view := byteViews[k]
				viewEnd := view.pointer + uintptr(view.capacity)
				if viewEnd <= copiedEnd {
					continue
				}
				dstOffset := int(copiedEnd - start)
				srcOffset := 0
				if copiedEnd > view.pointer {
					srcOffset = int(copiedEnd - view.pointer)
				}
				copy(source[dstOffset:], view.source[srcOffset:])
				copiedEnd = viewEnd
			}
		}
		byteRegions = append(byteRegions, byteSliceCloneRegion{
			pointer: start, capacity: capacity, source: source,
		})
		i = j
	}
	for i := range byteRegions {
		byteRegions[i].clone = make([]byte, byteRegions[i].capacity)
		copy(byteRegions[i].clone, byteRegions[i].source)
	}

	sort.Slice(objectViews, func(i, j int) bool {
		return objectViews[i].pointer < objectViews[j].pointer
	})
	var objectRegions []binaryObjectSliceCloneRegion
	for i := 0; i < len(objectViews); {
		start := objectViews[i].pointer
		end := start + uintptr(objectViews[i].capacity)*objectSize
		j := i + 1
		for j < len(objectViews) && objectViews[j].pointer < end {
			viewEnd := objectViews[j].pointer + uintptr(objectViews[j].capacity)*objectSize
			if viewEnd > end {
				end = viewEnd
			}
			j++
		}
		capacity := int((end - start) / objectSize)
		source := objectViews[i].source
		if capacity != objectViews[i].capacity {
			source = make([]lexer.BinaryObject, capacity)
			copiedEnd := start
			for k := i; k < j; k++ {
				view := objectViews[k]
				viewEnd := view.pointer + uintptr(view.capacity)*objectSize
				if viewEnd <= copiedEnd {
					continue
				}
				dstOffset := int((copiedEnd - start) / objectSize)
				srcOffset := 0
				if copiedEnd > view.pointer {
					srcOffset = int((copiedEnd - view.pointer) / objectSize)
				}
				copy(source[dstOffset:], view.source[srcOffset:])
				copiedEnd = viewEnd
			}
		}
		objectRegions = append(objectRegions, binaryObjectSliceCloneRegion{
			pointer: start, capacity: capacity, source: source,
		})
		i = j
	}
	for i := range objectRegions {
		objectRegions[i].clone = make([]lexer.BinaryObject, objectRegions[i].capacity)
		copy(objectRegions[i].clone, objectRegions[i].source)
	}

	return anyRegions, byteRegions, objectRegions
}

// cloneTokenValueWithSeen preserves graph identity while detaching mutable
// payloads. Token payloads may contain cyclic slices or sequence references.
// Slice regions let overlapping views with different starting offsets share the
// same detached backing array.
func cloneTokenValueWithSeen(value any, sequences map[*lexer.BinaryObjectSequenceData]*lexer.BinaryObjectSequenceData, slices *[]anySliceCloneRegion, byteSlices *[]byteSliceCloneRegion, objectSlices *[]binaryObjectSliceCloneRegion) any {
	switch v := value.(type) {
	case *lexer.BinaryObjectSequenceData:
		if v == nil {
			return (*lexer.BinaryObjectSequenceData)(nil)
		}
		if clone, ok := sequences[v]; ok {
			return clone
		}
		cloneValue := *v
		clone := &cloneValue
		sequences[v] = clone
		if v.Objects == nil {
			clone.Objects = nil
		} else {
			fullObjects := v.Objects[:cap(v.Objects)]
			pointer := reflect.ValueOf(fullObjects).Pointer()
			matched := false
			if pointer != 0 && objectSlices != nil {
				objectSize := reflect.TypeOf(lexer.BinaryObject{}).Size()
				index := sort.Search(len(*objectSlices), func(i int) bool {
					return (*objectSlices)[i].pointer > pointer
				}) - 1
				if index >= 0 {
					region := &(*objectSlices)[index]
					if (pointer-region.pointer)%objectSize == 0 {
						offset := int((pointer - region.pointer) / objectSize)
						if offset <= region.capacity && cap(v.Objects) <= region.capacity-offset {
							if !region.populated {
								region.populated = true
								for j := range region.source {
									region.clone[j].Value = cloneTokenValueWithSeen(region.source[j].Value, sequences, slices, byteSlices, objectSlices)
								}
							}
							clone.Objects = region.clone[offset : offset+len(v.Objects) : offset+cap(v.Objects)]
							matched = true
						}
					}
				}
			}
			if !matched {
				clone.Objects = make([]lexer.BinaryObject, len(v.Objects), cap(v.Objects))
				fullSource := v.Objects[:cap(v.Objects)]
				fullClone := clone.Objects[:cap(clone.Objects)]
				copy(fullClone, fullSource)
				for i := range fullClone {
					fullClone[i].Value = cloneTokenValueWithSeen(fullClone[i].Value, sequences, slices, byteSlices, objectSlices)
				}
			}
		}
		return clone
	case []any:
		if v == nil {
			return []any(nil)
		}
		full := v[:cap(v)]
		pointer := reflect.ValueOf(full).Pointer()
		if pointer != 0 && slices != nil {
			elementSize := reflect.TypeOf((*any)(nil)).Elem().Size()
			index := sort.Search(len(*slices), func(i int) bool {
				return (*slices)[i].pointer > pointer
			}) - 1
			if index >= 0 {
				region := &(*slices)[index]
				if (pointer-region.pointer)%elementSize == 0 {
					offset := int((pointer - region.pointer) / elementSize)
					if offset <= region.capacity && cap(v) <= region.capacity-offset {
						if !region.populated {
							region.populated = true
							for j, item := range region.source {
								region.clone[j] = cloneTokenValueWithSeen(item, sequences, slices, byteSlices, objectSlices)
							}
						}
						return region.clone[offset : offset+len(v) : offset+cap(v)]
					}
				}
			}
		}
		clone := make([]any, len(v), cap(v))
		fullSource := full
		if pointer != 0 && slices != nil {
			*slices = append(*slices, anySliceCloneRegion{
				pointer: pointer, capacity: cap(v), clone: clone,
				source: fullSource, populated: true,
			})
		}
		fullClone := clone[:cap(clone)]
		for i := range fullSource {
			fullClone[i] = cloneTokenValueWithSeen(fullSource[i], sequences, slices, byteSlices, objectSlices)
		}
		return clone
	case []byte:
		if v == nil {
			return []byte(nil)
		}
		full := v[:cap(v)]
		pointer := reflect.ValueOf(full).Pointer()
		if pointer != 0 && byteSlices != nil {
			index := sort.Search(len(*byteSlices), func(i int) bool {
				return (*byteSlices)[i].pointer > pointer
			}) - 1
			if index >= 0 {
				region := &(*byteSlices)[index]
				offset := int(pointer - region.pointer)
				if offset <= region.capacity && cap(v) <= region.capacity-offset {
					return region.clone[offset : offset+len(v) : offset+cap(v)]
				}
			}
		}
		clone := make([]byte, len(v), cap(v))
		if pointer != 0 && byteSlices != nil {
			*byteSlices = append(*byteSlices, byteSliceCloneRegion{pointer: pointer, capacity: cap(v), clone: clone})
		}
		copy(clone[:cap(clone)], full)
		return clone
	default:
		return value
	}
}

// Parse parses all top-level objects and rejects unmatched or incomplete
// composite delimiters. Parsing is single-flight: the first call performs the
// parse, and concurrent or later calls receive the same cached Program pointer
// and error. Callers sharing a Parser must treat the returned Program as
// read-only. Resolver callbacks run at most once per Parse attempt; a resolver
// panic is converted to ResolverPanicError and cached like any other failure.
func (p *Parser) Parse() (*Program, error) {
	if p == nil {
		return nil, &SyntaxError{Message: "nil parser"}
	}
	p.once.Do(func() {
		p.result, p.err = p.parse()
	})
	return p.result, p.err
}

// parse performs the one-time traversal of the parser's immutable token snapshot.
func (p *Parser) parse() (*Program, error) {
	if p == nil {
		return nil, &SyntaxError{Message: "nil parser"}
	}
	if err := validateTokenStreamSourceOrder(p.tokens); err != nil {
		// Preflight validates the complete immutable token snapshot before
		// parsing begins. A rejected stream must not consume tokens or mutate
		// parser nesting state.
		return nil, err
	}
	// Only a configured Resolver creates caller-visible side effects. In that
	// case, run the complete grammar and payload traversal once without it.
	// This preserves normal parser error precedence and exact depth semantics,
	// while ensuring malformed later BOS/composites cannot follow an earlier
	// caller-controlled EncodedName callback.
	if p.resolver != nil {
		preflight := &Parser{tokens: p.tokens, maxDepth: p.maxDepth}
		if _, err := preflight.parseTokens(); err != nil {
			return nil, err
		}
	}
	return p.parseTokens()
}

// parseTokens traverses the already token-order-validated immutable snapshot.
// It is used once as a side-effect-free preflight and once for final AST
// materialization with the configured Resolver.
func (p *Parser) parseTokens() (*Program, error) {
	if p == nil {
		return nil, &SyntaxError{Message: "nil parser"}
	}
	program := &Program{}
	for p.pos < len(p.tokens)-1 {
		node, err := p.parseObject()
		if err != nil {
			return nil, err
		}
		program.Nodes = append(program.Nodes, node)
	}
	p.pos++
	return program, nil
}

func (p *Parser) parseObject() (Node, error) {
	if p == nil {
		return Node{}, &SyntaxError{Message: "nil parser"}
	}
	tok, ok := p.current()
	if !ok {
		return Node{}, &SyntaxError{Message: "unexpected end of token stream"}
	}
	if err := validateTokenSourceSpan(tok); err != nil {
		return Node{}, &SyntaxError{Position: tok.Start, Message: err.Error()}
	}
	if err := validateStructuralTokenPayload(tok); err != nil {
		return Node{}, &SyntaxError{Position: tok.Start, Message: err.Error()}
	}
	switch tok.Kind {
	case lexer.ArrayStart:
		return p.parseComposite(ArrayNode, lexer.ArrayEnd)
	case lexer.ProcedureStart:
		return p.parseComposite(ProcedureNode, lexer.ProcedureEnd)
	case lexer.DictionaryStart:
		return p.parseDictionary()
	case lexer.BinaryObjectSequence:
		if p.depth >= p.maxDepth {
			return Node{}, &SyntaxError{Position: tok.Start, Message: "maximum composite nesting depth exceeded"}
		}
		seq, ok := tok.Value.(*lexer.BinaryObjectSequenceData)
		if !ok || seq == nil || seq.TopLevelCount < 1 || seq.TopLevelCount > len(seq.Objects) {
			return Node{}, &SyntaxError{Position: tok.Start, Message: "invalid binary object sequence payload"}
		}
		if err := validateBinarySequenceMetadata(seq, tok.Start, tok.End); err != nil {
			return Node{}, &SyntaxError{Position: tok.Start, Message: err.Error()}
		}
		// Preflight only the declared top-level roots and the records they
		// reach. Unreferenced object-table tail records are not materialized
		// and must not make an otherwise valid sequence fail. One shared budget
		// covers all reachable roots so repeated references cannot amplify
		// traversal. The resolver is deliberately withheld until validation
		// has completed.
		preflightNodes := 0
		preflightPath := make(map[int]bool)
		for i := 0; i < seq.TopLevelCount; i++ {
			if _, err := binaryObjectNodeWithResolverBudget(seq, i, preflightPath, p.depth+2, tok.Start, tok.End, p.maxDepth, nil, &preflightNodes); err != nil {
				return Node{}, err
			}
		}
		node := Node{
			Kind:              ArrayNode,
			Token:             tok,
			Executable:        true,
			DeferredExecution: p.procedureDepth > 0,
		}
		path := make(map[int]bool)
		materializedNodes := 0
		for i := 0; i < seq.TopLevelCount; i++ {
			child, err := binaryObjectNodeWithResolverBudget(seq, i, path, p.depth+2, tok.Start, tok.End, p.maxDepth, p.resolver, &materializedNodes)
			if err != nil {
				return Node{}, err
			}
			node.Children = append(node.Children, child)
		}
		p.pos++
		return node, nil
	case lexer.HomogeneousNumberArray:
		if p.depth >= p.maxDepth {
			return Node{}, &SyntaxError{Position: tok.Start, Message: "maximum composite nesting depth exceeded"}
		}
		if err := validateHomogeneousNumberArrayPayload(tok); err != nil {
			return Node{}, &SyntaxError{Position: tok.Start, Message: err.Error()}
		}
		values := tok.Value.([]any)
		node := Node{Kind: ArrayNode, Token: tok, Children: make([]Node, 0, len(values))}
		for _, value := range values {
			kind := lexer.Integer
			if _, ok := value.(float64); ok {
				kind = lexer.Real
			}
			node.Children = append(node.Children, Node{Kind: AtomNode, Token: lexer.Token{Kind: kind, Text: fmt.Sprint(value), Value: value, Start: tok.Start, End: tok.End}})
		}
		p.pos++
		return node, nil
	case lexer.ArrayEnd, lexer.ProcedureEnd, lexer.DictionaryEnd:
		return Node{}, &SyntaxError{Position: tok.Start, Message: "unexpected closing delimiter " + tok.Kind.String()}
	case lexer.EOF:
		return Node{}, &SyntaxError{Position: tok.Start, Message: "unexpected EOF"}
	case lexer.Illegal:
		return Node{}, &SyntaxError{Position: tok.Start, Message: "illegal token"}
	case lexer.Integer, lexer.Real, lexer.Name, lexer.LiteralName, lexer.ImmediatelyEvaluatedName, lexer.String, lexer.Boolean, lexer.EncodedName, lexer.Null, lexer.Mark:
		// Validate externally supplied token payloads before any type assertion
		// or caller-controlled Resolver callback. Malformed EncodedName values
		// must be reported as SyntaxError rather than triggering a panic.
		if err := validateAtomPayload(tok); err != nil {
			return Node{}, &SyntaxError{Position: tok.Start, Message: err.Error()}
		}
		if tok.Kind == lexer.EncodedName && p.resolver != nil {
			encoded := tok.Value.(lexer.EncodedSystemName)
			name, found, resolveErr := resolveSystemName(p.resolver, encoded.Index)
			if resolveErr != nil {
				return Node{}, resolveErr
			}
			if found {
				tok.Value = name
				tok.Text = name
				if encoded.Literal {
					tok.Kind = lexer.LiteralName
				} else {
					tok.Kind = lexer.Name
				}
			}
		}
		p.pos++
		executable := tok.Kind == lexer.Name
		if tok.Kind == lexer.EncodedName {
			encoded := tok.Value.(lexer.EncodedSystemName)
			executable = !encoded.Literal
		}
		return Node{Kind: AtomNode, Token: tok, Executable: executable}, nil
	default:
		return Node{}, &SyntaxError{Position: tok.Start, Message: fmt.Sprintf("unknown token kind %d", tok.Kind)}
	}
}

func (p *Parser) parseComposite(kind NodeKind, closing lexer.Kind) (node Node, err error) {
	if p == nil {
		return Node{}, &SyntaxError{Message: "nil parser"}
	}
	open, ok := p.current()
	if !ok {
		return Node{}, &SyntaxError{Message: "unexpected end of token stream"}
	}
	if err := validateTokenSourceSpan(open); err != nil {
		return Node{}, &SyntaxError{Position: open.Start, Message: err.Error()}
	}
	if err := validateStructuralTokenPayload(open); err != nil {
		return Node{}, &SyntaxError{Position: open.Start, Message: err.Error()}
	}
	expectedOpen := lexer.ArrayStart
	expectedClosing := lexer.ArrayEnd
	if kind == ProcedureNode {
		expectedOpen = lexer.ProcedureStart
		expectedClosing = lexer.ProcedureEnd
	} else if kind != ArrayNode {
		return Node{}, &SyntaxError{Position: open.Start, Message: "invalid composite node kind"}
	}
	if closing != expectedClosing {
		return Node{}, &SyntaxError{Position: open.Start, Message: "invalid composite closing token " + closing.String()}
	}
	if open.Kind != expectedOpen {
		return Node{}, &SyntaxError{Position: open.Start, Message: "unexpected composite opening token " + open.Kind.String()}
	}
	if p.depth >= p.maxDepth {
		return Node{}, &SyntaxError{Position: open.Start, Message: "maximum composite nesting depth exceeded"}
	}
	startPos := p.pos
	p.depth++
	defer func() { p.depth-- }()
	if kind == ProcedureNode {
		p.procedureDepth++
		defer func() { p.procedureDepth-- }()
	}
	defer func() {
		if err != nil {
			p.pos = startPos
		}
	}()
	p.pos++
	node = Node{Kind: kind, Token: open, Executable: kind == ProcedureNode}
	for {
		tok, ok := p.current()
		if !ok {
			return Node{}, &SyntaxError{Position: p.endPosition(), Message: "unterminated composite; expected " + closing.String()}
		}
		if err := validateTokenSourceSpan(tok); err != nil {
			return Node{}, &SyntaxError{Position: tok.Start, Message: err.Error()}
		}
		if err := validateStructuralTokenPayload(tok); err != nil {
			return Node{}, &SyntaxError{Position: tok.Start, Message: err.Error()}
		}
		if tok.Kind == lexer.EOF {
			return Node{}, &SyntaxError{Position: p.endPosition(), Message: "unterminated composite; expected " + closing.String()}
		}
		if tok.Kind == closing {
			p.pos++
			return node, nil
		}
		if tok.Kind == lexer.DictionaryEnd || tok.Kind == lexer.ArrayEnd || tok.Kind == lexer.ProcedureEnd {
			return Node{}, &SyntaxError{Position: tok.Start, Message: "mismatched closing delimiter " + tok.Kind.String()}
		}
		child, err := p.parseObject()
		if err != nil {
			return Node{}, err
		}
		node.Children = append(node.Children, child)
	}
}

func (p *Parser) parseDictionary() (node Node, err error) {
	if p == nil {
		return Node{}, &SyntaxError{Message: "nil parser"}
	}
	open, ok := p.current()
	if !ok {
		return Node{}, &SyntaxError{Message: "unexpected end of token stream"}
	}
	if err := validateTokenSourceSpan(open); err != nil {
		return Node{}, &SyntaxError{Position: open.Start, Message: err.Error()}
	}
	if err := validateStructuralTokenPayload(open); err != nil {
		return Node{}, &SyntaxError{Position: open.Start, Message: err.Error()}
	}
	if open.Kind != lexer.DictionaryStart {
		return Node{}, &SyntaxError{Position: open.Start, Message: "unexpected dictionary opening token " + open.Kind.String()}
	}
	if p.depth >= p.maxDepth {
		return Node{}, &SyntaxError{Position: open.Start, Message: "maximum composite nesting depth exceeded"}
	}
	startPos := p.pos
	p.depth++
	defer func() { p.depth-- }()
	defer func() {
		if err != nil {
			p.pos = startPos
		}
	}()
	p.pos++
	node = Node{Kind: DictionaryNode, Token: open}
	for {
		tok, ok := p.current()
		if !ok {
			return Node{}, &SyntaxError{Position: p.endPosition(), Message: "unterminated dictionary; expected >>"}
		}
		if err := validateTokenSourceSpan(tok); err != nil {
			return Node{}, &SyntaxError{Position: tok.Start, Message: err.Error()}
		}
		if err := validateStructuralTokenPayload(tok); err != nil {
			return Node{}, &SyntaxError{Position: tok.Start, Message: err.Error()}
		}
		if tok.Kind == lexer.EOF {
			return Node{}, &SyntaxError{Position: p.endPosition(), Message: "unterminated dictionary; expected >>"}
		}
		if tok.Kind == lexer.DictionaryEnd {
			p.pos++
			// The delimiters construct a literal dictionary object. Preserve
			// operands structurally; pair and key validation belongs to execution.
			return node, nil
		}
		if tok.Kind == lexer.ArrayEnd || tok.Kind == lexer.ProcedureEnd {
			return Node{}, &SyntaxError{Position: tok.Start, Message: "mismatched closing delimiter " + tok.Kind.String()}
		}
		child, err := p.parseObject()
		if err != nil {
			return Node{}, err
		}
		node.Children = append(node.Children, child)
	}
}

func (p *Parser) current() (lexer.Token, bool) {
	if p == nil || p.pos < 0 || p.pos >= len(p.tokens) {
		return lexer.Token{}, false
	}
	return p.tokens[p.pos], true
}

// validateBinarySequenceMetadata checks envelope fields when callers provide
// them. Zero values remain accepted for compatibility with manually constructed
// BinaryObjectSequence values predating these metadata fields.
func validateBinarySequenceMetadata(seq *lexer.BinaryObjectSequenceData, start, end lexer.Position) error {
	if seq == nil {
		return fmt.Errorf("invalid binary object sequence payload")
	}
	if seq.TokenType != 0 && (seq.TokenType < 128 || seq.TokenType > 131) {
		return fmt.Errorf("invalid binary object sequence token type %d", seq.TokenType)
	}
	headerSize := seq.HeaderSize
	if headerSize == 0 {
		// Preserve compatibility with callers that manually construct legacy
		// sequence values without recording the source header form.
		headerSize = 4
		if seq.TopLevelCount > 255 {
			headerSize = 8
		}
	} else if headerSize != 4 && headerSize != 8 {
		return fmt.Errorf("invalid binary object sequence header size %d", headerSize)
	}
	if headerSize == 4 && seq.TopLevelCount > 255 {
		return fmt.Errorf("binary object sequence top-level count %d exceeds the 4-byte header limit 255", seq.TopLevelCount)
	}
	if headerSize == 8 && seq.TopLevelCount > 65535 {
		return fmt.Errorf("binary object sequence top-level count %d exceeds the 8-byte header limit 65535", seq.TopLevelCount)
	}
	if seq.TotalSize != 0 {
		if seq.TotalSize < headerSize || len(seq.Objects) > (seq.TotalSize-headerSize)/8 {
			return fmt.Errorf("binary object sequence total size %d cannot contain %d object records and its %d-byte header", seq.TotalSize, len(seq.Objects), headerSize)
		}
	}
	if seq.TotalSize != 0 && (start != (lexer.Position{}) || end != (lexer.Position{})) {
		if start.Offset < 0 || end.Offset < start.Offset || uint64(end.Offset-start.Offset) != uint64(seq.TotalSize) {
			return fmt.Errorf("binary object sequence source span does not match declared total size %d", seq.TotalSize)
		}
	}
	return nil
}

// binaryObjectNode materializes one object record while retaining the flat
// sequence in the root token. A recursive array reference is kept as a
// reference-bearing leaf to avoid infinite AST expansion.
// maxBinaryMaterializedNodes bounds the AST expansion of one BOS sequence.
// Shared references are expanded into independent Node values, so a compact
// DAG can otherwise produce exponentially many nodes even at shallow depth.
const maxBinaryMaterializedNodes = 1 << 20

func binaryObjectNode(seq *lexer.BinaryObjectSequenceData, index int, path map[int]bool, depth int, start, end lexer.Position, maxDepth int) (Node, error) {
	return binaryObjectNodeWithResolver(seq, index, path, depth, start, end, maxDepth, nil)
}

func binaryObjectNodeWithResolver(seq *lexer.BinaryObjectSequenceData, index int, path map[int]bool, depth int, start, end lexer.Position, maxDepth int, resolver lexer.SystemNameResolver) (Node, error) {
	nodes := 0
	return binaryObjectNodeWithResolverBudget(seq, index, path, depth, start, end, maxDepth, resolver, &nodes)
}

func binaryObjectNodeWithResolverBudget(seq *lexer.BinaryObjectSequenceData, index int, path map[int]bool, depth int, start, end lexer.Position, maxDepth int, resolver lexer.SystemNameResolver, nodes *int) (Node, error) {
	return binaryObjectNodeWithResolverBudgetDepth(seq, index, path, depth, start, end, maxDepth, resolver, nodes, false)
}

// binaryObjectNodeWithResolverBudgetDepth treats each root expansion as a
// transaction: failed materialization returns the caller's node budget to its
// entry value, just as the traversal-path marks are restored by the recursion.
func binaryObjectNodeWithResolverBudgetDepth(seq *lexer.BinaryObjectSequenceData, index int, path map[int]bool, depth int, start, end lexer.Position, maxDepth int, resolver lexer.SystemNameResolver, nodes *int, depthOverflow bool) (Node, error) {
	if nodes == nil {
		return binaryObjectNodeWithResolverBudgetDepthImpl(seq, index, path, depth, start, end, maxDepth, resolver, nodes, depthOverflow)
	}
	initialNodes := *nodes
	node, err := binaryObjectNodeWithResolverBudgetDepthImpl(seq, index, path, depth, start, end, maxDepth, resolver, nodes, depthOverflow)
	if err != nil {
		*nodes = initialNodes
	}
	return node, err
}

func binaryObjectNodeWithResolverBudgetDepthImpl(seq *lexer.BinaryObjectSequenceData, index int, path map[int]bool, depth int, start, end lexer.Position, maxDepth int, resolver lexer.SystemNameResolver, nodes *int, depthOverflow bool) (Node, error) {
	syntaxError := func(message string) error {
		return &SyntaxError{Position: start, Message: message}
	}
	if seq == nil {
		return Node{}, syntaxError("invalid binary object sequence payload")
	}
	if path == nil {
		path = make(map[int]bool)
	}
	if index < 0 || index >= len(seq.Objects) {
		return Node{}, syntaxError("binary object reference is outside sequence")
	}
	if nodes == nil {
		return Node{}, syntaxError("invalid binary object materialization budget")
	}
	if *nodes >= maxBinaryMaterializedNodes {
		return Node{}, syntaxError("binary object materialization node limit exceeded")
	}
	(*nodes)++
	obj := seq.Objects[index]
	kind := lexer.Null
	var arrayReference lexer.BinaryArrayReference
	switch obj.Type {
	case 0, 10:
		if obj.Length != 0 {
			return Node{}, syntaxError(fmt.Sprintf("binary object type %d has invalid length metadata", obj.Type))
		}
		if obj.Value != nil {
			return Node{}, syntaxError(fmt.Sprintf("binary object type %d has invalid payload", obj.Type))
		}
	case 1:
		if obj.Length != 0 {
			return Node{}, syntaxError("binary integer object has invalid length metadata")
		}
		if _, ok := obj.Value.(int64); !ok {
			return Node{}, syntaxError("binary integer object has invalid payload")
		}
	case 2:
		if obj.Length > 31 {
			return Node{}, syntaxError("binary real object has invalid fixed-point scale metadata")
		}
		real, ok := obj.Value.(float64)
		if !ok {
			return Node{}, syntaxError("binary real object has invalid payload")
		}
		if !isFiniteReal(real) {
			return Node{}, syntaxError("binary real object has non-finite payload")
		}
	case 3, 6:
		switch value := obj.Value.(type) {
		case string:
			// A 0xffff length is the BOS system-name-table sentinel. When
			// the parser has a resolver, it replaces the encoded reference
			// with its canonical name while preserving that sentinel.
			if obj.Length != 0 && obj.Length != ^uint16(0) && uint64(len(value)) != uint64(obj.Length) {
				return Node{}, syntaxError(fmt.Sprintf("binary name object type %d has inconsistent length metadata", obj.Type))
			}
		case lexer.EncodedSystemName:
			if obj.Length != 0 && obj.Length != ^uint16(0) {
				return Node{}, syntaxError(fmt.Sprintf("binary name object type %d has invalid system-name metadata", obj.Type))
			}
		default:
			return Node{}, syntaxError(fmt.Sprintf("binary name object type %d has invalid payload", obj.Type))
		}
	case 4:
		if obj.Length != 0 {
			return Node{}, syntaxError("binary boolean object has invalid length metadata")
		}
		if _, ok := obj.Value.(bool); !ok {
			return Node{}, syntaxError("binary boolean object has invalid payload")
		}
	case 5:
		value, ok := obj.Value.(string)
		if !ok {
			return Node{}, syntaxError("binary string object has invalid payload")
		}
		if obj.Length != 0 && uint64(len(value)) != uint64(obj.Length) {
			return Node{}, syntaxError("binary string object has inconsistent length metadata")
		}
	case 9:
		ref, ok := obj.Value.(lexer.BinaryArrayReference)
		if !ok {
			return Node{}, syntaxError("invalid binary array reference")
		}
		// Reject impossible ranges before comparing the optional uint16
		// metadata. A negative payload length is malformed regardless of
		// whether the metadata also happens to disagree.
		if ref.Offset < 0 || ref.Length < 0 {
			return Node{}, syntaxError("binary array reference has negative offset or length")
		}
		if obj.Length != 0 && int(obj.Length) != ref.Length {
			return Node{}, syntaxError("binary array reference length metadata does not match payload")
		}
		arrayReference = ref
	}
	if encoded, ok := obj.Value.(lexer.EncodedSystemName); ok {
		if obj.Type == 3 {
			// The encoded name's literal bit is authoritative even after a
			// resolver replaces its payload with the canonical string.
			obj.Executable = !encoded.Literal
		}
		if resolver != nil && (obj.Type == 3 || obj.Type == 6) {
			// Do not expose malformed BOS records to caller-controlled resolver
			// callbacks: the metadata/payload validation above must succeed first.
			name, found, resolveErr := resolveSystemName(resolver, encoded.Index)
			if resolveErr != nil {
				return Node{}, resolveErr
			}
			if found {
				obj.Value = name
			}
		}
	}
	switch obj.Type {
	case 0:
		kind = lexer.Null
	case 1:
		kind = lexer.Integer
	case 2:
		kind = lexer.Real
	case 3:
		if _, ok := obj.Value.(lexer.EncodedSystemName); ok {
			kind = lexer.EncodedName
		} else if obj.Executable {
			kind = lexer.Name
		} else {
			kind = lexer.LiteralName
		}
	case 4:
		kind = lexer.Boolean
	case 5:
		kind = lexer.String
	case 6:
		kind = lexer.ImmediatelyEvaluatedName
	case 9:
		kind = lexer.ArrayStart
	case 10:
		kind = lexer.Mark
	default:
		return Node{}, syntaxError(fmt.Sprintf("unsupported binary object type %d", obj.Type))
	}
	token := lexer.Token{Kind: kind, Text: fmt.Sprint(obj.Value), Value: obj.Value, Start: start, End: end}
	if kind == lexer.ArrayStart {
		node := Node{Kind: ArrayNode, Token: token, Executable: obj.Executable}
		// Type 9 payloads were validated and captured above.
		ref := arrayReference
		// Negative components were rejected before metadata comparison above.
		// Keep the remaining range check subtraction-based to avoid overflow.
		if ref.Offset > len(seq.Objects) || ref.Length > len(seq.Objects)-ref.Offset {
			return Node{}, syntaxError("binary array reference is outside sequence")
		}
		// Enforce the composite-depth limit before terminating a cycle.
		// A cycle-closing reference is still an array node in the materialized
		// tree and must not provide a way to bypass maxDepth.
		if depthOverflow || depth > maxDepth {
			return Node{}, syntaxError("binary object nesting depth exceeded")
		}
		if path[index] {
			return node, nil
		}
		previousMark, hadPreviousMark := path[index]
		path[index] = true
		defer func() {
			if hadPreviousMark {
				path[index] = previousMark
			} else {
				delete(path, index)
			}
		}()
		for i := 0; i < ref.Length; i++ {
			nextDepth := depth
			nextDepthOverflow := depthOverflow
			if !nextDepthOverflow {
				if depth == math.MaxInt {
					nextDepthOverflow = true
				} else {
					nextDepth++
				}
			}
			child, err := binaryObjectNodeWithResolverBudgetDepth(seq, ref.Offset+i, path, nextDepth, start, end, maxDepth, resolver, nodes, nextDepthOverflow)
			if err != nil {
				return Node{}, err
			}
			node.Children = append(node.Children, child)
		}
		return node, nil
	}
	executable := obj.Executable && (obj.Type == 3 || obj.Type == 5)
	// Encoded system names carry their own literal/executable bit when
	// their name-table references remain unresolved.
	if encoded, ok := obj.Value.(lexer.EncodedSystemName); ok && obj.Type == 3 {
		// Only ordinary name objects carry the encoded literal/executable
		// attribute. Type 6 is an immediately evaluated name: its own
		// attribute is ignored by PLRM §3.14.3.
		executable = !encoded.Literal
	}
	return Node{Kind: AtomNode, Token: token, Executable: executable}, nil
}

// validateTokenKind rejects values outside the lexer's declared token-kind range.
// Illegal is a declared token kind and is reported later as a normal syntax error.
func validateTokenKind(tok lexer.Token) error {
	if tok.Kind > lexer.Mark {
		return fmt.Errorf("unknown token kind %d", tok.Kind)
	}
	return nil
}

// validateTokenStreamSourceOrder rejects overlapping or backward source
// intervals before parsing can publish nodes or invoke a system-name resolver.
// All-zero Position values represent synthetic tokens without source metadata.
// validateTokenStreamSourceOrder validates all supplied spans before any AST or
// Resolver side effects can occur.
func validateTokenStreamSourceOrder(tokens []lexer.Token) error {
	eofIndex := -1
	for i, tok := range tokens {
		if tok.Kind == lexer.EOF {
			eofIndex = i
			break
		}
	}
	if eofIndex >= 0 && eofIndex != len(tokens)-1 {
		return &SyntaxError{Position: normalizeDiagnosticPosition(tokens[eofIndex].Start), Message: "tokens found after EOF"}
	}
	if eofIndex < 0 {
		position := lexer.Position{}
		if len(tokens) > 0 {
			position = tokens[len(tokens)-1].End
		}
		return &SyntaxError{Position: normalizeDiagnosticPosition(position), Message: "token stream is missing EOF"}
	}
	var previousEnd lexer.Position
	hasPrevious := false
	for _, tok := range tokens {
		if err := validateTokenKind(tok); err != nil {
			return &SyntaxError{Position: normalizeDiagnosticPosition(tok.Start), Message: err.Error()}
		}
		if err := validateTokenSourceSpan(tok); err != nil {
			return &SyntaxError{Position: normalizeDiagnosticPosition(tok.Start), Message: err.Error()}
		}
		if err := validatePositionCoordinates(tok.Start); err != nil {
			return &SyntaxError{Position: normalizeDiagnosticPosition(tok.Start), Message: err.Error()}
		}
		if err := validatePositionCoordinates(tok.End); err != nil {
			return &SyntaxError{Position: normalizeDiagnosticPosition(tok.End), Message: err.Error()}
		}
		if tok.Kind == lexer.EOF && tok.Start != tok.End {
			return &SyntaxError{Position: normalizeDiagnosticPosition(tok.Start), Message: "EOF token must have zero-width span"}
		}
		if err := validateStructuralTokenPayload(tok); err != nil {
			return &SyntaxError{Position: normalizeDiagnosticPosition(tok.Start), Message: err.Error()}
		}
		// Validate every self-contained token payload before parseTokens can
		// consume an earlier valid token. This keeps malformed external token
		// streams transactional while avoiding resolver callback side effects.
		if err := validateAtomPayload(tok); err != nil {
			return &SyntaxError{Position: normalizeDiagnosticPosition(tok.Start), Message: err.Error()}
		}
		if err := validateHomogeneousNumberArrayPayload(tok); err != nil {
			return &SyntaxError{Position: normalizeDiagnosticPosition(tok.Start), Message: err.Error()}
		}
		positioned := tok.Start != (lexer.Position{}) || tok.End != (lexer.Position{})
		if !positioned {
			continue
		}
		if hasPrevious && tok.Start.Offset < previousEnd.Offset {
			return &SyntaxError{
				Position: normalizeDiagnosticPosition(tok.Start),
				Message:  fmt.Sprintf("overlapping or out-of-order token source span: previous end offset %d, current start offset %d", previousEnd.Offset, tok.Start.Offset),
			}
		}
		if hasSourceCoordinates(tok.Start) && hasSourceCoordinates(tok.End) &&
			positionPrecedes(tok.End, tok.Start) {
			return &SyntaxError{
				Position: normalizeDiagnosticPosition(tok.End),
				Message: fmt.Sprintf("token source coordinates move backward: start %d:%d, end %d:%d",
					tok.Start.Line, tok.Start.Column, tok.End.Line, tok.End.Column),
			}
		}
		if hasPrevious && hasSourceCoordinates(previousEnd) && hasSourceCoordinates(tok.Start) &&
			positionPrecedes(tok.Start, previousEnd) {
			return &SyntaxError{
				Position: normalizeDiagnosticPosition(tok.Start),
				Message: fmt.Sprintf("token source coordinates move backward: previous end %d:%d, current start %d:%d",
					previousEnd.Line, previousEnd.Column, tok.Start.Line, tok.Start.Column),
			}
		}
		if hasSourceCoordinates(tok.Start) && hasSourceCoordinates(tok.End) {
			if err := validateOffsetCoordinateDelta(tok.Start, tok.End, false); err != nil {
				return &SyntaxError{Position: normalizeDiagnosticPosition(tok.End), Message: err.Error()}
			}
		}
		if hasPrevious && hasSourceCoordinates(previousEnd) && hasSourceCoordinates(tok.Start) {
			if err := validateOffsetCoordinateDelta(previousEnd, tok.Start, true); err != nil {
				return &SyntaxError{Position: normalizeDiagnosticPosition(tok.Start), Message: err.Error()}
			}
		}
		previousEnd = tok.End
		hasPrevious = true
	}
	return nil
}

// normalizeDiagnosticPosition prevents malformed negative offsets from
// leaking into public syntax-error locations. It does not modify token data.
func normalizeDiagnosticPosition(position lexer.Position) lexer.Position {
	if position.Offset < 0 {
		position.Offset = 0
	}
	return position
}

// validatePositionCoordinates accepts either unspecified (0, 0) metadata or
// complete one-based line/column coordinates.
func validatePositionCoordinates(position lexer.Position) error {
	if position.Line == 0 && position.Column == 0 {
		return nil
	}
	if position.Line < 1 || position.Column < 1 {
		return fmt.Errorf("invalid token source coordinates: line %d, column %d", position.Line, position.Column)
	}
	return nil
}

// validateOffsetCoordinateDelta checks the coordinate delta rules used by
// Lexer.advance: columns advance per byte, while CRLF consumes two bytes for
// one line transition. Exact newline spelling is unavailable to the Parser.
func validateOffsetCoordinateDelta(start, end lexer.Position, allowCRLFBoundary bool) error {
	offsetDelta := end.Offset - start.Offset
	lineDelta := end.Line - start.Line
	if lineDelta == 0 {
		columnDelta := end.Column - start.Column
		if offsetDelta != columnDelta {
			// A CRLF pair may straddle an opaque binary payload boundary:
			// the preceding token ends after CR, while the next token starts
			// after LF. In that one boundary-only case the byte offset advances
			// once while the already-reset line/column coordinates do not move.
			if allowCRLFBoundary && offsetDelta == 1 && columnDelta == 0 {
				return nil
			}
			return fmt.Errorf("inconsistent token source coordinates: byte offset delta %d does not match same-line column delta %d", offsetDelta, columnDelta)
		}
		return nil
	}
	if offsetDelta < lineDelta {
		return fmt.Errorf("inconsistent token source coordinates: byte offset delta %d is smaller than line delta %d", offsetDelta, lineDelta)
	}
	return nil
}

func hasSourceCoordinates(position lexer.Position) bool {
	return position.Line > 0 && position.Column > 0
}

func positionPrecedes(left, right lexer.Position) bool {
	return left.Line < right.Line || (left.Line == right.Line && left.Column < right.Column)
}

// validateTokenSourceSpan rejects negative byte offsets and reversed source spans.
// Zero-valued synthetic positions remain valid for externally constructed tokens.
func validateTokenSourceSpan(tok lexer.Token) error {
	if tok.Start.Offset < 0 || tok.End.Offset < 0 || tok.End.Offset < tok.Start.Offset {
		return fmt.Errorf("invalid token source span: start offset %d, end offset %d", tok.Start.Offset, tok.End.Offset)
	}
	return nil
}

// validateStructuralTokenPayload enforces the nil payload representation emitted
// by the lexer for EOF and composite delimiters.
func validateStructuralTokenPayload(tok lexer.Token) error {
	switch tok.Kind {
	case lexer.EOF, lexer.ArrayStart, lexer.ArrayEnd,
		lexer.ProcedureStart, lexer.ProcedureEnd,
		lexer.DictionaryStart, lexer.DictionaryEnd:
		if tok.Value != nil {
			return fmt.Errorf("invalid %s token payload: %T", tok.Kind, tok.Value)
		}
	}
	return nil
}

// validateAtomPayload enforces the value representation emitted by the lexer.
// Rejecting malformed externally supplied tokens prevents downstream consumers
// from receiving an atom whose Kind and Value disagree.
// isFiniteReal reports whether a float64 can represent a PostScript real value.
func isFiniteReal(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}

// validateHomogeneousNumberArrayPayload checks the complete primitive payload
// before parsing can invoke resolver callbacks for earlier tokens.
func validateHomogeneousNumberArrayPayload(tok lexer.Token) error {
	if tok.Kind != lexer.HomogeneousNumberArray {
		return nil
	}
	values, ok := tok.Value.([]any)
	if !ok {
		return fmt.Errorf("invalid homogeneous number array payload")
	}
	for _, value := range values {
		switch number := value.(type) {
		case int64:
		case float64:
			if !isFiniteReal(number) {
				return fmt.Errorf("invalid homogeneous number array element: non-finite real")
			}
		default:
			return fmt.Errorf("invalid homogeneous number array element")
		}
	}
	return nil
}

func validateAtomPayload(tok lexer.Token) error {
	switch tok.Kind {
	case lexer.Integer:
		if _, ok := tok.Value.(int64); !ok {
			return fmt.Errorf("invalid integer token payload: %T", tok.Value)
		}
	case lexer.Real:
		real, ok := tok.Value.(float64)
		if !ok {
			return fmt.Errorf("invalid real token payload: %T", tok.Value)
		}
		if !isFiniteReal(real) {
			return fmt.Errorf("invalid real token payload: non-finite float64")
		}
	case lexer.Name, lexer.LiteralName, lexer.ImmediatelyEvaluatedName, lexer.String:
		if _, ok := tok.Value.(string); !ok {
			return fmt.Errorf("invalid %s token payload: %T", tok.Kind, tok.Value)
		}
	case lexer.Boolean:
		if _, ok := tok.Value.(bool); !ok {
			return fmt.Errorf("invalid boolean token payload: %T", tok.Value)
		}
	case lexer.EncodedName:
		if _, ok := tok.Value.(lexer.EncodedSystemName); !ok {
			return fmt.Errorf("invalid encoded system-name payload: %T", tok.Value)
		}
	case lexer.Null, lexer.Mark:
		if tok.Value != nil {
			return fmt.Errorf("invalid %s token payload: %T", tok.Kind, tok.Value)
		}
	}
	return nil
}

// endPosition returns the next token's start or, for a truncated token
// stream, the end of the last available token.
func (p *Parser) endPosition() lexer.Position {
	if p == nil {
		return lexer.Position{}
	}
	if tok, ok := p.current(); ok {
		return tok.Start
	}
	if len(p.tokens) > 0 {
		return p.tokens[len(p.tokens)-1].End
	}
	return lexer.Position{}
}
