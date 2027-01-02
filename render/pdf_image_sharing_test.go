package render

import (
	"bytes"
	"context"
	"errors"
	"regexp"
	"strconv"
	"testing"

	"github.com/jilieryuyi/go-PostScript/graphics"
)

// TestPDFPageImageSampleSetSharesColorPlanesAcrossDistinctAlphaMasks verifies
// that equal RGB planes are canonicalized independently of each image's alpha
// mask, while alpha planes and image geometry retain their own identities.
func TestPDFPageImageSampleSetSharesColorPlanesAcrossDistinctAlphaMasks(t *testing.T) {
	set := newPDFPageImageSampleSet()
	rgb := []byte{255, 0, 0, 0, 255, 0}
	alphaA := []byte{255, 0}
	alphaB := []byte{255, 255}

	first := pdfVectorPage{images: []pdfImageResource{{
		Width: 2, Height: 1, RGB: append([]byte(nil), rgb...), Alpha: append([]byte(nil), alphaA...),
	}}}
	second := pdfVectorPage{images: []pdfImageResource{{
		Width: 2, Height: 1, RGB: append([]byte(nil), rgb...), Alpha: append([]byte(nil), alphaB...),
	}}}
	set.sharePage(&first)
	set.sharePage(&second)

	if &first.images[0].RGB[0] != &second.images[0].RGB[0] {
		t.Fatal("equal RGB planes were not shared across distinct alpha masks")
	}
	if &first.images[0].Alpha[0] == &second.images[0].Alpha[0] {
		t.Fatal("different alpha planes were incorrectly shared")
	}

	third := pdfVectorPage{images: []pdfImageResource{{
		Width: 2, Height: 1, RGB: append([]byte(nil), rgb...), Alpha: append([]byte(nil), alphaA...),
	}}}
	set.sharePage(&third)
	if &first.images[0].RGB[0] != &third.images[0].RGB[0] {
		t.Fatal("third image did not reuse the canonical RGB plane")
	}
	if &first.images[0].Alpha[0] != &third.images[0].Alpha[0] {
		t.Fatal("equal alpha planes were not shared")
	}

	differentGeometry := pdfVectorPage{images: []pdfImageResource{{
		Width: 1, Height: 2, RGB: append([]byte(nil), rgb...), Alpha: append([]byte(nil), alphaA...),
	}}}
	set.sharePage(&differentGeometry)
	if &first.images[0].RGB[0] == &differentGeometry.images[0].RGB[0] {
		t.Fatal("equal bytes with different image geometry were incorrectly shared")
	}
}

// TestPDFImageRenderingDigestSeparatesInterpolationModes verifies that image
// resources with identical samples but different interpolation semantics
// cannot enter the same PDF XObject deduplication bucket.
func TestPDFImageRenderingDigestSeparatesInterpolationModes(t *testing.T) {
	base := [32]byte{1, 2, 3, 5, 8, 13}

	nearest := pdfImageRenderingDigest(base, false)
	if nearest != base {
		t.Fatal("nearest-neighbor image digest should preserve the sample-resource digest")
	}

	interpolated := pdfImageRenderingDigest(base, true)
	if interpolated == base {
		t.Fatal("interpolated image digest must differ from nearest-neighbor digest")
	}
	if again := pdfImageRenderingDigest(base, true); again != interpolated {
		t.Fatal("interpolated image digest is not deterministic")
	}
}


// TestPDFImageRenderingDigestDoesNotAllocate guards the allocation-free
// fixed-size hashing path used for interpolated PDF image resources.
func TestPDFImageRenderingDigestDoesNotAllocate(t *testing.T) {
	base := [32]byte{1, 2, 3, 5, 8, 13}
	var result [32]byte
	allocations := testing.AllocsPerRun(1000, func() {
		result = pdfImageRenderingDigest(base, true)
	})
	if allocations != 0 {
		t.Fatalf("interpolated image digest allocations = %g, want 0", allocations)
	}
	if result == base {
		t.Fatal("interpolated image digest unexpectedly equals the base digest")
	}
}


