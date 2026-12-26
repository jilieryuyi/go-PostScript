package render

import (
	"bytes"
	"compress/zlib"
	"crypto/sha256"
	"fmt"
	"image"
	"image/color"
	"io"
	"strings"
	"testing"

	"github.com/jilieryuyi/go-PostScript/graphics"
	"github.com/jilieryuyi/go-PostScript/raster"
)

func TestPDFVectorImagePreservesClipAffineTransformAndSoftMask(t *testing.T) {
	pixels := image.NewRGBA(image.Rect(3, 4, 5, 5))
	pixels.SetRGBA(3, 4, color.RGBA{R: 64, G: 32, B: 16, A: 128})
	pixels.SetRGBA(4, 4, color.RGBA{R: 7, G: 11, B: 13, A: 255})

	operation := graphics.ImageOperation{
		Pixels: pixels,
		ColorSpace: graphics.ImageColorSpaceRGB,
		Matrix: graphics.Matrix{A: 2, B: 0.5, C: -0.25, D: 3, TX: 4, TY: 5},
		ClipPaths: []graphics.ClipRegion{{
			Rule: graphics.ClipEvenOdd,
			Path: []graphics.Subpath{{
				Points: []graphics.Point{{X: 1, Y: 2}, {X: 5, Y: 2}, {X: 5, Y: 6}},
				Closed: true,
			}},
		}},
	}
	content, _, resources, err := pdfContentOrderedWithImages(
		[]paintEvent{{sequence: 1, image: &operation}},
		10, 10, 100, 100,
	)
	if err != nil {
		t.Fatalf("pdfContentOrderedWithImages: %v", err)
	}
	if len(resources) != 1 {
		t.Fatalf("image resource count = %d, want 1", len(resources))
	}
	resource := resources[0]
	if resource.Width != 2 || resource.Height != 1 {
		t.Fatalf("image dimensions = %dx%d, want 2x1", resource.Width, resource.Height)
	}
	if !bytes.Equal(resource.Alpha, []byte{128, 255}) {
		t.Fatalf("image soft-mask samples = %v, want [128 255]", resource.Alpha)
	}

	wantSequence := []string{
		"q\n",
		"10.000000 0 0 -10.000000 0 100.000000 cm\n",
		"1.000000 2.000000 m\n",
		"5.000000 2.000000 l\n",
		"5.000000 6.000000 l\n",
		"h\nW*\nn\n",
		"4.000000 1.000000 -0.250000 3.000000 4.000000 5.000000 cm\n",
		"/Im1 Do\n",
		"Q\n",
	}
	position := 0
	for _, fragment := range wantSequence {
		relative := bytes.Index(content[position:], []byte(fragment))
		if relative < 0 {
			t.Fatalf("PDF image content is missing or misorders %q: %s", fragment, content)
		}
		position += relative + len(fragment)
	}
}

func TestPDFVectorAndImagePaintOperationsPreserveSequence(t *testing.T) {
	pixels := image.NewRGBA(image.Rect(0, 0, 1, 1))
	pixels.SetRGBA(0, 0, color.RGBA{R: 40, G: 80, B: 120, A: 255})
	imageOperation := graphics.ImageOperation{
		Pixels: pixels,
		Matrix: graphics.Matrix{A: 1, D: 1},
	}
	vectorOperation := func(x float64, fill color.RGBA) *graphics.PaintOperation {
		return &graphics.PaintOperation{
			Path: []graphics.Subpath{{
				Points: []graphics.Point{{X: x, Y: 1}, {X: x + 1, Y: 1}, {X: x + 1, Y: 2}},
				Closed: true,
			}},
			Fill: true,
			FillColor: fill,
		}
	}
	events := []paintEvent{
		{sequence: 1, paint: vectorOperation(1, color.RGBA{R: 255, A: 255})},
		{sequence: 2, image: &imageOperation},
		{sequence: 3, paint: vectorOperation(3, color.RGBA{B: 255, A: 255})},
	}
	content, _, resources, err := pdfContentOrderedWithImages(events, 10, 10, 100, 100)
	if err != nil {
		t.Fatalf("pdfContentOrderedWithImages: %v", err)
	}
	if len(resources) != 1 {
		t.Fatalf("image resource count = %d, want 1", len(resources))
	}
	firstVector := bytes.Index(content, []byte("1.000000 1.000000 m\n"))
	imagePaint := bytes.Index(content, []byte("/Im1 Do\n"))
	secondVector := bytes.Index(content, []byte("3.000000 1.000000 m\n"))
	if firstVector < 0 || imagePaint < 0 || secondVector < 0 {
		t.Fatalf("PDF content is missing an expected paint operation: %s", content)
	}
	if !(firstVector < imagePaint && imagePaint < secondVector) {
		t.Fatalf("PDF paint order = vector@%d image@%d vector@%d, want vector-image-vector: %s",
			firstVector, imagePaint, secondVector, content)
	}
}

func TestPDFRepeatedImagePaintsShareResourceWithoutCollapsingOperations(t *testing.T) {
	pixels := image.NewRGBA(image.Rect(0, 0, 2, 1))
	pixels.SetRGBA(0, 0, color.RGBA{R: 40, G: 80, B: 120, A: 128})
	pixels.SetRGBA(1, 0, color.RGBA{R: 20, G: 60, B: 100, A: 255})
	first := graphics.ImageOperation{
		Pixels: pixels,
		Matrix: graphics.Matrix{A: 2, D: 3, TX: 4, TY: 5},
	}
	second := first
	second.Matrix = graphics.Matrix{A: 5, D: 7, TX: 11, TY: 13}
	content, _, resources, err := pdfContentOrderedWithImages([]paintEvent{
		{sequence: 1, image: &first},
		{sequence: 2, image: &second},
	}, 10, 10, 100, 100)
	if err != nil {
		t.Fatalf("pdfContentOrderedWithImages: %v", err)
	}
	if len(resources) != 1 {
		t.Fatalf("image resource count = %d, want one shared resource", len(resources))
	}
	if resources[0].Width != 2 || resources[0].Height != 1 {
		t.Fatalf("shared image dimensions = %dx%d, want 2x1", resources[0].Width, resources[0].Height)
	}
	if !bytes.Equal(resources[0].Alpha, []byte{128, 255}) {
		t.Fatalf("shared image alpha = %v, want [128 255]", resources[0].Alpha)
	}
	if got := bytes.Count(content, []byte("/Im1 Do\n")); got != 2 {
		t.Fatalf("image paint invocations = %d, want 2: %s", got, content)
	}
	firstMatrix := bytes.Index(content, []byte("10.000000 0 0 -10.000000 0 100.000000 cm\n"))
	firstImageMatrix := bytes.Index(content, []byte("4.000000 0.000000 0.000000 3.000000 4.000000 5.000000 cm\n"))
	secondImageMatrix := bytes.Index(content, []byte("10.000000 0.000000 0.000000 7.000000 11.000000 13.000000 cm\n"))
	if firstMatrix < 0 || firstImageMatrix < 0 || secondImageMatrix < 0 {
		t.Fatalf("PDF content is missing an expected placement matrix: %s", content)
	}
	firstPaint := bytes.Index(content, []byte("/Im1 Do\n"))
	secondPaint := bytes.Index(content[firstPaint+len("/Im1 Do\n"):], []byte("/Im1 Do\n"))
	if firstPaint < 0 || secondPaint < 0 {
		t.Fatalf("PDF content is missing repeated image paints: %s", content)
	}
	secondPaint += firstPaint + len("/Im1 Do\n")
	if !(firstMatrix < firstImageMatrix && firstImageMatrix < firstPaint &&
		firstPaint < secondImageMatrix && secondImageMatrix < secondPaint) {
		t.Fatalf("repeated image paints lost their independent placement/order: %s", content)
	}
}

