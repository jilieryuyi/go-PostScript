package graphics

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"reflect"
	"testing"

	"github.com/jilieryuyi/go-PostScript/raster"
)

func TestSetDeviceNColorPreservesNoneTintInputs(t *testing.T) {
	surface, err := raster.NewSurface(2, 2)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }

	colorants := []string{"None", "None", "Cyan"}
	tints := []float64{0.2, 0.4, 0.6}
	called := false
	transform := func(got []float64) ([]float64, error) {
		called = true
		if len(got) != 3 || got[0] != 0.2 || got[1] != 0.4 || got[2] != 0.6 {
			t.Fatalf("tint inputs = %v; want all three declared positions", got)
		}
		got[0] = 1
		return []float64{0.1, 0.5, 0.9}, nil
	}
	if err := state.SetDeviceNColor(colorants, tints, DeviceNAlternateRGB, transform); err != nil {
		t.Fatalf("SetDeviceNColor: %v", err)
	}
	if !called { t.Fatal("tint transform was not called") }
	if tints[0] != 0.2 { t.Fatalf("caller tint slice was modified: %v", tints) }

	if err := state.MoveTo(0, 0); err != nil { t.Fatal(err) }
	if err := state.LineTo(2, 0); err != nil { t.Fatal(err) }
	if err := state.LineTo(2, 2); err != nil { t.Fatal(err) }
	if err := state.LineTo(0, 2); err != nil { t.Fatal(err) }
	if err := state.ClosePath(); err != nil { t.Fatal(err) }
	if err := state.Fill(); err != nil { t.Fatal(err) }
	if got := surface.RGBA().RGBAAt(0, 0); got != (color.RGBA{R:26, G:128, B:230, A:255}) {
		t.Fatalf("DeviceN alternate paint = %+v; want quantized RGB result", got)
	}
}

func TestSetDeviceNColorValidatesBeforeChangingPaint(t *testing.T) {
	surface, err := raster.NewSurface(2, 2)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := state.SetRGB(1, 0, 0); err != nil { t.Fatal(err) }

	tests := []struct {
		name string
		colorants []string
		tints []float64
		alternate DeviceNAlternateSpace
		transform DeviceNTintTransform
		want error
	}{
		{name: "mismatched tint arity", colorants: []string{"None", "Cyan"}, tints: []float64{0.5}, alternate: DeviceNAlternateRGB, transform: func([]float64) ([]float64, error) { return []float64{0, 1, 0}, nil }, want: ErrInvalidDeviceNColorants},
		{name: "duplicate ordinary colorant", colorants: []string{"Cyan", "Cyan"}, tints: []float64{0.2, 0.3}, alternate: DeviceNAlternateRGB, transform: func([]float64) ([]float64, error) { return []float64{0, 1, 0}, nil }, want: ErrInvalidDeviceNColorants},
		{name: "All colorant", colorants: []string{"All"}, tints: []float64{0.2}, alternate: DeviceNAlternateGray, transform: func([]float64) ([]float64, error) { return []float64{0}, nil }, want: ErrInvalidDeviceNColorants},
		{name: "out of range tint", colorants: []string{"Cyan"}, tints: []float64{1.1}, alternate: DeviceNAlternateGray, transform: func([]float64) ([]float64, error) { return []float64{0}, nil }, want: ErrInvalidDeviceNTintValues},
		{name: "wrong alternate output arity", colorants: []string{"Cyan"}, tints: []float64{0.2}, alternate: DeviceNAlternateRGB, transform: func([]float64) ([]float64, error) { return []float64{0.5}, nil }, want: ErrInvalidDeviceNTintTransform},
		{name: "non-finite alternate output", colorants: []string{"Cyan"}, tints: []float64{0.2}, alternate: DeviceNAlternateGray, transform: func([]float64) ([]float64, error) { return []float64{math.NaN()}, nil }, want: ErrInvalidDeviceNTintTransform},
		{name: "missing transform", colorants: []string{"Cyan"}, tints: []float64{0.2}, alternate: DeviceNAlternateGray, want: ErrInvalidDeviceNTintTransform},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := state.SetDeviceNColor(test.colorants, test.tints, test.alternate, test.transform)
			if !errors.Is(err, test.want) { t.Fatalf("error = %v; want %v", err, test.want) }
		})
	}

	if err := state.MoveTo(0, 0); err != nil { t.Fatal(err) }
	if err := state.LineTo(2, 0); err != nil { t.Fatal(err) }
	if err := state.LineTo(2, 2); err != nil { t.Fatal(err) }
	if err := state.LineTo(0, 2); err != nil { t.Fatal(err) }
	if err := state.ClosePath(); err != nil { t.Fatal(err) }
	if err := state.Fill(); err != nil { t.Fatal(err) }
	if got := surface.RGBA().RGBAAt(0, 0); got != (color.RGBA{R:255, A:255}) {
		t.Fatalf("failed DeviceN conversion mutated paint: %+v", got)
	}
}


func TestSetSeparationColorAppliesAlternateAndPreservesTint(t *testing.T) {
	surface, err := raster.NewSurface(2, 2)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }

	tint := 0.35
	called := false
	transform := func(got float64) ([]float64, error) {
		called = true
		if got != tint { t.Fatalf("Separation tint = %v; want %v", got, tint) }
		return []float64{got, 0.5, 1 - got}, nil
	}
	if err := state.SetSeparationColor("BrandOrange", tint, DeviceNAlternateRGB, transform); err != nil {
		t.Fatalf("SetSeparationColor: %v", err)
	}
	if !called { t.Fatal("Separation tint transform was not called") }
	if err := state.MoveTo(0, 0); err != nil { t.Fatal(err) }
	if err := state.LineTo(2, 0); err != nil { t.Fatal(err) }
	if err := state.LineTo(2, 2); err != nil { t.Fatal(err) }
	if err := state.LineTo(0, 2); err != nil { t.Fatal(err) }
	if err := state.ClosePath(); err != nil { t.Fatal(err) }
	if err := state.Fill(); err != nil { t.Fatal(err) }
	want := color.RGBA{R:89, G:128, B:166, A:255}
	if got := surface.RGBA().RGBAAt(0, 0); got != want {
		t.Fatalf("Separation alternate paint = %+v; want %+v", got, want)
	}
}

func TestSetSeparationColorValidatesAndPreservesPaint(t *testing.T) {
	surface, err := raster.NewSurface(1, 1)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := state.SetRGB(1, 0, 0); err != nil { t.Fatal(err) }

	tests := []struct {
		name string
		colorant string
		tint float64
		alternate DeviceNAlternateSpace
		transform SeparationTintTransform
		want error
	}{
		{name: "empty colorant", colorant: "", tint: 0.5, alternate: DeviceNAlternateGray, transform: func(float64) ([]float64, error) { return []float64{0.5}, nil }, want: ErrInvalidSeparationColorant},
		{name: "All colorant", colorant: "All", tint: 0.5, alternate: DeviceNAlternateGray, transform: func(float64) ([]float64, error) { return []float64{0.5}, nil }, want: ErrInvalidSeparationColorant},
		{name: "out of range tint", colorant: "Spot", tint: 1.1, alternate: DeviceNAlternateGray, transform: func(float64) ([]float64, error) { return []float64{0.5}, nil }, want: ErrInvalidDeviceNTintValues},
		{name: "wrong alternate arity", colorant: "Spot", tint: 0.5, alternate: DeviceNAlternateRGB, transform: func(float64) ([]float64, error) { return []float64{0.5}, nil }, want: ErrInvalidDeviceNTintTransform},
		{name: "missing transform", colorant: "Spot", tint: 0.5, alternate: DeviceNAlternateGray, want: ErrInvalidDeviceNTintTransform},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := state.SetSeparationColor(test.colorant, test.tint, test.alternate, test.transform)
			if !errors.Is(err, test.want) { t.Fatalf("error = %v; want %v", err, test.want) }
		})
	}
	if err := state.MoveTo(0, 0); err != nil { t.Fatal(err) }
	if err := state.LineTo(1, 0); err != nil { t.Fatal(err) }
	if err := state.LineTo(1, 1); err != nil { t.Fatal(err) }
	if err := state.LineTo(0, 1); err != nil { t.Fatal(err) }
	if err := state.ClosePath(); err != nil { t.Fatal(err) }
	if err := state.Fill(); err != nil { t.Fatal(err) }
	if got := surface.RGBA().RGBAAt(0, 0); got != (color.RGBA{R:255, A:255}) {
		t.Fatalf("failed Separation conversion mutated paint: %+v", got)
	}
}

func TestSetSeparationColorNoneHasNoEffect(t *testing.T) {
	surface, err := raster.NewSurface(2, 2)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := state.SetRGB(0.2, 0.4, 0.6); err != nil { t.Fatal(err) }
	before := state.FillColor()
	called := false
	if err := state.SetSeparationColor("None", 0.625, DeviceNAlternateGray, func(float64) ([]float64, error) {
		called = true
		return []float64{0}, nil
	}); err != nil { t.Fatalf("None colorant: %v", err) }
	if called { t.Fatal("None colorant unexpectedly invoked its tint transform") }
	if got := state.FillColor(); got != before { t.Fatalf("None colorant changed fill color to %+v; want %+v", got, before) }
	if err := state.DrawImage(1, 1, 8, Identity(), []byte{0xff}); err != nil { t.Fatalf("suppressed image: %v", err) }
	if err := state.DrawImageMask(1, 1, true, Identity(), []byte{0x80}); err != nil { t.Fatalf("suppressed image mask: %v", err) }
	if len(state.ImageOperations()) != 0 { t.Fatalf("None colorant recorded %d image operations; want 0", len(state.ImageOperations())) }
	if err := state.RectFill(0, 0, 2, 2); err != nil { t.Fatal(err) }
	if got := surface.RGBA().RGBAAt(0, 0); got != (color.RGBA{}) { t.Fatalf("None colorant painted pixel %+v; want transparent untouched pixel", got) }
}

func TestSeparationColorSpaceSetColorAndGraphicsStateRestore(t *testing.T) {
	surface, err := raster.NewSurface(2, 2)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := state.SetRGB(1, 0, 0); err != nil { t.Fatal(err) }

	calls := 0
	transform := func(tint float64) ([]float64, error) {
		calls++
		return []float64{tint, 0, 1 - tint}, nil
	}
	if err := state.SetSeparationColorSpace("BrandBlue", DeviceNAlternateRGB, transform); err != nil {
		t.Fatalf("SetSeparationColorSpace: %v", err)
	}
	descriptor, ok := state.CurrentSeparationColorSpace()
	if !ok || descriptor.Colorant != "BrandBlue" || descriptor.Alternate != DeviceNAlternateRGB || descriptor.TintTransform == nil {
		t.Fatalf("selected Separation descriptor = %+v, %v", descriptor, ok)
	}
	if err := state.Save(); err != nil { t.Fatal(err) }
	if err := state.SetDeviceColorSpace(DeviceRGBColorSpace); err != nil { t.Fatal(err) }
	if _, ok := state.CurrentSeparationColorSpace(); ok {
		t.Fatal("selecting a device color space did not clear Separation descriptor")
	}
	if err := state.Restore(); err != nil { t.Fatal(err) }
	if _, ok := state.CurrentSeparationColorSpace(); !ok {
		t.Fatal("grestore did not restore Separation descriptor")
	}
	if err := state.SetColor([]float64{0.25}); err != nil {
		t.Fatalf("SetColor through restored Separation descriptor: %v", err)
	}
	if calls != 1 { t.Fatalf("tint transform calls = %d; want 1", calls) }
	if err := state.RectFill(0, 0, 1, 1); err != nil { t.Fatalf("paint restored Separation color: %v", err) }
	if got, want := surface.RGBA().RGBAAt(0, 0), (color.RGBA{R:64, B:191, A:255}); got != want {
		t.Fatalf("Separation setcolor paint = %+v; want %+v", got, want)
	}
}

func TestSeparationColorSpaceSelectionValidationIsAtomic(t *testing.T) {
	surface, err := raster.NewSurface(1, 1)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	transform := func(float64) ([]float64, error) { return []float64{0.5}, nil }
	if err := state.SetSeparationColorSpace("Existing", DeviceNAlternateGray, transform); err != nil { t.Fatal(err) }
	tests := []struct {
		name string
		colorant string
		alternate DeviceNAlternateSpace
		transform SeparationTintTransform
		want error
	}{
		{name: "empty colorant", colorant: "", alternate: DeviceNAlternateGray, transform: transform, want: ErrInvalidSeparationColorant},
		{name: "All colorant", colorant: "All", alternate: DeviceNAlternateGray, transform: transform, want: ErrInvalidSeparationColorant},
		{name: "unsupported alternate", colorant: "Other", alternate: 255, transform: transform, want: ErrInvalidDeviceNAlternate},
		{name: "missing transform", colorant: "Other", alternate: DeviceNAlternateGray, want: ErrInvalidDeviceNTintTransform},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := state.SetSeparationColorSpace(test.colorant, test.alternate, test.transform); !errors.Is(err, test.want) {
				t.Fatalf("selection error = %v; want %v", err, test.want)
			}
			current, ok := state.CurrentSeparationColorSpace()
			if !ok || current.Colorant != "Existing" {
				t.Fatalf("failed selection replaced existing descriptor: %+v, %v", current, ok)
			}
		})
	}
	if err := state.SetColor([]float64{0.75}); err != nil { t.Fatal(err) }
	if err := state.RectFill(0, 0, 1, 1); err != nil { t.Fatalf("paint existing Separation color: %v", err) }
	if got, want := surface.RGBA().RGBAAt(0, 0), (color.RGBA{R:128, G:128, B:128, A:255}); got != want {
		t.Fatalf("existing Separation descriptor paint = %+v; want %+v", got, want)
	}
}


func TestSetDeviceNColorSpacePreservesNoneTintPositions(t *testing.T) {
	surface, err := raster.NewSurface(1, 1)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }

	var calls int
	transform := func(tints []float64) ([]float64, error) {
		calls++
		if len(tints) != 3 {
			t.Fatalf("TintTransform inputs = %v; want three ordered positions", tints)
		}
		return []float64{tints[0], tints[1], tints[2]}, nil
	}
	if err := state.SetDeviceNColorSpace([]string{"None", "None", "Cyan"}, DeviceNAlternateRGB, transform); err != nil {
		t.Fatalf("select DeviceN with repeated None colorants: %v", err)
	}
	if calls != 1 { t.Fatalf("initial TintTransform calls = %d; want 1", calls) }
	if err := state.SetColor([]float64{0.2, 0.4, 0.6}); err != nil {
		t.Fatalf("set mixed DeviceN color: %v", err)
	}
	if calls != 2 { t.Fatalf("TintTransform calls = %d; want 2", calls) }
	if err := state.RectFill(0, 0, 1, 1); err != nil { t.Fatal(err) }
	if got, want := surface.RGBA().RGBAAt(0, 0), (color.RGBA{R: 51, G: 102, B: 153, A: 255}); got != want {
		t.Fatalf("mixed None DeviceN pixel = %+v; want %+v", got, want)
	}
}

func TestSetDeviceNColorSpaceAllNoneSuppressesPaintAndTintTransform(t *testing.T) {
	surface, err := raster.NewSurface(2, 2)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := state.SetRGB(1, 0, 0); err != nil { t.Fatal(err) }
	before := state.FillColor()
	called := false
	transform := func([]float64) ([]float64, error) {
		called = true
		return []float64{0, 1, 0}, nil
	}
	if err := state.SetDeviceNColorSpace([]string{"None", "None"}, DeviceNAlternateRGB, transform); err != nil {
		t.Fatalf("select all-None DeviceN color space: %v", err)
	}
	if called { t.Fatal("all-None DeviceN invoked its TintTransform during selection") }
	if err := state.SetColor([]float64{0.25, 0.75}); err != nil { t.Fatalf("set all-None DeviceN color: %v", err) }
	if called { t.Fatal("all-None DeviceN invoked its TintTransform during setcolor") }
	if err := state.RectFill(0, 0, 2, 2); err != nil { t.Fatal(err) }
	if err := state.DrawImage(1, 1, 8, Identity(), []byte{0xff}); err != nil { t.Fatal(err) }
	if err := state.DrawImageMask(1, 1, true, Identity(), []byte{0x80}); err != nil { t.Fatal(err) }
	if got := state.FillColor(); got != before { t.Fatalf("all-None DeviceN changed paint color: %+v; want %+v", got, before) }
	if got := surface.RGBA().RGBAAt(0, 0); got != (color.RGBA{}) { t.Fatalf("all-None DeviceN painted pixel %+v", got) }
	if got := len(state.ImageOperations()); got != 0 { t.Fatalf("all-None DeviceN recorded %d image operations; want 0", got) }
}


func TestDrawPartialDeviceNImageUsesCapturedColorSpace(t *testing.T) {
	surface, err := raster.NewSurface(1, 1)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }

	// The data-source procedure may alter the live graphics-state color
	// space after image has captured its own DeviceN descriptor.
	if err := state.SetDeviceNColorSpace([]string{"None"}, DeviceNAlternateRGB, func([]float64) ([]float64, error) {
		return []float64{1, 0, 0}, nil
	}); err != nil {
		t.Fatal(err)
	}
	captured := DeviceNColorSpace{
		Colorants: []string{"Orange", "Blue"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			if len(tints) != 2 { t.Fatalf("captured DeviceN tints = %v; want two components", tints) }
			return []float64{0, tints[0], 0}, nil
		},
	}
	if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
		1, 1, 8, Identity(), []byte{0xff, 0x00}, 2, nil, false, &captured,
	); err != nil {
		t.Fatalf("draw partial image with captured DeviceN color space: %v", err)
	}
	if got, want := surface.RGBA().RGBAAt(0, 0), (color.RGBA{G: 255, A: 255}); got != want {
		t.Fatalf("partial DeviceN pixel = %+v; want %+v", got, want)
	}
	if got := len(state.ImageOperations()); got != 1 {
		t.Fatalf("partial DeviceN image operations = %d; want 1", got)
	}
}


func TestDrawPartialDeviceNImageDecodes12BitCompleteRows(t *testing.T) {
	surface, err := raster.NewSurface(2, 2)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	descriptor := DeviceNColorSpace{
		Colorants: []string{"Orange", "Blue"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			if len(tints) != 2 { t.Fatalf("DeviceN tint components = %v; want two", tints) }
			return []float64{0, tints[1], 0}, nil
		},
	}
	data := []byte{0x00, 0x0f, 0xff, 0x80, 0x00, 0x00, 0xff, 0xff, 0xff}
	decode := []float64{0, 1, 0, 0.5}
	if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
		2, 2, 12, Identity(), data, 2, decode, false, &descriptor,
	); err != nil {
		t.Fatalf("draw partial 12-bit DeviceN image: %v", err)
	}
	want := map[color.RGBA]int{
		{G: 128, A: 255}: 1,
		{A: 255}: 1,
		{}: 2,
	}
	got := make(map[color.RGBA]int)
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got[surface.RGBA().RGBAAt(x, y)]++
		}
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("partial 12-bit DeviceN pixels = %v; want %v", got, want)
	}
	operations := state.ImageOperations()
	if len(operations) != 1 || operations[0].Pixels == nil {
		t.Fatalf("partial 12-bit DeviceN image operations = %+v; want one pixel snapshot", operations)
	}
	if got := operations[0].Pixels.RGBAAt(0, 0); got != (color.RGBA{G: 128, A: 255}) {
		t.Fatalf("partial 12-bit DeviceN image snapshot pixel = %+v; want opaque green", got)
	}
}