// TestPDFVectorPagesKeepInterpolationVariantsInSeparateImageObjects verifies
// interpolation-aware deduplication through the multi-page PDF serializer.
// Equal samples with equal interpolation settings share one XObject, while
// the nearest-neighbor and interpolated variants remain separate objects.
func TestPDFVectorPagesKeepInterpolationVariantsInSeparateImageObjects(t *testing.T) {
	newPage := func(interpolate bool) pdfVectorPage {
		return pdfVectorPage{
			content: []byte("/Im0 Do"),
			images: []pdfImageResource{{
				Name: "Im0", Width: 1, Height: 1, ColorSpace: graphics.ImageColorSpaceRGB,
				RGB: []byte{32, 96, 160}, Interpolate: interpolate,
			}},
		}
	}

	pdf, err := buildVectorPagesPDF([]pdfVectorPage{
		newPage(false),
		newPage(true),
		newPage(true),
	}, 1, 1)
	if err != nil {
		t.Fatalf("build multi-page PDF: %v", err)
	}

	imageObjects := bytes.Count(pdf, []byte("/Subtype /Image"))
	if imageObjects != 2 {
		t.Fatalf("image XObject count = %d, want 2 (one per interpolation mode)", imageObjects)
	}
	interpolationEntries := bytes.Count(pdf, []byte("/Interpolate true"))
	if interpolationEntries != 1 {
		t.Fatalf("true interpolation entries = %d, want 1", interpolationEntries)
	}

	// Verify page-local references: the interpolated pages share one object.
	resourceReference := regexp.MustCompile("/XObject << /Im0 ([0-9]+) 0 R >>")
	matches := resourceReference.FindAllSubmatch(pdf, -1)
	if len(matches) != 3 {
		t.Fatalf("page image resource references = %d, want 3", len(matches))
	}
	objects := make([]int, len(matches))
	for index, match := range matches {
		object, parseErr := strconv.Atoi(string(match[1]))
		if parseErr != nil {
			t.Fatalf("parse page %d image object number: %v", index+1, parseErr)
		}
		objects[index] = object
	}
	if objects[1] != objects[2] {
		t.Fatalf("interpolated pages reference objects %d and %d; want one shared object", objects[1], objects[2])
	}
	if objects[0] == objects[1] {
		t.Fatalf("different interpolation modes share image object %d", objects[0])
	}
}

// TestPDFVectorPagesKeepSoftMaskSharingAcrossInterpolationVariants verifies
// that interpolation separates color image XObjects without duplicating an
// otherwise identical soft-mask XObject.
func TestPDFVectorPagesKeepSoftMaskSharingAcrossInterpolationVariants(t *testing.T) {
	newPage := func(interpolate bool) pdfVectorPage {
		return pdfVectorPage{
			content: []byte("/Im0 Do"),
			images: []pdfImageResource{{
				Name: "Im0", Width: 2, Height: 1,
				ColorSpace: graphics.ImageColorSpaceRGB,
				RGB: []byte{24, 80, 144, 192, 160, 112},
				Alpha: []byte{64, 224},
				Interpolate: interpolate,
			}},
		}
	}

	pdf, err := buildVectorPagesPDF([]pdfVectorPage{
		newPage(false),
		newPage(true),
	}, 2, 1)
	if err != nil {
		t.Fatalf("build multi-page PDF: %v", err)
	}

	if count := bytes.Count(pdf, []byte("/Subtype /Image")); count != 3 {
		t.Fatalf("image XObject count = %d, want 3 (two interpolation variants and one shared soft mask)", count)
	}
	if count := bytes.Count(pdf, []byte("/Interpolate true")); count != 1 {
		t.Fatalf("true interpolation entries = %d, want 1", count)
	}

	pageReferences := regexp.MustCompile("/XObject << /Im0 ([0-9]+) 0 R >>").FindAllSubmatch(pdf, -1)
	if len(pageReferences) != 2 {
		t.Fatalf("page image references = %d, want 2", len(pageReferences))
	}
	if bytes.Equal(pageReferences[0][1], pageReferences[1][1]) {
		t.Fatalf("different interpolation modes share image object %s", pageReferences[0][1])
	}

	softMaskReferences := regexp.MustCompile("/SMask ([0-9]+) 0 R").FindAllSubmatch(pdf, -1)
	if len(softMaskReferences) != 2 {
		t.Fatalf("soft-mask references = %d, want 2", len(softMaskReferences))
	}
	if !bytes.Equal(softMaskReferences[0][1], softMaskReferences[1][1]) {
		t.Fatalf("equal alpha planes use different soft-mask objects %s and %s",
			softMaskReferences[0][1], softMaskReferences[1][1])
	}
}

