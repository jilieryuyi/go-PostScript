// Package render connects PS/EPS document loading, VM execution, graphics,
// and raster encoding into a minimal end-to-end rendering pipeline.
package render

import (
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"io"
	"math"
	"sort"

	"github.com/jilieryuyi/go-PostScript/document"
	"github.com/jilieryuyi/go-PostScript/graphics"
	"github.com/jilieryuyi/go-PostScript/raster"
	"github.com/jilieryuyi/go-PostScript/vm"
)

var (
	ErrMissingPageBounds = errors.New("render: document has no usable page bounds")
	ErrInvalidOptions    = errors.New("render: invalid rendering options")
	// ErrUnsupportedGlyph reports text glyphs that cannot be represented as Unicode in SVG output.
	ErrUnsupportedGlyph = errors.New("render: unsupported text glyph")
	ErrInputTooLarge     = errors.New("render: input exceeds configured maximum size")
	ErrTooManyPages      = errors.New("render: page count exceeds configured maximum")
	ErrOutputTooLarge    = errors.New("render: encoded output exceeds configured maximum size")
	// ErrUnsupportedImageOutput is retained for source compatibility; PDF image alpha is serialized with SMask resources.
	ErrUnsupportedImageOutput = errors.New("render: unsupported PDF image representation")
)

 // normalizeImageColorSpace resolves the zero-value source color space to RGB
 // while rejecting enum values that do not describe a supported image mode.
 func normalizeImageColorSpace(colorSpace graphics.ImageColorSpace) (graphics.ImageColorSpace, error) {
 	switch colorSpace {
 	case graphics.ImageColorSpaceUnknown:
 		return graphics.ImageColorSpaceRGB, nil
 	case graphics.ImageColorSpaceGray, graphics.ImageColorSpaceRGB:
 		return colorSpace, nil
 	default:
 		return graphics.ImageColorSpaceUnknown, ErrInvalidOptions
 	}
 }

// Options controls page resolution, output dimensions, and interpreter limits.
// Zero values select conservative defaults; Width and Height may be supplied
// independently to preserve the effective page aspect ratio. Multi-page raster
// APIs apply these dimensions independently to each page's DSC bounds.
type Options struct {
	// Context skips work when already canceled and cancels PostScript execution between objects. Nil disables cancellation.
	Context context.Context
	DPI                  float64
	Width                int
	Height               int
	MaxPixels            int64
	// MaxPages limits the number of selected pages retained or delivered by multi-page APIs; zero is unlimited.
	MaxPages int
	// MaxOutputBytes limits cumulative encoded bytes returned or written by one render operation; zero is unlimited.
	MaxOutputBytes int64
	// MaxInputBytes limits reader-based APIs; zero leaves input size unlimited.
	MaxInputBytes         int64
	OperandStackLimit    int
	DictionaryStackLimit int
	ExecutionStackLimit  int
	ExecutionBudget      uint64
}

const (
	defaultOperandStackLimit    = 1 << 16
	defaultDictionaryStackLimit = 1 << 12
	defaultExecutionStackLimit  = 1 << 16
	defaultExecutionBudget      = 10_000_000
)

// Render parses and executes a PS/EPS document into a transparent RGBA surface.
// The page's lower-left origin is translated to pixel (0,height), and the
// PostScript y-up axis is inverted for the raster's top-down coordinate system.
func renderContextError(options Options) error {
	if options.Context == nil {
		return nil
	}
	return options.Context.Err()
}

func validateRenderOptions(options Options) error {
	if err := renderContextError(options); err != nil {
		return err
	}
	if !finite(options.DPI) || options.DPI < 0 ||
		options.Width < 0 || options.Height < 0 || options.MaxPixels < 0 || options.MaxPages < 0 || options.MaxOutputBytes < 0 || options.MaxInputBytes < 0 ||
		options.OperandStackLimit < 0 || options.DictionaryStackLimit < 0 ||
		options.ExecutionStackLimit < 0 {
		return ErrInvalidOptions
	}
	return nil
}

func Render(data []byte, options Options) (*raster.Surface, document.Info, error) {
	surface, info, _, err := renderWithState(data, options)
	return surface, info, err
}

func renderWithState(data []byte, options Options) (*raster.Surface, document.Info, *graphics.State, error) {
	return renderWithPageDelivery(data, options, nil)
}

func renderWithPageDelivery(data []byte, options Options, pageHandler func(*graphics.State) error) (*raster.Surface, document.Info, *graphics.State, error) {
	return renderWithPageDeliveryBounds(data, options, pageHandler, false)
}

// renderWithPageDeliveryBounds optionally expands the shared raster canvas to
// include every DSC page box. Page snapshots can then crop their own geometry
// without losing content whose page-local bounds extend beyond the document box.
func renderWithPageDeliveryBounds(data []byte, options Options, pageHandler func(*graphics.State) error, includePageBounds bool) (*raster.Surface, document.Info, *graphics.State, error) {
	return renderWithPageDeliveryBoundsForSurface(data, options, pageHandler, includePageBounds, nil, nil, nil)
}

