// Package object defines the PostScript object model used by later
// interpreter and virtual-machine layers. It is deliberately independent of
// execution: conversion preserves source structure and attributes only.
package object

import (
	"fmt"

	"github.com/jilieryuyi/go-PostScript/lexer"
	"github.com/jilieryuyi/go-PostScript/parser"
)

// Kind identifies a PostScript object representation.
type Kind uint8

const (
	InvalidKind Kind = iota
	NullKind
	IntegerKind
	RealKind
	BooleanKind
	StringKind
	NameKind
	LiteralNameKind
	ImmediateNameKind
	EncodedNameKind
	MarkKind
	ArrayKind
	ProcedureKind
	DictionaryKind
	OperatorKind
)

func (k Kind) String() string {
	switch k {
	case NullKind:
		return "null"
	case IntegerKind:
		return "integer"
	case RealKind:
		return "real"
	case BooleanKind:
		return "boolean"
	case StringKind:
		return "string"
	case NameKind:
		return "name"
	case LiteralNameKind:
		return "literal-name"
	case ImmediateNameKind:
		return "immediately-evaluated-name"
	case EncodedNameKind:
		return "encoded-name"
	case MarkKind:
		return "mark"
	case ArrayKind:
		return "array"
	case ProcedureKind:
		return "procedure"
	case DictionaryKind:
		return "dictionary"
	case OperatorKind:
		return "operator"
	default:
		return "invalid"
	}
}

// Object is a parsed PostScript object. Value contains the typed scalar
// payload for atomic objects; Children contains ordered elements for arrays,
// procedures, and dictionaries. Dictionary children remain an ordered
// operand sequence: key/value validation and dictionary construction belong
// to interpreter execution semantics.
type Object struct {
	Kind       Kind
	Value      any
	Executable bool
	// Identity is a stable token for composite objects whose representation is
	// otherwise an inline child slice (notably procedures, including empty ones).
	// Copying an Object preserves this token.
	Identity *Identity
	Children []Object
	Start    lexer.Position
	End      lexer.Position
}

// Identity distinguishes composite objects that do not have a pointer-backed
// runtime payload. It is intentionally opaque; object copies share the token.
type Identity struct{ marker byte }

// Program is the ordered sequence of top-level PostScript objects.
type Program struct {
	Objects []Object
}

// Convert builds an object-model program from a parser program. The conversion
// is structural and does not execute names, procedures, or dictionary pairs.
const maxConversionDepth = 256

func Convert(source *parser.Program) (*Program, error) {
	if source == nil {
		return nil, fmt.Errorf("object: nil parser program")
	}
	result := &Program{Objects: make([]Object, 0, len(source.Nodes))}
	context := &conversionContext{binaryArrays: make(map[binaryArrayIdentity]*Array)}
	for i, node := range source.Nodes {
		converted, err := convertNode(node, 0, context)
		if err != nil {
			return nil, fmt.Errorf("object: top-level node %d: %w", i, err)
		}
		result.Objects = append(result.Objects, converted)
	}
	return result, nil
}

type binaryArrayIdentity struct {
	sequence *lexer.BinaryObjectSequenceData
	offset   int
	length   int
}

type conversionContext struct {
	binaryArrays map[binaryArrayIdentity]*Array
}

func convertNode(node parser.Node, depth int, context *conversionContext) (Object, error) {
	if depth > maxConversionDepth {
		return Object{}, fmt.Errorf("maximum object conversion depth %d exceeded", maxConversionDepth)
	}
	if context == nil {
		context = &conversionContext{binaryArrays: make(map[binaryArrayIdentity]*Array)}
	}
	if context.binaryArrays == nil {
		context.binaryArrays = make(map[binaryArrayIdentity]*Array)
	}
	sequence := (*lexer.BinaryObjectSequenceData)(nil)
	if node.Token.Kind == lexer.BinaryObjectSequence {
		sequence, _ = node.Token.Value.(*lexer.BinaryObjectSequenceData)
	}
	result := Object{
		Executable: node.Executable,
		Start:      node.Token.Start,
		End:        node.Token.End,
	}
	if node.Kind == parser.ProcedureNode {
		result.Identity = &Identity{}
	}
	switch node.Kind {
	case parser.ArrayNode:
		if node.Token.Kind != lexer.ArrayStart && node.Token.Kind != lexer.BinaryObjectSequence && node.Token.Kind != lexer.HomogeneousNumberArray {
			return Object{}, fmt.Errorf("array node has incompatible token kind %s", node.Token.Kind)
		}
		result.Kind = ArrayKind
		if node.Token.Kind == lexer.ArrayStart && sequence != nil {
			if reference, ok := node.Token.Value.(lexer.BinaryArrayReference); ok {
				if reference.Offset < 0 || reference.Length < 0 || reference.Length != len(node.Children) {
					return Object{}, fmt.Errorf("binary array reference has inconsistent range metadata")
				}
				key := binaryArrayIdentity{sequence: sequence, offset: reference.Offset, length: reference.Length}
				if existing, found := context.binaryArrays[key]; found {
					result.Value = existing
					return result, nil
				}
				array, err := NewArray(reference.Length)
				if err != nil {
					return Object{}, err
				}
				// Publish the placeholder before converting children so recursive
				// BOS references close onto the same runtime array identity.
				context.binaryArrays[key] = array
				children := make([]Object, 0, len(node.Children))
				for i, child := range node.Children {
					converted, err := convertNode(child, depth+1, context)
					if err != nil {
						return Object{}, fmt.Errorf("array child %d: %w", i, err)
					}
					children = append(children, converted)
				}
				if err := array.PutRange(0, children); err != nil {
					return Object{}, err
				}
				return resultWithArray(result, array), nil
			}
		}
		if node.Token.Kind == lexer.BinaryObjectSequence {
			// Descendants of this root share the sequence-scoped identity map.
			// The sequence is passed explicitly below rather than stored globally.
		}
	case parser.ProcedureNode:
		if node.Token.Kind != lexer.ProcedureStart {
			return Object{}, fmt.Errorf("procedure node has incompatible token kind %s", node.Token.Kind)
		}
		result.Kind = ProcedureKind
	case parser.DictionaryNode:
		if node.Token.Kind != lexer.DictionaryStart {
			return Object{}, fmt.Errorf("dictionary node has incompatible token kind %s", node.Token.Kind)
		}
		result.Kind = DictionaryKind
	case parser.AtomNode:
		kind, err := atomKind(node.Token)
		if err != nil {
			return Object{}, err
		}
		result.Kind = kind
		result.Value = node.Token.Value
		return result, nil
	default:
		return Object{}, fmt.Errorf("unknown parser node kind %d", node.Kind)
	}

	result.Children = make([]Object, 0, len(node.Children))
	for i, child := range node.Children {
		converted, err := convertNodeWithSequence(child, depth+1, context, sequence)
		if err != nil {
			return Object{}, fmt.Errorf("%s child %d: %w", result.Kind, i, err)
		}
		result.Children = append(result.Children, converted)
	}
	return result, nil
}