// TestPDFVectorPagesSeparateSoftMasksWhenInterpolationAndAlphaDiffer verifies
// that image interpolation and alpha identity are independent PDF resource
// dimensions: matching alpha is shared across interpolation variants, while
// a different alpha plane receives a distinct soft-mask object.
func TestPDFVectorPagesSeparateSoftMasksWhenInterpolationAndAlphaDiffer(t *testing.T) {
	newPage := func(interpolate bool, alpha []byte) pdfVectorPage {
		return pdfVectorPage{
			content: []byte("/Im0 Do"),
			images: []pdfImageResource{{
				Name: "Im0", Width: 2, Height: 1,
				ColorSpace: graphics.ImageColorSpaceRGB,
				RGB: []byte{24, 80, 144, 192, 160, 112},
				Alpha: append([]byte(nil), alpha...),
				Interpolate: interpolate,
			}},
		}
	}

	pdf, err := buildVectorPagesPDF([]pdfVectorPage{
		newPage(false, []byte{64, 224}),
		newPage(true, []byte{64, 224}),
		newPage(true, []byte{64, 192}),
	}, 2, 1)
	if err != nil {
		t.Fatalf("build multi-page PDF: %v", err)
	}

	if count := bytes.Count(pdf, []byte("/Subtype /Image")); count != 5 {
		t.Fatalf("image XObject count = %d, want 5 (three color images and two soft masks)", count)
	}
	if count := bytes.Count(pdf, []byte("/Interpolate true")); count != 2 {
		t.Fatalf("true interpolation entries = %d, want 2 (one per distinct alpha plane)", count)
	}

	softMaskReferences := regexp.MustCompile("/SMask ([0-9]+) 0 R").FindAllSubmatch(pdf, -1)
	if len(softMaskReferences) != 3 {
		t.Fatalf("soft-mask references = %d, want 3 (one per color image)", len(softMaskReferences))
	}
	if !bytes.Equal(softMaskReferences[0][1], softMaskReferences[1][1]) {
		t.Fatalf("equal alpha planes across interpolation variants use different masks %s and %s",
			softMaskReferences[0][1], softMaskReferences[1][1])
	}
	if bytes.Equal(softMaskReferences[1][1], softMaskReferences[2][1]) {
		t.Fatalf("different alpha planes unexpectedly share soft-mask object %s", softMaskReferences[1][1])
	}
}

// TestPDFVectorPagesShareSoftMasksAcrossDifferentColorSamples verifies that
// identical alpha planes share one PDF soft-mask object even when their RGB
// image samples differ and therefore require separate image XObjects.
func TestPDFVectorPagesShareSoftMasksAcrossDifferentColorSamples(t *testing.T) {
	newPage := func(name string, rgb []byte) pdfVectorPage {
		return pdfVectorPage{
			content: []byte("/" + name + " Do"),
			images: []pdfImageResource{{
				Name: name, Width: 1, Height: 1, ColorSpace: graphics.ImageColorSpaceRGB,
				RGB: append([]byte(nil), rgb...), Alpha: []byte{127},
			}},
		}
	}

	pdf, err := buildVectorPagesPDF([]pdfVectorPage{
		newPage("Im0", []byte{255, 0, 0}),
		newPage("Im1", []byte{0, 0, 255}),
	}, 1, 1)
	if err != nil {
		t.Fatalf("build multi-page PDF: %v", err)
	}

	if count := bytes.Count(pdf, []byte("/Subtype /Image")); count != 3 {
		t.Fatalf("image XObject count = %d, want 3 (two color images and one shared soft mask)", count)
	}

	pageReferences := regexp.MustCompile("/XObject << /Im[01] ([0-9]+) 0 R >>").FindAllSubmatch(pdf, -1)
	if len(pageReferences) != 2 {
		t.Fatalf("page image resource references = %d, want 2", len(pageReferences))
	}
	imageObjects := make([]int, len(pageReferences))
	for index, match := range pageReferences {
		object, parseErr := strconv.Atoi(string(match[1]))
		if parseErr != nil {
			t.Fatalf("parse page %d image object number: %v", index+1, parseErr)
		}
		imageObjects[index] = object
	}
	if imageObjects[0] == imageObjects[1] {
		t.Fatalf("different RGB samples unexpectedly share image object %d", imageObjects[0])
	}

	softMaskReferences := regexp.MustCompile("/SMask ([0-9]+) 0 R").FindAllSubmatch(pdf, -1)
	if len(softMaskReferences) != 2 {
		t.Fatalf("soft-mask references = %d, want 2 (one from each color image)", len(softMaskReferences))
	}
	firstMask, err := strconv.Atoi(string(softMaskReferences[0][1]))
	if err != nil {
		t.Fatalf("parse first soft-mask object number: %v", err)
	}
	secondMask, err := strconv.Atoi(string(softMaskReferences[1][1]))
	if err != nil {
		t.Fatalf("parse second soft-mask object number: %v", err)
	}
	if firstMask != secondMask {
		t.Fatalf("equal alpha planes reference soft-mask objects %d and %d; want one shared object", firstMask, secondMask)
	}
}