// renderWithPageDeliveryBoundsForSurface allows a selected-page raster caller
// to constrain the shared device canvas while the interpreter executes all pages.
func renderWithPageDeliveryBoundsForSurface(data []byte, options Options, pageHandler func(*graphics.State) error, includePageBounds bool, requestedSurfaceBounds *document.Box, requestedScale *[2]float64, requestedDeviceBounds *image.Rectangle) (*raster.Surface, document.Info, *graphics.State, error) {
	if options.Context != nil {
		if err := options.Context.Err(); err != nil {
			return nil, document.Info{}, nil, err
		}
	}
	// Validate caller-controlled limits before parsing potentially large or
	// adversarial PostScript input. All single- and multi-page backends share
	// this preflight through renderWithPageDelivery.
	if err := validateRenderOptions(options); err != nil {
		return nil, document.Info{}, nil, err
	}
	info, err := document.Parse(data)
	if err != nil {
		return nil, info, nil, err
	}
	source, err := document.ExtractPostScript(data)
	if err != nil {
		return nil, info, nil, err
}

	bounds, ok := info.PageBounds()
	if !ok || !finite(bounds.LLX, bounds.LLY, bounds.URX, bounds.URY) ||
		bounds.Width() <= 0 || bounds.Height() <= 0 {
		return nil, info, nil, ErrMissingPageBounds
	}
	surfaceBounds := bounds
	var surfaceSize document.RasterSize
	var scaleX, scaleY float64
	if includePageBounds {
		surfaceBounds = expandedPageBounds(info, bounds)
		if requestedSurfaceBounds != nil {
			surfaceBounds = *requestedSurfaceBounds
		}
		if requestedScale != nil {
			scaleX, scaleY = requestedScale[0], requestedScale[1]
		} else {
			scaleX, scaleY, err = pageRasterScale(info, bounds, options)
			if err != nil { return nil, info, nil, err }
		}
		if !finite(scaleX, scaleY) || scaleX <= 0 || scaleY <= 0 {
			return nil, info, nil, ErrInvalidOptions
		}
		if requestedDeviceBounds != nil {
			surfaceSize.Width, surfaceSize.Height = requestedDeviceBounds.Dx(), requestedDeviceBounds.Dy()
			if requestedDeviceBounds.Empty() || surfaceSize.Width <= 0 || surfaceSize.Height <= 0 {
				return nil, info, nil, ErrInvalidOptions
			}
		} else {
			surfaceSize.Width, err = scaledRasterDimension(surfaceBounds.Width() * scaleX)
			if err != nil {
				return nil, info, nil, err
			}
			surfaceSize.Height, err = scaledRasterDimension(surfaceBounds.Height() * scaleY)
			if err != nil {
				return nil, info, nil, err
			}
		}
	} else {
		surfaceSize, err = info.RasterDimensions(options.DPI, options.Width, options.Height)
		if err != nil {
			return nil, info, nil, err
		}
		scaleX = float64(surfaceSize.Width) / bounds.Width()
		scaleY = float64(surfaceSize.Height) / bounds.Height()
	}

	var surface *raster.Surface
	maxPixels := options.MaxPixels
	if maxPixels <= 0 {
		maxPixels = raster.DefaultMaxPixels
	}
	if requestedDeviceBounds != nil {
		surface, err = raster.NewSurfaceWithBounds(*requestedDeviceBounds, maxPixels)
	} else if options.MaxPixels > 0 {
		surface, err = raster.NewSurfaceWithLimit(surfaceSize.Width, surfaceSize.Height, options.MaxPixels)
	} else {
		surface, err = raster.NewSurface(surfaceSize.Width, surfaceSize.Height)
	}
	if err != nil {
		return nil, info, nil, fmt.Errorf(
			"render: allocate raster surface %dx%d for bounds [%g %g %g %g] at scale [%g %g]: %w",
			surfaceSize.Width, surfaceSize.Height,
			surfaceBounds.LLX, surfaceBounds.LLY, surfaceBounds.URX, surfaceBounds.URY,
			scaleX, scaleY, err,
		)
	}

	state, err := graphics.NewState(surface)
	if err != nil {
		return nil, info, nil, err
	}
	matrix := graphics.Matrix{
		A:  scaleX,
		D:  -scaleY,
		TX: -surfaceBounds.LLX * scaleX,
		TY: surfaceBounds.URY * scaleY,
	}
	if err := state.SetCTM(matrix); err != nil {
		return nil, info, nil, err
	}

	operandLimit := options.OperandStackLimit
	if operandLimit == 0 {
		operandLimit = defaultOperandStackLimit
	}
	dictionaryLimit := options.DictionaryStackLimit
	if dictionaryLimit == 0 {
		dictionaryLimit = defaultDictionaryStackLimit
	}
	executionLimit := options.ExecutionStackLimit
	if executionLimit == 0 {
		executionLimit = defaultExecutionStackLimit
	}
	budget := options.ExecutionBudget
	if budget == 0 {
		budget = defaultExecutionBudget
	}

	context, err := vm.NewExecutionContext(operandLimit, dictionaryLimit, budget)
	if err != nil {
		return nil, info, nil, err
	}
	if err := context.AttachGraphicsState(state); err != nil {
		return nil, info, nil, err
}
	if err := context.SetPageDeliveryHandler(pageHandler); err != nil {
		return nil, info, nil, err
	}
	interpreter, err := vm.NewInterpreter(context, vm.NewStandardOperatorRegistry(), executionLimit)
	if err != nil {
		return nil, info, nil, err
	}
	// Execute one top-level object at a time so currentfile and filter-backed
	// image DataSources can consume opaque payload bytes before the parser
	// resumes at the following PostScript token.
	stream := document.NewProgramStream(source)
	if err := stream.ExecuteAllWithOptions(interpreter, vm.ExecuteOptions{Context: options.Context}); err != nil {
		return nil, info, nil, fmt.Errorf("render: execute PostScript: %w", err)
	}
	return surface, info, state, nil
}

// RenderPages executes a PostScript document and returns an independent
// raster snapshot for each showpage-delivered page. DPI and explicit output
// dimensions are applied independently using each page's effective DSC bounds.
// A final undelivered page is included when it contains visible pixels; if the
// program never calls showpage, its final surface is returned as the sole page.
func RenderPages(data []byte, options Options) ([]*raster.Surface, document.Info, error) {
	return renderPagesSelected(data, options, "")
}

