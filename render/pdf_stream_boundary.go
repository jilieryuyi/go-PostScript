package render

import (
	"bytes"
	"context"
)

// findPDFStreamKeywordContext locates the stream keyword after the outer
// stream dictionary, ignoring delimiter-like bytes in comments, strings,
// hexadecimal strings, arrays, and nested dictionaries.
func findPDFStreamKeywordContext(ctx context.Context, body []byte) (int, error) {
	start, err := skipPDFTriviaContext(ctx, body, 0, len(body))
	if err != nil { return 0, err }
	if start+1 >= len(body) || body[start] != '<' || body[start+1] != '<' {
		return 0, ErrInvalidOptions
	}
	depth := 1
	arrayDepth := 0
	// Each dictionary must close with the same array nesting depth it had
	// when opened. Nested dictionaries inside an outer array inherit that
	// array depth and remain valid; arrays opened inside a dictionary must
	// close before that dictionary's >> token.
	dictionaryArrayDepth := []int{0}
	for index := start + 2; index < len(body); {
		if index&4095 == 0 && ctx != nil {
			if err := ctx.Err(); err != nil { return 0, err }
		}
		switch body[index] {
		case '%':
			for index < len(body) && body[index] != '\n' && body[index] != '\r' {
				if index&4095 == 0 && ctx != nil { if err := ctx.Err(); err != nil { return 0, err } }
				index++
			}
		case '(':
			nesting := 1
			index++
			for index < len(body) && nesting > 0 {
				if index&4095 == 0 && ctx != nil { if err := ctx.Err(); err != nil { return 0, err } }
				switch body[index] {
				case '\\':
					index++
					if index < len(body) && body[index] == '\r' && index+1 < len(body) && body[index+1] == '\n' { index++ }
				case '(':
					nesting++
				case ')':
					nesting--
				}
				index++
			}
			if nesting != 0 { return 0, ErrInvalidOptions }
		case '<':
			if index+1 < len(body) && body[index+1] == '<' {
				depth++
				dictionaryArrayDepth = append(dictionaryArrayDepth, arrayDepth)
				index += 2
			} else {
				index++
				for index < len(body) && body[index] != '>' {
					if index&4095 == 0 && ctx != nil { if err := ctx.Err(); err != nil { return 0, err } }
					value := body[index]
					if !isPDFTriviaByte(value) && !(value >= '0' && value <= '9') &&
						!(value >= 'a' && value <= 'f') && !(value >= 'A' && value <= 'F') {
						return 0, ErrInvalidOptions
					}
					index++
				}
				if index >= len(body) { return 0, ErrInvalidOptions }
				index++
			}
		case '[':
			arrayDepth++
			index++
		case ']':
			if arrayDepth == 0 { return 0, ErrInvalidOptions }
			arrayDepth--
			index++
		case ')':
			return 0, ErrInvalidOptions
		case '>':
			if index+1 < len(body) && body[index+1] == '>' {
				if len(dictionaryArrayDepth) == 0 || arrayDepth != dictionaryArrayDepth[len(dictionaryArrayDepth)-1] { return 0, ErrInvalidOptions }
				depth--
				dictionaryArrayDepth = dictionaryArrayDepth[:len(dictionaryArrayDepth)-1]
				index += 2
				if depth == 0 {
					streamAt, skipErr := skipPDFTriviaContext(ctx, body, index, len(body))
					if skipErr != nil { return 0, skipErr }
					if streamAt+6 > len(body) || !bytes.Equal(body[streamAt:streamAt+6], []byte("stream")) {
						return 0, ErrInvalidOptions
					}
					if streamAt+6 < len(body) && !isPDFTokenDelimiter(body[streamAt+6]) {
						return 0, ErrInvalidOptions
					}
					return streamAt, nil
				}
				if depth < 0 { return 0, ErrInvalidOptions }
			} else { return 0, ErrInvalidOptions }
		default:
			index++
		}
	}
	return 0, ErrInvalidOptions
}
