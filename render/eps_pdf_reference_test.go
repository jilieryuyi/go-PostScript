package render

import (
	"bytes"
	"compress/zlib"
	"encoding/ascii85"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/jilieryuyi/go-PostScript/document"
)

// pdfLengthNameOffsetsForReferenceTest finds actual /Length name tokens while
// ignoring PDF comments, literal strings, and hexadecimal strings.
func pdfReferenceWhitespace(b byte) bool {
	return b == 0 || b == 9 || b == 10 || b == 12 || b == 13 || b == 32
}

func pdfReferenceNameDelimiter(b byte) bool {
	return pdfReferenceWhitespace(b) || bytes.IndexByte([]byte("()<>[]{}/%"), b) >= 0
}

func pdfReferenceNameIsLength(name []byte) bool {
	decoded := make([]byte, 0, len(name))
	for i := 0; i < len(name); i++ {
		if name[i] == '#' && i+2 < len(name) {
			high, highOK := fromHexNibble(name[i+1])
			low, lowOK := fromHexNibble(name[i+2])
			if highOK && lowOK {
				decoded = append(decoded, high<<4|low)
				i += 2
				continue
			}
		}
		decoded = append(decoded, name[i])
	}
	return bytes.Equal(decoded, []byte("Length"))
}

func fromHexNibble(b byte) (byte, bool) {
	switch {
	case b >= '0' && b <= '9':
		return b - '0', true
	case b >= 'A' && b <= 'F':
		return b - 'A' + 10, true
	case b >= 'a' && b <= 'f':
		return b - 'a' + 10, true
	default:
		return 0, false
	}
}

func pdfLengthNameOffsetsForReferenceTest(dictionary []byte) []int {
	var offsets []int
	dictionaryDepth, arrayDepth := 0, 0
	for i := 0; i < len(dictionary); {
		switch dictionary[i] {
		case '%':
			for i < len(dictionary) && dictionary[i] != '\r' && dictionary[i] != '\n' { i++ }
		case '(':
			i++
			depth := 1
			for i < len(dictionary) && depth > 0 {
				switch dictionary[i] {
				case '\\': i += 2
				case '(': depth++; i++
				case ')': depth--; i++
				default: i++
				}
			}
		case '<':
			if i+1 < len(dictionary) && dictionary[i+1] == '<' {
				dictionaryDepth++; i += 2; continue
			}
			i++
			for i < len(dictionary) && dictionary[i] != '>' { i++ }
			if i < len(dictionary) { i++ }
		case '>':
			if i+1 < len(dictionary) && dictionary[i+1] == '>' {
				if dictionaryDepth > 0 { dictionaryDepth-- }
				i += 2
			} else { i++ }
		case '[': arrayDepth++; i++
		case ']':
			if arrayDepth > 0 { arrayDepth-- }
			i++
		case '/':
			start := i+1
			i = start
			for i < len(dictionary) && !pdfReferenceNameDelimiter(dictionary[i]) { i++ }
			if dictionaryDepth == 1 && arrayDepth == 0 && pdfReferenceNameIsLength(dictionary[start:i]) {
				offsets = append(offsets, i)
			}
		default: i++
		}
	}
	return offsets
}
// pdfDirectStreamLengthForReferenceTest parses a direct PDF integer /Length.
// An indirect reference must not be mistaken for a direct value by formatted scanning.
func pdfDirectStreamLengthForReferenceTest(dictionary []byte) (int, error) {
	lengthNames := pdfLengthNameOffsetsForReferenceTest(dictionary)
	if len(lengthNames) == 0 {
		return 0, fmt.Errorf("PDF stream dictionary has no Length entry")
	}
	if len(lengthNames) != 1 {
		return 0, fmt.Errorf("PDF stream dictionary has duplicate Length entries")
	}
	endName := lengthNames[0]
	i := endName
	skipTrivia := func() {
		for i < len(dictionary) {
			if pdfReferenceWhitespace(dictionary[i]) {
				i++
				continue
			}
			if dictionary[i] == '%' {
				for i < len(dictionary) && dictionary[i] != '\r' && dictionary[i] != '\n' {
					i++
				}
				continue
			}
			break
		}
	}
	skipTrivia()
	start := i
	for i < len(dictionary) && dictionary[i] >= '0' && dictionary[i] <= '9' {
		i++
	}
	if i == start {
		return 0, fmt.Errorf("PDF stream Length is not a non-negative integer")
	}
	length, err := strconv.Atoi(string(dictionary[start:i]))
	if err != nil {
		return 0, fmt.Errorf("parse PDF stream Length: %w", err)
	}
	skipTrivia()
	if i < len(dictionary) && dictionary[i] != '>' && dictionary[i] != '/' {
		return 0, fmt.Errorf("PDF stream Length must be a direct integer, not a reference or expression")
	}
	return length, nil
}

// pdfStreamEndMarkerForReferenceTest validates the required EOL and endstream
// marker immediately after the declared stream bytes.
func pdfStreamEndMarkerForReferenceTest(body []byte, streamEnd int) error {
	if streamEnd < 0 || streamEnd > len(body) {
		return fmt.Errorf("PDF stream data ends outside its object")
	}
	markerStart := streamEnd
	switch {
	case markerStart < len(body) && body[markerStart] == '\r':
		markerStart++
		if markerStart < len(body) && body[markerStart] == '\n' {
			markerStart++
		}
	case markerStart < len(body) && body[markerStart] == '\n':
		markerStart++
	default:
		return fmt.Errorf("PDF stream data is not followed by an end-of-line marker")
	}
	if !bytes.HasPrefix(body[markerStart:], []byte("endstream")) {
		return fmt.Errorf("PDF stream data is not followed immediately by endstream")
	}
	for _, b := range body[markerStart+len("endstream"):] {
		if b != 0 && b != '\t' && b != '\n' && b != '\f' && b != '\r' && b != ' ' {
			return fmt.Errorf("unexpected data after PDF endstream marker")
		}
	}
	return nil
}

// pdfReferenceStreamFilterNames returns the top-level stream filter chain.
// Filter-like text in comments, strings, and nested dictionaries is ignored.
func pdfReferenceStreamFilterNames(dictionary []byte) ([]string, bool, error) {
	filterStart := 0
	filterCount, validDictionary := scanPDFTopLevelDictionaryKeys(dictionary, "Filter", func(_, valueStart int) {
		filterStart = valueStart
	})
	if !validDictionary {
		return nil, false, fmt.Errorf("malformed PDF stream dictionary")
	}
	if filterCount == 0 {
		return nil, false, nil
	}
	if filterCount != 1 {
		return nil, false, fmt.Errorf("PDF stream dictionary has %d top-level Filter entries", filterCount)
	}
	i := filterStart
	skipTrivia := func() {
		for i < len(dictionary) {
			if pdfReferenceWhitespace(dictionary[i]) {
				i++
				continue
			}
			if dictionary[i] == '%' {
				for i < len(dictionary) && dictionary[i] != '\r' && dictionary[i] != '\n' {
					i++
				}
				continue
			}
			break
		}
	}
	parseName := func() (string, error) {
		if i >= len(dictionary) || dictionary[i] != '/' {
			return "", fmt.Errorf("PDF stream Filter array contains a non-name value")
		}
		i++
		start := i
		for i < len(dictionary) && !isPDFTokenDelimiter(dictionary[i]) {
			i++
		}
		name, valid := decodePDFName(dictionary[start:i])
		if !valid || len(name) == 0 {
			return "", fmt.Errorf("PDF stream Filter name is malformed")
		}
		return string(name), nil
	}
	skipTrivia()
	if i >= len(dictionary) {
		return nil, false, fmt.Errorf("PDF stream Filter value is missing")
	}
	var names []string
	if dictionary[i] == '/' {
		name, err := parseName()
		if err != nil {
			return nil, false, err
		}
		names = append(names, name)
	} else if dictionary[i] == '[' {
		i++
		for {
			skipTrivia()
			if i >= len(dictionary) {
				return nil, false, fmt.Errorf("unterminated PDF stream Filter array")
			}
			if dictionary[i] == ']' {
				i++
				break
			}
			name, err := parseName()
			if err != nil {
				return nil, false, err
			}
			names = append(names, name)
		}
		if len(names) == 0 {
			return nil, false, fmt.Errorf("PDF stream Filter array is empty")
		}
	} else {
		return nil, false, fmt.Errorf("PDF stream Filter value is neither a name nor an array")
	}
	skipTrivia()
	if i < len(dictionary) && dictionary[i] != '/' && dictionary[i] != '>' {
		return nil, false, fmt.Errorf("unexpected data after PDF stream Filter value")
	}
	return names, true, nil
}

// pdfPageContentStreamForReferenceTest extracts and decodes a PDF page
// content stream, including the common FlateDecode filter used by references.
// decodePDFASCII85ForReferenceTest decodes a PDF ASCII85 stream while applying
// PDF whitespace rules (which are broader than encoding/ascii85's CR/LF handling).
// The PDF end-of-data marker is required; only PDF whitespace may follow it.
func decodePDFASCII85ForReferenceTest(encoded []byte) ([]byte, error) {
	const whitespace = "\x00\t\n\f\r "
	isWhitespace := func(value byte) bool {
		return strings.ContainsRune(whitespace, rune(value))
	}

	start := 0
	for start < len(encoded) && isWhitespace(encoded[start]) {
		start++
	}
	encoded = encoded[start:]
	if bytes.HasPrefix(encoded, []byte("<~")) {
		encoded = encoded[2:]
	}

	end := bytes.Index(encoded, []byte("~>"))
	if end < 0 {
		return nil, fmt.Errorf("missing ASCII85 end-of-data marker")
	}
	for _, value := range encoded[end+2:] {
		if !isWhitespace(value) {
			return nil, fmt.Errorf("non-whitespace data follows ASCII85 end-of-data marker")
		}
	}

	payload := make([]byte, 0, end)
	for _, value := range encoded[:end] {
		if !isWhitespace(value) {
			payload = append(payload, value)
		}
	}
	decoded := make([]byte, len(payload)*4/5+4)
	n, consumed, err := ascii85.Decode(decoded, payload, true)
	if err != nil {
		return nil, fmt.Errorf("decode ASCII85 payload: %w", err)
	}
	if consumed != len(payload) {
		return nil, fmt.Errorf("ASCII85 decoder consumed %d of %d payload bytes", consumed, len(payload))
	}
	return decoded[:n], nil
}

func pdfPageContentStreamForReferenceTest(t *testing.T, output []byte, objectNumber int) []byte {
	t.Helper()
	if objectNumber <= 0 {
		t.Fatalf("invalid PDF content object number %d", objectNumber)
	}
	header := []byte(fmt.Sprintf("%d 0 obj\n", objectNumber))
	objectAt := bytes.Index(output, header)
	if objectAt < 0 {
		t.Fatalf("PDF content object %d not found", objectNumber)
	}
	bodyStart := objectAt + len(header)
	bodyEnd := bytes.Index(output[bodyStart:], []byte("\nendobj"))
	if bodyEnd < 0 {
		t.Fatalf("PDF content object %d has no endobj marker", objectNumber)
	}
	body := output[bodyStart : bodyStart+bodyEnd]
	streamAt, err := findPDFStreamKeywordContext(nil, body)
	if err != nil {
		t.Fatalf("locate PDF content object %d stream keyword: %v", objectNumber, err)
	}
	if streamAt == 0 || (body[streamAt-1] != '\n' && body[streamAt-1] != '\r') {
		t.Fatalf("PDF content object %d has no stream line boundary", objectNumber)
	}
	dictionaryEnd := streamAt - 1
	if body[streamAt-1] == '\n' && dictionaryEnd > 0 && body[dictionaryEnd-1] == '\r' {
		dictionaryEnd--
	}
	streamStart := streamAt + len("stream")
	if streamStart >= len(body) {
		t.Fatalf("PDF content object %d stream has no end-of-line marker", objectNumber)
	}
	switch body[streamStart] {
	case '\r':
		streamStart++
		if streamStart < len(body) && body[streamStart] == '\n' {
			streamStart++
		}
	case '\n':
		streamStart++
	default:
		t.Fatalf("PDF content object %d stream keyword is not followed by an end-of-line marker", objectNumber)
	}
	streamLength, err := pdfDirectStreamLengthForReferenceTest(body[:dictionaryEnd])
	if err != nil || streamLength > len(body)-streamStart {
		t.Fatalf("parse PDF content object %d stream length: value=%d err=%v", objectNumber, streamLength, err)
	}
	if err := pdfStreamEndMarkerForReferenceTest(body, streamStart+streamLength); err != nil {
		t.Fatalf("validate PDF content object %d stream boundary: %v", objectNumber, err)
	}
	compressed := body[streamStart : streamStart+streamLength]
	filterNames, hasFilter, filterErr := pdfReferenceStreamFilterNames(body[:dictionaryEnd])
	if filterErr != nil {
		t.Fatalf("parse PDF content object %d stream filter: %v", objectNumber, filterErr)
	}
	decoded := append([]byte(nil), compressed...)
	if !hasFilter {
		return decoded
	}
	for _, filterName := range filterNames {
		switch filterName {
		case "ASCII85Decode":
			ascii85Decoded, decodeErr := decodePDFASCII85ForReferenceTest(decoded)
			if decodeErr != nil {
				t.Fatalf("decode PDF content object %d ASCII85 stream: %v", objectNumber, decodeErr)
			}
			decoded = ascii85Decoded
		case "FlateDecode":
			compressedReader := bytes.NewReader(decoded)
			reader, err := zlib.NewReader(compressedReader)
			if err != nil {
				t.Fatalf("open PDF content object %d FlateDecode stream: %v", objectNumber, err)
			}
			flateDecoded, readErr := io.ReadAll(reader)
			closeErr := reader.Close()
			if readErr != nil {
				t.Fatalf("decode PDF content object %d FlateDecode stream: %v", objectNumber, readErr)
			}
			if closeErr != nil {
				t.Fatalf("close PDF content object %d FlateDecode stream: %v", objectNumber, closeErr)
			}
			if compressedReader.Len() != 0 {
				t.Fatalf("PDF content object %d FlateDecode stream has %d trailing bytes", objectNumber, compressedReader.Len())
			}
			decoded = flateDecoded
		default:
			t.Fatalf("PDF content object %d uses unsupported stream filter %q", objectNumber, filterName)
		}
	}
	return decoded
}

func TestPDFDirectStreamLengthForReferenceTest(t *testing.T) {
	for _, test := range []struct {
		name string
		dict string
		want int
		ok   bool
	}{
		{name: "length-before-filter", dict: "<< /Length 123 /Filter /FlateDecode >>", want: 123, ok: true},
		{name: "length-after-filter", dict: "<< /Filter /FlateDecode /Length 456 >>", want: 456, ok: true},
		{name: "escaped-length-key", dict: "<< /Len#67th 31 >>", want: 31, ok: true},
		{name: "escaped-length-key-mixed-hex-case", dict: "<< /L#65n#67th 32 >>", want: 32, ok: true},
		{name: "length-key-after-all-pdf-whitespace", dict: "<< /Length\x00\x0c\t\r\n 33 >>", want: 33, ok: true},
		{name: "escaped-duplicate-length-key", dict: "<< /Length 7 /Len#67th 8 >>"},
		{name: "length-adjacent-to-close", dict: "<< /Length 7>>", want: 7, ok: true},
		{name: "length-adjacent-to-next-key", dict: "<< /Length 7/Filter /FlateDecode >>", want: 7, ok: true},
		{name: "length-key-after-commented-key", dict: "<< % /Length 99\n /Length 7 >>", want: 7, ok: true},
		{name: "comment-between-length-key-and-value", dict: "<< /Length % stream size\n 34 >>", want: 34, ok: true},
		{name: "comment-between-length-value-and-next-key", dict: "<< /Length 35 % stream size\r\n /Filter /FlateDecode >>", want: 35, ok: true},
		{name: "comments-around-length-value", dict: "<< /Length % before\n 36 % after\n /Filter /FlateDecode >>", want: 36, ok: true},
		{name: "indirect-reference-with-comment", dict: "<< /Length 12 % indirect\n 0 R >>"},
		{name: "length-key-ignores-literal-and-hex-text", dict: "<< /Note (/Length 99) /Hex <2f4c656e677468> /Length 7 >>", want: 7, ok: true},
		{name: "length-key-ignores-nested-literal-string", dict: "<< /Note (outer (nested /Length 99) tail) /Length 7 >>", want: 7, ok: true},
		{name: "length-key-ignores-escaped-close-parenthesis", dict: "<< /Note (escaped \\) /Length 99) /Length 7 >>", want: 7, ok: true},
		{name: "length-key-ignores-nested-dictionary", dict: "<< /Nested << /Length 99 >> /Length 7 >>", want: 7, ok: true},
		{name: "length-key-ignores-array-name", dict: "<< /Values [/Length 99] /Length 7 >>", want: 7, ok: true},
		{name: "duplicate-length", dict: "<< /Length 7 /Length 8 >>"},
		{name: "indirect-reference", dict: "<< /Length 12 0 R >>"},
		{name: "negative", dict: "<< /Length -1 >>"},
		{name: "fractional", dict: "<< /Length 1.5 >>"},
		{name: "missing-value", dict: "<< /Length /Filter /FlateDecode >>"},
		{name: "missing-key", dict: "<< /Filter /FlateDecode >>"},
		{name: "overflow", dict: "<< /Length 999999999999999999999999 >>"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, err := pdfDirectStreamLengthForReferenceTest([]byte(test.dict))
			if test.ok {
				if err != nil || got != test.want {
					t.Fatalf("parsed Length = %d, %v; want %d, nil", got, err, test.want)
				}
			} else if err == nil {
				t.Fatalf("accepted invalid direct Length %q as %d", test.dict, got)
			}
		})
	}
}

func TestPDFStreamEndMarkerForReferenceTest(t *testing.T) {
	for _, test := range []struct {
		name string
		body string
		ok   bool
	}{
		{name: "LF", body: "data\nendstream", ok: true},
		{name: "CRLF", body: "data\r\nendstream", ok: true},
		{name: "CR", body: "data\rendstream", ok: true},
		{name: "trailing PDF whitespace", body: "data\nendstream \t\r", ok: true},
		{name: "trailing bytes", body: "data\nextra\nendstream"},
		{name: "missing EOL", body: "dataendstream"},
		{name: "missing marker", body: "data\nendobj"},
		{name: "trailing marker bytes", body: "data\nendstreamx"},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := pdfStreamEndMarkerForReferenceTest([]byte(test.body), len("data"))
			if test.ok && err != nil {
				t.Fatalf("valid stream boundary rejected: %v", err)
			}
			if !test.ok && err == nil {
				t.Fatal("invalid stream boundary accepted")
			}
		})
	}
}

func TestPDFReferenceStreamFilterNames(t *testing.T) {
	for _, test := range []struct {
		name       string
		dictionary string
		want       []string
		found      bool
		ok         bool
	}{
		{name: "no filter", dictionary: "<< /Length 3 >>", ok: true},
		{name: "FlateDecode", dictionary: "<< /Filter /FlateDecode /Length 3 >>", want: []string{"FlateDecode"}, found: true, ok: true},
		{name: "escaped FlateDecode name", dictionary: "<< /Filter /Flate#44ecode /Length 3 >>", want: []string{"FlateDecode"}, found: true, ok: true},
		{name: "comment between key and value", dictionary: "<< /Filter % comment\n /FlateDecode /Length 3 >>", want: []string{"FlateDecode"}, found: true, ok: true},
		{name: "ordered filter array", dictionary: "<< /Filter [/ASCII85Decode /FlateDecode] /Length 3 >>", want: []string{"ASCII85Decode", "FlateDecode"}, found: true, ok: true},
		{name: "filter array with comments and escaped names", dictionary: "<< /Filter [ % first\n /ASCII85#44ecode\t/FlateDecode ] /Length 3 >>", want: []string{"ASCII85Decode", "FlateDecode"}, found: true, ok: true},
		{name: "decoys are ignored", dictionary: "<< /Note (/Filter /DCTDecode) /Nested << /Filter /DCTDecode >> % /Filter /DCTDecode\n /Length 3 >>", ok: true},
		{name: "duplicate top-level filters", dictionary: "<< /Filter /FlateDecode /Filter /DCTDecode /Length 3 >>"},
		{name: "empty filter array", dictionary: "<< /Filter [] /Length 3 >>"},
		{name: "non-name filter array member", dictionary: "<< /Filter [/FlateDecode 12] /Length 3 >>"},
		{name: "unterminated filter array", dictionary: "<< /Filter [/FlateDecode /ASCII85Decode /Length 3 >>"},
		{name: "non-name filter is rejected", dictionary: "<< /Filter 12 /Length 3 >>"},
		{name: "malformed dictionary is rejected", dictionary: "<< /Filter /FlateDecode /Length 3"},
	} {
		t.Run(test.name, func(t *testing.T) {
			got, found, err := pdfReferenceStreamFilterNames([]byte(test.dictionary))
			if test.ok {
				if err != nil || !reflect.DeepEqual(got, test.want) || found != test.found {
					t.Fatalf("filters = %v, found=%v, err=%v; want %v, found=%v, nil", got, found, err, test.want, test.found)
				}
			} else if err == nil {
				t.Fatalf("accepted invalid stream filter dictionary %q as %v", test.dictionary, got)
			}
		})
	}
}

func TestPDFPageContentStreamForReferenceTestIgnoresStreamTextInDictionaryValues(t *testing.T) {
	for _, test := range []struct {
		name   string
		prefix string
	}{
		{name: "literal-string", prefix: "<< /Note (text before\nstream\ntext after) /Length %d >>\n"},
		{name: "comment-after-dictionary", prefix: "<< /Length %d >>\n%% stream\n"},
		{name: "filter-text-in-literal-string", prefix: "<< /Note (/Filter /DCTDecode) /Length %d >>\n"},
		{name: "filter-text-in-comment", prefix: "<< /Length %d %% /Filter /DCTDecode\n>>\n"},
		{name: "filter-text-in-nested-dictionary", prefix: "<< /Nested << /Filter /DCTDecode >> /Length %d >>\n"},
	} {
		t.Run(test.name, func(t *testing.T) {
			data := []byte("q Q")
			var pdf bytes.Buffer
			if _, err := fmt.Fprintf(&pdf, "7 0 obj\n"+test.prefix+"stream\n", len(data)); err != nil {
				t.Fatalf("write content object header: %v", err)
			}
			if _, err := pdf.Write(data); err != nil {
				t.Fatalf("write content stream: %v", err)
			}
			if _, err := pdf.WriteString("\nendstream\nendobj\n"); err != nil {
				t.Fatalf("finish content object: %v", err)
			}
			if got := pdfPageContentStreamForReferenceTest(t, pdf.Bytes(), 7); !bytes.Equal(got, data) {
				t.Fatalf("content stream = %q; want %q", got, data)
			}
		})
	}
}

