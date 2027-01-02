package render

import (
	"context"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"math"
	"strconv"
	"strings"

	"github.com/jilieryuyi/go-PostScript/document"
	"github.com/jilieryuyi/go-PostScript/graphics"
	"github.com/jilieryuyi/go-PostScript/raster"
)

// svgOutputBudgetWriter applies the output ceiling while retaining SVG's
// historical support for writers that make partial progress without errors.
type svgOutputBudgetWriter struct {
	ctx context.Context
	writer io.Writer
	limit int64
	written int64
	err error
}

func (writer *svgOutputBudgetWriter) Write(data []byte) (int, error) {
	if writer == nil || writer.writer == nil {
		return 0, ErrInvalidOptions
	}
	if writer.err != nil {
		return 0, writer.err
	}
	if writer.ctx != nil {
		if err := writer.ctx.Err(); err != nil { writer.err = err; return 0, err }
	}
	if int64(len(data)) > writer.limit-writer.written {
		writer.err = fmt.Errorf("%w: limit %d bytes", ErrOutputTooLarge, writer.limit)
		return 0, writer.err
	}
	n, err := writer.writer.Write(data)
	if n < 0 || n > len(data) {
		writer.err = fmt.Errorf("render: invalid output writer count %d for %d-byte write", n, len(data))
		return 0, writer.err
	}
	writer.written += int64(n)
	if err != nil {
		writer.err = err
	}
	// Return partial progress unchanged. svgOutputWriter owns the retry loop
	// and will turn zero progress without an error into io.ErrShortWrite.
	return n, err
}


func (writer *svgOutputBudgetWriter) WriteString(value string) (int, error) {
	if writer == nil || writer.writer == nil {
		return 0, ErrInvalidOptions
	}
	if writer.err != nil {
		return 0, writer.err
	}
	if writer.ctx != nil {
		if err := writer.ctx.Err(); err != nil { writer.err = err; return 0, err }
	}
	if int64(len(value)) > writer.limit-writer.written {
		writer.err = fmt.Errorf("%w: limit %d bytes", ErrOutputTooLarge, writer.limit)
		return 0, writer.err
	}
	var n int
	var err error
	if stringWriter, ok := writer.writer.(io.StringWriter); ok {
		n, err = stringWriter.WriteString(value)
	} else {
		n, err = writer.writer.Write([]byte(value))
	}
	if n < 0 || n > len(value) {
		writer.err = fmt.Errorf("render: invalid output writer count %d for %d-byte string write", n, len(value))
		return 0, writer.err
	}
	writer.written += int64(n)
	if err != nil {
		writer.err = err
	}
	// Preserve partial progress for svgOutputWriter's retry loop.
	return n, err
}

type svgContextWriter struct {
	ctx    context.Context
	writer io.Writer
}

func (writer svgContextWriter) Write(data []byte) (int, error) {
	if writer.ctx != nil {
		if err := writer.ctx.Err(); err != nil {
			return 0, err
		}
	}
	n, err := writer.writer.Write(data)
	if n < 0 || n > len(data) {
		return 0, io.ErrShortWrite
	}
	if n != len(data) && err == nil {
		return n, io.ErrShortWrite
	}
	return n, err
}

func (writer svgContextWriter) WriteString(value string) (int, error) {
	if writer.ctx != nil {
		if err := writer.ctx.Err(); err != nil {
			return 0, err
		}
	}
	var n int
	var err error
	if stringWriter, ok := writer.writer.(io.StringWriter); ok {
		n, err = stringWriter.WriteString(value)
	} else {
		n, err = writer.writer.Write([]byte(value))
	}
	if n < 0 || n > len(value) {
		return 0, io.ErrShortWrite
	}
	if n != len(value) && err == nil {
		return n, io.ErrShortWrite
	}
	return n, err
}

// RenderSVG writes one page of supported vector and image operations as SVG.
func RenderSVG(data []byte, writer io.Writer, options Options) (document.Info, error) {
	if writer == nil {
		return document.Info{}, fmt.Errorf("render: nil SVG writer")
	}
	surface, info, state, err := renderWithState(data, options)
	if err != nil {
		return info, err
	}
	pageBounds, ok := info.PageBounds()
	if !ok || pageBounds.Width() <= 0 || pageBounds.Height() <= 0 {
		return info, ErrMissingPageBounds
	}
	viewportWidth, viewportHeight, err := svgPageViewport(info, 0, options, pageBounds)
	if err != nil {
		return info, err
	}
	surfaceWidth, surfaceHeight := surface.Bounds().Dx(), surface.Bounds().Dy()
	if surfaceWidth <= 0 || surfaceHeight <= 0 {
		return info, ErrInvalidOptions
	}
	scaleX := float64(surfaceWidth) / pageBounds.Width()
	scaleY := float64(surfaceHeight) / pageBounds.Height()
	if err := writeSVGDocumentForPageAtScale(
		&svgOutputBudgetWriter{ctx: options.Context, writer: writer, limit: outputLimit(options)}, orderedPaintEvents(state), scaleX, scaleY, float64(surfaceHeight),
		viewportWidth, viewportHeight, pageBounds, pageBounds,
	); err != nil {
		return info, fmt.Errorf("render: write SVG: %w", err)
	}
	return info, nil
}

// RenderSVGPages renders each showpage-delivered page as an independent SVG
// document. It preserves vector paths, text and embedded image resources.
func RenderSVGPages(data []byte, options Options) ([][]byte, document.Info, error) {
	return renderSVGPagesSelected(data, options, "")
}

func renderSVGPagesSelected(data []byte, options Options, spec string) ([][]byte, document.Info, error) {
	selection, err := parsePageSelection(spec)
	if err != nil {
		return nil, document.Info{}, err
	}
	encoded := make(map[int][]byte)
	info, err := renderSVGPageSelectionEach(data, options, selection, func(pageIndex int, svg []byte) error {
		encoded[pageIndex] = append([]byte(nil), svg...)
		return nil
	})
	if err != nil {
		return nil, info, err
	}
	pages := make([][]byte, 0, len(encoded))
	for _, index := range selection.indices(len(encoded)) {
		if page, ok := encoded[index]; ok {
			pages = append(pages, page)
		}
	}
	info.Pages = len(pages)
	return pages, info, nil
}

// RenderSVGPageSelectionEach renders selected pages as independent SVG
// documents and delivers each result immediately in source document order.
// The callback receives a zero-based page index. The encoded byte slice is
// valid for the callback invocation; copy it if it must be retained.
// Returning an error stops interpretation and page delivery.
func RenderSVGPageSelectionEach(data []byte, options Options, spec string, deliver func(pageIndex int, encoded []byte) error) (document.Info, error) {
	selection, err := parsePageSelection(spec)
	if err != nil {
		return document.Info{}, err
	}
	return renderSVGPageSelectionEach(data, options, selection, deliver)
}