func TestPDFImagePixelsDigestMatchesSerializedColorSamples(t *testing.T) {
	first := image.NewRGBA(image.Rect(3, 5, 5, 6))
	first.SetRGBA(3, 5, color.RGBA{R: 90, G: 20, B: 10, A: 128})
	first.SetRGBA(4, 5, color.RGBA{R: 40, G: 70, B: 100, A: 255})

	sameGraySamples := image.NewRGBA(image.Rect(3, 5, 5, 6))
	sameGraySamples.SetRGBA(3, 5, color.RGBA{R: 90, G: 110, B: 95, A: 128})
	sameGraySamples.SetRGBA(4, 5, color.RGBA{R: 40, G: 10, B: 5, A: 255})

	firstGray, firstHasAlpha := pdfImagePixelsDigestWithColorSpace(first, graphics.ImageColorSpaceGray)
	secondGray, secondHasAlpha := pdfImagePixelsDigestWithColorSpace(sameGraySamples, graphics.ImageColorSpaceGray)
	if !firstHasAlpha || !secondHasAlpha {
		t.Fatal("translucent DeviceGray images must report alpha")
	}
	if firstGray != secondGray {
		t.Fatal("DeviceGray resource identity must depend on serialized red samples and alpha, not discarded green/blue channels")
	}
	firstRGB, _ := pdfImagePixelsDigestWithColorSpace(first, graphics.ImageColorSpaceRGB)
	secondRGB, _ := pdfImagePixelsDigestWithColorSpace(sameGraySamples, graphics.ImageColorSpaceRGB)
	if firstRGB == secondRGB {
		t.Fatal("DeviceRGB resources with different green/blue samples unexpectedly share identity")
	}

	differentAlpha := image.NewRGBA(image.Rect(3, 5, 5, 6))
	differentAlpha.SetRGBA(3, 5, color.RGBA{R: 90, G: 20, B: 10, A: 96})
	differentAlpha.SetRGBA(4, 5, color.RGBA{R: 40, G: 70, B: 100, A: 255})
	differentGray, _ := pdfImagePixelsDigestWithColorSpace(differentAlpha, graphics.ImageColorSpaceGray)
	if firstGray == differentGray {
		t.Fatal("DeviceGray resources with different alpha samples unexpectedly share identity")
	}

	opaque := image.NewRGBA(image.Rect(0, 0, 1, 1))
	opaque.SetRGBA(0, 0, color.RGBA{R: 1, G: 2, B: 3, A: 255})
	if _, hasAlpha := pdfImagePixelsDigestWithColorSpace(opaque, graphics.ImageColorSpaceRGB); hasAlpha {
		t.Fatal("opaque image unexpectedly reports an alpha plane")
	}
	if _, hasAlpha := pdfImagePixelsAlphaDigest(opaque); hasAlpha {
		t.Fatal("opaque image unexpectedly has an alpha digest")
	}
}

func TestSharePDFPageImageSamplesReusesOnlyIdenticalResources(t *testing.T) {
	first := pdfImageResource{
		Name: "Im1", Width: 2, Height: 1, ColorSpace: graphics.ImageColorSpaceRGB,
		RGB: []byte{255, 0, 0, 0, 255, 0}, Alpha: []byte{255, 128},
	}
	repeated := pdfImageResource{
		Name: "Im7", Width: 2, Height: 1, ColorSpace: graphics.ImageColorSpaceRGB,
		RGB: []byte{255, 0, 0, 0, 255, 0}, Alpha: []byte{255, 128},
	}
	different := pdfImageResource{
		Name: "Im2", Width: 2, Height: 1, ColorSpace: graphics.ImageColorSpaceRGB,
		RGB: []byte{0, 0, 255, 0, 255, 0}, Alpha: []byte{255, 128},
	}
	gray := pdfImageResource{
		Name: "Im3", Width: 2, Height: 1, ColorSpace: graphics.ImageColorSpaceGray,
		Gray: []byte{10, 20},
	}
	pages := []pdfVectorPage{
		{images: []pdfImageResource{first, different}},
		{images: []pdfImageResource{repeated, gray}},
	}

	sharePDFPageImageSamples(pages)

	if &pages[0].images[0].RGB[0] != &pages[1].images[0].RGB[0] {
		t.Fatal("identical RGB samples were not shared across pages")
	}
	if &pages[0].images[0].Alpha[0] != &pages[1].images[0].Alpha[0] {
		t.Fatal("identical alpha samples were not shared across pages")
	}
	if pages[1].images[0].Name != "Im7" {
		t.Fatalf("page-local resource name = %q, want Im7", pages[1].images[0].Name)
	}
	if &pages[0].images[0].RGB[0] == &pages[0].images[1].RGB[0] {
		t.Fatal("different RGB samples unexpectedly share storage")
	}
	if len(pages[1].images[1].Gray) != 2 || pages[1].images[1].Gray[0] != 10 {
		t.Fatalf("gray samples changed: %v", pages[1].images[1].Gray)
	}
}

func TestSharePDFPageImageSamplesDoesNotShareDifferentAlpha(t *testing.T) {
	pages := []pdfVectorPage{
		{images: []pdfImageResource{{Name: "Im1", Width: 1, Height: 1, ColorSpace: graphics.ImageColorSpaceRGB, RGB: []byte{1, 2, 3}, Alpha: []byte{64}}}},
		{images: []pdfImageResource{{Name: "Im1", Width: 1, Height: 1, ColorSpace: graphics.ImageColorSpaceRGB, RGB: []byte{1, 2, 3}, Alpha: []byte{192}}}},
	}
	sharePDFPageImageSamples(pages)
	if &pages[0].images[0].RGB[0] == &pages[1].images[0].RGB[0] {
		t.Fatal("images with different alpha unexpectedly share storage")
	}
}


func TestBuildVectorPagesPDFIsolatesDifferentToUnicodeMappings(t *testing.T) {
	unicodeA := pdfToUnicodeCMap(map[byte]rune{0x41: 'A'})
	unicodeB := pdfToUnicodeCMap(map[byte]rune{0x41: 'B'})
	font := func(cmap []byte) map[string]pdfFontResource {
		return map[string]pdfFontResource{
			"F1": {BaseFont: "Helvetica", ToUnicode: append([]byte(nil), cmap...)},
		}
	}
	content := []byte("/F1 10 Tf\n<41> Tj\n")
	pages := []pdfVectorPage{
		{content: content, fonts: font(unicodeA), width: 10, height: 10},
		{content: append([]byte(nil), content...), fonts: font(unicodeA), width: 10, height: 10},
		{content: append([]byte(nil), content...), fonts: font(unicodeB), width: 10, height: 10},
	}
	pdf, err := buildVectorPagesPDF(pages, 10, 10)
	if err != nil {
		t.Fatalf("buildVectorPagesPDF: %v", err)
	}

	fontObjectForPage := func(pageObject int) int {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", pageObject))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF page object %d is missing", pageObject)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF page object %d is unterminated", pageObject)
		}
		body := string(pdf[start : start+end])
		fontAt := strings.Index(body, "/F1 ")
		if fontAt < 0 {
			t.Fatalf("PDF page object %d has no F1 resource: %s", pageObject, body)
		}
		var object int
		if _, err := fmt.Sscanf(body[fontAt:], "/F1 %d 0 R", &object); err != nil {
			t.Fatalf("parse F1 reference on page object %d: %v", pageObject, err)
		}
		return object
	}

	firstFont := fontObjectForPage(3)
	secondFont := fontObjectForPage(5)
	thirdFont := fontObjectForPage(7)
	if firstFont != secondFont {
		t.Fatalf("identical page font resources use objects %d and %d; want sharing", firstFont, secondFont)
	}
	if firstFont == thirdFont {
		t.Fatalf("different ToUnicode mappings unexpectedly share font object %d", firstFont)
	}
	if got := bytes.Count(pdf, []byte("/Type /Font")); got != 2 {
		t.Fatalf("serialized font objects = %d; want 2 distinct mappings", got)
	}
	if got := bytes.Count(pdf, []byte("/ToUnicode ")); got != 2 {
		t.Fatalf("font ToUnicode references = %d; want 2", got)
	}
	for _, mapping := range [][]byte{[]byte("<41> <0041>"), []byte("<41> <0042>")} {
		if !bytes.Contains(pdf, mapping) {
			t.Errorf("PDF is missing ToUnicode mapping %q", mapping)
		}
	}
}


func TestPDFFontResourceSerializationKeyIncludesEncodingAndBaseFont(t *testing.T) {
	base := pdfFontResource{BaseFont: "Helvetica"}
	baseKey := pdfFontResourceSerializationKey(base)

	identical := pdfFontResource{BaseFont: "Helvetica"}
	if got := pdfFontResourceSerializationKey(identical); got != baseKey {
		t.Fatalf("identical font resources have different keys: %q != %q", got, baseKey)
	}

	differentBaseFont := pdfFontResource{BaseFont: "Times-Roman"}
	if got := pdfFontResourceSerializationKey(differentBaseFont); got == baseKey {
		t.Fatal("different BaseFont values unexpectedly share a serialization key")
	}

	differentEncoding := base
	differentEncoding.EncodingSet = true
	differentEncoding.Encoding[65] = "B"
	if got := pdfFontResourceSerializationKey(differentEncoding); got == baseKey {
		t.Fatal("different explicit Encoding unexpectedly shares a serialization key")
	}

	explicitStandardEncoding := base
	explicitStandardEncoding.EncodingSet = true
	if got := pdfFontResourceSerializationKey(explicitStandardEncoding); got == baseKey {
		t.Fatal("explicit Encoding unexpectedly shares a key with implicit StandardEncoding")
	}
}


