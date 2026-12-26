package render

import (
	"bytes"

	"github.com/jilieryuyi/go-PostScript/graphics"
)

// sharePDFPageImageSamples reuses immutable image sample buffers when separate
// PDF pages paint byte-identical image resources. Page-local resource names and
// paint operations remain independent; only the large sample slices are shared.
func sharePDFPageImageSamples(pages []pdfVectorPage) {
	shared := make(map[[32]byte]pdfImageResource)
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
			if existing, ok := shared[digest]; ok {
				if existing.Width != image.Width || existing.Height != image.Height ||
					existing.ColorSpace != image.ColorSpace ||
					!bytes.Equal(existing.RGB, image.RGB) ||
					!bytes.Equal(existing.Gray, image.Gray) ||
					!bytes.Equal(existing.Alpha, image.Alpha) {
					// A digest collision must never cause different image content
					// to be substituted. Keep this resource independently allocated.
					continue
				}
				image.RGB = existing.RGB
				image.Gray = existing.Gray
				image.Alpha = existing.Alpha
				continue
			}
			shared[digest] = *image
		}
	}
}