func convertNodeWithSequence(node parser.Node, depth int, context *conversionContext, sequence *lexer.BinaryObjectSequenceData) (Object, error) {
	if node.Token.Kind == lexer.BinaryObjectSequence {
		if current, ok := node.Token.Value.(*lexer.BinaryObjectSequenceData); ok {
			sequence = current
		}
	}
	if node.Kind == parser.ArrayNode && node.Token.Kind == lexer.ArrayStart && sequence != nil {
		if reference, ok := node.Token.Value.(lexer.BinaryArrayReference); ok {
			if reference.Offset < 0 || reference.Length < 0 || reference.Length != len(node.Children) {
				return Object{}, fmt.Errorf("binary array reference has inconsistent range metadata")
			}
			if context == nil {
				context = &conversionContext{binaryArrays: make(map[binaryArrayIdentity]*Array)}
			}
			if context.binaryArrays == nil {
				context.binaryArrays = make(map[binaryArrayIdentity]*Array)
			}
			key := binaryArrayIdentity{sequence: sequence, offset: reference.Offset, length: reference.Length}
			if existing, found := context.binaryArrays[key]; found {
				return Object{Kind: ArrayKind, Value: existing, Executable: node.Executable, Start: node.Token.Start, End: node.Token.End}, nil
			}
			array, err := NewArray(reference.Length)
			if err != nil {
				return Object{}, err
			}
			context.binaryArrays[key] = array
			children := make([]Object, 0, len(node.Children))
			for i, child := range node.Children {
				converted, err := convertNodeWithSequence(child, depth+1, context, sequence)
				if err != nil {
					return Object{}, fmt.Errorf("array child %d: %w", i, err)
				}
				children = append(children, converted)
			}
			if err := array.PutRange(0, children); err != nil {
				return Object{}, err
			}
			return Object{Kind: ArrayKind, Value: array, Executable: node.Executable, Start: node.Token.Start, End: node.Token.End}, nil
		}
	}
	return convertNode(node, depth, context)
}

func atomKind(token lexer.Token) (Kind, error) {
	switch token.Kind {
	case lexer.Null:
		if token.Value != nil {
			return InvalidKind, fmt.Errorf("null token has payload %T", token.Value)
		}
		return NullKind, nil
	case lexer.Integer:
		if _, ok := token.Value.(int64); !ok {
			return InvalidKind, fmt.Errorf("integer token has payload %T", token.Value)
		}
		return IntegerKind, nil
	case lexer.Real:
		if _, ok := token.Value.(float64); !ok {
			return InvalidKind, fmt.Errorf("real token has payload %T", token.Value)
		}
		return RealKind, nil
	case lexer.Boolean:
		if _, ok := token.Value.(bool); !ok {
			return InvalidKind, fmt.Errorf("boolean token has payload %T", token.Value)
		}
		return BooleanKind, nil
	case lexer.String:
		if _, ok := token.Value.(string); !ok {
			return InvalidKind, fmt.Errorf("string token has payload %T", token.Value)
		}
		return StringKind, nil
	case lexer.Name:
		if _, ok := token.Value.(string); !ok {
			return InvalidKind, fmt.Errorf("name token has payload %T", token.Value)
		}
		return NameKind, nil
	case lexer.LiteralName:
		if _, ok := token.Value.(string); !ok {
			return InvalidKind, fmt.Errorf("literal-name token has payload %T", token.Value)
		}
		return LiteralNameKind, nil
	case lexer.ImmediatelyEvaluatedName:
		if _, ok := token.Value.(string); !ok {
			return InvalidKind, fmt.Errorf("immediately-evaluated-name token has payload %T", token.Value)
		}
		return ImmediateNameKind, nil
	case lexer.EncodedName:
		if _, ok := token.Value.(lexer.EncodedSystemName); !ok {
			return InvalidKind, fmt.Errorf("encoded-name token has payload %T", token.Value)
		}
		return EncodedNameKind, nil
	case lexer.Mark:
		if token.Value != nil {
			return InvalidKind, fmt.Errorf("mark token has payload %T", token.Value)
		}
		return MarkKind, nil
	default:
		return InvalidKind, fmt.Errorf("token kind %s cannot represent an atomic object", token.Kind)
	}
}