func TestBuildVectorPagesPDFSharesIdenticalImageObjectsAcrossPages(t *testing.T) {
	imageResource := func(name string) pdfImageResource {
		return pdfImageResource{
			Name: name, Width: 2, Height: 1,
			ColorSpace: graphics.ImageColorSpaceRGB,
			RGB: []byte{40, 80, 120, 20, 60, 100},
			Alpha: []byte{128, 255},
		}
	}
	pages := []pdfVectorPage{
		{content: []byte("/ImA Do\n"), width: 100, height: 80, images: []pdfImageResource{imageResource("ImA")}},
		{content: []byte("/ImB Do\n"), width: 120, height: 90, images: []pdfImageResource{imageResource("ImB")}},
	}
	pdf, err := buildVectorPagesPDF(pages, 100, 80)
	if err != nil {
		t.Fatalf("buildVectorPagesPDF: %v", err)
	}
	objectBody := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("endobj"))
		if end < 0 {
			t.Fatalf("PDF object %d is unterminated", number)
		}
		return string(pdf[start : start+end])
	}
	reference := func(body, key string) int {
		t.Helper()
		needle := "/" + key + " "
		at := strings.Index(body, needle)
		if at < 0 {
			t.Fatalf("dictionary is missing %s: %s", needle, body)
		}
		var object int
		if _, err := fmt.Sscanf(body[at+len(needle):], "%d 0 R", &object); err != nil {
			t.Fatalf("parse %s reference: %v", needle, err)
		}
		return object
	}
	pageA, pageB := objectBody(3), objectBody(5)
	imageA := reference(pageA, "ImA")
	imageB := reference(pageB, "ImB")
	if imageA != imageB {
		t.Fatalf("identical page images use objects %d and %d; want one shared image object", imageA, imageB)
	}
	imageBody := objectBody(imageA)
	if !strings.Contains(imageBody, "/Width 2 /Height 1 /ColorSpace /DeviceRGB") {
		t.Fatalf("shared image dictionary has unexpected dimensions or color space: %s", imageBody)
	}
	maskA := reference(imageBody, "SMask")
	if maskA < 1 {
		t.Fatalf("shared image soft-mask reference = %d, want a valid object", maskA)
	}
	if got := bytes.Count(pdf, []byte("/Subtype /Image")); got != 2 {
		t.Fatalf("serialized image and soft-mask objects = %d, want 2", got)
	}
	contentA := objectBody(reference(pageA, "Contents"))
	contentB := objectBody(reference(pageB, "Contents"))
	if !strings.Contains(contentA, "/ImA Do") || !strings.Contains(contentB, "/ImB Do") {
		t.Fatalf("page-local image invocations were not preserved: page A %s; page B %s", contentA, contentB)
	}
	if strings.Contains(contentA, "/ImB Do") || strings.Contains(contentB, "/ImA Do") {
		t.Fatalf("page-local resource names leaked across pages: page A %s; page B %s", contentA, contentB)
	}
	if !strings.Contains(pageA, "/MediaBox [0 0 100.000000 80.000000]") ||
		!strings.Contains(pageB, "/MediaBox [0 0 120.000000 90.000000]") {
		t.Fatalf("page dimensions were not kept independent: page A %s; page B %s", pageA, pageB)
	}
}

func TestBuildVectorPagesPDFSharesOnlyIdenticalAlphaStates(t *testing.T) {
	page := func(alpha uint8) pdfVectorPage {
		content := []byte(fmt.Sprintf("/GS%03d gs\n", alpha))
		return pdfVectorPage{content: content, width: 10, height: 10}
	}
	pdf, err := buildVectorPagesPDF([]pdfVectorPage{page(64), page(64), page(192)}, 10, 10)
	if err != nil {
		t.Fatalf("buildVectorPagesPDF: %v", err)
	}

	alphaObjectForPage := func(pageObject int, alpha uint8) int {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", pageObject))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF page object %d is missing", pageObject)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("\nendobj"))
		if end < 0 {
			t.Fatalf("PDF page object %d is unterminated", pageObject)
		}
		body := string(pdf[start : start+end])
		resource := fmt.Sprintf("/GS%03d ", alpha)
		at := strings.Index(body, resource)
		if at < 0 {
			t.Fatalf("PDF page object %d has no %s resource: %s", pageObject, resource, body)
		}
		var object int
		if _, err := fmt.Sscanf(body[at+len(resource):], "%d 0 R", &object); err != nil {
			t.Fatalf("parse %s reference on page object %d: %v", resource, pageObject, err)
		}
		return object
	}

	first := alphaObjectForPage(3, 64)
	second := alphaObjectForPage(5, 64)
	third := alphaObjectForPage(7, 192)
	if first != second {
		t.Fatalf("identical alpha states use objects %d and %d; want sharing", first, second)
	}
	if first == third {
		t.Fatalf("different alpha states unexpectedly share object %d", first)
	}
	if got := bytes.Count(pdf, []byte("/Type /ExtGState")); got != 2 {
		t.Fatalf("serialized ExtGState objects = %d; want 2", got)
	}
	if !bytes.Contains(pdf, []byte("/ca 0.250980 /CA 0.250980")) {
		t.Fatal("PDF is missing the 64/255 alpha state")
	}
	if !bytes.Contains(pdf, []byte("/ca 0.752941 /CA 0.752941")) {
		t.Fatal("PDF is missing the 192/255 alpha state")
	}
}


func TestValidatePDFRasterPageStructureAllowsIdenticalSharedSoftMasks(t *testing.T) {
	maskDigest := sha256.Sum256([]byte{32, 96})
	first := pdfRasterPage{
		width: 2, height: 1, imageObject: 5, maskObject: 6,
		pageObject: 3, contentObject: 4, maskDigest: maskDigest,
	}
	second := pdfRasterPage{
		width: 2, height: 1, imageObject: 9, maskObject: 6,
		pageObject: 7, contentObject: 8, maskDigest: maskDigest,
	}
	if err := validatePDFRasterPageStructure([]pdfRasterPage{first, second}, 9); err != nil {
		t.Fatalf("identical raster soft masks should be shareable: %v", err)
	}
	t.Run("different alpha samples", func(t *testing.T) {
		mismatch := second
		mismatch.maskDigest = sha256.Sum256([]byte{32, 128})
		if err := validatePDFRasterPageStructure([]pdfRasterPage{first, mismatch}, 9); err != ErrInvalidOptions {
			t.Fatalf("validatePDFRasterPageStructure error = %v; want ErrInvalidOptions", err)
		}
	})
	t.Run("different image samples reuse image object", func(t *testing.T) {
		mismatch := second
		mismatch.imageDigest = sha256.Sum256([]byte("different RGB samples"))
		mismatch.imageObject = first.imageObject
		if err := validatePDFRasterPageStructure([]pdfRasterPage{first, mismatch}, 8); err != ErrInvalidOptions {
			t.Fatalf("validatePDFRasterPageStructure error = %v; want ErrInvalidOptions", err)
		}
	})
	t.Run("different dimensions", func(t *testing.T) {
		mismatch := second
		mismatch.width, mismatch.height = 1, 2
		if err := validatePDFRasterPageStructure([]pdfRasterPage{first, mismatch}, 9); err != ErrInvalidOptions {
			t.Fatalf("validatePDFRasterPageStructure error = %v; want ErrInvalidOptions", err)
		}
	})
}

