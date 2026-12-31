package filters

import (
	"compress/zlib"
	"fmt"
	"io"
)

// NewFlateReader creates a streaming reader for the zlib-wrapped DEFLATE data
// used by PostScript FlateDecode. It does not close the underlying source.
func NewFlateReader(source io.Reader) (io.ReadCloser, error) {
	if source == nil {
		return nil, fmt.Errorf("filters: nil Flate source")
	}
	reader, err := zlib.NewReader(source)
	if err != nil {
		return nil, fmt.Errorf("filters: initialize FlateDecode: %w", err)
	}
	return reader, nil
}
