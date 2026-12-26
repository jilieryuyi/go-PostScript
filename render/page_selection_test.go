package render

import (
	"bytes"
	"fmt"
	"image/color"
	"testing"
)

// Selected pages must retain the full-document device sampling lattice even
// when explicit output dimensions force page-local resampling. Solid fills
// alone can hide a one-pixel crop or sampling-phase regression, so each page
// contains narrow, fractional-origin geometry with several color transitions.
func TestSelectedRasterPagesMatchFullRenderWithExplicitDimensions(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%HiResBoundingBox: 0 0 10 10
%%EndComments
%%Page: fractional-one 1
%%PageHiResBoundingBox: -2.25 -1.5 7.25 8.5
1 0 0 setrgbcolor -2.1 -1.3 4.45 9.5 rectfill
0 0 0 setrgbcolor 0.15 -1.2 0.5 9.3 rectfill
0 1 0 setrgbcolor 3.1 2.2 3.8 5.6 rectfill
0 0 1 setrgbcolor -1.7 6.35 8.8 0.45 rectfill
showpage
%%Page: fractional-two 2
%%PageHiResBoundingBox: 20.5 30.25 35.75 40.5
0 0 1 setrgbcolor 20.6 30.35 7.1 9.9 rectfill
1 1 0 setrgbcolor 21.15 30.4 0.55 9.8 rectfill
1 0 1 setrgbcolor 27.3 33.2 7.9 2.7 rectfill
0 1 1 setrgbcolor 22.2 39.1 12.8 0.35 rectfill
showpage
%%EOF
`)

	options := []struct {
		name string
		opts Options
	}{
		{name: "higher_dpi", opts: Options{DPI: 144}},
		{name: "fixed_width", opts: Options{Width: 64}},
		{name: "fixed_height", opts: Options{Height: 48}},
		{name: "fixed_width_and_height", opts: Options{Width: 64, Height: 48}},
	}

	for _, test := range options {
		t.Run(test.name, func(t *testing.T) {
			fullPNG, _, err := RenderPNGPages(source, test.opts)
			if err != nil {
				t.Fatalf("RenderPNGPages: %v", err)
			}
			fullJPEG, _, err := RenderJPEGPages(source, 95, color.White, test.opts)
			if err != nil {
				t.Fatalf("RenderJPEGPages: %v", err)
			}
			if len(fullPNG) != 2 || len(fullJPEG) != 2 {
				t.Fatalf("full page counts: PNG=%d JPEG=%d; want 2 each", len(fullPNG), len(fullJPEG))
			}

			for page := 1; page <= 2; page++ {
				t.Run(fmt.Sprintf("page_%d", page), func(t *testing.T) {
					selection := fmt.Sprint(page)
					selectedPNG, _, err := RenderPNGPageSelection(source, test.opts, selection)
					if err != nil {
						t.Fatalf("RenderPNGPageSelection(%s): %v", selection, err)
					}
					if len(selectedPNG) != 1 || !bytes.Equal(selectedPNG[0], fullPNG[page-1]) {
						t.Fatalf("selected PNG page %d differs from full-render output with %s", page, test.name)
					}

					selectedJPEG, _, err := RenderJPEGPageSelection(source, 95, color.White, test.opts, selection)
					if err != nil {
						t.Fatalf("RenderJPEGPageSelection(%s): %v", selection, err)
					}
					if len(selectedJPEG) != 1 || !bytes.Equal(selectedJPEG[0], fullJPEG[page-1]) {
						t.Fatalf("selected JPEG page %d differs from full-render output with %s", page, test.name)
					}
				})
			}
		})
	}
}

 
// Selected raster output must include a final page that is delivered only when
// the interpreter exits, after earlier pages have already called showpage.
func TestSelectedRasterPagesMatchFullRenderWithFinalUndeliveredPage(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 40 30
%%EndComments
%%Page: delivered 1
1 0 0 setrgbcolor
newpath 4 4 moveto 16 4 lineto 16 16 lineto 4 16 lineto closepath fill
showpage
%%Page: final 2
0 0 1 setrgbcolor
newpath 22 8 moveto 36 8 lineto 36 24 lineto 22 24 lineto closepath fill
%%EOF
`)
	options := Options{Width: 80, Height: 60}

	fullPNG, pngInfo, err := RenderPNGPages(source, options)
	if err != nil {
		t.Fatalf("RenderPNGPages: %v", err)
	}
	fullJPEG, jpegInfo, err := RenderJPEGPages(source, 95, color.White, options)
	if err != nil {
		t.Fatalf("RenderJPEGPages: %v", err)
	}
	if len(fullPNG) != 2 || pngInfo.Pages != 2 || len(fullJPEG) != 2 || jpegInfo.Pages != 2 {
		t.Fatalf("full raster page counts: PNG=%d/%d JPEG=%d/%d; want 2 each", len(fullPNG), pngInfo.Pages, len(fullJPEG), jpegInfo.Pages)
	}

	for _, selection := range []string{"1", "2", "2,1"} {
		t.Run(selection, func(t *testing.T) {
			indices := []int{0}
			switch selection {
			case "2":
				indices = []int{1}
			case "2,1":
				indices = []int{1, 0}
			}
			selectedPNG, info, err := RenderPNGPageSelection(source, options, selection)
			if err != nil {
				t.Fatalf("RenderPNGPageSelection(%s): %v", selection, err)
			}
			if len(selectedPNG) != len(indices) || info.Pages != len(indices) {
				t.Fatalf("selected PNG pages = %d, info.Pages = %d; want %d", len(selectedPNG), info.Pages, len(indices))
			}
			selectedJPEG, jpegInfo, err := RenderJPEGPageSelection(source, 95, color.White, options, selection)
			if err != nil {
				t.Fatalf("RenderJPEGPageSelection(%s): %v", selection, err)
			}
			if len(selectedJPEG) != len(indices) || jpegInfo.Pages != len(indices) {
				t.Fatalf("selected JPEG pages = %d, info.Pages = %d; want %d", len(selectedJPEG), jpegInfo.Pages, len(indices))
			}
			for outputIndex, sourceIndex := range indices {
				if !bytes.Equal(selectedPNG[outputIndex], fullPNG[sourceIndex]) {
					t.Errorf("selected PNG output page %d does not match full-render page %d", outputIndex+1, sourceIndex+1)
				}
				if !bytes.Equal(selectedJPEG[outputIndex], fullJPEG[sourceIndex]) {
					t.Errorf("selected JPEG output page %d does not match full-render page %d", outputIndex+1, sourceIndex+1)
				}
			}
		})
	}
}