func TestBuildRasterPagesPDFStreamsPreserveRGBAndAlphaSamples(t *testing.T) {
	surface, err := raster.NewSurfaceWithLimitAt(2, 2, 4, image.Pt(7, 11))
	if err != nil {
		t.Fatal(err)
	}
	pixels := surface.RGBA()
	pixels.SetRGBA(7, 11, color.RGBA{R: 64, G: 32, B: 16, A: 128})
	pixels.SetRGBA(8, 11, color.RGBA{R: 7, G: 11, B: 13, A: 255})
	pixels.SetRGBA(7, 12, color.RGBA{R: 32, G: 16, B: 8, A: 64})
	pixels.SetRGBA(8, 12, color.RGBA{R: 17, G: 19, B: 23, A: 255})

	pdf, err := buildRasterPagesPDF([]*raster.Surface{surface}, 200, 100)
	if err != nil {
		t.Fatalf("buildRasterPagesPDF: %v", err)
	}
	objectBody := func(number int) []byte {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("endobj"))
		if end < 0 {
			t.Fatalf("PDF object %d is unterminated", number)
		}
		return pdf[start : start+end]
	}
	reference := func(body []byte, key string) int {
		t.Helper()
		at := bytes.Index(body, []byte(key))
		if at < 0 {
			t.Fatalf("PDF object has no %q entry: %s", key, body)
		}
		var number int
		if _, err := fmt.Sscanf(string(body[at+len(key):]), "%d 0 R", &number); err != nil {
			t.Fatalf("parse %s reference: %v", key, err)
		}
		return number
	}
	decodedStream := func(number int) []byte {
		t.Helper()
		body := objectBody(number)
		start := bytes.Index(body, []byte("stream\n"))
		if start < 0 {
			t.Fatalf("PDF object %d has no stream", number)
		}
		start += len("stream\n")
		end := bytes.Index(body[start:], []byte("\nendstream"))
		if end < 0 {
			t.Fatalf("PDF object %d has no endstream", number)
		}
		reader, err := zlib.NewReader(bytes.NewReader(body[start : start+end]))
		if err != nil {
			t.Fatalf("open compressed stream for object %d: %v", number, err)
		}
		defer reader.Close()
		decoded, err := io.ReadAll(reader)
		if err != nil {
			t.Fatalf("decode stream for object %d: %v", number, err)
		}
		return decoded
	}

	page := objectBody(3)
	if !bytes.Contains(page, []byte("/MediaBox [0 0 200.000000 100.000000]")) {
		t.Fatalf("page MediaBox does not match requested dimensions: %s", page)
	}
	contentObject := reference(page, "/Contents ")
	contentBody := objectBody(contentObject)
	contentStart := bytes.Index(contentBody, []byte("stream\n"))
	if contentStart < 0 {
		t.Fatalf("page content object %d has no stream: %s", contentObject, contentBody)
	}
	contentStart += len("stream\n")
	contentEnd := bytes.Index(contentBody[contentStart:], []byte("endstream"))
	if contentEnd < 0 {
		t.Fatalf("page content object %d has no endstream: %s", contentObject, contentBody)
	}
	wantContent := []byte("q\n200.000000 0 0 100.000000 0 0 cm\n/Im1 Do\nQ\n")
	if got := contentBody[contentStart : contentStart+contentEnd]; !bytes.Equal(got, wantContent) {
		t.Fatalf("PDF page image placement content = %q, want %q", got, wantContent)
	}
	imageObject := reference(page, "/Im1 ")
	imageBody := objectBody(imageObject)
	if !bytes.Contains(imageBody, []byte("/ColorSpace /DeviceRGB")) {
		t.Fatalf("image object %d is not DeviceRGB: %s", imageObject, imageBody)
	}
	for _, entry := range [][]byte{
		[]byte("/Width 2"),
		[]byte("/Height 2"),
		[]byte("/BitsPerComponent 8"),
	} {
		if !bytes.Contains(imageBody, entry) {
			t.Fatalf("image object %d is missing %q: %s", imageObject, entry, imageBody)
		}
	}
	wantRGB := []byte{127, 63, 31, 7, 11, 13, 127, 63, 31, 17, 19, 23}
	if got := decodedStream(imageObject); !bytes.Equal(got, wantRGB) {
		t.Fatalf("decoded PDF RGB samples = %v, want %v", got, wantRGB)
	}
	maskObject := reference(imageBody, "/SMask ")
	maskBody := objectBody(maskObject)
	if !bytes.Contains(maskBody, []byte("/ColorSpace /DeviceGray")) {
		t.Fatalf("soft-mask object %d is not DeviceGray: %s", maskObject, maskBody)
	}
	for _, entry := range [][]byte{
		[]byte("/Width 2"),
		[]byte("/Height 2"),
		[]byte("/BitsPerComponent 8"),
	} {
		if !bytes.Contains(maskBody, entry) {
			t.Fatalf("soft-mask object %d is missing %q: %s", maskObject, entry, maskBody)
		}
	}
	wantAlpha := []byte{128, 255, 64, 255}
	if got := decodedStream(maskObject); !bytes.Equal(got, wantAlpha) {
		t.Fatalf("decoded PDF alpha samples = %v, want %v", got, wantAlpha)
	}
}

func TestBuildRasterPagesPDFSharesIdenticalImageObjectsAcrossPages(t *testing.T) {
	newSurface := func(first, second color.NRGBA) *raster.Surface {
		t.Helper()
		surface, err := raster.NewSurface(2, 1)
		if err != nil {
			t.Fatal(err)
		}
		surface.RGBA().Set(0, 0, first)
		surface.RGBA().Set(1, 0, second)
		return surface
	}
	first := newSurface(
		color.NRGBA{R: 220, G: 30, B: 40, A: 128},
		color.NRGBA{R: 180, G: 70, B: 90, A: 200},
	)
	identical := newSurface(
		color.NRGBA{R: 220, G: 30, B: 40, A: 128},
		color.NRGBA{R: 180, G: 70, B: 90, A: 200},
	)
	differentAlpha := newSurface(
		color.NRGBA{R: 220, G: 30, B: 40, A: 96},
		color.NRGBA{R: 180, G: 70, B: 90, A: 200},
	)

	pdf, err := buildRasterPagesPDF([]*raster.Surface{first, identical, differentAlpha}, 2, 1)
	if err != nil {
		t.Fatalf("buildRasterPagesPDF: %v", err)
	}
	objectBody := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("endobj"))
		if end < 0 {
			t.Fatalf("PDF object %d is unterminated", number)
		}
		return string(pdf[start : start+end])
	}
	pageImageObject := func(pageObject int, resourceName string) int {
		t.Helper()
		body := objectBody(pageObject)
		needle := "/" + resourceName + " "
		at := strings.Index(body, needle)
		if at < 0 {
			t.Fatalf("page object %d has no image resource %s", pageObject, needle)
		}
		var object int
		if _, err := fmt.Sscanf(body[at+len(needle):], "%d 0 R", &object); err != nil {
			t.Fatalf("parse image reference on page %d: %v", pageObject, err)
		}
		return object
	}
	softMaskObject := func(imageObject int) int {
		t.Helper()
		body := objectBody(imageObject)
		at := strings.Index(body, "/SMask ")
		if at < 0 {
			t.Fatalf("image object %d has no soft mask", imageObject)
		}
		var object int
		if _, err := fmt.Sscanf(body[at+len("/SMask "):], "%d 0 R", &object); err != nil {
			t.Fatalf("parse soft-mask reference: %v", err)
		}
		return object
	}

	imageA := pageImageObject(3, "Im1")
	imageB := pageImageObject(5, "Im2")
	imageC := pageImageObject(7, "Im3")
	if imageA != imageB {
		t.Fatalf("identical raster samples use image objects %d and %d; want sharing", imageA, imageB)
	}
	if imageA == imageC {
		t.Fatalf("different alpha samples unexpectedly share image object %d", imageA)
	}
	maskA, maskB, maskC := softMaskObject(imageA), softMaskObject(imageB), softMaskObject(imageC)
	if maskA != maskB {
		t.Fatalf("identical raster samples use soft masks %d and %d; want sharing", maskA, maskB)
	}
	if maskA == maskC {
		t.Fatalf("different alpha samples unexpectedly share soft-mask object %d", maskA)
	}
	if got := bytes.Count(pdf, []byte("/Subtype /Image")); got != 4 {
		t.Fatalf("serialized raster image and soft-mask objects = %d; want 4", got)
	}
}

func TestBuildRasterPagesPDFSharesSoftMasksAcrossDifferentImages(t *testing.T) {
	first, err := raster.NewSurface(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	second, err := raster.NewSurface(2, 1)
	if err != nil {
		t.Fatal(err)
	}
	first.RGBA().Set(0, 0, color.NRGBA{R: 220, G: 30, B: 40, A: 128})
	first.RGBA().Set(1, 0, color.NRGBA{R: 180, G: 70, B: 90, A: 200})
	second.RGBA().Set(0, 0, color.NRGBA{R: 20, G: 210, B: 80, A: 128})
	second.RGBA().Set(1, 0, color.NRGBA{R: 60, G: 140, B: 230, A: 200})

	pdf, err := buildRasterPagesPDF([]*raster.Surface{first, second}, 2, 1)
	if err != nil {
		t.Fatalf("buildRasterPagesPDF: %v", err)
	}
	if got := bytes.Count(pdf, []byte("/Subtype /Image")); got != 3 {
		t.Fatalf("serialized raster image and soft-mask objects = %d; want 3", got)
	}
	objectBody := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("endobj"))
		if end < 0 {
			t.Fatalf("PDF object %d is unterminated", number)
		}
		return string(pdf[start : start+end])
	}
	pageImageObject := func(pageObject int, resourceName string) int {
		t.Helper()
		body := objectBody(pageObject)
		needle := "/" + resourceName + " "
		at := strings.Index(body, needle)
		if at < 0 {
			t.Fatalf("page object %d has no image resource %s", pageObject, needle)
		}
		var object int
		if _, err := fmt.Sscanf(body[at+len(needle):], "%d 0 R", &object); err != nil {
			t.Fatalf("parse image reference: %v", err)
		}
		return object
	}
	softMaskObject := func(imageObject int) int {
		t.Helper()
		body := objectBody(imageObject)
		at := strings.Index(body, "/SMask ")
		if at < 0 {
			t.Fatalf("image object %d has no soft mask", imageObject)
		}
		var object int
		if _, err := fmt.Sscanf(body[at+len("/SMask "):], "%d 0 R", &object); err != nil {
			t.Fatalf("parse soft-mask reference: %v", err)
		}
		return object
	}
	imageA := pageImageObject(3, "Im1")
	imageB := pageImageObject(5, "Im2")
	if imageA == imageB {
		t.Fatalf("different raster image samples unexpectedly share image object %d", imageA)
	}
	if maskA, maskB := softMaskObject(imageA), softMaskObject(imageB); maskA != maskB {
		t.Fatalf("identical raster alpha planes use soft masks %d and %d; want sharing", maskA, maskB)
	}
}