// RenderSVGPagesEach is the streaming-callback equivalent of RenderSVGPages.
// Each SVG document is delivered as soon as its page is complete.
func RenderSVGPagesEach(data []byte, options Options, deliver func(pageIndex int, encoded []byte) error) (document.Info, error) {
	return RenderSVGPageSelectionEach(data, options, "", deliver)
}

func renderSVGPageSelectionEach(data []byte, options Options, selection pageSelection, deliver func(int, []byte) error) (document.Info, error) {
	if deliver == nil {
		return document.Info{}, fmt.Errorf("render: nil SVG page delivery callback")
	}
	if err := validateRenderOptions(options); err != nil {
		return document.Info{}, err
	}
	metadata, err := document.Parse(data)
	if err != nil {
		return metadata, err
	}
	deviceBounds, ok := metadata.PageBounds()
	if !ok || !finite(deviceBounds.LLX, deviceBounds.LLY, deviceBounds.URX, deviceBounds.URY) ||
		deviceBounds.Width() <= 0 || deviceBounds.Height() <= 0 {
		return metadata, ErrMissingPageBounds
	}
	// Keep the absolute device grid and origin shared with full-document
	// rendering. Selection may reduce the allocated window, not redefine CTM.
	surfaceBounds := expandedPageBounds(metadata, deviceBounds)
	selectedBounds := expandedPageBoundsForSelection(metadata, deviceBounds, selection)
	scaleX, scaleY, err := pageRasterScale(metadata, deviceBounds, options)
	if err != nil {
		return metadata, err
	}
	fullWidth, err := scaledRasterDimension(surfaceBounds.Width() * scaleX)
	if err != nil {
		return metadata, err
	}
	fullHeight, err := scaledRasterDimension(surfaceBounds.Height() * scaleY)
	if err != nil {
		return metadata, err
	}
	maxPixels := options.MaxPixels
	if maxPixels <= 0 {
		maxPixels = raster.DefaultMaxPixels
	}
	fullFitsBudget := int64(fullWidth) <= maxPixels/int64(fullHeight)
	surfaceDeviceBounds := image.Rect(0, 0, fullWidth, fullHeight)
	if !fullFitsBudget {
		surfaceDeviceBounds, err = pageBoundsToDeviceRect(selectedBounds, surfaceBounds, scaleX, scaleY)
		if err != nil {
			return metadata, err
		}
	}
	requestedScale := [2]float64{scaleX, scaleY}
	deliveredPages := 0
	deliveredSelected := 0
	var outputBytes int64
	deliverPage := func(pageIndex int, events []paintEvent) error {
		if !selection.contains(pageIndex) {
			return nil
		}
		if options.MaxPages > 0 && deliveredSelected >= options.MaxPages {
			return fmt.Errorf("%w: limit %d", ErrTooManyPages, options.MaxPages)
		}
		if err := renderContextError(options); err != nil {
			return err
		}
		pageBounds, found := metadata.PageBoundsAt(pageIndex)
		if !found {
			pageBounds = deviceBounds
		}
		viewportWidth, viewportHeight, err := svgPageViewport(metadata, pageIndex, options, pageBounds)
		if err != nil {
			return err
		}
		encoded, err := renderSVGDocumentForPageAtScaleContext(options.Context, events, scaleX, scaleY, float64(fullHeight), viewportWidth, viewportHeight, surfaceBounds, pageBounds)
		if err != nil {
			return err
		}
		if err := checkOutputBudget(options, &outputBytes, len(encoded)); err != nil { return err }
		if err := renderContextError(options); err != nil {
			return err
		}
		if err := deliver(pageIndex, encoded); err != nil {
			return fmt.Errorf("render: deliver SVG page %d: %w", pageIndex+1, err)
		}
		deliveredSelected++
		return renderContextError(options)
	}
	surface, info, state, err := renderWithPageDeliveryBoundsForSurface(
		data, options, func(pageState *graphics.State) error {
			pageIndex := deliveredPages
			deliveredPages++
			if pageState == nil || pageState.Surface() == nil || pageState.Surface().RGBA() == nil {
				return fmt.Errorf("render: showpage has no SVG page surface")
			}
			if err := deliverPage(pageIndex, orderedPaintEvents(pageState)); err != nil {
				return err
			}
			pageState.ResetPaintOperations()
			pageState.Surface().Fill(color.Transparent)
			return nil
		}, true, &surfaceBounds, &requestedScale, &surfaceDeviceBounds)
	if err != nil {
		return info, err
	}
	if surface == nil || state == nil {
		return info, ErrInvalidOptions
	}
	finalEvents := orderedPaintEvents(state)
	if deliveredPages == 0 || hasVisiblePixels(surface) || len(finalEvents) > 0 {
		finalIndex := deliveredPages
		deliveredPages++
		if err := deliverPage(finalIndex, finalEvents); err != nil {
			return info, err
		}
	}
	if err := selection.validate(deliveredPages); err != nil {
		return info, err
	}
	info.Pages = deliveredSelected
	return info, nil
}

// svgPageViewport keeps vector output in exact page-space units unless the
// caller requests a raster resolution or explicit pixel dimensions. Raster
// backends round their pixel extents; applying that rounding to a vector
// viewport would discard fractional DSC HiResBoundingBox geometry.
func svgPageViewport(info document.Info, pageIndex int, options Options, pageBounds document.Box) (float64, float64, error) {
	if options.DPI == 0 && options.Width == 0 && options.Height == 0 {
		if !finite(pageBounds.Width(), pageBounds.Height()) || pageBounds.Width() <= 0 || pageBounds.Height() <= 0 {
			return 0, 0, ErrInvalidOptions
		}
		return pageBounds.Width(), pageBounds.Height(), nil
	}
	size, err := info.RasterDimensionsAt(pageIndex, options.DPI, options.Width, options.Height)
	if err != nil {
		size, err = info.RasterDimensions(options.DPI, options.Width, options.Height)
		if err != nil { return 0, 0, err }
	}
	return float64(size.Width), float64(size.Height), nil
}

func renderSVGDocument(events []paintEvent, width, height int) ([]byte, error) {
	return renderSVGDocumentWithViewport(events, float64(width), float64(height), "", float64(height))
}

func renderSVGDocumentForPage(events []paintEvent, pixelWidth, pixelHeight int, deviceBounds, pageBounds document.Box) ([]byte, error) {
	if pixelWidth <= 0 || pixelHeight <= 0 || deviceBounds.Width() <= 0 || deviceBounds.Height() <= 0 {
		return nil, ErrInvalidOptions
	}
	return renderSVGDocumentForPageAtScale(events,
		float64(pixelWidth)/deviceBounds.Width(), float64(pixelHeight)/deviceBounds.Height(),
		float64(pixelHeight), float64(pixelWidth), float64(pixelHeight), deviceBounds, pageBounds)
}

