package render

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jilieryuyi/go-PostScript/document"
)

// TestRenderEPSBrandParsintaInlineASCII85JPEG verifies that the real streamed
// Cairo EPS image survives the JPEG backend as decoded, non-uniform pixels.
func TestRenderEPSBrandParsintaInlineASCII85JPEG(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "eps", "icons", "outline", "brand-parsinta.eps"))
	if err != nil {
		t.Fatalf("read brand-parsinta EPS fixture: %v", err)
	}

	var output bytes.Buffer
	info, err := RenderJPEG(source, &output, 90, color.White, Options{})
	if err != nil {
		t.Fatalf("RenderJPEG brand-parsinta inline image: %v", err)
	}
	if info.Format != document.FormatEPS {
		t.Fatalf("input format = %v; want EPS", info.Format)
	}

	// The reader-based API must preserve the same real-file JPEG output as
	// the byte-slice entry point, including streamed inline image handling.
	var readerOutput bytes.Buffer
	readerInfo, err := RenderJPEGReader(bytes.NewReader(source), &readerOutput, 90, color.White,
		Options{MaxInputBytes: int64(len(source))})
	if err != nil {
		t.Fatalf("RenderJPEGReader brand-parsinta inline image: %v", err)
	}
	if readerInfo.Format != info.Format || !bytes.Equal(readerOutput.Bytes(), output.Bytes()) {
		t.Fatalf("RenderJPEGReader differs from RenderJPEG: info=%+v bytes=%d; want info=%+v bytes=%d",
			readerInfo, readerOutput.Len(), info, output.Len())
	}

	decoded, err := jpeg.Decode(bytes.NewReader(output.Bytes()))
	if err != nil {
		t.Fatalf("decode rendered JPEG: %v", err)
	}
	bounds := decoded.Bounds()
	if bounds.Empty() {
		t.Fatalf("rendered JPEG has empty bounds: %v", bounds)
	}

	// The reference PNG is produced at a different resolution. Its aspect
	// ratio still provides an independent check of the EPS page geometry.
	referencePNG, err := os.ReadFile(filepath.Join("..", "eps", "icons", "outline", "brand-parsinta.png"))
	if err != nil {
		t.Fatalf("read brand-parsinta PNG reference: %v", err)
	}
	reference, err := png.Decode(bytes.NewReader(referencePNG))
	if err != nil {
		t.Fatalf("decode brand-parsinta PNG reference: %v", err)
	}
	referenceBounds := reference.Bounds()
	if referenceBounds.Empty() ||
		bounds.Dx()*referenceBounds.Dy() != bounds.Dy()*referenceBounds.Dx() {
		t.Fatalf("rendered JPEG aspect ratio %dx%d differs from reference PNG %dx%d",
			bounds.Dx(), bounds.Dy(), referenceBounds.Dx(), referenceBounds.Dy())
	}

	// JPEG is opaque by definition, so validate actual image content by
	// requiring multiple decoded colors rather than checking alpha.
	colors := make(map[uint32]struct{})
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			r, g, b, _ := decoded.At(x, y).RGBA()
			key := (r>>8)<<16 | (g>>8)<<8 | (b >> 8)
			colors[key] = struct{}{}
			if len(colors) >= 4 {
				return
			}
		}
	}
	t.Fatalf("rendered JPEG contains only %d distinct pixel color(s); want visible non-uniform content", len(colors))
}