func TestDecodePDFASCII85ForReferenceTest(t *testing.T) {
	encoded := make([]byte, ascii85.MaxEncodedLen(5))
	n := ascii85.Encode(encoded, []byte("hello"))
	valid := append([]byte("<~"), encoded[:n]...)
	valid = append(valid, '~', '>', '\t', '\n')
	got, err := decodePDFASCII85ForReferenceTest(valid)
	if err != nil {
		t.Fatalf("decode valid ASCII85 with PDF whitespace: %v", err)
	}
	if !bytes.Equal(got, []byte("hello")) {
		t.Fatalf("decoded ASCII85 = %q, want hello", got)
	}

	for _, test := range []struct {
		name string
		data []byte
	}{
		{name: "missing end marker", data: append([]byte(nil), encoded[:n]...)},
		{name: "non-whitespace after end marker", data: append(append(append([]byte(nil), encoded[:n]...), '~', '>'), 'x')},
	} {
		t.Run(test.name, func(t *testing.T) {
			if _, err := decodePDFASCII85ForReferenceTest(test.data); err == nil {
				t.Fatal("malformed ASCII85 stream was accepted")
			}
		})
	}
}

func TestPDFPageContentStreamForReferenceTestDecodesFlateAndPreservesPlainStreams(t *testing.T) {
	want := []byte("q 12 0 0 12 0 0 cm /Im0 Do Q")
	var compressed bytes.Buffer
	writer := zlib.NewWriter(&compressed)
	if _, err := writer.Write(want); err != nil {
		t.Fatalf("compress PDF content fixture: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("finish PDF content fixture: %v", err)
	}
	for _, test := range []struct {
		name string
		dict string
		data []byte
		eol  string
	}{
		{name: "plain-LF", dict: "/Length %d", data: want, eol: "\n"},
		{name: "plain-CRLF", dict: "/Length %d", data: want, eol: "\r\n"},
		{name: "plain-CR", dict: "/Length %d", data: want, eol: "\r"},
		{name: "escaped-FlateDecode-LF", dict: "/Length %d /Filter /Flate#44ecode", data: compressed.Bytes(), eol: "\n"},
		{name: "ASCII85Decode-FlateDecode-array-LF", dict: "/Length %d /Filter [/ASCII85Decode /FlateDecode]", data: func() []byte { encoded := make([]byte, ascii85.MaxEncodedLen(compressed.Len())); n := ascii85.Encode(encoded, compressed.Bytes()); return append(encoded[:n], '~', '>') }(), eol: "\n"},
		{name: "ASCII85Decode-FlateDecode-array-PDF-whitespace", dict: "/Length %d /Filter [/ASCII85Decode /FlateDecode]", data: func() []byte {
			encoded := make([]byte, ascii85.MaxEncodedLen(compressed.Len()))
			n := ascii85.Encode(encoded, compressed.Bytes())
			payload := append([]byte(nil), encoded[:n]...)
			if len(payload) > 4 {
				payload = append(payload[:4], append([]byte(" \t\f\x00\r\n"), payload[4:]...)...)
			}
			return append(payload, '~', '>')
		}(), eol: "\n"},
		{name: "FlateDecode-LF", dict: "/Length %d /Filter /FlateDecode", data: compressed.Bytes(), eol: "\n"},
		{name: "FlateDecode-CRLF", dict: "/Length %d /Filter /FlateDecode", data: compressed.Bytes(), eol: "\r\n"},
		{name: "FlateDecode-CR", dict: "/Length %d /Filter /FlateDecode", data: compressed.Bytes(), eol: "\r"},
	} {
		t.Run(test.name, func(t *testing.T) {
			var pdf bytes.Buffer
			if _, err := fmt.Fprintf(&pdf, "7 0 obj\n<< "+test.dict+" >>\nstream"+test.eol, len(test.data)); err != nil {
				t.Fatalf("write content object header: %v", err)
			}
			if _, err := pdf.Write(test.data); err != nil {
				t.Fatalf("write content object stream: %v", err)
			}
			if _, err := pdf.WriteString(test.eol+"endstream\nendobj\n"); err != nil {
				t.Fatalf("finish content object: %v", err)
			}
			if got := pdfPageContentStreamForReferenceTest(t, pdf.Bytes(), 7); !bytes.Equal(got, want) {
				t.Fatalf("decoded content = %q; want %q", got, want)
			}
		})
	}
}

// indexEPSPDFReferences indexes PDF filenames by a case-insensitive stem.
// Duplicate stems are rejected so corpus pairing never depends on directory order.

type pdfRasterDifference struct {
	width             int
	height            int
	meanAbsoluteError float64
	exactPixelRatio   float64
}

func rasterizePDFPageWithPoppler(t *testing.T, pdftoppm, pdfPath, outputPrefix string) image.Image {
	t.Helper()
	command := exec.Command(pdftoppm, "-f", "1", "-l", "1", "-singlefile", "-scale-to", "512", "-png", pdfPath, outputPrefix)
	output, err := command.CombinedOutput()
	if err != nil {
		t.Fatalf("pdftoppm rasterize %q: %v; output: %s", pdfPath, err, strings.TrimSpace(string(output)))
	}
	pngPath := outputPrefix + ".png"
	file, err := os.Open(pngPath)
	if err != nil {
		t.Fatalf("open Poppler raster %q: %v", pngPath, err)
	}
	defer file.Close()
	decoded, err := png.Decode(file)
	if err != nil {
		t.Fatalf("decode Poppler raster %q: %v", pngPath, err)
	}
	return decoded
}

func comparePDFRasterPixels(reference, generated image.Image) (pdfRasterDifference, error) {
	referenceBounds := reference.Bounds()
	generatedBounds := generated.Bounds()
	if referenceBounds.Dx() != generatedBounds.Dx() || referenceBounds.Dy() != generatedBounds.Dy() {
		return pdfRasterDifference{}, fmt.Errorf("raster dimensions differ: reference=%dx%d generated=%dx%d",
			referenceBounds.Dx(), referenceBounds.Dy(), generatedBounds.Dx(), generatedBounds.Dy())
	}
	if referenceBounds.Empty() {
		return pdfRasterDifference{}, fmt.Errorf("raster images have empty bounds")
	}
	var absoluteDifference uint64
	var exactPixels uint64
	pixelCount := uint64(referenceBounds.Dx()) * uint64(referenceBounds.Dy())
	for y := 0; y < referenceBounds.Dy(); y++ {
		for x := 0; x < referenceBounds.Dx(); x++ {
			referenceColor := color.NRGBAModel.Convert(reference.At(referenceBounds.Min.X+x, referenceBounds.Min.Y+y)).(color.NRGBA)
			generatedColor := color.NRGBAModel.Convert(generated.At(generatedBounds.Min.X+x, generatedBounds.Min.Y+y)).(color.NRGBA)
			if referenceColor.R == generatedColor.R && referenceColor.G == generatedColor.G &&
				referenceColor.B == generatedColor.B && referenceColor.A == generatedColor.A {
				exactPixels++
			}
			for _, difference := range []int{
				int(referenceColor.R) - int(generatedColor.R),
				int(referenceColor.G) - int(generatedColor.G),
				int(referenceColor.B) - int(generatedColor.B),
				int(referenceColor.A) - int(generatedColor.A),
			} {
				if difference < 0 {
					difference = -difference
				}
				absoluteDifference += uint64(difference)
			}
		}
	}
	channelCount := float64(pixelCount) * 4
	return pdfRasterDifference{
		width:             referenceBounds.Dx(),
		height:            referenceBounds.Dy(),
		meanAbsoluteError: float64(absoluteDifference) / channelCount,
		exactPixelRatio:   float64(exactPixels) / float64(pixelCount),
	}, nil
}

func TestComparePDFRasterPixels(t *testing.T) {
	t.Run("identical images", func(t *testing.T) {
		reference := image.NewNRGBA(image.Rect(0, 0, 2, 1))
		reference.SetNRGBA(0, 0, color.NRGBA{R: 10, G: 20, B: 30, A: 255})
		reference.SetNRGBA(1, 0, color.NRGBA{R: 40, G: 50, B: 60, A: 255})
		got, err := comparePDFRasterPixels(reference, reference)
		if err != nil {
			t.Fatalf("compare identical rasters: %v", err)
		}
		if got.width != 2 || got.height != 1 || got.meanAbsoluteError != 0 || got.exactPixelRatio != 1 {
			t.Fatalf("identical raster comparison = %+v, want 2x1, zero error, and 100%% exact pixels", got)
		}
	})
	t.Run("channel differences", func(t *testing.T) {
		reference := image.NewNRGBA(image.Rect(0, 0, 1, 1))
		generated := image.NewNRGBA(image.Rect(0, 0, 1, 1))
		reference.SetNRGBA(0, 0, color.NRGBA{R: 10, G: 20, B: 30, A: 255})
		generated.SetNRGBA(0, 0, color.NRGBA{R: 14, G: 20, B: 30, A: 255})
		got, err := comparePDFRasterPixels(reference, generated)
		if err != nil {
			t.Fatalf("compare different rasters: %v", err)
		}
		if got.meanAbsoluteError != 1 || got.exactPixelRatio != 0 {
			t.Fatalf("different raster comparison = %+v, want mean error 1 and 0%% exact pixels", got)
		}
	})
	t.Run("different dimensions", func(t *testing.T) {
		reference := image.NewNRGBA(image.Rect(0, 0, 1, 1))
		generated := image.NewNRGBA(image.Rect(0, 0, 2, 1))
		if _, err := comparePDFRasterPixels(reference, generated); err == nil {
			t.Fatal("different raster dimensions were accepted")
		}
	})
}

func TestRenderPSamplesPDFVisualReferenceDiagnostics(t *testing.T) {
	pdftoppm, err := exec.LookPath("pdftoppm")
	if err != nil {
		t.Skip("Poppler pdftoppm is unavailable; install poppler-utils to run PDF visual-reference diagnostics")
	}
	const corpusDir = "../eps/ps-samples"
	const maxVisualSamples = 6
	entries, err := os.ReadDir(corpusDir)
	if err != nil {
		t.Fatalf("read PostScript sample corpus directory %q: %v", corpusDir, err)
	}
	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	pdfReferences, err := indexEPSPDFReferences(names)
	if err != nil {
		t.Fatalf("index PostScript sample PDF references: %v", err)
	}

	type candidate struct {
		stem          string
		sourcePath    string
		referencePath string
	}
	var candidates []candidate
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".eps") {
			continue
		}
		stem := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		pdfName, exists := pdfReferences[strings.ToLower(stem)]
		if !exists {
			continue
		}
		sourcePath := filepath.Join(corpusDir, entry.Name())
		source, readErr := os.ReadFile(sourcePath)
		if readErr != nil {
			t.Fatalf("read EPS candidate %q: %v", sourcePath, readErr)
		}
		info, parseErr := document.Parse(source)
		if parseErr != nil {
			t.Fatalf("parse EPS candidate %q: %v", sourcePath, parseErr)
		}
		bounds, ok := info.PageBounds()
		if !ok || bounds.Width() <= 0 || bounds.Height() <= 0 {
			t.Fatalf("EPS candidate %q has invalid page bounds %v", sourcePath, bounds)
		}
		referencePath := filepath.Join(corpusDir, pdfName)
		reference, readErr := os.ReadFile(referencePath)
		if readErr != nil {
			t.Fatalf("read PDF reference candidate %q: %v", referencePath, readErr)
		}
		referenceWidth, referenceHeight, geometryErr := pdfMediaBoxSize(reference)
		if geometryErr != nil {
			t.Fatalf("read PDF reference candidate %q MediaBox: %v", referencePath, geometryErr)
		}
		// Larger print/layout pages remain in structural coverage but are not
		// scaled or cropped into misleading visual comparisons.
		const geometryTolerance = 0.01
		if math.Abs(referenceWidth-bounds.Width()) > geometryTolerance ||
			math.Abs(referenceHeight-bounds.Height()) > geometryTolerance {
			continue
		}
		candidates = append(candidates, candidate{
			stem:          stem,
			sourcePath:    sourcePath,
			referencePath: referencePath,
		})
	}
	if len(candidates) == 0 {
		t.Skip("no same-name EPS/PDF references have matching physical page dimensions for an unambiguous raster comparison")
	}
	indices := evenlySpacedEPSPDFSampleIndices(len(candidates), maxVisualSamples)
	tempDir := t.TempDir()
	compared := 0
	for _, index := range indices {
		sample := candidates[index]
		t.Run(sample.stem, func(t *testing.T) {
			source, err := os.ReadFile(sample.sourcePath)
			if err != nil {
				t.Fatalf("read EPS source: %v", err)
			}
			var generated bytes.Buffer
			if _, err := RenderPDF(source, &generated, Options{}); err != nil {
				t.Fatalf("render EPS to PDF: %v", err)
			}
			generatedPath := filepath.Join(tempDir, sample.stem+"-generated.pdf")
			referencePath := filepath.Join(tempDir, sample.stem+"-reference.pdf")
			if err := os.WriteFile(generatedPath, generated.Bytes(), 0o600); err != nil {
				t.Fatalf("write generated PDF: %v", err)
			}
			reference, err := os.ReadFile(sample.referencePath)
			if err != nil {
				t.Fatalf("read reference PDF: %v", err)
			}
			if err := os.WriteFile(referencePath, reference, 0o600); err != nil {
				t.Fatalf("write temporary reference PDF: %v", err)
			}
			referenceImage := rasterizePDFPageWithPoppler(t, pdftoppm, referencePath, filepath.Join(tempDir, sample.stem+"-reference"))
			generatedImage := rasterizePDFPageWithPoppler(t, pdftoppm, generatedPath, filepath.Join(tempDir, sample.stem+"-generated"))
			difference, err := comparePDFRasterPixels(referenceImage, generatedImage)
			if err != nil {
				t.Logf("visual comparison unavailable for %s: %v", sample.stem, err)
				return
			}
			compared++
			t.Logf("PDF visual baseline %s: %dx%d, mean absolute RGBA error %.4f/255, exact pixels %.2f%%",
				sample.stem, difference.width, difference.height, difference.meanAbsoluteError, difference.exactPixelRatio*100)
		})
	}
	t.Logf("measured %d of %d selected same-page-size EPS/PDF references with Poppler; no visual-equivalence threshold is enforced yet",
		compared, len(indices))
}

func indexEPSPDFReferences(names []string) (map[string]string, error) {
	references := make(map[string]string)
	for _, name := range names {
		if !strings.EqualFold(filepath.Ext(name), ".pdf") {
			continue
		}
		stem := strings.TrimSuffix(name, filepath.Ext(name))
		key := strings.ToLower(stem)
		if previous, exists := references[key]; exists {
			return nil, fmt.Errorf("ambiguous same-name PDF references %q and %q", previous, name)
		}
		references[key] = name
	}
	return references, nil
}

// indexEPSSVGReferences indexes SVG filenames by a case-insensitive stem.
// Duplicate stems are rejected so corpus pairing never depends on directory order.
func indexEPSSVGReferences(names []string) (map[string]string, error) {
	references := make(map[string]string)
	for _, name := range names {
		if !strings.EqualFold(filepath.Ext(name), ".svg") {
			continue
		}
		stem := strings.TrimSuffix(name, filepath.Ext(name))
		key := strings.ToLower(stem)
		if previous, exists := references[key]; exists {
			return nil, fmt.Errorf("ambiguous same-name SVG references %q and %q", previous, name)
		}
		references[key] = name
	}
	return references, nil
}

// evenlySpacedEPSPDFSampleIndices returns at most maxSamples unique indices
// spanning the sorted candidate list. The first and last candidates are kept
// whenever more than one sample is requested.
func evenlySpacedEPSPDFSampleIndices(candidateCount, maxSamples int) []int {
	if candidateCount <= 0 || maxSamples <= 0 {
		return nil
	}
	sampleCount := candidateCount
	if sampleCount > maxSamples {
		sampleCount = maxSamples
	}
	indices := make([]int, sampleCount)
	if sampleCount == 1 {
		return indices
	}
	for index := range indices {
		indices[index] = index * (candidateCount - 1) / (sampleCount - 1)
	}
	return indices
}

func TestEvenlySpacedEPSPDFSampleIndices(t *testing.T) {
	tests := []struct {
		name           string
		candidateCount int
		maxSamples     int
		want           []int
	}{
		{name: "empty candidates", candidateCount: 0, maxSamples: 4},
		{name: "zero sample limit", candidateCount: 4, maxSamples: 0},
		{name: "negative sample limit", candidateCount: 4, maxSamples: -1},
		{name: "all candidates fit", candidateCount: 3, maxSamples: 4, want: []int{0, 1, 2}},
		{name: "single sample keeps first candidate", candidateCount: 9, maxSamples: 1, want: []int{0}},
		{name: "evenly spans larger corpus", candidateCount: 9, maxSamples: 4, want: []int{0, 2, 5, 8}},
		{name: "four of five remain unique", candidateCount: 5, maxSamples: 4, want: []int{0, 1, 2, 4}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := evenlySpacedEPSPDFSampleIndices(test.candidateCount, test.maxSamples)
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("sample indices = %v, want %v", got, test.want)
			}
			for index, candidate := range got {
				if candidate < 0 || candidate >= test.candidateCount {
					t.Fatalf("sample index %d = %d, outside candidate count %d", index, candidate, test.candidateCount)
				}
				if index > 0 && candidate <= got[index-1] {
					t.Fatalf("sample indices are not strictly increasing: %v", got)
				}
			}
		})
	}
}

func TestIndexEPSSVGReferences(t *testing.T) {
	t.Run("matches extension and stem case-insensitively", func(t *testing.T) {
		references, err := indexEPSSVGReferences([]string{"icon.EPS", "Icon.SVG", "ignored.pdf"})
		if err != nil {
			t.Fatalf("index EPS/SVG references: %v", err)
		}
		if got := references["icon"]; got != "Icon.SVG" {
			t.Fatalf("reference for icon = %q, want Icon.SVG", got)
		}
	})
	t.Run("rejects duplicate normalized stems", func(t *testing.T) {
		if _, err := indexEPSSVGReferences([]string{"icon.svg", "ICON.SVG"}); err == nil {
			t.Fatal("duplicate case-insensitive SVG stems were accepted")
		}
	})
	t.Run("ignores non-SVG files", func(t *testing.T) {
		references, err := indexEPSSVGReferences([]string{"icon.eps", "icon.pdf"})
		if err != nil {
			t.Fatalf("index non-SVG files: %v", err)
		}
		if len(references) != 0 {
			t.Fatalf("indexed references = %v, want none", references)
		}
	})
}

func TestIndexEPSPDFReferences(t *testing.T) {
	t.Run("matches extension and stem case-insensitively", func(t *testing.T) {
		references, err := indexEPSPDFReferences([]string{"icon.EPS", "Icon.PDF", "ignored.svg"})
		if err != nil {
			t.Fatalf("index EPS/PDF references: %v", err)
		}
		if got := references["icon"]; got != "Icon.PDF" {
			t.Fatalf("reference for icon = %q, want Icon.PDF", got)
		}
	})
	t.Run("rejects duplicate normalized stems", func(t *testing.T) {
		if _, err := indexEPSPDFReferences([]string{"icon.pdf", "ICON.PDF"}); err == nil {
			t.Fatal("duplicate case-insensitive PDF stems were accepted")
		}
	})
	t.Run("ignores non-PDF files", func(t *testing.T) {
		references, err := indexEPSPDFReferences([]string{"icon.eps", "icon.svg"})
		if err != nil {
			t.Fatalf("index non-PDF files: %v", err)
		}
		if len(references) != 0 {
			t.Fatalf("indexed references = %v, want none", references)
		}
	})
}

var svgPathNumberTokenPattern = regexp.MustCompile(`^[+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eE][+-]?[0-9]+)?`)

type svgPathDataParser struct {
	data string
	pos  int
}

func (parser *svgPathDataParser) skipWhitespace() {
	for parser.pos < len(parser.data) {
		switch parser.data[parser.pos] {
		case ' ', '\t', '\n', '\r', '\f':
			parser.pos++
		default:
			return
		}
	}
}

func (parser *svgPathDataParser) number() (float64, bool) {
	if parser.pos >= len(parser.data) {
		return 0, false
	}
	token := svgPathNumberTokenPattern.FindString(parser.data[parser.pos:])
	if token == "" {
		return 0, false
	}
	value, err := strconv.ParseFloat(token, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, false
	}
	parser.pos += len(token)
	return value, true
}

// separator consumes SVG comma-wsp or sign-separated adjacent numbers.
// It returns false when no legal separator is present.
func (parser *svgPathDataParser) separator() bool {
	start := parser.pos
	parser.skipWhitespace()
	hadWhitespace := parser.pos > start
	if parser.pos < len(parser.data) && parser.data[parser.pos] == ',' {
		parser.pos++
		parser.skipWhitespace()
		return true
	}
	if hadWhitespace {
		return true
	}
	if parser.pos < len(parser.data) && (parser.data[parser.pos] == '+' || parser.data[parser.pos] == '-') {
		return true
	}
	return false
}

func (parser *svgPathDataParser) optionalSeparator() {
	parser.skipWhitespace()
	if parser.pos < len(parser.data) && parser.data[parser.pos] == ',' {
		parser.pos++
		parser.skipWhitespace()
	}
}

func (parser *svgPathDataParser) arcFlag() (float64, bool) {
	if parser.pos >= len(parser.data) {
		return 0, false
	}
	switch parser.data[parser.pos] {
	case '0':
		parser.pos++
		return 0, true
	case '1':
		parser.pos++
		return 1, true
	default:
		return 0, false
	}
}

func svgPathCommandArity(command byte) (int, bool) {
	switch command {
	case 'M', 'm', 'L', 'l', 'T', 't':
		return 2, true
	case 'H', 'h', 'V', 'v':
		return 1, true
	case 'C', 'c':
		return 6, true
	case 'S', 's', 'Q', 'q':
		return 4, true
	case 'A', 'a':
		return 7, true
	case 'Z', 'z':
		return 0, true
	default:
		return 0, false
	}
}