// writeSVGString writes a complete string, treating a zero-progress or
// otherwise invalid short write as io.ErrShortWrite. io.WriteString itself
// forwards the Writer's result and does not guarantee that the whole string
// was accepted.
func writeSVGString(output io.Writer, value string) error {
	for len(value) > 0 {
		n, err := io.WriteString(output, value)
		if n < 0 || n > len(value) {
			return io.ErrShortWrite
		}
		value = value[n:]
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
	}
	return nil
}

// writeSVGPNGDataURI streams a PNG image into an SVG data URI. Writing
// through the base64 encoder avoids retaining both a complete PNG byte slice
// and a second, base64-expanded copy while constructing large SVG documents.
func writeSVGPNGDataURI(output io.Writer, pixels image.Image) error {
	return writeSVGPNGDataURIContext(nil, output, pixels)
}

// writeSVGPNGDataURIContext keeps large embedded PNG resources cancellable.
// The context-aware writer checks each encoder write, including compressed
// image-data chunks, without buffering a second copy of the PNG payload.
func writeSVGPNGDataURIContext(ctx context.Context, output io.Writer, pixels image.Image) error {
	if output == nil || pixels == nil {
		return ErrInvalidOptions
	}
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
		output = svgContextWriter{ctx: ctx, writer: output}
	}
	if err := writeSVGString(output, `href="data:image/png;base64,`); err != nil {
		return err
	}
	encoder := base64.NewEncoder(base64.StdEncoding, output)
	if err := png.Encode(encoder, pixels); err != nil {
		_ = encoder.Close()
		return fmt.Errorf("render: encode SVG image resource: %w", err)
	}
	if err := encoder.Close(); err != nil {
		return fmt.Errorf("render: finish SVG image resource: %w", err)
	}
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return err
		}
	}
	return writeSVGString(output, `"`)
}

func svgPageTransform(scaleX, scaleY, clipHeight, viewportWidth, viewportHeight float64, deviceBounds, pageBounds document.Box) (float64, float64, string, error) {
	if !finite(scaleX, scaleY, clipHeight, viewportWidth, viewportHeight, deviceBounds.LLX, deviceBounds.LLY, deviceBounds.URX, deviceBounds.URY,
		pageBounds.LLX, pageBounds.LLY, pageBounds.URX, pageBounds.URY) ||
		scaleX <= 0 || scaleY <= 0 || clipHeight <= 0 || viewportWidth <= 0 || viewportHeight <= 0 ||
		!finite(deviceBounds.Width(), deviceBounds.Height(), pageBounds.Width(), pageBounds.Height()) ||
		deviceBounds.Width() <= 0 || deviceBounds.Height() <= 0 ||
		pageBounds.Width() <= 0 || pageBounds.Height() <= 0 {
		return 0, 0, "", ErrInvalidOptions
	}
	// Paint events use the shared device grid, while SVG's viewport follows
	// the same page-local output dimensions as raster/PNG/JPEG rendering.
	// Scale device coordinates directly into that viewport so explicit
	// non-uniform sizing (for example 16x8 from an 8x8 page) is preserved.
	width, height := viewportWidth, viewportHeight
	outputScaleX := width / pageBounds.Width()
	outputScaleY := height / pageBounds.Height()
	transformScaleX := outputScaleX / scaleX
	transformScaleY := outputScaleY / scaleY
	translateX := (deviceBounds.LLX - pageBounds.LLX) * outputScaleX
	translateY := (pageBounds.URY - deviceBounds.URY) * outputScaleY
	if !finite(width, height, outputScaleX, outputScaleY, transformScaleX, transformScaleY, translateX, translateY) ||
		width <= 0 || height <= 0 || outputScaleX <= 0 || outputScaleY <= 0 ||
		transformScaleX <= 0 || transformScaleY <= 0 {
		return 0, 0, "", ErrInvalidOptions
	}
	transform := fmt.Sprintf("translate(%s %s)", svgFormatFloat(translateX), svgFormatFloat(translateY))
	if transformScaleX != 1 || transformScaleY != 1 {
		transform += fmt.Sprintf(" scale(%s %s)", svgFormatPageScale(transformScaleX), svgFormatPageScale(transformScaleY))
	}
	return width, height, transform, nil
}

func renderSVGDocumentForPageAtScale(events []paintEvent, scaleX, scaleY, clipHeight, viewportWidth, viewportHeight float64, deviceBounds, pageBounds document.Box) ([]byte, error) {
	return renderSVGDocumentForPageAtScaleContext(nil, events, scaleX, scaleY, clipHeight, viewportWidth, viewportHeight, deviceBounds, pageBounds)
}

func renderSVGDocumentForPageAtScaleContext(ctx context.Context, events []paintEvent, scaleX, scaleY, clipHeight, viewportWidth, viewportHeight float64, deviceBounds, pageBounds document.Box) ([]byte, error) {
	width, height, transform, err := svgPageTransform(scaleX, scaleY, clipHeight, viewportWidth, viewportHeight, deviceBounds, pageBounds)
	if err != nil {
		return nil, err
	}
	var output strings.Builder
	writer := svgContextWriter{ctx: ctx, writer: &output}
	if err := writeSVGDocumentWithViewport(writer, events, width, height, transform, clipHeight); err != nil {
		return nil, err
	}
	return []byte(output.String()), nil
}

func writeSVGDocumentForPageAtScale(writer io.Writer, events []paintEvent, scaleX, scaleY, clipHeight, viewportWidth, viewportHeight float64, deviceBounds, pageBounds document.Box) error {
	width, height, transform, err := svgPageTransform(scaleX, scaleY, clipHeight, viewportWidth, viewportHeight, deviceBounds, pageBounds)
	if err != nil {
		return err
	}
	return writeSVGDocumentWithViewport(writer, events, width, height, transform, clipHeight)
}

func renderSVGDocumentWithViewport(events []paintEvent, width, height float64, transform string, clipHeight float64) ([]byte, error) {
	var output strings.Builder
	if err := writeSVGDocumentWithViewport(&output, events, width, height, transform, clipHeight); err != nil {
		return nil, err
	}
	return []byte(output.String()), nil
}