// renderPagesSelected executes the complete document while allocating a
// shared raster canvas only for the selected page boxes. Its origin is aligned
// to the document-wide device grid, preserving pixel phase without allocating
// the potentially enormous union of unselected page boxes.
func renderPagesSelected(data []byte, options Options, spec string) ([]*raster.Surface, document.Info, error) {
	selection, err := parsePageSelection(spec)
	if err != nil {
		return nil, document.Info{}, err
	}
	var pages []*raster.Surface
	info, err := renderPagesSelectedWithCallback(data, options, selection, func(_ int, surface *raster.Surface) error {
		pages = append(pages, surface)
		return nil
	})
	if err != nil {
		return nil, info, err
	}
	return pages, info, nil
}

// renderPagesSelectedWithCallback delivers selected page snapshots immediately
// after each showpage. Consumers that encode pages can release each RGBA
// surface before the interpreter advances, rather than retaining every
// selected page surface until the complete document has executed.
func renderPagesSelectedWithCallback(data []byte, options Options, selection pageSelection, deliver func(int, *raster.Surface) error) (document.Info, error) {
	if err := validateRenderOptions(options); err != nil { return document.Info{}, err }
	metadata, err := document.Parse(data)
	if err != nil { return metadata, err }
	documentBounds, ok := metadata.PageBounds()
	if !ok || !finite(documentBounds.LLX, documentBounds.LLY, documentBounds.URX, documentBounds.URY) ||
		documentBounds.Width() <= 0 || documentBounds.Height() <= 0 {
		return metadata, ErrMissingPageBounds
	}
	fullBounds, fullScaleX, fullScaleY, err := documentRasterGeometry(metadata, documentBounds, options)
	if err != nil { return metadata, err }
	selectedBounds := expandedPageBoundsForSelection(metadata, documentBounds, selection)
	maxPixels := options.MaxPixels
	if maxPixels <= 0 { maxPixels = raster.DefaultMaxPixels }

	scaleX, scaleY := fullScaleX, fullScaleY
	if !selection.all {
		scaleX, scaleY, err = pageRasterScaleForSelection(metadata, documentBounds, options, selection)
		if err != nil { return metadata, err }
		// Match full-document rendering's sampling grid whenever that grid can
		// represent the requested selection within its pixel budget. Computing
		// full bounds and scale together avoids two separate document-wide
		// metadata traversals. If an unselected page would force an
		// impractically large selected canvas, retain the selection-local scale.
		fullSelectionBounds, boundsErr := pageBoundsToDeviceRect(selectedBounds, fullBounds, fullScaleX, fullScaleY)
		if boundsErr == nil && int64(fullSelectionBounds.Dx()) <= maxPixels/int64(fullSelectionBounds.Dy()) {
			scaleX, scaleY = fullScaleX, fullScaleY
		}
	}

	fullWidth, err := scaledRasterDimension(fullBounds.Width() * scaleX)
	if err != nil { return metadata, err }
	fullHeight, err := scaledRasterDimension(fullBounds.Height() * scaleY)
	if err != nil { return metadata, err }
	fullFitsBudget := int64(fullWidth) <= maxPixels/int64(fullHeight)
	var deviceBounds image.Rectangle
	if fullFitsBudget {
		deviceBounds = image.Rect(0, 0, fullWidth, fullHeight)
	} else {
		deviceBounds, err = pageBoundsToDeviceRect(selectedBounds, fullBounds, scaleX, scaleY)
		if err != nil { return metadata, err }
	}
	surfaceBounds := fullBounds
	requestedScale := [2]float64{scaleX, scaleY}
	deliveredPages := 0
	selectedPageCount := 0
	pageHandler := func(state *graphics.State) error {
		pageIndex := deliveredPages
		deliveredPages++
		if state == nil || state.Surface() == nil || state.Surface().RGBA() == nil {
			return fmt.Errorf("render: showpage has no raster surface")
		}
		if selection.contains(pageIndex) {
			if options.MaxPages > 0 && selectedPageCount >= options.MaxPages {
				return fmt.Errorf("%w: limit %d", ErrTooManyPages, options.MaxPages)
			}
			if err := renderContextError(options); err != nil {
				return err
			}
			pageBounds, found := metadata.PageBoundsAt(pageIndex)
			if !found || !finite(pageBounds.LLX, pageBounds.LLY, pageBounds.URX, pageBounds.URY) ||
				pageBounds.Width() <= 0 || pageBounds.Height() <= 0 {
				pageBounds = documentBounds
			}
			snapshot, snapshotErr := clonePageSurface(state.Surface(), fullBounds, pageBounds, metadata, options, pageIndex, scaleX, scaleY)
			if snapshotErr != nil { return snapshotErr }
			if deliver != nil {
				if err := deliver(pageIndex, snapshot); err != nil {
					return err
				}
			}
			if err := renderContextError(options); err != nil {
				return err
			}
			selectedPageCount++
		}
		state.Surface().Fill(color.Transparent)
		return nil
	}
	surface, info, _, err := renderWithPageDeliveryBoundsForSurface(
		data, options, pageHandler, true, &surfaceBounds, &requestedScale, &deviceBounds,
	)
	if err != nil { return info, err }
	finalPage := deliveredPages
	hasFinalPage := deliveredPages == 0 || hasVisiblePixels(surface)
	if hasFinalPage {
		deliveredPages++
		if selection.contains(finalPage) {
			if options.MaxPages > 0 && selectedPageCount >= options.MaxPages {
				return info, fmt.Errorf("%w: limit %d", ErrTooManyPages, options.MaxPages)
			}
			if err := renderContextError(options); err != nil {
				return info, err
			}
			pageBounds, found := metadata.PageBoundsAt(finalPage)
			if !found || !finite(pageBounds.LLX, pageBounds.LLY, pageBounds.URX, pageBounds.URY) ||
				pageBounds.Width() <= 0 || pageBounds.Height() <= 0 {
				pageBounds = documentBounds
			}
			snapshot, snapshotErr := clonePageSurface(surface, fullBounds, pageBounds, metadata, options, finalPage, scaleX, scaleY)
			if snapshotErr != nil { return info, snapshotErr }
			if deliver != nil {
				if err := deliver(finalPage, snapshot); err != nil {
					return info, err
				}
			}
			if err := renderContextError(options); err != nil {
				return info, err
			}
			selectedPageCount++
		}
	}
	if err := selection.validate(deliveredPages); err != nil { return info, err }
	info.Pages = selectedPageCount
	return info, nil
}

