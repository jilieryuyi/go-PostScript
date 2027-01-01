package render

import (
	"bytes"
	"compress/zlib"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"
	"testing"

	"github.com/jilieryuyi/go-PostScript/graphics"
)

// pdfPageContentForSelectionTest extracts a generated page-content stream by object number.

func pdfPageContentForSelectionTest(t *testing.T, output []byte, objectNumber int) []byte {
	t.Helper()
	if objectNumber <= 0 {
		t.Fatalf("invalid PDF content object number %d", objectNumber)
	}
	objectHeader := []byte(fmt.Sprintf("%d 0 obj\n", objectNumber))
	objectStart := bytes.Index(output, objectHeader)
	if objectStart < 0 {
		t.Fatalf("PDF content object %d not found", objectNumber)
	}
	streamMarker := []byte("\nstream\n")
	streamStart := bytes.Index(output[objectStart+len(objectHeader):], streamMarker)
	if streamStart < 0 {
		t.Fatalf("PDF content object %d has no stream", objectNumber)
	}
	streamStart += objectStart + len(objectHeader) + len(streamMarker)
	streamEnd := bytes.Index(output[streamStart:], []byte("\nendstream"))
	if streamEnd < 0 {
		t.Fatalf("PDF content object %d has no endstream marker", objectNumber)
	}
	return append([]byte(nil), output[streamStart:streamStart+streamEnd]...)
}

// pdfPageImageObjectForSelectionTest verifies that a page-local image resource
// is both referenced by the page dictionary and invoked by its content stream.
func pdfPageImageObjectForSelectionTest(t *testing.T, output, content []byte) int {
	t.Helper()
	pageTypeAt := bytes.Index(output, []byte("/Type /Page "))
	if pageTypeAt < 0 {
		t.Fatal("PDF has no page dictionary")
	}
	objectHeaderAt := bytes.LastIndex(output[:pageTypeAt], []byte(" 0 obj\n"))
	if objectHeaderAt < 0 {
		t.Fatal("PDF page dictionary has no indirect-object header")
	}
	lineStart := bytes.LastIndex(output[:objectHeaderAt], []byte("\n")) + 1
	var pageObject int
	if _, err := fmt.Sscanf(string(output[lineStart:objectHeaderAt]), "%d", &pageObject); err != nil || pageObject <= 0 {
		t.Fatalf("parse PDF page object number: object=%d err=%v", pageObject, err)
	}
	bodyStart := objectHeaderAt + len(" 0 obj\n")
	bodyEnd := bytes.Index(output[bodyStart:], []byte("\nendobj"))
	if bodyEnd < 0 {
		t.Fatalf("PDF page object %d has no endobj marker", pageObject)
	}
	pageBody := output[bodyStart : bodyStart+bodyEnd]
	resourceAt := bytes.Index(pageBody, []byte("/XObject <<"))
	if resourceAt < 0 {
		t.Fatalf("PDF page object %d has no XObject resource dictionary", pageObject)
	}
	resourceStart := resourceAt + len("/XObject <<")
	resourceEnd := bytes.Index(pageBody[resourceStart:], []byte(" >>"))
	if resourceEnd < 0 {
		t.Fatalf("PDF page object %d has an unterminated XObject resource dictionary", pageObject)
	}
	entries := strings.Fields(string(pageBody[resourceStart : resourceStart+resourceEnd]))
	if len(entries) == 0 || len(entries)%4 != 0 {
		t.Fatalf("PDF page object %d has malformed XObject resource entries: %q", pageObject, entries)
	}
	for index := 0; index < len(entries); index += 4 {
		name := entries[index]
		var imageObject int
		if !strings.HasPrefix(name, "/") ||
			entries[index+2] != "0" || entries[index+3] != "R" {
			t.Fatalf("PDF page object %d has malformed XObject reference: %q", pageObject, entries[index:index+4])
		}
		if _, err := strconv.Atoi(entries[index+1]); err != nil {
			t.Fatalf("parse PDF XObject %s number: %v", name, err)
		} else {
			imageObject, _ = strconv.Atoi(entries[index+1])
		}
		if imageObject <= 0 {
			t.Fatalf("PDF page object %d XObject %s has invalid object number %d", pageObject, name, imageObject)
		}
		invocation := []byte(name + " Do")
		if !bytes.Contains(content, invocation) {
			continue
		}
		imageHeader := []byte(fmt.Sprintf("%d 0 obj\n", imageObject))
		imageStart := bytes.Index(output, imageHeader)
		if imageStart < 0 {
			t.Fatalf("PDF page XObject %s references missing object %d", name, imageObject)
		}
		imageBodyStart := imageStart + len(imageHeader)
		imageBodyEnd := bytes.Index(output[imageBodyStart:], []byte("\nendobj"))
		if imageBodyEnd < 0 {
			t.Fatalf("PDF image object %d has no endobj marker", imageObject)
		}
		imageBody := output[imageBodyStart : imageBodyStart+imageBodyEnd]
		if !bytes.Contains(imageBody, []byte("/Type /XObject")) ||
			!bytes.Contains(imageBody, []byte("/Subtype /Image")) {
			t.Fatalf("PDF page resource %s object %d is not an image XObject", name, imageObject)
		}
		widthAt := bytes.Index(imageBody, []byte("/Width "))
		if widthAt < 0 {
			t.Fatalf("PDF image object %d has no Width entry", imageObject)
		}
		var imageWidth int
		if _, err := fmt.Sscanf(string(imageBody[widthAt:]), "/Width %d", &imageWidth); err != nil || imageWidth <= 0 {
			t.Fatalf("parse PDF image object %d Width: value=%d err=%v", imageObject, imageWidth, err)
		}
		heightAt := bytes.Index(imageBody, []byte("/Height "))
		if heightAt < 0 {
			t.Fatalf("PDF image object %d has no Height entry", imageObject)
		}
		var imageHeight int
		if _, err := fmt.Sscanf(string(imageBody[heightAt:]), "/Height %d", &imageHeight); err != nil || imageHeight <= 0 {
			t.Fatalf("parse PDF image object %d Height: value=%d err=%v", imageObject, imageHeight, err)
		}
		streamMarker := []byte("\nstream\n")
		streamAt := bytes.Index(imageBody, streamMarker)
		if streamAt < 0 {
			t.Fatalf("PDF image object %d has no data stream", imageObject)
		}
		streamStart := streamAt + len(streamMarker)
		streamEnd := bytes.Index(imageBody[streamStart:], []byte("\nendstream"))
		if streamEnd <= 0 {
			t.Fatalf("PDF image object %d has an empty or unterminated data stream", imageObject)
		}
		lengthAt := bytes.Index(imageBody[:streamAt], []byte("/Length "))
		if lengthAt < 0 {
			t.Fatalf("PDF image object %d has no Length entry", imageObject)
		}
		var declaredStreamLength int
		if _, err := fmt.Sscanf(string(imageBody[lengthAt:]), "/Length %d", &declaredStreamLength); err != nil || declaredStreamLength < 0 {
			t.Fatalf("parse PDF image object %d Length: value=%d err=%v", imageObject, declaredStreamLength, err)
		}
		if declaredStreamLength != streamEnd {
			t.Fatalf("PDF image object %d Length = %d; actual compressed stream length = %d",
				imageObject, declaredStreamLength, streamEnd)
		}
		if !bytes.Contains(imageBody, []byte("/BitsPerComponent 8")) {
			t.Fatalf("PDF image object %d does not declare 8-bit samples", imageObject)
		}
		channels := 0
		switch {
		case bytes.Contains(imageBody, []byte("/ColorSpace /DeviceRGB")):
			channels = 3
		case bytes.Contains(imageBody, []byte("/ColorSpace /DeviceGray")):
			channels = 1
		default:
			t.Fatalf("PDF image object %d has an unsupported or missing direct color space", imageObject)
		}
		maxInt := int(^uint(0) >> 1)
		if imageWidth > maxInt/imageHeight {
			t.Fatalf("PDF image object %d dimensions overflow: %d x %d", imageObject, imageWidth, imageHeight)
		}
		pixelCount := imageWidth * imageHeight
		if pixelCount > maxInt/channels {
			t.Fatalf("PDF image object %d sample count overflows: %d pixels x %d channels", imageObject, pixelCount, channels)
		}
		expectedSamples := pixelCount * channels
		if expectedSamples >= maxInt {
			t.Fatalf("PDF image object %d sample count is too large to validate safely: %d", imageObject, expectedSamples)
		}
		if !bytes.Contains(imageBody, []byte("/Filter /FlateDecode")) {
			t.Fatalf("PDF image object %d does not declare FlateDecode", imageObject)
		}
		compressed := imageBody[streamStart : streamStart+streamEnd]
		compressedReader := bytes.NewReader(compressed)
		reader, err := zlib.NewReader(compressedReader)
		if err != nil {
			t.Fatalf("open PDF image object %d Flate stream: %v", imageObject, err)
		}
		decoded, readErr := io.ReadAll(io.LimitReader(reader, int64(expectedSamples)+1))
		closeErr := reader.Close()
		if readErr != nil {
			t.Fatalf("decode PDF image object %d Flate stream: %v", imageObject, readErr)
		}
		if closeErr != nil {
			t.Fatalf("close PDF image object %d Flate stream: %v", imageObject, closeErr)
		}
		if compressedReader.Len() != 0 {
			t.Fatalf("PDF image object %d Flate stream has %d trailing compressed bytes",
				imageObject, compressedReader.Len())
		}
		if len(decoded) != expectedSamples {
			t.Fatalf("PDF image object %d decoded sample count = %d; want %d (%d x %d x %d)",
				imageObject, len(decoded), expectedSamples, imageWidth, imageHeight, channels)
		}

		// A transparent RGB image must carry a dimension-matched grayscale
		// soft mask. Validate the mask payload independently rather than
		// accepting a dangling or malformed /SMask reference.
		maskAt := bytes.Index(imageBody, []byte("/SMask "))
		if maskAt >= 0 {
			var maskObject int
			if _, err := fmt.Sscanf(string(imageBody[maskAt:]), "/SMask %d 0 R", &maskObject); err != nil || maskObject <= 0 {
				t.Fatalf("parse PDF image object %d soft-mask reference: object=%d err=%v", imageObject, maskObject, err)
			}
			maskHeader := []byte(fmt.Sprintf("%d 0 obj\n", maskObject))
			maskStart := bytes.Index(output, maskHeader)
			if maskStart < 0 {
				t.Fatalf("PDF image object %d references missing soft-mask object %d", imageObject, maskObject)
			}
			maskBodyStart := maskStart + len(maskHeader)
			maskBodyEnd := bytes.Index(output[maskBodyStart:], []byte("\nendobj"))
			if maskBodyEnd < 0 {
				t.Fatalf("PDF soft-mask object %d has no endobj marker", maskObject)
			}
			maskBody := output[maskBodyStart : maskBodyStart+maskBodyEnd]
			if !bytes.Contains(maskBody, []byte("/Type /XObject")) ||
				!bytes.Contains(maskBody, []byte("/Subtype /Image")) ||
				!bytes.Contains(maskBody, []byte("/ColorSpace /DeviceGray")) ||
				!bytes.Contains(maskBody, []byte("/BitsPerComponent 8")) ||
				!bytes.Contains(maskBody, []byte("/Filter /FlateDecode")) {
				t.Fatalf("PDF image object %d references an invalid grayscale Flate soft mask %d: %s",
					imageObject, maskObject, maskBody)
			}
			for _, dimension := range []struct {
				name string
				want int
			}{{name: "Width", want: imageWidth}, {name: "Height", want: imageHeight}} {
				position := bytes.Index(maskBody, []byte("/"+dimension.name+" "))
				if position < 0 {
					t.Fatalf("PDF soft-mask object %d has no %s entry", maskObject, dimension.name)
				}
				var got int
				if _, err := fmt.Sscanf(string(maskBody[position:]), "/"+dimension.name+" %d", &got); err != nil || got != dimension.want {
					t.Fatalf("PDF soft-mask object %d %s = %d; want %d (parse error: %v)",
						maskObject, dimension.name, got, dimension.want, err)
				}
			}
			maskStreamAt := bytes.Index(maskBody, streamMarker)
			if maskStreamAt < 0 {
				t.Fatalf("PDF soft-mask object %d has no data stream", maskObject)
			}
			maskStreamStart := maskStreamAt + len(streamMarker)
			maskStreamEnd := bytes.Index(maskBody[maskStreamStart:], []byte("\nendstream"))
			if maskStreamEnd <= 0 {
				t.Fatalf("PDF soft-mask object %d has an empty or unterminated data stream", maskObject)
			}
			maskLengthAt := bytes.Index(maskBody[:maskStreamAt], []byte("/Length "))
			if maskLengthAt < 0 {
				t.Fatalf("PDF soft-mask object %d has no Length entry", maskObject)
			}
			var maskLength int
			if _, err := fmt.Sscanf(string(maskBody[maskLengthAt:]), "/Length %d", &maskLength); err != nil || maskLength != maskStreamEnd {
				t.Fatalf("PDF soft-mask object %d Length = %d; actual stream length = %d (parse error: %v)",
					maskObject, maskLength, maskStreamEnd, err)
			}
			maskCompressedReader := bytes.NewReader(maskBody[maskStreamStart : maskStreamStart+maskStreamEnd])
			maskReader, err := zlib.NewReader(maskCompressedReader)
			if err != nil {
				t.Fatalf("open PDF soft-mask object %d Flate stream: %v", maskObject, err)
			}
			maskSamples, maskReadErr := io.ReadAll(io.LimitReader(maskReader, int64(pixelCount)+1))
			maskCloseErr := maskReader.Close()
			if maskReadErr != nil {
				t.Fatalf("decode PDF soft-mask object %d Flate stream: %v", maskObject, maskReadErr)
			}
			if maskCloseErr != nil {
				t.Fatalf("close PDF soft-mask object %d Flate stream: %v", maskObject, maskCloseErr)
			}
			if maskCompressedReader.Len() != 0 || len(maskSamples) != pixelCount {
				t.Fatalf("PDF soft-mask object %d payload = %d decoded bytes with %d trailing compressed bytes; want %d samples",
					maskObject, len(maskSamples), maskCompressedReader.Len(), pixelCount)
			}
		}
		return imageObject
	}
	t.Fatalf("PDF page object %d has no image XObject invoked by its content stream", pageObject)
	return 0
}

