package render

import (
	"bytes"
	"context"
	"errors"
	"io"
	"strings"
	"testing"
)

type readerError struct{}

func (readerError) Read([]byte) (int, error) { return 0, errors.New("source failure") }

type invalidCountReader int

func (r invalidCountReader) Read(buffer []byte) (int, error) {
	return int(r), nil
}

type emptyReader struct{}

func (emptyReader) Read([]byte) (int, error) { return 0, nil }

type countingReader struct {
	reads int
}

func (r *countingReader) Read([]byte) (int, error) {
	r.reads++
	return 0, io.EOF
}

type cancelingReader struct {
	cancel context.CancelFunc
	data   []byte
}

func (r cancelingReader) Read(buffer []byte) (int, error) {
	n := copy(buffer, r.data)
	r.cancel()
	return n, io.EOF
}

func TestReadDocumentLimitsAndPropagatesInputErrors(t *testing.T) {
	const source = "%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 10 10\n%%EOF\n"
	tests := []struct {
		name    string
		reader  io.Reader
		options Options
		wantErr error
	}{
		{name: "within limit", reader: strings.NewReader(source), options: Options{MaxInputBytes: int64(len(source))}},
		{name: "exceeds limit", reader: strings.NewReader(source), options: Options{MaxInputBytes: int64(len(source) - 1)}, wantErr: ErrInputTooLarge},
		{name: "negative limit", reader: strings.NewReader(source), options: Options{MaxInputBytes: -1}, wantErr: ErrInvalidOptions},
		{name: "reader failure", reader: readerError{}, wantErr: errors.New("source failure")},
		{name: "reader makes no progress", reader: emptyReader{}, wantErr: io.ErrNoProgress},
		{name: "negative reader count", reader: invalidCountReader(-1), wantErr: io.ErrShortBuffer},
		{name: "oversized reader count", reader: invalidCountReader(32*1024 + 1), wantErr: io.ErrShortBuffer},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := readDocument(test.reader, test.options)
			if test.wantErr != nil {
				if err == nil || (!errors.Is(err, test.wantErr) && !strings.Contains(err.Error(), test.wantErr.Error())) {
					t.Fatalf("readDocument error = %v, want %v", err, test.wantErr)
				}
				if got != nil {
					t.Fatalf("failed read returned %d bytes", len(got))
				}
				return
			}
			if err != nil {
				t.Fatalf("readDocument: %v", err)
			}
			if string(got) != source {
				t.Fatalf("readDocument returned %q, want source", got)
			}
		})
	}
}

func TestReadDocumentObservesCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	got, err := readDocument(strings.NewReader("input"), Options{Context: ctx})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("readDocument error = %v, want context.Canceled", err)
	}
	if got != nil {
		t.Fatalf("canceled read returned %d bytes", len(got))
	}
}


func TestReadDocumentObservesCancellationDuringFinalRead(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	reader := cancelingReader{cancel: cancel, data: []byte("complete input")}
	got, err := readDocument(reader, Options{Context: ctx})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("readDocument error = %v, want context.Canceled", err)
	}
	if got != nil {
		t.Fatalf("canceled read returned %d bytes", len(got))
	}
}