// expandedPageBounds returns the union of the document box and all effective
// page boxes. The shared execution surface must cover this union because the
// interpreter keeps one CTM while showpage delivers successive page snapshots.
func expandedPageBounds(info document.Info, documentBounds document.Box) document.Box {
	return expandedPageBoundsForSelection(info, documentBounds, pageSelection{all: true})
}

// expandedPageBoundsForSelection bounds the shared interpreter canvas by the
// document box and only the selected page boxes. Drawing on skipped pages is
// still executed, but geometry outside this device region is clipped.
func expandedPageBoundsForSelection(info document.Info, documentBounds document.Box, selection pageSelection) document.Box {
	var bounds document.Box
	hasBounds := false
	// Full-document rendering must include the document box and every page
	// box. Do not delegate back to expandedPageBounds here: that helper routes
	// through this function for the shared implementation.
	includeDocumentBounds := selection.all
	pageCount := len(info.PageDetails)
	if pageCount == 0 {
		pageCount = 1
	}
	includePageBounds := func(index int) {
		page, ok := info.PageBoundsAt(index)
		if !ok || !finite(page.LLX, page.LLY, page.URX, page.URY) ||
			page.Width() <= 0 || page.Height() <= 0 {
			includeDocumentBounds = true
			return
		}
		if !hasBounds {
			bounds, hasBounds = page, true
			return
		}
		bounds.LLX = math.Min(bounds.LLX, page.LLX)
		bounds.LLY = math.Min(bounds.LLY, page.LLY)
		bounds.URX = math.Max(bounds.URX, page.URX)
		bounds.URY = math.Max(bounds.URY, page.URY)
	}
	if selection.all {
		for index := 0; index < pageCount; index++ {
			includePageBounds(index)
		}
	} else {
		// Visit only selected page metadata. Scanning every document page and
		// calling contains would make sparse selections O(document pages).
		for _, selectedRange := range selection.ranges {
			if selectedRange.first > pageCount {
				continue
			}
			last := selectedRange.last
			if last > pageCount {
				last = pageCount
			}
			for index := selectedRange.first - 1; ; index++ {
				includePageBounds(index)
				if index == last-1 {
					break
				}
			}
		}
	}
	// A selected final page without a DSC entry, or any selected page without
	// local bounds, falls back to the document box.
	if selection.max > pageCount {
		includeDocumentBounds = true
	}
	if !hasBounds {
		return documentBounds
	}
	if includeDocumentBounds {
		bounds.LLX = math.Min(bounds.LLX, documentBounds.LLX)
		bounds.LLY = math.Min(bounds.LLY, documentBounds.LLY)
		bounds.URX = math.Max(bounds.URX, documentBounds.URX)
		bounds.URY = math.Max(bounds.URY, documentBounds.URY)
	}
	return bounds
}

 // pageBoundsToDeviceRect converts world-space bounds into an absolute
// device-pixel rectangle relative to the same document grid as full rendering.
func pageBoundsToDeviceRect(bounds, grid document.Box, scaleX, scaleY float64) (image.Rectangle, error) {
	if !finite(bounds.LLX, bounds.LLY, bounds.URX, bounds.URY,
		grid.LLX, grid.LLY, grid.URX, grid.URY, scaleX, scaleY) ||
		bounds.Width() <= 0 || bounds.Height() <= 0 ||
		grid.Width() <= 0 || grid.Height() <= 0 || scaleX <= 0 || scaleY <= 0 {
		return image.Rectangle{}, ErrInvalidOptions
	}
	left := math.Floor((bounds.LLX - grid.LLX) * scaleX)
	top := math.Floor((grid.URY - bounds.URY) * scaleY)
	right := math.Ceil((bounds.URX - grid.LLX) * scaleX)
	bottom := math.Ceil((grid.URY - bounds.LLY) * scaleY)
	maxInt := float64(int(^uint(0) >> 1))
	minInt := -maxInt
	if !finite(left, top, right, bottom) ||
		left < minInt || top < minInt || right >= maxInt || bottom >= maxInt {
		return image.Rectangle{}, ErrInvalidOptions
	}
	deviceBounds := image.Rect(int(left), int(top), int(right), int(bottom))
	if deviceBounds.Empty() {
		return image.Rectangle{}, ErrInvalidOptions
	}
	return deviceBounds, nil
}

