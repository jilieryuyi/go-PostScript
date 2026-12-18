// Package lexer implements the PostScript lexical scanner.
package lexer

import (
	"bytes"
	"encoding/ascii85"
	"fmt"
	"strconv"
	"strings"
)

// Kind identifies a lexical token.
type Kind uint8

const (
	Illegal Kind = iota
	EOF
	Integer
	Real
	Name
	LiteralName
	String
	ArrayStart
	ArrayEnd
	ProcedureStart
	ProcedureEnd
	DictionaryStart
	DictionaryEnd
	ImmediatelyEvaluatedName
	Boolean
	HomogeneousNumberArray
	EncodedName
	BinaryObjectSequence
	Null
	Mark
)

func (k Kind) String() string {
	switch k {
	case EOF: return "EOF"
	case Integer: return "Integer"
	case Real: return "Real"
	case Name: return "Name"
	case LiteralName: return "LiteralName"
	case String: return "String"
	case ArrayStart: return "["
	case ArrayEnd: return "]"
	case ProcedureStart: return "{"
	case ProcedureEnd: return "}"
	case DictionaryStart: return "<<"
	case DictionaryEnd: return ">>"
	case ImmediatelyEvaluatedName: return "ImmediatelyEvaluatedName"
	case Boolean: return "Boolean"
	case HomogeneousNumberArray: return "HomogeneousNumberArray"
	case EncodedName: return "EncodedName"
	case BinaryObjectSequence: return "BinaryObjectSequence"
	case Null: return "Null"
	case Mark: return "Mark"
	default: return "Illegal"
	}
}

// Position is a one-based source location with a zero-based byte offset.
type Position struct {
	Offset int
	Line   int
	Column int
}

// Token is a lexical unit. Value contains decoded string data or parsed numbers;
// Text always contains the original source spelling.
type Token struct {
	Kind  Kind
	Text  string
	Value any
	Start Position
	End   Position
}

// LexError describes a malformed lexical construct.
type LexError struct {
	Position Position
	Message  string
}

func (e *LexError) Error() string {
	return fmt.Sprintf("lexer: %s at %d:%d", e.Message, e.Position.Line, e.Position.Column)
}

// Lexer scans a PostScript source byte slice.
// SystemNameResolver maps a PLRM system-name index to its canonical name.
// Callers may use PLRMSystemNameTable for the standard Appendix F mapping, or
// supply an interpreter-specific resolver when its name environment differs.
type SystemNameResolver interface {
	ResolveSystemName(index uint32) (name string, ok bool)
}

// SystemNameResolverFunc adapts a function to SystemNameResolver.
type SystemNameResolverFunc func(index uint32) (name string, ok bool)

func (f SystemNameResolverFunc) ResolveSystemName(index uint32) (string, bool) {
	if f == nil { return "", false }
	return f(index)
}

type Lexer struct {
	systemNames SystemNameResolver
	src []byte
	off int
	line int
	col int
	// pendingCR records a CR at the end of an opaque binary payload so a
	// following LF outside that payload is still treated as the same line ending.
	pendingCR bool
}

// New creates a lexer for source. The input is treated as a byte-oriented
// PostScript source stream; non-ASCII bytes are preserved in strings and names.
func New(src []byte) *Lexer {
	return &Lexer{src: src, line: 1, col: 1}
}

// NewWithSystemNameResolver creates a lexer that resolves encoded system-name
// references during scanning. Without a resolver, references remain explicit
// EncodedSystemName values so callers can resolve them later.
func NewWithSystemNameResolver(src []byte, resolver SystemNameResolver) *Lexer {
	return &Lexer{src: src, line: 1, col: 1, systemNames: resolver}
}

// Next returns the next token, including EOF. Lexical errors are reported
// without silently consuming malformed input as a valid token.
func (l *Lexer) Next() (Token, error) {
	if l == nil {
		return Token{}, &LexError{Message: "nil lexer"}
	}
	l.skipSpaceAndComments()
	start := l.position()
	if l.eof() { return Token{Kind: EOF, Start: start, End: start}, nil }

	b := l.peek()
	if b >= 128 && b <= 159 {
		return l.scanBinary(start)
	}
	switch b {
	case '[':
		l.advance(); return l.token(ArrayStart, start, nil), nil
	case ']':
		l.advance(); return l.token(ArrayEnd, start, nil), nil
	case '{':
		l.advance(); return l.token(ProcedureStart, start, nil), nil
	case '}':
		l.advance(); return l.token(ProcedureEnd, start, nil), nil
	case '(':
		return l.scanString(start)
	case '/':
		return l.scanName(start)
	case '<':
		if l.hasPrefix("<<") {
			l.advanceN(2); return l.token(DictionaryStart, start, nil), nil
		}
		if l.hasPrefix("<~") { return l.scanASCII85(start) }
		return l.scanHexString(start)
	case '>':
		if l.hasPrefix(">>") {
			l.advanceN(2); return l.token(DictionaryEnd, start, nil), nil
		}
		l.advance()
		return Token{}, &LexError{Position: start, Message: "unexpected '>'"}
	case ')':
		l.advance()
		return Token{}, &LexError{Position: start, Message: "unexpected ')'"}
	default:
		return l.scanWord(start)
	}
}

