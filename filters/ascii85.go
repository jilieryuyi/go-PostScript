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

// NewASCII85Reader creates a streaming ASCII85 decoder. The source is read at
// most one byte at a time so the decoder cannot consume PostScript tokens that
// follow the ASCII85 ~> terminator from a shared currentfile stream.
func NewASCII85Reader(source io.Reader) (io.Reader, error) {
	if source == nil {
		return nil, fmt.Errorf("filters: nil ASCII85 source")
	}
	return ascii85.NewDecoder(singleByteReader{source: source}), nil
}