// TestRenderEPSBrandParsintaInlineASCII85JPEGHonorsOutputBudget verifies that
// the JPEG backend enforces the encoded-output limit on a real EPS render.
func TestRenderEPSBrandParsintaInlineASCII85JPEGHonorsOutputBudget(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "eps", "icons", "outline", "brand-parsinta.eps"))
	if err != nil {
		t.Fatalf("read brand-parsinta EPS fixture: %v", err)
	}

	// Establish the byte-slice output length so the exact-budget boundary is
	// tested against the actual JPEG encoding of this real EPS fixture.
	var expected bytes.Buffer
	if _, err := RenderJPEG(source, &expected, 90, color.White, Options{}); err != nil {
		t.Fatalf("RenderJPEG baseline: %v", err)
	}

	var output bytes.Buffer
	_, err = RenderJPEG(source, &output, 90, color.White, Options{MaxOutputBytes: 1})
	if !errors.Is(err, ErrOutputTooLarge) {
		t.Fatalf("RenderJPEG error = %v; want ErrOutputTooLarge", err)
	}
	if output.Len() > 1 {
		t.Fatalf("RenderJPEG wrote %d bytes before enforcing 1-byte output limit", output.Len())
	}

	var readerOutput bytes.Buffer
	readerOutput.WriteString("prefix")
	prefixLen := readerOutput.Len()
	_, err = RenderJPEGReader(bytes.NewReader(source), &readerOutput, 90, color.White,
		Options{MaxInputBytes: int64(len(source)), MaxOutputBytes: 1})
	if !errors.Is(err, ErrOutputTooLarge) {
		t.Fatalf("RenderJPEGReader error = %v; want ErrOutputTooLarge", err)
	}
	if readerOutput.Len()-prefixLen > 1 {
		t.Fatalf("RenderJPEGReader wrote %d new bytes before enforcing 1-byte output limit", readerOutput.Len()-prefixLen)
	}
	if !bytes.HasPrefix(readerOutput.Bytes(), []byte("prefix")) {
		t.Fatalf("RenderJPEGReader changed existing writer contents: %q", readerOutput.Bytes())
	}

	// The exact encoded length is a valid budget for both entry points.
	var exactBytes bytes.Buffer
	if _, err := RenderJPEG(source, &exactBytes, 90, color.White,
		Options{MaxOutputBytes: int64(expected.Len())}); err != nil {
		t.Fatalf("RenderJPEG with exact output budget: %v", err)
	}
	if !bytes.Equal(exactBytes.Bytes(), expected.Bytes()) {
		t.Fatalf("RenderJPEG exact-budget output differs from baseline: got %d bytes; want %d",
			exactBytes.Len(), expected.Len())
	}

	var exactReader bytes.Buffer
	exactReader.WriteString("prefix")
	exactPrefixLen := exactReader.Len()
	if _, err := RenderJPEGReader(bytes.NewReader(source), &exactReader, 90, color.White,
		Options{MaxInputBytes: int64(len(source)), MaxOutputBytes: int64(expected.Len())}); err != nil {
		t.Fatalf("RenderJPEGReader with exact output budget: %v", err)
	}
	if !bytes.HasPrefix(exactReader.Bytes(), []byte("prefix")) {
		t.Fatalf("RenderJPEGReader changed existing writer contents at exact budget: %q", exactReader.Bytes())
	}
	if !bytes.Equal(exactReader.Bytes()[exactPrefixLen:], expected.Bytes()) {
		t.Fatalf("RenderJPEGReader exact-budget output differs from baseline: got %d bytes; want %d",
			exactReader.Len()-exactPrefixLen, expected.Len())
	}
}


