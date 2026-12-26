package render

import (
	"bytes"
	"crypto/sha256"

	"github.com/jilieryuyi/go-PostScript/graphics"
)

// pdfPageImageSampleSet incrementally shares equal sample planes across pages.
// Independent indexes let identical RGB buffers be shared across distinct
// alpha masks without retaining a redundant complete-image index.
type pdfImageSamplePlaneReference struct {
	width   int
	height  int
	samples []byte
}

type pdfPageImageSampleSet struct {
	rgbPlanes   map[[32]byte][]pdfImageSamplePlaneReference
	grayPlanes  map[[32]byte][]pdfImageSamplePlaneReference
	alphaPlanes map[[32]byte][]pdfImageSamplePlaneReference
}

func newPDFPageImageSampleSet() *pdfPageImageSampleSet {
	return &pdfPageImageSampleSet{
		rgbPlanes:   make(map[[32]byte][]pdfImageSamplePlaneReference),
		grayPlanes:  make(map[[32]byte][]pdfImageSamplePlaneReference),
		alphaPlanes: make(map[[32]byte][]pdfImageSamplePlaneReference),
	}
}

// sharePage independently canonicalizes equal color and alpha sample planes.
// RGB data can therefore be shared when images have different alpha masks;
// page-local resource names and object numbers remain untouched.
func (set *pdfPageImageSampleSet) sharePage(page *pdfVectorPage) {
	if set == nil || page == nil {
		return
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
		if image.ColorSpace == graphics.ImageColorSpaceGray {
			image.Gray, image.sampleDigest = sharePDFImageSamplePlaneWithDigest(
				set.grayPlanes, image.Width, image.Height, image.Gray,
			)
		} else {
			image.RGB, image.sampleDigest = sharePDFImageSamplePlaneWithDigest(
				set.rgbPlanes, image.Width, image.Height, image.RGB,
			)
		}
		image.Alpha, image.alphaDigest = sharePDFImageSamplePlaneWithDigest(
			set.alphaPlanes, image.Width, image.Height, image.Alpha,
		)
		image.sampleDigestsValid = true
	}
}

func sharePDFImageSamplePlane(index map[[32]byte][]pdfImageSamplePlaneReference, width, height int, samples []byte) []byte {
	shared, _ := sharePDFImageSamplePlaneWithDigest(index, width, height, samples)
	return shared
}

// sharePDFImageSamplePlaneWithDigest returns the canonical sample slice and
// its content digest so PDF object deduplication can reuse the hashing work.
func sharePDFImageSamplePlaneWithDigest(index map[[32]byte][]pdfImageSamplePlaneReference, width, height int, samples []byte) ([]byte, [32]byte) {
	if len(samples) == 0 {
		return samples, sha256.Sum256(samples)
	}
	sampleDigest := sha256.Sum256(samples)
	digest := pdfImageResourceDigestParts(width, height, false, sampleDigest, [32]byte{})
	for _, existing := range index[digest] {
		if existing.width == width && existing.height == height && bytes.Equal(existing.samples, samples) {
			return existing.samples, sampleDigest
		}
	}
	index[digest] = append(index[digest], pdfImageSamplePlaneReference{
		width: width, height: height, samples: samples,
	})
	return samples, sampleDigest
}

// release drops the temporary lookup indexes after page collection. Page image
// slices keep their canonical sample buffers alive for PDF serialization.
func (set *pdfPageImageSampleSet) release() {
	if set == nil {
		return
	}
	set.rgbPlanes = nil
	set.grayPlanes = nil
	set.alphaPlanes = nil
}

// sharePDFPageImageSamples retains the batch helper used by tests and callers
// that already hold a complete page collection.
func sharePDFPageImageSamples(pages []pdfVectorPage) {
	set := newPDFPageImageSampleSet()
	for pageIndex := range pages {
		set.sharePage(&pages[pageIndex])
	}
}