// validSVGPathDrawingData parses SVG path command groups, operand counts,
// separators, finite values, and arc flags. A move-only path is not drawable.
func validSVGPathDrawingData(data string) bool {
	parser := svgPathDataParser{data: data}
	var command byte
	haveCommand := false
	drawing := false
	firstMoveGroup := false

	for {
		parser.skipWhitespace()
		if parser.pos == len(parser.data) {
			return drawing
		}
		if parser.data[parser.pos] == ',' {
			return false
		}
		if candidate := parser.data[parser.pos]; (candidate >= 'A' && candidate <= 'Z') || (candidate >= 'a' && candidate <= 'z') {
			if !haveCommand && candidate != 'M' && candidate != 'm' {
				return false
			}
			command = candidate
			parser.pos++
			if _, ok := svgPathCommandArity(command); !ok {
				return false
			}
			haveCommand = true
			firstMoveGroup = true
			if command == 'Z' || command == 'z' {
				continue
			}
			parser.skipWhitespace()
		} else if !haveCommand || command == 'Z' || command == 'z' {
			return false
		}

		arity, _ := svgPathCommandArity(command)
		if arity == 0 {
			return false
		}
		groupCount := 0
		for {
			values := make([]float64, arity)
			for index := range values {
				isArc := command == 'A' || command == 'a'
				if index > 0 {
					if isArc && (index == 3 || index == 4 || index == 5) {
						// SVG permits adjacent one-character arc flags and an
						// adjacent endpoint coordinate in compact path data.
						parser.optionalSeparator()
					} else if !parser.separator() {
						return false
					}
				}
				var value float64
				var ok bool
				if isArc && (index == 3 || index == 4) {
					value, ok = parser.arcFlag()
				} else {
					value, ok = parser.number()
				}
				if !ok {
					return false
				}
				values[index] = value
			}
			if command == 'A' || command == 'a' {
				if values[0] < 0 || values[1] < 0 ||
					(values[3] != 0 && values[3] != 1) ||
					(values[4] != 0 && values[4] != 1) {
					return false
				}
			}
			groupCount++
			if command != 'M' && command != 'm' {
				drawing = true
			} else if !firstMoveGroup {
				drawing = true
			}
			firstMoveGroup = false
			if command == 'M' {
				command = 'L'
			} else if command == 'm' {
				command = 'l'
			}

			beforeWhitespace := parser.pos
			parser.skipWhitespace()
			if parser.pos < len(parser.data) && parser.data[parser.pos] == ',' {
				parser.pos++
				parser.skipWhitespace()
				if parser.pos == len(parser.data) {
					return false
				}
				next := parser.data[parser.pos]
				if (next >= 'A' && next <= 'Z') || (next >= 'a' && next <= 'z') {
					return false
				}
				continue
			}
			if parser.pos == len(parser.data) {
				break
			}
			next := parser.data[parser.pos]
			if (next >= 'A' && next <= 'Z') || (next >= 'a' && next <= 'z') {
				break
			}
			if parser.pos > beforeWhitespace || next == '+' || next == '-' {
				continue
			}
			return false
		}
		if groupCount == 0 {
			return false
		}
	}
}
var (
	svgCoordinateNumberPattern = regexp.MustCompile(`(?i)^([+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eE][+-]?[0-9]+)?)(?:px|pt|pc|mm|cm|in|em|ex|%)?$`)
	svgPointsNumberPattern = regexp.MustCompile(`^[+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eE][+-]?[0-9]+)?`)
	svgPointsSeparatorPattern = regexp.MustCompile(`^(?:\s*,\s*|\s+)`)
)

// validSVGCoordinate accepts exactly one finite SVG coordinate number,
// optionally followed by a supported SVG length unit.
func validSVGCoordinate(data string) bool {
	value := strings.TrimSpace(data)
	match := svgCoordinateNumberPattern.FindStringSubmatch(value)
	if match == nil {
		return false
	}
	number, err := strconv.ParseFloat(match[1], 64)
	return err == nil && !math.IsNaN(number) && !math.IsInf(number, 0)
}

// validSVGPoints requires at least two complete coordinate pairs and rejects
// malformed separators, odd coordinate counts, and non-finite values.
func validSVGPoints(data string) bool {
	remaining := strings.TrimSpace(data)
	coordinateCount := 0
	for remaining != "" {
		if strings.Contains(strings.ToLower(remaining), "nan") || strings.Contains(strings.ToLower(remaining), "inf") {
			return false
		}
		location := svgPointsNumberPattern.FindStringIndex(remaining)
		if location == nil || location[0] != 0 {
			return false
		}
		value, err := strconv.ParseFloat(remaining[:location[1]], 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			return false
		}
		coordinateCount++
		remaining = remaining[location[1]:]
		if remaining == "" {
			break
		}
		separator := svgPointsSeparatorPattern.FindStringIndex(remaining)
		if separator == nil || separator[0] != 0 {
			return false
		}
		remaining = remaining[separator[1]:]
		if remaining == "" {
			return false
		}
	}
	return coordinateCount >= 4 && coordinateCount%2 == 0
}

// TestEPSRepositoryCorpusSVGReferenceCoverage verifies that every real EPS
// source has an unambiguous same-directory SVG reference, not only sampled pairs.
func validateEPSCorpusSVGReference(data []byte) error {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	rootSeen, drawableSeen := false, false
	textDepth := 0
	for {
		token, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("parse SVG XML: %w", err)
		}
		switch value := token.(type) {
		case xml.StartElement:
			if !rootSeen {
				if value.Name.Local != "svg" || value.Name.Space != "http://www.w3.org/2000/svg" {
					return fmt.Errorf("root element is {%s}%s; want SVG namespace root", value.Name.Space, value.Name.Local)
				}
				rootSeen = true
			}
			// Only elements in the SVG namespace represent SVG drawing primitives.
			// Foreign-namespace elements may reuse names such as "path" or "text"
			// but must not make an otherwise empty SVG reference appear drawable.
			if value.Name.Space != "http://www.w3.org/2000/svg" {
				continue
			}
			attributes := make(map[string]string, len(value.Attr))
			for _, attribute := range value.Attr {
				// SVG geometry attributes are unqualified. The href attribute
				// additionally permits the SVG 1.1 XLink namespace.
				if attribute.Name.Space == "" ||
					(attribute.Name.Space == "http://www.w3.org/1999/xlink" && attribute.Name.Local == "href") {
					attributes[attribute.Name.Local] = attribute.Value
				}
			}
			nonEmpty := func(name string) bool {
				return strings.TrimSpace(attributes[name]) != ""
			}
			positiveLength := func(name string) bool {
				value := strings.TrimSpace(attributes[name])
				if value == "" {
					return false
				}
				// Reject numeric zero and negative dimensions: these SVG shapes
				// have no visible area even though their attributes are present.
				// Preserve non-numeric CSS lengths (for example calc()) for
				// compatibility with references that use computed dimensions.
				lower := strings.ToLower(value)
				for _, unit := range []string{"px", "pt", "pc", "mm", "cm", "in", "em", "ex", "%"} {
					if strings.HasSuffix(lower, unit) {
						value = strings.TrimSpace(value[:len(value)-len(unit)])
						break
					}
				}
				number, err := strconv.ParseFloat(value, 64)
				if err != nil {
					// ParseFloat reports range errors for numeric dimensions that
					// underflow to zero or overflow to infinity. They are not
					// usable CSS expressions and must not count as visible shapes.
					if number == 0 || math.IsInf(number, 0) {
						return false
					}
					// Preserve non-numeric CSS lengths (for example calc()).
					return true
				}
				return number > 0 && !math.IsNaN(number) && !math.IsInf(number, 0)
			}
			switch value.Name.Local {
			case "path":
				pathData := strings.TrimSpace(attributes["d"])
				drawableSeen = drawableSeen || validSVGPathDrawingData(pathData)
			case "image", "use":
				drawableSeen = drawableSeen || nonEmpty("href")
			case "rect":
				drawableSeen = drawableSeen || (positiveLength("width") && positiveLength("height"))
			case "circle":
				drawableSeen = drawableSeen || positiveLength("r")
			case "ellipse":
				drawableSeen = drawableSeen || (positiveLength("rx") && positiveLength("ry"))
			case "line":
				lineCoordinatesValid := true
				for _, name := range []string{"x1", "y1", "x2", "y2"} {
					coordinate := strings.TrimSpace(attributes[name])
					if !validSVGCoordinate(coordinate) {
						lineCoordinatesValid = false
						break
					}
				}
				drawableSeen = drawableSeen || lineCoordinatesValid
			case "polyline", "polygon":
				points := strings.TrimSpace(attributes["points"])
				drawableSeen = drawableSeen || validSVGPoints(points)
			case "text":
				textDepth++
			}
		case xml.EndElement:
			if value.Name.Space == "http://www.w3.org/2000/svg" && value.Name.Local == "text" && textDepth > 0 {
				textDepth--
			}
		case xml.CharData:
			if textDepth > 0 && strings.TrimSpace(string(value)) != "" {
				drawableSeen = true
			}
		}
	}
	if !rootSeen {
		return fmt.Errorf("SVG document has no root element")
	}
	if !drawableSeen {
		return fmt.Errorf("SVG document has no drawable element with drawing data")
	}
	return nil
}

func TestValidateEPSCorpusSVGReference(t *testing.T) {
	t.Run("valid SVG", func(t *testing.T) {
		data := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><path d="M0 0L1 1"/></svg>`)
		if err := validateEPSCorpusSVGReference(data); err != nil {
			t.Fatalf("validate valid SVG: %v", err)
		}
	})
	t.Run("rejects malformed XML", func(t *testing.T) {
		if err := validateEPSCorpusSVGReference([]byte(`<svg xmlns="http://www.w3.org/2000/svg"><path>`)); err == nil {
			t.Fatal("malformed SVG XML was accepted")
		}
	})
	t.Run("rejects empty document", func(t *testing.T) {
		if err := validateEPSCorpusSVGReference(nil); err == nil || err.Error() != "SVG document has no root element" {
			t.Fatalf("empty SVG error = %v; want missing root error", err)
		}
	})
	t.Run("rejects non-SVG root", func(t *testing.T) {
		if err := validateEPSCorpusSVGReference([]byte(`<html xmlns="http://www.w3.org/1999/xhtml"><path/></html>`)); err == nil {
			t.Fatal("non-SVG root was accepted")
		}
	})
	t.Run("rejects empty artwork", func(t *testing.T) {
		if err := validateEPSCorpusSVGReference([]byte(`<svg xmlns="http://www.w3.org/2000/svg"><metadata/></svg>`)); err == nil {
			t.Fatal("SVG without drawable elements was accepted")
		}
	})
	t.Run("rejects drawable placeholders without geometry", func(t *testing.T) {
		for _, element := range []string{
			`<path/>`,
			`<image/>`,
			`<rect width="" height=""/>`,
				`<circle/>`,
			`<polygon points=" "/>`,
		} {
			data := []byte(`<svg xmlns="http://www.w3.org/2000/svg">` + element + `</svg>`)
			if err := validateEPSCorpusSVGReference(data); err == nil {
				t.Errorf("SVG placeholder %s was accepted without drawing data", element)
			}
		}
	})
	t.Run("rejects non-finite path coordinates", func(t *testing.T) {
		for _, pathData := range []string{
			"M0 0 LNaN 2",
			"M0 0 L+Infinity 2",
			"M0 0 L1e999 2",
			"M0 0 L-1e999 2",
		} {
			data := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><path d="` + pathData + `"/></svg>`)
			if err := validateEPSCorpusSVGReference(data); err == nil {
				t.Errorf("non-finite path data %q was accepted as drawable", pathData)
			}
		}
	})
	t.Run("rejects move-only path data without drawable segments", func(t *testing.T) {
		for _, pathData := range []string{"M0 0", "M0 0Z", "M0 0 M10 10"} {
			data := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><path d="` + pathData + `"/></svg>`)
			if err := validateEPSCorpusSVGReference(data); err == nil {
				t.Errorf("move-only path data %q was accepted as drawable", pathData)
			}
		}
	})

	t.Run("rejects malformed SVG path command groups", func(t *testing.T) {
		for _, pathData := range []string{
			"M0", "M0 0L1", "M0 0C1 2 3 4 5", "M0 0A1 1 0 2 0 3 4", "M0 0A1 1 0 0210 10", "M0 0A1 1 0 2010 10",
			"M0 0A-1 1 0 0 0 3 4", "M0 0L1,,2", "M0 0L1 2garbage",
			"L0 0", "Z M0 0L1 1", "M,0,0", "M0 0X1 2", "M0 0L1e 2", "M0 0L1.2.3 4", "M0 0L1 2,", "M0 0LNaN 2",
		} {
			if validSVGPathDrawingData(pathData) {
				t.Errorf("malformed SVG path data %q was accepted", pathData)
			}
		}
	})

	t.Run("accepts complete SVG path command families", func(t *testing.T) {
		for _, pathData := range []string{
			"M0 0L1 1", "M 0 0L 1 1", "M0 0 1 1", "M0,0,1,1", "M0 0H1V2", "M0 0C1 2 3 4 5 6",
			"M0 0S1 2 3 4", "M0 0Q1 2 3 4", "M0 0T1 2",
			"M0 0A1 1 0 0 1 3 4", "M0 0A1 1 0 0110 10", "M0 0A1 1 0 01-10-10", "M0 0l1-1", "M.5 .5L1. 2e1",
		} {
			if !validSVGPathDrawingData(pathData) {
				t.Errorf("valid SVG path data %q was rejected", pathData)
			}
		}
	})
	t.Run("rejects path and point data without numeric coordinates", func(t *testing.T) {
		for _, element := range []string{
			`<path d="garbage"/>`,
			`<path d="M L"/>`,
			`<polyline points="none"/>`,
			`<polygon points="x,y"/>`,
		} {
			data := []byte(`<svg xmlns="http://www.w3.org/2000/svg">` + element + `</svg>`)
			if err := validateEPSCorpusSVGReference(data); err == nil {
				t.Errorf("coordinate-free element %s was accepted as drawable", element)
			}
		}
	})
	t.Run("rejects non-finite line coordinates", func(t *testing.T) {
		for _, element := range []string{
			`<line x1="0" y1="0" x2="NaN" y2="2"/>`,
			`<line x1="0" y1="+Infinity" x2="2" y2="3"/>`,
			`<line x1="0" y1="1" x2="1e999" y2="3"/>`,
			`<line x1="-1e999" y1="0" x2="2" y2="3"/>`,
		} {
			data := []byte(`<svg xmlns="http://www.w3.org/2000/svg">` + element + `</svg>`)
			if err := validateEPSCorpusSVGReference(data); err == nil {
				t.Errorf("non-finite line %s was accepted as drawable", element)
			}
		}
	})
	t.Run("accepts finite line coordinates", func(t *testing.T) {
		for _, element := range []string{
			`<line x1="0" y1="0" x2="10" y2="20"/>`,
			`<line x1="-1.5" y1="2e-3" x2="+4.25" y2="-5E+1"/>`,
		} {
			data := []byte(`<svg xmlns="http://www.w3.org/2000/svg">` + element + `</svg>`)
			if err := validateEPSCorpusSVGReference(data); err != nil {
				t.Errorf("finite line %s was rejected: %v", element, err)
			}
		}
	})
	t.Run("rejects malformed line coordinate attributes", func(t *testing.T) {
		for _, element := range []string{
			`<line x1="0 1" y1="0" x2="2" y2="3"/>`,
			`<line x1="0" y1="1garbage" x2="2" y2="3"/>`,
			`<line x1="0" y1="1," x2="2" y2="3"/>`,
			`<line x1="0" y1="0" x2="2 3" y2="3"/>`,
			`<line x1="0" y1="0" x2="2" y2="3garbage"/>`,
		} {
			data := []byte(`<svg xmlns="http://www.w3.org/2000/svg">` + element + `</svg>`)
			if err := validateEPSCorpusSVGReference(data); err == nil {
				t.Errorf("malformed line coordinate element %s was accepted as drawable", element)
			}
		}
	})
	t.Run("accepts finite line coordinate lengths", func(t *testing.T) {
		for _, element := range []string{
			`<line x1="1px" y1="2pt" x2="3em" y2="4%"/>`,
			`<line x1="-1.5cm" y1="2e-3in" x2="+4.25" y2="-5E+1"/>`,
		} {
			data := []byte(`<svg xmlns="http://www.w3.org/2000/svg">` + element + `</svg>`)
			if err := validateEPSCorpusSVGReference(data); err != nil {
				t.Errorf("finite line coordinate lengths %s were rejected: %v", element, err)
			}
		}
	})
	t.Run("accepts finite scientific-notation path coordinates", func(t *testing.T) {
		data := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><path d="M1e-3 -2.5E+2 L3 4"/></svg>`)
		if err := validateEPSCorpusSVGReference(data); err != nil {
			t.Fatalf("finite path data was rejected: %v", err)
		}
	})
	t.Run("rejects non-finite polyline and polygon coordinates", func(t *testing.T) {
		for _, element := range []string{
			`<polyline points="0,0 NaN,2"/>`,
			`<polyline points="0,0 +Infinity,2"/>`,
			`<polygon points="0,0 1e999,2 2,0"/>`,
		} {
			data := []byte(`<svg xmlns="http://www.w3.org/2000/svg">` + element + `</svg>`)
			if err := validateEPSCorpusSVGReference(data); err == nil {
				t.Errorf("non-finite coordinate element %s was accepted as drawable", element)
			}
		}
	})
	t.Run("rejects malformed polyline and polygon coordinate lists", func(t *testing.T) {
		for _, element := range []string{
			`<polyline points="0,0 1"/>`,
			`<polygon points="0,0 1,1 2"/>`,
			`<polyline points="0,0;1,1"/>`,
			`<polygon points="0,0 1,1 2,2 3,3 4"/>`,
			`<polyline points="0,0 1e999,1"/>`,
			`<polygon points="0,0 -1e999,1"/>`,
		} {
			data := []byte(`<svg xmlns="http://www.w3.org/2000/svg">` + element + `</svg>`)
			if err := validateEPSCorpusSVGReference(data); err == nil {
				t.Errorf("malformed coordinate list %s was accepted as drawable", element)
			}
		}
	})
	t.Run("accepts finite polyline and polygon coordinates", func(t *testing.T) {
		for _, element := range []string{
			`<polyline points="0,0 1e-3,2.5 4,5"/>`,
			`<polygon points="-1.5,0 2,+3.25 4e2,-5"/>`,
			`<polyline points="1.,.5 2e+1,-3."/>`,
		} {
			data := []byte(`<svg xmlns="http://www.w3.org/2000/svg">` + element + `</svg>`)
			if err := validateEPSCorpusSVGReference(data); err != nil {
				t.Errorf("finite coordinate element %s was rejected: %v", element, err)
			}
		}
	})
	t.Run("rejects zero-area numeric shapes", func(t *testing.T) {
		for _, element := range []string{
			`<rect width="0" height="10"/>`,
			`<rect width="10px" height="0px"/>`,
			`<circle r="0"/>`,
			`<ellipse rx="4" ry="-1"/>`,
			`<rect width="1e-9999" height="10"/>`,
			`<rect width="1e9999" height="10"/>`,
			`<rect width="1e-9999px" height="10"/>`,
			`<rect width="1e9999pt" height="10"/>`,
			`<rect width="1e-9999%" height="10"/>`,
			`<rect width="1e9999em" height="10"/>`,
			`<circle r="1e-9999px"/>`,
			`<circle r="1e9999pt"/>`,
			`<ellipse rx="1e-9999em" ry="4"/>`,
			`<ellipse rx="3" ry="1e9999%"/>`,
		} {
			data := []byte(`<svg xmlns="http://www.w3.org/2000/svg">` + element + `</svg>`)
			if err := validateEPSCorpusSVGReference(data); err == nil {
				t.Errorf("zero-area shape %s was accepted as drawable", element)
			}
		}
	})
	t.Run("accepts positive numeric shape dimensions", func(t *testing.T) {
		for _, element := range []string{
			`<rect width="10" height="5"/>`,
			`<circle r="2.5px"/>`,
			`<ellipse rx="3" ry="4pt"/>`,
			`<rect width="calc(100% - 2px)" height="calc(50% + 1px)"/>`,
		} {
			data := []byte(`<svg xmlns="http://www.w3.org/2000/svg">` + element + `</svg>`)
			if err := validateEPSCorpusSVGReference(data); err != nil {
				t.Errorf("positive shape %s was rejected: %v", element, err)
			}
		}
	})
	t.Run("accepts text with non-whitespace content", func(t *testing.T) {
		data := []byte(`<svg xmlns="http://www.w3.org/2000/svg"><text>PostScript</text></svg>`)
		if err := validateEPSCorpusSVGReference(data); err != nil {
			t.Fatalf("validate text SVG: %v", err)
		}
	})
	t.Run("ignores drawing-like elements in foreign namespaces", func(t *testing.T) {
		data := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:foreign="urn:example:foreign"><foreign:path d="M0 0"/><foreign:text>not SVG artwork</foreign:text><metadata/></svg>`)
		if err := validateEPSCorpusSVGReference(data); err == nil {
			t.Fatal("foreign-namespace elements were accepted as SVG artwork")
		}
	})
	t.Run("accepts SVG artwork beside foreign metadata", func(t *testing.T) {
		data := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:foreign="urn:example:foreign"><foreign:metadata/><path d="M0 0"/></svg>`)
		if err := validateEPSCorpusSVGReference(data); err != nil {
			t.Fatalf("validate SVG with foreign metadata: %v", err)
		}
	})
	t.Run("ignores drawing data in foreign attribute namespaces", func(t *testing.T) {
		for _, element := range []string{
			`<path foreign:d="M0 0"/>`,
			`<image foreign:href="image.png"/>`,
			`<rect foreign:width="10" foreign:height="10"/>`,
		} {
			data := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:foreign="urn:example:foreign">` + element + `</svg>`)
			if err := validateEPSCorpusSVGReference(data); err == nil {
				t.Errorf("foreign attributes in %s were accepted as SVG drawing data", element)
			}
		}
	})
	t.Run("accepts XLink href for SVG images", func(t *testing.T) {
		data := []byte(`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink"><image xlink:href="image.png"/></svg>`)
		if err := validateEPSCorpusSVGReference(data); err != nil {
			t.Fatalf("validate SVG with XLink image href: %v", err)
		}
	})
}