// TestPDFVectorPagesKeepSoftMasksSeparateAcrossDifferentDimensions verifies
// that equal alpha bytes are not shared when their image geometry differs.
func TestPDFVectorPagesKeepSoftMasksSeparateAcrossDifferentDimensions(t *testing.T) {
	newPage := func(name string, width, height int, rgb []byte) pdfVectorPage {
		return pdfVectorPage{
			content: []byte("/" + name + " Do"),
			images: []pdfImageResource{{
				Name: name, Width: width, Height: height,
				ColorSpace: graphics.ImageColorSpaceRGB,
				RGB: append([]byte(nil), rgb...), Alpha: []byte{64, 192},
			}},
		}
	}

	pdf, err := buildVectorPagesPDF([]pdfVectorPage{
		newPage("Im0", 1, 2, []byte{255, 0, 0, 0, 255, 0}),
		newPage("Im1", 2, 1, []byte{0, 0, 255, 255, 255, 0}),
	}, 2, 2)
	if err != nil {
		t.Fatalf("build multi-page PDF: %v", err)
	}

	if count := bytes.Count(pdf, []byte("/Subtype /Image")); count != 4 {
		t.Fatalf("image XObject count = %d, want 4 (two color images and two geometry-specific soft masks)", count)
	}

	softMaskReferences := regexp.MustCompile("/SMask ([0-9]+) 0 R").FindAllSubmatch(pdf, -1)
	if len(softMaskReferences) != 2 {
		t.Fatalf("soft-mask references = %d, want 2", len(softMaskReferences))
	}
	objects := make([]int, len(softMaskReferences))
	for index, match := range softMaskReferences {
		object, parseErr := strconv.Atoi(string(match[1]))
		if parseErr != nil {
			t.Fatalf("parse page %d soft-mask object number: %v", index+1, parseErr)
		}
		objects[index] = object
	}
	if objects[0] == objects[1] {
		t.Fatalf("soft masks with different dimensions unexpectedly share object %d", objects[0])
	}
}


