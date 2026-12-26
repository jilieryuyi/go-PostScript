package render

import (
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