func finalUndeliveredSelectionFixture() []byte {
	return []byte(`%!PS-Adobe-3.0
%%Pages: 2
%%BoundingBox: 0 0 40 30
%%EndComments
%%Page: delivered 1
1 0 0 setrgbcolor
newpath 4 4 moveto 16 4 lineto 16 16 lineto 4 16 lineto closepath fill
showpage
%%Page: final 2
0 0 1 setrgbcolor
newpath 22 8 moveto 36 8 lineto 36 24 lineto 22 24 lineto closepath fill
%%EOF
`)
}

// Floating-point reconstruction of an integer device edge must not expand
// the crop by one pixel; genuinely fractional edges still round outward.
func TestRasterPixelEdgesSnapOnlyFloatingPointNoise(t *testing.T) {
	if got := rasterPixelFloor(10.000000000000002); got != 10 {
		t.Fatalf("rasterPixelFloor(integer noise) = %d; want 10", got)
	}
	if got := rasterPixelCeil(10.000000000000002); got != 10 {
		t.Fatalf("rasterPixelCeil(integer noise) = %d; want 10", got)
	}
	if got, err := scaledRasterDimension(10.000000000000002); err != nil || got != 10 {
		t.Fatalf("scaledRasterDimension(integer noise) = %d, %v; want 10, nil", got, err)
	}
	if got, err := scaledRasterDimension(10.25); err != nil || got != 11 {
		t.Fatalf("scaledRasterDimension(fraction) = %d, %v; want 11, nil", got, err)
	}
	if got := rasterPixelFloor(10.25); got != 10 {
		t.Fatalf("rasterPixelFloor(fraction) = %d; want 10", got)
	}
	if got := rasterPixelCeil(10.25); got != 11 {
		t.Fatalf("rasterPixelCeil(fraction) = %d; want 11", got)
	}
	if got := rasterPixelFloor(1e9 + 0.5); got != 1e9 {
		t.Fatalf("rasterPixelFloor(large fraction) = %d; want 1000000000", got)
	}
	if got := rasterPixelCeil(1e9 + 0.5); got != 1e9+1 {
		t.Fatalf("rasterPixelCeil(large fraction) = %d; want 1000000001", got)
	}
}