func TestValidatePDFObjectAllocationsRejectsObjectCountOverflow(t *testing.T) {
	maxInt := int(^uint(0) >> 1)
	if err := validatePDFObjectAllocations(nil, maxInt); err != ErrInvalidOptions {
		t.Fatalf("validatePDFObjectAllocations error = %v; want ErrInvalidOptions", err)
	}
}

func TestValidatePDFObjectAllocationsRequiresAlphaSoftMaskPair(t *testing.T) {
	page := func(alpha []byte, maskObject int, objectCount int) error {
		resources := pdfVectorPageResources{
			pageObject: 3, contentObject: 4,
			images: []pdfImageResource{{
				Name: "Im1", Width: 1, Height: 1,
				ColorSpace: graphics.ImageColorSpaceRGB,
				RGB: []byte{10, 20, 30}, Alpha: alpha,
				ObjectNumber: 5, SoftMaskObjectNumber: maskObject,
			}},
		}
		return validatePDFObjectAllocations([]pdfVectorPageResources{resources}, objectCount)
	}
	t.Run("alpha without soft mask", func(t *testing.T) {
		if err := page([]byte{128}, 0, 5); err != ErrInvalidOptions {
			t.Fatalf("validatePDFObjectAllocations error = %v; want ErrInvalidOptions", err)
		}
	})
	t.Run("soft mask without alpha", func(t *testing.T) {
		if err := page(nil, 6, 6); err != ErrInvalidOptions {
			t.Fatalf("validatePDFObjectAllocations error = %v; want ErrInvalidOptions", err)
		}
	})
	t.Run("paired alpha and soft mask", func(t *testing.T) {
		if err := page([]byte{128}, 6, 6); err != nil {
			t.Fatalf("validatePDFObjectAllocations error = %v; want nil", err)
		}
	})
}

func TestValidatePDFObjectAllocationsChecksSharedSoftMaskIdentity(t *testing.T) {
	page := func(pageObject, contentObject, imageObject int, width, height int, alpha []byte) pdfVectorPageResources {
		return pdfVectorPageResources{
			pageObject: pageObject,
			contentObject: contentObject,
			images: []pdfImageResource{{
				Name: "Im1", Width: width, Height: height,
				ColorSpace: graphics.ImageColorSpaceRGB,
				RGB: make([]byte, width*height*3), Alpha: alpha,
				ObjectNumber: imageObject, SoftMaskObjectNumber: 6,
			}},
		}
	}
	first := page(3, 4, 5, 2, 1, []byte{32, 96})
	second := page(7, 8, 9, 2, 1, []byte{32, 96})

	if err := validatePDFObjectAllocations([]pdfVectorPageResources{first, second}, 9); err != nil {
		t.Fatalf("identical soft masks should be shareable: %v", err)
	}

	t.Run("different alpha samples", func(t *testing.T) {
		mismatch := page(7, 8, 9, 2, 1, []byte{32, 128})
		if err := validatePDFObjectAllocations([]pdfVectorPageResources{first, mismatch}, 9); err != ErrInvalidOptions {
			t.Fatalf("validatePDFObjectAllocations error = %v; want ErrInvalidOptions", err)
		}
	})
	t.Run("different dimensions", func(t *testing.T) {
		mismatch := page(7, 8, 9, 1, 2, []byte{32, 96})
		if err := validatePDFObjectAllocations([]pdfVectorPageResources{first, mismatch}, 9); err != ErrInvalidOptions {
			t.Fatalf("validatePDFObjectAllocations error = %v; want ErrInvalidOptions", err)
		}
	})
}

func TestBuildVectorPagesPDFSharesIdenticalSoftMasksAcrossImages(t *testing.T) {
	alphaA := []byte{32, 96}
	alphaB := []byte{32, 96}
	alphaC := []byte{32, 128}
	page := func(name string, rgb, alpha []byte) pdfVectorPage {
		return pdfVectorPage{
			content: []byte(fmt.Sprintf("/%s Do\n", name)),
			width: 2, height: 1,
			images: []pdfImageResource{{
				Name: name, Width: 2, Height: 1,
				ColorSpace: graphics.ImageColorSpaceRGB,
				RGB: rgb, Alpha: alpha,
			}},
		}
	}
	grayPage := pdfVectorPage{
		content: []byte("/ImD Do\n"), width: 2, height: 1,
		images: []pdfImageResource{{
			Name: "ImD", Width: 2, Height: 1,
			ColorSpace: graphics.ImageColorSpaceGray,
			Gray: []byte{80, 160}, Alpha: alphaB,
		}},
	}
	differentSizePage := pdfVectorPage{
		content: []byte("/ImE Do\n"), width: 1, height: 2,
		images: []pdfImageResource{{
			Name: "ImE", Width: 1, Height: 2,
			ColorSpace: graphics.ImageColorSpaceRGB,
			RGB: []byte{0, 0, 255, 0, 255, 0}, Alpha: alphaA,
		}},
	}
	pdf, err := buildVectorPagesPDF([]pdfVectorPage{
		page("ImA", []byte{255, 0, 0, 255, 0, 0}, alphaA),
		page("ImB", []byte{0, 255, 0, 0, 255, 0}, alphaB),
		page("ImC", []byte{0, 0, 255, 0, 0, 255}, alphaC),
		grayPage,
		differentSizePage,
	}, 2, 1)
	if err != nil {
		t.Fatalf("buildVectorPagesPDF: %v", err)
	}

	objectBody := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("endobj"))
		if end < 0 {
			t.Fatalf("PDF object %d is unterminated", number)
		}
		return string(pdf[start : start+end])
	}
	resourceObject := func(pageObject int, name string) int {
		t.Helper()
		body := objectBody(pageObject)
		needle := "/" + name + " "
		at := strings.Index(body, needle)
		if at < 0 {
			t.Fatalf("page object %d has no %s resource: %s", pageObject, needle, body)
		}
		var object int
		if _, err := fmt.Sscanf(body[at+len(needle):], "%d 0 R", &object); err != nil {
			t.Fatalf("parse %s reference on page object %d: %v", needle, pageObject, err)
		}
		return object
	}
	softMaskObject := func(imageObject int) int {
		t.Helper()
		body := objectBody(imageObject)
		at := strings.Index(body, "/SMask ")
		if at < 0 {
			t.Fatalf("image object %d has no soft mask: %s", imageObject, body)
		}
		var object int
		if _, err := fmt.Sscanf(body[at+len("/SMask "):], "%d 0 R", &object); err != nil {
			t.Fatalf("parse soft mask reference for image object %d: %v", imageObject, err)
		}
		return object
	}

	imageA := resourceObject(3, "ImA")
	imageB := resourceObject(5, "ImB")
	imageC := resourceObject(7, "ImC")
	imageD := resourceObject(9, "ImD")
	imageE := resourceObject(11, "ImE")
	if imageA == imageB || imageA == imageC || imageB == imageC ||
		imageD == imageA || imageD == imageB || imageD == imageC ||
		imageE == imageA || imageE == imageB || imageE == imageC || imageE == imageD {
		t.Fatalf("different image resources unexpectedly share objects: %d, %d, %d, %d, %d", imageA, imageB, imageC, imageD, imageE)
	}
	maskA := softMaskObject(imageA)
	maskB := softMaskObject(imageB)
	maskC := softMaskObject(imageC)
	maskD := softMaskObject(imageD)
	maskE := softMaskObject(imageE)
	if maskA != maskB {
		t.Fatalf("identical alpha planes use soft-mask objects %d and %d; want sharing", maskA, maskB)
	}
	if maskA == maskC {
		t.Fatalf("different alpha planes unexpectedly share soft-mask object %d", maskA)
	}
	if maskA != maskD {
		t.Fatalf("identical alpha planes across DeviceRGB and DeviceGray use masks %d and %d; want sharing", maskA, maskD)
	}
	if maskA == maskE {
		t.Fatalf("equal alpha bytes with different dimensions unexpectedly share soft-mask object %d", maskA)
	}
	if got := bytes.Count(pdf, []byte("/Subtype /Image")); got != 8 {
		t.Fatalf("serialized image and soft-mask objects = %d; want 8", got)
	}
}


