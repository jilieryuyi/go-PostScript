package render

import (
	"bytes"

	"github.com/jilieryuyi/go-PostScript/graphics"
)

// pdfPageImageSampleSet incrementally shares image sample backing arrays
// across pages. Processing pages as they are converted prevents duplicate
// full-size sample planes from remaining live until the entire document has
// been converted.
type pdfPageImageSampleSet struct {
	shared map[[32]byte][]pdfImageResource
}

func newPDFPageImageSampleSet() *pdfPageImageSampleSet {
	return &pdfPageImageSampleSet{shared: make(map[[32]byte][]pdfImageResource)}
}

// sharePage reuses canonical RGB, Gray, and Alpha sample buffers for every
// identical image on page. Digest matches are confirmed against dimensions,
// color space, and all sample planes so collisions cannot alias distinct data.
func (set *pdfPageImageSampleSet) sharePage(page *pdfVectorPage) {
	if set == nil || page == nil {
		return
	}
	if set.shared == nil {
		set.shared = make(map[[32]byte][]pdfImageResource)
	}
	for imageIndex := range page.images {
		image := &page.images[imageIndex]
		samples := image.RGB
		if image.ColorSpace == graphics.ImageColorSpaceGray {
			samples = image.Gray
		}
		digest := pdfImageResourceDigestWithColorSpace(
			image.Width, image.Height, image.ColorSpace, samples, image.Alpha,
		)
		matched := false
		for _, existing := range set.shared[digest] {
			if existing.Width != image.Width || existing.Height != image.Height ||
				existing.ColorSpace != image.ColorSpace ||
				!bytes.Equal(existing.RGB, image.RGB) ||
				!bytes.Equal(existing.Gray, image.Gray) ||
				!bytes.Equal(existing.Alpha, image.Alpha) {
				continue
			}
			image.RGB = existing.RGB
			image.Gray = existing.Gray
			image.Alpha = existing.Alpha
			matched = true
			break
		}
		// Retain only unique payloads in each digest bucket. Repeated
		// references immediately reuse the canonical buffers above.
		if !matched {
			set.shared[digest] = append(set.shared[digest], *image)
		}
	}
}

// sharePDFPageImageSamples retains the batch helper used by tests and callers
// that already hold a complete page collection.
func sharePDFPageImageSamples(pages []pdfVectorPage) {
	set := newPDFPageImageSampleSet()
	for pageIndex := range pages {
		set.sharePage(&pages[pageIndex])
	}
}
