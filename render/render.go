// Package render connects PS/EPS document loading, VM execution, graphics,
// and raster encoding into a minimal end-to-end rendering pipeline.
package render

import (
	"bytes"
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
	// ErrUnsupportedImageOutput is retained for source compatibility; PDF image alpha is serialized with SMask resources.
	ErrUnsupportedImageOutput = errors.New("render: unsupported PDF image representation")
)

// Options controls page resolution, output dimensions, and interpreter limits.
// Zero values select conservative defaults; Width and Height may be supplied
// independently to preserve the effective page aspect ratio. Multi-page raster
// APIs apply these dimensions independently to each page's DSC bounds.
type Options struct {
	DPI                  float64
	Width                int
	Height               int
	MaxPixels            int64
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
func validateRenderOptions(options Options) error {
	if !finite(options.DPI) || options.DPI < 0 ||
		options.Width < 0 || options.Height < 0 || options.MaxPixels < 0 ||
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
func renderWithPageDeliveryBoundsForSurface(data []byte, options Options, pageHandler func(*graphics.State) error, includePageBounds bool, requestedSurfaceBounds *document.Box, requestedScale *[2]float64, requestedMatrix *graphics.Matrix) (*raster.Surface, document.Info, *graphics.State, error) {
	// Validate caller-controlled limits before parsing potentially large or
	// adversarial PostScript input. All single- and multi-page backends share
	// this preflight through renderWithPageDelivery.
	if err := validateRenderOptions(options); err != nil {
		return nil, document.Info{}, nil, err
	}
	info, program, err := document.LoadProgram(data)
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
		surfaceSize.Width, err = scaledRasterDimension(surfaceBounds.Width() * scaleX)
		if err != nil {
			return nil, info, nil, err
		}
		surfaceSize.Height, err = scaledRasterDimension(surfaceBounds.Height() * scaleY)
		if err != nil {
			return nil, info, nil, err
		}
	} else {
		surfaceSize, err = info.RasterDimensions(options.DPI, options.Width, options.Height)
		if err != nil {
			return nil, info, nil, err
		}
		scaleX = float64(surfaceSize.Width) / bounds.Width()
		scaleY = float64(surfaceSize.Height) / bounds.Height()
	}

	surfaceOrigin := image.Point{}
	matrix := graphics.Matrix{
		A:  scaleX,
		D:  -scaleY,
		TX: -surfaceBounds.LLX * scaleX,
		TY: surfaceBounds.URY * scaleY,
	}
	if requestedMatrix != nil {
		// The requested CTM retains the reference surface's global device
		// coordinates. Move only the compact image rectangle to the matching
		// integer device offset, rather than translating the CTM itself. This
		// keeps inverse image transforms and clip sampling bit-for-bit aligned
		// with a full render while allocating only the selected rectangle.
		offsetX := math.Round(requestedMatrix.TX - matrix.TX)
		offsetY := math.Round(requestedMatrix.TY - matrix.TY)
		if !finite(offsetX, offsetY) || offsetX < float64(-int(^uint(0)>>1)-1) ||
			offsetX >= float64(int(^uint(0)>>1)) || offsetY < float64(-int(^uint(0)>>1)-1) ||
			offsetY >= float64(int(^uint(0)>>1)) {
			return nil, info, nil, ErrInvalidOptions
		}
		surfaceOrigin = image.Pt(int(offsetX), int(offsetY))
		matrix = *requestedMatrix
	}
	var surface *raster.Surface
	if options.MaxPixels > 0 {
		surface, err = raster.NewSurfaceWithLimitAt(surfaceSize.Width, surfaceSize.Height, options.MaxPixels, surfaceOrigin)
	} else {
		surface, err = raster.NewSurfaceWithLimitAt(surfaceSize.Width, surfaceSize.Height, raster.DefaultMaxPixels, surfaceOrigin)
	}
	if err != nil {
		return nil, info, nil, fmt.Errorf(
			"render: allocate raster surface %dx%d for bounds [%g %g %g %g] at scale (%g,%g), max pixels %d: %w",
			surfaceSize.Width, surfaceSize.Height,
			surfaceBounds.LLX, surfaceBounds.LLY, surfaceBounds.URX, surfaceBounds.URY,
			scaleX, scaleY, options.MaxPixels, err,
		)
	}

	state, err := graphics.NewState(surface)
	if err != nil {
		return nil, info, nil, err
	}
	if !finite(matrix.A, matrix.B, matrix.C, matrix.D, matrix.TX, matrix.TY) {
		return nil, info, nil, ErrInvalidOptions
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
	if err := interpreter.Execute(program); err != nil {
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

// renderPagesSelected executes the complete document in source order,
// retaining snapshots only for requested pages. Selected renders use a compact
// canvas aligned to the full-render raster origin; full renders retain the
// canonical expanded canvas and historical fractional crop behavior.
func renderPagesSelected(data []byte, options Options, spec string) ([]*raster.Surface, document.Info, error) {
	selection, err := parsePageSelection(spec)
	if err != nil {
		return nil, document.Info{}, err
	}

	if err := validateRenderOptions(options); err != nil {
		return nil, document.Info{}, err
	}
	metadata, err := document.Parse(data)
	if err != nil {
		return nil, metadata, err
	}
	documentBounds, ok := metadata.PageBounds()
	if !ok || !finite(documentBounds.LLX, documentBounds.LLY, documentBounds.URX, documentBounds.URY) ||
		documentBounds.Width() <= 0 || documentBounds.Height() <= 0 {
		return nil, metadata, ErrMissingPageBounds
	}

	// Bound the execution canvas and raster scale to selected pages. A full
	// render keeps its historical, unaligned bounds so fractional page origins
	// retain the established outward-rounded crop dimensions. A selection is
	// aligned to the full render's raster origin (not the document box), which
	// preserves the same global pixel lattice without allocating other pages.
	surfaceBounds := expandedPageBoundsForSelection(metadata, documentBounds, selection)
	scaleX, scaleY, err := pageRasterScaleForSelection(metadata, documentBounds, options, selection)
	if err != nil {
		return nil, metadata, err
	}
	// Explicit output dimensions are applied after cropping a shared device
	// surface. Full-document rendering chooses one device scale large enough
	// for every page, so use that same scale for a selected page whenever its
	// selected-only canvas still fits the caller's pixel budget. The canvas
	// remains bounded to selected page boxes; unselected page extents are never
	// allocated. If the reference scale would exceed MaxPixels, retain the
	// selected-only scale to preserve resource isolation.
	if !selection.all && (options.Width > 0 || options.Height > 0) {
		fullScaleX, fullScaleY, scaleErr := pageRasterScale(metadata, documentBounds, options)
		if scaleErr != nil {
			return nil, metadata, scaleErr
		}
		maxPixels := options.MaxPixels
		if maxPixels <= 0 {
			maxPixels = raster.DefaultMaxPixels
		}
		width, widthErr := scaledRasterDimension(surfaceBounds.Width() * fullScaleX)
		height, heightErr := scaledRasterDimension(surfaceBounds.Height() * fullScaleY)
		if widthErr == nil && heightErr == nil && int64(width) <= maxPixels/int64(height) {
			scaleX, scaleY = fullScaleX, fullScaleY
		}
	}
	rasterOrigin := surfaceBounds
	var pixelOffsetX, pixelOffsetY float64
	if !selection.all {
		// Keep the full-render sampling phase while translating it into the
		// compact selected canvas. Reconstructing selected document bounds and
		// multiplying them by scale can introduce subpixel CTM noise. The
		// selected origin is an integral pixel offset from rasterOrigin, so
		// subtract that integer from the full-render translation instead.
		rasterOrigin = expandedPageBounds(metadata, documentBounds)
		surfaceBounds, err = alignBoundsToRasterGrid(rasterOrigin, surfaceBounds, scaleX, scaleY)
		if err != nil {
			return nil, metadata, err
		}
		pixelOffsetX = math.Round((surfaceBounds.LLX - rasterOrigin.LLX) * scaleX)
		pixelOffsetY = math.Round((rasterOrigin.URY - surfaceBounds.URY) * scaleY)
	}
	matrix := graphics.Matrix{
		A:  scaleX,
		D:  -scaleY,
		TX: -rasterOrigin.LLX*scaleX - pixelOffsetX,
		TY: rasterOrigin.URY*scaleY - pixelOffsetY,
	}
	if !finite(matrix.TX, matrix.TY) {
		return nil, metadata, ErrInvalidOptions
	}

	selectedPages := make(map[int]*raster.Surface)
	deliveredPages := 0
	pageHandler := func(state *graphics.State) error {
		pageIndex := deliveredPages
		deliveredPages++
		if state == nil || state.Surface() == nil || state.Surface().RGBA() == nil {
			return fmt.Errorf("render: showpage has no raster surface")
		}
		if !selection.contains(pageIndex) {
			state.Surface().Fill(color.Transparent)
			return nil
		}
		pageBounds, found := metadata.PageBoundsAt(pageIndex)
		if !found {
			pageBounds = documentBounds
		}
		snapshot, snapshotErr := clonePageSurface(state.Surface(), surfaceBounds, pageBounds, metadata, options, pageIndex, scaleX, scaleY)
		if snapshotErr != nil {
			return snapshotErr
		}
		selectedPages[pageIndex] = snapshot
		state.Surface().Fill(color.Transparent)
		return nil
	}

	// The shared interpreter still executes pages in source order, but the
	// surface is limited to the selected-page union and skipped snapshots are
	// discarded immediately.
	surface, info, _, err := renderWithPageDeliveryBoundsForSurface(
		data, options, pageHandler, true, &surfaceBounds, &[2]float64{scaleX, scaleY}, &matrix,
	)
	if err != nil {
		return nil, info, err
	}
	finalPage := deliveredPages
	hasFinalPage := deliveredPages == 0 || hasVisiblePixels(surface)
	if hasFinalPage {
		deliveredPages++
		if selection.contains(finalPage) {
			pageBounds, found := metadata.PageBoundsAt(finalPage)
			if !found {
				pageBounds = documentBounds
			}
			snapshot, snapshotErr := clonePageSurface(surface, surfaceBounds, pageBounds, metadata, options, finalPage, scaleX, scaleY)
			if snapshotErr != nil {
				return nil, info, snapshotErr
			}
			selectedPages[finalPage] = snapshot
		}
	}
	if err := selection.validate(deliveredPages); err != nil {
		return nil, info, err
	}
	pages := make([]*raster.Surface, 0, len(selectedPages))
	for _, index := range selection.indices(deliveredPages) {
		if page := selectedPages[index]; page != nil {
			pages = append(pages, page)
		}
	}
	info.Pages = len(pages)
	return pages, info, nil
}

// alignBoundsToRasterGrid expands bounds outward to integer pixel boundaries
// on the reference document's raster grid. Its returned origin therefore
// produces the same device-space sampling phase as rendering reference in full.
func alignBoundsToRasterGrid(reference, bounds document.Box, scaleX, scaleY float64) (document.Box, error) {
	if !finite(reference.LLX, reference.URY, bounds.LLX, bounds.LLY, bounds.URX, bounds.URY, scaleX, scaleY) ||
		reference.Width() <= 0 || reference.Height() <= 0 || bounds.Width() <= 0 || bounds.Height() <= 0 ||
		scaleX <= 0 || scaleY <= 0 {
		return document.Box{}, ErrInvalidOptions
	}
	left := math.Floor((bounds.LLX - reference.LLX) * scaleX)
	top := math.Floor((reference.URY - bounds.URY) * scaleY)
	right := math.Ceil((bounds.URX - reference.LLX) * scaleX)
	bottom := math.Ceil((reference.URY - bounds.LLY) * scaleY)
	if !finite(left, top, right, bottom) || right <= left || bottom <= top {
		return document.Box{}, ErrInvalidOptions
	}
	aligned := document.Box{
		LLX: reference.LLX + left/scaleX,
		LLY: reference.URY - bottom/scaleY,
		URX: reference.LLX + right/scaleX,
		URY: reference.URY - top/scaleY,
	}
	if !finite(aligned.LLX, aligned.LLY, aligned.URX, aligned.URY) ||
		aligned.Width() <= 0 || aligned.Height() <= 0 {
		return document.Box{}, ErrInvalidOptions
	}
	return aligned, nil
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
	if pageCount == 0 { pageCount = 1 }
	for index := 0; index < pageCount; index++ {
		if !selection.contains(index) { continue }
		page, ok := info.PageBoundsAt(index)
		if !ok || !finite(page.LLX, page.LLY, page.URX, page.URY) ||
			page.Width() <= 0 || page.Height() <= 0 {
			includeDocumentBounds = true
			continue
		}
		if !hasBounds {
			bounds, hasBounds = page, true
			continue
		}
		bounds.LLX = math.Min(bounds.LLX, page.LLX)
		bounds.LLY = math.Min(bounds.LLY, page.LLY)
		bounds.URX = math.Max(bounds.URX, page.URX)
		bounds.URY = math.Max(bounds.URY, page.URY)
	}
	// A selected final page without a DSC entry, or any selected page without
	// local bounds, falls back to the document box.
	if selection.max > pageCount { includeDocumentBounds = true }
	if !hasBounds { return documentBounds }
	if includeDocumentBounds {
		bounds.LLX = math.Min(bounds.LLX, documentBounds.LLX)
		bounds.LLY = math.Min(bounds.LLY, documentBounds.LLY)
		bounds.URX = math.Max(bounds.URX, documentBounds.URX)
		bounds.URY = math.Max(bounds.URY, documentBounds.URY)
	}
	return bounds
}

// pageRasterScale selects a shared interpreter resolution high enough to
// produce every page's requested output dimensions. Individual snapshots are
// then downsampled to their exact page-local RasterDimensionsAt size.
func pageRasterScale(info document.Info, documentBounds document.Box, options Options) (float64, float64, error) {
	return pageRasterScaleForSelection(info, documentBounds, options, pageSelection{all: true})
}

func pageRasterScaleForSelection(info document.Info, documentBounds document.Box, options Options, selection pageSelection) (float64, float64, error) {
	pageCount := len(info.PageDetails)
	if pageCount == 0 {
		pageCount = 1
	}
	var scaleX, scaleY float64
	dpi := options.DPI
	if dpi == 0 {
		dpi = 72
	}
	for index := 0; index < pageCount; index++ {
		if !selection.contains(index) {
			continue
		}
		bounds, ok := info.PageBoundsAt(index)
		if !ok {
			bounds = documentBounds
		}
		if !finite(bounds.LLX, bounds.LLY, bounds.URX, bounds.URY) ||
			bounds.Width() <= 0 || bounds.Height() <= 0 {
			return 0, 0, ErrMissingPageBounds
		}

		// Keep the interpreter's device scale tied to the requested geometry,
		// not to RasterDimensionsAt's already-ceiled integer result. Deriving
		// scale from ceil(width*dpi/72)/width can produce a value whose product
		// is infinitesimally above an integer; clonePageSurface then applies
		// ceil again and invents an extra edge pixel (notably for 9.5pt pages).
		pageScaleX, pageScaleY := dpi/72, dpi/72
		switch {
		case options.Width > 0 && options.Height > 0:
			pageScaleX = float64(options.Width) / bounds.Width()
			pageScaleY = float64(options.Height) / bounds.Height()
		case options.Width > 0:
			pageScaleX = float64(options.Width) / bounds.Width()
			pageScaleY = pageScaleX
		case options.Height > 0:
			pageScaleY = float64(options.Height) / bounds.Height()
			pageScaleX = pageScaleY
		}
		scaleX = math.Max(scaleX, pageScaleX)
		scaleY = math.Max(scaleY, pageScaleY)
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

// rasterPixelFloor and rasterPixelCeil snap values that differ from an
// integer only by floating-point reconstruction noise. Selected canvases are
// reconstructed from integer device-pixel offsets; multiplying their origins
// back by the scale can otherwise turn an exact edge (for example 10) into
// 10.000000000000002 and spuriously include an extra crop pixel.
func rasterPixelEdge(value float64) float64 {
	nearest := math.Round(value)
	magnitude := math.Abs(value)
	ulp := math.Nextafter(magnitude, math.Inf(1)) - magnitude
	tolerance := 8 * ulp
	if math.Abs(value-nearest) <= tolerance {
		return nearest
	}
	return value
}

func rasterPixelFloor(value float64) int {
	return int(math.Floor(rasterPixelEdge(value)))
}

func rasterPixelCeil(value float64) int {
	return int(math.Ceil(rasterPixelEdge(value)))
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
	targetSize, err := info.RasterDimensionsAt(pageIndex, options.DPI, options.Width, options.Height)
	if err != nil {
		targetSize, err = info.RasterDimensions(options.DPI, options.Width, options.Height)
		if err != nil {
			return nil, err
		}
	}
	if !finite(scaleX, scaleY) || scaleX <= 0 || scaleY <= 0 {
		return nil, ErrInvalidOptions
	}
	left := rasterPixelFloor((pageBounds.LLX - surfaceBounds.LLX) * scaleX)
	top := rasterPixelFloor((surfaceBounds.URY - pageBounds.URY) * scaleY)
	right := rasterPixelCeil((pageBounds.URX - surfaceBounds.LLX) * scaleX)
	bottom := rasterPixelCeil((surfaceBounds.URY - pageBounds.LLY) * scaleY)
	sourceBounds := source.RGBA().Bounds()
	left = maxRenderInt(left, 0)
	top = maxRenderInt(top, 0)
	right = minRenderInt(right, sourceBounds.Dx())
	bottom = minRenderInt(bottom, sourceBounds.Dy())
	if right <= left || bottom <= top {
		return nil, ErrMissingPageBounds
	}
	maxPixels := options.MaxPixels
	if maxPixels <= 0 {
		maxPixels = raster.DefaultMaxPixels
	}
	crop := image.Rect(
		sourceBounds.Min.X+left, sourceBounds.Min.Y+top,
		sourceBounds.Min.X+right, sourceBounds.Min.Y+bottom,
	)
	// At the natural DPI, preserve the outward-rounded crop dimensions.
	// A fractional page origin can legitimately add an edge pixel beyond
	// ceil(page width/height * scale); resampling back to RasterDimensionsAt
	// would silently discard that pixel.
	if options.Width == 0 && options.Height == 0 {
		snapshot, err := raster.NewSurfaceWithLimit(crop.Dx(), crop.Dy(), maxPixels)
		if err != nil {
			return nil, fmt.Errorf("render: allocate page snapshot: %w", err)
		}
		draw.Draw(snapshot.RGBA(), snapshot.RGBA().Bounds(), source.RGBA(), crop.Min, draw.Src)
		return snapshot, nil
	}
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

// RenderPNG renders a PS/EPS document and encodes its pixels as PNG.
func RenderPNG(data []byte, writer io.Writer, options Options) (document.Info, error) {
	if writer == nil {
		return document.Info{}, fmt.Errorf("render: nil PNG writer")
	}
	surface, info, err := Render(data, options)
	if err != nil {
		return info, err
	}
	var encoded bytes.Buffer
	if err := surface.EncodePNG(&encoded); err != nil {
		return info, fmt.Errorf("render: encode PNG: %w", err)
	}
	if _, err := io.Copy(writer, bytes.NewReader(encoded.Bytes())); err != nil {
		return info, fmt.Errorf("render: write PNG: %w", err)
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
	var encoded bytes.Buffer
	if err := surface.EncodeJPEG(&encoded, quality, background); err != nil {
		return info, fmt.Errorf("render: encode JPEG: %w", err)
	}
	if _, err := io.Copy(writer, bytes.NewReader(encoded.Bytes())); err != nil {
		return info, fmt.Errorf("render: write JPEG: %w", err)
	}
	return info, nil
}


 // RenderPNGPages renders every page in a PS document and returns one encoded
// PNG byte slice per page. Each page is independently snapshotted at showpage;
// a final undelivered page follows the same rules as RenderPages.
func RenderPNGPages(data []byte, options Options) ([][]byte, document.Info, error) {
	surfaces, info, err := RenderPages(data, options)
	if err != nil {
		return nil, info, err
	}
	pages := make([][]byte, 0, len(surfaces))
	for index, surface := range surfaces {
		var output bytes.Buffer
		if err := surface.EncodePNG(&output); err != nil {
			return nil, info, fmt.Errorf("render: encode PNG page %d: %w", index+1, err)
		}
		pages = append(pages, output.Bytes())
	}
	return pages, info, nil
}

// RenderJPEGPages renders every page in a PS document and returns one encoded
// JPEG byte slice per page. A nil background selects opaque white for
// transparent source pixels.
func RenderJPEGPages(data []byte, quality int, background color.Color, options Options) ([][]byte, document.Info, error) {
	// Reject invalid encoder settings before parsing or executing potentially
	// expensive PostScript input.
	if quality < 1 || quality > 100 {
		return nil, document.Info{}, raster.ErrInvalidJPEGQuality
	}
	if background == nil {
		background = color.White
	}
	surfaces, info, err := RenderPages(data, options)
	if err != nil {
		return nil, info, err
	}
	pages := make([][]byte, 0, len(surfaces))
	for index, surface := range surfaces {
		var output bytes.Buffer
		if err := surface.EncodeJPEG(&output, quality, background); err != nil {
			return nil, info, fmt.Errorf("render: encode JPEG page %d: %w", index+1, err)
		}
		pages = append(pages, output.Bytes())
	}
	return pages, info, nil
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