// TestRenderEPSBrandParsintaInlineASCII85VectorReaderParity verifies that
// reader-based PNG, SVG, and PDF entry points preserve the exact output of
// their byte-slice counterparts for the real streamed inline-image EPS.
func TestRenderEPSBrandParsintaInlineASCII85VectorReaderParity(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "eps", "icons", "outline", "brand-parsinta.eps"))
	if err != nil {
		t.Fatalf("read brand-parsinta EPS fixture: %v", err)
	}

	tests := []struct {
		name string
		renderBytes func([]byte, *bytes.Buffer, Options) (document.Info, error)
		renderReader func(*bytes.Reader, *bytes.Buffer, Options) (document.Info, error)
	}{
		{
			name: "PNG",
			renderBytes: func(data []byte, output *bytes.Buffer, options Options) (document.Info, error) {
				return RenderPNG(data, output, options)
			},
			renderReader: func(reader *bytes.Reader, output *bytes.Buffer, options Options) (document.Info, error) {
				return RenderPNGReader(reader, output, options)
			},
		},
		{
			name: "SVG",
			renderBytes: func(data []byte, output *bytes.Buffer, options Options) (document.Info, error) {
				return RenderSVG(data, output, options)
			},
			renderReader: func(reader *bytes.Reader, output *bytes.Buffer, options Options) (document.Info, error) {
				return RenderSVGReader(reader, output, options)
			},
		},
		{
			name: "PDF",
			renderBytes: func(data []byte, output *bytes.Buffer, options Options) (document.Info, error) {
				return RenderPDF(data, output, options)
			},
			renderReader: func(reader *bytes.Reader, output *bytes.Buffer, options Options) (document.Info, error) {
				return RenderPDFReader(reader, output, options)
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var expected bytes.Buffer
			expectedInfo, err := test.renderBytes(source, &expected, Options{})
			if err != nil {
				t.Fatalf("byte-slice render: %v", err)
			}

			var actual bytes.Buffer
			actualInfo, err := test.renderReader(bytes.NewReader(source), &actual,
				Options{MaxInputBytes: int64(len(source))})
			if err != nil {
				t.Fatalf("reader render: %v", err)
			}
			if actualInfo.Format != expectedInfo.Format {
				t.Fatalf("reader format = %v; want %v", actualInfo.Format, expectedInfo.Format)
			}
			if !bytes.Equal(actual.Bytes(), expected.Bytes()) {
				t.Fatalf("reader output differs from byte-slice output: %d bytes; want %d",
					actual.Len(), expected.Len())
			}

			// A one-byte-short input budget must fail before any encoded output
			// reaches the caller's writer.
			var limited bytes.Buffer
			_, err = test.renderReader(bytes.NewReader(source), &limited,
				Options{MaxInputBytes: int64(len(source) - 1)})
			if !errors.Is(err, ErrInputTooLarge) {
				t.Fatalf("reader with undersized input budget error = %v; want ErrInputTooLarge", err)
			}
			if limited.Len() != 0 {
				t.Fatalf("reader wrote %d output bytes before rejecting oversized input", limited.Len())
			}

			var outputLimited bytes.Buffer
			outputLimited.WriteString("prefix")
			prefixLen := outputLimited.Len()
			_, err = test.renderReader(bytes.NewReader(source), &outputLimited,
				Options{MaxInputBytes: int64(len(source)), MaxOutputBytes: 1})
			if !errors.Is(err, ErrOutputTooLarge) {
				t.Fatalf("reader with 1-byte output budget error = %v; want ErrOutputTooLarge", err)
			}
			if outputLimited.Len()-prefixLen > 1 {
				t.Fatalf("reader wrote %d new bytes before enforcing 1-byte output budget", outputLimited.Len()-prefixLen)
			}
			if !bytes.HasPrefix(outputLimited.Bytes(), []byte("prefix")) {
				t.Fatalf("reader changed existing writer contents: %q", outputLimited.Bytes())
			}

			// The exact encoded size is a valid output budget for the
			// byte-slice API as well as the Reader API on every backend.
			var exactBytes bytes.Buffer
			_, err = test.renderBytes(source, &exactBytes, Options{MaxOutputBytes: int64(expected.Len())})
			if err != nil {
				t.Fatalf("byte-slice render with exact output budget baseline: %v", err)
			}
			if !bytes.Equal(exactBytes.Bytes(), expected.Bytes()) {
				t.Fatalf("byte-slice baseline changed between renders: got %d bytes; want %d",
					exactBytes.Len(), expected.Len())
			}

			var exactBudget bytes.Buffer
			exactBudget.WriteString("prefix")
			exactPrefixLen := exactBudget.Len()
			_, err = test.renderReader(bytes.NewReader(source), &exactBudget,
				Options{MaxInputBytes: int64(len(source)), MaxOutputBytes: int64(expected.Len())})
			if err != nil {
				t.Fatalf("reader with exact output budget: %v", err)
			}
			if !bytes.HasPrefix(exactBudget.Bytes(), []byte("prefix")) {
				t.Fatalf("reader changed existing writer contents at exact budget: %q", exactBudget.Bytes())
			}
			if !bytes.Equal(exactBudget.Bytes()[exactPrefixLen:], expected.Bytes()) {
				t.Fatalf("reader output at exact budget differs from byte-slice output: got %d bytes; want %d",
					exactBudget.Len()-exactPrefixLen, expected.Len())
			}
		})
	}
}