func TestReaderConversionAPIsMatchByteSliceAPIs(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 12 8\nnewpath 1 1 moveto 11 1 lineto 11 7 lineto 1 7 lineto closepath 1 0 0 setrgbcolor fill\n%%EOF\n")
	options := Options{MaxInputBytes: int64(len(source))}

	wantSurface, wantInfo, err := Render(source, options)
	if err != nil {
		t.Fatalf("Render: %v", err)
	}
	gotSurface, gotInfo, err := RenderReader(bytes.NewReader(source), options)
	if err != nil {
		t.Fatalf("RenderReader: %v", err)
	}
	if gotInfo.Format != wantInfo.Format || gotSurface.Bounds() != wantSurface.Bounds() {
		t.Fatalf("RenderReader result differs: info=%+v bounds=%v; want info=%+v bounds=%v",
			gotInfo, gotSurface.Bounds(), wantInfo, wantSurface.Bounds())
	}
	if !bytes.Equal(gotSurface.RGBA().Pix, wantSurface.RGBA().Pix) {
		t.Fatal("RenderReader pixels differ from Render")
	}

	var wantPNG, gotPNG bytes.Buffer
	if _, err := RenderPNG(source, &wantPNG, options); err != nil {
		t.Fatalf("RenderPNG: %v", err)
	}
	if _, err := RenderPNGReader(bytes.NewReader(source), &gotPNG, options); err != nil {
		t.Fatalf("RenderPNGReader: %v", err)
	}
	if !bytes.Equal(gotPNG.Bytes(), wantPNG.Bytes()) {
		t.Fatal("RenderPNGReader output differs from RenderPNG")
	}

	var wantJPEG, gotJPEG bytes.Buffer
	if _, err := RenderJPEG(source, &wantJPEG, 85, nil, options); err != nil {
		t.Fatalf("RenderJPEG: %v", err)
	}
	if _, err := RenderJPEGReader(bytes.NewReader(source), &gotJPEG, 85, nil, options); err != nil {
		t.Fatalf("RenderJPEGReader: %v", err)
	}
	if !bytes.Equal(gotJPEG.Bytes(), wantJPEG.Bytes()) {
		t.Fatal("RenderJPEGReader output differs from RenderJPEG")
	}

	var svg bytes.Buffer
	if _, err := RenderSVGReader(bytes.NewReader(source), &svg, options); err != nil {
		t.Fatalf("RenderSVGReader: %v", err)
	}
	if !strings.Contains(svg.String(), "<svg") {
		t.Fatalf("RenderSVGReader output has no SVG root: %q", svg.Bytes())
	}

	var pdf bytes.Buffer
	if _, err := RenderPDFReader(bytes.NewReader(source), &pdf, options); err != nil {
		t.Fatalf("RenderPDFReader: %v", err)
	}
	if !bytes.HasPrefix(pdf.Bytes(), []byte("%PDF-")) {
		t.Fatalf("RenderPDFReader output has no PDF header: %q", pdf.Bytes())
	}
}

func TestReaderConversionRejectsInputBeforeWritingOutput(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 10 10\n%%EOF\n")
	var output bytes.Buffer
	_, err := RenderPNGReader(bytes.NewReader(source), &output, Options{MaxInputBytes: 1})
	if !errors.Is(err, ErrInputTooLarge) {
		t.Fatalf("RenderPNGReader error = %v, want ErrInputTooLarge", err)
	}
	if output.Len() != 0 {
		t.Fatalf("failed input limit wrote %d output bytes", output.Len())
	}
}


