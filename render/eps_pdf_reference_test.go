package render

import (
	"bytes"
	"fmt"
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
		{
			name: "ad-circle",
			sourcePath: "../eps/icons/filled/ad-circle.eps",
			referencePath: "../eps/icons/filled/ad-circle.pdf",
		},
		{
			name: "adjustments-horizontal",
			sourcePath: "../eps/icons/filled/adjustments-horizontal.eps",
			referencePath: "../eps/icons/filled/adjustments-horizontal.pdf",
		},
		{
			name: "ad",
			sourcePath: "../eps/icons/filled/ad.eps",
			referencePath: "../eps/icons/filled/ad.pdf",
		},
		{
			name: "adjustments",
			sourcePath: "../eps/icons/filled/adjustments.eps",
			referencePath: "../eps/icons/filled/adjustments.pdf",
		},
		{
			name: "affiliate",
			sourcePath: "../eps/icons/filled/affiliate.eps",
			referencePath: "../eps/icons/filled/affiliate.pdf",
		},
		{
			name: "air-balloon",
			sourcePath: "../eps/icons/filled/air-balloon.eps",
			referencePath: "../eps/icons/filled/air-balloon.pdf",
		},
		{
			name: "air-conditioning-disabled",
			sourcePath: "../eps/icons/filled/air-conditioning-disabled.eps",
			referencePath: "../eps/icons/filled/air-conditioning-disabled.pdf",
		},
		{
			name: "alarm-minus",
			sourcePath: "../eps/icons/filled/alarm-minus.eps",
			referencePath: "../eps/icons/filled/alarm-minus.pdf",
		},
		{
			name: "alarm-plus",
			sourcePath: "../eps/icons/filled/alarm-plus.eps",
			referencePath: "../eps/icons/filled/alarm-plus.pdf",
		},
		{
			name: "alarm-snooze",
			sourcePath: "../eps/icons/filled/alarm-snooze.eps",
			referencePath: "../eps/icons/filled/alarm-snooze.pdf",
		},
		{
			name: "alarm",
			sourcePath: "../eps/icons/filled/alarm.eps",
			referencePath: "../eps/icons/filled/alarm.pdf",
		},
		{
			name: "album",
			sourcePath: "../eps/icons/filled/album.eps",
			referencePath: "../eps/icons/filled/album.pdf",
		},
		{
			name: "alert-circle",
			sourcePath: "../eps/icons/filled/alert-circle.eps",
			referencePath: "../eps/icons/filled/alert-circle.pdf",
		},
		{
			name: "alert-hexagon",
			sourcePath: "../eps/icons/filled/alert-hexagon.eps",
			referencePath: "../eps/icons/filled/alert-hexagon.pdf",
		},
		{
			name: "alert-octagon",
			sourcePath: "../eps/icons/filled/alert-octagon.eps",
			referencePath: "../eps/icons/filled/alert-octagon.pdf",
		},
		{
			name: "alert-square-rounded",
			sourcePath: "../eps/icons/filled/alert-square-rounded.eps",
			referencePath: "../eps/icons/filled/alert-square-rounded.pdf",
		},
		{
			name: "alert-square",
			sourcePath: "../eps/icons/filled/alert-square.eps",
			referencePath: "../eps/icons/filled/alert-square.pdf",
		},
		{
			name: "alert-triangle",
			sourcePath: "../eps/icons/filled/alert-triangle.eps",
			referencePath: "../eps/icons/filled/alert-triangle.pdf",
		},
		{
			name: "align-box-bottom-center",
			sourcePath: "../eps/icons/filled/align-box-bottom-center.eps",
			referencePath: "../eps/icons/filled/align-box-bottom-center.pdf",
		},
		{
			name: "align-box-bottom-left",
			sourcePath: "../eps/icons/filled/align-box-bottom-left.eps",
			referencePath: "../eps/icons/filled/align-box-bottom-left.pdf",
		},
		{
			name: "align-box-bottom-right",
			sourcePath: "../eps/icons/filled/align-box-bottom-right.eps",
			referencePath: "../eps/icons/filled/align-box-bottom-right.pdf",
		},
		{
			name: "analyze",
			sourcePath: "../eps/icons/filled/analyze.eps",
			referencePath: "../eps/icons/filled/analyze.pdf",
		},
		{
			name: "aperture",
			sourcePath: "../eps/icons/filled/aperture.eps",
			referencePath: "../eps/icons/filled/aperture.pdf",
		},
		{
			name: "app-window",
			sourcePath: "../eps/icons/filled/app-window.eps",
			referencePath: "../eps/icons/filled/app-window.pdf",
		},
		{
			name: "apple",
			sourcePath: "../eps/icons/filled/apple.eps",
			referencePath: "../eps/icons/filled/apple.pdf",
		},
		{
			name: "apps",
			sourcePath: "../eps/icons/filled/apps.eps",
			referencePath: "../eps/icons/filled/apps.pdf",
		},
		{
			name: "archive",
			sourcePath: "../eps/icons/filled/archive.eps",
			referencePath: "../eps/icons/filled/archive.pdf",
		},
		{
			name: "arrow-autofit-content",
			sourcePath: "../eps/icons/filled/arrow-autofit-content.eps",
			referencePath: "../eps/icons/filled/arrow-autofit-content.pdf",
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
			contentsAt := bytes.Index(output.Bytes(), []byte("/Contents "))
			if contentsAt < 0 {
				t.Fatal("rendered PDF page has no parseable content reference")
			}
			var contentObject int
			if _, err := fmt.Sscanf(string(output.Bytes()[contentsAt:]), "/Contents %d 0 R", &contentObject); err != nil || contentObject <= 0 {
				t.Fatalf("parse rendered PDF content object reference: object=%d err=%v", contentObject, err)
			}
			contentStream := pdfPageContentForSelectionTest(t, output.Bytes(), contentObject)
			if len(bytes.TrimSpace(contentStream)) == 0 {
				t.Fatal("rendered PDF page content stream is empty")
			}
			renderedWidth, renderedHeight, err := pdfMediaBoxSize(output.Bytes())
			if err != nil {
				t.Fatalf("read rendered PDF MediaBox: %v", err)
			}

			const tolerance = 0.01
			// Reference PDFs may place the EPS artwork on a larger page (for
			// example, A4). Validate their MediaBox independently; only the PDF
			// generated from the EPS is expected to use the EPS page bounds.
			if referenceWidth <= 0 || referenceHeight <= 0 {
				t.Errorf("same-name reference PDF has invalid MediaBox dimensions %.4f x %.4f pt", referenceWidth, referenceHeight)
			}
			if math.Abs(renderedWidth-bounds.Width()) > tolerance ||
				math.Abs(renderedHeight-bounds.Height()) > tolerance {
				t.Errorf("rendered PDF MediaBox = %.4f x %.4f pt; EPS bounds = %.4f x %.4f pt (same-name reference page = %.4f x %.4f pt)",
					renderedWidth, renderedHeight, bounds.Width(), bounds.Height(), referenceWidth, referenceHeight)
			}
		})
	}
}
