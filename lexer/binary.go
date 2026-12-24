package lexer

import (
	"encoding/binary"
	"fmt"
	"math"
)

// EncodedSystemName preserves a PLRM system-name-table reference for later resolution.
type EncodedSystemName struct {
	Index   uint32
	Literal bool
}

// scanBinary decodes one LanguageLevel 2/3 binary token. Payload bytes are
// consumed as data and are never reinterpreted as token introducers.
func (l *Lexer) scanBinary(start Position) (Token, error) {
	if l == nil {
		return Token{}, &LexError{Position: start, Message: "nil lexer"}
	}
	if l.off < 0 || l.off > len(l.src) {
		return Token{}, &LexError{Position: start, Message: fmt.Sprintf("lexer offset %d is outside input bounds", l.off)}
	}
	if l.eof() {
		return Token{}, &LexError{Position: start, Message: "unexpected end of input while scanning binary token"}
	}
	typ := l.peek()
	if typ < 128 || typ > 159 {
		return Token{}, &LexError{Position: start, Message: fmt.Sprintf("invalid binary token introducer 0x%02x", typ)}
	}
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
		return l.scanBinaryObjectSequence(start, typ)
	case 132, 133:
		p, err := read(4)
		if err != nil {
			return fail(err.Error())
		}
		var n int32
		if typ == 132 {
			n = int32(be32(p))
		} else {
			n = int32(le32(p))
		}
		return l.token(Integer, start, int64(n)), nil
	case 134, 135:
		p, err := read(2)
		if err != nil {
			return fail(err.Error())
		}
		var n int16
		if typ == 134 {
			n = int16(be16(p))
		} else {
			n = int16(le16(p))
		}
		return l.token(Integer, start, int64(n)), nil
	case 136:
		p, err := read(1)
		if err != nil {
			return fail(err.Error())
		}
		return l.token(Integer, start, int64(int8(p[0]))), nil
	case 137:
		header, err := read(1)
		if err != nil {
			return fail(err.Error())
		}
		r := int(header[0])
		size, scale, little := 0, 0, false
		switch {
		case r <= 31:
			size, scale = 4, r
		case r >= 32 && r <= 47:
			size, scale = 2, r-32
		case r >= 128 && r <= 159:
			size, scale, little = 4, r-128, true
		case r >= 160 && r <= 175:
			size, scale, little = 2, r-160, true
		default:
			return fail(fmt.Sprintf("invalid fixed-point representation %d", r))
		}
		p, err := read(size)
		if err != nil {
			return fail(err.Error())
		}
		var n int64
		if size == 4 {
			if little {
				n = int64(int32(le32(p)))
			} else {
				n = int64(int32(be32(p)))
			}
		} else {
			if little {
				n = int64(int16(le16(p)))
			} else {
				n = int64(int16(be16(p)))
			}
		}
		if scale == 0 {
			return l.token(Integer, start, n), nil
		}
		return l.token(Real, start, math.Ldexp(float64(n), -scale)), nil
	case 138, 139, 140:
		p, err := read(4)
		if err != nil {
			return fail(err.Error())
		}
		var bits uint32
		if typ == 139 {
			bits = le32(p)
		} else if typ == 140 {
			bits = binary.NativeEndian.Uint32(p)
		} else {
			bits = be32(p)
		}
		return l.token(Real, start, float64(math.Float32frombits(bits))), nil
	case 141:
		p, err := read(1)
		if err != nil {
			return fail(err.Error())
		}
		if p[0] > 1 {
			return fail(fmt.Sprintf("invalid binary boolean value %d", p[0]))
		}
		return l.token(Boolean, start, p[0] == 1), nil
	case 142:
		p, err := read(1)
		if err != nil {
			return fail(err.Error())
		}
		value, err := read(int(p[0]))
		if err != nil {
			return fail(err.Error())
		}
		return l.token(String, start, string(value)), nil
	case 143, 144:
		p, err := read(2)
		if err != nil {
			return fail(err.Error())
		}
		n := int(be16(p))
		if typ == 144 {
			n = int(le16(p))
		}
		value, err := read(n)
		if err != nil {
			return fail(err.Error())
		}
		return l.token(String, start, string(value)), nil
	case 145, 146:
		p, err := read(1)
		if err != nil {
			return fail(err.Error())
		}
		index := uint32(p[0])
		if l.systemNames != nil {
			name, ok, resolveErr := resolveSystemNameSafely(l.systemNames, index)
			if resolveErr != nil {
				return fail(resolveErr.Error())
			}
			if !ok {
				return fail(fmt.Sprintf("undefined system name index %d", index))
			}
			kind := Name
			if typ == 145 {
				kind = LiteralName
			}
			return l.token(kind, start, name), nil
		}
		return l.token(EncodedName, start, EncodedSystemName{Index: index, Literal: typ == 145}), nil
	case 147, 148:
		return fail("Display PostScript encoded user-name token is unsupported")
	case 149:
		header, err := read(3)
		if err != nil {
			return fail(err.Error())
		}
		r := int(header[0])
		little := r >= 128
		count := int(be16(header[1:]))
		if little {
			count = int(le16(header[1:]))
		}
		size, scale, real := 0, 0, false
		switch {
		case r <= 31:
			size, scale = 4, r
		case r >= 32 && r <= 47:
			size, scale = 2, r-32
		case r == 48 || r == 49:
			size, real = 4, true
		case r >= 128 && r <= 159:
			size, scale = 4, r-128
		case r >= 160 && r <= 175:
			size, scale = 2, r-160
		case r == 176 || r == 177:
			size, real = 4, true
		default:
			return fail(fmt.Sprintf("invalid homogeneous-array representation %d", r))
		}
		if count > (len(l.src)-l.off)/size {
			return fail("truncated homogeneous number array payload")
		}
		// The bounds check above proves this exact payload range exists;
		// read() would repeat the same check without adding a reachable error.
		payloadEnd := l.off + count*size
		payload := l.src[l.off:payloadEnd]
		l.advanceOpaque(count * size)
		values := make([]any, count)
		for i := 0; i < count; i++ {
			p := payload[i*size : (i+1)*size]
			if real {
				var bits uint32
				if r == 49 || r == 177 {
					bits = binary.NativeEndian.Uint32(p)
				} else if little {
					bits = le32(p)
				} else {
					bits = be32(p)
				}
				values[i] = float64(math.Float32frombits(bits))
				continue
			}
			var n int64
			if size == 4 {
				if little {
					n = int64(int32(le32(p)))
				} else {
					n = int64(int32(be32(p)))
				}
			} else {
				if little {
					n = int64(int16(le16(p)))
				} else {
					n = int64(int16(be16(p)))
				}
			}
			if scale == 0 {
				values[i] = n
			} else {
				values[i] = math.Ldexp(float64(n), -scale)
			}
		}
		return l.token(HomogeneousNumberArray, start, values), nil
	default:
		return fail(fmt.Sprintf("unassigned binary token type %d", typ))
	}
}