// TestRenderEPSBrandParsintaPDFPageSelectionReaderParity verifies the
// reader-based PDF page-selection API against the byte-slice entry point.
func TestRenderEPSBrandParsintaPDFPageSelectionReaderParity(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "eps", "icons", "outline", "brand-parsinta.eps"))
	if err != nil {
		t.Fatalf("read brand-parsinta EPS fixture: %v", err)
	}

	var expected bytes.Buffer
	expectedInfo, err := RenderPDFPageSelection(source, &expected, Options{}, "1")
	if err != nil {
		t.Fatalf("RenderPDFPageSelection: %v", err)
	}

	var actual bytes.Buffer
	actualInfo, err := RenderPDFPageSelectionReader(bytes.NewReader(source), &actual,
		Options{MaxInputBytes: int64(len(source))}, "1")
	if err != nil {
		t.Fatalf("RenderPDFPageSelectionReader: %v", err)
	}
	if actualInfo.Format != expectedInfo.Format || actualInfo.Pages != expectedInfo.Pages {
		t.Fatalf("reader info = %+v; want %+v", actualInfo, expectedInfo)
	}
	if !bytes.Equal(actual.Bytes(), expected.Bytes()) {
		t.Fatalf("reader PDF selection differs from byte-slice output: %d bytes; want %d",
			actual.Len(), expected.Len())
	}

	var limited bytes.Buffer
	_, err = RenderPDFPageSelectionReader(bytes.NewReader(source), &limited,
		Options{MaxInputBytes: int64(len(source) - 1)}, "1")
	if !errors.Is(err, ErrInputTooLarge) {
		t.Fatalf("undersized reader input budget error = %v; want ErrInputTooLarge", err)
	}
	if limited.Len() != 0 {
		t.Fatalf("reader wrote %d PDF bytes before rejecting oversized input", limited.Len())
	}

	// The selected-page Reader path must enforce the output budget without
	// damaging caller-owned bytes already present in the destination.
	var outputLimited bytes.Buffer
	outputLimited.WriteString("prefix")
	prefixLen := outputLimited.Len()
	_, err = RenderPDFPageSelectionReader(bytes.NewReader(source), &outputLimited,
		Options{MaxInputBytes: int64(len(source)), MaxOutputBytes: 1}, "1")
	if !errors.Is(err, ErrOutputTooLarge) {
		t.Fatalf("reader with 1-byte output budget error = %v; want ErrOutputTooLarge", err)
	}
	if outputLimited.Len()-prefixLen > 1 {
		t.Fatalf("reader wrote %d PDF bytes before enforcing 1-byte output budget", outputLimited.Len()-prefixLen)
	}
	if !bytes.HasPrefix(outputLimited.Bytes(), []byte("prefix")) {
		t.Fatalf("reader changed existing writer contents: %q", outputLimited.Bytes())
	}

	// A budget exactly equal to the encoded PDF size must succeed even when
	// the destination already contains caller-owned bytes.
	var exactBudget bytes.Buffer
	exactBudget.WriteString("prefix")
	exactPrefixLen := exactBudget.Len()
	_, err = RenderPDFPageSelectionReader(bytes.NewReader(source), &exactBudget,
		Options{MaxInputBytes: int64(len(source)), MaxOutputBytes: int64(expected.Len())}, "1")
	if err != nil {
		t.Fatalf("reader with exact PDF output budget: %v", err)
	}
	if !bytes.HasPrefix(exactBudget.Bytes(), []byte("prefix")) {
		t.Fatalf("reader changed existing writer contents at exact budget: %q", exactBudget.Bytes())
	}
	if !bytes.Equal(exactBudget.Bytes()[exactPrefixLen:], expected.Bytes()) {
		t.Fatalf("reader output at exact budget differs from byte-slice PDF: got %d bytes; want %d",
			exactBudget.Len()-exactPrefixLen, expected.Len())
	}
}

// TestRenderEPSBrandParsintaInlineASCII85ImageMatchesPNGReference compares the
// decoded inline image and surrounding EPS artwork against the repository's
// same-name PNG reference at the reference's exact pixel dimensions. Matching
// dimensions avoids treating a resolution difference as a rendering mismatch.
func TestRenderEPSBrandParsintaInlineASCII85ImageMatchesPNGReference(t *testing.T) {
	const fixtureDir = "../eps/icons/outline"
	source, err := os.ReadFile(filepath.Join(fixtureDir, "brand-parsinta.eps"))
	if err != nil {
		t.Fatalf("read brand-parsinta EPS fixture: %v", err)
	}
	referenceData, err := os.ReadFile(filepath.Join(fixtureDir, "brand-parsinta.png"))
	if err != nil {
		t.Fatalf("read same-name brand-parsinta PNG reference: %v", err)
	}
	reference, err := png.Decode(bytes.NewReader(referenceData))
	if err != nil {
		t.Fatalf("decode same-name brand-parsinta PNG reference: %v", err)
	}
	referenceBounds := reference.Bounds()
	if referenceBounds.Empty() {
		t.Fatalf("same-name PNG reference has empty bounds: %v", referenceBounds)
	}

	var output bytes.Buffer
	_, err = RenderPNG(source, &output, Options{
		Width:  referenceBounds.Dx(),
		Height: referenceBounds.Dy(),
	})
	if err != nil {
		t.Fatalf("render brand-parsinta EPS at reference dimensions: %v", err)
	}
	rendered, err := png.Decode(bytes.NewReader(output.Bytes()))
	if err != nil {
		t.Fatalf("decode rendered brand-parsinta PNG: %v", err)
	}
	if got, want := rendered.Bounds().Size(), referenceBounds.Size(); got != want {
		t.Fatalf("rendered PNG dimensions = %v; reference dimensions = %v", got, want)
	}
	if similarity := rasterForegroundIoU(rendered, reference); similarity < 0.70 {
		t.Fatalf("rendered inline-image EPS foreground overlap with same-name PNG reference = %.3f; want at least 0.700", similarity)
	}
}


