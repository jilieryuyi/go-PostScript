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

type emptyReader struct{}

func (emptyReader) Read([]byte) (int, error) { return 0, nil }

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