// alignPageBoundsToRasterGrid expands selected bounds to pixel edges on the
// same device-space grid used by full-document rendering.
func alignPageBoundsToRasterGrid(bounds, grid document.Box, scaleX, scaleY float64) document.Box {
	if !finite(bounds.LLX, bounds.LLY, bounds.URX, bounds.URY,
		grid.LLX, grid.LLY, grid.URX, grid.URY, scaleX, scaleY) ||
		bounds.Width() <= 0 || bounds.Height() <= 0 ||
		grid.Width() <= 0 || grid.Height() <= 0 || scaleX <= 0 || scaleY <= 0 {
		return bounds
	}
	left := math.Floor((bounds.LLX - grid.LLX) * scaleX)
	top := math.Floor((grid.URY - bounds.URY) * scaleY)
	right := math.Ceil((bounds.URX - grid.LLX) * scaleX)
	bottom := math.Ceil((grid.URY - bounds.LLY) * scaleY)
	return document.Box{
		LLX: grid.LLX + left/scaleX,
		LLY: grid.URY - bottom/scaleY,
		URX: grid.LLX + right/scaleX,
		URY: grid.URY - top/scaleY,
	}
}

// pageRasterScale selects a shared interpreter resolution high enough to
// produce every page's requested output dimensions. Individual snapshots are
// then downsampled to their exact page-local RasterDimensionsAt size.
func pageRasterScale(info document.Info, documentBounds document.Box, options Options) (float64, float64, error) {
	return pageRasterScaleForSelection(info, documentBounds, options, pageSelection{all: true})
}

// documentRasterGeometry computes the full-document raster grid in one pass.
// Bounds and scale both depend on every page, so keeping them together avoids
// repeating the same metadata traversal for selected-page rendering.
// rasterDimensionsForPage calculates dimensions from the already validated
// effective bounds. Treat those bounds as the temporary document box so the
// invalid page-local DSC metadata is not re-read and the page table is not
// copied for every page in large documents.
func rasterDimensionsForPage(_ document.Info, bounds document.Box, options Options) (document.RasterSize, error) {
	// Use a minimal one-page Info value so RasterDimensionsAt exercises the
	// same page-specific sizing contract without copying the source document's
	// potentially large PageDetails slice or re-reading invalid DSC metadata.
	pageInfo := document.Info{
		BoundingBox: &bounds,
		PageDetails: []document.Page{{BoundingBox: &bounds}},
	}
	return pageInfo.RasterDimensionsAt(0, options.DPI, options.Width, options.Height)
}

func documentRasterGeometry(info document.Info, documentBounds document.Box, options Options) (document.Box, float64, float64, error) {
	bounds := documentBounds
	pageCount := len(info.PageDetails)
	if pageCount == 0 {
		pageCount = 1
	}
	var scaleX, scaleY float64
	for index := 0; index < pageCount; index++ {
		pageBounds, ok := info.PageBoundsAt(index)
		if !ok || !finite(pageBounds.LLX, pageBounds.LLY, pageBounds.URX, pageBounds.URY) ||
			pageBounds.Width() <= 0 || pageBounds.Height() <= 0 {
			// Match expandedPageBounds and pageRasterScaleForSelection:
			// malformed or missing page-local metadata falls back to the
			// document box instead of making otherwise renderable input fail.
			pageBounds = documentBounds
		}
		bounds.LLX = math.Min(bounds.LLX, pageBounds.LLX)
		bounds.LLY = math.Min(bounds.LLY, pageBounds.LLY)
		bounds.URX = math.Max(bounds.URX, pageBounds.URX)
		bounds.URY = math.Max(bounds.URY, pageBounds.URY)

		size, err := rasterDimensionsForPage(info, pageBounds, options)
		if err != nil {
			return document.Box{}, 0, 0, err
		}
		scaleX = math.Max(scaleX, float64(size.Width)/pageBounds.Width())
		scaleY = math.Max(scaleY, float64(size.Height)/pageBounds.Height())
	}
	if !finite(scaleX, scaleY) || scaleX <= 0 || scaleY <= 0 {
		return document.Box{}, 0, 0, ErrInvalidOptions
	}
	return bounds, scaleX, scaleY, nil
}