func TestPDFObjectExtentsSortsPhysicalOffsetsAndRejectsInvalidTables(t *testing.T) {
	objects, err := pdfObjectExtents([]int{0, 90, 30, 60}, 100)
	if err != nil {
		t.Fatalf("pdfObjectExtents returned error: %v", err)
	}
	want := []pdfObjectExtent{
		{number: 2, offset: 30},
		{number: 3, offset: 60},
		{number: 1, offset: 90},
	}
	if len(objects) != len(want) {
		t.Fatalf("got %d extents, want %d", len(objects), len(want))
	}
	for index := range want {
		if objects[index] != want[index] {
			t.Fatalf("extent %d = %+v, want %+v", index, objects[index], want[index])
		}
	}

	tests := []struct {
		name    string
		offsets []int
		limit   int
	}{
		{name: "too few objects", offsets: []int{0, 10, 20}, limit: 100},
		{name: "zero offset", offsets: []int{0, 0, 20, 30}, limit: 100},
		{name: "negative offset", offsets: []int{0, -1, 20, 30}, limit: 100},
		{name: "offset at limit", offsets: []int{0, 10, 20, 100}, limit: 100},
		{name: "duplicate offsets", offsets: []int{0, 10, 10, 30}, limit: 100},
		{name: "nonpositive limit", offsets: []int{0, 10, 20, 30}, limit: 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, err := pdfObjectExtents(test.offsets, test.limit); err == nil {
				t.Fatalf("pdfObjectExtents(%v, %d) succeeded, want error", test.offsets, test.limit)
			}
		})
	}
}

func TestValidatePDFWrittenObjectsWithExtentsAcceptsOutOfOrderObjects(t *testing.T) {
	output := []byte("%PDF-1.7\n2 0 obj\n<<>>\nendobj\n1 0 obj\n<<>>\nendobj\n3 0 obj\n<<>>\nendobj\n")
	offsets := []int{
		0,
		bytes.Index(output, []byte("1 0 obj\n")),
		bytes.Index(output, []byte("2 0 obj\n")),
		bytes.Index(output, []byte("3 0 obj\n")),
	}
	objects, err := pdfObjectExtents(offsets, len(output))
	if err != nil {
		t.Fatalf("pdfObjectExtents returned error: %v", err)
	}
	if err := validatePDFWrittenObjectsWithExtents(output, offsets, objects); err != nil {
		t.Fatalf("validatePDFWrittenObjectsWithExtents rejected valid out-of-order objects: %v", err)
	}
	if err := validatePDFWrittenObjects(output, offsets); err != nil {
		t.Fatalf("validatePDFWrittenObjects wrapper rejected valid out-of-order objects: %v", err)
	}
}

func TestValidatePDFWrittenObjectsWithExtentsRejectsMalformedIndexes(t *testing.T) {
	output := []byte("%PDF-1.7\n2 0 obj\n<<>>\nendobj\n1 0 obj\n<<>>\nendobj\n3 0 obj\n<<>>\nendobj\n")
	offsets := []int{
		0,
		bytes.Index(output, []byte("1 0 obj\n")),
		bytes.Index(output, []byte("2 0 obj\n")),
		bytes.Index(output, []byte("3 0 obj\n")),
	}
	valid, err := pdfObjectExtents(offsets, len(output))
	if err != nil {
		t.Fatalf("pdfObjectExtents returned error: %v", err)
	}

	tests := []struct {
		name string
		edit func([]pdfObjectExtent) []pdfObjectExtent
	}{
		{name: "negative offset", edit: func(objects []pdfObjectExtent) []pdfObjectExtent {
			objects[0].offset = -1
			return objects
		}},
		{name: "zero offset", edit: func(objects []pdfObjectExtent) []pdfObjectExtent {
			objects[0].offset = 0
			return objects
		}},
		{name: "offset beyond output", edit: func(objects []pdfObjectExtent) []pdfObjectExtent {
			objects[0].offset = len(output)
			return objects
		}},
		{name: "unsorted extents", edit: func(objects []pdfObjectExtent) []pdfObjectExtent {
			objects[0], objects[1] = objects[1], objects[0]
			return objects
		}},
		{name: "offset does not match xref table", edit: func(objects []pdfObjectExtent) []pdfObjectExtent {
			objects[0].offset++
			return objects
		}},
		{name: "object number out of range", edit: func(objects []pdfObjectExtent) []pdfObjectExtent {
			objects[0].number = len(offsets)
			return objects
		}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			objects := append([]pdfObjectExtent(nil), valid...)
			objects = test.edit(objects)
			if err := validatePDFWrittenObjectsWithExtents(output, offsets, objects); err == nil {
				t.Fatal("validatePDFWrittenObjectsWithExtents succeeded with malformed extents, want error")
			}
		})
	}
}

