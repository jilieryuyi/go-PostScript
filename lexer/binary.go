package lexer

import (
	"encoding/binary"
	"fmt"
	"math"
)

// EncodedSystemName preserves a PLRM system-name-table reference for later resolution.
type EncodedSystemName struct {
	Index byte
	Literal bool
}

// scanBinary decodes one LanguageLevel 2/3 binary token. Payload bytes are
// consumed as data and are never reinterpreted as token introducers.
func (l *Lexer) scanBinary(start Position) (Token, error) {
	typ := l.peek()
	l.advance()
	fail := func(message string) (Token, error) {
		return Token{}, &LexError{Position: start, Message: message}
	}
	read := func(n int) ([]byte, error) {
		if len(l.src)-l.off < n {
			return nil, fmt.Errorf("truncated binary token %d: need %d payload bytes", typ, n)
		}
		p := l.src[l.off : l.off+n]
		l.advanceOpaque(n)
		return p, nil
	}
	be16 := func(p []byte) uint16 { return binary.BigEndian.Uint16(p) }
	le16 := func(p []byte) uint16 { return binary.LittleEndian.Uint16(p) }
	be32 := func(p []byte) uint32 { return binary.BigEndian.Uint32(p) }
	le32 := func(p []byte) uint32 { return binary.LittleEndian.Uint32(p) }

	switch typ {
	case 128, 129, 130, 131:
		return fail("binary object sequence encoding is not implemented")
	case 132, 133:
		p, err := read(4); if err != nil { return fail(err.Error()) }
		var n int32
		if typ == 132 { n = int32(be32(p)) } else { n = int32(le32(p)) }
		return l.token(Integer, start, int64(n)), nil
	case 134, 135:
		p, err := read(2); if err != nil { return fail(err.Error()) }
		var n int16
		if typ == 134 { n = int16(be16(p)) } else { n = int16(le16(p)) }
		return l.token(Integer, start, int64(n)), nil
	case 136:
		p, err := read(1); if err != nil { return fail(err.Error()) }
		return l.token(Integer, start, int64(int8(p[0]))), nil
	case 137:
		header, err := read(1); if err != nil { return fail(err.Error()) }
		r := int(header[0])
		size, scale, little := 0, 0, false
		switch {
		case r <= 31: size, scale = 4, r
		case r >= 32 && r <= 47: size, scale = 2, r-32
		case r >= 128 && r <= 159: size, scale, little = 4, r-128, true
		case r >= 160 && r <= 175: size, scale, little = 2, r-160, true
		default: return fail(fmt.Sprintf("invalid fixed-point representation %d", r))
		}
		p, err := read(size); if err != nil { return fail(err.Error()) }
		var n int64
		if size == 4 { if little { n = int64(int32(le32(p))) } else { n = int64(int32(be32(p))) } } else {
			if little { n = int64(int16(le16(p))) } else { n = int64(int16(be16(p))) }
		}
		return l.token(Real, start, math.Ldexp(float64(n), -scale)), nil
	case 138, 139, 140:
		p, err := read(4); if err != nil { return fail(err.Error()) }
		var bits uint32
		if typ == 139 { bits = le32(p) } else if typ == 140 { bits = binary.NativeEndian.Uint32(p) } else { bits = be32(p) }
		return l.token(Real, start, float64(math.Float32frombits(bits))), nil
	case 141:
		p, err := read(1); if err != nil { return fail(err.Error()) }
		if p[0] > 1 { return fail(fmt.Sprintf("invalid binary boolean value %d", p[0])) }
		return l.token(Boolean, start, p[0] == 1), nil
	case 142:
		p, err := read(1); if err != nil { return fail(err.Error()) }
		value, err := read(int(p[0])); if err != nil { return fail(err.Error()) }
		return l.token(String, start, string(value)), nil
	case 143, 144:
		p, err := read(2); if err != nil { return fail(err.Error()) }
		n := int(be16(p)); if typ == 144 { n = int(le16(p)) }
		value, err := read(n); if err != nil { return fail(err.Error()) }
		return l.token(String, start, string(value)), nil
	case 145, 146:
		p, err := read(1); if err != nil { return fail(err.Error()) }
		return l.token(EncodedName, start, EncodedSystemName{Index: p[0], Literal: typ == 145}), nil
	case 147, 148:
		return fail("reserved Display PostScript binary token")
	case 149:
		header, err := read(3); if err != nil { return fail(err.Error()) }
		r := int(header[0])
		little := r >= 128
		count := int(be16(header[1:]))
		if little { count = int(le16(header[1:])) }
		size, scale, real := 0, 0, false
		switch {
		case r <= 31: size, scale = 4, r
		case r >= 32 && r <= 47: size, scale = 2, r-32
		case r == 48 || r == 49: size, real = 4, true
		case r >= 128 && r <= 159: size, scale = 4, r-128
		case r >= 160 && r <= 175: size, scale = 2, r-160
		case r == 176 || r == 177: size, real = 4, true
		default: return fail(fmt.Sprintf("invalid homogeneous-array representation %d", r))
		}
		if count > (len(l.src)-l.off)/size { return fail("truncated homogeneous number array payload") }
		payload, err := read(count*size); if err != nil { return fail(err.Error()) }
		values := make([]any, count)
		for i := 0; i < count; i++ {
			p := payload[i*size:(i+1)*size]
			if real {
				var bits uint32
				if little { bits = le32(p) } else if r == 49 { bits = binary.NativeEndian.Uint32(p) } else { bits = be32(p) }
				values[i] = float64(math.Float32frombits(bits))
				continue
			}
			var n int64
			if size == 4 { if little { n = int64(int32(le32(p))) } else { n = int64(int32(be32(p))) } } else {
				if little { n = int64(int16(le16(p))) } else { n = int64(int16(be16(p))) }
			}
			if scale == 0 { values[i] = n } else { values[i] = math.Ldexp(float64(n), -scale) }
		}
		return l.token(HomogeneousNumberArray, start, values), nil
	default:
		return fail(fmt.Sprintf("unassigned binary token type %d", typ))
	}
}

 
// advanceOpaque consumes exactly n bytes while preserving physical line
// accounting. Unlike advanceN, it never crosses the payload boundary.
func (l *Lexer) advanceOpaque(n int) {
	end := l.off + n
	for l.off < end {
		b := l.src[l.off]
		l.off++
		switch b {
		case '\r':
			if l.off < end && l.src[l.off] == '\n' { l.off++ }
			l.line++
			l.col = 1
		case '\n':
			l.line++
			l.col = 1
		default:
			l.col++
		}
	}
}