func pageRasterScaleForSelection(info document.Info, documentBounds document.Box, options Options, selection pageSelection) (float64, float64, error) {
	pageCount := len(info.PageDetails)
	if pageCount == 0 {
		pageCount = 1
	}
	var scaleX, scaleY float64
	includePage := func(index int) error {
		bounds, ok := info.PageBoundsAt(index)
		if !ok || !finite(bounds.LLX, bounds.LLY, bounds.URX, bounds.URY) ||
			bounds.Width() <= 0 || bounds.Height() <= 0 {
			bounds = documentBounds
		}
		size, err := rasterDimensionsForPage(info, bounds, options)
		if err != nil {
			return err
		}
		if bounds.Width() <= 0 || bounds.Height() <= 0 {
			return ErrMissingPageBounds
		}
		scaleX = math.Max(scaleX, float64(size.Width)/bounds.Width())
		scaleY = math.Max(scaleY, float64(size.Height)/bounds.Height())
		return nil
	}
	if selection.all {
		for index := 0; index < pageCount; index++ {
			if err := includePage(index); err != nil {
				return 0, 0, err
			}
		}
	} else {
		// As with selected bounds, avoid scanning unselected page metadata.
		for _, selectedRange := range selection.ranges {
			if selectedRange.first > pageCount {
				continue
			}
			last := selectedRange.last
			if last > pageCount {
				last = pageCount
			}
			for index := selectedRange.first - 1; ; index++ {
				if err := includePage(index); err != nil {
					return 0, 0, err
				}
				if index == last-1 {
					break
				}
			}
		}
	}
	if scaleX == 0 || scaleY == 0 {
		// Keep invalid/out-of-range selections on the normal delivery path so
		// the final page-count validation returns the page-selection error.
		size, err := info.RasterDimensions(options.DPI, options.Width, options.Height)
		if err != nil {
			return 0, 0, err
		}
		scaleX = float64(size.Width) / documentBounds.Width()
		scaleY = float64(size.Height) / documentBounds.Height()
	}
	if !finite(scaleX, scaleY) || scaleX <= 0 || scaleY <= 0 {
		return 0, 0, ErrInvalidOptions
	}
	return scaleX, scaleY, nil
}
// clonePageSurface crops one page's effective DSC box from the shared device
// surface and returns the page-local requested raster dimensions. Pixel edges
// are rounded outward before resampling so fractional bounds are not clipped.
func clonePageSurface(source *raster.Surface, surfaceBounds, pageBounds document.Box, info document.Info, options Options, pageIndex int, scaleX, scaleY float64) (*raster.Surface, error) {
	if source == nil || source.RGBA() == nil ||
		!finite(surfaceBounds.LLX, surfaceBounds.LLY, surfaceBounds.URX, surfaceBounds.URY,
			pageBounds.LLX, pageBounds.LLY, pageBounds.URX, pageBounds.URY) ||
		surfaceBounds.Width() <= 0 || surfaceBounds.Height() <= 0 ||
		pageBounds.Width() <= 0 || pageBounds.Height() <= 0 {
		return nil, ErrMissingPageBounds
	}
	targetSize, err := rasterDimensionsForPage(info, pageBounds, options)
	if err != nil {
		return nil, err
	}
	if !finite(scaleX, scaleY) || scaleX <= 0 || scaleY <= 0 {
		return nil, ErrInvalidOptions
	}
	left := int(math.Floor((pageBounds.LLX - surfaceBounds.LLX) * scaleX))
	top := int(math.Floor((surfaceBounds.URY - pageBounds.URY) * scaleY))
	right := int(math.Ceil((pageBounds.URX - surfaceBounds.LLX) * scaleX))
	bottom := int(math.Ceil((surfaceBounds.URY - pageBounds.LLY) * scaleY))
	sourceBounds := source.RGBA().Bounds()
	left = maxRenderInt(left, sourceBounds.Min.X)
	top = maxRenderInt(top, sourceBounds.Min.Y)
	right = minRenderInt(right, sourceBounds.Max.X)
	bottom = minRenderInt(bottom, sourceBounds.Max.Y)
	if right <= left || bottom <= top {
		return nil, ErrMissingPageBounds
	}
	maxPixels := options.MaxPixels
	if maxPixels <= 0 {
		maxPixels = raster.DefaultMaxPixels
	}
	crop := image.Rect(left, top, right, bottom)
	// The outward-rounded crop is an intermediate sampling region, not the
	// page's output size. Fractional page origins can add an edge pixel to
	// that region; every page must still honor its own RasterDimensionsAt
	// contract at the default DPI as well as for explicit dimensions.
	target := image.Pt(targetSize.Width, targetSize.Height)
	if crop.Size() == target {
		snapshot, err := raster.NewSurfaceWithLimit(crop.Dx(), crop.Dy(), maxPixels)
		if err != nil {
			return nil, fmt.Errorf("render: allocate page snapshot: %w", err)
		}
		draw.Draw(snapshot.RGBA(), snapshot.RGBA().Bounds(), source.RGBA(), crop.Min, draw.Src)
		return snapshot, nil
	}
	// Resample directly from the shared surface's page region. Avoiding an
	// intermediate cropped surface lowers peak memory for explicitly sized
	// pages while retaining the same crop-local bilinear sampling geometry.
	return resizePageRegion(source, crop, target, maxPixels)
}

// resizePageRegion bilinearly resamples a rectangle of a source surface
// without allocating an intermediate crop. Sampling coordinates are local to
// region, so its output matches crop-then-resize while using one output buffer.
func resizePageRegion(source *raster.Surface, region image.Rectangle, target image.Point, maxPixels int64) (*raster.Surface, error) {
	if source == nil || source.RGBA() == nil || target.X <= 0 || target.Y <= 0 ||
		region.Empty() || region.Intersect(source.RGBA().Bounds()) != region {
		return nil, ErrInvalidOptions
	}
	resized, err := raster.NewSurfaceWithLimit(target.X, target.Y, maxPixels)
	if err != nil {
		return nil, fmt.Errorf("render: allocate resized page: %w", err)
	}
	src := source.RGBA()
	dst := resized.RGBA()
	sw, sh := region.Dx(), region.Dy()
	dw, dh := dst.Bounds().Dx(), dst.Bounds().Dy()

	// A same-size crop is a row copy, not a resampling operation. This avoids
	// allocating axis tables and preserves every source channel exactly.
	if sw == dw && sh == dh {
		for y := 0; y < sh; y++ {
			srcOffset := src.PixOffset(region.Min.X, region.Min.Y+y)
			dstOffset := dst.PixOffset(0, y)
			copy(dst.Pix[dstOffset:dstOffset+dw*4], src.Pix[srcOffset:srcOffset+sw*4])
		}
		return resized, nil
	}

	// Source coordinates depend only on the destination axis. Precompute them
	// once so the inner pixel loop avoids repeated floating-point division,
	// clamping, floor, and coordinate conversion.
	type axisSample struct {
		first, second int
		fraction      float64
	}
	xSamples := make([]axisSample, dw)
	for x := range xSamples {
		sourceX := (float64(x)+0.5)*float64(sw)/float64(dw) - 0.5
		if sourceX < 0 {
			sourceX = 0
		}
		if sourceX > float64(sw-1) {
			sourceX = float64(sw - 1)
		}
		first := int(math.Floor(sourceX))
		xSamples[x] = axisSample{first: first, second: minRenderInt(first+1, sw-1), fraction: sourceX - float64(first)}
	}
	ySamples := make([]axisSample, dh)
	for y := range ySamples {
		sourceY := (float64(y)+0.5)*float64(sh)/float64(dh) - 0.5
		if sourceY < 0 {
			sourceY = 0
		}
		if sourceY > float64(sh-1) {
			sourceY = float64(sh - 1)
		}
		first := int(math.Floor(sourceY))
		ySamples[y] = axisSample{first: first, second: minRenderInt(first+1, sh-1), fraction: sourceY - float64(first)}
	}

	for y, sampleY := range ySamples {
		for x, sampleX := range xSamples {
			p00 := src.PixOffset(region.Min.X+sampleX.first, region.Min.Y+sampleY.first)
			p10 := src.PixOffset(region.Min.X+sampleX.second, region.Min.Y+sampleY.first)
			p01 := src.PixOffset(region.Min.X+sampleX.first, region.Min.Y+sampleY.second)
			p11 := src.PixOffset(region.Min.X+sampleX.second, region.Min.Y+sampleY.second)
			out := dst.PixOffset(x, y)
			for channel := 0; channel < 4; channel++ {
				top := float64(src.Pix[p00+channel])*(1-sampleX.fraction) + float64(src.Pix[p10+channel])*sampleX.fraction
				bottom := float64(src.Pix[p01+channel])*(1-sampleX.fraction) + float64(src.Pix[p11+channel])*sampleX.fraction
				value := top*(1-sampleY.fraction) + bottom*sampleY.fraction
				if value < 0 {
					value = 0
				}
				if value > 255 {
					value = 255
				}
				dst.Pix[out+channel] = uint8(math.Round(value))
			}
		}
	}
	return resized, nil
}

