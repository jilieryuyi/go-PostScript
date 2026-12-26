package render

import (
	"bytes"

	"github.com/jilieryuyi/go-PostScript/graphics"
)

// pdfPageImageSampleSet incrementally shares image sample backing arrays
// across pages. Processing pages as they are converted prevents duplicate
// full-size sample planes from remaining live until the entire document has
// been converted.
//
// pdfImageSampleReference keeps only canonical sample-plane metadata. Resource
// names and PDF object numbers are page-local and do not belong in this index.
type pdfImageSampleReference struct {
	width      int
	height     int
	colorSpace graphics.ImageColorSpace
	rgb        []byte
	gray       []byte
	alpha      []byte
}

type pdfPageImageSampleSet struct {
	shared map[[32]byte][]pdfImageSampleReference
}

func newPDFPageImageSampleSet() *pdfPageImageSampleSet {
	return &pdfPageImageSampleSet{shared: make(map[[32]byte][]pdfImageSampleReference)}
}

// sharePage reuses canonical RGB, Gray, and Alpha sample buffers for every
// identical image on page. Digest matches are confirmed against dimensions,
// color space, and all sample planes so collisions cannot alias distinct data.
func (set *pdfPageImageSampleSet) sharePage(page *pdfVectorPage) {
	if set == nil || page == nil {
		return
	}
	if set.shared == nil {
		set.shared = make(map[[32]byte][]pdfImageSampleReference)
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
			if existing.width != image.Width || existing.height != image.Height ||
				existing.colorSpace != image.ColorSpace ||
				!bytes.Equal(existing.rgb, image.RGB) ||
				!bytes.Equal(existing.gray, image.Gray) ||
				!bytes.Equal(existing.alpha, image.Alpha) {
				continue
			}
			image.RGB = existing.rgb
			image.Gray = existing.gray
			image.Alpha = existing.alpha
			matched = true
			break
		}
		// Retain only unique payloads in each digest bucket. Repeated
		// references immediately reuse the canonical buffers above.
		if !matched {
			set.shared[digest] = append(set.shared[digest], pdfImageSampleReference{
				width:      image.Width,
				height:     image.Height,
				colorSpace: image.ColorSpace,
				rgb:        image.RGB,
				gray:       image.Gray,
				alpha:      image.Alpha,
			})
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