func TestBuildVectorPagesPDFSharesRepeatedImageObjectsWithinPage(t *testing.T) {
	image := func(name string) pdfImageResource {
		return pdfImageResource{
			Name: name, Width: 2, Height: 1,
			ColorSpace: graphics.ImageColorSpaceRGB,
			RGB: []byte{40, 80, 120, 20, 60, 100},
			Alpha: []byte{128, 255},
		}
	}
	page := pdfVectorPage{
		content: []byte("/ImA Do\nq\n/ImB Do\nQ\n"),
		width: 100, height: 80,
		images: []pdfImageResource{image("ImA"), image("ImB")},
	}
	pdf, err := buildVectorPagesPDF([]pdfVectorPage{page}, 100, 80)
	if err != nil {
		t.Fatalf("buildVectorPagesPDF: %v", err)
	}

	objectBody := func(number int) string {
		t.Helper()
		header := []byte(fmt.Sprintf("%d 0 obj\n", number))
		start := bytes.Index(pdf, header)
		if start < 0 {
			t.Fatalf("PDF object %d is missing", number)
		}
		start += len(header)
		end := bytes.Index(pdf[start:], []byte("endobj"))
		if end < 0 {
			t.Fatalf("PDF object %d is unterminated", number)
		}
		return string(pdf[start : start+end])
	}
	resourceObject := func(pageBody, name string) int {
		t.Helper()
		needle := "/" + name + " "
		at := strings.Index(pageBody, needle)
		if at < 0 {
			t.Fatalf("page resources are missing %s: %s", needle, pageBody)
		}
		var object int
		if _, err := fmt.Sscanf(pageBody[at+len(needle):], "%d 0 R", &object); err != nil {
			t.Fatalf("parse %s resource reference: %v", needle, err)
		}
		return object
	}

	pageBody := objectBody(3)
	imageA := resourceObject(pageBody, "ImA")
	imageB := resourceObject(pageBody, "ImB")
	if imageA != imageB {
		t.Fatalf("identical resources within one page use objects %d and %d; want one shared image object", imageA, imageB)
	}
	imageBody := objectBody(imageA)
	if !strings.Contains(imageBody, "/Width 2 /Height 1 /ColorSpace /DeviceRGB") {
		t.Fatalf("shared image dictionary has unexpected dimensions or color space: %s", imageBody)
	}
	maskAt := strings.Index(imageBody, "/SMask ")
	if maskAt < 0 {
		t.Fatalf("shared image object has no soft mask: %s", imageBody)
	}
	var maskObject int
	if _, err := fmt.Sscanf(imageBody[maskAt+len("/SMask "):], "%d 0 R", &maskObject); err != nil {
		t.Fatalf("parse shared soft-mask reference: %v", err)
	}
	if maskObject < 1 {
		t.Fatalf("shared soft-mask object = %d, want a valid object", maskObject)
	}
	contentBody := objectBody(resourceObject(pageBody, "Contents"))
	if got := strings.Count(contentBody, "/ImA Do"); got != 1 {
		t.Fatalf("ImA paint invocations = %d, want 1: %s", got, contentBody)
	}
	if got := strings.Count(contentBody, "/ImB Do"); got != 1 {
		t.Fatalf("ImB paint invocations = %d, want 1: %s", got, contentBody)
	}
	if got := bytes.Count(pdf, []byte("/Subtype /Image")); got != 2 {
		t.Fatalf("serialized image and soft-mask objects = %d, want 2", got)
	}
}


func TestValidatePDFObjectAllocationsRejectsCrossRoleImageAliases(t *testing.T) {
	base := pdfVectorPageResources{
		pageObject: 3,
		contentObject: 4,
		images: []pdfImageResource{{
			Name: "Im1", Width: 2, Height: 1,
			ColorSpace: graphics.ImageColorSpaceRGB,
			RGB: []byte{10, 20, 30, 40, 50, 60},
			Alpha: []byte{128, 255},
			ObjectNumber: 5, SoftMaskObjectNumber: 6,
		}},
	}
	tests := []struct {
		name string
		mutate func(*pdfVectorPageResources)
		objectCount int
	}{
		{
			name: "image aliases its soft mask",
			mutate: func(page *pdfVectorPageResources) {
				page.images[0].SoftMaskObjectNumber = page.images[0].ObjectNumber
			},
			objectCount: 5,
		},
		{
			name: "image aliases page dictionary",
			mutate: func(page *pdfVectorPageResources) {
				page.images[0].ObjectNumber = page.pageObject
			},
			objectCount: 6,
		},
		{
			name: "image aliases content stream",
			mutate: func(page *pdfVectorPageResources) {
				page.images[0].ObjectNumber = page.contentObject
			},
			objectCount: 6,
		},
		{
			name: "soft mask aliases page dictionary",
			mutate: func(page *pdfVectorPageResources) {
				page.images[0].SoftMaskObjectNumber = page.pageObject
			},
			objectCount: 5,
		},
		{
			name: "soft mask aliases content stream",
			mutate: func(page *pdfVectorPageResources) {
				page.images[0].SoftMaskObjectNumber = page.contentObject
			},
			objectCount: 5,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			page := base
			page.images = append([]pdfImageResource(nil), base.images...)
			test.mutate(&page)
			if err := validatePDFObjectAllocations([]pdfVectorPageResources{page}, test.objectCount); err != ErrInvalidOptions {
				t.Fatalf("validatePDFObjectAllocations error = %v; want ErrInvalidOptions", err)
			}
		})
	}
}


func TestValidatePDFObjectAllocationsRejectsImageIdentityMismatch(t *testing.T) {
	image := func(pageObject, contentObject, imageObject, maskObject, width, height int, colorSpace graphics.ImageColorSpace, rgb, gray, alpha []byte) pdfVectorPageResources {
		return pdfVectorPageResources{
			pageObject: pageObject, contentObject: contentObject,
			images: []pdfImageResource{{
				Name: "Im1", Width: width, Height: height, ColorSpace: colorSpace,
				RGB: rgb, Gray: gray, Alpha: alpha,
				ObjectNumber: imageObject, SoftMaskObjectNumber: maskObject,
			}},
		}
	}
	first := image(3, 4, 5, 6, 2, 1, graphics.ImageColorSpaceRGB,
		[]byte{10, 20, 30, 40, 50, 60}, nil, []byte{80, 160})
	identical := image(7, 8, 5, 6, 2, 1, graphics.ImageColorSpaceRGB,
		[]byte{10, 20, 30, 40, 50, 60}, nil, []byte{80, 160})
	if err := validatePDFObjectAllocations([]pdfVectorPageResources{first, identical}, 8); err != nil {
		t.Fatalf("identical shared image and soft mask should be valid: %v", err)
	}
	tests := []struct {
		name string
		second pdfVectorPageResources
		objectCount int
	}{
		{
			name: "different RGB samples",
			second: image(7, 8, 5, 6, 2, 1, graphics.ImageColorSpaceRGB,
				[]byte{10, 20, 30, 40, 50, 61}, nil, []byte{80, 160}),
			objectCount: 8,
		},
		{
			name: "different image dimensions",
			second: image(7, 8, 5, 6, 1, 2, graphics.ImageColorSpaceRGB,
				[]byte{10, 20, 30, 40, 50, 60}, nil, []byte{80, 160}),
			objectCount: 8,
		},
		{
			name: "different color space",
			second: image(7, 8, 5, 6, 2, 1, graphics.ImageColorSpaceGray,
				nil, []byte{10, 20}, []byte{80, 160}),
			objectCount: 8,
		},
		{
			name: "different alpha samples",
			second: image(7, 8, 5, 6, 2, 1, graphics.ImageColorSpaceRGB,
				[]byte{10, 20, 30, 40, 50, 60}, nil, []byte{80, 161}),
			objectCount: 8,
		},
		{
			name: "different soft mask object",
			second: image(7, 8, 5, 9, 2, 1, graphics.ImageColorSpaceRGB,
				[]byte{10, 20, 30, 40, 50, 60}, nil, []byte{80, 160}),
			objectCount: 9,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := validatePDFObjectAllocations([]pdfVectorPageResources{first, test.second}, test.objectCount); err != ErrInvalidOptions {
				t.Fatalf("validatePDFObjectAllocations error = %v; want ErrInvalidOptions", err)
			}
		})
	}
}