// TestRenderEPSBrandParsintaInlineASCII85JPEGMatchesPNGReference compares
// lossy JPEG output with the repository's same-name PNG reference. The render
// uses the reference dimensions so the foreground overlap measures backend
// content rather than a resolution or page-scale difference.
func TestRenderEPSBrandParsintaInlineASCII85JPEGMatchesPNGReference(t *testing.T) {
	const fixtureDir = "../eps/icons/outline"
	source, err := os.ReadFile(filepath.Join(fixtureDir, "brand-parsinta.eps"))
	if err != nil {
		t.Fatalf("read brand-parsinta EPS fixture: %v", err)
	}
	referenceData, err := os.ReadFile(filepath.Join(fixtureDir, "brand-parsinta.png"))
	if err != nil {
		t.Fatalf("read same-name brand-parsinta PNG reference: %v", err)
	}
	reference, err := png.Decode(bytes.NewReader(referenceData))
	if err != nil {
		t.Fatalf("decode same-name brand-parsinta PNG reference: %v", err)
	}
	referenceBounds := reference.Bounds()
	if referenceBounds.Empty() {
		t.Fatalf("same-name PNG reference has empty bounds: %v", referenceBounds)
	}

	options := Options{
		Width:  referenceBounds.Dx(),
		Height: referenceBounds.Dy(),
	}
	var output bytes.Buffer
	info, err := RenderJPEG(source, &output, 95, color.White, options)
	if err != nil {
		t.Fatalf("render brand-parsinta EPS as JPEG at reference dimensions: %v", err)
	}

	// Exercise the Reader API with the same explicit output geometry and
	// quality, not only its default-size parity path.
	var readerOutput bytes.Buffer
	readerInfo, err := RenderJPEGReader(bytes.NewReader(source), &readerOutput, 95, color.White,
		Options{Width: options.Width, Height: options.Height, MaxInputBytes: int64(len(source))})
	if err != nil {
		t.Fatalf("render brand-parsinta EPS as JPEG through Reader at reference dimensions: %v", err)
	}
	if readerInfo.Format != info.Format || readerInfo.Pages != info.Pages {
		t.Fatalf("JPEG Reader info = %+v; byte-slice info = %+v", readerInfo, info)
	}
	if !bytes.Equal(readerOutput.Bytes(), output.Bytes()) {
		t.Fatalf("JPEG Reader output differs from byte-slice output at reference dimensions: got %d bytes; want %d",
			readerOutput.Len(), output.Len())
	}
	rendered, err := jpeg.Decode(bytes.NewReader(output.Bytes()))
	if err != nil {
		t.Fatalf("decode rendered brand-parsinta JPEG: %v", err)
	}
	if got, want := rendered.Bounds().Size(), referenceBounds.Size(); got != want {
		t.Fatalf("rendered JPEG dimensions = %v; reference dimensions = %v", got, want)
	}
	if similarity := rasterForegroundIoU(rendered, reference); similarity < 0.70 {
		t.Fatalf("rendered inline-image EPS JPEG foreground overlap with same-name PNG reference = %.3f; want at least 0.700", similarity)
	}

	// Foreground overlap alone can miss color shifts and broad tonal changes.
	// Compare all decoded RGB samples against the PNG reference after
	// compositing its transparency over the same white JPEG background.
	var totalDifference uint64
	var channelSamples uint64
	for y := 0; y < referenceBounds.Dy(); y++ {
		for x := 0; x < referenceBounds.Dx(); x++ {
			gotR, gotG, gotB, _ := rendered.At(rendered.Bounds().Min.X+x, rendered.Bounds().Min.Y+y).RGBA()
			wantR, wantG, wantB, wantA := reference.At(referenceBounds.Min.X+x, referenceBounds.Min.Y+y).RGBA()
			wantR += 0xffff - wantA
			wantG += 0xffff - wantA
			wantB += 0xffff - wantA
			if wantR > 0xffff {
				wantR = 0xffff
			}
			if wantG > 0xffff {
				wantG = 0xffff
			}
			if wantB > 0xffff {
				wantB = 0xffff
			}
			for _, pair := range [][2]uint32{
				{gotR >> 8, wantR >> 8},
				{gotG >> 8, wantG >> 8},
				{gotB >> 8, wantB >> 8},
			} {
				difference := pair[0]
				if difference > pair[1] {
					difference -= pair[1]
				} else {
					difference = pair[1] - difference
				}
				totalDifference += uint64(difference)
				channelSamples++
			}
		}
	}
	meanAbsoluteError := float64(totalDifference) / float64(channelSamples)
	const maxMeanRGBError = 32.0
	if meanAbsoluteError > maxMeanRGBError {
		t.Fatalf("rendered JPEG RGB mean absolute error against same-name PNG reference = %.2f/255; want <= %.2f/255",
			meanAbsoluteError, maxMeanRGBError)
	}
}


