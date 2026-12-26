package render

import (
	"bytes"
	"encoding/xml"
	"testing"
)

func TestSelectedSVGPagesMatchFullRenderWithClippedShearedImageMasks(t *testing.T) {
	source := []byte("%!PS-Adobe-3.0\n" +
		"%%Pages: 2\n%%BoundingBox: -10 -5 40 35\n%%EndComments\n" +
		"%%Page: 1 1\n%%PageBoundingBox: 5 7 25 27\n" +
		"gsave\nnewpath 6 8 moveto 18 8 lineto 18 19 lineto 6 19 lineto closepath clip\n" +
		"1 0 0 setrgbcolor 2 2 true [0.46153846153846156 0.07692307692307693 0.15384615384615385 -0.3076923076923077 -5.846153846153846 3.6923076923076925] <8040> imagemask\ngrestore\nshowpage\n" +
		"%%Page: 2 2\n%%PageBoundingBox: -5 -2 15 18\n" +
		"gsave\nnewpath -4 -1 moveto 8 -1 lineto 8 10 lineto -4 10 lineto closepath clip\n" +
		"0 0 1 setrgbcolor 2 2 false [0.46153846153846156 0.07692307692307693 0.15384615384615385 -0.3076923076923077 0.15384615384615385 2.6923076923076925] <8040> imagemask\ngrestore\nshowpage\n%%EOF\n")

	full, fullInfo, err := RenderSVGPages(source, Options{})
	if err != nil {
		t.Fatalf("RenderSVGPages: %v", err)
	}
	if len(full) != 2 || fullInfo.Pages != 2 {
		t.Fatalf("full SVG pages = %d, info.Pages = %d; want 2", len(full), fullInfo.Pages)
	}
	for index, selection := range []string{"1", "2"} {
		t.Run(selection, func(t *testing.T) {
			selected, info, err := RenderSVGPageSelection(source, Options{}, selection)
			if err != nil {
				t.Fatalf("renderSVGPagesSelected(%s): %v", selection, err)
			}
			if len(selected) != 1 || info.Pages != 1 {
				t.Fatalf("selected SVG pages = %d, info.Pages = %d; want 1", len(selected), info.Pages)
			}
			if !bytes.Equal(selected[0], full[index]) {
				t.Fatalf("selected SVG page %s differs from its full-render document", selection)
			}
			var document struct{}
			if err := xml.Unmarshal(selected[0], &document); err != nil {
				t.Fatalf("selected SVG page %s is not well-formed XML: %v", selection, err)
			}
			if !bytes.Contains(selected[0], []byte("data:image/png;base64,")) {
				t.Fatalf("selected SVG page %s has no embedded image-mask resource", selection)
			}
		})
	}

	reordered, info, err := RenderSVGPageSelection(source, Options{}, "2,1")
	if err != nil {
		t.Fatalf("RenderSVGPageSelection(2,1): %v", err)
	}
	if len(reordered) != 2 || info.Pages != 2 {
		t.Fatalf("reordered SVG pages = %d, info.Pages = %d; want 2", len(reordered), info.Pages)
	}
	if !bytes.Equal(reordered[0], full[1]) || !bytes.Equal(reordered[1], full[0]) {
		t.Fatal("multi-page SVG selection did not preserve the requested 2,1 order")
	}
}