func TestPDFObjectReferenceExtentsAllowZeroBasedFragments(t *testing.T) {
	objects, err := pdfObjectReferenceExtents([]int{0, 0, 40, 80}, 120)
	if err != nil {
		t.Fatalf("pdfObjectReferenceExtents rejected a zero-based object fragment: %v", err)
	}
	if len(objects) != 3 || objects[0] != (pdfObjectExtent{number: 1, offset: 0}) ||
		objects[1] != (pdfObjectExtent{number: 2, offset: 40}) ||
		objects[2] != (pdfObjectExtent{number: 3, offset: 80}) {
		t.Fatalf("unexpected zero-based reference extents: %+v", objects)
	}
	if _, err := pdfObjectExtents([]int{0, 0, 40, 80}, 120); err == nil {
		t.Fatal("pdfObjectExtents accepted a zero offset for a complete serialized PDF")
	}
}

// TestOrderedPDFPagesForSelectionPreservesOrderAndCanonicalSampleLifetime
// exercises sparse selected-page capture, caller-defined output order, and
// sample ownership after temporary cross-page indexes are released.
func TestOrderedPDFPagesForSelectionPreservesOrderAndCanonicalSampleLifetime(t *testing.T) {
	selection, err := parsePageSelection("4,2")
	if err != nil {
		t.Fatalf("parse page selection: %v", err)
	}

	pageTwoSamples := []byte{0x10, 0x20, 0x30, 0x40}
	pageFourSamples := append([]byte(nil), pageTwoSamples...)
	captured := map[int]pdfVectorPage{
		1: {
			content: []byte("page-two"),
			images: []pdfImageResource{{
				Width: 4, Height: 1, ColorSpace: graphics.ImageColorSpaceRGB,
				RGB: pageTwoSamples,
			}},
		},
		3: {
			content: []byte("page-four"),
			images: []pdfImageResource{{
				Width: 4, Height: 1, ColorSpace: graphics.ImageColorSpaceRGB,
				RGB: pageFourSamples,
			}},
		},
	}

	// Only selected source pages are captured; the unselected pages 1 and 3
	// have no records and therefore cannot contribute image resources.
	if len(captured) != 2 {
		t.Fatalf("captured page records = %d; want only two selected pages", len(captured))
	}
	set := newPDFPageImageSampleSet()
	for _, pageIndex := range []int{1, 3} {
		page := captured[pageIndex]
		if err := set.sharePageContext(nil, &page); err != nil {
			t.Fatalf("share selected page %d samples: %v", pageIndex+1, err)
		}
		captured[pageIndex] = page
	}
	if &captured[1].images[0].RGB[0] != &captured[3].images[0].RGB[0] {
		t.Fatal("equal selected-page image samples were not canonicalized")
	}

	pages, err := orderedPDFPagesForSelection(captured, selection, 4)
	if err != nil {
		t.Fatalf("order selected PDF pages: %v", err)
	}
	if len(pages) != 2 {
		t.Fatalf("ordered PDF pages = %d; want 2", len(pages))
	}
	if !bytes.Equal(pages[0].content, []byte("page-four")) ||
		!bytes.Equal(pages[1].content, []byte("page-two")) {
		t.Fatalf("selected page order = %q, %q; want page-four, page-two", pages[0].content, pages[1].content)
	}
	canonical := pages[0].images[0].RGB
	if len(canonical) != len(pageTwoSamples) ||
		&canonical[0] != &pageTwoSamples[0] ||
		&pages[1].images[0].RGB[0] != &canonical[0] {
		t.Fatal("ordered pages do not retain the shared canonical sample buffer")
	}

	// The ordered page slice is the serialization owner after this point.
	set.release()
	set = nil
	captured = nil
	pageTwoSamples = nil
	pageFourSamples = nil
	if !bytes.Equal(pages[0].images[0].RGB, []byte{0x10, 0x20, 0x30, 0x40}) ||
		!bytes.Equal(pages[1].images[0].RGB, []byte{0x10, 0x20, 0x30, 0x40}) {
		t.Fatal("releasing collection indexes or capture records invalidated selected-page samples")
	}
	if &pages[0].images[0].RGB[0] != &pages[1].images[0].RGB[0] {
		t.Fatal("selected pages lost canonical sample sharing after index release")
	}
}

func TestOrderedPDFPagesForSelectionRejectsMissingSparseCapture(t *testing.T) {
	selection, err := parsePageSelection("2,4")
	if err != nil {
		t.Fatalf("parse page selection: %v", err)
	}
	captured := map[int]pdfVectorPage{
		1: {content: []byte("page-two")},
	}
	pages, err := orderedPDFPagesForSelection(captured, selection, 4)
	if !errors.Is(err, ErrInvalidOptions) {
		t.Fatalf("ordering sparse selected pages error = %v; want ErrInvalidOptions", err)
	}
	if pages != nil {
		t.Fatalf("ordering incomplete selection returned %d pages; want nil", len(pages))
	}
}