func writeSVGDocumentWithViewport(writer io.Writer, events []paintEvent, width, height float64, transform string, clipHeight float64) (retErr error) {
	if writer == nil || !finite(width, height, clipHeight) || width <= 0 || height <= 0 || clipHeight <= 0 {
		return ErrInvalidOptions
	}
	output := &svgOutputWriter{writer: writer}
	// Preserve the first output failure even if later event validation also fails.
	defer func() {
		if output.err != nil {
			retErr = output.err
		}
	}()
	fmt.Fprintf(output, "<svg xmlns=\"http://www.w3.org/2000/svg\" width=\"%g\" height=\"%g\" viewBox=\"0 0 %g %g\">\n", width, height, width, height)
	if transform != "" {
		fmt.Fprintf(output, "<g transform=\"%s\">\n", transform)
	}
	for eventIndex, event := range events {
        if event.image != nil {
            operation := *event.image
            if !validPDFRGBAPixelBuffer(operation.Pixels) ||
                !finite(operation.Matrix.A, operation.Matrix.B, operation.Matrix.C, operation.Matrix.D, operation.Matrix.TX, operation.Matrix.TY) {
                return ErrInvalidOptions
            }
            if _, err := normalizeImageColorSpace(operation.ColorSpace); err != nil {
                return err
            }
            // Keep image samples in their original PostScript image-space row
            // order. The image-to-device matrix already carries the page's
            // negative Y scale, so flipping the resource here would apply the
            // coordinate conversion twice.
            clipID := ""
            for clipIndex, clip := range operation.ClipPaths {
                clipData, err := svgImageClipPathDataContext(svgWriterContext(output), clip.Path, clipHeight)
                if err != nil { return err }
                rule, err := svgClipRule(clip.Rule)
                if err != nil { return err }
                id := fmt.Sprintf("image-clip-%d-%d", eventIndex, clipIndex)
                io.WriteString(output, "<defs>\n")
                if clipIndex == 0 {
                    fmt.Fprintf(output, "<clipPath id=\"%s\" clipPathUnits=\"userSpaceOnUse\"><path d=\"%s\" transform=\"matrix(1 0 0 -1 0 %s)\" clip-rule=\"%s\"/></clipPath>\n", id, clipData, svgFormatFloat(clipHeight), rule)
                } else {
                    previous := fmt.Sprintf("image-clip-%d-%d", eventIndex, clipIndex-1)
                    fmt.Fprintf(output, "<clipPath id=\"%s\" clipPathUnits=\"userSpaceOnUse\"><path d=\"%s\" transform=\"matrix(1 0 0 -1 0 %s)\" clip-rule=\"%s\" clip-path=\"url(#%s)\"/></clipPath>\n", id, clipData, svgFormatFloat(clipHeight), rule, previous)
                }
                io.WriteString(output, "</defs>\n")
                clipID = id
            }
            clipAttribute := ""
            if clipID != "" { clipAttribute = fmt.Sprintf(" clip-path=\"url(#%s)\"", clipID) }
            interpolateAttribute := ""
            if operation.Interpolate { interpolateAttribute = " image-rendering=\"optimizeQuality\"" }
			matrix := operation.Matrix
			fmt.Fprintf(output, "<image x=\"0\" y=\"0\" width=\"%d\" height=\"%d\" preserveAspectRatio=\"none\" transform=\"matrix(%s %s %s %s %s %s)\" ",
				operation.Pixels.Bounds().Dx(), operation.Pixels.Bounds().Dy(),
				svgFormatFloat(matrix.A), svgFormatFloat(matrix.B), svgFormatFloat(matrix.C), svgFormatFloat(matrix.D), svgFormatFloat(matrix.TX), svgFormatFloat(matrix.TY))
			if err := writeSVGPNGDataURIContext(svgWriterContext(output), output, operation.Pixels); err != nil {
				return err
			}
			fmt.Fprintf(output, "%s%s/>\n", clipAttribute, interpolateAttribute)
            continue
        }
		if event.text != nil {
			operation := *event.text
			if operation.FontName == "" || !finite(operation.Origin.X, operation.Origin.Y, operation.Matrix.A, operation.Matrix.B, operation.Matrix.C, operation.Matrix.D) {
				return ErrInvalidOptions
			}
			clipID := ""
			for clipIndex, clip := range operation.ClipPaths {
				clipData, err := svgPathDataContext(svgWriterContext(output), clip.Path)
				if err != nil {
					return err
				}
				rule, err := svgClipRule(clip.Rule)
				if err != nil { return err }
				id := fmt.Sprintf("text-clip-%d-%d", eventIndex, clipIndex)
				io.WriteString(output, "<defs>\n")
				if clipIndex == 0 {
					fmt.Fprintf(output, "<clipPath id=\"%s\" clipPathUnits=\"userSpaceOnUse\"><path d=\"%s\" clip-rule=\"%s\"/></clipPath>\n", id, clipData, rule)
				} else {
					previous := fmt.Sprintf("text-clip-%d-%d", eventIndex, clipIndex-1)
					fmt.Fprintf(output, "<clipPath id=\"%s\" clipPathUnits=\"userSpaceOnUse\"><path d=\"%s\" clip-rule=\"%s\" clip-path=\"url(#%s)\"/></clipPath>\n", id, clipData, rule, previous)
				}
				io.WriteString(output, "</defs>\n")
				clipID = id
			}
			textRuns, err := svgTextRunsContext(svgWriterContext(output), operation)
			if err != nil {
				return err
			}
			fontFamily, fontWeight, fontStyle := svgFontStyle(operation.FontName)
			escapedFontValue, err := svgXMLAttribute(fontFamily)
			if err != nil {
				return err
			}
			fontAttributes := ""
			if fontWeight != "" {
				fontAttributes += fmt.Sprintf(" font-weight=\"%s\"", fontWeight)
			}
			if fontStyle != "" {
				fontAttributes += fmt.Sprintf(" font-style=\"%s\"", fontStyle)
			}
			clipAttribute := ""
			if clipID != "" {
				clipAttribute = fmt.Sprintf(" clip-path=\"url(#%s)\"", clipID)
			}
			// PostScript glyph space is y-up; SVG text glyph space is y-down.
			// Keep multi-scalar glyphs as separate text elements so their
			// Unicode sequences and source glyph boundaries remain explicit.
			textColor, textOpacity := svgPaintColor(operation.Color)
			for _, run := range textRuns {
				escapedText, err := svgXMLText(run.text)
				if err != nil {
					return err
				}
				fmt.Fprintf(output, "<text x=\"0\" y=\"0\" font-family=\"%s\"%s font-size=\"1000\" fill=\"%s\" fill-opacity=\"%.6f\" transform=\"matrix(%s %s %s %s %s %s)\"%s>%s</text>\n",
					escapedFontValue, fontAttributes, textColor, textOpacity,
					svgFormatTextFloat(operation.Matrix.A), svgFormatTextFloat(svgTextBasisOrientation(operation.Matrix)*operation.Matrix.B), svgFormatTextFloat(-operation.Matrix.C), svgFormatTextFloat(-svgTextBasisOrientation(operation.Matrix)*operation.Matrix.D),
					svgFormatTextOriginFloat(run.origin.X), svgFormatTextOriginFloat(run.origin.Y), clipAttribute, escapedText)
			}
			continue
		}
		if event.paint == nil { continue }
		if err := writeSVGPaintOperation(output, *event.paint, eventIndex); err != nil { return err }
	}
	if transform != "" {
		io.WriteString(output, "</g>\n")
	}
	io.WriteString(output, "</svg>\n")
	return output.err
}