func TestReaderPageSelectionAPIsMatchByteSliceAPIs(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 12 8\nnewpath 1 1 moveto 11 1 lineto 11 7 lineto 1 7 lineto closepath 1 0 0 setrgbcolor fill\n%%EOF\n")
	options := Options{MaxInputBytes: int64(len(source))}

	wantPNG, wantInfo, err := RenderPNGPageSelection(source, options, "1")
	if err != nil {
		t.Fatalf("RenderPNGPageSelection: %v", err)
	}
	gotPNG, gotInfo, err := RenderPNGPageSelectionReader(bytes.NewReader(source), options, "1")
	if err != nil {
		t.Fatalf("RenderPNGPageSelectionReader: %v", err)
	}
	if len(gotPNG) != len(wantPNG) || gotInfo.Pages != wantInfo.Pages {
		t.Fatalf("PNG reader selection pages=%d info=%+v; want pages=%d info=%+v", len(gotPNG), gotInfo, len(wantPNG), wantInfo)
	}
	for i := range wantPNG {
		if !bytes.Equal(gotPNG[i], wantPNG[i]) {
			t.Fatalf("PNG reader selection page %d differs", i)
		}
	}

	wantJPEG, _, err := RenderJPEGPageSelection(source, 85, nil, options, "1")
	if err != nil {
		t.Fatalf("RenderJPEGPageSelection: %v", err)
	}
	gotJPEG, _, err := RenderJPEGPageSelectionReader(bytes.NewReader(source), 85, nil, options, "1")
	if err != nil {
		t.Fatalf("RenderJPEGPageSelectionReader: %v", err)
	}
	if len(gotJPEG) != len(wantJPEG) || !bytes.Equal(gotJPEG[0], wantJPEG[0]) {
		t.Fatal("JPEG reader selection differs from byte-slice selection")
	}

	wantSVG, _, err := RenderSVGPageSelection(source, options, "1")
	if err != nil {
		t.Fatalf("RenderSVGPageSelection: %v", err)
	}
	gotSVG, _, err := RenderSVGPageSelectionReader(bytes.NewReader(source), options, "1")
	if err != nil {
		t.Fatalf("RenderSVGPageSelectionReader: %v", err)
	}
	if len(gotSVG) != len(wantSVG) || !bytes.Equal(gotSVG[0], wantSVG[0]) {
		t.Fatal("SVG reader selection differs from byte-slice selection")
	}

	var pngPages [][]byte
	info, err := RenderPNGPageSelectionEachReader(bytes.NewReader(source), options, "1", func(pageIndex int, encoded []byte) error {
		if pageIndex != 0 {
			t.Fatalf("PNG callback page index = %d, want 0", pageIndex)
		}
		pngPages = append(pngPages, append([]byte(nil), encoded...))
		return nil
	})
	if err != nil {
		t.Fatalf("RenderPNGPageSelectionEachReader: %v", err)
	}
	if len(pngPages) != len(wantPNG) || !bytes.Equal(pngPages[0], wantPNG[0]) || info.Pages != wantInfo.Pages {
		t.Fatal("PNG reader callback selection differs from byte-slice selection")
	}

	var jpegPages [][]byte
	_, err = RenderJPEGPagesEachReader(bytes.NewReader(source), 85, nil, options, func(pageIndex int, encoded []byte) error {
		if pageIndex != 0 {
			t.Fatalf("JPEG callback page index = %d, want 0", pageIndex)
		}
		jpegPages = append(jpegPages, append([]byte(nil), encoded...))
		return nil
	})
	if err != nil {
		t.Fatalf("RenderJPEGPagesEachReader: %v", err)
	}
	if len(jpegPages) != len(wantJPEG) || !bytes.Equal(jpegPages[0], wantJPEG[0]) {
		t.Fatal("JPEG reader callback selection differs from byte-slice selection")
	}
}

func TestReaderPageSelectionRejectsInvalidSelectorBeforeRendering(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 10 10\n%%EOF\n")
	_, _, err := RenderPNGPageSelectionReader(bytes.NewReader(source), Options{}, "0")
	if err == nil {
		t.Fatal("RenderPNGPageSelectionReader accepted page zero")
	}
	_, _, err = RenderJPEGPageSelectionReader(bytes.NewReader(source), 85, nil, Options{}, "1-2-3")
	if err == nil {
		t.Fatal("RenderJPEGPageSelectionReader accepted malformed range")
	}
	_, _, err = RenderSVGPageSelectionReader(bytes.NewReader(source), Options{}, "1,,2")
	if err == nil {
		t.Fatal("RenderSVGPageSelectionReader accepted empty selector")
	}
	_, err = RenderPNGPagesEachReader(bytes.NewReader(source), Options{}, nil)
	if err == nil {
		t.Fatal("RenderPNGPagesEachReader accepted nil callback")
	}
}

