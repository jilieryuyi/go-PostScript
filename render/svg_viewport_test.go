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

func TestSVGPageTransformMapsPageOriginAndNonUniformViewport(t *testing.T) {
	deviceBounds := document.Box{LLX: -5, LLY: 5, URX: 95, URY: 105}
	pageBounds := document.Box{LLX: -10, LLY: 0, URX: 90, URY: 100}

	width, height, transform, err := svgPageTransform(1, 1, 100, 200, 300, deviceBounds, pageBounds)
	if err != nil {
		t.Fatalf("svgPageTransform() error = %v", err)
	}
	if width != 200 || height != 300 {
		t.Fatalf("SVG viewport = %.4f x %.4f; want 200 x 300", width, height)
	}
	if want := "translate(10.000000000 -15.000000000) scale(2.000000000 3.000000000)"; transform != want {
		t.Fatalf("SVG page transform = %q; want %q", transform, want)
	}
}

func TestSVGPageTransformRejectsNonFinitePageCoordinates(t *testing.T) {
	deviceBounds := document.Box{LLX: 0, LLY: 0, URX: 10, URY: 10}
	tests := []struct {
		name string
		page document.Box
	}{
		{name: "infinite lower-left x", page: document.Box{LLX: math.Inf(-1), LLY: 0, URX: 10, URY: 10}},
		{name: "NaN upper-right y", page: document.Box{LLX: 0, LLY: 0, URX: 10, URY: math.NaN()}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, _, _, err := svgPageTransform(1, 1, 10, 10, 10, deviceBounds, test.page)
			if !errors.Is(err, ErrInvalidOptions) {
				t.Fatalf("svgPageTransform() error = %v; want %v", err, ErrInvalidOptions)
			}
		})
	}
}


func TestSVGPageTransformRejectsOverflowingDeviceBounds(t *testing.T) {
	pageBounds := document.Box{LLX: 0, LLY: 0, URX: 10, URY: 10}
	tests := []struct {
		name   string
		device document.Box
	}{
		{
			name:   "width overflow",
			device: document.Box{LLX: -math.MaxFloat64, LLY: 0, URX: math.MaxFloat64, URY: 10},
		},
		{
			name:   "height overflow",
			device: document.Box{LLX: 0, LLY: -math.MaxFloat64, URX: 10, URY: math.MaxFloat64},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, _, _, err := svgPageTransform(1, 1, 10, 10, 10, test.device, pageBounds)
			if !errors.Is(err, ErrInvalidOptions) {
				t.Fatalf("svgPageTransform() error = %v; want %v", err, ErrInvalidOptions)
			}
		})
	}
}