// TestPDFSoftMaskLookupChecksGeometryAndAlphaAcrossCandidates verifies that
// both soft-mask lookup paths distinguish equal alpha bytes by image geometry,
// reject alpha mismatches, and preserve context cancellation.
func TestPDFSoftMaskLookupChecksGeometryAndAlphaAcrossCandidates(t *testing.T) {
	alpha := []byte{64, 192}
	candidates := []pdfSoftMaskReference{
		{width: 2, height: 1, alpha: append([]byte(nil), alpha...), object: 10},
		{width: 1, height: 2, alpha: append([]byte(nil), alpha...), object: 11},
	}

	for _, test := range []struct {
		name          string
		width, height int
		alpha         []byte
		wantObject    int
		wantFound     bool
	}{
		{name: "first geometry", width: 2, height: 1, alpha: alpha, wantObject: 10, wantFound: true},
		{name: "transposed geometry", width: 1, height: 2, alpha: alpha, wantObject: 11, wantFound: true},
		{name: "different alpha", width: 2, height: 1, alpha: []byte{64, 193}},
	} {
		t.Run(test.name, func(t *testing.T) {
			object, found, err := findPDFSoftMaskResourceContext(nil, candidates, test.width, test.height, test.alpha)
			if err != nil {
				t.Fatalf("find soft-mask resource: %v", err)
			}
			if object != test.wantObject || found != test.wantFound {
				t.Fatalf("lookup = (%d, %t), want (%d, %t)", object, found, test.wantObject, test.wantFound)
			}
		})
	}

	objects := map[int]pdfImageResource{
		4: {ObjectNumber: 4, Width: 2, Height: 1, Alpha: append([]byte(nil), alpha...), SoftMaskObjectNumber: 14},
		6: {ObjectNumber: 6, Width: 1, Height: 2, Alpha: append([]byte(nil), alpha...), SoftMaskObjectNumber: 16},
	}
	object, found, err := findPDFSoftMaskResourceObjectContext(nil, []int{4, 6}, objects, 1, 2, alpha)
	if err != nil {
		t.Fatalf("find object-backed soft-mask resource: %v", err)
	}
	if object != 16 || !found {
		t.Fatalf("object-backed lookup = (%d, %t), want (16, true)", object, found)
	}

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := findPDFSoftMaskResourceContext(ctx, candidates, 2, 1, alpha); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled lookup error = %v, want context.Canceled", err)
	}
	if _, _, err := findPDFSoftMaskResourceObjectContext(ctx, []int{4}, objects, 2, 1, alpha); !errors.Is(err, context.Canceled) {
		t.Fatalf("canceled object-backed lookup error = %v, want context.Canceled", err)
	}
}


// TestRenderPDFPagesPreserveImageInterpolationAndShareMatchingXObjects exercises
// ImageType 1 interpolation through the PostScript interpreter and PDF page
// collector, rather than constructing serializer resources directly.
func TestRenderPDFPagesPreserveImageInterpolationAndShareMatchingXObjects(t *testing.T) {
	source := []byte(`%!PS-Adobe-3.0
%%Pages: 3
%%BoundingBox: 0 0 2 1
%%Page: nearest 1
8 dict dup /ImageType 1 put dup /Width 2 put dup /Height 1 put
dup /BitsPerComponent 8 put dup /ImageMatrix [2 0 0 -1 0 1] put
dup /ColorSpace /DeviceGray put dup /Interpolate false put
dup /DataSource <4080> put image
showpage
%%Page: interpolated-a 2
8 dict dup /ImageType 1 put dup /Width 2 put dup /Height 1 put
dup /BitsPerComponent 8 put dup /ImageMatrix [2 0 0 -1 0 1] put
dup /ColorSpace /DeviceGray put dup /Interpolate true put
dup /DataSource <4080> put image
showpage
%%Page: interpolated-b 3
8 dict dup /ImageType 1 put dup /Width 2 put dup /Height 1 put
dup /BitsPerComponent 8 put dup /ImageMatrix [2 0 0 -1 0 1] put
dup /ColorSpace /DeviceGray put dup /Interpolate true put
dup /DataSource <4080> put image
showpage
%%EOF
`)
	var output bytes.Buffer
	info, err := RenderPDFPageSelection(source, &output, Options{}, "1,2,3")
	if err != nil {
		t.Fatalf("RenderPDFPageSelection: %v", err)
	}
	if info.Pages != 3 {
		t.Fatalf("rendered pages = %d; want 3", info.Pages)
	}
	pdf := output.Bytes()
	if count := bytes.Count(pdf, []byte("/Subtype /Image")); count != 2 {
		t.Fatalf("image XObject count = %d; want 2 (nearest and interpolated)", count)
	}
	if count := bytes.Count(pdf, []byte("/Interpolate true")); count != 1 {
		t.Fatalf("true interpolation entries = %d; want 1 shared interpolated XObject", count)
	}
	references := regexp.MustCompile("/XObject << /Im[0-9]+ ([0-9]+) 0 R >>").FindAllSubmatch(pdf, -1)
	if len(references) != 3 {
		t.Fatalf("page image references = %d; want 3", len(references))
	}
	objects := make([]string, len(references))
	for index, match := range references {
		objects[index] = string(match[1])
	}
	if objects[1] != objects[2] {
		t.Fatalf("equal interpolated pages reference objects %s and %s; want shared object", objects[1], objects[2])
	}
	if objects[0] == objects[1] {
		t.Fatalf("nearest and interpolated pages share image object %s", objects[0])
	}
	streams := decodePDFFlateImageStreams(t, pdf, "/DeviceGray")
	if len(streams) != 2 {
		t.Fatalf("grayscale image streams = %d; want 2", len(streams))
	}
	for index, samples := range streams {
		if !bytes.Equal(samples, []byte{0x40, 0x80}) {
			t.Fatalf("grayscale stream %d = %v; want [64 128]", index, samples)
		}
	}
}


