package render

import (
	"bytes"
	"errors"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"testing"

	"github.com/jilieryuyi/go-PostScript/document"
)

// TestRenderEPSBrandParsintaInlineASCII85JPEG verifies that the real streamed
// Cairo EPS image survives the JPEG backend as decoded, non-uniform pixels.
func TestRenderEPSBrandParsintaInlineASCII85JPEG(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "eps", "icons", "outline", "brand-parsinta.eps"))
	if err != nil {
		t.Fatalf("read brand-parsinta EPS fixture: %v", err)
	}

	var output bytes.Buffer
	info, err := RenderJPEG(source, &output, 90, color.White, Options{})
	if err != nil {
		t.Fatalf("RenderJPEG brand-parsinta inline image: %v", err)
	}
	if info.Format != document.FormatEPS {
		t.Fatalf("input format = %v; want EPS", info.Format)
	}

	// The reader-based API must preserve the same real-file JPEG output as
	// the byte-slice entry point, including streamed inline image handling.
	var readerOutput bytes.Buffer
	readerInfo, err := RenderJPEGReader(bytes.NewReader(source), &readerOutput, 90, color.White,
		Options{MaxInputBytes: int64(len(source))})
	if err != nil {
		t.Fatalf("RenderJPEGReader brand-parsinta inline image: %v", err)
	}
	if readerInfo.Format != info.Format || !bytes.Equal(readerOutput.Bytes(), output.Bytes()) {
		t.Fatalf("RenderJPEGReader differs from RenderJPEG: info=%+v bytes=%d; want info=%+v bytes=%d",
			readerInfo, readerOutput.Len(), info, output.Len())
	}

	decoded, err := jpeg.Decode(bytes.NewReader(output.Bytes()))
	if err != nil {
		t.Fatalf("decode rendered JPEG: %v", err)
	}
	bounds := decoded.Bounds()
	if bounds.Empty() {
		t.Fatalf("rendered JPEG has empty bounds: %v", bounds)
	}

	// The reference PNG is produced at a different resolution. Its aspect
	// ratio still provides an independent check of the EPS page geometry.
	referencePNG, err := os.ReadFile(filepath.Join("..", "eps", "icons", "outline", "brand-parsinta.png"))
	if err != nil {
		t.Fatalf("read brand-parsinta PNG reference: %v", err)
	}
	reference, err := png.Decode(bytes.NewReader(referencePNG))
	if err != nil {
		t.Fatalf("decode brand-parsinta PNG reference: %v", err)
	}
	referenceBounds := reference.Bounds()
	if referenceBounds.Empty() ||
		bounds.Dx()*referenceBounds.Dy() != bounds.Dy()*referenceBounds.Dx() {
		t.Fatalf("rendered JPEG aspect ratio %dx%d differs from reference PNG %dx%d",
			bounds.Dx(), bounds.Dy(), referenceBounds.Dx(), referenceBounds.Dy())
	}

	// JPEG is opaque by definition, so validate actual image content by
	// requiring multiple decoded colors rather than checking alpha.
	colors := make(map[uint32]struct{})
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, _ := decoded.At(x, y).RGBA()
			key := (r>>8)<<16 | (g>>8)<<8 | (b >> 8)
			colors[key] = struct{}{}
			if len(colors) >= 4 {
				return
			}
		}
	}
	t.Fatalf("rendered JPEG contains only %d distinct pixel color(s); want visible non-uniform content", len(colors))
}


// TestRenderEPSBrandParsintaInlineASCII85JPEGHonorsOutputBudget verifies that
// the JPEG backend enforces the encoded-output limit on a real EPS render.
func TestRenderEPSBrandParsintaInlineASCII85JPEGHonorsOutputBudget(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "eps", "icons", "outline", "brand-parsinta.eps"))
	if err != nil {
		t.Fatalf("read brand-parsinta EPS fixture: %v", err)
	}

	var output bytes.Buffer
	_, err = RenderJPEG(source, &output, 90, color.White, Options{MaxOutputBytes: 1})
	if !errors.Is(err, ErrOutputTooLarge) {
		t.Fatalf("RenderJPEG error = %v; want ErrOutputTooLarge", err)
	}
	if output.Len() > 1 {
		t.Fatalf("RenderJPEG wrote %d bytes before enforcing 1-byte output limit", output.Len())
	}
}
