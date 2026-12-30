package render

import "testing"

// TestPDFPageImageSampleSetSharesColorPlanesAcrossDistinctAlphaMasks verifies
// that equal RGB planes are canonicalized independently of each image's alpha
// mask, while alpha planes and image geometry retain their own identities.
func TestPDFPageImageSampleSetSharesColorPlanesAcrossDistinctAlphaMasks(t *testing.T) {
	set := newPDFPageImageSampleSet()
	rgb := []byte{255, 0, 0, 0, 255, 0}
	alphaA := []byte{255, 0}
	alphaB := []byte{255, 255}

	first := pdfVectorPage{images: []pdfImageResource{{
		Width: 2, Height: 1, RGB: append([]byte(nil), rgb...), Alpha: append([]byte(nil), alphaA...),
	}}}
	second := pdfVectorPage{images: []pdfImageResource{{
		Width: 2, Height: 1, RGB: append([]byte(nil), rgb...), Alpha: append([]byte(nil), alphaB...),
	}}}
	set.sharePage(&first)
	set.sharePage(&second)

	if &first.images[0].RGB[0] != &second.images[0].RGB[0] {
		t.Fatal("equal RGB planes were not shared across distinct alpha masks")
	}
	if &first.images[0].Alpha[0] == &second.images[0].Alpha[0] {
		t.Fatal("different alpha planes were incorrectly shared")
	}

	third := pdfVectorPage{images: []pdfImageResource{{
		Width: 2, Height: 1, RGB: append([]byte(nil), rgb...), Alpha: append([]byte(nil), alphaA...),
	}}}
	set.sharePage(&third)
	if &first.images[0].RGB[0] != &third.images[0].RGB[0] {
		t.Fatal("third image did not reuse the canonical RGB plane")
	}
	if &first.images[0].Alpha[0] != &third.images[0].Alpha[0] {
		t.Fatal("equal alpha planes were not shared")
	}

	differentGeometry := pdfVectorPage{images: []pdfImageResource{{
		Width: 1, Height: 2, RGB: append([]byte(nil), rgb...), Alpha: append([]byte(nil), alphaA...),
	}}}
	set.sharePage(&differentGeometry)
	if &first.images[0].RGB[0] == &differentGeometry.images[0].RGB[0] {
		t.Fatal("equal bytes with different image geometry were incorrectly shared")
	}
}