// TestRenderEPSBrandParsintaInlineASCII85PDFPageSelectionMatchesEPSBounds
// verifies that PDF page selection preserves the real EPS page geometry.
func TestRenderEPSBrandParsintaInlineASCII85PDFPageSelectionMatchesEPSBounds(t *testing.T) {
	source, err := os.ReadFile(filepath.Join("..", "eps", "icons", "outline", "brand-parsinta.eps"))
	if err != nil {
		t.Fatalf("read brand-parsinta EPS fixture: %v", err)
	}
	info, err := document.Parse(source)
	if err != nil {
		t.Fatalf("parse brand-parsinta EPS page bounds: %v", err)
	}
	bounds, ok := info.PageBounds()
	if !ok {
		t.Fatal("brand-parsinta EPS has no page bounds")
	}

	var output bytes.Buffer
	if _, err := RenderPDFPageSelection(source, &output, Options{}, "1"); err != nil {
		t.Fatalf("render brand-parsinta EPS page selection to PDF: %v", err)
	}
	if !bytes.HasPrefix(output.Bytes(), []byte("%PDF-")) {
		t.Fatal("rendered page-selection output has no PDF signature")
	}
	contentsAt := bytes.Index(output.Bytes(), []byte("/Contents "))
	if contentsAt < 0 {
		t.Fatal("rendered page-selection PDF has no page content reference")
	}
	var contentObject int
	if _, err := fmt.Sscanf(string(output.Bytes()[contentsAt:]), "/Contents %d 0 R", &contentObject); err != nil || contentObject <= 0 {
		t.Fatalf("parse page-selection PDF content object reference: object=%d err=%v", contentObject, err)
	}
	contentStream := pdfPageContentForSelectionTest(t, output.Bytes(), contentObject)
	if len(bytes.TrimSpace(contentStream)) == 0 {
		t.Fatal("rendered page-selection PDF has an empty page content stream")
	}
	imageObject := pdfPageImageObjectForSelectionTest(t, output.Bytes(), contentStream)
	imageSamples, imageChannels := pdfImageSamplesForSelectionTest(t, output.Bytes(), imageObject)
	distinctPixels := make(map[string]struct{})
	for offset := 0; offset < len(imageSamples); offset += imageChannels {
		distinctPixels[string(imageSamples[offset:offset+imageChannels])] = struct{}{}
		if len(distinctPixels) >= 2 {
			break
		}
	}
	if len(distinctPixels) < 2 {
		t.Fatalf("rendered PDF image object %d contains only one distinct pixel value across %d pixels; want visible non-uniform image content", imageObject, len(imageSamples)/imageChannels)
	}
	width, height, err := pdfMediaBoxSize(output.Bytes())
	if err != nil {
		t.Fatalf("read rendered page-selection PDF MediaBox: %v", err)
	}
	const tolerance = 0.01
	widthError := width - bounds.Width()
	if widthError < 0 {
		widthError = -widthError
	}
	heightError := height - bounds.Height()
	if heightError < 0 {
		heightError = -heightError
	}
	if widthError > tolerance || heightError > tolerance {
		t.Fatalf("page-selection PDF MediaBox = %.4f x %.4f pt; EPS page bounds = %.4f x %.4f pt (tolerance %.4f)",
			width, height, bounds.Width(), bounds.Height(), tolerance)
	}

	// The repository's same-name PDF is an independent reference for the
	// selected EPS page geometry; compare its physical page size as well.
	referencePDF, err := os.ReadFile(filepath.Join("..", "eps", "icons", "outline", "brand-parsinta.pdf"))
	if err != nil {
		t.Fatalf("read same-name brand-parsinta PDF reference: %v", err)
	}
	if !bytes.HasPrefix(referencePDF, []byte("%PDF-")) {
		t.Fatal("same-name brand-parsinta PDF reference has no PDF signature")
	}
	referenceWidth, referenceHeight, err := pdfMediaBoxSize(referencePDF)
	if err != nil {
		t.Fatalf("read same-name brand-parsinta PDF reference MediaBox: %v", err)
	}
	// The checked-in PDF is a full-page document (A4), not a cropped
	// 180x180 pt EPS page. Require it to contain the source page dimensions
	// rather than incorrectly demanding identical MediaBox dimensions.
	if referenceWidth < bounds.Width() || referenceHeight < bounds.Height() {
		t.Fatalf("same-name PDF reference MediaBox = %.4f x %.4f pt; cannot contain EPS page bounds %.4f x %.4f pt",
			referenceWidth, referenceHeight, bounds.Width(), bounds.Height())
	}
}