// svgImageClipPathData serializes image clip geometry in PostScript's y-up
// coordinate convention. The SVG path element is flipped back into device space
// by the transform applied at the call site.
func svgImageClipPathData(subpaths []graphics.Subpath, height float64) (string, error) {
	return svgImageClipPathDataContext(nil, subpaths, height)
}

func svgImageClipPathDataContext(ctx context.Context, subpaths []graphics.Subpath, height float64) (string, error) {
    if ctx != nil {
		if err := ctx.Err(); err != nil {
			return "", err
		}
	}
    if !finite(height) || height <= 0 {
        return "", ErrInvalidOptions
    }
	flipped := make([]graphics.Subpath, len(subpaths))
	checks := 0
	checkContext := func() error {
		checks++
		if ctx != nil && checks%256 == 0 {
			return ctx.Err()
		}
		return nil
	}
	for i, subpath := range subpaths {
		if err := checkContext(); err != nil {
			return "", err
		}
		flipped[i] = subpath
		flipped[i].Points = append(subpath.Points[:0:0], subpath.Points...)
		for j := range flipped[i].Points {
			if err := checkContext(); err != nil {
				return "", err
			}
			flipped[i].Points[j].Y = height - flipped[i].Points[j].Y
		}
		flipped[i].Segments = append(subpath.Segments[:0:0], subpath.Segments...)
		for j := range flipped[i].Segments {
			if err := checkContext(); err != nil {
				return "", err
			}
			flipped[i].Segments[j].Control1.Y = height - flipped[i].Segments[j].Control1.Y
			flipped[i].Segments[j].Control2.Y = height - flipped[i].Segments[j].Control2.Y
			flipped[i].Segments[j].End.Y = height - flipped[i].Segments[j].End.Y
		}
	}
    return svgPathDataContext(ctx, flipped)
}


// svgClipRule converts the supported graphics winding rules to SVG keywords.
// Unknown values are rejected instead of silently changing document geometry.
func svgClipRule(rule graphics.ClipRule) (string, error) {
	switch rule {
	case graphics.ClipNonZero:
		return "nonzero", nil
	case graphics.ClipEvenOdd:
		return "evenodd", nil
	default:
		return "", ErrInvalidOptions
	}
}

// writeSVGPaintOperation emits a paint snapshot. Fill and stroke are separate
// elements so each retains its own color; dashed strokes use dashed geometry
// without changing the original path used by the fill.
func writeSVGPaintOperation(output io.Writer, operation graphics.PaintOperation, operationIndex int) error {
	var err error
	fillPathData := ""
	if operation.Fill {
		fillPathData, err = svgPathDataContext(svgWriterContext(output), operation.Path)
		if err != nil { return err }
	}
	strokePath := operation.Path
	strokeClips := operation.ClipPaths
	strokeTransform := graphics.Identity()
	strokeWidth := operation.LineWidth
	if operation.Stroke {
		if len(operation.DashArray) > 0 {
			strokePath = graphics.DashPath(operation.Path, operation.DashArray, operation.DashPhase, operation.StrokeCTM)
		}
		matrix := operation.StrokeCTM
		if matrix == (graphics.Matrix{}) { matrix = graphics.Identity() }
		if inverse, ok := matrix.Inverse(); ok {
			localPath, valid := graphics.TransformSubpaths(strokePath, inverse)
			if valid {
				localClips := make([]graphics.ClipRegion, len(operation.ClipPaths))
				for index, clip := range operation.ClipPaths {
					localClip, clipValid := graphics.TransformSubpaths(clip.Path, inverse)
					if !clipValid { valid = false; break }
					localClips[index] = graphics.ClipRegion{Path: localClip, Rule: clip.Rule}
				}
				if valid {
					strokePath, strokeClips, strokeTransform = localPath, localClips, matrix
					strokeWidth = operation.VectorLineWidth
					if strokeWidth == 0 && operation.LineWidth != 0 { strokeWidth = operation.LineWidth }
				}
			}
		}
	}
	strokePathData := ""
	if operation.Stroke {
		strokePathData, err = svgPathDataContext(svgWriterContext(output), strokePath)
		if err != nil { return err }
	}
	if fillPathData == "" && strokePathData == "" { return nil }

	emitClips := func(clips []graphics.ClipRegion, suffix string) (string, error) {
		clipID := ""
		for clipIndex, clip := range clips {
			clipData, clipErr := svgPathDataContext(svgWriterContext(output), clip.Path)
			if clipErr != nil { return "", clipErr }
			rule, ruleErr := svgClipRule(clip.Rule)
			if ruleErr != nil { return "", ruleErr }
			id := fmt.Sprintf("clip-%d-%d", operationIndex, clipIndex)
			previous := fmt.Sprintf("clip-%d-%d", operationIndex, clipIndex-1)
			if suffix != "" {
				id = fmt.Sprintf("clip-%d-%s-%d", operationIndex, suffix, clipIndex)
				previous = fmt.Sprintf("clip-%d-%s-%d", operationIndex, suffix, clipIndex-1)
			}
			io.WriteString(output, "<defs>\n")
			if clipIndex == 0 {
				fmt.Fprintf(output, "<clipPath id=\"%s\" clipPathUnits=\"userSpaceOnUse\"><path d=\"%s\" clip-rule=\"%s\"/></clipPath>\n", id, clipData, rule)
			} else {
				fmt.Fprintf(output, "<clipPath id=\"%s\" clipPathUnits=\"userSpaceOnUse\"><path d=\"%s\" clip-rule=\"%s\" clip-path=\"url(#%s)\"/></clipPath>\n", id, clipData, rule, previous)
			}
			io.WriteString(output, "</defs>\n")
			clipID = id
		}
		return clipID, nil
	}
	fillClipID := ""
	strokeClipID := ""
	fillClipSuffix, strokeClipSuffix := "", "stroke"
	if operation.Fill && operation.Stroke {
		// Combined paints need distinct IDs because inverse-mapped stroke clips
		// can differ from the device-space fill clips. Keep the established
		// stroke namespace for stroke-only and combined stroke passes.
		fillClipSuffix = "fill"
	}
	if operation.Fill {
		fillClipID, err = emitClips(operation.ClipPaths, fillClipSuffix)
		if err != nil { return err }
	}
	if operation.Stroke {
		strokeClipID, err = emitClips(strokeClips, strokeClipSuffix)
		if err != nil { return err }
	}
	clipAttribute := func(id string) string {
		if id == "" { return "" }
		return fmt.Sprintf(" clip-path=\"url(#%s)\"", id)
	}
	if operation.Fill && fillPathData != "" {
		fillRule, ruleErr := svgClipRule(operation.FillRule)
		if ruleErr != nil { return ruleErr }
		fillColor, fillOpacity := svgPaintColor(operation.FillColor)
		opacityAttribute := ""
		if fillOpacity < 1 { opacityAttribute = fmt.Sprintf(" fill-opacity=\"%.6f\"", fillOpacity) }
		fmt.Fprintf(output, "<path d=\"%s\"%s fill=\"%s\"%s fill-rule=\"%s\" stroke=\"none\"/>\n",
			fillPathData, clipAttribute(fillClipID), fillColor, opacityAttribute, fillRule)
	}
	if operation.Stroke {
		width := strokeWidth
		if width == 0 { width = 1 }
		if math.IsNaN(width) || math.IsInf(width, 0) || width < 0 { return ErrInvalidOptions }
		lineCaps := [...]string{"butt", "round", "square"}
		lineJoins := [...]string{"miter", "round", "bevel"}
		if operation.LineJoin < 0 || operation.LineJoin >= len(lineJoins) || operation.LineCap < 0 || operation.LineCap >= len(lineCaps) {
			return ErrInvalidOptions
		}
		miterLimit := operation.MiterLimit
		if miterLimit == 0 { miterLimit = 10 }
		if !finite(miterLimit) || miterLimit <= 0 { return ErrInvalidOptions }
		lineJoin, miterLimit := normalizeVectorMiterStyle(operation.LineJoin, miterLimit)
		if miterLimit < 1 || !finite(operation.DashPhase) { return ErrInvalidOptions }
		var dashTotal float64
		for _, dashLength := range operation.DashArray {
			if !finite(dashLength) || dashLength < 0 { return ErrInvalidOptions }
			dashTotal += dashLength
			if !finite(dashTotal) { return ErrInvalidOptions }
		}
		if len(operation.DashArray) > 0 && dashTotal == 0 { return ErrInvalidOptions }
		strokeColor, strokeOpacity := svgPaintColor(operation.StrokeColor)
		opacityAttribute := ""
		if strokeOpacity < 1 { opacityAttribute = fmt.Sprintf(" stroke-opacity=\"%.6f\"", strokeOpacity) }
		transformAttribute := ""
		if strokeTransform != graphics.Identity() {
			if !finite(strokeTransform.A, strokeTransform.B, strokeTransform.C, strokeTransform.D, strokeTransform.TX, strokeTransform.TY) {
				return ErrInvalidOptions
			}
			transformAttribute = fmt.Sprintf(" transform=\"matrix(%s %s %s %s %s %s)\"",
				svgFormatFloat(strokeTransform.A), svgFormatFloat(strokeTransform.B), svgFormatFloat(strokeTransform.C), svgFormatFloat(strokeTransform.D), svgFormatFloat(strokeTransform.TX), svgFormatFloat(strokeTransform.TY))
		}
		fmt.Fprintf(output, "<path d=\"%s\"%s%s fill=\"none\" stroke=\"%s\"%s stroke-width=\"%s\" stroke-linecap=\"%s\" stroke-linejoin=\"%s\" stroke-miterlimit=\"%s\"/>\n",
			strokePathData, clipAttribute(strokeClipID), transformAttribute, strokeColor, opacityAttribute, svgFormatFloatPrecision(width, 6),
			lineCaps[operation.LineCap], lineJoins[lineJoin], svgFormatFloatPrecision(miterLimit, 6))
	}
	return nil
}