func TestEPSRepositoryCorpusSVGReferenceCoverage(t *testing.T) {
	const corpusRoot = "../eps"

	namesByDirectory := make(map[string][]string)
	err := filepath.WalkDir(corpusRoot, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		ext := filepath.Ext(entry.Name())
		if strings.EqualFold(ext, ".eps") || strings.EqualFold(ext, ".svg") {
			directory := filepath.Dir(path)
			namesByDirectory[directory] = append(namesByDirectory[directory], entry.Name())
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk EPS corpus %q: %v", corpusRoot, err)
	}

	// These seven legacy reference files are known empty/incomplete placeholders.
	// Keep them explicit so new corrupt references still fail the corpus check.
	knownInvalidSVGReferences := map[string]struct {
		content string
		err     string
	}{
		"icons/filled/square-rounded-chevrons-left.svg": {content: "", err: "SVG document has no root element"},
		"icons/outline/file-diff.svg":                   {content: "", err: "SVG document has no root element"},
		"icons/outline/math-greater.svg":                {content: "", err: "SVG document has no root element"},
		"icons/outline/message-2-code.svg":              {content: "", err: "SVG document has no root element"},
		"icons/outline/photo-sensor-3.svg":              {content: "", err: "SVG document has no root element"},
		"icons/outline/refresh-off.svg":                 {content: "", err: "SVG document has no root element"},
		"ps-samples/00dingens__Postscript__Postscript-master__Optische1 Kopie.svg": {
			content: "<?xml version=\"1.0\" standalone=\"no\"?>\n",
			err:     "SVG document has no root element",
		},
	}
	seenKnownInvalid := make(map[string]bool, len(knownInvalidSVGReferences))
	var epsCount, svgPairCount, validSVGCount, invalidSVGCount int
	for directory, names := range namesByDirectory {
		references, err := indexEPSSVGReferences(names)
		if err != nil {
			t.Fatalf("index SVG references in %q: %v", directory, err)
		}
		for _, name := range names {
			if !strings.EqualFold(filepath.Ext(name), ".eps") {
				continue
			}
			epsCount++
			stem := strings.TrimSuffix(name, filepath.Ext(name))
			svgName, exists := references[strings.ToLower(stem)]
			if !exists {
				t.Errorf("EPS source %q has no same-directory SVG reference", filepath.Join(directory, name))
				continue
			}
			svgPath := filepath.Join(directory, svgName)
			svgData, err := os.ReadFile(svgPath)
			if err != nil {
				t.Errorf("read same-name SVG reference %q: %v", svgPath, err)
				continue
			}
			svgPairCount++
			relativePath, err := filepath.Rel(corpusRoot, svgPath)
			if err != nil {
				t.Fatalf("make SVG reference path relative to corpus: %v", err)
			}
			referenceKey := filepath.ToSlash(relativePath)
			validationErr := validateEPSCorpusSVGReference(svgData)
			if expected, knownInvalid := knownInvalidSVGReferences[referenceKey]; knownInvalid {
				// Git may check out text fixtures with CRLF on Windows. Compare the
				// canonical LF form so the allowlist pins repository content rather
				// than platform-specific working-tree line endings.
				canonicalSVGData := bytes.ReplaceAll(svgData, []byte("\r\n"), []byte("\n"))
				if !bytes.Equal(canonicalSVGData, []byte(expected.content)) {
					t.Errorf("known incomplete SVG reference %q content = %q; want exact tracked placeholder %q", svgPath, svgData, expected.content)
					continue
				}
				if validationErr == nil {
					t.Errorf("known incomplete SVG reference %q unexpectedly became valid; remove it from the exception list", svgPath)
					continue
				}
				if validationErr.Error() != expected.err {
					t.Errorf("known incomplete SVG reference %q error = %q; want %q", svgPath, validationErr, expected.err)
					continue
				}
				seenKnownInvalid[referenceKey] = true
				invalidSVGCount++
				continue
			}
			if validationErr != nil {
				t.Errorf("validate same-name SVG reference %q: %v", svgPath, validationErr)
				continue
			}
			validSVGCount++
		}
	}
	if epsCount == 0 {
		t.Fatal("no EPS sources found in repository corpus")
	}
	if svgPairCount != epsCount {
		t.Fatalf("same-name EPS/SVG pairs = %d; want one for each of %d EPS sources", svgPairCount, epsCount)
	}
	for referencePath := range knownInvalidSVGReferences {
		if !seenKnownInvalid[referencePath] {
			t.Errorf("known incomplete SVG reference %q was not encountered; remove the stale exception", referencePath)
		}
	}
	if invalidSVGCount != len(knownInvalidSVGReferences) {
		t.Fatalf("known incomplete SVG references = %d; want %d", invalidSVGCount, len(knownInvalidSVGReferences))
	}
	t.Logf("verified %d same-directory EPS/SVG pairs across %d directories: %d valid SVG references, %d explicitly tracked incomplete legacy placeholders",
		svgPairCount, len(namesByDirectory), validSVGCount, invalidSVGCount)
}

// epsSVGViewBoxAspectRatio validates a same-name SVG reference's viewBox and
// returns its positive width-to-height ratio. The ratio is useful for parser
// tests and diagnostics, but reference canvases are not assumed to match the
// EPS BoundingBox: they may preserve artwork outside the EPS page or a larger
// clipping viewport.
func epsSVGViewBoxAspectRatio(data []byte) (float64, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	for {
		token, err := decoder.Token()
		if err != nil {
			return 0, fmt.Errorf("read SVG root: %w", err)
		}
		start, ok := token.(xml.StartElement)
		if !ok {
			continue
		}
		if start.Name.Local != "svg" || start.Name.Space != "http://www.w3.org/2000/svg" {
			return 0, fmt.Errorf("root element is {%s}%s; want SVG namespace root", start.Name.Space, start.Name.Local)
		}
		for _, attribute := range start.Attr {
			if attribute.Name.Space != "" || attribute.Name.Local != "viewBox" {
				continue
			}
			fields := strings.Fields(strings.ReplaceAll(attribute.Value, ",", " "))
			compactSeparators := strings.Join(strings.Fields(attribute.Value), "")
			if len(fields) != 4 || strings.HasPrefix(compactSeparators, ",") ||
				strings.HasSuffix(compactSeparators, ",") || strings.Contains(compactSeparators, ",,") {
				return 0, fmt.Errorf("viewBox %q is not a valid four-number list", attribute.Value)
			}
			values := [4]float64{}
			for index, field := range fields {
				value, parseErr := strconv.ParseFloat(field, 64)
				if parseErr != nil || math.IsNaN(value) || math.IsInf(value, 0) {
					return 0, fmt.Errorf("viewBox %q contains invalid value %q", attribute.Value, field)
				}
				values[index] = value
			}
			if values[2] <= 0 || values[3] <= 0 {
				return 0, fmt.Errorf("viewBox %q has non-positive dimensions", attribute.Value)
			}
			aspectRatio := values[2] / values[3]
			if aspectRatio <= 0 || math.IsNaN(aspectRatio) || math.IsInf(aspectRatio, 0) {
				return 0, fmt.Errorf("viewBox %q has an unrepresentable aspect ratio", attribute.Value)
			}
			return aspectRatio, nil
		}
		return 0, fmt.Errorf("SVG root has no unqualified viewBox attribute")
	}
}

func TestEPSSVGViewBoxAspectRatio(t *testing.T) {
	tests := []struct {
		name string
		data string
		want float64
		wantErr bool
	}{
		{name: "space separated values", data: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="10 20 180 240"/>`, want: 0.75},
		{name: "comma separated values", data: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="10,20,180,240"/>`, want: 0.75},
		{name: "rejects missing viewBox", data: `<svg xmlns="http://www.w3.org/2000/svg"/>`, wantErr: true},
		{name: "rejects non-positive dimensions", data: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 10 0"/>`, wantErr: true},
		{name: "rejects non-finite dimensions", data: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 NaN 10"/>`, wantErr: true},
		{name: "rejects empty comma-separated values", data: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0,,0,10,10"/>`, wantErr: true},
		{name: "rejects overflowing aspect ratio", data: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1e308 1e-308"/>`, wantErr: true},
		{name: "rejects underflowing aspect ratio", data: `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 1e-308 1e308"/>`, wantErr: true},
		{name: "rejects non-SVG root", data: `<html xmlns="http://www.w3.org/1999/xhtml"/>`, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := epsSVGViewBoxAspectRatio([]byte(test.data))
			if test.wantErr {
				if err == nil {
					t.Fatal("expected viewBox validation error")
				}
				return
			}
			if err != nil {
				t.Fatalf("read viewBox aspect ratio: %v", err)
			}
			if math.Abs(got-test.want) > 1e-12 {
				t.Fatalf("viewBox aspect ratio = %.12f; want %.12f", got, test.want)
			}
		})
	}
}

// TestRenderEPSRepositoryCorpusPDFPageGeometry samples same-name EPS/PDF
// references from every EPS corpus directory and checks generated page bounds.
func TestRenderEPSRepositoryCorpusPDFPageGeometry(t *testing.T) {
	const corpusRoot = "../eps"
	const maxPairsPerDirectory = 5

	namesByDirectory := make(map[string][]string)
	err := filepath.WalkDir(corpusRoot, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		ext := filepath.Ext(entry.Name())
		if strings.EqualFold(ext, ".eps") || strings.EqualFold(ext, ".pdf") || strings.EqualFold(ext, ".svg") {
			directory := filepath.Dir(path)
			namesByDirectory[directory] = append(namesByDirectory[directory], entry.Name())
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk EPS corpus %q: %v", corpusRoot, err)
	}

	directories := make([]string, 0, len(namesByDirectory))
	for directory := range namesByDirectory {
		directories = append(directories, directory)
	}
	sort.Strings(directories)

	fixtures := make([]struct {
		name, sourcePath, referencePath, svgReferencePath string
	}, 0)
	directoriesWithPairs := 0
	for _, directory := range directories {
		names := namesByDirectory[directory]
		sort.Strings(names)
		pdfReferences, err := indexEPSPDFReferences(names)
		if err != nil {
			t.Fatalf("index PDF references in %q: %v", directory, err)
		}
		svgReferences, err := indexEPSSVGReferences(names)
		if err != nil {
			t.Fatalf("index SVG references in %q: %v", directory, err)
		}

		candidates := make([]struct {
			name, sourcePath, referencePath, svgReferencePath string
		}, 0)
		for _, name := range names {
			if !strings.EqualFold(filepath.Ext(name), ".eps") {
				continue
			}
			stem := strings.TrimSuffix(name, filepath.Ext(name))
			pdfName, exists := pdfReferences[strings.ToLower(stem)]
			if !exists {
				continue
			}
			sourcePath := filepath.Join(directory, name)
			referencePath := filepath.Join(directory, pdfName)
			svgName := svgReferences[strings.ToLower(stem)]
			svgReferencePath := ""
			if svgName != "" {
				svgReferencePath = filepath.Join(directory, svgName)
			}
			relativeName, err := filepath.Rel(corpusRoot, sourcePath)
			if err != nil {
				t.Fatalf("make corpus-relative EPS path for %q: %v", sourcePath, err)
			}
			candidates = append(candidates, struct {
				name, sourcePath, referencePath, svgReferencePath string
			}{name: filepath.ToSlash(relativeName), sourcePath: sourcePath, referencePath: referencePath, svgReferencePath: svgReferencePath})
		}
		if len(candidates) == 0 {
			continue
		}
		directoriesWithPairs++
		// Select evenly spaced, deterministic samples so every directory is
		// represented without turning the full repository corpus into a
		// thousands-of-renders test.
		for _, candidateIndex := range evenlySpacedEPSPDFSampleIndices(len(candidates), maxPairsPerDirectory) {
			fixtures = append(fixtures, candidates[candidateIndex])
		}
	}
	if len(fixtures) == 0 {
		t.Fatal("no same-name EPS/PDF pairs found in EPS corpus")
	}
	svgReferenceCount := 0
	for _, fixture := range fixtures {
		if fixture.svgReferencePath != "" {
			svgReferenceCount++
		}
	}
	t.Logf("rendering %d deterministic EPS/PDF samples (%d with same-name SVG references) across %d directories under %q",
		len(fixtures), svgReferenceCount, directoriesWithPairs, corpusRoot)

	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			source, err := os.ReadFile(fixture.sourcePath)
			if err != nil {
				t.Fatalf("read EPS source %q: %v", fixture.sourcePath, err)
			}
			reference, err := os.ReadFile(fixture.referencePath)
			if err != nil {
				t.Fatalf("read same-name PDF reference %q: %v", fixture.referencePath, err)
			}
			if !bytes.HasPrefix(reference, []byte("%PDF-")) {
				t.Fatalf("same-name PDF reference %q has no PDF signature", fixture.referencePath)
			}
			var svgReferenceData []byte
			if fixture.svgReferencePath != "" {
				var err error
				svgReferenceData, err = os.ReadFile(fixture.svgReferencePath)
				if err != nil {
					t.Fatalf("read same-name SVG reference %q: %v", fixture.svgReferencePath, err)
				}
				if err := validateEPSCorpusSVGReference(svgReferenceData); err != nil {
					t.Fatalf("validate same-name SVG reference %q: %v", fixture.svgReferencePath, err)
				}
			}

			info, err := document.Parse(source)
			if err != nil {
				t.Fatalf("parse EPS page bounds: %v", err)
			}
			bounds, ok := info.PageBounds()
			if !ok {
				t.Fatal("EPS source has no page bounds")
			}

			// Exercise the raster backend on the same real fixture as the PDF
			// backend. A successful PDF serialization alone does not prove that
			// the PostScript program produced visible raster output.
			surface, rasterInfo, err := Render(source, Options{})
			if err != nil {
				t.Fatalf("render EPS source to raster: %v", err)
			}
			if rasterInfo.Format != info.Format {
				t.Fatalf("raster render format = %v; parsed format = %v", rasterInfo.Format, info.Format)
			}
			if surface == nil || surface.Bounds().Empty() {
				t.Fatal("rendered EPS raster has empty bounds")
			}
			visiblePixels := 0
			for y := surface.Bounds().Min.Y; y < surface.Bounds().Max.Y; y++ {
				for x := surface.Bounds().Min.X; x < surface.Bounds().Max.X; x++ {
					if surface.RGBA().RGBAAt(x, y).A != 0 {
						visiblePixels++
					}
				}
			}
			if visiblePixels == 0 {
				t.Fatal("rendered EPS raster contains no visible pixels")
			}

			// Also exercise the public PNG encoder, not only the in-memory
			// raster surface. Decode the result to validate a real PNG stream.
			var pngOutput bytes.Buffer
			if _, err := RenderPNG(source, &pngOutput, Options{}); err != nil {
				t.Fatalf("encode EPS source as PNG: %v", err)
			}
			encodedImage, err := png.Decode(bytes.NewReader(pngOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode rendered EPS PNG: %v", err)
			}
			if encodedImage.Bounds().Empty() || encodedImage.Bounds().Size() != surface.Bounds().Size() {
				t.Fatalf("encoded PNG bounds = %v; raster surface bounds = %v", encodedImage.Bounds(), surface.Bounds())
			}

			// PNG is lossless: compare every decoded output pixel with the
			// in-memory raster surface, not just the encoded dimensions. PNG
			// coordinates start at zero even when the source image bounds do not.
			for y := surface.Bounds().Min.Y; y < surface.Bounds().Max.Y; y++ {
				for x := surface.Bounds().Min.X; x < surface.Bounds().Max.X; x++ {
					wantR, wantG, wantB, wantA := surface.RGBA().At(x, y).RGBA()
					pngX := encodedImage.Bounds().Min.X + x - surface.Bounds().Min.X
					pngY := encodedImage.Bounds().Min.Y + y - surface.Bounds().Min.Y
					gotR, gotG, gotB, gotA := encodedImage.At(pngX, pngY).RGBA()
					if gotR != wantR || gotG != wantG || gotB != wantB || gotA != wantA {
						t.Fatalf("PNG pixel at source (%d,%d) = (%d,%d,%d,%d); raster surface = (%d,%d,%d,%d)",
							x, y, gotR, gotG, gotB, gotA, wantR, wantG, wantB, wantA)
					}
				}
			}

			// JPEG is lossy, so validate the decoded dimensions and compare its
			// RGB samples against the raster after the encoder's white-background
			// compositing step. A bounded mean error catches blank/corrupt output
			// without assuming byte-for-byte or pixel-exact JPEG equivalence.
			var jpegOutput bytes.Buffer
			if _, err := RenderJPEG(source, &jpegOutput, 100, nil, Options{}); err != nil {
				t.Fatalf("encode EPS source as JPEG: %v", err)
			}
			encodedJPEG, err := jpeg.Decode(bytes.NewReader(jpegOutput.Bytes()))
			if err != nil {
				t.Fatalf("decode rendered EPS JPEG: %v", err)
			}
			if encodedJPEG.Bounds().Empty() || encodedJPEG.Bounds().Size() != surface.Bounds().Size() {
				t.Fatalf("encoded JPEG bounds = %v; raster surface bounds = %v", encodedJPEG.Bounds(), surface.Bounds())
			}
			var totalJPEGError uint64
			var jpegChannelSamples uint64
			for y := surface.Bounds().Min.Y; y < surface.Bounds().Max.Y; y++ {
				for x := surface.Bounds().Min.X; x < surface.Bounds().Max.X; x++ {
					sourcePixel := surface.RGBA().RGBAAt(x, y)
					// RGBAAt returns premultiplied channels. Composite those
					// channels over opaque white, matching RenderJPEG's default.
					wantR := uint32(sourcePixel.R) + 255 - uint32(sourcePixel.A)
					wantG := uint32(sourcePixel.G) + 255 - uint32(sourcePixel.A)
					wantB := uint32(sourcePixel.B) + 255 - uint32(sourcePixel.A)
					jpegX := encodedJPEG.Bounds().Min.X + x - surface.Bounds().Min.X
					jpegY := encodedJPEG.Bounds().Min.Y + y - surface.Bounds().Min.Y
					gotR, gotG, gotB, _ := encodedJPEG.At(jpegX, jpegY).RGBA()
					for _, pair := range [][2]uint32{
						{wantR, gotR >> 8},
						{wantG, gotG >> 8},
						{wantB, gotB >> 8},
					} {
						if pair[0] > pair[1] {
							totalJPEGError += uint64(pair[0] - pair[1])
						} else {
							totalJPEGError += uint64(pair[1] - pair[0])
						}
						jpegChannelSamples++
					}
				}
			}
			const maxMeanJPEGChannelError = 18.0
			meanJPEGChannelError := float64(totalJPEGError) / float64(jpegChannelSamples)
			if meanJPEGChannelError > maxMeanJPEGChannelError {
				t.Fatalf("JPEG mean RGB channel error = %.2f; want <= %.2f", meanJPEGChannelError, maxMeanJPEGChannelError)
			}

			// Validate the vector backend independently of raster and PDF output.
			// A well-formed SVG root alone is insufficient: require a positive
			// viewport and at least one drawable element for every raster-visible
			// corpus fixture.
			var svgOutput bytes.Buffer
			if _, err := RenderSVG(source, &svgOutput, Options{}); err != nil {
				t.Fatalf("render EPS source to SVG: %v", err)
			}
			if err := validateEPSCorpusSVGReference(svgOutput.Bytes()); err != nil {
				t.Fatalf("validate rendered EPS SVG: %v", err)
			}
			decoder := xml.NewDecoder(bytes.NewReader(svgOutput.Bytes()))
			var svgRootSeen bool
			var svgDrawableElements int
			for {
				token, err := decoder.Token()
				if err == io.EOF {
					break
				}
				if err != nil {
					t.Fatalf("parse rendered EPS SVG XML: %v", err)
				}
				start, ok := token.(xml.StartElement)
				if !ok {
					continue
				}
				if !svgRootSeen {
					if start.Name.Local != "svg" || start.Name.Space != "http://www.w3.org/2000/svg" {
						t.Fatalf("rendered SVG root = {%s}%s; want SVG namespace root", start.Name.Space, start.Name.Local)
					}
					svgRootSeen = true
					var width, height, viewBox string
					for _, attribute := range start.Attr {
						if attribute.Name.Space != "" {
							continue
						}
						switch attribute.Name.Local {
						case "width":
							width = attribute.Value
						case "height":
							height = attribute.Value
						case "viewBox":
							viewBox = attribute.Value
						}
					}
					var svgWidth, svgHeight float64
					if _, err := fmt.Sscan(width, &svgWidth); err != nil || svgWidth <= 0 || math.IsNaN(svgWidth) || math.IsInf(svgWidth, 0) {
						t.Fatalf("rendered SVG width = %q; want finite positive number (err %v)", width, err)
					}
					if _, err := fmt.Sscan(height, &svgHeight); err != nil || svgHeight <= 0 || math.IsNaN(svgHeight) || math.IsInf(svgHeight, 0) {
						t.Fatalf("rendered SVG height = %q; want finite positive number (err %v)", height, err)
					}
					const svgPageGeometryTolerance = 0.01
					if math.Abs(svgWidth-bounds.Width()) > svgPageGeometryTolerance ||
						math.Abs(svgHeight-bounds.Height()) > svgPageGeometryTolerance {
						t.Fatalf("rendered SVG viewport = %.4f x %.4f; EPS page bounds = %.4f x %.4f (tolerance %.4f)",
							svgWidth, svgHeight, bounds.Width(), bounds.Height(), svgPageGeometryTolerance)
					}
					var minX, minY, viewWidth, viewHeight float64
					if count, err := fmt.Sscan(viewBox, &minX, &minY, &viewWidth, &viewHeight); err != nil || count != 4 ||
						math.IsNaN(minX) || math.IsInf(minX, 0) || math.IsNaN(minY) || math.IsInf(minY, 0) ||
						viewWidth <= 0 || math.IsNaN(viewWidth) || math.IsInf(viewWidth, 0) ||
						viewHeight <= 0 || math.IsNaN(viewHeight) || math.IsInf(viewHeight, 0) ||
						math.Abs(viewWidth-svgWidth) > 0.001 || math.Abs(viewHeight-svgHeight) > 0.001 {
						t.Fatalf("rendered SVG viewBox = %q; want four finite values matching positive viewport %.4f x %.4f (count %d, err %v)",
							viewBox, svgWidth, svgHeight, count, err)
					}
					continue
				}
				if start.Name.Space != "http://www.w3.org/2000/svg" {
					continue
				}
				switch start.Name.Local {
				case "path", "text", "image", "rect", "circle", "ellipse", "line", "polyline", "polygon":
					svgDrawableElements++
				}
			}
			if !svgRootSeen {
				t.Fatal("rendered SVG has no root element")
			}
			if svgDrawableElements == 0 {
				t.Fatal("rendered SVG contains no drawable elements")
			}
			if fixture.svgReferencePath != "" {
				// A same-name reference may intentionally include artwork outside
				// the EPS BoundingBox (or preserve a larger clipping viewport).
				// Validate its own viewBox dimensions, but do not equate its canvas
				// aspect ratio with the EPS page geometry.
				if _, err := epsSVGViewBoxAspectRatio(svgReferenceData); err != nil {
					t.Fatalf("validate same-name SVG reference viewBox %q: %v", fixture.svgReferencePath, err)
				}
			}

			referenceWidth, referenceHeight, err := pdfMediaBoxSize(reference)
			if err != nil {
				t.Fatalf("read same-name PDF MediaBox: %v", err)
			}
			if referenceWidth <= 0 || referenceHeight <= 0 {
				t.Fatalf("same-name PDF reference MediaBox = %.4f x %.4f pt; want positive dimensions", referenceWidth, referenceHeight)
			}
			referenceContentsAt := bytes.Index(reference, []byte("/Contents "))
			if referenceContentsAt < 0 {
				t.Fatal("same-name PDF reference page has no content reference")
			}
			var referenceContentObject int
			if _, err := fmt.Sscanf(string(reference[referenceContentsAt:]), "/Contents %d 0 R", &referenceContentObject); err != nil || referenceContentObject <= 0 {
				t.Fatalf("parse same-name PDF reference content object reference: object=%d err=%v", referenceContentObject, err)
			}
			referenceContentStream := pdfPageContentStreamForReferenceTest(t, reference, referenceContentObject)
			if len(bytes.TrimSpace(referenceContentStream)) == 0 {
				t.Fatal("same-name PDF reference page content stream is empty")
			}
			var output bytes.Buffer
			if _, err := RenderPDF(source, &output, Options{}); err != nil {
				t.Fatalf("render EPS source to PDF: %v", err)
			}
			if !bytes.HasPrefix(output.Bytes(), []byte("%PDF-")) {
				t.Fatal("rendered PDF has no PDF signature")
			}
			if !bytes.Contains(output.Bytes(), []byte("/Contents")) {
				t.Fatal("rendered PDF page has no content reference")
			}
			contentsAt := bytes.Index(output.Bytes(), []byte("/Contents "))
			if contentsAt < 0 {
				t.Fatal("rendered PDF page has no parseable content reference")
			}
			var contentObject int
			if _, err := fmt.Sscanf(string(output.Bytes()[contentsAt:]), "/Contents %d 0 R", &contentObject); err != nil || contentObject <= 0 {
				t.Fatalf("parse rendered PDF content object reference: object=%d err=%v", contentObject, err)
			}
			contentStream := pdfPageContentForSelectionTest(t, output.Bytes(), contentObject)
			if len(bytes.TrimSpace(contentStream)) == 0 {
				t.Fatal("rendered PDF page content stream is empty")
			}
			renderedWidth, renderedHeight, err := pdfMediaBoxSize(output.Bytes())
			if err != nil {
				t.Fatalf("read rendered PDF MediaBox: %v", err)
			}

			const tolerance = 0.01
			// Reference PDFs may place the EPS artwork on a larger page (for
			// example, A4). Validate their MediaBox independently; only the PDF
			// generated from the EPS is expected to use the EPS page bounds.
			if referenceWidth <= 0 || referenceHeight <= 0 {
				t.Errorf("same-name reference PDF has invalid MediaBox dimensions %.4f x %.4f pt", referenceWidth, referenceHeight)
			}
			if math.Abs(renderedWidth-bounds.Width()) > tolerance ||
				math.Abs(renderedHeight-bounds.Height()) > tolerance {
				t.Errorf("rendered PDF MediaBox = %.4f x %.4f pt; EPS bounds = %.4f x %.4f pt (same-name reference page = %.4f x %.4f pt)",
					renderedWidth, renderedHeight, bounds.Width(), bounds.Height(), referenceWidth, referenceHeight)
			}
		})
	}
}


// TestRenderEPSRepositoryCorpusFilledIconPDFPageGeometryReferences renders every
// filled-icon EPS with a same-name PDF reference and validates the generated
// PDF page geometry and non-empty page content.
func TestRenderEPSRepositoryCorpusFilledIconPDFPageGeometryReferences(t *testing.T) {
	const corpusDir = "../eps/icons/filled"
	entries, err := os.ReadDir(corpusDir)
	if err != nil {
		t.Fatalf("read filled-icon EPS corpus directory %q: %v", corpusDir, err)
	}

	compared := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".eps") {
			continue
		}
		stem := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		sourcePath := filepath.Join(corpusDir, entry.Name())
		referencePath := filepath.Join(corpusDir, stem+".pdf")
		if _, err := os.Stat(referencePath); err != nil {
			if os.IsNotExist(err) {
				t.Logf("no same-name PDF reference for %q; geometry comparison unavailable", sourcePath)
				continue
			}
			t.Fatalf("stat same-name PDF reference %q: %v", referencePath, err)
		}

		compared++
		t.Run(stem, func(t *testing.T) {
			source, err := os.ReadFile(sourcePath)
			if err != nil {
				t.Fatalf("read EPS source %q: %v", sourcePath, err)
			}
			reference, err := os.ReadFile(referencePath)
			if err != nil {
				t.Fatalf("read same-name PDF reference %q: %v", referencePath, err)
			}
			if !bytes.HasPrefix(reference, []byte("%PDF-")) {
				t.Fatalf("same-name PDF reference %q has no PDF signature", referencePath)
			}
			referenceWidth, referenceHeight, err := pdfMediaBoxSize(reference)
			if err != nil {
				t.Fatalf("read same-name PDF reference MediaBox: %v", err)
			}
			if referenceWidth <= 0 || referenceHeight <= 0 {
				t.Fatalf("same-name PDF reference MediaBox = %.4f x %.4f pt; want positive dimensions", referenceWidth, referenceHeight)
			}
			referenceContentsAt := bytes.Index(reference, []byte("/Contents "))
			if referenceContentsAt < 0 {
				t.Fatal("same-name PDF reference page has no content reference")
			}
			var referenceContentObject int
			if _, err := fmt.Sscanf(string(reference[referenceContentsAt:]), "/Contents %d 0 R", &referenceContentObject); err != nil || referenceContentObject <= 0 {
				t.Fatalf("parse same-name PDF reference content object reference: object=%d err=%v", referenceContentObject, err)
			}
			referenceContentStream := pdfPageContentStreamForReferenceTest(t, reference, referenceContentObject)
			if len(bytes.TrimSpace(referenceContentStream)) == 0 {
				t.Fatal("same-name PDF reference page content stream is empty")
			}

			info, err := document.Parse(source)
			if err != nil {
				t.Fatalf("parse EPS page bounds: %v", err)
			}
			bounds, ok := info.PageBounds()
			if !ok {
				t.Fatal("EPS source has no page bounds")
			}
			const referenceContainmentTolerance = 0.01
			if referenceWidth+referenceContainmentTolerance < bounds.Width() ||
				referenceHeight+referenceContainmentTolerance < bounds.Height() {
				t.Fatalf("same-name PDF reference MediaBox %.4f x %.4f pt cannot contain EPS page bounds %.4f x %.4f pt (tolerance %.2f)",
					referenceWidth, referenceHeight, bounds.Width(), bounds.Height(), referenceContainmentTolerance)
			}

			var output bytes.Buffer
			if _, err := RenderPDF(source, &output, Options{}); err != nil {
				t.Fatalf("render EPS source to PDF: %v", err)
			}
			if !bytes.HasPrefix(output.Bytes(), []byte("%PDF-")) {
				t.Fatal("rendered PDF has no PDF signature")
			}
			renderedWidth, renderedHeight, err := pdfMediaBoxSize(output.Bytes())
			if err != nil {
				t.Fatalf("read rendered PDF MediaBox: %v", err)
			}
			const tolerance = 0.01
			if math.Abs(renderedWidth-bounds.Width()) > tolerance ||
				math.Abs(renderedHeight-bounds.Height()) > tolerance {
				t.Fatalf("rendered PDF MediaBox = %.4f x %.4f pt; EPS bounds = %.4f x %.4f pt (same-name reference page = %.4f x %.4f pt)",
					renderedWidth, renderedHeight, bounds.Width(), bounds.Height(), referenceWidth, referenceHeight)
			}

			contentsAt := bytes.Index(output.Bytes(), []byte("/Contents "))
			if contentsAt < 0 {
				t.Fatal("rendered PDF page has no content reference")
			}
			var contentObject int
			if _, err := fmt.Sscanf(string(output.Bytes()[contentsAt:]), "/Contents %d 0 R", &contentObject); err != nil || contentObject <= 0 {
				t.Fatalf("parse rendered PDF content object reference: object=%d err=%v", contentObject, err)
			}
			contentStream := pdfPageContentForSelectionTest(t, output.Bytes(), contentObject)
			if len(bytes.TrimSpace(contentStream)) == 0 {
				t.Fatal("rendered PDF page content stream is empty")
			}
		})
	}
	if compared == 0 {
		t.Fatal("no same-name EPS/PDF pairs found in filled-icon corpus")
	}
	t.Logf("rendered and checked %d same-name EPS/PDF pairs in %q", compared, corpusDir)
}


// TestRenderOutlineIconEPSPDFPageGeometryReferences validates generated PDF
// page geometry and non-empty content against same-name PDF references for
// representative real outline-icon EPS sources.
func TestRenderOutlineIconEPSPDFPageGeometryReferences(t *testing.T) {
	const corpusDir = "../eps/icons/outline"
	for _, stem := range []string{"12-hours", "123", "24-hours", "2fa", "360-view", "3d-cube-sphere", "accessible", "acorn"} {
		t.Run(stem, func(t *testing.T) {
			sourcePath := filepath.Join(corpusDir, stem+".eps")
			referencePath := filepath.Join(corpusDir, stem+".pdf")
			source, err := os.ReadFile(sourcePath)
			if err != nil {
				t.Fatalf("read EPS source %q: %v", sourcePath, err)
			}
			reference, err := os.ReadFile(referencePath)
			if err != nil {
				t.Fatalf("read same-name PDF reference %q: %v", referencePath, err)
			}
			if !bytes.HasPrefix(reference, []byte("%PDF-")) {
				t.Fatalf("same-name PDF reference %q has no PDF signature", referencePath)
			}
			referenceWidth, referenceHeight, err := pdfMediaBoxSize(reference)
			if err != nil {
				t.Fatalf("read same-name PDF reference MediaBox: %v", err)
			}
			if referenceWidth <= 0 || referenceHeight <= 0 {
				t.Fatalf("same-name PDF reference MediaBox = %.4f x %.4f pt; want positive dimensions", referenceWidth, referenceHeight)
			}
			referenceContentsAt := bytes.Index(reference, []byte("/Contents "))
			if referenceContentsAt < 0 {
				t.Fatal("same-name PDF reference page has no content reference")
			}
			var referenceContentObject int
			if _, err := fmt.Sscanf(string(reference[referenceContentsAt:]), "/Contents %d 0 R", &referenceContentObject); err != nil || referenceContentObject <= 0 {
				t.Fatalf("parse same-name PDF reference content object reference: object=%d err=%v", referenceContentObject, err)
			}
			referenceContentStream := pdfPageContentStreamForReferenceTest(t, reference, referenceContentObject)
			if len(bytes.TrimSpace(referenceContentStream)) == 0 {
				t.Fatal("same-name PDF reference page content stream is empty")
			}

			info, err := document.Parse(source)
			if err != nil {
				t.Fatalf("parse EPS page bounds: %v", err)
			}
			bounds, ok := info.PageBounds()
			if !ok {
				t.Fatal("EPS source has no page bounds")
			}
			const referenceContainmentTolerance = 0.01
			if referenceWidth+referenceContainmentTolerance < bounds.Width() ||
				referenceHeight+referenceContainmentTolerance < bounds.Height() {
				t.Fatalf("same-name PDF reference MediaBox %.4f x %.4f pt cannot contain EPS page bounds %.4f x %.4f pt (tolerance %.2f)",
					referenceWidth, referenceHeight, bounds.Width(), bounds.Height(), referenceContainmentTolerance)
			}

			var output bytes.Buffer
			if _, err := RenderPDF(source, &output, Options{}); err != nil {
				t.Fatalf("render EPS source to PDF: %v", err)
			}
			if !bytes.HasPrefix(output.Bytes(), []byte("%PDF-")) {
				t.Fatal("rendered PDF has no PDF signature")
			}
			renderedWidth, renderedHeight, err := pdfMediaBoxSize(output.Bytes())
			if err != nil {
				t.Fatalf("read rendered PDF MediaBox: %v", err)
			}
			const tolerance = 0.01
			if math.Abs(renderedWidth-bounds.Width()) > tolerance ||
				math.Abs(renderedHeight-bounds.Height()) > tolerance {
				t.Fatalf("rendered PDF MediaBox = %.4f x %.4f pt; EPS bounds = %.4f x %.4f pt (same-name reference page = %.4f x %.4f pt)",
					renderedWidth, renderedHeight, bounds.Width(), bounds.Height(), referenceWidth, referenceHeight)
			}

			contentsAt := bytes.Index(output.Bytes(), []byte("/Contents "))
			if contentsAt < 0 {
				t.Fatal("rendered PDF page has no content reference")
			}
			var contentObject int
			if _, err := fmt.Sscanf(string(output.Bytes()[contentsAt:]), "/Contents %d 0 R", &contentObject); err != nil || contentObject <= 0 {
				t.Fatalf("parse rendered PDF content object reference: object=%d err=%v", contentObject, err)
			}
			contentStream := pdfPageContentForSelectionTest(t, output.Bytes(), contentObject)
			if len(bytes.TrimSpace(contentStream)) == 0 {
				t.Fatal("rendered PDF page content stream is empty")
			}
		})
	}
}



// TestRenderOutlineIconEPSSVGViewportMatchesPageBounds validates generated SVG
// structure and viewport geometry for representative real outline-icon EPS files.
func TestRenderOutlineIconEPSSVGViewportMatchesPageBounds(t *testing.T) {
	const corpusDir = "../eps/icons/outline"
	for _, stem := range []string{"12-hours", "123", "24-hours", "2fa", "360-view", "3d-cube-sphere", "accessible", "acorn"} {
		t.Run(stem, func(t *testing.T) {
			sourcePath := filepath.Join(corpusDir, stem+".eps")
			source, err := os.ReadFile(sourcePath)
			if err != nil {
				t.Fatalf("read EPS source %q: %v", sourcePath, err)
			}
			info, err := document.Parse(source)
			if err != nil {
				t.Fatalf("parse EPS page bounds: %v", err)
			}
			bounds, ok := info.PageBounds()
			if !ok || bounds.Width() <= 0 || bounds.Height() <= 0 {
				t.Fatalf("EPS page bounds are missing or non-positive: %+v", bounds)
			}

			var output bytes.Buffer
			if _, err := RenderSVG(source, &output, Options{}); err != nil {
				t.Fatalf("render EPS source to SVG: %v", err)
			}
			if err := validateEPSCorpusSVGReference(output.Bytes()); err != nil {
				t.Fatalf("validate generated SVG structure and drawable content: %v", err)
			}
			gotRatio, err := epsSVGViewBoxAspectRatio(output.Bytes())
			if err != nil {
				t.Fatalf("read generated SVG viewBox aspect ratio: %v", err)
			}
			wantRatio := bounds.Width() / bounds.Height()
			const relativeTolerance = 1e-6
			if math.Abs(gotRatio-wantRatio) > relativeTolerance*math.Max(1, wantRatio) {
				t.Fatalf("generated SVG viewBox aspect ratio = %.9g; EPS page bounds ratio = %.9g",
					gotRatio, wantRatio)
			}
		})
	}
}

// areaAverageGrayForReference resamples a grayscale plane by exact pixel-area
// overlap. It avoids the uneven integer buckets produced when source and
// reference dimensions are not integer multiples of one another.
func areaAverageGrayForReference(source []byte, sourceWidth, sourceHeight, referenceWidth, referenceHeight int) ([]byte, error) {
	maxInt := int(^uint(0) >> 1)
	if sourceWidth <= 0 || sourceHeight <= 0 || referenceWidth <= 0 || referenceHeight <= 0 {
		return nil, fmt.Errorf("image dimensions must be positive: source=%dx%d reference=%dx%d",
			sourceWidth, sourceHeight, referenceWidth, referenceHeight)
	}
	if sourceWidth > maxInt/sourceHeight || referenceWidth > maxInt/referenceHeight {
		return nil, fmt.Errorf("image dimensions overflow: source=%dx%d reference=%dx%d",
			sourceWidth, sourceHeight, referenceWidth, referenceHeight)
	}
	if len(source) != sourceWidth*sourceHeight {
		return nil, fmt.Errorf("source grayscale samples = %d; want %d for %dx%d image",
			len(source), sourceWidth*sourceHeight, sourceWidth, sourceHeight)
	}
	result := make([]byte, referenceWidth*referenceHeight)
	for y := 0; y < referenceHeight; y++ {
		top := float64(y) * float64(sourceHeight) / float64(referenceHeight)
		bottom := float64(y+1) * float64(sourceHeight) / float64(referenceHeight)
		firstSourceY := int(math.Floor(top))
		lastSourceY := int(math.Ceil(bottom))
		for x := 0; x < referenceWidth; x++ {
			left := float64(x) * float64(sourceWidth) / float64(referenceWidth)
			right := float64(x+1) * float64(sourceWidth) / float64(referenceWidth)
			firstSourceX := int(math.Floor(left))
			lastSourceX := int(math.Ceil(right))
			var weightedTotal, totalWeight float64
			for sourceY := firstSourceY; sourceY < lastSourceY; sourceY++ {
				overlapY := math.Min(bottom, float64(sourceY+1)) - math.Max(top, float64(sourceY))
				if overlapY <= 0 {
					continue
				}
				for sourceX := firstSourceX; sourceX < lastSourceX; sourceX++ {
					overlapX := math.Min(right, float64(sourceX+1)) - math.Max(left, float64(sourceX))
					if overlapX <= 0 {
						continue
					}
					// Express overlap in integer destination-grid units before
					// multiplying. The exact rational weights avoid axis-order
					// floating-point drift at half-value rounding boundaries.
					overlapXUnits := math.Round(overlapX * float64(referenceWidth))
					overlapYUnits := math.Round(overlapY * float64(referenceHeight))
					weight := overlapXUnits * overlapYUnits
					weightedTotal += float64(source[sourceY*sourceWidth+sourceX]) * weight
					totalWeight += weight
				}
			}
			if totalWeight <= 0 {
				return nil, fmt.Errorf("reference pixel (%d,%d) has no source coverage", x, y)
			}
			result[y*referenceWidth+x] = byte(math.Round(weightedTotal / totalWeight))
		}
	}
	return result, nil
}

func TestAreaAverageGrayForReference(t *testing.T) {
	tests := []struct {
		name string
		source []byte
		sourceWidth, sourceHeight int
		referenceWidth, referenceHeight int
		want []byte
	}{
		{name: "identity", source: []byte{0, 64, 128, 255}, sourceWidth: 2, sourceHeight: 2, referenceWidth: 2, referenceHeight: 2, want: []byte{0, 64, 128, 255}},
		{name: "fractional horizontal footprints", source: []byte{0, 100, 200}, sourceWidth: 3, sourceHeight: 1, referenceWidth: 2, referenceHeight: 1, want: []byte{33, 167}},
		{name: "fractional vertical footprints", source: []byte{0, 100, 200}, sourceWidth: 1, sourceHeight: 3, referenceWidth: 1, referenceHeight: 2, want: []byte{33, 167}},
		{name: "two dimensional area average", source: []byte{0, 64, 128, 255}, sourceWidth: 2, sourceHeight: 2, referenceWidth: 1, referenceHeight: 1, want: []byte{112}},
		{name: "fractional scaling on both axes", source: []byte{10, 20, 30, 40, 50, 60}, sourceWidth: 3, sourceHeight: 2, referenceWidth: 2, referenceHeight: 3, want: []byte{13, 27, 28, 42, 43, 57}},
		{name: "fractional scaling transpose symmetry", source: []byte{10, 40, 20, 50, 30, 60}, sourceWidth: 2, sourceHeight: 3, referenceWidth: 3, referenceHeight: 2, want: []byte{13, 28, 43, 27, 42, 57}},
		{name: "fractional downscaling on both axes", source: []byte{0, 20, 40, 60, 80, 100, 120, 140, 160, 180, 200, 220, 240, 255, 250}, sourceWidth: 5, sourceHeight: 3, referenceWidth: 3, referenceHeight: 2, want: []byte{41, 73, 105, 175, 206, 225}},
		{name: "fractional upscaling on both axes", source: []byte{0, 60, 120, 240}, sourceWidth: 2, sourceHeight: 2, referenceWidth: 3, referenceHeight: 3, want: []byte{0, 30, 60, 60, 105, 150, 120, 180, 240}},
		{name: "round exact half upward", source: []byte{0, 1}, sourceWidth: 2, sourceHeight: 1, referenceWidth: 1, referenceHeight: 1, want: []byte{1}},
		{name: "round one and a half upward", source: []byte{1, 2}, sourceWidth: 2, sourceHeight: 1, referenceWidth: 1, referenceHeight: 1, want: []byte{2}},
		{name: "long horizontal edge coverage", source: []byte{0, 0, 0, 0, 0, 0, 0, 0, 255}, sourceWidth: 9, sourceHeight: 1, referenceWidth: 2, referenceHeight: 1, want: []byte{0, 57}},
		{name: "long vertical edge coverage", source: []byte{0, 0, 0, 0, 0, 0, 0, 0, 255}, sourceWidth: 1, sourceHeight: 9, referenceWidth: 1, referenceHeight: 2, want: []byte{0, 57}},
		{name: "constant plane upscaling", source: []byte{91}, sourceWidth: 1, sourceHeight: 1, referenceWidth: 3, referenceHeight: 2, want: []byte{91, 91, 91, 91, 91, 91}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := areaAverageGrayForReference(test.source, test.sourceWidth, test.sourceHeight, test.referenceWidth, test.referenceHeight)
			if err != nil {
				t.Fatalf("areaAverageGrayForReference returned error: %v", err)
			}
			if !bytes.Equal(got, test.want) {
				t.Fatalf("areaAverageGrayForReference = %v; want %v", got, test.want)
			}
		})
	}
	if _, err := areaAverageGrayForReference([]byte{1}, 0, 1, 1, 1); err == nil {
		t.Fatal("areaAverageGrayForReference accepted zero source width")
	}
	if _, err := areaAverageGrayForReference([]byte{1}, 2, 1, 1, 1); err == nil {
		t.Fatal("areaAverageGrayForReference accepted an incomplete source plane")
	}
	maxInt := int(^uint(0) >> 1)
	if _, err := areaAverageGrayForReference(nil, maxInt, 2, 1, 1); err == nil {
		t.Fatal("areaAverageGrayForReference accepted overflowing source dimensions")
	}
	if _, err := areaAverageGrayForReference([]byte{1}, 1, 1, maxInt, 2); err == nil {
		t.Fatal("areaAverageGrayForReference accepted overflowing reference dimensions")
	}
}