// TestRenderEPSBrandParsintaSVGEmbedsDecodableImage verifies that the real
// streamed ASCII85/Flate EPS image reaches SVG as a usable PNG payload rather
// than merely producing an image element with an empty or malformed URI.
func TestRenderEPSBrandParsintaSVGEmbedsDecodableImage(t *testing.T) {
	const fixtureDir = "../eps/icons/outline"
	source, err := os.ReadFile(filepath.Join(fixtureDir, "brand-parsinta.eps"))
	if err != nil {
		t.Fatalf("read brand-parsinta EPS fixture: %v", err)
	}

	var output bytes.Buffer
	if _, err := RenderSVG(source, &output, Options{}); err != nil {
		t.Fatalf("render brand-parsinta EPS as SVG: %v", err)
	}

	var svg svgTestImageDocument
	if err := xml.Unmarshal(output.Bytes(), &svg); err != nil {
		t.Fatalf("decode rendered SVG XML: %v", err)
	}
	if len(svg.Images) == 0 {
		t.Fatal("rendered SVG contains no embedded image elements")
	}

	// Compare the decoded raster against the same-name SVG reference.
	referenceData, err := os.ReadFile(filepath.Join(fixtureDir, "brand-parsinta.svg"))
	if err != nil {
		t.Fatalf("read same-name brand-parsinta SVG reference: %v", err)
	}
	var referenceSVG svgTestImageDocument
	if err := xml.Unmarshal(referenceData, &referenceSVG); err != nil {
		t.Fatalf("decode same-name brand-parsinta SVG reference: %v", err)
	}
	if len(referenceSVG.Images) == 0 {
		t.Fatal("same-name SVG reference contains no embedded image elements")
	}
	const pngDataURI = "data:image/png;base64,"
	decodeEmbeddedPNG := func(label, href string) image.Image {
		t.Helper()
		if !strings.HasPrefix(href, pngDataURI) {
			t.Fatalf("%s image href is not an embedded PNG data URI", label)
		}
		payload, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(href, pngDataURI))
		if err != nil {
			t.Fatalf("decode %s image data URI: %v", label, err)
		}
		decoded, err := png.Decode(bytes.NewReader(payload))
		if err != nil {
			t.Fatalf("decode %s embedded PNG: %v", label, err)
		}
		return decoded
	}
	gotRaster := decodeEmbeddedPNG("rendered", svg.Images[0].Href)
	wantRaster := decodeEmbeddedPNG("same-name reference", referenceSVG.Images[0].Href)
	if got, want := gotRaster.Bounds().Size(), wantRaster.Bounds().Size(); got != want {
		t.Fatalf("rendered SVG embedded PNG dimensions = %v; same-name SVG reference dimensions = %v", got, want)
	}
	if similarity := rasterForegroundIoU(gotRaster, wantRaster); similarity < 0.70 {
		t.Fatalf("rendered SVG embedded PNG foreground overlap with same-name SVG reference = %.3f; want at least 0.700", similarity)
	}

	// Also compare the SVG payload with the independent same-name PNG file,
	// so this check validates cross-format raster content rather than only two
	// SVG containers that may share the same embedded source image.
	pngReferenceData, err := os.ReadFile(filepath.Join(fixtureDir, "brand-parsinta.png"))
	if err != nil {
		t.Fatalf("read same-name brand-parsinta PNG reference: %v", err)
	}
	pngReference, err := png.Decode(bytes.NewReader(pngReferenceData))
	if err != nil {
		t.Fatalf("decode same-name brand-parsinta PNG reference: %v", err)
	}
	if similarity := rasterForegroundIoUResampled(gotRaster, pngReference); similarity < 0.70 {
		t.Fatalf("rendered SVG embedded PNG foreground overlap with same-name PNG reference after resolution normalization = %.3f; want at least 0.700 (SVG payload %v, PNG reference %v)",
			similarity, gotRaster.Bounds().Size(), pngReference.Bounds().Size())
	}

	viewWidth, viewHeight, err := svgViewBoxSize(output.Bytes())
	if err != nil {
		t.Fatalf("read rendered SVG viewBox: %v", err)
	}
	imageMinX, imageMinY := math.Inf(1), math.Inf(1)
	imageMaxX, imageMaxY := math.Inf(-1), math.Inf(-1)

	decodedImages := 0
	for index, element := range svg.Images {
		const prefix = "data:image/png;base64,"
		if !strings.HasPrefix(element.Href, prefix) {
			t.Fatalf("SVG image %d href is not an embedded PNG data URI", index)
		}
		payload, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(element.Href, prefix))
		if err != nil {
			t.Fatalf("decode SVG image %d data URI: %v", index, err)
		}
		decoded, err := png.Decode(bytes.NewReader(payload))
		if err != nil {
			t.Fatalf("decode SVG image %d PNG payload: %v", index, err)
		}
		bounds := decoded.Bounds()
		if bounds.Empty() || bounds.Dx() != element.Width || bounds.Dy() != element.Height {
			t.Fatalf("SVG image %d payload bounds = %v; element dimensions = %dx%d",
				index, bounds, element.Width, element.Height)
		}

		// The embedded pixels are only useful when the SVG affine transform
		// places them in a non-degenerate, finite coordinate system.
		var matrix [6]float64
		if count, err := fmt.Sscanf(element.Transform, "matrix(%f %f %f %f %f %f)",
			&matrix[0], &matrix[1], &matrix[2], &matrix[3], &matrix[4], &matrix[5]); err != nil || count != len(matrix) {
			t.Fatalf("parse SVG image %d transform %q: read %d coefficients, %v",
				index, element.Transform, count, err)
		}
		for component, value := range matrix {
			if math.IsNaN(value) || math.IsInf(value, 0) {
				t.Fatalf("SVG image %d transform component %d is not finite: %v", index, component, matrix)
			}
		}
		determinant := matrix[0]*matrix[3] - matrix[1]*matrix[2]
		if math.IsNaN(determinant) || math.IsInf(determinant, 0) || determinant == 0 {
			t.Fatalf("SVG image %d transform is singular or invalid: %v (determinant %g)", index, matrix, determinant)
		}

		// Include all four transformed image corners. This catches finite,
		// invertible matrices that nevertheless place the raster off-page or
		// scale it to the wrong physical size.
		for _, corner := range [][2]float64{
			{0, 0}, {float64(element.Width), 0},
			{0, float64(element.Height)}, {float64(element.Width), float64(element.Height)},
		} {
			x := matrix[0]*corner[0] + matrix[2]*corner[1] + matrix[4]
			y := matrix[1]*corner[0] + matrix[3]*corner[1] + matrix[5]
			if math.IsNaN(x) || math.IsInf(x, 0) || math.IsNaN(y) || math.IsInf(y, 0) {
				t.Fatalf("SVG image %d transformed corner %v is not finite: (%g, %g)", index, corner, x, y)
			}
			imageMinX, imageMinY = math.Min(imageMinX, x), math.Min(imageMinY, y)
			imageMaxX, imageMaxY = math.Max(imageMaxX, x), math.Max(imageMaxY, y)
		}

		colors := make(map[color.RGBA]struct{})
		visible := 0
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				pixel := color.RGBAModel.Convert(decoded.At(x, y)).(color.RGBA)
				if pixel.A != 0 {
					visible++
				}
				colors[pixel] = struct{}{}
			}
		}
		if visible == 0 || len(colors) < 2 {
			t.Fatalf("SVG image %d payload has %d visible pixels and %d distinct colors; want visible non-uniform content",
				index, visible, len(colors))
		}
		decodedImages++
	}
	if decodedImages == 0 {
		t.Fatal("rendered SVG has no decodable embedded PNG image payload")
	}
	const placementTolerance = 0.01
	if math.Abs(imageMinX) > placementTolerance || math.Abs(imageMinY) > placementTolerance ||
		math.Abs(imageMaxX-viewWidth) > placementTolerance || math.Abs(imageMaxY-viewHeight) > placementTolerance {
		t.Fatalf("union of transformed SVG image bounds = [%.4f %.4f %.4f %.4f]; want SVG viewBox [0 0 %.4f %.4f] (tolerance %.2f)",
			imageMinX, imageMinY, imageMaxX, imageMaxY, viewWidth, viewHeight, placementTolerance)
	}
}