// svgFormatPageScale keeps ordinary fractional viewport scales at the
// established nine-decimal precision while preserving meaningful offsets
// immediately around integral scales.
func svgFormatPageScale(value float64) string {
	if math.Abs(value-math.Round(value)) > 0.0000000005 {
		return strconv.FormatFloat(value, 'f', 9, 64)
	}
	return svgFormatFloat(value)
}

func svgFormatFloat(value float64) string {
	return svgFormatFloatPrecision(value, 9)
}

// svgFormatTextFloat keeps integral text-matrix components in the stable
// fixed-decimal representation while removing padding zeros from fractional
// components. The underlying formatter preserves meaningful sub-nanounit
// values, so trimming only removes zeros introduced by fixed precision.

// svgTextBasisOrientation keeps the PostScript glyph-space orientation
// when the composed CTM × FontMatrix reverses handedness. SVG's y-down
// basis conversion maps C and D independently; B and D share the
// orientation correction so affine shears remain intact.
func svgTextBasisOrientation(matrix graphics.Matrix) float64 {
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
func svgFormatTextFloat(value float64) string {
	// Preserve the sign of exact zero, but use compact decimals for nonzero
	// matrix coefficients whenever nine places faithfully represent them.
	// Meaningful sub-nanounit values retain shortest round-trip precision.
	if value == 0 {
		if math.Signbit(value) {
			return "-0.000000000"
		}
		return "0.000000000"
	}
	fixed := strconv.FormatFloat(value, 'f', 9, 64)
	// Keep exact integral coefficients in the stable fixed-nine-decimal
	// representation; compact only fractional coefficients.
	if value == math.Trunc(value) {
		return fixed
	}
	parsed, err := strconv.ParseFloat(fixed, 64)
	tolerance := 1e-12 * math.Max(1, math.Abs(value))
	if err == nil && math.Abs(parsed-value) <= tolerance {
		return strconv.FormatFloat(parsed, 'f', -1, 64)
	}
	return strconv.FormatFloat(value, 'f', -1, 64)
}

// svgFormatFloatPrecision preserves the historical fixed-decimal output when
// it round-trips exactly, falling back to a lossless decimal only when needed.
// svgFormatTextOriginFloat keeps text origins in the established fixed-nine-decimal
// representation. Exact zero is normalized to avoid noisy negative-zero offsets;
// values that cannot round-trip at nine decimals retain their shortest exact form.
func svgFormatTextOriginFloat(value float64) string {
	if value == 0 {
		return "0.000000000"
	}
	fixed := strconv.FormatFloat(value, 'f', 9, 64)
	parsed, err := strconv.ParseFloat(fixed, 64)
	// Text origins are accumulated from glyph advances. Normalize harmless
	// binary floating-point drift (for example, 16.003999999999998) to the
	// renderer's nine-decimal device-coordinate representation.
	tolerance := 1e-12 * math.Max(1, math.Abs(value))
	if err == nil && math.Abs(parsed-value) <= tolerance {
		return fixed
	}
	return strconv.FormatFloat(value, 'f', -1, 64)
}

func svgFormatFloatPrecision(value float64, precision int) string {
	fixed := strconv.FormatFloat(value, 'f', precision, 64)
	if _, err := strconv.ParseFloat(fixed, 64); err != nil {
		return strconv.FormatFloat(value, 'f', -1, 64)
	}

	// Keep ordinary fractional geometry in the stable fixed-decimal SVG
	// representation. Near integral coordinates, however, distinguish affine
	// arithmetic noise from meaningful sub-precision offsets: only collapse
	// values within a few ULPs of the integer, preserving offsets such as
	// 0.0000000004 and 1.0000000004.
	scale := math.Pow10(precision)
	nearestPrecisionValue := math.Round(value*scale) / scale
	integerDistance := math.Abs(value - math.Round(value))
	precisionUnit := 1 / scale
	if integerDistance <= precisionUnit/2 {
		magnitude := math.Abs(value)
		ulp := math.Nextafter(magnitude, math.Inf(1)) - magnitude
		if math.Abs(value-math.Round(value)) <= 32*ulp {
			return fixed
		}
		if math.Abs(value-nearestPrecisionValue) > 32*ulp {
			return strconv.FormatFloat(value, 'f', -1, 64)
		}
	}
	return fixed
}

func appendSVGPathFloat(dst []byte, value float64) []byte {
	return append(dst, svgFormatFloat(value)...)
}

func appendSVGPathPoint(dst []byte, command byte, point graphics.Point) []byte {
	dst = append(dst, ' ', command, ' ')
	dst = appendSVGPathFloat(dst, point.X)
	dst = append(dst, ' ')
	return appendSVGPathFloat(dst, point.Y)
}

func svgPathData(subpaths []graphics.Subpath) (string, error) {
	return svgPathDataContext(nil, subpaths)
}

// svgPathDataContext serializes native SVG path commands while periodically
// observing cancellation during both capacity estimation and coordinate output.
func svgPathDataContext(ctx context.Context, subpaths []graphics.Subpath) (string, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return "", err
		}
	}
	iterations := 0
	checkContext := func() error {
		iterations++
		if ctx != nil && iterations%256 == 0 {
			return ctx.Err()
		}
		return nil
	}
	// Most paths are substantially smaller than the final SVG document. A
	// bounded estimate avoids repeated growth for ordinary paths without
	// reserving unbounded memory for unusually large inputs.
	const maxInitialPathCapacity = 64 << 10
	initialCapacity := 0
	addCapacity := func(estimate int) bool {
		if estimate >= maxInitialPathCapacity-initialCapacity {
			initialCapacity = maxInitialPathCapacity
			return false
		}
		initialCapacity += estimate
		return true
	}
	for _, subpath := range subpaths {
		if err := checkContext(); err != nil {
			return "", err
		}
		if len(subpath.Points) == 0 {
			continue
		}
		// A move command contains two coordinates; a line adds two more,
		// while a cubic adds six. Account for cubic data separately so
		// curve-heavy documents do not repeatedly grow the output buffer.
		if !addCapacity(48) {
			break
		}
		if len(subpath.Segments) > 0 {
			for _, segment := range subpath.Segments {
				if err := checkContext(); err != nil {
					return "", err
				}
				estimate := 32
				if segment.Command == graphics.PathSegmentCubic {
					estimate = 112
				}
				if !addCapacity(estimate) {
					break
				}
			}
		} else {
			lineCount := len(subpath.Points) - 1
			if lineCount > maxInitialPathCapacity/32 || !addCapacity(lineCount*32) {
				initialCapacity = maxInitialPathCapacity
				break
			}
		}
		if initialCapacity < maxInitialPathCapacity && subpath.Closed {
			if !addCapacity(2) {
				break
			}
		}
		if initialCapacity == maxInitialPathCapacity {
			break
		}
	}
	path := make([]byte, 0, initialCapacity)
	for _, subpath := range subpaths {
		if err := checkContext(); err != nil {
			return "", err
		}
		if len(subpath.Points) == 0 {
			continue
		}
		if !finite(subpath.Points[0].X, subpath.Points[0].Y) {
			return "", ErrInvalidOptions
		}
		// Keep explicit dash-run move boundaries distinct in generated path data.
		if len(path) > 0 {
			path = append(path, ' ')
		}
		path = append(path, 'M', ' ')
		path = appendSVGPathFloat(path, subpath.Points[0].X)
		path = append(path, ' ')
		path = appendSVGPathFloat(path, subpath.Points[0].Y)
		if len(subpath.Segments) > 0 {
			for _, segment := range subpath.Segments {
				if err := checkContext(); err != nil {
					return "", err
				}
				switch segment.Command {
				case graphics.PathSegmentLine:
					if !finite(segment.End.X, segment.End.Y) {
						return "", ErrInvalidOptions
					}
					path = appendSVGPathPoint(path, 'L', segment.End)
				case graphics.PathSegmentCubic:
					if !finite(segment.Control1.X, segment.Control1.Y, segment.Control2.X, segment.Control2.Y, segment.End.X, segment.End.Y) {
						return "", ErrInvalidOptions
					}
					path = append(path, " C "...)
					path = appendSVGPathFloat(path, segment.Control1.X)
					path = append(path, ' ')
					path = appendSVGPathFloat(path, segment.Control1.Y)
					path = append(path, ' ')
					path = appendSVGPathFloat(path, segment.Control2.X)
					path = append(path, ' ')
					path = appendSVGPathFloat(path, segment.Control2.Y)
					path = append(path, ' ')
					path = appendSVGPathFloat(path, segment.End.X)
					path = append(path, ' ')
					path = appendSVGPathFloat(path, segment.End.Y)
				default:
					return "", ErrInvalidOptions
				}
			}
		} else {
			for _, point := range subpath.Points[1:] {
				if err := checkContext(); err != nil {
					return "", err
				}
				if !finite(point.X, point.Y) {
					return "", ErrInvalidOptions
				}
				path = appendSVGPathPoint(path, 'L', point)
			}
		}
		if subpath.Closed {
			path = append(path, " Z"...)
		}
	}
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return "", err
		}
	}
	return string(path), nil
}

