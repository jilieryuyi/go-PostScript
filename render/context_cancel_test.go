package render

import (
	"bytes"
	"context"
	"errors"
	"testing"
)

func TestRenderHonorsCanceledContextBeforeParsing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	source := []byte("%!PS-Adobe-3.0 EPSF-3.0\n%%BoundingBox: 0 0 10 10\n")
	if _, _, err := Render(source, Options{Context: ctx}); !errors.Is(err, context.Canceled) {
		t.Fatalf("Render error = %v; want context.Canceled", err)
	}
}

func TestVectorRenderersHonorCanceledContextBeforeParsing(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	options := Options{Context: ctx}
	// Invalid input makes it observable if a vector entry point parses before
	// honoring cancellation: cancellation must win over the parser error.
	source := []byte("this is not valid PostScript")
	tests := []struct {
		name string
		run  func() error
	}{
		{
			name: "PDF single document",
			run: func() error {
				var output bytes.Buffer
				_, err := RenderPDF(source, &output, options)
				return err
			},
		},
		{
			name: "PDF page selection",
			run: func() error {
				var output bytes.Buffer
				_, err := RenderPDFPageSelection(source, &output, options, "")
				return err
			},
		},
		{
			name: "SVG single document",
			run: func() error {
				var output bytes.Buffer
				_, err := RenderSVG(source, &output, options)
				return err
			},
		},
		{
			name: "SVG pages",
			run: func() error {
				_, _, err := RenderSVGPages(source, options)
				return err
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := test.run(); !errors.Is(err, context.Canceled) {
				t.Fatalf("render error = %v; want context.Canceled", err)
			}
		})
	}
}
