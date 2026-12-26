package render

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/jilieryuyi/go-PostScript/graphics"
)

func TestSharePDFPageImageSamplesReusesOnlyIdenticalResources(t *testing.T) {
	first := pdfImageResource{
		Name: "Im1", Width: 2, Height: 1, ColorSpace: graphics.ImageColorSpaceRGB,
		RGB: []byte{255, 0, 0, 0, 255, 0}, Alpha: []byte{255, 128},
	}
	repeated := pdfImageResource{
		Name: "Im7", Width: 2, Height: 1, ColorSpace: graphics.ImageColorSpaceRGB,
		RGB: []byte{255, 0, 0, 0, 255, 0}, Alpha: []byte{255, 128},
	}
	different := pdfImageResource{
		Name: "Im2", Width: 2, Height: 1, ColorSpace: graphics.ImageColorSpaceRGB,
		RGB: []byte{0, 0, 255, 0, 255, 0}, Alpha: []byte{255, 128},
	}
	gray := pdfImageResource{
		Name: "Im3", Width: 2, Height: 1, ColorSpace: graphics.ImageColorSpaceGray,
		Gray: []byte{10, 20},
	}
	pages := []pdfVectorPage{
		{images: []pdfImageResource{first, different}},
		{images: []pdfImageResource{repeated, gray}},
	}

	sharePDFPageImageSamples(pages)

	if &pages[0].images[0].RGB[0] != &pages[1].images[0].RGB[0] {
		t.Fatal("identical RGB samples were not shared across pages")
	}
	if &pages[0].images[0].Alpha[0] != &pages[1].images[0].Alpha[0] {
		t.Fatal("identical alpha samples were not shared across pages")
	}
	if pages[1].images[0].Name != "Im7" {
		t.Fatalf("page-local resource name = %q, want Im7", pages[1].images[0].Name)
	}
	if &pages[0].images[0].RGB[0] == &pages[0].images[1].RGB[0] {
		t.Fatal("different RGB samples unexpectedly share storage")
	}
	if len(pages[1].images[1].Gray) != 2 || pages[1].images[1].Gray[0] != 10 {
		t.Fatalf("gray samples changed: %v", pages[1].images[1].Gray)
	}
}

func TestSharePDFPageImageSamplesDoesNotShareDifferentAlpha(t *testing.T) {
	pages := []pdfVectorPage{
		{images: []pdfImageResource{{Name: "Im1", Width: 1, Height: 1, ColorSpace: graphics.ImageColorSpaceRGB, RGB: []byte{1, 2, 3}, Alpha: []byte{64}}}},
		{images: []pdfImageResource{{Name: "Im1", Width: 1, Height: 1, ColorSpace: graphics.ImageColorSpaceRGB, RGB: []byte{1, 2, 3}, Alpha: []byte{192}}}},
	}
	sharePDFPageImageSamples(pages)
	if &pages[0].images[0].RGB[0] == &pages[1].images[0].RGB[0] {
		t.Fatal("images with different alpha unexpectedly share storage")
	}
}