func svgPaintColor(value color.RGBA) (string, float64) {
	// color.RGBA stores premultiplied channels; SVG color attributes expect
	// unassociated RGB with opacity represented independently.
	straight := color.NRGBAModel.Convert(value).(color.NRGBA)
	return fmt.Sprintf("#%02x%02x%02x", straight.R, straight.G, straight.B), float64(straight.A) / 255
}

func svgColor(value color.RGBA) string {
	color, _ := svgPaintColor(value)
	return color
}

func svgWriterContext(writer io.Writer) context.Context {
	switch value := writer.(type) {
	case svgContextWriter:
		return value.ctx
	case *svgOutputWriter:
		return svgWriterContext(value.writer)
	default:
		return nil
	}
}

type svgOutputWriter struct {
	writer io.Writer
	err error
}
func (w *svgOutputWriter) Write(data []byte) (int, error) {
	if w == nil || w.writer == nil { return 0, ErrInvalidOptions }
	if w.err != nil { return 0, w.err }
	written := 0
	for len(data) > 0 {
		n, err := w.writer.Write(data)
		if n < 0 || n > len(data) {
			w.err = io.ErrShortWrite
			return written, w.err
		}
		written += n
		data = data[n:]
		if err != nil {
			w.err = err
			return written, err
		}
		if n == 0 {
			w.err = io.ErrShortWrite
			return written, w.err
		}
	}
	return written, nil
}
func (w *svgOutputWriter) WriteString(value string) (int, error) {
	if w == nil || w.writer == nil { return 0, ErrInvalidOptions }
	if w.err != nil { return 0, w.err }
	written := 0
	for len(value) > 0 {
		var n int
		var err error
		if stringWriter, ok := w.writer.(io.StringWriter); ok {
			n, err = stringWriter.WriteString(value)
		} else {
			n, err = w.writer.Write([]byte(value))
		}
		if n < 0 || n > len(value) {
			w.err = io.ErrShortWrite
			return written, w.err
		}
		written += n
		value = value[n:]
		if err != nil {
			w.err = err
			return written, err
		}
		if n == 0 {
			w.err = io.ErrShortWrite
			return written, w.err
		}
	}
	return written, nil
}
func (w *svgOutputWriter) WriteByte(value byte) error {
	var data [1]byte
	data[0] = value
	_, err := w.Write(data[:])
	return err
}

