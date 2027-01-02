package render

import (
	"bytes"
	"compress/zlib"
	"context"
	"errors"
	"fmt"
	"io"
	"reflect"
	"testing"

	"github.com/jilieryuyi/go-PostScript/raster"
)

func TestRenderHonorsCanceledContextBeforeParsing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 10 10\n")
	if _, _, err := Render(source, Options{Context: ctx}); !errors.Is(err, context.Canceled) {
		t.Fatalf("Render error = %v; want context.Canceled", err)
	}
}

func TestVectorRenderersHonorCanceledContextBeforeParsing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	options := Options{Context: ctx}
	// Invalid input makes it observable if a vector entry point parses before
	// honoring cancellation: cancellation must win over the parser error.
	source := []byte("this is not valid PostScript")
	tests := []struct {
		name string
		run  func() error
	}{
		{
			name: "PDF single document",
			run: func() error {
				var output bytes.Buffer
				_, err := RenderPDF(source, &output, options)
				return err
			},
		},
		{
			name: "PDF page selection",
			run: func() error {
				var output bytes.Buffer
				_, err := RenderPDFPageSelection(source, &output, options, "")
				return err
			},
		},
		{
			name: "SVG single document",
			run: func() error {
				var output bytes.Buffer
				_, err := RenderSVG(source, &output, options)
				return err
			},
		},
		{
			name: "SVG pages",
			run: func() error {
				_, _, err := RenderSVGPages(source, options)
				return err
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.run(); !errors.Is(err, context.Canceled) {
				t.Fatalf("render error = %v; want context.Canceled", err)
			}
		})
	}
}

func TestSelectedPageDeliveryHonorsCancellation(t *testing.T) {
	tests := []struct {
		name   string
		source string
	}{
		{
			name:   "showpage",
			source: "%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 10 10\n0 0 moveto 10 10 lineto stroke showpage\n",
		},
		{
			name:   "final page",
			source: "%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 10 10\n0 0 moveto 10 10 lineto stroke\n",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			selection, err := parsePageSelection("")
			if err != nil {
				t.Fatalf("parse page selection: %v", err)
			}
			delivered := 0
			_, err = renderPagesSelectedWithCallback([]byte(test.source), Options{Context: ctx}, selection, func(_ int, _ *raster.Surface) error {
				delivered++
				cancel()
				return nil
			})
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("render error = %v; want context.Canceled", err)
			}
			if delivered != 1 {
				t.Fatalf("delivered pages = %d; want exactly one callback before cancellation", delivered)
			}
		})
	}
}

type cancelOnWriteWriter struct {
	cancel context.CancelFunc
	writes int
}

func (writer *cancelOnWriteWriter) Write(data []byte) (int, error) {
	writer.writes++
	if writer.writes == 1 {
		writer.cancel()
	}
	return len(data), nil
}

func TestSVGContextWriterStopsAfterCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	output := &cancelOnWriteWriter{cancel: cancel}
	writer := svgContextWriter{ctx: ctx, writer: output}
	if n, err := writer.Write([]byte("first")); err != nil || n != len("first") {
		t.Fatalf("first SVG write = (%d, %v); want (%d, nil)", n, err, len("first"))
	}
	if n, err := writer.Write([]byte("second")); !errors.Is(err, context.Canceled) || n != 0 {
		t.Fatalf("second SVG write = (%d, %v); want (0, context.Canceled)", n, err)
	}
	if output.writes != 1 {
		t.Fatalf("underlying writer calls = %d; want 1 after cancellation", output.writes)
	}
}

func TestPDFCompressedStreamStopsAfterCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var output bytes.Buffer
	offsets := make([]int, 2)
	writeCalls := 0
	err := writeCompressedPDFStreamObjectFromWriterContext(ctx, &output, offsets, 1, "<< /Length ", " >>", func(writer io.Writer) error {
		writeCalls++
		if _, err := writer.Write([]byte("first")); err != nil {
			return err
		}
		cancel()
		writeCalls++
		_, err := writer.Write([]byte("second"))
		return err
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("PDF stream error = %v; want context.Canceled", err)
	}
	if writeCalls != 2 {
		t.Fatalf("sample write attempts = %d; want 2 (second rejected by context)", writeCalls)
	}
	if output.Len() == 0 {
		t.Fatal("PDF stream should retain the partial object header for the canceled serialization")
	}
}

func TestRenderPDFReportsCancellationDuringFinalWrite(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	output := &cancelOnWriteWriter{cancel: cancel}
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 10 10\n0 0 moveto 10 10 lineto stroke\n")
	_, err := RenderPDF(source, output, Options{Context: ctx})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("RenderPDF error = %v; want context.Canceled", err)
	}
	if output.writes != 1 {
		t.Fatalf("PDF destination writes = %d; want exactly one completed write", output.writes)
	}
}

type cancelOnStringWriteWriter struct {
	cancel context.CancelFunc
	writes int
}

func (writer *cancelOnStringWriteWriter) Write(data []byte) (int, error) {
	return len(data), nil
}

func (writer *cancelOnStringWriteWriter) WriteString(value string) (int, error) {
	writer.writes++
	n := len(value)
	if writer.writes == 1 && writer.cancel != nil {
		writer.cancel()
	}
	return n, nil
}

func TestSVGContextWriterPreservesStringWriterAndCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	output := &cancelOnStringWriteWriter{cancel: cancel}
	writer := svgContextWriter{ctx: ctx, writer: output}
	if n, err := io.WriteString(writer, "first"); err != nil || n != len("first") {
		t.Fatalf("first SVG string write = (%d, %v); want (%d, nil)", n, err, len("first"))
	}
	if n, err := io.WriteString(writer, "second"); !errors.Is(err, context.Canceled) || n != 0 {
		t.Fatalf("second SVG string write = (%d, %v); want (0, context.Canceled)", n, err)
	}
	if output.writes != 1 {
		t.Fatalf("underlying StringWriter calls = %d; want 1", output.writes)
	}
}


func TestStreamingRasterPageCallbacksStopAfterCancellation(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 8 8
%%EndComments
%%Page: first 1
1 0 0 setrgbcolor 0 0 4 4 rectfill
showpage
%%Page: second 2
0 0 1 setrgbcolor 4 4 8 8 rectfill
showpage
%%EOF
`)
	tests := []struct {
		name   string
		prefix []byte
		run    func(context.Context, func(int, []byte) error) error
	}{
		{
			name:   "PNG",
			prefix: []byte{137, 80, 78, 71, 13, 10, 26, 10},
			run: func(ctx context.Context, deliver func(int, []byte) error) error {
				_, err := RenderPNGPagesEach(source, Options{Context: ctx}, deliver)
				return err
			},
		},
		{
			name:   "JPEG",
			prefix: []byte{0xff, 0xd8, 0xff},
			run: func(ctx context.Context, deliver func(int, []byte) error) error {
				_, err := RenderJPEGPagesEach(source, 85, nil, Options{Context: ctx}, deliver)
				return err
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			delivered := 0
			err := test.run(ctx, func(pageIndex int, encoded []byte) error {
				delivered++
				if pageIndex != 0 {
					t.Fatalf("first delivered page index = %d; want 0", pageIndex)
				}
				if !bytes.HasPrefix(encoded, test.prefix) {
					t.Fatalf("encoded page does not have %s signature", test.name)
				}
				cancel()
				return nil
			})
			if !errors.Is(err, context.Canceled) {
				t.Fatalf("render error = %v; want context.Canceled", err)
			}
			if delivered != 1 {
				t.Fatalf("delivered page count = %d; want 1 after cancellation", delivered)
			}
		})
	}
}


func TestStreamingSVGPageCallbacksStopAfterCancellation(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 8 8
%%EndComments
%%Page: first 1
1 0 0 setrgbcolor 0 0 4 4 rectfill
showpage
%%Page: second 2
0 0 1 setrgbcolor 4 4 8 8 rectfill
showpage
%%EOF
`)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	delivered := 0
	_, err := RenderSVGPagesEach(source, Options{Context: ctx}, func(pageIndex int, encoded []byte) error {
		delivered++
		if pageIndex != 0 {
			t.Fatalf("first delivered page index = %d; want 0", pageIndex)
		}
		if !bytes.Contains(encoded, []byte("<svg")) || !bytes.Contains(encoded, []byte("</svg>")) {
			t.Fatalf("page %d is not a complete SVG document", pageIndex+1)
		}
		cancel()
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("render error = %v; want context.Canceled", err)
	}
	if delivered != 1 {
		t.Fatalf("delivered page count = %d; want 1 after cancellation", delivered)
	}
}