// TestAreaAverageGrayForReferenceProperties checks transpose symmetry and
// constant-plane preservation across a deterministic grid of image sizes.
func TestAreaAverageGrayForReferenceProperties(t *testing.T) {
	transpose := func(source []byte, width, height int) []byte {
		result := make([]byte, len(source))
		for y := 0; y < height; y++ {
			for x := 0; x < width; x++ {
				result[x*height+y] = source[y*width+x]
			}
		}
		return result
	}

	for sourceHeight := 1; sourceHeight <= 6; sourceHeight++ {
		for sourceWidth := 1; sourceWidth <= 6; sourceWidth++ {
			source := make([]byte, sourceWidth*sourceHeight)
			for y := 0; y < sourceHeight; y++ {
				for x := 0; x < sourceWidth; x++ {
					source[y*sourceWidth+x] = byte((x*37 + y*61 + x*y*13) % 256)
				}
			}
			for referenceHeight := 1; referenceHeight <= 6; referenceHeight++ {
				for referenceWidth := 1; referenceWidth <= 6; referenceWidth++ {
					name := fmt.Sprintf("source_%dx%d_to_%dx%d", sourceWidth, sourceHeight, referenceWidth, referenceHeight)
					t.Run(name, func(t *testing.T) {
						got, err := areaAverageGrayForReference(source, sourceWidth, sourceHeight, referenceWidth, referenceHeight)
						if err != nil {
							t.Fatalf("areaAverageGrayForReference: %v", err)
						}

						transposedSource := transpose(source, sourceWidth, sourceHeight)
						transposedGot, err := areaAverageGrayForReference(transposedSource, sourceHeight, sourceWidth, referenceHeight, referenceWidth)
						if err != nil {
							t.Fatalf("transposed areaAverageGrayForReference: %v", err)
						}
					if want := transpose(got, referenceWidth, referenceHeight); !bytes.Equal(transposedGot, want) {
						t.Fatalf("transpose symmetry mismatch: got %v; want %v", transposedGot, want)
						}

						constant := bytes.Repeat([]byte{173}, sourceWidth*sourceHeight)
						constantResult, err := areaAverageGrayForReference(constant, sourceWidth, sourceHeight, referenceWidth, referenceHeight)
						if err != nil {
							t.Fatalf("constant-plane resampling: %v", err)
						}
						if want := bytes.Repeat([]byte{173}, referenceWidth*referenceHeight); !bytes.Equal(constantResult, want) {
							t.Fatalf("constant-plane resampling = %v; want %v", constantResult, want)
						}
					})
				}
			}
		}
	}
}