func (l *Lexer) All() ([]Token, error) {
	var out []Token
	for {
		t, err := l.Next()
		if err != nil { return nil, err }
		out = append(out, t)
		if t.Kind == EOF { return out, nil }
	}
}

func (l *Lexer) scanWord(start Position) (Token, error) {
	begin := l.off
	for !l.eof() && !isDelimiterOrSpace(l.peek()) && !isBinaryTokenIntroducer(l.peek()) { l.advance() }
	if begin == l.off {
		if l.eof() {
			return Token{}, &LexError{Position: start, Message: "unexpected end of input while scanning word"}
		}
		return Token{}, &LexError{Position: start, Message: fmt.Sprintf("unexpected byte 0x%02x", l.peek())}
	}
	raw := string(l.src[begin:l.off])
	if v, ok := parseNumber(raw); ok {
		switch n := v.(type) {
		case int64:
			return l.token(Integer, start, n), nil
		case float64:
			return l.token(Real, start, n), nil
		}
	} else if numericSyntax(raw) {
		return Token{}, &LexError{Position: start, Message: "numeric value exceeds implementation range"}
	}
	name, err := decodeName([]byte(raw))
	if err != nil { return Token{}, &LexError{Position: start, Message: err.Error()} }
	return l.token(Name, start, name), nil
}

func (l *Lexer) scanName(start Position) (Token, error) {
	l.advance() // /
	kind := LiteralName
	if !l.eof() && l.peek() == '/' {
		l.advance() // second slash: immediately evaluated name
		kind = ImmediatelyEvaluatedName
	}
	nameStart := l.off
	for !l.eof() && !isDelimiterOrSpace(l.peek()) && !isBinaryTokenIntroducer(l.peek()) {
		l.advance()
	}
	// The PostScript syntax explicitly permits / as an empty literal name.
	// The // prefix similarly represents an immediately evaluated empty name.
	value, err := decodeName(l.src[nameStart:l.off])
	if err != nil {
		return Token{}, &LexError{Position: start, Message: err.Error()}
	}
	return l.token(kind, start, value), nil
}

func (l *Lexer) scanString(start Position) (Token, error) {
	l.advance() // (
	depth := 1
	var out []byte
	for !l.eof() {
		b := l.peek()
		l.advance()
		switch b {
		case '(':
			depth++
			out = append(out, b)
		case ')':
			depth--
			if depth == 0 { return l.token(String, start, string(out)), nil }
			out = append(out, b)
		case '\\':
			if l.eof() { return Token{}, &LexError{Position: start, Message: "unterminated escape in string"} }
			esc := l.peek()
			l.advance()
			switch esc {
			case 'n': out = append(out, '\n')
			case 'r': out = append(out, '\r')
			case 't': out = append(out, '\t')
			case 'b': out = append(out, '\b')
			case 'f': out = append(out, '\f')
			case '(', ')', '\\': out = append(out, esc)
			case '\n': // escaped line continuation
			case '\r':
				// advance already consumes a following LF as part of CRLF.
				// Do not consume another LF: it is a separate newline in the string.
			default:
				if esc >= '0' && esc <= '7' {
					n := int(esc - '0')
					for i := 0; i < 2 && !l.eof() && l.peek() >= '0' && l.peek() <= '7'; i++ {
						n = n*8 + int(l.peek()-'0'); l.advance()
					}
					out = append(out, byte(n))
				} else {
					// PostScript ignores the backslash for an otherwise unrecognized escape.
					out = append(out, esc)
				}
			}
		case '\n':
			out = append(out, '\n')
		case '\r':
			// advance already consumes a following LF as part of CRLF.
			// A subsequent LF is a distinct newline and is handled next.
			out = append(out, '\n')
		default:
			out = append(out, b)
		}
	}
	return Token{}, &LexError{Position: start, Message: "unterminated string"}
}

func (l *Lexer) scanHexString(start Position) (Token, error) {
	l.advance() // <
	var digits []byte
	for !l.eof() {
		bytePosition := l.position()
		b := l.peek()
		l.advance()
		if b == '>' {
			if len(digits)%2 == 1 { digits = append(digits, '0') }
			decoded := make([]byte, len(digits)/2)
			if _, err := hexDecode(decoded, digits); err != nil {
				return Token{}, &LexError{Position: start, Message: "invalid hexadecimal string"}
			}
			return l.token(String, start, string(decoded)), nil
		}
		if isWhite(b) { continue }
		if !isHex(b) { return Token{}, &LexError{Position: bytePosition, Message: "invalid byte in hexadecimal string"} }
		digits = append(digits, b)
	}
	return Token{}, &LexError{Position: start, Message: "unterminated hexadecimal string"}
}