// TestRenderPDFPageSelectionKeepsOnlySelectedImageXObjectsAndSoftMasks
// exercises the public interpreter-to-PDF path with image resources on three
// pages, selecting pages in reverse order. It verifies page-local XObject
// names resolve to emitted image objects and every selected image's soft mask
// remains reachable, while the unselected page's unique image is omitted.
func TestRenderPDFPageSelectionKeepsOnlySelectedImageXObjectsAndSoftMasks(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 3
%%BoundingBox: 0 0 4 4
%%EndComments
%%Page: red 1
1 0 0 setrgbcolor
2 2 true [1 0 0 -1 0 2] <8040> imagemask
showpage
%%Page: green 2
0 1 0 setrgbcolor
2 2 true [1 0 0 -1 0 2] <8040> imagemask
showpage
%%Page: blue 3
0 0 1 setrgbcolor
2 2 true [1 0 0 -1 0 2] <8040> imagemask
showpage
%%EOF
`)
	var output bytes.Buffer
	info, err := RenderPDFPageSelection(source, &output, Options{}, "3,1")
	if err != nil {
		t.Fatalf("RenderPDFPageSelection(3,1): %v", err)
	}
	if info.Pages != 2 {
		t.Fatalf("selected PDF pages = %d; want 2", info.Pages)
	}
	pdf := output.Bytes()

	objectBody := func(number int) []byte {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF object %d has no endobj marker", number)
		}
		return pdf[start : start+end]
	}
	pageImageAndMask := func(pageObject, contentObject int) (int, int) {
		t.Helper()
		page := string(objectBody(pageObject))
		const marker = "/XObject << /Im1 "
		resourceAt := strings.Index(page, marker)
		if resourceAt < 0 {
			t.Fatalf("selected page object %d has no page-local Im1 XObject: %s", pageObject, page)
		}
		var imageObject int
		if _, err := fmt.Sscanf(page[resourceAt:], "/XObject << /Im1 %d 0 R", &imageObject); err != nil {
			t.Fatalf("parse page %d image reference: %v", pageObject, err)
		}
		content := pdfPageContentForSelectionTest(t, pdf, contentObject)
		if !bytes.Contains(content, []byte("/Im1 Do")) {
			t.Fatalf("selected page %d content does not invoke its local Im1 resource: %s", pageObject, content)
		}
		image := string(objectBody(imageObject))
		if !strings.Contains(image, "/Type /XObject") || !strings.Contains(image, "/Subtype /Image") {
			t.Fatalf("page %d Im1 reference %d is not an image XObject: %s", pageObject, imageObject, image)
		}
		maskAt := strings.Index(image, "/SMask ")
		if maskAt < 0 {
			t.Fatalf("page %d image object %d has no soft-mask reference: %s", pageObject, imageObject, image)
		}
		var maskObject int
		if _, err := fmt.Sscanf(image[maskAt:], "/SMask %d 0 R", &maskObject); err != nil {
			t.Fatalf("parse page %d soft-mask reference: %v", pageObject, err)
		}
		mask := string(objectBody(maskObject))
		if !strings.Contains(mask, "/Subtype /Image") || !strings.Contains(mask, "/ColorSpace /DeviceGray") {
			t.Fatalf("page %d soft-mask object %d is not a DeviceGray image: %s", pageObject, maskObject, mask)
		}
		return imageObject, maskObject
	}

	// The serialized order follows the caller's 3,1 selection, not source
	// page order. Distinct RGB payloads require distinct image objects; masks
	// may be shared when their sample payloads are identical.
	firstImage, firstMask := pageImageAndMask(3, 4)
	secondImage, secondMask := pageImageAndMask(5, 6)
	if firstImage == secondImage {
		t.Fatalf("different selected page images unexpectedly share object %d", firstImage)
	}
	if firstMask <= 0 || secondMask <= 0 {
		t.Fatalf("selected page soft-mask references are invalid: %d, %d", firstMask, secondMask)
	}

	rgbStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceRGB")
	if len(rgbStreams) != 2 {
		t.Fatalf("selected PDF RGB image streams = %d; want 2", len(rgbStreams))
	}
	wantRed := []byte{255, 0, 0, 0, 0, 0, 0, 0, 0, 255, 0, 0}
	wantBlue := []byte{0, 0, 255, 0, 0, 0, 0, 0, 0, 0, 0, 255}
	wantGreen := []byte{0, 255, 0, 0, 0, 0, 0, 0, 0, 0, 255, 0}
	foundRed, foundBlue := false, false
	for _, samples := range rgbStreams {
		foundRed = foundRed || bytes.Equal(samples, wantRed)
		foundBlue = foundBlue || bytes.Equal(samples, wantBlue)
		if bytes.Equal(samples, wantGreen) {
			t.Fatal("unselected green page image leaked into the PDF object graph")
		}
	}
	if !foundRed || !foundBlue {
		t.Fatalf("selected PDF RGB streams do not contain the red and blue page images: %v", rgbStreams)
	}
	maskStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceGray")
	if len(maskStreams) == 0 || len(maskStreams) > 2 {
		t.Fatalf("selected PDF soft-mask streams = %d; want one shared or two page-local masks", len(maskStreams))
	}
	for index, samples := range maskStreams {
		if !bytes.Equal(samples, []byte{255, 0, 0, 255}) {
			t.Fatalf("selected PDF soft-mask stream %d = %v; want [255 0 0 255]", index, samples)
		}
	}
}

// TestRenderPDFPageSelectionSharesRepeatedImageXObjectsAcrossPages verifies
// that equal image samples are serialized once even when multiple page-local
// resource names refer to them, and that unselected-page images stay absent.
func TestRenderPDFPageSelectionSharesRepeatedImageXObjectsAcrossPages(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 3
%%BoundingBox: 0 0 4 4
%%EndComments
%%Page: repeated 1
2 2 8 [2 0 0 -2 0 2] <20406080> image
2 2 8 [2 0 0 -2 0 2] <20406080> image
showpage
%%Page: omitted 2
2 2 8 [2 0 0 -2 0 2] <FFFFFFFF> image
showpage
%%Page: repeated 3
2 2 8 [2 0 0 -2 0 2] <20406080> image
showpage
%%EOF
`)
	var output bytes.Buffer
	info, err := RenderPDFPageSelection(source, &output, Options{}, "3,1")
	if err != nil {
		t.Fatalf("RenderPDFPageSelection(3,1): %v", err)
	}
	if info.Pages != 2 {
		t.Fatalf("selected PDF pages = %d; want 2", info.Pages)
	}
	pdf := output.Bytes()

	objectBody := func(number int) []byte {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF object %d has no endobj marker", number)
		}
		return pdf[start : start+end]
	}
	resourceObject := func(pageObject int, name string) int {
		t.Helper()
		page := string(objectBody(pageObject))
		marker := "/XObject <<"
		start := strings.Index(page, marker)
		if start < 0 {
			t.Fatalf("page %d has no XObject resources: %s", pageObject, page)
		}
		entry := fmt.Sprintf("/%s ", name)
		at := strings.Index(page[start:], entry)
		if at < 0 {
			t.Fatalf("page %d has no %s resource: %s", pageObject, entry, page)
		}
		var object int
		if _, err := fmt.Sscanf(page[start+at:], "/"+name+" %d 0 R", &object); err != nil {
			t.Fatalf("parse page %d %s reference: %v", pageObject, name, err)
		}
		return object
	}
	assertInvokes := func(contentObject int, names ...string) {
		t.Helper()
		content := pdfPageContentForSelectionTest(t, pdf, contentObject)
		for _, name := range names {
			if !bytes.Contains(content, []byte("/"+name+" Do")) {
				t.Fatalf("content object %d does not invoke /%s: %s", contentObject, name, content)
			}
		}
	}

	// Selection order is 3,1: output page objects are 3 and 5, with content
	// objects 4 and 6. Page 1 contains two aliases of the same image payload.
	pageThreeImage := resourceObject(3, "Im1")
	pageOneImageA := resourceObject(5, "Im1")
	pageOneImageB := resourceObject(5, "Im2")
	if pageThreeImage != pageOneImageA || pageThreeImage != pageOneImageB {
		t.Fatalf("equal image aliases were not shared: page3=%d page1/Im1=%d page1/Im2=%d",
			pageThreeImage, pageOneImageA, pageOneImageB)
	}
	assertInvokes(4, "Im1")
	assertInvokes(6, "Im1", "Im2")

	image := string(objectBody(pageThreeImage))
	if !strings.Contains(image, "/Subtype /Image") || !strings.Contains(image, "/ColorSpace /DeviceGray") {
		t.Fatalf("shared object %d is not the expected grayscale image: %s", pageThreeImage, image)
	}
	streams := decodePDFFlateImageStreams(t, pdf, "/DeviceGray")
	if len(streams) != 1 {
		t.Fatalf("selected PDF grayscale image streams = %d; want one shared XObject", len(streams))
	}
	if !bytes.Equal(streams[0], []byte{0x20, 0x40, 0x60, 0x80}) {
		t.Fatalf("shared image samples = %v; want [32 64 96 128]", streams[0])
	}
}

// TestPDFPageImageSampleSetSharesRGBIndependentlyFromAlpha verifies that PDF
// image collection canonicalizes color and alpha planes independently. Equal
// RGB samples must be reusable even when page-local transparency differs.
func TestPDFPageImageSampleSetSharesRGBIndependentlyFromAlpha(t *testing.T) {
	first := pdfVectorPage{images: []pdfImageResource{{
		Width: 2, Height: 1, ColorSpace: graphics.ImageColorSpaceRGB,
		RGB:   []byte{0x10, 0x20, 0x30, 0x40, 0x50, 0x60},
		Alpha: []byte{0xFF, 0x00},
	}}}
	second := pdfVectorPage{images: []pdfImageResource{{
		Width: 2, Height: 1, ColorSpace: graphics.ImageColorSpaceRGB,
		RGB:   []byte{0x10, 0x20, 0x30, 0x40, 0x50, 0x60},
		Alpha: []byte{0x00, 0xFF},
	}}}

	set := newPDFPageImageSampleSet()
	defer set.release()
	if err := set.sharePageContext(nil, &first); err != nil {
		t.Fatalf("share first page samples: %v", err)
	}
	if err := set.sharePageContext(nil, &second); err != nil {
		t.Fatalf("share second page samples: %v", err)
	}
	firstImage, secondImage := first.images[0], second.images[0]
	if len(firstImage.RGB) == 0 || len(secondImage.RGB) == 0 ||
		&firstImage.RGB[0] != &secondImage.RGB[0] {
		t.Fatal("equal RGB planes were not canonicalized across pages")
	}
	if len(firstImage.Alpha) == 0 || len(secondImage.Alpha) == 0 {
		t.Fatal("expected both images to retain alpha planes")
	}
	if &firstImage.Alpha[0] == &secondImage.Alpha[0] {
		t.Fatal("different alpha planes were incorrectly canonicalized")
	}
	if !bytes.Equal(firstImage.Alpha, []byte{0xFF, 0x00}) ||
		!bytes.Equal(secondImage.Alpha, []byte{0x00, 0xFF}) {
		t.Fatalf("page-local alpha samples changed: first=%v second=%v", firstImage.Alpha, secondImage.Alpha)
	}
	if !firstImage.sampleDigestsValid || !secondImage.sampleDigestsValid {
		t.Fatal("shared page images did not retain valid sample digests")
	}
}