// Increment 5750 verifies partial ImageType 1 input rejects bytes beyond the
// declared image extent without invoking TintTransform or mutating the target.
func TestDrawPartialDeviceNImageRejectsExcessDataAtomically(t *testing.T) {
	surface, err := raster.NewSurface(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	original := color.RGBA{R: 29, G: 47, B: 83, A: 255}
	surface.RGBA().SetRGBA(0, 0, original)
	calls := 0
	descriptor := &DeviceNColorSpace{
		Colorants: []string{"Spot"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func([]float64) ([]float64, error) {
			calls++
			return []float64{1, 0, 0}, nil
		},
	}

	err = state.DrawImageDataPartialWithDecodeAndInterpolation(
		1, 1, 8, Identity(), []byte{0x80, 0x00}, 1, nil, false, descriptor,
	)
	if !errors.Is(err, ErrInvalidImageData) {
		t.Fatalf("partial DeviceN excess-data error = %v; want %v", err, ErrInvalidImageData)
	}
	if calls != 0 {
		t.Fatalf("TintTransform calls = %d; want 0 for excess data", calls)
	}
	if got := surface.RGBA().RGBAAt(0, 0); got != original {
		t.Errorf("destination pixel = %+v; want unchanged %+v", got, original)
	}
	if got := len(state.ImageOperations()); got != 0 {
		t.Errorf("image operations = %d; want none for excess data", got)
	}
}

// Increment 5751 ensures a partial 12-bit DeviceN source paints only rows
// whose independently byte-aligned packed samples are complete.
func TestDrawPartialDeviceNImage12BitTruncatedFinalRow(t *testing.T) {
	surface, err := raster.NewSurface(1, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	untouched := color.RGBA{R: 17, G: 31, B: 53, A: 255}
	surface.RGBA().SetRGBA(0, 1, untouched)
	calls := 0
	descriptor := &DeviceNColorSpace{
		Colorants: []string{"Orange", "Blue"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			calls++
			return []float64{tints[0], tints[1], 0}, nil
		},
	}

	// Each one-pixel, two-component 12-bit row occupies three bytes.
	// The fourth byte is an incomplete second row and must be ignored.
	err = state.DrawImageDataPartialWithDecodeAndInterpolation(
		1, 2, 12, Identity(), []byte{0xff, 0xf0, 0x00, 0x80}, 2, nil, false, descriptor,
	)
	if err != nil {
		t.Fatalf("partial 12-bit DeviceN draw error = %v", err)
	}
	if calls != 1 {
		t.Fatalf("TintTransform calls = %d; want 1 for the single complete row", calls)
	}
	if got := surface.RGBA().RGBAAt(0, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Errorf("complete-row pixel = %+v; want opaque red", got)
	}
	if got := surface.RGBA().RGBAAt(0, 1); got != untouched {
		t.Errorf("truncated-row pixel = %+v; want unchanged %+v", got, untouched)
	}
	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want one partial operation", len(operations))
	}
	if got, want := operations[0].Pixels.Bounds(), image.Rect(0, 0, 1, 2); got != want {
		t.Errorf("image operation pixel bounds = %v; want full declared bounds %v", got, want)
	}
	if got := operations[0].Pixels.RGBAAt(0, 1); got != (color.RGBA{}) {
		t.Errorf("incomplete snapshot row = %+v; want fully transparent storage", got)
	}
}

func TestDrawPartialDeviceNImageRejectsMalformedDecodeAtomically(t *testing.T) {
	tests := []struct {
		name   string
		decode []float64
	}{
		{name: "wrong component count", decode: []float64{0, 1}},
		{name: "NaN endpoint", decode: []float64{0, 1, math.NaN(), 1}},
		{name: "positive infinity endpoint", decode: []float64{0, 1, 0, math.Inf(1)}},
		{name: "negative infinity endpoint", decode: []float64{0, 1, math.Inf(-1), 1}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 2)
			if err != nil {
				t.Fatal(err)
			}
			state, err := NewState(surface)
			if err != nil {
				t.Fatal(err)
			}

			transformCalls := 0
			descriptor := DeviceNColorSpace{
				Colorants: []string{"Orange", "Blue"},
				Alternate: DeviceNAlternateRGB,
				TintTransform: func(tints []float64) ([]float64, error) {
					transformCalls++
					return []float64{tints[0], tints[1], 0}, nil
				},
			}
			// One complete two-component row plus a truncated second row
			// exercises the partial-data path without weakening Decode checks.
			err = state.DrawImageDataPartialWithDecodeAndInterpolation(
				1, 2, 8, Identity(), []byte{0xff, 0x00, 0xff}, 2, test.decode, false, &descriptor,
			)
			if !errors.Is(err, ErrInvalidImageDecode) {
				t.Fatalf("partial DeviceN Decode %v error = %v; want ErrInvalidImageDecode", test.decode, err)
			}
			if transformCalls != 0 {
				t.Fatalf("TintTransform calls = %d; want 0 for invalid Decode", transformCalls)
			}
			if got := len(state.ImageOperations()); got != 0 {
				t.Fatalf("invalid Decode recorded %d partial image operations; want none", got)
			}
			if got := surface.RGBA().RGBAAt(0, 0); got != (color.RGBA{}) {
				t.Fatalf("invalid Decode painted pixel %+v; want transparent", got)
			}
		})
	}
}

func TestDrawPartialDeviceNImageRejectsInvalidDescriptorBeforeEOF(t *testing.T) {
	tests := []struct {
		name       string
		colorants  []string
		alternate  DeviceNAlternateSpace
		transform  DeviceNTintTransform
		wantErr    error
	}{
		{name: "empty colorants", colorants: nil, alternate: DeviceNAlternateRGB, transform: func([]float64) ([]float64, error) { return []float64{0, 0, 0}, nil }, wantErr: ErrInvalidDeviceNColorants},
		{name: "duplicate colorant", colorants: []string{"Orange", "Orange"}, alternate: DeviceNAlternateRGB, transform: func([]float64) ([]float64, error) { return []float64{0, 0, 0}, nil }, wantErr: ErrInvalidDeviceNColorants},
		{name: "All colorant", colorants: []string{"All"}, alternate: DeviceNAlternateRGB, transform: func([]float64) ([]float64, error) { return []float64{0, 0, 0}, nil }, wantErr: ErrInvalidDeviceNColorants},
		{name: "invalid alternate", colorants: []string{"Orange"}, alternate: DeviceNAlternateSpace(255), transform: func([]float64) ([]float64, error) { return []float64{0, 0, 0}, nil }, wantErr: ErrInvalidDeviceNAlternate},
		{name: "missing transform", colorants: []string{"Orange"}, alternate: DeviceNAlternateRGB, transform: nil, wantErr: ErrInvalidDeviceNTintTransform},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 1)
			if err != nil {
				t.Fatal(err)
			}
			state, err := NewState(surface)
			if err != nil {
				t.Fatal(err)
			}
			calls := 0
			transform := test.transform
			if transform != nil {
				original := transform
				transform = func(tints []float64) ([]float64, error) {
					calls++
					return original(tints)
				}
			}
			descriptor := DeviceNColorSpace{
				Colorants: test.colorants,
				Alternate: test.alternate,
				TintTransform: transform,
			}
			err = state.DrawImageDataPartialWithDecodeAndInterpolation(
				1, 1, 8, Identity(), nil, len(test.colorants), nil, false, &descriptor,
			)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("partial DeviceN descriptor error = %v; want %v", err, test.wantErr)
			}
			if calls != 0 {
				t.Fatalf("TintTransform calls = %d; want 0 before any complete row", calls)
			}
			if got := len(state.ImageOperations()); got != 0 {
				t.Fatalf("invalid descriptor recorded %d image operations; want none", got)
			}
			if got := surface.RGBA().RGBAAt(0, 0); got != (color.RGBA{}) {
				t.Fatalf("invalid descriptor painted pixel %+v; want transparent", got)
			}
		})
	}
}

func TestSetDeviceNColorSpaceRejectsInvalidDescriptorAtomically(t *testing.T) {
	tests := []struct {
		name      string
		colorants []string
		alternate DeviceNAlternateSpace
		transform DeviceNTintTransform
		wantErr   error
	}{
		{name: "empty colorants", alternate: DeviceNAlternateRGB, transform: func([]float64) ([]float64, error) { return []float64{0, 0, 0}, nil }, wantErr: ErrInvalidDeviceNColorants},
		{name: "duplicate colorants", colorants: []string{"Orange", "Orange"}, alternate: DeviceNAlternateRGB, transform: func([]float64) ([]float64, error) { return []float64{0, 0, 0}, nil }, wantErr: ErrInvalidDeviceNColorants},
		{name: "All colorant", colorants: []string{"All"}, alternate: DeviceNAlternateRGB, transform: func([]float64) ([]float64, error) { return []float64{0, 0, 0}, nil }, wantErr: ErrInvalidDeviceNColorants},
		{name: "invalid alternate", colorants: []string{"Orange"}, alternate: DeviceNAlternateSpace(255), transform: func([]float64) ([]float64, error) { return []float64{0, 0, 0}, nil }, wantErr: ErrInvalidDeviceNAlternate},
		{name: "missing transform", colorants: []string{"Orange"}, alternate: DeviceNAlternateRGB, wantErr: ErrInvalidDeviceNTintTransform},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 1)
			if err != nil { t.Fatal(err) }
			state, err := NewState(surface)
			if err != nil { t.Fatal(err) }
			if err := state.SetRGB(0.2, 0.4, 0.6); err != nil { t.Fatal(err) }
			before := state.FillColor()
			calls := 0
			transform := test.transform
			if transform != nil {
				original := transform
				transform = func(tints []float64) ([]float64, error) {
					calls++
					return original(tints)
				}
			}
			err = state.SetDeviceNColorSpace(test.colorants, test.alternate, transform)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("SetDeviceNColorSpace error = %v; want %v", err, test.wantErr)
			}
			if calls != 0 { t.Fatalf("TintTransform calls = %d; want 0", calls) }
			if got := state.FillColor(); got != before {
				t.Fatalf("invalid descriptor changed fill color to %+v; want %+v", got, before)
			}
			if _, ok := state.CurrentDeviceNColorSpace(); ok {
				t.Fatal("invalid descriptor selected a DeviceN color space")
			}
		})
	}
}

func TestDeviceNImageEntryPointsSnapshotDescriptorBeforeTintTransform(t *testing.T) {
	for _, partial := range []bool{false, true} {
		name := "complete"
		if partial { name = "partial" }
		t.Run(name, func(t *testing.T) {
			surface, err := raster.NewSurface(2, 1)
			if err != nil { t.Fatal(err) }
			state, err := NewState(surface)
			if err != nil { t.Fatal(err) }

			descriptor := DeviceNColorSpace{
				Colorants: []string{"Orange", "Blue"},
				Alternate: DeviceNAlternateRGB,
			}
			calls := 0
			descriptor.TintTransform = func(tints []float64) ([]float64, error) {
				calls++
				if calls == 1 {
					// Replacing the caller-owned callback must not change the
					// transform already captured for this image operation.
					descriptor.TintTransform = func([]float64) ([]float64, error) {
						return []float64{0, 0, 1}, nil
					}
				}
				return []float64{tints[0], tints[1], 0}, nil
			}
			data := []byte{0xff, 0x00, 0x00, 0xff}
			if partial {
				err = state.DrawImageDataPartialWithDecodeAndInterpolation(
					2, 1, 8, Identity(), data, 2, nil, false, &descriptor,
				)
			} else {
				err = state.DrawDeviceNImageBitsWithDecodeAndInterpolation(
					2, 1, 8, Identity(), data, nil, false, descriptor,
				)
			}
			if err != nil {
				t.Fatalf("draw image with caller-mutated DeviceN descriptor: %v", err)
			}
			if calls != 2 { t.Fatalf("TintTransform calls = %d; want 2", calls) }
			want := []color.RGBA{{R: 255, A: 255}, {G: 255, A: 255}}
			for x := range want {
				if got := surface.RGBA().RGBAAt(x, 0); got != want[x] {
					t.Fatalf("pixel %d = %+v; want %+v", x, got, want[x])
				}
			}
		})
	}
}

func TestSetDeviceNColorSpaceSnapshotsInputsBeforeTintTransform(t *testing.T) {
	surface, err := raster.NewSurface(1, 1)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }

	colorants := []string{"Orange", "Blue"}
	program := []SeparationTintInstruction{{IsNumber: true, Number: 0.5}}
	calls := 0
	transform := func(tints []float64) ([]float64, error) {
		calls++
		if calls == 1 {
			// The callback closes over both caller-owned slices. Neither
			// mutation may leak into the descriptor retained by the state.
			colorants[1] = "Orange"
			program[0].Number = 9
		}
		return []float64{tints[0], tints[1], 0}, nil
	}
	if err := state.SetDeviceNColorSpaceProgram(
		colorants, DeviceNAlternateRGB, transform, program, true,
	); err != nil {
		t.Fatalf("select DeviceN color space with mutating TintTransform: %v", err)
	}
	if calls != 1 { t.Fatalf("initial TintTransform calls = %d; want 1", calls) }

	descriptor, ok := state.CurrentDeviceNColorSpace()
	if !ok { t.Fatal("DeviceN color space was not retained") }
	if got, want := descriptor.Colorants, []string{"Orange", "Blue"}; !reflect.DeepEqual(got, want) {
		t.Fatalf("retained DeviceN colorants = %v; want %v", got, want)
	}
	if len(descriptor.TintProgram) != 1 || descriptor.TintProgram[0].Number != 0.5 {
		t.Fatalf("retained TintProgram = %+v; want original numeric instruction 0.5", descriptor.TintProgram)
	}
	if !descriptor.TintProgramAvailable {
		t.Fatal("retained TintProgramAvailable = false; want true")
	}
}

func TestDeviceNColorSpaceSaveRestoreAndAccessorAreDefensive(t *testing.T) {
	surface, err := raster.NewSurface(1, 1)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }

	originalTransform := func(tints []float64) ([]float64, error) {
		return []float64{tints[0], tints[1], 0}, nil
	}
	originalProgram := []SeparationTintInstruction{
		{IsNumber: true, Number: 0.25},
		{IsNumber: false, Operator: "mul"},
	}
	if err := state.SetDeviceNColorSpaceProgram(
		[]string{"Orange", "Blue"}, DeviceNAlternateRGB,
		originalTransform, originalProgram, true,
	); err != nil { t.Fatal(err) }

	if err := state.Save(); err != nil { t.Fatal(err) }
	replacementTransform := func([]float64) ([]float64, error) {
		return []float64{0, 0, 1}, nil
	}
	if err := state.SetDeviceNColorSpaceProgram(
		[]string{"Cyan"}, DeviceNAlternateRGB,
		replacementTransform, []SeparationTintInstruction{{IsNumber: true, Number: 0.75}}, true,
	); err != nil { t.Fatal(err) }
	if err := state.Restore(); err != nil { t.Fatal(err) }

	got, ok := state.CurrentDeviceNColorSpace()
	if !ok { t.Fatal("Restore did not reinstate DeviceN color space") }
	if want := []string{"Orange", "Blue"}; !reflect.DeepEqual(got.Colorants, want) {
		t.Fatalf("restored colorants = %v; want %v", got.Colorants, want)
	}
	if got.TintTransform == nil || !got.TintProgramAvailable ||
		len(got.TintProgram) != 2 || got.TintProgram[0].Number != 0.25 ||
		got.TintProgram[1].Operator != "mul" {
		t.Fatalf("restored DeviceN descriptor = %+v", got)
	}

	// The accessor must return independent backing arrays. Mutating either
	// returned slice must not corrupt the active descriptor.
	got.Colorants[0] = "Corrupted"
	got.TintProgram[0].Number = 99
	again, ok := state.CurrentDeviceNColorSpace()
	if !ok { t.Fatal("DeviceN color space disappeared after accessor mutation") }
	if want := []string{"Orange", "Blue"}; !reflect.DeepEqual(again.Colorants, want) {
		t.Fatalf("accessor mutation changed internal colorants: %v; want %v", again.Colorants, want)
	}
	if again.TintProgram[0].Number != 0.25 {
		t.Fatalf("accessor mutation changed internal TintProgram: %+v", again.TintProgram)
	}
	if err := state.SetColor([]float64{1, 0}); err != nil {
		t.Fatalf("SetColor through restored DeviceN descriptor: %v", err)
	}
	if got, want := state.FillColor(), (color.RGBA{R: 255, A: 255}); got != want {
		t.Fatalf("restored DeviceN SetColor fill color = %+v; want %+v", got, want)
	}
}


func TestDrawImageDataPartialRejectsDeviceNChannelMismatch(t *testing.T) {
	tests := []struct {
		name      string
		colorants []string
		channels  int
		data      []byte
	}{
		{
			name:      "three image channels with two colorants",
			colorants: []string{"Orange", "Blue"},
			channels:  3,
			data:      []byte{0x00, 0x80, 0xff},
		},
		{
			name:      "one image channel with three colorants",
			colorants: []string{"Cyan", "Magenta", "Yellow"},
			channels:  1,
			data:      []byte{0x80},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 1)
			if err != nil {
				t.Fatal(err)
			}
			state, err := NewState(surface)
			if err != nil {
				t.Fatal(err)
			}

			transformCalled := false
			descriptor := &DeviceNColorSpace{
				Colorants: test.colorants,
				Alternate: DeviceNAlternateRGB,
				TintTransform: func([]float64) ([]float64, error) {
					transformCalled = true
					return []float64{0, 0, 0}, nil
				},
			}
			err = state.DrawImageDataPartialWithDecodeAndInterpolation(
				1, 1, 8, Identity(), test.data, test.channels, nil, false, descriptor,
			)
			if !errors.Is(err, ErrInvalidImageData) {
				t.Fatalf("channel mismatch error = %v; want %v", err, ErrInvalidImageData)
			}
			if transformCalled {
				t.Fatal("DeviceN TintTransform was called for a channel-count mismatch")
			}
			if got := len(state.ImageOperations()); got != 0 {
				t.Fatalf("image operations = %d; want none after rejected input", got)
			}
		})
	}
}


