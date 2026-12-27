package render

import (
	"context"
	"errors"
	"fmt"
	"image/color"
	"io"

	"github.com/jilieryuyi/go-PostScript/document"
	"github.com/jilieryuyi/go-PostScript/raster"
)

// readDocument consumes a PS/EPS stream in bounded chunks. MaxInputBytes is
// enforced before appending each chunk; zero preserves the byte-slice APIs'
// unrestricted input-size behavior.
func readDocument(reader io.Reader, options Options) ([]byte, error) {
	if reader == nil || options.MaxInputBytes < 0 {
		return nil, ErrInvalidOptions
	}
	if options.Context != nil {
		if err := options.Context.Err(); err != nil {
			return nil, err
		}
	}

	const chunkSize = 32 * 1024
	buffer := make([]byte, chunkSize)
	var data []byte
	emptyReads := 0
	for {
		if options.Context != nil {
			if err := options.Context.Err(); err != nil {
				return nil, err
			}
		}
		n, err := reader.Read(buffer)
		// A reader may unblock because its context was canceled while Read was
		// in progress. Check again before accepting bytes or treating EOF as a
		// successful completion, including the final read.
		if options.Context != nil {
			if contextErr := options.Context.Err(); contextErr != nil {
				return nil, contextErr
			}
		}
		if n > 0 {
			emptyReads = 0
			if options.MaxInputBytes > 0 &&
				int64(len(data)) > options.MaxInputBytes-int64(n) {
				return nil, ErrInputTooLarge
			}
			data = append(data, buffer[:n]...)
		} else if err == nil {
			emptyReads++
			if emptyReads >= 100 {
				return nil, io.ErrNoProgress
			}
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				return data, nil
			}
			return nil, fmt.Errorf("render: read PS/EPS input: %w", err)
		}
	}
}

// RenderReader renders a PS/EPS document read from reader. Input is buffered
// before interpretation; set Options.MaxInputBytes to bound that buffer.
func RenderReader(reader io.Reader, options Options) (*raster.Surface, document.Info, error) {
	data, err := readDocument(reader, options)
	if err != nil {
		return nil, document.Info{}, err
	}
	return Render(data, options)
}

// RenderPagesReader is the reader-based counterpart of RenderPages.
func RenderPagesReader(reader io.Reader, options Options) ([]*raster.Surface, document.Info, error) {
	data, err := readDocument(reader, options)
	if err != nil {
		return nil, document.Info{}, err
	}
	return RenderPages(data, options)
}

// RenderPNGReader is the reader-based counterpart of RenderPNG.
func RenderPNGReader(reader io.Reader, writer io.Writer, options Options) (document.Info, error) {
	data, err := readDocument(reader, options)
	if err != nil {
		return document.Info{}, err
	}
	return RenderPNG(data, writer, options)
}

// RenderJPEGReader is the reader-based counterpart of RenderJPEG.
func RenderJPEGReader(reader io.Reader, writer io.Writer, quality int, background color.Color, options Options) (document.Info, error) {
	data, err := readDocument(reader, options)
	if err != nil {
		return document.Info{}, err
	}
	return RenderJPEG(data, writer, quality, background, options)
}

// RenderSVGReader is the reader-based counterpart of RenderSVG.
func RenderSVGReader(reader io.Reader, writer io.Writer, options Options) (document.Info, error) {
	data, err := readDocument(reader, options)
	if err != nil {
		return document.Info{}, err
	}
	return RenderSVG(data, writer, options)
}

// RenderPDFReader is the reader-based counterpart of RenderPDF.
func RenderPDFReader(reader io.Reader, writer io.Writer, options Options) (document.Info, error) {
	data, err := readDocument(reader, options)
	if err != nil {
		return document.Info{}, err
	}
	return RenderPDF(data, writer, options)
}

// RenderPNGPagesReader is the reader-based counterpart of RenderPNGPages.
func RenderPNGPagesReader(reader io.Reader, options Options) ([][]byte, document.Info, error) {
	data, err := readDocument(reader, options)
	if err != nil {
		return nil, document.Info{}, err
	}
	return RenderPNGPages(data, options)
}

// RenderJPEGPagesReader is the reader-based counterpart of RenderJPEGPages.
func RenderJPEGPagesReader(reader io.Reader, quality int, background color.Color, options Options) ([][]byte, document.Info, error) {
	data, err := readDocument(reader, options)
	if err != nil {
		return nil, document.Info{}, err
	}
	return RenderJPEGPages(data, quality, background, options)
}

// RenderSVGPagesReader is the reader-based counterpart of RenderSVGPages.
func RenderSVGPagesReader(reader io.Reader, options Options) ([][]byte, document.Info, error) {
	data, err := readDocument(reader, options)
	if err != nil {
		return nil, document.Info{}, err
	}
	return RenderSVGPages(data, options)
}