// TestPDFSerializerKeepsEqualRGBWithDifferentAlphaAsDistinctImages verifies
// that two pages with identical RGB samples but different alpha planes receive
// separate image XObjects and distinct soft masks. The decoded color payloads
// must remain byte-identical while each page keeps its own transparency.
func TestPDFSerializerKeepsEqualRGBWithDifferentAlphaAsDistinctImages(t *testing.T) {
	rgb := []byte{0x10, 0x20, 0x30, 0x40, 0x50, 0x60}
	pages := []pdfVectorPage{
		{
			content: []byte("/Im1 Do"),
			images: []pdfImageResource{{
				Name: "Im1", Width: 2, Height: 1,
				ColorSpace: graphics.ImageColorSpaceRGB,
				RGB:        append([]byte(nil), rgb...),
				Alpha:      []byte{0xFF, 0x00},
			}},
			width: 2, height: 1,
		},
		{
			content: []byte("/Im1 Do"),
			images: []pdfImageResource{{
				Name: "Im1", Width: 2, Height: 1,
				ColorSpace: graphics.ImageColorSpaceRGB,
				RGB:        append([]byte(nil), rgb...),
				Alpha:      []byte{0x00, 0xFF},
			}},
			width: 2, height: 1,
		},
	}

	pdf, err := buildVectorPagesPDFWithOutputLimitContext(nil, pages, 2, 1, 0)
	if err != nil {
		t.Fatalf("buildVectorPagesPDFWithOutputLimitContext: %v", err)
	}
	objectBody := func(number int) []byte {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF object %d has no endobj marker", number)
		}
		return pdf[start : start+end]
	}
	imageAndMask := func(pageObject int) (int, int) {
		t.Helper()
		page := string(objectBody(pageObject))
		const marker = "/XObject << /Im1 "
		at := strings.Index(page, marker)
		if at < 0 {
			t.Fatalf("page object %d has no Im1 resource: %s", pageObject, page)
		}
		var imageObject int
		if _, err := fmt.Sscanf(page[at:], "/XObject << /Im1 %d 0 R", &imageObject); err != nil {
			t.Fatalf("parse page %d image reference: %v", pageObject, err)
		}
		image := string(objectBody(imageObject))
		maskAt := strings.Index(image, "/SMask ")
		if maskAt < 0 {
			t.Fatalf("image object %d has no soft mask: %s", imageObject, image)
		}
		var maskObject int
		if _, err := fmt.Sscanf(image[maskAt:], "/SMask %d 0 R", &maskObject); err != nil {
			t.Fatalf("parse image object %d soft-mask reference: %v", imageObject, err)
		}
		return imageObject, maskObject
	}

	firstImage, firstMask := imageAndMask(3)
	secondImage, secondMask := imageAndMask(5)
	if firstImage == secondImage {
		t.Fatalf("images with different alpha planes unexpectedly share XObject %d", firstImage)
	}
	if firstMask == secondMask {
		t.Fatalf("different alpha planes unexpectedly share soft-mask object %d", firstMask)
	}
	for pageObject, contentObject := range map[int]int{3: 4, 5: 6} {
		content := pdfPageContentForSelectionTest(t, pdf, contentObject)
		if !bytes.Contains(content, []byte("/Im1 Do")) {
			t.Fatalf("page object %d content does not invoke Im1: %s", pageObject, content)
		}
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceRGB")
	if len(rgbStreams) != 2 {
		t.Fatalf("PDF RGB image streams = %d; want two distinct image XObjects", len(rgbStreams))
	}
	for index, samples := range rgbStreams {
		if !bytes.Equal(samples, rgb) {
			t.Fatalf("PDF RGB stream %d = %v; want %v", index, samples, rgb)
		}
	}
	maskStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceGray")
	if len(maskStreams) != 2 {
		t.Fatalf("PDF soft-mask streams = %d; want two distinct masks", len(maskStreams))
	}
	wantMasks := [][]byte{{0xFF, 0x00}, {0x00, 0xFF}}
	for _, want := range wantMasks {
		found := false
		for _, samples := range maskStreams {
			if bytes.Equal(samples, want) {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("PDF soft-mask streams %v do not contain expected samples %v", maskStreams, want)
		}
	}
}

// TestRenderPDFPageSelectionKeepsEqualRGBWithDifferentAlphaPlanes verifies
// that real PostScript imagemask execution reaches PDF serialization with
// identical RGB samples but page-local, distinct alpha planes. Black paint
// deliberately keeps the RGB plane byte-identical while the two masks differ.
func TestRenderPDFPageSelectionKeepsEqualRGBWithDifferentAlphaPlanes(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 2 2
%%Page: diagonal-a 1
0 0 0 setrgbcolor
2 2 true [1 0 0 -1 0 2] <8040> imagemask
showpage
%%Page: diagonal-b 2
0 0 0 setrgbcolor
2 2 true [1 0 0 -1 0 2] <4080> imagemask
showpage
%%EOF
`)
	var output bytes.Buffer
	info, err := RenderPDFPageSelection(source, &output, Options{}, "1,2")
	if err != nil {
		t.Fatalf("RenderPDFPageSelection(1,2): %v", err)
	}
	if info.Pages != 2 {
		t.Fatalf("selected PDF pages = %d; want 2", info.Pages)
	}
	pdf := output.Bytes()

	objectBody := func(number int) []byte {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF object %d has no endobj marker", number)
		}
		return pdf[start : start+end]
	}
	imageAndMask := func(pageObject int) (int, int) {
		t.Helper()
		page := string(objectBody(pageObject))
		const marker = "/XObject << /Im1 "
		at := strings.Index(page, marker)
		if at < 0 {
			t.Fatalf("page object %d has no Im1 resource: %s", pageObject, page)
		}
		var imageObject int
		if _, err := fmt.Sscanf(page[at:], "/XObject << /Im1 %d 0 R", &imageObject); err != nil {
			t.Fatalf("parse page %d image reference: %v", pageObject, err)
		}
		image := string(objectBody(imageObject))
		maskAt := strings.Index(image, "/SMask ")
		if maskAt < 0 {
			t.Fatalf("image object %d has no soft mask: %s", imageObject, image)
		}
		var maskObject int
		if _, err := fmt.Sscanf(image[maskAt:], "/SMask %d 0 R", &maskObject); err != nil {
			t.Fatalf("parse image object %d soft-mask reference: %v", imageObject, err)
		}
		contentObject := pageObject + 1
		content := pdfPageContentForSelectionTest(t, pdf, contentObject)
		if !bytes.Contains(content, []byte("/Im1 Do")) {
			t.Fatalf("page object %d content does not invoke Im1: %s", pageObject, content)
		}
		return imageObject, maskObject
	}

	firstImage, firstMask := imageAndMask(3)
	secondImage, secondMask := imageAndMask(5)
	if firstImage == secondImage {
		t.Fatalf("different alpha planes unexpectedly share image XObject %d", firstImage)
	}
	if firstMask == secondMask {
		t.Fatalf("different alpha planes unexpectedly share soft-mask object %d", firstMask)
	}

	rgbStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceRGB")
	if len(rgbStreams) != 2 {
		t.Fatalf("PDF RGB image streams = %d; want two image XObjects", len(rgbStreams))
	}
	for index, samples := range rgbStreams {
		if !bytes.Equal(samples, make([]byte, 12)) {
			t.Fatalf("PDF RGB stream %d = %v; want twelve zero bytes", index, samples)
		}
	}
	maskStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceGray")
	if len(maskStreams) != 2 {
		t.Fatalf("PDF soft-mask streams = %d; want two distinct masks", len(maskStreams))
	}
	wantMasks := [][]byte{{0xFF, 0x00, 0x00, 0xFF}, {0x00, 0xFF, 0xFF, 0x00}}
	for _, want := range wantMasks {
		found := false
		for _, samples := range maskStreams {
			if bytes.Equal(samples, want) {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("PDF soft-mask streams %v do not contain expected samples %v", maskStreams, want)
		}
	}
}

// TestRenderPDFPageSelectionSharesRepeatedTransparentImageXObjectsAcrossPages
// verifies that repeated equal RGB and alpha planes are canonicalized together
// through the public interpreter-to-PDF path, with the shared soft mask kept
// reachable from both selected page resources.
func TestRenderPDFPageSelectionSharesRepeatedTransparentImageXObjectsAcrossPages(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 2 2
%%Page: first 1
0 0 0 setrgbcolor
2 2 true [1 0 0 -1 0 2] <8040> imagemask
showpage
%%Page: second 2
0 0 0 setrgbcolor
2 2 true [1 0 0 -1 0 2] <8040> imagemask
showpage
%%EOF
`)
	var output bytes.Buffer
	info, err := RenderPDFPageSelection(source, &output, Options{}, "1,2")
	if err != nil {
		t.Fatalf("RenderPDFPageSelection(1,2): %v", err)
	}
	if info.Pages != 2 {
		t.Fatalf("selected PDF pages = %d; want 2", info.Pages)
	}
	pdf := output.Bytes()

	objectBody := func(number int) []byte {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF object %d has no endobj marker", number)
		}
		return pdf[start : start+end]
	}
	pageImageAndMask := func(pageObject, contentObject int) (int, int) {
		t.Helper()
		page := string(objectBody(pageObject))
		const marker = "/XObject << /Im1 "
		at := strings.Index(page, marker)
		if at < 0 {
			t.Fatalf("page object %d has no Im1 resource: %s", pageObject, page)
		}
		var imageObject int
		if _, err := fmt.Sscanf(page[at:], "/XObject << /Im1 %d 0 R", &imageObject); err != nil {
			t.Fatalf("parse page %d image reference: %v", pageObject, err)
		}
		content := pdfPageContentForSelectionTest(t, pdf, contentObject)
		if !bytes.Contains(content, []byte("/Im1 Do")) {
			t.Fatalf("page object %d content does not invoke Im1: %s", pageObject, content)
		}
		image := string(objectBody(imageObject))
		maskAt := strings.Index(image, "/SMask ")
		if maskAt < 0 {
			t.Fatalf("image object %d has no soft mask: %s", imageObject, image)
		}
		var maskObject int
		if _, err := fmt.Sscanf(image[maskAt:], "/SMask %d 0 R", &maskObject); err != nil {
			t.Fatalf("parse image object %d soft-mask reference: %v", imageObject, err)
		}
		return imageObject, maskObject
	}

	firstImage, firstMask := pageImageAndMask(3, 4)
	secondImage, secondMask := pageImageAndMask(5, 6)
	if firstImage != secondImage {
		t.Fatalf("equal transparent images were not shared: page1=%d page2=%d", firstImage, secondImage)
	}
	if firstMask != secondMask {
		t.Fatalf("equal transparent images did not retain a shared soft mask: page1=%d page2=%d", firstMask, secondMask)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceRGB")
	if len(rgbStreams) != 1 || !bytes.Equal(rgbStreams[0], make([]byte, 12)) {
		t.Fatalf("shared PDF RGB streams = %v; want one twelve-byte zero plane", rgbStreams)
	}
	maskStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceGray")
	if len(maskStreams) != 1 || !bytes.Equal(maskStreams[0], []byte{0xFF, 0x00, 0x00, 0xFF}) {
		t.Fatalf("shared PDF soft-mask streams = %v; want one [255 0 0 255] plane", maskStreams)
	}
}