func TestStreamingSVGPageCallbacksPropagateDeliveryErrorAndPreserveSourceOrder(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 8 8
%%EndComments
%%Page: first 1
1 0 0 setrgbcolor 0 0 4 4 rectfill
showpage
%%Page: second 2
0 0 1 setrgbcolor 4 4 8 8 rectfill
showpage
%%EOF
`)
	deliveryErr := errors.New("stop SVG delivery")
	delivered := make([]int, 0, 2)
	_, err := RenderSVGPageSelectionEach(source, Options{}, "2,1", func(pageIndex int, encoded []byte) error {
		delivered = append(delivered, pageIndex)
		if len(encoded) == 0 {
			t.Fatalf("page %d has empty SVG output", pageIndex+1)
		}
		return deliveryErr
	})
	if !errors.Is(err, deliveryErr) {
		t.Fatalf("render error = %v; want delivery error", err)
	}
	if len(delivered) != 1 || delivered[0] != 0 {
		t.Fatalf("delivered page indexes = %v; want [0] (source order, stop on error)", delivered)
	}
}


type cancelAfterErrChecksContext struct {
	context.Context
	checks      int
	cancelAfter int
}

func (ctx *cancelAfterErrChecksContext) Err() error {
	ctx.checks++
	if ctx.checks >= ctx.cancelAfter {
		return context.Canceled
	}
	return nil
}

func TestPDFResourceValidationCancelsDuringLargeObjectIndex(t *testing.T) {
	ctx := &cancelAfterErrChecksContext{
		Context:     context.Background(),
		cancelAfter: 2, // initial validation check, then the periodic object-index check
	}
	offsets := make([]int, 300)
	for index := range offsets {
		offsets[index] = 1
	}
	err := validatePDFResourceObjectTypesContext(ctx, []byte("0123456789"), offsets, nil, 9)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("PDF resource validation error = %v; want context.Canceled", err)
	}
	if ctx.checks != 2 {
		t.Fatalf("context Err checks = %d; want cancellation at the second check", ctx.checks)
	}
}


func TestPDFPageKidsParserCancelsDuringLargeReferenceArray(t *testing.T) {
	var body bytes.Buffer
	body.WriteByte('[')
	for index := 0; index < 300; index++ {
		body.WriteString("1 0 R ")
	}
	body.WriteString("] /Count 300")
	ctx := &cancelAfterErrChecksContext{
		Context:     context.Background(),
		cancelAfter: 2, // initial parser check, then the first periodic array check
	}
	_, err := parsePDFPageKidsArrayContext(ctx, body.Bytes(), 0)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("PDF page Kids parser error = %v; want context.Canceled", err)
	}
	if ctx.checks != 2 {
		t.Fatalf("context Err checks = %d; want cancellation at the second check", ctx.checks)
	}
}


func TestPDFObjectExtentSortHonorsCancellation(t *testing.T) {
	extents := make([]pdfObjectExtent, 2048)
	for index := range extents {
		extents[index] = pdfObjectExtent{number: index + 1, start: len(extents) - index}
	}
	ctx := &cancelAfterErrChecksContext{
		Context:     context.Background(),
		cancelAfter: 1,
	}
	err := sortPDFObjectExtentsContext(ctx, extents)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("PDF object extent sort error = %v; want context.Canceled", err)
	}
	if ctx.checks != 1 {
		t.Fatalf("context Err checks = %d; want 1", ctx.checks)
	}
}

func TestPDFObjectExtentSortOrdersByPhysicalOffset(t *testing.T) {
	extents := []pdfObjectExtent{
		{number: 3, start: 90},
		{number: 1, start: 10},
		{number: 4, start: 70},
		{number: 2, start: 30},
	}
	if err := sortPDFObjectExtentsContext(context.Background(), extents); err != nil {
		t.Fatalf("PDF object extent sort error = %v", err)
	}
	for index := 1; index < len(extents); index++ {
		if extents[index-1].start > extents[index].start {
			t.Fatalf("object extents are not ordered by physical offset: %+v", extents)
		}
	}
	if got := []int{extents[0].number, extents[1].number, extents[2].number, extents[3].number}; !reflect.DeepEqual(got, []int{1, 2, 4, 3}) {
		t.Fatalf("object number order = %v; want [1 2 4 3]", got)
	}
}


func TestPDFObjectExtentSortCancelsAfterProgress(t *testing.T) {
	extents := make([]pdfObjectExtent, 4096)
	for index := range extents {
		extents[index] = pdfObjectExtent{number: index + 1, start: (index * 405) % len(extents)}
	}
	ctx := &cancelAfterErrChecksContext{
		Context:     context.Background(),
		cancelAfter: 2,
	}
	err := sortPDFObjectExtentsContext(ctx, extents)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("PDF object extent sort error = %v; want context.Canceled", err)
	}
	if ctx.checks != 2 {
		t.Fatalf("context Err checks = %d; want cancellation after two periodic checks", ctx.checks)
	}
}

func TestPDFObjectExtentSortPreservesAllObjects(t *testing.T) {
	const objectCount = 1024
	extents := make([]pdfObjectExtent, objectCount)
	for index := range extents {
		extents[index] = pdfObjectExtent{
			number: index + 1,
			start:  (index * 405) % objectCount,
			end:    index + 17,
		}
	}
	if err := sortPDFObjectExtentsContext(nil, extents); err != nil {
		t.Fatalf("PDF object extent sort error = %v", err)
	}
	seen := make([]bool, objectCount+1)
	for index, extent := range extents {
		if index > 0 && extents[index-1].start > extent.start {
			t.Fatalf("object extents are not ordered at index %d: %+v", index, extent)
		}
		if extent.number <= 0 || extent.number > objectCount || seen[extent.number] {
			t.Fatalf("object number %d is missing, duplicated, or out of range", extent.number)
		}
		seen[extent.number] = true
		if extent.end != extent.number+16 {
			t.Fatalf("object %d end = %d; want %d", extent.number, extent.end, extent.number+16)
		}
	}
}


func TestPDFDictionaryCommentScanHonorsCancellation(t *testing.T) {
	pdf, err := buildVectorPagesPDF([]pdfVectorPage{{content: []byte("q\nQ\n")}}, 10, 10)
	if err != nil {
		t.Fatalf("build PDF fixture: %v", err)
	}
	oldXrefOffset := bytes.LastIndex(pdf, []byte("xref\n0 "))
	if oldXrefOffset < 0 {
		t.Fatal("PDF fixture has no classic xref table")
	}
	objectCountLineEnd := bytes.IndexByte(pdf[oldXrefOffset:], '\n')
	if objectCountLineEnd < 0 {
		t.Fatal("PDF xref header has no first line ending")
	}
	secondLineEndRelative := bytes.IndexByte(pdf[oldXrefOffset+objectCountLineEnd+1:], '\n')
	if secondLineEndRelative < 0 {
		t.Fatal("PDF xref header has no object-count line ending")
	}
	headerLength := objectCountLineEnd + 1 + secondLineEndRelative + 1
	var objectCount int
	if _, err := fmt.Sscanf(string(pdf[oldXrefOffset:oldXrefOffset+headerLength]), "xref\n0 %d", &objectCount); err != nil {
		t.Fatalf("parse PDF xref object count: %v", err)
	}

	const commentSize = 64 * 1024
	comment := append([]byte("%"), bytes.Repeat([]byte("x"), commentSize)...)
	comment = append(comment, '\n')
	objectOneHeader := []byte("1 0 obj\n")
	insertAt := bytes.Index(pdf[:oldXrefOffset], objectOneHeader)
	if insertAt < 0 {
		t.Fatal("PDF fixture has no catalog object")
	}
	insertAt += len(objectOneHeader)
	expanded := make([]byte, 0, len(pdf)+len(comment))
	expanded = append(expanded, pdf[:insertAt]...)
	expanded = append(expanded, comment...)
	expanded = append(expanded, pdf[insertAt:]...)
	newXrefOffset := oldXrefOffset + len(comment)

	// Keep the classic xref table consistent with the inserted catalog
	// comment so validation reaches the dictionary scanner itself.
	freeEntryOffset := newXrefOffset + headerLength
	for number := 1; number < objectCount; number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offset := bytes.Index(pdf[:oldXrefOffset], header)
		if offset < 0 {
			t.Fatalf("PDF fixture has no object %d", number)
		}
		if offset >= insertAt {
			offset += len(comment)
		}
		entryOffset := freeEntryOffset + 20 + (number-1)*20
		entry := []byte(fmt.Sprintf("%010d 00000 n \n", offset))
		if len(entry) != 20 || entryOffset+20 > len(expanded) {
			t.Fatalf("invalid xref entry bounds for object %d", number)
		}
		copy(expanded[entryOffset:entryOffset+20], entry)
	}

	offsets := make([]int, objectCount)
	for number := 1; number < objectCount; number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offsets[number] = bytes.Index(expanded[:newXrefOffset], header)
		if offsets[number] < 0 {
			t.Fatalf("expanded PDF has no object %d", number)
		}
	}
	ctx := &cancelAfterErrChecksContext{
		Context:     context.Background(),
		cancelAfter: 5,
	}
	err = validatePDFResourceObjectTypesContext(
		ctx, expanded, offsets,
		[]pdfVectorPageResources{{pageObject: 3, contentObject: 4}},
		newXrefOffset,
	)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("PDF resource validation error = %v; want context.Canceled", err)
	}
	if ctx.checks != 5 {
		t.Fatalf("context Err checks = %d; want cancellation inside the large dictionary comment", ctx.checks)
	}
}


func TestPDFTriviaScannerHonorsCancellationInsideLongComment(t *testing.T) {
	data := append([]byte("%"), bytes.Repeat([]byte("x"), 32*1024)...)
	data = append(data, '\n', '/', 'K', 'e', 'y')
	ctx := &cancelAfterErrChecksContext{Context: context.Background(), cancelAfter: 2}
	_, err := skipPDFTriviaContext(ctx, data, 0, len(data))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("PDF trivia scan error = %v; want context.Canceled", err)
	}
	if ctx.checks != 2 {
		t.Fatalf("Context Err checks = %d; want 2", ctx.checks)
	}
}


func TestPDFDirectLengthParserHandlesComments(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
		ok    bool
	}{
		{name: "comment-before-value", input: "% leading comment\n 123 /Filter /FlateDecode >>", want: 123, ok: true},
		{name: "comment-after-value", input: "123 % trailing comment\n /Filter /FlateDecode >>", want: 123, ok: true},
		{name: "cr-only-comment-after-value", input: "124 % trailing comment\r/Filter /FlateDecode >>", want: 124, ok: true},
		{name: "multiple-comments-around-value", input: "% before\r\n 125 % between\n % another\r /Filter /FlateDecode >>", want: 125, ok: true},
		{name: "comment-before-dictionary-close", input: "126 % trailing comment\n >>", want: 126, ok: true},
		{name: "indirect-reference-after-comment", input: "127 % indirect length\n 0 R >>"},
		{name: "comment-consumes-rest-of-input", input: "128 % no terminating line break"},
		{name: "non-token-after-comment", input: "129 % next token is not a key\n 0 >>"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, _, err := parsePDFDirectLength([]byte(test.input), 0, len(test.input))
			if test.ok {
				if err != nil || got != test.want {
					t.Fatalf("parsePDFDirectLength() = %d, %v; want %d, nil", got, err, test.want)
				}
			} else if err == nil {
				t.Fatalf("parsePDFDirectLength() accepted malformed input %q as %d", test.input, got)
			}
		})
	}
}

func TestPDFDirectLengthParserHonorsCancellationInsideComment(t *testing.T) {
	data := append([]byte("123 %"), bytes.Repeat([]byte("x"), 32*1024)...)
	data = append(data, '\n')
	data = append(data, []byte("/Filter /FlateDecode >>")...)
	ctx := &cancelAfterErrChecksContext{Context: context.Background(), cancelAfter: 2}
	_, _, err := parsePDFDirectLengthContext(ctx, data, 0, len(data))
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("PDF direct length parser error = %v; want context.Canceled", err)
	}
	if ctx.checks != 2 {
		t.Fatalf("Context Err checks = %d; want 2", ctx.checks)
	}
}


func TestPDFBytesEqualHonorsCancellationAfterProgress(t *testing.T) {
	left := bytes.Repeat([]byte("A"), 256*1024)
	right := append([]byte(nil), left...)
	ctx := &cancelAfterErrChecksContext{Context: context.Background(), cancelAfter: 2}
	_, err := pdfBytesEqualContext(ctx, left, right)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("PDF byte comparison error = %v; want context.Canceled", err)
	}
	if ctx.checks != 2 {
		t.Fatalf("Context Err checks = %d; want 2", ctx.checks)
	}
}

func TestPDFFlateSampleComparisonHonorsCancellationDuringRead(t *testing.T) {
	var compressed bytes.Buffer
	writer := zlib.NewWriter(&compressed)
	samples := bytes.Repeat([]byte("sample-data-"), 32*1024)
	if _, err := writer.Write(samples); err != nil {
		t.Fatalf("compress PDF samples: %v", err)
	}
	if err := writer.Close(); err != nil {
		t.Fatalf("finish PDF sample compression: %v", err)
	}
	ctx := &cancelAfterErrChecksContext{Context: context.Background(), cancelAfter: 3}
	_, _, err := comparePDFFlateSamplesContext(ctx, compressed.Bytes(), samples)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("PDF Flate comparison error = %v; want context.Canceled", err)
	}
	if ctx.checks != 3 {
		t.Fatalf("Context Err checks = %d; want 3", ctx.checks)
	}
}


func TestPDFStreamKeywordAcrossSearchChunkBoundary(t *testing.T) {
	const chunkSize = 64 * 1024
	for splitAfter := 1; splitAfter <= len("stream")-1; splitAfter++ {
		t.Run(fmt.Sprintf("split_after_%d_bytes", splitAfter), func(t *testing.T) {
			pdf, err := buildVectorPagesPDF([]pdfVectorPage{{content: []byte("q\nQ\n")}}, 10, 10)
			if err != nil {
				t.Fatalf("build PDF fixture: %v", err)
			}
			oldXrefOffset := bytes.LastIndex(pdf, []byte("xref\n0 "))
			if oldXrefOffset < 0 {
				t.Fatal("PDF fixture has no classic xref table")
			}
			headerLineEnd := bytes.IndexByte(pdf[oldXrefOffset:], '\n')
			if headerLineEnd < 0 {
				t.Fatal("PDF xref header is malformed")
			}
			countLineEndRelative := bytes.IndexByte(pdf[oldXrefOffset+headerLineEnd+1:], '\n')
			if countLineEndRelative < 0 {
				t.Fatal("PDF xref object count line is malformed")
			}
			headerLength := headerLineEnd + 1 + countLineEndRelative + 1
			var objectCount int
			if _, err := fmt.Sscanf(string(pdf[oldXrefOffset:oldXrefOffset+headerLength]), "xref\n0 %d", &objectCount); err != nil {
				t.Fatalf("parse PDF xref object count: %v", err)
			}

			contentHeader := []byte("4 0 obj\n")
			contentObject := bytes.Index(pdf[:oldXrefOffset], contentHeader)
			if contentObject < 0 {
				t.Fatal("PDF fixture has no content stream object")
			}
			streamRelative := bytes.Index(pdf[contentObject+len(contentHeader):oldXrefOffset], []byte("stream\n"))
			if streamRelative < 0 {
				t.Fatal("PDF content object has no stream keyword")
			}
			streamAbsolute := contentObject + len(contentHeader) + streamRelative
			boundaryOffset := chunkSize - splitAfter
			currentBodyOffset := streamAbsolute - contentObject - len(contentHeader)
			paddingSize := (boundaryOffset - currentBodyOffset + chunkSize) % chunkSize
			// A PDF comment needs at least its '%' marker and terminating newline.
			if paddingSize < 2 {
				paddingSize += chunkSize
			}
			padding := append([]byte("%"), bytes.Repeat([]byte("x"), paddingSize-2)...)
			padding = append(padding, '\n')

			expanded := make([]byte, 0, len(pdf)+len(padding))
			expanded = append(expanded, pdf[:streamAbsolute]...)
			expanded = append(expanded, padding...)
			expanded = append(expanded, pdf[streamAbsolute:]...)
			newXrefOffset := oldXrefOffset + len(padding)
			newStreamOffset := streamAbsolute + len(padding)
			newBodyOffset := newStreamOffset - contentObject - len(contentHeader)
			if newBodyOffset%chunkSize != boundaryOffset {
				t.Fatalf("stream keyword body offset = %d (mod %d); want %d", newBodyOffset, chunkSize, boundaryOffset)
			}

			// Update every in-use xref entry because the inserted comment moves
			// the content stream and all following objects without changing data.
			for number := 1; number < objectCount; number++ {
				header := []byte(fmt.Sprintf("%d 0 obj\n", number))
				offset := bytes.Index(pdf[:oldXrefOffset], header)
				if offset < 0 {
					t.Fatalf("PDF fixture has no object %d", number)
				}
				if offset >= streamAbsolute {
					offset += len(padding)
				}
				entryOffset := newXrefOffset + headerLength + (number-1)*20
				entry := []byte(fmt.Sprintf("%010d 00000 n \n", offset))
				if len(entry) != 20 || entryOffset+20 > len(expanded) {
					t.Fatalf("invalid xref entry bounds for object %d", number)
				}
				copy(expanded[entryOffset:entryOffset+20], entry)
			}

			offsets := make([]int, objectCount)
			for number := 1; number < objectCount; number++ {
				header := []byte(fmt.Sprintf("%d 0 obj\n", number))
				offsets[number] = bytes.Index(expanded[:newXrefOffset], header)
				if offsets[number] < 0 {
					t.Fatalf("expanded PDF has no object %d", number)
				}
			}
			if got := bytes.Index(expanded[streamAbsolute+len(padding):newXrefOffset], []byte("stream")); got != 0 {
				t.Fatalf("stream keyword moved unexpectedly: relative search index = %d", got)
			}
			if err := validatePDFResourceObjectTypesContext(
				context.Background(), expanded, offsets,
				[]pdfVectorPageResources{{pageObject: 3, contentObject: 4}},
				newXrefOffset,
			); err != nil {
				t.Fatalf("validate PDF with stream keyword split after %d bytes at a 64 KiB boundary: %v", splitAfter, err)
			}
		})
	}
}


func TestPDFStreamKeywordSearchSkipsCommentDecoy(t *testing.T) {
	pdf, err := buildVectorPagesPDF([]pdfVectorPage{{content: []byte("q\nQ\n")}}, 10, 10)
	if err != nil {
		t.Fatalf("build PDF fixture: %v", err)
	}
	oldXrefOffset := bytes.LastIndex(pdf, []byte("xref\n0 "))
	if oldXrefOffset < 0 {
		t.Fatal("PDF fixture has no classic xref table")
	}
	headerLineEnd := bytes.IndexByte(pdf[oldXrefOffset:], '\n')
	if headerLineEnd < 0 {
		t.Fatal("PDF xref header is malformed")
	}
	countLineEndRelative := bytes.IndexByte(pdf[oldXrefOffset+headerLineEnd+1:], '\n')
	if countLineEndRelative < 0 {
		t.Fatal("PDF xref object count line is malformed")
	}
	headerLength := headerLineEnd + 1 + countLineEndRelative + 1
	var objectCount int
	if _, err := fmt.Sscanf(string(pdf[oldXrefOffset:oldXrefOffset+headerLength]), "xref\n0 %d", &objectCount); err != nil {
		t.Fatalf("parse PDF xref object count: %v", err)
	}

	contentHeader := []byte("4 0 obj\n")
	contentObject := bytes.Index(pdf[:oldXrefOffset], contentHeader)
	if contentObject < 0 {
		t.Fatal("PDF fixture has no content stream object")
	}
	streamRelative := bytes.Index(pdf[contentObject+len(contentHeader):oldXrefOffset], []byte("stream\n"))
	if streamRelative < 0 {
		t.Fatal("PDF content object has no stream keyword")
	}
	streamAbsolute := contentObject + len(contentHeader) + streamRelative

	// This complete token looks like a stream keyword lexically, but it is
	// inside a PDF comment and must not hide the real keyword that follows.
	comment := []byte("% stream decoy\n")
	expanded := make([]byte, 0, len(pdf)+len(comment))
	expanded = append(expanded, pdf[:streamAbsolute]...)
	expanded = append(expanded, comment...)
	expanded = append(expanded, pdf[streamAbsolute:]...)
	newXrefOffset := oldXrefOffset + len(comment)

	for number := 1; number < objectCount; number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offset := bytes.Index(pdf[:oldXrefOffset], header)
		if offset < 0 {
			t.Fatalf("PDF fixture has no object %d", number)
		}
		if offset >= streamAbsolute {
			offset += len(comment)
		}
		entryOffset := newXrefOffset + headerLength + (number-1)*20
		entry := []byte(fmt.Sprintf("%010d 00000 n \n", offset))
		if len(entry) != 20 || entryOffset+20 > len(expanded) {
			t.Fatalf("invalid xref entry bounds for object %d", number)
		}
		copy(expanded[entryOffset:entryOffset+20], entry)
	}

	offsets := make([]int, objectCount)
	for number := 1; number < objectCount; number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offsets[number] = bytes.Index(expanded[:newXrefOffset], header)
		if offsets[number] < 0 {
			t.Fatalf("expanded PDF has no object %d", number)
		}
	}
	if err := validatePDFResourceObjectTypesContext(
		context.Background(), expanded, offsets,
		[]pdfVectorPageResources{{pageObject: 3, contentObject: 4}},
		newXrefOffset,
	); err != nil {
		t.Fatalf("validate PDF after comment stream-token decoy: %v", err)
	}
}


func TestPDFStreamKeywordSearchSkipsLiteralStringDecoy(t *testing.T) {
	pdf, err := buildVectorPagesPDF([]pdfVectorPage{{content: []byte("q\nQ\n")}}, 10, 10)
	if err != nil {
		t.Fatalf("build PDF fixture: %v", err)
	}
	oldXrefOffset := bytes.LastIndex(pdf, []byte("xref\n0 "))
	if oldXrefOffset < 0 {
		t.Fatal("PDF fixture has no classic xref table")
	}
	headerLineEnd := bytes.IndexByte(pdf[oldXrefOffset:], '\n')
	if headerLineEnd < 0 {
		t.Fatal("PDF xref header is malformed")
	}
	countLineEndRelative := bytes.IndexByte(pdf[oldXrefOffset+headerLineEnd+1:], '\n')
	if countLineEndRelative < 0 {
		t.Fatal("PDF xref object count line is malformed")
	}
	headerLength := headerLineEnd + 1 + countLineEndRelative + 1
	var objectCount int
	if _, err := fmt.Sscanf(string(pdf[oldXrefOffset:oldXrefOffset+headerLength]), "xref\n0 %d", &objectCount); err != nil {
		t.Fatalf("parse PDF xref object count: %v", err)
	}

	contentHeader := []byte("4 0 obj\n")
	contentObject := bytes.Index(pdf[:oldXrefOffset], contentHeader)
	if contentObject < 0 {
		t.Fatal("PDF fixture has no content stream object")
	}
	streamRelative := bytes.Index(pdf[contentObject+len(contentHeader):oldXrefOffset], []byte("stream\n"))
	if streamRelative < 0 {
		t.Fatal("PDF content object has no stream keyword")
	}
	streamAbsolute := contentObject + len(contentHeader) + streamRelative

	// Put a complete stream token inside a valid literal-string dictionary value.
	dictionaryEnd := bytes.LastIndex(pdf[contentObject:streamAbsolute], []byte(">>"))
	if dictionaryEnd < 0 {
		t.Fatal("PDF content stream dictionary has no closing delimiter")
	}
	insertAt := contentObject + dictionaryEnd
	// Keep many complete stream tokens inside one continued literal string.
	// The scanner must skip this range once rather than rescan its growing
	// prefix for every candidate.
	decoy := append(
		[]byte(" /Probe (outer (nested) \\(escaped\\) \\\r\n"),
		bytes.Repeat([]byte("stream "), 1024)...,
	)
	decoy = append(decoy, []byte("decoy) ")...)
	expanded := make([]byte, 0, len(pdf)+len(decoy))
	expanded = append(expanded, pdf[:insertAt]...)
	expanded = append(expanded, decoy...)
	expanded = append(expanded, pdf[insertAt:]...)
	newXrefOffset := oldXrefOffset + len(decoy)

	for number := 1; number < objectCount; number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offset := bytes.Index(pdf[:oldXrefOffset], header)
		if offset < 0 {
			t.Fatalf("PDF fixture has no object %d", number)
		}
		if offset >= insertAt {
			offset += len(decoy)
		}
		entryOffset := newXrefOffset + headerLength + (number-1)*20
		entry := []byte(fmt.Sprintf("%010d 00000 n \n", offset))
		if len(entry) != 20 || entryOffset+20 > len(expanded) {
			t.Fatalf("invalid xref entry bounds for object %d", number)
		}
		copy(expanded[entryOffset:entryOffset+20], entry)
	}

	offsets := make([]int, objectCount)
	for number := 1; number < objectCount; number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offsets[number] = bytes.Index(expanded[:newXrefOffset], header)
		if offsets[number] < 0 {
			t.Fatalf("expanded PDF has no object %d", number)
		}
	}
	if err := validatePDFResourceObjectTypesContext(
		context.Background(), expanded, offsets,
		[]pdfVectorPageResources{{pageObject: 3, contentObject: 4}},
		newXrefOffset,
	); err != nil {
		t.Fatalf("validate PDF after literal-string stream-token decoy: %v", err)
	}
}


func TestPDFStreamKeywordSearchSkipsHexStringDecoy(t *testing.T) {
	pdf, err := buildVectorPagesPDF([]pdfVectorPage{{content: []byte("q\nQ\n")}}, 10, 10)
	if err != nil {
		t.Fatalf("build PDF fixture: %v", err)
	}
	oldXrefOffset := bytes.LastIndex(pdf, []byte("xref\n0 "))
	if oldXrefOffset < 0 {
		t.Fatal("PDF fixture has no classic xref table")
	}
	headerLineEnd := bytes.IndexByte(pdf[oldXrefOffset:], '\n')
	if headerLineEnd < 0 {
		t.Fatal("PDF xref header is malformed")
	}
	countLineEndRelative := bytes.IndexByte(pdf[oldXrefOffset+headerLineEnd+1:], '\n')
	if countLineEndRelative < 0 {
		t.Fatal("PDF xref object count line is malformed")
	}
	headerLength := headerLineEnd + 1 + countLineEndRelative + 1
	var objectCount int
	if _, err := fmt.Sscanf(string(pdf[oldXrefOffset:oldXrefOffset+headerLength]), "xref\n0 %d", &objectCount); err != nil {
		t.Fatalf("parse PDF xref object count: %v", err)
	}

	contentHeader := []byte("4 0 obj\n")
	contentObject := bytes.Index(pdf[:oldXrefOffset], contentHeader)
	if contentObject < 0 {
		t.Fatal("PDF fixture has no content stream object")
	}
	streamRelative := bytes.Index(pdf[contentObject+len(contentHeader):oldXrefOffset], []byte("stream\n"))
	if streamRelative < 0 {
		t.Fatal("PDF content object has no stream keyword")
	}
	streamAbsolute := contentObject + len(contentHeader) + streamRelative

	// Encode a complete stream token inside a valid hexadecimal-string dictionary value.
	dictionaryEnd := bytes.LastIndex(pdf[contentObject:streamAbsolute], []byte(">>"))
	if dictionaryEnd < 0 {
		t.Fatal("PDF content stream dictionary has no closing delimiter")
	}
	insertAt := contentObject + dictionaryEnd
	decoy := []byte(" /Probe <73747265616d> ")
	expanded := make([]byte, 0, len(pdf)+len(decoy))
	expanded = append(expanded, pdf[:insertAt]...)
	expanded = append(expanded, decoy...)
	expanded = append(expanded, pdf[insertAt:]...)
	newXrefOffset := oldXrefOffset + len(decoy)

	for number := 1; number < objectCount; number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offset := bytes.Index(pdf[:oldXrefOffset], header)
		if offset < 0 {
			t.Fatalf("PDF fixture has no object %d", number)
		}
		if offset >= insertAt {
			offset += len(decoy)
		}
		entryOffset := newXrefOffset + headerLength + (number-1)*20
		entry := []byte(fmt.Sprintf("%010d 00000 n \n", offset))
		if len(entry) != 20 || entryOffset+20 > len(expanded) {
			t.Fatalf("invalid xref entry bounds for object %d", number)
		}
		copy(expanded[entryOffset:entryOffset+20], entry)
	}

	offsets := make([]int, objectCount)
	for number := 1; number < objectCount; number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offsets[number] = bytes.Index(expanded[:newXrefOffset], header)
		if offsets[number] < 0 {
			t.Fatalf("expanded PDF has no object %d", number)
		}
	}
	if err := validatePDFResourceObjectTypesContext(
		context.Background(), expanded, offsets,
		[]pdfVectorPageResources{{pageObject: 3, contentObject: 4}},
		newXrefOffset,
	); err != nil {
		t.Fatalf("validate PDF after hex-string stream-token decoy: %v", err)
	}
}


func TestPDFStreamKeywordSearchSkipsArrayDecoy(t *testing.T) {
	pdf, err := buildVectorPagesPDF([]pdfVectorPage{{content: []byte("q\nQ\n")}}, 10, 10)
	if err != nil {
		t.Fatalf("build PDF fixture: %v", err)
	}
	oldXrefOffset := bytes.LastIndex(pdf, []byte("xref\n0 "))
	if oldXrefOffset < 0 {
		t.Fatal("PDF fixture has no classic xref table")
	}
	headerLineEnd := bytes.IndexByte(pdf[oldXrefOffset:], '\n')
	if headerLineEnd < 0 {
		t.Fatal("PDF xref header is malformed")
	}
	countLineEndRelative := bytes.IndexByte(pdf[oldXrefOffset+headerLineEnd+1:], '\n')
	if countLineEndRelative < 0 {
		t.Fatal("PDF xref object count line is malformed")
	}
	headerLength := headerLineEnd + 1 + countLineEndRelative + 1
	var objectCount int
	if _, err := fmt.Sscanf(string(pdf[oldXrefOffset:oldXrefOffset+headerLength]), "xref\n0 %d", &objectCount); err != nil {
		t.Fatalf("parse PDF xref object count: %v", err)
	}

	contentHeader := []byte("4 0 obj\n")
	contentObject := bytes.Index(pdf[:oldXrefOffset], contentHeader)
	if contentObject < 0 {
		t.Fatal("PDF fixture has no content stream object")
	}
	streamRelative := bytes.Index(pdf[contentObject+len(contentHeader):oldXrefOffset], []byte("stream\n"))
	if streamRelative < 0 {
		t.Fatal("PDF content object has no stream keyword")
	}
	streamAbsolute := contentObject + len(contentHeader) + streamRelative

	// Place a complete stream token inside a nested array dictionary value.
	dictionaryEnd := bytes.LastIndex(pdf[contentObject:streamAbsolute], []byte(">>"))
	if dictionaryEnd < 0 {
		t.Fatal("PDF content stream dictionary has no closing delimiter")
	}
	insertAt := contentObject + dictionaryEnd
	decoy := []byte(" /Probe [stream\n] ")
	expanded := make([]byte, 0, len(pdf)+len(decoy))
	expanded = append(expanded, pdf[:insertAt]...)
	expanded = append(expanded, decoy...)
	expanded = append(expanded, pdf[insertAt:]...)
	newXrefOffset := oldXrefOffset + len(decoy)

	for number := 1; number < objectCount; number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offset := bytes.Index(pdf[:oldXrefOffset], header)
		if offset < 0 {
			t.Fatalf("PDF fixture has no object %d", number)
		}
		if offset >= insertAt {
			offset += len(decoy)
		}
		entryOffset := newXrefOffset + headerLength + (number-1)*20
		entry := []byte(fmt.Sprintf("%010d 00000 n \n", offset))
		if len(entry) != 20 || entryOffset+20 > len(expanded) {
			t.Fatalf("invalid xref entry bounds for object %d", number)
		}
		copy(expanded[entryOffset:entryOffset+20], entry)
	}

	offsets := make([]int, objectCount)
	for number := 1; number < objectCount; number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offsets[number] = bytes.Index(expanded[:newXrefOffset], header)
		if offsets[number] < 0 {
			t.Fatalf("expanded PDF has no object %d", number)
		}
	}
	if err := validatePDFResourceObjectTypesContext(
		context.Background(), expanded, offsets,
		[]pdfVectorPageResources{{pageObject: 3, contentObject: 4}},
		newXrefOffset,
	); err != nil {
		t.Fatalf("validate PDF after array stream-token decoy: %v", err)
	}
}


func TestPDFStreamKeywordSearchSkipsNestedDictionaryDecoy(t *testing.T) {
	pdf, err := buildVectorPagesPDF([]pdfVectorPage{{content: []byte("q\nQ\n")}}, 10, 10)
	if err != nil {
		t.Fatalf("build PDF fixture: %v", err)
	}
	oldXrefOffset := bytes.LastIndex(pdf, []byte("xref\n0 "))
	if oldXrefOffset < 0 {
		t.Fatal("PDF fixture has no classic xref table")
	}
	headerLineEnd := bytes.IndexByte(pdf[oldXrefOffset:], '\n')
	if headerLineEnd < 0 {
		t.Fatal("PDF xref header is malformed")
	}
	countLineEndRelative := bytes.IndexByte(pdf[oldXrefOffset+headerLineEnd+1:], '\n')
	if countLineEndRelative < 0 {
		t.Fatal("PDF xref object count line is malformed")
	}
	headerLength := headerLineEnd + 1 + countLineEndRelative + 1
	var objectCount int
	if _, err := fmt.Sscanf(string(pdf[oldXrefOffset:oldXrefOffset+headerLength]), "xref\n0 %d", &objectCount); err != nil {
		t.Fatalf("parse PDF xref object count: %v", err)
	}

	contentHeader := []byte("4 0 obj\n")
	contentObject := bytes.Index(pdf[:oldXrefOffset], contentHeader)
	if contentObject < 0 {
		t.Fatal("PDF fixture has no content stream object")
	}
	streamRelative := bytes.Index(pdf[contentObject+len(contentHeader):oldXrefOffset], []byte("stream\n"))
	if streamRelative < 0 {
		t.Fatal("PDF content object has no stream keyword")
	}
	streamAbsolute := contentObject + len(contentHeader) + streamRelative

	// Place a stream token inside a nested dictionary value.
	dictionaryEnd := bytes.LastIndex(pdf[contentObject:streamAbsolute], []byte(">>"))
	if dictionaryEnd < 0 {
		t.Fatal("PDF content stream dictionary has no closing delimiter")
	}
	insertAt := contentObject + dictionaryEnd
	nestedDecoy := []byte(" /Probe << /Value stream >> ")
	topLevelDecoy := []byte(" stream /Other null ")
	expanded := make([]byte, 0, len(pdf)+len(nestedDecoy)+len(topLevelDecoy))
	expanded = append(expanded, pdf[:insertAt]...)
	expanded = append(expanded, nestedDecoy...)
	expanded = append(expanded, pdf[insertAt:]...)
	// Also place a top-level stream token that is not followed by an EOL.
	// It must not prevent discovery of the actual EOL-terminated operator.
	topLevelInsertAt := insertAt + len(nestedDecoy) + 2
	expanded = append(expanded[:topLevelInsertAt],
		append(topLevelDecoy, expanded[topLevelInsertAt:]...)...)
	newXrefOffset := oldXrefOffset + len(nestedDecoy) + len(topLevelDecoy)

	for number := 1; number < objectCount; number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offset := bytes.Index(pdf[:oldXrefOffset], header)
		if offset < 0 {
			t.Fatalf("PDF fixture has no object %d", number)
		}
		if offset >= insertAt+2 {
			offset += len(topLevelDecoy)
		}
		if offset >= insertAt {
			offset += len(nestedDecoy)
		}
		entryOffset := newXrefOffset + headerLength + (number-1)*20
		entry := []byte(fmt.Sprintf("%010d 00000 n \n", offset))
		if len(entry) != 20 || entryOffset+20 > len(expanded) {
			t.Fatalf("invalid xref entry bounds for object %d", number)
		}
		copy(expanded[entryOffset:entryOffset+20], entry)
	}

	offsets := make([]int, objectCount)
	for number := 1; number < objectCount; number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offsets[number] = bytes.Index(expanded[:newXrefOffset], header)
		if offsets[number] < 0 {
			t.Fatalf("expanded PDF has no object %d", number)
		}
	}
	if err := validatePDFResourceObjectTypesContext(
		context.Background(), expanded, offsets,
		[]pdfVectorPageResources{{pageObject: 3, contentObject: 4}},
		newXrefOffset,
	); err != nil {
		t.Fatalf("validate PDF after nested-dictionary stream-token decoy: %v", err)
	}
}


func TestPDFStreamKeywordSearchRejectsUnmatchedArrayCloser(t *testing.T) {
	pdf, err := buildVectorPagesPDF([]pdfVectorPage{{content: []byte("q\nQ\n")}}, 10, 10)
	if err != nil {
		t.Fatalf("build PDF fixture: %v", err)
	}
	oldXrefOffset := bytes.LastIndex(pdf, []byte("xref\n0 "))
	if oldXrefOffset < 0 {
		t.Fatal("PDF fixture has no classic xref table")
	}
	headerLineEnd := bytes.IndexByte(pdf[oldXrefOffset:], '\n')
	if headerLineEnd < 0 {
		t.Fatal("PDF xref header is malformed")
	}
	countLineEndRelative := bytes.IndexByte(pdf[oldXrefOffset+headerLineEnd+1:], '\n')
	if countLineEndRelative < 0 {
		t.Fatal("PDF xref object count line is malformed")
	}
	headerLength := headerLineEnd + 1 + countLineEndRelative + 1
	var objectCount int
	if _, err := fmt.Sscanf(string(pdf[oldXrefOffset:oldXrefOffset+headerLength]), "xref\n0 %d", &objectCount); err != nil {
		t.Fatalf("parse PDF xref object count: %v", err)
	}

	contentHeader := []byte("4 0 obj\n")
	contentObject := bytes.Index(pdf[:oldXrefOffset], contentHeader)
	if contentObject < 0 {
		t.Fatal("PDF fixture has no content stream object")
	}
	streamRelative := bytes.Index(pdf[contentObject+len(contentHeader):oldXrefOffset], []byte("stream\n"))
	if streamRelative < 0 {
		t.Fatal("PDF content object has no stream keyword")
	}
	streamAbsolute := contentObject + len(contentHeader) + streamRelative

	// Insert an unmatched array closer before the real stream operator.
	dictionaryEnd := bytes.LastIndex(pdf[contentObject:streamAbsolute], []byte(">>"))
	if dictionaryEnd < 0 {
		t.Fatal("PDF content stream dictionary has no closing delimiter")
	}
	insertAt := contentObject + dictionaryEnd
	decoy := []byte(" /Probe ] ")
	expanded := make([]byte, 0, len(pdf)+len(decoy))
	expanded = append(expanded, pdf[:insertAt]...)
	expanded = append(expanded, decoy...)
	expanded = append(expanded, pdf[insertAt:]...)
	newXrefOffset := oldXrefOffset + len(decoy)

	for number := 1; number < objectCount; number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offset := bytes.Index(pdf[:oldXrefOffset], header)
		if offset < 0 {
			t.Fatalf("PDF fixture has no object %d", number)
		}
		if offset >= insertAt {
			offset += len(decoy)
		}
		entryOffset := newXrefOffset + headerLength + (number-1)*20
		entry := []byte(fmt.Sprintf("%010d 00000 n \n", offset))
		if len(entry) != 20 || entryOffset+20 > len(expanded) {
			t.Fatalf("invalid xref entry bounds for object %d", number)
		}
		copy(expanded[entryOffset:entryOffset+20], entry)
	}

	offsets := make([]int, objectCount)
	for number := 1; number < objectCount; number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offsets[number] = bytes.Index(expanded[:newXrefOffset], header)
		if offsets[number] < 0 {
			t.Fatalf("expanded PDF has no object %d", number)
		}
	}
	if err := validatePDFResourceObjectTypesContext(
		context.Background(), expanded, offsets,
		[]pdfVectorPageResources{{pageObject: 3, contentObject: 4}},
		newXrefOffset,
	); err == nil {
		t.Fatal("expected malformed PDF delimiter structure to be rejected")
	}
}

func TestPDFStreamKeywordSearchRejectsUnmatchedDictionaryCloser(t *testing.T) {
	pdf, err := buildVectorPagesPDF([]pdfVectorPage{{content: []byte("q\nQ\n")}}, 10, 10)
	if err != nil {
		t.Fatalf("build PDF fixture: %v", err)
	}
	oldXrefOffset := bytes.LastIndex(pdf, []byte("xref\n0 "))
	if oldXrefOffset < 0 {
		t.Fatal("PDF fixture has no classic xref table")
	}
	headerLineEnd := bytes.IndexByte(pdf[oldXrefOffset:], '\n')
	if headerLineEnd < 0 {
		t.Fatal("PDF xref header is malformed")
	}
	countLineEndRelative := bytes.IndexByte(pdf[oldXrefOffset+headerLineEnd+1:], '\n')
	if countLineEndRelative < 0 {
		t.Fatal("PDF xref object count line is malformed")
	}
	headerLength := headerLineEnd + 1 + countLineEndRelative + 1
	var objectCount int
	if _, err := fmt.Sscanf(string(pdf[oldXrefOffset:oldXrefOffset+headerLength]), "xref\n0 %d", &objectCount); err != nil {
		t.Fatalf("parse PDF xref object count: %v", err)
	}

	contentHeader := []byte("4 0 obj\n")
	contentObject := bytes.Index(pdf[:oldXrefOffset], contentHeader)
	if contentObject < 0 {
		t.Fatal("PDF fixture has no content stream object")
	}
	streamRelative := bytes.Index(pdf[contentObject+len(contentHeader):oldXrefOffset], []byte("stream\n"))
	if streamRelative < 0 {
		t.Fatal("PDF content object has no stream keyword")
	}
	streamAbsolute := contentObject + len(contentHeader) + streamRelative

	// Insert an unmatched dictionary closer before the real stream operator.
	dictionaryEnd := bytes.LastIndex(pdf[contentObject:streamAbsolute], []byte(">>"))
	if dictionaryEnd < 0 {
		t.Fatal("PDF content stream dictionary has no closing delimiter")
	}
	insertAt := contentObject + dictionaryEnd
	decoy := []byte(" /Probe >> ")
	expanded := make([]byte, 0, len(pdf)+len(decoy))
	expanded = append(expanded, pdf[:insertAt]...)
	expanded = append(expanded, decoy...)
	expanded = append(expanded, pdf[insertAt:]...)
	newXrefOffset := oldXrefOffset + len(decoy)

	for number := 1; number < objectCount; number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offset := bytes.Index(pdf[:oldXrefOffset], header)
		if offset < 0 {
			t.Fatalf("PDF fixture has no object %d", number)
		}
		if offset >= insertAt {
			offset += len(decoy)
		}
		entryOffset := newXrefOffset + headerLength + (number-1)*20
		entry := []byte(fmt.Sprintf("%010d 00000 n \n", offset))
		if len(entry) != 20 || entryOffset+20 > len(expanded) {
			t.Fatalf("invalid xref entry bounds for object %d", number)
		}
		copy(expanded[entryOffset:entryOffset+20], entry)
	}

	offsets := make([]int, objectCount)
	for number := 1; number < objectCount; number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offsets[number] = bytes.Index(expanded[:newXrefOffset], header)
		if offsets[number] < 0 {
			t.Fatalf("expanded PDF has no object %d", number)
		}
	}
	if err := validatePDFResourceObjectTypesContext(
		context.Background(), expanded, offsets,
		[]pdfVectorPageResources{{pageObject: 3, contentObject: 4}},
		newXrefOffset,
	); err == nil {
		t.Fatal("expected malformed PDF delimiter structure to be rejected")
	}
}

func TestPDFStreamKeywordSearchRejectsUnmatchedStringCloser(t *testing.T) {
	pdf, err := buildVectorPagesPDF([]pdfVectorPage{{content: []byte("q\nQ\n")}}, 10, 10)
	if err != nil {
		t.Fatalf("build PDF fixture: %v", err)
	}
	oldXrefOffset := bytes.LastIndex(pdf, []byte("xref\n0 "))
	if oldXrefOffset < 0 {
		t.Fatal("PDF fixture has no classic xref table")
	}
	headerLineEnd := bytes.IndexByte(pdf[oldXrefOffset:], '\n')
	if headerLineEnd < 0 {
		t.Fatal("PDF xref header is malformed")
	}
	countLineEndRelative := bytes.IndexByte(pdf[oldXrefOffset+headerLineEnd+1:], '\n')
	if countLineEndRelative < 0 {
		t.Fatal("PDF xref object count line is malformed")
	}
	headerLength := headerLineEnd + 1 + countLineEndRelative + 1
	var objectCount int
	if _, err := fmt.Sscanf(string(pdf[oldXrefOffset:oldXrefOffset+headerLength]), "xref\n0 %d", &objectCount); err != nil {
		t.Fatalf("parse PDF xref object count: %v", err)
	}

	contentHeader := []byte("4 0 obj\n")
	contentObject := bytes.Index(pdf[:oldXrefOffset], contentHeader)
	if contentObject < 0 {
		t.Fatal("PDF fixture has no content stream object")
	}
	streamRelative := bytes.Index(pdf[contentObject+len(contentHeader):oldXrefOffset], []byte("stream\n"))
	if streamRelative < 0 {
		t.Fatal("PDF content object has no stream keyword")
	}
	streamAbsolute := contentObject + len(contentHeader) + streamRelative

	// Insert an unmatched literal-string closer before the real stream operator.
	dictionaryEnd := bytes.LastIndex(pdf[contentObject:streamAbsolute], []byte(">>"))
	if dictionaryEnd < 0 {
		t.Fatal("PDF content stream dictionary has no closing delimiter")
	}
	insertAt := contentObject + dictionaryEnd
	decoy := []byte(" /Probe ) ")
	expanded := make([]byte, 0, len(pdf)+len(decoy))
	expanded = append(expanded, pdf[:insertAt]...)
	expanded = append(expanded, decoy...)
	expanded = append(expanded, pdf[insertAt:]...)
	newXrefOffset := oldXrefOffset + len(decoy)

	for number := 1; number < objectCount; number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offset := bytes.Index(pdf[:oldXrefOffset], header)
		if offset < 0 {
			t.Fatalf("PDF fixture has no object %d", number)
		}
		if offset >= insertAt {
			offset += len(decoy)
		}
		entryOffset := newXrefOffset + headerLength + (number-1)*20
		entry := []byte(fmt.Sprintf("%010d 00000 n \n", offset))
		if len(entry) != 20 || entryOffset+20 > len(expanded) {
			t.Fatalf("invalid xref entry bounds for object %d", number)
		}
		copy(expanded[entryOffset:entryOffset+20], entry)
	}

	offsets := make([]int, objectCount)
	for number := 1; number < objectCount; number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offsets[number] = bytes.Index(expanded[:newXrefOffset], header)
		if offsets[number] < 0 {
			t.Fatalf("expanded PDF has no object %d", number)
		}
	}
	if err := validatePDFResourceObjectTypesContext(
		context.Background(), expanded, offsets,
		[]pdfVectorPageResources{{pageObject: 3, contentObject: 4}},
		newXrefOffset,
	); err == nil {
		t.Fatal("expected malformed PDF delimiter structure to be rejected")
	}
}

func TestPDFStreamKeywordSearchRejectsUnmatchedHexStringCloser(t *testing.T) {
	pdf, err := buildVectorPagesPDF([]pdfVectorPage{{content: []byte("q\nQ\n")}}, 10, 10)
	if err != nil {
		t.Fatalf("build PDF fixture: %v", err)
	}
	oldXrefOffset := bytes.LastIndex(pdf, []byte("xref\n0 "))
	if oldXrefOffset < 0 {
		t.Fatal("PDF fixture has no classic xref table")
	}
	headerLineEnd := bytes.IndexByte(pdf[oldXrefOffset:], '\n')
	if headerLineEnd < 0 {
		t.Fatal("PDF xref header is malformed")
	}
	countLineEndRelative := bytes.IndexByte(pdf[oldXrefOffset+headerLineEnd+1:], '\n')
	if countLineEndRelative < 0 {
		t.Fatal("PDF xref object count line is malformed")
	}
	headerLength := headerLineEnd + 1 + countLineEndRelative + 1
	var objectCount int
	if _, err := fmt.Sscanf(string(pdf[oldXrefOffset:oldXrefOffset+headerLength]), "xref\n0 %d", &objectCount); err != nil {
		t.Fatalf("parse PDF xref object count: %v", err)
	}

	contentHeader := []byte("4 0 obj\n")
	contentObject := bytes.Index(pdf[:oldXrefOffset], contentHeader)
	if contentObject < 0 {
		t.Fatal("PDF fixture has no content stream object")
	}
	streamRelative := bytes.Index(pdf[contentObject+len(contentHeader):oldXrefOffset], []byte("stream\n"))
	if streamRelative < 0 {
		t.Fatal("PDF content object has no stream keyword")
	}
	streamAbsolute := contentObject + len(contentHeader) + streamRelative

	// Insert an unmatched hex-string closer before the real stream operator.
	dictionaryEnd := bytes.LastIndex(pdf[contentObject:streamAbsolute], []byte(">>"))
	if dictionaryEnd < 0 {
		t.Fatal("PDF content stream dictionary has no closing delimiter")
	}
	insertAt := contentObject + dictionaryEnd
	decoy := []byte(" /Probe > ")
	expanded := make([]byte, 0, len(pdf)+len(decoy))
	expanded = append(expanded, pdf[:insertAt]...)
	expanded = append(expanded, decoy...)
	expanded = append(expanded, pdf[insertAt:]...)
	newXrefOffset := oldXrefOffset + len(decoy)

	for number := 1; number < objectCount; number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offset := bytes.Index(pdf[:oldXrefOffset], header)
		if offset < 0 {
			t.Fatalf("PDF fixture has no object %d", number)
		}
		if offset >= insertAt {
			offset += len(decoy)
		}
		entryOffset := newXrefOffset + headerLength + (number-1)*20
		entry := []byte(fmt.Sprintf("%010d 00000 n \n", offset))
		if len(entry) != 20 || entryOffset+20 > len(expanded) {
			t.Fatalf("invalid xref entry bounds for object %d", number)
		}
		copy(expanded[entryOffset:entryOffset+20], entry)
	}

	offsets := make([]int, objectCount)
	for number := 1; number < objectCount; number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offsets[number] = bytes.Index(expanded[:newXrefOffset], header)
		if offsets[number] < 0 {
			t.Fatalf("expanded PDF has no object %d", number)
		}
	}
	if err := validatePDFResourceObjectTypesContext(
		context.Background(), expanded, offsets,
		[]pdfVectorPageResources{{pageObject: 3, contentObject: 4}},
		newXrefOffset,
	); err == nil {
		t.Fatal("expected malformed PDF delimiter structure to be rejected")
	}
}

func TestPDFStreamKeywordSearchRejectsUnclosedArray(t *testing.T) {
	pdf, err := buildVectorPagesPDF([]pdfVectorPage{{content: []byte("q\nQ\n")}}, 10, 10)
	if err != nil {
		t.Fatalf("build PDF fixture: %v", err)
	}
	oldXrefOffset := bytes.LastIndex(pdf, []byte("xref\n0 "))
	if oldXrefOffset < 0 {
		t.Fatal("PDF fixture has no classic xref table")
	}
	headerLineEnd := bytes.IndexByte(pdf[oldXrefOffset:], '\n')
	if headerLineEnd < 0 {
		t.Fatal("PDF xref header is malformed")
	}
	countLineEndRelative := bytes.IndexByte(pdf[oldXrefOffset+headerLineEnd+1:], '\n')
	if countLineEndRelative < 0 {
		t.Fatal("PDF xref object count line is malformed")
	}
	headerLength := headerLineEnd + 1 + countLineEndRelative + 1
	var objectCount int
	if _, err := fmt.Sscanf(string(pdf[oldXrefOffset:oldXrefOffset+headerLength]), "xref\n0 %d", &objectCount); err != nil {
		t.Fatalf("parse PDF xref object count: %v", err)
	}

	contentHeader := []byte("4 0 obj\n")
	contentObject := bytes.Index(pdf[:oldXrefOffset], contentHeader)
	if contentObject < 0 {
		t.Fatal("PDF fixture has no content stream object")
	}
	streamRelative := bytes.Index(pdf[contentObject+len(contentHeader):oldXrefOffset], []byte("stream\n"))
	if streamRelative < 0 {
		t.Fatal("PDF content object has no stream keyword")
	}
	streamAbsolute := contentObject + len(contentHeader) + streamRelative

	// Insert an unclosed array before the real stream operator.
	dictionaryEnd := bytes.LastIndex(pdf[contentObject:streamAbsolute], []byte(">>"))
	if dictionaryEnd < 0 {
		t.Fatal("PDF content stream dictionary has no closing delimiter")
	}
	insertAt := contentObject + dictionaryEnd
	decoy := []byte(" /Probe [ ")
	expanded := make([]byte, 0, len(pdf)+len(decoy))
	expanded = append(expanded, pdf[:insertAt]...)
	expanded = append(expanded, decoy...)
	expanded = append(expanded, pdf[insertAt:]...)
	newXrefOffset := oldXrefOffset + len(decoy)

	for number := 1; number < objectCount; number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offset := bytes.Index(pdf[:oldXrefOffset], header)
		if offset < 0 {
			t.Fatalf("PDF fixture has no object %d", number)
		}
		if offset >= insertAt {
			offset += len(decoy)
		}
		entryOffset := newXrefOffset + headerLength + (number-1)*20
		entry := []byte(fmt.Sprintf("%010d 00000 n \n", offset))
		if len(entry) != 20 || entryOffset+20 > len(expanded) {
			t.Fatalf("invalid xref entry bounds for object %d", number)
		}
		copy(expanded[entryOffset:entryOffset+20], entry)
	}

	offsets := make([]int, objectCount)
	for number := 1; number < objectCount; number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offsets[number] = bytes.Index(expanded[:newXrefOffset], header)
		if offsets[number] < 0 {
			t.Fatalf("expanded PDF has no object %d", number)
		}
	}
	if err := validatePDFResourceObjectTypesContext(
		context.Background(), expanded, offsets,
		[]pdfVectorPageResources{{pageObject: 3, contentObject: 4}},
		newXrefOffset,
	); err == nil {
		t.Fatal("expected malformed PDF delimiter structure to be rejected")
	}
}

func TestPDFStreamKeywordSearchRejectsUnclosedNestedDictionary(t *testing.T) {
	pdf, err := buildVectorPagesPDF([]pdfVectorPage{{content: []byte("q\nQ\n")}}, 10, 10)
	if err != nil {
		t.Fatalf("build PDF fixture: %v", err)
	}
	oldXrefOffset := bytes.LastIndex(pdf, []byte("xref\n0 "))
	if oldXrefOffset < 0 {
		t.Fatal("PDF fixture has no classic xref table")
	}
	headerLineEnd := bytes.IndexByte(pdf[oldXrefOffset:], '\n')
	if headerLineEnd < 0 {
		t.Fatal("PDF xref header is malformed")
	}
	countLineEndRelative := bytes.IndexByte(pdf[oldXrefOffset+headerLineEnd+1:], '\n')
	if countLineEndRelative < 0 {
		t.Fatal("PDF xref object count line is malformed")
	}
	headerLength := headerLineEnd + 1 + countLineEndRelative + 1
	var objectCount int
	if _, err := fmt.Sscanf(string(pdf[oldXrefOffset:oldXrefOffset+headerLength]), "xref\n0 %d", &objectCount); err != nil {
		t.Fatalf("parse PDF xref object count: %v", err)
	}

	contentHeader := []byte("4 0 obj\n")
	contentObject := bytes.Index(pdf[:oldXrefOffset], contentHeader)
	if contentObject < 0 {
		t.Fatal("PDF fixture has no content stream object")
	}
	streamRelative := bytes.Index(pdf[contentObject+len(contentHeader):oldXrefOffset], []byte("stream\n"))
	if streamRelative < 0 {
		t.Fatal("PDF content object has no stream keyword")
	}
	streamAbsolute := contentObject + len(contentHeader) + streamRelative

	// Insert an unclosed nested dictionary before the real stream operator.
	dictionaryEnd := bytes.LastIndex(pdf[contentObject:streamAbsolute], []byte(">>"))
	if dictionaryEnd < 0 {
		t.Fatal("PDF content stream dictionary has no closing delimiter")
	}
	insertAt := contentObject + dictionaryEnd
	decoy := []byte(" /Probe << /Nested << ")
	expanded := make([]byte, 0, len(pdf)+len(decoy))
	expanded = append(expanded, pdf[:insertAt]...)
	expanded = append(expanded, decoy...)
	expanded = append(expanded, pdf[insertAt:]...)
	newXrefOffset := oldXrefOffset + len(decoy)

	for number := 1; number < objectCount; number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offset := bytes.Index(pdf[:oldXrefOffset], header)
		if offset < 0 {
			t.Fatalf("PDF fixture has no object %d", number)
		}
		if offset >= insertAt {
			offset += len(decoy)
		}
		entryOffset := newXrefOffset + headerLength + (number-1)*20
		entry := []byte(fmt.Sprintf("%010d 00000 n \n", offset))
		if len(entry) != 20 || entryOffset+20 > len(expanded) {
			t.Fatalf("invalid xref entry bounds for object %d", number)
		}
		copy(expanded[entryOffset:entryOffset+20], entry)
	}

	offsets := make([]int, objectCount)
	for number := 1; number < objectCount; number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offsets[number] = bytes.Index(expanded[:newXrefOffset], header)
		if offsets[number] < 0 {
			t.Fatalf("expanded PDF has no object %d", number)
		}
	}
	if err := validatePDFResourceObjectTypesContext(
		context.Background(), expanded, offsets,
		[]pdfVectorPageResources{{pageObject: 3, contentObject: 4}},
		newXrefOffset,
	); err == nil {
		t.Fatal("expected malformed PDF delimiter structure to be rejected")
	}
}

func TestPDFStreamKeywordSearchRejectsUnclosedLiteralString(t *testing.T) {
	pdf, err := buildVectorPagesPDF([]pdfVectorPage{{content: []byte("q\nQ\n")}}, 10, 10)
	if err != nil {
		t.Fatalf("build PDF fixture: %v", err)
	}
	oldXrefOffset := bytes.LastIndex(pdf, []byte("xref\n0 "))
	if oldXrefOffset < 0 {
		t.Fatal("PDF fixture has no classic xref table")
	}
	headerLineEnd := bytes.IndexByte(pdf[oldXrefOffset:], '\n')
	if headerLineEnd < 0 {
		t.Fatal("PDF xref header is malformed")
	}
	countLineEndRelative := bytes.IndexByte(pdf[oldXrefOffset+headerLineEnd+1:], '\n')
	if countLineEndRelative < 0 {
		t.Fatal("PDF xref object count line is malformed")
	}
	headerLength := headerLineEnd + 1 + countLineEndRelative + 1
	var objectCount int
	if _, err := fmt.Sscanf(string(pdf[oldXrefOffset:oldXrefOffset+headerLength]), "xref\n0 %d", &objectCount); err != nil {
		t.Fatalf("parse PDF xref object count: %v", err)
	}

	contentHeader := []byte("4 0 obj\n")
	contentObject := bytes.Index(pdf[:oldXrefOffset], contentHeader)
	if contentObject < 0 {
		t.Fatal("PDF fixture has no content stream object")
	}
	streamRelative := bytes.Index(pdf[contentObject+len(contentHeader):oldXrefOffset], []byte("stream\n"))
	if streamRelative < 0 {
		t.Fatal("PDF content object has no stream keyword")
	}
	streamAbsolute := contentObject + len(contentHeader) + streamRelative

	// Insert an unclosed literal string before the real stream operator.
	dictionaryEnd := bytes.LastIndex(pdf[contentObject:streamAbsolute], []byte(">>"))
	if dictionaryEnd < 0 {
		t.Fatal("PDF content stream dictionary has no closing delimiter")
	}
	insertAt := contentObject + dictionaryEnd
	decoy := []byte(" /Probe (unterminated ")
	expanded := make([]byte, 0, len(pdf)+len(decoy))
	expanded = append(expanded, pdf[:insertAt]...)
	expanded = append(expanded, decoy...)
	expanded = append(expanded, pdf[insertAt:]...)
	newXrefOffset := oldXrefOffset + len(decoy)

	for number := 1; number < objectCount; number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offset := bytes.Index(pdf[:oldXrefOffset], header)
		if offset < 0 {
			t.Fatalf("PDF fixture has no object %d", number)
		}
		if offset >= insertAt {
			offset += len(decoy)
		}
		entryOffset := newXrefOffset + headerLength + (number-1)*20
		entry := []byte(fmt.Sprintf("%010d 00000 n \n", offset))
		if len(entry) != 20 || entryOffset+20 > len(expanded) {
			t.Fatalf("invalid xref entry bounds for object %d", number)
		}
		copy(expanded[entryOffset:entryOffset+20], entry)
	}

	offsets := make([]int, objectCount)
	for number := 1; number < objectCount; number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offsets[number] = bytes.Index(expanded[:newXrefOffset], header)
		if offsets[number] < 0 {
			t.Fatalf("expanded PDF has no object %d", number)
		}
	}
	if err := validatePDFResourceObjectTypesContext(
		context.Background(), expanded, offsets,
		[]pdfVectorPageResources{{pageObject: 3, contentObject: 4}},
		newXrefOffset,
	); err == nil {
		t.Fatal("expected malformed PDF delimiter structure to be rejected")
	}
}

func TestPDFStreamKeywordSearchRejectsUnclosedHexString(t *testing.T) {
	pdf, err := buildVectorPagesPDF([]pdfVectorPage{{content: []byte("q\nQ\n")}}, 10, 10)
	if err != nil {
		t.Fatalf("build PDF fixture: %v", err)
	}
	oldXrefOffset := bytes.LastIndex(pdf, []byte("xref\n0 "))
	if oldXrefOffset < 0 {
		t.Fatal("PDF fixture has no classic xref table")
	}
	headerLineEnd := bytes.IndexByte(pdf[oldXrefOffset:], '\n')
	if headerLineEnd < 0 {
		t.Fatal("PDF xref header is malformed")
	}
	countLineEndRelative := bytes.IndexByte(pdf[oldXrefOffset+headerLineEnd+1:], '\n')
	if countLineEndRelative < 0 {
		t.Fatal("PDF xref object count line is malformed")
	}
	headerLength := headerLineEnd + 1 + countLineEndRelative + 1
	var objectCount int
	if _, err := fmt.Sscanf(string(pdf[oldXrefOffset:oldXrefOffset+headerLength]), "xref\n0 %d", &objectCount); err != nil {
		t.Fatalf("parse PDF xref object count: %v", err)
	}

	contentHeader := []byte("4 0 obj\n")
	contentObject := bytes.Index(pdf[:oldXrefOffset], contentHeader)
	if contentObject < 0 {
		t.Fatal("PDF fixture has no content stream object")
	}
	streamRelative := bytes.Index(pdf[contentObject+len(contentHeader):oldXrefOffset], []byte("stream\n"))
	if streamRelative < 0 {
		t.Fatal("PDF content object has no stream keyword")
	}
	streamAbsolute := contentObject + len(contentHeader) + streamRelative

	// Insert an unclosed hexadecimal string before the real stream operator.
	dictionaryEnd := bytes.LastIndex(pdf[contentObject:streamAbsolute], []byte(">>"))
	if dictionaryEnd < 0 {
		t.Fatal("PDF content stream dictionary has no closing delimiter")
	}
	insertAt := contentObject + dictionaryEnd
	decoy := []byte(" /Probe <73747265616d ")
	expanded := make([]byte, 0, len(pdf)+len(decoy))
	expanded = append(expanded, pdf[:insertAt]...)
	expanded = append(expanded, decoy...)
	expanded = append(expanded, pdf[insertAt:]...)
	newXrefOffset := oldXrefOffset + len(decoy)

	for number := 1; number < objectCount; number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offset := bytes.Index(pdf[:oldXrefOffset], header)
		if offset < 0 {
			t.Fatalf("PDF fixture has no object %d", number)
		}
		if offset >= insertAt {
			offset += len(decoy)
		}
		entryOffset := newXrefOffset + headerLength + (number-1)*20
		entry := []byte(fmt.Sprintf("%010d 00000 n \n", offset))
		if len(entry) != 20 || entryOffset+20 > len(expanded) {
			t.Fatalf("invalid xref entry bounds for object %d", number)
		}
		copy(expanded[entryOffset:entryOffset+20], entry)
	}

	offsets := make([]int, objectCount)
	for number := 1; number < objectCount; number++ {
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		offsets[number] = bytes.Index(expanded[:newXrefOffset], header)
		if offsets[number] < 0 {
			t.Fatalf("expanded PDF has no object %d", number)
		}
	}
	if err := validatePDFResourceObjectTypesContext(
		context.Background(), expanded, offsets,
		[]pdfVectorPageResources{{pageObject: 3, contentObject: 4}},
		newXrefOffset,
	); err == nil {
		t.Fatal("expected malformed PDF delimiter structure to be rejected")
	}
}

func TestCountPDFDictionaryKeys(t *testing.T) {
	for _, test := range []struct {
		name string
		body string
		key string
		want int
	}{
		{name: "single top-level key", body: "<< /Length 12 >>", key: "Length", want: 1},
		{name: "duplicate top-level keys", body: "<< /Length 12 /Length 13 >>", key: "Length", want: 2},
		{name: "nested and array keys are ignored", body: "<< /Nested << /Length 99 >> /Values [/Length 88] /Length 7 >>", key: "Length", want: 1},
		{name: "comment and string decoys are ignored", body: "<< % /Length 99\\n /Note (/Length 88) /Length 7 >>", key: "Length", want: 1},
		{name: "malformed dictionary returns zero", body: "<< /Length 7", key: "Length", want: 0},
	} {
		t.Run(test.name, func(t *testing.T) {
			if got := countPDFDictionaryKeys([]byte(test.body), test.key); got != test.want {
				t.Fatalf("countPDFDictionaryKeys(%q, %q) = %d, want %d", test.body, test.key, got, test.want)
			}
		})
	}
}
