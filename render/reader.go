package render

import (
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
	if reader == nil {
		return nil, ErrInvalidOptions
	}
	// Validate every render limit before consuming a potentially expensive or
	// non-rewindable input stream. All Reader APIs share this preflight.
	if err := validateRenderOptions(options); err != nil {
		return nil, err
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
		if n < 0 || n > len(buffer) {
			return nil, fmt.Errorf("render: invalid PS/EPS reader count %d for buffer length %d: %w", n, len(buffer), io.ErrShortBuffer)
		}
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
	if writer == nil {
		return document.Info{}, fmt.Errorf("render: nil PNG writer")
	}
	data, err := readDocument(reader, options)
	if err != nil {
		return document.Info{}, err
	}
	return RenderPNG(data, writer, options)
}

// RenderJPEGReader is the reader-based counterpart of RenderJPEG.
func RenderJPEGReader(reader io.Reader, writer io.Writer, quality int, background color.Color, options Options) (document.Info, error) {
	if writer == nil {
		return document.Info{}, fmt.Errorf("render: nil JPEG writer")
	}
	if quality < 1 || quality > 100 {
		return document.Info{}, raster.ErrInvalidJPEGQuality
	}
	data, err := readDocument(reader, options)
	if err != nil {
		return document.Info{}, err
	}
	return RenderJPEG(data, writer, quality, background, options)
}

// RenderSVGReader is the reader-based counterpart of RenderSVG.
func RenderSVGReader(reader io.Reader, writer io.Writer, options Options) (document.Info, error) {
	if writer == nil {
		return document.Info{}, fmt.Errorf("render: nil SVG writer")
	}
	data, err := readDocument(reader, options)
	if err != nil {
		return document.Info{}, err
	}
	return RenderSVG(data, writer, options)
}

// RenderPDFReader is the reader-based counterpart of RenderPDF.
func RenderPDFReader(reader io.Reader, writer io.Writer, options Options) (document.Info, error) {
	if writer == nil {
		return document.Info{}, fmt.Errorf("render: nil PDF writer")
	}
	data, err := readDocument(reader, options)
	if err != nil {
		return document.Info{}, err
	}
	return RenderPDF(data, writer, options)
}

// RenderPDFPageSelectionReader is the reader-based counterpart of
// RenderPDFPageSelection.
func RenderPDFPageSelectionReader(reader io.Reader, writer io.Writer, options Options, spec string) (document.Info, error) {
	if writer == nil {
		return document.Info{}, fmt.Errorf("render: nil PDF writer")
	}
	if _, err := parsePageSelection(spec); err != nil {
		return document.Info{}, err
	}
	if err := validateRenderOptions(options); err != nil {
		return document.Info{}, err
	}
	data, err := readDocument(reader, options)
	if err != nil {
		return document.Info{}, err
	}
	return RenderPDFPageSelection(data, writer, options, spec)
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
	if quality < 1 || quality > 100 {
		return nil, document.Info{}, raster.ErrInvalidJPEGQuality
	}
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

 
// RenderPNGPageSelectionReader renders and encodes only the pages selected by
// spec. Page numbers in spec are one-based; ranges and comma-separated
// selections follow RenderPNGPageSelection.
func RenderPNGPageSelectionReader(reader io.Reader, options Options, spec string) ([][]byte, document.Info, error) {
	if _, err := parsePageSelection(spec); err != nil {
		return nil, document.Info{}, err
	}
	data, err := readDocument(reader, options)
	if err != nil {
		return nil, document.Info{}, err
	}
	return RenderPNGPageSelection(data, options, spec)
}

// RenderJPEGPageSelectionReader is the reader-based counterpart of
// RenderJPEGPageSelection.
func RenderJPEGPageSelectionReader(reader io.Reader, quality int, background color.Color, options Options, spec string) ([][]byte, document.Info, error) {
	if quality < 1 || quality > 100 {
		return nil, document.Info{}, raster.ErrInvalidJPEGQuality
	}
	if _, err := parsePageSelection(spec); err != nil {
		return nil, document.Info{}, err
	}
	data, err := readDocument(reader, options)
	if err != nil {
		return nil, document.Info{}, err
	}
	return RenderJPEGPageSelection(data, quality, background, options, spec)
}

// RenderSVGPageSelectionReader is the reader-based counterpart of
// RenderSVGPageSelection.
func RenderSVGPageSelectionReader(reader io.Reader, options Options, spec string) ([][]byte, document.Info, error) {
	if _, err := parsePageSelection(spec); err != nil {
		return nil, document.Info{}, err
	}
	data, err := readDocument(reader, options)
	if err != nil {
		return nil, document.Info{}, err
	}
	return RenderSVGPageSelection(data, options, spec)
}

// RenderPNGPageSelectionEachReader renders selected pages and delivers each
// encoded PNG immediately in document order. The callback receives a
// zero-based page index; copy encoded if it must outlive the callback.
func RenderPNGPageSelectionEachReader(reader io.Reader, options Options, spec string, deliver func(pageIndex int, encoded []byte) error) (document.Info, error) {
	if _, err := parsePageSelection(spec); err != nil {
		return document.Info{}, err
	}
	if deliver == nil {
		return document.Info{}, fmt.Errorf("render: nil page delivery callback")
	}
	data, err := readDocument(reader, options)
	if err != nil {
		return document.Info{}, err
	}
	return RenderPNGPageSelectionEach(data, options, spec, deliver)
}

// RenderPNGPagesEachReader is the reader-based counterpart of
// RenderPNGPagesEach.
func RenderPNGPagesEachReader(reader io.Reader, options Options, deliver func(pageIndex int, encoded []byte) error) (document.Info, error) {
	return RenderPNGPageSelectionEachReader(reader, options, "", deliver)
}

// RenderJPEGPageSelectionEachReader renders selected pages and delivers each
// encoded JPEG immediately in document order. The callback receives a
// zero-based page index; copy encoded if it must outlive the callback.
func RenderJPEGPageSelectionEachReader(reader io.Reader, quality int, background color.Color, options Options, spec string, deliver func(pageIndex int, encoded []byte) error) (document.Info, error) {
	if quality < 1 || quality > 100 {
		return document.Info{}, raster.ErrInvalidJPEGQuality
	}
	if _, err := parsePageSelection(spec); err != nil {
		return document.Info{}, err
	}
	if deliver == nil {
		return document.Info{}, fmt.Errorf("render: nil page delivery callback")
	}
	data, err := readDocument(reader, options)
	if err != nil {
		return document.Info{}, err
	}
	return RenderJPEGPageSelectionEach(data, quality, background, options, spec, deliver)
}

// RenderJPEGPagesEachReader is the reader-based counterpart of
// RenderJPEGPagesEach.
func RenderJPEGPagesEachReader(reader io.Reader, quality int, background color.Color, options Options, deliver func(pageIndex int, encoded []byte) error) (document.Info, error) {
	return RenderJPEGPageSelectionEachReader(reader, quality, background, options, "", deliver)
}
