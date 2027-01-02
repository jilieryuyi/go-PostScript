// Package filters provides streaming PostScript filter readers.
package filters

import (
	"encoding/ascii85"
	"fmt"
	"io"
)

// singleByteReader prevents a decoder from reading beyond a filter's encoded
// boundary on a shared currentfile stream. It deliberately trades throughput
// for correct ownership of bytes following the ASCII85 end marker.
type singleByteReader struct {
	source io.Reader
}

func (r singleByteReader) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	return r.source.Read(p[:1])
}

// ascii85TerminatorReader removes the PostScript ASCII85 end marker before the
// Go decoder sees it. It never reads beyond the two-byte marker and preserves
// a non-terminating '~' sequence for the decoder to reject as malformed data.
type ascii85TerminatorReader struct {
	source  io.Reader
	pending byte
	hasPending bool
	ended bool
}

func (r *ascii85TerminatorReader) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	if r.ended {
		return 0, io.EOF
	}
	if r.hasPending {
		p[0] = r.pending
		r.hasPending = false
		return 1, nil
	}

	var one [1]byte
	n, err := r.source.Read(one[:])
	if n == 0 {
		return 0, err
	}
	if one[0] != '~' {
		p[0] = one[0]
		return 1, nil
	}

	var next [1]byte
	n, nextErr := r.source.Read(next[:])
	if n == 1 && next[0] == '>' {
		r.ended = true
		return 0, io.EOF
	}
	p[0] = '~'
	if n == 1 {
		r.pending = next[0]
		r.hasPending = true
	}
	if n == 0 && nextErr != nil && nextErr != io.EOF {
		return 1, nil
	}
	return 1, nil
}

// NewASCII85Reader creates a streaming PostScript ASCII85 decoder. It consumes
// the required ~> end marker but leaves all following PostScript bytes unread.
func NewASCII85Reader(source io.Reader) (io.Reader, error) {
	if source == nil {
		return nil, fmt.Errorf("filters: nil ASCII85 source")
	}
	bounded := singleByteReader{source: source}
	return ascii85.NewDecoder(&ascii85TerminatorReader{source: bounded}), nil
}