// TestPDFVectorImageSoftMaskPreservesAlphaSamples verifies that the PDF
// serializer writes the exact alpha sample plane into its DeviceGray soft-mask
// XObject, rather than only emitting a structurally valid /SMask reference.
func TestPDFVectorImageSoftMaskPreservesAlphaSamples(t *testing.T) {
	const (
		width  = 4
		height = 1
	)
	wantRGB := []byte{
		0x12, 0x34, 0x56,
		0x23, 0x45, 0x67,
		0x34, 0x56, 0x78,
		0x45, 0x67, 0x89,
	}
	wantAlpha := []byte{0x00, 0x40, 0x80, 0xff}
	pdf, err := buildVectorPagesPDF([]pdfVectorPage{{
		content: []byte("/Im0 Do"),
		images: []pdfImageResource{{
			Name: "Im0", Width: width, Height: height,
			ColorSpace: graphics.ImageColorSpaceRGB,
			RGB: append([]byte(nil), wantRGB...),
			Alpha: append([]byte(nil), wantAlpha...),
		}},
	}}, width, height)
	if err != nil {
		t.Fatalf("build PDF with alpha image: %v", err)
	}

	imageReferences := regexp.MustCompile(`/XObject << /Im0 ([0-9]+) 0 R >>`).FindSubmatch(pdf)
	if len(imageReferences) != 2 {
		t.Fatalf("PDF image resource reference = %q; want one image object", imageReferences)
	}
	imageObject, err := strconv.Atoi(string(imageReferences[1]))
	if err != nil || imageObject <= 0 {
		t.Fatalf("parse PDF image object number: value=%q err=%v", imageReferences[1], err)
	}
	gotRGB, channels := pdfImageSamplesForSelectionTest(t, pdf, imageObject)
	if channels != 3 || !bytes.Equal(gotRGB, wantRGB) {
		t.Fatalf("decoded PDF RGB samples = %v (channels %d); want %v (3 channels)", gotRGB, channels, wantRGB)
	}

	imageHeader := []byte(fmt.Sprintf("%d 0 obj\n", imageObject))
	imageStart := bytes.Index(pdf, imageHeader)
	if imageStart < 0 {
		t.Fatalf("PDF image object %d is missing", imageObject)
	}
	imageBodyStart := imageStart + len(imageHeader)
	streamAt := bytes.Index(pdf[imageBodyStart:], []byte("\nstream\n"))
	if streamAt < 0 {
		t.Fatalf("PDF image object %d has no stream", imageObject)
	}
	imageDictionary := pdf[imageBodyStart : imageBodyStart+streamAt]
	maskReference := regexp.MustCompile(`/SMask ([0-9]+) 0 R`).FindSubmatch(imageDictionary)
	if len(maskReference) != 2 {
		t.Fatalf("PDF image object %d has no indirect soft-mask reference", imageObject)
	}
	maskObject, err := strconv.Atoi(string(maskReference[1]))
	if err != nil || maskObject <= 0 {
		t.Fatalf("parse PDF soft-mask object number: value=%q err=%v", maskReference[1], err)
	}
	gotAlpha, alphaChannels := pdfImageSamplesForSelectionTest(t, pdf, maskObject)
	if alphaChannels != 1 || !bytes.Equal(gotAlpha, wantAlpha) {
		t.Fatalf("decoded PDF soft-mask samples = %v (channels %d); want %v (1 channel)", gotAlpha, alphaChannels, wantAlpha)
	}
}
