package render

import (
	"bytes"
	"compress/zlib"
	"context"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"fmt"
	"hash"
	"image"
	"image/color"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/jilieryuyi/go-PostScript/document"
	"github.com/jilieryuyi/go-PostScript/graphics"
	"github.com/jilieryuyi/go-PostScript/raster"
)


// countPDFDictionaryKeys counts occurrences of a direct dictionary key. The
// input may be a complete <<...>> dictionary or its extracted inner contents.
func countPDFDictionaryKeys(body []byte, key string) int {
	count := 0
	_, valid := scanPDFTopLevelDictionaryKeys(body, key, func(_, _ int) { count++ })
	if !valid {
		return 0
	}
	return count
}

// findUniquePDFDictionaryValueStart returns the value offset only when a key
// occurs exactly once at the top level of the supplied dictionary.
func findUniquePDFDictionaryValueStart(body []byte, key string) (int, bool) {
	count, start := 0, 0
	_, valid := scanPDFTopLevelDictionaryKeys(body, key, func(_, valueStart int) {
		count++
		start = valueStart
	})
	return start, valid && count == 1 && start < len(body)
}

// scanPDFTopLevelDictionaryKeys skips comments, strings, hex strings, arrays,
// and nested dictionaries while identifying key/value pairs at dictionary
// depth one. It intentionally accepts extracted dictionary bodies as input.
func scanPDFTopLevelDictionaryKeys(body []byte, wanted string, visit func(keyStart, valueStart int)) (int, bool) {
	index := 0
	for index < len(body) && isPDFTriviaByte(body[index]) { index++ }
	depth := 1
	explicitOuterDictionary := index+1 < len(body) && body[index] == '<' && body[index+1] == '<'
	if explicitOuterDictionary {
		depth = 0
	}
	arrayDepth := 0
	// Keep the array depth at which each dictionary was opened. A nested
	// dictionary cannot close while an array opened inside it is still open.
	// The initial frame also represents extracted dictionary bodies without
	// explicit outer << >> delimiters.
	dictionaryArrayDepth := []int{0}
	expectingKey := true
	count := 0
	for index < len(body) {
		value := body[index]
		switch value {
		case 0, '\t', '\n', '\f', '\r', ' ':
			index++
		case '%':
			for index < len(body) && body[index] != '\n' && body[index] != '\r' { index++ }
		case '(':
			nesting := 1
			index++
			for index < len(body) && nesting > 0 {
				switch body[index] {
				case '\\':
					index++
					if index < len(body) && body[index] == '\r' && index+1 < len(body) && body[index+1] == '\n' { index++ }
				case '(':
					nesting++
				case ')':
					nesting--
				}
				index++
			}
			if nesting != 0 { return count, false }
			if depth == 1 && arrayDepth == 0 && !expectingKey { expectingKey = true }
		case '<':
			if index+1 < len(body) && body[index+1] == '<' {
				depth++
				dictionaryArrayDepth = append(dictionaryArrayDepth, arrayDepth)
				index += 2
			} else {
				index++
				for index < len(body) && body[index] != '>' {
					value := body[index]
					if !isPDFTriviaByte(value) && !(value >= '0' && value <= '9') &&
						!(value >= 'a' && value <= 'f') && !(value >= 'A' && value <= 'F') {
						return count, false
					}
					index++
				}
				if index >= len(body) { return count, false }
				index++
				if depth == 1 && arrayDepth == 0 && !expectingKey { expectingKey = true }
			}
		case '>':
			if index+1 < len(body) && body[index+1] == '>' {
				if depth == 0 || len(dictionaryArrayDepth) == 0 ||
					arrayDepth != dictionaryArrayDepth[len(dictionaryArrayDepth)-1] {
					return count, false
				}
				depth--
				if len(dictionaryArrayDepth) > 1 {
					dictionaryArrayDepth = dictionaryArrayDepth[:len(dictionaryArrayDepth)-1]
				}
				index += 2
				if depth == 0 { return count, true }
				if depth == 1 && arrayDepth == 0 && !expectingKey { expectingKey = true }
			} else { return count, false }
		case '[':
			arrayDepth++
			index++
		case ']':
			if arrayDepth == 0 { return count, false }
			arrayDepth--
			index++
			if depth == 1 && arrayDepth == 0 && !expectingKey { expectingKey = true }
		case '/':
			keyStart := index
			index++
			for index < len(body) && !isPDFTokenDelimiter(body[index]) { index++ }
			if depth == 1 && arrayDepth == 0 {
				if expectingKey {
					nameBytes, valid := decodePDFName(body[keyStart+1:index])
					valueStart, _ := skipPDFTriviaContext(nil, body, index, len(body))
					if valid && string(nameBytes) == wanted {
						count++
						visit(keyStart, valueStart)
					}
					expectingKey = false
				} else {
					expectingKey = true
				}
			}
		case ')':
			return count, false
		default:
			if depth == 1 && arrayDepth == 0 && !expectingKey {
				for index < len(body) && !isPDFTokenDelimiter(body[index]) { index++ }
				expectingKey = true
			} else { index++ }
		}
	}
	if explicitOuterDictionary {
		return count, false
	}
	return count, depth == 1 && arrayDepth == 0 && len(dictionaryArrayDepth) == 1
}

func isPDFTriviaByte(value byte) bool {
	return value == 0 || value == '\t' || value == '\n' || value == '\f' || value == '\r' || value == ' '
}

// pdfDictionaryEntryMatches compares a sequence of direct PDF tokens against
// the unique top-level value for key.
func pdfDictionaryEntryMatches(body []byte, key string, expected []string) bool {
	position, found := findUniquePDFDictionaryValueStart(body, key)
	if !found { return false }
	for _, want := range expected {
		position, _ = skipPDFTriviaContext(nil, body, position, len(body))
		if position >= len(body) { return false }
		start := position
		if body[position] == '/' {
			position++
			for position < len(body) && !isPDFTokenDelimiter(body[position]) { position++ }
			decoded, valid := decodePDFName(body[start+1:position])
			if !valid || "/"+string(decoded) != want { return false }
		} else {
			for position < len(body) && !isPDFTokenDelimiter(body[position]) { position++ }
			if string(body[start:position]) != want { return false }
		}
	}
	return true
}


// orderedPDFPagesForSelection assembles captured pages in the exact order
// written by the caller's one-based page selector. Interpreter delivery is
// always sequential, so map iteration or capture order must never define output.
func orderedPDFPagesForSelection(captured map[int]pdfVectorPage, selection pageSelection, total int) ([]pdfVectorPage, error) {
	if total < 0 {
		return nil, ErrInvalidOptions
	}
	// Only captured pages can be emitted: selected-page rendering deliberately
	// avoids retaining unselected page records, so size the result to that sparse set.
	pages := make([]pdfVectorPage, 0, len(captured))
	appendPage := func(pageNumber int) error {
		if pageNumber < 1 || pageNumber > total {
			return ErrInvalidOptions
		}
		page, exists := captured[pageNumber-1]
		if !exists {
			return fmt.Errorf("render: selected PDF page %d was not captured: %w", pageNumber, ErrInvalidOptions)
		}
		pages = append(pages, page)
		return nil
	}
	if selection.all {
		for pageNumber := 1; ; pageNumber++ {
			if err := appendPage(pageNumber); err != nil {
				return nil, err
			}
			if pageNumber == total {
				break
			}
		}
		return pages, nil
	}
	for _, selectedRange := range selection.ranges {
		for pageNumber := selectedRange.first; ; pageNumber++ {
			if err := appendPage(pageNumber); err != nil {
				return nil, err
			}
			if pageNumber == selectedRange.last {
				break
			}
		}
	}
	return pages, nil
}

type pdfContextWriter struct {
	ctx context.Context
	writer io.Writer
}

const pdfContextWriteChunkSize = 32 * 1024

func (writer pdfContextWriter) Write(data []byte) (int, error) {
	written := 0
	for len(data) > 0 {
		if writer.ctx != nil {
			if err := writer.ctx.Err(); err != nil {
				return written, err
			}
		}
		chunk := data
		if len(chunk) > pdfContextWriteChunkSize {
			chunk = chunk[:pdfContextWriteChunkSize]
		}
		n, err := writer.writer.Write(chunk)
		if n < 0 || n > len(chunk) {
			return written, fmt.Errorf("%w: PDF writer returned invalid write count %d for %d bytes", io.ErrShortWrite, n, len(chunk))
		}
		written += n
		data = data[n:]
		if err != nil {
			return written, err
		}
		if n != len(chunk) {
			return written, io.ErrShortWrite
		}
	}
	return written, nil
}

// RenderPDF renders every page of a PostScript document as a vector PDF.
func RenderPDF(data []byte, writer io.Writer, options Options) (document.Info, error) {
	return RenderPDFPageSelection(data, writer, options, "")
}

// RenderPDFPageSelection renders selected one-based pages as a vector PDF.
// The selection syntax is a comma-separated list of page numbers and inclusive
// ranges (for example, "1,3-5"). An empty selection renders every page.
func RenderPDFPageSelection(data []byte, writer io.Writer, options Options, selection string) (document.Info, error) {
	if writer == nil {
		return document.Info{}, fmt.Errorf("render: nil PDF writer")
	}
	parsedSelection, err := parsePageSelection(selection)
	if err != nil { return document.Info{}, err }
	if err := validateRenderOptions(options); err != nil { return document.Info{}, err }
	metadata, err := document.Parse(data)
	if err != nil { return document.Info{}, err }
	documentBounds, ok := metadata.PageBounds()
	if !ok || !finite(documentBounds.LLX, documentBounds.LLY, documentBounds.URX, documentBounds.URY) ||
		documentBounds.Width() <= 0 || documentBounds.Height() <= 0 {
		return metadata, ErrMissingPageBounds
	}
	// Keep the full-document device grid and CTM for selected pages. Only
	// allocate the selected absolute device window when the full union exceeds
	// the pixel budget; page-local PDF matrices then remain byte-identical.
	surfaceBounds := expandedPageBounds(metadata, documentBounds)
	selectedBounds := expandedPageBoundsForSelection(metadata, documentBounds, parsedSelection)
	scaleX, scaleY, err := pageRasterScale(metadata, documentBounds, options)
	if err != nil { return metadata, err }
	fullWidth, err := scaledRasterDimension(surfaceBounds.Width() * scaleX)
	if err != nil { return metadata, err }
	fullHeight, err := scaledRasterDimension(surfaceBounds.Height() * scaleY)
	if err != nil { return metadata, err }
	maxPixels := options.MaxPixels
	if maxPixels <= 0 { maxPixels = raster.DefaultMaxPixels }
	fullFitsBudget := int64(fullWidth) <= maxPixels/int64(fullHeight)
	deviceBounds := image.Rect(0, 0, fullWidth, fullHeight)
	if !fullFitsBudget {
		deviceBounds, err = pageBoundsToDeviceRect(selectedBounds, surfaceBounds, scaleX, scaleY)
		if err != nil { return metadata, err }
	}
	requestedScale := [2]float64{scaleX, scaleY}
	// Page delivery is sequential, but the selection syntax preserves caller order.
	// Keep source indexes so selections such as "3,1,2" serialize in that order.
	pagesByIndex := make(map[int]pdfVectorPage)
	imageSamples := newPDFPageImageSampleSet()
	capturePage := func(pageIndex int, state *graphics.State) error {
		if state == nil || state.Surface() == nil || state.Surface().RGBA() == nil {
			return fmt.Errorf("render: page %d has no graphics surface", pageIndex+1)
		}
		if !parsedSelection.contains(pageIndex) { return nil }
		if options.MaxPages > 0 && len(pagesByIndex) >= options.MaxPages {
			return fmt.Errorf("%w: limit %d", ErrTooManyPages, options.MaxPages)
		}
		pageBounds := documentBounds
		if pageIndex < len(metadata.PageDetails) {
			if selected, exists := metadata.PageBoundsAt(pageIndex); exists { pageBounds = selected }
		}
		if !finite(pageBounds.LLX, pageBounds.LLY, pageBounds.URX, pageBounds.URY) ||
			pageBounds.Width() <= 0 || pageBounds.Height() <= 0 {
			return ErrMissingPageBounds
		}
		// Convert the page's paint graph immediately. This lets the interpreter
		// discard image/text/path operation snapshots at showpage instead of
		// retaining every page's source event graph until the document ends.
		content, fonts, images, contentErr := pdfContentOrderedWithImagesForPageAtScaleContext(options.Context,
			orderedPaintEvents(state), 1/scaleX, 1/scaleY, surfaceBounds, pageBounds,
		)
		if contentErr != nil { return contentErr }
		page := pdfVectorPage{
			content: content, fonts: fonts, images: images,
			width: pageBounds.Width(), height: pageBounds.Height(),
		}
		if err := imageSamples.sharePageContext(options.Context, &page); err != nil { return err }
		pagesByIndex[pageIndex] = page
		return nil
	}
	deliveredPages := 0
	surface, info, state, err := renderWithPageDeliveryBoundsForSurface(
		data, options, func(state *graphics.State) error {
			pageIndex := deliveredPages
			deliveredPages++
			if err := capturePage(pageIndex, state); err != nil { return err }
			state.ResetPaintOperations()
			state.Surface().Fill(color.Transparent)
			return nil
		}, true, &surfaceBounds, &requestedScale, &deviceBounds)
	if err != nil { return info, err }
	if surface == nil || surface.RGBA() == nil || state == nil { return info, ErrInvalidOptions }
	if surface.Bounds().Empty() { return info, ErrInvalidOptions }
	finalEvents := orderedPaintEvents(state)
	if deliveredPages == 0 || hasVisiblePixels(surface) || len(finalEvents) > 0 {
		finalIndex := deliveredPages
		deliveredPages++
		if parsedSelection.contains(finalIndex) {
			if options.MaxPages > 0 && len(pagesByIndex) >= options.MaxPages {
				return info, fmt.Errorf("%w: limit %d", ErrTooManyPages, options.MaxPages)
			}
			// Reuse the already collected final event slice so the last page is
			// converted exactly once and its source graph becomes unreachable.
			pageBounds := documentBounds
			if finalIndex < len(metadata.PageDetails) {
				if selected, exists := metadata.PageBoundsAt(finalIndex); exists { pageBounds = selected }
			}
			if !finite(pageBounds.LLX, pageBounds.LLY, pageBounds.URX, pageBounds.URY) ||
				pageBounds.Width() <= 0 || pageBounds.Height() <= 0 {
				return info, ErrMissingPageBounds
			}
			content, fonts, images, contentErr := pdfContentOrderedWithImagesForPageAtScaleContext(options.Context,
				finalEvents, 1/scaleX, 1/scaleY, surfaceBounds, pageBounds,
			)
			if contentErr != nil { return info, contentErr }
			page := pdfVectorPage{
				content: content, fonts: fonts, images: images,
				width: pageBounds.Width(), height: pageBounds.Height(),
			}
			if err := imageSamples.sharePageContext(options.Context, &page); err != nil { return info, err }
			pagesByIndex[finalIndex] = page
		}
	}
	if err := parsedSelection.validate(deliveredPages); err != nil { return info, err }
	pages, err := orderedPDFPagesForSelection(pagesByIndex, parsedSelection, deliveredPages)
	if err != nil { return info, err }
	if len(pages) == 0 { return info, ErrInvalidOptions }
	// Cross-page deduplication is complete. Drop its hash indexes before
	// PDF object construction; page resources still own the canonical samples.
	imageSamples.release()
	// The ordered slice now owns the page records and their serialized content.
	// Release the capture map and interpreter raster state before building the
	// PDF object graph, avoiding overlap between the full raster surface and
	// the comparatively large vector serialization working set.
	pagesByIndex = nil
	finalEvents = nil
	state = nil
	surface = nil

	pdf, err := buildVectorPagesPDFWithOutputLimitContext(options.Context, pages, documentBounds.Width(), documentBounds.Height(), options.MaxOutputBytes)
	if err != nil { return info, err }
	if _, err := io.Copy(pdfContextWriter{ctx: options.Context, writer: &outputBudgetWriter{writer: writer, limit: outputLimit(options)}}, bytes.NewReader(pdf)); err != nil {
		return info, fmt.Errorf("render: write PDF: %w", err)
	}
	if err := renderContextError(options); err != nil {
		return info, err
	}
	info.Pages = len(pages)
	return info, nil
}


// pdfVectorPage contains only serialized page data and canonical resources.
// Paint-event snapshots are converted at showpage delivery and must not be
// retained here, so completed pages cannot keep the interpreter's source graph alive.
type pdfVectorPage struct {
	content []byte
	fonts map[string]pdfFontResource
	images []pdfImageResource
	width float64
	height float64
}

type pdfToUnicodePayload struct {
	payload []byte
}

func pdfToUnicodePayloadBytes(payload *pdfToUnicodePayload) []byte {
	if payload == nil {
		return nil
	}
	return payload.payload
}

type pdfFontReference struct {
	name                string
	baseFont            string
	encoding            [256]string
	encodingSet         bool
	object              int
	toUnicodeObject     int
	serializationKey    string
	toUnicodeDigest     [32]byte
	toUnicode           *pdfToUnicodePayload
}

type pdfFontResourceShareKey struct {
	serializationKey string
	toUnicodeDigest  [32]byte
}

type pdfSharedFontIndexEntry struct {
	object          int
	toUnicodeObject int
}

type pdfToUnicodeReference struct {
	object  int
	payload []byte
}

type pdfSoftMaskReference struct {
	width  int
	height int
	alpha  []byte
	object int
}

const pdfResourceCompareChunkSize = 32 * 1024

func pdfResourceCompareChunkEnd(offset, total int) int {
	if remaining := total - offset; remaining > pdfResourceCompareChunkSize {
		return offset + pdfResourceCompareChunkSize
	}
	return total
}

func internPDFToUnicodePayloadContext(ctx context.Context, index map[int]*pdfToUnicodePayload, object int, payload []byte) (*pdfToUnicodePayload, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	if object <= 0 || len(payload) == 0 {
		return nil, ErrInvalidOptions
	}
	if existing := index[object]; existing != nil {
		equal, err := pdfResourceBytesEqualContext(ctx, existing.payload, payload)
		if err != nil {
			return nil, err
		}
		if !equal {
			return nil, ErrInvalidOptions
		}
		return existing, nil
	}
	canonical := &pdfToUnicodePayload{payload: payload}
	index[object] = canonical
	return canonical, nil
}

func pdfResourceDigestContext(ctx context.Context, payload []byte) ([32]byte, error) {
	if ctx == nil {
		return sha256.Sum256(payload), nil
	}
	if err := ctx.Err(); err != nil {
		return [32]byte{}, err
	}
	hasher := sha256.New()
	for offset := 0; offset < len(payload); {
		if ctx != nil {
			if err := ctx.Err(); err != nil {
				return [32]byte{}, err
			}
		}
		end := pdfResourceCompareChunkEnd(offset, len(payload))
		_, _ = hasher.Write(payload[offset:end])
		offset = end
	}
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return [32]byte{}, err
		}
	}
	var digest [32]byte
	copy(digest[:], hasher.Sum(nil))
	return digest, nil
}

func pdfResourceBytesEqualContext(ctx context.Context, left, right []byte) (bool, error) {
	if len(left) != len(right) {
		return false, nil
	}
	if ctx == nil {
		return bytes.Equal(left, right), nil
	}
	for offset := 0; offset < len(left); {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		end := pdfResourceCompareChunkEnd(offset, len(left))
		if !bytes.Equal(left[offset:end], right[offset:end]) {
			return false, nil
		}
		offset = end
	}
	return true, nil
}


func pdfImageResourceMatchesPixelsContext(ctx context.Context, resource pdfImageResource, pixels *image.RGBA, colorSpace graphics.ImageColorSpace, interpolate bool) (bool, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return false, err
		}
	}
	if !validPDFRGBAPixelBuffer(pixels) {
		return false, ErrInvalidOptions
	}
	bounds := pixels.Bounds()
	if resource.Width != bounds.Dx() || resource.Height != bounds.Dy() ||
		resource.ColorSpace != colorSpace || resource.Interpolate != interpolate {
		return false, nil
	}
	samples := resource.RGB
	if colorSpace == graphics.ImageColorSpaceGray {
		samples = resource.Gray
	}
	pixelCount := bounds.Dx() * bounds.Dy()
	expectedSampleCount := pixelCount * 3
	if colorSpace == graphics.ImageColorSpaceGray {
		expectedSampleCount = pixelCount
	}
	if len(samples) != expectedSampleCount {
		return false, nil
	}
	if len(resource.Alpha) != 0 && len(resource.Alpha) != pixelCount {
		return false, nil
	}
	sampleOffset, alphaOffset := 0, 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		if ctx != nil {
			if err := ctx.Err(); err != nil {
				return false, err
			}
		}
		rowOffset := pixels.PixOffset(bounds.Min.X, y)
		for column := 0; column < bounds.Dx(); column++ {
			if ctx != nil && column > 0 && column%4096 == 0 {
				if err := ctx.Err(); err != nil {
					return false, err
				}
			}
			offset := rowOffset + column*4
			red, green, blue := pdfUnpremultiplyRGBA(
				pixels.Pix[offset], pixels.Pix[offset+1], pixels.Pix[offset+2], pixels.Pix[offset+3],
			)
			if colorSpace == graphics.ImageColorSpaceGray {
				if samples[sampleOffset] != red {
					return false, nil
				}
				sampleOffset++
			} else {
				if samples[sampleOffset] != red || samples[sampleOffset+1] != green || samples[sampleOffset+2] != blue {
					return false, nil
				}
				sampleOffset += 3
			}
			if len(resource.Alpha) > 0 {
				if resource.Alpha[alphaOffset] != pixels.Pix[offset+3] {
					return false, nil
				}
				alphaOffset++
			} else if pixels.Pix[offset+3] != 255 {
				return false, nil
			}
		}
	}
	return true, nil
}

func pdfImageResourcesEqualContext(ctx context.Context, left, right pdfImageResource) (bool, error) {
	if left.Width != right.Width || left.Height != right.Height || left.ColorSpace != right.ColorSpace || left.Interpolate != right.Interpolate {
		return false, nil
	}
	leftSamples, rightSamples := left.RGB, right.RGB
	if left.ColorSpace == graphics.ImageColorSpaceGray {
		leftSamples, rightSamples = left.Gray, right.Gray
	}
	equal, err := pdfResourceBytesEqualContext(ctx, leftSamples, rightSamples)
	if err != nil || !equal {
		return equal, err
	}
	return pdfResourceBytesEqualContext(ctx, left.Alpha, right.Alpha)
}

func pdfImageResourcesEqual(left, right pdfImageResource) bool {
	equal, _ := pdfImageResourcesEqualContext(nil, left, right)
	return equal
}

func pdfSoftMaskResourcesEqualContext(ctx context.Context, left pdfSoftMaskReference, width, height int, alpha []byte) (bool, error) {
	if left.width != width || left.height != height {
		return false, nil
	}
	return pdfResourceBytesEqualContext(ctx, left.alpha, alpha)
}

func pdfSoftMaskResourcesEqual(left pdfSoftMaskReference, width, height int, alpha []byte) bool {
	equal, _ := pdfSoftMaskResourcesEqualContext(nil, left, width, height, alpha)
	return equal
}

// findPDFImageResourceObjectContext scans object-number candidates and resolves
// each candidate through the canonical object table, avoiding retained image
// payload slice headers in digest buckets and collision chains.
func findPDFImageResourceObjectContext(ctx context.Context, candidates []int, objects map[int]pdfImageResource, image pdfImageResource) (int, bool, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return 0, false, err
		}
	}
	for index, object := range candidates {
		if index > 0 && index&63 == 0 && ctx != nil {
			if err := ctx.Err(); err != nil {
				return 0, false, err
			}
		}
		candidate, exists := objects[object]
		if !exists {
			return 0, false, ErrInvalidOptions
		}
		equal, err := pdfImageResourcesEqualContext(ctx, candidate, image)
		if err != nil {
			return 0, false, err
		}
		if equal {
			return object, true, nil
		}
	}
	return 0, false, nil
}

// findPDFSoftMaskResourceObjectContext stores only canonical image object
// numbers in the mask index; the alpha payload remains owned by imageObjects.
func findPDFSoftMaskResourceObjectContext(ctx context.Context, candidates []int, objects map[int]pdfImageResource, width, height int, alpha []byte) (int, bool, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return 0, false, err
		}
	}
	for index, imageObject := range candidates {
		if index > 0 && index&63 == 0 && ctx != nil {
			if err := ctx.Err(); err != nil {
				return 0, false, err
			}
		}
		candidate, exists := objects[imageObject]
		if !exists || candidate.SoftMaskObjectNumber == 0 {
			return 0, false, ErrInvalidOptions
		}
		equal, err := pdfSoftMaskResourcesEqualContext(ctx, pdfSoftMaskReference{
			width: candidate.Width, height: candidate.Height, alpha: candidate.Alpha,
		}, width, height, alpha)
		if err != nil {
			return 0, false, err
		}
		if equal {
			return candidate.SoftMaskObjectNumber, true, nil
		}
	}
	return 0, false, nil
}

func findPDFSoftMaskResourceContext(ctx context.Context, candidates []pdfSoftMaskReference, width, height int, alpha []byte) (int, bool, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return 0, false, err
		}
	}
	for index, candidate := range candidates {
		if index > 0 && index&63 == 0 && ctx != nil {
			if err := ctx.Err(); err != nil {
				return 0, false, err
			}
		}
		equal, err := pdfSoftMaskResourcesEqualContext(ctx, candidate, width, height, alpha)
		if err != nil {
			return 0, false, err
		}
		if equal {
			return candidate.object, true, nil
		}
	}
	return 0, false, nil
}

type pdfAlphaReference struct {
	value  uint8
	object int
}

type pdfImageReference struct {
	Name         string
	ObjectNumber int
}

type pdfVectorPageResources struct {
	fonts           []pdfFontReference
	alphas          []pdfAlphaReference
	images          []pdfImageResource
	imageReferences []pdfImageReference
	contentObject   int
	pageObject      int
}

func pdfPageImageReferences(page pdfVectorPageResources) []pdfImageReference {
	if len(page.imageReferences) > 0 { return page.imageReferences }
	references := make([]pdfImageReference, len(page.images))
	for index, image := range page.images {
		references[index] = pdfImageReference{Name: image.Name, ObjectNumber: image.ObjectNumber}
	}
	return references
}

func validPDFImageResourceName(name string) bool {
	if name == "" || strings.ContainsAny(name, "()<>[]{}/%#") {
		return false
	}
	for index := 0; index < len(name); index++ {
		if name[index] <= 0x20 || name[index] >= 0x7f {
			return false
		}
	}
	return true
}
// isPDFTokenDelimiter reports the PDF delimiter characters and whitespace.
func isPDFTokenDelimiter(value byte) bool {
	return value == 0 || value == ' ' || value == '\t' || value == '\n' || value == '\f' || value == '\r' ||
		value == '(' || value == ')' || value == '<' || value == '>' || value == '[' || value == ']' ||
		value == '{' || value == '}' || value == '/' || value == '%'
}

// skipPDFTrivia advances over PDF whitespace and comments, stopping at limit.
func skipPDFTrivia(data []byte, index, limit int) int {
	next, _ := skipPDFTriviaContext(nil, data, index, limit)
	return next
}

// skipPDFTriviaContext advances over PDF whitespace and comments while
// periodically observing cancellation, including inside very long comments.
func skipPDFTriviaContext(ctx context.Context, data []byte, index, limit int) (int, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil { return index, err }
	}
	if limit > len(data) { limit = len(data) }
	operations := 0
	check := func() error {
		operations++
		if operations&4095 != 0 || ctx == nil { return nil }
		return ctx.Err()
	}
	for index < limit {
		if err := check(); err != nil { return index, err }
		switch data[index] {
		case 0, '\t', '\n', '\f', '\r', ' ':
			index++
		case '%':
			for index < limit && data[index] != '\n' && data[index] != '\r' {
				if err := check(); err != nil { return index, err }
				index++
			}
		default:
			return index, nil
		}
	}
	if ctx != nil { return index, ctx.Err() }
	return index, nil
}

// parsePDFDirectLength reads a non-negative direct integer and returns the
// first position after its token. Only another dictionary key or dictionary
// close may follow; this rejects indirect-reference length values.
func parsePDFDirectLength(data []byte, start, limit int) (int, int, error) {
	return parsePDFDirectLengthContext(nil, data, start, limit)
}

func parsePDFDirectLengthContext(ctx context.Context, data []byte, start, limit int) (int, int, error) {
	var err error
	start, err = skipPDFTriviaContext(ctx, data, start, limit)
	if err != nil { return 0, start, err }
	if start >= limit { return 0, start, ErrInvalidOptions }
	end := start
	for end < limit && data[end] >= '0' && data[end] <= '9' {
		if end&4095 == 0 && ctx != nil { if err := ctx.Err(); err != nil { return 0, end, err } }
		end++
	}
	if end == start || (end < limit && !isPDFTokenDelimiter(data[end])) { return 0, end, ErrInvalidOptions }
	value, err := strconv.Atoi(string(data[start:end]))
	if err != nil || value < 0 { return 0, end, ErrInvalidOptions }
	next, err := skipPDFTriviaContext(ctx, data, end, limit)
	if err != nil { return 0, next, err }
	if next >= limit { return 0, next, ErrInvalidOptions }
	if data[next] == '/' {
		keyStart := next + 1
		keyEnd := keyStart
		for keyEnd < limit && !isPDFTokenDelimiter(data[keyEnd]) {
			if keyEnd&4095 == 0 && ctx != nil { if err := ctx.Err(); err != nil { return 0, keyEnd, err } }
			keyEnd++
		}
		if keyEnd == keyStart { return 0, keyEnd, ErrInvalidOptions }
		if _, valid := decodePDFName(data[keyStart:keyEnd]); !valid { return 0, keyEnd, ErrInvalidOptions }
		valueStart, err := skipPDFTriviaContext(ctx, data, keyEnd, limit)
		if err != nil { return 0, valueStart, err }
		if valueStart >= limit { return 0, valueStart, ErrInvalidOptions }
		switch data[valueStart] {
		case '>', ']', ')', '}': return 0, valueStart, ErrInvalidOptions
		case '/':
			nameStart := valueStart + 1
			nameEnd := nameStart
			for nameEnd < limit && !isPDFTokenDelimiter(data[nameEnd]) {
				if nameEnd&4095 == 0 && ctx != nil { if err := ctx.Err(); err != nil { return 0, nameEnd, err } }
				nameEnd++
			}
			if nameEnd == nameStart { return 0, nameEnd, ErrInvalidOptions }
			if _, valid := decodePDFName(data[nameStart:nameEnd]); !valid { return 0, nameEnd, ErrInvalidOptions }
		}
	} else if !(next+1 < limit && data[next] == '>' && data[next+1] == '>') {
		return 0, next, ErrInvalidOptions
	}
	return value, end, nil
}

// decodePDFFlateSamples inflates exactly the number of samples declared by
// the image resource. Limiting the read to expectedLength+1 prevents a small
// PDF stream from expanding without bound during validation.
type pdfContextReader struct {
	ctx context.Context
	reader io.Reader
}

func (reader pdfContextReader) Read(buffer []byte) (int, error) {
	if reader.ctx != nil {
		if err := reader.ctx.Err(); err != nil {
			return 0, err
		}
	}
	return reader.reader.Read(buffer)
}

func decodePDFFlateSamples(compressedData []byte, expectedLength int) ([]byte, error) {
	return decodePDFFlateSamplesContext(nil, compressedData, expectedLength)
}

// comparePDFFlateSamplesContext validates a complete zlib stream while comparing
// decoded bytes directly against canonical samples. It avoids allocating a
// second full-size decoded image buffer during PDF resource validation.
// A mismatch index of -1 means the streams match.
func comparePDFFlateSamplesContext(ctx context.Context, compressedData, expected []byte) (mismatch int, decodedByte byte, resultErr error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil { return -1, 0, err }
	}
	compressed := bytes.NewReader(compressedData)
	reader, err := zlib.NewReader(compressed)
	if err != nil { return -1, 0, err }
	defer func() {
		if closeErr := reader.Close(); resultErr == nil && closeErr != nil {
			resultErr = closeErr
		}
	}()
	var buffer [pdfContextWriteChunkSize]byte
	mismatch = -1
	for offset := 0; offset < len(expected); {
		if ctx != nil {
			if err := ctx.Err(); err != nil { return -1, 0, err }
		}
		count := len(expected)-offset
		if count > len(buffer) { count = len(buffer) }
		n, readErr := io.ReadFull(pdfContextReader{ctx: ctx, reader: reader}, buffer[:count])
		if readErr != nil { return -1, 0, readErr }
		if mismatch < 0 {
			for index := 0; index < n; index++ {
				if buffer[index] != expected[offset+index] {
					mismatch = offset+index
					decodedByte = buffer[index]
					break
				}
			}
		}
		offset += n
	}
	if ctx != nil {
		if err := ctx.Err(); err != nil { return -1, 0, err }
	}
	var extra [1]byte
	n, readErr := pdfContextReader{ctx: ctx, reader: reader}.Read(extra[:])
	if n != 0 { return -1, 0, ErrInvalidOptions }
	if readErr != io.EOF {
		if readErr == nil { return -1, 0, io.ErrNoProgress }
		return -1, 0, readErr
	}
	if compressed.Len() != 0 { return -1, 0, ErrInvalidOptions }
	return mismatch, decodedByte, nil
}

func decodePDFFlateSamplesContext(ctx context.Context, compressedData []byte, expectedLength int) ([]byte, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	maxInt := int(^uint(0) >> 1)
	if expectedLength < 0 || expectedLength == maxInt {
		return nil, ErrInvalidOptions
	}
	compressed := bytes.NewReader(compressedData)
	reader, err := zlib.NewReader(compressed)
	if err != nil {
		return nil, err
	}
	decoded, readErr := io.ReadAll(io.LimitReader(pdfContextReader{ctx: ctx, reader: reader}, int64(expectedLength)+1))
	closeErr := reader.Close()
	if readErr != nil {
		return nil, readErr
	}
	if closeErr != nil {
		return nil, closeErr
	}
	if compressed.Len() != 0 || len(decoded) != expectedLength {
		return nil, ErrInvalidOptions
	}
	return decoded, nil
}

func validatePDFImageResources(images []pdfImageResource) error {
	return validatePDFImageResourcesContext(nil, images)
}

func validatePDFImageResourcesContext(ctx context.Context, images []pdfImageResource) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	seenNames := make(map[string]struct{}, len(images))
	maxInt := int64(^uint(0) >> 1)
	for index, image := range images {
		if index > 0 && index&63 == 0 && ctx != nil {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		if !validPDFImageResourceName(image.Name) || image.Width <= 0 || image.Height <= 0 {
			return fmt.Errorf("invalid name or dimensions for image %q (%dx%d): %w", image.Name, image.Width, image.Height, ErrInvalidOptions)
		}
		if _, exists := seenNames[image.Name]; exists {
			return fmt.Errorf("duplicate image resource name %q: %w", image.Name, ErrInvalidOptions)
		}
		seenNames[image.Name] = struct{}{}

		width, height := int64(image.Width), int64(image.Height)
		if width > maxInt/height || width*height > maxInt/3 {
			return fmt.Errorf("image %q dimensions overflow sample counts: %w", image.Name, ErrInvalidOptions)
		}
		pixels := width * height
		switch image.ColorSpace {
		case graphics.ImageColorSpaceGray:
			if int64(len(image.Gray)) != pixels || len(image.RGB) != 0 {
				return fmt.Errorf("image %q has invalid DeviceGray sample lengths (gray=%d rgb=%d pixels=%d): %w", image.Name, len(image.Gray), len(image.RGB), pixels, ErrInvalidOptions)
			}
		case graphics.ImageColorSpaceRGB:
			if int64(len(image.RGB)) != pixels*3 || len(image.Gray) != 0 {
				return fmt.Errorf("image %q has invalid DeviceRGB sample lengths (rgb=%d gray=%d pixels=%d): %w", image.Name, len(image.RGB), len(image.Gray), pixels, ErrInvalidOptions)
			}
		default:
			return fmt.Errorf("image %q has unsupported color space %d: %w", image.Name, image.ColorSpace, ErrInvalidOptions)
		}
		if len(image.Alpha) != 0 && int64(len(image.Alpha)) != pixels {
			return fmt.Errorf("image %q has invalid alpha sample length %d for %d pixels: %w", image.Name, len(image.Alpha), pixels, ErrInvalidOptions)
		}
	}
	return nil
}

// pdfContentTokens returns syntax tokens from a PDF content stream while
// excluding comments, literal strings, and hexadecimal strings. Resource
// validators must not mistake operator-like text inside those constructs for
// executable PDF operators.
// skipPDFContentCompositeContext skips one complete array or dictionary operand,
// including nested composites. Delimiter order is significant: malformed
// nesting consumes the rest of the stream so resource-like text cannot escape
// into executable-token validation. Long scans periodically observe cancellation.
func skipPDFContentCompositeContext(ctx context.Context, content []byte, start int) (int, error) {
	if start >= len(content) {
		return start, nil
	}
	var root byte
	switch {
	case content[start] == '[':
		root = '['
	case content[start] == '<' && start+1 < len(content) && content[start+1] == '<':
		root = '<'
	default:
		return start, nil
	}

	invalid := func(message string, index int) (int, error) {
		return index, fmt.Errorf("%s: %w", message, ErrInvalidOptions)
	}
	stack := []byte{root}
	index := start + 1
	if root == '<' {
		index++
	}
	for index < len(content) {
		if index&4095 == 0 && ctx != nil {
			if err := ctx.Err(); err != nil {
				return index, err
			}
		}
		switch content[index] {
		case 0, '\t', '\n', '\f', '\r', ' ':
			index++
		case '%':
			for index < len(content) && content[index] != '\n' && content[index] != '\r' {
				if index&4095 == 0 && ctx != nil {
					if err := ctx.Err(); err != nil {
						return index, err
					}
				}
				index++
			}
		case '(':
			stringDepth := 1
			index++
			for index < len(content) && stringDepth > 0 {
				if index&4095 == 0 && ctx != nil {
					if err := ctx.Err(); err != nil {
						return index, err
					}
				}
				if content[index] == '\\' {
					if index+1 >= len(content) {
						return invalid("dangling literal-string escape in composite", index)
					}
					if content[index+1] == '\r' && index+2 < len(content) && content[index+2] == '\n' {
						index += 3
					} else {
						index += 2
					}
					continue
				}
				if content[index] == '(' {
					stringDepth++
				} else if content[index] == ')' {
					stringDepth--
				}
				index++
			}
			if stringDepth != 0 {
				return invalid("unterminated literal string in composite", index)
			}
		case '<':
			if index+1 < len(content) && content[index+1] == '<' {
				stack = append(stack, '<')
				index += 2
				continue
			}
			index++
			closed := false
			for index < len(content) {
				if index&4095 == 0 && ctx != nil {
					if err := ctx.Err(); err != nil {
						return index, err
					}
				}
				value := content[index]
				if value == '>' {
					index++
					closed = true
					break
				}
				if value == '<' ||
					(value < '0' || value > '9') &&
						(value < 'A' || value > 'F') &&
						(value < 'a' || value > 'f') &&
						!isPDFContentWhiteSpace(value) {
					return invalid("invalid hexadecimal string in composite", index)
				}
				index++
			}
			if !closed {
				return invalid("unterminated hexadecimal string in composite", index)
			}
		case '>':
			if index+1 >= len(content) || content[index+1] != '>' {
				return invalid("unmatched dictionary closer in composite", index)
			}
			if len(stack) == 0 || stack[len(stack)-1] != '<' {
				return invalid("mismatched dictionary closer in composite", index)
			}
			stack = stack[:len(stack)-1]
			index += 2
			if len(stack) == 0 {
				return index, nil
			}
		case '[':
			stack = append(stack, '[')
			index++
		case ']':
			if len(stack) == 0 || stack[len(stack)-1] != '[' {
				return invalid("mismatched array closer in composite", index)
			}
			stack = stack[:len(stack)-1]
			index++
			if len(stack) == 0 {
				return index, nil
			}
		case ')', '{', '}':
			return invalid("unmatched literal-string or procedure delimiter in composite", index)
		case '/':
			nameStart := index + 1
			nameEnd := nameStart
			for nameEnd < len(content) && !isPDFContentWhiteSpace(content[nameEnd]) && !isPDFContentDelimiter(content[nameEnd]) {
				nameEnd++
			}
			if nameEnd == nameStart {
				return invalid("empty name in composite", nameStart)
			}
			if _, valid := decodePDFName(content[nameStart:nameEnd]); !valid {
				return invalid("invalid escaped name in composite", nameStart)
			}
			index = nameEnd
		default:
			index++
		}
	}
	return invalid("unterminated composite operand", index)
}

func skipPDFContentComposite(content []byte, start int) int {
	index, err := skipPDFContentCompositeContext(nil, content, start)
	if err != nil {
		// Preserve the legacy helper contract: malformed composites consume
		// the remainder so callers cannot resume tokenization inside them.
		return len(content)
	}
	return index
}

// skipPDFContentArray is retained as the array-specific entry point used by
// existing callers and tests.
func skipPDFContentArray(content []byte, start int) int {
	return skipPDFContentComposite(content, start)
}

func isPDFContentWhiteSpace(value byte) bool {
	return value == 0 || value == '\t' || value == '\n' || value == '\f' || value == '\r' || value == ' '
}

func isPDFContentDelimiter(value byte) bool {
	switch value {
	case '(', ')', '<', '>', '[', ']', '{', '}', '/', '%':
		return true
	default:
		return false
	}
}

// skipPDFInlineImageContext consumes an inline image from the ID data separator
// through its EI terminator. Inline image bytes are opaque and must never be
// interpreted as content-stream operators or resource references; long payload
// scans periodically observe cancellation.
// pdfInlineImageUnfilteredLength computes the exact packed sample length for
// common unfiltered DeviceGray/RGB/CMYK inline-image forms. Unknown or
// filtered dictionaries deliberately fall back to the EI boundary heuristic.
func pdfInlineImageUnfilteredLength(values map[string]string) (int, bool) {
	if _, filtered := values["F"]; filtered {
		return 0, false
	}
	if _, filtered := values["Filter"]; filtered {
		return 0, false
	}
	readPositive := func(short, long string) (int, bool) {
		value, ok := values[short]
		if !ok {
			value, ok = values[long]
		}
		if !ok || value == "" {
			return 0, false
		}
		parsed, err := strconv.Atoi(value)
		return parsed, err == nil && parsed > 0
	}
	width, okWidth := readPositive("W", "Width")
	height, okHeight := readPositive("H", "Height")
	if !okWidth || !okHeight {
		return 0, false
	}

	colorSpace := values["CS"]
	if colorSpace == "" {
		colorSpace = values["ColorSpace"]
	}
	imageMask := values["IM"] == "true" || values["ImageMask"] == "true"
	bpcValue, hasBPC := values["BPC"]
	if !hasBPC {
		bpcValue, hasBPC = values["BitsPerComponent"]
	}
	bpc := 0
	if hasBPC {
		parsed, err := strconv.Atoi(bpcValue)
		if err != nil || parsed <= 0 {
			return 0, false
		}
		bpc = parsed
	} else if imageMask {
		bpc = 1
	} else {
		// BitsPerComponent defaults to 8 for ordinary image XObjects
		// and inline images when it is not explicitly supplied.
		bpc = 8
	}
	if bpc != 1 && bpc != 2 && bpc != 4 && bpc != 8 && bpc != 16 {
		return 0, false
	}

	components := 0
	if imageMask {
		if colorSpace != "" || bpc != 1 {
			return 0, false
		}
		components = 1
	} else {
		switch colorSpace {
		case "/G", "/DeviceGray", "/I", "/Indexed":
			// Indexed samples are palette indices, not base-color components.
			components = 1
		case "/RGB", "/DeviceRGB":
			components = 3
		case "/CMYK", "/DeviceCMYK":
			components = 4
		default:
			return 0, false
		}
	}

	maxInt := int(^uint(0) >> 1)
	if width > maxInt/components || width*components > maxInt/bpc {
		return 0, false
	}
	rowBits := width * components * bpc
	if rowBits > maxInt-7 {
		return 0, false
	}
	rowBytes := (rowBits + 7) / 8
	if rowBytes > maxInt/height {
		return 0, false
	}
	return rowBytes * height, true
}

func skipPDFInlineImageContext(ctx context.Context, content []byte, start int) (int, error) {
	isBoundary := func(index int) bool {
		return index >= len(content) || isPDFContentWhiteSpace(content[index]) || isPDFContentDelimiter(content[index])
	}

	// Inline-image dictionaries are not wrapped in << >>, but values may
	// themselves contain nested arrays or dictionaries. Only a bare ID at
	// dictionary depth zero starts the image data section.
	index := start
	expectValue := false
	lastKey := ""
	dictionaryValues := make(map[string]string)
	for index < len(content) {
		if index&4095 == 0 && ctx != nil { if err := ctx.Err(); err != nil { return index, err } }
		if isPDFContentWhiteSpace(content[index]) {
			index++
			continue
		}
		if content[index] == '%' {
			for index < len(content) && content[index] != '\n' && content[index] != '\r' {
				if index&4095 == 0 && ctx != nil { if err := ctx.Err(); err != nil { return index, err } }
				index++
			}
			continue
		}
		if content[index] == '(' {
			depth := 1
			index++
			for index < len(content) && depth > 0 {
				if index&4095 == 0 && ctx != nil {
					if err := ctx.Err(); err != nil {
						return index, err
					}
				}
				if content[index] == '\\' {
					if index+1 >= len(content) {
						return index, fmt.Errorf("dangling literal-string escape in inline-image dictionary: %w", ErrInvalidOptions)
					}
					if content[index+1] == '\r' && index+2 < len(content) && content[index+2] == '\n' {
						index += 3
					} else {
						index += 2
					}
					continue
				}
				if content[index] == '(' {
					depth++
				} else if content[index] == ')' {
					depth--
				}
				index++
			}
			if depth != 0 {
				return index, fmt.Errorf("unterminated literal string in inline-image dictionary: %w", ErrInvalidOptions)
			}
			if !expectValue {
				return index, fmt.Errorf("non-name key in inline-image dictionary: %w", ErrInvalidOptions)
			}
			expectValue = false
			continue
		}
		if content[index] == '[' || (content[index] == '<' && index+1 < len(content) && content[index+1] == '<') {
			if !expectValue {
				return index, fmt.Errorf("non-name key in inline-image dictionary: %w", ErrInvalidOptions)
			}
			var err error
			index, err = skipPDFContentCompositeContext(ctx, content, index)
			if err != nil { return index, err }
			expectValue = false
			continue
		}
		if content[index] == '<' {
			index++
			closed := false
			for index < len(content) {
				if index&4095 == 0 && ctx != nil {
					if err := ctx.Err(); err != nil {
						return index, err
					}
				}
				value := content[index]
				if value == '>' {
					index++
					closed = true
					break
				}
				if value == '<' ||
					(value < '0' || value > '9') &&
						(value < 'A' || value > 'F') &&
						(value < 'a' || value > 'f') &&
						!isPDFContentWhiteSpace(value) {
					return index, fmt.Errorf("invalid hexadecimal string in inline-image dictionary: %w", ErrInvalidOptions)
				}
				index++
			}
			if !closed {
				return index, fmt.Errorf("unterminated hexadecimal string in inline-image dictionary: %w", ErrInvalidOptions)
			}
			if !expectValue {
				return index, fmt.Errorf("non-name key in inline-image dictionary: %w", ErrInvalidOptions)
			}
			expectValue = false
			continue
		}
		if content[index] == '/' {
			// A slash begins a PDF name. Consume the complete name so a name
			// whose decoded spelling is ID cannot masquerade as the operator.
			nameStart := index + 1
			nameEnd := nameStart
			for nameEnd < len(content) && !isPDFContentWhiteSpace(content[nameEnd]) && !isPDFContentDelimiter(content[nameEnd]) {
				if nameEnd&4095 == 0 && ctx != nil {
					if err := ctx.Err(); err != nil {
						return nameEnd, err
					}
				}
				nameEnd++
			}
			if _, valid := decodePDFName(content[nameStart:nameEnd]); !valid {
				return nameEnd, fmt.Errorf("invalid escaped name in inline-image dictionary: %w", ErrInvalidOptions)
			}
			decoded, _ := decodePDFName(content[nameStart:nameEnd])
			if expectValue {
				dictionaryValues[lastKey] = "/" + string(decoded)
				lastKey = ""
				expectValue = false
			} else {
				lastKey = string(decoded)
				expectValue = true
			}
			index = nameEnd
			continue
		}
		if content[index] == ')' || content[index] == '>' || content[index] == ']' || content[index] == '{' || content[index] == '}' {
			return index, fmt.Errorf("unexpected top-level delimiter in inline-image dictionary: %w", ErrInvalidOptions)
		}
		tokenStart := index
		for index < len(content) && !isPDFContentWhiteSpace(content[index]) && !isPDFContentDelimiter(content[index]) {
				if index&4095 == 0 && ctx != nil { if err := ctx.Err(); err != nil { return index, err } }
			index++
		}
		if tokenStart == index {
			index++
			continue
		}
		if string(content[tokenStart:index]) == "ID" && tokenStart > start && isPDFContentWhiteSpace(content[tokenStart-1]) && isBoundary(index) {
			if expectValue {
				return index, fmt.Errorf("inline-image dictionary key has no value before ID: %w", ErrInvalidOptions)
			}
			// ID is followed by one required whitespace separator. CRLF is a
			// single logical line ending and must be consumed together.
			if index >= len(content) || !isPDFContentWhiteSpace(content[index]) {
				return index, fmt.Errorf("inline-image ID operator is missing its required whitespace separator: %w", ErrInvalidOptions)
			}
			if content[index] == '\r' && index+1 < len(content) && content[index+1] == '\n' {
				index += 2
			} else {
				index++
			}
			// For common unfiltered device-color images, dimensions and sample
			// depth determine the exact payload length. This avoids mistaking
			// arbitrary binary sample bytes containing " EI " for the terminator.
			if payloadLength, known := pdfInlineImageUnfilteredLength(dictionaryValues); known {
				if payloadLength > len(content)-index {
					return len(content), fmt.Errorf("truncated unfiltered inline-image samples: %w", ErrInvalidOptions)
				}
				dataEnd := index + payloadLength
				if dataEnd <= len(content)-3 &&
					isPDFContentWhiteSpace(content[dataEnd]) &&
					content[dataEnd+1] == 'E' && content[dataEnd+2] == 'I' &&
					(dataEnd+3 == len(content) || isPDFContentWhiteSpace(content[dataEnd+3])) {
					return dataEnd + 3, nil
				}
				return dataEnd, fmt.Errorf("inline-image data does not end at the declared unfiltered sample length: %w", ErrInvalidOptions)
			}
			// The data may be empty; in that case EI begins immediately after the ID separator.
			for candidate := index; candidate+1 < len(content); candidate++ {
				if candidate&4095 == 0 && ctx != nil { if err := ctx.Err(); err != nil { return candidate, err } }
				if content[candidate] != 'E' || content[candidate+1] != 'I' {
					continue
				}
				if !isPDFContentWhiteSpace(content[candidate-1]) {
					continue
				}
				// EI is a complete operator token. A following PDF
				// delimiter such as '/' is not a valid substitute for the
				// required token separator and can occur in arbitrary binary
				// image data. Accept only whitespace or end-of-stream.
				if candidate+2 < len(content) && !isPDFContentWhiteSpace(content[candidate+2]) {
					continue
				}
				return candidate + 2, nil
			}
			return len(content), fmt.Errorf("unterminated inline-image data: %w", ErrInvalidOptions)
		}
		if !expectValue {
			return index, fmt.Errorf("non-name key in inline-image dictionary: %w", ErrInvalidOptions)
		}
		value := string(content[tokenStart:index])
		// EI and Do are content-stream operators, but they can also appear
		// as opaque bare values in malformed-but-common inline-image
		// dictionaries. Do not interpret them while scanning the dictionary.
		// Keep rejecting arbitrary bare values so malformed dictionaries fail
		// closed; the ID data separator is recognized separately above.
		if value != "EI" && value != "Do" &&
			!validPDFNumberToken(value) && value != "true" && value != "false" && value != "null" {
			return index, fmt.Errorf("invalid bare value in inline-image dictionary: %w", ErrInvalidOptions)
		}
		if lastKey != "" {
			dictionaryValues[lastKey] = value
			lastKey = ""
		}
		expectValue = false
	}
	return len(content), fmt.Errorf("inline-image dictionary ended before its ID operator: %w", ErrInvalidOptions)
}

func skipPDFInlineImage(content []byte, start int) int {
	index, _ := skipPDFInlineImageContext(nil, content, start)
	return index
}

func pdfContentTokens(content []byte) []string {
	tokens, _ := pdfContentTokensContext(nil, content)
	return tokens
}

func pdfContentTokensContext(ctx context.Context, content []byte) ([]string, error) {
	return pdfContentTokensModeContext(ctx, content, false)
}

// pdfContentTokensModeContext optionally retains opaque text operands for
// structural validation. Resource validators continue using the legacy token
// view, where strings and composite operands are intentionally invisible.
func pdfContentTokensModeContext(ctx context.Context, content []byte, preserveTextOperands bool) ([]string, error) {
	isWhiteSpace := func(value byte) bool {
		return value == 0 || value == '\t' || value == '\n' || value == '\f' || value == '\r' || value == ' '
	}
	isDelimiter := func(value byte) bool {
		switch value {
		case '(', ')', '<', '>', '[', ']', '/', '%':
			return true
		default:
			return false
		}
	}
	tokens := make([]string, 0, len(content)/4)
	for index := 0; index < len(content); {
		if index&4095 == 0 && ctx != nil { if err := ctx.Err(); err != nil { return nil, err } }
		value := content[index]
		if isWhiteSpace(value) {
			index++
			continue
		}
		if value == ']' {
			return nil, fmt.Errorf("unmatched array closer: %w", ErrInvalidOptions)
		}
		if value == '{' || value == '}' {
			return nil, fmt.Errorf("unexpected procedure delimiter in PDF content stream: %w", ErrInvalidOptions)
		}
		if value == '[' {
			start := index
			var err error
			index, err = skipPDFContentCompositeContext(ctx, content, index)
			if err != nil { return nil, err }
			if preserveTextOperands {
				tokens = append(tokens, "\x00pdf-array:"+string(content[start:index]))
			}
			continue
		}
		if value == '%' {
			for index < len(content) && content[index] != '\n' && content[index] != '\r' {
				if index&4095 == 0 && ctx != nil { if err := ctx.Err(); err != nil { return nil, err } }
				index++
			}
			continue
		}
		if value == '(' {
			stringStart := index
			depth := 1
			index++
			for index < len(content) && depth > 0 {
				if index&4095 == 0 && ctx != nil {
					if err := ctx.Err(); err != nil { return nil, err }
				}
				if content[index] == '\\' {
					// Escaped bytes are opaque to the nesting counter. PDF
					// line continuations consume CRLF as one sequence.
					if index+1 >= len(content) {
						return nil, fmt.Errorf("dangling literal-string escape: %w", ErrInvalidOptions)
					}
					if content[index+1] == '\r' && index+2 < len(content) && content[index+2] == '\n' {
						index += 3
					} else {
						index += 2
					}
					continue
				}
				if content[index] == '(' {
					depth++
				} else if content[index] == ')' {
					depth--
				}
				index++
			}
			if depth != 0 {
				return nil, fmt.Errorf("unterminated literal string: %w", ErrInvalidOptions)
			}
			if preserveTextOperands {
				tokens = append(tokens, "\x00pdf-string:"+string(content[stringStart:index]))
			}
			continue
		}
		if value == '<' {
			if index+1 < len(content) && content[index+1] == '<' {
				start := index
				// A content-stream dictionary is one opaque operand.
				var err error
				index, err = skipPDFContentCompositeContext(ctx, content, index)
				if err != nil { return nil, err }
				if preserveTextOperands {
					tokens = append(tokens, "\x00pdf-dict:"+string(content[start:index]))
				}
				continue
			}
			hexStart := index
			index++
			closed := false
			for index < len(content) {
				if index&4095 == 0 && ctx != nil {
					if err := ctx.Err(); err != nil { return nil, err }
				}
				value := content[index]
				if value == '>' {
					index++
					closed = true
					break
				}
				if value == '<' ||
					(value < '0' || value > '9') &&
						(value < 'A' || value > 'F') &&
						(value < 'a' || value > 'f') &&
						value != 0 && value != '\t' && value != '\n' &&
						value != '\f' && value != '\r' && value != ' ' {
					return nil, fmt.Errorf("invalid hexadecimal string data: %w", ErrInvalidOptions)
				}
				index++
			}
			if !closed {
				return nil, fmt.Errorf("unterminated hexadecimal string: %w", ErrInvalidOptions)
			}
			if preserveTextOperands {
				tokens = append(tokens, "\x00pdf-string:"+string(content[hexStart:index]))
			}
			continue
		}
		if value == ')' {
			return nil, fmt.Errorf("unmatched literal-string closer: %w", ErrInvalidOptions)
		}
		if value == '>' {
			return nil, fmt.Errorf("unmatched dictionary closer: %w", ErrInvalidOptions)
		}
		tokenStart := index
		if value == '/' {
			index++
			for index < len(content) && !isWhiteSpace(content[index]) && !isDelimiter(content[index]) {
				if index&4095 == 0 && ctx != nil { if err := ctx.Err(); err != nil { return nil, err } }
				index++
			}
		} else {
			for index < len(content) && !isWhiteSpace(content[index]) && !isDelimiter(content[index]) {
				if index&4095 == 0 && ctx != nil { if err := ctx.Err(); err != nil { return nil, err } }
				index++
			}
		}
		if tokenStart < index {
			if value == '/' {
				decoded, valid := decodePDFName(content[tokenStart+1 : index])
				if valid {
					tokens = append(tokens, "/"+string(decoded))
				} else {
					// Preserve malformed spelling so resource validators reject
					// it rather than silently interpreting it as another name.
					tokens = append(tokens, string(content[tokenStart:index]))
				}
			} else if string(content[tokenStart:index]) == "BI" {
				// BI begins an inline image; its dictionary and binary payload
				// are not ordinary executable content-stream tokens.
				var err error
				index, err = skipPDFInlineImageContext(ctx, content, index)
				if err != nil { return nil, err }
			} else {
				tokens = append(tokens, string(content[tokenStart:index]))
			}
		} else {
			index++
		}
	}
	if ctx != nil {
		if err := ctx.Err(); err != nil { return nil, err }
	}
	return tokens, nil
}
func validatePDFImageReferences(content []byte, images []pdfImageResource) error {
	return validatePDFImageReferencesContext(nil, content, images)
}

func validatePDFImageReferencesContext(ctx context.Context, content []byte, images []pdfImageResource) error {
	tokens, err := pdfContentTokensContext(ctx, content)
	if err != nil { return err }
	return validatePDFImageReferenceTokensContext(ctx, tokens, images)
}

func validatePDFImageReferenceTokens(tokens []string, images []pdfImageResource) error {
	return validatePDFImageReferenceTokensContext(nil, tokens, images)
}

func validatePDFImageReferenceTokensContext(ctx context.Context, tokens []string, images []pdfImageResource) error {
	imageNames := make(map[string]struct{}, len(images))
	for index, image := range images {
		if index > 0 && index&63 == 0 && ctx != nil {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		// A resource slice represents a PDF dictionary: names must be valid
		// and unique. Do not silently collapse duplicate keys while building
		// the lookup set, even when the content stream never references them.
		if !validPDFImageResourceName(image.Name) {
			return ErrInvalidOptions
		}
		if _, exists := imageNames[image.Name]; exists {
			return ErrInvalidOptions
		}
		imageNames[image.Name] = struct{}{}
	}
	return validatePDFImageReferenceTokenNamesContext(ctx, tokens, imageNames)
}

// validatePDFImageReferenceTokenNamesContext validates Do operands against a
// page-local set of XObject names. Keeping the name-set form separate lets
// callers that already parsed the resource dictionary avoid rebuilding it.
func validatePDFImageReferenceTokenNamesContext(ctx context.Context, tokens []string, imageNames map[string]struct{}) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	for index, token := range tokens {
		if index > 0 && index&255 == 0 && ctx != nil {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		if token != "Do" {
			continue
		}
		if index == 0 || !strings.HasPrefix(tokens[index-1], "/") {
			return ErrInvalidOptions
		}
		name := strings.TrimPrefix(tokens[index-1], "/")
		if !validPDFImageResourceName(name) {
			return ErrInvalidOptions
		}
		if _, exists := imageNames[name]; !exists {
			return ErrInvalidOptions
		}
	}
	return nil
}


// parsePDFColorSpaceResourceDictionaryContext resolves the initial, name-valued
// page-local ColorSpace resource form. This increment deliberately supports
// aliases to built-in device spaces only; array color spaces are parsed by a
// later resource-model increment rather than being guessed from token shape.
type pdfColorSpaceDefinition struct {
	kind string
	components int
	colorants []string
	alternateComponents int
	hival int
	lookup []byte
	alternate string
	functionObject int
	functionGeneration int
	attributeFunctions []pdfColorSpaceDefinition
	attributeObject int
	colorantsObject int
}

type pdfColorSpaceArrayValue struct {
	kind string
	text string
	names []string
	bytes []byte
	number int
	generation int
}

// parsePDFColorSpaceArrayValuesContext parses a bounded, flat color-space
// definition array. Nested arrays/dictionaries and arbitrary objects are
// rejected until their semantics are explicitly implemented.
func parsePDFColorSpaceArrayValuesContext(ctx context.Context, data []byte, start int) ([]pdfColorSpaceArrayValue, int, error) {
	if ctx != nil { if err := ctx.Err(); err != nil { return nil, start, err } }
	if len(data) > 1<<20 || start < 0 || start >= len(data) || data[start] != '[' {
		return nil, start, ErrInvalidOptions
	}
	values := make([]pdfColorSpaceArrayValue, 0, 6)
	index := start + 1
	for {
		var err error
		index, err = skipPDFTriviaContext(ctx, data, index, len(data))
		if err != nil { return nil, index, err }
		if index >= len(data) { return nil, index, ErrInvalidOptions }
		if data[index] == ']' { return values, index + 1, nil }
		if len(values) >= 8 { return nil, index, ErrInvalidOptions }
		if data[index] == '/' {
			begin := index + 1
			index = begin
			for index < len(data) && !isPDFTokenDelimiter(data[index]) { if index&4095 == 0 && ctx != nil { if err := ctx.Err(); err != nil { return nil, index, err } }; index++ }
			decoded, valid := decodePDFName(data[begin:index])
			if !valid || len(decoded) == 0 { return nil, index, ErrInvalidOptions }
			values = append(values, pdfColorSpaceArrayValue{kind:"name", text:string(decoded)})
			continue
		}
		if data[index] == '<' && index+1 < len(data) && data[index+1] == '<' {
			begin := index
			depth := 0
			for index < len(data) {
				if index&4095 == 0 && ctx != nil { if err := ctx.Err(); err != nil { return nil, index, err } }
				if data[index] == '%' {
					for index < len(data) && data[index] != '\n' && data[index] != '\r' { index++ }
					continue
				}
				if data[index] == '<' && index+1 < len(data) && data[index+1] == '<' {
					depth++
					index += 2
					continue
				}
				if data[index] == '>' && index+1 < len(data) && data[index+1] == '>' {
					depth--
					index += 2
					if depth == 0 { break }
					if depth < 0 { return nil, index, ErrInvalidOptions }
					continue
				}
				if data[index] == '(' || data[index] == '{' { return nil, index, ErrInvalidOptions }
				index++
			}
			if depth != 0 { return nil, index, ErrInvalidOptions }
			values = append(values, pdfColorSpaceArrayValue{kind:"dictionary", text:string(data[begin:index])})
			continue
		}
		if data[index] == '<' {
			index++
			nibbles := make([]byte, 0, 64)
			for index < len(data) && data[index] != '>' {
				if index&4095 == 0 && ctx != nil { if err := ctx.Err(); err != nil { return nil,index,err } }
				v := data[index]
				if v == 0 || v == '\t' || v == '\n' || v == '\f' || v == '\r' || v == ' ' { index++; continue }
				if !isPDFHexDigit(v) { return nil,index,ErrInvalidOptions }
				nibbles = append(nibbles,v)
				index++
			}
			if index >= len(data) { return nil,index,ErrInvalidOptions }
			index++
			decoded := make([]byte,0,(len(nibbles)+1)/2)
			hexValue := func(v byte) byte { if v >= '0' && v <= '9' { return v-'0' }; if v >= 'a' && v <= 'f' { return v-'a'+10 }; return v-'A'+10 }
			for n:=0;n<len(nibbles);n+=2 { hi:=hexValue(nibbles[n]); lo:=byte(0); if n+1<len(nibbles) { lo=hexValue(nibbles[n+1]) }; decoded=append(decoded,hi<<4|lo) }
			values=append(values,pdfColorSpaceArrayValue{kind:"hex",bytes:decoded})
			continue
		}
		if data[index] == '[' {
			names := make([]string, 0, 4)
			index++
			for {
				index, err = skipPDFTriviaContext(ctx, data, index, len(data))
				if err != nil { return nil, index, err }
				if index >= len(data) { return nil, index, ErrInvalidOptions }
				if data[index] == ']' { index++; break }
				if data[index] != '/' || len(names) >= 16 { return nil, index, ErrInvalidOptions }
				begin := index + 1
				index = begin
				for index < len(data) && !isPDFTokenDelimiter(data[index]) {
					if index&4095 == 0 && ctx != nil { if err := ctx.Err(); err != nil { return nil, index, err } }
					index++
				}
				decoded, valid := decodePDFName(data[begin:index])
				if !valid || len(decoded) == 0 { return nil, index, ErrInvalidOptions }
				name := string(decoded)
				if name == "All" { return nil, index, ErrInvalidOptions }
				if name != "None" {
					for _, existing := range names {
						if existing == name { return nil, index, ErrInvalidOptions }
					}
				}
				names = append(names, name)
			}
			if len(names) == 0 { return nil, index, ErrInvalidOptions }
			values = append(values, pdfColorSpaceArrayValue{kind:"names", names:names})
			continue
		}
		if data[index] == '(' || data[index] == '{' { return nil,index,ErrInvalidOptions }
		begin:=index
		for index<len(data)&&!isPDFTokenDelimiter(data[index]) { if index&4095==0&&ctx!=nil{if err:=ctx.Err();err!=nil{return nil,index,err}};index++ }
		if begin==index { return nil,index,ErrInvalidOptions }
		token:=string(data[begin:index])
		if !validPDFNumberToken(token) { return nil,index,ErrInvalidOptions }
		if index&4095==0&&ctx!=nil { if err:=ctx.Err();err!=nil{return nil,index,err} }
		value,err:=strconv.Atoi(token)
		if err!=nil { return nil,index,ErrInvalidOptions }
		next,err:=skipPDFTriviaContext(ctx,data,index,len(data))
		if err!=nil{return nil,next,err}
		if next<len(data)&&data[next]!=']'&&data[next]>='0'&&data[next]<='9' {
			secondStart:=next
			secondEnd:=secondStart
			for secondEnd<len(data)&&data[secondEnd]>='0'&&data[secondEnd]<='9'{if secondEnd&4095==0&&ctx!=nil{if err:=ctx.Err();err!=nil{return nil,secondEnd,err}};secondEnd++}
			third,err:=skipPDFTriviaContext(ctx,data,secondEnd,len(data));if err!=nil{return nil,third,err}
			if secondEnd>secondStart&&third<len(data)&&data[third]=='R'&&(third+1==len(data)||isPDFTokenDelimiter(data[third+1])){
				generation,e:=strconv.Atoi(string(data[secondStart:secondEnd]))
				if e!=nil||value<=0||generation<0{return nil,third,ErrInvalidOptions}
				values=append(values,pdfColorSpaceArrayValue{kind:"reference",number:value,generation:generation})
				index=third+1
				continue
			}
		}
		values=append(values,pdfColorSpaceArrayValue{kind:"number",number:value,text:token})
	}
}

func decodePDFColorSpaceLookupStreamContext(ctx context.Context, body []byte) ([]byte,error) {
	if len(body)>1<<20{return nil,ErrInvalidOptions}
	if ctx!=nil{if err:=ctx.Err();err!=nil{return nil,err}}
	if countPDFDictionaryKeys(body,"Length")!=1||countPDFDictionaryKeys(body,"DecodeParms")!=0||countPDFDictionaryKeys(body,"Filter")>1{return nil,ErrInvalidOptions}
	lengthStart,found:=findUniquePDFDictionaryValueStart(body,"Length");if !found{return nil,ErrInvalidOptions}
	length,_,err:=parsePDFDirectLengthContext(ctx,body,lengthStart,len(body));if err!=nil{return nil,err}
	streamAt,streamErr:=findPDFStreamKeywordContext(ctx,body);if streamErr!=nil{return nil,streamErr}
	if lengthStart>=streamAt{return nil,ErrInvalidOptions}
	payloadStart:=streamAt+6
	if payloadStart<len(body)&&body[payloadStart]=='\r'{payloadStart++;if payloadStart<len(body)&&body[payloadStart]=='\n'{payloadStart++}}else if payloadStart<len(body)&&body[payloadStart]=='\n'{payloadStart++}else{return nil,ErrInvalidOptions}
	payloadEnd:=payloadStart+length
	if payloadEnd<payloadStart||payloadEnd>len(body){return nil,ErrInvalidOptions}
	remainder:=body[payloadEnd:]
	// The EOL before endstream is a delimiter, not part of the /Length payload.
	// Require it so a truncated payload cannot be accepted merely because the
	// next bytes happen to spell the endstream keyword.
	if bytes.HasPrefix(remainder,[]byte("\r\n")){remainder=remainder[2:]}else if len(remainder)>0&&(remainder[0]=='\r'||remainder[0]=='\n'){remainder=remainder[1:]}else{return nil,ErrInvalidOptions}
	if !bytes.HasPrefix(remainder,[]byte("endstream"))||len(remainder)>len("endstream")&&!isPDFTokenDelimiter(remainder[len("endstream")]){return nil,ErrInvalidOptions}
	trailing,trailingErr:=skipPDFTriviaContext(ctx,remainder,len("endstream"),len(remainder));if trailingErr!=nil{return nil,trailingErr};if trailing!=len(remainder){return nil,ErrInvalidOptions}
	payload:=body[payloadStart:payloadEnd]
	if countPDFDictionaryKeys(body,"Filter")==0{return append([]byte(nil),payload...),nil}
	if !pdfDictionaryEntryMatches(body,"Filter",[]string{"/FlateDecode"}){return nil,ErrInvalidOptions}
	compressed:=bytes.NewReader(payload)
	reader,err:=zlib.NewReader(compressed);if err!=nil{return nil,ErrInvalidOptions}
	decoded,readErr:=io.ReadAll(io.LimitReader(pdfContextReader{ctx:ctx,reader:reader},(1<<20)+1))
	closeErr:=reader.Close()
	if ctx!=nil{if contextErr:=ctx.Err();contextErr!=nil{return nil,contextErr}}
	if readErr!=nil||closeErr!=nil||len(decoded)>1<<20||compressed.Len()!=0{return nil,ErrInvalidOptions}
	if ctx!=nil{if err:=ctx.Err();err!=nil{return nil,err}}
	return decoded,nil
}

func parsePDFColorSpaceArrayDefinitionContext(ctx context.Context, data []byte, start int) (pdfColorSpaceDefinition, int, error) {
	return parsePDFColorSpaceArrayDefinitionWithResolverContext(ctx,data,start,nil)
}

func parsePDFColorSpaceArrayDefinitionWithResolverContext(ctx context.Context, data []byte, start int, resolveObject func(int,int)([]byte,error)) (pdfColorSpaceDefinition,int,error) {
	values,end,err:=parsePDFColorSpaceArrayValuesContext(ctx,data,start)
	if err!=nil{return pdfColorSpaceDefinition{},end,err}
	if len(values)==0||values[0].kind!="name"{return pdfColorSpaceDefinition{},end,ErrInvalidOptions}
	deviceComponents:=func(name string)(int,bool){switch name{case "DeviceGray":return 1,true;case "DeviceRGB":return 3,true;case "DeviceCMYK":return 4,true};return 0,false}
	switch values[0].text {
	case "Indexed":
		if len(values)!=4||values[1].kind!="name"||values[2].kind!="number"||(values[3].kind!="hex"&&values[3].kind!="reference"){return pdfColorSpaceDefinition{},end,ErrInvalidOptions}
		components,ok:=deviceComponents(values[1].text)
		if !ok||values[2].number<0||values[2].number>255{return pdfColorSpaceDefinition{},end,ErrInvalidOptions}
		expected:=(values[2].number+1)*components
		lookup:=values[3].bytes
		if values[3].kind=="reference"{
			if resolveObject==nil||values[3].generation!=0{return pdfColorSpaceDefinition{},end,ErrInvalidOptions}
			streamBody,resolveErr:=resolveObject(values[3].number,values[3].generation);if resolveErr!=nil{return pdfColorSpaceDefinition{},end,ErrInvalidOptions}
			lookup,resolveErr=decodePDFColorSpaceLookupStreamContext(ctx,streamBody);if resolveErr!=nil{return pdfColorSpaceDefinition{},end,resolveErr}
		}
		if len(lookup)!=expected{return pdfColorSpaceDefinition{},end,ErrInvalidOptions}
		return pdfColorSpaceDefinition{kind:"/Indexed",components:1,hival:values[2].number,lookup:lookup,alternate:"/"+values[1].text},end,nil
	case "Separation":
		if len(values)!=4||values[1].kind!="name"||values[2].kind!="name"||values[3].kind!="reference"{return pdfColorSpaceDefinition{},end,ErrInvalidOptions}
		components,ok:=deviceComponents(values[2].text)
		if !ok || values[3].generation != 0{return pdfColorSpaceDefinition{},end,ErrInvalidOptions}
		return pdfColorSpaceDefinition{kind:"/Separation",components:1,colorants:[]string{values[1].text},alternateComponents:components,alternate:"/"+values[2].text,functionObject:values[3].number,functionGeneration:values[3].generation},end,nil
	case "DeviceN":
		if (len(values)!=4 && len(values)!=5) || values[1].kind!="names" || values[2].kind!="name" || values[3].kind!="reference" || values[3].generation!=0 {
			return pdfColorSpaceDefinition{},end,ErrInvalidOptions
		}
		alternateComponents,ok:=deviceComponents(values[2].text)
		if !ok || len(values[1].names)<1 || len(values[1].names)>16 {
			return pdfColorSpaceDefinition{},end,ErrInvalidOptions
		}
		var attributeFunctions []pdfColorSpaceDefinition
		attributeObject, colorantsObject := 0, 0
		if len(values)==5 {
			var attributesBody []byte
			switch values[4].kind {
			case "dictionary":
				attributesBody = []byte(values[4].text)
			case "reference":
				if values[4].generation != 0 || resolveObject == nil { return pdfColorSpaceDefinition{},end,ErrInvalidOptions }
				attributeObject = values[4].number
				var resolveErr error
				attributesBody, resolveErr = resolveObject(values[4].number, values[4].generation)
				if resolveErr != nil { return pdfColorSpaceDefinition{},end,ErrInvalidOptions }
			default:
				return pdfColorSpaceDefinition{},end,ErrInvalidOptions
			}
			var attrErr error
			attributeFunctions, colorantsObject, attrErr = validatePDFDeviceNAttributesDictionaryContext(ctx, attributesBody, resolveObject)
			if attrErr != nil { return pdfColorSpaceDefinition{},end,attrErr }
		}
		colorants:=append([]string(nil),values[1].names...)
		return pdfColorSpaceDefinition{kind:"/DeviceN",components:len(colorants),colorants:colorants,alternateComponents:alternateComponents,alternate:"/"+values[2].text,functionObject:values[3].number,functionGeneration:values[3].generation,attributeFunctions:attributeFunctions,attributeObject:attributeObject,colorantsObject:colorantsObject},end,nil
	default:
		return pdfColorSpaceDefinition{},end,ErrInvalidOptions
	}
}

// validatePDFDeviceNAttributesDictionaryContext validates the supported
// DeviceN attributes subset. Process and mixing-hint semantics remain
// unsupported and are rejected rather than silently ignored.
func validatePDFDeviceNAttributesDictionaryContext(ctx context.Context, body []byte, resolveObject func(int, int) ([]byte, error)) ([]pdfColorSpaceDefinition, int, error) {
	if len(body) < 4 || len(body) > 1<<20 || !bytes.HasPrefix(body, []byte("<<")) {
		return nil, 0, ErrInvalidOptions
	}
	if ctx != nil {
		if err := ctx.Err(); err != nil { return nil, 0, err }
	}
	seen := make(map[string]bool, 2)
	colorantsPresent := false
	var colorantBody []byte
	colorantsObject := 0
	for index := 2; ; {
		var err error
		index, err = skipPDFTriviaContext(ctx, body, index, len(body))
		if err != nil { return nil, 0, err }
		if index+1 < len(body) && body[index] == '>' && body[index+1] == '>' {
			index += 2
			index, err = skipPDFTriviaContext(ctx, body, index, len(body))
			if err != nil || index != len(body) { return nil, 0, ErrInvalidOptions }
			break
		}
		if index >= len(body) || body[index] != '/' { return nil, 0, ErrInvalidOptions }
		keyStart := index + 1
		index = keyStart
		for index < len(body) && !isPDFTokenDelimiter(body[index]) { index++ }
		keyBytes, valid := decodePDFName(body[keyStart:index])
		key := string(keyBytes)
		if !valid || (key != "Subtype" && key != "Colorants") || seen[key] { return nil, 0, ErrInvalidOptions }
		seen[key] = true
		index, err = skipPDFTriviaContext(ctx, body, index, len(body))
		if err != nil { return nil, 0, err }
		if key == "Subtype" {
			if index >= len(body) || body[index] != '/' { return nil, 0, ErrInvalidOptions }
			valueStart := index + 1
			index = valueStart
			for index < len(body) && !isPDFTokenDelimiter(body[index]) { index++ }
			value, ok := decodePDFName(body[valueStart:index])
			if !ok || string(value) != "DeviceN" { return nil, 0, ErrInvalidOptions }
			continue
		}
		colorantsPresent = true
		if index+1 < len(body) && body[index] == '<' && body[index+1] == '<' {
			valueStart := index
			depth := 0
			for index < len(body) {
				if index&4095 == 0 && ctx != nil { if err := ctx.Err(); err != nil { return nil, 0, err } }
				if body[index] == '%' {
					for index < len(body) && body[index] != '\n' && body[index] != '\r' { index++ }
					continue
				}
				if body[index] == '<' && index+1 < len(body) && body[index+1] == '<' { depth++; index += 2; continue }
				if body[index] == '>' && index+1 < len(body) && body[index+1] == '>' {
					depth--; index += 2
					if depth == 0 { break }
					if depth < 0 { return nil, 0, ErrInvalidOptions }
					continue
				}
				if body[index] == '(' || body[index] == '{' { return nil, 0, ErrInvalidOptions }
				index++
			}
			if depth != 0 { return nil, 0, ErrInvalidOptions }
			colorantBody = body[valueStart+2:index-2]
			continue
		}
		if resolveObject == nil || index >= len(body) || body[index] < '0' || body[index] > '9' { return nil, 0, ErrInvalidOptions }
		numberStart := index
		for index < len(body) && body[index] >= '0' && body[index] <= '9' { index++ }
		objectNumber, numberErr := strconv.Atoi(string(body[numberStart:index]))
		if numberErr != nil || objectNumber <= 0 { return nil, 0, ErrInvalidOptions }
		index, err = skipPDFTriviaContext(ctx, body, index, len(body))
		if err != nil { return nil, 0, err }
		generationStart := index
		for index < len(body) && body[index] >= '0' && body[index] <= '9' { index++ }
		if generationStart == index { return nil, 0, ErrInvalidOptions }
		generation, generationErr := strconv.Atoi(string(body[generationStart:index]))
		if generationErr != nil || generation != 0 { return nil, 0, ErrInvalidOptions }
		index, err = skipPDFTriviaContext(ctx, body, index, len(body))
		if err != nil { return nil, 0, err }
		if index >= len(body) || body[index] != 'R' || index+1 < len(body) && !isPDFTokenDelimiter(body[index+1]) { return nil, 0, ErrInvalidOptions }
		index++
		colorantsObject = objectNumber
		colorantBody, err = resolveObject(objectNumber, generation)
		if err != nil || len(colorantBody) > 1<<20 || !bytes.HasPrefix(colorantBody, []byte("<<")) { return nil, 0, ErrInvalidOptions }
	}
	if !colorantsPresent { return nil, 0, nil }
	aliases, definitions, err := parsePDFColorSpaceResourceDefinitionsWithResolverContext(ctx, colorantBody, resolveObject)
	if err != nil || len(aliases) != len(definitions) { return nil, 0, ErrInvalidOptions }
	result := make([]pdfColorSpaceDefinition, 0, len(definitions))
	for name, definition := range definitions {
		if definition.kind != "/Separation" || len(definition.colorants) != 1 || definition.colorants[0] != name || definition.functionObject == 0 {
			return nil, 0, ErrInvalidOptions
		}
		if resolveObject == nil {
			return nil, 0, ErrInvalidOptions
		}
		functionBody, resolveErr := resolveObject(definition.functionObject, definition.functionGeneration)
		if resolveErr != nil || validatePDFTintFunctionObjectGraphContext(ctx, functionBody, definition.alternateComponents, resolveObject, definition.components) != nil {
			return nil, 0, ErrInvalidOptions
		}
		result = append(result, definition)
	}
	return result, colorantsObject, nil
}

// validatePDFSeparationTintFunctionObjectContext validates the referenced
// function dictionary's unique FunctionType entry. Function execution is
// outside this structural resource validator.
func parsePDFColorSpaceFunctionNumberArrayContext(ctx context.Context, body []byte, start int) ([]float64, int, error) {
	if start < 0 || start >= len(body) || body[start] != '[' || len(body) > 1<<20 { return nil,start,ErrInvalidOptions }
	values:=make([]float64,0,4)
	for index:=start+1;;{
		var err error
		index,err=skipPDFTriviaContext(ctx,body,index,len(body));if err!=nil{return nil,index,err}
		if index>=len(body){return nil,index,ErrInvalidOptions}
		if body[index]==']'{return values,index+1,nil}
		if len(values)>=16{return nil,index,ErrInvalidOptions}
		begin:=index
		for index<len(body)&&!isPDFTokenDelimiter(body[index]){
			if index&4095==0&&ctx!=nil{if err:=ctx.Err();err!=nil{return nil,index,err}}
			index++
		}
		token:=string(body[begin:index])
		if !validPDFNumberToken(token){return nil,index,ErrInvalidOptions}
		value,parseErr:=strconv.ParseFloat(token,64)
		if parseErr!=nil||math.IsNaN(value)||math.IsInf(value,0){return nil,index,ErrInvalidOptions}
		values=append(values,value)
	}
}

func parsePDFColorSpaceFunctionReferenceArrayContext(ctx context.Context, body []byte, start int) ([]pdfColorSpaceArrayValue, int, error) {
	if start<0||start>=len(body)||body[start]!='['||len(body)>1<<20{return nil,start,ErrInvalidOptions}
	values:=make([]pdfColorSpaceArrayValue,0,2)
	for index:=start+1;;{
		var err error
		index,err=skipPDFTriviaContext(ctx,body,index,len(body));if err!=nil{return nil,index,err}
		if index>=len(body){return nil,index,ErrInvalidOptions}
		if body[index]==']'{return values,index+1,nil}
		if len(values)>=16{return nil,index,ErrInvalidOptions}
		begin:=index
		for index<len(body)&&body[index]>='0'&&body[index]<='9'{if index&4095==0&&ctx!=nil{if err:=ctx.Err();err!=nil{return nil,index,err}};index++}
		if begin==index{return nil,index,ErrInvalidOptions}
		number,err:=strconv.Atoi(string(body[begin:index]));if err!=nil||number<=0{return nil,index,ErrInvalidOptions}
		index,err=skipPDFTriviaContext(ctx,body,index,len(body));if err!=nil{return nil,index,err}
		begin=index
		for index<len(body)&&body[index]>='0'&&body[index]<='9'{if index&4095==0&&ctx!=nil{if err:=ctx.Err();err!=nil{return nil,index,err}};index++}
		if begin==index{return nil,index,ErrInvalidOptions}
		generation,err:=strconv.Atoi(string(body[begin:index]));if err!=nil||generation!=0{return nil,index,ErrInvalidOptions}
		index,err=skipPDFTriviaContext(ctx,body,index,len(body));if err!=nil{return nil,index,err}
		if index>=len(body)||body[index]!='R'||index+1<len(body)&&!isPDFTokenDelimiter(body[index+1]){return nil,index,ErrInvalidOptions}
		index++
		values=append(values,pdfColorSpaceArrayValue{kind:"reference",number:number,generation:generation})
	}
}

func validatePDFType3TintFunctionContext(ctx context.Context, body []byte, outputComponents int) error {
	if len(body) > 1<<20 || outputComponents < 1 || outputComponents > 16 { return ErrInvalidOptions }
	if ctx != nil { if err := ctx.Err(); err != nil { return err } }
	readNumbers:=func(key string)([]float64,bool,error){
		if countPDFDictionaryKeys(body,key)>1{return nil,false,ErrInvalidOptions}
		start,found:=findUniquePDFDictionaryValueStart(body,key);if !found{return nil,false,nil}
		values,end,err:=parsePDFColorSpaceFunctionNumberArrayContext(ctx,body,start);if err!=nil{return nil,true,err}
		end,err=skipPDFTriviaContext(ctx,body,end,len(body));if err!=nil||end<len(body)&&body[end]!='/'&&!(body[end]=='>'&&end+1<len(body)&&body[end+1]=='>'){return nil,true,ErrInvalidOptions}
		return values,true,nil
	}
	domain,found,err:=readNumbers("Domain");if err!=nil||!found||len(domain)!=2||domain[0]>=domain[1]{return ErrInvalidOptions}
	functionsStart,found:=findUniquePDFDictionaryValueStart(body,"Functions");if !found{return ErrInvalidOptions}
	functions,end,err:=parsePDFColorSpaceFunctionReferenceArrayContext(ctx,body,functionsStart);if err!=nil||len(functions)==0||len(functions)>16{return ErrInvalidOptions}
	end,err=skipPDFTriviaContext(ctx,body,end,len(body));if err!=nil||end<len(body)&&body[end]!='/'&&!(body[end]=='>'&&end+1<len(body)&&body[end+1]=='>'){return ErrInvalidOptions}
	bounds,found,err:=readNumbers("Bounds");if err!=nil||!found||len(bounds)!=len(functions)-1{return ErrInvalidOptions}
	for index,value:=range bounds{if value<=domain[0]||value>=domain[1]||index>0&&value<=bounds[index-1]{return ErrInvalidOptions}}
	encode,found,err:=readNumbers("Encode");if err!=nil||!found||len(encode)!=len(functions)*2{return ErrInvalidOptions}
	rangeValues,rangeFound,err:=readNumbers("Range")
	if err!=nil{return err}
	if rangeFound {
		if len(rangeValues)!=outputComponents*2{return ErrInvalidOptions}
		for index:=0;index<len(rangeValues);index+=2{if rangeValues[index]>rangeValues[index+1]{return ErrInvalidOptions}}
	}
	if countPDFDictionaryKeys(body,"Functions")!=1{return ErrInvalidOptions}
	return nil
}

func parsePDFColorSpaceFunctionIntegerArrayContext(ctx context.Context, body []byte, start int) ([]int64,int,error) {
	if len(body)>1<<20||start<0||start>=len(body)||body[start]!='['{return nil,start,ErrInvalidOptions}
	values:=make([]int64,0,2)
	for index:=start+1;;{
		var err error;index,err=skipPDFTriviaContext(ctx,body,index,len(body));if err!=nil{return nil,index,err}
		if index>=len(body){return nil,index,ErrInvalidOptions};if body[index]==']'{return values,index+1,nil}
		begin:=index;if body[index]=='+'||body[index]=='-'{index++};digits:=index
		for index<len(body)&&body[index]>='0'&&body[index]<='9'{if index&4095==0&&ctx!=nil{if err:=ctx.Err();err!=nil{return nil,index,err}};index++}
		if index==digits{return nil,index,ErrInvalidOptions}
		value,parseErr:=strconv.ParseInt(string(body[begin:index]),10,64);if parseErr!=nil{return nil,index,ErrInvalidOptions};values=append(values,value);if len(values)>16{return nil,index,ErrInvalidOptions}
		if index<len(body)&&!isPDFTokenDelimiter(body[index]){return nil,index,ErrInvalidOptions}
	}
}

func validatePDFType0SampledTintFunctionContext(ctx context.Context, body []byte, outputComponents int, inputDimensions ...int) error {
	inputComponents := 1
	if len(inputDimensions) > 1 { return ErrInvalidOptions }
	if len(inputDimensions) == 1 { inputComponents = inputDimensions[0] }
	if len(body)>1<<20||outputComponents<1||outputComponents>16||inputComponents<1||inputComponents>16{return ErrInvalidOptions}
	if ctx!=nil{if err:=ctx.Err();err!=nil{return err}}
	readArray:=func(key string)([]float64,bool,error){
		if countPDFDictionaryKeys(body,key)>1{return nil,false,ErrInvalidOptions}
		start,found:=findUniquePDFDictionaryValueStart(body,key);if !found{return nil,false,nil}
		values,end,err:=parsePDFColorSpaceFunctionNumberArrayContext(ctx,body,start);if err!=nil{return nil,true,err}
		end,err=skipPDFTriviaContext(ctx,body,end,len(body));if err!=nil||end<len(body)&&body[end]!='/'&&!(body[end]=='>'&&end+1<len(body)&&body[end+1]=='>'){return nil,true,ErrInvalidOptions}
		return values,true,nil
	}
	domain,found,err:=readArray("Domain");if err!=nil{return err};if !found||len(domain)!=inputComponents*2{return ErrInvalidOptions}
	for i:=0;i<len(domain);i+=2{if domain[i]>=domain[i+1]{return ErrInvalidOptions}}
	sizeStart,sizeFound:=findUniquePDFDictionaryValueStart(body,"Size");if !sizeFound{return ErrInvalidOptions}
	sizeValues,sizeEnd,sizeErr:=parsePDFColorSpaceFunctionIntegerArrayContext(ctx,body,sizeStart);if sizeErr!=nil{return sizeErr};if len(sizeValues)!=inputComponents||countPDFDictionaryKeys(body,"Size")!=1{return ErrInvalidOptions}
	sampleCount:=int64(outputComponents)
	for _,dimension:=range sizeValues{if dimension<1||dimension>65536||sampleCount>int64((1<<20)*8)/dimension{return ErrInvalidOptions};sampleCount*=dimension}
	sizeEnd,sizeErr=skipPDFTriviaContext(ctx,body,sizeEnd,len(body));if sizeErr!=nil{return sizeErr};if sizeEnd<len(body)&&body[sizeEnd]!='/'&&!(body[sizeEnd]=='>'&&sizeEnd+1<len(body)&&body[sizeEnd+1]=='>'){return ErrInvalidOptions}
	rangeValues,found,err:=readArray("Range");if err!=nil{return err};if !found||len(rangeValues)!=outputComponents*2{return ErrInvalidOptions}
	for i:=0;i<len(rangeValues);i+=2{if rangeValues[i]>rangeValues[i+1]{return ErrInvalidOptions}}
	encode,encodeFound,err:=readArray("Encode");if err!=nil{return err};if encodeFound&&len(encode)!=2{return ErrInvalidOptions}
	decode,decodeFound,err:=readArray("Decode");if err!=nil{return err};if decodeFound&&len(decode)!=outputComponents*2{return ErrInvalidOptions}
	bitsStart,found:=findUniquePDFDictionaryValueStart(body,"BitsPerSample");if !found||bitsStart>=len(body)||countPDFDictionaryKeys(body,"BitsPerSample")!=1{return ErrInvalidOptions}
	bitsEnd:=bitsStart;for bitsEnd<len(body)&&body[bitsEnd]>='0'&&body[bitsEnd]<='9'{if bitsEnd&4095==0&&ctx!=nil{if contextErr:=ctx.Err();contextErr!=nil{return contextErr}};bitsEnd++}
	if bitsEnd==bitsStart||bitsEnd<len(body)&&!isPDFTokenDelimiter(body[bitsEnd]){return ErrInvalidOptions}
	bits,err:=strconv.Atoi(string(body[bitsStart:bitsEnd]));if err!=nil{return ErrInvalidOptions}
	switch bits{case 1,2,4,8,12,16,24,32:default:return ErrInvalidOptions}
	if countPDFDictionaryKeys(body,"Order")>1{return ErrInvalidOptions}
	if orderStart,ok:=findUniquePDFDictionaryValueStart(body,"Order");ok{end:=orderStart;for end<len(body)&&body[end]>='0'&&body[end]<='9'{if end&4095==0&&ctx!=nil{if contextErr:=ctx.Err();contextErr!=nil{return contextErr}};end++};if end==orderStart||end<len(body)&&!isPDFTokenDelimiter(body[end]){return ErrInvalidOptions};order,parseErr:=strconv.Atoi(string(body[orderStart:end]));if parseErr!=nil||(order!=1&&order!=3){return ErrInvalidOptions}}
	if countPDFDictionaryKeys(body,"Length")!=1{return ErrInvalidOptions}
	decoded,err:=decodePDFColorSpaceLookupStreamContext(ctx,body);if err!=nil{return err}
	if sampleCount<=0||sampleCount>int64((1<<20)*8)/int64(bits){return ErrInvalidOptions}
	expected:=(sampleCount*int64(bits)+7)/8
	if int64(len(decoded))!=expected{return ErrInvalidOptions}
	return nil
}

func validatePDFType2TintFunctionContext(ctx context.Context, body []byte, outputComponents int) error {
	if len(body)>1<<20{return ErrInvalidOptions}
	if ctx!=nil{if err:=ctx.Err();err!=nil{return err}}
	readArray:=func(key string)([]float64,bool,error){
		if countPDFDictionaryKeys(body,key)>1{return nil,false,ErrInvalidOptions}
		start,found:=findUniquePDFDictionaryValueStart(body,key)
		if !found{return nil,false,nil}
		values,end,err:=parsePDFColorSpaceFunctionNumberArrayContext(ctx,body,start)
		if err!=nil{return nil,true,err}
		end,err=skipPDFTriviaContext(ctx,body,end,len(body))
		if err!=nil||end<len(body)&&body[end]!='/'&&!(body[end]=='>'&&end+1<len(body)&&body[end+1]=='>'){return nil,true,ErrInvalidOptions}
		return values,true,nil
	}
	domain,found,err:=readArray("Domain")
	if err!=nil||!found||len(domain)!=2||domain[0]>=domain[1]{return ErrInvalidOptions}
	c0,c0Found,err:=readArray("C0");if err!=nil{return err}
	c1,c1Found,err:=readArray("C1");if err!=nil{return err}
	if !c0Found { if outputComponents!=1{return ErrInvalidOptions};c0=[]float64{0} }
	if !c1Found { if outputComponents!=1{return ErrInvalidOptions};c1=[]float64{1} }
	if len(c0)!=outputComponents||len(c1)!=outputComponents{return ErrInvalidOptions}
	rangeValues,rangeFound,err:=readArray("Range")
	if err!=nil{return err}
	if rangeFound{
		if len(rangeValues)!=outputComponents*2{return ErrInvalidOptions}
		for index:=0;index<len(rangeValues);index+=2{if rangeValues[index]>rangeValues[index+1]{return ErrInvalidOptions}}
	}
	if countPDFDictionaryKeys(body,"N")!=1{return ErrInvalidOptions}
	start,found:=findUniquePDFDictionaryValueStart(body,"N")
	if !found||start>=len(body){return ErrInvalidOptions}
	end:=start
	for end<len(body)&&!isPDFTokenDelimiter(body[end]){end++}
	token:=string(body[start:end])
	if !validPDFNumberToken(token){return ErrInvalidOptions}
	exponent,err:=strconv.ParseFloat(token,64)
	if err!=nil||math.IsNaN(exponent)||math.IsInf(exponent,0)||exponent<=0{return ErrInvalidOptions}
	return nil
}

func validatePDFTintFunctionObjectGraphContext(ctx context.Context, body []byte, components int, resolveObject func(int,int)([]byte,error), inputDimensions ...int) error {
	inputComponents := 1
	if len(inputDimensions) > 1 { return ErrInvalidOptions }
	if len(inputDimensions) == 1 { inputComponents = inputDimensions[0] }
	if inputComponents < 1 || inputComponents > 16 { return ErrInvalidOptions }
	active:=make(map[int]bool)
	validated:=make(map[int]bool)
	visitedCount:=0
	var visit func([]byte,int,int)error
	visit=func(current []byte, objectNumber, depth int)error{
		if ctx!=nil{if err:=ctx.Err();err!=nil{return err}}
		if depth>8{return ErrInvalidOptions}
		if objectNumber>0{
			if active[objectNumber]{return ErrInvalidOptions}
			if validated[objectNumber]{return nil}
			visitedCount++
			if visitedCount>256{return ErrInvalidOptions}
			active[objectNumber]=true
			defer delete(active,objectNumber)
		}
		if err:=validatePDFSeparationTintFunctionObjectContext(ctx,current,components,inputComponents);err!=nil{return err}
		functionTypeStart,found:=findUniquePDFDictionaryValueStart(current,"FunctionType");if !found{return ErrInvalidOptions}
		functionTypeEnd:=functionTypeStart
		for functionTypeEnd<len(current)&&current[functionTypeEnd]>='0'&&current[functionTypeEnd]<='9'{functionTypeEnd++}
		if string(current[functionTypeStart:functionTypeEnd])=="3"{
			if resolveObject==nil{return ErrInvalidOptions}
			functionsStart,found:=findUniquePDFDictionaryValueStart(current,"Functions");if !found{return ErrInvalidOptions}
			refs,_,err:=parsePDFColorSpaceFunctionReferenceArrayContext(ctx,current,functionsStart);if err!=nil{return err}
			if len(refs)==0||len(refs)>16{return ErrInvalidOptions}
			encodeStart,found:=findUniquePDFDictionaryValueStart(current,"Encode");if !found||countPDFDictionaryKeys(current,"Encode")!=1{return ErrInvalidOptions}
			encode,_,err:=parsePDFColorSpaceFunctionNumberArrayContext(ctx,current,encodeStart);if err!=nil||len(encode)!=len(refs)*2{return ErrInvalidOptions}
			for _,ref:=range refs{
				if ref.generation!=0{return ErrInvalidOptions}
				child,err:=resolveObject(ref.number,ref.generation);if err!=nil{return ErrInvalidOptions}
				if len(child)>1<<20||countPDFDictionaryKeys(child,"Domain")!=1{return ErrInvalidOptions}
				childDomainStart,found:=findUniquePDFDictionaryValueStart(child,"Domain");if !found{return ErrInvalidOptions}
				childDomain,domainEnd,err:=parsePDFColorSpaceFunctionNumberArrayContext(ctx,child,childDomainStart)
				if err!=nil||len(childDomain)!=2||childDomain[0]>=childDomain[1]{return ErrInvalidOptions}
				domainEnd,err=skipPDFTriviaContext(ctx,child,domainEnd,len(child))
				if err!=nil||domainEnd<len(child)&&child[domainEnd]!='/'&&!(child[domainEnd]=='>'&&domainEnd+1<len(child)&&child[domainEnd+1]=='>'){return ErrInvalidOptions}
				if err=visit(child,ref.number,depth+1);err!=nil{return err}
			}
		}
		if objectNumber>0{validated[objectNumber]=true}
		return nil
	}
	return visit(body,0,0)
}


func isPDFCalculatorFunctionOperator(token string) bool {
	switch token {
	case "abs","add","and","atan","bitshift","ceiling","cos","cvi","cvr","div","eq","exp","false","floor","ge","gt","idiv","if","ifelse","le","ln","log","lt","mod","mul","ne","neg","not","or","pop","round","sin","sqrt","sub","true","truncate","xor","dup","exch":
		return true
	default:
		return false
	}
}

func validatePDFCalculatorProgramContext(ctx context.Context, program []byte) error {
	if len(program)==0||len(program)>1<<20{return ErrInvalidOptions}
	depth:=0
	closed:=false
	tokens:=0
	for index:=0;index<len(program);{
		if index&4095==0&&ctx!=nil{if err:=ctx.Err();err!=nil{return err}}
		current:=program[index]
		if current==' '||current=='\t'||current=='\r'||current=='\n'||current=='\f'||current==0 {
			index++
			continue
		}
		if current=='%' {
			for index<len(program)&&program[index]!='\r'&&program[index]!='\n'{if index&4095==0&&ctx!=nil{if err:=ctx.Err();err!=nil{return err}};index++}
			continue
		}
		if current=='{' {
			if closed{return ErrInvalidOptions}
			depth++
			if depth>32{return ErrInvalidOptions}
			index++
			continue
		}
		if current=='}' {
			depth--
			if depth<0{return ErrInvalidOptions}
			if depth==0{closed=true}
			index++
			continue
		}
		if closed||depth==0{return ErrInvalidOptions}
		begin:=index
		for index<len(program) {
			value:=program[index]
			if value==' '||value=='\t'||value=='\r'||value=='\n'||value=='\f'||value==0||value=='{'||value=='}'||value=='%'{break}
			index++
			if index-begin>128{return ErrInvalidOptions}
		}
		if begin==index{return ErrInvalidOptions}
		token:=string(program[begin:index])
		if !validPDFNumberToken(token)&&token!="true"&&token!="false"&&!isPDFCalculatorFunctionOperator(token){return ErrInvalidOptions}
		tokens++
		if tokens>4096{return ErrInvalidOptions}
	}
	if !closed||depth!=0{return ErrInvalidOptions}
	return nil
}

// validatePDFCalculatorStackEffectContext performs conservative abstract stack
// analysis for the supported calculator subset. It intentionally rejects
// dynamic stack operators whose effects cannot be proven from literal operands.
func validatePDFCalculatorStackEffectContext(ctx context.Context, program []byte, outputComponents int, outputRanges ...float64) error {
	type node struct {
		token string
		procedure []node
		isProcedure bool
		number float64
		hasNumber bool
		boolean bool
		hasBoolean bool
	}
	index, tokens := 0, 0
	skip := func() error {
		for index < len(program) {
			if index&4095 == 0 && ctx != nil {
				if err := ctx.Err(); err != nil { return err }
			}
			c := program[index]
			if c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '\f' || c == 0 {
				index++
				continue
			}
			if c == '%' {
				for index < len(program) && program[index] != '\r' && program[index] != '\n' { index++ }
				continue
			}
			break
		}
		return nil
	}
	var parseSequence func(bool) ([]node, error)
	parseSequence = func(nested bool) ([]node, error) {
		var result []node
		for {
			if err := skip(); err != nil { return nil, err }
			if index >= len(program) {
				if nested { return nil, ErrInvalidOptions }
				return result, nil
			}
			if program[index] == '}' {
				if !nested { return nil, ErrInvalidOptions }
				index++
				return result, nil
			}
			if program[index] == '{' {
				index++
				children, err := parseSequence(true)
				if err != nil { return nil, err }
				result = append(result, node{procedure: children, isProcedure: true})
				continue
			}
			if program[index] == '/' || program[index] == '(' || program[index] == '[' || program[index] == '<' || program[index] == '>' {
				return nil, ErrInvalidOptions
			}
			start := index
			for index < len(program) {
				c := program[index]
				if c == ' ' || c == '\t' || c == '\r' || c == '\n' || c == '\f' || c == 0 || c == '{' || c == '}' || c == '%' { break }
				index++
				if index-start > 128 { return nil, ErrInvalidOptions }
			}
			if start == index { return nil, ErrInvalidOptions }
			word := string(program[start:index])
			if !validPDFNumberToken(word) && word != "true" && word != "false" && !isPDFCalculatorFunctionOperator(word) {
				return nil, ErrInvalidOptions
			}
			tokens++
			if tokens > 4096 { return nil, ErrInvalidOptions }
			result = append(result, node{token: word})
		}
	}
	if len(program) == 0 || len(program) > 1<<20 || outputComponents < 1 || outputComponents > 16 {
		return ErrInvalidOptions
	}
	if err := skip(); err != nil { return err }
	if index >= len(program) || program[index] != '{' { return ErrInvalidOptions }
	index++
	body, err := parseSequence(true)
	if err != nil { return err }
	if err = skip(); err != nil { return err }
	if index != len(program) { return ErrInvalidOptions }

	kindOf := func(value node) string {
		if value.isProcedure { return "procedure" }
		if value.token == "true" || value.token == "false" || value.token == "#boolean" { return "boolean" }
		if value.token == "#integer" { return "integer" }
		if value.token == "#number" || value.token == "#unknown" { return "number" }
		if validPDFNumberToken(value.token) {
			if _, parseErr := strconv.ParseInt(value.token, 10, 64); parseErr == nil { return "integer" }
			return "number"
		}
		return "invalid"
	}
	compatible := func(left, right node) bool { leftKind, rightKind := kindOf(left), kindOf(right); return leftKind != "invalid" && rightKind != "invalid" && (leftKind == rightKind || (leftKind == "number" || leftKind == "integer") && (rightKind == "number" || rightKind == "integer")) }
	merge := func(left, right node) node {
		if kindOf(left) == "integer" && kindOf(right) == "number" || kindOf(left) == "number" && kindOf(right) == "integer" {
			return node{token: "#number"}
		}
		return left
	}
	var execute func([]node, []node) ([]node, error)
	execute = func(nodes, initial []node) ([]node, error) {
		stack := append([]node(nil), initial...)
		pop := func(count int) ([]node, error) {
			if count < 0 || len(stack) < count { return nil, ErrInvalidOptions }
			values := append([]node(nil), stack[len(stack)-count:]...)
			stack = stack[:len(stack)-count]
			return values, nil
		}
		push := func(kind string) { stack = append(stack, node{token: "#" + kind}) }
		require := func(values []node, kinds ...string) bool {
			if len(values) != len(kinds) { return false }
			for i, kind := range kinds { if kindOf(values[i]) != kind { return false } }
			return true
		}
		for _, item := range nodes {
			if ctx != nil { if err := ctx.Err(); err != nil { return nil, err } }
			if item.isProcedure { stack = append(stack, item); continue }
			word := item.token
			if validPDFNumberToken(word) {
				kind := "number"
				if _, parseErr := strconv.ParseInt(word, 10, 64); parseErr == nil { kind = "integer" }
				value, parseErr := strconv.ParseFloat(word, 64)
				if parseErr != nil || math.IsNaN(value) || math.IsInf(value, 0) { return nil, ErrInvalidOptions }
				stack = append(stack, node{token: "#" + kind, number: value, hasNumber: true})
				continue
			}
			if word == "true" || word == "false" { stack = append(stack, node{token: "#boolean", boolean: word == "true", hasBoolean: true}); continue }
			switch word {
			case "if", "ifelse":
				needed := 2
				if word == "ifelse" { needed = 3 }
				values, popErr := pop(needed)
				if popErr != nil { return nil, popErr }
				if kindOf(values[0]) != "boolean" { return nil, ErrInvalidOptions }
				if word == "if" {
					if !values[1].isProcedure { return nil, ErrInvalidOptions }
					if values[0].hasBoolean {
						if values[0].boolean { stack, popErr = execute(values[1].procedure, stack); if popErr != nil { return nil, popErr } }
						continue
					}
					before := append([]node(nil), stack...)
					after, runErr := execute(values[1].procedure, before)
					if runErr != nil { return nil, runErr }
					if len(after) != len(before) { return nil, ErrInvalidOptions }
					for i := range before { if !compatible(before[i], after[i]) { return nil, ErrInvalidOptions }; stack[i] = merge(before[i], after[i]) }
					continue
				}
				if !values[1].isProcedure || !values[2].isProcedure { return nil, ErrInvalidOptions }
				if values[0].hasBoolean {
					selected := values[2]
					if values[0].boolean { selected = values[1] }
					stack, popErr = execute(selected.procedure, stack)
					if popErr != nil { return nil, popErr }
					continue
				}
				left, runErr := execute(values[1].procedure, stack)
				if runErr != nil { return nil, runErr }
				right, runErr := execute(values[2].procedure, stack)
				if runErr != nil { return nil, runErr }
				if len(left) != len(right) { return nil, ErrInvalidOptions }
				for i := range left {
					if !compatible(left[i], right[i]) { return nil, ErrInvalidOptions }
					left[i] = merge(left[i], right[i])
				}
				stack = left
			case "abs", "ceiling", "cos", "floor", "ln", "log", "neg", "round", "sin", "sqrt", "truncate":
				values, popErr := pop(1)
				if popErr != nil || kindOf(values[0]) != "number" && kindOf(values[0]) != "integer" { return nil, ErrInvalidOptions }
				result := node{token:"#number"}
				if values[0].hasNumber {
					v := values[0].number
					switch word {
					case "abs": result.number = math.Abs(v)
					case "ceiling": result.number = math.Ceil(v)
					case "floor": result.number = math.Floor(v)
					case "neg": result.number = -v
					case "round": result.number = math.Round(v)
					case "truncate": result.number = math.Trunc(v)
					case "sqrt": if v < 0 { return nil, ErrInvalidOptions }; result.number = math.Sqrt(v)
					case "ln": if v <= 0 { return nil, ErrInvalidOptions }; result.number = math.Log(v)
					case "log": if v <= 0 { return nil, ErrInvalidOptions }; result.number = math.Log10(v)
					case "sin": result.number = math.Sin(v*math.Pi/180)
					case "cos": result.number = math.Cos(v*math.Pi/180)
					}
					if math.IsNaN(result.number) || math.IsInf(result.number,0) { return nil, ErrInvalidOptions }
					result.hasNumber = true
				}
				stack = append(stack,result)
			case "cvi":
				values, popErr := pop(1)
				if popErr != nil || kindOf(values[0]) != "number" && kindOf(values[0]) != "integer" { return nil, ErrInvalidOptions }
				result:=node{token:"#integer"}
				if values[0].hasNumber {
					if values[0].number >= float64(math.MaxInt64) || values[0].number < float64(math.MinInt64) { return nil, ErrInvalidOptions }
					result.number=float64(int64(values[0].number));result.hasNumber=true
				}
				stack=append(stack,result)
			case "cvr":
				values, popErr := pop(1)
				if popErr != nil || kindOf(values[0]) != "number" && kindOf(values[0]) != "integer" { return nil, ErrInvalidOptions }
				result:=node{token:"#number",number:values[0].number,hasNumber:values[0].hasNumber}
				stack=append(stack,result)
			case "add", "atan", "div", "exp", "ge", "gt", "le", "lt", "mul", "sub":
				values, popErr := pop(2)
				if popErr != nil || !require(values, "number", "number") && !require(values, "integer", "integer") && !(kindOf(values[0]) == "number" && kindOf(values[1]) == "integer") && !(kindOf(values[0]) == "integer" && kindOf(values[1]) == "number") { return nil, ErrInvalidOptions }
				if word == "ge" || word == "gt" || word == "le" || word == "lt" {
					result := node{token:"#boolean"}
					if values[0].hasNumber && values[1].hasNumber {
						switch word { case "ge": result.boolean=values[0].number>=values[1].number; case "gt": result.boolean=values[0].number>values[1].number; case "le": result.boolean=values[0].number<=values[1].number; case "lt": result.boolean=values[0].number<values[1].number }
						result.hasBoolean=true
					}
					stack=append(stack,result)
				} else {
					result:=node{token:"#number"}
					if values[0].hasNumber && values[1].hasNumber {
						a,b:=values[0].number,values[1].number
						switch word { case "add": result.number=a+b; case "sub": result.number=a-b; case "mul": result.number=a*b; case "div": if b==0{return nil,ErrInvalidOptions}; result.number=a/b; case "exp": result.number=math.Pow(a,b); case "atan": if a==0&&b==0{return nil,ErrInvalidOptions}; result.number=math.Atan2(a,b)*180/math.Pi }
						if math.IsNaN(result.number)||math.IsInf(result.number,0){return nil,ErrInvalidOptions}
						result.hasNumber=true
					}
					stack=append(stack,result)
				}
			case "idiv", "mod", "bitshift":
				values, popErr := pop(2)
				if popErr != nil || !require(values, "integer", "integer") { return nil, ErrInvalidOptions }
				result:=node{token:"#integer"}
				if values[0].hasNumber&&values[1].hasNumber {
					a,b:=int64(values[0].number),int64(values[1].number)
					switch word { case "idiv": if b==0{return nil,ErrInvalidOptions}; result.number=float64(a/b)
					case "mod": if b==0{return nil,ErrInvalidOptions}; result.number=float64(a%b)
					case "bitshift": if b>63||b < -63{return nil,ErrInvalidOptions}; if b>=0 { result.number=float64(a<<uint(b)) } else { result.number=float64(a>>uint(-b)) } }
					result.hasNumber=true
				}
				stack=append(stack,result)
			case "eq", "ne":
				values, popErr := pop(2)
				if popErr != nil || !compatible(values[0], values[1]) { return nil, ErrInvalidOptions }
				result:=node{token:"#boolean"}
				if values[0].hasNumber&&values[1].hasNumber { result.boolean=values[0].number==values[1].number; result.hasBoolean=true
				} else if values[0].hasBoolean&&values[1].hasBoolean { result.boolean=values[0].boolean==values[1].boolean; result.hasBoolean=true }
				if word=="ne"&&result.hasBoolean { result.boolean=!result.boolean }
				stack=append(stack,result)
			case "and", "or", "xor":
				values, popErr := pop(2)
				if popErr != nil || !require(values, "boolean", "boolean") && !require(values, "integer", "integer") { return nil, ErrInvalidOptions }
				if kindOf(values[0]) == "boolean" {
					result:=node{token:"#boolean"}
					if values[0].hasBoolean&&values[1].hasBoolean { switch word { case "and":result.boolean=values[0].boolean&&values[1].boolean;case "or":result.boolean=values[0].boolean||values[1].boolean;case "xor":result.boolean=values[0].boolean!=values[1].boolean };result.hasBoolean=true }
					stack=append(stack,result)
				} else { push("integer") }
			case "not":
				values, popErr := pop(1)
				if popErr != nil || kindOf(values[0]) != "boolean" && kindOf(values[0]) != "integer" { return nil, ErrInvalidOptions }
				if kindOf(values[0])=="boolean" { result:=node{token:"#boolean"}; if values[0].hasBoolean { result.boolean=!values[0].boolean;result.hasBoolean=true };stack=append(stack,result) } else { push("integer") }
			case "dup":
				if len(stack) < 1 { return nil, ErrInvalidOptions }
				stack = append(stack, stack[len(stack)-1])
			case "exch":
				if len(stack) < 2 { return nil, ErrInvalidOptions }
				stack[len(stack)-1], stack[len(stack)-2] = stack[len(stack)-2], stack[len(stack)-1]
			case "pop":
				if _, popErr := pop(1); popErr != nil { return nil, popErr }
			default:
				// Dynamic stack operators need value-sensitive bounds analysis.
				return nil, ErrInvalidOptions
			}
		}
		return stack, nil
	}
	finalStack, err := execute(body, []node{{token: "#number"}})
	if err != nil { return err }
	if len(finalStack) != outputComponents { return ErrInvalidOptions }
	if len(outputRanges) != 0 && len(outputRanges) != outputComponents*2 { return ErrInvalidOptions }
	for index, value := range finalStack {
		if kindOf(value) != "number" && kindOf(value) != "integer" { return ErrInvalidOptions }
		if len(outputRanges) != 0 && value.hasNumber {
			lower, upper := outputRanges[index*2], outputRanges[index*2+1]
			if value.number < lower || value.number > upper { return ErrInvalidOptions }
		}
	}
	return nil
}

func validatePDFType4CalculatorTintFunctionContext(ctx context.Context, body []byte, outputComponents int) error {
	if len(body)>1<<20||outputComponents<1||outputComponents>16{return ErrInvalidOptions}
	if ctx!=nil{if err:=ctx.Err();err!=nil{return err}}
	readArray:=func(key string)([]float64,bool,error){
		if countPDFDictionaryKeys(body,key)>1{return nil,false,ErrInvalidOptions}
		start,found:=findUniquePDFDictionaryValueStart(body,key);if !found{return nil,false,nil}
		values,end,err:=parsePDFColorSpaceFunctionNumberArrayContext(ctx,body,start);if err!=nil{return nil,true,err}
		end,err=skipPDFTriviaContext(ctx,body,end,len(body));if err!=nil{return nil,true,err}
		if end<len(body)&&body[end]!='/'&&!(body[end]=='>'&&end+1<len(body)&&body[end+1]=='>'){return nil,true,ErrInvalidOptions}
		return values,true,nil
	}
	domain,found,err:=readArray("Domain");if err!=nil{return err};if !found||len(domain)!=2||domain[0]>=domain[1]{return ErrInvalidOptions}
	rangeValues,found,err:=readArray("Range");if err!=nil{return err};if !found||len(rangeValues)!=outputComponents*2{return ErrInvalidOptions}
	for index:=0;index<len(rangeValues);index+=2{if rangeValues[index]>rangeValues[index+1]{return ErrInvalidOptions}}
	if countPDFDictionaryKeys(body,"Length")!=1{return ErrInvalidOptions}
	program,err:=decodePDFColorSpaceLookupStreamContext(ctx,body);if err!=nil{return err}
	if err=validatePDFCalculatorProgramContext(ctx,program);err!=nil{return err}
	return validatePDFCalculatorStackEffectContext(ctx,program,outputComponents,rangeValues...)
}

func validatePDFSeparationTintFunctionObjectContext(ctx context.Context, body []byte, alternateComponents ...int) error {
	components := 1
	inputComponents := 1
	if len(alternateComponents) > 0 && alternateComponents[0] > 0 {
		components = alternateComponents[0]
	}
	if len(alternateComponents) > 1 && alternateComponents[1] > 0 {
		inputComponents = alternateComponents[1]
	}
	if len(alternateComponents) > 2 || inputComponents > 16 { return ErrInvalidOptions }
	start, found := findUniquePDFDictionaryValueStart(body, "FunctionType")
	if !found || start >= len(body) { return ErrInvalidOptions }
	end := start
	for end < len(body) && body[end] >= '0' && body[end] <= '9' { end++ }
	if end == start || (end < len(body) && !isPDFTokenDelimiter(body[end])) { return ErrInvalidOptions }
	switch string(body[start:end]) {
	case "0": return validatePDFType0SampledTintFunctionContext(ctx,body,components,inputComponents)
	case "4":
		if inputComponents != 1 { return ErrInvalidOptions }
		return validatePDFType4CalculatorTintFunctionContext(ctx,body,components)
	case "3":
		if inputComponents != 1 { return ErrInvalidOptions }
		return validatePDFType3TintFunctionContext(ctx,body,components)
	case "2":
		if inputComponents != 1 { return ErrInvalidOptions }
		return validatePDFType2TintFunctionContext(ctx,body,components)
	default: return ErrInvalidOptions
	}
}

func parsePDFColorSpaceResourceDefinitionsContext(ctx context.Context, dictionary []byte) (map[string]string,map[string]pdfColorSpaceDefinition,error) {
	return parsePDFColorSpaceResourceDefinitionsWithResolverContext(ctx, dictionary, nil)
}

// parsePDFColorSpaceResourceDefinitionsWithResolverContext resolves direct
// color-space arrays and generation-zero indirect references to array objects.
// The resolver is supplied by the enclosing PDF object-table validator.
func parsePDFColorSpaceResourceDefinitionsWithResolverContext(ctx context.Context, dictionary []byte, resolveObject func(int, int) ([]byte, error)) (map[string]string,map[string]pdfColorSpaceDefinition,error) {
	if len(dictionary) > 1<<20 { return nil, nil, ErrInvalidOptions }
	if ctx != nil { if err := ctx.Err(); err != nil { return nil, nil, err } }
	aliases:=make(map[string]string)
	definitions:=make(map[string]pdfColorSpaceDefinition)
	for index:=0;index<len(dictionary);{
		var err error
		index,err=skipPDFTriviaContext(ctx,dictionary,index,len(dictionary));if err!=nil{return nil,nil,err}
		if index==len(dictionary){break}
		if dictionary[index]!='/'{return nil,nil,ErrInvalidOptions}
		nameStart:=index+1;index=nameStart
		for index<len(dictionary)&&!isPDFTokenDelimiter(dictionary[index]){if index&4095==0&&ctx!=nil{if err:=ctx.Err();err!=nil{return nil,nil,err}};index++}
		decoded,valid:=decodePDFName(dictionary[nameStart:index]);name:=string(decoded)
		if !valid||!validPDFImageResourceName(name){return nil,nil,ErrInvalidOptions}
		if _,exists:=aliases[name];exists{return nil,nil,ErrInvalidOptions}
		index,err=skipPDFTriviaContext(ctx,dictionary,index,len(dictionary));if err!=nil{return nil,nil,err}
		if index>=len(dictionary){return nil,nil,ErrInvalidOptions}
		if dictionary[index]=='/'{
			valueStart:=index+1;index=valueStart
			for index<len(dictionary)&&!isPDFTokenDelimiter(dictionary[index]){if index&4095==0&&ctx!=nil{if err:=ctx.Err();err!=nil{return nil,nil,err}};index++}
			value,ok:=decodePDFName(dictionary[valueStart:index]);canonical:="/"+string(value)
			if !ok||(canonical!="/DeviceGray"&&canonical!="/DeviceRGB"&&canonical!="/DeviceCMYK"){return nil,nil,ErrInvalidOptions}
			aliases[name]=canonical
			continue
		}
		if dictionary[index]=='[' {
			definition,next,parseErr:=parsePDFColorSpaceArrayDefinitionWithResolverContext(ctx,dictionary,index,resolveObject)
			if parseErr!=nil{return nil,nil,parseErr}
			aliases[name]=definition.kind
			definitions[name]=definition
			index=next
			continue
		}
		if dictionary[index]<'0'||dictionary[index]>'9'||resolveObject==nil{return nil,nil,ErrInvalidOptions}
		objectStart:=index
		for index<len(dictionary)&&dictionary[index]>='0'&&dictionary[index]<='9'{if index&4095==0&&ctx!=nil{if err:=ctx.Err();err!=nil{return nil,nil,err}};index++}
		objectNumber,numberErr:=strconv.Atoi(string(dictionary[objectStart:index]))
		if numberErr!=nil||objectNumber<=0{return nil,nil,ErrInvalidOptions}
		index,err=skipPDFTriviaContext(ctx,dictionary,index,len(dictionary));if err!=nil{return nil,nil,err}
		generationStart:=index
		for index<len(dictionary)&&dictionary[index]>='0'&&dictionary[index]<='9'{if index&4095==0&&ctx!=nil{if err:=ctx.Err();err!=nil{return nil,nil,err}};index++}
		if generationStart==index{return nil,nil,ErrInvalidOptions}
		generation,generationErr:=strconv.Atoi(string(dictionary[generationStart:index]))
		if generationErr!=nil||generation!=0{return nil,nil,ErrInvalidOptions}
		index,err=skipPDFTriviaContext(ctx,dictionary,index,len(dictionary));if err!=nil{return nil,nil,err}
		if index>=len(dictionary)||dictionary[index]!='R'||(index+1<len(dictionary)&&!isPDFTokenDelimiter(dictionary[index+1])){return nil,nil,ErrInvalidOptions}
		index++
		objectBody,resolveErr:=resolveObject(objectNumber,generation)
		if resolveErr!=nil||len(objectBody)>1<<20{return nil,nil,ErrInvalidOptions}
		definition,arrayEnd,parseErr:=parsePDFColorSpaceArrayDefinitionWithResolverContext(ctx,objectBody,0,resolveObject)
		if parseErr!=nil{return nil,nil,parseErr}
		arrayEnd,parseErr=skipPDFTriviaContext(ctx,objectBody,arrayEnd,len(objectBody))
		if parseErr!=nil||arrayEnd!=len(objectBody){return nil,nil,ErrInvalidOptions}
		aliases[name]=definition.kind
		definitions[name]=definition
	}
	return aliases,definitions,nil
}

// parsePDFColorSpaceResourceDictionaryContext retains the simple alias parser
// API for focused compatibility tests; generated pages use the typed parser.
func parsePDFColorSpaceResourceDictionaryContext(ctx context.Context, dictionary []byte) (map[string]string, error) {
	aliases,definitions,err:=parsePDFColorSpaceResourceDefinitionsContext(ctx,dictionary)
	if err!=nil{return nil,err}
	if len(definitions)!=0{return nil,ErrInvalidOptions}
	return aliases,nil
}

// validatePDFContentObjectNestingContext checks the paired structural
// operators that delimit graphics-state saves and text objects. These
// boundaries are independent of resource lookup: an otherwise valid Do/Tf/gs
// reference must not make a malformed page content stream acceptable.
func validatePDFContentObjectNestingContext(ctx context.Context, tokens []string, colorSpaceResourceMaps ...any) error {
	var colorSpaceResources map[string]string
	var colorSpaceDefinitions map[string]pdfColorSpaceDefinition
	for _, resourceMap := range colorSpaceResourceMaps {
		switch values := resourceMap.(type) {
		case map[string]string:
			colorSpaceResources = values
		case map[string]pdfColorSpaceDefinition:
			colorSpaceDefinitions = values
		}
	}
	resolveColorSpace := func(name string) (string, bool) {
		switch name {
		case "/DeviceGray", "/DeviceRGB", "/DeviceCMYK", "/Pattern":
			return name, true
		}
		if colorSpaceResources == nil { return name, true }
		decoded, valid := decodePDFName([]byte(strings.TrimPrefix(name, "/")))
		if !valid { return "", false }
		alias := string(decoded)
		if definition, exists := colorSpaceDefinitions[alias]; exists {
			return "/" + alias, definition.components > 0
		}
		resolved, exists := colorSpaceResources[alias]
		return resolved, exists
	}
	graphicsDepth := 0
	compatibilityDepth := 0
	inTextObject := false
	// PDF content streams begin in DeviceGray independently for stroking
	// and nonstroking operations. Named resource color spaces remain unknown
	// here and retain variable arity until the page resource dictionary is resolved.
	strokingColorSpace := "/DeviceGray"
	nonStrokingColorSpace := "/DeviceGray"
	type pdfColorSpaceState struct {
		stroking    string
		nonStroking string
	}
	colorSpaceStack := make([]pdfColorSpaceState, 0, 8)
	operands := make([]string, 0, 6)
	for index, token := range tokens {
		if index&255 == 0 && ctx != nil {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		if !isPDFContentOperatorToken(token) {
			if compatibilityDepth > 0 && isPDFBareWordToken(token) {
				// Unknown bare words are extension operators inside BX/EX.
				// Their operands are intentionally opaque to this validator.
				operands = operands[:0]
				continue
			}
			operands = append(operands, token)
			continue
		}

		// PDF content-stream operands belong only to the next operator. Never
		// satisfy an operator's arity by reaching backward across an operator.
		switch token {
		case "cm", "c":
			if len(operands) != 6 || !allPDFNumberOperands(operands) {
				return ErrInvalidOptions
			}
		case "m", "l":
			if len(operands) != 2 || !allPDFNumberOperands(operands) {
				return ErrInvalidOptions
			}
		case "v", "y", "re":
			if len(operands) != 4 || !allPDFNumberOperands(operands) {
				return ErrInvalidOptions
			}
		case "w", "M", "i", "G", "g":
			if len(operands) != 1 || !validPDFNumberToken(operands[0]) {
				return ErrInvalidOptions
			}
		case "J", "j":
			if len(operands) != 1 || !validPDFIntegerTokenInRange(operands[0], 0, 2) {
				return ErrInvalidOptions
			}
		case "RG", "rg":
			if len(operands) != 3 || !allPDFNumberOperandsInRange(operands, 0, 1) {
				return ErrInvalidOptions
			}
		case "SC", "sc":
			colorSpace := strokingColorSpace
			if token == "sc" {
				colorSpace = nonStrokingColorSpace
			}
			if len(operands) == 0 || !allPDFNumberOperands(operands) {
				return ErrInvalidOptions
			}
			components, known := pdfBuiltinColorSpaceComponentCount(colorSpace)
			if definition, exists := colorSpaceDefinitions[strings.TrimPrefix(colorSpace, "/")]; exists {
					components, known = definition.components, true
					if definition.kind == "/Indexed" {
						if !validPDFIntegerTokenInRange(operands[0], 0, int64(definition.hival)) { return ErrInvalidOptions }
					} else if definition.kind == "/Separation" && !allPDFNumberOperandsInRange(operands, 0, 1) {
						return ErrInvalidOptions
					}
			}
			if known && len(operands) != components { return ErrInvalidOptions }
			if colorSpace == "/Pattern" {
				return ErrInvalidOptions
			}
		case "SCN", "scn":
			colorSpace := strokingColorSpace
			if token == "scn" {
				colorSpace = nonStrokingColorSpace
			}
			if len(operands) == 0 {
				return ErrInvalidOptions
			}
			patternName := false
			for index, operand := range operands {
				if validPDFNumberToken(operand) {
					continue
				}
				if index != len(operands)-1 || !isPDFNameOperand(operand) {
					return ErrInvalidOptions
				}
				patternName = true
			}
			components, known := pdfBuiltinColorSpaceComponentCount(colorSpace)
			if definition, exists := colorSpaceDefinitions[strings.TrimPrefix(colorSpace, "/")]; exists {
					components, known = definition.components, true
					if definition.kind == "/Indexed" {
						if !validPDFIntegerTokenInRange(operands[0], 0, int64(definition.hival)) { return ErrInvalidOptions }
					} else if definition.kind == "/Separation" && !allPDFNumberOperandsInRange(operands, 0, 1) {
						return ErrInvalidOptions
					}
			}
			if known && (len(operands) != components || patternName) { return ErrInvalidOptions }
			if colorSpace == "/Pattern" && !patternName {
				return ErrInvalidOptions
			}
		case "K", "k":
			if len(operands) != 4 || !allPDFNumberOperandsInRange(operands, 0, 1) {
				return ErrInvalidOptions
			}
		case "d0":
			if len(operands) != 2 || !allPDFNumberOperands(operands) {
				return ErrInvalidOptions
			}
		case "d1":
			if len(operands) != 6 || !allPDFNumberOperands(operands) {
				return ErrInvalidOptions
			}
		case "CS", "cs":
			if len(operands) != 1 || !isPDFNameOperand(operands[0]) {
				return ErrInvalidOptions
			}
			resolved, exists := resolveColorSpace(operands[0])
			if !exists { return ErrInvalidOptions }
			if token == "CS" {
				strokingColorSpace = resolved
			} else {
				nonStrokingColorSpace = resolved
			}
		case "ri", "gs", "sh", "Do":
			if len(operands) != 1 || !isPDFNameOperand(operands[0]) {
				return ErrInvalidOptions
			}
		case "d":
			if len(operands) != 2 || !validPDFNumberToken(operands[1]) {
				return ErrInvalidOptions
			}
			if err := validatePDFDashArrayOperandContext(ctx, operands[0]); err != nil {
				return err
			}
		case "BMC", "MP":
			if len(operands) != 1 || !isPDFNameOperand(operands[0]) {
				return ErrInvalidOptions
			}
		case "BDC", "DP":
			if len(operands) != 2 || !isPDFNameOperand(operands[0]) ||
				!(isPDFNameOperand(operands[1]) || strings.HasPrefix(operands[1], "\x00pdf-dict:")) {
				return ErrInvalidOptions
			}
		case "S", "s", "f", "F", "f*", "B", "B*", "b", "b*", "n", "W", "W*", "EMC":
			if len(operands) != 0 {
				return ErrInvalidOptions
			}
		case "BX":
			if len(operands) != 0 {
				return ErrInvalidOptions
			}
			compatibilityDepth++
		case "EX":
			if len(operands) != 0 || compatibilityDepth == 0 {
				return ErrInvalidOptions
			}
			compatibilityDepth--
		case "Tc", "Tw", "Tz", "TL", "Ts":
			if !inTextObject || len(operands) != 1 || !validPDFNumberToken(operands[0]) {
				return ErrInvalidOptions
			}
		case "Tr":
			if !inTextObject || len(operands) != 1 || !validPDFIntegerTokenInRange(operands[0], 0, 7) {
				return ErrInvalidOptions
			}
		case "Td", "TD":
			if !inTextObject || len(operands) != 2 ||
				!validPDFNumberToken(operands[0]) || !validPDFNumberToken(operands[1]) {
				return ErrInvalidOptions
			}
		case "Tm":
			if !inTextObject || len(operands) != 6 {
				return ErrInvalidOptions
			}
			for _, operand := range operands {
				if !validPDFNumberToken(operand) {
					return ErrInvalidOptions
				}
			}
		case "Tf":
			if !inTextObject || len(operands) != 2 ||
				!strings.HasPrefix(operands[0], "/") ||
				!validPDFImageResourceName(strings.TrimPrefix(operands[0], "/")) ||
				!validPDFNumberToken(operands[1]) {
				return ErrInvalidOptions
			}
		case "Tj", "'":
			if !inTextObject || len(operands) != 1 || !isPDFStringOperandToken(operands[0]) {
				return ErrInvalidOptions
			}
		case "TJ":
			if !inTextObject || len(operands) != 1 {
				return ErrInvalidOptions
			}
			if err := validatePDFTJArrayOperandContext(ctx, operands[0]); err != nil {
				return err
			}
		case "\"":
			if !inTextObject || len(operands) != 3 ||
				!validPDFNumberToken(operands[0]) ||
				!validPDFNumberToken(operands[1]) ||
				!isPDFStringOperandToken(operands[2]) {
				return ErrInvalidOptions
			}
		case "q":
			if len(operands) != 0 {
				return ErrInvalidOptions
			}
			colorSpaceStack = append(colorSpaceStack, pdfColorSpaceState{
				stroking: strokingColorSpace, nonStroking: nonStrokingColorSpace,
			})
			graphicsDepth++
		case "Q":
			if len(operands) != 0 || graphicsDepth == 0 || len(colorSpaceStack) == 0 {
				return ErrInvalidOptions
			}
			graphicsDepth--
			previous := colorSpaceStack[len(colorSpaceStack)-1]
			colorSpaceStack = colorSpaceStack[:len(colorSpaceStack)-1]
			strokingColorSpace = previous.stroking
			nonStrokingColorSpace = previous.nonStroking
		case "BT":
			if len(operands) != 0 || inTextObject {
				return ErrInvalidOptions
			}
			inTextObject = true
		case "ET":
			if len(operands) != 0 || !inTextObject {
				return ErrInvalidOptions
			}
			inTextObject = false
		case "T*":
			if len(operands) != 0 || !inTextObject {
				return ErrInvalidOptions
			}
		}
		operands = operands[:0]
	}
	if len(operands) != 0 || graphicsDepth != 0 || compatibilityDepth != 0 || inTextObject {
		return ErrInvalidOptions
	}
	if ctx != nil {
		return ctx.Err()
	}
	return nil
}

// pdfBuiltinColorSpaceComponentCount returns the fixed component count for
// the built-in device color spaces. Named resource spaces are intentionally
// unresolved here; their arity is checked by the page-resource validation layer.
func pdfBuiltinColorSpaceComponentCount(name string) (int, bool) {
	switch name {
	case "/DeviceGray":
		return 1, true
	case "/DeviceRGB":
		return 3, true
	case "/DeviceCMYK":
		return 4, true
	default:
		return 0, false
	}
}

func allPDFNumberOperandsInRange(operands []string, minimum, maximum float64) bool {
	for _, operand := range operands {
		if !validPDFNumberToken(operand) {
			return false
		}
		value, err := strconv.ParseFloat(operand, 64)
		if err != nil || value < minimum || value > maximum {
			return false
		}
	}
	return true
}

func validatePDFDashArrayOperandContext(ctx context.Context, token string) error {
	const prefix = "\x00pdf-array:"
	if !strings.HasPrefix(token, prefix) {
		return ErrInvalidOptions
	}
	raw := strings.TrimPrefix(token, prefix)
	if len(raw) < 2 || raw[0] != '[' || raw[len(raw)-1] != ']' {
		return ErrInvalidOptions
	}
	items, err := pdfContentTokensModeContext(ctx, []byte(raw[1:len(raw)-1]), true)
	if err != nil {
		return err
	}
	for _, item := range items {
		if !validPDFNumberToken(item) {
			return ErrInvalidOptions
		}
		value, parseErr := strconv.ParseFloat(item, 64)
		if parseErr != nil || value < 0 {
			return ErrInvalidOptions
		}
	}
	return nil
}

func isPDFBareWordToken(token string) bool {
	if token == "" || strings.HasPrefix(token, "/") ||
		strings.HasPrefix(token, "\x00pdf-") || validPDFNumberToken(token) {
		return false
	}
	return true
}

func allPDFNumberOperands(operands []string) bool {
	for _, operand := range operands {
		if !validPDFNumberToken(operand) {
			return false
		}
	}
	return true
}

func isPDFNameOperand(token string) bool {
	return strings.HasPrefix(token, "/") &&
		validPDFImageResourceName(strings.TrimPrefix(token, "/"))
}

// isPDFContentOperatorToken identifies standard PDF content-stream operators.
// Recognizing the full operator vocabulary lets structural validation delimit
// operand groups even when an operator is not otherwise semantically inspected.
func isPDFContentOperatorToken(token string) bool {
	switch token {
	case "w", "J", "j", "M", "d", "ri", "i", "gs",
		"q", "Q", "cm",
		"m", "l", "c", "v", "y", "h", "re",
		"S", "s", "f", "F", "f*", "B", "B*", "b", "b*", "n", "W", "W*",
		"BT", "ET", "Tc", "Tw", "Tz", "TL", "Tf", "Tr", "Ts", "Td", "TD", "Tm", "T*", "Tj", "TJ", "'", "\"",
		"d0", "d1", "CS", "cs", "SC", "SCN", "sc", "scn", "G", "g", "RG", "rg", "K", "k",
		"sh", "Do", "MP", "DP", "BMC", "BDC", "EMC", "BX", "EX":
		return true
	default:
		return false
	}
}

// validatePDFTJArrayOperandContext accepts only strings and numeric kerning
// adjustments in a TJ array. Nested composites, names, and operators are invalid.
func validatePDFTJArrayOperandContext(ctx context.Context, token string) error {
	const prefix = "\x00pdf-array:"
	if !strings.HasPrefix(token, prefix) {
		return ErrInvalidOptions
	}
	raw := strings.TrimPrefix(token, prefix)
	if len(raw) < 2 || raw[0] != '[' || raw[len(raw)-1] != ']' {
		return ErrInvalidOptions
	}
	items, err := pdfContentTokensModeContext(ctx, []byte(raw[1:len(raw)-1]), true)
	if err != nil {
		return err
	}
	for _, item := range items {
		if !isPDFStringOperandToken(item) && !validPDFNumberToken(item) {
			return ErrInvalidOptions
		}
	}
	return nil
}

// isPDFStringOperandToken identifies opaque literal and hexadecimal string operands.
func isPDFStringOperandToken(token string) bool {
	return strings.HasPrefix(token, "\x00pdf-string:")
}

// validPDFIntegerTokenInRange validates integer-valued PDF operands with
// an inclusive range. Text rendering mode (Tr) is restricted to 0 through 7.
func validPDFIntegerTokenInRange(token string, minimum, maximum int64) bool {
	value, err := strconv.ParseInt(token, 10, 64)
	return err == nil && value >= minimum && value <= maximum
}

func validPDFNumberToken(token string) bool {
	if token == "" {
		return false
	}
	index := 0
	if token[index] == '+' || token[index] == '-' {
		index++
		if index == len(token) {
			return false
		}
	}
	digits := 0
	for index < len(token) && token[index] >= '0' && token[index] <= '9' {
		digits++
		index++
	}
	if index < len(token) && token[index] == '.' {
		index++
		for index < len(token) && token[index] >= '0' && token[index] <= '9' {
			digits++
			index++
		}
	}
	if index != len(token) || digits == 0 {
		return false
	}
	_, err := strconv.ParseFloat(token, 64)
	return err == nil
}

// validatePDFFontReferences ensures every text font selected by Tf is present
// in the page-local font resource dictionary. Shared indirect font objects do
// not make resource names interchangeable between pages.
func validatePDFFontReferences(content []byte, fonts map[string]pdfFontResource) error {
	return validatePDFFontReferencesContext(nil, content, fonts)
}

func validatePDFFontReferencesContext(ctx context.Context, content []byte, fonts map[string]pdfFontResource) error {
	tokens, err := pdfContentTokensContext(ctx, content)
	if err != nil { return err }
	return validatePDFFontReferenceTokensContext(ctx, tokens, fonts)
}

func validatePDFFontReferenceTokens(tokens []string, fonts map[string]pdfFontResource) error {
	return validatePDFFontReferenceTokensContext(nil, tokens, fonts)
}

func validatePDFFontReferenceTokensContext(ctx context.Context, tokens []string, fonts map[string]pdfFontResource) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	fontNames := make(map[string]struct{}, len(fonts))
	index := 0
	for name := range fonts {
		if index > 0 && index&63 == 0 && ctx != nil {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		fontNames[name] = struct{}{}
		index++
	}
	for index, token := range tokens {
		if index > 0 && index&255 == 0 && ctx != nil {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		if token != "Tf" {
			continue
		}
		if index < 2 || !strings.HasPrefix(tokens[index-2], "/") || !validPDFNumberToken(tokens[index-1]) {
			return ErrInvalidOptions
		}
		name := strings.TrimPrefix(tokens[index-2], "/")
		if !validPDFImageResourceName(name) {
			return ErrInvalidOptions
		}
		if _, exists := fontNames[name]; !exists {
			return ErrInvalidOptions
		}
	}
	return nil
}
// validatePDFAlphaReferences ensures every gs operator selects a canonical,
// page-local ExtGState resource. Resource names are deliberately not inferred
// from the numeric alpha value unless the exact generated name is present.
func validatePDFAlphaReferences(content []byte) error {
	return validatePDFAlphaReferencesContext(nil, content)
}

func validatePDFAlphaReferencesContext(ctx context.Context, content []byte) error {
	tokens, err := pdfContentTokensContext(ctx, content)
	if err != nil { return err }
	return validatePDFAlphaReferenceTokensContext(ctx, tokens)
}

func validatePDFAlphaReferenceTokens(tokens []string) error {
	return validatePDFAlphaReferenceTokensContext(nil, tokens)
}

func validatePDFAlphaReferenceTokensContext(ctx context.Context, tokens []string) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	for index, token := range tokens {
		if index > 0 && index&255 == 0 && ctx != nil {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		if token != "gs" {
			continue
		}
		if index == 0 || !strings.HasPrefix(tokens[index-1], "/") {
			return ErrInvalidOptions
		}
		if _, ok := parsePDFAlphaResourceName(tokens[index-1]); !ok {
			return ErrInvalidOptions
		}
	}
	return nil
}

func pdfBytesEqualContext(ctx context.Context, left, right []byte) (bool, error) {
	if ctx == nil {
		return bytes.Equal(left, right), nil
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if len(left) != len(right) {
		return false, nil
	}
	for offset := 0; offset < len(left); {
		if err := ctx.Err(); err != nil {
			return false, err
		}
		end := pdfResourceCompareChunkEnd(offset, len(left))
		if !bytes.Equal(left[offset:end], right[offset:end]) {
			return false, nil
		}
		offset = end
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	return true, nil
}

func validatePDFObjectAllocations(resources []pdfVectorPageResources, objectCount int, imagePayloadMaps ...map[int]pdfImageResource) error {
	return validatePDFObjectAllocationsContext(nil, resources, objectCount, imagePayloadMaps...)
}

func validatePDFObjectAllocationsContext(ctx context.Context, resources []pdfVectorPageResources, objectCount int, imagePayloadMaps ...map[int]pdfImageResource) error {
	if len(imagePayloadMaps) > 1 {
		return ErrInvalidOptions
	}
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	// The ownership table needs one sentinel slot beyond the highest object
	// number. Reject the only int value for which that size would overflow.
	if objectCount < 2 || objectCount == int(^uint(0)>>1) {
		return ErrInvalidOptions
	}
	// Every object number from 3 through objectCount must be backed by at
	// least one resource reference. Count references before allocating the
	// ownership table so a sparse, attacker-controlled objectCount cannot
	// trigger an allocation disproportionate to the supplied resource graph.
	var imagePayloads map[int]pdfImageResource
	if len(imagePayloadMaps) > 0 {
		imagePayloads = imagePayloadMaps[0]
	}
	referencedImageObjects := make(map[int]struct{})
	resolveImageForPage := func(page pdfVectorPageResources, reference pdfImageReference, index int) (pdfImageResource, bool) {
		if imagePayloads != nil {
			image, ok := imagePayloads[reference.ObjectNumber]
			if !ok || image.ObjectNumber != reference.ObjectNumber {
				return pdfImageResource{}, false
			}
			referencedImageObjects[reference.ObjectNumber] = struct{}{}
			image.Name = reference.Name
			return image, true
		}
		if index >= len(page.images) { return pdfImageResource{}, false }
		image := page.images[index]
		image.Name, image.ObjectNumber = reference.Name, reference.ObjectNumber
		return image, true
	}
	maxInt := int(^uint(0) >> 1)
	referenceCount := 0
	addReferences := func(count int) bool {
		if count < 0 || count > maxInt-referenceCount {
			return false
		}
		referenceCount += count
		return true
	}
	for pageIndex, page := range resources {
		if ctx != nil && pageIndex&63 == 0 {
			if err := ctx.Err(); err != nil { return err }
		}
		// Add each independently sized collection separately. Summing their
		// lengths first could overflow before addReferences sees the value.
		imageReferences := pdfPageImageReferences(page)
		if !addReferences(2) ||
			!addReferences(len(page.fonts)) ||
			!addReferences(len(page.alphas)) ||
			!addReferences(len(imageReferences)) {
			return ErrInvalidOptions
		}
		for fontIndex, font := range page.fonts {
			if ctx != nil && fontIndex&255 == 0 {
				if err := ctx.Err(); err != nil { return err }
			}
			if font.toUnicodeObject != 0 && !addReferences(1) {
				return ErrInvalidOptions
			}
		}
		for imageIndex, imageReference := range imageReferences {
			if ctx != nil && imageIndex&255 == 0 {
				if err := ctx.Err(); err != nil { return err }
			}
			image, ok := resolveImageForPage(page, imageReference, imageIndex)
			if !ok { return ErrInvalidOptions }
			if image.SoftMaskObjectNumber != 0 && !addReferences(1) {
				return ErrInvalidOptions
			}
		}
	}
	if objectCount-2 > referenceCount {
		return ErrInvalidOptions
	}
	if imagePayloads != nil {
		if len(referencedImageObjects) != len(imagePayloads) {
			return ErrInvalidOptions
		}
		checked := 0
		for objectNumber := range imagePayloads {
			if checked&255 == 0 && ctx != nil {
				if err := ctx.Err(); err != nil {
					return err
				}
			}
			if _, referenced := referencedImageObjects[objectNumber]; !referenced {
				return ErrInvalidOptions
			}
			checked++
		}
	}
	// Track ownership, not merely whether a number has been seen: only
	// semantically identical image, soft-mask, alpha, font, and ToUnicode
	// objects may be shared. Page and content objects remain strictly unique.
	const (
		pdfObjectExclusive byte = iota + 1
		pdfObjectImage
		pdfObjectSoftMask
		pdfObjectAlpha
		pdfObjectFont
		pdfObjectToUnicode
	)
	owners := make([]byte, objectCount+1)
	fontToUnicode := make(map[int]int)
	fontSerializationKeys := make(map[int]string)
	toUnicodeDigests := make(map[int][32]byte)
	toUnicodePayloads := make(map[int]*pdfToUnicodePayload)
	alphaValues := make(map[int]uint8)
	sharedImageResources := make(map[int]pdfImageResource)
	sharedSoftMasks := make(map[int]pdfImageResource)
	mark := func(number int) error {
		if number < 3 || number > objectCount || owners[number] != 0 {
			return ErrInvalidOptions
		}
		owners[number] = pdfObjectExclusive
		return nil
	}
	markShared := func(number int, kind byte) error {
		if number < 3 || number > objectCount {
			return ErrInvalidOptions
		}
		if owners[number] == 0 {
			owners[number] = kind
			return nil
		}
		if owners[number] != kind || kind == pdfObjectExclusive {
			return ErrInvalidOptions
		}
		return nil
	}
	for pageIndex, page := range resources {
		if ctx != nil && pageIndex&63 == 0 {
			if err := ctx.Err(); err != nil { return err }
		}
		if err := mark(page.pageObject); err != nil {
			return err
		}
		if err := mark(page.contentObject); err != nil {
			return err
		}
		for fontIndex, font := range page.fonts {
			if ctx != nil && fontIndex&255 == 0 {
				if err := ctx.Err(); err != nil { return err }
			}
			if err := markShared(font.object, pdfObjectFont); err != nil {
				return err
			}
			if existing, ok := fontToUnicode[font.object]; ok {
				if existing != font.toUnicodeObject {
					return ErrInvalidOptions
				}
			} else {
				fontToUnicode[font.object] = font.toUnicodeObject
			}
			if existing, ok := fontSerializationKeys[font.object]; ok {
				if existing != font.serializationKey {
					return ErrInvalidOptions
				}
			} else {
				fontSerializationKeys[font.object] = font.serializationKey
			}
			if font.toUnicodeObject != 0 {
				if existing, ok := toUnicodeDigests[font.toUnicodeObject]; ok {
					// A digest is only a lookup accelerator. Confirm the actual
					// CMap payload too before allowing a shared stream object.
					if font.toUnicode == nil {
						return ErrInvalidOptions
					}
					payloadsEqual, compareErr := pdfBytesEqualContext(ctx, toUnicodePayloads[font.toUnicodeObject].payload, font.toUnicode.payload)
					if compareErr != nil { return compareErr }
					if existing != font.toUnicodeDigest || !payloadsEqual {
						return ErrInvalidOptions
					}
				} else {
					toUnicodeDigests[font.toUnicodeObject] = font.toUnicodeDigest
					if font.toUnicode == nil {
						return ErrInvalidOptions
					}
					toUnicodePayloads[font.toUnicodeObject] = font.toUnicode
				}
			}
			if font.toUnicodeObject != 0 {
				if err := markShared(font.toUnicodeObject, pdfObjectToUnicode); err != nil {
					return err
				}
			}
		}
		for alphaIndex, alpha := range page.alphas {
			if ctx != nil && alphaIndex&255 == 0 {
				if err := ctx.Err(); err != nil { return err }
			}
			if err := markShared(alpha.object, pdfObjectAlpha); err != nil {
				return err
			}
			if existing, ok := alphaValues[alpha.object]; ok {
				if existing != alpha.value {
					return ErrInvalidOptions
				}
			} else {
				alphaValues[alpha.object] = alpha.value
			}
		}
		imageReferences := pdfPageImageReferences(page)
		for imageIndex, imageReference := range imageReferences {
			if ctx != nil && imageIndex&255 == 0 {
				if err := ctx.Err(); err != nil { return err }
			}
			image, ok := resolveImageForPage(page, imageReference, imageIndex)
			if !ok { return ErrInvalidOptions }
			// A soft-mask object is the serialized representation of the
			// image's alpha plane. Neither side may exist independently.
			if (len(image.Alpha) == 0) != (image.SoftMaskObjectNumber == 0) {
				return ErrInvalidOptions
			}
			if err := markShared(image.ObjectNumber, pdfObjectImage); err != nil {
				return err
			}
			if existing, ok := sharedImageResources[image.ObjectNumber]; ok {
				rgbEqual, compareErr := pdfBytesEqualContext(ctx, existing.RGB, image.RGB)
				if compareErr != nil { return compareErr }
				grayEqual, compareErr := pdfBytesEqualContext(ctx, existing.Gray, image.Gray)
				if compareErr != nil { return compareErr }
				alphaEqual, compareErr := pdfBytesEqualContext(ctx, existing.Alpha, image.Alpha)
				if compareErr != nil { return compareErr }
				if existing.Width != image.Width ||
					existing.Height != image.Height ||
					existing.ColorSpace != image.ColorSpace ||
					existing.Interpolate != image.Interpolate ||
					!rgbEqual || !grayEqual || !alphaEqual ||
					existing.SoftMaskObjectNumber != image.SoftMaskObjectNumber {
					return ErrInvalidOptions
				}
			} else {
				sharedImageResources[image.ObjectNumber] = image
			}
			if image.SoftMaskObjectNumber != 0 {
				if err := markShared(image.SoftMaskObjectNumber, pdfObjectSoftMask); err != nil {
					return err
				}
				if existing, ok := sharedSoftMasks[image.SoftMaskObjectNumber]; ok {
					alphaEqual, compareErr := pdfBytesEqualContext(ctx, existing.Alpha, image.Alpha)
					if compareErr != nil { return compareErr }
					if existing.Width != image.Width ||
						existing.Height != image.Height ||
						!alphaEqual {
						return ErrInvalidOptions
					}
				} else {
					sharedSoftMasks[image.SoftMaskObjectNumber] = image
				}
			}
		}
	}
	for number := 3; number <= objectCount; number++ {
		if number&255 == 0 && ctx != nil {
			if err := ctx.Err(); err != nil { return err }
		}
		if owners[number] == 0 {
			return ErrInvalidOptions
		}
	}
	return nil
}

// parsePDFPageKidsArray reads the restricted array grammar used by the
// generated page tree: a sequence of generation-zero indirect references.
// PDF whitespace and comments are accepted between tokens; all other values
// are rejected instead of being silently ignored by strings.Fields.
func parsePDFPageKidsArray(body []byte, start int) ([]int, error) {
	return parsePDFPageKidsArrayContext(nil, body, start)
}

func parsePDFPageKidsArrayContext(ctx context.Context, body []byte, start int) ([]int, error) {
	isWhitespace := func(value byte) bool {
		return value == 0 || value == 9 || value == 10 || value == 12 || value == 13 || value == 32
	}
	isDelimiter := func(value byte) bool {
		return isWhitespace(value) || strings.ContainsRune("()<>[]{}/%", rune(value))
	}
	var contextErr error
	skipSpaceAndComments := func(index int) int {
		for index < len(body) {
			if index&4095 == 0 && ctx != nil && contextErr == nil {
				contextErr = ctx.Err()
			}
			if isWhitespace(body[index]) {
				index++
				continue
			}
			if body[index] == '%' {
				for index < len(body) && body[index] != '\r' && body[index] != '\n' {
					if index&4095 == 0 && ctx != nil && contextErr == nil { contextErr = ctx.Err() }
					index++
				}
				continue
			}
			break
		}
		return index
	}
	readToken := func(index int) (string, int, bool) {
		index = skipSpaceAndComments(index)
		if contextErr != nil { return "", index, false }
		if ctx != nil && index&255 == 0 {
			if err := ctx.Err(); err != nil { contextErr = err; return "", index, false }
		}
		if index >= len(body) || isDelimiter(body[index]) {
			return "", index, false
		}
		begin := index
		for index < len(body) && !isDelimiter(body[index]) {
			if index&4095 == 0 && ctx != nil { if err := ctx.Err(); err != nil { contextErr = err; break } }
			index++
		}
		if contextErr != nil { return "", index, false }
		return string(body[begin:index]), index, true
	}
	if ctx != nil { if err := ctx.Err(); err != nil { return nil, err } }
	if start < 0 || start >= len(body) || body[start] != '[' {
		return nil, ErrInvalidOptions
	}
	objects := make([]int, 0, 4)
	for index := start + 1; ; {
		index = skipSpaceAndComments(index)
		if contextErr != nil { return nil, contextErr }
		if len(objects)&255 == 0 && ctx != nil {
			if err := ctx.Err(); err != nil { return nil, err }
		}
		if index >= len(body) {
			return nil, ErrInvalidOptions
		}
		if body[index] == ']' {
			// A closed array must be followed by a valid dictionary key or
			// the enclosing dictionary terminator, never arbitrary bare data.
			next := skipSpaceAndComments(index + 1)
			if contextErr != nil { return nil, contextErr }
			if next < len(body) && body[next] != '/' &&
				!(body[next] == '>' && next+1 < len(body) && body[next+1] == '>') {
				return nil, ErrInvalidOptions
			}
			return objects, nil
		}
		objectToken, next, ok := readToken(index)
		if contextErr != nil { return nil, contextErr }
		if !ok {
			return nil, ErrInvalidOptions
		}
		objectNumber, err := strconv.Atoi(objectToken)
		if err != nil || objectNumber <= 0 {
			return nil, ErrInvalidOptions
		}
		generationToken, next, ok := readToken(next)
		if contextErr != nil { return nil, contextErr }
		if !ok {
			return nil, ErrInvalidOptions
		}
		generation, err := strconv.Atoi(generationToken)
		if err != nil || generation != 0 {
			return nil, ErrInvalidOptions
		}
		referenceToken, next, ok := readToken(next)
		if contextErr != nil { return nil, contextErr }
		if !ok || referenceToken != "R" {
			return nil, ErrInvalidOptions
		}
		objects = append(objects, objectNumber)
		index = next
	}
}

func boolPDFTokenCount(present bool) int {
	if present {
		return 1
	}
	return 0
}

func validatePDFResourceObjectTypes(output []byte, offsets []int, resources []pdfVectorPageResources, xrefOffset int, imagePayloadMaps ...map[int]pdfImageResource) error {
	return validatePDFResourceObjectTypesContext(nil, output, offsets, resources, xrefOffset, imagePayloadMaps...)
}

type pdfObjectExtent struct {
	number int
	start  int
	end    int
	offset int
}

// sortOffset returns the populated ordering coordinate for either a full
// object span (start/end) or a reference-only extent (offset).
func (extent pdfObjectExtent) sortOffset() int {
	if extent.offset != 0 {
		return extent.offset
	}
	return extent.start
}

// sortPDFObjectExtentsContext sorts by physical file offset in place. The
// in-place heapsort keeps memory usage bounded and checks cancellation during
// both heap construction and extraction.
func sortPDFObjectExtentsContext(ctx context.Context, extents []pdfObjectExtent) error {
	operations := 0
	checkContext := func() error {
		operations++
		if operations&255 != 0 || ctx == nil {
			return nil
		}
		return ctx.Err()
	}
	siftDown := func(root, end int) error {
		for {
			child := root*2 + 1
			if child >= end {
				return nil
			}
			if err := checkContext(); err != nil { return err }
			if child+1 < end && extents[child].sortOffset() < extents[child+1].sortOffset() {
				child++
			}
			if extents[root].sortOffset() >= extents[child].sortOffset() {
				return nil
			}
			extents[root], extents[child] = extents[child], extents[root]
			root = child
		}
	}
	for root := len(extents)/2 - 1; root >= 0; root-- {
		if err := siftDown(root, len(extents)); err != nil { return err }
	}
	for end := len(extents)-1; end > 0; end-- {
		if err := checkContext(); err != nil { return err }
		extents[0], extents[end] = extents[end], extents[0]
		if err := siftDown(0, end); err != nil { return err }
	}
	if ctx != nil { return ctx.Err() }
	return nil
}

func validatePDFResourceObjectTypesContext(ctx context.Context, output []byte, offsets []int, resources []pdfVectorPageResources, xrefOffset int, imagePayloadMaps ...map[int]pdfImageResource) (validationErr error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	var imagePayloads map[int]pdfImageResource
	if len(imagePayloadMaps) > 0 { imagePayloads = imagePayloadMaps[0] }
	resolveImageForPage := func(page pdfVectorPageResources, reference pdfImageReference, index int) (pdfImageResource, bool) {
		if imagePayloads != nil {
			image, ok := imagePayloads[reference.ObjectNumber]
			if !ok { return pdfImageResource{}, false }
			image.Name, image.ObjectNumber = reference.Name, reference.ObjectNumber
			return image, true
		}
		if index >= len(page.images) { return pdfImageResource{}, false }
		image := page.images[index]
		image.Name, image.ObjectNumber = reference.Name, reference.ObjectNumber
		return image, true
	}
	var scanContextErr error
	skipTrivia := func(data []byte, index, limit int) int {
		next, err := skipPDFTriviaContext(ctx, data, index, limit)
		if err != nil { scanContextErr = err }
		return next
	}
	parseDirectLength := func(data []byte, index, limit int) (int, int, error) {
		value, next, err := parsePDFDirectLengthContext(ctx, data, index, limit)
		if err != nil && ctx != nil {
			if contextErr := ctx.Err(); contextErr != nil { scanContextErr = contextErr; return 0, next, contextErr }
		}
		return value, next, err
	}
	checkScanContext := func() bool {
		if ctx == nil || scanContextErr != nil {
			return scanContextErr == nil
		}
		// Callers invoke this checkpoint at byte offsets spaced 4 KiB apart.
		// Check every invocation so a single large token cannot defer cancel.
		scanContextErr = ctx.Err()
		return scanContextErr == nil
	}
	validationStage := "initial PDF object table validation"
	defer func() {
		if scanContextErr != nil {
			validationErr = scanContextErr
		}
		if validationErr != nil {
			validationErr = fmt.Errorf("PDF resource validation stage %q: %w", validationStage, validationErr)
		}
	}()
	if len(offsets) < 4 || !validPDFClassicXrefOffset(xrefOffset) || xrefOffset == 0 || xrefOffset > len(output) {
		return ErrInvalidOptions
	}
	// Match complete PDF token sequences rather than dictionary text prefixes.
	// This prevents values such as /Fontish or /CatalogExtra from satisfying
	// checks for /Font or /Catalog.
	isPDFDelimiter := func(value byte) bool {
		return value == 0 || value == ' ' || value == 0x09 || value == 0x0A ||
			value == 0x0C || value == 0x0D ||
			value == '(' || value == ')' || value == '<' || value == '>' ||
			value == '[' || value == ']' || value == '{' || value == '}' ||
			value == '/' || value == '%'
	}
	// isPDFStreamKeywordAt keeps stream-token boundary rules identical for
	// syntax-position checks and stream-data location. Compare the six bytes
	// directly: this helper runs for every lexical candidate during scanning,
	// so avoid constructing a temporary []byte token on that hot path. A slash
	// starts a PDF name, so /stream must never be interpreted as the keyword.
	isPDFStreamKeywordAt := func(body []byte, index int) bool {
		const tokenLength = len("stream")
		if index < 0 || index > len(body)-tokenLength {
			return false
		}
		if body[index] != 's' || body[index+1] != 't' || body[index+2] != 'r' ||
			body[index+3] != 'e' || body[index+4] != 'a' || body[index+5] != 'm' {
			return false
		}
		end := index + tokenLength
		return (index == 0 || (isPDFDelimiter(body[index-1]) && body[index-1] != '/')) &&
			(end == len(body) || isPDFDelimiter(body[end]))
	}
	// newPDFSyntaxPositionScanner creates one incremental lexical scanner
	// per object body. findPDFStreamStart visits candidates in ascending byte
	// order, so retaining the cursor and container depths avoids rescanning
	// the same prefix for every decoy "stream" token.
	newPDFSyntaxPositionScanner := func(body []byte) func(int) bool {
		index := 0
		arrayDepth, dictionaryDepth := 0, 0
		invalid := false
		blockedUntil := -1
		return func(target int) bool {
			// Once a standalone stream token has appeared, later candidates
			// belong to its payload or malformed trailing syntax, not to a
			// second stream operator in the same object body.
			if invalid || target < index || target < 0 || target >= len(body) ||
				(blockedUntil >= 0 && target >= blockedUntil) {
				return false
			}
			for index <= target && index < len(body) {
				if index&4095 == 0 && !checkScanContext() {
					return false
				}
				switch body[index] {
				case '[':
					arrayDepth++
					index++
				case ']':
					if arrayDepth == 0 {
						invalid = true
						return false
					}
					arrayDepth--
					index++
				case '%':
					for index < len(body) && body[index] != '\n' && body[index] != '\r' {
						if index&4095 == 0 && !checkScanContext() {
							return false
						}
						index++
					}
				case ')':
					invalid = true
					return false
				case '(':
					depth := 1
					index++
					for index < len(body) && depth > 0 {
						if index&4095 == 0 && !checkScanContext() {
							return false
						}
						switch body[index] {
						case '\\':
							index++
							if index < len(body) && body[index] == '\r' && index+1 < len(body) && body[index+1] == '\n' {
								index++
							}
						case '(':
							depth++
						case ')':
							depth--
						}
						index++
					}
					if depth != 0 {
						invalid = true
						return false
					}
				case '<':
					if index+1 < len(body) && body[index+1] == '<' {
						dictionaryDepth++
						index += 2
					} else {
						index++
						for index < len(body) && body[index] != '>' {
							if index&4095 == 0 && !checkScanContext() {
								return false
							}
						index++
						}
						if index == len(body) {
							invalid = true
							return false
						}
						index++
					}
				case '>':
					if index+1 < len(body) && body[index+1] == '>' {
						if dictionaryDepth == 0 {
							invalid = true
							return false
						}
						dictionaryDepth--
						index += 2
					} else {
						invalid = true
						return false
					}
				default:
					if index == target {
						if arrayDepth == 0 && dictionaryDepth == 0 && isPDFStreamKeywordAt(body, index) {
							streamEnd := index + len("stream")
							// Only an EOL-terminated stream token can begin a
							// payload. A bare top-level "stream" value followed
							// by other syntax must not hide a later real operator.
							if streamEnd < len(body) && body[streamEnd] == '\r' {
								streamEnd++
								if streamEnd < len(body) && body[streamEnd] == '\n' {
									streamEnd++
								}
								blockedUntil = streamEnd
							} else if streamEnd < len(body) && body[streamEnd] == '\n' {
								blockedUntil = streamEnd + 1
							}
						}
						// A stream keyword inside an array or dictionary is
						// a value, not the object's stream operator.
						index++
						return arrayDepth == 0 && dictionaryDepth == 0
					}
					index++
				}
			}
			// The target was consumed as part of a comment, string, or
			// hexadecimal string rather than appearing in PDF syntax.
			return false
		}
	}
	// newPDFDictionaryKeyPositionScanner walks each object dictionary once.
	// findPDFDictionaryKey visits slash-name candidates in ascending order,
	// so retaining lexical/container state avoids reparsing the same prefix
	// for every repeated key decoy.
	countPDFDictionaryKeys := func(body []byte, key string) int {
		count := 0
		depth, arrayDepth := 0, 0
		// extractPDFDictionary returns the contents between the enclosing
		// delimiters. Treat such a fragment as the dictionary's top level,
		// while ordinary indirect-object bodies begin with an explicit <<.
		first := 0
		for first < len(body) {
			if first&4095 == 0 && !checkScanContext() { return count }
			if body[first] == 0 || body[first] == '\t' || body[first] == '\n' ||
				body[first] == '\f' || body[first] == '\r' || body[first] == ' ' {
				first++
				continue
			}
			if body[first] == '%' {
				for first < len(body) && body[first] != '\n' && body[first] != '\r' {
					if first&4095 == 0 && !checkScanContext() { return count }
					first++
				}
				continue
			}
			break
		}
		if first+1 >= len(body) || body[first] != '<' || body[first+1] != '<' {
			depth = 1
		}
		expectingKey := true
		for index := 0; index < len(body); {
			if index&4095 == 0 && !checkScanContext() { return count }
			switch body[index] {
			case 0, '\t', '\n', '\f', '\r', ' ':
				// PDF whitespace separates a dictionary key from its value.
				// Preserve expectingKey across trivia instead of treating the
				// delimiter as an empty token.
				index++
			case '%':
				for index < len(body) && body[index] != '\n' && body[index] != '\r' {
					if index&4095 == 0 && !checkScanContext() { return count }
					index++
				}
			case '(':
				nesting := 1
				index++
				for index < len(body) && nesting > 0 {
					if index&4095 == 0 && !checkScanContext() { return count }
					switch body[index] {
					case '\\':
						index++
						if index < len(body) && body[index] == '\r' && index+1 < len(body) && body[index+1] == '\n' {
							index++
						}
					case '(':
						nesting++
					case ')':
						nesting--
					}
					index++
				}
				if depth == 1 && arrayDepth == 0 && !expectingKey {
					expectingKey = true
				}
			case '<':
				if index+1 < len(body) && body[index+1] == '<' {
					depth++
					index += 2
				} else {
					index++
					for index < len(body) && body[index] != '>' {
					if index&4095 == 0 && !checkScanContext() { return count }
						index++
					}
					if index < len(body) {
						index++
					}
					if depth == 1 && arrayDepth == 0 && !expectingKey {
						expectingKey = true
					}
				}
			case '>':
				if index+1 < len(body) && body[index+1] == '>' {
					depth--
					index += 2
					if depth <= 0 {
						return count
					}
					if depth == 1 && arrayDepth == 0 && !expectingKey {
						expectingKey = true
					}
				} else {
					index++
				}
			case '[':
				arrayDepth++
				index++
			case ']':
				if arrayDepth > 0 {
					arrayDepth--
				}
				index++
				if depth == 1 && arrayDepth == 0 && !expectingKey {
					expectingKey = true
				}
			case '/':
				start := index + 1
				index++
				for index < len(body) && !isPDFDelimiter(body[index]) {
					index++
				}
				if depth == 1 && arrayDepth == 0 {
					if expectingKey {
						if decoded, valid := decodePDFName(body[start:index]); valid && string(decoded) == key {
							count++
						}
						expectingKey = false
					} else {
						// A name object is the complete value for the
						// preceding key; it is not another dictionary key.
						expectingKey = true
					}
				}
			default:
				if depth == 1 && arrayDepth == 0 && !expectingKey {
					for index < len(body) && !isPDFDelimiter(body[index]) {
						index++
					}
					expectingKey = true
				} else {
					index++
				}
			}
		}
		return count
	}
	newPDFDictionaryKeyPositionScanner := func(body []byte) func(int) bool {
		index := 0
		depth, arrayDepth := 0, 0
		expectingKey := true
		invalid := false
		first := 0
		for first < len(body) {
			if first&4095 == 0 && !checkScanContext() { invalid = true; break }
			value := body[first]
			if value == 0 || value == '\t' || value == '\n' || value == '\f' || value == '\r' || value == ' ' { first++; continue }
			if value == '%' {
				for first < len(body) && body[first] != '\n' && body[first] != '\r' {
					if first&4095 == 0 && !checkScanContext() { invalid = true; break }
					first++
				}
				if invalid { break }
				continue
			}
			break
		}
		index = first
		if !invalid && (first+1 >= len(body) || body[first] != '<' || body[first+1] != '<') { depth = 1 }
		return func(target int) bool {
			if invalid || target < index || target < 0 || target >= len(body) || body[target] != '/' { return false }
			for index <= target && index < len(body) {
				if index&4095 == 0 && !checkScanContext() { invalid = true; return false }
				switch body[index] {
				case 0, '\t', '\n', '\f', '\r', ' ':
					index++
				case '%':
					for index < len(body) && body[index] != '\n' && body[index] != '\r' {
						if index&4095 == 0 && !checkScanContext() { invalid = true; return false }
						index++
					}
				case '(':
					nesting := 1
					index++
					for index < len(body) && nesting > 0 {
						if index&4095 == 0 && !checkScanContext() { invalid = true; return false }
						switch body[index] {
						case '\\':
							index++
							if index < len(body) && body[index] == '\r' && index+1 < len(body) && body[index+1] == '\n' { index++ }
						case '(':
							nesting++
						case ')':
							nesting--
						}
						index++
					}
					if nesting > 0 { invalid = true; return false }
					if depth == 1 && arrayDepth == 0 && !expectingKey { expectingKey = true }
				case '<':
					if index+1 < len(body) && body[index+1] == '<' {
						depth++
						index += 2
					} else {
						index++
						for index < len(body) && body[index] != '>' {
							if index&4095 == 0 && !checkScanContext() { invalid = true; return false }
							index++
						}
						if index == len(body) { invalid = true; return false }
						index++
						if depth == 1 && arrayDepth == 0 && !expectingKey { expectingKey = true }
					}
				case '>':
					if index+1 < len(body) && body[index+1] == '>' {
						if depth == 0 { invalid = true; return false }
						depth--
						index += 2
						if depth == 1 && arrayDepth == 0 && !expectingKey { expectingKey = true }
					} else { invalid = true; return false }
				case '[':
					arrayDepth++
					index++
				case ']':
					if arrayDepth == 0 { invalid = true; return false }
					arrayDepth--
					index++
					if depth == 1 && arrayDepth == 0 && !expectingKey { expectingKey = true }
				case ')':
					invalid = true
					return false
				case '/':
					isTarget := index == target
					isTopLevelKey := depth == 1 && arrayDepth == 0 && expectingKey
					index++
					for index < len(body) && !isPDFDelimiter(body[index]) {
						if index&4095 == 0 && !checkScanContext() { invalid = true; return false }
						index++
					}
					if depth == 1 && arrayDepth == 0 {
						if expectingKey { expectingKey = false } else { expectingKey = true }
					}
					if isTarget { return isTopLevelKey }
				default:
					if depth == 1 && arrayDepth == 0 && !expectingKey {
						for index < len(body) && !isPDFDelimiter(body[index]) {
							if index&4095 == 0 && !checkScanContext() { invalid = true; return false }
							index++
						}
						expectingKey = true
					} else { index++ }
				}
			}
			return false
		}
	}
	findPDFDictionaryKey := func(body []byte, key string) int {
		dictionaryKeyPosition := newPDFDictionaryKeyPositionScanner(body)
		for candidate := 0; candidate < len(body); candidate++ {
			if candidate&4095 == 0 && !checkScanContext() { return -1 }
			if body[candidate] != '/' || candidate > 0 && !isPDFDelimiter(body[candidate-1]) {
				continue
			}
			// Most PDF names are unrelated to the key being searched for.
			// Decode and compare the cheap name token before advancing the
			// structural scanner; unrelated names do not need dictionary work.
			end := candidate + 1
			for end < len(body) && !isPDFDelimiter(body[end]) {
				if end&4095 == 0 && !checkScanContext() { return -1 }
				end++
			}
			if !pdfNameEquals(body[candidate+1:end], key) {
				continue
			}
			if !dictionaryKeyPosition(candidate) {
				continue
			}
			// The incremental scanner has already established that this exact
			// name is a lexical, top-level dictionary key.
			return candidate
		}
		return -1
	}
	findPDFDictionaryValueStart := func(body []byte, key string) (int, bool) {
		keyIndex := findPDFDictionaryKey(body, key)
		if keyIndex < 0 || keyIndex >= len(body) || body[keyIndex] != '/' {
			return 0, false
		}
		nameEnd := keyIndex + 1
		for nameEnd < len(body) && !isPDFDelimiter(body[nameEnd]) {
			nameEnd++
		}
		if nameEnd == keyIndex+1 {
			return 0, false
		}
		if _, valid := decodePDFName(body[keyIndex+1 : nameEnd]); !valid {
			return 0, false
		}
		valueStart := skipTrivia(body, nameEnd, len(body))
		return valueStart, valueStart < len(body)
	}
	// findUniquePDFDictionaryValueStart locates a key's value and rejects
	// duplicate top-level occurrences in one lexical pass. Stream validation
	// previously found /Length and then rescanned the same object to count it.
	findUniquePDFDictionaryValueStart := func(body []byte, key string) (int, bool) {
		dictionaryKeyPosition := newPDFDictionaryKeyPositionScanner(body)
		matches := 0
		valueStart := 0
		for candidate := 0; candidate < len(body); candidate++ {
			if candidate&4095 == 0 && !checkScanContext() {
				return 0, false
			}
			if body[candidate] != '/' || candidate > 0 && !isPDFDelimiter(body[candidate-1]) {
				continue
			}
			nameEnd := candidate + 1
			for nameEnd < len(body) && !isPDFDelimiter(body[nameEnd]) {
				if nameEnd&4095 == 0 && !checkScanContext() {
					return 0, false
				}
				nameEnd++
			}
			if !pdfNameEquals(body[candidate+1:nameEnd], key) || !dictionaryKeyPosition(candidate) {
				continue
			}
			matches++
			if matches > 1 {
				return 0, false
			}
			valueStart = skipTrivia(body, nameEnd, len(body))
		}
		return valueStart, matches == 1 && valueStart < len(body)
	}
	// pdfDictionaryEntryMatches verifies a value against the unique top-level
	// dictionary key. Token matches inside nested dictionaries, arrays, strings,
	// and comments must never satisfy an object's structural validation.
	pdfDictionaryEntryMatches := func(body []byte, key string, expected []string) bool {
		position, found := findUniquePDFDictionaryValueStart(body, key)
		if !found {
			return false
		}
		lastValueEnd := position
		for _, want := range expected {
			if position >= len(body) {
				return false
			}
			start := position
			if body[position] == '/' {
				position++
				for position < len(body) && !isPDFDelimiter(body[position]) {
					position++
				}
			} else {
				for position < len(body) && !isPDFDelimiter(body[position]) {
					position++
				}
			}
			actual := body[start:position]
			if len(actual) > 0 && actual[0] == '/' {
				decoded, valid := decodePDFName(actual[1:])
				if !valid || "/"+string(decoded) != want {
					return false
				}
			} else if string(actual) != want {
				return false
			}
			lastValueEnd = position
			position = skipTrivia(body, position, len(body))
		}
		// Preserve the delimiter immediately adjacent to the final value.
		// In particular, braces are recognized by this parser as token
		// delimiters and must not be lost while skipping intervening trivia.
		if lastValueEnd < len(body) && (body[lastValueEnd] == '{' || body[lastValueEnd] == '}') {
			afterBrace := skipTrivia(body, lastValueEnd+1, len(body))
			if afterBrace == len(body) ||
				(afterBrace+1 < len(body) && body[afterBrace] == '>' && body[afterBrace+1] == '>') {
				return true
			}
			if afterBrace >= len(body) || body[afterBrace] != '/' {
				return false
			}
			keyStart := afterBrace + 1
			keyEnd := keyStart
			for keyEnd < len(body) && !isPDFDelimiter(body[keyEnd]) {
				keyEnd++
			}
			if keyEnd == keyStart {
				return false
			}
			_, validKey := decodePDFName(body[keyStart:keyEnd])
			return validKey
		}
		// A scalar/name/reference value must be followed by the next
		// dictionary key or the dictionary close. Merely seeing whitespace
		// or another delimiter is insufficient: otherwise "/Type /Font true"
		// is accepted as a valid /Type entry with an ignored extra operand.
		next := skipTrivia(body, lastValueEnd, len(body))
		if next >= len(body) || next+1 < len(body) && body[next] == '>' && body[next+1] == '>' {
			return true
		}
		// Keep compatibility with the writer's historical brace delimiters,
		// but still require a real following key or dictionary close.
		if body[next] == '{' || body[next] == '}' {
			next = skipTrivia(body, next+1, len(body))
			if next >= len(body) || next+1 < len(body) && body[next] == '>' && body[next+1] == '>' {
				return true
			}
		}
		if body[next] != '/' {
			return false
		}
		keyStart := next + 1
		keyEnd := keyStart
		for keyEnd < len(body) && !isPDFDelimiter(body[keyEnd]) {
			keyEnd++
		}
		if keyEnd == keyStart {
			return false
		}
		_, validKey := decodePDFName(body[keyStart:keyEnd])
		return validKey
	}
	findPDFLengthIndex := func(body []byte) (int, bool) {
		return findUniquePDFDictionaryValueStart(body, "Length")
	}
	findPDFStreamStart := func(body []byte) (int, bool) {
		streamToken := []byte("stream")
		syntaxPosition := newPDFSyntaxPositionScanner(body)
		for searchFrom := 0; searchFrom <= len(body)-len(streamToken); {
			if !checkScanContext() { return 0, false }
			searchEnd := searchFrom + 64*1024
			if searchEnd > len(body) { searchEnd = len(body) }
			candidate := bytes.Index(body[searchFrom:searchEnd], streamToken)
			if candidate < 0 {
				if searchEnd == len(body) { return 0, false }
				searchFrom = searchEnd - len(streamToken) + 1
				continue
			}
			candidate += searchFrom
			end := candidate + len(streamToken)
			if !isPDFStreamKeywordAt(body, candidate) || !syntaxPosition(candidate) {
				searchFrom = candidate + 1
				continue
			}
			// PDF stream data may begin after CR, LF, or CRLF.
			if end < len(body) && body[end] == '\r' {
				end++
				if end < len(body) && body[end] == '\n' {
					end++
				}
				return end, true
			}
			if end < len(body) && body[end] == '\n' {
				return end + 1, true
			}
			searchFrom = candidate + 1
		}
		return 0, false
	}
	validateStreamLength := func(body []byte) error {
		lengthIndex, lengthFound := findPDFLengthIndex(body)
		// /Length is a top-level stream dictionary key. Nested metadata keys,
		// name values, comments, and string contents are not stream lengths.
		if !lengthFound {
			return ErrInvalidOptions
		}
		streamStart, streamFound := findPDFStreamStart(body)
		if lengthIndex > streamStart || !streamFound {
			return ErrInvalidOptions
		}
		declared, valueEnd, lengthErr := parseDirectLength(body, lengthIndex, streamStart)
		if lengthErr != nil { return ErrInvalidOptions }
		nextToken := skipTrivia(body, valueEnd, streamStart)
		if nextToken < streamStart && body[nextToken] != '/' &&
			!(nextToken+1 < streamStart && body[nextToken] == '>' && body[nextToken+1] == '>') { return ErrInvalidOptions }

		// /Length counts only payload bytes. Require the EOL delimiter
		// and endstream keyword immediately after those bytes. Anchoring
		// the terminator at /Length also permits arbitrary binary payloads
		// that happen to contain the bytes "endstream".
		payloadEnd := streamStart + declared
		if payloadEnd < streamStart || payloadEnd > len(body) {
			return ErrInvalidOptions
		}
		remainder := body[payloadEnd:]
		// PDF end-of-line markers may be CR, LF, or CRLF. Require the
		// endstream keyword to be a complete token, not a valid-looking prefix
		// followed by arbitrary bytes.
		endstreamFollows := func(prefix []byte) bool {
			keywordEnd := len(prefix) + len("endstream")
			return len(remainder) >= keywordEnd &&
				bytes.HasPrefix(remainder, prefix) &&
				bytes.HasPrefix(remainder[len(prefix):], []byte("endstream")) &&
				(keywordEnd == len(remainder) || isPDFDelimiter(remainder[keywordEnd]))
		}
		if endstreamFollows([]byte("\r\n")) ||
			endstreamFollows([]byte("\n")) ||
			endstreamFollows([]byte("\r")) {
			return nil
		}
		// The raster-page writer emits content that already ends in an EOL
		// and places endstream directly at /Length. Accept that representation
		// only when the declared payload itself supplies the required EOL.
		if declared > 1 && countPDFDictionaryKeys(body, "Filter") == 0 &&
			endstreamFollows(nil) &&
			(payloadEnd > streamStart && (body[payloadEnd-1] == '\n' || body[payloadEnd-1] == '\r')) &&
			body[streamStart] != '\n' && body[streamStart] != '\r' {
			return nil
		}
		return ErrInvalidOptions
	}
	// compareFlateStream validates direct-length Flate streams and compares
	// decoded samples without materializing a second full-size byte slice.
	decodeFlateStream := func(body, expected []byte) (int, byte, error) {
		lengthIndex, lengthFound := findPDFLengthIndex(body)
		streamStart, streamFound := findPDFStreamStart(body)
		if !lengthFound || !streamFound || lengthIndex > streamStart {
			return -1, 0, ErrInvalidOptions
		}
		declared, _, lengthErr := parseDirectLength(body, lengthIndex, streamStart)
		if lengthErr != nil { return -1, 0, ErrInvalidOptions }
		start := streamStart
		end := start + declared
		if end < start || end > len(body) {
			return -1, 0, ErrInvalidOptions
		}
		// bytes.Reader implements io.ByteReader, allowing the comparison helper
		// to reject trailing garbage and concatenated zlib members.
		return comparePDFFlateSamplesContext(ctx, body[start:end], expected)
	}
	objectExtents := make([]pdfObjectExtent, 0, len(offsets)-1)
	for number := 1; number < len(offsets); number++ {
		if number&255 == 0 && ctx != nil {
			if err := ctx.Err(); err != nil { return err }
		}
		start := offsets[number]
		if start < 0 || start >= xrefOffset {
			return ErrInvalidOptions
		}
		objectExtents = append(objectExtents, pdfObjectExtent{number: number, start: start})
	}
	// Xref entries are indexed by object number, not physical file order.
	// Derive object boundaries from sorted offsets so validation also works
	// when a legal PDF serializes indirect objects out of numeric order.
	if err := sortPDFObjectExtentsContext(ctx, objectExtents); err != nil {
		return err
	}
	// Object numbers are dense xref indexes (1..len(offsets)-1). Keep
	// their extents in a direct-indexed slice instead of allocating a hash map
	// for every PDF object during structural validation.
	objectExtentByNumber := make([]pdfObjectExtent, len(offsets))
	for index := range objectExtents {
		if index&255 == 0 && ctx != nil {
			if err := ctx.Err(); err != nil { return err }
		}
		extent := &objectExtents[index]
		extent.end = xrefOffset
		if index+1 < len(objectExtents) {
			extent.end = objectExtents[index+1].start
		}
		if extent.end <= extent.start || extent.end > xrefOffset ||
			(index > 0 && objectExtents[index-1].start == extent.start) ||
			extent.number <= 0 || extent.number >= len(objectExtentByNumber) {
			return ErrInvalidOptions
		}
		objectExtentByNumber[extent.number] = *extent
	}
	validationStage = "indirect object extent and body parsing"
	// Resource validation may revisit shared objects (for example, fonts
	// reused by several pages). Cache their immutable body slices so repeated
	// lookups do not redo header and terminator validation.
	// Object numbers are dense and already bounded by the validated xref
	// table. A direct-indexed cache avoids per-entry map buckets and hashing
	// when pages repeatedly reference the same font, CMap, or image object.
	objectBodies := make([][]byte, len(objectExtentByNumber))
	objectBody := func(number int) ([]byte, error) {
		if ctx != nil {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		if number <= 0 || number >= len(objectExtentByNumber) {
			return nil, ErrInvalidOptions
		}
		if body := objectBodies[number]; body != nil {
			return body, nil
		}
		extent := objectExtentByNumber[number]
		if extent.end <= extent.start {
			return nil, ErrInvalidOptions
		}
		body := output[extent.start:extent.end]
		// Build the expected object header in a stack buffer. This path is
		// called repeatedly during resource validation, so avoid allocating a
		// formatted string and a second byte slice for every object number.
		var headerBuffer [32]byte
		header := strconv.AppendInt(headerBuffer[:0], int64(number), 10)
		header = append(header, ' ', '0', ' ', 'o', 'b', 'j', '\n')
		if !bytes.HasPrefix(body, header) {
			return nil, ErrInvalidOptions
		}
		body = body[len(header):]
		// Object boundaries come from the xref offsets. Strip only the
		// actual object terminator at the end of this slice; searching for
		// endobj inside a binary stream payload can truncate valid data.
		if bytes.HasSuffix(body, []byte("\nendobj\n")) {
			body = body[:len(body)-len("\nendobj\n")]
		} else {
			return nil, ErrInvalidOptions
		}
		objectBodies[number] = body
		return body, nil
	}
	validationStage = "catalog dictionary validation"
	catalog, err := objectBody(1)
	if err != nil || countPDFDictionaryKeys(catalog, "Type") != 1 ||
		!pdfDictionaryEntryMatches(catalog, "Type", []string{"/Catalog"}) ||
		countPDFDictionaryKeys(catalog, "Pages") != 1 ||
		!pdfDictionaryEntryMatches(catalog, "Pages", []string{"2", "0", "R"}) {
		return fmt.Errorf("invalid catalog dictionary: %w", ErrInvalidOptions)
	}
	validationStage = "page-tree dictionary validation"
	pageTree, err := objectBody(2)
	if err != nil || countPDFDictionaryKeys(pageTree, "Type") != 1 ||
		!pdfDictionaryEntryMatches(pageTree, "Type", []string{"/Pages"}) ||
		countPDFDictionaryKeys(pageTree, "Kids") != 1 ||
		countPDFDictionaryKeys(pageTree, "Count") != 1 {
		return fmt.Errorf("invalid page-tree dictionary keys: %w", ErrInvalidOptions)
	}
	// The page tree is authoritative: its /Kids array must enumerate every
	// declared page exactly once and in the same order as the page resources.
	kidsStart, kidsFound := findPDFDictionaryValueStart(pageTree, "Kids")
	if !kidsFound {
		return ErrInvalidOptions
	}
	if kidsStart >= len(pageTree) || pageTree[kidsStart] != '[' {
		return fmt.Errorf("page-tree /Kids is not an array: %w", ErrInvalidOptions)
	}
	kidsObjects, kidsErr := parsePDFPageKidsArrayContext(ctx, pageTree, kidsStart)
	if kidsErr != nil || len(kidsObjects) != len(resources) {
		return fmt.Errorf("invalid page-tree /Kids array for %d pages: %w", len(resources), ErrInvalidOptions)
	}
	seenPageObjects := make(map[int]struct{}, len(resources))
	for index, page := range resources {
		if index&63 == 0 && ctx != nil {
			if err := ctx.Err(); err != nil { return err }
		}
		objectNumber := kidsObjects[index]
		if objectNumber != page.pageObject {
			return fmt.Errorf("page-tree /Kids entry %d does not match page object %d: %w", index, page.pageObject, ErrInvalidOptions)
		}
		if _, exists := seenPageObjects[objectNumber]; exists {
			return ErrInvalidOptions
		}
		seenPageObjects[objectNumber] = struct{}{}
	}
	countStart, countFound := findPDFDictionaryValueStart(pageTree, "Count")
	if !countFound {
		return ErrInvalidOptions
	}
	for countStart < len(pageTree) && (pageTree[countStart] == ' ' || pageTree[countStart] == '\t' ||
		pageTree[countStart] == '\r' || pageTree[countStart] == '\n') {
		countStart++
	}
	countEnd := countStart
	for countEnd < len(pageTree) && pageTree[countEnd] >= '0' && pageTree[countEnd] <= '9' {
		countEnd++
	}
	// /Count is a PDF integer token, not a numeric prefix. Reject signs,
	// empty values, and adjacent name/keyword characters such as "1junk".
	countTokenValid := countEnd > countStart &&
		(countEnd == len(pageTree) || isPDFTokenDelimiter(pageTree[countEnd]))
	countTail := skipTrivia(pageTree, countEnd, len(pageTree))
	countValueTerminated := countTail < len(pageTree) &&
		(pageTree[countTail] == '/' || (countTail+1 < len(pageTree) &&
			pageTree[countTail] == '>' && pageTree[countTail+1] == '>'))
	pageCount, parseErr := strconv.Atoi(string(pageTree[countStart:countEnd]))
	if !countTokenValid || !countValueTerminated || parseErr != nil || pageCount != len(resources) {
		return fmt.Errorf("page-tree /Count %q does not match %d pages: %w", string(pageTree[countStart:countEnd]), len(resources), ErrInvalidOptions)
	}
	// Object numbers may be shared by pages only when they represent the
	// same resource role (for example, a font reused on multiple pages).
	// Cross-role aliasing makes the PDF object graph ambiguous.
	validationStage = "indirect object role ownership validation"
	objectRoles := make(map[int]string)
	claimObjectRole := func(object int, role string) error {
		if object <= 0 || object >= len(offsets) {
			return ErrInvalidOptions
		}
		if existing, exists := objectRoles[object]; exists && existing != role {
			return ErrInvalidOptions
		}
		objectRoles[object] = role
		return nil
	}
	if err := claimObjectRole(1, "catalog"); err != nil {
		return err
	}
	if err := claimObjectRole(2, "page-tree"); err != nil {
		return err
	}
	extractPDFDictionary := func(parent []byte, key string) ([]byte, error) {
		// Resolve the unique top-level entry in one lexical pass. Counting
		// the key and then locating it separately rescanned this page object.
		index, valueFound := findUniquePDFDictionaryValueStart(parent, key)
		if !valueFound {
			return nil, ErrInvalidOptions
		}
		if index+2 > len(parent) || !bytes.Equal(parent[index:index+2], []byte("<<")) {
			return nil, ErrInvalidOptions
		}
		start := index + 2
		depth := 1
		arrayDictionaryDepths := make([]int, 0, 4)
		for index = start; index < len(parent); {
			if index&4095 == 0 && ctx != nil {
				if err := ctx.Err(); err != nil { return nil, err }
			}
			switch parent[index] {
			case '%':
				for index < len(parent) && parent[index] != '\n' && parent[index] != '\r' {
					index++
				}
			case '(':
				stringDepth := 1
				stringClosed := false
				index++
				for index < len(parent) && stringDepth > 0 {
					switch parent[index] {
					case '\\':
						if index+1 >= len(parent) {
							return nil, ErrInvalidOptions
						}
						if parent[index+1] == '\r' && index+2 < len(parent) && parent[index+2] == '\n' {
							index += 3
						} else {
							index += 2
						}
					case '(':
						stringDepth++
						index++
					case ')':
						stringDepth--
						index++
						if stringDepth == 0 {
							stringClosed = true
						}
					default:
						index++
					}
				}
				if !stringClosed {
					return nil, ErrInvalidOptions
				}
			case '<':
				if index+1 < len(parent) && parent[index+1] == '<' {
					depth++
					index += 2
				} else {
					index++
					closed := false
					for index < len(parent) {
						value := parent[index]
						if value == '>' {
							index++
							closed = true
							break
						}
						if value == '<' {
							return nil, ErrInvalidOptions
						}
						if (value < '0' || value > '9') &&
							(value < 'A' || value > 'F') &&
							(value < 'a' || value > 'f') &&
							value != 0 && value != '\t' && value != '\n' &&
							value != '\f' && value != '\r' && value != ' ' {
							return nil, ErrInvalidOptions
						}
						index++
					}
					if !closed {
						return nil, ErrInvalidOptions
					}
				}
			case '[':
				arrayDictionaryDepths = append(arrayDictionaryDepths, depth)
				index++
			case ']':
				if len(arrayDictionaryDepths) == 0 {
					return nil, ErrInvalidOptions
				}
				arrayDictionaryDepths = arrayDictionaryDepths[:len(arrayDictionaryDepths)-1]
				index++
			case '>':
				if index+1 < len(parent) && parent[index+1] == '>' {
					if len(arrayDictionaryDepths) > 0 && arrayDictionaryDepths[len(arrayDictionaryDepths)-1] >= depth {
						return nil, ErrInvalidOptions
					}
					depth--
					if depth == 0 {
						return parent[start:index], nil
					}
					index += 2
				} else {
					// A lone closing angle bracket is not a PDF dictionary
					// delimiter. Do not silently skip malformed syntax while
					// extracting a nested resource dictionary.
					return nil, ErrInvalidOptions
				}
			default:
				index++
			}
		}
		return nil, ErrInvalidOptions
	}
	parseResourceDictionary := func(pageBody []byte, category string) (map[string]int, error) {
		keyCount := countPDFDictionaryKeys(pageBody, category)
		if keyCount == 0 {
			return map[string]int{}, nil
		}
		if keyCount != 1 {
			return nil, fmt.Errorf("resource category %s: expected one category key, found %d", category, keyCount)
		}
		// Locate the category key at the resource dictionary's top level.
		// Decode #xx escapes just as the shared dictionary-key scanner does.
		index, valueFound := findPDFDictionaryValueStart(pageBody, strings.TrimPrefix(category, "/"))
		if !valueFound {
			return nil, fmt.Errorf("resource category %s: category key is not in PDF syntax position", category)
		}
		// PDF permits all six whitespace bytes and comments between a
		// dictionary key and its value. Do not use strings.Fields here:
		// form-feed and NUL are legal PDF whitespace as well.
		for index < len(pageBody) {
			value := pageBody[index]
			if value == 0 || value == '\t' || value == '\n' || value == '\f' || value == '\r' || value == ' ' {
				index++
				continue
			}
			if value == '%' {
				for index < len(pageBody) && pageBody[index] != '\n' && pageBody[index] != '\r' {
					index++
				}
				continue
			}
			break
		}
		if index+2 > len(pageBody) || !bytes.Equal(pageBody[index:index+2], []byte("<<")) {
			return nil, fmt.Errorf("resource category %s: expected dictionary value at byte %d", category, index)
		}
		start := index + 2
		depth := 1
		for index = start; index < len(pageBody); {
			if index&4095 == 0 && ctx != nil {
				if err := ctx.Err(); err != nil { return nil, err }
			}
			switch pageBody[index] {
			case '%':
				for index < len(pageBody) && pageBody[index] != '\n' && pageBody[index] != '\r' {
					index++
				}
			case '(':
				stringDepth := 1
				index++
				for index < len(pageBody) && stringDepth > 0 {
					switch pageBody[index] {
					case '\\':
						index += 2
					case '(':
						stringDepth++
						index++
					case ')':
						stringDepth--
						index++
					default:
						index++
					}
				}
			case '<':
				if index+1 < len(pageBody) && pageBody[index+1] == '<' {
					depth++
					index += 2
				} else {
					index++
					for index < len(pageBody) && pageBody[index] != '>' {
						index++
					}
					if index < len(pageBody) {
						index++
					}
				}
			case '>':
				if index+1 < len(pageBody) && pageBody[index+1] == '>' {
					depth--
					if depth == 0 {
						// Resource entries are PDF name/reference tuples. Skip PDF
						// whitespace and comments explicitly; strings.Fields does not
						// implement the complete PDF whitespace/comment rules.
						nextToken := func(position int) (string, int) {
							for position < index {
								value := pageBody[position]
								if value == 0 || value == '\t' || value == '\n' ||
									value == '\f' || value == '\r' || value == ' ' {
									position++
									continue
								}
								if value == '%' {
									for position < index && pageBody[position] != '\n' && pageBody[position] != '\r' {
										position++
									}
									continue
								}
								break
							}
							if position >= index {
								return "", position
							}
							tokenStart := position
							if pageBody[position] == '/' {
								position++
								for position < index && !isPDFDelimiter(pageBody[position]) {
									position++
								}
								return string(pageBody[tokenStart:position]), position
							}
							for position < index && !isPDFDelimiter(pageBody[position]) {
								position++
							}
							if position == tokenStart {
								return string(pageBody[position : position+1]), position + 1
							}
							return string(pageBody[tokenStart:position]), position
						}
						entries := make(map[string]int)
						position := start
						for position < index {
							name, next := nextToken(position)
							position = next
							// Trailing PDF whitespace/comments are not resource
							// entries. nextToken consumes them and returns an empty
							// token when the dictionary body is exhausted.
							if name == "" {
								break
							}
							if len(name) < 2 || name[0] != '/' || !validPDFImageResourceName(name[1:]) {
								return nil, fmt.Errorf("resource category %s: invalid resource name %q", category, name)
							}
							objectToken, next := nextToken(position)
							position = next
							generationToken, next := nextToken(position)
							position = next
							referenceToken, next := nextToken(position)
							position = next
							if objectToken == "" || generationToken != "0" || referenceToken != "R" {
								return nil, fmt.Errorf("resource category %s entry %s: expected indirect reference, got %q %q %q", category, name, objectToken, generationToken, referenceToken)
							}
							objectNumber, parseErr := strconv.Atoi(objectToken)
							if parseErr != nil || objectNumber <= 0 {
								return nil, fmt.Errorf("resource category %s entry %s: invalid object number %q", category, name, objectToken)
							}
							if _, exists := entries[name[1:]]; exists {
								return nil, fmt.Errorf("resource category %s: duplicate resource name %s", category, name)
							}
							entries[name[1:]] = objectNumber
						}
						return entries, nil
					}
					index += 2
				} else {
					index++
				}
			default:
				index++
			}
		}
		return nil, ErrInvalidOptions
	}
	validationStage = "page resource and object-role validation"
	for _, page := range resources {
		if ctx != nil {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		if err := claimObjectRole(page.pageObject, "page"); err != nil {
			return err
		}
		if err := claimObjectRole(page.contentObject, "content"); err != nil {
			return err
		}
		fontNames := make(map[string]struct{}, len(page.fonts))
		for _, font := range page.fonts {
			if ctx != nil {
				if err := ctx.Err(); err != nil {
					return err
				}
			}
			if err := claimObjectRole(font.object, "font"); err != nil {
				return err
			}
			if font.toUnicodeObject != 0 {
				if err := claimObjectRole(font.toUnicodeObject, "to-unicode"); err != nil {
					return err
				}
			}
			if !validPDFImageResourceName(font.name) {
				return ErrInvalidOptions
			}
			if _, exists := fontNames[font.name]; exists {
				return ErrInvalidOptions
			}
			fontNames[font.name] = struct{}{}
		}
		alphaValues := make(map[uint8]struct{}, len(page.alphas))
		for _, alpha := range page.alphas {
			if ctx != nil {
				if err := ctx.Err(); err != nil {
					return err
				}
			}
			if err := claimObjectRole(alpha.object, "ext-gstate"); err != nil {
				return err
			}
			if _, exists := alphaValues[alpha.value]; exists {
				return ErrInvalidOptions
			}
			alphaValues[alpha.value] = struct{}{}
		}
		imageReferences := pdfPageImageReferences(page)
		imageNames := make(map[string]struct{}, len(imageReferences))
		for imageIndex, image := range imageReferences {
			if ctx != nil {
				if err := ctx.Err(); err != nil {
					return err
				}
			}
			if err := claimObjectRole(image.ObjectNumber, "image"); err != nil {
				return err
			}
			payload, ok := resolveImageForPage(page, image, imageIndex)
			if !ok {
				return fmt.Errorf("page %d image object %d has no canonical payload: %w", page.pageObject, image.ObjectNumber, ErrInvalidOptions)
			}
			if payload.SoftMaskObjectNumber != 0 {
				if err := claimObjectRole(payload.SoftMaskObjectNumber, "soft-mask"); err != nil {
					return err
				}
			}
			if !validPDFImageResourceName(image.Name) {
				return ErrInvalidOptions
			}
			if _, exists := imageNames[image.Name]; exists {
				return ErrInvalidOptions
			}
			imageNames[image.Name] = struct{}{}
		}
		validationStage = fmt.Sprintf("page %d dictionary validation", page.pageObject)
		body, err := objectBody(page.pageObject)
		if err != nil {
			return fmt.Errorf("read page dictionary for page object %d: %w", page.pageObject, ErrInvalidOptions)
		}
		pageTypeToken := pdfDictionaryEntryMatches(body, "Type", []string{"/Page"})
		pageParentToken := pdfDictionaryEntryMatches(body, "Parent", []string{"2", "0", "R"})
		pageContentsToken := pdfDictionaryEntryMatches(body, "Contents", []string{strconv.Itoa(page.contentObject), "0", "R"})
		if !pageTypeToken || !pageParentToken || !pageContentsToken {
			return fmt.Errorf("invalid page dictionary for page object %d (Type valid=%t, Parent valid=%t, Contents valid=%t): %w",
				page.pageObject, pageTypeToken, pageParentToken, pageContentsToken, ErrInvalidOptions)
		}
		resourceBody, scopeErr := extractPDFDictionary(body, "Resources")
		if scopeErr != nil {
			return fmt.Errorf("page %d: extract /Resources dictionary: %w", page.pageObject, scopeErr)
		}
		// Parse all three resource categories from one extracted dictionary.
		// extractPDFDictionary returns the bytes inside the delimiters, so
		// restore them once and share the immutable byte slice.
		resourceDictionary := make([]byte, 0, len(resourceBody)+4)
		resourceDictionary = append(resourceDictionary, '<', '<')
		resourceDictionary = append(resourceDictionary, resourceBody...)
		resourceDictionary = append(resourceDictionary, '>', '>')

		validationStage = fmt.Sprintf("page %d Font resource dictionary validation", page.pageObject)
		fontEntries, err := parseResourceDictionary(resourceDictionary, "Font")
		if err != nil {
			return fmt.Errorf("parse page %d /Font resources: %w", page.pageObject, err)
		}
		if len(fontEntries) != len(page.fonts) {
			return fmt.Errorf("page %d /Font resource count %d does not match expected %d: %w", page.pageObject, len(fontEntries), len(page.fonts), ErrInvalidOptions)
		}
		for _, font := range page.fonts {
			if ctx != nil {
				if err := ctx.Err(); err != nil {
					return err
				}
			}
			actualObject, exists := fontEntries[font.name]
			if !exists || actualObject != font.object {
				return fmt.Errorf("page %d /Font entry /%s resolves to object %d (present=%t), expected object %d: %w", page.pageObject, font.name, actualObject, exists, font.object, ErrInvalidOptions)
			}
		}
		validationStage = fmt.Sprintf("page %d ExtGState resource dictionary validation", page.pageObject)
		alphaEntries, err := parseResourceDictionary(resourceDictionary, "ExtGState")
		if err != nil {
			return fmt.Errorf("parse page %d /ExtGState resources: %w", page.pageObject, err)
		}
		if len(alphaEntries) != len(page.alphas) {
			return fmt.Errorf("page %d /ExtGState resource count %d does not match expected %d: %w", page.pageObject, len(alphaEntries), len(page.alphas), ErrInvalidOptions)
		}
		for _, alpha := range page.alphas {
			if ctx != nil {
				if err := ctx.Err(); err != nil {
					return err
				}
			}
			name := fmt.Sprintf("GS%03d", alpha.value)
			actualObject, exists := alphaEntries[name]
			if !exists || actualObject != alpha.object {
				return fmt.Errorf("page %d /ExtGState entry /%s resolves to object %d (present=%t), expected object %d: %w", page.pageObject, name, actualObject, exists, alpha.object, ErrInvalidOptions)
			}
		}
		validationStage = fmt.Sprintf("page %d XObject resource dictionary validation", page.pageObject)
		imageEntries, err := parseResourceDictionary(resourceDictionary, "XObject")
		if err != nil {
			return fmt.Errorf("parse page %d /XObject resources: %w", page.pageObject, err)
		}
		if len(imageEntries) != len(imageReferences) {
			return fmt.Errorf("page %d /XObject resource count %d does not match expected %d: %w", page.pageObject, len(imageEntries), len(imageReferences), ErrInvalidOptions)
		}
		for _, image := range imageReferences {
			actualObject, exists := imageEntries[image.Name]
			if !exists || actualObject != image.ObjectNumber {
				return fmt.Errorf("page %d /XObject entry /%s resolves to object %d (present=%t), expected object %d: %w",
					page.pageObject, image.Name, actualObject, exists, image.ObjectNumber, ErrInvalidOptions)
			}
		}
		validationStage = fmt.Sprintf("page %d ColorSpace resource dictionary validation", page.pageObject)
		colorSpaceResources := make(map[string]string)
		colorSpaceDefinitions := make(map[string]pdfColorSpaceDefinition)
		colorSpaceKeyCount := countPDFDictionaryKeys(resourceDictionary, "ColorSpace")
		if colorSpaceKeyCount > 1 { return fmt.Errorf("page %d has duplicate /ColorSpace resource dictionaries: %w", page.pageObject, ErrInvalidOptions) }
		if colorSpaceKeyCount == 1 {
			colorSpaceDictionary, colorSpaceErr := extractPDFDictionary(resourceDictionary, "ColorSpace")
			if colorSpaceErr != nil { return fmt.Errorf("page %d: extract /ColorSpace resources: %w", page.pageObject, ErrInvalidOptions) }
			colorSpaceResources, colorSpaceDefinitions, colorSpaceErr = parsePDFColorSpaceResourceDefinitionsWithResolverContext(ctx, colorSpaceDictionary, func(number, generation int) ([]byte, error) {
				if generation != 0 { return nil, ErrInvalidOptions }
				return objectBody(number)
			})
			if colorSpaceErr != nil { return fmt.Errorf("page %d: parse /ColorSpace resources: %w", page.pageObject, ErrInvalidOptions) }
			for _, definition := range colorSpaceDefinitions {
				if definition.attributeObject != 0 {
					if err := claimObjectRole(definition.attributeObject, "devicen-attributes"); err != nil {
						return fmt.Errorf("page %d DeviceN attributes object %d conflicts with another object role: %w", page.pageObject, definition.attributeObject, ErrInvalidOptions)
					}
				}
				if definition.colorantsObject != 0 {
					if err := claimObjectRole(definition.colorantsObject, "devicen-colorants"); err != nil {
						return fmt.Errorf("page %d DeviceN Colorants object %d conflicts with another object role: %w", page.pageObject, definition.colorantsObject, ErrInvalidOptions)
					}
				}
				if definition.functionObject == 0 { continue }
				// Tint transforms are PDF function objects with their own role.
				// Prevent a color-space resource from aliasing a page, content,
				// font, image, or other incompatible object-table entry.
				if err := claimObjectRole(definition.functionObject, "tint-function"); err != nil {
					return fmt.Errorf("page %d color-space tint function object %d conflicts with another object role: %w", page.pageObject, definition.functionObject, ErrInvalidOptions)
				}
				functionBody, functionErr := objectBody(definition.functionObject)
				if functionErr != nil || validatePDFTintFunctionObjectGraphContext(ctx, functionBody, definition.alternateComponents, func(number,generation int)([]byte,error){if generation!=0{return nil,ErrInvalidOptions};return objectBody(number)}, definition.components) != nil {
					return fmt.Errorf("page %d color-space tint function object %d is missing or malformed: %w", page.pageObject, definition.functionObject, ErrInvalidOptions)
				}
				for _, nested := range definition.attributeFunctions {
					if err := claimObjectRole(nested.functionObject, "tint-function"); err != nil {
						return fmt.Errorf("page %d Colorants tint function object %d conflicts with another object role: %w", page.pageObject, nested.functionObject, ErrInvalidOptions)
					}
					nestedBody, nestedErr := objectBody(nested.functionObject)
					if nestedErr != nil || validatePDFTintFunctionObjectGraphContext(ctx, nestedBody, nested.alternateComponents, func(number, generation int) ([]byte, error) {
						if generation != 0 { return nil, ErrInvalidOptions }
						return objectBody(number)
					}, nested.components) != nil {
						return fmt.Errorf("page %d Colorants tint function object %d is missing or malformed: %w", page.pageObject, nested.functionObject, ErrInvalidOptions)
					}
				}
			}
		}
		validationStage = fmt.Sprintf("page %d content stream validation", page.pageObject)
		content, err := objectBody(page.contentObject)
		if err != nil || validateStreamLength(content) != nil || countPDFDictionaryKeys(content, "Filter") != 0 {
			return fmt.Errorf("page %d content stream is invalid or uses an unsupported filter: %w", page.pageObject, ErrInvalidOptions)
		}
		contentLengthIndex, lengthFound := findPDFLengthIndex(content)
		contentStreamStart, streamFound := findPDFStreamStart(content)
		if !lengthFound || !streamFound || contentLengthIndex > contentStreamStart {
			return fmt.Errorf("page %d content stream has no direct payload boundary: %w", page.pageObject, ErrInvalidOptions)
		}
		contentLength, _, lengthErr := parseDirectLength(content, contentLengthIndex, contentStreamStart)
		contentPayloadEnd := contentStreamStart + contentLength
		if lengthErr != nil || contentPayloadEnd < contentStreamStart || contentPayloadEnd > len(content) {
			return fmt.Errorf("page %d content stream has an invalid payload length: %w", page.pageObject, ErrInvalidOptions)
		}
		contentTokens, tokenErr := pdfContentTokensModeContext(ctx, content[contentStreamStart:contentPayloadEnd], true)
		if tokenErr != nil {
			return fmt.Errorf("tokenize page %d content stream: %w", page.pageObject, tokenErr)
		}
		if err := validatePDFContentObjectNestingContext(ctx, contentTokens, colorSpaceResources, colorSpaceDefinitions); err != nil {
			return fmt.Errorf("page %d content stream has unbalanced graphics-state or text-object operators: %w", page.pageObject, err)
		}
		fontResources := make(map[string]pdfFontResource, len(page.fonts))
		for _, font := range page.fonts {
			if ctx != nil {
				if err := ctx.Err(); err != nil {
					return err
				}
			}
			fontResources[font.name] = pdfFontResource{}
		}
		if err := validatePDFFontReferenceTokensContext(ctx, contentTokens, fontResources); err != nil {
			return fmt.Errorf("page %d content references an unavailable font resource: %w", page.pageObject, ErrInvalidOptions)
		}
		if err := validatePDFImageReferenceTokenNamesContext(ctx, contentTokens, imageNames); err != nil {
			return fmt.Errorf("page %d content references an unavailable XObject resource: %w", page.pageObject, ErrInvalidOptions)
		}
		if err := validatePDFAlphaReferenceTokensContext(ctx, contentTokens); err != nil {
			return fmt.Errorf("page %d content contains an invalid ExtGState reference: %w", page.pageObject, ErrInvalidOptions)
		}
		alphaNames := make(map[string]struct{}, len(page.alphas))
		for _, alpha := range page.alphas {
			if ctx != nil {
				if err := ctx.Err(); err != nil {
					return err
				}
			}
			alphaNames[fmt.Sprintf("GS%03d", alpha.value)] = struct{}{}
		}
		for tokenIndex, token := range contentTokens {
			if ctx != nil && tokenIndex&255 == 0 {
				if err := ctx.Err(); err != nil {
					return err
				}
			}
			if token != "gs" {
				continue
			}
			if tokenIndex == 0 || !strings.HasPrefix(contentTokens[tokenIndex-1], "/") {
				return fmt.Errorf("page %d content has a gs operator without a resource name: %w", page.pageObject, ErrInvalidOptions)
			}
			name := strings.TrimPrefix(contentTokens[tokenIndex-1], "/")
			if _, exists := alphaNames[name]; !exists {
				return fmt.Errorf("page %d content references missing ExtGState resource /%s: %w", page.pageObject, name, ErrInvalidOptions)
			}
		}
		validationStage = fmt.Sprintf("page %d font object validation", page.pageObject)
		for _, font := range page.fonts {
			if ctx != nil {
				if err := ctx.Err(); err != nil {
					return err
				}
			}
			fontBody, err := objectBody(font.object)
			if err != nil {
				return fmt.Errorf("read font object %d: %w", font.object, err)
			}
			// Match only unique keys at the font dictionary's own level.
			// Nested dictionaries such as /Encoding may declare their own /Type,
			// while duplicate top-level entries remain malformed.
			fontTypeValid := pdfDictionaryEntryMatches(fontBody, "Type", []string{"/Font"})
			fontSubtypeValid := pdfDictionaryEntryMatches(fontBody, "Subtype", []string{"/Type1"})
			baseFontStart, baseFontFound := findUniquePDFDictionaryValueStart(fontBody, "BaseFont")
			baseFontValid := false
			if baseFontFound && baseFontStart < len(fontBody) && fontBody[baseFontStart] == '/' {
				baseFontEnd := baseFontStart + 1
				for baseFontEnd < len(fontBody) && !isPDFDelimiter(fontBody[baseFontEnd]) {
					baseFontEnd++
				}
				decodedBaseFont, validName := decodePDFName(fontBody[baseFontStart+1 : baseFontEnd])
				baseFontValid = validName && baseFontEnd > baseFontStart+1 &&
					font.baseFont != "" && bytes.Equal(decodedBaseFont, []byte(font.baseFont))
			}
			if !fontTypeValid || !fontSubtypeValid || !baseFontValid {
				return fmt.Errorf("font object %d has invalid or non-unique Type1 font dictionary entries (Type valid=%t, Subtype valid=%t, BaseFont matches-expected=%t): %w",
					font.object, fontTypeValid, fontSubtypeValid, baseFontValid, ErrInvalidOptions)
			}
			encodingStart, encodingFound := findUniquePDFDictionaryValueStart(fontBody, "Encoding")
			encodingValid := false
			if encodingFound && encodingStart < len(fontBody) {
				if !font.encodingSet {
					encodingValid = pdfDictionaryEntryMatches(fontBody, "Encoding", []string{"/StandardEncoding"})
				} else if encodingStart+2 <= len(fontBody) && bytes.Equal(fontBody[encodingStart:encodingStart+2], []byte("<<")) {
					encodingBody, encodingErr := extractPDFDictionary(fontBody, "Encoding")
					expectedEncodingBody := " /Type /Encoding /BaseEncoding /StandardEncoding /Differences " + pdfDifferencesForFont(font.encoding, font.baseFont) + " "
					encodingValid = encodingErr == nil && bytes.Equal(bytes.TrimSpace(encodingBody), []byte(strings.TrimSpace(expectedEncodingBody)))
				}
			}
			if !encodingValid {
				return fmt.Errorf("font object %d has an invalid or non-unique top-level /Encoding entry, encoding matches allocated resource=%t: %w",
					font.object, encodingValid, ErrInvalidOptions)
			}
			if font.toUnicodeObject != 0 {
				toUnicodeReferenceValid := pdfDictionaryEntryMatches(fontBody, "ToUnicode", []string{strconv.Itoa(font.toUnicodeObject), "0", "R"})
				if !toUnicodeReferenceValid {
					return fmt.Errorf("font object %d has an invalid or non-unique /ToUnicode reference to object %d: %w",
						font.object, font.toUnicodeObject, ErrInvalidOptions)
				}
				cmap, err := objectBody(font.toUnicodeObject)
				if err != nil {
					return fmt.Errorf("read font object %d ToUnicode object %d: %w", font.object, font.toUnicodeObject, err)
				}
				lengthKeys := countPDFDictionaryKeys(cmap, "Length")
				streamPresent := bytes.Contains(cmap, []byte("stream"))
				streamErr := validateStreamLength(cmap)
				if lengthKeys != 1 || !streamPresent || streamErr != nil {
					return fmt.Errorf("font object %d ToUnicode object %d has %d /Length keys (want 1), stream marker present=%t, stream validation error=%v: %w",
						font.object, font.toUnicodeObject, lengthKeys, streamPresent, streamErr, ErrInvalidOptions)
				}
				// A valid /Length and endstream boundary do not prove that the
				// referenced CMap is the one allocated for this font. Compare
				// the exact uncompressed stream payload with the expected bytes
				// captured during serialization to reject same-length tampering
				// and accidental cross-font CMap substitutions.
				streamStart, found := findPDFStreamStart(cmap)
				if !found {
					return fmt.Errorf("font object %d ToUnicode object %d has no stream payload: %w", font.object, font.toUnicodeObject, ErrInvalidOptions)
				}
				lengthIndex, lengthFound := findPDFLengthIndex(cmap)
				if !lengthFound {
					return fmt.Errorf("font object %d ToUnicode object %d has no direct /Length: %w", font.object, font.toUnicodeObject, ErrInvalidOptions)
				}
				declared, _, lengthErr := parseDirectLength(cmap, lengthIndex, streamStart)
				payloadEnd := streamStart + declared
				if lengthErr != nil || payloadEnd < streamStart || payloadEnd > len(cmap) {
					return fmt.Errorf("font object %d ToUnicode object %d payload does not match its allocated CMap: %w", font.object, font.toUnicodeObject, ErrInvalidOptions)
				}
				if font.toUnicode == nil {
					return fmt.Errorf("font object %d ToUnicode object %d has no canonical payload: %w", font.object, font.toUnicodeObject, ErrInvalidOptions)
				}
				cmapMatches, compareErr := pdfBytesEqualContext(ctx, cmap[streamStart:payloadEnd], font.toUnicode.payload)
				if compareErr != nil {
					return compareErr
				}
				if !cmapMatches {
					return fmt.Errorf("font object %d ToUnicode object %d payload does not match its allocated CMap: %w", font.object, font.toUnicodeObject, ErrInvalidOptions)
				}
			} else if countPDFDictionaryKeys(fontBody, "ToUnicode") != 0 {
				return fmt.Errorf("font object %d has an unexpected top-level /ToUnicode key: %w", font.object, ErrInvalidOptions)
			}
		}
		validationStage = fmt.Sprintf("page %d ExtGState object validation", page.pageObject)
		for _, alpha := range page.alphas {
			if ctx != nil {
				if err := ctx.Err(); err != nil {
					return err
				}
			}
			body, err := objectBody(alpha.object)
			value := float64(alpha.value) / 255
			expectedOpacity := fmt.Sprintf("%.6f", value)
			if err != nil ||
				!pdfDictionaryEntryMatches(body, "Type", []string{"/ExtGState"}) ||
				!pdfDictionaryEntryMatches(body, "ca", []string{expectedOpacity}) ||
				!pdfDictionaryEntryMatches(body, "CA", []string{expectedOpacity}) {
				return fmt.Errorf("ExtGState object %d does not encode expected fill/stroke opacity %s: %w",
					alpha.object, expectedOpacity, ErrInvalidOptions)
			}
		}
		validationStage = fmt.Sprintf("page %d image object validation", page.pageObject)
		for imageIndex, imageReference := range imageReferences {
			if ctx != nil {
				if err := ctx.Err(); err != nil {
					return err
				}
			}
			image, ok := resolveImageForPage(page, imageReference, imageIndex)
			if !ok { return fmt.Errorf("page %d image object %d has no canonical payload: %w", page.pageObject, imageReference.ObjectNumber, ErrInvalidOptions) }
			sourceSamples := image.RGB
			colorSpace := "/DeviceRGB"
			if image.ColorSpace == graphics.ImageColorSpaceGray {
				sourceSamples = image.Gray
				colorSpace = "/DeviceGray"
			}
			// Dictionary dimensions and a matching compressed byte stream are
			// not sufficient: the payload must contain exactly one sample per
			// pixel component, and an optional soft mask exactly one per pixel.
			maxInt := int(^uint(0) >> 1)
			if image.Width <= 0 || image.Height <= 0 || image.Width > maxInt/image.Height {
				return fmt.Errorf("image object %d has invalid dimensions %dx%d: %w",
					image.ObjectNumber, image.Width, image.Height, ErrInvalidOptions)
			}
			pixelCount := image.Width * image.Height
			components := 3
			if image.ColorSpace == graphics.ImageColorSpaceGray {
				components = 1
			}
			if pixelCount > maxInt/components || len(sourceSamples) != pixelCount*components {
				return fmt.Errorf("image object %d has %d color samples for %dx%d pixels with %d components: %w",
					image.ObjectNumber, len(sourceSamples), image.Width, image.Height, components, ErrInvalidOptions)
			}
			if len(image.Alpha) != 0 && len(image.Alpha) != pixelCount {
				return fmt.Errorf("image object %d has %d alpha samples for %d pixels: %w",
					image.ObjectNumber, len(image.Alpha), pixelCount, ErrInvalidOptions)
			}
			body, err := objectBody(image.ObjectNumber)
			if err != nil ||
				countPDFDictionaryKeys(body, "Decode") != 0 ||
				countPDFDictionaryKeys(body, "DecodeParms") != 0 ||
				countPDFDictionaryKeys(body, "Mask") != 0 ||
				countPDFDictionaryKeys(body, "Interpolate") != boolPDFKeyCount(image.Interpolate) ||
				(image.Interpolate && !pdfDictionaryEntryMatches(body, "Interpolate", []string{"true"})) ||
				countPDFDictionaryKeys(body, "Intent") != 0 ||
				countPDFDictionaryKeys(body, "Alternates") != 0 ||
				countPDFDictionaryKeys(body, "OPI") != 0 ||
				!pdfDictionaryEntryMatches(body, "Type", []string{"/XObject"}) ||
				!pdfDictionaryEntryMatches(body, "Subtype", []string{"/Image"}) ||
				!pdfDictionaryEntryMatches(body, "Width", []string{strconv.Itoa(image.Width)}) ||
				!pdfDictionaryEntryMatches(body, "Height", []string{strconv.Itoa(image.Height)}) ||
				!pdfDictionaryEntryMatches(body, "ColorSpace", []string{colorSpace}) ||
				!pdfDictionaryEntryMatches(body, "BitsPerComponent", []string{"8"}) ||
				!pdfDictionaryEntryMatches(body, "Filter", []string{"/FlateDecode"}) ||
				validateStreamLength(body) != nil {
				return ErrInvalidOptions
			}
			mismatch, decodedByte, decodeErr := decodeFlateStream(body, sourceSamples)
			if decodeErr != nil {
				if ctx != nil {
					if contextErr := ctx.Err(); contextErr != nil { return contextErr }
				}
				return fmt.Errorf("image object %d decoded samples: %v: %w", image.ObjectNumber, decodeErr, ErrInvalidOptions)
			}
			if mismatch >= 0 {
				expectedByte := sourceSamples[mismatch]
				return fmt.Errorf("image object %d decoded samples do not match source samples (%d bytes, first mismatch at byte %d: decoded=%02x source=%02x): %w",
					image.ObjectNumber, len(sourceSamples), mismatch, decodedByte, expectedByte, ErrInvalidOptions)
			}
			if image.SoftMaskObjectNumber != 0 {
				if !pdfDictionaryEntryMatches(body, "SMask", []string{strconv.Itoa(image.SoftMaskObjectNumber), "0", "R"}) {
					return fmt.Errorf("image object %d has an invalid or non-unique /SMask reference to object %d: %w",
						image.ObjectNumber, image.SoftMaskObjectNumber, ErrInvalidOptions)
				}
				mask, err := objectBody(image.SoftMaskObjectNumber)
				if err != nil {
					return fmt.Errorf("read image object %d soft-mask object %d: %w",
						image.ObjectNumber, image.SoftMaskObjectNumber, err)
				}
				maskTypeValid := pdfDictionaryEntryMatches(mask, "Type", []string{"/XObject"})
				maskSubtypeValid := pdfDictionaryEntryMatches(mask, "Subtype", []string{"/Image"})
				maskDecodeKeys := countPDFDictionaryKeys(mask, "Decode")
				maskDecodeParmsKeys := countPDFDictionaryKeys(mask, "DecodeParms")
				maskExplicitMaskKeys := countPDFDictionaryKeys(mask, "Mask")
				maskSoftMaskKeys := countPDFDictionaryKeys(mask, "SMask")
				maskInterpolateKeys := countPDFDictionaryKeys(mask, "Interpolate")
				maskIntentKeys := countPDFDictionaryKeys(mask, "Intent")
				maskMatteKeys := countPDFDictionaryKeys(mask, "Matte")
				maskImageMaskKeys := countPDFDictionaryKeys(mask, "ImageMask")
				maskSMaskInDataKeys := countPDFDictionaryKeys(mask, "SMaskInData")
				maskAlternatesKeys := countPDFDictionaryKeys(mask, "Alternates")
				maskNameKeys := countPDFDictionaryKeys(mask, "Name")
				maskOptionalContentKeys := countPDFDictionaryKeys(mask, "OC")
				maskMetadataKeys := countPDFDictionaryKeys(mask, "Metadata")
				maskOPIKeys := countPDFDictionaryKeys(mask, "OPI")
				maskColorSpaceValid := pdfDictionaryEntryMatches(mask, "ColorSpace", []string{"/DeviceGray"})
				maskBitsValid := pdfDictionaryEntryMatches(mask, "BitsPerComponent", []string{"8"})
				maskFilterValid := pdfDictionaryEntryMatches(mask, "Filter", []string{"/FlateDecode"})
				maskDimensionsValid := pdfDictionaryEntryMatches(mask, "Width", []string{strconv.Itoa(image.Width)}) &&
					pdfDictionaryEntryMatches(mask, "Height", []string{strconv.Itoa(image.Height)})
				maskStreamErr := validateStreamLength(mask)
				if !maskTypeValid || !maskSubtypeValid ||
					maskDecodeKeys != 0 || maskDecodeParmsKeys != 0 || maskExplicitMaskKeys != 0 ||
					maskSoftMaskKeys != 0 || maskInterpolateKeys != 0 || maskIntentKeys != 0 || maskMatteKeys != 0 ||
					maskImageMaskKeys != 0 || maskSMaskInDataKeys != 0 || maskAlternatesKeys != 0 ||
					maskNameKeys != 0 || maskOptionalContentKeys != 0 || maskMetadataKeys != 0 || maskOPIKeys != 0 ||
					!maskColorSpaceValid || !maskBitsValid || !maskFilterValid || !maskDimensionsValid || maskStreamErr != nil {
					return fmt.Errorf("image object %d soft-mask object %d is invalid (Type valid=%t, Subtype valid=%t, DeviceGray=%t, 8-bit=%t, FlateDecode=%t, dimensions=%t, stream error=%v): %w",
						image.ObjectNumber, image.SoftMaskObjectNumber, maskTypeValid,
						maskSubtypeValid, maskColorSpaceValid, maskBitsValid,
						maskFilterValid, maskDimensionsValid, maskStreamErr, ErrInvalidOptions)
				}
				maskMismatch, _, maskDecodeErr := decodeFlateStream(mask, image.Alpha)
				if maskDecodeErr != nil {
					if ctx != nil {
						if contextErr := ctx.Err(); contextErr != nil { return contextErr }
					}
					return fmt.Errorf("image object %d soft-mask object %d decoded samples do not match source alpha: %w",
						image.ObjectNumber, image.SoftMaskObjectNumber, ErrInvalidOptions)
				}
				if maskMismatch >= 0 {
					return fmt.Errorf("image object %d soft-mask object %d decoded samples do not match source alpha: %w",
						image.ObjectNumber, image.SoftMaskObjectNumber, ErrInvalidOptions)
				}
			} else {
				if len(image.Alpha) != 0 {
					return fmt.Errorf("image object %d has %d alpha samples but no soft-mask object: %w",
						image.ObjectNumber, len(image.Alpha), ErrInvalidOptions)
				}
				if softMaskKeys := countPDFDictionaryKeys(body, "SMask"); softMaskKeys != 0 {
					return fmt.Errorf("image object %d has %d unexpected /SMask keys without a canonical soft-mask object: %w",
						image.ObjectNumber, softMaskKeys, ErrInvalidOptions)
				}
			}
		}
	}
	return nil
}
// parsePDFReferenceIntegerToken parses the decimal integer tokens used by
// indirect-object references without allocating temporary strings.
func parsePDFReferenceIntegerToken(token []byte) (int, bool) {
	if len(token) == 0 {
		return 0, false
	}
	negative := false
	switch token[0] {
	case '+':
		token = token[1:]
	case '-':
		negative = true
		token = token[1:]
	}
	if len(token) == 0 {
		return 0, false
	}
	maxInt := uint(^uint(0) >> 1)
	limit := maxInt
	if negative {
		limit++
	}
	var value uint
	for _, digit := range token {
		if digit < '0' || digit > '9' {
			return 0, false
		}
		number := uint(digit - '0')
		if value > (limit-number)/10 {
			return 0, false
		}
		value = value*10 + number
	}
	if negative {
		if value == maxInt+1 {
			return -int(maxInt) - 1, true
		}
		return -int(value), true
	}
	return int(value), true
}

// pdfObjectExtents sorts the offset table once so object-boundary and
// reference validators can share the same physical-order index.
func pdfObjectExtents(offsets []int, limit int) ([]pdfObjectExtent, error) {
	return pdfObjectExtentsContext(nil, offsets, limit)
}

func pdfObjectExtentsContext(ctx context.Context, offsets []int, limit int) ([]pdfObjectExtent, error) {
	return pdfObjectExtentsWithZeroStartContext(ctx, offsets, limit, false)
}

// Reference validation is also used directly by tests and callers with
// standalone object fragments, where object 1 may legitimately begin at byte
// zero. Complete serialized PDFs still use the stricter positive-offset rule.
func pdfObjectReferenceExtents(offsets []int, limit int) ([]pdfObjectExtent, error) {
	return pdfObjectReferenceExtentsContext(nil, offsets, limit)
}

func pdfObjectReferenceExtentsContext(ctx context.Context, offsets []int, limit int) ([]pdfObjectExtent, error) {
	return pdfObjectExtentsWithZeroStartContext(ctx, offsets, limit, true)
}

func pdfObjectExtentsWithZeroStart(offsets []int, limit int, allowZeroStart bool) ([]pdfObjectExtent, error) {
	return pdfObjectExtentsWithZeroStartContext(nil, offsets, limit, allowZeroStart)
}

func pdfObjectExtentsWithZeroStartContext(ctx context.Context, offsets []int, limit int, allowZeroStart bool) ([]pdfObjectExtent, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	if len(offsets) < 4 || limit <= 0 {
		return nil, ErrInvalidOptions
	}
	objects := make([]pdfObjectExtent, 0, len(offsets)-1)
	for number := 1; number < len(offsets); number++ {
		if number > 1 && number&255 == 0 && ctx != nil {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		offset := offsets[number]
		if offset < 0 || (!allowZeroStart && offset == 0) || offset >= limit {
			return nil, fmt.Errorf("object %d has invalid offset %d (limit %d): %w", number, offset, limit, ErrInvalidOptions)
		}
		objects = append(objects, pdfObjectExtent{number: number, offset: offset})
	}
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	if err := sortPDFObjectExtentsContext(ctx, objects); err != nil {
		return nil, err
	}
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	for index := 1; index < len(objects); index++ {
		if index&255 == 0 && ctx != nil {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		if objects[index-1].offset == objects[index].offset {
			return nil, fmt.Errorf("objects %d and %d share byte offset %d: %w", objects[index-1].number, objects[index].number, objects[index].offset, ErrInvalidOptions)
		}
	}
	return objects, nil
}

func validatePDFObjectReferences(output []byte, offsets []int, xrefOffset int) error {
	return validatePDFObjectReferencesContext(nil, output, offsets, xrefOffset)
}

func validatePDFObjectReferencesContext(ctx context.Context, output []byte, offsets []int, xrefOffset int) error {
	if ctx != nil { if err := ctx.Err(); err != nil { return err } }
	objects, err := pdfObjectReferenceExtentsContext(ctx, offsets, xrefOffset); if err != nil { return err }
	return validatePDFObjectReferencesWithExtentsContext(ctx, output, offsets, xrefOffset, objects)
}



func isPDFHexDigit(value byte) bool {
	return value >= '0' && value <= '9' || value >= 'A' && value <= 'F' || value >= 'a' && value <= 'f'
}

// pdfNameEquals compares a possibly escaped PDF name without allocating a
// decoded byte slice. Invalid # escapes never match.
func pdfNameEquals(raw []byte, expected string) bool {
	decodedIndex := 0
	for index := 0; index < len(raw); index++ {
		value := raw[index]
		if value == '#' {
			if index+2 >= len(raw) || !isPDFHexDigit(raw[index+1]) || !isPDFHexDigit(raw[index+2]) {
				return false
			}
			hexValue := func(digit byte) byte {
				if digit >= '0' && digit <= '9' {
					return digit - '0'
				}
				if digit >= 'a' && digit <= 'f' {
					return digit - 'a' + 10
				}
				return digit - 'A' + 10
			}
			value = hexValue(raw[index+1])<<4 | hexValue(raw[index+2])
			index += 2
		}
		if decodedIndex >= len(expected) || expected[decodedIndex] != value {
			return false
		}
		decodedIndex++
	}
	return decodedIndex == len(expected)
}

func decodePDFName(raw []byte) ([]byte, bool) {
	decoded := make([]byte, 0, len(raw))
	for index := 0; index < len(raw); index++ {
		if raw[index] != '#' {
			decoded = append(decoded, raw[index])
			continue
		}
		if index+2 >= len(raw) || !isPDFHexDigit(raw[index+1]) || !isPDFHexDigit(raw[index+2]) {
			return nil, false
		}
		hexValue := func(value byte) byte {
			if value >= '0' && value <= '9' { return value - '0' }
			if value >= 'a' && value <= 'f' { return value - 'a' + 10 }
			return value - 'A' + 10
		}
		decoded = append(decoded, hexValue(raw[index+1])<<4|hexValue(raw[index+2]))
		index += 2
	}
	return decoded, true
}

func validatePDFObjectReferencesWithExtents(output []byte, offsets []int, xrefOffset int, objects []pdfObjectExtent) error {
	return validatePDFObjectReferencesWithExtentsContext(nil, output, offsets, xrefOffset, objects)
}

func validatePDFObjectReferencesWithExtentsContext(ctx context.Context, output []byte, offsets []int, xrefOffset int, objects []pdfObjectExtent) error {
	if ctx != nil { if err := ctx.Err(); err != nil { return err } }
	if len(offsets) < 4 || !validPDFClassicXrefOffset(xrefOffset) || xrefOffset == 0 || xrefOffset > len(output) || len(objects) != len(offsets)-1 {
		return ErrInvalidOptions
	}
	// Reference scanning also consumes precomputed extents as slice bounds
	// and indexes per-object reference ranges by object number. Validate both
	// contracts up front; unlike complete-PDF body validation, standalone
	// reference fragments are allowed to begin at byte zero.
	for index, object := range objects {
		if ctx != nil && index&255 == 0 { if err := ctx.Err(); err != nil { return err } }
		if object.number <= 0 || object.number >= len(offsets) ||
			object.offset < 0 || object.offset >= xrefOffset ||
			object.offset >= len(output) || offsets[object.number] != object.offset {
			return fmt.Errorf("invalid reference extent for object %d at offset %d: %w", object.number, object.offset, ErrInvalidOptions)
		}
		if index > 0 && objects[index-1].offset >= object.offset {
			return fmt.Errorf("reference extents are not strictly ordered at object %d offset %d: %w", object.number, object.offset, ErrInvalidOptions)
		}
	}
	isWhiteSpace := func(value byte) bool {
		return value == 0 || value == '	' || value == '\n' || value == '\f' || value == '\r' || value == ' '
	}
	isDelimiter := func(value byte) bool {
		switch value {
		case '(', ')', '<', '>', '[', ']', '/', '%':
			return true
		default:
			return false
		}
	}
	references := make([]int, 0, len(objects))
	referenceStarts := make([]int, len(offsets))
	referenceEnds := make([]int, len(offsets))
	for index, object := range objects {
		if ctx != nil && index&255 == 0 { if err := ctx.Err(); err != nil { return err } }
		start := object.offset
		end := xrefOffset
		if index+1 < len(objects) {
			end = objects[index+1].offset
		}
		if index > 0 && objects[index-1].offset == start {
			return fmt.Errorf("objects %d and %d share reference-scan offset %d: %w", objects[index-1].number, object.number, start, ErrInvalidOptions)
		}
		if end <= start || end > xrefOffset {
			return fmt.Errorf("object %d has invalid reference-scan extent [%d,%d): %w", object.number, start, end, ErrInvalidOptions)
		}
		number := object.number
		referenceStarts[number] = len(references)
		body := output[start:end]
		nextContextCheck := 4096
		// Keep token spans as slices into the PDF buffer. Converting every
		// token to string copied names and keywords that are never parsed as
		// numbers, creating avoidable allocations while scanning each object.
		var tokenWindow [3][]byte
		tokenCount := 0
		var delimiters []byte
		for index := 0; index < len(body); {
			if ctx != nil && index >= nextContextCheck { if err := ctx.Err(); err != nil { return err }; nextContextCheck = index + 4096 }
			value := body[index]
			if isWhiteSpace(value) {
				index++
				continue
			}
			if value == '[' || value == ']' {
				// References cannot be assembled across array boundaries.
				tokenCount = 0
				if value == '[' {
					delimiters = append(delimiters, value)
				} else {
					if len(delimiters) == 0 || delimiters[len(delimiters)-1] != '[' {
						return fmt.Errorf("object %d contains an unmatched array delimiter: %w", number, ErrInvalidOptions)
					}
					delimiters = delimiters[:len(delimiters)-1]
				}
				index++
				continue
			}
			if value == '%' {
				for index < len(body) && body[index] != '\n' && body[index] != '\r' {
				if ctx != nil && index >= nextContextCheck { if err := ctx.Err(); err != nil { return err }; nextContextCheck = index + 4096 }
					index++
				}
				continue
			}
			if value == '/' {
				// A name object separates adjacent operands; do not let numeric
				// tokens on either side form a synthetic indirect reference.
				tokenCount = 0
				index++
				for index < len(body) && !isWhiteSpace(body[index]) && !isDelimiter(body[index]) {
				if ctx != nil && index >= nextContextCheck {
					if err := ctx.Err(); err != nil { return err }
					nextContextCheck = index + 4096
				}
					if body[index] == '#' {
						if index+2 >= len(body) || !isPDFHexDigit(body[index+1]) || !isPDFHexDigit(body[index+2]) {
							return fmt.Errorf("object %d contains an invalid hexadecimal escape in a name: %w", number, ErrInvalidOptions)
						}
						index += 3
						continue
					}
					index++
				}
				continue
			}
			if value == '(' {
				tokenCount = 0
				depth := 1
				index++
				for index < len(body) && depth > 0 {
				if ctx != nil && index >= nextContextCheck { if err := ctx.Err(); err != nil { return err }; nextContextCheck = index + 4096 }
					if body[index] == '\\' {
						// A backslash quotes the following byte. PDF also
						// permits a backslash followed by an end-of-line
						// marker as a line continuation; consume CRLF as one
						// marker so the LF cannot be mistaken for a separate
						// token boundary by later scanner changes.
						if index+1 >= len(body) {
							return fmt.Errorf("object %d contains a dangling literal-string escape: %w", number, ErrInvalidOptions)
						}
						if body[index+1] == '\r' && index+2 < len(body) && body[index+2] == '\n' {
							index += 3
						} else {
							index += 2
						}
						continue
					}
					if body[index] == '(' {
						depth++
					} else if body[index] == ')' {
						depth--
					}
					index++
				}
				if depth != 0 {
					return fmt.Errorf("object %d contains an unterminated literal string: %w", number, ErrInvalidOptions)
				}
				continue
			}
			if value == '<' {
				tokenCount = 0
				if index+1 < len(body) && body[index+1] == '<' {
					delimiters = append(delimiters, '<')
					index += 2
					continue
				}
				index++
				closed := false
				for index < len(body) {
				if ctx != nil && index >= nextContextCheck { if err := ctx.Err(); err != nil { return err }; nextContextCheck = index + 4096 }
					value := body[index]
					if value == '>' {
						index++
						closed = true
						break
					}
					if value == '<' ||
						(value < '0' || value > '9') &&
							(value < 'A' || value > 'F') &&
							(value < 'a' || value > 'f') &&
							value != 0 && value != '\t' && value != '\n' &&
							value != '\f' && value != '\r' && value != ' ' {
						return fmt.Errorf("object %d contains invalid hexadecimal string data: %w", number, ErrInvalidOptions)
					}
					index++
				}
				if !closed {
					return fmt.Errorf("object %d contains an unterminated hexadecimal string: %w", number, ErrInvalidOptions)
				}
				continue
			}
			if value == ')' {
				return fmt.Errorf("object %d contains an unmatched literal-string closer: %w", number, ErrInvalidOptions)
			}
			if value == '>' {
				tokenCount = 0
				if index+1 >= len(body) || body[index+1] != '>' || len(delimiters) == 0 || delimiters[len(delimiters)-1] != '<' {
					return fmt.Errorf("object %d contains an unmatched dictionary delimiter: %w", number, ErrInvalidOptions)
				}
				delimiters = delimiters[:len(delimiters)-1]
				index += 2
				continue
			}
			tokenStart := index
			for index < len(body) && !isWhiteSpace(body[index]) && !isDelimiter(body[index]) {
				if ctx != nil && index >= nextContextCheck {
					if err := ctx.Err(); err != nil { return err }
					nextContextCheck = index + 4096
				}
				index++
			}
			if tokenStart == index {
				index++
				continue
			}
			token := body[tokenStart:index]
			if bytes.Equal(token, []byte("stream")) && index < len(body) && (body[index] == '\n' || body[index] == '\r') {
				// The stream keyword is recognized only as a standalone syntax
				// token. Stop before its payload so arbitrary binary bytes cannot
				// be mistaken for indirect object references.
				break
			}
			if tokenCount < len(tokenWindow) {
				tokenWindow[tokenCount] = token
				tokenCount++
			} else {
				tokenWindow[0], tokenWindow[1], tokenWindow[2] = tokenWindow[1], tokenWindow[2], token
			}
			if tokenCount < len(tokenWindow) || !bytes.Equal(tokenWindow[2], []byte("R")) {
				continue
			}
			target, objectOK := parsePDFReferenceIntegerToken(tokenWindow[0])
			generation, generationOK := parsePDFReferenceIntegerToken(tokenWindow[1])
			if !objectOK || !generationOK {
				return fmt.Errorf("object %d contains an indirect reference with an invalid or overflowing integer operand: %w", number, ErrInvalidOptions)
			}
			// This writer emits a single, generation-zero object for every
			// object number. A reference to another generation is therefore
			// unresolved even when its object number exists in the xref table.
			if generation != 0 || target <= 0 || target >= len(offsets) {
				offset := -1
				if target >= 0 && target < len(offsets) {
					offset = offsets[target]
				}
				return fmt.Errorf("render: PDF object %d references unavailable object %d generation %d (offset=%d, object count=%d): %w", number, target, generation, offset, len(offsets)-1, ErrInvalidOptions)
			}
			references = append(references, target)
		}
		if len(delimiters) != 0 {
			return fmt.Errorf("object %d contains an unterminated container delimiter: %w", number, ErrInvalidOptions)
		}
		referenceEnds[number] = len(references)
	}
	// A valid generated PDF must not contain unreachable indirect objects.
	// Start from the trailer's /Root object (fixed to object 1 by this writer)
	// and follow parsed references, allowing legitimate shared resources and
	// cycles while rejecting isolated objects or disconnected object groups.
	reachable := make([]bool, len(offsets))
	pending := make([]int, 1, len(objects))
	pending[0] = 1
	reachable[1] = true
	for len(pending) > 0 {
		if ctx != nil { if err := ctx.Err(); err != nil { return err } }
		object := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		for referenceIndex, target := range references[referenceStarts[object]:referenceEnds[object]] {
			if ctx != nil && referenceIndex&255 == 0 {
				if err := ctx.Err(); err != nil {
					return err
				}
			}
			if reachable[target] {
				continue
			}
			// Mark on enqueue, not on dequeue, so repeated references and
			// cycles cannot grow the traversal stack beyond the object count.
			reachable[target] = true
			pending = append(pending, target)
		}
	}
	for index, object := range objects {
		if ctx != nil && index&255 == 0 { if err := ctx.Err(); err != nil { return err } }
		if !reachable[object.number] {
			return fmt.Errorf("render: PDF object %d is unreachable from catalog root: %w", object.number, ErrInvalidOptions)
		}
	}
	return nil
}
func validatePDFWrittenObjects(output []byte, offsets []int) error {
	return validatePDFWrittenObjectsContext(nil, output, offsets)
}

func validatePDFWrittenObjectsContext(ctx context.Context, output []byte, offsets []int) error {
	if ctx != nil { if err := ctx.Err(); err != nil { return err } }
	objects, err := pdfObjectExtentsContext(ctx, offsets, len(output)); if err != nil { return err }
	return validatePDFWrittenObjectsWithExtentsContext(ctx, output, offsets, objects)
}



func validatePDFWrittenObjectsWithExtents(output []byte, offsets []int, objects []pdfObjectExtent) error {
	return validatePDFWrittenObjectsWithExtentsContext(nil, output, offsets, objects)
}

func validatePDFWrittenObjectsWithExtentsContext(ctx context.Context, output []byte, offsets []int, objects []pdfObjectExtent) error {
	if ctx != nil { if err := ctx.Err(); err != nil { return err } }
	if len(offsets) < 4 || len(output) == 0 || len(objects) != len(offsets)-1 {
		return fmt.Errorf("invalid object table size (offsets=%d output=%d): %w", len(offsets), len(output), ErrInvalidOptions)
	}
	// The shared extent index is expected to be sorted by physical position
	// and to contain exactly one entry for each xref object number. Validate
	// that contract before using offsets as slice boundaries, so malformed
	// precomputed extents fail closed instead of causing a panic.
	for index, object := range objects {
		if ctx != nil && index&255 == 0 { if err := ctx.Err(); err != nil { return err } }
		if object.number <= 0 || object.number >= len(offsets) ||
			object.offset <= 0 || object.offset >= len(output) ||
			offsets[object.number] != object.offset {
			return fmt.Errorf("invalid extent for object %d at offset %d: %w", object.number, object.offset, ErrInvalidOptions)
		}
		if index > 0 && objects[index-1].offset >= object.offset {
			return fmt.Errorf("object extents are not strictly ordered at object %d offset %d: %w", object.number, object.offset, ErrInvalidOptions)
		}
	}
	terminator := []byte("\nendobj\n")
	for index, object := range objects {
		if ctx != nil && index&255 == 0 { if err := ctx.Err(); err != nil { return err } }
		end := len(output)
		if index+1 < len(objects) {
			end = objects[index+1].offset
		}
		// Format the common object header into stack storage. This validator
		// visits every indirect object, so fmt.Sprintf would otherwise create
		// one short-lived string and byte slice per object.
		var headerBuffer [32]byte
		header := strconv.AppendInt(headerBuffer[:0], int64(object.number), 10)
		header = append(header, " 0 obj\n"...)
		if index > 0 && objects[index-1].offset == object.offset {
			return fmt.Errorf("objects %d and %d share byte offset %d: %w", objects[index-1].number, object.number, object.offset, ErrInvalidOptions)
		}
		if end <= object.offset {
			return fmt.Errorf("object %d has empty or reversed extent [%d,%d): %w", object.number, object.offset, end, ErrInvalidOptions)
		}
		if end-object.offset < len(header)+len(terminator) {
			return fmt.Errorf("object %d extent [%d,%d) is shorter than header and terminator: %w", object.number, object.offset, end, ErrInvalidOptions)
		}
		if !bytes.Equal(output[object.offset:object.offset+len(header)], header) {
			actualEnd := object.offset + len(header)
			if actualEnd > len(output) { actualEnd = len(output) }
			return fmt.Errorf("object %d at offset %d has header %q, want %q: %w", object.number, object.offset, output[object.offset:actualEnd], header, ErrInvalidOptions)
		}
		if !bytes.HasSuffix(output[object.offset:end], terminator) {
			tailStart := end - len(terminator)
			if tailStart < object.offset { tailStart = object.offset }
			return fmt.Errorf("object %d extent [%d,%d) ends with %q, want %q: %w", object.number, object.offset, end, output[tailStart:end], terminator, ErrInvalidOptions)
		}
	}
	return nil
}
func validatePDFCrossReference(output []byte, offsets []int, xrefOffset int) error {
	return validatePDFCrossReferenceContext(nil, output, offsets, xrefOffset)
}

func validatePDFCrossReferenceContext(ctx context.Context, output []byte, offsets []int, xrefOffset int) error {
	if ctx != nil { if err := ctx.Err(); err != nil { return err } }
	if len(offsets) < 4 || !validPDFClassicXrefOffset(xrefOffset) || xrefOffset >= len(output) {
		return ErrInvalidOptions
	}

	// Compare the canonical xref representation in place. Building an expected
	// bytes.Buffer here duplicated the entire table and allocated formatting
	// strings for every object, even though the serialized table is already
	// contiguous in output.
	remaining := output[xrefOffset:]
	match := func(expected []byte) bool {
		if len(remaining) < len(expected) || !bytes.Equal(remaining[:len(expected)], expected) {
			return false
		}
		remaining = remaining[len(expected):]
		return true
	}
	var numberBuffer [20]byte
	appendNumber := func(value int64) []byte {
		return strconv.AppendInt(numberBuffer[:0], value, 10)
	}
	if !match([]byte("xref\n0 ")) || !match(appendNumber(int64(len(offsets)))) || !match([]byte("\n0000000000 65535 f \n")) {
		return ErrInvalidOptions
	}
	for number := 1; number < len(offsets); number++ {
		if ctx != nil && number&255 == 0 { if err := ctx.Err(); err != nil { return err } }
		offset := offsets[number]
		if !validPDFClassicXrefOffset(offset) {
			return ErrInvalidOptions
		}
		digits := appendNumber(int64(offset))
		for padding := 10 - len(digits); padding > 0; padding-- {
			if !match([]byte("0")) {
				return ErrInvalidOptions
			}
		}
		if !match(digits) || !match([]byte(" 00000 n \n")) {
			return ErrInvalidOptions
		}
	}
	if !match([]byte("trailer\n<< /Size ")) ||
		!match(appendNumber(int64(len(offsets)))) ||
		!match([]byte(" /Root 1 0 R >>\nstartxref\n")) ||
		!match(appendNumber(int64(xrefOffset))) ||
		!match([]byte("\n%%EOF\n")) || len(remaining) != 0 {
		return ErrInvalidOptions
	}
	return nil
}

// writeCompressedPDFStreamObjectFromWriter compresses samples incrementally,
// keeping raster conversion buffers bounded to a single scanline.
type pdfOutputWriter interface {
	io.Writer
	Len() int
	WriteString(string) (int, error)
	Bytes() []byte
}

type pdfOutputBuffer struct {
	bytes.Buffer
	limit int64
	writeErr error
}

func (output *pdfOutputBuffer) Write(data []byte) (int, error) {
	if output.writeErr != nil {
		return 0, output.writeErr
	}
	if output.limit > 0 && int64(len(data)) > output.limit-int64(output.Len()) {
		output.writeErr = fmt.Errorf("%w: limit %d bytes", ErrOutputTooLarge, output.limit)
		return 0, output.writeErr
	}
	return output.Buffer.Write(data)
}

func (output *pdfOutputBuffer) WriteString(value string) (int, error) {
	if output.writeErr != nil {
		return 0, output.writeErr
	}
	if output.limit > 0 && int64(len(value)) > output.limit-int64(output.Len()) {
		output.writeErr = fmt.Errorf("%w: limit %d bytes", ErrOutputTooLarge, output.limit)
		return 0, output.writeErr
	}
	return output.Buffer.WriteString(value)
}

func (output *pdfOutputBuffer) Grow(n int) {
	if output.writeErr != nil {
		return
	}
	if n < 0 {
		output.writeErr = ErrInvalidOptions
		return
	}
	if output.limit > 0 && int64(n) > output.limit-int64(output.Len()) {
		output.writeErr = fmt.Errorf("%w: limit %d bytes", ErrOutputTooLarge, output.limit)
		return
	}
	output.Buffer.Grow(n)
}

func (output *pdfOutputBuffer) Err() error {
	return output.writeErr
}

func pdfOutputWriteError(output pdfOutputWriter) error {
	if checked, ok := output.(interface{ Err() error }); ok {
		return checked.Err()
	}
	return nil
}

type pdfOutputGrower interface {
	Grow(int)
}

// validPDFClassicXrefOffset reports whether an offset fits the fixed-width
// ten-digit entries used by the classic PDF cross-reference table.
func validPDFClassicXrefOffset(offset int) bool {
	return offset >= 0 && int64(offset) <= 9_999_999_999
}

// pdfCrossReferenceSize returns the exact number of bytes in the canonical
// xref/trailer suffix. Reserving it once avoids repeated whole-buffer growth
// while serializing large multi-page documents.
func pdfCrossReferenceSize(objectCount, xrefOffset int) (int, error) {
	maxInt := int(^uint(0) >> 1)
	// Classic PDF xref entries use a fixed ten-digit byte offset. Letting
	// fmt widen %010d would silently produce a malformed xref table for
	// documents whose cross-reference section starts beyond this limit.
	// Every object begins before xrefOffset, so checking the latter also
	// bounds every serialized object offset.
	if objectCount < 1 || objectCount == maxInt || !validPDFClassicXrefOffset(xrefOffset) {
		return 0, ErrInvalidOptions
	}
	decimalDigits := func(value int) int {
		var buffer [20]byte
		return len(strconv.AppendInt(buffer[:0], int64(value), 10))
	}
	baseSize := len("xref\n0 ") + decimalDigits(objectCount+1) +
		len("\n0000000000 65535 f \n") +
		len("trailer\n<< /Size ") + decimalDigits(objectCount+1) +
		len(" /Root 1 0 R >>\nstartxref\n") + decimalDigits(xrefOffset) + len("\n%%EOF\n")
	rowWidth := len("0000000000 00000 n \n")
	if baseSize < 0 || objectCount > (maxInt-baseSize)/rowWidth {
		return 0, ErrInvalidOptions
	}
	return baseSize + objectCount*rowWidth, nil
}

func growPDFCrossReference(output pdfOutputWriter, objectCount, xrefOffset int) error {
	if output == nil {
		return ErrInvalidOptions
	}
	size, err := pdfCrossReferenceSize(objectCount, xrefOffset)
	if err != nil {
		return err
	}
	if grower, ok := output.(pdfOutputGrower); ok {
		grower.Grow(size)
		return pdfOutputWriteError(output)
	}
	return nil
}

const pdfStreamLengthFieldWidth = 20

// patchPDFStreamLength writes a zero-padded decimal /Length field in place.
// A stack-backed strconv buffer avoids allocating both a repeated-zero string
// and a formatted decimal string for every compressed PDF stream.
func patchPDFStreamLength(output pdfOutputWriter, lengthOffset, compressedLength int) error {
	if output == nil || lengthOffset < 0 || compressedLength < 0 {
		return ErrInvalidOptions
	}
	end := lengthOffset + pdfStreamLengthFieldWidth
	if end < lengthOffset || end > len(output.Bytes()) {
		return ErrInvalidOptions
	}
	var digits [pdfStreamLengthFieldWidth]byte
	encoded := strconv.AppendInt(digits[:0], int64(compressedLength), 10)
	if len(encoded) > pdfStreamLengthFieldWidth {
		return ErrInvalidOptions
	}
	field := output.Bytes()[lengthOffset:end]
	for index := range field {
		field[index] = '0'
	}
	copy(field[pdfStreamLengthFieldWidth-len(encoded):], encoded)
	return nil
}

func writeCompressedPDFStreamObjectFromWriter(output pdfOutputWriter, offsets []int, number int, dictionaryPrefix, dictionarySuffix string, writeSamples func(io.Writer) error) error {
	return writeCompressedPDFStreamObjectFromWriterContext(nil, output, offsets, number, dictionaryPrefix, dictionarySuffix, writeSamples)
}

func writeCompressedPDFStreamObjectFromWriterContext(ctx context.Context, output pdfOutputWriter, offsets []int, number int, dictionaryPrefix, dictionarySuffix string, writeSamples func(io.Writer) error) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	if output == nil || number <= 0 || number >= len(offsets) || writeSamples == nil {
		return ErrInvalidOptions
	}
	offsets[number] = output.Len()
	fmt.Fprintf(output, "%d 0 obj\n", number)
	output.WriteString(dictionaryPrefix)
	lengthOffset := output.Len()
	output.WriteString("00000000000000000000")
	output.WriteString(dictionarySuffix)
	output.WriteString("\nstream\n")
	if err := pdfOutputWriteError(output); err != nil { return err }
	streamOffset := output.Len()
	compressor := zlib.NewWriter(pdfContextWriter{ctx: ctx, writer: output})
	if err := writeSamples(pdfContextWriter{ctx: ctx, writer: compressor}); err != nil {
		// Do not close a failed stream: Close flushes zlib's pending bytes to
		// output even after context cancellation or a downstream write error.
		// The partial PDF is discarded by the caller, so abandoning this
		// in-memory compressor is both safe and preserves prompt cancellation.
		return fmt.Errorf("render: write PDF stream object %d samples: %w", number, err)
	}
	if err := compressor.Close(); err != nil {
		return fmt.Errorf("render: finish PDF stream object %d: %w", number, err)
	}
	// The final zlib write can itself trigger cancellation after the
	// destination accepted its last checksum bytes. Do not finalize the PDF
	// object merely because the compressor's Close returned nil.
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	compressedLength := output.Len() - streamOffset
	if err := patchPDFStreamLength(output, lengthOffset, compressedLength); err != nil {
		return err
	}
	output.WriteString("\nendstream\nendobj\n")
	return pdfOutputWriteError(output)
}

const pdfRasterSampleChunkSize = 32 * 1024

func writeCompressedPDFRasterImageObject(output *bytes.Buffer, offsets []int, number int, dictionaryPrefix, dictionarySuffix string, pixels *image.RGBA) error {
	return writeCompressedPDFRasterImageObjectContext(nil, output, offsets, number, dictionaryPrefix, dictionarySuffix, pixels)
}

func writeCompressedPDFRasterImageObjectContext(ctx context.Context, output *bytes.Buffer, offsets []int, number int, dictionaryPrefix, dictionarySuffix string, pixels *image.RGBA) error {
	if !validPDFRGBAPixelBuffer(pixels) {
		return ErrInvalidOptions
	}
	bounds := pixels.Bounds()
	row := make([]byte, min(bounds.Dx()*3, pdfRasterSampleChunkSize))
	return writeCompressedPDFStreamObjectFromWriterContext(ctx, output, offsets, number, dictionaryPrefix, dictionarySuffix, func(writer io.Writer) error {
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			if ctx != nil {
				if err := ctx.Err(); err != nil {
					return err
				}
			}
			rowOffset := pixels.PixOffset(bounds.Min.X, y)
			for startX := 0; startX < bounds.Dx(); startX += len(row) / 3 {
				chunkPixels := min(len(row)/3, bounds.Dx()-startX)
				for column := 0; column < chunkPixels; column++ {
					x := startX + column
					if ctx != nil && x > 0 && x%4096 == 0 {
						if err := ctx.Err(); err != nil {
							return err
						}
					}
					offset := rowOffset + x*4
					red, green, blue := pdfUnpremultiplyRGBA(pixels.Pix[offset], pixels.Pix[offset+1], pixels.Pix[offset+2], pixels.Pix[offset+3])
					row[column*3], row[column*3+1], row[column*3+2] = red, green, blue
				}
				if _, err := writer.Write(row[:chunkPixels*3]); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

func writeCompressedPDFRasterAlphaObject(output *bytes.Buffer, offsets []int, number int, dictionaryPrefix, dictionarySuffix string, pixels *image.RGBA) error {
	return writeCompressedPDFRasterAlphaObjectContext(nil, output, offsets, number, dictionaryPrefix, dictionarySuffix, pixels)
}

func writeCompressedPDFRasterAlphaObjectContext(ctx context.Context, output *bytes.Buffer, offsets []int, number int, dictionaryPrefix, dictionarySuffix string, pixels *image.RGBA) error {
	if !validPDFRGBAPixelBuffer(pixels) {
		return ErrInvalidOptions
	}
	bounds := pixels.Bounds()
	row := make([]byte, min(bounds.Dx(), pdfRasterSampleChunkSize))
	return writeCompressedPDFStreamObjectFromWriterContext(ctx, output, offsets, number, dictionaryPrefix, dictionarySuffix, func(writer io.Writer) error {
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			if ctx != nil {
				if err := ctx.Err(); err != nil {
					return err
				}
			}
			rowOffset := pixels.PixOffset(bounds.Min.X, y)
			for startX := 0; startX < bounds.Dx(); startX += len(row) {
				chunkPixels := min(len(row), bounds.Dx()-startX)
				for column := 0; column < chunkPixels; column++ {
					x := startX + column
					if ctx != nil && x > 0 && x%4096 == 0 {
						if err := ctx.Err(); err != nil {
							return err
						}
					}
					row[column] = pixels.Pix[rowOffset+x*4+3]
				}
				if _, err := writer.Write(row[:chunkPixels]); err != nil {
					return err
				}
			}
		}
		return nil
	})
}

// writeCompressedPDFStreamObject writes a FlateDecode stream directly into
// the final PDF buffer and patches its fixed-width /Length field in place.
func writeCompressedPDFStreamObject(output *bytes.Buffer, offsets []int, number int, dictionaryPrefix, dictionarySuffix string, samples []byte) error {
	return writeCompressedPDFStreamObjectContext(nil, output, offsets, number, dictionaryPrefix, dictionarySuffix, samples)
}

func writeCompressedPDFStreamObjectContext(ctx context.Context, output pdfOutputWriter, offsets []int, number int, dictionaryPrefix, dictionarySuffix string, samples []byte) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	if output == nil || number <= 0 || number >= len(offsets) {
		return ErrInvalidOptions
	}
	offsets[number] = output.Len()
	fmt.Fprintf(output, "%d 0 obj\n", number)
	output.WriteString(dictionaryPrefix)
	lengthOffset := output.Len()
	output.WriteString("00000000000000000000")
	output.WriteString(dictionarySuffix)
	output.WriteString("\nstream\n")
	streamOffset := output.Len()
	// Guard the compressor's destination as well as its input. zlib may
	// emit buffered bytes while Write or Close runs; checking only the sample
	// input would allow cancellation to be missed during compressed output.
	compressor := zlib.NewWriter(pdfContextWriter{ctx: ctx, writer: output})
	if _, err := (pdfContextWriter{ctx: ctx, writer: compressor}).Write(samples); err != nil {
		return fmt.Errorf("render: compress PDF stream object %d: %w", number, err)
	}
	// A cancellation may arrive after the final bounded sample write. Check
	// again before zlib writes its trailer so canceled work does not finalize
	// and publish a complete stream object.
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	if err := compressor.Close(); err != nil {
		return fmt.Errorf("render: finish PDF stream object %d: %w", number, err)
	}
	// The final zlib write can itself trigger cancellation after the
	// destination accepted its last checksum bytes. Do not finalize the PDF
	// object merely because the compressor's Close returned nil.
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	compressedLength := output.Len() - streamOffset
	if err := patchPDFStreamLength(output, lengthOffset, compressedLength); err != nil {
		return err
	}
	output.WriteString("\nendstream\nendobj\n")
	return pdfOutputWriteError(output)
}


// writePDFObjectString writes a string-backed object body directly to the
// final PDF buffer, avoiding a temporary []byte conversion and second copy.
func writePDFObjectString(output pdfOutputWriter, offsets []int, number int, body string) error {
	if output == nil || number <= 0 || number >= len(offsets) {
		return ErrInvalidOptions
	}
	offsets[number] = output.Len()
	fmt.Fprintf(output, "%d 0 obj\n", number)
	output.WriteString(body)
	output.WriteString("\nendobj\n")
	return pdfOutputWriteError(output)
}

// writePDFStreamObject writes an uncompressed stream without constructing an
 // intermediate object buffer.
func writePDFStreamObject(output pdfOutputWriter, offsets []int, number int, dictionary string, payload []byte) error {
	if output == nil || number <= 0 || number >= len(offsets) {
		return ErrInvalidOptions
	}
	offsets[number] = output.Len()
	fmt.Fprintf(output, "%d 0 obj\n", number)
	output.WriteString(dictionary)
	output.WriteString("\nstream\n")
	output.Write(payload)
	output.WriteString("\nendstream\nendobj\n")
	return pdfOutputWriteError(output)
}

// mergePDFPageFontUnicodeMappingsContext unions glyph mappings for the same
// serialized font across pages before font/CMap object identity is decided.
// Each page records only the glyphs painted on that page; serializing those
// partial maps independently would prevent an otherwise identical font from
// being shared by the document.
func mergePDFPageFontUnicodeMappingsContext(ctx context.Context, pages []pdfVectorPage) error {
	type mappings struct {
		unicode map[byte]rune
		sequences map[byte][]rune
	}
	merged := make(map[string]*mappings)
	for pageIndex := range pages {
		if ctx != nil {
			if err := ctx.Err(); err != nil { return err }
		}
		for _, font := range pages[pageIndex].fonts {
			key := pdfFontResourceSerializationKey(font)
			if len(font.ToUnicodeMap) == 0 && len(font.ToUnicodeSequences) == 0 {
				continue
			}
			entry := merged[key]
			if entry == nil {
				entry = &mappings{
					unicode: make(map[byte]rune, len(font.ToUnicodeMap)),
					sequences: make(map[byte][]rune, len(font.ToUnicodeSequences)),
				}
				merged[key] = entry
			}
			for code, value := range font.ToUnicodeMap {
				if !utf8.ValidRune(value) {
					return fmt.Errorf("render: invalid ToUnicode scalar for font %s code %02X: %w", font.BaseFont, code, ErrInvalidOptions)
				}
				if existing, ok := entry.unicode[code]; ok && existing != value {
					return fmt.Errorf("render: conflicting ToUnicode mapping for font %s code %02X: %w", font.BaseFont, code, ErrInvalidOptions)
				}
				entry.unicode[code] = value
			}
			for code, value := range font.ToUnicodeSequences {
				if !validPDFUnicodeSequence(value) {
					return fmt.Errorf("render: invalid ToUnicode sequence for font %s code %02X: %w", font.BaseFont, code, ErrInvalidOptions)
				}
				if existing, ok := entry.sequences[code]; ok {
					if len(existing) != len(value) {
						return fmt.Errorf("render: conflicting ToUnicode sequence for font %s code %02X: %w", font.BaseFont, code, ErrInvalidOptions)
					}
					for index := range existing {
						if existing[index] != value[index] {
							return fmt.Errorf("render: conflicting ToUnicode sequence for font %s code %02X: %w", font.BaseFont, code, ErrInvalidOptions)
						}
					}
				}
				entry.sequences[code] = append([]rune(nil), value...)
			}
		}
	}
	for _, entry := range merged {
		if len(entry.sequences) == 0 {
			continue
		}
		// A font resource can collect scalar mappings on one page and
		// multi-rune mappings on another. PDF validation requires the legacy
		// scalar map and sequence map to describe the same source-code set;
		// normalize both representations before building the shared CMap.
		for code, value := range entry.unicode {
			if existing, ok := entry.sequences[code]; ok {
				if len(existing) == 0 || existing[0] != value {
					return fmt.Errorf("render: conflicting ToUnicode scalar and sequence for font code %02X: %w", code, ErrInvalidOptions)
				}
				continue
			}
			entry.sequences[code] = []rune{value}
		}
		for code, value := range entry.sequences {
			if len(value) == 0 {
				return fmt.Errorf("render: empty ToUnicode sequence for font code %02X: %w", code, ErrInvalidOptions)
			}
			if existing, ok := entry.unicode[code]; ok && existing != value[0] {
				return fmt.Errorf("render: conflicting ToUnicode scalar and sequence for font code %02X: %w", code, ErrInvalidOptions)
			}
			entry.unicode[code] = value[0]
		}
	}
	for pageIndex := range pages {
		if ctx != nil {
			if err := ctx.Err(); err != nil { return err }
		}
		for name, font := range pages[pageIndex].fonts {
			key := pdfFontResourceSerializationKey(font)
			entry := merged[key]
			if entry == nil {
				continue
			}
			font.ToUnicodeMap = make(map[byte]rune, len(entry.unicode))
			for code, value := range entry.unicode { font.ToUnicodeMap[code] = value }
			font.ToUnicodeSequences = make(map[byte][]rune, len(entry.sequences))
			for code, value := range entry.sequences { font.ToUnicodeSequences[code] = append([]rune(nil), value...) }
			if len(entry.sequences) > 0 {
				font.ToUnicode = pdfToUnicodeCMapSequences(font.ToUnicodeSequences)
			} else if len(entry.unicode) > 0 {
				font.ToUnicode = pdfToUnicodeCMap(font.ToUnicodeMap)
			}
			pages[pageIndex].fonts[name] = font
		}
	}
	return nil
}

func buildVectorPagesPDF(pages []pdfVectorPage, width, height float64) ([]byte, error) {
	return buildVectorPagesPDFContext(nil, pages, width, height)
}

func sortedPDFFontNamesContext(ctx context.Context, fonts map[string]pdfFontResource) ([]string, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	names := make([]string, 0, len(fonts))
	index := 0
	for name := range fonts {
		if index > 0 && index&63 == 0 && ctx != nil {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		names = append(names, name)
		index++
	}
	sort.Strings(names)
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	return names, nil
}

func buildVectorPagesPDFContext(ctx context.Context, pages []pdfVectorPage, width, height float64) ([]byte, error) {
	return buildVectorPagesPDFWithOutputLimitContext(ctx, pages, width, height, 0)
}

const maxInitialPDFResourceIndexCapacity = 1024

// pdfInitialResourceIndexCapacity bounds speculative map allocation when a
// document has many page-local references to a small set of shared resources.
// Maps still grow normally when a document contains more distinct resources.
func pdfInitialResourceIndexCapacity(referenceCount int) int {
	if referenceCount <= 0 {
		return 0
	}
	if referenceCount > maxInitialPDFResourceIndexCapacity {
		return maxInitialPDFResourceIndexCapacity
	}
	return referenceCount
}

func buildVectorPagesPDFWithOutputLimitContext(ctx context.Context, inputPages []pdfVectorPage, width, height float64, maxOutputBytes int64) ([]byte, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	if len(inputPages) == 0 || !finite(width, height) || width <= 0 || height <= 0 || maxOutputBytes < 0 {
		return nil, ErrInvalidOptions
	}
	// Copy page records so clearing consumed image slice headers cannot
	// alter caller-owned pages. Image-resource arrays and their pixel payloads
	// are read-only: discovery copies each resource record to a local value
	// before assigning object numbers, so cloning every page's image array
	// would add O(total image references) allocation without improving safety.
	pages := make([]pdfVectorPage, len(inputPages))
	copy(pages, inputPages)
	// Font maps are updated with merged ToUnicode mappings below. Clone each
	// page's map before that normalization so building a PDF never mutates
	// caller-owned font resources through the shallow page-record copy.
	for pageIndex := range pages {
		if len(inputPages[pageIndex].fonts) == 0 {
			continue
		}
		pages[pageIndex].fonts = make(map[string]pdfFontResource, len(inputPages[pageIndex].fonts))
		for name, font := range inputPages[pageIndex].fonts {
			pages[pageIndex].fonts[name] = font
		}
	}
	imageResourceCount, fontReferenceCount := 0, 0
	maxInt := int(^uint(0) >> 1)
	for pageIndex := range pages {
		if ctx != nil && pageIndex&63 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		pageImageCount := len(pages[pageIndex].images)
		pageFontCount := len(pages[pageIndex].fonts)
		if pageImageCount > maxInt-imageResourceCount || pageFontCount > maxInt-fontReferenceCount {
			return nil, ErrInvalidOptions
		}
		imageResourceCount += pageImageCount
		fontReferenceCount += pageFontCount
	}
	if err := mergePDFPageFontUnicodeMappingsContext(ctx, pages); err != nil {
		return nil, fmt.Errorf("render: merge PDF font ToUnicode mappings across pages: %w", err)
	}
	resources := make([]pdfVectorPageResources, len(pages))
	nextObject := 3 + 2*len(pages)
	indexCapacity := pdfInitialResourceIndexCapacity(fontReferenceCount)
	imageIndexCapacity := pdfInitialResourceIndexCapacity(imageResourceCount)
	fontObjects := make(map[int]pdfSerializedFont, indexCapacity)
	// The total number of page image references is a safe upper bound for
	// distinct image objects. Pre-size the two hot indexes so unique-image
	// documents do not repeatedly grow and rehash them during discovery.
	sharedImages := make(map[[32]byte]int, imageIndexCapacity)
	// Collision chains retain resource slice headers directly, avoiding a
	// second object-table lookup for every full digest collision. The primary
	// digest indexes stay compact object-number maps for the common path.
	imageCollisions := make(map[[32]byte][]int)
	imageObjects := make(map[int]pdfImageResource, imageIndexCapacity)
	// Soft-mask identities are bounded by the total image references just
	// like color-image identities. Pre-size this index so documents with many
	// distinct alpha planes do not repeatedly grow it during resource discovery.
	sharedSoftMasks := make(map[[32]byte]int, imageIndexCapacity)
	softMaskCollisions := make(map[[32]byte][]int)
	sharedFonts := make(map[pdfFontResourceShareKey][]pdfSharedFontIndexEntry, indexCapacity)
	toUnicodePayloads := make(map[int]*pdfToUnicodePayload, indexCapacity)
	// ToUnicode CMaps are independent PDF stream objects. Deduplicate them
	// across otherwise distinct font dictionaries when their exact payloads
	// match; the digest is only a bucket key, never an equality proof.
	sharedToUnicode := make(map[[32]byte][]pdfToUnicodeReference, indexCapacity)
	sharedAlphas := make(map[uint8]int)
	// Font names are consumed in-page and sorted deterministically. The
	// context-aware collector bounds cancellation latency during map scans.
	var fontNames []string
	for pageIndex, page := range pages {
		if ctx != nil { if err := ctx.Err(); err != nil { return nil, err } }
		if err := validatePDFImageResourcesContext(ctx, page.images); err != nil {
			return nil, fmt.Errorf("render: invalid PDF image resources on page %d: %w", pageIndex+1, err)
		}
		// Tokenize the content stream once. Image, font, and alpha validation
		// plus alpha resource discovery all consume the same immutable tokens;
		// repeated scans otherwise allocate and discard several full token
		// slices for every page.
		contentTokens, tokenErr := pdfContentTokensContext(ctx, page.content)
		if tokenErr != nil {
			return nil, fmt.Errorf("render: tokenize PDF content on page %d: %w", pageIndex+1, tokenErr)
		}
		if err := validatePDFImageReferenceTokensContext(ctx, contentTokens, page.images); err != nil {
			return nil, fmt.Errorf("render: invalid PDF image reference on page %d: %w", pageIndex+1, err)
		}
		if err := validatePDFFontReferenceTokensContext(ctx, contentTokens, page.fonts); err != nil {
			return nil, fmt.Errorf("render: invalid PDF font reference on page %d: %w", pageIndex+1, err)
		}
		if err := validatePDFAlphaReferenceTokensContext(ctx, contentTokens); err != nil {
			return nil, fmt.Errorf("render: invalid PDF ExtGState reference on page %d: %w", pageIndex+1, err)
		}
		resources[pageIndex].pageObject = 3 + 2*pageIndex
		resources[pageIndex].contentObject = 4 + 2*pageIndex
		fontNames, tokenErr = sortedPDFFontNamesContext(ctx, page.fonts)
		if tokenErr != nil {
			return nil, fmt.Errorf("render: sort PDF font resources on page %d: %w", pageIndex+1, tokenErr)
		}
		// Resource references are page-local and their upper bounds are
		// known before appending. Allocate once to avoid growth copies while
		// retaining the canonical payloads only in the shared object indexes.
		resources[pageIndex].fonts = make([]pdfFontReference, 0, len(fontNames))
		resources[pageIndex].imageReferences = make([]pdfImageReference, 0, len(page.images))
		for fontIndex, name := range fontNames {
			if fontIndex > 0 && fontIndex&63 == 0 && ctx != nil {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
			}
			font := page.fonts[name]
			// Object numbers belong to this serialization, never to caller resources.
			font.ToUnicodeObjectNumber = 0
			// StandardEncoding is the PDF default. Canonicalize an explicitly
			// supplied StandardEncoding vector to the same serialized form as an
			// omitted Encoding entry before computing the sharing key and storing
			// the canonical font object.
			if font.EncodingSet && graphics.IsStandardEncoding(font.Encoding) {
				font.EncodingSet = false
			}
			key := pdfFontResourceSerializationKey(font)
			digest, digestErr := pdfResourceDigestContext(ctx, font.ToUnicode)
			if digestErr != nil {
				return nil, fmt.Errorf("render: digest PDF font ToUnicode map: %w", digestErr)
			}
			shareKey := pdfFontResourceShareKey{serializationKey: key, toUnicodeDigest: digest}
			var existing pdfSharedFontIndexEntry
			shared := false
			for candidateIndex, candidate := range sharedFonts[shareKey] {
				if candidateIndex > 0 && candidateIndex&63 == 0 && ctx != nil {
					if err := ctx.Err(); err != nil {
						return nil, err
					}
				}
				// Keep digest bucketing collision-safe: equal hashes are only a
				// lookup accelerator, never proof that CMap payloads are equal.
				equal, compareErr := pdfResourceBytesEqualContext(ctx, pdfToUnicodePayloadBytes(fontObjects[candidate.object].ToUnicode), font.ToUnicode)
				if compareErr != nil {
					return nil, fmt.Errorf("render: compare shared PDF font ToUnicode maps: %w", compareErr)
				}
				if equal {
					existing = candidate
					shared = true
					break
				}
			}
			if shared {
				// The indirect font dictionary is serialized only once. Its
				// encoding metadata must therefore come from that canonical
				// serialized object, not from an equivalent page-local input
				// representation (for example explicit StandardEncoding versus
				// the PDF default). Keep only the resource name page-local.
				canonical := fontObjects[existing.object]
				resources[pageIndex].fonts = append(resources[pageIndex].fonts, pdfFontReference{
					name: name, baseFont: canonical.BaseFont, encoding: canonical.Encoding, encodingSet: canonical.EncodingSet,
					object: existing.object, toUnicodeObject: existing.toUnicodeObject,
					serializationKey: key, toUnicodeDigest: digest, toUnicode: toUnicodePayloads[existing.toUnicodeObject],
				})
				continue
			}
			fontObject := nextObject
			nextObject++
			if len(font.ToUnicode) > 0 {
				var sharedCMap bool
				for candidateIndex, candidate := range sharedToUnicode[digest] {
					if candidateIndex > 0 && candidateIndex&63 == 0 && ctx != nil {
						if err := ctx.Err(); err != nil {
							return nil, err
						}
					}
					equal, compareErr := pdfResourceBytesEqualContext(ctx, candidate.payload, font.ToUnicode)
					if compareErr != nil {
						return nil, fmt.Errorf("render: compare shared PDF ToUnicode CMaps: %w", compareErr)
					}
					if equal {
						font.ToUnicodeObjectNumber = candidate.object
						sharedCMap = true
						break
					}
				}
				if !sharedCMap {
					font.ToUnicodeObjectNumber = nextObject
					nextObject++
					sharedToUnicode[digest] = append(sharedToUnicode[digest], pdfToUnicodeReference{
						object: font.ToUnicodeObjectNumber, payload: font.ToUnicode,
					})
				}
			}
			var toUnicodePayload *pdfToUnicodePayload
			if font.ToUnicodeObjectNumber != 0 {
				var payloadErr error
				toUnicodePayload, payloadErr = internPDFToUnicodePayloadContext(ctx, toUnicodePayloads, font.ToUnicodeObjectNumber, font.ToUnicode)
				if payloadErr != nil {
					return nil, fmt.Errorf("render: index PDF ToUnicode payload: %w", payloadErr)
				}
			}
			fontObjects[fontObject] = pdfSerializedFont{
				BaseFont: font.BaseFont, Encoding: font.Encoding, EncodingSet: font.EncodingSet,
				ToUnicode: toUnicodePayload, ToUnicodeObjectNumber: font.ToUnicodeObjectNumber,
			}
			fontRef := pdfFontReference{
				name: name, baseFont: font.BaseFont, encoding: font.Encoding, encodingSet: font.EncodingSet,
				object: fontObject, toUnicodeObject: font.ToUnicodeObjectNumber,
				serializationKey: key, toUnicodeDigest: digest, toUnicode: toUnicodePayload,
			}
			sharedFonts[shareKey] = append(sharedFonts[shareKey], pdfSharedFontIndexEntry{
				object: fontRef.object, toUnicodeObject: fontRef.toUnicodeObject,
			})
			resources[pageIndex].fonts = append(resources[pageIndex].fonts, fontRef)
		}
		// Font maps have been reduced to page-local references and canonical
		// font/ToUnicode objects. Drop the copied page map now so its encoding
		// vectors and interpreter-side ToUnicode maps do not remain live while
		// image discovery and PDF serialization continue.
		pages[pageIndex].fonts = nil
		page.fonts = nil
		resources[pageIndex].alphas, tokenErr = appendPDFAlphaReferencesContext(
			ctx, contentTokens, resources[pageIndex].alphas, sharedAlphas, &nextObject,
		)
		if tokenErr != nil {
			return nil, fmt.Errorf("render: collect PDF alpha resources on page %d: %w", pageIndex+1, tokenErr)
		}
		resources[pageIndex].imageReferences = make([]pdfImageReference, 0, len(page.images))
		for imageIndex := range page.images {
			if imageIndex > 0 && imageIndex&63 == 0 && ctx != nil {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
			}
			// Keep only the page-local resource name and object number here.
			// The canonical image payload is retained once in imageObjects,
			// rather than copied into every page's resource slice.
			image := page.images[imageIndex]
			samples := image.RGB
			if image.ColorSpace == graphics.ImageColorSpaceGray {
				samples = image.Gray
			}
			sampleDigest, alphaDigest := image.sampleDigest, image.alphaDigest
			if !image.sampleDigestsValid {
				sampleDigest = sha256.Sum256(samples)
				alphaDigest = [32]byte{}
				if len(image.Alpha) > 0 {
					alphaDigest = sha256.Sum256(image.Alpha)
				}
			}
			digest := pdfImageResourceDigestFromDigests(
				image.Width, image.Height, image.ColorSpace, sampleDigest, alphaDigest, len(image.Alpha) > 0,
			)
			// Interpolation changes how a PDF viewer reconstructs pixels. Keep
			// those variants in separate digest buckets rather than relying on
			// collision-chain equality checks to distinguish their semantics.
			digest = pdfImageRenderingDigest(digest, image.Interpolate)
			var existingImage pdfImageResource
			imageShared := false
			if candidateObject, ok := sharedImages[digest]; ok {
				candidate, exists := imageObjects[candidateObject]
				if !exists {
					return nil, fmt.Errorf("render: missing indexed PDF image object %d: %w", candidateObject, ErrInvalidOptions)
				}
				if equal, compareErr := pdfImageResourcesEqualContext(ctx, candidate, image); compareErr != nil {
					return nil, fmt.Errorf("render: compare PDF image resources: %w", compareErr)
				} else if equal {
					existingImage, imageShared = candidate, true
				} else {
					object, found, compareErr := findPDFImageResourceObjectContext(ctx, imageCollisions[digest], imageObjects, image)
					if compareErr != nil {
						return nil, fmt.Errorf("render: compare colliding PDF image resources: %w", compareErr)
					}
					if found {
						var exists bool
						existingImage, exists = imageObjects[object]
						if !exists {
							return nil, fmt.Errorf("render: missing colliding PDF image object %d: %w", object, ErrInvalidOptions)
						}
						imageShared = true
					}
				}
			}
			if imageShared {
				image.ObjectNumber = existingImage.ObjectNumber
				image.SoftMaskObjectNumber = existingImage.SoftMaskObjectNumber
			} else {
				image.ObjectNumber = nextObject
				nextObject++
				if len(image.Alpha) > 0 {
					maskDigest := pdfImageResourceDigestParts(
						image.Width, image.Height, true, sha256.Sum256(nil), alphaDigest,
					)
					maskShared := false
					if candidateImageObject, ok := sharedSoftMasks[maskDigest]; ok {
						candidate, exists := imageObjects[candidateImageObject]
						if !exists || candidate.SoftMaskObjectNumber == 0 {
							return nil, fmt.Errorf("render: missing indexed PDF soft-mask object: %w", ErrInvalidOptions)
						}
						if equal, compareErr := pdfSoftMaskResourcesEqualContext(ctx, pdfSoftMaskReference{
							width: candidate.Width, height: candidate.Height, alpha: candidate.Alpha,
						}, image.Width, image.Height, image.Alpha); compareErr != nil {
							return nil, fmt.Errorf("render: compare PDF soft-mask resources: %w", compareErr)
						} else if equal {
							image.SoftMaskObjectNumber = candidate.SoftMaskObjectNumber
							maskShared = true
						} else {
							object, found, compareErr := findPDFSoftMaskResourceObjectContext(
								ctx, softMaskCollisions[maskDigest], imageObjects,
								image.Width, image.Height, image.Alpha,
							)
							if compareErr != nil {
								return nil, fmt.Errorf("render: compare colliding PDF soft-mask resources: %w", compareErr)
							}
							if found {
								image.SoftMaskObjectNumber = object
								maskShared = true
							}
						}
					}
					if !maskShared {
						image.SoftMaskObjectNumber = nextObject
						nextObject++
						if _, exists := sharedSoftMasks[maskDigest]; exists {
							softMaskCollisions[maskDigest] = append(softMaskCollisions[maskDigest], image.ObjectNumber)
						} else {
							sharedSoftMasks[maskDigest] = image.ObjectNumber
						}
					}
				}
				if _, exists := sharedImages[digest]; exists {
					imageCollisions[digest] = append(imageCollisions[digest], image.ObjectNumber)
				} else {
					sharedImages[digest] = image.ObjectNumber
				}
				imageObjects[image.ObjectNumber] = image
			}
			resources[pageIndex].imageReferences = append(resources[pageIndex].imageReferences, pdfImageReference{
				Name: image.Name, ObjectNumber: image.ObjectNumber,
			})
		}
		// The canonical image object table and page-local object references now
		// own the image data needed for serialization. Drop this page's duplicate
		// resource structs (and their RGB/gray/alpha slice headers) immediately.
		pages[pageIndex].images = nil
	}
	// Resource discovery is complete. The canonical font/image object maps
	// and page-local resource references now own everything needed by the
	// serializer; discard digest buckets and collision chains before building
	// the PDF byte buffer so their map overhead does not overlap serialization.
	sharedImages = nil
	imageCollisions = nil
	sharedSoftMasks = nil
	softMaskCollisions = nil
	sharedFonts = nil
	sharedAlphas = nil
	fontNames = nil

	objectCount := nextObject - 1
	if err := validatePDFObjectAllocationsContext(ctx, resources, objectCount, imageObjects); err != nil {
		return nil, fmt.Errorf("render: invalid PDF object allocation: %w", err)
	}
	output := &pdfOutputBuffer{limit: maxOutputBytes}
	output.Write([]byte("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n"))
	offsets := make([]int, objectCount+1)
	if err := writePDFObjectString(output, offsets, 1, "<< /Type /Catalog /Pages 2 0 R >>"); err != nil {
		return nil, err
	}
	var kids strings.Builder
	kids.WriteByte('[')
	for index, resource := range resources {
		if index > 0 && index&63 == 0 && ctx != nil {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		fmt.Fprintf(&kids, " %d 0 R", resource.pageObject)
	}
	kids.WriteString(" ]")
	if err := writePDFObjectString(output, offsets, 2, fmt.Sprintf("<< /Type /Pages /Kids %s /Count %d >>", kids.String(), len(pages))); err != nil {
		return nil, err
	}
	for index, page := range pages {
		if ctx != nil { if err := ctx.Err(); err != nil { return nil, err } }
		var pageResources strings.Builder
		if len(resources[index].fonts) > 0 {
			pageResources.WriteString(" /Font <<")
			for itemIndex, font := range resources[index].fonts {
				if itemIndex > 0 && itemIndex&255 == 0 && ctx != nil {
					if err := ctx.Err(); err != nil {
						return nil, err
					}
				}
				fmt.Fprintf(&pageResources, " /%s %d 0 R", font.name, font.object)
			}
			pageResources.WriteString(" >>")
		}
		if len(resources[index].alphas) > 0 {
			pageResources.WriteString(" /ExtGState <<")
			for itemIndex, alpha := range resources[index].alphas {
				if itemIndex > 0 && itemIndex&255 == 0 && ctx != nil {
					if err := ctx.Err(); err != nil {
						return nil, err
					}
				}
				fmt.Fprintf(&pageResources, " /GS%03d %d 0 R", alpha.value, alpha.object)
			}
			pageResources.WriteString(" >>")
		}
		if len(resources[index].imageReferences) > 0 {
			pageResources.WriteString(" /XObject <<")
			for itemIndex, image := range resources[index].imageReferences {
				if itemIndex > 0 && itemIndex&255 == 0 && ctx != nil {
					if err := ctx.Err(); err != nil {
						return nil, err
					}
				}
				fmt.Fprintf(&pageResources, " /%s %d 0 R", image.Name, image.ObjectNumber)
			}
			pageResources.WriteString(" >>")
		}
		pageWidth, pageHeight := page.width, page.height
		if pageWidth == 0 {
			pageWidth = width
		}
		if pageHeight == 0 {
			pageHeight = height
		}
		if !finite(pageWidth, pageHeight) || pageWidth <= 0 || pageHeight <= 0 {
			return nil, fmt.Errorf("render: invalid PDF page dimensions on page %d", index+1)
		}
		pageObject := fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %s %s] /Resources <<%s >> /Contents %d 0 R >>", pdfFormatPreciseNumber(pageWidth), pdfFormatPreciseNumber(pageHeight), pageResources.String(), resources[index].contentObject)
		if err := writePDFObjectString(output, offsets, resources[index].pageObject, pageObject); err != nil {
			return nil, err
		}
		contentDictionary := fmt.Sprintf("<< /Length %d >>", len(page.content))
		if err := writePDFStreamObject(output, offsets, resources[index].contentObject, contentDictionary, page.content); err != nil {
			return nil, fmt.Errorf("render: write PDF page content: %w", err)
		}
		// The content stream is now copied into the output buffer. Release the
		// page-owned source bytes before image compression and PDF validation.
		pages[index].content = nil
	}
	// Object numbers are dense and bounded by objectCount. A direct
	// bitmap avoids four hash maps while tracking which shared resources
	// have already been serialized.
	const (
		writtenImage uint8 = 1 << iota
		writtenSoftMask
		writtenFont
		writtenAlpha
		writtenToUnicode
	)
	writtenObjects := make([]uint8, objectCount+1)
	for index := range resources {
		if index > 0 && index&63 == 0 && ctx != nil {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		for itemIndex, fontRef := range resources[index].fonts {
			if itemIndex > 0 && itemIndex&255 == 0 && ctx != nil {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
			}
			if writtenObjects[fontRef.object]&writtenFont != 0 {
				continue
			}
			writtenObjects[fontRef.object] |= writtenFont
			font, exists := fontObjects[fontRef.object]
			if !exists {
				return nil, fmt.Errorf("render: missing canonical PDF font object %d: %w", fontRef.object, ErrInvalidOptions)
			}
			encoding := "/Encoding /StandardEncoding"
			if font.EncodingSet {
				encoding = fmt.Sprintf("/Encoding << /Type /Encoding /BaseEncoding /StandardEncoding /Differences %s >>", pdfDifferencesForFont(font.Encoding, font.BaseFont))
			}
			body := fmt.Sprintf("<< /Type /Font /Subtype /Type1 /BaseFont /%s %s", font.BaseFont, encoding)
			if font.ToUnicodeObjectNumber != 0 {
				body += fmt.Sprintf(" /ToUnicode %d 0 R", font.ToUnicodeObjectNumber)
			}
			// Close the outer font dictionary independently. In particular,
			// never remove the trailing ">>" from a nested /Encoding dictionary
			// when adding the /ToUnicode reference.
			body += " >>"
			if err := writePDFObjectString(output, offsets, fontRef.object, body); err != nil {
				return nil, err
			}
			if font.ToUnicodeObjectNumber != 0 && writtenObjects[font.ToUnicodeObjectNumber]&writtenToUnicode == 0 {
				writtenObjects[font.ToUnicodeObjectNumber] |= writtenToUnicode
				if font.ToUnicode == nil {
					return nil, fmt.Errorf("render: missing canonical PDF ToUnicode payload for font object %d: %w", fontRef.object, ErrInvalidOptions)
				}
				cmapDictionary := fmt.Sprintf("<< /Length %d >>", len(font.ToUnicode.payload))
				if err := writePDFStreamObject(output, offsets, font.ToUnicodeObjectNumber, cmapDictionary, font.ToUnicode.payload); err != nil {
					return nil, fmt.Errorf("render: write PDF ToUnicode CMap: %w", err)
				}
			}
		}
		for itemIndex, alpha := range resources[index].alphas {
			if itemIndex > 0 && itemIndex&255 == 0 && ctx != nil {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
			}
			if writtenObjects[alpha.object]&writtenAlpha != 0 {
				continue
			}
			writtenObjects[alpha.object] |= writtenAlpha
			value := float64(alpha.value) / 255
			body := fmt.Sprintf("<< /Type /ExtGState /ca %.6f /CA %.6f >>", value, value)
			if err := writePDFObjectString(output, offsets, alpha.object, body); err != nil {
				return nil, err
			}
		}
		for itemIndex, imageReference := range resources[index].imageReferences {
			if itemIndex > 0 && itemIndex&255 == 0 && ctx != nil {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
			}
			image, exists := imageObjects[imageReference.ObjectNumber]
			if !exists {
				return nil, fmt.Errorf("render: missing canonical PDF image object %d: %w", imageReference.ObjectNumber, ErrInvalidOptions)
			}
			if writtenObjects[image.ObjectNumber]&writtenImage != 0 {
				continue
			}
			writtenObjects[image.ObjectNumber] |= writtenImage
			samples := image.RGB
			colorSpace := "/DeviceRGB"
			if image.ColorSpace == graphics.ImageColorSpaceGray {
				samples = image.Gray
				colorSpace = "/DeviceGray"
			}
			mask := ""
			if image.SoftMaskObjectNumber != 0 {
				mask = fmt.Sprintf(" /SMask %d 0 R", image.SoftMaskObjectNumber)
			}
			interpolate := ""
			if image.Interpolate { interpolate = " /Interpolate true" }
			imageDictionaryPrefix := fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace %s /BitsPerComponent 8 /Filter /FlateDecode /Length ", image.Width, image.Height, colorSpace)
			if err := writeCompressedPDFStreamObjectContext(ctx, output, offsets, image.ObjectNumber, imageDictionaryPrefix, mask+interpolate+" >>", samples); err != nil {
				return nil, fmt.Errorf("render: compress PDF image: %w", err)
			}
			if image.SoftMaskObjectNumber != 0 && writtenObjects[image.SoftMaskObjectNumber]&writtenSoftMask == 0 {
				writtenObjects[image.SoftMaskObjectNumber] |= writtenSoftMask
				maskDictionaryPrefix := fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceGray /BitsPerComponent 8 /Filter /FlateDecode /Length ", image.Width, image.Height)
				if err := writeCompressedPDFStreamObjectContext(ctx, output, offsets, image.SoftMaskObjectNumber, maskDictionaryPrefix, " >>", image.Alpha); err != nil {
					return nil, fmt.Errorf("render: compress PDF alpha: %w", err)
				}
			}
		}
	}
	if err := output.Err(); err != nil { return nil, err }
	xrefOffset := output.Len()
	objectExtents, err := pdfObjectExtentsContext(ctx, offsets, xrefOffset)
	if err != nil {
		return nil, fmt.Errorf("render: invalid PDF object offsets: %w", err)
	}
	if err := validatePDFWrittenObjectsWithExtentsContext(ctx, output.Bytes(), offsets, objectExtents); err != nil {
		return nil, fmt.Errorf("render: invalid PDF object offsets: %w", err)
	}
	if err := validatePDFObjectReferencesWithExtentsContext(ctx, output.Bytes(), offsets, xrefOffset, objectExtents); err != nil {
		return nil, fmt.Errorf("render: invalid PDF object reference: %w", err)
	}
	if err := validatePDFResourceObjectTypesContext(ctx, output.Bytes(), offsets, resources, xrefOffset, imageObjects); err != nil {
		return nil, fmt.Errorf("render: invalid PDF resource object type: %w", err)
	}
	// Resource payloads are no longer needed after stream serialization and
	// object-type validation; release the canonical image table before xref.
	imageObjects = nil
	resources = nil
	if err := growPDFCrossReference(output, objectCount, output.Len()); err != nil {
		return nil, err
	}
	fmt.Fprintf(output, "xref\n0 %d\n0000000000 65535 f \n", objectCount+1)
	for number := 1; number <= objectCount; number++ {
		if number > 1 && number&255 == 0 && ctx != nil {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		fmt.Fprintf(output, "%010d 00000 n \n", offsets[number])
	}
	fmt.Fprintf(output, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", objectCount+1, xrefOffset)
	if err := output.Err(); err != nil { return nil, err }
	if err := validatePDFCrossReferenceContext(ctx, output.Bytes(), offsets, xrefOffset); err != nil {
		return nil, fmt.Errorf("render: invalid PDF cross-reference table: %w", err)
	}
	return output.Bytes(), nil
}

type pdfRasterPage struct {
	width, height int
	rgb, alpha []byte
	imageDigest, maskDigest [32]byte
	imageObject, maskObject, pageObject, contentObject int
}

// validatePDFRasterPages checks the image payload and indirect-object graph
// before the raster PDF serializer writes any objects. Keep this invariant
// set aligned with validatePDFImageResources and validatePDFObjectAllocations
// used by the vector PDF backend.
func validatePDFRasterPageStructure(pages []pdfRasterPage, objectCount int) error {
	return validatePDFRasterPageStructureContext(nil, pages, objectCount)
}

func validatePDFRasterPageStructureContext(ctx context.Context, pages []pdfRasterPage, objectCount int) error {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	if len(pages) == 0 || objectCount < 2 {
		return ErrInvalidOptions
	}
	maxIntValue := int(^uint(0) >> 1)
	if len(pages) > (maxIntValue-2)/4 {
		return ErrInvalidOptions
	}
	// At most two page-local objects and one image plus one optional mask
	// per page can be allocated. Reject untrusted counts before sizing seen.
	maxObjectCount := 2 + len(pages)*4
	if objectCount < 2 || objectCount > maxObjectCount {
		return ErrInvalidOptions
	}
	const (
		rasterObjectExclusive byte = iota + 1
		rasterObjectImage
		rasterObjectSoftMask
	)
	owners := make([]byte, objectCount+1)
	markExclusive := func(number int) error {
		if number < 3 || number > objectCount || owners[number] != 0 {
			return ErrInvalidOptions
		}
		owners[number] = rasterObjectExclusive
		return nil
	}
	markShared := func(number int, kind byte) error {
		if number < 3 || number > objectCount {
			return ErrInvalidOptions
		}
		if owners[number] == 0 {
			owners[number] = kind
			return nil
		}
		if owners[number] != kind || kind == rasterObjectExclusive {
			return ErrInvalidOptions
		}
		return nil
	}
	type rasterResource struct {
		width, height int
		imageDigest [32]byte
		maskObject int
	}
	type rasterSoftMask struct {
		width, height int
		digest [32]byte
	}
	resources := make(map[int]rasterResource, len(pages))
	softMasks := make(map[int]rasterSoftMask, len(pages))
	for index, page := range pages {
		if index > 0 && index&63 == 0 && ctx != nil {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		if page.width <= 0 || page.height <= 0 {
			return ErrInvalidOptions
		}
		if err := markExclusive(page.pageObject); err != nil {
			return err
		}
		if err := markExclusive(page.contentObject); err != nil {
			return err
		}
		if err := markShared(page.imageObject, rasterObjectImage); err != nil {
			return err
		}
		if existing, ok := resources[page.imageObject]; ok {
			if existing.width != page.width || existing.height != page.height ||
				existing.imageDigest != page.imageDigest || existing.maskObject != page.maskObject {
				return ErrInvalidOptions
			}
		} else {
			resources[page.imageObject] = rasterResource{
				width: page.width, height: page.height,
				imageDigest: page.imageDigest, maskObject: page.maskObject,
			}
		}
		if page.maskObject != 0 {
			if err := markShared(page.maskObject, rasterObjectSoftMask); err != nil {
				return err
			}
			candidate := rasterSoftMask{width: page.width, height: page.height, digest: page.maskDigest}
			if existing, ok := softMasks[page.maskObject]; ok {
				if existing != candidate {
					return ErrInvalidOptions
				}
			} else {
				softMasks[page.maskObject] = candidate
			}
		}
	}
	for number := 3; number <= objectCount; number++ {
		if number > 3 && number&255 == 0 && ctx != nil {
			if err := ctx.Err(); err != nil {
				return err
			}
		}
		if owners[number] == 0 {
			return ErrInvalidOptions
		}
	}
	return nil
}

func validatePDFRasterPageSamples(page pdfRasterPage) error {
	maxIntValue := int(^uint(0) >> 1)
	width, height := int64(page.width), int64(page.height)
	if width <= 0 || height <= 0 || width > int64(maxIntValue)/height || width*height > int64(maxIntValue)/3 {
		return ErrInvalidOptions
	}
	pixels := width * height
	if int64(len(page.rgb)) != pixels*3 ||
		(len(page.alpha) != 0 && int64(len(page.alpha)) != pixels) ||
		(len(page.alpha) != 0) != (page.maskObject != 0) {
		return ErrInvalidOptions
	}
	return nil
}

// validatePDFRasterPages checks image payloads and the indirect-object graph
// before the raster PDF serializer writes any objects.
func validatePDFRasterPages(pages []pdfRasterPage, objectCount int) error {
	if err := validatePDFRasterPageStructure(pages, objectCount); err != nil {
		return err
	}
	for _, page := range pages {
		if err := validatePDFRasterPageSamples(page); err != nil {
			return err
		}
	}
	return nil
}

func validPDFRGBAPixelBuffer(pixels *image.RGBA) bool {
	if pixels == nil || pixels.Bounds().Empty() {
		return false
	}
	bounds := pixels.Bounds()
	width, height := int64(bounds.Dx()), int64(bounds.Dy())
	stride := int64(pixels.Stride)
	maxInt := int64(^uint(0) >> 1)
	if width <= 0 || height <= 0 || stride <= 0 || width > maxInt/4 {
		return false
	}
	rowBytes := width * 4
	if stride < rowBytes || height-1 > (maxInt-rowBytes)/stride {
		return false
	}
	required := (height-1)*stride + rowBytes
	return required <= int64(len(pixels.Pix))
}


// pdfUnpremultiplyRGBA converts premultiplied 8-bit RGBA samples to straight
// 8-bit RGB using the same 16-bit intermediate and truncation as
// color.NRGBAModel.Convert. Keeping this quantization consistent across PDF
// raster and vector image paths avoids backend-specific one-channel shifts.
func pdfUnpremultiplyRGBA(red, green, blue, alpha byte) (byte, byte, byte) {
	if alpha == 0 {
		return 0, 0, 0
	}
	if alpha == 255 {
		return red, green, blue
	}
	unpremultiply := func(channel byte) byte {
		return byte((uint32(channel) * 0xffff / uint32(alpha)) >> 8)
	}
	return unpremultiply(red), unpremultiply(green), unpremultiply(blue)
}

func pdfRasterPixelSamples(pixels *image.RGBA) ([]byte, []byte, error) {
	return pdfRasterPixelSamplesContext(nil, pixels)
}

func pdfRasterPixelSamplesContext(ctx context.Context, pixels *image.RGBA) ([]byte, []byte, error) {
	return pdfRasterPixelSamplesModeContext(ctx, pixels, true)
}

// pdfRasterRGBSamplesContext converts only the color plane. It is used when a
// page reuses an already materialized soft mask, avoiding a temporary alpha
// allocation that would immediately be discarded.
func pdfRasterRGBSamplesContext(ctx context.Context, pixels *image.RGBA) ([]byte, error) {
	rgb, _, err := pdfRasterPixelSamplesModeContext(ctx, pixels, false)
	return rgb, err
}

func pdfRasterPixelSamplesModeContext(ctx context.Context, pixels *image.RGBA, includeAlpha bool) ([]byte, []byte, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, nil, err
		}
	}
	if !validPDFRGBAPixelBuffer(pixels) {
		return nil, nil, ErrInvalidOptions
	}
	bounds := pixels.Bounds()
	width, height := int64(bounds.Dx()), int64(bounds.Dy())
	maxInt := int64(^uint(0) >> 1)
	if width > maxInt/3/height {
		return nil, nil, ErrInvalidOptions
	}
	pixelCount := int(width * height)
	rgb := make([]byte, pixelCount*3)
	var alpha []byte
	rgbOffset, alphaOffset := 0, 0
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		if ctx != nil {
			if err := ctx.Err(); err != nil {
				return nil, nil, err
			}
		}
		rowOffset := pixels.PixOffset(bounds.Min.X, y)
		for column := 0; column < bounds.Dx(); column++ {
			if ctx != nil && column > 0 && column%4096 == 0 {
				if err := ctx.Err(); err != nil {
					return nil, nil, err
				}
			}
			offset := rowOffset + column*4
			red, green, blue := pdfUnpremultiplyRGBA(pixels.Pix[offset], pixels.Pix[offset+1], pixels.Pix[offset+2], pixels.Pix[offset+3])
			rgb[rgbOffset], rgb[rgbOffset+1], rgb[rgbOffset+2] = red, green, blue
			if includeAlpha && pixels.Pix[offset+3] != 255 && alpha == nil {
				alpha = make([]byte, pixelCount)
				for index := 0; index < alphaOffset; index++ {
					if ctx != nil && index > 0 && index%4096 == 0 {
						if err := ctx.Err(); err != nil {
							return nil, nil, err
						}
					}
					alpha[index] = 255
				}
			}
			if includeAlpha && alpha != nil {
				alpha[alphaOffset] = pixels.Pix[offset+3]
			}
			rgbOffset += 3
			alphaOffset++
		}
	}
	return rgb, alpha, nil
}

func pdfRasterHasTransparency(pixels *image.RGBA) (bool, error) {
	if !validPDFRGBAPixelBuffer(pixels) {
		return false, ErrInvalidOptions
	}
	bounds := pixels.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		rowOffset := pixels.PixOffset(bounds.Min.X, y)
		for x := 0; x < bounds.Dx(); x++ {
			if pixels.Pix[rowOffset+x*4+3] != 255 {
				return true, nil
			}
		}
	}
	return false, nil
}

func buildRasterPagesPDF(surfaces []*raster.Surface, pageWidth, pageHeight float64) ([]byte, error) {
	return buildRasterPagesPDFContext(nil, surfaces, pageWidth, pageHeight)
}

func pdfRasterPixelsEqualContext(ctx context.Context, left, right *image.RGBA) (bool, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil { return false, err }
	}
	if !validPDFRGBAPixelBuffer(left) || !validPDFRGBAPixelBuffer(right) {
		return false, ErrInvalidOptions
	}
	leftBounds, rightBounds := left.Bounds(), right.Bounds()
	if leftBounds.Dx() != rightBounds.Dx() || leftBounds.Dy() != rightBounds.Dy() {
		return false, nil
	}
	for row := 0; row < leftBounds.Dy(); row++ {
		if ctx != nil {
			if err := ctx.Err(); err != nil { return false, err }
		}
		leftOffset := left.PixOffset(leftBounds.Min.X, leftBounds.Min.Y+row)
		rightOffset := right.PixOffset(rightBounds.Min.X, rightBounds.Min.Y+row)
		for column := 0; column < leftBounds.Dx(); column++ {
			if ctx != nil && column > 0 && column%4096 == 0 {
				if err := ctx.Err(); err != nil { return false, err }
			}
			lo, ro := leftOffset+column*4, rightOffset+column*4
			lr, lg, lb := pdfUnpremultiplyRGBA(left.Pix[lo], left.Pix[lo+1], left.Pix[lo+2], left.Pix[lo+3])
			rr, rg, rb := pdfUnpremultiplyRGBA(right.Pix[ro], right.Pix[ro+1], right.Pix[ro+2], right.Pix[ro+3])
			if lr != rr || lg != rg || lb != rb || left.Pix[lo+3] != right.Pix[ro+3] {
				return false, nil
			}
		}
	}
	return true, nil
}

func pdfRasterAlphaEqualContext(ctx context.Context, left, right *image.RGBA) (bool, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil { return false, err }
	}
	if !validPDFRGBAPixelBuffer(left) || !validPDFRGBAPixelBuffer(right) {
		return false, ErrInvalidOptions
	}
	leftBounds, rightBounds := left.Bounds(), right.Bounds()
	if leftBounds.Dx() != rightBounds.Dx() || leftBounds.Dy() != rightBounds.Dy() {
		return false, nil
	}
	for row := 0; row < leftBounds.Dy(); row++ {
		if ctx != nil {
			if err := ctx.Err(); err != nil { return false, err }
		}
		leftOffset := left.PixOffset(leftBounds.Min.X, leftBounds.Min.Y+row)
		rightOffset := right.PixOffset(rightBounds.Min.X, rightBounds.Min.Y+row)
		for column := 0; column < leftBounds.Dx(); column++ {
			if ctx != nil && column > 0 && column%4096 == 0 {
				if err := ctx.Err(); err != nil { return false, err }
			}
			if left.Pix[leftOffset+column*4+3] != right.Pix[rightOffset+column*4+3] {
				return false, nil
			}
		}
	}
	return true, nil
}

func buildRasterPagesPDFContext(ctx context.Context, surfaces []*raster.Surface, pageWidth, pageHeight float64) ([]byte, error) {
	return buildRasterPagesPDFWithDigestContext(ctx, surfaces, pageWidth, pageHeight, pdfImagePixelsDigestsContext)
}

type pdfRasterDigestFunc func(context.Context, *image.RGBA, graphics.ImageColorSpace) ([32]byte, bool, [32]byte, error)

func buildRasterPagesPDFWithDigestContext(ctx context.Context, surfaces []*raster.Surface, pageWidth, pageHeight float64, digestPixels pdfRasterDigestFunc) ([]byte, error) {
	if digestPixels == nil {
		return nil, ErrInvalidOptions
	}
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	if len(surfaces) == 0 || !finite(pageWidth, pageHeight) || pageWidth <= 0 || pageHeight <= 0 {
		return nil, ErrInvalidOptions
	}
	// Each page needs page/content objects and one image plus an optional
	// soft-mask object. Bound the arithmetic before allocating object tables.
	maxInt := int(^uint(0) >> 1)
	if len(surfaces) > (maxInt-3)/4 {
		return nil, ErrInvalidOptions
	}
	// Inspect pixels without materializing converted samples. Identical
	// normalized RGB/alpha payloads (including dimensions and transparency)
	// share one image/soft-mask pair across pages.
	pages := make([]pdfRasterPage, len(surfaces))
	nextObject := 3
	// Grow digest indexes with observed unique resources instead of
	// reserving space for every page. Documents with many repeated pages
	// should not pay the full-page-count map allocation twice.
	indexCapacity := pdfInitialResourceIndexCapacity(len(surfaces))
	resourceIndexesByDigest := make(map[[32]byte][]int, indexCapacity)
	// Most opaque raster PDFs have no soft-mask resources. Keep this index
	// nil until the first transparent page actually needs a mask candidate.
	var sharedSoftMaskIndexes map[[32]byte][]int
	uniqueImageCount, uniqueSoftMaskCount := 0, 0
	for i, surface := range surfaces {
		if ctx != nil {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		if surface == nil || surface.RGBA() == nil || surface.Bounds().Empty() {
			return nil, ErrInvalidOptions
		}
		bounds := surface.Bounds()
		if !validPDFRGBAPixelBuffer(surface.RGBA()) {
			return nil, fmt.Errorf("render: inspect PDF raster page %d: %w", i+1, ErrInvalidOptions)
		}
		page := pdfRasterPage{width: bounds.Dx(), height: bounds.Dy(), pageObject: nextObject}
		nextObject++
		page.contentObject = nextObject
		nextObject++
		pages[i] = page
	}
	for i, surface := range surfaces {
		if ctx != nil {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		digest, hasTransparency, alphaDigest, digestErr := digestPixels(ctx, surface.RGBA(), graphics.ImageColorSpaceRGB)
		if digestErr != nil {
			return nil, fmt.Errorf("render: inspect PDF raster page %d digest: %w", i+1, digestErr)
		}
		pages[i].imageDigest = digest
		imageReused := false
		for _, candidateIndex := range resourceIndexesByDigest[digest] {
			if candidateIndex < 0 || candidateIndex >= i {
				return nil, ErrInvalidOptions
			}
			equal, compareErr := pdfRasterPixelsEqualContext(ctx, surfaces[candidateIndex].RGBA(), surface.RGBA())
			if compareErr != nil {
				return nil, fmt.Errorf("render: compare PDF raster page %d image candidate: %w", i+1, compareErr)
			}
			if equal {
				pages[i].imageObject = pages[candidateIndex].imageObject
				pages[i].maskObject = pages[candidateIndex].maskObject
				pages[i].maskDigest = pages[candidateIndex].maskDigest
				imageReused = true
				break
			}
		}
		if imageReused {
			continue
		}
		pages[i].imageObject = nextObject
		nextObject++
		uniqueImageCount++
		if hasTransparency {
			pages[i].maskDigest = alphaDigest
			maskKey := pdfImageResourceDigestParts(pages[i].width, pages[i].height, true, sha256.Sum256(nil), alphaDigest)
			maskReused := false
			for _, candidateIndex := range sharedSoftMaskIndexes[maskKey] {
				if candidateIndex < 0 || candidateIndex >= i {
					return nil, ErrInvalidOptions
				}
				equal, compareErr := pdfRasterAlphaEqualContext(ctx, surfaces[candidateIndex].RGBA(), surface.RGBA())
				if compareErr != nil {
					return nil, fmt.Errorf("render: compare PDF raster page %d soft-mask candidate: %w", i+1, compareErr)
				}
				if equal {
					pages[i].maskObject = pages[candidateIndex].maskObject
					maskReused = true
					break
				}
			}
			if !maskReused {
				pages[i].maskObject = nextObject
				nextObject++
				uniqueSoftMaskCount++
				if sharedSoftMaskIndexes == nil {
					sharedSoftMaskIndexes = make(map[[32]byte][]int, indexCapacity)
				}
				sharedSoftMaskIndexes[maskKey] = append(sharedSoftMaskIndexes[maskKey], i)
			}
		}
		resourceIndexesByDigest[digest] = append(resourceIndexesByDigest[digest], i)
	}
	objectCount := nextObject - 1
	if err := validatePDFRasterPageStructureContext(ctx, pages, objectCount); err != nil {
		return nil, fmt.Errorf("render: invalid raster PDF image resources: %w", err)
	}
	// Digest buckets are only needed while assigning shared object numbers.
	// Drop their page-index slices before allocating potentially large samples.
	resourceIndexesByDigest = nil
	sharedSoftMaskIndexes = nil
	pdfPageResources := make([]pdfVectorPageResources, len(pages))
	imagePayloads := make(map[int]pdfImageResource, uniqueImageCount)
	alphaSamplesByObject := make(map[int][]byte, uniqueSoftMaskCount)
	for index, page := range pages {
		if ctx != nil {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		if _, exists := imagePayloads[page.imageObject]; !exists {
			var rgbSamples, alphaSamples []byte
			var sampleErr error
			if page.maskObject != 0 {
				if sharedAlpha, exists := alphaSamplesByObject[page.maskObject]; exists {
					rgbSamples, sampleErr = pdfRasterRGBSamplesContext(ctx, surfaces[index].RGBA())
					alphaSamples = sharedAlpha
				} else {
					rgbSamples, alphaSamples, sampleErr = pdfRasterPixelSamplesContext(ctx, surfaces[index].RGBA())
					if sampleErr == nil {
						alphaSamplesByObject[page.maskObject] = alphaSamples
					}
				}
			} else {
				rgbSamples, alphaSamples, sampleErr = pdfRasterPixelSamplesContext(ctx, surfaces[index].RGBA())
			}
			if sampleErr != nil {
				return nil, fmt.Errorf("render: inspect PDF raster page %d samples: %w", index+1, sampleErr)
			}
			imagePayloads[page.imageObject] = pdfImageResource{
				Width: page.width, Height: page.height,
					RGB: rgbSamples, Alpha: alphaSamples,
				ColorSpace: graphics.ImageColorSpaceRGB,
				ObjectNumber: page.imageObject,
				SoftMaskObjectNumber: page.maskObject,
			}
		}
		pdfPageResources[index] = pdfVectorPageResources{
			pageObject: page.pageObject,
			contentObject: page.contentObject,
			imageReferences: []pdfImageReference{{Name: fmt.Sprintf("Im%d", index+1), ObjectNumber: page.imageObject}},
		}
	}
	// The alpha index only aliases slices now owned by imagePayloads.
	alphaSamplesByObject = nil
	var output bytes.Buffer
	output.Write([]byte("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n"))
	offsets := make([]int, objectCount+1)
	writeObject := func(number int, body []byte) {
		offsets[number] = output.Len()
		fmt.Fprintf(&output, "%d 0 obj\n", number)
		output.Write(body)
		output.WriteString("\nendobj\n")
	}
	writeObjectString := func(number int, body string) {
		offsets[number] = output.Len()
		fmt.Fprintf(&output, "%d 0 obj\n", number)
		output.WriteString(body)
		output.WriteString("\nendobj\n")
	}
	writeContentStream := func(number int, content string) {
		offsets[number] = output.Len()
		fmt.Fprintf(&output, "%d 0 obj\n", number)
		fmt.Fprintf(&output, "<< /Length %d >>\nstream\n", len(content))
		output.WriteString(content)
		output.WriteString("endstream\nendobj\n")
	}

	writeObject(1, []byte("<< /Type /Catalog /Pages 2 0 R >>"))
	var kids strings.Builder
	kids.WriteString("[")
	for _, page := range pages {
		fmt.Fprintf(&kids, " %d 0 R", page.pageObject)
	}
	kids.WriteString(" ]")
	writeObject(2, []byte(fmt.Sprintf("<< /Type /Pages /Kids %s /Count %d >>", kids.String(), len(pages))))
	writtenImageObjects := make(map[int]struct{}, uniqueImageCount)
	writtenSoftMaskObjects := make(map[int]struct{}, uniqueSoftMaskCount)
	for index, page := range pages {
		if ctx != nil {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		content := fmt.Sprintf("q\n%s 0 0 %s 0 0 cm\n/Im%d Do\nQ\n", pdfFormatPreciseNumber(pageWidth), pdfFormatPreciseNumber(pageHeight), index+1)
		pageResourceDictionary := fmt.Sprintf("<< /XObject << /Im%d %d 0 R >> >>", index+1, page.imageObject)
		pageObject := fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %s %s] /Resources %s /Contents %d 0 R >>", pdfFormatPreciseNumber(pageWidth), pdfFormatPreciseNumber(pageHeight), pageResourceDictionary, page.contentObject)
		writeObjectString(page.pageObject, pageObject)
		writeContentStream(page.contentObject, content)

		pixels := surfaces[index].RGBA()
		if !validPDFRGBAPixelBuffer(pixels) {
			return nil, fmt.Errorf("render: encode PDF raster page %d: %w", index+1, ErrInvalidOptions)
		}
		// Resource validation already materialized the canonical samples. Reuse
		// those exact bytes for compression instead of converting the source
		// pixels a second time during serialization.
		imagePayload, hasImagePayload := imagePayloads[page.imageObject]
		if !hasImagePayload {
			return nil, fmt.Errorf("render: missing PDF raster image payload for object %d: %w", page.imageObject, ErrInvalidOptions)
		}
		if _, alreadyWritten := writtenImageObjects[page.imageObject]; !alreadyWritten {
			maskEntry := ""
			if page.maskObject != 0 {
				maskEntry = fmt.Sprintf(" /SMask %d 0 R", page.maskObject)
			}
			imageDictionaryPrefix := fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceRGB /BitsPerComponent 8 /Filter /FlateDecode /Length ", page.width, page.height)
			if err := writeCompressedPDFStreamObjectContext(ctx, &output, offsets, page.imageObject, imageDictionaryPrefix, maskEntry+" >>", imagePayload.RGB); err != nil {
				return nil, fmt.Errorf("render: compress PDF page image: %w", err)
			}
			writtenImageObjects[page.imageObject] = struct{}{}
		}
		if page.maskObject != 0 {
			if _, alreadyWritten := writtenSoftMaskObjects[page.maskObject]; !alreadyWritten {
				if len(imagePayload.Alpha) != page.width*page.height {
					return nil, fmt.Errorf("render: invalid PDF raster alpha payload for object %d: %w", page.imageObject, ErrInvalidOptions)
				}
				maskDictionaryPrefix := fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceGray /BitsPerComponent 8 /Filter /FlateDecode /Length ", page.width, page.height)
				if err := writeCompressedPDFStreamObjectContext(ctx, &output, offsets, page.maskObject, maskDictionaryPrefix, " >>", imagePayload.Alpha); err != nil {
					return nil, fmt.Errorf("render: compress PDF page alpha: %w", err)
				}
				writtenSoftMaskObjects[page.maskObject] = struct{}{}
			}
		}
	}
	// Source surfaces and page records are no longer needed once every page
	// stream has been emitted; resource validation uses the compact reference
	// table and canonical sample payloads below.
	surfaces = nil
	pages = nil
	writtenImageObjects = nil
	writtenSoftMaskObjects = nil
	xrefOffset := output.Len()
	// Share one physical-order index across object-boundary and reference
	// validation. The vector serializer already does this; rebuilding and
	// sorting the same offset table twice adds avoidable allocations here.
	objectExtents, err := pdfObjectExtentsContext(ctx, offsets, xrefOffset)
	if err != nil {
		return nil, fmt.Errorf("render: invalid PDF object offsets: %w", err)
	}
	if err := validatePDFWrittenObjectsWithExtentsContext(ctx, output.Bytes(), offsets, objectExtents); err != nil {
		return nil, fmt.Errorf("render: invalid PDF object offsets: %w", err)
	}
	if err := validatePDFObjectReferencesWithExtentsContext(ctx, output.Bytes(), offsets, xrefOffset, objectExtents); err != nil {
		return nil, fmt.Errorf("render: invalid PDF object reference: %w", err)
	}
	if err := validatePDFResourceObjectTypesContext(ctx, output.Bytes(), offsets, pdfPageResources, xrefOffset, imagePayloads); err != nil {
		return nil, fmt.Errorf("render: invalid PDF resource object type: %w", err)
	}
	// Resource payloads and page-reference tables are no longer needed after
	// stream validation. Release full RGB/Alpha sample buffers before xref
	// construction, which can be substantial for documents with many objects.
	imagePayloads = nil
	pdfPageResources = nil
	if err := growPDFCrossReference(&output, objectCount, output.Len()); err != nil {
		return nil, err
	}
	fmt.Fprintf(&output, "xref\n0 %d\n0000000000 65535 f \n", objectCount+1)
	for number := 1; number <= objectCount; number++ {
		fmt.Fprintf(&output, "%010d 00000 n \n", offsets[number])
	}
	fmt.Fprintf(&output, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", objectCount+1, xrefOffset)
	if err := validatePDFCrossReferenceContext(ctx, output.Bytes(), offsets, xrefOffset); err != nil {
		return nil, fmt.Errorf("render: invalid PDF cross-reference table: %w", err)
	}
	return output.Bytes(), nil
}

func pdfContent(operations []graphics.PaintOperation, pixelWidth, pixelHeight, pageWidth, pageHeight float64) ([]byte, error) {
	events := make([]paintEvent, 0, len(operations))
	for i := range operations {
		operation := operations[i]
		events = append(events, paintEvent{sequence: operation.Sequence, paint: &operation})
	}
	content, _, err := pdfContentOrdered(events, pixelWidth, pixelHeight, pageWidth, pageHeight)
	return content, err
}

type pdfFontResource struct {
	BaseFont string
	Encoding [256]string
	EncodingSet bool
	ToUnicode []byte
	ToUnicodeMap map[byte]rune
	ToUnicodeSequences map[byte][]rune
	ToUnicodeObjectNumber int
}

type pdfImageResource struct {
	Name                 string
	Width                int
	Height               int
	RGB                  []byte
	Gray                 []byte
	ColorSpace           graphics.ImageColorSpace
	Interpolate          bool
	Alpha                []byte
	ObjectNumber         int
	SoftMaskObjectNumber int
	sampleDigest         [32]byte
	alphaDigest          [32]byte
	sampleDigestsValid   bool
}

// pdfSerializedFont stores the data needed to write a canonical font object.
// Page resource tables keep only pdfFontReference values, so shared fonts do
// not retain a full encoding vector once per page.
type pdfSerializedFont struct {
	BaseFont string
	Encoding [256]string
	EncodingSet bool
	ToUnicode *pdfToUnicodePayload
	ToUnicodeObjectNumber int
}

func pdfContentOrdered(events []paintEvent, pixelWidth, pixelHeight, pageWidth, pageHeight float64) ([]byte, map[string]pdfFontResource, error) {
	content, fonts, _, err := pdfContentOrderedWithImages(events, pixelWidth, pixelHeight, pageWidth, pageHeight)
	return content, fonts, err
}


func boolPDFKeyCount(value bool) int {
	if value { return 1 }
	return 0
}

// pdfImageRenderingDigest keeps otherwise identical image resources separate
// when their PDF interpolation semantics differ.
func pdfImageRenderingDigest(digest [32]byte, interpolate bool) [32]byte {
	if !interpolate { return digest }
	// The interpolation marker and sample digest have a fixed-size encoding;
	// hash it directly to avoid allocating a streaming hasher on every image.
	var payload [33]byte
	payload[0] = 1
	copy(payload[1:], digest[:])
	return sha256.Sum256(payload[:])
}

func pdfImageResourceDigest(width, height int, rgb, alpha []byte) [32]byte {
	return pdfImageResourceDigestWithColorSpace(width, height, graphics.ImageColorSpaceRGB, rgb, alpha)
}

func pdfImageResourceDigestWithColorSpace(width, height int, colorSpace graphics.ImageColorSpace, samples, alpha []byte) [32]byte {
	var alphaDigest [32]byte
	if len(alpha) > 0 {
		alphaDigest = sha256.Sum256(alpha)
	}
	return pdfImageResourceDigestFromDigests(
		width, height, colorSpace, sha256.Sum256(samples), alphaDigest, len(alpha) > 0,
	)
}

func pdfImageResourceDigestFromDigests(width, height int, colorSpace graphics.ImageColorSpace, sampleDigest, alphaDigest [32]byte, hasAlpha bool) [32]byte {
	base := pdfImageResourceDigestParts(width, height, hasAlpha, sampleDigest, alphaDigest)
	if colorSpace == graphics.ImageColorSpaceRGB {
		return base
	}
	var payload [33]byte
	payload[0] = byte(colorSpace)
	copy(payload[1:], base[:])
	return sha256.Sum256(payload[:])
}

func pdfImageResourceDigestParts(width, height int, hasAlpha bool, rgbDigest, alphaDigest [32]byte) [32]byte {
	// Hash the independently streamed sample digests behind a fixed-width
	// header. This lets callers fingerprint pixels without materializing RGB
	// and alpha byte slices for images that already have a cached resource.
	var payload [81]byte
	binary.LittleEndian.PutUint64(payload[0:8], uint64(width))
	binary.LittleEndian.PutUint64(payload[8:16], uint64(height))
	if hasAlpha {
		payload[16] = 1
	}
	copy(payload[17:49], rgbDigest[:])
	payloadLength := 49
	if hasAlpha {
		copy(payload[49:81], alphaDigest[:])
		payloadLength = len(payload)
	}
	return sha256.Sum256(payload[:payloadLength])
}

func pdfImagePixelsAlphaDigest(pixels *image.RGBA) ([32]byte, bool) {
	digest, ok, _ := pdfImagePixelsAlphaDigestContext(nil, pixels)
	return digest, ok
}

func pdfImagePixelsAlphaDigestContext(ctx context.Context, pixels *image.RGBA) ([32]byte, bool, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return [32]byte{}, false, err
		}
	}
	if !validPDFRGBAPixelBuffer(pixels) {
		return [32]byte{}, false, ErrInvalidOptions
	}
	bounds := pixels.Bounds()
	hasAlpha := false
	for y := bounds.Min.Y; y < bounds.Max.Y && !hasAlpha; y++ {
		if ctx != nil {
			if err := ctx.Err(); err != nil {
				return [32]byte{}, false, err
			}
		}
		rowOffset := pixels.PixOffset(bounds.Min.X, y)
		for x := 0; x < bounds.Dx(); x++ {
			if ctx != nil && x > 0 && x%4096 == 0 {
				if err := ctx.Err(); err != nil {
					return [32]byte{}, false, err
				}
			}
			if pixels.Pix[rowOffset+x*4+3] != 255 {
				hasAlpha = true
				break
			}
		}
	}
	if !hasAlpha {
		return [32]byte{}, false, nil
	}
	hash := sha256.New()
	row := make([]byte, bounds.Dx())
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		if ctx != nil {
			if err := ctx.Err(); err != nil {
				return [32]byte{}, false, err
			}
		}
		rowOffset := pixels.PixOffset(bounds.Min.X, y)
		for x := 0; x < bounds.Dx(); x++ {
			if ctx != nil && x > 0 && x%4096 == 0 {
				if err := ctx.Err(); err != nil {
					return [32]byte{}, false, err
				}
			}
			row[x] = pixels.Pix[rowOffset+x*4+3]
		}
		_, _ = hash.Write(row)
	}
	var digest [32]byte
	copy(digest[:], hash.Sum(nil))
	return digest, true, nil
}

func pdfImagePixelsDigest(pixels *image.RGBA) ([32]byte, bool) {
	return pdfImagePixelsDigestWithColorSpace(pixels, graphics.ImageColorSpaceRGB)
}

func pdfImagePixelsDigestWithColorSpace(pixels *image.RGBA, colorSpace graphics.ImageColorSpace) ([32]byte, bool) {
	digest, hasAlpha, _ := pdfImagePixelsDigestWithColorSpaceContext(nil, pixels, colorSpace)
	return digest, hasAlpha
}

func pdfImagePixelsDigestWithColorSpaceContext(ctx context.Context, pixels *image.RGBA, colorSpace graphics.ImageColorSpace) ([32]byte, bool, error) {
	digest, hasAlpha, _, err := pdfImagePixelsDigestsContext(ctx, pixels, colorSpace)
	return digest, hasAlpha, err
}

func pdfImagePixelsDigestsContext(ctx context.Context, pixels *image.RGBA, colorSpace graphics.ImageColorSpace) ([32]byte, bool, [32]byte, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return [32]byte{}, false, [32]byte{}, err
		}
	}
	if !validPDFRGBAPixelBuffer(pixels) {
		return [32]byte{}, false, [32]byte{}, ErrInvalidOptions
	}
	bounds := pixels.Bounds()
	rgbHash := sha256.New()
	// Hash the exact samples written to the PDF. DeviceGray stores only the
	// normalized red component, while DeviceRGB stores all three components.
	// Batch writes by scanline to keep scratch memory bounded by image width.
	sampleRowSize := bounds.Dx() * 3
	if colorSpace == graphics.ImageColorSpaceGray {
		sampleRowSize = bounds.Dx()
	}
	sampleRow := make([]byte, sampleRowSize)
	var alphaHash hash.Hash
	var alphaRow []byte
	hasAlpha := false
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		if ctx != nil {
			if err := ctx.Err(); err != nil {
				return [32]byte{}, false, [32]byte{}, err
			}
		}
		rowOffset := pixels.PixOffset(bounds.Min.X, y)
		for column := 0; column < bounds.Dx(); column++ {
			if ctx != nil && column > 0 && column%4096 == 0 {
				if err := ctx.Err(); err != nil {
					return [32]byte{}, false, [32]byte{}, err
				}
			}
			offset := rowOffset + column*4
			red, green, blue := pdfUnpremultiplyRGBA(pixels.Pix[offset], pixels.Pix[offset+1], pixels.Pix[offset+2], pixels.Pix[offset+3])
			if colorSpace == graphics.ImageColorSpaceGray {
				sampleRow[column] = red
			} else {
				sampleOffset := column * 3
				sampleRow[sampleOffset], sampleRow[sampleOffset+1], sampleRow[sampleOffset+2] = red, green, blue
			}
			if pixels.Pix[offset+3] != 255 && !hasAlpha {
				// Opaque images do not serialize an alpha plane. Avoid allocating
				// or hashing one unless transparency is actually present.
				hasAlpha = true
				alphaHash = sha256.New()
				alphaRow = make([]byte, bounds.Dx())
				for index := range alphaRow {
					if ctx != nil && index > 0 && index%4096 == 0 {
						if err := ctx.Err(); err != nil {
							return [32]byte{}, false, [32]byte{}, err
						}
					}
					alphaRow[index] = 255
				}
				for previousRow := bounds.Min.Y; previousRow < y; previousRow++ {
					for start := 0; start < len(alphaRow); start += pdfContextWriteChunkSize {
						if ctx != nil {
							if err := ctx.Err(); err != nil {
								return [32]byte{}, false, [32]byte{}, err
							}
						}
						end := start + pdfContextWriteChunkSize
						if end > len(alphaRow) {
							end = len(alphaRow)
						}
						_, _ = alphaHash.Write(alphaRow[start:end])
					}
				}
			}
			if hasAlpha {
				alphaRow[column] = pixels.Pix[offset+3]
			}
		}
		for start := 0; start < len(sampleRow); start += pdfContextWriteChunkSize {
			if ctx != nil {
				if err := ctx.Err(); err != nil {
					return [32]byte{}, false, [32]byte{}, err
				}
			}
			end := start + pdfContextWriteChunkSize
			if end > len(sampleRow) {
				end = len(sampleRow)
			}
			_, _ = rgbHash.Write(sampleRow[start:end])
		}
		if hasAlpha {
			for start := 0; start < len(alphaRow); start += pdfContextWriteChunkSize {
				if ctx != nil {
					if err := ctx.Err(); err != nil {
						return [32]byte{}, false, [32]byte{}, err
					}
				}
				end := start + pdfContextWriteChunkSize
				if end > len(alphaRow) {
					end = len(alphaRow)
				}
				_, _ = alphaHash.Write(alphaRow[start:end])
			}
		}
	}
	var sampleDigest, alphaDigest [32]byte
	copy(sampleDigest[:], rgbHash.Sum(nil))
	if hasAlpha {
		copy(alphaDigest[:], alphaHash.Sum(nil))
	}
	digest := pdfImageResourceDigestParts(bounds.Dx(), bounds.Dy(), hasAlpha, sampleDigest, alphaDigest)
	if colorSpace != graphics.ImageColorSpaceRGB {
		hash := sha256.New()
		_, _ = hash.Write([]byte{byte(colorSpace)})
		_, _ = hash.Write(digest[:])
		copy(digest[:], hash.Sum(nil))
	}
	return digest, hasAlpha, alphaDigest, nil
}

// normalizeVectorMiterStyle maps PostScript's positive sub-unit miter limits
// to equivalent SVG/PDF stroke settings. Those vector formats require a
// serialized miter limit of at least one; below that threshold every miter
// join bevels, so use an explicit bevel join and the minimum legal limit.
func normalizeVectorMiterStyle(lineJoin int, miterLimit float64) (int, float64) {
	if miterLimit < 1 {
		if lineJoin == 0 {
			lineJoin = 2
		}
		miterLimit = 1
	}
	return lineJoin, miterLimit
}

func pdfContentOrderedWithImages(events []paintEvent, pixelWidth, pixelHeight, pageWidth, pageHeight float64) ([]byte, map[string]pdfFontResource, []pdfImageResource, error) {
	bounds := document.Box{URX: pageWidth, URY: pageHeight}
	return pdfContentOrderedWithImagesForPage(events, pixelWidth, pixelHeight, bounds, bounds)
}

// pdfFormatPreciseNumber preserves finite float64 values in PDF matrices.
// Keep the established six-decimal spelling when it round-trips exactly;
// otherwise emit fixed-point digits so small scales and shears are not lost.
func pdfFormatPreciseNumber(value float64) string {
	if value == 0 {
		return "0"
	}
	// At large magnitudes, a six-decimal string can parse back to the
	// same float64 even when its decimal digits expose binary rounding noise.
	// Skip this shortcut there and use ULP-based fixed-point precision below.
	formatted := fmt.Sprintf("%.6f", value)
	if math.Abs(value) < 1e10 {
		if rounded, err := strconv.ParseFloat(formatted, 64); err == nil {
			// Arithmetic such as 19.67 + 6.67 can land one ULP away
			// from its intended decimal. Keep the established six-place output
			// for that representation noise, but never round meaningful
			// sub-micro values or other genuine precision away.
			// Absorb small relative arithmetic noise while imposing an
			// absolute ceiling. The ceiling keeps large coordinates from gaining
			// an unbounded tolerance, while the relative term preserves tiny
			// nonzero operands instead of rounding them to zero.
			tolerance := math.Min(math.Abs(value)*1e-9, 1e-8)
			if math.Abs(rounded-value) <= tolerance {
				return formatted
			}
		}
	}
	if magnitude := math.Abs(value); magnitude >= 1e10 {
		// Above this range, float64 spacing is large enough that shortest
		// round-trip decimal digits can expose binary representation noise
		// (1e12 + .0004 is represented as ...000366). Round only to the
		// decimal place justified by the local ULP, preserving the precision
		// the float64 can represent at this magnitude.
		ulp := math.Nextafter(magnitude, math.Inf(1)) - magnitude
		decimalPlaces := 0
		// Nextafter(MaxFloat64, +Inf) is +Inf, so its ULP is infinite.
		// Such values have no fractional precision to preserve; keep the
		// zero-place default rather than converting -Inf to an integer.
		if ulp > 0 && !math.IsInf(ulp, 0) && !math.IsNaN(ulp) {
			decimalPlaces = int(math.Ceil(-math.Log10(ulp)))
		}
		if decimalPlaces < 0 {
			decimalPlaces = 0
		}
		if decimalPlaces > 15 {
			decimalPlaces = 15
		}
		return strconv.FormatFloat(value, 'f', decimalPlaces, 64)
	}
	// Fifteen significant digits suppress ordinary arithmetic tails for
	// document-scale coordinates. PDF numeric operands are emitted as plain
	// decimal numbers rather than scientific notation.
	return pdfExpandScientificNumber(strconv.FormatFloat(value, 'g', 15, 64))
}

func pdfExpandScientificNumber(value string) string {
	exponentIndex := strings.IndexAny(value, "eE")
	if exponentIndex < 0 {
		return value
	}
	exponent, err := strconv.Atoi(value[exponentIndex+1:])
	if err != nil {
		return value
	}
	mantissa := value[:exponentIndex]
	sign := ""
	if strings.HasPrefix(mantissa, "-") || strings.HasPrefix(mantissa, "+") {
		sign, mantissa = mantissa[:1], mantissa[1:]
	}
	decimalIndex := strings.IndexByte(mantissa, '.')
	if decimalIndex < 0 {
		decimalIndex = len(mantissa)
	}
	digits := strings.ReplaceAll(mantissa, ".", "")
	decimalIndex += exponent
	switch {
	case decimalIndex <= 0:
		return sign + "0." + strings.Repeat("0", -decimalIndex) + digits
	case decimalIndex >= len(digits):
		return sign + digits + strings.Repeat("0", decimalIndex-len(digits))
	default:
		return sign + digits[:decimalIndex] + "." + digits[decimalIndex:]
	}
}

func pdfFormatMatrixNumber(value float64) string {
	return pdfFormatPreciseNumber(value)
}


// pdfTextBasisOrientation preserves the glyph-space orientation when a
// PostScript CTM is composed with a FontMatrix. The PDF text matrix uses
// the opposite vertical basis; for orientation-reversing composed matrices
// both B and D must be reversed together while C remains independently
// mapped by the PDF coordinate conversion.
func pdfTextBasisOrientation(matrix graphics.Matrix) float64 {
	scale := math.Max(math.Max(math.Abs(matrix.A), math.Abs(matrix.B)), math.Max(math.Abs(matrix.C), math.Abs(matrix.D)))
	if scale == 0 || math.IsInf(scale, 0) || math.IsNaN(scale) {
		return 1
	}
	determinant := (matrix.A/scale)*(matrix.D/scale) - (matrix.B/scale)*(matrix.C/scale)
	if determinant < 0 {
		return -1
	}
	return 1
}
func pdfFormatTextNumber(value float64) string {
	formatted := pdfFormatPreciseNumber(value)
	if strings.Contains(formatted, ".") {
		formatted = strings.TrimRight(strings.TrimRight(formatted, "0"), ".")
	}
	return formatted
}
// pdfFormatTextOriginNumber retains six decimal places for ordinary glyph
// origins when that representation is faithful. Accumulated glyph advances
// should remain deterministic, while meaningful sub-micro values must not
// be rounded away.
func pdfFormatTextOriginNumber(value float64) string {
	if value == 0 {
		return "0"
	}
	fixed := fmt.Sprintf("%.6f", value)
	if math.Abs(value) < 1e10 {
		if rounded, err := strconv.ParseFloat(fixed, 64); err == nil {
			tolerance := math.Min(math.Abs(value)*1e-9, 1e-8)
			if math.Abs(rounded-value) <= tolerance {
				return fixed
			}
		}
	}
	return pdfFormatPreciseNumber(value)
}

func pdfContentOrderedWithImagesForPage(events []paintEvent, pixelWidth, pixelHeight float64, deviceBounds, pageBounds document.Box) ([]byte, map[string]pdfFontResource, []pdfImageResource, error) {
	if !finite(pixelWidth, pixelHeight) || pixelWidth <= 0 || pixelHeight <= 0 ||
		deviceBounds.Width() <= 0 || deviceBounds.Height() <= 0 {
		return nil, nil, nil, ErrInvalidOptions
	}
	return pdfContentOrderedWithImagesForPageAtScale(events,
		deviceBounds.Width()/pixelWidth, deviceBounds.Height()/pixelHeight, deviceBounds, pageBounds)
}

func pdfContentOrderedWithImagesForPageAtScale(events []paintEvent, scaleX, scaleY float64, deviceBounds, pageBounds document.Box) ([]byte, map[string]pdfFontResource, []pdfImageResource, error) {
	return pdfContentOrderedWithImagesForPageAtScaleContext(nil, events, scaleX, scaleY, deviceBounds, pageBounds)
}

func pdfContentOrderedWithImagesForPageAtScaleContext(ctx context.Context, events []paintEvent, scaleX, scaleY float64, deviceBounds, pageBounds document.Box) ([]byte, map[string]pdfFontResource, []pdfImageResource, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, nil, nil, err
		}
	}
	if !finite(scaleX, scaleY, deviceBounds.LLX, deviceBounds.LLY, deviceBounds.URX, deviceBounds.URY,
		pageBounds.LLX, pageBounds.LLY, pageBounds.URX, pageBounds.URY) ||
		scaleX <= 0 || scaleY <= 0 {
		return nil, nil, nil, ErrInvalidOptions
	}
	// Finite box endpoints can still overflow when subtracted (for example,
	// MaxFloat64 - -MaxFloat64). Validate derived extents before using them
	// in the page transform or emitting PDF coordinates.
	deviceWidth, deviceHeight := deviceBounds.Width(), deviceBounds.Height()
	pageWidth, pageHeight := pageBounds.Width(), pageBounds.Height()
	if !finite(deviceWidth, deviceHeight, pageWidth, pageHeight) ||
		deviceWidth <= 0 || deviceHeight <= 0 || pageWidth <= 0 || pageHeight <= 0 {
		return nil, nil, nil, ErrInvalidOptions
	}
	translateX := deviceBounds.LLX - pageBounds.LLX
	translateY := deviceBounds.URY - pageBounds.LLY
	if !finite(translateX, translateY) {
		return nil, nil, nil, ErrInvalidOptions
	}
	var content bytes.Buffer
	fontResources := make(map[string]pdfFontResource)
	imageResources := make([]pdfImageResource, 0)
	fontNames := make(map[string]string)
	imageIndexesByDigest := make(map[[32]byte][]int)
	// Source image buffers are immutable during this page conversion. Remember
	// the resource selected for each exact source pointer and rendering mode so
	// repeated paints can bypass both fingerprinting and pixel equality scans.
	imageSourceResources := make(pdfImageSourceResourceCache)
	for _, event := range events {
		if ctx != nil {
			if err := ctx.Err(); err != nil {
				return nil, nil, nil, err
			}
		}
		if event.image != nil {
			operation := *event.image
			if !validPDFRGBAPixelBuffer(operation.Pixels) ||
				!finite(operation.Matrix.A, operation.Matrix.B, operation.Matrix.C, operation.Matrix.D, operation.Matrix.TX, operation.Matrix.TY) {
				return nil, nil, nil, ErrInvalidOptions
			}
			for _, clipPath := range operation.ClipPaths {
				if clipPath.Rule != graphics.ClipNonZero && clipPath.Rule != graphics.ClipEvenOdd {
					return nil, nil, nil, ErrInvalidOptions
				}
			}
			bounds := operation.Pixels.Bounds()
			width64, height64 := int64(bounds.Dx()), int64(bounds.Dy())
			maxInt := int64(^uint(0) >> 1)
			if width64 <= 0 || height64 <= 0 || width64 > maxInt/3/height64 {
				return nil, nil, nil, ErrInvalidOptions
			}
			// Fingerprint the source pixels before allocating serialized
			// samples. Repeated paints therefore avoid two full-size buffers.
			colorSpace, colorSpaceErr := normalizeImageColorSpace(operation.ColorSpace)
			if colorSpaceErr != nil {
				return nil, nil, nil, colorSpaceErr
			}
			name := ""
			if cachedIndex, ok := imageSourceResources.resourceIndex(operation.Pixels, colorSpace, operation.Interpolate); ok {
				if cachedIndex < 0 || cachedIndex >= len(imageResources) {
					return nil, nil, nil, ErrInvalidOptions
				}
				name = imageResources[cachedIndex].Name
			} else {
				digest, hasTransparency, digestErr := pdfImagePixelsDigestWithColorSpaceContext(ctx, operation.Pixels, colorSpace)
				if digestErr != nil {
					return nil, nil, nil, digestErr
				}
				digest = pdfImageRenderingDigest(digest, operation.Interpolate)
				matchedIndex := -1
				for _, candidateIndex := range imageIndexesByDigest[digest] {
					if candidateIndex < 0 || candidateIndex >= len(imageResources) {
						return nil, nil, nil, ErrInvalidOptions
					}
					equal, compareErr := pdfImageResourceMatchesPixelsContext(
						ctx, imageResources[candidateIndex], operation.Pixels, colorSpace, operation.Interpolate,
					)
					if compareErr != nil {
						return nil, nil, nil, compareErr
					}
					if equal {
						matchedIndex = candidateIndex
						name = imageResources[candidateIndex].Name
						break
					}
				}
				if matchedIndex < 0 {
					var rgb, gray []byte
					if colorSpace == graphics.ImageColorSpaceGray {
						gray = make([]byte, int(width64*height64))
					} else {
						rgb = make([]byte, int(width64*height64*3))
					}
					var alpha []byte
					if hasTransparency {
						alpha = make([]byte, int(width64*height64))
					}

					offset, alphaOffset := 0, 0
					for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
						if ctx != nil {
							if err := ctx.Err(); err != nil {
								return nil, nil, nil, err
							}
						}
						rowOffset := operation.Pixels.PixOffset(bounds.Min.X, y)
						for x := bounds.Min.X; x < bounds.Max.X; x++ {
							if ctx != nil && x > bounds.Min.X && (x-bounds.Min.X)%4096 == 0 {
								if err := ctx.Err(); err != nil {
									return nil, nil, nil, err
								}
							}
							pixelOffset := rowOffset + (x-bounds.Min.X)*4
							red, green, blue := pdfUnpremultiplyRGBA(
								operation.Pixels.Pix[pixelOffset],
								operation.Pixels.Pix[pixelOffset+1],
								operation.Pixels.Pix[pixelOffset+2],
								operation.Pixels.Pix[pixelOffset+3],
							)
							if colorSpace == graphics.ImageColorSpaceGray {
								gray[offset/3] = red
							} else {
								rgb[offset], rgb[offset+1], rgb[offset+2] = red, green, blue
							}
							if hasTransparency {
								alpha[alphaOffset] = operation.Pixels.Pix[pixelOffset+3]
								alphaOffset++
							}
							offset += 3
						}
					}

					name = fmt.Sprintf("Im%d", len(imageResources)+1)
					imageIndexesByDigest[digest] = append(imageIndexesByDigest[digest], len(imageResources))
					imageResources = append(imageResources, pdfImageResource{
						Name: name, Width: bounds.Dx(), Height: bounds.Dy(),
						RGB: rgb, Gray: gray, ColorSpace: colorSpace,
						Interpolate: operation.Interpolate, Alpha: alpha,
					})
					matchedIndex = len(imageResources) - 1
				}
				imageSourceResources.remember(operation.Pixels, colorSpace, operation.Interpolate, matchedIndex)
			}
			content.WriteString("q\n")
			fmt.Fprintf(&content, "%s 0 0 %s %s %s cm\n", pdfFormatMatrixNumber(scaleX), pdfFormatMatrixNumber(-scaleY), pdfFormatMatrixNumber(translateX), pdfFormatMatrixNumber(translateY))
			for _, clipPath := range operation.ClipPaths {
				if err := pdfWritePath(&content, clipPath.Path); err != nil {
					return nil, nil, nil, err
				}
				if clipPath.Rule == graphics.ClipEvenOdd {
					content.WriteString("W*\nn\n")
				} else {
					content.WriteString("W\nn\n")
				}
			}
			matrix := operation.Matrix
			imageMatrix := graphics.Matrix{
				A: matrix.A * float64(bounds.Dx()), B: matrix.B * float64(bounds.Dx()),
				C: matrix.C * float64(bounds.Dy()), D: matrix.D * float64(bounds.Dy()),
				TX: matrix.TX, TY: matrix.TY,
			}
			if !finite(imageMatrix.A, imageMatrix.B, imageMatrix.C, imageMatrix.D, imageMatrix.TX, imageMatrix.TY) {
				return nil, nil, nil, ErrInvalidOptions
			}
			fmt.Fprintf(&content, "%s %s %s %s %s %s cm\n/%s Do\nQ\n",
				pdfFormatMatrixNumber(imageMatrix.A), pdfFormatMatrixNumber(imageMatrix.B),
				pdfFormatMatrixNumber(imageMatrix.C), pdfFormatMatrixNumber(imageMatrix.D),
				pdfFormatMatrixNumber(imageMatrix.TX), pdfFormatMatrixNumber(imageMatrix.TY), name)
			continue
		}
		if event.text != nil {
			operation := *event.text
			baseFont, ok := pdfBaseFont(operation.FontName)
			if !ok || !finite(operation.Origin.X, operation.Origin.Y, operation.Matrix.A, operation.Matrix.B, operation.Matrix.C, operation.Matrix.D) {
				return nil, nil, nil, ErrInvalidOptions
			}
			encoding := operation.Encoding
			if !operation.EncodingSet {
				for code := 0; code < 256; code++ {
					encoding[code], _ = graphics.StandardEncodingGlyphName(byte(code))
				}
			}
			used := make(map[byte]rune)
			usedSequences := make(map[byte][]rune)
			for _, value := range []byte(operation.Text) {
				name := encoding[int(value)]
				// A .notdef code is valid PostScript text input: the font simply
				// paints no glyph for it. Keep the original byte in the PDF text
				// string, but do not invent a Unicode mapping for extraction.
				if name == "" {
					continue
				}
				unicodeValues, ok := graphics.GlyphNameUnicodeSequenceForFont(operation.FontName, name)
				// Glyph names outside the renderer's Unicode glyph list are still
				// legal encoding names. Keep them in the font Differences array
				// and text bytes, but leave them out of ToUnicode extraction data.
				if !ok || len(unicodeValues) == 0 {
					continue
				}
				used[value] = unicodeValues[0]
				usedSequences[value] = unicodeValues
			}
			resourceKey := pdfFontResourceKey(baseFont, encoding)
			resourceName := fontNames[resourceKey]
			if resourceName == "" {
				resourceName = fmt.Sprintf("F%d", len(fontNames)+1)
				fontNames[resourceKey] = resourceName
				fontResources[resourceName] = pdfFontResource{BaseFont: baseFont, Encoding: encoding, EncodingSet: !graphics.IsStandardEncoding(encoding), ToUnicodeMap: clonePDFUnicodeMap(used), ToUnicodeSequences: clonePDFUnicodeSequences(usedSequences)}
			} else {
				resource := fontResources[resourceName]
				if resource.ToUnicodeMap == nil { resource.ToUnicodeMap = make(map[byte]rune) }
				for code, unicodeValue := range used { resource.ToUnicodeMap[code] = unicodeValue }
				if resource.ToUnicodeSequences == nil { resource.ToUnicodeSequences = make(map[byte][]rune) }
				for code, unicodeValues := range usedSequences { resource.ToUnicodeSequences[code] = append([]rune(nil), unicodeValues...) }
				fontResources[resourceName] = resource
			}
			content.WriteString("q\n")
			fmt.Fprintf(&content, "%s 0 0 %s %s %s cm\n", pdfFormatMatrixNumber(scaleX), pdfFormatMatrixNumber(-scaleY), pdfFormatMatrixNumber(translateX), pdfFormatMatrixNumber(translateY))
			writePDFAlpha(&content, operation.Color.A)
			writePDFColor(&content, operation.Color, "rg")
			for _, clipPath := range operation.ClipPaths {
				if clipPath.Rule != graphics.ClipNonZero && clipPath.Rule != graphics.ClipEvenOdd {
					return nil, nil, nil, ErrInvalidOptions
				}
				if err := pdfWritePath(&content, clipPath.Path); err != nil { return nil, nil, nil, err }
				if clipPath.Rule == graphics.ClipEvenOdd { content.WriteString("W*\nn\n") } else { content.WriteString("W\nn\n") }
			}
			content.WriteString("BT\n")
			fmt.Fprintf(&content, "/%s 1000 Tf\n%s %s %s %s %s %s Tm\n<%s> Tj\nET\n",
				resourceName,
				pdfFormatTextNumber(operation.Matrix.A), pdfFormatTextNumber(pdfTextBasisOrientation(operation.Matrix)*operation.Matrix.B),
				pdfFormatTextNumber(-operation.Matrix.C), pdfFormatTextNumber(pdfTextBasisOrientation(operation.Matrix)*operation.Matrix.D),
				pdfFormatTextOriginNumber(operation.Origin.X), pdfFormatTextOriginNumber(operation.Origin.Y),
				hex.EncodeToString([]byte(operation.Text)))
			content.WriteString("Q\n")
			continue
		}
		if event.paint == nil { continue }
		operation := *event.paint
		if !operation.Fill && !operation.Stroke { continue }
		if operation.Fill && operation.FillRule != graphics.ClipNonZero && operation.FillRule != graphics.ClipEvenOdd {
			return nil, nil, nil, ErrInvalidOptions
		}
		for _, clipPath := range operation.ClipPaths {
			if clipPath.Rule != graphics.ClipNonZero && clipPath.Rule != graphics.ClipEvenOdd {
				return nil, nil, nil, ErrInvalidOptions
			}
		}
		if operation.Stroke && (!finite(operation.LineWidth) || operation.LineWidth < 0) { return nil, nil, nil, ErrInvalidOptions }
		if operation.Stroke && (operation.LineCap < 0 || operation.LineCap > 2 || operation.LineJoin < 0 || operation.LineJoin > 2) {
			return nil, nil, nil, ErrInvalidOptions
		}
		miterLimit := operation.MiterLimit
		if miterLimit == 0 { miterLimit = 10 }
		if operation.Stroke && (!finite(miterLimit) || miterLimit <= 0) { return nil, nil, nil, ErrInvalidOptions }
		lineJoin, miterLimit := normalizeVectorMiterStyle(operation.LineJoin, miterLimit)
		if operation.Stroke && miterLimit < 1 { return nil, nil, nil, ErrInvalidOptions }
		if operation.Stroke {
			if !finite(operation.DashPhase) { return nil, nil, nil, ErrInvalidOptions }
			var dashTotal float64
			for _, dashLength := range operation.DashArray {
				if !finite(dashLength) || dashLength < 0 { return nil, nil, nil, ErrInvalidOptions }
				dashTotal += dashLength
				if !finite(dashTotal) { return nil, nil, nil, ErrInvalidOptions }
			}
			if len(operation.DashArray) > 0 && dashTotal == 0 { return nil, nil, nil, ErrInvalidOptions }
		}
		strokePath := operation.Path
		strokeClips := operation.ClipPaths
		strokeMatrix := graphics.Identity()
		strokeWidth := operation.LineWidth
		if operation.Stroke && operation.StrokeCTM != (graphics.Matrix{}) &&
			!finite(operation.StrokeCTM.A, operation.StrokeCTM.B, operation.StrokeCTM.C,
				operation.StrokeCTM.D, operation.StrokeCTM.TX, operation.StrokeCTM.TY) {
			return nil, nil, nil, ErrInvalidOptions
		}
		if operation.Stroke && len(operation.DashArray) > 0 {
			strokePath = graphics.DashPath(operation.Path, operation.DashArray, operation.DashPhase, operation.StrokeCTM)
		}
		if operation.Stroke {
			matrix := operation.StrokeCTM
			if matrix == (graphics.Matrix{}) {
				matrix = graphics.Identity()
			}
			if inverse, ok := matrix.Inverse(); ok {
				localPath, valid := graphics.TransformSubpaths(strokePath, inverse)
				if valid {
					localClips := make([]graphics.ClipRegion, len(operation.ClipPaths))
					for index, clip := range operation.ClipPaths {
						localClip, clipValid := graphics.TransformSubpaths(clip.Path, inverse)
						if !clipValid {
							valid = false
							break
						}
						localClips[index] = graphics.ClipRegion{Path: localClip, Rule: clip.Rule}
					}
					if valid {
						strokePath, strokeClips, strokeMatrix = localPath, localClips, matrix
						strokeWidth = operation.VectorLineWidth
						if strokeWidth == 0 && operation.LineWidth != 0 {
							strokeWidth = operation.LineWidth
						}
					}
				}
			}
		}
		combinedPaint := operation.Fill && operation.Stroke &&
			strokeMatrix == graphics.Identity() && len(operation.DashArray) == 0 &&
			operation.FillColor.A == operation.StrokeColor.A
		content.WriteString("q\n")
		fmt.Fprintf(&content, "%s 0 0 %s %s %s cm\n", pdfFormatMatrixNumber(scaleX), pdfFormatMatrixNumber(-scaleY), pdfFormatMatrixNumber(translateX), pdfFormatMatrixNumber(translateY))
		if combinedPaint {
			content.WriteString("q\n")
			writePDFAlpha(&content, operation.FillColor.A)
			writePDFColor(&content, operation.FillColor, "rg")
			writePDFColor(&content, operation.StrokeColor, "RG")
			if strokeWidth == 0 {
				strokeWidth = 1
			}
			if !finite(strokeWidth) || strokeWidth < 0 {
				return nil, nil, nil, ErrInvalidOptions
			}
			fmt.Fprintf(&content, "%s w\n", pdfFormatPreciseNumber(strokeWidth))
			fmt.Fprintf(&content, "%d J\n", operation.LineCap)
			fmt.Fprintf(&content, "%d j\n", lineJoin)
			fmt.Fprintf(&content, "%s M\n", pdfFormatPreciseNumber(miterLimit))
			content.WriteString("[] 0 d\n")
			for _, clipPath := range operation.ClipPaths {
				if err := pdfWritePath(&content, clipPath.Path); err != nil {
					return nil, nil, nil, err
				}
				if clipPath.Rule == graphics.ClipEvenOdd {
					content.WriteString("W*\nn\n")
				} else {
					content.WriteString("W\nn\n")
				}
			}
			if err := pdfWritePath(&content, operation.Path); err != nil {
				return nil, nil, nil, err
			}
			if operation.FillRule == graphics.ClipEvenOdd {
				content.WriteString("B*\n")
			} else {
				content.WriteString("B\n")
			}
			content.WriteString("Q\n")
		}
		if !combinedPaint && operation.Fill {
			content.WriteString("q\n")
			writePDFAlpha(&content, operation.FillColor.A)
			writePDFColor(&content, operation.FillColor, "rg")
			for _, clipPath := range operation.ClipPaths {
				if err := pdfWritePath(&content, clipPath.Path); err != nil {
					return nil, nil, nil, err
				}
				if clipPath.Rule == graphics.ClipEvenOdd {
					content.WriteString("W*\nn\n")
				} else {
					content.WriteString("W\nn\n")
				}
			}
			if err := pdfWritePath(&content, operation.Path); err != nil {
				return nil, nil, nil, err
			}
			if operation.FillRule == graphics.ClipEvenOdd {
				content.WriteString("f*\n")
			} else {
				content.WriteString("f\n")
			}
			content.WriteString("Q\n")
		}
		if !combinedPaint && operation.Stroke {
			content.WriteString("q\n")
			if strokeMatrix != graphics.Identity() {
				fmt.Fprintf(&content, "%s %s %s %s %s %s cm\n",
					pdfFormatMatrixNumber(strokeMatrix.A), pdfFormatMatrixNumber(strokeMatrix.B),
					pdfFormatMatrixNumber(strokeMatrix.C), pdfFormatMatrixNumber(strokeMatrix.D),
					pdfFormatMatrixNumber(strokeMatrix.TX), pdfFormatMatrixNumber(strokeMatrix.TY))
			}
			writePDFAlpha(&content, operation.StrokeColor.A)
			writePDFColor(&content, operation.StrokeColor, "RG")
			if strokeWidth == 0 {
				strokeWidth = 1
			}
			if !finite(strokeWidth) || strokeWidth < 0 {
				return nil, nil, nil, ErrInvalidOptions
			}
			fmt.Fprintf(&content, "%s w\n", pdfFormatPreciseNumber(strokeWidth))
			fmt.Fprintf(&content, "%d J\n", operation.LineCap)
			fmt.Fprintf(&content, "%d j\n", lineJoin)
			fmt.Fprintf(&content, "%s M\n", pdfFormatPreciseNumber(miterLimit))
			content.WriteString("[] 0 d\n")
			for _, clipPath := range strokeClips {
				if err := pdfWritePath(&content, clipPath.Path); err != nil {
					return nil, nil, nil, err
				}
				if clipPath.Rule == graphics.ClipEvenOdd {
					content.WriteString("W*\nn\n")
				} else {
					content.WriteString("W\nn\n")
				}
			}
			if err := pdfWritePath(&content, strokePath); err != nil {
				return nil, nil, nil, err
			}
			content.WriteString("S\n")
			content.WriteString("Q\n")
		}
		content.WriteString("Q\n")
	}
	for name, resource := range fontResources {
		if err := validatePDFFontUnicodeMappings(resource); err != nil {
			return nil, nil, nil, fmt.Errorf("render: font resource %s has inconsistent Encoding and ToUnicode data: %w", name, err)
		}
		if len(resource.ToUnicodeSequences) > 0 {
			resource.ToUnicode = pdfToUnicodeCMapSequences(resource.ToUnicodeSequences)
		} else if len(resource.ToUnicodeMap) > 0 {
			resource.ToUnicode = pdfToUnicodeCMap(resource.ToUnicodeMap)
		}
		fontResources[name] = resource
	}
	return content.Bytes(), fontResources, imageResources, nil
}

type pdfImageSourceResourceKey struct {
	pixels      *image.RGBA
	colorSpace  graphics.ImageColorSpace
	interpolate bool
}

type pdfImageSourceResourceCache map[pdfImageSourceResourceKey]int

func (cache pdfImageSourceResourceCache) resourceIndex(pixels *image.RGBA, colorSpace graphics.ImageColorSpace, interpolate bool) (int, bool) {
	index, ok := cache[pdfImageSourceResourceKey{pixels: pixels, colorSpace: colorSpace, interpolate: interpolate}]
	return index, ok
}

func (cache pdfImageSourceResourceCache) remember(pixels *image.RGBA, colorSpace graphics.ImageColorSpace, interpolate bool, index int) {
	cache[pdfImageSourceResourceKey{pixels: pixels, colorSpace: colorSpace, interpolate: interpolate}] = index
}

// validatePDFFontUnicodeMappings ensures every extraction entry is derived
// from the glyph name selected by the exact one-byte font Encoding. This keeps
// the serialized Differences array, PDF text bytes, and ToUnicode CMap in sync.
func validatePDFFontUnicodeMappings(resource pdfFontResource) error {
	if len(resource.ToUnicodeSequences) > 0 && len(resource.ToUnicodeMap) != len(resource.ToUnicodeSequences) {
		return ErrInvalidOptions
	}
	for code, values := range resource.ToUnicodeSequences {
		if !validPDFUnicodeSequence(values) {
			return ErrInvalidOptions
		}
		glyphName := resource.Encoding[int(code)]
		expected, ok := graphics.GlyphNameUnicodeSequenceForFont(resource.BaseFont, glyphName)
		if !ok || len(expected) != len(values) {
			return ErrInvalidOptions
		}
		for index := range expected {
			if expected[index] != values[index] {
				return ErrInvalidOptions
			}
		}
		if mapped, ok := resource.ToUnicodeMap[code]; !ok || mapped != values[0] {
			return ErrInvalidOptions
		}
	}
	for code, value := range resource.ToUnicodeMap {
		if len(resource.ToUnicodeSequences) > 0 {
			if _, ok := resource.ToUnicodeSequences[code]; !ok {
				return ErrInvalidOptions
			}
		}
		glyphName := resource.Encoding[int(code)]
		expected, ok := graphics.GlyphNameUnicodeSequenceForFont(resource.BaseFont, glyphName)
		if !ok || len(expected) == 0 || expected[0] != value {
			return ErrInvalidOptions
		}
	}
	return nil
}

func pdfWritePath(content *bytes.Buffer, subpaths []graphics.Subpath) error {
	for _, subpath := range subpaths {
		if len(subpath.Points) == 0 {
			continue
		}
		for _, point := range subpath.Points {
			if !finite(point.X, point.Y) {
				return ErrInvalidOptions
			}
		}
		first := subpath.Points[0]
		fmt.Fprintf(content, "%s %s m\n", pdfFormatPreciseNumber(first.X), pdfFormatPreciseNumber(first.Y))
		if len(subpath.Segments) > 0 {
			for _, segment := range subpath.Segments {
				switch segment.Command {
				case graphics.PathSegmentLine:
					if !finite(segment.End.X, segment.End.Y) {
						return ErrInvalidOptions
					}
					fmt.Fprintf(content, "%s %s l\n", pdfFormatPreciseNumber(segment.End.X), pdfFormatPreciseNumber(segment.End.Y))
				case graphics.PathSegmentCubic:
					if !finite(segment.Control1.X, segment.Control1.Y, segment.Control2.X, segment.Control2.Y, segment.End.X, segment.End.Y) {
						return ErrInvalidOptions
					}
					fmt.Fprintf(content, "%s %s %s %s %s %s c\n",
						pdfFormatPreciseNumber(segment.Control1.X), pdfFormatPreciseNumber(segment.Control1.Y),
						pdfFormatPreciseNumber(segment.Control2.X), pdfFormatPreciseNumber(segment.Control2.Y),
						pdfFormatPreciseNumber(segment.End.X), pdfFormatPreciseNumber(segment.End.Y))
				default:
					return ErrInvalidOptions
				}
			}
		} else {
			for _, point := range subpath.Points[1:] {
				fmt.Fprintf(content, "%s %s l\n", pdfFormatPreciseNumber(point.X), pdfFormatPreciseNumber(point.Y))
			}
		}
		if subpath.Closed {
			content.WriteString("h\n")
		}
	}
	return nil
}

func writePDFAlpha(output *bytes.Buffer, alpha uint8) {
	fmt.Fprintf(output, "/GS%03d gs\n", alpha)
}

func writePDFColor(output *bytes.Buffer, value color.RGBA, operator string) {
	// PDF color operators consume unassociated color components. Go's
	// color.RGBA stores premultiplied channels, so convert before writing.
	straight := color.NRGBAModel.Convert(value).(color.NRGBA)
	fmt.Fprintf(output, "%.6f %.6f %.6f %s\n", float64(straight.R)/255, float64(straight.G)/255, float64(straight.B)/255, operator)
}

func pdfBaseFont(name string) (string, bool) {
	return graphics.Core14BaseFont(name)
}

// pdfFontResourceSerializationKey returns an unambiguous key for fields
// emitted in the Type1 font dictionary. ToUnicode bytes are fingerprinted
// separately and compared byte-for-byte in digest buckets, avoiding large
// temporary string copies while keeping hash collisions safe.
func pdfFontResourceSerializationKey(font pdfFontResource) string {
	// Append decimal length prefixes directly to one byte buffer. Using
	// strconv.Itoa for every glyph name creates hundreds of short-lived
	// strings for each nonstandard encoding vector.
	decimalLength := func(value int) int {
		digits := 1
		for value >= 10 {
			value /= 10
			digits++
		}
		return digits
	}
	fieldLength := func(value string) int {
		return decimalLength(len(value)) + 1 + len(value)
	}
	// Size the buffer exactly before appending. A custom vector can contain
	// 256 fields, so a small guessed capacity would otherwise grow repeatedly.
	capacity := fieldLength(font.BaseFont) + 1
	customEncoding := font.EncodingSet && !graphics.IsStandardEncoding(font.Encoding)
	if customEncoding {
		for _, glyphName := range font.Encoding {
			capacity += fieldLength(glyphName)
		}
	}
	key := make([]byte, 0, capacity)
	appendField := func(value string) {
		key = strconv.AppendInt(key, int64(len(value)), 10)
		key = append(key, ':')
		key = append(key, value...)
	}
	appendField(font.BaseFont)
	// An omitted Encoding uses StandardEncoding. An explicitly supplied
	// StandardEncoding vector has identical glyph semantics and can share the
	// same font object; only nonstandard vectors need distinct cache keys.
	if !customEncoding {
		key = append(key, 0)
		return string(key)
	}
	key = append(key, 1)
	for _, glyphName := range font.Encoding {
		appendField(glyphName)
	}
	return string(key)
}

func pdfFontResourceKey(baseFont string, encoding [256]string) string {
	var key strings.Builder
	key.WriteString(strconv.Quote(baseFont))
	for _, glyphName := range encoding {
		key.WriteByte(':')
		key.WriteString(strconv.Quote(glyphName))
	}
	return key.String()
}

func buildPDF(content []byte, width, height float64) []byte {
	return buildPDFWithFonts(content, width, height, nil)
}

func buildPDFWithFonts(content []byte, width, height float64, fonts map[string]string) []byte {
    return buildPDFWithResources(content, width, height, fonts, nil)
}

func buildPDFWithResources(content []byte, width, height float64, fonts map[string]string, images []pdfImageResource) []byte {
	resources := make(map[string]pdfFontResource, len(fonts))
	for name, baseFont := range fonts {		resources[name] = pdfFontResource{BaseFont: baseFont}
	}
	return buildPDFWithFontResources(content, width, height, resources, images)
}


func pdfAlphaKeys(content []byte) []uint8 {
	return pdfAlphaKeysFromTokens(pdfContentTokens(content))
}

// parsePDFAlphaResourceName accepts only the canonical /GS000–/GS255 form.
// Parsing the three decimal digits directly avoids temporary formatting and
// strconv work in the hot per-page content-token scan.
func parsePDFAlphaResourceName(token string) (uint8, bool) {
	if len(token) != 6 || token[0] != '/' || token[1] != 'G' || token[2] != 'S' {
		return 0, false
	}
	value := 0
	for index := 3; index < 6; index++ {
		digit := token[index]
		if digit < '0' || digit > '9' {
			return 0, false
		}
		value = value*10 + int(digit-'0')
	}
	if value > 255 {
		return 0, false
	}
	return uint8(value), true
}

func pdfAlphaKeysFromTokens(tokens []string) []uint8 {
	// Alpha resource names encode a byte-sized value. A fixed bitmap avoids
	// allocating a hash map and sorting its keys for every page.
	var seen [256]bool
	for index := 0; index+1 < len(tokens); index++ {
		if tokens[index+1] != "gs" {
			continue
		}
		value, ok := parsePDFAlphaResourceName(tokens[index])
		if !ok {
			continue
		}
		seen[value] = true
	}
	keys := make([]uint8, 0, 8)
	for value, present := range seen {
		if present {
			keys = append(keys, uint8(value))
		}
	}
	return keys
}

// appendPDFAlphaReferences discovers alpha resources directly into the
// page-local reference slice. This avoids allocating an intermediate key
// slice during PDF serialization while preserving ascending resource order.
func appendPDFAlphaReferences(tokens []string, references []pdfAlphaReference, shared map[uint8]int, nextObject *int) []pdfAlphaReference {
	result, _ := appendPDFAlphaReferencesContext(nil, tokens, references, shared, nextObject)
	return result
}

func appendPDFAlphaReferencesContext(ctx context.Context, tokens []string, references []pdfAlphaReference, shared map[uint8]int, nextObject *int) ([]pdfAlphaReference, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	var seen [256]bool
	for index := 0; index+1 < len(tokens); index++ {
		if index > 0 && index&255 == 0 && ctx != nil {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		if tokens[index+1] != "gs" {
			continue
		}
		value, ok := parsePDFAlphaResourceName(tokens[index])
		if !ok {
			continue
		}
		seen[value] = true
	}
	resourceCount := 0
	for _, present := range seen {
		if present {
			resourceCount++
		}
	}
	if cap(references)-len(references) < resourceCount {
		grown := make([]pdfAlphaReference, len(references), len(references)+resourceCount)
		copy(grown, references)
		references = grown
	}
	for value, present := range seen {
		if !present {
			continue
		}
		alpha := uint8(value)
		object, ok := shared[alpha]
		if !ok {
			object = *nextObject
			*nextObject = *nextObject + 1
			shared[alpha] = object
		}
		references = append(references, pdfAlphaReference{value: alpha, object: object})
	}
	return references, nil
}

func buildPDFWithFontResources(content []byte, width, height float64, fonts map[string]pdfFontResource, images []pdfImageResource) []byte {
	pdf, _ := buildPDFWithFontResourcesErr(content, width, height, fonts, images)
	return pdf
}

func buildPDFWithFontResourcesErr(content []byte, width, height float64, fonts map[string]pdfFontResource, images []pdfImageResource) ([]byte, error) {
	// Validate page geometry at the serializer boundary as well as in public
	// render entry points. Internal callers must not be able to emit a PDF
	// MediaBox containing zero, negative, NaN, or infinite dimensions.
	if !finite(width, height) || width <= 0 || height <= 0 {
		return nil, ErrInvalidOptions
	}
	// Keep this single-page serializer's image contract aligned with the vector
	// page builder. Invalid resources must not be emitted as a superficially valid
	// PDF (for example, Unknown color spaces silently becoming DeviceRGB).
	if err := validatePDFImageResources(images); err != nil {
		return nil, err
	}
	// Tokenize the page stream once and share the immutable token slice across
	// resource validators. This keeps the single-page serializer aligned with
	// the multi-page path and avoids three full scans/allocations per PDF page.
	tokens, err := pdfContentTokensContext(nil, content)
	if err != nil {
		return nil, err
	}
	if err := validatePDFImageReferenceTokensContext(nil, tokens, images); err != nil {
		return nil, err
	}
	if err := validatePDFFontReferenceTokensContext(nil, tokens, fonts); err != nil {
		return nil, err
	}
	if err := validatePDFAlphaReferenceTokensContext(nil, tokens); err != nil {
		return nil, err
	}

	// Object numbers are serialization-local state. Never write them back into
	// caller-owned maps or slices, which may be reused by later or concurrent renders.
	fontResources := make(map[string]pdfFontResource, len(fonts))
	for name, resource := range fonts {
		fontResources[name] = resource
	}
	fonts = fontResources
	images = append([]pdfImageResource(nil), images...)

	var output bytes.Buffer
	output.WriteString("%PDF-1.4\n%\xe2\xe3\xcf\xd3\n")
	fontKeys := make([]string, 0, len(fonts))
	for key, resource := range fonts {
		if !validPDFImageResourceName(key) || !validPDFImageResourceName(resource.BaseFont) {
			return nil, ErrInvalidOptions
		}
		fontKeys = append(fontKeys, key)
	}
	sort.Strings(fontKeys)
	nextObjectNumber := 5 + len(fontKeys)
	for _, key := range fontKeys {
		resource := fonts[key]
		if len(resource.ToUnicode) > 0 {
			resource.ToUnicodeObjectNumber = nextObjectNumber
			nextObjectNumber++
		}
		fonts[key] = resource
	}
	alphaKeys := pdfAlphaKeys(content)
	alphaObjectNumbers := make(map[uint8]int, len(alphaKeys))
	for _, alpha := range alphaKeys {
		alphaObjectNumbers[alpha] = nextObjectNumber
		nextObjectNumber++
	}
	for index := range images {
		images[index].SoftMaskObjectNumber = 0
		images[index].ObjectNumber = nextObjectNumber
		nextObjectNumber++
		if len(images[index].Alpha) > 0 {
			images[index].SoftMaskObjectNumber = nextObjectNumber
			nextObjectNumber++
		}
	}
	objectCount := nextObjectNumber - 1
	offsets := make([]int, objectCount+1)
	writeObject := func(number int, body []byte) {
		offsets[number] = output.Len()
		fmt.Fprintf(&output, "%d 0 obj\n", number)
		output.Write(body)
		output.WriteString("\nendobj\n")
	}
	writeObject(1, []byte("<< /Type /Catalog /Pages 2 0 R >>"))
	writeObject(2, []byte("<< /Type /Pages /Kids [3 0 R] /Count 1 >>"))
	var resources strings.Builder
	if len(fontKeys) > 0 {
		resources.WriteString(" /Font <<")
		for index, key := range fontKeys { fmt.Fprintf(&resources, " /%s %d 0 R", key, 5+index) }
		resources.WriteString(" >>")
	}
	if len(alphaKeys) > 0 {
		resources.WriteString(" /ExtGState <<")
		for _, alpha := range alphaKeys {
			fmt.Fprintf(&resources, " /GS%03d %d 0 R", alpha, alphaObjectNumbers[alpha])
		}
		resources.WriteString(" >>")
	}
    if len(images) > 0 {
        resources.WriteString(" /XObject <<")
        for _, image := range images { fmt.Fprintf(&resources, " /%s %d 0 R", image.Name, image.ObjectNumber) }
        resources.WriteString(" >>")
    }
	page := fmt.Sprintf("<< /Type /Page /Parent 2 0 R /MediaBox [0 0 %s %s] /Resources <<%s >> /Contents 4 0 R >>", pdfFormatPreciseNumber(width), pdfFormatPreciseNumber(height), resources.String())
	writeObject(3, []byte(page))
	contentDictionary := fmt.Sprintf("<< /Length %d >>", len(content))
	if err := writePDFStreamObject(&output, offsets, 4, contentDictionary, content); err != nil {
			return nil, err
		}
	for index, key := range fontKeys {
		resource := fonts[key]
		encodingEntry := "/Encoding /StandardEncoding"
		if resource.EncodingSet {
			encodingEntry = fmt.Sprintf("/Encoding << /Type /Encoding /BaseEncoding /StandardEncoding /Differences %s >>", pdfDifferencesForFont(resource.Encoding, resource.BaseFont))
		}
		fontObject := fmt.Sprintf("<< /Type /Font /Subtype /Type1 /BaseFont /%s %s", resource.BaseFont, encodingEntry)
		if resource.ToUnicodeObjectNumber != 0 {
			fontObject += fmt.Sprintf(" /ToUnicode %d 0 R", resource.ToUnicodeObjectNumber)
		}
		// Keep the /Encoding dictionary closed before adding sibling keys
		// such as /ToUnicode, then close the outer font dictionary.
		fontObject += " >>"
		writeObject(5+index, []byte(fontObject))
		if resource.ToUnicodeObjectNumber != 0 {
			cmapDictionary := fmt.Sprintf("<< /Length %d >>", len(resource.ToUnicode))
			if err := writePDFStreamObject(&output, offsets, resource.ToUnicodeObjectNumber, cmapDictionary, resource.ToUnicode); err != nil {
			return nil, err
		}
		}
	}
	for _, alpha := range alphaKeys {
		value := float64(alpha) / 255
		state := []byte(fmt.Sprintf("<< /Type /ExtGState /ca %.6f /CA %.6f >>", value, value))
		writeObject(alphaObjectNumbers[alpha], state)
	}
    for _, image := range images {
        samples := image.RGB
        colorSpace := "/DeviceRGB"
        if image.ColorSpace == graphics.ImageColorSpaceGray {
            samples = image.Gray
            colorSpace = "/DeviceGray"
        }
        softMaskEntry := ""
        if image.SoftMaskObjectNumber != 0 {
            softMaskEntry = fmt.Sprintf(" /SMask %d 0 R", image.SoftMaskObjectNumber)
        }
        interpolateEntry := ""
        if image.Interpolate {
            interpolateEntry = " /Interpolate true"
        }
        // Emit interpolation beside the image's core dictionary entries,
        // before the stream-length placeholder. This keeps the optional flag
        // independent of the trailing soft-mask reference.
        imageDictionaryPrefix := fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace %s /BitsPerComponent 8 /Filter /FlateDecode%s /Length ", image.Width, image.Height, colorSpace, interpolateEntry)
        imageDictionarySuffix := softMaskEntry + " >>"
        if err := writeCompressedPDFStreamObject(&output, offsets, image.ObjectNumber, imageDictionaryPrefix, imageDictionarySuffix, samples); err != nil {
			return nil, err
		}

        if image.SoftMaskObjectNumber != 0 {
            maskDictionaryPrefix := fmt.Sprintf("<< /Type /XObject /Subtype /Image /Width %d /Height %d /ColorSpace /DeviceGray /BitsPerComponent 8 /Filter /FlateDecode /Length ", image.Width, image.Height)
            if err := writeCompressedPDFStreamObject(&output, offsets, image.SoftMaskObjectNumber, maskDictionaryPrefix, " >>", image.Alpha); err != nil {
			return nil, err
		}
        }
    }
	pageResources := pdfVectorPageResources{pageObject: 3, contentObject: 4}
	for index, key := range fontKeys {
		resource := fonts[key]
		pageResources.fonts = append(pageResources.fonts, pdfFontReference{
			name: key, baseFont: resource.BaseFont, encoding: resource.Encoding, encodingSet: resource.EncodingSet,
			object: 5 + index, toUnicodeObject: resource.ToUnicodeObjectNumber,
			serializationKey: pdfFontResourceSerializationKey(resource),
			toUnicodeDigest: sha256.Sum256(resource.ToUnicode),
			toUnicode: &pdfToUnicodePayload{payload: resource.ToUnicode},
		})
	}
	for _, alpha := range alphaKeys {
		pageResources.alphas = append(pageResources.alphas, pdfAlphaReference{
			value: alpha, object: alphaObjectNumbers[alpha],
		})
	}
	pageResources.images = images
	validationResources := []pdfVectorPageResources{pageResources}
	if err := validatePDFWrittenObjectsContext(nil, output.Bytes(), offsets); err != nil {
		return nil, err
	}
	xrefOffset := output.Len()
	if err := validatePDFObjectReferencesContext(nil, output.Bytes(), offsets, xrefOffset); err != nil {
		return nil, err
	}
	if err := validatePDFResourceObjectTypes(output.Bytes(), offsets, validationResources, xrefOffset); err != nil {
		return nil, err
	}
	fmt.Fprintf(&output, "xref\n0 %d\n0000000000 65535 f \n", objectCount+1)
	for i := 1; i <= objectCount; i++ { fmt.Fprintf(&output, "%010d 00000 n \n", offsets[i]) }
	fmt.Fprintf(&output, "trailer\n<< /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", objectCount+1, xrefOffset)
	if err := validatePDFCrossReferenceContext(nil, output.Bytes(), offsets, xrefOffset); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}


func pdfDifferences(encoding [256]string) string {
	return pdfDifferencesWithExplicitSpace(encoding, false)
}

// pdfDifferencesForFont keeps the ZapfDingbats space entry explicit for the
// complete built-in encoding round-trip contract. Other Type 1 fonts use the
// normal PDF Differences rule and omit entries identical to StandardEncoding.
func pdfDifferencesForFont(encoding [256]string, baseFont string) string {
	return pdfDifferencesWithExplicitSpace(encoding, baseFont == "ZapfDingbats")
}

func pdfDifferencesWithExplicitSpace(encoding [256]string, explicitSpace bool) string {
	var out strings.Builder
	out.WriteByte('[')
	for code := 0; code < len(encoding); {
		if pdfDifferenceIsRedundant(code, encoding[code], explicitSpace) { code++; continue }
		fmt.Fprintf(&out, " %d", code)
		for code < len(encoding) && !pdfDifferenceIsRedundant(code, encoding[code], explicitSpace) {
			name := encoding[code]
			if name == "" { name = ".notdef" }
			fmt.Fprintf(&out, " /%s", pdfEscapeName(name))
			code++
		}
	}
	out.WriteString(" ]")
	return out.String()
}

// pdfDifferenceIsRedundant reports whether an encoding entry can be omitted
// from a Differences array based on its StandardEncoding base. ZapfDingbats
// callers may retain code 0x20 /space explicitly as a font-specific round-trip
// contract; ordinary fonts omit the same base-encoding entry.
func pdfDifferenceIsRedundant(code int, name string, explicitSpace bool) bool {
	// StandardEncoding's code 0x20 is always /space. The graphics encoding
	// lookup intentionally omits control/space slots in some contexts, so
	// do not let an empty lookup result turn this canonical entry into an
	// unnecessary Differences override for ordinary fonts.
	if code == 0x20 && name == "space" && !explicitSpace {
		return true
	}
	return !(explicitSpace && code == 0x20 && name == "space") && name == standardEncodingNameAt(code)
}

func standardEncodingNameAt(code int) string {
	name, _ := graphics.StandardEncodingGlyphName(byte(code))
	return name
}

func pdfToUnicodeCMap(mapping map[byte]rune) []byte {
	sequences := make(map[byte][]rune, len(mapping))
	for code, value := range mapping {
		sequences[code] = []rune{value}
	}
	return pdfToUnicodeCMapSequences(sequences)
}

func pdfToUnicodeCMapSequences(mapping map[byte][]rune) []byte {
	// The source-code domain is exactly one byte. Scan it in order rather
	// than allocating an int slice and sorting map keys for deterministic output.
	var validMappings [256]bool
	validCount := 0
	for code := range validMappings {
		value := mapping[byte(code)]
		if len(value) > 0 && validPDFUnicodeSequence(value) {
			validMappings[code] = true
			validCount++
		}
	}

	const (
		cmapPrefix = "/CIDInit /ProcSet findresource begin\n12 dict begin\nbegincmap\n/CIDSystemInfo << /Registry (Adobe) /Ordering (UCS) /Supplement 0 >> def\n/CMapName /Adobe-Identity-UCS def\n/CMapType 2 def\n"
		cmapCodeSpace = "1 begincodespacerange\n<00> <FF>\nendcodespacerange\n"
		cmapSuffix = "endcmap\nCMapName currentdict /CMap defineresource pop\nend\nend"
		bfcharHeader = " beginbfchar\n"
		bfcharFooter = "endbfchar\n"
	)
	// Compute the complete output size before serialization. A supplementary
	// scalar occupies two UTF-16 code units; all other valid scalars occupy one.
	// The source code is one byte, so its hex representation is always two digits.
	capacity := len(cmapPrefix) + len(cmapCodeSpace) + len(cmapSuffix)
	for blockStart := 0; blockStart < validCount; blockStart += 100 {
		blockEntries := validCount - blockStart
		if blockEntries > 100 {
			blockEntries = 100
		}
		capacity += len(strconv.Itoa(blockEntries)) + len(bfcharHeader) + len(bfcharFooter)
	}
	for code, valid := range validMappings {
		if !valid {
			continue
		}
		capacity += 8
		for _, value := range mapping[byte(code)] {
			capacity += 4
			if value > 0xFFFF {
				capacity += 4
			}
		}
	}
	var out strings.Builder
	out.Grow(capacity)
	out.WriteString(cmapPrefix)
	out.WriteString(cmapCodeSpace)

	remainingMappings := validCount
	blockRemaining := 0
	for code, valid := range validMappings {
		if !valid {
			continue
		}
		if blockRemaining == 0 {
			blockRemaining = remainingMappings
			if blockRemaining > 100 {
				blockRemaining = 100
			}
			out.WriteString(strconv.Itoa(blockRemaining))
			out.WriteString(bfcharHeader)
		}
		out.WriteByte('<')
		out.WriteByte(pdfHexDigits[(code>>4)&0x0F])
		out.WriteByte(pdfHexDigits[code&0x0F])
		out.WriteString("> <")
		for _, value := range mapping[byte(code)] {
			if value <= 0xFFFF {
				writePDFHex16(&out, uint16(value))
				continue
			}
			adjusted := uint32(value) - 0x10000
			writePDFHex16(&out, uint16(0xD800+(adjusted>>10)))
			writePDFHex16(&out, uint16(0xDC00+(adjusted&0x3FF)))
		}
		out.WriteString(">\n")
		blockRemaining--
		if blockRemaining == 0 {
			out.WriteString(bfcharFooter)
			if remainingMappings > 100 {
				remainingMappings -= 100
			} else {
				remainingMappings = 0
			}
		}
	}
	out.WriteString(cmapSuffix)
	return []byte(out.String())
}

const pdfHexDigits = "0123456789ABCDEF"

func writePDFHex16(output *strings.Builder, value uint16) {
	output.WriteByte(pdfHexDigits[(value>>12)&0x0F])
	output.WriteByte(pdfHexDigits[(value>>8)&0x0F])
	output.WriteByte(pdfHexDigits[(value>>4)&0x0F])
	output.WriteByte(pdfHexDigits[value&0x0F])
}

func validPDFUnicodeSequence(values []rune) bool {
	for _, value := range values {
		if !utf8.ValidRune(value) {
			return false
		}
	}
	return len(values) > 0
}

func clonePDFUnicodeSequences(source map[byte][]rune) map[byte][]rune {
	result := make(map[byte][]rune, len(source))
	for code, values := range source {
		result[code] = append([]rune(nil), values...)
	}
	return result
}

func clonePDFUnicodeMap(source map[byte]rune) map[byte]rune {
	result := make(map[byte]rune, len(source))
	for code, value := range source {
		result[code] = value
	}
	return result
}


func pdfEscapeName(name string) string {
	var escaped strings.Builder
	for _, value := range []byte(name) {
		if value <= 32 || value >= 127 || strings.ContainsRune("()<>[]{}/%#", rune(value)) {
			fmt.Fprintf(&escaped, "#%02X", value)
		} else {
			escaped.WriteByte(value)
		}
	}
	return escaped.String()
}