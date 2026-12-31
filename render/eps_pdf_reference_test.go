package render

import (
	"bytes"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jilieryuyi/go-PostScript/document"
)

// indexEPSPDFReferences indexes PDF filenames by a case-insensitive stem.
// Duplicate stems are rejected so corpus pairing never depends on directory order.
func indexEPSPDFReferences(names []string) (map[string]string, error) {
	references := make(map[string]string)
	for _, name := range names {
		if !strings.EqualFold(filepath.Ext(name), ".pdf") {
			continue
		}
		stem := strings.TrimSuffix(name, filepath.Ext(name))
		key := strings.ToLower(stem)
		if previous, exists := references[key]; exists {
			return nil, fmt.Errorf("ambiguous same-name PDF references %q and %q", previous, name)
		}
		references[key] = name
	}
	return references, nil
}

func TestIndexEPSPDFReferences(t *testing.T) {
	t.Run("matches extension and stem case-insensitively", func(t *testing.T) {
		references, err := indexEPSPDFReferences([]string{"icon.EPS", "Icon.PDF", "ignored.svg"})
		if err != nil {
			t.Fatalf("index EPS/PDF references: %v", err)
		}
		if got := references["icon"]; got != "Icon.PDF" {
			t.Fatalf("reference for icon = %q, want Icon.PDF", got)
		}
	})
	t.Run("rejects duplicate normalized stems", func(t *testing.T) {
		if _, err := indexEPSPDFReferences([]string{"icon.pdf", "ICON.PDF"}); err == nil {
			t.Fatal("duplicate case-insensitive PDF stems were accepted")
		}
	})
	t.Run("ignores non-PDF files", func(t *testing.T) {
		references, err := indexEPSPDFReferences([]string{"icon.eps", "icon.svg"})
		if err != nil {
			t.Fatalf("index non-PDF files: %v", err)
		}
		if len(references) != 0 {
			t.Fatalf("indexed references = %v, want none", references)
		}
	})
}

// TestRenderEPSRepositoryCorpusPDFPageGeometry compares real EPS renders with
// their same-name PDF references and the source EPS page bounds.
func TestRenderEPSRepositoryCorpusPDFPageGeometry(t *testing.T) {
	const corpusDir = "../eps/icons/filled"
	entries, err := os.ReadDir(corpusDir)
	if err != nil {
		t.Fatalf("read filled-icon EPS corpus directory %q: %v", corpusDir, err)
	}

	entryNames := make([]string, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			entryNames = append(entryNames, entry.Name())
		}
	}
	pdfReferences, err := indexEPSPDFReferences(entryNames)
	if err != nil {
		t.Fatalf("index same-name PDF references: %v", err)
	}

	fixtures := make([]struct {
		name, sourcePath, referencePath string
	}, 0)
	for _, entry := range entries {
		if entry.IsDir() || !strings.EqualFold(filepath.Ext(entry.Name()), ".eps") {
			continue
		}
		stem := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		sourcePath := filepath.Join(corpusDir, entry.Name())
		pdfName, exists := pdfReferences[strings.ToLower(stem)]
		if !exists {
			t.Logf("no same-name PDF reference for %q; page-geometry comparison unavailable", sourcePath)
			continue
		}
		referencePath := filepath.Join(corpusDir, pdfName)
		fixtures = append(fixtures, struct {
			name, sourcePath, referencePath string
		}{name: stem, sourcePath: sourcePath, referencePath: referencePath})
	}
	if len(fixtures) == 0 {
		t.Fatal("no same-name EPS/PDF pairs found in filled-icon corpus")
	}
	t.Logf("comparing %d same-name EPS/PDF pairs in %q", len(fixtures), corpusDir)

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