// resizePageSurface performs bilinear resampling in premultiplied RGBA space.
// Raster surfaces use premultiplied channels, so interpolating each channel
// independently preserves correct alpha behavior at transparent edges.
func resizePageSurface(source *raster.Surface, target image.Point, maxPixels int64) (*raster.Surface, error) {
	if source == nil || source.RGBA() == nil || target.X <= 0 || target.Y <= 0 {
		return nil, ErrInvalidOptions
	}
	resized, err := raster.NewSurfaceWithLimit(target.X, target.Y, maxPixels)
	if err != nil {
		return nil, fmt.Errorf("render: allocate resized page: %w", err)
	}
	src := source.RGBA()
	dst := resized.RGBA()
	sw, sh := src.Bounds().Dx(), src.Bounds().Dy()
	dw, dh := dst.Bounds().Dx(), dst.Bounds().Dy()

	// An unchanged size needs no interpolation or sampling tables. Copy rows
	// directly while keeping the destination independently owned.
	if sw == dw && sh == dh {
		for y := 0; y < sh; y++ {
			srcOffset := src.PixOffset(0, y)
			dstOffset := dst.PixOffset(0, y)
			copy(dst.Pix[dstOffset:dstOffset+dw*4], src.Pix[srcOffset:srcOffset+sw*4])
		}
		return resized, nil
	}

	// Precompute axis coordinates once per output row/column rather than
	// repeating floating-point mapping and clamping for every output pixel.
	type axisSample struct {
		first, second int
		fraction      float64
	}
	xSamples := make([]axisSample, dw)
	for x := range xSamples {
		sourceX := (float64(x)+0.5)*float64(sw)/float64(dw) - 0.5
		if sourceX < 0 {
			sourceX = 0
		}
		if sourceX > float64(sw-1) {
			sourceX = float64(sw - 1)
		}
		first := int(math.Floor(sourceX))
		xSamples[x] = axisSample{first: first, second: minRenderInt(first+1, sw-1), fraction: sourceX - float64(first)}
	}
	ySamples := make([]axisSample, dh)
	for y := range ySamples {
		sourceY := (float64(y)+0.5)*float64(sh)/float64(dh) - 0.5
		if sourceY < 0 {
			sourceY = 0
		}
		if sourceY > float64(sh-1) {
			sourceY = float64(sh - 1)
		}
		first := int(math.Floor(sourceY))
		ySamples[y] = axisSample{first: first, second: minRenderInt(first+1, sh-1), fraction: sourceY - float64(first)}
	}

	for y, sampleY := range ySamples {
		for x, sampleX := range xSamples {
			p00 := src.PixOffset(sampleX.first, sampleY.first)
			p10 := src.PixOffset(sampleX.second, sampleY.first)
			p01 := src.PixOffset(sampleX.first, sampleY.second)
			p11 := src.PixOffset(sampleX.second, sampleY.second)
			out := dst.PixOffset(x, y)
			for channel := 0; channel < 4; channel++ {
				top := float64(src.Pix[p00+channel])*(1-sampleX.fraction) + float64(src.Pix[p10+channel])*sampleX.fraction
				bottom := float64(src.Pix[p01+channel])*(1-sampleX.fraction) + float64(src.Pix[p11+channel])*sampleX.fraction
				value := top*(1-sampleY.fraction) + bottom*sampleY.fraction
				if value < 0 {
					value = 0
				}
				if value > 255 {
					value = 255
				}
				dst.Pix[out+channel] = uint8(math.Round(value))
			}
		}
	}
	return resized, nil
}

func scaledRasterDimension(value float64) (int, error) {
	maxIntValue := int(^uint(0) >> 1)
	if !finite(value) || value <= 0 || value >= float64(maxIntValue) {
		return 0, ErrInvalidOptions
	}
	return int(math.Ceil(value)), nil
}

func minRenderInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxRenderInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func cloneSurface(source *raster.Surface, options Options) (*raster.Surface, error) {
	if source == nil || source.RGBA() == nil {
		return nil, fmt.Errorf("render: cannot clone nil surface")
	}
	maxPixels := options.MaxPixels
	if maxPixels <= 0 {
		maxPixels = raster.DefaultMaxPixels
	}
	snapshot, err := raster.NewSurfaceWithLimit(source.Bounds().Dx(), source.Bounds().Dy(), maxPixels)
	if err != nil {
		return nil, fmt.Errorf("render: allocate page snapshot: %w", err)
	}
	copy(snapshot.RGBA().Pix, source.RGBA().Pix)
	return snapshot, nil
}