// TestPDFSoftMasksPreservePartialAlphaAndRemainDimensionScoped verifies that
// non-binary alpha samples survive PDF serialization and that equal byte
// sequences with different image dimensions cannot alias one soft-mask XObject.
func TestPDFSoftMasksPreservePartialAlphaAndRemainDimensionScoped(t *testing.T) {
	pages := []pdfVectorPage{
		{
			content: []byte("/Wide Do\n"),
			images: []pdfImageResource{{
				Name: "Wide", Width: 2, Height: 1,
				RGB:        []byte{255, 0, 0, 0, 255, 0},
				Alpha:      []byte{0x40, 0x80},
				ColorSpace: graphics.ImageColorSpaceRGB,
			}},
		},
		{
			content: []byte("/Repeated Do\n"),
			images: []pdfImageResource{{
				Name: "Repeated", Width: 2, Height: 1,
				RGB:        []byte{0, 0, 255, 255, 255, 0},
				Alpha:      []byte{0x40, 0x80},
				ColorSpace: graphics.ImageColorSpaceRGB,
			}},
		},
		{
			content: []byte("/Tall Do\n"),
			images: []pdfImageResource{{
				Name: "Tall", Width: 1, Height: 2,
				RGB:        []byte{0, 0, 255, 255, 255, 0},
				Alpha:      []byte{0x40, 0x80},
				ColorSpace: graphics.ImageColorSpaceRGB,
			}},
		},
	}
	pdf, err := buildVectorPagesPDF(pages, 10, 10)
	if err != nil {
		t.Fatalf("buildVectorPagesPDF: %v", err)
	}
	objectBody := func(number int) []byte {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF object %d has no endobj marker", number)
		}
		return pdf[start : start+end]
	}
	softMaskReference := func(pageObject int, name string) (int, int) {
		t.Helper()
		page := string(objectBody(pageObject))
		resource := fmt.Sprintf("/%s ", name)
		at := strings.Index(page, resource)
		if at < 0 {
			t.Fatalf("page object %d has no %s resource: %s", pageObject, resource, page)
		}
		var imageObject int
		if _, err := fmt.Sscanf(page[at:], fmt.Sprintf("/%s %%d 0 R", name), &imageObject); err != nil {
			t.Fatalf("parse page %d image reference: %v", pageObject, err)
		}
		image := string(objectBody(imageObject))
		maskAt := strings.Index(image, "/SMask ")
		if maskAt < 0 {
			t.Fatalf("image object %d has no /SMask: %s", imageObject, image)
		}
		var maskObject int
		if _, err := fmt.Sscanf(image[maskAt:], "/SMask %d 0 R", &maskObject); err != nil {
			t.Fatalf("parse image object %d /SMask: %v", imageObject, err)
		}
		return imageObject, maskObject
	}
	wideImage, wideMask := softMaskReference(3, "Wide")
	repeatedImage, repeatedMask := softMaskReference(5, "Repeated")
	tallImage, tallMask := softMaskReference(7, "Tall")
	if wideImage == repeatedImage {
		t.Fatalf("different RGB samples unexpectedly share Image XObject %d", wideImage)
	}
	if wideMask != repeatedMask {
		t.Fatalf("equal partial-alpha planes with equal dimensions did not share soft-mask object: %d != %d", wideMask, repeatedMask)
	}
	if wideImage == tallImage {
		t.Fatalf("different image dimensions unexpectedly share Image XObject %d", wideImage)
	}
	if wideMask == tallMask {
		t.Fatalf("different image dimensions unexpectedly share soft-mask object %d", wideMask)
	}
	maskStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceGray")
	if len(maskStreams) != 2 {
		t.Fatalf("PDF soft-mask streams = %d; want two dimension-scoped streams", len(maskStreams))
	}
	for index, samples := range maskStreams {
		if !bytes.Equal(samples, []byte{0x40, 0x80}) {
			t.Fatalf("PDF soft-mask stream %d = %v; want partial-alpha samples [64 128]", index, samples)
		}
	}
}

func TestRenderPDFPageSelectionSharesSoftMasksAcrossDifferentPageImages(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 2 2
%%Page: red 1
1 0 0 setrgbcolor
2 2 true [1 0 0 -1 0 2] <8040> imagemask
showpage
%%Page: blue 2
0 0 1 setrgbcolor
2 2 true [1 0 0 -1 0 2] <8040> imagemask
showpage
%%EOF
`)
	var output bytes.Buffer
	info, err := RenderPDFPageSelection(source, &output, Options{}, "2,1")
	if err != nil {
		t.Fatalf("RenderPDFPageSelection(2,1): %v", err)
	}
	if info.Pages != 2 {
		t.Fatalf("selected PDF pages = %d; want 2", info.Pages)
	}
	pdf := output.Bytes()
	objectBody := func(number int) []byte {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF object %d has no endobj marker", number)
		}
		return pdf[start : start+end]
	}
	pageImageAndMask := func(pageObject, contentObject int) (int, int) {
		t.Helper()
		page := string(objectBody(pageObject))
		const marker = "/XObject << /Im1 "
		at := strings.Index(page, marker)
		if at < 0 {
			t.Fatalf("page object %d has no page-local Im1 resource: %s", pageObject, page)
		}
		var imageObject int
		if _, err := fmt.Sscanf(page[at:], "/XObject << /Im1 %d 0 R", &imageObject); err != nil {
			t.Fatalf("parse page %d Im1 reference: %v", pageObject, err)
		}
		content := pdfPageContentForSelectionTest(t, pdf, contentObject)
		if !bytes.Contains(content, []byte("/Im1 Do")) {
			t.Fatalf("page %d content does not invoke its local Im1 resource: %s", pageObject, content)
		}
		image := string(objectBody(imageObject))
		maskAt := strings.Index(image, "/SMask ")
		if maskAt < 0 {
			t.Fatalf("image object %d has no /SMask: %s", imageObject, image)
		}
		var maskObject int
		if _, err := fmt.Sscanf(image[maskAt:], "/SMask %d 0 R", &maskObject); err != nil {
			t.Fatalf("parse image object %d /SMask: %v", imageObject, err)
		}
		return imageObject, maskObject
	}
	firstImage, firstMask := pageImageAndMask(3, 4)
	secondImage, secondMask := pageImageAndMask(5, 6)
	if firstImage == secondImage {
		t.Fatalf("different page RGB samples unexpectedly share Image XObject %d", firstImage)
	}
	if firstMask != secondMask {
		t.Fatalf("equal alpha planes across different page images did not share Soft Mask: %d != %d", firstMask, secondMask)
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceRGB")
	if len(rgbStreams) != 2 {
		t.Fatalf("PDF RGB image streams = %d; want two distinct page images", len(rgbStreams))
	}
	seenRed, seenBlue := false, false
	for _, samples := range rgbStreams {
		if bytes.Equal(samples, []byte{255, 0, 0, 0, 0, 0, 0, 0, 0, 255, 0, 0}) {
			seenRed = true
		}
		if bytes.Equal(samples, []byte{0, 0, 255, 0, 0, 0, 0, 0, 0, 0, 0, 255}) {
			seenBlue = true
		}
	}
	if !seenRed || !seenBlue {
		t.Fatalf("PDF RGB streams did not preserve both selected page colors: red=%v blue=%v", seenRed, seenBlue)
	}
	maskStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceGray")
	if len(maskStreams) != 1 || !bytes.Equal(maskStreams[0], []byte{0xFF, 0x00, 0x00, 0xFF}) {
		t.Fatalf("shared PDF soft-mask streams = %v; want one [255 0 0 255] plane", maskStreams)
	}
}

// TestRenderPDFPageSelectionSharesRepeatedTransparentImageAcrossPagesAndOmitsUnselectedImage verifies that selected pages share one complete transparent
// image XObject (including its soft mask), preserve page-local resource aliases,
// and do not serialize a distinct image from an unselected page.
func TestRenderPDFPageSelectionSharesRepeatedTransparentImageAcrossPagesAndOmitsUnselectedImage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 3
%%BoundingBox: 0 0 2 2
%%EndComments
%%Page: repeated-red 1
1 0 0 setrgbcolor
2 2 true [1 0 0 -1 0 2] <8040> imagemask
2 2 true [1 0 0 -1 0 2] <8040> imagemask
showpage
%%Page: omitted-green 2
0 1 0 setrgbcolor
2 2 true [1 0 0 -1 0 2] <8040> imagemask
showpage
%%Page: repeated-red 3
1 0 0 setrgbcolor
2 2 true [1 0 0 -1 0 2] <8040> imagemask
showpage
%%EOF
`)
	var output bytes.Buffer
	info, err := RenderPDFPageSelection(source, &output, Options{}, "3,1")
	if err != nil {
		t.Fatalf("RenderPDFPageSelection(3,1): %v", err)
	}
	if info.Pages != 2 {
		t.Fatalf("selected PDF pages = %d; want 2", info.Pages)
	}
	pdf := output.Bytes()
	objectBody := func(number int) []byte {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("\\nendobj"))
		if end < 0 {
			t.Fatalf("PDF object %d has no endobj marker", number)
		}
		return pdf[start : start+end]
	}
	imageReference := func(pageObject int, name string) int {
		t.Helper()
		page := string(objectBody(pageObject))
		marker := "/XObject <<"
		start := strings.Index(page, marker)
		if start < 0 {
			t.Fatalf("page %d has no XObject resources: %s", pageObject, page)
		}
		entry := fmt.Sprintf("/%s ", name)
		at := strings.Index(page[start:], entry)
		if at < 0 {
			t.Fatalf("page %d has no %s resource: %s", pageObject, entry, page)
		}
		var object int
		if _, err := fmt.Sscanf(page[start+at:], "/"+name+" %d 0 R", &object); err != nil {
			t.Fatalf("parse page %d %s reference: %v", pageObject, name, err)
		}
		return object
	}
	assertInvokes := func(contentObject int, names ...string) {
		t.Helper()
		content := pdfPageContentForSelectionTest(t, pdf, contentObject)
		for _, name := range names {
			if !bytes.Contains(content, []byte("/"+name+" Do")) {
				t.Fatalf("content object %d does not invoke /%s: %s", contentObject, name, content)
			}
		}
	}

	// Selection order is 3,1. The selected page objects are 3 and 5;
	// their content streams are 4 and 6. Page 1 paints the same image twice.
	pageThreeImage := imageReference(3, "Im1")
	pageOneImageA := imageReference(5, "Im1")
	pageOneImageB := imageReference(5, "Im2")
	if pageThreeImage != pageOneImageA || pageThreeImage != pageOneImageB {
		t.Fatalf("transparent image aliases were not shared: page3=%d page1/Im1=%d page1/Im2=%d",
			pageThreeImage, pageOneImageA, pageOneImageB)
	}
	assertInvokes(4, "Im1")
	assertInvokes(6, "Im1", "Im2")

	image := string(objectBody(pageThreeImage))
	maskAt := strings.Index(image, "/SMask ")
	if maskAt < 0 {
		t.Fatalf("shared image object %d has no soft-mask reference: %s", pageThreeImage, image)
	}
	var maskObject int
	if _, err := fmt.Sscanf(image[maskAt:], "/SMask %d 0 R", &maskObject); err != nil {
		t.Fatalf("parse shared image soft-mask reference: %v", err)
	}
	mask := string(objectBody(maskObject))
	if !strings.Contains(mask, "/ColorSpace /DeviceGray") {
		t.Fatalf("shared soft-mask object %d is not DeviceGray: %s", maskObject, mask)
	}

	rgbStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceRGB")
	wantRed := []byte{255, 0, 0, 255, 0, 0, 255, 0, 0, 255, 0, 0}
	if len(rgbStreams) != 1 || !bytes.Equal(rgbStreams[0], wantRed) {
		t.Fatalf("selected PDF RGB streams = %v; want one shared red plane %v", rgbStreams, wantRed)
	}
	maskStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceGray")
	if len(maskStreams) != 1 || !bytes.Equal(maskStreams[0], []byte{0xFF, 0x00, 0x00, 0xFF}) {
		t.Fatalf("selected PDF soft-mask streams = %v; want one shared [255 0 0 255] plane", maskStreams)
	}
	wantGreen := []byte{0, 255, 0, 0, 255, 0, 0, 255, 0, 0, 255, 0}
	for _, samples := range rgbStreams {
		if bytes.Equal(samples, wantGreen) {
			t.Fatal("unselected green page image leaked into the PDF object graph")
		}
	}
}