func TestDrawImageDataPartialAcceptsDeviceNWithMoreThanFourColorants(t *testing.T) {
	surface, err := raster.NewSurface(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}

	transformCalled := false
	descriptor := &DeviceNColorSpace{
		Colorants: []string{"Cyan", "Magenta", "Yellow", "Black", "Orange"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			transformCalled = true
			if len(tints) != 5 {
				t.Fatalf("TintTransform received %d tints; want 5", len(tints))
			}
			return []float64{1, 0.5, 0}, nil
		},
	}
	if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
		1, 1, 8, Identity(), []byte{0, 0, 0, 0, 0}, 5, nil, false, descriptor,
	); err != nil {
		t.Fatalf("five-colorant DeviceN image: %v", err)
	}
	if !transformCalled {
		t.Fatal("TintTransform was not called for a valid five-colorant image")
	}
	if got, want := surface.RGBA().RGBAAt(0, 0), (color.RGBA{R: 255, G: 128, A: 255}); got != want {
		t.Fatalf("five-colorant DeviceN image pixel = %+v; want %+v", got, want)
	}
	if got := len(state.ImageOperations()); got != 1 {
		t.Fatalf("image operations = %d; want 1", got)
	}
}


func TestDrawImageDataPartialDeviceNGrayAndCMYKAlternatesKeepPartialRows(t *testing.T) {
	tests := []struct {
		name      string
		alternate DeviceNAlternateSpace
		output    []float64
		want      color.RGBA
	}{
		{name: "Gray", alternate: DeviceNAlternateGray, output: []float64{0.5}, want: color.RGBA{R: 128, G: 128, B: 128, A: 255}},
		{name: "CMYK", alternate: DeviceNAlternateCMYK, output: []float64{0, 1, 1, 0}, want: color.RGBA{R: 255, A: 255}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 2)
			if err != nil {
				t.Fatal(err)
			}
			state, err := NewState(surface)
			if err != nil {
				t.Fatal(err)
			}
			transformCalls := 0
			descriptor := &DeviceNColorSpace{
				Colorants: []string{"Cyan", "Magenta", "Yellow", "Black", "Orange"},
				Alternate: test.alternate,
				TintTransform: func(tints []float64) ([]float64, error) {
					transformCalls++
					if len(tints) != 5 {
						t.Fatalf("TintTransform received %d tints; want 5", len(tints))
					}
					return test.output, nil
				},
			}
			// One complete five-channel row followed by an incomplete row.
			data := []byte{0, 0, 0, 0, 0, 0xff}
			if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
				1, 2, 8, Identity(), data, 5, nil, false, descriptor,
			); err != nil {
				t.Fatalf("draw partial %s DeviceN image: %v", test.name, err)
			}
			if transformCalls != 1 {
				t.Fatalf("TintTransform calls = %d; want 1 for the complete row only", transformCalls)
			}
			if got := surface.RGBA().RGBAAt(0, 0); got != test.want {
				t.Fatalf("complete-row %s pixel = %+v; want %+v", test.name, got, test.want)
			}
			if got := surface.RGBA().RGBAAt(0, 1); got != (color.RGBA{}) {
				t.Fatalf("incomplete-row %s pixel = %+v; want transparent", test.name, got)
			}
			operations := state.ImageOperations()
			if len(operations) != 1 {
				t.Fatalf("image operations = %d; want 1", len(operations))
			}
			if operations[0].ColorSpace != ImageColorSpaceRGB {
				t.Fatalf("image operation color space = %v; want RGB converted snapshot", operations[0].ColorSpace)
			}
			if got := operations[0].Pixels.RGBAAt(0, 1); got != (color.RGBA{}) {
				t.Fatalf("incomplete-row snapshot pixel = %+v; want transparent", got)
			}
		})
	}
}

func TestDrawImageDataPartialDeviceNInvalidTransformOutputIsAtomic(t *testing.T) {
	tests := []struct {
		name      string
		alternate DeviceNAlternateSpace
		output    []float64
	}{
		{name: "RGB wrong component count", alternate: DeviceNAlternateRGB, output: []float64{0.1, 0.2}},
		{name: "RGB NaN component", alternate: DeviceNAlternateRGB, output: []float64{0.1, math.NaN(), 0.3}},
		{name: "RGB infinite component", alternate: DeviceNAlternateRGB, output: []float64{0.1, math.Inf(1), 0.3}},
		{name: "RGB component below zero", alternate: DeviceNAlternateRGB, output: []float64{0.1, -0.01, 0.3}},
		{name: "RGB component above one", alternate: DeviceNAlternateRGB, output: []float64{0.1, 0.3, 1.01}},
		{name: "Gray wrong component count", alternate: DeviceNAlternateGray, output: []float64{0.1, 0.2}},
		{name: "Gray non-finite component", alternate: DeviceNAlternateGray, output: []float64{math.Inf(-1)}},
		{name: "Gray component above one", alternate: DeviceNAlternateGray, output: []float64{1.01}},
		{name: "CMYK wrong component count", alternate: DeviceNAlternateCMYK, output: []float64{0.1, 0.2, 0.3}},
		{name: "CMYK NaN component", alternate: DeviceNAlternateCMYK, output: []float64{0.1, 0.2, math.NaN(), 0.4}},
		{name: "CMYK component below zero", alternate: DeviceNAlternateCMYK, output: []float64{0.1, 0.2, 0.3, -0.01}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 1)
			if err != nil {
				t.Fatal(err)
			}
			state, err := NewState(surface)
			if err != nil {
				t.Fatal(err)
			}
			original := color.RGBA{R: 23, G: 45, B: 67, A: 255}
			surface.RGBA().SetRGBA(0, 0, original)

			calls := 0
			descriptor := &DeviceNColorSpace{
				Colorants: []string{"Cyan", "Magenta", "Yellow", "Black", "Orange"},
				Alternate: test.alternate,
				TintTransform: func([]float64) ([]float64, error) {
					calls++
					return test.output, nil
				},
			}
			err = state.DrawImageDataPartialWithDecodeAndInterpolation(
				1, 1, 8, Identity(), []byte{0, 0, 0, 0, 0}, 5, nil, false, descriptor,
			)
			if !errors.Is(err, ErrInvalidDeviceNTintTransform) {
				t.Fatalf("draw error = %v; want %v", err, ErrInvalidDeviceNTintTransform)
			}
			if calls != 1 {
				t.Fatalf("TintTransform calls = %d; want 1", calls)
			}
			if got := surface.RGBA().RGBAAt(0, 0); got != original {
				t.Fatalf("surface pixel changed after invalid transform output: %+v; want %+v", got, original)
			}
			if got := len(state.ImageOperations()); got != 0 {
				t.Fatalf("image operations = %d; want none after invalid transform output", got)
			}
		})
	}
}

func TestDrawDeviceNImageBitsInvalidTransformOutputIsAtomic(t *testing.T) {
	tests := []struct {
		name      string
		alternate DeviceNAlternateSpace
		output    []float64
	}{
		{name: "RGB wrong component count", alternate: DeviceNAlternateRGB, output: []float64{0.1, 0.2}},
		{name: "RGB NaN component", alternate: DeviceNAlternateRGB, output: []float64{0.1, math.NaN(), 0.3}},
		{name: "RGB infinite component", alternate: DeviceNAlternateRGB, output: []float64{0.1, math.Inf(1), 0.3}},
		{name: "RGB component below zero", alternate: DeviceNAlternateRGB, output: []float64{0.1, -0.01, 0.3}},
		{name: "RGB component above one", alternate: DeviceNAlternateRGB, output: []float64{0.1, 0.3, 1.01}},
		{name: "Gray wrong component count", alternate: DeviceNAlternateGray, output: []float64{0.1, 0.2}},
		{name: "Gray non-finite component", alternate: DeviceNAlternateGray, output: []float64{math.Inf(-1)}},
		{name: "Gray component above one", alternate: DeviceNAlternateGray, output: []float64{1.01}},
		{name: "CMYK wrong component count", alternate: DeviceNAlternateCMYK, output: []float64{0.1, 0.2, 0.3}},
		{name: "CMYK NaN component", alternate: DeviceNAlternateCMYK, output: []float64{0.1, 0.2, math.NaN(), 0.4}},
		{name: "CMYK component below zero", alternate: DeviceNAlternateCMYK, output: []float64{0.1, 0.2, 0.3, -0.01}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 1)
			if err != nil {
				t.Fatal(err)
			}
			state, err := NewState(surface)
			if err != nil {
				t.Fatal(err)
			}
			original := color.RGBA{R: 23, G: 45, B: 67, A: 255}
			surface.RGBA().SetRGBA(0, 0, original)

			calls := 0
			descriptor := &DeviceNColorSpace{
				Colorants: []string{"Cyan", "Magenta", "Yellow", "Black", "Orange"},
				Alternate: test.alternate,
				TintTransform: func([]float64) ([]float64, error) {
					calls++
					return test.output, nil
				},
			}
			err = state.DrawDeviceNImageBitsWithDecodeAndInterpolation(
				1, 1, 8, Identity(), []byte{0, 0, 0, 0, 0}, nil, false, *descriptor,
			)
			if !errors.Is(err, ErrInvalidDeviceNTintTransform) {
				t.Fatalf("draw error = %v; want %v", err, ErrInvalidDeviceNTintTransform)
			}
			if calls != 1 {
				t.Fatalf("TintTransform calls = %d; want 1", calls)
			}
			if got := surface.RGBA().RGBAAt(0, 0); got != original {
				t.Fatalf("surface pixel changed after invalid transform output: %+v; want %+v", got, original)
			}
			if got := len(state.ImageOperations()); got != 0 {
				t.Fatalf("image operations = %d; want none after invalid transform output", got)
			}
		})
	}
}

func TestDrawImageDataPartialDeviceNTransformErrorIsAtomic(t *testing.T) {
	tests := []struct {
		name      string
		alternate DeviceNAlternateSpace
		output    []float64
	}{
		{name: "Gray", alternate: DeviceNAlternateGray, output: []float64{0.25}},
		{name: "RGB", alternate: DeviceNAlternateRGB, output: []float64{0.25, 0.5, 0.75}},
		{name: "CMYK", alternate: DeviceNAlternateCMYK, output: []float64{0.1, 0.2, 0.3, 0.4}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(2, 1)
			if err != nil {
				t.Fatal(err)
			}
			state, err := NewState(surface)
			if err != nil {
				t.Fatal(err)
			}
			original := color.RGBA{R: 17, G: 34, B: 51, A: 255}
			surface.RGBA().SetRGBA(0, 0, original)
			surface.RGBA().SetRGBA(1, 0, original)

			transformErr := errors.New("synthetic tint transform failure")
			transformCalls := 0
			descriptor := &DeviceNColorSpace{
				Colorants: []string{"Cyan", "Magenta", "Yellow", "Black", "Orange"},
				Alternate: test.alternate,
				TintTransform: func([]float64) ([]float64, error) {
					transformCalls++
					if transformCalls == 2 {
						return nil, transformErr
					}
					return test.output, nil
				},
			}
			data := []byte{
				0xff, 0x00, 0x00, 0x00, 0x00,
				0x00, 0xff, 0x00, 0x00, 0x00,
			}
			err = state.DrawImageDataPartialWithDecodeAndInterpolation(
				2, 1, 8, Identity(), data, 5, nil, false, descriptor,
			)
			if !errors.Is(err, ErrInvalidDeviceNTintTransform) || !errors.Is(err, transformErr) {
				t.Fatalf("draw error = %v; want invalid tint transform wrapping callback error %v", err, transformErr)
			}
			if transformCalls != 2 {
				t.Fatalf("TintTransform calls = %d; want 2", transformCalls)
			}
			for x := 0; x < 2; x++ {
				if got := surface.RGBA().RGBAAt(x, 0); got != original {
					t.Fatalf("surface pixel %d changed after transform failure: %+v; want %+v", x, got, original)
				}
			}
			if got := len(state.ImageOperations()); got != 0 {
				t.Fatalf("image operations = %d; want none after transform failure", got)
			}
		})
	}
}

func TestDrawDeviceNImageBitsTransformErrorIsAtomic(t *testing.T) {
	tests := []struct {
		name      string
		alternate DeviceNAlternateSpace
		output    []float64
	}{
		{name: "Gray", alternate: DeviceNAlternateGray, output: []float64{0.25}},
		{name: "RGB", alternate: DeviceNAlternateRGB, output: []float64{0.25, 0.5, 0.75}},
		{name: "CMYK", alternate: DeviceNAlternateCMYK, output: []float64{0.1, 0.2, 0.3, 0.4}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(2, 1)
			if err != nil {
				t.Fatal(err)
			}
			state, err := NewState(surface)
			if err != nil {
				t.Fatal(err)
			}
			original := color.RGBA{R: 17, G: 34, B: 51, A: 255}
			surface.RGBA().SetRGBA(0, 0, original)
			surface.RGBA().SetRGBA(1, 0, original)

			transformErr := errors.New("synthetic tint transform failure")
			transformCalls := 0
			descriptor := DeviceNColorSpace{
				Colorants: []string{"Cyan", "Magenta", "Yellow", "Black", "Orange"},
				Alternate: test.alternate,
				TintTransform: func([]float64) ([]float64, error) {
					transformCalls++
					if transformCalls == 2 {
						return nil, transformErr
					}
					return test.output, nil
				},
			}
			data := []byte{
				0xff, 0x00, 0x00, 0x00, 0x00,
				0x00, 0xff, 0x00, 0x00, 0x00,
			}
			err = state.DrawDeviceNImageBitsWithDecodeAndInterpolation(
				2, 1, 8, Identity(), data, nil, false, descriptor,
			)
			if !errors.Is(err, ErrInvalidDeviceNTintTransform) || !errors.Is(err, transformErr) {
				t.Fatalf("draw error = %v; want invalid tint transform wrapping callback error %v", err, transformErr)
			}
			if transformCalls != 2 {
				t.Fatalf("TintTransform calls = %d; want 2", transformCalls)
			}
			for x := 0; x < 2; x++ {
				if got := surface.RGBA().RGBAAt(x, 0); got != original {
					t.Fatalf("surface pixel %d changed after transform failure: %+v; want %+v", x, got, original)
				}
			}
			if got := len(state.ImageOperations()); got != 0 {
				t.Fatalf("image operations = %d; want none after transform failure", got)
			}
		})
	}
}

func TestDrawImageDataPartialDeviceNFiveColorant12BitBeforeFirstRowEOF(t *testing.T) {
	surface, err := raster.NewSurface(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}

	transformCalls := 0
	descriptor := &DeviceNColorSpace{
		Colorants: []string{"Cyan", "Magenta", "Yellow", "Black", "Orange"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			transformCalls++
			return []float64{tints[0], tints[1], tints[2]}, nil
		},
	}
	// A five-component 12-bit row needs eight bytes including row padding.
	// One byte is insufficient to decode even its first pixel.
	if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
		1, 1, 12, Identity(), []byte{0xff}, 5, nil, false, descriptor,
	); err != nil {
		t.Fatalf("draw DeviceN image ending before its first complete row: %v", err)
	}
	if transformCalls != 0 {
		t.Fatalf("TintTransform calls = %d; want 0 without a complete row", transformCalls)
	}
	if got := surface.RGBA().RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("pixel for incomplete first row = %+v; want transparent", got)
	}
	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want one transparent image operation", len(operations))
	}
	if got := operations[0].Pixels.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("image snapshot pixel = %+v; want transparent", got)
	}
}

func TestDrawImageDataPartialDeviceNFiveColorant12BitRowsKeepPadding(t *testing.T) {
	surface, err := raster.NewSurface(1, 3)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}

	// Five 12-bit components make a 60-bit row. Each row occupies eight
	// bytes, with four padding bits that must not shift the next row.
	samples := [][]uint16{
		{0, 0, 0, 0, 0x0fff},
		{0, 0, 0, 0, 0},
	}
	data := make([]byte, 16)
	for row, rowSamples := range samples {
		for channel, sample := range rowSamples {
			for bit := 0; bit < 12; bit++ {
				if sample&(1<<uint(11-bit)) == 0 {
					continue
				}
				bitOffset := channel*12 + bit
				data[row*8+bitOffset/8] |= byte(1 << uint(7-bitOffset%8))
			}
		}
	}
	// The third row contains only one byte and must be discarded atomically.
	data = append(data, 0xff)
	untouched := color.RGBA{R: 19, G: 37, B: 61, A: 255}
	surface.RGBA().SetRGBA(0, 2, untouched)

	transformCalls := 0
	descriptor := &DeviceNColorSpace{
		Colorants: []string{"Cyan", "Magenta", "Yellow", "Black", "Orange"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			transformCalls++
			if len(tints) != 5 {
				t.Fatalf("TintTransform received %d tints; want 5", len(tints))
			}
			return []float64{tints[4], 1 - tints[4], 0}, nil
		},
	}
	if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
		1, 3, 12, Identity(), data, 5, nil, false, descriptor,
	); err != nil {
		t.Fatalf("draw two-row five-colorant 12-bit DeviceN image: %v", err)
	}
	if transformCalls != 2 {
		t.Fatalf("TintTransform calls = %d; want one per complete row pixel", transformCalls)
	}
	want := []color.RGBA{
		{R: 255, A: 255},
		{G: 255, A: 255},
		untouched,
	}
	for y, expected := range want {
		if got := surface.RGBA().RGBAAt(0, y); got != expected {
			t.Fatalf("12-bit DeviceN pixel at row %d = %+v; want %+v", y, got, expected)
		}
	}
	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want 1", len(operations))
	}
	if got, want := operations[0].Pixels.Bounds(), image.Rect(0, 0, 1, 3); got != want {
		t.Errorf("image operation bounds = %v; want full declared bounds %v", got, want)
	}
	if got := operations[0].Pixels.RGBAAt(0, 2); got != (color.RGBA{}) {
		t.Errorf("incomplete snapshot row = %+v; want transparent storage", got)
	}
}


