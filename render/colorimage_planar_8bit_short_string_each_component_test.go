package render

import (
	"bytes"
	"fmt"
	"strings"
	"testing"

	"github.com/jilieryuyi/go-PostScript/graphics"
)

// TestRenderEPSImageType1EightBitRejectsEachShortStringComponentAcrossBackends
// verifies that a direct string plane must contain the complete packed image
// data, regardless of which DeviceRGB component supplies that string.
func TestRenderEPSImageType1EightBitRejectsEachShortStringComponentAcrossBackends(t *testing.T) {
	names := [3]string{"red", "green", "blue"}
	planes := [3]string{"102030405060", "314151617181", "5262728292a2"}

	for shortest, name := range names {
		t.Run(name+"-short-string", func(t *testing.T) {
			sources := make([]string, 3)
			for channel := range names {
				if channel == shortest {
					// A direct string with one row is invalid for a three-row image.
					sources[channel] = "<" + planes[channel][:4] + ">"
				} else {
					sources[channel] = "{" + "<" + planes[channel] + ">" + "}"
				}
			}
			eps := []byte(fmt.Sprintf(`%%!PS-Adobe-3.0 EPSF-3.0
%%%%BoundingBox: 0 0 2 3
12 dict dup /ImageType 1 put dup /Width 2 put dup /Height 3 put
dup /BitsPerComponent 8 put dup /ImageMatrix [1 0 0 -1 0 3] put
dup /ColorSpace /DeviceRGB put dup /MultipleDataSources true put
dup /DataSource [ %s %s %s ] put image
%%%%EOF
`, sources[0], sources[1], sources[2]))

			assertShortStringError := func(backend string, err error) {
				t.Helper()
				if err == nil {
					t.Fatalf("%s accepted a component string shorter than its packed image data", backend)
				}
				if !strings.Contains(err.Error(), "image dictionary component string is shorter than its packed image data") {
					t.Fatalf("%s error = %v; want short component string rangecheck", backend, err)
				}
			}

			var pngOutput bytes.Buffer
			_, err := RenderPNG(eps, &pngOutput, Options{})
			assertShortStringError("PNG", err)

			var jpegOutput bytes.Buffer
			_, err = RenderJPEG(eps, &jpegOutput, 100, nil, Options{})
			assertShortStringError("JPEG", err)

			var svgOutput bytes.Buffer
			_, err = RenderSVG(eps, &svgOutput, Options{})
			assertShortStringError("SVG", err)

			var pdfOutput bytes.Buffer
			_, err = RenderPDF(eps, &pdfOutput, Options{})
			assertShortStringError("PDF", err)

			_ = graphics.ErrRangeCheck
		})
	}
}