func writeSVG(writer io.Writer, data []byte) error {
	for len(data) > 0 {
		n, err := writer.Write(data)
		if n < 0 || n > len(data) { return io.ErrShortWrite }
		data = data[n:]
		if err != nil { return err }
		if n == 0 { return io.ErrShortWrite }
	}
	return nil
}





 // svgFontStyle maps PostScript Core 14 face names to SVG's family and style
 // attributes. Non-Core-14 fonts retain their original family name.
 // svgXMLAttribute escapes text for use inside a double-quoted XML attribute.
// svgXMLSafeText replaces characters forbidden by XML 1.0 before any
// text or attribute escaping is performed.
func svgXMLSafeText(value string) string {
	var valid strings.Builder
	for _, character := range value {
		if character == '\t' || character == '\n' || character == '\r' ||
			(character >= 0x20 && character <= 0xD7FF) ||
			(character >= 0xE000 && character <= 0xFFFD) ||
			(character >= 0x10000 && character <= 0x10FFFF) {
			valid.WriteRune(character)
		} else {
			valid.WriteRune('\uFFFD')
		}
	}
	return valid.String()
}

func svgXMLText(value string) (string, error) {
	var escaped strings.Builder
	if err := xml.EscapeText(&escaped, []byte(svgXMLSafeText(value))); err != nil {
		return "", err
	}
	return escaped.String(), nil
}

func svgXMLAttribute(value string) (string, error) {
	var escaped strings.Builder
	if err := xml.EscapeText(&escaped, []byte(svgXMLSafeText(value))); err != nil {
		return "", err
	}
	return strings.NewReplacer("\"", "&quot;", "\t", "&#x9;", "\n", "&#xA;", "\r", "&#xD;").Replace(escaped.String()), nil
}

func svgFontStyle(fontName string) (family, weight, style string) {
	baseFont, ok := graphics.Core14BaseFont(fontName)
	if !ok {
		return fontName, "", ""
	}
	switch {
	case strings.HasPrefix(baseFont, "Courier"):
		family = "Courier"
	case strings.HasPrefix(baseFont, "Helvetica"):
		family = "Helvetica"
	case strings.HasPrefix(baseFont, "Times"):
		family = "Times"
	default:
		return fontName, "", ""
	}
	if strings.Contains(baseFont, "Bold") {
		weight = "bold"
	}
	if strings.Contains(baseFont, "Oblique") {
		style = "oblique"
	} else if strings.Contains(baseFont, "Italic") {
		style = "italic"
	}
	return family, weight, style
}

// svgTextRun is a decoded SVG text fragment positioned at its source glyph origin.
type svgTextRun struct {
	text   string
	origin graphics.Point
}

// svgTextRuns preserves source glyph boundaries even when a producer records
// an entire PostScript show string as one TextOperation. Each ordinary glyph
// receives its own source origin so browser font substitution, kerning, and
// shaping cannot shift later glyphs away from their PostScript advances.
// Multi-scalar glyph names remain a single run because they represent one
// source glyph and share one advance.
func svgTextRuns(operation graphics.TextOperation) ([]svgTextRun, error) {
	return svgTextRunsContext(nil, operation)
}

// svgTextRunsContext checks cancellation while decoding long text operations,
// before doing per-glyph Unicode lookup and advance calculations.
func svgTextRunsContext(ctx context.Context, operation graphics.TextOperation) ([]svgTextRun, error) {
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}
	font := graphics.Font{
		Name: operation.FontName,
		Matrix: graphics.Identity(),
		Encoding: operation.Encoding,
		EncodingSet: operation.EncodingSet,
	}
	position := operation.Origin
	// A PostScript string stores one source character code per byte. Iterate
	// the immutable string directly instead of allocating a duplicate byte
	// slice, and reserve the maximum possible number of glyph runs up front.
	runs := make([]svgTextRun, 0, len(operation.Text))
	for index := 0; index < len(operation.Text); index++ {
		code := operation.Text[index]
		if index%256 == 0 && ctx != nil {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		name, ok := font.GlyphName(code)
		if !ok {
			return nil, fmt.Errorf("%w: font %q has no glyph name for character code 0x%02X", ErrUnsupportedGlyph, operation.FontName, code)
		}
		sequence, ok := graphics.GlyphNameUnicodeSequenceForFont(operation.FontName, name)
		if !ok {
			return nil, fmt.Errorf("%w: font %q glyph %q has no Unicode mapping", ErrUnsupportedGlyph, operation.FontName, name)
		}
		width, err := font.StringWidth([]byte{code})
		if err != nil {
			return nil, fmt.Errorf("%w: font %q glyph %q has no usable advance: %v", ErrUnsupportedGlyph, operation.FontName, name, err)
		}
		advance := graphics.Point{
			X: operation.Matrix.A*width.X + operation.Matrix.C*width.Y,
			Y: operation.Matrix.B*width.X + operation.Matrix.D*width.Y,
		}
		if !finite(advance.X, advance.Y) {
			return nil, ErrInvalidOptions
		}
		runs = append(runs, svgTextRun{text: string(sequence), origin: position})
		position.X += advance.X
		position.Y += advance.Y
		if !finite(position.X, position.Y) {
			return nil, ErrInvalidOptions
		}
	}
	return runs, nil
}

// svgTextFromEncoding converts the original PostScript character codes through
// the recorded glyph-name vector before writing Unicode text into SVG.
func svgTextFromEncoding(operation graphics.TextOperation) (string, bool) {
	var encoding [256]string
	if operation.EncodingSet {
		encoding = operation.Encoding
	} else {
		for code := 0; code < 256; code++ {
			name, _ := graphics.StandardEncodingGlyphName(byte(code))
			encoding[code] = name
		}
	}
	var output strings.Builder
	output.Grow(len(operation.Text))
	for index := 0; index < len(operation.Text); index++ {
		code := operation.Text[index]
		name := encoding[int(code)]
		if name == "" {
			return "", false
		}
		sequence, ok := graphics.GlyphNameUnicodeSequenceForFont(operation.FontName, name)
		if !ok {
			return "", false
		}
		for _, r := range sequence {
			output.WriteRune(r)
		}
	}
	return output.String(), true
}