// Increment 5950 verifies interpolation never blends the final complete
// DeviceN row with transparent storage for an unavailable procedure row.
func TestDrawPartialDeviceNImage12BitInterpolationKeepsLastCompleteRowOpaque(t *testing.T) {
	surface, err := raster.NewSurface(1, 6)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}

	// Five 12-bit components occupy one independently padded eight-byte row.
	// Two complete rows are followed by one byte of an unavailable third row.
	data := []byte{
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0xff, 0xf0,
		0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00, 0x00,
		0xff,
	}
	untouched := color.RGBA{R: 23, G: 41, B: 67, A: 255}
	surface.RGBA().SetRGBA(0, 4, untouched)
	surface.RGBA().SetRGBA(0, 5, untouched)

	transformCalls := 0
	var receivedTints [][]float64
	descriptor := &DeviceNColorSpace{
		Colorants: []string{"Cyan", "Magenta", "Yellow", "Black", "Orange"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			transformCalls++
			receivedTints = append(receivedTints, append([]float64(nil), tints...))
			return []float64{tints[4], 1 - tints[4], 0}, nil
		},
	}
	// The inverse image matrix enlarges each source row to two device rows.
	// Interpolation at the bottom edge of row two must clamp to that row's
	// center rather than blending it with the missing transparent third row.
	if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
		1, 3, 12, Matrix{A: 1, D: 0.5}, data, 5, nil, true, descriptor,
	); err != nil {
		t.Fatalf("draw interpolated partial DeviceN image: %v", err)
	}
	if transformCalls != 2 {
		t.Fatalf("TintTransform calls = %d; want 2 complete-row pixels", transformCalls)
	}
	wantTints := [][]float64{{0, 0, 0, 0, 1}, {0, 0, 0, 0, 0}}
	for row := range wantTints {
		for channel, want := range wantTints[row] {
			if got := receivedTints[row][channel]; got != want {
				t.Errorf("TintTransform row %d channel %d = %g; want %g", row, channel, got, want)
			}
		}
	}
	want := []color.RGBA{
		{R: 255, A: 255},
		{R: 191, G: 64, A: 255},
		{R: 64, G: 191, A: 255},
		{G: 255, A: 255},
		untouched,
		untouched,
	}
	for y, expected := range want {
		if got := surface.RGBA().RGBAAt(0, y); got != expected {
			t.Errorf("interpolated DeviceN pixel at row %d = %+v; want %+v", y, got, expected)
		}
	}
	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want one partial operation", len(operations))
	}
	if !operations[0].Interpolate {
		t.Fatal("image operation lost the Interpolate flag")
	}
	if got, want := operations[0].Pixels.Bounds(), image.Rect(0, 0, 1, 3); got != want {
		t.Errorf("image operation bounds = %v; want %v", got, want)
	}
	wantSnapshot := []color.RGBA{{R: 255, A: 255}, {G: 255, A: 255}}
	for row, want := range wantSnapshot {
		if got := operations[0].Pixels.RGBAAt(0, row); got != want {
			t.Errorf("decoded snapshot row %d = %+v; want %+v", row, got, want)
		}
	}
	if got := operations[0].Pixels.RGBAAt(0, 2); got != (color.RGBA{}) {
		t.Errorf("missing snapshot row = %+v; want transparent storage", got)
	}
}


// Increment 5951 covers a partial DeviceN source that ends before one
// complete packed scanline is available.
func TestDrawPartialDeviceNImageWithoutCompleteRowsKeepsDestination(t *testing.T) {
	surface, err := raster.NewSurface(1, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	original := color.RGBA{R: 17, G: 43, B: 89, A: 255}
	for y := 0; y < 2; y++ {
		surface.RGBA().SetRGBA(0, y, original)
	}

	transformCalls := 0
	descriptor := &DeviceNColorSpace{
		Colorants: []string{"Cyan", "Magenta", "Yellow", "Black", "Orange"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func([]float64) ([]float64, error) {
			transformCalls++
			return []float64{1, 0, 0}, nil
		},
	}
	// A five-channel 12-bit pixel needs eight bytes after per-row padding;
	// this seven-byte prefix cannot provide even one complete source row.
	if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
		1, 2, 12, Matrix{A: 1, D: 1}, []byte{0xff, 0xff, 0xff, 0xff, 0xff, 0xff, 0xff}, 5, nil, true, descriptor,
	); err != nil {
		t.Fatalf("draw partial DeviceN image without a complete row: %v", err)
	}
	if transformCalls != 0 {
		t.Fatalf("TintTransform calls = %d; want 0 without a complete pixel row", transformCalls)
	}
	for y := 0; y < 2; y++ {
		if got := surface.RGBA().RGBAAt(0, y); got != original {
			t.Errorf("destination row %d = %+v; want untouched %+v", y, got, original)
		}
	}
	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want one transparent partial snapshot", len(operations))
	}
	if !operations[0].Interpolate {
		t.Fatal("image operation lost the Interpolate flag")
	}
	if got, want := operations[0].Pixels.Bounds(), image.Rect(0, 0, 1, 2); got != want {
		t.Errorf("empty partial snapshot bounds = %v; want %v", got, want)
	}
	for y := 0; y < 2; y++ {
		if got := operations[0].Pixels.RGBAAt(0, y); got != (color.RGBA{}) {
			t.Errorf("snapshot row %d = %+v; want transparent", y, got)
		}
	}
}


// Increment 5952 verifies row boundaries remain independent when a partial
// DeviceN source contains a complete multi-pixel row and a fragment of the next.
func TestDrawPartialDeviceNImageKeepsMultiPixelRowAndIgnoresNextRowFragment(t *testing.T) {
	surface, err := raster.NewSurface(2, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	untouched := color.RGBA{R: 29, G: 47, B: 83, A: 255}
	for x := 0; x < 2; x++ {
		surface.RGBA().SetRGBA(x, 1, untouched)
	}

	transformCalls := 0
	descriptor := &DeviceNColorSpace{
		Colorants: []string{"Cyan", "Magenta", "Yellow", "Black", "Orange"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			transformCalls++
			return []float64{tints[4], 1 - tints[4], 0}, nil
		},
	}
	// Each five-colorant 8-bit pixel occupies five bytes. Ten bytes form
	// the complete two-pixel first row; the final byte is only a fragment
	// of the second row and must not be decoded or painted.
	data := []byte{
		0, 0, 0, 0, 255,
		0, 0, 0, 0, 0,
		255,
	}
	if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
		2, 2, 8, Identity(), data, 5, nil, true, descriptor,
	); err != nil {
		t.Fatalf("draw partial multi-pixel DeviceN image: %v", err)
	}
	if transformCalls != 2 {
		t.Fatalf("TintTransform calls = %d; want 2 complete-row pixels", transformCalls)
	}
	want := []color.RGBA{{R: 255, A: 255}, {G: 255, A: 255}}
	for x, expected := range want {
		if got := surface.RGBA().RGBAAt(x, 0); got != expected {
			t.Errorf("complete row pixel %d = %+v; want %+v", x, got, expected)
		}
		if got := surface.RGBA().RGBAAt(x, 1); got != untouched {
			t.Errorf("fragmented row pixel %d = %+v; want untouched %+v", x, got, untouched)
		}
	}
	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want one partial operation", len(operations))
	}
	if !operations[0].Interpolate {
		t.Fatal("image operation lost the Interpolate flag")
	}
	if got, want := operations[0].Pixels.Bounds(), image.Rect(0, 0, 2, 2); got != want {
		t.Errorf("image operation bounds = %v; want %v", got, want)
	}
	for x := 0; x < 2; x++ {
		if got := operations[0].Pixels.RGBAAt(x, 1); got != (color.RGBA{}) {
			t.Errorf("missing snapshot pixel (%d,1) = %+v; want transparent", x, got)
		}
	}
}

func TestDrawImageDataPartialDeviceNDecodeMapsAndClampsTintValues(t *testing.T) {
	surface, err := raster.NewSurface(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}

	var received [][]float64
	descriptor := &DeviceNColorSpace{
		Colorants: []string{"Orange", "Blue"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			received = append(received, append([]float64(nil), tints...))
			return []float64{tints[0], tints[1], 0}, nil
		},
	}
	// The first component maps [0, 1] to [-0.5, 1.5]; the second
	// maps it in reverse from [1.25, -0.25]. DeviceN tint values are
	// clipped to [0, 1] after Decode and before TintTransform.
	decode := []float64{-0.5, 1.5, 1.25, -0.25}
	data := []byte{0x40, 0x80, 0xff, 0x00}
	if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
		2, 1, 8, Identity(), data, 2, decode, true, descriptor,
	); err != nil {
		t.Fatalf("draw DeviceN image with Decode and interpolation: %v", err)
	}

	if len(received) != 2 {
		t.Fatalf("TintTransform calls = %d; want 2", len(received))
	}
	wantFirst := []float64{
		-0.5 + 2*64.0/255.0,
		1.25 - 1.5*128.0/255.0,
	}
	wantSecond := []float64{1, 1}
	for index, want := range [][]float64{wantFirst, wantSecond} {
		if len(received[index]) != len(want) {
			t.Fatalf("TintTransform call %d received %d components; want %d", index, len(received[index]), len(want))
		}
		for component := range want {
			if math.Abs(received[index][component]-want[component]) > 1e-12 {
				t.Fatalf("TintTransform call %d component %d = %.15g; want %.15g", index, component, received[index][component], want[component])
			}
		}
	}

	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want 1", len(operations))
	}
	if !operations[0].Interpolate {
		t.Fatal("DeviceN image operation lost the Interpolate=true setting")
	}
	if operations[0].Pixels.RGBAAt(0, 0) == (color.RGBA{}) ||
		operations[0].Pixels.RGBAAt(1, 0) == (color.RGBA{}) {
		t.Fatalf("decoded DeviceN image snapshot contains an unexpected transparent pixel: %v", operations[0].Pixels.Pix)
	}
}


func TestDrawImageDataPartialDeviceNReusedTransformOutputDoesNotAliasPixels(t *testing.T) {
	surface, err := raster.NewSurface(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}

	// A procedure may reuse its output buffer for every invocation. Image
	// pixels must be quantized immediately rather than retaining that slice.
	output := make([]float64, 3)
	transformCalls := 0
	descriptor := &DeviceNColorSpace{
		Colorants: []string{"Orange", "Blue"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			transformCalls++
			output[0] = tints[0]
			output[1] = tints[1]
			output[2] = 0
			return output, nil
		},
	}
	if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
		2, 1, 8, Identity(), []byte{0xff, 0x00, 0x00, 0xff}, 2, nil, false, descriptor,
	); err != nil {
		t.Fatalf("draw DeviceN image with reused TintTransform output: %v", err)
	}
	if transformCalls != 2 {
		t.Fatalf("TintTransform calls = %d; want 2", transformCalls)
	}

	want := []color.RGBA{
		{R: 255, A: 255},
		{G: 255, A: 255},
	}
	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want 1", len(operations))
	}
	for x, expected := range want {
		if got := operations[0].Pixels.RGBAAt(x, 0); got != expected {
			t.Fatalf("snapshot pixel %d = %+v; want %+v after output buffer reuse", x, got, expected)
		}
		if got := surface.RGBA().RGBAAt(x, 0); got != expected {
			t.Fatalf("surface pixel %d = %+v; want %+v after output buffer reuse", x, got, expected)
		}
	}
}


func TestDrawImageDataPartialDeviceNInterpolatesConvertedAlternatePixels(t *testing.T) {
	surface, err := raster.NewSurface(4, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}

	transformCalls := 0
	descriptor := &DeviceNColorSpace{
		Colorants: []string{"Orange", "Blue"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			transformCalls++
			return []float64{tints[0], 0, tints[1]}, nil
		},
	}
	// Stretch two DeviceN source pixels over four device pixels. Interpolation
	// must operate on the already converted alternate-space RGB pixels.
	if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
		2, 1, 8, Matrix{A: 0.5, D: 1},
		[]byte{0xff, 0x00, 0x00, 0xff}, 2, nil, true, descriptor,
	); err != nil {
		t.Fatalf("draw interpolated DeviceN image: %v", err)
	}
	if transformCalls != 2 {
		t.Fatalf("TintTransform calls = %d; want once per source pixel (2)", transformCalls)
	}

	want := []color.RGBA{
		{R: 255, A: 255},
		{R: 191, B: 64, A: 255},
		{R: 64, B: 191, A: 255},
		{B: 255, A: 255},
	}
	for x, expected := range want {
		if got := surface.RGBA().RGBAAt(x, 0); got != expected {
			t.Fatalf("interpolated DeviceN surface pixel %d = %+v; want %+v", x, got, expected)
		}
	}
	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want 1", len(operations))
	}
	if !operations[0].Interpolate || operations[0].ColorSpace != ImageColorSpaceRGB {
		t.Fatalf("DeviceN image operation metadata = %+v; want interpolated RGB snapshot", operations[0])
	}
	for x, expected := range []color.RGBA{{R: 255, A: 255}, {B: 255, A: 255}} {
		if got := operations[0].Pixels.RGBAAt(x, 0); got != expected {
			t.Fatalf("source snapshot pixel %d = %+v; want converted alternate color %+v", x, got, expected)
		}
	}
}


func TestDrawImageDataPartialDeviceNBilinearAlternateInterpolation(t *testing.T) {
	surface, err := raster.NewSurface(4, 4)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}

	transformCalls := 0
	descriptor := &DeviceNColorSpace{
		Colorants: []string{"Red", "Green", "Blue"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			transformCalls++
			return []float64{tints[0], tints[1], tints[2]}, nil
		},
	}
	source := []byte{
		0xff, 0x00, 0x00, 0x00, 0xff, 0x00,
		0x00, 0x00, 0xff, 0xff, 0xff, 0xff,
	}
	if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
		2, 2, 8, Matrix{A: 0.5, D: 0.5},
		source, 3, nil, true, descriptor,
	); err != nil {
		t.Fatalf("draw bilinearly interpolated DeviceN image: %v", err)
	}
	if transformCalls != 4 {
		t.Fatalf("TintTransform calls = %d; want once per source pixel (4)", transformCalls)
	}

	// Device pixel (1,1) samples image coordinate (0.75,0.75), a
	// bilinear blend of the four converted source-pixel centers.
	want := color.RGBA{R: 159, G: 64, B: 64, A: 255}
	if got := surface.RGBA().RGBAAt(1, 1); got != want {
		t.Fatalf("bilinear DeviceN surface pixel (1,1) = %+v; want %+v", got, want)
	}
	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want 1", len(operations))
	}
	if got := operations[0].Pixels.RGBAAt(0, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("top-left source snapshot pixel = %+v; want opaque red", got)
	}
	if got := operations[0].Pixels.RGBAAt(1, 0); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("top-right source snapshot pixel = %+v; want opaque green", got)
	}
	if got := operations[0].Pixels.RGBAAt(0, 1); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("bottom-left source snapshot pixel = %+v; want opaque blue", got)
	}
	if got := operations[0].Pixels.RGBAAt(1, 1); got != (color.RGBA{R: 255, G: 255, B: 255, A: 255}) {
		t.Fatalf("bottom-right source snapshot pixel = %+v; want opaque white", got)
	}
}


// Increment 5700 exercises interpolation after DeviceN conversion for the
// non-RGB alternate spaces. The raster interpolation stage must consume the
// converted RGB pixels, not interpolate Gray/CMYK tint components.
func TestDrawImageDataPartialDeviceNGrayAndCMYKAlternateInterpolation(t *testing.T) {
	tests := []struct {
		name      string
		alternate DeviceNAlternateSpace
		transform DeviceNTintTransform
		want      []color.RGBA
	}{
		{
			name: "Gray", alternate: DeviceNAlternateGray,
			transform: func(tints []float64) ([]float64, error) { return []float64{tints[0]}, nil },
			want: []color.RGBA{
				{A: 255},
				{R: 64, G: 64, B: 64, A: 255},
				{R: 191, G: 191, B: 191, A: 255},
				{R: 255, G: 255, B: 255, A: 255},
			},
		},
		{
			name: "CMYK", alternate: DeviceNAlternateCMYK,
			transform: func(tints []float64) ([]float64, error) { return []float64{tints[0], 0, 0, 0}, nil },
			want: []color.RGBA{
				{R: 255, G: 255, B: 255, A: 255},
				{R: 191, G: 255, B: 255, A: 255},
				{R: 64, G: 255, B: 255, A: 255},
				{G: 255, B: 255, A: 255},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(4, 1)
			if err != nil { t.Fatal(err) }
			state, err := NewState(surface)
			if err != nil { t.Fatal(err) }
			calls := 0
			descriptor := &DeviceNColorSpace{
				Colorants: []string{"Process"},
				Alternate: test.alternate,
				TintTransform: func(tints []float64) ([]float64, error) {
					calls++
					return test.transform(tints)
				},
			}
			if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
				2, 1, 8, Matrix{A: 0.5, D: 1},
				[]byte{0, 0xff}, 1, nil, true, descriptor,
			); err != nil {
				t.Fatalf("draw interpolated %s DeviceN image: %v", test.name, err)
			}
			if calls != 2 { t.Fatalf("TintTransform calls = %d; want 2 source pixels", calls) }
			for x, want := range test.want {
				if got := surface.RGBA().RGBAAt(x, 0); got != want {
					t.Errorf("interpolated %s pixel %d = %+v; want %+v", test.name, x, got, want)
				}
			}
			operations := state.ImageOperations()
			if len(operations) != 1 { t.Fatalf("image operations = %d; want 1", len(operations)) }
			op := operations[0]
			if !op.Interpolate || op.ColorSpace != ImageColorSpaceRGB {
				t.Fatalf("image operation metadata = %+v; want interpolated RGB snapshot", op)
			}
			for x, want := range []color.RGBA{test.want[0], test.want[3]} {
				if got := op.Pixels.RGBAAt(x, 0); got != want {
					t.Errorf("source snapshot pixel %d = %+v; want %+v", x, got, want)
				}
			}
		})
	}
}


// Increment 5701 verifies that bilinear sampling clamps to the sole source
// pixel when a one-pixel DeviceN image is enlarged beyond its pixel center.
func TestDrawImageDataPartialDeviceNInterpolatesSinglePixelWithEdgeClamping(t *testing.T) {
	surface, err := raster.NewSurface(4, 4)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }

	transformCalls := 0
	descriptor := &DeviceNColorSpace{
		Colorants: []string{"Red", "Green", "Blue"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			transformCalls++
			return []float64{tints[0], tints[1], tints[2]}, nil
		},
	}
	want := color.RGBA{R: 64, G: 128, B: 191, A: 255}
	if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
		1, 1, 8, Matrix{A: 0.25, D: 0.25},
		[]byte{0x40, 0x80, 0xbf}, 3, nil, true, descriptor,
	); err != nil {
		t.Fatalf("draw enlarged single-pixel DeviceN image: %v", err)
	}
	if transformCalls != 1 {
		t.Fatalf("TintTransform calls = %d; want once for the sole source pixel", transformCalls)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			if got := surface.RGBA().RGBAAt(x, y); got != want {
				t.Errorf("edge-clamped DeviceN pixel (%d,%d) = %+v; want %+v", x, y, got, want)
			}
		}
	}
	operations := state.ImageOperations()
	if len(operations) != 1 { t.Fatalf("image operations = %d; want 1", len(operations)) }
	op := operations[0]
	if !op.Interpolate || op.ColorSpace != ImageColorSpaceRGB {
		t.Fatalf("single-pixel image operation metadata = %+v; want interpolated RGB snapshot", op)
	}
	if got := op.Pixels.RGBAAt(0, 0); got != want {
		t.Fatalf("single source snapshot pixel = %+v; want %+v", got, want)
	}
}