// TestRenderBrandParsintaEPSPDFContainsDecodedImageSamples exercises the
// repository's real raster-fallback EPS through the PDF backend. It verifies
// that the page invokes an image XObject whose Flate stream decodes to a
// non-uniform grayscale pixel plane, rather than accepting a PDF that merely
// contains a syntactically valid image dictionary.
func TestRenderBrandParsintaEPSPDFContainsDecodedImageSamples(t *testing.T) {
	const sourcePath = "../eps/icons/outline/brand-parsinta.eps"
	source, err := os.ReadFile(sourcePath)
	if err != nil {
		t.Fatalf("read real EPS image fixture %q: %v", sourcePath, err)
	}

	var output bytes.Buffer
	if _, err := RenderPDF(source, &output, Options{}); err != nil {
		t.Fatalf("render real EPS image fixture to PDF: %v", err)
	}
	pdf := output.Bytes()
	if !bytes.HasPrefix(pdf, []byte("%PDF-")) {
		t.Fatal("rendered real EPS image fixture has no PDF signature")
	}

	// This EPS also has a same-name PDF reference. The reference deliberately
	// places the square artwork on a larger page, so require it to contain the
	// EPS page while keeping the generated PDF tightly fitted to EPS bounds.
	const referencePDFPath = "../eps/icons/outline/brand-parsinta.pdf"
	referencePDF, err := os.ReadFile(referencePDFPath)
	if err != nil { t.Fatalf("read same-name PDF reference %q: %v", referencePDFPath, err) }
	if !bytes.HasPrefix(referencePDF, []byte("%PDF-")) { t.Fatalf("same-name PDF reference %q has no PDF signature", referencePDFPath) }
	referenceWidth, referenceHeight, err := pdfMediaBoxSize(referencePDF)
	if err != nil {
		t.Fatalf("read same-name PDF reference MediaBox: %v", err)
	}
	referenceContentsAt := bytes.Index(referencePDF, []byte("/Contents "))
	if referenceContentsAt < 0 {
		t.Fatal("same-name PDF reference page has no content reference")
	}
	var referenceContentObject int
	if _, err := fmt.Sscanf(string(referencePDF[referenceContentsAt:]), "/Contents %d 0 R", &referenceContentObject); err != nil || referenceContentObject <= 0 {
		t.Fatalf("parse same-name PDF reference content object reference: object=%d err=%v", referenceContentObject, err)
	}
	referenceContent := pdfPageContentStreamForReferenceTest(t, referencePDF, referenceContentObject)
	if len(bytes.TrimSpace(referenceContent)) == 0 {
		t.Fatal("same-name PDF reference page content stream is empty")
	}
	info, err := document.Parse(source)
	if err != nil { t.Fatalf("parse real EPS page bounds: %v", err) }
	epsBounds, ok := info.PageBounds()
	if !ok { t.Fatal("real EPS image fixture has no page bounds") }
	const pageGeometryTolerance = 0.01
	if referenceWidth+pageGeometryTolerance < epsBounds.Width() || referenceHeight+pageGeometryTolerance < epsBounds.Height() {
		t.Fatalf("same-name PDF reference MediaBox %.4f x %.4f pt cannot contain EPS page bounds %.4f x %.4f pt", referenceWidth, referenceHeight, epsBounds.Width(), epsBounds.Height())
	}
	renderedWidth, renderedHeight, err := pdfMediaBoxSize(pdf)
	if err != nil { t.Fatalf("read rendered PDF MediaBox: %v", err) }
	if math.Abs(renderedWidth-epsBounds.Width()) > pageGeometryTolerance || math.Abs(renderedHeight-epsBounds.Height()) > pageGeometryTolerance {
		t.Fatalf("rendered PDF MediaBox %.4f x %.4f pt differs from EPS page bounds %.4f x %.4f pt (same-name reference %.4f x %.4f pt)", renderedWidth, renderedHeight, epsBounds.Width(), epsBounds.Height(), referenceWidth, referenceHeight)
	}

	contentsAt := bytes.Index(pdf, []byte("/Contents "))
	if contentsAt < 0 {
		t.Fatal("rendered PDF page has no content stream reference")
	}
	var contentObject int
	if _, err := fmt.Sscanf(string(pdf[contentsAt:]), "/Contents %d 0 R", &contentObject); err != nil || contentObject <= 0 {
		t.Fatalf("parse rendered PDF content object reference: object=%d err=%v", contentObject, err)
	}
	content := pdfPageContentForSelectionTest(t, pdf, contentObject)
	if len(bytes.TrimSpace(content)) == 0 {
		t.Fatal("rendered PDF page content stream is empty")
	}

	imageObject := pdfPageImageObjectForSelectionTest(t, pdf, content)
	samples, channels := pdfImageSamplesForSelectionTest(t, pdf, imageObject)
	if channels != 1 {
		t.Fatalf("real EPS fallback image channels = %d; want DeviceGray", channels)
	}
	// Check both dimensions independently: a transposed or otherwise
	// misshaped image can have the expected total number of samples.
	imageHeader := []byte(fmt.Sprintf("%d 0 obj\n", imageObject))
	imageStart := bytes.Index(pdf, imageHeader)
	if imageStart < 0 {
		t.Fatalf("rendered PDF image object %d is missing", imageObject)
	}
	imageBodyStart := imageStart + len(imageHeader)
	streamAt := bytes.Index(pdf[imageBodyStart:], []byte("\nstream\n"))
	if streamAt < 0 {
		t.Fatalf("rendered PDF image object %d has no stream", imageObject)
	}
	imageDictionary := pdf[imageBodyStart : imageBodyStart+streamAt]
	readDimension := func(name string) int {
		t.Helper()
		at := bytes.Index(imageDictionary, []byte("/"+name+" "))
		if at < 0 {
			t.Fatalf("rendered PDF image object %d has no %s entry", imageObject, name)
		}
		var value int
		if _, err := fmt.Sscanf(string(imageDictionary[at:]), "/"+name+" %d", &value); err != nil || value <= 0 {
			t.Fatalf("parse rendered PDF image object %d %s: value=%d err=%v", imageObject, name, value, err)
		}
		return value
	}
	if width, height := readDimension("Width"), readDimension("Height"); width != 750 || height != 750 {
		t.Fatalf("real EPS fallback image dimensions = %dx%d; want 750x750", width, height)
	}

	// The EPS fixture declares a 750x750, 8-bit DeviceGray fallback image.
	// Require the complete plane so a truncated stream cannot pass merely
	// because it decodes to a few varying bytes.
	const expectedSamples = 750 * 750
	if len(samples) != expectedSamples {
		t.Fatalf("real EPS fallback image decoded %d samples; want complete %dx%d plane (%d samples)", len(samples), 750, 750, expectedSamples)
	}
	minimum, maximum := samples[0], samples[0]
	for _, sample := range samples[1:] {
		if sample < minimum {
			minimum = sample
		}
		if sample > maximum {
			maximum = sample
		}
	}
	if minimum == maximum {
		t.Fatalf("real EPS fallback image is uniform (all samples %d); want decoded artwork variation", minimum)
	}

	// Compare the PDF's decoded grayscale plane with the same-name PNG
	// reference. The source fixtures use different raster resolutions, so
	// average the PDF samples into each reference pixel before comparison.
	const referencePath = "../eps/icons/outline/brand-parsinta.png"
	referenceFile, err := os.Open(referencePath)
	if err != nil {
		t.Fatalf("open same-name PNG reference %q: %v", referencePath, err)
	}
	reference, decodeErr := png.Decode(referenceFile)
	closeErr := referenceFile.Close()
	if decodeErr != nil {
		t.Fatalf("decode same-name PNG reference %q: %v", referencePath, decodeErr)
	}
	if closeErr != nil {
		t.Fatalf("close same-name PNG reference %q: %v", referencePath, closeErr)
	}
	bounds := reference.Bounds()
	pngReferenceWidth, pngReferenceHeight := bounds.Dx(), bounds.Dy()
	if pngReferenceWidth <= 0 || pngReferenceHeight <= 0 || pngReferenceWidth != pngReferenceHeight || pngReferenceWidth > 750 {
		t.Fatalf("same-name PNG reference dimensions = %dx%d; want a non-empty square image no larger than 750x750", pngReferenceWidth, pngReferenceHeight)
	}

	resampledPDF, err := areaAverageGrayForReference(samples, 750, 750, pngReferenceWidth, pngReferenceHeight)
	if err != nil {
		t.Fatalf("resample PDF grayscale plane to PNG reference dimensions: %v", err)
	}
	var totalDifference int64
	for y := 0; y < pngReferenceHeight; y++ {
		for x := 0; x < pngReferenceWidth; x++ {
			pdfGray := int(resampledPDF[y*pngReferenceWidth+x])
			red, green, blue, alpha := reference.At(bounds.Min.X+x, bounds.Min.Y+y).RGBA()
			// RGBA returns premultiplied channels; composite transparent
			// reference pixels over white to match the EPS DeviceGray page.
			referenceGray := (299*red + 587*green + 114*blue) / 1000
			referenceGray += 0xffff - alpha
			if referenceGray > 0xffff {
				referenceGray = 0xffff
			}
			referenceGray8 := int((referenceGray + 128) / 257)
			difference := pdfGray - referenceGray8
			if difference < 0 {
				difference = -difference
			}
			totalDifference += int64(difference)
		}
	}
	meanAbsoluteError := float64(totalDifference) / float64(pngReferenceWidth*pngReferenceHeight)
	if meanAbsoluteError > 24 {
		t.Fatalf("PDF grayscale image differs from same-name PNG reference: mean absolute error %.2f/255; want <= 24/255 after resolution normalization", meanAbsoluteError)
	}
}


// TestRenderAccessibleFilledEPSPNGMatchesReference compares a second real EPS
// fixture with its paired Cairo PNG reference. The reference is rendered at
// twice the EPS bounding-box resolution, so area averaging normalizes the
// generated raster without requiring identical PNG dimensions.
func testRenderEPSPNGMatchesReference(t *testing.T, directory, stem string) {
	t.Helper()
	sourcePath := filepath.Join("..", "eps", directory, stem+".eps")
	source, err := os.ReadFile(sourcePath)
	if err != nil {
		t.Fatalf("read real EPS fixture %q: %v", sourcePath, err)
	}

	var output bytes.Buffer
	if _, err := RenderPNG(source, &output, Options{}); err != nil {
		t.Fatalf("render real EPS fixture to PNG: %v", err)
	}
	rendered, err := png.Decode(bytes.NewReader(output.Bytes()))
	if err != nil {
		t.Fatalf("decode rendered PNG: %v", err)
	}
	renderedBounds := rendered.Bounds()
	if renderedBounds.Empty() {
		t.Fatal("rendered PNG has empty bounds")
	}

	referencePath := filepath.Join("..", "eps", directory, stem+".png")
	referenceFile, err := os.Open(referencePath)
	if err != nil {
		t.Fatalf("open same-name PNG reference %q: %v", referencePath, err)
	}
	reference, decodeErr := png.Decode(referenceFile)
	closeErr := referenceFile.Close()
	if decodeErr != nil {
		t.Fatalf("decode same-name PNG reference %q: %v", referencePath, decodeErr)
	}
	if closeErr != nil {
		t.Fatalf("close same-name PNG reference %q: %v", referencePath, closeErr)
	}
	referenceBounds := reference.Bounds()
	referenceWidth, referenceHeight := referenceBounds.Dx(), referenceBounds.Dy()
	if referenceWidth <= 0 || referenceHeight <= 0 ||
		math.Abs(float64(renderedBounds.Dx())/float64(renderedBounds.Dy())-
			float64(referenceWidth)/float64(referenceHeight)) > 0.01 {
		t.Fatalf("rendered PNG geometry %dx%d is incompatible with reference %dx%d",
			renderedBounds.Dx(), renderedBounds.Dy(), referenceWidth, referenceHeight)
	}

	grayPlane := func(img interface {
		Bounds() image.Rectangle
		At(x, y int) color.Color
	}) []byte {
		bounds := img.Bounds()
		plane := make([]byte, bounds.Dx()*bounds.Dy())
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				red, green, blue, alpha := img.At(x, y).RGBA()
				gray := (299*red + 587*green + 114*blue)/1000 + 0xffff - alpha
				if gray > 0xffff {
					gray = 0xffff
				}
				plane[(y-bounds.Min.Y)*bounds.Dx()+x-bounds.Min.X] = byte((gray + 128) / 257)
			}
		}
		return plane
	}

	renderedGray, err := areaAverageGrayForReference(
		grayPlane(rendered), renderedBounds.Dx(), renderedBounds.Dy(), referenceWidth, referenceHeight)
	if err != nil {
		t.Fatalf("normalize rendered PNG to reference dimensions: %v", err)
	}
	referenceGray := grayPlane(reference)
	var totalDifference int64
	for i, want := range referenceGray {
		difference := int(renderedGray[i]) - int(want)
		if difference < 0 {
			difference = -difference
		}
		totalDifference += int64(difference)
	}
	meanAbsoluteError := float64(totalDifference) / float64(len(referenceGray))
	if meanAbsoluteError > 24 {
		t.Fatalf("rendered PNG differs from same-name reference: mean absolute error %.2f/255; want <= 24/255",
			meanAbsoluteError)
	}
}


func TestRenderAccessibleFilledEPSPNGMatchesReference(t *testing.T) {
	testRenderEPSPNGMatchesReference(t, "icons/filled", "accessible")
}

// TestRenderFilledEPSPNGMatchesReferences compares several distinct real filled
// EPS icons with their same-name PNG references. Keep the sample set small and
// deterministic so the pixel regression remains fast and reproducible.
func TestRenderFilledEPSPNGMatchesReferences(t *testing.T) {
	for _, stem := range []string{"ad-circle", "ad", "adjustments-horizontal", "adjustments", "aerial-lift", "affiliate", "air-balloon", "air-conditioning-disabled", "alarm-minus", "alarm-plus", "alarm-snooze", "alarm", "album", "alert-circle", "alert-hexagon", "alert-octagon", "alert-square-rounded", "alert-square", "alert-triangle", "alien", "align-box-bottom-center", "align-box-center-middle", "align-box-left-top", "analyze", "aperture", "app-window", "apple"} {
		t.Run(stem, func(t *testing.T) {
			testRenderEPSPNGMatchesReference(t, "icons/filled", stem)
		})
	}
}

// testRenderEPSJPEGMatchesPNGReference compares JPEG output with the same-name PNG
// reference after white compositing and area-weighted grayscale normalization.
func testRenderEPSJPEGMatchesPNGReference(t *testing.T, directory, stem string) {
	t.Helper()
	sourcePath := filepath.Join("..", "eps", directory, stem+".eps")
	source, err := os.ReadFile(sourcePath)
	if err != nil {
		t.Fatalf("read real EPS fixture %q: %v", sourcePath, err)
	}
	var output bytes.Buffer
	if _, err := RenderJPEG(source, &output, 100, nil, Options{}); err != nil {
		t.Fatalf("render real EPS fixture to JPEG: %v", err)
	}
	rendered, err := jpeg.Decode(bytes.NewReader(output.Bytes()))
	if err != nil {
		t.Fatalf("decode rendered JPEG: %v", err)
	}
	renderedBounds := rendered.Bounds()
	if renderedBounds.Empty() {
		t.Fatal("rendered JPEG has empty bounds")
	}
	referencePath := filepath.Join("..", "eps", directory, stem+".png")
	referenceFile, err := os.Open(referencePath)
	if err != nil {
		t.Fatalf("open same-name PNG reference %q: %v", referencePath, err)
	}
	reference, decodeErr := png.Decode(referenceFile)
	closeErr := referenceFile.Close()
	if decodeErr != nil {
		t.Fatalf("decode same-name PNG reference %q: %v", referencePath, decodeErr)
	}
	if closeErr != nil {
		t.Fatalf("close same-name PNG reference %q: %v", referencePath, closeErr)
	}
	referenceBounds := reference.Bounds()
	referenceWidth, referenceHeight := referenceBounds.Dx(), referenceBounds.Dy()
	if referenceWidth <= 0 || referenceHeight <= 0 ||
		math.Abs(float64(renderedBounds.Dx())/float64(renderedBounds.Dy())-
			float64(referenceWidth)/float64(referenceHeight)) > 0.01 {
		t.Fatalf("rendered JPEG geometry %dx%d is incompatible with PNG reference %dx%d",
			renderedBounds.Dx(), renderedBounds.Dy(), referenceWidth, referenceHeight)
	}
	grayPlane := func(img interface {
		Bounds() image.Rectangle
		At(x, y int) color.Color
	}) []byte {
		bounds := img.Bounds()
		plane := make([]byte, bounds.Dx()*bounds.Dy())
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				red, green, blue, alpha := img.At(x, y).RGBA()
				gray := (299*red + 587*green + 114*blue)/1000 + 0xffff - alpha
				if gray > 0xffff {
					gray = 0xffff
				}
				plane[(y-bounds.Min.Y)*bounds.Dx()+x-bounds.Min.X] = byte((gray + 128) / 257)
			}
		}
		return plane
	}
	renderedGray, err := areaAverageGrayForReference(
		grayPlane(rendered), renderedBounds.Dx(), renderedBounds.Dy(), referenceWidth, referenceHeight)
	if err != nil {
		t.Fatalf("normalize rendered JPEG to PNG reference dimensions: %v", err)
	}
	referenceGray := grayPlane(reference)
	var totalDifference int64
	for i, want := range referenceGray {
		difference := int(renderedGray[i]) - int(want)
		if difference < 0 {
			difference = -difference
		}
		totalDifference += int64(difference)
	}
	meanAbsoluteError := float64(totalDifference) / float64(len(referenceGray))
	const maxMeanAbsoluteError = 28.0
	if meanAbsoluteError > maxMeanAbsoluteError {
		t.Fatalf("rendered JPEG differs from same-name PNG reference: mean absolute error %.2f/255; want <= %.0f/255",
			meanAbsoluteError, maxMeanAbsoluteError)
	}
}

// TestRenderFilledEPSJPEGMatchesPNGReferences checks the lossy raster backend
// against independent same-name PNG references for the filled EPS sample set.
func TestRenderFilledEPSJPEGMatchesPNGReferences(t *testing.T) {
	for _, stem := range []string{"ad-circle", "ad", "adjustments-horizontal", "adjustments", "aerial-lift", "affiliate", "air-balloon", "air-conditioning-disabled", "alarm-minus", "alarm-plus", "alarm-snooze", "alarm", "album", "alert-circle", "alert-hexagon", "alert-octagon", "alert-square-rounded", "alert-square", "alert-triangle", "alien", "align-box-bottom-center", "align-box-center-middle", "align-box-left-top", "analyze", "aperture", "app-window", "apple"} {
		t.Run(stem, func(t *testing.T) {
			testRenderEPSJPEGMatchesPNGReference(t, "icons/filled", stem)
		})
	}
}

// TestRenderOutlineEPSJPEGMatchesPNGReferences checks JPEG output against
// independent same-name PNG references across representative outline icons.
func TestRenderOutlineEPSJPEGMatchesPNGReferences(t *testing.T) {
	for _, stem := range []string{"12-hours", "123", "24-hours", "2fa", "360-view", "3d-cube-sphere", "accessible", "acorn"} {
		t.Run(stem, func(t *testing.T) {
			testRenderEPSJPEGMatchesPNGReference(t, "icons/outline", stem)
		})
	}
}

// TestRenderOutlineEPSPNGMatchesReferences compares lossless PNG output with
// independent same-name references across representative outline icons.
func TestRenderOutlineEPSPNGMatchesReferences(t *testing.T) {
	for _, stem := range []string{"12-hours", "123", "24-hours", "2fa", "360-view", "3d-cube-sphere", "accessible", "acorn"} {
		t.Run(stem, func(t *testing.T) {
			testRenderEPSPNGMatchesReference(t, "icons/outline", stem)
		})
	}
}

// TestRenderBrandParsintaEPSPNGMatchesReference validates the raster backend
// against the same-name PNG shipped with the real EPS fixture. The generated
// page and reference may use different resolutions, so both are compared on
// the reference pixel grid using area-weighted grayscale resampling.
func TestRenderBrandParsintaEPSPNGMatchesReference(t *testing.T) {
	const sourcePath = "../eps/icons/outline/brand-parsinta.eps"
	source, err := os.ReadFile(sourcePath)
	if err != nil {
		t.Fatalf("read real EPS fixture %q: %v", sourcePath, err)
	}

	var output bytes.Buffer
	if _, err := RenderPNG(source, &output, Options{}); err != nil {
		t.Fatalf("render real EPS fixture to PNG: %v", err)
	}
	rendered, err := png.Decode(bytes.NewReader(output.Bytes()))
	if err != nil {
		t.Fatalf("decode rendered PNG: %v", err)
	}
	renderedBounds := rendered.Bounds()
	if renderedBounds.Empty() {
		t.Fatal("rendered PNG has empty bounds")
	}

	const referencePath = "../eps/icons/outline/brand-parsinta.png"
	referenceFile, err := os.Open(referencePath)
	if err != nil {
		t.Fatalf("open same-name PNG reference %q: %v", referencePath, err)
	}
	reference, decodeErr := png.Decode(referenceFile)
	closeErr := referenceFile.Close()
	if decodeErr != nil {
		t.Fatalf("decode same-name PNG reference %q: %v", referencePath, decodeErr)
	}
	if closeErr != nil {
		t.Fatalf("close same-name PNG reference %q: %v", referencePath, closeErr)
	}
	referenceBounds := reference.Bounds()
	referenceWidth, referenceHeight := referenceBounds.Dx(), referenceBounds.Dy()
	if referenceWidth <= 0 || referenceHeight <= 0 ||
		renderedBounds.Dx()*referenceHeight != renderedBounds.Dy()*referenceWidth {
		t.Fatalf("rendered PNG geometry %dx%d is incompatible with reference %dx%d",
			renderedBounds.Dx(), renderedBounds.Dy(), referenceWidth, referenceHeight)
	}

	grayPlane := func(img interface {
		Bounds() image.Rectangle
		At(x, y int) color.Color
	}) []byte {
		bounds := img.Bounds()
		plane := make([]byte, bounds.Dx()*bounds.Dy())
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				red, green, blue, alpha := img.At(x, y).RGBA()
				gray := (299*red + 587*green + 114*blue)/1000 + 0xffff - alpha
				if gray > 0xffff {
					gray = 0xffff
				}
				plane[(y-bounds.Min.Y)*bounds.Dx()+x-bounds.Min.X] = byte((gray + 128) / 257)
			}
		}
		return plane
	}

	renderedGray, err := areaAverageGrayForReference(
		grayPlane(rendered), renderedBounds.Dx(), renderedBounds.Dy(), referenceWidth, referenceHeight)
	if err != nil {
		t.Fatalf("normalize rendered PNG to reference dimensions: %v", err)
	}
	referenceGray := grayPlane(reference)
	var totalDifference int64
	for i, want := range referenceGray {
		difference := int(renderedGray[i]) - int(want)
		if difference < 0 {
			difference = -difference
		}
		totalDifference += int64(difference)
	}
	meanAbsoluteError := float64(totalDifference) / float64(len(referenceGray))
	if meanAbsoluteError > 24 {
		t.Fatalf("rendered PNG differs from same-name reference: mean absolute error %.2f/255; want <= 24/255",
			meanAbsoluteError)
	}
}

