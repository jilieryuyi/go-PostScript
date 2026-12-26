package render

import (
	"bytes"
	"crypto/sha256"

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

type pdfImageSamplePlaneReference struct {
	width   int
	height  int
	samples []byte
}

type pdfPageImageSampleSet struct {
	shared      map[[32]byte][]pdfImageSampleReference
	rgbPlanes   map[[32]byte][]pdfImageSamplePlaneReference
	grayPlanes  map[[32]byte][]pdfImageSamplePlaneReference
	alphaPlanes map[[32]byte][]pdfImageSamplePlaneReference
}

func newPDFPageImageSampleSet() *pdfPageImageSampleSet {
	return &pdfPageImageSampleSet{
		shared:      make(map[[32]byte][]pdfImageSampleReference),
		rgbPlanes:   make(map[[32]byte][]pdfImageSamplePlaneReference),
		grayPlanes:  make(map[[32]byte][]pdfImageSamplePlaneReference),
		alphaPlanes: make(map[[32]byte][]pdfImageSamplePlaneReference),
	}
}

// sharePage reuses complete image resources and independently canonicalizes
// equal sample planes. RGB data can therefore be shared when two images have
// different alpha masks, without merging their distinct image resources.
// Digest matches are confirmed against dimensions and sample bytes.
func (set *pdfPageImageSampleSet) sharePage(page *pdfVectorPage) {
	if set == nil || page == nil {
		return
	}
	if set.shared == nil {
		set.shared = make(map[[32]byte][]pdfImageSampleReference)
	}
	if set.rgbPlanes == nil {
		set.rgbPlanes = make(map[[32]byte][]pdfImageSamplePlaneReference)
	}
	if set.grayPlanes == nil {
		set.grayPlanes = make(map[[32]byte][]pdfImageSamplePlaneReference)
	}
	if set.alphaPlanes == nil {
		set.alphaPlanes = make(map[[32]byte][]pdfImageSamplePlaneReference)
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
			if image.ColorSpace == graphics.ImageColorSpaceGray {
				image.Gray = sharePDFImageSamplePlane(set.grayPlanes, image.Width, image.Height, image.Gray)
			} else {
				image.RGB = sharePDFImageSamplePlane(set.rgbPlanes, image.Width, image.Height, image.RGB)
			}
			image.Alpha = sharePDFImageSamplePlane(set.alphaPlanes, image.Width, image.Height, image.Alpha)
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

func sharePDFImageSamplePlane(index map[[32]byte][]pdfImageSamplePlaneReference, width, height int, samples []byte) []byte {
	if len(samples) == 0 {
		return samples
	}
	digest := pdfImageResourceDigestParts(width, height, false, sha256.Sum256(samples), [32]byte{})
	for _, existing := range index[digest] {
		if existing.width == width && existing.height == height && bytes.Equal(existing.samples, samples) {
			return existing.samples
		}
	}
	index[digest] = append(index[digest], pdfImageSamplePlaneReference{
		width: width, height: height, samples: samples,
	})
	return samples
}

// sharePDFPageImageSamples retains the batch helper used by tests and callers
// that already hold a complete page collection.
func sharePDFPageImageSamples(pages []pdfVectorPage) {
	set := newPDFPageImageSampleSet()
	for pageIndex := range pages {
		set.sharePage(&pages[pageIndex])
	}
}