// Increment 5702 covers bilinear interpolation when horizontal and vertical
// scaling differ and the source image is non-square.
func TestDrawImageDataPartialDeviceNNonSquareBilinearInterpolation(t *testing.T) {
	surface, err := raster.NewSurface(4, 2)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }

	transformCalls := 0
	descriptor := &DeviceNColorSpace{
		Colorants: []string{"Red", "Green", "Blue"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			transformCalls++
			return []float64{tints[0], tints[1], tints[2]}, nil
		},
	}
	// A 2×1 source is stretched fourfold horizontally and twofold vertically.
	// The output's top row samples a 50/50 horizontal blend; the lower row
	// samples the same source colors because the source has only one row.
	if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
		2, 1, 8, Matrix{A: 0.25, D: 0.5},
		[]byte{0xff, 0, 0, 0, 0, 0xff}, 3, nil, true, descriptor,
	); err != nil {
		t.Fatalf("draw non-square interpolated DeviceN image: %v", err)
	}
	if transformCalls != 2 {
		t.Fatalf("TintTransform calls = %d; want once per source pixel (2)", transformCalls)
	}
	want := []color.RGBA{
		{R: 255, A: 255},
		{R: 255, A: 255},
		{R: 223, B: 32, A: 255},
		{R: 159, B: 96, A: 255},
	}
	for y := 0; y < 2; y++ {
		for x, expected := range want {
			if got := surface.RGBA().RGBAAt(x, y); got != expected {
				t.Errorf("non-square DeviceN pixel (%d,%d) = %+v; want %+v", x, y, got, expected)
			}
		}
	}
	operations := state.ImageOperations()
	if len(operations) != 1 { t.Fatalf("image operations = %d; want 1", len(operations)) }
	op := operations[0]
	if !op.Interpolate || op.ColorSpace != ImageColorSpaceRGB {
		t.Fatalf("non-square image operation metadata = %+v; want interpolated RGB snapshot", op)
	}
	for x, expected := range []color.RGBA{{R: 255, A: 255}, {B: 255, A: 255}} {
		if got := op.Pixels.RGBAAt(x, 0); got != expected {
			t.Errorf("non-square source snapshot pixel %d = %+v; want %+v", x, got, expected)
		}
	}
}


// Increment 5703 checks that active clipping is honored after DeviceN
// conversion and interpolation, and is retained by the image operation.
func TestDrawImageDataPartialDeviceNInterpolationRespectsRectClip(t *testing.T) {
	surface, err := raster.NewSurface(4, 1)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := state.RectClip(1, 0, 2, 1); err != nil {
		t.Fatalf("set image clip: %v", err)
	}

	transformCalls := 0
	descriptor := &DeviceNColorSpace{
		Colorants: []string{"Red", "Green", "Blue"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			transformCalls++
			return []float64{tints[0], tints[1], tints[2]}, nil
		},
	}
	if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
		2, 1, 8, Matrix{A: 0.5, D: 1},
		[]byte{0xff, 0, 0, 0, 0, 0xff}, 3, nil, true, descriptor,
	); err != nil {
		t.Fatalf("draw clipped interpolated DeviceN image: %v", err)
	}
	if transformCalls != 2 {
		t.Fatalf("TintTransform calls = %d; want 2 source pixels", transformCalls)
	}
	want := []color.RGBA{
		{},
		{R: 191, B: 64, A: 255},
		{R: 64, B: 191, A: 255},
		{},
	}
	for x, expected := range want {
		if got := surface.RGBA().RGBAAt(x, 0); got != expected {
			t.Errorf("clipped DeviceN pixel %d = %+v; want %+v", x, got, expected)
		}
	}
	operations := state.ImageOperations()
	if len(operations) != 1 { t.Fatalf("image operations = %d; want 1", len(operations)) }
	op := operations[0]
	if !op.Interpolate || op.ColorSpace != ImageColorSpaceRGB {
		t.Fatalf("clipped image operation metadata = %+v; want interpolated RGB snapshot", op)
	}
	if len(op.ClipPaths) != 1 {
		t.Fatalf("image operation clip paths = %d; want 1", len(op.ClipPaths))
	}
	// The source snapshot remains independent of the destination clip.
	if got := op.Pixels.RGBAAt(1, 0); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("clipped operation source snapshot pixel = %+v; want opaque blue", got)
	}
}


// Increment 5704 verifies image-operation clipping snapshots survive later
// graphics-state changes and subsequent unclipped image draws.
func TestDrawImageDataPartialDeviceNClipSnapshotSurvivesInitClip(t *testing.T) {
	surface, err := raster.NewSurface(4, 1)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := state.RectClip(1, 0, 2, 1); err != nil {
		t.Fatalf("set initial clip: %v", err)
	}
	descriptor := &DeviceNColorSpace{
		Colorants: []string{"Red", "Green", "Blue"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			return []float64{tints[0], tints[1], tints[2]}, nil
		},
	}
	draw := func() {
		t.Helper()
		if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
			2, 1, 8, Matrix{A: 0.5, D: 1},
			[]byte{0xff, 0, 0, 0, 0, 0xff}, 3, nil, true, descriptor,
		); err != nil {
			t.Fatalf("draw DeviceN image: %v", err)
		}
	}
	draw()
	before := state.ImageOperations()
	if len(before) != 1 || len(before[0].ClipPaths) != 1 {
		t.Fatalf("initial image operation clip snapshot = %+v; want one clip path", before)
	}

	if err := state.InitClip(); err != nil {
		t.Fatalf("restore device clip: %v", err)
	}
	draw()
	operations := state.ImageOperations()
	if len(operations) != 2 {
		t.Fatalf("image operations = %d; want 2", len(operations))
	}
	if len(operations[0].ClipPaths) != 1 {
		t.Fatalf("first operation clip paths after initclip = %d; want retained 1", len(operations[0].ClipPaths))
	}
	if len(operations[1].ClipPaths) != 0 {
		t.Fatalf("second operation clip paths = %d; want 0 after initclip", len(operations[1].ClipPaths))
	}
	if len(before[0].ClipPaths) != 1 {
		t.Fatalf("previously returned clip snapshot changed after initclip: %+v", before[0].ClipPaths)
	}
	if got := surface.RGBA().RGBAAt(0, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("unclipped second draw pixel 0 = %+v; want opaque red", got)
	}
}


// Increment 5705 verifies callers cannot mutate stored DeviceN image
// operation pixels or clipping geometry through returned snapshots.
func TestDrawImageDataPartialDeviceNImageOperationSnapshotsAreDeepCopies(t *testing.T) {
	surface, err := raster.NewSurface(4, 1)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := state.RectClip(1, 0, 2, 1); err != nil {
		t.Fatalf("set image clip: %v", err)
	}
	descriptor := &DeviceNColorSpace{
		Colorants: []string{"Red", "Green", "Blue"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			return []float64{tints[0], tints[1], tints[2]}, nil
		},
	}
	if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
		2, 1, 8, Matrix{A: 0.5, D: 1},
		[]byte{0xff, 0, 0, 0, 0, 0xff}, 3, nil, true, descriptor,
	); err != nil {
		t.Fatalf("draw DeviceN image: %v", err)
	}

	first := state.ImageOperations()
	if len(first) != 1 || first[0].Pixels == nil || len(first[0].ClipPaths) != 1 {
		t.Fatalf("initial image snapshot = %+v; want pixels and one clip", first)
	}
	if len(first[0].ClipPaths[0].Path) == 0 || len(first[0].ClipPaths[0].Path[0].Points) == 0 {
		t.Fatalf("initial clip snapshot has no points: %+v", first[0].ClipPaths)
	}
	originalPixel := first[0].Pixels.RGBAAt(0, 0)
	originalPoint := first[0].ClipPaths[0].Path[0].Points[0]
	originalStride := first[0].Pixels.Stride
	originalRect := first[0].Pixels.Rect
	originalColorSpace := first[0].ColorSpace
	originalInterpolate := first[0].Interpolate
	originalMatrix := first[0].Matrix

	// Pixel storage and the RGBA value metadata must be detached, while
	// image-operation metadata remains unchanged in the State-owned record.
	first[0].Pixels.Pix[0] ^= 0xff
	first[0].Pixels.Stride = 999
	first[0].Pixels.Rect.Min.X = 999
	first[0].Pixels.Rect.Max.Y = 999
	first[0].ColorSpace = ImageColorSpaceUnknown
	first[0].Interpolate = !originalInterpolate
	first[0].Matrix = Matrix{A: 999, D: 999, TX: 999, TY: 999}
	first[0].ClipPaths[0].Path[0].Points[0] = Point{X: 999, Y: 999}
	second := state.ImageOperations()
	if len(second) != 1 { t.Fatalf("image operations after snapshot mutation = %d; want 1", len(second)) }
	if got := second[0].Pixels.RGBAAt(0, 0); got != originalPixel {
		t.Fatalf("stored source pixel changed through returned snapshot: %+v; want %+v", got, originalPixel)
	}
	if second[0].Pixels.Stride != originalStride || second[0].Pixels.Rect != originalRect {
		t.Fatalf("stored RGBA metadata changed through returned snapshot: stride=%d rect=%+v; want stride=%d rect=%+v",
			second[0].Pixels.Stride, second[0].Pixels.Rect, originalStride, originalRect)
	}
	if second[0].ColorSpace != originalColorSpace || second[0].Interpolate != originalInterpolate ||
		second[0].Matrix != originalMatrix {
		t.Fatalf("stored image operation metadata changed through returned snapshot: %+v", second[0])
	}
	if got := second[0].ClipPaths[0].Path[0].Points[0]; got != originalPoint {
		t.Fatalf("stored clip point changed through returned snapshot: %+v; want %+v", got, originalPoint)
	}
}


// Increment 5706 verifies resetting DeviceN paint snapshots preserves the
// active clip and global operation sequence for subsequent image paints.
func TestDrawImageDataPartialDeviceNResetPaintOperationsPreservesClip(t *testing.T) {
	surface, err := raster.NewSurface(4, 1)
	if err != nil { t.Fatal(err) }
	state, err := NewState(surface)
	if err != nil { t.Fatal(err) }
	if err := state.RectClip(1, 0, 2, 1); err != nil {
		t.Fatalf("set image clip: %v", err)
	}
	descriptor := &DeviceNColorSpace{
		Colorants: []string{"Red", "Green", "Blue"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			return []float64{tints[0], tints[1], tints[2]}, nil
		},
	}
	draw := func() {
		t.Helper()
		if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
			2, 1, 8, Matrix{A: 0.5, D: 1},
			[]byte{0xff, 0, 0, 0, 0, 0xff}, 3, nil, true, descriptor,
		); err != nil {
			t.Fatalf("draw DeviceN image: %v", err)
		}
	}
	draw()
	before := state.ImageOperations()
	if len(before) != 1 || len(before[0].ClipPaths) != 1 {
		t.Fatalf("initial image operations = %+v; want one clipped operation", before)
	}

	state.ResetPaintOperations()
	if got := state.ImageOperations(); len(got) != 0 {
		t.Fatalf("image operations after reset = %d; want 0", len(got))
	}
	// Resetting recorded operations must not reset the live clipping state.
	draw()
	after := state.ImageOperations()
	if len(after) != 1 {
		t.Fatalf("image operations after second draw = %d; want 1", len(after))
	}
	if len(after[0].ClipPaths) != 1 {
		t.Fatalf("second image clip paths after reset = %d; want retained 1", len(after[0].ClipPaths))
	}
	if after[0].Sequence <= before[0].Sequence {
		t.Fatalf("image sequence after reset = %d; want greater than prior sequence %d", after[0].Sequence, before[0].Sequence)
	}
	if got := surface.RGBA().RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("pixel outside retained clip after reset = %+v; want transparent", got)
	}
	if got := surface.RGBA().RGBAAt(1, 0); got.A != 255 {
		t.Fatalf("pixel inside retained clip after reset = %+v; want opaque", got)
	}
}

// Increment 5707 verifies HasImages follows the retained image-operation
// snapshots across reset and subsequent DeviceN paints.
func TestDrawImageDataPartialDeviceNResetPaintOperationsUpdatesHasImages(t *testing.T) {
	var nilState *State
	if nilState.HasImages() {
		t.Fatal("nil state reports raster images")
	}
	nilState.ResetPaintOperations()

	surface, err := raster.NewSurface(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if state.HasImages() {
		t.Fatal("new state reports raster images before drawing")
	}

	descriptor := &DeviceNColorSpace{
		Colorants: []string{"Red", "Green", "Blue"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			return []float64{tints[0], tints[1], tints[2]}, nil
		},
	}
	draw := func() {
		t.Helper()
		if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
			1, 1, 8, Matrix{A: 1, D: 1},
			[]byte{0xff, 0, 0}, 3, nil, false, descriptor,
		); err != nil {
			t.Fatalf("draw DeviceN image: %v", err)
		}
	}

	draw()
	if !state.HasImages() {
		t.Fatal("state does not report image after DeviceN paint")
	}
	state.ResetPaintOperations()
	if state.HasImages() {
		t.Fatal("state still reports image after paint-operation reset")
	}
	if got := state.ImageOperations(); len(got) != 0 {
		t.Fatalf("image operations after reset = %d; want 0", len(got))
	}

	draw()
	if !state.HasImages() {
		t.Fatal("state does not report image after paint following reset")
	}
}

// Increment 5708 verifies ResetPaintOperations clears both vector and image
// paint snapshots without discarding the caller's unfinished current path.
func TestDrawImageDataPartialDeviceNResetPaintOperationsClearsVectorSnapshots(t *testing.T) {
	surface, err := raster.NewSurface(4, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}

	if err := state.MoveTo(0, 0); err != nil {
		t.Fatal(err)
	}
	if err := state.LineTo(2, 0); err != nil {
		t.Fatal(err)
	}
	if err := state.LineTo(2, 1); err != nil {
		t.Fatal(err)
	}
	if err := state.Fill(); err != nil {
		t.Fatalf("record vector fill: %v", err)
	}
	if got := len(state.Operations()); got != 1 {
		t.Fatalf("vector paint operations before reset = %d; want 1", got)
	}

	descriptor := &DeviceNColorSpace{
		Colorants: []string{"Red", "Green", "Blue"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			return []float64{tints[0], tints[1], tints[2]}, nil
		},
	}
	if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
		1, 1, 8, Matrix{A: 1, D: 1},
		[]byte{0, 0xff, 0}, 3, nil, false, descriptor,
	); err != nil {
		t.Fatalf("record DeviceN image paint: %v", err)
	}
	if got := len(state.ImageOperations()); got != 1 {
		t.Fatalf("image paint operations before reset = %d; want 1", got)
	}

	// Leave a new path in progress; resetting paint history must not behave
	// like newpath or otherwise alter the current graphics construction state.
	if err := state.MoveTo(1, 1); err != nil {
		t.Fatal(err)
	}
	if err := state.LineTo(3, 1); err != nil {
		t.Fatal(err)
	}
	pathBefore := state.Path()
	if len(pathBefore) != 1 || len(pathBefore[0].Points) != 2 {
		t.Fatalf("unfinished path before reset = %+v; want one two-point subpath", pathBefore)
	}

	state.ResetPaintOperations()
	if got := len(state.Operations()); got != 0 {
		t.Fatalf("vector paint operations after reset = %d; want 0", got)
	}
	if got := len(state.ImageOperations()); got != 0 {
		t.Fatalf("image paint operations after reset = %d; want 0", got)
	}
	pathAfter := state.Path()
	if len(pathAfter) != 1 || len(pathAfter[0].Points) != 2 {
		t.Fatalf("unfinished path after reset = %+v; want preserved two-point subpath", pathAfter)
	}
	for i, point := range pathBefore[0].Points {
		if pathAfter[0].Points[i] != point {
			t.Fatalf("unfinished path point %d after reset = %+v; want %+v", i, pathAfter[0].Points[i], point)
		}
	}
}

// Increment 5709 verifies vector and DeviceN image paints share one
// monotonically increasing sequence across ResetPaintOperations.
func TestDrawImageDataPartialDeviceNResetPreservesCrossTypeSequence(t *testing.T) {
	surface, err := raster.NewSurface(4, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if err := state.MoveTo(0, 0); err != nil {
		t.Fatal(err)
	}
	if err := state.LineTo(1, 0); err != nil {
		t.Fatal(err)
	}
	if err := state.LineTo(1, 1); err != nil {
		t.Fatal(err)
	}
	if err := state.Fill(); err != nil {
		t.Fatalf("record vector fill: %v", err)
	}
	vectorBefore := state.Operations()
	if len(vectorBefore) != 1 {
		t.Fatalf("vector operations before reset = %d; want 1", len(vectorBefore))
	}

	descriptor := &DeviceNColorSpace{
		Colorants: []string{"Red", "Green", "Blue"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			return []float64{tints[0], tints[1], tints[2]}, nil
		},
	}
	draw := func() {
		t.Helper()
		if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
			1, 1, 8, Matrix{A: 1, D: 1},
			[]byte{0, 0, 0xff}, 3, nil, false, descriptor,
		); err != nil {
			t.Fatalf("draw DeviceN image: %v", err)
		}
	}
	draw()
	imageBefore := state.ImageOperations()
	if len(imageBefore) != 1 {
		t.Fatalf("image operations before reset = %d; want 1", len(imageBefore))
	}
	if imageBefore[0].Sequence <= vectorBefore[0].Sequence {
		t.Fatalf("image sequence %d does not follow vector sequence %d",
			imageBefore[0].Sequence, vectorBefore[0].Sequence)
	}

	lastSequence := imageBefore[0].Sequence
	state.ResetPaintOperations()
	draw()
	imageAfter := state.ImageOperations()
	if len(imageAfter) != 1 {
		t.Fatalf("image operations after reset = %d; want 1", len(imageAfter))
	}
	if imageAfter[0].Sequence <= lastSequence {
		t.Fatalf("image sequence after reset = %d; want greater than prior cross-type sequence %d",
			imageAfter[0].Sequence, lastSequence)
	}

	if err := state.MoveTo(2, 0); err != nil {
		t.Fatal(err)
	}
	if err := state.LineTo(3, 0); err != nil {
		t.Fatal(err)
	}
	if err := state.LineTo(3, 1); err != nil {
		t.Fatal(err)
	}
	if err := state.Fill(); err != nil {
		t.Fatalf("record vector fill after reset: %v", err)
	}
	vectorAfter := state.Operations()
	if len(vectorAfter) != 1 {
		t.Fatalf("vector operations after reset = %d; want 1", len(vectorAfter))
	}
	if vectorAfter[0].Sequence <= imageAfter[0].Sequence {
		t.Fatalf("vector sequence after reset = %d; want greater than image sequence %d",
			vectorAfter[0].Sequence, imageAfter[0].Sequence)
	}
}