// advanceOpaque consumes exactly n bytes while preserving physical line
// accounting. Unlike advanceN, it never crosses the payload boundary.
func (l *Lexer) advanceOpaque(n int) {
	if l == nil || n <= 0 || l.off < 0 || l.off >= len(l.src) {
		return
	}
	// Clamp before adding so an oversized count cannot overflow int and
	// accidentally turn a forward advance into a no-op.
	remaining := len(l.src) - l.off
	if n > remaining {
		n = remaining
	}
	end := l.off + n
	for l.off < end {
		b := l.src[l.off]
		if l.pendingCR {
			// pendingCR is set only when the next input byte is LF;
			// consume that half of the CRLF pair unconditionally.
			l.pendingCR = false
			l.off++
			continue
		}
		l.off++
		switch b {
		case '\r':
			if l.off < end && l.src[l.off] == '\n' {
				l.off++
			} else if l.off == end && l.off < len(l.src) && l.src[l.off] == '\n' {
				// Defer the CRLF decision when the opaque chunk ends at CR.
				l.pendingCR = true
			}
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

// BinaryArrayReference identifies a range of object records in a binary
// object sequence. Offset is relative to the first object record.
type BinaryArrayReference struct {
	Offset int
	Length int
}

// BinaryObject is one decoded eight-byte record in a binary object sequence.
// Composite arrays retain references into BinaryObjectSequenceData.Objects rather
// than recursively copying values, so shared and recursive references remain
// representable.
type BinaryObject struct {
	Type       byte
	Executable bool
	Length     uint16
	Value      any
}

// BinaryObjectSequence is the decoded, flat object graph of a PLRM binary
// object sequence. Objects[0:TopLevelCount] form the top-level array.
type BinaryObjectSequenceData struct {
	TokenType     byte
	Tag           byte
	TopLevelCount int
	Executable    bool
	HeaderSize    int // 4 for a normal header, 8 for an extended header; zero for legacy manually built values.
	TotalSize     int
	Objects       []BinaryObject
}

// binarySequenceLengthFits compares the 32-bit on-disk length without
// truncating a potentially wider host input length.
func binarySequenceLengthFits(totalSize uint32, inputLength uint64) bool {
	return uint64(totalSize) <= inputLength
}

// binaryPayloadRangeFits validates an on-disk offset/length pair without
// narrowing the host payload length or overflowing offset+length arithmetic.
func binaryPayloadRangeFits(offset uint32, length uint16, payloadLength uint64) bool {
	start := uint64(offset)
	return start <= payloadLength && uint64(length) <= payloadLength-start
}

func (l *Lexer) scanBinaryObjectSequence(start Position, typ byte) (Token, error) {
	fail := func(message string) (Token, error) {
		return Token{}, &LexError{Position: start, Message: "binary object sequence: " + message}
	}
	if l == nil {
		return fail("nil lexer")
	}
	if typ < 128 || typ > 131 {
		return fail(fmt.Sprintf("invalid binary object sequence token type %d", typ))
	}
	if l.off < 0 || l.off > len(l.src) {
		return fail(fmt.Sprintf("lexer offset %d is outside input bounds", l.off))
	}
	little := typ == 129 || typ == 131
	read := func(n int) ([]byte, error) {
		if n < 0 || len(l.src)-l.off < n {
			return nil, fmt.Errorf("truncated header: need %d bytes", n)
		}
		p := l.src[l.off : l.off+n]
		// BOS header fields are binary metadata, but an actual CRLF pair
		// may straddle the staged normal/extended header reads. Count that
		// pair once while treating isolated CR/LF-valued fields as data.
		end := l.off + n
		for l.off < end {
			b := l.src[l.off]
			if l.pendingCR {
				l.pendingCR = false
				if b == '\n' {
					l.off++
					continue
				}
			}
			l.off++
			if b == '\r' && l.off < len(l.src) && l.src[l.off] == '\n' {
				if l.off < end {
					l.off++
				} else {
					l.pendingCR = true
				}
				l.line++
				l.col = 1
			} else {
				l.col++
			}
		}
		return p, nil
	}
	u16 := func(p []byte) uint16 {
		if little {
			return binary.LittleEndian.Uint16(p)
		}
		return binary.BigEndian.Uint16(p)
	}
	u32 := func(p []byte) uint32 {
		if little {
			return binary.LittleEndian.Uint32(p)
		}
		return binary.BigEndian.Uint32(p)
	}
	header, err := read(3)
	if err != nil {
		return fail(err.Error())
	}
	headerSize := 4
	topCount := int(header[0])
	totalSize := int(u16(header[1:3]))
	if topCount == 0 {
		extended, readErr := read(4)
		if readErr != nil {
			return fail(readErr.Error())
		}
		topCount = int(u16(header[1:3]))
		if topCount == 0 {
			return fail("top-level object count must be non-zero")
		}
		totalSize32 := u32(extended)
		if !binarySequenceLengthFits(totalSize32, uint64(len(l.src))) {
			return fail("extended sequence length exceeds input size")
		}
		totalSize = int(totalSize32)
		headerSize = 8
	}
	if totalSize < headerSize {
		return fail("sequence length is smaller than its header")
	}
	payloadSize := totalSize - headerSize
	if payloadSize > len(l.src)-l.off {
		// Both normal and extended headers declare the total sequence size.
		// Keep one diagnostic for a declared sequence whose payload is not
		// fully present, regardless of which header width carried the length.
		return fail("extended sequence length exceeds input size")
	}
	payload := l.src[l.off : l.off+payloadSize]
	seq, decodeErr := decodeBinaryObjectSequence(typ, topCount, totalSize, payload, little, l.systemNames)
	if decodeErr != nil {
		return fail(decodeErr.Error())
	}
	l.advanceOpaque(payloadSize)
	return l.token(BinaryObjectSequence, start, seq), nil
}

func decodeBinaryObjectSequence(typ byte, topCount, totalSize int, payload []byte, little bool, resolver SystemNameResolver) (*BinaryObjectSequenceData, error) {
	if typ < 128 || typ > 131 {
		return nil, fmt.Errorf("invalid binary object sequence token type %d", typ)
	}
	expectedLittle := typ == 129 || typ == 131
	if little != expectedLittle {
		return nil, fmt.Errorf("binary object sequence byte order does not match token type %d", typ)
	}
	if topCount <= 0 {
		return nil, fmt.Errorf("top-level object count must be non-zero")
	}
	if totalSize < len(payload) {
		return nil, fmt.Errorf("sequence length is smaller than payload")
	}
	headerSize := totalSize - len(payload)
	if headerSize != 4 && headerSize != 8 {
		return nil, fmt.Errorf("invalid sequence header size %d", headerSize)
	}
	if headerSize == 4 && topCount > 255 {
		return nil, fmt.Errorf("top-level object count %d exceeds the 4-byte header limit 255", topCount)
	}
	if headerSize == 8 && topCount > 65535 {
		return nil, fmt.Errorf("top-level object count %d exceeds the 8-byte header limit 65535", topCount)
	}
	nativeReal := typ == 130 || typ == 131
	u16 := func(p []byte) uint16 {
		if little {
			return binary.LittleEndian.Uint16(p)
		}
		return binary.BigEndian.Uint16(p)
	}
	u32 := func(p []byte) uint32 {
		if little {
			return binary.LittleEndian.Uint32(p)
		}
		return binary.BigEndian.Uint32(p)
	}
	if topCount > len(payload)/8 {
		return nil, fmt.Errorf("top-level object count exceeds sequence bounds")
	}
	// The structured-output Tag exists only for a one-object top-level array.
	// Reject a nonzero first-record reserved byte before discovering the
	// object-record boundary, which may otherwise be affected by string offsets.
	if topCount != 1 && payload[1] != 0 {
		return nil, fmt.Errorf("object 0 has non-zero unused tag byte")
	}
	// The object-record area is contiguous and ends at the earliest string or
	// name payload offset. When there are no strings, it extends to token end.
	// Parse every record in that area, including subsidiary records, rather
	// than trusting only the ranges reached from the top-level array.
	objects := make([]BinaryObject, 0, len(payload)/8)
	var tag byte
	minStringOffset := len(payload)
	arrayRefs := make([]BinaryArrayReference, 0)
	// Divide the current byte boundary before each iteration so the loop
	// condition cannot overflow int as the earliest character-data offset moves.
	for i := 0; i < minStringOffset/8; i++ {
		recordStart := i * 8
		record := payload[recordStart : recordStart+8]
		if i == 0 && topCount == 1 {
			// Only the single top-level object emitted by printobject/writeobject
			// carries the sequence Tag in this otherwise-unused byte.
			tag = record[1]
		} else if record[1] != 0 {
			return nil, fmt.Errorf("object %d has non-zero unused tag byte", i)
		}
		code := record[0] & 0x7f
		obj := BinaryObject{Type: code, Executable: record[0]&0x80 != 0, Length: u16(record[2:4])}
		rawValue := u32(record[4:8])
		signedValue := int32(rawValue)
		switch code {
		case 0: // null
			if obj.Length != 0 || rawValue != 0 {
				return nil, fmt.Errorf("object %d has non-zero unused null fields", i)
			}
			obj.Value = nil
		case 1: // integer
			if obj.Length != 0 {
				return nil, fmt.Errorf("object %d has non-zero unused integer length", i)
			}
			obj.Value = int64(signedValue)
		case 2: // real; zero selects IEEE float, otherwise a 32-bit fixed-point scale.
			if obj.Length > 31 {
				return nil, fmt.Errorf("object %d has invalid 32-bit fixed-point scale %d", i, obj.Length)
			}
			if obj.Length == 0 {
				bits := rawValue
				if nativeReal {
					bits = binary.NativeEndian.Uint32(record[4:8])
				}
				obj.Value = float64(math.Float32frombits(bits))
			} else {
				obj.Value = math.Ldexp(float64(signedValue), -int(obj.Length))
			}
		case 3, 6: // name / immediately evaluated name
			switch int16(obj.Length) {
			case 0:
				return nil, fmt.Errorf("object %d has reserved name length 0 (Display PostScript extension)", i)
			case -1:
				// The value field is an unsigned 32-bit system-name index.
				// Do not interpret its high bit as an integer sign bit.
				index := rawValue
				if resolver != nil {
					name, ok, resolveErr := resolveSystemNameSafely(resolver, index)
					if resolveErr != nil {
						return nil, fmt.Errorf("object %d system-name resolution failed: %w", i, resolveErr)
					}
					if !ok {
						return nil, fmt.Errorf("object %d references undefined system name index %d", i, index)
					}
					obj.Value = name
				} else {
					obj.Value = EncodedSystemName{Index: index, Literal: code == 3 && !obj.Executable}
				}
			default:
				if int16(obj.Length) < 0 {
					return nil, fmt.Errorf("object %d has reserved negative name length %d", i, int16(obj.Length))
				}
				if !binaryPayloadRangeFits(rawValue, obj.Length, uint64(len(payload))) {
					return nil, fmt.Errorf("object %d name offset is outside sequence bounds", i)
				}
				if int(rawValue) < minStringOffset {
					minStringOffset = int(rawValue)
				}
				obj.Value = string(payload[int(rawValue) : int(rawValue)+int(obj.Length)])
			}
		case 4: // boolean
			if obj.Length != 0 || rawValue > 1 {
				return nil, fmt.Errorf("object %d has invalid boolean fields", i)
			}
			obj.Value = rawValue == 1
		case 5: // string
			if obj.Length != 0 {
				if !binaryPayloadRangeFits(rawValue, obj.Length, uint64(len(payload))) {
					return nil, fmt.Errorf("object %d string offset is outside sequence bounds", i)
				}
				if int(rawValue) < minStringOffset {
					minStringOffset = int(rawValue)
				}
				obj.Value = string(payload[int(rawValue) : int(rawValue)+int(obj.Length)])
			} else {
				// The value field is explicitly disregarded for an empty string.
				obj.Value = ""
			}
		case 9: // array reference
			if obj.Length == 0 {
				// The value field is explicitly disregarded for an empty array.
				obj.Value = BinaryArrayReference{}
				break
			}
			if rawValue%8 != 0 {
				return nil, fmt.Errorf("object %d array offset is not 8-byte aligned", i)
			}
			start := uint64(rawValue / 8)
			ref := BinaryArrayReference{Offset: int(start), Length: int(obj.Length)}
			arrayRefs = append(arrayRefs, ref)
			obj.Value = ref
		case 10: // mark
			if obj.Length != 0 || rawValue != 0 {
				return nil, fmt.Errorf("object %d has non-zero unused mark fields", i)
			}
			obj.Value = nil
		default:
			return nil, fmt.Errorf("object %d has undefined type code %d", i, code)
		}
		objects = append(objects, obj)
	}

	// With no non-empty string/name payload, every payload byte belongs to
	// the uninterrupted object-record area and must complete an 8-byte record.
	if minStringOffset == len(payload) && len(payload)%8 != 0 {
		return nil, fmt.Errorf("object-record region boundary is not 8-byte aligned")
	}

	recordCount := minStringOffset / 8
	if recordCount != len(objects) {
		return nil, fmt.Errorf("object-record region overlaps string or name data")
	}
	if topCount > recordCount {
		return nil, fmt.Errorf("top-level object count exceeds object-record region")
	}
	for i, ref := range arrayRefs {
		end := uint64(ref.Offset) + uint64(ref.Length)
		startByte := uint64(ref.Offset) * 8
		crossesCharacterData := minStringOffset < len(payload) &&
			((startByte >= uint64(minStringOffset) && startByte < uint64(len(payload))) ||
				(uint64(ref.Offset) < uint64(recordCount) && end > uint64(recordCount)))
		if end > uint64(recordCount) {
			if crossesCharacterData {
				return nil, fmt.Errorf("object-record region overlaps string or name data: array reference %d extends beyond the object-record region", i)
			}
			return nil, fmt.Errorf("object %d array range is outside sequence bounds", i)
		}
	}
	return &BinaryObjectSequenceData{TokenType: typ, Tag: tag, TopLevelCount: topCount, Executable: true, HeaderSize: headerSize, TotalSize: totalSize, Objects: objects}, nil
}