func (l *Lexer) scanASCII85(start Position) (Token, error) {
	l.advanceN(2) // <~
	begin := l.off
	for !l.eof() && !l.hasPrefix("~>") { l.advance() }
	if l.eof() { return Token{}, &LexError{Position: start, Message: "unterminated ASCII85 string"} }
	encoded := l.src[begin:l.off]
	l.advanceN(2)
	// PostScript permits all scanner whitespace inside ASCII85 data.
	// The standard library decoder only skips CR and LF, so normalize
	// the complete PostScript whitespace set before decoding.
	compact := make([]byte, 0, len(encoded))
	for _, b := range encoded {
		if !isWhite(b) {
			compact = append(compact, b)
		}
	}
	decoded := make([]byte, len(compact)*4/5+8)
	n, consumed, err := ascii85.Decode(decoded, compact, true)
	if err != nil { return Token{}, &LexError{Position: start, Message: "invalid ASCII85 string: " + err.Error()} }
	if consumed != len(compact) {
		return Token{}, &LexError{Position: start, Message: "invalid ASCII85 string: trailing encoded data"}
	}
	return l.token(String, start, string(decoded[:n])), nil
}

func (l *Lexer) skipSpaceAndComments() {
	for !l.eof() {
		if isWhite(l.peek()) { l.advance(); continue }
		if l.peek() == '%' {
			// PostScript comments end at CR, LF, CRLF, or Form Feed.
			for !l.eof() && l.peek() != '\n' && l.peek() != '\r' && l.peek() != '\f' { l.advance() }
			continue
		}
		break
	}
}

func decodeName(src []byte) (string, error) {
	out := make([]byte, 0, len(src))
	for i := 0; i < len(src); i++ {
		if src[i] != '#' {
			out = append(out, src[i])
			continue
		}
		if i+2 >= len(src) || !isHex(src[i+1]) || !isHex(src[i+2]) {
			return "", fmt.Errorf("invalid hexadecimal escape in name")
		}
		hi, lo := hexValue(src[i+1]), hexValue(src[i+2])
		out = append(out, hi<<4|lo)
		i += 2
	}
	return string(out), nil
}

func hexValue(b byte) byte {
	b = lower(b)
	if b >= '0' && b <= '9' { return b - '0' }
	return b - 'a' + 10
}

func parseNumber(s string) (any, bool) {
	if strings.Contains(s, "#") {
		parts := strings.Split(s, "#")
		if len(parts) != 2 || !decimalDigits(parts[0]) || parts[1] == "" {
			return nil, false
		}
		base, err := strconv.Atoi(parts[0])
		if err != nil || base < 2 || base > 36 {
			return nil, false
		}
		if !radixDigits(parts[1], base) {
			return nil, false
		}
		n, err := strconv.ParseUint(parts[1], base, 64)
		if err != nil {
			return nil, false
		}
		// PostScript radix integers are unsigned bit patterns. Interpreting
		// the bits as int64 preserves the specified two's-complement value.
		return int64(n), true
	}
	if strings.ContainsAny(s, ".eE") {
		if !realSyntax(s) {
			return nil, false
		}
		n, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return nil, false
		}
		return n, true
	}
	if !signedDecimalDigits(s) {
		return nil, false
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err == nil {
		return n, true
	}
	// Decimal integers outside the implementation's integer range are
	// represented as real numbers when they remain representable as float64.
	real, realErr := strconv.ParseFloat(s, 64)
	if realErr != nil {
		return nil, false
	}
	return real, true
}

// numericSyntax reports whether a token has PostScript numeric spelling,
// independent of whether its value fits the implementation's numeric range.
func numericSyntax(s string) bool {
	if strings.Contains(s, "#") {
		parts := strings.Split(s, "#")
		if len(parts) != 2 || !decimalDigits(parts[0]) {
			return false
		}
		base, err := strconv.Atoi(parts[0])
		return err == nil && base >= 2 && base <= 36 && radixDigits(parts[1], base)
	}
	if strings.ContainsAny(s, ".eE") {
		return realSyntax(s)
	}
	return signedDecimalDigits(s)
}

// radixDigits validates an unsigned digit sequence for the requested radix.
func radixDigits(s string, base int) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		b := lower(s[i])
		var digit int
		switch {
		case b >= '0' && b <= '9':
			digit = int(b - '0')
		case b >= 'a' && b <= 'z':
			digit = int(b-'a') + 10
		default:
			return false
		}
		if digit >= base {
			return false
		}
	}
	return true
}