// Increment 5710 verifies ResetPaintOperations clears text-paint snapshots
// while retaining the active font and text position for subsequent Show calls.
func TestDrawImageDataPartialDeviceNResetPaintOperationsClearsTextSnapshots(t *testing.T) {
	surface, err := raster.NewSurface(32, 16)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	font, err := NewFont("Helvetica", Matrix{A: 0.01, D: 0.01})
	if err != nil {
		t.Fatal(err)
	}
	if err := state.SetFont(font); err != nil {
		t.Fatal(err)
	}
	if err := state.MoveTo(1, 8); err != nil {
		t.Fatal(err)
	}
	if err := state.Show([]byte("A")); err != nil {
		t.Fatalf("record initial text paint: %v", err)
	}
	before := state.TextOperations()
	if len(before) != 1 {
		t.Fatalf("text operations before reset = %d; want 1", len(before))
	}
	positionBefore, err := state.TextPosition()
	if err != nil {
		t.Fatalf("read text position before reset: %v", err)
	}
	fontBefore, hasFont := state.CurrentFont()
	if !hasFont {
		t.Fatal("font missing before reset")
	}

	state.ResetPaintOperations()
	if got := len(state.TextOperations()); got != 0 {
		t.Fatalf("text operations after reset = %d; want 0", got)
	}
	if got := len(state.Operations()); got != 0 {
		t.Fatalf("vector operations after reset = %d; want 0", got)
	}
	if got := len(state.ImageOperations()); got != 0 {
		t.Fatalf("image operations after reset = %d; want 0", got)
	}
	positionAfter, err := state.TextPosition()
	if err != nil {
		t.Fatalf("read text position after reset: %v", err)
	}
	if positionAfter != positionBefore {
		t.Fatalf("text position after reset = %+v; want preserved %+v", positionAfter, positionBefore)
	}
	fontAfter, hasFont := state.CurrentFont()
	if !hasFont || fontAfter.Name != fontBefore.Name || fontAfter.Matrix != fontBefore.Matrix {
		t.Fatalf("font after reset = %+v (present %t); want preserved %+v", fontAfter, hasFont, fontBefore)
	}

	if err := state.Show([]byte("B")); err != nil {
		t.Fatalf("paint text after reset: %v", err)
	}
	after := state.TextOperations()
	if len(after) != 1 {
		t.Fatalf("text operations after subsequent Show = %d; want 1", len(after))
	}
	if after[0].Text != "B" {
		t.Fatalf("post-reset text snapshot = %q; want B", after[0].Text)
	}
	if after[0].Sequence <= before[0].Sequence {
		t.Fatalf("post-reset text sequence = %d; want greater than prior sequence %d",
			after[0].Sequence, before[0].Sequence)
	}
}

// Increment 5711 verifies text, vector, and DeviceN image paints share one
// sequence before and after ResetPaintOperations.
func TestDrawImageDataPartialDeviceNResetPreservesTextVectorImageSequence(t *testing.T) {
	surface, err := raster.NewSurface(32, 16)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	font, err := NewFont("Helvetica", Matrix{A: 0.01, D: 0.01})
	if err != nil {
		t.Fatal(err)
	}
	if err := state.SetFont(font); err != nil {
		t.Fatal(err)
	}
	descriptor := &DeviceNColorSpace{
		Colorants: []string{"Red", "Green", "Blue"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			return []float64{tints[0], tints[1], tints[2]}, nil
		},
	}
	recordVector := func() {
		t.Helper()
		state.NewPath()
		if err := state.MoveTo(0, 0); err != nil {
			t.Fatal(err)
		}
		if err := state.LineTo(1, 0); err != nil {
			t.Fatal(err)
		}
		if err := state.LineTo(1, 1); err != nil {
			t.Fatal(err)
		}
		if err := state.Fill(); err != nil {
			t.Fatalf("record vector fill: %v", err)
		}
	}
	recordImage := func() {
		t.Helper()
		if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
			1, 1, 8, Matrix{A: 1, D: 1},
			[]byte{0x20, 0x80, 0xe0}, 3, nil, false, descriptor,
		); err != nil {
			t.Fatalf("record DeviceN image paint: %v", err)
		}
	}
	recordText := func(value string) {
		t.Helper()
		if err := state.Show([]byte(value)); err != nil {
			t.Fatalf("record text %q: %v", value, err)
		}
	}

	if err := state.MoveTo(1, 8); err != nil {
		t.Fatal(err)
	}
	recordText("A")
	recordVector()
	recordImage()

	assertOrder := func(label string) uint64 {
		t.Helper()
		textOps := state.TextOperations()
		vectorOps := state.Operations()
		imageOps := state.ImageOperations()
		if len(textOps) != 1 || len(vectorOps) != 1 || len(imageOps) != 1 {
			t.Fatalf("%s snapshot counts = text:%d vector:%d image:%d; want 1 each",
				label, len(textOps), len(vectorOps), len(imageOps))
		}
		if !(textOps[0].Sequence < vectorOps[0].Sequence &&
			vectorOps[0].Sequence < imageOps[0].Sequence) {
			t.Fatalf("%s sequence order = text:%d vector:%d image:%d; want text < vector < image",
				label, textOps[0].Sequence, vectorOps[0].Sequence, imageOps[0].Sequence)
		}
		return imageOps[0].Sequence
	}
	beforeReset := assertOrder("before reset")

	state.ResetPaintOperations()
	recordText("B")
	recordVector()
	recordImage()
	afterReset := assertOrder("after reset")
	if afterReset <= beforeReset {
		t.Fatalf("post-reset image sequence = %d; want greater than pre-reset image sequence %d",
			afterReset, beforeReset)
	}
}

// Increment 5712 verifies TextOperations returns independent clipping geometry.
func TestDrawImageDataPartialDeviceNTextOperationSnapshotsAreDeepCopies(t *testing.T) {
	surface, err := raster.NewSurface(32, 16)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if err := state.RectClip(0, 0, 16, 16); err != nil {
		t.Fatalf("set text clip: %v", err)
	}
	font, err := NewFont("Helvetica", Matrix{A: 0.01, D: 0.01})
	if err != nil {
		t.Fatal(err)
	}
	if err := state.SetFont(font); err != nil {
		t.Fatal(err)
	}
	if err := state.MoveTo(1, 8); err != nil {
		t.Fatal(err)
	}
	if err := state.Show([]byte("A")); err != nil {
		t.Fatalf("record clipped text: %v", err)
	}

	first := state.TextOperations()
	if len(first) != 1 || len(first[0].ClipPaths) != 1 {
		t.Fatalf("initial text snapshot = %+v; want one operation with one clip", first)
	}
	points := first[0].ClipPaths[0].Path
	if len(points) == 0 || len(points[0].Points) == 0 {
		t.Fatalf("initial text clip has no path points: %+v", first[0].ClipPaths)
	}
	original := points[0].Points[0]
	originalText := first[0].Text
	originalEncoding := first[0].Encoding[65]
	originalOrigin := first[0].Origin
	originalMatrix := first[0].Matrix
	originalColor := first[0].Color
	originalEncodingSet := first[0].EncodingSet

	// Every mutable or value-bearing field in the returned operation is
	// detached from the state-owned snapshot.
	first[0].Text = "mutated"
	first[0].Encoding[65] = "mutated-encoding"
	first[0].Origin = Point{X: 999, Y: 999}
	first[0].Matrix = Matrix{A: 999, D: 999}
	first[0].Color = color.RGBA{R: 1, G: 2, B: 3, A: 4}
	first[0].EncodingSet = !originalEncodingSet
	first[0].ClipPaths[0].Path[0].Points[0] = Point{X: 999, Y: 999}

	second := state.TextOperations()
	if len(second) != 1 || len(second[0].ClipPaths) != 1 {
		t.Fatalf("text snapshot after caller mutation = %+v; want one clipped operation", second)
	}
	if got := second[0].ClipPaths[0].Path[0].Points[0]; got != original {
		t.Fatalf("stored text clip point changed through returned snapshot: %+v; want %+v", got, original)
	}
	if second[0].Text != originalText || second[0].Encoding[65] != originalEncoding ||
		second[0].Origin != originalOrigin || second[0].Matrix != originalMatrix ||
		second[0].Color != originalColor || second[0].EncodingSet != originalEncodingSet {
		t.Fatalf("stored text operation metadata changed through returned snapshot: %+v", second[0])
	}
}

// Increment 5714 verifies vector operation snapshots detach every nested
// geometry and dash-pattern slice from the State-owned paint record.
func TestDrawImageDataPartialDeviceNVectorOperationSnapshotsAreDeepCopies(t *testing.T) {
	surface, err := raster.NewSurface(32, 32)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if err := state.RectClip(0, 0, 24, 24); err != nil {
		t.Fatalf("set vector clip: %v", err)
	}
	if err := state.SetDash([]float64{2, 3, 5}, 1.5); err != nil {
		t.Fatalf("set dash pattern: %v", err)
	}
	if err := state.MoveTo(2, 3); err != nil {
		t.Fatal(err)
	}
	if err := state.CurveTo(4, 5, 6, 7, 8, 9); err != nil {
		t.Fatal(err)
	}
	if err := state.Stroke(); err != nil {
		t.Fatalf("stroke vector path: %v", err)
	}

	first := state.Operations()
	if len(first) != 1 || len(first[0].Path) != 1 || len(first[0].Path[0].Segments) != 1 ||
		len(first[0].DashArray) != 3 || len(first[0].ClipPaths) != 1 {
		t.Fatalf("initial vector snapshot = %+v; want cubic path, dash pattern, and clip", first)
	}
	originalPoint := first[0].Path[0].Points[0]
	originalSegment := first[0].Path[0].Segments[0]
	originalDash := append([]float64(nil), first[0].DashArray...)
	originalClipPoint := first[0].ClipPaths[0].Path[0].Points[0]

	first[0].Path[0].Points[0] = Point{X: 900, Y: 901}
	first[0].Path[0].Segments[0].Control1 = Point{X: 902, Y: 903}
	first[0].Path[0].Segments[0].Control2 = Point{X: 904, Y: 905}
	first[0].Path[0].Segments[0].End = Point{X: 906, Y: 907}
	first[0].DashArray[0] = 999
	first[0].ClipPaths[0].Path[0].Points[0] = Point{X: 908, Y: 909}

	second := state.Operations()
	if len(second) != 1 || len(second[0].Path) != 1 || len(second[0].Path[0].Segments) != 1 ||
		len(second[0].DashArray) != 3 || len(second[0].ClipPaths) != 1 {
		t.Fatalf("vector snapshot after caller mutation = %+v; want original operation", second)
	}
	if got := second[0].Path[0].Points[0]; got != originalPoint {
		t.Fatalf("stored vector point changed through returned snapshot: %+v; want %+v", got, originalPoint)
	}
	if got := second[0].Path[0].Segments[0]; got != originalSegment {
		t.Fatalf("stored vector segment changed through returned snapshot: %+v; want %+v", got, originalSegment)
	}
	for i, want := range originalDash {
		if got := second[0].DashArray[i]; got != want {
			t.Fatalf("stored dash entry %d changed through returned snapshot: %v; want %v", i, got, want)
		}
	}
	if got := second[0].ClipPaths[0].Path[0].Points[0]; got != originalClipPoint {
		t.Fatalf("stored vector clip point changed through returned snapshot: %+v; want %+v", got, originalClipPoint)
	}
}

// Increment 5715 verifies Path returns independent point and native-segment
// slices without changing the State's current path or current point.
func TestDrawImageDataPartialDeviceNPathSnapshotIsDeepCopy(t *testing.T) {
	surface, err := raster.NewSurface(32, 32)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if err := state.MoveTo(2, 3); err != nil {
		t.Fatal(err)
	}
	if err := state.CurveTo(4, 5, 6, 7, 8, 9); err != nil {
		t.Fatal(err)
	}
	if err := state.ClosePath(); err != nil {
		t.Fatal(err)
	}

	first := state.Path()
	if len(first) != 1 || len(first[0].Points) == 0 || len(first[0].Segments) != 1 ||
		first[0].Segments[0].Command != PathSegmentCubic || !first[0].Closed {
		t.Fatalf("initial path snapshot = %+v; want closed path with one cubic segment", first)
	}
	originalPoint := first[0].Points[0]
	originalSegments := append([]PathSegment(nil), first[0].Segments...)
	first[0].Points[0] = Point{X: 910, Y: 911}
	first[0].Segments[0].Control1 = Point{X: 912, Y: 913}
	first[0].Segments[0].Control2 = Point{X: 914, Y: 915}
	first[0].Segments[0].End = Point{X: 916, Y: 917}
	first[0].Closed = false

	second := state.Path()
	if len(second) != 1 || len(second[0].Segments) != len(originalSegments) || !second[0].Closed {
		t.Fatalf("path snapshot after caller mutation = %+v; want original closed path", second)
	}
	if got := second[0].Points[0]; got != originalPoint {
		t.Fatalf("stored path point changed through returned snapshot: %+v; want %+v", got, originalPoint)
	}
	for i, want := range originalSegments {
		if got := second[0].Segments[i]; got != want {
			t.Fatalf("stored path segment %d changed through returned snapshot: %+v; want %+v", i, got, want)
		}
	}
	if got, err := state.CurrentPoint(); err != nil || got != originalSegments[0].End {
		t.Fatalf("current point after snapshot mutation = %+v, %v; want %+v", got, err, originalSegments[0].End)
	}
}

// Increment 5717 verifies snapshot accessors are nil-safe and distinguish a
// nil State from an initialized State with no recorded paint or current path.
func TestDrawImageDataPartialDeviceNNilStateSnapshotAccessors(t *testing.T) {
	var nilState *State
	if nilState.Path() != nil {
		t.Fatal("nil State Path() must return nil")
	}
	if nilState.Operations() != nil {
		t.Fatal("nil State Operations() must return nil")
	}
	if nilState.TextOperations() != nil {
		t.Fatal("nil State TextOperations() must return nil")
	}
	if nilState.ImageOperations() != nil {
		t.Fatal("nil State ImageOperations() must return nil")
	}

	surface, err := raster.NewSurface(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if state.Path() == nil {
		t.Fatal("initialized empty State Path() must return an empty slice, not nil")
	}
	if state.Operations() == nil {
		t.Fatal("initialized empty State Operations() must return an empty slice, not nil")
	}
	if state.TextOperations() == nil {
		t.Fatal("initialized empty State TextOperations() must return an empty slice, not nil")
	}
	if state.ImageOperations() == nil {
		t.Fatal("initialized empty State ImageOperations() must return an empty slice, not nil")
	}
}


// Increment 5718 verifies partial DeviceN image decoding rejects bytes beyond
// the declared image extent before invoking the tint transform or painting.
func TestDrawImageDataPartialDeviceNRejectsExcessDataAtomically(t *testing.T) {
	surface, err := raster.NewSurface(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	original := color.RGBA{R: 19, G: 37, B: 73, A: 255}
	surface.RGBA().SetRGBA(0, 0, original)

	transformCalls := 0
	descriptor := &DeviceNColorSpace{
		Colorants: []string{"Cyan", "Magenta", "Yellow", "Black", "Orange"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			transformCalls++
			return []float64{tints[0], tints[1], tints[2]}, nil
		},
	}

	// A 1x1, five-channel, 8-bit image consumes exactly five bytes.
	// The sixth byte is outside the declared image data extent.
	err = state.DrawImageDataPartialWithDecodeAndInterpolation(
		1, 1, 8, Identity(), []byte{0, 0, 0, 0, 0, 0xff}, 5, nil, false, descriptor,
	)
	if !errors.Is(err, ErrInvalidImageData) {
		t.Fatalf("draw error = %v; want %v", err, ErrInvalidImageData)
	}
	if transformCalls != 0 {
		t.Fatalf("TintTransform calls = %d; want 0 for excess image data", transformCalls)
	}
	if got := surface.RGBA().RGBAAt(0, 0); got != original {
		t.Fatalf("surface pixel changed after excess image data: %+v; want %+v", got, original)
	}
	if got := len(state.ImageOperations()); got != 0 {
		t.Fatalf("image operations = %d; want none after excess image data", got)
	}
}


// Increment 5719 verifies the image decoder snapshots its DeviceN descriptor
// before calling user code that may mutate the caller-owned descriptor.
func TestDrawImageDataPartialDeviceNSnapshotsDescriptorBeforeTintTransform(t *testing.T) {
	surface, err := raster.NewSurface(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}

	calls := 0
	descriptor := &DeviceNColorSpace{
		Colorants: []string{"Orange", "Blue"},
		Alternate: DeviceNAlternateRGB,
	}
	descriptor.TintTransform = func(tints []float64) ([]float64, error) {
		calls++
		if len(tints) != 2 {
			t.Fatalf("TintTransform call %d received %d tints; want 2", calls, len(tints))
		}
		if calls == 1 {
			// Simulate caller-owned metadata mutation from inside a callback.
			descriptor.Colorants[0] = "Changed"
			descriptor.Colorants[1] = "Changed"
			descriptor.Alternate = DeviceNAlternateGray
			descriptor.TintTransform = func([]float64) ([]float64, error) {
				return []float64{0}, nil
			}
			return []float64{1, 0, 0}, nil
		}
		return []float64{0, 1, 0}, nil
	}

	if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
		2, 1, 8, Identity(), []byte{0xff, 0x00, 0x00, 0xff}, 2, nil, false, descriptor,
	); err != nil {
		t.Fatalf("draw DeviceN image with callback-mutated caller descriptor: %v", err)
	}
	if calls != 2 {
		t.Fatalf("TintTransform calls = %d; want 2 using the captured transform", calls)
	}
	want := []color.RGBA{
		{R: 255, A: 255},
		{G: 255, A: 255},
	}
	for x, expected := range want {
		if got := surface.RGBA().RGBAAt(x, 0); got != expected {
			t.Fatalf("surface pixel %d = %+v; want %+v after caller descriptor mutation", x, got, expected)
		}
	}
	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want 1", len(operations))
	}
	if operations[0].ColorSpace != ImageColorSpaceRGB {
		t.Fatalf("image operation color space = %v; want captured RGB alternate", operations[0].ColorSpace)
	}
}


// Increment 5720 verifies TintTransform cannot mutate the image bytes or
// Decode array used for subsequent pixels through caller-owned slice aliases.
func TestDrawImageDataPartialDeviceNSnapshotsInputSlicesBeforeTintTransform(t *testing.T) {
	surface, err := raster.NewSurface(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}

	data := []byte{0xff, 0x00, 0x00, 0xff}
	decode := []float64{0, 1, 0, 1}
	calls := 0
	descriptor := &DeviceNColorSpace{
		Colorants: []string{"Orange", "Blue"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			calls++
			if calls == 1 {
				// Mutate both caller-owned inputs while the first pixel is decoded.
				data[2], data[3] = 0, 0
				decode[2], decode[3] = 1, 1
			}
			return []float64{tints[0], tints[1], 0}, nil
		},
	}

	if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
		2, 1, 8, Identity(), data, 2, decode, false, descriptor,
	); err != nil {
		t.Fatalf("draw DeviceN image with callback-mutated input slices: %v", err)
	}
	if calls != 2 {
		t.Fatalf("TintTransform calls = %d; want 2", calls)
	}
	want := []color.RGBA{
		{R: 255, A: 255},
		{G: 255, A: 255},
	}
	for x, expected := range want {
		if got := surface.RGBA().RGBAAt(x, 0); got != expected {
			t.Fatalf("surface pixel %d = %+v; want %+v after caller input mutation", x, got, expected)
		}
	}
}