// TestRenderPDFPageSelectionOmitsUnselectedDistinctSoftMask verifies that a
// different alpha plane belonging only to an unselected page is not serialized
// when the selected pages share one transparent image.
func TestRenderPDFPageSelectionOmitsUnselectedDistinctSoftMask(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 3
%%BoundingBox: 0 0 2 2
%%Page: selected-first 1
1 0 0 setrgbcolor
2 2 true [1 0 0 -1 0 2] <8040> imagemask
showpage
%%Page: omitted 2
1 0 0 setrgbcolor
2 2 true [1 0 0 -1 0 2] <4080> imagemask
showpage
%%Page: selected-last 3
0 1 0 setrgbcolor
2 2 true [1 0 0 -1 0 2] <8040> imagemask
showpage
%%EOF
`)
	var output bytes.Buffer
	info, err := RenderPDFPageSelection(source, &output, Options{}, "3,1")
	if err != nil {
		t.Fatalf("RenderPDFPageSelection(3,1): %v", err)
	}
	if info.Pages != 2 {
		t.Fatalf("selected PDF pages = %d; want 2", info.Pages)
	}
	pdf := output.Bytes()
	var readerOutput bytes.Buffer
	readerInfo, err := RenderPDFPageSelectionReader(bytes.NewReader(source), &readerOutput, Options{}, "3,1")
	if err != nil {
		t.Fatalf("RenderPDFPageSelectionReader(3,1): %v", err)
	}
	if readerInfo.Pages != info.Pages {
		t.Fatalf("Reader-selected PDF pages = %d; byte-slice selected pages = %d", readerInfo.Pages, info.Pages)
	}
	if !bytes.Equal(readerOutput.Bytes(), pdf) {
		t.Fatal("Reader-based PDF page selection differs from byte-slice output")
	}
	if count := bytes.Count(pdf, []byte("/Subtype /Image")); count != 3 {
		t.Fatalf("selected PDF Image XObjects = %d; want two distinct RGB images and one shared soft mask", count)
	}
	if count := bytes.Count(pdf, []byte("/ColorSpace /DeviceGray")); count != 1 {
		t.Fatalf("selected PDF grayscale image objects = %d; want exactly one shared soft mask", count)
	}
	if count := bytes.Count(pdf, []byte("/SMask ")); count != 2 {
		t.Fatalf("selected PDF soft-mask references = %d; want both distinct RGB images to reference one shared soft mask", count)
	}
	maskReferences := bytes.Split(pdf, []byte("/SMask "))
	var sharedMaskObject int
	for index := 1; index < len(maskReferences); index++ {
		var object int
		if _, err := fmt.Sscanf(string(maskReferences[index]), "%d 0 R", &object); err != nil || object <= 0 {
			t.Fatalf("parse soft-mask reference %d: object=%d err=%v", index, object, err)
		}
		if index == 1 {
			sharedMaskObject = object
		} else if object != sharedMaskObject {
			t.Fatalf("selected RGB images reference different soft masks: %d and %d", sharedMaskObject, object)
		}
	}
	rgbStreams := decodePDFFlateImageStreams(t, pdf, "/DeviceRGB")
	wantRGB := [][]byte{
		{255, 0, 0, 0, 0, 0, 0, 0, 0, 255, 0, 0},
		{0, 255, 0, 0, 0, 0, 0, 0, 0, 0, 255, 0},
	}
	if len(rgbStreams) != len(wantRGB) {
		t.Fatalf("selected PDF RGB image streams = %d; want %d distinct selected color planes", len(rgbStreams), len(wantRGB))
	}
	for _, want := range wantRGB {
		found := false
		for _, samples := range rgbStreams {
			if bytes.Equal(samples, want) {
				found = true
				break
			}
		}
		if !found {
			t.Fatalf("selected PDF RGB streams %v do not contain expected color plane %v", rgbStreams, want)
		}
	}

	maskAt := bytes.Index(pdf, []byte("/SMask "))
	if maskAt < 0 {
		t.Fatal("selected PDF image has no soft-mask reference")
	}
	var maskObject int
	if _, err := fmt.Sscanf(string(pdf[maskAt:]), "/SMask %d 0 R", &maskObject); err != nil || maskObject <= 0 {
		t.Fatalf("parse selected soft-mask reference: object=%d err=%v", maskObject, err)
	}
	header := []byte(fmt.Sprintf("%d 0 obj\n", maskObject))
	objectAt := bytes.Index(pdf, header)
	if objectAt < 0 {
		t.Fatalf("selected soft-mask object %d is missing", maskObject)
	}
	bodyStart := objectAt + len(header)
	bodyEnd := bytes.Index(pdf[bodyStart:], []byte("\nendobj"))
	if bodyEnd < 0 {
		t.Fatalf("selected soft-mask object %d has no endobj marker", maskObject)
	}
	maskBody := pdf[bodyStart : bodyStart+bodyEnd]
	streamAt := bytes.Index(maskBody, []byte("\nstream\n"))
	if streamAt < 0 {
		t.Fatalf("selected soft-mask object %d has no stream", maskObject)
	}
	streamStart := streamAt + len("\nstream\n")
	streamEnd := bytes.Index(maskBody[streamStart:], []byte("\nendstream"))
	if streamEnd <= 0 {
		t.Fatalf("selected soft-mask object %d has an empty or unterminated stream", maskObject)
	}
	lengthAt := bytes.Index(maskBody[:streamAt], []byte("/Length "))
	if lengthAt < 0 {
		t.Fatalf("selected soft-mask object %d has no Length entry", maskObject)
	}
	var declaredLength int
	if _, err := fmt.Sscanf(string(maskBody[lengthAt:]), "/Length %d", &declaredLength); err != nil || declaredLength != streamEnd {
		t.Fatalf("selected soft-mask object %d Length = %d; actual stream length = %d (parse error: %v)",
			maskObject, declaredLength, streamEnd, err)
	}
	compressedReader := bytes.NewReader(maskBody[streamStart : streamStart+streamEnd])
	reader, err := zlib.NewReader(compressedReader)
	if err != nil {
		t.Fatalf("open selected soft-mask stream: %v", err)
	}
	samples, readErr := io.ReadAll(reader)
	closeErr := reader.Close()
	if readErr != nil {
		t.Fatalf("decode selected soft-mask stream: %v", readErr)
	}
	if closeErr != nil {
		t.Fatalf("close selected soft-mask stream: %v", closeErr)
	}
	if compressedReader.Len() != 0 {
		t.Fatalf("selected soft-mask stream has %d trailing compressed bytes", compressedReader.Len())
	}
	if !bytes.Equal(samples, []byte{0xFF, 0x00, 0x00, 0xFF}) {
		t.Fatalf("selected soft-mask samples = %v; want [255 0 0 255] (the selected pages' alpha plane)", samples)
	}
}


// pdfImageSamplesForSelectionTest returns the decoded 8-bit sample plane for
// one generated DeviceRGB or DeviceGray image XObject. The caller can then
// assert that a structurally valid PDF image contains real pixel variation.
func pdfImageSamplesForSelectionTest(t *testing.T, output []byte, objectNumber int) ([]byte, int) {
	t.Helper()
	if objectNumber <= 0 {
		t.Fatalf("invalid PDF image object number %d", objectNumber)
	}
	header := []byte(fmt.Sprintf("%d 0 obj\n", objectNumber))
	objectStart := bytes.Index(output, header)
	if objectStart < 0 {
		t.Fatalf("PDF image object %d not found", objectNumber)
	}
	bodyStart := objectStart + len(header)
	bodyEnd := bytes.Index(output[bodyStart:], []byte("\nendobj"))
	if bodyEnd < 0 {
		t.Fatalf("PDF image object %d has no endobj marker", objectNumber)
	}
	body := output[bodyStart : bodyStart+bodyEnd]
	readDimension := func(name string) int {
		t.Helper()
		at := bytes.Index(body, []byte("/"+name+" "))
		if at < 0 {
			t.Fatalf("PDF image object %d has no %s entry", objectNumber, name)
		}
		var value int
		if _, err := fmt.Sscanf(string(body[at:]), "/"+name+" %d", &value); err != nil || value <= 0 {
			t.Fatalf("parse PDF image object %d %s: value=%d err=%v", objectNumber, name, value, err)
		}
		return value
	}
	width, height := readDimension("Width"), readDimension("Height")
	channels := 0
	switch {
	case bytes.Contains(body, []byte("/ColorSpace /DeviceRGB")):
		channels = 3
	case bytes.Contains(body, []byte("/ColorSpace /DeviceGray")):
		channels = 1
	default:
		t.Fatalf("PDF image object %d has unsupported color space", objectNumber)
	}
	maxInt := int(^uint(0) >> 1)
	if width > maxInt/height || width*height > maxInt/channels {
		t.Fatalf("PDF image object %d sample dimensions overflow: %d x %d x %d", objectNumber, width, height, channels)
	}
	expected := width * height * channels
	if expected >= maxInt {
		t.Fatalf("PDF image object %d sample count is too large to validate safely: %d", objectNumber, expected)
	}
	streamMarker := []byte("\nstream\n")
	streamAt := bytes.Index(body, streamMarker)
	if streamAt < 0 {
		t.Fatalf("PDF image object %d has no stream", objectNumber)
	}
	lengthAt := bytes.Index(body[:streamAt], []byte("/Length "))
	if lengthAt < 0 {
		t.Fatalf("PDF image object %d has no Length entry", objectNumber)
	}
	var streamLength int
	if _, err := fmt.Sscanf(string(body[lengthAt:]), "/Length %d", &streamLength); err != nil ||
		streamLength <= 0 || streamLength > len(body)-streamAt-len(streamMarker) {
		t.Fatalf("parse PDF image object %d stream length: value=%d err=%v", objectNumber, streamLength, err)
	}
	streamStart := streamAt + len(streamMarker)
	compressed := body[streamStart : streamStart+streamLength]
	compressedReader := bytes.NewReader(compressed)
	reader, err := zlib.NewReader(compressedReader)
	if err != nil {
		t.Fatalf("open PDF image object %d Flate stream: %v", objectNumber, err)
	}
	samples, readErr := io.ReadAll(io.LimitReader(reader, int64(expected)+1))
	closeErr := reader.Close()
	if readErr != nil {
		t.Fatalf("decode PDF image object %d Flate stream: %v", objectNumber, readErr)
	}
	if closeErr != nil {
		t.Fatalf("close PDF image object %d Flate stream: %v", objectNumber, closeErr)
	}
	if compressedReader.Len() != 0 {
		t.Fatalf("PDF image object %d stream has %d trailing compressed bytes", objectNumber, compressedReader.Len())
	}
	if len(samples) != expected {
		t.Fatalf("PDF image object %d decoded %d samples; want %d (%d x %d x %d)", objectNumber, len(samples), expected, width, height, channels)
	}
	return samples, channels
}


func TestPDFPageImageObjectValidatesSoftMaskStream(t *testing.T) {
	compressSamples := func(samples []byte) []byte {
		t.Helper()
		var compressed bytes.Buffer
		writer := zlib.NewWriter(&compressed)
		if _, err := writer.Write(samples); err != nil {
			t.Fatalf("compress test image samples: %v", err)
		}
		if err := writer.Close(); err != nil {
			t.Fatalf("finish compressed test image samples: %v", err)
		}
		return compressed.Bytes()
	}

	// Use a multi-pixel image and alpha plane so the helper must validate
	// every grayscale mask sample, not merely accept a one-byte stream.
	rgb := compressSamples([]byte{
		0x12, 0x34, 0x56, 0x23, 0x45, 0x67,
		0x34, 0x56, 0x78, 0x45, 0x67, 0x89,
	})
	mask := compressSamples([]byte{0x00, 0x40, 0x80, 0xff})
	var pdf bytes.Buffer
	if _, err := fmt.Fprint(&pdf, "1 0 obj\n<< /Type /Page /Resources << /XObject << /Im0 3 0 R >> >> >>\nendobj\n"); err != nil {
		t.Fatalf("write test page object: %v", err)
	}
	content := []byte("/Im0 Do")
	if _, err := fmt.Fprintf(&pdf, "2 0 obj\n<< /Length %d >>\nstream\n", len(content)); err != nil {
		t.Fatalf("write test page content header: %v", err)
	}
	if _, err := pdf.Write(content); err != nil {
		t.Fatalf("write test page content: %v", err)
	}
	if _, err := fmt.Fprint(&pdf, "\nendstream\nendobj\n"); err != nil {
		t.Fatalf("finish test page content: %v", err)
	}
	if _, err := fmt.Fprintf(&pdf, "3 0 obj\n<< /Type /XObject /Subtype /Image /Width 2 /Height 2 /Length %d /BitsPerComponent 8 /ColorSpace /DeviceRGB /Filter /FlateDecode /SMask 4 0 R >>\nstream\n", len(rgb)); err != nil {
		t.Fatalf("write test RGB image header: %v", err)
	}
	if _, err := pdf.Write(rgb); err != nil {
		t.Fatalf("write test RGB image stream: %v", err)
	}
	if _, err := fmt.Fprint(&pdf, "\nendstream\nendobj\n"); err != nil {
		t.Fatalf("finish test RGB image: %v", err)
	}
	if _, err := fmt.Fprintf(&pdf, "4 0 obj\n<< /Type /XObject /Subtype /Image /Width 2 /Height 2 /Length %d /BitsPerComponent 8 /ColorSpace /DeviceGray /Filter /FlateDecode >>\nstream\n", len(mask)); err != nil {
		t.Fatalf("write test soft-mask header: %v", err)
	}
	if _, err := pdf.Write(mask); err != nil {
		t.Fatalf("write test soft-mask stream: %v", err)
	}
	if _, err := fmt.Fprint(&pdf, "\nendstream\nendobj\n"); err != nil {
		t.Fatalf("finish test soft mask: %v", err)
	}

	if got := pdfPageImageObjectForSelectionTest(t, pdf.Bytes(), content); got != 3 {
		t.Fatalf("page image object = %d; want 3", got)
	}
	maskSamples, maskChannels := pdfImageSamplesForSelectionTest(t, pdf.Bytes(), 4)
	if maskChannels != 1 {
		t.Fatalf("soft-mask sample channels = %d; want 1 grayscale channel", maskChannels)
	}
	if want := []byte{0x00, 0x40, 0x80, 0xff}; !bytes.Equal(maskSamples, want) {
		t.Fatalf("decoded soft-mask samples = %v; want %v", maskSamples, want)
	}
}
