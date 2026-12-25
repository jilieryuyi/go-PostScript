// Package render connects PS/EPS document loading, VM execution, graphics,
// and raster encoding into a minimal end-to-end rendering pipeline.
package render

import (
	"bytes"
	"errors"
	"fmt"
	"image/color"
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
// independently to preserve the page aspect ratio.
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
	size, err := info.RasterDimensions(options.DPI, options.Width, options.Height)
	if err != nil {
		return nil, info, nil, err
	}

	var surface *raster.Surface
	if options.MaxPixels > 0 {
		surface, err = raster.NewSurfaceWithLimit(size.Width, size.Height, options.MaxPixels)
	} else {
		surface, err = raster.NewSurface(size.Width, size.Height)
	}
	if err != nil {
		return nil, info, nil, fmt.Errorf("render: allocate raster surface: %w", err)
	}

	state, err := graphics.NewState(surface)
	if err != nil {
		return nil, info, nil, err
	}
	scaleX := float64(size.Width) / bounds.Width()
	scaleY := float64(size.Height) / bounds.Height()
	matrix := graphics.Matrix{
		A:  scaleX,
		D:  -scaleY,
		TX: -bounds.LLX * scaleX,
		TY: bounds.URY * scaleY,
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
// raster snapshot for each showpage-delivered page. A final undelivered page
// is included when it contains visible pixels; if the program never calls
// showpage, its final surface is returned as the sole page.
func RenderPages(data []byte, options Options) ([]*raster.Surface, document.Info, error) {
	var pages []*raster.Surface
	surface, info, _, err := renderWithPageDelivery(data, options, func(state *graphics.State) error {
		if state == nil || state.Surface() == nil || state.Surface().RGBA() == nil {
			return fmt.Errorf("render: showpage has no raster surface")
		}
		current := state.Surface()
		snapshot, err := cloneSurface(current, options)
		if err != nil {
			return err
		}
		pages = append(pages, snapshot)
		current.Fill(color.Transparent)
		return nil
	})
	if err != nil {
		return nil, info, err
	}
	if len(pages) == 0 || hasVisiblePixels(surface) {
		snapshot, snapshotErr := cloneSurface(surface, options)
		if snapshotErr != nil {
			return nil, info, snapshotErr
		}
		pages = append(pages, snapshot)
	}
	info.Pages = len(pages)
	return pages, info, nil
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

// completeWriteWriter enforces io.Writer's full-write contract for image
// encoders that otherwise accept a short write when the writer returns nil.
type completeWriteWriter struct {
	io.Writer
}

func (writer completeWriteWriter) Write(data []byte) (int, error) {
	n, err := writer.Writer.Write(data)
	if err == nil && n != len(data) {
		return n, io.ErrShortWrite
	}
	return n, err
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
	if err := surface.EncodePNG(completeWriteWriter{Writer: writer}); err != nil {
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
	if err := surface.EncodeJPEG(completeWriteWriter{Writer: writer}, quality, background); err != nil {
		return info, fmt.Errorf("render: encode JPEG: %w", err)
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