// TestDrawImageDataPartialDeviceNQuantizesIndependentFractionalDecodeChannels
// verifies that each DeviceN colorant uses its own fractional Decode pair
// before a multi-input TintTransform, at every supported packed sample depth.
func TestDrawImageDataPartialDeviceNQuantizesIndependentFractionalDecodeChannels(t *testing.T) {
	for _, bits := range []int{1, 2, 4, 8, 12} {
		t.Run(fmt.Sprintf("%d-bit", bits), func(t *testing.T) {
			maxSample := (1 << uint(bits)) - 1
			width := maxSample + 1
			data := make([]byte, (width*2*bits+7)/8)
			for x := 0; x < width; x++ {
				for channel := 0; channel < 2; channel++ {
					for bit := 0; bit < bits; bit++ {
						if x&(1<<uint(bits-1-bit)) == 0 {
							continue
						}
						offset := (x*2+channel)*bits + bit
						data[offset/8] |= byte(1 << uint(7-offset%8))
					}
				}
			}
			surface, err := raster.NewSurface(width, 1)
			if err != nil {
				t.Fatal(err)
			}
			state, err := NewState(surface)
			if err != nil {
				t.Fatal(err)
			}
			descriptor := &DeviceNColorSpace{
				Colorants: []string{"Orange", "Blue"},
				Alternate: DeviceNAlternateRGB,
				TintTransform: func(tints []float64) ([]float64, error) {
					return []float64{tints[0], tints[1], (tints[0] + tints[1]) / 2}, nil
				},
			}
			decode := []float64{1.0 / 20, 19.0 / 20, 17.0 / 20, 3.0 / 20}
			if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
				width, 1, bits, Identity(), data, 2, decode, false, descriptor,
			); err != nil {
				t.Fatalf("draw two-colorant DeviceN image: %v", err)
			}
			for sample := 0; sample <= maxSample; sample++ {
				numerator0 := 1*(maxSample-sample) + 19*sample
				numerator1 := 17*(maxSample-sample) + 3*sample
				denominator := 20 * maxSample
				quantize := func(numerator, denominator int) uint8 {
					return uint8((2*255*numerator + denominator) / (2 * denominator))
				}
				expected := color.RGBA{
					R: quantize(numerator0, denominator),
					G: quantize(numerator1, denominator),
					B: quantize(numerator0+numerator1, 2*denominator),
					A: 255,
				}
				if got := surface.RGBA().RGBAAt(sample, 0); got != expected {
					t.Errorf("sample %d/%d = %+v; want %+v", sample, maxSample, got, expected)
				}
			}
		})
	}
}


// Increment 5725 verifies the maximum supported DeviceN component count keeps
// packed sample boundaries, colorant ordering, and per-component Decode pairs
// independent at every supported image sample depth.
func TestDrawImageDataPartialDeviceNDecodesAllSixteenColorantsInOrder(t *testing.T) {
	for _, bits := range []int{1, 2, 4, 8, 12} {
		t.Run(fmt.Sprintf("%d-bit", bits), func(t *testing.T) {
			const channels = 16
			maxSample := (1 << uint(bits)) - 1
			data := make([]byte, (channels*bits+7)/8)
			decode := make([]float64, channels*2)
			wantTints := make([]float64, channels)
			colorants := make([]string, channels)
			for channel := 0; channel < channels; channel++ {
				colorants[channel] = fmt.Sprintf("Ink%02d", channel)
				sample := (channel*maxSample + (channels-1)/2) / (channels - 1)
				for bit := 0; bit < bits; bit++ {
					if sample&(1<<uint(bits-1-bit)) == 0 {
						continue
					}
					offset := channel*bits + bit
					data[offset/8] |= byte(1 << uint(7-offset%8))
				}
				low := float64(channel) / 32
				high := 1 - float64(channel)/40
				decode[channel*2], decode[channel*2+1] = low, high
				wantTints[channel] = math.Max(0, math.Min(1,
					low*(1-float64(sample)/float64(maxSample))+high*float64(sample)/float64(maxSample)))
			}

			surface, err := raster.NewSurface(1, 1)
			if err != nil {
				t.Fatal(err)
			}
			state, err := NewState(surface)
			if err != nil {
				t.Fatal(err)
			}
			calls := 0
			descriptor := &DeviceNColorSpace{
				Colorants: colorants,
				Alternate: DeviceNAlternateRGB,
				TintTransform: func(tints []float64) ([]float64, error) {
					calls++
					if len(tints) != channels {
						t.Fatalf("TintTransform received %d tints; want %d", len(tints), channels)
					}
					for i, want := range wantTints {
						if math.Abs(tints[i]-want) > 1e-12 {
							t.Errorf("tint %d = %.15g; want %.15g", i, tints[i], want)
						}
					}
					return []float64{0, 0, 0}, nil
				},
			}
			if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
				1, 1, bits, Identity(), data, channels, decode, false, descriptor,
			); err != nil {
				t.Fatalf("draw sixteen-colorant DeviceN image: %v", err)
			}
			if calls != 1 {
				t.Fatalf("TintTransform calls = %d; want 1", calls)
			}
			if got := surface.RGBA().RGBAAt(0, 0); got != (color.RGBA{A: 255}) {
				t.Fatalf("pixel = %+v; want opaque black", got)
			}
		})
	}
}


// Increment 5726 pairs the maximum-valid 16-colorant image case with the
// immediately invalid 17-colorant boundary. Descriptor validation must run
// before source reads or TintTransform execution, including at EOF.
func TestDrawImageDataPartialDeviceNRejectsSeventeenColorantsBeforeEOF(t *testing.T) {
	surface, err := raster.NewSurface(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}

	colorants := make([]string, 17)
	for i := range colorants {
		colorants[i] = fmt.Sprintf("Ink%02d", i)
	}
	transformCalls := 0
	descriptor := &DeviceNColorSpace{
		Colorants: colorants,
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			transformCalls++
			return []float64{0, 0, 0}, nil
		},
	}

	err = state.DrawImageDataPartialWithDecodeAndInterpolation(
		1, 1, 8, Identity(), nil, len(colorants), nil, false, descriptor,
	)
	if !errors.Is(err, ErrInvalidDeviceNColorants) {
		t.Fatalf("17-colorant image error = %v; want %v", err, ErrInvalidDeviceNColorants)
	}
	if transformCalls != 0 {
		t.Fatalf("TintTransform calls = %d; want 0 for invalid descriptor", transformCalls)
	}
	if got := len(state.ImageOperations()); got != 0 {
		t.Fatalf("image operations = %d; want 0 after descriptor rejection", got)
	}
	if got := surface.RGBA().RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("surface pixel = %+v; want unchanged transparent pixel", got)
	}
}

// Increment 5727 verifies repeated /None colorants retain their declared
// sample positions in a maximum-width DeviceN image TintTransform input.
func TestDrawImageDataPartialDeviceNRepeatedNoneColorantsPreserveImageTintPositions(t *testing.T) {
	const channels = 16
	colorants := make([]string, channels)
	data := make([]byte, channels)
	wantTints := make([]float64, channels)
	for i := 0; i < channels; i++ {
		data[i] = byte(11 + i*13)
		wantTints[i] = float64(data[i]) / 255
		colorants[i] = fmt.Sprintf("Ink%02d", i)
	}
	colorants[0] = "None"
	colorants[7] = "None"
	colorants[15] = "None"

	surface, err := raster.NewSurface(1, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}

	calls := 0
	descriptor := &DeviceNColorSpace{
		Colorants: colorants,
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			calls++
			if len(tints) != channels {
				t.Fatalf("TintTransform received %d tints; want %d declared positions", len(tints), channels)
			}
			for i, want := range wantTints {
				if math.Abs(tints[i]-want) > 1e-12 {
					t.Errorf("tint[%d] = %.15g; want %.15g (colorant %q)", i, tints[i], want, colorants[i])
				}
			}
			return []float64{tints[0], tints[7], tints[15]}, nil
		},
	}
	if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
		1, 1, 8, Identity(), data, channels, nil, false, descriptor,
	); err != nil {
		t.Fatalf("draw DeviceN image with repeated None colorants: %v", err)
	}
	if calls != 1 {
		t.Fatalf("TintTransform calls = %d; want 1", calls)
	}
	want := color.RGBA{
		R: uint8(math.Round(wantTints[0] * 255)),
		G: uint8(math.Round(wantTints[7] * 255)),
		B: uint8(math.Round(wantTints[15] * 255)),
		A: 255,
	}
	if got := surface.RGBA().RGBAAt(0, 0); got != want {
		t.Fatalf("repeated-None DeviceN pixel = %+v; want %+v", got, want)
	}
	if got := len(state.ImageOperations()); got != 1 {
		t.Fatalf("image operations = %d; want 1", got)
	}
}


// Increment 5728 verifies each DeviceN image TintTransform receives an
// isolated tint slice: callback mutation for one pixel must not affect the
// next pixel's decoded channel values.
func TestDrawImageDataPartialDeviceNTintTransformCannotMutateSubsequentImagePixels(t *testing.T) {
	surface, err := raster.NewSurface(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}

	data := []byte{64, 192, 128, 32}
	wantInputs := [][]float64{
		{64.0 / 255, 192.0 / 255},
		{128.0 / 255, 32.0 / 255},
	}
	calls := 0
	descriptor := &DeviceNColorSpace{
		Colorants: []string{"Orange", "Blue"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			if calls >= len(wantInputs) {
				t.Fatalf("TintTransform called more than %d times", len(wantInputs))
			}
			for channel, want := range wantInputs[calls] {
				if math.Abs(tints[channel]-want) > 1e-12 {
					t.Errorf("pixel %d tint[%d] = %.15g; want %.15g", calls, channel, tints[channel], want)
				}
			}
			calls++
			// Mutate the callback-owned slice. The decoder must retain its own
			// decoded values for the following pixel.
			tints[0], tints[1] = 1, 0
			return []float64{wantInputs[calls-1][0], wantInputs[calls-1][1], 0}, nil
		},
	}

	if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
		2, 1, 8, Identity(), data, 2, nil, false, descriptor,
	); err != nil {
		t.Fatalf("draw DeviceN image with mutating TintTransform: %v", err)
	}
	if calls != 2 {
		t.Fatalf("TintTransform calls = %d; want 2", calls)
	}
	wantPixels := []color.RGBA{
		{R: 64, G: 192, A: 255},
		{R: 128, G: 32, A: 255},
	}
	for x, want := range wantPixels {
		if got := surface.RGBA().RGBAAt(x, 0); got != want {
			t.Errorf("pixel %d = %+v; want %+v", x, got, want)
		}
	}
}

 
// Increment 5729 verifies the partial DeviceN image entry point snapshots
// caller-owned sample, Decode, and colorant slices before invoking callbacks.
func TestDrawImageDataPartialDeviceNCallbackCannotMutateCallerInputs(t *testing.T) {
	surface, err := raster.NewSurface(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}

	data := []byte{64, 192, 128, 32}
	decode := []float64{0, 1, 0, 1}
	colorants := []string{"Orange", "Blue"}
	calls := 0
	replacementTransformCalls := 0
	descriptor := &DeviceNColorSpace{
		Colorants: colorants,
		Alternate: DeviceNAlternateRGB,
	}
	descriptor.TintTransform = func(tints []float64) ([]float64, error) {
		calls++
		if calls == 1 {
			// Mutate every caller-owned input captured by this callback. The
			// image must continue using the descriptor and slices snapshotted
			// before the first callback is invoked.
			data[2], data[3] = 0, 0
			decode[0], decode[1], decode[2], decode[3] = 1, 1, 1, 1
			colorants[0], colorants[1] = "MutatedA", "MutatedB"
			descriptor.Alternate = DeviceNAlternateCMYK
			descriptor.TintTransform = func([]float64) ([]float64, error) {
				replacementTransformCalls++
				return []float64{1, 0, 1, 1}, nil
			}
		}
		return []float64{tints[0], tints[1], 0}, nil
	}
	if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
		2, 1, 8, Identity(), data, 2, decode, false, descriptor,
	); err != nil {
		t.Fatalf("draw partial DeviceN image: %v", err)
	}
	if calls != 2 {
		t.Fatalf("TintTransform calls = %d; want 2", calls)
	}
	if replacementTransformCalls != 0 {
		t.Fatalf("caller-replaced TintTransform calls = %d; want 0", replacementTransformCalls)
	}
	if descriptor.Alternate != DeviceNAlternateCMYK {
		t.Fatalf("caller descriptor alternate = %v; want callback mutation to CMYK", descriptor.Alternate)
	}
	wantPixels := []color.RGBA{
		{R: 64, G: 192, A: 255},
		{R: 128, G: 32, A: 255},
	}
	for x, want := range wantPixels {
		if got := surface.RGBA().RGBAAt(x, 0); got != want {
			t.Errorf("pixel %d = %+v; want %+v", x, got, want)
		}
	}
	if got, want := data, []byte{64, 192, 0, 0}; !reflect.DeepEqual(got, want) {
		t.Errorf("callback did not mutate caller data as intended: got %v, want %v", got, want)
	}
	if got, want := decode, []float64{1, 1, 1, 1}; !reflect.DeepEqual(got, want) {
		t.Errorf("callback did not mutate caller Decode as intended: got %v, want %v", got, want)
	}
	if got, want := colorants, []string{"MutatedA", "MutatedB"}; !reflect.DeepEqual(got, want) {
		t.Errorf("callback did not mutate caller colorants as intended: got %v, want %v", got, want)
	}
}



 // Increment 5732 verifies the complete DeviceN image entry point snapshots
 // caller-owned sample and Decode slices before invoking TintTransform.
func TestDrawDeviceNImageBitsCallbackCannotMutateCallerInputs(t *testing.T) {
	surface, err := raster.NewSurface(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}

	data := []byte{64, 192, 128, 32}
	decode := []float64{0, 1, 0, 1}
	calls := 0
	descriptor := DeviceNColorSpace{
		Colorants: []string{"Orange", "Blue"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			calls++
			if calls == 1 {
				// The callback closes over the caller's buffers. The second
				// pixel must still be decoded from the pre-callback snapshot.
				data[2], data[3] = 0, 0
				decode[0], decode[1], decode[2], decode[3] = 1, 1, 1, 1
			}
			return []float64{tints[0], tints[1], 0}, nil
		},
	}

	if err := state.DrawDeviceNImageBitsWithDecodeAndInterpolation(
		2, 1, 8, Identity(), data, decode, false, descriptor,
	); err != nil {
		t.Fatalf("draw DeviceN image with mutating TintTransform: %v", err)
	}
	if calls != 2 {
		t.Fatalf("TintTransform calls = %d; want 2", calls)
	}
	wantPixels := []color.RGBA{
		{R: 64, G: 192, A: 255},
		{R: 128, G: 32, A: 255},
	}
	for x, want := range wantPixels {
		if got := surface.RGBA().RGBAAt(x, 0); got != want {
			t.Errorf("pixel %d = %+v; want %+v", x, got, want)
		}
	}
	if got, want := data, []byte{64, 192, 0, 0}; !reflect.DeepEqual(got, want) {
		t.Errorf("callback did not mutate caller data as intended: got %v, want %v", got, want)
	}
	if got, want := decode, []float64{1, 1, 1, 1}; !reflect.DeepEqual(got, want) {
		t.Errorf("callback did not mutate caller Decode as intended: got %v, want %v", got, want)
	}
}


// Increment 5733 verifies an in-flight DeviceN image retains its original
// clipping region when TintTransform changes the graphics state's clip.
func TestDrawDeviceNImageBitsCallbackCannotChangeImageClip(t *testing.T) {
	surface, err := raster.NewSurface(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if err := state.RectClip(0, 0, 1, 1); err != nil {
		t.Fatalf("set initial image clip: %v", err)
	}

	calls := 0
	descriptor := DeviceNColorSpace{
		Colorants: []string{"Orange", "Blue"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			calls++
			if calls == 1 {
				if err := state.InitClip(); err != nil {
					return nil, err
				}
			}
			return []float64{tints[0], tints[1], 0}, nil
		},
	}
	if err := state.DrawDeviceNImageBitsWithDecodeAndInterpolation(
		2, 1, 8, Identity(), []byte{64, 192, 128, 32}, nil, false, descriptor,
	); err != nil {
		t.Fatalf("draw DeviceN image while callback resets clip: %v", err)
	}
	if calls != 2 {
		t.Fatalf("TintTransform calls = %d; want 2", calls)
	}
	if got, want := surface.RGBA().RGBAAt(0, 0), (color.RGBA{R: 64, G: 192, A: 255}); got != want {
		t.Errorf("pixel inside captured clip = %+v; want %+v", got, want)
	}
	if got, want := surface.RGBA().RGBAAt(1, 0), (color.RGBA{}); got != want {
		t.Errorf("pixel outside captured clip = %+v; want transparent %+v", got, want)
	}
	operations := state.ImageOperations()
	if len(operations) != 1 || len(operations[0].ClipPaths) != 1 {
		t.Fatalf("image clip snapshot = %#v; want one captured clip region", operations)
	}
}

// Increment 5733 also covers the partial-data ImageType 1 entry point:
// its TintTransform must not replace the clip captured for the current image.
func TestDrawImageDataPartialDeviceNCallbackCannotChangeImageClip(t *testing.T) {
	surface, err := raster.NewSurface(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	if err := state.RectClip(0, 0, 1, 1); err != nil {
		t.Fatalf("set initial image clip: %v", err)
	}

	calls := 0
	descriptor := &DeviceNColorSpace{
		Colorants: []string{"Orange", "Blue"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			calls++
			if calls == 1 {
				if err := state.InitClip(); err != nil {
					return nil, err
				}
			}
			return []float64{tints[0], tints[1], 0}, nil
		},
	}
	if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
		2, 1, 8, Identity(), []byte{64, 192, 128, 32}, 2, nil, false, descriptor,
	); err != nil {
		t.Fatalf("draw partial DeviceN image while callback resets clip: %v", err)
	}
	if calls != 2 {
		t.Fatalf("TintTransform calls = %d; want 2", calls)
	}
	if got, want := surface.RGBA().RGBAAt(0, 0), (color.RGBA{R: 64, G: 192, A: 255}); got != want {
		t.Errorf("pixel inside captured clip = %+v; want %+v", got, want)
	}
	if got, want := surface.RGBA().RGBAAt(1, 0), (color.RGBA{}); got != want {
		t.Errorf("pixel outside captured clip = %+v; want transparent %+v", got, want)
	}
	operations := state.ImageOperations()
	if len(operations) != 1 || len(operations[0].ClipPaths) != 1 {
		t.Fatalf("partial image clip snapshot = %#v; want one captured clip region", operations)
	}
}

// Increment 5734 verifies an in-flight DeviceN image retains the CTM
// captured before TintTransform callbacks mutate the graphics state.
func TestDrawDeviceNImageBitsCallbackCannotChangeImageCTM(t *testing.T) {
	surface, err := raster.NewSurface(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}

	calls := 0
	descriptor := DeviceNColorSpace{
		Colorants: []string{"Orange", "Blue"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			calls++
			if calls == 1 {
				if err := state.SetCTM(Matrix{A: 1, D: 1, TX: 1}); err != nil {
					return nil, err
				}
			}
			return []float64{tints[0], tints[1], 0}, nil
		},
	}
	if err := state.DrawDeviceNImageBitsWithDecodeAndInterpolation(
		2, 1, 8, Identity(), []byte{64, 192, 128, 32}, nil, false, descriptor,
	); err != nil {
		t.Fatalf("draw DeviceN image while callback changes CTM: %v", err)
	}
	if calls != 2 {
		t.Fatalf("TintTransform calls = %d; want 2", calls)
	}
	wantPixels := []color.RGBA{
		{R: 64, G: 192, A: 255},
		{R: 128, G: 32, A: 255},
	}
	for x, want := range wantPixels {
		if got := surface.RGBA().RGBAAt(x, 0); got != want {
			t.Errorf("pixel %d = %+v; want %+v using captured CTM", x, got, want)
		}
	}
	operations := state.ImageOperations()
	if len(operations) != 1 || operations[0].Matrix != Identity() {
		t.Fatalf("image matrix snapshot = %+v; want identity", operations)
	}
	if got, want := state.CTM(), (Matrix{A: 1, D: 1, TX: 1}); got != want {
		t.Errorf("current CTM = %+v; want callback's translated CTM %+v", got, want)
	}
}

// Increment 5735 verifies a partial ImageType 1 DeviceN image retains
// its CTM when TintTransform callbacks mutate the live graphics state.
func TestDrawImageDataPartialDeviceNCallbackCannotChangeImageCTM(t *testing.T) {
	surface, err := raster.NewSurface(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}

	calls := 0
	descriptor := &DeviceNColorSpace{
		Colorants: []string{"Orange", "Blue"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			calls++
			if calls == 1 {
				if err := state.SetCTM(Matrix{A: 1, D: 1, TX: 1}); err != nil {
					return nil, err
				}
			}
			return []float64{tints[0], tints[1], 0}, nil
		},
	}
	if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
		2, 1, 8, Identity(), []byte{64, 192, 128, 32}, 2, nil, false, descriptor,
	); err != nil {
		t.Fatalf("draw partial DeviceN image while callback changes CTM: %v", err)
	}
	if calls != 2 {
		t.Fatalf("TintTransform calls = %d; want 2", calls)
	}
	wantPixels := []color.RGBA{
		{R: 64, G: 192, A: 255},
		{R: 128, G: 32, A: 255},
	}
	for x, want := range wantPixels {
		if got := surface.RGBA().RGBAAt(x, 0); got != want {
			t.Errorf("pixel %d = %+v; want %+v using captured CTM", x, got, want)
		}
	}
	operations := state.ImageOperations()
	if len(operations) != 1 || operations[0].Matrix != Identity() {
		t.Fatalf("partial image matrix snapshot = %+v; want identity", operations)
	}
	if got, want := state.CTM(), (Matrix{A: 1, D: 1, TX: 1}); got != want {
		t.Errorf("current CTM = %+v; want callback's translated CTM %+v", got, want)
	}
}