// TestRenderBrandParsintaEPSJPEGMatchesPNGReference validates the lossy JPEG
// backend against the independent same-name PNG reference for the real EPS
// fixture. Both images are compared on the PNG reference grid after white
// compositing and area-weighted grayscale normalization.
func TestRenderBrandParsintaEPSJPEGMatchesPNGReference(t *testing.T) {
	const sourcePath = "../eps/icons/outline/brand-parsinta.eps"
	source, err := os.ReadFile(sourcePath)
	if err != nil {
		t.Fatalf("read real EPS fixture %q: %v", sourcePath, err)
	}

	var output bytes.Buffer
	if _, err := RenderJPEG(source, &output, 100, nil, Options{}); err != nil {
		t.Fatalf("render real EPS fixture to JPEG: %v", err)
	}
	rendered, err := jpeg.Decode(bytes.NewReader(output.Bytes()))
	if err != nil {
		t.Fatalf("decode rendered JPEG: %v", err)
	}
	renderedBounds := rendered.Bounds()
	if renderedBounds.Empty() {
		t.Fatal("rendered JPEG has empty bounds")
	}

	const referencePath = "../eps/icons/outline/brand-parsinta.png"
	referenceFile, err := os.Open(referencePath)
	if err != nil {
		t.Fatalf("open same-name PNG reference %q: %v", referencePath, err)
	}
	reference, decodeErr := png.Decode(referenceFile)
	closeErr := referenceFile.Close()
	if decodeErr != nil {
		t.Fatalf("decode same-name PNG reference %q: %v", referencePath, decodeErr)
	}
	if closeErr != nil {
		t.Fatalf("close same-name PNG reference %q: %v", referencePath, closeErr)
	}
	referenceBounds := reference.Bounds()
	referenceWidth, referenceHeight := referenceBounds.Dx(), referenceBounds.Dy()
	if referenceWidth <= 0 || referenceHeight <= 0 ||
		renderedBounds.Dx()*referenceHeight != renderedBounds.Dy()*referenceWidth {
		t.Fatalf("rendered JPEG geometry %dx%d is incompatible with PNG reference %dx%d",
			renderedBounds.Dx(), renderedBounds.Dy(), referenceWidth, referenceHeight)
	}

	grayPlane := func(img interface {
		Bounds() image.Rectangle
		At(x, y int) color.Color
	}) []byte {
		bounds := img.Bounds()
		plane := make([]byte, bounds.Dx()*bounds.Dy())
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				red, green, blue, alpha := img.At(x, y).RGBA()
				gray := (299*red + 587*green + 114*blue)/1000 + 0xffff - alpha
				if gray > 0xffff {
					gray = 0xffff
				}
				plane[(y-bounds.Min.Y)*bounds.Dx()+x-bounds.Min.X] = byte((gray + 128) / 257)
			}
		}
		return plane
	}

	renderedGray, err := areaAverageGrayForReference(
		grayPlane(rendered), renderedBounds.Dx(), renderedBounds.Dy(), referenceWidth, referenceHeight)
	if err != nil {
		t.Fatalf("normalize rendered JPEG to PNG reference dimensions: %v", err)
	}
	referenceGray := grayPlane(reference)
	var totalDifference int64
	for i, want := range referenceGray {
		difference := int(renderedGray[i]) - int(want)
		if difference < 0 {
			difference = -difference
		}
		totalDifference += int64(difference)
	}
	meanAbsoluteError := float64(totalDifference) / float64(len(referenceGray))
	const maxMeanAbsoluteError = 28.0
	if meanAbsoluteError > maxMeanAbsoluteError {
		t.Fatalf("rendered JPEG differs from same-name PNG reference: mean absolute error %.2f/255; want <= %.0f/255",
			meanAbsoluteError, maxMeanAbsoluteError)
	}
}

type svgReferenceAffine struct { a, b, c, d, e, f float64 }

func multiplySVGReferenceAffine(left, right svgReferenceAffine) svgReferenceAffine {
	return svgReferenceAffine{
		a: left.a*right.a + left.c*right.b,
		b: left.b*right.a + left.d*right.b,
		c: left.a*right.c + left.c*right.d,
		d: left.b*right.c + left.d*right.d,
		e: left.a*right.e + left.c*right.f + left.e,
		f: left.b*right.e + left.d*right.f + left.f,
	}
}

var svgReferenceTransformPattern = regexp.MustCompile(`([A-Za-z]+)\s*\(([^)]*)\)`)

var svgReferenceNumberPattern = regexp.MustCompile(`^[+-]?(?:[0-9]+(?:\.[0-9]*)?|\.[0-9]+)(?:[eE][+-]?[0-9]+)?`)

func parseSVGReferenceTransformArguments(value string) ([]float64, error) {
	var values []float64
	for offset := 0; offset < len(value); {
		for offset < len(value) && (value[offset] == ' ' || value[offset] == '\t' || value[offset] == '\r' || value[offset] == '\n') {
			offset++
		}
		if offset == len(value) {
			break
		}
		if value[offset] == ',' {
			return nil, fmt.Errorf("unexpected comma in SVG transform arguments %q", value)
		}
		match := svgReferenceNumberPattern.FindString(value[offset:])
		if match == "" {
			return nil, fmt.Errorf("invalid SVG transform number near %q", value[offset:])
		}
		number, err := strconv.ParseFloat(match, 64)
		if err != nil || math.IsNaN(number) || math.IsInf(number, 0) {
			return nil, fmt.Errorf("invalid SVG transform argument %q", match)
		}
		values = append(values, number)
		offset += len(match)
		if offset == len(value) {
			break
		}
		hadWhitespace := false
		for offset < len(value) && (value[offset] == ' ' || value[offset] == '\t' || value[offset] == '\r' || value[offset] == '\n') {
			hadWhitespace = true
			offset++
		}
		if offset == len(value) {
			break
		}
		if value[offset] == ',' {
			offset++
			for offset < len(value) && (value[offset] == ' ' || value[offset] == '\t' || value[offset] == '\r' || value[offset] == '\n') {
				offset++
			}
			if offset == len(value) || value[offset] == ',' {
				return nil, fmt.Errorf("incomplete comma separator in SVG transform arguments %q", value)
			}
			continue
		}
		if hadWhitespace || value[offset] == '+' || value[offset] == '-' {
			continue
		}
		return nil, fmt.Errorf("invalid separator in SVG transform arguments near %q", value[offset:])
	}
	return values, nil
}

func parseSVGReferenceTransform(value string) (svgReferenceAffine, error) {
	result := svgReferenceAffine{a: 1, d: 1}
	remaining := strings.TrimSpace(value)
	for len(remaining) > 0 {
		match := svgReferenceTransformPattern.FindStringSubmatchIndex(remaining)
		if match == nil || strings.TrimSpace(remaining[:match[0]]) != "" {
			return svgReferenceAffine{}, fmt.Errorf("invalid SVG transform %q", value)
		}
		name := remaining[match[2]:match[3]]
		values, err := parseSVGReferenceTransformArguments(remaining[match[4]:match[5]])
		if err != nil {
			return svgReferenceAffine{}, err
		}
		var operation svgReferenceAffine
		switch name {
		case "matrix":
			if len(values) != 6 {
				return svgReferenceAffine{}, fmt.Errorf("matrix transform has %d arguments", len(values))
			}
			operation = svgReferenceAffine{a: values[0], b: values[1], c: values[2], d: values[3], e: values[4], f: values[5]}
		case "translate":
			if len(values) < 1 || len(values) > 2 {
				return svgReferenceAffine{}, fmt.Errorf("translate transform has %d arguments", len(values))
			}
			operation = svgReferenceAffine{a: 1, d: 1, e: values[0]}
			if len(values) == 2 {
				operation.f = values[1]
			}
		case "scale":
			if len(values) < 1 || len(values) > 2 {
				return svgReferenceAffine{}, fmt.Errorf("scale transform has %d arguments", len(values))
			}
			operation = svgReferenceAffine{a: values[0], d: values[0]}
			if len(values) == 2 {
				operation.d = values[1]
			}
		default:
			return svgReferenceAffine{}, fmt.Errorf("unsupported SVG transform %q", name)
		}
		result = multiplySVGReferenceAffine(result, operation)
		remaining = strings.TrimSpace(remaining[match[1]:])
		if len(remaining) > 0 && remaining[0] == ',' {
			remaining = strings.TrimSpace(remaining[1:])
			if len(remaining) == 0 || remaining[0] == ',' {
				return svgReferenceAffine{}, fmt.Errorf("invalid SVG transform list %q", value)
			}
		}
	}
	return result, nil
}

func TestParseSVGReferenceTransform(t *testing.T) {
	tests := []struct {
		name string
		input string
		want svgReferenceAffine
		wantErr bool
	}{
		{name: "identity", input: "", want: svgReferenceAffine{a: 1, d: 1}},
		{name: "comma separated matrix", input: "matrix(1,0,0,1,12,34)", want: svgReferenceAffine{a: 1, d: 1, e: 12, f: 34}},
		{name: "nested-order transform list", input: "translate(10,20) scale(2)", want: svgReferenceAffine{a: 2, d: 2, e: 10, f: 20}},
		{name: "signed adjacent numbers", input: "matrix(1-2+3-4+5-6)", want: svgReferenceAffine{a: 1, b: -2, c: 3, d: -4, e: 5, f: -6}},
		{name: "scientific notation", input: "matrix(1e-2 0 0 1E+2 0 0)", want: svgReferenceAffine{a: 0.01, d: 100}},
		{name: "double comma", input: "matrix(1,,0,0,1,0,0)", wantErr: true},
		{name: "trailing comma", input: "matrix(1,0,0,1,0,0,)", wantErr: true},
		{name: "leading comma", input: "matrix(,1,0,0,1,0,0)", wantErr: true},
		{name: "wrong matrix arity", input: "matrix(1 0 0 1 0)", wantErr: true},
		{name: "unsupported transform", input: "rotate(90)", wantErr: true},
		{name: "trailing junk", input: "translate(1)junk", wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := parseSVGReferenceTransform(test.input)
			if (err != nil) != test.wantErr {
				t.Fatalf("parseSVGReferenceTransform(%q) error = %v; wantErr %v", test.input, err, test.wantErr)
			}
			if err != nil {
				return
			}
			if got != test.want {
				t.Fatalf("parseSVGReferenceTransform(%q) = %+v; want %+v", test.input, got, test.want)
			}
		})
	}
}

type svgReferenceImageBounds struct { minX, minY, maxX, maxY float64 }

func embeddedSVGImageBounds(data []byte) (svgReferenceImageBounds, int, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	stack := []svgReferenceAffine{{a: 1, d: 1}}
	var bounds svgReferenceImageBounds
	imageCount := 0
	for {
		token, err := decoder.Token()
		if err == io.EOF { break }
		if err != nil { return bounds, imageCount, fmt.Errorf("parse SVG image geometry: %w", err) }
		switch value := token.(type) {
		case xml.StartElement:
			parent := stack[len(stack)-1]
			local := svgReferenceAffine{a: 1, d: 1}
			for _, attribute := range value.Attr {
				if attribute.Name.Space == "" && attribute.Name.Local == "transform" {
					local, err = parseSVGReferenceTransform(attribute.Value)
					if err != nil { return bounds, imageCount, err }
				}
			}
			composed := multiplySVGReferenceAffine(parent, local)
			stack = append(stack, composed)
			if value.Name.Space != "http://www.w3.org/2000/svg" || value.Name.Local != "image" { continue }
			attributes := make(map[string]string, len(value.Attr))
			for _, attribute := range value.Attr {
				if attribute.Name.Space == "" { attributes[attribute.Name.Local] = attribute.Value }
			}
			number := func(name string, fallback float64) (float64, error) {
				raw, exists := attributes[name]
				if !exists { return fallback, nil }
				parsed, parseErr := strconv.ParseFloat(strings.TrimSpace(raw), 64)
				if parseErr != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
					return 0, fmt.Errorf("SVG image %s=%q is not finite numeric geometry", name, raw)
				}
				return parsed, nil
			}
			x, err := number("x", 0); if err != nil { return bounds, imageCount, err }
			y, err := number("y", 0); if err != nil { return bounds, imageCount, err }
			width, err := number("width", 0); if err != nil { return bounds, imageCount, err }
			height, err := number("height", 0); if err != nil { return bounds, imageCount, err }
			if width <= 0 || height <= 0 { return bounds, imageCount, fmt.Errorf("SVG image dimensions must be positive: %gx%g", width, height) }
			points := [][2]float64{{x,y},{x+width,y},{x,y+height},{x+width,y+height}}
			for index, point := range points {
				tx := composed.a*point[0] + composed.c*point[1] + composed.e
				ty := composed.b*point[0] + composed.d*point[1] + composed.f
				if math.IsNaN(tx) || math.IsInf(tx,0) || math.IsNaN(ty) || math.IsInf(ty,0) {
					return bounds, imageCount, fmt.Errorf("SVG image transform produced non-finite bounds")
				}
				if index == 0 || tx < bounds.minX { bounds.minX = tx }
				if index == 0 || tx > bounds.maxX { bounds.maxX = tx }
				if index == 0 || ty < bounds.minY { bounds.minY = ty }
				if index == 0 || ty > bounds.maxY { bounds.maxY = ty }
			}
			imageCount++
		case xml.EndElement:
			if len(stack) <= 1 { return bounds, imageCount, fmt.Errorf("unbalanced SVG element stack") }
			stack = stack[:len(stack)-1]
		}
	}
	return bounds, imageCount, nil
}

// TestRenderBrandParsintaEPSSVGMatchesReference compares the generated SVG
// viewport with the same-name SVG reference for a real EPS fixture. The
// comparison is semantic rather than byte-for-byte because SVG serializers
// may choose different grouping and formatting.
func TestRenderBrandParsintaEPSSVGMatchesReference(t *testing.T) {
	const sourcePath = "../eps/icons/outline/brand-parsinta.eps"
	source, err := os.ReadFile(sourcePath)
	if err != nil {
		t.Fatalf("read real EPS fixture %q: %v", sourcePath, err)
	}
	const referencePath = "../eps/icons/outline/brand-parsinta.svg"
	reference, err := os.ReadFile(referencePath)
	if err != nil {
		t.Fatalf("read same-name SVG reference %q: %v", referencePath, err)
	}

	var generated bytes.Buffer
	if _, err := RenderSVG(source, &generated, Options{}); err != nil {
		t.Fatalf("render real EPS fixture to SVG: %v", err)
	}

	type svgSummary struct {
		width, height               float64
		viewBoxMinX, viewBoxMinY       float64
		viewBoxWidth, viewBoxHeight float64
		drawables                   int
	}
	summarize := func(name string, data []byte) (svgSummary, error) {
		var summary svgSummary
		decoder := xml.NewDecoder(bytes.NewReader(data))
		var rootSeen bool
		for {
			token, err := decoder.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				return summary, fmt.Errorf("parse %s XML: %w", name, err)
			}
			start, ok := token.(xml.StartElement)
			if !ok {
				continue
			}
			if !rootSeen {
				if start.Name.Local != "svg" || start.Name.Space != "http://www.w3.org/2000/svg" {
					return summary, fmt.Errorf("%s root = {%s}%s; want SVG namespace root",
						name, start.Name.Space, start.Name.Local)
				}
				rootSeen = true
				var width, height, viewBox string
				for _, attribute := range start.Attr {
					switch attribute.Name.Local {
					case "width":
						width = strings.TrimSuffix(attribute.Value, "px")
					case "height":
						height = strings.TrimSuffix(attribute.Value, "px")
					case "viewBox":
						viewBox = attribute.Value
					}
				}
				if _, err := fmt.Sscan(width, &summary.width); err != nil || summary.width <= 0 {
					return summary, fmt.Errorf("%s width %q is not positive (err %v)", name, width, err)
				}
				if _, err := fmt.Sscan(height, &summary.height); err != nil || summary.height <= 0 {
					return summary, fmt.Errorf("%s height %q is not positive (err %v)", name, height, err)
				}
				count, err := fmt.Sscan(viewBox, &summary.viewBoxMinX, &summary.viewBoxMinY, &summary.viewBoxWidth, &summary.viewBoxHeight)
				if err != nil || count != 4 ||
					math.IsNaN(summary.viewBoxMinX) || math.IsInf(summary.viewBoxMinX, 0) ||
					math.IsNaN(summary.viewBoxMinY) || math.IsInf(summary.viewBoxMinY, 0) ||
					summary.viewBoxWidth <= 0 || math.IsNaN(summary.viewBoxWidth) || math.IsInf(summary.viewBoxWidth, 0) ||
					summary.viewBoxHeight <= 0 || math.IsNaN(summary.viewBoxHeight) || math.IsInf(summary.viewBoxHeight, 0) {
					return summary, fmt.Errorf("%s viewBox %q is invalid (values %d, err %v)",
						name, viewBox, count, err)
				}
				continue
			}
			// Element local names are not sufficient: foreign namespaces may
			// reuse SVG names such as "path" without representing SVG artwork.
			if start.Name.Space != "http://www.w3.org/2000/svg" {
				continue
			}
			attributes := make(map[string]string, len(start.Attr))
			for _, attribute := range start.Attr {
				// SVG geometry attributes are unqualified. Accept href in either
				// SVG 2 form or the SVG 1.1 XLink namespace, but ignore foreign data.
				if attribute.Name.Space == "" ||
					(attribute.Name.Space == "http://www.w3.org/1999/xlink" && attribute.Name.Local == "href") {
					attributes[attribute.Name.Local] = attribute.Value
				}
			}
			// Count only elements carrying actual drawing data. Empty path/image
			// placeholders must not make an otherwise blank SVG look meaningful.
			switch start.Name.Local {
			case "path":
				if strings.TrimSpace(attributes["d"]) != "" {
					summary.drawables++
				}
			case "image", "use":
				if strings.TrimSpace(attributes["href"]) != "" {
					summary.drawables++
				}
			case "rect":
				if attributes["width"] != "" && attributes["height"] != "" {
					summary.drawables++
				}
			case "circle":
				if attributes["r"] != "" {
					summary.drawables++
				}
			case "ellipse":
				if attributes["rx"] != "" && attributes["ry"] != "" {
					summary.drawables++
				}
			case "line":
				if attributes["x1"] != "" && attributes["y1"] != "" &&
					attributes["x2"] != "" && attributes["y2"] != "" {
					summary.drawables++
				}
			case "polyline", "polygon":
				if strings.TrimSpace(attributes["points"]) != "" {
					summary.drawables++
				}
			}
		}
		if !rootSeen {
			return summary, fmt.Errorf("%s has no SVG root", name)
		}
		if summary.drawables == 0 {
			return summary, fmt.Errorf("%s has no drawable elements", name)
		}
		return summary, nil
	}

	generatedSummary, err := summarize("generated SVG", generated.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	referenceSummary, err := summarize("same-name SVG reference", reference)
	if err != nil {
		t.Fatal(err)
	}
	const geometryTolerance = 0.01
	for _, dimension := range []struct {
		name string
		got  float64
		want float64
	}{
		{"width", generatedSummary.width, referenceSummary.width},
		{"height", generatedSummary.height, referenceSummary.height},
		// The renderer uses a page-local SVG coordinate origin, while pstoedit's
		// reference retains the PostScript-space Y origin (612 for this EPS).
		// Both documents describe the same viewport extent; origins are not
		// comparable across these coordinate conventions.
		{"viewBox width", generatedSummary.viewBoxWidth, referenceSummary.viewBoxWidth},
		{"viewBox height", generatedSummary.viewBoxHeight, referenceSummary.viewBoxHeight},
	} {
		if math.Abs(dimension.got-dimension.want) > geometryTolerance {
			t.Errorf("generated SVG %s = %.4f; same-name reference = %.4f (tolerance %.4f)",
				dimension.name, dimension.got, dimension.want, geometryTolerance)
		}
	}
	// The real EPS contains a raster fallback image. Verify that both the
	// generated SVG and its same-name reference carry decodable PNG payloads,
	// then compare their actual pixels rather than counting an <image> tag as
	// sufficient evidence of correct image serialization.
	decodeEmbeddedPNG := func(name string, data []byte) (image.Image, error) {
		decoder := xml.NewDecoder(bytes.NewReader(data))
		var embedded image.Image
		for {
			token, err := decoder.Token()
			if err == io.EOF {
				break
			}
			if err != nil {
				return nil, fmt.Errorf("parse %s for embedded PNG: %w", name, err)
			}
			start, ok := token.(xml.StartElement)
			if !ok || start.Name.Space != "http://www.w3.org/2000/svg" || start.Name.Local != "image" {
				continue
			}
			var href string
			for _, attribute := range start.Attr {
				if attribute.Name.Local == "href" &&
					(attribute.Name.Space == "" || attribute.Name.Space == "http://www.w3.org/1999/xlink") {
					href = strings.TrimSpace(attribute.Value)
					break
				}
			}
			const prefix = "data:image/png;base64,"
			if !strings.HasPrefix(href, prefix) {
				return nil, fmt.Errorf("%s SVG image href is not an embedded PNG data URI", name)
			}
			if embedded != nil {
				return nil, fmt.Errorf("%s SVG contains more than one embedded PNG image", name)
			}
			payload := strings.Join(strings.Fields(strings.TrimPrefix(href, prefix)), "")
			encoded, err := base64.StdEncoding.DecodeString(payload)
			if err != nil {
				return nil, fmt.Errorf("decode %s SVG PNG data URI: %w", name, err)
			}
			embedded, err = png.Decode(bytes.NewReader(encoded))
			if err != nil {
				return nil, fmt.Errorf("decode %s SVG embedded PNG: %w", name, err)
			}
		}
		if embedded == nil {
			return nil, fmt.Errorf("%s SVG has no embedded PNG image", name)
		}
		return embedded, nil
	}
	for _, document := range []struct {
		name string
		data []byte
		summary struct {
			width, height float64
			viewBoxMinX, viewBoxMinY, viewBoxWidth, viewBoxHeight float64
		}
	}{
		{name: "generated SVG", data: generated.Bytes(), summary: struct {
			width, height float64
			viewBoxMinX, viewBoxMinY, viewBoxWidth, viewBoxHeight float64
		}{generatedSummary.width, generatedSummary.height, generatedSummary.viewBoxMinX, generatedSummary.viewBoxMinY, generatedSummary.viewBoxWidth, generatedSummary.viewBoxHeight}},
		{name: "same-name SVG reference", data: reference, summary: struct {
			width, height float64
			viewBoxMinX, viewBoxMinY, viewBoxWidth, viewBoxHeight float64
		}{referenceSummary.width, referenceSummary.height, referenceSummary.viewBoxMinX, referenceSummary.viewBoxMinY, referenceSummary.viewBoxWidth, referenceSummary.viewBoxHeight}},
	} {
		imageBounds, imageCount, err := embeddedSVGImageBounds(document.data)
		if err != nil { t.Fatalf("%s image geometry: %v", document.name, err) }
		if imageCount != 1 { t.Fatalf("%s embedded image count = %d; want exactly one", document.name, imageCount) }
		want := svgReferenceImageBounds{
			minX: document.summary.viewBoxMinX,
			minY: document.summary.viewBoxMinY,
			maxX: document.summary.viewBoxMinX + document.summary.viewBoxWidth,
			maxY: document.summary.viewBoxMinY + document.summary.viewBoxHeight,
		}
		for _, dimension := range []struct{name string; got, want float64}{
			{"left", imageBounds.minX, want.minX}, {"top", imageBounds.minY, want.minY},
			{"right", imageBounds.maxX, want.maxX}, {"bottom", imageBounds.maxY, want.maxY},
		} {
			if math.Abs(dimension.got-dimension.want) > geometryTolerance {
				t.Errorf("%s embedded image %s edge = %.4f; viewBox edge = %.4f (tolerance %.4f)",
					document.name, dimension.name, dimension.got, dimension.want, geometryTolerance)
			}
		}
	}
	generatedImage, err := decodeEmbeddedPNG("generated", generated.Bytes())
	if err != nil {
		t.Fatal(err)
	}
	referenceImage, err := decodeEmbeddedPNG("same-name reference", reference)
	if err != nil {
		t.Fatal(err)
	}
	colorPlanes := func(img image.Image) [3][]byte {
		bounds := img.Bounds()
		planes := [3][]byte{
			make([]byte, bounds.Dx()*bounds.Dy()),
			make([]byte, bounds.Dx()*bounds.Dy()),
			make([]byte, bounds.Dx()*bounds.Dy()),
		}
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				red, green, blue, alpha := img.At(x, y).RGBA()
				channels := [3]uint32{red, green, blue}
				index := (y-bounds.Min.Y)*bounds.Dx() + x-bounds.Min.X
				for channel, sample := range channels {
					// RGBA returns premultiplied samples. Composite each channel
					// over white so transparent pixels compare by visible output.
					composited := sample + 0xffff - alpha
					if composited > 0xffff {
						composited = 0xffff
					}
					planes[channel][index] = byte((composited + 128) / 257)
				}
			}
		}
		return planes
	}
	generatedBounds, referenceBounds := generatedImage.Bounds(), referenceImage.Bounds()
	if generatedBounds.Empty() || referenceBounds.Empty() {
		t.Fatalf("embedded PNG dimensions are empty: generated=%v reference=%v", generatedBounds, referenceBounds)
	}
	generatedPlanes, referencePlanes := colorPlanes(generatedImage), colorPlanes(referenceImage)
	var totalDifference int64
	for channel := range generatedPlanes {
		resampled, err := areaAverageGrayForReference(
			generatedPlanes[channel], generatedBounds.Dx(), generatedBounds.Dy(),
			referenceBounds.Dx(), referenceBounds.Dy())
		if err != nil {
			t.Fatalf("normalize generated SVG embedded PNG channel %d to reference dimensions: %v", channel, err)
		}
		for index, want := range referencePlanes[channel] {
			difference := int(resampled[index]) - int(want)
			if difference < 0 {
				difference = -difference
			}
			totalDifference += int64(difference)
		}
	}

	meanAbsoluteError := float64(totalDifference) / float64(3*referenceBounds.Dx()*referenceBounds.Dy())
	if meanAbsoluteError > 24 {
		t.Fatalf("generated SVG embedded PNG RGB channels differ from same-name SVG reference payload: mean absolute error %.2f/255; want <= 24/255",
			meanAbsoluteError)
	}
}



