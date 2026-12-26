package render

import (
	"bytes"

	"github.com/jilieryuyi/go-PostScript/graphics"
)

// sharePDFPageImageSamples reuses backing sample buffers for identical
// image resources across selected pages. Digest matches are confirmed against
// dimensions, color space, and all sample planes so a hash collision can never
// cause distinct image data to be aliased.
func sharePDFPageImageSamples(pages []pdfVectorPage) {
	shared := make(map[[32]byte][]pdfImageResource)
	for pageIndex := range pages {
		for imageIndex := range pages[pageIndex].images {
			image := &pages[pageIndex].images[imageIndex]
			samples := image.RGB
			if image.ColorSpace == graphics.ImageColorSpaceGray {
				samples = image.Gray
			}
			digest := pdfImageResourceDigestWithColorSpace(
				image.Width, image.Height, image.ColorSpace, samples, image.Alpha,
			)
			matched := false
			for _, existing := range shared[digest] {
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
			// Keep only distinct payloads in a digest bucket. Appending every
			// duplicate makes later pages scan an ever-growing list of identical
			// resources, turning the common repeated-image case quadratic.
			if !matched {
				shared[digest] = append(shared[digest], *image)
			}
		}
	}
}