// Increment 5731 verifies an in-flight partial DeviceN image keeps its
// captured descriptor even when TintTransform changes the graphics state's
// current DeviceN color space.
func TestDrawImageDataPartialDeviceNCallbackCannotChangeCurrentColorSpace(t *testing.T) {
	surface, err := raster.NewSurface(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}

	originalCalls := 0
	replacementCalls := 0
	replacementTransform := func(tints []float64) ([]float64, error) {
		replacementCalls++
		return []float64{1, 0, 1}, nil
	}
	descriptor := &DeviceNColorSpace{
		Colorants: []string{"Orange", "Blue"},
		Alternate: DeviceNAlternateRGB,
	}
	descriptor.TintTransform = func(tints []float64) ([]float64, error) {
		originalCalls++
		if originalCalls == 1 {
			if err := state.SetDeviceNColorSpace(
				[]string{"Replacement"}, DeviceNAlternateRGB, replacementTransform,
			); err != nil {
				return nil, err
			}
		}
		return []float64{tints[0], tints[1], 0}, nil
	}

	if err := state.DrawImageDataPartialWithDecodeAndInterpolation(
		2, 1, 8, Identity(), []byte{64, 192, 128, 32}, 2, nil, false, descriptor,
	); err != nil {
		t.Fatalf("draw partial DeviceN image while callback changes current color space: %v", err)
	}
	if originalCalls != 2 {
		t.Fatalf("captured TintTransform calls = %d; want 2", originalCalls)
	}
	if replacementCalls != 1 {
		t.Fatalf("replacement TintTransform calls = %d; want 1 initial-color evaluation", replacementCalls)
	}

	current, ok := state.CurrentDeviceNColorSpace()
	if !ok {
		t.Fatal("replacement DeviceN color space was not selected")
	}
	if !reflect.DeepEqual(current.Colorants, []string{"Replacement"}) {
		t.Fatalf("current colorants = %v; want [Replacement]", current.Colorants)
	}
	if current.Alternate != DeviceNAlternateRGB {
		t.Fatalf("current alternate = %v; want RGB", current.Alternate)
	}

	wantPixels := []color.RGBA{
		{R: 64, G: 192, A: 255},
		{R: 128, G: 32, A: 255},
	}
	for x, want := range wantPixels {
		if got := surface.RGBA().RGBAAt(x, 0); got != want {
			t.Errorf("pixel %d = %+v; want %+v", x, got, want)
		}
	}
}

// Increment 5740 verifies per-row padding in complete packed DeviceN images
// with an odd-width, five-colorant, 12-bit source.
func TestDrawDeviceNImageBitsFiveColorant12BitRowsKeepPadding(t *testing.T) {
	surface, err := raster.NewSurface(1, 2)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}

	// Five 12-bit components occupy 60 bits; each scanline is padded to
	// eight bytes, so the second row must begin after four padding bits.
	data := make([]byte, 16)
	for row, sample := range []uint16{0x0fff, 0} {
		bitOffset := row*8 + 4*12
		for bit := 0; bit < 12; bit++ {
			if sample&(1<<uint(11-bit)) == 0 {
				continue
			}
			position := bitOffset + bit
			data[position/8] |= byte(1 << uint(7-position%8))
		}
	}
	calls := 0
	descriptor := DeviceNColorSpace{
		Colorants: []string{"Cyan", "Magenta", "Yellow", "Black", "Orange"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			calls++
			if len(tints) != 5 {
				t.Fatalf("TintTransform received %d tints; want 5", len(tints))
			}
			return []float64{tints[4], 1 - tints[4], 0}, nil
		},
	}
	if err := state.DrawDeviceNImageBitsWithDecodeAndInterpolation(
		1, 2, 12, Identity(), data, nil, false, descriptor,
	); err != nil {
		t.Fatalf("draw complete two-row five-colorant 12-bit DeviceN image: %v", err)
	}
	if calls != 2 {
		t.Fatalf("TintTransform calls = %d; want 2", calls)
	}
	want := []color.RGBA{{R: 255, A: 255}, {G: 255, A: 255}}
	for y, expected := range want {
		if got := surface.RGBA().RGBAAt(0, y); got != expected {
			t.Errorf("12-bit DeviceN pixel at row %d = %+v; want %+v", y, got, expected)
		}
	}
	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want 1", len(operations))
	}
	for y, expected := range want {
		if got := operations[0].Pixels.RGBAAt(0, y); got != expected {
			t.Errorf("image snapshot pixel at row %d = %+v; want %+v", y, got, expected)
		}
	}
}

// Increment 5739 verifies malformed complete packed DeviceN inputs are
// rejected before TintTransform execution or destination mutation.
func TestDrawDeviceNImageBitsInvalidInputIsAtomic(t *testing.T) {
	tests := []struct {
		name string
		bits int
		data []byte
		decode []float64
		wantErr error
	}{
		{name: "8-bit short data", bits: 8, data: nil, wantErr: ErrInvalidImageData},
		{name: "8-bit excess data", bits: 8, data: []byte{0x80, 0x00}, wantErr: ErrInvalidImageData},
		{name: "12-bit short data", bits: 12, data: []byte{0x08}, wantErr: ErrInvalidImageData},
		{name: "12-bit excess data", bits: 12, data: []byte{0x08, 0x00, 0x00}, wantErr: ErrInvalidImageData},
		{name: "invalid Decode length", bits: 8, data: []byte{0x80}, decode: []float64{0, 1, 0, 1}, wantErr: ErrInvalidImageDecode},
		{name: "non-finite Decode", bits: 8, data: []byte{0x80}, decode: []float64{0, math.NaN()}, wantErr: ErrInvalidImageDecode},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			surface, err := raster.NewSurface(1, 1)
			if err != nil {
				t.Fatal(err)
			}
			state, err := NewState(surface)
			if err != nil {
				t.Fatal(err)
			}
			original := color.RGBA{R: 29, G: 47, B: 83, A: 255}
			surface.RGBA().SetRGBA(0, 0, original)
			calls := 0
			descriptor := DeviceNColorSpace{
				Colorants: []string{"Spot"},
				Alternate: DeviceNAlternateRGB,
				TintTransform: func([]float64) ([]float64, error) {
					calls++
					return []float64{0.25, 0.5, 0.75}, nil
				},
			}
			err = state.DrawDeviceNImageBitsWithDecodeAndInterpolation(
				1, 1, test.bits, Matrix{A: 1, D: 1},
				test.data, test.decode, true, descriptor,
			)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("draw error = %v; want %v", err, test.wantErr)
			}
			if calls != 0 {
				t.Fatalf("TintTransform calls = %d; want 0 for invalid input", calls)
			}
			if got := surface.RGBA().RGBAAt(0, 0); got != original {
				t.Errorf("destination pixel = %+v; want unchanged %+v", got, original)
			}
			if operations := state.ImageOperations(); len(operations) != 0 {
				t.Errorf("image operations = %d; want none for invalid input", len(operations))
			}
		})
	}
}

// Increment 5738 covers interpolation through the complete packed DeviceN
// image entry point for every supported alternate color space.
func TestDrawDeviceNImageBitsInterpolatesConvertedAlternatePixels(t *testing.T) {
	tests := []struct {
		name      string
		alternate DeviceNAlternateSpace
		transform DeviceNTintTransform
		want      []color.RGBA
	}{
		{
			name: "RGB", alternate: DeviceNAlternateRGB,
			transform: func(tints []float64) ([]float64, error) {
				return []float64{tints[0], 0, 0}, nil
			},
			want: []color.RGBA{
				{A: 255},
				{R: 64, A: 255},
				{R: 191, A: 255},
				{R: 255, A: 255},
			},
		},
		{
			name: "Gray", alternate: DeviceNAlternateGray,
			transform: func(tints []float64) ([]float64, error) {
				return []float64{tints[0]}, nil
			},
			want: []color.RGBA{
				{A: 255},
				{R: 64, G: 64, B: 64, A: 255},
				{R: 191, G: 191, B: 191, A: 255},
				{R: 255, G: 255, B: 255, A: 255},
			},
		},
		{
			name: "CMYK", alternate: DeviceNAlternateCMYK,
			transform: func(tints []float64) ([]float64, error) {
				return []float64{tints[0], 0, 0, 0}, nil
			},
			want: []color.RGBA{
				{R: 255, G: 255, B: 255, A: 255},
				{R: 191, G: 255, B: 255, A: 255},
				{R: 64, G: 255, B: 255, A: 255},
				{G: 255, B: 255, A: 255},
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			for _, sample := range []struct {
				name string
				bits int
				data []byte
			}{
				{name: "8-bit", bits: 8, data: []byte{0, 0xff}},
				{name: "12-bit", bits: 12, data: []byte{0x00, 0x0f, 0xff}},
			} {
				t.Run(sample.name, func(t *testing.T) {
					surface, err := raster.NewSurface(4, 1)
					if err != nil {
						t.Fatal(err)
					}
					state, err := NewState(surface)
					if err != nil {
						t.Fatal(err)
					}
					calls := 0
					descriptor := DeviceNColorSpace{
						Colorants: []string{"Process"},
						Alternate: test.alternate,
						TintTransform: func(tints []float64) ([]float64, error) {
							calls++
							return test.transform(tints)
						},
					}
					if err := state.DrawDeviceNImageBitsWithDecodeAndInterpolation(
						2, 1, sample.bits, Matrix{A: 0.5, D: 1},
						sample.data, nil, true, descriptor,
					); err != nil {
						t.Fatalf("draw interpolated complete %s DeviceN image: %v", test.name, err)
					}
					if calls != 2 {
						t.Fatalf("TintTransform calls = %d; want once per source pixel (2)", calls)
					}
					for x, want := range test.want {
						if got := surface.RGBA().RGBAAt(x, 0); got != want {
							t.Errorf("interpolated %s surface pixel %d = %+v; want %+v", test.name, x, got, want)
						}
					}
					operations := state.ImageOperations()
					if len(operations) != 1 {
						t.Fatalf("image operations = %d; want 1", len(operations))
					}
					op := operations[0]
					if !op.Interpolate || op.ColorSpace != ImageColorSpaceRGB {
						t.Fatalf("image operation metadata = %+v; want interpolated RGB snapshot", op)
					}
					for x, want := range []color.RGBA{test.want[0], test.want[3]} {
						if got := op.Pixels.RGBAAt(x, 0); got != want {
							t.Errorf("source snapshot pixel %d = %+v; want %+v", x, got, want)
						}
					}
				})
			}
		})
	}
}


// Increment 5747 extends complete packed DeviceN row-padding coverage to
// multi-pixel rows whose 12-bit samples require four independent pad bits.
func TestDrawDeviceNImageBitsFiveColorant12BitMultiPixelRowsKeepPadding(t *testing.T) {
	const width, height, colorants, bits = 3, 2, 5, 12
	const rowBytes = (width * colorants * bits + 7) / 8
	data := make([]byte, rowBytes*height)
	want := [][]color.RGBA{
		{{R: 255, A: 255}, {G: 255, A: 255}, {R: 255, A: 255}},
		{{G: 255, A: 255}, {R: 255, A: 255}, {G: 255, A: 255}},
	}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			orange := uint16(0)
			if want[y][x].R == 255 {
				orange = 0x0fff
			}
			for channel := 0; channel < colorants; channel++ {
				sample := uint16(0)
				if channel == colorants-1 {
					sample = orange
				}
				for bit := 0; bit < bits; bit++ {
					if sample&(1<<uint(bits-1-bit)) == 0 {
						continue
					}
					bitOffset := y*rowBytes*8 + x*colorants*bits + channel*bits + bit
					data[bitOffset/8] |= byte(1 << uint(7-bitOffset%8))
				}
			}
		}
	}

	surface, err := raster.NewSurface(width, height)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	descriptor := DeviceNColorSpace{
		Colorants: []string{"Cyan", "Magenta", "Yellow", "Black", "Orange"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			calls++
			if len(tints) != colorants {
				t.Fatalf("TintTransform received %d components; want %d", len(tints), colorants)
			}
			return []float64{tints[4], 1 - tints[4], 0}, nil
		},
	}
	if err := state.DrawDeviceNImageBitsWithDecodeAndInterpolation(
		width, height, bits, Identity(), data, nil, false, descriptor,
	); err != nil {
		t.Fatalf("draw complete multi-pixel five-colorant 12-bit DeviceN image: %v", err)
	}
	if calls != width*height {
		t.Fatalf("TintTransform calls = %d; want %d", calls, width*height)
	}
	for y := 0; y < height; y++ {
		for x, expected := range want[y] {
			if got := surface.RGBA().RGBAAt(x, y); got != expected {
				t.Errorf("surface pixel (%d,%d) = %+v; want %+v", x, y, got, expected)
			}
		}
	}
	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want 1", len(operations))
	}
	for y := 0; y < height; y++ {
		for x, expected := range want[y] {
			if got := operations[0].Pixels.RGBAAt(x, y); got != expected {
				t.Errorf("image snapshot pixel (%d,%d) = %+v; want %+v", x, y, got, expected)
			}
		}
	}
}


// Increment 5748 combines odd-width packed row padding with a non-default
// Decode interval on the fifth DeviceN tint component.
func TestDrawDeviceNImageBitsFiveColorant12BitMultiPixelRowsApplyDecode(t *testing.T) {
	const width, height, colorants, bits = 3, 2, 5, 12
	const rowBytes = (width * colorants * bits + 7) / 8
	data := make([]byte, rowBytes*height)
	want := [][]color.RGBA{
		{{R: 64, G: 191, A: 255}, {R: 191, G: 64, A: 255}, {R: 64, G: 191, A: 255}},
		{{R: 191, G: 64, A: 255}, {R: 64, G: 191, A: 255}, {R: 191, G: 64, A: 255}},
	}
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			sample := uint16(0)
			if want[y][x].R == 191 {
				sample = 0x0fff
			}
			for bit := 0; bit < bits; bit++ {
				if sample&(1<<uint(bits-1-bit)) == 0 {
					continue
				}
				bitOffset := y*rowBytes*8 + x*colorants*bits + (colorants-1)*bits + bit
				data[bitOffset/8] |= byte(1 << uint(7-bitOffset%8))
			}
		}
	}

	surface, err := raster.NewSurface(width, height)
	if err != nil {
		t.Fatal(err)
	}
	state, err := NewState(surface)
	if err != nil {
		t.Fatal(err)
	}
	calls := 0
	descriptor := DeviceNColorSpace{
		Colorants: []string{"Cyan", "Magenta", "Yellow", "Black", "Orange"},
		Alternate: DeviceNAlternateRGB,
		TintTransform: func(tints []float64) ([]float64, error) {
			calls++
			if len(tints) != colorants {
				t.Fatalf("TintTransform received %d components; want %d", len(tints), colorants)
			}
			return []float64{tints[4], 1 - tints[4], 0}, nil
		},
	}
	decode := []float64{0, 1, 0, 1, 0, 1, 0, 1, 0.25, 0.75}
	if err := state.DrawDeviceNImageBitsWithDecodeAndInterpolation(
		width, height, bits, Identity(), data, decode, false, descriptor,
	); err != nil {
		t.Fatalf("draw multi-pixel five-colorant 12-bit DeviceN image with non-default Decode: %v", err)
	}
	if calls != width*height {
		t.Fatalf("TintTransform calls = %d; want %d", calls, width*height)
	}
	for y := 0; y < height; y++ {
		for x, expected := range want[y] {
			if got := surface.RGBA().RGBAAt(x, y); got != expected {
				t.Errorf("surface pixel (%d,%d) = %+v; want %+v", x, y, got, expected)
			}
		}
	}
	operations := state.ImageOperations()
	if len(operations) != 1 {
		t.Fatalf("image operations = %d; want 1", len(operations))
	}
	for y := 0; y < height; y++ {
		for x, expected := range want[y] {
			if got := operations[0].Pixels.RGBAAt(x, y); got != expected {
				t.Errorf("image snapshot pixel (%d,%d) = %+v; want %+v", x, y, got, expected)
			}
		}
	}
}
