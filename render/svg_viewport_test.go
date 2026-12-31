package render

import (
	"errors"
	"math"
	"testing"

	"github.com/jilieryuyi/go-PostScript/document"
)

func TestSVGPageViewportPreservesFractionalPageGeometry(t *testing.T) {
	pageBounds := document.Box{
		LLX: -10.125,
		LLY: 2.25,
		URX: 89.625,
		URY: 102.75,
	}

	width, height, err := svgPageViewport(document.Info{}, 0, Options{}, pageBounds)
	if err != nil {
		t.Fatalf("svgPageViewport() error = %v", err)
	}

	if want := 99.75; math.Abs(width-want) > 1e-12 {
		t.Errorf("SVG viewport width = %.12f; want %.12f", width, want)
	}
	if want := 100.5; math.Abs(height-want) > 1e-12 {
		t.Errorf("SVG viewport height = %.12f; want %.12f", height, want)
	}
}

func TestSVGPageViewportRejectsDegeneratePageGeometry(t *testing.T) {
	tests := []struct {
		name string
		box  document.Box
	}{
		{name: "zero width", box: document.Box{LLX: 1, LLY: 2, URX: 1, URY: 4}},
		{name: "zero height", box: document.Box{LLX: 1, LLY: 2, URX: 3, URY: 2}},
		{name: "infinite width", box: document.Box{LLX: 1, LLY: 2, URX: math.Inf(1), URY: 4}},
		{name: "NaN height", box: document.Box{LLX: 1, LLY: 2, URX: 3, URY: math.NaN()}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, _, err := svgPageViewport(document.Info{}, 0, Options{}, test.box)
			if !errors.Is(err, ErrInvalidOptions) {
				t.Fatalf("svgPageViewport() error = %v; want %v", err, ErrInvalidOptions)
			}
		})
	}
}