// decimalDigits reports whether s contains one or more ASCII decimal digits.
func decimalDigits(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// signedDecimalDigits accepts the optional sign used by decimal integers.
func signedDecimalDigits(s string) bool {
	if s == "" {
		return false
	}
	if s[0] == '+' || s[0] == '-' {
		s = s[1:]
	}
	return decimalDigits(s)
}

// realSyntax validates PostScript decimal real syntax before conversion.
// Go's ParseFloat also accepts NaN, Inf, hexadecimal floats, and other forms
// that are not PostScript real-number tokens.
func realSyntax(s string) bool {
	i := 0
	if i < len(s) && (s[i] == '+' || s[i] == '-') {
		i++
	}
	before := i
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	hasDigits := i > before
	if i < len(s) && s[i] == '.' {
		i++
		after := i
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		hasDigits = hasDigits || i > after
	}
	if !hasDigits {
		return false
	}
	if i < len(s) && (s[i] == 'e' || s[i] == 'E') {
		i++
		if i < len(s) && (s[i] == '+' || s[i] == '-') {
			i++
		}
		start := i
		for i < len(s) && s[i] >= '0' && s[i] <= '9' {
			i++
		}
		if i == start {
			return false
		}
	}
	return i == len(s)
}

func (l *Lexer) token(k Kind, start Position, value any) Token {
	return Token{Kind: k, Text: string(l.src[start.Offset:l.off]), Value: value, Start: start, End: l.position()}
}
func (l *Lexer) position() Position { return Position{Offset:l.off, Line:l.line, Column:l.col} }
func (l *Lexer) eof() bool { return l.off >= len(l.src) }
func (l *Lexer) peek() byte { return l.src[l.off] }
func (l *Lexer) hasPrefix(s string) bool { return bytes.HasPrefix(l.src[l.off:], []byte(s)) }
// advanceOpaque consumes up to n source bytes while updating source positions.
// Unlike advance, it never reads beyond the requested segment: binary payload
// boundaries may split a CRLF pair, so pendingCR carries that state forward.
func (l *Lexer) advanceOpaque(n int) {
	if l == nil || n <= 0 || l.eof() {
		return
	}
	remaining := len(l.src) - l.off
	if n > remaining {
		n = remaining
	}
	end := l.off + n
	for l.off < end {
		b := l.src[l.off]
		if l.pendingCR {
			l.pendingCR = false
			if b == '\\n' {
				l.off++
				continue
			}
		}
		l.off++
		switch b {
		case '\\r':
			l.line++
			l.col = 1
			l.pendingCR = l.off < len(l.src) && l.src[l.off] == '\\n'
		case '\\n':
			l.line++
			l.col = 1
		default:
			l.col++
		}
	}
}

// advanceN consumes exactly n source bytes. It preserves CRLF accounting even
// when the requested byte boundary falls between the CR and LF.
func (l *Lexer) advanceN(n int) {
	if l == nil || n <= 0 || l.eof() {
		return
	}
	l.advanceOpaque(n)
}
func (l *Lexer) advance() {
	if l.eof() { return }
	b := l.src[l.off]
	if l.pendingCR {
		l.pendingCR = false
		if b == '\n' {
			l.off++
			return
		}
	}
	l.off++
	if b == '\n' { l.line++; l.col=1 } else if b == '\r' {
		// CR is a line ending; CRLF is treated as one line break.
		if !l.eof() && l.src[l.off] == '\n' { l.off++ }
		l.line++; l.col=1
	} else {
		l.col++
	}
}
func isWhite(b byte) bool { return b == 0 || b == 9 || b == 10 || b == 12 || b == 13 || b == 32 }
func isBinaryTokenIntroducer(b byte) bool { return b >= 128 && b <= 159 }
func isDelimiterOrSpace(b byte) bool {
	if isWhite(b) { return true }
	switch b { case '(', ')', '<', '>', '[', ']', '{', '}', '/', '%': return true }
	return false
}
func isHex(b byte) bool { return b >= '0' && b <= '9' || b >= 'a' && b <= 'f' || b >= 'A' && b <= 'F' }
func hexDecode(dst, src []byte) (int, error) {
	if len(src) != len(dst)*2 {
		return 0, fmt.Errorf("hexadecimal input length does not match destination")
	}
	for i := 0; i < len(dst); i++ {
		hi, lo := src[i*2], src[i*2+1]
		if !isHex(hi) || !isHex(lo) {
			return 0, fmt.Errorf("bad hex")
		}
		dst[i] = hexValue(hi)<<4 | hexValue(lo)
	}
	return len(dst), nil
}
func lower(b byte) byte { if b >= 'A' && b <= 'Z' { return b + ('a'-'A') }; return b }
