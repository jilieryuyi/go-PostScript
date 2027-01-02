package filters

import (
	"compress/zlib"
	"errors"
	"fmt"
	"io"
)

type lazyFlateReader struct {
	source io.Reader
	reader io.ReadCloser
	initErr error
	closed bool
}

func (r *lazyFlateReader) Read(p []byte) (int, error) {
	if len(p) == 0 {
		return 0, nil
	}
	if r.closed {
		return 0, errors.New("filters: read from closed FlateDecode stream")
	}
	if r.reader == nil && r.initErr == nil {
		r.reader, r.initErr = zlib.NewReader(r.source)
		if r.initErr != nil {
			r.initErr = fmt.Errorf("filters: initialize FlateDecode: %w", r.initErr)
		}
	}
	if r.initErr != nil {
		return 0, r.initErr
	}
	return r.reader.Read(p)
}

func (r *lazyFlateReader) Close() error {
	if r == nil || r.closed {
		return nil
	}
	r.closed = true
	if r.reader != nil {
		return r.reader.Close()
	}
	return nil
}

// NewFlateReader creates a lazy streaming reader for the zlib-wrapped DEFLATE
// data used by PostScript FlateDecode. It does not inspect or consume source
// bytes until the first Read, and it never closes the caller-owned source.
func NewFlateReader(source io.Reader) (io.ReadCloser, error) {
	if source == nil {
		return nil, fmt.Errorf("filters: nil Flate source")
	}
	return &lazyFlateReader{source: source}, nil
}