func TestValidatePDFObjectAllocationsRejectsCrossRoleResourceAliases(t *testing.T) {
	base := pdfVectorPageResources{
		pageObject: 3,
		contentObject: 4,
		alphas: []pdfAlphaReference{{value: 128, object: 7}},
		fonts: []pdfFontReference{{
			name: "F1", object: 8, toUnicodeObject: 9,
			serializationKey: "font-one",
		}},
		images: []pdfImageResource{{
			Name: "Im1", Width: 2, Height: 1,
			ColorSpace: graphics.ImageColorSpaceRGB,
			RGB: []byte{10, 20, 30, 40, 50, 60},
			Alpha: []byte{80, 160},
			ObjectNumber: 5, SoftMaskObjectNumber: 6,
		}},
	}
	tests := []struct {
		name string
		mutate func(*pdfVectorPageResources)
	}{
		{
			name: "image aliases alpha state",
			mutate: func(page *pdfVectorPageResources) {
				page.images[0].ObjectNumber = page.alphas[0].object
			},
		},
		{
			name: "soft mask aliases alpha state",
			mutate: func(page *pdfVectorPageResources) {
				page.images[0].SoftMaskObjectNumber = page.alphas[0].object
			},
		},
		{
			name: "image aliases font",
			mutate: func(page *pdfVectorPageResources) {
				page.images[0].ObjectNumber = page.fonts[0].object
			},
		},
		{
			name: "soft mask aliases font",
			mutate: func(page *pdfVectorPageResources) {
				page.images[0].SoftMaskObjectNumber = page.fonts[0].object
			},
		},
		{
			name: "image aliases ToUnicode",
			mutate: func(page *pdfVectorPageResources) {
				page.images[0].ObjectNumber = page.fonts[0].toUnicodeObject
			},
		},
		{
			name: "soft mask aliases ToUnicode",
			mutate: func(page *pdfVectorPageResources) {
				page.images[0].SoftMaskObjectNumber = page.fonts[0].toUnicodeObject
			},
		},
		{
			name: "alpha state aliases font",
			mutate: func(page *pdfVectorPageResources) {
				page.alphas[0].object = page.fonts[0].object
			},
		},
		{
			name: "alpha state aliases ToUnicode",
			mutate: func(page *pdfVectorPageResources) {
				page.alphas[0].object = page.fonts[0].toUnicodeObject
			},
		},
		{
			name: "font aliases ToUnicode",
			mutate: func(page *pdfVectorPageResources) {
				page.fonts[0].object = page.fonts[0].toUnicodeObject
			},
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			page := base
			page.alphas = append([]pdfAlphaReference(nil), base.alphas...)
			page.fonts = append([]pdfFontReference(nil), base.fonts...)
			page.images = append([]pdfImageResource(nil), base.images...)
			test.mutate(&page)
			if err := validatePDFObjectAllocations([]pdfVectorPageResources{page}, 9); err != ErrInvalidOptions {
				t.Fatalf("validatePDFObjectAllocations error = %v; want ErrInvalidOptions", err)
			}
		})
	}
}


func TestValidatePDFObjectAllocationsChecksSharedFontIdentity(t *testing.T) {
	digestA := [32]byte{1, 2, 3}
	digestB := [32]byte{1, 2, 4}
	font := func(pageObject, contentObject, fontObject, cmapObject int, key string, digest [32]byte) pdfVectorPageResources {
		return pdfVectorPageResources{
			pageObject: pageObject,
			contentObject: contentObject,
			fonts: []pdfFontReference{{
				name: "F1", object: fontObject, toUnicodeObject: cmapObject,
				serializationKey: key, toUnicodeDigest: digest,
			}},
		}
	}
	first := font(3, 4, 5, 8, "helvetica-standard", digestA)
	tests := []struct {
		name string
		second pdfVectorPageResources
		objectCount int
		wantErr bool
	}{
		{
			name: "identical font object and CMap are shareable",
			second: font(6, 7, 5, 8, "helvetica-standard", digestA),
			objectCount: 8,
		},
		{
			name: "same font object with different ToUnicode object",
			second: font(6, 7, 5, 9, "helvetica-standard", digestA),
			objectCount: 9,
			wantErr: true,
		},
		{
			name: "same font object with different serialization key",
			second: font(6, 7, 5, 8, "times-standard", digestA),
			objectCount: 8,
			wantErr: true,
		},
		{
			name: "different font objects with same CMap and digest",
			second: font(6, 7, 9, 8, "times-standard", digestA),
			objectCount: 9,
		},
		{
			name: "shared CMap object with different digest",
			second: font(6, 7, 9, 8, "times-standard", digestB),
			objectCount: 9,
			wantErr: true,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validatePDFObjectAllocations([]pdfVectorPageResources{first, test.second}, test.objectCount)
			if test.wantErr && err != ErrInvalidOptions {
				t.Fatalf("validatePDFObjectAllocations error = %v; want ErrInvalidOptions", err)
			}
			if !test.wantErr && err != nil {
				t.Fatalf("validatePDFObjectAllocations error = %v; want nil", err)
			}
		})
	}
}


func TestValidatePDFObjectAllocationsChecksSharedAlphaIdentity(t *testing.T) {
	alphaPage := func(pageObject, contentObject, alphaObject int, value uint8) pdfVectorPageResources {
		return pdfVectorPageResources{
			pageObject: pageObject,
			contentObject: contentObject,
			alphas: []pdfAlphaReference{{value: value, object: alphaObject}},
		}
	}
	first := alphaPage(3, 4, 5, 128)
	tests := []struct {
		name string
		second pdfVectorPageResources
		objectCount int
		wantErr bool
	}{
		{
			name: "identical alpha state shared across pages",
			second: alphaPage(6, 7, 5, 128),
			objectCount: 7,
		},
		{
			name: "same alpha object with different opacity",
			second: alphaPage(6, 7, 5, 192),
			objectCount: 7,
			wantErr: true,
		},
		{
			name: "different alpha objects with identical opacity",
			second: alphaPage(6, 7, 8, 128),
			objectCount: 8,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validatePDFObjectAllocations([]pdfVectorPageResources{first, test.second}, test.objectCount)
			if test.wantErr && err != ErrInvalidOptions {
				t.Fatalf("validatePDFObjectAllocations error = %v; want ErrInvalidOptions", err)
			}
			if !test.wantErr && err != nil {
				t.Fatalf("validatePDFObjectAllocations error = %v; want nil", err)
			}
		})
	}
}


func TestBuildVectorPagesPDFSerializesExactExtGStateOpacity(t *testing.T) {
	for _, alpha := range []uint8{0, 1, 128, 255} {
		t.Run(fmt.Sprintf("alpha_%03d", alpha), func(t *testing.T) {
			content := []byte(fmt.Sprintf("/GS%03d gs", alpha))
			output, err := buildVectorPagesPDF([]pdfVectorPage{{content: content}}, 100, 100)
			if err != nil {
				t.Fatalf("buildVectorPagesPDF error = %v", err)
			}
			opacity := fmt.Sprintf("%.6f", float64(alpha)/255)
			expected := fmt.Sprintf("/Type /ExtGState /ca %s /CA %s", opacity, opacity)
			if !bytes.Contains(output, []byte(expected)) {
				t.Fatalf("PDF does not contain expected ExtGState %q", expected)
			}
		})
	}
}