func TestReaderPageSelectionValidatesArgumentsBeforeReading(t *testing.T) {
	newReader := func() *countingReader { return &countingReader{} }

	tests := []struct {
		name string
		call func(*countingReader) error
	}{
		{
			name: "PNG invalid selector",
			call: func(r *countingReader) error {
				_, _, err := RenderPNGPageSelectionReader(r, Options{}, "0")
				return err
			},
		},
		{
			name: "JPEG invalid selector",
			call: func(r *countingReader) error {
				_, _, err := RenderJPEGPageSelectionReader(r, 85, nil, Options{}, "1-2-3")
				return err
			},
		},
		{
			name: "SVG invalid selector",
			call: func(r *countingReader) error {
				_, _, err := RenderSVGPageSelectionReader(r, Options{}, "1,,2")
				return err
			},
			},
		{
			name: "JPEG invalid quality",
			call: func(r *countingReader) error {
				_, _, err := RenderJPEGPageSelectionReader(r, 0, nil, Options{}, "1")
				return err
			},
		},
		{
			name: "PNG nil callback",
			call: func(r *countingReader) error {
				_, err := RenderPNGPageSelectionEachReader(r, Options{}, "1", nil)
				return err
			},
		},
		{
			name: "JPEG invalid quality before nil callback",
			call: func(r *countingReader) error {
				_, err := RenderJPEGPageSelectionEachReader(r, 101, nil, Options{}, "1", nil)
				return err
			},
		},
		{
			name: "JPEG nil callback",
			call: func(r *countingReader) error {
				_, err := RenderJPEGPageSelectionEachReader(r, 85, nil, Options{}, "1", nil)
				return err
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			reader := newReader()
			if err := test.call(reader); err == nil {
				t.Fatal("expected invalid argument error")
			}
			if reader.reads != 0 {
				t.Fatalf("reader was consumed %d times for invalid arguments, want 0", reader.reads)
			}
		})
	}
}

func TestPDFPageSelectionReaderValidatesArgumentsBeforeReading(t *testing.T) {
	tests := []struct {
		name  string
		write bool
		spec    string
		options Options
	}{
		{name: "nil writer", write: false, spec: "1"},
		{name: "invalid selector", write: true, spec: "1,,2"},
		{name: "invalid render options", write: true, spec: "1", options: Options{DPI: -1}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			reader := &countingReader{}
			var writer io.Writer
			if test.write {
				writer = &bytes.Buffer{}
			}
			_, err := RenderPDFPageSelectionReader(reader, writer, test.options, test.spec)
			if err == nil {
				t.Fatal("expected argument validation error")
			}
			if reader.reads != 0 {
				t.Fatalf("reader was consumed %d times before argument validation completed", reader.reads)
			}
			if buffer, ok := writer.(*bytes.Buffer); ok && buffer.Len() != 0 {
				t.Fatalf("invalid selector wrote %d PDF bytes", buffer.Len())
			}
		})
	}
}


func TestReaderRenderOptionsValidatedBeforeReading(t *testing.T) {
	reader := &countingReader{}
	output := bytes.NewBufferString("preserve")
	_, err := RenderPNGReader(reader, output, Options{DPI: -1})
	if !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("RenderPNGReader error = %v, want ErrInvalidOptions", err)
	}
	if reader.reads != 0 {
		t.Fatalf("reader was consumed %d times before option validation, want 0", reader.reads)
	}
	if output.String() != "preserve" {
		t.Fatalf("invalid options changed existing output: %q", output.String())
	}
}


func TestReaderOutputArgumentsValidatedBeforeReading(t *testing.T) {
	tests := []struct {
		name string
		call func(*countingReader) error
	}{
		{
			name: "PNG nil writer",
			call: func(reader *countingReader) error {
				_, err := RenderPNGReader(reader, nil, Options{})
				return err
			},
		},
		{
			name: "JPEG nil writer",
			call: func(reader *countingReader) error {
				_, err := RenderJPEGReader(reader, nil, 85, nil, Options{})
				return err
			},
		},
		{
			name: "JPEG invalid quality",
			call: func(reader *countingReader) error {
				_, err := RenderJPEGReader(reader, &bytes.Buffer{}, 0, nil, Options{})
				return err
			},
		},
		{
			name: "SVG nil writer",
			call: func(reader *countingReader) error {
				_, err := RenderSVGReader(reader, nil, Options{})
				return err
			},
		},
		{
			name: "PDF nil writer",
			call: func(reader *countingReader) error {
				_, err := RenderPDFReader(reader, nil, Options{})
				return err
			},
		},
		{
			name: "JPEG pages invalid quality",
			call: func(reader *countingReader) error {
				_, _, err := RenderJPEGPagesReader(reader, 101, nil, Options{})
				return err
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			reader := &countingReader{}
			if err := test.call(reader); err == nil {
				t.Fatal("expected invalid output argument error")
			}
			if reader.reads != 0 {
				t.Fatalf("reader was consumed %d times before output argument validation, want 0", reader.reads)
			}
		})
	}
}