// indexEPSPNGReferences indexes PNG filenames by a case-insensitive stem.
// Duplicate stems are rejected so corpus pairing never depends on directory order.
func indexEPSPNGReferences(names []string) (map[string]string, error) {
	references := make(map[string]string)
	for _, name := range names {
		if !strings.EqualFold(filepath.Ext(name), ".png") {
			continue
		}
		stem := strings.TrimSuffix(name, filepath.Ext(name))
		key := strings.ToLower(stem)
		if previous, exists := references[key]; exists {
			return nil, fmt.Errorf("ambiguous same-name PNG references %q and %q", previous, name)
		}
		references[key] = name
	}
	return references, nil
}

func TestIndexEPSPNGReferences(t *testing.T) {
	t.Run("matches extension and stem case-insensitively", func(t *testing.T) {
		references, err := indexEPSPNGReferences([]string{"icon.EPS", "Icon.PNG", "ignored.pdf"})
		if err != nil {
			t.Fatalf("index EPS/PNG references: %v", err)
		}
		if got := references["icon"]; got != "Icon.PNG" {
			t.Fatalf("reference for icon = %q, want Icon.PNG", got)
		}
	})
	t.Run("rejects duplicate normalized stems", func(t *testing.T) {
		if _, err := indexEPSPNGReferences([]string{"icon.png", "ICON.PNG"}); err == nil {
			t.Fatal("duplicate case-insensitive PNG stems were accepted")
		}
	})
	t.Run("ignores non-PNG files", func(t *testing.T) {
		references, err := indexEPSPNGReferences([]string{"icon.eps", "icon.svg", "icon.pdf"})
		if err != nil {
			t.Fatalf("index non-PNG files: %v", err)
		}
		if len(references) != 0 {
			t.Fatalf("indexed references = %v, want none", references)
		}
	})
}

// TestEPSRepositoryCorpusPNGReferenceCoverage verifies same-name PNG references
// for the complete EPS corpus and checks every paired PNG's decodable dimensions.
func TestEPSRepositoryCorpusPNGReferenceCoverage(t *testing.T) {
	const corpusRoot = "../eps"
	const knownMissingPNGReference = "ps-samples/00dingens__Postscript__Postscript-master__Optische1 Kopie.eps"

	namesByDirectory := make(map[string][]string)
	err := filepath.WalkDir(corpusRoot, func(path string, entry os.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if entry.IsDir() {
			return nil
		}
		ext := filepath.Ext(entry.Name())
		if strings.EqualFold(ext, ".eps") || strings.EqualFold(ext, ".png") {
			directory := filepath.Dir(path)
			namesByDirectory[directory] = append(namesByDirectory[directory], entry.Name())
		}
		return nil
	})
	if err != nil {
		t.Fatalf("walk EPS corpus %q: %v", corpusRoot, err)
	}

	var epsCount, pngPairCount, missingPNGCount int
	seenKnownMissing := false
	for directory, names := range namesByDirectory {
		references, err := indexEPSPNGReferences(names)
		if err != nil {
			t.Fatalf("index PNG references in %q: %v", directory, err)
		}
		for _, name := range names {
			if !strings.EqualFold(filepath.Ext(name), ".eps") {
				continue
			}
			epsCount++
			stem := strings.TrimSuffix(name, filepath.Ext(name))
			pngName, exists := references[strings.ToLower(stem)]
			if !exists {
				relativePath, err := filepath.Rel(corpusRoot, filepath.Join(directory, name))
				if err != nil {
					t.Fatalf("make corpus-relative EPS path for %q: %v", name, err)
				}
				if filepath.ToSlash(relativePath) == knownMissingPNGReference {
					seenKnownMissing = true
					missingPNGCount++
					continue
				}
				t.Errorf("EPS source %q has no same-directory PNG reference", filepath.Join(directory, name))
				continue
			}

			pngPath := filepath.Join(directory, pngName)
			fmt.Printf("validating EPS corpus PNG reference header: %s\n", pngPath)
			file, err := os.Open(pngPath)
			if err != nil {
				t.Errorf("open same-name PNG reference %q: %v", pngPath, err)
				continue
			}
			config, decodeErr := png.DecodeConfig(file)
			fmt.Printf("finished decoding EPS corpus PNG reference header: %s\n", pngPath)
			closeErr := file.Close()
			fmt.Printf("closed EPS corpus PNG reference: %s\n", pngPath)
			if decodeErr != nil {
				t.Errorf("decode same-name PNG reference header %q: %v", pngPath, decodeErr)
				continue
			}
			if closeErr != nil {
				t.Errorf("close same-name PNG reference %q: %v", pngPath, closeErr)
				continue
			}
			if config.Width <= 0 || config.Height <= 0 {
				t.Errorf("same-name PNG reference %q has invalid dimensions %dx%d", pngPath, config.Width, config.Height)
				continue
			}
			pngPairCount++
		}
	}
	if epsCount == 0 {
		t.Fatal("no EPS sources found in repository corpus")
	}
	if !seenKnownMissing {
		t.Errorf("known EPS source without a PNG reference %q was not encountered; remove the stale exception", knownMissingPNGReference)
	}
	if missingPNGCount != 1 {
		t.Errorf("EPS sources without PNG references = %d; want exactly one explicitly tracked legacy exception", missingPNGCount)
	}
	if pngPairCount+missingPNGCount != epsCount {
		t.Fatalf("same-name EPS/PNG pairs plus known exceptions = %d; want one entry for each of %d EPS sources", pngPairCount+missingPNGCount, epsCount)
	}
	t.Logf("verified %d same-directory EPS/PNG pairs with valid dimensions across %d directories; %d explicitly tracked EPS source has no PNG reference",
		pngPairCount, len(namesByDirectory), missingPNGCount)
}


// pdfContentStreamHasPaintOperator reports whether decoded page content contains
// an actual PDF painting operator. Operand text, comments, names, and hex strings
// are deliberately ignored so a non-empty but visually blank stream is not accepted.
func pdfContentStreamHasPaintOperator(content []byte) bool {
	isWhitespace := func(value byte) bool {
		return value == 0 || value == 9 || value == 10 || value == 12 || value == 13 || value == 32
	}
	isDelimiter := func(value byte) bool {
		return isWhitespace(value) || bytes.IndexByte([]byte("()<>[]{}/%"), value) >= 0
	}
	for i := 0; i < len(content); {
		if isWhitespace(content[i]) {
			i++
			continue
		}
		if content[i] == '%' {
			for i < len(content) && content[i] != '\r' && content[i] != '\n' {
				i++
			}
			continue
		}
		if content[i] == '(' {
			i++
			depth := 1
			for i < len(content) && depth > 0 {
				switch content[i] {
				case '\\':
					i++
					if i < len(content) {
						i++
					}
				case '(':
					depth++
					i++
				case ')':
					depth--
					i++
				default:
					i++
				}
			}
			continue
		}
		if content[i] == '<' && (i+1 >= len(content) || content[i+1] != '<') {
			i++
			for i < len(content) && content[i] != '>' {
				i++
			}
			if i < len(content) {
				i++
			}
			continue
		}
		if content[i] == '/' {
			i++
			for i < len(content) && !isDelimiter(content[i]) {
				i++
			}
			continue
		}
		if bytes.ContainsRune([]byte("[]{}<>"), rune(content[i])) {
			i++
			continue
		}
		start := i
		for i < len(content) && !isDelimiter(content[i]) {
			i++
		}
		if start == i {
			i++
			continue
		}
		token := string(content[start:i])
		if token == "BI" {
			if _, ok := pdfInlineImageEnd(content, i); ok {
				return true
			}
			// Inline-image data is binary and must never be tokenized as
			// ordinary content operators, even if its bytes resemble "S".
			return false
		}
		switch token {
		case "S", "s", "f", "F", "f*", "B", "B*", "b", "b*", "Tj", "TJ", "'", "\"", "Do", "sh":
			return true
		}
	}
	return false
}

// pdfInlineImageEnd locates the end of a PDF inline image beginning after BI.
// Inline-image data is opaque: painting-looking bytes inside it are not
// standalone content operators. The delimiter checks follow the PDF inline
// image convention of a whitespace-delimited ID and EI marker.
func pdfInlineImageEnd(content []byte, afterBI int) (int, bool) {
	isWhitespace := func(value byte) bool {
		return value == 0 || value == 9 || value == 10 || value == 12 || value == 13 || value == 32
	}
	isDelimiter := func(value byte) bool {
		return isWhitespace(value) || bytes.IndexByte([]byte("()<>[]{}/%"), value) >= 0
	}

	// Find the ID keyword in the inline-image dictionary, not merely the
	// first matching byte sequence. Inline-image values can contain strings,
	// comments, names, arrays, and nested dictionaries with arbitrary text.
	i := afterBI
	arrayDepth, dictionaryDepth := 0, 0
	id := -1
	for i < len(content) {
		if isWhitespace(content[i]) {
			i++
			continue
		}
		switch content[i] {
		case '%':
			for i < len(content) && content[i] != '\r' && content[i] != '\n' {
				i++
			}
			continue
		case '(':
			i++
			depth := 1
			for i < len(content) && depth > 0 {
				switch content[i] {
				case '\\':
					i++
					if i < len(content) {
						i++
					}
				case '(':
					depth++
					i++
				case ')':
					depth--
					i++
				default:
					i++
				}
			}
			if depth != 0 {
				return len(content), false
			}
			continue
		case '<':
			if i+1 < len(content) && content[i+1] == '<' {
				dictionaryDepth++
				i += 2
				continue
			}
			i++
			for i < len(content) && content[i] != '>' {
				i++
			}
			if i >= len(content) {
				return len(content), false
			}
			i++
			continue
		case '>':
			if i+1 < len(content) && content[i+1] == '>' {
				if dictionaryDepth == 0 {
					return len(content), false
				}
				dictionaryDepth--
				i += 2
				continue
			}
			return len(content), false
		case '[':
			arrayDepth++
			i++
			continue
		case ']':
			if arrayDepth == 0 {
				return len(content), false
			}
			arrayDepth--
			i++
			continue
		case '/':
			// A name operand such as /ID is not the ID separator keyword.
			i++
			for i < len(content) && !isDelimiter(content[i]) {
				i++
			}
			continue
		}

		start := i
		for i < len(content) && !isDelimiter(content[i]) {
			i++
		}
		if start == i {
			i++
			continue
		}
		if arrayDepth == 0 && dictionaryDepth == 0 &&
			bytes.Equal(content[start:i], []byte("ID")) {
			if i >= len(content) || !isWhitespace(content[i]) {
				return len(content), false
			}
			id = i
			break
		}
	}
	if id < 0 {
		return len(content), false
	}

	// ID is followed by one whitespace separator; CRLF is a single logical
	// line ending and must be consumed together.
	if content[id] == '\r' && id+1 < len(content) && content[id+1] == '\n' {
		id += 2
	} else {
		id++
	}
	for offset := id + 1; offset+2 <= len(content); offset++ {
		if content[offset] == 'E' && content[offset+1] == 'I' &&
			isWhitespace(content[offset-1]) &&
			(offset+2 == len(content) || isDelimiter(content[offset+2])) {
			return offset + 2, true
		}
	}
	return len(content), false
}
func TestPDFContentStreamHasPaintOperator(t *testing.T) {
	for _, test := range []struct {
		name string
		data string
		want bool
	}{
		{name: "stroke", data: "0 0 m 10 10 l S", want: true},
		{name: "fill", data: "0 0 10 10 re f", want: true},
		{name: "text", data: "(hello) Tj", want: true},
		{name: "xobject", data: "/Im0 Do", want: true},
		{name: "shading", data: "/Sh0 sh", want: true},
		{name: "inline image", data: "BI /W 1 /H 1 /BPC 8 /CS /G ID \\x00 EI Q", want: true},
		{name: "unterminated inline image payload", data: "BI /W 1 /H 1 /BPC 8 /CS /G ID S f Do", want: false},
		{name: "inline image ID inside comment", data: "BI /W 1 % ID\n /H 1 /BPC 8 /CS /G ID \x00 EI", want: true},
		{name: "inline image ID inside literal string", data: "BI /W (ID) /H 1 /BPC 8 /CS /G ID \x00 EI", want: true},
		{name: "inline image ID inside hex string", data: "BI /W <4944> /H 1 /BPC 8 /CS /G ID \x00 EI", want: true},
		{name: "inline image ID inside array", data: "BI /W [1 ID 2] /H 1 /BPC 8 /CS /G ID \x00 EI", want: true},
		{name: "inline image ID inside nested dictionary", data: "BI /W << /Fake ID >> /H 1 /BPC 8 /CS /G ID \x00 EI", want: true},
		{name: "inline image CRLF separator", data: "BI /W 1 /H 1 /BPC 8 /CS /G ID\r\n\x00 EI", want: true},
		{name: "paint-like text", data: "(S f Do Tj) Tm", want: false},
		{name: "comment", data: "% S f Do\nq Q", want: false},
		{name: "name operand", data: "/S /f /Do q Q", want: false},
		{name: "hex string", data: "<53206620446f> Tm", want: false},
		{name: "empty graphics state", data: "q 1 0 0 1 0 0 cm Q", want: false},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := pdfContentStreamHasPaintOperator([]byte(test.data)); got != test.want {
				t.Fatalf("pdfContentStreamHasPaintOperator(%q) = %v; want %v", test.data, got, test.want)
			}
		})
	}
}

// TestRenderPSamplesAllPDFReferenceContent validates every same-name EPS/PDF
// pair in the flat PostScript sample corpus. The broader repository test above
// deliberately samples expensive multi-backend renders; this bounded check
// makes sure no reference PDF in ps-samples is omitted from structural
// content-stream validation.
func TestRenderPSamplesAllPDFReferenceContent(t *testing.T) {
	const corpusDir = "../eps/ps-samples"
	entries, err := os.ReadDir(corpusDir)
	if err != nil {
		t.Fatalf("read PostScript sample corpus directory %q: %v", corpusDir, err)
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	pdfReferences, err := indexEPSPDFReferences(names)
	if err != nil {
		t.Fatalf("index PostScript sample PDF references: %v", err)
	}

	compared := 0
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".eps") {
			continue
		}
		stem := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		pdfName, exists := pdfReferences[strings.ToLower(stem)]
		if !exists {
			t.Errorf("EPS source %q has no same-name PDF reference in %q", entry.Name(), corpusDir)
			continue
		}
		compared++
		sourcePath := filepath.Join(corpusDir, entry.Name())
		referencePath := filepath.Join(corpusDir, pdfName)
		t.Run(stem, func(t *testing.T) {
			source, err := os.ReadFile(sourcePath)
			if err != nil {
				t.Fatalf("read same-name EPS source %q: %v", sourcePath, err)
			}
			if len(source) == 0 {
				t.Fatal("same-name EPS source is empty")
			}
			info, err := document.Parse(source)
			if err != nil {
				t.Fatalf("parse same-name EPS source: %v", err)
			}
			bounds, ok := info.PageBounds()
			if !ok || bounds.Width() <= 0 || bounds.Height() <= 0 {
				t.Fatalf("same-name EPS source has invalid page bounds: bounds=%v ok=%v", bounds, ok)
			}
			reference, err := os.ReadFile(referencePath)
			if err != nil {
				t.Fatalf("read same-name PDF reference %q: %v", referencePath, err)
			}
			if !bytes.HasPrefix(reference, []byte("%PDF-")) {
				t.Fatalf("same-name PDF reference %q has no PDF signature", referencePath)
			}
			width, height, err := pdfMediaBoxSize(reference)
			if err != nil {
				t.Fatalf("read same-name PDF MediaBox: %v", err)
			}
			if width <= 0 || height <= 0 {
				t.Fatalf("same-name PDF reference has invalid MediaBox %.4f x %.4f pt", width, height)
			}
			// Reference PDFs may intentionally use a page larger than the EPS
			// artwork (for example, a page-layout or print-ready document).
			// Validate that the reference has usable geometry, but compare EPS
			// page bounds only with the PDF generated by this renderer.
			contentsAt := bytes.Index(reference, []byte("/Contents "))
			if contentsAt < 0 {
				t.Fatal("same-name PDF reference page has no content reference")
			}
			var contentObject int
			if _, err := fmt.Sscanf(string(reference[contentsAt:]), "/Contents %d 0 R", &contentObject); err != nil || contentObject <= 0 {
				t.Fatalf("parse same-name PDF content object reference: object=%d err=%v", contentObject, err)
			}
			content := pdfPageContentStreamForReferenceTest(t, reference, contentObject)
			if len(bytes.TrimSpace(content)) == 0 {
				t.Fatal("same-name PDF reference page content stream is empty")
			}

			// Validate the conversion itself for every paired real PostScript
			// sample, not only the existence of a structurally valid reference.
			var generated bytes.Buffer
			if _, err := RenderPDF(source, &generated, Options{}); err != nil {
				t.Fatalf("render same-name EPS source to PDF: %v", err)
			}
			generatedPDF := generated.Bytes()
			if !bytes.HasPrefix(generatedPDF, []byte("%PDF-")) {
				t.Fatal("generated PDF has no PDF signature")
			}
			generatedWidth, generatedHeight, err := pdfMediaBoxSize(generatedPDF)
			if err != nil {
				t.Fatalf("read generated PDF MediaBox: %v", err)
			}
			const geometryTolerance = 0.01
			if math.Abs(generatedWidth-bounds.Width()) > geometryTolerance ||
				math.Abs(generatedHeight-bounds.Height()) > geometryTolerance {
				t.Fatalf("generated PDF MediaBox = %.4f x %.4f pt; EPS page bounds = %.4f x %.4f pt",
					generatedWidth, generatedHeight, bounds.Width(), bounds.Height())
			}
			generatedContentsAt := bytes.Index(generatedPDF, []byte("/Contents "))
			if generatedContentsAt < 0 {
				t.Fatal("generated PDF page has no content reference")
			}
			var generatedContentObject int
			if _, err := fmt.Sscanf(string(generatedPDF[generatedContentsAt:]), "/Contents %d 0 R", &generatedContentObject); err != nil || generatedContentObject <= 0 {
				t.Fatalf("parse generated PDF content object reference: object=%d err=%v", generatedContentObject, err)
			}
			generatedContent := pdfPageContentStreamForReferenceTest(t, generatedPDF, generatedContentObject)
			if len(bytes.TrimSpace(generatedContent)) == 0 {
				t.Fatal("generated PDF page content stream is empty")
			}
			if !pdfContentStreamHasPaintOperator(generatedContent) {
				t.Fatal("generated PDF page content stream has no recognized painting operator")
			}
		})
	}
	if compared == 0 {
		t.Fatal("no same-name EPS/PDF pairs found in PostScript sample corpus")
	}
	t.Logf("rendered %d real EPS sources to PDF and validated generated page geometry/content against same-name PDF references in %q", compared, corpusDir)
}
