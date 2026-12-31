package render

import (
	"bytes"
	"math"
	"os"
	"testing"

	"github.com/jilieryuyi/go-PostScript/document"
)

// TestRenderEPSRepositoryCorpusPDFPageGeometry compares real EPS renders with
// their same-name PDF references and the source EPS page bounds.
func TestRenderEPSRepositoryCorpusPDFPageGeometry(t *testing.T) {
	fixtures := []struct {
		name, sourcePath, referencePath string
	}{
		{
			name: "accessible",
			sourcePath: "../eps/icons/filled/accessible.eps",
			referencePath: "../eps/icons/filled/accessible.pdf",
		},
		{
			name: "aerial-lift",
			sourcePath: "../eps/icons/filled/aerial-lift.eps",
			referencePath: "../eps/icons/filled/aerial-lift.pdf",
		},
	}

	for _, fixture := range fixtures {
		t.Run(fixture.name, func(t *testing.T) {
			source, err := os.ReadFile(fixture.sourcePath)
			if err != nil {
				t.Fatalf("read EPS source %q: %v", fixture.sourcePath, err)
			}
			reference, err := os.ReadFile(fixture.referencePath)
			if err != nil {
				t.Fatalf("read same-name PDF reference %q: %v", fixture.referencePath, err)
			}
			if !bytes.HasPrefix(reference, []byte("%PDF-")) {
				t.Fatalf("same-name PDF reference %q has no PDF signature", fixture.referencePath)
			}

			info, err := document.Parse(source)
			if err != nil {
				t.Fatalf("parse EPS page bounds: %v", err)
			}
			bounds, ok := info.PageBounds()
			if !ok {
				t.Fatal("EPS source has no page bounds")
			}

			referenceWidth, referenceHeight, err := pdfMediaBoxSize(reference)
			if err != nil {
				t.Fatalf("read same-name PDF MediaBox: %v", err)
			}
			var output bytes.Buffer
			if _, err := RenderPDF(source, &output, Options{}); err != nil {
				t.Fatalf("render EPS source to PDF: %v", err)
			}
			if !bytes.HasPrefix(output.Bytes(), []byte("%PDF-")) {
				t.Fatal("rendered PDF has no PDF signature")
			}
			if !bytes.Contains(output.Bytes(), []byte("/Contents")) {
				t.Fatal("rendered PDF page has no content reference")
			}
			renderedWidth, renderedHeight, err := pdfMediaBoxSize(output.Bytes())
			if err != nil {
				t.Fatalf("read rendered PDF MediaBox: %v", err)
			}

			const tolerance = 0.01
			for _, dimensions := range []struct {
				name string
				width, height float64
			}{
				{name: "same-name reference", width: referenceWidth, height: referenceHeight},
				{name: "rendered", width: renderedWidth, height: renderedHeight},
			} {
				if math.Abs(dimensions.width-bounds.Width()) > tolerance ||
					math.Abs(dimensions.height-bounds.Height()) > tolerance {
					t.Errorf("%s PDF MediaBox = %.4f x %.4f pt; EPS bounds = %.4f x %.4f pt",
						dimensions.name, dimensions.width, dimensions.height, bounds.Width(), bounds.Height())
				}
			}
		})
	}
}