func TestValidatePDFImageResourcesChecksSampleDimensionsAndNames(t *testing.T) {
	tests := []struct {
		name    string
		images  []pdfImageResource
		wantErr bool
	}{
		{
			name: "valid RGB with alpha",
			images: []pdfImageResource{{
				Name: "Im001", Width: 2, Height: 1,
				RGB: []byte{1, 2, 3, 4, 5, 6}, Alpha: []byte{0, 255},
				ColorSpace: graphics.ImageColorSpaceRGB,
			}},
		},
		{
			name: "valid Gray",
			images: []pdfImageResource{{
				Name: "Gray1", Width: 2, Height: 1,
				Gray: []byte{10, 20}, ColorSpace: graphics.ImageColorSpaceGray,
			}},
		},
		{name: "empty name", images: []pdfImageResource{{Name: "", Width: 1, Height: 1, RGB: []byte{1, 2, 3}, ColorSpace: graphics.ImageColorSpaceRGB}}, wantErr: true},
		{name: "delimiter in name", images: []pdfImageResource{{Name: "Im/001", Width: 1, Height: 1, RGB: []byte{1, 2, 3}, ColorSpace: graphics.ImageColorSpaceRGB}}, wantErr: true},
		{name: "duplicate names", images: []pdfImageResource{
			{Name: "Im1", Width: 1, Height: 1, RGB: []byte{1, 2, 3}, ColorSpace: graphics.ImageColorSpaceRGB},
			{Name: "Im1", Width: 1, Height: 1, RGB: []byte{4, 5, 6}, ColorSpace: graphics.ImageColorSpaceRGB},
		}, wantErr: true},
		{name: "zero width", images: []pdfImageResource{{Name: "Im1", Width: 0, Height: 1, ColorSpace: graphics.ImageColorSpaceRGB}}, wantErr: true},
		{name: "negative height", images: []pdfImageResource{{Name: "Im1", Width: 1, Height: -1, ColorSpace: graphics.ImageColorSpaceRGB}}, wantErr: true},
		{name: "RGB sample mismatch", images: []pdfImageResource{{Name: "Im1", Width: 1, Height: 1, RGB: []byte{1, 2}, ColorSpace: graphics.ImageColorSpaceRGB}}, wantErr: true},
		{name: "Gray sample mismatch", images: []pdfImageResource{{Name: "Im1", Width: 1, Height: 1, Gray: []byte{1, 2}, ColorSpace: graphics.ImageColorSpaceGray}}, wantErr: true},
		{name: "unexpected RGB for Gray", images: []pdfImageResource{{Name: "Im1", Width: 1, Height: 1, RGB: []byte{1, 2, 3}, ColorSpace: graphics.ImageColorSpaceGray}}, wantErr: true},
		{name: "unexpected Gray for RGB", images: []pdfImageResource{{Name: "Im1", Width: 1, Height: 1, RGB: []byte{1, 2, 3}, Gray: []byte{1}, ColorSpace: graphics.ImageColorSpaceRGB}}, wantErr: true},
		{name: "alpha sample mismatch", images: []pdfImageResource{{Name: "Im1", Width: 2, Height: 1, RGB: []byte{1, 2, 3, 4, 5, 6}, Alpha: []byte{1}, ColorSpace: graphics.ImageColorSpaceRGB}}, wantErr: true},
		{name: "unsupported color space", images: []pdfImageResource{{Name: "Im1", Width: 1, Height: 1, RGB: []byte{1, 2, 3}, ColorSpace: graphics.ImageColorSpace(255)}}, wantErr: true},
		{name: "sample count overflow", images: []pdfImageResource{{Name: "Im1", Width: int(^uint(0) >> 1), Height: int(^uint(0) >> 1), ColorSpace: graphics.ImageColorSpaceRGB}}, wantErr: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := validatePDFImageResources(test.images)
			if test.wantErr && err == nil {
				t.Fatal("validatePDFImageResources succeeded, want an error")
			}
			if !test.wantErr && err != nil {
				t.Fatalf("validatePDFImageResources error = %v, want nil", err)
			}
		})
	}
}

func TestDecodePDFFlateSamplesEnforcesExpectedLength(t *testing.T) {
	compress := func(t *testing.T, samples []byte, trailing []byte) []byte {
		t.Helper()
		var output bytes.Buffer
		writer := zlib.NewWriter(&output)
		if _, err := writer.Write(samples); err != nil {
			t.Fatalf("write zlib samples: %v", err)
		}
		if err := writer.Close(); err != nil {
			t.Fatalf("close zlib writer: %v", err)
		}
		return append(output.Bytes(), trailing...)
	}

	t.Run("exact sample length", func(t *testing.T) {
		want := []byte{0, 64, 128, 255}
		got, err := decodePDFFlateSamples(compress(t, want, nil), len(want))
		if err != nil {
			t.Fatalf("decodePDFFlateSamples: %v", err)
		}
		if !bytes.Equal(got, want) {
			t.Fatalf("decoded samples = %v, want %v", got, want)
		}
	})
	t.Run("reject expanded payload", func(t *testing.T) {
		payload := bytes.Repeat([]byte{0x5a}, 1<<20)
		if _, err := decodePDFFlateSamples(compress(t, payload, nil), 4); err != ErrInvalidOptions {
			t.Fatalf("decodePDFFlateSamples error = %v, want ErrInvalidOptions", err)
		}
	})
	t.Run("reject truncated sample output", func(t *testing.T) {
		if _, err := decodePDFFlateSamples(compress(t, []byte{1, 2}, nil), 3); err != ErrInvalidOptions {
			t.Fatalf("decodePDFFlateSamples error = %v, want ErrInvalidOptions", err)
		}
	})
	t.Run("accept empty sample stream", func(t *testing.T) {
		got, err := decodePDFFlateSamples(compress(t, nil, nil), 0)
		if err != nil {
			t.Fatalf("decodePDFFlateSamples empty stream: %v", err)
		}
		if len(got) != 0 {
			t.Fatalf("decoded empty stream has %d bytes, want 0", len(got))
		}
	})
	t.Run("reject invalid zlib header", func(t *testing.T) {
		if _, err := decodePDFFlateSamples([]byte{0, 1, 2, 3}, 2); err == nil {
			t.Fatal("decodePDFFlateSamples accepted an invalid zlib stream")
		}
	})
	t.Run("reject corrupted checksum", func(t *testing.T) {
		payload := compress(t, []byte{1, 2, 3, 4}, nil)
		payload[len(payload)-1] ^= 0xff
		if _, err := decodePDFFlateSamples(payload, 4); err == nil {
			t.Fatal("decodePDFFlateSamples accepted a corrupted zlib checksum")
		}
	})
	t.Run("reject truncated zlib trailer", func(t *testing.T) {
		payload := compress(t, []byte{1, 2, 3, 4}, nil)
		payload = payload[:len(payload)-2]
		if _, err := decodePDFFlateSamples(payload, 4); err == nil {
			t.Fatal("decodePDFFlateSamples accepted a truncated zlib trailer")
		}
	})
	t.Run("reject negative expected length", func(t *testing.T) {
		if _, err := decodePDFFlateSamples(nil, -1); err != ErrInvalidOptions {
			t.Fatalf("decodePDFFlateSamples error = %v, want ErrInvalidOptions", err)
		}
	})
	t.Run("reject maximum integer expected length", func(t *testing.T) {
		maxInt := int(^uint(0) >> 1)
		if _, err := decodePDFFlateSamples(nil, maxInt); err != ErrInvalidOptions {
			t.Fatalf("decodePDFFlateSamples error = %v, want ErrInvalidOptions", err)
		}
	})
	t.Run("reject trailing compressed data", func(t *testing.T) {
		if _, err := decodePDFFlateSamples(compress(t, []byte{1, 2}, []byte{0, 1}), 2); err != ErrInvalidOptions {
			t.Fatalf("decodePDFFlateSamples error = %v, want ErrInvalidOptions", err)
		}
	})
}


func TestParsePDFDirectLengthSkipsWhitespaceAndComments(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  int
	}{
		{name: "space", input: " 42 /Next", want: 42},
		{name: "tab", input: "\t42 /Next", want: 42},
		{name: "line feed", input: "\n42 /Next", want: 42},
		{name: "carriage return", input: "\r42 /Next", want: 42},
		{name: "form feed", input: "\f42 /Next", want: 42},
		{name: "comment before value", input: "% decoy /Length 999\r\n42 /Next", want: 42},
		{name: "comment after value", input: "42 % trailing comment\n/Next", want: 42},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, end, err := parsePDFDirectLength([]byte(test.input), 0, len(test.input))
			if err != nil {
				t.Fatalf("parsePDFDirectLength error = %v", err)
			}
			if got != test.want {
				t.Fatalf("parsed length = %d, want %d", got, test.want)
			}
			if next := skipPDFTrivia([]byte(test.input), end, len(test.input)); next >= len(test.input) || test.input[next] != '/' {
				t.Fatalf("next dictionary token starts at %d, want /Next", next)
			}
		})
	}
}

func TestParsePDFDirectLengthRejectsInvalidValues(t *testing.T) {
	tests := []struct {
		name  string
		input string
	}{
		{name: "missing value", input: " % no value\n"},
		{name: "negative value", input: "-1"},
		{name: "fractional value", input: "1.5"},
		{name: "indirect reference", input: "12 0 R"},
		{name: "name value", input: "/Length"},
		{name: "integer overflow", input: "999999999999999999999999999999999"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if _, _, err := parsePDFDirectLength([]byte(test.input), 0, len(test.input)); err == nil {
				t.Fatal("parsePDFDirectLength succeeded, want an error")
			}
		})
	}
}