func hasVisiblePixels(surface *raster.Surface) bool {
	if surface == nil || surface.RGBA() == nil {
		return false
	}
	pixels := surface.RGBA().Pix
	for i := 3; i < len(pixels); i += 4 {
		if pixels[i] != 0 {
			return true
		}
	}
	return false
}

// outputBudgetWriter rejects a write before forwarding it when the complete
// chunk would exceed the configured output budget.
type outputBudgetWriter struct {
	writer io.Writer
	limit int64
	written int64
}

func (w *outputBudgetWriter) Write(p []byte) (int, error) {
	if int64(len(p)) > w.limit-w.written {
		return 0, fmt.Errorf("%w: limit %d bytes", ErrOutputTooLarge, w.limit)
	}
	n, err := w.writer.Write(p)
	if n < 0 || n > len(p) {
		return 0, fmt.Errorf("render: invalid output writer count %d for %d-byte write", n, len(p))
	}
	w.written += int64(n)
	if n != len(p) && err == nil {
		err = io.ErrShortWrite
	}
	return n, err
}

func outputLimit(options Options) int64 {
	if options.MaxOutputBytes <= 0 {
		return int64(^uint64(0) >> 1)
	}
	return options.MaxOutputBytes
}

func checkOutputBudget(options Options, written *int64, size int) error {
	if options.MaxOutputBytes <= 0 {
		return nil
	}
	if int64(size) > options.MaxOutputBytes-*written {
		return fmt.Errorf("%w: limit %d bytes", ErrOutputTooLarge, options.MaxOutputBytes)
	}
	*written += int64(size)
	return nil
}

// RenderPNG renders a PS/EPS document and encodes its pixels as PNG.
func RenderPNG(data []byte, writer io.Writer, options Options) (document.Info, error) {
	if writer == nil {
		return document.Info{}, fmt.Errorf("render: nil PNG writer")
	}
	surface, info, err := Render(data, options)
	if err != nil {
		return info, err
	}
	// Encode directly to the caller's writer. Buffering the complete PNG
	// duplicates the encoded image in memory for no functional benefit.
	if err := surface.EncodePNG(&outputBudgetWriter{writer: writer, limit: outputLimit(options)}); err != nil {
		return info, fmt.Errorf("render: encode PNG: %w", err)
	}
	return info, nil
}

// RenderJPEG renders a PS/EPS document and encodes it as JPEG. A nil background
// selects opaque white for transparent source pixels.
func RenderJPEG(data []byte, writer io.Writer, quality int, background color.Color, options Options) (document.Info, error) {
	if writer == nil {
		return document.Info{}, fmt.Errorf("render: nil JPEG writer")
	}
	// Reject invalid encoder settings before parsing or executing potentially
	// expensive PostScript input, matching RenderJPEGPages.
	if quality < 1 || quality > 100 {
		return document.Info{}, raster.ErrInvalidJPEGQuality
	}
	if background == nil {
		background = color.White
	}
	surface, info, err := Render(data, options)
	if err != nil {
		return info, err
	}
	// Encode directly to the caller's writer. Keeping a complete encoded JPEG
	// in an intermediate buffer duplicates the compressed image in memory.
	if err := surface.EncodeJPEG(&outputBudgetWriter{writer: writer, limit: outputLimit(options)}, quality, background); err != nil {
		return info, fmt.Errorf("render: encode JPEG: %w", err)
	}
	return info, nil
}


 // RenderPNGPages renders every page in a PS document and returns one encoded
// PNG byte slice per page. Each page is independently snapshotted at showpage;
// a final undelivered page follows the same rules as RenderPages.
func RenderPNGPages(data []byte, options Options) ([][]byte, document.Info, error) {
	return RenderPNGPageSelection(data, options, "")
}

// RenderJPEGPages renders every page in a PS document and returns one encoded
// JPEG byte slice per page. A nil background selects opaque white for
// transparent source pixels.
func RenderJPEGPages(data []byte, quality int, background color.Color, options Options) ([][]byte, document.Info, error) {
	return RenderJPEGPageSelection(data, quality, background, options, "")
}

func finite(values ...float64) bool {
	for _, value := range values {
		if math.IsNaN(value) || math.IsInf(value, 0) {
			return false
		}
	}
	return true
}


// paintEvent merges path and text snapshots into their original PostScript
// execution order. Backends must consume this stream rather than painting all
// paths before all text, which would change overlapping paint semantics.
type paintEvent struct {
	sequence uint64
	paint    *graphics.PaintOperation
	text     *graphics.TextOperation
    image    *graphics.ImageOperation
}

func orderedPaintEvents(state *graphics.State) []paintEvent {
	if state == nil {
		return nil
	}
	paints := state.Operations()
	texts := state.TextOperations()
    images := state.ImageOperations()
	events := make([]paintEvent, 0, len(paints)+len(texts)+len(images))
	for i := range paints {
		operation := paints[i]
		events = append(events, paintEvent{sequence: operation.Sequence, paint: &operation})
	}
	for i := range texts {
		operation := texts[i]
		events = append(events, paintEvent{sequence: operation.Sequence, text: &operation})
	}
    for i := range images {
        operation := images[i]
        events = append(events, paintEvent{sequence: operation.Sequence, image: &operation})
    }
	sort.SliceStable(events, func(i, j int) bool {
		return events[i].sequence < events[j].sequence
	})
	return events
}
